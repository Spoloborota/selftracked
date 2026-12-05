package cli

import (
	"flag"
	"strings"
	"time"
)

// The help surface (§6.1, amendment `help-is-a-page-and-a-refusal-points-at-it`):
// the root page, a sub's page, a two-level verb's subverb index and the
// argument glossary. Every renderer is a pure function of the registry that
// returns the whole page, so the forms that must print the same bytes print
// one string, and nothing here reads the terminal or the environment.

const (
	// nameColumn is the width the (verb, subverb) name is padded to on a
	// root-page or index row.
	nameColumn = 18
	// colGap is the space between a label column and its text.
	colGap = 2
	// blankSummary stands in for a summary a sub has not declared yet, so a
	// row never ends in trailing space.
	blankSummary = "-"
	// refsTopic is the one help topic that is not a verb: the glossary.
	refsTopic = "refs"
	// hintRoot and hintRefs are the two fixed hints the dispatcher gives.
	hintRoot = "strk help"
	hintRefs = hintRoot + " " + refsTopic
	// exitKey is the exit-code key every page ends with.
	exitKey = "exit: 0 ok · 1 refused · 2 usage or infrastructure\n"
)

// groupSections is the root page's section order and titles. A sub whose
// group is undeclared is listed last rather than dropped, so every
// registered sub appears exactly once whatever its declaration says.
var groupSections = []struct {
	group Group
	title string
}{
	{GroupSession, "SESSION — start here"},
	{GroupRead, "READ — nothing is written"},
	{GroupWrite, "WRITE — each records an event and refreshes the dump and STATE.md"},
	{GroupJournal, "JOURNAL — the invocation journal"},
	{GroupRepo, "REPOSITORY — the tracker itself"},
	{groupUnset, "UNGROUPED — no group declared"},
}

// readerLike names the subs that read like readers and are not, with the
// callout lines the root page prints for each one that is registered.
var readerLike = []struct {
	verb, sub string
	lines     string
}{
	{
		"criteria", "check",
		"  criteria check  runs each runnable criterion and RECORDS its evidence\n" +
			"                  (report-only, recording nothing, on a terminal epic)\n",
	},
	{"state", "", "  state           writes no tracker row but rewrites the tracked STATE.md\n"},
}

const rootHeader = `strk — the selftracked tracker: tasks, epics, stories and their evidence,
in one SQLite file with a git-tracked SQL dump.

usage: strk <verb> [subverb] [arguments] [flags]

Every verb accepts --json. "W" marks a sub that WRITES: a tracker row, or
a tracked file (.selftracked/dump.sql, STATE.md).
`

const rootFooter = `
The working contract is the agent contract the selftracked plugin carries
(/selftracked:selftracked loads it).

  strk help                 this page
  strk help <verb> [<sub>]  a sub's page, as strk <verb> [<sub>] --help
  strk help refs            the argument glossary: SLUG, SID, <ref> and the rest
  strk --version            the version, as strk version

` + exitKey

// rootPage renders the root page: every registered (verb, subverb) once,
// grouped in the fixed section order and, inside a section, by verb name and
// then the sub's declared position. Registration order is never read — the
// registry keeps none, and two catalogs assembled in different orders must
// print the same page.
func rootPage(r *Registry) string {
	var b strings.Builder
	b.WriteString(rootHeader)
	for _, sec := range groupSections {
		writeGroup(&b, r, sec.group, sec.title)
	}
	writeReaderLike(&b, r)
	b.WriteString(rootFooter)

	return b.String()
}

// sectionOf maps a declared group to the section that lists it; a value
// outside the enum is listed with the undeclared ones.
func sectionOf(g Group) Group {
	if g > GroupRepo {
		return groupUnset
	}

	return g
}

func writeGroup(b *strings.Builder, r *Registry, g Group, title string) {
	wrote := false
	for _, v := range r.Verbs() {
		for i := range v.Subs {
			s := &v.Subs[i]
			if sectionOf(s.Help.Group) != g {
				continue
			}
			if !wrote {
				b.WriteString("\n" + title + "\n")
				wrote = true
			}
			writeRow(b, v, s)
		}
	}
}

// writeRow is one root-page or index row: the write marker, the name and the
// summary.
func writeRow(b *strings.Builder, v *Verb, s *Sub) {
	marker := " "
	if s.Help.Writes == WritesYes {
		marker = "W"
	}
	b.WriteString("  " + marker + "   " + padRight(name(v, s), nameColumn) + summaryOf(s) + "\n")
}

func writeReaderLike(b *strings.Builder, r *Registry) {
	var lines strings.Builder
	for _, rl := range readerLike {
		if r.has(rl.verb, rl.sub) {
			lines.WriteString(rl.lines)
		}
	}
	if lines.Len() == 0 {
		return
	}
	b.WriteString("\nThese read like readers and are not, so each carries W above:\n")
	b.WriteString(lines.String())
}

