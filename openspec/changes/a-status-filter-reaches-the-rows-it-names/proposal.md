# Change: a status filter reaches the rows it names — `list --status LABEL` refuses without `--labels`

Target: `docs/v0-spec.md` §6.2's `list` row (`docs/v0-spec.md:1477`), which
today states one refusal — `--epic` on a slug that names no epic, landed by
the amendment `every-door-takes-the-form-the-tool-prints` — and says nothing
about the one status value the verb's own default filter puts out of reach.
The row gains a second sentence: `--status LABEL` without `--labels` is a
`usage` refusal at exit 1, because `list` appends `AND status <> 'LABEL'`
ahead of the `--status` equality test and the two clauses cannot both be
satisfied. Revision bump: the **next free number at application time** (3.89
is current at drafting, `docs/v0-spec.md:13`) — W11's proposal also targets
the spec and may take the next number first, so the applier assigns it and
does not inherit a number written here. W10 touches the execution plan only
and does not compete for it.

Code and files at application time:

- `internal/verb/tasks.go` — a new guard beside `checkStatusFilter`
  (`internal/verb/tasks.go:671-678`) and a call to it from `listVerb`'s `Run`
  (`:621-624`), placed **after** the vocabulary check and **before** the
  `Read` that opens the database (`:625`), so the refusal precedes both the
  connection and the query the current code builds at `:631-647`.
- `internal/cli/testdata/tasks-read.txtar` — the golden script that already
  pins the default-hide / `--labels`-shows pair
  (`internal/cli/testdata/tasks-read.txtar:14-19`) gains the refusal and its
  two neighbours.
- `test/surface/surface_test.go` — the regression home of this class:
  `TestWartsChecklist`'s item 2 already asserts the sibling refusal
  (`test/surface/surface_test.go:82-92`, `list --status OPEN,DONE` → exit 1,
  code `usage`). #31's case lands as its own top-level test beside it, not
  inside a checklist that traces to `#98`.
- `docs/v0-spec.md:1477` — the `list` row's new sentence.

