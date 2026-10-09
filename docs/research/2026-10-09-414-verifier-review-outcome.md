# #414: verifier review of the divergence recovery's wording and announcement

Date: 2026-10-09. Task #414, option C only, epic `plugin-implementation`,
story S5. Object: the change proposal
`openspec/changes/divergence-recovery-says-what-it-reverts/proposal.md`
(spec revision 3.201), the code that implements it and test-design
revision 109. The review the proposal's tier requires was replaced, on
the owner's word of 2026-10-09, by an independent verifier under the
main loop's adjudication.

## 1. Answer

ACCEPTABLE, no blocker and no major finding. One minor finding was
applied; the other needs no change. Options A and B of the task (hooks
that load when it is provably safe, and a decisive refusal) are not
part of this change, and the task stays open on them.

## 2. Checks the verifier ran

On a scratch tracker built from the working tree: a database the dump
holds row for row announces nothing to discard; two writes the dump
lacks announce `tasks 2, events 2`; a row changed rather than added is
counted; an older-schema dump migrated by `load` is compared as the
migrated database, both sides serialized by the same binary, and a
re-dump then announces nothing. The spec's hook block equals the
template (`make check-hook-fence` exit 0); no stale "discards nothing"
remains in code, hooks or the contract (the missing-dump arm's is still
true: with no dump file nothing a pull brought can be reverted).
Targeted `go test` over load, surface, scaffold, cli and verb exit 0.

## 3. Findings

| Id | Finding | Disposition |
|---|---|---|
| V-1 | `TC-HOOKS-57` and `TC-PAIR-30` still quoted "discards nothing" | Applied: both name the new wording, and revision 109's note says so |
| V-2 | Edit 4's Before is not at HEAD, which is at 3.199 | No change: the edit applies on top of revision 3.200, which its own applying commit lands first; the Before is re-found at that HEAD |

## 4. Not checked

A tracker with archived events was not driven; by reading, each side is
serialized with its own archive boundary.
