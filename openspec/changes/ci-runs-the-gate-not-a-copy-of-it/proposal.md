# Change: CI runs the gate, not a copy of it — and the doc-links check becomes one

Target: `docs/v0-spec.md` §16, the gate battery, which gains **two**
entries beside the two it already carries — the installed-copy drift step
(`docs/v0-spec.md:2844-2871`) and the tracked-tracker `verify` step
(`:2872-2893`): one stating that CI **invokes** the gate target instead of
re-typing its recipes, one stating the doc-links step and its file list.
Revision bump: the next free number at application time (3.88 is current
at drafting, `docs/v0-spec.md:13`; the history's last entry ends
"(rev 3.88) → this revision." at `:559`).

Code and files at application time:

- `Makefile` — the `gates` target (`Makefile:146`) gains `check-doc-links`,
  and a new `.PHONY: check-doc-links` target runs the fixture then the
  comparison, the shape `check-copies` already has (`Makefile:117-124`).
- `.github/workflows/ci.yml` — the `gates` job's six hand-written steps
  (`build` `:45-46`, `vet` `:48-49`, `test` `:51-58`, `lint` `:60-61`,
  the inlined `go fix -diff` block `:63-71`, `vulnerabilities` `:73-74`)
  collapse into one step that runs `make gates`; the `policy` job
  (`:148-175`) loses its hand-copied `dependency pins` (`:159-160`) and
  `installed copies match the templates they ship` (`:169-172`) steps and
  keeps only `go fix exit-code behaviour on the pinned toolchain`
  (`:162-163`).
- `scripts/check-doc-links.sh` — the file list (`scripts/check-doc-links.sh:11`,
  `README.md CONTRIBUTING.md $(find docs -name '*.md')`) becomes the
  tracked set, `git ls-files '*.md'`, and the script takes an optional
  ROOT argument so the fixture can point it at a scratch tree, as
  `check-installed-copies.sh` already accepts one.
- `scripts/check-doc-links-fixture.sh` — **new**, the red fixture, modelled
  on `scripts/check-installed-copies-fixture.sh` (163 lines at drafting).
- `scripts/check-pins.sh` — a new clause comparing the **three** copies of
  the toolchain pin, which today are `go.mod:5` (`toolchain go1.26.5`),
  `Makefile:9` (`export GOTOOLCHAIN := go1.26.5`) and
  `.github/workflows/ci.yml:26` (`GOTOOLCHAIN: go1.26.5`); the script
  checks only that `go.mod`'s directive is exact today
  (`scripts/check-pins.sh:27-30`).

Riders at application time: `docs/v0-test-design.md` (rev 32 at drafting,
`docs/v0-test-design.md:3`) and `docs/v0-entity-state-reference.md`
(rev 19 at drafting, `:3`). Both rode the installed-copy drift step when
it landed — the test-design carries `TC-SCAF-05/-10/-15/-16`
(`docs/v0-test-design.md:2423-2434`) and `TC-OBS-54..57` (`:2976-2979`)
for it, and the reference carries a `make gates` column in §7.7.1's card
(`docs/v0-entity-state-reference.md:3264`) and an observation-table row
(`:3470`) — so a second repository-discipline gate in the same battery
rides both by that precedent. §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**. Row placement is
unpinned choice 6 below.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity, and no `--json` document changes. **No `verify` rule moves
partition and no rule's predicate, message or severity changes**;
`internal/`, `test/` and `cmd/` are untouched by this amendment — every
code file it edits is a build file, a workflow file or a script. **No
Makefile target changes its signature**: `gates` gains a prerequisite,
`check-doc-links` is added, and nothing existing is renamed or removed.

Status: **accepted** · owner rulings on tasks **#81** ("CI re-implements
make gates by hand instead of calling it, so the two can drift", raised
2026-07-26) and **#79** ("`scripts/check-doc-links.sh` is a gate that
nothing runs", raised 2026-07-26), user-signed 2026-08-13 and recorded
verbatim in each task's `status_note` (`.selftracked/dump.sql:449` and
`:447`); #81's ruling ends "Bundled with #79" and #79's says it "Rides
#81's ruling", so the two travel as **one** amendment · review tier FULL
(plan §5, D-EP7 — mandatory for anything touching the spec) · **not yet
applied**; the application addendum at the end is reserved and is filled
at landing.

