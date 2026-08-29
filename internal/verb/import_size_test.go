package verb

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// The amendment `import-bounds-the-corpus-it-reads`. `readCorpusFile` ended
// in an unbounded read on both platforms — io.ReadAll on unix, os.ReadFile
// off it — so `--file` pointed at an endless source was read into one []byte
// until the allocator gave up. The read now stops one byte past
// corpusSizeCap and readCorpus refuses the over-bound case.
//
// The file carries NO build tag: readCorpusFile has the same signature in
// both variants, so these rows exercise whichever one the platform compiled.
// The one leg that needs a source with no declared size skips itself where
// /dev/fd is absent.
//
// Every leg lowers corpusSizeCap for its duration, so no test in this package
// allocates 64 MiB to prove an off-by-one. That is why none of them is
// parallel: the cap is package-level state.

// testCorpusCap is the lowered bound. It is larger than one page and not a
// round power of two, so an off-by-one in either direction is visible in the
// byte counts the legs assert.
const testCorpusCap = 4097

// lowerCorpusCap lowers corpusSizeCap for the test's duration and restores it
// afterwards, whatever the test does.
func lowerCorpusCap(t *testing.T, n int) {
	t.Helper()

	prev := corpusSizeCap
	corpusSizeCap = n
	t.Cleanup(func() { corpusSizeCap = prev })
}

// writeSizedCorpus writes a file of exactly n bytes whose content is valid
// UTF-8 and carries a marker no refusal message may repeat.
func writeSizedCorpus(t *testing.T, dir, name string, n int) string {
	t.Helper()

	const marker = "ZZ-corpus-content-marker-ZZ"
	body := make([]byte, 0, n)
	body = append(body, marker...)
	for len(body) < n {
		body = append(body, 'x')
	}
	body = body[:n]

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

// sizeRefusal asserts a `too-large` verb-body refusal and returns its message.
func sizeRefusal(t *testing.T, err error) string {
	t.Helper()

	var ce *cli.CodedError
	if !errors.As(err, &ce) {
		t.Fatalf("want a %q refusal, got %v", "too-large", err)
	}
	if ce.Code != "too-large" {
		t.Fatalf("code = %q, want %q (message: %q)", ce.Code, "too-large", ce.Message)
	}
	if ce.Status != refusal {
		t.Fatalf("status = %d, want %d (§6.1 fixes a verb-body refusal at 1)", ce.Status, refusal)
	}
	return ce.Message
}

// TC-IMP-100. The bound, both sides of it, and the proof that it lives in the
// READ. A file of exactly corpusSizeCap bytes is accepted by readCorpus and
// falls through to the judgements below it; a file of corpusSizeCap+1 bytes
// is refused `too-large` at exit 1, the message naming the bound in bytes and
// the path and no byte of the content. The third leg is the one a check
// placed AFTER an unbounded read would also pass and this one does not:
// readCorpusFile hands back at most corpusSizeCap+1 bytes for a file many
// times the bound, which is what makes the allocation finite.
func TestImportCorpusSizeBound(t *testing.T) {
	dir := t.TempDir()
	lowerCorpusCap(t, testCorpusCap)

	atCap := writeSizedCorpus(t, dir, "at-cap.md", corpusSizeCap)
	overCap := writeSizedCorpus(t, dir, "over-cap.md", corpusSizeCap+1)
	farOver := writeSizedCorpus(t, dir, "far-over.md", corpusSizeCap*4)

	t.Run("exactly the bound is accepted", func(t *testing.T) {
		data, err := readCorpus(atCap)
		if err != nil {
			t.Fatalf("a corpus of exactly the bound must reach the judgements below "+
				"the read: %v", err)
		}
		if len(data) != corpusSizeCap {
			t.Fatalf("len(data) = %d, want %d", len(data), corpusSizeCap)
		}
	})

	t.Run("one byte past the bound is refused", func(t *testing.T) {
		_, err := readCorpus(overCap)
		msg := sizeRefusal(t, err)
		if !strings.Contains(msg, strconv.Itoa(corpusSizeCap)) {
			t.Fatalf("the message must name the bound in bytes, got %q", msg)
		}
		if !strings.Contains(msg, bounded(overCap)) {
			t.Fatalf("the message must name the corpus path bounded, got %q", msg)
		}
		if strings.Contains(msg, "ZZ-corpus-content-marker-ZZ") {
			t.Fatalf("the message must carry no byte of the content, got %q", msg)
		}
	})

	t.Run("the read itself stops one byte past the bound", func(t *testing.T) {
		data, err := readCorpusFile(atCap)
		if err != nil {
			t.Fatalf("readCorpusFile(at cap): %v", err)
		}
		if len(data) != corpusSizeCap {
			t.Fatalf("len = %d, want %d for a file of exactly the bound", len(data), corpusSizeCap)
		}

		data, err = readCorpusFile(farOver)
		if err != nil {
			t.Fatalf("readCorpusFile(far over cap): %v", err)
		}
		if len(data) != corpusSizeCap+1 {
			t.Fatalf("len = %d, want %d: the limit is on the READ, so a file of %d bytes "+
				"must not be read whole", len(data), corpusSizeCap+1, corpusSizeCap*4)
		}
	})

	t.Run("the verb surfaces the refusal", func(t *testing.T) {
		t.Chdir(dir)
		seedInstance(t, dir)

		e := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
		sizeRefusal(t, runImport(e, overCap, "", false))
	})
}

// TC-IMP-101. The row that discriminates a bounded READ from a Stat-based
// size cap: the same over-bound content delivered through a /dev/fd entry of
// an in-process os.Pipe — the process-substitution shape TC-IMP-86 already
// uses, reachable without a shell — is refused exactly as a regular file is.
// A size pre-check passes this leg silently, the source declaring no size.
func TestImportCorpusSizeBoundOnSourceWithoutDeclaredSize(t *testing.T) {
	if _, err := os.Stat("/dev/fd"); err != nil {
		t.Skip("/dev/fd is absent on this platform; the regular-file legs still bind")
	}
	lowerCorpusCap(t, testCorpusCap)

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer func() { _ = r.Close() }()

	// Written from a goroutine because the content is larger than a pipe
	// buffer on some platforms, so the write blocks until the read drains it.
	body := strings.Repeat("y", corpusSizeCap*4)
	go func() {
		_, _ = w.WriteString(body)
		_ = w.Close()
	}()

	path := fmt.Sprintf("/dev/fd/%d", r.Fd())
	msg := sizeRefusal(t, mustFailReadCorpus(t, path))
	if !strings.Contains(msg, strconv.Itoa(corpusSizeCap)) {
		t.Fatalf("the message must name the bound in bytes, got %q", msg)
	}
}

// mustFailReadCorpus runs readCorpus for a path expected to be refused.
func mustFailReadCorpus(t *testing.T, path string) error {
	t.Helper()

	_, err := readCorpus(path)
	if err == nil {
		t.Fatalf("readCorpus(%s) must refuse an over-bound source", path)
	}
	return err
}
