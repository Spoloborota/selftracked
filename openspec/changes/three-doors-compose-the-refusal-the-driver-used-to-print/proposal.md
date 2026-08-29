# Change: three doors compose the refusal the driver used to print — `park`, `set-status` into and out of LABEL, and every `import` INSERT

Target: the three raw pass-through sites task **#28** names, all of them
already licensed **by class** by the spec sentence
`docs/v0-spec.md:1629-1648` (**A constraint-class refusal composes its own
message**, amendment `constraint-refusals-compose-their-messages`, owner
ruling on task #113), which says the convention "applies at the other raw
pass-through sites **as their batches touch them**". This is that batch.

**No normative spec sentence changes.** The class rule is already stated
and already owner-ruled; the same bullet scopes itself to the message
alone — "Exit codes and JSON `code` tokens are **unchanged**; the bullets
above fix those, and this governs the `message` field alone"
(`docs/v0-spec.md:1636-1638`) — and this change introduces no new `code`
token, so §6.1's exit/code vocabulary bullet (`:1591-1628`) is untouched
too. The spec still takes a **revision history entry**: the observable
messages change, `docs/v0-test-design.md` re-pins the rows that quote them,
and a history entry is how this repository records that. The entry names
the three sites and cites §6.1 as the authority.

Revision bump: the **next free number at application time** (3.102 is
current at drafting, `docs/v0-spec.md:13`) — sibling proposals in this
batch also target the spec and may take the next number first, so the
applier assigns it and does not inherit a number written here.

Code and files at application time:

- `internal/verb/tasks.go` — a `park` pre-check reading the row's status
  before the UPDATE (`internal/verb/tasks.go:1181-1194`), and a
  `set-status` LABEL screen composed from the `cur.Status` `setStatus`
  already holds (`:891`), standing before the UPDATE at `:916-919`.
- `internal/verb/import_insert.go` — a per-row pre-check before each of the
  five INSERTs whose CHECK today speaks for the corpus: tasks
  (`:812-816`), epics (`:455-457`), `epic_criteria` (`:562-564`), explicit
  stories (`:640-642`) and materialized stories (`:687-689`).
- `internal/verb/epics.go`, `internal/rules/stories.go` — the epic and
  story status vocabularies gain a printable slice each, the way
  `statusVocabulary` (`internal/verb/tasks.go:690-695`) already is one for
  tasks. Neither exists today: `internal/verb/epics.go:17-21` holds five
  bare constants and `internal/rules/stories.go:35-42` six, and the only
  slice in the story package is `NonTerminalStoryStatuses`
  (`internal/rules/stories.go:66-68`), a **subset** and not the vocabulary.

Riders at application time: `docs/v0-test-design.md` (revision 47 at
drafting, `docs/v0-test-design.md:3`; `Revision 47 records …` at `:618` is
the last history paragraph) and `docs/v0-entity-state-reference.md`
(revision 28 at drafting, `docs/v0-entity-state-reference.md:3`;
`**Revision 28** applies …` at `:454` is the last one). Both carry the
substance of this change; the spec carries only the history entry. §13's
counts are recomputed by `scripts/check-test-design.py`, **never by hand**.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql` or to the spec's §5 DDL block.** Every constraint
named here stays in place as the backstop that binds every writer — "a
precheck binds this door, the constraint binds every writer", which is
`refuseConstraint`'s own doc comment (`internal/verb/tasks.go:120-129`). No
new verb, no new flag, no new positional, no change to any verb's arity or
usage string, so no installed copy of `PROMPT.md` moves. **Exit code and
JSON `code` token are unchanged at all three sites**: exit 1, code
`constraint` (`codeConstraint = "constraint"`,
`internal/verb/pipeline.go:57`) — #28's own DoD, and §6.1's own scoping.

Status: **proposed** · task **#28** ("Refusal surface split between domain
messages and raw SQLite text"), OPEN at drafting, re-scoped 2026-08-13:
"the DONE-without-note site was already composed by #96
(`requireClosingNote`); the governing class convention exists and is
owner-ruled (spec 6.1 … amendment
`constraint-refusals-compose-their-messages`). Remaining three verified raw
sites: (1) `park` on a non-parkable status; (2) `set-status` into/out of
LABEL; (3) md-table import status enums for tasks/epics/stories, which also
fail to name the offending row … DoD: exit stays 1, code stays
`constraint`, schema backstop stays; re-point the three design rows and one
txtar. The wider ~30 wrapcheck sites are a separate scope call." Review
tier FULL (plan §5, D-EP7 — mandatory for anything touching the spec).

**Citation provenance, and a warning to the applier.** Every line citation
in this body is a **drafting-time** one, true against commit
`0863e57f428d` (`git rev-parse --short=12 HEAD`, 2026-08-29). HEAD moved
**during** this drafting (`40c6f56` → `0863e57`, four commits including
`f102dc4`, which bumped all three documents), and the working tree at
drafting carried an in-progress application of a sibling amendment. So
every citation into `docs/v0-spec.md`, `docs/v0-test-design.md` and
`docs/v0-entity-state-reference.md` was taken from `git show HEAD:<path>`,
not from the working tree, and **every one of them must be re-derived at
application time rather than trusted**. The citations into
`internal/verb/tasks.go`, `internal/verb/import_insert.go`,
`internal/verb/epics.go`, `internal/rules/stories.go` and
`internal/schema/ddl.sql` were checked against `git show HEAD:<path>` too.

## Why

### The convention is landed, owner-ruled, and these are the sites it named

`docs/v0-spec.md:1629-1648` states the rule at the class and then says
where it has and has not reached: "The **artifact-link class lands first**
… and the same convention applies at the other raw pass-through sites **as
their batches touch them** — `rel add`'s PRIMARY KEY abort on an existing
edge and the `set-status` DONE/WONT-DO note CHECK among them." Both of
those named sites have since landed — `refuseExistingEdge`
(`internal/verb/relations.go:184-197`) and `requireClosingNote`
(`internal/verb/tasks.go:966-975`) — and the amendment
`landed-code-clears-its-riders` cleared their riders while keeping the
convention standing for the rest. The three sites in this change are the
rest, verified as still raw at drafting.

### What the three doors emit today

Reproduced on a throwaway tracker, not on this repository's own:

    $ park <a DONE task> --why r
    {"error":{"code":"constraint","message":"constraint failed: CHECK constraint failed: parked = '' OR status IN ('OPEN','NEEDS-TRIAGE') (275)"}}   [exit 1]

    $ set-status <a LABEL row> OPEN
    {"error":{"code":"constraint","message":"constraint failed: illegal status transition LABEL -> OPEN (1811)"}}   [exit 1]

    $ import --format json --legacy   (a corpus whose task carries "status":"BOGUS")
    {"error":{"code":"constraint","message":"constraint failed: CHECK constraint failed: status IN ('OPEN','IN-REVIEW','NEEDS-TRIAGE','DONE','WONT-DO','DUPLICATE','LABEL') (275)"}}   [exit 1]

Each is the driver's text. The first echoes a predicate's source and names
no task. The second names two statuses and no task. The third echoes the
column's whole enum and names **no row** — not the index, not the title,
not even which of `tasks`, `epics` and `stories` carried it. Errors render
as the JSON envelope on stderr with or without `--json`
(`internal/cli/dispatch.go`), so there is no plain-text spelling that is
better.

### The contrast is already paid for in the same two files

`insertEpics` reads the row before it writes it and composes the refusal:

    if exists {
        return refuse("epic-exists", "epic %q already exists in the instance", bounded(e.Slug))
    }

— `internal/verb/import_insert.go:439-445`, with the sibling
`insertExplicitStories` doing the same at `:622-630`. The importer also
already owns a **row locator**: `epics[] row %d (epic %q)`
(`internal/verb/import_insert.go:494`), `tasks[] row %d (task %q)`
(`:187`), `stories[] row %d` (`:172`), `criteria[] row %d` (`:110`), all
built on `refuseIdentifier`'s stated reasoning — "where it was found, what
it is, the offending value, the rule it broke"
(`internal/verb/import_insert.go:242-257`). Every ingredient this change
needs is in the file; what is missing is the pre-check that reaches for
them before the enum CHECK speaks.

On the verb side `setStatus` already holds the current status in hand
(`cur, err := scanTask(ctx, tx, id)`, `internal/verb/tasks.go:891`) and
already composes exactly this shape one branch above the UPDATE:

    return nil, refuse("use-reopen", "%s is %s; terminal→OPEN is reopen's job: selftracked reopen %s --why ...",
        ref.TaskRef(id), cur.Status, ref.TaskRef(id))

— `internal/verb/tasks.go:897-905`. The LABEL screen is that shape, one
predicate over two values the function already has.

### The importer's own doc comment assumes the check this change adds

`validateTerminal`'s comment reads: "Each identifying value rides `%q` and
`bounded` … The status is neither: **it is one of the closed sets at the
head of this file**, so it carries nothing the corpus chose"
(`internal/verb/import_insert.go:260-266`). That is false today. The
"closed sets" are `taskTerminal` / `epicTerminal` / `storyTerminal`
(`:16-22`), which are **terminal-membership** maps, not vocabularies: an
out-of-vocabulary status simply misses every key, passes the gate, and
reaches the INSERT, where the column CHECK echoes itself back. The comment
describes the post-condition this change establishes.

### A LABEL row is a closed component and no document says so at the door

`internal/schema/ddl.sql:264-270` names LABEL in no clause of
`tasks_transition` in either direction; the only pair it admits is the
status-agnostic first clause `OLD.status = NEW.status` (`:265`), which
mentions no status and so covers LABEL→LABEL without naming it. The entity
reference records the same
(`docs/v0-entity-state-reference.md:1903-1906`: "LABEL is **named in no
clause of the matrix**, in either direction: it can be neither entered nor
left by any UPDATE"), and §5's DDL comment says "a LABEL can never become
terminal" (`docs/v0-spec.md:1288`). `reopen` does not move one either —
the reference's LABEL row records that "this cell's refusal never fires,
because `reopen` reaches no matrix abort on any path … every other
non-terminal task, LABEL included, refuses `not-terminal`, both at the
verb" (`docs/v0-entity-state-reference.md:1901`). So there is a true and
short thing to tell the caller, and today the tool tells them a trigger's
string instead.

## What changes

### 1. `park` — a pre-check on the row's status

`park`'s `Write` closure (`internal/verb/tasks.go:1181-1194`) reads no row
today: it fires the UPDATE and returns `execErr` verbatim under
`//nolint:wrapcheck` (`:1184-1186`), with the #94 rows-affected sweep
(`:1190-1192`) as the only thing that names the task. It gains a read
before the write, using the same `scanTask` `set-status` uses
(`internal/verb/tasks.go:155-173`):

    cur, err := scanTask(ctx, tx, id)
    if err != nil {
        return nil, err
    }
    if !slices.Contains(parkableStatuses, cur.Status) {
        return nil, refuseConstraint("%s is %s and cannot be parked: a task carries a parked reason only while it is %s",
            ref.TaskRef(id), cur.Status, strings.Join(parkableStatuses, " or "))
    }

`parkableStatuses` is **not introduced here**. It is the constant the
amendment `a-parked-filter-names-only-the-statuses-that-can-be-parked`
(task #188, proposal committed `40c6f56`) introduces as
`var parkableStatuses = []string{statusOpen, statusTriage}`, doc-commented
against `internal/schema/ddl.sql:83`. **This amendment therefore applies
after #188's** (see Verification and Fork 5): one constant, read by #188's
`list` guard, by that guard's message, and now by this door's guard and
message too, so the filter refusal and the write refusal cannot claim
different domains.

The rows-affected check **stays** (`internal/verb/tasks.go:1190-1192`).
`scanTask` refuses `not-found` with the identical message — `"no task %s",
ref.TaskRef(id)` (`:165`) — so the missing-row case now speaks one line
earlier with a byte-identical message and the same `not-found` code, and
the sweep becomes the backstop rather than the speaker. That is a layer
change with no observable change; it is pinned by test obligation 4 and
named in "Consequences accepted" and Fork 3 rather than hidden.

### 2. `set-status` — a LABEL screen, fully composed

A screen beside the terminal→OPEN one (`internal/verb/tasks.go:897-905`),
after it and before `screenTransitionNote` (`:906-908`):

    // screenLabelEdge refuses every `set-status` UPDATE into or out of the
    // LABEL marker status (task #28). `tasks_transition`
    // (internal/schema/ddl.sql:264-270) names LABEL in no clause in either
    // direction, so the trigger already refuses these pairs — what it
    // cannot do is say so in the caller's terms, and its text
    // (`illegal status transition LABEL -> OPEN`) names two statuses and
    // no task. The self-edge is DELIBERATELY not screened: the matrix's
    // status-agnostic `OLD.status = NEW.status` clause admits LABEL→LABEL
    // without naming it, that pair is what TC-TASK-55 pins as
    // characterization, and this change composes messages rather than
    // moving edges.
    func screenLabelEdge(id int64, cur, target string) error {
        if cur == target || (cur != statusLabel && target != statusLabel) {
            return nil
        }
        return refuseConstraint(
            "%s is %s and cannot become %s: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it",
            ref.TaskRef(id), cur, target)
    }

This is the **full composition**, not the minimal "add the ref" variant:
the rows go stale either way, so they are re-pinned once to the composed
form. The message states what the caller can do instead by stating that
nothing can — which the state table supports
(`internal/schema/ddl.sql:264-270` for `set-status`,
`docs/v0-entity-state-reference.md:1901` for `reopen`) — rather than naming
a verb that would refuse them a second time.

### 3. `import` — a pre-check per row, at all five INSERT sites

Each pre-check runs immediately before its INSERT, inside the same loop, so
the locator's index is the corpus's own 1-based position. Four of the five
are status-vocabulary checks; the fifth is stated separately because its
CHECK is not a status enum.

**Tasks** (`internal/verb/import_insert.go:812-816`), reading the same
`statusVocabulary` the `--status` filter reads
(`internal/verb/tasks.go:690-695`), with the locator `:187` already builds:

    if !slices.Contains(statusVocabulary, status) {
        return nil, refuseConstraint("%s: status %q is not a task status; the corpus takes one of: %s",
            where, bounded(status), strings.Join(statusVocabulary, ", "))
    }

**Epics** (`:455-457`), against a new `epicStatusVocabulary` in
`internal/verb/epics.go` built from the five constants at `:17-21`
(`epicBacklog`, `epicActive`, `epicPaused`, `epicClosed`, `epicDissolved`),
matching `internal/schema/ddl.sql:43-44`, with the locator `:494` already
builds (`epics[] row %d (epic %q)`).

**Explicit stories** (`:640-642`), against a new `rules.StoryStatuses()` in
`internal/rules/stories.go` built from the six constants at `:35-42`,
matching `internal/schema/ddl.sql:116-117`. It goes in `internal/rules`
and not in `internal/verb` because that file's own comment says so: "The
story-status vocabulary has ONE definition, in internal/rules … These are
aliases, not a second copy" (`internal/verb/stories.go:20-26`), and
`NonTerminalStoryStatuses` (`internal/rules/stories.go:66-68`) is the
existing precedent for returning a fresh slice rather than exposing a
mutable global.

**Materialized stories** (`:687-689`), against the same
`rules.StoryStatuses()`. This one is a **defensive assertion, not a corpus
refusal**, and the proposal says so rather than claiming a reachable case:
the status is derived, not declared — `lastEpisodeStatus`
(`internal/verb/import_insert.go:755-773`) returns `storyPlanned` on both
its fall-through branches and otherwise a value of the closed map
`worklogStoryStatus` (`:592-596`), every member of which is a story-status
constant. So no corpus can reach this refusal today; it exists so that a
future worklog-state mapping cannot silently route an unknown status into
the INSERT.

**`epic_criteria`** (`:562-564`) is the fifth site and its CHECK is **not a
status enum** — it is `CHECK (met = 0 OR evidence <> '')`
(`internal/schema/ddl.sql:64`), beside `CHECK (met IN (0,1))` at `:62`. A
status pre-check has nothing to validate there. It gets the pre-check its
own CHECK asks for, in the same locator shape `:110` already builds — but
`insertCriteria` (`:555`) takes no epic locator today: it is called as
`im.insertCriteria(ctx, tx, e)` inside `insertEpics`' loop (`:459`), which
holds the index `i` and `e.Slug` but passes neither in. **This change
threads that locator through: `insertCriteria` gains a `where string`
parameter, built by `insertEpics`' loop from `i` and `e.Slug` (the
`epics[] row %d (epic %q)` shape `:494` already prints) and passed at the
call site**, so the signature becomes `insertCriteria(ctx context.Context,
tx *sql.Tx, e epicRow, where string)`:

    if cr.Met && cr.Evidence == "" {
        return refuseConstraint("%s criteria[] row %d: a met criterion carries evidence; supply \"evidence\", or leave \"met\" false",
            where, i+1)
    }

This reading — all five INSERTs pre-checked, four against a status
vocabulary and one against the CHECK it actually has — is named as **Fork
1**, the fifth site being the one where "the status enum" and "all five
INSERT sites" do not describe the same set.

### 4. What still returns the driver's text, and why it must

The `//nolint:wrapcheck` returns stay at every one of these sites. A
pre-check binds **this door**; the constraint binds **every writer**
(`internal/verb/tasks.go:120-129`), and §8.5's `load` door admits rows the
verbs never write. So a caller who reaches one of these aborts another
way — a hand-edited dump, a future writer, a constraint no pre-check
names — still gets the driver's account rather than silence. The raw text
stops being the **normal** answer at these three doors; it does not stop
existing.

### 5. Riders

- **`docs/v0-spec.md`** — a revision history entry only, in the shape the
  last one takes (`docs/v0-spec.md:815-837`, `(rev 3.101) → … (rev 3.102) →
  this revision.`): the three sites, what each now composes, that exit and
  `code` are unchanged, that no normative sentence moves, and §6.1
  (`:1629-1648`) as the authority under which they land.
- **`docs/v0-test-design.md`** — the re-pins below, one new `regression`
  row in §10 at the next free `TC-REG` number (`TC-REG-36`
  (`docs/v0-test-design.md:3602`) is the highest that exists at drafting
  and `TC-REG-37` is reserved by #188's proposal, so this is `TC-REG-38`
  unless the applier finds otherwise), a `Revision N records the amendment
  …` paragraph, and §13's provenance sentence (`:3729`, currently "seven
  filed outside the two audits") naming #28 among them at the next count.
  §13's totals (`:3696`, "As of revision 47: **1725 cases** across 28
  section prefixes") are recomputed by `scripts/check-test-design.py`.
- **`docs/v0-entity-state-reference.md`** — the SS rows and matrix cells
  below, plus a `**Revision N** applies …` paragraph.

**The test-design rows re-pinned**, derived by grepping `git show
HEAD:docs/v0-test-design.md` for `CHECK constraint failed` and `illegal
status transition` at drafting, then reading the LABEL block whole. Two
tiers, because the two spellings of the same staleness need different
edits:

*Tier A — rows quoting the raw string verbatim (four):*

- `TC-TASK-07` (`docs/v0-test-design.md:1477`) — "`tasks_transition`
  aborts (`illegal status transition OPEN -> LABEL`)" → the composed
  message, and the layer becomes the verb screen.
- `TC-TASK-15` (`:1485`) — "the *transition* refusal fires (`illegal
  status transition IN-REVIEW -> LABEL`), not the note one, regardless of
  trigger order". Re-pinned to the composed message **and** to the reason
  the ordering claim survives: `screenLabelEdge` runs before
  `screenTransitionNote` (`internal/verb/tasks.go:906-908`), so the
  transition refusal still wins and now does so at a layer where firing
  order is code, not SQLite's undocumented trigger order.
- `TC-TASK-168` (`:1668`) — the park row, "pin the recorded generic
  CHECK-abort shape, the driver's own text riding to the caller verbatim"
  → the composed park message. This row's whole subject is the raw text,
  so it is re-pinned rather than annotated, and its class moves from `char`
  to `contract` (unpinned choice 4).
- `TC-DIM-14` (`:2992`) — "`X:matrix`, `illegal status transition OPEN ->
  LABEL`, exit 1" → the composed message, with `X:verb` as the layer.

*Tier B — rows attributing the refusal to the matrix without quoting it
(ten), which go stale in exactly the way `#178` records for `rel add`:*
`TC-TASK-23` (`:1493`), `-31` (`:1501`), `-39` (`:1509`), `-47` (`:1517`),
`-49` (`:1519`), `-50` (`:1520`), `-51` (`:1521`), `-52` (`:1522`), `-53`
(`:1523`), `-54` (`:1524`) — each reads "matrix abort, exit 1". The exit
code and the `code` token stay right; the **layer** does not. Each is
re-pinned to "verb screen, composed message, exit 1", with the matrix named
as the backstop that still binds any other writer.

*Also re-pinned, its own line because it is a `regression` row and not a
`char`/`contract` one:* `TC-REG-02` (`docs/v0-test-design.md:3588`) — the
parenthetical "(the RowsAffected sweep, not the one function)" gains the
clause "— except park, whose status pre-check reads the row first and
speaks the same not-found", becoming "(the RowsAffected sweep, not the one
function — except park, whose status pre-check reads the row first and
speaks the same not-found)". The row's other five verbs — `epic activate`,
`epic pause --why`, `epic dissolve --why`, `unpark` and `config set` —
are unchanged.

Also amended, without changing what it asserts: `TC-TASK-57` (`:1527`),
whose subject is §5.5.1's closure statement — "every `set-status` UPDATE
into and out of LABEL → refused in both directions" stays true, and the row
gains the clause that the refusal is now the verb's own and that the
LABEL→LABEL self-edge is outside "into and out of" and is `TC-TASK-55`'s
(`:1525`) characterization, untouched.

**New rows:**

1. `park` on a DONE task → exit 1, code `constraint`, the message naming
   the task by `#NN`, its current status, and both `OPEN` and
   `NEEDS-TRIAGE`; no driver text, no predicate source, no extended code.
2. `set-status` LABEL → OPEN, and OPEN → LABEL → exit 1, code
   `constraint`, the composed message naming the task, both statuses and
   the fact that LABEL is entered only at creation.
3. `import` with an out-of-vocabulary task status → exit 1, code
   `constraint`, the message carrying `tasks[] row N (task "…")` and the
   seven statuses; siblings for the epic and explicit-story vocabularies
   and for the `epic_criteria` met/evidence pre-check.
4. **The raw-text fallback.** Ruling 5 asks whether a reachable case
   remains. **It does, and it is already pinned in this document**:
   `TC-STORY-25` (`:1240`) and `TC-DIM-10` (`:2988`) pin the
   `stories.blocked` CHECK (`internal/schema/ddl.sql:121`) reached through
   the §8.5 `load` door, which no pre-check in this change touches — so the
   generic `constraint failed: CHECK constraint failed: <predicate>
   (<code>)` shape stays reachable and stays pinned by those two existing
   rows. **No new row is added for the fallback.**

**The entity-reference rows re-pinned:**

- `:1901`, the task matrix's **LABEL row** — its six `X:matrix` cells for
  `set-status` into every other status become `X:verb` with the composed
  message named. The `self` cell and the `reopen` cell are untouched (this
  change moves no `reopen` path and screens no self-edge).
- `:1895`-`:1900` — the `… LABEL` column cell of each of the other six
  rows, `X:matrix` today, becomes `X:verb`.
- `:1895`'s **DONE and WONT-DO cells**, which say "what the binary emits
  today is the driver's raw CHECK text with no composed message at all,
  filed as task **#96**". #96 landed (`requireClosingNote`,
  `internal/verb/tasks.go:966-975`); the sentence is **stale independently
  of this change** and is corrected in the same pass — see "What this
  change does NOT do".
