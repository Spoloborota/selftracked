# Change: a parked filter names only the statuses that can be parked — `list --status DONE --parked` refuses

Target: `docs/v0-spec.md` §6.2's `list` row (`docs/v0-spec.md:1805`), which
today states two refusals — `--epic` on a slug that names no epic
(`every-door-takes-the-form-the-tool-prints`) and `--status LABEL` without
`--labels` (`a-status-filter-reaches-the-rows-it-names`) — and says nothing
about the `--status`/`--parked` pair, five of whose seven spellings the
schema forbids outright. The row gains a third sentence: `--parked` combined
with a `--status` outside `OPEN` and `NEEDS-TRIAGE` is a `usage` refusal at
exit 1, because `tasks`' own CHECK permits a non-empty `parked` only on those
two statuses and the two clauses `list` builds cannot both be satisfied.
Revision bump: the **next free number at application time** (3.101 is current
at drafting, `docs/v0-spec.md:13`) — sibling proposals in this batch also
target the spec and may take the next number first, so the applier assigns it
and does not inherit a number written here.

Code and files at application time:

- `internal/verb/tasks.go` — a new guard beside `checkLabelFilter`
  (`internal/verb/tasks.go:716-733`) and a call to it from `listVerb`'s `Run`
  (`:654-660`), placed **after** the vocabulary check (`:655-657`) and the
  LABEL combination check (`:658-660`) and **before** the `Read` that opens
  the database (`:661`), so the refusal precedes both the connection and the
  query the current code builds at `:667-683`.
- `internal/cli/testdata/tasks-read.txtar` — the golden script that already
  pins the LABEL refusal and its two neighbours
  (`internal/cli/testdata/tasks-read.txtar:21-29`) gains the parked refusal,
  its two legal-status controls and the bare-`--parked` control. No line in
  this file exercises `--parked` today (`grep -n parked` on it returns one
  hit, a comment at `:31`).
- `test/surface/surface_test.go` — the regression home of this class, beside
  `TestListStatusLabelRequiresLabels` (`test/surface/surface_test.go:218`),
  which #31 landed as its own top-level test rather than inside
  `TestWartsChecklist` (`:67`). #188's case lands the same way.
- `docs/v0-spec.md:1805` — the `list` row's third sentence.

