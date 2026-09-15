package verb

import (
	"database/sql"
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/ref"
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

// storyDB is a fresh schema holding one BACKLOG epic and one story whose
// three editable fields all carry a prior value — the state the events
// trail has to be able to point back into.
func storyDB(t *testing.T, dod, consumes, produces string) *sql.DB {
	t.Helper()

	db := taskDB(t)
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO epics (slug, goal, created_at) VALUES ('e', 'g', 'd')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO stories (epic, id, title, dod, consumes, produces) VALUES ('e', 'S1', 't', ?, ?, ?)`,
		dod, consumes, produces); err != nil {
		t.Fatal(err)
	}

	return db
}

// TC-REG-08 (#102): the story branch of `edit` used to append
// `col: →new` — an events detail with an empty left-hand side even when it
// overwrote a non-empty value. §5.9's `detail` contract requires BOTH
// operands, each bounded, and §6.2's verb table says "old→new logged"; the
// epic-goal and task paths already emitted both. The story is unit-tested
// at the mutation because that is where the prior read has to happen: only
// inside the same transaction is the value it reads the one the UPDATE
// overwrites.
//
// `title` rides the same assertion since `story-titles-are-editable` (task
// #95): it is the fourth field of the same list and is recorded the same way.
func TestEditStoryLogsBothOperands(t *testing.T) {
	t.Parallel()

	db := storyDB(t, "first dod", "first consumes", "first produces")
	r := ref.Ref{Kind: ref.Story, Epic: "e", Story: "S1"}

	var events []Event
	err := inTx(t, db, func(tx *sql.Tx) error {
		var editErr error
		events, editErr = editStory(t.Context(), tx, r, editFields{
			title: "second title", dod: "second dod",
			consumes: "second consumes", produces: "second produces",
		})

		return editErr
	})
	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("edit returned %d rows, want 1", len(events))
	}
	if got, want := events[0].Entity, "epic:e/S1"; got != want {
		t.Errorf("entity is %q, want %q", got, want)
	}
	want := "title: t→second title; " +
		"dod: first dod→second dod; " +
		"consumes: first consumes→second consumes; " +
		"produces: first produces→second produces"
	if events[0].Detail != want {
		t.Errorf("detail is\n %q\nwant\n %q", events[0].Detail, want)
	}
}

// TestEditStoryBoundsBothOperands: the bound is §5.9's, and it binds the
// OLD side too — an edit's fields are unbounded prose, so a verbatim copy
// of the superseded value would pour essay-sized text into events exactly
// as the new value would.
func TestEditStoryBoundsBothOperands(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("x", editPrefix+5)
	db := storyDB(t, long, "", "")
	r := ref.Ref{Kind: ref.Story, Epic: "e", Story: "S1"}

	var events []Event
	err := inTx(t, db, func(tx *sql.Tx) error {
		var editErr error
		events, editErr = editStory(t.Context(), tx, r, editFields{dod: strings.Repeat("y", editPrefix+5)})

		return editErr
	})
	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	want := "dod: " + strings.Repeat("x", editPrefix) + "…→" + strings.Repeat("y", editPrefix) + "…"
	if events[0].Detail != want {
		t.Errorf("detail is\n %q\nwant\n %q", events[0].Detail, want)
	}
}

// TestEditStoryLeavesTheEmptyOldSideEmpty is the other half of the pair:
// a field that carried nothing logs nothing on the left, and the shape
// `col: →new` — indistinguishable from the defect before the fix — is the
// CORRECT record for exactly this case.
func TestEditStoryLeavesTheEmptyOldSideEmpty(t *testing.T) {
	t.Parallel()

	db := storyDB(t, "", "", "")
	r := ref.Ref{Kind: ref.Story, Epic: "e", Story: "S1"}

	var events []Event
	err := inTx(t, db, func(tx *sql.Tx) error {
		var editErr error
		events, editErr = editStory(t.Context(), tx, r, editFields{dod: "a dod"})

		return editErr
	})
	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if got, want := events[0].Detail, "dod: →a dod"; got != want {
		t.Errorf("detail is %q, want %q", got, want)
	}
}

// TestEditStoryRefusesAnAbsentStory keeps the refusal the prior-value read
// took over from the rows-affected check: a reference naming no story is
// `not-found`, not a nil-scan failure.
func TestEditStoryRefusesAnAbsentStory(t *testing.T) {
	t.Parallel()

	db := storyDB(t, "", "", "")
	r := ref.Ref{Kind: ref.Story, Epic: "e", Story: "S9"}

	err := inTx(t, db, func(tx *sql.Tx) error {
		_, editErr := editStory(t.Context(), tx, r, editFields{dod: "a dod"})

		return editErr
	})
	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "not-found" {
		t.Fatalf("want a not-found refusal, got %v", err)
	}
}

// TestDupOfMustPointBackward is the verb-door half of the bound the import
// door has documented since task #8 (docs/migration-guide.md §3): the
// serializer emits `tasks` in id order and `dup_of` is a plain FK, so a
// DUPLICATE pointing at a HIGHER id produces a dump that does not rebuild —
// the load door dies on `FOREIGN KEY constraint failed (787)` and R1 stays
// red until the row is repaired outside every verb (task #152).
//
// Its place in the check order is asserted with it: a `--dup-of` naming an
// id no task carries is still `not-found`, because a caller who mistyped an
// id must be told that, not told an ordering rule about a task that does not
// exist. The two `dup-chain` refusals also keep precedence over it — they
// guard whether the fact may be recorded at all, this one only the direction
// — which the dispatcher scenario `tasks-set-status.txtar` pins end to end.
func TestDupOfMustPointBackward(t *testing.T) {
	t.Parallel()

	db := taskDB(t)
	for _, seed := range []struct {
		id    int64
		title string
	}{{1, "the older"}, {2, "the newer"}} {
		if _, err := db.ExecContext(t.Context(),
			`INSERT INTO tasks (id, title, status, status_note, parked, created_at, updated_at)
			 VALUES (?, ?, 'OPEN', '', '', 'd', 'd')`, seed.id, seed.title); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name  string
		id    int64
		dupOf int64
		code  string
	}{
		{"forward: the older task pointed at the newer", 1, 2, "dup-forward"},
		{"a nonexistent higher id is named as absent first", 1, 9999, "not-found"},
		{"backward: the newer task pointed at the older", 2, 1, ""},
	} {
		err := inTx(t, db, func(tx *sql.Tx) error {
			var from string
			_, statusErr := setStatus(tx, tc.id, statusDuplicate, "dup", tc.dupOf, &from)

			return statusErr
		})
		if got := refusalCode(err); got != tc.code {
			t.Fatalf("%s: set-status %d DUPLICATE --dup-of %d: refusal %q, want %q (%v)",
				tc.name, tc.id, tc.dupOf, got, tc.code, err)
		}
		if tc.code != "dup-forward" {
			continue
		}
		var coded *cli.CodedError
		_ = errors.As(err, &coded)
		for _, want := range []string{ref.TaskRef(tc.id), ref.TaskRef(tc.dupOf)} {
			if !strings.Contains(coded.Message, want) {
				t.Fatalf("%s: the refusal must name both tasks; %q lacks %s", tc.name, coded.Message, want)
			}
		}
	}
}

// TestTaskIDBoundsItsEcho pins S7 close finding S7R-1: taskID composes its
// own refusal from the raw token, so the bound must be applied there — six
// doors (set-status, --dup-of, park, unpark, rel add/rm/tree) echo it.
func TestTaskIDBoundsItsEcho(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("z", 300)
	_, err := taskID(long)
	if err == nil {
		t.Fatal("taskID accepted a 300-rune non-reference")
	}
	msg := err.Error()
	if strings.Contains(msg, long) {
		t.Fatalf("refusal echoes the full 300-rune token: %q", msg)
	}
	if !strings.Contains(msg, "is not a task id") {
		t.Fatalf("refusal lost its shape: %q", msg)
	}
}

// TestSetStatusScreensBlankGivenNote is the verb half of TC-REG-34's
// ordering obligation (task #172, amendment `a-given-flag-carries-text`):
// which of the two gates answers a `--note` of nothing but whitespace
// depends on the target, and the two must not swap.
//
// `requireClosingNote` runs FIRST and keeps DONE/WONT-DO on its own
// `constraint` class — the class TC-REG-30 has asserted since #163. Every
// other target reaches `refuseBlankGiven` and takes `usage`, the IN-REVIEW
// exits included, which is the transition the schema was given a tooth for
// and which three spaces walked past.
func TestSetStatusScreensBlankGivenNote(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		from, target, note, want string
	}{
		"in-review exit to OPEN":                   {statusInReview, statusOpen, "   ", "usage"},
		"in-review exit to NEEDS-TRIAGE":           {statusInReview, statusTriage, "\t", "usage"},
		"open to in-review":                        {statusOpen, statusInReview, "  ", "usage"},
		"closing to DONE keeps its own":            {statusOpen, statusDone, "   ", codeConstraint},
		"closing to WONT-DO keeps it":              {statusOpen, statusWontDo, "  ", codeConstraint},
		"real text is admitted":                    {statusInReview, statusOpen, "a verdict", ""},
		"an omitted note never reaches the screen": {statusOpen, statusInReview, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := taskDB(t)
			seedTasks(t, db, 1)
			if _, err := db.ExecContext(t.Context(),
				`UPDATE tasks SET status = ?, status_note = 'seeded' WHERE id = 1`, tc.from); err != nil {
				t.Fatal(err)
			}
			var from string
			err := inTx(t, db, func(tx *sql.Tx) error {
				_, sErr := setStatus(tx, 1, tc.target, tc.note, 0, &from)

				return sErr
			})
			if got := refusalCode(err); got != tc.want {
				t.Fatalf("%s → %s with note %q refused %q, want %q (err %v)",
					tc.from, tc.target, tc.note, got, tc.want, err)
			}
			if tc.want == "usage" && !strings.Contains(err.Error(), "omit the flag instead") {
				t.Fatalf("the refusal must name the repair the caller wants: %q", err.Error())
			}
			if tc.want == codeConstraint && !strings.Contains(err.Error(), "needs a closing note") {
				t.Fatalf("the closing gate must answer first, with its own sentence: %q", err.Error())
			}
		})
	}
}

// inReviewExitAbort is the text `tasks_inreview_exit_note` RAISEs
// (internal/schema/ddl.sql). Restated here so the case can name the tooth
// that refused rather than settling for "some error was returned".
const inReviewExitAbort = "leaving IN-REVIEW requires the owner verdict in --note"

// TC-DB-76. TestInReviewExitTriggerRefusesAWhitespaceOnlyVerdict asserts the
// residue task #172 accepted as OPEN, now CLOSED at schema v2 (task #261).
// `tasks_inreview_exit_note` tests `TRIM(NEW.status_note)` against the
// empty string, so a whitespace-only verdict written by a path that is NOT
// the verb is refused by the schema tooth exactly as an empty one is. The
// edit was schema text — §8.5 requires a dump's DDL block to byte-equal
// the compiled-in canonical DDL — so it could move only with the first §8.6
// schema-version bump, which is where it moved.
//
// The case keeps its place rather than being deleted: the gap it kept
// measurable is the gap that closed, so the closure is now as measured as
// the gap was. No verb's behaviour changes — the verb path has refused a
// blank verdict since rev 3.93 — what rose is the raw-UPDATE floor.
func TestInReviewExitTriggerRefusesAWhitespaceOnlyVerdict(t *testing.T) {
	t.Parallel()

	db := taskDB(t)
	seedTasks(t, db, 1)
	if _, err := db.ExecContext(t.Context(),
		`UPDATE tasks SET status = 'IN-REVIEW', status_note = 'awaiting a verdict' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	// The refusal is identified by the trigger's OWN message, not merely by
	// "an error happened": every other tooth on this table raises too, and a
	// bare err != nil would be satisfied by an illegal-transition abort, a
	// CHECK, or a typo in the fixture's SQL.
	_, err := db.ExecContext(t.Context(),
		`UPDATE tasks SET status = 'OPEN', status_note = '   ' WHERE id = 1`)
	if err == nil {
		t.Fatal("a raw whitespace-only verdict must be refused by tasks_inreview_exit_note from schema v2 on")
	}
	if !strings.Contains(err.Error(), inReviewExitAbort) {
		t.Fatalf("the whitespace-only verdict must be refused by tasks_inreview_exit_note (%q); got %v",
			inReviewExitAbort, err)
	}
	// The absent note is still refused, by the same tooth, so the tooth
	// itself is intact.
	_, err = db.ExecContext(t.Context(),
		`UPDATE tasks SET status = 'OPEN', status_note = '' WHERE id = 1`)
	if err == nil {
		t.Fatal("an EMPTY verdict must still be refused by tasks_inreview_exit_note")
	}
	if !strings.Contains(err.Error(), inReviewExitAbort) {
		t.Fatalf("the empty verdict must be refused by tasks_inreview_exit_note (%q); got %v",
			inReviewExitAbort, err)
	}
	// And a real verdict still passes: the tooth refuses blankness, not
	// every exit.
	if _, err := db.ExecContext(t.Context(),
		`UPDATE tasks SET status = 'OPEN', status_note = 'the owner said so' WHERE id = 1`); err != nil {
		t.Fatalf("a real verdict must still leave IN-REVIEW: %v", err)
	}
}

// parkedCheck reads the parked CHECK's status allow-list out of the DDL:
// the clause through the closing parenthesis of its IN list.
var parkedCheck = regexp.MustCompile(`CHECK \(parked = '' OR status IN \(([^)]*)\)`)

// parkedStatusToken is one quoted status inside that list.
var parkedStatusToken = regexp.MustCompile(`'([^']*)'`)

// TestParkableStatusesMatchTheSchema keeps `parkableStatuses` honest against
// ddl.sql (task #188, amendment
// `a-parked-filter-names-only-the-statuses-that-can-be-parked`). The
// constant exists so `list --parked` can refuse a `--status` no parked task
// can carry, and so the refusal can PRINT the domain — which means the
// constant and the CHECK state the same domain in two languages. A status
// added to the CHECK and not here would be refused by a door the schema
// admits; one removed from the CHECK and not here would be offered by a
// door the schema forbids, and the empty listing at exit 0 this guard was
// built to remove would come back under the guard's own cover.
func TestParkableStatusesMatchTheSchema(t *testing.T) {
	t.Parallel()

	matches := parkedCheck.FindAllStringSubmatch(schema.DDL(), -1)
	if len(matches) != 1 {
		t.Fatalf("ddl.sql declares %d parked CHECKs, want exactly 1", len(matches))
	}

	toks := parkedStatusToken.FindAllStringSubmatch(matches[0][1], -1)
	got := make([]string, 0, len(toks))
	for _, tok := range toks {
		got = append(got, tok[1])
	}
	if !slices.Equal(got, parkableStatuses) {
		t.Errorf("ddl.sql's parked CHECK allows %v, parkableStatuses has %v", got, parkableStatuses)
	}
}

// TestSetStatusScreensAnOutOfVocabularyTarget is the unit half of task #285:
// the screen that keeps `tasks_transition`'s string — and the driver's
// extended result code with it — off a caller who typed a status that is not
// one. It asserts the class, the composed sentence, and that the printed set
// IS `statusVocabulary` rather than a second spelling of it, which is the
// drift a §5 edit would otherwise not be caught by.
//
// It is a pure-function test: the screen reads neither the row nor the
// database, which is the property that lets it stand before every other
// screen without a second read.
func TestSetStatusScreensAnOutOfVocabularyTarget(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"BOGUS", "open", "IN-PROGRESS", "", "OPEN "} {
		err := screenStatusTarget(7, target)
		if err == nil {
			t.Fatalf("screenStatusTarget(7, %q) = nil, want a refusal", target)
		}

		if got := refusalCode(err); got != codeConstraint {
			t.Errorf("screenStatusTarget(7, %q) refused with %q, want %q", target, got, codeConstraint)
		}

		msg := err.Error()
		if !strings.Contains(msg, "#7 cannot become") {
			t.Errorf("screenStatusTarget(7, %q) names no task: %q", target, msg)
		}
		if !strings.Contains(msg, "that is not a task status") {
			t.Errorf("screenStatusTarget(7, %q) does not say what is wrong: %q", target, msg)
		}
		if !strings.Contains(msg, strings.Join(statusVocabulary, ", ")) {
			t.Errorf("screenStatusTarget(7, %q) does not print the vocabulary: %q", target, msg)
		}
		if strings.Contains(msg, "illegal status transition") ||
			strings.Contains(msg, "constraint failed:") {
			t.Errorf("screenStatusTarget(7, %q) surfaced the driver's text: %q", target, msg)
		}
	}

	for _, target := range statusVocabulary {
		if err := screenStatusTarget(7, target); err != nil {
			t.Errorf("screenStatusTarget(7, %q) = %v, want nil: every vocabulary member "+
				"passes this screen and is judged by the edge screens below it", target, err)
		}
	}
}

