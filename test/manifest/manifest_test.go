// Package manifest_test is the gate over test/expected-fail.txt.
//
// It is the machine half of docs/v0-refactoring-testing-spec.md section 5:
// the manifest lists the case ids still expected to fail, and this gate reads
// each listed id in one of the three states the specification defines —
// OUTSTANDING (no authored test carries the id yet: tolerated, counted, and
// reported, because authored coverage grows batch by batch), or covered by an
// authored test, whose pass/fail inversion is applied at run time by
// test/expectfail, not here. Refusal fires in exactly one case: a manifest id
// that matches no `pending` or `regression` row in docs/v0-test-design.md.
//
// The gate lives in its own directory under test/ rather than beside the
// helper: it is a check over tracked files, not a library, and keeping it out
// of package expectfail stops the helper's own tests from being able to reach
// the gate's internals. It runs as part of `go test ./...`, so `make gates`
// carries it through the `test` target with no extra step.
package manifest_test

import (
	"bufio"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/test/expectfail"
)

// designRelPath is the test design, the manifest's authority for which ids
// exist and which class they carry.
const designRelPath = "docs/v0-test-design.md"

// designCells is the six-cell shape of a case row: id, target, class,
// vehicle, case, cites.
const designCells = 6

var (
	caseRowID = regexp.MustCompile(`^TC-[A-Z]+-\d+$`)
	caseToken = regexp.MustCompile(`TC-[A-Z]+-\d+`)
)

var errBadRow = errors.New("case row does not have six cells")

// parseDesign reads the design document and returns every case id with its
// class. The cell split mirrors scripts/check-test-design.py, escaped pipes
// included, so the two gates cannot disagree about what a row says.
func parseDesign(path string) (map[string]string, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open design: %w", err)
	}
	defer func() { _ = fh.Close() }()

	classes := make(map[string]string)
	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for line := 1; sc.Scan(); line++ {
		text := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(text, "|") {
			continue
		}
		cells := splitRow(text)
		if len(cells) == 0 || !caseRowID.MatchString(cells[0]) {
			continue
		}
		if len(cells) != designCells {
			return nil, fmt.Errorf("%s:%d: %s: %w", path, line, cells[0], errBadRow)
		}
		classes[cells[0]] = cells[2]
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read design: %w", err)
	}

	return classes, nil
}

// splitRow splits a markdown table row into its trimmed cells, honouring the
// `\|` escape the design uses inside case text.
func splitRow(line string) []string {
	const sentinel = "\x00"
	parts := strings.Split(strings.Trim(strings.ReplaceAll(line, `\|`, sentinel), "|"), "|")
	cells := make([]string, 0, len(parts))
	for _, p := range parts {
		cells = append(cells, strings.ReplaceAll(strings.TrimSpace(p), sentinel, `\|`))
	}

	return cells
}

// scanAuthored walks the test sources and returns, per case id, the
// repository-relative files whose text carries the id's token.
//
// The walk is deterministic (filepath.WalkDir visits lexically) and covers
// exactly two roots: test/, whose Go sources and txtar scenarios are all test
// material, and internal/, where a file counts only if it is a `_test.go` or
// lives under a `testdata` directory. The manifest itself is a .txt under
// test/ and is therefore never scanned — a file that lists every id would
// otherwise report every id as covered.
func scanAuthored(root string) (map[string][]string, error) {
	authored := make(map[string][]string)
	for _, sub := range []string{"test", "internal"} {
		base := filepath.Join(root, sub)
		err := filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !scannable(sub, path) {
				return nil
			}
			body, readErr := os.ReadFile(path)
			if readErr != nil {
				return fmt.Errorf("read %s: %w", path, readErr)
			}
			rel, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return fmt.Errorf("relativise %s: %w", path, relErr)
			}
			for _, id := range caseToken.FindAllString(string(body), -1) {
				if !slices.Contains(authored[id], rel) {
					authored[id] = append(authored[id], rel)
				}
			}

			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", base, err)
		}
	}

	return authored, nil
}

