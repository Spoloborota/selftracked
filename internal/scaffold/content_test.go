package scaffold

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// absPathToken matches a token that begins an absolute path, at a position
// where it is a path rather than punctuation. Four shapes are absolute:
//
//   - `/` followed by a letter — a POSIX absolute path;
//   - `~` followed by a letter or a slash — `~/x` and the tilde-username
//     form `~name/x`, both of which the shell expands to an absolute path;
//   - a drive letter, a colon and a separator followed by a letter
//     (`C:\Users\…`, `C:/Users/…`) — a Windows absolute path, which this
//     project's Windows CI job would run against;
//   - two backslashes followed by a letter (`\\server\share`) — a UNC path.
//
// The preceding character decides whether the token is a path at all:
// start of line, whitespace, a quote, a backtick, a bracket, or one of the
// separators that glue a path to what names it (`=`, `:`, `|`, `,`, `;`) —
// `PATH=/x`, `see:/x`, a `|/x|` table cell. `>` is deliberately NOT in that
// class: `2>/dev/null` in a quoted hook command is a shell redirection to a
// device, not a machine-identifying path.
//
// What must keep passing: a URL (`https://x` — the slash after the colon is
// followed by another slash, and the scheme is more than one letter, so
// neither the POSIX nor the Windows shape fires), and a repo-relative path
// such as `./bin/strk`, `.selftracked/dump.sql` or `docs/research/`
// (the character before the slash is a letter or a dot).
var absPathToken = regexp.MustCompile(`(?m)(^|[\s"'` + "`" + `(\[<=:|,;])` +
	`(/[A-Za-z]|~[A-Za-z/]|[A-Za-z]:[\\/][A-Za-z]|\\\\[A-Za-z])`)

