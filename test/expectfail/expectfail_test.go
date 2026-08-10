// White-box tests for the inversion helper. They live in the package under
// test because the halves that must be driven without failing the suite —
// exec and apply — are deliberately unexported: a caller that could reach
// them could report a verdict the manifest never sanctioned.

package expectfail

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// plant builds a case id at run time. Nothing in this file may contain a
// literal TC-<SECTION>-<n> token: the manifest gate scans test sources for
// those tokens to decide which ids have an authored test, and a fixture's
// sample data is not an authored test.
func plant(section string, n int) string {
	return fmt.Sprintf("TC-%s-%02d", section, n)
}

// fakeReporter records what apply did instead of doing it.
type fakeReporter struct {
	logs      []string
	errs      []string
	failed    bool
	failedNow bool
}

func (f *fakeReporter) Helper() {}

func (f *fakeReporter) Logf(format string, args ...any) {
	f.logs = append(f.logs, fmt.Sprintf(format, args...))
}

func (f *fakeReporter) Errorf(format string, args ...any) {
	f.errs = append(f.errs, fmt.Sprintf(format, args...))
	f.failed = true
}

func (f *fakeReporter) Fail() { f.failed = true }

func (f *fakeReporter) FailNow() { f.failedNow = true }

func TestDecideAppliesTheThreeStateRule(t *testing.T) {
	t.Parallel()

	assert.Equal(t, Expected, Decide(true, true), "listed and failing is the green state")
	assert.Equal(t, Stale, Decide(true, false), "listed and passing is the red state")
	assert.Equal(t, Unchanged, Decide(false, true), "unlisted keeps its own failure")
	assert.Equal(t, Unchanged, Decide(false, false), "unlisted keeps its own pass")
	assert.Equal(t, "stale-manifest", Stale.String())
}

// TestExecCapturesBothOutcomes is the "both ways" test of the capture half:
// a body that fails must be recorded as failed without failing this test, and
// a body that passes must be recorded as passing.
func TestExecCapturesBothOutcomes(t *testing.T) {
	t.Parallel()

	failing := exec(t, func(tb testing.TB) {
		tb.Helper()
		tb.Errorf("deliberate failure inside an expect-fail body")
	})
	assert.True(t, failing.failed, "an Errorf body must record a failure")
	assert.False(t, failing.fatal, "Errorf is not fatal")
	assert.False(t, t.Failed(), "the captured failure must not reach the real test")

	passing := exec(t, func(tb testing.TB) { tb.Helper(); tb.Log("a body that asserts nothing") })
	assert.False(t, passing.failed, "a body that asserts nothing passes")

	fatal := exec(t, func(tb testing.TB) {
		tb.Helper()
		tb.Fatalf("deliberate fatal inside an expect-fail body")
		tb.Errorf("unreachable: Fatalf must end the body")
	})
	assert.True(t, fatal.failed)
	assert.True(t, fatal.fatal, "Fatalf must end the body through Goexit")

	panicking := exec(t, func(tb testing.TB) {
		tb.Helper()
		tb.Log("about to panic")
		panic("deliberate panic inside an expect-fail body")
	})
	assert.True(t, panicking.failed, "a panicking body has not passed")

	// require lives on testing.TB, so the real assertion vocabulary works.
	viaRequire := exec(t, func(tb testing.TB) {
		tb.Helper()
		require.Equal(tb, 1, 2, "deliberate require failure")
	})
	assert.True(t, viaRequire.failed, "require must reach the recorder")
	assert.False(t, t.Failed(), "no captured failure may reach the real test")
}

// TestApplyBothWays drives the tail: a listed id that failed is silent, and a
// listed id that passed reports the stale-manifest failure by name.
func TestApplyBothWays(t *testing.T) {
	t.Parallel()

	id := plant("FIXTURE", 1)

	green := &fakeReporter{}
	apply(green, id, true, outcome{failed: true})
	assert.False(t, green.failed, "a listed id whose test fails is green")
	assert.NotEmpty(t, green.logs, "the green state is reported in the log")

	red := &fakeReporter{}
	apply(red, id, true, outcome{failed: false})
	assert.True(t, red.failed, "a listed id whose test passes is red")
	require.Len(t, red.errs, 1)
	assert.Contains(t, red.errs[0], StaleMessage)
	assert.Contains(t, red.errs[0], id, "the failure names the id to delete")

	unlistedFail := &fakeReporter{}
	apply(unlistedFail, id, false, outcome{failed: true, fatal: true})
	assert.True(t, unlistedFail.failed, "an unlisted id keeps its failure")
	assert.True(t, unlistedFail.failedNow, "a fatal body stays fatal")

	unlistedPass := &fakeReporter{}
	apply(unlistedPass, id, false, outcome{failed: false})
	assert.False(t, unlistedPass.failed, "an unlisted id keeps its pass")

	skipped := &fakeReporter{}
	apply(skipped, id, true, outcome{failed: false, skipped: true})
	assert.False(t, skipped.failed, "a skipped body is neither pass nor failure")
}

func TestParseIgnoresCommentsAndBlanks(t *testing.T) {
	t.Parallel()

	a, b, c := plant("EPIC", 28), plant("REG", 1), plant("REG", 2)
	ids, err := Parse(strings.NewReader("# header\n\n" + a + "\n  \n  " + b + "  \n#" + c + "\n"))
	require.NoError(t, err)
	assert.Equal(t, []string{a, b}, ids)
}

func TestParseRefusesMalformedAndRepeatedIDs(t *testing.T) {
	t.Parallel()

	_, err := Parse(strings.NewReader(plant("EPIC", 28) + "\nnot an id\n"))
	require.ErrorIs(t, err, errBadID)

	_, err = Parse(strings.NewReader(plant("EPIC", 28) + "\n" + plant("EPIC", 28) + "\n"))
	require.ErrorIs(t, err, errRepeat)
}

func TestParseFileReadsATempManifest(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "expected-fail.txt")
	id := plant("REG", 24)
	require.NoError(t, os.WriteFile(path, []byte("# planted\n"+id+"\n"), 0o600))

	ids, err := ParseFile(path)
	require.NoError(t, err)
	assert.Equal(t, []string{id}, ids)
}

// TestTrackedManifestLoadsOnce pins the shipped manifest's reachability: the
// path is derived from the source location, so a `go test ./...` run from any
// directory resolves it.
//
// It tolerates an EMPTY tracked manifest, which is the file's terminal state
// — one id per case still expected to fail, deleted as landings fix them, so
// the last flip empties it (B6-L7B deleted the last two). Reachability is
// what this test pins, and it is proven by the parse succeeding and by the
// negative lookup below; the positive lookup is exercised only while there
// is an id to look up, and a fixture manifest covers it unconditionally
// above.
func TestTrackedManifestLoadsOnce(t *testing.T) {
	t.Parallel()

	ids, err := IDs()
	require.NoError(t, err)

	if len(ids) > 0 {
		listed, err := Listed(ids[0])
		require.NoError(t, err)
		assert.True(t, listed)
	}

	absent, err := Listed(plant("NOSUCH", 99))
	require.NoError(t, err)
	assert.False(t, absent)
}

// TestRunPassesThroughAnUnlistedGreenTest is the one end-to-end exercise of
// Run that a green suite can contain: an id the manifest does not list, whose
// body passes, must leave the test passing.
func TestRunPassesThroughAnUnlistedGreenTest(t *testing.T) {
	t.Parallel()

	Run(t, plant("NOSUCH", 99), func(tb testing.TB) {
		tb.Helper()
		tb.Log("an unlisted body runs normally")
	})
}
