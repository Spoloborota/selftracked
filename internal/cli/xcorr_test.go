package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// This file pins the §11.4 dispatcher paragraph (docs/v0-spec.md:4862-4867)
// against the fixture registry `probe` (one level, arity 2) and `duo` (two
// levels), and the options document's §8 item 2
// (docs/research/2026-09-17-s8-correlation-options.md:534-540): the flag is
// accepted on every sub, absent from every help page and from `cmd.flags`, a
// `usage` refusal keeps it (and any raw value it carried) out of `cmd.argv`
// before the clip, and a caller's `--` still behaves as today.

// runJournalledDoc runs one invocation in a fresh scratch tracker and
// returns the exit code, the one record's top-level JSON undecoded — unlike
// runJournalled (journal_shape_test.go), which does not expose the
// top-level `corr` group this file needs — and the record's raw journal
// line, for a test that must scan the whole line rather than only the
// fields it already knows to check.
func runJournalledDoc(t *testing.T, args []string) (int, map[string]json.RawMessage, string) {
	t.Helper()

	journalTracker(t)
	var out, errb strings.Builder
	code := cli.Run(fixtureRegistry(), &cli.Env{Stdout: &out, Stderr: &errb}, args)
	lines := journalLines(t)
	if len(lines) != 1 {
		t.Fatalf("%v: want one journal record, got %d", args, len(lines))
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(lines[0]), &doc); err != nil {
		t.Fatalf("%v: the record does not decode: %v", args, err)
	}

	return code, doc, lines[0]
}

// TestXCorrIsAcceptedOnEverySubAndCarriesCorr: a valid --x-corr exits 0 on a
// one-level verb, a two-level read sub and a two-level write sub, and the
// record's `corr` group carries exactly the pairs given.
func TestXCorrIsAcceptedOnEverySubAndCarriesCorr(t *testing.T) {
	for name, args := range map[string][]string{
		"one-level verb":        {"probe", "a", "b", "--x-corr=call=aaaaaaaaaaaa,role=claude"},
		"two-level verb, read":  {"duo", "list", "--x-corr=call=aaaaaaaaaaaa,role=claude"},
		"two-level verb, write": {"duo", "add", "x", "--x-corr=call=aaaaaaaaaaaa,role=claude"},
	} {
		t.Run(name, func(t *testing.T) {
			code, doc, _ := runJournalledDoc(t, args)
			if code != 0 {
				t.Fatalf("%v: exit %d; want 0", args, code)
			}
			raw, ok := doc["corr"]
			if !ok {
				t.Fatalf("%v: record carries no corr group", args)
			}
			var corr struct {
				Call string `json:"call"`
				Role string `json:"role"`
			}
			if err := json.Unmarshal(raw, &corr); err != nil {
				t.Fatal(err)
			}
			if corr.Call != "aaaaaaaaaaaa" || corr.Role != "claude" {
				t.Fatalf("corr = %+v", corr)
			}
		})
	}
}

// TestXCorrIsAbsentFromHelpPages: the hidden flag names itself nowhere on a
// sub's page or the two-level index, reached through both help spellings
// (docs/v0-spec.md:2666-2669).
func TestXCorrIsAbsentFromHelpPages(t *testing.T) {
	for _, args := range [][]string{
		{"help", "probe"},
		{"probe", "-h"},
		{"help", "duo", "list"},
		{"duo", "list", "--help"},
	} {
		_, out, _ := runCLI(t, args...)
		if strings.Contains(out, "x-corr") {
			t.Fatalf("%v: the help page names the hidden flag: %q", args, out)
		}
	}
}

// TestXCorrIsAbsentFromCmdFlags: `cmd.flags` never carries the hidden flag,
// on success or on a refusal, while an ordinary flag beside it still does.
func TestXCorrIsAbsentFromCmdFlags(t *testing.T) {
	_, doc, _ := runJournalledDoc(t, []string{"probe", "a", "b", "--note", "n", "--x-corr=call=aaaaaaaaaaaa"})
	var cmd struct {
		Flags map[string]string `json:"flags"`
	}
	if err := json.Unmarshal(doc["cmd"], &cmd); err != nil {
		t.Fatal(err)
	}
	if _, ok := cmd.Flags["x-corr"]; ok {
		t.Fatalf("cmd.flags carries the hidden flag: %+v", cmd.Flags)
	}
	if cmd.Flags["note"] != "n" {
		t.Fatalf("an ordinary flag beside it went missing: %+v", cmd.Flags)
	}
}

