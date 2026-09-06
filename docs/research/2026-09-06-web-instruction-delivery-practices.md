# Research: how teams deliver working rules to coding agents, and what is measured about compliance and cost

Date: 2026-09-06. Web research, read-only on this repository. No database
mutation, no tracker write verb run to produce this document.

## Question

How do teams deliver working rules to coding agents so the rules are
actually followed (instruction files, hooks, skills, just-in-time
injection), and what is actually measured — as opposed to assumed — about
compliance and cost? This maps against this project's own measured
baseline (`docs/research/2026-09-05-working-contract-delivery.md`) and the
delivery mechanism ratified in
`openspec/changes/the-hook-prints-the-contract-sections/proposal.md`: a
SessionStart hook prints two contract sections (~1,200 tokens, byte/4
approximation) on every firing (~6.9 firings/session observed), with no
read gate added.

## Method

Web search and fetch, 40-minute timebox. 12 direct fetches attempted (2
returned HTTP errors and were excluded), plus 2 broad searches used only as
lead-generation, never cited as evidence on their own — several of the
search tool's own auto-synthesized claims were directly contradicted by the
primary documents once fetched (see Limitations), which is the reason this
research treats fetched primary text as the evidence and search summaries
as leads only. Every finding below is graded A (measured, with method and
numbers), B (official documentation or a production engineering post
naming a mechanism), C (anecdote naming a mechanism, no controlled
method), or D (marketing or unsupported — excluded, listed at the end).

## Findings

| # | Claim | Source | Grade | Number / mechanism |
|---|---|---|---|---|
| 1 | Presence of a CLAUDE.md-class file matters far more than its internal structure | McMillan, *Instruction Adherence in Coding Agent Configuration Files* (arXiv 2605.10039, 2026) [S1] | A | 1,650 Claude Code CLI sessions, 16,050 function-level observations, 2 TypeScript codebases, 3 models, 5 tasks. File length (25–500 lines), instruction position, file architecture and cross-file contradiction: no detectable effect after correction (Bayes factors 0.05–0.10 favor the null). No file present → rules followed 0/524 times; file present → 67.7% (figure as reported by an independent review of the paper, cross-corroborated in two independent secondary mentions; not restated verbatim in the abstract itself — see Limitations). |
| 2 | Compliance decays within a single session as it lengthens | Same paper [S1] | A | Each additional generated function correlates with ≈5.6% lower compliance odds (OR = 0.944), non-monotonic. Task type varies compliance systematically (new code vs. editing existing code cited elsewhere as 71.3% vs 45.1%, same caveat as above). |
| 3 | Long-context models retrieve worse from the middle of a long context than from the start or end | Liu et al., *Lost in the Middle* (arXiv 2307.03172 / TACL, MIT Press) [S2] | A | Multi-document QA and key-value retrieval tasks across GPT-3.5, Claude (a model that predates current Claude versions), Llama-2-30B-instruct, LongChat-13B. U-shaped accuracy curve as document count rises; more context can net-hurt accuracy (GPT-3.5 with documents sometimes scored below GPT-3.5 with none). No specific percentage-point figure was verified at the source in the time available — reported here as a shape, not a number. |
| 4 | CLAUDE.md/rules content is advisory; hooks are the only deterministic enforcement layer | code.claude.com/docs/en/memory and /best-practices (official) [S3][S4] | B | "Settings rules are enforced by the client regardless of what Claude decides to do. CLAUDE.md instructions shape Claude's behavior but are not a hard enforcement layer." "If the instruction is something that must run at a specific point... write it as a hook instead." Named anti-pattern: "The over-specified CLAUDE.md... Claude ignores half of it because important rules get lost in the noise." |
| 5 | SessionStart plain stdout is a documented, current, unconditional context-injection mechanism | code.claude.com/docs/en/hooks (official) [S5] | B | "SessionStart... Claude Code adds plain-text stdout as context that Claude can see and act on" — one of four named exceptions to the normal (invisible) stdout rule. Fires on session begin, resume, and after compaction (lifecycle diagram places it after PostCompact). No documented byte/character limit found in either the hooks reference or the hooks guide. |
| 6 | Only the CLAUDE.md family gets automatic re-injection after `/compact`; other referenced files do not | code.claude.com/docs/en/memory (official) [S3] | B | "Project-root CLAUDE.md survives compaction: after `/compact`, Claude re-reads it from disk and re-injects it into the session." This re-read is specific to CLAUDE.md/nested-CLAUDE.md/path-scoped rules — a plain generated file referenced by name only (not `@`-imported) gets none of it. |
| 7 | `@path` imports do not reduce the token cost of "include everything" | code.claude.com/docs/en/memory (official) [S3] | B | "Imported files are expanded and loaded into context at launch... Splitting into `@path` imports helps organization but doesn't reduce context, since imported files load at launch." Max import depth: 4 hops. |
| 8 | A PreToolUse `deny` cannot be bypassed by changing permission mode | code.claude.com/docs/en/hooks-guide (official) [S6] | B | "PreToolUse hooks fire before any permission-mode check, in every permission mode, including dontAsk. A hook that returns permissionDecision: 'deny' blocks the tool even in bypassPermissions mode... This lets you enforce policy that users can't bypass by changing their permission mode." |
| 9 | Skills load in three stages; the description field is the sole discovery trigger | Anthropic engineering post ("Agent Skills") + platform.claude.com skill-authoring docs (official) [S7][S8] | B | Stage 1: name+description for every skill, always loaded (small, per-skill). Stage 2: full SKILL.md body, loaded only if Claude judges the description relevant to the current task. Stage 3: referenced files, loaded only if opened. Description max 1,024 characters, must be third-person and name both what and when; "Claude uses it to choose the right Skill from potentially 100+ available Skills." Worked example: identical instructional content measured at ~50 tokens (concise) vs ~150 tokens (verbose, explains what Claude already knows) — a 3× overhead from over-explaining. |
| 10 | A practitioner trial found hooks were the only enforcement mechanism that worked, out of three tried | dev.to (single-author case study) [S9] | C | Detailed 200-line CLAUDE.md: "read but not followed." A 258-file knowledge base: "write-only; never retrieved." Hooks/code enforcement: the only one that worked. Author's framing: "Rules in prompts are requests. Hooks in code are laws." No controlled method — one project's outcome, offered as corroboration of the official-docs framing (row 4), not as independent proof. |

