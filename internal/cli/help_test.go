package cli_test

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/version"
)

// hintShape is the runnable-command half of §6.1's hint bound, spelled here
// independently of the dispatcher's own pattern.
var hintShape = regexp.MustCompile(`^strk [a-z0-9 -]+$`)

// exitKeyLine is the exit-code key every page ends with, spelled here rather
// than read from the renderer.
const exitKeyLine = "exit: 0 ok · 1 refused · 2 usage or infrastructure\n"

// fixtureVerb returns one verb of the fixture registry.
func fixtureVerb(t *testing.T, name string) *cli.Verb {
	t.Helper()
	for _, v := range fixtureRegistry().Verbs() {
		if v.Name == name {
			return v
		}
	}
	t.Fatalf("fixture verb %s not registered", name)
	return nil
}

// wantHintedUsage asserts a usage refusal at exit 2 whose hint is exactly
// want, and returns stdout.
func wantHintedUsage(t *testing.T, want string, args ...string) string {
	t.Helper()
	code, out, errb := runCLI(t, args...)
	var doc errorDoc
	if err := json.Unmarshal([]byte(errb), &doc); err != nil {
		t.Fatalf("%v: stderr %q is not the JSON error object: %v", args, errb, err)
	}
	if code != 2 || doc.Error.Code != "usage" {
		t.Fatalf("%v: exit %d code %q; want 2 usage", args, code, doc.Error.Code)
	}
	if doc.Error.Hint == nil || *doc.Error.Hint != want {
		t.Fatalf("%v: stderr %q; want hint %q", args, errb, want)
	}
	return out
}

// wantPage asserts a served help form: exit 0, stderr silent, stdout exactly
// the page.
func wantPage(t *testing.T, page string, args ...string) {
	t.Helper()
	code, out, errb := runCLI(t, args...)
	if code != 0 || errb != "" {
		t.Fatalf("%v: exit %d stderr %q; want 0 and nothing", args, code, errb)
	}
	if out != page {
		t.Fatalf("%v: stdout differs from the page:\n%s\n--- want ---\n%s", args, out, page)
	}
}

// rootRow spells one root-page row independently of the renderer.
func rootRow(marker, name, summary string) string {
	return fmt.Sprintf("\n  %s   %-18s%s\n", marker, name, summary)
}

// TestHelpFormsAreByteIdentical (TC-HELP-01): `strk --help`, `strk -h` and
// `strk help` print the same root page at exit 0, and a bare strk prints the
// same bytes while refusing at exit 2 with the hint `strk help`.
func TestHelpFormsAreByteIdentical(t *testing.T) {
	t.Parallel()

	root := cli.RootPageForTest(fixtureRegistry())
	for _, args := range [][]string{{"help"}, {"-h"}, {"--help"}} {
		wantPage(t, root, args...)
	}
	if bare := wantHintedUsage(t, "strk help"); bare != root {
		t.Fatalf("a bare strk printed %q; want the root page", bare)
	}

	for _, row := range []string{
		rootRow(" ", "probe", "echo two positionals and a note"),
		rootRow("W", "duo add", "add one thing"),
		rootRow(" ", "duo list", "list the things"),
	} {
		if n := strings.Count(root, row); n != 1 {
			t.Errorf("row %q appears %d times on the root page; want once", row, n)
		}
	}
	read, write := strings.Index(root, "\nREAD — "), strings.Index(root, "\nWRITE — ")
	if read < 0 || write < 0 || read > write {
		t.Errorf("the sections are missing or out of order (READ at %d, WRITE at %d)", read, write)
	}
	for _, line := range []string{"\n  strk help refs ", "\n  strk --version "} {
		if !strings.Contains(root, line) {
			t.Errorf("the root page does not name %q", strings.TrimSpace(line))
		}
	}
	if !strings.HasSuffix(root, "\n"+exitKeyLine) {
		t.Errorf("the root page does not end with the exit-code key")
	}
}

// probePage is the fixture probe's whole page, in the fixed order §6.1 names.
const probePage = `strk probe — echo two positionals and a note
writes: no

usage:
  strk probe A B [--note N] [--json]

arguments:
  A  the first token
  B  the second token

flags:
  --json         machine-readable output
  --note string  a note

examples:
  $ strk probe a b --note n
    → probe a b note=n json=false

` + exitKeyLine + `see: strk help refs
`

