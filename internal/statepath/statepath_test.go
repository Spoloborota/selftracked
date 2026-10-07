package statepath_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Spoloborota/selftracked/internal/statepath"
)

const generated = "# Project state\n\n" + statepath.Marker + "; do not hand-edit.\n"

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func tracker(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, ".selftracked")
	if err := os.Mkdir(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	return root, dir
}

// TestResolveOrder pins the three steps of the rule: the instance's file
// first, a generated root file second, the instance by default.
func TestResolveOrder(t *testing.T) {
	t.Parallel()
	root, dir := tracker(t)
	inst := filepath.Join(dir, statepath.File)
	rootFile := filepath.Join(root, statepath.File)

	if got := statepath.Resolve(dir); got != inst {
		t.Fatalf("empty tracker: resolved %q, want the instance %q", got, inst)
	}
	write(t, rootFile, generated)
	if got := statepath.Resolve(dir); got != rootFile {
		t.Fatalf("generated root file alone: resolved %q, want %q", got, rootFile)
	}
	write(t, inst, generated)
	if got := statepath.Resolve(dir); got != inst {
		t.Fatalf("both present: resolved %q, want the instance %q", got, inst)
	}
	if got := statepath.Unread(dir); got != rootFile {
		t.Fatalf("both present: Unread %q, want the root copy %q", got, rootFile)
	}
}

// TestForeignRootFileIsNeverRead: a root STATE.md without the marker is the
// adopter's own — not resolved, not named as a second copy.
func TestForeignRootFileIsNeverRead(t *testing.T) {
	t.Parallel()
	root, dir := tracker(t)
	rootFile := filepath.Join(root, statepath.File)
	write(t, rootFile, "# My own notes\n\nnothing generated here\n")
	if got, inst := statepath.Resolve(dir), filepath.Join(dir, statepath.File); got != inst {
		t.Fatalf("foreign root file: resolved %q, want the instance %q", got, inst)
	}
	write(t, filepath.Join(dir, statepath.File), generated)
	if got := statepath.Unread(dir); got != "" {
		t.Fatalf("foreign root file beside the instance's: Unread %q, want none", got)
	}
}

// TestGeneratedReadsThePrefixPastBlankLines: the marker is a prefix of the
// first non-blank line after the title; a marker on the title line, a file
// of one line, a directory and a missing file are not generated.
func TestGeneratedReadsThePrefixPastBlankLines(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	cases := map[string]struct {
		text string
		want bool
	}{
		"rendered":            {generated, true},
		"no blank line":       {"# t\n" + statepath.Marker + " x\n", true},
		"many blank lines":    {"# t\n\n\n\n" + statepath.Marker + "\n", true},
		"marker on title":     {statepath.Marker + "\n", false},
		"marker third":        {"# t\nsomething\n" + statepath.Marker + "\n", false},
		"empty":               {"", false},
		"foreign":             {"# t\n\nhand-written\n", false},
		"marker not a prefix": {"# t\n\n  " + statepath.Marker + "\n", false},
		"blank first line":    {"\n# t\n\n" + statepath.Marker + "\n", true},
		"byte order mark":     {"\xef\xbb\xbf# t\n\n" + statepath.Marker + "\n", true},
		"crlf":                {"# t\r\n\r\n" + statepath.Marker + " x\r\n", true},
	}
	for name, c := range cases {
		path := filepath.Join(root, name)
		write(t, path, c.text)
		if got := statepath.Generated(path); got != c.want {
			t.Errorf("%s: Generated=%v, want %v", name, got, c.want)
		}
	}
	if statepath.Generated(filepath.Join(root, "missing")) {
		t.Error("a missing file must not be generated")
	}
	if statepath.Generated(root) {
		t.Error("a directory must not be generated")
	}
}

// TestRelativeDirStaysRelative: a relative instance directory resolves to a
// relative path — `state` prints it, and the pre-commit stages it from the
// repository root.
func TestRelativeDirStaysRelative(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if err := os.Mkdir(".selftracked", 0o750); err != nil {
		t.Fatal(err)
	}
	if got := statepath.Resolve(".selftracked"); got != filepath.Join(".selftracked", statepath.File) {
		t.Fatalf("resolved %q", got)
	}
	write(t, statepath.File, generated)
	if got := statepath.Resolve(".selftracked"); got != statepath.File {
		t.Fatalf("generated root file: resolved %q, want %q", got, statepath.File)
	}
}