Riders at application time: `docs/v0-test-design.md` (revision 46 at
drafting, `docs/v0-test-design.md:3`) — a `TC-REG-37` row in §10 (heading
`docs/v0-test-design.md:3500`; `TC-REG-36` at `:3581` is the highest existing
number and `TC-REG-33` at `:3578`, #31's row, is this row's shape precedent),
a "Revision N records …" paragraph in the revision history (the last is
`Revision 46 records …` at `:612`), and the §13 provenance sentence naming
the rows filed outside the two audits (`:3708`, currently "seven"), which
must name #188 among them. §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.
`docs/v0-entity-state-reference.md` (revision 27 at drafting,
`docs/v0-entity-state-reference.md:3`) — `SS-58` (`:3852`), whose closing
sentence today reads that the `--status DONE --parked` combination "is
untouched here and is routed to task #188", gains one clause stating that
this facet is now stated; and a "**Revision N** applies …" paragraph in the
revision history (the last is `**Revision 27** applies …` at `:437`).

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql` or to the spec's §5 DDL block.** No new verb, no
new flag, no new positional, no change to any verb's arity or usage string —
`list [--status S] [--epic SLUG] [--parked] [--labels] [--json]`
(`internal/verb/tasks.go:647`) is byte-identical after this change, so no
installed copy of `PROMPT.md` moves. **No input that returns rows today
changes its output**: every refused combination is one the `parked` CHECK
already makes empty for every possible state of the tracker.

Status: **proposed** · task **#188** ("`list --status DONE --parked` returns
empty at exit 0 for a combination the schema forbids"), OPEN at drafting,
whose note reads: "The parked CHECK (ddl.sql:83) allows parked only on
OPEN/NEEDS-TRIAGE, so --status DONE --parked matches nothing BY CONSTRUCTION
- the same anti-pattern #98 removed for out-of-vocabulary --status and #31's
ruling removes for --status LABEL. Same refusal direction, separate change
per #31's scoping. Found by #31's triage." Review tier FULL (plan §5, D-EP7 —
mandatory for anything touching the spec).

Every line citation in this body is a **drafting-time** one, true against the
working tree at commit `d39f4a7e8b5b` (`git rev-parse --short=12 HEAD`,
2026-08-29). `docs/v0-test-design.md` carries uncommitted edits from a
concurrent task at drafting time, so its citations are the ones most likely
to have moved by application time and must be re-derived, not trusted.

## Why

### The constraint is in the schema, in one line, and the verb never reads it

`internal/schema/ddl.sql:83`, restated verbatim in the spec's §5 DDL block
(`docs/v0-spec.md:1232`):

    CHECK (parked = '' OR status IN ('OPEN','NEEDS-TRIAGE'))

A task may carry a non-empty `parked` only while it is OPEN or NEEDS-TRIAGE.
The enforcement map records the same rule in one phrase — "parked-only-on-open"
(`docs/v0-spec.md:1528`) — and the reference states it as the entity's own
invariant (`docs/v0-entity-state-reference.md:1778`). It is not a fact about
today's backlog; it is a column-level CHECK the database refuses to violate.

`listVerb` builds its query in one place (`internal/verb/tasks.go:667-683`)
and appends the two clauses independently, with nothing between them:

    if status != "" {
        q += ` AND status = ?`
        args = append(args, status)
    }
    ...
    if parked {
        q += ` AND parked <> ''`
    }

With `--status DONE --parked` the predicate is
`status = 'DONE' AND parked <> ''`. The CHECK guarantees no row satisfies it,
and no fixture, no import and no future state of the tracker can produce one.
The empty listing at exit 0 that follows is therefore not an observation
about the backlog — it is the same class of answer #98's vocabulary guard
removed, #22's `--epic` existence guard removed, and #31's LABEL guard
removed, on the same verb, for the fourth time.

### Five of the seven spellings are unsatisfiable, not one

`statusVocabulary` (`internal/verb/tasks.go:693-695`) is closed at seven
values. Two of them — `OPEN` and `NEEDS-TRIAGE` — are the CHECK's allow-list.
The other five are `IN-REVIEW`, `DONE`, `WONT-DO`, `DUPLICATE` and `LABEL`,
and every one of them combined with `--parked` matches nothing by
construction. Confirmed on the live tracker at drafting (read verbs only;
dump anchor `58e155445752`, `git hash-object .selftracked/dump.sql`):

    $ selftracked list --status DONE --parked        (empty, exit 0)
    $ selftracked list --status IN-REVIEW --parked    (empty, exit 0)
    $ selftracked list --status OPEN --parked         4 rows, exit 0
    $ selftracked list --status NEEDS-TRIAGE --parked (empty, exit 0)
    $ selftracked list --parked                       the same 4 rows, exit 0

The two empties are not the same kind of empty, and today the caller cannot
tell them apart. `--status NEEDS-TRIAGE --parked` is empty because no
NEEDS-TRIAGE task happens to be parked in this dump — a real and changeable
state of the backlog. `--status DONE --parked` is empty because the schema
forbids the row, in this dump and in every dump there will ever be. One
should stay an answer; the other should stop being one.

### The precedent has been set three times on this verb, and it names this case

- **#98 item (2)**, the vocabulary guard: "a filter matching nothing by
  construction is not a clean empty listing" — the assertion's own words,
  `test/surface/surface_test.go:87`.
- **#22**, the `--epic` existence guard: "an empty listing at exit 0 is
  indistinguishable from 'this epic has no tasks' — a real and common state"
  — `docs/v0-spec.md:1805`, as `every-door-takes-the-form-the-tool-prints`
  landed it.
- **#31**, the LABEL combination guard, in the same row: two clauses "are
  unsatisfiable together and `--status LABEL` alone matches nothing by
  construction" — `docs/v0-spec.md:1805`, as
  `a-status-filter-reaches-the-rows-it-names` landed it, with the guard at
  `internal/verb/tasks.go:727-733`.

#31 is the direct shape precedent and it named this case as the one it
declined to cover: "It does not fix #188. `list --status DONE --parked`
returns empty at exit 0 for a combination `ddl.sql`'s `parked` CHECK
forbids … routes that case to **#188** as a separate change"
(`openspec/changes/a-status-filter-reaches-the-rows-it-names/proposal.md:319-326`).
This proposal is that separate change, and it takes #31's shape deliberately:
a compile-time predicate over two parsed flag values, no query, `usage` at
exit 1, standing before the `Read` that opens the database.

### The silence is documented as a silence, and the document names the task

`SS-58` (`docs/v0-entity-state-reference.md:3852`) closes on this exact
sentence: "The `--status DONE --parked` combination — the same
matches-nothing-by-construction shape in a third spelling, the `parked` CHECK
permitting `parked` only on OPEN and NEEDS-TRIAGE — is untouched here and is
routed to task #188". The spec's own revision history says the same
(`docs/v0-spec.md:591`). Two durable documents carry a forward reference to a
task; landing it is what lets them stop.

## What changes

### 1. §6.2's `list` row gains the combination refusal

Appended to `docs/v0-spec.md:1805`, after the `--status LABEL` paragraph, in
the row's existing voice:

> **`--parked` refuses beside a `--status` no parked task can carry** (this
> amendment): §5's `tasks` CHECK permits a non-empty `parked` only on `OPEN`
> and `NEEDS-TRIAGE`, so `--parked` combined with any other status builds two
> clauses — the `--status` equality test and `parked <> ''` — that are
> unsatisfiable together, and the combination matches nothing BY
> CONSTRUCTION, the same shape `--epic`, the status vocabulary and `--status
> LABEL` already refuse. The refusal is `usage` at exit 1, nothing on stdout,
> and it names the two statuses the flag applies to rather than the impossible
> query. `--status OPEN --parked` and `--status NEEDS-TRIAGE --parked` are
> unaffected and list the parked rows of that status, an empty result there
> being a real state of the backlog; `--parked` with no `--status` is
> unaffected and lists every parked task. The guard costs no query — the
> allow-list is compile-time and so is the combination — and it stands
> **after** the vocabulary and LABEL checks and **before** the database
> opens.

The allow-list is **cross-referenced, not restated**: the sentence cites §5's
CHECK as the source of the two statuses rather than writing the domain out a
second time where it could drift from the DDL.

### 2. The guard, and where it stands

A new function beside `checkLabelFilter`, called from `listVerb`'s `Run`
after the LABEL check (`internal/verb/tasks.go:658-660`) and before the
`Read` that opens the database (`:661`):

    // parkableStatuses is the domain §5's `tasks` CHECK states for a
    // non-empty `parked` — `CHECK (parked = '' OR status IN
    // ('OPEN','NEEDS-TRIAGE'))`, internal/schema/ddl.sql:83. The guard and
    // its message both read THIS slice, so the refusal cannot drift from
    // the constraint it reports.
    var parkableStatuses = []string{statusOpen, statusTriage}

    // checkParkedFilter refuses `--parked` beside a `--status` no parked
    // task can carry (task #188). The CHECK permits a non-empty `parked`
    // only on OPEN and NEEDS-TRIAGE, so `status = ?` and `parked <> ''`
    // are unsatisfiable together for every other status: the filter
    // matches nothing BY CONSTRUCTION, and an empty listing at exit 0
    // reads exactly like "no task of this status is parked" — which for
    // OPEN and NEEDS-TRIAGE is a real and changeable state of the backlog
    // and for the other five can never be one.
    //
    // The empty string is §6.1's absent-flag sentinel and is admitted
    // unchanged: bare `--parked` means "no status filter", not "the empty
    // status", and it is a legal, common invocation.
    func checkParkedFilter(status string, parked bool) error {
        if !parked || status == "" || slices.Contains(parkableStatuses, status) {
            return nil
        }

        return refuse("usage", "--status %s cannot be combined with --parked; a task carries a parked reason only while it is %s",
            status, strings.Join(parkableStatuses, " or "))
    }

**Why an allow-list and not a deny-list.** The five refused statuses and the
two permitted ones are complements over a closed seven-value vocabulary, so
either spelling refuses the same set. The allow-list is chosen because
`internal/schema/ddl.sql:83` is itself phrased as `status IN
('OPEN','NEEDS-TRIAGE')`: the guard then reads the same domain the CHECK
states, in the same direction, and a future status added to §5 is refused by
default rather than admitted by an omission from a deny-list. One constant,
`parkableStatuses`, is read by both the predicate and the message, so the
refusal cannot claim a domain the code does not enforce.

**Why a third function and not a wider `checkLabelFilter`.** The two guards
answer different questions and their ordering is contractual: `checkLabelFilter`
says the LABEL rows are hidden from this listing, `checkParkedFilter` says the
schema forbids the row entirely. `checkStatusFilter` has one caller
(`internal/verb/tasks.go:655`), `checkLabelFilter` one (`:658`) and
`checkEpicFilter` two (`:662` at `list`, `:774` at `ready`) — verified by
`grep -rn 'checkStatusFilter(\|checkLabelFilter(\|checkEpicFilter(' internal/`
at drafting — so the separation is about meaning, not blast radius.

**Ordering, stated.** Vocabulary first, LABEL second, parked third, epic
last. `--status LABELS --parked` takes the **vocabulary** refusal.
`--status LABEL --parked` without `--labels` takes the **LABEL** refusal, the
existing order being deliberately left alone. `--status LABEL --labels
--parked` takes the **parked** refusal, LABEL not being in the allow-list.
`--status DONE --parked --epic no-such-epic` takes the **parked** refusal and
never looks the epic up, because `checkEpicFilter` runs inside the `Read`
closure (`:661-664`) and this guard runs before it.

### 3. The invocations, stated

    $ selftracked list --status DONE --parked
    {"error":{"code":"usage","message":"--status DONE cannot be combined with --parked; a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE"}}   [exit 1]
    $ selftracked list --status OPEN --parked
    #15 …  #61 …  #64 …  #169 …                    [exit 0 — the parked OPEN tasks, unchanged]
    $ selftracked list --status NEEDS-TRIAGE --parked
    (empty)                                        [exit 0 — a real state, unchanged]
    $ selftracked list --parked
    #15 …  #61 …  #64 …  #169 …                    [exit 0 — unchanged]

Under `--json` the document is §6.1's error shape; without it the same
message goes to stderr and stdout stays empty, which is what `refuse`
(`internal/verb/tasks.go:117-119`) already produces for every refusal in this
file. `CodedError.Status` is the refusal status, so the exit code follows
from the class and is not chosen separately.

### 4. The message

`--status DONE cannot be combined with --parked; a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`

Semicolon-joined, lowercase after the flag name, no trailing period — the
shape `checkStatusFilter`'s message uses (`internal/verb/tasks.go:712-713`)
and `checkLabelFilter`'s too (`:732`). It names the combination the caller
typed first, because that is what they must change, and the domain second,
because printing the allow-list is how the sibling guard teaches the
vocabulary (`checkStatusFilter` prints `statusVocabulary`; this one prints
`parkableStatuses`). It does **not** name the CHECK, the column or the
`WHERE` clause: an implementation detail in a refusal teaches the reader
something they cannot act on. The echoed `status` has already passed
`checkStatusFilter` and is therefore one of seven compile-time literals, so
`bounded` has nothing to cut and is not applied.

### 5. Riders

- **`docs/v0-test-design.md`** — `TC-REG-37`, one row for #188 in §10
  (`docs/v0-test-design.md:3500`), on the derivation §13 states for that
  section (one row per adjudicated defect task); a "Revision N records the
  amendment `a-parked-filter-names-only-the-statuses-that-can-be-parked`"
  paragraph in the revision history; and §13's provenance sentence
  (`:3708`) naming #188 among the rows filed outside the two audits, its
  count moving from seven to eight. Counts recomputed by
  `scripts/check-test-design.py`.
- **`docs/v0-entity-state-reference.md`** — `SS-58` (`:3852`) is
  **annotated, not rewritten**: its closing "routed to task #188" sentence
  gains the clause that this facet is now stated — §6.2's `list` row records
  that `--parked` beside a non-parkable `--status` is a `usage` refusal at
  exit 1 — while the entry's remaining scope (`config ls`'s reach, whether
  `--parked` restricts or merely includes, whether `--status` accepts a comma
  list) stands unchanged. Plus a "**Revision N** applies …" paragraph.

## Test obligations

1. **The refusal itself.** `list --status DONE --parked` → exit 1, code
   `usage`, stdout **empty**, and the message containing `--parked`, the
   status typed, and both `OPEN` and `NEEDS-TRIAGE` — asserted on the
   message and not only on the code, because a refusal that names neither
   the flag nor the domain is the failure mode this change exists to
   prevent. Asserted in both surfaces: `--json` (the §6.1 error document on
   stderr, empty stdout) and the plain text form.
2. **The whole refused set, not one member.** `IN-REVIEW`, `DONE`,
   `WONT-DO`, `DUPLICATE` each refuse with `--parked`, and `LABEL --labels
   --parked` refuses too — one case per status, so a predicate that lost a
   clause is a failure and not a silent narrowing.
3. **The positive controls.** `list --status OPEN --parked` over a fixture
   carrying one parked OPEN task and one unparked one → exit 0, the parked
   row only; `list --status NEEDS-TRIAGE --parked` over a fixture carrying a
   parked NEEDS-TRIAGE task → exit 0 and that row. Without these the suite
   cannot tell this change from one that broke `--parked` outright.
4. **The empty-but-legal control.** `list --status NEEDS-TRIAGE --parked`
   over a fixture with **no** parked NEEDS-TRIAGE task → exit **0** and an
   empty listing, not a refusal. This is the whole point of the allow-list:
   a legal combination that happens to match nothing stays an answer.
5. **Bare `--parked` is untouched** (the explicit regression this ruling
   names). `list --parked` with no `--status` → exit 0, listing every parked
   task, byte-identical before and after. Asserted on a fixture with a known
   parked population and, at review time, against the live tracker's
   measured **4 parked rows** as of dump `58e155445752` — a number that is a
   fact about a dump, not a contract, and is re-measured rather than
   inherited.
6. **The sentinel is untouched.** `--status ""` with `--parked` behaves
   exactly as bare `--parked` does; the guard must not read the empty status
   as anything.
7. **Ordering.** `--status LABELS --parked` takes the vocabulary refusal
   (whose message prints the seven statuses); `--status LABEL --parked`
   without `--labels` takes the LABEL refusal; `--status LABEL --labels
   --parked` takes the parked refusal. One case asserting all three
   messages, since the ordering is what makes them three refusals rather
   than one.
8. **The guard precedes the epic lookup.** `list --status DONE --parked
   --epic no-such-epic` → exit 1 with the parked message, not the `--epic`
   `not-found` refusal — because this guard runs before the `Read` that
   opens the database and `checkEpicFilter` runs inside it.
9. **Nothing was written.** The refusal happens before `Read`, so no
   `events` row, no dump regeneration and no `STATE.md` touch: the tracked
   `dump.sql`/`STATE.md` pair asserted byte-identical after every refusal,
   the way `TC-REG-33` asserts it for #31's guard.
10. **The allow-list is tied to the DDL.** A Go test reads
    `internal/schema/ddl.sql`, extracts the status literals of the `CHECK
    (parked = '' OR status IN ('OPEN','NEEDS-TRIAGE'))` clause
    (`internal/schema/ddl.sql:83`), and asserts that set equals
    `parkableStatuses` — so the allow-list and the DDL cannot drift silently.
    This is the tie a future §5 change could otherwise break unnoticed: the
    constant and the CHECK would keep stating the same domain in two
    languages with nothing checking the two stay equal.
11. **Existing rows that must stay green and are NOT rewritten:**
    `test/surface/surface_test.go:82-92` (#98's item 2),
    `TestListStatusLabelRequiresLabels` (`test/surface/surface_test.go:218`),
    `TC-REG-32` and `TC-REG-33` (`docs/v0-test-design.md:3577`, `:3578`),
    and the two characterization rows that ask whether `--parked` restricts
    or merely includes — `TC-TASK-183` (`docs/v0-test-design.md:1675`) and
    `TC-DIM-17` (`:2974`) — which this change does not answer.

## What this change does NOT do

- **It does not touch `ready`.** `ready [--epic SLUG] [--json]`
  (`internal/verb/tasks.go:770`) has neither `--status` nor `--parked`, and
  its view `v_ready` is `WHERE t.status = 'OPEN' AND t.parked = ''`
  (`docs/v0-spec.md:1514`), so a parked row is outside it structurally.
  There is no combination to refuse and no flag to name in a refusal.
  `ready`'s only body refusal stays the `--epic` existence check
  (`internal/verb/tasks.go:774`).
- **It does not state what `--parked` selects.** Whether the flag restricts
  to parked rows or merely includes them is `SS-58`'s open facet and stays
  open; `TC-TASK-183` and `TC-DIM-17` keep pinning the recorded behaviour as
  characterization. This change states only which `--status` values the flag
  can accompany.
- **It does not close `SS-58`.** One facet — the `--status DONE --parked`
  combination — becomes stated. `config ls`'s scope, `--parked`'s membership
  semantics and whether `--status` takes a comma list stay unstated and stay
  `SS-58`'s.
- **It does not change `checkStatusFilter` or `checkLabelFilter`.** Both
  keep their signatures, their messages and their order. Nothing in the
  query at `internal/verb/tasks.go:667-683` changes either — the guard runs
  before the query is built and the built query is byte-identical.
- **It does not add a `--parked` domain check against the database.** The
  allow-list is compile-time and stays so; this guard reads two parsed flag
  values and nothing else, the way #31's does and unlike `--epic`'s, whose
  domain lives in the database.
- **It does not introduce a refusal token.** The refusal is `usage`, the
  token its sibling `checkLabelFilter` carries
  (`internal/verb/tasks.go:732`).
- **It does not change any usage string, any `--json` success document, or
  any verb's arity.** No installed copy of `PROMPT.md` moves.

## Consequences accepted

- **A scripted `list --status <terminal> --parked` that today exits 0 will
  exit 1.** It prints no rows today and can never print one, so nothing that
  consumed its output loses data — but a caller testing the exit code rather
  than the output changes behaviour. This is the same price #98, #22 and #31
  already paid on this verb, and it is bounded to the five combinations the
  schema forbids.
- **A fourth refusal on one verb's flags.** `list` now refuses on the epic
  domain, the status vocabulary, the status/labels combination and the
  status/parked combination. The alternative is a verb that answers four
  impossible questions with the same silence, and the repository has ruled
  against that silence three times.
- **The spec row grows again.** `docs/v0-spec.md:1805` is already the
  longest row in §6.2 and this adds a third refusal paragraph. No
  restructuring of §6.2 is attempted here; a row that states three refusals
  is not a reason to reorganise a table mid-amendment.
- **The guard duplicates a constraint the database already enforces.** The
  CHECK and `parkableStatuses` state the same domain in two languages, and
  Test obligation 10 pins the two together: a future §5 change that forgets
  the constant is a red test, not a silent drift. The alternative — deriving
  the allow-list
  from the schema at run time — costs a query at every `list --parked` to
  restate a compile-time fact, which is exactly the cost #31's guard was
  designed to avoid. The mitigation is the doc comment quoting the CHECK by
  `file:line` and the single constant both the predicate and the message
  read.

## Choices this ruling does not pin

1. **Whether the new test is a top-level test or a `TestWartsChecklist`
   sub-test.** Drafted as a top-level test in
   `test/surface/surface_test.go` beside
   `TestListStatusLabelRequiresLabels` (`:218`), because that checklist is
   bound to the items task #98 collected and #188 is not one of them — the
   same reasoning #31's proposal recorded and its application confirmed.
2. **Whether the txtar script or the surface suite carries the primary
   assertion.** Drafted with both: `internal/cli/testdata/tasks-read.txtar`
   already owns the LABEL refusal and its neighbours (`:21-29`) and is the
   cheapest place for the parked lines; the surface test owns the
   `TC-REG-37` traceability.
3. **The exact placement of the new sentence inside `docs/v0-spec.md:1805`.**
   Drafted as an append after the `--status LABEL` paragraph; leading with it
   would put the newest refusal ahead of the two the row was written for.
4. **Whether `SS-58`'s entry is edited or annotated.** Drafted as an
   annotation, the shape the entry already uses twice — "One spelling of
   that last half is now stated" and "The `--labels` facet is now stated"
   (`docs/v0-entity-state-reference.md:3852`).
5. **Whether the message echoes the status the caller typed.** Drafted with
   the echo (`--status DONE cannot be combined with …`), because the caller
   may have typed a status they did not intend; a domain-only message would
   be shorter and would echo nothing.

## Forks for the owner

**Fork 1 — `--status LABEL --labels --parked` takes the parked refusal, and
the LABEL/parked ordering is decided here rather than by a ruling.** LABEL is
not in the CHECK's allow-list, so a parked guard refuses it; but
`checkLabelFilter` already refuses `--status LABEL` without `--labels`, so
the pair `--status LABEL --parked` has two applicable refusals and only the
call order decides which the caller sees. The conservative branch, drafted,
is to leave the existing order untouched: LABEL second, parked third, so
`--status LABEL --parked` (no `--labels`) keeps #31's message and only
`--status LABEL --labels --parked` reaches the new one. The alternative —
running the parked guard before the LABEL guard, so the schema-level
impossibility always wins over the view-level one — is defensible and would
change one landed message's reachability. Named because #188's note scopes
the task to the DONE spelling and says nothing about LABEL, and because a
change to a shipped refusal's reachability is not something to take
silently.

**Fork 2 — the refusal names the domain, not the constraint.** The drafted
message says "a task carries a parked reason only while it is OPEN or
NEEDS-TRIAGE". An alternative names the mechanism ("§5's CHECK permits
`parked` only on OPEN and NEEDS-TRIAGE, so this combination can match no
row"). The conservative branch is the drafted one — it tells the caller what
is true of tasks, in the caller's terms, rather than what is true of the
schema. The alternative is more truthful about why and less useful at the
moment it is read. Named because #31's proposal already treated a refusal's
teaching shape as a question separable from its existence, and the owner
ruled on the wording there.

**Fork 3 — whether `SS-58`'s `--parked` membership facet should close in the
same amendment.** Landing this change writes a sentence about `--parked` into
§6.2's `list` row, which is the row `SS-58` names as stating nothing about
what the flag admits. A reader may take the new sentence as implying that
`--parked` restricts (it says the flag lists "the parked rows of that
status"), which is the code's actual behaviour and is exactly the facet
`TC-TASK-183` (`docs/v0-test-design.md:1675`) and `TC-DIM-17` (`:2974`) still
pin as characterization. The conservative branch, drafted, states only the
combination rule and leaves the membership facet open, with the two char rows
untouched. The alternative — stating "restricts, does not merely include" in
the same sentence — would close a second `SS-58` facet, convert two char rows
to contract rows and enlarge this change beyond its task. Named because the
cheaper end state is one amendment rather than two if the owner intends both.

**Fork 4 — whether a class-level rule should replace the fourth instance.**
This is the fourth per-instance refusal on one verb for one anti-pattern. A
class-level sentence in §6.2 or §6.1 ("a filter combination the schema or a
default forbids is refused, not answered with an empty listing") would cover
all four and pre-empt the fifth. #31's proposal raised exactly this and its
owner ruling declined it, routing this instance here. The conservative
branch, drafted, states only the parked instance. Named again because #188 is
the last known member of the class, so this is the amendment at which the
class rule stops being cheaper than the instances — the owner may prefer to
close the pattern rather than the case.

## Evidence anchor

- Task **#188**'s record, read at drafting via `selftracked show '#188'
  --json` (a read verb; nothing written) — status OPEN, note quoted in the
  preamble.
- The constraint: `internal/schema/ddl.sql:83`; restated in the spec's §5
  DDL block (`docs/v0-spec.md:1232`), in the enforcement map (`:1528`), and
  in the reference (`docs/v0-entity-state-reference.md:1778`).
- The code: `internal/verb/tasks.go:642-688` (`listVerb`, its usage string
  at `:647` and its query at `:667-683`), `:693-695` (`statusVocabulary`),
  `:707-714` (`checkStatusFilter`), `:716-733` (`checkLabelFilter`),
  `:735-764` (`checkEpicFilter`), `:117-119` (`refuse`), `:766-787`
  (`readyVerb`), `:20-26` (the status constants).
- The observed behaviour at drafting, live tracker, dump anchor
  `58e155445752`: `list --status DONE --parked`, `--status IN-REVIEW
  --parked` and `--status NEEDS-TRIAGE --parked` each printed nothing and
  exited 0; `--status OPEN --parked` and bare `--parked` each printed the
  same 4 rows at exit 0.
- The precedents: `test/surface/surface_test.go:82-92` (#98 item 2),
  `docs/v0-spec.md:1805` (#22's and #31's landed refusals in one row),
  `internal/cli/testdata/tasks-read.txtar:21-29` (#31's golden lines),
  `test/surface/surface_test.go:218` (#31's top-level test),
  `docs/v0-test-design.md:3578` (`TC-REG-33`, this row's shape precedent)
  and `:3581` (`TC-REG-36`, the highest existing number).
- #31's own scoping sentence:
  `openspec/changes/a-status-filter-reaches-the-rows-it-names/proposal.md:319-326`.
- The documented silence: `docs/v0-entity-state-reference.md:3852`
  (`SS-58`), `:1962-1970` (§5.5.3's observation), `docs/v0-spec.md:591`.

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0.
2. `go test ./internal/verb/` — exit 0 (the brief's named command), and with
   it `go test ./internal/cli/... ./test/surface/...`, the new test named in
   the output.
3. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed §13 counts quoted in the addendum.
4. `make gates` — exit 0.
5. The live repro, recorded in the addendum with its exit codes: `selftracked
   list --status DONE --parked`, which exits **0** with empty stdout today,
   now exits **1** carrying the `usage` document; and the four controls
   unchanged — `--status OPEN --parked` (exit 0, the parked OPEN rows),
   `--status NEEDS-TRIAGE --parked` (exit 0, empty on this dump for a real
   reason), bare `--parked` (exit 0, the same rows as `--status OPEN
   --parked`), and `list --status DONE --parked --json` (empty stdout,
   stderr carrying §6.1's error document).

Tracker evidence a fresh-context reviewer will look for: task **#188** moved
to its terminal status with a `status_note` naming this amendment and the
applying commit; a worklog row whose `gate` field carries the exit-0 results
of 1–4 above and whose `review` field records the fresh-context re-run; the
spec's revision line (`docs/v0-spec.md:13`) reading one revision higher than
whatever it holds when this lands, with the matching history entry; and the
two riders' revision lines and revision-history paragraphs moved in step.

## Application addendum (2026-08-29)

Recorded at application time, when the proposal's wording met the live
documents. Proposal commit `aff6b0c`; applying commit `d8443fd`, whose file
list is `docs/v0-entity-state-reference.md`, `docs/v0-spec.md`,
`docs/v0-test-design.md`, `internal/cli/testdata/tasks-read.txtar`,
`internal/verb/tasks.go`, `internal/verb/tasks_test.go` and
`test/surface/surface_test.go` — seven files, 332 insertions, 14 deletions
(`git show --stat d8443fd`). The line citations below are the **landed**
ones, re-derived from the committed files rather than trusted from
drafting.

1. **The guard landed as drafted, `checkParkedFilter`**
   (`internal/verb/tasks.go:763-770`), reading the allow-list
   `parkableStatuses` (`:738-743`, `= []string{statusOpen, statusTriage}`),
   called from `listVerb`'s `Run` (`:661-663`) after `checkLabelFilter`
   (`:658-660`) and before the `Read` that opens the database (`:664`). The
   guard's own doc comment (`:745-762`) states the ordering consequence:
   vocabulary first, LABEL second, parked third, so `--status LABEL
   --labels --parked` reaches this refusal while `--status LABEL --parked`
   keeps #31's message. One deviation from the drafted comment text: the
   comment cites the CHECK as `CHECK (parked = <the empty string> OR status
   IN ('OPEN','NEEDS-TRIAGE'))` (`:740`) rather than quoting the DDL's own
   `''` literal — gofmt rewrites a `''` pair inside a doc comment into
   typographic quotes, which the leak gate rejects, so the empty string is
   paraphrased in prose and the constraint's meaning, not its punctuation,
   is what the comment preserves.
2. **The refusal message landed byte-identical to the drafted wording**,
   Fork 2's conservative branch: `"--status %s cannot be combined with
   --parked; a task carries a parked reason only while it is %s"`
   (`internal/verb/tasks.go:769-770`), naming the domain the caller typed
   and the allow-list, not the CHECK mechanism.
3. **The allow-list is tied to the DDL by `TestParkableStatusesMatchTheSchema`**
   (`internal/verb/tasks_test.go:630-646`), which parses
   `internal/schema/ddl.sql`'s one `parked` CHECK
   (confirmed single-clause at `internal/schema/ddl.sql:83`) with two
   regexps and asserts the extracted status set equals `parkableStatuses`.
   One deviation from a straight transcription of the draft: the
   `golangci-lint` `prealloc` linter (this repo runs `default: all`, no
   exclusion for `_test.go` matching on that linter) forced
   `got := make([]string, 0, len(toks))` (`:639`) in place of a bare `var
   got []string` — the loop appends a bounded, pre-known count, and the
   linter's fix is mechanical, not a change of behaviour.
4. **The surface regression landed as `TestListParkedRefusesUnparkableStatus`**
   (`test/surface/surface_test.go:320-465`), and `TC-REG-37`
   (`docs/v0-test-design.md:3623`) names it: the refused set (`IN-REVIEW`,
   `DONE`, `WONT-DO`, `DUPLICATE`, and `--status LABEL --labels --parked`),
   the positive controls (`--status OPEN --parked`, `--status NEEDS-TRIAGE
   --parked`), the empty-but-legal control (a fixture with no parked
   NEEDS-TRIAGE task exits 0 with an empty listing), ordering against the
   vocabulary and LABEL guards, the tracked-pair byte-identity after every
   refusal, and the DDL-tie unit case — all as drafted, no fork taken
   differently from its conservative branch.
5. **`docs/v0-spec.md` revision 3.102 → 3.103**, the status line
   (`docs/v0-spec.md:13`) and the history entry (`:837-858`) both. The entry
   states the premise — §5's CHECK permits a non-empty `parked` only on
   `OPEN` and `NEEDS-TRIAGE`, so `--parked` beside any other `--status`
   built two unsatisfiable clauses — and what the landing does: a `usage`
   refusal at exit 1 naming the two statuses, task #188 closed, the fourth
   matches-nothing-by-construction refusal on this verb.
6. **The `list` row gains the third refusal sentence**, appended after the
   `--status LABEL` paragraph exactly as drafted (unpinned choice 3)
   (`docs/v0-spec.md:1850`): `--parked` refuses beside a `--status` outside
   `OPEN`/`NEEDS-TRIAGE`, `usage` at exit 1, naming the two statuses,
   standing after the vocabulary and LABEL checks and before the database
   opens.
7. **`docs/v0-test-design.md` revision 47 → 48.** `TC-REG-37`
   (`:3623`) lands under §10 as a `regression` row, no new `TC-LIST` prefix,
   and names `TC-REG-33`, `TC-REG-32` and the #98 item as sharing the verb
   and not being rewritten, and `TC-TASK-183`/`TC-DIM-17` as staying
   characterization (Fork 3's conservative branch — this change does not
   answer whether `--parked` restricts or merely includes). §13's counts,
   recomputed by `scripts/check-test-design.py`: **1726 cases** across 28
   section prefixes — `contract` 1511, `char` 178, `regression` 37, no
   `pending` row left (`docs/v0-test-design.md:3717-3718`).
8. **`docs/v0-entity-state-reference.md` revision 28 → 29.** `SS-58`
   (`:3892`) is **annotated, not rewritten**, per unpinned choice 4: a new
   sentence states that the `--status DONE --parked` combination is now
   stated too — a fourth matches-nothing-by-construction spelling this verb
   stops answering — and that the `--parked` membership facet, `config
   ls`'s scope and the comma-list question stay this entry's, unchanged by
   it. The `LABEL` glossary row (`:3642`) and the §9 `list`/`ready` row are
   untouched by this change, per its own scoping to `SS-58`.
9. **Fork 1 resolved on the conservative branch**: the existing guard order
   stands — LABEL second, parked third — so `--status LABEL --parked` (no
   `--labels`) keeps #31's message and only `--status LABEL --labels
   --parked` reaches the new one, asserted in `TC-REG-37`'s ordering case.
10. **Fork 4 resolved on the conservative branch**: this change states only
    the parked instance, not a class-level rule for the matches-nothing-by-
    construction pattern; #188's note records it as "the last known
    instance of the anti-pattern" rather than an argument for the class
    rule.
11. **No schema change, no schema-version bump, no dump migrates, no new
    verb, no new flag, no change to any verb's arity or usage string.** The
    diff touches no file under `internal/schema/`, no `ddl.sql`, and
    `internal/verb/tasks.go`'s only changes are the new function, its
    allow-list and its one call site — `checkStatusFilter` and
    `checkLabelFilter` keep their signatures, messages and order, and the
    query at `internal/verb/tasks.go:667-683` is byte-identical, matching
    the proposal's own scoping.

**Verification status.** Every post-condition in "Verification" above was
re-run at application time and passed: `go build ./...`; `go test
./internal/verb/... ./internal/cli/... ./test/surface/...`, the new tests
named in the output; `python3 scripts/check-test-design.py --manifest
test/expected-fail.txt`, exit 0, the recomputed §13 counts above;
`scripts/check-doc-links.sh`, exit 0; `make gates`, exit 0; and the manual
transcript (`selftracked list --status DONE --parked` exit 1 with the
message naming `OPEN` and `NEEDS-TRIAGE`, `selftracked list --status OPEN
--parked` exit 0 returning only the parked OPEN rows, bare `selftracked list
--parked` exit 0 unchanged). All re-run by a fresh-context reviewer, not
carried forward from drafting. The tracked dump anchors at
`55f7d3c7713dfa47c8ffdbfb448b5ed5a2e3e898`
(`git show d8443fd:.selftracked/dump.sql | git hash-object --stdin`); of its
212 `tasks` rows, 4 carry a non-empty `parked` value (parsed with a
SQL-string-aware splitter that respects `''`-doubled quoting inside each
`INSERT`'s value list, not a plain `grep`, since `status_note` text can
itself contain commas and quoted apostrophes). Independently verified. Task
**#188** moved to DONE via the bookkeeping commit `aa69664` ("#188 DONE —
a-parked-filter-names-only-the-statuses-that-can-be-parked landed end to
end (d8443fd, independently verified)"); its note names all four owner
forks as resolved on the conservative branch: LABEL/parked ordering kept
(Fork 1), the message names the domain and not the CHECK mechanism (Fork
2), `SS-58`'s `--parked` membership facet stays open (Fork 3), and #188
was the last known instance of the anti-pattern rather than a trigger for
a class-level rule (Fork 4).
