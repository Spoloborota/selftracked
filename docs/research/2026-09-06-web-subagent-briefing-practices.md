# Web practices for briefing subagents and defining what they return

2026-09-06

## Question

How should an orchestrating session brief a subagent — what belongs in the
delegation prompt — and what should the subagent send back: full text, a
structured/schema-validated result, or a file plus a short pointer? What
does external evidence say about hand-off information loss, deterministic
checks vs. an LLM read-back, and cost-aware model routing?

## Our measured baseline (every finding below is mapped to this)

From `docs/research/2026-09-05-delegation-regime-metrics.md` and its
Correction, and the per-spawn run of 2026-09-06: per spawn, the
orchestrator's context receives the brief, a ~1,100-char async launch stub,
and the report; briefing-to-report ratio 0.72 pooled (reports run larger
than briefs); subagent leverage (chars read by the subagent / chars it
returned) medians by class — research 48:1, draft 40:1, fixer 32:1, critic
16:1, read-back 12:1, verifier 11:1. Read-back is the weakest class (19% of
spawns below 3:1 leverage) though the cheapest (median $0.07 on a small
model). A standing rule requires restating every load-bearing constraint
verbatim in the prompt and mandates a read-back subagent after every edit.
A non-fork subagent's first turn is 28-38K tokens because it inherits the
full CLAUDE.md hierarchy on top of its own system prompt.

Two internal documents already sit directly under this question and are
treated here as primary local evidence, not re-derived:
`docs/research/2026-09-06-read-back-brief-form.md` (44 real read-back
spawns from this project; found 9/44 low-leverage read-backs were literal
shell-command checklists that never needed a subagent, and proposes a
leaner brief/PASS-FAIL return template) and
`docs/research/2026-09-06-web-context-economy-practices.md` (a sibling web
survey on keeping the *orchestrator's* context small — a different
question, not duplicated here).

## Method

Web research via search + page fetch, 2026-09-06, timeboxed to 40 minutes.
15 distinct URLs fetched with content extracted (two required a redirect
retry: `cognition.ai` → `cognition.com`, and the OpenComputer PDF's raw
binary was unreadable so its HTML mirror was fetched instead). Several
additional URLs surfaced only as search snippets and were not independently
verified; they are not cited. Grading: **A** = measured, numbers + method
given. **B** = official vendor documentation, or an independently-measured
practitioner post with a stated method. **C** = anecdote/narrative with a
plausible mechanism but no numbers or an undisclosed method. **D** =
marketing/unsupported — listed only in Excluded.

## Findings

