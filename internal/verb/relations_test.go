package verb

import (
	"database/sql"
	"strings"
	"testing"
)

// TestRelAddRefusesAnExistingEdge covers the sibling site #113's ruling names
// alongside the artifact-link class: `rel add` on an edge the pair already
// carries used to reach `task_links`'s composite PRIMARY KEY and surface
// `UNIQUE constraint failed: task_links.from_task, task_links.to_task,
// task_links.type`. The composed refusal names both tasks and the type, keeps
// the `constraint` code the mapper gave the abort, and says which verb removes
// the edge — `rel add` INSERTs, so a repeat with a different `--note` never
// rewrote the note either.
//
// The unit vehicle is what reaches it: relAddTx takes the transaction, so the
// second add meets the first without a second instance-wide write pipeline.
func TestRelAddRefusesAnExistingEdge(t *testing.T) {
	t.Parallel()

	for _, typ := range []string{relRelates, relDepends, relSupersedes} {
		t.Run(typ, func(t *testing.T) {
			t.Parallel()

			db := taskDB(t)
			seedTasks(t, db, 2)

			err := inTx(t, db, func(tx *sql.Tx) error {
				if _, addErr := relAddTx(tx, 1, typ, 2, "first"); addErr != nil {
					return addErr
				}
				_, addErr := relAddTx(tx, 1, typ, 2, "a different note")

				return addErr
			})
			if got := refusalCode(err); got != codeConstraint {
				t.Fatalf("re-adding an edge refused with %q, want %q (err %v)", got, codeConstraint, err)
			}
			for _, want := range []string{"#1", "#2", typ, "rel rm"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the refusal must name %s, got %q", want, err.Error())
				}
			}
			if strings.Contains(err.Error(), "UNIQUE constraint") {
				t.Errorf("the PRIMARY KEY must not speak the message, got %q", err.Error())
			}
		})
	}
}

// seedTasks writes n workable tasks, #1..#n.
func seedTasks(t *testing.T, db *sql.DB, n int) {
	t.Helper()

	for range n {
		if _, err := db.ExecContext(t.Context(),
			`INSERT INTO tasks (title, status, created_at, updated_at)
			 VALUES ('t', 'OPEN', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
			t.Fatalf("seed task: %v", err)
		}
	}
}

// TestRelAddDetailTrimsABlankNote is mechanical fix 1 of TC-REG-34 (task
// #172, amendment `a-given-flag-carries-text`): `relAddTx` composed its
// event detail under a bare `if note != ""`, so a whitespace-only note
// produced `add relates #2: ` — a colon promising a reason followed by
// invisible bytes. It is a RENDER defect, fixed independently of the gate in
// `relAdd`, and only the string shows it.
//
// The blank-note row is unreachable through the verb once that gate stands;
// it is asserted here anyway, because this function is what a later writer
// would reach for and the trail must stay honest whatever calls it.
func TestRelAddDetailTrimsABlankNote(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct{ note, want string }{
		"omitted":         {"", "add relates #2"},
		"whitespace only": {"   ", "add relates #2"},
		"real text":       {"a reason", "add relates #2: a reason"},
		"padded text":     {"  a reason  ", "add relates #2:   a reason  "},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := taskDB(t)
			seedTasks(t, db, 2)

			var got string
			err := inTx(t, db, func(tx *sql.Tx) error {
				events, addErr := relAddTx(tx, 1, relRelates, 2, tc.note)
				if addErr != nil {
					return addErr
				}
				got = events[0].Detail

				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("detail %q, want %q — a separator must introduce something", got, tc.want)
			}
		})
	}
}