// TestXCorrRefusalKeepsTheRawValueOutOfArgvAndMessage pins §14/§6.1: a raw,
// non-digest id given through --x-corr is a usage refusal whose record
// carries that id in neither cmd.flags, cmd.argv nor the refusal message
// itself, nor anywhere else in the journal line.
func TestXCorrRefusalKeepsTheRawValueOutOfArgvAndMessage(t *testing.T) {
	const rawID = "not-a-digest-id-raw"
	for name, args := range map[string][]string{
		"equals": {"probe", "a", "b", "--x-corr=call=" + rawID},
		"space":  {"probe", "a", "b", "--x-corr", "call=" + rawID},
	} {
		t.Run(name, func(t *testing.T) { refusalKeepsRawOut(t, args, rawID) })
	}
}

func refusalKeepsRawOut(t *testing.T, args []string, rawID string) {
	t.Helper()
	msg := wantUsage(t, args...)
	if strings.Contains(msg, rawID) {
		t.Fatalf("the refusal message carries the raw id: %q", msg)
	}

	_, doc, line := runJournalledDoc(t, args)
	if strings.Contains(line, rawID) {
		t.Fatalf("the journal record carries the raw id somewhere in the line: %s", line)
	}
	var cmd struct {
		Argv  []string          `json:"argv"`
		Flags map[string]string `json:"flags"`
	}
	if err := json.Unmarshal(doc["cmd"], &cmd); err != nil {
		t.Fatal(err)
	}
	for _, tok := range cmd.Argv {
		if strings.Contains(tok, rawID) {
			t.Fatalf("cmd.argv carries the raw id: %v", cmd.Argv)
		}
	}
	if _, ok := cmd.Flags["x-corr"]; ok {
		t.Fatalf("cmd.flags carries the hidden flag on a refusal too: %+v", cmd.Flags)
	}
	if _, ok := doc["corr"]; ok {
		t.Fatal("a refused --x-corr still produced a corr group")
	}
}

// TestXCorrIsJudgedOnHelpAndVersionRoutes: §11.4's "anything else is a
// usage refusal" holds on every route. A malformed value is refused — with
// stdout silent, before any page prints — where the call would otherwise be
// answered by a help page, an index or the version, and a valid one is
// never silently dropped there either.
func TestXCorrIsJudgedOnHelpAndVersionRoutes(t *testing.T) {
	for _, args := range [][]string{
		{"--x-corr=garbage"},
		{"help", "--x-corr=garbage"},
		{"help", "probe", "--x-corr=garbage"},
		{"-h", "--x-corr=garbage"},
		{"version", "--x-corr=garbage"},
		{"--version", "--x-corr=garbage"},
		{"probe", "-h", "--x-corr=garbage"},
		{"duo", "--x-corr=garbage"},
		{"duo", "-h", "--x-corr=garbage"},
		{"duo", "list", "--help", "--x-corr=garbage"},
	} {
		wantUsage(t, args...)
	}
}

// TestXCorrValidValueIsRecordedOnARefusal: §6.1 keys the `corr` group on
// a valid flag, not on the outcome, so a call the dispatcher refuses for
// another reason still carries it.
func TestXCorrValidValueIsRecordedOnARefusal(t *testing.T) {
	code, doc, _ := runJournalledDoc(t, []string{"probe", "a", "--x-corr=call=aaaaaaaaaaaa"})
	if code != 2 {
		t.Fatalf("exit %d; want 2 (probe takes two positionals)", code)
	}
	if _, ok := doc["corr"]; !ok {
		t.Fatal("a refused call given a valid --x-corr carries no corr group")
	}
}

