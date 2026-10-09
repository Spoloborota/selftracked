# #415: verifier review of the R5 correction-row change

Date: 2026-10-09. Task #415, epic `plugin-implementation`, story S5.
Object: the change proposal
`openspec/changes/r5-honours-a-correction-row/proposal.md` (spec
revision 3.199), the code that implements it, the test-design rows
`TC-WLOG-55` to `TC-WLOG-59`, and the merge-mode text of the README,
the working loop and the agent contract. The FULL round that
`.claude/critic-lenses.md` section 0 requires was replaced, on the
owner's word of 2026-10-09, by two independent verifiers under the main
loop's adjudication.

## 1. Answer

Both verifiers returned ACCEPTABLE with no blocker and no major finding.
Of four minor findings, two were applied, one was answered by the
proposal rules, and one needs no change.

## 2. Verifier A — the specification text

Deterministic checks: every Before block occurs once at HEAD and its
After once in the working tree; the spec diff holds the four edits and
the Status line only; the proposal is under the full-class ceiling; the
research citations resolve; the test-design check reports 1941 cases.

| Id | Finding | Disposition |
|---|---|---|
| A-1 | The proposal names revision 3.199 instead of "the next free revision" | No change: the number was assigned at apply time, in the applying commit, in both places, as `openspec/README.md` "Revision number" asks |
| A-2 | Status did not say accepted and applied | Applied: "Accepted; applied." |
| A-3 | The README showed the repair without `SLUG`, `--story` and `--state`, which `worklog add` requires | Applied: the full form |

## 3. Verifier B — the code

Checks: the SQL re-derived for every family shape (no correction; mixed
empty, `legacy:` and sha corrections; an original with an empty cell;
the same seq in another epic; a correction of a missing original or of
another correction); every other reader of worklog commits found by
search (close rule 5, R6, `verify --fast`, import, display) needs no
supersession; three of the five new tests fail without the change and
the two others guard against over-hiding; `go test ./internal/verify/`
and `make gates` exit 0.

| Id | Finding | Disposition |
|---|---|---|
| B-1 | A raw-SQL correction naming a larger seq than its own is ordered by seq, not by the pointer | No change: R4 refuses that row, no verb can write it, and the effect is only which cell R5 reads |
