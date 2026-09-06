# Change: the loop picks the story `prime` names

Target: `docs/v0-spec.md` §11.1 (the `prime` JSON contract and the digest it
describes) and §11.3 (the working loop's pick step). Revision bump: the
**next free number at application time** — 3.115 is current at drafting
(`docs/v0-spec.md:13`, "Status: **DRAFT, revision 3.115 — for owner
review.**"). Concurrent amendments touch the same document, so the applier
assigns the number rather than this proposal.

Code at application time:

- `internal/verb/prime.go` — `activeEpic` (`:65-70`) and `epicStories`
  (`:81-87`), the two structs the contract slot lands on; `epicStoryTally`
  (`:254`), the per-epic builder; the `EpicsActive` append site (`:241-246`);
  `printPrimeDigest`'s per-epic line (`:613-616`).
- `internal/rules/stories.go` — `StoryToOffer` (`:159-191`), **consumed, not
  redefined**. It gains a caller and not one line of change.
- `internal/state/state.go` — `renderActiveEpics` (`:55-99`), for the
  implementation-only half described first below.
- `internal/scaffold/templates/claude_skill.md:43-45` and its two byte-identical
  copies.

Riders at application time: `docs/v0-test-design.md` (**rev 62** at drafting,
`:3`) gains the `TC-STORY` rows below and takes **revision next**;
`docs/v0-entity-state-reference.md` (**rev 39** at drafting, `:3`) gains the
sentences below and takes **revision next**. §13's counts in the test design
are recomputed by `scripts/check-test-design.py`, **never by hand**
(`Makefile:144-147`).

**No schema change, no schema-version bump, no dump migrates, no new verb,
no new flag, no new query on the epic path** — `StoryToOffer` already
exists, is already exercised by `worklog add`
(`internal/verb/worklog.go:238`, `:266`), and issues one `LIMIT 1` statement
per epic. **No refusal changes, no exit code changes, no rule changes**:
`internal/rules/` and `internal/verify/` are untouched.

Status: **proposed**, and this amendment applies a decision already taken.
Task **#87** ("Session start does not name the next story, so a fresh agent
picks the wrong work"), raised 2026-07-26, status OPEN, carries the owner's
ruling of 2026-08-13 in its note, read through `selftracked show '#87'
--json` and `selftracked log '#87'` (event `795`, the note edit): "(B) now -
STATE.md's story tally gains planned (implementation-only; the tally is not
spec-pinned; one SQL branch + format string); then (C)+(D) as one ratified
amendment pair: stories.next {id,status} from rules.StoryToOffer per ACTIVE
epic (section 11.1; id+status only - a title would be a third naming field)
rendered in the digest too, and the loop's pick step consults epics_active
before ready (section 11.3 + two template copies). C and D travel together
or not at all." (C) and (D) are that pair; nothing in the ruling is
re-opened here. Review tier **FULL** (plan §5, D-EP7), the spec being
touched. **Not yet applied**; the application addendum at the end is
reserved.

Drafting-time state of the tree, measured rather than assumed — and it moved
repeatedly under this pass, which is itself part of the evidence. `git
status --porcelain` was read six times while this document was written, with
concurrent waves of the same pile landing throughout: a modified test design;
an untracked sibling proposal; seven modified paths carrying `PROMPT.md` and
its two copies; four carrying all three specification documents; then
`internal/verb/prime.go` and `internal/verb/prime_test.go` under task
**#181**. Three commits landed during the drafting — `b2d7611` (#184),
`52677e8` (#189) and `ee470fe` (#181).

**Every citation in this document was re-derived after the last of those**,
and many had moved: `docs/v0-spec.md` by twenty lines throughout, the test
design twice, `printPrimeDigest` by fifteen. The final reading — `HEAD`
`ee470fe`, working tree clean but for this proposal's own untracked
directory — is what every line number here is measured against, with
`docs/v0-spec.md` at revision **3.115** (`:13`), `docs/v0-test-design.md` at
**62** (`:3`) and `docs/v0-entity-state-reference.md` at **39** (`:3`).
Every claim about `PROMPT.md` and about the three skill copies was
re-derived in the same pass and is unchanged: zero `pick`/`Pick` hits across
all three `PROMPT.md` copies, `## The working loop` still at `:45` in the
installed file and its template, both `diff`s on the skill copies still exit
0, and step 3 still at `claude_skill.md:43`.

Concurrent amendments remain in flight, and this pass is direct evidence
that they move line numbers under a drafter within minutes. **The applier
re-derives every citation in all three specification documents and in every
code file at application time regardless** — no line number here is a claim
about the tree at landing.

## Why

### The contract names the epic and hides the story

`prime` is what a fresh agent reads at session start — the SessionStart hook
injects `prime --json` (§11.1). For each ACTIVE epic it publishes four
fields (`internal/verb/prime.go:65-70`): `slug`, `goal`, a story tally, and
`criteria_unmet`. The tally publishes *how many* stories sit in each status
and *which* are READY or BLOCKED (`epicStories`, `:81-87`). It never
publishes **which one the agent should work on**, although the tracker
already computes exactly that, in one place, for a different caller.

`rules.StoryToOffer` (`internal/rules/stories.go:159`) returns the ONE story
of an epic that should be offered as the home for new work, and whether one
exists at all. Its selection is a **correctness property, not a
preference** — its own header says so (`:144-151`): it sorts by
`NonTerminalStoryStatuses()`' order (`:85-86`, `IN-PROGRESS, READY, BLOCKED,
PLANNED`), because "The WIP index admits one IN-PROGRESS story per epic, so
offering a PLANNED story while a different story holds the slot would advise
a `story start` guaranteed to refuse" (`:146-148`). Ties break by the
numeric part of the id and then the raw id, so the answer is total and
deterministic.

Today that answer reaches exactly two call sites — `worklog add`'s two
refusal paths (`internal/verb/worklog.go:238`, `:266`) — and never reaches
the channel every session begins with.

### What the reader is told instead, measured

Built from this working tree and run on a throwaway tracker in a scratch
directory outside this repository (full transcript in the evidence anchor).
One ACTIVE epic, story `S1` IN-PROGRESS, story `S2` READY:

    {"instance":"…","epics_active":[{"slug":"demo-epic",
      "goal":"demo goal for the pick step",
      "stories":{"done":0,"in_progress":1,"planned":0,"ready":["S2"],
                 "blocked":[]},"criteria_unmet":0}],
     …,"ready":[],…,
     "sprint_goals":[{"epic":"demo-epic","story":"S1",
                      "title":"the first story"}],"notices":[],…}

§11.3's loop says: "pick from `ready` honoring `sprint_goals`"
(`docs/v0-spec.md:3504`), and the skill's step 3 says "**Pick** from
`ready[]`, honoring `sprint_goals[]`"
(`internal/scaffold/templates/claude_skill.md:43`). An agent that reads the
epic's `stories.ready[]` and follows that instruction picks `S2`. Executed,
on the same tracker:

    $ selftracked story start demo-epic S2 --json
    {"error":{"code":"wip","message":"WIP limit: story S1 is IN-PROGRESS in
      epic \"demo-epic\" — finish or block it first"}}

**The contract's own loop advises a command the tracker refuses.** The right
answer — `S1`, IN-PROGRESS, the story the WIP slot already holds — is
computable by a function that exists, and is published nowhere.

### And "pick from `ready`" does not say which `ready`

The same transcript shows the second half of the defect. Throughout every
stage of it — with stories PLANNED, READY and IN-PROGRESS — the payload's
**top-level** `"ready"` is `[]`. It is the **task** queue: the entity
reference states it under E-TASK, "`prime` exposes `ready[]`, `triage[]` …
`in_review[]`, and `totals{}`"
(`docs/v0-entity-state-reference.md:2253-2260`), and §11.1 lists it among
the backlog-type lists capped at `prime_cap` (`docs/v0-spec.md:3272-3275`).
`epics_active[].stories.ready[]` is a different thing in a different
namespace: a list of story ids under one epic, never capped.

§11.3's sentence names neither. A reader resolving "`ready`" to the
top-level list gets `[]` on a tracker with two workable stories; a reader
resolving it to the nested list gets the wrong story, as above. The
ambiguity is **independent of** this change and is resolved by it: (D) does
not merely insert a prior check, it says which `ready` the loop meant.

### The projection hides a whole status the contract already publishes

A third, smaller thing, and the reason the (B) half below travels in the
same wave. The generated `STATE.md` renders each ACTIVE epic's tally from
`renderActiveEpics` (`internal/state/state.go:55-99`), whose SQL counts
`DONE`, `IN-PROGRESS`, `READY` and `BLOCKED` (`:58-66`) and whose format
string prints exactly those four (`:86-90`). There is no `PLANNED` branch
and no `planned`/`Planned` identifier anywhere in the file. Measured, on the
same throwaway tracker — an ACTIVE epic holding **two PLANNED stories**:

    ## Active epics

    - **demo-epic** — demo goal for the pick step
      (stories: 0 done, 1 in progress, 1 ready, 0 blocked)
    - **planned-only** — only planned stories
      (stories: 0 done, 0 in progress, 0 ready, 0 blocked)

while `prime --json` for the same epic, in the same run, reports
`"planned":2`. `planned-only` renders identically to an epic holding no
stories at all. That is the exact defect amendment
`prime-names-an-epic-that-cannot-receive-work` removed from `prime` — "an
epic holding three PLANNED stories and an empty epic render identically,
which would make the absence of a notice the only signal and put the whole
weight on a field's silence" (`docs/v0-spec.md:3236-3240`) — left standing
on the other projection.

## What changes

### 0. `planned` reaches `STATE.md` — implementation-only, landing first

The owner's ruling routes this half as **implementation-only**, and the
routing is re-derived here rather than taken on trust. **No spec text pins
`STATE.md`'s tally fields.** §9's layout block names the file once, as
"`STATE.md`            # GENERATED (deterministic; R14)"
(`docs/v0-spec.md:2814`), and says nothing about its sections. §6.2's
`state` row says "Regenerates `STATE.md` (deterministic rendering: fixed
sections, fixed ordering, last 10 events; R14 checks it matches the DB)"
(`:2182`) — fixed *sections*, not fixed fields. A grep of the specification
for `in progress`, `stories:`, `story tally` and `Active epics` returns four
hits, none of them a field list for this renderer: `:101` (a revision-history
line about `prime`), `:594`, `:3521` and `:3601`. The one document row that
does spell the tally out — `TC-EPIC-145`, `docs/v0-test-design.md:1375` —
names `prime`, not `STATE.md`, and cites `spec:§11.1`.

So this half **lands first, as its own commit, and adds no spec text**. It
adds one `COUNT(CASE WHEN s.status = 'PLANNED' …)` column to
`renderActiveEpics`' statement and one `%d planned` to its format string.

**Rendering order mirrors `prime`'s `epicStories` field order** —
`done, in_progress, planned, ready, blocked`
(`internal/verb/prime.go:82-86`) — so the line becomes

    (stories: 0 done, 0 in progress, 2 planned, 0 ready, 0 blocked)

Two projections of one tally that order the same counts differently is the
drift this mirroring exists to prevent, and the ordering is stated here so
the implementer does not choose it.

What the implementer must update, re-derived rather than listed from memory
(the whole `internal/state` package is three files, all read this pass):

- `internal/state/state_test.go:61-62` — asserts the substrings `"##
  Active epics"`, `"**e** — ship it"` and `"1 done, 1 in progress"`. The
  third stays true with a field appended after it; it is **extended** to
  assert the `planned` count, because a substring that survives the change
  is not a test of the change.
- `internal/state/state_test.go:114-132` — `emptyRender`, the byte-for-byte
  literal of the whole empty document. Its Active-epics section is `_none_`
  (`:120-122`), so it is **unaffected** and must not be edited; that it
  stays green is itself the check that the branch fires only when an ACTIVE
  epic exists.
- `internal/state/render_bounds_test.go:132-153` (`TestStateEscapesTheEpicGoal`,
  TC-OBS-124) and `:240-245` (the "Active-epics goal span" leg of
  `TestStateEscapesTheRunesTheSinkWouldObey`) — both assert on the epic
  `goal` span, not on the counts, and both stay green unedited. Checked, not
  assumed.
- `internal/scaffold/testdata/golden/STATE.md:5-7` — a fresh `init` tree has
  no ACTIVE epic and the section reads `_none_`, so `TestInitGolden`
  (`internal/scaffold/scaffold_test.go:29`) needs **no** `-update-golden`
  run for this half. Checked, not assumed.

The test design gains one row for it (below), which is a test-design edit
and not a spec edit.

### 1. §11.1 — `epics_active[].stories.next`

Each ACTIVE epic's `stories{}` gains **`next`**: the one story
`rules.StoryToOffer` returns for that epic, as `{id, status}` and **nothing
else**.

    "stories":{"done":0,"in_progress":1,"planned":0,"ready":["S2"],
               "blocked":[],"next":{"id":"S1","status":"IN-PROGRESS"}}

**Two keys, both closed classes.** `id` is a story id — `CHECK (id GLOB
'S[0-9]*')` (`internal/schema/ddl.sql:114`) — clipped at
`textrules.StoryIDMax`, **20 runes** (`internal/textrules/textrules.go:36`),
exactly as `epicStoryTally` already clips the ids it puts in `ready[]` and
`blocked[]` (`internal/verb/prime.go:275`, `:277`). `status` is one of the
six schema-pinned tokens `CHECK (status IN ('PLANNED','READY','BLOCKED',
'IN-PROGRESS','DONE','DISSOLVED'))` (`internal/schema/ddl.sql:117`), and
`StoryToOffer` can only return the four non-terminal ones
(`internal/rules/stories.go:85-86`). Neither is prose. §11.1's own sentence
already licenses the shape without amendment, quoted verbatim: "List
entries carry identifiers, statuses, and counts, plus exactly two naming
fields: the epic `goal` line in `epics_active[]` and the story `title` in
`sprint_goals[]` entries (`(epic, story, title)` tuples) — one-line naming
prose by authoring role, the only prose-class payload in the contract."
(`docs/v0-spec.md:3279-3283`). **A title is deliberately
not carried**: it would be a third naming field, which is the owner's own
words and is what the contract's prose invariant forbids.

**`next` is absent — not null, not empty — when the epic has no workable
story.** `StoryToOffer` returns `false` in exactly the state
`rules.EpicsWithoutWorkableStory` reports, and this is not an analogy: both
are built from the same `NonTerminalStoryStatuses()` slice (`:85-86`), bound
as arguments and never spelled into SQL text
(`internal/rules/stories.go:105-107`, `:161-164`), one as `LIMIT 1` over
that `IN` set for one epic (`:180-181`) and the other as `NOT EXISTS` over
it for every ACTIVE epic (`:117-119`). So the amendment
states the invariant outright, and the tests assert it in both directions:

> For an ACTIVE epic, `next` is absent **if and only if** that epic carries
> a `no-workable-story` notice in the same payload.

The `next` field and the notice are two renderings of one predicate, and the
contract says so rather than leaving a reader to notice the coincidence.

**What `next` means, stated in the field's definition.** It is not "the
oldest READY story" and not "the story with the lowest id". It is the story
the tracker will let the agent work on: **IN-PROGRESS first** — the WIP
index admits one per epic (`wip_one_per_epic`,
`internal/schema/ddl.sql:124`), so while one is in flight it *is* the sprint
goal, and the loop's instruction is finish it or choose explicitly — then
READY, then BLOCKED, then PLANNED, ties by numeric id then raw id. The
definition lives in `internal/rules` and §11.1 **points at it rather than
restating it**, on the precedent §7 already sets for the neighbouring
predicate: "The non-terminal-story predicate has **one definition**, in
`internal/rules`, shared with `prime`'s `no-workable-story` notice (§11.1) —
a second hand-written copy of the story-status vocabulary is the drift the
shared definition exists to prevent" (`docs/v0-spec.md:2346`, §7's R10 row).

**Placement: last inside `stories{}`, after `blocked[]`.** Field order is
part of the contract by the payload struct's own statement
(`internal/verb/prime.go:30-32`) and §11.1 restates it (`:3254`), so the
position is specified here rather than left to the implementer. The tally's
counts and lists describe the epic's population; `next` is the pick over
that population, so it reads last. `notices[]`' placement was pinned the
same way by `prime-names-an-epic-that-cannot-receive-work`.

**`next` is added to §11.1's field list exactly as `planned` was** — the
precedent is the procedure, and no general field-addition sentence is
written here.

### 2. The digest names it in the per-epic line

`printPrimeDigest`'s per-epic line prints `slug — goal (unmet criteria: N)`
and nothing from the tally (`internal/verb/prime.go:613-616`). It gains the
pick, appended to the same line:

    03dab8ebfc44 active epics: 1
      demo-epic — demo goal for the pick step (unmet criteria: 0) → next: S1 [IN-PROGRESS]

and, when the epic has none, the segment is omitted entirely — the
`no-workable-story` sentence that already prints below the epic lines
(`:621-623`, rendered by `noticeSentence`, `:650-658`) is the digest's
statement of that case, and printing "next: —" beside it would say the same
thing twice in two vocabularies.

The digest stays **explicitly outside the stable contract**, as §11.1 says
it is; the line is described in the spec as a rendering of the field, not as
a second source of it. The `id` reaching this line is the clipped one, the
same value the JSON carries — §11.1's bound sits on both, "`prime` — both
the JSON payload and the human digest" (`docs/v0-spec.md:3288-3290`) — so
there is no second, unclipped read of the database on the human side.

### 3. §11.3 — the pick step says which list, and consults the epics first

`docs/v0-spec.md:3504-3505` currently reads, inside the working-loop
sentence and wrapping mid-clause across the two lines:

    … re-`prime` between passes until `totals.triage` reaches 0) → pick
    from `ready` honoring `sprint_goals` →

Proposed replacement, in the same position and the same sentence:

> → **the pick**: if `epics_active[]` is non-empty, the pick is each active
> epic's `stories.next` — an IN-PROGRESS one is the sprint goal, so finish
> it or choose explicitly, never silently — and only with **no** active
> epic, or when every active epic reports `no-workable-story`, does the pick
> come from the task queue `ready[]` →

and, appended to the same subsection so the ambiguity is closed rather than
narrowed:

> The two `ready` lists are different things and the loop means the one it
> names. Top-level **`ready[]` is the task queue** — OPEN tasks, capped at
> `prime_cap`; `epics_active[].stories.ready[]` is a **story** list under
> one epic, uncapped. A tracker with an ACTIVE epic holding a READY story
> and no OPEN task reports `"ready":[]` at the top level, which is not a
> statement that there is nothing to do.

### 4. The skill's step 3 — the same words, in three byte-identical copies

`internal/scaffold/templates/claude_skill.md:43-45` (the source template),
`.claude/skills/selftracked/SKILL.md:43-45` (the installed copy) and
`internal/scaffold/testdata/golden/.claude/skills/selftracked/SKILL.md:43-45`
(the golden) are **byte-identical today** — `diff` exits 0 on both pairs,
run this pass. All three read:

    3. **Pick** from `ready[]`, honoring `sprint_goals[]` — every IN-PROGRESS
       story is a sprint goal; multiple entries mean "finish or choose
       explicitly", never a silent pick.

Step 3's opening becomes the §11.3 wording above: consult `epics_active[]`
first, take each active epic's `stories.next`, fall through to the task
queue `ready[]` only with no active epic or when every active epic reports
`no-workable-story`, and name the two `ready` lists apart. The rest of the
step — the "Work that did not come from `ready[]`" branch (`:46-55`),
which `internal/scaffold/content_test.go:176` pins by substring — is
**unchanged**, and the substring it pins survives verbatim.

**Three files, two independent sync mechanisms**, both in `make gates`
(`Makefile:160`): `scripts/check-installed-copies.sh` guards
installed↔template through its data table (`:33-35`, the `SKILL.md` row at
`:34`; target `check-copies`,
`Makefile:121-122`); `TestInitGolden` byte-compares a fresh `init` tree
against `testdata/golden/` and regenerates it with `-update-golden`
(`internal/scaffold/scaffold_test.go:17`, `:29`, `:36`, `:48`, `:55`). The
applier edits the template, runs `go test ./internal/scaffold
-update-golden` for the golden, copies to the installed file, and lets
`make gates` prove all three agree. Editing any one of the three by hand and
trusting the other two is the failure mode both mechanisms exist to catch.

**`PROMPT.md` is untouched.** Its working-loop section (`PROMPT.md:45`,
"## The working loop"; the same heading at
`internal/scaffold/templates/PROMPT.md:45`)
describes `prime` as the session-start read and does not restate the pick
step at all — a grep for `pick`/`Pick` across `PROMPT.md` and
`internal/scaffold/templates/PROMPT.md` returns **zero hits** in both, run
this pass. Nothing there goes stale, and no `check-copies` row for that pair
is touched.

### 5. The entity reference

Three edits, all descriptive of the above, and **revision next**:

- §5.3.3, E-STORY's Observation field
  (`docs/v0-entity-state-reference.md:1836-1849`) — the walk that already
  reads "`prime.epics_active[].stories{done, in_progress, planned, ready[],
  blocked[]}`" (`:1839-1841`) gains `next`, its `{id, status}` shape, the
  `StoryToOffer` priority in one clause, and the absent-⇔-notice invariant
  beside the `prime.notices[]` sentence already there (`:1845-1847`).
- §5.1's E-EPIC observation walk (`:1419-1425`), which describes what
  `prime` says about an ACTIVE epic — "`epics_active[]` (slug, goal, story
  tally {done, in_progress, planned, ready[], blocked[]}, `criteria_unmet`
  …)" — gains `next` in the same enumeration.
- E-TASK's observation paragraph (`:2253-2260`), which is where the
  top-level `ready[]` is already identified as the task queue, gains the
  one clause naming it **as distinct from** `stories.ready[]` — the
  distinction §11.3's new sentence relies on.

### 6. The revision-history entry

`docs/v0-spec.md`'s history gains an entry in the house shape, in the place
the current closing "→ this revision." line occupies, which moves to the
next free number. It records: that `prime` published a tally and not a pick
while `rules.StoryToOffer` computed the pick for `worklog add` alone; that
§11.3's loop advised a `story start` the WIP index refuses whenever an
IN-PROGRESS story held the slot; that "pick from `ready`" named neither of
the two lists spelled `ready`; that `stories.next` is `{id, status}` from
that one shared definition, absent exactly when `no-workable-story` is
present; that the digest and the skill's step 3 render the same rule; that
`StoryToOffer`, R10, the schema and every refusal are unchanged; and that
the tracked `STATE.md` tally gained `planned` as a separate,
implementation-only commit (the tally being pinned by no spec text).

## Test obligations

Rows land in `docs/v0-test-design.md` beside the `E-STORY / observation:
prime` family — `TC-STORY-104`–`TC-STORY-108` (`:1693-1697`) — which is
where the current `epics_active[].stories` shape is pinned. **No
registry-walking test pins §11.1's payload**, checked rather than assumed:
§6.1's "the per-verb shapes are deliberately NOT enumerated here: they live
in the code and in the registry-walking test that drives every sub"
(`docs/v0-spec.md:1908-1910`) points at `test/jsonsweep`, which does cover
`prime` (`test/jsonsweep/jsonsweep_test.go:134`) but asserts only that its
stdout is exactly one JSON document (`assertOneJSONDocument`, `:185`) and
never a key set — so it neither breaks nor needs a row. The pins on
`epics_active[].stories` are the `TC-STORY` rows here and the Go/txtar
vehicles named in obligation 11. `TC-STORY-114` is the next free id at
drafting (the maximum is
`TC-STORY-113`, counted with `grep -o 'TC-STORY-[0-9]*' | sort -t- -k3 -n |
tail -1`); **the applier takes the next free ids at application time**,
since concurrent amendments consume the range. §1's rule is one row per
case, and §13's counts are recomputed by `scripts/check-test-design.py`,
never by hand.

1. **`next` names the offered story on an ACTIVE epic with a workable
   story.** An ACTIVE epic with one READY story → `prime --json` →
   `stories.next` is `{"id":"S1","status":"READY"}`, and the digest's
   per-epic line carries the same id and status.
2. **`next` is absent when `StoryToOffer` returns false, and the notice is
   present.** An ACTIVE epic whose only stories are DONE and DISSOLVED →
   `prime --json` → the `stories` object carries **no `next` key at all**
   (absent, not `null`), and `notices[]` carries `no-workable-story` for
   that epic. Asserting the key's **absence** is the case; a `null` would
   satisfy a presence test and break the omitempty promise.
3. **The other direction of the invariant.** The same epic gains one
   PLANNED story → `prime --json` → the notice is gone **and** `next` is
   `{"id":"S…","status":"PLANNED"}`. Rows 2 and 3 are two rows and never
   one: a single row asserting one direction passes against an
   implementation that computes `next` from a second, divergent predicate.
4. **WIP=1 priority: `next` is the IN-PROGRESS story, not the READY one.**
   An ACTIVE epic with `S1` IN-PROGRESS and `S2` READY → `prime --json` →
   `stories.ready` is `["S2"]` **and** `stories.next` is
   `{"id":"S1","status":"IN-PROGRESS"}`. This is the row that pins the
   defect: without it an implementation offering the first READY id passes
   every other row here, and that implementation advises the `story start`
   the WIP index refuses.
5. **Tie-breaking within one status.** An ACTIVE epic with `S2` and `S10`
   both READY and nothing IN-PROGRESS → `next.id` is `S2` — the numeric
   part first, `StoryToOffer`'s stated order, asserted through `prime`
   rather than only through the rules package.
6. **The digest prints the pick, and omits it when there is none.** The two
   epics of rows 1 and 2 in one tracker → `prime` (text) → the first epic's
   line carries the `next:` segment with id and status; the second epic's
   line carries no such segment and the `no-workable-story` sentence prints
   below, unchanged in wording.
7. **The field is bounded like the ids beside it.** A story id longer than
   `textrules.StoryIDMax`, seatable only through `load` (see the consequence
   below), renders in `next.id` **clipped at 20 runes with the trailing `…`
   marker**, in both the JSON and the digest — the same value
   `stories.ready[]` carries for the same story in the same payload, which
   is the assertion that pins one bound and not two.
8. **`next` carries no title and no third naming field.** The reflective
   guard is the vehicle, not a hand-written key list: see obligation 11.
9. **`STATE.md`'s tally carries `planned`** — the (B) half's pinning row.
   An ACTIVE epic holding two PLANNED stories and an ACTIVE epic holding
   none → `state` → the two render **differently**, the first as `(stories:
   0 done, 0 in progress, 2 planned, 0 ready, 0 blocked)`. Asserting the two
   epics against each other, rather than one line in isolation, is what
   makes the row a test of the defect; it is `TC-STORY-105`'s shape applied
   to the other projection.
10. **§11.3's two `ready` lists, as a contract row rather than prose.** A
    tracker with one ACTIVE epic holding a READY story and **no** OPEN task
    → `prime --json` → top-level `"ready"` is `[]` while
    `epics_active[0].stories.ready` is `["S1"]` and `stories.next` is that
    story. The row exists because the loop's new sentence is only true if
    the two lists really are disjoint namespaces, and nothing asserts that
    today.
11. **Existing tests this landing edits, listed so the applier does not
    discover them by breakage** — each re-derived this pass:
    - `internal/verb/prime_test.go:232-292`
      (`TestPrimeTotalsAndNoProseScan`) reflects over the whole
      `primeOutput` type graph and asserts the **exact** set of
      string-bearing JSON tags (`:270-291`). Its `want` set gains `"id"` and
      `"status"`, each classified explicitly in the **identifier** bucket
      with the reason — a story id is schema-shaped `S[0-9]*` and a story
      status is one of six schema-pinned tokens, neither written as prose by
      a user — exactly as `code` (`:276-280`) and `instance` (`:281-285`)
      are classified there today. That test failing until edited is the
      guard working as designed, and the classification is a reviewable
      decision, not a fixture update.
    - **`stringJSONFields` (`internal/verb/prime_test.go:298-321`) must
      learn to follow a pointer.** Its walk handles `String`, `Slice` and
      `Struct` and drops everything else through `default:` — its own
      `//nolint:exhaustive` comment says so, "only String/Slice/Struct
      matter; default skips the rest" (`:302`). A
      `*storyRef` — which is what `omitempty` on a struct requires, Go's
      `encoding/json` omitting no non-nil struct value — is `reflect.Ptr`
      and would be **silently skipped**, leaving INV-469's guard quietly not
      covering the new field. One `case reflect.Pointer: walk(rt.Elem(),
      tag)` arm is part of this landing, and the row asserting it is that
      `got` contains `id` and `status` at all. This is the sharpest edge in
      the change and it is named here rather than left to the implementer.
    - `internal/cli/testdata/prime.txtar:58` and `:71` pin the whole
      `"stories":{…}` object as a literal substring, closing with
      `"blocked":\[\]\}`. Both are **rewritten** by this landing — `:58` (an
      epic with no stories) to keep the same object with no `next` key, and
      `:71` (an epic with one PLANNED story) to carry
      `"next":\{"id":"S1","status":"PLANNED"\}` after `blocked`. That these
      two assertions go red on an unedited landing is the check that the
      field's placement is where this proposal says.
    - `internal/verb/prime_test.go:62-100` (`TestPrimeActiveEpicsShape`)
      seeds one story per status and asserts the tally field by field; it
      gains the `next` assertion for that seed (`S2`, IN-PROGRESS, by
      priority — **not** `S3`, whose title in that fixture happens to be the
      string `"next"`, a coincidence the applier must not read as an
      existing assertion).
    - `internal/state/state_test.go:61-62` — extended per §0 above.
