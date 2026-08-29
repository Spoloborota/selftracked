package textrules_test

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/textrules"
)

// TestControlRuneNamesTheSetAndThePosition pins §8.1's checked set — C0 plus
// DEL, NUL a member, and nothing wider — and the offset a finding reports.
// The bytes are ESCAPED literals: no tracked file in this repository stores a
// raw control character, so `cat`, `diff` and a CI log cannot re-emit into a
// terminal the bytes this predicate exists to keep out of one.
func TestControlRuneNamesTheSetAndThePosition(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		in    string
		want  rune
		at    int
		found bool
	}{
		"NUL is a member":                 {in: "\x00abc", want: 0x00, at: 0, found: true},
		"NUL past the head is still seen": {in: "ab\x00c", want: 0x00, at: 2, found: true},
		"tab":                             {in: "a\tb", want: 0x09, at: 1, found: true},
		"newline":                         {in: "a\nb", want: 0x0a, at: 1, found: true},
		"the top of the low range":        {in: "a\x1fb", want: 0x1f, at: 1, found: true},
		"DEL":                             {in: "a\x7fb", want: 0x7f, at: 1, found: true},
		"space is not a control byte":     {in: "a b"},
		"U+0080 is C1, not C0":            {in: "a\u0080b"},
		"U+2028 is a line separator":      {in: "a\u2028b"},
		"the offset is in RUNES":          {in: "★★\x01", want: 0x01, at: 2, found: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, at, found := textrules.ControlRune(tc.in)
			if found != tc.found {
				t.Fatalf("found = %v, want %v", found, tc.found)
			}
			if !found {
				return
			}
			if r != tc.want || at != tc.at {
				t.Fatalf("got (0x%02x, %d), want (0x%02x, %d)", r, at, tc.want, tc.at)
			}
		})
	}
}

// TestInvalidUTF8FindsTheSequenceAndItsByteOffset pins §8.1's validity
// refusal. Its hardest case is the lawfully encoded U+FFFD: a decoder answers
// RuneError for that value and for an invalid sequence alike, so a predicate
// written on the rune alone would refuse text an operator legitimately typed.
// The offset is in BYTES here, unlike ControlRune's — an invalid sequence is
// not a codepoint, and a byte offset is what finds it in an editor.
//
// Both entry points are driven from one table: two implementations of one
// predicate is the drift this package exists to prevent.
func TestInvalidUTF8FindsTheSequenceAndItsByteOffset(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		in   string
		at   int
		want bool
	}{
		"a lone 0xff":                     {in: "bad\xffvalue", at: 3, want: true},
		"an invalid byte at the head":     {in: "\xfeabc", at: 0, want: true},
		"a truncated three-byte sequence": {in: "a\xe2\x82", at: 1, want: true},
		"a lone continuation byte":        {in: "a\x80b", at: 1, want: true},
		"the offset is in BYTES":          {in: "★\xff", at: 3, want: true},
		"plain ASCII":                     {in: "a plain value"},
		"U+0080 is lawfully encoded":      {in: "a\u0080b"},
		"U+2028 is lawfully encoded":      {in: "a\u2028b"},
		"a lawfully encoded U+FFFD":       {in: "a\ufffdb"},
		"the empty string":                {in: ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			at, found := textrules.InvalidUTF8String(tc.in)
			if found != tc.want {
				t.Fatalf("InvalidUTF8String found = %v, want %v", found, tc.want)
			}
			if found && at != tc.at {
				t.Fatalf("InvalidUTF8String offset = %d, want %d", at, tc.at)
			}
			bat, bfound := textrules.InvalidUTF8([]byte(tc.in))
			if bfound != found || (found && bat != at) {
				t.Fatalf("InvalidUTF8 answered (%d, %v); the string half answered (%d, %v)",
					bat, bfound, at, found)
			}
		})
	}
}

// TestStoryNumIsStricterThanTheSchemaGlob: `ddl.sql`'s `CHECK (id GLOB
// 'S[0-9]*')` constrains nothing after the first digit, and says nothing at
// all about the ceiling. §4 does both.
func TestStoryNumIsStricterThanTheSchemaGlob(t *testing.T) {
	t.Parallel()
	ceiling := strconv.FormatInt(math.MaxInt64, 10)
	for name, tc := range map[string]struct {
		in   string
		want int64
		ok   bool
	}{
		"S1":                          {in: "S1", want: 1, ok: true},
		"the ceiling itself":          {in: "S" + ceiling, want: math.MaxInt64, ok: true},
		"S1x, which the GLOB admits":  {in: "S1x"},
		"S1.5, which the GLOB admits": {in: "S1.5"},
		"S0 is below §4's range":      {in: "S0"},
		"one past the ceiling":        {in: "S9223372036854775808"},
		"a longer run of digits":      {in: "S99223372036854775807"},
		"no digits at all":            {in: "S"},
		"a V-row is not a story id":   {in: "V-1"},
		"empty":                       {in: ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n, ok := textrules.StoryNum(tc.in)
			if ok != tc.ok {
				t.Fatalf("StoryNum(%q) ok = %v, want %v", tc.in, ok, tc.ok)
			}
			if ok && n != tc.want {
				t.Fatalf("StoryNum(%q) = %d, want %d", tc.in, n, tc.want)
			}
		})
	}
}

