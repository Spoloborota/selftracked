# R5 reachability — options and decision

Date: 2026-09-01 (`date -u`). Repository HEAD at writing: `c5e0636e54b7`.
Task **#237**; draft amendment `r5-reachable-not-merely-resolvable`.
Every measurement below was produced in this session by the command shown,
against this repository or a throwaway one; git version **2.54.0**.

## 1. The state today

R5's whole normative text is one table cell: "Non-`legacy:` commits resolve
via `git cat-file`" (`docs/v0-spec.md:2542`). The implementation matches it —
`commitResolves` runs `git -C <base> cat-file -e <ref>^{commit}`
(`internal/verify/rules_fs.go:555-561`), called from `r5`'s loop over
`commitRefs` (`internal/verify/rules_fs.go:255-298`, splitter at `:531-553`),
after a leading-dash argv guard (`:274-285`, tested by
`TestR5RefusesALeadingDashCitation`, `internal/verify/r5_argv_test.go:13`).
`cat-file -e` consults the object store and no ref. No ADR constrains this:
`docs/decisions/` holds two accepted ADRs and only 0001 touches git, only to
keep argument injection in scope
(`docs/decisions/0001-hostile-clone-filesystem-containment-is-out-of-scope.md:44-49`).
Write time does not help: `worklog add` and `story done` gate `--commits` by
grammar alone (`internal/verb/worklog.go:56` calling `checkCommitsShape`,
`internal/verb/import_dates.go:145`), which the spec fixes deliberately —
"by grammar alone and with no git resolution at write time (R5 keeps the
resolution obligation post-hoc)" (`docs/v0-spec.md:2374`).

**The gap, re-derived in this session.** For a parentless commit built with
`git write-tree` + `git commit-tree` and pointed at by no ref,
`git cat-file -e <orphan>^{commit}` exits 0 — R5 green — while
`git clone --no-local <src>` and `git clone file://<src>` both produce a clone
where the same command exits 128. `git clone --no-hardlinks <src>` exits 0 on
the orphan: the flag only declines to hardlink and still copies the whole
store, so the rehearsal recipe at `docs/migration-guide.md:209` is
structurally blind to the defect it is meant to rehearse.

## 2. Measurements

Citations R5 scans, parsed read-only from `.selftracked/dump.sql` into an
in-memory SQLite (dump at `c5e0636e54b7`): **102** worklog rows, 42 with an
empty `commits`, **0** `legacy:` rows, **60** rows in R5's scan, expanding to
**93** citation tokens (84 distinct). Refs here: **3**
(`git for-each-ref | wc -l`) — 1 `refs/heads`, 2 `refs/remotes`. Commits:
**606** (`git rev-list --all | wc -l`). All 93 citations resolve and all 93
are ancestors of `HEAD` (tallied with `git cat-file -e` +
`git merge-base --is-ancestor` per token), so **migration impact of any option
below on this tracker is zero new red**.

Wall-clock, `time` around a shell loop over the 93 tokens, in this repository:

| shape | time |
|---|---|
| current R5 (`cat-file -e` per token) | **0.755 s** |
| draft A (`cat-file -e`, then `merge-base --is-ancestor`, then `for-each-ref --contains` on a miss) | **1.634 s** |
| batch (one `git rev-list --all` + one `git cat-file --batch-check`) | **0.029 s** |

Scaling, in a throwaway repository with 300 commits, 93 citations and **1001**
refs (1000 synthetic `refs/remotes/origin/b<N>`): draft A **1.601 s** when the
citations are `HEAD` ancestors, **2.595 s** when they are not and
`for-each-ref` therefore runs per token; batch **0.020 s**. The batch is two
processes regardless of citation count; the per-citation shape is 1–3 processes
each with an O(refs) `for-each-ref --contains` leg. The batch makes R5
**cheaper than it is today** while adding the check.

## 3. Reachability definitions, measured (option D)

Throwaway repositories: `ORPHAN` from `commit-tree`, no ref; `TAGGED`
committed on a branch, tagged `t1`, branch deleted; `B` committed on a branch
then left as a **detached HEAD**, branch deleted; `W` committed on a branch,
checked out in a **linked worktree** with `--detach`, branch deleted.

| predicate | ORPHAN | TAGGED | detached `B` | worktree `W` (asked from the main worktree) |
|---|---|---|---|---|
| `cat-file -e` (today) | pass | pass | pass | pass |
| `merge-base --is-ancestor … HEAD` | exit 1 | exit 1 | exit 0 | exit 1 |
| `for-each-ref --contains` | 0 lines | 1 line (`refs/tags/t1`) | 0 lines | 0 lines |
| membership in `git rev-list --all` | **absent** | present | present | present |
| membership in `git rev-list --branches --tags` | absent | present | **absent** | absent |

- `for-each-ref --contains` exits **0 either way**; only its output separates
  the cases. A code-only test calls every citation reachable.
- `rev-list --all` is documented as "all the refs in `refs/`, along with
  `HEAD`" and, measured above, also covers a linked worktree's `HEAD` — a
  strict **superset** of the draft's `HEAD`-ancestor ∪ `for-each-ref`
  predicate, in one command with no exit-code trap.
