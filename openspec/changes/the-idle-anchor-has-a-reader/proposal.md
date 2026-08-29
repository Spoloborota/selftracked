# Change: the idle anchor has a reader

Target: `docs/v0-spec.md` §6.2's `epic` row (`docs/v0-spec.md:1729`), whose
`show` sub-verb states what `epic show` renders, and — for the inherited
half — the `show` row beside it (`:1720`). Both gain the one stored epic
column no reader prints: `created_at`, which R10(b) has measured its idle
window from since amendment `the-idle-clock-starts-when-the-epic-does`
(`docs/v0-spec.md:1902`, spec rev 3.91, history entry `:606-623`).
Revision bump: the next free number at application time (3.97 is current
at drafting, `docs/v0-spec.md:13`; the history's last line reads
"(rev 3.97) → this revision." at `:731`). The `#201`/`#202` amendments
touch the same document, so the applier assigns the number rather than
this proposal.

Code at application time:

- `internal/verb/tasks.go` — `epicHeader` (`:402-413`), whose statement is
  `SELECT goal, status FROM epics WHERE slug = ?` (`:404`), and
  `showEpic`'s two render arms (`:419-446`).
- `internal/verb/epics.go` — `epicShowFull`'s two arms (`:313-364`), both
  of which take their header from `epicHeader` (`:332`, `:348`).

