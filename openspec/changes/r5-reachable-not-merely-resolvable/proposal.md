# Change: R5 is reachable, not merely resolvable

Target: `docs/v0-spec.md` §7's R5 row (`docs/v0-spec.md:2542`, the whole of
R5's normative text today) and the surrounding partition prose that names R5
among the rules outside the fast set (`docs/v0-spec.md:2500`,
`docs/v0-spec.md:2519-2529`), plus §16's full-history clause which states why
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
create event (`.selftracked/dump.sql:1839`), which states the mechanism and
both candidate repairs; the surviving evidence is quoted from there rather than
from the round's private report.

**Probe, measured in the options research** (git 2.54.0, throwaway
repositories; `docs/research/2026-09-01-r5-reachability-options.md` §3): four
objects — an orphan built with `git write-tree` + `git commit-tree` and pointed
at by no ref; a commit reachable only through a tag (branch deleted); an
ordinary `HEAD` ancestor; and a commit whose only holder is a **detached linked
worktree**:

| object | `cat-file -e` | `merge-base --is-ancestor … HEAD` | member of `git rev-list --all` |
|---|---|---|---|
| orphan, no ref | **exit 0** — R5 calls this green | exit 1 | **absent** |
| tag-only | exit 0 | exit 1 | present |
| `HEAD` ancestor | exit 0 | exit 0 | present |
| detached linked worktree | exit 0 | exit 1 | present |

**The predicate this amendment adopts is membership in `git rev-list --all`** —
git documents that walk as "all the refs in `refs/`, along with `HEAD`", and the
measurement above shows it also covers a linked worktree's `HEAD`.
`git for-each-ref --contains` was measured as the alternative and was **not
chosen**, for three reasons: it exits **0 either way**, so only its output
separates the cases and a code-only test would call every citation reachable; it
is O(refs) per citation, where `rev-list --all` is one process for the whole
run; and its answer, even unioned with the `HEAD`-ancestor probe, is a strict
*subset* of `rev-list --all` — it reports a false violation for the
worktree-only row above, with no compensating precision anywhere.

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

**What this does not become — the residue, stated rather than implied.**
Reachability is *necessary*, not *sufficient*: a reachable commit whose tree or
blob objects are missing is equally untransportable, and no ref-based predicate
sees that. The research observed exactly that state in this repository —
`git clone --no-local` and the `file://` form of this checkout both fail with
`remote: fatal: bad tree object …` / `git upload-pack: aborting due to possible
repository corruption`, on a commit that `refs/heads/main` contains and that
every reachability predicate considered here calls green
(`docs/research/2026-09-01-r5-reachability-options.md` §4.2). That is
`git fsck`'s subject, not R5's, so the rule must **say** it checks reachability
and not object-graph completeness. R5 equally cannot check *published-ness*: a
commit on a local branch that was never pushed is reachable and stays green,
which is the correct behaviour — when a worklog row is written the commit is by
definition not yet pushed.

## What changes

R5's obligation becomes **resolve AND reachable**, with two distinct messages.

1. **The normative clause states a predicate, not a command.** Every
   non-`legacy:` cited sha — both endpoints of a range, which `commitRefs`
   already expands (`internal/verify/rules_fs.go:533-553`) — must resolve via
   `git cat-file` **and** be **reachable from at least one ref or from
   `HEAD`**. The spec fixes the question; how an implementation answers it is
   the implementation's business, which is what lets the check land as one
   batch pass rather than as per-citation probes.
2. **`refs/remotes` counts; reflog-only survival does not.** A commit that only
   a remote-tracking ref contains is one this repository has evidence is
   *already on the remote* — precisely what CI's clone will hold — so excluding
   `refs/remotes` would turn the best available published-ness evidence into a
   false red. A reflog entry, by contrast, expires and is per-machine; a
   citation whose only survival is a reflog is exactly the citation a fresh
   clone will not have. The clause says both explicitly so that a later
   implementer neither narrows to `--branches --tags` nor reaches for
   `--walk-reflogs` as a kindness.
