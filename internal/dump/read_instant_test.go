package dump

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// The §3.1 read-side contract for the serializer lives in this file: one
// serialization pass reads ONE instant, and the transaction that buys that
// is closed before the verb writes its first output byte. The tests sit in
// package dump because both seams they drive are unexported by design —
// production carries no exported hook (amendment
// `a-durable-artifact-is-read-from-one-instant`).
//
// newTracker builds a real instance directory with one task in it and
// returns the instance dir. Every handle is closed before it returns, so
// nothing holds a lock the concurrency tests are about.
func newTracker(t *testing.T, root string) string {
	t.Helper()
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
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO tasks (title, created_at, updated_at) VALUES ('first', 'd', 'd')`); err != nil {
		t.Fatal(err)
	}
	return dir
}

// writeOnce runs a complete short-lived write verb — open with the write
// pragmas, insert, close — and reports when the insert returned and with
// what error. A BUSY is a legitimate outcome: it is what §3.1 says a writer
// meets while a reader holds the pass.
func writeOnce(t *testing.T, dbPath string, attempting chan<- struct{}, done chan<- writeResult) {
	t.Helper()
	go func() {
		db, err := schema.OpenWrite(dbPath)
		if err != nil {
			done <- writeResult{err: err}
			return
		}
		defer func() { _ = db.Close() }()
		close(attempting)
		_, err = db.ExecContext(context.Background(),
			`INSERT INTO tasks (title, created_at, updated_at) VALUES ('second', 'd', 'd')`)
		done <- writeResult{at: time.Now(), err: err}
	}()
}

type writeResult struct {
	at  time.Time
	err error
}

// busy reports whether the writer was refused the lock rather than granted
// it — the other accepted outcome of the same contract.
func (r writeResult) busy() bool {
	return r.err != nil && strings.Contains(strings.ToLower(r.err.Error()), "locked")
}

// TestSerializePassReadsOneInstant is the seam test of the amendment's
// obligation 1: a writer that arrives between two of the pass's table reads
// either waits until the pass is over or ends BUSY, and the header's
// high-water can therefore never disagree with the rows the same pass
// serialized. Without the read transaction the writer lands between the
// header and the tasks table, which is the tear the task measured.
func TestSerializePassReadsOneInstant(t *testing.T) {
	root := t.TempDir()
	dir := newTracker(t, root)
	dbPath := filepath.Join(dir, dbFile)

	db, err := schema.OpenRead(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	attempting := make(chan struct{})
	written := make(chan writeResult, 1)
	var once sync.Once
	// The seam fires after `meta`, the first table — so a writer landing
	// there would land after the header and before `tasks`, the exact
	// ordering that tears the high-water away from the rows.
	afterTable = func(name string) {
		if name != "meta" {
			return
		}
		once.Do(func() {
			writeOnce(t, dbPath, attempting, written)
			<-attempting
			// A grace so the writer is genuinely blocked on the lock rather
			// than merely scheduled; the assertions below do not depend on
			// its length, only on the ordering it makes observable.
			time.Sleep(50 * time.Millisecond)
		})
	}
	t.Cleanup(func() { afterTable = nil })

	tx, err := schema.BeginRead(t.Context(), db)
	if err != nil {
		t.Fatalf("BeginRead: %v", err)
	}
	text, err := Serialize(t.Context(), tx)
	passEnded := time.Now()
	if err != nil {
		t.Fatalf("Serialize: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("Rollback: %v", err)
	}

	got := <-written
	switch {
	case got.busy():
		// Accepted: the writer met the SHARED lock and refused honestly.
	case got.err != nil:
		t.Fatalf("the concurrent write failed for another reason: %v", got.err)
	case got.at.Before(passEnded):
		t.Fatalf("a write landed INSIDE the serialization pass (at %v, pass ended %v)", got.at, passEnded)
	}

	// The tear itself, asserted on the bytes: the header's tasks high-water
	// equals the number of task rows the same pass serialized.
	header, _, _ := strings.Cut(string(text), "\n")
	if !strings.Contains(header, "tasks=1") {
		t.Fatalf("header high-water moved inside the pass: %q", header)
	}
	if n := strings.Count(string(text), "\nINSERT INTO tasks "); n != 1 {
		t.Fatalf("the pass serialized %d task rows against a high-water of 1", n)
	}
}

// TestReadTransactionClosesBeforeAnyOutput is obligation 7: the read
// transaction is gone at the point the verb branches into its output, so
// the SHARED lock's cost is bounded by the read and never by a slow
// consumer of the dump's stream.
func TestReadTransactionClosesBeforeAnyOutput(t *testing.T) {
	root := t.TempDir()
	newTracker(t, root)
	t.Chdir(root)

	var closed, wroteNothing bool
	var out bytes.Buffer
	afterReadClose = func(tx *sql.Tx) {
		// An attempted use of a closed transaction fails; a live one would
		// answer. This runs before the output branch, and the stream below
		// is still empty at that moment.
		var n int64
		closed = tx.QueryRowContext(context.Background(), `SELECT 1`).Scan(&n) != nil
		wroteNothing = out.Len() == 0
	}
	t.Cleanup(func() { afterReadClose = nil })

	if err := run(&cli.Env{Stdout: &out, Stderr: &bytes.Buffer{}}, true); err != nil {
		t.Fatalf("dump --stdout: %v", err)
	}
	if !closed {
		t.Fatal("the read transaction was still usable when the verb reached its output branch")
	}
	if !wroteNothing {
		t.Fatal("output bytes had already been written when the transaction closed")
	}
	if out.Len() == 0 {
		t.Fatal("the verb wrote no dump at all")
	}
}
