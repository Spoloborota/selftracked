// Package textrules holds the write-time text rules §8.1 names as a class —
// the control-character gate, the UTF-8 validity refusal, and §4's identifier
// grammar and bounds — plus §11.1's render-time clip.
//
// It exists as a leaf package for internal/pathroot's reason, applied to a
// second column family: three layers must agree on one predicate. The write
// doors enforce the rule, §7's R17 re-checks what §8.5's loader seated behind
// them, and the renderers bound what reaches the session-start channel. A
// detection half written against a second, weaker copy of the door's own
// predicate is the drift R17 exists to make impossible.
//
// The bounds are counted in RUNES, never bytes: SQLite's text functions read
// a stored value as NUL-terminated, so nothing here may be delegated to SQL.
package textrules

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The §4 identifier bounds, in runes. Class and scope are the artifact
// columns and the path-dictionary ones alike — one token family, one bound.
// A story id is `S` followed by a decimal number in [1, 2^63-1], twenty
// characters at the ceiling.
const (
	SlugMax     = 64
	ClassMax    = 64
	ScopeMax    = 64
	RelpathMax  = 512
	PathRootMax = 512
	StoryIDMax  = 20
)

// ProseMax is §11.1's render bound on a prose-class value — an epic goal, a
// story title, the `events.detail` STATE.md prints verbatim. The argv bound a
// refusal clips a caller's token to stays at its landed 40 and is declared at
// each echoing package, not here: §11.1 keeps the two tiers separate on
// purpose, and a single shared constant would be the invitation to merge them.
const ProseMax = 1024

// ClipMark is the trailing marker a clipped value carries, the one §5.9's
// `detail` convention already uses: a clipped value is visibly clipped, so no
// consumer mistakes a prefix for the whole.
const ClipMark = "…"

// slugShape is §4's kebab grammar: lowercase words joined by single dashes.
// It bounds the charset, never the length — SlugMax does that.
var slugShape = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// storyIDShape is §4's story-id spelling. It is deliberately stricter than
// ddl.sql's `CHECK (id GLOB 'S[0-9]*')`, whose `*` constrains nothing after
// the first digit.
var storyIDShape = regexp.MustCompile(`^S[0-9]+$`)

// SlugShape reports whether s matches §4's kebab grammar. The bound is a
// separate question so a refusal can say which of the two the value broke.
func SlugShape(s string) bool { return slugShape.MatchString(s) }

// StoryNum reads a §4 story id — `S` followed by a decimal number — and
// returns the number. It refuses the shapes ddl.sql's GLOB admits (`S1x`,
// `S1.5`) and anything outside [1, 2^63-1], the domain
// `CAST(substr(id,2) AS INTEGER)` already reads.
func StoryNum(id string) (int64, bool) {
	if !storyIDShape.MatchString(id) {
		return 0, false
	}
	n, err := strconv.ParseInt(id[1:], 10, 64)
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}

// StoryCeiling is the highest story number §4 admits: `story add` refuses
// rather than admitting a big-integer id past it.
const StoryCeiling = int64(math.MaxInt64)

// RuneLen counts s in runes, the unit every §4 bound is stated in.
func RuneLen(s string) int { return utf8.RuneCountInString(s) }

// InBounds reports whether s fits limit runes.
func InBounds(s string, limit int) bool { return RuneLen(s) <= limit }

// ControlRune returns the first C0 control character or DEL in s, its rune
// offset, and whether one was found. NUL is a member of the checked set, and
// it is deliberately that set and not the wider Unicode Cc category
// (amendment `the-control-character-gate-names-its-set`).
func ControlRune(s string) (rune, int, bool) {
	for i, r := range []rune(s) {
		if r < 0x20 || r == 0x7f {
			return r, i, true
		}
	}
	return 0, 0, false
}

// The named singletons of §6.1's invisible set. The four Hangul fillers are
// letters by Unicode category and nothing by rendering, which is the reason
// the set could never have been "everything that is not a letter or a
// digit"; the braille pattern is the one whose dot count is zero.
const (
	hangulChoseongFiller  rune = 0x115F
	hangulJungseongFiller rune = 0x1160
	hangulFiller          rune = 0x3164
	halfwidthHangulFiller rune = 0xFFA0
	brailleBlankPattern   rune = 0x2800
)

