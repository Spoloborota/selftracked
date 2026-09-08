<!-- Filed 2026-09-05 from a private working note of 2026-09-04; content dated as in its header. -->
# Findings: review depth chosen by object class (evidence for a D-EP7 amendment)

Date: 2026-09-05. Read-only research; no tracker writes, no round run for it. Sanitised public edition of a private working note of 2026-09-04 plus an independent second opinion of the same date; where they differ the second opinion is followed and the difference is stated.

## Question

D-EP7 already sizes a review by change class (`docs/v0-execution-plan.md:294-306`) and makes the tier a mandatory status field recorded before the work starts (`docs/v0-execution-plan.md:93-94`). Measured here: **on which object classes does an adversarial round catch something serious, on which only cosmetics, and how much serious material would be missed if the tier followed the riskiest object class touched** instead of today's FULL trigger, "anything touching the spec, this plan, the inventory or a published document" (`docs/v0-execution-plan.md:304-306`).

## Method

Three families of past rounds were parsed and classified:

- **A — plugin rounds** (`critic-ledger`): 7 rounds, fix-ledger tables parsed programmatically, 185 findings.
- **B — retired conveyor rounds**: a fixed 2-lens panel per work item, 51 items that actually ran a round, 107 lens reports. This is the clean sample for comparing classes, because the unit is one item under one panel.
- **C — early rounds** predating the plugin, counted only where the document gives per-item verdicts.

The run folders of A and B are untracked, so rounds are named, never cited by path; every `file:line` below points into a tracked file of this repository.

Each upheld finding was classified against one explicit criterion:

> **SERIOUS** — the fix changes executable behaviour, repairs a code defect, closes a security, leak or privacy hole, **or** corrects a **normative contract** (a rule id, a threshold, a refusal text, an acceptance criterion). Unfixed, the program or its binding rules are wrong.
>
> **COSMETIC** — the fix changes only wording, a quotation, a stale number in prose, a typo, a comment, formatting or a cross-reference. Unfixed, a reader is misled but nothing executable or normative breaks.

Six classes were used: `go-code`, `spec-contract`, `spec-wording`, `docs`, `tracker-records`, `hooks-scripts`.

## 1. Finding rate by object class

Family B, 51 work items, one class per item:

| Object class | Items | Raised | Upheld | **Serious** | **Serious / item** |
|---|---:|---:|---:|---:|---:|
| `hooks-scripts` | 2 | 21 | 16 | **10** | **5.00** |
| `docs` | 4 | 40 | 19 | **6** | **1.50** |
| `spec-contract` | 41 | 421 | 164 | **53** | **1.29** |
| `go-code` | 3 | 16 | 14 | **2** | **0.67** |
| `spec-wording` | 1 | 5 | 4 | **0** | **0.00** |
| `tracker-records` | 0 | — | — | — | — |

Family B totals: 503 raised, 217 upheld, 18 refuted, **71 serious**, 146 cosmetic. Family A: 185 raised, 146 upheld, 39 refuted (21%), **87 serious**, 59 cosmetic. Family C yields ≈75 serious upheld where per-item verdicts exist (≈57 `go-code`, ≈10 `spec-contract`, ≈8 `docs`).

What the numbers do and do not support:

- **`hooks-scripts` is the highest-yield class** (5.00 serious per item, an order of magnitude above the median). Both items were expensive: a guard hook, 7 serious of 11 raised; a check script, 3 serious. A plugin round found the same shape in a `Makefile` recipe interpolating a variable into a shell unquoted — a value containing a semicolon split into a second command. "Code" read as "Go only" excludes exactly this class.
- **`docs` = 1.50 averages a non-uniform class.** Five of its six serious findings sit on one object, `docs/v0-test-design.md`, which is not prose but a normative catalogue of expected refusal texts and coverage. The three ordinary prose items produced 1 serious finding between them.
- **`go-code` = 0.67 does not mean code is safe without a round.** Class is confounded with size: conveyor go-code items were tiny point edits, while the two plugin implementation rounds over whole commit ranges produced 24 serious findings between them (10 and 14).

**The leak class exists only in prose and is caught only by a round.** All five leak/disclosure findings in the corpus (four in one documentation round, one in a story-close round) sit on prose objects — none in code, schema or scripts. The repository's blocking pre-commit leak scan existed from 2026-07-25 and did not catch them: it scans staged lines for a few mechanical classes and documents in its own header that the semantic publication judgement is out of its scope. Sixteen serious findings of the prose/scripts classes were then checked one by one against the whole automatic net — `make gates` (`Makefile:181`), the `verify` rules, the hooks — and **all sixteen were caught by the round and by nothing else**. Contributing facts: markdown table shape is checked in exactly one file (`scripts/check-test-design.py:430-431`) while the two real findings of that kind sat in `docs/stage-openings/`; nothing checks how a tracked document renders; nothing checks that a prose claim about the tracker database is true; the register-completeness check was retired at S10 and is not in `make gates` (`Makefile:174-175`).

