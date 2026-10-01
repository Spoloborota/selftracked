# Change: stories link their artifacts

Target: `internal/schema/ddl.sql` and its §5.7/§5.8 mirrors in
`docs/v0-spec.md`, §17 (the deferral bullet), plus the revision history.
Applying it also touches dump, load and migration code and their tests
(see **Code obligations**). The verb half of the same ruling — the §6.2
rows, §14 and `PROMPT.md` — is
`openspec/changes/link-and-show-take-a-story-reference/proposal.md`, which
applies immediately after this one.

## Rationale

`stories.consumes` and `stories.produces` are **echo-only**: `edit` writes
them and `show` echoes them back, no rule, close condition or `prime` field
reads them, and they restate what `dod` and the worklog already say
(`docs/research/2026-09-05-schema-column-usage.md:105-106`, divergence 7 at
`:220-222`, item 4 at `:253-255`). They are also half-used: 26 of 79
stories carry a non-empty `consumes` and 27 a non-empty `produces`
(`docs/research/2026-09-05-schema-column-usage.md:105-106`, at that
document's own anchor).

Meanwhile §17 defers **story-level artifact links**
(`docs/v0-spec.md:5168`) and `internal/schema/ddl.sql:198-201` records the
same deferral in the DDL. The two items are one question: what a story
consumed and produced is a set of *artifacts*, and the tracker already has
the table shape for that fact twice over (`task_artifacts`,
`epic_artifacts` — `internal/schema/ddl.sql:178-196`, mirrored at
`docs/v0-spec.md:2368-2386`).

**Owner ruling, 2026-09-07, recorded by meaning** (task **#292**):
`consumes`/`produces` are dropped and replaced by story-level artifact
links, lifting that §17 deferral into the same bump — a `story_artifacts`
table shaped exactly like the other two, the same closed role vocabulary
with **no new roles** (inputs `grounding`/`origin-research`/`evidence`,
outputs `output`/`report`/`adr`), and `link`/`unlink`/`show` accepting a
story reference. Grounds: the story is this tracker's unit of execution —
49 of 80 stories were executed without any task naming them — so an
artifact attached to a story is the norm. The 27 non-empty values are
carried into the story's `dod` as one `inputs: … outputs: …` line,
**never parsed into links**.

**Design points this proposal settles inside that ruling**:

1. **The role vocabulary is copied verbatim, `home` and all**, because
   "shaped exactly like" is the ruling; R13 keeps reading task homes only
   (`internal/verify/rules_fs.go:584`) and gains no story clause here.
2. **The `dod` line is appended behind a ` --- ` separator**, borrowed as a
   convention from `--append-note`, which already writes it into its own
   column (`PROMPT.md:213-214`) — nothing in `dod`'s specification gives
   the separator a meaning, and the transform claims none for it; a blank
   `dod` receives the line alone; the halves keep the order
   `inputs: <consumes>; outputs: <produces>` and an empty half is omitted
   with its label.
3. **The transform never guesses a link**: the carried text is unvalidated
   prose, so parsing it would manufacture rows that are not facts.

This change rides the S2 pack's schema bump from 2 to 3
(`internal/schema/schema.go:28`) through the one shared `T_2` transform; it
contributes the `stories` column drop, the `dod` rewrite and the new table
to that transform and adds no transform of its own.

## Inline delta

### Edit 1 — `internal/schema/ddl.sql:124-125` and `docs/v0-spec.md:2288-2289` — `stories` drops the two columns

The two spans are byte-identical today; the same edit applies to both.

Before:

```
  dod TEXT NOT NULL DEFAULT '', consumes TEXT NOT NULL DEFAULT '',
  produces TEXT NOT NULL DEFAULT '',
```

After:

```
  dod TEXT NOT NULL DEFAULT '',   -- inputs/outputs are story_artifacts rows
                                  -- (amendment stories-link-their-artifacts)
```

### Edit 2 — `internal/schema/ddl.sql:196-201` and `docs/v0-spec.md:2386-2391` — `story_artifacts` lands, the deferral comment retires

Byte-identical in both files; the first line quoted closes `epic_artifacts`
(`internal/schema/ddl.sql:188-196`, mirrored at `docs/v0-spec.md:2378-2386`),
which is re-quoted nowhere.

Before:

```
) STRICT, WITHOUT ROWID;
-- role='home': a task/epic's narrative home(s); several legal; a dangling home
-- is unrecordable (the artifact must exist to be linked). R13 warns about OPEN
-- tasks with no home. Story-level attribution rides in worklog/note text for
-- v0 (story_artifacts is additive later, §17). Pointers to non-file targets
```

After:

```
) STRICT, WITHOUT ROWID;
CREATE TABLE story_artifacts (
  epic TEXT NOT NULL,
  story TEXT NOT NULL,
  artifact INTEGER NOT NULL REFERENCES artifacts(id),
  role TEXT NOT NULL CHECK (role IN
    ('home','origin-research','evidence','grounding','decision-package','adr',
     'workdir','output','report','run')),
  note TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (epic, story, artifact),
  FOREIGN KEY (epic, story) REFERENCES stories(epic, id)
) STRICT, WITHOUT ROWID;
-- role='home': a task/epic's narrative home(s); several legal; a dangling home
-- is unrecordable (the artifact must exist to be linked). R13 warns about OPEN
-- tasks with no home, and reads task homes only. A story's inputs and outputs
-- are its own rows here (amendment stories-link-their-artifacts): inputs are
-- grounding/origin-research/evidence, outputs output/report/adr, from the one
-- closed vocabulary above. Pointers to non-file targets
```

### Edit 3 — `docs/v0-spec.md:5168` — §17, the deferral is lifted

Before (after `tasks-carry-their-story`, whose Edit 3 removes the
task↔story bullet from the same span):

```
preupdate-hook auto-events · story-level artifact links · `story move`/
```

After:

```
preupdate-hook auto-events · `story move`/
```

### Edit 4 — the revision history

`docs/v0-spec.md:13` carries `Status: **DRAFT, revision 3.141 — for owner
review.**`; the applier takes the **next free** revision number and writes
the same number at line 13 and in the paragraph below.

Before (the running paragraph's tail, `docs/v0-spec.md:1763`; this anchor is
the whole Before and is unique in the file, whatever revision the previously
applied pack member left in front of it):

```
→ this revision.
```

After (the applier takes the **next free** revision number and writes it in
place of `3.14N` here and at line 13):

```
→ stories link their artifacts:
`stories.consumes`/`produces` were echo-only free text, read by no rule and
non-empty on 27 of 87 stories. They are dropped for `story_artifacts` — the
`task_artifacts`/`epic_artifacts` shape keyed `(epic, story, artifact)`, the
same closed role vocabulary with no new roles — which lifts §17's
story-level-artifact-links deferral and the DDL comment recording it;
`link`/`unlink` take the §4 story reference, `show` and `epic show` print a
story's artifacts, and the migration carries the 27 existing values into
`dod` as one `inputs: … outputs: …` line rather than guessing at links
(`stories-link-their-artifacts`, §5.7, §5.8, §6.2, §14,
§17; task **#292**, epic `schema-review`) (rev 3.14N) → this revision.
```

### Code obligations

Named, not written; the implementation task derives the code.

- `internal/schema/ddl.sql:118-129` and `:188-201` — Edits 1-2;
  `internal/schema/schema.go:28` and `:40` move to 3 through the pack's
  shared migration, not through this proposal alone: the pack index's §3
  names this landing as the one that carries the migration.
- `internal/schema/ddl.sql:1` — the header line
  `-- selftracked schema, version 2.` becomes
  `-- selftracked schema, version 3.` with that same migration: the line is
  version-bearing by the convention `internal/load/ddl_v1.sql:1` sets, so a
  version-3 DDL may not keep a version-2 header. The frozen `ddl_v2.sql`
  keeps its own version-2 line, and the scaffold golden dump's copy of the
  header is regenerated, never hand-edited.
- `internal/load/parse.go:52` and `internal/dump/serialize.go:70` — the
  `stories` column list loses `consumes`/`produces`; both gain a
  `story_artifacts` entry beside the `task_artifacts`/`epic_artifacts` ones,
  ordered after `epic_artifacts` and keyed `epic, story, artifact`.
- `internal/load/` — the frozen `ddl_v2.sql` and the `Steps[2]` entry are
  **created with this landing**, the one that carries the shared migration:
  their `Tables` carry the v2 column list of every table the pack moves,
  this proposal's `stories` among them, and proposals 1 and 2 contribute
  theirs without creating either file. `T_2` rewrites each story's `dod`
  per design point 2 and drops the two values, and creates
  `story_artifacts` empty. `internal/load/steps_v1.go:52` stays frozen.
- The verb, `epic show` and importer obligations of the same ruling belong
  to `link-and-show-take-a-story-reference` and are listed there.
- `test/migration/testdata/` — a `v2/{old.sql,expected-v3.sql}` fixture pair
  on the `v1` pattern, shared with the pack's other schema changes, covering
  a story with both values, one with only `produces`, one with neither, and
  a non-empty `dod` receiving the appended line. **This landing completes
  the pair**, the shared migration and the version constant arriving with it
  (index §3): proposals 1 and 2 contribute their own tables' rows to the
  same pair, which no migration test exercises until the constant moves, so
  the pair is complete once — here — and not at each intermediate landing.
- `docs/v0-test-design.md` — cases for the transform;
  `scripts/check-test-design.py` recomputes §13's counts.
- **`docs/v0-entity-state-reference.md` is not edited by this proposal or by
  any other member of the pack**, and this bullet is the pack's one
  statement of it. That document is the **spec-derived oracle**, corrected
  in one pass per batch of ratified amendments against the specification
  revision it is then read against — its revision 2 took the consequential
  edits of twenty amendments at once
  (`docs/v0-entity-state-reference.md:23-30`) — so the pack names the cells
  it falsifies rather than patching them proposal by proposal. Five go
  stale when the pack lands: R13's predicate (`:2395`), the story's
  `consumes`/`produces` (`:1795`, `:1799`), the **conventional**
  task↔story correlation (`:1919-1925`), the two deferrals proposals 1
  and 5 lift from the list at `:4257`, and the `epic_criteria` attribute
  enumeration (`:1626-1628`), which lacks proposal 2's `commits`.

## Status

Drafted 2026-09-07; size class **full** (under the 16,384-byte cap); review
tier: FULL (schema object) — round held:
`docs/research/2026-09-16-r5-critic-round-outcome.md`.

Pack order: 5 of 8, applied after `show-prints-the-gate-and-the-block`.
Edit 3 quotes its Before as `tasks-carry-their-story` (order 1) leaves it;
Edits 1, 2 and 4 quote the text their files carry today. The verb half,
`link-and-show-take-a-story-reference` (order 6), applies next and quotes
no span this proposal edits. `r13-watches-the-standalone-task` (order 7)
then re-quotes Edit 2's After for the `role='home'` comment, which is why
that After changes no R13 predicate.

Schema version: this change rides the S2 pack's shared bump of
`internal/schema/schema.go:28` from 2 to 3 through the one `T_2` transform;
it defines no version of its own.

**ACCEPTED 2026-09-08; applied** (spec 3.153, schema 3). Corrected by R5
on 2026-09-16 under that ratification. Corrected by round #397 on
2026-10-01 under the same ratification: `T_2` reads a blank `dod` and an
empty half as the empty string — a whitespace-only `dod` is kept, with the
folded line appended behind the ` --- ` separator, and a whitespace-only
`consumes` or `produces` half is folded, not omitted — the reading
`docs/research/2026-09-30-b1-fork-blank-dod-fold.md` recommends (option
A) for `dod` and notes for the halves.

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