The first ruling, quoted as the ground of everything below (#81): "Note
corrected + owner ruling 2026-08-13: check-pins and check-copies ARE in CI
(policy job) - the stale list came from #78's job-scoped parenthetical;
the real gaps are check-test-design (absent from CI; its script checks
have no CI equivalent beyond the manifest half), probe-gofix (CI-only,
reverse drift), hand-copied recipes already text-diverged, and the
GOTOOLCHAIN pin in three unguarded copies. Ruling: option A - the gates
job runs make gates (drift impossible by construction; measured cost ~6s
duplicated e2e per leg; Makefile:1-3 already declares this the norm).
Residual mechanics: home probe-gofix (fold into gates or keep policy as
the CI-only leg), add the toolchain triple-pin to check-pins.sh. Bundled
with #79."

The second (#79): "Adjudicated 2026-08-13: whether is forced by the repo's
own written doctrine (Makefile:120 and ci.yml:167 both state a check
nobody is obliged to run is not a gate; section 16 precedent
gates-catch-installed-copy-drift). Rides #81's ruling (run make gates in
CI): the amendment adds check-doc-links to the gates target + the
section-16 battery + a red fixture, and widens the file list to
`git ls-files '*.md'` (measured free today: 0 broken links in the 120
uncovered files; also fixes the untracked-scratch false positive from
find). Reference-style links stay unmatched (self-documented limit)."

Every line citation in this document is a **drafting-time** one, true
against commit `b24bcc0`, working tree clean; the landing will move some
of them, and the landed locations belong in the application addendum at
the end.

## Why

### The gate has two definitions, and they have already diverged

`Makefile:1-3` states the norm this repository works under: "The canonical
command catalog. Agents and humans run `make <target>` instead of
reconstructing toolchain invocations from memory; anything worth running
twice belongs here." The CI workflow does not honour it. `make gates` is

    gates: build vet test lint fix-check vuln check-pins check-copies check-test-design test-e2e binaries ## Everything a stage close needs

(`Makefile:146`, quoted verbatim), and the CI `gates` job re-types six of those recipes as
six hand-written steps — `go build -trimpath ./...` (`:45-46`),
`go vet ./...` (`:48-49`), `go test -race ./...` under `CGO_ENABLED: "1"`
(`:51-58`), `go tool golangci-lint run ./...` (`:60-61`), an inlined shell
re-implementation of the `fix-check` recipe (`:63-71`), and
`go tool govulncheck ./...` (`:73-74`). **No step in the workflow invokes
`make` at all**: the string appears four times in the file and every
occurrence is inside a comment (`.github/workflows/ci.yml:165`, `:167`,
`:168`, `:204`; command and output in the evidence anchor).

Two definitions of one gate is the whole finding, and the divergence is
not hypothetical — it is measurable in the file as it stands:

- **`check-test-design` is in `make gates` and in no CI job.** The design
  gate recomputes §13's counts and asserts the expected-fail manifest
  (`Makefile:131-133`). Nothing in the workflow runs it.
- **`test-e2e` and `binaries` are in `make gates` and in no CI job.**
- **`probe-gofix` is in CI and in no `make` target's prerequisites.** It
  is a `.PHONY` target (`Makefile:135-137`) that `gates` does not depend
  on, and the `policy` job runs it (`:162-163`) — drift in the reverse
  direction, and the one the ruling explicitly keeps.
- **The `fix-check` recipe and its CI copy are already text-different.**
  The Makefile version prints `fix-check: pending modernisations (exit
  $status) — run 'go fix ./...'` and, on success, `fix-check: clean`
  (`Makefile:70-76`); the CI copy prints `pending modernisations (exit
  $status)` and nothing on success (`.github/workflows/ci.yml:66-71`).
  Same intent, two texts, neither generated from the other.
- **`check-pins` and `check-copies` are in both**, hand-copied into the
  `policy` job (`:159-160`, `:169-172`). This is the pair #81's own note
  corrects an earlier claim about: they are not missing, they are
  **duplicated**, which is the same defect wearing the other face.

The ruling's remedy removes the class rather than the instances: the
`gates` job runs `make gates`, so a recipe that exists in one place cannot
disagree with itself.

### The toolchain pin has three copies and one guard

§3.2 requires both halves of the pin — go.mod's `toolchain` directive and
an exported `GOTOOLCHAIN=go<exact>`, "because under `GOTOOLCHAIN=auto`"
the directive only ever upgrades (`docs/v0-spec.md:722-725`). This
repository therefore carries the version string three times:
`go.mod:5`, `Makefile:9` and `.github/workflows/ci.yml:26`, all reading
`go1.26.5` at drafting. `scripts/check-pins.sh` checks that the go.mod
directive is *exact* (`:27-30`) and never that the three agree.

The switch to `make gates` makes that gap operationally live rather than
merely untidy: after this change the `gates` job's toolchain comes from
the **Makefile's** export while `dump-determinism`, `policy` and `tracker`
keep taking the **workflow's** `env`. A divergence between those two
copies would run two different toolchains inside one workflow with every
job green. That is why #81's residual — "add the toolchain triple-pin to
check-pins.sh" — is inside this amendment and not deferred.

### A check nobody is obliged to run is not a gate — written twice, in this repository, about this exact case

`scripts/check-doc-links.sh` exists and works. Run at drafting it exits 0
and prints `check-doc-links: all relative links resolve`. It is invoked
from **nothing tracked**: `git grep -n 'doc-links' -- Makefile .github/`
returns no hits (exit 1). The only tracked evidence that it was ever run
is a stage-opening narrative line, `docs/stage-openings/s12.md:106`
("docs link-check ✓"), and a handful of historical `gate` fields in the
tracker's own worklog — a record of hand runs, not of a gate.

The doctrine that settles it is this repository's own, in the two files
this amendment edits, and #79's ruling cites both. `Makefile:117-120`, on
the drift gate's fixture: "A red fixture kept behind its own target is a
check nobody is obliged to run, which is the thing this gate exists to
stop." `.github/workflows/ci.yml:167-168`: "A gate that only `make` runs
binds only whoever types `make`, and every commit passes through here
instead." Both line numbers in #79's note were re-derived at drafting:
`ci.yml:167` is still exactly that line, and `Makefile:120` is the closing
line of that same sentence, now spanning `:117-120`.

§16 carries the precedent as normative text: the installed-copy drift step
"runs inside `gates`, not as a separate ritual — a check nobody is obliged
to run is not a gate" (`docs/v0-spec.md:2847-2848`).

### The file list is the wrong set, in both directions

The script walks `README.md CONTRIBUTING.md $(find docs -name '*.md')`
(`scripts/check-doc-links.sh:11`). Measured at drafting: that list reaches
**52** files, while the repository tracks **179** markdown files — so
**127** tracked markdown files are outside the check, among them all 96
`openspec/changes/**` proposals, the 14 `internal/scaffold/templates/**`
and `internal/scaffold/testdata/golden/**` documents, `PROMPT.md`,
`AGENTS.md`, `STATE.md`, the four `.claude/**` documents and the three
`work/*/README.md` files. In the other direction `find docs` walks the
**working tree**, so an untracked scratch markdown file dropped under
`docs/` is checked as if it were part of the repository's contract; the
tracked set has no such reading.

The widening is free at the moment it lands, and this was re-measured, not
copied: running the check's own algorithm over `git ls-files '*.md'`
scans **179** files and reports **0** broken links, exit 0 (command and
output in the evidence anchor). #79's note says "0 broken links in the 120
uncovered files"; 127 is the number today, and the conclusion is the one
the note drew.

## What changes

### 1. §16 — the battery gains "the gate has one definition"

A new bullet, after the tracked-tracker `verify` step
(`docs/v0-spec.md:2872-2893`), in that battery's house shape: bold entry
name, amendment parenthetical, then the normative properties enumerated.
Proposed wording:

> - **The gate target is the definition, and CI invokes it** (amendment
>   `ci-runs-the-gate-not-a-copy-of-it`): the workflow's gate job runs
>   `make gates` rather than re-typing its recipes as workflow steps.
>   Four properties are normative. (1) **One definition, invoked twice.**
>   The Makefile is the canonical command catalog, and a workflow step
>   that re-types a recipe is a second definition of the same gate that
>   nothing keeps equal — this repository's two copies of the modern-idiom
>   check had already diverged in text, and three targets (`check-test-design`,
>   `test-e2e`, `binaries`) were in the target and in no job. Drift is not
>   detected here, it is made **impossible by construction**. (2) **A check
>   may run in exactly one of the two places only when it cannot run in
>   the other, and the workflow says which and why.** `probe-gofix`
>   re-proves an undocumented toolchain behaviour on the runner's own
>   toolchain and stays the CI-only leg by the ruling's own words; the
>   dump-determinism jobs need a Windows runner and cross-runner
>   artifacts, and the tracked-tracker step needs a full-history checkout —
>   facilities no local target has. Every other check reaches CI by being
>   a prerequisite of the target. (3) **The pin the two share is checked,
>   not assumed.** §3.2 requires the exact toolchain in go.mod's
>   `toolchain` directive *and* an exported `GOTOOLCHAIN`, so this
>   repository holds the version string in three files; after this change
>   the gate job takes the Makefile's copy while the other jobs take the
>   workflow's, and the dependency-pins gate therefore compares all three
>   and fails on any disagreement — two toolchains inside one green
>   workflow is the failure this closes. (4) **The cost is named, not
>   discovered.** Everything in the target now runs on every gate leg,
>   including `test-e2e`, whose package is also inside `make test`'s
>   `./...` — a duplicated end-to-end run measured at about six seconds
>   per matrix leg, accepted by the ruling as the price of removing the
>   drift class.

### 2. §16 — the battery gains the doc-links step

A second new bullet, beside it. Proposed wording:

> - **Doc-links step** (amendment `ci-runs-the-gate-not-a-copy-of-it`):
>   `make gates` fails when a relative markdown link in a tracked file
>   does not resolve. It runs inside `gates`, not as a separate ritual —
>   this section's standing rule that a check nobody is obliged to run is
>   not a gate, the same ground the installed-copy step stands on. Three
>   properties are normative. (1) The **file list is the tracked set**,
>   `git ls-files '*.md'`, not a directory walk: a walk both misses
>   tracked documents outside the walked directories and sweeps untracked
>   scratch files that are nobody's contract, and the tracked set is the
>   only set the repository actually promises anything about. A root that
>   is not a git work tree makes the gate **refuse** rather than report
>   success, and a listed file absent from the work tree — an unstaged
>   deletion — is skipped rather than read. (2) The **check is relative
>   links only, and it states its own ceiling**: external URLs are out of
>   scope because gates run without network, anchors are stripped before
>   the target is resolved, and reference-style links (`[text][ref]`) are
>   not matched — a limit the script carries in its own header, so adding
>   one silently escapes the check. Template and golden markdown is
>   checked where it sits in this repository, not where `init` writes it,
>   which is what a byte-level link check can honestly say. (3) A **red
>   fixture proves it fails**: a scratch git work tree carrying one
>   deliberately broken relative link exits non-zero and names the file;
>   identity exits 0; and an **untracked** file carrying a broken link
>   leaves the gate green, the assertion that pins property (1) rather
>   than restating it. Like the installed-copy step this judges *this
>   repository's* discipline rather than the tool's behaviour, and it
>   builds its own scratch tree — no tracked file is read, written or
>   diffed by the fixture.

### 3. The revision-history entry

`docs/v0-spec.md:559` currently ends the history with "(rev 3.88) → this
revision."; the new entry is inserted in that place and the closing line
moves to the next free number. Proposed shape, matching the entry above it
(`:541-559`):

> (rev 3.88) → CI runs the gate, not a copy of it: the workflow's gate job
> re-typed six Makefile recipes as six steps, so one gate had two
> definitions — already text-different in the modern-idiom check, missing
> `check-test-design`, `test-e2e` and `binaries` entirely, duplicating
> `check-pins` and `check-copies` in a second job, and carrying the
> toolchain pin in three files with only one of them guarded. The job now
> runs `make gates`, the policy job keeps only the deliberately CI-only
> `probe-gofix`, and the dependency-pins gate compares the three copies of
> the pin. Riding with it, the docs link check stops being a script
> nothing runs: it joins the `gates` target behind its own red fixture and
> its file list becomes the tracked set, `git ls-files '*.md'`. §16 states
> both as battery entries. No `verify` rule moves, no schema change, no
> new verb, no new flag, no `--json` document changes
> (`ci-runs-the-gate-not-a-copy-of-it`, §16; owner rulings **user-signed
> 2026-08-13** on tasks #81 and #79, the first directing that they travel
> as one amendment)
> (rev 3.89) → this revision.

### 4. `Makefile`

`check-doc-links` becomes a target of the fixture-then-comparison shape
`check-copies` already has (`Makefile:117-124`), with the same comment
carried over in substance, and joins the `gates` prerequisite list:

    .PHONY: check-doc-links
    check-doc-links: ## Fail when a relative link in a tracked markdown file does not resolve
    	./scripts/check-doc-links-fixture.sh
    	./scripts/check-doc-links.sh

    gates: build vet test lint fix-check vuln check-pins check-copies check-doc-links check-test-design test-e2e binaries ## Everything a stage close needs

Position in the list is cosmetic; beside `check-copies` groups the two
repository-discipline gates.

### 5. `.github/workflows/ci.yml`

The `gates` job keeps its trigger, matrix (`ubuntu-latest`,
`macos-latest`, `:36`), `actions/checkout@v4` and `actions/setup-go@v5`
steps and replaces the six recipe steps with one:

    - name: gates
      run: make gates

Two things the applier must not drop when deleting the old steps. The
`test` step's `CGO_ENABLED: "1"` (`:56-57`) is **not** lost: the Makefile's
`test` recipe sets it inline (`Makefile:36`), which is why the job-level
`env` at `:25-27` can keep `CGO_ENABLED: "0"` unchanged. And the
comment at `:52-55` explaining *why* the race detector needs cgo has a
home in the Makefile recipe's own comment (`Makefile:35`) — the workflow
copy goes away with the step it explained.

The `policy` job (`:148-175`) keeps its checkout, its `setup-go` and
exactly one check — `go fix exit-code behaviour on the pinned toolchain`
(`:162-163`). The `dependency pins` step (`:159-160`) and the
`installed copies match the templates they ship` step (`:169-172`) are
**deleted**, because `make gates` now runs both through `check-pins` and
`check-copies`; leaving them would re-create, inside the same commit that
removes it, the duplication the ruling forbids. The job's comment gains
one sentence saying what it is now for: the leg for checks that
deliberately do not ride the gate target.

**The jobs' token permissions, stated rather than assumed.** The workflow
sets `permissions: contents: read` at the top level
(`.github/workflows/ci.yml:22-23`) and no job overrides it. This amendment
adds no job and no `permissions:` block: the `gates` and `policy` jobs
keep the read-only contents inheritance they have today, need no secret,
write nothing back to the repository and upload no artifact.

### 6. `scripts/check-doc-links.sh`

Three changes, and nothing else:

1. **An optional ROOT argument.** The script currently hardcodes
   `cd "$(dirname "$0")/.."` (`:8`). It takes `ROOT` as `$1`, defaulting
   to that same path, exactly as `check-installed-copies.sh` accepts one —
   this is what lets the fixture point the real gate at a scratch tree
   instead of shipping a second implementation of the check.
2. **The file list becomes `git ls-files '*.md'`**, replacing
   `README.md CONTRIBUTING.md $(find docs -name '*.md')` (`:11`). The list
   is collected into a file or a variable **before** the loop, not
   consumed through a pipeline, so the `fail` flag set inside the loop
   survives (a `while read` on the right of a pipe runs in a subshell and
   the flag would be lost). Word-splitting on the list is retained
   knowingly: no tracked markdown path contains a space at drafting
   (measured, 0 of 179), and the same assumption is already in the
   `find` form being replaced.
3. **Two refusals the tracked set introduces.** If the root is not a git
   work tree the script exits non-zero with a message saying the gate
   could not run — `check-pins.sh:24` already states that principle in
   this repository's own words ("a gate that cannot run must not report
   success"). If a listed file is absent from the work tree it is skipped
   rather than read, since `git ls-files` still lists a path removed from
   the work tree without `git rm`/`git add` (an unstaged deletion), and
   `set -eu` would otherwise abort the run on a `grep` of a missing file.

The header comment's self-documented limits — external URLs out of scope,
anchors stripped, reference-style links unmatched (`:1-6`) — stay, with
the file-list sentence updated to describe the tracked set.

### 7. `scripts/check-doc-links-fixture.sh` (new)

Modelled on `scripts/check-installed-copies-fixture.sh`: it never reads,
writes or diffs a tracked file, it builds its own tree under `mktemp -d`
with a `trap` cleanup (`check-installed-copies-fixture.sh:35-36`), it runs
the **real** gate through the ROOT argument rather than re-implementing
it, and it exits 0 when the gate behaves as specified and 1 with the
failing assertion.

The scratch tree is a real git work tree — `git init -q` plus `git add`,
no commit and no identity configuration needed, since `git ls-files` reads
the index — which is what §16's e2e clause already calls for elsewhere
("git fixtures generated in-script (real objects …)",
`docs/v0-spec.md:2841-2842`). Four assertions, in this order:

1. **Green.** Two tracked markdown files, one linking to the other by a
   relative path that exists → the gate exits 0 and prints its
   all-resolve line.
2. **Red on a broken link.** One tracked file's link target is removed (or
   the link is edited to a non-existent path) → the gate exits non-zero
   **and** prints the `BROKEN: <file> -> <link>` line for that file,
   matched as a whole line. Matching the line, not merely the exit code,
   is the same lesson `check-installed-copies-fixture.sh:103-113` records:
   an exit code alone does not prove the gate found *this* defect.
