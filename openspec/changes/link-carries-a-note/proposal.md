# Change: the link door carries a note

Target: `docs/v0-spec.md` §6.2 — the `link` row's signature and its
description, the `show` row's forward-lookup line — §14's privacy list,
plus the revision history. Applying it also touches `PROMPT.md` and its generated mirror
`internal/scaffold/templates/PROMPT.md`, `internal/verb/artifacts.go` and
`internal/verb/tasks.go` (see **Status** and **Code obligations**). No DDL
change, no `schema_version` bump, no migration.

## Rationale

`artifacts.note`, `task_artifacts.note` and `epic_artifacts.note` are
specified columns that no door can write. Every insert omits them —
`internal/verb/artifacts.go:264` (`task_artifacts`), `:267`
(`epic_artifacts`) and `:406` (`artifacts`) — and no verb updates them
afterwards; the three are the only **fully unreachable** columns in the
67-column inventory, a state
`docs/research/2026-09-05-schema-column-usage.md:223-227` (§3 divergence 8)
records and `:248-252` (§4 item 3) puts to the owner as drop-or-repair.
`docs/research/2026-09-06-schema-items-1-3-9.md:178-183` establishes the
sharper fact: there is **no `--note` flag at all**, not an unwired one —
the door was never given the parameter, so nothing is being dropped on the
floor between the flag and the write.

Counts, **as of dump `5b0689593e7a`**: 0 of 59 `artifacts` rows, 0 of 60
`task_artifacts` rows and 0 of 29 `epic_artifacts` rows carry a non-empty
`note`; the totals are what `grep -c '^INSERT INTO artifacts '
.selftracked/dump.sql` prints, and the same count over `task_artifacts` and
`epic_artifacts`, the zeros following from the door — every insert named
above omits the column.
The divergence has only grown in row count since the research
anchor and is unchanged in kind — zero by omission at the door, not by any
rule.

The research dissolves the fork toward wiring rather than dropping
(`docs/research/2026-09-06-schema-items-1-3-9.md:206-222`): nothing argues
against per-link prose as a concept, the DDL comment on the same section
already treats it as a wanted affordance
(`internal/schema/ddl.sql:198-201`), and the costs are asymmetric —
dropping needs a version bump and a migration removing columns from two
`WITHOUT ROWID` composite-key tables, wiring needs a verb-layer flag and no
schema change at all.

