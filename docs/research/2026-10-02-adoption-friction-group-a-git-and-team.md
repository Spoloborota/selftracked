# Adoption friction, group A: git and team concurrency (findings 1, 2, 5, 6)

Date (UTC): 2026-10-02T23:56Z. Status: read-only research for task #411, which tracks the thirteen findings of
`docs/research/2026-10-02-adoption-friction-review.md`; this document works out findings 1, 2, 5 and 6 of that
review. Every reproduction ran in throwaway trackers in a temporary directory (git 2.54.0, `strk 0.0.0-dev`
built from this repository). Repository counts are as of commit `ea293ce`, as of dump `4fb924c0b9b4`.

**Answer.** All four findings reproduce. Two are worse than reported. Finding 1: writes to *different* tasks
also conflict, because every verb appends the next `events` seq and rewrites the header digest; the 2026-07-18
evidence that such writes auto-merge does not hold for the shipped format. Finding 6: a `--corrects` row
does **not** clear R5, so after a squash merge the full `verify` stays red with no repair a verb can make, and
the red starts as soon as the branch is deleted, with no gc. Finding 2 has a narrow, provably safe automatic
path. The prototype hooks tested here load the pulled dump only when the database equals the dump committed at
the previous HEAD. That covered a fast-forward pull, a branch switch and `pull --rebase`, and correctly held
back when the database held unsynced work. The message's "`strk dump` (it discards nothing)" is misleading: in
the pull case that choice silently reverts the teammate's write and `verify` stays green. Finding 5 stays
medium: it blocks no operation, and a one-line `.gitattributes` entry collapses the dump in GitHub pull
requests. Findings 1 and 6 rest on deliberate decisions (axiom 3, the no-merge-driver sentence, R5's
supersession-free reading). Any real fix is an amendment that supersedes them.

## Finding 1: concurrent writes always conflict

**Verdict:** confirmed with correction, stronger than reported. **Severity:** high (no evidence for a downgrade).

**Reproduction.** Two clones of one tracker each ran one `strk create --status OPEN` on their own branch and
committed. Both minted `#1`. `git merge` reported `CONFLICT (content)` in `.selftracked/dump.sql` and
`STATE.md`, with three hunks: line 1 (`-- selftracked dump schema_version=3 tasks=1 … body_sha256=b08c…` vs
`…body_sha256=47b1…`), the `tasks`/`events` rows (`VALUES (1, 'Alice task'…` vs `VALUES (1, 'Bob task'…`,
events seq 1 on both sides), and `STATE.md` "## Recent activity". `git rebase` stopped on the same two files.
Keeping both sides (`git merge-file --union`, digest recomputed) gives a dump `load` refuses: `dump refused:
tasks row: constraint failed: UNIQUE constraint failed: tasks.id (1555)`. **Correction:** branch A ran
`set-status 1` and branch B `set-status 8` on a tracker with eight tasks. The two `tasks` rows merged cleanly,
but the header and the events tail still conflicted (`VALUES (9, …'#1', 'set-status', 'a')` vs `VALUES (9,
…'#8', 'set-status', 'b')`). Every verb appends an events row, so any two writes collide, whatever they touch.
The D2 table's "Edits to different rows | AUTO-MERGED" (`docs/research/2026-07-18-design-forks-evidence.md:29`)
does not hold for the shipped format. `git merge -X ours` gave a clean merge with `"dump_divergence":false`,
`verify full: 0 violation(s)` and no row of Bob's task (the README warns of this, `README.md:103-106`); a clean
merge runs no gate at all (no `pre-merge-commit` hook; no `strk:` line printed). When every hunk conflicts,
`-X` yields one side's body, which passes the digest; in a mixed case the digest catches it (`FAIL R1: tracked
dump does not reload: … header body_sha256=… but the body digests to …`), so the line that makes every write
conflict is also the net under mechanical merges. **A workflow without hand-editing exists:** `git checkout
--ours .selftracked/dump.sql STATE.md`, `strk load --force` if the database came from the other side, replay
the other branch's verbs, commit. It ended green (`verify full: 0 violation(s)`), at two costs. Bob's task became `#2`, so every commit
message, note or branch name on Bob's branch that said `#1` now silently names Alice's task. And the verb
arguments have to be rebuilt by hand: an events row keeps only `event` and `detail`, not flags such as `--epic`,
`--home`, `--commits` or `--gate`.

