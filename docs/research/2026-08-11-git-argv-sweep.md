# The git-argv sweep — every git subprocess against ADR-0001's class 1

Date: 2026-08-11. Task **#164**, landed in epic `hardening` story **S8**
(landing B). Scope: every `exec.Command` / `exec.CommandContext` invocation
under `internal/`, plus the two hook scripts `init` generates.

## Why this document exists

`docs/decisions/0001-hostile-clone-filesystem-containment-is-out-of-scope.md`
keeps two classes in scope, and the owner ratified a widening of the first on
2026-08-10 (amendment `stale-since-guard-is-stated`):

> Any value the verb did not itself compose — repository-supplied or
> caller-supplied — reaching a `git` subprocess as an **option** rather than
> as data (argument injection).

Before the widening the class named repository-supplied values only, and the
`--since` guard in `stale` read as a courtesy rather than as an obligation.
After it, "every git-argv site is safe" is a claim about a set, and a claim
about a set needs an enumeration. This is the enumeration.

## How to re-run the classification

Four commands. Nothing here is a judgement a reader has to take on trust.

```sh
# 1. Every git (and shell) subprocess in the shipped code.
grep -rn "exec.Command" internal/ cmd/ | grep -v "_test.go"

# 2. Every git invocation in the generated hooks.
grep -rn "^ *git \|\$(git " internal/scaffold/templates/hooks/

# 3. The three defenses, each at its own site.
grep -n 'HasPrefix(since, "-")'  internal/verb/stale.go
grep -n 'HasPrefix(ref, "-")'    internal/verify/rules_fs.go
grep -n 'shaShape = '            internal/verb/import_dates.go

# 4. The tests that would fail if a defense were removed.
go test ./internal/verb/ -run TestMoveFilesTerminatesOptionsBeforeTheRoots
go test ./internal/verb/ -run TestFirstCommitDateTerminatesOptionsBeforeTheFile
go test ./internal/verb/ -run TestAuthorDateOnlyEverSeesAShaShapedToken
go test ./internal/verify/ -run TestR5RefusesALeadingDashCitation
go test ./internal/cli/ -run 'TestScripts/git-argv-guards'
```

Then classify each argv element as one of three provenances:

- **composed** — a literal in the calling function, or a package constant.
  Nothing outside the binary can change it.
- **caller** — a value an operator typed: a flag, a positional.
- **repository** — a value the repository supplied: a column of the tracked
  dump, a path-dictionary root, a `commits` cell.

Only `caller` and `repository` elements need a defense.

## Sweep — the shipped code

Line numbers as of this document's date; re-derive with command 1 above.

| # | Site | Command | Non-composed elements | Defense | Test |
|---|---|---|---|---|---|
| 1 | `internal/verb/stale.go:108` | `git diff --name-only <rev>` | `<rev>` — **caller** (`--since`), defaulting to the composed `HEAD` | leading-dash refusal at `internal/verb/stale.go:97`, exit 2 `usage`, before any subprocess | `internal/cli/testdata/git-argv-guards.txtar` |
| 2 | `internal/verify/rules_fs.go:549` | `git -C . cat-file -e <ref>^{commit}` | `<ref>` — **repository** (`worklog.commits`, split by `commitRefs`) | leading-dash refusal at `internal/verify/rules_fs.go:275`, reported as an R5 violation instead of being executed | `internal/verify/r5_argv_test.go` |
| 3 | `internal/verb/import_dates.go:223` | `git show -s --format=%aI <sha>^{commit}` | `<sha>` — **repository** (a corpus `commits` cell) | shape-bound: `gitDate` runs only for `ccCitation`, which requires every token to match `shaShape` = `^[0-9a-fA-F]{7,40}$` (`internal/verb/import_dates.go:41`) | `internal/verb/git_argv_test.go` — `TestAuthorDateOnlyEverSeesAShaShapedToken` |
| 4 | `internal/verb/import_dates.go:243` | `git log --format=%aI --follow -- <file>` | `<file>` — **caller** (`import --file`) | `--` terminator | `internal/verb/git_argv_test.go` — `TestFirstCommitDateTerminatesOptionsBeforeTheFile` |
| 5 | `internal/verb/dict.go:447` | `git mv -- <old> <new>` | both roots — **repository** (`path_dictionary.root`) | `--` terminator | `internal/verb/git_argv_test.go` — `TestMoveFilesTerminatesOptionsBeforeTheRoots` |
| 6 | `internal/verb/dict.go:460` | `git rev-parse --is-inside-work-tree` | none — every element composed | n/a | n/a |
| 7 | `internal/verify/rules_fs.go:556` | `git -C <base> rev-parse --git-dir` | none — `base` is `filepath.Dir(instanceDir)` over the package constant `".selftracked"` (`internal/verify/verify.go:26`), so it is composed | n/a | n/a |
| 8 | `internal/verify/r11.go:203` | `git -C <base> config --get core.hooksPath` | none — same `base` | n/a | n/a |
| 9 | `internal/verify/r11.go:215` | `git -C <base> rev-parse --show-toplevel` | none — same `base` | n/a | n/a |
| 10 | `internal/verify/r11.go:229` | `git -C <base> rev-parse --git-dir` | none — same `base` | n/a | n/a |
| 11 | `internal/scaffold/activate.go:47` | `git -C <root> rev-parse --git-dir` | none — `root` is the literal `"."` at `internal/scaffold/verb.go:43` | n/a | n/a |
| 12 | `internal/scaffold/activate.go:178` | `git -C <root> config --get core.hooksPath` | none — same `root` | n/a | n/a |
| 13 | `internal/verb/criteria.go:34` | `sh -c <criterion>` | `<criterion>` — **repository** (`epic_criteria.criterion`) | **not a class-1 site**: see the carve-out below | `internal/cli/testdata/criteria.txtar` |