3. **The tracked set is the set — the assertion that earns the widening.**
   An **untracked** markdown file carrying a broken relative link is
   written into the scratch tree and not added to the index → the gate
   stays green. This case fails against a `find`-based list and passes
   against `git ls-files`, so it is the fixture's discriminating row
   rather than a restatement.
4. **A non-repository root refuses.** The gate pointed at a scratch
   directory that is not a git work tree exits non-zero — a gate that
   cannot run must not report success.

Nothing in the fixture touches the repository's own `.selftracked/`, its
index, or any tracked file; the scratch tree is created outside the
working tree by `mktemp -d`.

### 8. `scripts/check-pins.sh`

A new clause, after the existing exact-toolchain check (`:27-30`), whose
subject is the **agreement** of the three copies rather than the value of
any one of them:

- The three files are `go.mod` (the `toolchain` directive), `Makefile`
  (`GOTOOLCHAIN`) and `.github/workflows/ci.yml` (`GOTOOLCHAIN` under
  `env`), resolved **relative to the directory holding `$MOD`** — the
  script already takes the go.mod path as `$1` (`:19`), and resolving the
  siblings from it is what keeps the clause runnable against a scratch
  root instead of only against this checkout.
- All three must name the same exact version. Any disagreement fails with
  a message naming the three values and their files.