12. **Existing rows that must stay green and are NOT rewritten**, checked
    rather than assumed: `TC-STORY-104` (`:1693`, the tally's five fields —
    still true, a sixth key added), `TC-STORY-105` (`:1694`, `planned`
    distinguishes a PLANNED epic from an empty one), `TC-STORY-106`/`-107`
    (`:1695-1696`, `sprint_goals[]` shape and cap exemption — this change
    adds no entry to that list and removes none), `TC-STORY-108` (`:1697`,
    `notices[]`), `TC-STORY-109` (`:1698`, R10(a)) and `TC-EPIC-145`
    (`:1375`, the three disjoint epic lists). None claims a closed key set.
13. **Vehicle.** `internal/cli/testdata/prime.txtar` already drives the
    `epics_active[].stories` JSON substring assertions and the digest's
    text, so obligations 1–6 and 10 extend it in place; obligation 9 sits in
    `internal/state`'s Go tests, which is where `STATE.md` is rendered and
    asserted; obligation 7 needs a crafted dump seated through `load`, so it
    takes its own e2e file named for its lead id. Whether obligation 5 rides
    the txtar or a `internal/verb` Go test is unpinned choice 4.

## What this change does NOT do

- **It does not change `rules.StoryToOffer`.** Not its query, not its
  ordering, not its `false` return. It gains a caller
  (`internal/rules/stories.go:159`, unedited), which is the whole point: the
  pick has **one definition** and `prime` becomes its second reader, never a
  second implementation.
