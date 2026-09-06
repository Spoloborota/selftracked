# Delegation-regime metrics: what would let us decide instead of rule

Dated 2026-09-05. Evidence for epic `process-review`, story S7 follow-on. Read-only;
no tracker verb, no git write. Full paths, raw script output and the prototype live
in the private working folder.

## Question

The user-level instruction file fixes a delegation regime by assertion: the main
loop executes nothing a cheaper tier can execute. The prior measurement (S7 theme
A) found this regime costs 19.7% of admitted context and did not lower per-turn
growth. Rather than rule on the regime now, this note asks: **which metrics,
collected continuously across sessions and projects, would let the fork be
settled by data** — and builds a prototype that computes them today.

## What the S7 measurement settled and left open

Settled: subagent reports are genuinely small (median 1,070 chars vs. Read's
3,075); the spawn prompt outweighs the report (1.46 tokens briefed per token
returned, pooled); growth per turn did not correlate with delegation density
(1,610 vs. 1,218 tokens/turn across the least- and most-delegated sessions); tool
calls per turn were comparable (0.79–1.06) across sessions, so the growth
comparison is not confounded by call volume.

Left open: no inline-vs-delegated experiment exists — every number is
observational, drawn from a regime that was constant across all seven sessions.
Subagent transcripts were not measured (main-loop context only), so the *full*
cost of a spawn — what the subagent itself burned — was invisible. There was no
work-unit denominator, so sessions of different length and task mix could not be
compared on equal footing. And no redo/escalation signal existed to show when
delegation failed and had to be repeated.

## Metric set

