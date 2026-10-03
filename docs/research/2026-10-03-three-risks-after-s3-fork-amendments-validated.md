# Three risks named after the S3 fork amendments: validation

**Question.** The session that landed the fork amendments of story S3
(commits `566454c`…`7ec4959`, spec revisions 3.172–3.179) named three
architectural risks outside its scope. On the owner's word of 2026-10-03
three fresh-context researchers validated them, one per risk, each given
the risk as a claim to attack. The key facts below were re-checked in the
main session against the cited source at `7ec49599ea61`.

**Answer.** Risk 1 is real and has no guard; a test now holds it (task
#447). Risk 2 is the class ADR 0001 leaves undefended, and wider than
first named; the code now says so in a comment and nothing else changes.
Risk 3 is the ceiling the owner ruled on fork 8 of round #386; it stays,
and one cheaper variant that was not among the weighed options is listed
for the owner. No specification text changes.

## Risk 1: the instruction texts restate the rule and nothing holds them

**Verdict: real, minor.** The adoption skill's instructions stage writes
one of three texts into the adopter's file
(`plugin/skills/init-tracker/SKILL.md`, the options under "Stage 6 —
Instructions"). Option C copies `plugin/hooks/rule.txt`. Options A and B
restate the rule in fewer words. Against the seven lines of the rule
text:

| Rule line | Option A | Option B |
|---|---|---|
| 1 the opening line | carried | carried |
| 2 no raw SQL, no hand edits | carried, without "raw reads are not technically prevented" | carried, likewise |
| 3 two verbs read like readers | carried, without the list of verbs that write nothing | carried in one clause |
| 4 owner decisions | carried | carried |
| 5 the bookkeeping commit | carried | carried |
| 6 the working-loop skill | carried | absent (the option "names no plugin") |
| 7 the state is data | absent | absent |

`TestRuleTextIsHeldToItsSection` reads `rule.txt` only.
`internal/scaffold/content_test.go` asserts two phrases of option B and
none of option A. R18's recogniser reads the section heading, not its
body. No case of `scripts/check-plugin.sh` reads either text.

The specification asks only that "Each option shows its exact text before
writing" (§9 stage 6) and does not say which clauses a restatement
carries. Where the plugin loads, the hook prints the rule every session
and a stale restatement is additional text. Where it does not load — §9
stage 7 says of a cloud session that "the rule reaches such a session
through the instructions stage 6 wrote" — the restatement is the only
carrier, and a clause added to the rule would be missing there with no
gate reporting it. The stage appends and never rewrites, so a guard
protects new adoptions only.

**Options.** (A) A test that lists every rule line with the phrases each
restatement carries for it, or none where the line is left out by
design, and pins each restatement's digest: a line added to the rule
fails until options A and B have an entry for it. No specification text.
(B) The skill includes the rule file instead of restating: changes what
options A and B write, and option B names no plugin on purpose. (C)
Leave it.
**Taken: (A)**, as `TestInstructionTextsFollowTheRule` in
`internal/scaffold/rule_section_test.go` (task #447). The test pins what
the two options say today. Whether option A should also carry the data
line, or option B the working loop, is a content choice and is not made
here.

## Risk 2: `init` creates directories through a planted link

**Verdict: partly real, minor; the class is one an accepted ADR leaves
undefended.** The claim's first example does not hold: the seeded roots
live under the instance (`internal/scaffold/scaffold.go`, `defaultRoots`),
so a link named `docs` at the repository root is not on the way to one.
Measured with a binary built from the cited commit, in scratch
repositories:

| Planted link | `init` exit | Created outside the repository |
|---|---|---|
| `docs` at the repository root | 0 | nothing |
| `.selftracked/docs` | 2 (the keeper write is refused: "path escapes from parent") | two empty directories |
| `.selftracked` itself | 2 (same refusal) | the empty seeded directories and `hooks`, and the journal files |
| `.selftracked/hooks` | 0 | the two hook scripts |
| a file link at `.selftracked/hooks/pre-commit` | 0 | the link's target overwritten with the hook |
| `STATE.md` at the repository root | 0 | the link's target overwritten with the state |

The keeper file is the only confined write of `init`; the hook scripts,
the state file and, by reading, the database and the dump follow a link.
What lands outside is empty directories or the tool's own fixed content,
in places the running user can already write.

This is the class ADR 0001 decides: "We will not defend the filesystem
layout of a repository against the repository itself", with the stated
consequence that "a `.selftracked/` symlinked into shared or synced
storage" keeps working. The proposal that added the keeper states the
remainder (`openspec/changes/seeded-roots-survive-a-clone/proposal.md`:
"the directories themselves are still made by an unconfined `mkdir`, as
before this change"). No sentence of §9 or §5.2 promises confinement for
directory creation. The keeper's confinement already refuses a fresh
`init` through a linked instance (the second and third rows), which is
the layout the ADR's consequence names; a refresh with `--force` seeds no
root and writes no keeper.

**Options.** (A) Create the directories through the same confined handle
(`os.Root.MkdirAll`, available at the module's Go version): closes the
second and third rows only, and moves the refusal of a linked instance
from the keeper to the directory step — it changes no outcome the ADR's
consequence names, and leaves the other rows as they are. (B) Refuse
a link on the way to a seeded root: a new refusal, a §9 sentence, the
same tension. (C) Leave it and say so where the code is read.
**Taken: (C)**: a comment on `makeDirs` names ADR 0001 (task #447).
Confinement of every `init` write would be one proposal against the ADR
and is not proposed.

Not verified: `init --force` through a linked instance was read, not
run; what `git checkout` itself does with a link on a leading path was
not compared.

## Risk 3: R18 reads the ignore file's lines, not git's verdict

**Verdict: real within the instance's ignore file, and a ruled ceiling.**
Fork 8 of round #386
(`docs/research/2026-10-03-386-critic-round-outcome.md`, "Fork 8")
weighed three options — "refuse a line that negates a template entry and
state the remaining ceiling; ask git instead of reading text; state the
ceiling only" — and the owner accepted the first
(`openspec/changes/r18-refuses-a-negated-ignore-entry/proposal.md`,
Ratification). §7 row R18 states the ceiling with three examples.

Measured (git 2.54.0, a binary built from the cited commit, `strk verify
--install` with `adopt.gitignore = merged`):

| Line added to the instance's ignore file | git | R18 |
|---|---|---|
| `!/db.sqlite*` after the entry | database no longer ignored | red |
| `!/db.sqlite*` before the entry | still ignored (the later line wins) | red |
| `!/db.sqlite`, `!db.sqlite`, `!db.sqlite*`, `!*.sqlite` | database no longer ignored | green |
| `!/db.sqlite-wal` | the `-wal` file no longer ignored | green |
| `!*` | every ignored file no longer ignored | green |

A negation in the repository-root `.gitignore` or in `.git/info/exclude`
changes nothing: the instance's own ignore file is the deeper one and
wins, so the two examples of the claim that name those files do not
hold. Nothing else stands behind R18 here: the pre-commit hook stages
the dump and the state file by path and runs the fast rule set, which
does not include R18. A file that is no longer ignored shows as
untracked; committing it still takes an explicit `git add`.

`verify` already runs git in two rules of the full set (R5 and R11), so
asking `git check-ignore` would add no new dependency class; it would
add three outcomes to map (ignored, not ignored, no repository or no
git) and a fallback that keeps today's ceiling.

**Options.** (A) Leave the ruled ceiling. (B) Ask `git check-ignore`,
falling back to lines: a full amendment of the R18 row, some fifty lines
and their tests. (C) Refuse any line of the instance's ignore file that
begins with `!`: the template has no such line and `init` writes the
file whole, so the rule is complete for that file, needs no git, and
turns every green row of the table red; it is a change of the R18
predicate and so a full amendment. It was not among the options fork 8
weighed.
**Taken: (A)** — the ruling stands. (C) is put to the owner as a
possible later amendment; nothing is started.

Not verified: `core.excludesFile`, `git add -f`, a negation with a
trailing space or a carriage return, git on Windows.
