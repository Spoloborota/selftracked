package cli_test

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// The dispatcher's half of §6.1's record shape 2 (amendment
// `the-journal-record-names-its-shape`): the help marker on every path that
// serves a page, and the 40-rune bound on the argv a refused invocation
// records. The fixture registry's `probe` (two positionals) and `duo` (a
// two-level verb) reach every early return the dispatcher has.

// shapeRecord is the slice of one record these tests read.
type shapeRecord struct {
	Shape int `json:"record_shape"`
	Cmd   struct {
		Verb        string   `json:"verb"`
		Sub         string   `json:"sub"`
		Positionals []string `json:"positionals"`
		Help        *bool    `json:"help"`
		Argv        []string `json:"argv"`
	} `json:"cmd"`
	Result struct {
		Exit int    `json:"exit"`
		Code string `json:"code"`
	} `json:"result"`
}

// runJournalled runs one invocation against the fixture registry in a fresh
// scratch tracker and returns its exit and the one record it left.
func runJournalled(t *testing.T, args []string) (int, shapeRecord, map[string]json.RawMessage) {
	t.Helper()

	journalTracker(t)
	var out, errb strings.Builder
	code := cli.Run(fixtureRegistry(), &cli.Env{Stdout: &out, Stderr: &errb}, args)
	lines := journalLines(t)
	if len(lines) != 1 {
		t.Fatalf("%v: want one journal record, got %d", args, len(lines))
	}
	var rec shapeRecord
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatalf("%v: the record does not decode: %v", args, err)
	}
	var cmd map[string]json.RawMessage
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(lines[0]), &doc); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(doc["cmd"], &cmd); err != nil {
		t.Fatal(err)
	}

	return code, rec, cmd
}

// TestEveryHelpPathIsJournalledAsHelp is #322: each path that answers with a
// help page sets `cmd.help` and keeps the verb and subverb it resolved,
// while a version request and a page printed beside a usage refusal leave it
// false.
func TestEveryHelpPathIsJournalledAsHelp(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		exit int
		verb string
		sub  string
		help bool
	}{
		{"help in the verb slot", []string{"help"}, 0, telemetry.HelpVerb, "", true},
		{"-h in the verb slot", []string{"-h"}, 0, telemetry.HelpVerb, "", true},
		{"--help in the verb slot", []string{"--help"}, 0, telemetry.HelpVerb, "", true},
		{"a verb's page through help", []string{"help", "probe"}, 0, telemetry.HelpVerb, "", true},
		{"a sub's page through help", []string{"help", "duo", "add"}, 0, telemetry.HelpVerb, "", true},
		{"version is no help page", []string{"version"}, 0, telemetry.HelpVerb, "", false},
		{"a refused help request", []string{"help", "nosuch"}, 2, telemetry.HelpVerb, "", false},
		{"help in the subverb slot", []string{"duo", "help"}, 0, "duo", "", true},
		{"-h in the subverb slot", []string{"duo", "-h"}, 0, "duo", "", true},
		{"-h in a positional slot", []string{"duo", "add", "-h"}, 0, "duo", "add", true},
		{"-h reaching the flag parser", []string{"probe", "a", "b", "-h"}, 0, "probe", "", true},
		{"--help among surplus tokens", []string{"probe", "a", "b", "c", "--help"}, 0, "probe", "", true},
		{"a two-level verb given no subverb", []string{"duo"}, 2, "duo", "", false},
		{"a bare strk", []string{}, 2, telemetry.NoVerb, "", false},
		{"an ordinary call", []string{"probe", "a", "b"}, 0, "probe", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, rec, _ := runJournalled(t, tc.args)

			if code != tc.exit || rec.Result.Exit != tc.exit {
				t.Fatalf("exit %d, journalled %d; want %d", code, rec.Result.Exit, tc.exit)
			}
			if rec.Shape != telemetry.RecordShape {
				t.Fatalf("record_shape = %d; want %d", rec.Shape, telemetry.RecordShape)
			}
			if rec.Cmd.Help == nil {
				t.Fatal("cmd.help is absent; §6.1 makes it present on every record")
			}
			if *rec.Cmd.Help != tc.help {
				t.Fatalf("cmd.help = %v; want %v", *rec.Cmd.Help, tc.help)
			}
			if rec.Cmd.Verb != tc.verb || rec.Cmd.Sub != tc.sub {
				t.Fatalf("journalled as %q %q; want %q %q", rec.Cmd.Verb, rec.Cmd.Sub, tc.verb, tc.sub)
			}
		})
	}
}