| # | metric | formula (transcript fields) | unit | decides | threshold / comparison | computable now? |
|---|---|---|---|---|---|---|
| 1 | briefing efficiency | Σ(Agent tool_use `input` chars) / Σ(matching `tool_result` chars), joined by `tool_use_id`; per subagent model via `subagents/*.meta.json` | tokens returned per token spent (chars/4) | whether spawn *prompts* are the lever, or the *count* of spawns is | pooled ratio > 1.0 means delegation is net context-negative before the subagent's own work is counted | yes — S7 scripts + this prototype |
| 2 | growth per turn by turn class | for turns ordered by first-seen `message.id` within a compaction segment: Δprompt = prompt(turn) − prompt(prev); prompt = input+cache_read+cache_creation; class = {spawn, inline_read, inline_edit, other_tool, no_tool} by the tool(s) the turn itself issues | tokens/turn | whether a spawning turn costs more or less than the inline turn it would replace | spawn-class median vs. inline_edit-class median, same session | yes |
| 3 | turns-to-compaction, tokens-to-compaction | per segment between compaction boundaries (segment reset = >50% prompt drop, per S7): turn count, Σ positive Δprompt | turns; tokens | the prime directive's own stated metric | delegated-regime sessions reach compaction after more turns *at matched work-units* than inline ones | yes, turns; tokens needs the work-unit normalizer (below) |
| 4 | USD/session, orchestrator vs. subagents | four-counter sum per turn × tariff, keyed by that turn's own model; orchestrator from the main transcript, subagents summed from `subagents/*.jsonl` (never the Agent-result last-request figure, which understates spend ~31×, `2026-09-05-audit-measurement-method.md`) | USD | total spend and its split, the tiering rule's "spend a close second" clause | subagent USD/work-unit vs. orchestrator USD/work-unit the same work would have cost inline (the #276 bracket) | yes, where a tariff entry exists for the model string (currently 3 of the corpus's model strings priced) |
| 5 | work-unit denominator | see next section | commits / edits / events / user-turns | makes 2–4, 6 comparable across sessions of different length | n/a — an input to the others, not itself a fork | partial, see below |
| 6 | delegation counterfactual ("kept out of the main loop") | per subagent: Σ its own `tool_result` chars ("read") − its final assistant text chars ("returned"); /4 for tokens | tokens | the direct measure of what delegation buys, independent of the spawn-prompt cost | high kept-out/returned ratio = delegation is buying real leverage; low ratio = the subagent barely filtered anything | yes — this prototype |
| 7 | redo rate | subagents whose `meta.json` `description` (or the spawning turn's task text) repeats within one session/story, or whose report is followed by another `Agent` spawn with an overlapping description before the next user turn | count / session | whether delegation is failing and being re-run, hiding cost in retries | any nonzero rate on a sample flags the regime is not "spawn once, done" | no — needs a description-similarity pass; not attempted in the prototype (time-boxed out) |

## Confounds and controls

- **Task-mix confound.** A research-heavy session naturally spawns more than an
  edit-heavy one; comparing raw delegation density across sessions conflates
  regime with task type. Control: stratify by the tracker's own story/epic type,
  or by the metric-5 work-unit ratio (edits per turn) as a task-mix proxy.
- **Model-tier confound.** Sessions ran under three different session models over
  the corpus's lifetime (S7 Finding 1); tariffs and even token/char ratios differ
  by model. Control: every USD and briefing-ratio figure is already kept
  per-model (metric 1's table, metric 4's split); never pool across models
  without saying so.
- **Selection bias toward success.** Measuring only completed sessions hides
  redos and abandoned spawns. Control: metric 7, even as a coarse flag.
- **Segment-detection approximation.** The >50%-drop heuristic for compaction
  boundaries (inherited from S7) can miss or double-count a segment when growth
  is unusually spiky. Control: cross-check segment count against the transcript's
  own `compact_boundary` records (the prototype logs both; they should be within
  1–2 of each other per session).
- **Sum-vs-median aggregation.** Pooling briefing-efficiency by summing tokens
  across all sessions first (S7's method, ratio 1.47) gives a different number
  than the median of each session's own ratio (0.78–6.47 in the prototype,
  median ≈3.79) — the sum is dominated by the largest sessions. Report both;
  a decision rule keyed to only one is silently choosing a weighting.
- **This-session contamination.** One of the seven sessions used for the
  prototype is the one that produced this document; its transcript is
  necessarily incomplete (still being written) and slightly over-represents
  research-type spawns. Flagged, not excluded — excluding it would shrink an
  already-small sample further.

## Work-unit denominator: candidate assessment

| candidate | available from | portable across projects | what it misses |
|---|---|---|---|
| commits in the session's time window | `git log` timestamps bracketing the session's first/last transcript line | yes, any git repo | multi-session epics split a unit of work across sessions; timestamp-to-session mapping is approximate |
| tracker events written | diff of the `events` table between the dump committed before and after the session | only for a project that runs this tracker (selftracked itself) | not available in project B or any non-selftracked project — cannot be the cross-project denominator |
| edits landed | count of `Edit`/`Write`/`MultiEdit`/`NotebookEdit` tool_use calls with no error result, from the transcript alone | yes | says nothing about edit size or importance; a one-line fix and a rewrite count equally |
| user turns | count of `type=="user"` records that are not a `tool_result` | yes | measures session length, not output — a chatty session and a productive one both score high |

**Recommendation:** use **edits landed** as the primary cross-project
denominator (available from the transcript alone, no git dependency, comparable
project to project) and **commits** as a secondary check where a repo is
available; keep **tracker events** as a selftracked-only sanity cross-check,
not the general-purpose denominator. **User turns** is useful only as a
task-mix control, never as the work denominator itself.

## Collection design

A single script under the user-level scripts directory (prototyped in the
private working folder as `session_metrics.py`) walks
`<user scripts root>/projects/<project>/*.jsonl` (main-loop transcripts) and
each session's `subagents/*.jsonl` + `*.meta.json`, reusing the S7 scripts'
dedup-by-`message.id` and chars/4 reconstruction rather than re-deriving them.
It emits one row per session — project (or an opaque per-machine index for a
project the owner does not want named), session id prefix, date, model(s) seen,
turns, compaction count, metrics 1–4 and 6 — into a CSV or a small SQLite file
the owner keeps privately; nothing here goes to a tracked file.

**Cadence.** A Stop hook running the script against the just-closed session's
own transcript, appending one row, is preferable to a weekly manual pass:
sessions vary from 19 to 2,473 turns in the existing corpus, so a fixed
wall-clock cadence would under-sample short sessions and let a single very long
session dominate a week's batch. The hook's own cost is one script invocation
per session end, not per turn — mechanical, cheap, and matches the class of
work this project already delegates to `haiku`-tier automation.

**Comparison report.** Per project: median and IQR of each metric, split by
model where the tariff table has an entry. Pooled: the same, weighted by the
work-unit denominator (metric 5) rather than by raw token count, so one huge
session cannot stand in for ten normal ones.

## Sample size

Using the S7 corpus's own between-session variance as the working estimate:
median growth-per-turn ranges 1,130–1,652 tokens across seven sessions (mean
≈1,370, sample sd ≈180, coefficient of variation ≈13%). For a two-sample
comparison (inline-regime sessions vs. delegated-regime sessions) to detect a
20%-relative difference in a metric with that variability, the standard
rule-of-thumb sample size is `n ≈ 16·(sd/effect)²` per arm (two-sided,
80% power, conventional 5% significance). With sd/effect ≈ 0.13/0.20 ≈ 0.65,
`n ≈ 16·0.42 ≈ 7` sessions per arm. Because task-mix (a confound above) adds
variance the seven-session sample cannot separate out, **the practical floor is
10 sessions per arm**, more if the comparison is stratified by model or task
type. This is a plain-language power estimate, not a formal design — it exists
to say "seven sessions is not enough to rule either way," which the S7 report
already stated qualitatively (limitation 8: four of seven sessions have no
tariff entry at all).

## Prototype results

Computed by `session_metrics.py` over the seven selftracked sessions (turns ≥5;
one further session and a "project B" — a second, larger project referenced
only by index, read for usage/model/tool-name fields alone, never message text)
used for a scale check.

**Metric 1 — briefing efficiency**, per session (chars, Agent spawn / Agent
result): 0.78, 2.40, 2.97, 3.79, 3.87, 5.24, 6.47 — median ≈3.79. Pooled
sum-then-ratio (matching S7's method): **1.47**, reproducing S7's independently
published 1.46 almost exactly — a useful cross-check that the two measurement
passes agree.

**Metric 2 — median growth per turn by class** (tokens, chars/4), across the
seven sessions: spawn 509–2,616; inline_read 1,037–1,774; inline_edit
1,275–2,045; other_tool 1,072–1,947. No class is uniformly cheaper across all
seven sessions — in three of seven, a spawning turn's own growth exceeds the
matching inline-edit turn's; in the other four it is lower. This is the
sharpest open question: S7 showed delegation didn't lower *aggregate* per-turn
growth; this finer split shows it doesn't even reliably lower the growth of the
*spawning turn itself*, let alone the turns it replaces.

**Metric 3 — turns/tokens per compaction segment**, median across sessions:
segment turn counts 19–141 (median 102); segment token totals 39,221–405,496
(median 214,133).

**Metric 4 — USD, orchestrator vs. subagents**, where a tariff entry exists for
the session's model: orchestrator ranged \$0–\$148 across sessions (median
\$24), subagents \$6–\$1,005 (median \$88) over the same sessions — **subagents
outspent the orchestrator in six of seven priced sessions**, sometimes by an
order of magnitude, because the last-request Agent-result figure the harness
surfaces is not spend (per the neighbour-project semantics); the true subagent
total requires summing each subagent's own transcript.

**Metric 6 — delegation counterfactual**, pooled over 1,078 subagent
transcripts located across the seven sessions: median 95,347 chars read
internally by a subagent vs. median 4,014 chars returned — **median ≈22,300
tokens kept out of the main loop per subagent**, a leverage ratio of roughly
23:1 between what a subagent absorbs and what it hands back.

**Project B** (metadata-only pass, 6 sessions sampled): 15–729 subagent
transcripts per session; subagent USD ranged \$8–\$37 per session across the
opus/sonnet/fable mix present there — included only to show the script
generalizes past one project, not as a claim about that project's regime.

## What a decision rule would look like (pre-registered)

With ≥10 sessions per arm (inline-favoring vs. delegation-favoring regime,
held for a full session each, work-unit matched by edits-landed ±20%):

- **Revert the rule** (favor inline) if the median briefing ratio (metric 1)
  stays above 1.2 tokens spent per token returned **and** the metric-6 leverage
  ratio falls below 10:1 **and** turns-to-compaction (metric 3) does not
  improve by ≥15% at matched work-units — i.e., delegation is not buying
  compaction headroom, spawn prompts are not cheap, and the subagent is not
  filtering much.
- **Keep the rule as-is** if turns-to-compaction improves ≥20% at matched
  work-units and the metric-6 leverage ratio stays ≥15:1 (the prototype's 23:1
  clears this bar today, on observational data only).
- **Tighten the rule** (raise the bar for what gets delegated) if metric 4
  shows subagent USD/work-unit exceeding the orchestrator-inline-equivalent
  cost from the #276 bracket, even while metric 6's leverage looks good — i.e.,
  the subagent is filtering context but burning disproportionate money doing
  it.
- **Loosen further** if leverage stays high (>15:1) and the briefing ratio
  drops below 1.0 (a token returned costs less than a token of briefing).

None of these thresholds are met or refuted by the seven-session prototype
alone; it demonstrates the metrics are computable and gives their current
order of magnitude, not a verdict.

## Limitations

1. chars/4 under-counts tokens by a median ≈1.69× (S7 calibration), non-
   uniformly: JSON-heavy tool_use content is closer to chars/4 than prose.
2. Compaction-segment detection (>50% prompt drop, S7's heuristic) does not
   always agree exactly with the transcript's own `compact_boundary` count.
3. Metric 7 (redo rate) was scoped but not built; its number today is
   "unmeasured," not "zero."
4. Four of the corpus's model strings have no tariff entry, so metric 4 prices
   a subset of turns per session; its totals are a lower bound on true spend.
5. The project-B pass is capped (6 sessions, 15 subagents/session) for time
   and never reads that project's message text by design — illustrative of
   scale, not a full accounting.
6. Every number here is observational: the regime was constant across all
   seven sessions. No inline-regime session exists yet to compare against;
   the decision-rule section is a pre-registration, not a result.
7. One of the seven sessions is this document's own, transcript still
   in-progress at measurement time.

## Correction 2026-09-05

An `Agent` spawn runs asynchronously: the immediate `tool_result` is a fixed ~1,125-character launch confirmation, and the subagent's real report arrives later as a string-content `user` record wrapping `<task-notification>`, which quotes the spawning block's `<tool-use-id>` and so joins to its spawn exactly.
Metric 1 read the launch confirmation as the report, so its denominator was the wrong bytes; separately, the tariff lookup matched model strings exactly only, mispricing a dated model string and printing an unpriced session as a measured zero.
Numbers below are re-derived over the same seven sessions, joining each spawn to its report by `<tool-use-id>`; the launch confirmation stays counted as the context it truly is, but out of the report denominator.

| figure | published | corrected |
|---|---|---|
| metric 1, per session | 0.78, 2.40, 2.97, 3.79, 3.87, 5.24, 6.47 — **superseded** | 0.44, 0.77, 1.01, 1.33, 1.63, 3.05, 3.39 |
| metric 1, median / pooled sum-then-ratio | ≈3.79 and **1.47** — **superseded** | **1.33** and **0.72** (0.60 if the launch confirmations are charged to the denominator as well) |
| "reproducing S7's independently published 1.46 almost exactly" | **superseded, retracted** | both passes classified tool-result content the same way and shared the blind spot, so the agreement confirmed the defect, not the number; S7's own figure is corrected to 0.57 in the composition note, at a different scope, and the two must not be cross-checked against each other |
| metric 4, an unpriced session | `orch_usd 0.00` — **superseded** | `n/a`, printed wherever no tariff row matched the model string |
| metric 4, subagent USD per session | \$5.90, \$23.72, \$27.68, \$89.91, \$219.18, \$535.83, \$1,004.78 — **superseded** | \$5.90, \$23.99, \$27.83, \$90.88, \$219.38, \$539.49, \$1,004.78 — longest-prefix key matching now prices `claude-haiku-4-5-20251001` at the Haiku 4.5 row |

**What changes.** The briefing-efficiency framing of the spawn-count fork inverts: briefing is no longer net context-negative on the pooled measure, and the pooled and per-session-median aggregations now straddle 1.0, so any rule keyed to metric 1 must name its aggregation.
**Proposed, not pre-registered until the owner accepts:** name the aggregation as the pooled sum-then-ratio; set the revert bar at pooled ≥ 1.0 (briefing outweighs everything returned) in place of 1.2, and the loosen-further bar at pooled ≤ 0.6, roughly 20% below today's corrected 0.72, in place of 1.0.
**What does not change.** Metrics 2, 3 and 4 are computed from the four usage counters and never used the Agent-result bytes, so the growth-per-turn split, the compaction-segment figures and the orchestrator/subagent USD split stand.
Growth per turn still does not fall with delegation density. Metric 6's leverage — median 95,329 chars read inside a subagent against 3,998 returned, ≈22,300 tokens kept out, ≈23:1 — is measured inside subagent transcripts, is untouched by this defect, and still clears the 15:1 bar.
Limitations 1–7 stand unchanged; this correction adds an eighth, that a few task-notifications carry a `<tool-use-id>` belonging to no spawn in the same transcript (0–4 per session, 8 of 656) and are excluded from the join rather than guessed at.

**Correction 2026-09-06 (metric 1 aggregation).** The aggregation named above is outcome-determinative, so proposing the pooled sum-then-ratio is a live methodological choice and not a formality.
Recomputed over 889 valid spawns, the three aggregations land on opposite sides of the proposed bars: pooled sum-then-ratio **0.5746** already crosses the loosen bar (≤ 0.6), per-spawn median **0.6304** sits between the bars, and per-session median **1.2500** already crosses the revert bar (≥ 1.0).
They also differ in robustness: excluding the one session whose async reports join worst moves the pooled figure by 54% and the per-spawn median by 52%, against 23% for the per-session median, which never changes the side of a bar it lands on.
**Recommended, pending the owner's ruling:** pre-register the per-session median rather than the pooled sum-then-ratio, keeping the proposed bars (≥ 1.0 revert, ≤ 0.6 loosen) unless the owner re-sets them against that aggregation.
Derivation, per-session ratios and the robustness table: `docs/research/2026-09-06-compaction-threshold-and-metric1.md`, "Part B — delegation-regime-metrics aggregation for metric 1".