- `:1903-1906`, the closure paragraph under the matrix — the statement
  stands; a clause records that the refusal is now the verb's own.
- **The park matrix, `docs/v0-entity-state-reference.md:1925-1933`** — the
  five `X:check` cells in the `park --why` column, IN-REVIEW (`:1928`,
  which quotes the CHECK verbatim: ``X:check` — `parked = '' OR status IN
  ('OPEN','NEEDS-TRIAGE')``), DONE (`:1930`), WONT-DO (`:1931`), DUPLICATE
  (`:1932`) and LABEL (`:1933`), become `X:verb` with the composed message
  named and the CHECK named as the backstop. The `unpark` column's "the
  CHECK forbids parking here, so the effect already holds; `SS-35`" cells
  are untouched — this change adds no `unpark` guard.
- `SS-26` (`:3845`), whose final sentence reads "The observations above
  stay recorded as what the binary does at the **remaining** pass-through
  sites, which land as their batches touch them; the entry stays live on
  that narrowed gap alone" — **annotated, not rewritten**: the park, LABEL
  and import sites land here, and the entry narrows to the residue the
  `load` door still reaches (`TC-STORY-25` / `TC-DIM-10`).
- `:1792`, the `parked` CHECK the reference quotes verbatim in the E-TASK
  card — a clause that the write door now composes the refusal, the CHECK
  staying the backstop.
