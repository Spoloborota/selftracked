# Change: the pre-write divergence check reads from one instant

Target: `docs/v0-spec.md` §3.1 and its revision history, `docs/v0-test-design.md`
§8.4, §10 and §13, plus `internal/verb/pipeline.go` and
`internal/verb/read_instant_test.go` (see **Status**).

The amendment's name is this directory's name; every citation below uses it.

## Rationale

§3.1 already requires a verb that composes **a durable artifact or a verdict**
from the database to read it inside **one deferred transaction**
(`docs/v0-spec.md:1791-1802`). The write pipeline's own pre-write divergence
check is the last enumerated member the code does not meet, and §3.1 says so
by number: "The write pipeline's own pre-write divergence check runs on its
own `OpenRead` pool and is task **#217**, not this amendment"
(`docs/v0-spec.md:1815-1817`).

The check is a verdict, not a report. Where the sidecar and the tracked dump
disagree, `divergenceCore` opens a plain pool and serializes the database
untransacted (`internal/verb/pipeline.go:420-425`); those bytes are compared
with the tracked dump at `:429`, and a difference becomes the `diverged`
refusal at `:441-446`. A torn pass — a 16-statement serialization spanning two
committed states — can therefore refuse a legitimate write against a tracker
holding nothing but crash residue: the defect class #180 and #214 already
closed for the standalone `dump`/`verify` battery and for `prime`'s divergence
report and the `state` render.

#217 was gated on one measurement first: whether holding a SHARED lock inside
the write pipeline, ahead of that verb's own `OpenWrite`, interacts with the
`busy_timeout(5000)` budget closely enough to turn a tolerated race into
spurious BUSY refusals. It does not
(`docs/research/2026-09-06-pre-write-divergence-check-busy-budget.md`):

- the serialization costs **2.8–9 ms** untransacted and **2.5–2.8 ms** wrapped
  in `schema.BeginRead` at real scale — the wrapped shape is not slower, and
  both spend under 0.2 % of the budget (research `:84-94`);
- a writer racing a held read transaction waits and succeeds up to a **4.9 s**
  hold and is refused BUSY only past **5.5 s** — three orders of magnitude
  above the measured hold (research `:114-129`); reaching the budget by data
  growth alone would need ~**3.8 million task+event pairs** (research `:95-110`);
- the one real pathology found — a livelock among eight writers launched at
  the same instant under `locking_mode(EXCLUSIVE)` — reproduces identically
  with the fix, without it, and with no read pass at all (research `:131-153`).

Its conclusion: "the fix is warranted … no BUSY-budget risk was found at this
repository's current or realistically-projected scale; the earlier gating
concern is resolved by measurement, not by argument" (research `:175-187`).

The transaction is opened inside the mismatch branch and not at the top of the
function, so the matching branch every ordinary write takes — two file reads
and a hash compare, no database touched (`internal/verb/pipeline.go:415-418`) —
stays lock-free. That cost bound is pinned by a test row of its own, the
analogue of the one #180/#214 already ship
(`internal/verb/read_instant_test.go:441`).

## Inline delta

### Edit 1 — §3.1, the enumeration of the read-transaction sites

`docs/v0-spec.md:1797-1798`.

Before:

```
  tracked dump, reached only on the branch where the sidecar disagrees) and
  the standalone `state` verb's whole `STATE.md` render; every statement of
```

After:

```
  tracked dump, reached only on the branch where the sidecar disagrees), the
  standalone `state` verb's whole `STATE.md` render, and the write pipeline's
  own pre-write divergence check (the same regeneration, on the same
  sidecar-disagrees branch, ahead of the verb's first write); every statement of
```

### Edit 2 — §3.1, the closing parenthetical

`docs/v0-spec.md:1814-1817`.

Before:

```
  `the-verdict-and-the-state-are-read-from-one-instant`, task **#214**, which
  added `prime`'s divergence report and the standalone `state` verb's render.
  The write pipeline's own pre-write divergence check runs on its own
  `OpenRead` pool and is task **#217**, not this amendment).
```

After:

```
  `the-verdict-and-the-state-are-read-from-one-instant`, task **#214**, which
  added `prime`'s divergence report and the standalone `state` verb's render,
  and `the-pre-write-divergence-check-reads-from-one-instant`, task **#217**,
  which added the write pipeline's own pre-write check — gated on a
  measurement of the `busy_timeout` interaction first, which found the pass
  costs 2.5–9 ms against the 5000 ms budget at this tracker's scale
  (`docs/research/2026-09-06-pre-write-divergence-check-busy-budget.md`)).
```

Unchanged and deliberately so: `docs/v0-spec.md:1808-1812` (the dump/`STATE.md`
regeneration tail "needs no such transaction") describes the POST-write tail on
the connection already holding the exclusive lock — a different site, true
verbatim after this change.

### Edit 3 — the spec's revision line and history

`docs/v0-spec.md:13` and `docs/v0-spec.md:1639-1640`. The number **3.135**
assumes this is the next amendment applied; four other proposals also draft
against it, so the applier re-derives the next free number from
`docs/v0-spec.md:13` at application and uses it in both places.

Before (line 13):

```
Status: **DRAFT, revision 3.134 — for owner review.**
```

After (line 13):

```
Status: **DRAFT, revision 3.135 — for owner review.**
```

Before (the running paragraph's tail):

```
(`the-fence-covers-the-sessionstart-command`, §16; task **#262**, epic
`pilot-rework`) (rev 3.134) → this revision.
```

After:

```
(`the-fence-covers-the-sessionstart-command`, §16; task **#262**, epic
`pilot-rework`) (rev 3.134) → the pre-write divergence check reads from one
instant: §3.1's read-side rule enumerated the write pipeline's own pre-write
check as task **#217** rather than as one of its members, and the code
serialized the database on a plain `OpenRead` pool, so the regeneration behind
the `diverged` refusal could span two committed states and refuse a legitimate
write. The check now runs inside one deferred read transaction, opened on the
sidecar-disagrees branch alone and released before the comparison, so the
matching branch every ordinary write takes still takes no lock. Gated on a
measurement of the `busy_timeout` interaction, which found the pass costs
2.5–9 ms against the 5000 ms budget
(`the-pre-write-divergence-check-reads-from-one-instant`, §3.1; task
**#217**) (rev 3.135) → this revision.
```

### Edit 4 — `docs/v0-test-design.md:3`

`Revision 84, 2026-09-06.` → `Revision 85, 2026-09-06.`

### Edit 5 — the test-design revision paragraph

INSERT after `docs/v0-test-design.md:1335` (`right; the gate protecting it was
not.`), preceded by one blank line:

```markdown
Revision 85 records the amendment
`the-pre-write-divergence-check-reads-from-one-instant` (task **#217**):
§3.1's read-side rule already required a verb composing a durable artifact or
a verdict to read it inside one deferred transaction, and its enumeration now
names the last member the code did not yet meet — the write pipeline's own
pre-write divergence check, the regeneration behind the `diverged` refusal
that decides whether a write may run at all. **Two rows are ADDED and none is
edited, deleted or reclassified**: `TC-REG-53` in §10 for the seam-driven
ordering row, `TC-REG-49`'s shape one caller over, and `TC-OBS-164` in §8.4
for the matching-sidecar cost bound, `TC-OBS-153`'s shape. The `regression`
row is the amendment's own, on the derivation §13 states for that class; the
`TC-OBS` row is `contract` because it pins a cost bound rather than an
adjudicated defect. The ordering row's negative control is not duplicated: it
is the deterministic pool control `TC-REG-49` already ships, over the same
pass and the same fixture, and the row says so. Neither row is added to
`test/expected-fail.txt` — both are green once the amendment lands. §13's
counts are recomputed by the script, which also checks them.
```

`TC-REG-52` is reserved by the pending
`openspec/changes/set-status-refuses-a-status-outside-the-vocabulary/proposal.md:232-241`
(task #285), so this one takes `TC-REG-53`; `TC-OBS-164` is the next free id
(highest today: `TC-OBS-163`, `docs/v0-test-design.md:4065`). Both are
re-derived at application.

### Edit 6 — the `TC-OBS-164` row

INSERT as the new last row of §8.4, immediately after
`docs/v0-test-design.md:4065`:

```markdown
| TC-OBS-164 | this reference §9 / a write verb — the pre-write divergence check's read transaction, amendment `the-pre-write-divergence-check-reads-from-one-instant` | contract | unit | the cost bound that keeps the amendment off every ordinary write's hot path: with a sidecar that MATCHES the tracked dump's hash — the common case of every write verb — `divergenceCore` returns after two file reads and a hash compare, touching no database at all, so no `BEGIN` is taken and a second process's `OpenWrite` commit runs to completion during the whole check without waiting and without BUSY. The row exists so a later refactor cannot hoist the transaction out of the mismatch branch and put a SHARED lock ahead of every write, which is the one place §3.1's read-side rule would cost something at this repository's scale | spec:§3.1, spec:§8.4; #217 |
```

### Edit 7 — the `TC-REG-53` row

INSERT as the new last row of §10, immediately after the `TC-REG-51` row
(`docs/v0-test-design.md:4482`):

```markdown
| TC-REG-53 | `#217` — `spec:§3.1` / a write verb; the pre-write divergence check's regeneration | regression | unit | the same shape as `TC-REG-49` on the write pipeline's own check, driven at a SEAM inside `divergenceCore` rather than probabilistically. Fixture: §8.4's crash-residue state — the tracked dump byte-equals the database's serialization and only the sidecar is stale — which is the ONE state that reaches the regeneration and whose correct verdict is "proceed"; the tracked dump and the sidecar are held static, only the database changes. At the open seam the test reads THROUGH the transaction to take the SHARED lock the pass's first statement would take, launches a second `OpenWrite` connection committing a task row and its event, and asserts that writer has neither landed nor been refused yet; it then either waits and lands only after the pass's last statement or ends BUSY — never in between — and the check returns no refusal. The close is asserted at the same run: when the pass ends the transaction is already unusable, so the SHARED lock is back before the sidecar heal touches the filesystem and before the verb asks `OpenWrite` for the exclusive lock. NEGATIVE CONTROL, deterministic rather than probabilistic and SHARED with `TC-REG-49`: the identical serialization pass over the POOL, on the identical crash-residue fixture, with the write landing between the tasks table and the header produces a header high-water of `tasks=2` against one serialized task row — bytes equalling no committed state — which differ from the tracked dump; only the consequence differs between the two rows, and here it is a `diverged` refusal of a legitimate write rather than a false report | `#217`, `spec:§3.1`, `spec:§8.1`, `spec:§8.4` |
```

### Edit 8 — §13's counts

`docs/v0-test-design.md:4576-4577`, `:4590` and `:4594`. Literal after-values;
the script recomputes and checks them.

Before:

```markdown
As of revision 84: **1881 cases** across 28 section prefixes —
`contract` 1654, `char` 176, `regression` 51, and no `pending` row left.
```

After:

```markdown
As of revision 85: **1883 cases** across 28 section prefixes —
`contract` 1655, `char` 176, `regression` 52, and no `pending` row left.
```

Two rows of the prefix table:

- `| TC-META | 63 | TC-OBS | 163 |` → `| TC-META | 63 | TC-OBS | 164 |`
- `| TC-REG | 51 | TC-SW | 21 |` → `| TC-REG | 52 | TC-SW | 21 |`

### Edit 9 — `internal/verb/pipeline.go`

Two hunks, the same shape as #214's `internal/verb/prime.go` hunk.

1. The seam const block gains `seamDivergenceOpen = "divergence:open"` and
   `seamDivergenceClosed = "divergence:closed"`; its comment goes from "The
   two §3.1 read-transaction sites in this package" to "The three …", naming
   the pre-write divergence check as the third and stating that each closes
   "before the first output byte, and before the exclusive lock is asked
   for". The `readInstantSeam` comment becomes "those six points", adding
   "two per write verb on that same mismatch branch".
2. The mismatch branch at `internal/verb/pipeline.go:419-428` wraps the
   serialization:

```go
	tx, err := schema.BeginRead(ctx, db)
	if err != nil {
		return fmt.Errorf("divergence check: %w", err)
	}
	atSeam(seamDivergenceOpen, tx)
	regen, serr := dump.Serialize(ctx, tx)
	_ = tx.Rollback()
	atSeam(seamDivergenceClosed, tx)
	if serr != nil {
		return fmt.Errorf("divergence check: %w", serr)
	}
```

The `err` → `serr` rename is load-bearing: the error is checked AFTER the
rollback, and reusing `err` would read as if the transaction were still open.
The branch's leading comment gains the reason the transaction is opened here
rather than at the top of the function.

### Edit 10 — `internal/verb/read_instant_test.go`

Two tests are appended after `writeAtQuery.land`, the file's current last
function (`internal/verb/read_instant_test.go:507`); no new imports are
needed. `TestWriteDivergenceCheckReadsOneInstant` is `TC-REG-53`;
`TestWriteTakesNoReadTransactionWhenTheSidecarMatches` is `TC-OBS-164`,
asserting the seam never fires on the matching branch while a racing writer
lands with no error.

The comment on #214's existing pool control
`TestPrimeDivergencePoolControlTears` is widened to declare itself shared:

```go
// It is the negative control of the write pipeline's own divergence check
// too (task #217): that check runs the SAME pass over the SAME residue
// fixture, so a second copy of this test would prove nothing the first does
// not. What differs is only the consequence — there, torn bytes make
// divergenceCore refuse a legitimate write with `diverged`.
```

Widening it rather than adding a second control is required, not stylistic:
`golangci-lint`'s `dupl` fails the build on a near-identical second
pool-control test (measured: `2 issues: * dupl: 2`).

### Gates to re-run after applying

`go build ./... && gofmt -l internal/verb/`; the two new tests with
`-count=1 -v` (both PASS); `go test ./... -count=1`; `make lint`
(`0 issues.`); `python3 scripts/check-test-design.py --manifest
test/expected-fail.txt` (`OK: 1883 cases, 28 prefixes`; `char=176,
contract=1655, regression=52`); `./scripts/check-doc-links.sh`; `make gates`.

The red-before control is the whole of Edit 9's hunk 2: with the seams and the
tests in place but the serialization left untransacted,
`TestWriteDivergenceCheckReadsOneInstant` fails with `seam points [], want
[divergence:open divergence:closed]`. Reverting only `dump.Serialize(ctx, tx)`
to `dump.Serialize(ctx, db)` is NOT a valid control and must not be retried:
the open seam's priming read takes the SHARED lock either way, leaving the
test green.

## Status

**ACCEPTED 2026-09-06; applied — see the applying commit.** Size class: **full** — the applying
commit touches code and tests, which disqualifies `light`
(`.claude/CLAUDE.md`, non-negotiable 1).

Review tier under `.claude/critic-lenses.md` §0: **FULL** — the riskiest class
touched is code (`internal/verb/pipeline.go`), above the MEDIUM of the
normative §3.1 text. The FULL round was held on 2026-09-09 as critic round
R2 (task **#304**, run 2026-09-09-120806-r2-small-fix-batch); its outcome
is recorded in `docs/research/2026-09-09-r2-critic-round-outcome.md`.

Files beyond the spec text: `docs/v0-test-design.md` (Edits 4–8),
`internal/verb/pipeline.go` (Edit 9), `internal/verb/read_instant_test.go`
(Edit 10); no generated file or template changes.

**Recommendation: ratify** — the wrapped check costs nothing measurable
(2.5–2.8 ms vs. 2.8–9 ms untransacted, ~1000× below the BUSY hold) and the
last §3.1 caller joins the two the rule already governs.

## Ratification

Owner ruling, 2026-09-06, recorded by meaning: "Accepted as recommended — wrap the mismatch branch in the read transaction, for consistency with the two sibling sites." Tracker: task #217.
