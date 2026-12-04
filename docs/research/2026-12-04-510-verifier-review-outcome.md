# #510: the hook promises only what holds - verifier review outcome

Date: 2026-12-04. Object: amendment `the-hook-promises-only-what-holds`
(spec 3.222 -> 3.223): three refusals of the generated pre-commit and the
`gate skip-mark` row of section 6.2, with the hook's two copies, its
tests, a comment in `internal/verb/safeload.go`, the entity-state
reference and the test design. Review by independent verifiers in place of
a FULL round, by the owner's word of 2026-12-04.

## 1 The draft (one sonnet verifier, two passes): ACCEPTABLE, 0 MAJOR

| Id | Finding | Disposition |
|---|---|---|
| V-1 | the two session rulings recorded no comparison of options | fixed: the Ratification gives it for each |
| V-2 | other homes of "load converts the marker" were not listed | fixed: the `STRK_SKIP=1` row joins the change; `TC-PAIR-12`, `TC-SW-05` and `T-9` are named as left, with the reason |
| V-3 | the proposal said the agent contract's sentence about the refusals becomes true of the hook, which cannot know whether `load` would refuse | fixed: the proposal says so |
| V-4 | the contract's catalog line on `migrate` does not cover a run that rewrites no dump | left: `migrate`'s own line says it left the dump; the proposal names the gap |

The second pass left V-3 and V-4 open as minor; the lead agent reworded
that paragraph after it.

## 2 The applied change (two fresh sonnet verifiers): ACCEPTABLE twice, 0 MAJOR

- **Texts and leaks.** The specification equals the previous one with the
  proposal's five blocks and the Status line applied, byte for byte; the
  proposal differs from the approved draft only in the revision number,
  Status and Ratification; no leak in the added lines. Minor: V-4 again.
- **Behaviour.** The three hook files are identical; each old sentence put
  back alone turns its own test row red. Through a real `git commit`, the
  instructions were followed to a successful commit for an older tracked
  dump, a safe load, a safe load with a damaged dump, a missing dump and a
  missing sidecar. Minor, not of this change: in a safe-load state whose
  working dump is older than `HEAD`, `load --force` takes the older dump;
  the rows stay in the commit.

An older database beside a dump that is not its own was not built by the
behaviour verifier. The draft's verifier and the lead agent each ran it,
with the dump changed and with it missing: `migrate` left the dump as it
was and `prime` named the recoveries, as the new sentence says.

## 3 Gates

`make gates` exit 0 on the applied tree, before this document was added.
