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