// has reports whether the registry holds the (verb, subverb) pair.
func (r *Registry) has(verb, sub string) bool {
	v, ok := r.verbs[verb]
	if !ok {
		return false
	}

	return findSub(v, sub) != nil
}

// findSub returns the verb's sub of that name, or nil.
func findSub(v *Verb, sub string) *Sub {
	for i := range v.Subs {
		if v.Subs[i].Name == sub {
			return &v.Subs[i]
		}
	}

	return nil
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s + " "
	}

	return s + strings.Repeat(" ", width-len(s))
}

func summaryOf(s *Sub) string {
	if strings.TrimSpace(s.Help.Summary) == "" {
		return blankSummary
	}

	return s.Help.Summary
}

// subPage renders one sub's page in its fixed order: summary, write marker,
// signature, positionals, flags, notes, examples and the exit-code key.
func subPage(v *Verb, s *Sub) string {
	var b strings.Builder
	b.WriteString("strk " + name(v, s) + " — " + summaryOf(s) + "\n")
	b.WriteString(writesLine(&s.Help) + "\n")
	writeSynopses(&b, v, s)
	writeArgs(&b, s)
	writeFlags(&b, v, s)
	writeNotes(&b, &s.Help)
	writeExamples(&b, &s.Help)
	b.WriteString("\n" + exitKey + "see: " + hintRefs + "\n")

	return b.String()
}

func writesLine(h *Help) string {
	const undeclared = "writes: not declared"
	switch h.Writes {
	case WritesYes:
		if h.What != "" {
			return "writes: yes (" + h.What + ")"
		}

		return "writes: yes"
	case WritesNo:
		return "writes: no"
	case writesUnset:
		return undeclared
	}

	return undeclared
}

// writeSynopses prints the §6.2 signature, or one synopsis per keyword form
// when the sub declares them. No runtime wrapping: the text is printed as
// declared.
func writeSynopses(b *strings.Builder, v *Verb, s *Sub) {
	b.WriteString("\nusage:\n")
	synopses := s.Help.Synopses
	if len(synopses) == 0 {
		synopses = []string{s.Usage}
	}
	for _, line := range synopses {
		if strings.TrimSpace(line) == "" {
			line = name(v, s)
		}
		b.WriteString("  strk " + line + "\n")
	}
}

func writeArgs(b *strings.Builder, s *Sub) {
	b.WriteString("\narguments:\n")
	if len(s.Help.Args) == 0 {
		if s.Arity == 0 {
			b.WriteString("  (none)\n")
		} else {
			b.WriteString("  (not described)\n")
		}

		return
	}
	width := 0
	for _, a := range s.Help.Args {
		width = max(width, len(a.Name))
	}
	for _, a := range s.Help.Args {
		b.WriteString(labelled(a.Name, width, a.Gloss))
	}
}

// writeFlags walks the FlagSet the dispatcher parses with, so the page lists
// exactly the flags the sub declares, --json included, in the FlagSet's
// lexical order, each with its description printed verbatim.
func writeFlags(b *strings.Builder, v *Verb, s *Sub) {
	type flagRow struct{ label, text string }
	var rows []flagRow
	width := 0
	flagSet(v.Name, s.Name, s, new(bool)).VisitAll(func(f *flag.Flag) {
		label := "--" + f.Name
		if t := flagType(f); t != "" {
			label += " " + t
		}
		text := f.Usage
		if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "0" {
			text += " (default " + f.DefValue + ")"
		}
		rows = append(rows, flagRow{label: label, text: text})
		width = max(width, len(label))
	})
	b.WriteString("\nflags:\n")
	for _, row := range rows {
		b.WriteString(labelled(row.label, width, row.text))
	}
}

// flagType names a flag's value type from the value itself. It deliberately
// does not use flag.UnquoteUsage, which would take a backquoted word of the
// description as the type and strip the quotes from the printed text.
func flagType(f *flag.Flag) string {
	if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && bf.IsBoolFlag() {
		return ""
	}
	g, ok := f.Value.(flag.Getter)
	if !ok {
		return "value"
	}
	switch g.Get().(type) {
	case string:
		return "string"
	case int, int64:
		return "int"
	case uint, uint64:
		return "uint"
	case float64:
		return "float"
	case time.Duration:
		return "duration"
	default:
		return "value"
	}
}

// labelled is one two-column line: the label padded to width plus the gap,
// then the text, with no trailing space when the text is empty.
func labelled(label string, width int, text string) string {
	line := "  " + label + strings.Repeat(" ", width-len(label)+colGap) + text

	return strings.TrimRight(line, " ") + "\n"
}

func writeNotes(b *strings.Builder, h *Help) {
	if strings.TrimSpace(h.Notes) == "" {
		return
	}
	b.WriteString("\n" + strings.TrimRight(h.Notes, "\n") + "\n")
}

