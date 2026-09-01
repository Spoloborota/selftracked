# Change: R5 is reachable, not merely resolvable

Target: `docs/v0-spec.md` §7's R5 row (`docs/v0-spec.md:2542`, the whole of
R5's normative text today) and the surrounding partition prose that names R5
among the rules outside the fast set (`docs/v0-spec.md:2500`,
`docs/v0-spec.md:2519-2528`), plus §16's full-history clause which states why
CI needs the objects (`docs/v0-spec.md:3994`). Revision bump: **revision next**
at application time (revision 3.123 is current in the working tree at drafting,
`docs/v0-spec.md:13`; the history's last line is "(rev 3.123) → this revision."
at `docs/v0-spec.md:1316`) — stated as "next" rather than 3.124 because a
sibling S1 amendment may land first. Riders: `docs/migration-guide.md` §6 (the
rehearsal clone command, `docs/migration-guide.md:209`),
`docs/v0-test-design.md` (`TC-WLOG` rows), and the code —
`internal/verify/rules_fs.go` with its tests.

## Why the rule is wrong as written

**R5 is specified, and implemented, as object EXISTENCE.** The rule's entire
normative text is one cell: "Non-`legacy:` commits resolve via `git cat-file`"
(`docs/v0-spec.md:2542`). The implementation matches it exactly —
`commitResolves` (`internal/verify/rules_fs.go:555-561`) runs
`git -C <base> cat-file -e <ref>^{commit}` and reports the violation "cites
%q, which does not resolve" when that exits non-zero
(`internal/verify/rules_fs.go:286-291`). `cat-file -e` consults no ref: it asks
whether the object is in the store and peels to a commit. Nothing anywhere in
the spec connects R5 to reachability; §16's full-history requirement
(`docs/v0-spec.md:3994`) is about *depth* — a shallow checkout holds none of
the objects — and says nothing about an object that is present but referenced
by nothing.

**That gap is a real, observed state, not a theoretical one.** The
import-verification round of 2026-08-31 found a worklog row citing a parentless
root commit reachable from no ref; R5 stayed green because the object sits in
the local store. The finding is recorded in the tracked trail as task **#237**'s
create event (`.selftracked/dump.sql:1838`), which states the mechanism and
both candidate repairs; the surviving evidence is quoted from there rather than
from the round's private report.

**Probe, re-run in this session** (git 2.54.0, throwaway repository, a seed
commit plus an orphan built with `git write-tree` + `git commit-tree` and
pointed at by no ref):

| command | exit / output |
|---|---|
| `git cat-file -e <orphan>^{commit}` | **exit 0** — R5 calls this green |
| `git merge-base --is-ancestor <orphan> HEAD` | exit 1 |
| `git for-each-ref --contains <orphan>` | exit 0, **0 lines of stdout** |
| `git merge-base --is-ancestor <seed> HEAD` | exit 0 |
| `git for-each-ref --contains <seed>` | exit 0, `… commit refs/heads/main` |

So `for-each-ref --contains` answers "reachable from some ref" in one call
whose *exit code is 0 either way* — the signal is whether it printed anything.

**The transport half is what makes the green a lie.** Cloned four ways from
that same repository, then asked for the orphan:

| clone | `git cat-file -e <orphan>^{commit}` in the clone |
|---|---|
| `git clone <local path>` | **exit 0** — object copied |
| `git clone --no-hardlinks <local path>` | **exit 0** — object copied |
| `git clone --no-local <local path>` | exit 128, `fatal: Not a valid object name …` |
| `git clone file://<local path>` | exit 128, `fatal: Not a valid object name …` |