- A copy that is **absent** fails rather than being skipped. The pin's
  whole point is that it exists everywhere the toolchain is chosen; a
  clause that treated a missing copy as "nothing to compare" would go
  green on the deletion it exists to catch.

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.

1. **The doc-links fixture is the gate's red proof, and it must be red
   against the pre-amendment script.** Assertion 3 above (an untracked
   broken link leaves the gate green) is green against the `find` form
   only by accident and red against it in the case that matters — an
   untracked file **under `docs/`**, which the `find` walk reaches. The
   applier proves the fixture discriminates by running it against the
   pre-amendment `check-doc-links.sh`, not by asserting that it would.
   The precedent for demanding this empirically is
   `openspec/changes/rc-triage-verify-did-not-complete/proposal.md:51`,
   whose applied note records an assertion that "would have been green
   against the old script — vacuous".
2. **The check-pins triple-pin clause is proved red.** `check-pins.sh`
   takes a go.mod path (`:19`), so the proof is a scratch root carrying a
   `go.mod`, a `Makefile` and a `.github/workflows/ci.yml` whose pins
   disagree: the gate must exit non-zero and name the disagreement, and
   must exit 0 when the three agree. Whether that becomes a fixture
   **script** beside the other two is unpinned choice 4 below; the
   demonstration itself is not optional, by §16's standing rule.