- **It does not change R10, `verify`, or any rule.**
  `internal/verify/rules_fs.go` and `internal/rules/` are untouched. No
  predicate, message, severity or partition moves, and no exit code changes.
- **It does not enforce the pick.** No verb requires the agent to take
  `next`; nothing refuses a `story start` on a different story that the WIP
  index would otherwise admit. The condition is *stated*, not enforced —
  the same v0/v0.1 line `prime-names-an-epic-that-cannot-receive-work` drew
  for `notices[]`, and stated here so a later reader does not read the field
  as an implemented protocol. Task **#61**'s interactive protocol remains
  v0.1 and remains parked.
- **It carries no story `title` in `next`.** A title would be a third
  prose-class naming field and would break §11.1's stated invariant
  (`docs/v0-spec.md:3279-3283`); the title of an IN-PROGRESS story already
  reaches the payload once, through `sprint_goals[]`, and any other story's
  title is one `show` away.
- **It adds no general "how a new field is added" sentence to the spec.**
  There is none today — a grep for `backward.compat`, `omitempty`, `new
  field is added`, `adding a new`, `contract.*evolve` and `extend.*contract`
  across `docs/v0-spec.md` returns zero hits, and the only nearby text
  (`:3254`) is about field *placement and order*, not addition. `next` is
  added to §11.1's field list exactly as `planned` was, and the precedent is
  the procedure. Whether the spec should state that convention in general is
  a separate question and is **not opened here**.
