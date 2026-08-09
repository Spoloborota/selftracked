# S4 test-case design — five-critic review and verification

Date: 2026-08-09. Story: `stabilization` S4 (phase 3, epic criterion 4):
design the test cases over the state space the oracle models. The
deliverable is `docs/v0-test-design.md` (revision 1): 1564 cases across
28 section prefixes — 1307 `contract`, 47 `pending`, 181 `char`, 29
`regression` — derived from `docs/v0-entity-state-reference.md`
(Revision 2), the two phase-2 divergence audits, and the adjudicated
defect tasks, under nine explicit pruning rules (P1–P9). Its gate is
`scripts/check-test-design.py` (existence, English-only, six-cell rows,
provenance patterns, id uniqueness), run beside `make gates`.

## How the document was authored

The framework — the four case classes with the both-truths inheritance,
the pruning rules, the citation contract — was designed first; nine
section authors then derived the case tables in parallel, each from its
assigned oracle range, barred from the Go source (the design derives
from the model, not from the code) and bound to a fixed output contract.
Register coverage was computed by script at assembly: all 52 live `SS-n`
entries are cited, 13 of 14 live `T-n` are pinned, T-3 is the one
deliberate exclusion. Questions the authors met that sit in neither
register were filed as task #138 rather than absorbed. One arithmetic
correction surfaced during authoring: the ranges #93–#98, #101–#123
hold 29 tasks, not the 28 the story's consumes line counted — the audit
counted 28 adjudicated defects and listed the #98 bundle beside them;
the regression table carries 29 rows, one per task.

## Review method

Five fresh-context, read-only critics ran in parallel per the critic
protocol, on a scratchpad copy of the tracked tree: oracle-and-citation
fidelity (283 rows verified row-by-row against the oracle and the
tracker, the rest by targeted greps), coverage completeness (thirteen
transition tables reconciled cell-by-cell; the register-coverage claim
re-derived; every §12 pruning row read skeptically — the wrongly-pruned
check the story's DoD demands), case-class discipline (all 179 char and
1305 contract rows swept mechanically; the routed-task population
reconciled 10/10), internal consistency (the gate script re-run;
cross-references resolved exhaustively; preamble arithmetic recomputed),
and the standing security-and-leak lens (publication cleanliness with
commands attached — no non-English text, no machine-identifying data, no
secrets, no gitignored-path references; and the fail-open honesty check:
no row asserts a security property as holding today that the reference
says is not in the shipped binary).

## What the critics found (17 findings, all adjudicated, none refuted)

Fifteen distinct defects (two cross-lens duplicates): a phantom
cross-reference crediting #130 with a regression row that by
construction cannot exist (two passages); #104 counted in both the
pending and regression populations, contradicting the document's own
class boundary within four lines; two today-truth rows classed
`contract` on an audit-only anchor against the document's own anchor
rule; a twice-made "(see §12)" promise with no §12 row behind it; a
seventh verb riding the dispatcher sample while the roster fixed six,
with the pair denominator resting on the roster; the §12 pruning of the
resolution-walk paragraph justified by a rule the document applies
selectively elsewhere (fixed by covering the paragraph instead — three
new TC-INST cases); two register multiplicities used without the
declaration the pruning rules require; the §1 citation grammar stating a
narrower ground set than the gate accepts; two free-prose targets and
one malformed one; a missing #135 tag on the one row that pins today's
R12 blind spot — the only fail-open task whose today-pin was
untraceable by task id; and an unstated today-bound on the unknown-key
door's length dimension.

## Fixes and verification

Fixes landed as two targeted batches by a separate fixer agent (commits
255041b, 095f2fc), each finding against a readiness criterion written at
adjudication, before any fix. An independent fresh verifier re-derived
every fix from the current tree against its criterion: 15/15 LANDED,
both duplicates discharged via their primaries, all 28 deleted lines of
the two batch diffs judged with zero fix-loss, the §13 counts and the
dispatcher arithmetic re-derived by script, and a fresh leak sweep
clean. The programmatic recount closed the ledger at 17 of 17 rows
terminal, zero non-terminal; the second clean pass was skipped under the
soft threshold (17 findings < 20). No finding required an owner
signature: nothing was accepted as residue and nothing was ruled a
security-class defect — the security lens's findings were traceability
gaps in the design document, fixed and verified like the rest.

## Where the round's raw material lives

Verbatim critic and verifier reports, the fix ledger, and the
deleted-line pre-pass stay in the local unversioned holding for this
round (under `work/local/`), out of the repository by the salvage rule.
This document is the round's tracked record.
