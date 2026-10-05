package verb

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// The amendment `invalid-utf8-is-refused-at-every-text-door`. §8.1's first
// claim about the dump is that the FILE is UTF-8, and that claim held only by
// accident: the control-character gate ranges over runes, so an invalid byte
// reached it as U+FFFD — neither `< 0x20` nor `0x7f` — and was stored, after
// which both tracked artifacts failed to decode. The JSON reader failed the
// other way, substituting U+FFFD while decoding and changing the operator's
// bytes at exit 0.
//
// Every assertion below is made on BYTES, never on a rendered string: a
// terminal and a JSON encoder both substitute U+FFFD on the way out, which is
// how the whole class stayed invisible. Every hostile value is built at run
// time from an ESCAPED literal, so no tracked file in this repository holds
// the bytes these tests are about.

// invalidByte is a lone continuation-less 0xff: valid UTF-8 has no such byte
// at any position. `bad` in front of it fixes the offset a refusal must name
// at 3, so an offset read off the value rather than computed would show.
const (
	invalidByte  = "\xff"
	invalidAt    = "(first invalid byte at offset 3)"
	invalidValue = "bad" + invalidByte + "value"
)

// lawful is multi-byte content the two rules deliberately store: U+0080 is C1,
// U+2028 is a line separator, and U+2605 is three bytes wide. Spelled as
// escapes because the property under test is a byte width, not a glyph.
const lawful = "lawful \u2605 \u0080 \u2028 content"

// derivedPair reads both tracked artifacts as text and fails the test if
// either has stopped decoding — the damage this amendment exists to prevent,
// stated at the two files it is defined on.
func derivedPair(t *testing.T, dir string) (string, string) {
	t.Helper()

	dumpText := readDerived(t, filepath.Join(dir, instanceDir, dumpFile))
	stateText := readDerived(t, filepath.Join(dir, instanceDir, stateFile))
	if !utf8.ValidString(dumpText) {
		t.Error("dump.sql does not decode as UTF-8")
	}
	if !utf8.ValidString(stateText) {
		t.Error("STATE.md does not decode as UTF-8")
	}
	return dumpText, stateText
}

// requireUnchanged is the "no row inserted" assertion in its strongest form:
// a refused write leaves the serialized store byte-identical, which covers
// every column the verb would have touched without naming them one by one.
func requireUnchanged(t *testing.T, dir, wantDump, wantState string) {
	t.Helper()

	gotDump, gotState := derivedPair(t, dir)
	if gotDump != wantDump {
		t.Error("a refused write changed dump.sql")
	}
	if gotState != wantState {
		t.Error("a refused write changed STATE.md")
	}
}

// requireSafeMessage: the refusal itself is valid UTF-8 and carries none of
// the bytes it reports. A message that echoed them would be the defect's
// second copy, riding a JSON `error.message` this time.
func requireSafeMessage(t *testing.T, msg string) {
	t.Helper()

	if !utf8.ValidString(msg) {
		t.Errorf("the refusal message is not valid UTF-8: %q", msg)
	}
	if strings.Contains(msg, invalidByte) {
		t.Errorf("the refusal message emitted the invalid byte it reports: %q", msg)
	}
}

// importCorpus writes a corpus under the name the reader is inferred from and
// runs the verb against an already-seeded instance.
func importCorpus(t *testing.T, dir, name, body string, legacy bool) error {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	e := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	return runImport(e, path, "", legacy)
}

// seedImportTarget gives an import test an instance whose DERIVED PAIR
// exists: seedInstance writes the dump alone, and STATE.md — half of what
// this amendment defends — is written by the verb tail.
func seedImportTarget(t *testing.T, dir string) {
	t.Helper()

	seedInstance(t, dir)
	runVerb(t, verbCreate, "--title", "a task the derived pair is written for")
}