Riders at application time: `docs/v0-entity-state-reference.md` (rev 25 at
drafting, `:3`) — §9's `epic list [--active]` / `epic show SLUG` row
(`:3590`), the row the task's own routing note names; and
`docs/v0-test-design.md` (rev 41 at drafting, `:3`), which gains the
`TC-EPIC` rows below. §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql` or to the spec's §5.3 DDL block** — the column
is already there (`internal/schema/ddl.sql:47`, `docs/v0-spec.md:1096`).
No new verb, no new flag, no new query on either arm: both halves are one
column added to a `SELECT` that already runs. **No write door changes** —
not `epic create`, not `import`, not `load`. **`epic list` and `prime` do
not change**, and neither does R10's predicate, its severity or its
message: this amendment gives an existing anchor a reader and computes
nothing.

Status: **proposed** — routed at creation, not owner-ruled;
owner-directed 2026-08-29 (residue batch, task #204's triage route). Task **#204**
("epic show prints no created_at, so R10(b)'s new anchor is invisible to
the reader"), raised 2026-08-29, status OPEN, whose creation event
(`events` row 870, read through `log '#204'`) records the route verbatim:
"Residue of the-idle-clock-starts-when-the-epic-does (#69, 505d73a),
drafter fork 2: R10's idle silence now depends on a date no read verb
surfaces. Route: epic show (text and --json) prints created_at;
entity-ref section 9 row updated." That is a routing decision recorded at
triage, **not an owner ruling**, and this proposal does not present it as
one — the spec touch means review tier FULL (plan §5, D-EP7) and owner
ratification before the code lands. **Not yet applied**; the application
addendum at the end is reserved and is filled at landing.

Every line citation in this document is a **drafting-time** one, measured
2026-08-29. `docs/v0-spec.md` and every file under `internal/` were read
at commit `46d505c` with those paths clean. `docs/v0-entity-state-reference.md`
and `docs/v0-test-design.md` carried uncommitted modifications from a
concurrent application while this proposal was being written
(`git status --porcelain` showed exactly those two as ` M`); that work
landed as commit `7bb68d6`, and every citation this document makes into
those two files was re-derived against it after the landing — revisions
25 and 41, and the line numbers below, are unchanged by it. Concurrent
amendments are still in flight, so the applier re-derives all three
documents' citations at application time regardless.

## Why

### The rule reads a date; no verb prints it

Amendment `the-idle-clock-starts-when-the-epic-does` made
`epics.created_at` load-bearing. R10(b) now "measures from the **later
of** the last non-correction append and the epic's `created_at`, so an
epic with no such append is idle only once `idle_days` have passed
**since it was created** — never from second zero" (`docs/v0-spec.md:1902`,
quoted verbatim). The implementation is one `MAX(...)` in the rule's own
SQL:

    MAX(COALESCE((SELECT MAX(w.date) FROM worklog w
                  WHERE w.epic = e.slug AND w.corrects IS NULL), ''), e.created_at) < ?

(`internal/verify/rules_fs.go:381-382`, inside `r10IdleEpics`, `:375`.)

That statement is the **only** non-test read of `epics.created_at` in the
whole tree outside the write and serialization paths. Measured: a grep for
`created_at` across `internal/` returns, among non-test files, the epic
write door (`internal/verb/epics.go:121`), `import`'s insert and its
deterministic derivation (`internal/verb/import_insert.go:455`, `:479`),
the corpus readers' field lists (`internal/verb/import.go:127`,
`internal/verb/import_mdtable.go:362,437`), the dump serializer's column
list (`internal/dump/serialize.go:53`), the load parser's
(`internal/load/parse.go:40`), R17's text-column inventory
(`internal/rules/r17.go:74`), the DDL (`internal/schema/ddl.sql:47,79`) —
and R10's clause above. **No `show`, `epic show`, `epic list`, `prime` or
`state` renderer selects it.**

So the reader's position is this: the tracker decides, every `verify`,
whether an epic is idle, using a date the tracker will not tell them. When
R10 is silent the reader cannot see how much of the window has elapsed;
when R10 fires they cannot see which of the two operands won the `MAX`.
The tracked `dump.sql` is the sole readback — the same "the dump is the
only place the column itself is legible" that amendment
`show-surfaces-what-the-row-stores` was written to end for four other
columns (that proposal's own words,
`openspec/changes/show-surfaces-what-the-row-stores/proposal.md:75-76`).

### Measured, on a throwaway tracker

Built from this working tree and run in a scratch directory outside this
repository (full transcript in the evidence anchor):

    $ selftracked epic show demo
    epic:demo [BACKLOG] a demo epic
    $ selftracked epic show demo --json
    {"artifacts":[],"criteria":[],"epic":"demo","goal":"a demo epic",
     "status":"BACKLOG","stories":[],"worklog":[]}
    $ selftracked show 'epic:demo' --json
    {"artifacts":[],"epic":"demo","goal":"a demo epic","status":"BACKLOG"}

while the row the same command wrote carries the value:

    INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at)
      VALUES ('demo', 'a demo epic', 'BACKLOG', '', '', '2026-08-29T09:36:45Z');

Seven keys on `epic show --json`, four on `show epic:SLUG --json`, no
`created_at` in either, and one header line in text that carries `slug`,
`status` and `goal` and nothing else.

### The shape is the precedent's, unaltered

`show-verbs-print-linked-artifacts` (task #18) and
`show-surfaces-what-the-row-stores` (tasks #30, #42) are the same shape:
a fact the write side guards, that the read side cannot see. This one is
narrower than either — one column, one entity kind, no new query, and no
value a verb did not write — and stronger in one respect: the four columns
those two surfaced were inert to every rule, whereas this one decides an
advisory verdict `verify` prints.

## What changes

### 1. §6.2 — the `epic` row's `show` sub-verb names the line and the key

The `epic` row (`docs/v0-spec.md:1729`) states the lifecycle matrix and
the `dissolve` preconditions and says nothing about what `epic show`
renders. Proposed wording, appended to that cell:

> `epic show` prints the epic's **`created_at`** — the stored canonical
> timestamp, verbatim and unaltered — as a `  created_at: <timestamp>` line
> between the one-line header and the first section, and as a
> **`created_at`** key in `--json` (amendment `the-idle-anchor-has-a-reader`).
> It is the anchor §7's R10(b) measures its idle window from, and it was
> legible in no output at all: a reader could see that the rule was silent
> and not how much of the window had elapsed, nor which of the rule's two
> operands won its `MAX`. The field is **unconditional** — every epic has
> a `created_at` (`NOT NULL`, §5.3), written by `epic create` and derived
> deterministically by `import` — so unlike the conditional fields of
> `show-surfaces-what-the-row-stores` there is no absent case: the line
> always prints and the key is always present. `show epic:SLUG` renders
> the same field in the same two forms, the two verbs sharing one header
> reader; `epic list` does **not**, a listing naming entities while the
> detail lives on a show verb.

### 2. §6.2 — the `show` row records the inherited half

One sentence appended to the `show` cell (`docs/v0-spec.md:1720`), which
already enumerates every extra field the verb carries beyond the header:

> An **epic** reference also prints `created_at`, in text and `--json`,
> in the form and for the reason §6.2's `epic` row states (amendment
> `the-idle-anchor-has-a-reader`). A **task** reference does not: R10
> anchors on `epics.created_at` alone, and `tasks.created_at` has no
> rule reading it.

### 3. The revision-history entry

`docs/v0-spec.md:731` currently ends the history with "(rev 3.97) → this
revision."; the new entry is inserted in that place and the closing line
moves to the next free number. Proposed shape, matching the entry above it
(`:711-731`) and the rev-3.91 entry this one completes (`:606-623`):

> (rev 3.97) → the idle anchor has a reader: R10(b) has measured its idle
> window from the later of the last non-correction append and
> `epics.created_at` since rev 3.91, and no verb printed that date. The
> column was written by `epic create`, derived by `import`, carried by the
> dump and read by exactly one SQL statement in `internal/verify` — so a
> reader could see the rule's verdict and not the value it was computed
> from, the tracked dump being the sole readback. `epic show` now prints
> it as a `  created_at: <timestamp>` line above the sections and as a
> `created_at` key in `--json`, and `show epic:SLUG` inherits both through
> the header reader the two verbs share. The value is the stored canonical
> string, verbatim: no reformatting, no clipping, no derived age. `epic
> list` and `prime` are unchanged, and so is R10 — no rule moves
> partition, no predicate, message or severity changes, no schema change,
> no new verb, no new flag (`the-idle-anchor-has-a-reader`, §6.2; task
> #204, routed at creation 2026-08-29 as the residue of
> `the-idle-clock-starts-when-the-epic-does`)
> (rev 3.98) → this revision.

### 4. The output contract — text

**A separate indented line, not a token in the headline.** Proposed:

    epic:demo [BACKLOG] a demo epic
      created_at: 2026-08-29T09:36:45Z
      stories: S1 [PLANNED] the first story
      criteria: 1 [open] the owner accepts it
      worklog: 1 S1 IN-PROGRESS

and, on the `show epic:SLUG` arm, the same line above the artifact lines:

    epic:demo [BACKLOG] a demo epic
      created_at: 2026-08-29T09:36:45Z
      artifacts: adr:docs/decisions/0001.md (decision)

Three reasons the line is separate rather than inline, in descending
weight.

**First, the headline is shared with `epic list`, and this amendment must
not reach it.** `printEpicHeadline` (`internal/verb/tasks.go:415-417`)
renders `epic:%s [%s] %s` and has three callers: `epicShowFull`'s text arm
(`internal/verb/epics.go:352`), `showEpic` (`internal/verb/tasks.go:441`)
and **`epicList`'s per-row rendering** (`internal/verb/epics.go:414`).
A token added to that function appears in `epic list` by construction. The
scoping is therefore not a preference but a consequence of where the code
already sits: the field rides `epicHeader`'s `SELECT`
(`internal/verb/tasks.go:404`), which `epic list` does **not** use — that
verb issues its own `SELECT slug, status, goal FROM epics`
(`internal/verb/epics.go:389`) into its own `epicListRow`
(`:509-513`) — so adding the column to `epicHeader` reaches exactly the
two verbs decision (1) names and no third.

**Second, the headline ends in unbounded prose.** `goal` is the last token
of the line and has no length bound at any layer, so a trailing token
would sit past an arbitrary amount of text. The three qualifier tokens the
task headline carries (`epic:SLUG`, `parked:REASON`, `dup-of:#NN`,
`internal/verb/tasks.go:354-368` in the shape
`show-surfaces-what-the-row-stores` landed) all precede the note lines and
none follows a prose field.