// scannable states which files under a root count as authored test material.
func scannable(sub, path string) bool {
	name := filepath.Base(path)
	if sub == "test" {
		return strings.HasSuffix(name, ".go") || strings.HasSuffix(name, ".txtar")
	}
	if strings.HasSuffix(name, "_test.go") {
		return true
	}

	return slices.Contains(strings.Split(filepath.ToSlash(path), "/"), "testdata")
}

// report is the three-state reading of one manifest against one design.
type report struct {
	// outstanding: listed, no authored test yet. Tolerated and counted.
	outstanding []string
	// covered: listed and carried by at least one authored test, whose
	// verdict test/expectfail inverts at run time.
	covered []string
	// unknown: listed but matching no pending/regression design row. The
	// only refusal.
	unknown []string
}

// classify applies section 5's rule to one manifest.
func classify(ids []string, classes map[string]string, authored map[string][]string) report {
	var out report
	for _, id := range ids {
		class, known := classes[id]
		if !known || (class != "pending" && class != "regression") {
			out.unknown = append(out.unknown, id)

			continue
		}
		if len(authored[id]) == 0 {
			out.outstanding = append(out.outstanding, id)

			continue
		}
		out.covered = append(out.covered, id)
	}

	return out
}

// TestManifestGate is the gate itself: it reads the tracked manifest against
// the tracked design and the authored test sources, refuses an id that no
// design row backs, and reports the outstanding count.
func TestManifestGate(t *testing.T) {
	t.Parallel()

	root := expectfail.RepoRoot()
	ids, err := expectfail.IDs()
	require.NoError(t, err, "the tracked manifest must parse")
	// An EMPTY manifest is the terminal state, not a failure: the file is
	// seeded with every pending and regression id and shrinks as landings
	// delete theirs, so the last flip empties it. The gate asserted
	// non-emptiness until B6-L7B flipped the last two ids (#108's TC-REG-14
	// and #98's TC-REG-06) — an assertion that would have turned the
	// backlog's completion into a red suite. What the gate still refuses is
	// an id no design row backs; zero ids trivially satisfy that, and the
	// count is reported below either way.

	classes, err := parseDesign(filepath.Join(root, filepath.FromSlash(designRelPath)))
	require.NoError(t, err)

	authored, err := scanAuthored(root)
	require.NoError(t, err)

	rep := classify(ids, classes, authored)
	assert.Empty(t, rep.unknown,
		"manifest ids matching no pending/regression row in %s", designRelPath)
	t.Logf("expected-fail manifest: %d listed, %d outstanding (no authored test yet), %d covered",
		len(ids), len(rep.outstanding), len(rep.covered))
}

// TestManifestIsASubsetOfTheDesignsPendingAndRegressionRows states the
// subset assertion separately from the gate's report. Subset, not equality:
// the manifest is seeded with every pending and regression id and shrinks as
// landings delete theirs, so it may never exceed the design and may never
// name a row of another class.
func TestManifestIsASubsetOfTheDesignsPendingAndRegressionRows(t *testing.T) {
	t.Parallel()

	root := expectfail.RepoRoot()
	ids, err := expectfail.IDs()
	require.NoError(t, err)

	classes, err := parseDesign(filepath.Join(root, filepath.FromSlash(designRelPath)))
	require.NoError(t, err)

	var expected []string
	for id, class := range classes {
		if class == "pending" || class == "regression" {
			expected = append(expected, id)
		}
	}
	require.NotEmpty(t, expected)

	for _, id := range ids {
		assert.Contains(t, []string{"pending", "regression"}, classes[id],
			"%s: manifest id must name a pending or regression design row", id)
	}
	assert.LessOrEqual(t, len(ids), len(expected), "the manifest cannot exceed its design source")
}