// TestXCorrDoubleDashStillBehavesAsToday: a caller's own `--` end-of-options
// marker still ends option parsing exactly as it does without the hidden
// flag — a token spelled like --x-corr after it is an ordinary trailing
// token, not swallowed as correlation data.
func TestXCorrDoubleDashStillBehavesAsToday(t *testing.T) {
	msg := wantUsage(t, "probe", "a", "b", "--", "--x-corr=call=aaaaaaaaaaaa")
	if !strings.Contains(msg, "x-corr") {
		t.Fatalf("a token after -- must be treated literally, not consumed as --x-corr: %q", msg)
	}
}

// TestXCorrAsAnotherFlagsValueIsThatValue: a token a value-taking flag given
// without `=` reads as its own value is that flag's value, however it is
// spelled — it reaches the flag as typed and forges no `corr` group — while
// beside a boolean flag, which takes no value, the same token is still the
// hidden flag.
func TestXCorrAsAnotherFlagsValueIsThatValue(t *testing.T) {
	const tok = "--x-corr=call=aaaaaaaaaaaa"

	t.Run("value of a value-taking flag", func(t *testing.T) {
		code, doc, _ := runJournalledDoc(t, []string{"probe", "a", "b", "--note", tok})
		if code != 0 {
			t.Fatalf("exit %d; want 0", code)
		}
		if _, ok := doc["corr"]; ok {
			t.Fatal("another flag's value forged a corr group")
		}
		var cmd struct {
			Flags map[string]string `json:"flags"`
		}
		if err := json.Unmarshal(doc["cmd"], &cmd); err != nil {
			t.Fatal(err)
		}
		if cmd.Flags["note"] != tok {
			t.Fatalf("--note did not receive its value as typed: %+v", cmd.Flags)
		}
	})
	t.Run("beside a boolean flag", func(t *testing.T) {
		code, doc, _ := runJournalledDoc(t, []string{"probe", "a", "b", "--json", tok})
		if code != 0 {
			t.Fatalf("exit %d; want 0", code)
		}
		if _, ok := doc["corr"]; !ok {
			t.Fatal("after a boolean flag the token is the hidden flag, yet the record carries no corr group")
		}
	})
}

// TestXCorrValidationMatrix pins §11.4's shape rule pair by pair: the closed
// key set, at-most-once, the closed role vocabulary, role_key's gate on
// role, and the 12-lowercase-hex shape every other value takes.
func TestXCorrValidationMatrix(t *testing.T) {
	valid := func(t *testing.T, value string) {
		t.Helper()
		code, _, errb := runCLI(t, "probe", "a", "b", "--x-corr="+value)
		if code != 0 {
			t.Fatalf("%q: exit %d, stderr %q; want 0", value, code, errb)
		}
	}
	refused := func(t *testing.T, value string) {
		t.Helper()
		wantUsage(t, "probe", "a", "b", "--x-corr="+value)
	}

	t.Run("valid full set", func(t *testing.T) {
		valid(t, "call=aaaaaaaaaaaa,turn=bbbbbbbbbbbb,agent=cccccccccccc,role=plugin,role_key=dddddddddddd")
	})
	t.Run("valid role alone", func(t *testing.T) { valid(t, "role=Explore") })
	t.Run("role_key beside custom", func(t *testing.T) { valid(t, "role=custom,role_key=dddddddddddd") })

	t.Run("empty value", func(t *testing.T) { refused(t, "") })
	t.Run("unknown key", func(t *testing.T) { refused(t, "bogus=aaaaaaaaaaaa") })
	t.Run("duplicate key", func(t *testing.T) { refused(t, "call=aaaaaaaaaaaa,call=bbbbbbbbbbbb") })
	t.Run("role outside vocabulary", func(t *testing.T) { refused(t, "role=nope") })
	t.Run("role_key without plugin or custom", func(t *testing.T) { refused(t, "role=claude,role_key=dddddddddddd") })
	t.Run("id too short", func(t *testing.T) { refused(t, "call=aaaa") })
	t.Run("id uppercase", func(t *testing.T) { refused(t, "call=AAAAAAAAAAAA") })
	t.Run("id non-hex", func(t *testing.T) { refused(t, "call=zzzzzzzzzzzz") })
	t.Run("malformed pair, no equals", func(t *testing.T) { refused(t, "call") })
}

