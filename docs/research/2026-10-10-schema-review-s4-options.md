# Schema-review S4: options for task relations (#312) and the riders of the next schema version

Date: 2026-10-10. Epic `schema-review`, story S4. Class: options research; it
decides nothing. All counts are **as of dump b4b8d63c62a2** (HEAD 1c119a5),
measured by loading the tracked dump into an in-memory SQLite outside the
repository (`git show HEAD:.selftracked/dump.sql`, then Python `sqlite3`
`executescript`); the queries are restated next to each figure.

Standing principles used below, cited where they bite:
**P1** cheapest proportionate cure; prove a risk real and frequent before a
fix (`docs/research/2026-10-07-round-461-owner-items-rulings.md:16-18`).
**P2** deterministic mechanical guards over agent instructions
(`docs/research/2026-10-04-runnable-criteria-provenance-gate-options.md:144`).
**P3** the most general contract over one shaped by a single pilot, and
**P4** facing an ambiguous corpus, refuse and ask rather than guess
(`.claude/CLAUDE.md`, section "Decision forks"). **P5** no adversary
(owner, 2026-10-09; no tracked text found, taken from the brief).

## 1. What the tracker does today (facts the options rest on)

- One relation table, four types: `CHECK (type IN
  ('depends','relates','supersedes','duplicates'))` (`internal/schema/ddl.sql:115`).
  A new type is a DDL edit, hence a schema version (`ddl.sql:3-6`).
- **Verbs already read `depends`.** `v_ready` keeps a task off the ready
  frontier while any `depends` target is not DONE/WONT-DO/DUPLICATE
  (`ddl.sql:342-348`); `prime` (`internal/verb/prime.go:428`), `list`
  (`internal/verb/tasks_list.go:199`) and telemetry
  (`internal/verb/telemetry.go:325`) read that view.
- **No rule and no status verb reads `depends`.** The only R-rule over
  `task_links` is R7, on `duplicates` (`internal/rules/rules.go:125-157`);
  `set-status` touches only `duplicates` rows (`internal/verb/tasks_status.go:281-285`).
  So `depends` "does not stop an early `set-status DONE`"
  (`docs/research/2026-09-27-three-architectural-risks.md:44-46`).
- **The contract already says ordering is a `depends` edge, never prose:**
  `plugin/skills/selftracked/references/PROMPT.md:273-276` and the help page
  `internal/verb/help_relations.go:27-30` (amendment
  `the-contract-says-when-a-link-is-made`).
- `create` has no relation flag (`docs/v0-spec.md:3462`, signature: `--home`
  only); `import` already carries per-task `links[]` of the three `rel` types
  (`docs/v0-spec.md:1494-1499`).
- A story groups tasks only inside one epic (`ddl.sql:86-97`); `parked` is
  free text (`ddl.sql:82-83`).

Measured usage (as of dump b4b8d63c62a2):

| Measure | Value | Query |
|---|---|---|
| tasks / non-terminal | 496 / 47 | `status` group-by |
| `task_links` by type | depends 29, relates 48, duplicates 1, supersedes 1 | `GROUP BY type` |
| non-terminal tasks with any link | 14 of 47 | link in either direction |
| tasks whose title, note or park reason cites another task `#N` | 280 of 496 | regex `#(\d{1,4})\b`, existing id, not self |
| distinct (citing, cited) pairs / of them with no link either way | 649 / 579 | same |
| ... among non-terminal citing tasks | 97 unlinked pairs from 36 tasks | same |
| links whose pair is cited by `#N` in either endpoint's text | 55 of 79 | same regex |
| pairs joined by an ordering phrase (`after`, `before`, `waits on/for`, `depends on`, `part of`, `closes after`, `gated on`, `blocked by`, `follows`, `once` + `#N`) / unlinked | 29 / 27 (all history) | phrase regex |
| ... with a non-terminal source and no link | 3: #226 "waits on" #411 (OPEN), #390 "before" #309 (DONE), #485 "after" #483 (DONE) | same |
| parked non-terminal tasks / reason cites a task | 18 / 5: #61→#66 DONE, #228→#226 OPEN, #341→#309 DONE, #476→#474 OPEN, #477→#473 OPEN | park reason regex |
| parked reason waits on a story | 1: #473 ("after S5 and S6") | `\bS\d+\b` in reason |
| umbrella-shaped groups ever | 1: #277 over #303-#307 (5 `depends` rows, note "umbrella closes when this round's task is DONE") | link notes; "umbrella" in text: #277, #312 only |
| `depends` pairs both terminal / dependent closed **before** its target | 21 / **0** | last `set-status` event seq of each endpoint |
| `depends` rows with a terminal source and non-terminal target | 0 | join on status |

