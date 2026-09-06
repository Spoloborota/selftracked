# Web practices for keeping an orchestrating agent's context small

2026-09-06

## Question

How do practitioners keep the orchestrating (main) session's context small in
agentic coding setups (Claude Code and comparable harnesses), and what do they
actually measure — as opposed to claim? Findings are mapped against this
project's own measured baseline so only checkable, actionable items survive.

## Our measured baseline (context for every finding below)

From `docs/research/2026-09-05-main-loop-context-composition.md` (and its
Correction section) and `docs/research/2026-09-05-delegation-regime-metrics.md`:
median orchestrator prompt 253K tokens; 97% of tokens are cache reads; per-turn
cost ≈ context size × cache-read rate. Context composition at the median turn:
orchestrator's own tool_use arguments 32%, attachments/system reminders 21%,
Bash outputs 12%, async subagent reports 11%, Agent launch stubs 8%, Read
results 6%, user messages 4%, always-loaded instruction files 2.4%.
Delegation-related material is 31% of context; dead weight (duplicate reads,
oversized Bash output, never-referenced results) is only 8.5%; compaction
loses load-bearing detail; sessions that delegated more did not run slower
per turn.

## Method

Web research via search + page fetch, 2026-09-06, timeboxed to 40 minutes.
13 URLs fetched (official Anthropic engineering posts and docs, one
independently-sourced cross-harness comparison, two academic papers, one
peer-reviewed-track ablation paper, two vendor/practitioner blogs, one SDK
reference). Two arXiv PDFs (TokenPilot, Harness Engineering) failed to extract
readable text and are excluded rather than guessed at.

Grading: **A** = measured, numbers + method given (benchmark/ablation/
telemetry). **B** = official vendor documentation or an engineering post from
a team running the mechanism in production, with the mechanism explained.
**C** = practitioner anecdote/blog, plausible mechanism, but no numbers or an
undisclosed method. **D** = marketing or unsupported — listed only in the
excluded section.

## Findings

| # | Claim | Source | Grade | Number | Targets (our category) |
|---|---|---|---|---|---|
| 1 | Subagent returns only its final message; tool calls/results stay inside it | Claude Code Agent SDK docs [S1] | B | worked example: 6,100 tokens read → 420 tokens returned (~93% cut) | async subagent reports (11%), Agent launch stubs (8%) |
| 2 | Subagents run ~4x tokens of a chat call; multi-agent setups ~15x | Anthropic multi-agent research post [S2] | A | 4x / 15x | overall cost, not orchestrator context — subagent spend is additive but orthogonal to orchestrator size |
| 3 | Token usage alone explains most of a multi-agent system's benchmark variance | Anthropic multi-agent research post [S2] | A | 80% of BrowseComp variance; 95% with tool-call count + model choice | validates "spend enough tokens" over clever prompting, cuts against over-tight budgets |
| 4 | Cache read costs a tenth of input price; cache write costs more; specific events fully invalidate the cache | Anthropic prompt-caching docs [S3] | B | read 0.1x (0.025x on Fable-class); write 1.25x/2.0x; tool-definition change invalidates tools+messages cache entirely | directly explains our 97%-cache-read, cost≈context×cache-rate baseline; flags a concrete risk (see below) |
| 5 | Claude Code auto-compacts at ~95% of context capacity; other harnesses use different strategies (threshold-based pruning, or no auto-compaction at all) | badlogic cross-harness gist [S4] | B | Claude Code ~95%; Codex CLI 180k/244k thresholds; OpenCode PRUNE_PROTECT 40k / PRUNE_MINIMUM 20k; Amp: manual-only | compaction loses load-bearing detail — Amp's "split into a new thread instead of compacting" is a live alternative strategy |
| 6 | Relevant information buried mid-context is retrieved far worse than at the edges | "Lost in the Middle" (arXiv 2307.03172) [S5] | A | >30% degradation, middle vs. edge position | risk multiplier on the 32% tool_use-arguments share — that mass sits mid-context on a long-running turn |
| 7 | Treating context compression as an agent-driven tool (not a fixed policy) beats static compression baselines | "Context as a Tool" / SWE-Compressor (arXiv 2512.22087) [S6] | A (partial — ablation table itself unreadable) | 57.6% solved rate on SWE-bench-Verified | supports letting the orchestrator decide what to keep/drop rather than a blanket compaction rule |
| 8 | After compaction, Claude Code re-reads only the 5 most recently touched files and caps re-injected skill bodies at 5,000 tokens/skill, 25,000 total | Claude Code context-window docs [S7] | B | 5 files; 5,000/25,000 token caps; `/autocompact <N>` sets the trigger point | compaction behavior — a concrete lever (`/autocompact`) not currently exercised in our own convention |

## The 5-8 findings worth trying here, each with what would confirm it