// TestXCorrSpellings: every spelling Go's flag package would accept
// for a string-valued flag is recognised and stripped before cmd.argv is
// captured — the `=` form with one or two dashes, and the space-separated
// form with one or two dashes.
func TestXCorrSpellings(t *testing.T) {
	for name, args := range map[string][]string{
		"long, equals":  {"probe", "a", "b", "--x-corr=call=aaaaaaaaaaaa"},
		"short, equals": {"probe", "a", "b", "-x-corr=call=aaaaaaaaaaaa"},
		"long, space":   {"probe", "a", "b", "--x-corr", "call=aaaaaaaaaaaa"},
		"short, space":  {"probe", "a", "b", "-x-corr", "call=aaaaaaaaaaaa"},
	} {
		t.Run(name, func(t *testing.T) {
			code, doc, _ := runJournalledDoc(t, args)
			if code != 0 {
				t.Fatalf("%v: exit %d; want 0", args, code)
			}
			if _, ok := doc["corr"]; !ok {
				t.Fatalf("%v: record carries no corr group", args)
			}
			var cmd struct {
				Argv []string `json:"argv"`
			}
			if err := json.Unmarshal(doc["cmd"], &cmd); err != nil {
				t.Fatal(err)
			}
			for _, tok := range cmd.Argv {
				if strings.Contains(tok, "x-corr") || strings.Contains(tok, "aaaaaaaaaaaa") {
					t.Fatalf("%v: cmd.argv still carries the flag or its value: %v", args, cmd.Argv)
				}
			}
		})
	}
}

// TestXCorrRepeatedTokenIsRefused: a second --x-corr token, any
// spelling, is refused rather than letting the last one silently win.
func TestXCorrRepeatedTokenIsRefused(t *testing.T) {
	wantUsage(t, "probe", "a", "b",
		"--x-corr=call=aaaaaaaaaaaa", "--x-corr=call=bbbbbbbbbbbb")
	wantUsage(t, "probe", "a", "b",
		"--x-corr=call=aaaaaaaaaaaa", "-x-corr", "call=bbbbbbbbbbbb")
}

// TestPositionalsEndResolvesAgainstTheRegistry is where §11.4's hook puts
// the flag: right after the positionals of a sub the registry resolves,
// and nowhere — ok false — for what the hook leaves alone.
func TestPositionalsEndResolvesAgainstTheRegistry(t *testing.T) {
	r := fixtureRegistry()
	for name, tc := range map[string]struct {
		args []string
		at   int
		ok   bool
	}{
		"one-level verb":          {[]string{"probe", "a", "b", "--json"}, 3, true},
		"two-level sub":           {[]string{"duo", "add", "x"}, 3, true},
		"two-level sub, no arity": {[]string{"duo", "list", "--json"}, 2, true},
		"too few positionals":     {[]string{"probe", "a"}, 0, false},
		"a flag in a positional":  {[]string{"probe", "a", "-b"}, 0, false},
		"missing subverb":         {[]string{"duo"}, 0, false},
		"unknown subverb":         {[]string{"duo", "nope"}, 0, false},
		"unknown verb":            {[]string{"nosuchverb", "a"}, 0, false},
		"help token":              {[]string{"probe", "a", "b", "-h"}, 0, false},
		"help word as subverb":    {[]string{"duo", "help"}, 0, false},
		"caller's double dash":    {[]string{"probe", "--", "a", "b"}, 0, false},
		"nothing":                 {nil, 0, false},
	} {
		at, ok := cli.PositionalsEndForTest(r, tc.args)
		if at != tc.at || ok != tc.ok {
			t.Errorf("%s: %v -> (%d, %v); want (%d, %v)", name, tc.args, at, ok, tc.at, tc.ok)
		}
	}
	if _, ok := (&cli.Env{}).PositionalsEnd([]string{"probe", "a", "b"}); ok {
		t.Error("an Env the dispatcher never ran resolved a command without a registry")
	}
}