**Third, it is the house shape for an added field on a show verb.** The
`  LABEL: VALUE` form is what `showTask` uses for the note
(`internal/verb/tasks.go:370`), what `epicShowFull` uses for every section
(`internal/verb/epics.go:359`), what `showEpic` uses for artifacts
(`internal/verb/tasks.go:443`), and what
`show-surfaces-what-the-row-stores` chose for the story's three fields —
placed, for the same "a growing list walks the field off the screen"
reason, **above** the list (`docs/v0-spec.md:1720`, final sentence).

**Position: immediately after the headline, before every section.** The
stories, criteria, artifacts and worklog sections all grow without bound
over an epic's life; a field printed after them is read last on exactly
the epic that most needs reading. This is the precedent's own reasoning
applied to the same shape.

### 5. The output contract — JSON

**Key name `created_at`** — the column's own spelling, which is already
the spelling on every other door: the dump serializer
(`internal/dump/serialize.go:53`), the load parser
(`internal/load/parse.go:40`), and both import readers
(`internal/verb/import.go:127`, `internal/verb/import_mdtable.go:437`).
One name per fact across the whole surface. The **text label is
`created_at`**, identical to the JSON key — the closer precedent is
`storyFields` (`internal/verb/tasks.go:550`, rendered at `:480`), whose
`dod`/`consumes`/`produces` fields share one spelling as label and key, and
that precedent resolves the choice rather than an unpinned analogy to `note`.

**Value: the stored string, verbatim.** `epic create` writes
`time.Now().UTC().Format("2006-01-02T15:04:05Z")` (`now()`,
`internal/verb/pipeline.go:73-75`) and §5's storage rule states that dates
"are ISO-8601 UTC generated by Go only" (`docs/v0-spec.md:1021`). The
renderer reformats nothing, parses nothing and validates nothing: it
prints the column. That posture is what makes the field an honest reader
of R10's operand — the rule compares the stored string, so a reader shown
anything else would be shown a different value from the one the verdict
used.

**Present unconditionally, in both arms.** `created_at` is `NOT NULL`
(`internal/schema/ddl.sql:47`) and every insert route supplies it —
`epic create` (`internal/verb/epics.go:121`) and `import` through
`epicCreatedAt` (`internal/verb/import_insert.go:486-504`, its
header comment `:479-485`). There is no
empty case to make conditional, which is the one place this amendment
differs from `show-surfaces-what-the-row-stores`, whose four fields are
absent-when-empty by ruling.

Proposed documents (key order is `encoding/json`'s map-key sort, as
today):

    epic show demo --json
      → {"artifacts":[],"created_at":"2026-08-29T09:36:45Z","criteria":[],
         "epic":"demo","goal":"a demo epic","status":"BACKLOG",
         "stories":[],"worklog":[]}
    show 'epic:demo' --json
      → {"artifacts":[],"created_at":"2026-08-29T09:36:45Z","epic":"demo",
         "goal":"a demo epic","status":"BACKLOG"}

### 6. The render bound: this field does not clip

§11.1's bound sits on three sinks — `prime`, the generated `STATE.md`, and
every message quoting a stored value — and this amendment touches none of
them. The reasoning of `show-surfaces-what-the-row-stores` applies without
alteration and is not re-argued here: `show` and `epic show` render one
entity on explicit request rather than automatically and in aggregate, and
§6.2 already states outright that "None of the four is clipped"
(`docs/v0-spec.md:1720`). A fifth field on the same surface clipping while
the four beside it do not would be a new asymmetry, not a consistency.

There is a second, sharper reason here: **a clipped anchor is a wrong
anchor.** R10 compares the whole stored string; a truncated rendering of
it would be a value no rule uses, printed under the name of the value
every rule does.

The lawful case cannot reach a bound anyway — a `now()` timestamp is 20
runes. The unlawful case is real and is stated as an accepted consequence
below.

## Test obligations

Rows land in `docs/v0-test-design.md` beside the `E-EPIC / observation:
epic show` family — `TC-EPIC-141` (`docs/v0-test-design.md:927`),
`TC-EPIC-142` (`:928`), `TC-EPIC-143` (`:929`). `TC-EPIC-170` is the next
free id at drafting (the maximum is `TC-EPIC-169`, `:938`, and a grep for
`TC-EPIC-170` returns 0 hits); the applier takes the next free ids at
application time, since concurrent amendments consume them. §1's rule is
one row per case — "A case is one row of one table. Ranges never appear:
one row, one …" (`docs/v0-test-design.md:553`) — and §13's counts are
recomputed by `scripts/check-test-design.py`, **never by hand**.

1. **`epic show` prints the field in both renderings.** An epic created
   through `epic create` → `epic show SLUG` carries a `  created_at: ` line
   between the headline and the first section, and `epic show SLUG --json`
   carries a `created_at` key; both values equal the `created_at` the
   tracked dump holds for that row. Asserting **equality with the stored
   value**, not merely the presence of a timestamp-shaped string, is what
   makes the row a test of the reader rather than of the clock.
2. **`show epic:SLUG` inherits it, in both renderings.** The same two
   assertions on the other arm. This is a case, not a restatement: the two
   verbs share `epicHeader` but have separate render bodies
   (`internal/verb/epics.go:336,352` against
   `internal/verb/tasks.go:436,441`), so one arm can carry the field while
   the other does not.
3. **Position.** With stories, criteria, artifacts and worklog all
   non-empty, the `created_at:` line precedes every section line; on the
   `show epic:SLUG` arm it precedes the `artifacts:` lines.
