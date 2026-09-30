# Change: tasks carry their story

Target: `internal/schema/ddl.sql` and its §5.5 mirror in `docs/v0-spec.md`,
§11.2 (the stated limitation), §17 (the deferral bullet), §6.2's `create`,
`edit` and `show` rows, `PROMPT.md` with its scaffold mirror,
`docs/v0-test-design.md`, plus the
revision history. Applying it also touches verb, dump and load code and
their tests (see **Code obligations** and **Status**).

## Rationale

No column links a task to a story. 73 of the 277 tasks at that document's
anchor name a story id (`S<n>`) in title or note and **33 carry no epic at
all**, so the reference resolves against nothing
(`docs/research/2026-09-05-schema-column-usage.md:183-187`; the `tasks`
inventory row for `epic` at `:86`). The gap is still growing rather than a
closed artefact of one past session: as of dump `0294ab13ec82` the table
carries 27 rows more than that anchor, three of them naming a story in
prose (`docs/research/2026-09-06-schema-items-1-3-9.md:33-42`).

§11.2 already writes this down as a **stated limitation** —
"nothing in the data model says which task answers which story"
(`docs/v0-spec.md:4619-4620`) — and §17 defers the repair as "a schematic
task↔story blocked-question link" (`docs/v0-spec.md:5168-5170`). The
follow-up research establishes that the two are **not the same item**: the
deferral is a proper subset, the general attribution question being unruled
rather than refused
(`docs/research/2026-09-06-schema-items-1-3-9.md:75-102`).

