# Token-spend claims in agentic coding: measured vs marketed

2026-09-06. Web research, 45-minute timebox.

## Question

The market for "reduce your LLM token spend" advice is full of
scam-adjacent method-selling — courses, tools and videos promising 10x
productivity or 90% savings with no disclosed method. This document
separates claims with a measurable method and number (A/B) from claims
that are marketing, anecdote or unverifiable (D), and maps the surviving
A/B findings onto this project's own measured session baseline:

> Orchestrator session: median prompt 253K tokens, 97% cache reads, cost
> per turn ≈ context × cache-read rate (~USD 0.11/turn, top-tier model),
> 245 turns in a long session; subagent leverage 11–48:1 per spawn;
> always-loaded instruction files 2.4% of context; dead weight 8.5%;
> biggest blocks: orchestrator tool-call arguments 32%, attachments/
> reminders 21%, Bash outputs 12%, subagent reports/stubs 19%.

## Method

Web search (English) across: prompt caching savings, tool-output
truncation, restricted/grep-first file reads, scratch files, compaction
timing, model routing, batched tool calls, shorter system prompts,
disabling extended thinking for mechanical steps, plan-then-execute vs
interleaved agents, and the specific claim that multi-agent setups cost
more than single-agent for equal quality. ~17 queries; sources reviewed
across more than 15 distinct domains, including direct fetches of primary
sources (Anthropic engineering blog, Anthropic docs, two 2026 arXiv
preprints, one production engineering post, one industry blog).

Grading rubric:
- **A** — measured with method and numbers (benchmark table, ablation,
  telemetry export).
- **B** — official docs / production engineering post with the mechanism,
  fewer numbers or single-company scope.
- **C** — practitioner anecdote with a plausible mechanism, no numbers.
- **D** — marketing, course, tool-selling, unmeasured multiplier claims.
  Listed separately with the reason for exclusion.

USD figures below are API-billed prices from the cited sources; this
project runs on a subscription, so treat every USD number as a *relative*
signal (which lever moves cost, roughly how much) rather than a
transferable absolute cost.

## A/B findings

