# Change: the gate names its partition, and CI checks what the gate cannot

Target: `docs/v0-spec.md` §7 — the paragraph that defines the `--fast`
partition and ends "Full Stage 1 runs in `verify` proper and CI."
(`docs/v0-spec.md:1569-1596`), which gains one sentence; and §9's verbatim
generated `pre-commit` block (`docs/v0-spec.md:2227-2250`, the RED line at
`:2240`), whose message gains its partition. Revision bump: the next free
number at application time (3.87 is current at drafting,
`docs/v0-spec.md:13`).

Code and files at application time: the **three** hook copies the ruling
names — `internal/scaffold/templates/hooks/pre-commit:11`, its golden
`internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit:11`, and
this repository's installed `.selftracked/hooks/pre-commit:11` (measured
byte-identical to the template at drafting) — plus
`internal/scaffold/hookscript_test.go:154` (the RED case) and
`.github/workflows/ci.yml`, which gains the step that runs full `verify`
against this repository's own tracked tracker.

Riders at application time: `docs/v0-test-design.md` (rev 31 at drafting,
`docs/v0-test-design.md:3`) — the rc-triage RED row `TC-HOOKS-32`
(`docs/v0-test-design.md:2353`) and §13's counts, recomputed by
`scripts/check-test-design.py`, **never by hand**;
`docs/v0-entity-state-reference.md` (rev 18 at drafting, `:3`), whose
`verify` row already describes the fast partition and its open questions
(`:3453`) and whose hook cells state the R1 skip and its ground (`:3375`,
`:3324`).

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity or to any `--json` document. **No rule changes partition**:
the fast set is byte-for-byte the set it is today, and nothing new blocks
a commit.

Status: **accepted** · owner ruling on task **#46** ("The commit gate sees
only the fast verify partition", raised 2026-07-25), user-signed
2026-08-13 and recorded verbatim in the task's `status_note`
(`.selftracked/dump.sql:414`) · review tier FULL (plan §5, D-EP7 —
mandatory for anything touching the spec) · **applied 2026-08-13** — spec
rev 3.87 → 3.88 (§7's sentence, §9's verbatim block, and one new §16
clause), the three hook copies, `internal/scaffold/hookscript_test.go`'s
RED case, and a new `tracker` job in `.github/workflows/ci.yml`, with
`docs/v0-test-design.md` rev 32 and `docs/v0-entity-state-reference.md`
rev 19 riding along. Every judgment call the ruling and this proposal did
not pin is declared in the application addendum at the end.

