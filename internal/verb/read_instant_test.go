package verb

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/state"
)

// The §3.1 read-side contract for this package's two passes lives in this
// file: prime's divergence report and the standalone state verb's STATE.md
// render each read ONE instant, and each closes the transaction that buys
// that before its first output byte. The tests sit in package verb because
// the seam they drive is unexported by design, and because internal/dump's
// own afterTable seam is package-private there and cannot be reached from
// here (amendment the-verdict-and-the-state-are-read-from-one-instant).

// residueTracker seeds a tracker in §8.4's crash-residue shape: one write
// through the pipeline, so the tracked dump byte-equals the database's
// serialization, and then a stale sidecar — the one state whose correct
// verdict is dump_divergence false and which is the ONLY state that reaches
// the serialization inside divergenceReport. It returns the tracked bytes,
// which the fixture holds static for the whole test.
func residueTracker(t *testing.T, dir string) []byte {
	t.Helper()
	seedInstance(t, dir)
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		if _, err := tx.ExecContext(context.Background(),
			`INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('first','OPEN','d','d')`); err != nil {
			return nil, err
		}
		return []Event{{Entity: "#1", Event: evCreate, Detail: "first"}}, nil
	})
	if err != nil {
		t.Fatalf("seed write: %v", err)
	}
	inst := filepath.Join(dir, instanceDir)
	tracked, err := os.ReadFile(filepath.Join(inst, dumpFile))
	if err != nil {
		t.Fatal(err)
	}
	// The sidecar alone goes stale: the dump and the database still agree.
	if err := dump.WriteSidecar(inst, []byte("a dump this tracker never had")); err != nil {
		t.Fatal(err)
	}
	return tracked
}

type writeResult struct {
	at  time.Time
	err error
}

// busy reports whether the writer was refused the lock rather than granted
// it — the other accepted outcome of §3.1's contract.
func (r writeResult) busy() bool {
	return r.err != nil && strings.Contains(strings.ToLower(r.err.Error()), "locked")
}

// concurrentWrite runs a complete short-lived writer — open with the write
// pragmas, insert a task and its event, close — and reports when the last
// statement returned and with what error. Both rows are inserted because a
// torn render is a MIXTURE of sections: the task moves the queue section and
// the event moves the recent-activity window, and a single-section write
// could not expose the tear.
func concurrentWrite(t *testing.T, dbPath string, attempting chan<- struct{}, done chan<- writeResult) {
	t.Helper()
	go func() {
		db, err := schema.OpenWrite(dbPath)
		if err != nil {
			done <- writeResult{err: err}
			return
		}
		defer func() { _ = db.Close() }()
		close(attempting)
		err = insertTaskAndEvent(context.Background(), db)
		done <- writeResult{at: time.Now(), err: err}
	}()
}

// insertTaskAndEvent is the concurrent writer's payload, shared by the
// goroutine above and by the pool controls, which run it synchronously.
func insertTaskAndEvent(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx,
		`INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('second','OPEN','d','d')`); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx,
		`INSERT INTO events (at, entity, event, detail) VALUES ('d','#2','create','second')`)
	return err
}

// stillBlocked asserts the writer is genuinely held by the SHARED lock at the
// moment the pass is about to run, rather than merely scheduled: neither
// outcome §3.1 allows can have arrived yet, because landing means the lock was
// free and BUSY takes the whole busy_timeout budget. Without this the pass
// could be racing an already-finished writer and the ordering below would be
// an accident.
func stillBlocked(t *testing.T, written chan writeResult) {
	t.Helper()
	select {
	case r := <-written:
		written <- r
		t.Errorf("the writer was not blocked by the read transaction: it finished before the pass (err=%v)", r.err)
	default:
	}
}

// landedInside reports the ordering failure §3.1 forbids: the writer was
// neither refused nor made to wait, but committed while the pass was running.
func landedInside(t *testing.T, got writeResult, passEnded time.Time, what string) {
	t.Helper()
	switch {
	case got.busy():
		// Accepted: the writer met the SHARED lock and refused honestly.
	case got.err != nil:
		t.Fatalf("the concurrent write failed for another reason: %v", got.err)
	case passEnded.IsZero():
		t.Fatalf("%s: the close seam never fired, so no pass boundary was observed", what)
	case got.at.Before(passEnded):
		t.Fatalf("%s: a write landed INSIDE the pass (at %v, pass ended %v)", what, got.at, passEnded)
	}
}

