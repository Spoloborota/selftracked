package verb

import (
	"errors"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// Unit tests for the CLASS[@SCOPE] token and for what `paths set`/`paths
// move` do with the row it names (task #118). They live beside
// dict_root_test.go, which owns the ROOT positional, because the two
// positionals are gated by different predicates and fail in different ways.

// TestClassScopeRefusesTheShapesAReferenceRefuses walks the token shapes the
// §4 artifact parser refuses (internal/ref: an empty class or scope, and the
// `:` that opens the relpath) against the dictionary door that writes the
// rows a reference must later address.
//
// Both were accepted here and each produced a different silent wrong:
// `CLASS@` read as the DEFAULT scope, so `paths set research@ X` re-rooted
// the seeded `research` row while stdout and the event echoed a token no row
// carries; and a `:` inside the scope wrote a row `class@scope:relpath`
// cannot name — unaddressable, undeletable (the dictionary carries a
// no-delete trigger and no verb removes a row), and checked by R2 forever.
//
// The reserved class spellings joined the table with the amendment
// `the-dictionary-refuses-a-class-no-reference-can-address` (task #36): §4
// reads `epic:SLUG` as the epic reference and a leading `#` as a task id, so
// neither spelling has an artifact reference form at all. The numeric class
// is the negative control — `internal/ref` parses `12:f.md` as an artifact
// reference and fails only at the store, so the reservation is these two
// spellings and not a general suspicion of odd class names.
//
// The two glyphs the STATE.md sink escapes joined the table with the
// amendment the-dictionary-door-refuses-the-glyphs-the-projection-escapes
// (task #212): §11.1 backslash-escapes < and & on their way into that file
// and §4 already refuses them at the artifact door, while this door wrote
// them raw into two columns no verb rewrites and no trigger deletes. The >
// row is the ceiling control — §11.1 escapes exactly those two glyphs and
// explicitly not that one — so what lands here stays a forbidden pair and
// does not become a character grammar.
func TestClassScopeRefusesTheShapesAReferenceRefuses(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		token   string
		refused bool
	}{
		{"an empty-but-present scope", "cls@", true},
		{"a colon inside the scope", "cls@a:b", true},
		{"a colon inside the class", "cl:s@a", true},
		{"an empty class", "@sc", true},
		{"an empty token", "", true},
		{"the reserved class epic", epicRefHead, true},
		{"the reserved class epic, scoped", epicRefHead + "@back", true},
		{"a class starting with #", "#foo", true},
		{"a #-prefixed class that is task-shaped", "#12", true},
		{"a '<' in the class", "a<b", true},
		{"an '&' in the class", "a&b", true},
		{"a '<' in the scope", "x@s<c", true},
		{"an '&' in the scope", "y@s&c", true},
		{"a '>', which the sink does not escape", "a>b", false},
		{"a numeric class, which the grammar admits", "12", false},
		{"a bare class", "cls", false},
		{"a class and a scope", "cls@sc", false},
		{"a space, which §8.1 admits", "cls x", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := classScope(tc.token)
			if !tc.refused {
				if err != nil {
					t.Fatalf("classScope refused %q, which the reference grammar admits: %v", tc.token, err)
				}

				return
			}
			var coded *cli.CodedError
			if !errors.As(err, &coded) || coded.Code != "usage" {
				t.Fatalf("want a usage refusal of %q, got %v", tc.token, err)
			}
			if tc.token != "" && !strings.Contains(coded.Message, tc.token) {
				t.Fatalf("the refusal must echo the token it read; got %q", coded.Message)
			}
		})
	}
}