**What decides it today.** Axiom 3 "Single writer at a time; git is the only sync channel"
(`docs/v0-spec.md:1922`); the non-goals "multi-writer merge (never, by thesis)" (`:1963`) and "multi-writer
anything (never, by thesis)" (`:5548`); "no auto-merge driver is shipped, deliberately" (`:3693`); the digest
"changes on every write", an exception accepted on purpose (`:3461`). The README cites "spec §16 non-goals" (`README.md:99`), but the non-goals are in §1.1 and §17. The thesis
sentence sits at `README.md:109`, under "Quick start", after the install steps.

**Options.**
- **A. Accept with a sentence, placed first:** README first screen and `init` output: "selftracked is for one
  writer at a time: two branches or two people that both write the tracker conflict on every pair of writes,
  and resolving that means replaying one side's verbs by hand"; fix the §16 citation. Docs plus `init` output
  (code, tests); 2–3 hours. Residual: unchanged for teams, who learn it before install instead of after.
- **B. Fix the accident class: one tracker branch, enforced.** A `config` key names it; write verbs refuse
  elsewhere, naming it. Code, tests, amendment (§6/§8.4); about 1 day. Residual: under a PR-only main every
  tracker write needs its own PR; `story done` on a branch becomes impossible (see finding 6, option B).
- **C. Shrink the conflict surface:** hash-style ids (the beads route), the activity list out of `STATE.md`,
  the digest off line 1; format bump, amendments to §5 and §8.1; 1–2 weeks. Residual: the events seq tail
  still collides — rarer conflicts, never none.
- **D. A regenerating merge driver (`merge=strk`)** that merges rows three ways, renumbers ids/seq and
  recomputes the header; supersedes axiom 3, the three non-goal sentences and §8.4's; 2–3 weeks (every table,
  every reference to a renumbered id, "#N" in prose that cannot be rewritten). Residual: GitHub's server-side
  merge ignores it ("GitHub doesn't consider user-defined .gitattributes files", discussion #9288), so PRs
  still show CONFLICTING; every clone must register the driver.

**Recommendation.** A now, B as the mechanical guard. Record C and D as a deliberate "not for parallel-branch
teams" with the sentence above. D buys little on GitHub and costs the founding axiom.

## Finding 2: a pull or checkout blocks every commit

**Verdict:** confirmed with correction. **Severity:** high (no evidence for a downgrade).

**Reproduction.** A teammate clone ran `set-status 2` and committed; the other clone ran `git pull --no-rebase`
and then committed an unrelated `feature.txt`. The commit was refused (exit 1) with the
`.selftracked/hooks/pre-commit:18-19` text: "strk: the tracked dump changed under this database (a pull or a
checkout) — refusing to overwrite it; this hook chose neither recovery and the choice is yours: …". A solo
user on two branches hit the same state: checking out `main` after a committed write on branch `A` printed
`"dump_divergence":true`, and the next write verb was refused with `{"error":{"code":"diverged",…}}`.

**Correction (the wrong choice is silent in both directions).** On a copy of the pulled clone, following the
"local database is the good side" branch (`strk dump`, `strk state`, commit) succeeded. The commit reverted
the teammate's `#2` to OPEN, and `verify full: 0 violation(s)`. "it discards nothing" is true of the database
but not of the tracked dump. The spec's "total loss in exactly one direction" (`docs/v0-spec.md:3631`) holds
only because git history keeps the reverted rows. Separately, the `load --force` announcement printed
`discarding local database: 8 task(s), 0 epic(s), 10 event(s)`: totals, not what only the database holds. It
cannot tell the operator which way to choose.

**The safe-load condition, tested.** In the pulled clone, `.selftracked/dump.hash` equalled `git show
ORIG_HEAD:.selftracked/dump.sql | shasum -a 256` (`60b50c9f…`) and differed from HEAD's (`7c03ae8e…`).
`load --force` then let the unrelated commit through, and `#2` read IN-REVIEW. A prototype `post-merge` (with
`ORIG_HEAD`) and `post-checkout` (with `$1`, branch checkouts only) ran `load --force` only when the sidecar
equalled the sha256 of the dump at the previous HEAD. Fast-forward pull, branch switch (both directions) and
`git pull --rebase` (post-checkout fires at the rebase start): loaded, and the next commit passed. An
uncommitted write plus a pull: git itself refused ("Please commit your changes or stash them"); after `git
stash` the prototype held back ("the database holds work not in ORIG_HEAD") and the refusal stayed. A `-X
theirs` merge with a mixed body: `load` refused on the digest, and the refusal stayed.

