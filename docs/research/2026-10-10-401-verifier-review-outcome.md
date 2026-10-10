# Verifier review outcome: a test-design target names a section that exists (#401)

Date: 2026-10-10. Object: the application of
`openspec/changes/design-targets-name-sections-that-exist/proposal.md`
(spec revision 3.212): the design-counts step's new check that every
`this reference §N` a target cites names a numbered heading of the
entity-state reference, its fixture assertion, test design revision 116
and entity-state reference revision 58 (the settings-fence row in §9).
One independent verifier (ws-verifier, sonnet), two passes, in place of
the FULL round, as the owner allowed for the autonomous run of
2026-10-09.

## Pass 1 — NOT ACCEPTABLE (1 MAJOR, 2 MINOR)

- V-1 (MAJOR): `TC-SCAF-24` still targeted the E-SCAFFOLD card for a
  layout-stage document the card says it no longer models. Re-pointed to
  `spec:§16`.
- V-2 (MINOR): `TC-SCAF-28` targeted the card's observation for plugin
  texts and layout documents. Re-pointed to `spec:§9, §16`.
- V-3 (MINOR): `TC-SCAF-23` and `TC-SCAF-25` carry the labels "member
  class ii/iv", which the reference never defines. Kept: the label after
  the section number is unchecked by the owner's ruling, and both rows
  name members the card models.

Checks that held: the 36 re-pointed `TC-SCAF` rows and `TC-OBS-164` carry
the spec sections of their own cites column, with the case text and every
later column byte-identical; the eight §16 rows now cite the reference's
§9; every claim of the new settings-fence row is in spec §16; of the four
softer drifts only `TC-OBS-164` named something its section lacks.

## Pass 2 — ACCEPTABLE

V-1 and V-2 resolved. Re-sweep: the 29 rows still targeting
`E-SCAFFOLD /` each name a state, event, invariant or field the card
models. `check-test-design.py`, its fixture and `check-citations.py`
exit 0.