- **It does not touch `PROMPT.md` or its template.** Neither restates the
  pick step (zero `pick`/`Pick` hits in both, measured this pass), so
  nothing there goes stale and no `check-copies` row for that pair moves.
- **It does not touch `epic list`, `epic show`, `show`, `list` or `log`.**
  `next` is a `prime` field; a listing names entities and the detail lives
  on the show verbs.
- **It does not add `created_at`, an age, or any derived signal to
  `prime`.** That fork belongs to amendment `the-idle-anchor-has-a-reader`
  and was left to the owner by its landing; nothing here decides it.
- **It does not touch `printPrimeDigest`'s divergence line**
  (`internal/verb/prime.go:628-631` at drafting). Task **#181** edits that
  line in the same pile and its change is **in flight in the working tree
  while this is being drafted** — measured: `#181` reads OPEN through
  `selftracked show '#181' --json`, while `git status --porcelain` shows
  `internal/verb/prime.go` modified and the line already carrying the
  two-branch wording. It is a sibling change in the same function, fifteen
  lines below the per-epic loop this amendment edits (`:613-616`). Named
  here so the two are not read as one: they share no line, and the applier
  re-derives both line numbers after #181 lands.
- **No schema change, no schema-version bump, no dump migrates, no new
  verb, no new flag, no new configuration key.** `next` is bounded by
  `epics_active[]`'s own length and adds no cap decision.

