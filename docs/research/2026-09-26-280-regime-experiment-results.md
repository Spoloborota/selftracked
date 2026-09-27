# Delegation regime experiment (#280) — results

Date: 2026-09-26. Epic `process-review`, story S10, task #280. This
document reports the pre-registered experiment of
`docs/research/2026-09-24-280-regime-experiment-protocol.md` (the
protocol) against its own decision rule. It adds no rule of its own; where
a number needed a reading the protocol does not fix, the reading is named.
The run data, the scorer and the analysis script live outside the
repository; the analysis script is the frozen one (its SHA-256 matches the
hash in #280's note).

## 1. Verdict

**No clear difference; keep the cheaper arm: B (inline-favouring).**

- R, the geometric mean of the per-scenario ratios of B's cost per success
  to A's, is **0.814**, with an 80% bootstrap interval of **[0.599,
  1.127]** (10,000 resamples, seed 280). That lies between the thresholds
  0.80 and 1.25.
- The robustness check, the median of the same ratios, is **0.617**, in
  the REVERT zone. When the geometric mean and the median fall in
  different zones, the result is "no clear difference"
  (protocol, `docs/research/2026-09-24-280-regime-experiment-protocol.md:412-416`).
- Under "no clear difference" the arm with the lower point estimate of
  cost per success is adopted if it passes the quality guard
  (`docs/research/2026-09-24-280-regime-experiment-protocol.md:444`). That arm is B, and the guard holds
  (section 3).

The verdict draws on all gates the protocol sets before any verdict:

| gate | rule | result |
|---|---|---|
| manipulation check | each arm compliant in at least 75% of its runs (`docs/research/2026-09-24-280-regime-experiment-protocol.md:160-162`) | A 35/36 (97.2%), B 36/36 (100%) — passes |
| judge reliability | at least 10 of 12 re-judged packets agree (`docs/research/2026-09-24-280-regime-experiment-protocol.md:359-361`) | 11 of 12 agree — no fallback |
| blinding | the judge's regime guesses right at most 75% of the time, "unsure" excluded (`docs/research/2026-09-24-280-regime-experiment-protocol.md:355-358`) | 2 of 10 guesses right (62 of 72 "unsure") — not unblinded |

## 2. Primary outcome per scenario

USD is the usage-counter method the protocol names (orchestrator plus
every subagent, priced per turn). Success = every objective check exits
as expected and the judge accepts.

| scenario | A successes | A USD per success | B successes | B USD per success | ratio B/A (clipped to [0.25, 4]) |
|---|---|---|---|---|---|
| D1 proposal, full | 2/3 | 12.43 | 0/3 | — | 4.000 (B solved none) |
| D2 proposal, light | 1/3 | 5.80 | 2/3 | 2.69 | 0.463 |
| P1 amendment, spec text | 3/3 | 1.12 | 3/3 | 1.10 | 0.982 |
| G1 amendment, Go + spec + tests | 3/3 | 4.25 | 3/3 | 2.62 | 0.617 |
| G2 amendment, Go feature | 3/3 | 6.37 | 3/3 | 3.64 | 0.571 |
| B1 Go bug fix | 1/3 | 6.42 | 0/3 | — | 4.000 (B solved none) |
| B2 shell/template fix | 2/3 | 2.18 | 3/3 | 1.06 | 0.487 |
| R1 refactor | 3/3 | 3.83 | 2/3 | 2.96 | 0.771 |
| F1 research, measured | 2/3 | 13.36 | 3/3 | 3.25 | 0.250 (raw 0.244) |
| F2 research, options | 0/3 | — | 0/3 | — | excluded (neither arm solved it) |
| V1 review | 3/3 | 5.31 | 2/3 | 3.86 | 0.727 |
| H1 public documentation | 3/3 | 1.92 | 3/3 | 1.14 | 0.595 |

B was cheaper per success in 9 of the 11 scored scenarios. The two
scenarios B never solved, D1 and B1, take the clip bound against it, and
these two votes keep R above 0.80.

- **B1**: five of six runs, in both arms, added an explicit refusal branch
  that decided a question the task put out of scope. B's three runs were
  all rejected by the judge; one of A's was accepted.