**Owner ruling, 2026-09-07, recorded by meaning** (task **#292**):
accepted as recommended — wire a `--note` flag on the artifact link verb;
the three `note` columns stay.

Two points the ruling left to the applier and this proposal fixes:

1. **`artifacts.note` is set by the same flag, and only when that `link`
   call is what creates the artifact row.** `ensureArtifact`
   (`internal/verb/artifacts.go:375`) is get-or-create; an existing
   artifact row is left alone, because a second `link` to the same file
   from another task would otherwise silently rewrite the first caller's
   note. The link-table note is per-link and always written from the flag.
2. **`show` gains a read side**, which is why the class is `full` rather
   than the `light` the research sized (see **Status**). An unreadable
   column is the defect this change exists to end; writing one whose only
   readback is the tracked dump would repeat it in a smaller form. The
   note is appended after the role in the existing forward-lookup line and
   only when non-empty, matching the `(role, archived)` precedent already
   in that line and the empty-field-prints-nothing posture §6.2's `show`
   row states for a story's `dod`.

**No DDL and no §5.8 edit**, checked and recorded here so the applier does
not go looking: neither `internal/schema/ddl.sql:166-201` nor its §5.8
mirror (`docs/v0-spec.md:2357-2391`) calls the three columns unreachable,
unwired or deferred. `task_artifacts.note`'s comment already reads "free
prose describing the link", which is exactly what the flag now writes, and
the section's closing comment about non-file pointers stays true. Neither
file is edited, and the closed role vocabulary — listed byte-identically at
`internal/schema/ddl.sql:182-183` and `:192-193` — is not touched by this
change.

## Inline delta

Every `Before` block below was verified **unique** in its file with
`grep -F -c`.

### Edit 1 — `docs/v0-spec.md:2958` — the `link` row's signature

Before:

```
| `link` | `link <id\|epic:SLUG> <class[@scope]:relpath> --role R` · `unlink …`
```

After:

```
| `link` | `link <id\|epic:SLUG> <class[@scope]:relpath> --role R [--note]` · `unlink …`
```

The signature spells the flag `[--note]`, without a metavariable, matching
the `rel add … [--note]` row directly above it (`docs/v0-spec.md:2957`);
`PROMPT.md` keeps its own `[--note N]` house spelling (Edit 4).

### Edit 2 — `docs/v0-spec.md:2958` — the `link` row's description

Before:

```
| Role from the closed vocabulary. File must exist
```

After:

```
| Role from the closed vocabulary. **`--note` carries free prose about the link** (amendment `link-carries-a-note`): it is written to the link row's `note` (§5.8's `task_artifacts.note`/`epic_artifacts.note`, "free prose describing the link"), and to `artifacts.note` **only when this same call creates the artifact row** — an artifact already registered keeps the note it has, since a later link from another task must not rewrite the first caller's prose. It is an ordinary §6.1 **value flag**: an empty value is the absent-flag sentinel, so `--note ""` writes nothing and clears nothing, and the text passes §8.1's write-time text rules at the door like every other stored prose. Omitting it stores `''`, which is what every link written before this amendment carries. The `link` **event** detail is unchanged — it names the role and the artifact, not the note, the way `rel add`'s does. File must exist
```

### Edit 3 — `docs/v0-spec.md:2950` — the `show` row's forward lookup

Before:

```
archived marked `(role, archived)`, ordered class → scope → relpath
```

After:

```
archived marked `(role, archived)`, the link's `note` appended after the parenthesis as ` — NOTE` **when non-empty** and printed not at all when empty (amendment `link-carries-a-note`: `research:x.md (evidence) — why it grounds the story`), the same posture this row already states for a story's `dod`; ordered class → scope → relpath
```

The line is rendered from one SQL expression shared by `show <task-ref>`,
`show epic:SLUG` and `epic show` (`internal/verb/tasks_show.go:49-51`), so
text and `--json` change together and no fourth JSON key is added: the
existing `artifacts[]` strings carry the note inline. The **reverse**
lookup (`show <artifact-ref>`, `internal/verb/tasks_show.go:316,321`) is
deliberately untouched — it lists a role per linked task or epic and a
per-link note repeated down that list would restate what each task's own
`show` already prints.

### Edit 4 — `PROMPT.md:225` and its two mirrors — the `link` catalogue line

The three tracked copies are byte-identical over this region — `PROMPT.md`,
the scaffold source `internal/scaffold/templates/PROMPT.md` and the scaffold
golden `internal/scaffold/testdata/golden/PROMPT.md` — and the same edit
reaches all three, the golden by regeneration (`go test ./internal/scaffold
-update-golden`, `internal/scaffold/scaffold_test.go:22`), never by hand.

Before:

```
  - `link <id|epic:SLUG> <class[@scope]:relpath> --role R` ·
```

After:

```
  - `link <id|epic:SLUG> <class[@scope]:relpath> --role R [--note N]` ·
```

`[--note N]` is the spelling the `rel add` line immediately above already
uses in these two files (`PROMPT.md:223`). No sentence of the working
contract is added: the flag is optional, its meaning is the one the
catalogue's other `--note` flags carry, and the contract's verb catalogue
lists signatures rather than explaining each flag.

### Edit 4b — `PROMPT.md`:404 and its two mirrors — "Privacy & publication"

That section (`PROMPT.md:399-409`) names the user-authored fields that "may
contain local paths if written carelessly" and warns that append-only
history plus git make a published value permanent. This change opens a new
free-prose door into three columns the dump publishes, and §8.1's
write-time text rules are a text gate, not a local-path filter, so the list
gains the new surface in the landing that opens the door rather than three
pack positions later. The three tracked copies take the same edit on Edit
4's terms, the golden by regeneration.

Before (after `criteria-carry-their-commits` Edit 6b, which adds the
`epic_criteria.commits` item to the same list):

```
`epic_criteria.commits`'s `legacy:` text, DoD,
```

After:

```
`epic_criteria.commits`'s `legacy:` text, artifact-link notes, DoD,
```

### Edit 4c — `docs/v0-spec.md:4779` — §14's copy of the same list

The same surface joins the spec's copy of that inventory in the same
landing. Before (after `criteria-carry-their-commits` Edit 6c):

```
  commands, `epic_criteria.commits`'s `legacy:` text, DoD,
```

After:

```
  commands, `epic_criteria.commits`'s `legacy:` text,
  artifact-link notes, DoD,
```

### Edit 5 — the revision history

`docs/v0-spec.md:13` reads
`Status: **DRAFT, revision 3.141 — for owner review.**`. The applier bumps
it by **one** — 3.142 if this is the next amendment applied, otherwise the
next free number — and writes that same number in both places below.

Before (the running paragraph's tail, `docs/v0-spec.md:1763`; this anchor is
the whole Before and is unique in the file):

```
→ this revision.
```

After (the applier takes the **next free** revision number and writes it in
place of `3.142` here and at line 13):

```
→ the link door carries a note:
`artifacts.note`, `task_artifacts.note` and `epic_artifacts.note` were
specified columns no door could write and no reader could print, the only
fully unreachable columns in the schema. `link` gains an optional
`--note`, written to the link row always and to `artifacts.note` only when
that call creates the artifact row, and `show`'s forward artifact line
prints a non-empty note after the role. No column, constraint or schema
version changes (`link-carries-a-note`, §6.2, §14; task **#292**, epic
`schema-review`) (rev: next free) → this revision.
```

### Code obligations

Not part of the delta above and not authorized until ratification; recorded
so the implementing task does not re-derive them. No Go is written here.

- `internal/verb/artifacts.go:48-77` — `linkVerb()` gains a `--note`
  string flag beside `--role`, and its `Usage` line carries `[--note N]`,
  `PROMPT.md`'s house spelling, beside `--role R`. The
  flag is refused on the `link archive` and `link unarchive` arms by the
  two guards already standing there (`:63`, `:68`), whose messages name
  the flags that do not apply — `--note` joins those messages rather than
  gaining a third guard.
- `internal/verb/artifacts.go:200-230` — `linkArtifact` takes the note and
  passes it through. Its `--role` emptiness check at `:219` is **not** the
  model: a note has no vocabulary, and an empty note is lawful. The note
  is passed through `validateText("--note", note)`
  (`internal/verb/pipeline.go:554`, §8.1's write-time text rules) before
  the write, the way `paths set`'s own `--note` is
  (`internal/verb/dict.go:310`).
- `internal/verb/artifacts.go:249-274` — `insertLink` writes `note` into
  the `task_artifacts` insert at `:264` and the `epic_artifacts` insert at
  `:267`. Its returned `Event` detail (`:273`) is unchanged.
- `internal/verb/artifacts.go:375-421` — `ensureArtifact` takes the note
  and writes it in the `INSERT INTO artifacts` at `:406`. The `SELECT`
  branch at `:398-401` returns the existing id **unchanged**: an already
  registered artifact keeps its note.
- `internal/verb/tasks_show.go:49-51` — `artifactLineSQL` appends
  `' — ' || l.note` when `l.note <> ''`, after the role parenthesis. One
  expression serves `showTask` (`:101`), `showEpic` (`:185`) and `epic
  show`'s JSON section (`internal/verb/epics.go:333-334`); its doc comment
  at `:45-48` is updated to state the new shape.
- `internal/verb/artifacts.go` and `internal/verb/tasks.go` tests, plus
  `docs/v0-test-design.md` — one new case row covering the flag's four
  legs (link-table note written; `artifacts.note` written on creation and
  **not** on a second link to the same artifact; empty note prints no
  suffix; a non-empty note printed by `show` in text and `--json`). Its id
  is taken free at apply time, and §13's counters are recomputed by
  `scripts/check-test-design.py`, never hand-counted. A **fail-before**
  control is required: the case must fail on the pre-change tree.
- Gates to re-run: `make build`, `make vet`, `make test`, `make lint`,
  `make check-test-design`, `make check-doc-links`, `make test-e2e`;
  `make gates` is the superset a stage close needs. The dump's
  `note` columns stay `''` for every existing row, so no dump churn
  beyond what the run's own tracker writes.

**Pack coordination.** Item 4 of the same pack adds `story_artifacts` with
its own `note` column and a story arm on `link`. If both land in one bump,
that proposal's insert carries this flag's value by the same rule stated in
Edit 2; nothing in this proposal has to change for it, and this proposal
does not depend on that one landing.

## Status

Drafted 2026-09-07; size class **full** (this file is under the 16,384-byte
cap); review tier: FULL (schema object) — round held:
`docs/research/2026-09-16-r5-critic-round-outcome.md`.

Pack order: 3 of 8, applied after `criteria-carry-their-commits`; nothing
pack member 1 touches is quoted here, and Edits 4b and 4c quote the two
privacy lists as member 2 leaves them. It lands **before**
`link-and-show-take-a-story-reference`, which re-quotes the `link` signature
(`docs/v0-spec.md:2958`) and the `PROMPT.md:225` catalogue line as Edits 1
and 4 leave them — `--role R [--note]` and `--role R [--note N]`.

The ruling and `docs/research/2026-09-06-schema-items-1-3-9.md:241-255`
both size this item **light**. That sizing is superseded here by
`openspec/README.md`'s own rule — "a light proposal whose applying commit
touches code or tests was misclassed: redo it as full" — and the research
names the same trigger itself: the patch touches `show`'s output contract
in §6.2's verb table (Edit 3), which its closing sentence says "would make
it full". Drafted at the class the README's rule gives.

This change **rides no schema version**: `internal/schema/schema.go:28`
stays at 2 for this proposal's account. The pack's other schema-touching
proposals share the bump to 3 through one migration `T_2` coordinated by
the pack index; this one adds, drops and alters no column and therefore
neither needs nor blocks that migration, and can be applied before or after
it.

**ACCEPTED 2026-09-08; applied** (spec 3.151). Corrected by R5
on 2026-09-16 under that ratification. Corrected by round #397 on
2026-10-01 under the same ratification: the `Usage` obligation names the
`[--note N]` the usage line carries.

## Ratification

Owner ruling 2026-09-08, by meaning: ratified as drafted, in pack order. The change to show's output is within the ruling on item 3: a note column that stays must be readable somewhere.
