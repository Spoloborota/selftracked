# S7-C (compaction threshold) and metric-1 aggregation — settled with local measurement

Generated 2026-09-06. Answers two items from the open-forks inventory, section B:
S7-C (row "S7-C (compaction threshold)") and "delegation-regime-metrics
aggregation". Read-only against the repository; no tracker verb, no git mutation.
Sources: `docs/research/2026-09-05-main-loop-context-composition.md`,
`docs/research/2026-09-05-delegation-regime-metrics.md` (incl. its Correction
section), and — kept outside the repository — the owner's session transcripts and
the session-metrics output (its per-session and per-spawn tables, its report and
its documentation), the cache-rebuild-causes note and the open-forks inventory
itself. The 7 non-stub session transcripts of this project were read for counts
and usage only — no text quoted. The arithmetic was done in throwaway scripts
(not kept). Session labels S1, S2, S3 below are this document's own, assigned in
order of first appearance; they are unrelated to the story identifiers S7 and
S7-C.

## Part A — S7-C, the compaction threshold

### New evidence not in the cited documents: every compaction in the corpus was manual

The transcripts carry a `compact_boundary` system record with an exact
`compactMetadata` block (`trigger`, `preTokens`, `postTokens`, `durationMs`) — the
platform's own accounting, not a chars/4 estimate. All **35 compact_boundary
records across the 7 sessions have `trigger: "manual"`. Zero are `"auto"` or
any other value.** This means the platform's automatic compaction mechanism —
whatever its default threshold is — **never fired once** in 5,057+ turns spanning
2026-08-09 to 2026-09-06, even though one session reached a pre-compaction size of
948,701 tokens before the owner/agent compacted it by hand.

**Platform default: not documented in any material read for this task, and not
observable from this corpus** — it either never triggers below ~950K tokens, or
is effectively superseded by an established manual habit (consistent with the
`pre-compact`/`post-compact` skills already in this environment's skill set).
Either way, the "keep the platform default" option is not a real option today:
there is no evidence of it ever acting, so its "consequence in tokens per session"
is unmeasurable — the actual operative rule right now is **ad hoc manual
judgment**, and that judgment is highly inconsistent.

### Where the 35 real compactions actually fired

`preTokens` (context size at the moment of each manual compaction), pooled over
all 35 events: **min 87,002, median 370,899, mean 402,504, max 948,701** — a
10.9× spread between the smallest and largest trigger point. Two sessions
account for the extreme tail: S1 (max 948,701) and S2 (max
871,711); these are the same two sessions `docs/research/2026-09-05-main-loop-context-composition.md:163`
already flagged as reaching "947,327 and 870,047 tokens = 3.5× the pooled median
turn." The other 5 sessions never compact above ~730K and mostly compact well
below 500K. **There is no consistent threshold in force today** — compaction
happens anywhere from 87K to 949K tokens depending on session, not on a rule.

### Cost of the compaction turn itself and the turns right after it

The compaction operation's own token cost (the summarization call) is **not
observable from the local transcript** — the `compact_boundary` record carries
no `usage` block (confirmed by inspection of the records immediately around it);
`durationMs` (68–171 seconds per event, median ~112s) is the only cost proxy
available, and it is wall-clock, not token, cost.

What is measurable: the **first turn after compaction**, across 30 of 35 events
with a subsequent turn recorded (5 sessions' final compaction is at or near the
end of the read transcript). Its prompt size is small — **median 73,153 tokens**
(min 0, max 86,009) — comparable to a fresh session's starting floor (44K–71K per
Finding 1 of the composition note). But **every one of these first turns pays a
near-total cache rewrite**: median `cache_creation_input_tokens` 49,669 (up to
86,007), and **12 of 30 (40%) show `cache_read_input_tokens = 0`** — a complete
cache miss, not a partial one, on the very next turn after compacting. This
matches the cache-rebuild-causes finding cited in the brief almost exactly (that
document's own rebuild definition structurally excludes the post-compaction turn
from being *counted* as a rebuild, the cache-rebuild-causes note's
"Contingency table" section — but the raw cost is real and happens on all 35/35
events, not a fraction of them). **Compacting is not free: it buys a smaller
steady-state context at the cost of one guaranteed near-full cache rewrite per
event**, ~50–86K tokens.

### Loss of load-bearing detail (re-read/re-run proxy)

Across the 4 sessions with compactions (34 post-compaction segments, 4,319
post-compaction turns total), a turn counts as a "repeat" when its `Read` file
path or `Bash` command text matches one issued in the immediately preceding
segment (i.e., before the compaction that separates them). **42 of 4,319
post-compaction turns (1.0%) repeat prior work by this proxy.** This is a coarse
lower bound (it only catches literal path/command repeats, not re-derived
reasoning), but it says compaction is not visibly forcing large-scale rework in
this corpus — the loss, where it exists, is not surfacing as repeated commands.

### Per-turn cost as a function of prompt size, and what a fixed-share rule buys