## What supports or contradicts the ruled hook design

**Supports it:**
- The hook design's core bet — that a static prose file, even a short one,
  cannot be relied on to reach the agent at the moment it matters, and that
  a hook is needed for anything that must fire "with zero exceptions" — is
  the official documentation's own repeated, explicit position (rows 4, 6),
  not just this project's local finding.
- The compaction-specific gap (row 6) is new evidence beyond what the
  2026-09-05 baseline established: it isn't just that SessionStart fires
  after compaction, it's that the file class our contract belongs to (a
  generated file referenced by name, not a CLAUDE.md and not `@`-imported)
  gets **no** free re-injection that CLAUDE.md itself gets. A do-nothing
  design would go fully silent after every compaction specifically for this
  file, which is a stronger argument for the chosen firing schedule than
  "it happens to fire 6.9 times" alone.
- Choosing to print a small, fixed two-section excerpt rather than the
  whole 3,200-word contract is consistent with row 7 (imports don't reduce
  cost — so the "print everything" alternative really would cost what the
  baseline estimated, ~5,200 tokens/session, with no cheaper equivalent
  available) and with the general "concise, don't over-explain" push in
  rows 4 and 9.
- The rejected pre-command-gate option is, per row 8, mechanically even
  stronger than the baseline document characterized it (not just "possible"
  but specifically unbypassable by permission-mode changes) — worth noting
  if this decision is ever revisited, though nothing here argues the owner
  should revisit it now.

**Complicates the design's implicit assumption:**
- The options table in the 2026-09-05 baseline assumed *larger printed
  section → prevents proportionally more of the 7 clean syntax errors*.
  Row 1's controlled result cuts against extrapolating that: in the one
  study that actually varied a file's internal structure and size (McMillan,
  25–500 lines), **none of it moved compliance** — only the file's
  presence/absence did. That study measured a different thing (restructuring
  an always-loaded static file) than what this project's hook does
  (injecting a small excerpt at specific lifecycle moments), so it doesn't
  directly contradict the design, but it removes one form of support for
  "make the printed section bigger if you want more coverage" — the
  stronger lever, per this literature, is *whether the content reaches
  context at all at the relevant moment*, which the hook already targets
  directly, not the byte count of what's printed.
