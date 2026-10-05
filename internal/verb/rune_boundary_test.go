package verb

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// TC-REG-13 (#107): `bounded` used to cut an edit's operands at a fixed
// BYTE offset (editPrefix = 40) with a byte-wise length guard and a
// byte-wise slice, so a value whose multi-byte rune straddled that offset
// was severed mid-rune and a lone lead byte reached the events row's
// `detail`. That column is serialized into `dump.sql` and rendered into
// `STATE.md`, and both are git-tracked and contractually UTF-8
// (spec:§8.1) — while `verify` reports no violation, `load --force`
// replays the bytes unchanged, and the pre-commit hook performs no
// encoding check, so nothing in the system would have said so.
//
// The assertion is deliberately made on the FILES, through the verbs,
// and not on the helper: a rune-safe `bounded` proved by a unit test on
// `bounded` would still be a claim about a helper, whereas #107's damage
// is defined at the two artifacts. `create` seeds the prior value so the
// edit truncates BOTH operands — the old side is bounded too (§5.9).
//
// Every value here is built from THREE-byte runes: byte 40 falls INSIDE
// a rune (13×3 = 39), which is what makes a byte-wise cut invalid. A
// two-byte rune would land the cut exactly on a boundary and the test
// would pass against the defect. They are geometric symbols rather than
// letters of some script because the property under test is a byte
// width, and a tracked file in this repository carries no non-English
// text.
func TestEditThroughTheVerbsKeepsTheDerivedPairValidUTF8(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	oldTitle := strings.Repeat("★", editPrefix+5)
	newTitle := strings.Repeat("◆", editPrefix+5)
	newNote := strings.Repeat("●", editPrefix+5)

	runVerb(t, "create", "--title", oldTitle)
	runVerb(t, "edit", "#1", "--title", newTitle, "--note", newNote)

	dumpText := readDerived(t, filepath.Join(dir, instanceDir, dumpFile))
	stateText := readDerived(t, filepath.Join(dir, instanceDir, stateFile))

	if !utf8.ValidString(dumpText) {
		t.Error("the regenerated dump.sql is not valid UTF-8")
	}
	if !utf8.ValidString(stateText) {
		t.Error("the regenerated STATE.md is not valid UTF-8")
	}

	// Not only valid, but cut where §5.9 says: the preceding rune
	// boundary, keeping editPrefix whole runes on each operand. A cut that
	// dropped the straddling rune's bytes altogether would also be valid
	// UTF-8, so validity alone does not pin the contract.
	want := "title: " + strings.Repeat("★", editPrefix) + "…→" + strings.Repeat("◆", editPrefix) + "…" +
		"; note: →" + strings.Repeat("●", editPrefix) + "…"
	if !strings.Contains(dumpText, want) {
		t.Errorf("dump.sql does not carry the rune-bounded detail\nwant substring %q", want)
	}
	if !strings.Contains(stateText, want) {
		t.Errorf("STATE.md does not carry the rune-bounded detail\nwant substring %q", want)
	}
}

// runVerb dispatches one invocation through the real registry — the
// closed verb set of Verbs(), registered exactly as main registers it —
// so the path under test is the CLI's, flag parsing and write pipeline
// included, not a hand-called mutation helper.
func runVerb(t *testing.T, argv ...string) {
	t.Helper()

	reg := &cli.Registry{}
	for _, v := range Verbs() {
		if err := reg.Register(v); err != nil {
			t.Fatalf("register %q: %v", v.Name, err)
		}
	}
	var out, errOut strings.Builder
	if code := cli.Run(reg, &cli.Env{Stdout: &out, Stderr: &errOut}, argv); code != 0 {
		t.Fatalf("%v exited %d: %s", argv, code, errOut.String())
	}
}

// readDerived reads one half of the derived pair, failing the test if the
// verb tail never wrote it.
func readDerived(t *testing.T, path string) string {
	t.Helper()

	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(body)
}
