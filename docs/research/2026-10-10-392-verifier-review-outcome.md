# Verifier review outcome: R18 sits outside the fast set (#392)

Date: 2026-10-10. Object: the light amendment
`openspec/changes/r18-sits-outside-the-fast-set/proposal.md` (spec
revision 3.213), with entity-state reference revision 59 and test design
revision 117. One independent verifier (ws-verifier, sonnet), two passes,
as the owner allowed for the autonomous run of 2026-10-09.

## Pass 1 — NOT ACCEPTABLE (2 MAJOR, 1 MINOR)

- V-1 (MAJOR): §16's CI step still named "R2, R3 and R5" as the residue
  that commits cleanly. Added R18 there (Edit 3).
- V-2 (MAJOR): the reference's `verify` row counted five rules but kept
  R18 out of its `--fast` skip clause, and `T-16` quoted the old list.
  Both follow.
- V-3 (MINOR): the change's first name claimed the skip list names every
  rule; R16, advisory, is also skipped and is the reference's open
  `T-16`. Renamed to `r18-sits-outside-the-fast-set`; the rationale names
  R16 as outside this change.

Checks that held: R18 runs only in the full loop and is red-capable; R11
and R13 are advisory; the carve-out is true — the hook regenerates the
dump and `STATE.md`, and a dump `load` refuses leaves R1's
load-and-re-dump conjunct red.

## Pass 2 — ACCEPTABLE

V-1 to V-3 resolved; every After block occurs once; the proposal is 3846
bytes; `check-test-design.py` and `check-citations.py` exit 0; the only
remaining "four rules" hits are revision-history records.