// TestSlugShapeAndBoundAreSeparateQuestions: the grammar bounds the charset
// and the bound bounds the size, and a refusal has to be able to say which
// one a value broke.
func TestSlugShapeAndBoundAreSeparateQuestions(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("a", textrules.SlugMax+1)
	if !textrules.SlugShape(long) {
		t.Fatal("an over-long run of lowercase letters is still kebab-shaped")
	}
	if textrules.InBounds(long, textrules.SlugMax) {
		t.Fatalf("%d runes must be out of bounds at %d", textrules.RuneLen(long), textrules.SlugMax)
	}
	exact := strings.Repeat("a", textrules.SlugMax)
	if !textrules.InBounds(exact, textrules.SlugMax) {
		t.Fatal("the bound is inclusive: exactly SlugMax runes is lawful")
	}
	if textrules.SlugShape("Not-Kebab") || textrules.SlugShape("a--b") || textrules.SlugShape("-a") {
		t.Fatal("the kebab grammar admitted a value it must refuse")
	}
}

// TestClipCutsOnARuneBoundaryAndMarksTheCut is §11.1's render bound: a cut
// value is visibly cut, an in-bound value is returned byte-identical, and the
// cut never halves a codepoint. Every filler rune here is THREE bytes, so a
// byte-wise slice at the bound would land inside one.
func TestClipCutsOnARuneBoundaryAndMarksTheCut(t *testing.T) {
	t.Parallel()
	const limit = 8
	in := strings.Repeat("★", limit+5)
	got := textrules.Clip(in, limit)
	if !utf8.ValidString(got) {
		t.Fatalf("Clip produced invalid UTF-8: %q", got)
	}
	if want := strings.Repeat("★", limit) + textrules.ClipMark; got != want {
		t.Fatalf("Clip = %q, want %q", got, want)
	}
	for _, lawful := range []string{"", "a", strings.Repeat("★", limit)} {
		if out := textrules.Clip(lawful, limit); out != lawful {
			t.Fatalf("Clip altered an in-bound value: %q -> %q", lawful, out)
		}
	}
}

// TestEscapeRendersControlBytesAndNothingElse: §7's R17 says a control byte
// is rendered `0x%02x` and never emitted raw, and that a value with none is
// untouched.
func TestEscapeRendersControlBytesAndNothingElse(t *testing.T) {
	t.Parallel()
	if got := textrules.Escape("a\x00b\x1fc\x7fd"); got != "a0x00b0x1fc0x7fd" {
		t.Fatalf("Escape = %q", got)
	}
	for _, clean := range []string{"", "plain", "★ still fine", "a\u0080b"} {
		if got := textrules.Escape(clean); got != clean {
			t.Fatalf("Escape altered a clean value: %q -> %q", clean, got)
		}
	}
	if _, _, found := textrules.ControlRune(textrules.Escape("\x00\x01\x02")); found {
		t.Fatal("Escape must leave no control byte behind")
	}
}

