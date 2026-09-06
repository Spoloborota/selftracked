# Change: the hook refuses to overwrite a pulled dump

Target: `docs/v0-spec.md` §9's verbatim generated `pre-commit` block
(`docs/v0-spec.md:2840-2863`, the fence opening at `:2842` and the `dump` /
`state` / `git add` sequence at `:2857-2860`), which gains two lines; §8.4
(`docs/v0-spec.md:2378`), which gains one sentence naming the hook as a
reader of the divergence signal; and §7's R1-skip passage
(`docs/v0-spec.md:2173-2191`, the "R1 is healed by the hook itself" clause
at `:2180-2183`), which gains a qualifier. Revision bump: **the next free
number at application time** (the status line reads revision 3.110 at
drafting, `docs/v0-spec.md:13`).

Code and files at application time: the **three executable hook copies** —
`internal/scaffold/templates/hooks/pre-commit:14` (the source template),
its golden `internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit`
and this repository's installed `.selftracked/hooks/pre-commit` (both
measured byte-identical to the template at drafting; commands in the
evidence anchor) — plus `internal/scaffold/hookscript_test.go`, whose
`TestGeneratedPreCommitBranches` (`:129-207`) gains cases. With §9's block
that is **four** copies of the same bytes, exactly as
`the-gate-names-its-partition` landed
(`openspec/changes/the-gate-names-its-partition/proposal.md:654-665`).

Riders at application time: `docs/v0-test-design.md` (**revision next**;
revision 55 at drafting, `docs/v0-test-design.md:3`) — `TC-PAIR-30`
(`:2966`) retyped, one new `TC-HOOKS` row, and §13's counts
(`:3938-3963`) recomputed by `scripts/check-test-design.py`, **never by
hand**; `docs/v0-entity-state-reference.md` (**revision next**; revision 36
at drafting, `:3`) — the `T-21` row (`:4149`) marked resolved and the §7.8
pair-table cell for `externally changed × pre-commit hook` (`:3760`)
rewritten.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity or to any `--json` document — the signal the hook reads is a
field `prime --json` already emits (`internal/verb/prime.go:54`). **No rule
changes partition**: the fast set is byte-for-byte the set it is today, and
`verify` computes exactly what it computes now.

Status: **proposed** · task **#185** ("The pre-commit hook regenerates and
stages the tracked pair with no divergence check (T-21)", `OPEN` at
drafting — `selftracked show '#185' --json`, quoted in the evidence anchor)
· named as its own residue by the ruling that produced
`the-gate-names-its-partition`: "The hook's unconditional pair-overwrite is
#185" (`openspec/changes/the-gate-names-its-partition/proposal.md:56-58`)
· review tier FULL (plan §5, D-EP7 — mandatory for anything touching the
spec) · **forks for the owner: none** — the one candidate (the check's
placement relative to the skip branch) is settled by #46's recorded ruling
and is recorded under "What this change does NOT do".

Every line citation in this document is a **drafting-time** one, true
against commit `a1fe202` with `.selftracked/dump.sql` and `STATE.md`
carrying pre-existing modifications this drafting did not make and did not
touch.

## Why

### The spec forbids the move; the hook makes it, silently, on every commit

§8.4 states the invariant in one clause: "**nothing may overwrite a pulled
dump before the divergence is reconciled**" (`docs/v0-spec.md:2455-2456`).
It also states, at length, that the reconciliation is **not** the tool's
call: divergence has "**two directions**, and they call for opposite,
irreversible moves" (`:2390-2392`), and "the choice is the **operator's**,
deliberately: a legitimate `load --force` discards rows on purpose, so no
row-count comparison can decide it" (`:2415-2417`). A write verb therefore
**refuses** in the externally-changed state (`:2387-2389`), and the refusal
names both recoveries and the test that selects between them (`:2407-2415`)
— implemented as `divergenceCore` (`internal/verb/pipeline.go:357-420`,
wired into the write pipeline at `:164-165`), whose two message constants
are §8.4's own sentences (`:335-349`).

The generated pre-commit reaches none of that. Past the rc triage
(`internal/scaffold/templates/hooks/pre-commit:9-14`) it runs
`selftracked dump` (`:15`), `selftracked state` (`:16`) and
`git add .selftracked/dump.sql STATE.md` (`:17-18`) unconditionally; no
line reads the sidecar, and no line calls `prime`. And `verify --fast`
skips R1 — the one rule that compares the tracked pair against its
regeneration — so nothing in the chain goes red for a divergence
(`docs/v0-spec.md:2173-2178`).

Re-derived live on a throwaway tracker at drafting (full transcript in the
evidence anchor): with the tracked dump reverted under a database holding a
newer write, `prime --json` reported `"dump_divergence":true`; the shipped
hook ran to completion, printed `selftracked: staged refreshed dump.sql +
STATE.md`, **exited 0**, staged a dump derived from the local database over
the pulled one, and `prime --json` then reported `"dump_divergence":false`
— the divergence gone, resolved in one direction, by nobody. That is the
local-DB-is-good recovery §8.4 assigns to the operator
(`docs/v0-spec.md:2397-2404`), performed on a commit made for an unrelated
reason. It is recorded as tension `T-21`
(`docs/v0-entity-state-reference.md:4149`) and pinned as **current
behaviour**, not as a satisfied contract, by `TC-PAIR-30`
(`docs/v0-test-design.md:2966`, type `char`).

### Why refusing, and not warning

A hook that overwrites and warns has already made the choice §8.4 reserves.
The warning arrives after the irreversible half — the pulled dump is gone
from the working tree and staged for the commit — and "the measured defect
was never a wrong recovery but a reader who was never told a decision
existed" (`docs/v0-spec.md:2417-2418`) describes precisely the reader who
is told after the fact.