**Owner ruling, 2026-09-07, recorded by meaning** (task **#292**): accepted,
and wider than the recommendation — the schema-version bump lifts the §17
deferral **in full**, landing both the general task→story attribution (a
nullable `tasks.story` constrained against `stories(epic, id)` together with
`tasks.epic`) and the schematic task↔story blocked-question link that §17
deferred and §11.2 names as a stated limitation; the companion edits to
§11.2 and §17 are part of the same amendment.

**Design points this proposal settles inside that ruling:**

1. **The flag is `--story SID` on `create` and on the `edit` task branch**,
   the story id alone, `SID` being epic-scoped: without an epic (stored or
   supplied in the same command) it is a `usage` refusal at exit 1, the
   composite FK being otherwise satisfied vacuously by the NULL epic.
2. **`--detach` clears the story with the epic**, the pair being the
   reference: a story id surviving its epic is the unresolvable `S1` the
   evidence counts 33 of; re-homing travels `--epic SLUG --story SID`, and
   clearing the story alone is not offered here.
3. **`show` prints `story: SID` when set**, text and `--json`, a
   conditional key on `dup_of`'s model.
4. **The blocked-question link is the same column and nothing else**: the
   IN-REVIEW question task carries the blocked story's `(epic, story)`, so
   "which task answers which story" is a query, not a reading of prose. It
   is the smallest schematic form — the reverse is derivable from it, and a
   pointer column on `stories` would make two writers of one fact; `story
   block --reason` and `story unblock` naming the question task's `#NN`
   stays a **working-contract convention**, not what makes it schematic.
5. **The migration adds the column NULL and does not backfill from prose**:
   the 73 mentions are unvalidated free text, 33 unresolvable by
   construction, so a transform guessing would manufacture FK-valid rows
   that are not facts; backfill is a later manual pass through
   `edit --story`, task-tracked, not part of `T_2`.
6. **`v_ready` is unchanged**: it is `SELECT t.* FROM tasks t`
   (`internal/schema/ddl.sql:319-325`), so the new column flows through the
   view without touching its filter.

## Inline delta

### Edit 1 — `internal/schema/ddl.sql:84-90` and `docs/v0-spec.md:2232-2238` — `tasks` gains `story`

The two spans are byte-identical today; the same edit applies to both.

Before:

```
  epic TEXT REFERENCES epics(slug),
  created_at TEXT NOT NULL, updated_at TEXT NOT NULL,
  CHECK ((status = 'DUPLICATE') = (dup_of IS NOT NULL)),
  CHECK (status NOT IN ('DONE','WONT-DO') OR status_note <> ''),
  CHECK (dup_of IS NULL OR dup_of <> id),
  CHECK (parked = '' OR status IN ('OPEN','NEEDS-TRIAGE'))
) STRICT;
```

After:

```
  epic TEXT REFERENCES epics(slug),
  story TEXT,                         -- the story this task belongs to, inside
                                      -- `epic`; NULL = unattributed. Written by
                                      -- create/edit --story, cleared by --detach
  created_at TEXT NOT NULL, updated_at TEXT NOT NULL,
  CHECK ((status = 'DUPLICATE') = (dup_of IS NOT NULL)),
  CHECK (status NOT IN ('DONE','WONT-DO') OR status_note <> ''),
  CHECK (dup_of IS NULL OR dup_of <> id),
  CHECK (parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')),
  -- a story id without its epic names no row (the 33 unresolvable prose
  -- references this column replaces), so the pair travels together:
  CHECK (story IS NULL OR epic IS NOT NULL),
  FOREIGN KEY (epic, story) REFERENCES stories(epic, id)
) STRICT;
```

### Edit 2 — `docs/v0-spec.md:4616-4621` — §11.2, the stated limitation becomes the rule

Before:

```
Stated limitation: the
task↔story correlation is conventional (shared epic + matching prose in
`--reason`/title), not schematic — with several blocked stories and several
IN-REVIEW tasks in one epic, nothing in the data model says which task
answers which story; an epicless question task correlates by prose alone.
A schematic link is a named deferral (§17).
```

After:

```
The task↔story correlation is
**schematic**: the question task carries `tasks.story` — the blocked story's
id, with that story's epic — so "which task answers which story" is a query
over the `(epic, story)` pair, not a reading of prose, and several blocked
stories with several IN-REVIEW tasks in one epic stay distinguishable. The
column is the whole mechanism: no column on `stories` points back, because a
second writer of one fact is the cost the three-surface pattern above already
pays once and states deliberately. A question task left without a story is
not an illegal state — it falls back to the old convention (shared epic plus
prose) and is a working-contract lapse, which is why `story block --reason`
and `story unblock` name the question task's `#NN` in reason and resolution,
so the story-side row reads on its own.
```

### Edit 3 — `docs/v0-spec.md:5168-5170` — §17, the deferral is lifted

Before:

```
preupdate-hook auto-events · story-level artifact links · a schematic
task↔story blocked-question link (§11.2's correlation stays conventional in
v0) · `story move`/
```

After:

```
preupdate-hook auto-events · story-level artifact links · `story move`/
```

### Edit 4 — `docs/v0-spec.md:2949` — §6.2, the `create` row's signature

Before:

```
`create --title T [--status OPEN\|IN-REVIEW\|NEEDS-TRIAGE (default NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--label] [--json]`
```

After:

```
`create --title T [--status OPEN\|IN-REVIEW\|NEEDS-TRIAGE (default NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label] [--json]`
```

### Edit 4b — `docs/v0-spec.md:2949` — §6.2, the `create` row's Notes

Before (the cell's closing sentence, unique with its cell terminator):

```
erased outright by the first later `set-status` without `--note`. |
```

After:

```
erased outright by the first later `set-status` without `--note`. **`--story SID` attributes the task to a story of its epic** (amendment `tasks-carry-their-story`): `SID` is epic-scoped, so `--story` without an epic on the same command is a `usage` refusal at exit 1, checked before the insert; the pair is stored as `(epic, story)` against `stories(epic, id)`. |
```

### Edit 5 — `docs/v0-spec.md:2956` — §6.2, the `edit` row's signature

Before:

```
`edit <ref> [--title] [--goal] [--note] [--append-note] [--dod] [--consumes] [--produces] [--epic SLUG\|--detach]`
```

After:

```
`edit <ref> [--title] [--goal] [--note] [--append-note] [--dod] [--consumes] [--produces] [--epic SLUG\|--detach] [--story SID]`
```

### Edit 6 — `docs/v0-spec.md:2956` — §6.2, the `edit` row's flag domains

Before:

```
a **task** reference takes `--title`/`--note`/`--epic`/`--detach`, a **story** reference `--title`/`--dod`/`--consumes`/`--produces`, and an **epic** reference `--goal` alone.
```

After:

```
a **task** reference takes `--title`/`--note`/`--epic`/`--story`/`--detach`, a **story** reference `--title`/`--dod`/`--consumes`/`--produces`, and an **epic** reference `--goal` alone. `--story SID` re-homes the task inside its epic and refuses (`usage`, exit 1) when the row has no epic and none is supplied in the same command; **`--detach` clears the story with the epic** (amendment `tasks-carry-their-story`) — a story id outliving its epic is the unresolvable reference the column exists to end — and clearing the story alone has no flag in v0.
```

### Edit 7 — `docs/v0-spec.md:2950` — §6.2, the `show` row

Before:

```
A task in status **DUPLICATE** also names its canonical, in text and `--json`; a task that is not a duplicate prints no such field and carries no such key (amendment `show-surfaces-what-the-row-stores`).
```

After:

```
A task in status **DUPLICATE** also names its canonical, in text and `--json`; a task that is not a duplicate prints no such field and carries no such key (amendment `show-surfaces-what-the-row-stores`). A task carrying a story prints `story:` beside its epic, in text and `--json`, on the same conditional model (amendment `tasks-carry-their-story`): an unattributed task prints no line and carries no key, so the absence of an attribution is legible as absence rather than as an empty value.
```

### Edit 7b — `docs/v0-spec.md:2950` — §6.2, the `show` row's landed spellings

Three spans of the same cell: the token joins the slot the other inline
tokens share, the `story` key joins the enumeration, the count word moves.

Before (a) (the token clause's tail, unique in the file):

```
`epic:SLUG` and `parked:REASON` occupy;
```

After (a):

```
`epic:SLUG` and `parked:REASON` occupy, and a task carrying a story adds `story:SID` in that same slot;
```

Before (b):

```
the four JSON keys are `dup_of`, `dod`, `consumes`, `produces`, and
```

After (b):

```
the five JSON keys are `dup_of`, `story`, `dod`, `consumes`, `produces`, and
```

Before (c) (unique — the copy at `:503` reads `bound sits on`):

```
None of the four is clipped — §11.1's render bound governs
```

After (c):

```
None of the five is clipped — §11.1's render bound governs
```

### Edit 8 — `PROMPT.md:181-182`, `:209-210` and `:211-212` — the working contract

Each Before below is unique in `PROMPT.md`, and the identical edit applies to
**all three tracked copies** — `PROMPT.md`, its scaffold source
`internal/scaffold/templates/PROMPT.md` and the scaffold golden
`internal/scaffold/testdata/golden/PROMPT.md`, the last regenerated with
`go test ./internal/scaffold -update-golden`
(`internal/scaffold/scaffold_test.go:22`) rather than hand-edited; a
divergence between the three is a gate failure, not a choice.

Before (a):

```
move the question task to
`IN-REVIEW` and `story block --reason` the affected story.
```

After (a):

```
move the question task to
`IN-REVIEW` with `--story SID` naming the story it blocks, and `story block
--reason` the affected story naming that task's `#NN` in the reason.
```

Before (b):

```
  - `create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE (default
    NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--label]`
```

After (b):

```
  - `create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE (default
    NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label]` —
    `--story` attributes the task to a story of its epic and needs that
    epic; write the attribution here, never as `S<n>` in the title or note
```

Before (c):

```
  - `edit <ref> [--title T] [--note N] [--append-note N] [--goal G]
    [--dod D] [--consumes C] [--produces P] [--epic SLUG|--detach]` —
```

After (c):

```
  - `edit <ref> [--title T] [--note N] [--append-note N] [--goal G]
    [--dod D] [--consumes C] [--produces P] [--epic SLUG|--detach]
    [--story SID]` — `--detach` clears the story with the epic;
```

### Edit 9 — the revision history

`docs/v0-spec.md:13` carries `Status: **DRAFT, revision 3.141 — for owner
review.**`; the applier takes the **next free** revision number (3.142 if
this is the next amendment applied, otherwise the next one free after the
rest of the S2 pack) and writes the same number in both places.

Before (the running paragraph's tail, `docs/v0-spec.md:1763`; this anchor is
the whole Before and is unique in the file):

```
→ this revision.
```

After (the applier writes the **next free** revision number in place of
`3.142` here and at line 13):

```
→ tasks carry their story:
no column linked a task to a story, so 73 of 277 tasks named one in prose and
33 of those had no epic to resolve it against. `tasks` gains a nullable
`story`, constrained against `stories(epic, id)` together with `tasks.epic`
and written by `create`/`edit --story`; `--detach` clears it with the epic
and `show` prints it when set. The same column carries §11.2's
blocked-question correlation, which stops being conventional, so §17's
deferral of a schematic task↔story link is lifted in full; existing rows
migrate NULL and are attributed by hand
(`tasks-carry-their-story`, §5.5, §6.2, §11.2, §17; task **#292**, epic
`schema-review`) (rev: next free) → this revision.
```

### Code obligations

Named, not written; the implementation task derives the code.

- `internal/schema/ddl.sql:75-90` — the table above; `internal/schema/schema.go:28`
  and `:40` move to 3 with `T_2`, not alone.
- `internal/load/parse.go:50` — the `tasks` entry of `expectedColumns` gains
  `story` after `epic`, matching the DDL column order.
- `internal/dump/serialize.go:62` — the `tasks` table spec's column list gains
  `story` in the same position, so the serializer emits it.
- `internal/load/` — the frozen `ddl_v2.sql` and its `Steps[2]` entry are
  created with the shared migration (proposal 5); this change contributes
  the v2 `tasks` column list and the `T_2` step appending a NULL `story`
  to every `tasks` row, and nothing else.
  `internal/load/steps_v1.go:48` stays frozen.
- `internal/verb/tasks_create.go:26-32,48-51` — `create` gains the
  `--story` flag, the no-epic `usage` refusal, and the column in its INSERT;
  the `create` event detail is unchanged.
- `internal/verb/tasks_edit.go:216` and `:442` — the `edit` task branch gains
  `--story` in its flag domain and refusal set, writes the column, logs the
  old→new pair as the epic edit does, and `--detach` clears it with
  `epic`.
- `internal/verb/tasks.go:178-196` and `internal/verb/tasks_show.go:53-104` —
  `scanTask` selects the column and `showTask` prints `story:` beside the
  epic, with the conditional `--json` key.
- `test/migration/testdata/` — the one `v2/{old.sql,expected-v3.sql}` pair,
  completed with the shared migration at proposal 5; this change owns only
  its `tasks` rows.
- `docs/v0-test-design.md` — cases for `create`/`edit --story`, the
  no-epic `usage` refusal, `--detach` clearing the story with the epic,
  `show`'s conditional `story:` line and key, and `T_2`'s NULL rows;
  §13's counts by `scripts/check-test-design.py`.

## Status

Drafted 2026-09-07; size class **full** (under the 16,384-byte cap); review
tier: FULL (schema object) — round held:
`docs/research/2026-09-16-r5-critic-round-outcome.md`.

Pack order: 1 of 8, applied first — every later member of the pack that
re-quotes a span this one rewrites (§17, §6.2's `create` row and its Notes,
the `edit` row, the `show` row's key list, `PROMPT.md`'s `create` and `edit`
catalogue lines) quotes it as this proposal's After leaves it.

Rides the shared bump the pack index coordinates,
`internal/schema/schema.go:28` to 3 through
`T_2`; it defines no version of its own. Corrected by R5, 2026-09-16,
under that ratification.

**ACCEPTED 2026-09-08; applied** (spec 3.149, schema 3).

## Ratification

Owner ruling 2026-09-08, by meaning: ratified as drafted, in pack order. Item 1: column plus convention satisfies the ruling.
