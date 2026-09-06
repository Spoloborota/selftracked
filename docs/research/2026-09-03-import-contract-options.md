# Import contract gaps (#238, #242) — options and decision

Date: 2026-09-03 (`date -u`). Repository HEAD at writing: `df6423c7d633`. Tasks
**#238, #242**; target story `pilot-rework` S3. Every `file:line` citation
below was produced by a `grep -n` or `Read` run in this session; every number
either comes from a command run in this session or is quoted verbatim from
the `selftracked log` worklog entry that created the task (cited as such, not
re-derived — the source rehearsal corpus that produced those numbers lives
under a gitignored path and is not read or cited here). This session ran
read-only: no `git` mutation, no `sqlite3` against `.selftracked/db.sqlite`,
no file written other than this one.

## 1. #238 — "every imported entity gets its events row" is false

### 1.1 What is observed

`docs/migration-guide.md:206` (§5, "`--legacy` — the three relaxations")
states, as the section's closing sentence:

> Every imported entity still gets its events row, so the audit trail
> stays whole.

`docs/v0-spec.md` never states this as a general invariant. The one place
the spec states the actual obligation is the `import` catalog cell:

> "The **per-epic** import events row (§10 — one row for each epic that is
> terminal, received worklog rows, or received terminal story rows …)"
> (`docs/v0-spec.md:2522`, mid-cell)

and separately, §10.1's "Importer obligations" bullet (`docs/v0-spec.md:3458`)
lists worklog ordering, increment-splitting/refusal and story materialization
— it says nothing about events at all. So the spec's only sentence on the
subject already scopes the obligation to epics, by three named conditions;
it is the *guide* that generalizes this to "every imported entity."

The task's own creation note (`selftracked log 238`, worklog seq 1016,
2026-08-31) records the empirical trigger: "89 events rows in the dump
against 199 imported entities (stories, worklog rows and path rows get
none)" — a real rehearsal import, not reproduced in this session (its corpus
is not in this repository).

### 1.2 What the importer actually writes to `events`, by entity kind

- **Tasks — one row per corpus row, unconditionally**, terminal or not.
  `insertTasks` appends one `Event{Entity: ref.TaskRef(id), Event: evImport,
  Detail: "import <status> (date:<source>)"}` per task, inside the same loop
  that inserts the row (`internal/verb/import_insert.go:1013-1016`); nothing
  gates this on `status`.
- **Epics — at most one row, gated on three conditions.** `epicEvents`
  (`internal/verb/import_insert.go:1125-1155`) emits one row per slug that is
  terminal (`:1127-1130`), or appears in the worklog source map (received
  worklog rows, `:1140-1142`), or owns a terminal explicit story
  (`:1135-1139`) — the union of the three, one row even if several apply
  (doc comment `:1110-1114`). An epic matching none of the three gets zero
  rows.
- **Stories — never their own row.** `insertStories` /
  `insertExplicitStories` / `materializeStories`
  (`internal/verb/import_insert.go:764-902`) write only to the `stories`
  table; none of the three returns or appends an `Event`. A story's only
  trace in `events` is the transitive one described above: if its epic
  happens to qualify for the aggregate row (terminal, or worklog-bearing, or
  itself the terminal story that triggered the clause), the epic's one row
  stands in for it. A **non-terminal, explicitly-declared `stories[]` row
  with no worklog episodes referencing it, under an epic that is not itself
  terminal and receives no worklog rows**, gets **zero** events rows, ever —
  this is a real, reachable case (a corpus can declare a bare `PLANNED`
  story with no ledger), not a hypothetical.
- **Worklog rows — never their own row, and cannot have one.** `insertWorklog`
  (`internal/verb/import_insert.go:1049-1099`) returns only a `sourceMap` (a
  string), not events; the per-`seq:source` provenance is folded into the
  detail of the one epic-level row above. This is not an oversight to fix by
  adding a row per worklog line — see §1.5.