// TestSubPageFormsAreByteIdentical (TC-HELP-05): `strk help <verb> [<sub>]`
// and every `--help` spelling of the same sub print one page, byte for byte,
// wherever the help token stands.
func TestSubPageFormsAreByteIdentical(t *testing.T) {
	t.Parallel()

	probe := fixtureVerb(t, "probe")
	page := cli.SubPageForTest(probe, &probe.Subs[0])
	if page != probePage {
		t.Fatalf("the probe page:\n%s\n--- want ---\n%s", page, probePage)
	}
	for _, args := range [][]string{
		{"help", "probe"},
		{"probe", "--help"},
		{"probe", "-h"},
		{"probe", "a", "-h"},
		{"probe", "a", "b", "-h"},
		{"probe", "a", "b", "--note", "n", "--help"},
	} {
		wantPage(t, page, args...)
	}

	duo := fixtureVerb(t, "duo")
	addPage := cli.SubPageForTest(duo, &duo.Subs[0])
	if !strings.HasPrefix(addPage, "strk duo add — add one thing\nwrites: yes (nothing real; a fixture)\n") {
		t.Fatalf("the duo add page opens %q", addPage)
	}
	for _, args := range [][]string{{"help", "duo", "add"}, {"duo", "add", "--help"}, {"duo", "add", "-h"}} {
		wantPage(t, addPage, args...)
	}
}

// TestAHelpTokenAmongSurplusPositionalsIsServed (owner ruling 14): a help
// token anywhere among the tokens past the positionals prints the page at
// exit 0; the same tokens without it keep the leftover refusal unchanged.
func TestAHelpTokenAmongSurplusPositionalsIsServed(t *testing.T) {
	t.Parallel()

	probe := fixtureVerb(t, "probe")
	page := cli.SubPageForTest(probe, &probe.Subs[0])
	for _, tc := range []struct {
		surplus []string
		first   string
	}{
		{[]string{"extra"}, "extra"},
		{[]string{"extra", "more"}, "extra"},
		{[]string{"--note", "n", "trailing"}, "trailing"},
	} {
		base := append([]string{"probe", "a", "b"}, tc.surplus...)
		wantPage(t, page, append(append([]string{}, base...), "-h")...)
		wantPage(t, page, append(append([]string{}, base...), "--help")...)
		if len(tc.surplus) > 1 {
			last := len(tc.surplus) - 1
			mid := append(append([]string{"probe", "a", "b"}, tc.surplus[:last]...), "-h", tc.surplus[last])
			wantPage(t, page, mid...)
		}

		code, out, errb := runCLI(t, base...)
		var doc errorDoc
		if err := json.Unmarshal([]byte(errb), &doc); err != nil {
			t.Fatalf("%v: stderr %q is not the JSON error object: %v", base, errb, err)
		}
		wantMsg := `probe: unexpected argument "` + tc.first + `"; usage: ` + probe.Subs[0].Usage
		if code != 2 || out != "" || doc.Error.Code != "usage" || doc.Error.Message != wantMsg ||
			doc.Error.Hint == nil || *doc.Error.Hint != "strk help probe" {
			t.Fatalf("%v: exit %d stdout %q stderr %q; want the leftover refusal %q", base, code, out, errb, wantMsg)
		}
	}

	// A help token after a `--` end-of-options marker is a literal
	// positional, not a served page: flag.FlagSet.Parse consumes the "--"
	// itself, and everything past it refuses like any other leftover token.
	ddArgs := []string{"probe", "a", "b", "--", "-h"}
	code, out, errb := runCLI(t, ddArgs...)
	var ddDoc errorDoc
	if err := json.Unmarshal([]byte(errb), &ddDoc); err != nil {
		t.Fatalf("%v: stderr %q is not the JSON error object: %v", ddArgs, errb, err)
	}
	wantDDMsg := `probe: unexpected argument "-h"; usage: ` + probe.Subs[0].Usage
	if code != 2 || out != "" || ddDoc.Error.Code != "usage" || ddDoc.Error.Message != wantDDMsg ||
		ddDoc.Error.Hint == nil || *ddDoc.Error.Hint != "strk help probe" {
		t.Fatalf("%v: exit %d stdout %q stderr %q; want the leftover refusal %q", ddArgs, code, out, errb, wantDDMsg)
	}
}

