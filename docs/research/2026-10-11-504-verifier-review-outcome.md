# #504: verifier review outcome

Date: 2026-10-11. Task #504: the citation step refuses a line citation of
the specification in the living set, as the full amendment
`living-files-cite-the-spec-by-section` (spec rev 3.221). Grounding:
`docs/research/2026-10-11-390-revision-history-validation.md` lines 8
and 25.

## Ruling taken while applying

Ruled by the session on the owner's delegation (2026-10-11): unapplied
proposals are outside the rule. The first run of the new rule on this
repository failed on 13 line citations of the specification, all in the
one unapplied proposal, `the-hook-prints-the-contract-sections`, all
written at commit b810d90 (`git blame`), and two checked against that
commit's specification said what the proposal means. Pinning them to that
commit was tried and pushed the proposal to 16,477 bytes, 93 over its
full-class ceiling; `openspec/README.md` ("Before text") already has the
applier re-find a proposal's target at HEAD before it is applied. The
pinning was reverted. Revert: drop the `spec_lines` exemption in
`scripts/check-citations.py` and the matching sentence of §16, then pin
or rewrite that proposal's citations.

## Verification

Two sonnet verifiers in place of a FULL round, by the owner's standing
word for verifiers instead of a FULL round:

- Spec text and amendment flow: ACCEPTABLE, 1 MINOR (the proposal's count
  of 13 citations was worded as permanent; reworded "at the time of
  writing"). It confirmed the 13 citations and the 93-byte overrun by
  count, and that no existing check is weakened.
- Script and fixture against the spec text: ACCEPTABLE, no finding. It
  ran 13 scratch cases: the refusal fires in every living class it tried,
  including `.claude/` and a Go comment, and not in an unapplied
  proposal, an applied proposal or `docs/research/`; the pinned form never
  matches; the old and new scripts print identical output on unaffected
  trees.

## Gate

`make gates` exit 0 on this tree before the MINOR's one-word reword in the
proposal; `python3 scripts/check-citations.py` exit 0 after it.
