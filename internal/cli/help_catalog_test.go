package cli_test

import (
	"bytes"
	"flag"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/scaffold"
	"github.com/Spoloborota/selftracked/internal/verb"
	"github.com/Spoloborota/selftracked/internal/verify"
)

// The help surface held against the shipped catalog (§6.1, the help
// surface): what the fixture tests prove of the renderer, these prove of the
// text every real sub declares.

// catalogVerbs is the catalog cmd/strk installs, in the order main appends
// it. The testscript entry registers the same list.
func catalogVerbs() []cli.Verb {
	rest := verb.Verbs()
	base := make([]cli.Verb, 0, 4+len(rest))
	base = append(base, dump.Verb(), load.Verb(verb.ConvertSkipMarker), verify.Verb(), scaffold.Verb())

	return append(base, rest...)
}

// catalogRegistry registers the shipped catalog; a sub the registry refuses
// fails the test that asked for it.
func catalogRegistry(t *testing.T) *cli.Registry {
	t.Helper()
	r := &cli.Registry{}
	for _, v := range catalogVerbs() {
		if err := r.Register(v); err != nil {
			t.Fatalf("the shipped catalog does not register: %v", err)
		}
	}

	return r
}

func subLabel(v *cli.Verb, s *cli.Sub) string {
	if s.Name == "" {
		return v.Name
	}

	return v.Name + " " + s.Name
}

// catalogRow spells one root-page row independently of the renderer: the
// write marker iff the sub declares WritesYes, the name padded to 18 columns
// (or followed by one space when it fills them), then the declared summary.
func catalogRow(s *cli.Sub, label string) string {
	const nameColumn = 18
	marker := " "
	if s.Help.Writes == cli.WritesYes {
		marker = "W"
	}
	column := fmt.Sprintf("%-*s", nameColumn, label)
	if len(label) >= nameColumn {
		column = label + " "
	}

	return "\n  " + marker + "   " + column + s.Help.Summary + "\n"
}

// rowLine matches the start of any root-page row, marked or not.
var rowLine = regexp.MustCompile(`(?m)^  [W ]   \S`)

// TestCatalogRootPageListsEverySubOnce (TC-HELP-02, 04, 12): every registered
// (verb, subverb) has exactly one row carrying its own marker and summary,
// and the page has no row that is not one of them.
func TestCatalogRootPageListsEverySubOnce(t *testing.T) {
	t.Parallel()

	r := catalogRegistry(t)
	root := cli.RootPageForTest(r)
	total := 0
	for _, v := range r.Verbs() {
		for i := range v.Subs {
			s := &v.Subs[i]
			total++
			if n := strings.Count(root, catalogRow(s, subLabel(v, s))); n != 1 {
				t.Errorf("%s: its row appears %d times on the root page; want once", subLabel(v, s), n)
			}
		}
	}
	if n := len(rowLine.FindAllStringIndex(root, -1)); n != total {
		t.Errorf("the root page has %d rows for %d registered subs", n, total)
	}
	if strings.Contains(root, "UNGROUPED") {
		t.Errorf("a shipped sub is listed with no group declared")
	}
}

// TestCatalogReaderLikeCallout (TC-HELP-03): the root page names exactly the
// two subs that read like readers and are not — criteria check and state —
// and both carry the write marker.
func TestCatalogReaderLikeCallout(t *testing.T) {
	t.Parallel()

	r := catalogRegistry(t)
	root := cli.RootPageForTest(r)
	const head = "\nThese read like readers and are not, so each carries W above:\n"
	_, callout, found := strings.Cut(root, head)
	if !found {
		t.Fatalf("the root page has no reader-like callout:\n%s", root)
	}
	if end := strings.Index(callout, "\n\n"); end >= 0 {
		callout = callout[:end+1]
	}
	if n := len(regexp.MustCompile(`(?m)^  \S`).FindAllStringIndex(callout, -1)); n != 2 {
		t.Errorf("the callout names %d subs; want 2:\n%s", n, callout)
	}
	for _, want := range []struct{ verb, sub, line string }{
		{"criteria", "check", "  criteria check "},
		{"state", "", "  state "},
	} {
		if !strings.Contains("\n"+callout, "\n"+want.line) {
			t.Errorf("the callout does not name %q:\n%s", strings.TrimSpace(want.line), callout)
		}
		s := catalogSub(t, r, want.verb, want.sub)
		if s.Help.Writes != cli.WritesYes {
			t.Errorf("%q is in the callout but does not declare WritesYes", strings.TrimSpace(want.line))
		}
	}
}