// TestRefusedArgvIsClippedAndTheCallersArgvIsNot is #328: the argv a
// refused invocation records has each token held to 40 runes plus §5.9's
// marker — cut by rune, not byte — while a token within the bound is
// recorded whole and the caller's own slice is never rewritten.
func TestRefusedArgvIsClippedAndTheCallersArgvIsNot(t *testing.T) {
	long := strings.Repeat("é", 50)
	clipped := strings.Repeat("é", 40) + "…"
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"a usage refusal", []string{"probe", "a", "b", long}, []string{"probe", "a", "b", clipped}},
		{"an unknown verb", []string{long, "x"}, []string{clipped, "x"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			given := slices.Clone(tc.args)
			code, rec, _ := runJournalled(t, given)

			if code != 2 || rec.Result.Code != telemetry.CodeUsage {
				t.Fatalf("exit %d code %q; want a usage refusal", code, rec.Result.Code)
			}
			if !slices.Equal(rec.Cmd.Argv, tc.want) {
				t.Fatalf("cmd.argv = %q; want %q", rec.Cmd.Argv, tc.want)
			}
			if !slices.Equal(given, tc.args) {
				t.Fatalf("the dispatcher rewrote the caller's argv: %q; want %q", given, tc.args)
			}
		})
	}
}

// TestArgvIsNotRecordedOnAnAcceptedCall: the bound applies to what is
// recorded, and on an accepted call nothing is — the long positional rides
// `cmd.positionals` as the caller typed it, and `cmd.argv` is absent.
func TestArgvIsNotRecordedOnAnAcceptedCall(t *testing.T) {
	long := strings.Repeat("é", 50)

	code, rec, cmd := runJournalled(t, []string{"probe", "a", long})

	if code != 0 {
		t.Fatalf("exit %d; want 0", code)
	}
	if _, ok := cmd["argv"]; ok {
		t.Fatalf("cmd.argv is present on an accepted call: %s", cmd["argv"])
	}
	if !slices.Equal(rec.Cmd.Positionals, []string{"a", long}) {
		t.Fatalf("cmd.positionals = %q; want the caller's tokens whole", rec.Cmd.Positionals)
	}
}

// TestInitIsJournalledAsARowAndAFileWrite is §6.1's `wrote_row` read
// literally: `init` commits the seeded meta and path-dictionary rows, and
// only `load`'s rebuild is exempt, so its record sets both markers. It runs
// the shipped `init` in an empty working directory, which the record is
// written into once `init` has created the tracker there.
func TestInitIsJournalledAsARowAndAFileWrite(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")
	var out, errb strings.Builder

	code := cli.Run(catalogRegistry(t), &cli.Env{Stdout: &out, Stderr: &errb}, []string{"init"})

	if code != 0 {
		t.Fatalf("init exited %d: %s", code, errb.String())
	}
	lines := journalLines(t)
	if len(lines) != 1 {
		t.Fatalf("want one journal record, got %d", len(lines))
	}
	var rec struct {
		Result struct {
			WroteRow  *bool `json:"wrote_row"`
			WroteFile *bool `json:"wrote_file"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatal(err)
	}
	if rec.Result.WroteRow == nil || rec.Result.WroteFile == nil {
		t.Fatalf("a write marker is absent from the init record: %s", lines[0])
	}
	if !*rec.Result.WroteRow || !*rec.Result.WroteFile {
		t.Fatalf("wrote_row %v, wrote_file %v; want true, true", *rec.Result.WroteRow, *rec.Result.WroteFile)
	}
}

// TestAnExplicitFlagReachesCmdFlags is §6.1's `cmd` group end to end: a flag
// the caller set reaches `cmd.flags` through the dispatcher's own population
// of the record — a free-text flag such as `--note` as its length and, when
// the instance is salted, its digest (shape 6), never its text.
func TestAnExplicitFlagReachesCmdFlags(t *testing.T) {
	code, _, cmd := runJournalled(t, []string{"probe", "a", "b", "--note", "n"})
	if code != 0 {
		t.Fatalf("probe exited %d", code)
	}
	var flags map[string]string
	if err := json.Unmarshal(cmd["flags"], &flags); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^len:1( d:[0-9a-f]{12})?$`).MatchString(flags["note"]) {
		t.Fatalf("cmd.flags = %+v; want note as len:1 with an optional digest", flags)
	}
}

// TestAHelpRecordKeepsItsTopic is shape 5's help topic (task #483): the
// tokens after a help or version token are the `<help>` record's
// positionals, each held to 40 runes with the marker.
func TestAHelpRecordKeepsItsTopic(t *testing.T) {
	long := strings.Repeat("é", 50)
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"a verb's page", []string{"help", "probe"}, []string{"probe"}},
		{"a sub's page", []string{"help", "duo", "add"}, []string{"duo", "add"}},
		{"the index", []string{"help"}, []string{}},
		{"an unknown topic, clipped", []string{"help", long}, []string{strings.Repeat("é", 40) + "…"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, rec, _ := runJournalled(t, tc.args)

			if rec.Cmd.Verb != telemetry.HelpVerb || !slices.Equal(rec.Cmd.Positionals, tc.want) {
				t.Fatalf("journalled %q with positionals %q; want %q %q",
					rec.Cmd.Verb, rec.Cmd.Positionals, telemetry.HelpVerb, tc.want)
			}
		})
	}
}