// TestBothPathsDoorsRefuseTheReservedClasses asserts the reservation at the
// verbs rather than at the shape test alone (TC-PATH-56–TC-PATH-59): `paths
// set` and `paths move` each read their CLASS[@SCOPE] positional through the
// one `classScope` call, which is why one branch closes two doors — and is
// exactly what would go quiet if either caller were ever rewritten to parse
// its own positional. The accepting leg is the negative control: a class the
// §4 grammar admits is still written, including one carrying a `#` away from
// the first rune.
func TestBothPathsDoorsRefuseTheReservedClasses(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	env := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	for _, token := range []string{epicRefHead, epicRefHead + "@back", "#foo", "#12"} {
		for door, call := range map[string]func(string) error{
			"paths set":  func(tok string) error { return pathsSet(env, []string{tok, "work/x"}, false, "") },
			"paths move": func(tok string) error { return pathsMove(env, []string{tok, "work/x"}, false) },
		} {
			err := call(token)
			var coded *cli.CodedError
			if !errors.As(err, &coded) || coded.Code != "usage" {
				t.Fatalf("%s %q: want a usage refusal, got %v", door, token, err)
			}
			if !strings.Contains(coded.Message, token) {
				t.Fatalf("%s %q: the refusal must echo the token; got %q", door, token, coded.Message)
			}
		}
	}

	// The control: classes the reference grammar can name are still written.
	for _, token := range []string{"12", "a#b", "run-book"} {
		if err := pathsSet(env, []string{token, "work/ok"}, false, ""); err != nil {
			t.Fatalf("paths set %q, which the grammar admits: %v", token, err)
		}
	}
}

// TestBothPathsDoorsRefuseTheEscapedGlyphs asserts the glyph refusal at the
// verbs and not at the shape test alone (TC-PATH-61), on the full matrix: each
// of < and &, in each half of the token, at each of the two writing doors. The
// message must name the half, because a single token carrying the glyph in
// both halves passes against an implementation that checks only one of them.
//
// The two controls keep the refusal a pair rather than a grammar: > is the
// glyph §11.1 does not escape, and an ordinary kebab class was never in
// question — both are still written. The no-row/no-event leg is the
// load-bearing one: the guard sits inside classScope, ahead of either verb's
// write, and a check seated below the door would satisfy every message
// assertion above and still store the token.
func TestBothPathsDoorsRefuseTheEscapedGlyphs(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	env := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	refused := []struct {
		token string
		half  string
	}{
		{"a<b", fieldClass},
		{"a&b", fieldClass},
		{"x@s<c", fieldScope},
		{"y@s&c", fieldScope},
	}
	for _, tc := range refused {
		for door, call := range map[string]func(string) error{
			"paths set":  func(tok string) error { return pathsSet(env, []string{tok, "work/x"}, false, "") },
			"paths move": func(tok string) error { return pathsMove(env, []string{tok, "work/x"}, false) },
		} {
			err := call(tc.token)
			var coded *cli.CodedError
			if !errors.As(err, &coded) || coded.Code != "usage" {
				t.Fatalf("%s %q: want a usage refusal, got %v", door, tc.token, err)
			}
			if !strings.Contains(coded.Message, tc.token) {
				t.Fatalf("%s %q: the refusal must echo the token; got %q", door, tc.token, coded.Message)
			}
			if !strings.Contains(coded.Message, tc.half) {
				t.Fatalf("%s %q: the refusal must name the %s half; got %q",
					door, tc.token, tc.half, coded.Message)
			}
		}
	}

	// The controls: the glyph the sink does not escape, and a class nothing
	// in this amendment questions.
	for _, token := range []string{"a>b", "run-book"} {
		if err := pathsSet(env, []string{token, "work/ok"}, false, ""); err != nil {
			t.Fatalf("paths set %q, which §11.1 does not escape: %v", token, err)
		}
	}

	// The refusal ran AT the door: neither door left a row or an event.
	for _, tc := range refused {
		if got := eventDetails(t, tc.token, evPaths); len(got) != 0 {
			t.Fatalf("the refused token %q left %d paths event(s): %v", tc.token, len(got), got)
		}
		class, scope, _ := strings.Cut(tc.token, "@")
		var n int
		if err := openInstanceRead(t).QueryRowContext(t.Context(),
			`SELECT COUNT(*) FROM path_dictionary WHERE class = ? AND scope = ?`,
			class, scope).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("the refused token %q left %d dictionary row(s) behind", tc.token, n)
		}
	}
}