3. **The existing message is unchanged for the existing case.** A token that
   resolves to nothing keeps `worklog <epic>/<seq> cites %q, which does not
   resolve`; the leading-dash argv guard keeps its own message and its position
   ahead of the git calls (`internal/verify/rules_fs.go:274-285`). The new
   case gets its own sentence: `worklog <epic>/<seq> cites %q, which resolves
   but is reachable from no ref`. The two are separated because the repairs
   differ — the first is a typo in the cell, the second is an **orphaned or
   rewritten-away** commit — and a shared message would send the operator to
   fix the wrong thing. The new message's cause list stops there on purpose: a
   commit that is merely un-pushed is reachable and stays green.
4. **The rule states its residue.** R5's green is not a transport guarantee:
   reachability is necessary, not sufficient, and a reachable commit with a
   missing tree or blob is `git fsck`'s subject rather than R5's. Saying so in
   the row is what stops a later reader from reading a green R5 as "this
   history clones".
5. **The partition does not change, and the spec says why.** R5 stays outside
   the fast set (`docs/v0-spec.md:2500`, `docs/v0-spec.md:2519`) — it is
   git-bound before and after, and the batch implementation makes it *cheaper*
   than it is today while adding the check (§"Code at application time"). It is
   not promoted into the
   pre-commit gate and not demoted out of full `verify`/CI: an amendment that
   silently moved a rule between partitions would change what a commit means,
   which is not this change's subject.

## Code at application time

**The check is a batch, not a per-citation probe.** `r5`
(`internal/verify/rules_fs.go:255-298`) collects every citation token from
`commitRefs` across all scanned rows first, then answers the whole set with
**two** `git` processes, whatever the citation count:

1. `git rev-list --all` — one process, its stdout read into a
   `map[string]struct{}` of full objectnames. This is the predicate: git
   documents the walk as "all the refs in `refs/`, along with `HEAD`", so
   `refs/remotes` is included and reflogs are not, exactly as the rule states.
2. `git cat-file --batch-check -z`, fed every token as `<token>^{commit}` on
   stdin. Measured mechanics: one output line per input line **in input order**;
   `%(objectname) commit <size>` for a hit and `<input line> missing` for a
   miss; a 7-hex abbreviation resolves to the full sha, which is what makes the
   set lookup in step 1 work.

That single pass yields **both** verdicts. `missing` → the existing "does not
resolve". A full objectname that is absent from the step-1 set → the new
"resolves but is reachable from no ref". Fixed argv, no shell, matching the
existing helpers' construction and their `//nolint:gosec` justification comment.

- **Cost, measured** (`docs/research/2026-09-01-r5-reachability-options.md` §2;
  this repository, **93** citation tokens, **3** refs, **606** commits): the
  current per-token `cat-file -e` shape takes **0.755 s**; a per-citation
  implementation of the new check — `cat-file -e`, then
  `merge-base --is-ancestor`, then a per-token ref scan on a miss — takes
  **1.634 s**; the batch takes **0.029 s**. In a throwaway repository scaled to
  1001 refs the per-citation shape reaches 2.595 s while the batch stays at
  0.020 s. The batch therefore makes R5 **cheaper than it is today** while
  adding an obligation, which is why the partition argument above holds without
  qualification.
- **The leading-dash argv guard stays** — its message, its position and
  `TestR5RefusesALeadingDashCitation` (`internal/verify/r5_argv_test.go:13`)
  are all unchanged (`internal/verify/rules_fs.go:274-285`). Under
  `--batch-check` such a token is read from **stdin** rather than argv and is
  inert there (it simply reports `missing`, exit 0), so the guard becomes belt
  and braces rather than the only defence — which is a strengthening of ADR
  0001's argument-injection posture, not a weakening, and no reason to remove a
  tested contract.
- **`-z` rather than newline framing.** NUL-delimited input exists at git 2.54.0
  and removes any embedded-newline splitting hazard in a stored cell without
  depending on R17 having run first.
- `gitPresent` (`internal/verify/rules_fs.go:565-571`) is untouched; its
  precondition error still aborts the run. `commitResolves`
  (`internal/verify/rules_fs.go:555-561`) is superseded by the batch and is
  removed with its call site, not left dead.
- **`git rev-list --all --objects` is deliberately not used.** It walks trees
  and blobs, which makes it a repository-integrity check at unbounded cost with
  the wrong subject — and it exits 128 in this very repository today
  (`docs/research/2026-09-01-r5-reachability-options.md` §5 G). The commit-only
  `rev-list --all` is unaffected.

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
   branch, cite the sha → green. This pins "reachable from at least one ref"
   rather than "on the current branch". Measured: for such a sha
   `git merge-base --is-ancestor <sha> HEAD` exits **1** while the sha is a
   member of `git rev-list --all`
   (`docs/research/2026-09-01-r5-reachability-options.md` §3) — so a
   `HEAD`-ancestor-only implementation would report a false violation, and this
   test is what catches it.