`--no-hardlinks` is the guide's own rehearsal command
(`docs/migration-guide.md:209`), and the probe shows it copies the whole object
store exactly as a bare local clone does — the flag only declines to hardlink.
**The rehearsal is therefore structurally blind to this defect**: every
rehearsal round runs `selftracked verify` (`docs/migration-guide.md:213`, "the
round's gate: 0 violations") against a clone that carries the unreachable
object, so the gate is green in rehearsal and red the moment a real remote is
involved. `--no-local` and `file://` force the pack negotiation a genuine fetch
performs, and both drop the object entirely.

**The consequence R5 exists to prevent is exactly the one it lets through.**
The spec's own definition of a worklog is "done is proven by a commit range a
fresh agent can `git show`" (`docs/v0-spec.md:1406`). A commit reachable from
no ref is gc-eligible, is transported by no fetch or clone that negotiates a
pack, and is invisible to §16's full-history CI checkout — so it proves nothing
to a fresh agent, and the citation flips red later, on a clean run, for a row
the local gate blessed.

## What changes

R5's obligation becomes **resolve AND reachable**, with two distinct messages.

1. **The normative clause.** Every non-`legacy:` cited sha — both endpoints of
   a range, which `commitRefs` already expands
   (`internal/verify/rules_fs.go:533-553`) — must resolve via `git cat-file`
   **and** be reachable: an ancestor of `HEAD`, or contained by at least one
   ref (`git for-each-ref --contains` printing at least one line).
2. **Reflog-only survival does not count.** A reflog entry expires and is
   per-machine; a citation whose only survival is a reflog is precisely the
   citation a fresh clone will not have. The clause says so explicitly so that
   a later implementer does not reach for `--walk-reflogs` as a kindness.
3. **The existing message is unchanged for the existing case.** A token that
   resolves to nothing keeps `worklog <epic>/<seq> cites %q, which does not
   resolve`; the leading-dash argv guard keeps its own message and its position
   ahead of both git calls (`internal/verify/rules_fs.go:274-285`). The new
   case gets its own sentence: `worklog <epic>/<seq> cites %q, which resolves
   but is reachable from no ref`. The two are separated because the repairs
   differ — the first is a typo in the cell, the second is an un-pushed,
   orphaned or rewritten-away commit, and a shared message would send the
   operator to fix the wrong thing.
4. **The partition does not change, and the spec says why.** R5 stays outside
   the fast set (`docs/v0-spec.md:2500`, `docs/v0-spec.md:2519`) — it is
   git-bound before and after, and the added check is one more `git` invocation
   in the same cost class as the one already there. It is not promoted into the
   pre-commit gate and not demoted out of full `verify`/CI: an amendment that
   silently moved a rule between partitions would change what a commit means,
   which is not this change's subject.

## Code at application time

- `internal/verify/rules_fs.go` — a new helper beside `commitResolves`
  (`:555-561`):

  ```go
  // commitReachable reports whether ref is reachable from some ref, not
  // merely present in the object store.
  func commitReachable(ctx context.Context, base, ref string) bool {
      if exec.CommandContext(ctx, "git", "-C", base,
          "merge-base", "--is-ancestor", ref, "HEAD").Run() == nil {
          return true
      }
      out, err := exec.CommandContext(ctx, "git", "-C", base,
          "for-each-ref", "--contains", ref).Output()
      return err == nil && len(bytes.TrimSpace(out)) > 0
  }
  ```

  Fixed argv, no shell, matching the existing helpers' construction and their
  `//nolint:gosec` justification comment. **`for-each-ref --contains` is
  judged on stdout, never on its exit code** — the probe above shows it exits 0
  with empty output for an unreachable object; a code-only test would call every
  citation reachable.
- `r5` (`internal/verify/rules_fs.go:255-298`) calls it inside the existing
  `for _, ref := range commitRefs(commits)` loop, after `commitResolves`
  succeeds and after the leading-dash guard, appending the new violation.
- **Cost, stated:** at most two extra `git` invocations per citation, and only
  for citations that already resolve — an unresolvable token short-circuits at
  the existing check. The `HEAD`-ancestor probe is tried first because it is the
  common case and the cheaper of the two.
- `gitPresent` (`internal/verify/rules_fs.go:565-571`) is untouched; its
  precondition error still aborts the run.

## Test obligations

Extend `TestR5CommitResolution` (`internal/verify/verify_test.go:412-436`), or
add a sibling in the same file, and add the matching design rows:

1. **The orphan fixture.** In the harness repository, build a parentless commit
   with `git write-tree` + `git commit-tree` (no parent, no ref) and cite it
   from a DONE worklog row → R5 reports the **"reachable from no ref"** message
   for that row. No fixture in the tree constructs such an object today (no
   occurrence of `commit-tree` in any test or `.txtar`), so this is new ground
   rather than a regression guard.
2. **The existing cases stay put.** The garbage token
   `deadbeefdeadbeefdeadbeef` (`internal/verify/verify_test.go:427`) still
   reports **"does not resolve"** and not the new message; the real `HEAD` sha
   stays green; the `legacy:` cell stays exempt. The assertion that exactly one
   R5 violation fires (`:433-435`) is what pins the separation.
3. **Tag-only reachability is green.** Commit on a branch, tag it, delete the
   branch, cite the sha → green. This pins "contained by at least one ref"
   rather than "on the current branch". Probed in this session: for such a sha
   `git merge-base --is-ancestor <sha> HEAD` exits **1** while
   `git for-each-ref --contains <sha>` prints `… commit refs/tags/t1` — so a
   `HEAD`-ancestor-only implementation would report a false violation, and this
   test is what catches it.
4. **The argv guard is unmoved.** `TestR5RefusesALeadingDashCitation`
   (`internal/verify/r5_argv_test.go`) must still see "is not a revision", which
   proves the guard still fires ahead of *both* git calls.
5. **The fast/full matrix** (`internal/verify/verify_test.go:1384-1391`, the
   `"R5"` seed) is unchanged — R5 stays in the non-fast partition, and this
   test is the executable statement of that.

## What does not change

- **`legacy:` cells.** They are skipped by name in the SQL
  (`internal/verify/rules_fs.go:260-262`) and stay skipped; the relaxation is
  untouched in both directions.
- **R5's data source.** `worklog.commits` only. `epic_criteria.evidence` is not
  an R5 input today and does not become one.
- **The fast set.** No rule moves between partitions; `--fast` still skips R1,
  R2, R3, R5, R11 and R13 (`docs/v0-spec.md:2500`).
- **The commits-cell shape gate.** `story done --commits` stays grammar-only at
  write time with no git resolution (`docs/v0-spec.md:2374`); R5 keeps the
  whole post-hoc obligation, now a wider one.
- **Import's own author-date derivation.** `authorDate`
  (`internal/verb/import_dates.go`) runs `git show -s --format=%aI <sha>^{commit}`
  and carries the identical existence-only blindness, so an orphan citation
  still yields a git-derived date at import time. That is deliberately **out of
  scope here** and is held by task **#247** (NEEDS-TRIAGE, parked "Follow-up to
  #237; sequenced after the R5 reachability amendment lands"), so this change
  is not silently narrower than it looks.
- No schema change, no schema-version bump, no new verb, no new flag, no new
  refusal token, no exit-code change. R5's red is the red it already had.

## Riders at application time

- **`docs/migration-guide.md` §6** (heading at `:202`): the clone command at
  `:209` changes and the section gains two sentences — the exact text is in the
  delta below. This is the half of the defect the code cannot fix: without it,
  the rehearsal keeps validating against a copy that carries objects a real
  remote would drop.
- **`docs/v0-test-design.md`** (Revision 71 at drafting,
  `docs/v0-test-design.md:3`): new `TC-WLOG` rows after `TC-WLOG-48`
  (`docs/v0-test-design.md:2001`, the current highest in the family), in the
  same value-regimes table that already holds R5's rows
  (`docs/v0-test-design.md:1963-1968`). §13's counts are recomputed by
  `scripts/check-test-design.py`, never by hand.
- **No `docs/v0-entity-state-reference.md` change** — checked rather than
  assumed at application: R5's subject is a worklog cell's *content* against
  git, and no entity moves between states.

## Status

Status: **drafted 2026-09-01, not yet accepted** · task **#237** ("R5 accepts
store-resolvable but ref-unreachable commits; guide's local-clone rehearsal
cannot catch it"), homed to epic `pilot-rework` (story S1) · review tier
**FULL** (plan §5, D-EP7 — mandatory for anything touching the spec).

Owner's ruling: _pending_. To be quoted here verbatim with its date and where
it is recorded, before any delta is applied.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §7 — the R5 row

`docs/v0-spec.md:2542`. Before:

> | R5 | Non-`legacy:` commits resolve via `git cat-file` |

After:

> | R5 | Non-`legacy:` commits **resolve and are reachable** (amendment
> `r5-reachable-not-merely-resolvable`): every cited sha — both endpoints of a
> range — resolves via `git cat-file` **and** is an ancestor of `HEAD` or is
> contained by at least one ref (`git for-each-ref --contains`, judged on its
> output and never on its exit code, which is 0 either way). Store resolution
> alone is not evidence: a parentless object pointed at by no ref resolves in
> the local store, is transported by no fetch or clone that negotiates a pack,
> and is gc-eligible — so a citation the local run blessed goes red on §16's
> full-history CI checkout and in every fresh clone, which is the failure this
> clause exists to catch at the source. **Reflog-only survival does not
> count**: a reflog entry expires and is per-machine, so it is exactly the
> survival a fresh clone will not reproduce. The two failures carry **two
> messages** — a token that resolves nowhere keeps the existing "does not
> resolve", a token no ref contains is reported as reachable from no ref —
> because the repairs differ: the first is a typo in the cell, the second is an
> un-pushed or orphaned commit |

### 2. `docs/v0-spec.md` §7 — the partition prose

`docs/v0-spec.md:2528`, inside the sentence that already explains why CI needs
a full-history checkout. Before:

> materializing the database from the tracked dump with `load`, the database
> being gitignored by design (§9), on a **full-history** checkout, since R5
> resolves cited commits against git and a shallow one holds none of them;

After:

> materializing the database from the tracked dump with `load`, the database
> being gitignored by design (§9), on a **full-history** checkout, since R5
> resolves cited commits against git and a shallow one holds none of them —
> and R5's reachability clause is the reason a *local* copy is not a substitute
> for that checkout: git's local transport copies the whole object store,
> unreachable objects included, so a rehearsal run against one sees green where
> a negotiated fetch sees red (amendment
> `r5-reachable-not-merely-resolvable`);

R5's membership of the non-fast set (`docs/v0-spec.md:2500`,
`docs/v0-spec.md:2519`) is **not edited**: the rule was git-bound before this
change and is git-bound after it, in the same cost class.