Cost per turn scales with prompt size at the cache-read rate for the steady
(non-rebuilding) case — this is arithmetic, not a new finding (Sonnet 5
$0.20/MTok, Fable 5.1 $0.25/MTok cache-read, per the composition note's tariff
snapshot). What is new: reconstructing each session's own turn-by-turn prompt
size and asking, for candidate ceilings T ∈ {600K, 700K, 800K} (60/70/80% of an
**assumed** 1M-token context window — the actual configured window is not
documented in any material read; 1M is used because the corpus's own median
prompt, 253,654 tokens, already exceeds a 200K window, and the largest
uncompacted tail, 948,701, sits just under 1M without ever auto-firing, which is
only consistent with a window at or above roughly that size), **how many excess
token-turns would have been avoided had each session compacted right when it
first crossed T, instead of waiting for its actual later manual compaction**:

| T (tokens) | sessions that ever cross | total excess token-turns | ≈USD (Sonnet cache-read rate, mixed-model lower bound) |
|---|---:|---:|---:|
| 300,000 | 6/7 | 365,430,944 | $73.09 |
| 500,000 | 2/7 | 109,133,899 | $21.83 |
| 600,000 | 2/7 | 52,209,294 | $10.44 |
| 700,000 | 2/7 | 22,091,071 | $4.42 |
| 800,000 | 2/7 | 6,308,828 | $1.26 |