- `--branches --tags` (excluding `refs/remotes`) is strictest and **wrong for
  the purpose**: a commit only `refs/remotes/origin/*` contains is one the
  local repository has evidence is *already on the remote* — exactly what CI's
  clone holds. Excluding remotes turns the best available published-ness
  evidence into a false red.
- Reflogs stay excluded: per-machine, expiring, precisely the survival a fresh
  clone does not reproduce. The draft is right to say so explicitly.
- **Shallow adds nothing new**: in a `--depth 1` clone the older commit is
  absent outright (`cat-file -e` exits 128), so today's "does not resolve"
  already fires — §16's full-history clause (`docs/v0-spec.md:3994`,
  `.github/workflows/ci.yml:171-178`).
- CI detached `HEAD`: whatever refs `actions/checkout` leaves behind (**not
  verified** — the pull-request ref layout was not measured), the checked-out
  commit is `HEAD` and the citations are its ancestors, so `rev-list --all`
  covers them by construction.

## 4. What no ref-based predicate can catch

1. **Un-pushed but ref-reachable.** A commit on a local branch that was never
   pushed is reachable, passes every predicate here, and is still absent from
   a clone of the *remote*. R5 cannot check published-ness — when a worklog
   row is written the commit is by definition not yet pushed. The draft's
   prose ("an un-pushed, orphaned or rewritten-away commit") **over-claims**.
2. **Reachable but not transportable.** Reachability is necessary, not
   sufficient. Observed **in this repository, this session**:
   `git clone --no-local <this checkout> <dst>` and the `file://` form both
   fail with `remote: fatal: bad tree object 13af535b…` /
   `git upload-pack: aborting due to possible repository corruption`, while
   `git clone --no-hardlinks` succeeds. `git fsck` reports `broken link from
   commit 541ff4e7ac2264361b40e25619b63f04296ca11e to tree 13af535b…` and a
   second broken link to a missing blob. That commit **is** reachable —
   `git for-each-ref --contains 541ff4e…` prints `refs/heads/main`, and
   `merge-base --is-ancestor 541ff4e… HEAD` exits 0 — so every predicate in §3
   calls it green. The damage is confined to the unpushed range:
   `git rev-list --objects origin/main` exits 0 while
   `git rev-list --objects HEAD` exits 128 (`origin/main` = `b24bcc07`,
   `HEAD` = `c5e0636e`, 16 commits apart). No worklog citation names it
   (`grep -c 541ff4e .selftracked/dump.sql` → 0). Consequences: the rule must
   **state** that it checks reachability, not object-graph completeness; the
   `--no-local` rehearsal rider must say what a "possible repository
   corruption" message means, or the first operator to follow the new recipe
   reads a source defect as a rehearsal failure; and **`git push` of `main`
   will fail in this state** (§7).

## 5. Options