// TestGateRefusesAManifestIDWithNoDesignRow is the red fixture for the one
// refusal: it plants an id that no design row backs into a temp manifest and
// asserts the gate reports it. Without this, a gate that never refuses and a
// gate that cannot refuse look identical from a green run.
func TestGateRefusesAManifestIDWithNoDesignRow(t *testing.T) {
	t.Parallel()

	root := expectfail.RepoRoot()
	classes, err := parseDesign(filepath.Join(root, filepath.FromSlash(designRelPath)))
	require.NoError(t, err)

	backed := firstManifestEligible(t, classes)
	planted := plant("NOSUCH", 99)
	require.NotContains(t, classes, planted, "the planted id must be absent from the design")

	manifest := writeManifest(t, backed, planted)
	ids, err := expectfail.ParseFile(manifest)
	require.NoError(t, err)

	rep := classify(ids, classes, map[string][]string{})
	assert.Equal(t, []string{planted}, rep.unknown, "the planted id is the refusal")
	assert.Equal(t, []string{backed}, rep.outstanding, "the backed id stays tolerated")

	// The same planting against a today-true class is refused too: only
	// pending and regression rows may be listed.
	contract := firstOfClass(t, classes, "contract")
	repContract := classify([]string{contract}, classes, map[string][]string{})
	assert.Equal(t, []string{contract}, repContract.unknown,
		"a contract-class id has no business in the manifest")
}

// TestGateReportsAStaleManifestWhenAListedTestPasses is the red fixture for
// the inversion: it plants an id in a temp manifest, runs a body that PASSES
// under it, and asserts the helper's verdict is the stale state carrying the
// documented message. The verdict is read rather than suffered, so the gate's
// own suite stays green while proving the gate bites.
func TestGateReportsAStaleManifestWhenAListedTestPasses(t *testing.T) {
	t.Parallel()

	planted := plant("STALE", 1)
	manifest := writeManifest(t, planted)
	ids, err := expectfail.ParseFile(manifest)
	require.NoError(t, err)
	require.Equal(t, []string{planted}, ids)

	listed := slices.Contains(ids, planted)
	require.True(t, listed)

	assert.Equal(t, expectfail.Stale, expectfail.Decide(listed, false),
		"a listed id whose test passes is the stale state")
	assert.Equal(t, expectfail.Expected, expectfail.Decide(listed, true),
		"a listed id whose test fails is the expected state")
	assert.Contains(t, expectfail.StaleMessage, "delete the id at the fixing landing",
		"the stale failure names its remedy")
}

// firstManifestEligible returns a real design id the manifest may legitimately
// list — a `pending` row when one exists, else a `regression` one. Both
// classes are eligible and the fixture needs only that the id is BACKED, but
// `pending` is a class that empties: every pending row is a landed
// amendment's contract waiting for its code, and design revision 16 flipped
// the last of them. A fixture that demanded a pending row would then fail for
// the one reason that is not a defect — the backlog it samples having been
// finished. `regression` cannot empty the same way while §10's rows stand.
func firstManifestEligible(t *testing.T, classes map[string]string) string {
	t.Helper()

	for _, class := range []string{"pending", "regression"} {
		if slices.Contains(slices.Collect(maps.Values(classes)), class) {
			return firstOfClass(t, classes, class)
		}
	}
	require.Fail(t, "the design has neither a pending nor a regression row to sample")

	return ""
}

// firstOfClass returns the lexically first design id of the given class, so a
// fixture cites a real row without hard-coding one that a landing may re-class.
func firstOfClass(t *testing.T, classes map[string]string, class string) string {
	t.Helper()

	var found []string
	for id, k := range classes {
		if k == class {
			found = append(found, id)
		}
	}
	require.NotEmpty(t, found, "no %s row in the design", class)
	slices.Sort(found)

	return found[0]
}

// writeManifest builds a throwaway manifest in the test's temp dir.
func writeManifest(t *testing.T, ids ...string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "expected-fail.txt")
	body := "# fixture manifest, not the tracked one\n" + strings.Join(ids, "\n") + "\n"
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))

	return path
}

// plant builds a case id at run time. No literal TC-<SECTION>-<n> token may
// appear in this file: scanAuthored scans test sources for those tokens, and
// a fixture's planted sample is not an authored test.
func plant(section string, n int) string {
	return fmt.Sprintf("TC-%s-%02d", section, n)
}