(USD is a lower bound: only Sonnet's rate is applied uniformly and several
turns in the corpus run under Opus/Fable at different rates, per the
composition note's own limitation 8.)

At every T ≥ 500K the effect is concentrated in exactly the same two sessions
(S1, S2) that already carry the corpus's extreme tails — the
other 5 sessions never accumulate meaningfully past 500K before their own manual
compaction, so a fixed-share ceiling in this range changes nothing for them and
is a pure backstop against pathological single-session tails. At T=300K the
picture is different in kind, not degree: 6 of 7 sessions cross it almost
immediately (300K is below several sessions' typical operating size), so a rule
that low would force far more frequent compaction — each with its own ~50–86K
guaranteed cache-rewrite cost from the section above — likely erasing the
saving. **The cost curve is not flat: it is cheap and clearly bounded in the
700K–800K range, and gets expensive fast below ~500K** because the per-event
compaction overhead starts competing with the per-turn saving.

### Does S7-C dissolve?

The brief in `docs/research/2026-09-05-main-loop-context-composition.md:167`
called this a trade-off between "a measured per-turn saving against loss of
load-bearing detail" and left it for a ruling. With this session's numbers:

- The loss side is measured and small: 1.0% of post-compaction turns show any
  re-read/re-run signal at all, and it is a lower-bound proxy, not zero, but not
  the dominant cost either.
- The saving side is measured and concentrated: a 700–800K fixed-share ceiling
  recovers a few million tokens (a few dollars) from exactly the two sessions
  that already blew past any reasonable multiple of the median turn — a pure
  backstop against tail sessions, not a broad win.
- **A separate, larger, already-quantified cost exists that a size threshold
  cannot reach at all:** the cache-rebuild-causes note found
  idle gaps > 60 minutes cause 65% of all cache rebuilds by count and **75.0%
  of all rebuild tokens (3,652,197 of 4,871,269)** — and this can strike a
  session at *any* size, including one recently and correctly compacted. A
  fixed-share rule does nothing to prevent a small, freshly-compacted session
  from idling 17–28 hours and paying a full-price rebuild on resume (two such
  cases are on record in that document). Only compacting proactively *before*
  an expected pause bounds that specific, larger cost — matching the cache-read
  finding above that a post-compaction turn's rewrite lands on a small base
  (median 73,153 tokens) rather than whatever size the session had grown to.

These two levers are complementary, not competing options on the same axis, so
the fork as originally framed ("where to set the compaction threshold") is
narrower than the real decision. **S7-C dissolves to a two-part rule, not a
single number:**

1. **Compact before any expected pause** (end of a work session, before a known
   break) regardless of context size — this targets the larger, already-measured
   cost (75% of 4,871,269 rebuild tokens) and a failure mode a size rule cannot
   reach.
2. **A generous fixed-share ceiling as a backstop** for continuously active
   sessions that never pause — 700K–800K tokens (against the corpus's own
   evidence; recompute against the platform's actual documented window once
   confirmed), because below ~500K the per-event compaction overhead (50–86K
   tokens, guaranteed on every event) starts eating the saving, and above 800K
   the only two sessions ever affected are already the pathological tails this
   is meant to catch.

**Recommended rule and measured saving:** pre-compact before every expected
pause (saves up to 3,652,197 tokens of idle-caused rebuild cost across the
corpus, 75% of the measured rebuild total) **plus** an 800,000-token ceiling as
a backstop (saves 6,308,828 excess token-turns, ≈$1.26 at Sonnet's rate, over
the corpus, concentrated in 2 of 7 sessions) — in place of today's undocumented,
never-fired default and an actual manual habit ranging 87,002–948,701 tokens
with no consistency.

## Part B — delegation-regime-metrics aggregation for metric 1

This part corrects `docs/research/2026-09-05-delegation-regime-metrics.md`: the
aggregation its Correction section proposes for metric 1 is not the mechanical
formality it was taken to be, and the correction is recorded there under
"Correction 2026-09-06 (metric 1 aggregation)".

Recomputed directly from the per-spawn rows (session metrics) (889 of 1,045 spawns
have `joined=1` and `report_chars>0`; this is today's live corpus, which has
grown since the cited document was written — session S3 alone grew from
245→401→524 main-loop turns across the sources read for this task, so these
numbers are expected to differ from the document's as-published 2026-09-05 figures,
not to reproduce them).

| aggregation | value | n |
|---|---:|---:|
| per-spawn median of ratios (pooled across all valid spawns) | **0.6304** | 889 |
| pooled sum-then-ratio (Σbrief_chars / Σreport_chars, all spawns) | **0.5746** | 889 |
| per-session median (ratio computed per session, then median of the 7) | **1.2500** | 7 sessions |

Per-session ratios, sorted: 0.2626, 0.7428, 0.8038, 1.2500, 1.8318, 2.4741,
6.4087 (mean 1.9677, population stdev 1.9374 — high spread, small n).

### Which aggregation is robust to the async-report join defect

The join-coverage rate (`joined=1` share) varies sharply by session: 6 of 7
sessions join 97–100% of their spawns, but S1 joins only **61.7%**
(234 of 379) — the worst in the corpus, and also the single largest session by
report volume: it alone supplies **49.8% of the pooled sum's denominator**
(`Σreport_chars`). Excluding just that one session:

| aggregation | full corpus | excluding S1 | relative shift |
|---|---:|---:|---:|
| pooled sum-then-ratio | 0.5746 | 0.884 | **+54%** |
| per-spawn median | 0.6304 | 0.9551 | +52% |
| per-session median | 1.2500 | 1.5409 | +23% |

**Pooled sum-then-ratio is the least robust**: because it weights by token
volume, the one session with the worst join coverage also has the largest
weight, so an incomplete join in that single session moves the entire corpus
figure by more than half. Per-spawn median is nearly as sensitive (it still
weights by spawn count, and that session supplies 26% of valid spawns).
**Per-session median is the most robust**: each session counts as one vote
regardless of its size or join rate, so the same exclusion moves it by only
23% and never changes which side of either proposed bar it lands on.

### Are the proposed bars (≥1.0 revert, ≤0.6 loosen) reachable, and what would have to change

On today's data the three aggregations **do not agree on which side of the
bars the regime is even on**:

- Pooled sum-then-ratio (0.5746) **already crosses the loosen bar** (≤0.6) —
  it would say "loosen delegation further."
- Per-spawn median (0.6304) sits in the **inconclusive zone** between the bars.
- Per-session median (1.2500) **already crosses the revert bar** (≥1.0) — it
  would say "revert to inline."

These are opposite recommendations from the same underlying data, produced
purely by the choice of aggregation — which is exactly the ambiguity the
Correction section in `docs/research/2026-09-05-delegation-regime-metrics.md:237`
flagged when it wrote "any rule keyed to metric 1 must name its aggregation."
Given the robustness finding above, the disagreement is not noise to average
away: the pooled and per-spawn figures are being pulled toward "loosen" largely
by one incompletely-joined session, while the per-session figure — immune to
that pull — points the opposite way, toward "revert." **What would have to
change to cross a bar depends entirely on which aggregation is adopted:**
under per-session median, nothing further needs to change — the bar is already
crossed, pending only the owner accepting the aggregation; under pooled
sum-then-ratio, the metric would need to rise by ~74% (0.575→1.0) to flip from
"loosen" to "revert," a swing already shown to be within reach of a single
session's join-coverage fix; under per-spawn median, a similar ~59% rise
(0.63→1.0) would flip it.

### Recommendation

The open-forks inventory (section B)
currently lists this item as "dissolvable now... ratification only" — **that
classification does not hold under this recomputation.** The aggregation
choice is outcome-determinative on live data (loosen vs. revert vs.
inconclusive), so accepting the Correction's proposed pooled sum-then-ratio is
not a mechanical formality; it is a live methodological choice with a
demonstrated robustness defect (54% swing from one session's join-rate
artifact). **Recommend pre-registering per-session median, not pooled
sum-then-ratio, keeping the proposed bars (≥1.0 revert, ≤0.6 loosen)** — for
reasons: (1) it is measurably 2.3–2.6× less sensitive to the very join defect
the Correction itself was written to fix; (2) it treats each session as one
independent observation, matching how the power estimate in the same document
already reasons about "sessions per arm" (`docs/research/2026-09-05-delegation-regime-metrics.md`
"Sample size" section) — the eventual controlled experiment will need
per-session values regardless; (3) on today's 7-session sample it already
reads 1.25, past the revert bar, which — if the owner accepts this
aggregation — means metric 1 alone would already argue for reverting the
delegation default, a materially different conclusion than the document's
own pooled-based narrative ("briefing is no longer net context-negative").
The residual weakness of per-session median is its small effective n (7
sessions, high spread); this argues for collecting more sessions before acting
on the bar-crossing alone, not for choosing a more session-count-sensitive
aggregation to paper over that weakness.
