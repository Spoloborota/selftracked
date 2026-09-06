# Change: the verdict and the state are read from one instant

Target: `docs/v0-spec.md` §3.1 "SQLite posture (normative)", the
durable-artifact bullet amendment `a-durable-artifact-is-read-from-one-instant`
added (`docs/v0-spec.md:1322-1343`). That bullet already requires one deferred
read transaction of "a verb that composes a **durable artifact or a verdict**
from the database", enumerates `dump` and `verify` as the two passes that meet
it, and closes by naming one member of its own class OUT of scope by number:
"`prime`'s divergence report is the same class reached from another verb and is
task **#214**, not this amendment" (`:1341-1343`). This amendment strikes that
clause and extends the same enumeration to the two passes the class covers and
the code does not yet meet: `prime`'s divergence report and the standalone
`state` verb's `STATE.md` render. **No new bullet** — the class is one, and it
already has its bullet. Revision bump: **revision next** at application time
(3.117 is current at drafting, `docs/v0-spec.md:13`).

`docs/v0-spec.md` §8.1's serializer clause (`docs/v0-spec.md:2504-2510`) is
**not** edited — see "What changes", item 2.

Code at application time: `internal/verb/prime.go` (`divergenceReport`
`:574-598`, the `dump.Serialize` at `:590`); `internal/verb/state_verb.go`
(`stateRun` `:32-46`); `internal/derived/derived.go` (`State` `:147`,
`writeState` `:179-195`, and the import block `:19-28`). The mechanism is
**reused, not designed**: `schema.BeginRead` (`internal/schema/schema.go:107-113`)
and `schema.Queryer` (`:90-93`) landed with #180, and both pass functions
already take `Queryer` — `dump.Serialize` (`internal/dump/serialize.go:158`)
and `state.Render` (`internal/state/state.go:38`). #180's own proposal says so
of #214: it "needs no new mechanism, only a call site"
(`openspec/changes/a-durable-artifact-is-read-from-one-instant/proposal.md:411-413`).