The refusal costs an unrelated commit, and that cost is bounded by what the
state already is: the externally-changed state is a **stop-and-reconcile**
state for every write verb today (`internal/verb/pipeline.go:414-419`), and
for the operator's own loop — the skill's step 1 says "**stop and reconcile
first** — do not write over a diverged tracker"
(`.claude/skills/selftracked/SKILL.md`, step 1). An unrelated commit made in
that state is exactly the case `T-21` names, and refusing it is the same
answer every other door already gives.

### Why `prime --json` is the signal

`divergenceReport` (`internal/verb/prime.go:520-544`) is the only read-only
implementation of §8.4's comparison: it reads the tracked dump and the
sidecar (`:521-522`), treats either being unreadable as divergent
(`:523-528`, §8.4's safe default at `docs/v0-spec.md:2420-2422`), returns
**not divergent** when the sidecar hash matches the tracked bytes
(`:530-532`), and only on a mismatch regenerates from the database in
memory (`:536`) and compares — equal is **crash residue** and not divergent
(`:540-541`), different is the external change (`:543`). The three-way
shape is what keeps crash residue from becoming a false refusal, and it is
the comparison §8.4 mandates rather than a second implementation of it.
`fillDivergence` (`:504-513`) sets the field whose struct tag fixes the
JSON key — the `DumpDivergence` field carries the struct tag
`json:"dump_divergence"` (`:54`). Go's
encoder emits compact JSON, so the key and its value arrive as the
contiguous bytes `"dump_divergence":true` — measured, and quoted in the
evidence anchor.

The two alternatives are worse for stated reasons. A shell hash compare
would be a second copy of Go logic in a file no drift gate guards — the
exposure task **#199** exists for. A full `verify` would re-widen the gate
the `the-gate-names-its-partition` ruling forbade widening in those words
("Do NOT widen the gate (+1.4s per commit or a new blocking class,
measured)", `openspec/changes/the-gate-names-its-partition/proposal.md:55-56`).
`prime --json` costs a hash compare in the common case; measured at
drafting on a fresh clone of this repository's own tracker (1332 `INSERT`
lines) it is **0.04–0.06 s**, against 0.81–0.87 s for a full `verify` on
the same tracker.

## What changes

### 1. §9 — two lines, before the overwrite

Inserted after the rc triage's closing `fi`
(`internal/scaffold/templates/hooks/pre-commit:14`) and **before**
`selftracked dump` (`:15`). Every other line of the generated pre-commit is
byte-identical, and §9 ships the script verbatim, so the same bytes land in
all four places. Proposed text, verbatim — the hook text **is** the spec
surface here:

```sh
divergence=$(selftracked prime --json) || { echo "selftracked: prime did not complete (rc=$? — the divergence check could not run) — re-run; not bypassable as RED" >&2; exit 1; }
if printf '%s' "$divergence" | grep -q '"dump_divergence":true'; then
  echo "selftracked: the tracked dump changed under this database (a pull or a checkout) — refusing to overwrite it; this hook chose neither recovery and the choice is yours: if the tracked dump is the good side run 'selftracked load --force' (it replaces the local database, discarding every unsynced local write), if the local database is the good side run 'selftracked dump' (it discards nothing), then 'selftracked verify' and the 'selftracked state' its R1 may name, then commit; 'selftracked prime' says what this database holds" >&2; exit 1
fi
```

Properties, each with its ground:

- **POSIX sh, no `jq`.** The value is captured once into a shell variable
  and matched with `grep -q` against the compact key — the idiom the file
  already uses (`command -v`, `[ "$rc" = 1 ]`, `|| { echo …; exit 1; }`).
  `sh -n` clean and driven under real `/bin/sh` in the evidence anchor.
- **A `prime` that does not complete is the rc-triage's "did not complete"
  class.** The command substitution's non-zero status takes the first
  branch, whose message mirrors `:13`'s wording ("re-run; not bypassable as
  RED"): a divergence check that could not run is not evidence that the
  tree is safe, and the same reasoning that refuses an unfinished `verify`
  refuses an unfinished `prime`.
- **The refusal names both recoveries in §8.4's own words** — `load --force`
  with the discard stated (`docs/v0-spec.md:2395-2397`), `dump` with
  "discards nothing" (`:2400-2401`), then `verify` and the `state` its R1
  may name (`:2401-2403`), then the bookkeeping commit — **and says the
  hook chose neither**, which is the sentence that distinguishes this
  message from a tool that decided. It also points at `prime`, §8.4's own
  read-only witness of what the database holds (`:2412-2413`).