The ruling, quoted as the ground of everything below: "Note corrected
2026-08-13: the R1 half of the premise was false - the hook's
dump+state+git add HEALS R1 before the commit object is written
(demonstrated); the surviving residue is R2/R3/R5, which commit cleanly
and which nothing re-checks (no CI verify step exists). Owner ruling:
option delta - qualify the hook's verify RED message with the partition,
add one section-7 sentence (a full-only red does not fail a commit), and
add a CI step running full selftracked verify on the tracked tracker
(makes the spec's own full-runs-in-CI promise true). Do NOT widen the gate
(+1.4s per commit or a new blocking class, measured). One amendment:
section 7 + section 9 + three hook copies + hookscript test. The hook's
unconditional pair-overwrite is #185."

Every line citation in this document is a **drafting-time** one, true
against commit `8156884cb3e4`, working tree clean; this landing moved some
of them, and the landed locations are named in the application addendum at
the end.

## Why

### The partition is invisible at the one place it is felt

The generated pre-commit runs `verify --fast --quiet`
(`docs/v0-spec.md:2238`, `.selftracked/hooks/pre-commit:9`) and, on rc=1,
says: `selftracked: verify RED — 'selftracked verify' for details;
SELFTRACKED_SKIP=1 bypasses ONCE (recorded)` (`:11`, four live copies —
the spec block, the template, the golden and the installed hook, and no
other **tracked** file carries the string; the one known untracked hit is
the gitignored translation snapshot under `work/local/`, which the applier
does not touch; command, output and the scope of that sweep in the
evidence anchor). Nothing in that message says the gate ran a **subset**.
An operator reading it learns that verify is red and that a bypass exists;
they do not learn that a *green* gate is a weaker statement than a green
`verify`, which is the fact the whole of this amendment is about.

### What the fast partition actually leaves out, and what heals itself

Seven rules are full-only, read from the code, not from the prose:
`stage1` runs R4, `DBOnly` (R6–R9, R12), R17, R15 and R10 in both
partitions and returns before R1, R2, R3, R5, R11, R13 and R16 when `fast`
is set (`internal/verify/verify.go:155-174`). Of those seven, R11, R13 and
R16 are **advisory** and never fail anything. So the red-capable residue
is exactly **R1, R2, R3, R5** — and the ruling's correction is that R1 is
not part of the problem.

**R1 heals itself, demonstrated.** Measured on a throwaway tracker: the
tracked dump was desynced by hand, full `verify` went red on both R1
conjuncts, `verify --fast --quiet` exited 0, the commit was allowed — and
the commit **object** carries a dump the hook had already regenerated and
staged, so full `verify` is green immediately after (transcript in the
evidence anchor). The hook's `dump` / `state` / `git add` sequence
(`docs/v0-spec.md:2244-2247`) is what does it, and §7 already states the
reasoning — R1 is skipped "deliberately: the hook regenerates dump +
STATE.md immediately after (§9), so the pair is fresh by construction"
(`docs/v0-spec.md:1591-1593`).

**R2 does not, demonstrated.** Same method: a path root that does not
exist is a row `paths set` writes with a warning and R2 reports until the
directory appears (`docs/v0-spec.md:1455`). Full `verify` red on R2, exit
1; `verify --fast --quiet` exit 0; `git commit` succeeded; full `verify`
still red on R2 afterwards. R3 (artifact resolution) and R5 (cited commits
resolve via `git cat-file`, `internal/verify/rules_fs.go:545-551`) are the
same shape of rule on the same side of the same partition.

### "Full Stage 1 runs in `verify` proper and CI" — the half that is true

§7's closing sentence (`docs/v0-spec.md:1596`) is not simply false, and
the premise is stated precisely rather than inherited. Full `verify`
**does** run in CI: the `gates` job runs `go test -race ./...`
(`.github/workflows/ci.yml:58`), and the test corpus invokes full
`selftracked verify` **86** times across `test/e2e/testdata` and
`internal/cli/testdata` — 71 expecting exit 0 and 15 expecting exit 1, out
of 94 `expectexit … selftracked verify` lines of which 8 carry `--fast`
(command and output in the evidence anchor) — including `init && verify`
in a fresh temp repo
(`internal/cli/testdata/init.txtar:13`), which is §16's own promise
(`docs/v0-spec.md:2803`).

What does **not** happen is the thing the ruling names: **no CI step runs
`verify` against this repository's own tracked tracker.** A grep for
`verify` in `.github/workflows/ci.yml` returns nothing, and so does one
over the `Makefile` (commands and empty output in the evidence anchor);
`make gates` is `build vet test lint fix-check vuln check-pins
check-copies check-test-design test-e2e binaries` (`Makefile:146`). So the
rules that judge the tracker against the **repository** — R2's roots, R3's
artifacts, R5's commits — are exercised in CI only against synthetic
fixtures, never against the tracker in git. That is the exact residue the
hook waves through.

## What changes

### 1. §9 — the RED message names its partition

The one line changes; every other line of the generated pre-commit is
byte-identical, and §9 ships the script verbatim, so the same bytes land
in all four places. Proposed wording:

```sh
  echo "selftracked: verify RED in the --fast partition — 'selftracked verify' for details and for the rules this gate skips (serialization; filesystem/git); SELFTRACKED_SKIP=1 bypasses ONCE (recorded)" >&2; exit 1
```

Three properties, each with its ground:

- **It names the partition by its flag**, `--fast`, which is the token the
  operator can act on: it is the flag in the script above it and the label
  `verify`'s own report prints (`mode`, `internal/verify/verb.go` — the
  report header reads `verify --fast: N violation(s), N advisory`,
  measured).
- **It characterises the skipped rules by class, not by id.** Partition
  membership has moved twice already — R10 joined the fast set (amendment
  `r10-sees-the-window-it-was-meant-to-watch`) and R17 was placed in it at
  landing (`docs/v0-spec.md:1574-1577`) — so a message enumerating
  `R1/R2/R3/R5` would be a fifth copy of the partition table that must be
  edited by every amendment that moves a rule. The **two** class words are
  §7's own two categories for the skips, in §7's own vocabulary: it skips
  "only the serialization-bound rules (R1, and R14 folded into it) and the
  filesystem/git-bound ones (R2, R3, R5, R11, R13)"
  (`docs/v0-spec.md:1577-1579`) — filesystem/git is one compound class
  there, and the message must not split it into two, which would give the
  operator a partition shape the spec does not have.
- **The bypass hint survives verbatim.** `SELFTRACKED_SKIP=1 bypasses ONCE
  (recorded)` is the phrase the existing test pins
  (`internal/scaffold/hookscript_test.go:154`) and the phrase an operator
  in a hurry looks for; a rewrite that drops it is a fix-loss, not an
  improvement.

The `elif` branch — "verify did not complete (rc=$rc …)"
(`docs/v0-spec.md:2242`) — is **not** touched: it fires when the run did
not finish, and a partition qualifier there would describe a run that
produced no verdict at all.

### 2. §7 — one sentence, at the paragraph's end

Appended after "Full Stage 1 runs in `verify` proper and CI."
(`docs/v0-spec.md:1596`). Proposed wording:

> **A red only full `verify` can see therefore does not fail a commit.**
> Four red-capable rules sit outside the fast set — R1, R2, R3, R5 — and
> R1 is healed by the hook itself, which regenerates and stages the
> dump/`STATE.md` pair immediately after the gate (§9), so a commit made
> while R1 was red still carries a fresh pair; R2, R3 and R5 commit
> cleanly and stay red afterwards, which is why the sentence above names
> CI and not the gate. A project that wants that residue re-checked runs
> full `verify` against **its own tracked tracker** in CI — materializing
> the database from the tracked dump with `load`, the database being
> gitignored by design (§9), on a **full-history** checkout, since R5
> resolves cited commits against git and a shallow one holds none of
> them; this repository's own such step is §16's. The pre-commit's RED
> message names its partition (§9), so the gate's own voice does not
> overstate what it checked.