4. **`refs/remotes`-only reachability is green** — the new case the clause's
   `refs/remotes` sentence adds. Commit, point a `refs/remotes/origin/*` ref at
   it, delete every local branch and tag that reaches it, cite the sha → green.
   Without it, an implementer who narrows the walk to `--branches --tags` ships
   a false red on the commonest legitimate shape there is: work already on the
   remote.
5. **The argv guard is unmoved.** `TestR5RefusesALeadingDashCitation`
   (`internal/verify/r5_argv_test.go:13`) must still see "is not a revision",
   which proves the guard still fires ahead of the git calls.
6. **The fast/full matrix** (`internal/verify/verify_test.go:1384-1390`, the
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

- **`docs/migration-guide.md` §6** (heading at `docs/migration-guide.md:202`):
  the clone command at `docs/migration-guide.md:209` changes and the section
  gains a paragraph — including a sentence on how to read a clone that fails
  with "possible repository corruption", which is a finding about the *source*
  repository and not a rehearsal failure. The exact text is in the delta below.
  This is the half of the defect the code cannot fix: without it,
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

Status: **accepted by the owner, 2026-09-01; applied 2026-09-01** · task
**#237** ("R5 accepts store-resolvable but ref-unreachable commits; guide's
local-clone rehearsal cannot catch it"), homed to epic `pilot-rework`
(story S1) · review tier **FULL** (plan §5, D-EP7 — mandatory for anything
touching the spec) · **applied in commit `<to be filled by the
committer>`**; the application addendum is at the end of this document.

The owner's ruling of 2026-09-01, recorded here in English by meaning:
**accept as revised, with no changes** — the revision this document carries
after the options research
(`docs/research/2026-09-01-r5-reachability-options.md`) is the one accepted,
and nothing in it is amended at acceptance. That covers the adopted
predicate (membership in `git rev-list --all`), the batch implementation
shape, the two separate messages, the `refs/remotes`-counts and
reflog-does-not-count clauses, the stated residue, and the guide's move to
`--no-local`.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §7 — the R5 row

`docs/v0-spec.md:2542`. Before:

> | R5 | Non-`legacy:` commits resolve via `git cat-file` |

After:

> | R5 | Non-`legacy:` commits **resolve and are reachable** (amendment
> `r5-reachable-not-merely-resolvable`): every cited sha — both endpoints of a
> range — resolves via `git cat-file` **and** is **reachable from at least one
> ref or from `HEAD`**. The clause fixes the predicate and not the command, so
> an implementation is free to answer it for every citation in one batch pass.
> Store resolution alone is not evidence: a parentless object pointed at by no
> ref resolves in the local store, is transported by no fetch or clone that
> negotiates a pack, and is gc-eligible — so a citation the local run blessed
> goes red on §16's full-history CI checkout and in every fresh clone, which is
> the failure this clause exists to catch at the source. **`refs/remotes`
> counts**: a commit only a remote-tracking ref reaches is one this repository
> has evidence is *already on the remote*, which is exactly what CI's clone
> holds, so excluding remotes would turn the best available published-ness
> evidence into a false red. **Reflog-only survival does not count**: a reflog
> entry expires and is per-machine, so it is exactly the survival a fresh clone
> will not reproduce. The two failures carry **two messages** — a token that
> resolves nowhere keeps the existing "does not resolve", a token nothing
> reaches is reported as reachable from no ref — because the repairs differ:
> the first is a typo in the cell, the second is an **orphaned or
> rewritten-away** commit. **Stated residue**: reachability is necessary, not
> sufficient. The rule asks about the commit object's reachability and never
> about object-graph completeness, so a reachable commit whose tree or blob
> objects are missing passes here and still cannot be cloned — that is
> `git fsck`'s subject, not R5's, and a green R5 is not a transport guarantee.
> Nor is it a claim of published-ness: a commit on a local branch that was
> never pushed is reachable and green, which is correct, because when a worklog
> row is written the commit is by definition not yet pushed |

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
> endpoints of a range included, is reachable from at least one ref or from
> `HEAD`, with `refs/remotes` counting — a commit only a remote-tracking ref
> reaches is already on the remote CI clones from — and reflog-only survival
> explicitly not counting. The clause states the predicate and not the command,
> which lets the check land as a batch (one `rev-list --all` walk plus one
> `cat-file --batch-check` pass over every citation) that is **cheaper than the
> single check it replaces**. The two failures carry two messages because a
> typo in the cell and an orphaned or rewritten-away commit are different
> repairs, and the rule states its own residue: reachability is necessary and
> not sufficient, a reachable commit with missing tree or blob objects being
> `git fsck`'s subject rather than R5's, and published-ness being outside the
> rule entirely. The rule keeps its data source (`worklog.commits`), its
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
>
> If that clone itself fails — `remote: fatal: bad object …` or
> `git upload-pack: aborting due to possible repository corruption` — the
> finding is about the **source repository**, not about the rehearsal: the
> negotiated transport is asking for objects the source's store does not have.
> Diagnose it with `git fsck` in the source, repair it there, and clone again.
> A local copy would have hidden the problem, and a `git push` of the affected
> branch would have hit the same wall later.

### 5. `docs/v0-test-design.md` — four `TC-WLOG` rows

Header revision 71 → 72 with the date of landing. Appended to the
value-regimes table that holds `TC-WLOG-19`–`TC-WLOG-25`
(`docs/v0-test-design.md:1962-1968`), continuing the family's numbering past
`TC-WLOG-48` (`docs/v0-test-design.md:2001`) — final ids confirmed at landing:

> | TC-WLOG-49 | E-WORKLOG / Invariant (f) × R5 (reachability) | contract | unit | DONE row citing a parentless commit built with `git write-tree` + `git commit-tree` and pointed at by no ref → `verify` → R5 red with the **reachable-from-no-ref** message, not the "does not resolve" one | spec:§7, `#237` |
> | TC-WLOG-50 | E-WORKLOG / Invariant (f) × R5 (tag-only reachability) | contract | unit | DONE row citing a commit reachable only through a tag (committed on a branch, tagged, branch deleted) → `verify` → R5 green; the case that separates "reachable from at least one ref" from "ancestor of `HEAD`" | spec:§7, `#237` |
> | TC-WLOG-51 | E-WORKLOG / Invariant (f) × R5 (`refs/remotes` reachability) | contract | unit | DONE row citing a commit reached only by a `refs/remotes/origin/*` ref, no local branch or tag reaching it → `verify` → R5 green; the case that forbids narrowing the walk to `--branches --tags` | spec:§7, `#237` |
> | TC-WLOG-52 | E-WORKLOG / Invariant (f) × R5 (the two messages) | contract | unit | one tracker carrying an unresolvable sha-shaped token, an unreachable-but-resolvable object and a `legacy:` cell → `verify` → exactly two R5 violations, each with its own message, the `legacy:` cell exempt | spec:§7, `#237` |

A revision history paragraph records the landing in that document's own shape;
§13's counts are recomputed by `scripts/check-test-design.py`, never by hand.

### 6. Code — exact shape

- In `internal/verify/rules_fs.go`: two helpers replace `commitResolves`
  (`internal/verify/rules_fs.go:555-561`), which is removed with its call site —
  one running `git rev-list --all` into a `map[string]struct{}`, one running
  `git cat-file --batch-check -z` over every collected token spelled
  `<token>^{commit}` and returning, per token in input order, either the full
  objectname or a miss. Both keep the existing helpers' fixed-argv, no-shell
  construction and their `//nolint:gosec` justification comment.
- `r5` (`internal/verify/rules_fs.go:255-298`) keeps its SQL, its `legacy:`
  exclusion (`internal/verify/rules_fs.go:260-262`), its `commitRefs` expansion
  (`internal/verify/rules_fs.go:531-553`) and its leading-dash guard
  (`internal/verify/rules_fs.go:274-285`); it gathers tokens per row, runs the
  two commands once for the whole scan, and emits per token either the existing
  `worklog %s/%d cites %q, which does not resolve` or the new
  `worklog %s/%d cites %q, which resolves but is reachable from no ref`.
- `gitPresent` (`internal/verify/rules_fs.go:565-571`) is unchanged and still
  runs first.
- Test file changes per the obligations above. Exact line anchors **to be
  filled at landing** — the files move under their own edits.

## Evidence

The design decided here is the one adopted in
`docs/research/2026-09-01-r5-reachability-options.md`, which measured six
options against this repository and throwaway ones at git 2.54.0:

- **§1–§2** — the gap re-derived, and the cost table this proposal quotes
  (93 citation tokens, 3 refs, 606 commits; **0.755 s** for today's shape,
  **1.634 s** for a per-citation implementation of the new check, **0.029 s**
  for the batch, and the 1001-ref scaling run).
- **§3** — the reachability predicates measured against an orphan, a tag-only
  commit, a detached `HEAD` and a detached linked worktree: the source of
  "membership in `git rev-list --all`", of the `refs/remotes` inclusion, and of
  the reflog exclusion.
- **§4** — what no ref-based predicate catches: the un-pushed-but-reachable
  case that the over-claim correction removes (§4.1), and the
  reachable-but-not-transportable case that becomes the rule's stated residue
  and the guide's `git fsck` sentence (§4.2).
- **§5–§6** — the option comparison (a new rule id, guide-only, write-time
  gating and `rev-list --all --objects` each rejected with a reason) and the
  eight deltas this revision applies.

## Drafter's notes

1. **The tag-only test is load-bearing, not decorative.** An implementer who
   reads only the R5 row's first clause could ship `merge-base --is-ancestor`
   alone; the measurement shows that reports a false violation for a tag-only
   commit. Flagging it because the failure mode is a *false red on legitimate
   history*.

## Application addendum (2026-09-01)

Applied 2026-09-01 — 6 files: `docs/v0-spec.md`, `docs/migration-guide.md`,
`docs/v0-test-design.md`, `internal/verify/rules_fs.go`,
`internal/verify/verify_test.go` and the new
`internal/verify/r5_reachability_test.go`, plus this proposal. The citations
below are the **landed** ones, re-derived from the edited files.

1. **Spec: revision 3.124.** `docs/v0-spec.md:13` reads "DRAFT, revision
   3.124 — for owner review."; the rewritten R5 row is the single table
   line at `:2573`; the partition sentence gained its local-copy clause at
   `:2556-2560`; the rev-3.123 history entry opens at `:1316` and the
   history's closing line "(rev 3.124) → this revision." is at `:1342`.
   §16 was **not** edited: its full-history clause already states the
   requirement the new clause leans on, and the delta named no §16 change.
   `docs/v0-entity-state-reference.md` was checked and needs none — no
   entity moves between states.
2. **Guide: the rehearsal clone.** `docs/migration-guide.md:209` now reads
   `git clone --no-local /path/to/project work/local/pilot-client`; the two
   new paragraphs — why `--no-local` is load-bearing, and how to read a
   clone that fails with "possible repository corruption" — are at
   `:224-233` and `:235-241`.
3. **Test-design: revision 72.** `docs/v0-test-design.md:3` reads
   "Revision 72, 2026-09-01."; the revision-72 paragraph is at `:1180`;
   rows `TC-WLOG-49`–`TC-WLOG-52` landed at `:1998-2001`, appended to the
   value-regimes table that already holds R5's rows. §13's figures,
   recomputed by `scripts/check-test-design.py` and never by hand, read
   **1824 cases** / `contract` 1598 at `:4372-4373` and `TC-WLOG | 52` at
   `:4380`.
4. **Code.** `commitResolves` is gone — no occurrence remains in the tree.
   `r5` (`internal/verify/rules_fs.go:282`) reads the table through
   `r5Citations` (`:395`, the `legacy:` exclusion untouched in its SQL),
   gets both verdicts from `r5Verdicts` (`:347`) and emits per token
   through `r5Findings` (`:307`), which carries the argv guard first and
   then the two messages. The two git processes are
   `gitReachableCommits` (`:681`, `git rev-list --all` into a
   `map[string]struct{}`) and `gitBatchResolve` (`:714`, one
   `git cat-file --batch-check -z` fed `<token>^{commit}` per citation on
   stdin). `gitPresent` (`:755`) and `commitRefs` (`:651`) are unchanged.
5. **Two shapes decided at application, both inside the accepted design.**
   (a) `gitBatchResolve` matches git's per-record output by **echo
   prefix** rather than by counting lines: git's `-z` NUL-delimits the
   *input* only — its output records stay LF-terminated (measured, git
   2.54.0) — so a stored cell holding a newline would otherwise
   desynchronise the walk. Any non-`<sha> commit <size>` record (git's
   `missing`, `ambiguous`, …) is treated as "does not resolve", which is
   the pre-amendment verdict for all of them. (b) Tokens are
   **deduplicated** before the batch and the verdict is reused per
   occurrence, so a citation repeated across rows — or twice inside one
   cell — is asked about once and still reported once per occurrence.
6. **Tests.** New file `internal/verify/r5_reachability_test.go`:
   `TestR5OrphanCitationIsReachableFromNoRef` (`:54`, the `git write-tree`
   + `git commit-tree` orphan fixture — no such object existed in any
   fixture before), `TestR5TagOnlyCitationIsGreen` (`:79`),
   `TestR5RemoteTrackingOnlyCitationIsGreen` (`:102`),
   `TestR5SeparatesItsTwoMessages` (`:126`) and
   `TestR5RepeatedTokenIsJudgedPerOccurrence` (`:157`, the batch's own
   dedup edge). `TestR5CommitResolution`
   (`internal/verify/verify_test.go:412`) keeps its single-violation
   assertion and now also pins that the garbage token carries "does not
   resolve" and not the new message. `TestR5RefusesALeadingDashCitation`
   (`internal/verify/r5_argv_test.go:13`) is untouched and passes, and the
   fast/full matrix's `"R5"` seed (`internal/verify/verify_test.go:1390`)
   is unchanged — R5 stays outside the fast set.
7. **Hardening, landed in this same application.** Two shapes the accepted
   design implies but the initial landing left implicit: (a) a NUL byte
   inside a citation token now gets the same verdict as a leading-dash
   token, and for the same class of reason — `cat-file --batch-check -z`
   frames its *input* on NUL, so a NUL embedded in a token would split
   into two records and desynchronise the batch walk for every token
   after it (`internal/verify/rules_fs.go:325`, the shared
   `r5MalformedToken` guard factored out of `r5Findings` and `r5Verdicts`
   to keep the latter's cyclomatic complexity under the lint gate; `:372`,
   its exclusion from the batch); (b) `gitBatchResolve` now treats any
   unconsumed output left after every token has been answered as an
   error rather than silence — a desync at the *end* of the stream is the
   same class of infrastructure failure the existing truncated-record
   check already catches at token boundaries, and it must surface the
   same way (`internal/verify/rules_fs.go:773`, `errBatchResidue`). Two
   tests pin both: `TestR5NulByteTokenIsRejectedLikeADash` (`:182`) and
   `TestR5RangeCellJudgesEachEndpoint` (`:217`)
   (`internal/verify/r5_reachability_test.go`), landing as
   `TC-WLOG-53`/`TC-WLOG-54` (`docs/v0-test-design.md:2009-2010`
   thereafter, `:4381` and `:4389` for the recomputed §13 figures —
   1826 cases, `contract` 1600, `TC-WLOG | 54`).
8. **Documentation residue, accepted with the predicate.** §16's own
   full-history-checkout step is not the only shape a "local copy" can
   take: a commit held only by a linked worktree's detached HEAD is
   inside `rev-list --all`'s walk (git documents that walk as covering
   every ref plus `HEAD`, and a linked worktree's HEAD is included) and
   so is reachable and green in a rehearsal run against this same
   repository, while it is absent from a fresh clone, which copies no
   worktree state. This is not a gap in the clause — the clause is
   stated in terms of a commit's reachability from a ref or `HEAD`, which
   a linked worktree's detached HEAD literally is — it is a residue of
   what a *local* rehearsal can still miss beyond the unreachable-object
   case the spec already names, and it is accepted here rather than
   amended: fixing it would require the verifier to know which HEAD is
   "the" repository's, which the predicate does not and should not ask.

**Gates at landing.** `go build ./...` exit 0; `go vet ./...` exit 0;
`go test ./internal/verify/...` exit 0; `make lint` exit 0 (0 issues);
`make gates` exit 0 — which includes `scripts/check-test-design.py`
(1824 cases) and `scripts/check-doc-links.sh`. This repository's own
tracker is green under the widened rule: `selftracked verify` reports 0
violations, 19 advisory.

**Verification.** A FULL-tier critic round is owed at landing per plan §5 /
D-EP7; the evidence belongs on the tracker's story S1 of epic
`pilot-rework`.