- **The gate-skip marker exits before this refusal — and overwrites
  nothing by running nothing; nothing else past the triage bypasses it.**
  `SELFTRACKED_SKIP=1` is a bypass of the
  **verify gate**; it takes the branch at
  `internal/scaffold/templates/hooks/pre-commit:4-8`, which writes the R15
  marker (`docs/v0-spec.md:2046`) and exits 0 **without reaching `dump`,
  `state` or `git add`** — so on that path the pulled dump is not
  overwritten either, by not running rather than by refusing (measured: the
  tracked dump's bytes are unchanged across a skipped run). The reconcile
  **is** the bypass: running `selftracked dump` rewrites the sidecar, the
  next `prime` reports `false`, and the next commit passes — measured, in
  the evidence anchor. The check's placement relative to the skip branch is
  not reopened here — see "What this change does NOT do".

### 2. §8.4 — one sentence

Appended to the bullet that already says "`prime` performs the same
comparison read-only and reports `"dump_divergence": true` so a session
starts knowing (§11.1)" (`docs/v0-spec.md:2457-2458`). Proposed wording:

> The generated pre-commit is a **reader** of that report: before it
> regenerates and stages the tracked pair (§9) it asks `prime`, and in the
> externally-changed state it **refuses the commit**, naming both
> recoveries and choosing neither — the invariant above binds the hook as
> it binds a write verb, and a hook that overwrote and warned would have
> made the operator's choice for them.

### 3. §7 — a qualifier on the R1-heals clause

§7 currently says R1 "is healed by the hook itself, which regenerates and
stages the dump/`STATE.md` pair immediately after the gate (§9), so a
commit made while R1 was red still carries a fresh pair"
(`docs/v0-spec.md:2180-2183`). That is true only where the overwrite
direction is right. Proposed qualifier, inserted at the clause:

> … R1 is healed by the hook itself **in the non-divergent state**, which
> regenerates and stages the dump/`STATE.md` pair immediately after the
> gate (§9), so a commit made while R1 was red still carries a fresh pair;
> **in the externally-changed state the hook refuses instead (§8.4), and no
> commit is made at all** …

The sibling amendment `the-gate-names-its-partition` predicted exactly this
edit: "a future decision there changes the §7 sentence's first clause"
(`openspec/changes/the-gate-names-its-partition/proposal.md:339-344`).

### 4. The entity reference

- **`T-21` (`docs/v0-entity-state-reference.md:4149`) is marked resolved**
  in the row's own convention — the bold lead the register uses for a
  settled entry, as `SS-16` (`:4054`, "**The third is now answered too, and
  this entry closes**") and `SS-30` (`:4068`, "**Withdrawn — answered:
  §9 (rev 3.47).**") do — stating that the hook now refuses and choosing
  neither direction, citing this amendment by slug and task **#185**, with
  the id kept for numbering stability.
- **The §7.8 pair-table cell** for `externally changed × pre-commit hook`
  (`:3760`) is rewritten: it currently reads "the hook does not refuse for
  this state". It now reads that the hook asks `prime` before the
  overwrite and refuses, that `verify --fast` still skips R1 (that half is
  unchanged and still true), and that the pair **stays** externally changed
  because nothing was written — so the row's own `From \ Event` semantics
  hold.
- **`SS-49` is left named.** See the paragraph under "What this change does
  NOT do".

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts (`:3938-3963`) are
recomputed by `python3 scripts/check-test-design.py --manifest
test/expected-fail.txt`, **never by hand**.

1. **`TC-PAIR-30` (`docs/v0-test-design.md:2966`) is retyped `char` →
   `contract`** and its case text replaced with the mandated chain:
   divergent state, hooks activated → `git commit` → the commit is
   **refused, exit 1**, the message names both recoveries, and
   `.selftracked/dump.sql` and `STATE.md` are **untouched and unstaged**.
   The row's `cites` cell keeps `T-21` and gains this amendment. The
   staging half is not decoration: the defect is the overwrite, and a test
   asserting only the exit code would go green against a hook that refused
   *after* `git add`.
2. **A new `TC-HOOKS` row for the message wording**, mirroring
   `TC-HOOKS-56` (`:2841`), which is the precedent for a wording contract
   that fails separately from an exit contract. It pins the topic and the
   phrases an operator needs: that the tracked dump changed, `load --force`
   with its discard, `selftracked dump` with "discards nothing", and that
   the hook **chose neither**. `TC-PAIR-30` keeps the exit and
   non-overwrite contract, so wording and refusal fail separately.
3. **A case in `internal/scaffold/hookscript_test.go`'s
   `TestGeneratedPreCommitBranches` (`:129-207`)**, driving the **generated
   bytes** under real `/bin/sh` in a genuinely divergent tree — built the
   way the reproduction below builds it: commit a dump, write through a
   verb so the database moves ahead, then `git checkout HEAD --
   .selftracked/dump.sql`. It asserts exit **1**, the message, and the
   tracked pair unchanged. This case cannot use the existing `stubScript`
   (`:22-50`) unmodified: the stub answers `verify`, `dump`, `state`,
   `gate`, `stale`, `config` and `epic` and falls through to `exit 0` for
   `prime` (`:48`), printing nothing — which is the **non-divergent**
   answer. The honest shapes are two, and the applier picks one (see the
   unpinned choices): teach the stub a `prime)` arm steered by an env var,
   or drive the case with the real binary against a real tracker. The
   `wantStderr []string` field (`:141`) already carries multiple required
   phrases, so no test-harness change is needed for the message.
4. **The crash-residue leg keeps committing — one more case.** Sidecar
   stale, tracked dump equal to the database's serialization: `prime`
   reports `false` (`internal/verb/prime.go:540-541`) and the commit must
   still succeed. Without this leg a check that refused on a bare sidecar
   mismatch would pass every other assertion here and block every commit
   after a crash.
5. **The non-divergent branches stay green and are not rewritten.** All
   eleven existing rows of `TestGeneratedPreCommitBranches` (`:144-182`)
   — binary-missing, skip, skip-marker-failure, rc=2, rc=130, RED, dump
   fails, state fails, git-add fails, green-and-staged, stale non-blocking
   — keep their exits and phrases. The rows that force a `dump`/`state`/
   `git add` failure now run *after* the new check, so the stub must answer
   `prime` non-divergently for them or they turn into divergence refusals
   and stop testing what they name.
6. **The new assertion is proved red against the pre-amendment bytes.**
   The precedent is explicit and was repeated at the last landing: the
   verifier ran HEAD's hook under `/bin/sh` and showed the case failing
   (`openspec/changes/the-gate-names-its-partition/proposal.md:698-709`).
   An assertion green against today's script is vacuous.
7. **The golden moves in lockstep, and it is regenerated, not hand-edited.**
   `internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit` is
   pinned byte-for-byte by `TestInitGolden`
   (`internal/scaffold/scaffold_test.go:29`, `goldenDir` `:19`), whose
   failure message names the route: "regenerate with `-update-golden` if
   intended" (`:55`, flag at `:17`). Run
   `go test ./internal/scaffold -update-golden`, then re-run the suite
   without it — the second run passing **is** the proof that the golden
   equals what `init` writes.
8. **This repository's installed hook is guarded by nothing and the applier
   edits it by hand.** The drift gate's pair table holds **three** rows and
   the hooks are not among them —
   `scripts/check-installed-copies.sh:33-35`, re-derived at drafting by
   running `./scripts/check-installed-copies.sh --list` (output in the
   evidence anchor); the script's own note says the scaffold installs 13
   files from templates and the gate guards `$table_rows` of them
   (`:89`, `:97-112`), and its green line reads "$count guarded pairs
   identical to their templates" (`:227`). So `make check-copies`
   (`Makefile:121-124`, in `gates` at `:160`) does **not** compare any hook
   copy. The one guarded hook pair is template↔golden, guarded by
   `TestInitGolden` and not by that gate. This is task **#199**'s standing
   exposure, restated here because nothing else will state it.
9. **§9's verbatim block is checked by no gate** — the same half (b) of
   **#199** the previous landing recorded
   (`openspec/changes/the-gate-names-its-partition/proposal.md:291-300`).
   The fence is edited by hand and reviewed by hand, and the applier
   `diff`s the four copies before signing.
10. **`make gates` exits 0 at the applying commit**, `check-copies`,
    `check-doc-links` and `check-test-design` included.

## What this change does NOT do

- **It does not change `dump`.** `dump` is the operator's
  local-DB-is-good move in §8.4's own recipe
  (`docs/v0-spec.md:2400-2402`) and in the skill's procedure
  (`.claude/skills/selftracked/SKILL.md`, step 1); a `dump` that refused in
  the divergent state would make that recovery unreachable, and the message
  this amendment adds would name a door it had just shut. Measured at
  drafting: `selftracked dump` in the divergent state runs, and `prime`
  then reports `false`. `dump` is therefore **exempt by design**, and the
  check lives in the hook. That §8.4 also lists `dump` among the sidecar
  writers (`:2422-2423`) is consistent with this: writing the sidecar is
  what completes the recovery.
- **It does not resolve `SS-49`** (`docs/v0-entity-state-reference.md:4087`
  — whether `state` runs or refuses while the tracked dump is externally
  changed). Re-derived from the code at drafting: `StateVerb`'s doc says
  it "opens the DB read-only, renders, and writes the one tracked file; no
  DB mutation, so it does not run the write pipeline"
  (`internal/verb/state_verb.go:18-21`), and `stateRun` goes through
  `Read(...)` (`:32-36`), never through the pipeline where
  `divergenceCore` is wired (`internal/verb/pipeline.go:164-165`) — so
  `state` runs in the divergent state and rewrites `STATE.md`, which is
  exactly the code answer `SS-49` already records. That settles what the
  code does; it does not settle what the spec should say, which is a
  sentence about `state`'s class in §8.4 and a separate route. After this
  amendment the hook never reaches `state` in that state anyway, so the
  silence stops being reachable through the hook — and stays reachable
  through a bare `selftracked state`. `SS-49` is left named, its text
  gaining only the note that the hook no longer arrives there.
- **It does not touch `verify` or its partition.** No rule's predicate,
  message, severity or partition membership moves; `internal/rules/`,
  `internal/verify/` and `internal/verb/` are untouched. The gate is not
  widened — the ruling behind the sibling amendment forbids that, and this
  change adds a check **beside** the gate, not inside it.
- **It does not close task #199.** This amendment lands its four copies
  identical by hand and by `TestInitGolden`; whether the drift-gate pair
  table gains the hooks, and whether §9's fence gains a gate, is #199's
  question and is untouched here. No sequencing between #185 and #199 is
  claimed in either direction: the files are disjoint
  (`scripts/check-installed-copies.sh` and CI here, the hook script and
  `internal/scaffold/` there).
- **It does not touch the rc triage, the skip branch, the binary-absent
  branch, `post-commit`, or the chaining recipe.** `post-commit`'s
  sidecar-vs-`HEAD` warning (`docs/v0-spec.md:2865-2871`) keeps its own
  subject — a bypassed pre-commit — and is unaffected.
- **It does not move the check above the skip branch, and that is not an
  open fork.** The check is drafted after the rc triage and before `dump`,
  so `SELFTRACKED_SKIP=1` — which takes the branch at
  `internal/scaffold/templates/hooks/pre-commit:4-8`, writes the R15 marker
  and `exit 0`s at `:7`, before the verify gate at `:9` and before the
  insertion point (`:14`/`:15`) — exits before the refusal ever runs. It
  exits before `dump`, `state` and `git add` too, so **no overwrite
  happens**: §8.4's invariant holds on that path by nothing running.
  Measured on the divergent throwaway tracker: `SELFTRACKED_SKIP=1` exits 0
  and leaves `.selftracked/dump.sql` byte-identical — same SHA-256 prefix
  before and after (evidence anchor). What the operator gets from a skip in
  the divergent state is a commit that does not carry a refreshed pair,
  which is what a skip means everywhere else. The alternative — hoisting
  the check above the skip branch so the refusal is unconditional — would
  cost the escape hatch itself: in the divergent state no commit would be
  possible at all until the operator reconciled, including a commit that
  touches nothing under `.selftracked/`; it would run `prime` on the one
  path whose whole point is to run nothing, adding the measured
  0.04–0.06 s to every skipped commit; and it would re-scope a branch the
  spec describes as bypassing "only selftracked's own gate"
  (`docs/v0-spec.md:2834-2835`). That alternative is **out of scope here**
  because the ruling that produced `the-gate-names-its-partition` already
  settled the hatch: its independent verifier signed off the demo as
  "SKIP bypass intact" (`selftracked show '#46' --json`, the task note),
  and the ruling itself reads "Do NOT widen the gate (+1.4s per commit or a
  new blocking class, measured)"
  (`openspec/changes/the-gate-names-its-partition/proposal.md:55-56`).
  Re-scoping `SELFTRACKED_SKIP` for unrelated commits is that widening, so
  it travels its own route and not this amendment.
- **It adds no CI step.** The sibling amendment's `tracker` job stands as
  it landed.
- **No schema change, no schema-version bump, no dump migrates, no new
  verb, no new flag, no `--json` document change.**

## Consequences accepted

- **A commit can now be refused for a reason unrelated to its content.**
  That is the change's purpose. The bound: the state in which it happens is
  already a stop-and-reconcile state for every write verb
  (`internal/verb/pipeline.go:414-419`) and for the operator's own loop, so
  the refusal makes the hook agree with every other door rather than
  inventing a new class of block. The exit is the reconcile, measured:
  `selftracked dump` → `prime` reports `false` → the same `git commit`
  exits 0.
- **One `prime --json` per commit.** Measured at drafting on a fresh clone
  of this repository's own tracker (1332 `INSERT` lines in the tracked
  dump): **0.04–0.06 s**, best-of-three each, against `verify --fast
  --quiet` at 0.01–0.02 s and full `verify` at 0.81–0.87 s on the same
  tracker. Set beside the **+1.4 s** per-commit price the
  `the-gate-names-its-partition` ruling refused to pay for widening the
  gate (`openspec/changes/the-gate-names-its-partition/proposal.md:55-56`),
  this is roughly one twenty-fifth of it. In the common case the work is a
  SHA-256 of the tracked dump plus a string compare
  (`internal/verb/prime.go:530-532`); the serialization pass at `:536` runs
  only when the sidecar already mismatches, which is the state the operator
  needs told about anyway. On a much larger tracker the figure grows with
  `prime`'s own output, not with the divergence check.
