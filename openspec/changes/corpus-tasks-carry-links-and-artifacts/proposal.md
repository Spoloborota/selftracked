# Change: a JSON corpus's task rows carry `links[]` and `artifacts[]`

Target: `docs/v0-spec.md` §6.2's `import` catalog cell (`:2522`, the single
very long table row, **as amended by `import-events-cover-stories-and-paths`
(#238), assumed landed first** — this proposal's Before blocks for that cell
and for the status/history lines anchor on #238's landed text, not on the
pre-#238 text), §10.1's importer-obligations bullet (`:3458`), the status
line (`:13`) and the revision history's closing line. Revision bump:
**3.130**, following #238's **3.129**. Riders: `docs/v0-test-design.md`
(revision 76 after #238 lands, → **77**; seven new `TC-IMP` rows continuing
after #238's `TC-IMP-123`, `TC-IMP-124`..`TC-IMP-130`),
`docs/migration-guide.md` §4 (`:93-148`), and the
code — `internal/verb/import.go`, `internal/verb/import_insert.go`, with
their tests. **No schema change, no new table, no new column, no new flag**:
`task_artifacts`, `epic_artifacts`, `task_links` and `artifacts` already hold
exactly this shape (`internal/schema/ddl.sql:98-105, 162-190`).

## Why

Task **#242**'s creation note (`selftracked log 242`, worklog seq 1020,
2026-08-31) reports the empirical trigger: a rehearsal import left 17 R13
advisories ("OPEN tasks with no live `home` link") because "the JSON corpus
schema has exactly five sections and no artifact/link field on any [task
row]." The research
(`docs/research/2026-09-03-import-contract-options.md` §2, re-derived in
this session) confirms the gap precisely:

- **Both corpus readers parse exactly five sections** — JSON's `corpus`
  struct (`Paths`, `Epics`, `Stories`, `Tasks`, `Worklog`,
  `internal/verb/import.go:87-91`) and md-table's five section constants
  (`internal/verb/import_mdtable.go:15-19`). `taskRowIn`
  (`internal/verb/import.go:164-174`) has fields `Title, Status, Note, Epic,
  Date, DupOf, FutureIncrement, PointerNote, OwnerSteer` — no links or
  artifacts field of any kind.
- **R13's "homed" is exactly one thing**, read from its own SQL
  (`internal/verify/rules_fs.go:579-591`, re-opened in this session): a
  `task_artifacts` row for the task with `role = 'home'` joined to a
  **non-archived** `artifacts` row. `tasks.epic` — the field
  `taskRowIn.Epic` already carries — never appears in that query at all; an
  imported task's owning epic does not homed it, contrary to how the task's
  research framing ("epic/story home fields") might read. `task_links`
  (task-to-task `depends`/`relates`/`supersedes`/`duplicates`) is equally
  absent from R13 and cannot express a task→artifact relationship even in
  principle.
- **The schema already holds the exact shape a corpus section needs**:
  `artifacts` (`id, class, scope, relpath, archived, note`, FK'd to
  `path_dictionary(class, scope)`, UNIQUE on `(class, scope, relpath)`,
  `internal/schema/ddl.sql:162-170`), `task_artifacts`/`epic_artifacts`
  (`(task|epic, artifact, role, note)`, role a closed CHECK vocabulary
  mirrored in Go as `linkRoles`, `internal/verb/artifacts.go:281-284`,
  `internal/schema/ddl.sql:172-190`), `task_links`
  (`(from_task, to_task, type, note)`, type closed to
  `'depends','relates','supersedes','duplicates'`,
  `internal/schema/ddl.sql:98-105`). Written today only by the live
  `link`/`unlink` and `rel add`/`rel rm` verbs, never by import.
- **Two validation facts a corpus-time equivalent inherits from the live
  door**, re-confirmed by reading `ensureArtifact`/`containedPath` in full
  (`internal/verb/artifacts.go:375-412, 423-435`): (1) the artifact's
  `(class, scope)` must already be a registered `path_dictionary` row — from
  this corpus's own `paths[]` section or already present in the instance —
  refused `not-found` if absent; (2) unless the class is `ephemeral`, the
  file must exist **on disk under the registered root at import time**
  (`realFileUnderRoot`, `internal/verb/artifacts.go:453-478`, `os.Stat`,
  `not-found` on failure). A corpus-time link section that reuses this
  validation requires the referenced files to be physically present in the
  target instance's working tree when `import` runs — true for a migration
  corpus pointing at files already in the adopted project, stated here as a
  real constraint rather than left incidental.

**The owner ruled by generality** (2026-09-03, recorded here by meaning): of
the research's three options — A (per-task `links[]`/`artifacts[]` arrays),
B (a single top-level `links` section keyed by task reference), C (minimal
`epic`/`story` "home" fields on tasks, no artifacts) — **option A of §2.4**
is adopted. C was ruled out on a point of fact, not preference: §2.2
establishes that R13 never reads `tasks.epic` or any story reference at all,
so a bare epic/story field on a task — which already exists
(`taskRowIn.Epic`) and demonstrably clears no R13 finding — is not a smaller
version of A, it is a different feature sharing the word "home" informally,
and it does not address the defect the task names.

## What changes

1. **`taskRowIn` gains two array fields, JSON-tagged, nothing else.**
   (`internal/verb/import.go:164-174`):

   ```go
   type taskRowIn struct {
       Title           string            `json:"title"`
       Status          string            `json:"status"`
       Note            string            `json:"note"`
       Epic            string            `json:"epic"`
       Date            string            `json:"date"`
       DupOf           int64             `json:"dup_of"`
       FutureIncrement bool              `json:"future_increment"`
       PointerNote     string            `json:"pointer_note"`
       OwnerSteer      string            `json:"owner_steer"`
       Links           []taskLinkRow     `json:"links"`
       Artifacts       []taskArtifactRow `json:"artifacts"`
   }

   type taskLinkRow struct {
       Type   string `json:"type"`
       Target string `json:"target"`
   }

   type taskArtifactRow struct {
       Path string `json:"path"`
       Role string `json:"role"`
   }
   ```

   `taskArtifactRow.Path` carries the same §4 artifact-reference string
   `link`'s own CLI argument takes — `CLASS[@SCOPE]:RELPATH`
   (`internal/verb/artifacts.go:53-54`'s usage line), e.g.
   `"research@backend:2026-05-01-export.md"` — parsed with `ref.Parse` and
   resolved exactly as a live `link` call resolves it. The JSON decoder
   already runs with `DisallowUnknownFields`
   (`docs/v0-entity-state-reference.md:4244`'s `SS-18` finding, re-confirmed
   this session against the corpus struct), so a stray `"links"`/`"artifacts"`
   key on a **pre-#242** instance would already have been refused `format`;
   after this amendment it decodes.
2. **A new pre-write validation-and-insert pass, run inside the import
   transaction after `insertTasks` and before the fingerprint-then-epic
   assembly.** `im.insert` (`internal/verb/import_insert.go:390-418`) gains
   a call `err := im.insertTaskLinksAndArtifacts(ctx, tx, c.Tasks, taskIDs)`
   after `insertTasks` returns — `insertTasks`
   (`internal/verb/import_insert.go:973-1019`) changes its return type from
   `([]Event, error)` to `([]Event, []int64, error)`, the new slice holding
   the assigned task id in **corpus position order** (the same order
   `tasks []resolvedTask` already walks), so a `links[].target` spelled
   `tasks[N]` resolves against `taskIDs[N]`. `insertTaskLinksAndArtifacts`
   returns only `error` — see "What does not change" for why it writes no
   events of its own.
   The pass runs in four strict stages, all before any `task_links` or
   `task_artifacts` row is written, so the **whole batch is refused** on the
   first failure found in any task's `links[]`/`artifacts[]`, exactly the
   discipline every other importer door already keeps:
   - **Shape.** For every task row `i` (1-based in messages, matching
     `insertTasks`'s own `tasks[] row %d` locator), every `links[]` entry
     must carry a non-empty `type` and a non-empty `target`; every
     `artifacts[]` entry must carry a non-empty `path` and a non-empty
     `role`. A blank field is refused `usage`, naming the task's locator,
     the array, the 0-based index within it, and the field left empty —
     mirroring the existing blank-field refusals this door already composes
     (`future_increment` naming no epic, `internal/verb/import_insert.go:159`
     [in the research's citation]).
   - **Vocabulary.** `links[].type` is checked against the closed set
     `depends`, `relates`, `supersedes` — **not** `duplicates`, which
     `dup_of` already owns exclusively
     (`internal/schema/ddl.sql:97`'s own comment: "the 'duplicates' type is
     written ONLY by set-status --dup-of"). An unrecognized or
     `duplicates`-valued `type` is refused `usage`, mirroring `relType`'s
     own two refusals for the identical mistake at the live door
     (`internal/verb/relations.go:65-77`: "rel has no duplicates type" and
     "unknown relation type %q", both `usage`). `artifacts[].role` is
     checked against `linkRoles` (`internal/verb/artifacts.go:281-284`) via
     the **existing** `checkLinkRole` (`:295-301`), reused unchanged — its
     refusal is `constraint` (`refuseConstraint`, `:299-300`), not `usage`,
     because that is the token the live door already uses for this exact
     mistake and this proposal does not invent a second spelling for one
     violation.
   - **Target resolution**, run only after every row's shape and vocabulary
     have passed. `links[].target` is either **absolute** — `#<id>`, a task
     that existed **before this batch**, resolved with the identical query
     `validateDupTarget` already runs
     (`internal/verb/import_insert.go:1021-1039`, whose own refusal token is
     `dup-target`; this stage refuses an absent target `not-found`) — or
     **same-batch positional** — `tasks[<n>]`, a 0-based index into **this
     corpus's own** `tasks[]` array, resolved against `taskIDs[n]` once
     every task in the batch has an assigned id. The two spellings are
     disjoint id spaces: `#id` is pre-batch, `tasks[N]` is this batch. A
     corpus author cannot know a batch's `AUTOINCREMENT` id in advance —
     the exact premise `validateDupTarget`'s own comment states for why
     `dup_of` points only at an already-present task — so an absolute
     `#<id>` that resolves to a task **this same batch inserted** — its id
     is in `taskIDs`, the ids `insertTasks` just assigned — is never an
     intention, only an accident (a corpus written against one instance
     and imported into another); it is refused `usage`, naming the
     position to use instead, e.g. `links[].target #7 names task 3 of this
     batch; spell it tasks[2]`. A target matching neither shape (`#<digits>` nor
     `tasks[<digits>]`) is refused `usage`; an absolute id that does not
     exist, or a positional index at or past `len(taskIDs)`, is refused
     `not-found`. A target resolving to the **same** task the `links[]`
     entry is declared on is refused `constraint` before the insert is
     attempted — `task_links`'s own `CHECK (from_task <> to_task)`
     (`internal/schema/ddl.sql:104`) is the backstop this composed refusal
     anticipates, the same relationship `checkLinkRole` holds to the
     `role` CHECK.
   - **Artifact existence**, the last stage, reusing `ensureArtifact`
     unchanged (`internal/verb/artifacts.go:375-412`): a `path` whose
     `(class, scope)` is not a registered `path_dictionary` row is refused
     `not-found`; unless the class is `ephemeral`, a `path` whose file is
     not present under the registered root at import time is refused
     `not-found` too (`realFileUnderRoot`, `:453-478`).
   Only once every task's every `links[]`/`artifacts[]` entry has cleared
   all four stages does the pass perform the writes: one `INSERT INTO
   task_links (from_task, to_task, type, note) VALUES (...)` per resolved
   link (`note` empty; a corpus author who wants prose can add a live `rel
   add --note` pass after import) and one `task_artifacts` row per resolved
   artifact via `ensureArtifact` + a direct `INSERT INTO task_artifacts
   (task, artifact, role) VALUES (...)`, mirroring `insertLink`'s own two
   writes (`internal/verb/artifacts.go:249-269`) without its
   `refuseExistingLink` re-check, which exists to protect a live door
   against a **second** `link` call for the same pair — irrelevant to a
   fresh corpus batch whose task did not exist a moment ago.
3. **R13 clears for a task whose corpus row names a `role: "home"`
   artifact.** No code change is needed for R13 itself
   (`internal/verify/rules_fs.go:579-591`) — its query already counts any
   live `task_artifacts` row with `role = 'home'`, and this amendment writes
   exactly that row when a corpus author supplies one. An OPEN task that
   still names none stays exactly as advisory as it is today.
4. **md-table gets no columns for either field, by the existing `criteria`
   precedent, documented rather than refused.** `docs/v0-spec.md:3450`
   already states md-table's five headings by name and, in the same
   passage, that epic acceptance criteria are JSON-only because md-table has
   no construct for nested structure on a row; `knownColumns`
   (`internal/verb/import_mdtable.go:472`) defines columns for exactly the
   five known headings and nothing else. `links[]`/`artifacts[]` are
   per-task nested arrays, the identical shape problem `criteria[]` already
   has on an epic row, so the same limit applies for the same reason: a task
   authored in md-table cannot carry either field, and choosing md-table is
   choosing to lose them, exactly as choosing md-table already loses
   `criteria`.

## What does not change

- **`link`/`unlink`/`rel add`/`rel rm` themselves.** No live-verb code
  changes; `insertTaskLinksAndArtifacts` calls the same helpers
  (`ensureArtifact`, `checkLinkRole`) those verbs already call, it does not
  wrap or replace them.
- **The live `link`/`rel` verbs' own events rows are not duplicated by
  import, and no new event is minted for this write either.** The per-task
  `import` events row `insertTasks` already writes for every corpus task row
  (unconditional, unchanged by this amendment) is the row a reader consults
  for "this task was touched by this import"; a further row per link or per
  artifact would be new, unrequested scope — the research's option A never
  asks for one, and this amendment does not add one. `insertTaskLinksAndArtifacts`
  returns only `error`, no `[]Event`.
- **`dup_of`'s exclusive ownership of the `duplicates` relation type is
  unchanged and is exactly why `links[].type` excludes it.** A corpus
  wanting a duplicate relationship uses `dup_of`, as it does today; this
  amendment adds no second spelling for the same fact.
- **`rel add`'s cycle detection and its LABEL/DUPLICATE-target screening are
  not reproduced here, and this is a stated residue, not an oversight.**
  `relAddChecks` (referenced from `internal/verb/relations.go:81` onward)
  refuses a `depends`/`supersedes` edge that would create a cycle and a
  target task in status `LABEL` or `DUPLICATE`; the research's option A
  specifies only the four validation stages item 2 lists, and reproducing
  cycle detection across an entire corpus batch (potentially spanning many
  tasks' `links[]` entries) is materially more code than this amendment's
  scope. A corpus whose `links[]` entries would form such a cycle, or target
  a `LABEL`/`DUPLICATE` task, is not refused by this door and surfaces
  whatever the plain `task_links` CHECK/foreign-key constraints allow or
  reject at write time — narrower coverage than the live verb's, named here
  rather than silently assumed equivalent.
- **No schema change, no schema-version bump, no new verb, no new flag, no
  exit-code change, no new `verify` rule.** R13's existing query is the only
  rule this amendment interacts with, and it needed no edit.
- **Option B (a top-level `links` section) and option C (epic/story home
  fields) are not adopted.** B was declined for breaking the format's own
  idiom (every other nested construct, `criteria[]` and `increments[]`,
  nests under its owner) for no validation-cost saving over A. C was
  declined because it does not address the defect: §2.2 shows R13 never
  reads `tasks.epic`, so an epic/story field on a task — which already
  exists — clears no R13 finding regardless of how it is spelled.
- **`epic_artifacts` gets no corpus-time writer.** The research's option A
  is scoped to `tasks[]`; an epic-level `artifacts[]`/`links[]` field is new
  scope this amendment does not open, and `epicRow` is unchanged.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §6.2 — the `import` cell

This section's Before block **assumes #238 (`import-events-cover-stories-and-paths`)
has already landed** and appended its own clause at the cell's end; if this
amendment lands first instead, the applier anchors on the pre-#238 sentence
that amendment's own Before block quotes. Before, the cell's closing
sentence (as #238 leaves it):

> The check belongs to the **JSON reader**, not above the reader selection: a repeated key is a JSON construct the md-table reader has no concept of, the mirror of the code-block rule's placement inside the md-table reader. Its cost is one extra linear pass over bytes already read, inside a door already bounded at 64 MiB and at 30 seconds of idle read. **Every declared or materialized story, and every imported path-dictionary row, gets its own `import` events row** (amendment `import-events-cover-stories-and-paths`): the per-story row's entity is `epic:SLUG/SID` (`storyEntity`'s own §4 form, the one `story add`/`story start` write for a live transition) and its detail is `import <status>`, the status being the one the row was written with — corpus-declared for an explicit `stories[]` row, worklog-derived for a materialized one; the per-path row's entity is the row's own `dictToken` (`CLASS` or `CLASS@SCOPE`, the identical token live `paths set`/`move` already address in `events`) and its detail is `import <token> -> <root>`. Neither row is conditional on anything: a story or a path row that is written at all gets its events row, mirroring the unconditional per-task row above and closing the two gaps a rehearsal import surfaced (89 events rows against 199 imported entities). Both slices are sorted before they reach the returned batch — stories by their `epic:SLUG/SID` entity, paths by their `dictToken` entity — so the trail's order does not depend on corpus authoring order. **§7's R8 carries a matching second exemption, narrower than the corpus-fingerprint one**: an `import` event whose entity fails the §4 grammar is tried once more as a path-dictionary token (split on `@`) and judged by existence against `path_dictionary(class, scope)` directly, since that token was never a §4 reference to begin with — a story's new entity needs no such exemption, it already resolves through the ordinary story-existence check. **A worklog row still gets no row of its own**: the §4 grammar has no production for one, live `worklog add` folds it into its epic or story's entity exactly as import already does, and this clause does not change that. |

After (the same passage, then the new clause, the cell's closing `|` moving
to the end):

> The check belongs to the **JSON reader**, not above the reader selection: a repeated key is a JSON construct the md-table reader has no concept of, the mirror of the code-block rule's placement inside the md-table reader. Its cost is one extra linear pass over bytes already read, inside a door already bounded at 64 MiB and at 30 seconds of idle read. **Every declared or materialized story, and every imported path-dictionary row, gets its own `import` events row** (amendment `import-events-cover-stories-and-paths`): the per-story row's entity is `epic:SLUG/SID` (`storyEntity`'s own §4 form, the one `story add`/`story start` write for a live transition) and its detail is `import <status>`, the status being the one the row was written with — corpus-declared for an explicit `stories[]` row, worklog-derived for a materialized one; the per-path row's entity is the row's own `dictToken` (`CLASS` or `CLASS@SCOPE`, the identical token live `paths set`/`move` already address in `events`) and its detail is `import <token> -> <root>`. Neither row is conditional on anything: a story or a path row that is written at all gets its events row, mirroring the unconditional per-task row above and closing the two gaps a rehearsal import surfaced (89 events rows against 199 imported entities). Both slices are sorted before they reach the returned batch — stories by their `epic:SLUG/SID` entity, paths by their `dictToken` entity — so the trail's order does not depend on corpus authoring order. **§7's R8 carries a matching second exemption, narrower than the corpus-fingerprint one**: an `import` event whose entity fails the §4 grammar is tried once more as a path-dictionary token (split on `@`) and judged by existence against `path_dictionary(class, scope)` directly, since that token was never a §4 reference to begin with — a story's new entity needs no such exemption, it already resolves through the ordinary story-existence check. **A worklog row still gets no row of its own**: the §4 grammar has no production for one, live `worklog add` folds it into its epic or story's entity exactly as import already does, and this clause does not change that. **A JSON task row may carry `links[]` and `artifacts[]`** (amendment `corpus-tasks-carry-links-and-artifacts`): `links[].type` is one of `depends`/`relates`/`supersedes` — never `duplicates`, which `dup_of` already owns — and `.target` is either an absolute, already-present `#id` (the same shape `dup_of` resolves against — a task that existed **before this batch**) or a same-batch positional `tasks[N]`, a 0-based index into this corpus's own `tasks[]` array, resolved once every task in the batch has an assigned id; the two spellings are disjoint id spaces, and an absolute `#id` that resolves to a task this same batch inserted is refused `usage`, naming the `tasks[N]` position to use instead, since a corpus author cannot know a batch's assigned id in advance; `artifacts[].role` is one of §5.8's closed vocabulary and `.path` is a §4 artifact reference (`CLASS[@SCOPE]:RELPATH`), resolved and required to exist on disk exactly as a live `link` call resolves and requires one, including the on-disk existence check for a non-ephemeral class. Validation runs shape, then vocabulary, then target resolution, then artifact existence, **all before any row is written**, so a corpus with one bad entry anywhere in `tasks[]` writes nothing. Refusals reuse existing tokens: `usage` for a malformed shape or an unrecognized `type`/target spelling, `constraint` for a role outside §5.8's vocabulary or a link target equal to its own task (mirroring `task_links`' own `CHECK (from_task <> to_task)`), `not-found` for an unresolvable absolute id, out-of-range positional index, unregistered artifact root, or missing file. **No new events row is written for a link or an artifact**: the per-task `import` row this door already writes covers the write, the way it already covers every other field on the same row. **JSON-only, by the existing `criteria` precedent**: md-table has no construct for a nested array on a row, so a task authored in md-table cannot carry either field, exactly as an epic authored in md-table cannot carry `criteria` today. |

### 2. `docs/v0-spec.md` §10.1 — the importer-obligations bullet

Appended at the true end of the "Importer obligations" bullet
(`docs/v0-spec.md:3458-3570`, one bullet spanning both the worklog/story
rules #238 also touches mid-bullet and the later date/close-sweep rules;
this amendment's anchor is the bullet's own **closing** sentence, which
neither #238 nor any other amendment has touched). Before
(`docs/v0-spec.md:3567-3570`):

> …The shape is fixed at the door and not
>   in a `verify` rule for the same reason the bound is: a value the importer
>   wrote is a value a verb wrote, and §7's R17 has the other half — it judges
>   the stored column's form, never the corpus's.

After:

> …The shape is fixed at the door and not
>   in a `verify` rule for the same reason the bound is: a value the importer
>   wrote is a value a verb wrote, and §7's R17 has the other half — it judges
>   the stored column's form, never the corpus's. **A JSON task row's
>   `links[]` and `artifacts[]` are validated and written after every task in
>   the batch has an assigned id** (amendment
>   `corpus-tasks-carry-links-and-artifacts`, §6.2): shape and vocabulary
>   first, then target resolution (an absolute `#id` already present
>   **before this batch**, or a same-batch `tasks[N]` position — disjoint id
>   spaces: an absolute id that resolves to a task this same batch inserted
>   is refused `usage`, naming the `tasks[N]` spelling to use instead), then
>   artifact existence, the whole batch
>   refused before any of the four stages' first failure — reusing `link`'s
>   and `rel add`'s own resolution logic and refusal tokens rather than a
>   parallel implementation. No new events row is written for either: the
>   per-task `import` row already covers the task.

### 3. `docs/v0-spec.md` — status line and revision history

This section's Before assumes #238 landed as **revision 3.129**.
`docs/v0-spec.md:13`: "revision 3.129" → "revision 3.130". The history's
closing line, as #238 leaves it:

> (rev 3.129) → this revision.

becomes:

> (rev 3.129) → a JSON corpus's task rows carry `links[]` and `artifacts[]`:
> a rehearsal import left 17 R13 advisories ("OPEN tasks with no live `home`
> link") because the corpus format had no field on a task row for either a
> task-to-task relation or a task-to-artifact link, `tasks.epic` — the one
> field that existed — never being read by R13 at all. The owner ruled by
> generality, the same principle #238 was ruled on: the format gains
> per-task `links[]` (`type` one of `depends`/`relates`/`supersedes`,
> `target` an absolute `#id` already present **before this batch**, or a
> same-batch positional `tasks[N]` — disjoint id spaces: an absolute id
> landing inside the batch is refused `usage`, naming the `tasks[N]`
> spelling instead) and `artifacts[]` (`role` one of §5.8's closed vocabulary,
> `path` a §4 artifact reference), reusing `link`'s and `rel add`'s own
> resolution logic, refusal tokens (`usage`, `constraint`, `not-found`) and
> on-disk existence rule rather than inventing a parallel validation path.
> **All four validation stages — shape, vocabulary, target resolution,
> artifact existence — run before any row is written**, so one bad entry
> anywhere in the batch's `tasks[]` refuses the whole corpus, the discipline
> every other importer door already keeps. An OPEN task whose corpus row
> names a `role: "home"` artifact now clears R13 on import; R13's own query
> needed no change, since it already counts any live `task_artifacts` row of
> that role. **No new events row rides with a link or an artifact write**:
> the per-task `import` row already covers the task, and duplicating it per
> link or per artifact was ruled out as new, unrequested scope. **md-table
> carries neither field**, by the existing `criteria` precedent — a nested
> array on a row is a construct that format cannot express, documented
> rather than refused, exactly as an epic's `criteria` today. Two options
> were declined: a single top-level `links` section keyed by task reference,
> for breaking the format's own nest-under-the-owner idiom with no
> validation-cost saving; and a minimal `epic`/`story` "home" field on
> tasks, because it does not address the defect — R13 never reads
> `tasks.epic`, a field that already exists and clears nothing. No schema
> change, no new table, no new column, no new verb, no new flag, no
> exit-code change (`corpus-tasks-carry-links-and-artifacts`, §6.2, §10.1;
> task **#242**, from the 2026-08-31 import-verification round)
> (rev 3.130) → this revision.

### 4. `docs/migration-guide.md` §4 — the corpus

Before (`docs/migration-guide.md:144-148`):

> The same holds for a DONE story's **`dod`**: fill it from what the
> source says closed the story. Where the source says nothing, leave the
> field empty and let the count carry it — nothing in the importer or in
> `verify` reads `dod`, so section 9 has you report the number of DONE
> stories whose `dod` is empty rather than write a placeholder into every
> one of them. Section 9 is where both are audited.

After:

> The same holds for a DONE story's **`dod`**: fill it from what the
> source says closed the story. Where the source says nothing, leave the
> field empty and let the count carry it — nothing in the importer or in
> `verify` reads `dod`, so section 9 has you report the number of DONE
> stories whose `dod` is empty rather than write a placeholder into every
> one of them. Section 9 is where both are audited.
>
> A JSON task row may also carry `links` and `artifacts`, each an array:
>
> ```json
> {"title": "Wire the export path", "epic": "demo",
>  "links": [{"type": "depends", "target": "#3"}],
>  "artifacts": [{"path": "research@backend:2026-05-01-export.md", "role": "home"}]}
> ```
>
> `links[].type` is `depends`, `relates` or `supersedes` — never
> `duplicates`, which the task's own `dup_of` field owns exclusively.
> `links[].target` is either an **absolute, already-present** task that
> existed **before this batch** (`"#3"`, resolved the way `dup_of` resolves
> its own target — a corpus author cannot know a batch AUTOINCREMENT id) or
> a **same-batch position** (`"tasks[2]"`, a 0-based index into this same
> corpus's `tasks[]` array, resolved once the whole batch has assigned
> ids). The two spellings are disjoint id spaces: an absolute `#id` that
> resolves to a task this same batch inserted is refused `usage`, naming
> the position to use instead — e.g. `links[].target #7 names task 3 of
> this batch; spell it tasks[2]` — since a corpus author cannot know a
> batch's assigned id in advance, so an absolute id landing inside the
> batch is an accident, never an intention. `artifacts[].role` is one
> of the closed vocabulary `home`, `origin-research`, `evidence`,
> `grounding`, `decision-package`, `adr`, `workdir`, `output`, `report`,
> `run`; `artifacts[].path` is a class[@scope]:relpath reference — the same
> spelling `link`'s own second argument takes — and the file it names must
> already exist on disk under the registered root at import time unless the
> class is `ephemeral`, exactly as a live `link` call requires. A task whose
> corpus row names a `role: "home"` artifact clears an R13 advisory on
> import; a task with neither field is unaffected. **md-table cannot express
> either field** — a task authored in md-table cannot carry a link or an
> artifact, the way an epic authored in md-table cannot carry `criteria`;
> author the task in JSON if it needs one.

## Riders — checked rather than assumed

- **`docs/v0-test-design.md`** (revision 76 after #238 lands, `:3`; the
  family's next free id continues after #238's `TC-IMP-123`,
  `TC-IMP-124`..`TC-IMP-130`). Seven rows,
  under a new behavior heading `A task's links[] and artifacts[]`, per the
  research §2.4 option A's own list:

> | TC-IMP-124 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | a JSON corpus whose one task carries `artifacts: [{"path": "...", "role": "home"}]` against a registered, existing path → `import` → exit 0, `task_artifacts` holds the row, and `verify` reports no R13 advisory for that task where an unmodified sibling corpus (no `artifacts[]`) still reports one | spec:§6.2, §7 R13; #242 |
> | TC-IMP-125 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | an `artifacts[].path` naming an unregistered `(class, scope)`, and a second leg naming a registered root whose file is absent on disk → `import` → `{"code":"not-found"}`, exit 1 in each leg, no row written in either | spec:§6.2; #242 |
> | TC-IMP-126 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | an `artifacts[].role` outside §5.8's vocabulary → `import` → `{"code":"constraint"}`, exit 1, the message naming the vocabulary; a second leg puts `duplicates` in `links[].type` → `{"code":"usage"}`, exit 1, distinguishing the two tokens for the two mistakes | spec:§6.2; #242 |
> | TC-IMP-127 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | `links[].target` spelled `"tasks[N]"` pointing at a **later** task in the same corpus → `import` → exit 0, `task_links` holds the resolved `(from_task, to_task, type)` pair with the batch's own assigned ids; an out-of-range index → `{"code":"not-found"}`, exit 1 | spec:§6.2; #242 |
> | TC-IMP-128 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | `links[].target` spelled `"#N"` against an **already-present** task from a prior import → `import` → exit 0, the cross-batch pair resolved; the same spelling against a nonexistent id → `{"code":"not-found"}`, exit 1 | spec:§6.2; #242 |
> | TC-IMP-129 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | an equivalent md-table corpus has no `links`/`artifacts` columns to author at all — `knownColumns` accepts no such heading — so the case is a documentation leg, not a refusal leg: an md-table corpus importing the same task with no link/artifact fields still imports green, and the guide states the exclusion | spec:§6.2, §10; #242 |
> | TC-IMP-130 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | `links[].target` spelled `"#N"` where `#N` resolves to a task this same batch inserted (its id is among the batch's own assigned ids) → `import` → `{"code":"usage"}`, exit 1, nothing written, the message naming the `tasks[N]` spelling to use instead | spec:§6.2; #242 |

  Header revision 76 → 77 with the landing date; §13's counts are
  recomputed by `scripts/check-test-design.py`, never by hand.
- **`docs/v0-entity-state-reference.md` — six entries must be re-checked
  at application, not assumed unaffected.** `grep -rn "five sections\|exactly
  five" docs/ internal/ PROMPT.md` (run this session) surfaces three that
  state or depend on today's answer to "what can import write"; a second
  grep, `grep -n "never enumerate" docs/v0-entity-state-reference.md` (also
  run this session), surfaces three more within the same file carrying the
  identical "never enumerates" premise under wording the first grep's terms
  did not catch:
  - **`:4111`** (the `import` catalog row's own SS references): states
    "`task_links` sits outside the corpus **only as far as the enumeration
    reaches**... Within that md-table scope, no enumerated producer can
    reach a `depends` edge on a LABEL row." This sentence is scoped to
    **md-table**, which this amendment leaves untouched — no edit needed,
    but the applier must confirm the sentence still reads as md-table-scoped
    after this amendment's own §6.2 clause lands beside it, since a careless
    read could otherwise take it as covering JSON too.
  - **`:4244`** (`SS-18`): "Whether `import` can create artifacts, artifact
    links or task links... **The code's answer**: `import` creates none of
    the three under either reader — the corpus struct lacks the fields and
    the JSON decoder uses `DisallowUnknownFields`." **This sentence becomes
    false for the JSON reader once this amendment lands** and must be
    rewritten: the JSON reader now creates all three (`artifacts`,
    `task_artifacts`/`epic_artifacts`, `task_links`) when a task row
    supplies `links[]`/`artifacts[]`; the md-table half of the answer is
    unchanged (its struct still lacks the fields, by item 4 of "What
    changes"). This is the entity-state reference's own open-question
    ledger, and closing `SS-18` for the JSON half is this amendment's
    obligation at application, not a side effect to discover later.
  - **`docs/v0-test-design.md:4097`** (`TC-IMP-52`, referenced via `SS-18`)
    and **`:2412`** (`TC-TLINK-11`, "pin whether either creates a
    `task_links` row; md-table's five sections write none and the JSON
    reader's set is never enumerated") — `TC-TLINK-11`'s own framing
    ("never enumerated") is exactly what this amendment ends for the JSON
    reader: its set is now enumerated (`links[]`/`artifacts[]`, nothing
    else). The row's own text should be updated to name the two new fields
    as the JSON reader's complete set, at application.
  - **`:2368`** (the E-TLINK Creation-adjacent producer-scope passage):
    states that `--format json` is described only as carrying "every
    section the importer writes", "an open set the specification never
    enumerates (`SS-18`, the same silence the artifact link tables sit
    in)", while confining the surrounding `depends`/`supersedes`
    reachability discussion to the md-table-enumerated scope. **This "open
    set" premise narrows for the JSON reader once this amendment lands**:
    a JSON task row's `links[]` becomes a spec-enumerated producer of
    `depends`/`relates`/`supersedes` `task_links` rows (never
    `duplicates`, which stays `dup_of`'s own), so the passage must be
    reworded to say the JSON side is enumerated for `links[]`-created
    edges, while remaining silent for any other JSON-side `task_links`
    writer this reference does not name.
  - **`:2410`** (E-TLINK's own Creation list, item 5): states "Whether
    `import` can create task links is `SS-18`, the same silence E-ART's
    Creation records for artifacts: md-table's five sections write none,
    and the JSON reader's set is never enumerated." **This sentence
    becomes false for the JSON reader**, the identical defect `SS-18` at
    `:4244` has: `import` now creates `task_links` rows
    (`depends`/`relates`/`supersedes`) via a JSON task row's `links[]`;
    the md-table half of the sentence is unchanged. Rewrite alongside
    `:4244`'s own `SS-18` closure at application, not separately.
  - **`:4133`** (the "Reader asymmetry" row): states "`--format json`
    carries 'every section the importer writes' — an open set the
    specification never enumerates, which is why no reader's coverage of
    the link tables can be settled from the text (`SS-18`)". **This
    becomes narrower, not entirely false**: the JSON reader's coverage of
    `task_links` (via `links[]`) and of `artifacts`/`task_artifacts` (via
    `artifacts[]`) is now settled from the text for those two fields
    specifically; the row's text should name that settled subset rather
    than continue to state the link tables' JSON-side coverage as wholly
    unsettled.
- **`scripts/check-doc-links.sh`** runs at landing; this delta adds no
  relative links.
- **`grep -rn "Every imported entity\|five sections\|exactly five"
  docs/ internal/ PROMPT.md`** (run this session, combined with the two
  searches above) found no other hit describing task-level links or
  artifacts as categorically absent from the corpus; the six
  entity-state-reference entries above are the complete set that must
  change.

## Evidence

The design is the one adopted in
`docs/research/2026-09-03-import-contract-options.md` §2 in full: §2.1 (the
five-section survey and `taskRowIn`'s field list, re-derived), §2.2 (R13's
exact SQL and why `tasks.epic` does not homed a task, re-derived against
`internal/verify/rules_fs.go:579-591`), §2.3 (the schema and verb vocabulary
a corpus section must match, re-derived against `internal/schema/ddl.sql`
and `internal/verb/artifacts.go`), §2.4 (the three options; A adopted, its
validation/refusal-token/R13-effect/schema-impact/md-table-exclusion
analysis carried into this proposal's "What changes" almost verbatim), §2.5
(no static corpus fixture exists to extend; a new `TC-IMP` case builds its
`corpus{}` literal directly, per the existing pattern). The refusal-token
choices (`usage` for shape/vocabulary, `not-found` for target/root/file,
`constraint` for role) additionally cross-check against
`docs/research/2026-09-02-importer-defect-batch-options.md` §4's full
importer refusal-token vocabulary and against `relType`
(`internal/verb/relations.go:65-77`) and `checkLinkRole`
(`internal/verb/artifacts.go:295-301`) directly, both re-read this session.

## Status

Status: **accepted by the owner, 2026-09-03 (text accepted together with
`import-events-cover-stories-and-paths`, which landed first in `6d253ef`);
applied 2026-09-03** — **applied in commit `d749cd5`** · task **#242** ("the JSON corpus schema has exactly five sections
and no artifact/link field on any task row, so the importer cannot express
task homing"), homed to epic `pilot-rework` (story S3) · review tier **FULL**
(plan §5, D-EP7)

The owner's ruling of 2026-09-03, recorded here in English by meaning:
**option A of §2.4 is adopted** — per-task `links[]` and `artifacts[]`
arrays, JSON-only, reusing `link`'s and `rel add`'s existing validation and
refusal tokens — on the same generality principle #238 was ruled on. Option
B (a top-level `links` section) was declined for breaking the format's own
nest-under-the-owner idiom without reducing validation cost. Option C
(epic/story home fields on tasks) was declined on a point of fact rather
than preference: R13 never reads `tasks.epic`, so that option does not
address the defect at all and is dropped rather than adopted as a smaller
version of A.

## Drafter's notes

1. **`insertTasks`'s signature change is load-bearing for the positional
   target and is stated as code-level design, not left to the applier to
   improvise.** A same-batch `tasks[N]` target cannot resolve until every
   task in the batch has an assigned `AUTOINCREMENT` id, which is exactly
   why `dup_of` was built to point only at already-present tasks
   (`internal/verb/import_insert.go:1021-1023`'s own comment). Threading
   `taskIDs []int64` out of `insertTasks` in corpus order is the smallest
   change that makes the positional spelling resolvable without a second
   query per target.
2. **The self-link `constraint` refusal is a small addition beyond the
   research's literal text, justified by the codebase's own stated
   preference for a composed refusal over a raw driver string** (the same
   reasoning `insertPaths`'s own comment gives for its `path-exists` check
   and `checkLinkRole`'s doc comment gives for anticipating the role CHECK).
   It is cheap (no DB read) and narrow (one task's link to itself); it is
   not a substitute for `rel add`'s cycle detection across multiple tasks,
   which this proposal explicitly declines to reproduce (see "What does not
   change").
3. **Landing order is fixed, not "next."** Unlike the two-way tie the
   `S2` sibling amendments broke by landing order, the brief that produced
   these two proposals fixes the order explicitly: #238 takes 3.129, this
   proposal takes 3.130, and every Before block above is written against
   #238's landed text. If #238 has not landed when this proposal is
   applied, the applier re-derives every Before block against the
   then-current file rather than trusting the text above.

## Application addendum (2026-09-03)

Applied 2026-09-03 — 6 files edited and 1 added: `docs/v0-spec.md`,
`docs/migration-guide.md`, `docs/v0-test-design.md`,
`docs/v0-entity-state-reference.md`, `internal/verb/import.go`,
`internal/verb/import_insert.go`, plus the new
`internal/verb/import_links_artifacts_test.go`, and this proposal. #238 had
already landed (spec 3.129, test-design 76), so every Before block was
anchored on its landed text as the delta assumed; **all four matched the
files verbatim and none had to be improvised**. The citations below are the
**landed** ones, re-derived from the edited files.

1. **Spec: revision 3.130.** `docs/v0-spec.md:13` reads "DRAFT, revision
   3.130 — for owner review." The §6.2 `import` cell is the single table
   line at `:2585`; its new clause is appended after #238's own
   worklog-row-gets-no-row sentence, ahead of the cell's closing `|`,
   exactly as the delta specified. §10.1's new clause lands at `:3639`,
   at the true end of the importer-obligations bullet whose closing
   sentence ("…never the corpus's.") was the anchor. The history entry
   opens at `:1488` and its closing line "(rev 3.130) → this revision." is
   at `:1522`.
2. **Guide: §4's corpus section.** `docs/migration-guide.md:150` opens the
   new passage, immediately after "Section 9 is where both are audited." and
   before `### 4.1 The md-table corpus`. It adds no relative link;
   `scripts/check-doc-links.sh` was run at landing and exited **0**.
3. **Test-design: revision 77.** `docs/v0-test-design.md:3` reads "Revision
   77, 2026-09-03."; the revision-77 paragraph opens at `:1296`, in the same
   header-note pattern revisions 75 and 76 use. Rows `TC-IMP-124`..
   `TC-IMP-130` landed at `:4219-4225`, appended to the TC-IMP table
   directly after `TC-IMP-123`, verbatim from the rider. §13's figures were
   recomputed by `scripts/check-test-design.py` and never by hand: **1841
   cases** / `contract` 1615 at `:4511-4512` and `TC-IMP | 130` at `:4526`.
   `TC-TLINK-11` (`:2462`) is reworded, not added or reclassified — it stays
   `char`.
4. **Code — the corpus struct.** `internal/verb/import.go:174-175` adds
   `Links []taskLinkRow` and `Artifacts []taskArtifactRow` to `taskRowIn`
   with the tags the proposal gives; `taskLinkRow` is at `:185` and
   `taskArtifactRow` at `:195`. The md-table reader gained nothing and can
   produce neither: `knownColumns[secTasks]`
   (`internal/verb/import_mdtable.go:476-477`) still defines exactly the nine
   scalar headings, and an unknown heading is refused by that reader —
   `TestImportMdTableCarriesNeitherField` asserts the absence of both column
   names directly against that map.
5. **Code — the validation-and-insert pass.** `im.insert`
   (`internal/verb/import_insert.go:420`) calls
   `insertTaskLinksAndArtifacts(ctx, tx, c.Tasks, taskIDs)` immediately after
   `insertTasks`, which now returns `([]Event, []int64, error)`
   (`:1066`), the second slice holding the assigned id per corpus position.
   The pass itself is `:1193`, its four stages in the proposal's order:
   `checkTaskLinkShape` (`:1241`, `usage`), `checkTaskLinkVocabulary`
   (`:1270`, `usage` for the type — `duplicates` and unknown answered
   separately, mirroring `relType` — and `checkLinkRole` **reused unchanged**
   for the role, so its `constraint` token and message stand word for word),
   `resolveTaskLinkTargets` (`:1296`) with `resolveLinkTarget` (`:1328`), and
   `resolveTaskArtifacts` (`:1376`) reusing `ensureArtifact` unchanged. The
   two INSERTs run only after all four stages have cleared for the whole
   corpus, and the pass returns `error` alone — no events row is minted for a
   link or an artifact. `taskArrayLocator` (`:1234`) restates `insertTasks`'s
   own `tasks[] row %d (task %q)` locator, and every corpus-supplied token a
   refusal quotes goes through `bounded`.
6. **Tests.** `internal/verb/import_links_artifacts_test.go` (new, 10 test
   functions) covers the seven rows: `TC-IMP-124` at `:84` (the home artifact
   written **and** R13's own SQL returning 0 for it, against a sibling corpus
   without `artifacts[]` that still returns 1), `TC-IMP-125` at `:121`,
   `TC-IMP-126` at `:156`, `TC-IMP-127` at `:199` (a **forward** `tasks[N]`
   reference resolving to the batch's own assigned ids), `TC-IMP-128` at
   `:240`, `TC-IMP-129` at `:275`, `TC-IMP-130` at `:308`. Three further
   functions cover what the delta states but the rider did not list a row
   for: the self-link `constraint` (`:342`), the four blank-field `usage`
   refusals (`:352`), and the scoped `CLASS@SCOPE:RELPATH` form with a
   non-`home` role (`:391`). Every refusal leg asserts **nothing written** —
   zero `tasks`, `task_links` and `task_artifacts` rows after the refused
   batch. No txtar leg was added: the proposal asks for none, and
   `internal/cli/testdata/import.txtar` is untouched.
7. **Riders.** All six were opened and rewritten minimally, each keeping its
   rev anchor and following #238's own precedent of editing
   `docs/v0-entity-state-reference.md` **in place with a `rev 3.130` anchor
   and no document-revision bump** (that file still reads "Revision 43"):
   - `:2370` (E-TLINK producer-scope passage) — the "open set the
     specification never enumerates" premise now carries an explicit
     exception for a JSON task row's `links[]`/`artifacts[]`, staying silent
     only for any other JSON-side `task_links` writer.
   - `:2414` (E-TLINK Creation, item 5) — now names the JSON `links[]` as a
     producer and scopes the `SS-18` silence to the md-table reader.
   - `:4122` (the `import` catalog row) — the md-table-scoped sentence was
     confirmed still md-table-scoped and made explicitly so ("the scope this
     sentence and the next are about"), with the JSON exception named beside
     the `SS-18` citation.
   - `:4144` ("Reader asymmetry") — narrowed rather than deleted: the JSON
     reader's coverage of `task_links` and `artifacts`/`task_artifacts` is
     now settled from the text for those two fields, the set staying open for
     every other section, and `epic_artifacts` gaining no corpus-time writer.
   - `:4255` (`SS-18`) — **closed for the JSON reader**, the pre-3.130 code
     answer kept as history and the md-table half named as what remains of
     the silence.
   - `docs/v0-test-design.md:2462` (`TC-TLINK-11`) — its "never enumerated"
     framing replaced by the enumerated set (`links[]`, `artifacts[]`, and
     nothing else), the silence scoped to md-table.
8. **Gates.** `make lint` → **exit 0** ("0 issues."). `make gates` → **exit
   0** (its tail: `check-test-design.py` reporting 1841 cases / TC-IMP 130 /
   `contract` 1615, the manifest check, `go test ./test/e2e` ok, and both
   binaries built). `go test ./...` → all packages ok, `internal/verb` in
   31.0s. `scripts/check-doc-links.sh` → **exit 0**. `./bin/selftracked
   verify` → **exit 0**, `verify full: 0 violation(s), 18 advisory`, all 18
   being R13.
9. **Judgment calls, every one flagged.**
   - **`checkLinkRole` carries no row locator.** The proposal says "reused
     unchanged", so a bad role's refusal is the live door's message verbatim
     and does **not** name the `tasks[] row N` the entry sits on, unlike
     every other refusal this pass composes. The alternative — prefixing the
     locator — would have changed the message the live `link` door prints.
   - **`ensureArtifact` is called in stage four, not again in the write
     phase.** It is both the existence check and the `artifacts`-row
     resolver, so calling it twice would be a second INSERT attempt; its
     returned id is carried to the write phase instead. A row it creates for
     an entry that clears the stage is undone with the rest of the batch if a
     later entry fails — the import transaction is what "nothing is written"
     means at this door, and the tests assert exactly that.
   - **A `path` that parses as a non-artifact reference is refused
     `usage`.** The §4 grammar reads a bare integer as a **task**, so
     `"path": "5"` parses successfully as a task reference; the pass checks
     `Kind == ref.Artifact` as well as the parse and refuses `usage` (a
     malformed shape), the delta having specified no token for this case.
   - **An out-of-int64 `#<digits>` target is `usage`, an out-of-int
     `tasks[<digits>]` index is `not-found`.** Both are shape-matched but
     unrepresentable; the first is treated as a malformed id, the second
     folds into the existing "past this corpus's `tasks[]`" refusal, which is
     true of it.
   - **A duplicate `(task, artifact)` pair inside one corpus is not
     pre-refused.** `insertLink`'s `refuseExistingLink` is deliberately not
     reproduced (the proposal's own reasoning), so such a pair meets
     `task_artifacts`' primary key through the mapper. This is residue of the
     same class as the declined cycle detection, named here rather than
     assumed absent.
   - **`errTaskIDsNotPerRow`** (`internal/verb/import_insert.go:1159`) guards
     `len(taskIDs) == len(rows)`. It is an internal-consistency failure, not
     a corpus refusal, and carries no §6.1 code — added because the
     positional spelling indexes both slices in lockstep.
10. **Unverified.** The brief's baseline of "19 advisory" did not reproduce:
    `verify` reports **18**, all R13. `.selftracked/db.sqlite` and
    `.selftracked/dump.sql` share an mtime of 2026-09-03 09:59:43, before
    this application began, and this session ran no `selftracked` write verb
    — only `verify`. Nothing in this amendment writes to the repository's own
    instance (the importer tests all run against fresh instances in
    `t.TempDir()`), so the one-advisory difference is attributed to the
    tracker write already uncommitted in the tree when this work started, not
    re-derived from a pre-change measurement.

11. **Post-verification notes (2026-09-03).** An independent verifier
    (programmatic string match of every After block, a pre-amendment run of
    the new test file on a `git archive HEAD` tree — 8 of 10 functions red,
    the two green ones being controls — and an end-to-end rehearsal on a
    fresh instance) returned ACCEPTABLE with no blocking item. Two notes
    recorded here rather than fixed: (a) the one-advisory `verify`
    difference in item 10 is explained — task #238 moved to DONE in the same
    working tree, and R13 counts OPEN tasks only; (b) the rider sweep's "no
    other hit" claim in item 9 overlooks
    `docs/research/2026-09-03-import-contract-options.md:241` and `:432`
    ("both readers parse exactly five sections"), now false of the JSON
    reader — a dated evidence snapshot this repository never retro-edits,
    so it stands as the pre-amendment observation it is. A residue worth a
    tracker line, not a fix here: a duplicate `(task, artifact)` pair inside
    one corpus surfaces as the driver's raw UNIQUE message under code
    `constraint` (judgment call 5), the shape `checkLinkRole` and
    `insertPaths` compose away for their own doors. The verifier also found
    that a fresh instance's `init` seeds `research` with an empty scope, so
    an unscoped `research` row in a corpus's `paths[]` collides
    `path-exists`; the guide's example is scoped and unaffected.
