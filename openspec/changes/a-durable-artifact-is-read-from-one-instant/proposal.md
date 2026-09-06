# Change: a durable artifact is read from one instant

Target: `docs/v0-spec.md` §3.1 "SQLite posture (normative)"
(`docs/v0-spec.md:1145-1169`), whose write-connection bullet already states
what a **read** verb meets while a writer holds the exclusive lock — "a
concurrent read verb can receive `SQLITE_BUSY` for the duration of a write
verb (including its dump-regeneration tail) — both sides retry within
`busy_timeout`, and a final BUSY is exit 2 `{"error":{"code":"busy"}}`"
(`docs/v0-spec.md:1160-1162`) — and never states what a read verb sees
while a writer is **not** holding it. §3.1 gains the read-side twin of that
sentence. Also `docs/v0-spec.md` §8.1 "Serializer contract"
(`docs/v0-spec.md:2252`), which fixes the serializer's OUTPUT grammar and
says nothing about the read that produces it; it gains one clause that
cross-references §3.1. Revision bump: **revision next** at application time
(3.110 is current at drafting, `docs/v0-spec.md:13`).

Code at application time: `internal/schema/schema.go` (a new read-transaction
helper beside `OpenRead`, `internal/schema/schema.go:77`);
`internal/dump/serialize.go` (`Serialize` `:159`, `writeHeader` `:187`,
`archiveBoundary` `:206`, `writeTable` `:217` — five query sites, `:189`,
`:194`, `:197`, `:208`, `:233`); `internal/dump/verb.go:58-64` (the
standalone verb's `OpenRead` + `Serialize` pair);
`internal/verify/verify.go` (`Run` `:59`, `stage0` `:83`, `stage1` `:122`);
`internal/verify/rules_fs.go` (`r1` `:50`, `r1StateCheck` `:93`, `r2` `:160`,
`r3` `:207`, `r5` `:255`, `r10` `:340`, `r10IdleDays` `:359`,
`r10IdleEpics` `:375`, `r13` `:443`, `r16` `:482`); `internal/rules`
(`DBOnly` `:29`, `R4` `:50`, `r6` `:93`, `r7` `:123`, `r8` `:158`,
`refExists` `:201`, `r9` `:233`, `boundaryViolation` `:274`, `r12` `:333` in
`internal/rules/rules.go`; `R17` `internal/rules/r17.go:159` and
`textScan.run` `:174`). The callers that keep passing a pool and must keep
compiling: `internal/derived/derived.go:160`, `internal/verb/prime.go:536`,
`internal/verb/pipeline.go:398`, and `internal/verify/rules_fs.go:145` (R1's
nested pass over the rebuilt temp database).

Riders at application time: `docs/v0-test-design.md` (**rev 55** at
drafting, `docs/v0-test-design.md:3`; §13's totals at `:3945` — "As of
revision 55: **1765 cases** across 28 section prefixes"), which gains the
rows below and has §13 recomputed by `python3
scripts/check-test-design.py --manifest test/expected-fail.txt`, **never by
hand**; its own status line and its "Revision N records the amendment …"
entry both take **revision next** at application time, in the form revision
55's entry uses (`docs/v0-test-design.md:815`).
`docs/v0-entity-state-reference.md` (**rev 36** at drafting, `:3`)
is **not** edited — see "What this change does NOT do".

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql` or to the spec's §5 DDL block.** No new verb, no
new flag, no new positional, no change to any verb's arity, no change to any
`--json` document, no new refusal code. **No rule changes partition**: the
fast set is byte-for-byte the set it is today (`docs/v0-spec.md:2178-2182`).
**No dump byte changes**: with no concurrent writer, `dump` and `verify`
produce exactly what they produce today.

Status: **proposed** · task **#180** ("Standalone dump and verify read
untransacted: torn tracked artifacts under concurrent writes", OPEN,
filed 2026-08-12), re-derived OPEN against this tree by an actuality pass on
2026-08-29 · **owner ratification pending** — the section-by-section scope
below follows the orchestrator's rulings of 2026-08-29 on the drafting
context's four forks, not an owner ruling, and every one of those rulings is
named where it lands. Review tier FULL (plan §5, D-EP7 —
`docs/v0-execution-plan.md:294`, mandatory for anything touching the spec).

The owner's standing direction recorded in #180's own note is quoted as the
ground of the scope: "Direction: transaction dump and verify first (the
durable-artifact surfaces), then prime/state - #2 carries the narrow prime
fix."

Every line citation in this document is a **drafting-time** one, true
against commit `a1fe202ff2ac` (`git rev-parse HEAD`, run at drafting). A
landing will move some of them; the landed locations belong in the
application addendum.

## Why

### The two durable surfaces are composed from many instants

`dump`'s standalone path opens a plain pool — `schema.OpenRead(dbPath)`,
`internal/dump/verb.go:58` — and calls `Serialize(context.Background(), db)`
(`:64`) on it. `Serialize` (`internal/dump/serialize.go:159-181`) issues its
statements one autocommit at a time: `writeHeader`'s three
(`schema_version`, `MAX(tasks.id)`, `MAX(artifacts.id)` —
`internal/dump/serialize.go:189`, `:194`, `:197`), `archiveBoundary`'s one
(`:208`), and one `QueryContext` per entry in `tables` (`:233`). `tables`
holds **12** entries (`internal/dump/serialize.go:40-94`; `meta`,
`path_dictionary`, `epics`, `epic_criteria`, `tasks`, `task_links`,
`stories`, `worklog`, `artifacts`, `task_artifacts`, `epic_artifacts`,
`events`), so one standalone `dump` is **16** independent statements against
a pool that takes no lock and pins nothing.

`verify` opens the same kind of pool (`internal/verify/verify.go:65`) and
hands the one `*sql.DB` to `stage0` (`:83`) and `stage1` (`:122`), which
hands it to every rule. Counted at drafting, not estimated:

    $ grep -n "db\.QueryContext\|db\.QueryRowContext\|db\.ExecContext" \
        internal/verify/*.go internal/rules/*.go | grep -v _test.go | wc -l
    26

Twenty-six sites — 7 in `internal/verify/rules_fs.go`, 2 in
`internal/verify/verify.go`, 16 in `internal/rules/rules.go`, 1 in
`internal/rules/r17.go` — and `internal/dump/serialize.go` adds the 5 above,
**31** for that grep. It matches the receiver name `db`, so it is not the
whole set: `internal/rules` also queries through two of its own interfaces,
whose receiver is `q`, and the companion grep (evidence anchor) finds **3**
more — `internal/rules/stories.go:120`, `:183` and
`internal/rules/epics.go:56`. The blast radius is therefore **34**: 29 in
`internal/verify` plus `internal/rules`, 5 in `internal/dump`. The task
note's "~29" is the tracker's own approximation; it is neither confirmed nor
reconciled here, and this proposal uses its own count, whose two commands
are quoted in the evidence anchor so a reader can re-run them.

**R1 is the sharpest case.** `r1` (`internal/verify/rules_fs.go:50`) opens
its body with `dump.Serialize(ctx, db)` (`:52`) — a whole second 16-statement
pass over the LIVE database, inside a rule battery whose other rules are
themselves separate statements against the same pool. So a single `verify
--full` composes its RED/GREEN verdict from up to 42 separately-scheduled
reads of a database another process may commit to between any two of them.
A verdict that spans two committed states is a verdict about no state.

### The write pipeline is safe, and that is what shows the read side is not

`Write` opens through `schema.OpenWrite` and regenerates the pair on the
SAME handle (`internal/verb/pipeline.go:207` → `regenerateDerived` `:262` →
`derivedWriter().All(ctx, db)` `:266` → `dump.Serialize(ctx, db)`,
`internal/derived/derived.go:160`). `writePragmas` is what makes that safe,
and the code says so in its own words
(`internal/schema/schema.go:66-69`): "writePragmas take the exclusive lock at
the connection's first write and hold it until close". The write path's dump
therefore already reads one instant — because a lock happens to be held for
another reason. The standalone verbs hold nothing.

### §3.1 already models concurrent local access; it models only the other half

Fork 9.1 of the drafting context asked whether §3.1's BUSY sentence already
governs #180. It does not, and the two are different modes:

- §3.1's sentence is about a reader that arrives **while a writer holds the
  exclusive lock**. That reader waits within `busy_timeout` and, failing,
  exits 2 `busy`.
- #180's tear is composed from statements issued **before and after** a
  writer's commit, each individually lock-clean. No statement ever sees
  BUSY; the reader is simply told two different truths.

Under the journal mode the specification requires — WAL is ruled out and
"the default rollback journal stands"
(`internal/schema/schema.go:53-55`) — a reader that holds ONE deferred
transaction keeps its SHARED lock from its first read to its COMMIT, so a
concurrent writer cannot commit in between: it waits within `busy_timeout`
(**5000 ms**, `internal/schema/schema.go:59`, mirrored in the spec's DSN
bullet `docs/v0-spec.md:1152-1155`) or ends BUSY — **exactly the §3.1 outcome
already specified for the other direction**. This amendment therefore
extends §3.1 rather than contradicting it. Both halves were measured; the
transcript is in the evidence anchor.

### The "multi-writer" non-goal is about merge, not about two local processes

Fork 9.2. "multi-writer merge (never, by thesis)" (`docs/v0-spec.md:1102`)
and "multi-writer anything (never, by thesis)" (`:3739`) both sit in
lists about **independently evolved trees**: `:1102`'s neighbours are a web
UI, doc-lint and MCP, and `:3739`'s are external-tracker references and a
curated roadmap view; the phrase's other context, `:1063`, is axiom 3 —
"Single writer at a time; git is the only sync channel… The niche's most
popular tool abandoned single-writer for a multi-writer backend". That is a
statement about sync topology. §3.1 already specifies two local processes on
one file, and specifying BUSY/retry/exit-2 for them would be a strange thing
to do if the thesis excluded them outright. The non-goal is not touched by
this amendment and does not exempt the defect.

## What changes

### 1. §3.1 — the read-side twin of the BUSY sentence

Proposed wording, added to §3.1's normative bullets after the
write-connection bullet:

> A verb that composes a **durable artifact or a verdict** from the database
> reads it inside **one deferred transaction**, so the artifact describes
> **one instant**: the standalone `dump` verb's whole serialization pass and
> `verify`'s whole battery — stage 0 and stage 1, both partitions — each run
> inside a single `BEGIN` taken on the read connection, and every statement
> of that pass sees the same committed state. A writer that arrives meanwhile
> waits within `busy_timeout` (5000 ms) and ends BUSY exactly as this section
> already states for the other direction. Nothing changes for a reader's
> FIRST statement: it can still meet a writer's exclusive lock, retry within
> `busy_timeout`, and exit 2 `{"error":{"code":"busy"}}`. The write
> pipeline's own dump/`STATE.md` regeneration tail needs no such
> transaction and does not take one — it runs on the connection that already
> holds the exclusive lock from its first write.

Properties, each with its ground:

- **Deferred, not immediate.** `BEGIN IMMEDIATE` announces a write intent
  from a connection opened `query_only(1)` (`internal/schema/schema.go:64`)
  and would contend with writers on a pure read. Rejected.
- **A transaction, not a held connection.** A `*sql.Conn` taken from the
  pool with no `BEGIN` gives no multi-statement snapshot under the rollback
  journal — each autocommit statement re-reads current committed state.
  Rejected, and measured: the evidence anchor's case A tears with a pool and
  case B does not tear inside a transaction.
- **The word is "one instant", not "a snapshot".** Under the rollback
  journal the reader does not get a private snapshot; it gets a SHARED lock
  that stops the world for the length of the pass. The consequence is
  stated below rather than hidden behind the softer word.

### 2. §8.1 — one clause, cross-referencing §3.1

§8.1 fixes the dump's output grammar and is silent on the read. Proposed
wording, one clause appended to §8.1's contract:

> The serializer's read is **one instant**: a serialization pass runs inside
> the single read transaction §3.1 requires of a durable artifact, so the
> header's `schema_version` and tasks/artifacts high-water numbers and every
> row below them are drawn from one committed state.

The mechanism is stated **once**, in §3.1; §8.1 names the property and
points there. This is deliberate — a second statement of the mechanism is a
second place for it to go stale.

The specification's status line (`docs/v0-spec.md:13`) and its revision
history both take **revision next** at application time. The history entry
states the premise — a durable artifact composed from many instants — what
§3.1 and §8.1 now say, the scope boundary (`dump` and `verify` only, #214
carries `prime`), and the cost actually paid: a write verb can now wait on a
read verb within `busy_timeout` and end BUSY.

### 3. The helper, and the interface that lets both callers keep working

Drafted in prose; the applier writes the Go.

- `internal/schema` gains one exported helper beside `OpenRead` — proposed
  name **`BeginRead(ctx, db) (*sql.Tx, error)`** — which starts
  `db.BeginTx(ctx, …)` on a connection from an `OpenRead` pool and returns
  the transaction. The `query_only(1)` pragma stays; the helper adds no
  pragma of its own. Its doc comment states the contract the caller buys: a
  SHARED lock held until `Commit`/`Rollback`, so the pass reads one instant
  and a concurrent writer waits or ends BUSY.
- `dump.Serialize`, `writeHeader`, `archiveBoundary`, `writeTable`,
  `verify.stage0`, `verify.stage1`, every rule function in
  `internal/verify/rules_fs.go` and every exported and unexported query
  function in `internal/rules` take a **small query interface** in place of
  `*sql.DB`. The interface carries exactly the two methods these **34**
  sites use — **`QueryContext(ctx, query string, args ...any) (*sql.Rows,
  error)` and `QueryRowContext(ctx, query string, args ...any) *sql.Row`**.
  What the count covers, stated so it can be re-run: `grep -rn
  'db\.QueryContext\|db\.QueryRowContext\|db\.ExecContext'` over
  `internal/dump internal/verify internal/rules` excluding `_test.go` gives
  **31** — 26 in `internal/verify` and `internal/rules`, 5 in
  `internal/dump` — and the companion grep for the receiver these packages
  also use, `q\.QueryContext\|q\.QueryRowContext\|q\.ExecContext`, gives
  **3** more, all in `internal/rules`
  (`internal/rules/stories.go:120`, `:183`, `internal/rules/epics.go:56`).
  So the true total is **34**: 29 verify/rules sites and 5 dump sites, and
  **not one of them calls `ExecContext`** — both greps matched zero `Exec`
  sites. Proposed name: **`schema.Queryer`**, defined once beside the helper
  rather than duplicated per package.
- **`internal/rules` already carries two interface types of the same
  shape, and they are what the extra three sites sit behind.**
  `Querier` (`internal/rules/stories.go:16`, `QueryRowContext` only) and
  `RowsQuerier` (`internal/rules/stories.go:24`, `QueryContext` only) are
  pre-existing, and between them they type `EpicsWithoutWorkableStory`
  (`internal/rules/stories.go:103`), `StoryToOffer`
  (`internal/rules/stories.go:159`) and `EpicClosedByVerb`
  (`internal/rules/epics.go:54`). One of those is reached from `verify`'s
  own battery: `r10` calls `rules.EpicsWithoutWorkableStory(ctx, db)`
  (`internal/verify/rules_fs.go:341`, inside `r10` at `:340`). **These
  functions need no signature change and are not a hole in the fix**:
  `schema.Queryer`'s method set is a **superset** of both, so passing the
  transaction where a `RowsQuerier` or a `Querier` is expected compiles
  unchanged and the query runs inside the same transaction, closing the tear
  on those paths transitively. Whether the two are then **replaced** by
  `schema.Queryer` or left to coexist is not ruled here — see "Choices this
  ruling does not pin".
- **Both `*sql.DB` and `*sql.Tx` satisfy it**, which is the whole point:
  `dump run` (`internal/dump/verb.go:64`) and `verify.Run`
  (`internal/verify/verify.go:71`, `:74`) pass the transaction, while
  `internal/derived/derived.go:160` (the write pipeline's tail),
  `internal/verb/prime.go:536`, `internal/verb/pipeline.go:398` and every
  existing test keep passing the `*sql.DB` they pass today and keep
  compiling **unchanged**. That is how ruling 3's "the write pipeline is not
  rewired" and ruling 4's signature change hold at the same time.
- **R1's nested pass stays on its own `OpenRead`.**
  `reloadRedump` (`internal/verify/rules_fs.go:120`) rebuilds the tracked
  dump into a temp database and opens it at `:140`, then serializes it at
  `:145`. That file is private to the running `verify`, has no concurrent
  writer, and is not the live tracker; it keeps its own pool and passes a
  `*sql.DB`. **R1's OTHER serialize — `dump.Serialize(ctx, db)` at
  `internal/verify/rules_fs.go:52`, against the LIVE database — runs inside
  `verify`'s transaction**, because it is exactly the pass whose tear the
  task measured.
- **stage0's two PRAGMAs run INSIDE the transaction.** `PRAGMA
  integrity_check`/`quick_check` (`internal/verify/verify.go:89`) and
  `PRAGMA foreign_key_check` (`:95`) are read-only statements and are legal
  inside a transaction; measured against this project's own driver version
  on a `query_only(1)` connection inside a `BeginTx` — `integrity_check`
  returned `ok` and `foreign_key_check` returned no error (transcript in the
  evidence anchor). They run inside, so the container check and the rule
  battery judge the same instant; a stage-0 verdict taken before the
  transaction would be a verdict about a different file state than stage 1's.

### 4. Where the transaction is opened and closed

`dump`'s `run` (`internal/dump/verb.go:49`) and `verify.Run`
(`internal/verify/verify.go:59`) each take the transaction immediately after
`OpenRead` succeeds and release it with `Rollback` — a read transaction has
nothing to commit, and `Rollback` on a read is the cheaper and more honest
close.

**The rollback happens as soon as the read pass returns, and BEFORE any
output is written.** That is the load-bearing half, not merely "before
`db.Close()`":

- In `dump`, `Serialize` returns the **whole** dump text
  (`internal/dump/verb.go:64`) and only then does the verb branch into
  `cli.EmitJSON` (`:73`) or `e.Stdout.Write(text)` (`:76`). Under `--stdout`
  that stream is a real pipe, so a stalled or slow consumer can block the
  write for an unbounded time. The transaction is therefore rolled back
  **immediately after `Serialize` returns**, on both branches — the `--json`
  one and the plain `--stdout` one — and not left to a `defer` that would
  run after the write. A `defer`-only close would hold the SHARED lock for
  as long as the consumer takes to drain, turning a cost bounded by the read
  into one bounded by nothing.
- In `verify`, the transaction is rolled back **right after `Run`'s rule
  battery completes** and before the report is rendered, for the same
  reason: the verdict is fully computed in memory, and rendering it is
  output, not reading.

The `defer db.Close()` both already carry (`internal/dump/verb.go:62`,
`internal/verify/verify.go:69`) stays where it is; it closes the pool after
the transaction is already gone.

## Test obligations

Rows land in `docs/v0-test-design.md`. §13's counts are recomputed by
`python3 scripts/check-test-design.py --manifest test/expected-fail.txt`,
**never by hand** — at drafting the script prints "OK: 1765 cases, 28
prefixes", `TC-REG` 45, `TC-CRIT` 89, `by class: char=177, contract=1543,
regression=45`.

1. **A writer cannot land inside `Serialize`'s pass.** A unit test in
   `internal/dump` drives an **injectable seam between two of `Serialize`'s
   table reads**, with a second `OpenWrite` connection attempting a commit at
   that seam. Assertions: the writer either waits and lands only after the
   dump's last statement or ends BUSY; and the dump's header high-water
   (`MAX(tasks.id)`, `internal/dump/serialize.go:194`) equals the count of
   `tasks` rows the same pass serialized — **the exact tear the task note
   measured** ("header count vs max id mismatch"). Seam mechanism chosen and
   disclosed: an **unexported package-level hook** in `internal/dump`
   (nil in production, called at the end of `writeTable`), set only by an
   in-package test. The alternative — a probabilistic loop with no seam — is
   named in "Choices this ruling does not pin".
2. **The same shape for `verify.Run`, at rule granularity.** A seam after
   R1's live `dump.Serialize` (`internal/verify/rules_fs.go:52`) and before
   the next rule in `stage1`'s slice (`internal/verify/verify.go:122`), with
   a concurrent `OpenWrite` commit attempt at that point: the verdict's two
   halves must describe one instant, and the writer must wait or end BUSY.
3. **The existing suites stay green with a `*sql.DB` passed.**
   `TestSerializer` (`internal/dump/serialize_test.go:72`, the only test in
   that package) and the `internal/verify` suite — **58** `Test…` functions
   at drafting, 39 in `verify_test.go`, 14 in `r17_test.go`, 4 in
   `r11_test.go`, 1 in `r5_argv_test.go` — compile and pass **unedited**,
   which is the measurement that the interface change is source-compatible
   for pool callers.
4. **A `TC-REG` or `TC-CRIT` row per obligation 1 and 2**, each citing
   §3.1's new sentence. Next free ids at drafting are `TC-REG-46` and
   `TC-CRIT-90`; the applier takes the next free ids at application time and
   lets the script recount.
5. **Determinism is unchanged with no concurrent writer.** Rows stating
   that `dump` and `verify` output is byte-identical to today's when nothing
   else touches the database, traced to the determinism suite:
   `test/determinism/determinism_test.go:102`
   (`TestDumpIsIdenticalAcrossTwoSerializationsInOneProcess`), `:120`
   (`TestDumpIsIdenticalAcrossTwoFreshProcesses`), `:223`
   (`TestFixtureDumpDigest`). These are the control that the transaction
   buys consistency and changes no byte.
6. **The BUSY contract on the reader's first statement is unchanged**: a
   reader that starts while a writer holds the exclusive lock still retries
   within `busy_timeout` and still exits 2 `{"error":{"code":"busy"}}`. A
   negative-control row, because a transaction taken one statement earlier
   is the obvious place for that behaviour to shift silently.
7. **The transaction is closed before the first output byte is written.** A
   seam **after `Serialize` returns** in `dump`'s `run`
   (`internal/dump/verb.go:64`) and before the output branch
   (`:73`, `:76`) asserting that the read transaction is already closed —
   an attempted use of it fails, or a concurrent `OpenWrite` commit
   succeeds — at a point where no byte has yet been written. This is the row
   that pins "the read pass, never the output" as the cost bound: without
   it, a `defer`-only close would pass every other obligation here while
   holding SHARED across an arbitrarily slow consumer. **Optional negative
   control**, named but not required: the same assertion driven through a
   real `--stdout` pipe whose reader deliberately does not drain, showing a
   writer still lands while the write is stalled.
8. **R1's nested pass is not in the transaction**: a row pinning that
   `reloadRedump` opens its own connection on the rebuilt temp file
   (`internal/verify/rules_fs.go:140`), so a future refactor cannot fold the
   private rebuild into the live pass and deadlock the battery against
   itself.

The note's **2.6 %** torn-dump figure is **the tracker's own measurement**,
carried in #180's note; it is not re-measured by this proposal and is not
asserted as this document's finding.

## What this change does NOT do

- **It does not touch `prime` or `state`.** The untransacted
  `dump.Serialize` inside `prime`'s `divergenceReport`
  (`internal/verb/prime.go:536`) is the **same defect class**, reached from
  `prime` instead of from `dump`/`verify`. It is filed as **#214** ("prime's
  divergence report serializes the live database untransacted (same class as
  #180)", NEEDS-TRIAGE), whose note reads: "Successor step of #180's own
  direction (dump and verify first, then prime/state): wrap the report's
  serialize in the same read transaction helper #180 introduces. Not folded
  into #180 by the owner's stated order." #214 is the successor step and
  **reuses the helper this amendment introduces** — it needs no new
  mechanism, only a call site. Named so the gap is a decision, not an
  oversight.
- **It does not rewire the write pipeline.** `internal/verb/pipeline.go:207`
  → `internal/derived/derived.go:160` keeps its EXCLUSIVE-connection safety
  and takes no transaction. Its only contact with this change is that it
  keeps passing a `*sql.DB` through the new interface.
- **It does not touch §8.3.** That paragraph is about crash-safety of the
  WRITE path's own regeneration — "The DB is the local truth; a crash between
  steps leaves derived files stale, and the next write (or pre-commit hook)
  regenerates them" (`docs/v0-spec.md:2367-2369`). It describes what happens
  when a process dies between steps, not what a concurrent reader sees. No
  before/after quotation is offered because nothing there is edited.
- **It does not touch `docs/v0-entity-state-reference.md`.** §4's
  derived-view paragraph (`docs/v0-entity-state-reference.md:1032-1058`)
  argues that the dump and `STATE.md` are derived views, on three grounds —
  §8.3's "DB is the local truth", "their content is a total function of
  database content", and R1's three conjuncts — and closes on identity: "the
  dump is a derived view **of some database, not necessarily this one**"
  (`:1058`). Every clause is about **derivation and identity**, not about the
  read procedure's atomicity, so no row changes and the revision does not
  bump. (A one-clause rider on the "total function" bullet is drafted under
  "Choices this ruling does not pin" for a reviewer who reads that bullet as
  a claim about the read.)
- **It does not change any rule's partition.** R1, R2, R3 and R5 stay
  full-only; the fast set stays byte-for-byte the set §7 names
  (`docs/v0-spec.md:2178-2182`).
- **It does not change a byte of any dump.** With no concurrent writer —
  which is every test, every hook run and nearly every human invocation —
  the output is identical.
- **It does not add a refusal code, a flag, or a verb.** `busy` is already
  shipped (`docs/v0-spec.md:1162`).
- **It does not adopt WAL.** The journal mode stays the default rollback
  journal the specification requires (`internal/schema/schema.go:53-55`).
  Changing it would give readers real snapshots and would be a different,
  much larger amendment against a decided point.

## Consequences accepted

- **A full `verify` now holds the SHARED lock for its whole pass.** That
  pass includes `reloadRedump` (`internal/verify/rules_fs.go:120-154`) —
  a full rebuild of the tracked dump into a temp database and a re-dump —
  so on a large tracker it is seconds, not milliseconds. The window is **the
  read pass, never the output**: the transaction closes as soon as the pass
  returns and before the first byte is written ("What changes", item 4), so
  a stalled `dump --stdout` consumer cannot extend the lock hold past the
  reading. A **write** verb
  arriving in that window now waits up to `busy_timeout` (**5000 ms**,
  `internal/schema/schema.go:59`) and, failing, ends BUSY. This is the price
  the specification already accepts in the other direction
  (`docs/v0-spec.md:1160-1162`), now paid symmetrically. It is the single
  largest cost of this change and is stated first for that reason.
- **A read verb can now cause a write verb's BUSY.** Today only a writer can
  block a reader. Measured in the evidence anchor: with the reader inside a
  transaction, the writer's insert returned `database is locked (5)
  (SQLITE_BUSY)` after the full busy budget. Anyone whose habit is "run
  `verify` in one terminal while working in another" will meet this.
- **The exit-2 `busy` population grows.** No new code, no new message — but
  a class of invocation that used to succeed with torn data now sometimes
  refuses honestly. That is the trade the amendment exists to make.
- **The functions holding the 31 `*sql.DB`-typed query sites change
  signature** across `internal/dump`, `internal/verify` and
  `internal/rules`; the three sites behind `internal/rules`' own `Querier` /
  `RowsQuerier` are already interface-typed and keep their signatures, which
  is why the blast radius is 34 sites but not 34 edits. All are internal
  packages; nothing exported outside the module moves. The change is mechanical, and the
  measurement that it is source-compatible for existing callers is
  obligation 3.
- **`internal/schema` gains an exported surface** (`BeginRead` and
  `Queryer`) that did not exist. Before this, no helper in the codebase
  wrapped a read transaction: the three `BeginTx(ctx, nil)` sites —
  `internal/schema/schema.go:139`, `internal/verb/pipeline.go:235`,
  `internal/scaffold/scaffold.go:261` — are all writes.
- **`verify`'s failure surface gains one mode**: the transaction itself can
  fail to begin (a first-statement BUSY), which becomes an infrastructure
  error from `Run`, not a rule violation. `Run`'s own doc comment already
  draws that line — "It returns an error only for infrastructure failures
  (no database, a query that could not run)"
  (`internal/verify/verify.go:55-58`) — so the new mode lands in a category
  that exists.
- **Publication: nothing new is exposed.** No new value is read, stored,
  printed or written to the dump.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.

1. **`sql.TxOptions{ReadOnly: true}` versus `db.BeginTx(ctx, nil)`.** Both
   were measured against this project's pinned driver (`modernc.org/sqlite
   v1.54.0`, `go.mod:15`) and **both are accepted with no error**; the
   driver's `newTx` emits a plain `begin` — deferred — in both cases, and
   `opts.ReadOnly` only suppresses a `beginMode` set from the DSN's
   `_txlock` parameter, which this project never sets. Recommended:
   **pass `&sql.TxOptions{ReadOnly: true}`**, because it is free, it is the
   truthful declaration, and it makes the transaction stay deferred even if
   a future DSN change adds `_txlock=immediate`. If the applier prefers the
   smaller surface, `nil` behaves identically today. Both outcomes stated
   because the brief required the finding either way; the measurement is in
   the evidence anchor.
2. **The seam mechanism for obligations 1 and 2.** Recommended: the
   unexported package-level hook described in obligation 1 — deterministic,
   one nil check on a path already doing I/O per table. The alternative is a
   **probabilistic** test: N repetitions of `dump` against a goroutine
   writing in a loop, asserting no torn header in any run. It needs no
   production-code seam, but it can only fail flakily and cannot prove the
   negative; recommended only as a companion, never as the only row.
3. **`Rollback` versus `Commit` to close the read transaction.**
   Recommended: `Rollback`, per "What changes" item 4. `Commit` is equally
   correct on a read-only transaction and the difference is one word.
4. **Where `Queryer` lives.** Recommended: `internal/schema`, beside
   `BeginRead`, so one definition serves `internal/dump`, `internal/verify`
   and `internal/rules`. The alternative — a copy per package — avoids an
   import edge from `internal/rules` to `internal/schema` at the cost of
   three definitions of one contract.
5. **Whether `schema.Queryer` replaces `internal/rules`' two existing
   interfaces or coexists with them.** `Querier`
   (`internal/rules/stories.go:16`) and `RowsQuerier` (`:24`) predate this
   change and describe the same contract in two halves; `schema.Queryer`'s
   method set is a superset of both, so **coexistence compiles and needs no
   edit** — the three functions they type keep their signatures and still
   run inside the caller's transaction. Recommended: **consolidate** — retype
   `EpicsWithoutWorkableStory`, `StoryToOffer` and `EpicClosedByVerb` on
   `schema.Queryer` and delete the two, for the same reason item 4 gives for
   one definition rather than a copy per package. The cost is the import
   edge from `internal/rules` to `internal/schema` that item 4 already
   weighs, plus touching three signatures this fix does not otherwise need;
   the applier may defer it to its own task without weakening anything here.
6. **Whether `docs/v0-entity-state-reference.md` §4 gains a rider.**
   Recommended: **no** — the paragraph is about derivation and identity, per
   "What this change does NOT do". If a reviewer reads its "their content is
   a total function of database content" bullet
   (`docs/v0-entity-state-reference.md:1042-1046`) as a claim about the read,
   the conservative rider is one clause on that bullet: "a total function of
   **one** database state — the serializer's pass reads inside a single
   transaction, `spec:§3.1`", and the revision bumps to the next free number.
7. **Whether the §3.1 addition is a new bullet or a sentence appended to the
   write-connection bullet.** Recommended: **its own bullet**, because it is
   a rule about READ connections and the bullet it would join is titled by
   its write pragmas. Cost: one more bullet in a normative list.
8. **The new `TC-` ids and their prefixes.** `TC-REG-46` and `TC-CRIT-90`
   are the next free at drafting; the applier takes what is free at
   application time and lets `scripts/check-test-design.py` recount.

## Forks for the owner

None. The four forks the drafting context raised were dissolved by
research — §3.1 governs the other mode (evidence anchor, cases A and B),
the multi-writer non-goal is about merge (`docs/v0-spec.md:1063`, `:1102`,
`:3739`), the `prime` call site is filed as #214, and the mechanism fork is
settled by measurement against the pinned driver. Nothing in this draft
needs a value judgment the owner has not already made in #180's own
direction.

## Evidence anchor

Measured 2026-08-29 against this working tree at commit `a1fe202ff2ac`
(`git rev-parse HEAD`). The concurrency probes ran in a throwaway scratch
directory **outside this repository**, on throwaway SQLite files built for
the probe, using the same driver version this project pins
(`modernc.org/sqlite v1.54.0`, `go.mod:15`) and the same DSN pragmas
(`foreign_keys(1)`, `recursive_triggers(1)`, `trusted_schema(0)`, `_dqs=0`,
`query_only(1)` on the reader, `locking_mode(EXCLUSIVE)` +
`synchronous(FULL)` on the writer). **No command in this transcript wrote to
this repository's own `.selftracked/`**, and no `sqlite3` was run against
it. `busy_timeout` was set to **500 ms** in the probes rather than the
project's 5000 ms, so the runs finish quickly; the outcome class is
unaffected and the elapsed figure below scales with the budget.

Premise — the tear is real, and one deferred transaction removes it. Case A
runs a complete short-lived write verb (open with the write pragmas, insert,
close) between two reads on a pool. Case B runs the identical sequence with
the reads inside one `BeginTx(ctx, &sql.TxOptions{ReadOnly: true})`:

    A: read1=1(<nil>) write=<nil> read2=2(<nil>) tear=true
    B: BeginTx -> <nil>
    B: read1=2(<nil>) write=database is locked (5) (SQLITE_BUSY) after 513ms read2=2(<nil>) tear=false
    B: commit -> <nil>
    B: after commit reader sees 2

Read out: without the transaction the two reads of one logical pass return
**different** committed states — that is #180's tear, reproduced. With the
transaction the two reads agree and it is the **writer** that waits its full
busy budget and ends `SQLITE_BUSY` — which is precisely §3.1's already-
specified outcome, now met from the other side. This is the measurement
behind "Consequences accepted", item 1 and 2.

Driver findings, measured on the same probe:

    BeginTx ReadOnly:true -> <nil>
      integrity_check inside tx -> ok <nil>
      foreign_key_check inside tx -> <nil>
      select inside tx -> 1 <nil>
      commit -> <nil>
    BeginTx nil -> <nil>
    BeginTx Serializable+ReadOnly -> <nil>

Read out: `sql.TxOptions{ReadOnly: true}` is **accepted** by
`modernc.org/sqlite v1.54.0` (unpinned choice 1), and both of stage 0's
PRAGMAs — `integrity_check` and `foreign_key_check` — run **inside** a
deferred transaction on a `query_only(1)` connection and return normally
("What changes", item 3). Corroborated by reading the driver: `newTx` emits
`begin`, upgrading to `begin <mode>` only when `!opts.ReadOnly &&
c.beginMode != ""`, and `beginMode` is set only from the DSN's `_txlock`
parameter, which this project's DSNs (`internal/schema/schema.go:56-69`) do
not carry.

Counts, with their commands:

    $ grep -n "db\.QueryContext\|db\.QueryRowContext\|db\.ExecContext" \
        internal/verify/*.go internal/rules/*.go | grep -v _test.go | wc -l
    26

Zero of the 26 are `ExecContext` (the same grep listing shows every hit as
`QueryContext` or `QueryRowContext`), which is the measurement behind the
two-method interface. Five more sites in `internal/dump/serialize.go`
(`:189`, `:194`, `:197`, `:208`, `:233`) bring that grep's total to 31.

That grep matches on the receiver name `db`, so it cannot see the sites
these packages reach through their own query interfaces. The companion grep
does:

    $ grep -n "q\.QueryContext\|q\.QueryRowContext\|q\.ExecContext" \
        internal/verify/*.go internal/rules/*.go | grep -v _test.go | wc -l
    3

All three are in `internal/rules` — `internal/rules/stories.go:120` and
`:183`, `internal/rules/epics.go:56` — behind the pre-existing `RowsQuerier`
(`internal/rules/stories.go:24`) and `Querier` (`:16`), and none is an
`ExecContext` either. **The true blast radius is therefore 34**: 29 in
`internal/verify` plus `internal/rules`, and 5 in `internal/dump`. One of
the three is reached from the rule battery itself —
`rules.EpicsWithoutWorkableStory(ctx, db)` at
`internal/verify/rules_fs.go:341`, inside `r10` (`:340`) — and it needs no
signature change, `schema.Queryer` being a superset of `RowsQuerier`
("What changes", item 3).

    $ grep -rn 'dump\.Serialize(' internal test | grep -v _test.go
    internal/derived/derived.go:160:	text, err := dump.Serialize(ctx, db)
    internal/verify/rules_fs.go:52:	regen, err := dump.Serialize(ctx, db)
    internal/verify/rules_fs.go:145:	redumped, err := dump.Serialize(ctx, rdb)
    internal/verb/prime.go:536:	regen, err := dump.Serialize(ctx, db)
    internal/verb/pipeline.go:398:	regen, err := dump.Serialize(ctx, db)

Five production call sites, and the partition this proposal draws over them:
`rules_fs.go:52` joins `verify`'s transaction; `rules_fs.go:145` (the
rebuilt private temp database) does not; `derived.go:160` (write pipeline),
`prime.go:536` (#214) and `pipeline.go:398` (the write pipeline's divergence
check, which opens its own `OpenRead` at `:393`) keep passing a pool.

Table count and statement count:

    $ grep -c "name:" internal/dump/serialize.go
    12

Twelve tables (`internal/dump/serialize.go:40-94`), plus three header
statements and one boundary statement: **16** statements per standalone
`dump`.

Test inventory:

    $ grep -n "^func Test" internal/dump/serialize_test.go
    72:func TestSerializer(t *testing.T)
    $ grep -c "^func Test" internal/verify/*_test.go
    internal/verify/r11_test.go:4
    internal/verify/r5_argv_test.go:1
    internal/verify/verify_test.go:39
    internal/verify/r17_test.go:14
    $ grep -n "^func Test" test/determinism/determinism_test.go
    102:func TestDumpIsIdenticalAcrossTwoSerializationsInOneProcess(t *testing.T)
    120:func TestDumpIsIdenticalAcrossTwoFreshProcesses(t *testing.T)
    135:func TestDumpCarriesNothingTheHostChose(t *testing.T)
    223:func TestFixtureDumpDigest(t *testing.T)

Test-design totals at drafting:

    $ python3 scripts/check-test-design.py --manifest test/expected-fail.txt
    OK: 1765 cases, 28 prefixes
    … TC-CRIT: 89 … TC-REG: 45 …
    by class: char=177, contract=1543, regression=45
    manifest OK: 0 id(s) in test/expected-fail.txt, all backed by a
    pending/regression row and no DONE task (45 already flipped)

Code read this pass: `internal/schema/schema.go` (`basePragmas` `:56-60`,
`readPragmas` `:64`, `writePragmas` `:66-69`, `Open`/`OpenRead`/`OpenWrite`
`:73-83`, `open` `:92-98`); `internal/dump/verb.go` (`run` `:49-70`);
`internal/dump/serialize.go` (`tables` `:40-94`, `Serialize` `:159-181`,
`writeHeader` `:187`, `archiveBoundary` `:206`, `writeTable` `:217`);
`internal/verify/verify.go` (`Run` `:59-78`, `stage0` `:83-114`, `stage1`
`:122-`); `internal/verify/rules_fs.go` (`r1` `:50-`, `r1StateCheck` `:93`,
`reloadRedump` `:120-155`, and the rule functions listed in the header);
`internal/rules/rules.go` and `internal/rules/r17.go` (function list in the
header); `internal/verb/pipeline.go` (`regenerateDerived` `:262-274`, the
divergence check `:385-405`); `internal/verb/prime.go` (`divergenceReport`
`:520-544`); `internal/derived/derived.go` (`writeDump` `:157-168`);
`docs/v0-spec.md` (`:13`, §3.1 `:1145-1169`, `:1063`, `:1102`, §7's
partition paragraph `:2178-2182`, §8.1 `:2252-`, §8.3 `:2365-2376`,
`:3739`); `docs/v0-entity-state-reference.md` (`:3`, §4 `:1032-1058`);
`docs/v0-test-design.md` (`:3`, `:815`, `:3945`); the pinned driver's
`tx.go` (`newTx`) and `conn.go` (`BeginTx`).

## Verification

Run at application time; every one must exit 0.

1. `go test ./internal/... ./test/...` — the whole suite, including the
   unedited `TestSerializer` and the 58 `internal/verify` tests that
   obligation 3 requires to stay green with a `*sql.DB` passed.
2. The two seam tests of obligations 1 and 2, run with `-race` and with
   `-count` above 1, since what they assert is an ordering.
3. `make gates` exits 0 (`Makefile:160` — build, vet, test, lint, fix-check,
   vuln, check-pins, check-copies, check-doc-links, check-test-design,
   test-e2e, binaries).
4. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   exits 0 with §13's totals recomputed, never hand-edited.
5. The determinism suite is **unchanged and green**:
   `go test ./test/determinism/...` — no fixture re-dated, no digest moved.
   A moved digest means the transaction changed a byte, which this amendment
   states it does not.
6. `selftracked verify` and `selftracked dump --stdout` on this repository's
   own tracker produce the same bytes and the same verdict as before the
   landing.

## Application addendum (2026-08-29)

Proposal `64b7287`; applying commit `6ae1b1d` — 13 files, 624 insertions, 61
deletions (`git show --stat 6ae1b1d`). Bookkeeping `dc5a8eb` (#180 DONE).
Citations below are the **landed** ones, re-derived from the committed files
at that commit. `selftracked show '#180' --json` at closing: `"status":"DONE"`,
note recording proposal `64b7287`, applied `6ae1b1d`, spec 3.111, test-design
rev 56, and the critic-round findings A-1 (rules' own `Querier`/`RowsQuerier`,
count 34) and B-1 (the transaction must close before the stdout write) as
applied.

**The eight unpinned choices, each landed as its recommended outcome:**

1. **`sql.TxOptions{ReadOnly: true}`, not `nil`.** `schema.BeginRead`
   (`internal/schema/schema.go:107-113`) calls
   `db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})` — the driver accepts it
   with no error, matching the drafting-time probe.
2. **The seam mechanism is the unexported package-level hook, nil in
   production.** `afterTable` (`internal/dump/serialize.go:268`, called at
   `:257-258`), `afterReadClose` (`internal/dump/verb.go:55`, called at
   `:84-85`) and `afterRule` (`internal/verify/verify.go:201`, called at
   `:190-191`) are each a nil package-level `func` variable set only by the
   in-package tests `internal/dump/read_instant_test.go` (`afterTable` at
   `:103-116`, `afterReadClose` at `:163-171`) and
   `internal/verify/read_instant_test.go` (`afterRule` at `:90-113`); no
   probabilistic-loop companion was added.
3. **`Rollback`, not `Commit`, closes the read transaction.**
   `internal/dump/verb.go:83` (`_ = tx.Rollback()`, before the output
   branch) and `internal/verify/verify.go:79` (`defer func() { _ =
   tx.Rollback() }()`, the error-path close) / `:89` (the clean-path close
   before rendering).
4. **`Queryer` lives in `internal/schema`, beside `BeginRead`.**
   `internal/schema/schema.go:90-93`, one definition; `internal/dump`,
   `internal/verify` and `internal/rules` all import it rather than each
   carrying a copy.
5. **`internal/rules`' own `Querier`/`RowsQuerier` were left coexisting, not
   consolidated.** `internal/rules/stories.go:16` (`Querier`) and `:24`
   (`RowsQuerier`) are unchanged; `EpicsWithoutWorkableStory`
   (`internal/rules/stories.go:103`), `StoryToOffer` (`:159`) and
   `EpicClosedByVerb` (`internal/rules/epics.go:54`) keep their original
   signatures and compile unchanged against `schema.Queryer`'s superset
   method set. Every other function in `internal/rules/rules.go` (`DBOnly`,
   `R4`, `r6`, `r7`, `r8`, `refExists`, `r9`, `boundaryViolation`, `r12`) was
   retyped onto `schema.Queryer` directly.
6. **No rider on `docs/v0-entity-state-reference.md`.** Not edited — the
   working tree at `6ae1b1d` carries no change to that file; rev 36 stands
   from the `the-timestamp-form-is-judged-in-every-column-that-holds-it`
   landing.
7. **§3.1's addition is its own bullet**, not a sentence folded into the
   write-connection bullet — `docs/v0-spec.md:1202-1223`, following the
   write-pragmas bullet as a separate list item.
8. **`TC-REG-46`/`TC-REG-47` (not `TC-CRIT-90`), `TC-DB-75`,
   `TC-OBS-140`/`TC-OBS-141`/`TC-OBS-142`** are the ids actually assigned —
   the drafting placeholder `TC-CRIT-90` for obligation 2 was replaced by a
   `TC-REG` row instead, so the two regression rows sit together in §10
   rather than split across `TC-REG`/`TC-CRIT`: `TC-REG-46`
   (`docs/v0-test-design.md:3886`, the serializer's seam) and `TC-REG-47`
   (`:3887`, the battery's seam); `TC-DB-75` (`:2647`, §5.3's posture
   family, the reader's-first-statement negative control); `TC-OBS-140`
   (`:3517`, the close point), `TC-OBS-141` (`:3518`, determinism), and
   `TC-OBS-142` (`:3482`, R1's rebuilt-temp exemption). Test-design revision
   56's own paragraph is at `docs/v0-test-design.md:839-863`.

**Deviations from the proposal's letter, disclosed:**

1. **`internal/state/state.go` was widened to `schema.Queryer`, which the
   proposal's blast-radius list did not name.** `r1StateCheck`
   (`internal/verify/rules_fs.go:93-94`) is R1's check 3 (the folded R14)
   and calls `state.Render(ctx, db)` with the same `db` that carries
   `verify`'s read transaction; since `Run`'s `tx` (`internal/verify/verify.go:71`)
   is passed all the way down through `stage1`, `state.Render` and its three
   private renderers had to widen from `*sql.DB` too, or `r1StateCheck`
   could not compile against the transaction. Landed: `Render`
   (`internal/state/state.go:38`), `renderActiveEpics` (`:56`),
   `renderTaskQueue` (`:102`) and `renderRecentActivity` (`:131`) all take
   `schema.Queryer` in place of `*sql.DB` — a fourth package touched beyond
   `internal/dump`, `internal/verify` and `internal/rules`.
2. **Five `//nolint:gosec` directives were replaced by prose comments, not
   carried over.** `internal/rules/rules.go` held five gosec suppressions
   guarding `fmt.Sprintf`-built SQL over package-level literals; once the
   surrounding functions took an interface (`schema.Queryer`) instead of a
   concrete `*sql.DB`, `nolintlint` flags a suppression the linter no longer
   sees a finding to suppress at that call shape. Each directive was
   reworded to a plain comment stating the same fact — e.g.
   `internal/rules/rules.go:88` now reads "The names come from the fixed
   list above, never from input." where `//nolint:gosec // names from the
   fixed list above` stood before, and `:115` reads "The operands are
   package-level SQL fragments over source literals." — no suppression, no
   behavior change, `make gates`' lint step stays green.

**Verification evidence, re-run:**

1. `make gates` — exit 0.
2. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — `OK: 1771 cases, 28 prefixes`.
3. `selftracked verify` and `selftracked dump --stdout` on this repository's
   own tracker: sha256 of `dump --stdout`'s output equals the sha256 of the
   tracked `.selftracked/dump.sql` — the determinism obligation's byte
   check, confirming the transaction changed no byte with no concurrent
   writer.

One procedural note: during drafting, the working-tree dump briefly
disagreed with the `a1fe202ff2ac` evidence-anchor commit because the
sibling proposal round (`64b7287`) had already filed task **#214** against
the tracker before this amendment applied — noted by the sibling critic
round's finding A-1 — and is not an effect of this amendment's own
application.