// Invisible reports whether r is in §6.1's enumerated invisible set
// (amendment `blank-text-names-its-invisible-set`, task #173). The set is
// written out rather than inferred from a category, because the two
// categories that look right are wrong in both directions: `Cc` would
// swallow C0, which is §8.1's ratified set and refuses under its own name
// (R17), and `Mn` would swallow the combining marks that make ordinary
// words in a dozen scripts. `Cf` is used as a whole class because §6.1
// names it as one, which is also why a Unicode update that adds a format
// character widens this set on purpose.
//
// It lives here and not at its flag door because two layers ask it: the
// door decides ADMISSION (a value whose every rune is a member carries no
// text) and EscapeInvisible decides RENDERING (a member a door lawfully
// admitted is shown rather than obeyed). One enumeration, two readers —
// the drift this package exists to prevent (amendment
// `text-mode-shows-the-rune-instead-of-obeying-it`).
func Invisible(r rune) bool {
	switch {
	case unicode.Is(unicode.Cf, r):
		// Format characters: ZWSP, ZWNJ and ZWJ, the word joiner, the
		// byte-order mark, the soft hyphen, U+180E and every bidi control.
		return true
	case r >= 0x0080 && r <= 0x009F:
		return true // C1 controls
	case r >= 0xFE00 && r <= 0xFE0F, r >= 0xE0100 && r <= 0xE01EF:
		return true // variation selectors, both blocks
	case r == hangulChoseongFiller, r == hangulJungseongFiller,
		r == hangulFiller, r == halfwidthHangulFiller:
		return true
	case r == brailleBlankPattern:
		return true
	}

	return false
}

// InvalidUTF8 returns the byte offset of the first sequence in b that is not
// valid UTF-8, and whether one was found. The offset is counted in BYTES and
// not in runes, unlike every other position this package reports: an invalid
// sequence is not a codepoint, and a byte offset is what finds it in an editor
// or a hex dump. The pair of entry points is `utf8.Valid`/`utf8.ValidString`'s
// — a caller holding bytes must not have to copy them into a string to ask.
func InvalidUTF8(b []byte) (int, bool) {
	for i := 0; i < len(b); {
		r, size := utf8.DecodeRune(b[i:])
		// DecodeRune answers RuneError for an invalid sequence AND for a
		// lawfully encoded U+FFFD; the one-byte width tells them apart.
		if r == utf8.RuneError && size <= 1 {
			return i, true
		}
		i += size
	}
	return 0, false
}

// InvalidUTF8String is InvalidUTF8 over a value already taken for text.
func InvalidUTF8String(s string) (int, bool) {
	for i, r := range s {
		if r != utf8.RuneError {
			continue
		}
		if _, size := utf8.DecodeRuneInString(s[i:]); size <= 1 {
			return i, true
		}
	}
	return 0, false
}

// Clip cuts s to limit runes, marking a cut value with ClipMark. The cut falls
// on a rune boundary, never mid-codepoint, so a clipped value is still text.
// A value already within the bound is returned unaltered — the §11.1
// invariant that no value a verb could have written is changed by a renderer.
func Clip(s string, limit int) string {
	if InBounds(s, limit) {
		return s
	}
	return string([]rune(s)[:limit]) + ClipMark
}

