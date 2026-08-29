# Change: each `edit` branch refuses the flags it does not read

Target: `docs/v0-spec.md` §6.2's `edit` row (`docs/v0-spec.md:2148`, the
single table line inside the verb catalog whose header is at `:2068`), which
gains **one clause**. Revision bump: **the next free number at application
time** (the status line reads revision 3.114 at drafting,
`docs/v0-spec.md:13`).

Riders at application time: `docs/v0-test-design.md` (**revision next**) —
**one new row** in §3.1 (`docs/v0-test-design.md:1131`) pinning the existing
regression plus the one subtest this amendment adds to it, and §13's counts
(`:4061`) recomputed by `scripts/check-test-design.py`, **never by hand**;
`docs/v0-entity-state-reference.md` (**revision next**; revision 38 at
drafting, `docs/v0-entity-state-reference.md:3`) — the `SS-60` row
(`:4144`), which is this exact silence, marked answered, and the two
preamble sentences that assert the flag set is *not* split per entity type
(`:1795` in §5.3.2, `:2164` in §5.5.2).

**No production code change, no schema change, no schema-version bump, no
new verb, no new flag, no new refusal token, no change to any `--json`
document.** The one file this amendment changes beyond the spec/reference
documents is `test/surface/surface_test.go`, gaining the one subtest
`task-branch-refuses-story-and-epic-flags` on the existing
`seedEpicWithStory` fixture (see "Test obligations"). The behaviour this
amendment states has been live since task **#162** (commit `b0f5a7b`) and
its regression is green at drafting; the spec is what is catching up.