Riders at application time: `docs/v0-test-design.md` (**rev 64** at drafting,
`docs/v0-test-design.md:3`; §13's totals at `:4157` — "As of revision 64:
**1788 cases** across 28 section prefixes"), which gains the rows below and has
§13 recomputed by `python3 scripts/check-test-design.py --manifest
test/expected-fail.txt`, **never by hand**; its status line and its "Revision N
records the amendment ..." entry both take **revision next** at application
time, in the form revision 64's entry uses (`docs/v0-test-design.md:1001`).
`docs/v0-entity-state-reference.md` (**rev 40** at drafting, `:3`) is **not**
edited — see "What this change does NOT do".

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql` or to the spec's §5 DDL block.** No new verb, no new
flag, no new positional, no change to any verb's arity, no change to any
`--json` document, no new refusal code, no new token. No rule changes
partition. **No byte of any dump or of `STATE.md` changes**: with no concurrent
writer, `prime` and `state` produce exactly what they produce today.

Status: **proposed** · task **#214** ("prime's divergence report serializes the
live database untransacted (same class as #180)", OPEN, filed 2026-08-29) ·
**owner ratification pending** — the scope, the §3.1 wording, the test shape
and the consequence below follow the orchestrator's rulings of 2026-08-30 on
the drafting context's four forks, not an owner ruling. Review tier FULL (plan
§5, D-EP7 — `docs/v0-execution-plan.md:294`, mandatory for anything touching
the spec).

The ground of the scope is the owner's standing direction, recorded in #180's
own note and quoted in #214's creation event: "Successor step of #180's own
direction (dump and verify first, then prime/state): wrap the report's
serialize in the same read transaction helper #180 introduces. Not folded
into #180 by the owner's stated order." (`selftracked log '#214' --json`,
seq 915, 2026-08-29T20:16:17Z.)

Every line citation in this document is a **drafting-time** one, true against
commit `33284d9e8af0` (`git rev-parse HEAD`, run at drafting) for every file
except `docs/v0-spec.md`, whose citations are true against the **working tree**
at drafting close: a sibling amendment of the same pile
(`the-payload-grows-with-the-active-epics-by-design`, task #191) landed in the
tree while this was being written, taking the specification to revision 3.117
and shifting §3.1 down by 16 lines. The bullet's own text is untouched by that
landing — the before-quotations below are exact — and the anchors here are the
post-#191 ones. A further sibling landing will move them again; the applier
re-derives every anchor with a `grep -n` before editing, and the landed
locations belong in the application addendum. The same holds for every
other point-in-time number in this document — the tracker dump's sha12 and
line count (§"Evidence anchor") included — which the applier re-derives at
application rather than trusting the drafting-time figure.

## Why

### The verdict that gates every commit is composed from many instants

`prime`'s `dump_divergence` is a verdict in §3.1's own sense: a boolean about
whether the tracked dump moved under this database, computed by regenerating
the dump in memory and comparing (`internal/verb/prime.go:588-597`, §8.4). Its
one database read is a whole `dump.Serialize` pass — **16 statements** (12
tables, `grep -c "name:" internal/dump/serialize.go`, plus three header
statements and one archive-boundary statement, `internal/dump/serialize.go:188`,
`:193`, `:196`, `:207`, `:232`) — issued at `internal/verb/prime.go:590`
against the plain `*sql.DB` that `Read` hands it
(`internal/verb/pipeline.go:304-317`, `schema.OpenRead` at `:312`). That pool
takes no lock and pins nothing, so a concurrent write landing between any two
of those statements produces a `regen` that equals no committed state, and the
comparison `string(regen) == string(tracked)` (`internal/verb/prime.go:594`)
answers a question about no database.

The generated pre-commit hook is what makes that expensive. It runs `prime
--json` and reads exactly this boolean
(`internal/scaffold/templates/hooks/pre-commit:15`, `:17`); a `true` there
aborts the commit with a refusal that names neither recovery and is **not
bypassable** — the hook's own words at `:15` are "not bypassable as RED". A
torn pass most plausibly reports a divergence that is not there, and the
operator is sent to choose between `load --force` and `dump` over a state that
never existed.

### The tracked projection is composed from many instants, and `verify` already reads it from one

`STATE.md` is a tracked artifact of the repository (`docs/v0-spec.md:2850`,
"GENERATED (deterministic; R14)"), and R1's check 3 requires it to byte-equal
its render (`internal/verify/rules_fs.go:108`, "STATE.md does not match the
database (stale projection); run selftracked state"). The standalone `state`
verb composes it on the same untransacted pool: `stateRun`
(`internal/verb/state_verb.go:32-46`) calls `Read` and, inside it,
`derivedWriter().State(ctx, db)` (`:35`), which renders through
`state.Render` (`internal/derived/derived.go:180` → `internal/state/state.go:38`).
`Render` issues **three** query passes — active epics
(`internal/state/state.go:58`), the task queue (`:109`) and recent activity
(`:137`) — so a write landing between them lands a file whose epic tallies
describe one instant and whose recent-activity window describes another. That
is the cross-section tear task #2 measured as real: "the state half of the old
note was wrong (state has no count/list pair - its exposure is cross-section
only)" (`selftracked show '#2' --json`, DONE).

The sharp part is the asymmetry #180 created without meaning to. Its
disclosed deviation 1 widened `state.Render` to `schema.Queryer` so R1 could
call it inside `verify`'s transaction
(`openspec/changes/a-durable-artifact-is-read-from-one-instant/proposal.md:799-810`;
the call is `internal/verify/rules_fs.go:94`). So today **`verify` renders
`STATE.md` from one instant and the `state` verb that writes the file renders
it from three** — and R1 compares a file composed from many instants against a
render composed from one. Under a concurrent writer the two disagree by
construction, and the rule that exists to catch a stale projection reports a
defect that the writer, not the projection, produced.

### Two rulings stepped around `state` without either filing it

Task #2's owner ruling of 2026-08-13 acknowledged the tear and chose the narrow
fix for `prime`'s payload only. #180 then declined `state` again — "It does not
touch `prime` or `state`"
(`openspec/changes/a-durable-artifact-is-read-from-one-instant/proposal.md:403`)
— and filed a task number for `prime` alone. `state` has therefore been
excluded twice, for two different reasons, and has never carried a task number.
This amendment closes it under #214 rather than filing a third deferral; the
orchestrator's ruling of 2026-08-30 fixed the scope at exactly these two call
sites, by §3.1's own class ("a durable artifact or a verdict") and by the
owner's recorded order ("dump and verify first, then prime/state").

## What changes

### 1. §3.1 — the enumeration names two more passes

Both edits sit inside the existing bullet (`docs/v0-spec.md:1322-1343`). No
bullet is added; no other sentence in §3.1 moves.

**Edit A — the enumeration (`docs/v0-spec.md:1324-1327`).**

Before, verbatim:

> the standalone `dump` verb's whole serialization pass and
> `verify`'s whole battery — stage 0 and stage 1, both partitions — each run
> inside a single `BEGIN` taken on the read connection, and every statement
> of that pass sees the same committed state.

After:

> the standalone `dump` verb's whole serialization pass and
> `verify`'s whole battery — stage 0 and stage 1, both partitions — each run
> inside a single `BEGIN` taken on the read connection, and so do `prime`'s
> divergence report (the serialization it regenerates to compare against the
> tracked dump, reached only on the branch where the sidecar disagrees) and
> the standalone `state` verb's whole `STATE.md` render; every statement of
> such a pass sees the same committed state.

The parenthetical is load-bearing and is not decoration: `prime` reaches that
serialization only when the tracked dump's hash differs from the sidecar
(`internal/verb/prime.go:585-587` returns before it on a match, `:577-583`
before it on a missing file), so the spec states the branch rather than
implying that every `prime` takes a lock.

**Edit B — the closing parenthetical (`docs/v0-spec.md:1340-1343`).**

Before, verbatim:

> (amendment
> `a-durable-artifact-is-read-from-one-instant`; task **#180**. `prime`'s
> divergence report is the same class reached from another verb and is task
> **#214**, not this amendment).

After:

> (amendments
> `a-durable-artifact-is-read-from-one-instant`, task **#180**, and
> `the-verdict-and-the-state-are-read-from-one-instant`, task **#214**, which
> added `prime`'s divergence report and the standalone `state` verb's render.
> The write pipeline's own pre-write divergence check runs on its own
> `OpenRead` pool and is task **#217**, not this amendment).

The boundary keeps being named by number, which is the habit that made this
amendment necessary rather than possible to miss — the current text is what
told a reader that `prime` was excluded on purpose. #217 is the last member of
the class still outside, so the sentence stays honest only if it says so.

### 2. §8.1 needs no mirror clause, and this is checked rather than assumed

§8.1's clause reads: "**The serializer's read is one instant.** A serialization
pass runs inside the single read transaction §3.1 requires of a durable
artifact, so the header's `schema_version` and tasks/artifacts high-water
numbers and every row below them are drawn from one committed state"
(`docs/v0-spec.md:2504-2507`). It is stated over **a serialization pass**, with
no verb named and no scope carve-out, so `prime`'s pass falls under it the
moment §3.1 names `prime` — the sentence becomes true of one more caller
without changing a word. Editing it would restate the mechanism a second time,
which §8.1 itself declines to do (`:2507-2510`: "The mechanism is stated once,
in §3.1, and named here — a second statement of it would be a second place for
it to go stale").

`state`'s render is not a serialization pass, so §8.1 says nothing about it and
should not. The candidate home for a mirror clause on that side is §6.2's
`state` row (`docs/v0-spec.md:2218`), a one-line verb summary; the same
one-statement principle argues against, and it is listed as an unpinned choice
with the clause drafted.

### 3. The two call sites, at function level

Drafted in prose; the applier writes the Go.

**(a) `prime` — `divergenceReport` (`internal/verb/prime.go:574-598`).**
Signature unchanged: it keeps `db *sql.DB`, because it is the site that calls
`schema.BeginRead`, whose parameter is `*sql.DB`
(`internal/schema/schema.go:107`). Only the mismatch branch changes. Today
(`:588-593`) it serializes against the pool and compares; after the change it
opens the read transaction, serializes against the transaction, rolls back, and
only then compares. `fillDivergence` (`:558-567`), `buildPrime` (`:199-214`)
and its seven-step slice (`:201-204`), and `primeRun` (`:171-196`) are
**untouched** — `prime`'s other six fan-out steps keep the pool they have.

**(b) `state` — `stateRun` (`internal/verb/state_verb.go:32-46`) plus a split
in `internal/derived`.** The obstacle is that today's one call,
`derivedWriter().State(ctx, db)` (`:35`), does the render **and** the file
write, so a transaction wrapped around it would still be open when `STATE.md`
is written. The read pass and the output are separated in the package that owns
the staging:

- `writeState` (`internal/derived/derived.go:179-195`) splits into
  `renderState(ctx, q schema.Queryer) ([]byte, error)` — today's `:180-183`,
  `state.Render` plus `wrap(StageRender)` — and `landState(text []byte) error`
  — today's `:184-194`, the `PlainStateWrite` / `atomicWrite` branch plus
  `wrap(StageState)`. `writeState(ctx, q schema.Queryer) error` becomes the two
  in sequence, so `All` (`:109-121`, calling it at `:116`) behaves byte for
  byte as today.
- Two new exported methods, on the precedent `Sidecar(text []byte) error`
  (`:140-143`) already sets for "the caller already has the bytes":
  `RenderState(ctx context.Context, q schema.Queryer) ([]byte, error)` and
  `WriteStateText(text []byte) error`.
- **`observe` stays where it is.** `State` calls `w.observe(StageState)` before
  the render today (`:148`), and `StageState`'s own doc says it is "Observed
  together with StageRender as one `state` step" (`:55-56`). So `RenderState`
  makes that call and `WriteStateText` does not: the §6.1 order trace
  (`Options.Observe` → `step` → `traceStep`, `internal/verb/pipeline.go:59-68`)
  emits the same single `state` step at the same point in the sequence. The
  only setter of `traceStep` is `internal/verb/pipeline_test.go:28`, a
  write-pipeline test, so nothing observes this verb's trace today either.
- `State(ctx, q schema.Queryer) error` is **retyped and kept** as the
  composition. It has no production caller after this change, but
  `internal/derived`'s own tests call it three times
  (`internal/derived/derived_test.go:157`, `:207`, `:277`) and they must
  compile unedited — that is the measurement that the retype is
  source-compatible for pool callers (test obligation 6).
- `internal/derived` gains an import of `internal/schema` (import block
  `internal/derived/derived.go:19-28`). **No cycle**: `internal/schema` imports
  only the standard library and the driver (`internal/schema/schema.go:11-21`),
  and `internal/derived` already depends on it transitively through
  `internal/dump` and `internal/state`.

**Blast radius of retyped signatures, disclosed in full** (the list #180's
deviation 1 is the precedent for — a signature this proposal does not name and
the applier must widen anyway is a deviation, not an absorption):

1. `derived.Writer.State` (`internal/derived/derived.go:147`) — `db *sql.DB` →
   `q schema.Queryer`.
2. `derived.Writer.writeState` (`:179`) — same retype.
3. New unexported `renderState` / `landState` and new exported `RenderState` /
   `WriteStateText`, all in `internal/derived`.
4. The `internal/derived` → `internal/schema` import edge.
5. The new `internal/verb/state_verb.go` → `internal/schema` import edge:
   `stateRun` calls `schema.BeginRead` itself, since `RenderState(ctx, q
   schema.Queryer)` takes no `*sql.DB` (`grep -n 'internal/schema'
   internal/verb/state_verb.go` finds none today; `internal/verb/prime.go:22`
   already imports it).

Callers that keep passing a `*sql.DB` and must keep compiling **unchanged**:
`derived.Writer.All` (`:109`, `:116`, the write pipeline's tail, which holds
the exclusive lock and needs no transaction) and the three test call sites at
`internal/derived/derived_test.go:157`, `:207`, `:277`.

Signatures explicitly **not** changed, so a reader does not go looking for
them: `divergenceReport` (`internal/verb/prime.go:574`), `fillDivergence`
(`:558`), `buildPrime` (`:199`), `Read` (`internal/verb/pipeline.go:304`),
`dump.Serialize` (`internal/dump/serialize.go:158`, already `schema.Queryer`)
and `state.Render` (`internal/state/state.go:38`, already `schema.Queryer`).

### 4. Where the transaction opens and closes, relative to the first output byte

The rule is #180's and is not restated in the spec, only met: the transaction
is released **as soon as the read pass returns and before the first output
byte**, so the SHARED lock's cost is bounded by the reading and never by an
output the verb does not control. `Rollback` is the close; a read transaction
has nothing to commit. The `defer` that closes the pool
(`internal/verb/pipeline.go:316`, inside `Read`) stays where it is and runs
after the transaction is already gone.

**`prime`.** Open: immediately after the sidecar-mismatch comparison fails
(`internal/verb/prime.go:587`), i.e. on the branch that reaches the
serialization and nowhere else. Close: immediately after `dump.Serialize`
returns, **before** the `string(regen) == string(tracked)` comparison
(`:594`) and before the error branch is taken. The first output byte of `prime`
is written far later — after `Read`'s body returns, after `instance.Digest`
(`:188`), in `printJSON` (`:192`) or `printPrimeDigest` (`:194`) — so the close
point is not merely before the output, it is before the verdict is even
computed from the bytes.

**`state`.** Open: inside `Read`'s body (`internal/verb/state_verb.go:34`),
immediately after the pool is available. Close: immediately after
`RenderState` returns and **before** `WriteStateText` — that is, before
`atomicWrite` creates `STATE.md.tmp-*` and renames it
(`internal/derived/derived.go:191`). The file write is the first output byte
here; a `defer`-only close would hold the SHARED lock across a temp-file
create, an `fsync`-shaped write and a rename on whatever filesystem the
repository lives on.

### 5. The seam

`internal/dump`'s `afterTable` is unexported and package-private
(`internal/dump/serialize.go:268`), so **no test in `internal/verb` can reach
it**; it can only prove `Serialize`'s own internal tear, which #180 already
proved. Proving the property through these two call paths needs a seam inside
`internal/verb`, in the pattern #180 used three times — a nil package-level
`func` variable, set only by an in-package test, costing one nil check on a
path that has just done I/O (`afterTable` `internal/dump/serialize.go:257-268`,
`afterReadClose` `internal/dump/verb.go:50-55` and `:84-85`, `afterRule`
`internal/verify/verify.go:190-201`).

**One variable serves both sites**, per the ruling's default, and the two paths
can genuinely share it: both live in package `verb`, both hand out a `*sql.Tx`,
and a point label is what the test switches on — exactly as `afterTable`
switches on the table name (`internal/dump/serialize.go:258`) and `afterRule`
on the rule name (`internal/verify/verify.go:191`). Proposed:

    var readInstantSeam func(point string, tx *sql.Tx)

called at four points, with the literals `prime:open`, `prime:closed`,
`state:open` and `state:closed`. Cost: two nil checks per standalone `state`
run, and two per `prime` run **only on the divergence-mismatch branch** — zero
on `prime`'s common path.

**Why an `open` point exists, which #180 did not need.** `dump` and `verify`
each had a seam *inside* their pass; these two do not, and cannot get one
without reaching into `internal/dump`. The `open` point hands the test the
transaction **before** the pass begins, so the test can force the SHARED lock
with its own read through that transaction — the same lock the pass's first
statement will take — and only then launch the concurrent writer. Without it
the test would launch a writer against a **deferred** transaction that has not
yet read anything, the writer would commit legally, and the test would assert
nothing. The lock-priming read belongs to the test, not to production.

### 6. The revision history entry

The specification's status line (`docs/v0-spec.md:13`) and its revision history
both take **revision next** at application time. The history's tail carries a
placeholder line for the revision the document currently is — at drafting
`(rev 3.117) → this revision.` (`docs/v0-spec.md:1171`) — and an amendment
fills that line in with what it did and appends a fresh placeholder for the
next number, which is exactly how the sibling #191 landing rewrote the previous
one. So the applier replaces `docs/v0-spec.md:1171` with the entry below and
adds `(rev 3.118) → this revision.` after it, taking whatever number is free
then rather than these.

Proposed entry text:

> (rev 3.117) → the verdict and the state are read from one instant: §3.1
> already required a verb composing **a durable artifact or a verdict** to read
> it inside one deferred transaction, and already named two members of that
> class as out of its own scope by number. Two of them were `prime`'s
> divergence report — the 16-statement serialization behind `dump_divergence`,
> the boolean the generated pre-commit refuses on and calls not bypassable —
> and the standalone `state` verb's `STATE.md` render, three query passes over
> a tracked file R1 requires to byte-equal its render. Both read the plain
> `OpenRead` pool, so both could compose an artifact from two committed states;
> `verify`'s own render of `STATE.md` has read from one instant since #180,
> which left R1 comparing a file built from many instants against a render
> built from one. §3.1's enumeration now names both passes, in the bullet that
> already exists — `prime`'s only on the branch where the sidecar disagrees,
> which is the only branch that reads the database at all. §8.1 is unchanged:
> its serializer clause is stated over any serialization pass and becomes true
> of one more caller without a word moving. The cost accepted: a write verb
> arriving inside either pass now waits within `busy_timeout` and can end BUSY,
> growing the exit-2 `busy` population with no new code, message or refusal
> code, and the generated pre-commit can abort on it and be re-run. The write
> pipeline's own pre-write divergence check keeps its pool and is task **#217**.
> No schema change, no schema-version bump, no new verb, flag or `--json`
> document, no rule moves partition, and — with no concurrent writer — not a
> byte of any dump or of `STATE.md` changes
> (`the-verdict-and-the-state-are-read-from-one-instant`, §3.1; task **#214**,
> successor of **#180** under the owner's order "dump and verify first, then
> prime/state")

## Test obligations

Rows land in `docs/v0-test-design.md`. §13's counts are recomputed by `python3
scripts/check-test-design.py --manifest test/expected-fail.txt`, **never by
hand** — at drafting the script prints "OK: 1788 cases, 28 prefixes".

Go tests land in one new file, `internal/verb/read_instant_test.go`, `package
verb` (every test file in that directory is in-package; e.g.
`internal/verb/state_verb_test.go:1`, `internal/verb/prime_test.go:1`), named
after `internal/dump/read_instant_test.go` and
`internal/verify/read_instant_test.go`.

1. **`TestPrimeDivergenceReportReadsOneInstant`** — a writer cannot land inside
   `prime`'s serialization pass. Fixture: a tracker in the **crash-residue**
   shape §8.4 names — the tracked dump byte-equals the database's
   serialization, the sidecar holds a stale hash — which is the state that
   reaches `internal/verb/prime.go:590` and whose correct verdict is
   `dump_divergence: false`. The fixture holds the tracked dump and the
   sidecar static throughout the test — only the database changes, at the
   concurrent writer. At `prime:open` the test reads through the
   transaction (taking the SHARED lock), snapshots `dump.Serialize(ctx, tx)` as
   the expected bytes, launches a second `schema.OpenWrite` connection
   committing an `INSERT`, waits until that writer is blocked rather than
   merely scheduled, and returns. Asserts: the writer either ends BUSY or lands
   only after the pass ended, never in between; and `dump_divergence` is
   `false`. **Negative control**: the same test with the pool passed in place
   of the transaction reports `true` — a divergence that does not exist, which
   the generated pre-commit turns into a non-bypassable abort
   (`internal/scaffold/templates/hooks/pre-commit:15`, `:17`).
2. **`TestPrimeDivergenceTransactionClosesBeforeAnyOutput`** — at
   `prime:closed` the transaction is already unusable (a query through it
   fails) and `e.Stdout` is still empty. Both halves at that one point, for
   `TC-OBS-140`'s reason: a closed transaction after the bytes were written and
   an empty stream with the lock still held each satisfy one half alone.
3. **`TestStateRenderReadsOneInstant`** — the same shape over the render. The
   concurrent write is chosen to move **two** of `Render`'s three sections at
   once (a task insert changes the queue at `internal/state/state.go:109` and
   the recent-activity window at `:137`), because a torn render is a mixture of
   sections and a single-section write could not expose it. At `state:open` the
   test primes the lock and snapshots `state.Render(ctx, tx)`. Asserts: the
   writer waits or ends BUSY, and the `STATE.md` the verb wrote byte-equals the
   snapshot. **Negative control** with a pool: the file matches neither the
   pre-write render nor the post-write one — the cross-section tear task #2
   measured and left unfixed.
4. **`TestStateTransactionClosesBeforeStateMDIsWritten`** — at `state:closed`
   the transaction is unusable and `STATE.md` is still absent (on a first
   write) or still holds its previous bytes (on a refresh). The row without
   which a `defer`-only close would pass every other case here.
5. **`TestPrimeTakesNoReadTransactionWhenTheSidecarMatches`** — the cost bound
   in the other direction. With a matching sidecar, `divergenceReport` returns
   at `internal/verb/prime.go:585-587` without touching the database:
   `readInstantSeam` never fires, and a concurrent writer commits during the
   whole `prime` run without waiting. The row exists so a later refactor cannot
   hoist the transaction out of the branch and put a lock on the verb every
   agent session starts with.
6. **The existing suites stay green with a `*sql.DB` passed.**
   `internal/derived`'s three `.State(` call sites
   (`internal/derived/derived_test.go:157`, `:207`, `:277`) compile and pass
   **unedited** against the `schema.Queryer` parameter — the measurement that
   the retype is source-compatible for pool callers. `internal/verb`'s existing
   `state` and `prime` suites (`internal/verb/state_verb_test.go`,
   `internal/verb/prime_test.go`) likewise stay unedited.

**Test-design rows.** Five, in `TC-REG-46`/`TC-REG-47`'s shape for the two
seam-driven ordering rows and `TC-OBS-140`'s for the close-point rows:

| tentative id | subject | lands after |
|---|---|---|
| `TC-REG-49` | obligation 1 — `prime`'s divergence pass, seam-driven writer, BUSY-or-after ordering, `dump_divergence: false`, pool negative control | `TC-REG-48` (`docs/v0-test-design.md:4063`) |
| `TC-REG-50` | obligation 3 — the `state` verb's render, same shape, byte-equality against the snapshot, pool negative control | `TC-REG-49` |
| `TC-OBS-146` | obligation 2 — `prime`'s close point | `TC-OBS-145` (`docs/v0-test-design.md:3655`) |
| `TC-OBS-147` | obligation 4 — `state`'s close point, before the `STATE.md` write | `TC-OBS-146` |
| `TC-OBS-148` | obligation 5 — the matching-sidecar branch takes no transaction | `TC-OBS-147` |

Provenance cells follow the neighbours' form: `#214`, `spec:§3.1`, plus
`spec:§8.1` for the `prime` rows and `spec:§6.2`, `spec:§7 R1` for the `state`
rows.

**The ids are tentative and are RE-DERIVED at application time.** At drafting
the maxima are `TC-REG-48` and `TC-OBS-145` (`grep -o 'TC-REG-[0-9]*'` and
`grep -o 'TC-OBS-[0-9]*'` over `docs/v0-test-design.md`, sorted numerically,
this pass). Ids are assigned by landing order, and another wave in the same
pile may land `TC-OBS` rows before this one — so the applier re-runs those two
greps, takes what is free **then**, and lets
`scripts/check-test-design.py` recount §13 (`docs/v0-test-design.md:4157`).

## What this change does NOT do

- **It does not touch `prime`'s other six fan-out steps.** `buildPrime` runs
  `fillActiveEpics, fillEpicLists, fillTaskLists, fillStale, fillSprintGoals,
  fillNotices` on the pool (`internal/verb/prime.go:201-204`) and keeps doing
  so. The `prime` payload is neither a durable artifact nor a verdict — the
  entity reference lists it among "Derived views — not entities"
  (`docs/v0-entity-state-reference.md:1111`) — and task #2's owner ruling of
  2026-08-13 already chose the narrow fix for the one tear it had: `cappedSlugs`
  (`internal/verb/prime.go:368-370`) and `cappedTaskRefs` (`:437`, called three
  times from `fillTaskLists` at `:408`, `:413`, `:418`) fold each count and its
  list into ONE statement with `COUNT(*) OVER ()`, so the pair that could tear
  cannot — the code says so in its own words at `:435-436`, "List and total come
  from that one statement, so the pair cannot tear between two read
  transactions." `dump_divergence` is the one member of the payload that is a
  verdict, and it is the one this amendment moves.
- **It does not touch the write pipeline's own pre-write divergence check.**
  `divergenceCore` (`internal/verb/pipeline.go:357-`) opens its own
  `schema.OpenRead` pool (`:393`) and serializes against it (`:398`) at the top
  of **every** write verb (`Write` calls it at `:165`). Same defect class, same
  one-line fix shape — and a read transaction there would sit in front of the
  write pipeline's own BUSY budget, in the same process, which nobody has
  measured. Filed as task **#217** ("the write pipeline's pre-write divergence
  check serializes the live database untransacted (divergenceCore, same class
  as #180/#214)", OPEN), whose note states the order: "lands after #214 (same
  BeginRead wrap), gated on measuring the write pipeline's BUSY-budget
  interaction first." Named so the gap is a decision, not an oversight, and
  named in §3.1 for the same reason.
- **It does not rewire the write pipeline's tail.** `derived.Writer.All`
  (`internal/derived/derived.go:109-121`) keeps passing the `*sql.DB` that
  already holds the exclusive lock and takes no transaction. Its only contact
  with this change is `writeState`'s retype, which it satisfies unchanged.
- **It does not revisit #180's partition.** R1's live serialization stays
  inside `verify`'s transaction and R1's check-2 pass over the rebuilt private
  temp database stays outside it (`TC-OBS-142`,
  `docs/v0-test-design.md:3653`). Nothing in `internal/dump`, `internal/verify`
  or `internal/rules` is edited.
- **It does not edit `docs/v0-spec.md` §8.1.** Its clause is already stated
  over any serialization pass — see "What changes", item 2.
- **It does not edit `docs/v0-entity-state-reference.md`.** `E-SIDECAR`
  (`:1106`) enumerates the sidecar's states — matching /
  mismatched-but-regeneration-equal / mismatched-and-differing / absent,
  crossed with dump-presence — and says nothing about how the regeneration is
  read; the states are unchanged by this amendment. §4's derived-view paragraph
  argues derivation and identity, and its "Their content is a total function of
  database content" bullet (`:1124`) is the same bullet #180 declined a rider
  on (its unpinned choice 6, landed as "no rider"). The "Derived views — not
  entities" line (`:1111`) already names `dump.sql`, `STATE.md` and the `prime`
  payload, and none of the three changes status. Revision **40** (`:3`) stands.
- **It does not change a byte of any dump or of `STATE.md`.** With no
  concurrent writer — every test, every hook run and nearly every human
  invocation — the output is identical, which the determinism suite is the
  control for.
- **It does not add a refusal code, a token, a flag or a verb.** `busy` (exit
  2) is already shipped — §3.1's write-connection bullet states it at
  `docs/v0-spec.md:1308` and the durable-artifact bullet repeats the reader's
  first-statement case at `:1336-1337`.
- **It does not adopt WAL** and does not touch the journal mode
  (`docs/v0-spec.md:1344-1346`).
- **It does not cover the sidecar/tracked-file reads gating `prime`'s DB
  sub-pass.** `divergenceReport`'s `os.ReadFile` of the tracked dump and the
  sidecar, and the hash compare over them (`internal/verb/prime.go:575-587`),
  run before any transaction — filesystem inputs outside §3.1's class ("from
  the database"). A DB write landing between that read and `BeginRead` is not
  covered; the verdict the DB sub-pass then returns is still correct for the
  state it read (such a write makes the database genuinely diverge from the
  tracked dump), so no task is filed. Obligation 1's fixture holds the
  tracked dump and the sidecar static throughout.

## Consequences accepted

- **The exit-2 `busy` population grows for `prime` and `state`**, exactly as
  #180 accepted it for `dump` and `verify`. No new code, no new message, no new
  refusal code: a class of invocation that used to succeed with torn data now
  sometimes refuses honestly. That is the trade this amendment exists to make.
- **A read verb can now cause a write verb's BUSY on two more paths.** A writer
  arriving inside `state`'s render, or inside `prime`'s divergence
  serialization, waits within `busy_timeout` (**5000 ms**,
  `internal/schema/schema.go:59`) and, failing, ends BUSY. The windows are the
  two smallest §3.1 now names: three statements for `state`
  (`internal/state/state.go:58`, `:109`, `:137`) and sixteen for `prime`'s
  branch, against `verify`'s battery, which includes a whole rebuild of the
  tracked dump into a temp database.
- **`prime`'s cost is on the mismatch branch only.** The verb every agent
  session starts with takes no lock at all when the sidecar matches
  (`internal/verb/prime.go:585-587`); when it does not match, the 16-statement
  pass it already ran now runs under a SHARED lock. This is stated because
  "prime got slower" would otherwise be the first thing a reader assumes.
- **The generated pre-commit hook gains two new failure modes, both honest and
  both retryable.** The hook runs `verify --fast --quiet`, `prime --json`,
  `dump` and `state` as one serial chain in one process
  (`internal/scaffold/templates/hooks/pre-commit:9`, `:15`, `:19`, `:20`), so
  it never contends with itself; a **second process** writing during a commit
  is what can now make `prime --json` exit 2 ("prime did not complete ... —
  re-run; not bypassable as RED", `:15`) or `selftracked state` exit 2
  ("STATE.md refresh FAILED — aborting commit", `:20`). Both abort the commit
  and both are fixed by re-running it. The alternative that this amendment
  rejects is a commit gated on a verdict about no state.
- **`internal/derived` gains four methods and one import edge**, and
  `Writer.State` survives with no production caller. The package already
  offers per-site combinations by design — "Nor does it force the full triad on
  every caller — the sites need three different combinations ... and each has
  its own method" (`internal/derived/derived.go:13-16`) — so a fourth
  combination is the shape the package was built for, and the render/land split
  is what puts the file write outside the lock.
- **Publication: nothing new is exposed.** No new value is read, stored,
  printed or written to the dump or to `STATE.md`.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one. The
scope, the §3.1 wording, the one-seam default and the consequence above come
from the orchestrator's rulings of 2026-08-30; those rulings are
**orchestrator-reversible** and the owner may reverse any of them. The items
below are not ruled at all.

1. **Whether `derived.Writer.State` is kept or deleted.** Recommended: **kept**
   and retyped. It has no production caller after the split, but deleting it
   forces edits to three test call sites
   (`internal/derived/derived_test.go:157`, `:207`, `:277`) that this change
   does not otherwise need, and obligation 6's whole point is that those files
   compile unedited.
2. **The names `RenderState` / `WriteStateText`.** `WriteStateText` is chosen
   to echo `Sidecar(text []byte)`'s "the caller already has the bytes" shape
   (`internal/derived/derived.go:136-143`); `StateText` and `LandState` are
   equally correct and the applier may prefer either.
3. **Whether the seam is one variable or two.** Recommended: one, per the
   ruling's default, since both sites are in package `verb` and both hand out a
   `*sql.Tx`. If the applier finds the point-label switch harder to read than
   two variables, two named `afterPrimeReadClose` / `afterStateReadClose` plus
   their open twins are the alternative, at the cost of four package-level vars
   where one does.
4. **Whether `TC-OBS-148` (obligation 5) lands at all.** It is the drafter's
   addition beyond the shape the ruling named — a control that the
   matching-sidecar branch stays lock-free. Recommended: **land it**; the
   property it pins is the one a later "simplification" would take away first.
5. **Whether §6.2's `state` row (`docs/v0-spec.md:2218`) gains a clause.**
   Recommended: **no**, on §8.1's own stated principle. If a reviewer wants the
   verb table to carry it, the conservative clause is one phrase on that row:
   "the render runs inside the single read transaction §3.1 requires,
   `spec:§3.1`".
6. **`Rollback` versus `Commit` to close.** Recommended: `Rollback`, matching
   `internal/dump/verb.go:83` and `internal/verify/verify.go:79`/`:89`. Both
   are correct on a read-only transaction.
7. **Where `prime`'s transaction is opened within the mismatch branch** — at
   the top of `divergenceReport` versus after the hash comparison. Recommended:
   **after**, so the file reads and the hash comparison stay outside the lock;
   they touch no database.

## Forks for the owner

None. The four forks the drafting context raised were dissolved before this
draft: scope was fixed by §3.1's own class and the owner's recorded order
("dump and verify first, then prime/state"); the §3.1 wording is settled by the
sentence the spec already carries, which names #214 by number; `prime`'s other
six steps are outside the class and were already answered by task #2's ruling;
and the seam question is settled by `afterTable` being package-private, which
is a fact about the code rather than a judgment. What remains for the owner is
ratification of the amendment itself, plus the consequence stated above: two
more verbs can now end BUSY, and the generated pre-commit can abort on it.

## Evidence anchor

Measured 2026-08-30 against this working tree at commit `33284d9e8af0`
(`git rev-parse HEAD`). Tracker anchor: `.selftracked/dump.sql` sha256
`e749ab9b78c0` (sha12; `shasum -a 256 .selftracked/dump.sql`), **1686** lines
(`wc -l`). The working tree carries no modified tracked file at drafting (`git
status --porcelain`: one untracked sibling proposal directory).

**No new concurrency probe was run, deliberately.** The tear and its removal
are #180's published evidence — its case A (two reads on a pool return
different committed states, `tear=true`) and case B (the same reads inside one
`BeginTx(ctx, &sql.TxOptions{ReadOnly: true})` agree, and the writer ends
`database is locked (5) (SQLITE_BUSY)` after its full budget, `tear=false`),
recorded at
`openspec/changes/a-durable-artifact-is-read-from-one-instant/proposal.md:585-596`.
`dump.Serialize` is unmodified since that landing and is reached identically
from `internal/verb/prime.go:590`; re-deriving the same measurement would
duplicate published evidence. What is NOT proved by it — that the property
holds through **these two call paths** — is what test obligations 1 and 3
exist for, and neither can be run before the seam exists. **No command in this
drafting pass wrote to `.selftracked/`, and no `sqlite3` was run against it.**

The five production `dump.Serialize` call sites, re-counted this pass and
unchanged from #180's anchor except for `prime`'s line number, which moved from
`:536` to `:590`:

    $ grep -rn 'dump\.Serialize(' internal test --include='*.go' | grep -v _test.go
    internal/derived/derived.go:160:	text, err := dump.Serialize(ctx, db)
    internal/verify/rules_fs.go:52:	regen, err := dump.Serialize(ctx, db)
    internal/verify/rules_fs.go:145:	redumped, err := dump.Serialize(ctx, rdb)
    internal/verb/prime.go:590:	regen, err := dump.Serialize(ctx, db)
    internal/verb/pipeline.go:398:	regen, err := dump.Serialize(ctx, db)

The partition after this amendment: `rules_fs.go:52` is inside `verify`'s
transaction (#180); `rules_fs.go:145` (the rebuilt private temp database) is
deliberately outside it (#180, `TC-OBS-142`); `derived.go:160` keeps the pool
it already holds the exclusive lock on; **`prime.go:590` moves inside a
transaction here**; `pipeline.go:398` keeps the pool and is task #217.

Statement counts, with their commands:

    $ grep -c "name:" internal/dump/serialize.go
    12

Twelve tables plus three header statements (`internal/dump/serialize.go:188`,
`:193`, `:196`) and one archive-boundary statement (`:207`) — **16** statements
in `prime`'s divergence pass.

    $ grep -n 'db\.QueryContext\|db\.QueryRowContext' internal/state/state.go
    58:	rows, err := db.QueryContext(ctx, `
    109:	rows, err := db.QueryContext(ctx,
    137:	rows, err := db.QueryContext(ctx,

Three statements in `state`'s render — one per section, which is why the tear
there is cross-section and not count-versus-list.

The mechanism this amendment reuses, read this pass:
`schema.Queryer` (`internal/schema/schema.go:90-93`, `QueryContext` /
`QueryRowContext`); `schema.BeginRead` (`:107-113`,
`db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})`), whose doc comment already
states the obligation this proposal meets — "close it as soon as the READ pass
returns and before any output byte is written ... Rollback is the close for a
read" (`:104-106`); `busy_timeout(5000)` (`:59`).

The seam pattern, read this pass:

    $ grep -rn 'afterTable\|afterReadClose\|afterRule' internal --include='*.go'
    internal/dump/verb.go:50,55,84-85          (afterReadClose, the close point)
    internal/dump/serialize.go:257-258,263-268 (afterTable, between two tables)
    internal/verify/verify.go:190-191,197-201  (afterRule, between two rules)
    internal/dump/read_instant_test.go:103,116,163,171   (the setters)
    internal/verify/read_instant_test.go:90,113          (the setter)

`afterTable` is `var afterTable func(table string)` at
`internal/dump/serialize.go:268` — unexported, so unreachable from
`internal/verb`. The landed close-point pattern this proposal copies is
`internal/dump/verb.go:66-98`: `schema.OpenRead` (`:66`), `schema.BeginRead`
(`:73`), `Serialize(ctx, tx)`, then `_ = tx.Rollback()` (`:83`) under the
comment "The read pass is over, so the SHARED lock goes back NOW — before the
output branch below", then the seam (`:84-85`), then the error branch, then the
output (`:96`, `:98`). `verify` closes the same way — `BeginRead` at
`internal/verify/verify.go:75`, a `defer` rollback for the error paths at
`:79`, and the clean close before the report is rendered at `:89`.

Documents read this pass: `docs/v0-spec.md` (`:13`, §3.1's bullet
`:1312-1350`, §8.1 `:2494-2510`, §6.2's `state` row `:2218`, §9 `:2838`, the
revision history's tail `:1151-1171`); `docs/v0-test-design.md` (`:3`,
`:1001-1006`, `TC-REG-46`/`TC-REG-47` `:4061-4062`, `TC-REG-48` `:4063`,
`TC-OBS-140`/`TC-OBS-141` `:3690-3691`, `TC-OBS-142` `:3653`, `TC-OBS-145`
`:3655`, §13 `:4157`); `docs/v0-entity-state-reference.md` (`:3`, `:1106`,
`:1111`, `:1124`);
`openspec/changes/a-durable-artifact-is-read-from-one-instant/proposal.md`
(whole). Tracker records read: `selftracked show '#214' --json` (OPEN, empty
note), `selftracked log '#214' --json` (seq 915, the creation note quoted
above), `selftracked show '#180' --json` (DONE), `selftracked show '#2' --json`
(DONE), `selftracked show '#217' --json` (OPEN). Code read this pass:
`internal/verb/prime.go` (`primeRun` `:171-196`, `buildPrime` `:198-214`,
`cappedSlugs` `:368-370`, `cappedTaskRefs` `:409-437`, `fillDivergence`
`:554-567`, `divergenceReport` `:569-598`); `internal/verb/pipeline.go`
(`step` `:59-68`, `Read` `:302-318`, `derivedWriter` `:281-286`, `wrapTail`
`:288-300`, `divergenceCore` `:351-409`);
`internal/verb/state_verb.go` (whole); `internal/derived/derived.go`
(package doc `:1-17`, `Stage` `:41-60`, `Options` `:62-81`, `All` `:104-121`,
`Sidecar` `:136-143`, `State` `:145-150`, `writeDump` `:157-168`, `writeState`
`:177-195`); `internal/state/state.go` (`:1-60`, function list);
`internal/schema/schema.go` (`:11-21`, `:56-119`);
`internal/dump/serialize.go` (`:145-268`); `internal/dump/verb.go`
(`:40-95`); `internal/verify/verify.go` (`Run` `:55-90`, `:180-201`);
`internal/dump/read_instant_test.go` (`:85-180`);
`internal/scaffold/templates/hooks/pre-commit`.

## Verification

Run at application time; every one must exit 0.

1. `go test ./internal/... ./test/...` — the whole suite, including
   `internal/derived`'s three unedited `.State(` call sites and `internal/verb`'s
   existing `prime` and `state` suites, which obligation 6 requires to stay
   green with a `*sql.DB` passed.
2. The four seam tests of obligations 1-4 and the control of obligation 5, run
   with `-race` and with `-count` above 1, since what they assert is an
   ordering.
3. `make gates` exits 0 (`Makefile:160` — build, vet, test, lint, fix-check,
   vuln, check-pins, check-copies, check-doc-links, check-test-design, test-e2e,
   binaries).
4. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   exits 0 with §13's totals recomputed, never hand-edited.
5. The determinism suite is **unchanged and green**: `go test
   ./test/determinism/...` — no fixture re-dated, no digest moved. It tests
   `dump.Serialize` only (`grep -n 'func Test'
   test/determinism/determinism_test.go`) and is the control for the dump
   only; a moved digest would mean the transaction changed a dump byte, which
   this amendment states it does not. `STATE.md`'s byte-stability is not this
   suite's claim: it rests on `TestStateWritesRenderByteEqual`
   (`internal/verb/state_verb_test.go:37-52`), obligation 3's byte-equality
   assertion, and step 6's manual sha256 below.
6. `selftracked prime --json`, `selftracked state` and `selftracked verify` on
   this repository's own tracker produce the same payload, the same `STATE.md`
   bytes and the same verdict as before the landing; the sha256 of the
   regenerated `STATE.md` equals the tracked file's.

## Application addendum (2026-08-30)

Applied against `a3dbe2b4b5cc` (`git rev-parse HEAD` at application) — six
files changed, one added: `docs/v0-spec.md`, `docs/v0-test-design.md`,
`internal/derived/derived.go`, `internal/verb/pipeline.go`,
`internal/verb/prime.go`, `internal/verb/state_verb.go`, and the new
`internal/verb/read_instant_test.go` (`git diff --stat`: 188 insertions, 23
deletions across the six, plus the test file). Every drafting-time anchor was
re-derived before editing; the numbers below are the LANDED ones. Proposal
commit `3ffb993`; applying commit `2693465`; bookkeeping commit `092bdcc`.

**Anchors as landed** (all re-derived this pass, not carried from drafting):

- `docs/v0-spec.md` **revision 3.121** (3.120 at the start of this pass, not
  the 3.117 of drafting): the status line, the §3.1 enumeration (Edit A) and
  the closing parenthetical (Edit B) as the proposal quotes them, and the
  revision-history entry filling the `(rev 3.120) → this revision.`
  placeholder with a fresh `(rev 3.121) → this revision.` after it.
- `docs/v0-test-design.md` **revision 69** (68 at the start of this pass, not
  the 64 of drafting), with its own "Revision 69 records the amendment ..."
  paragraph in revision 68's form.
- **The five ids are `TC-REG-49`, `TC-REG-50`, `TC-OBS-152`, `TC-OBS-153` and
  `TC-OBS-154`** — not the drafting placeholders `TC-OBS-146`–`TC-OBS-148`,
  which the `the-hook-copies-are-gated` landing had taken. Re-derived with the
  two greps the proposal names: the maxima at application were `TC-REG-48` and
  `TC-OBS-151`. Placement is by SUBJECT, following #180's own practice rather
  than the proposal's ordinal "lands after" column: the two `prime` rows in
  §8.1 (`prime` and its human digest) after `TC-OBS-107`, the `state` row in
  §8.4 (the file, dump and history surfaces) after `TC-OBS-141`, beside the
  sibling amendment's own close-point row, and the two `TC-REG` rows after
  `TC-REG-48`.
- §13 recomputed by `python3 scripts/check-test-design.py --manifest
  test/expected-fail.txt`, which reports `OK: 1813 cases, 28 prefixes` —
  `contract` 1587, `char` 176, `regression` 50.
- `docs/v0-spec.md` §8.1 **not edited**, as item 2 argues.
  `docs/v0-entity-state-reference.md` **not edited**; revision 43 stands (43,
  not the 40 of drafting — three sibling landings moved it, none of them this
  amendment's).

**The seven unpinned choices, each landed as its recommended outcome:**

1. **`derived.Writer.State` kept and retyped** to `schema.Queryer`
   (`internal/derived/derived.go:151`). `internal/derived/derived_test.go`
   compiles and passes unedited, which is obligation 6's measurement.
2. **The names `RenderState` / `WriteStateText`** (`:162`, `:169`), as drafted.
3. **One seam variable, not two**: `readInstantSeam`
   (`internal/verb/pipeline.go:339`) with the four literals as package
   constants (`:325-328`) and a one-line `atSeam` helper (`:341`), so each
   call site reads as one statement.
4. **`TC-OBS-153` (obligation 5) landed** — the matching-sidecar branch takes
   no transaction.
5. **§6.2's `state` row gains no clause**, on §8.1's own one-statement
   principle.
6. **`Rollback` closes both transactions** (`internal/verb/prime.go:604`,
   `internal/verb/state_verb.go:51`).
7. **`prime`'s transaction opens AFTER the hash comparison**
   (`internal/verb/prime.go:595`), so the file reads and the compare stay
   outside the lock.

**Deviations from the proposal's letter, disclosed:**

1. **`stateRun`'s render refusal returns through `//nolint:wrapcheck`, not a
   pass-through helper.** `stateRun` must carry the render's failure out past
   the transaction's close unchanged; `wrapcheck` reports a returned variable
   whose origin is an external package while accepting the identical
   direct-call form (measured both ways this pass). An earlier pass of this
   change routed the error through an unexported pass-through function,
   `renderRefusal`, to dodge the lint without a suppression. The orchestrator
   ruled for the package's own established precedent instead: this same
   package already carries the identical class of error under
   `//nolint:wrapcheck // wrapTail applied this tail's own prose already` in
   `regenerateDerived` (`internal/verb/pipeline.go:267`), and `stateRun`
   (`internal/verb/state_verb.go`) now returns its refusal through the
   identical annotation with the identical justification, rather than adding
   a second, one-off answer to the same problem. No pass-through helper
   exists in `internal/verb` after this pass. `make lint` is green.
2. **The two negative controls are coded, and coded DETERMINISTICALLY, rather
   than left as the stated "the same test with the pool passed" that #180's
   landed rows carry.** `TestPrimeDivergencePoolControlTears` and
   `TestStateRenderPoolControlTears` drive the pass through a
   `schema.Queryer` (`writeAtQuery`) that commits one write immediately before
   a chosen `QueryContext` of the pass — before the first table read for the
   serializer, before the third section for the render. `internal/dump`'s
   `afterTable` is package-private and unreachable from `internal/verb`, which
   is the proposal's own reason for the seam; this wrapper is the same idea
   built from the exported interface, and it makes the tear a fact the test
   OBSERVES rather than one it asserts by construction. The controls prove
   what obligations 1 and 3 name: a header high-water of `tasks=1` against two
   serialized task rows, and a render matching neither the pre-write nor the
   post-write one.
3. **Both ordering tests additionally assert the writer is still blocked** at
   the moment the pass begins (`stillBlocked`), which the obligations imply
   ("waits until that writer is blocked rather than merely scheduled") but do
   not state as an assertion. Without it a writer that had already finished
   would satisfy the ordering by accident.
4. **The seam's declaration sits in `internal/verb/pipeline.go`, beside
   `Read`**, rather than in either call site's own file: one variable serves
   two files, and `Read` is the function both call sites' transactions are
   opened inside.

**Verification evidence, run at application:**

1. `go test ./internal/verb/ ./internal/derived/ ./internal/state/ -count=1
   -race` — exit 0. The five new tests plus the two controls pass with
   `-count=2 -race` as well (the obligations are orderings).
2. `make lint` — exit 0, `0 issues`, no `nolint` added anywhere.
3. `make gates` — exit 0 (build, vet, test, lint, fix-check, vuln,
   check-pins, check-copies, check-doc-links, check-test-design, test-e2e,
   binaries).
4. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt` —
   `OK: 1813 cases, 28 prefixes`.
5. `bash scripts/check-doc-links.sh` — exit 0.
6. **`STATE.md` byte-stability, twice.** On a throwaway tracker (fresh `init`,
   two `create`s): two consecutive `state` runs produce the same sha256. On a
   COPY of this repository's own tracker, `state` rewrote `STATE.md` to the
   byte-identical file (sha256 `c4a21d62287b` before and after), and `dump
   --stdout` matched the tracked `.selftracked/dump.sql` (sha256
   `3bc5225c2ada`). In the checkout itself, `verify --quiet` exits 0 (advisory
   R13 only, pre-existing) and `prime --json` reports `dump_divergence:
   false`; `.selftracked/` and `STATE.md` are untouched by this landing
   (`git status --porcelain`).
7. **Independent verifier, 2026-08-30: nine criteria PASS** — `BeginRead`/
   `Rollback` order held at both sites, the seam nil in production, seven
   `-race` tests plus `TestStateWritesRenderByteEqual`, `make lint` 0 with the
   one ruled `nolint`, a live throwaway's byte-identical `STATE.md`, a
   corrupted sidecar handled per §8.4, spec/test-design/§13's 1813 cases held
   consistent, and `make gates` 0.
   As of dump `4f54f373a710`.