// TestPrimeDivergenceReportReadsOneInstant is obligation 1: a writer that
// arrives inside prime's divergence serialization either waits until the pass
// is over or ends BUSY, so the verdict the generated pre-commit refuses on
// describes one committed state. The pool control below is the other half:
// with no transaction the same pass composes bytes no committed state can
// produce, and the crash residue is reported as a divergence that is not
// there.
func TestPrimeDivergenceReportReadsOneInstant(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	residueTracker(t, dir)
	dbPath := filepath.Join(dir, instanceDir, dbFile)

	db, err := schema.OpenRead(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	attempting := make(chan struct{})
	written := make(chan writeResult, 1)
	var passEnded time.Time
	var points []string
	var once sync.Once
	readInstantSeam = func(point string, tx *sql.Tx) {
		points = append(points, point)
		switch point {
		case seamPrimeOpen:
			once.Do(func() {
				// Prime the SHARED lock with a read THROUGH the transaction —
				// the same lock the pass's first statement takes a moment
				// later. Without it the writer would meet a deferred
				// transaction that has read nothing, commit legally, and the
				// assertions below would assert nothing.
				var n int64
				if err := tx.QueryRowContext(context.Background(),
					`SELECT COUNT(*) FROM tasks`).Scan(&n); err != nil {
					t.Errorf("priming read through the transaction: %v", err)
					return
				}
				concurrentWrite(t, dbPath, attempting, written)
				<-attempting
				// A grace so the writer reaches the lock; nothing below
				// depends on its length, only on the ordering it makes
				// observable.
				time.Sleep(50 * time.Millisecond)
				stillBlocked(t, written)
			})
		case seamPrimeClosed:
			passEnded = time.Now()
		}
	}
	t.Cleanup(func() { readInstantSeam = nil })

	diverged, _, err := divergenceReport(context.Background(), db, instanceDir)
	if err != nil {
		t.Fatalf("divergenceReport: %v", err)
	}
	if diverged {
		t.Fatal("crash residue reported as a divergence: the pass read more than one instant")
	}
	if want := []string{seamPrimeOpen, seamPrimeClosed}; strings.Join(points, ",") != strings.Join(want, ",") {
		t.Fatalf("seam points %v, want %v", points, want)
	}
	landedInside(t, <-written, passEnded, "prime's divergence pass")
}

// TestPrimeDivergencePoolControlTears is obligation 1's negative control,
// driven deterministically rather than probabilistically: the same
// serialization run against the POOL, with a writer landing between the
// TABLES and the header, produces a dump whose tasks high-water disagrees
// with the rows the same pass serialized — bytes that equal no committed
// state — and which therefore differs from the tracked dump. That is the
// true the generated pre-commit turns into a non-bypassable abort.
//
// It is the negative control of the write pipeline's own divergence check
// too (task #217): that check runs the SAME pass over the SAME residue
// fixture, so a second copy of this test would prove nothing the first does
// not. What differs is only the consequence — there, torn bytes make
// divergenceCore refuse a legitimate write with `diverged`.
//
// The writer lands after the tasks table and before the header because from
// schema v2 the serializer builds the BODY first and prepends the header:
// the digest is taken over what follows the header line, so the header
// cannot be written before it exists (§8.1). The tear is the same tear,
// observed from the other side — the high-water is now the LATE read.
func TestPrimeDivergencePoolControlTears(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	tracked := residueTracker(t, dir)
	dbPath := filepath.Join(dir, instanceDir, dbFile)

	db, err := schema.OpenRead(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	// The header's three statements and the archive boundary are
	// QueryRowContext; every table read is QueryContext, in the serializer's
	// table order (dump.TableOrder). Landing the write before the read that
	// follows the tasks table puts it after the tasks rows were read and
	// before the header takes the high-water; the position is derived, not
	// counted by hand, so a reordered table list moves it with the order.
	afterTasks := slices.Index(dump.TableOrder(), "tasks") + 2
	q := &writeAtQuery{inner: db, at: afterTasks, dbPath: dbPath, t: t}
	regen, err := dump.Serialize(context.Background(), q)
	if err != nil {
		t.Fatalf("Serialize on the pool: %v", err)
	}
	if !q.fired {
		t.Fatal("the control never landed its write")
	}
	header, _, _ := strings.Cut(string(regen), "\n")
	if !strings.Contains(header, "tasks=2") {
		t.Fatalf("the control did not tear at the header: %q", header)
	}
	if n := strings.Count(string(regen), "\nINSERT INTO tasks "); n != 1 {
		t.Fatalf("the control serialized %d task rows against a high-water of 2", n)
	}
	if string(regen) == string(tracked) {
		t.Fatal("the torn pass matched the tracked dump, so the control proves nothing")
	}
}

// TestPrimeDivergenceTransactionClosesBeforeAnyOutput is obligation 2: at the
// point prime's pass is over the read transaction is ALREADY closed and the
// stream is still empty. Both halves at that one point, because either alone
// is satisfied by the wrong implementation — a closed transaction after the
// bytes were written, or an empty stream with the lock still held.
func TestPrimeDivergenceTransactionClosesBeforeAnyOutput(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	residueTracker(t, dir)

	var closed, wroteNothing, fired bool
	var out bytes.Buffer
	readInstantSeam = func(point string, tx *sql.Tx) {
		if point != seamPrimeClosed {
			return
		}
		fired = true
		// An attempted use of a closed transaction fails; a live one answers.
		var n int64
		closed = tx.QueryRowContext(context.Background(), `SELECT 1`).Scan(&n) != nil
		wroteNothing = out.Len() == 0
	}
	t.Cleanup(func() { readInstantSeam = nil })

	if err := primeRun(&cli.Env{Stdout: &out, Stderr: &bytes.Buffer{}, JSON: true}); err != nil {
		t.Fatalf("prime --json: %v", err)
	}
	if !fired {
		t.Fatal("prime never reached the divergence serialization")
	}
	if !closed {
		t.Fatal("the read transaction was still usable when the pass ended")
	}
	if !wroteNothing {
		t.Fatal("output bytes had already been written when the transaction closed")
	}
	if out.Len() == 0 {
		t.Fatal("the verb printed nothing at all")
	}
}

// TestStateRenderReadsOneInstant is obligation 3: the same shape over the
// render. The concurrent write moves TWO of the render's three sections at
// once, so a torn render would be visible as a mixture; STATE.md must
// byte-equal the render taken at the transaction's own instant.
func TestStateRenderReadsOneInstant(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	dbPath := filepath.Join(dir, instanceDir, dbFile)

	attempting := make(chan struct{})
	written := make(chan writeResult, 1)
	var passEnded time.Time
	var want []byte
	var once sync.Once
	readInstantSeam = func(point string, tx *sql.Tx) {
		switch point {
		case seamStateOpen:
			once.Do(func() {
				snapshot, err := state.Render(context.Background(), tx)
				if err != nil {
					t.Errorf("snapshot render through the transaction: %v", err)
					return
				}
				want = snapshot
				concurrentWrite(t, dbPath, attempting, written)
				<-attempting
				time.Sleep(50 * time.Millisecond)
				stillBlocked(t, written)
			})
		case seamStateClosed:
			passEnded = time.Now()
		}
	}
	t.Cleanup(func() { readInstantSeam = nil })

	if err := stateRun(&cli.Env{Stdout: os.Stderr, Stderr: os.Stderr}); err != nil {
		t.Fatalf("state: %v", err)
	}
	got, err := os.ReadFile(statePath(dir))
	if err != nil {
		t.Fatalf("STATE.md not written: %v", err)
	}
	if len(want) == 0 {
		t.Fatal("the open seam never took its snapshot")
	}
	if string(got) != string(want) {
		t.Fatalf("STATE.md does not byte-equal the render taken at the transaction's instant:\n got %q\nwant %q", got, want)
	}
	landedInside(t, <-written, passEnded, "the state verb's render")
}

// TestStateRenderPoolControlTears is obligation 3's negative control: the
// same render against the POOL, with the write landing between the task
// queue and the recent-activity window, produces bytes that match NEITHER
// the pre-write render nor the post-write one — the cross-section tear task
// #2 measured and left unfixed.
func TestStateRenderPoolControlTears(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	dbPath := filepath.Join(dir, instanceDir, dbFile)

	db, err := schema.OpenRead(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	before, err := state.Render(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	// Render issues one QueryContext per section: active epics, the task
	// queue, then recent activity. Landing the write before the third leaves
	// the queue counts describing one instant and the activity window
	// another.
	q := &writeAtQuery{inner: db, at: 3, dbPath: dbPath, t: t}
	torn, err := state.Render(ctx, q)
	if err != nil {
		t.Fatalf("Render on the pool: %v", err)
	}
	if !q.fired {
		t.Fatal("the control never landed its write")
	}
	after, err := state.Render(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if string(torn) == string(before) {
		t.Fatal("the torn render equals the pre-write render, so the control proves nothing")
	}
	if string(torn) == string(after) {
		t.Fatal("the torn render equals the post-write render, so the control proves nothing")
	}
}

// TestStateTransactionClosesBeforeStateMDIsWritten is obligation 4: at the
// point the render is over the transaction is unusable and STATE.md is still
// absent. The row without which a defer-only close would pass every other
// case in this file — it would hold the SHARED lock across a temp-file
// create, a write and a rename.
func TestStateTransactionClosesBeforeStateMDIsWritten(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	if _, err := os.Stat(statePath(dir)); err == nil {
		t.Fatal("the fixture already carries STATE.md, so its absence proves nothing")
	}

	var closed, noFile, fired bool
	readInstantSeam = func(point string, tx *sql.Tx) {
		if point != seamStateClosed {
			return
		}
		fired = true
		var n int64
		closed = tx.QueryRowContext(context.Background(), `SELECT 1`).Scan(&n) != nil
		_, err := os.Stat(statePath(dir))
		noFile = os.IsNotExist(err)
	}
	t.Cleanup(func() { readInstantSeam = nil })

	if err := stateRun(&cli.Env{Stdout: os.Stderr, Stderr: os.Stderr}); err != nil {
		t.Fatalf("state: %v", err)
	}
	if !fired {
		t.Fatal("the close seam never fired")
	}
	if !closed {
		t.Fatal("the read transaction was still usable when the render ended")
	}
	if !noFile {
		t.Fatal("STATE.md had already been written when the transaction closed")
	}
	if _, err := os.Stat(statePath(dir)); err != nil {
		t.Fatalf("the verb wrote no STATE.md at all: %v", err)
	}
}

// TestPrimeTakesNoReadTransactionWhenTheSidecarMatches is obligation 5, the
// cost bound in the other direction: with a matching sidecar the divergence
// report returns before touching the database, so the verb every agent
// session starts with takes no lock at all and a concurrent writer never
// waits. The test exists so a later refactor cannot hoist the transaction out
// of the mismatch branch.
func TestPrimeTakesNoReadTransactionWhenTheSidecarMatches(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir) // dump and sidecar agree: the matching branch
	dbPath := filepath.Join(dir, instanceDir, dbFile)

	var points []string
	readInstantSeam = func(point string, _ *sql.Tx) { points = append(points, point) }
	t.Cleanup(func() { readInstantSeam = nil })

	attempting := make(chan struct{})
	written := make(chan writeResult, 1)
	concurrentWrite(t, dbPath, attempting, written)
	<-attempting

	var out bytes.Buffer
	if err := primeRun(&cli.Env{Stdout: &out, Stderr: &bytes.Buffer{}, JSON: true}); err != nil {
		t.Fatalf("prime --json: %v", err)
	}
	if len(points) != 0 {
		t.Fatalf("prime opened a read transaction on the matching-sidecar branch: %v", points)
	}
	if got := <-written; got.err != nil {
		t.Fatalf("the concurrent write was made to wait or refused during a lock-free prime: %v", got.err)
	}
}

// writeAtQuery is the pool controls' driver: a schema.Queryer over the read
// pool that commits one concurrent write immediately before the nth
// QueryContext of the pass it wraps. It is what makes a tear DETERMINISTIC —
// the pool grants no lock, so the write lands where the control needs it —
// and it never wraps a transaction, which is the whole point of a control.
type writeAtQuery struct {
	inner  schema.Queryer
	at     int // the 1-based QueryContext call the write lands before
	dbPath string
	t      *testing.T
	calls  int
	fired  bool
}

func (w *writeAtQuery) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	w.calls++
	if w.calls == w.at {
		w.land(ctx)
	}
	return w.inner.QueryContext(ctx, query, args...)
}

func (w *writeAtQuery) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return w.inner.QueryRowContext(ctx, query, args...)
}

func (w *writeAtQuery) land(ctx context.Context) {
	w.t.Helper()
	db, err := schema.OpenWrite(w.dbPath)
	if err != nil {
		w.t.Errorf("control writer: %v", err)
		return
	}
	defer func() { _ = db.Close() }()
	if err := insertTaskAndEvent(ctx, db); err != nil {
		w.t.Errorf("control writer: %v", err)
		return
	}
	w.fired = true
}

// TestWriteDivergenceCheckReadsOneInstant is the same obligation on the write
// pipeline's own pre-write divergence check (task #217): a writer that
// arrives inside `divergenceCore`'s regeneration either waits until the pass
// is over or ends BUSY, so the verdict that decides whether this write is
// allowed at all describes one committed state. The close half is asserted at
// the same run: when the pass ends the transaction is already unusable, so
// the SHARED lock is back before the sidecar heal touches the filesystem and
// before the verb asks OpenWrite for the exclusive lock.
func TestWriteDivergenceCheckReadsOneInstant(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	residueTracker(t, dir)
	dbPath := filepath.Join(dir, instanceDir, dbFile)

	attempting := make(chan struct{})
	written := make(chan writeResult, 1)
	var passEnded time.Time
	var closed bool
	var points []string
	var once sync.Once
	readInstantSeam = func(point string, tx *sql.Tx) {
		points = append(points, point)
		switch point {
		case seamDivergenceOpen:
			once.Do(func() {
				// Prime the SHARED lock with a read THROUGH the transaction —
				// the same lock the pass's first statement takes a moment
				// later. Without it the writer would meet a deferred
				// transaction that has read nothing and commit legally.
				var n int64
				if err := tx.QueryRowContext(context.Background(),
					`SELECT COUNT(*) FROM tasks`).Scan(&n); err != nil {
					t.Errorf("priming read through the transaction: %v", err)
					return
				}
				concurrentWrite(t, dbPath, attempting, written)
				<-attempting
				// A grace so the writer reaches the lock; nothing below
				// depends on its length, only on the ordering it makes
				// observable.
				time.Sleep(50 * time.Millisecond)
				stillBlocked(t, written)
			})
		case seamDivergenceClosed:
			passEnded = time.Now()
			// An attempted use of a closed transaction fails; a live one
			// answers.
			var n int64
			closed = tx.QueryRowContext(context.Background(), `SELECT 1`).Scan(&n) != nil
		}
	}
	t.Cleanup(func() { readInstantSeam = nil })

	if err := divergenceCore(context.Background(), dbPath); err != nil {
		t.Fatalf("crash residue refused the write: the pass read more than one instant: %v", err)
	}
	if want := []string{seamDivergenceOpen, seamDivergenceClosed}; strings.Join(points, ",") != strings.Join(want, ",") {
		t.Fatalf("seam points %v, want %v", points, want)
	}
	if !closed {
		t.Fatal("the read transaction was still usable when the pass ended")
	}
	landedInside(t, <-written, passEnded, "the write pipeline's divergence check")
}

// TestWriteTakesNoReadTransactionWhenTheSidecarMatches is the cost bound in
// the other direction, and the row that keeps the fix off every ordinary
// write's hot path: with a sidecar that matches the tracked dump — the common
// case of every write verb — `divergenceCore` returns after two file reads
// and a hash compare, touching no database, so the seam never fires and a
// concurrent OpenWrite commit runs to completion without waiting and without
// BUSY. The test exists so a later refactor cannot hoist the transaction out
// of the mismatch branch and put a SHARED lock on every write.
func TestWriteTakesNoReadTransactionWhenTheSidecarMatches(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir) // dump and sidecar agree: the matching branch
	dbPath := filepath.Join(dir, instanceDir, dbFile)

	var points []string
	readInstantSeam = func(point string, _ *sql.Tx) { points = append(points, point) }
	t.Cleanup(func() { readInstantSeam = nil })

	attempting := make(chan struct{})
	written := make(chan writeResult, 1)
	concurrentWrite(t, dbPath, attempting, written)
	<-attempting

	if err := divergenceCore(context.Background(), dbPath); err != nil {
		t.Fatalf("divergenceCore on the matching branch: %v", err)
	}
	if len(points) != 0 {
		t.Fatalf("the divergence check opened a read transaction on the matching-sidecar branch: %v", points)
	}
	if got := <-written; got.err != nil {
		t.Fatalf("the concurrent write was made to wait or refused during a lock-free divergence check: %v", got.err)
	}
}