**A — extend R5, draft's implementation** (`HEAD`-ancestor ∪ `for-each-ref
--contains`, per citation, two messages). Catches the orphan; misses §4's two
residues; false red only for a commit whose sole holder is a *detached* linked
worktree (measured: both legs say no, `rev-list --all` says yes). Cost 1.634 s
against today's 0.755 s here, 2.595 s worst case at 1001 refs. Spec cost: one
rewritten R5 row plus partition prose; partition unchanged; zero migration red.

**B — a new rule.** The next free id is **R18**: R14 is not free — it was
folded into R1 and the spec still says so (`docs/v0-spec.md:2499`,
`docs/v0-spec.md:2538`, `docs/v0-spec.md:2383`) — and R17 is the highest live
id (`docs/v0-spec.md:2553`). Identical detection to A at identical git cost,
plus a second table row, fixture family and partition placement, and a split
of one obligation ("a citation is evidence a fresh agent can use") across two
ids. The two-message requirement — the only thing wanting separation — is
satisfied inside one rule. **No detection gain, more spec.**

**C — no rule change; fix the guide only.** Zero code, zero false-red risk, no
local detection window: the state stays green until someone clones, and CI —
which clones from the *remote*, not the operator's store — reports it as "does
not resolve", worded as a typo, arriving late and remotely. That is exactly
#237's complaint. Worse, here the `--no-local` rehearsal command is currently
**unrunnable** (§4.2). The guide fix is necessary, not sufficient.

**D — the definition.** Settled by §3: **membership in `git rev-list --all`**
("reachable from any ref, or from `HEAD`"), reflogs excluded, `refs/remotes`
deliberately included.

**E — write time.** Rejected, recorded so it is not re-opened: the
spec fixes `--commits` as grammar-only with no git resolution at write time
(`docs/v0-spec.md:2374`) and the verbs do exactly that
(`internal/verb/worklog.go:56`); a git call in the write path needs its own
amendment and buys nothing — the operator commits, then records.

**F — the implementation shape.** One `git rev-list --all` into a set, one
`git cat-file --batch-check` normalizing every citation to a full objectname.
Measured mechanics: one output line per input line **in input order**;
`%(objectname) commit <size>` for a hit, `<input line> missing` for a miss; a
7-hex abbreviation resolves to the full sha; a leading-dash token read from
stdin is inert (`-x^{commit} missing`, exit 0), *removing* the argv surface
ADR 0001 §1 names rather than relying on the guard; `-z` (NUL-delimited input)
exists at 2.54.0 and removes any embedded-newline splitting hazard without
depending on R17 having run. Two processes, whatever the citation count.

**G — `rev-list --all --objects`.** Rejected: measured, it exits **128** here
(`fatal: missing blob object 1378bf66…`) because it walks trees and blobs — a
repository-integrity check at unbounded cost with the wrong subject. The
commit-only `rev-list --all` is unaffected by that damage (606 lines).

## 6. Decision

**Adopt A's rule, with D's definition and F's implementation, plus C's guide
rider.** One rule (R5), one added obligation, two messages, two processes.
Runners-up: **B** buys no detection for a second table row and fixture family;
**C** alone leaves no local detection window and is, today, an unrunnable
command; **E** contradicts a settled spec clause for no gain; **G** is the
wrong subject at unbounded cost. Within A, the draft's per-citation
implementation loses to the batch on every measured axis: 2.2× today's cost
(3.4× at 1001 refs) where the batch is 0.04× of it; an exit-code trap the spec
then has to warn about; and a predicate that is a strict subset of
`rev-list --all` with no compensating precision.

### Deltas the chosen option requires against the current draft

1. **Implementation** (draft §"Code at application time"): replace
   `commitReachable` and its two per-citation `exec` calls with a batch —
   `git rev-list --all` collected into a `map[string]struct{}`, plus one
   `git cat-file --batch-check -z` fed every citation token as
   `<token>^{commit}` and consumed in order. That single pass yields **both**
   verdicts: `missing` → the existing "does not resolve"; a full objectname
   absent from the set → the new message. Quote §2's numbers.
2. **Normative text** (draft delta §1): state the *predicate* — "reachable
   from at least one ref or from `HEAD`" — not the command. Drop the
   `for-each-ref --contains` sentence and its exit-code warning: it freezes a
   mechanism this decision does not use. Keep the reflog exclusion; add a
   clause saying `refs/remotes` counts, with §3's reason.
3. **Correct the over-claim** (draft §"What changes" item 3 and delta §1): the
   second message's cause is an **orphaned or rewritten-away** commit; an
   un-pushed commit on a local branch passes, and the text must not imply
   otherwise.
4. **Add a stated residue** to the R5 row: reachability is necessary, not
   sufficient — a reachable commit whose tree or blob objects are missing is
   equally untransportable; that is `git fsck`'s subject, not R5's, so R5's
   green is not a transport guarantee. §4.2 is the evidence.
5. **Guide rider** (draft delta §4): keep the `--no-local` change; add that a
   `remote: fatal: bad … object` / "possible repository corruption" failure
   during the rehearsal clone is a finding **about the source repository**, to
   be diagnosed with `git fsck`, not a rehearsal failure. Drop the drafter's
   note about `--no-local` being slower: here `--no-hardlinks` took 0.215 s and
   `--no-local` could not complete (§4.2), so the claim is unmeasured.
6. **Argv guard**: keep it, its message and its position (a tested contract,
   `internal/verify/r5_argv_test.go:13`), noting that under `--batch-check` the
   token would be inert anyway — belt and braces, and
   `TestR5RefusesALeadingDashCitation` stays unchanged.
7. **Tests** (draft §"Test obligations"): keep the orphan, tag-only-green and
   two-messages fixtures; add a green case for a commit contained only by a
   `refs/remotes/*` ref (what clause item 2 adds). The fast/full matrix seed
   (`internal/verify/verify_test.go:1384-1390`) and `TestR5CommitResolution`
   (`internal/verify/verify_test.go:412-436`) stay as they are plus the new
   cases; `docs/v0-test-design.md`'s `TC-WLOG` family continues past
   `TC-WLOG-48` (`docs/v0-test-design.md:2001`).
8. **Unchanged**: the partition (R5 stays outside the fast set,
   `docs/v0-spec.md:2500`, `docs/v0-spec.md:2519-2529`), the data source
   (`worklog.commits` only), the `legacy:` exemption
   (`internal/verify/rules_fs.go:260-262`), the write-time grammar gate
   (`docs/v0-spec.md:2374`), the exit-code contract.

## 7. Open questions for the owner

1. **The repository is damaged in its unpushed range** (§4.2): a commit
   reachable from `refs/heads/main` has a missing tree, `git push` of `main`
   will fail, and no negotiated clone of this checkout can succeed. Outside
   #237; needs an owner decision on repair.
2. **`refs/stash` and `refs/notes`**: `rev-list --all` includes them. Keeping
   them is a green-side widening only (it can never create a false red); the
   recommendation is to keep the definition simple and say so. Confirm.
3. **The §4 residues**: accept them as stated boundaries of R5, or open a
   follow-up for an `fsck`-class check? #247 already holds the sibling
   existence-only blindness in `authorDate`
   (`internal/verb/import_dates.go:224`).
