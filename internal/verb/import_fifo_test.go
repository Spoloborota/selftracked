//go:build unix

package verb

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// The amendment `import-opens-the-corpus-before-it-reads-it`. `readCorpus`
// used one blocking call for both the open and the content, and on unix
// opening a FIFO read-only without O_NONBLOCK blocks in open(2) until a
// writer attaches — with no timeout, no signal handling and no cancellation.
// `import --file <fifo>` therefore never reached the parser and never exited.
//
// The whole file carries `//go:build unix` rather than a runtime GOOS check,
// because that is the mechanism the code under test uses: the test cannot
// exist where the helper it exercises does not, and `mkfifo` is a unix call.
//
// Every FIFO below is created under the test's own temporary directory and is
// unstuck at cleanup, so a failing run leaves no reader parked in open(2).

// fifoCorpus is the smallest corpus that imports: one task, no epic, no
// worklog. It is JSON, so the reader is chosen from the bytes and not from
// the pipe's name (parseCorpus's `looksJSON` branch).
const fifoCorpus = `{"tasks":[{"title":"a task the pipe carried","status":"OPEN","date":"2026-01-02"}]}`

// newFIFO makes a FIFO under dir and registers the cleanup that guarantees no
// reader is left blocked: opening the write end non-blocking succeeds exactly
// when a reader is parked in open(2) and releases it, and fails with ENXIO —
// harmlessly — when none is.
func newFIFO(t *testing.T, dir, name string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatalf("mkfifo %s: %v", path, err)
	}
	t.Cleanup(func() {
		if w, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			_ = w.Close()
		}
		_ = os.Remove(path)
	})
	return path
}

// importPath runs the verb against an already-seeded instance for a path the
// test built itself — a FIFO or a /dev/fd entry, neither of which can be
// written with os.WriteFile the way importCorpus writes its corpora.
func importPath(t *testing.T, path string) error {
	t.Helper()

	e := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	return runImport(e, path, "", false)
}

// requireRefusal asserts the refusal's code and exit status and returns its
// message, so each row below can then say what the message must contain.
func requireRefusal(t *testing.T, err error, wantCode string) string {
	t.Helper()

	var ce *cli.CodedError
	if !errors.As(err, &ce) {
		t.Fatalf("want a %q refusal, got %v", wantCode, err)
	}
	if ce.Code != wantCode {
		t.Fatalf("code = %q, want %q (message: %q)", ce.Code, wantCode, ce.Message)
	}
	if ce.Status != refusal {
		t.Fatalf("status = %d, want %d (§6.1 fixes a verb-body refusal at 1)", ce.Status, refusal)
	}
	return ce.Message
}

// TC-IMP-84. The defect itself: a FIFO with no writer. The verb must answer
// with the EXISTING empty-corpus refusal — no new code, no new message — and
// it must ANSWER AT ALL, which is what the bound enforces. The bound is 2 s
// and not the ~70 µs the open actually costs: this row is a hang detector,
// and a microsecond assertion would be a timing benchmark that goes red on a
// loaded runner for reasons that have nothing to do with the door. No context
// is plumbed through runImport, so the bound is a goroutine plus a select.
func TestImportFIFOWithoutWriterRefusesWithinBound(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	path := newFIFO(t, dir, "corpus.json")

	done := make(chan error, 1)
	go func() { done <- importPath(t, path) }()

	select {
	case err := <-done:
		msg := requireRefusal(t, err, "format")
		if !strings.Contains(msg, "no md-table section was recognized") {
			t.Fatalf("a drained pipe must land in the empty-corpus refusal, got %q", msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("import --file <writer-less FIFO> did not return within 2s: the corpus is " +
			"still being opened blocking, so the verb waits for a writer that will never attach")
	}
}

// TC-IMP-85. The row that discriminates the correct implementation from the
// two wrong ones: a FIFO whose writer is attached BEFORE the verb opens and
// writes only after a delay. A descriptor left non-blocking either returns
// EAGAIN here (os.OpenFile with the flag kept) or, handed to the runtime
// poller, does not wake at all (syscall.Open + os.NewFile) — both measured.
// Only clearing the flag after the open reads the whole content.
//
// The write end is obtained by first parking a read end open, because
// O_WRONLY on a FIFO blocks until a reader appears; that parked descriptor is
// never read from, so every byte written reaches the verb.
func TestImportFIFOWithAttachedWriterImports(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	path := newFIFO(t, dir, "corpus.json")

	park, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatalf("park a reader on the FIFO: %v", err)
	}
	defer func() { _ = park.Close() }()

	w, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("attach a writer to the FIFO: %v", err)
	}
	go func() {
		time.Sleep(100 * time.Millisecond)
		_, _ = w.WriteString(fifoCorpus)
		_ = w.Close()
	}()

	done := make(chan error, 1)
	go func() { done <- importPath(t, path) }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("a FIFO whose writer is attached must be read to its end, however slowly "+
				"it is filled: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("import --file <FIFO with a slow writer> did not return: the descriptor is " +
			"registered with the runtime poller and never woke")
	}
}

