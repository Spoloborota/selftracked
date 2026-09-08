# Change: the skill points at the working contract for divergence instead of restating it

Target: `.claude/skills/selftracked/SKILL.md` and its scaffold source
`internal/scaffold/templates/claude_skill.md`, plus the two artifacts that
pin their bytes — `internal/scaffold/content_test.go` and the generated
golden under `internal/scaffold/testdata/golden/`; no spec revision (the
skill is a generated document, not `docs/v0-spec.md` itself).
Status: see the **Status** section below.

## Rationale

`SKILL.md:8-38` (step 1 of the working loop) restates in paraphrase the
divergence-reconciliation procedure `PROMPT.md:66` gives under "###
Reconciling dump divergence (§8.4)" (through `PROMPT.md:128`): the same
two-branch decision — the `git log`/`git status` test, the good-side
rule, the `load --force` branch, the `dump`+`verify` branch, the R1
caveat, the two-writer stop — is carried in full in both files. Two
statements of one rule drift apart on the next edit; the fix keeps the
rule in its one working-contract home and has the skill point at it by
heading.

Separately, `scripts/check-installed-copies.sh:36` guards
`.claude/skills/selftracked/SKILL.md` against
`internal/scaffold/templates/claude_skill.md` byte-for-byte
(`scripts/check-installed-copies.sh:205-217`), and the two already
disagree: installed `SKILL.md:70-74` carries five extra lines — the
exit-code caution — that the template lacks at line 70. `make
check-copies` is red today for that reason alone.

The prose this change deletes is asserted, by literal substring, in
`internal/scaffold/content_test.go`: rows for `INV-476` (line 191),
`#25` (line 192), ten `#45` rows (lines 211-220), and two segment checks
keyed on `**Tracked dump is the good side**` / `**Local database is the
good side**` (`internal/scaffold/content_test.go:340-359`) — all match
text only in the block being replaced. A second artifact, generated from
the template and compared byte-for-byte by `TestInitGolden`
(`internal/scaffold/scaffold_test.go:34-63`), is
`internal/scaffold/testdata/golden/.claude/skills/selftracked/SKILL.md`.

Those test edits are part of this delta, not a follow-up
(non-negotiables 1 and 2): a delta leaving a red suite for someone else
to repair satisfies neither. Edits 3-7 re-aim each deleted assertion at
the pointer text; Edit 8 records the golden's regeneration. The delta
touches code, so review tier is FULL, not MEDIUM.

## Inline delta

### Edit 1 — the divergence step becomes a pointer

Applies identically to both files (the block is currently byte-identical
between them): `.claude/skills/selftracked/SKILL.md:8-38` and
`internal/scaffold/templates/claude_skill.md:8-38`.

Before (31 lines, both files):

```
1. **`prime`.** Run `selftracked prime --json`. If it reports
   `dump_divergence: true`, **stop and reconcile first** — do not write
   over a diverged tracker. Which side is authoritative is a **decision,
   not a command**: divergence has two directions, they call for
   opposite and irreversible moves, and **the wrong branch is total loss
   in exactly one of them**. Decide before writing anything:
   - **The test.** `git log -1 --stat -- .selftracked/dump.sql` and `git
     status --short .selftracked/dump.sql` say whether the tracked dump
     moved because another commit arrived or because this working tree
     changed it; `prime` is read-only and safe while diverged, so it can
     also be asked what the database holds. The rule: **the good side is
     the one holding work that exists nowhere else.**
   - **Tracked dump is the good side** (a pull brought another machine's
     newer state, the local database is stale): `selftracked load
     --force` replaces the local database with the tracked dump (it
     prints what it discards first); re-apply any unsynced local writes
     through verbs, then re-prime.
   - **Local database is the good side** (the working-tree dump was
     clobbered by a checkout, a merge resolution or a hand edit, while
     the database holds writes that never reached git): discard nothing
     — `selftracked dump`, then `selftracked verify`. A `FAIL R1:
     STATE.md does not match the database (stale projection); run
     selftracked state` is part of the procedure, not a new failure: run
     the `state` its message names and verify again. Then the
     bookkeeping commit (`git add .selftracked/dump.sql STATE.md && git
     commit`), without which the divergence is unresolved on the git
     side.
   - **Both sides hold unique work**: the two-writer accident PROMPT.md
     names. Neither branch is safe — stop and reconcile deliberately.

   Plain `load` refuses when a database already exists.
```

After (4 lines, both files):

```
1. **`prime`.** Run `selftracked prime --json`. If it reports
   `dump_divergence: true`, stop — do not write over a diverged
   tracker. PROMPT.md's "Reconciling dump divergence" (§8.4) is the
   full procedure; this step defers to it rather than restating it.
```

### Edit 2 — the template gains the exit-code caution the installed copy already has

