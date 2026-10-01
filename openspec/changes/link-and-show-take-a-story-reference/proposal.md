# Change: `link` and `show` take a story reference

Target: `docs/v0-spec.md` §6.2's `link`, `unlink`, `show` and `edit` rows
and §14's language paragraph, plus `PROMPT.md` with its scaffold source
and its scaffold golden, `docs/migration-guide.md` and
`docs/v0-test-design.md`. Applying it also touches verb and importer code
and their tests (see **Code obligations**). No schema change of its own:
the table it wires is added by the proposal named below.

## Rationale

**Owner ruling, 2026-09-07, recorded by meaning** (task **#292**):
`consumes`/`produces` are dropped and replaced by story-level artifact
links, with `link`/`unlink`/`show` accepting a story reference and the
existing non-empty values carried into the story's `dod`, **never parsed
into links**.

This proposal is the verb half of that ruling. The `story_artifacts`
table, the column drop, the evidence for both and the migration transform
are `openspec/changes/stories-link-their-artifacts/proposal.md`, which
applies immediately before this one; nothing from it is restated here.

**Design points this proposal settles inside that ruling**:

1. **The reference is §4's `epic:SLUG/SID`** (`docs/v0-spec.md:2048`), which
   §6.2 already names as reference grammar for `link`
   (`docs/v0-spec.md:2890-2891`), so only the `link`/`unlink` signatures
   widen; a reference naming no story takes the `not-found` refusal those
   doors already give.
2. **`epic show` removes nothing**: its stories section never read the two
   columns (`internal/verb/epics.go:327`); it gains per-story `artifacts:`
   lines the way it prints the epic's own (`:331-334`).

## Inline delta

### Edit 1 — `docs/v0-spec.md:2956` — §6.2, the `edit` row's signature

Before (this fragment survives `tasks-carry-their-story` unchanged — its
Edit 5 appends `[--story SID]` after the span quoted here):

```
[--append-note] [--dod] [--consumes] [--produces]
```

After:

```
[--append-note] [--dod]
```

### Edit 2 — `docs/v0-spec.md:2956` — §6.2, the `edit` row's story branch

Two spans in the same cell. The first survives `tasks-carry-their-story`
unchanged — its Edit 6 rewrites the same sentence but keeps the story
half verbatim; the second is this row's `story-titles-are-editable` clause,
which that proposal does not touch.

Before (a) (after `tasks-carry-their-story`):

```
a **story** reference `--title`/`--dod`/`--consumes`/`--produces`, and an
```

After (a):

```
a **story** reference `--title`/`--dod`, and an
```

Before (b):

```
alone or beside `--dod`/`--consumes`/`--produces`, and the story's `edit` event records `title: old→new` with both operands bounded — the §5.9 `detail` convention that branch's other three fields already keep.
```

After (b):

```
alone or beside `--dod`, and the story's `edit` event records `title: old→new` with both operands bounded — the §5.9 `detail` convention `dod` already keeps. The branch lost `--consumes`/`--produces` with the columns (amendment `stories-link-their-artifacts`); a story's inputs and outputs are `link`ed artifacts, and either flag is now the foreign-flag `usage` refusal this row already contracts.
```

### Edit 3 — `docs/v0-spec.md:2950` — §6.2, the `show` row's story fields

Before (its closing count word as orders 1 and 4 leave it —
`tasks-carry-their-story` Edit 7b(c) makes it five,
`show-prints-the-gate-and-the-block` Edit 1c six):

```
A **story** reference also prints `dod`, `consumes` and `produces` **when non-empty**, in text and `--json`, an empty field printing no line and carrying no key: §11.1 already names `show` as where DoD text is fetched per entity, the `edit` event clips both operands at 40 runes (§5.9), and no other reader prints these columns at all, so without this the tracked dump is their only readback. None of the six is clipped
```

After:

```
A **story** reference also prints `dod` **when non-empty**, in text and `--json`, an empty field printing no line and carrying no key, and — like a task and an epic — its linked artifacts (amendment `stories-link-their-artifacts`): §11.1 already names `show` as where DoD text is fetched per entity, the `edit` event clips both operands at 40 runes (§5.9), and no other reader prints the column at all, so without this the tracked dump is its only readback. `dod` and `blocked` are unclipped
```

### Edit 3b — `docs/v0-spec.md:503` — the same claim, second home

The revision-history paragraph for `show-surfaces-what-the-row-stores`
carries that count sentence a second time (`docs/v0-spec.md:502-505`),
about the same fields, and no pack member opens that home. The paragraph
keeps its own account of what that amendment landed; only the standing
claim about clipping, which every landing that changes the field set
falsifies, is made count-free, so no later change to the set falsifies it
again.

Before (unique — the §6.2 copy at `:2950` reads `render bound governs`):

```
field printing no line and carrying no key. None of the four is clipped —
§11.1's bound sits on the channels that render automatically and in
```

After:

```
field printing no line and carrying no key. None of them is clipped —
§11.1's bound sits on the channels that render automatically and in
```

### Edit 4 — `docs/v0-spec.md:2950` — §6.2, the `show` row's landed spellings

Before (after `tasks-carry-their-story` Edit 7b, which adds the `story`
key, and `show-prints-the-gate-and-the-block` Edit 1b, which makes the count
four and adds `blocked`):

```
the story fields are four `  LABEL: VALUE` lines labelled with their own column names, in the schema's column order, **above** the episode list; the six JSON keys are `dup_of`, `story`, `dod`, `consumes`, `produces`, `blocked`, and
```

After:

```
the story fields are two `  LABEL: VALUE` lines, `dod` and `blocked`, labelled with their own column names, in the schema's column order, **above** the episode list, and the story's artifacts print between them and the episodes under the same `  artifacts:` heading, form and ordering the task and epic lookups use; the JSON keys are `dup_of`, `story`, `dod`, `blocked` and `artifacts`, the last carried only when the story has a link, and
```

### Edit 5 — `docs/v0-spec.md:2958` — §6.2, the `link` row takes a story

Before (after `link-carries-a-note`, whose Edit 1 adds `[--note]` to this
signature):

```
`link <id\|epic:SLUG> <class[@scope]:relpath> --role R [--note]` · `unlink …`
```

After:

```
`link <id\|epic:SLUG\|epic:SLUG/SID> <class[@scope]:relpath> --role R [--note]` · `unlink …`
```

### Edit 5b — `docs/v0-spec.md:2958` — §6.2, the `link` row's Notes

Before (the cell's closing sentence, unique with its cell terminator; the
clause `link-carries-a-note` Edit 2 adds sits at the cell's head and is not
quoted here):

```
travels a change proposal per the ADR's own closing rule. |
```

After:

```
travels a change proposal per the ADR's own closing rule. **A story reference links a `story_artifacts` row** (amendment `stories-link-their-artifacts`): the §4 form `epic:SLUG/SID`, already this door's reference grammar, from the one closed role vocabulary with no story-specific roles; a reference naming no story takes the door's existing `not-found` refusal at exit 1, and every other clause of this row — existence, the containment rule, the glyph refusal, archival — applies to the story form verbatim, because they are properties of the artifact half of the pair. `epic show` prints each story's artifacts under the story the way it prints the epic's own. |
```

### Edit 6 — the language and privacy inventories drop the two column names

Four spans, each unique in its file. Every `PROMPT.md` span is carried
byte-identically by **all three tracked copies** — `PROMPT.md`, the scaffold
source `internal/scaffold/templates/PROMPT.md` and the scaffold golden
`internal/scaffold/testdata/golden/PROMPT.md` — and takes the same edit, the
golden by regeneration (`go test ./internal/scaffold -update-golden`,
`internal/scaffold/scaffold_test.go:22`), never by hand.

Before (a), `docs/v0-spec.md:3862`:

```
  goals, DoD, `consumes`/`produces`, worklog notes, resolutions,
```

After (a):

```
  goals, DoD, artifact-link notes, worklog notes, resolutions,
```

Before (b), `docs/v0-spec.md:4780`, after `link-carries-a-note` Edit 4c.
That list already names artifact-link notes — Edit 4c added them with the
door that writes them, and `criteria-carry-their-commits` Edit 6c added
`epic_criteria.commits` before it — so this landing only drops the two
columns:

```
  artifact-link notes, DoD,
  consumes/produces) that may contain local paths if written carelessly
```

After (b):

```
  artifact-link notes, DoD)
  that may contain local paths if written carelessly
```

Before (b2), `PROMPT.md:405` (three copies). The same holds for this copy
of the list, through `link-carries-a-note` Edit 4b and
`criteria-carry-their-commits` Edit 6b:

```
artifact-link notes, DoD,
consumes/produces) that may contain local paths if written carelessly
```

After (b2):

```
artifact-link notes, DoD)
that may contain local paths if written carelessly
```

Before (c), `PROMPT.md:322-323` (three copies):

```
goals, story DoD, `consumes` /
`produces`, worklog notes, resolutions, criteria text — is written in
```

After (c):

```
goals, story DoD, artifact-link
notes, worklog notes, resolutions, criteria text — is written in
```

### Edit 7 — `PROMPT.md:212` and its two mirrors — the `edit` catalogue line

Before (this fragment survives `tasks-carry-their-story` Edit 8(c), which
rewrites the rest of the same bullet):

```
[--dod D] [--consumes C] [--produces P]
```

After:

```
[--dod D]
```

### Edit 8 — `PROMPT.md:225` and `:227`, and its two mirrors — the `link` lines

Before (a) (after `link-carries-a-note` Edit 4, which adds `[--note N]`):

```
  - `link <id|epic:SLUG> <class[@scope]:relpath> --role R [--note N]` ·
```

After (a):

```
  - `link <id|epic:SLUG|epic:SLUG/SID> <class[@scope]:relpath> --role R
    [--note N]` ·
```

Before (b):

```
    `unlink <id|epic:SLUG> <class[@scope]:relpath>`
```

After (b):

```
    `unlink <id|epic:SLUG|epic:SLUG/SID> <class[@scope]:relpath>` — a
    story's inputs and outputs are links on the story (`epic:SLUG/SID`):
    inputs `grounding`/`origin-research`/`evidence`, outputs
    `output`/`report`/`adr`, never prose in its DoD
```

### Edit 9 — `docs/migration-guide.md:51` and `:215` — the story columns

Before (a), the migrates list:

```
- Stories per epic: id (`S1`, `S2`, …), title, status, DoD,
  consumes/produces.
```

After (a):

```
- Stories per epic: id (`S1`, `S2`, …), title, status, DoD.
```

Before (b), the md-table format row:

```
| `## stories` | epic, id, title, status, dod, consumes, produces |
```

After (b):

```
| `## stories` | epic, id, title, status, dod |
```

### Edit 10 — `docs/v0-test-design.md:1942-1943` — the `edit` flag partition

Before:

```
the `edit` flag set into the four flags
naming a `stories` column (`--title`, `--dod`, `--consumes`, `--produces`)
```

After:

```
the `edit` flag set into the two flags
naming a `stories` column (`--title`, `--dod`)
```

### Code obligations

Named, not written; the implementation task derives the code.

- `internal/verb/tasks_edit.go:61-62,72-73,93,140-141,191-192,209-212`, the
  story branch (`editStoryFields`, `editStory`) at `:274-351` and the flag
  names at `internal/verb/tasks.go:90-91` — `--consumes`/`--produces` leave the
  usage string, the story branch's given-set and its event detail, and stay
  declared in the flag set, refused as foreign on every reference kind — the
  foreign-flag `usage` refusal the §6.2 `edit` row contracts; `--title`/`--dod`
  remain.
- `internal/verb/tasks_show.go:207-244` and `storyFields` at `:293-302` —
  `show` prints `dod` alone plus the story's artifacts, reusing the artifact
  reader the task/epic branch uses.
- `internal/verb/artifacts.go` — `link`/`unlink` resolve a story reference
  and write/delete `story_artifacts`; the `link`/`unlink` events carry the
  story entity §4 spells.
- `internal/verb/epics.go:324-340` — `epic show` gains the per-story
  artifacts lines beside the existing epic-level section.
- `internal/verb/import.go:160`, `internal/verb/import_insert.go:877`,
  `internal/verb/import_mdtable.go:404,475` — the md-table `stories` section
  drops the two columns from its recognized set and its INSERT; a
  story-artifacts section is out of scope here.
- `docs/v0-test-design.md` — new cases for the story branch of
  `link`/`unlink`/`show` and for `epic show`, and these rows amended in
  place beside Edit 10: amended: `TC-EPIC-178` (`:1762`) — the two flags
  leave the story's and the epic's foreign sets and the task's given set;
  amended: `TC-STORY-11` (`:1964`) — the publication case pins `dod`
  alone; amended: `TC-STORY-97` and `TC-STORY-98` (`:2070-2071`) — the two
  flag-set cases become one asserting each flag is now a `usage` refusal;
  amended: `TC-STORY-113` (`:2091`) — the escape spans become `title`,
  `dod`, an artifact line and an episode's `commits`/`note`; amended:
  `TC-OBS-115` (`:3961`) — the three conditional story fields become `dod`
  plus the artifacts section; amended: `TC-REG-30` (`:4499`) — `edit`'s
  free-text door list loses both flags; amended: `TC-REG-08`
  (`:4534`) — the story `edit` detail case keeps its `--dod` leg and loses
  its `--consumes`/`--produces` tail, those flags being the `usage` refusal
  the six rows above pin. The applier recomputes §13's
  counts with `make check-test-design`, never by hand.

## Status

Drafted 2026-09-07; size class **full** (under the 16,384-byte cap); review
tier: FULL (schema object) — round held:
`docs/research/2026-09-16-r5-critic-round-outcome.md`.

Pack order: 6 of 8, applied after `stories-link-their-artifacts`. Edits 1,
2(a) and 7 quote their Before as `tasks-carry-their-story` (order 1) leaves
it; Edits 5 and 8 as `link-carries-a-note` (order 3) leaves it; Edits
6(b) and 6(b2) as orders 2 and 3 together leave them; Edit 4 as
orders 1 and 4 together leave it. Every other Before is the text its file
carries today, `stories-link-their-artifacts` (order 5) touching no §6.2
row, no §14 span and no `PROMPT.md` line quoted here.

Schema version: this change defines and rides no schema version of its own;
it wires the `story_artifacts` table that `stories-link-their-artifacts`
adds in the S2 pack's shared bump of `internal/schema/schema.go:28` from 2
to 3, so it lands only after that proposal. The spec's revision-history
entry covering both halves is that proposal's Edit 4; this change adds no
entry of its own.

**ACCEPTED 2026-09-08; applied** (spec 3.153; the code in batch B4 of
task #344, 2026-10-01, beside amendment
`a-story-link-is-read-where-its-siblings-are`; the removal of the story's
`consumes`/`produces` from `edit`, the importer and the migration guide in
batch B1, `eb04e9a`). Corrected by R5
on 2026-09-16 under that ratification. Corrected by round #397 on
2026-10-01 under the same ratification: batch B1 named, and the
`--consumes`/`--produces` obligation states that both stay declared.

## Ratification

Owner ruling 2026-09-08, by meaning: ratified as drafted, in pack order.

Item 4 (owner, 2026-09-07, recorded by meaning): `consumes`/`produces`
are dropped and replaced by story-level artifact links, lifting that
section 17 deferral into the same bump — a `story_artifacts` table
shaped exactly like `task_artifacts` and `epic_artifacts` (artifact,
role, note), the same closed role vocabulary with no new roles, and
`link`/`unlink`/`show` accepting a story reference; the non-empty
`consumes`/`produces` values are carried into the story's `dod` as one
"inputs: … outputs: …" line, never parsed into links. Quoted here on
the owner's word of 2026-09-24 (#336).
