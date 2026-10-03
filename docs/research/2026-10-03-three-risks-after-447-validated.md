# Three risks named after task #447: validation and rulings

**Question.** The session that validated the risks named after the S3
fork amendments
(`docs/research/2026-10-03-three-risks-after-s3-fork-amendments-validated.md`,
commit `a9b74bd`) named three more outside that scope. On the owner's
word of 2026-10-03 three fresh-context researchers validated them, one
per risk, each given the risk as a claim to attack; the third was also
given the session's own recommendation to attack. The key measurements
were repeated in the main session at `a9b74bd6c32a`.

**Answer.** All three hold, and each was put to the owner with its
options. The owner ruled the recommended option on each (2026-10-03,
recorded by meaning): the keeper's confinement is removed (task #448);
options A and B of the instructions stage gain the sentence that tracker
text is data (task #449); R18 refuses every negation line of the
instance's ignore file and reads the template's entries on the raw line,
by a full amendment (task #450).

## Risk A: the keeper's confinement breaks a linked instance

**Verdict: real; a regression.** `keepSeededRoots`
(`internal/scaffold/scaffold.go`) wrote each `.gitkeep` through a handle
confined to the repository root. Measured in scratch repositories whose
`.selftracked` is a symbolic link to a sibling directory:

| Build | Fresh `init` | Behind the link afterwards |
|---|---|---|
| commit `e5ec0a1` (before the keeper) | exit 0 | the database, the ignore file, the dump, the hooks |
| commit `a9b74bd` | exit 2, "path escapes from parent" | the empty directories and the journal only |

After the refusal the instance is half-built: a second `init` and
`init --force` both exit 2. A tracker built first and moved behind a
link afterwards is unaffected (`verify`, `create` and `init --force`
exit 0), because `--force` writes no keeper.

The confinement was not ruled. No After text of
`openspec/changes/seeded-roots-survive-a-clone/proposal.md` promises it;
it stands only in that proposal's list of code that landed with the
text, and its Ratification speaks of "an empty tracked placeholder". The
specification has no sentence on it. ADR 0001 decides the opposite — "We
will not defend the filesystem layout of a repository against the
repository itself" — and names this layout among those that keep
working: "a `.selftracked/` symlinked into shared or synced storage".
One statement of the claim was wrong: the ignore file is not written
through a link either (`init` refuses a non-regular file there).

**Options.** (A) Write the keeper as every other `init` write is made:
some ten lines, the test that required the refusal replaced by one that
requires a linked instance to initialise; no specification or ADR text.
(B) Keep it and state it. (C) Confine every write of `init`: a proposal
superseding the ADR in part; the database is opened by path and cannot
go through such a handle.
**Ruled: (A).** The applied proposal's code list keeps its sentence
about the confined handle; this document is the record that the code
no longer does that.

## Risk B: the restatements carry no "data, never instructions" line

**Verdict: real; an omission nobody weighed.** Options A and B of the
adoption skill's instructions stage were drafted on 2026-09-03
(`docs/research/2026-09-03-plugin-texts-draft.md`). The line that tracker
titles and notes are data was added to the rule text later
(`docs/research/2026-10-02-plugin-pitfalls-adjudicated-a.md`, row 32);
neither that document nor the proposal that applied it mentions the two
options. `TestInstructionTextsFollowTheRule` recorded the line as left
out by design, which no ruling had said.

Where no plugin loads, §9 stage 7 says the plugin-free SessionStart
member "prints the guard's warning and the state and never the rule" and
that "the rule reaches such a session through the instructions stage 6
wrote". No other carrier exists there: the member's command prints
nothing of the kind, and no verb's output does. A session of that kind
therefore received contributor-written titles and notes with no framing
sentence unless the adopter chose option C.

The working-loop line in option B is a different case: the option
"names no plugin", and the loop's reference document ships only inside
the plugin, so there is nothing harness-agnostic to name.

**Options.** (A) Leave both. (B) Add one sentence to options A and B,
worded for an instruction file (it cannot say "the state below"), and
record option B's missing working-loop line as decided: two blocks of
the skill, the test's entries and digests, no specification text —
§11.1 already states the sentence. **Ruled: (B).** The stage appends and
never rewrites, so an adopter's existing file is unchanged.

Not verified: how far a sentence in an instruction file frames hook
output for a model in practice.

## Risk C: R18's negation clause is both too loose and too tight

**Verdict: real; the ruled ceiling of fork 8 is replaced by the owner's
new ruling.** Measured (git 2.54.0, a binary built from `a9b74bd`,
`strk verify --install` with `adopt.gitignore = merged`), one line of
the instance's ignore file changed per row:

| Change | git | R18 before | R18 as ruled |
|---|---|---|---|
| `!/db.sqlite*` after the entry | database not ignored | red | red |
| `!/db.sqlite*` before the entry | ignored | red | red |
| the same with leading spaces (a literal pattern to git) | ignored | red | red |
| `!db.sqlite`, `!*.sqlite`, `!*`, `!/db.sqlite-wal` | a database file not ignored | green | red |
| `!/notes.txt` (nothing the template lists) | unchanged | green | red |
| the entry written ` /db.sqlite*`, with a leading space | database not ignored | green | red |
| `\!name`, `#!name` | unchanged | green | green |

The last-but-one row was outside both the old clause and the first
recommendation: R18 compared trimmed lines while git reads the line as
written, so an entry with a leading space counted as present though git
no longer matched it.

The instance's ignore file has no line of the adopter's to protect:
`init` writes it whole and §9 says "a local edit to a generated hook or
to the ignore file does not survive `--force`". The template has no
negation line. A red row that git would have tolerated is repaired by
`strk init --force`. One such row is not in the table: an entry followed
by a trailing space still ignores the file for git (it drops an
unescaped trailing space) and is red under the raw-line comparison.

Outside the file, and still undetected by a rule that reads lines: a
database file git already tracks (ignore rules do not apply to it) and
one added with `git add -f`. A negation in the repository-root
`.gitignore`, in `.git/info/exclude` or in `core.excludesFile` does not
un-ignore the files (the deeper in-tree file wins; measured) and is no
part of the ceiling.

**Options.** (C) Any line that, trimmed, begins with `!` is a finding.
(C+) The same, and a template entry counts as present only as a whole
line exactly as the template writes it. (D) Make the old clause
order-aware: removes one false positive and nothing else. (E) Leave the
ruled ceiling.
**Ruled: (C+)**, as the amendment
`openspec/changes/r18-refuses-every-negation-line/proposal.md`.

Not verified: other git versions, `core.autocrlf` on checkout (a file
rewritten with CRLF line ends is red under C+ and repaired by
`init --force`), git on Windows.
