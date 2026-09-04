# Adversarial review record — docs/v0-entity-state-reference.md

Revision 1, 2026-07-26.

Status: review record for story S2 of epic `stabilization` (phase 1).
The artifact under review is the spec-derived entity & state reference —
the independent oracle the phase-2 model-vs-code audit will diff against
the implementation. This document records how the oracle was reviewed,
what the rounds found, and how findings were adjudicated; it does not
restate the oracle's content.

## Method

Four adversarial rounds, all under `.claude/rules/critic-protocol.md`, retired
2026-08-13 (the protocol of the time; in favour of the `critic-ledger`
plugin):
every critic ran read-only in a fresh context, was forbidden to run the
tracker binary, enumerated defects with file:line evidence on both sides,
and proposed no fixes. Adjudication (refute-by-default) and every fix
decision stayed with the coordinating agent; fixes were applied by
separate fix-applier agents bound to the same closed input set as the
original author — the specification, the accepted ADR, and the format
authority, never the implementation. The standing security-and-leak lens
rode every round.

- **Round 1** — five parallel lenses: provenance fidelity, completeness
  (spec-first sweep), oracle independence (the one lens allowed to read
  the implementation, to hunt contamination), internal consistency, and
  security-and-leak.
- **Round 2** — two fresh lenses (consistency, provenance) on the fixed
  artifact, plus a mechanical security sweep.
- **Round 3** — one convergence check focused on the regions round 2's
  fixes touched.
- **Round 4** — seven parallel lenses at maximum reasoning effort:
  provenance in three disjoint segments (every mark verified, not a
  sample), completeness, contamination, consistency, security.

## What the rounds found, in numbers

Counts as reported by the critics of each round; severities are the
protocol's (BLOCKER / MAJOR / MINOR).

| Round | Critics | Findings (B/M/m, approx.) | Character |
|---|---|---|---|
| 1 | 5 | 3 / ~25 / ~40 | Missing entities and cells, provenance overclaims, register misuse; no contamination proven |
| 2 | 2 | 2 / ~14 / ~28 | Mostly defects introduced by round-1 fixes |
| 3 | 1 | 1 / 6 / 13 | Partial convergence; two areas still hot |
| 4 | 7 | ~6 / ~35 / ~55 | Deepest pass; register surgery, exit-code discipline, §14 publication surface, one security-class item excised |

Two structural results held across all four rounds: the entity/state
inventory itself was never found incomplete after round 1's fixes (round
4's completeness lens, working spec-first, found no missing entity, no
missing state, and no missing cell), and the contamination lens could not
falsify the oracle's independence — it found the document wrong about the
implementation in ways only a non-reader could be, which is the property
the oracle exists for.

## Adjudication outcomes worth recording

- The registers absorbed most of the correction volume. Final state:
  59 spec-silent entries (two later withdrawn as answered by the spec)
  and 21 tension entries (four withdrawn as misfiled after the cited
  spec text dissolved them). A withdrawal keeps its id and its citing
  text explains it — the register records its own mistakes rather than
  renumbering over them.
- Several tensions the rounds ratified are genuine spec-internal
  conflicts the phase-2 audit inherits as questions, not code defects —
  among them the `--fast` partition's two enumerations, the import
  counts line versus the JSON reader's section set, and the generated
  pre-commit's unconditional staging against §8.4's operator's-choice
  rule.
- Security class: one aggregation-density question (the reference
  consolidates enforcement-limit statements the spec publishes
  dispersed) escalated to the owner as task #90; one scoping question
  about the accepted ADR escalated as task #91; one security-class
  finding introduced by a mid-round fix was excised the same day. Every
  mechanical leak sweep (pilot vocabulary, non-English text, personal
  and machine identifiers, secrets, local-path references) came back
  zero in every round, re-validated by the coordinating agent rather
  than taken from critic reports.
- The recurring failure mode was the fixes themselves: every fix round
  introduced defects the next round caught, including both round-2
  BLOCKERs and round 4's security item. The working conclusion: a
  structural edit to an oracle document is itself review-triggering
  work, and the round sequence should end on a verification pass, not
  on a fix pass.

## Where this leaves phase 2

The oracle enters phase 2 with: full transition tables whose refused
cells carry their specified behavior; a countable silence register the
audit resolves entry by entry (the implementation's answer to a silence
is a ratification candidate, never an automatic defect); a tension
register whose live entries are amendment forks by construction; and a
citation grammar covering every table. The four withdrawn tensions and
two answered silences are precedents for the audit's own discipline:
a claimed divergence dies the same way a claimed tension does — by
reading the cited text.