### 3. The CI step — what runs, where, and against what

A **new job** in `.github/workflows/ci.yml`, alongside `gates`,
`dump-determinism`, `dump-determinism-agree` and `policy`. Its steps, and
the mechanism stated honestly rather than assumed:

1. `actions/checkout@v4` **with `fetch-depth: 0`**. This is load-bearing,
   not hygiene: the action's default is a depth-1 checkout, and measured
   on a `--depth 1` clone of this repository the tracker's full `verify`
   reports **82 R5 violations** — every cited commit outside the tip is
   simply absent. A shallow checkout would turn this step into a
   permanently red gate that says nothing about the tracker.
2. `actions/setup-go@v5` with `go-version-file: go.mod`, as every other
   job here does.
3. Build the binary from the checked-out source — the tool verifies its
   own tracker with the code of the commit under test.
4. `selftracked load`. **This is the answer to "how does verify run there
   with no local database":** `/.selftracked/db.sqlite*` is gitignored
   (`.gitignore:39`), so a fresh checkout carries `dump.sql` and no
   database, and `verify` refuses it —
   `{"error":{"code":"not-found","message":"no .selftracked/db.sqlite
   here; run selftracked init first"}}`, exit 1 (measured;
   `internal/verify/verify.go:61-64`). `load` materializes the database
   from the tracked dump through §8.5's whitelist parser, which is also
   why the step gains a property for free: a tracked dump that does not
   satisfy the load grammar fails at `load`, before `verify` is reached.
