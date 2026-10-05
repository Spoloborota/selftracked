package verify

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/state"
	"github.com/Spoloborota/selftracked/internal/statepath"
)

// The §3.1 read-side contract for the rule battery lives in this file:
// stage 0 and stage 1 judge ONE instant, so a verdict can never span two
// committed states. The tests sit in package verify because the seam they
// drive is unexported by design — production carries no exported hook
// (amendment `a-durable-artifact-is-read-from-one-instant`).
//
// newTracker builds a clean tracker in a temp git repository: the database,
// a matching dump.sql and a matching STATE.md, so a full verify has no
// finding to make and the test observes only the ordering it is about.
func newTracker(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	setup := [][]string{{"init"}, {"config", "user.email", "t@example.invalid"}, {"config", "user.name", "t"}}
	for _, args := range setup {
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	dir := filepath.Join(root, instanceDir)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	db, err := schema.Open(filepath.Join(dir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	text, err := dump.Serialize(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if err := dump.WriteFiles(dir, text); err != nil {
		t.Fatal(err)
	}
	stateMD, err := state.Render(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, instanceDir, statepath.File), stateMD, 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// writeResult is one concurrent write verb's outcome: when its insert
// landed, or the error that refused it. A BUSY is a legitimate outcome —
// it is what §3.1 says a writer meets while a reader holds the pass.
type writeResult struct {
	at  time.Time
	err error
}

func (r writeResult) busy() bool {
	return r.err != nil && strings.Contains(strings.ToLower(r.err.Error()), "locked")
}

// TestBatteryJudgesOneInstant is the amendment's obligation 2: a writer
// arriving between two rules of the full battery — right after R1's live
// serialization pass, the pass whose tear the task measured — either waits
// until the whole battery is over or ends BUSY. The two halves of the
// verdict therefore describe one instant.
func TestBatteryJudgesOneInstant(t *testing.T) {
	dir := newTracker(t)
	dbPath := filepath.Join(dir, dbFile)

	attempting := make(chan struct{})
	written := make(chan writeResult, 1)
	var once sync.Once
	afterRule = func(rule string) {
		if rule != "R1" {
			return
		}
		once.Do(func() {
			go func() {
				db, err := schema.OpenWrite(dbPath)
				if err != nil {
					written <- writeResult{err: err}
					return
				}
				defer func() { _ = db.Close() }()
				close(attempting)
				_, err = db.ExecContext(context.Background(),
					`INSERT INTO tasks (title, created_at, updated_at) VALUES ('mid-battery', 'd', 'd')`)
				written <- writeResult{at: time.Now(), err: err}
			}()
			<-attempting
			// A grace so the writer is genuinely blocked on the lock rather
			// than merely scheduled.
			time.Sleep(50 * time.Millisecond)
		})
	}
	// The battery's end is taken while its read transaction is still open.
	// Taken after Run returns it would be later than the lock's release, and
	// a writer that waited correctly and committed in between would read as
	// one that landed inside.
	var batteryEnded time.Time
	beforeClose = func() { batteryEnded = time.Now() }
	t.Cleanup(func() { afterRule, beforeClose = nil, nil })

	rep, err := Run(t.Context(), dir, Full)
	if err != nil {
		t.Fatalf("verify.Run: %v", err)
	}
	if len(rep.Red) != 0 {
		t.Fatalf("a clean tracker produced red findings: %v", rep.Red)
	}
	if batteryEnded.IsZero() {
		t.Fatal("the battery never reached its closing seam")
	}

	got := <-written
	switch {
	case got.busy():
		// Accepted: the writer met the battery's SHARED lock and refused.
	case got.err != nil:
		t.Fatalf("the concurrent write failed for another reason: %v", got.err)
	case got.at.Before(batteryEnded):
		t.Fatalf("a write landed INSIDE the battery (at %v, battery ended %v)", got.at, batteryEnded)
	}
}

// TestR1NestedPassKeepsItsOwnConnection is obligation 8: R1 check 2 rebuilds
// the tracked dump into a private temp database and re-serializes it on that
// database's OWN read pool, never on the live pass's transaction. A refactor
// that folded the private rebuild into the live pass would deadlock the
// battery against itself; here it simply runs, and a full verify over a
// clean tracker completes with the check having executed.
func TestR1NestedPassKeepsItsOwnConnection(t *testing.T) {
	dir := newTracker(t)

	// The pool below is the live one; the transaction is the live pass's.
	db, err := schema.OpenRead(filepath.Join(dir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	tx, err := schema.BeginRead(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()

	tracked, err := os.ReadFile(filepath.Join(dir, dumpFile))
	if err != nil {
		t.Fatal(err)
	}
	// reloadRedump takes no database handle at all: its whole point is that
	// the rebuilt file is private to this verify run and is opened here.
	v, err := reloadRedump(t.Context(), tracked)
	if err != nil {
		t.Fatalf("R1 check 2 inside the live transaction: %v", err)
	}
	if v != nil {
		t.Fatalf("clean tracker reported a round-trip defect: %v", *v)
	}

	// And the live transaction is still usable afterwards — the nested pass
	// neither consumed nor blocked it.
	var one int64
	if err := tx.QueryRowContext(t.Context(), `SELECT 1`).Scan(&one); err != nil {
		t.Fatalf("the live read transaction did not survive the nested pass: %v", err)
	}
}