4. **`epic list` does not gain it** — the negative control that pins
   decision (1)'s scope. `epic list` and `epic list --json` carry no
   `created_at` line and no `created_at` key, for an epic whose `epic show`
   does. Without this row the suite cannot distinguish the scoped change
   from one that leaked through `printEpicHeadline`.
5. **`prime` does not gain it** — the second negative control.
   `prime --json`'s `epics_active[]` entries keep their four fields
   (`slug`, `goal`, `stories`, `criteria_unmet`,
   `internal/verb/prime.go:65-70`), the conservative branch of the fork
   below.
6. **An imported epic prints the derived value.** An epic materialized by
   `import` (whose `created_at` comes from `epicCreatedAt`'s anchor rules,
   `internal/verb/import_insert.go:486-504`, not from `now()`) renders
   that value — the route the R10(b) amendment named as the reason the
   anchor is `created_at` at all.
7. **The value is not clipped and not reformatted.** A `created_at`
   longer than §11.1's identifier bound, seatable only through `load`
   (see the consequence below), renders whole in both modes, with no `…`
   clip marker. This is the row that pins §11.1's non-application to this
   surface, and it is the shape `show-surfaces-what-the-row-stores`
   obligation 7 already established for the neighbouring fields.
8. **Existing rows that must stay green and are NOT rewritten:**
   `TC-EPIC-141` (`:927`, `epic show`'s artifact ordering in both
   renderings), `TC-EPIC-142` (`:928`, default listings) and
   `TC-EPIC-143` (`:929`, listing order and cap). None of the three
   claims a key set or a line count, so all three stay true with one line
   and one key added; `TC-EPIC-141` is the closest neighbour and the new
   line rides above the artifacts it asserts on.
   Also unchanged and re-checked rather than assumed: every `TC-EPIC` row
   for R10 — `TC-EPIC-151` (`:937`), `TC-EPIC-169` (`:938`, the anchor
   case), `TC-EPIC-152`–`TC-EPIC-157` (`:939-944`). This amendment
   computes nothing and changes no verdict.
9. **Vehicle.** `internal/cli/testdata/epic.txtar` already drives an
   `epic show --json` key assertion (`:91-97`) on epic `demo-run`, in the
   `stdout '"…":\['` grep-anchor form; obligations 1 and 4 extend it in
   place. The `show epic:SLUG` arm's existing fixture is
   `test/e2e/testdata/TC-REG-16-show-epic-lists-its-artifacts.txtar`,
   where obligations 2 and 3 sit naturally. Whether obligations 6 and 7
   get their own e2e file is unpinned choice 3.
10. **A Go-level test is not required by the JSON shape.** Neither arm's
    document rides a tagged struct — both are built as `map[string]any`
    literals (`internal/verb/epics.go:336`,
    `internal/verb/tasks.go:436-439`) — so there is no table-driven struct
    test to extend, and `test/jsonsweep/jsonsweep_test.go` asserts only
    that `epic show`'s stdout is exactly one JSON document
    (`assertOneJSONDocument`, `:185`), never a key set, so it neither
    breaks nor needs a row. Checked, not assumed.

## What this change does NOT do

- **It does not touch `epic list`.** The verb keeps `SELECT slug, status,
  goal FROM epics` (`internal/verb/epics.go:389`) and its three-field
  `epicListRow` (`:509-513`). A listing names entities; the detail lives
  on a show verb — the split `epic show` already keeps for its criteria,
  stories and worklog.
- **It does not touch `prime` or its §11.1 contract.** `activeEpic` keeps
  its four fields (`internal/verb/prime.go:65-70`). That is the
  conservative branch of the fork below, deliberately taken here so the
  owner's decision is not pre-empted by a landing.
- **It does not touch `state` / `STATE.md`.** The generated projection's
  epic block query does not select `created_at`
  (`internal/state/state.go`; grep returns no hit in that file) and this
  amendment does not add it — `STATE.md` is one of §11.1's three clipped
  sinks and a new field there is a different decision with a different
  failure model.
- **It does not add `created_at` to `show <task>`.** `tasks.created_at`
  and `tasks.updated_at` exist (`internal/schema/ddl.sql:79`) and no rule
  reads either; R10 anchors on the epic column alone. Surfacing them would
  be a new field class across a second entity with no rule-driven reason,
  and #204 names `epic show`.
- **It does not change R10.** No predicate, message, severity or partition
  moves; `internal/verify/rules_fs.go` and `internal/rules/` are
  untouched. The rule keeps computing what it computes — this amendment
  only lets a reader see the operand.
- **It computes nothing.** No age, no "idle in N days", no proximity flag,
  no derived boolean. R10's clock has **one definition**, and §7 says so
  in as many words about its neighbouring predicate — "a second
  hand-written copy of the story-status vocabulary is the drift the shared
  definition exists to prevent" (`docs/v0-spec.md:1902`). A second
  computation of the same window in a render path is that drift with a
  different subject.
- **It does not validate the value it prints.** A `created_at` that is not
  a timestamp is R17's business (`internal/rules/r17.go:74`), not the
  renderer's; `show` reports what is stored, which is the whole point of
  a second reader.
- **It changes no refusal, no exit code and no JSON error shape.** Both
  arms keep the `not-found` refusal `epicHeader` gives
  (`internal/verb/tasks.go:407`) and exit 0 on success.
- **It does not touch the generated agent contract.** Checked, not
  assumed: `internal/scaffold/templates/PROMPT.md:219-221` states the epic verbs
  without a field list, so nothing there goes stale and no golden scaffold
  fixture regenerates — the applier re-greps before landing.
- **No schema change, no schema-version bump, no dump migrates, no new
  verb, no new flag.**

## Consequences accepted

