<!-- Filed 2026-09-05 from a private working note of 2026-09-04 and a probe of 2026-09-05; content dated as in its header. -->
# Findings: proposal size, and a LIGHT form for wording-only changes (evidence for a D-EP15 amendment)

Date: 2026-09-05. Read-only research; no tracker writes, no round run for it. Sanitised public edition of a private working note of 2026-09-04, an independent second opinion of the same date, and a rule-home probe of 2026-09-05; where the note and the second opinion differ the second opinion is followed and the difference is stated. The size distribution of §1 and §4 was re-measured for this document.

## Question

Non-negotiable 1 (`.claude/CLAUDE.md:21-32`) requires every deviation from `docs/v0-spec.md` to be written as a change proposal, and D-EP15 (`docs/v0-execution-plan.md:84-101`) fixes its four parts: rationale, inline delta, status with the review tier, ratification. Neither states a size, and no size guidance exists in any governing document. Measured here: **what a change proposal actually costs in prose, whether that cost tracks the size of the edit it carries, and what the evidence supports as (a) a LIGHT form for changes that alter no rule, threshold or criterion and (b) a ceiling for the FULL form.**

## Method

- **All-history distribution**: `wc -c` over the 144 tracked `openspec/changes/*/proposal.md` files, re-measured for this document and agreeing with the 2026-09-05 probe.
- **Window**: proposals created 2026-08-29..2026-09-04, enumerated by `git log --diff-filter=A`. The original cost note used a bare `--since=2026-08-29`, which git resolves to the current time of day rather than midnight and so returned 21 proposals; with an explicit boundary the window holds **48 proposals, 2 259 431 bytes**, and **241 commits** (the second opinion re-ran it two commits later and got 243). The corrected figures are used throughout; the 21/0.94 MB pair is an artefact and is not used.
- **Class per proposal**, mechanical and re-derivable: for each proposal the *applying commit* is the commit whose message names it and which changes `docs/v0-spec.md` by the most lines. **(b) contract/behaviour** — that commit changes at least one `*.go` line; **(c) obligation** — no Go but `docs/v0-test-design.md` changes; **(a) pure wording** — neither. The justification is this document's own judgment and rests on no cited source: an obligation materialises as a test-design row and behaviour as code. (Until 2026-09-08 this sentence cited `docs/v0-execution-plan.md:57`; that line is a table row about silent spec↔code drift and states nothing of the kind, and no tracked document states the criterion, so the citation is dropped rather than replaced.)
- **Spec-edit size**: lines of `docs/v0-spec.md` changed in the applying commit.
- Round material and the private note are untracked; every `file:line` below points into a tracked file of this repository.

## 1. The proposal grew; the edit it carries did not

Median `proposal.md` by month of creation:

| Month | n | Median bytes |
|---|---:|---:|
| 2026-07 | 64 | **2 883** |
| 2026-08 | 67 | **39 680** |
| 2026-09 | 12 | 36 662 |

That is **×13.8 between July and August**. Over the same period the spec edit inside the applying commit did not move: median **48 lines** across all history against **45.5 lines** in the window. Per line of spec changed, the window writes about **946 bytes** of proposal against about **510** for the history as a whole.

All-history distribution over the 144 tracked proposals (re-measured, total 2 967 564 B): **min 1 288 B, median 5 280 B, max 102 285 B**. The three smallest are `openspec/changes/dod-shape-is-authoring-convention/proposal.md` (1 288 B), `openspec/changes/instance-scoped-events-and-r8/proposal.md` (1 634 B) and `openspec/changes/pre-authorized-amendment-cadence/proposal.md` (1 671 B) — all four-part proposals of the required shape. The window's own median is **47 381 B**, nine times the all-history median.

The conclusion the numbers force: the cost driver is not the number of proposals and not the size of the change, it is the prose written per change.

## 2. Wording-only proposals are few, and the proposal was never the detector

Of the 48 proposals in the window, **4 are class (a)** — pure wording, no Go and no test-design row: `bare-files-are-the-flow-not-the-fallback`, `the-payload-grows-with-the-active-epics-by-design`, `import-fidelity-is-audited-not-assumed`, and `the-tracker-arrives-as-a-plugin` (the last still a draft, never applied). Across all history class (a) is 64 of 144 proposals and 441 899 B, **14.9 %** of proposal prose; in the window it is 118 501 B, **5.2 %**.

