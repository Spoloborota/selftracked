# #501: validation of the session-taken decisions of schema version 4

Date: 2026-10-11. Object: the seven decisions listed in
`openspec/changes/schema-version-4/proposal.md:251-265` (commit 7093c96),
evidence `docs/research/2026-10-10-494-verifier-review-outcome.md`. Method:
reading the code (`internal/verb/pipeline.go:661-709`,
`internal/verb/dict.go`, `internal/configdomain/configdomain.go`) and running
a binary built from the tree in scratch git repositories under
`${TMPDIR%/}/q1/`. The repository's own tracker, bin/strk and db.sqlite were
not touched. Only the read verb `strk help` of the repository was used.

Update 2026-10-11: the message defects R1-R3 below were fixed in the same
pass that ratified the decisions; the refusals now name a rebase or bisect
as the cause of a detached HEAD, say why git could not answer, and give the
clearing command verbatim.

## 1. Verdict per decision

1. `wrong-branch` at exit 1: KEEP. Every other verb-body refusal is exit 1
   (§6.1); the experiments show it separates cleanly from usage errors
   (`usage` code) and from `not-found`. The text of two of its messages
   should change (section 3, R1-R3), not the code or the exit status.
2. A HEAD git cannot name is refused: KEEP. The alternative (let the write
   through) would silently defeat the guard exactly when the repo is
   broken. The escape is real and works (E7). Improve the message (R2).
3. `migrate` and `init` outside the guard: KEEP. They author no task row;
   the experiments show `init --force` and `migrate` on a wrong branch
   change nothing the guard protects (E9). The pre-commit and post-commit
   hooks call only unguarded verbs (E10).
4. Lexical branch-name check, bare `@` refused: KEEP. 58 names compared with
   `git check-ref-format --branch`: one disagreement, the intended `@` (E5).
   Known soft spot: a well-formed name of a branch that does not exist
   (a typo, `refs/heads/main`) is accepted and locks writes until cleared
   (R5, low).
5. The key prints in `config ls`: KEEP. It is the one way a user (or agent)
   sees the guard is on; it prints as `tracker_branch = ` when empty (E1).
6. `since=0.1.0` moves from v3 to v4: KEEP. No git tag exists (`git tag`
   printed nothing); a v3 dump migrates to a v4 header with `since=0.1.0`
   (E11); §8.1 says the same (`docs/v0-spec.md:3789`). The only residue is
   that dumps written as v3 keep their `since=0.1.0` header, which the spec
   states and which only the "needs newer binary" message reads.
7. DDL comments verbatim from §5: KEEP. The diff between `ddl_v3.sql` and
   `ddl.sql` is comment-only (20 hunks, zero non-comment lines changed, checked
   by `diff | grep -v '^[<>] *--'`: two lines carry a trailing comment edit,
   no SQL token differs). The migrated v3 corpus dump is byte-identical to the
   committed expected-v4 body (E11).

## 2. Experiments

All run with `strk` built by `go build -o ${TMPDIR%/}/q1/strk ./cmd/strk`;
`strk init`, `config set tracker_branch main`, then the steps shown.

E1. Setting and listing. `strk config set tracker_branch main` printed
`tracker_branch = main`; `strk config ls` lists `tracker_branch = ` (empty)
after the configuration keys and before the `adopt.*` block. Clearing:
`strk config set tracker_branch ""` printed `tracker_branch = `, rc 0.

E2. Right and wrong branch. On `main`: `strk create --title t1` printed `#1`,
rc 0. After `git checkout -b side`: rc 1, stderr
`{"error":{"code":"wrong-branch","message":"tracker writes are made on main
(tracker_branch), not on side; check out main, or strk config set
tracker_branch to move or clear the key"}}`. Reads (`list`) rc 0; `state` and
`dump` (what the hook runs) rc 0 on the wrong branch. `config set idle_days 10`
on the wrong branch: refused, rc 1 (every write verb guarded). `config set
tracker_branch side` on the wrong branch: rc 0, then `create` on `side` rc 0.
What it shows: the guard works, reads and hook verbs pass, and the key is its
own escape hatch.

E3. Detached HEAD (`git checkout --detach`): rc 1, `... and HEAD is detached;
check out main`. Rebase stopped on a conflict (rebase of `feat` onto `main`;
HEAD detached): same message, rc 1. A merge in progress on `main` (conflicts
unresolved): write allowed, `#5`, rc 0, because HEAD is on the branch.
Shows: the detached message is wrong advice mid-rebase (R1).