The one umbrella's parts sit in **four epics** (#303-#304 process-review,
#305 telemetry, #306 plugin-implementation, #307 schema-review; same query),
so a story could not have held that group.

## 2. Sub-question (1): a group of tasks as a schema fact

| Option | What changes | Benefit on this data | Cost / class | Risk |
|---|---|---|---|---|
| **1A** Convention on `depends`: the umbrella `depends` on each part; contract and `rel` help say so | PROMPT.md `rel` bullet + help text; no DDL | Covers the only case (#277), which already uses it; the umbrella leaves ready while parts are open and re-enters when they all close (`ddl.sql:342-348`) — the "closing the parts could not close the umbrella" symptom of #312 is gone once the edges exist | light amendment if wording only (`openspec/README.md:14-17`); no bump | "Ordering" and "membership" share one type; `rel tree` cannot tell them apart except by the edge note |
| **1B** New type `part-of` (part → umbrella) | DDL CHECK, `v_ready` (umbrella not ready while a part is open), `rel add/tree/cycles`, import door, load steps, R-rule, migration step | Display distinction for 1 group in 496 tasks | full amendment; rides the bump; the per-version load/vocabulary work of every type change (`internal/load/steps_v2.go`, 150 lines, is one prior version's step) | Two edge types answering the same ready question; a pilot-shaped type (P3) from one instance (P1) |
| **1C** Umbrella as a task attribute (`tasks.umbrella INTEGER REFERENCES tasks`) | New column, FK, verbs | Single-parent tree; same benefit as 1B | full, bump | A part could not belong to two groups; second home for a fact `depends` already states (failure class F4, `docs/research/2026-10-08-tracker-failure-modes-observed.md:233`) |
| **1D** Groups are stories | none | none for #277: its parts span four epics | — | Forced out by the measurement above |

**Recommendation: 1A.** P1: one umbrella in 496 tasks, and the existing
edge already produces the wanted ready behaviour. 1D is contradicted by the
data; 1B/1C buy only display.

## 3. Sub-question (2): status coupling and constraints

| Option | What changes | Benefit | Cost / class | Risk |
|---|---|---|---|---|
| **2A** Nothing new | — | — | — | Early close stays possible (risk doc :44-46) |
| **2B** `set-status DONE` refuses while any `depends` target is non-terminal, naming it; WONT-DO and DUPLICATE stay allowed (abandoning is legal) | verb refusal in `tasks_status.go` + §6.2 `set-status` row + tests | Mechanical (P2). Historical refusals it would have caused: **0 of 21** terminal pairs, so no workflow breaks; prevents the #277/#352 class only where the edge exists | full amendment (code); no bump needed | A target reopened later re-creates the contradiction (reopen is legal: `ddl.sql:298`) |
| **2C** Same refusal as a trigger on `tasks` | DDL trigger | Binds every process, not only the verb | full + bump; trigger on the UPDATE path only, import INSERTs bypass (`ddl.sql:291-292`) | P5: no adversary, so binding raw SQL buys nothing over 2B |
| **2D** Advisory verify rule: a DONE task with a non-terminal `depends` target (catches reopen and import) | one pure-SQL rule in the fast set, §7 row | Detects what 2B cannot (reopen after close); today **0** findings | full amendment; no bump | Advisory noise: none measured |

"Parked or WONT-DO parts are accounted for" is already answered by the view:
WONT-DO counts as finished, a parked part is non-terminal and keeps the
umbrella out of ready (`ddl.sql:345-347`). Nothing to add.

**Recommendation: 2B + 2D**, verb-and-rule, outside the DDL. They need no
schema version; they may ride the pack for review economy but do not have
to wait for it.

## 4. Sub-question (3): dependencies that verbs read

Premise partly wrong: the ready frontier already reads `depends`
(section 1). What no verb reads is a **wait that is not a task edge**:

- park reasons that cite a task: 5 live (#61, #228, #341, #476, #477); of
  those #341 has a `depends` edge to #309, which is DONE, and is still
  parked, so the met condition is hidden by the park (query in section 1);
- a wait on a story: #473 (park reason), and Risk 5
  (`docs/research/2026-09-27-three-architectural-risks.md:102-113`);
- waits on events (a path touched, a push, a date): #465, #470, #471, #478,
  #493 and failure class F1 (`...tracker-failure-modes-observed.md:68-129`).

| Option | What changes | Benefit | Cost / class | Risk |
|---|---|---|---|---|
| **3A** Contract: a wait on a task is a `depends` edge, not a park | PROMPT.md + `park` help | #228, #476, #477 would surface by themselves when the target closes | light | instruction, not a guard (P2) |
| **3B** Advisory rule: parked task whose `depends` targets are all terminal | one fast-set rule | today 1 finding (#341) | full amendment; no bump | — |
| **3C** `depends` may target a story (`task_story_links` or a story column on the edge) | DDL, `v_ready`, `rel`, load, migration | 1 live case (#473) + Risk 5's one | full, bump | new graph type for 2 cases (P1) |
| **3D** Typed park triggers (task / story / path / date) | `parked` becomes structured | F1's 5 event-waits, but each kind needs its own evaluator (git diff, push, clock) | large; bump | elaborate mechanics for rare kinds (P1) |

**Recommendation: 3A + 3B now; 3C and 3D not taken** unless the owner
weighs the story-wait as frequent. The workaround for a story wait — a task
that stands for the story's commit, used for #352 (risk doc :110-113) —
exists.

## 5. Sub-question (4): deriving links from what the record states

| Option | What changes | Benefit | Cost / class | Risk |
|---|---|---|---|---|
| **4A** `create` gains `--depends N` / `--relates N` (repeatable), the creator's own knowledge at the door, mirroring import's `links[]` | verb + §6.2 row | Mechanical at the moment of knowing; 24 of 79 existing links are not cited in text at all (e.g. #371-#375 chain), i.e. they came from knowledge, not prose | full amendment (code), no bump | — |
| **4B** `create`/`edit` print a hint when the text pairs an ordering phrase with `#N` and no edge exists | verb, a fixed phrase list | live: 3 note pairs + 3 park pairs; historic: 27 unlinked ordering pairs | full, no bump | phrase list is a guess; hint only |
| **4C** Hint on every `#N` | verb | — | full | 97 unlinked pairs on 36 of 47 live tasks: noise |
| **4D** Require or auto-create links from `#N` | verb refusal / auto-write | — | full | 579 of 649 cited pairs are unlinked: most citations are evidence, not relations; guessing the type from prose is P4's ambiguous corpus — refuse and ask, never guess |

**Recommendation: 4A, optionally 4B.** 4C and 4D are contradicted by the
precision measured above and by P4.

## 6. Riders

### 6.1 #396 — DDL comment corrections (seven items in its note)

Verified at HEAD: items (1)-(3) `ddl.sql:257-269` (the "no DELETE" list
names the link tables the next paragraph exempts; "shorthand" sentence;
`story_artifacts` missing at 267); (4) correction-row exclusions
`ddl.sql:166-172`; (5) `ddl.sql:216` "a task/epic's narrative home";
(6) `ddl.sql:191-192` "pilot-validated in the parent"; (7) seed comment
`ddl.sql:36-40` (no instance prefix, "documented in PROMPT.md").
Options: **(a)** apply all seven in the bump's DDL and §5 in the same
proposal; **(b)** apply only the factually wrong ones (1, 3, 5, 7).
The file is byte-compared (`ddl.sql:3-8`), so any comment edit is free only
inside a bump. **Recommendation (a)**: no extra cost inside the bump; the
earlier versions' frozen copies keep their text by construction (#396 note).
Dissolves to an applier's checklist; no owner question.

### 6.2 #405 — the `adopt.gitignore` vocabulary

Facts: the value vocabulary is one unversioned map
(`internal/configdomain/configdomain.go:104`) applied by the load door to
every version (`docs/research/2026-10-02-three-risks-after-387-validated.md:58-67`);
this tracker stores `merged`; `declined` is produced by no run; the
meanings are already stated by amendment `merged-means-the-instance-file`
(same doc :71-74); the drift "is a reading problem, not a correctness one"
(:69-70).

| Option | Cost | Benefit |
|---|---|---|
| **5A** Rename `merged` (e.g. to a name saying "instance file"), drop `declined`; per-version value vocabularies; migration step rewriting stored rows | about eight prose and code sites plus tests (#405 note); per-version vocabulary machinery in `internal/load/meta.go` | names match meanings |
| **5B** Rename, keep `declined` | same | same, minus one dead value kept |
| **5C** Withdraw the rider: keep the words, the light amendment stands | 0 | — |

**Recommendation: 5C**, on P1 and the validation's own verdict that the
drift harms reading only. This is a genuine owner question, because the
owner filed #405 as a rider (2026-10-02).

### 6.3 #494 — one tracker branch enforced

Pre-answered: owner ruling 2026-10-09, option B rides this bump (#494
note); a new `meta` key can only arrive with a schema version
(`docs/research/2026-10-09-416-the-tracker-branch-key-needs-a-schema-version.md:10-18`),
and the behaviour to state is already fixed (same doc :37-43: empty default
= no enforcement; write verbs refuse on another branch and on detached
HEAD; `config set` of the key allowed anywhere; `load` and the heal
outside the guard). No option left open; it is one full proposal of the pack.

### 6.4 Classes of #480 that touch the schema

| Class | Schema-touching item | Disposition |
|---|---|---|
| F1 prose waits (`...observed.md:68`) | typed waits | covered by 3A/3B; 3D not taken |
| F2 obligations with no home (:131) | relation to a story; a "waits for owner" task status | story edge = 3C; a new task status is a DDL CHECK change (`ddl.sql:80`) with no measured frequency beyond #423 — needs the owner if wanted |
| F3 one note per task (:186) | structured note entries | **dissolved**: #335 closed 2026-10-10 by the #419 ruling; not reopened |
| F4 one fact in two places (:233) | proposal status as a field | not schema of the tracker's core; out of this bump unless the owner asks |
| F5 two story-state views (:276) | `story unblock` writing a worklog row needs a new `worklog.state` value: the CHECK admits only IN-PROGRESS, DONE, BLOCKED-ON-OWNER, DISSOLVED (`ddl.sql:147`) | genuine option: **6A** add a state (bump, full) · **6B** `epic show` prints the unblock event under the BLOCKED row (verb only, no bump). Recommend 6B (P1: two stories affected, process-review S9 and S10) |
| F6 rulings as records (:306) | new entity | not taken: a new entity for authority/supersession is beyond #312; owner question only if wanted |
| F7 risks outside the tracker (:345) | review-by date field | not taken; parked task with a trigger is the existing form |
| F8 absorption (:381) | partial relation | `supersedes` exists (`ddl.sql:115`); no schema change |
| F9 vocabulary (:397) | none found that needs DDL (`--story` filter, JSON keys are verb surface) | prior-alignment epic |

## 7. Shape of the one amendment pack

Only three items need the DDL: **#494's key** (forced), **#396's comments**
(free inside the bump), and **#405** only if the owner keeps it (5A/5B).
Nothing recommended for #312 needs a schema version. Order:

1. `schema-version-4` proposal (full): DDL comment set (#396), the
   tracker-branch key in the per-version `meta` key set and its verb
   refusal (#494), migration step v3→v4; #405's rename here only if ruled.
2. `depends-gates-done` (full): 2B refusal + 2D advisory rule.
3. `a-park-on-a-task-is-a-depends-edge` (full): 3A contract text + 3B rule.
4. `create-records-its-relations` (full): 4A, plus 4B if ruled.
5. 1A wording (light) can fold into 3's contract edit.

Size: each item within the full ceiling of 16,384 bytes
(`openspec/README.md:17`); 1 is the only one riding the bump; 2-4 are
independent and could land before it. Review tier follows the schema item
(`.claude/critic-lenses.md` §0, ADR 0003).

## 8. What dissolves under the evidence

- (1) groups as stories: forced out (parts across four epics).
- (2) "parked/WONT-DO parts accounted for": already true in `v_ready`.
- (3) "make the ready frontier read dependencies": premise wrong, it does.
- (4) require/auto-derive links from `#N`: contradicted by 579/649
  unlinked citation pairs and by P4.
- #494: pre-answered by the 2026-10-09 ruling.
- #396: no option worth a ruling; all seven inside the bump.
- F3 (#335): closed by the #419 ruling; F8: `supersedes` exists.

## 9. What needs the owner

1. #312 (1): 1A convention on `depends` vs 1B a typed `part-of` — recommended 1A.
2. #312 (2): close guard as verb + rule (2B+2D) vs trigger (2C) vs nothing — recommended 2B+2D.
3. #312 (3): story-targeted `depends` (3C) — recommended not now (3A+3B instead).
4. #312 (4): `create --depends/--relates` (4A) and whether to add the phrase hint (4B) — recommended 4A, 4B optional.
5. #405: withdraw (5C) vs rename (5A/5B) — recommended 5C.
6. F5: `epic show` prints the unblock (6B) vs a new worklog state (6A) — recommended 6B.
7. Whether items 2-4 of the pack land before the bump or wait to ride it.

## 10. Not verified

- The ordering-phrase regex is a heuristic; its 27 historic hits and the
  park-reason pairs were not each read for meaning.
- "0 early closes" uses the last `set-status` event per task; a reopen
  cycle could mask an earlier early close.
- Code size of each option is estimated, not prototyped; no throwaway
  tracker was built.
- The cost of a schema bump was not isolated from the v3 history (that
  range mixes unrelated work).
- P5 has no tracked citation; taken from the brief.
- Whether the F2 "waits for owner" status recurs beyond #423 was not counted.
