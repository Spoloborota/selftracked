package ref_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/ref"
)

func TestGrammar(t *testing.T) {
	t.Parallel()

	good := []struct {
		in   string
		want ref.Ref
	}{
		{"#14", ref.Ref{Kind: ref.Task, Task: 14}},
		{"14", ref.Ref{Kind: ref.Task, Task: 14}},
		{"epic:token-rotation", ref.Ref{Kind: ref.Epic, Epic: "token-rotation"}},
		{"epic:token-rotation/S2", ref.Ref{Kind: ref.Story, Epic: "token-rotation", Story: "S2"}},
		{"research:2026-03-05-options.md", ref.Ref{Kind: ref.Artifact, Class: "research", Rel: "2026-03-05-options.md"}},
		{"research@backend:2026-03-01-cache.md", ref.Ref{
			Kind: ref.Artifact, Class: "research", Scope: "backend", Rel: "2026-03-01-cache.md",
		}},
	}
	for _, tc := range good {
		got, err := ref.Parse(tc.in)
		if err != nil {
			t.Errorf("Parse(%q): %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Parse(%q) = %+v; want %+v", tc.in, got, tc.want)
		}
	}

	bad := []string{
		"",               // nothing
		"#",              // prefix without digits
		"#x",             // prefix with non-digits
		"0",              // ids start at 1
		"-3",             // a leading dash is never a reference
		"epic:",          // empty slug
		"epic:a/",        // empty story id
		"epic:a/2",       // story id without the S
		"epic:a/Sx",      // story id with non-digits
		"epic@x:a",       // epic takes no scope
		":path",          // empty class
		"class:",         // empty relpath
		"@scope:x",       // empty class, scoped
		"class@:x",       // empty scope
		"archive",        // §6.2 invariant: bare keywords never parse
		"unarchive",      // same
		"token-rotation", /* a slug without its epic: prefix */
	}
	for _, in := range bad {
		if got, err := ref.Parse(in); err == nil {
			t.Errorf("Parse(%q) = %+v; want a refusal", in, got)
		} else if !errors.Is(err, ref.ErrInvalid) {
			t.Errorf("Parse(%q) error %v is not ErrInvalid", in, err)
		}
	}
}

// TestPrefixedFormsTeachStoryShapes (task #323): a story written without its
// epic: prefix — `S2` or `SLUG/S2` — is refused with the same teaching suffix
// a bare slug gets; a token of neither shape gets none.
func TestPrefixedFormsTeachStoryShapes(t *testing.T) {
	t.Parallel()

	const suffix = " — an epic is epic:SLUG and a story is epic:SLUG/SID"
	for in, want := range map[string]bool{
		"token-rotation":    true,
		"S2":                true,
		"token-rotation/S2": true,
		"token-rotation/S":  false,
		"token-rotation/2":  false,
		"a/b/S2":            false,
		"Token/S2":          false,
		"S0":                false,
	} {
		_, err := ref.Parse(in)
		if err == nil {
			t.Errorf("Parse(%q): want a refusal", in)
			continue
		}
		if got := strings.HasSuffix(err.Error(), suffix); got != want {
			t.Errorf("Parse(%q) = %v; teaching suffix present %v, want %v", in, err, got, want)
		}
	}
}

func TestTaskRefRendering(t *testing.T) {
	t.Parallel()

	if got := ref.TaskRef(14); got != "#14" {
		t.Fatalf("TaskRef(14) = %q; want %q", got, "#14")
	}
}

// TestParseErrorsBoundTheEchoedToken is residue (2) of task #162: the
// reference doors that quote ref.Parse's error — show, edit, log, link,
// unlink — echo a token that is argv text of no fixed length arriving in a
// diagnostic another agent reads. The bound belongs here, in the one
// package those doors share, rather than at each door. (`taskID` composes
// its own refusal and bounds the token verb-side — S7 finding S7R-1.)
func TestParseErrorsBoundTheEchoedToken(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("z", 300)
	for _, in := range []string{
		long,        // no colon at all
		"#" + long,  // #-shaped but not #NN
		"#-" + long, // falls to the is-not-#NN branch: ParseInt
		// refuses non-digits and >19-digit values alike, so the positive-id
		// branch only ever sees tokens far under the clip (S7R-2)
		"epic:/" + long,       // empty slug
		"epic:a/" + long,      // a story id that is not S<number>
		"epic@" + long + ":x", // epic takes no scope
		long + "@:x",          // an empty scope
	} {
		_, err := ref.Parse(in)
		if err == nil {
			t.Errorf("Parse(%q): want a refusal", in)
			continue
		}
		if strings.Contains(err.Error(), long) {
			t.Errorf("Parse(<300 z's>) echoes the token unbounded: %v", err)
		}
		if !strings.Contains(err.Error(), "…") {
			t.Errorf("Parse(<300 z's>) = %v; a clipped echo marks the cut", err)
		}
	}
}