- `:663`, the `X:check` legend — "Message shape stated only where §6.3
  shows it or where the schema gives the trigger its own text; otherwise
  `SS-26`" gains the third case: **or where a verb pre-check composes it**,
  `park` being the instance this change lands. The `X:matrix` legend
  (`:662`), which quotes `illegal status transition <OLD> -> <NEW>`, is
  **not** rewritten: the trigger still says exactly that to any writer that
  reaches it, and a clause records that `set-status` no longer does.

## Test obligations

1. **The three composed messages, asserted on the message.** `park` on a
   DONE task, `set-status` LABEL→OPEN, `import` with an out-of-vocabulary
   task status: each exit 1, code `constraint`, and the message asserted in
   full — a message that names the entity but keeps the driver's text is
   the half-fix this change exists to prevent.
2. **No driver text anywhere in the three messages.** Asserted
   **negatively**: the message contains none of `CHECK constraint failed`,
   `constraint failed:`, `illegal status transition`, `(275)`, `(1811)`, or
   any `(` immediately preceded by a digit. This is the assertion that
   fails if a future edit re-wraps the driver error instead of composing.
3. **`park`'s whole refused set, not one member.** `IN-REVIEW`, `DONE`,
   `WONT-DO`, `DUPLICATE` and `LABEL` each refuse; `OPEN` and
   `NEEDS-TRIAGE` each park at exit 0 — one case per status over the closed
   seven, so a predicate that lost a clause is a failure and not a silent
   narrowing.
