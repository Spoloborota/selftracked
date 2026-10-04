package verb

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// TestWritePipelineOrder proves INV-180 as an ORDER, not an
// implementation detail: gate → divergence → transaction → dump →
// STATE.md slot → sidecar → optimize. The S5a close review found the
// sidecar written before the STATE slot (a latent §6.1 inversion); this
// test is what keeps it fixed.
func TestWritePipelineOrder(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	var steps []string
	traceStep = func(s string) { steps = append(steps, s) }
	t.Cleanup(func() { traceStep = nil })

	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		if _, err := tx.ExecContext(context.Background(),
			`INSERT INTO tasks (title, created_at, updated_at) VALUES ('t', 'd', 'd')`); err != nil {
			return nil, fmt.Errorf("seed write: %w", err)
		}
		return []Event{{Entity: "#1", Event: evCreate, Detail: "t"}}, nil
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	want := "gate divergence transaction dump state sidecar optimize"
	if got := strings.Join(steps, " "); got != want {
		t.Fatalf("pipeline order:\n got %s\nwant %s", got, want)
	}
}

// TestInvisibleRuneEnumeratesTheSpecSet walks §6.1's enumerated invisible
// set (amendment `blank-text-names-its-invisible-set`, task #173) one case
// per class and per named singleton, and the same runes back through
// blankText. Every hostile value is spelled as an ESCAPED literal and never
// pasted — the convention internal/verb/utf8_doors_test.go states for the
// same reason: no tracked file in this repository holds the runes these
// tests are about.
func TestInvisibleRuneEnumeratesTheSpecSet(t *testing.T) {
	invisible := map[string]rune{
		"Cf: zero-width space":          '\u200b',
		"Cf: zero-width non-joiner":     '\u200c',
		"Cf: zero-width joiner":         '\u200d',
		"Cf: word joiner":               '\u2060',
		"Cf: byte-order mark":           '\ufeff',
		"Cf: soft hyphen":               '\u00ad',
		"Cf: left-to-right mark":        '\u200e',
		"Cf: left-to-right embedding":   '\u202a',
		"Cf: Mongolian vowel separator": '\u180e',
		"C1: first":                     '\u0080',
		"C1: last":                      '\u009f',
		"variation selector 1":          '\ufe00',
		"variation selector 16":         '\ufe0f',
		"variation selector 17":         '\U000e0100',
		"variation selector 256":        '\U000e01ef',
		"Hangul filler U+115F":          '\u115f',
		"Hangul filler U+1160":          '\u1160',
		"Hangul filler U+3164":          '\u3164',
		"Hangul filler U+FFA0":          '\uffa0',
		"blank braille pattern":         '\u2800',
	}
	var all strings.Builder
	for name, r := range invisible {
		all.WriteRune(r)
		if !textrules.Invisible(r) {
			t.Errorf("invisibleRune(%s, U+%04X) = false, want true", name, r)
		}
		if !blankText(string(r)) {
			t.Errorf("blankText(%s, U+%04X) = false; one invisible rune carries no text", name, r)
		}
		// Padded with white space: the value a door receives when a paste
		// carried a stray space with it.
		if !blankText(" " + string(r) + "\t") {
			t.Errorf("blankText(padded %s) = false; TrimSpace runs before the walk", name)
		}
	}
	// A mixture of every member is still nothing but invisible runes.
	if !blankText(all.String()) {
		t.Error("blankText(every enumerated rune together) = false, want true")
	}

	// Blank exactly as before this amendment: the widening adds cases and
	// removes none.
	for name, s := range map[string]string{
		"empty":             "",
		"three spaces":      "   ",
		"tab and newline":   "\t\n",
		"no-break space":    "\u00a0",
		"line separator":    "\u2028",
		"NEL, a C1 control": "\u0085",
	} {
		if !blankText(s) {
			t.Errorf("blankText(%s) = false, want true", name)
		}
	}

	// The half that matters: one visible rune makes the whole value text,
	// and nothing outside the enumerated set is invisible.
	for name, s := range map[string]string{
		"a letter":                    "a",
		"a letter then ZWSP":          "a\u200b",
		"ZWSP then a letter":          "\u200ba",
		"a combining mark on a base":  "e\u0301",
		"an emoji ZWJ sequence":       "\U0001f468\u200d\U0001f4bb",
		"a word carrying a ZWNJ":      "aaa\u200caaa",
		"a CJK ideograph":             "\u65e5",
		"a Hangul filler and a block": "\u3164\uac00",
		"a lone combining mark":       "\u034f",
		"a private-use code point":    "\ue000",
	} {
		if blankText(s) {
			t.Errorf("blankText(%s) = true; the value carries text", name)
		}
	}
	for name, r := range map[string]rune{
		"a letter":            'a',
		"a space":             ' ',
		"a tab":               '\t',
		"a no-break space":    '\u00a0',
		"a line separator":    '\u2028',
		"a combining acute":   '\u0301',
		"NUL, a C0 control":   '\x00',
		"DEL":                 '\x7f',
		"a grapheme joiner":   '\u034f',
		"a private-use point": '\ue000',
	} {
		if textrules.Invisible(r) {
			t.Errorf("invisibleRune(%s, U+%04X) = true; it is outside the enumerated set", name, r)
		}
	}
}

// gitInitScratch makes the scratch instance's directory a git repository:
// a runnable criterion is approved on this machine through the record in
// the git common directory (§6.2), so `criteria add --text '$ …'` outside
// git is the `git` refusal, not a seeded fixture.
func gitInitScratch(t *testing.T, dir string) {
	t.Helper()
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init %s: %v\n%s", dir, err, out)
	}
}

func seedInstance(t *testing.T, dir string) {
	t.Helper()
	gitInitScratch(t, dir)
	inst := filepath.Join(dir, instanceDir)
	if err := os.MkdirAll(inst, 0o750); err != nil {
		t.Fatal(err)
	}
	db, err := schema.Open(filepath.Join(inst, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	text, err := dump.Serialize(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if err := dump.WriteFiles(inst, text); err != nil {
		t.Fatal(err)
	}
}