- **The message is long.** Measured on the two strings: the RED line is
  **193** runes, this refusal is **526**. It will wrap. Accepted
  deliberately, on §8.4's own reasoning: a divergence refusal must name
  **both** recoveries and the selecting test rather than one fix
  (`docs/v0-spec.md:2405-2408`), and the Go refusals it mirrors
  (`internal/verb/pipeline.go:335-349`) are the same length for the same
  reason. The phrase an operator needs first — that the tracked dump
  changed and the hook refused — stays leftmost.
- **A false refusal is possible where the sidecar is unreadable.**
  `divergenceReport` returns divergent when either the tracked dump or the
  sidecar cannot be read (`internal/verb/prime.go:523-528`), which is
  §8.4's stated safe default (`docs/v0-spec.md:2420-2422`). A fresh clone
  that has not yet run `load` therefore cannot commit through the hook
  until it does — which is the same instruction §8.4 already gives that
  clone.
- **A skipped commit is unchanged.** `SELFTRACKED_SKIP=1` exits before the
  new check, so a skipped commit in the divergent state commits what is
  staged and touches the pair not at all — the same as today.
- **`prime --json` may create `.selftracked/instance.salt` on its first
  run.** `primeRun` calls `instance.Digest(instanceDir)` once its read-only
  `Read(...)` closure has returned (`internal/verb/prime.go:163`), and
  `Digest` calls `ensureSalt(dir)` (`internal/instance/instance.go:67`,
  defined at `:122`), which creates the salt file when it is absent —
  "created on first use (§6.1's one read-verb exception; only prime calls
  this)" (`internal/instance/instance.go:53-54`). The hook is, for many
  workflows, the first regular caller of `prime`, so it becomes the
  first-time trigger of that one write. It is gitignored, 0600, idempotent,
  and no input to `dump_divergence`. The "read-only" framing used above is
  therefore scoped precisely: `prime` writes neither the database, nor the
  tracked dump, nor `STATE.md`, and the divergence report itself
  (`internal/verb/prime.go:520-544`) writes nothing at all.