## Consequences accepted

- **The stable contract gains a key, and one that is sometimes absent.**
  Every consumer pinning `stories{}`' exact shape sees it. §6.1 does not
  freeze per-verb key sets ("the per-verb shapes are deliberately NOT
  enumerated here", `docs/v0-spec.md:1908-1909`), and `planned` and
  `notices[]` were added to this same payload under that rule. In v0 the
  consumers are this repository's own tests, the SessionStart hook (which
  passes the object through untouched) and the skill; a JSON object gaining
  a key is additive for all three. The in-repo harnesses that do pin the
  shape are edited by this landing rather than left to fail —
  `internal/cli/testdata/prime.txtar:58,71` and
  `internal/verb/prime_test.go:232-292` and `:298-321`, both named in the obligations;
  `test/jsonsweep` asserts no key set and needs neither.
- **An absent key is a load-bearing signal, deliberately.** This proposal
  argued in §1 against a field whose *silence* carries meaning, and `next`
  has exactly that property — which is why it is paired with the
  `no-workable-story` notice by a stated invariant and by two test rows
  asserting both directions, rather than left to be inferred. The
  alternative, a present-but-null `next`, was rejected: a reader would then
  have to distinguish `null` from absent from a story whose id is empty, and
  the notice already states the condition in words.