// TestSubverbIndex (TC-HELP-10): a two-level verb's index is served by
// `help <verb>`, `<verb> --help`, `<verb> -h` and `<verb> help` at exit 0,
// and printed by the same verb without a subverb, which refuses at exit 2.
func TestSubverbIndex(t *testing.T) {
	t.Parallel()

	index := cli.IndexForTest(fixtureVerb(t, "duo"))
	for _, args := range [][]string{{"help", "duo"}, {"duo", "--help"}, {"duo", "-h"}, {"duo", "help"}} {
		wantPage(t, index, args...)
	}
	for _, args := range [][]string{{"duo"}, {"duo", "--json"}} {
		if out := wantHintedUsage(t, "strk help duo", args...); out != index {
			t.Fatalf("%v printed %q; want the index", args, out)
		}
	}
	if !strings.Contains(index, rootRow("W", "duo add", "add one thing")) ||
		!strings.HasSuffix(index, "\nsee: strk help duo <sub>\n") {
		t.Fatalf("the index is not in the root row format: %q", index)
	}
}

// TestHelpRefusals: a help or version request that names nothing, or carries
// a token past a complete request, is a usage refusal that prints nothing to
// stdout and points at the page that names what exists.
func TestHelpRefusals(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		args []string
		hint string
	}{
		{[]string{"help", "nosuch"}, "strk help"},
		{[]string{"-h", "nosuch"}, "strk help"},
		{[]string{"help", "--json"}, "strk help"},
		{[]string{"help", "duo", "nope"}, "strk help duo"},
		{[]string{"help", "probe", "extra"}, "strk help"},
		{[]string{"help", "duo", "add", "extra"}, "strk help"},
		{[]string{"help", "refs", "extra"}, "strk help"},
		{[]string{"version", "extra"}, "strk help"},
		{[]string{"--version", "--bogus"}, "strk help"},
	} {
		if out := wantHintedUsage(t, tc.hint, tc.args...); out != "" {
			t.Errorf("%v: stdout %q; a refusal writes nothing there", tc.args, out)
		}
	}
}

// TestHelpRefsIsTheGlossary: `strk help refs` prints the glossary at exit 0.
func TestHelpRefsIsTheGlossary(t *testing.T) {
	t.Parallel()

	glossary := cli.GlossaryForTest()
	if !strings.HasPrefix(glossary, "strk help refs — ") {
		t.Fatalf("the glossary opens %q", glossary)
	}
	wantPage(t, glossary, "help", "refs")
}

// TestHelpIsDeterministic (TC-HELP-07): no help output depends on the
// terminal or the environment, and every page is plain LF text without
// ANSI sequences or trailing space. Not parallel: it sets the environment.
func TestHelpIsDeterministic(t *testing.T) {
	forms := [][]string{{"help"}, {"help", "probe"}, {"help", "duo"}, {"help", "duo", "add"}, {"help", "refs"}}
	before := make([]string, len(forms))
	for i, args := range forms {
		_, before[i], _ = runCLI(t, args...)
	}

	t.Setenv("TERM", "dumb")
	t.Setenv("COLUMNS", "40")
	t.Setenv("NO_COLOR", "1")
	t.Setenv("LC_ALL", "C")

	for i, args := range forms {
		_, out, _ := runCLI(t, args...)
		if out != before[i] {
			t.Errorf("%v: output changed with the environment", args)
		}
		if strings.ContainsAny(out, "\x1b\r\t") {
			t.Errorf("%v: output carries an escape, a carriage return or a tab", args)
		}
		if !strings.HasSuffix(out, "\n") || strings.HasSuffix(out, "\n\n") {
			t.Errorf("%v: output does not end in exactly one LF", args)
		}
		for line := range strings.SplitSeq(out, "\n") {
			if strings.HasSuffix(line, " ") {
				t.Errorf("%v: trailing space on %q", args, line)
			}
		}
	}
}

