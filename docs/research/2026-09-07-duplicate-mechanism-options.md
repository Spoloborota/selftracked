# One duplicate mechanism for tasks: options research

Date: 2026-09-07. Filed on the owner's ruling on item 6 of
`docs/research/2026-09-05-schema-column-usage.md` §4 (task **#292**, epic
`schema-review`): "duplicates are needed; the question is not keep-or-drop
but which single mechanism is the most convenient for a prose-driven
tracker and which constraints it carries." Deliverable per task **#293**.

Counts below are as of dump `db3982d0a290` (SHA-256 first 12 hex of the
committed `.selftracked/dump.sql`, HEAD `bae7a70`). Method: read-only —
`grep`/`python3` over the tracked dump file; no `sqlite3`, no write verb, no
`selftracked` verb was run.

## 1. The current design

The spec does not describe three independent surfaces that happen to touch
duplication — it already specifies **one write door**. What divergence 2 of
the 2026-09-05 source document calls a "dead triangle" is, mechanically, a
single atomic transaction with several downstream readers.

**Schema** (`internal/schema/ddl.sql:74-115`, mirrored
`docs/v0-spec.md:2180-2236`): `tasks.status` includes `'DUPLICATE'` (`:79`);
`tasks.dup_of INTEGER REFERENCES tasks(id)` (`:83`) with CHECKs
`(status='DUPLICATE')=(dup_of IS NOT NULL)` (`:86`, the two can never
disagree at the row level) and `dup_of IS NULL OR dup_of<>id` (`:88`, no
self-reference); the comment at `:91-92` states the no-chain rule is
enforced at the verb door and re-checked by R7, since a CHECK cannot see
other rows. `task_links.type` includes `'duplicates'`, and the table
comment (`:102-103`) states in DDL prose: *"the 'duplicates' type is
written ONLY by `set-status --dup-of` and removed ONLY by `reopen` — `rel`
does not offer it."* This is enforced, not just documented: `rel add`/`rel
rm` refuse the type outright (`internal/verb/relations.go:71-77`,
`refuse("usage", "rel has no duplicates type; set-status --dup-of is its
single writer")` / `"...reopen is its single remover"`).

**The one writer** (`internal/verb/tasks.go:929-1022,1168-1201,1203-1245`):
`set-status <id> DUPLICATE --dup-of <id>` validates the canonical (must
exist, must not itself be DUPLICATE, must not already be someone's
canonical — chain/cycle refused before any write, `:1203-1245`), then in
**one transaction** (`:989-1022`) updates `tasks.dup_of` and calls
`writeDuplicatesLink` (`:1168-1201`), which deletes any prior `duplicates`
edge from that task and inserts the new one — the column and the link can
never observably disagree, and a re-affirmation with a different
`--dup-of` replaces the edge rather than leaving two (task #93, amendment
`duplicate-reaffirm-replaces-the-edge`, `docs/v0-spec.md:306-309`). **This
is one command, not three.** `--dup-of` must name the OLDER task
(amendment `duplicate-points-backward`, `docs/v0-spec.md:357-362,2833`)
because the dump serializes `tasks` in id order and a forward FK would not
reload.

**The one remover**: `reopen <id> --why TEXT` alone deletes a `duplicates`
edge and clears `dup_of`, back to `OPEN` (`internal/verb/tasks.go:1319-
1331`; `internal/schema/ddl.sql:102-103`).

**R7** (`internal/rules/rules.go:123-156`) is a three-clause structural
check: (a) every non-null `dup_of` has a matching link, (b) every link has
a matching `dup_of`, (c) no `dup_of` target is itself DUPLICATE. The verb
door already keeps (a)/(b)/(c) true by construction, so R7 is — like
R5/R6/R8/R12 elsewhere in this schema — the compensating control for a
raw-SQL writer bypassing the verb layer, not a rule with independent
write-side work to do.

**Downstream readers, all already wired**: `v_ready`
(`internal/schema/ddl.sql:319-325`) excludes DUPLICATE tasks automatically
(`status='OPEN'` only) and treats a DUPLICATE `depends` target as resolved,
same as DONE/WONT-DO (`:322-324`); `v_backlog` (`:326-328`) still lists
DUPLICATE tasks (only `LABEL` is hidden); `show` prints the canonical on a
DUPLICATE task, text and `--json` (amendment
`show-surfaces-what-the-row-stores`, `docs/v0-spec.md:492-509`); `rel tree`
renders the relationship by reading the `duplicates` link
(`docs/v0-spec.md:495`); R12 already includes DUPLICATE among the terminal
statuses its events cross-check audits (`docs/v0-spec.md:3056`); `import`
has its own corpus rule — `dup_of` must resolve against an already-present
task id, never a same-batch position (amendment
`import-tasks-refuse-a-repeat-corpus`, `docs/v0-spec.md:1370-1402`), and a
DUPLICATE row with a missing or already-DUPLICATE target is refused before
insert (`internal/verb/import_insert.go:1114-1147`).

**Conclusion**: the "triangle" is already the single-door shape Option B
below would build. The gap §2 shows is not that the mechanism needs three
calls — it is that nothing in the *contract* an agent reads tells it the
door exists for this purpose.

## 2. The real data

293 `tasks` rows total. Status: DONE 249, OPEN 27, WONT-DO 16,
NEEDS-TRIAGE 1, IN-REVIEW 0, LABEL 0, **DUPLICATE 0**. `dup_of` is NULL on
all 293 rows; zero `task_links` rows carry `type='duplicates'` (only the
DDL comment string matches that grep, no data row does). This matches
divergence 2 of `docs/research/2026-09-05-schema-column-usage.md:204-206`
exactly, +16 tasks later and still exactly zero.

**Prose that plays the same role.** Grepping all 293 rows for
duplication-shaped language (`duplicate`, `subsum`, `fold`, `merg`,
`supersed`, `absorb`) mostly surfaces tasks **about** the mechanism itself
or unrelated code/prose ("merge" in a git sense) — not one task recording
that it duplicates another (anonymised: `#8`, `#30`, `#93`, `#113`, `#130`,
`#151`, `#152`, `#241`, `#251`). A small remainder is genuine
task-duplicates-task, and it does not share one shape:
- `#273` (WONT-DO): *"Subsumed by #274..."* — `#274` is still OPEN. This is
  the shape the source document's §2 already names (98 prose `#NNN`
  references with no mirroring `task_links` row, "a typical note reads
  'subsumed by #NNN...'", `2026-09-05-schema-column-usage.md:189-190`).
- `#29` (DONE): *"Superseded by #108: amendment json-success-shapes-are-
  stated..."* — `#108` is DONE, and NEWER (id 108 > 29). This is "later
  work met this task's goal," not "two reports of the same request" —
  semantically closer to the schema's own `supersedes` link type
  (`internal/schema/ddl.sql:107`) than to `duplicates`, and it violates the
  OLDER-canonical direction bound outright if forced into `dup_of`.
- `#280` (OPEN): *"Subsumes the method of #276"* — `#276` also still OPEN;
  neither task is closed.

At most 2-3 clean instances in 293 tasks, split across two distinct
semantic relations the schema already keeps apart (duplicate vs.
superseded), against zero uses of the dedicated door.

**The contract.** `PROMPT.md`/`internal/scaffold/templates/PROMPT.md`
(byte-identical here) document the mechanics correctly — `:212`:
`set-status <id> <STATUS> [--note N] [--dup-of <id>]`; `:267-268`:
`DUPLICATE` requires `--dup-of` naming the OLDER canonical. **Nothing tells
an agent WHEN to use it** — no line says "if this task's request is
already covered by another, close it DUPLICATE, do not describe it in
prose." `.claude/skills/selftracked/SKILL.md` has zero mentions of
`dup`/`duplicate`. This is the identical shape to the ruling the owner
made the same day on item 5 (`depends`/`supersedes`: 0 real edges against
98 prose `#NNN` references): *"the zero use...is read as an instruction
defect, not a dead capability — the working contract...names `rel add` in
one line and never says when a dependency is a depends edge rather than
...prose"* (task **#292** note, dump `db3982d0a290`).

## 3. Options, with concrete consequences

**A. Keep the mechanism, add the instruction.** No schema/verb/rule
change. `PROMPT.md`'s `DUPLICATE` line and the scaffold template gain one
instruction sentence: when a task's request is already covered by
another, close it `set-status <id> DUPLICATE --dup-of <older-id>` instead
of `WONT-DO`/`DONE` with prose naming the other task; the reason still
travels through the existing `--note` (already required on every
DUPLICATE close reached from IN-REVIEW —
`internal/verb/tasks.go:1145-1166`, `internal/schema/ddl.sql:2437-2438`).
Nothing to migrate: R7/`show`/`rel tree`/`v_ready` are already correct
(§1). Cost: a few lines in `PROMPT.md` and its scaffold mirror, optionally
one line in `.claude/skills/selftracked/SKILL.md`.

**B. One door, formalized.** Not a different mechanism from A — the code
already runs a single transaction (§1); this restates the DDL comment more
plainly as "one door" rather than the current "created by `rel`... written
ONLY by..." phrasing. A prose clarity edit inside the spec, not a behavior
change; if pursued it folds into A's edit rather than standing alone.

**C. Column only — drop the `duplicates` link type and R7's link
clauses.** Changes: `internal/schema/ddl.sql` (`task_links.type` CHECK
loses `'duplicates'`, `schema_version` bump), `writeDuplicatesLink`
deleted, `relDuplicates`'s two refusal branches become dead code,
R7 narrows to its no-chain clause only, and `rel tree` loses its only
reader for the relation (`show` would need to become sole renderer, or
`rel tree` gains a new `dup_of` read path). Migration: 0 rows to touch.
Benefit over A: removes one CHECK member and ~15 lines of link-write code
from a mechanism that produces no disagreement to detect today. Cost: a
schema-version bump and a `rel tree` rewrite for zero measured demand.

**D. Link only — drop `dup_of`, keep `DUPLICATE` status and the link as
sole carrier.** Changes: drop the column and its three CHECKs
(`schema_version` bump); `setStatus`/`show`'s canonical lookup
(`docs/v0-spec.md:492-509`) move to a `task_links` join; R7 reshapes to
"every DUPLICATE task has exactly one `duplicates` edge and vice versa."
Migration: 0 rows. Cost: strictly more expensive queries for no behavior
change (the CHECK already guarantees column and status agree 1:1), and it
reopens the dump-direction problem the column design solved — a
`task_links` row is inserted after all `tasks` rows regardless of
direction, so D needs its own new direction rule or drops the existing
one. Not recommended.

**E. (surfaced by the code, not requested) Retire R7 down to nothing.**
Not recommended: R7 is functionally identical in purpose to R5/R6/R8/R12,
each of which exists to catch a raw-SQL writer bypassing a verb layer that
already keeps the invariant true by construction. Singling out R7 for
retirement while its siblings stay would be an unstated departure from
that pattern, and §2's data shows no R7 misfire or maintenance cost to
justify one.

## 4. Constraints, evaluated per option

- **Canonical must exist, not be DUPLICATE (no chains).** Enforced today at
  the verb door in both directions (`internal/verb/tasks.go:1203-1245`) and
  re-checked by R7(c). Unchanged by A/B/C; D keeps the same predicate over
  `task_links` instead of `tasks.dup_of`.
- **Same-epic or cross-epic.** Unconstrained by `dup_of`/`duplicates` today
  (`tasks.epic` is independent, `internal/schema/ddl.sql:76-90`); no option
  changes this.
- **Canonical later closed or deleted.** Tasks are never deleted (no
  DELETE trigger on entity tables, `internal/schema/ddl.sql:234-237`).
  "Closed": nothing re-derives or re-checks a duplicate's `dup_of` when its
  canonical independently closes, under any option — true today already.
- **Leaves `v_ready`/sprint views.** Already true (`v_ready` selects
  `status='OPEN'` only); `v_backlog` keeps a DUPLICATE task visible as
  history, under every option.
- **`show` on either side.** Today only the duplicate's own `show` prints
  its canonical; nothing on the canonical's `show` lists who points at it.
  That gap is unchanged by any option here — out of scope.
- **Prose note still required.** Yes, unconditionally, under every option:
  `requireClosingNote` (`internal/verb/tasks.go:1145-1166`) and the schema
  CHECK (`internal/schema/ddl.sql:87`) demand a non-empty `status_note` on
  every DUPLICATE close reached via the matrix. The structured pointer and
  the prose reason are not alternatives — the mechanism already keeps
  both.
- **Event log.** `set-status` always appends a `set-status` events row
  carrying the note (`internal/verb/tasks.go:1010`); no option adds a
  distinct `duplicate`-named event — R12 already reads the generic row.
- **Dump determinism.** The OLDER-canonical bound exists so the id-ordered
  dump reloads (`docs/v0-spec.md:357-362`) — a property of the column,
  unaffected by A/B/C; D would need to re-derive or drop it (§3).
- **Migrating historical prose.** Recommended: do not parse it. §2 found
  at most 2-3 clean instances, split across two semantic relations, one of
  which (`#29`→`#108`) violates the direction bound if force-fit. The
  project's own precedent, same session, answers the identical question
  for `depends`/`supersedes` the same way: "the 98 prose references stay
  as they are" (item 5 ruling).

## 5. Comparison with GitHub Issues, Jira, Linear

From training knowledge; not independently re-verified this pass —
**unverified** as current-documentation detail, though the general pattern
is stable and long-standing in all three.

- **GitHub Issues**: closed as "not planned" with a `Duplicate of #123`
  cross-reference; historically pure prose convention before a first-class
  "mark as duplicate" action was added — i.e. GitHub's own history ran
  through the same prose-first, structured-later path this project is on.
- **Jira**: a dedicated directional link type, "duplicates"/"is duplicated
  by," shown on both linked issues, but the link does not itself force a
  status change — an OPEN issue can carry a "duplicates" link with no
  status implication. Closest of the three to this project's link-table
  shape, but looser: status and link are independent there.
- **Linear**: a first-class "Mark as duplicate" action that sets a
  canonical pointer and moves the issue to its "Duplicate" state in one
  action — the closest analogue to `set-status DUPLICATE --dup-of`'s
  atomic state+pointer design.

None of the three needed a mechanism redesign to fix low adoption; the fix
that mattered was surfacing the action, not changing what gets written —
the same diagnosis this document reaches for selftracked.

## 6. Recommendation

**Option A.** The mechanism already is a single door: one write verb sets
`dup_of` and the derived link atomically, one remove verb clears both, and
R7 is the same class of raw-SQL compensating control every other
structural rule in this schema is (§1). The zero-use finding (§2) is
evidence nobody told agents the door exists for this purpose — the
identical diagnosis the owner reached the same session for the sibling
`depends`/`supersedes` gap. Applying a different diagnosis to a
structurally identical gap in the same ruling batch would need its own
justification, and §2 supplies none. C and D each buy a smaller DDL/verb
surface at the cost of a `schema_version` bump and rework in `rel
tree`/`show` (D also reopens the dump-direction problem), for zero
agent-visible benefit — the write door is already one command under every
option.

**Amendment size class: light.** Per `openspec/README.md`, light is "at
most 4 KB: the before/after, a one-line rationale and the ratification
quote — for a wording change that alters no rule, threshold or criterion."
Option A is exactly that: an instruction sentence in `PROMPT.md`'s
`DUPLICATE` line and its scaffold mirror, optionally one `SKILL.md` line —
no DDL, verb, rule, or output-contract change. This mirrors the shape
implied by the owner's ruling on item 5's identical fix, contrasted there
with "the bump...carries a contract change instead of a schema change."

## Summary

| option | schema change | verb/rule change | migration | agent-visible behavior change |
|---|---|---|---|---|
| A — keep mechanism, add instruction | none | none | none | none (same command); contract now says *when* |
| B — restate as "one door" in spec prose | none | none | none | none (documentation clarity only) |
| C — column only, drop link+R7 clauses | schema_version bump | delete link-write code, `rel tree` loses a reader, R7 narrows | none (0 rows) | none |
| D — link only, drop `dup_of` | schema_version bump | reads move to a join, R7 reshapes, direction bound must be re-derived | none (0 rows) | none |
| E — retire R7 (not recommended) | none | removes a structural rule with no evidenced defect | none | none |

All five keep the one-command write door intact. The fork is not "how many
calls does an agent type" (already one), but "how much of the current
schema surface is worth keeping for a mechanism used zero times in 293
tasks." §2's evidence and §5's cross-product comparison point the same
way: the write path was never the problem. Recommend **A**; treat C/D as
available but unmotivated by anything in this corpus.