- **Path rows — never any row.** `insertPaths`
  (`internal/verb/import_insert.go:457-492`) has no `Event` return path at
  all; confirmed by reading the full function body, which ends `return nil`
  with no event ever constructed.

The function `insert` that drives all five (`internal/verb/import_insert.go:
390-418`) documents this precisely in its own doc comment (`:383-389`): "…
one per imported task …, one per epic that is terminal, received worklog
rows, or received terminal story rows, the worklogged ones carrying the
date-source map." The code's self-description already matches the spec
sentence and contradicts the guide's.

### 1.3 What the live (non-import) verbs write for the same three entity kinds

- **Stories: yes, every transition writes its own events row.** `story add`
  → `Event{Entity: storyEntity(slug, sid), Event: evStory, Detail: "add: " +
  title}` (`internal/verb/stories.go:171`); `story start` →
  `:318`; every other lifecycle mutator → `:251`. `storyEntity` renders the
  §4 form `epic:SLUG/SID` (`internal/verb/stories.go:111`). So live use
  writes one row per story per transition; import writes none, ever, for a
  story as its own entity.
- **Worklog rows: also folded, exactly as import does it.** `worklogAdd`
  writes one `Event{Entity: entity, Event: evWorklog, …}`
  (`internal/verb/worklog.go:82`) where `entity` is the **epic or story**
  reference (`internal/verb/worklog.go:78-80`), never a worklog-row-specific
  token. Live use and import agree here: a worklog row is never itself an
  `events.entity`. This is not an asymmetry to close — see §1.5.
- **Path rows: yes, every write gets its own events row.** `paths set` →
  `Event{Entity: dictToken(class, scope), Event: evPaths, Detail:
  setDetail(...)}` (`internal/verb/dict.go:345-349`); `paths move` → the
  same shape (`internal/verb/dict.go:521-525`). Import's `insertPaths`
  writes the identical `path_dictionary` row (`internal/verb/import_insert.go:
  485-489`) with **no** matching event. This is the one clean, unambiguous
  asymmetry: the same table, written by two doors, one of which is always
  silent in `events`.

### 1.4 Which `verify` rules touch events coverage