- **Two shipped outputs change shape.** `epic show` gains one text line
  and one JSON key; `show epic:SLUG` gains the same. A consumer parsing
  either against a strict key set (Go's `DisallowUnknownFields`, a
  JSON-schema validator) breaks on the new key. §6.1 does not freeze
  per-verb key sets — "the per-verb shapes are deliberately NOT enumerated
  here" (`docs/v0-spec.md:1476-1478`) — and both the #18 and the #30/#42
  precedents added keys to these same documents under that rule. Stated
  rather than absorbed. Any in-repo harness pinning today's exact lines is
  edited by this landing rather than left to fail;
  `internal/cli/testdata/epic.txtar:91-97` and
  `test/jsonsweep/jsonsweep_test.go:185` were both checked and neither
  asserts a closed key set.
- **The change is not byte-invisible on any path.** Unlike
  `show-surfaces-what-the-row-stores`, whose common case printed nothing
  new, this field is unconditional: **every** `epic show` and every `show
  epic:SLUG` output gains a line and a key, on every tracker. That is the
  cost of a column that is never empty, and it is why the negative
  controls (obligations 4 and 5) matter more here than usual — they are
  the only thing distinguishing a scoped landing from a leak.
- **One column on a query that already runs.** `epicHeader`'s `SELECT`
  gains `created_at`; no new statement is issued on either arm, and the
  three sections queries are untouched.
- **A `load`-seated value reaches stdout whole and unescaped.** No length
  bound on `created_at` exists at any layer — the DDL declares `TEXT NOT
  NULL` with no length `CHECK` (`internal/schema/ddl.sql:47`), and R17
  lists the column with no `ident` and therefore no grammar or bound rule
  (`internal/rules/r17.go:74`, beside `slug`, which does carry one at
  `:69`). `load`'s parser applies no text-rule validation. So a dump
  carrying a megabyte of prose in that column renders it whole on this new
  surface. Accepted on the same pull-surface grounds `show-surfaces-what-
  the-row-stores` recorded, and bounded by the fact that R17 goes red on
  such a value at the next `verify` while §11.1's aggregate channels stay
  clipped. Likewise **terminal-injection exposure**: no render path in
  `internal/verb` escapes what it prints, so a control byte seated in this
  column reaches the terminal verbatim in text mode (`--json` escapes it,
  riding `encoding/json`). That is today's behaviour for `goal`,
  `status_note`, `title` and `note`; this column joins the class, and the
  class-wide fix is tracker task **#198**, not this amendment — patching
  escaping into one new field would fork the text-render convention
  mid-class.
- **A concurrently drafted amendment narrows this without closing it.**
  `epics-created-at-is-bounded-and-shaped` (task #203; directory
  `openspec/changes/epics-created-at-is-bounded-and-shaped/` exists, confirmed
  by listing it) bounds an EXPLICIT corpus's `created_at` at import time and
  gives R17 a date-shape check at `verify` time. It does not touch the render
  path: a `load`-seated arbitrary `created_at` — any `TEXT`, no `CHECK` — still
  reaches this proposal's new line raw, exactly as `goal`, `status_note` and
  `title` do today (`printEpicHeadline`, `internal/verb/tasks.go:415-417`,
  escapes nothing; `Clip` is applied only to `storedSlug`/`storedStoryID`,
  `internal/verb/tasks.go:1262,1264`). Tracker task **#198** remains the route
  for the render-path fix, unchanged by #203's landing.
- **Publication: nothing new is exposed.** `created_at` is already a dump
  column (`internal/dump/serialize.go:53`) and therefore already permanent
  in git and already published when the repository is public — §14's own
  posture (`docs/v0-spec.md:3066-3075`). This moves a value already in the
  tracked file onto a local stdout. It is a **timestamp**, not
  user-authored text, so it carries no local path and no prose an author
  wrote carelessly; what it does reveal, to anyone reading a public
  tracker, is when each epic was created — which `git log -p
  .selftracked/dump.sql` already reveals more precisely.
- **A future `redact` (deferred, §17) gains two more render paths to
  consider.** Named so it is not rediscovered.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation; all are cheap to overturn
before the code lands.

1. **Where the line sits relative to the sections** — first, above
   `stories:` (recommended, for the reason in "What changes") versus last,
   below `worklog:`. Both are inside the same indented block; only the
   first survives a long epic.
2. **Whether `docs/v0-entity-state-reference.md`'s E-EPIC card gains a
   pointer beside §9's row.** The card's **Attributes & constraints**
   field lists `created_at` as stored (`:913-917`) and says nothing about
   who reads it; the card has **no "Observation" field** — its seven
   fields are Identity, Purpose, Attributes & constraints, Invariants,
   Creation, Deletion, Lifetime (`:903`, `:910`, `:913`, `:919`, `:975`,
   `:1000`, `:1003`), re-derived at drafting. Recommended: **§9's row is
   the required edit** — it is the home the task's own routing note names,
   and §9 is titled "How a reader observes state" — plus **one clause** on
   the Attributes cell naming `epic show` as the column's reader, because
   a stored attribute with a reader and one without are different model
   facts.
3. **Whether obligations 6 and 7 get a new e2e txtar or ride existing
   files.** Recommended: extend `internal/cli/testdata/epic.txtar` for
   obligations 1 and 4 and
   `test/e2e/testdata/TC-REG-16-show-epic-lists-its-artifacts.txtar` for
   2 and 3, and give 6 and 7 **one** new file named for its lead
   `TC-EPIC` id — they need fixtures the others do not (a corpus import;
   a crafted dump `load`ed into a scratch tracker), and interleaving them
   into a lifecycle script would obscure both.
4. **The new `TC-EPIC` ids.** `TC-EPIC-170` onward at drafting; the
   applier takes the next free ids at application time and lets
   `scripts/check-test-design.py` recount. Concurrent amendments are
   consuming this range.
5. **How many test-design rows the obligations become.** Recommended:
   one row per obligation 1–7 (seven rows), §1's one-row-per-case rule
   being explicit; obligation 8 is an instruction to the applier and
   obligations 9–10 are vehicle notes, so neither is a row.

## Forks for the owner

### Fork 1 — does `prime`'s `epics_active[]` carry the anchor too?