// TestGeneratedDocsCarryNoAbsolutePaths enforces section 14's rule —
// "selftracked's own verbs never write hostnames, usernames, or absolute
// paths" — over the text init writes. `init` is a verb and these files are
// what it writes, so the rule reaches them.
//
// Scope, stated rather than implied by a file extension — section 14's rule
// is not scoped by one. Checked: every generated `.md` document (STATE.md,
// since the narrowed init writes no other; the contract and the skills ship
// in the plugin and are not init's writes — TestShippedPluginTextsCarryNoAbsolutePaths
// reads those). Excluded, each for a reason:
//
//   - `.selftracked/hooks/pre-commit` and `post-commit` — a generated shell
//     hook may legitimately carry an interpreter path;
//   - `.selftracked/.gitignore` — its lines are ignore patterns, and a
//     leading slash there means "the instance directory", not "filesystem
//     root";
//   - `.selftracked/dump.sql`, `dump.hash`, `db.sqlite` — derived database
//     surfaces, not authored text: what they may contain is governed by the
//     verbs that write the rows, not by a template review.
func TestGeneratedDocsCarryNoAbsolutePaths(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if filepath.Ext(p) != ".md" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for line := range strings.SplitSeq(string(b), "\n") {
			if absPathToken.MatchString(line) {
				t.Errorf("%s carries what reads as an absolute path, which no generated document may: %q", rel, line)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// slashCommand matches a harness slash command such as
// `/selftracked:init-tracker` — a plugin-qualified skill name, not a
// filesystem path — at the positions absPathToken would read it as one.
var slashCommand = regexp.MustCompile("(^|[\\s`])/[a-z][a-z0-9-]*:[a-z][a-z0-9-]*")

// TestShippedPluginTextsCarryNoAbsolutePaths is TC-SCAF-29 over the texts
// the plugin ships: the agent contract states the one fallback invocation
// as a shape, never as a literal path, so no line of it may carry what
// absPathToken reads as an absolute machine path. The working-loop skill,
// the rule text the session hook prints and the layout stage's class texts
// are read with the same pattern. A slash command is removed from a line
// before the match: it begins with a slash and names no path.
//
// The adoption skill is not read: its binary stage names a default install
// destination under the home directory and probes PATH for the usual ones
// by design, which is the stage's subject rather than a leak.
func TestShippedPluginTextsCarryNoAbsolutePaths(t *testing.T) {
	t.Parallel()
	texts := []string{
		pluginContract, pluginSkill, pluginRule,
		pluginLayout + "/README-research.md", pluginLayout + "/README-decisions.md",
		pluginLayout + "/README-reports.md", pluginLayout + "/README-runs.md",
		pluginLayout + "/README-work.md", pluginLayout + "/_template.md",
	}
	for _, rel := range texts {
		for line := range strings.SplitSeq(pluginText(t, rel), "\n") {
			if absPathToken.MatchString(slashCommand.ReplaceAllString(line, "${1}")) {
				t.Errorf("the plugin's %s carries what reads as an absolute path, which no shipped text may: %q",
					rel, line)
			}
		}
	}
}

// TestGeneratedContentAssertions gives each review-class inventory row a
// concrete check: the required text is present in the generated file. The
// golden test pins the exact bytes; this test says WHY those bytes matter,
// row by row, so a paraphrase that still byte-matches an updated golden
// cannot silently drop a mandated sentence.
func TestGeneratedContentAssertions(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	// Whitespace-normalise so a match survives line-wrapping in the text.
	norm := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	read := func(rel string) string { return norm(pluginText(t, rel)) }
	// The texts under review ship in the plugin now (amendment
	// `the-tracker-arrives-as-a-plugin`): the agent contract and the
	// working-loop skill, the adoption skill (whose stage 6 carries the
	// AGENTS.md text), the rule text the session hook prints, the settings
	// fragment the settings stage merges, and the class READMEs the layout
	// stage offers. The row labels keep the documents' historical names.
	prompt := read(pluginContract)
	agents := read(pluginAdoptionSkill)
	work := read(pluginLayout + "/README-work.md")
	skill := read(pluginSkill)
	rule := read(pluginRule)
	settings := read(pluginSettings)

	cases := []struct {
		inv, doc, want string
		text           string
	}{
		{"INV-409", "PROMPT.md", "the §11.2 rule pointer", "State changes only through verbs"},
		{"INV-409", "PROMPT.md", "the verb catalog", "`set-status`"},
		{"INV-410", "PROMPT.md", "the scope disclaimer", "authoring guidance in this reference, not gated conventions"},
		{"INV-411", "PROMPT.md", "durable-doc rule 1", "Prose never duplicates DB-enumerable state"},
		{"INV-412", "PROMPT.md", "durable-doc rule 2 anchor", "as of dump <sha12>"},
		{"INV-412", "PROMPT.md", "rule 2 commit-first ordering", "commit first, anchor after"},
		{"INV-412", "PROMPT.md", "rule 2 sidecar caveat", "is NOT a shortcut for this digest"},
		{"INV-412", "PROMPT.md", "rule 2 epoch-not-arithmetic honesty note", "pins the *epoch*, not the arithmetic"},
		{"INV-412", "PROMPT.md", "rule 2 unverifiable-forever rationale", "unverifiable forever"},
		{"INV-413", "PROMPT.md", "durable-doc rule 3", "come from the system clock"},
		{"INV-405", "PROMPT.md", "the CHANGELOG convention", "Keep a Changelog"},
		{"INV-407", "PROMPT.md", "the repack recommendation", "git repack"},
		{"INV-407", "PROMPT.md", "the repack RATIONALE", "one full blob per commit"},
		{"INV-472", "PROMPT.md", "the deny-list backstop", "deny-list entry for `sqlite3`"},
		{"INV-485", "PROMPT.md", "the privacy warning", "redaction tooling is deferred"},
		{"INV-471", "PROMPT.md", "state-only-through-verbs", "never hand-edit `dump.sql`"},
		{"INV-473", "PROMPT.md", "agents never answer PO", "never answered by an agent"},
		{"INV-474", "PROMPT.md", "the three-column PO pairing", "three status surfaces"},
		{"INV-244", "PROMPT.md", "block --reason for any blocker", "the tool for *any* blocker, not only owner questions"},
		{"INV-247", "PROMPT.md", "the PO: literal is locale-fixed", "deliberately locale-fixed"},
		{"#21", "PROMPT.md", "prime named as the session-start read", "Every session starts from `prime`"},
		{"#21", "PROMPT.md", "explicit staging for the bookkeeping commit", "git add .selftracked/dump.sql .selftracked/STATE.md"}, //nolint:lll // one pin per line
		{"#21", "PROMPT.md", "the empty-index rationale", "hook-staged content alone does not count"},
		{"#21", "PROMPT.md", "the task status vocabulary", "`DUPLICATE` (requires `--dup-of`"},
		// The two bounds a reader cannot infer from a signature: the
		// canonical is the older task (#152, `duplicate-points-backward`)
		// and a re-set of an existing dictionary row is the upsert (#118,
		// `paths-set-is-the-upsert`). Both are refusals or silent rewrites
		// at the verb door, so a generated instruction that omits them
		// sends an agent into an error it was told nothing about.
		{"#152", "PROMPT.md", "the canonical is the older task", "must be an OLDER task"},
		{"#118", "PROMPT.md", "paths set is the upsert", "re-roots that row in place"},
		{"#21", "PROMPT.md", "the story status vocabulary", "One `IN-PROGRESS` story per epic"},
		{"#21", "PROMPT.md", "the epic status vocabulary", "plus `PAUSED` and `DISSOLVED`"},
		{"#21", "PROMPT.md", "set-status rewrites the note", "call REWRITES the status note"},
		{"#21", "PROMPT.md", "verb signatures in the catalog", "set-status <id> <STATUS> [--note N] [--dup-of <id>]"},
		{"#55", "PROMPT.md", "the task-versus-story section exists", "## Where new work goes"},
		{"#55", "PROMPT.md", "epic-goal work is a story", "advances an **ACTIVE epic's goal** is a **story**"},
		{"#55", "PROMPT.md", "the owner authorizes a story", "the owner authorizes it, and an implementing agent"},
		{"#55", "PROMPT.md", "everything else is a task", "anything standalone — is a **task**"},
		{"#55", "PROMPT.md", "unmatched work is named before the first write", "no existing task, story or epic"},
		{"#55", "PROMPT.md", "prime mechanizes the epic-scoped case", "`no-workable-story` notice; the rest is your own"},
		{"#55", "PROMPT.md", "the rule's honest force", "no verb refuses on it"},
		{"#55", "PROMPT.md", "unenforced is not optional", "unenforced is not optional"},
		{"#55", "PROMPT.md", "a self-classification never settles it", "never what settles it"},
		{"#55", "SKILL.md", "the loop branch for work outside ready[]", "**Work that did not come from `ready[]`**"},
		{"#55", "SKILL.md", "the branch points at the one rule statement", `the reference's "Where new work goes"`},
		{"#55", "SKILL.md", "the story branch stops for the owner", "**stops for the owner**"},
		{"#55", "SKILL.md", "the branch names the drift rule", "is the drift rule below"},
		{"#55", "SKILL.md", "the drift rule is scoped to work in progress", "discovered while a story is in progress"},
		{"#55", "SKILL.md", "the drift rule names the branch", "step 3's classification"},
		{"#344", "SKILL.md", "the skill points at the when-rule", "`rel` and `set-status` lines say WHEN"},
		{"INV-415", "AGENTS.md", "AGENTS points at prime", "Run `strk prime` at the start of a session"},
		{"INV-415", "AGENTS.md", "AGENTS points at the rule/verbs", "Change state only through verbs"},
		{"INV-404", "work/README.md", "opt-in class runbook", "`runbook`"},
		{"INV-404", "work/README.md", "opt-in class guide", "`guide`"},
		{"INV-404", "work/README.md", "opt-in class rfc", "`rfc`"},
		{"INV-404", "work/README.md", "opt-in class src", "`src`"},
		{"INV-404", "work/README.md", "opt-in class external", "`external`"},
		{"INV-406", "work/README.md", "the cleanup/gc note", "manual for now"},
		{"INV-404", "work/README.md", "opt-in classes are NOT pre-registered", "**not** pre-registered"},
		{"INV-476", "SKILL.md", "the loop's divergence stop-first", "`dump_divergence: true`, stop"},
		{"#25", "SKILL.md", "the skill defers the recovery to the contract", `reference's "Reconciling dump divergence"`},
		{"#25", "PROMPT.md", "divergence reconcile names load --force", "`load --force` replaces the local database"},
		{"#25", "PROMPT.md", "plain load refusal documented", "it refuses"},
		// #45: the recovery is one of two opposite, irreversible moves, so
		// each half of the decision is asserted separately — a text that
		// kept only the dump-side branch would still satisfy #25 above.
		{"#45", "PROMPT.md", "divergence has two directions", "two directions"},
		{"#45", "PROMPT.md", "the wrong branch is total loss", "total loss in\nexactly one of them"},
		{"#45", "PROMPT.md", "the git-log half of the test", "git log -1 --stat -- .selftracked/dump.sql"},
		{"#45", "PROMPT.md", "the git-status half of the test", "git status --short .selftracked/dump.sql"},
		{"#45", "PROMPT.md", "the rule that selects a branch", "the one holding\nwork that exists nowhere else"},
		{"#45", "PROMPT.md", "the dump-is-good branch is labelled", "The tracked dump is the good side"},
		{"#45", "PROMPT.md", "the database-is-good branch is labelled", "The local database is the good side"},
		{"#45", "PROMPT.md", "the database-side recovery keeps the database", "Keep the database and\nre-derive"},
		{"#414", "PROMPT.md", "the recovery names what it reverts", "any rows a pull brought into the\ndump"},
		{"#45", "PROMPT.md", "the database-side recovery re-derives the dump", "strk dump\nstrk verify"},
		{"#45", "PROMPT.md", "the expected R1 line is stated", "run strk state"},
		{"#45", "PROMPT.md", "R1 red is part of the procedure", "part of this procedure, not\na new failure"},
		{"#45", "PROMPT.md", "the recovery ends in a bookkeeping commit", "The commit is not optional"},
		{"#45", "PROMPT.md", "the two-writer case stops the recipe", "Both sides hold unique work"},
		// #45 on the skill is now a deferral, not a recipe: the ten rows
		// that pinned the paraphrase moved nowhere — the two-direction
		// recovery is pinned on PROMPT.md above, in its one home. What the
		// skill still owes is asserted here, and the segment check below
		// asserts that it owes nothing more.
		{"#45", "SKILL.md", "the step stops before any write", "do not write over a diverged tracker"},
		{
			"#45", "SKILL.md", "the deferral names the section it defers to",
			`reference's "Reconciling dump divergence" (§8.4)`,
		},
		{"#45", "SKILL.md", "the deferral is stated, not left implicit", "defers to it rather than restating it"},
		{"INV-477", "SKILL.md", "backlog refinement re-prime", "re-`prime` between passes"},
		{"INV-478", "SKILL.md", "the drift rule", "`create` + park, one command"},
		{"INV-479", "SKILL.md", "the bookkeeping-commit rule", "bookkeeping commit"},
		{"#19", "SKILL.md", "explicit staging for the bookkeeping commit", "git add .selftracked/dump.sql .selftracked/STATE.md"}, //nolint:lll // one pin per line
		// The Execute step's gate caution reached the installed copy ahead
		// of the template (commit 3535e0d) and has no inventory row or task
		// of its own; it is keyed here by the commit that authored it. The
		// three parts are asserted separately because each is separately
		// droppable: read the code, record it in a second command, and what
		// the append-only worklog costs when the order is reversed.
		{"3535e0d", "SKILL.md", "the gate's exit code is read first", "read its exit code, and only then"},
		{"3535e0d", "SKILL.md", "recording it is a separate command", "in a separate command"},
		{
			"3535e0d", "SKILL.md", "an unread gate is a claim, repairable only by --corrects",
			"a claim in an append-only worklog, repairable only by a `--corrects` row",
		},
		{"INV-480", "SKILL.md", "the PO-absent branch", "never answer the PO"},
		// #54/#51/#56: the three operating sections. The heading of each is
		// asserted here so a deleted section fails on its own row as well as
		// on the segment lookups below.
		{"#54", "PROMPT.md", "the invocation section exists", "## Running the tool"},
		{"#54", "PROMPT.md", "the binary is named once", "The binary is `strk` — the single executable"},
		{"#54", "PROMPT.md", "PATH is where the binary is expected", "It is expected on `PATH`"},
		{"#54", "PROMPT.md", "the invocation is a shape, not a path", "as a shape, never as a literal path"},
		{"#54", "PROMPT.md", "the rule that makes them shapes", "never write hostnames, usernames, or absolute paths"},
		{"#54", "PROMPT.md", "the one-line check that replaces probing", "replaces\nprobing the environment"},
		{"#54", "PROMPT.md", "prime answers or names its refusal", "either **answers**"},
		{"#51", "PROMPT.md", "the terminal-refusal section exists", "## When a verb refuses because the epic is closed"},
		{"#51", "PROMPT.md", "the class is named by its code", `{"code":"terminal"}`},
		{"#51", "PROMPT.md", "the post-close vocabulary is a closed list", "a **closed list**"},
		{"#51", "PROMPT.md", "there is no epic reopen", "there is no `epic reopen`, ever"},
		{"#51", "SKILL.md", "the loop meets the class where prime shows it", "neither active nor paused"},
		{"#51", "SKILL.md", "the loop names the code", `{"code":"terminal"}`},
		{
			"#51", "SKILL.md", "the loop points at PROMPT.md rather than restating",
			`the reference's "When a verb refuses because the`,
		},
		{"#56", "PROMPT.md", "the language section exists", "## The language of what you write"},
		// Quoted from §9, preposition included: the spec says "chosen once
		// per repository" and asks this clause to be quoted rather than
		// paraphrased, so the wording is pinned as the spec writes it.
		{"#56", "PROMPT.md", "one language, chosen once", "one language, chosen once per repository"},
		{"#56", "PROMPT.md", "English is the default", "**English is the\ndefault this contract ships with**"},
		{"#56", "PROMPT.md", "the dump-is-permanent reason", "published and permanent"},
		{"#56", "PROMPT.md", "the greppability reason", "splits its own greppability"},
		{"#56", "PROMPT.md", "the one-repository-one-language reason", "should not need a second language"},
		{"#56", "PROMPT.md", "a default, not a prohibition", "a **default, not a prohibition**"},
		{
			"#56", "PROMPT.md", "the choice is recorded and applied uniformly",
			"records that choice in its own project memory and applies it\nuniformly",
		},
		{
			"#56", "PROMPT.md", "the default is ungated by construction",
			"no verb refuses a non-English title and\nnone is proposed",
		},
	}
	docs := map[string]string{
		"PROMPT.md": prompt, "AGENTS.md": agents, "work/README.md": work, "SKILL.md": skill,
	}
	for _, c := range cases {
		if !strings.Contains(docs[c.doc], norm(c.text)) {
			t.Errorf("%s (%s): %s — missing %q", c.inv, c.doc, c.want, c.text)
		}
	}
	// #45: a branch's LABEL must be tied to the recovery printed under it.
	// The rows above are independent whole-file `Contains` checks, so
	// swapping the two labels — which makes the text prescribe `load
	// --force` for the case where it destroys every unsynced local write —
	// satisfies all of them. These cases read the segment BETWEEN one label
	// and the next and assert what may and may not stand inside it: a swap
	// then either strands the second label before the first or drags the
	// wrong recovery into the segment, and fails. The `must` half doubles as
	// the pin for each step of the recovery, so deleting the divergence
	// recovery's own bookkeeping commit — a literal that also appears in the
	// end-of-session instruction, and therefore survives in the file — fails
	// here rather than passing a re-generated golden.
	// Used by the #45 branch cases below and by the #54/#51/#56 operating
	// sections after them, which have the same failure mode: a statement
	// that is present in the file but has drifted out of the passage it
	// governs. The error prefix is neutral because the helper is shared.
	//
	// Both anchors must be UNAMBIGUOUS, and an ambiguous one is a failure
	// rather than a first-match guess. A first-match lookup is exploitable:
	// a decoy copy of a heading inserted earlier in the document widens the
	// computed window until it spans decoy AND real section, and every
	// `must` string is then satisfied by bait text inside the decoy while
	// the real section underneath is corrupted — a green suite over a
	// broken contract. So a label that does not occur exactly once in the
	// document, or a `next` anchor that does not occur exactly once after
	// it, fails here.
	segment := func(doc, label, next string) string {
		l, n := norm(label), norm(next)
		if c := strings.Count(doc, l); c != 1 {
			t.Errorf("segment: label %q occurs %d times, want exactly 1 — "+
				"an ambiguous anchor cannot delimit a section", label, c)
			return ""
		}
		rest := doc[strings.Index(doc, l)+len(l):]
		if c := strings.Count(rest, n); c != 1 {
			t.Errorf("segment: the anchor %q occurs %d times after label %q, "+
				"want exactly 1 — an ambiguous anchor cannot delimit a section",
				next, c, label)
			return ""
		}
		// The count above is 1, so this index is never -1.
		end := strings.Index(rest, n)
		return rest[:end]
	}
	for _, b := range []struct {
		doc, label, next string
		must, mustNot    []string
	}{
		{
			doc: "PROMPT.md", label: "**The tracked dump is the good side**",
			next: "**The local database is the good side**",
			must: []string{"strk load --force"},
			mustNot: []string{
				"strk dump", "strk verify",
				"strk state", "git add .selftracked/dump.sql .selftracked/STATE.md",
			},
		},
		{
			doc: "PROMPT.md", label: "**The local database is the good side**",
			next: "**Both sides hold unique work**",
			must: []string{
				"Keep the database", "strk dump", "strk verify",
				"run strk state",
				`git add .selftracked/dump.sql .selftracked/STATE.md && git commit`,
			},
			mustNot: []string{"load --force"},
		},
	} {
		seg := segment(docs[b.doc], b.label, b.next)
		for _, want := range b.must {
			if !strings.Contains(seg, norm(want)) {
				t.Errorf("#45 (%s): the %q branch does not carry %q",
					b.doc, b.label, want)
			}
		}
		for _, bad := range b.mustNot {
			if strings.Contains(seg, norm(bad)) {
				t.Errorf("#45 (%s): the %q branch carries %q, which belongs to the other branch",
					b.doc, b.label, bad)
			}
		}
	}

	// confined pins a token that a section may name only inside one
	// sanctioned phrase. A `mustNot` on a single literal is the wrong tool
	// for a route that does not exist: it forbids one surface form and
	// leaves every other phrasing free to present the route as available,
	// which is the dangerous direction — a contract promising what the code
	// refuses. Confinement is the assertion that matches the claim: EVERY
	// occurrence of the token in the section is part of the negation.
	type confined struct{ token, within string }
	// #54/#51/#56: the three operating sections, each read as the passage
	// between its own heading and the next one. The rows above assert that
	// the mandated sentences exist SOMEWHERE in PROMPT.md; these assert that
	// they still stand inside the section that governs them — the failure
	// the #45 round found, where a statement survives the file while the
	// passage it qualifies has lost it. Deleting a whole section fails the
	// lookup itself, so each section is pinned twice over.
	for _, b := range []struct {
		name, doc, label, next string
		must, mustNot          []string
		confined               []confined
	}{
		{
			name: "#54 Running the tool",
			doc:  "PROMPT.md", label: "## Running the tool", next: "## The working loop",
			must: []string{
				"`strk`", "on `PATH`",
				"as a shape, never as a literal path",
				"An absolute install path",
				"strk prime",
				// #321: the contract line for automation other than the
				// generated hooks, which mark themselves.
				"sets `STRK_CALLER=hook` before its first call",
			},
			// The section's whole point is that the two invocations are
			// shapes; a machine-specific literal substituted for either is
			// the mutation it must not survive. The absolute-path forms are
			// caught wholesale by TestShippedPluginTextsCarryNoAbsolutePaths,
			// which reads this contract as the plugin ships it; the
			// home-relative forms are pinned here as well, where one would
			// read as a plausible "shape" and is not one.
			mustNot: []string{"~/", "$HOME"},
		},
		{
			name:  "#51 terminal refusal",
			doc:   "PROMPT.md",
			label: "## When a verb refuses because the epic is closed",
			next:  "## The language of what you write",
			must: []string{
				`{"code":"terminal"}`, "exit 1",
				"a **closed list**",
				"worklog add SLUG --story V-N",
				"worklog add … --corrects N",
				"`link` on an `epic:` target",
				"`edit --detach`",
				"`story dissolve SLUG SID --why …` of a non-terminal story",
				"there is no `epic reopen`, ever",
			},
			// The one route that does not exist must not be described as one
			// anywhere in the section — in ANY phrasing, not merely the one
			// a literal `mustNot` would pin. A bullet reading "**`epic
			// reopen`** — reopening a closed epic to correct a mistaken
			// close" contradicts the section's own closing sentence while
			// dodging any single literal; it does not dodge this.
			confined: []confined{{
				token:  "epic reopen",
				within: "there is no `epic reopen`, ever",
			}},
		},
		{
			// #51: the two carve-outs sit in adjacent bullets and each is a
			// carve-out for its OWN reason — detach removes a homing, dissolve
			// satisfies a close condition. Asserting both justifications over
			// the whole section passes when they are swapped between the
			// bullets, which leaves each route explained by the other's
			// reasoning. So each bullet is read alone.
			name:  "#51 the detach carve-out keeps its own justification",
			doc:   "PROMPT.md",
			label: "**`edit --detach`**",
			next:  "**`story dissolve SLUG SID --why …` of a non-terminal story,",
			must: []string{
				"un-homing a task",
				"removes a violation rather than creating one",
				"the repair the `reopen` refusal names",
			},
			mustNot: []string{"`DISSOLVED` is the one story target"},
		},
		{
			// The carve-out and its restriction must live in the same
			// bullet: "CLOSED epic only" stated anywhere else in the section
			// leaves the bullet itself reading as unrestricted.
			name:  "#51 the dissolve carve-out keeps its restriction",
			doc:   "PROMPT.md",
			label: "**`story dissolve SLUG SID --why …` of a non-terminal story,",
			next:  "And the route that is not a route",
			must: []string{
				"on a `CLOSED` epic only",
				// This bullet's own justification, asserted here rather than
				// over the section, so a swap with the `edit --detach`
				// bullet's reasoning fails on both sides.
				"`DISSOLVED` is the one story target that *satisfies* a close condition",
				"a `DISSOLVED` epic never passed a close gate",
				// The guard is narrower than section 6.4's sentence: it also
				// requires that THIS tracker's `epic close` produced the
				// CLOSED status (internal/verb/terminal_epic.go's
				// refuseTerminalEpicExcept consults rules.EpicClosedByVerb).
				// An epic that arrived CLOSED by import is exactly the case
				// this section's reader has in front of them, so a text that
				// promised the route there would be read at the worst moment.
				"arrived `CLOSED` through `import`",
			},
			// The other bullet's justification, for the same reason.
			mustNot: []string{"the repair the `reopen` refusal names"},
		},
		{
			name: "#56 the language of what you write",
			doc:  "PROMPT.md", label: "## The language of what you write",
			next: "## Durable-doc authoring rules",
			must: []string{
				"one language, chosen once per repository",
				"**English is the default this contract ships with**",
				"a **default, not a prohibition**",
				"no verb refuses a non-English title and none is proposed",
				"records that choice in its own project memory",
				// The rule is asymmetric — English needs no declaration, any
				// other choice is recorded — so the section says which of its
				// own reasons actually argue for English. Dropping that
				// sentence leaves a public contract whose stated grounds
				// overreach what they support.
				"the first and the third argue for *one* language",
				"only the second — the locale-fixed `PO:` token — argues for English",
			},
			// A default restated as a rule is the mutation this section is
			// most exposed to: it reads like a tightening, and it would make
			// the contract claim an enforcement no verb performs.
			mustNot: []string{
				"must be written in English",
				"only English", "English only",
			},
		},
		{
			name: "#51 the skill meets the class and points home",
			doc:  "SKILL.md", label: "**Work touching an epic `prime` reports as",
			next: "## Drift rule",
			must: []string{
				`{"code":"terminal"}`,
				`the reference's "When a verb refuses because the`,
			},
			// One statement, one place: the skill names the class and sends
			// the reader to PROMPT.md; it does not carry a second copy of
			// the closed list, which would be the next thing to go stale.
			mustNot: []string{
				"worklog add SLUG --story V-N", "--corrects N",
				"edit --detach", "story dissolve",
			},
		},
		{
			name: "#45 the skill defers the divergence procedure",
			doc:  "SKILL.md", label: "1. **`prime`.**",
			next: "2. **Backlog refinement**",
			must: []string{
				"do not write over a diverged tracker",
				`reference's "Reconciling dump divergence"`,
			},
			// One statement, one place. The paraphrase this replaced was a
			// second copy of PROMPT.md's recovery, and a second copy is
			// what drifts: the branch labels, the two opposite commands and
			// the R1 repair belong to the working contract. A `mustNot` on
			// each of them is the assertion that matches the claim — the
			// step may stop the loop and point, and may not instruct.
			mustNot: []string{
				"the good side", "load --force",
				"strk dump", "strk verify",
				"strk state", "git add .selftracked/dump.sql .selftracked/STATE.md",
			},
		},
	} {
		seg := segment(docs[b.doc], b.label, b.next)
		for _, want := range b.must {
			if !strings.Contains(seg, norm(want)) {
				t.Errorf("%s (%s): the section under %q does not carry %q",
					b.name, b.doc, b.label, want)
			}
		}
		for _, bad := range b.mustNot {
			if strings.Contains(seg, norm(bad)) {
				t.Errorf("%s (%s): the section under %q carries %q, which it must not",
					b.name, b.doc, b.label, bad)
			}
		}
		for _, c := range b.confined {
			tok, within := norm(c.token), norm(c.within)
			// The sanctioned phrase must itself name the token exactly once,
			// or the arithmetic below means nothing.
			if n := strings.Count(within, tok); n != 1 {
				t.Errorf("%s (%s): the sanctioned phrase %q names %q %d times, want exactly 1",
					b.name, b.doc, c.within, c.token, n)
				continue
			}
			sanctioned := strings.Count(seg, within)
			if sanctioned == 0 {
				t.Errorf("%s (%s): the section under %q does not carry %q",
					b.name, b.doc, b.label, c.within)
				continue
			}
			if total := strings.Count(seg, tok); total != sanctioned {
				t.Errorf("%s (%s): the section under %q names %q %d times but only %d "+
					"are part of %q — every mention must be the negation, in any phrasing",
					b.name, b.doc, b.label, c.token, total, sanctioned, c.within)
			}
		}
	}

	// The rule text the session hook prints carries the no-raw-SQL and
	// no-PO rules too (INV-471/473), and the write-verbs-that-read-like-
	// readers warning: `criteria check` and `state` were both run under
	// read-only mandates and both wrote, so the warning is pinned phrase by
	// phrase — the two verbs, what each writes, and the list a read-only
	// mandate may actually use.
	for _, want := range []string{
		"run sqlite3 against", "answer a product-owner decision",
		"git add .selftracked/dump.sql .selftracked/STATE.md",
		"`criteria check` records evidence and an events row on a non-terminal epic",
		"regenerates the tracked dump and STATE.md",
		"`state` rewrites the tracked STATE.md",
		"write neither a tracker row nor a tracked file",
	} {
		if !strings.Contains(rule, norm(want)) {
			t.Errorf("the plugin's rule text is missing %q", want)
		}
	}
	// The deny-list entry §11.2 names must actually be in the settings
	// fragment (INV-472), not merely described in the contract — in the
	// path-scoped form the settings stage writes (§9 stage 7).
	if !strings.Contains(settings, `Bash(sqlite3 *.selftracked/*)`) {
		t.Error("INV-472: the settings fragment is missing the sqlite3 deny-list entry")
	}
	// The SessionStart guard clause warns when the git gate is not live on
	// this machine (§9, §11.1), and §9 requires it to name BOTH repairs —
	// naming the takeover alone would hand a chained adopter the advice §9
	// exists to prevent. Each repair is pinned here, in the package that owns
	// the template, so a reworded warning that dropped one goes red.
	for _, want := range []string{
		"git config core.hooksPath .selftracked/hooks",
		".selftracked/hooks/pre-commit",
	} {
		if !strings.Contains(settings, want) {
			t.Errorf("the settings fragment's SessionStart guard is missing %q", want)
		}
	}
	// Every SessionStart branch writes plain text (§11.1, amendment
	// `the-hook-speaks-plain-text`): a stdout that starts `{` and ends `}` is
	// parsed as the hook-output protocol and its keys dropped, so the payload
	// arm must call the digest and not `--json`. Pinned here, in the package
	// that owns the template, so a reintroduced `--json` goes red where the
	// string lives rather than only in the cli fixture.
	// The call's stderr is joined to the state (amendment
	// `schema-migration-is-honest-and-self-describing`, #412), captured so a
	// refusal's coded error never opens the stream.
	if !strings.Contains(settings, "o=$(strk prime 2>&1) && printf") {
		t.Error("the settings fragment's SessionStart must call `strk prime` (plain text), not `prime --json`")
	}
	if strings.Contains(settings, "prime --json") {
		t.Error("the settings fragment's SessionStart must not carry `prime --json`: " +
			"its stdout would parse as hook JSON and deliver nothing")
	}
	// #321 (amendment `the-journal-record-names-its-shape`, §9, §11.1): the
	// SessionStart command marks itself as the caller at its HEAD, one
	// exported assignment ahead of every `strk` call it makes — the git
	// hooks' own form — so its `prime` and the `load` fallback are journalled
	// as `hook`, not as the session's.
	const callerExport = "sh -c 'STRK_CALLER=hook; export STRK_CALLER; "
	if !strings.Contains(settings, callerExport) {
		t.Errorf("#321: the settings fragment's SessionStart must open with %q", callerExport)
	}

	// #254 (amendment `the-binary-keeps-a-journal-of-every-invocation`,
	// §6.1/§9): both generated hooks mark themselves as the caller before
	// their first call to the binary, and the instance's ignore file
	// carries the journal directory. The hooks and the ignore file are
	// outside the `docs` map above — neither is a generated markdown
	// document — so they are read here directly.
	//
	// The marker is asserted as ONE exported assignment on the line right
	// after the shebang, not merely present somewhere: a per-call prefix
	// list is what a later edit falls off, and a marker placed after the
	// first `strk` call leaves that call unmarked. The journal
	// pattern is asserted anchored and directory-shaped, because a
	// coverage that holds by prefix accident is one a rename drops.
	for _, rel := range []string{
		".selftracked/hooks/pre-commit",
		".selftracked/hooks/post-commit",
	} {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		lines := strings.Split(string(b), "\n")
		if len(lines) < 2 || lines[0] != "#!/bin/sh" || lines[1] != "STRK_CALLER=hook; export STRK_CALLER" {
			t.Errorf("#254: %s must export STRK_CALLER=hook on the line after the shebang, "+
				"before any call to the binary; got %q", rel, strings.Join(lines[:min(2, len(lines))], "\n"))
		}
		if n := strings.Count(string(b), "STRK_CALLER"); n != 2 {
			t.Errorf("#254: %s names STRK_CALLER %d times, want exactly 2 "+
				"(the assignment and its export) — one head, never a per-call prefix list", rel, n)
		}
	}
	ignore, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(IgnoreFile)))
	if err != nil {
		t.Fatalf("read %s: %v", IgnoreFile, err)
	}
	journalIgnored := false
	for line := range strings.SplitSeq(string(ignore), "\n") {
		if strings.TrimSpace(line) == "/journal/" {
			journalIgnored = true
		}
	}
	if !journalIgnored {
		t.Error("#254: the instance's ignore file must carry the anchored directory pattern " +
			"`/journal/` (§6.1's journal, §9's ignore requirement)")
	}

	// Each class README the layout stage offers documents its class
	// contract (INV-403), not just its existence — asserted per file so a
	// garbled one is caught.
	readmes := map[string]string{
		"README-research.md":  "The `research` class",
		"README-decisions.md": "The `adr` class",
		"README-runs.md":      "The `run` class",
		"README-reports.md":   "The `report` class",
	}
	for rel, want := range readmes {
		if !strings.Contains(read(pluginLayout+"/"+rel), norm(want)) {
			t.Errorf("INV-403: %s does not document its class contract (%q)", rel, want)
		}
	}
}
