# R13 versus the `home` role: options for a rule that fires on every OPEN task

Date: 2026-09-07. Filed on schema-review item 7 of
`docs/research/2026-09-05-schema-column-usage.md:262-265` ("(S) Fix R13 or
the `home` role, one of the two. Either seed a home role at `create`, or
make R13 conditional. Evidence: divergence 3 — 100% advisory noise. This is
a rule/verb change, no column changes"), which the owner's ruling on task
**#292** (2026-09-07, `epic schema-review`) lists among "items 2, 7, 10 …
settled by the data and need no ruling," and which task **#302**'s work
plan assigns as one of the "verb-level fixes for the settled items …
landable before the bump."

Counts below are as of dump `167271933b18` (`git log -1 --format=%H --
.selftracked/dump.sql`, which equals HEAD at drafting). Method: read-only —
`selftracked verify`/`show` (read verbs only), `grep`/`python3` over the
tracked dump file, and `git log`/`grep` over the repository. No `sqlite3`,
no write verb, no `criteria check`/`state` was run.

## 1. The question

R13 (`docs/v0-spec.md:3057`; `internal/verify/rules_fs.go:579-591`) is
advisory: "OPEN tasks with no **live** `home` link." Divergence 3 of the
2026-09-05 usage research found that `role='home'` has never once been
written in this repository's whole tracked history, so R13 warns on every
single OPEN task — 100% of the advisory census. Two repairs were named:
(a) seed a `home` link at `create`, or (b) make R13 conditional so it does
not fire unconditionally on every OPEN task. This document works the fork
against the data, the code and the two related amendments, so it dissolves
or arrives at the owner with worked options.

## 2. Context and history

**R13's stated intent.** The schema comment that is this project's
authoritative spec text for §5.8 says: "`role='home'`: a task/epic's
narrative home(s); several legal; a dangling home is unrecordable (the
artifact must exist to be linked). R13 warns about OPEN tasks with no
home" (`docs/v0-spec.md:2344-2346`). This is general — no exemption for
imported rows, no coupling to the task's epic — and it is the *entire*
prose the spec carries for the concept; §5.8 has no narrative section
beyond the DDL comment block, because this project's spec embeds its schema
as commented DDL rather than restating it in prose elsewhere.

**The one amendment R13 has already had** (`r13-counts-live-homes`,
`openspec/changes/r13-counts-live-homes/proposal.md`, applied 2026-07-25,
spec rev 3.25 → 3.26) narrowed the query to *live* homes only — an archived
home no longer satisfies it, closing a state where an OPEN task's only
home pointed at a deleted file with no signal anywhere
(`docs/research/2026-07-25-terminal-epic-and-archived-home-semantics.md`,
option A2). That amendment is orthogonal to today's question: it decided
what counts as a home once one exists; it says nothing about how a home
gets attached in the first place, and this repository holds no archived
artifacts, so it has never affected this repository's own census
(`openspec/changes/r13-counts-live-homes/proposal.md:44-48`).

**The mechanism already exists and is already used — for every role but
`home`.** `link <id|epic:SLUG> <class[@scope]:relpath> --role home`
(`docs/v0-spec.md:2838`, `internal/verb/artifacts.go:200-249`) has worked
since the artifact-links door landed; a JSON-corpus `import` can also carry
`artifacts[].role` including `"home"` since amendment
`corpus-tasks-carry-links-and-artifacts` (`docs/v0-spec.md:1493-1517`,
applied after a rehearsal import produced "17 R13 advisories… because the
corpus format had no field on a task row for … a task-to-artifact link");
that amendment explicitly rejected "a minimal `epic`/`story` 'home' field
on tasks… because it does not address the defect — R13 never reads
`tasks.epic`, a field that already exists and clears nothing"
(`docs/v0-spec.md:1517-1519`) — i.e. the project already considered and
rejected inheriting a home from the epic relationship once, in the import
path specifically.

**The migration guide's own use of R13** (`docs/migration-guide.md:435-441`)
names the identical general mechanism for a different moment: "Imported
backlog rows reference their prose homes as text, which `verify` surfaces
as R13 advisories; `link <id> class@scope:relpath --role home` retires
them row by row." This is not a separate, import-scoped rule — it is the
same R13, applied to the specific case of a freshly imported backlog whose
rows carry no artifact links yet, with the expectation that an adopter
retires the advisories over time as they attach real documentation.

## 3. Measurements

All read-only, this dump (`167271933b18`):

- `selftracked verify` (full): **0 violations, 33 advisories — all 33 are
  R13** (`grep -c '^warn R13'` on the verify output equals the reported
  advisory count exactly).
- **33 of 33 OPEN tasks** carry no live `home` link
  (`grep "'OPEN', "` against the `tasks` INSERT rows in the dump: 33 rows;
  the R13 ids match this set exactly).
- **`role='home'` has zero rows anywhere**: 0 of 60 `task_artifacts` rows,
  0 of 29 `epic_artifacts` rows (89 link rows total, none `home`). The
  roles that *are* used: `task_artifacts` — 37 `evidence`, 14
  `origin-research`, 8 `grounding`, 1 `output`; `epic_artifacts` — 19
  `evidence`, 5 `grounding`, 3 `origin-research`, 2 `adr`. Every other role
  in the closed vocabulary is exercised; `home` alone is not, across the
  project's entire life (302 tasks created since 2026-07-18, per
  `docs/research/2026-09-05-schema-column-usage.md:3` and the `schema-review`
  epic's own goal text).
- **Epic membership of the 33 flagged tasks**: 20 belong to an epic (3
  `plugin-implementation`, 6 `prior-alignment`, 10 `process-review`, 1
  `schema-review`), 13 carry `epic IS NULL` (standalone). No epic in this
  repository has a `home` link either (confirmed above — 0 of 29
  `epic_artifacts` rows are `home`), so an epic-inherits-home scheme would
  have nothing to inherit from today.
- No column or event marks a task as import-derived versus organically
  `create`d; the only signal that could distinguish them is the `events`
  table's `import` rows by entity, which this document did not need to
  walk further once §4's options below made the distinction moot (see
  Option b2).

## 4. The adopter-side case (migration guide)

`docs/migration-guide.md:435-441` states R13's use for a freshly imported
backlog explicitly and treats the resulting advisories as *expected and
self-clearing*: "Imported backlog rows reference their prose homes as
text, which `verify` surfaces as R13 advisories; `link … --role home`
retires them row by row. Both are safely deferred until after the import
lands." Read against this repository's own measurement, the guide's
description is exactly what is observed here — except the "retires them
row by row" half has not happened even once, on either side of the import
boundary, in two months of active work. That is the actual defect divergence
3 names: not that R13 fires on import day, but that nothing in the
project's practice ever clears it afterward, for imported or organic tasks
alike.

## 5. Options, with consequences

**(a1) `create` auto-links a home** (e.g. to the epic's own home, or to
some default artifact). **Ruled out by data**: no epic in this repository
has a home link to inherit (§3), and no other default artifact exists in
the schema or spec for `create` to fall back on. The import path already
considered and rejected the adjacent idea — inheriting from `tasks.epic`
directly — for the same reason: "it does not address the defect… a field
that already exists and clears nothing" (`docs/v0-spec.md:1517-1519`).
Building a fallback (e.g. a per-epic "default home" convention) is new,
unspecified scope well beyond a "rule/verb change, no column changes."

**(a2) `create --home CLASS[@SCOPE]:RELPATH` (optional flag), R13
unchanged.** Cost: one flag, wired through the existing `insertLink`
(`internal/verb/artifacts.go:249-295`) inside `create`'s transaction — a
light, no-schema-change addition matching item 7's stated size. Consequence
measured against this repository's own history: the two-step door
(`create` then `link … --role home`) has existed the whole time and has
been used **zero times** for `home` while being used 60+29 times for every
other role. An optional one-step door does not change the incentive that
produced zero adoption; it would leave the census at 33/33 unless paired
with a scope change (below).

**(b1) R13 fires only for tasks in an epic that itself has a home link.**
**Ruled out by data**: 0 of 29 `epic_artifacts` rows are `home`, so this
would silence R13 for every epic-scoped task in this repository today
(20 of 33), permanently, since nothing else nudges an epic to acquire a
home either — trading 100% noise for a rule that goes structurally silent
rather than actionable. It also requires a new join (`epics` →
`epic_artifacts`) with no basis in R13's stated intent, which is about the
*task's* narrative, not the epic's.

**(b2) R13 fires only on tasks created by `import`, or carrying an
import marker.** This matches the migration guide's stated scenario
exactly, but two things rule it out as the fix: first, no column or event
distinguishes an imported task from an organically `create`d one today —
building that marker is new schema/verb surface, not the "rule/verb
change, no column changes" item 7 describes; second, and more directly,
the data does not support it — the 33 flagged tasks are a mix (the highest
ids, e.g. #294-#302, are organically created during 2026-09 session work,
not imported), and narrowing R13 to imports-only would leave every
organically created standalone task free to go without a home forever,
which contradicts §5.8's own general wording ("a task's narrative
home(s)," no import qualifier) and the project's stated preference for
"the most general contract over one shaped by a single pilot" scenario.

**(b3) Retire R13; replace the migration guide's route with another
mechanism.** Not "settled" in scope — it requires designing and specifying
a replacement for the one thing the migration guide currently leans on,
which is more surface than item 7's own framing ("a rule/verb change") and
strictly more than either named option.

**(b4) R13 unchanged; fold the advisory into one summary line in full
`verify`, the way `--fast --quiet` already does** (`docs/v0-spec.md:2977-2978`,
the amendment that made the pre-commit path print `verify: advisory R10,
R13 (run 'selftracked verify' for detail)` instead of the full list).
Cheapest option, and it is a real readability fix for the *report*, but it
answers neither half of item 7's question ("fix R13 or the home role") —
it neither seeds nor conditions the rule, it only manages the report's
line count. Considered and set aside as a report-layer patch that does not
address the underlying invariant, not a contender for the fix itself
(it could still be applied later, independently, as a UX nicety — it is
not exclusive with anything below).

**(b5) — new option surfaced by the data — R13 fires only for OPEN tasks
with no epic** (`t.epic IS NULL` added to the existing `WHERE` clause,
`internal/verify/rules_fs.go:581-585`). Grounds: this repository's own
practice, and the owner's 2026-09-07 ruling on schema-review item 4
(`.selftracked/dump.sql:694`, "the story is this tracker's unit of
execution… an artifact attached to a story is the norm, not a deviation"),
treat an epic-scoped task's narrative as already reachable through its
epic — the epic's own `worklog`/`stories`/`epic_artifacts` trail, which is
exactly why `grounding`/`evidence`/`origin-research` links are used
copiously at both task and epic level while `home` is not: this project's
actual documentation habit attaches evidentiary links to the entity, not a
separate "home" pointer, and an epic-scoped task already has its narrative
container. A standalone task (`epic IS NULL`) has no such container — R13's
concern is genuinely live only there. Measured effect on today's census:
33 → 13 (61% drop, using only `tasks.epic`, a column that already exists;
no schema change). Cost: one spec-row edit + one SQL clause + tests,
matching `r13-counts-live-homes`'s own precedent in size and shape.

## 6. Recommendation

Adopt **(b5) together with (a2)**, not either alone:

- **(b5)** is the structural fix: it retargets R13 at the class of task
  that actually lacks a narrative container — a standalone task with no
  epic — instead of firing on every OPEN task regardless of whether its
  narrative already lives in its epic's own trail. It is grounded in this
  repository's own measured practice (§3, §5), needs no schema change, and
  is the same size and shape as the rule's one prior amendment.
- **(a2)** closes the remaining gap for the class (a1) could not reach and
  (b5) narrows to: since a standalone task by definition has no epic to
  supply a home either, giving `create` an optional `--home` flag lets the
  same command that surfaces the need also satisfy it, for the one case
  R13 still watches. It costs one flag reusing existing link logic and
  changes no default behavior for anyone who does not pass it.
- **(a1) and (b1)** are ruled out outright by the data: neither has
  anything to inherit from (no epic, anywhere in this repository, carries
  a home link).
- **(b2)** is rejected because the data contradicts its premise (the
  flagged set is not import-specific) and it would need new schema/verb
  surface beyond item 7's stated size.
- **(b3)** is out of scope for a "settled" item.
- **(b4)** is an orthogonal, optional report-readability nicety, not a fix
  to either side of the question, and can be layered on independently if
  the owner wants it — it should not be the closing move on item 7.

Numerically: b5 alone drops the census from 33/33 (100%) to 13/33 (39%,
all standalone); pairing it with a2 does not change today's count (the
existing 13 standalone tasks still need a manual `link` or a future
`create --home` — R13 is advisory and never blocks anything, exactly as
the migration guide already describes) but stops the count from growing on
every new standalone task the same way it has for two months.

## 7. Verdict: dissolved

The fork **dissolves**. It does not reach the owner as an open
value-trade-off, for two independent reasons: (1) the owner's own ruling
on task #292 (2026-09-07) already classified item 7 as "settled by the
data and need[ing] no ruling," delegating the choice between the two named
repairs to implementation judgment rather than reserving it as a
product/value decision; and (2) working the data through both named
options shows neither survives alone — (a) has nothing to seed from, (b)'s
naive form (b1) goes silent and its import-scoped form (b2) is contradicted
by the actual composition of the flagged set — while a third option
(b5), built from a column the schema already carries and consistent with
an adjacent ruling the owner has already made (item 4, schema-review S2),
resolves the substance of both named options at once: it *makes R13
conditional* on the one axis the data supports, and it *makes seeding
practical* by narrowing the seeding need to the one class of task that
actually requires it. The next step is an `openspec/changes/` proposal
(light class, per item 7's own framing) implementing b5 + a2, not a return
trip to the owner.