4. **`park`'s not-found message is byte-identical.** `park` on an id no
   task carries → exit 1, code `not-found`, message `no task #NN` — the
   same bytes as before the change, now spoken by `scanTask`
   (`internal/verb/tasks.go:165`) rather than by the rows-affected sweep
   (`:1190-1192`). Asserted because the layer moved and the observable must
   not.
5. **The LABEL screen in both directions and at every status.** All six
   `set-status <label-row> <other>` edges refuse, and all six
   `set-status <other-status-row> LABEL` edges refuse, each with the
   composed message naming that pair — `TC-TASK-57`'s closure statement,
   re-asserted at the new layer.
6. **The LABEL self-edge is untouched.** `set-status <label-row> LABEL` →
   whatever `TC-TASK-55` (`docs/v0-test-design.md:1525`) records today,
   byte-identical. This is the negative control that separates "compose the
   message" from "move an edge", and it is the one case where a wrong
   predicate would change behaviour rather than wording.
7. **Ordering at `set-status`.** `set-status <label-row> DONE` with no
   `--note` takes the **LABEL** message, not `requireClosingNote`'s, and
   `set-status <label-row> DONE --note n` takes it too — `screenLabelEdge`
   runs before `screenTransitionNote` (`internal/verb/tasks.go:906-908`),
   which is what makes `TC-TASK-15`'s "regardless of trigger order" claim
   survive as a statement about code rather than about SQLite. And
   `set-status <a DONE task> OPEN` still takes the `use-reopen` refusal
   (`:897-905`), the screen above being untouched.
8. **The importer names the row.** One corpus per site with the bad value
   in the **second** row of a **second** entity, so the assertion proves
   the locator's indices are the corpus's 1-based positions and not the
   loop's — the shape `TC-REG-34` already uses for the `criteria[]`
   locator. Asserted for tasks, epics, explicit stories and
   `epic_criteria`.
9. **The importer inserted nothing.** Each import refusal leaves the
   instance byte-identical: no `tasks`, `epics`, `stories` or
   `epic_criteria` row, no `events` row, and the tracked
   `dump.sql`/`STATE.md` pair unchanged. A pre-check that refuses after a
   partial write is worse than the CHECK it replaced.
10. **The positive controls.** Every in-vocabulary status still imports at
    exit 0 — all seven task statuses under `--legacy`, all five epic
    statuses, all six story statuses — and a `met` criterion with real
    evidence still imports. Without these the suite cannot tell this change
    from one that broke `import`'s status handling outright.
11. **The vocabularies equal the DDL.** A Go test extracts the status
    literals of `internal/schema/ddl.sql`'s three enum CHECKs — tasks
    (`:73`), epics (`:43-44`), stories (`:116-117`) — and asserts each set
    equals `statusVocabulary`, `epicStatusVocabulary` and
    `rules.StoryStatuses()` respectively. This is the tie a future §5
    change would otherwise break unnoticed; it is the same obligation
    #188's proposal states for `parkableStatuses` against
    `internal/schema/ddl.sql:83`, and that one is **not duplicated** here.
12. **The backstop is still armed.** The `stories.blocked` CHECK reached
    through the §8.5 `load` door still emits the generic driver shape —
    `TC-STORY-25` (`docs/v0-test-design.md:1240`) and `TC-DIM-10`
    (`:2988`) stay green **unchanged**, and are the proof that this change
    composed three doors rather than muting a class.
13. **Existing rows that must stay green and are NOT rewritten:**
    `TC-TASK-55` (`docs/v0-test-design.md:1525`, the LABEL self-edge),
    `TC-TASK-56` (`:1526`, `reopen` on a LABEL row — a different verb, and
    `docs/v0-entity-state-reference.md:1901` records that its matrix
    refusal never fires), `TC-STORY-25` (`:1240`), `TC-DIM-10` (`:2988`),
    and every `set-status` row that does not involve LABEL.
14. **The txtar layer.** #28's note names "one txtar" carrying the raw
    text. It was **not located at drafting**, so this obligation is stated
    as a search, not as a file: at application time, `grep -rn 'CHECK
    constraint failed\|illegal status transition' internal/cli/testdata/
    test/` and re-pin every hit, or record that there are none.

## What this change does NOT do

- **It does not change any exit code or any `code` token.** Exit 1 and
  `constraint` at all three sites, `not-found` unchanged at `park`'s
  missing-row door. §6.1's own scoping (`docs/v0-spec.md:1636-1638`) makes
  the `message` field the whole of this amendment's surface, and no new
  token is introduced, so the exit/code vocabulary bullet (`:1591-1628`) is
  untouched.
- **It does not change any normative spec sentence.** §6.1's
  constraint-refusal bullet (`docs/v0-spec.md:1629-1648`) already licenses
  these sites by class. The spec takes a **history entry** and nothing else.
- **It does not touch `stories.blocked`.** `TC-STORY-25`
  (`docs/v0-test-design.md:1240`) and `TC-DIM-10` (`:2988`) pin the
  `NOT (status = 'IN-PROGRESS' AND blocked <> '')` CHECK
  (`internal/schema/ddl.sql:121`) reached through the §8.5 `load` door.
  Different table, outside #28's three-site list, and deliberately left as
  the reachable raw-text case — a shared helper that swallowed it would
  close the one door that proves the backstop still speaks.
- **It does not fold `#178`.** `#178` is `rel add`'s own stale-attribution
  row: a `docs/v0-test-design.md` row still calls the second `rel add` an
  `X:check` PRIMARY KEY abort when since commit `5ef9cbf` it is
  `refuseExistingEdge`'s composed pre-check. It is the sibling staleness
  this change's Tier-B re-pins exist to avoid repeating — same failure
  mode, already-landed code, its own task and its own batch. Named, not
  folded; #178 stays OPEN and untouched.
- **It does not touch the LABEL self-edge, `reopen`, or any transition the
  matrix permits.** No edge moves; only messages and the layer that speaks
  them change.