- **`prime` issues one more statement per ACTIVE epic.** `StoryToOffer` is
  a single `SELECT … LIMIT 1` on `stories` keyed by `epic`, run once per
  epic beside the tally query `epicStoryTally` already runs
  (`internal/verb/prime.go:254-263`). `epics_active[]` is uncapped by §2, so
  the cost scales with the ACTIVE-epic count and with nothing else — the
  same scaling `epicStoryTally` and `epicUnmetCount` already have. `prime`
  stays O(active), never O(history) (D15).
- **A `load`-seated story id reaches this field.** `stories.id` is
  `CHECK (id GLOB 'S[0-9]*')` with **no length bound at any layer**
  (`internal/schema/ddl.sql:114`), so a dump can seat an arbitrarily long
  id. It reaches `next.id` clipped at 20 runes with the `…` marker, exactly
  as it already reaches `stories.ready[]` and `stories.blocked[]` — one
  bound, one behaviour, obligation 7. `next.status` cannot be seated
  unlawfully at all: the DDL `CHECK` runs on the `load` path like any other,
  and `StoryToOffer` returns only the four non-terminal tokens.
- **`STATE.md`'s rendering changes for every tracker with an ACTIVE
  epic.** The (B) half is not byte-invisible: the tally line gains a
  count on every ACTIVE epic, on every tracker, at the next `state`. R14
  compares the file with its render, so the first `verify` after the binary
  changes and before the file is regenerated reports the mismatch it is
  built to report; the pre-commit hook regenerates the pair
  (`docs/v0-spec.md:3024-3027`), so the window is one command wide and
  self-announcing. Stated rather than absorbed.
- **The digest line grows.** `slug — goal (unmet criteria: N)` becomes that
  plus a `next:` segment, on a line that already ends in an unbounded-then-
  clipped `goal`. The segment sits **after** the goal for the reason
  `the-idle-anchor-has-a-reader` recorded for the epic headline: a token
  placed before a prose field is read before an arbitrary amount of text,
  and one placed after is read after a *clipped* one. Both values on the
  segment are bounded identifiers.
- **Two documents' revision numbers and one spec revision are consumed**
  while concurrent amendments are in flight. The applier assigns all three
  at application time; no number in this document is a claim about which.
- **The skill's step 3 grows by roughly a paragraph in three files.** A
  loop instruction that names two lists apart is longer than one that names
  neither, and the length is the cost of the ambiguity being closed. The
  two sync mechanisms make a partial edit a gate failure rather than a
  silent divergence, which is the property that makes three copies
  tolerable at all.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation; all are cheap to overturn
before the code lands.

1. **The Go type carrying `next`.** Recommended: a small named struct
   (`storyRef{ID, Status string}` with tags `id`/`status`) held as a
   **pointer** on `epicStories`, `json:"next,omitempty"` — the only shape
   in `encoding/json` that yields an absent key for a struct value. A
   `map[string]string` would omit correctly too but would put the key
   spelling out of the type system's reach and out of `stringJSONFields`'
   walk entirely, which is worse for the same reason the pointer arm is
   needed at all. Whichever is chosen, obligation 11's guard must actually
   reach the new strings — that part is not a choice.
2. **`next`'s position inside `stories{}`.** Recommended: last, after
   `blocked[]`, for the reason in What changes §1. First, before `done`, is
   the arguable alternative (the pick is what the reader wants most) and is
   contractual either way, so it is pinned before the code lands rather
   than left open — but overturning it costs one struct-field move and two
   txtar rewrites.