// TC-IMP-86. The sources a Stat-based refusal of non-regular files would have
// broken, and the two refusals that must not move. The /dev/fd leg is the
// process-substitution shape (`<(…)`) reached without a shell, over an
// in-process os.Pipe. The other two legs compare the `not-found` message
// against an os.ReadFile CONTROL on the same path rather than against a
// hard-coded string, which is what pins "byte-identical" instead of
// "byte-identical as of the day this was written".
func TestImportReadsNonRegularSourcesAndKeepsErrorTexts(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	t.Run("dev/fd of an in-process pipe imports", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe: %v", err)
		}
		defer func() { _ = r.Close() }()
		go func() {
			_, _ = w.WriteString(fifoCorpus)
			_ = w.Close()
		}()

		path := fmt.Sprintf("/dev/fd/%d", r.Fd())
		if err := importPath(t, path); err != nil {
			t.Fatalf("process substitution is a supported corpus source; a kind check would "+
				"have refused it: %v", err)
		}
	})

	// The control legs run against paths no import can consume, so they only
	// ever reach readCorpus's `not-found` refusal.
	for name, path := range map[string]string{
		"a missing path": filepath.Join(dir, "nosuch.json"),
		"a directory":    dir,
	} {
		t.Run(name+" refuses with os.ReadFile's own text", func(t *testing.T) {
			_, control := os.ReadFile(path)
			if control == nil {
				t.Fatalf("the control must fail for %s", path)
			}
			msg := requireRefusal(t, importPath(t, path), codeNotFound)
			want := fmt.Sprintf("cannot read %s: %v", path, control)
			if msg != want {
				t.Fatalf("the refusal's text moved:\n got %q\nwant %q", msg, want)
			}
		})
	}
}

// TC-IMP-87. The one behaviour this amendment CREATES, pinned so a later
// reader does not file it as a bug: a writer that attaches AFTER the open
// reads as an empty corpus rather than as a wait. That is the shape of "does
// not block" and not a defect in it — the refusal is loud, exits 1 and names
// the file, so the race is visible and the run retryable.
func TestImportFIFOLateWriterReadsAsEmpty(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	path := newFIFO(t, dir, "corpus.json")

	// The writer is started only after the verb has returned, so its attach
	// is unambiguously later than the open. Starting it concurrently would
	// make the row a race rather than an assertion.
	err := importPath(t, path)
	msg := requireRefusal(t, err, "format")
	if !strings.Contains(msg, "no md-table section was recognized") {
		t.Fatalf("a writer that attaches after the open must read as an empty corpus, got %q", msg)
	}
	if !strings.Contains(msg, filepath.Base(path)) {
		t.Fatalf("the refusal must name the corpus file so the race is visible: %q", msg)
	}
}