Status: **proposed** · task **#189** ("Section 6.2 does not state `edit`'s
cross-domain refusal contract", `OPEN` at drafting — `selftracked show
'#189' --json`, quoted in the evidence anchor), filed by task #89's triage ·
named in advance by the ruling on task **#140**, whose note ends "SS-60's
eventual ratification states the per-form domains" (`selftracked show '#140'
--json`, quoted in the evidence anchor) · review tier FULL (plan §5, D-EP7 —
mandatory for anything touching the spec).

Every line citation in this document is a **drafting-time** one, measured
2026-08-29 against commit `1cf12d3`. One caveat the applier must carry:
`docs/v0-test-design.md` carried an **uncommitted modification** throughout
this drafting (`git status --porcelain docs/` → ` M docs/v0-test-design.md`;
the diff is task #178's revision-59→60 landing, `TC-TLINK-01` retyped, no id
added), so that file's line numbers moved under this drafting and are cited
here **by case id, with line numbers only where re-derived last**. Every
number in this proposal is to be re-derived before it is applied.

## Why

### The behaviour is live, load-bearing, and stated nowhere

`edit` declares every field flag of every reference kind on one FlagSet, so
the dispatcher has no per-kind view and each branch owns the screening of the
flags it does not read — the code says so itself
(`internal/verb/tasks.go:1540-1542`). The screening is one helper:

- `crossDomain` (`internal/verb/tasks.go:1554-1558`) — a kind name, the
  branch's **foreign** flag set, and whether the invocation supplied any of
  them.
- `refuseCrossDomain` (`:1560-1568`) — "the ONE refusal all three branches
  give": `refuse("usage", "%s do not apply to %s", strings.Join(c.flags,
  "/"), c.kind)`.
- Three flag sets: `crossDomainForTask` (`:1572-1578`) — kind `a task`,
  foreign flags `--goal/--dod/--consumes/--produces`;
  `crossDomainForStory` (`:1580-1586`) — kind `a story`, foreign flags
  `--goal/--note/--epic/--detach`; `crossDomainForEpic` (`:1588-1595`) —
  kind `an epic`, foreign flags
  `--title/--note/--dod/--consumes/--produces/--epic/--detach`.
- Three call sites, one per branch, each ahead of that branch's own presence
  check and ahead of every write: `editTaskBranch` (`:1598`, its first
  statement), `runEdit`'s inline epic arm (`:1488`, ahead of the `--goal`
  presence check at `:1497` and `editEpicGoal`), and `editStoryFields`
  (`:1656`, its first statement).

The complement of each foreign set is that kind's accepted set: a **task**
reference takes `--title`/`--note`/`--epic`/`--detach`; a **story**
reference takes `--title`/`--dod`/`--consumes`/`--produces`; an **epic**
reference takes `--goal` alone. Two further reference forms carry no flag
domain at all and refuse every invocation: `ref.Artifact`
(`internal/verb/tasks.go:1503-1504`, "artifacts have no editable fields; move
the file and re-link, or archive it") and the dispatcher's fallthrough
(`:1506`, "uneditable reference").

§6.2's `edit` row (`docs/v0-spec.md:2148`) states the **generic** signature —
`edit <ref> [--title] [--goal] [--note] [--dod] [--consumes] [--produces]
[--epic SLUG|--detach]`, every flag on one line, no per-kind split — and
three amendments' worth of behaviour: flag presence and `no-change`
(`edit-flag-presence-and-no-change-are-stated`), the `--detach` exemption,
and `--title` on a story reference (`story-titles-are-editable`). It says
nothing about a flag from one kind's subset given against another kind's
reference. Grepped whole at drafting: the row contains no "cross-domain", no
"do not apply", and no foreign-flag language of any spelling.

The code's own doc comment names the section that should carry it and does
not: "editFields carries every edit flag; each ref kind consumes its own
subset and refuses the others' (§6.2 — fields and re-homing, never
statuses)" (`internal/verb/tasks.go:1471-1473`).

### The narrow case travelled the flow; the general one did not

`story-titles-are-editable` is the same row, the same silence and the
narrower half of the same defect: `--title` on a story reference was
"accepted and silently dropped", and that proposal's own text names the
cause — "§6.2's `edit` signature is generic … and states which kinds an edit
applies to nowhere except through the flag names. The code read that silence
as `--title` is a task flag"
(`openspec/changes/story-titles-are-editable/proposal.md`, §Proposal). It
fixed one flag on one branch through the amendment flow. The remaining seven
flags on two branches were fixed **outside** it, inside a bundled hardening
commit: `b0f5a7b hardening S7, B6-L7B (#108 #98 #162 #125): --json succeeds
everywhere, ten warts, cross-domain refusals; the manifest is EMPTY` (`git
log --oneline --grep '#162'`). The code comment records the same split — the
silent-drop defect "the amendment `story-titles-are-editable` removed for
`--title` alone, still standing for seven flags on two branches"
(`internal/verb/tasks.go:1546-1547`).

### The entity reference has been holding the question open

`SS-60` (`docs/v0-entity-state-reference.md:4144`) is this silence, filed:
"The `edit` flag domains per reference form. §6.2 prints **one** flat `edit`
row for every reference form … but which flags apply to which form — and
what becomes of an inapplicable flag that is supplied anyway (refused,
silently ignored, or applied) — is stated nowhere". Its second half is
exactly what `refuseCrossDomain` answers, and its first half is the
complement of the three foreign sets. The owner's ruling on task #140 — the
`SS-60` slice that produced `story-titles-are-editable` — ends by naming
this amendment as the thing that closes it: "SS-60's eventual ratification
states the per-form domains".

### Why no new token is needed

The refusal carries `usage` at exit 1 from a verb body. §6.1 already licenses
exactly that: "a verb-body refusal exits **1** whatever JSON `code` token it
carries, and the token `usage` on such a refusal names the caller's mistake,
not the exit class (amendment `usage-names-a-code-not-an-exit-class`)"
(`docs/v0-spec.md:1927-1929`). The new clause **cites** that sentence; it
does not restate it, and §6.1 is not touched.

## What changes

### 1. `docs/v0-spec.md` §6.2 — one clause in the `edit` row

The row (`:2148`) gains one clause after its `--title`-on-a-story sentence.
Drafted wording, for the applier to place verbatim unless the owner rewords
it:

> **Each reference kind reads only its own flags** (amendment
> `each-edit-branch-refuses-the-flags-it-does-not-read`): a **task**
> reference takes `--title`/`--note`/`--epic`/`--detach`, a **story**
> reference `--title`/`--dod`/`--consumes`/`--produces`, and an **epic**
> reference `--goal` alone. A flag belonging to another kind is refused
> **before any write** — a verb-body refusal, `usage`, exit 1 (§6.1) — and
> the message names that kind's whole foreign set rather than the one flag
> supplied, in the form `--goal/--dod/--consumes/--produces do not apply to
> a task`, because the caller's next command is written against the flags
> the kind does take. An artifact reference, and any other reference form,
> carries no flag domain and refuses every `edit` outright. This states
> behaviour that landed under task #162; before it, only the task branch
> screened, and a story or epic `edit` applied its own flags and dropped the
> rest without a word.

Three properties the wording is carrying deliberately, each measured rather
than assumed:

- **The three sets are the code's, verbatim** — the accepted sets above are
  the complements of `crossDomainForTask`/`ForStory`/`ForEpic`
  (`internal/verb/tasks.go:1572-1595`).
- **"Before any write", not "before any screen."** `f.validate()` runs ahead
  of the switch (`internal/verb/tasks.go:1481`), so §8.1's control-character
  gate and #163's blank-overwrite gate can speak first; what the clause
  contracts is that no row is written and no event appended before the
  cross-domain refusal (`:1488`, `:1598`, `:1656`).
- **The message shape is contracted, the whole-set rule with it.** The code
  states its reason (`:1549-1553`); the clause states it because a message
  that shrank to the supplied flag would satisfy a naive reading of the
  refusal while teaching the caller nothing.

### 2. `docs/v0-test-design.md` — one new row

One row is ADDED and none is edited or removed. Placement: §3.1 `TC-EPIC`
(`docs/v0-test-design.md:1131`), the family whose reference-§5.1.2 row
"`edit` of the epic's goal or a story's fields" (`TC-EPIC-105`–
`TC-EPIC-110`) already covers **both** doors this regression drives, and
where `edit`'s other refusals sit. Id: the next free number in that family,
`TC-EPIC-178` at drafting (`TC-EPIC-177` is the highest present — `grep -o
'TC-EPIC-[0-9]*' | sort -t- -k3 -n | uniq | tail`); the applier re-derives
it, the file being under concurrent edit.

Drafted row, `| id | target | class | vehicle | case | cites |`:

> `TC-EPIC-178` | `E-EPIC / edit's flag domains per reference form` |
> `contract` | `cli` | epic with a story and a task → `edit epic:SLUG/SID
> --dod D` beside each of `--goal`/`--note`/`--epic`/`--detach`, `edit
> epic:SLUG --goal G` beside each of
> `--title`/`--note`/`--dod`/`--consumes`/`--produces`/`--epic`/`--detach`,
> and the task ref given each of `--goal`/`--dod`/`--consumes`/`--produces`
> in turn → every call `{"code":"usage"}`, exit 1, the message naming the
> kind's whole foreign set (`do not apply to a story` / `do not apply to an
> epic` / `do not apply to a task`) and **no field rewritten on any row**:
> the screening lands ahead of the write, so a case asserting only the exit
> code would go green against a branch that refused after applying its own
> flags | `spec:§6.1`, `spec:§6.2`, `#162`, `#189` |

Vehicle and case text are drawn from the existing regression it pins,
`TestEditRefusesCrossDomainFlags`
(`test/surface/surface_test.go:601-643`), fixture `seedEpicWithStory`
(`:37-49`), extended by this amendment's own subtest
`task-branch-refuses-story-and-epic-flags` (see "Test obligations" below).
The row is class `contract`, not `regression`: §10's population
is closed by construction — "one case per adjudicated defect task, none
omitted … the tasks the two phase-2 divergence audits filed"
(`docs/v0-test-design.md:3876-3890`) — and #189 is not of that population,
so `TC-REG` is not its home.

### 3. `docs/v0-entity-state-reference.md` — no new row, three edits

- **`SS-60` (`:4144`) is marked answered**, in this document's own recorded
  form for a silence a landed amendment closes (the form `SS-61` and `SS-62`
  carry, `:4145-4146`): *Withdrawn — answered: §6.2 (rev next, amendment
  `each-edit-branch-refuses-the-flags-it-does-not-read`, task #189)* —
  followed by the three accepted sets, the refusal (`usage`, exit 1, before
  any write) and the whole-foreign-set message rule; then "The id is kept
  for numbering stability; nothing cites it as live." Nothing does: `SS-60`
  is referenced only by the two range mentions `SS-60`–`SS-66`
  (`docs/v0-entity-state-reference.md:62`,
  `docs/v0-test-design.md:4053`), neither of which is a live citation.
- **§5.3.2's preamble sentence (`:1795`)** — "§6.2 states **one** `edit` row
  for every reference form and does not split its flag set per entity type"
  — gains the qualifier that it now does, and the sentence's own reading of
  the story set as the story-column flags stops being this document's
  unsupported inference and becomes the spec's statement.
- **§5.5.2's preamble sentence (`:2164`)** — "which flags name a column a
  *task* declares is not enumerated per entity type" — gains the same
  qualifier for the task set.

No row is added and no table cell is invented: all three edits sit on text
that already describes `edit`'s flag set, which is the condition under which
this document is touched at all.

## Test obligations

Counts in §13 (`docs/v0-test-design.md:4061`) are recomputed by `python3
scripts/check-test-design.py --manifest test/expected-fail.txt`, **never by
hand**.

1. **The existing regression stays green and gains a third subtest.**
   `TestEditRefusesCrossDomainFlags` (`test/surface/surface_test.go:601-643`)
   is the behaviour's proof; its two present subtests are unmodified by this
   amendment, and it gains one more:
   `task-branch-refuses-story-and-epic-flags`, on the existing
   `seedEpicWithStory` fixture (`:37-49`) plus one task ref created for it —
   given each of `--goal`, `--dod`, `--consumes`, `--produces` in turn, every
   call refuses `usage`, exit 1, the message naming the whole foreign set
   (`--goal/--dod/--consumes/--produces do not apply to a task`), and writes
   no event row. Measured at drafting, before the subtest is added: `go test
   ./test/surface/... -run TestEditRefusesCrossDomainFlags -count=1` → `ok
   github.com/Spoloborota/selftracked/test/surface 0.492s`, exit 0.
2. **The new `TC-EPIC-178` row lands**, widened to all three reference
   domains (task, story, epic), and is **not** added to
   `test/expected-fail.txt`: the test it pins is already green, so a row
   expected to fail would be false.
3. **`scripts/check-test-design.py` exits 0** with §13's totals recomputed by
   it. Measured at drafting against the current tree: exit 0.
4. **`make gates` exits 0**, `check-test-design` and `check-doc-links`
   included.

One subtest is written, against the existing fixture and no production
code. No coverage gap is left.

## What this change does NOT do

- **No production code change.** `refuseCrossDomain` and the three
  `crossDomainFor*` sets are unmodified; this amendment documents what they
  already do. The one file it touches beyond the spec/reference documents is
  `test/surface/surface_test.go`, and only to add the
  `task-branch-refuses-story-and-epic-flags` subtest (see "Test
  obligations").
- **No new refusal token and no §6.1 edit.** The clause cites §6.1's
  existing verb-body-`usage` sentence (`docs/v0-spec.md:1927-1929`) rather
  than restating it, and §6.1's own convention is to keep per-verb wording
  in the §6.2 row.
- **It does not check the non-spec surfaces.** Whether `PROMPT.md`, the
  README or the generated CLI help also state `edit`'s flag set and would
  need the same clause was **not checked** at any stage of this task —
  neither by the context pass nor by this drafting. That is *unverified*,
  not *fine*: an applier who wants them in scope must grep them first.
- **It does not settle the story branch's `no-change` question.**
  `story-titles-are-editable` left open whether that branch acquires the
  task branch's `no-change` refusal; screening a foreign flag and comparing
  a supplied value against the stored one are different gates, and this
  amendment touches only the first.
- **It does not touch §6.4's terminal guard.** A cross-domain refusal and a
  terminal-epic refusal are different doors; nothing here changes which
  fires first or what either says.
- **It creates and closes no tracker row.** The drafting made no write to
  `.selftracked/`.

## Consequences accepted

1. **The `edit` row grows a fourth layered clause.** It already carries
   three amendments' sentences; a reader now meets four in one table cell.
   The alternative — a per-kind signature split — is a larger rewrite of a
   catalog whose one-row-per-verb shape is the convention §6.1 states, and
   this ruling does not open it.
2. **The three flag sets are now stated in two places** — the spec row and
   the code. A flag added to any kind's domain must land in both, and a
   divergence between them becomes a spec defect rather than an
   undocumented behaviour. That is the trade the amendment is buying.
3. **The message shape becomes contractual.** Rewording `%s do not apply to
   %s`, or shrinking the printed set to the flag supplied, becomes an
   amendment rather than a code change.
4. **`TC-EPIC-178` sits in the epic family though half its assertion drives
   a story reference.** The family's own §5.1.2 row already spans both
   ("`edit` of the epic's goal or a story's fields"), and splitting one
   contract across two families is what §10's preamble warns against for
   `#163` — "a whitespace contract split across five sections is one a
   reader finds by luck" (`docs/v0-test-design.md:3898-3899`).
5. **`SS-60` closes on a spec statement backed by coverage on all three
   domains.** The task branch's refusal is asserted by the new
   `task-branch-refuses-story-and-epic-flags` subtest, alongside the story
   and epic branches the regression already drove; no third of the clause
   rests on code-reading alone.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one. Each
carries this proposal's recommendation.

1. **The test-design family.** Recommended: **§3.1 `TC-EPIC`**, id
   `TC-EPIC-178`. Alternative considered: §3.3's family D, "the reference
   §5.3.2, status-preserving `edit`", where `TC-STORY-83`/`TC-STORY-84`
   already pin story `edit` successes — declined because the epic-branch
   half of the assertion has no home there, and the row would have to be
   split. `TC-REG` is excluded outright by §10's closed derivation rule, not
   by preference.
2. **The exact clause wording.** Recommended: the block in "What changes"
   §1, verbatim. Its three load-bearing parts — the accepted sets, "before
   any write", and the whole-foreign-set message rule — are the content; the
   prose around them is drafting.
3. **Whether the clause names the landing commit.** Recommended: **no** —
   name task #162, as the row's other clauses name their amendments, and
   leave the sha to this proposal. A commit sha in the spec goes stale the
   moment history is rewritten.
4. **Whether `SS-60` is marked withdrawn-answered or kept live with a
   partial answer.** Recommended: **withdrawn-answered**, both halves — the
   accepted sets are the complements of the foreign sets, so stating one
   states the other. Alternative: keep it live for the first half on the
   ground that the row states refusals rather than acceptances.
5. **Whether the two entity-reference preamble sentences are edited at all,
   or only `SS-60`.** Recommended: **both**, one qualifier each — after this
   amendment those two sentences assert something the spec no longer does,
   and a reference that contradicts the spec is worse than one that is
   merely thin. Alternative: `SS-60` alone, leaving the preambles for the
   next pass over that document.
6. **Whether `TC-EPIC-178` asserts the no-write half.** Recommended:
   **yes**, as drafted — the regression (all three subtests, including the
   new task-branch one) asserts exit code and message only, and the design
   row is where the stronger no-write contract is recorded even while the
   test that satisfies it is the weaker one.

## Evidence anchor

Measured 2026-08-29 against commit `1cf12d3` (`git rev-parse --short HEAD`),
`docs/v0-test-design.md` carrying an uncommitted #178 modification this
drafting neither made nor touched (`git status --porcelain docs/` → ` M
docs/v0-test-design.md`).

1. **The task.** `selftracked show '#189' --json` →
   `{"artifacts":[],"epic":"","note":"The refusal landed under #162 (each
   edit branch refuses the flags it does not read, usage, before any write;
   regression TestEditRefusesCrossDomainFlags) is live load-bearing
   behaviour that the spec's edit row never states, while the strictly
   narrower title-on-a-story case did travel the amendment flow
   (story-titles-are-editable). One clause in the edit row, amendment flow.
   Found by #89's triage.","parked":"","ref":"#189","status":"OPEN",
   "title":"Section 6.2 does not state edit's cross-domain refusal
   contract"}`.
2. **The forward reference.** `selftracked show '#140' --json` →
   `"status":"DONE"`, note ending "the code fix rides #95 in B6 (extend
   editStory to title with old->new logging); SS-60's eventual ratification
   states the per-form domains."
3. **The code.** `internal/verb/tasks.go` read directly: `crossDomain`
   `:1554-1558`; `refuseCrossDomain` `:1560-1568`; `crossDomainForTask`
   `:1572-1578`; `crossDomainForStory` `:1580-1586`; `crossDomainForEpic`
   `:1588-1595`; call sites `:1488` (epic), `:1598` (task), `:1656` (story);
   dispatcher `runEdit` `:1480-1506` including the artifact refusal `:1503`
   and the fallthrough `:1506`; `editFields`'s §6.2-citing doc comment
   `:1471-1473`; the whole-foreign-set rationale `:1549-1553`.
4. **The spec.** `docs/v0-spec.md:13` → `Status: **DRAFT, revision 3.114 —
   for owner review.**`; §6.1 header `:1870`, §6.2 header `:2068`; the
   `edit` row `:2148` (`grep -n '^| \`edit\` |'`), read whole — no
   cross-domain language of any spelling; §6.1's licensing sentence
   `:1927-1929`.
5. **The test.** `grep -n 'TestEditRefusesCrossDomainFlags'
   test/surface/surface_test.go` → `:601` (doc comment), `:606` (the
   function); body read `:598-643`, two subtests; fixture
   `seedEpicWithStory` `:37-49`.
6. **The regression, run.** `go test ./test/surface/... -run
   TestEditRefusesCrossDomainFlags -count=1` → `ok
   github.com/Spoloborota/selftracked/test/surface 0.492s`, exit 0.
7. **The gate script, run.** `python3 scripts/check-test-design.py
   --manifest test/expected-fail.txt` → exit 0. Both files present (`ls -1
   scripts/check-test-design.py test/expected-fail.txt`).
8. **The test design.** `docs/v0-test-design.md:3` → `Revision 60,
   2026-08-29.` in the working tree (revision 59 at `1cf12d3`); §3.1 header
   `:1131`; `TC-EPIC-105` `:1286`, `TC-EPIC-110` `:1291`, `TC-EPIC-177`
   `:1337` (highest in the family); `TC-STORY-83`/`84` `:1631-1632`; §10's
   derivation rule `:3876-3896`; §13 header `:4061`. `grep -c 'TC-EDIT'` →
   zero matches; `grep 'cross-domain'` → zero matches in this file and in
   `docs/v0-entity-state-reference.md`.
9. **The entity reference.** `docs/v0-entity-state-reference.md:3` →
   `Revision 38, 2026-08-29.`; `SS-60` `:4144`, read whole; the two preamble
   sentences `:1795` (§5.3.2, header `:1789`) and `:2164` (§5.5.2, header
   `:2152`); `SS-60`'s only other mentions `:62` and
   `docs/v0-test-design.md:4053`, both range labels.
10. **The landing.** `git log --oneline --grep '#162'` → `b0f5a7b hardening
    S7, B6-L7B (#108 #98 #162 #125): --json succeeds everywhere, ten warts,
    cross-domain refusals; the manifest is EMPTY`.
11. **The precedent.** `openspec/changes/story-titles-are-editable/
    proposal.md` read whole; `openspec/changes/` listed — 123 entries besides
    this one (`ls -1 openspec/changes | wc -l`), no name colliding with this
    one (`ls openspec/changes/ | grep -i '^each\|edit'` →
    `edit-flag-presence-and-no-change-are-stated`,
    `story-titles-are-editable`).

Two corrections this drafting owes the record, both re-derived above: the
`edit` row is at `docs/v0-spec.md:2148`, not at the line an earlier triage
report cited; and `TestEditRefusesCrossDomainFlags` exercises two branches,
not three.

## Verification

1. `go test ./test/surface/... -run TestEditRefusesCrossDomainFlags
   -count=1` — exit 0, the regression carrying its third subtest,
   `task-branch-refuses-story-and-epic-flags`.
2. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, §13's counts recomputed by it and never by hand.
3. `make gates` — exit 0, `check-test-design` and `check-doc-links`
   included.
4. The three accepted flag sets in the landed clause read back against
   `crossDomainForTask`/`ForStory`/`ForEpic` by an actor other than the
   applier, complement by complement, before signing — nothing gates a
   prose set against a code set.
5. `go test ./internal/... ./test/...` — green, no collateral.

## Application addendum (2026-08-29)

Proposal `94e846f`; applying commit `616737f` — 4 files, 119 insertions, 14
deletions (`git show 616737f --stat`): `docs/v0-spec.md`,
`docs/v0-test-design.md`, `docs/v0-entity-state-reference.md`,
`test/surface/surface_test.go`. Bookkeeping `5686b5f` (#189 DONE,
"independently verified").

**Landed shape.** Spec revision 3.115 (`docs/v0-spec.md:13`), §6.2's `edit`
row gains the "Each reference kind reads only its own flags" clause
verbatim as drafted (`docs/v0-spec.md:2168`, the sentence beginning "Each
reference kind reads only its own flags"). Test-design revision 61
(`docs/v0-test-design.md:3`), `TC-EPIC-178` present
(`docs/v0-test-design.md:1357`), the three-domain row as drafted.
Entity-reference revision 39 (`docs/v0-entity-state-reference.md:3`),
`SS-60` marked "Withdrawn — answered"
(`docs/v0-entity-state-reference.md:671`). Subtest
`task-branch-refuses-story-and-epic-flags` added
(`test/surface/surface_test.go:650`).

**Deviations from the proposal as drafted:** none — the four changed files
match "What changes" §§1-3 and "Test obligations" item 1 exactly; no
production code touched, consistent with the "No production code change"
commitment.

**Verification evidence.** `go test ./test/surface/... -run
TestEditRefusesCrossDomainFlags -count=1` (re-run now) → `ok
github.com/Spoloborota/selftracked/test/surface 0.497s`, exit 0.
`python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
(re-run now) → `OK: 1776 cases, 28 prefixes`, exit 0. `make gates` exit 0
is the independent verifier's result, recorded in bookkeeping commit
`5686b5f` ("independently verified"); not re-run in this addendum pass.

**Residue.** The proposal's own "not checked" surfaces — `PROMPT.md`, the
README, and the generated CLI help for the same per-kind flag statement —
remain unverified, as the proposal disclosed under "What this change does
NOT do".