- Row 2's within-session decay (compliance odds drop as a session
  lengthens) matches this project's own S2 observation (17/17 write verbs
  before any contract touch, at ~89% into the session) almost exactly in
  shape. It also means a single SessionStart firing's effect should be
  expected to fade as a long write-heavy session progresses — an argument
  for treating the ~6.9 firings/session (which include mid-session
  resumes) as doing real work, not just paying redundant cost, and for
  watching specifically whether errors still cluster late in long sessions
  even after the hook ships (see Trials, #4).
- An earlier web-search synthesis (not a primary fetch) claimed SessionStart
  hooks "no longer display user-visible messages" as of a specific recent
  version, and claimed an 8,000-byte/10,000-character cap on hook output.
  Neither claim was found in two directly-fetched official references (row
  5 and the hooks guide). Both are treated as unconfirmed rather than as
  findings — see Limitations.

## Trials worth running here, with confirming metrics

1. **Re-run the 2026-09-05 delivery-table method** on the next batch of
   sessions after the `contract` verb and hook ship. Confirming metric: the
   count of guessed-syntax errors per session (baseline: 7 errors across
   7 sessions) should drop for the two sections' content specifically; the
   2 documented documentation-gap errors should persist unchanged (a
   negative control — if those also disappear, something other than the
   hook is responsible).
2. **Verify the hook actually fires the printed text on resume and
   post-compaction in practice**, not just at cold start. Confirming
   metric: fraction of observed SessionStart firings (of all triggers:
   start/resume/compaction) where the two sections are present in the
   transcript — target ~100%, per row 5's documented firing schedule.
3. **Check for late-session error clustering after the hook ships**, given
   row 2's within-session decay finding and this project's own S2 case.
   Confirming metric: of any tracker syntax errors that still occur,
   whether they happen disproportionately late in long write-verb runs
   (as S2's did) — if so, that specifically argues for the
   previously-declined pre-command gate as a complement, not a redo of the
   hook.
4. **Tighten the companion skill's description field** per row 9's
   discovery guidance (third person, explicit "when to use," concrete
   trigger terms) and re-measure its invocation rate against the 2/7-session
   baseline — independent of and cheaper than the PROMPT.md hook fix, same
   family of problem (a mechanism that only helps if it actually triggers).
5. **Measure actual tokens added per firing** via the harness's own
   context-inspection tooling, against the ~1,200-token byte/4
   approximation used in the ratified proposal — row 5 found no documented
   hard cap on hook output size in either official reference, so nothing
   blocks the design, but the cost estimate itself was flagged in the
   proposal as approximate and worth checking against a real tokenizer
   once measurable.
6. **Confirm no output-size ceiling is silently truncating the printed
   sections** in practice (contradicting the "no documented limit" finding
   in row 5) — a one-time check reading the actual hook stdout in a live
   session end-to-end, given that an unconfirmed third-party claim of an
   8,000-byte cap surfaced during this research and was not resolved
   either way against real behavior, only against documentation.

## Excluded

- A blog's citation of "Jaroslawicz et al. (2025)" for a "linear decay"
  compliance-vs-instruction-count claim — could not be located or verified
  independently.
- A "40% to 3%" mistake-rate headline from a different blog post — not
  fetched; unspecified method and suspiciously round numbers gave it the
  shape of a marketing claim under this timebox.
- A third-party summary claiming SessionStart hooks stopped showing
  plain-text messages as of a specific recent version — contradicted by a
  direct fetch of the current official hooks reference.
- A third-party summary claiming an 8,000-byte / 10,000-character cap on
  hook `additionalContext` output — not found in either official reference
  page fetched directly; not asserted as false, just unconfirmed.
- Two URLs that returned HTTP 403 and 404 and were never actually read.

## Limitations

- The exact "0/524 → 67.7%" and "71.3% vs 45.1%" figures for the McMillan
  study (row 1–2) were read from an independent literature review of that
  paper, not transcribed directly from the paper's own abstract or tables
  in the time available; they're corroborated by two independent secondary
  mentions of the same numbers, but should be treated as reported-through-
  a-reviewer rather than primary-source-verified.
- The "Lost in the Middle" degradation (row 3) is reported as a shape
  (U-curve, worse in the middle) rather than a specific percentage, because
  the percentage figures available to this research came only from a
  search-tool synthesis that neither direct fetch reconfirmed.
- Only one practitioner case study (row 10, grade C) was obtained
  end-to-end; several other practitioner posts surfacing similar claims in
  search results were not independently fetched and verified under the
  timebox, so the C-grade finding should be read as one data point that is
  consistent with, not independent proof of, the official framing in rows
  4 and 6.
- No source found here measures skill-invocation reliability with numbers
  (row 9's mechanism is well documented; nothing quantifies how often a
  relevant skill actually gets triggered vs missed), which is directly
  relevant to this project's own 2/7-session companion-skill finding and
  remains an open gap this research did not close.
- This research did not attempt to independently verify whether the
  official docs' own claims (rows 4–8) are themselves backed by internal
  measurement at the vendor, as opposed to design intent stated as fact;
  they are graded B (official documentation naming a mechanism), not A
  (measured), for exactly this reason.

## Sources

1. McMillan — *Instruction Adherence in Coding Agent Configuration Files* (arXiv 2605.10039). https://arxiv.org/abs/2605.10039
2. Liu et al. — *Lost in the Middle* (arXiv 2307.03172). https://arxiv.org/abs/2307.03172
3. Claude Code — memory docs. https://code.claude.com/docs/en/memory
4. Claude Code — best-practices docs. https://code.claude.com/docs/en/best-practices
5. Claude Code — hooks docs. https://code.claude.com/docs/en/hooks
6. Claude Code — hooks guide. https://code.claude.com/docs/en/hooks-guide
7. Anthropic — "Equipping agents for the real world with Agent Skills." https://www.anthropic.com/engineering/equipping-agents-for-the-real-world-with-agent-skills
8. Claude — Agent Skills best-practices docs. https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
9. minatoplanb, dev.to, 2026-03-08. https://dev.to/minatoplanb/i-wrote-200-lines-of-rules-for-claude-code-it-ignored-them-all-4639
10. "Jaroslawicz et al. (2025)," cited second-hand in source 9 — not located. URL not recovered.
11. rams901, dev.to, not fetched. https://dev.to/rams901/claudemd-rules-how-to-cut-ai-coding-mistakes-from-40-to-3-in-2026-2j7o
12. Search-synthesis claim SessionStart stopped showing messages — contradicted by source 5. URL not recovered.
13. Search-synthesis claim of an 8,000-byte hook-output cap — not in sources 5/6. URL not recovered.
14. bit_forge007, pub.towardsai.net — HTTP 403, never read. https://pub.towardsai.net/claude-md-cant-enforce-anything-here-s-the-hook-i-use-instead-424be05a68f0
15. mindstudio.ai — guessed URL, HTTP 404, never read. URL not recovered.

## Verification 2026-09-06

| finding | grade | verdict | note |
|---|---|---|---|
| 1&2 (0/524 vs 67.7%; 5.6% decay; 71.3% vs 45.1%) | A | PARTIAL | Abstract confirms OR=0.944 (~5.6% decay) and BF10 0.05–0.10 verbatim, but doesn't state "0/524→67.7%" or "71.3%/45.1%" — matches this doc's own Limitations caveat that those figures are secondary-source only. |
| 3 (Lost in Middle, shape not %) | A | VERIFIED | Full text confirms significant mid-context degradation (U-curve); this doc correctly avoided asserting a number. |
| 4 (advisory/hooks quotes) | B | VERIFIED | All three quotes confirmed verbatim in sources 3 and 4, incl. "The over-specified CLAUDE.md... Claude ignores half of it." |
| 5 (SessionStart exceptions, no size cap) | B | VERIFIED | Exception list confirmed verbatim; no documented size limit found. |
| 6 (CLAUDE.md-only re-injection) | B | VERIFIED | "CLAUDE.md survives compaction: after /compact, Claude re-reads it... and re-injects it" confirmed verbatim. |
| 7 (@path imports, depth 4) | B | VERIFIED | "doesn't reduce context, since imported files load at launch"; "four hops" confirmed verbatim. |
| 8&9 (deny unbypassable; 3-stage loading, 1,024 chars, 50 vs 150 tokens) | B | VERIFIED | Both confirmed verbatim in the hooks guide and skill-authoring docs. |

Counts: 7 VERIFIED, 1 PARTIAL, 0 UNREACHABLE, 0 NOT FOUND (9 A/B findings, 7 rows above; row 10 is grade C).