// catalogSub returns one registered sub of the catalog.
func catalogSub(t *testing.T, r *cli.Registry, verbName, subName string) *cli.Sub {
	t.Helper()
	for _, v := range r.Verbs() {
		if v.Name != verbName {
			continue
		}
		for i := range v.Subs {
			if v.Subs[i].Name == subName {
				return &v.Subs[i]
			}
		}
	}
	t.Fatalf("%s %s is not registered", verbName, subName)

	return nil
}

// TestCatalogUsageLinesCarryTheirOptionalFlags pins four §6.2 signatures on
// the usage line each sub declares: the story a task belongs to on `create`
// and `edit`, the link note on `link`, and the cited range on `criteria met`.
// Each token is asserted on the declared line itself: it is the line a usage
// refusal quotes, and the sub's page prints it unless synopses replace it.
func TestCatalogUsageLinesCarryTheirOptionalFlags(t *testing.T) {
	t.Parallel()

	r := catalogRegistry(t)
	for _, tc := range []struct{ verb, sub, token string }{
		{"create", "", "[--story SID]"},
		{"edit", "", "[--story SID]"},
		{"link", "", "[--note N]"},
		{"criteria", "met", "[--commits RANGE]"},
	} {
		if s := catalogSub(t, r, tc.verb, tc.sub); !strings.Contains(s.Usage, tc.token) {
			t.Errorf("%s: the usage line %q does not carry %s",
				strings.TrimSpace(tc.verb+" "+tc.sub), s.Usage, tc.token)
		}
	}
}

// TestCatalogPagesListEveryFlag (TC-HELP-06): every flag the dispatcher parses
// a sub with, --json included, is on that sub's page with its description.
func TestCatalogPagesListEveryFlag(t *testing.T) {
	t.Parallel()

	r := catalogRegistry(t)
	for _, v := range r.Verbs() {
		for i := range v.Subs {
			s := &v.Subs[i]
			lines := strings.Split(cli.SubPageForTest(v, s), "\n")
			cli.FlagSetForTest(v, s, new(bool)).VisitAll(func(f *flag.Flag) {
				for _, line := range lines {
					if strings.HasPrefix(line, "  --"+f.Name+" ") && strings.Contains(line, f.Usage) {
						return
					}
				}
				t.Errorf("%s: the page does not list --%s with %q", subLabel(v, s), f.Name, f.Usage)
			})
		}
	}
}

// The placeholder tokenizer (owner ruling 6 of the implementation plan): a
// signature's placeholders are its <…> spans and its UPPERCASE words.
//
//  1. A parenthesized aside, `(default NEEDS-TRIAGE)`, is prose: dropped.
//  2. Every <…> span is one placeholder, alternatives and all.
//  3. The rest splits on spaces; a word loses a bracket pair wrapping it
//     whole, then any bracket left unbalanced at either end, so
//     `CLASS[@SCOPE]` stays one word and `N]` becomes `N`.
//  4. A word starting with '-' is a flag, not a placeholder.
//  5. A word with an uppercase letter and no lowercase one is a placeholder,
//     `SID|V-N` included; a mixed word holding '|' is split there and each
//     part judged alone, so `SLUG|--detach` yields `SLUG`.
var (
	angleSpan = regexp.MustCompile(`<[^<>]*>`)
	asideSpan = regexp.MustCompile(`\([^()]*\)`)
)

func signaturePlaceholders(sig string) []string {
	sig = asideSpan.ReplaceAllString(sig, " ")
	tokens := angleSpan.FindAllString(sig, -1)
	for word := range strings.FieldsSeq(angleSpan.ReplaceAllString(sig, " ")) {
		word = trimBrackets(word)
		switch {
		case word == "" || strings.HasPrefix(word, "-"):
		case upperToken(word):
			tokens = append(tokens, word)
		case strings.Contains(word, "|"):
			for part := range strings.SplitSeq(word, "|") {
				if !strings.HasPrefix(part, "-") && upperToken(part) {
					tokens = append(tokens, part)
				}
			}
		}
	}

	return tokens
}

func trimBrackets(word string) string {
	for {
		before := word
		if strings.HasPrefix(word, "[") && strings.HasSuffix(word, "]") {
			word = word[1 : len(word)-1]
		}
		if strings.HasPrefix(word, "[") && strings.Count(word, "[") > strings.Count(word, "]") {
			word = word[1:]
		}
		if strings.HasSuffix(word, "]") && strings.Count(word, "]") > strings.Count(word, "[") {
			word = word[:len(word)-1]
		}
		if word == before {
			return word
		}
	}
}