// TestWriteDoorsRefuseInvalidUTF8 walks the argv doors §8.1's rule binds,
// sampled the way TC-DISP-37 samples the control-character gate and extended
// by `epic dissolve --why` — the door that reached no gate at all (task
// #194), and the one a sample built from the doors already calling
// validateText would have passed green over.
func TestWriteDoorsRefuseInvalidUTF8(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	runVerb(t, verbCreate, "--title", "a task the battery edits")
	runVerb(t, verbEpic, verbCreate, "host", "--goal", "a lawful goal")
	runVerb(t, verbStory, subAdd, "host", "--title", "a lawful story")

	wantDump, wantState := derivedPair(t, dir)

	for name, argv := range map[string][]string{
		"create --title":       {verbCreate, "--title", invalidValue},
		"edit --title":         {"edit", "#1", "--title", invalidValue},
		"epic create --goal":   {verbEpic, verbCreate, "second", "--goal", invalidValue},
		"park --why":           {evPark, "#1", "--why", invalidValue},
		"criteria add --text":  {verbCriteria, subAdd, "host", "--text", invalidValue},
		"story block --reason": {verbStory, "block", "host", "S1", "--reason", invalidValue},
		"epic dissolve --why":  {verbEpic, subDissolve, "host", "--why", invalidValue},
	} {
		t.Run(name, func(t *testing.T) {
			code, gotCode, msg := runVerbRefused(t, argv...)
			if code != refusal {
				t.Errorf("exit = %d, want %d (§6.1 fixes a verb-body refusal at 1)", code, refusal)
			}
			if gotCode != codeInvalidUTF8 {
				t.Errorf("code = %q, want %q", gotCode, codeInvalidUTF8)
			}
			if !strings.Contains(msg, "is not valid UTF-8 "+invalidAt) {
				t.Errorf("the refusal names neither the fault nor the offset: %q", msg)
			}
			requireSafeMessage(t, msg)
		})
	}

	requireUnchanged(t, dir, wantDump, wantState)
}

// TestEpicDissolveValidatesWhyAtTheDoor is task #194's own assertion, and it
// covers BOTH write-time text rules: the verb bypassed the control-character
// gate as well, which is a defect against §8.1 as it read before this
// amendment. `why` reaches three columns from that door — the epic's
// status_note, the epic event's detail, and every auto-dissolved story's
// worklog note — so the unchanged-store assertion is what proves the cascade
// wrote nothing either.
func TestEpicDissolveValidatesWhyAtTheDoor(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	runVerb(t, verbEpic, verbCreate, "host", "--goal", "a lawful goal")
	runVerb(t, verbStory, subAdd, "host", "--title", "a story the cascade would dissolve")

	wantDump, wantState := derivedPair(t, dir)

	for name, tc := range map[string]struct{ why, code string }{
		"an invalid sequence": {invalidValue, codeInvalidUTF8},
		"a control byte":      {"bad\x1fvalue", codeControlChars},
	} {
		t.Run(name, func(t *testing.T) {
			code, gotCode, msg := runVerbRefused(t, verbEpic, subDissolve, "host", "--why", tc.why)
			if code != refusal {
				t.Errorf("exit = %d, want %d", code, refusal)
			}
			if gotCode != tc.code {
				t.Errorf("code = %q, want %q", gotCode, tc.code)
			}
			requireSafeMessage(t, msg)
		})
	}

	requireUnchanged(t, dir, wantDump, wantState)
}

// zwsp is U+200B, one member of §6.1's enumerated invisible set: a value of
// nothing but this satisfies every non-empty CHECK the schema declares and
// renders as nothing in a terminal. Spelled as an escape on this file's own
// convention.
const zwsp = "\u200b"

