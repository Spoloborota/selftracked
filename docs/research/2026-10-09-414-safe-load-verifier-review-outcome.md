# #414: verifier review of the safe-load test

Date: 2026-10-09. Task #414, option B only, epic `plugin-implementation`,
story S5. Object: the change proposal
`openspec/changes/a-divergence-names-the-safe-load/proposal.md` (spec
revision 3.202), the code that implements it and test-design revision
110. The review the proposal's tier requires was replaced, on the
owner's word of 2026-10-09, by an independent verifier under the main
loop's adjudication.

## 1. Answer

ACCEPTABLE, no blocker and no major finding. No false "safe" was found
in scratch repositories: an instance in a subdirectory, a detached
`HEAD` (named the branch tip) and a repository with no commits (no
`safe_load`, both recoveries kept). Two minor findings were applied to
the text, one is accepted as stated, and one is a latent condition for
a future change.

## 2. Findings

| Id | Finding | Disposition |
|---|---|---|
| V-1 | Git allows `"` in a branch name; the hook would print such a ref truncated | Accepted: the message's recovery is unchanged and only the ref's text is cut; no repository here or in the tests names a branch so |
| V-2 | "Loses nothing" holds only while the ref exists (a deleted branch, a pruned remote ref, an expired reflog entry) | Applied: §8.4 says "while that ref stays" |
| V-3 | The serializer omits events at or below the archive boundary; once archiving deletes them from the database, a match would not cover them | Latent: no code raises the boundary or deletes events today; it is a condition on the archiving change when it is specified |
| — | §11.1 keeps `goal` and `title` as `prime`'s only prose; a ref name is user-chosen | Applied: §11's field list says a ref name has no spaces under git's rules and is an identifier, as the test guarding §11.1 now records |

## 3. Scope

The verifier marked two choices as beyond the ruling's letter, both
stated in the proposal: the database's own serialization is compared
rather than the sidecar (after a divergence the sidecar describes the
working-tree dump, so it cannot show that the database's rows are in
git), and `HEAD` and tags join the ruling's list of refs. Both decide
the test more strictly or more completely, and neither runs anything
for the operator.

## 4. Gates

`make gates` exit 0 with the two text fixes applied; the verifier's
`go test -count=1` over `internal/verb`, `internal/scaffold` and
`test/surface`, `make check-hook-fence` and the test-design check pass.