func upperToken(word string) bool {
	return strings.ToLower(word) != word && strings.ToUpper(word) == word
}

// glossaryTerms reads the glossary's defined terms: the head of every line
// that starts in column one, up to the gap before its definition, split on
// ", " where one definition covers several spellings.
func glossaryTerms(glossary string) map[string]bool {
	terms := map[string]bool{}
	for line := range strings.SplitSeq(glossary, "\n") {
		if line == "" || line[0] == ' ' {
			continue
		}
		head, _, _ := strings.Cut(line, "  ")
		for term := range strings.SplitSeq(head, ", ") {
			terms[strings.TrimSpace(term)] = true
		}
	}

	return terms
}

// definesPlaceholder: the token is a term, or a <a|b|…|z> list the glossary
// abbreviates as <a|...|z> and whose every alternative it spells out.
func definesPlaceholder(glossary string, terms map[string]bool, tok string) bool {
	if terms[tok] {
		return true
	}
	if !strings.HasPrefix(tok, "<") || !strings.Contains(tok, "|") {
		return false
	}
	alts := strings.Split(strings.Trim(tok, "<>"), "|")
	if !terms["<"+alts[0]+"|...|"+alts[len(alts)-1]+">"] {
		return false
	}
	for _, alt := range alts {
		if !strings.Contains(glossary, alt) {
			return false
		}
	}

	return true
}

// TestPlaceholderTokenizer pins the tokenizer on the signature shapes the
// catalog uses, so the glossary test cannot pass by extracting nothing.
func TestPlaceholderTokenizer(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		sig  string
		want []string
	}{
		{
			"create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE (default NEEDS-TRIAGE)]" +
				" [--note N] [--epic SLUG] [--label] [--json]",
			[]string{"T", "OPEN|IN-REVIEW|NEEDS-TRIAGE", "N", "SLUG"},
		},
		{"paths set CLASS[@SCOPE] ROOT [--ephemeral] [--note N] [--json]", []string{"CLASS[@SCOPE]", "ROOT", "N"}},
		{"edit <ref> [--title T] [--epic SLUG|--detach] [--json]", []string{"<ref>", "T", "SLUG"}},
		{
			"link <id|epic:SLUG> <class[@scope]:relpath> --role R | " +
				"link archive|unarchive <artifact-ref> [--force] [--json]",
			[]string{"<id|epic:SLUG>", "<class[@scope]:relpath>", "<artifact-ref>", "R"},
		},
		{"worklog add SLUG --story SID|V-N --state ST [--corrects N]", []string{"SLUG", "SID|V-N", "ST", "N"}},
	} {
		if got := signaturePlaceholders(tc.sig); !slices.Equal(got, tc.want) {
			t.Errorf("%q: placeholders %q; want %q", tc.sig, got, tc.want)
		}
	}
}

// TestCatalogGlossaryDefinesEveryPlaceholder (TC-HELP-08): `strk help refs`
// defines every placeholder any registered signature or synopsis uses.
func TestCatalogGlossaryDefinesEveryPlaceholder(t *testing.T) {
	t.Parallel()

	glossary := cli.GlossaryForTest()
	terms := glossaryTerms(glossary)
	seen := 0
	for _, v := range catalogRegistry(t).Verbs() {
		for i := range v.Subs {
			s := &v.Subs[i]
			for _, sig := range append([]string{s.Usage}, s.Help.Synopses...) {
				for _, tok := range signaturePlaceholders(sig) {
					seen++
					if !definesPlaceholder(glossary, terms, tok) {
						t.Errorf("%s: placeholder %q in %q has no glossary entry", subLabel(v, s), tok, sig)
					}
				}
			}
		}
	}
	if seen == 0 {
		t.Fatal("no placeholder was extracted from the catalog")
	}
}