// noteTaskDB is a fresh schema holding one OPEN task whose `status_note`
// carries `note` — the stored value `--append-note` reads before it writes.
func noteTaskDB(t *testing.T, note string) *sql.DB {
	t.Helper()

	db := taskDB(t)
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO tasks (id, title, status, status_note, created_at, updated_at)
		 VALUES (1, 'a task', 'OPEN', ?, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		note); err != nil {
		t.Fatal(err)
	}

	return db
}

// storedNote reads task 1's `status_note` through the same transaction the
// edit ran in: inTx rolls back, so the value has to be observed before the
// rollback, and an append chain has to see its predecessor's write.
func storedNote(t *testing.T, tx *sql.Tx) string {
	t.Helper()

	var note string
	if err := tx.QueryRowContext(t.Context(),
		`SELECT status_note FROM tasks WHERE id = 1`).Scan(&note); err != nil {
		t.Fatalf("read status_note: %v", err)
	}

	return note
}

// TC-TASK-204 (#272; amendment `edit-gains-append-note`): `--append-note`
// grows the stored `status_note` instead of replacing it. The four legs are
// the ones the column's two states and the events contract make distinct:
// the create-if-absent shape on an empty column, the separator on a
// non-empty one, a second append chaining a second separator, and the
// events `detail` staying at §5.9's 40-rune bound while the column grows —
// the bound is a LOG bound, not a column bound. The fifth leg is the
// `no-change` refusal `--note` can reach and this flag cannot: appending
// non-empty text to any stored value yields a different value, even when
// the text repeats what the note already ends with.
func TestEditAppendNoteGrowsTheStoredNote(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, stored, appended, want string
	}{
		{"empty column takes the text alone", "", "first", "first"},
		{"non-empty column takes the separator", "first", "second", "first --- second"},
		{"repeating the stored text still writes", "first", "first", "first --- first"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db := noteTaskDB(t, tc.stored)
			var got string
			err := inTx(t, db, func(tx *sql.Tx) error {
				if _, editErr := editTask(tx, 1, "", "", tc.appended, "", false); editErr != nil {
					return editErr
				}
				got = storedNote(t, tx)

				return nil
			})
			if err != nil {
				t.Fatalf("edit: %v", err)
			}
			if got != tc.want {
				t.Errorf("status_note is %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("a second append chains a second separator", func(t *testing.T) {
		t.Parallel()

		db := noteTaskDB(t, "first")
		var got string
		err := inTx(t, db, func(tx *sql.Tx) error {
			for _, text := range []string{"second", "third"} {
				if _, editErr := editTask(tx, 1, "", "", text, "", false); editErr != nil {
					return editErr
				}
			}
			got = storedNote(t, tx)

			return nil
		})
		if err != nil {
			t.Fatalf("edit: %v", err)
		}
		if want := "first --- second --- third"; got != want {
			t.Errorf("status_note is %q, want %q", got, want)
		}
	})

	t.Run("the event detail keeps both operands bounded", func(t *testing.T) {
		t.Parallel()

		// A SHORT stored note under a long appended text: the separator and
		// the first appended runes land INSIDE the 40-rune window, so the two
		// halves of the detail differ. Operands long on both sides truncate to
		// the same prefix and cannot tell the new note from the old one.
		const oldRunes = 10

		old := strings.Repeat("x", oldRunes)
		db := noteTaskDB(t, old)
		var events []Event
		var got string
		err := inTx(t, db, func(tx *sql.Tx) error {
			var editErr error
			events, editErr = editTask(tx, 1, "", "", strings.Repeat("y", editPrefix+5), "", false)
			if editErr != nil {
				return editErr
			}
			got = storedNote(t, tx)

			return nil
		})
		if err != nil {
			t.Fatalf("edit: %v", err)
		}
		// The column carries the whole thing; the log carries pointers.
		if want := old + " --- " + strings.Repeat("y", editPrefix+5); got != want {
			t.Errorf("status_note is %q, want %q", got, want)
		}
		if len(events) != 1 {
			t.Fatalf("edit returned %d rows, want 1", len(events))
		}
		want := "note: " + old + "→" + old + " --- " +
			strings.Repeat("y", editPrefix-oldRunes-len(" --- ")) + "…"
		if events[0].Detail != want {
			t.Errorf("detail is\n %q\nwant\n %q", events[0].Detail, want)
		}
	})
}

// TC-TASK-205 (#272; amendment `edit-gains-append-note`): the flag's
// refusals. `--note` and `--append-note` are mutually exclusive, the new
// flag takes the same text screens `--note` takes, and it belongs to the
// TASK flag domain — a story or an epic reference refuses it in the whole
// foreign-set message those branches already give.
func TestEditAppendNoteRefusals(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, note, appendNote, code, wantIn string
	}{
		{
			name: "mutually exclusive with --note", note: "a", appendNote: "b",
			code: "usage", wantIn: "--note and --append-note are mutually exclusive",
		},
		{
			name: "given but blank", appendNote: "   ",
			code: "usage", wantIn: "--append-note carries no text",
		},
		{
			name: "a control character", appendNote: "a\x01b",
			code: codeControlChars, wantIn: "--append-note contains a control character (0x01)",
		},
		{
			name: "an invalid UTF-8 byte", appendNote: "a\xffb",
			code: codeInvalidUTF8, wantIn: "--append-note is not valid UTF-8",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := validateEdit("", tc.note, tc.appendNote, "", false)
			if err == nil {
				t.Fatalf("validateEdit accepted %q/%q, want a refusal", tc.note, tc.appendNote)
			}
			if got := refusalCode(err); got != tc.code {
				t.Errorf("refused with %q, want %q", got, tc.code)
			}
			if !strings.Contains(err.Error(), tc.wantIn) {
				t.Errorf("message is %q, want it to contain %q", err.Error(), tc.wantIn)
			}
		})
	}

	// No write is reachable behind the mutual-exclusion refusal: it is
	// validateEdit's, and editTaskBranch runs it ahead of Write.
	t.Run("the foreign branches refuse it", func(t *testing.T) {
		t.Parallel()

		for _, tc := range []struct {
			name, wantIn string
			c            crossDomain
		}{
			{"a story", "--append-note", editFields{appendNote: "x"}.crossDomainForStory()},
			{"an epic", "--append-note", editFields{appendNote: "x"}.crossDomainForEpic()},
		} {
			err := refuseCrossDomain(tc.c)
			if err == nil {
				t.Fatalf("%s accepted --append-note, want a refusal", tc.name)
			}
			if got := refusalCode(err); got != "usage" {
				t.Errorf("%s refused with %q, want %q", tc.name, got, "usage")
			}
			msg := err.Error()
			if !strings.Contains(msg, tc.wantIn) || !strings.Contains(msg, "do not apply to "+tc.name) {
				t.Errorf("%s message is %q, want the whole foreign set and the kind", tc.name, msg)
			}
		}
	})
}

