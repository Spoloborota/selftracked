# Main-loop context: what it is made of per turn, and what is compressible

Dated 2026-09-05. Evidence for epic `process-review`, story S7, theme A: a
measurement of selftracked's own working process, since the orchestrating session
pays for its whole accumulated context on every turn and nobody had measured what
that context contains. Read-only; no tracker verb, no git write. The full
derivation, with the scripts, lives in the private working folder.

**Question.** What does the main-loop (orchestrator) context consist of per turn,
and which part of it is compressible?

**Data set.** Seven session transcripts of this project carrying assistant turns,
**5,057 turns**, spanning **2026-08-09 to 2026-09-05** (dates from the
transcripts' own timestamps). Six further transcript files are stubs with no turns
and are excluded. Sessions are labelled A–G; three session models appear.

## Method

Following a token-semantics research compiled from a neighbouring project:

- **A turn is one distinct `message.id`.** Raw assistant records in a transcript
  are streaming deltas: several share one id and the usage figure accumulates to
  a final snapshot. Dedupe by `message.id` and take the last snapshot.
- **Four counters:** `input_tokens`, `output_tokens`, `cache_read_input_tokens`,
  `cache_creation_input_tokens`; **a turn's prompt size** = `input + cache_read +
  cache_creation`. Subagent records are excluded.
- **Compaction** is detected from the compaction-boundary and compaction-summary
  records, which agree throughout; the accumulator resets at each one.
- **Content is estimated at chars/4**, every block walked and categorised.
- **Calibration.** Reconstructed prefix ÷ measured prompt, pooled median
  **0.454**. Two components close the gap. (a) A fixed baseline the transcript
  does not store — system prompt, tool definitions, always-loaded instruction
  files, session-start hook output — measured as *first turn's prompt minus first
  turn's reconstruction*: **median 41,321 tokens**; adding it lifts the ratio to
  **0.63**. (b) A per-session least-squares fit of
  `prompt = intercept + k · (chars/4)` gives median **k = 1.687** (≈2.37 chars
  per token for this JSON-heavy content), its intercepts (37.9K–54.3K)
  independently reproducing the baseline. So **every chars/4 figure below is a
  lower bound**; composition is a share of the reconstructed prefix, the baseline
  stated separately.
- **Tariff snapshot 2026-09-05**, cache read: Fable 5.1 $0.25/MTok, Sonnet 5
  $0.20/MTok. Four of the seven sessions have no table entry for their model
  string, so USD is **n/a** for those and no price is invented.

## Finding 1 — per-turn prompt size and growth

| session | turns | first turn | median | p90 | max | compactions | median tail before a compaction |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 2473 | 44,295 | 319,744 | 626,710 | 947,327 | 13 | 484,686 |
| B | 550 | 47,673 | 179,215 | 310,257 | 386,942 | 5 | 243,881 |
| C | 19 | 47,517 | 66,829 | 85,142 | 86,738 | 1 | — |
| D | 1487 | 58,000 | 247,697 | 521,929 | 870,047 | 11 | 388,583 |
| E | 174 | 47,768 | 211,571 | 354,762 | 392,387 | 2 | 147,805 |
| F | 109 | 71,337 | 196,748 | 329,606 | 347,764 | 0 | — (last 347,764) |
| G | 245 | 53,229 | 192,212 | 316,815 | 352,096 | 2 | 310,042 |

Pooled over 5,057 turns: **median prompt 253,654 tokens**, mean 297,766 —
consistent with the earlier audit's 259K median (a subset of these sessions). A
session starts at a floor of 44K–71K tokens and adds **1,130–1,652 tokens of
durable context per median turn**, all re-read on every later turn until
compaction. USD per turn where a tariff entry exists: the Fable 5.1 session
**$0.1125** median ($32.61 over 245 turns), the two Sonnet 5 sessions $0.0676 and
$0.0568, four sessions **n/a** (the earlier audit's $0.1436 is the same order on
a differently-weighted subset).

## Finding 2 — composition of the context

Averaged over all 5,057 measurable turns:

| category | tokens/turn (chars/4) | share of reconstructed prefix |
|---|---:|---:|
| tool_use inputs — arguments the main loop itself writes | 45,920 | 32.2% |
| attachments — reminders, listings, injected files | 29,222 | 20.5% |
| user messages and inline reminder text | 20,822 | 14.6% |
| tool results — Bash | 17,259 | 12.1% |
| tool results — Agent (subagent final reports) | 11,342 | 8.0% |
| tool results — Read | 9,102 | 6.4% |
| assistant text | 4,063 | 2.9% |
| compaction summaries | 3,314 | 2.3% |
| tool results — Edit/Write confirmations | 873 | 0.6% |
| assistant thinking, as stored | 292 | 0.2% |
| tool results — other | 220 | 0.2% |
| Grep / Glob / WebFetch | 0 | 0.0% |
| **reconstructed total** | **142,428** | 100% |

Beside it, per turn: the **fixed baseline of 41,321 tokens = 16.3%** of the pooled
median prompt, of which the **always-loaded instruction files are 24,517
characters ≈ 6,129 tokens = 2.4% of the median prompt and 14.8% of the baseline**
(the cross-project instruction file is 16,844 of those characters, 69%).

The largest category is not any tool's output — it is **the arguments the main
loop writes**. Over the corpus's lifetime 7,253,335 tokens were admitted:
tool_use inputs 33.1%, attachments 18.3%, user messages 16.2%, Bash results
10.5%, Agent reports 8.4%, Read results 5.5%, assistant text 4.0%, compaction
summaries 3.0%.

Sizes behind it — tool_use inputs: Agent spawn prompts 1,018 calls, median 2,750
chars, 819,091 tokens lifetime; Write bodies 415 calls, median 5,346 chars,
737,000 tokens; Bash commands 2,614 calls, median 441 chars, 617,789 tokens.
Tool results: Bash 2,614 results, median 405 chars; Agent 1,018, median 1,070;
Read 217, median 3,075, max 71,117. Thirty-six results exceed 20,000 characters
(279,183 tokens together); of the top fifteen, **fourteen are inline Read calls
of one long project document read whole** (71,117 down to 29,208 characters) and
one is a single subagent report. None is a Bash dump.

## Finding 3 — what is compressible

Deduplicated union over the lifetime denominator of 7,253,335 tokens of content:

| bucket | heuristic | tokens | share |
|---|---|---:|---:|
| oversized Bash results | one result over 8,000 chars | 193,549 | 2.7% |
| never referenced again | a result ≥ 2,000 chars whose paths / ids never reappear in any later assistant text or tool argument | 79,322 | 1.1% |
| duplicate Reads | the same file read again inside one compaction segment | 72,421 | 1.0% |
| **union of the three** | (a result may carry several flags) | **324,932** | **4.5%** |
| attachment noise | twelve reminder and listing kinds | 289,509 | 4.0% |
| **grand union** | | **614,442** | **8.5%** |

Per-session unreferenced share of results ≥ 2 KB: 0%, 2%, 5%, 7%, 8%, 8%, 10%. It
concentrates in Bash, not subagent reports — in the largest session 38,551 of
59,549 unreferenced tokens are Bash, against 6,208 of 364,490 Agent tokens (1.7%).

**A removed token is saved on every turn until the next compaction.** The 8.5%
union applied to the 253,654-token median prompt is **≈21,600 tokens per turn** —
at the Fable 5.1 cache-read rate **$0.0054 per turn**, ≈4.8% of the $0.1125
median turn, ≈$1.32 over that session's 245 turns; at the Sonnet 5 rate $0.0043
per turn, ≈6.4% of the $0.0676 median turn, ≈$6.4 over 1,487 turns; **n/a** for
the four sessions with no tariff entry. **The identifiable dead weight is under a
tenth of the context**: the context is not mostly waste, it is mostly the record
of what the session did.

## Finding 4 — what the practices already in force do

The delegation rule sends reads and multi-file work to subagents so only a final
message returns to the main loop.

- **Subagent reports are indeed small.** Median Agent result 1,070 chars against
  Read 3,075 (2.9×); p90 5,795 against 20,182 (3.5×); largest 31,245 against
  71,117 (2.3×).
- **The spawn prompt outweighs the report.** Agent tool arguments total 819,091
  tokens against 610,378 of Agent results: **1.46 tokens spent briefing per token
  received back.**
- **Inline reading has effectively stopped.** The newest, most-delegated session
  holds 474 tokens of Read results in 245 turns, against 12,656 of Agent results
  and 73,308 of Bash; the oldest session holds 223,893 tokens of Read results.
- **Growth per turn did not fall.** Median growth by session: 1,130, 1,218, 1,305,
  1,459, 1,556, 1,610, 1,652 tokens/turn. The most-delegated session (0.18 Agent
  calls per turn) grows at 1,610; the least-delegated (0.11) at 1,218. Agent
  density and growth do not correlate, and tool calls per turn are 0.79–1.06
  everywhere, so the figures are comparable. **Delegation changed the composition
  of the context, not its rate of growth**: file bodies were replaced by spawn
  prompts and Bash traffic.

## Options for the lever (reported, not decided; shares are of admitted content)

| option | share it targets | note |
|---|---:|---|
| 1. Shorter subagent return contracts | 8.4% (Agent reports) | reports are already short; the weight is the count. The adjacent, larger number is the spawn prompt at 11.3% |
| 2. Cap the Bash output the main loop reads | 2.7% flagged, of Bash's 10.5% | mechanical |
| 3. Delegate the reads still done inline | 5.5% (Read results), 1.0% provably duplicate | Finding 4: already run to completion; headroom is historical |
| 4. Trim the always-loaded instruction files | 6,129 tok/turn, 2.4% of median prompt | unconditional on every turn of every session; lowest ceiling, most predictable |
| 5. Suppress attachment noise | 4.0% | subject to limitation 4; not all of it under this project's control |
| 6. Compact earlier | summaries already cost 3.0% | tails reach 947,327 and 870,047 tokens = 3.5× the pooled median turn |
| 7. Fewer spawns rather than smaller ones | **19.7%** (819,091 prompt + 610,378 report over 1,018 spawns) | the single largest addressable block measured |

**Needs an owner ruling:** (4) how far to trim the always-loaded instruction
surface; (6) the compaction threshold, which trades a measured per-turn saving
against loss of load-bearing detail; (7) whether the spawn count itself is on the
table, given that delegation costs 19.7% of admitted content and did not lower
growth per turn — this one cuts against a standing directive and is a value call.
**Settled by the data:** (2) is mechanical and needs no ruling; (3) is already
applied; and (1) is shown to target the smaller half of the delegation cost.

## Limitations

1. The system prompt and tool definitions are not stored in a transcript. The
   41,321-token baseline is inferred; its internal split is not measured — only
   the instruction files' 6,129 tokens are directly known.
2. chars/4 under-counts by ≈1.69×, so every token figure is a lower bound, and
   not uniformly: prose is closer to chars/4 than JSON tool arguments, so the
   33.1% tool_use share is if anything understated.
3. Assistant thinking is nearly absent from the stored transcripts (0.2%); real
   contexts carry recent thinking blocks — an unquantified part of the gap.
4. Whether every attachment record is resident in the prompt on every later turn
   is **not verified**. If some are one-shot, the 20.5% attachment share is
   overstated and option 5's target shrinks.
5. The "never referenced again" heuristic matches paths and ids only and
   misclassifies both ways; treat 1.1% as an order of magnitude.
6. "Bash over 8,000 chars" is a size flag, not a waste measurement — 2.7% is an
   upper bound on what a cap removes, not a saving.
7. Compaction tails are approximated by detecting a >50% drop in the measured
   prompt series; 34 boundaries yielded 29 detected drops.
8. Four of seven sessions (3,216 of 5,057 turns) have no tariff entry, so every
   USD statement rests on three sessions; three session models appear in the
   corpus, so per-session numbers are given throughout.
9. No experiment was run — every option extrapolates from observed shares; no
   inline-versus-delegated A/B exists. Subagent transcripts were not measured:
   this is the main-loop context only, and the delegation options' full cost
   includes subagent spend, outside theme A.

## Correction 2026-09-05

An `Agent` spawn in this environment runs **asynchronously**: the immediate
`tool_result` for the spawning block is a fixed ~1,125-character launch
confirmation, and the subagent's real report arrives later as a separate
string-content `user` record wrapping `<task-notification>`, which quotes the
spawning block's own `<tool-use-id>` and so joins to its spawn exactly. The
classifier categorised a content-block list only, so every such record fell
through to "user messages": most subagent output was counted as user input and
the Agent-report share was understated. Re-running the **old** classifier
over today's corpus (5,123 turns; session G has since grown from 245 to 311
turns) reproduces the published shares to within 0.1 pp, so the shifts below are
the defect, not corpus drift.

| figure | published | corrected |
|---|---|---|
| Finding 2, user messages and inline reminder text | 20,822 tok/turn, 14.6% — **superseded** | 5,550 tok/turn, 3.9% |
| Finding 2, tool results — Agent | 11,342 tok/turn, **8.0% — superseded** | 11,222 tok/turn, 7.9%, and it is launch confirmations plus a few synchronous results, not reports |
| Finding 2, Agent reports (async) | absent — **superseded** | 15,054 tok/turn, 10.6% (new row; true Agent-report weight is 10.6% + 7.9% = 18.5%) |
| Finding 2, reconstructed total | 142,428 tok/turn — superseded | 141,491 tok/turn |
| lifetime, user messages | 16.2% — **superseded** | 4.6% |
| lifetime, Agent reports | 8.4% — **superseded** | 8.4% immediate + 11.5% async = 19.9% (denominator 7,321,951 tok) |
| Finding 4, "1.46 tokens spent briefing per token received back" | **superseded** | **0.57** — 831,574 spawn-prompt tokens against 1,454,418 of Agent-attributed return; 0.68 if the launch confirmations are excluded from the return side |
| option 1's target, "8.4% (Agent reports)" | **superseded** | 19.9% |
| option 7's target, **19.7%** | **superseded** | **31.2%** = spawn prompts 11.4% + immediate results 8.4% + async reports 11.5%; ≈236,000 tok (3.2% of admitted content) of that is pure launch confirmation, the async mechanism's own overhead |

**Conclusions that change.** Finding 4's "the spawn prompt outweighs the report"
is **reversed**: the report outweighs the spawn prompt, 1.75:1. Consequently
option 1 (shorter return contracts) targets the **larger** half of the
delegation cost, not the smaller one, and the closing sentence of "Settled by
the data" no longer holds. Option 7's block is larger than reported, but its
ranking as the single largest addressable block is unchanged.

**Conclusions that do not change.** Finding 1 (prompt sizes, growth per turn,
compaction tails) is computed from the four usage counters and never touched
this classification. Finding 4's "growth per turn did not fall" and "inline
reading has effectively stopped" stand. The 41,321-token baseline, the k=1.687
calibration and Finding 3's compressible union stand — with one gap now visible:
its never-referenced heuristic scans tool results only, so "6,208 of 364,490
Agent tokens" covers the immediate results alone, never the async reports.
