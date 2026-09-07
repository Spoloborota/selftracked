# Change: R13 watches the standalone task, and `create` can seat a home

Target: `docs/v0-spec.md` §7 (the R13 row), §5.8 (the `role='home'` DDL
comment, mirrored in `internal/schema/ddl.sql`), §6.2 (the `create` row)
and the revision history, plus `PROMPT.md` with its two mirrors and
`docs/migration-guide.md`. Applying it also touches
`internal/verify/rules_fs.go`, `internal/verb/tasks.go`, their tests and
`docs/v0-test-design.md` (see **Code obligations** and **Status**). No
schema change: `tasks.epic` and the whole link machinery exist today.

## Rationale

R13 is advisory and fires on **every** OPEN task: `role='home'` has never
once been written in this repository's tracked history, so the rule's
census is 33 advisories out of 33 OPEN tasks — 100% of `verify`'s
advisory output, against 89 link rows carrying every other role in the
closed vocabulary (`docs/research/2026-09-05-schema-column-usage.md:206-210`,
divergence 3; re-measured in `docs/research/2026-09-07-r13-home-role-options.md:83-103`;
counts as of dump `167271933b18`). Item 7 of the schema review named two
repairs — seed a home at `create`, or make R13 conditional
(`docs/research/2026-09-05-schema-column-usage.md:262-265`).

The options research works both against the data and finds neither
survives alone: nothing exists to seed *from*, no epic in this repository
carrying a home either, and the import path already rejected inheriting a
home from `tasks.epic` for that reason
(`docs/research/2026-09-07-r13-home-role-options.md:127-146`); an
epic-has-a-home condition would silence the rule for 20 of the 33
structurally rather than actionably, and an import-scoped condition is
contradicted by the flagged set's actual composition and would need a
marker column the schema does not carry
(`:148-169`). The option the data does support is the task's own epic
(`:189-205`): an epic-scoped task's narrative already has a container —
the epic's worklog, stories and artifact links, which is exactly where
this project's `grounding`/`evidence`/`origin-research` links go — and
the owner's item-4 ruling on **#292** (2026-09-07, recorded by meaning:
the story is this tracker's unit of execution, and an artifact attached
at that level is the norm, not a deviation) reads the same way. A
standalone task has no such container, and R13's concern is genuinely
live only there: the census drops 33 → 13, using a column that already
exists. Paired with it, an optional `create --home` closes the gap for
the one class the rule still watches, since a standalone task has no epic
to supply a home either
(`docs/research/2026-09-07-r13-home-role-options.md:209-222`).

The fork is **dissolved**, not open: the owner's ruling on #292
(2026-09-07, recorded by meaning) lists item 7 among the items *settled
by the data and needing no ruling*, and the sequencing ruling **#302**
(owner order, 2026-09-07, recorded by meaning) sends the verb-level fixes
for the settled items as their own proposals, landable before the
schema-version bump. This proposal rides **no** schema version:
`internal/schema/schema.go:28` stays at `Version = 2`, and it is
independent of the pack's shared migration `T_2` to version 3.

Why it is **full** and not light: the research sized item 7 as light, and
that sizing is corrected here — `openspec/README.md`'s rule is explicit
that a light proposal whose applying commit touches code or tests was
misclassed, and this one changes a rule predicate, a verb's flag domain
and their tests.

## Inline delta