// Normalize replaces every byte sequence and every rune the write-time text
// gate rejects with U+FFFD, so a value captured from a machine can be stored
// under the same rule a value typed by an operator is refused under. The
// rejected set is not listed here: it is whatever InvalidUTF8String and
// ControlRune reject, which is what makes a future widening of the gate reach
// this sink too.
//
// It is the identity on any value the gate already accepts, and its output
// satisfies both predicates for every input — including one that is nothing
// but invalid bytes. A lawfully encoded U+FFFD in the input survives
// unchanged: InvalidUTF8String tells it from an invalid sequence by decoded
// width, and this function asks the predicate rather than the rune.
//
// It is the sink half of amendment `the-evidence-sink-normalizes-what-it-
// captures`: one column, epic_criteria.evidence as `criteria check` records
// it, is normalized here instead of refused at a door, because a subprocess's
// output is not a caller's argument and no door exists at which an operator
// could retype it. Every other write door still refuses.
func Normalize(s string) string {
	_, invalid := InvalidUTF8String(s)
	_, _, control := ControlRune(s)
	if !invalid && !control {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		unit := s[i : i+size]
		i += size
		if _, bad := InvalidUTF8String(unit); bad {
			b.WriteRune(utf8.RuneError)
			continue
		}
		if _, _, bad := ControlRune(unit); bad {
			b.WriteRune(utf8.RuneError)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Escape renders every C0 control character and DEL in s as `0x%02x`, so a
// report about a hostile value never emits the bytes it is reporting into the
// operator's terminal. Everything else passes through unchanged.
func Escape(s string) string {
	if _, _, found := ControlRune(s); !found {
		return s
	}
	const (
		hex = "0123456789abcdef"
		// The high nibble's shift, named because the linter counts bare
		// integers and this one is the byte's own geometry.
		hiNibble = 4
	)
	var b strings.Builder
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			// r is inside the checked set, so both nibbles index `hex`
			// directly — no width conversion, and none to justify.
			b.WriteString("0x")
			b.WriteByte(hex[(r>>hiNibble)&0x0f])
			b.WriteByte(hex[r&0x0f])
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// EscapeMarkdown backslash-escapes the two glyphs that make a stored value read
// as markup once it is embedded in Markdown prose: `<`, which opens an HTML
// tag, and `&`, which opens a character reference. Everything else passes
// through unchanged — `>` is not in the set, and neither is the backslash.
//
// It runs on STORED values on their way to a Markdown sink and never on its own
// output, so it need not be idempotent: a stored `\<` renders `\\<`, which a
// Markdown reader shows as a backslash followed by a bracket, the text that was
// stored. Composed with Clip the clip goes FIRST — §11.1's bound is a bound on
// the stored value in runes, and escaping first would spend that budget on
// backslashes and could cut between a backslash and the glyph it escapes.
func EscapeMarkdown(s string) string {
	if !strings.ContainsAny(s, "<&") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '<' || r == '&' {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// The two line-breaking runes of §11.1's rendered-invisible set. They are
// members for the same reason the C0 line breaks are: every sink the rule
// governs is a single line, and these two are the only runes that break
// that invariant while passing §8.1's write-time gate.
const (
	lineSeparator      rune = 0x2028
	paragraphSeparator rune = 0x2029
)

// renderHostile reports whether r is a member of §11.1's rendered-invisible
// set, the invalid-byte case excepted — that one is not a rune and is
// decided by EscapeInvisible from the byte width. §11.1 is where the set is
// STATED; this predicate names its members without enumerating any of them.
func renderHostile(r rune) bool {
	return r < 0x20 || r == 0x7f || r == lineSeparator || r == paragraphSeparator ||
		Invisible(r)
}

// hasRenderHostile is EscapeInvisible's fast path, mirroring Escape's: a
// value carrying no member of the set is returned unchanged rather than
// rebuilt rune by rune.
func hasRenderHostile(s string) bool {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if (r == utf8.RuneError && size <= 1) || renderHostile(r) {
			return true
		}
		i += size
	}

	return false
}

// EscapeInvisible replaces every rune a text sink would OBEY or SWALLOW
// rather than show with a visible escape, and alters nothing else: no
// quoting, no wrapping, no clip. The set is §11.1's rendered-invisible set
// and §11.1 is where it is STATED; this comment names its members without
// enumerating any of them: an invalid UTF-8 byte, the C0 controls and DEL
// (§8.1's own gate set; TAB and LF are members here because every sink this
// runs on is a single line), §6.1's invisible set via Invisible, and
// U+2028/U+2029, the two line separators that pass every write door and
// break that same single-line invariant.
//
// The form is \u{HHHH} for a rune and \x{HH} for an invalid byte, uppercase
// hex, at least two digits. It carries neither of the two glyphs
// EscapeMarkdown escapes, so it survives that escape running before it at
// the STATE.md spans; the closing brace is what keeps an escape from
// running into a following hexadecimal character of real text. It is
// deliberately NOT %q: %q wraps the whole value in quote marks and escapes
// the quote and the backslash, which would change every line of `list` and
// every prose span of STATE.md for values carrying nothing hostile at all.
//
// It is idempotent — its own output holds no member of the set — and it is
// NOT injective, which it does not need to be: a stored literal \u{202E}
// renders the same as an escaped U+202E. The faithful channels are `--json`
// and the dump; this one is the human's.
func EscapeInvisible(s string) string {
	if !hasRenderHostile(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		// DecodeRuneInString answers RuneError for an invalid sequence AND
		// for a lawfully encoded U+FFFD; the one-byte width tells them
		// apart, which is why `for range` cannot serve here — it yields the
		// replacement rune without saying which byte it stood in for.
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size <= 1:
			fmt.Fprintf(&b, "\\x{%02X}", s[i])
		case renderHostile(r):
			fmt.Fprintf(&b, "\\u{%02X}", r)
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

// Quote is what a message says about a value it did not write: clipped to
// limit runes, its control bytes escaped, then %q-ready. Both halves are
// load-bearing — the clip stops a report from reproducing the flood it
// detects, the escape stops it from pushing a control byte into a terminal.
func Quote(s string, limit int) string { return Escape(Clip(s, limit)) }
