# #494: verifier review of schema version 4

Date: 2026-10-10. Tasks #494 and #396, epic `schema-review`, story S4.
Object: the change proposal `openspec/changes/schema-version-4/proposal.md`
(spec revision 3.219) and the schema v4 bump it applies — the
`tracker_branch` key and its branch guard, the v3→v4 step, the DDL
comments, the migration corpus, the tests and the documents. The FULL
round this object's tier calls for was replaced by verifiers under the
main loop's adjudication, the owner's standing word for autonomous runs
(2026-10-10).

## 1. Answer

ACCEPTABLE on the second pass. The first pass (opus) was NOT ACCEPTABLE
with one blocker, two major and three minor findings and a nit; every
finding was confirmed at its site and fixed, and a narrow re-check
(sonnet) returned ACCEPTABLE: every finding resolved, none new. It compared 56 names against `git check-ref-format --branch`; the one disagreement is the bare `@`, which git expands to the current branch and the key refuses by design, a key naming no branch.

## 2. Findings

| Id | Finding | Disposition |
|---|---|---|
| V-1 | The header's `since=0.1.0` moved from v3 to v4 in code while §8.1 still said v3, and the proposal said nothing | Applied: §8.1 edited (Edit 7a), the move listed among the session's decisions; no tag exists, so 0.1.0 compiles v4 |
| V-2 | The reference's E-META field 3 listed three configuration keys | Applied: field 3 states `tracker_branch`, its domain and the guard |
| V-3 | No test reached the load door's value check on `tracker_branch`; TC-LOAD-35 and its seeds described v2 | Applied: two refusal and two admission cases in `internal/load/meta_test.go`, five fuzz seeds and an invariant clause; TC-LOAD-35 names the v4 set |
| V-4 | The branch-name check accepted `HEAD` and `a.lock/b` | Applied: `HEAD` refused, `.lock` and a leading `.` judged per component; reproduced against `git check-ref-format --branch` |
| V-5 | `git symbolic-ref --short` answers `heads/<name>` when a tag shares the name, refusing a write on the right branch | Applied: the full ref is read and `refs/heads/` stripped; the guard test now tags the branch's name |
| V-6 | The proposal cited "§8.5 step 4", the reference's numbering; the spec's is item 3 | Applied |
| V-7 | `stampSQL` became a derived variable, unmentioned | Kept: the literal stamped `user_version = 3` and broke `init` under v4; deriving it from `Version` is the fix |

## 3. Left to the owner

The decisions the session took beyond the rulings of 2026-10-03 and
2026-10-09, listed in the proposal's Ratification section, go to the
owner in an `IN-REVIEW` task filed by the applying commit.

## 4. Gates

`go build ./...`, `go test ./...` and `go tool golangci-lint run ./...` (0 issues) green on the final tree, re-run by the re-check; `make gates` exit 0 on the tree of the applying commit, run through the autonomous-run skill's gates script, whose record was fresh at the commit.