Every `Before` block was checked **unique** in its file with `grep -F -c`
(1 hit each; Edit 2's block is 1 hit in each of the two files it covers,
which hold it byte-identically, and Edit 5's is 1 hit in each of three).

### Edit 1 — `docs/v0-spec.md:3057` — the R13 row in §7's rule table

Before:

```
| R13 | Advisory: OPEN tasks with no **live** `home` link
```

After:

```
| R13 | Advisory: **standalone** OPEN tasks with no **live** `home` link — a task whose `epic` is NULL (amendment `r13-watches-the-standalone-task`): an epic-scoped task's narrative already has a container, its epic's own worklog, stories and artifact links, and the rule fired on every OPEN task for the tracker's whole life without one ever acquiring a home, so the qualifier is what makes the finding actionable rather than universal; `create --home` seats one at the door for the class that stays in scope
```

### Edit 2 — the `role='home'` comment in `internal/schema/ddl.sql` and its §5.8 mirror in `docs/v0-spec.md`

The two files hold this comment byte-identically (today
`internal/schema/ddl.sql:198-199` and `docs/v0-spec.md:2345-2346`; the line
numbers shift by the table `stories-link-their-artifacts` inserts above
them, so the text is the anchor); both are edited.

Before (after `stories-link-their-artifacts` Edit 2, which appends the
story-artifact sentences to this comment and leaves the R13 clause reading
`tasks with no home, and reads task homes only`):

```
-- is unrecordable (the artifact must exist to be linked). R13 warns about OPEN
-- tasks with no home, and reads task homes only. A story's inputs and outputs
```

After:

```
-- is unrecordable (the artifact must exist to be linked). R13 warns about OPEN
-- tasks that carry no epic and no home, and reads task homes only; an
-- epic-scoped task's narrative lives in its epic's trail, and `create --home`
-- seats a home at the door. A story's inputs and outputs
```

### Edit 3 — `docs/v0-spec.md:2829` — the `create` row's signature

Before (after `tasks-carry-their-story` Edit 4, which adds `[--story SID]`
to this signature):

```
`create --title T [--status OPEN\|IN-REVIEW\|NEEDS-TRIAGE (default NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label] [--json]`
```

After:

```
`create --title T [--status OPEN\|IN-REVIEW\|NEEDS-TRIAGE (default NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label] [--home CLASS[@SCOPE]:RELPATH] [--json]`
```

### Edit 4 — `docs/v0-spec.md:2829` — the `create` row's notes

Before (after `tasks-carry-their-story` Edit 4b, which appends its `--story`
sentence at this cell's end; the span below is that sentence's tail with the
cell terminator, unique in the file):

```
the pair is stored as `(epic, story)` against `stories(epic, id)`. |
```

After:

```
the pair is stored as `(epic, story)` against `stories(epic, id)`. **`--home` seats the new task's `home` link in the same transaction** (amendment `r13-watches-the-standalone-task`): the value is an artifact reference in §4's `CLASS[@SCOPE]:RELPATH` form and the flag is exactly `link <new id> <ref> --role home` run inside `create`'s own write — the same door, the same existence check, the same refusals in the same order, so an unregistered class, a dangling non-ephemeral path or a glyph the projection escapes refuses the **whole** `create` and no task row lands. It is optional and changes nothing for a caller who omits it. The transaction writes both events, the `create` row and the `link` row, so the trail is the one the two-step door already produces. It exists for the class R13 still watches — a task with no epic, which by definition has no epic trail to carry its narrative. |
```

### Edit 5 — `PROMPT.md:206-207` and its two mirrors — the `create` line

`PROMPT.md`, `internal/scaffold/templates/PROMPT.md` and
`internal/scaffold/testdata/golden/PROMPT.md` are byte-identical (`diff`
is empty at drafting); all three carry the same edit — the golden by
regeneration (`go test ./internal/scaffold -update-golden`,
`internal/scaffold/scaffold_test.go:22`), never by hand — or the scaffold
golden test fails.

Before (after `tasks-carry-their-story` Edit 8(b), which adds `[--story
SID]` and its sentence to this bullet):

```
  - `create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE (default
    NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label]` —
    `--story` attributes the task to a story of its epic and needs that
    epic; write the attribution here, never as `S<n>` in the title or note
```

After:

```
  - `create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE (default
    NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label]
    [--home CLASS[@SCOPE]:RELPATH]` — `--story` attributes the task to a
    story of its epic and needs that epic; write the attribution here,
    never as `S<n>` in the title or note. `--home` links the new task to
    an existing artifact with role `home` in the same write, refusing the
    whole `create` on any refusal `link` would raise. R13 asks for a home
    only on a task with **no** epic; an epic-scoped task's narrative lives
    in its epic's trail.
```

### Edit 6 — `docs/migration-guide.md:440-442` — the multi-subproject paragraph

The paragraph's first half is unaffected: scoped dictionary rows, slug
prefixes and terminal records for a dormant subproject are untouched by
this change. Its R13 sentence becomes false as written — imported backlog
rows homed to a subproject epic are no longer flagged — so it is edited
to say what R13 now covers on that route.

Before:

```
backlog rows reference their prose homes as text, which `verify` surfaces
as R13 advisories; `link <id> class@scope:relpath --role home` retires
them row by row.
```

After:

```
backlog rows reference their prose homes as text, which `verify` surfaces
as R13 advisories for the imported rows that carry **no** epic — a row
homed to a subproject epic is not flagged, its narrative living in that
epic's trail; `link <id> class@scope:relpath --role home` retires the
flagged ones row by row.
```

### Edit 7 — `docs/v0-spec.md:13` and `:1721` — the revision history

The status line reads `Status: **DRAFT, revision 3.141 — for owner
review.**` and the running paragraph ends `epic \`stabilization\`) (rev
3.141) → this revision.` The applier takes the **next free** revision
number rather than the literal below — this pack lands several
proposals — and writes the same number in both places.

Before (the paragraph's tail; this anchor is the whole Before and is unique
in the file, whatever revision the previously applied pack member left in
front of it):

```
→ this revision.
```

After (the applier takes the **next free** revision number and writes it in
place of `3.142` here and at line 13):

```
→ R13 watches the standalone task: the
rule fired on every OPEN task for the tracker's whole life, no task ever
acquiring a `home` link, so 100% of `verify`'s advisory output said the
same unactionable thing. R13 now asks only of a task with no epic, an
epic-scoped task's narrative living in its epic's own trail, and `create`
gains an optional `--home` that seats the link in the same transaction
for the class the rule still watches
(`r13-watches-the-standalone-task`, §5.8, §6.2, §7; task **#292**, epic
`schema-review`) (rev 3.142) → this revision.
```

### Edit 8 — `docs/v0-test-design.md` — amended rows and new cases

Existing rows whose fixture becomes wrong under the narrowed predicate
are amended in place, each gaining the qualifier that its OPEN task
carries **no epic**, and nothing else: `TC-TASK-199` and `TC-TASK-200`
(`:2473-2474`), `TC-ALINK-19` and `TC-ALINK-20` (`:2672-2673`),
`TC-ART-12` (`:2599`), `TC-DIM-26` (`:3822`), `TC-DIM-36` and
`TC-DIM-37` (`:3832-3833`). The rows that merely enumerate R13 among the
rules (`TC-OBS-45`, `-50`, `-52`, `-81`, `TC-PAIR-56`, `TC-DIM-29`,
`TC-DIM-35`) are unaffected and stay verbatim.

New rows, one per case (§1's rule), appended to their section's last row;
ids are the **next free** ones at apply time, not the literals here (the
maxima at drafting are `TC-TASK-205` and `TC-ALINK-23`):

1. §3.5 — an OPEN task **with** an epic and no `home` link at all →
   `verify` → R13 silent; detaching it (`edit --detach`) makes R13 report
   it. The pair is the whole predicate change and must fail on the
   pre-fix tree.
2. §3.5 — `create --title T --home <class:relpath>` naming a registered
   class and an existing file → one task, one live `home` link, both a
   `create` and a `link` event; R13 green on it.
3. §3.5 — `create --title T --home <ref>` whose reference refuses (an
   unregistered class) → the refusal `link` raises, in `link`'s own §6.1
   code, and **no** task row lands: the transaction is one.
4. §4.2 — `create --home` and a subsequent `link … --role home` on the
   same pair → the existing-link refusal, the two doors sharing
   `insertLink`'s order of refusals.

§13's traceability block then changes by exactly these **deltas** —
document revision line and every `As of revision N` +1 with the apply
date, total cases +4, `contract` +4, the `TC-TASK` prefix row +3 and
`TC-ALINK` +1, every other prefix and category unchanged. Every figure is
recomputed by `scripts/check-test-design.py` (`make check-test-design`),
**never** by hand. That document's own convention also requires a
revision-history paragraph for the new revision.

### Code obligations

Recorded so the implementation task does not re-derive them; **not**
authorized until ratification, and no Go is written here.

- `internal/verify/rules_fs.go:579-591` — `r13`'s query gains
  `AND t.epic IS NULL` to its `WHERE` clause; the doc comment above it
  gains the qualifier and this amendment's name beside
  `r13-counts-live-homes`. The message text becomes one that names the
  narrowed subject (a standalone OPEN task with no home) rather than
  every OPEN task. The rule's placement is unchanged: advisory, outside
  the fast set, filesystem-bound exactly as today.
- `internal/verb/tasks.go` — `create`'s flag set gains `--home`, parsed
  as an artifact reference through the same `artifactRef` +
  `refuseArtifactGlyphs` path `linkArtifact` uses
  (`internal/verb/artifacts.go:200-222`), and the create transaction
  calls `insertLink(ctx, tx, ref.Ref{Kind: ref.Task, Task: <new id>},
  art, "home")` (`internal/verb/artifacts.go:249-295`) after the task
  INSERT, appending its returned `link` event to the `create` event. The
  refusals stay `insertLink`'s own, in its own order; nothing is
  re-implemented. The flag is absent-by-default and no other verb
  changes.
- `create`'s usage string — the §6.2 row is its normative source, so the
  printed usage carries `[--home CLASS[@SCOPE]:RELPATH]` too.
- Tests: unit coverage beside the existing `create` and `r13` cases, plus
  e2e `.txtar` fixtures under `test/e2e/testdata/` named for their lead
  case ids. Each new case must **fail** on the pre-fix tree — a test
  green before the change pins nothing — and the amended R13 fixtures
  must be re-run to confirm they now exercise the standalone path.
- Gates to re-run after applying: `make build`, `make vet`, `make test`,
  `make lint`, `make check-test-design`, `make check-doc-links`,
  `make test-e2e`; `make gates` is the superset a stage close needs.
  `selftracked verify` on this repository is expected to drop from every
  OPEN task (32 advisories as of dump 065c594404d1) to the 13 standalone
  ones.

## Status

Drafted 2026-09-07; size class **full** (under the 16,384-byte
cap); review tier: FULL (schema object) — the critic round is postponed
until the next critic-ledger plugin release (#277).

Pack order: 7 of 8, applied after
`link-and-show-take-a-story-reference`. Edits 3,
4 and 5 quote their Before as `tasks-carry-their-story` (order 1) leaves it;
Edit 2 as `stories-link-their-artifacts` (order 5) leaves the `role='home'`
comment, that proposal deliberately leaving R13's predicate untouched so
this edit is the single place it narrows.

The item's ruling calls it a verb-level fix needing no schema change, and
the options research sized it **light**; that sizing is corrected here
because `openspec/README.md`'s rule is explicit — a light proposal whose
applying commit touches code or tests was misclassed, and this one
touches `internal/verify/rules_fs.go`, `internal/verb/tasks.go` and their
tests. The proposal rides **no** schema version — it is landable before
the bump, per #302 — and `internal/schema/schema.go:28` stays at
`Version = 2`; the pack's schema-touching proposals ride the bump to 3
through the shared migration `T_2`, coordinated by the pack index, and
this one is independent of it.

Not yet ratified.

## Ratification

Pending the owner's ruling on the pack.
