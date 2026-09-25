# #280 protocol: the σ calibration rule is not estimable as written

Dated 2026-09-25. Options for a flaw in the ratified experiment protocol
`docs/research/2026-09-24-280-regime-experiment-protocol.md`. Read-only
research; no tracker verb, no git write, no run launched.

## Question

Section 4 pre-registers: "if the calibration measures σ above 0.5, r
becomes 4 before the first main block (decided from pooled within-arm
variance only, never from the arm difference)" (`:389-391`). Can this rule
actually be evaluated with the calibration as designed, and if not, what
are the options?

## Why it arose

Section 4 assumes run-to-run noise "σ is assumed at 0.35 and measured in
the calibration" (`:373-374`). But the calibration (P4, `:555-557`) is
"two scenarios, one per stratum (P1 and F1), one run per arm" — four runs
total, one per (scenario, arm) cell. Within-arm variance needs at least two
runs in the *same* (scenario, arm) cell; P4 has none. Its pooled within-arm
variance has **zero degrees of freedom** — not a noisy estimate, an
undefined one. The main blocks run one repetition per scenario per block
(`:324-330`), so the same problem holds for block 1 alone; two runs per
cell, and therefore an estimable σ, first exist after block 2.

The owner's ratification compounds this: item 3 is "ratified in two
steps... the three main blocks start only on the owner's further word,
given on the calibration's measured σ" (`:619-621`). As written, that
gating condition asks for a number the calibration cannot produce.

Three of the four calibration runs have completed; the calibration's
recorded cost per run is about 0.88-2.83 USD (mean of the three, roughly
1.84 USD), well under the protocol's own anchor of 10-30 USD per
calibration run (`:496-514`). The fourth run had not finished at the time
of this write-up.

## Recomputed standard error, σ ∈ {0.35, 0.5, 0.7}

Reverse-engineering the decision rule from section 4's own table (verified
exact against all six published cells) gives: with the primary threshold at
±ln(1.25) = 0.2231 and an 80% interval at ±1.2816·SE,

SE = √((τ² + 2σ²/r) / k), k = 12

| r | τ | σ=0.35 (as published) | σ=0.5 | σ=0.7 |
|---:|---:|---:|---:|---:|
| 3 | 0.15 | 0.093 | 0.126 | 0.171 |
| 3 | 0.30 | 0.120 | 0.146 | 0.186 |
| 4 | 0.15 | 0.084 | 0.111 | 0.149 |
| 4 | 0.30 | 0.112 | 0.134 | 0.167 |

Propagating the same reverse-engineered rule (P(verdict) = Φ((ln0.7 −
ln0.8)/SE) or the CI-bound variant once SE is large enough for the 80% CI
to bind instead of the point threshold; P(false switch) analogously at
μ=0) gives, **if r stays at 3 but true σ is 0.5 or 0.7 instead of the
assumed 0.35**:

| σ | τ | P(verdict) if B truly 0.70×A | P(false switch) if truly equal |
|---:|---:|---:|---:|
| 0.35 (published) | 0.15/0.30 | 0.92 / 0.87 | 0.008 / 0.031 |
| 0.5 | 0.15/0.30 | 0.86 / 0.82 | 0.038 / 0.064 |
| 0.7 | 0.15/0.30 | 0.78 / 0.74 | 0.095 / 0.100 |

Power drops by 6-13 points and the false-switch rate roughly quintuples to
tenfold if the true σ is 0.5-0.7 and nobody notices — because the rule that
was supposed to catch this (`:389-391`) cannot fire.

## Options

### Option 1 — extend calibration to 2 runs/arm on the same 2 scenarios

Change `:555-557` from "one run per arm" to two runs per arm on P1 and F1
(4 extra runs). Pooled within-arm df = 2 scenarios × 2 arms × (2−1) = 4.

- **Cost**: at the protocol's own anchor (10-30 USD/run, `:514`), 40-120
  USD extra. At the calibration's recorded cost (≈0.88-2.83 USD/run,
  mean ≈1.84), roughly 4-12 USD. Same day, no schedule impact.
- **Reliability**: a chi-squared interval at df=4 is wide — the 90% CI on σ
  is roughly [0.65×, 2.4×] the sample estimate (95% CI ≈ [0.60×, 2.9×]).
  If the sample s lands near 0.35, the true σ could plausibly be anywhere
  from ≈0.25 to ≈0.85 at 90% confidence — genuinely ambiguous relative to
  the 0.5 threshold the rule tests. **This option makes σ estimable in the
  technical sense (finite df) but not in the sense the rule needs
  (reliably distinguishing σ=0.35 from σ=0.5).**
- **Amendment**: P4 as ratified specifies "one run per arm" (`:555`,
  ratified via item 3, `:610-613`); doubling it changes what was literally
  ratified, so it needs at least the owner's nod, though it is cheap enough
  that this is a light ask, not a redesign.

### Option 2 — apply the σ rule after block 2 instead of before block 1

