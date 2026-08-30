# v0 state and direction — what is built, what it cost, what comes next

Date: 2026-08-30. Commit `30ddaef`; tracker state as of dump `34962c5b042d`;
specification `docs/v0-spec.md` at revision 3.117. Every measurement below is
of that commit, not of a working tree that was moving while it was written.

Provenance: distilled from a read-only survey of the repository run
2026-08-30 in seven passes — functional inventory, history churn, stale
artifacts, backlog, code quality, adoption readiness, synthesis. Every number
in §2 was re-derived by the command shown beside it, against this commit;
where the survey measured something no tool present in the checkout could
reproduce, the finding is stated without a number and marked as the survey's
measurement. Numbers the tracker itself prints are deliberately absent —
`selftracked prime` and `STATE.md` are their home, and tasks are named by id.

## 1. Summary

v0 is functionally complete. The verb catalog, the integrity engine, the
generated agent contract and the scaffold that installs all three into another
repository exist, build clean and are exercised end to end. The backlog holds
no product feature: what remains open is amendments already ruled on,
form-fixes to the code's shape, and adoption barriers.

The verdict is therefore **no refactor phase, no new product epic — freeze
and adopt**. Freeze means the specification stops growing except where a live
adoption produces friction or a defect is found; adopt means the next unit of
value is a second repository running the loop, not another feature in this
one. The code-shape work the survey does recommend is three to four ordinary
stories, not a phase and not an epic — §4's first ruling.

## 2. Evidence

Every command shown below is run against a checkout of commit `30ddaef`
(`git archive 30ddaef` or `git checkout 30ddaef` in a scratch clone) — the
tree it anchors, not a later working tree, so a later reader reproduces
these exact numbers rather than the tree's own.

### 2.1 Functional inventory

One registration point builds the whole surface — `cmd/selftracked/main.go`
composes `dump`, `load`, `verify` and `init` with `verb.Verbs()` and states
its own contract in place: "a verb absent from this list does not exist"
(`cmd/selftracked/main.go:32-37`). Every mutating verb runs through a single
pipeline, `Write` at `internal/verb/pipeline.go:155`, whose tail regenerates
`.selftracked/dump.sql`, `STATE.md` and the sidecar in one fixed order; every
read verb runs through `Read` and touches nothing. One write path, not several.

The data model is single-sourced in `internal/schema/ddl.sql` — 12 tables
and 2 views (`grep -c '^CREATE TABLE'`, `'^CREATE VIEW'`). Alongside it sit
130 proposal directories under `openspec/changes/`
(`git ls-tree --name-only HEAD openspec/changes/ | wc -l`).

### 2.2 History churn

561 commits (`git rev-list --count HEAD`) between 2026-07-16 and 2026-08-30
(`git log --format=%cd --date=short`, first and last). Of those subjects,
179 begin `Bookkeeping:` (`git log --format='%s' | grep -c '^Bookkeeping:'`)
and 101 belong to the amendment lifecycle — proposal, application, addendum
(`grep -cE '^(amendment proposal|Application addendum)|applied'`). Seven
subjects begin `fix ` (`grep -c '^fix '`).

That distribution is the load-bearing fact, and it is not a code-quality
signal. A single behavioural change costs three to four commits by
construction — proposal, application, addendum, ruling — plus a
specification revision. The survey's line-volume pass found documentation
churn exceeding Go churn across the whole history and near-zero rewrite
signal in the code (three deliberate deletions, one rename, one Go file whose
churn exceeds three times its size); those figures are the survey's. The
reading is that the volume is the price of the process, not evidence of
thrash. `docs/v0-spec.md` now stands at 3971 lines (`wc -l`) and revision
3.117 (`docs/v0-spec.md:13`).

### 2.3 Stale artifacts

The sweep found no genuinely orphaned tracked file, no dead Go code, and no
superseded document — all three as the survey measured them, its dead-code
pass explicitly heuristic because no unused-symbol analyser was on its path.
The flat, unarchived layout of `openspec/changes/` is a ratified decision,
not drift. Two leftovers survive. `scripts/check-inventory.py` is dead since
S10 and deliberately kept: `Makefile:153-154` says so in place —
"check-inventory retired at S10 with the traceability inventory it checked
(plan §9); scripts/check-inventory.py stays for the historical file in git."
Removing it would reverse a stated decision, so it is an owner call, not a
cleanup. `fakebin/` is an empty, unreferenced directory at the repository
root (`ls -la fakebin`; `grep -rn fakebin` matches nothing in Go source,
Makefile, CI or scripts) — a fixture mechanism that does not exist.