// TestEscapeMarkdownEscapesTwoGlyphsAndNothingElse (TC-OBS-123): §11.1 states
// the set normatively — exactly `<` and `&`, exactly one backslash each. The
// negative cases carry the assertion's weight: a `>`, a backslash and a value
// with neither glyph must come back untouched, or an implementation escaping
// every punctuation mark in Unicode would pass all the same.
func TestEscapeMarkdownEscapesTwoGlyphsAndNothingElse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ in, want string }{
		// Neither glyph: returned unchanged, `>` and `|` included.
		{"", ""},
		{"plain prose", "plain prose"},
		{"a > b | c", "a > b | c"},
		{"★ still fine", "★ still fine"},
		// `<` alone, `&` alone, both in one value.
		{"<b>", `\<b>`},
		{"&amp;", `\&amp;`},
		{"a <b> & c", `a \<b> \& c`},
		// A value already carrying a backslash: the backslash is not in the
		// set, so it rides through and the glyph after it gains its own.
		{`\<`, `\\<`},
		{`back\slash`, `back\slash`},
		// Every occurrence, not just the first.
		{"<<&&", `\<\<\&\&`},
	} {
		if got := textrules.EscapeMarkdown(tc.in); got != tc.want {
			t.Fatalf("EscapeMarkdown(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestQuoteBoundsBeforeItEscapes: both halves ride, and the clip is measured
// on the STORED value rather than on its escaped expansion — so a finding's
// quoted value stays recognisable instead of becoming a wall of hex.
func TestQuoteBoundsBeforeItEscapes(t *testing.T) {
	t.Parallel()
	got := textrules.Quote(strings.Repeat("\x01", 100), 4)
	if want := "0x010x010x010x01" + textrules.ClipMark; got != want {
		t.Fatalf("Quote = %q, want %q", got, want)
	}
}

// TestNormalizeReplacesExactlyWhatTheGateRejects pins the sink half of
// amendment `the-evidence-sink-normalizes-what-it-captures`: Normalize is the
// identity on every value the write-time gate already accepts, and it replaces
// every byte sequence and every rune the gate rejects — invalid UTF-8, and a
// C0 control character or DEL — with U+FFFD, and nothing else. Every value is
// an ESCAPED literal, never pasted: no tracked file in this repository holds
// the bytes these cases are about, and the replacement rune is spelled as an
// escape for the same reason.
func TestNormalizeReplacesExactlyWhatTheGateRejects(t *testing.T) {
	t.Parallel()
	const fffd = "\ufffd"
	for name, tc := range map[string]struct {
		in   string
		want string
	}{
		"NUL alone":                      {in: "\x00", want: fffd},
		"NUL embedded":                   {in: "a\x00b", want: "a" + fffd + "b"},
		"0x01 alone":                     {in: "\x01", want: fffd},
		"0x01 embedded":                  {in: "ok\x01", want: "ok" + fffd},
		"tab alone":                      {in: "\x09", want: fffd},
		"tab embedded":                   {in: "a\x09b", want: "a" + fffd + "b"},
		"CR alone":                       {in: "\x0d", want: fffd},
		"CR embedded":                    {in: "a\x0db", want: "a" + fffd + "b"},
		"LF is in the set too":           {in: "a\x0ab", want: "a" + fffd + "b"},
		"0x1f alone":                     {in: "\x1f", want: fffd},
		"0x1f embedded":                  {in: "a\x1fb", want: "a" + fffd + "b"},
		"DEL alone":                      {in: "\x7f", want: fffd},
		"DEL embedded":                   {in: "a\x7fb", want: "a" + fffd + "b"},
		"a lone 0xff":                    {in: "bad\xff", want: "bad" + fffd},
		"nothing but invalid bytes":      {in: "\xff\xfe", want: fffd + fffd},
		"a truncated multi-byte lead":    {in: "a\xe2\x82", want: "a" + fffd + fffd},
		"a lawful U+FFFD survives":       {in: "a\ufffdb", want: "a" + fffd + "b"},
		"a lawful U+FFFD alone survives": {in: fffd, want: fffd},
		"plain ASCII is identity":        {in: "plain ok", want: "plain ok"},
		"a CJK ideograph is identity":    {in: "a\u4e2db", want: "a\u4e2db"},
		"an emoji is identity":           {in: "a\U0001f600b", want: "a\U0001f600b"},
		"an invisible rune is identity":  {in: "a\u200bb", want: "a\u200bb"},
		"a bidi override is identity":    {in: "a\u202eb", want: "a\u202eb"},
		"C1 is identity, it is not C0":   {in: "a\u0080b", want: "a\u0080b"},
		"the empty string":               {in: "", want: ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := textrules.Normalize(tc.in)
			if got != tc.want {
				t.Fatalf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
			}
			// The round-trip property, asserted for EVERY case: the output
			// satisfies both predicates the normalizer is defined in terms of.
			if at, found := textrules.InvalidUTF8String(got); found {
				t.Fatalf("Normalize(%q) = %q still holds an invalid sequence at byte %d", tc.in, got, at)
			}
			if r, at, found := textrules.ControlRune(got); found {
				t.Fatalf("Normalize(%q) = %q still holds 0x%02x at rune %d", tc.in, got, r, at)
			}
		})
	}
}

// TestNormalizeIsTheIdentityOnWhatTheGateAccepts states the identity property
// as its own assertion rather than only as table rows: a value the gate would
// admit comes back unaltered, so the sink rewrites nothing that did not have
// to be rewritten.
func TestNormalizeIsTheIdentityOnWhatTheGateAccepts(t *testing.T) {
	t.Parallel()
	for _, s := range []string{
		"", "plain ok", "a\u4e2db", "a\U0001f600b", "a\u200bb", "a\u202eb", "a\ufffdb",
		strings.Repeat("\u00e9", 200),
	} {
		if got := textrules.Normalize(s); got != s {
			t.Fatalf("Normalize(%q) rewrote an accepted value to %q", s, got)
		}
	}
}