E4. Subdirectory: `cd sub/deep && strk create ...` fails with `not-found`
`no .selftracked/db.sqlite here; a tracker exists at ../.. - run strk from
that directory`. That is the existing instance lookup, not the guard; the
guard calls `git` in the same working directory, so it would be correct
there too. Not a v4 defect.

E5. Names. A loop of 58 names (empty-component, `..`, `@{`, `.lock`, leading
`-`/`.`, trailing `.`/`/`, control chars, space, `~^:?*[\`, unicode, `HEAD`,
`@`, `refs/heads/main`, `-`, digits, quotes) through `git check-ref-format
--branch` and through `strk config set tracker_branch`; output: `DIFF @
git=ok strk=REJ` and nothing else. A branch name of non-ASCII letters (a Latin accented letter and two CJK characters): key set and
write on it rc 0. A tag with the branch's name (`git tag main`): write on
`main` rc 0 (the `--short` ambiguity of V-5 is closed).

E6. Worktree. `git worktree add ../wt1 -b wtb`: the worktree has
`.selftracked/dump.sql` but no database (db.sqlite is untracked), so the first
call says `no .selftracked/db.sqlite here; run strk init first`; after
`strk load`, `create` in the worktree on `wtb` is refused `wrong-branch ...
not on wtb`, `load --force` rc 0. Shows: the guard reads the worktree's own
HEAD correctly; each worktree has its own database, which is existing
design, and the guard then forces tracker writes into the worktree that has
`main` checked out.

E7. `git` missing (PATH holding only `strk`, `sh`): rc 1, `code":"wrong-branch",
"message":"... and git could not name the current branch: exec: \"git\":
executable file not found i..."` (message truncated by the 64-ish rune bound).
Under the same PATH `config set tracker_branch ""` rc 0 and `create` then rc 0.
Corrupt `.git/HEAD` (`garbage`): rc 1, `... could not name the current
branch: exit status 128`; `config set tracker_branch main` still rc 0. Not
a git repository at all (`init` ran there rc 0; key set rc 0): write rc 1 with
`exit status 128`. `GIT_DIR=/nonexistent`: same. Shows: recovery exists but
the message never says how to reach it (R2).

E8. Rename. `git branch -m main trunk` with key `main`: write refused, the
message names `main` and `trunk`; `config set tracker_branch trunk` rc 0
from the renamed branch, then write rc 0. A rename never locks the tracker.

E9. `init --force` and `migrate` on a wrong branch (`wtb`, `offb`): `migrate`
printed `nothing to migrate`, rc 0; `init --force` rc 0, and afterwards
`list` still showed all 7 rows and `config ls` still `tracker_branch = main`
(init --force repairs the scaffold, it does not reset rows or the key).

E10. Hooks. `.selftracked/hooks/pre-commit` calls `verify --fast`, `prime`,
`dump`, `state`, `stale`; `post-commit` calls `config ls`. None goes through
`Write` (`grep -n "Write(" internal/verb/*.go` lists only row-writing verbs;
`dump`, `state`, `gate` are not among them). A commit on a feature branch with
the key set therefore still gets its dump refreshed (E2 `state`, `dump` rc 0).

E11. Migration. Input `test/migration/testdata/v3/old.sql` (header
`schema_version=3 ... since=0.1.0`) copied into a scratch repo: `strk load`
built a v4 database ("built the database at schema v4 from the v3 tracked dump"),
`strk migrate` re-dumped; first line is now `schema_version=4 tasks=2
artifacts=0 since=0.1.0 body_sha256=36565e67...`; `config ls` shows
`tracker_branch = `; a second `migrate` says `nothing to migrate`; the body
(lines after the header) is identical to
`test/migration/testdata/v3/expected-v4.sql` (`diff` empty). (`strk verify`
exited 1 in the scratch repo only for missing scaffold roots, not for the
migration.)

E12. Fresh clone. Repo with key `main`, `git clone` it: the clone has the
dump with the key, `strk load` rc 0, `create` on `main` rc 0. On
`git checkout -b feature` rc 1 wrong-branch. A clone whose remote HEAD is
`master` (checked out `master`) while the key says `main`: first write refused
`not on master; check out main`. Shows: the key travels with the dump, and a
clone on a differently named default branch is refused until the user checks
out `main` or edits the key.

## 3. Risks found

R1 (low-medium; hits anyone running `git pull --rebase` or an interactive
rebase on the tracker branch, i.e. the common two-person flow, and an agent
that writes while a rebase is stopped). Mid-rebase HEAD is detached, so the
guard says "HEAD is detached; check out main" (E3). Checking out is
impossible mid-rebase. The user has to finish or abort the rebase; the
message never says so. Fix: the message could name a rebase/merge/bisect in
progress (`git rev-parse --git-path rebase-merge` check) or just add "or
finish the rebase".

R2 (low-medium; hits users whose git is missing/broken/outside a repo). The
"could not name" refusal carries the code `wrong-branch` although no branch
was wrong, truncates git's text (`executable file not found i...`), shows
`exit status 128` without git's own stderr, and unlike the other two messages
does not tell how to clear the key (`strk config set tracker_branch ""`), the
only escape (E7). A user who never heard of the key needs the docs.

R3 (low; everyone). The wrong-branch message says "strk config set
tracker_branch to move or clear the key" without the value syntax; clearing
needs an empty argument `""`, which is guessable by no one (E1). Spell the
two commands out.

R4 (medium, by design, the owner's 2026-10-03/09 ruling and not one of the
seven decisions; hits solo developers and agents that work on feature
branches or in PR-per-task flows). With the key set, an agent on a feature
branch cannot record anything: every write, including `worklog add` and
`story done`, is refused (E2). The hint "move the key" changes the tracked
dump on the feature branch, which is the second writer the key exists to
prevent. The only compatible flow is: tracker writes on the tracker branch,
code on others. Worth a sentence in the agent contract.

R5 (low). Lexical-only check: a typo such as `mian`, or `refs/heads/main`
(valid for git, matches no branch) is accepted and locks all writes until the
key is fixed (E5, E8 show the fix works from any branch). Not worth an
existence check: it would break setting the key before the branch exists
(fresh `init` on an unborn branch) and in clones.

R6 (low; two-person team on one machine layout). Worktrees (E6) each need
their own `strk load`, and a write in a worktree on another branch is
refused; correct per the key's purpose, but the first symptom is the
pre-existing "run strk init first", which is a misleading hint for a worktree
(it suggests `init`, where `load` is right). Not v4's doing.

R7 (low). `since=0.1.0` appears on v3 dumps in the wild; a v4 binary reading
one is not affected (header is outside the digest, `docs/v0-spec.md:3789`).
No failure found.

No defect that loses data or locks the tracker permanently was found: the key
can be cleared or moved from any branch, git state, or PATH (E1, E7, E8),
and `load --force`, `migrate`, `init`, `dump`, `state` and all read verbs
stay available on a wrong branch (E2, E6, E9, E10).

## 4. Better alternatives considered

- Decision 1: a distinct code for the "git could not answer" case (for example
  `git-unavailable`) would be more truthful than `wrong-branch`; same exit
  status 1. Costs one more token in the closed refusal vocabulary and its test
  design rows. Recommend as polish, not as a blocker.
- Decision 2: fail open on "git cannot answer" would let a broken git write
  unguarded; rejected, it makes the guard unreliable exactly when the repo is
  unusual. Keep refusing; fix the message.
- Decision 3: guard `init` (without --force)? `init` refuses on an existing
  tracker anyway (§9); nothing to protect.
- Decision 4: `git check-ref-format` via a subprocess instead of the Go
  re-implementation: more exact but then `load` (a database-free door, §8.5)
  would depend on git. The lexical check agreed with git on 57 of 58 names
  plus the one intended difference, so the duplication risk is low; the
  fuzz/unit tests in `internal/configdomain/configdomain_test.go` cover it.
- Decision 5: nothing better; hiding the key would make the guard invisible.
- Decision 6: keeping `since` on v3 would name a release that never carried
  v3. Keep.
- Decision 7: could have shipped only the key and left comments drifting; the
  drift was already a verbatim-claim breach, the correction is free in a bump.

## 5. Not checked

- Windows path/branch-case semantics (case-insensitive file systems with
  branches `Main` and `main`); macOS default FS was in use and no collision was
  probed.
- Concurrent two-person pushes of the dump (the thing the key defends); only
  the single-machine guard was exercised.
- `git bisect`, `git stash`-ed states, sparse checkouts, submodules, and
  `core.hooksPath` hooks running with inherited `GIT_DIR`/`GIT_WORK_TREE`.
- Behaviour on unborn branches with the key set (a repo with no commit): not
  run beyond the non-git directory case.
- `import` (also on the guarded path, `internal/verb/import.go:378`) and
  `criteria check` were only read, not run, on a wrong branch.
- Performance of the extra `git` subprocess per write: not measured (one
  `symbolic-ref` per guarded write, only while the key is set,
  `internal/verb/pipeline.go`, the `git symbolic-ref` call in `onTrackerBranch`).
- Test design rows (`docs/v0-test-design.md:3207`, TC-META-64) say the message
  names the key's branch; they do not cover the rebase case or the git-missing
  wording.
