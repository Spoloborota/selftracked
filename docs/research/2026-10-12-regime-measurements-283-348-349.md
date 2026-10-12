# Regime measurements at the session counts they waited for (#283, #348, #349 step 1)

Date: 2026-10-12. Scope: this repository's main-loop sessions whose
transcript was modified on or after 2026-09-27, the day the delegation
regime was adopted (#280). Tool: the user-level `session-metrics.py`
(`--since 2026-09-27`), run on 2026-10-12: 46 sessions, 711 spawns at every
depth, 684 joined to a report, every spawn with a transcript, every brief
with a class marker.

## 1. The escalate-one-tier clause (#283)

Pre-registered: re-check at 10 sessions per regime whether the clause
"escalate one tier by default; re-run the same tier only for a demonstrably
stochastic failure" is ever exercised, by the refined escalation count.

- The script's redo heuristic (same class, near-identical brief opening,
  a failure or retry word nearby) flags 144 redo spawns and 4 escalations.
- All four escalations were read in their transcripts. None is a retry
  after a capability miss: two are verifiers of different documents (the
  later brief verifies another proposal or another task), one is a
  research spawn on a different question of the same audit, and one is a
  research spawn the main loop deliberately ran on the stronger model for
  breadth before any weaker attempt failed.
- Ten of the 144 same-tier redos, drawn at random (seed 12), were read the
  same way. All ten are parallel siblings from one template (critic lenses,
  executors with a different command file, fixer batches with different
  finding ids) or a second verification pass after a fix. None is a re-run
  after a failure.

Result: zero escalations after a capability miss and no observed same-tier
re-run after one, over 46 more sessions; the earlier audit (7 sessions,
1,040 spawns) found none either. The redo heuristic overcounts template
siblings. The clause is still never exercised. #283's procedure says what
follows from a zero count: propose cutting the escalation half of the
clause and keeping the stochastic-rerun half. That is the proposal here.
Whether to adopt it is the owner's: the owner ruled on 2026-09-06 that the
clause stays until this re-check, and the edit is a user-level CLAUDE.md
change. The proposal goes to the owner inside the draft of the user-level
CLAUDE.md slimming (#351), which the owner reads before it is applied;
#351's note carries the pointer.

## 2. The independent-verification clause (#348)

Pre-registered (owner ruling 2026-09-27): after 15-20 sessions, if the
median verifier cost per verified change exceeds 1.88 USD, the owner is
asked to narrow the clause further.

Method: verifier-class spawn cost (`sub_usd`, list prices, every depth)
summed per session; a verified change is approximated by a commit of this
repository made inside the session's time span that touches the spec,
`openspec/`, `plugin/`, `.claude/`, `docs/decisions/`, code, scripts or the
Makefile (a bookkeeping-only commit is not counted).

| measure | value |
|---|---|
| sessions with a verifier spawn | 44 |
| of them with at least one such commit | 33 |
| median verifier USD per such commit (per session) | 0.37 |
| mean of the same | 0.75 |
| pooled: all verifier USD / all such commits | 103.55 / 178 = 0.58 |
| verifier USD in sessions with no such commit | 12.94 |
| highest single-session ratio | 7.02 (one commit) |
| pooled over unique commits of the same path set | 0.62 (168) |
| pooled over unique commits touching only normative texts (spec, `openspec/`, `plugin/`, `.claude/`, `docs/decisions/`) | 0.88 (118); median per session 0.48 |
| pooled over unique commits touching the spec or `openspec/` | 1.05 (99); median per session 0.54 |

Result: every central figure is below the 1.88 USD threshold: by a factor
of three on the broad path set, and still by a factor of 1.8 on the
narrowest reading, where only spec and proposal commits count as verified
changes. Counting the sessions without a commit does not change that. By the pre-registered rule, no question goes to the owner
and the clause stays as ruled.

Caveats: commits are matched by time, so a commit made by a parallel
session inside the span is counted to both; a commit is a proxy for a
verified change (one commit may carry several verified texts, and a
verification may end without a commit). The rows above bound both errors:
the narrowest reading still leaves the figure below the threshold.

## 3. The large-read threshold (#349), step 1

Step 1 of #349: give the metrics a read-then-reopened signal. Done in the
user-level script: a `main_reread_paths` column per depth-1 spawn counts the
distinct paths the subagent read that the main loop itself reads again
later in the same session. Three fixture tests hold it (a path read before
the spawn does not count, a path read twice counts once, a project without
text access gives n/a, a subagent with no later main-loop read gives 0);
a mutant that drops the after-the-spawn condition
fails the first.

First reading over the same 46 sessions (indicative only, see below):

| class | joined depth-1 spawns | reopened at least one path |
|---|---|---|
| research | 256 | 184 (72%) |
| verifier | 251 | 176 (70%) |
| critic | 65 | 32 (49%) |
| fixer | 53 | 14 (26%) |
| probe | 40 | 4 (10%) |
| research, other or explore spawns reading at least 80,000 characters | 70 | 38 |

The count is coarse: a single shared file reopened (the spec, a proposal
the main loop is about to edit) marks the spawn, so "reopened at least one
path" overstates how much of the read the main loop repeated. Step 2, the
break-even, needs the reopened share of the read rather than a path count.
The signal is computed from transcripts after the fact, so step 2 does not
have to wait for new sessions: the 46 sessions above already carry it.

## 4. What was not checked

- The ten-pair sample is ten of 140 same-tier redos; it bounds the share
  of genuine retries loosely, not exactly.
- Verifier spawns inside critic-ledger rounds are counted as verifier cost
  although those rounds are not the regime's own verification.
- Paths are compared as written; a file read once by an absolute and once
  by a relative path is not matched.