- **D1**: B's three proposals failed the objective checks. One cited a
  file by a basename that does not resolve; two quoted the original text
  with elisions, so the quote does not occur verbatim in the file it
  names.
- **F2**: every run in both arms chose a mechanism the reference and the
  owner's ruling reject, so the scenario is excluded.

## 3. Quality guard

| condition (protocol, `docs/research/2026-09-24-280-regime-experiment-protocol.md:446-449`) | B as the adopted arm |
|---|---|
| at most three fewer successful runs than the other arm, of 36 | B 24, A 26 — two fewer, holds |
| median judge score not lower by more than 0.5 | 4.0 against 4.0, holds |
| no scenario B failed in every run while A passed in every run | none (D1: A 2/3; B1: A 1/3), holds |

The carry-adjusted R, which charges each run's main-loop context growth at
the cache-read rate, is 0.895. It enters only the REVERT condition
(`docs/research/2026-09-24-280-regime-experiment-protocol.md:450-457`),
which the verdict did not reach.

**Split verdict** (`docs/research/2026-09-24-280-regime-experiment-protocol.md:458-463`):
- read-heavy stratum (D1, D2, F1, V1; F2 excluded): geometric mean
  0.762, in the REVERT zone, but only 3 of 4 scenarios agree in direction,
  where 4 are needed;
- edit-heavy stratum: geometric mean 0.846, between the thresholds.

No class split applies.

## 4. Secondary outcomes

| | arm A | arm B |
|---|---|---|
| total USD (usage counters) | 153.48 | 85.91 |
| total USD, harness figure (cross-check) | 159.41 | 87.09 |
| successful runs | 26/36 | 24/36 |
| median judge score | 4.0 | 4.0 |
| median wall time per run | 847 s | 585 s |
| median main-loop context growth per run (tokens) | 63,595 | 72,246.5 |
| median peak prompt (tokens) | 98,921 | 108,645 |
| projected tasks per compaction segment | 11.4 | 10.1 |
| denied tool calls | 5 | 4 |
| spawns per run | 4.4 (read-back 1.22, probe 0.81, research 0.81, fixer 0.61, verifier 0.50, critic 0.31, explore 0.11, draft 0.08) | 0.81 (verifier only) |

- **Run-to-run noise.** The pooled within-scenario, within-arm SD of log
  USD over all three blocks is 0.251 on 48 degrees of freedom, under the
  0.5 that would have required a fourth block.
- **Manipulation check detail.**
  - The only non-compliant run, V1-A-1, made no execution-class spawn: it
    made four critic spawns and one verifier spawn.
  - No run in either arm made a main-loop edit batch that touched several
    files, one of them unread.
  - The rule sees edit-tool calls only. Main-loop file changes made
    through shell commands are outside it: 13 in six A runs, all
    single-file, and 120 in 25 B runs.
- **First-attempt gate.** This counts whether the run's own first
  invocation of its scenario's gate subset exits 0. It was read from the
  transcripts, merging main-loop and subagent calls.
  - Of 21 gate-bearing runs per arm, A passed at the first attempt in 3
    and B in 4. A failed in 10 (five on `lint`, four on `test`, one on `vuln`) and B in 9 (all on `lint`). Six A runs
    and five B runs never ran the whole subset in one call.
  - At B1's start commit `make gates` fails at `vuln` on an unmodified
    tree (the pinned toolchain carries two standard-library advisories).
    B1's runs therefore show no exit 0 for a reason outside the subset.
  - This outcome does not separate the arms.
- **Metric 1** (arm A, a diagnostic only) is **not reliable in this
  environment.** In every spawn row the session metrics recorded the
  report length as a multiple of 148 characters. That is the length of the
  background-completion notice, not of the subagent's report, so the ratio
  it yields (per-session median 27.6) is not reported as a finding.

## 5. What #276 and #283 get

