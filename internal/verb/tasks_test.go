package verb

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/Spoloborota/selftracked/internal/schema"
)

// Unit tests for the task verbs' own decisions — the ones a CLI scenario
// cannot reach because the schema forbids the state, or can only observe
// through the serialized dump.

// plantParkedTerminal seats a task row the schema's own CHECK forbids —
// terminal AND parked — with `ignore_check_constraints` on for the length
// of that one INSERT and off again before the subject runs. The pragma is
// applied on a dedicated connection because it is connection-scoped, and
// the connection is closed before the verb is called, so nothing the verb
// does runs with the schema's guarantees relaxed.
func plantParkedTerminal(t *testing.T, db *sql.DB, id int64, status, parked string) {
	t.Helper()

	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()

	if _, err := conn.ExecContext(t.Context(), `PRAGMA ignore_check_constraints = ON`); err != nil {
		t.Fatalf("relax checks: %v", err)
	}
	if _, err := conn.ExecContext(t.Context(),
		`INSERT INTO tasks (id, title, status, status_note, parked, created_at, updated_at)
		 VALUES (?, 'planted', ?, 'closed', ?, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		id, status, parked); err != nil {
		t.Fatalf("plant %s task: %v", status, err)
	}
	if _, err := conn.ExecContext(t.Context(), `PRAGMA ignore_check_constraints = OFF`); err != nil {
		t.Fatalf("restore checks: %v", err)
	}

	// The plant is only useful if it really carries the forbidden pair.
	var gotStatus, gotParked string
	if err := conn.QueryRowContext(t.Context(),
		`SELECT status, parked FROM tasks WHERE id = ?`, id).Scan(&gotStatus, &gotParked); err != nil {
		t.Fatalf("read back the plant: %v", err)
	}
	if gotStatus != status || gotParked != parked {
		t.Fatalf("plant is %s/%q, want %s/%q", gotStatus, gotParked, status, parked)
	}
}

// taskDB is a fresh schema with no rows.
func taskDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := schema.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}

	return db
}

// events is the (event, detail) shape of a returned row, which is what the
// assertion is about — the entity is the same task in every row here.
type eventShape struct{ event, detail string }

func shapes(events []Event) []eventShape {
	out := make([]eventShape, 0, len(events))
	for _, ev := range events {
		out = append(out, eventShape{ev.Event, ev.Detail})
	}

	return out
}

// TC-REG-10 (#104): `reopen` clears `parked` in the same UPDATE that moves
// the status, and §5.5 states the auto-unpark rule for EVERY status
// transition without exception — so the clearing is events-logged here as
// it is in `set-status`. Before the fix `reopen` returned its `reopen` row
// alone, and the trail said the flag had never been cleared.
//
// The branch is unreachable through the verbs, which is the whole reason it
// needs a direct test: the CHECK that admits a non-empty `parked` only on
// OPEN and NEEDS-TRIAGE forbids a parked terminal task, `park` refuses a
// terminal one, `reopen` accepts terminal statuses only, `import`'s INSERT
// omits the `parked` column and a hand-edited dump is refused at the load
// door. A CLI scenario therefore cannot reach the state at all; only a
// planted row can, and planting it is what this test does.
func TestReopenLogsTheAutoUnparkItPerforms(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		status string
	}{
		{name: "DONE", status: statusDone},
		{name: "WONT-DO", status: statusWontDo},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db := taskDB(t)
			plantParkedTerminal(t, db, 1, tc.status, "deferred")

			var events []Event
			err := inTx(t, db, func(tx *sql.Tx) error {
				var reopenErr error
				events, reopenErr = reopenTask(tx, 1, "the reason")

				return reopenErr
			})
			if err != nil {
				t.Fatalf("reopen: %v", err)
			}

			want := []eventShape{
				{"reopen", "the reason"},
				{evUnpark, autoUnparkDetail},
			}
			got := shapes(events)
			if len(got) != len(want) {
				t.Fatalf("reopen returned %v, want %v", got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("row %d is %v, want %v", i, got[i], want[i])
				}
			}
		})
	}
}

// TestReopenLogsNoUnparkWhenNothingWasParked is the other half of the
// conditional: the unpark row is appended only when there was a flag to
// clear, so the ordinary reopen — every reopen reachable today — still
// returns exactly one row.
func TestReopenLogsNoUnparkWhenNothingWasParked(t *testing.T) {
	t.Parallel()

	db := taskDB(t)
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO tasks (id, title, status, status_note, parked, created_at, updated_at)
		 VALUES (1, 'plain', 'DONE', 'closed', '', 'd', 'd')`); err != nil {
		t.Fatal(err)
	}

	var events []Event
	err := inTx(t, db, func(tx *sql.Tx) error {
		var reopenErr error
		events, reopenErr = reopenTask(tx, 1, "the reason")

		return reopenErr
	})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if got, want := shapes(events), []eventShape{{"reopen", "the reason"}}; len(got) != 1 || got[0] != want[0] {
		t.Fatalf("reopen returned %v, want %v", got, want)
	}
}

