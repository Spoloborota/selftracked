package verb

import (
	"errors"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// TestPathsMoveValidatesTheNewRoot binds the two write paths into
// path_dictionary.root to one validation. `paths set` has always run the root
// through validateText; `paths move` writes the same column and did not, so a
// control byte could enter the dictionary — and from there the dump, a
// filesystem path, and a git argv — through the move door only.
func TestPathsMoveValidatesTheNewRoot(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}
	if err := pathsSet(env, []string{"research", "docs/research"}, false, ""); err != nil {
		t.Fatal(err)
	}
	err := pathsMove(env, []string{"research", "docs/bad\x1besc"}, false)
	if err == nil {
		t.Fatal("paths move accepted a control byte in the new root; want a refusal")
	}
	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "control-chars" {
		t.Fatalf("want a control-chars refusal, got %v", err)
	}
}

// TestEveryRootDoorRefusesABackslash walks the amendment
// `path-roots-refuse-backslash` (task #149) across all three doors that write
// `path_dictionary.root`. The bound lives in internal/pathroot, which the
// doors share, so the assertion that matters is that no door has its own
// copy: a root carrying a backslash anywhere is refused by `paths set`,
// `paths move` and `import` alike, with the `containment` code the other
// three §5.2 shapes already use.
//
// `a\b` is one segment on unix and two on Windows, and the stored
// forward-slash form cannot tell the readings apart — which is what makes it
// a portability defect rather than a taste one, and why it is refused rather
// than normalised.
func TestEveryRootDoorRefusesABackslash(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}
	if err := pathsSet(env, []string{"bs", "work/ok"}, false, ""); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		door string
		body func() error
	}{
		{"paths set", func() error { return pathsSet(env, []string{"bs2", `a\b`}, false, "") }},
		{"paths move", func() error { return pathsMove(env, []string{"bs", `x\y`}, false) }},
		{"import", func() error {
			return importOnce(t, dir, `{"paths":[{"class":"imp","scope":"","root":"p\\q"}]}`, true)
		}},
	} {
		t.Run(tc.door, func(t *testing.T) {
			err := tc.body()
			if err == nil {
				t.Fatalf("%s accepted a backslash in a root; want a refusal", tc.door)
			}
			var coded *cli.CodedError
			if !errors.As(err, &coded) || coded.Code != "containment" {
				t.Fatalf("%s: want a containment refusal, got %v", tc.door, err)
			}
			if !strings.Contains(coded.Message, "backslash") {
				t.Fatalf("%s: the refusal must name the shape, got %q", tc.door, coded.Message)
			}
		})
	}

	// The in-bound root the first door DID accept is still the stored one:
	// the new shape refuses, it does not rewrite.
	if got := queryString(t, openInstance(t, dir),
		`SELECT root FROM path_dictionary WHERE class='bs'`); got != "work/ok" {
		t.Fatalf("the refused moves must leave the incumbent root; got %q", got)
	}
}

// TestPathsPositionalMeetsTheControlCharGate is unit support for the
// TC-REG-11 fixture (task #105): the fixture walks the doors end to end
// through the binary, and this table pins §8.1's boundary on the
// CLASS[@SCOPE] positional and on `link`'s artifact reference, where posing
// each rune through a script line costs a scenario apiece.
//
// The boundary is asserted in both directions on purpose. §8.1 refuses runes
// below 0x20 and DEL — not "unprintable" — so a gate that also refused
// U+0080 or U+2028 would be a second defect at the same door, and one that
// no dump reload would ever catch.
func TestPathsPositionalMeetsTheControlCharGate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		token   string
		refused bool
	}{
		{"tab", "cls\tx", true},
		{"newline", "cls\nx", true},
		{"del", "cls\x7fx", true},
		{"unit separator, the top of the low range", "cls\x1fx", true},
		{"nul", "cls\x00x", true},
		{"escape, the byte that reaches a terminal", "cls\x1b[2Jx", true},
		{"space, the first rune above the low range", "cls x", false},
		{"tilde, the last rune below DEL", "cls~x", false},
		{"U+0080, a C1 control 8.1 does not name", "cls\u0080x", false},
		{"U+2028, a separator the dump grammar carries", "cls\u2028x", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, classErr := classScope(tc.token)
			_, refErr := artifactRef("run:" + tc.token + ".txt")
			for door, err := range map[string]error{
				"CLASS[@SCOPE]":         classErr,
				"class[@scope]:relpath": refErr,
			} {
				if !tc.refused {
					if err != nil {
						t.Fatalf("%s refused %q, which §8.1 admits: %v", door, tc.token, err)
					}

					continue
				}
				var coded *cli.CodedError
				if !errors.As(err, &coded) || coded.Code != "control-chars" {
					t.Fatalf("%s: want a control-chars refusal of %q, got %v", door, tc.token, err)
				}
				// The refusal names the code point and never echoes the
				// byte: its reader is another agent's terminal.
				if strings.ContainsAny(coded.Message, "\x00\t\n\x1b\x1f\x7f") {
					t.Fatalf("%s: the refusal echoed the control byte: %q", door, coded.Message)
				}
			}
		})
	}
}

type nopWriter struct{}

func (*nopWriter) Write(p []byte) (int, error) { return len(p), nil }