Riders at application time: `docs/v0-test-design.md` (revision 33 at
drafting, `docs/v0-test-design.md:3`) — a `TC-REG-33` row in §10 (heading
`docs/v0-test-design.md:3297`; `TC-REG-32`, #22's row, is the last one at
`:3364` and is this row's shape precedent), an amendment to `TC-OBS-21`
(`docs/v0-test-design.md:2948`), whose recorded default says `list` "hides
only LABEL", and one sentence in §13's `regression`-provenance paragraph
(`:3451` onward), which enumerates the rows filed outside the two audits and
must name #31 among them. §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.
`docs/v0-entity-state-reference.md` (revision 20 at drafting,
`docs/v0-entity-state-reference.md:3`) — §5.5.3 Observation (`:1813`, the sentence at `:1823-1826`),
whose sentence "What `list`'s four flags admit — whether `--labels` is the
door back to the hidden rows … — is stated nowhere" stops being true for one
of the four; §9's `list` / `ready` row (`:3477`); the glossary's `LABEL` row
(`:3440`), which says "what `--labels` admits is not stated (`SS-58`)"; and
`SS-58` itself (`:3690`), whose second-pass mechanism sentence already names
this exact defect — "`list` … inlines the LABEL exclusion *before* the
`--status` clause, which makes `--status LABEL` structurally unreachable".

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql` or to the spec's §5 DDL block.** No new verb, no
new flag, no new positional, no change to any verb's arity or usage string —
`list [--status S] [--epic SLUG] [--parked] [--labels] [--json]`
(`internal/verb/tasks.go:614`) is byte-identical after this change, so
neither `internal/scaffold/templates/PROMPT.md:211` nor its two installed
copies move. **No input that returns rows today changes its output**, which
is the ruling's own scoping and is the whole of this change's blast radius.

Status: **proposed** · owner ruling on **#31** ("`list --status LABEL`
returns 0 rows unless `--labels` is also passed"), recorded 2026-08-13 in the
task's `status_note`: "refuse - list --status LABEL without --labels exits 1
naming the missing flag, via an amendment to the list row (the current
behaviour contradicts the #98-landed norm whose refusal message itself
advertises LABEL as legal; no input that returns rows today changes output).
Scoped to LABEL alone; the DONE---parked silent-empty sibling is #188."
Review tier FULL (plan §5, D-EP7 — mandatory for anything touching the spec).

Every line citation in this body is a **drafting-time** one, true against
commit `5b0fc873822b` (`git rev-parse --short=12 HEAD`, 2026-08-29).

## Why

### The refusal that already exists advertises the value it cannot serve

`checkStatusFilter` (`internal/verb/tasks.go:671-678`) refuses a `--status`
outside §5's closed set, and it teaches the set by printing it:

    return refuse("usage", "%q is not a task status; --status takes one of: %s",
        bounded(status), strings.Join(statusVocabulary, ", "))

`statusVocabulary` (`:657-659`) ends in `statusLabel`, and `statusLabel` is
the literal `"LABEL"` (`:26`). So the binary's own refusal for
`--status OPEN,DONE` names `LABEL` as one of the seven values the flag takes
— and the value it names returns nothing. The reader is taught a spelling by
the tool and then answered with silence by the same tool, in two consecutive
commands. That is not a gap in a document; it is the binary contradicting
itself.

### Nothing can match, and the shape of the impossibility is in the source

`listVerb`'s body builds the query in one place
(`internal/verb/tasks.go:631-647`). The LABEL exclusion is appended first and
unconditionally, and the `--status` equality test second:

    q := `SELECT id, title, status, status_note, parked, COALESCE(epic,'') FROM tasks WHERE 1=1`
    if !labels {
        q += ` AND status <> 'LABEL'`
    }
    var args []any
    if status != "" {
        q += ` AND status = ?`
        args = append(args, status)
    }

With `--status LABEL` and no `--labels`, the predicate is
`status <> 'LABEL' AND status = 'LABEL'`. It is unsatisfiable by
construction: no row, no fixture and no future state of the tracker can
return it a row. The empty listing at exit 0 that follows is therefore not
an observation about the backlog. It is the same class of answer #98's item
(2) removed for an out-of-vocabulary `--status`, and #22's ruling removed for
an `--epic` slug no epic carries — and this is the third instance of it on
the same verb, in a repository that has now written the rule down twice.

Confirmed on the live tracker at drafting: `list --status LABEL` printed
nothing and exited **0** (`selftracked list --status LABEL`, exit 0,
empty stdout). The tracker does carry LABEL rows — `list --labels` prints
them and the plain `list` does not, which is the pair
`internal/cli/testdata/tasks-read.txtar:14-19` already pins.

### The precedent has been set twice on this verb, and it points one way

- **#98 item (2)**, the vocabulary guard: "a filter matching nothing by
  construction is not a clean empty listing" — the assertion's own words,
  `test/surface/surface_test.go:87`.
- **#22**, the `--epic` existence guard: "an empty listing at exit 0 is
  indistinguishable from 'this epic has no tasks' — a real and common state"
  — `docs/v0-spec.md:1477`, as the amendment
  `every-door-takes-the-form-the-tool-prints` landed it.

Both refusals exit 1 from the verb's own body. `--epic` pays a query for its
domain check because an epic's domain lives in the database; `--status`'s
guard pays nothing because its vocabulary is compile-time
(`docs/v0-spec.md:1477`, the same sentence). This change's guard pays nothing
either — the whole predicate is `status == "LABEL" && !labels`, two values
the flag parser already produced.

### The silence is documented as a silence, in three places, and is about to stop being one

`docs/v0-entity-state-reference.md:1823-1826` records that what `list`'s four
flags admit "is stated nowhere", `SS-58` (`:3690`) records the same for the
flag set as a class, and the glossary row for `LABEL` (`:3440`) records "what
`--labels` admits is not stated". The second-pass audit sentence inside
`SS-58` already names the mechanism this change fixes. Stating the refusal
closes one facet of `SS-58` — the `--labels`/`--status` interaction — and
leaves the rest of it (whether `--parked` restricts or includes, whether
`--status` takes more than one value in a comma list) open, which is where
the ruling's scoping leaves it.

## What changes

### 1. §6.2's `list` row gains the combination refusal

Appended to `docs/v0-spec.md:1477`, in the row's existing voice:

> **`--status LABEL` refuses without `--labels`** (this amendment): the
> default listing hides the LABEL marker rows, so the two clauses `list`
> builds — the hide and the `--status` equality test — are unsatisfiable
> together and `--status LABEL` alone matches nothing BY CONSTRUCTION, the
> same shape `--epic` and the status vocabulary already refuse, and the more
> misleading for the vocabulary refusal naming LABEL as a value the flag
> takes. The refusal is `usage` at exit 1, nothing on stdout, and it names
> the missing flag rather than the impossible query. `--status LABEL
> --labels` is unaffected and lists the marker rows; `--labels` alone is
> unaffected and widens the listing exactly as it does today. The guard costs
> no query — the vocabulary is compile-time and so is the combination.

### 2. The guard, and where it stands

A new function beside `checkStatusFilter`, called from `listVerb`'s `Run`
between the vocabulary check (`internal/verb/tasks.go:622`) and the `Read`
that opens the database (`:625`):

This placement has a consequence for `--epic`: `checkEpicFilter` runs inside
the `Read` closure (`internal/verb/tasks.go:621-626`) and so strictly after
this guard. With `--status LABEL` and no `--labels`, the LABEL refusal fires
before the database connection opens, which means the epic lookup never
runs — `--epic <nonexistent>` given alongside `--status LABEL` is never
consulted, and the caller sees only the LABEL message.

    // checkLabelFilter refuses `--status LABEL` without `--labels` (task #31).
    // list hides the LABEL marker rows by default, so the two clauses it
    // builds — `status <> 'LABEL'` and `status = ?` — are unsatisfiable
    // together: the filter matches nothing BY CONSTRUCTION, and an empty
    // listing at exit 0 reads as "no task is in this status" for the one
    // status the vocabulary refusal itself advertises as legal.
    func checkLabelFilter(status string, labels bool) error {
        if status != statusLabel || labels {
            return nil
        }
        return refuse("usage", "--status LABEL requires --labels; the LABEL marker rows are hidden from list without it")
    }

**Why a second function and not a wider `checkStatusFilter`.** Both
placements satisfy "before any query is built" — the vocabulary check
already runs outside the `Read` closure. The separation is chosen for three
reasons, in order of weight:

1. `checkStatusFilter` is a **pure predicate over one value**, and its
   fifteen-line doc comment (`internal/verb/tasks.go:661-670`) is entirely
   about the closed vocabulary and the empty-string sentinel. Taking a second
   argument that is not a status would make the function's name a lie and its
   comment half-wrong.
2. The two refusals answer different questions and must stay independently
   readable: one says the value is not a status, the other says the value is
   a status this invocation cannot reach. A caller who passes
   `--status LABELS` (a typo) must still get the vocabulary refusal, which
   names LABEL — and after this change that refusal's advertisement is
   honest, because the very next thing the caller types is refused with the
   flag that makes it work.
3. Ordering is contractual and is easier to state with two calls than with
   one function holding two branches: **vocabulary first, combination
   second**. `--status LABELS --labels` is refused for the vocabulary, not
   for the combination, and only the two-call form makes that ordering
   visible at the call site.

`checkStatusFilter` has exactly one caller (`internal/verb/tasks.go:622`) and
`checkEpicFilter` two (`:626` at `list`, `:719` at `ready`) — verified by
`grep -rn 'checkStatusFilter(\|checkEpicFilter(' internal/` at drafting — so
widening the first would touch no other door; the argument against it is the
function's meaning, not its blast radius.

### 3. The three invocations, stated

    $ selftracked list --status LABEL
    {"error":{"code":"usage","message":"--status LABEL requires --labels; the LABEL marker rows are hidden from list without it"}}   [exit 1]
    $ selftracked list --status LABEL --labels
    #7 a label marker [LABEL]                                            [exit 0 — the marker rows]
    $ selftracked list --labels
    (every task, LABEL rows included)                                    [exit 0 — unchanged]

Under `--json` the document is §6.1's error shape
(`internal/cli/cli.go:184-190`); without it the same message goes to stderr
and stdout stays empty, which is what `refuse` (`internal/verb/tasks.go:106-108`)
already produces for every refusal in this file. `CodedError.Status` is `1`
for a refusal (`internal/cli/cli.go:231-235`), so the exit code follows from
the class and is not chosen separately.

### 4. The message

`--status LABEL requires --labels; the LABEL marker rows are hidden from list without it`

Semicolon-joined, lowercase after the flag name, no trailing period — the
shape `checkStatusFilter`'s own message uses (`internal/verb/tasks.go:676`).
It names the missing flag first, because that is what the caller must type
next, and the reason second, because that is what stops them retyping the
same command. It does **not** name the query, the view or the `WHERE`
clause: an implementation detail in a refusal teaches the reader something
they cannot act on. Nothing is echoed back, so no bound applies — the value
is the literal `LABEL` the caller already typed and `bounded` has nothing to
cut.

### 5. Riders

- **`docs/v0-test-design.md`** — `TC-REG-33`, one row for #31 in §10, on the
  derivation §13 states for that section ("one row per adjudicated defect
  task"); `TC-OBS-21` (`:2948`) amended, its recorded default "`list`
  includes DONE, WONT-DO and DUPLICATE and hides only LABEL" gaining the
  clause that reaching the hidden class now requires `--labels` and that
  asking for it without the flag is a refusal; §13's provenance paragraph
  naming #31 beside #163, #43 and #22 as filed outside the two audits.
  Counts recomputed by `scripts/check-test-design.py`.
- **`docs/v0-entity-state-reference.md`** — §5.5.3 (`:1823-1826`) and the
  `LABEL` glossary row (`:3440`) lose the "stated nowhere" clause for the
  `--labels` facet and state the refusal; §9's `list`/`ready` row (`:3477`)
  gains it beside the `--epic` refusal it already carries; `SS-58` (`:3690`)
  records that this facet is now **stated** while the rest of the entry
  stands.

## Test obligations

1. **The refusal itself.** `list --status LABEL` → exit 1, code `usage`,
   the message containing both `--status LABEL` and `--labels`, and stdout
   **empty** — asserted on the message and not only on the code, because a
   refusal that names neither flag is the failure mode this change exists to
   prevent.
2. **The positive control.** `list --status LABEL --labels` over a fixture
   carrying a LABEL row → exit 0 and that row in the output. Without it the
   suite cannot tell this change from one that broke `--status LABEL`
   outright.
3. **The negative control.** `--labels` alone, and the bare `list`, are
   byte-identical before and after — the pair
   `internal/cli/testdata/tasks-read.txtar:14-19` already asserts, extended
   with the refusal in the same script.
4. **Ordering.** `--status LABELS --labels` (a typo inside the vocabulary's
   neighbourhood) takes the **vocabulary** refusal, whose message names the
   seven statuses; `--status LABEL` takes the combination refusal. One case
   asserting both messages, since the ordering is what makes them two
   refusals rather than one.
5. **The sentinel is untouched.** `--status ""` stays §6.1's absent-flag
   sentinel and lists everything at exit 0, LABEL rows still hidden — the
   guard must not read the empty status as anything.
6. **Nothing was written.** The refusal happens before `Read`, so no
   `events` row, no dump regeneration and no `STATE.md` touch: asserted
   against the tracked pair after the refusal, the way `TC-REG-02`'s
   RowsAffected sweep asserts it for the `not-found` doors.
7. **Existing rows that must stay green and are NOT rewritten:**
   `test/surface/surface_test.go:82-92` (#98's item 2 — the vocabulary
   refusal, whose message this change makes honest rather than different),
   `TC-OBS-18`/`-19`/`-20` (`docs/v0-test-design.md:2945-2947`), and
   `TC-REG-32` (`:3364`), #22's `--epic` row, which shares this verb and none
   of this change's clauses.
8. **The guard precedes the epic lookup.** `list --status LABEL --epic
   no-such-epic` (no `--labels`) → exit 1 with the LABEL message, not the
   `--epic` not-found refusal — because `checkLabelFilter` runs before `Read`
   opens the database and `checkEpicFilter` runs inside it
   (`internal/verb/tasks.go:621-626`), so an invalid epic given alongside
   `--status LABEL` is never consulted.

## What this change does NOT do

- **It does not touch `ready`.** `ready [--epic SLUG]`
  (`docs/v0-spec.md:1478`) has no `--status` and no `--labels`, and its view
  `v_ready` is OPEN-only, so a LABEL row is outside it structurally. There
  is no combination to refuse and no flag to name in a refusal. `ready`'s
  only body refusal stays the `--epic` existence check (`:719`).
- **It does not fix #188.** `list --status DONE --parked` returns empty at
  exit 0 for a combination `ddl.sql`'s `parked` CHECK forbids — permitting
  `parked` only on OPEN and NEEDS-TRIAGE — which is the same
  matches-nothing-by-construction anti-pattern in a third spelling. The
  owner's #31 ruling scopes this change to LABEL alone and routes that case
  to **#188** as a separate change; it is named here as the sibling and
  nothing in this proposal's text, guard or spec sentence anticipates its
  shape.
- **It does not close `SS-58`.** One facet of it — whether `--labels` is the
  door back to the hidden rows — becomes stated. What `--parked` selects and
  whether `--status` takes a comma list stay unstated and stay `SS-58`'s.
- **It does not change what `--labels` does.** The flag still widens: it
  drops the LABEL exclusion and adds no filter of its own. Confirmed at
  drafting — `list --labels` printed the full task list, not a LABEL-only
  one.
- **It does not change any usage string, any `--json` success document, or
  any verb's arity.** No installed copy of `PROMPT.md` moves.
- **It does not add a `--status` domain check against the database.** The
  vocabulary is compile-time and stays so; this guard reads two parsed flag
  values and nothing else.

## Consequences accepted

- **A scripted `list --status LABEL` that today exits 0 will exit 1.** It
  prints no rows today, so nothing that consumed its output loses data — but
  a caller testing the exit code rather than the output changes behaviour.
  This is the ruling's stated price ("no input that returns rows today
  changes output") and is the same price #98 and #22 already paid on this
  verb.
- **A third refusal on one verb's flags.** `list` now refuses on the epic
  domain, the status vocabulary and the status/labels combination. The
  alternative is a verb that answers three impossible questions with the
  same silence, and the repository has ruled against that silence twice.
- **The spec row grows again.** `docs/v0-spec.md:1477` is already one of the
  longest rows in §6.2 and this adds a second refusal paragraph to it. No
  restructuring of §6.2 is attempted here; a row that states two refusals is
  not a reason to reorganise a table mid-amendment.

## Choices this ruling does not pin

1. **Whether the new test is a top-level test or a `TestWartsChecklist`
   sub-test.** Drafted as a top-level test in
   `test/surface/surface_test.go`, because that checklist's doc comment
   binds it to "the ten items task #98 collected"
   (`test/surface/surface_test.go:62-66`) and #31 is not one of them.
2. **Whether the txtar script or the surface suite carries the primary
   assertion.** Drafted with both: the txtar script
   (`internal/cli/testdata/tasks-read.txtar`) already owns the
   default-hide/`--labels`-shows pair and is the cheapest place for the third
   line; the surface test owns the `TC-REG-33` traceability. Neither is
   redundant with the other's purpose.
3. **The exact placement of the new sentence inside `docs/v0-spec.md:1477`.**
   Drafted as an append after the existing `--epic` paragraph; leading with
   it would put the newer refusal ahead of the one the row was written for.
4. **Whether `SS-58`'s entry is edited or annotated.** Drafted as an
   annotation ("this facet is now stated"), the shape `SS-58` already uses
   for its first half — "One spelling of that last half is now stated"
   (`docs/v0-entity-state-reference.md:3690`).

## Forks for the owner

**Fork 1 — the test-design rows land as `TC-REG-33`, not under a new
`TC-LIST` prefix.** The orchestrator's brief directs a "new `TC-LIST-…`"
prefix on the premise that `list` has no dedicated test cases today. That
premise does not survive checking: `list` cases exist, under **`TC-OBS`**.
`docs/v0-test-design.md` §8.2 is titled "TC-OBS — the entity read surfaces"
and names "`show`, `list`/`ready`, …" in its first line (`:2921-2922`);
`TC-OBS-18`, `-19`, `-20` and `-21` (`:2945-2948`) are all `list`/`ready`
rows, and `TC-OBS-21` records precisely the LABEL-hiding default this change
amends. §13's prefix table (`:3461-3476`) is a closed list of 28 prefixes
organised **by entity and surface**, not by verb — there is no per-verb
prefix anywhere in it, and adding one would be the first. A defect task that
has been adjudicated by an owner ruling lands in §10 as a `regression` row,
one per task, which is exactly what §13's own derivation says ("The
`regression` rows trace to #93–#98 and #101–#123, one row per task, plus
three filed outside the two audits", `docs/v0-test-design.md:3490-3491`). The conservative branch — the one
drafted above — is therefore `TC-REG-33` in §10 plus an amendment to the
existing `TC-OBS-21`, with **no new prefix**. Creating `TC-LIST` instead
would put one verb's cases outside the document's organising principle and
would leave `TC-OBS-21` stating a default this change contradicts. The owner
may still direct the new prefix; it is a change to §13's structure and is
named here rather than taken silently.

**Fork 2 — the refusal's message names the flag, not the mechanism.** The
drafted text says "the LABEL marker rows are hidden from `list` without it".
An alternative names the impossibility instead ("`--status LABEL` and the
default LABEL exclusion cannot both hold"). The conservative branch is the
drafted one: it tells the caller what to type. The alternative is more
truthful about why and less useful at the moment it is read. Named because
the ruling fixes the refusal's *existence* and its exit code, not its
wording, and the repository has once before ruled on a refusal's teaching
shape as a separate question (`every-door-takes-the-form-the-tool-prints`,
its "teaching shape" section).

**Fork 3 — whether the spec row should state the combination rule as a
class rather than as this instance.** #188 is the same anti-pattern for
`--status DONE --parked`, and a class-level sentence in §6.2 ("a filter
combination the schema or the default forbids is refused, not answered")
would cover both and pre-empt the fourth instance. The conservative branch,
drafted, states only the LABEL instance — the owner's ruling scopes #31 to
LABEL alone and routes the sibling to #188, and writing the class rule here
would decide #188's shape inside #31's amendment. Named because the class
rule is the cheaper end state if the owner intends both to land.

## Evidence anchor

- Owner ruling, `#31`'s `status_note` — read at drafting via
  `selftracked show '#31' --json` (a read verb; nothing written).
- Sibling task `#188`'s `status_note`, read the same way: "The parked CHECK
  (ddl.sql:83) allows parked only on OPEN/NEEDS-TRIAGE, so `--status DONE
  --parked` matches nothing BY CONSTRUCTION - the same anti-pattern #98
  removed for out-of-vocabulary `--status` and #31's ruling removes for
  `--status LABEL`. Same refusal direction, separate change per #31's
  scoping."
- The observed behaviour: `selftracked list --status LABEL` → no
  stdout, exit 0; `selftracked list --labels` → the full task list
  including the LABEL marker rows.
- The code: `internal/verb/tasks.go:609-652` (`listVerb`), `:657-678`
  (`statusVocabulary` and `checkStatusFilter`), `:26` (`statusLabel`),
  `:106-108` (`refuse`); `internal/cli/cli.go:184-190` (the JSON error
  shape), `:231-235` (the refusal's exit code).
- The precedents: `test/surface/surface_test.go:82-92` (#98 item 2),
  `docs/v0-spec.md:1477` (#22's landed `--epic` refusal),
  `docs/v0-test-design.md:3364` (`TC-REG-32`, #22's row and this row's shape
  precedent).
- The documented silence: `docs/v0-entity-state-reference.md:1823-1826`,
  `:3440`, `:3477`, `:3690`.

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0.
2. `go test ./internal/verb/... ./internal/cli/... ./test/surface/...` —
   exit 0, the new test named in the output.
3. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed §13 counts quoted in the addendum (the riders'
   evidence; `make gates` runs it too, named separately for that reason).
4. `make gates` — exit 0.
5. The manual transcript, recorded in the addendum with its exit codes:
   `selftracked list --status LABEL` (exit 1, the message),
   `selftracked list --status LABEL --labels` (exit 0, the marker rows),
   `selftracked list --labels` (exit 0, unchanged) — and
   `selftracked list --status LABEL --json`, whose stdout is empty and whose
   stderr carries §6.1's error document.

Tracker evidence a fresh-context reviewer will look for: task **#31** moved
to its terminal status with a `status_note` naming this amendment and the
applying commit; **#188** untouched and still OPEN; a worklog row whose
`gate` field carries the exit-0 results of 1–4 above and whose `review`
field records the fresh-context re-run; and the spec's revision line
(`docs/v0-spec.md:13`) reading one revision higher than whatever it holds
when this lands, with the matching history entry.

## Application addendum

Reserved — filled at application time.