// TestEveryGlossaryEntryNamesAPlaceholderInUse (companion to TC-HELP-08): the
// reverse direction — every term the glossary defines is used by at least
// one registered signature's Usage string, so a stale entry naming nothing
// does not go unnoticed.
func TestEveryGlossaryEntryNamesAPlaceholderInUse(t *testing.T) {
	t.Parallel()

	terms := glossaryDefinitionTerms(cli.GlossaryForTest())
	if len(terms) == 0 {
		t.Fatal("no definition was read from the glossary")
	}
	seenTokens := map[string]bool{}
	var sigs strings.Builder
	for _, v := range catalogRegistry(t).Verbs() {
		for i := range v.Subs {
			s := &v.Subs[i]
			for _, sig := range append([]string{s.Usage}, s.Help.Synopses...) {
				sigs.WriteString(sig)
				sigs.WriteByte('\n')
				for _, tok := range signaturePlaceholders(sig) {
					seenTokens[tok] = true
				}
			}
		}
	}
	for term := range terms {
		if !termIsUsed(term, seenTokens) && !wordIsUsed(term, sigs.String()) {
			t.Errorf("glossary term %q names no placeholder in any registered signature", term)
		}
	}
}

// defColumn is the column at which every glossary definition starts.
const defColumn = 21

// glossaryDefinitionTerms reads only the glossary's definition heads: a
// column-one line whose definition starts at defColumn after a gap, or a
// head alone on its line whose definition starts at defColumn on the next.
// The title, the section headers and the closing prose are neither.
func glossaryDefinitionTerms(glossary string) map[string]bool {
	lines := strings.Split(glossary, "\n")
	terms := map[string]bool{}
	for i, line := range lines {
		if line == "" || line[0] == ' ' {
			continue
		}
		var head string
		switch {
		case len(line) > defColumn && line[defColumn-2:defColumn] == "  " && line[defColumn] != ' ':
			head = strings.TrimSpace(line[:defColumn])
		case i+1 < len(lines) && startsAtDefColumn(lines[i+1]):
			head = line
		default:
			continue
		}
		for term := range strings.SplitSeq(head, ", ") {
			terms[term] = true
		}
	}

	return terms
}

// startsAtDefColumn reports whether line is a definition's continuation:
// blank up to defColumn, text at it.
func startsAtDefColumn(line string) bool {
	return len(line) > defColumn && strings.TrimLeft(line[:defColumn], " ") == "" && line[defColumn] != ' '
}

// termIsUsed normalizes a glossary term to its own placeholder token(s) —
// the tokenizer applied to the term itself, which drops a leading flag word
// such as "--why" from "--why TEXT" — and asks whether some registered
// Usage produced that token, or an alternation abbreviation matched by the
// same first/last rule definesPlaceholder applies in the forward direction.
func termIsUsed(term string, seenTokens map[string]bool) bool {
	for _, tok := range signaturePlaceholders(term) {
		if seenTokens[tok] || abbrevSeenFor(tok, seenTokens) {
			return true
		}
	}

	return false
}

// wordIsUsed is the fallback for a term the tokenizer reads no placeholder
// from, such as the lowercase alternation md-table|json: that term must be a
// whole word of some signature, a bracket pair aside. A term the tokenizer
// does read is judged by termIsUsed alone, so a one-letter term is never
// found as a letter inside an unrelated word.
func wordIsUsed(term, sigs string) bool {
	if len(signaturePlaceholders(term)) > 0 {
		return false
	}
	for word := range strings.FieldsSeq(sigs) {
		if trimBrackets(word) == term {
			return true
		}
	}

	return false
}

// abbrevSeenFor holds when tok is the glossary's own <a|...|z> abbreviation
// and some seen signature token is a fully spelled alternation sharing the
// same first and last alternative.
func abbrevSeenFor(tok string, seenTokens map[string]bool) bool {
	if !strings.HasPrefix(tok, "<") || !strings.Contains(tok, "|...|") {
		return false
	}
	alts := strings.Split(strings.Trim(tok, "<>"), "|")
	first, last := alts[0], alts[len(alts)-1]
	for seen := range seenTokens {
		if strings.HasPrefix(seen, "<"+first+"|") && strings.HasSuffix(seen, "|"+last+">") {
			return true
		}
	}

	return false
}

// shellWords splits an example command the way sh splits a simple command
// of plain words, single quotes and double quotes.
func shellWords(t *testing.T, cmd string) []string {
	t.Helper()
	var words []string
	var word strings.Builder
	inWord := false
	var quote rune
	for _, c := range cmd {
		switch {
		case quote != 0 && c == quote:
			quote = 0
		case quote != 0:
			word.WriteRune(c)
		case c == '\'' || c == '"':
			quote, inWord = c, true
		case c == ' ':
			if inWord {
				words = append(words, word.String())
				word.Reset()
				inWord = false
			}
		default:
			word.WriteRune(c)
			inWord = true
		}
	}
	if quote != 0 {
		t.Fatalf("example %q has an unterminated quote", cmd)
	}
	if inWord {
		words = append(words, word.String())
	}

	return words
}