// TestSetStatusAndReopenAgreeOnTheAutoUnparkDetail pins the two writers to
// one string. They are the only two verbs that clear `parked` as a side
// effect of a status move, and a trail that spells the same event two ways
// is a trail a reader has to normalise.
func TestSetStatusAndReopenAgreeOnTheAutoUnparkDetail(t *testing.T) {
	t.Parallel()

	db := taskDB(t)
	plantParkedTerminal(t, db, 1, statusDone, "deferred")
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO tasks (id, title, status, status_note, parked, created_at, updated_at)
		 VALUES (2, 'open', 'OPEN', '', 'deferred', 'd', 'd')`); err != nil {
		t.Fatal(err)
	}

	var fromReopen, fromSetStatus []Event
	err := inTx(t, db, func(tx *sql.Tx) error {
		var txErr error
		if fromReopen, txErr = reopenTask(tx, 1, "why"); txErr != nil {
			return txErr
		}
		var from string
		fromSetStatus, txErr = setStatus(tx, 2, statusInReview, "note", 0, &from)

		return txErr
	})
	if err != nil {
		t.Fatalf("drive both writers: %v", err)
	}

	reopenUnpark := unparkDetailOf(t, fromReopen)
	setStatusUnpark := unparkDetailOf(t, fromSetStatus)
	if reopenUnpark != setStatusUnpark {
		t.Fatalf("reopen logs %q, set-status logs %q", reopenUnpark, setStatusUnpark)
	}
	if reopenUnpark != autoUnparkDetail {
		t.Fatalf("the shared detail is %q, want %q", reopenUnpark, autoUnparkDetail)
	}
}

func unparkDetailOf(t *testing.T, events []Event) string {
	t.Helper()

	for _, ev := range events {
		if ev.Event == evUnpark {
			return ev.Detail
		}
	}
	t.Fatalf("no %s row in %v", evUnpark, shapes(events))

	return ""
}

// --- #93: the duplicates link is replaced, never appended to ---

// TestDuplicateReaffirmReplacesTheLink drives set-status twice at the unit
// level, where the table can be read directly: the CLI scenario reads the
// serialized dump, and this one reads the rows.
func TestDuplicateReaffirmReplacesTheLink(t *testing.T) {
	t.Parallel()

	db := taskDB(t)
	for _, seed := range []struct {
		id    int64
		title string
	}{{1, "canonical b"}, {2, "canonical c"}, {3, "the duplicate"}} {
		if _, err := db.ExecContext(t.Context(),
			`INSERT INTO tasks (id, title, status, status_note, parked, created_at, updated_at)
			 VALUES (?, ?, 'OPEN', '', '', 'd', 'd')`, seed.id, seed.title); err != nil {
			t.Fatal(err)
		}
	}

	err := inTx(t, db, func(tx *sql.Tx) error {
		var from string
		if _, err := setStatus(tx, 3, statusDuplicate, "dup of 1", 1, &from); err != nil {
			return err
		}
		if got := duplicateEdges(t, tx, 3); len(got) != 1 || got[0] != 1 {
			t.Fatalf("after the first affirmation the edges are %v, want [1]", got)
		}
		// The re-affirmation against a different canonical.
		if _, err := setStatus(tx, 3, statusDuplicate, "dup of 2", 2, &from); err != nil {
			return err
		}
		if got := duplicateEdges(t, tx, 3); len(got) != 1 || got[0] != 2 {
			t.Fatalf("after the re-affirmation the edges are %v, want [2]", got)
		}
		// The same target again: the old code met the composite PRIMARY KEY
		// here and surfaced the driver's raw abort.
		if _, err := setStatus(tx, 3, statusDuplicate, "dup of 2 again", 2, &from); err != nil {
			return err
		}
		if got := duplicateEdges(t, tx, 3); len(got) != 1 || got[0] != 2 {
			t.Fatalf("after the repeat the edges are %v, want [2]", got)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("set-status: %v", err)
	}
}

// duplicateEdges lists the `duplicates` targets a task points at, in id
// order. R7's one-to-one rule says the list is never longer than one.
func duplicateEdges(t *testing.T, tx *sql.Tx, from int64) []int64 {
	t.Helper()

	rows, err := tx.QueryContext(t.Context(),
		`SELECT to_task FROM task_links WHERE from_task = ? AND type = 'duplicates' ORDER BY to_task`, from)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	var out []int64
	for rows.Next() {
		var to int64
		if err := rows.Scan(&to); err != nil {
			t.Fatal(err)
		}
		out = append(out, to)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	return out
}
