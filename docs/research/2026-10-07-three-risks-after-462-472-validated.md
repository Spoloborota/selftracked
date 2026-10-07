# Three architectural risks named after the #462/#472 batch: validated

Date: 2026-10-07. The batch closing round #461's follow-ups (spec 3.190
and 3.191, test design revision 105; outcome
`docs/research/2026-10-07-462-472-critic-round-outcome.md`) named three
risks outside its scope. Each was put to a separate researcher under the
owner's standard — establish first whether the risk is real and how much
it matters, prefer the cheapest proportional cure, accept or defer where
a cure costs more than the risk — and the session re-checked each key
claim. Nothing is implemented by this document.

## 1. Row texts of the test design drift from their tests — ACCEPT

Real: `scripts/check-test-design.py` checks the revision number, the
"As of revision" line and the counts, not row text. Rare: of the seven
revision paragraphs that amend rows in place
(`grep -c 'amended in place' docs/v0-test-design.md` prints 7), only
revision 105 corrects rows that had drifted from their tests (TC-REG-25,
TC-SCAF-60, TC-SCAF-62); the others follow specification changes. No
tool reads row prose, no wrong test or fix traces to a stale row, and the
closing critic round caught the drift. A guard on meaning is not
mechanical; the one cheap mechanical check (every test-cited case id
exists as a row) tests something else, and any script change takes a
FULL round. Revisit only if a second row-against-test drift appears after
v0.1.0.

## 2. The approval-record sentence kept in three homes — ACCEPT

Real: the sentence stands in §14 of the specification and, as one
byte-identical cell, in `README.md` and `plugin/README.md`; nothing pins
it. Not cheap, contrary to how it was named: the existing fence checks
(`scripts/check-hook-fence.sh`, `scripts/check-settings-fence.py`,
`scripts/check-schema-fence.py`) compare fenced code a machine consumes;
a prose cell would be a new mechanism with a §16 amendment and a FULL
round. No drift so far: the sentence exists since this batch, written by
one amendment into all three homes (`git log -S` finds only its two
commits). The pre-publication sweeping FULL round of
`.claude/critic-lenses.md` §0 rule (a) is the designed catch for prose
drift. Revisit if the sentence is edited again or the sweep finds a
README against specification divergence in a security row.

## 3. The adoption skill's stage 5 and §9 stage 5 unlinked — DEFER

Real: no test reads the adoption skill's stage 5
(`internal/scaffold/content_test.go` pins its stage 6 only). No
divergence so far: both changes of stage 5 (commits `babe934` and
`6c430bd`) edited the specification and the skill together; the defect
round #461 found was shared by both texts, which a phrase pin would not
have caught. The cure is three or four pinned phrases in
`content_test.go`, a test change and therefore a FULL round. Trigger: add
them when a test change already rides the pre-publication sweeping round,
or the first time stage 5 is edited in one of the two files alone.