- **A check-then-write window exists between the check and `dump`.**
  Another process could alter `.selftracked/dump.sql` between the
  `prime --json` on the hook's new line and the `selftracked dump` two
  lines later — a concurrent pull or checkout, a second hook invocation.
  Accepted, with the bound that it is the same check-then-write gap every
  write verb has carried since `divergenceCore` shipped
  (`internal/verb/pipeline.go:357-420`, wired into the write pipeline at
  `:164-165`), and that git hooks run sequentially in a single working
  tree.
- **Four copies of a message, three of them executable, one gated pair.**
  The new lines live in the spec fence, the template, the golden and this
  repository's installed hook; only template↔golden is compared by a test,
  and no gate compares the installed copy or the fence. This amendment
  exercises that exposure a second time rather than removing it — #199's
  subject.
- **Publication: nothing new is exposed.** The message names verbs and
  file paths already in the spec and in the generated hook; it prints no
  path outside the repository, no machine identity and no row content.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation.

1. **The exact refusal wording.** The ruling fixes the content — both
   recoveries in §8.4's words, plus "the hook chose neither". Recommended:
   the string in "What changes" §1, byte for byte. Alternative considered
   and declined: dropping the `prime` pointer to shorten it — it is §8.4's
   own witness of what the database holds (`docs/v0-spec.md:2412-2413`) and
   is the cheapest thing an operator can run next.
2. **Whether the message cites `§8.4` by number.** Recommended: **no**.
   No other hook message cites a spec section, and an adopter's checkout
   ships the hook without the spec.
3. **How the hookscript case gets a divergent tree** — a `prime)` arm in
   `stubScript` (`internal/scaffold/hookscript_test.go:22-50`) steered by
   an env var, versus a case driving the real binary against a real
   tracker. Recommended: **the stub arm**, plus the real-tracker chain as a
   CLI-level case behind `TC-PAIR-30`. The stub keeps
   `TestGeneratedPreCommitBranches` a pure branch test with no binary
   dependency (its doc says exactly that, `:14-19`); the real-binary chain
   is what proves `prime`'s key is the one the hook greps for, and it
   belongs where the other end-to-end tracker cases live.
4. **Whether the two new hook lines are one line or two.** Recommended:
   **two** as drafted — the `prime`-did-not-complete branch and the
   divergence branch are different classes with different messages, and
   folding them loses the rc-triage parity.
5. **Whether `SS-49`'s row is edited at all.** Recommended: **one clause**,
   noting the hook no longer reaches `state` in that state. A larger
   rewrite would resolve a silence this amendment did not ratify.