// TestCatalogExamplesParse: every example resolves to its own sub and passes
// the dispatcher's whole parse — the subverb, the arity count, the leading-
// dash rule, the flag parse, leftover tokens and the epic strip — at exit 0.
// Each body is replaced by one that prints the sub's name, so nothing runs.
// Not parallel: the registry's flag variables are shared by its runs.
func TestCatalogExamplesParse(t *testing.T) {
	type example struct{ label, cmd string }
	var examples []example
	r := &cli.Registry{}
	for _, v := range catalogVerbs() {
		v.Subs = slices.Clone(v.Subs)
		for i := range v.Subs {
			s := &v.Subs[i]
			label := subLabel(&v, s)
			s.Run = func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				_, err := fmt.Fprintln(e.Stdout, label)
				return err
			}
			for _, ex := range s.Help.Examples {
				examples = append(examples, example{label: label, cmd: ex.Cmd})
			}
		}
		if err := r.Register(v); err != nil {
			t.Fatalf("the shipped catalog does not register: %v", err)
		}
	}
	for _, ex := range examples {
		words := shellWords(t, ex.cmd)
		if len(words) < 2 || words[0] != "strk" {
			t.Errorf("%s: example %q does not invoke strk", ex.label, ex.cmd)
			continue
		}
		var out, errb bytes.Buffer
		code := cli.Run(r, &cli.Env{Stdout: &out, Stderr: &errb}, words[1:])
		if code != 0 || out.String() != ex.label+"\n" || errb.Len() != 0 {
			t.Errorf("%s: example %q does not parse: exit %d, stdout %q, stderr %q",
				ex.label, ex.cmd, code, out.String(), errb.String())
		}
	}
}

// helpArgs and flagArgs spell the two page forms compared below: `strk help
// <verb> [<sub>]` and `strk <verb> [<sub>] --help`, sub left empty for a
// one-level verb or a two-level verb's own index.
func helpArgs(verb, sub string) []string {
	if sub == "" {
		return []string{"help", verb}
	}

	return []string{"help", verb, sub}
}

func flagArgs(verb, sub string) []string {
	if sub == "" {
		return []string{verb, "--help"}
	}

	return []string{verb, sub, "--help"}
}

// runAgainst runs one dispatch against r and returns stdout, exit code and
// stderr — help forms never reach a sub's Run, so the real catalog's verbs
// run safely here.
func runAgainst(r *cli.Registry, args []string) (string, int, string) {
	var out, errb bytes.Buffer
	code := cli.Run(r, &cli.Env{Stdout: &out, Stderr: &errb}, args)

	return out.String(), code, errb.String()
}

// assertPageFormsMatch requires both invocations to exit 0 with nothing on
// stderr and the same stdout bytes.
func assertPageFormsMatch(t *testing.T, r *cli.Registry, viaHelp, viaFlag []string) {
	t.Helper()
	out1, code1, err1 := runAgainst(r, viaHelp)
	out2, code2, err2 := runAgainst(r, viaFlag)
	if code1 != 0 || code2 != 0 || err1 != "" || err2 != "" {
		t.Fatalf("%v vs %v: exit %d/%d stderr %q/%q; want 0/0 and nothing",
			viaHelp, viaFlag, code1, code2, err1, err2)
	}
	if out1 != out2 {
		t.Errorf("%v and %v print different pages", viaHelp, viaFlag)
	}
}

// TestEveryCatalogPageFormIsByteIdentical: for every registered (verb, sub)
// of the real catalog, `strk help <verb> [<sub>]` and `strk <verb> [<sub>]
// --help` print byte-identical pages at exit 0; for every two-level verb,
// its index is checked the same way with sub left empty.
func TestEveryCatalogPageFormIsByteIdentical(t *testing.T) {
	t.Parallel()

	r := catalogRegistry(t)
	for _, v := range r.Verbs() {
		twoLevel := v.Subs[0].Name != ""
		for i := range v.Subs {
			assertPageFormsMatch(t, r, helpArgs(v.Name, v.Subs[i].Name), flagArgs(v.Name, v.Subs[i].Name))
		}
		if twoLevel {
			assertPageFormsMatch(t, r, helpArgs(v.Name, ""), flagArgs(v.Name, ""))
		}
	}
}