Four cases of spec-code divergence are recorded in the history, all read: `load-prose-matches-load`, `import-prose-matches-the-landed-door`, `worklog-add-prose-matches-the-verb`, `landed-code-clears-its-riders`. **Zero of the four were caught by the proposal document.** They were caught by a spec-fidelity critic at a stage close, by a critic round, and by the code landings themselves. In all four the proposal was the *carrier of the repair*, not the detector. Three of the four were class (a); the fourth, `load-prose-matches-load`, reads like pure prose repair and turned out to need a Go edit — which is why the boundary matters (§5).

Two boundary readings from the same corpus:

- `openspec/changes/landed-code-clears-its-riders/proposal.md:16` says of itself "Delta, six sites, wording only — no rule content changes", yet the mechanical criterion files it as (b) because its applying commit bundles three unrelated tasks and 208 Go lines. Bundling therefore **overstates (b) and understates (a)** by an amount this method cannot recover.
- `openspec/changes/worklog-add-prose-matches-the-verb/proposal.md:12` states that neither of its edits changes behaviour, "both state what the verb has always done" — yet before it, the spec named two refusals instead of three and implied a flag was legal where it is not. Behaviour did not change; **what a reader was entitled to rely on did.**

## 3. What inflates a proposal, and the tier that was never chosen

Declared tiers over the 144 proposals: **100 FULL, 1 MEDIUM, 0 LIGHT** out of 101 naming a tier (the private note's earlier pass read 91 FULL of 93; the second opinion's 98/1/0 was followed here and agreed with the companion research, and both were corrected on 2026-09-08 to 100/1/0: that tally matched the tier word only on the same line as `review tier` and so missed two proposals whose declaration wraps across two lines, where a per-file, wrap-tolerant count returns 100 FULL and reconciles with the 101 denominator). So the tier records no size signal at all: essentially every proposal declares the heaviest tier, including the 1 288 B one.

LIGHT already exists in D-EP7 — "verification commands only, no reviewer. For changes that cannot alter behaviour or a published claim" (`docs/v0-execution-plan.md:299-300`) — and is unreachable, because the same section makes FULL "mandatory ... for anything touching the spec" (`docs/v0-execution-plan.md:304-306`), and a proposal that touched nothing in the spec would not be a proposal. That is why LIGHT was chosen zero times.

On what fills the bytes, the evidence is indicative rather than measured: the largest proposals restate the research and the evidence they rest on inside themselves rather than citing it, and reproduce material the four required parts do not ask for. D-EP15 already forbids the parallel tree (`docs/v0-execution-plan.md:99-101`), and no `tasks.md` or `design.md` was found; the growth is inside `proposal.md` itself. No count of "bytes of restated evidence per proposal" was taken, so this is a reading of the largest files, not a measurement.

## 4. What the evidence supports

Stated as what the measurements support, not as a decision; the ruling belongs to the amendment that cites this document.

**The LIGHT envelope — 4 KB.** A proposal carrying only the four required parts for a wording change fits well inside it: the three smallest real proposals are 1 288, 1 634 and 1 671 B, and July's median of 2 883 B produced proposals of the same purpose and the same spec delta as August's 39 680 B ones. 4 KB leaves roughly a factor of two of headroom over July's median and still admits **58 of the 144 existing proposals (40 %)**. It should be read as an envelope for the LIGHT *form*, not as a promise that every wording change fits: the four class-(a) proposals of the window are 39 680, 35 968, 32 535 and 10 318 B, so every one of them would have to be rewritten to qualify.

**The FULL ceiling — the evidence sizes the choice but does not make it.** The distribution supports no natural cut: it is smooth, and every candidate value is a policy choice about how much prose a large amendment may carry. Counts over the 144 tracked proposals:

| Ceiling | Proposals above it | Share above | At or below |
|---|---:|---:|---:|
| 8 KB | 64 | 44 % | 80 |
| 12 KB | 57 | 40 % | 87 |
| 16 KB | 56 | 39 % | 88 |
| 24 KB | 53 | 37 % | 91 |
| 32 KB | 47 | 33 % | 97 |

