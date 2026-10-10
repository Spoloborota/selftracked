# #480 F10: facts the records cannot answer — options

Date: 2026-10-10. Question: options to cure class F10 of
`docs/research/2026-10-08-tracker-failure-modes-observed.md:429-449`, cheapest
first, and a recommendation. Numbers from the tracker are as of dump
`0c0d1031f233` (`head -1 .selftracked/dump.sql`, schema_version 4, 501 tasks),
HEAD `e395496`. Journal figures are `.selftracked/journal/*.jsonl*`, 2026-09-07
to 2026-10-10, 16,181 records (the journal is live; these figures are a cut taken on 2026-10-10 at about 22:30 UTC, and later counts run higher).

## 1. Answer

None of the six F10 incidents is a missing tracker query except one: "which
tasks belong to story S4" — `list` has no story filter and prints no story. That
gap is real and recurring (15 refused `list --story` calls on 6 separate days,
including today). Two incidents are answerable today with a read verb and were
reading errors; two are about facts that live outside the tracker (a memory
file, `git status`) that no tracker verb could answer. The S10 incident is a
data gap, not a query gap: no process-review task carries a story, so a filter
would return nothing without a backfill. This is a genuine but small
trade-off: one additive read-surface change (`list --story`, plus a `story` key
in `list --json`) against accept-and-document. Recommendation in section 4.

## 2. Which incidents still reproduce

| Incident (F10 text) | Query an agent needed | Output today | Verdict |
|---|---|---|---|
| S4 "closed by round #461" while the story is IN-PROGRESS | state of story S4 | `strk show epic:schema-review/S4` -> `[BLOCKED]`, with episodes and the blocker; `strk show 461 --json` -> `epic plugin-implementation, story S4, DONE`. Two different epics both have an "S4" | answerable; a reading error. Story ids are epic-scoped, which invites it |
| 20 "stale titles" counted where 14 were open | count of open tasks titled "S4 ..." | `strk list --status OPEN --json` returns 36 rows with `ref,title,status,parked`; a count needs a client-side filter. A title text filter does not exist | answerable by counting JSON rows; the 20-vs-14 divergence is the failure-mode doc's F4 (`:233-241`), not a query gap |
| ruling of 2026-09-09 read as silent on session links | read a prose ruling | not a tracker record (F6's ground, `:306`) | out of F10's reach |
| #348-#350 attributed to S10 | "which tasks belong to S10" | `strk list --epic process-review` lists 37 tasks, no story column; `strk show N --json` per task: story is `-` for all 37 | **query missing AND data missing.** The row 30 correction (`strk epic show process-review`, worklog 30) says the three "sit in the epic with no story" |
| memory claim "audit skill debt open" repeated | read a memory file | not a tracker record | out of reach |
| brief counts from memory (45 vs 63 paths) | `git status` | a git fact, not a tracker fact | out of reach |

Which queries remain impossible with the read verbs (`strk help list`:
flags `--status --epic --parked --labels --json` only):

- tasks of a story: `strk list --epic schema-review --story S4` ->
  `{"error":{"code":"usage","message":"list: flag provided but not defined: -story"...`.
  The only route is one `strk show N --json` per task of the epic. `list --json`
  keys are `ref,title,status,epic` only (checked over `--epic schema-review`);
  `epic show --json` lists stories as strings and no tasks.
- text search over titles or notes; no `--search`.
- "tasks with no relation" or "with a story": `rel tree` is per task.

Attribution coverage (client-side loop over `show --json`): of 42 non-terminal
tasks (OPEN, IN-REVIEW, NEEDS-TRIAGE), 4 carry epic and story, 30 epic only,
8 neither. The tasks of the oldest story ids exist only by title.

Frequency (journal, verb `list`, 357 calls): `-story` undefined 15 times
(2026-09-15, 09-17, 09-28, 10-03, 10-04, 10-10), `-all` 5, `-type` 3. The
journal's own analysis counted the story guess as the top guessed-syntax class
(`docs/research/2026-10-08-355-journal-second-analysis.md:72`, 6 refusals in 5
sessions at its cut) and named the filter as a candidate cure (`:143-146`). The
`show` verb: 2,628 calls; a per-task story loop is the cost an agent pays
instead.

Code and spec facts that bear on the options:
- `tasks.story` exists since schema v3; `create --story` and `edit --story`
  write it (`strk help create`, `strk help edit`); `show` prints it
  (`strk show 461 --json` keys include `story`).
- `list` is specified at `docs/v0-spec.md:3486`; every filter there is an
  equality test with a refusal for unsatisfiable combinations (`--epic`
  unknown slug refused, `--status LABEL` and `--parked` guards). A story filter
  would follow the same pattern: story id is epic-scoped, so a refusal of
  `--story` without `--epic` or a story the epic lacks is the existing shape.
- Reverse lookup has precedent in `show` (`docs/v0-spec.md:3485`, artifacts
  list their linked tasks, epics, stories).
- Already on the books: `docs/research/2026-10-08-279-contract-delivery-after-the-plugin.md:98`
  lists "`list --story` as a filter" under #279 (now in epic prior-alignment,
  `strk show 279`); `docs/research/2026-10-10-schema-review-s4-options.md:193`
  says it is "verb surface", no DDL. So no schema version is needed.

