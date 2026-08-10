package pathroot_test

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/pathroot"
)

// TestBoundClassifiesEveryShape pins §5.2's three refusal shapes and the
// accepted side, on the CLEANED value: the bound is a property of the
// directory a root names, not of how the string spells it, so
// `docs/../..` is the same finding as `..`.
func TestBoundClassifiesEveryShape(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want error
	}{
		{"/var/tmp/notes", pathroot.ErrAbsolute},
		{"/", pathroot.ErrAbsolute},
		{"//srv/share", pathroot.ErrAbsolute},
		{"/a/../b", pathroot.ErrAbsolute},
		{"/..", pathroot.ErrAbsolute},
		{"..", pathroot.ErrEscapes},
		{"../outside", pathroot.ErrEscapes},
		{"docs/../..", pathroot.ErrEscapes},
		{"a/b/../../../c", pathroot.ErrEscapes},
		{".", pathroot.ErrWholeRepo},
		{"./", pathroot.ErrWholeRepo},
		{"docs/..", pathroot.ErrWholeRepo},
		{"", pathroot.ErrWholeRepo},
		{"docs/research", nil},
		{"docs/research/", nil},
		{"docs/./research", nil},
		{"work", nil},
		{"a/b/c", nil},
		{"...", nil}, // three dots is an ordinary directory name
		{"..a", nil},
		{" ", nil}, // in bound: odd, but §5.2 refuses three shapes, not oddity
		// The fourth shape (amendment `path-roots-refuse-backslash`, task
		// #149): a backslash ANYWHERE, portable-strict. On unix it is a
		// legal byte inside one segment and the forward-slash normal form
		// keeps it; on Windows it is the separator, so the same stored row
		// would name a different directory. The test asserts the raw value,
		// which is what makes the answer the same on both platforms — a
		// cleaned value has already lost the distinction on Windows.
		{`a\b`, pathroot.ErrBackslash},
		{`docs\research`, pathroot.ErrBackslash},
		{`docs/research\notes`, pathroot.ErrBackslash},
		{`\`, pathroot.ErrBackslash},
		{`\\server\share`, pathroot.ErrBackslash},
		{`docs\`, pathroot.ErrBackslash},
		{`a\..\b`, pathroot.ErrBackslash},
	} {
		t.Run(tc.root, func(t *testing.T) {
			t.Parallel()

			if got := pathroot.Bound(tc.root); !errors.Is(got, tc.want) {
				t.Fatalf("Bound(%q) = %v; want %v", tc.root, got, tc.want)
			}
		})
	}
}

// TestCheckReturnsTheStoredForm pins that an accepted root comes back
// cleaned and forward-slash — the form every door stores, so the dictionary
// never holds two spellings of one directory — and that a refused one comes
// back empty, never half-validated.
func TestCheckReturnsTheStoredForm(t *testing.T) {
	t.Parallel()

	for raw, want := range map[string]string{
		"docs/research":          "docs/research",
		"docs/research/":         "docs/research",
		"docs/./research":        "docs/research",
		"docs/research//notes":   "docs/research/notes",
		"docs/research/../notes": "docs/notes",
	} {
		got, err := pathroot.Check(raw)
		if err != nil {
			t.Fatalf("Check(%q): %v", raw, err)
		}
		if got != want {
			t.Fatalf("Check(%q) = %q; want %q", raw, got, want)
		}
	}
	for _, raw := range []string{"/abs", "../out", ".", "", `a\b`} {
		got, err := pathroot.Check(raw)
		if err == nil {
			t.Fatalf("Check(%q) accepted an out-of-bound root", raw)
		}
		if got != "" {
			t.Fatalf("Check(%q) refused but returned %q", raw, got)
		}
	}
}

// TestQuoteBoundsTheEcho pins the diagnostic's own boundary: a root can
// arrive from an import corpus or a loaded dump, so the refusal that names
// it must clip. Clipping is by rune, so a multi-byte character at the
// boundary cannot be cut into invalid UTF-8.
func TestQuoteBoundsTheEcho(t *testing.T) {
	t.Parallel()

	const clip = 30

	short := pathroot.Quote("docs/research")
	if short != `"docs/research"` {
		t.Fatalf("Quote of a short root = %s", short)
	}

	long := pathroot.Quote("/" + strings.Repeat("A", 200))
	if utf8.RuneCountInString(long) > clip+len(`""…`) {
		t.Fatalf("Quote did not clip: %d runes", utf8.RuneCountInString(long))
	}
	if strings.Count(long, "A") != clip-1 {
		t.Fatalf("Quote kept %d payload runes; want %d", strings.Count(long, "A"), clip-1)
	}

	// U+00E9 is two bytes: a byte-wise clip at 30 would split the 15th of
	// them and produce invalid UTF-8.
	multibyte := pathroot.Quote(strings.Repeat("\u00e9", 100))
	if !utf8.ValidString(multibyte) {
		t.Fatalf("Quote produced invalid UTF-8: %q", multibyte)
	}

	// A control byte never reaches a message raw: strconv.Quote escapes it,
	// which is what keeps a crafted root out of the terminal's control
	// stream.
	escaped := pathroot.Quote("docs/\x1b[2Jbad")
	for _, r := range escaped {
		if r < 0x20 || r == 0x7f {
			t.Fatalf("Quote emitted a raw control character: %q", escaped)
		}
	}
}
