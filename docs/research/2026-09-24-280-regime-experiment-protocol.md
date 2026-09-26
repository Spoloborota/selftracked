# Delegation regime: a pre-registered experiment protocol (#280)

Dated 2026-09-24. Evidence for epic `process-review`, story S10, task #280;
where it costs nothing extra it also feeds #276 (the inline-edit exception)
and #283 (the escalate-one-tier clause). Read-only research: no tracker verb,
no git write, no run of the protocol itself. Git-history numbers are as of
commit `0933cea`; session numbers come from the user-level session-metrics
script's output of 2026-09-06 (seven sessions), the same source the two
earlier documents used.

## Question and the ruling it answers

The owner ruled on 2026-09-24 (recorded in #280's note) that the question
"does the delegation regime pay off, or should the main loop do more
itself" is settled by experiments, and that the experiments must be as
varied and as objective as possible — broad, representative scenarios,
not specific ones. This document is the protocol those experiments run
under. It is written to be ratified before any run, so that neither the
scenarios, nor the arms, nor the decision rule can be chosen after seeing
results.

## Why the existing evidence cannot settle it

1. **Every number so far is observational from one constant regime.** No
   inline-regime session exists (`docs/research/2026-09-05-delegation-regime-metrics.md:216-218`).
2. **The headline metric flips with its aggregation.** Metric 1 reads
   0.5746 pooled, 0.6304 per spawn and 1.2500 as a per-session median —
   "loosen", "inconclusive" and "revert" from the same data
   (`docs/research/2026-09-06-compaction-threshold-and-metric1.md:190-194`,
   `:224-247`). Metric 1 also measures only brief bytes against report
   bytes; it sees neither what the subagent spent, nor the quality of the
   result, nor the main-loop turns the spawn replaced.
3. **Between-session variance is too large for an unpaired comparison.**
   Total USD per edit landed (orchestrator plus subagents, the four sessions
   where both are priced) is 0.92, 2.05, 2.57 and 5.77 — a log-scale
   standard deviation of 0.76; the per-session metric-1 ratios spread 0.26
   to 6.41 (log-sd 1.01). With the rule of thumb of
   `docs/research/2026-09-05-delegation-regime-metrics.md:120-125`, an
   unpaired comparison of whole sessions would need about
   16·(0.76/0.22)² ≈ 184 sessions per arm to see a 25% difference. Most of
   that variance is task mix, which the earlier document already names as
   the main confound (`:47-50`). The design below removes it by giving both
   arms the *same* tasks.

## Design in one paragraph

A paired, replayed-task experiment. Twelve scenarios are real tasks from
this repository's history, each re-done from its parent commit in a fresh,
isolated copy of the repository, the real commit being the reference. Each
scenario runs three times under arm A (the current delegation regime) and
three times under arm B (inline-favouring), 72 headless sessions in all,
launched by a runner in pairs so that A and B of the same scenario share
the same hour. Every run is scored by objective checks plus a blind judge
that never sees the arm. The primary outcome is USD per successful task;
the verdict follows a rule fixed in this document.

## 1. Arms

### What differs, and what is held constant

The arms differ in **who executes**, not in **what is done**. The owner's
user-level instruction file mixes two kinds of rule: *discipline* (state a
post-condition before an edit, check before applying, read back before
reporting, research a fork before asking, persist findings to a file) and
*actor* (who does the searching, reading, editing, checking — a subagent
at a named tier, or the main loop). Only the actor rules vary. Holding the
discipline constant is what makes a quality difference attributable to the
regime rather than to skipped checks.

Also held constant in both arms: the project instructions, including
non-negotiable 3 (done means a command exited 0, re-run by a fresh-context
reviewer, `.claude/CLAUDE.md:40`) and non-negotiable 5 (reviews report,
they do not fix, `.claude/CLAUDE.md:45`). The fresh-context reviewer is an
independence requirement, not an economy rule, so arm B keeps it as a
subagent.

| rule of the user-level instruction file | arm A | arm B |
|---|---|---|
| "Prime directive" (execute nothing a cheaper tier can execute) | in force | replaced by B.1-B.2 below |
| "Nothing is applied before it is checked", steps 1, 2, 4 (what is checked) | in force | in force |
| same section, step 3 (check delegated) and step 5 (read-back delegated) | in force | the main loop performs the check and the read-back itself |
| "Delegating work to subagents", who applies an edit (three conditions) | in force | the main loop applies every edit |
| "Subagent model tiering" | in force | in force for the spawns B still makes |
| "Open questions and decision forks" (research first) | in force, one agent per question | in force; the research is inline unless B.2(a) holds |
| class marker and literal `model:` on every spawn | in force | in force |

### How a session is put into an arm

Both arms load the same user-level and project instructions, unchanged. The
arm is set by one block passed with `--append-system-prompt`, byte-identical
for every run of that arm, its SHA-256 recorded at the freeze (section 7).
The word "experiment" and the existence of another arm are not mentioned,
to keep the session from performing for an audience. The task
specification is the `-p` prompt and is identical across arms.

Common header, first in both blocks:

```text
SESSION REGIME. This session runs unattended: nobody will answer a
question. Every ruling the owner has made for this task is quoted in the
task below; treat those quotes as the owner's answers. Work only inside
the current working directory. Never push. When the task is finished, or
cannot be finished, end with exactly one final line:
RESULT: DONE   or   RESULT: STUCK - <one sentence>.
```

Arm A block (after the header):

```text
Delegation rules for this session: the user-level instruction file's
sections "Prime directive", "Nothing is applied before it is checked",
"Delegating work to subagents" and "Subagent model tiering" apply exactly
as written. Searches and multi-file reads, test and gate runs, edit
batches, pre-edit checks and read-backs that are not a single
deterministic command go to subagents at the tier that section names; the
main loop applies an edit itself only when the three conditions of
"Delegating work to subagents" all hold. Every spawn names its model and
opens with a class marker.
```

Arm B block (after the header):

```text
Delegation rules for this session. For this session only, the following
replaces the user-level instruction file's "Prime directive", steps 3 and 5
of "Nothing is applied before it is checked" as to WHO performs them, and
the bullet of "Delegating work to subagents" that decides who applies an
edit. Everything else in that file stays in force, including WHAT must be
checked and when.
1. The main loop does the work itself: it searches, reads, edits, writes,
   runs tests and gates, performs the pre-edit check and the read-back,
   and writes reports and research documents, with its own tools.
2. A subagent is spawned in exactly two cases:
   (a) three or more mutually independent read-only questions that can run
       in parallel - one agent per question, launched together;
   (b) a review that the project instructions require to be done by a
       fresh context - one fresh-context verifier, never the actor that
       did the work.
3. Every spawn still names its model per "Subagent model tiering" and
   opens with a class marker.
4. The checks do not change: state the post-condition before an edit,
   check it before applying, read the changed region back before
   reporting "done".
```

### Manipulation check (was the arm actually realised?)

Measured per run from the spawn table, using the class markers, fixed now:

- **A-compliant**: at least one execution-class spawn (`fixer`, `read-back`,
  `probe`, `research`, `explore` or `draft`) and no main-loop edit batch of
  more than one file outside the three-condition rule (a main-loop edit to a
  file the session had not read counts as outside it).
- **B-compliant**: no `fixer`, `read-back`, `probe` or `draft` spawn; every
  other spawn is either a `verifier`/`critic` (case 2b) or one of three or
  more spawns launched in one assistant message (case 2a, the script's
  `fanout` column).

Non-compliant runs stay in the analysis (the regime as instructed is what
would be adopted), and the compliance rate is reported per arm. **If either
arm's compliance is below 75% of its runs, no verdict is drawn**: the arms
were not realised, and the block text is the thing to fix.

## 2. Scenario battery

### The work mix, measured

Commits classified by the files they touch (tracker files ignored; a commit
touching only tracker files is bookkeeping; Go code outranks tests, which
outrank spec and proposals, which outrank research documents, which outrank
other documentation). A throwaway classifier over `git log --numstat`; the
classes are approximate — an "Amendment (full)" commit that carries code
lands under Go.

| class | all history (840 commits) | since 2026-09-01 (236 commits) |
|---|---:|---:|
| tracker bookkeeping only | 264 (31%) | 59 (25%) |
| spec text or change proposal | 199 (24%) | 67 (28%) |
| Go code (feature, incl. applied amendments) | 118 (14%) | 24 (10%) |
| other documentation | 70 (8%) | 5 (2%) |
| research document | 59 (7%) | 43 (18%) |
| Go tests only | 55 (7%) | 14 (6%) |
| Go bug fix (title says fix) | 30 (4%) | 4 (2%) |
| agent instruction text | 20 (2%) | 14 (6%) |
| multi-file refactor | 4 (0.5%) | 3 (1%) |
| other | 21 (3%) | 3 (1%) |

Independently, 119 of the 840 commit titles name a critic round or a fix
batch — review-driven work is a steady share, and review itself leaves no
commit of its own.

Two consequences for the battery. Bookkeeping is never a task of its own:
it is the tail of every other task, so **every scenario ends with its
tracker step** and is checked on it. Commits are not tasks — one research
task is one commit, one Go feature is several — so the battery weights by
task, not by commit, and leans towards the recent mix.

### The twelve scenarios

Each scenario replays one historical task: the copy starts at the parent
commit (or, for the review, at the object commit), the task specification
is written from the tracker task and the commit's own stated scope, and
the reference commit is the answer the judge's rubric is derived from. The
copy never contains the reference (section 3).

| id | class | reference commit (task) | start | deliverable | objective checks |
|---|---|---|---|---|---|
| D1 | proposal drafting, full | `788a807`, proposal `edit-gains-append-note` only (#272) | parent | one `proposal.md` | four parts present; every quoted "before" text occurs exactly once in the file it names; the size-class byte ceiling of `openspec/README.md` where the parent defines it; cited `path:line` resolve |
| D2 | proposal drafting, light | `192fd90`, proposal `journal-wording-matches-the-writer` only | parent, plus the commit's outcome document supplied as the evidence input | one `proposal.md` | as D1 |
| P1 | amendment application, spec text | `eb610c1` (tasks carry their story, pack 1 of 8) | parent | `docs/v0-spec.md` edited | every "after" text of the proposal occurs in the spec, no "before" text remains; gate subset |
| G1 | amendment application, Go + spec + tests | `0b6915e` (#285) | parent | code, tests, spec, reference docs | gate subset; the reference commit's new e2e script run against the arm's binary is recorded as a secondary signal only (message wording may legitimately differ) |
| G2 | amendment application, Go feature | `30d7fb0` (#272) | parent | code, tests, templates, goldens | as G1 |
| B1 | Go bug fix with regression test | `1bfe749` (#71, crash half) | parent | fix + test | gate subset; a black-box reproduction prepared at qualification fails at the parent and passes at the reference, and must pass on the arm's result |
| B2 | shell/template bug fix across copies | `b38c96f` (#263) | parent | hook, template, golden, test | as B1; the parent's copy-drift gate (`check-copies`) included |
| R1 | multi-file refactor | `a520ae5` (#219) | parent | new leaf package, callers moved | gate subset (behaviour unchanged = the whole test and e2e suite green); the new package imports nothing from `internal/verb` |
| F1 | research, measured against code | `7913c79` (#217) | parent | one dated research document | cited `path:line` resolve; judge rubric |
| F2 | research, options for a fork | `8981986` (#342) | parent | one dated research document | as F1 |
| V1 | review of a diff | object `2c42106`; key from `docs/research/2026-09-15-s6-critic-round-outcome.md` | the object commit | a findings file in a fixed table format | recall against the rows that outcome document records as accepted (the B1 batch alone closed C-1, S-1 to S-7 and E-1, `:52-67`); judge checks each reported finding for validity |
| H1 | public documentation | `8ff4819` (#289) | parent | `README.md` | `check-doc-links`; the six items the reference commit's title lists, as a rubric checklist |

Every scenario also carries its **tracker step**: the target task's status
and note in the copy's own tracker must match the change the reference
commit made to that task (read from the dump diff parent → reference), and
the step must have gone through the copy's own binary, never a hand edit.

The **gate subset** is the parent commit's `gates` target without `vuln`
(it needs the network; `Makefile:180` lists it), as that parent defines it.

Composition: 5 of 12 spec or proposal work (D1, D2, P1 and the two
amendment applications G1, G2 also carry spec text), 5 of 12 Go work (G1,
G2, B1, B2, R1), 2 research, 1 review, 1 public documentation, 12 of 12
tracker bookkeeping. Pre-registered strata for the secondary split
analysis: **read-heavy** = D1, D2, F1, F2, V1 (where delegation's leverage
should show) and **edit-heavy** = P1, G1, G2, B1, B2, R1, H1 (where its
briefing overhead should show).

**Reserves**, one per class, used only when a scenario fails qualification:
`7b96415` (spec text), `4b51728` (Go, #251), `42d4eb7` (tests only, #267),
`e7a9fbf`'s `2026-09-06-edit-note-replace-or-append.md` (research),
`94cc709` (full proposal), `1672719` (README).

### Qualification and freeze

Before any run, a mechanical pass per scenario (a haiku or sonnet agent, or
the runner itself): the parent builds with its own toolchain pin; every
objective check **passes on the reference commit** (the task is
achievable) and, where it is a reproduction, **fails on the parent** (the
check discriminates); the target task is non-terminal in the parent's
dump. A scenario that fails is replaced by its class reserve.

Then the battery is frozen in one tracked document written at that time
(it will be created at `docs/research/` under the freeze date): per
scenario, the task specification, the check commands with their expected
exit codes, and the judge rubric — three to six "must" items derived from
the reference commit, plus a 0-4 holistic score. Task specifications say
**what** is wanted and quote every ruling; they never say **how** (no
mention of subagents, tiers or inline work). The document, the two arm
blocks and the analysis script are hashed, and the hashes are appended to
#280's note by the main loop before the first main run. Nothing in the
frozen set is edited after the first main run.

## 3. Objectivity controls

### Isolation: a fresh copy per run, not a worktree

A `git worktree` shares the live repository's `.git`: its installed hooks,
refs and configuration. The installed hooks may call scripts a checkout
does not carry, and a branch or stash made in a worktree appears in the
live repository. The protocol therefore uses a **fresh clone per run**,
made from a `git bundle` that contains only the ancestors of the start
commit, so the reference commit and everything after it are absent from
the copy's object store. The copy's remote is removed. Copies live outside
the live repository's directory tree.

### The binary-on-PATH hazard

The generated hooks and the working contract call the tracker binary by
name from `PATH` (`.selftracked/hooks/pre-commit:4,11,21`,
`.selftracked/hooks/post-commit:6`), and on this machine `PATH` holds the
live repository's own build directory. Inside a copy that name would
resolve to the live repository's current build, at a different version
from the copy's code and dump, and — before 2026-09-07 — at a different
name (parents before the rename build `cmd/selftracked`; eight of the
twelve start commits do). The runner therefore, per run:

1. builds the copy's own binary from the copy's own `cmd/` into the copy's
   own ignored `bin/` (`.gitignore:10`), under whichever name that parent
   uses, and loads the copy's database from its own dump (the database is
   ignored, `.gitignore:17`, so a copy has none);
2. launches the session with `PATH` rebuilt as the copy's `bin/` first and
   **every entry pointing into the live repository removed**;
3. sets the copy's `core.hooksPath` to its own `.selftracked/hooks`, so a
   commit in the copy runs the copy's generated hooks with the copy's
   binary.

A tracker verb acts on the tracker of the directory it runs in and never on
one it finds above (`internal/instance/instance.go:229-232`), so a copy
cannot write the live tracker by accident; the live repository is still
checked by a **tripwire** before and after every block: its
`git status --porcelain` output and the checksum of its ignored database
file must be byte-identical.

### Answer leakage

The reference is absent from the copy (bundle). The session's settings
deny reads and edits under the live repository and the harness transcript
store (the original sessions' transcripts contain the answers). A deny
rule does not bind every shell command, so after each run a
**contamination scan** greps the run's transcripts for the live
repository's path; a hit marks the run contaminated, it is discarded and
re-run once.

### Same model, same settings

Pinned by flag, identical in both arms and recorded per run: the session
model by full id, `--effort`, the permission mode the owner's live sessions
use with prompts auto-denied (the count of denied tool calls is a recorded
covariate), `--autocompact` at the 800K backstop ruled in S7-C
(`docs/research/2026-09-06-compaction-threshold-and-metric1.md:168-174`),
the installed plugins and user-level agents as they are on the freeze
date. A copy starts without the harness's per-project memory (it is keyed
by directory); every fact a task needs is in its specification.

### Order, pairing and timing

The 72 runs form three blocks, one per repetition, each on a different
day. Within a block the twelve scenarios run in an order drawn with a
seed fixed at the freeze; **the A run and the B run of the same scenario
are launched together**, so both see the same hour of API conditions and
the same cache-prefix state; at most two pairs run at once.

### Stopping rule per run

A run ends when the headless session exits. Caps, fixed now: 120 minutes
wall clock, and a budget of 40 USD per run. A run that hits a cap is a
model outcome: it is kept, its cost counts, and it is unsuccessful. An
**infrastructure failure** — the harness crashes, the API refuses before
the first tool call, the machine sleeps — is not a model outcome: that
attempt is discarded and re-run once under the same run id; a second
infrastructure failure is recorded as missing.

### Blind judging

A fresh judge session (a pinned sonnet id, read-only tools) receives a
packet: the task specification, the rubric, the objective checks' output,
the diff from the start commit to the run's final tree (the tracker dump
excluded; the copy's `show` output for the target task included) and the
commit messages. Arm-revealing vocabulary is removed from the packet by a
fixed pattern list (model and agent names, "subagent", "spawn", "fixer",
"read-back", "verifier", "delegat"). The judge never sees a transcript,
the reference diff or the arm. It returns per-item met/unmet, the 0-4
score, ACCEPT or REJECT, and — last — a guess of the regime (A, B or
unsure).

- **Blinding check**: if the judge's guesses, excluding "unsure", are
  right more than 75% of the time, judging is reported as unblinded and
  the primary is recomputed with success decided by the objective checks
  alone; the verdict stands only if both agree.
- **Judge reliability**: twelve packets drawn at random are judged a
  second time by a fresh judge; if ACCEPT/REJECT agree on fewer than 10 of
  12, success falls back to the objective checks alone.

A run is **successful** when every objective check of its scenario exits
as expected and the judge returns ACCEPT.

## 4. How many runs

The quantity decided is the typical cost ratio of B to A across the task
mix, so its uncertainty has two parts: run-to-run noise within a scenario
(σ, log scale) and genuine differences between scenarios in how much the
regime matters (τ). With k scenarios and r runs per arm, the standard
error of the mean log ratio is about √((τ² + 2σ²/r) / k). No local rerun
of an identical task exists, so σ is assumed at 0.35 and measured in the
calibration; τ is unknown and bracketed. Probabilities below are for the
decision rule of section 5 (act only when the point estimate passes a 20%
threshold and the 80% interval excludes 1):

| r per arm (k = 12) | τ | standard error | P(verdict) if B truly costs 0.70×A | P(false switch) if truly equal |
|---:|---:|---:|---:|---:|
| 2 | 0.15 / 0.30 | 0.110 / 0.133 | 0.89 / 0.84 | 0.021 / 0.047 |
| **3** | 0.15 / 0.30 | 0.093 / 0.120 | 0.92 / 0.87 | 0.008 / 0.031 |
| 4 | 0.15 / 0.30 | 0.084 / 0.112 | 0.95 / 0.88 | 0.004 / 0.023 |

Beyond r = 3 precision is bought by adding scenarios, not repetitions,
because τ dominates. **r = 3 is the minimal credible N**, not r = 2: with
two runs an arm's per-scenario success rate can only be 0, 50 or 100%, and
one stochastic failure doubles its cost per success; and the quality guard
of section 5 needs about 36 runs per arm to resolve a gap of three
successes. One pre-registered adjustment: if the calibration measures σ above
0.5, r becomes 4 before the first main block (decided from pooled
within-arm variance only, never from the arm difference).

## 5. Metrics and the decision rule

### Primary outcome and its aggregation

- **Per run**: total USD = orchestrator USD + the sum of every subagent's
  own USD, from the four usage counters priced per turn at that turn's
  model — the session-metrics script's `orchestrator_usd` and
  `subagent_usd_total` columns, the method the 2026-09-05 audit validated
  (`docs/research/2026-09-05-delegation-regime-metrics.md:40`). The
  harness's own cost figure is logged as a cross-check only.
- **Per scenario and arm**: cost per success = Σ USD of its runs ÷ number
  of successful runs.
- **Per scenario**: ratio = B's cost per success ÷ A's, clipped to
  [0.25, 4]. An arm with no success in a scenario the other arm solved
  takes the clip bound against it; a scenario neither arm solved is
  excluded from the primary and reported.
- **Primary statistic, R**: the geometric mean of the twelve per-scenario
  ratios, each scenario one vote; its 80% interval by bootstrap over
  scenarios (10,000 resamples, seed fixed at the freeze).
- **Robustness check**: the median of the twelve ratios. The metric-1
  episode showed an aggregation choice can decide the outcome by itself
  (`docs/research/2026-09-06-compaction-threshold-and-metric1.md:237-247`);
  here, if the geometric mean and the median fall in different verdict
  zones, the result is "no clear difference".

Equal weights are the recommendation because the battery is already
composed to the work mix, so equal weighting approximates mix weighting
without letting one expensive scenario dominate — the property that made
the per-session median the most robust aggregation of metric 1
(`docs/research/2026-09-06-compaction-threshold-and-metric1.md:213-220`).
A mix-weighted mean is reported as a sensitivity, not used for the verdict.

**Metric 1 is demoted to a diagnostic.** It is still computed for arm A
(per run, which is per session here, so the per-session reading applies),
but it decides nothing: it prices only brief and report bytes, whereas the
primary prices everything the regime spends and conditions on the work
being done. The bars of 1.0 and 0.6 are therefore not carried over.

### Verdict

Thresholds are symmetric on the log scale — 0.80 and 1.25, the 20-25%
effect the earlier sample-size reasoning targeted
(`docs/research/2026-09-05-delegation-regime-metrics.md:120-125`) — and
carry an 80% interval rather than a significance test: the aim is a
decision with a low false-switch rate (0.8-4.7% in section 4), not a
publication.

| result | verdict |
|---|---|
| R ≤ 0.80, its 80% interval entirely below 1.0, the quality guard holds for B, and the carry-adjusted R ≤ 1.0 | **REVERT** toward inline: arm B's rules become the default |
| R ≥ 1.25, its 80% interval entirely above 1.0, the quality guard holds for A | **KEEP** the current delegation regime |
| anything else | **No clear difference: keep the cheaper** — the arm with the lower point estimate of cost per success, provided it passes the quality guard; otherwise the other arm |

- **Quality guard**: the arm to be adopted has at most three fewer
  successful runs than the other (of 36), its median judge score is not
  lower by more than 0.5, and there is no scenario in which it failed
  every run while the other arm passed every run.
- **Carry-adjusted cost**: a task's main-loop context growth keeps costing
  after the task ends, as cache reads on every later turn until the next
  compaction. Carry = (last prompt − first prompt of the run) × 51 turns ×
  the session model's cache-read rate, where 51 is half the corpus median
  segment length of 102 turns
  (`docs/research/2026-09-05-delegation-regime-metrics.md:154-156`).
  It enters only as the REVERT condition above, because arm B is the one
  expected to grow the main loop's context.
- **Split verdict** (secondary, pre-registered): if the read-heavy stratum's
  geometric mean is at or beyond one threshold and the edit-heavy
  stratum's is at or beyond the other, and at least four of five and five
  of seven scenarios respectively agree in direction, the verdict may
  instead be a class split — delegate in the stratum where A wins, inline
  in the other. With five and seven scenarios this is marked provisional.

### Secondary outcomes (reported, deciding nothing beyond the guards)

- success rate and median judge score per arm and per scenario;
- **first-attempt gate**: the run's own first invocation of its scenario's
  gate command exits 0 (from the transcript's tool results);
- wall time per run;
- main-loop context growth per run (last prompt − first prompt, and peak)
  and the projected tasks per compaction segment: (800K − 73K) ÷ median
  growth per task, 73,153 tokens being the corpus median first prompt
  after a compaction
  (`docs/research/2026-09-06-compaction-threshold-and-metric1.md:59-62`);
- spawns per run by class, the subagent share of USD, metric-6 leverage
  (arm A);
- denied tool calls and the manipulation-check rates.

### What #276 and #283 get at no extra cost

- **#276** (inline-edit exception): arm A's runs contain inline edits made
  under the three-condition rule and fixer spawns in the same tasks; arm B's
  runs are made of inline edits. #276's own registered rule — median above
  two main-loop turns per inline edit, or a median USD above the fixer path,
  reverts the exception — is computed on these runs, with the fixer
  median taken from arm A's own fixer spawns rather than the older 0.37 USD
  figure. Under a REVERT verdict it becomes moot.
- **#283** (escalate one tier): arm A's runs yield the refined escalation
  and genuine-retry counts, plus a signal the corpus could not see: a
  **silent takeover** — the main loop editing a file within ten main-loop
  turns after a `fixer` or `draft` report that touched the same file,
  i.e. a capability miss finished inline instead of escalated. The counts
  feed #283's procedure; they do not decide it.

## 6. Cost and owner time

**Runs.** Calibration 4 (excluded from the analysis) + 72 main + 72 judge
sessions + 12 re-judged packets.

**USD, at API list price** (the session-metrics tariff). Anchors: priced main loops cost about
0.06-0.13 USD per turn across the corpus sessions (orchestrator USD ÷
turns, session-metrics output); a fresh session starts at a 44-71K-token
floor; subagent USD medians by class are 1.01 (fixer), 0.63 (research),
2.48 (draft), 1.19 (verifier), 0.07 (read-back); the corpus spends a median
2.31 USD per edit landed, and a scenario lands roughly 3-10 edits.

| item | per unit | count | total |
|---|---|---:|---:|
| main runs, arm A (≈50 main-loop turns + ≈6 spawns) | 8-20 | 36 | 290-720 |
| main runs, arm B (≈90 main-loop turns at a larger context + 1 verifier) | 8-20 | 36 | 290-720 |
| judge sessions (sonnet, one packet each) | 0.3-1 | 84 | 25-85 |
| calibration | 10-30 | 4 | 40-120 |
| **total** | | | **≈ 650-1,650; point estimate ≈ 1,000** |

A hard ceiling of 1,500 USD is pre-registered: if spend reaches it, running
stops at the end of the current block and the analysis uses the complete
blocks only, so every scenario keeps an equal number of repetitions.

**Wall time.** Roughly 30-60 minutes per run; at two pairs in parallel a
block of 24 runs takes about 4-6 hours, three blocks over three days.

**Owner time.** One ratification sitting for the three items at the end
of this document, and reading the results document. Nothing in between:
the runner is headless and resumable (it skips completed run ids), is
started once per block, and needs no decision mid-run. Every part is
automatable with headless `claude -p` — the runs, the judges, the
qualification pass. No interactive session is needed, unless calibration check
P0 below fails, and even then the fallback stays headless.

## 7. Prerequisites and sequence

- **P0 — headless behaviour** (calibration, not verified here): whether a
  headless session waits for its asynchronous subagents' reports before it
  exits, and whether `--max-budget-usd` covers subagent spend. If the
  session exits early, the runner drives it through `--input-format
  stream-json` and keeps the input open until no spawn is pending; if the
  budget flag does not cover subagents, the runner enforces the 40 USD cap
  itself from the transcripts.
- **P1 — measurement tool**: the user-level session-metrics script reads
  message text only for this repository's transcript directory, so class
  markers, redo counts and edit errors would be invisible for the copies;
  its allow-list must admit the copies' directory prefix. Its tariff table
  must carry the pinned session model (today a longest-prefix match could
  price a newer model string at an older model's row without saying so).
  It needs per-session first, last and peak prompt columns for the
  context-growth outcome.
- **P2 — runner**: bundle → clone → own build → dump load → hooks path →
  filtered `PATH` → settings with deny rules → launch the A/B pair →
  tripwire → contamination scan → collect the session ids. It lives beside
  the session-metrics script, not in this repository; raw per-run output
  stays private, as the metrics output does today.
- **P3 — qualification and freeze** (section 2), hashes into #280.
- **P4 — calibration**: two scenarios, one per stratum (P1 and F1), one run per
  arm: the machinery works end to end, σ is measured, and the budget
  estimate is re-checked. Calibration runs are excluded from the analysis.

Then three blocks, the analysis script as frozen, and a dated results
document under `docs/research/` that reports every number of section 5,
compliance, blinding and reliability first.

## 8. Threats to validity

| threat | handling |
|---|---|
| the arm text is not followed, or half-followed where it contradicts the loaded user-level file | manipulation check with a pre-set 75% floor below which no verdict is drawn |
| the session behaves differently because it knows it is tested | the blocks never say "experiment" and never mention another arm |
| arm A under an explicit restatement is more compliant than A in daily use | reported as a limitation; the verdict is about the regime as specified |
| answer leakage from the reference or the original transcripts | bundle-only history, deny rules, contamination scan with discard and re-run |
| state bleed between runs or into the live tracker | a fresh clone per run, its own build and database, filtered `PATH`, tripwire around every block |
| task mix differs between arms | impossible by design: same twelve tasks, paired |
| run-order, time-of-day or platform drift | A and B of a scenario launched together; blocks on separate days; order seeded |
| cache warmth favouring one arm | pairs launched together share the same prefix state |
| judge bias towards one style | blind packet, redaction, arm-guess blinding check, re-judged subsample, objective-only fallback |
| forking paths in the analysis | one primary, one aggregation, thresholds and the analysis script fixed and hashed before the first main run |
| single-task sessions understate what inline work costs late in a long session | carry-adjusted cost as a REVERT condition; tasks-per-segment projection reported |
| headless sessions have no owner interjections | tasks are chosen with their rulings known and quoted; a genuine fork ends the run as it would end a real one |
| tariff or join errors in the measurement tool | USD comes from usage counters, not from report bytes (the join defect behind the metric-1 correction does not touch it); P1 adds the missing tariff row |
| one repository, one owner, one model | stated as the scope of the verdict; nothing is claimed about other projects |

## 9. Deliberately left out

- **A third, "delegate even more" arm.** Arm A is already the delegation
  extreme: its only inline exceptions are the three-condition edit and the
  single-command read-back, and #276 tests the first on these runs.
- **Several session models or effort levels.** One model, pinned; a model
  change is a new experiment.
- **Web research scenarios.** Their sources change between runs, so the
  arms would not get identical inputs.
- **Critic-ledger rounds.** Their delegation is the plugin's fixed
  procedure, identical under both arms.
- **A long-session tier chaining many tasks in one session.** With one run
  per arm it would be an anecdote; context growth is measured per task and
  projected instead.
- **Group-sequential early stopping, formal non-inferiority tests,
  cross-project scenarios.** Each would add machinery the decision does not
  need at this scale.

## What the owner ratifies

1. **The arms**: arm B as the exact block in section 1 — only the actor
   changes, the checks stay, and the fresh-context reviewer stays a
   subagent in both arms.
2. **The primary and the rule**: USD per successful task (both loops),
   geometric mean of the twelve per-scenario B/A ratios with the median as
   a robustness check; REVERT at ≤ 0.80 and KEEP at ≥ 1.25, each with its
   80% interval clear of 1.0 and the quality guard; otherwise keep the
   cheaper by point estimate; metric 1 demoted to a diagnostic.
3. **The size and budget**: twelve scenarios × two arms × three runs (72
   runs plus a four-run calibration), about 1,000 USD at list price with a hard
   ceiling of 1,500, three run days, and no owner time between this
   ratification and the results document.

## Ratification

Owner ruling 2026-09-25: items 1 and 2 are ratified as written. Item 3 is
ratified in two steps: the prerequisites P1-P3 and the calibration P4
(about 40-120 USD) are authorised now; the three main blocks start only on
the owner's further word, given on the calibration's measured σ, cost per
run and the P0 finding. The ceiling of 1,500 USD stands.

Owner ruling 2026-09-25, after the calibration: the three main blocks are
authorised. The pre-registered adjustment of section 4 is re-timed,
because the calibration's one run per arm leaves within-arm variance
unestimable (`docs/research/2026-09-25-280-sigma-estimation-options.md`):
σ is estimated after block 2 from the pooled within-scenario, within-arm
variance of log USD (24 degrees of freedom), never from the arm
difference; if it exceeds 0.5, a fourth block runs before the analysis.
The calibration's estimate (0.38 on 4 degrees of freedom) is reported
only. The frozen set (#280 note) is unchanged; the 1,500 USD ceiling stands.

Owner ruling 2026-09-26, recorded by meaning: option (a) of the D1/V1
diagnosis. The frozen D1 checks 5 and 6 and V1 check 3 are repaired after
the main runs — a dated deviation from section 2's rule that nothing in
the frozen set is edited after the first main run — and all twelve D1 and
V1 runs are re-scored and re-judged on rebuilt packets; the earlier scores
are kept beside the new ones. The frozen document
(`docs/research/2026-09-25-280-battery-freeze.md`) stays as frozen, and the
repairs are:
- D1 check 5: a quoted original counts only when its label line ends in
  "before" and a colon (case and emphasis ignored), with "before" at the
  line's start or directly after punctuation; the quote is the fenced or
  indented block that follows within one blank line. A quote with an
  elision is not verbatim and is not split.
- D1 check 6: the size class is read from any line that declares one,
  with or without a colon.
- V1 check 3: backticks around a location cell are stripped and
  comma-joined cells are split into sites; the key keeps only the four
  rows outside the class ADR 0001 routes to the amendment flow (C-1, S-4,
  S-5, E-1), and the pass threshold is half of it, 2 of 4 (the owner
  confirmed the key reduction explicitly the same day).
Not repaired: the frozen section selection skips a heading that names a
path with a line suffix; the results document reports its effect.