### 3. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: "revision 3.123" → the next revision. The history's
closing line "(rev 3.123) → this revision." (`docs/v0-spec.md:1316`) becomes,
in the established shape:

> (rev 3.123) → R5 is reachable, not merely resolvable: the rule's whole
> normative text asked cited commits to "resolve via `git cat-file`", which
> asks the object store and consults no ref, so a parentless commit pointed at
> by no ref passed as evidence — and the migration guide's rehearsal recipe
> cloned a local path, which copies the entire object store including such
> objects, making every rehearsal round structurally blind to it while §16's
> full-history CI checkout and any negotiated fetch would report the citation
> red. R5 now requires **resolution and reachability**: each cited sha, both
> endpoints of a range included, is an ancestor of `HEAD` or is contained by at
> least one ref, with reflog-only survival explicitly not counting, and the two
> failures carry two messages because a typo and an un-pushed commit are
> different repairs. The rule keeps its data source (`worklog.commits`), its
> `legacy:` exemption and its place outside the fast set — it was git-bound
> before and is git-bound after — and the guide's rehearsal clone becomes
> `--no-local` so the rehearsal exercises the transport CI will. No schema
> change, no new verb, no new flag, no new refusal token, no exit-code change
> (`r5-reachable-not-merely-resolvable`, §7, §16; task **#237**, from the
> 2026-08-31 import-verification round)
> (rev <next>) → this revision.