3. **`make gates` exits 0 at the applying commit** — the target now
   including `check-doc-links` and its fixture.
4. **The CI change is proved by a run, not by reading.** No local command
   proves that `make gates` succeeds inside a GitHub-hosted runner: the
   target needs `make`, `python3` (for `check-test-design`,
   `Makefile:133`) and network access for `govulncheck` on both
   `ubuntu-latest` and `macos-latest`. The workflow's own green run on the
   applying commit is the evidence, and it is CI's to report.
5. **Nothing that was gated stops being gated.** The applier enumerates,
   in the addendum, every check the old `gates` job and the old `policy`
   job ran and states where each runs after the change — the deletion of a
   hand-copied step is a fix-loss risk exactly the size of the step.
6. **Riders.** The test-design gains rows for the doc-links step in the
   families the installed-copy step used (`TC-SCAF-05/-10/-15/-16`,
   `docs/v0-test-design.md:2423-2434`; `TC-OBS-54..57`, `:2976-2979`), and
   the reference gains an observation-table row beside its drift-step row
   (`docs/v0-entity-state-reference.md:3470`). Exact placement is unpinned
   choice 6.
7. **Existing rows that must stay green and are NOT rewritten:** every
   `TC-SCAF` and `TC-OBS` row about the installed-copy drift step — this
   amendment changes neither that step's pair list nor its behaviour, and
   `TC-SCAF-46` (`docs/v0-test-design.md:2464`), which asserts that
   `make gates`' exit code is not a drift verdict, becomes *more* true
   with a further step inside the target, not less.

## What this change does NOT do

- **It does not change what `verify` computes.** No rule's predicate,
  message, severity or partition membership moves; `internal/rules/`,
  `internal/verify/` and `internal/verb/` are untouched.
- **It does not change the `dump-determinism`, `dump-determinism-agree` or
  `tracker` jobs.** `dump-determinism` (`.github/workflows/ci.yml:76-113`)
  needs a Windows runner and uploads a digest artifact;
  `dump-determinism-agree` (`:115-146`) is the cross-runner comparison no
  single leg can make; `tracker` (`:177-222`) needs `fetch-depth: 0`.
  None has a Makefile analogue, ruling A speaks only of the gates job, and
  all three keep their steps byte-for-byte.
- **It does not fold `probe-gofix` into `gates`.** Ruling A offers "fold
  into gates or keep policy as the CI-only leg" and this amendment takes
  the second: `probe-gofix` re-proves an undocumented behaviour of the
  runner's own toolchain (`Makefile:135-137`,
  `docs/v0-spec.md:2899-2901`), which is a CI observation, and moving it
  into `gates` would put a re-derivation of a third-party exit code on
  every local gate run.
- **It does not change the doc-links check's algorithm.** Anchors are
  still stripped, external and `mailto:` links still skipped, and
  **reference-style links stay unmatched** — #79's ruling names that as a
  self-documented limit, not a defect to close here.
- **It does not add a link check for external URLs.** Gates run without
  network by construction; a network check is a different gate with a
  different failure model.
- **It does not touch the pre-commit or post-commit hooks, §7, or §9.**
  The commit gate's partition and its RED message are
  `the-gate-names-its-partition`'s subject and are unchanged here; §7's
  sentence about what a project runs in CI (`docs/v0-spec.md:1614-1627`)
  stays exactly as that amendment landed it, since nothing this change
  does makes it less true. See fork 1 in the closing note.
- **It does not extend the installed-copy drift gate's pair list.** That
  list stays the three pairs §16 enumerates
  (`docs/v0-spec.md:2851-2854`).
- **No schema change, no schema-version bump, no dump migrates, no new
  verb, no new flag, no `--json` document changes.**

## Consequences accepted

- **Every gate leg gets longer, and the e2e suite runs twice on it.**
  `./test/e2e` is a package inside `./...`, so `make test` already runs it
  under the race detector and `test-e2e` runs it again with `-count=1`;
  ruling A prices this at "~6s duplicated e2e per leg" and accepts it.
  That number is the **ruling's own measurement** and is not re-derived
  here. The larger, unpriced part is that `test-e2e`, `binaries` and
  `check-test-design` now run on both matrix legs where they ran on
  neither — coverage the ruling asks for, at a cost the ruling did not
  quote.
- **The gate job gains two host dependencies it did not declare.**
  `make` itself, and `python3` for `check-test-design` (`Makefile:133`).
  Both are present on the GitHub-hosted `ubuntu-latest` and
  `macos-latest` images at the time of writing, but this proposal does not
  measure that — it is a claim about a hosted image, not about this
  repository. The failure mode is loud (the step exits non-zero naming the
  missing tool) rather than silent, which is why it is accepted rather
  than hedged with a fallback.
