// Package expectfail inverts the verdict of a test that asserts a contract
// the shipped binary does not keep yet.
//
// The acceptance wiring of docs/v0-refactoring-testing-spec.md section 5
// gives every `pending` and `regression` case in docs/v0-test-design.md a
// case id, and lists the ids still expected to fail in the tracked manifest
// test/expected-fail.txt. A test that carries such an id calls Run, which
// reads the manifest once and, while the id is listed, converts the test's
// FAILURE into a pass and its PASS into a failure — an unexpected pass means
// the landing that fixed the code forgot to delete the id.
//
// Multi-test conjunction: several tests may carry one listed case id, and the
// expectation applies to their conjunction — ALL of them must fail, and any
// one of them passing is the stale-manifest failure. Run needs no coordination
// to give that: it is applied per test, so every failing test is green on its
// own and the first passing one turns red on its own, which is exactly the
// conjunction. One test carries at most one case id.
//
// The package lives under test/ rather than internal/ because it exists only
// for tests; internal/ packages are importable by production code, and this
// one imports "testing".
package expectfail

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
)

// StaleMessage is the failure a listed id's passing test reports. It names
// the remedy because the reader of a red suite is the agent landing the fix.
const StaleMessage = "unexpected pass: stale manifest — delete the id at the fixing landing"

// ManifestRelPath is the tracked manifest's path from the repository root.
const ManifestRelPath = "test/expected-fail.txt"

// caseID is the case-id token shape the design and the manifest share.
var caseID = regexp.MustCompile(`^TC-[A-Z]+-\d+$`)

var (
	errBadID  = errors.New("not a TC-<SECTION>-<n> case id")
	errRepeat = errors.New("repeated case id")
)

// Verdict is the three-state rule's outcome for one inverted run.
type Verdict int

const (
	// Unchanged means the id is not listed: the body's own outcome stands.
	Unchanged Verdict = iota
	// Expected means the id is listed and the body failed — the green state.
	Expected
	// Stale means the id is listed and the body passed — the manifest is stale.
	Stale
)

// String names the verdict for a test log.
func (v Verdict) String() string {
	switch v {
	case Unchanged:
		return "unchanged"
	case Expected:
		return "expected-failure"
	case Stale:
		return "stale-manifest"
	default:
		return fmt.Sprintf("Verdict(%d)", int(v))
	}
}

// Decide applies the three-state rule. It is a pure function so a gate
// fixture can prove the inversion bites without a self-failing test.
func Decide(listed, innerFailed bool) Verdict {
	if !listed {
		return Unchanged
	}
	if innerFailed {
		return Expected
	}

	return Stale
}

// Parse reads a manifest body and returns its ids in file order. Blank lines
// and lines whose first non-space character is `#` are ignored; anything else
// must be a bare case id, and a repeat is an error — a manifest that lists an
// id twice has already lost track of its own contents.
func Parse(r io.Reader) ([]string, error) {
	var ids []string
	seen := make(map[string]bool)
	sc := bufio.NewScanner(r)
	for line := 1; sc.Scan(); line++ {
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		if !caseID.MatchString(text) {
			return nil, fmt.Errorf("line %d: %q: %w", line, text, errBadID)
		}
		if seen[text] {
			return nil, fmt.Errorf("line %d: %q: %w", line, text, errRepeat)
		}
		seen[text] = true
		ids = append(ids, text)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}

	return ids, nil
}

// ParseFile reads and parses the manifest at path.
func ParseFile(path string) ([]string, error) {
	fh, err := os.Open(path) //nolint:gosec // the path is a build-time constant under the repository root.
	if err != nil {
		return nil, fmt.Errorf("open manifest: %w", err)
	}
	defer func() { _ = fh.Close() }()

	return Parse(fh)
}

// RepoRoot is this package's repository root, derived from the compiled-in
// source path rather than from the process's working directory, which
// `go test` sets to each package's own directory.
func RepoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ".."
	}

	return filepath.Join(filepath.Dir(file), "..", "..")
}

// ManifestPath is the tracked manifest's absolute path.
func ManifestPath() string {
	return filepath.Join(RepoRoot(), filepath.FromSlash(ManifestRelPath))
}

var manifest struct {
	once sync.Once
	ids  []string
	set  map[string]bool
	err  error
}

// load reads the tracked manifest exactly once per test binary.
func load() (map[string]bool, error) {
	manifest.once.Do(func() {
		ids, err := ParseFile(ManifestPath())
		if err != nil {
			manifest.err = err

			return
		}
		manifest.ids = ids
		manifest.set = make(map[string]bool, len(ids))
		for _, id := range ids {
			manifest.set[id] = true
		}
	})

	return manifest.set, manifest.err
}

