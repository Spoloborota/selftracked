# Verifier review outcome: citations and proposal sizes are gated (#309)

Date: 2026-10-09. Object: the application of
`openspec/changes/citations-and-proposal-sizes-are-gated/proposal.md`
(spec revision 3.210) — `scripts/check-citations.py`, its red fixture
`scripts/check-citations-fixture.sh`, the `check-citations` target in
`make gates`, the entity-state reference revision 56 (three basename
citations pinned to `defb49f`), and the mechanical repair of the held
proposal `the-hook-prints-the-contract-sections` the owner allowed on
2026-10-09. One independent verifier (ws-verifier, sonnet) in place of
the FULL round, as the owner allowed for this run.

## Verdict: ACCEPTABLE (0 BLOCKER, 0 MAJOR, 2 MINOR)

- The script matches Edit 1's After: the enumerated scope, the exempt
  snapshot classes, the three applied readings in order, the named
  failures (no class or both, a revision-history heading not carried
  once, a root outside git), resolution against tracked files in the
  work tree, the range rule, and the not-checked list printed on every
  run.
- The fixture asserts every case property (3) names, each red case by
  exit code and the named file or message, each green case by exit 0.
  Mutating the gate to skip Go comments, or to check `docs/research/`,
  turns the fixture red.
- Every citation pinned `path@b810d90:N` in the repaired proposal names a
  file present at that commit with the line in range; the proposal is
  16373 bytes, under the full ceiling.

## Minor findings

- This document did not yet exist when the proposal's Status cited it.
  Landed with the change.
- The repaired proposal replaces the exact Before/After of its stale
  status-line edit with a sentence naming the next free revision
  (`openspec/README.md`, "Revision number"). Kept: the README already
  assigns the revision at application, and #309's own Edit 3 uses the
  same sentence; the meaning is unchanged.

Not checked by the verifier: `make gates` as a whole, which the session
ran separately; a byte-for-byte comparison of §16 with Edit 1's After
beyond a side-by-side read. A weakness noted, not a finding: the
fixture's applied proposals are classified by both the revision history
and the status at once, so the addendum reading and the negation
phrases are not pinned one by one.