**The question.** `prime` is the digest an agent reads at the start of
every session. Each ACTIVE epic appears in it as four fields today. Should
each entry also say when its epic was created — the date R10 measures the
idle window from — or say how close the epic is to being reported idle, or
neither?

**Why it arose.** Task #204 asks only for `epic show`, and the brief this
proposal was drafted under decides that half. But the same reasoning that
makes `epic show` print the anchor — "nothing hides", §2 — reaches `prime`
by symmetry: `prime` exists to surface, unasked, the state an agent should
notice, and R10's idle risk is exactly that kind of state. There is
precedent in the immediate neighbourhood: amendment
`prime-names-an-epic-that-cannot-receive-work` added the
`no-workable-story` notice to `prime` for R10 trigger **(a)** — the sister
trigger of the one this anchor serves. So the reader who accepts trigger
(a)'s presence in `prime` has to be told why trigger (b)'s operand is
absent from it.

**What is at stake.** §11.1's payload is the most disciplined contract in
the specification: field order is contractual, `epics_active[]` is
explicitly **uncapped**, and the struct's own comment states that "the two
naming fields (epic goal, story title) are the only prose-class payload —
nothing else carries free text" (`internal/verb/prime.go:30-32`). Every
field added there is paid for by every session, on every tracker, forever.
Deciding it later is cheap; deciding it wrong is a widened contract with
consumers.