Change `:389-391` from "before the first main block" to "before block 3,
from blocks 1-2 pooled within-arm variance"; `r` becomes 4 means adding a
complete block 4 alongside the pre-registered block 3, so every scenario
still keeps an equal repetition count (the property `:517-519` already
protects for the cost ceiling).

- **Cost**: no extra spend unless triggered. If triggered, one more block
  (24 runs) at the protocol's own per-block anchor (≈192-480 USD by the
  arm-A/arm-B row math of `:511-512`, far less at the calibration's
  recorded per-run cost) — comfortably inside the 1,500 USD ceiling even
  added to the ≈1,000 USD point estimate. One more run-day.
- **Reliability**: pooled within-arm df after block 2 = 12 scenarios × 2
  arms × (2−1) = 24. A chi-squared interval at df=24 is tight — the 95% CI
  on σ is roughly [0.78×, 1.39×] the sample estimate, i.e. about ±30-40%,
  genuinely enough to tell 0.35 from 0.5. This is the only option with
  real statistical power to answer the question the rule asks.
- **Pre-registration integrity**: deciding a *design* parameter (sample
  size) from *pooled within-arm* variance while remaining blind to the arm
  difference is a standard, valid blinded sample-size re-estimation — it
  does not inflate the false-switch rate, and it is the same kind of
  decision the protocol already sanctions (`:390-391`'s own "never from
  the arm difference" clause), just moved to where it is computable.
- **Amendment needed**: yes, on two counts — the sentence at `:389-391`
  changes its trigger point, and the owner's ratification wording "given
  on the calibration's measured σ" (`:619-621`) is no longer satisfiable
  as written and needs rewording to name the blocks-1-2 pooled estimate
  instead of the calibration.

### Option 3 — drop the σ adjustment, keep r = 3, report σ only

Delete or neuter `:389-391`; section 4's table keeps r = 3 unconditionally,
and the measured σ (from whatever data exists) is reported in the results
document as a diagnostic, deciding nothing.

- **Cost**: none — cheapest option, one text deletion.
- **Reliability**: as the recomputed table above shows — if true σ is 0.5,
  power falls to 0.82-0.86 and false-switch rises to 3.8-6.4%; if σ is 0.7,
  power falls to 0.74-0.78 and false-switch rises to 9.5-10%. The
  experiment still produces a verdict, just with weaker, undisclosed-until-
  after-the-fact guarantees; the risk is accepted rather than mitigated.
- **Amendment needed**: yes, a small one (the sentence is deleted), but it
  changes no other machinery and needs no new runs.

### Option 4 — use existing corpus data (between-session variance)

The protocol's own §"Why the existing evidence cannot settle it" already
cites a log-scale standard deviation of 0.76 for total USD per edit landed
across real historical sessions (`:33-36`). This number conflates σ
(within-scenario noise) and τ (between-scenario variance) and comes from
unpaired, non-experimental sessions, so it cannot calibrate σ on its own.

- Using it does **not** violate the "never from the arm difference" clause
  — it is pre-experimental corpus data, not this trial's arm comparison.
- It is at best a plausibility check: 0.76 total spread exceeds
  √(0.35²+0.30²) ≈ 0.46 (the protocol's own high-τ, low-σ combination),
  which is mild evidence that the true combined variance is on the larger
  side of what section 4 assumed — supporting the case for treating σ=0.35
  as optimistic rather than confirming any exact value.
- It cannot replace a real within-scenario calibration; it is a prior, not
  a measurement. No amendment is needed to report it as context, but it
  cannot substitute for either option 1 or 2 as the pre-registered trigger.

## Recommendation

Adopt **option 2** as the actual decision mechanism — it is the only option
whose precision (df=24, ≈±30-40% on σ) can reliably resolve the 0.5
threshold the protocol cares about, costs nothing unless triggered, and
preserves the blinded-nuisance-parameter logic the protocol already
committed to. Pair it with the cheap half of **option 1** — extend the
already-authorised calibration to 2 runs/arm on its 2 scenarios anyway
(≈4-12 USD at recorded cost) — not as the trigger, but as an early,
directionally-informative signal before block 1, since it is nearly free
and the calibration budget already authorised (`:619`, "about 40-120 USD")
comfortably covers it. Do not rely on the df=4 estimate alone to decide r;
its interval is too wide. Option 3 is the fallback if the owner would
rather not touch the protocol machinery again — cheapest, but it accepts a
quantified, non-trivial reliability loss instead of fixing it. Option 4 is
context only, never a substitute trigger.

## What the owner decides

1. Whether to move the σ trigger to after block 2 (option 2, needs
   rewording `:389-391` and `:619-621`) or drop it and accept the
   reliability loss quantified above (option 3).
2. Whether to also extend the already-authorised calibration to 2 runs/arm
   on P1 and F1 now, as a cheap early signal (option 1, needs the owner's
   nod since it changes what `:555-557` literally specifies) — independent
   of the choice in (1).
3. If option 2 is chosen: confirm the block-4 cost contingency
   (≈192-480 USD by the protocol's own anchor) against the 1,500 USD
   ceiling is acceptable as a possible addition to the ≈1,000 USD point
   estimate.
