# Task #217's gate: the write pipeline's BUSY-budget interaction, measured

Generated 2026-09-06. Answers the measurement task #217 is gated on: whether
wrapping the write pipeline's pre-write divergence check in a read
transaction (the same `schema.BeginRead` shape #180 and #214 already ship)
interacts badly with the write pipeline's `busy_timeout` budget. Read-only
against the repository; no tracker verb, no `sqlite3` against
`.selftracked/db.sqlite`, no git mutation. All experiments ran in a throwaway
copy of the repository outside it (rsync of the working tree,
`.selftracked/db.sqlite` included), discarded afterwards; a temporary
`internal/verb/busybudget_measure_test.go` there (not committed anywhere)
called this repository's own `internal/schema` and `internal/dump` packages
directly. Repository numbers below are anchored `as of dump 9b08374ce6b1` per
`git log -1 --format=%h -- .selftracked/dump.sql` (12 hex).

## What #217 names and what #180/#214 already established

Task #217's note: "residue of #214's context pass; lands after #214 (same
BeginRead wrap), gated on measuring the write pipeline's BUSY-budget
interaction first." #180 (`internal/schema/schema.go:107` `BeginRead`,
applied 6ae1b1d) wrapped the standalone `dump`/`verify` read in one deferred
read-only transaction; #214 (3ffb993/2693465) did the same for prime's
divergence report and the `state` verb's render. Both fixes hold a SHARED
lock for the WHOLE read pass instead of per-statement, so a concurrent writer
sees one committed instant instead of a torn read — and both ship a
"cost bound" test proving the fast (matching) path takes no lock at all
(`internal/verb/read_instant_test.go:441`
`TestPrimeTakesNoReadTransactionWhenTheSidecarMatches`).

`divergenceCore` (`internal/verb/pipeline.go:384`) is the one remaining
untransacted site of the same shape, and it sits on every write's hot path,
not a standalone verb: `Write` (`internal/verb/pipeline.go:155`) calls it at
line 165, BEFORE `schema.OpenWrite` opens the exclusive-lock connection at
line 178. On a sidecar/tracked-dump match (the common case) it returns after
two file reads and a hash compare — no database touched
(`pipeline.go:415-418`). On a MISMATCH — the tracked dump changed under the
database (a pull, a checkout) — it opens a plain, non-transactional
`*sql.DB` (`schema.OpenRead`, `pipeline.go:420`) and calls
`dump.Serialize(ctx, db)` (`pipeline.go:425`), exactly the untransacted
serialize shape #180/#214 fixed elsewhere. #217's fix would be the same
`schema.BeginRead` wrap, scoped to this one branch so the cost-bound property
is preserved.