- **`check-pins` and `check-copies` move from one ubuntu-only job to a
  two-OS matrix.** They run on `macos-latest` for the first time. This is
  a widening of coverage and a small new way to be red — a script with a
  GNU-ism would now surface there. Accepted: both scripts are POSIX `sh`
  and §16's own posture is that the full gate suite runs on ubuntu + macos
  (`.github/workflows/ci.yml:3-8`).
- **One step's failure is now less specific in the job summary.** Six
  named steps become one, so the GitHub UI says "gates" failed and the
  reason is in the log rather than in the step name. Accepted deliberately:
  the recipe names are printed by `make` as it runs them, and a step name
  that duplicates a recipe name is the duplication this amendment removes.
- **127 previously unchecked markdown files become gate-relevant.** Today
  they are all green (measured). From the landing on, a broken relative
  link in an `openspec/changes/**` proposal, a scaffold template, a golden
  fixture or `PROMPT.md` fails `make gates` and blocks a stage close. That
  is the intent; the cost is that a template's links are judged where the
  template sits in this repository rather than where `init` writes it, so
  a template link that is correct only after installation would have to be
  written to resolve in both places or not written as a relative link.
- **An unstaged deletion is skipped, not reported.** The tracked-set list can
  name a file the work tree no longer holds; the gate skips it. A link
  check is not a completeness check, and R3's artifact resolution is the
  rule that judges whether a referenced file exists.
- **Publication: nothing new is exposed.** The gate prints file paths
  inside the repository and the link text it found. The fixture prints
  paths under its own temporary directory. No machine identity, no
  environment value and no gitignored content reaches a CI log, and the
  fixture uploads nothing.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation.

1. **How the gate job invokes the target.** Recommended: a single step
   named `gates` running `make gates`, so the job's shape says plainly
   that CI runs the target. The alternative — one step per prerequisite
   (`make build`, `make vet`, …) — buys per-step names in the UI and buys
   back the drift the ruling removes, since the step list would again be a
   hand-maintained copy of the prerequisite list.
2. **Whether the `policy` job survives at all.** With `check-pins` and
   `check-copies` deleted it runs one check. Recommended: **keep it**, as
   ruling A's own residual phrasing offers ("keep policy as the CI-only
   leg") — a named home for checks that deliberately do not ride the gate
   target is worth a runner start, and folding `probe-gofix` into the
   `gates` job would run it twice, once per matrix leg, for no gain.
3. **Where `check-doc-links` sits in the `gates` prerequisite list.**
   Recommended: immediately after `check-copies`, grouping the two
   repository-discipline gates. Purely cosmetic — `make` runs
   prerequisites in list order and none of them depends on another.
4. **Whether the triple-pin clause ships a fixture script.** Recommended:
   **no new script** — `check-pins.sh` already takes a root argument
   (`:19`), so the red proof is a scratch tree and three files, recorded
   as a transcript in the application addendum in the way the
   tracked-tracker step's ability to fail was recorded
   (`openspec/changes/the-gate-names-its-partition/proposal.md:678-684`).
   If the owner reads §16's standing rule as requiring a runnable fixture
   per gate clause, the script is `scripts/check-pins-fixture.sh` on the
   same pattern as the other two and `check-pins` becomes a
   fixture-then-comparison target.
5. **How the doc-links fixture builds its scratch repository.**
   Recommended: `git init -q` in a `mktemp -d` tree plus `git add`, no
   commit — the index is all `git ls-files` reads, and no commit means no
   identity configuration and no author string anywhere. The alternative,
   giving the gate an environment override for its file list, ships a
   second code path that the real run never exercises.
6. **Which rider rows the doc-links step gets.** Recommended: **one row
   per property** in the same two places the installed-copy step used — a
   `TC-OBS` row for the gate's contract beside `TC-OBS-54..57`
   (`docs/v0-test-design.md:2976-2979`) and an observation-table row in
   the reference beside its drift-step row
   (`docs/v0-entity-state-reference.md:3470`) — and **no** new `E-SCAFFOLD`
   card column, since the doc-links gate observes markdown links rather
   than scaffold members and §7.7.1's card is about the latter.
7. **Whether the revision-history entry names both tasks or only #81.**
   Recommended: **both**, since #79's ruling is a separate owner ruling
   that this amendment applies and a history entry naming one of two
   rulings is a citation that under-reports its own ground.

## Evidence anchor

Measured 2026-08-29 against commit `b24bcc0`, working tree clean
(`git status --porcelain` empty). Every command below is read-only; no
command in this transcript wrote to this repository's `.selftracked/`, and
both task rulings were read from the tracked `dump.sql` as text.

No workflow step invokes `make` — the four hits are all comment lines:

    $ grep -n '\bmake\b' .github/workflows/ci.yml
    165:      # The fixture first, then the comparison, mirroring `make check-copies`:
    167:      # shown it can report drift. A gate that only `make` runs binds only
    168:      # whoever types `make`, and every commit passes through here instead.
    204:      # artifact, as `make binaries` builds it. The tool verifies its own
    $ wc -l < .github/workflows/ci.yml
    222

The doc-links gate is wired to nothing tracked:

    $ git grep -n 'doc-links' -- Makefile .github/
    (no output, exit 1)

The gate as it stands is green, and the widened list is green too. The
second command is the current script's own algorithm with the file list
replaced by `git ls-files '*.md'`, run from the repository root:

    $ ./scripts/check-doc-links.sh
    check-doc-links: all relative links resolve                            [exit 0]
    $ (the same walk over `git ls-files '*.md'`)
    files scanned: 179; fail=0                                             [exit 0]

The two file lists, counted:

    $ git ls-files '*.md' | wc -l                                → 179
    $ { printf 'README.md\nCONTRIBUTING.md\n'; find docs -name '*.md'; } \
        | sort -u | wc -l                                        → 52
    $ (tracked '*.md' not in that list)                           → 127
    $ git ls-files '*.md' | grep ' ' | wc -l                      → 0
    $ (tracked '*.md' absent from the work tree)                  → 0
    $ (untracked '*.md' under docs/)                              → 0