// hintOf returns a refusal's §6.1 hint, or "" for an error that is not coded.
func hintOf(err error) string {
	var coded *cli.CodedError
	if !errors.As(err, &coded) {
		return ""
	}

	return coded.Hint
}

// TestRefusalHints (#256): a malformed token at every §6.2 reference door
// points at the glossary, `stale`'s --since spelling guard at stale's page,
// and the importer's re-raised date refusal keeps the hint it was given. A
// well-formed reference of the wrong kind, a non-grammar refusal at an
// artifact door, and taskID's id door carry none.
func TestRefusalHints(t *testing.T) {
	t.Parallel()

	door := func(v cli.Verb) error {
		e := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
		return v.Subs[0].Run(e, []string{"token-rotation/S2"}, nil)
	}
	_, linkErr := linkTarget("token-rotation/S2")
	_, artErr := artifactRef("token-rotation/S2")
	_, wrongKind := linkTarget("run:x.md")
	_, glyphErr := artifactRef("run:a\x01b.md")
	_, idErr := taskID("token-rotation/S2")
	_, staleErr := gitChanged(t.Context(), "--output=x")
	dated := locateDate("epics[] row 1", "close_sweep",
		&cli.CodedError{Code: "date", Message: "m", Status: refusal, Hint: "strk help import"})
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"show", door(showVerb()), "strk help refs"},
		{"edit", door(editVerb()), "strk help refs"},
		{"log", door(logVerb()), "strk help refs"},
		{"link target", linkErr, "strk help refs"},
		{"artifact reference", artErr, "strk help refs"},
		{"stale --since", staleErr, "strk help stale"},
		{"import date", dated, "strk help import"},
		{"a target of the wrong kind", wrongKind, ""},
		{"a control character at the artifact door", glyphErr, ""},
		{"the task id door", idErr, ""},
	} {
		if tc.err == nil {
			t.Errorf("%s: want a refusal", tc.name)
			continue
		}
		if got := hintOf(tc.err); got != tc.want {
			t.Errorf("%s: hint %q, want %q (%v)", tc.name, got, tc.want, tc.err)
		}
	}
	if got := dated.Error(); got != "epics[] row 1 close_sweep: m" {
		t.Errorf("the re-raised date refusal reads %q", got)
	}
}