- **It does not add an `unpark` guard.** The park matrix's `unpark` column
  records that "the CHECK forbids parking here, so the effect already
  holds" (`docs/v0-entity-state-reference.md:1928`), so a non-parkable row
  has nothing to unpark and there is no refusal to compose.
- **It does not touch `path_dictionary`'s INSERT**
  (`internal/verb/import_insert.go:412-415`), also raw under
  `//nolint:wrapcheck`. #28's note names tasks, epics and stories; see
  Fork 1.
- **It does not remove a single `//nolint:wrapcheck` return.** Every raw
  path stays as the last-resort account for a writer that is not this door.
- **It does not address the wider ~30 `wrapcheck` sites.** #28's note
  scopes them out explicitly ("a separate scope call") and nothing here
  anticipates their shape.
- **It carries one correction it did not create.** The task matrix's DONE
  and WONT-DO cells (`docs/v0-entity-state-reference.md:1895`) still say
  the binary emits raw CHECK text "filed as task **#96**"; #96 landed. The
  sentence is corrected in the same pass because this change re-reads that
  row, and leaving a known-false sentence in a row being edited is how
  `#178` came to exist. This is a correction, not new scope: no rule, no
  behaviour and no test changes with it.

## Consequences accepted

- **`park` pays a read it did not pay before.** One `SELECT … WHERE id = ?`
  per `park`, a primary-key lookup, to replace a refusal that echoed a
  predicate's source text. `set-status` already pays the same read
  (`internal/verb/tasks.go:891`) and `refuseExistingEdge`
  (`internal/verb/relations.go:184-197`) is the standing precedent for a
  pre-check that reads a row before a write. The alternative — composing
  from the driver's error — means parsing the driver's text, which is the
  thing §6.1 was written to stop depending on.
- **`park`'s `not-found` moves a layer without moving a byte.** `scanTask`
  now speaks it; the #94 rows-affected sweep (`:1190-1192`) stays and
  becomes unreachable in the verb path. Test obligation 4 pins the
  observable; `TC-REG-02` (`docs/v0-test-design.md:3588`) is the row that
  attributes `park`'s `not-found` to the rows-affected sweep specifically,
  and its edit is the one listed in "Riders" above rather than left for the
  applier to find.
- **Fourteen test-design rows and twelve reference cells are re-pinned for
  a change that alters no behaviour.** That is the price of an observable
  message: the documents pin observables, and a document that pins a string
  the tool stopped printing is worse than one that pins nothing. Doing it
  once, in the batch that changes the strings, is what `#178` shows is
  cheaper than doing it later.
- **The importer grows five pre-checks that duplicate what SQLite already
  enforces.** Each one restates a CHECK in Go. Test obligation 11 pins the
  three status vocabularies to the DDL so the two languages cannot drift
  silently; the `epic_criteria` pre-check has no vocabulary to tie and
  relies on the CHECK staying its backstop.
- **One of the five importer pre-checks is unreachable by construction.**
  The materialized-story one (`internal/verb/import_insert.go:687-689`)
  can be reached by no corpus today, because `lastEpisodeStatus`
  (`:755-773`) cannot return a non-vocabulary value. It is dead code with a
  purpose — a guard against a future mapping — and it is stated as such
  rather than counted as coverage.
- **This change is sequenced behind two others.** It cannot apply before
  #188's amendment (which introduces `parkableStatuses`) or before #36's
  (`f102dc4`, already landed at HEAD). A sequencing dependency makes this
  proposal unlandable on its own; it is accepted rather than worked around,
  because a second copy of the parkable domain is exactly the drift #188's
  constant exists to prevent.
- **Two new status vocabularies appear.** `epicStatusVocabulary` in
  `internal/verb` and `rules.StoryStatuses()` in `internal/rules`. Each is
  a slice that exists so a refusal can **print** it, which is the reason
  `statusVocabulary`'s own comment gives for being a slice
  (`internal/verb/tasks.go:690-693`).

## Choices this ruling does not pin

1. **Where `screenLabelEdge` stands relative to `screenTransitionNote`.**
   Drafted **before** it, so `set-status <label-row> DONE` with no `--note`
   takes the LABEL message. The alternative order would make a LABEL row's
   closure refusal about the missing note, which is the less true of the
   two facts. Pinned by test obligation 7 so the choice is visible rather
   than incidental.
2. **Whether `park` reads via `scanTask` or a narrower `SELECT status`.**
   Drafted with `scanTask` (`internal/verb/tasks.go:155-173`), because it
   is the reader `set-status` already uses, it already composes the
   `not-found` refusal with the identical message, and a second narrower
   reader is a second place for the `not-found` shape to drift.
3. **The `stories[] row N` locator's shape.** `internal/verb/import_insert.go:172`
   builds `stories[] row %d` with no identity pair, while `:187` and `:494`
   build `tasks[] row %d (task %q)` and `epics[] row %d (epic %q)`. Drafted
   as `stories[] row %d (story %q/%q)`, extending the story locator to
   match its two siblings and reusing the `%q/%q` pair `story-exists`
   already prints (`:628`). Named because it changes a locator no defect
   asked about.
4. **Whether `TC-TASK-168` stays `char` or becomes `contract`.** Drafted as
   `contract`: the row's whole subject is "no section states a shape, the
   reference records this one", and after this change a shape **is** stated
   for `park`. The alternative keeps the row `char` and re-pins only its
   text, which would leave a `char` row asserting a contracted message.
5. **Whether the import refusals carry `constraint` or `usage`.** Drafted
   `constraint`, because #28's DoD says "code stays `constraint`" and
   because §6.1's rule is about the constraint class. `usage` would be
   defensible — the importer's other corpus refusals carry it
   (`refuseIdentifier`, `internal/verb/import_insert.go:255`) — and would
   change a `code` token at a shipped door. Drafted conservatively as the
   token that does not move.
6. **Whether the LABEL message names the creating door.** Drafted as "the
   LABEL marker status is entered only at **creation**", without naming
   `create --label`, because creation is not the only seat: the reference
   records LABEL as "reachable exactly once, at creation, via `create
   --label` (or `import`)"
   (`docs/v0-entity-state-reference.md:1907`), §5's INSERT paths being
   "deliberately open for import" (`internal/schema/ddl.sql:262-263`). A
   message naming only `create --label` would be narrower than the truth;
   one naming both doors would be long for a fact the caller cannot act on
   from a `set-status` refusal.
7. **Whether the composed `park` message names a repair.** Drafted without
   one: the repair differs by status (`reopen --why` for the three terminal
   ones, nothing for `IN-REVIEW` or `LABEL`), and a message that names a
   verb which will refuse the caller a second time teaches worse than one
   that states the domain.

## Forks for the owner

**Fork 1 — the fifth `import` INSERT site has no status enum, so "the
status pre-check at all five sites" cannot be taken literally.**
`epic_criteria` (`internal/verb/import_insert.go:562-564`) has no status
column at all; its CHECKs are `met IN (0,1)` and `met = 0 OR evidence <>
''` (`internal/schema/ddl.sql:62`, `:64`). Three branches exist. **(a)**
The drafted, conservative one: four status pre-checks plus a met/evidence
pre-check at the fifth, so all five INSERTs stop letting a CHECK speak for
the corpus and each pre-check checks the constraint it actually has.
**(b)** Four sites only, leaving `epic_criteria`'s CHECK raw — smaller, but
leaves a site the batch named. **(c)** All five plus `path_dictionary`'s
INSERT (`internal/verb/import_insert.go:412-415`, also raw under
`//nolint:wrapcheck`): #28's own note names "tasks/epics/stories", so
`path_dictionary` is outside it and (c) is drafted as **excluded**. Named
because (a) does slightly more than #28's note asks and (c) is the boundary
the note draws.