The 127 uncovered files by top-level home:

    $ git ls-files '*.md' | grep -v '^docs/' \
        | grep -vE '^(README|CONTRIBUTING)\.md$' | sed 's|/.*||' \
        | sort | uniq -c | sort -rn
      96 openspec
      21 internal
       4 .claude
       3 work
       1 STATE.md
       1 PROMPT.md
       1 AGENTS.md

The three copies of the toolchain pin, and the one guard:

    $ git grep -nE 'GOTOOLCHAIN|^toolchain ' -- go.mod Makefile .github/
    Makefile:5:# The toolchain is pinned: GOTOOLCHAIN names the exact version, because the
    Makefile:9:export GOTOOLCHAIN := go1.26.5
    .github/workflows/ci.yml:26:  GOTOOLCHAIN: go1.26.5
    go.mod:5:toolchain go1.26.5
    $ (check-pins.sh's toolchain clause) scripts/check-pins.sh:27-30
      — asserts the go.mod directive matches ^go1\.[0-9]+\.[0-9]+$, and
      compares it with nothing.

`./test/e2e` is inside `./...`, which is what makes the e2e run a
duplicate rather than an addition:

    $ go list ./... | grep -c 'test/e2e'                          → 1

Code and files read this pass, in full or at the cited ranges:
`Makefile` (whole file, 150 lines — `gates` at `:146`, `check-copies` and
its comment at `:117-124`, `check-pins` `:113-115`, `check-test-design`
`:131-133`, `probe-gofix` `:135-137`, `fix-check` `:68-76`, `test` `:34-36`);
`.github/workflows/ci.yml` (whole file, 222 lines);
`scripts/check-doc-links.sh` (whole file, 34 lines);
`scripts/check-installed-copies-fixture.sh` (whole file, 163 lines);
`scripts/check-pins.sh` (whole file, 69 lines); `go.mod` (`:1-20`);
`docs/v0-spec.md` §7's CI passage (`:1585-1627`), §3.2's toolchain bullet
(`:722-728`), §16 (`:2832-2917`), the revision-history tail (`:538-559`),
the status line (`:13`); `docs/v0-test-design.md` (`:3`, `:423`,
`:2398-2405`, `:2422-2434`, `:2464`, `:2976-2979`);
`docs/v0-entity-state-reference.md` (`:3`, `:332`, `:3264`, `:3470`);
`openspec/changes/the-gate-names-its-partition/proposal.md` (whole file).

Tooling available for the workflow-parse check, measured on the drafting
machine: no `actionlint`, no `yamllint`, and no `yaml` module for
`python3`; `ruby -ryaml -e 'YAML.load_file(".github/workflows/ci.yml")'`
parses the file today. The verification list below names that command with
its alternative, because a tool's presence is a fact about a machine and
not about this repository.

## Verification

The commands whose exit 0 closes the story, in order:

1. `./scripts/check-doc-links-fixture.sh` — exit 0, its summary line
   naming the four assertions it made.
2. `./scripts/check-doc-links.sh` — exit 0, `check-doc-links: all
   relative links resolve`, over 179 tracked files.
3. The fixture run against the **pre-amendment** `check-doc-links.sh`
   (obligation 1) — exit **non-zero**, proving the untracked-file
   assertion discriminates rather than passing vacuously.
4. `./scripts/check-pins.sh` — exit 0; and the triple-pin clause run
   against a scratch root whose three copies disagree — exit **non-zero**,
   naming the disagreement (obligation 2).
5. `make check-doc-links` — exit 0, running the fixture then the gate.
6. `make gates` — exit 0.
7. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed counts quoted (run by `make gates` as well;
   named separately because §13's counts are the riders' evidence).
8. The workflow still parses: `ruby -ryaml -e
   'YAML.load_file(".github/workflows/ci.yml")'` exit 0, or any YAML
   parser present at application time; and `git diff --check` exit 0 for
   whitespace. This repository ships no workflow linter — checked at
   drafting, `actionlint` and `yamllint` are both absent.
9. The green CI run of the applying commit (obligation 4) — the only
   evidence that `make gates` succeeds on both hosted runners, and the
   only evidence for the `policy` job's reduced step list.

Tracker evidence a fresh-context reviewer will look for: tasks **#81** and
**#79** moved to their terminal status with a `status_note` naming this
amendment and the applying commit; a worklog row whose `gate` field
carries the exit-0 results of 1, 2, 5, 6 and 7 above and whose `review`
field records the fresh-context re-run; and the spec's revision line
(`docs/v0-spec.md:13`) reading one revision higher than 3.88 with the
matching history entry.

## Application addendum (2026-08-29)

Recorded at application time, when the proposal's wording met the live
documents. Proposal commit `a39a3a0`; applying commit `2b0ea75`, whose
file list is `.github/workflows/ci.yml`, `Makefile`,
`docs/v0-entity-state-reference.md`, `docs/v0-spec.md`,
`docs/v0-test-design.md`, `scripts/check-doc-links-fixture.sh`,
`scripts/check-doc-links.sh` and `scripts/check-pins.sh` — eight files,
326 insertions, 57 deletions (`git show --stat 2b0ea75`). Every judgment
call the two rulings and this proposal did not pin is declared here, and
the line citations are the **landed** ones, re-derived from the committed
files rather than trusted from drafting.

1. **Revision 3.88 → 3.89**, the status line (`docs/v0-spec.md:13`) and
   the history entry (`:559-575`) both. The entry states the premise —
   one gate with two definitions, already text-different in the
   modern-idiom check, missing `check-test-design`, `test-e2e` and
   `binaries` entirely, duplicating `check-pins` and `check-copies` in a
   second job, and the toolchain pin in three files with one guarded —
   and what the landing does about each: the gates job runs `make
   gates`, the `policy` job keeps only `probe-gofix`, and `check-pins`
   compares the three pin copies. Both tasks (`#81`, `#79`) are named,
   per unpinned choice 7.
2. **Unpinned choice 1 taken as recommended: one step named `gates`
   running `make gates`** (`.github/workflows/ci.yml:56-57`), inside the
   `gates (${{ matrix.os }})` job (`:31`). The six prior hand-written
   steps are gone; the step's own comment (`:44-55`) states that the
   recipes carry what the steps carried, naming `CGO_ENABLED=1` inline
   in `test`'s recipe as the reason the job-level `env` keeps
   `CGO_ENABLED: "0"` (`:26`) unchanged.
3. **Unpinned choice 2 taken as recommended: the `policy` job survives**
   (`.github/workflows/ci.yml:131`), with one step —
   `go fix exit-code behaviour on the pinned toolchain` (`:148-149`),
   running `probe-gofix.sh`. Its header comment (`:132-137`) states what
   it is now for: the leg for checks that deliberately do not ride the
   gate target. The `dependency pins` and `installed copies` steps are
   deleted; a comment in their place (`:151-153`) names `check-pins` and
   `check-copies` as where they run now, discharging obligation 5 for
   those two.
4. **Unpinned choice 3 taken as recommended: `check-doc-links` sits
   immediately after `check-copies`** in the `gates` prerequisite list
   (`Makefile:155`,
   `build vet test lint fix-check vuln check-pins check-copies
   check-doc-links check-test-design test-e2e binaries`), and its own
   target is the fixture-then-comparison shape `check-copies` has
   (`Makefile:130-133`).
5. **`scripts/check-doc-links.sh` landed as drafted**, plus one property
   the proposal's "What changes" section did not spell out as its own
   sentence but the test obligations implied: the script also refuses
   when `git` itself is absent from `PATH` (`scripts/check-doc-links.sh:24-27`),
   before the work-tree check (`:28-31`) — a gate that cannot run must
   not report success covers the tool's absence, not only a non-repo
   root. The ROOT argument (`:23`), the tracked-set file list collected
   before the loop (`:37-39`), and the unstaged-deletion skip (`:40-44`)
   all landed as proposed.
6. **`scripts/check-doc-links-fixture.sh` landed as a new file** (108
   lines, per `git show --stat`), modelled on
   `scripts/check-installed-copies-fixture.sh` as proposed; it is what
   `make check-doc-links` (`Makefile:131-133`) runs before the real gate.
7. **Unpinned choice 4 taken as recommended: no new `check-pins-fixture.sh`
   script.** The triple-pin clause is `scripts/check-pins.sh`'s clause
   **1b** (`scripts/check-pins.sh:6-14` for the header, `:41-55` for the
   code), proved red by a scratch root whose three copies disagree
   (`fail "the toolchain pin disagrees across its three copies…"`,
   `:53-55`) and by a missing copy (`:47-48`), both against the same
   `$1`-relative resolution `check-pins.sh` already used for `go.mod`.
8. **Unpinned choice 5 taken as recommended: the fixture builds its
   scratch tree with `git init -q` plus `git add`, no commit** — the
   index is what `git ls-files` reads, so no identity configuration is
   needed anywhere in the fixture.
9. **Unpinned choice 6 taken as recommended: three `TC-OBS` rows, no new
   `E-SCAFFOLD` card column.** `TC-OBS-120`, `TC-OBS-121` and `TC-OBS-122`
   (`docs/v0-test-design.md:2999-3001`) sit beside `TC-OBS-54`–`TC-OBS-57`,
   one row per normative property — the tracked-set list with its refusal
   and its unstaged-deletion skip, the check's stated ceiling, and the
   red fixture. `docs/v0-entity-state-reference.md` gains one observation
   row beside the drift-step row, as recommended
   (`docs/v0-entity-state-reference.md:3487`). Document revision 32 → 33;
   §13's counts were recomputed by `scripts/check-test-design.py`, never
   by hand — **1688 cases**, `contract` 1478, `char` 178, `regression` 32,
   no `pending` row left (`docs/v0-test-design.md:3458-3459`); the
   revision-33 note recording the three additions is at `:441-452`.
10. **Unpinned choice 7 taken as recommended: the history entry names
    both tasks**, `#81` and `#79` (`docs/v0-spec.md:571-575`).
11. **`docs/v0-entity-state-reference.md` rev 19 → 20, one row.** Its
    revision note (`:348-353`) states the amendment and the two rulings;
    the observation-table row is `:3487`, cited above.
12. **The gate's own token permissions landed as stated: unchanged.** No
    job in `.github/workflows/ci.yml` gained a `permissions:` block; the
    top-level `contents: read` (`:22-23`) is what `gates` and `policy`
    inherit, as the proposal said they would.
13. **No schema change, no schema-version bump, no dump migrates, no new
    verb, no new flag, no `--json` document change**; `internal/`,
    `test/` and `cmd/` are untouched — every edited code file is a build
    file, a workflow file or a script, matching the proposal's own
    scoping.

**Verification status.** Every post-condition in "Verification" above was
re-run at application time and passed, with one exception: `make gates`
exits **2**, not 0, on the `vuln` prerequisite —
`govulncheck` reports `GO-2026-6090` and `GO-2026-5972` against the
pinned `go1.26.5` Go stdlib (`go.mod:5`, `go version` on this machine
also `go1.26.5`), both fixed upstream in `go1.26.6`. No `.go`, `go.mod`
or `go.sum` file is in this commit's diff (obligation 13, restated), so
the finding is a pre-existing toolchain-pin exposure independent of this
change, not a regression it introduced; the toolchain fork this raises —
bump the pin now versus wait for a scheduled bump — is put to the owner
rather than decided here. Obligation 9 in "Test obligations" (a green CI
run of the applying commit) is **still pending**: it is CI's own report
to make, not something a local re-run can substitute for. Both rulings'
tracker rows (`#81`, `#79`) therefore stay open past this addendum: their
close is recorded once `make gates` is green (the vuln fork resolved) and
the CI run against `2b0ea75` (or its successor) has reported green, not
before.