1. **Check whether ToolSearch-triggered schema loads spike cache-write cost.**
   Per finding #4, adding a tool's schema mid-session is a tool-definition
   change and the caching docs say that invalidates the tools+messages cache
   entirely, not just incrementally. This session itself loaded WebSearch and
   WebFetch via ToolSearch mid-run. *Confirm by:* pulling this session's own
   token telemetry and checking for a cache-write (not cache-read) spike at
   the ToolSearch call, then checking whether that pattern recurs across
   other sessions in `~/.claude/projects/`. If confirmed, batching all
   expected ToolSearch loads into one call at the top of a task (already our
   documented practice for the Chrome MCP tools) generalizes to every deferred
   tool, not just browser ones.

2. **Try `/autocompact <token-count>` set below the default ~95%, on a
   session that predictably grows past the point where the orchestrator's own
   tool_use arguments (32% of context) start crowding recent work.**
   *Confirm by:* comparing per-turn cost and post-compaction task continuity
   (does the agent still know the current story/task?) against a matched
   session left at the default threshold.

3. **Audit whether our 32% tool_use-arguments share is disproportionately
   sitting mid-context on long turns**, per finding #6's >30% degradation
   risk. *Confirm by:* sampling a few long turns from
   `docs/research/2026-09-05-main-loop-context-composition.md`'s underlying
   data and checking where in the turn the largest tool_use blocks land
   relative to where load-bearing instructions (CLAUDE.md, current story) sit.

4. **Treat subagent-report size as a lever, not a constant.** Finding #1's
   93%-cut worked example and Anthropic's "1,000-2,000 tokens" range (from the
   effective-context-engineering post) suggest well-scoped subagent prompts
   can push the return size down further than our current 11% async-report
   share. *Confirm by:* comparing report token size across fork vs.
   general-purpose subagent calls in recent transcripts — forks inherit full
   context and may return larger reports for the same task.

5. **Consider session-splitting (Amp's strategy, finding #5) over compaction
   for genuinely unrelated work**, since our own data shows compaction loses
   load-bearing detail. This project's existing convention — end-of-session
   bookkeeping commit, fresh `selftracked prime` next session — already is
   this strategy at the epic/story boundary; the open question is whether it
   should also apply *within* a session when switching to an unrelated
   sub-problem, rather than letting the orchestrator run to auto-compact.
   *Confirm by:* comparing outcomes (rework rate, missed prior decisions)
   between sessions that hit auto-compact mid-task vs. sessions that ran
   `/clear` at a natural task boundary.

6. **Don't chase the vendor "compression tool" claims from the practitioner
   round-up** (rtk, Caveman, Headroom — all graded D, self-reported, narrow
   scope, or cherry-picked scenarios). The one entry with an actual disclosed
   method (Ponytail, 5 tasks × 3 models) only moved token count 16% — its real
   win was cost and speed via shorter *generated* code, a different axis than
   orchestrator context economy. Not worth adopting on the evidence available.

## Excluded (D-graded or unsupported)

- **rtk** — claims 60-90% token savings, but only covers Bash tool output;
  Read/Grep bypass it entirely, and the general claim oversells a narrow
  mechanism.
- **Caveman** — ~65% reduction claim across 4 products; author who surfaced it
  explicitly calls the evidence "thin" (GitHub stars/HN placement, not
  benchmarks).
- **Headroom** — "87.6% fewer input tokens" is a vendor case study on a single
  cherry-picked log-heavy scenario, not a general result.
- **Faros.ai blog numbers** (subagent 4x/200-500% overhead, "clearing cuts
  30-50%", "poor scoping burns 50k-300k tokens") — specific-sounding but no
  disclosed measurement method; kept only as directional confirmation of
  Anthropic's own 4x/15x figures, not as independent evidence.
- **Cognition's "Don't Build Multi-Agents"** — real mechanism (shared-trace
  failure, decision fragmentation) but zero numbers; excluded from the
  findings table, kept as background because our own delegation rule
  ("fan out reads, single-threaded writes") is the specific exception
  Cognition's own follow-up post reportedly endorses (not independently
  verified here — the follow-up wasn't fetched within the timebox).

## Limitations

- Two arXiv papers with promising titles (TokenPilot; Harness Engineering for
  Agentic AI Coding Tools) failed PDF text extraction entirely and contribute
  nothing here — not a negative result, just unread.
- The "Context as a Tool" paper's headline number (57.6% on SWE-bench-Verified)
  is real, but its actual ablation table comparing truncation/summarization/
  masking/scratchpad approaches could not be extracted, so finding #7 rests on
  the paper's own comparison-to-baselines claim, not a verified table.
- Several numbers (Anthropic's 90.2% research-eval improvement, "up to 90%
  research time cut") come from Anthropic's own internal, non-public
  benchmarks — real and disclosed with mechanism, but not independently
  reproducible, hence graded A on method-transparency rather than on
  external replication.
- No source measured an orchestrator's context *composition* (percentages by
  category) the way our own baseline does — the comparison in this document is
  necessarily one of mechanism and order-of-magnitude, not category-for-
  category numbers.
- This is a single 40-minute pass; several adjacent papers surfaced by search
  (SWE-EVO, AgentSwing, ACE) were not opened because their scope looked
  off-topic (capability benchmarking or self-improving playbooks, not
  orchestrator context economy) — noted in the private working notes in case
  that judgment needs revisiting.

## Sources

1. Claude Code Agent SDK — Subagents docs. Anthropic/Claude Code team, n.d.
   https://code.claude.com/docs/en/agent-sdk/subagents
2. Anthropic — "How we built our multi-agent research system." Hadfield,
   Zhang, Lien, Scholz, Fox, Ford. June 13, 2025.
   https://www.anthropic.com/engineering/multi-agent-research-system
3. Anthropic — "Prompt caching" docs. n.d.
   https://platform.claude.com/docs/en/build-with-claude/prompt-caching
4. badlogic — "Context Compaction Research: Claude Code, Codex CLI, OpenCode,
   Amp." Dec 2, 2025.
   https://gist.github.com/badlogic/cd2ef65b0697c4dbe2d13fbecb0a0a5f
5. Liu, Lin, Hewitt, Paranjape, Bevilacqua, Petroni, Liang — "Lost in the
   Middle: How Language Models Use Long Contexts." TACL 2023 (arXiv
   2307.03172). https://arxiv.org/abs/2307.03172