**Exact condition:** auto-load only if (1) sidecar = sha256(`<prev>:.selftracked/dump.sql`), where `<prev>` is
`ORIG_HEAD` after a merge and `$1` after a branch checkout, and (2) for a true merge, also
sha256(`merge-base:dump`) = sha256(`ORIG_HEAD:dump`), meaning the local side wrote no tracker rows since the
fork. Under (1) the database holds nothing that is not in a commit. Under (2) the merged dump cannot have dropped
local rows. **Failure modes:** without (2), a `-X ours/theirs` merge whose body equals one side is loaded
silently; no hook runs for `reset --hard`, `restore`, `stash` or a conflicted merge (githooks: post-merge "is
not executed, if the merge failed due to conflicts"), so the refusal stays as the backstop; the hooks act only
in clones that activated `core.hooksPath`; two more hooks widen the code-execution surface (finding 11) and
press on the hook cap (#257).

**What decides it today.** "The choice is the **operator's**, deliberately" (`docs/v0-spec.md:3641`). The rejected
alternative "Have the tool decide" (`openspec/changes/divergence-recipe-covers-both-directions/proposal.md:139`)
objected to a row-count comparison. The sidecar test is not a row count: it is the spec's own rule ("the good side
is the one holding work that exists nowhere else") evaluated mechanically, and the proposal itself anticipated "a
future version may want it" (`:148`).

**Options.**
- **A. Hooks with the condition above (fix).** Scaffolded `post-merge`/`post-checkout`, `init` wiring, tests,
  and an amendment to §8.4 and §9. 1.5–2.5 days. Residual: the operations listed above that run no hook.
- **B. A decisive refusal (fix, cheaper).** In `prime`/pre-commit, test whether the sidecar equals the dump
  blob of `HEAD@{1}` or of a branch or remote-tracking tip (never `refs/stash`). When it does, name `strk load --force` as the safe recovery instead of
  "the choice is yours". This covers `reset`/`stash` too. 1 day plus an amendment. Residual: the user still
  types one command.
- **C. Message correction only (accept with a documented sentence).** Replace "(it discards nothing)" with
  "(it keeps the database and reverts any rows the pull brought)", and make `load --force` print the unsynced
  delta instead of totals. 2–4 hours.

**Recommendation.** C in every case, because it corrects a false statement. Then A plus B: A removes the routine
refusal, B covers what hooks cannot see. Both supersede the "operator's choice" sentence only where the choice
is provably empty.

## Finding 5: tracker churn in every commit and pull request

**Verdict:** confirmed. **Severity:** medium. The evidence for medium rather than high: no operation was blocked
in any run here, and the noise is collapsible with a hosting-side attribute (below).

**Reproduction (this repository, read-only).** The dump has 3,534 lines and 1,568,106 bytes. Its five longest
lines are 11,714–15,587 characters; 340 lines exceed 1,000 characters (146 `tasks`, 145 `events`, 23
`stories`, 14 `worklog`, 11 `epic_criteria`, 1 `epics`). Task rows: 411, median 864. 576 of 971 commits touch
the dump, 298 touch only the dump and/or `STATE.md`, and 71 of the last 100 carry the dump. A one-note edit
(`3d87f31`) changed three dump lines: header, a 1,844 → 2,424-character task row, and a 206-character events row.
With `--word-diff=plain` the change is six tokens (about 1,000 characters, the appended note). **Correction to
the spec, not the review:** §8.2's "A status flip diffs as two lines" (`docs/v0-spec.md:3548`) has been three
since the digest made the header change on every write (`:3461`). The review's figures were reproduced within
the commits since its anchor (574→576, 297→298).

**What decides it today.** The one-line-per-row grammar (§8.1, "the one-line-per-row dump
grammar", `docs/v0-spec.md:3482`), the hook's unconditional `git add` (`.selftracked/hooks/pre-commit:23`), and the
README claim "one deterministic file a human can read in a pull request" (`README.md:33`). No `textconv`,
`linguist-generated` or merge attribute is shipped or specified. The only `.gitattributes` line is
`* text=auto eol=lf`; `textconv` appears only as an advantage (`docs/research/2026-07-18-design-forks-evidence.md:36`).

**Options.**
- **A. Fix for GitHub review:** `init` scaffolds `linguist-generated=true` for the dump and `STATE.md`, which
  GitHub then keeps "hidden by default in diffs"; code, tests, a §9 sentence, README claim reworded to "readable on
  demand"; 3–5 hours. Residual: other hosts, `git log -p`, history size.
- **B. A `textconv` driver** (one field per line): local only (GitHub ignores it), per-clone config; 1–2 days.
- **C. Field-per-line dump format:** a format bump amending §8.1; 1–2 weeks; a longer file, slightly finer conflicts.
- **D. Accept with a sentence:** "Tracker writes ride in their own bookkeeping commits; feature commits carry
  the tracker only when their own verbs ran" (pairs with finding 1, option B).

**Recommendation.** A plus D, correcting §8.2's line count in the same amendment; C is not justified by review
noise alone.

## Finding 6: squash and rebase merges orphan cited commits

**Verdict:** confirmed with correction. **Severity:** high for any repository that squash-merges or rebases
(raised from medium: the repair the review named does not exist).

**Reproduction.** On a branch, `story done demo S1 --commits d14ab19 --gate "make test"` cited the branch's
own commit, followed by `git merge --squash feature` into main and `git branch -D feature`. Right after the
delete, before any gc, `FAIL R5: worklog demo/2 cites "d14ab19", which resolves but is reachable from no ref`.
After `reflog expire` and `gc --prune=now`: `… which does not resolve`. The same red appeared in a
`clone --no-local`. `verify --fast` stayed at `0 violation(s)`, so the commit gate never shows it; only full
`verify` (CI) does. **Correction:** `worklog add demo --story S1 --state DONE --corrects 2 --commits <squash
sha>` was appended, and R5 still failed on row 2. R5 "reads every non-`legacy:` row with no notion of
supersession", and the remaining repair is "an owner-authorised dump edit through the §8.5 `load --force` door"
(`docs/v0-spec.md:2487-2490`). Also: a plain `git rebase main` of a branch whose worklog cites its own commit
turned R5 red at once (`"bcf465d", which resolves but is reachable from no ref`). The README's own advice
"Rebase or replay the second branch's verbs" (`README.md:110`) therefore triggers it. A tag on the cited commit
made before the squash kept R5 green in the repository and in a `--no-local` clone, because clone fetches tags.

**What decides it today.** R5: "reachable from at least one ref or from `HEAD`", "Reflog-only survival does not
count" (`docs/v0-spec.md:3383`); supersession is deliberately absent (`:2487-2490`). This project avoids it by
an owner decision in task #5's note ("Published without squash (owner decision)"; the review's "WITHOUT" is not verbatim).

**Options.**
- **A. Fix: R5 honours a correction row** whose `--commits` supersedes the corrected row's citation; amendment
  to R5 and §5.7, code, tests; about 1 day. Residual: one manual row per orphaned citation.
- **B. Docs/skill: record evidence after the merge,** citing the merge or squash commit on main; skill template
  and contract text; 2–4 hours. Residual: the story stays IN-PROGRESS across review.
- **C. Keep-refs:** `story done` creates `refs/tags/strk/<sha>` per cited commit and the adopter pushes tags;
  0.5–1 day. Residual: tag growth; useless unless tags are pushed.
- **D. Accept `refs/pull/*`:** rejected — clones and CI checkouts do not fetch it by default; GitHub-only.
- **E. Accept with a sentence:** "Use merge commits; squash or rebase merges of a branch whose worklog cites
  its own commits leave full `verify` permanently red."

**Recommendation.** A, so a repair exists at all, plus B as the documented workflow and E's sentence at adoption.
C is optional for teams that want branch-precise evidence.

## Not checked

- No GitHub repository was used: long-line PR rendering, server-side merges and the `linguist-generated`
  collapse are from GitHub's documents, not observed; nor were GitHub's default merge methods measured.
- The prototype hooks ran on short histories; clause (2) of the finding-2 condition was reasoned, not run;
  a hook's `load` racing a running write verb was not tested. Effort figures are estimates, not measurements.

## Web sources

- https://git-scm.com/docs/githooks: post-checkout arguments; post-merge "is not executed, if the merge failed
  due to conflicts"; a conflicted merge's commit runs pre-commit, not pre-merge-commit.
- https://github.com/orgs/community/discussions/9288: "GitHub doesn't consider user-defined .gitattributes files".
- https://docs.github.com/en/repositories/working-with-files/managing-files/customizing-how-changed-files-appear-on-github:
  `linguist-generated` files are "hidden by default in diffs".
- https://ascii.co.uk/news/article/news-20251215-9239b867/beads-v0201-adds-hash-based-ids-for-multi-agent-workflows:
  "Hash-based IDs (bd-a1b2, bd-f14c) replace sequential numbering to eliminate merge conflicts".
- https://github.com/git-bug/spec (operation-based CRDTs, Lamport ordering: the multi-writer design axiom 3
  declines; search summary, not fetched); https://github.com/orgs/community/discussions/11922 (pull refs persist).