Sites 1–5 are the five that carry a non-composed element. Sites 6–12 carry
none: every element is a literal or a package constant, and the `-C <path>`
form consumes its operand positionally, so even a hypothetically
option-shaped path could not be re-read as a flag.

### Site 13 — the carve-out, stated rather than omitted

`criteria check` runs `sh -c` on a string the repository supplied. That is
not a class-1 finding and never becomes one by widening: ADR-0001's context
quotes §14 exactly on it — "runnable criteria are shell commands from repo
state, so running them is the same trust decision as running the repo's
build/tests or its tracked hooks". Class 1 is about a value reaching git as
an option *without* the operator electing to execute repository state. Here
the operator elected. It is listed so the enumeration is complete: a sweep
that quietly dropped its one shell site would be a sweep a reader could not
audit.

## Sweep — the generated hooks

`internal/scaffold/templates/hooks/pre-commit` and `.../post-commit` shell
out to git as well, and they run on every commit in an adopting repository,
so they belong in the enumeration. Every git argv in both is a literal:

- `git add .selftracked/dump.sql STATE.md` (pre-commit),
- `git log -1 --pretty=%B`, `git diff-tree --no-commit-id --name-only -r --root HEAD`,
  `git cat-file -e HEAD:.selftracked/dump.sql`,
  `git show HEAD:.selftracked/dump.sql` (post-commit).

No path, revision or flag in either script is interpolated from a variable,
so there is no non-composed element to defend. The commit message and the
changed-file list they read are *outputs*, never argv.

## Findings

**F1 — the task note's description of site 3 was wrong, and the correction
matters.** The note recorded `import_dates.go gitDate` as "hex-shape-bound +
`--`". There is no `--` there, and there must not be: the argument is a
**revision**, and git reads everything after `--` as a pathspec, so adding
the terminator would stop every citation from resolving. Site 2 (`git
cat-file -e <ref>^{commit}`) and site 1 (`git diff … <rev>`) are revisions
too, which is why both are defended by a leading-dash *refusal* rather than
by a terminator. The rule this sweep establishes: **`--` defends a path
argument; a revision argument is defended by shape or by refusal.** A future
reviewer who "fixes" a missing `--` at sites 1–3 would break resolution
while believing they hardened it.

**F2 — three defenses had no test.** Sites 3, 4 and 5 were defended in code
and asserted nowhere. §7's own standard ("a gate that cannot fail is
decoration") applies to a defense as much as to a rule: an untested `--` is
indistinguishable from a deleted one. `internal/verb/git_argv_test.go` now
covers all three, each with a **control** that runs the same command without
the defense and requires git to reject it — otherwise the test would prove
only that git tolerated the argv.

**F3 — no site was found undefended.** All five non-composed elements
already carried a defense; the landing added tests, not guards. The negative
claim rests on command 1 above (13 subprocess sites, enumerated in the
table) rather than on a reading of the code's comments — two of which were
inaccurate: `internal/verb/dict.go:447`'s `//nolint:gosec` and
`internal/verb/import_dates.go:223`'s "fixed argv, hex token" are correct,
but the task note derived from them was not (F1).

**F4 — `pathroot.Bound` does not refuse an option-shaped root, by design.**
`internal/pathroot/pathroot.go` refuses four shapes — absolute, escaping,
the bare `.`, and backslash-bearing — and a leading dash is none of them. So
a stored root **can** begin with `-`, and site 5's `--` is load-bearing
rather than defensive luxury. This is stated because the alternative
("refuse leading-dash roots at the door") would be a spec change to §5.2 and
travels the amendment flow, not the fix flow; the terminator is the fix that
needs no clause.

## What this sweep does not cover

- Environment: the `git` binary is resolved through `PATH`. Substituting it
  is a code-execution capability the operator already holds (ADR-0001's
  accepted boundary), not an argv question.
- `GIT_*` environment variables inherited by the subprocess. They are not
  argv and are not repository-supplied in a shipped run; the tests that
  needed isolation set `GIT_CONFIG_GLOBAL`/`GIT_CONFIG_SYSTEM` themselves.
- Anything the pilot or adopter's own hooks run. selftracked chains from a
  host's gates (§9); the host's argv is the host's.
