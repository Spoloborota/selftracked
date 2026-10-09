# #458, #459 and #319: verifier review of three S6 checks

Date: 2026-10-09. Tasks #458, #459 and #319, epic
`plugin-implementation`, story S6. Objects: R18's section recogniser and
finding text (`internal/verify/install.go`), the keeper-paths test
(`internal/scaffold/keeper_paths_test.go`), the instruction-home test
(`internal/verify/install_paths_test.go`) and test-design revision 113.
No specification text changes. One independent verifier under the main
loop's adjudication, on the owner's word of 2026-10-09.

## 1. Answer

ACCEPTABLE, two minor findings, neither applied. The verifier showed each
guard fails when what it guards drifts, on scratch copies: a root added
to the seed, a keeper dropped from the skill's `git add` line, a home
renamed in R18's table, and the byte-order-mark trim removed each turn
their test red.

## 2. Findings

| Id | Finding | Disposition |
|---|---|---|
| V-1 | R18's row says nothing of a byte-order mark; reading past one is a small widening | Left: the row's "begins with the whole word" is unchanged in meaning, a renderer reads past the mark too, and the behaviour is pinned by `TC-OBS-175` |
| V-2 | `TC-OBS-175` cites §7's R18 though the row states no mark | Left: the row cites the rule it exercises and `#458` for the mark |

## 3. Residue for #319

The adoption skill also spells `.claude/rules/selftracked.md` in its
legacy-copy lists and the README in one place; those are paths to
remove, not paths R18 reads, and are not tied by a test.

## 4. Gates

`make gates` exit 0; `go test -count=1 ./internal/verify/ ./internal/scaffold/` exit 0.