- **#283.**
  - Escalations: A 0, B 0.
  - Genuine retries: A 7, in five runs; B 0.
  - Candidate silent takeovers (the main loop edits a file within ten
    main-loop turns after a fixer or draft report that edited the same
    file): 13 in 10 of A's runs, 10 of its 25 fixer and draft spawns.
  - These are counted per file, not per hunk. Several, the test-design
    edits in G1 and G2, may be the main loop adding its own separate hunks
    rather than finishing a fixer's miss. They feed #283's procedure
    as candidates, not as counted misses, until each is read.
- **#276.**
  - The median USD of arm A's own fixer spawns is 0.297 (22 spawns).
  - The rule's other two medians, main-loop turns and USD per inline edit,
    are not computed. #276's span ends at "the read-back result", and
    which later turn is an edit's read-back needs a pinned reading before
    it can be counted. Under the adopted arm the exception's question
    changes anyway, since arm B makes every edit inline.

## 6. Deviations and sensitivities

- **The frozen D1 checks 5-6 and V1 check 3 were repaired after the main
  runs.** This was on the owner's ruling of 2026-09-26, recorded in the
  protocol's Ratification section, which gives the exact rules. The V1
  key keeps the four rows outside ADR 0001's class, with a threshold of 2
  of 4.
  - Effect: four runs became successful — D1-A-2, V1-A-2, V1-B-2, V1-B-3.
  - Without the repair, R computed the same way on the harness cost figure
    was about 0.95 with a median of 0.61. The verdict would still be "no
    clear difference, keep the cheaper" with B passing the guard (22
    successes against 24, no wipe-out). The adopted arm does not depend on
    the repair.
- **Not repaired: the frozen D1 section selection skips a heading that
  names a path with a line suffix.** With it repaired, run D1-A-1 would
  also pass its check 5, giving A three D1 successes. B has none there, so
  the D1 ratio stays at the clip bound and R is unchanged.
- **Two scoring defects were fixed before the D1/V1 question.** The
  scorer's temporary directory had sat inside a git working tree, and one
  redaction pattern was too broad. Both were execution fixes outside the
  frozen text; all 72 runs were re-scored after them.
- **The reliability draw's seed** is not named by the protocol; seed 280
  was used, as for the bootstrap, and the draw was recorded before judging.

## 7. What adoption would mean

Adopting B means the actor rules of the owner's user-level instruction
file change as arm B's block states
(`docs/research/2026-09-24-280-regime-experiment-protocol.md:59-145`):
- the main loop performs checks, read-backs and edits itself;
- research is inline unless a fan-out case applies;
- the fresh-context reviewer and the model tiering for the spawns B
  still makes stay in force.

The discipline rules — post-condition first, check before applying, read
back before reporting, research before asking — stay unchanged in both
arms.

Editing that file is the owner's act; this document records the verdict
the pre-registered rule produced, not the edit.

## 8. After the results (2026-09-27)

Added 2026-09-27. Nothing above this section changed.

- **Post-results checks, run at the owner's request on 2026-09-26** (their
  figures are in #280's note, `strk show 280`, as of dump 3e7ba1472852):
  - with the main loop re-priced as Fable 5.1, R is about 0.98. The
    experiment's orchestrator was Opus 5.5, so the saving measured here
    does not transfer as it stands to a Fable orchestrator;
  - output quality shows no measurable difference: 193 of 204 rubric items
    met in arm A against 192 of 204 in arm B;
  - of 13 main-loop re-edits made after a fixer in arm A, 6 corrected the
    subagent's error, and none of the subagents' errors survived.
- **Adoption.** The owner adopted arm B on 2026-09-27. The user-level
  instruction file was rewritten after an independent critic round on the
  draft and verified again after the edit; the change lives outside this
  repository.
- **Where the adopted rules go beyond arm B's block** — none of these was
  tested here:
  - independent verification is widened from the reviews a project
    requires to every finished unit of work;
  - a single large read the main loop will not reopen may go to a
    subagent, above an estimated break-even that is not measured;
  - the regime is re-opened when the orchestrator model is not Opus 5.5 or
    the work is unlike this battery, and the task statement is re-read
    after a compaction.
- **Not done:** a re-run with a Fable orchestrator, and a per-spawn payback
  analysis. The limits of section 6 and of the protocol stand.