Applies only to `internal/scaffold/templates/claude_skill.md`, at the
point corresponding to installed `SKILL.md:69-75` — the template's step 4.
Edit 1 shifts every line after it in both files by the same amount, so the
anchor is the surrounding text below, not a line number.

Before (template only):

```
4. **Execute:** `story start` → do the work → commit with `#NN` and/or the
   epic slug in the message → `story done --commits … --gate …`.
5. **At epic end:** `epic close` (it runs the criteria, sweeps the stories,
```

After (template only — now identical to the installed copy's step 4):

```
4. **Execute:** `story start` → do the work → commit with `#NN` and/or the
   epic slug in the message → `story done --commits … --gate …`. Run the
   gate, read its exit code, and only then — in a separate command — run
   the verb that records it: a gate string recorded before the result is
   read is a claim in an append-only worklog, repairable only by a
   `--corrects` row.
5. **At epic end:** `epic close` (it runs the criteria, sweeps the stories,
```

The installed `SKILL.md` is not touched by Edit 2: it already carries this
text, and after Edit 1 the two files are byte-identical again, closing the
`check-installed-copies` drift.

### Edit 3 — content test: the two whole-file rows that name the deleted recovery

`internal/scaffold/content_test.go:191-192`, inside
`TestGeneratedContentAssertions`' `cases` table. Both rows assert text
Edit 1 deletes and are re-aimed at the pointer, keeping a guard rather
than losing one. (Line 193's `#25` row, the PROMPT.md statement of the
same recovery, is deliberately left alone — the only place `load
--force` stays pinned.) Lines are tab-indented.

Before:

```
		{"INV-476", "SKILL.md", "the loop's divergence stop-first", "stop and reconcile first"},
		{"#25", "SKILL.md", "reconcile names load --force", "`selftracked load --force` replaces the local"},
```

After:

```
		{"INV-476", "SKILL.md", "the loop's divergence stop-first", "`dump_divergence: true`, stop"},
		{"#25", "SKILL.md", "the skill defers the recovery to the contract", `PROMPT.md's "Reconciling dump divergence"`},
```

### Edit 4 — content test: the ten `#45` SKILL.md rows become three

`internal/scaffold/content_test.go:211-220`. Every one of the ten matches
a sentence that exists only in the deleted block. The narrower `#45`
obligation is asserted in full instead: the step stops before any write,
names the section it defers to, and says it is deferring (so a later
editor cannot read the four lines as an accidental omission). The ten
`#45` PROMPT.md rows above them (lines 201-210) are untouched — that is
where the two-direction recovery is now pinned.

Before:

```
		{"#45", "SKILL.md", "divergence is a decision, not a command", "decision,\n   not a command"},
		{"#45", "SKILL.md", "the wrong branch is total loss", "total loss\n     in exactly one of them"},
		{"#45", "SKILL.md", "the git test that selects the branch", "git log -1 --stat -- .selftracked/dump.sql"},
		{"#45", "SKILL.md", "the rule that selects a branch", "work that exists nowhere else"},
		{"#45", "SKILL.md", "the database-is-good branch exists", "Local database is the good side"},
		{"#45", "SKILL.md", "the database-side recovery", "`selftracked dump`, then `selftracked verify`"},
		{"#45", "SKILL.md", "the expected R1 line is stated", "run\n     selftracked state"},
		{"#45", "SKILL.md", "R1 red is part of the procedure", "part of the procedure, not a new failure"},
		{"#45", "SKILL.md", "the recovery ends in a bookkeeping commit", "without which the divergence is unresolved"},
		{"#45", "SKILL.md", "the two-writer case stops the loop", "Both sides hold unique work"},
```

After:

```
		// #45 on the skill is now a deferral, not a recipe: the ten rows
		// that pinned the paraphrase moved nowhere — the two-direction
		// recovery is pinned on PROMPT.md above, in its one home. What the
		// skill still owes is asserted here, and the segment check below
		// asserts that it owes nothing more.
		{"#45", "SKILL.md", "the step stops before any write", "do not write over a diverged tracker"},
		{
			"#45", "SKILL.md", "the deferral names the section it defers to",
			`PROMPT.md's "Reconciling dump divergence" (§8.4)`,
		},
		{"#45", "SKILL.md", "the deferral is stated, not left implicit", "defers to it rather than restating it"},
```

### Edit 5 — content test: the Execute step's gate caution gains rows

`internal/scaffold/content_test.go:224`, immediately after the `#19` row.
Edit 2 puts the caution into the template for the first time, so nothing
pins it today; `check-installed-copies` compares the two copies to each
other, not to a requirement, so it would stay green if the five lines were
dropped again. The caution has no inventory row and no task of its own, so
the rows are keyed by the commit that authored the text.

Before:

```
		{"#19", "SKILL.md", "explicit staging for the bookkeeping commit", "git add .selftracked/dump.sql STATE.md"},
```

After:

```
		{"#19", "SKILL.md", "explicit staging for the bookkeeping commit", "git add .selftracked/dump.sql STATE.md"},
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
```

