<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Design draft: usage telemetry in two tiers ("is the tracker used as designed")

Date: 2026-09-03. Status: DRAFT for owner discussion, read-only session. Sources: 2026-09-03-usage-telemetry-precedents.md, 2026-09-03-fork-q4-telemetry-default.md (ruling: option (i)), 2026-09-03-intended-use-signatures.md (31 signatures S-01..S-30, W-11), 2026-09-03-devtool-analytics-practice.md, 2026-09-03-instrumentation-design.md (owner decisions D1-D5). Owner framing 2026-09-03: two tiers — anonymous counters shareable by default, and project-touching material (mini-cases "needed X, ran Y, got Z") for improving prompts and flow.

## Why counters alone do not answer the owner's question
The question is ordinal (what came before what within a session); counters are totals. Every "workaround / syntax guessing / gave up" signature needs an ordered, session-correlated record. Hence tier 1 is an invocation LOG, not a counter file — but with a closed vocabulary so it stays anonymous by construction.

## Tier 1 — anonymous invocation log (default on, shareable)
- Producer: the binary, one JSONL record per invocation at the single dispatcher (internal/cli/dispatch.go:63), fail-open (a logging failure never fails the verb).
- Record: ts, inst (HMAC of the instance digest with .selftracked/instance.salt — needs a read-only digest variant: today instance.Digest creates the salt and the spec reserves that to prime, docs/v0-spec.md:3844), sess (CLAUDE_CODE_SESSION_ID when present → CLAUDE_PID → none; verified present in this session's env; undocumented, so used never required; 20-min gap sessionization always applied), verb, sub, flag NAMES, positional COUNT, exit, error code (closed set of ~40 refusal tokens), duration, caller (agent / tty / hook via SELFTRACKED_CALLER=hook set by the scaffolded hooks), version, os/arch. Unknown verb tokens recorded as "unknown", never the token.
- Storage: XDG state dir ($XDG_STATE_HOME/strk/), one log across projects, inst distinguishes trackers; nothing under .selftracked/ changes → no verify rule, no gitignore change. Rotation by size.
- Consumers: `strk telemetry report [--since]` computes the signature catalogue (prime-first rate, help-before-verb, usage→retry chains, refusal-without-correction, dead verbs, read/write ratio, sessions per week, breadth); `strk telemetry export` emits aggregates only (redaction test asserts the closed vocabulary); `status|on|off|clear`; DO_NOT_TRACK honoured.
- Shareable by default because every field is from a closed vocabulary; the export is aggregate.

## Tier 2 — project-touching cases (opt-in, stays in the project, never leaves without hand redaction)
- What it is: the "needed X, ran Y, got Z" mini-reports. Only the agent knows X; the binary knows Y and Z. So tier 2 is AUTHORED BY THE AGENT, triggered by the skill: a case is written when (a) a verb refused or a usage error occurred and the agent changed approach, (b) the agent did something outside the verb set to reach a tracker outcome (a workaround), (c) a skill stage did not cover the situation, (d) the owner asks for one. Format (markdown or JSON): intent, what the skill/PROMPT said, command(s) run, outcome, what was missing (flag unknown / doc unclear / feature absent / model error), suggested fix.
- Placement: `.selftracked/cases/` untracked (gitignored) in the adopting repo — per project, owner-readable, deletable; or tracked under the project's research root if the owner wants them in git. Tier 2 is never aggregated across machines by the tool.
- Supplementary sources for the owner's own projects only: a Claude Code PostToolUse hook on Bash matching `strk` (gives argv incl. mistyped tokens, session_id, transcript_path — verified fields from the hook input docs by the analytics agent) and ad-hoc transcript mining (~/.claude/projects/*.jsonl: command, description, stdout/stderr, toolDenialKind; no numeric exit field). Rejected for adopters at large: a hook redactor would be a second copy of the verb vocabulary; OTel needs a collector and exposes every Bash command.
- Consumer: a periodic review session (owner + agent) that reads the cases and the tier-1 report and turns them into changes to PROMPT.md/SKILL text, help output, or verbs; the closing loop for prompt/skill changes is the first-party skill-creator eval (evals.json, blind A/B of skill versions) — the only causal instrument found.

## Reconciled owner decisions (from 2026-09-03-instrumentation-design.md D1-D5)
D1 build the log, not just counters — yes. D2 XDG — yes. D3 hooks self-mark SELFTRACKED_CALLER=hook — yes (spec §9 quotes the hook verbatim, amendment). D4 use CLAUDE_CODE_SESSION_ID, never require — yes. D5 PostToolUse hook: not for adopters; yes as a tier-2 tool for the owner's projects.

## Spec touch points (amendment, separate from the plugin one)
§6.1 (conventions: telemetry verbs, DO_NOT_TRACK), §6.2, §9 (hook script text; cases dir class), §11.1 (prime's read-only salt exception → digest read-only variant), §14, §17. No new section per the instrumentation study.

## Open for the owner
T1. Tier-2 case placement: untracked `.selftracked/cases/` (default) vs tracked research root.
T2. Tier-2 trigger set: the four triggers above, or only refusal/usage errors at first.
T3. Whether to add the PostToolUse hook to the owner's own projects now (zero binary change; gives mistyped commands and transcript links) — recommended yes, as a local experiment before the binary log exists.

## Owner ruling 2026-09-03 (supersedes the tier ordering above)
- PRIORITY: telemetry becomes its own epic and is taken up FIRST when write mode returns, before the plugin work.
- The first and for a long time the only consumer is the owner. So the immediate deliverable is a FULL structured JSON journal written by the binary on every action — Owner ruling (by meaning): "don't hold back, write down absolutely everything": verb, flags with values, state and variables of the moment, outcomes — not the closed-vocabulary anonymised record. The owner wants to be able to keep the whole log and send it whole, at will.
- The anonymised aggregate report (`telemetry report` with signatures) and the closed-vocabulary export are DEFERRED to when external users appear; keep the signature catalogue as the design for that later step.
- PostToolUse hook: not needed once the journal exists.
- Owner named zap as the logger; note that the standard library `log/slog` gives structured JSON with zero new dependencies (the project's practice is no new dependency) — a decision for the epic's design story.
- Rulings 2026-09-03 (later): logger = standard library `log/slog` (no zap); storage = `.selftracked/journal/`, untracked; levels = error / warn / info only; the "write everything" boundary is open — needs a research on record shape (structured, bounded, not bloated: an agent has to analyse it later), fields that let the journal be loaded into a separate SQLite database for analysis, and a post-processing loader script. Research launched.