### 2.4 Backlog

Every epic is closed and every epic criterion is met; no epic is active. The
open items divide into three kinds, none of which is a product feature:
amendments the owner has already ruled on and that await application (#195,
#199, #206), amendment residue and follow-ups (#212, #214, #217), and items
parked against a later milestone. Task #213 is in review. The tracker is the
authority on the membership of each set; this document names ids only.

Specification §17 already enumerates what v0 defers — MCP, search, garbage
collection, story move and split, epic reopen, multi-writer. Nothing here
proposes reopening any of them, and nothing contradicts ADR 0001, which puts
hostile-clone filesystem containment out of scope by ratified decision.

### 2.5 Code quality

18758 non-test and 29333 test lines of Go across 28 packages (`find
… -name '*.go' | xargs wc -l`; `go list ./... | wc -l`). `go build ./...`
and `go vet ./...` both exit 0 and `gofmt -l` prints nothing over `internal`,
`cmd` and `test`. There is no `panic` and no `log.Fatal` in non-test code,
and exactly one `os.Exit`, at `cmd/selftracked/main.go:20` (`grep -rn` for
each, excluding `_test.go`). The longest function is 77 lines —
`closeBlockers` at `internal/verb/close_conditions.go:14` — re-measured here
with a `^func` … `^}` boundary pass over the gofmt'd sources.

The one shape problem is concentration, not debt. `internal/verb` holds
10571 non-test lines, 56% of the codebase; within it `import.go` and the
three `import_*.go` files hold 2762 of those lines, and
`internal/verb/tasks.go` is 1820 lines on
its own, the largest file in the repository. The survey additionally measured
`tasks.go` as the highest-churn file of the recent history, and measured
branching density with a substitute counter: that pass found only a handful
of functions above an upper-bound complexity of 10, the densest being
`epicShowFull` (`internal/verb/epics.go:324`) and `r16`
(`internal/verify/rules_fs.go:482`). Those complexity figures are the
survey's, produced by a tool absent from the checkout, and are not re-derived
here; the two locations are. Its verdict on a refactoring phase was no, the
candidates it does recommend are the four in §3.2, and it recommended
explicitly *against* a repository layer over the inline SQL.

### 2.6 Adoption readiness

The install path is real: pure Go, no cgo, one `go install` line at
`README.md:69`. The generated agent contract — PROMPT.md, AGENTS.md, the
rule and the skill — was found byte-identical to the copies this repository
itself runs on. One external pilot rehearsal ran the importer and a colocated
live install end to end, recorded in
`docs/research/2026-07-24-pilot-import-rehearsal.md`, which is deliberately
free of client content; it was a rehearsal, not weeks of independent use.
Four barriers are re-derived below.

**The settings file is skipped, not merged.** `writeStatic`
(`internal/scaffold/scaffold.go:285-300`) walks `staticFiles` and does
`if exists(target) { continue // never clobber an existing file }`;
`.claude/settings.json` is one of those targets
(`internal/scaffold/scaffold.go:71`). A repository that already has Claude
Code configured therefore gets neither the `SessionStart` hook that runs
`selftracked prime --json` nor the `Bash(sqlite3:*)` deny entry — both live
in the 19-line template `internal/scaffold/templates/claude_settings.json`,
and both must be hand-merged. `init`'s output says nothing about it: it
prints the initialized line and the hook-activation advice and stops
(`internal/scaffold/verb.go:51-53`).

**The production-glob default is Go-specific.** Every fresh tracker is seeded
with `production_globs = "internal/** cmd/**"`
(`internal/schema/schema.go:165`). A repository laid out otherwise gets a
post-commit warning that is silently wrong or noisy until someone runs
`config set` by hand, and nothing prompts for it.

**There is no tagged release.** `git tag | wc -l` prints 0. The README's own
caveat says "until a first tagged release, pin the commit you build from"
(`README.md:25`), while its quick-start line installs `@latest`
(`README.md:69`) — two paragraphs that contradict each other for any adopter
who reads only one.

**There is no uninstall, and no merge driver.** Abandonment is manual —
delete the directory, drop the chained hook line — and the single-writer /
no-merge-driver limit is stated only in the generated PROMPT.md, read after
installing rather than before deciding.

## 3. Recommendations

Ranked: first finish what is already decided, then do what makes a second
repository possible.

### 3.1 Land the in-flight amendments

Apply the rulings already given: #199, #195, #206, then the residue and
follow-ups #212, #214 and #217. These are agreed in substance; what remains
is the application half of the flow. Nothing else should start while they are
open — each moves the specification the rest of the work cites.

### 3.2 Then the form-fixes, as ordinary stories

Four candidates, in this order, none of which changes behaviour and none of
which needs an amendment:

- **C2 — split `internal/verb/tasks.go`.** 1820 lines holding show, list,
  set-status, reopen, park, edit and the polymorphic show for epics and
  stories. Split along its own section markers into same-package files; no
  signature changes. Highest value per hour: it is the largest file and the
  most-touched one at once.
- **C4 — extract the skip-marker.** `internal/load/verb.go:146` calls
  `verb.ConvertSkipMarker` (`internal/verb/gate.go:141`), and that single
  symbol is the only reason the loader depends on the whole verb package.
  Move it to a small package both can depend on; it straightens the layering.
- **C5 — `epicShowFull` (`internal/verb/epics.go:324`).** Extract the
  per-section renderers so the function becomes a sequence of calls. It is
  the densest function the survey measured, and `epic show`'s output is part
  of the agent-facing contract, so a format regression here is expensive.
- **C6 — `r16` (`internal/verify/rules_fs.go:482`).** Table-drive the
  condition set, as `r10Findings` already does in the same file. It is an
  integrity rule: a missed branch is a false negative in the project's gate.

Schedule them as stories under an existing epic. The survey's larger
candidate — extracting `import.go` and the three `import_*.go` files into
their own package — is optional and gets easier after C4; it is ergonomics,
not a defect.

### 3.3 Adoption barriers

- Merge `.claude/settings.json` on `init` when one exists, or print an
  explicit warning naming what was skipped.
- Document `production_globs` for non-Go repositories, or prompt for it at
  `init` time.
- State an uninstall and rollback procedure for a crew abandoning adoption
  with the chained hook already live in production commits.
- State the single-writer and no-merge-driver limits where an adopter reads
  them *before* installing, not only in the generated PROMPT.md.
- Cut a first tagged release, so "pin the commit you build from" becomes
  "pin a version" and the README stops contradicting itself.

The last of those has an order. Self-audit, then push, then tag: the audit
must run against what the push is about to make public, and a tag names a
published commit, so it cannot precede one.

### 3.4 Non-goals, stated so they are not re-proposed

- **No SQL repository layer.** The DDL is single-sourced, every connection
  goes through one package, and a schema change is caught by the migration
  gate and the determinism suite; the inline SQL is readable next to the
  rule it enforces. Revisit only if the schema starts changing often — the
  history says it does not.
- **The governance apparatus does not ship.** The amendment flow, the
  critic-round discipline and assertion provenance are this repository's
  method, not the product; `init` does not copy them and should not. An
  adopting crew gets a tracker and a working loop, and writes its own
  process. Settled in ADR 0002.
- **No second specification-wide critic round**, and no new epic whose
  subject is refactoring.

## 4. Decision points resolved by the owner on 2026-08-30

Recorded in English by meaning.

1. **The code-shape work is scheduled as ordinary stories, not as an epic or a
   phase.** It is small and behaviour-preserving; an epic would give it a
   lifecycle it does not need and would invite scope.
2. **The order before publication is self-audit, then push, then tag.** The
   audit precedes the push because it is what the push makes irreversible;
   the tag follows the push because a tag names a public commit.
3. **The governance apparatus is not ported to adopting repositories.** It
   is the method by which this repository was built, not part of what it
   ships. Recorded as ADR 0002.

## 5. What this survey did not check

- **Lint.** `golangci-lint` was absent from the survey's path. It is pinned
  as a Go tool dependency and is what `make lint` invokes; the authoritative
  verdict is whatever that target prints in a real checkout, and this
  document does not claim it. §2.5 rests on `go build`, `go vet` and `gofmt`.
- **Live second-repository use.** The only external evidence is the staged
  rehearsal in `docs/research/2026-07-24-pilot-import-rehearsal.md`. Nothing
  here has been exercised over calendar time by a crew other than this one,
  so `stale`, the idle-epic advisories, and dump conflicts under concurrent
  sessions are untested in the field.
- **The `Status:` lines of the openspec proposals.** They are drafting-time
  snapshots, written when a proposal is authored and never updated when it
  lands, so counting them measures nothing. Three passes of the survey counted
  them and disagreed — the count is not a signal, and nothing here rests on it.