// TC-IMP-114. The amendment `import-gives-up-on-a-source-that-stops`, at the
// door an operator actually meets: a FIFO whose writer is attached BEFORE the
// verb and never writes. The open succeeds, the read starts and never
// finishes, so no refusal this door already carries names it — the verb
// refuses `{"code":"timeout"}` at exit 1, the message naming the corpus path
// and the idle bound and nothing of the content. The outer bound is 5 s and
// not the lowered 1 s the refusal costs: this row is a hang detector, as
// TC-IMP-84's 2 s bound is, and not a timing benchmark.
func TestImportFIFOStalledWriterRefusesTimeout(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	lowerCorpusReadIdle(t)

	path := newFIFO(t, dir, "corpus.fifo")

	// The write end is obtained by first parking a read end open, because
	// O_WRONLY on a FIFO blocks until a reader appears; that parked descriptor
	// is never read from, and the writer never writes. Closing the write end
	// at cleanup is what lets the reader this leg strands see EOF and exit
	// before the test binary does — after a verb-body refusal the process ends
	// and collects it, and in a test the process does not.
	park, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatalf("park a reader on the FIFO: %v", err)
	}
	defer func() { _ = park.Close() }()

	w, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("attach a writer to the FIFO: %v", err)
	}
	t.Cleanup(func() { _ = w.Close() })

	// Imported by its base name from the instance's own directory, so §11.1's
	// render bound leaves the path whole and the assertion below is about the
	// message and not about the length of a temporary directory's path.
	arg := filepath.Base(path)

	done := make(chan error, 1)
	go func() { done <- importPath(t, arg) }()

	select {
	case err := <-done:
		msg := requireRefusal(t, err, "timeout")
		if !strings.Contains(msg, arg) {
			t.Fatalf("the refusal must name the corpus path, got %q", msg)
		}
		if !strings.Contains(msg, corpusReadIdle.String()) {
			t.Fatalf("the refusal must name the idle bound %s, got %q", corpusReadIdle, msg)
		}
	case <-time.After(testCorpusGuard):
		t.Fatalf("import --file <FIFO whose writer never writes> did not return within %s: "+
			"the corpus read is bounded in bytes and in nothing else, so a source that is "+
			"open and not delivering holds the verb forever", testCorpusGuard)
	}
}

// TC-IMP-115. The second door: a source with no name. A `/dev/fd/<n>` of an
// in-process os.Pipe whose writer emits a partial md-table corpus and then
// holds the pipe open — the process-substitution shape reached without a
// shell, the vehicle TC-IMP-86 and TC-IMP-101 already use — meets the same
// `timeout` refusal. The bound is therefore a property of the READ and not of
// FIFOs, and the message carries no byte of the partial content.
func TestImportStalledSourceWithoutNameRefusesTimeout(t *testing.T) {
	if _, err := os.Stat("/dev/fd"); err != nil {
		t.Skip("/dev/fd is absent on this platform; the FIFO row still binds")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	lowerCorpusReadIdle(t)

	const marker = "ZZ-corpus-content-marker-ZZ"

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	// Both ends at cleanup: closing the write end is what releases the reader
	// this leg strands, exactly as the FIFO row above releases its own.
	t.Cleanup(func() { _ = r.Close() })
	t.Cleanup(func() { _ = w.Close() })

	if _, err := w.WriteString("## tasks\n| id | title | status |\n|---|---|---|\n" +
		marker + "\n"); err != nil {
		t.Fatalf("write the partial corpus: %v", err)
	}

	path := fmt.Sprintf("/dev/fd/%d", r.Fd())

	done := make(chan error, 1)
	go func() { done <- importPath(t, path) }()

	select {
	case err := <-done:
		msg := requireRefusal(t, err, "timeout")
		if !strings.Contains(msg, path) {
			t.Fatalf("the refusal must name the corpus path, got %q", msg)
		}
		if !strings.Contains(msg, corpusReadIdle.String()) {
			t.Fatalf("the refusal must name the idle bound %s, got %q", corpusReadIdle, msg)
		}
		if strings.Contains(msg, marker) {
			t.Fatalf("the refusal must carry no byte of the content, got %q", msg)
		}
	case <-time.After(testCorpusGuard):
		t.Fatalf("import --file /dev/fd/<n> of a stalled pipe did not return within %s: "+
			"the idle bound must reach a source that declares no name and no size",
			testCorpusGuard)
	}
}