// IDs returns the tracked manifest's ids in file order.
func IDs() ([]string, error) {
	if _, err := load(); err != nil {
		return nil, err
	}

	return append([]string(nil), manifest.ids...), nil
}

// Listed reports whether the tracked manifest lists id.
func Listed(id string) (bool, error) {
	set, err := load()
	if err != nil {
		return false, err
	}

	return set[id], nil
}

// reporter is the slice of *testing.T that Run reports its verdict through.
// It exists so the helper's own tests can observe the verdict Run applies
// instead of suffering it.
type reporter interface {
	Helper()
	Logf(format string, args ...any)
	Errorf(format string, args ...any)
	Fail()
	FailNow()
}

// outcome is what a body did when it ran under a recorder.
type outcome struct {
	failed  bool
	fatal   bool
	skipped bool
}

// recorder is a testing.TB that records failures instead of applying them.
// It embeds the real *testing.T so logging, Cleanup, TempDir and the rest
// keep working, and so it satisfies testing.TB's unexported method.
type recorder struct {
	*testing.T

	mu  sync.Mutex
	out outcome
}

func (r *recorder) Fail() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.out.failed = true
}

func (r *recorder) FailNow() {
	r.mu.Lock()
	r.out.failed = true
	r.out.fatal = true
	r.mu.Unlock()
	runtime.Goexit()
}

func (r *recorder) Failed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.out.failed
}

func (r *recorder) Error(args ...any) {
	r.Helper()
	r.Log(args...)
	r.Fail()
}

func (r *recorder) Errorf(format string, args ...any) {
	r.Helper()
	r.Logf(format, args...)
	r.Fail()
}

func (r *recorder) Fatal(args ...any) {
	r.Helper()
	r.Log(args...)
	r.FailNow()
}

func (r *recorder) Fatalf(format string, args ...any) {
	r.Helper()
	r.Logf(format, args...)
	r.FailNow()
}

// snapshot reads the recorded outcome under the lock.
func (r *recorder) snapshot() outcome {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.out
}

// exec runs body against a recorder in its own goroutine and reports what it
// did. The goroutine is what makes Fatal/FailNow work: those end a body with
// runtime.Goexit, and only a goroutine of its own can be ended. A panic
// counts as a failure — a pending test that panics has still not passed.
//
// The body must not call Parallel: it does not run on the test's goroutine.
func exec(t *testing.T, body func(tb testing.TB)) outcome {
	t.Helper()
	rec := &recorder{T: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if p := recover(); p != nil {
				rec.Logf("panic under expect-fail: %v\n%s", p, debug.Stack())
				rec.mu.Lock()
				rec.out.failed = true
				rec.out.fatal = true
				rec.mu.Unlock()
			}
		}()
		body(rec)
	}()
	<-done

	out := rec.snapshot()
	// A body that skipped ended the real test, not itself: the skip already
	// reached t, and there is no pass or failure left to invert.
	out.skipped = t.Skipped()

	return out
}

// apply turns a verdict into a verdict on rep. It is Run's tail, split out so
// the helper's tests can drive both branches without a failing suite.
func apply(rep reporter, id string, listed bool, out outcome) {
	rep.Helper()
	if out.skipped {
		return
	}
	switch Decide(listed, out.failed) {
	case Expected:
		rep.Logf("%s: expected failure (listed in %s)", id, ManifestRelPath)
	case Stale:
		rep.Errorf("%s: %s", id, StaleMessage)
	case Unchanged:
		if out.failed {
			rep.Fail()
			if out.fatal {
				rep.FailNow()
			}
		}
	}
}

// Run executes body as the test for case id, inverting its verdict while the
// id is listed in the tracked manifest.
//
// The body takes a testing.TB rather than a *testing.T because the inversion
// has to intercept the failure: a subtest's failure propagates to its parent
// and nothing can un-fail a *testing.T, so the body is handed a recorder that
// captures assertions instead of applying them. testify's require and assert
// take testing.TB, so their use is unchanged. Call t.Parallel before Run if
// the test is parallel — never inside body.
func Run(t *testing.T, id string, body func(tb testing.TB)) {
	t.Helper()
	if !caseID.MatchString(id) {
		t.Fatalf("expectfail: %q is %v", id, errBadID)
	}
	listed, err := Listed(id)
	if err != nil {
		t.Fatalf("expectfail: %v", err)
	}
	apply(t, id, listed, exec(t, body))
}