// TestCreateRefusesAnInvisibleOnlyTitle is the door half of the amendment
// `blank-text-names-its-invisible-set` (task #173): a title that is nothing
// but invisible runes is refused where it used to be stored, and the
// unchanged derived pair is what proves the refusal came before the write.
// The positive control in the same test is the case a widening must not
// break — one visible rune beside the same invisible one is text.
func TestCreateRefusesAnInvisibleOnlyTitle(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	runVerb(t, verbCreate, "--title", "a task the derived pair is written for")

	wantDump, wantState := derivedPair(t, dir)

	code, gotCode, msg := runVerbRefused(t, verbCreate, "--title", zwsp)
	if code != refusal {
		t.Errorf("exit = %d, want %d (§6.1 fixes a verb-body refusal at 1)", code, refusal)
	}
	if gotCode != "usage" {
		t.Errorf("code = %q, want %q", gotCode, "usage")
	}
	// The message is the one the door already carried; this amendment
	// changes no refusal wording.
	if msg != "create requires --title carrying text" {
		t.Errorf("message = %q, want the door's existing refusal", msg)
	}
	requireSafeMessage(t, msg)
	if strings.Contains(msg, zwsp) {
		t.Error("the refusal echoed the invisible rune it reports")
	}
	requireUnchanged(t, dir, wantDump, wantState)

	// The positive control: the same rune beside a visible one is text.
	runVerb(t, verbCreate, "--title", "a"+zwsp)
	dumpText, _ := derivedPair(t, dir)
	if !strings.Contains(dumpText, "a"+zwsp) {
		t.Error("a value mixing a visible rune with an invisible one did not reach the dump verbatim")
	}
}

// TestImportRefusesAnInvalidUTF8Corpus is mechanism 2: the corpus is judged
// as bytes above the reader selection, so both readers are covered by one
// check. The md-table half would also have been caught at the write-time gate
// once mechanism 1 landed; the JSON half would not — its evidence is consumed
// by the decoder, which is why the file-level check is the one that closes it.
func TestImportRefusesAnInvalidUTF8Corpus(t *testing.T) {
	for name, tc := range map[string]struct{ file, body string }{
		"md-table": {
			"corpus.md",
			"## tasks\n| title |\n| --- |\n| " + invalidValue + " |\n",
		},
		"json": {
			"corpus.json",
			`{"tasks":[{"title":"` + invalidValue + `"}]}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := gitRepo(t)
			seedImportTarget(t, dir)
			wantDump, wantState := derivedPair(t, dir)

			err := importCorpus(t, dir, tc.file, tc.body, false)
			if err == nil {
				t.Fatal("the corpus must be refused")
			}
			var coded *cli.CodedError
			if !errors.As(err, &coded) || coded.Status != refusal {
				t.Fatalf("§6.1 makes this a domain refusal at exit 1, got %v", err)
			}
			if coded.Code != "format" {
				t.Errorf("code = %q, want \"format\" — the token the reader-level faults carry", coded.Code)
			}
			if !strings.Contains(coded.Message, tc.file) ||
				!strings.Contains(coded.Message, "is not valid UTF-8 (first invalid byte at offset") {
				t.Errorf("the refusal names neither the file nor the offset: %q", coded.Message)
			}
			requireSafeMessage(t, coded.Message)

			requireUnchanged(t, dir, wantDump, wantState)
			// The assertion that separates this door from a decoder that
			// substituted and then refused for another reason: the store holds
			// no replacement character either.
			if strings.Contains(wantDump, "\ufffd") {
				t.Error("the store holds a U+FFFD the operator never wrote")
			}
		})
	}
}

// TestLawfulMultiByteContentStillStores is the regression guard the rule's
// shape invites: a validity check written as an ASCII check would refuse
// every one of these, and two of them (U+0080, U+2028) are content the
// control-character gate deliberately stores.
func TestLawfulMultiByteContentStillStores(t *testing.T) {
	dir := gitRepo(t)
	seedImportTarget(t, dir)

	runVerb(t, verbCreate, "--title", lawful)
	// `--legacy`, for the import-time date a task row with no explicit date
	// needs — nothing this test asserts turns on it.
	if err := importCorpus(t, dir, "corpus.json",
		`{"tasks":[{"title":"imported `+lawful+`"}]}`, true); err != nil {
		t.Fatalf("a corpus of lawful multi-byte content must import: %v", err)
	}

	dumpText, _ := derivedPair(t, dir)
	if !strings.Contains(dumpText, lawful) || !strings.Contains(dumpText, "imported "+lawful) {
		t.Error("lawful multi-byte content did not reach the dump verbatim")
	}
}
