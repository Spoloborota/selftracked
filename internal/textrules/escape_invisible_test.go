package textrules_test

import (
	"testing"

	"github.com/Spoloborota/selftracked/internal/textrules"
)

// TestEscapeInvisibleRendersTheSetAndNothingElse (TC-OBS-131) is §11.1's
// rendered-invisible set, one case per member class and — the half without
// which the row proves nothing — the negative controls: a test asserting
// only that a bidi override becomes the characters of its escape cannot fail
// against an implementation that escapes half of Unicode.
//
// Every hostile value is built from an ESCAPED literal. No tracked file in
// this repository stores the runes the rule exists to keep out of a
// terminal, so a diff, a `cat` or a CI log cannot re-emit them.
func TestEscapeInvisibleRendersTheSetAndNothingElse(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ in, want string }{
		// The invalid-byte case is a lone 0x80 continuation byte, which no
		// rune decodes to: it takes the \x{HH} form from the input BYTE.
		"an invalid UTF-8 byte":     {"a\x80b", `a\x{80}b`},
		"NUL":                       {"a\x00b", `a\u{00}b`},
		"TAB":                       {"a\tb", `a\u{09}b`},
		"LF":                        {"a\nb", `a\u{0A}b`},
		"ESC":                       {"a\x1bb", `a\u{1B}b`},
		"DEL":                       {"a\x7fb", `a\u{7F}b`},
		"Cf: bidi override":         {"a\u202eb", `a\u{202E}b`},
		"Cf: zero-width space":      {"a\u200bb", `a\u{200B}b`},
		"Cf: zero-width joiner":     {"a\u200db", `a\u{200D}b`},
		"Cf: byte-order mark":       {"a\ufeffb", `a\u{FEFF}b`},
		"C1: first":                 {"a\u0080b", `a\u{80}b`},
		"C1: last":                  {"a\u009fb", `a\u{9F}b`},
		"variation selector 1":      {"a\ufe00b", `a\u{FE00}b`},
		"variation selector 17":     {"a\U000e0100b", `a\u{E0100}b`},
		"Hangul filler U+115F":      {"a\u115fb", `a\u{115F}b`},
		"Hangul filler U+FFA0":      {"a\uffa0b", `a\u{FFA0}b`},
		"blank braille pattern":     {"a\u2800b", `a\u{2800}b`},
		"LINE SEPARATOR":            {"a\u2028b", `a\u{2028}b`},
		"PARAGRAPH SEPARATOR":       {"a\u2029b", `a\u{2029}b`},
		"two members in one value":  {"\u202ex\x1b", `\u{202E}x\u{1B}`},
		"a lawfully encoded U+FFFD": {"a\ufffdb", "a\ufffdb"},
		// The negative controls. Each must come back BYTE-IDENTICAL, and
		// each names a rune some wider rule would have swallowed.
		"ASCII prose":           {"ship a > b", "ship a > b"},
		"a CJK ideograph":       {"\u65e5\u672c", "\u65e5\u672c"},
		"a combining acute":     {"e\u0301", "e\u0301"},
		"a grapheme joiner":     {"a\u034fb", "a\u034fb"},
		"a private-use point":   {"a\ue000b", "a\ue000b"},
		"a no-break space":      {"a\u00a0b", "a\u00a0b"},
		"a double quote":        {`say "hi"`, `say "hi"`},
		"a literal backslash":   {`a\b`, `a\b`},
		"a stored escape shape": {`a\u{202E}b`, `a\u{202E}b`},
		"an ordinary emoji":     {"\U0001f600", "\U0001f600"},
		"the empty string":      {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := textrules.EscapeInvisible(tc.in)
			if got != tc.want {
				t.Fatalf("EscapeInvisible(%+q) = %+q, want %+q", tc.in, got, tc.want)
			}
			// Idempotence: the output holds no member of the set, so a
			// second pass is the identity. It is what lets a caller compose
			// the escape without tracking how many passes already ran.
			if again := textrules.EscapeInvisible(got); again != got {
				t.Fatalf("EscapeInvisible is not idempotent: %+q then %+q", got, again)
			}
		})
	}
}

// TestEscapeInvisibleSurvivesTheMarkdownEscape (TC-OBS-131's composition
// leg) is why the form is brace-delimited and carries neither of
// EscapeMarkdown's two glyphs: at the STATE.md spans the two escapes
// compose, and the escape form must pass through the Markdown one untouched
// whichever order a reader imagines.
func TestEscapeInvisibleSurvivesTheMarkdownEscape(t *testing.T) {
	t.Parallel()
	in := "fix <b>\u202egpj &amp;"
	want := `fix \<b>\u{202E}gpj \&amp;`
	if got := textrules.EscapeInvisible(textrules.EscapeMarkdown(in)); got != want {
		t.Fatalf("markdown then invisible = %+q, want %+q", got, want)
	}
	if got := textrules.EscapeMarkdown(textrules.EscapeInvisible(in)); got != want {
		t.Fatalf("the escape form must carry neither escaped glyph: got %+q, want %+q", got, want)
	}
}

// TestInvisibleIsOneEnumerationForTwoLayers (TC-REG-35's other side) is the
// proof that §6.1's predicate MOVED rather than being copied: the exported
// Invisible answers for exactly the runes the flag door's own table names,
// and EscapeInvisible reads it rather than a second list. The door's table
// itself stays where it is, in internal/verb, unrewritten.
func TestInvisibleIsOneEnumerationForTwoLayers(t *testing.T) {
	t.Parallel()
	for name, r := range map[string]rune{
		"Cf: zero-width space":  '\u200b',
		"Cf: bidi override":     '\u202e',
		"C1: first":             '\u0080',
		"C1: last":              '\u009f',
		"variation selector 1":  '\ufe00',
		"variation selector 17": '\U000e0100',
		"Hangul filler U+115F":  '\u115f',
		"Hangul filler U+FFA0":  '\uffa0',
		"blank braille pattern": '\u2800',
	} {
		if !textrules.Invisible(r) {
			t.Errorf("Invisible(%s, U+%04X) = false, want true", name, r)
		}
		if got := textrules.EscapeInvisible(string(r)); got == string(r) {
			t.Errorf("EscapeInvisible does not read Invisible for %s", name)
		}
	}
	for name, r := range map[string]rune{
		"a letter":            'a',
		"a space":             ' ',
		"a no-break space":    '\u00a0',
		"a combining acute":   '\u0301',
		"NUL, a C0 control":   '\x00',
		"DEL":                 '\x7f',
		"a line separator":    '\u2028',
		"a grapheme joiner":   '\u034f',
		"a private-use point": '\ue000',
	} {
		if textrules.Invisible(r) {
			t.Errorf("Invisible(%s, U+%04X) = true; it is outside §6.1's set", name, r)
		}
	}
}