func writeExamples(b *strings.Builder, h *Help) {
	if len(h.Examples) == 0 {
		return
	}
	b.WriteString("\nexamples:\n")
	for _, ex := range h.Examples {
		b.WriteString("  $ " + ex.Cmd + "\n")
		if ex.Out != "" {
			b.WriteString("    → " + ex.Out + "\n")
		}
	}
}

// subIndex renders a two-level verb's subverb index: its rows in the root
// page's format, then where each sub's page is.
func subIndex(v *Verb) string {
	var b strings.Builder
	b.WriteString("strk " + v.Name + " — subverbs:\n\n")
	for i := range v.Subs {
		writeRow(&b, v, &v.Subs[i])
	}
	b.WriteString("\nsee: " + hintRoot + " " + v.Name + " <sub>\n")

	return b.String()
}

// glossary is `strk help refs`: every placeholder the registered signatures
// use, defined once. A placeholder with more than one meaning names each
// meaning with the verb that gives it.
const glossary = `strk help refs — the argument shapes every signature uses

REFERENCES
<ref>                a reference to one tracked thing:
                       14 or #14            a task
                       epic:my-slug         an epic
                       epic:my-slug/S3      a story
                     Reference doors (show, edit, log, link, unlink) do not
                     accept a bare slug: write epic:my-slug.
<id>                 a task id: 14 or #14.
<id|epic:SLUG|epic:SLUG/SID>
                     a task id, an epic written epic:SLUG, or a story
                     written epic:SLUG/SID.
SLUG                 an epic slug, lowercase kebab-case: plugin-distribution.
                     Every SLUG door, positional or --epic, also accepts the
                     epic:SLUG spelling and strips the prefix once. The bare
                     token "epic:" is refused.
SID                  a story id inside its epic: S1, S2, ... Story verbs take
                     the pair "SLUG SID", or the story as one token
                     epic:SLUG/SID in its place.
SID|V-N              worklog add --story: a story id, or a V-row id V-1, V-2,
                     ... on a CLOSED epic.
SEQ                  a criterion's sequence number inside its epic: 1, 2, 3.

VALUES
<STATUS>, S          a task status (set-status, list --status); the agent
                     contract holds the vocabulary and the legal transitions.
OPEN|IN-REVIEW|NEEDS-TRIAGE
                     the statuses create accepts; bare create lands
                     NEEDS-TRIAGE.
ST                   worklog add --state: the episode state.
<depends|relates|supersedes>, <type>
                     a relation type between two tasks.
CLASS[@SCOPE]        a path-dictionary class, optionally scoped:
                       research            the class
                       research@cli        the class in one scope
ROOT, NEWROOT        a repository-relative directory: a class's root, and
                     the root paths move gives it.
<class[@scope]:relpath>, <artifact-ref>, CLASS[@SCOPE]:RELPATH
                     an artifact reference: a class, an optional scope, then
                     a path relative to that class's root, as in
                     research:2026-09-03-help-surface.md. "strk paths ls"
                     prints the roots; an absolute path is never one.
<production_globs|...|tracker_branch>
                     the key config set writes, one of: production_globs,
                     idle_days, prime_cap, adopt.binary_channel,
                     adopt.gitignore, adopt.instruction_host,
                     adopt.sql_denial, adopt.session_delivery,
                     adopt.hooks_mode, tracker_branch.
VALUE                the value config set stores under that key.

FLAG VALUES
TEXT                 free text. A flag that is given must carry text: an
                     empty value counts as absent, and a value of nothing
                     but spaces or invisible runes is refused.
T                    text: the title (create, edit, story add), or the
                     criterion (criteria add, criteria edit).
G                    in epic create and edit: the epic's goal; in story
                     done: the gate that went green.
N                    a note (create, set-status, edit, paths set); a count
                     (log --limit, telemetry tail --limit); a row seq
                     (worklog add --corrects).
R                    in link: the link role, a closed vocabulary; in story
                     done: the review reference.
E                    criteria met: the evidence that the criterion is met.
D                    edit --dod: a story's definition of done, a command or
                     an invariant.
F                    import --file: the corpus file.
md-table|json        import --format: the corpus format, inferred from the
                     file when absent.
V                    telemetry tail --verb: a verb name.
RANGE                a git commit range, a1b2c3d..e4f5a6b, one commit, or
                     legacy: <why>. story done and criteria met check its
                     shape only; strk verify checks that every commit a
                     worklog row names is reachable in this repository.
REF                  in stale --since: a git revision to diff against; in
                     telemetry tail --since: an RFC3339 timestamp or a
                     YYYY-MM-DD date.
--why TEXT           why this transition happens; required where it appears.
--note N             a durable annotation stored on the row itself. The two
                     are never interchangeable: --why explains an event,
                     --note is a field.

Every verb also accepts --json: on success, exactly one JSON document on
stdout. On any refusal, {"error":{"code","message","hint"}} on stderr, with
or without --json; "hint", when present, is the command to run next.
`