## 2. Declared tiers versus rounds actually held

Tier declarations across `openspec/changes/`, re-measured for this document: **100 FULL, 1 MEDIUM, 0 LIGHT**, out of 101 proposals naming a tier, over **144** `proposal.md` files. (The tally was corrected on 2026-09-08 from 98 FULL: the original measurement matched the tier word only on the same line as `review tier` and so missed two proposals whose declaration wraps across two lines; a per-file, wrap-tolerant count returns 100, which reconciles with the 101 denominator.) Rounds that left a run folder on disk: **7** plugin plus **14** conveyor = **21**. **No proposal cites the path of any round.** Amendments arrive in bursts (29 in one day, 22 in another, 19 in a third); exactly one day in the history has the shape "one amendment, one full round".

So the declaration says a full review per amendment while the practice was batched, and nothing records the gap. The gradation degenerated structurally, not by oversight: its own FULL trigger — "anything touching the spec, this plan, the inventory or a published document" — covers **every** amendment by definition, since an amendment touching nothing normative would not be an amendment. That is why LIGHT was never chosen. Note that D-EP7 does not equate FULL with a large fan-out: FULL there is "verification commands, a fresh-context reviewer, and the full review checklist"; the equation FULL = plugin round was introduced locally for two batches of one epic (`docs/v0-refactoring-testing-spec.md:377-394`).

## 3. Simulated loss under the two candidate readings

Method: replay the measured corpus, drop the rounds the candidate policy would not have held, count the serious findings inside them. It assumes a dropped round would have found exactly what it did find, and says nothing about rounds never held.

- **Tier by object class, at work-item level.** Items of class `spec-wording` or ordinary prose `docs` lose their round: 1 + 3 = **4 of 51 items (8%)**, saving 8 critic spawns. Serious findings missed: **1 of 71 (1.4%)** — one finding on one of the three prose items.
- **"Documents out of rounds"** — the same idea read as excluding whole documents. Two plugin documentation rounds would not have been held: **32 of 87 serious findings (37%)**, including **all five leak-class findings**, which by §1 are caught by no gate, no test and no hook.

The asymmetry is the core result: one prose sentence clarifying the spec does not earn a round (0 serious measured); a whole prose document about to go to a public remote earns one unconditionally, because the leak class lives only in prose and is found only by a round.

A third policy — one round per story — is **not measurable from this data**. The conveyor piles already were story-sized batches, yet the round ran per item inside the batch (51 items → 107 lens reports), so batching saves orchestration, not critics. Whether one panel reading 18 amendments at once finds what 18 panels found needs an experiment never run; the dilution risk is plausible and unmeasured.

## 4. The one round measured end to end

The single round with plugin-recorded metrics is the one held on a single amendment (2026-08-31): **5 lenses, 9 agents, wallclock 2591 s = 43.2 minutes**, 8 fixes verified as landed, 11 findings refuted with reason, 1 accepted residue. It is the only execution of the literal "one amendment, one round" policy and gives the **worst signal of all seven plugin rounds**: 58% of findings refuted against 32% for the next-worst, and 4 serious findings for 9 agents — of which one was a real user-facing defect, one a test-honesty defect, and one came from the verifier rather than a critic.

A MEDIUM round as described in §5 is 2 lenses plus the fixer/verifier tail; on that same amendment it projects to roughly **2-3 agents instead of 9**, at comparable yield per critic (0.63 serious per critic in the conveyor's 2-lens panels against 0.80 in the plugin's larger ones — same order). The plugin writes `tokens: null` for every lens span, so it measures no cost of its own; the private note's dollar estimates were reconstructed from local transcripts, and the second opinion showed that reconstruction's absolute token sums were double-counted, so no monetary figure is carried into this document.

## 5. What the evidence supports

Stated as what the measurements support, not as a decision; the ruling belongs to the amendment that cites this document.

The evidence supports repairing D-EP7 rather than inventing a scheme: the three tiers, the record-before-work rule and "uncertainty resolves upward" are already written (`docs/v0-execution-plan.md:294-297`). What the data asks to change is the trigger, so the tier follows **the riskiest object class touched**:

- **FULL — fan-out round, 5 lenses** (domain correctness, amendment-diff or test integrity, citation accuracy, security-and-leak, gitignored-paths) for: executable code — Go **and equally** `Makefile`, hooks, shell and python scripts, the highest-yield class at 5.00 serious per item; the database schema or its version; a security boundary (untrusted input, subprocess, paths, symlinks, echoing external values); **any document going to a public remote, as a whole document before publication**; a story or epic close; and any object a reviewer has already found a defect in once, which D-EP7 already requires.
- **MEDIUM — 2 lenses**, one domain lens plus the standing security-and-leak lens, for an amendment changing a **normative contract** — a rule id, a threshold, a refusal text, an acceptance criterion — touching neither code, nor schema, nor a published document. This is precisely the panel measured at 1.29 serious per `spec-contract` item.
- **LIGHT — no fan-out**: `make gates` plus the standing lens carried by the orchestrator, which `.claude/critic-lenses.md:39-40` already permits on a small change (and `:69-70` already states that a single-text pre-check is not a round and records nothing). Applies to prose clarification changing no rule, threshold, refusal text or acceptance criterion — the `spec-wording` class, measured at 0 serious findings. (Noted 2026-09-08: this bullet is the recommendation as it stood, not the rule in force. The tier as ruled and installed reads differently — `.claude/critic-lenses.md:21` gives the LIGHT row as "no round: the pre-commit checks plus the lead agent's own read", the pre-commit checks rather than a `make gates` invocation.)

Two conditions the data attaches to that saving:

1. **A sweeping pre-publication round.** Once per story close, one FULL round with the security-and-leak and gitignored-paths lenses over *all* changed tracked prose documents together. All five leak-class findings came from exactly this shape of round, and it is what replaces the per-amendment rounds being dropped.
2. **The tier must become verifiable.** Today 100 FULL declarations are backed by nothing (0 references to a round from any proposal; the count corrected 2026-09-08 from 98, a same-line-only tally — see §2). A tier in a proposal should carry either the round's identifier or an explicit "LIGHT — no round required, basis: `<class>`". Without that the gradation degenerates again, downward this time.

Formally this is a revision of D-EP7 and travels the amendment flow (`.claude/CLAUDE.md:21`); it also touches `docs/v0-refactoring-testing-spec.md:377-394` if the scope exceeds phase 4, the standing lenses in `.claude/critic-lenses.md`, and non-negotiable 5 (`.claude/CLAUDE.md:45-51`). No accepted ADR governs review depth — neither document in `docs/decisions/` decides it — so nothing is superseded, though a change of this weight is naturally recorded as a new ADR.

## Limits

1. **Object size is confounded with object class.** Conveyor `go-code` items yielded 0.67 serious each; plugin rounds over whole commit ranges yielded 12 per round. The ranking is valid for "one work item" and cannot be transferred to "a whole commit range" without that caveat. Not fixable after the fact.
2. **Small samples at the edges.** `spec-wording` is **1 item**, `hooks-scripts` **2**, conveyor `go-code` **3**. The extremes (5.00 and 0.00) rest on two observations and one respectively.
3. **The serious/cosmetic split is a judgement.** The criterion is stated above and applied uniformly, but borderline cases were decided by one reader; another careful reader would move several findings.
4. **Duplicates are not everywhere collapsed.** Some family-A findings are marked duplicates of others; after deduplication the family-A serious total drops by roughly 3-5 of 87.
5. **Round execution cannot be audited.** Run folders are untracked, 21 exist on disk against 100 FULL declarations (corrected 2026-09-08 from 98, a same-line-only tally; see §2), and no proposal names a round. That a declared FULL always meant a real round cannot be established from the repository — a limit of the audit, not an accusation.
6. **Rounds produce gates, not only findings.** Two checks now in `make gates` were created after rounds on the same subject; fewer rounds means the automatic net that later makes rounds unnecessary grows more slowly.
7. **The plugin's "profile" is a different stage, not an alternative tier.** The plugin's own planning documents describe a round profile L/M/F scaling batching, verification passes and owner gates — but it is selected *after* the full critic fan-out has already run, from the count of confirmed findings, and that fan-out is an invariant no profile switches off. The tier discussed here is chosen *before* any critic runs, from the object class, and its LIGHT state means no round at all — a state the profile scheme does not have. The two compose; they do not substitute.

Numbers taken from the tracker carry the anchor `as of dump 6a33193453b0`: 144 amendment proposals, 100/1/0 declared tiers (corrected 2026-09-08 from 98/1/0, a same-line-only tally; see §2), 78 stories in the tracker at that dump (the private note's story-level counterfactual used the 70 stories current on 2026-09-04).