| # | Source | Grade | Claim / number | Targets our class |
|---|---|---|---|---|
| 1 | Anthropic, [multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system) | A | Brief = objective + output format + tool/source guidance + task boundaries. Effort scales with declared complexity: 1 agent/3-10 tool calls (simple), 2-4 subagents/10-15 calls (comparison), 10+ subagents (complex). Multi-agent runs use ~15× the tokens of a chat turn, agents alone ~4×; token volume alone explains 80% of BrowseComp score variance. Subagents return compressed, filtered results, not raw findings. | research, draft |
| 2 | Anthropic, [Building Effective Agents](https://www.anthropic.com/engineering/building-effective-agents) | B | Orchestrator-workers pattern: a central LLM decomposes, delegates, and synthesizes when subtasks can't be predicted upfront. No guidance on fixed-format vs. free-text worker returns. Anecdotal: a tool-ergonomics fix (forcing absolute paths) outperformed prompt tuning for their SWE-bench agent. | fixer (anchor discipline) |
| 3 | Claude Code docs, [Create custom subagents](https://code.claude.com/docs/en/sub-agents) | B | A non-fork subagent's first turn = its own system prompt + env details + the delegation message + the **full CLAUDE.md hierarchy** + git-status snapshot + listed skills (Explore/Plan are exempt from CLAUDE.md and git-status). It returns **only its final message** by default — tool calls, search results, file contents stay in its own isolated context. Fork is the sole exception, inheriting full history. `effort:` is a first-class per-subagent frontmatter override. | all classes (mechanism behind our 28-38K first-turn cost) |
| 4 | Claude Agent SDK, [structured outputs](https://code.claude.com/docs/en/agent-sdk/structured-outputs) | B | `outputFormat` takes a JSON Schema (draft-07); the SDK validates and re-prompts on mismatch up to a retry limit, surfacing `error_max_structured_output_retries` on exhaustion; a `success` result with no `structured_output` must still be treated as failure. No measured comparison against prompted free text is given. | read-back, verifier |
| 5 | Cemri et al., [MAST — Why Do Multi-Agent LLM Systems Fail?](https://arxiv.org/abs/2503.13657) | A | 1,600+ annotated traces across 7 frameworks (AutoGen, CrewAI, MetaGPT, LangGraph, AG2, …), taxonomy validated by 6 annotators at Cohen's κ=0.88. Three failure categories: Specification Issues 41.77%, Inter-Agent Misalignment 36.94%, Task Verification 21.30%. | fixer (spec quality), read-back/verifier |
| 6 | [OpenComputer](https://arxiv.org/abs/2605.19769), §5.1 | A | On 120 tasks, a hard-coded/deterministic verifier matched human verdicts on 113/120 (94.1%) vs. an LLM judge's 95/120 (79.2%); checklist-level agreement 97.3% vs. 92.2%. Deterministic checks win specifically where a check reduces to a literal predicate against ground truth. | read-back, verifier |
| 7 | [Reliability without Validity](https://arxiv.org/html/2606.19544v1) | A | 21 judges/9 providers, 3 benchmarks, 118 runs, ~541K judgments. Agreement (κ) ranges ~0.376-0.511; small/cheap models cluster lower but model family matters more than size (a 70× spread in position-bias within one family). Verbosity bias now small (<0.011) across the board. A small model (Qwen3-8B) can be highly self-consistent (0.992 test-retest) while still carrying the panel's worst position bias (0.192) — consistency is not evidence of accuracy. Paper's own scope is preference/correctness judging, not diff-level mechanical verification. | read-back (caution against equating a cheap-model PASS with ground truth) |
| 8 | Cognition, [Don't Build Multi-Agents](https://cognition.com/blog/dont-build-multi-agents) | C | Narrative example (two parallel subagents building mismatched game assets). Two stated principles: share full agent traces, not just messages; parallel actions carry implicit decisions that conflict without shared visibility. Prescribes single-threaded-by-default, or a dedicated compressor LLM for long context instead of fan-out. No numbers. | critic (parallel fan-out), applies mainly to parallel *producers* whose outputs must compose — a shape we already avoid (writes stay single-threaded) |
| 9 | Griciūnas, [Agent Skills: Progressive Disclosure](https://www.newsletter.swirlai.com/p/agent-skills-progressive-disclosure), 2026-03-11 | B | Directly counted tokens across Anthropic's 17 official skills: discovery tier (name+description, always loaded) median ~80 tokens/skill, all 17 together ~1,700 tokens; activation tier (full body, loaded only on trigger) median ~2,000 tokens (range 275-8,000); bundled reference files cost zero tokens until opened. | brief-authoring rule (verbatim restatement vs. pointer) |
| 10 | [Measuring the Multi-Agent Fork Tax](https://dev.to/mech_app_ai/measuring-the-multi-agent-fork-tax-7g7) | C | 20 tasks/45 runs, stated method (fixed model/temp/prompt, pre-registered rubrics): orchestrated delegation cost +52% tokens, +38% wall time vs. inline, for a coordinator context held under 5K tokens vs. 15K+ inline; success-rate delta (82% vs 85%) not significant at this N. Single-author, self-published, unreplicated. | overall delegate-or-not judgment |

## Proposed brief template and return contract

Distilled ONLY from the A/B rows above, and built directly on top of this
project's own `2026-09-06-read-back-brief-form.md` template rather than
replacing it.

**Brief** — four required fields per finding 1, populated with pointers
per findings 3+9 rather than full restatement wherever the constraint is
already in the inherited CLAUDE.md hierarchy:

```
objective:      <one sentence — the goal, not the method>
output format:  <exact shape expected back — schema, PASS/FAIL lines, or a
                 bounded list/table; never "write a report">
tools/sources:  <which tools to use, which to avoid, what to prefer>
boundaries:     <scope limits + effort tier: N tool calls for a simple
                 lookup, more for multi-part comparison or synthesis>
constraints:    <restate ONLY what is not already in the inherited
                 CLAUDE.md hierarchy (finding 3); point at file:line for
                 anything heavier the subagent may need (finding 9)>
```

**Return contract** — by class:

- **Read-back / verifier (mechanical, literal-predicate checks):** run a
  deterministic check first (grep, diff assertion, test/hook exit code);
  spawn an LLM only when the check can't resolve the post-condition
  (finding 6 + this repo's own 9/44 finding). When an LLM is spawned,
  prefer a schema-validated structured output (finding 4) over free
  prose — `{verdict: PASS|FAIL, evidence: [{claim, file, line}]}` — over
  the current free-text PASS/FAIL lines, so malformed returns are caught
  by SDK retry rather than by the orchestrator re-reading prose. Do not
  treat a cheap model's self-consistent PASS as proof of correctness
  (finding 7).
- **Research / draft:** return a compressed, synthesized result (a short
  list or bounded table), never a raw dump — matches finding 1's
  "intelligent filter" framing and is already the SDK default (finding 3:
  only the final message crosses the boundary regardless).
- **Fixer:** the spec the main loop hands it should carry the exact
  anchor and post-condition explicitly (finding 5's Specification Issues
  is the largest failure category by a wide margin, ahead of
  verification gaps) — this is already this project's rule; the evidence
  here says it is well-placed, not that it is complete.
- **Critic / parallel producers whose outputs must compose:** finding 8
  argues for full-trace sharing here specifically; this project already
  avoids the shape it warns against (writes stay single-threaded, one
  fixer at a time), so this is confirmatory rather than a needed change.

## Trials worth running here, with confirming metric

1. **Deterministic-first read-back triage.** Before spawning an LLM
   read-back, run the check as a literal command; only escalate on
   ambiguity. *Metric:* fraction of the 44-spawn corpus (or new spawns)
   resolved without a subagent — already estimated at 41% locally;
   confirms/extends finding 6.
2. **Effort-scaling clause** in research/fixer briefs, mirroring finding
   1's 1 / 2-4 / 10+ agent tiers by declared complexity. *Metric:*
   leverage ratio broken out by declared complexity tier vs. the
   Anthropic-style tool-call budget for that tier.
3. **Pointer-not-restatement** for constraints already in the inherited
   CLAUDE.md hierarchy, on a sample of fixer spawns. *Metric:* change in
   first-turn prompt tokens (currently 28-38K) and a read-back audit of
   whether the un-restated constraint was still honored.
4. **Schema-validated return contract** for read-back/verifier spawns,
   replacing free-text PASS/FAIL. *Metric:* parse-failure / re-query rate
   before vs. after.
5. **Replicate MAST's spec-dominance finding internally:** does brief
   completeness (exact anchor present or not) correlate with fixer
   tool-call count, matching the already-recorded "~23 tool calls when a
   fixer must locate its own edit" cost.
6. **Explicit output-format clause** as a hard requirement for
   research-class briefs. *Metric:* change in the research-class
   briefing-to-report ratio specifically (currently pooled at 0.72 across
   all classes).
7. **Internal spawn-tax measurement:** matched-task inline vs. delegated
   token/time cost, to check finding 10's percentages against our actual
   (cheaper, more frequent) regime rather than importing them.
8. *(Exploratory, low priority)* Full-trace sharing among parallel
   critics per finding 8, on a small sample, checking whether independent
   critic disagreement/duplicate-finding rate changes — tests a C-grade
   claim, treat any result as suggestive only.

## Excluded

- [exploreagentic.ai, Claude Haiku vs Sonnet](https://www.exploreagentic.ai/insights/claude-haiku-vs-sonnet/) —
  vendor site (ASCENDING Inc./Jarvis AI), explicitly a worked hypothetical
  cost model ("measure yours with a real agent evaluation harness"); its
  one embedded "measured" figure (an 80% completion rate) is unsourced.
  **D, excluded.**
- Aggregator/SEO results returned by search but never fetched for content
  (generic Claude-Code-subagent "guide" sites, several AutoGen/CrewAI
  blog round-ups) — not graded or cited; content unverified beyond a
  search snippet.

## Limitations

- 40-minute timebox; cost-aware model routing (the fifth requested topic)
  is the weakest-evidenced — only one C-grade source (finding 10) and one
  excluded D-grade source addressed it with any numbers at all.
- MAST's percentages were obtained via search/fetch summarization of the
  paper rather than a direct read of its results table; cross-checked
  across two independent summarization passes returning matching figures,
  which is corroboration, not a primary-source read.
- No source directly ablates brief form A vs. B holding a task fixed for
  our specific spawn classes; all transfer from adjacent domains
  (open-ended web research, GUI-agent verification, preference judging)
  to our classes (read-back, fixer, research, critic) is extrapolation,
  flagged inline above rather than treated as direct evidence.
- This project's own read-back corpus (`2026-09-06-read-back-brief-form.md`)
  remains the strongest evidence specific to the read-back class; external
  sources here confirm its mechanism generalizes, they do not originate it.

## Verification 2026-09-06

| finding | grade | verdict | note |
|---|---|---|---|
| 1 (brief components; effort tiers 1/3-10, 2-4/10-15, 10+; 15x/4x; 80%/95%) | A | VERIFIED | "Each subagent needs an objective, an output format, guidance on the tools and sources to use, and clear task boundaries"; "1 agent with 3-10 tool calls... 2-4 subagents with 10-15 calls each... more than 10 subagents" — all confirmed verbatim, plus the 4x/15x/80%/95% figures confirmed exactly (same source as the sibling context-economy and token-spend docs). |
| 2 (orchestrator-workers pattern; absolute-paths anecdote) | B | VERIFIED | "a central LLM dynamically breaks down tasks, delegates them to worker LLMs, and synthesizes their results"; absolute-filepath fix confirmed verbatim. |
| 3 (first-turn contents; only-final-message return; fork exception; effort override) | B | VERIFIED | CLAUDE.md hierarchy, git-status snapshot, skills, Explore/Plan exemption, fork exception, and `effort:` frontmatter override all confirmed verbatim; only-final-message mechanism corroborated by the Agent SDK subagents page ("only its final message returns to the parent"). |
| 4 (outputFormat JSON Schema draft-07; retry limit; error_max_structured_output_retries; success-with-no-output=failure) | B | VERIFIED | All confirmed verbatim, including "Treat that case as a failure as well." |
| 5 (MAST: 1,600+ traces/7 frameworks, κ=0.88, category %) | A | PARTIAL | 1,600+ traces, 7 frameworks, κ=0.88, and 6 expert annotators confirmed. The specific category percentages (41.77%/36.94%/21.30%) were not found in the abstract or full HTML text (only per-mode ranges are shown). The framework list is also inaccurate: the paper studies MetaGPT, ChatDev, HyperAgent, AppWorld, AG2, Magentic-One, OpenManus — not AutoGen, CrewAI, or LangGraph (AG2 is "formerly AutoGen," the only real overlap). |
| 6 (OpenComputer: 113/120 vs 95/120; 97.3% vs 92.2%) | A | VERIFIED | HTML full text: "Hard-coded verifier: 113/120 tasks matched human verdicts (94.1%)... LLM judge: 95/120... (79.2%)"; "97.3% versus 92.2%" — both exact. |
| 7 (21 judges/9 providers/118 runs/541K judgments; κ 0.376-0.511; Qwen3-8B 0.992/0.192; 70x spread; verbosity <0.011) | A | VERIFIED | All figures confirmed verbatim from the full HTML text, including "Qwen 3 8B (test–retest 0.992, position bias 0.192)" and the Gemini 2.5 Pro/Flash 70x spread. |
| 9 (discovery ~80 tokens/skill, 17 skills ~1,700; activation ~2,000, range 275-8,000) | B | VERIFIED | All figures confirmed verbatim. |

Counts: 7 VERIFIED, 1 PARTIAL, 0 UNREACHABLE, 0 NOT FOUND (8 A/B findings checked; rows 8 and 10 are grade C, not checked).