**Option 1 — a raw `created_at` per active epic.** One more scalar on
`activeEpic`. Consequences, measured against §11.1: it is **not**
prose-class, so it does not touch the struct's stated prose invariant; it
is 20 runes on a lawful value, so at, say, ten ACTIVE epics it costs about
200 bytes per session. `epics_active[]` being uncapped, the cost scales
with the number of ACTIVE epics and with nothing else. Two costs: the
field has **no §11.1 render tier** — §11.1's bound is defined for
identifiers (§4's own bound) and for prose (1024 runes), and a timestamp
is neither, so a `load`-seated 500 KB value in that column would flood
`prime`, the exact failure §11.1's sink bound exists to stop and the exact
reason it says "only a sink bound covers the values §8.5 seated that no
write door ever saw" (`docs/v0-spec.md:2778-2783`). Taking option 1 therefore
means either giving the field a tier in §11.1 or accepting a hole in that
section's own argument. And it hands the agent a date, leaving the
arithmetic — against `idle_days`, which `prime` does not report — to the
agent.

**Option 2 — a derived signal: `days_since_created`, or a boolean for
"nearing the R10(b) threshold".** Consequences: it answers the question
the reader actually has, in one field, with no flood risk (an integer).
But it puts a **second definition of the idle clock in a render path**.
R10(b)'s window is `MAX(last non-correction append, created_at) < now -
idle_days` (`internal/verify/rules_fs.go:381-382`); a `prime` field
computing anything less than that whole expression reports a different
number from the rule, and one computing the whole expression is a second
implementation of it. §7 states the anti-drift principle about R10's
neighbouring predicate in as many words — "The non-terminal-story
predicate has **one definition**, in `internal/rules`, shared with
`prime`'s `no-workable-story` notice (§11.1) — a second hand-written copy
of the story-status vocabulary is the drift the shared definition exists
to prevent" (`docs/v0-spec.md:1902`). An option-2 field done right would have to share
the rule's own predicate the way trigger (a)'s notice already does, which
is a larger change than it looks: it makes `prime` a consumer of
`internal/verify`'s idle clause, not of `internal/rules`' vocabulary.
There is also a semantic cost: the value's meaning moves when
`config set idle_days` moves, so a stored `prime` payload is no longer
interpretable without the configuration that produced it.

**Option 3 — nothing, as today.** Consequences: `prime` keeps its four
fields; the agent that wants the anchor runs `epic show`, which after this
amendment tells it. §11.1 already carries exactly this redirection as an
accepted trade in the same section — "a goal past 1024 runes reaches the
session truncated, and its full text is one `epic show` away"
(`docs/v0-spec.md:2801-2802`) — and R10 itself still reports the idle epic
in `verify`, so nothing is hidden, only unpushed. The cost: an agent
learns an epic is *approaching* idleness only by asking per epic, and
`prime`'s asymmetry between R10's two triggers (trigger (a) surfaced as a
notice, trigger (b)'s operand absent) stays unexplained in the text.

**Recommendation: option 3 now, with option 1 as the successor if the
owner wants `prime` to carry it — and option 2 not at all.** Option 2 is
the one to rule out
on the specification's own words: it creates the second definition §7's
R10 sentence exists to forbid, and its value silently depends on a
configuration key `prime` does not report. Between 1 and 3: option 3 is the
conservative branch, it is what this proposal drafts, and it costs one
extra command for a reader who has already been told which epic to look
at. If the owner prefers the symmetry with trigger (a)'s notice, option 1 is
the shape to take — but it should land as its own amendment, because it
needs a §11.1 render tier for a timestamp class that section does not
currently have, and that is a §11.1 edit rather than a §6.2 one.

## Evidence anchor

Measured 2026-08-29 against commit `46d505c`. `git status --porcelain`
reported exactly two modified paths — `docs/v0-entity-state-reference.md`
and `docs/v0-test-design.md` — from a concurrent application; every other
cited file was clean at the commit. Every command below is read-only
against this repository. **No command in this transcript ran a write verb
against this repository's own `.selftracked/`**; the transcript's writes
happened in a scratch directory outside the repository, against a binary
built from this working tree.

The premise, in a throwaway tracker (`git init` plus `selftracked init` in
a scratch directory, removed afterwards):

    $ selftracked epic create demo --goal 'a demo epic'
    epic:demo [BACKLOG]
    $ selftracked epic show demo
    epic:demo [BACKLOG] a demo epic
    $ selftracked epic show demo --json
    {"artifacts":[],"criteria":[],"epic":"demo","goal":"a demo epic",
     "status":"BACKLOG","stories":[],"worklog":[]}
    $ selftracked show 'epic:demo'
    epic:demo [BACKLOG] a demo epic
    $ selftracked show 'epic:demo' --json
    {"artifacts":[],"epic":"demo","goal":"a demo epic","status":"BACKLOG"}
    $ selftracked epic list --json
    [{"epic":"demo","status":"BACKLOG","goal":"a demo epic"}]
    $ grep -n 'INSERT INTO epics' .selftracked/dump.sql
    334:INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at)
        VALUES ('demo', 'a demo epic', 'BACKLOG', '', '', '2026-08-29T09:36:45Z');

Seven `--json` keys on `epic show`, four on `show epic:SLUG`, three on an
`epic list` row, no `created_at` in any of them — and the value present in
the row the same session wrote.

The task record and its route, read through the read verbs (no write verb
was invoked):

    $ selftracked show '#204' --json
    {"artifacts":[],"epic":"","note":"Triaged on creation: residue named by an
     adjudicated critic finding or an applier observation; route decided.",
     "parked":"","ref":"#204","status":"OPEN",
     "title":"epic show prints no created_at, so R10(b)'s new anchor is
     invisible to the reader"}
    $ selftracked log '#204'
    870 2026-08-29T07:41:45Z create epic show prints no created_at, so R10(b)'s
        new anchor is invisible to the reader; note: Residue of
        the-idle-clock-starts-when-the-epic-does (#69, 505d73a), drafter fork 2:
        R10's idle silence now depends on a date no read verb surfaces. Route:
        epic show (text and --json) prints created_at; entity-ref section 9 row
        updated.
    873 2026-08-29T07:41:45Z set-status Triaged on creation: residue named by an
        adjudicated critic finding or an applier observation; route decided.

The single non-test reader of the column, and the shared header reader
that will become the second:

    $ grep -n 'e.created_at' internal/verify/rules_fs.go
    382:  ... MAX(COALESCE((SELECT MAX(w.date) FROM worklog w
          WHERE w.epic = e.slug AND w.corrects IS NULL), ''), e.created_at) < ?
    $ grep -n 'SELECT goal, status FROM epics' internal/verb/tasks.go
    404:  err := db.QueryRowContext(ctx, `SELECT goal, status FROM epics
          WHERE slug = ?`, slug).Scan(&goal, &status)

`printEpicHeadline`'s three callers — the reason the new field rides
`epicHeader` and not the headline:

    $ grep -rn 'epicHeader(\|printEpicHeadline(' internal/verb/
    internal/verb/epics.go:332:   goal, status, err := epicHeader(ctx, db, slug)
    internal/verb/epics.go:348:   goal, status, err := epicHeader(ctx, db, slug)
    internal/verb/epics.go:352:   printEpicHeadline(e, slug, status, goal)
    internal/verb/epics.go:414:   printEpicHeadline(e, r.Epic, r.Status, r.Goal)
    internal/verb/tasks.go:402:   func epicHeader(...)
    internal/verb/tasks.go:415:   func printEpicHeadline(...)
    internal/verb/tasks.go:420:   goal, status, err := epicHeader(ctx, db, slug)
    internal/verb/tasks.go:441:   printEpicHeadline(e, slug, status, goal)

`epics.go:414` is `epicList`'s per-row rendering — the caller a headline
token would leak into and `epicHeader`'s `SELECT` cannot reach.

Test-design ids, counted rather than guessed:

    $ grep -o 'TC-EPIC-[0-9]*' docs/v0-test-design.md | sort -t- -k3 -n | tail -1
    TC-EPIC-169
    $ grep -c 'TC-EPIC-170' docs/v0-test-design.md
    0

Document revisions at drafting: `docs/v0-spec.md:13` — "DRAFT, revision
3.97"; `docs/v0-entity-state-reference.md:3` — "Revision 25, 2026-08-29";
`docs/v0-test-design.md:3` — "Revision 41, 2026-08-29". §13's traceability
line reads "As of revision 41: **1707 cases** across 28 section prefixes",
`TC-EPIC` 169 (`docs/v0-test-design.md:3592-3596`).

Files read this pass, in full or at the cited ranges:
`internal/verb/tasks.go` (`:326-470`, the constants block `:29-30`);
`internal/verb/epics.go` (`:100-135`, `:300-420`, `:506-513`);
`internal/verb/prime.go` (`:25-80`); `internal/verb/pipeline.go`
(`:73-79`); `internal/verb/import_insert.go` (`:440-500`);
`internal/verify/rules_fs.go` (`:300-405`); `internal/rules/r17.go`
(`:66-102`); `internal/rules/stories.go` (`:30-100`);
`internal/schema/ddl.sql` (`:40-60`, `:79`);
`internal/dump/serialize.go` (`:53`, `:61`); `internal/load/parse.go`
(`:40`, `:42`); `internal/cli/testdata/epic.txtar` (whole file, 97 lines);
`test/jsonsweep/jsonsweep_test.go` (`:60-130`, `:176-225`);
`docs/v0-spec.md` (`:13`, `:1015-1026`, `:1086-1100`, `:1458-1490`,
`:1646-1746`, `:1902`, `:2686`, `:2780-2830`, `:3064-3080`, `:606-623`,
`:711-731`); `docs/v0-entity-state-reference.md` (`:1-10`, `:401-423`,
`:810`, `:901-1010`, `:3575-3612`); `docs/v0-test-design.md` (`:1-6`,
`:524-548`, `:549-560`, `:921-954`, `:3585-3600`);
`openspec/changes/show-surfaces-what-the-row-stores/proposal.md` (whole
file); `openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md`
(whole file).

## Verification

The commands whose exit 0 closes the story, in order:

1. `go test ./internal/verb/ ./internal/cli/` — exit 0, including the
   extended `epic.txtar`.
2. `go test ./...` — exit 0; named separately from (1) because
   `test/jsonsweep` and `test/e2e` live outside those two packages and
   both drive `epic show`.
3. `make gates` — exit 0. Includes `check-test-design`, which recomputes
   §13's counts and asserts the expected-fail manifest, so the test-design
   rider is gated by the same command.
4. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed counts quoted (run by `make gates` too; named
   separately because §13's counts are the rider's own evidence).
5. **A transcript on a throwaway tracker**, outside this repository,
   showing the landed field on both arms — `epic show SLUG` and `epic show
   SLUG --json`, `show epic:SLUG` and `show epic:SLUG --json` — with the
   printed value **compared against the row in that tracker's own
   `dump.sql`**, and `epic list`, `epic list --json` and `prime --json`
   shown carrying no such line, no such key and no new `epics_active[]`
   field. The negative half is the half that proves the scoping; a
   transcript showing only the new line proves the change happened, not
   that it stayed where it was aimed.
6. `git diff --check` — exit 0 for whitespace.

Tracker evidence a fresh-context reviewer will look for: task **#204**
moved to its terminal status with a `status_note` naming this amendment
and the applying commit; a worklog row whose `gate` field carries the
exit-0 results of 1–4 and whose `review` field records the fresh-context
re-run; and the spec's revision line (`docs/v0-spec.md:13`) reading one
revision higher than 3.97 with the matching history entry, alongside
`docs/v0-entity-state-reference.md`'s and `docs/v0-test-design.md`'s own
revision bumps and their required "**Revision N** applies …" /
"Revision N records …" paragraphs.

## Application addendum (2026-08-29)

Proposal `9cd2ae5`; applying commit `dedf728` — nine files, 273 insertions,
30 deletions, one new file (`git show --stat dedf728`). Citations below are
the **landed** ones, re-derived from the committed files.

1. **`epicHeader` returns `createdAt` as a third value**
   (`internal/verb/tasks.go:413`), reading `SELECT goal, status, created_at
   FROM epics WHERE slug = ?` (`:415`). New `printEpicCreatedAt` (`:436-438`)
   writes `  %s: %s\n` with the `jsonCreatedAtKey` label and the raw value.
   The JSON key const lands as `jsonCreatedAtKey = "created_at"` (`:43`).
2. **`internal/verb/epics.go`'s two `epicShowFull` arms** take `createdAt`
   from `epicHeader` (`:332`, `:351`): the `--json` arm adds
   `jsonCreatedAtKey: createdAt` (`:338`); the text arm calls
   `printEpicCreatedAt(e, createdAt)` (`:356`) right after
   `printEpicHeadline`. `showEpic` (`internal/verb/tasks.go:441-463`) does
   the same on both its arms.
3. **TC-EPIC-170..176 landed as seven rows**, one per obligation, across
   three vehicles: `internal/cli/testdata/epic.txtar` gained
   TC-EPIC-170/172/173/174 (line/JSON assertions plus the `epic list` and
   `prime` negative controls); `test/e2e/testdata/TC-REG-16-show-epic-
   lists-its-artifacts.txtar` gained TC-EPIC-171/172 on the `show
   epic:SLUG` arm; a new file, `test/e2e/testdata/TC-EPIC-175-an-imported-
   epic-shows-its-derived-created-at.txtar` (85 lines), carries TC-EPIC-175
   (an `import`-derived value, checked against the dump row) and
   TC-EPIC-176 (a 1200-rune value seated via a `sed`-crafted dump plus
   `load --force`, rendering whole with no `…` clip marker, both verbs and
   renderings).
4. **`test/epicslug/epicslug_test.go`'s stamp normalizer was extended**
   (`:176-185`): the comment names this amendment as the reason a rendered
   timestamp on stdout, not only in the dump, is a licensed run-to-run
   difference, and the per-step assertion (`:192-193`) now compares
   `stamp.ReplaceAllString(...)` on both sides — a pre-existing harness the
   proposal's own clause covered by name, landed as a judgement call.
5. **`docs/v0-spec.md` 3.98 → 3.99**: the history entry lands verbatim as
   drafted (`:749-765`); §6.2's `show` row gains the inherited-half
   sentence (`:1751`); the `epic` row gains the landed-shape paragraph
   (`:1763`).
6. **`docs/v0-entity-state-reference.md` rev 25 → rev 26** (`:3`). Revision
   -26 paragraph at `:424-435`; E-EPIC field 3 gains its clause at
   `:928-931`; §5.1.3 (`:1139`) gains the reader sentence at `:1141-1147`;
   §9's `epic list [--active]` / `epic show SLUG` row rewritten at `:3615`.
7. **`docs/v0-test-design.md` rev 42 → rev 43** (`:3`). Revision-43
   paragraph at `:559-570`. Seven rows, `TC-EPIC-170`–`176` (`:956-962`),
   none rewritten. §13: **1715 cases** (`:3626`), `TC-EPIC` row now **176**
   (`:3631`) — the `#202` gate caught four stale figures on the script's
   first run against the drafted totals, all corrected before commit.

**Choices, disclosed:** text label and JSON key both land as `created_at`
(the `storyFields` precedent — label = key). The `created_at:` line lands
first, above every section, on both verbs. New ids run `170`–`176` in
obligation order. Obligation 7 landed via a one-line `sed` rewrite of the
serializer's own dump inside `craft.sh`, not a hand-written INSERT.
TC-EPIC-176's vehicle cell reads `cli`, matching the rows beside it.

**Residue:** the control-byte render exposure rides the pre-existing
class-wide task **#198** — nothing new filed. Fork 1 (`prime`'s
`epics_active[]`) was left to the owner, undecided by this landing.

**Verification status.** Independently verified. `go test ./...` exit 0.
`make gates` exit 0, including `check-test-design` against the corrected
§13 figures. TC-EPIC-176's 1200-rune `load`-seated value confirmed to
render whole, no clip marker, on all four surfaces. Bookkeeping commit
`cc79905` moved task **#204** to DONE and refreshed
`.selftracked/dump.sql`/`STATE.md`.