// TestPathsSetRecordsTheReRootInItsEvent pins the trace the ratified upsert
// owes its reader (amendment `paths-set-is-the-upsert`): a re-set of an
// existing (class, scope) IS the upsert, so the row R2 checks moves under
// `verify` on a plain exit-0 verb call. The event used to record only the
// new root, which left the superseded one recoverable from nowhere — the
// same defect `edit` closed for stories in task #102, and the same shape of
// fix: BOTH operands, each bounded, in `detail`.
func TestPathsSetRecordsTheReRootInItsEvent(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	env := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	if err := pathsSet(env, []string{"docs", "work/first"}, false, "the first note"); err != nil {
		t.Fatalf("paths set: %v", err)
	}
	if err := pathsSet(env, []string{"docs", "work/second"}, false, ""); err != nil {
		t.Fatalf("paths set (re-root): %v", err)
	}

	details := eventDetails(t, "docs", evPaths)
	if len(details) != 2 {
		t.Fatalf("the two writes wrote %d paths event(s): %v", len(details), details)
	}
	if strings.Contains(details[0], "work/second") {
		t.Fatalf("the creating event names a root that did not exist yet: %q", details[0])
	}
	for _, want := range []string{"work/first", "work/second"} {
		if !strings.Contains(details[1], want) {
			t.Fatalf("the re-root event %q does not carry %q", details[1], want)
		}
	}

	// The upsert the amendment ratifies: the invocation is the whole row,
	// so an omitted --note clears the stored one rather than keeping it.
	if got := queryString(t, openInstanceRead(t), `SELECT note FROM path_dictionary WHERE class = 'docs'`); got != "" {
		t.Fatalf("the re-set kept a note the invocation did not carry: %q", got)
	}
}

// TestPathsMoveRefusesTheCurrentRoot closes the second-pass rider on #118:
// a move to the root the row already holds was asymmetric — with
// `--with-files` it refused (`exists`, or `not-found` when the directory was
// missing, both of them answers about the FILESYSTEM), while without the
// flag it exited 0 and wrote a self-referential `X -> X` event into an
// append-only trail. The refusal is now the row's own answer and precedes
// the transport, so both arms give it whatever the directory does.
func TestPathsMoveRefusesTheCurrentRoot(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	env := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	if err := pathsSet(env, []string{"docs", "work/first"}, false, ""); err != nil {
		t.Fatalf("paths set: %v", err)
	}
	for _, withFiles := range []bool{false, true} {
		err := pathsMove(env, []string{"docs", "work/first"}, withFiles)
		var coded *cli.CodedError
		if !errors.As(err, &coded) || coded.Code != "exists" {
			t.Fatalf("paths move --with-files=%v to the current root: want an exists refusal, got %v",
				withFiles, err)
		}
	}
	if got := eventDetails(t, "docs", evPaths); len(got) != 1 {
		t.Fatalf("the refused moves left %d paths event(s) behind: %v", len(got), got)
	}
}

// TestOverlapWarningNamesADeterministicScope: the warning reports the first
// overlapping row the scan returns, and the scan had no ORDER BY, so which
// of several overlapping scopes it named was the storage engine's choice.
// Reporting completeness — naming every overlap — is #98's item, not this
// one; what this asserts is only that the one name is a stated one.
func TestOverlapWarningNamesADeterministicScope(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	stderr := &strings.Builder{}
	env := &cli.Env{Stdout: &strings.Builder{}, Stderr: stderr}
	for _, scope := range []string{"b", "a"} {
		if err := pathsSet(env, []string{"cls@" + scope, "work/shared"}, false, ""); err != nil {
			t.Fatalf("paths set cls@%s: %v", scope, err)
		}
	}
	stderr.Reset()
	if err := pathsSet(env, []string{"cls@c", "work/shared"}, false, ""); err != nil {
		t.Fatalf("paths set cls@c: %v", err)
	}
	if got := stderr.String(); !strings.Contains(got, `scope "a"`) {
		t.Fatalf("the overlap warning must name the first scope in scope order; got %q", got)
	}
}

// eventDetails reads one entity's `detail` column in seq order.
func eventDetails(t *testing.T, entity, event string) []string {
	t.Helper()

	rows, err := openInstanceRead(t).QueryContext(t.Context(),
		`SELECT detail FROM events WHERE entity = ? AND event = ? ORDER BY seq`, entity, event)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	var out []string
	for rows.Next() {
		var detail string
		if err := rows.Scan(&detail); err != nil {
			t.Fatal(err)
		}
		out = append(out, detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	return out
}