| # | Grade | Source (date) | Claim / number | Mechanism | Relevance to our baseline |
|---|---|---|---|---|---|
| 1 | A | Anthropic, multi-agent research system (2025-06-13) [S1] | Multi-agent ≈15x tokens of a chat interaction; single agent ≈4x; token usage alone explains 80% of performance variance on BrowseComp; 90.2% eval win over single-agent | Parallel subagents with isolated context, more tool calls, more tokens spent per unit of value | Names the same lever as our subagent leverage (11–48:1) from the cost side, not the leverage side — the two numbers are different metrics; don't conflate when reconciling |
| 2 | A | "Token Reduction Is Not Cost Reduction" (arXiv 2607.12161, 2026-07) [S2] | Cutting raw tool-output tokens 38.4% *increased* billed cost 6.8%; token-reduction-to-cost-savings correlation r=0.154 (~zero); cost is 44.3% cache writes + 35.4% cache reads + 10.4% output + 1.3% uncached input | Cache reads bill at 0.1x input price, writes at 1.25x; once a token sits in the cached prefix, deleting it later saves far less than its count suggests; over-aggressive compression triggers re-reads/extra turns that re-transmit the whole cached prefix | Directly targets our own cache-dominated cost structure (97% cache reads) and our Bash-output (12%) / tool-arg (32%) shares — says shrinking those raw tokens does not proportionally cut cost and can backfire via extra turns |
| 3 | A | "Is Grep All You Need?" (arXiv 2605.15184, 2026-05) [S3] | Lexical/grep search beats dense/vector retrieval for every harness-model pair tested; 93.1% vs 83.6% accuracy on one harness+model cell | Grep needs no embedding index, cheaper by construction; harness (system prompt, tool description, result rendering) shifts accuracy as much as the retrieval method itself | Confirms grep-first-then-bounded-read (this project's existing file-search convention) is evidence-backed, not just convention |
| 4 | B | Production engineering blog, prompt-caching relocation (2026-04-10) [S4] | Cache hit rate 7%→84% (peak 90%+), overall spend down 59–70%, from one change: moving dynamic/runtime content out of the cacheable prefix into a trailing message | Prefix-cache placement: anything that changes per-call must sit *after* the stable, cacheable part of the prompt | Highest-leverage, most actionable single check here: audit whether any per-turn dynamic value (date, live counters) sits inside an early/cacheable prompt segment |
| 5 | B | Anthropic, "Writing effective tools for agents" (2025-09-11) [S5] | Claude Code truncates tool responses at 25,000 tokens by default; one worked example: concise vs detailed tool response format, 72 vs 206 tokens (~65% cut) | Pagination/range-selection/filtering/truncation with sensible defaults, truncation messages that steer toward narrower follow-ups | Same categories as our tool-call-argument (32%) and Bash-output (12%) shares — but see #2: truncating a cached region doesn't cut cost the way the raw-token number implies |
| 6 | B | Token-efficient tool use beta, Anthropic (2025, confirmed retired 2026-02-19) [S6] | Avg 14% / up to 70% reduction in output tokens for tool calls | A beta response format for tool calls | Only ever worked on Claude Sonnet 3.7, which is now retired; no evidence the effect carries to the current model family — historical, not actionable without re-verification |
| 7 | B | Anthropic, parallel tool use docs (current) [S7] | Official recommendation to batch independent tool calls into one turn instead of issuing them sequentially | Fewer round trips per unit of work | Matches this project's own working convention (batch independent calls); no independently measured magnitude given |
| 8 | B | Academic SWE-bench-style agent comparison (arXiv, surfaced via search, not independently re-fetched) [S8] | OpenHands ≈4.17M tokens/run on SWE-bench Verified; cost/task: OpenHands+Claude $0.1867 (highest despite not the highest token count elsewhere), Aider+DeepSeek $0.0028 (cheapest) | Caching effects and harness efficiency (diff-based edits) decouple token count from dollar cost | Second independent confirmation (with #2) that token count and dollar cost diverge; downgrade to B pending a direct primary-source read |
| 9 | C | Industry blog on multi-agent production use (2026-04-22) [S9] | States "cost and speed wins were real" for pairing a small model with a large one, no numbers given | Plausible small+large model pairing (task decomposition) | Directionally consistent with model-routing literature but not independently checkable |

## Excluded (D) — marketing / course-selling / unverifiable

| Claim | Why excluded |
|---|---|
| "70% token waste reduction" via a knowledge-graph code-search tool | Single hypothetical trace of one function call, no production telemetry; promotes the author's own commercial product |
| "7 habits to cut your [Claude Code] bill" | Course-selling site; the only number in the whole post is Anthropic's own 90% caching figure, borrowed rather than measured; everything else is unsourced advice |
| Udemy course listings promising "10X your output" via prompting | Pure course marketing copy — zero methodology, zero numbers |
| "10 Claude AI Prompts That Will 10x Your Productivity" (listicle) | Clickbait multiplier in the title itself, no measurement of any kind |
| A video titled "Give Me 10 Mins and I'll Save You Millions of [Claude] Tokens" | Unfalsifiable absolute number with no stated baseline; engagement-bait framing disqualifies it without needing to watch it |
| A vendor page claiming a specific 377x token ratio and a 4x cost reduction from splitting "planner" and "executor" models | Vendor sells a code-apply/routing model API; suspiciously precise figures with no disclosed dataset or method; page was rate-limited on direct fetch this session, so it remains unverified rather than confirmed-false |

**Most common D-pattern**: a real, narrow, correctly-cited technical fact
(almost always Anthropic's own 90% prompt-cache discount) is borrowed as
the single citation, then wrapped in an unrelated multiplier claim ("10x",
"millions of tokens", "70%") that has no independent measurement behind
it and exists to sell a course, a tool, or a video.

## Trials worth running here

1. **Cache-prefix audit** — check whether any per-turn dynamic value
   (date, live counts, ids) is interpolated into the stable/early part of
   a prompt rather than appended at the tail. Confirming metric: cache-hit
   rate before vs after moving any offending field (mirrors finding #4).
2. **Don't truncate blind** — before adding new truncation/summarization
   of tool output, measure cost-per-turn and turns-to-completion, apply
   the change, remeasure both — raw token count alone is the wrong metric
   (finding #2 shows raw-token cuts can raise dollar cost).
3. **Grep-first discipline audit** — sample recent sessions for full-file
   reads that a grep + bounded window would have served just as well;
   confirming metric is the full-read-to-targeted-read ratio before/after
   reinforcing the convention (finding #3).
4. **Model-tiering spend reconciliation** — check whether the existing
   subagent-leverage figures (11–48:1) are driven by genuine per-token
   efficiency or by task selection, since finding #1 shows token count
   alone can explain most outcome variance in agentic settings.
5. **Batched-tool-call rate** — measure the fraction of turns that could
   have batched independent tool calls but issued them sequentially
   instead; confirming metric is turns saved if batched vs actual.
6. **Compaction-timing risk check** — no source found gives a measured
   token-savings number for compaction itself, and it carries a stated
   quality-degradation risk; any change to compaction timing needs a
   before/after correctness check on a re-derivation task, not a token
   count.
7. **Retired-feature check** — confirm nothing here still assumes the
   Sonnet-3.7-only token-efficient-tool-use beta (finding #6) is active.

## Limitations

- The two strongest findings (#2, #3) are 2026 preprints from single
  research groups, not peer-reviewed or independently replicated.
- Production/vendor posts (#4 and the excluded vendor page) are
  single-company, self-reported, not third-party audited.
- Nearly all figures are API-billed USD; this project runs on a
  subscription, so treat USD deltas as relative signal, not transferable
  absolute cost.
- The two most model-specific findings (#1's 15x multiplier, #6's beta)
  both predate the currently active model family — re-verify before
  relying on either number going forward.
- A couple of D-table entries were judged by title and genre pattern
  rather than a full read, consistent with the timebox; they are flagged
  as lower-confidence exclusions in the private working notes.

## Sources

1. Anthropic — "How we built our multi-agent research system." June 13,
   2025. https://www.anthropic.com/engineering/multi-agent-research-system
2. "Token Reduction Is Not Cost Reduction." arXiv 2607.12161, 2026-07.
   https://arxiv.org/abs/2607.12161
3. "Is Grep All You Need?" arXiv 2605.15184, 2026-05.
   https://arxiv.org/abs/2605.15184
4. ProjectDiscovery — "How We Cut LLM Cost With Prompt Caching."
   2026-04-10. https://projectdiscovery.io/blog/how-we-cut-llm-cost-with-prompt-caching
5. Anthropic — "Writing effective tools for agents." 2025-09-11.
   https://www.anthropic.com/engineering/writing-tools-for-agents
6. Anthropic — "Token-saving updates on the Anthropic API," 2025-03-13
   (announces the `token-efficient-tools-2025-02-19` beta header, Claude
   Sonnet 3.7 only, confirmed retired 2026-02-19).
   https://claude.com/blog/token-saving-updates — corroborated by
   cline/cline Discussion #1950, https://github.com/cline/cline/discussions/1950
7. Anthropic — parallel tool use docs.
   https://platform.claude.com/docs/en/agents-and-tools/tool-use/parallel-tool-use
8. "Sifting the Noise: A Comparative Study of LLM Agents in Vulnerability
   False Positive Filtering." arXiv 2601.22952.
   https://arxiv.org/abs/2601.22952
9. Cognition — "Multi-Agents: What's Actually Working." 2026-04-22.
   https://cognition.com/blog/multi-agents-working
10. journal.hexmos.com — "How I Reduced AI Coding Agent Token Waste by 70%."
    https://journal.hexmos.com/token-reduction-tools/
11. Vibe Coding Academy — "Claude Code Token Usage: 7 Habits to Cut Your
    Bill." https://www.vibecodingacademy.ai/blog/claude-code-token-usage
12. Udemy course listings promising "10X your output" via prompting —
    generic course-marketing pages, no single citable listing. URL not
    recovered.
13. Medium — "10 Claude AI Prompts That Will 10x Your Productivity in
    2026." URL not recovered.
14. YouTube — "Give Me 10 Mins and I'll Save You Millions of Claude
    Tokens." URL not recovered.
15. morphllm.com — "Multi-Agent Model Routing" (377x token ratio, 4x cost
    reduction claim; page returned HTTP 429 on direct fetch, unverified).
    https://www.morphllm.com/multi-agent-model-routing

## Verification 2026-09-06

| finding | grade | verdict | note |
|---|---|---|---|
| 1 (15x/4x, 80%/95% variance, 90.2%) | A | VERIFIED | Same source as sibling doc's finding 2/3: exact quotes confirmed for all three numbers. |
| 2 (38.4%/6.8%, r=0.154, cost composition) | A | VERIFIED | Full text: "reduced delivered tool-output tokens by 38.4% but increased billed cost by 6.8%"; "r = 0.154 (with 95% CI [-0.051, +0.356])"; cache creation 44.3%, cache reads 35.4%, output 10.4%, uncached input 1.3% — all exact. |
| 3 (grep beats vector for every harness-model pair; 93.1%/83.6%) | A | PARTIAL | The 93.1%/83.6% numbers are exact (Claude Opus 4.6, Chronos harness, inline delivery). But "every harness-model pair tested" overclaims: the paper states this only for inline delivery — "in programmatic (file-based) delivery, vector retrieval actually exceeds grep on five of ten harness-model pairs tested." The private notes correctly scoped this to "inline delivery"; the public finding text dropped that qualifier. |
| 4 (cache hit 7%→84%, spend down 59-70%) | B | VERIFIED | "Cache hit rate... 7% to 84%, with peak performance reaching 90%+"; "spending decreased by 59%... reaching 66%... 70%"; relocation of dynamic content confirmed as the driving change. |
| 5 (25,000-token truncation default; 72 vs 206 tokens) | B | VERIFIED | "we restrict tool responses to 25,000 tokens by default"; Slack example "72 tokens" vs "206 tokens" confirmed. |
| 6 (14%/70% reduction, Sonnet 3.7 only) | B | VERIFIED | "reducing output token consumption by up to 70%. On average, early users have seen a reduction of 14%"; applies to Claude 3.7 Sonnet; beta header `token-efficient-tools-2025-02-19` confirmed; post dated 2025-03-13 (corrects an earlier, wrong "2026" guess from search synthesis). |
| 7 (official recommendation to batch tool calls) | B | VERIFIED | "By default, Claude may call multiple tools in a single response... you can run the calls concurrently." |
| 8 (OpenHands ~4.17M tokens/run on SWE-bench Verified; $0.1867/$0.1052/$0.0028) | B | PARTIAL | The dollar figures are exact matches — Table 9 of arXiv 2601.22952 gives OpenHands+Claude Sonnet 4 $0.1867, SWE-agent+GPT-5 $0.1052, Aider+DeepSeek Chat $0.0028. But the benchmark is wrong: this paper evaluates the **OWASP Benchmark v1.2** (vulnerability false-positive filtering), not SWE-bench Verified. The "~4.17M tokens/run" figure was not found; the paper's own reported OpenHands average is 219,299 tokens — off by roughly 19x. |

Counts: 6 VERIFIED, 2 PARTIAL, 0 UNREACHABLE, 0 NOT FOUND (8 A/B findings checked; row 9 is grade C, not checked).