3. **The digest segment's exact form.** Recommended: ` → next: S1
   [IN-PROGRESS]`, the `SID [STATUS]` shape `epic show` and `story add`
   already print (`epic:demo-epic/S1 [PLANNED]`, measured on the throwaway
   tracker). Alternatives — a separate indented line under the epic, or
   `next: S1 (IN-PROGRESS)` — are equally legible; the digest is outside
   the stable contract, so this is the cheapest choice in the change.
4. **Whether obligation 5 (tie-breaking) rides `prime.txtar` or a Go test
   in `internal/verb`.** Recommended: the txtar, beside the other `prime`
   rows, since the property being asserted is that the *contract channel*
   carries `StoryToOffer`'s order and not merely that the rules package
   computes it.
5. **How many test-design rows the obligations become.** Recommended: one
   row per obligation 1–7, 9 and 10 (nine rows), §1's one-row-per-case rule
   being explicit; obligations 8 and 11–13 are instructions to the applier
   and vehicle notes, so none is a row.
6. **The new `TC-STORY` ids.** `TC-STORY-114` onward at drafting; the
   applier takes the next free ids and lets `scripts/check-test-design.py`
   recount.
7. **Whether the (B) commit and the amendment commit are separated by a
   green `make gates` run.** Recommended: yes — (B) lands, gates pass, then
   the amendment lands. The owner's ruling orders them; running the gate
   between them is what makes the order observable in the history.

## Evidence anchor

Measured 2026-08-29. The premise transcript below was captured against
commit `681e623`; every line number in this document was re-derived against
commit `ee470fe` after three concurrent landings, as the header records.
Every command against this repository was
read-only. **No write verb ran against this repository's own
`.selftracked/`**; every write in the transcript below happened in a scratch
directory outside the repository, against a binary built from this working
tree and removed afterwards.

The premise, on a throwaway tracker (`git init` plus `selftracked init` in a
scratch directory under `TMPDIR`, destroyed after the run). One ACTIVE epic
`demo-epic`, stories added through the verbs:

    # no story at all — StoryToOffer returns false
    $ selftracked prime --json
    {"instance":"03dab8ebfc44","epics_active":[{"slug":"demo-epic",
      "goal":"demo goal for the pick step",
      "stories":{"done":0,"in_progress":0,"planned":0,"ready":[],"blocked":[]},
      "criteria_unmet":0}],…,"ready":[],…,"sprint_goals":[],
      "notices":[{"code":"no-workable-story","epic":"demo-epic"}],…}
    $ selftracked prime
    03dab8ebfc44 active epics: 1
      demo-epic — demo goal for the pick step (unmet criteria: 0)
    notice: epic "demo-epic" has no story that can receive work — new work
      has no home; opening a story is the owner's call
    sprint goals: 0 · ready: 0 · triage: 0 · in review: 0 · stale: 0 · parked: 0

    # two PLANNED stories — the notice goes silent; nothing names S1
    $ selftracked prime --json
    …"stories":{"done":0,"in_progress":0,"planned":2,"ready":[],"blocked":[]}…
      "notices":[],…

    # S1 IN-PROGRESS, S2 READY — the payload's only story list says S2
    $ selftracked prime --json
    …"stories":{"done":0,"in_progress":1,"planned":0,"ready":["S2"],
                "blocked":[]},"criteria_unmet":0}],…,"ready":[],…
      "sprint_goals":[{"epic":"demo-epic","story":"S1",
                       "title":"the first story"}],"notices":[],…
    $ selftracked prime
    03dab8ebfc44 active epics: 1
      demo-epic — demo goal for the pick step (unmet criteria: 0)
    sprint goals: 1 · ready: 0 · triage: 0 · in review: 0 · stale: 0 · parked: 0

    # the pick §11.3 and the skill's step 3 advise, executed
    $ selftracked story start demo-epic S2 --json
    {"error":{"code":"wip","message":"WIP limit: story S1 is IN-PROGRESS in
      epic \"demo-epic\" — finish or block it first"}}

Four facts from that transcript, none of them inferred: the digest's
per-epic line carries nothing from the tally; the top-level `"ready"` is
`[]` at every stage, including stages where two stories are READY; the only
story list under the epic names `S2`; and the `story start` the loop's own
words advise **refuses**.

A second ACTIVE epic holding two PLANNED stories, and the generated
projection for both:

    $ selftracked state && sed -n '5,11p' STATE.md
    ## Active epics

    - **demo-epic** — demo goal for the pick step
      (stories: 0 done, 1 in progress, 1 ready, 0 blocked)
    - **planned-only** — only planned stories
      (stories: 0 done, 0 in progress, 0 ready, 0 blocked)

    $ selftracked prime --json
    …{"slug":"planned-only","goal":"only planned stories",
      "stories":{"done":0,"in_progress":0,"planned":2,"ready":[],"blocked":[]},
      "criteria_unmet":0}…

`planned-only` holds two stories and renders in `STATE.md` exactly as an
empty epic would, while `prime` reports `"planned":2` for the same epic in
the same run — the (B) half, measured.

The shared definition and its two current callers:

    $ grep -n 'func StoryToOffer\|StoryToOffer(' internal/rules/stories.go internal/verb/*.go
    internal/rules/stories.go:159:  func StoryToOffer(ctx context.Context, q Querier, epic string) (Story, bool, error)
    internal/verb/worklog.go:238:   offer, ok, err := rules.StoryToOffer(ctx, q, slug)
    internal/verb/worklog.go:266:   offer, ok, err := rules.StoryToOffer(ctx, q, slug)

`internal/verb/prime.go` does not appear. The two predicates that must agree,
both generated from one Go slice: `StoryToOffer`'s `IN` list and priority
`CASE` (`internal/rules/stories.go:164-183`) and
`EpicsWithoutWorkableStory`'s `NOT EXISTS` (`:103-119`), each over
`NonTerminalStoryStatuses()` (`:85-86`).

The three skill copies, byte-compared this pass:

    $ diff internal/scaffold/templates/claude_skill.md \
           .claude/skills/selftracked/SKILL.md            # exit 0
    $ diff internal/scaffold/templates/claude_skill.md \
           internal/scaffold/testdata/golden/.claude/skills/selftracked/SKILL.md
                                                          # exit 0
    $ grep -n 'pick\|Pick' PROMPT.md internal/scaffold/templates/PROMPT.md \
           internal/scaffold/testdata/golden/PROMPT.md
                                                          # no output, exit 1

Test-design ids, counted rather than guessed:

    $ grep -o 'TC-STORY-[0-9]*' docs/v0-test-design.md | sort -t- -k3 -n | tail -1
    TC-STORY-113

Document revisions at drafting: `docs/v0-spec.md:13` — revision **3.115**;
`docs/v0-test-design.md:3` — "Revision 62, 2026-08-29";
`docs/v0-entity-state-reference.md:3` — "Revision 39, 2026-08-29".

Files read this pass, in full or at the cited ranges:
`internal/verb/prime.go` (`:24-110`, `:225-280`, `:460-490`, `:603-658`);
`internal/verb/prime_test.go` (`:62-100`, `:232-321`, function index);
`internal/rules/stories.go` (`:55-190`); `internal/verb/worklog.go`
(grep for the two call sites); `internal/state/state.go` (`:50-110`);
`internal/state/state_test.go` (`:55-135`); `internal/state/render_bounds_test.go`
(`:125-265`); `internal/schema/ddl.sql` (the `stories` table and its WIP
index); `internal/textrules/textrules.go` (`:31`, `:36`);
`internal/scaffold/scaffold_test.go` (`:17-56`);
`internal/scaffold/content_test.go` (`:176`);
`internal/scaffold/templates/claude_skill.md` (`:36-56`);
`.claude/skills/selftracked/SKILL.md` (`:36-56`);
`internal/scaffold/testdata/golden/.claude/skills/selftracked/SKILL.md`
(`:36-56`); `internal/scaffold/testdata/golden/STATE.md` (whole file);
`internal/cli/testdata/prime.txtar` (the `epics_active`/notice assertions);
`scripts/check-installed-copies.sh` (`:25-40`); `Makefile` (`:121-160`);
`PROMPT.md` (`:36-52`); `STATE.md` (`:1-20`); `docs/v0-spec.md` (`:13`,
`:101`, `:594`, `:2162`, `:2182`, `:2802-2850`, `:3210-3320`,
`:3495-3540`);
`docs/v0-entity-state-reference.md` (`:3`, `:1417-1429`, `:1836-1851`,
`:2249-2265`); `docs/v0-test-design.md` (`:3`, `:1375`, `:1692-1698`);
`openspec/changes/prime-names-an-epic-that-cannot-receive-work/proposal.md`
(whole file); `openspec/changes/the-idle-anchor-has-a-reader/proposal.md`
(whole file).

## Verification

The commands whose exit 0 closes the story, in order:

1. **After the (B) commit alone**: `go test ./internal/state/
   ./internal/scaffold/` — exit 0, including the extended
   `state_test.go` assertion and the unchanged `emptyRender` literal and
   golden `STATE.md`.
2. `go test ./internal/... ./test/... -count=1` — exit 0, after the
   amendment commit; `-count=1` because a cached pass on the pre-change
   binary would prove nothing about the new field.
3. `make gates` — exit 0. It runs `check-copies` (the installed↔template
   pair for `SKILL.md`), `check-doc-links`, `check-test-design` (which
   recomputes §13's counts and asserts the expected-fail manifest) and the
   `internal/scaffold` package that carries `TestInitGolden` — the three
   copies and the two riders are gated by this one command.
4. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed counts quoted. Run by `make gates` too; named
   separately because §13's counts are the test-design rider's own evidence.
5. **A transcript on a throwaway tracker**, outside this repository, built
   from the landed tree and destroyed after, asserted from the repository
   root with the same-command idiom `D="${TMPDIR%/}/p7-087"; mkdir -p "$D"
   && cd "$D" && [ -n "$D" ] && [ "$PWD" = "$D" ]`, showing, on one ACTIVE
   epic:
   - with one READY story — `prime --json` carrying
     `stories.next` = `{id, status}` and the digest's per-epic line carrying
     the same pair;
   - with an IN-PROGRESS story beside a READY one — `next` naming the
     **IN-PROGRESS** story while `stories.ready[]` names the other, and
     `story start` on `next.id` **succeeding** where `story start` on the
     READY id refuses;
   - with **no** workable story — the `stories` object carrying no `next`
     key at all, the digest's per-epic line carrying no `next:` segment, and
     `notices[]` carrying `no-workable-story` for that epic;
   - top-level `"ready"` shown alongside, so the two lists are visibly
     distinct in one payload;
   - `STATE.md` for an epic holding only PLANNED stories, showing the
     `planned` count and thus distinguishable from an empty epic.

   The negative half is the half that proves the scoping: a transcript
   showing only the new field proves the change happened, not that it stayed
   where it was aimed.
6. `git diff --check` — exit 0 for whitespace.

Tracker evidence a fresh-context reviewer will look for: task **#87** moved
to its terminal status with a `status_note` naming this amendment, the (B)
commit and the applying commit; a worklog row whose `gate` field carries the
exit-0 results of 1–4 and whose `review` field records the fresh-context
re-run; `docs/v0-spec.md:13` reading one revision higher than 3.115 with the
matching history entry; and `docs/v0-test-design.md`'s and
`docs/v0-entity-state-reference.md`'s own revision bumps with their required
"Revision N …" paragraphs.

## Application addendum (2026-08-30)

Proposal `49adac7`; preceding (B) commit `fdfee36` (#87 (B), STATE.md's
tally gains `planned`, implementation-only); applying commit `c53200d` — 10
files, 416 insertions, 30 deletions (`git show c53200d --stat`), incl.
`docs/v0-spec.md`, `docs/v0-test-design.md`,
`docs/v0-entity-state-reference.md`, `internal/verb/prime.go`,
`internal/verb/prime_test.go`, `internal/cli/testdata/prime.txtar`, the
three skill-copy files, and the new
`TC-STORY-120-the-pick-carries-the-same-clipped-id-as-the-lists.txtar`.
Bookkeeping `6609b38` (#87 DONE, "independently verified").

**Landed shape.** Spec revision 3.116 (`docs/v0-spec.md:13`). §11.3 reads:
"the pick is each active epic's `stories.next` … and only with **no**
active epic, or when every active epic reports `no-workable-story`, does
the pick come from the task queue `ready[]`" (`:3541-3545`). Test-design
revision 64 (`:3`), `TC-STORY-114`–`122` present (`:1744-1752`).
Entity-reference revision 40 (`:3`). The three skill copies remain
byte-identical (`diff` both pairs, exit 0 re-run now).

**Deviations from the proposal as drafted.** (a) The `StoryToOffer` call
lives in a new helper, `epicNextStory` (`internal/verb/prime.go:317-336`),
called once per active epic (`:264`), rather than inlined into
`epicStoryTally` per choice 1 — golangci-lint's `cyclop` went red on the
inlined form; same one call per epic, same field position. (b) Obligation
7 (`TC-STORY-120`) took vehicle `cli` with its own scenario file under
`test/e2e/testdata/`, since `scripts/check-test-design.py` rejects `e2e` as
a declared vehicle (`docs/v0-test-design.md:1016`). No other deviation
found: `git show c53200d --stat`'s file set matches "What changes" §§1–5.

**Verification evidence.** `go test ./internal/verb/... -count=1` (re-run
now) → `ok github.com/Spoloborota/selftracked/internal/verb 8.178s`. `python3
scripts/check-test-design.py --manifest test/expected-fail.txt` (re-run
now) → `OK: 1788 cases, 28 prefixes`, `TC-STORY: 122`. `make check-copies`
(re-run now) → the three guarded pairs report `ok`, exit 0. `make gates`
exit 0 is the independent verifier's result, recorded in the #87 tracker
note: govulncheck re-run after a DNS outage reported no vulnerabilities;
`make gates` itself is not re-run in this addendum pass.

**Residue.** None known beyond "What this change does NOT do":
`rules.StoryToOffer`, R10, `verify` unchanged; the pick is stated, not
enforced; no title in `next`; `PROMPT.md` untouched; no schema/verb/flag
change.