// TestAFlagParseRefusalClipsTheToken is task #488: the flag parser's own
// message quotes the caller's token, and the refusal holds it to the bound
// every other refusal echo keeps.
func TestAFlagParseRefusalClipsTheToken(t *testing.T) {
	journalTracker(t)
	var out, errb strings.Builder
	flagName := "--" + strings.Repeat("x", 1000)
	code := cli.Run(fixtureRegistry(), &cli.Env{Stdout: &out, Stderr: &errb}, []string{"probe", "a", "b", flagName})

	if code != 2 {
		t.Fatalf("exit %d; want 2", code)
	}
	if strings.Contains(errb.String(), strings.Repeat("x", 41)) {
		t.Fatalf("the refusal echoes more than 40 runes of the token: %d bytes on stderr", errb.Len())
	}
	if !strings.Contains(errb.String(), strings.Repeat("x", 30)) {
		t.Fatalf("the refusal no longer names the token at all: %q", errb.String())
	}
}

// TestARefusedCallsArgvDigestsAFreeTextValue is task #422 on the refused
// path: the argv a usage refusal records keeps a free-text flag's value only
// as its length and digest, in both spellings.
func TestARefusedCallsArgvDigestsAFreeTextValue(t *testing.T) {
	_, rec, _ := runJournalled(t, []string{
		"probe", "a", "b", "c", "--note", "hunter2", "--note=hunter2",
		"--note", "-hunter2", "--commits", "legacy: hunter2", "--json",
	})
	if rec.Result.Code != telemetry.CodeUsage {
		t.Fatalf("code %q; want a usage refusal", rec.Result.Code)
	}
	joined := strings.Join(rec.Cmd.Argv, " ")
	if strings.Contains(joined, "hunter2") {
		t.Fatalf("the refused call's argv kept the free-text value: %q", rec.Cmd.Argv)
	}
	if !slices.Contains(rec.Cmd.Argv, "len:7") && !regexp.MustCompile(`len:7 d:[0-9a-f]{12}`).MatchString(joined) {
		t.Fatalf("argv %q carries no length-and-digest form", rec.Cmd.Argv)
	}
}

// TestARefusedCallsArgvKeepsAPositionalAsTyped is the other side of the same
// reading: a token after `--` is a positional even when it begins with a
// dash, and the token after a boolean flag is not that flag's value, so the
// refused call's argv keeps both as typed.
func TestARefusedCallsArgvKeepsAPositionalAsTyped(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"a dashed token after --", []string{"probe", "a", "b", "--", "-word"}},
		{"a word after a boolean flag", []string{"probe", "a", "b", "--json", "word"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, rec, _ := runJournalled(t, tc.args)

			if rec.Result.Code != telemetry.CodeUsage {
				t.Fatalf("code %q; want a usage refusal", rec.Result.Code)
			}
			if !slices.Equal(rec.Cmd.Argv, tc.args) {
				t.Fatalf("cmd.argv = %q; want %q as typed", rec.Cmd.Argv, tc.args)
			}
		})
	}
}