6. Liu, Yang, Jiang, Li, Guo, Liu, Dai — "Context as a Tool: Context
   Management for Long-Horizon SWE-Agents" (SWE-Compressor). Dec 2025
   (arXiv 2512.22087). https://arxiv.org/abs/2512.22087
7. Claude Code — "Explore the context window" docs. n.d.
   https://code.claude.com/docs/en/context-window
8. Faros.ai — "How to monitor Claude Code token usage." Naomi Lurie.
   June 25, 2026. https://www.faros.ai/blog/claude-code-token-usage
9. Tom Ron — "Token Saving & Compression: A Practitioner's Review." July 6,
   2026.
   https://tomron.net/2026/07/06/token-saving-compression-a-practitioners-review/
10. Cognition — "Don't Build Multi-Agents." Walden Yan. June 12, 2025.
    https://cognition.com/blog/dont-build-multi-agents

## Verification 2026-09-06

| finding | grade | verdict | note |
|---|---|---|---|
| 1 (subagent returns only final message; 6,100→420 tokens) | B | PARTIAL | The cited source (S1, agent-sdk/subagents docs) confirms the mechanism verbatim ("only its final message returns to the parent") but does not contain the 6,100/420-token worked example. That example lives on S7 (context-window docs), fetched under finding 8: "The subagent read 6,100 tokens of files. You got a 420-token result." Citation should point to S7 for the number. |
| 2 (4x/15x tokens) | A | VERIFIED | "agents typically use about 4× more tokens than chat interactions, and multi-agent systems use about 15× more tokens than chats." |
| 3 (80%/95% variance) | A | VERIFIED | "token usage by itself explains 80% of the variance... together account for 95%." |
| 4 (cache read/write multipliers, tool-def invalidation) | B | VERIFIED | "Cache read tokens are 0.1 times the base input tokens price" (0.025x Fable-class); "5-minute cache write tokens are 1.25 times... 1-hour... 2 times"; "Modifying tool definitions... invalidates the entire cache." |
| 5 (compaction thresholds/values) | B | VERIFIED | Raw gist text confirms Claude Code ~95%, Codex 180k/244k, OpenCode "Protects last 40k tokens... (PRUNE_PROTECT)" / "Prunes tool outputs... if >20k tokens prunable (PRUNE_MINIMUM)", Amp "No automatic compaction." |
| 6 (>30% degradation, Lost in Middle) | A | PARTIAL | Abstract gives no percentage. Full HTML text gives a different, smaller figure: GPT-3.5-Turbo drops from 75.8% (start) to 53.8% (middle) — a ~22-point decline — and "can drop by more than 20%" elsewhere. The specific ">30%" figure was not found at the source. |
| 7 (SWE-Compressor 57.6%) | A (partial) | VERIFIED | "SWE-Compressor reaches a 57.6% solved rate and significantly outperforms ReAct-based agents and static compression baselines." |
| 8 (5 files, 5,000/25,000 token caps, /autocompact) | B | VERIFIED | "Claude Code re-reads up to five, most recently modified first"; "capped at 5,000 tokens per skill and 25,000 tokens total"; `/autocompact 500k` example confirmed; and this page (not S1) holds the 6,100→420-token worked example. |

Counts: 6 VERIFIED, 2 PARTIAL, 0 UNREACHABLE, 0 NOT FOUND (8 A/B findings checked).