6. **Whether `TC-PAIR-29`** (`docs/v0-test-design.md:2965`, the `char` row
   pinning `state`'s divergent-state behaviour) **moves.** Recommended:
   **no**. It pins a bare `selftracked state`, which this change does not
   touch.

## Evidence anchor

Measured 2026-08-29 against a binary built from this working tree by
`make binaries`, at commit `a1fe202`. Every tracker command ran either in a throwaway
tracker created under `$TMPDIR` or in a **clone** of this repository under
that same directory; the directory was asserted before every write and
removed afterwards. **No command in this transcript wrote to this
repository's own `.selftracked/`**, and no git state-changing command ran
in this repository; task #185's row was read with the read-only `show`
verb.

Task #185, quoted from `selftracked show '#185' --json`:

    {"artifacts":[],"epic":"","note":"Recorded as tension T-21
    (docs/v0-entity-state-reference.md:3590) with no tracker row until now:
    past the rc triage the hook runs dump, state, git add unconditionally,
    and verify --fast skips R1, so in the externally-changed (pulled-dump)
    state the hook silently performs the local-DB-is-good move that section
    8.4 reserves for the operator, on a commit made for an unrelated
    reason. Distinct from #46's coverage fork. Found by #46's triage.",
    "parked":"","ref":"#185","status":"OPEN","title":"The pre-commit hook
    regenerates and stages the tracked pair with no divergence check
    (T-21)"}

The note's `:3590` is stale; the live `T-21` row is at
`docs/v0-entity-state-reference.md:4149`, re-derived at drafting.

Premise 1 — the divergent state is reachable and `prime` sees it. A
throwaway tracker: `git init`, `selftracked init`, `core.hooksPath` set,
commit A; `create --title "task X"`, commit B; `create --title "task Y"`
(the database moves to state C); then the simulated pull.

    $ selftracked prime --json | grep -o '"dump_divergence":[a-z]*'
    "dump_divergence":false
    $ git checkout HEAD -- .selftracked/dump.sql
    $ selftracked prime --json | grep -o '"dump_divergence":[a-z]*'
    "dump_divergence":true

That last string is the exact byte sequence the hook greps for — Go's
encoder emits compact JSON, so the key and value are contiguous.

Premise 2 — the SHIPPED hook overwrites the pulled dump and exits 0
(`T-21`, reproduced live):

    $ sh .selftracked/hooks/pre-commit
    wrote STATE.md
    selftracked: staged refreshed dump.sql + STATE.md
    exit=0
    $ selftracked prime --json | grep -o '"dump_divergence":[a-z]*'
    "dump_divergence":false
    $ git status --short .selftracked/dump.sql STATE.md
    M  .selftracked/dump.sql
    M  STATE.md

Premise 3 — the PROPOSED hook refuses, and the pair is untouched and
unstaged. The fixture was rebuilt to the divergent state; the two drafted
lines were inserted after line 14 of the installed hook's bytes; `sh -n`
clean.

    (before)  "dump_divergence":true
              dump.sql sha256[0:12]=bacee311db3a  STATE.md sha256[0:12]=b8108ad40ca2
              git status --short .selftracked/dump.sql STATE.md → " M STATE.md"
                (STATE.md was already modified by the create of task Y and
                 is NOT staged; dump.sql is clean)

    $ sh proposed-pre-commit
    selftracked: the tracked dump changed under this database (a pull or a
    checkout) — refusing to overwrite it; this hook chose neither recovery
    and the choice is yours: if the tracked dump is the good side run
    'selftracked load --force' (it replaces the local database, discarding
    every unsynced local write), if the local database is the good side run
    'selftracked dump' (it discards nothing), then 'selftracked verify' and
    the 'selftracked state' its R1 may name, then commit; 'selftracked
    prime' says what this database holds
    exit=1

    (after)   "dump_divergence":true
              dump.sql sha256[0:12]=bacee311db3a  STATE.md sha256[0:12]=b8108ad40ca2
              git status --short .selftracked/dump.sql STATE.md → " M STATE.md"

Premise 4 — a real `git commit` of an unrelated file is refused, and the
reconcile is the exit:

    $ echo hi > unrelated.txt && git add unrelated.txt
    $ git commit -m 'an unrelated commit'
    selftracked: the tracked dump changed under this database …
    git commit exit=1
    $ git log --oneline -1
    6cf4376 B: task X                       (no commit was made)

    $ SELFTRACKED_SKIP=1 sh .selftracked/hooks/pre-commit
    exit=0
    dump.sql sha256[0:12]=bacee311db3a       (unchanged — the skip path
                                              performs no overwrite)

    $ selftracked dump
    $ selftracked prime --json | grep -o '"dump_divergence":[a-z]*'
    "dump_divergence":false
    $ git commit -m 'an unrelated commit, after reconcile'
    verify: advisory R15 (run 'selftracked verify' for detail)
    wrote STATE.md
    selftracked: staged refreshed dump.sql + STATE.md
    git commit exit=0
    $ git log --oneline -1
    bc15e7c an unrelated commit, after reconcile

Premise 5 — the crash-residue leg still commits (sidecar stale, tracked
dump equal to the database's serialization):

    $ printf '%s\n' 000…000 > .selftracked/dump.hash    (64 zeros)
    $ selftracked prime --json | grep -o '"dump_divergence":[a-z]*'
    "dump_divergence":false
    $ git commit -m 'commit with a stale sidecar (crash residue)'
    selftracked: staged refreshed dump.sql + STATE.md
    git commit exit=0

Timings, best of three each, on a fresh clone of this repository loaded
with `selftracked load` (1332 `INSERT` lines in the tracked dump):

    prime --json          0.04 · 0.06 · 0.05 s
    verify --fast --quiet 0.01 · 0.02 · 0.02 s
    verify (full)         0.87 · 0.81 · 0.86 s

On the two-task throwaway tracker `prime --json` measured 0.01 s in all
three runs.

Message lengths, measured on the two strings: the RED line **193** runes,
the new refusal **526** runes.

The three executable hook copies are byte-identical at drafting, and this
checkout has no `.git/hooks/pre-commit` — activation is `core.hooksPath`:

    $ diff .selftracked/hooks/pre-commit internal/scaffold/templates/hooks/pre-commit
    $ diff internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit \
           internal/scaffold/templates/hooks/pre-commit
    (both silent)
    $ git config core.hooksPath
    .selftracked/hooks
    $ ls .git/hooks | grep -c '^pre-commit$'
    0

The drift gate does NOT guard any hook copy — its table, read from the
script's own `--list`:

    $ ./scripts/check-installed-copies.sh --list
    PROMPT.md internal/scaffold/templates/PROMPT.md
    .claude/skills/selftracked/SKILL.md internal/scaffold/templates/claude_skill.md
    .claude/rules/selftracked.md internal/scaffold/templates/claude_rule.md

Test-design counts at drafting, from the gate itself — the baseline the
riders move:

    $ python3 scripts/check-test-design.py --manifest test/expected-fail.txt
    OK: 1765 cases, 28 prefixes
    …  TC-HOOKS: 56 … TC-PAIR: 56 …
    by class: char=177, contract=1543, regression=45
    manifest OK: 0 id(s) in test/expected-fail.txt …
    exit=0

Arithmetic the applier must **not** hand-write into §13 (the script
recomputes it; stated here only so a wrong recount is visible): retyping
`TC-PAIR-30` moves `char` 177 → 176 and `contract` 1543 → 1544 with the
total unchanged; one new `TC-HOOKS` row then makes `TC-HOOKS` 56 → 57,
`contract` 1544 → 1545 and the total 1765 → 1766.

Code and documents read this pass:
`internal/scaffold/templates/hooks/pre-commit` (whole file);
`internal/scaffold/hookscript_test.go` (whole file);
`internal/scaffold/scaffold_test.go` (`updateGolden` `:17`, `goldenDir`
`:19`, `TestInitGolden` `:29`, the regenerate hint `:55`);
`internal/verb/prime.go` (`:54`, `fillDivergence` `:500-513`,
`divergenceReport` `:515-544`, the human-mode line `:621-622`);
`internal/verb/pipeline.go` (`:164-165`, `:328-349`, `divergenceCore`
`:351-420`); `internal/verb/state_verb.go` (whole file);
`scripts/check-installed-copies.sh` (`:25-64`, `:85-112`, `:227`);
`Makefile` (`:115-160`); `docs/v0-spec.md` §7 (`:2160-2200`), §8.4
(`:2370-2460`), §9's hook block (`:2820-2874`), the `gate` catalog row
(`:2046`), the sibling amendment's history entry (`:536-556`);
`docs/v0-test-design.md` (`:2810-2841`, `:2960-2972`, `:3938-3976`);
`docs/v0-entity-state-reference.md` (`:3756-3760`, `:4047-4092`, `:4140-4149`);
`openspec/changes/the-gate-names-its-partition/proposal.md` (whole file);
`.claude/skills/selftracked/SKILL.md` (step 1).

## Verification

1. `go test ./internal/... ./test/...` — green, the new
   `TestGeneratedPreCommitBranches` cases included.
2. The new hookscript case run against the **pre-amendment** hook bytes and
   shown failing, before it is shown passing against the new ones
   (obligation 6).
3. `go test ./internal/scaffold -update-golden`, then the suite again
   without the flag — `TestInitGolden` green is the proof the golden equals
   what `init` writes.
4. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, §13's counts recomputed by it and never by hand.
5. `make gates` — exit 0, `check-copies`, `check-doc-links` and
   `check-test-design` included.
6. The four copies `diff`ed pairwise, and §9's fence compared against the
   template by hand, before signing (nothing gates either).
7. The live chain re-run on a throwaway tracker by the independent
   verifier: divergent state → `git commit` refused, exit 1, pair untouched
   and unstaged → `selftracked dump` → the same commit succeeds.

## Application addendum (2026-08-29)

Proposal `5d1aec5`; applying commit `d2b1f63` — 7 files, 223 insertions, 15
deletions (`git show --stat d2b1f63`). Bookkeeping `8418c33` (#185 DONE).
`selftracked show '#185' --json` at closing: `"status":"DONE"`, note
recording proposal `5d1aec5`, applied `d2b1f63`, spec 3.114, test-design rev
59, entity-ref rev 38, T-21 resolved, SS-49 open, critic round's A-1
(`instance.salt` on first `prime`) and B-1 (check-then-write window)
recorded, independently verified including a live divergent-tree refusal,
`make gates` exit 0.

**Landed shape, confirmed against HEAD:** the generated pre-commit
(`internal/scaffold/templates/hooks/pre-commit:15-18`) inserts, between the
rc-triage and `selftracked dump`, `divergence=$(selftracked prime --json)`
with its own "did not complete" rc-triage arm, then on
`printf '%s' "$divergence" | grep -q '"dump_divergence":true'` prints the
refusal and exits 1. The four copies — template
(`internal/scaffold/templates/hooks/pre-commit`), golden
(`internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit`), this
repository's installed hook (`.selftracked/hooks/pre-commit`), and §9's
fenced block (`docs/v0-spec.md:2999-3001`) — are byte-identical: all four
`sha256sum` to
`031982d35de0e40906582200fb0e26b85a6cde9b855fa6293a5bd27d5466f347`,
recomputed now.

**The implementer's disclosed unpinned-choice outcomes, each verified:**

1. **Refusal wording landed byte-for-byte as drafted.**
   `internal/scaffold/templates/hooks/pre-commit:17`: "the tracked dump
   changed under this database (a pull or a checkout) — refusing to
   overwrite it; this hook chose neither recovery and the choice is yours:
   if the tracked dump is the good side run 'selftracked load --force' (it
   replaces the local database, discarding every unsynced local write), if
   the local database is the good side run 'selftracked dump' (it discards
   nothing), then 'selftracked verify' and the 'selftracked state' its R1
   may name, then commit; 'selftracked prime' says what this database
   holds" — same in all four copies.
2. **No §8.4 citation in the message.** The message names both recoveries
   in their own operational terms (`load --force`'s discard, `dump`'s "it
   discards nothing") but cites no section number; §8.4 is named only in
   the spec's own history entry (`docs/v0-spec.md:1099`), not in the
   hook's stdout.
3. **The stub `prime)` arm steered by `STUB_DIVERGENT`/`STUB_PRIME_RC`,
   real-tracker chain kept as `TC-PAIR-30`'s cli row.**
   `internal/scaffold/hookscript_test.go:32-43` (verified via `git show
   d2b1f63`): the stub's default answer is non-divergent
   (`{"ref":"","dump_divergence":false,"totals":{}}`) so every
   pre-existing branch row keeps testing what it named; `STUB_PRIME_RC`
   selects the did-not-complete class, `STUB_DIVERGENT=1` the divergent
   answer. `docs/v0-test-design.md:3066` confirms `TC-PAIR-30` is typed
   `contract`/`cli` and runs the real `selftracked` binary against a
   throwaway tracker, not the stub.
4. **Two lines.** `internal/scaffold/templates/hooks/pre-commit:15-18` adds
   exactly the `divergence=` assignment line and the `if …grep -q…` block
   (4 physical lines forming 2 logical statements: the `prime --json`
   call-and-triage, and the divergence check-and-refusal), matching the
   diff's `+4` for this file (`git show d2b1f63 -- …/pre-commit`).
5. **`SS-49` gains one clause and stays open; its stale "invokes it there
   unconditionally" made past tense.**
   `docs/v0-entity-state-reference.md:4133`: "the generated pre-commit used
   to invoke it there unconditionally (this reference §7.8) … Since spec
   rev 3.114 (`the-hook-refuses-to-overwrite-a-pulled-dump`) the generated
   pre-commit refuses before it reaches `state`, so this silence is no
   longer reachable through the hook; it stays reachable through a bare
   `selftracked state`, which is what this entry asks about, and the entry
   stays **open**."
6. **`TC-PAIR-29` untouched** — confirmed by `git show d2b1f63 --
   docs/v0-test-design.md`: the diff touches only the rev-59 history
   paragraph (`:914-930`), `TC-HOOKS-57` (added, `:2941`) and `TC-PAIR-30`
   (retyped, `:3066`); no hunk names `TC-PAIR-29`.

**Test-design and entity-reference landings, confirmed:**
`docs/v0-test-design.md:914-930` (Revision 59 paragraph) states `TC-PAIR-30`
moves `char` → `contract` and `TC-HOOKS-57` is added beside it, owning the
message-wording assertions the exit/non-overwrite contract does not;
`docs/v0-test-design.md:2941` is `TC-HOOKS-57`'s row (unit, hooks activated,
asserts the refusal names both recoveries and chooses neither);
`docs/v0-test-design.md:3066` is `TC-PAIR-30`'s row (contract/cli, asserts
exit 1, both recoveries named, and the pair "untouched (byte-identical) and
unstaged"). `docs/v0-entity-state-reference.md:645-662` (Revision 38
paragraph) states `SS-49` "stays open and gains one clause only: the hook no
longer reaches `state` in the divergent state" and draws the line between
what `SS-49` asks (bare `selftracked state`) and what this amendment
ratified (the hook path only); `docs/v0-entity-state-reference.md:3806` is
the pair table's divergence row, updated to the refusal chain;
`docs/v0-entity-state-reference.md:4195` is `T-21`'s row, marked
**Resolved**.

**Red proof (implementer's report):** the two new
`TestGeneratedPreCommitBranches` rows ("divergent pair refuses the commit
(T-21)", "prime did not complete (T-21)") and
`TestPreCommitDivergenceLeavesThePairAlone` were run by the implementer
against HEAD's pre-amendment template bytes (no `prime --json` call, no
divergence branch) and reported failing: the stub's `prime)` arm was
unreached, `divergence` was never set, so the hook fell straight through to
`dump`/`state`/`git add`, exiting 0 and printing "staged refreshed
dump.sql + STATE.md" where exit 1 and the refusal text were asserted.
Recorded as the implementer's report; not independently re-executed against
pre-amendment code by this addendum's author.

**Evidence, re-run now:**

1. `make gates` — exit 0, all packages including `internal/scaffold`
   passing (8.325s), `check-installed-copies: 3 guarded pairs identical to
   their templates` (PROMPT.md, the skill file, the rule file — no hook
   copy among the three guarded rows; task #199 stands as the recorded
   coverage residue for that gap).
2. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — `OK: 1775 cases, 28 prefixes`, `TC-HOOKS: 57`, `TC-PAIR: 56`.
3. This addendum's author ran the throwaway-tracker demo independently: a
   divergent state (`prime --json` reporting `"dump_divergence":true`) made
   `git commit` exit 1 with the refusal text on stderr, left
   `.selftracked/dump.sql` and `STATE.md` byte-identical to their
   pre-commit contents, and left the git index holding only the unrelated
   staged file — no `dump.sql` or `STATE.md` entry. Running
   `selftracked dump` (then `state`) after the refusal cleared the
   divergence, and the same `git commit` then exited 0. A crash-residue
   leg (stale sidecar hash, non-divergent `prime` answer) still committed
   successfully, matching `TestPreCommitDivergenceLeavesThePairAlone`'s
   second sub-test.
4. The installed hook (`.selftracked/hooks/pre-commit`, sha256 above) ran
   live on this repository's own commits `4872880`, `d2b1f63` and `8418c33`
   — all three non-divergent at commit time, all three passed the
   `prime --json` check and committed successfully, confirmed by
   `git log --oneline` showing all three landed with no gap or amendment
   marking a refusal.