## 3. Options

| # | Option | What changes | Spec / schema | Cost | Reversibility | Prior-knowledge fit |
|---|---|---|---|---|---|---|
| A | Accept and document | Nothing in the binary; the working contract says to read story membership with `show N --json`; the failure doc's F10 stands as noted | none / none | zero code; keeps a 1-call refusal plus an N-call loop per story query | fully | n/a |
| B | `story` key (and a text marker) on `list` rows | `list --json` rows gain `story` when set, like `show`; agents filter client-side | spec proposal (verb output) / none | small: one field in one verb; a JSON-key addition, existing consumers unaffected unless they reject unknown keys (not checked) | additive, removable by amendment | GitHub `gh issue list --json milestone`, Linear's issue field: a list that shows the group |
| C | `list --story SID` filter (needs `--epic`) | new flag, equality test, refusal of unknown story as `--epic` does; `--json` carries it | spec proposal (flag) / none | small: same pattern as the three guards at `:3486`; tests and a help line | additive; a later removal costs a deprecation | `gh issue list --milestone`, JQL `sprint = X` / `parent = X`: the group filter is the most-expected one; the journal shows agents already type it |
| D | `show epic:E/S` lists its tasks | story view gains a tasks block and a `tasks` JSON key (reverse lookup, precedent `:3485`) | spec proposal (verb output) / none | small-moderate; changes a verb that has two renderers (text, JSON) | additive | Jira epic/sprint pages list their issues; GitHub milestone page too |
| E | Backfill: attribute open tasks to their stories with `edit --story` | data work, existing verb; nothing for S10 until someone decides membership | none (existing verb; attribution of old tasks is a tracker record under #312's umbrella) / none | one pass over 30 epic-only tasks of 42; but membership has to be decided by a person | per task | n/a |
| F | `list --search TEXT` over titles/notes | text filter | spec proposal / none | moderate (notes reach 15,056 chars, per the note-length row of the measures table in `docs/research/2026-10-08-tracker-failure-modes-observed.md`); no incident needs it | removable | `gh issue list --search`, JQL `text ~`: familiar, but **no F10 incident or journal refusal asks for it** (only `-all`, `-type`, `-story` appear) |
| G | A SQL/query verb | read-only `query` verb | spec proposal / none | large; widens the contract against the owner's mechanical-guard line | hard | JQL is a query language; rejected here by the rule that agents do not run SQL and by "reject complex mechanics for rare cases" |

Notes: B and C compose; C needs B's key for `--json` consistency but not the
other way. D answers the same query from the story side and removes the need
for a flag, but not for per-task listings. E is a prerequisite of value for any
of B, C and D: with 4 of 42 open tasks attributed, today's filter would
answer correctly for those four only.

## 4. Recommendation and why

Case: **genuine but small trade-off**, with the non-tracker incidents (the
memory claim, the git count, the prose ruling) outside any tracker cure and
the S4/S10 incidents partly reading and data errors.

Cheapest-first reading:
1. A for the incidents that no tracker query can answer (memory, `git status`,
   prose rulings). No mechanism is proportionate there.
2. For the one recurring query gap, C with B's key is the cheapest deterministic
   cure: no schema, same pattern as three existing guards, and it removes a
   refusal that 15 agent calls hit on 6 days. It should travel inside #279's
   candidate list (`docs/research/2026-10-08-279-contract-delivery-after-the-plugin.md:98`)
   or its own small proposal, not both: the list is one verb change.
3. E is the condition for C to be worth anything: a filter over an
   unattributed corpus returns a misleadingly short list, the same silent
   failure as the 20-vs-14 count. So C is only worth shipping if the S4/S10
   style attribution is made routine (for example `create --story` used when
   an epic is given); that is a working-contract question, not code.

WONT-DO of C is also legitimate: the cost of the gap is one refusal plus a
`show` loop; the price of the incident it enabled was a corrected story title.
Evidence that it matters: the F4 line "A session took S4's task list from the
title because `list` has no story filter"
(`docs/research/2026-10-08-tracker-failure-modes-observed.md:243-244`), and the
journal's 15 repeats. Evidence that it does not matter much: 4 of 42 open tasks
carry a story, so the filter would be near-empty today.

Not chosen: F (no demand in the journal), G (contradicts the contract rule
against raw SQL and the owner's "reject complex mechanics").

## 5. Not checked

- Whether any consumer of `list --json` rejects unknown keys (option B).
- The wording of any amendment: this document proposes none, and the owner has
  not ruled on #279's re-homing of the story filter.
- Whether the 15 refused `--story` calls were by agents who then fell back to
  a `show` loop (the journal rows do not link the follow-ups; not traced).
- The counts in section 2 were read from the live tracker at dump
  `0c0d1031f233`; the 4/30/8 split is my client-side loop, not a verb output.
- The "related cost" paragraph (tracker writes deferred during `make gates`,
  `:442-445`) is about the build, not queries; outside this question.