**Fork 2 — the LABEL self-edge, where "compose the message" and "state the
closure" disagree.** `TC-TASK-57` (`docs/v0-test-design.md:1527`) records
the contract as "every `set-status` UPDATE into and out of LABEL → refused
in both directions … LABEL is entered only at creation, so the LABEL row is
a closed component of the machine". `TC-TASK-55` (`:1525`) records that
LABEL→LABEL is **admitted** — the matrix's status-agnostic `OLD.status =
NEW.status` clause covers it without naming LABEL
(`internal/schema/ddl.sql:265`,
`docs/v0-entity-state-reference.md:1903-1906`). Both are true today and
they read as if they contradict. A LABEL screen written to enforce
§5.5.1's sentence literally would refuse the self-edge and **change
behaviour**, turning a `char` row into a red test. The conservative branch,
drafted, exempts the self-edge and composes messages only — this change
alters no edge — and re-pins `TC-TASK-57` with the clause that the
self-edge is outside "into and out of". The alternative closes the LABEL
component fully and would need its own ruling. Named because it is the one
place in this change where the minimal-message reading and the
state-machine reading pick different code, and because #28's DoD ("exit
stays 1, code stays `constraint`, schema backstop stays") is silent on it.

**Fork 3 — `park`'s `not-found` changes which layer speaks it.** Adding a
`scanTask` read before the UPDATE makes `scanTask`'s `not-found` refusal
(`internal/verb/tasks.go:165`) fire where the #94 rows-affected sweep
(`:1190-1192`) fires today. The messages are byte-identical (`"no task %s",
ref.TaskRef(id)` in both), the code is `not-found` in both, and the sweep
stays as the backstop — so nothing observable moves. But `TC-REG-02` is the
rows-affected sweep's own regression row, and #178 is precisely the defect
of a row that still names a layer the code left. The conservative branch,
drafted, keeps the sweep and adds test obligation 4 to pin the observable.
The alternative is to have `park` refuse on the status **without**
`scanTask` (a bare `SELECT status`), which leaves the sweep as the only
`not-found` speaker and adds a second reader instead. Named because either
branch touches a landed regression row's premise, and the owner has ruled
on that class of question before (`#178`).

**Fork 4 — the spec gets a history entry but no normative sentence, which
departs from the other 2026-08-29 landings.** The precedents
`epics-created-at-is-bounded-and-shaped` (`5ea3cb8`) and
`the-dictionary-refuses-a-class-no-reference-can-address` (`f102dc4`, spec
3.102 + test-design 47 + entity-ref 28) each bumped all three documents
with a normative sentence, and this repository's non-negotiable 1 routes
any deviation through an amendment. Against that: §6.1 already states the
rule at the class and says these sites land "as their batches touch them";
`landed-code-clears-its-riders` cleared the rider once with nothing
pending; and commit `5ef9cbf` landed #96's `requireClosingNote` and
`refuseExistingEdge` with **no** spec revision bump at all, its test-design
rows re-pinned later in a different amendment (`a-given-flag-carries-text`,
`812d5ed`). The conservative branch, drafted per the orchestrator's ruling,
is the middle one: a history entry, no normative sentence, riders carrying
the substance. The two alternatives are a normative §6.1 sentence
enumerating the three sites by name — which would make the class rule read
as a list, the thing §6.1's own text argues against ("a convention written
as one door's fix is one the next door does not inherit",
`docs/v0-spec.md:1643-1645`) — and no spec touch at all, on `5ef9cbf`'s
precedent. Named because it is a governance choice, not a technical one.

**Fork 5 — sequencing behind #188, satisfied.** Ruling 3 directs reuse of
`parkableStatuses`, which the #188 amendment introduces. At drafting (HEAD
`0863e57f428d`) it did **not** yet exist in git — the amendment was
proposal-only, mid-application in the working tree by a concurrent agent —
so the dependency was expected to be satisfied before this amendment
applies but was not satisfied in git at drafting. **It has since landed:**
`a-parked-filter-names-only-the-statuses-that-can-be-parked` applied end to
end at `289f7e7` (`git log --oneline -5`), `parkableStatuses` is defined at
`internal/verb/tasks.go:743`, and `TC-REG-37` exists in
`docs/v0-test-design.md:3623`. The Verification section's greps
(`grep -n 'parkableStatuses' internal/verb/tasks.go` and `grep -c
'TC-REG-37' docs/v0-test-design.md`) stay as the applier's precondition — a
re-check at application time rather than trust in this note.

## Evidence anchor