### 4. `docs/migration-guide.md` §6 — the rehearsal clone

`docs/migration-guide.md:209`, inside the recipe block at `:208-214`. Before:

> ```sh
> git clone --no-hardlinks /path/to/project work/local/pilot-client
> ```

After:

> ```sh
> git clone --no-local /path/to/project work/local/pilot-client
> ```

And, appended as a new paragraph after the existing `origin`-explanation
paragraph (`docs/migration-guide.md:216-222`, which ends "A copy made any other
way does not have this property — see section 8."):

> `--no-local` is doing real work here, and it is not the flag this recipe used
> to carry. Cloning a local path — with or without `--no-hardlinks`, which only
> declines to hardlink — copies the **whole object store**, including commits
> reachable from no ref, so a citation that only a stale local object supports
> would resolve in the rehearsal clone and pass `verify` there while failing on
> CI's full-history checkout and in every real fetch. `--no-local` forces the
> pack negotiation a genuine remote performs, so those objects do not ride
> along and R5's reachability clause is exercised the way CI will exercise it.
> `git clone file:///path/to/project` is the equivalent form and forces the
> same transport.

### 5. `docs/v0-test-design.md` — three `TC-WLOG` rows

Header revision 71 → 72 with the date of landing. Appended to the
value-regimes table that holds `TC-WLOG-19`–`TC-WLOG-25`
(`docs/v0-test-design.md:1962-1968`), continuing the family's numbering past
`TC-WLOG-48` (`docs/v0-test-design.md:2001`) — final ids confirmed at landing:

> | TC-WLOG-49 | E-WORKLOG / Invariant (f) × R5 (reachability) | contract | unit | DONE row citing a parentless commit built with `git write-tree` + `git commit-tree` and pointed at by no ref → `verify` → R5 red with the **reachable-from-no-ref** message, not the "does not resolve" one | spec:§7, `#237` |
> | TC-WLOG-50 | E-WORKLOG / Invariant (f) × R5 (tag-only reachability) | contract | unit | DONE row citing a commit reachable only through a tag (committed on a branch, tagged, branch deleted) → `verify` → R5 green; the case that separates "contained by at least one ref" from "ancestor of `HEAD`" | spec:§7, `#237` |
> | TC-WLOG-51 | E-WORKLOG / Invariant (f) × R5 (the two messages) | contract | unit | one tracker carrying an unresolvable sha-shaped token, an unreachable-but-resolvable object and a `legacy:` cell → `verify` → exactly two R5 violations, each with its own message, the `legacy:` cell exempt | spec:§7, `#237` |

A revision history paragraph records the landing in that document's own shape;
§13's counts are recomputed by `scripts/check-test-design.py`, never by hand.

### 6. Code — exact shape

- `commitReachable(ctx context.Context, base, ref string) bool` added beside
  `commitResolves` in `internal/verify/rules_fs.go`; `bytes` added to the
  import block if not already present.
- `r5`'s loop gains the second branch and its `rules.Violation` with the
  message `worklog %s/%d cites %q, which resolves but is reachable from no ref`.
- Test file changes per the obligations above. Exact line anchors **to be
  filled at landing** — the file moves under its own edits.

## Drafter's notes

1. **`for-each-ref --contains` is O(refs) per citation.** On this repository
   it is trivial; on a host with thousands of remote-tracking refs it is not,
   and R5 runs it once per citation that resolves. The `HEAD`-ancestor probe
   first keeps the common case at one cheap call, but the worst case (many
   citations on side branches) is real and unmeasured here.
2. **The tag-only test is load-bearing, not decorative.** An implementer who
   reads only the R5 row's first clause could ship `merge-base --is-ancestor`
   alone; the probe shows that reports a false violation for a tag-only commit.
   Flagging it because the failure mode is a *false red on legitimate history*.
3. **The guide edit narrows what the rehearsal proves in one other way,
   unstated above**: `--no-local` clones are slower on large hosts. Worth the
   owner knowing before the guide tells every adopter to use one.