5. `selftracked verify` (full, no flags). Its exit code **is** the step's
   verdict — 1 on any red (`internal/verify/verb.go:68`) — so no wrapper
   script is needed and none is added. Advisory findings never affect the
   exit code, which is what keeps the step green in a CI checkout where no
   hooks are active: measured on a full clone, exit 0 with **30
   advisories** (2 × R11 "gate inactive", 28 × R13 "OPEN task has no home
   link").

Measured cost on a full clone of this repository at drafting: `load`
353 ms, full `verify` 752–834 ms. The step modifies **no tracked file**
(`git status --porcelain` empty after the run) and creates two gitignored
ones.

**The job's token permissions, stated rather than assumed.** The workflow
sets `permissions: contents: read` at the top level
(`.github/workflows/ci.yml:22-23`) and no job overrides it, so the new job
inherits read-only contents and nothing else; it needs no secret, writes
nothing back to the repository, and uploads no artifact. The applier adds
no `permissions:` block of its own — a job-level block here could only
widen what the workflow already narrowed.

**Why a separate job and not a step inside `policy`:** `fetch-depth: 0` is
this step's requirement alone, and putting it in `policy` would impose a
full-history fetch on the pin/probe/copy-drift checks that need none. This
is a recommendation, not a ruled point — see the unpinned choices.

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.

1. **The hookscript test asserts the new phrase, and does not lose the
   old one.** `internal/scaffold/hookscript_test.go:154` is the rc=1 case;
   its `wantStderr` is a single substring today. The RED case must pin
   **both** the partition phrase (which the old script did not emit —
   without that the assertion is green against the pre-amendment script
   and therefore vacuous) **and** `bypasses ONCE` (which it must not
   silently stop asserting). The precedent is explicit: the
   `rc-triage-verify-did-not-complete` amendment's applied note records
   exactly this trap — an assertion that "would have been green against
   the old script — vacuous"
   (`openspec/changes/rc-triage-verify-did-not-complete/proposal.md:46-55`).
2. **The new assertion is proved red against the old script.** The same
   precedent's closing move: the verifier ran the pre-amendment bytes and
   showed the case failing. This landing repeats it rather than asserting
   it.
3. **The golden fixture moves in lockstep.**
   `internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit` is
   pinned byte-for-byte by `TestInitGolden`
   (`internal/scaffold/scaffold_test.go:29`, `goldenDir` `:19`), so a
   template edit without a golden edit fails the test suite. That is the
   one copy pair a gate already guards.
4. **This repository's installed hook is guarded by nothing, and the
   applier must edit it by hand.** The installed-copy drift gate's table
   holds three pairs — `PROMPT.md`, `.claude/skills/selftracked/SKILL.md`,
   `.claude/rules/selftracked.md`
   (`scripts/check-installed-copies.sh:33`, `docs/v0-spec.md:2820-2823`) —
   and the hooks are among the pairs the step's own note declares **not
   compared** (`scripts/check-installed-copies.sh:99-111`). R11 does not
   cover it either: it checks a hook's location, reference and executable
   bit, never its content (`docs/v0-spec.md:1612`). A missed installed
   copy is therefore **silent**, and this obligation exists because
   nothing else will state it. The standing exposure is tracked as task
   **#199** ("the installed pre-commit hook and section 9's verbatim block
   are guarded by no drift gate", `.selftracked/dump.sql:567`), whose note
   names this amendment as where both halves are recorded as obligations:
   this row is half (a).
5. **§9's verbatim block is checked by no gate.** Nothing in `internal/`,
   `test/`, `scripts/` or the `Makefile` compares the spec's code fence
   against the template bytes; the only tooling that reads
   `docs/v0-spec.md` is the retired `scripts/check-inventory.py`
   (command and output in the evidence anchor). The spec block is edited
   by hand and reviewed by hand, and this row says so rather than letting
   a reader assume symmetry with the golden. This is half (b) of task
   **#199** (`.selftracked/dump.sql:567`); closing it — extending the
   drift-gate pair table or stating the exclusion — is that task's route,
   not this amendment's.
6. **The rc-triage RED row states the message's new topic.**
   `TC-HOOKS-32` (`docs/v0-test-design.md:2353`) is the RED-branch row and
   its case text is about refusal, not about wording; the partition
   qualifier is a new assertion and needs a row of its own or an amended
   one. §7.x's partition list in the same document (`(ii) *pre-commit rc
   triage*`, `docs/v0-test-design.md:2298-2300`) is unchanged — the
   triage's three classes do not move.
7. **A row for the CI step's contract.** What is asserted is not a CLI
   behaviour but a workflow property, and the honest form is narrow: on a
   checkout carrying the tracked dump and no database, `load` followed by
   full `verify` exits 0, and the same sequence on a tracker carrying a
   planted R2/R3/R5 violation exits 1. Whether that becomes a test-design
   row, a red fixture script beside
   `scripts/check-installed-copies-fixture.sh`, or nothing at all is an
   unpinned choice below — but the standing rule ("a gate that cannot
   fail is decoration", stated for the rule battery at
   `docs/v0-spec.md:1619` and restated in §16 at `:2832`) is what the
   applier must answer to.
8. **Existing rows that must stay green and are NOT rewritten:** every
   `TC-HOOKS` row of the rc-triage and chaining families
   (`docs/v0-test-design.md:2322-2370`), `TC-PAIR-07` (`:2478`) and
   `TC-PAIR-20` (`:2491`), which assert the hook's refresh-and-stage
   behaviour this amendment does not touch, and `TC-SCAF-17` (`:2416`),
   which asserts the hook pair is rewritten unconditionally by `init`.
9. **`make gates` exits 0 at the applying commit**, and the CI run of the
   new job is green on the tracker as committed — the second is not
   implied by the first, since no local target runs the new step.

## What this change does NOT do

- **It does not widen the gate.** No rule moves into `--fast`, no new
  blocking class is created, and the commit boundary costs exactly what it
  costs today. The ruling forbids it in those words and prices it at
  "+1.4s per commit"; that figure is the ruling's own measurement and is
  **not** re-derived here. What was measured at drafting, on this
  repository's tracker in a full clone, is the shape of the same fact:
  `verify --fast --quiet` 19 ms against full `verify` 752 ms, best of
  three each.
- **It does not touch the hook's unconditional pair-overwrite.** The hook
  runs `dump`, `state` and `git add` on every commit regardless of the
  tree's divergence state; that is **task #185** by the ruling's own last
  sentence, and it is the mechanism that heals R1 here. Naming it is the
  point — this amendment *relies* on the behaviour #185 questions, and a
  future decision there changes the §7 sentence's first clause.
- **It does not change what `verify` computes.** No rule's predicate,
  message, severity or partition membership moves; `internal/rules/`,
  `internal/verify/` and `internal/verb/` are untouched.
- **It does not touch the `elif` did-not-complete branch, the skip branch,
  the binary-absent branch, `post-commit`, or the chaining recipe.**
- **It does not resolve open question `T-16`.**
  `docs/v0-entity-state-reference.md:3453` already records that §7's "it
  skips **only**" clause (`docs/v0-spec.md:1577-1579`) omits R16, which
  the code runs full-only (`internal/verify/verify.go:167`). The sentence
  this amendment adds lands next to that clause and deliberately does not
  repair it: a skip-list correction is a separate finding with its own
  route, and folding it in would let an amendment about the commit gate
  silently close a tracked divergence question. The §7 sentence is
  therefore worded over the **red-capable** rules (R1, R2, R3, R5), which
  is true under either reading of the skip list, since R16 is advisory.
- **It does not add the hook pair to the installed-copy drift table.**
  Obligation 4 states the exposure; closing it is a change to §16's
  guarded pair list, which the ruling did not authorize and which would
  need its own red fixture.
- **It does not make CI fail on advisories.** R11's two "gate inactive"
  warnings are structural in a CI checkout and R13's are backlog hygiene;
  a step that failed on them would be red on arrival.
- **No schema change, no schema-version bump, no dump migrates, no
  `--json` document changes.**

## Consequences accepted

- **CI gains a way to be red that the commit gate cannot pre-empt.** That
  is the change's purpose and its cost: a commit that the hook allows —
  a path root deleted, an artifact moved, a `commits` cell citing a sha
  that does not resolve — is now caught after the push instead of never.
  The repair is a local `selftracked verify` before pushing, which is what
  §7's own text has always advised.
- **A history rewrite turns the step red.** R5 resolves every non-`legacy:`
  commits cell against git; any operation that rewrites shas invalidates
  the tracker's own citations wholesale (the same coupling that made the
  pre-publication rewrite a tracker event). Measured proxy: 82 R5
  violations on a shallow clone. This is a true finding by the rule, not a
  false positive, and the step will report it loudly.
- **The step's runtime is added to every push and pull request** — about
  1.2 s of tool time plus a full-history checkout and a Go build. The
  full-history fetch is the dominant part and grows with the repository.
- **A fifth copy of a message becomes four again.** The RED line lives in
  the spec, the template, the golden and the installed hook; three of the
  four are guarded (golden by `TestInitGolden`, the assertion by the
  hookscript test), and the spec block and the installed copy are hand
  work. This amendment does not change that ratio, it exercises it.
- **The message gets longer.** The RED line grows from 103 to 193 runes
  (measured on the two strings) and will wrap in a narrow terminal. Accepted deliberately:
  the phrase an operator needs first ("verify RED") stays leftmost, and
  the bypass hint stays last where it already is.
- **Availability: a pull request's own dump sets the step's workload.**
  `load` bounds a single value (64 MiB) and a single statement (1 MiB) and
  imposes no total-size and no row-count cap, so a dump made of many small
  well-formed `INSERT`s inflates the job's runtime and memory; the timings
  above were measured on this repository's tracker only. Accepted with its
  calibration: on a pull request the `gates` job already builds and runs
  the branch's arbitrary Go code — a strictly larger surface than parsing
  its dump — so this is a marginal addition to an existing exposure, not a
  new class, and the runner's own job timeout is the backstop. The missing
  cap is recorded as task **#187** (`.selftracked/dump.sql:555`), which
  states the same absence on `import`'s unbounded read; a bound decided
  there covers this step too.
- **Publication: nothing new is exposed.** The CI step prints `verify`'s
  own report — rule ids, task ids, epic slugs and path roots already
  present in the tracked dump and in `STATE.md`. No path outside the
  repository, no machine identity, and no gitignored content reaches the
  log; the two files the step creates are gitignored and are not uploaded
  as artifacts.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation.

1. **The exact RED wording.** The ruling fixes the *content* ("qualify …
   with the partition"), not the string. Recommended: the wording in
   "What changes" §1 — class words rather than rule ids, for the
   maintenance reason given there, and the class words are §7's own **two**
   ("serialization; filesystem/git", `docs/v0-spec.md:1577-1579`), not a
   three-way split that would restate the partition's shape. The
   enumerating variant
   (`R1/R2/R3/R5 are not checked here`) is more precise on the day it
   lands and stale on the day a rule moves partition, which has happened
   twice.
2. **Whether the CI step is a new job or a step in `policy`.**
   Recommended: **a new job**, because `fetch-depth: 0` is its
   requirement alone and `policy`'s three checks need no history. Cost of
   the alternative: one extra runner start versus a full-history fetch on
   an existing job.
3. **The job's name.** Recommended: something naming the subject, e.g.
   `tracker`, since the existing job names (`gates`, `policy`,
   `dump-determinism`) each name what they judge rather than how.
4. **How the binary is built in that job** — `go build -o … ./cmd/selftracked`
   then invoke, versus `go run ./cmd/selftracked`. Recommended: **build**,
   matching `make binaries` and keeping the two invocations (`load`, then
   `verify`) on one compiled artifact.
5. **Whether the step gets a red fixture.** §16's standing rule is that a
   gate which cannot fail is decoration, and the
   `gates-catch-installed-copy-drift` precedent shipped one
   (`scripts/check-installed-copies-fixture.sh`). Recommended: **no new
   fixture script** — this step is an *invocation* of a battery that
   already carries a red fixture per rule (§16), not a new comparison
   implementation, and its ability to fail is demonstrable by the
   measurement in this document. If the owner reads §16's rule as
   applying to every step, the fixture is a scratch tracker with a planted
   missing path root, asserting exit 1.
6. **Whether §16's normative gate battery gains a clause for the step.**
   The ruling names §7 and §9 only, but §16 enumerates the battery
   normatively and `gates-catch-installed-copy-drift` set the precedent
   that a new CI step is a §16 row rather than a silent workflow edit
   (`docs/v0-spec.md:2813-2840`). Recommended: **yes, one clause** — the
   §7 sentence as drafted ends "this repository's own such step is §16's",
   which is a dangling pointer unless §16 gains the row. If the owner
   reads the ruling's section list as exhaustive, that clause is dropped
   from the §7 sentence, which then states only the generic contract and
   cites no step at all. §7 must not carry the self-referential half on
   its own: it specifies the tool for any adopter, and the CI battery for
   this repository is §16's subject by construction.
7. **How the hookscript test asserts two phrases.** The case struct
   carries one `wantStderr` string across eleven rows
   (`internal/scaffold/hookscript_test.go:132-160`), and its comment
   states "one row per pre-commit branch". Recommended: **widen the field
   to a slice** and give the RED row both phrases — mechanical across the
   other ten rows and it preserves the one-row-per-branch invariant. The
   alternative, a second RED row, breaks that invariant to avoid touching
   ten lines.
8. **Whether the test-design change is a new row or an edit to
   `TC-HOOKS-32`.** Recommended: **a new row**, leaving `TC-HOOKS-32` to
   assert the refusal it already asserts, so the message contract and the
   exit contract fail separately.
9. **Whether `docs/v0-entity-state-reference.md` rides.** Its `verify`
   row (`:3453`) and its hook cells (`:3324`, `:3375`) describe
   the partition and the R1 skip in prose that this amendment makes more
   precise rather than false. Recommended: **one edit, to the `verify`
   row**, stating that a full-only red does not fail a commit and that CI
   re-checks the tracker; the other cells already say what they need
   to and a broader sweep would be a rewrite, not a rider.

## Evidence anchor

Measured 2026-08-13 against a binary built from this working tree
(`bin/selftracked`, built by `make binaries`), commit `8156884cb3e4`,
working tree clean. Every tracker command ran in a throwaway tracker or in
a **clone** under a scratch directory outside this repository. **No
command in this transcript wrote to this repository's own
`.selftracked/`**; task #46's ruling was read from the tracked `dump.sql`
as text.

Premise 1 — an R2-red tracker commits cleanly, and stays red:

    $ selftracked paths set research docs/nope
    warning: research root "docs/nope" does not exist (R2 reports it until it does)
    research -> docs/nope                                                  [exit 0]
    $ selftracked verify
    FAIL R2: path root "docs/nope" (research) does not exist
    verify full: 1 violation(s), 0 advisory                                [exit 1]
    $ selftracked verify --fast --quiet
    (nothing)                                                              [exit 0]
    $ git commit -q -m 'a commit while R2 is red'
    selftracked: staged refreshed dump.sql + STATE.md                      [exit 0]
    $ selftracked verify
    FAIL R2: path root "docs/nope" (research) does not exist               [exit 1]

Premise 2 — R1 is healed by the hook before the commit object is written
(the ruling's correction, re-derived):

    $ printf -- '-- desynced by hand\n' >> .selftracked/dump.sql
    $ selftracked verify
    FAIL R1: dump.sql does not match the database (dirty dump); run selftracked dump
    FAIL R1: tracked dump does not reload: data line 11: dump refused: …
    verify full: 2 violation(s), 0 advisory                                [exit 1]
    $ selftracked verify --fast --quiet
    (nothing)                                                              [exit 0]
    $ git commit -q -m 'commit while R1 was red'
    selftracked: staged refreshed dump.sql + STATE.md                      [exit 0]
    $ git show HEAD:.selftracked/dump.sql | tail -2
    (the regenerated dump — the hand-added line is absent)
    $ selftracked verify
    verify full: 0 violation(s), 0 advisory                                [exit 0]

Premise 3 — the CI mechanism, on a full clone with no database:

    $ selftracked verify
    {"error":{"code":"not-found","message":"no .selftracked/db.sqlite here; run selftracked init first"}}  [exit 1]
    $ selftracked load
    loaded .selftracked/db.sqlite from .selftracked/dump.sql               [exit 0]
    $ selftracked verify
    warn R13: OPEN task #64 has no home link
    … (30 advisories: 2 × R11, 28 × R13)
    verify full: 0 violation(s), 30 advisory                               [exit 0]
    $ git status --porcelain
    (empty — no tracked file modified)

Premise 4 — a shallow checkout, which is `actions/checkout@v4`'s default:

    $ git clone --depth 1 file://<repo> shallow && cd shallow
    $ git rev-parse --is-shallow-repository → true ; rev-list --count HEAD → 1
    $ selftracked load  → exit 0
    $ selftracked verify
    FAIL R5: worklog adoption-contract/3 cites "c5d5173", which does not resolve
    … 82 FAIL rows, all R5
    {"error":{"code":"verify","message":"82 integrity violation(s)"}}      [exit 1]

Timings, best of three each, on a full clone of this repository:

    load 353 ms · verify --fast --quiet 19 ms · verify (full) 752–834 ms

Negative claim, with its command. No CI step and no `make` target runs
`verify`:

    $ grep -n 'verify' .github/workflows/ci.yml
    (no output, exit 1)
    $ grep -n 'verify' Makefile
    (no output, exit 1)

Negative claim, with its command. Nothing gates §9's verbatim block
against the template — the only non-`docs/` files naming the spec are the
two drift-gate scripts (in comments) and the retired inventory checker:

    $ grep -rn 'v0-spec' --include='*.go' --include='*.sh' --include='*.py' \
        --include='Makefile' . --exclude-dir=.git | grep -v '^./docs/'
    scripts/check-inventory.py:30:SPEC = ROOT / "docs" / "v0-spec.md"
    scripts/check-installed-copies-fixture.sh:2:# … docs/v0-spec.md section 16,
    scripts/check-installed-copies.sh:2:# … docs/v0-spec.md section 16,

Population of the RED message, with its command and **with its scope** —
four live copies among **tracked** files, the remaining tracked hits being
this task's own note, the test's substring and two historical documents:

    $ grep -rn 'verify RED' . --exclude-dir=.git
    .selftracked/hooks/pre-commit:11
    internal/scaffold/templates/hooks/pre-commit:11
    internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit:11
    docs/v0-spec.md:2240
    .selftracked/dump.sql:414                       (task #46's own note)
    internal/scaffold/hookscript_test.go:154        (asserts "bypasses ONCE")
    docs/research/2026-07-24-open-questions-fork-analysis.md:160
    openspec/changes/rc-triage-verify-did-not-complete/proposal.md:15

That listing is **gitignore-scoped, and the scope is load-bearing**: the
grep that produced it silently drops ignored paths, so its silence is
evidence about tracked files and about nothing else. Re-run without that
shadowing (`command grep`, or `git grep` for the tracked half plus a plain
sweep for the rest), the working tree holds one further hit — the
gitignored translation snapshot under `work/local/`, which carries the
live string verbatim, is not a copy the ruling names, and is not edited by
this amendment. The general form of the hazard, recorded because this
document is full of negative claims: a negative claim over the **working
tree** needs an unshadowed grep or an explicit statement of its scope; the
negative claims above are all scoped to tracked files.

The three hook copies are byte-identical at drafting:

    $ diff .selftracked/hooks/pre-commit internal/scaffold/templates/hooks/pre-commit
    $ diff internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit \
           internal/scaffold/templates/hooks/pre-commit
    (both silent)

Full `verify` does run in CI, inside the test suite — the count behind
"the promise's true half":

    $ grep -rh 'expectexit .* selftracked verify' \
        test/e2e/testdata/ internal/cli/testdata/ \
        | sed 's/[[:space:]]*$//' | sort | uniq -c | sort -rn
    69 expectexit 0 selftracked verify
    13 expectexit 1 selftracked verify
     5 expectexit 0 selftracked verify --fast
     2 expectexit 0 selftracked verify --fast --quiet
     1 expectexit 1 selftracked verify --quiet
     1 expectexit 1 selftracked verify --json
     1 expectexit 0 selftracked verify --quiet --json
     1 expectexit 0 selftracked verify --quiet
     1 expectexit 0 selftracked verify --fast --quiet --json

    94 lines total; 8 carry `--fast`, so 86 are full-verify invocations
    (71 expecting exit 0, 15 expecting exit 1).

Code read this pass: `internal/verify/verify.go` (`Run` `:59-78`, `stage0`
`:83-114`, `stage1` `:116-176`, the full-only list `:160-174`);
`internal/verify/verb.go` (`mode`, the report line `:156`, the exit
mapping `:64-69`, its `Status: 1` at `:68`); `internal/verify/rules_fs.go` (`r2` `:160`, `r3` `:207`,
`r5` `:255`, `commitResolves` `:545-551`, `gitPresent` `:555`);
`internal/rules/rules.go` (`DBOnly` `:29-40`, `R4` `:50`);
`internal/scaffold/hookscript_test.go` (whole file);
`internal/scaffold/scaffold_test.go` (`goldenDir` `:19`, `TestInitGolden`
`:29`); `scripts/check-installed-copies.sh` (the pair table `:30-59`, the
not-compared note `:88-112`); `.github/workflows/ci.yml` (whole file);
`Makefile` (the `gates` target `:146`); `docs/v0-spec.md` §7
(`:1567-1620`), §9's hook block (`:2227-2260`), §16 (`:2801-2840`).

## Application addendum (2026-08-13)

Recorded at application time, when the proposal's wording met the live
documents. Every judgment call the ruling and this proposal did not pin is
declared here, and the line citations are the **landed** ones.

1. **Revision 3.87 → 3.88**, the status line (`docs/v0-spec.md:13`) and the
   history entry (`:541`) both. The entry states the premise — a RED
   message that said only that verify was red, so a green gate read as a
   green `verify` — the correction that R1 is not the residue, what §7,
   §9 and §16 now say, and the cost actually paid: no rule changes
   partition, nothing new blocks a commit, no schema change, no new verb,
   no new flag, no `--json` document changes.
2. **Unpinned choice 1 taken as recommended: the RED wording is the
   proposal's string, byte for byte**
   (`docs/v0-spec.md:2271`, and `:11` of each of the three hook copies).
   Class words, not rule ids, and the class words are §7's own **two**.
   Measured on the two strings: 103 runes → 193.
3. **The four copies were edited as four files and are byte-identical**
   (`internal/scaffold/templates/hooks/pre-commit:11`, its golden
   `internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit:11`,
   this repository's installed `.selftracked/hooks/pre-commit:11`, and the
   spec block). Obligation 4's exposure is why the installed copy is on
   that list: no gate compares it. The golden was edited by hand rather
   than regenerated with `-update-golden`, and `TestInitGolden` is what
   makes that safe rather than a claim — it compares the golden against
   the bytes `init` writes, so its passing IS the proof that the hand edit
   equals the generated output. The `-update-golden` route was declined
   because it deletes and rewrites the whole golden tree to change one
   line.
4. **Unpinned choices 2 and 3 taken as recommended: a new job named
   `tracker`** (`.github/workflows/ci.yml:177`, `name:` at `:186`), beside
   `gates`, `dump-determinism`, `dump-determinism-agree` and `policy`. Its
   four steps are `actions/checkout@v4` with `fetch-depth: 0`,
   `actions/setup-go@v5` with `go-version-file: go.mod`, the build, then
   `load` and `verify`. It declares **no** `permissions:` block of its
   own: the workflow's top-level `contents: read` (`:22-23`) is what it
   inherits, and a job-level block here could only widen it.
5. **Unpinned choice 4 taken as recommended: the binary is built**, not
   `go run` — `go build -trimpath -o bin/selftracked ./cmd/selftracked`,
   the `-trimpath` and the output path both matching `make binaries`
   (`Makefile:31`), and the two invocations share the one artifact.
6. **Unpinned choice 5 taken as recommended: no new red fixture script.**
   The step is an invocation of a battery whose every rule already ships
   one; §16's clause says so in those words rather than leaving the
   omission silent, and the ability to fail is demonstrated by the
   measurement rather than asserted (a shallow clone of this repository,
   `load` green, `verify` exit 1 on **82** R5 violations, re-derived at
   application time).
7. **Unpinned choice 6 taken as recommended: §16 gains one clause**
   (`docs/v0-spec.md:2872-2893`), so §7's "this repository's own such step
   is §16's" is not a dangling pointer. Three properties are normative
   there — the full-history checkout, the `load` that materializes the
   gitignored database, and `verify`'s own exit code as the verdict — and
   the clause states what the step does **not** ship (a red fixture of its
   own) and that it writes no tracked file.
8. **§7's sentence landed as drafted** (`docs/v0-spec.md:1614-1627`),
   appended to the paragraph that ended "Full Stage 1 runs in `verify`
   proper and CI." The `elif` did-not-complete branch, the skip branch,
   the binary-absent branch, `post-commit` and the chaining recipe are
   untouched, and `T-16` is left open exactly as the proposal requires:
   the sentence is worded over the **red-capable** rules.
9. **Unpinned choice 7 taken as recommended: `wantStderr` is now a
   `[]string`** (`internal/scaffold/hookscript_test.go:141`), every entry
   required to appear, so the one-row-per-branch invariant survives. The
   RED row pins **three** phrases rather than the proposal's two
   (`:164-172`): the partition, the skipped classes, and `bypasses ONCE`.
   The two silent rows carry `nil`, which the assertion loop (`:200`)
   treats as "assert nothing", as the old empty-string sentinel did.
   Obligation 2 is discharged empirically, not asserted: HEAD's
   pre-amendment hook bytes were run under `/bin/sh` with a verify-rc=1
   stub, and of the three phrases two are **ABSENT** from its stderr and
   only `bypasses ONCE` is present — so the new case is red against the
   old script and green against the new one, never vacuous.
10. **Unpinned choice 8 taken as recommended, and the family is declared:
    two new `contract` rows, no `TC-REG` row.** `TC-HOOKS-56`
    (`docs/v0-test-design.md:2395`) carries obligation 6 beside
    `TC-HOOKS-32`, which keeps the exit contract; `TC-PAIR-56` (`:2546`)
    carries obligation 7's CI-step contract beside `TC-PAIR-08`'s
    fresh-clone `load` and `TC-PAIR-54`'s R1-in-`--fast`. Task **#46**
    gets no `regression` row although §10's convention is one case per
    adjudicated defect task: that family's rows are expected-fail cases
    over a code defect, and what this landing asserts is a message's
    wording and a repository gate's contract. Both rows trace #46 through
    their `cites` cell instead, and the revision-32 note (`:423`) states
    the decision so a later reader does not read the absence as an
    oversight. Document revision 31 → 32; §13's counts were recomputed by
    `scripts/check-test-design.py`, never by hand — 1685 cases,
    `contract` 1473 → 1475, `TC-HOOKS` 55 → 56, `TC-PAIR` 55 → 56, `char`
    and `regression` unmoved (`:3436`).
11. **Unpinned choice 9 taken as recommended:
    `docs/v0-entity-state-reference.md` rev 18 → 19, one edit.** §9's
    `verify` row (`:3468`) gains what the partition costs at the commit
    boundary and what re-checks the residue; the hook cells of §7.8's pair
    table and the R1-skip passage beneath it are untouched, being already
    true. No `SS-n`/`T-n` id is added, removed or renumbered — `T-16`
    stays open — and no entry opens or closes. The revision note is at
    `:332`.
12. **Obligation 5 and the rest of #199 are NOT closed here.** Nothing
    gates §9's verbatim block against the template, and the installed hook
    joins no drift-gate pair table: both halves stay task #199's, and this
    landing exercised the exposure rather than removing it — the four
    copies were kept in step by hand and by `TestInitGolden`, which covers
    exactly one of the three pairs.
13. **No schema change, no schema-version bump, no dump migrates, no new
    verb, no new flag, no `--json` document change**;
    `internal/schema/ddl.sql`, `internal/rules/`, `internal/verify/` and
    `internal/verb/` are untouched, and no rule's predicate, message,
    severity or partition membership moves. The one code file edited is a
    test. `make gates` exits 0 at the applying commit; the new job's own
    green run is CI's to report, since no local target runs it.