- **R8** (`internal/rules/rules.go:185-236`, spec row `docs/v0-spec.md:2693`):
  every **existing** `events.entity` must resolve to a real entity (grammar
  + existence), except `paths`/`config`/`gate-skip` events (instance-scoped
  by event type, `:187-194`) and the corpus-fingerprint `import` row
  (`:206-215`, `docs/v0-spec.md:2693`'s second exemption). This is a
  referential-integrity check on rows that already exist — it has no
  opinion on whether an entity lacking any row should have one.
- **R12** (`internal/rules/rules.go:373-430`, spec row `docs/v0-spec.md:2697`):
  flags exactly three shapes, no more — a **terminal task**
  (DONE/WONT-DO/DUPLICATE) with no `set-status`/`import` row for `#id`
  (`:375-386`); a **terminal epic** (CLOSED/DISSOLVED) with no `import` row
  whose detail records the transition (`:398-413`); a **DISSOLVED story**
  with neither its own terminal worklog row nor its epic's `import` row
  (`:417-429`). A `PLANNED`/`READY`/`IN-PROGRESS`/`BLOCKED` story, a
  worklog row, or a path row is **out of R12's scope by construction** —
  it checks terminal states only, and only for these three kinds.
- **R17** (spec row `docs/v0-spec.md:2701`) is unrelated: it is a
  stored-value shape/UTF-8/control-character/date-form re-check, with no
  clause about events coverage at all (confirmed by reading the full row).

**No verify rule anywhere enforces "every entity gets an events row."** The
guide's sentence is not just imprecise about import specifically — the
underlying invariant it states does not exist as a checked contract for
*any* writer, live or batch, for stories or worklog rows.

### 1.5 `events.entity` identity per kind (why worklog rows are different in kind, not just in coverage)

The §4 reference grammar `ref.Parse` recognizes exactly four kinds:
`Task`, `Epic`, `Story`, `Artifact` (`internal/ref/ref.go:20-24`) — a task
is `#id`, an epic is `epic:SLUG`, a story is `epic:SLUG/SID`
(`internal/ref/ref_test.go:20-21` shows the parsed shapes). **There is no
grammar production for a worklog row.** A worklog row cannot become an
`events.entity` without a schema/grammar change (e.g. minting a fifth `Kind`
and a token shape such as `epic:SLUG#seq`), which is why both the live verb
and the importer fold a worklog write into its epic or story's entity
instead — this is a structural fact about the reference grammar, not an
inconsistency to fix as part of #238.

Path rows sit outside the §4 grammar too, but they are not identity-less:
`dictToken(class, scope)` (`internal/verb/dict.go:172-177`) is the row's own
token, deliberately R8-exempt as "instance-scoped" rather than a §4
reference (`internal/rules/rules.go:187-194`, spec text `docs/v0-spec.md:
2073-2077`) — the exemption is from R8's *existence* check, not a statement
that the identity is meaningless. Live `paths set`/`move` address it in
`events` every time (§1.3); the importer could too, since the identity
already exists and is already exempt from the one rule that would otherwise
need to resolve it.

### 1.6 Options

**A — the importer writes the missing per-story and per-path rows.**
Add one `Event{Entity: storyEntity(epic, id), Event: evImport, Detail: …}`
per declared/materialized story in `insertStories`'s callers, and one
`Event{Entity: dictToken(class, scope), Event: evImport, Detail: …}` per row
in `insertPaths`. *Cannot* add a per-worklog-row event — §1.5 shows there is
no identity for one to carry; the epic-level aggregate stays the only trail
a worklog row gets, exactly as the live verb already accepts. *Consequences:*
closes the two real gaps (a non-terminal, worklog-less declared story; every
path row) without touching R8 (a story/path entity that now has an events
row still resolves — R8 checks existence of what's *referenced*, and the
referenced row now exists by construction) or R12 (R12's DISSOLVED-story
clause already accepts *either* the story's own worklog row *or* the epic's
import row as sufficient — a new per-story row would be a third, unused-by-
R12 sufficient condition unless R12 is separately amended to also accept it,
which is optional new scope, not required to make R12 pass). *Spec touch:*
§10's catalog cell and §10.1's "Importer obligations" bullet both need the
per-story and per-path clauses added; this is new normative text (the spec
currently promises less than this option would deliver), so it travels the
amendment flow. *Scope not covered:* worklog rows remain uncovered by
construction — this option cannot make the guide's literal sentence true;
see option B for what closes that residue.

**B — narrow the guide's sentence to what the importer (and every writer)
actually does.** Replace `docs/migration-guide.md:206`'s sentence with a
statement scoped by kind, e.g.: "Every imported task gets its own events
row. Each epic that is terminal, received worklog rows, or received a
terminal story gets one aggregate import row carrying the worklog
provenance. A worklog row has no events identity of its own — live
`worklog add` folds it into its epic or story's row the same way import
does. [Stories / path rows get none today, pending #238 — delete this
clause if A lands first]." *Consequences:* guide-only, no code or schema
change, zero risk to existing tests, and it is the cheapest way to make the
document true today. It does **not** close the story/path gap the task's
title actually flags as a defect (it documents the gap instead of fixing
it) — legitimate only if the owner decides the current behavior is the
intended contract, not merely unfinished.

**C — close only the path asymmetry, leave stories as a documented residue.**
A middle path visible directly in the code's own reasoning: `epicEvents`'s
doc comment (`internal/verb/import_insert.go:1110-1124`) treats "the epic's
one row stands in for its terminal story" as a **deliberate** design
decision (it explains *why* a DISSOLVED story matches through the epic's row
rather than needing its own), not an oversight — extending that pattern to
non-terminal stories would need a new decision about what those rows should
mean, since R12 never asks about them. Paths carry no such reasoning
anywhere in the code; `insertPaths` writing nothing next to `paths
set`/`move` writing something for the identical table looks structurally
like a gap, not a decision. So: adopt A's path-row half only, adopt B's
wording for stories and worklog rows (state plainly that a non-terminal,
worklog-less story gets no trail, by the same logic R12 already accepts for
its terminal cousin). *Consequences:* smallest code change (one call site,
`insertPaths`), smallest spec touch (one clause), and the guide sentence
becomes accurate without inventing a new per-story obligation nobody asked
for. *Spec touch:* still an amendment (the path-row obligation is new
normative text), but narrower than A.

None of the three options is forced by anything already decided — this is
the fork the task's own note names ("which contract is intended"). **A**
and **C** are spec-touching and code-touching; **B** alone is guide-only.

### 1.7 Interaction with the corpus-fingerprint `import` row

The repeat-corpus guard (`internal/verb/import_insert.go:393`,
`guardRepeatCorpus` at `:433-456`, amendment `import-tasks-refuse-a-repeat-
corpus`) writes one `Event{Entity: "corpus:<sha256>", Event: evImport}`,
prepended to the returned list (`:414-416`) ahead of every per-task and
per-epic row, R8-exempt by entity **shape and event type together**
(`internal/rules/rules.go:206-215`, spec `docs/v0-spec.md:2693`'s second
exemption). Adding per-story or per-path rows under any option above is
purely additive to the same `events` slice `insert` already assembles and
returns in one transaction (`internal/verb/import_insert.go:416-417`) — the
guard only inspects entities matching the `corpus:` shape and the `import`
event name together (`internal/rules/rules.go:213`), so new rows under
`epic:SLUG/SID` or a path token are invisible to it and change nothing about
how the guard checks or records a repeat. **No interaction found.**

## 2. #242 — the corpus format cannot express a task's home or artifacts

### 2.1 What the corpus format accepts today

Both readers parse exactly five sections, no more:

- JSON: `corpus` struct fields `Paths`, `Epics`, `Stories`, `Tasks`,
  `Worklog` (`internal/verb/import.go:87-91`).
- md-table: section constants `secPaths, secEpics, secStories, secTasks,
  secWorklog` (`internal/verb/import_mdtable.go:15-19`), and `knownColumns`
  (`internal/verb/import_mdtable.go:472`) defines columns for exactly those
  five headings.

`docs/v0-spec.md:3448-3450` states the same list for md-table by name
("`paths`, `epics`, `stories`, `tasks`, `worklog`") and, in the same
passage, that criteria are JSON-only because md-table has no way to express
nested structure — the precedent this section's options reuse in §2.4.

`taskRowIn` (`internal/verb/import.go:164-173`) has fields `Title, Status,
Note, Epic, Date, DupOf, FutureIncrement, PointerNote, OwnerSteer` — **no**
links or artifacts field of any kind. `Epic` is the task's owning-epic
column (`tasks.epic`), unrelated to R13's "home" concept — see §2.2.

### 2.2 What R13 actually checks as "homed"

`docs/v0-spec.md:2698` (table row R13): "Advisory: OPEN tasks with no
**live** `home` link." The code (`internal/verify/rules_fs.go:579-591`):

```
SELECT t.id FROM tasks t
WHERE t.status = 'OPEN' AND NOT EXISTS (
    SELECT 1 FROM task_artifacts ta JOIN artifacts a ON a.id = ta.artifact
    WHERE ta.task = t.id AND ta.role = 'home' AND a.archived = 0)
```

"Homed" is **exactly**: a `task_artifacts` row for this task with
`role = 'home'` joined to a **non-archived** `artifacts` row. Nothing else
counts:

- `tasks.epic` (the task's owning-epic FK) does not appear in this query at
  all — an imported task carrying `"epic": "some-slug"` is not homed by that
  fact, contrary to how the task's own research framing ("epic/story home
  fields") might read.
- `task_links`/`rel` (task-to-task `depends`/`relates`/`supersedes`
  /`duplicates`, `internal/schema/ddl.sql:98-105`, written only by `rel
  add`/`rel rm`, `internal/verb/relations.go`) never appears in R13 either
  — `rel add` only accepts task ids on both sides
  (`relations.go`'s `taskID(pos[0])`/`taskID(pos[2])` in `relAdd`,
  confirmed at the call sites around `internal/verb/relations.go:81-90`),
  so it cannot express a task→artifact "home" relationship even in
  principle.

So R13's actual homing mechanism is `task_artifacts` with `role='home'`,
written today only by the live `link` verb.

### 2.3 The schema and verb vocabulary a corpus section would have to match

- `artifacts` (`internal/schema/ddl.sql:162-170`): `id, class, scope,
  relpath, archived, note`, FK'd to `path_dictionary(class, scope)`, UNIQUE
  on `(class, scope, relpath)`.
- `task_artifacts` / `epic_artifacts`
  (`internal/schema/ddl.sql:172-181`, `:182-191`): `(task|epic, artifact,
  role, note)`, `role` a closed `CHECK` vocabulary: `'home',
  'origin-research', 'evidence', 'grounding', 'decision-package', 'adr',
  'workdir', 'output', 'report', 'run'` — the same list is mirrored in Go as
  `linkRoles` (`internal/verb/artifacts.go:281-284`).
- Written today by `link`/`unlink` (`internal/verb/artifacts.go:51-89`),
  specifically `insertLink` (`:249-269`) via `ensureArtifact`
  (`:375-412`) and `containedPath`/`realFileUnderRoot`
  (`:423-435`, `:453-475`).
- `task_links` (`internal/schema/ddl.sql:98-105`): `(from_task, to_task,
  type, note)`, `type` closed to `'depends','relates','supersedes',
  'duplicates'`, written by `rel add`/`rel rm`
  (`internal/verb/relations.go`) — task-to-task only, irrelevant to R13 (§2.2).

Two validation facts from `ensureArtifact`/`containedPath` that any
corpus-time equivalent inherits: (1) the artifact's `(class, scope)` must
already be a registered `path_dictionary` row — from this corpus's own
`paths[]` section or already present in the instance
(`internal/verb/artifacts.go:378-387`, `not-found` if absent); (2) unless
the class is `ephemeral`, **the file must exist on disk under the
registered root at write time** (`internal/verb/artifacts.go:429-431,
453-462`, `os.Stat`, `not-found` on failure). A corpus-time link section
that reuses this exact validation would require the referenced files to be
physically present in the target instance's working tree when `import`
runs — true for a migration corpus pointing at files that already exist in
the adopted project, but a real constraint to state, not an incidental one.
`checkLinkRole`'s violation is code `constraint`, not `usage`
(`internal/verb/artifacts.go:295-301`, `refuseConstraint` →
`internal/verb/tasks.go:127-129`).

### 2.4 Options for the corpus section shape

**A — per-task `links[]` and `artifacts[]` arrays (recommended).**

```json
{"tasks": [{
  "title": "Wire the export path",
  "links": [{"type": "depends", "target": "#3"}],
  "artifacts": [{"path": "research@backend:2026-05-01-export.md", "role": "home"}]
}]}
```

- *Validation:* `links[].type` against `task_links.type`'s vocabulary
  (`depends|relates|supersedes` — never `duplicates`, which `dup_of` already
  owns per the 2026-09-02 research §1); `links[].target` must resolve to a
  task, either an **absolute pre-existing id** (same constraint `dup_of`
  already lives under, `internal/verb/import_insert.go:977-982` per the
  2026-09-02 research §1's citation — a corpus cannot predict a not-yet-
  assigned `AUTOINCREMENT` id) or a **same-batch corpus position**, which
  needs its own resolution pass run after all tasks are inserted (the same
  problem `dup_of` was built to avoid, so an in-batch target needs a
  distinct, position-based spelling — e.g. `"target": "tasks[2]"` — rather
  than overloading the same field with two id spaces). `artifacts[].role`
  against `linkRoles`; `artifacts[].path` resolved exactly as `ensureArtifact`
  resolves a live `link` call (§2.3), including the on-disk existence
  check.
- *Refusal tokens:* reuse `usage` for shape/vocabulary mistakes and
  `not-found` for an unresolvable target/root/file — the same tokens the
  live `link`/`rel` doors already use for the identical mistakes; no new
  token needed.
- *R13 effect:* an OPEN task whose corpus row carries an `artifacts[]` entry
  with `role: "home"` resolving to a live artifact clears R13 for that task
  on import — the rehearsal's 17 R13 advisories (per the task's own
  creation note, `selftracked log 242`, worklog seq 1020: "the JSON corpus
  schema has exactly five sections and no artifact/link field on any …
  R13 fires on OPEN tasks only") would drop to however many of those 17 the
  source data actually names a home for; the importer can only record what
  the corpus states, not invent identities.
- *Schema impact:* **none** — `task_artifacts`/`epic_artifacts`/`task_links`
  already exist exactly shaped for this (confirmed §2.3).
  *md-table equivalent:* **none, by the existing `criteria` precedent**
  (§2.1) — the md-table reader has no construct for a nested array on a row,
  so a task authored in md-table simply cannot carry links/artifacts, same
  as an epic authored in md-table cannot carry `criteria` today
  (`docs/v0-spec.md:3448-3454`). This is documented, not refused.
- *Spec/test-design:* §10's catalog cell and §10.1 gain a new obligation
  paragraph; `docs/migration-guide.md`'s §4 (the corpus) documents the new
  fields and the md-table exclusion; new `TC-IMP-121`+ rows (next free id
  after `TC-IMP-120`, `docs/v0-test-design.md:4165`) for: a resolving
  `artifacts[]` entry clearing R13; an unresolvable root/file refused
  `not-found`; a bad role refused `constraint`; an in-batch `links[]` target
  resolving correctly; a cross-batch (absolute-id) target resolving
  correctly; an md-table corpus that simply has no way to carry the field
  (documentation-only leg, not a refusal leg).

**B — a single top-level `links` section keyed by task reference.**

```json
{"links": [{"task": "#3", "kind": "home", "artifact": "research@backend:2026-05-01-export.md"}]}
```

Needs the identical target-resolution logic as A (in-batch vs. absolute id
for `task`) and the identical artifact/role validation, so it does not avoid
any of A's validation cost. Its only structural difference is locality: a
corpus author editing `tasks[]` does not see a task's links inline, unlike
every other nested construct the format already has (`criteria[]` nests
under its epic, `increments[]` under its worklog row) — so B breaks the
format's existing idiom rather than extending it, for no offsetting benefit
found in this research. Not recommended over A.

**C — minimal `epic`/`story` "home" fields on tasks only, no artifacts.**
This option, as posed in the task's own research framing, **does not
address the defect at all**: §2.2 established that R13 never reads
`tasks.epic` (or any story reference) — it reads `task_artifacts.role =
'home'` exclusively. A task importing with an explicit owning epic or story
is unrelated to whether it is "homed" in R13's sense; an epic/story field
already exists on tasks today (`taskRowIn.Epic`, `internal/verb/import.go:
168`) and demonstrably does not clear R13 for any task, since the schema
query at §2.2 does not join `tasks.epic` at any point. This option should
be dropped rather than adopted — it is not a smaller version of A, it is a
different feature that happens to share the word "home" informally.

### 2.5 Existing fixtures a new section could extend

No dedicated static corpus fixture (JSON or md-table) lives in any
`testdata/` directory: `internal/verb/import_test.go` builds `corpus{}` Go
struct literals directly (e.g. `internal/verb/import_test.go:1886, 1892,
1898, 1904, 1912`) and writes generated JSON to a per-test temp file
(`path := filepath.Join(dir, "corpus.json")`, `internal/verb/import_test.go:
86`) rather than reading a checked-in file. The one static, git-tracked
corpus in the repository is `docs/v0-bootstrap-corpus.json` (65 lines;
`epics: 1, stories: 19, tasks: 5, worklog: 17` — read and counted this
session), which is this project's own self-hosting bootstrap corpus, not a
disposable test fixture — extending it to exercise a new links/artifacts
section would mean adding real, load-bearing data about this repository's
own tracker, not a synthetic test case; a new `TC-IMP` unit fixture should
instead follow the existing pattern and construct its `corpus{}` literal
directly in `import_test.go`, as every other recent `TC-IMP-11x` case does.

## 3. Summary table

| # | Guide/spec state today | Verify-rule coverage | Recommended option | Owner decision needed |
|---|---|---|---|---|
| 238 | Guide claims a universal invariant the spec never states and no writer, live or import, implements | R8: existence only; R12: three named terminal shapes only; no rule checks coverage generally | C: close the path asymmetry in code, state the story/worklog residue in the guide by the same logic R12 already accepts | Whether a non-terminal, worklog-less imported story should ever get its own trail (A), or whether documenting the residue (B/C) is the accepted contract |
| 242 | Corpus format has five sections, none carrying task→artifact or task→task links; `tasks.epic` is unrelated to R13's "home" | R13 fires on OPEN tasks with no live `task_artifacts.role='home'` row — the only mechanism, confirmed by the rule's own SQL | A: per-task `links[]`/`artifacts[]` arrays, JSON-only, reusing `link`/`rel`'s existing validation and refusal tokens | Whether in-batch link targets need a distinct spelling from absolute ids (the `dup_of` problem repeats here) and whether md-table's exclusion (documented, not refused) is acceptable |

## Verification commands

```
git rev-parse HEAD
date -u
sed -n '185,215p' docs/migration-guide.md
grep -n "Importer obligations" docs/v0-spec.md
sed -n '3440,3470p' docs/v0-spec.md
grep -n "^| \`import\`" docs/v0-spec.md
grep -n "^| R12 \|^| R13 \|^| R17 " docs/v0-spec.md
sed -n '337,431p' internal/rules/rules.go
sed -n '185,236p' internal/rules/rules.go
sed -n '390,418p' internal/verb/import_insert.go
sed -n '975,1019p' internal/verb/import_insert.go
sed -n '1049,1156p' internal/verb/import_insert.go
sed -n '457,492p' internal/verb/import_insert.go
sed -n '764,835p' internal/verb/import_insert.go
grep -n "Event{\|evStory\|evWorklog\|evPaths" internal/verb/stories.go internal/verb/worklog.go internal/verb/dict.go
sed -n '1,40p' internal/ref/ref.go
sed -n '574,591p' internal/verify/rules_fs.go
grep -n "CREATE TABLE" internal/schema/ddl.sql
sed -n '95,170p' internal/schema/ddl.sql
sed -n '160,200p' internal/verb/artifacts.go
sed -n '281,301p' internal/verb/artifacts.go
sed -n '375,475p' internal/verb/artifacts.go
sed -n '1,100p' internal/verb/relations.go
grep -n "type corpus struct\|json:\"" internal/verb/import.go
grep -n "secPaths\|secEpics\|secStories\|secTasks\|secWorklog\|knownColumns" internal/verb/import_mdtable.go
python3 -c "import json; d=json.load(open('docs/v0-bootstrap-corpus.json')); print({k: len(v) for k,v in d.items()})"
./bin/selftracked log 238
./bin/selftracked log 242
grep -n "TC-IMP-1[0-2][0-9]" docs/v0-test-design.md
```