The shape worth noting is the flat stretch: between 12 and 24 KB the count above barely moves (57 → 53), so any number in that band excludes nearly the same set, while 8 KB adds seven more and 32 KB releases six. **The number is the owner's to choose.**

What the evidence does support independently of the number is a criterion: **a proposal does not restate the evidence inside itself.** Research, measurements and options analysis live as dated documents under `docs/research/` and are cited by path and line; the proposal carries rationale, delta, status and ratification. This attacks the measured driver — prose per line of spec, 510 → 946 bytes — rather than the 5.2 % that a wording exemption would attack.

## 5. Making the class verifiable

The tier is already the system's own named blind spot: `docs/v0-execution-plan.md:394-397` records "(c3) **review tier selection** — a judgement the accounting gate cannot see; under-selection is the tier system's own failure mode, guarded only by recording the tier before the work and resolving uncertainty upward". A size class self-declared by the author widens that hole from "how much review" to "how much document". `load-prose-matches-load` is the standing proof that "wording only" can be wrong on inspection.

What the evidence supports is the same guard the existing tier has, plus a mechanical one the existing tier lacks:

1. **The class is recorded before the edit**, in the proposal's status part, exactly as D-EP7 already requires of the tier (`docs/v0-execution-plan.md:294-297`).
2. **The class is named in the applying commit's title**, so it is visible without opening the proposal.
3. **A post-hoc mechanical check**: an applying commit of a LIGHT proposal that touches `*.go` or `docs/v0-test-design.md` proves the class was wrong; the change is a deviation and is redone in the FULL form. This is a one-line check against the same commit, and it is precisely the shape that would have caught `load-prose-matches-load`.

The boundary the classification uses should be **"nothing a reader may rely on"** — no Go line, no test-design row, no refusal text, no exit code, no field name, no sentence a consumer of the spec could have acted on — and not "no behaviour change", for the reason `worklog-add-prose-matches-the-verb` demonstrates in §2.

Formally this revises D-EP15 and, for the "anything touching the spec" trigger, D-EP7; it travels the amendment flow (`.claude/CLAUDE.md:21-32`). It composes with, and does not substitute for, the review-depth findings filed the same day in `docs/research/2026-09-05-review-depth-by-object-class.md`: that document sizes *the review*, this one sizes *the document*.

## Limits

1. **Class is mechanical, not read.** 144 proposals were classified by their applying commit, not by reading them. Bundling demonstrably misfiles wording changes as (b); the true class-(a) share is higher than 14.9 %, by an unmeasured amount. The window's "4 of 48" is a lower bound.
2. **The window is 5.5 days and 48 proposals.** The ×13.8 median jump is measured across two months of a single project's history; nothing here establishes why it happened, and the cause was not investigated.
3. **"What inflates a proposal" is not measured** (§3) — no byte accounting of restated evidence exists. It is a reading of the largest files.
4. **The value of review on class-(a) proposals is measured only by proxies** — later edits to the proposal, and mentions of its name in round material — and those proxies conflate "a round found a defect in it" with "a round wrote it". The count of class-(a) proposals where review demonstrably found nothing (14 of 64) is therefore a lower bound on the safe set, and the upper bound of 50 is not credible.
5. **No monetary figure is carried.** The private note's dollar estimates were reconstructed from local transcripts and the second opinion showed that reconstruction double-counted; nothing derived from it is used here.
6. **The ceiling percentiles are all-history**, so they mix July's small proposals with August's large ones. A ceiling chosen from them will exclude a larger share of *recent* proposals than the table's percentage suggests.
7. **Not measured:** whether a shorter proposal is a worse proposal. No case is known where a defect was caught by prose that a 4 KB form would have removed — but no case is known where one was caught by the proposal document at all (§2), which is a weaker statement than it looks.

Numbers taken from the tracker carry the anchor `as of dump 6a33193453b0`; the size figures are measured from the tracked files at that commit: 144 proposals, 2 967 564 bytes, 100/1/0 declared tiers (corrected 2026-09-08 from 98/1/0, a same-line-only tally; see §3).