### Edit 6 — content test: the two SKILL.md branch-segment checks are removed

`internal/scaffold/content_test.go:340-359`, the last two entries of the
`#45` branch-segment loop, anchored on `**Tracked dump is the good
side**` / `**Local database is the good side**`, labels Edit 1 deletes;
`segment` fails a label it cannot find, so these can't be re-aimed in
place. Their guard has no subject left in the skill; PROMPT.md's half
(lines 320-339) is untouched, and Edit 7 replaces them with the stronger
property that no recovery text stands in the step at all. Delete the
twenty lines:

```
		{
			doc: "SKILL.md", label: "**Tracked dump is the good side**",
			next: "**Local database is the good side**",
			must: []string{"selftracked load --force"},
			mustNot: []string{
				"selftracked dump", "selftracked verify",
				"selftracked state", "git add .selftracked/dump.sql STATE.md",
			},
		},
		{
			doc: "SKILL.md", label: "**Local database is the good side**",
			next: "**Both sides hold unique work**",
			must: []string{
				"discard nothing",
				"`selftracked dump`, then `selftracked verify`",
				"run selftracked state",
				`git add .selftracked/dump.sql STATE.md && git commit`,
			},
			mustNot: []string{"load --force"},
		},
```

### Edit 7 — content test: a segment check that the step carries no recovery

Added to the named section loop (the one whose blocks carry a `name` and
support `confined`), immediately after the `#51 the skill meets the class
and points home` block that ends at
`internal/scaffold/content_test.go:524` and before the loop's closing
`	} {` at line 525. That block is the precedent this one follows: the
same shape of obligation — the skill names the situation, sends the reader
to PROMPT.md, and carries no second copy of the procedure.

The two anchors were checked for the uniqueness `segment` demands: in the
whitespace-normalised generated skill, `1. **`prime`.**` occurs once and
`2. **Backlog refinement**` occurs once, before and after Edit 1 alike.

Before (context — the block that ends at line 524, unchanged, followed by
the loop's closing line):

```
			mustNot: []string{
				"worklog add SLUG --story V-N", "--corrects N",
				"edit --detach", "story dissolve",
			},
		},
	} {
```

After (one block inserted; the surrounding lines are unchanged):

```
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
				`PROMPT.md's "Reconciling dump divergence"`,
			},
			// One statement, one place. The paraphrase this replaced was a
			// second copy of PROMPT.md's recovery, and a second copy is
			// what drifts: the branch labels, the two opposite commands and
			// the R1 repair belong to the working contract. A `mustNot` on
			// each of them is the assertion that matches the claim — the
			// step may stop the loop and point, and may not instruct.
			mustNot: []string{
				"the good side", "load --force",
				"selftracked dump", "selftracked verify",
				"selftracked state", "git add .selftracked/dump.sql STATE.md",
			},
		},
	} {
```

### Edit 8 — the golden copy of the generated skill

`internal/scaffold/testdata/golden/.claude/skills/selftracked/SKILL.md`
is the only golden file this change touches (no other golden is produced
from `claude_skill.md`). It is regenerated by `go test ./internal/scaffold -run
TestInitGolden -update-golden`, never hand-edited
(`internal/scaffold/scaffold_test.go:31-33`); the diff is the same
31-to-4-line replacement as Edit 1 plus the five caution lines of Edit 2,
and nothing else — 96 lines before, 73 after (96 − 31 + 4 + 4: Edit 2
replaces one line with five).

## Status

accepted; applied: yes (2026-09-05); object class: skill text plus scaffold tests
(code) — review tier FULL under `.claude/critic-lenses.md` §0; round held
2026-09-08 in one sitting with the other S5 amendments of epic
process-review; outcome `docs/research/2026-09-08-r1-critic-round-outcome.md`

Tests and gates to re-run after applying every edit above:

- `go test ./internal/scaffold/... -run TestInitGolden -update-golden`,
  then re-review the regenerated
  `internal/scaffold/testdata/golden/.claude/skills/selftracked/SKILL.md`
  (Edit 8).
- `go test ./internal/scaffold/...` in full, specifically
  `TestGeneratedContentAssertions` — green only with Edits 3-7 applied
  alongside Edits 1 and 2.
- `make check-copies` (`scripts/check-installed-copies-fixture.sh` then
  `scripts/check-installed-copies.sh`) — should turn green on the
  `SKILL.md`/`claude_skill.md` pair once both text edits land.
- `make gates` before the applying commit is signed off, since the delta
  now touches code.

## Ratification

Owner ruling, 2026-09-05, recorded by meaning: "Card 11 accepted
partially — the generated lower layers are not trimmed; one short
amendment replaces the restated lines in the skill with a reference to
the working-contract section; one rule, one home." The drift of the
installed copy from its template (five caution lines added 2026-09-04
without a proposal) is folded in. Tracker: task #275, story
`epic:process-review/S5`.