// TestVersion (TC-HELP-09): `--version` and `version` print `strk
// <version>`; with --json, the one document {"name","version"}. `-V` is not
// a version token.
func TestVersion(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{{"--version"}, {"version"}} {
		wantPage(t, "strk "+version.Current()+"\n", args...)
	}
	for _, args := range [][]string{{"version", "--json"}, {"--version", "--json"}} {
		code, out, errb := runCLI(t, args...)
		if code != 0 || errb != "" || strings.Count(out, "\n") != 1 {
			t.Fatalf("%v: exit %d stderr %q stdout %q; want one document at exit 0", args, code, errb, out)
		}
		var doc map[string]string
		if err := json.Unmarshal([]byte(out), &doc); err != nil {
			t.Fatalf("%v: %q is not a JSON object of strings: %v", args, out, err)
		}
		if len(doc) != 2 || doc["name"] != "strk" || doc["version"] != version.Current() {
			t.Fatalf("%v: document %v", args, doc)
		}
	}
	if out := wantHintedUsage(t, "strk help", "-V"); out != "" {
		t.Fatalf("-V printed %q; it is an unknown verb", out)
	}
}

// TestEveryDispatcherRefusalCarriesABoundedHint (TC-HELP-11): every
// dispatcher usage refusal carries the hint Edit 2 names for its site, the
// hint is within the bound, and it echoes no token the caller typed.
func TestEveryDispatcherRefusalCarriesABoundedHint(t *testing.T) {
	t.Parallel()

	flood := strings.Repeat("q", 200_000)
	for i, tc := range []struct {
		args []string
		hint string
	}{
		{nil, "strk help"},
		{[]string{"nosuchverb"}, "strk help"},
		{[]string{flood}, "strk help"},
		{[]string{"probe", "onlyone"}, "strk help probe"},
		{[]string{"probe", "a", "b", "extra"}, "strk help probe"},
		{[]string{"probe", "a", "b", "--note", "n", "trailing"}, "strk help probe"},
		{[]string{"probe", "--note", "x", "a"}, "strk help probe"},
		{[]string{"probe", "-" + flood}, "strk help probe"},
		{[]string{"probe", "a", "b", "--bogus"}, "strk help probe"},
		{[]string{"probe", "a", "b", "--", "sneaky"}, "strk help probe"},
		{[]string{"duo", "nope"}, "strk help duo"},
		{[]string{"duo", flood}, "strk help duo"},
		{[]string{"duo"}, "strk help duo"},
		{[]string{"duo", "list", "surplus"}, "strk help duo list"},
		{[]string{"duo", "list", flood}, "strk help duo list"},
		{[]string{"duo", "add"}, "strk help duo add"},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			if len(tc.hint) > hintBound || !hintShape.MatchString(tc.hint) {
				t.Fatalf("the expected hint %q itself breaks the bound", tc.hint)
			}
			wantHintedUsage(t, tc.hint, tc.args...)
		})
	}
}

// TestAnEmptyEpicSlugPointsAtTheGlossary: the strip's empty-slug refusal is a
// dispatcher usage refusal, and it points at the glossary that spells a
// slug. Its exit stays 1.
func TestAnEmptyEpicSlugPointsAtTheGlossary(t *testing.T) {
	t.Parallel()

	status, raw, doc := runHinted(t, "ep", "epic:")
	if status != 1 || doc.Error.Code != "usage" {
		t.Fatalf("exit %d, stderr %q; want 1 and code usage", status, raw)
	}
	if doc.Error.Hint == nil || *doc.Error.Hint != "strk help refs" {
		t.Fatalf("the empty-slug refusal does not point at the glossary: %q", raw)
	}
}