The open question #217 states explicitly: does adding that read-transaction
hold, sitting INSIDE the write pipeline (ahead of its own eventual write, and
racing OTHER concurrent writers' `OpenWrite`), interact with the
`busy_timeout(5000)` budget (`internal/schema/schema.go:59`) closely enough
to turn a currently-tolerated race into spurious `SQLITE_BUSY` refusals?

## Method

Four measurements, all against the real repository database
(`.selftracked/db.sqlite`, 2.1M, copied into each test's own `t.TempDir()`
so nothing here mutates it):

1. **Wall time of `dump.Serialize`** on the real, production-scale database:
   untransacted (today's shape, plain `*sql.DB`) vs. wrapped in
   `schema.BeginRead` (the proposed fix), 20 runs each.
2. **Scaling projection**: `dump.Serialize` wall time on synthetic databases
   at 1,000 / 10,000 / 50,000 / 100,000 task+event pairs, to locate where
   serialize time would approach the 5,000 ms budget.
3. **Single-writer contention**: exactly one concurrent writer (an
   `OpenWrite` + insert + commit, the same shape `internal/verb/pipeline.go`
   uses for every write verb) racing a `schema.BeginRead` transaction held
   for a controlled duration (0, 10 ms, 100 ms, 500 ms, 4.9 s, 5.5 s) —
   the direct test of whether the hold's length pushes a writer from
   "waits, then succeeds" into "refused BUSY."
4. **Multi-writer stress**, run both against today's untransacted shape and
   against the proposed `BeginRead`-wrapped shape, 8 concurrent writers
   launched simultaneously.

Exact commands (from the scratch copy's repo root):

```
go test ./internal/verb/ -run 'TestMeasureSerializeWallTime' -v
go test ./internal/verb/ -run 'TestMeasureSerializeScaling' -v
go test ./internal/verb/ -run 'TestDebugOneWriterAgainstBriefHold' -v -timeout 60s
go test ./internal/verb/ -run 'TestConcurrentWritersAgainstUntransactedDivergenceCheck|TestConcurrentWritersAgainstBeginReadDivergenceCheck' -v
go test ./internal/verb/ -run 'TestDebugWriterVsWriterBaseline' -v
```

## Raw measurements

**1. Real-scale serialize time** (995,401-byte dump, 20 runs each):

| shape | min | median-ish | max |
|---|---:|---:|---:|
| untransacted (today, plain pool) | 2.775 ms | ~2.9 ms | 9.200 ms |
| `schema.BeginRead`-wrapped (proposed) | 2.538 ms | ~2.75 ms | 2.828 ms |

The wrapped version is not slower — if anything the pool version's tail
(9.2 ms on its first, cold run) is wider. Against the 5,000 ms budget, both
consume **under 0.2%** of it.

**2. Scaling projection** (synthetic databases, one task+event pair per unit):

| pairs | `Serialize` wall time | dump size |
|---:|---:|---:|
| 1,000 | 2.587 ms | 344,021 B |
| 10,000 | 13.627 ms | 3,305,025 B |
| 50,000 | 68.229 ms | 16,625,025 B |
| 100,000 | 132.045 ms | 33,275,029 B |

Growth is close to linear (~1.3 µs/pair beyond a small fixed overhead).
Extrapolating linearly, reaching the 5,000 ms budget would need roughly
100,000 × (5,000/132) ≈ **3.8 million task+event pairs** (~1.25 GB of dump
text). The real repository's current dump (2,505 lines, 976 KB as of dump
9b08374ce6b1) sits several orders of magnitude below even the smallest synthetic
point tested here — this repository's own database is closer to the
1,000-pair row than the 100,000-pair row.

**3. Single writer vs. a controlled `BeginRead` hold** (one concurrent
writer, one held transaction):

| hold | writer outcome | writer wall time |
|---:|---|---:|
| 0 s | succeeds | 3.179 ms |
| 10 ms | succeeds (waited) | 20.743 ms |
| 100 ms | succeeds (waited) | 109.254 ms |
| 500 ms | succeeds (waited) | 537.447 ms |
| 4.9 s | succeeds (waited) | 4.972 s |
| 5.5 s | **refused, `SQLITE_BUSY`** (`database is locked (5)`) | 5.049 s |

This is exactly the `busy_timeout` contract working as documented
(`internal/schema/schema.go:103-106`): a writer waits for the SHARED lock to
clear and only converts to BUSY once the wait exceeds the 5,000 ms budget.
The measured real-scale hold (2.5-9 ms, measurement 1) sits **roughly three
orders of magnitude below** the point (~5,000 ms) where this writer would
see a refusal instead of a bounded wait.

**4. Multi-writer stress, 8 simultaneous writers**:

| divergence-check shape | busy | ok | max wait (of successes) |
|---|---:|---:|---:|
| untransacted (today) | 8/8 | 0/8 | — |
| `schema.BeginRead`-wrapped (proposed) | 8/8 | 0/8 | — |

**Both shapes produce the identical result.** This is the load-bearing
finding for #217's specific question: the proposed fix does not change this
outcome at all, for better or worse. Follow-up isolation
(`TestDebugWriterVsWriterBaseline`) confirms why — the same 8-simultaneous-
writer stress reproduces `busy=8/8, ok=0/8` (waits of ~5.05 s each) with
**zero read pass involved at all**: writer vs. writer contention under
`internal/schema/schema.go:68`'s `locking_mode(EXCLUSIVE)` write pragma is
itself already a livelock at this synchronization pattern (all 8 opening and
writing at the exact same instant), independent of `divergenceCore` and
present identically at 2, 4, and 8 simultaneous writers in the baseline. It
is real, but it is a pre-existing property of the write pipeline's own
locking mode versus perfectly-simultaneous writers — not something #217's
fix introduces, changes, or is scoped to explain. It is out of scope for this
task; it is flagged here only because the raw multi-writer numbers would
otherwise look alarming out of context, and because it may warrant its own
tracker entry (a decision left to the tracker, not made here).

## Finding

- On the real repository's current scale, the untransacted read
  `divergenceCore` performs today costs **2.5-9 ms**; wrapping it in
  `schema.BeginRead` costs the same, within noise.
- A single concurrent writer — the actual shape of contention #217's fix
  introduces (this write verb's own divergence-check hold vs. another
  process's write attempt) — tolerates holds up to ~4.9 s before flipping
  from "waits, then succeeds" to "refused BUSY." The measured real hold is
  ~1,000× smaller than that threshold.
- Reaching the 5,000 ms budget through data growth alone would require the
  tracked database to grow to roughly 3.8 million task+event pairs
  (~1.25 GB dump) — far beyond any scale this project's spec or `PROMPT.md`
  contemplates for a small AI-agent crew's tracker.
- The one genuine contention pathology found (simultaneous multi-writer
  livelock under `locking_mode(EXCLUSIVE)`) is reproduced identically with
  and without the proposed fix, and even with zero read pass at all — it is
  not the interaction #217 asked to gate on, and the fix neither creates nor
  worsens it.

**The fix is warranted.** `divergenceCore`'s mismatch branch
(`internal/verb/pipeline.go:419-436`) should wrap `schema.OpenRead` +
`dump.Serialize` in a `schema.BeginRead` transaction, closed (`Rollback`,
since it is a read) before the branch returns — the same shape #180 and #214
already applied, at `internal/verb/pipeline.go:420-428` specifically (open
the pool at 420, `BeginRead` on it, run `dump.Serialize(ctx, tx)` in place of
line 425's `dump.Serialize(ctx, db)`, close before the mismatch-vs-match
decision at 429). The cost-bound property #180/#214 already test
(`internal/verb/read_instant_test.go:441`) should get its #217 analogue: a
test proving the match branch (`pipeline.go:415-418`) still takes no
transaction at all. No BUSY-budget risk was found at this repository's
current or realistically-projected scale; the earlier gating concern is
resolved by measurement, not by argument.