- Task **#28**'s record, quoted in the preamble from the condensed
  transcript of `selftracked show '#28' --json` (a read verb; nothing was
  written to this repository's tracker by this drafting).
- The governing sentence: `docs/v0-spec.md:1629-1648` (via `git show
  HEAD:docs/v0-spec.md`), with its message-only scoping at `:1636-1638`,
  its "as their batches touch them" clause at `:1640-1642` and `:1647-1648`,
  and its stated-at-the-class reasoning at `:1643-1645`. The exit/code
  vocabulary bullet this change does not touch: `:1591-1628`.
- The three raw sites: `internal/verb/tasks.go:1181-1194` (`park`, the
  verbatim `execErr` at `:1184-1186`, the #94 sweep at `:1190-1192`);
  `internal/verb/tasks.go:889-920` (`setStatus`, `scanTask` at `:891`, the
  terminal→OPEN precedent at `:897-905`, `screenTransitionNote` called at
  `:906-908`, the verbatim UPDATE error at `:916-919`);
  `internal/verb/import_insert.go:812-816`, `:455-457`, `:562-564`,
  `:640-642`, `:687-689`.
- The helpers reused: `refuseConstraint`
  (`internal/verb/tasks.go:120-129`), `refuse` (`:117-119`), `scanTask`
  (`:155-173`, its `not-found` at `:165`), `bounded` (`:1265-1274`),
  `statusVocabulary` (`:690-695`), `checkStatusFilter` (`:707-714`) as the
  vocabulary-printing precedent, `requireClosingNote` (`:966-975`) and
  `screenTransitionNote` (`:946-952`) as the composed-message precedent,
  `refuseExistingEdge` (`internal/verb/relations.go:184-197`) as the
  read-before-write precedent, `refuseIdentifier`
  (`internal/verb/import_insert.go:242-257`) and the locators at `:110`,
  `:172`, `:187`, `:494`, `codeConstraint` (`internal/verb/pipeline.go:57`),
  `ref.TaskRef` (`internal/ref/ref.go:180`).
- The constraints: `internal/schema/ddl.sql:83` (`parked`), `:264-270`
  (`tasks_transition`, LABEL in no clause, the self-edge clause at `:265`),
  `:73` (task status enum), `:43-44` (epic status enum), `:116-117` (story
  status enum), `:62` and `:64` (`epic_criteria`'s `met`/`evidence`),
  `:121` (`stories.blocked`, deliberately untouched).
- The vocabularies as they exist today: `internal/verb/tasks.go:20-26` and
  `:690-695`; `internal/verb/epics.go:17-21` (five bare constants, no
  slice); `internal/rules/stories.go:35-42` and `:66-68`
  (`NonTerminalStoryStatuses`, a subset); `internal/verb/stories.go:20-26`
  (the one-definition rule); `internal/verb/import_insert.go:16-22`
  (`taskTerminal`/`epicTerminal`/`storyTerminal`, membership maps and not
  vocabularies) and `:260-266` (`validateTerminal`'s comment asserting a
  check the code does not make).
- The derived story-status path: `internal/verb/import_insert.go:592-596`
  (`worklogStoryStatus`) and `:755-773` (`lastEpisodeStatus`), whose every
  branch returns a story-status constant.
- The rows re-pinned, from `git show HEAD:docs/v0-test-design.md`:
  Tier A `:1477`, `:1485`, `:1668`, `:2992`; Tier B `:1493`, `:1501`,
  `:1509`, `:1517`, `:1519`, `:1520`, `:1521`, `:1522`, `:1523`, `:1524`;
  amended `:1527`; untouched `:1240`, `:1525`, `:1526`, `:2988`. Numbering
  anchors: `:3602` (`TC-REG-36`, highest at drafting), `:3696` (§13
  totals, "1725 cases across 28 section prefixes" as of revision 47),
  `:3729` (the provenance sentence, "seven filed outside the two audits"),
  `:618` (the last revision paragraph), `:3` (the revision line).
- The reference cells, from `git show
  HEAD:docs/v0-entity-state-reference.md`: `:662` (`X:matrix` legend, the
  raw string it quotes — not rewritten), `:663` (`X:check` legend),
  `:1792` (the `parked` CHECK in the E-TASK card), `:1895-1901` (the
  transition matrix, its stale #96 sentence at `:1895` and the LABEL row at
  `:1901`), `:1903-1906` (the closure paragraph), `:1925-1933` (the park
  matrix, its five `X:check` cells at `:1928`, `:1930`, `:1931`, `:1932`,
  `:1933`), `:3845` (`SS-26`), `:454` (the last revision paragraph), `:3`
  (the revision line).
- The precedents: `constraint-refusals-compose-their-messages` (the
  governing convention), `landed-code-clears-its-riders` (the rider
  cleared, convention standing), `epics-created-at-is-bounded-and-shaped`
  (`5ea3cb8`) and `the-dictionary-refuses-a-class-no-reference-can-address`
  (`f102dc4`) for the all-three-documents shape,
  `a-parked-filter-names-only-the-statuses-that-can-be-parked` (`40c6f56`,
  `parkableStatuses`), commit `5ef9cbf` (code landed on the standing
  convention with no spec bump) and `a-given-flag-carries-text` (`812d5ed`,
  the later re-pin of that code's rows).
- The three live repros are reproduced in "Why" above, from a **throwaway**
  tracker under a temporary directory, cleaned up after; nothing was
  written to this repository's own `.selftracked/`.

## Verification

**Sequencing, checked before anything is edited.** This amendment applies
**after** the amendment
`a-parked-filter-names-only-the-statuses-that-can-be-parked` (task #188,
proposal committed `40c6f56`), which introduces `parkableStatuses`, and
**after** #36's amendment (`f102dc4`, already landed at HEAD
`0863e57f428d`). The applier confirms the first with `grep -n
'parkableStatuses' internal/verb/tasks.go` returning the constant's
definition **and** `grep -c 'TC-REG-37' docs/v0-test-design.md` returning
a non-zero count — the code alone is not enough, since at drafting the
constant existed only in an uncommitted working tree (Fork 5).

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0.
2. `go test ./internal/verb/ ./test/...` — exit 0 (the named commands), and
   with them `go test ./internal/cli/... ./internal/rules/...`, the new
   tests named in the output.
3. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed §13 counts quoted in the addendum.
4. `make gates` — exit 0.
5. **The staleness sweep**, recorded in the addendum with its output:
   `grep -rn 'CHECK constraint failed\|illegal status transition' docs/
   internal/cli/testdata/ test/` — every remaining hit accounted for as
   either the deliberately-retained `stories.blocked` fallback
   (`TC-STORY-25`, `TC-DIM-10`, `SS-26`, the `X:matrix` legend at
   `docs/v0-entity-state-reference.md:662`) or a row this change re-pinned.
   Test obligation 14's txtar search is this sweep.
6. **The three live repros**, recorded in the addendum with their exit
   codes, each run on a **throwaway** tracker and never on this
   repository's own: `park` on a DONE task, `set-status` LABEL→OPEN and
   OPEN→LABEL, and `import` of a corpus carrying an out-of-vocabulary task
   status — each exiting **1** with code `constraint` and the composed
   message, where each exits 1 with the driver's text today. Plus the
   controls: `park` on an OPEN task (exit 0), `set-status` LABEL→LABEL
   (unchanged), and an all-valid corpus importing at exit 0.

Tracker evidence a fresh-context reviewer will look for: task **#28** moved
to its terminal status with a `status_note` naming this amendment and the
applying commit; **#178** untouched and still OPEN, per this proposal's own
scoping; a worklog row whose `gate` field carries the exit-0 results of 1–4
above and whose `review` field records the fresh-context re-run; the spec's
revision line (`docs/v0-spec.md:13`) one revision higher with the matching
history entry; and both riders' revision lines and revision-history
paragraphs moved in step.

## Application addendum (2026-08-29)

Recorded at application time, when the proposal's wording met the live
documents. Proposal commit `d5dce38`; applying commit `8886549`, whose file
list is `docs/v0-entity-state-reference.md`, `docs/v0-spec.md`,
`docs/v0-test-design.md`, `internal/rules/stories.go`,
`internal/verb/epics.go`, `internal/verb/import_insert.go`,
`internal/verb/status_vocabularies_test.go`, `internal/verb/tasks.go` and
three new `TC-REG-41`/`-42`/`-43` txtars under `test/e2e/testdata/` — eleven
files, 807 insertions, 62 deletions (`git show --stat 8886549`); bookkeeping
commit `7630cb3` moves task #28 to DONE (`git show --stat 7630cb3`). The
line citations below are the **landed** ones, re-derived from the committed
files rather than trusted from drafting.

1. **`park`'s pre-check landed as drafted**, a `scanTask` read inserted
   before the `UPDATE` inside `parkVerb`'s `Write` closure
   (`internal/verb/tasks.go:1329-1337`), refusing with `"%s is %s and
   cannot be parked: a task carries a parked reason only while it is %s"`
   against `parkableStatuses` (`:794-799`) when the current status is not
   in that allow-list. The `not-found` case still speaks byte-identically —
   Fork 3's conservative branch — `scanTask` now the one that says it
   (`:1329`), the #94 rows-affected sweep staying as the backstop
   `TC-REG-02` was re-pinned to name.
2. **`set-status`'s LABEL screen landed as `screenLabelEdge`**
   (`internal/verb/tasks.go:1081-1099`), refusing any UPDATE into or out of
   LABEL except the self-edge, with `"%s is %s and cannot become %s: the
   LABEL marker status is entered only at creation, and no verb moves a row
   into or out of it"`, standing before `screenTransitionNote` in
   `setStatus`'s body (`:990-994`) so the LABEL message wins over a missing
   `--note` (Fork 2's conservative branch, the self-edge left unscreened
   for `TC-TASK-55`). **One deviation from a straight transcription of the
   draft:** the terminal→OPEN check that used to sit inline in `setStatus`
   was lifted out to its own function, `screenReopenEdge`
   (`internal/verb/tasks.go:1054-1070`), byte-for-byte the same logic —
   `golangci-lint`'s `cyclop` linter (`.golangci.yml:61`, `default: all`
   with no production exclusion for that linter) forced the extraction once
   a third screen joined the two already inline; the function's own doc
   comment records it as "lifted... unchanged when a third joined it."
   This is a mechanical split, not a behaviour change.
3. **The three status vocabularies landed as three package-level slices,
   tied to `ddl.sql` by one test**: `epicStatusVocabulary`
   (`internal/verb/epics.go:26-35`), the pre-existing `statusVocabulary`
   reused for tasks, and `rules.StoryStatuses()`
   (`internal/rules/stories.go:44-61`, returning a fresh slice per call on
   `NonTerminalStoryStatuses`' own reasoning against a mutable global).
   `TestStatusVocabulariesMatchTheSchema`
   (`internal/verb/status_vocabularies_test.go:43-67`) parses each table's
   one status-enum CHECK out of `ddl.sql` and asserts membership **and**
   order against the three vocabularies, alongside the pre-existing
   `TestParkableStatusesMatchTheSchema`.
4. **The four status-carrying INSERT sites and the fifth, non-status site
   share one pre-check helper**, `screenImportStatus`
   (`internal/verb/import_insert.go:15-42`), called from `insertEpics`
   (`:479`), `insertExplicitStories` (`:686`), `materializeStories` (`:745`,
   a defensive assertion, unreachable by any corpus today because
   `lastEpisodeStatus` cannot return a non-vocabulary value, stated as such
   and not counted as coverage) and `insertTasks` (`:870`) — Fork 1's
   conservative branch (a), one pre-check per site rather than four sites
   only or a fifth added for `path_dictionary`. **One deviation from a
   straight transcription of the draft:** the draft's four call sites read
   as four inline checks; the landing shares one function instead, called
   four times with each site's own `where` locator
   (`"tasks[] row %d (task %q)"`, `"epics[] row %d (epic %q)"`,
   `"stories[] row %d (story %q/%q)"`, `"materialized story %q/%q"`) — a
   simplification within the drafted branch, not a different branch. The
   fifth INSERT site, `epic_criteria`, has no status column, so it gets the
   met/evidence pre-check its own `CHECK (met = 0 OR evidence <> '')`
   (`internal/schema/ddl.sql:64`) asks for, inside `insertCriteria`
   (`internal/verb/import_insert.go:593-611`), the epic's own `where`
   locator threaded in as a new parameter so the refusal names the epic
   coordinate together with the criterion's.
5. **`docs/v0-spec.md` revision 3.106 → 3.107, history entry only, no
   normative sentence** (Fork 4's conservative branch): `git show 8886549
   -- docs/v0-spec.md` touches only the status line (`:13`) and the
   revision-history block (`:919-940`); no other line in the file moves.
   The entry states the premise — three raw pass-through sites, #28's own
   note, `park`, `set-status` into/out of LABEL, `import`'s five INSERT
   sites — and what landed: no normative sentence changes, §6.1's
   constraint-refusal rule already covers the class, exit codes and JSON
   `code` tokens are unchanged, and the `stories.blocked` CHECK reached
   through the §8.5 `load` door still emits the generic driver shape as the
   proof the class was not muted.
6. **`docs/v0-test-design.md` revision 51 → 52.** Three rows are added —
   `TC-REG-41`, `TC-REG-42`, `TC-REG-43` (§10) — one per door, each walking
   the whole refused set (park's five non-parkable statuses against the two
   positive controls; all twelve LABEL edges in both directions against the
   self-edge control; all five INSERT sites against their positive
   vocabularies) and each asserting the negative control that no driver
   text (`CHECK constraint failed`, `constraint failed:`, an extended-code
   parenthetical) survives. Fourteen rows named in the proposal are
   re-pinned: `TC-TASK-07`/`-15`/`-168` and `TC-DIM-14` quoted the raw
   string and move to the composed message (`-168` also reclassified `char`
   → `contract`, since §6.1 now states a shape for that door); `TC-TASK-23`,
   `-31`, `-39`, `-47`, `-49`–`-54` attributed the refusal to the matrix
   without quoting it and are re-pinned to the verb screen with the matrix
   named as backstop; `TC-REG-02` gains the clause that `park`'s
   `not-found` is now spoken by `scanTask`, byte-identically, with the
   sweep staying as backstop; `TC-TASK-57` is amended to state the refusal
   is the verb's own and that the LABEL→LABEL self-edge sits outside "into
   and out of". `TC-TASK-55`, `TC-TASK-56`, `TC-STORY-25` and `TC-DIM-10`
   stay untouched, deliberately — the last two are the proof this change
   composed three doors rather than muting a class, since they pin the
   `stories.blocked` CHECK the §8.5 `load` door still reaches raw. **A
   later pass at application found six more rows the proposal's lists had
   left unlisted**, all attributing `park`'s refusal to the raw `parked`
   CHECK — `TC-TASK-67`, `-85`, `-94`, `-103`, `-112` and `TC-DIM-02` — the
   same stale-attribution shape #178 named for a different door, re-pinned
   to the same composed wording as `TC-TASK-168`. §13's counts, recomputed
   by `scripts/check-test-design.py`: **1737 cases** across 28 section
   prefixes — `contract` 1517, `char` 177, `regression` 43, no `pending` row
   left. §13's `regression` provenance paragraph gains task **#28** among
   the rows filed outside the two audits, one of twelve such ids now
   listed (the previous landing, `the-evidence-sink-normalizes-what-it-
   captures`, had left #193 unlisted there; this pass adds both #193 and
   #28 in the same edit).
7. **`docs/v0-entity-state-reference.md` revision 32 → 33.** In §5.5.1's
   transition matrix the twelve `set-status` cells into and out of LABEL —
   the LABEL row's six and the `… LABEL` column of the other six rows —
   move from `X:matrix` to `X:verb` naming `screenLabelEdge`'s composed
   message; the `self` cell and the `reopen` column are untouched. In
   §5.5.2's park matrix the five `X:check` cells of the `park --why` column
   — IN-REVIEW, DONE, WONT-DO, DUPLICATE, LABEL — become `X:verb` naming
   the composed message with the CHECK as backstop; `unpark` is untouched.
   §2's `X:check` legend gains a third case (a verb pre-check that composes
   the shape) without being rewritten — the trigger still says exactly what
   it quotes to any writer that reaches it. `SS-26` is **annotated, not
   rewritten**: it now records that the three sites task #28 named have
   landed, pinned by `TC-REG-41`–`-43`, and narrows its live gap to the
   residue the §8.5 `load` door reaches (the `stories.blocked` CHECK,
   `TC-STORY-25`/`TC-DIM-10`). One correction rides along that this
   amendment did not create: the OPEN row's DONE and WONT-DO cells still
   said the binary emits raw CHECK text "filed as task #96", and #96 landed
   as `requireClosingNote`; the stale sentence is corrected in the same
   pass. No `SS-n`/`T-n` id is added, removed or renumbered.
8. **Fork 1 resolved on the conservative branch (a)**: a pre-check at all
   five INSERT sites — four status vocabularies plus the fifth's
   met/evidence check — rather than four sites only or a sixth added for
   `path_dictionary`.
9. **Fork 2 resolved on the conservative branch**: the LABEL self-edge
   stays unscreened, `TC-TASK-55`'s characterization untouched; this change
   composes messages and moves no edge.
10. **Fork 3 resolved on the conservative branch**: the #94 rows-affected
    sweep stays `park`'s `not-found` backstop; `scanTask` speaks the same
    bytes one layer earlier, and `TC-REG-02` is re-pinned rather than
    rewritten to name the exception.
11. **Fork 4 resolved on the conservative middle branch**: a spec history
    entry with no normative sentence, riders carrying the substance —
    confirmed by the `git show 8886549 -- docs/v0-spec.md` diff scope
    above.
12. **Fork 5 satisfied**: `parkableStatuses` was landed by
    `a-parked-filter-names-only-the-statuses-that-can-be-parked`
    (`289f7e7`) before this amendment applied, confirmed at application by
    a fresh `grep -n 'parkableStatuses' internal/verb/tasks.go` and `grep
    -c 'TC-REG-37' docs/v0-test-design.md` rather than trusted from the
    proposal's own note.

**Verification status.** Every post-condition in "Verification" above was
re-run at application time by a fresh-context reviewer and passed: `go
build ./...`; `go test ./internal/verb/ ./test/... ./internal/cli/...
./internal/rules/...`, the new tests named in the output, including
`TestStatusVocabulariesMatchTheSchema`; `python3
scripts/check-test-design.py --manifest test/expected-fail.txt`, exit 0,
the recomputed §13 counts above (1737 cases, `contract` 1517, `char` 177,
`regression` 43); `scripts/check-doc-links.sh`, exit 0; `make gates`, exit
0. **The staleness sweep** (`grep -rn 'CHECK constraint failed\|illegal
status transition' docs/ internal/cli/testdata/ test/`) accounted for every
remaining hit as either the deliberately-retained `stories.blocked`
fallback (`TC-STORY-25`, `TC-DIM-10`, the `X:matrix` legend) or a row this
change re-pinned. **The three live repros**, each run on a throwaway
tracker and never on this repository's own: `park` on a DONE task exited 1
with code `constraint` and the composed message; `set-status` LABEL→OPEN
and OPEN→LABEL each exited 1 with code `constraint` and the composed
message; `import` of a corpus carrying an out-of-vocabulary task status
exited 1 with code `constraint` naming the row and the vocabulary. The
controls held: `park` on an OPEN task exited 0, `set-status` LABEL→LABEL
was unchanged, and an all-valid corpus imported at exit 0. Independently
verified.

Tracker evidence: task **#28** moved to DONE via the bookkeeping commit
`7630cb3` ("Bookkeeping: #28 DONE — three doors compose the refusal the
driver used to print (independently verified)"); its `status_note` names
the proposal (`d5dce38`) and the applying commit (`8886549`), states spec
3.107 as a history-entry-only revision under §6.1's existing
constraint-refusal rule, test-design rev 52 and entity-ref rev 33, and
records all five owner forks as resolved on their conservative branches:
the met/evidence pre-check landed at the fifth `import` site (Fork 1); the
LABEL self-edge stays exempt (Fork 2); `park`'s `not-found` layer moved
without moving the observable, the #94 sweep unchanged as backstop (Fork
3); the spec took a history entry only (Fork 4); and the `parkableStatuses`
sequencing dependency was satisfied in git before this amendment applied
(Fork 5). The note also states that the fresh-context reviewer re-ran `go
test`, `check-test-design.py`, `check-doc-links.sh` and `make gates`, all
exit 0, plus the three throwaway repros. **#178** stays untouched and OPEN,
per this proposal's own scoping to #28 alone.