// TestRegistrationRefusesReservedNames: `help`, `version` and `refs` cannot
// be verbs and `help` and `version` cannot be subverbs, because the
// dispatcher answers them first; `refs` stays a lawful subverb name.
func TestRegistrationRefusesReservedNames(t *testing.T) {
	t.Parallel()

	run := func(_ *cli.Env, _ []string, _ *flag.FlagSet) error { return nil }
	// Every fixture carries complete help, so the name is the only reason
	// left to refuse it.
	duoSub := func(name string) cli.Sub {
		return cli.Sub{Name: name, Run: run, Help: fixtureHelp("strk duo " + name)}
	}
	for _, name := range []string{"help", "version", "refs"} {
		var r cli.Registry
		v := cli.Verb{Name: name, Subs: []cli.Sub{{Run: run, Help: fixtureHelp("strk " + name)}}}
		if err := r.Register(v); !errors.Is(err, cli.ErrRegistration) {
			t.Errorf("verb %q registered: %v", name, err)
		}
	}
	for _, name := range []string{"help", "version"} {
		var r cli.Registry
		err := r.Register(cli.Verb{Name: "duo", Subs: []cli.Sub{duoSub("add"), duoSub(name)}})
		if !errors.Is(err, cli.ErrRegistration) {
			t.Errorf("subverb %q registered: %v", name, err)
		}
	}
	var r cli.Registry
	if err := r.Register(cli.Verb{Name: "duo", Subs: []cli.Sub{duoSub("refs")}}); err != nil {
		t.Errorf("subverb refs refused: %v", err)
	}
}

// fixtureHelp is complete help for a fixture sub without positionals or
// flags of its own.
func fixtureHelp(cmd string) cli.Help {
	return cli.Help{
		Summary:  "a fixture",
		Group:    cli.GroupRead,
		Writes:   cli.WritesNo,
		Examples: []cli.Example{{Cmd: cmd}},
	}
}

// TestRegistrationRefusesMissingHelp: registration refuses a sub whose help
// page would be incomplete — no summary, one past the bound or on two lines,
// no group, no write marker, a positional without a gloss, no example or one
// that runs something else, a flag without a description — and accepts the
// complete fixture, a summary exactly at the bound included.
func TestRegistrationRefusesMissingHelp(t *testing.T) {
	t.Parallel()

	run := func(_ *cli.Env, _ []string, _ *flag.FlagSet) error { return nil }
	undescribed := func(fs *flag.FlagSet) { fs.String("note", "", "") }
	complete := func() cli.Sub {
		return cli.Sub{
			Arity: 1, Usage: "whole X [--note N] [--json]", Run: run,
			Flags: func(fs *flag.FlagSet) { fs.String("note", "", "a note") },
			Help: cli.Help{
				Summary:  "a complete fixture",
				Group:    cli.GroupRead,
				Writes:   cli.WritesNo,
				Args:     []cli.Arg{{Name: "X", Gloss: "the thing"}},
				Examples: []cli.Example{{Cmd: "strk whole x"}},
			},
		}
	}
	for _, summary := range []string{"a complete fixture", strings.Repeat("é", 54)} {
		s := complete()
		s.Help.Summary = summary
		var r cli.Registry
		if err := r.Register(cli.Verb{Name: "whole", Subs: []cli.Sub{s}}); err != nil {
			t.Fatalf("the complete fixture (summary %q) is refused: %v", summary, err)
		}
	}
	for _, tc := range []struct {
		name   string
		mutate func(s *cli.Sub)
	}{
		{"no summary", func(s *cli.Sub) { s.Help.Summary = "" }},
		{"a blank summary", func(s *cli.Sub) { s.Help.Summary = "   " }},
		{"a two-line summary", func(s *cli.Sub) { s.Help.Summary = "one\ntwo" }},
		{"a summary past the bound", func(s *cli.Sub) { s.Help.Summary = strings.Repeat("é", 55) }},
		{"no group", func(s *cli.Sub) { s.Help.Group = 0 }},
		{"no write marker", func(s *cli.Sub) { s.Help.Writes = 0 }},
		{"no positional gloss", func(s *cli.Sub) { s.Help.Args = nil }},
		{"an empty gloss", func(s *cli.Sub) { s.Help.Args = []cli.Arg{{Name: "X"}} }},
		{"no example", func(s *cli.Sub) { s.Help.Examples = nil }},
		{"an example of another verb", func(s *cli.Sub) { s.Help.Examples = []cli.Example{{Cmd: "strk wholesale x"}} }},
		{"a flag without a description", func(s *cli.Sub) { s.Flags = undescribed }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := complete()
			tc.mutate(&s)
			var r cli.Registry
			if err := r.Register(cli.Verb{Name: "whole", Subs: []cli.Sub{s}}); !errors.Is(err, cli.ErrRegistration) {
				t.Fatalf("registered: %v", err)
			}
		})
	}
}
