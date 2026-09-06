# Change: `git mv` needs a tracked file, so `--with-files` checks for one first

Target: `docs/v0-spec.md` §6.2's `paths` row (`docs/v0-spec.md:1489`), whose
first sentence states the `--with-files` transport condition as "when in a
git repo" and nothing else, and §12's T6 worked example
(`docs/v0-spec.md:2751-2752`), which names the same transport without the
condition. `internal/verb/dict.go`'s `moveFiles`
(`internal/verb/dict.go:495-524`): one added conjunct on the branch at
`:509` and one new helper beside `inGitRepo` (`:526-529`). Revision bump:
the next free number at application time (3.89 is current at drafting,
`docs/v0-spec.md:13`; the history's last entry ends "(rev 3.89) → this
revision." at `:575`).

Riders at application time: `docs/v0-entity-state-reference.md` (rev 20 at
drafting, `:3`), whose two statements of the same claim are
`:2012-2027` (§6.1.1's `paths move` paragraph beneath the
artifact-state table, which says
the move is "conditioned on `--with-files` **and on nothing else**") and
`:2167-2173` (the `E-PATH` card's own paragraph); and
`docs/v0-test-design.md` (rev 33 at drafting, `:3`), whose `E-PATH` block
carries `TC-PATH-27` (`:1786`) and `TC-PATH-28` (`:1787`) for the two
transports and no case at all for a root inside a git repository with
nothing tracked under it. §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand** — "Counts are computed by
`scripts/check-test-design.py` … Never recount by hand; re-run the script"
(`docs/v0-test-design.md:3453-3456`).

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity, no new refusal code and no `--json` document change. **No
`verify` rule moves partition and no rule's predicate, message or severity
changes**; `internal/verify/` and `internal/rules/` are untouched. The
call's exit codes are unchanged in every arm that exits today: the plain
rename exits 0, the `git mv` failure stays `{"code":"git"}` at exit 1, and
the two `moveFiles` refusals that precede the transport (`not-found`,
`exists`, `internal/verb/dict.go:496-505`) keep their precedence.

Status: **accepted** · owner ruling on task **#38** ("`paths move
--with-files` cannot see untracked files and says the directory is empty",
raised 2026-07-25), user-signed 2026-08-13 and recorded verbatim in the
task's `status_note` (`.selftracked/dump.sql:406`) · review tier FULL (plan
§5, D-EP7 — mandatory for anything touching the spec) · **not yet applied**;
the application addendum at the end is reserved and is filled at landing.

The ruling, quoted as the ground of everything below, read from the tracked
dump as text:

> "Premise re-verified 2026-08-12 and worse than filed: --with-files fails
> on any root with zero tracked files - every fresh-init repo before the
> first commit, and permanently for gitignored roots (git mv sees only the
> index); one tracked file suffices and untracked siblings ride along.
> Owner ruling 2026-08-13: amendment - the transport is git mv when in a git
> repo AND the root holds at least one tracked file (git ls-files precheck,
> none exists today), else plain rename; with nothing tracked there is
> nothing to stage, so no-red-window is unchanged. Precondition check, not
> fallback-on-error (masking real git failures). The dict-only stderr advice
> that names a re-run moveSource refuses is a separate small item."

Every line citation in this document is a **drafting-time** one, true
against commit `dcf5957`; the landing will move some of them, and the landed
locations belong in the application addendum at the end.

## Why

### The transport condition is one condition short, and the shortfall is not rare

`moveFiles` decides the transport on `inGitRepo(ctx)` alone
(`internal/verb/dict.go:509`), and `inGitRepo` asks git one question —
`git rev-parse --is-inside-work-tree` (`:526-529`). Inside a repository the
call therefore always goes to `git mv` (`:514`), and a `git mv` that fails
becomes `refuse("git", "git mv failed: %s", …)` (`:516`), git's own text
carried through.

But `git mv` reads the **index**, not the working tree. A directory full of
real files that the index has never heard of is, to `git mv`, empty — and it
says so in exactly those words. Measured (full transcripts in the evidence
anchor):

    $ selftracked paths move research2 docs/elsewhere --with-files --json
    {"error":{"code":"git","message":"git mv failed: fatal: source directory
     is empty, source=docs/research, destination=docs/elsewhere"}}
    exit=1

The directory held a file. The message is not merely a refusal, it is a
false statement about the operator's disk, and the flag that produced it is
the flag whose entire purpose is to keep the files and the dictionary row
together.

The state that produces it is not exotic. Two shapes reach it, and the
second never leaves it:

- **Every repository before its first `git add`.** A tracker initialised in
  a fresh `git init` tree has zero tracked paths anywhere, so **every**
  class is in this state until someone stages something. Measured above.
- **Every gitignored root, permanently.** `git ls-files -- <root>` over an
  ignored directory returns nothing no matter how many commits the
  repository has, because nothing under it can enter the index while the
  ignore rule holds. Measured: a repository with a commit, a `.gitignore`
  naming `ignored/`, and a real file at `ignored/a.md` — `git ls-files --
  ignored` prints nothing, and `paths move ig moved --with-files` fails with
  the same "source directory is empty". For such a class `--with-files` is
  not transiently broken; it is unusable for the lifetime of the ignore
  rule. This repository's own conventions put real working material under
  ignored roots, which is why the class exists at all.

### One tracked file is enough, which is why the precondition is cheap

The ruling's other half was measured too: a root holding one tracked file
and one untracked sibling moves **whole** under `git mv`, the tracked file
staged as a rename and the untracked one carried along on disk:

    $ selftracked paths move d2 e --with-files --json
    {"action":"move","from":"d","to":"e","token":"d2","with_files":true}
    exit=0
    $ ls e
    tracked.md   untracked.md
    $ git status --porcelain
    R  d/tracked.md -> e/tracked.md
    ?? e/untracked.md

So the precondition is a **presence** test, not a completeness test: at
least one path under the root in the index. That is one `git ls-files`, and
it is the exact question `git mv` is about to ask itself.

### "No red window either way" survives, and the ruling says why

§6.2's sentence ends "— no red window either way"
(`docs/v0-spec.md:1489`). The ruling settles what happens to that promise
under the new arm, in its own words: "with nothing tracked there is nothing
to stage, so no-red-window is unchanged." The red window §6.2 and the
reference mean is R2 on a root that does not exist and R3 on artifacts of a
non-ephemeral class that no longer resolve
(`docs/v0-entity-state-reference.md:2018-2021`). A plain rename moves the
files to the new root in the same transaction that re-roots the row, so R2
and R3 are green the moment the call returns — whether or not git ever knew
about the files. What the untracked arm does not do is **stage**, and there
is nothing there to stage.

Today's behaviour, by contrast, breaks the promise outright: the call does
not degrade to a rename, it exits 1 with the row's update rolled back
(`moveFiles` is called inside the write callback, `internal/verb/dict.go:440`)
and the operator left where they started, told their directory is empty.

### A precondition, not a rescue

The ruling is explicit that this is "Precondition check, not
fallback-on-error (masking real git failures)", and the distinction is the
whole safety of the change. A `try git mv, on error rename` shape would
convert **every** `git mv` failure into a silent success: a locked index, an
unreadable object store, a permission fault, a repository mid-rebase. Each
of those is a real fault the operator must see, and each would arrive as a
green exit and a moved directory with git none the wiser.

So the check runs **before** the call and answers one question only —
is there anything under this root for `git mv` to move? — and a `git mv`
that fails **after** that question answered yes stays `{"code":"git"}` at
exit 1, unchanged.

## What changes

### 1. §6.2 — the `paths` row states both conditions

The row's first sentence (`docs/v0-spec.md:1489`) reads today:

> `--with-files` performs the move via `git mv` when in a git repo (renames
> AND stages), else plain rename — no red window either way.

Proposed replacement, in the same cell and in the same position, the rest of
the cell untouched:

> `--with-files` performs the move via `git mv` when in a git repo **and the
> root holds at least one tracked file** (renames AND stages), else plain
> rename — no red window either way (amendment
> `git-mv-needs-a-tracked-file`). `git mv` reads the **index**, so a root
> whose files are all untracked is one it refuses as "empty" while the
> directory holds real work — the state of every class before the
> repository's first `git add` and the permanent state of every gitignored
> root. One tracked path under the root is enough: `git mv` then moves the
> whole directory and the untracked siblings ride along. The tracked-file
> half is a **precondition**, tested with `git ls-files` before the call and
> never a fallback after a failed one: a `git mv` that fails with tracked
> files present is still a refusal (`git`, exit 1), because downgrading a
> real git failure to a rename would hide a locked index or an unreadable
> object store behind a green exit. The promise holds on the new arm for the
> reason it holds on the non-git one — with nothing tracked there is nothing
> to stage, and the files reach the new root in the same transaction that
> re-roots the row, so R2 and R3 never go red.

### 2. §12 — the T6 worked example names the condition it relies on

`docs/v0-spec.md:2751-2752` reads:

> **T6 — the feared refactor.** `paths move research docs/notes
> --with-files` → `git mv` + one dictionary row, atomically verified. Zero
> references change because references were never paths.

Proposed: one clause after "`git mv`", nothing else in the paragraph
touched — "→ `git mv` (the class's files are tracked, which is what puts the
move on that transport; an untracked or gitignored root plain-renames
instead) + one dictionary row …". The example is a narrative of a
repository with a history, so it is on the `git mv` arm; saying **why** is
what stops a reader deriving the unconditional rule from the example after
§6.2 stopped stating it.

### 3. The revision-history entry

`docs/v0-spec.md:575` currently ends the history with "(rev 3.89) → this
revision."; the new entry is inserted in that place and the closing line
moves to the next free number. Proposed shape, matching the entry above it
(`:559-575`):

> (rev 3.89) → `git mv` needs a tracked file, so `--with-files` checks for
> one first: the transport condition was "in a git repo" alone, and `git mv`
> reads the index, so `paths move --with-files` failed with git's own
> "source directory is empty" on every root holding no tracked path — every
> class before a repository's first `git add`, and permanently every
> gitignored root — while the directory held real files. §6.2 now states two
> conditions: `git mv` when in a git repo **and** the root holds at least one
> tracked file, else the plain rename, the second half checked with `git
> ls-files` **before** the call so that a `git mv` failing on a genuinely
> tracked root stays a `git` refusal instead of being silently downgraded to
> a rename. "No red window either way" is unchanged: with nothing tracked
> there is nothing to stage, and the files still land in the same
> transaction that re-roots the row. §12's T6 example names the condition it
> stands on. No `verify` rule moves, no schema change, no new verb, no new
> flag, no new refusal code, no `--json` document changes
> (`git-mv-needs-a-tracked-file`, §6.2, §12; owner ruling **user-signed
> 2026-08-13** on task **#38**)
> (rev 3.90) → this revision.

### 4. `internal/verb/dict.go` — one conjunct and one helper

The branch at `internal/verb/dict.go:509` becomes:

    if inGitRepo(ctx) && hasTrackedFiles(ctx, oldRoot) {

and the helper lands beside `inGitRepo` (`:526-529`), in that shape:

    // hasTrackedFiles reports whether the index holds at least one path
    // under root — the second half of the `--with-files` transport
    // condition (§6.2, amendment `git-mv-needs-a-tracked-file`). `git mv`
    // reads the INDEX, so a root with nothing tracked under it is one git
    // mv refuses as "source directory is empty" while the directory holds
    // real files: every class before the first `git add`, and permanently
    // every gitignored root. Any error answers false — a check that cannot
    // run must not report success, and the plain rename is the transport
    // that always works. `--` for the same reason `git mv` carries one: the
    // root comes from the dictionary, which a loaded dump supplies, and a
    // repository-supplied value must reach git as data (adr:0001).
    func hasTrackedFiles(ctx context.Context, root string) bool {
        out, err := exec.CommandContext(ctx, "git", "ls-files", "--", root).Output() //nolint:gosec
        return err == nil && len(bytes.TrimSpace(out)) > 0
    }

Five properties are normative; the first three were measured (evidence
anchor), the last two are design statements about placement:

1. **The predicate is non-empty output, not the exit code.** `git ls-files
   -- <untracked dir>` exits **0** and prints nothing; only the emptiness
   distinguishes it from a tracked root.
2. **Any error is false.** Outside a work tree `git ls-files` exits 128, and
   `git` may be absent from `PATH` entirely. Both answer "not proven
   tracked", and the plain rename is the transport that needs neither git
   nor an index. `scripts/check-pins.sh:33` states the house rule this
   follows: "a gate that cannot run must not report success".
3. **The `--` is load-bearing and is a new ADR-0001 class-1 site.** The root
   is a dictionary value a loaded dump can supply, and `pathroot.Bound`
   admits a leading dash. Measured: `git ls-files -- -force` prints
   `-force/a.md` and exits 0, while `git ls-files -force` dies at exit 129
   with an unknown-switch usage error (git parses the dash-form as options).
   The existing `git mv` site
   (`internal/verb/dict.go:514`) has the same defense and `TC-PATH-39`
   (`docs/v0-test-design.md:1798`) asserts it; this call needs its own.
4. **The check runs after the two existing refusals, not before them.**
   `moveFiles`' `not-found` (`:496-498`) and `exists` (`:503-505`) arms keep
   their precedence: a source that does not exist and a destination that
   does are refusals whatever the index says.
5. **`inGitRepo` is kept as the first conjunct.** A single `ls-files` would
   subsume it, since it fails outside a work tree — but the two conditions
   are two different facts and the code reads as the specification states
   it. `inGitRepo` has exactly one caller (`:509`), so nothing else moves.

The applier adds the `bytes` import to `internal/verb/dict.go` if it is not
already there, and re-runs `make gates`; `cyclop`'s ceiling of 10 has bitten
this file before (`openspec/changes/paths-set-does-not-create-the-root/proposal.md:552-557`),
so the complexity of `moveFiles` after the added conjunct is a measured
result, not an assumption.

### 5. `docs/v0-entity-state-reference.md` — the same claim in its two homes

The reference states the claim twice and both statements become false on
landing.

- `:2012-2027`, §6.1.1's `paths move` paragraph beneath the artifact-state
  table: "The **filesystem move is conditioned on `--with-files`** and on
  nothing else — with the flag, the move goes via `git mv` inside a git
  repository (renaming **and** staging) or a plain rename otherwise". The "and on
  nothing else" is about **whether** files move, and stays true; the clause
  after it is about **which transport** and does not. Proposed: keep the
  first half verbatim, and make the second read that the transport is `git
  mv` inside a git repository **whose index holds at least one path under
  the root** (renaming and staging) and a plain rename otherwise, with the
  "no red window either way" clause kept and its ground stated — nothing
  tracked is nothing to stage.
- The same paragraph's ADR-0001 sentence (`:2024-2027`) names the `git mv`
  call as one of the two class-1 sites. Proposed: it names the **precheck**
  beside it — `git ls-files -- <root>`, the same dictionary-supplied roots,
  the same `--` boundary. The §11 register row that enumerates the two
  in-scope classes (`:3590`) names the same call site and takes the same
  addition.
- `:2167-2173`, the `E-PATH` card's paragraph, carries the claim a second
  time in the card's own voice ("performs it via `git mv` when in a git
  repository (renaming **and** staging), else a plain rename"). It takes the
  same correction, in that paragraph's wording.

No card, state, invariant or `SS-n`/`T-n` entry opens, closes or moves; the
document's revision note records the landing.

### 6. `docs/v0-test-design.md` — six rows added, one row's case corrected

§1's rule governs the shape: "A case is one row of one table. Ranges never
appear: one row, one case" (`docs/v0-test-design.md:464-465`). So
`TC-PATH-27` and `TC-PATH-28` are **not** split into two-armed rows; the
untracked states get rows of their own, and `TC-PATH-27`'s case gains the
word its expectation has always silently assumed.

**Corrected.** `TC-PATH-27` (`:1786`) reads "class with artifacts, inside a
git repository → `paths move CLASS NEWROOT --with-files` → files renamed via
`git mv` and staged". Proposed: "class with **tracked** artifacts, inside a
git repository → …", the rest unchanged. This is a clarification of a case
that already passes (`internal/cli/testdata/paths-move.txtar:28-36` commits
`docs/library/note.md` before the git-transport step, so the fixture already
sits on the tracked arm), not a reclassification: the row stays `contract`.

**Added**, all `contract`. The `TC-PATH-NN` ids below are the next free ones
**at drafting** (the maximum is `TC-PATH-50`,
`docs/v0-test-design.md:1809`); the regression row is left as
`TC-REG-<next>` on purpose, because **`TC-REG-33` was already claimed while
this was being drafted** by another amendment landing in the same window
(the maximum is `TC-REG-32` at commit `dcf5957`, and `TC-REG-33` was present
in the working tree hours later). The applier therefore re-derives **every**
id at application time — for the `TC-PATH` rows too — rather than trusting
the numbers printed here, and lets `scripts/check-test-design.py` recount:

| id | vehicle | case |
|---|---|---|
| `TC-PATH-51` | unit | root inside a git repository holding one tracked file and one untracked sibling → `moveFiles` → `git mv` transport: both files at the destination, the tracked one staged as a rename (`R  <old>/… -> <new>/…`), the untracked one carried along and still untracked |
| `TC-PATH-52` | cli | git repository with **no** tracked path (fresh `git init`, nothing added), root holding a real file → `paths move CLASS NEWROOT --with-files` → **exit 0**, plain rename, the file at the new root, the row re-rooted, `verify` green, and the index unchanged — the exact call that fails today with `{"code":"git"}` and "source directory is empty" |
| `TC-PATH-53` | cli | gitignored root inside a repository **with** commits → the same call → exit 0, plain rename, `verify` green: the permanent case, which no number of commits ever moves onto the `git mv` arm |
| `TC-PATH-54` | unit | root holding a tracked file, `git mv` made to fail after a truthful precheck (the index locked) → the refusal is **`{"code":"git"}`** at exit 1 carrying git's own message, and the dictionary row is still at the old root — the precondition is not a rescue |
| `TC-PATH-55` | unit | tracked root spelled `-force` → the precheck runs `git ls-files -- <root>` and reports it tracked, and the control running the same argument without the `--` is refused by git (ADR-0001 class 1, the sibling of `TC-PATH-39`'s assertion about `git mv`) |
| `TC-REG-<next>` | cli | `#38` — the regression row: `--with-files` inside a git repository with nothing tracked under the root no longer refuses `git` with "source directory is empty"; it plain-renames at exit 0, files and row together, and a `git mv` that fails on a genuinely tracked root still refuses `git` |

The table above gives the `id`, `vehicle` and `case` cells only; the
applier fills the `target` and `cites` cells per §1's column contract
(`docs/v0-test-design.md:469-476`) — `spec:§6.2` at the applied revision on
every row, `adr:0001` on the argv row, and `#38` on the regression row — and takes
the next free ids at application time, letting `scripts/check-test-design.py`
recount §13.

The regression row joins §10 by the precedent §10 already carries for two tasks of
exactly this shape: "**Two more join it from outside the population** … #43
and #22, both raised 2026-07-25 and adjudicated together by two owner
rulings user-signed 2026-08-13" (`docs/v0-test-design.md:3322-3327`). #38
was raised 2026-07-25 and adjudicated by an owner ruling user-signed
2026-08-13, and §10's derivation is "one case per adjudicated defect task,
none omitted" (`:3299-3300`) — so §10's paragraph naming the joiners gains
#38 with the row, or the derivation stops being readable from the section
that states it.

**Rows that must stay green and are NOT rewritten:** `TC-PATH-28` (the
outside-a-repository plain rename) is the negative control that the precheck
did not disturb the arm it was not about; `TC-PATH-29` (no flag, files stay,
R2/R3 red); `TC-PATH-30` and `TC-PATH-39` (the option-shaped root under the
`git mv` transport — this amendment adds a second class-1 site and changes
neither the first one's argv nor its assertions); `TC-PATH-24` (a deleted
root → R2 red).

### 7. The tests

`internal/verb` is the home for the unit rows: `moveFiles` is package-level
and `gitRepo(t)` (`internal/verb/import_test.go:32-40`) already builds a
scratch repository and `t.Chdir`s into it, which is what `moveFiles` needs —
it resolves both roots relative to the process working directory, the
repository root being where a verb runs (`internal/verb/artifacts.go:435-437`,
"a verb runs with the repository root as its working directory"). Proposed:
a new `internal/verb/dict_transport_test.go` carrying one table over the
transport condition —

1. git repo, one tracked file under the root (plus an untracked sibling) →
   `git mv`, proved by `git status --porcelain` showing the staged rename;
2. git repo, only untracked files under the root → **plain rename**, `nil`
   error, files at the destination, `git status` showing no staged rename;
3. git repo with commits, gitignored root → plain rename, `nil` error;
4. **no** git repository → plain rename, `nil` error (the arm that already
   worked, asserted so the change is provably scoped);
5. tracked file present and `git mv` forced to fail → the error is a
   refusal whose JSON code is `git`, and nothing moved.

`seedTrackedDir` (`internal/verb/git_argv_test.go:170-180`) is the existing
helper for row 1's setup and is reused rather than copied. Row 5's failure
is forced by creating `.git/index.lock` before the call — measured: `git mv
-- d e` then dies at exit 128 with "Unable to create … index.lock: File
exists", and removing the lock lets the same command exit 0, so the trigger
is provably the lock and not the move. Row 5's assertion is on the refusal's
**code**, not on git's message, which carries an absolute path.

`TC-PATH-55`'s argv row belongs in `internal/verb/git_argv_test.go` beside
`TestMoveFilesTerminatesOptionsBeforeTheRoots` (`:37`), which is that file's
declared subject — "Each test carries a CONTROL that runs the same git
command WITHOUT the defense and requires it to misbehave" (`:26-29`) — and
the control here is `git ls-files -force`, measured at exit 129.

**The e2e suite does cover `paths move`** (`grep`ped: five txtar files under
`test/e2e/testdata` name the verb, plus `internal/cli/testdata/paths-move.txtar`),
so `TC-PATH-52` lands as an e2e fixture on the naming pattern its eleven
`TC-PATH` siblings in that directory already use
(`TC-PATH-15-paths-move-refuses-the-bare-dot-root.txtar` among them) —
`test/e2e/testdata/TC-PATH-52-paths-move-with-files-plain-renames-an-untracked-root.txtar`.
It builds its own repository in-script (`exec git init`), which is §16's stated shape for
git fixtures — "git fixtures generated in-script (real objects …)",
`docs/v0-spec.md:2857`. `TC-PATH-53` is the same fixture's second half or
its own file, at the applier's discretion (unpinned choice 6).

`internal/cli/testdata/paths-move.txtar` is **unchanged and must stay
green**: read at drafting, its plain-rename step (`:17`) runs before
`git init` and its git-transport step (`:33`) runs after
`git add docs/library/note.md` and a commit (`:31-32`), so both of its
`--with-files` calls stay on the arm they are on today. The applier
re-runs it rather than trusting this paragraph.

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts are recomputed by
`scripts/check-test-design.py`, never by hand.

1. **`TC-PATH-52` is proved red against the pre-amendment binary.** The
   assertion that earns this amendment is a call that exits **1** today and
   must exit **0** after. The applier runs the new fixture against the
   pre-amendment `moveFiles` and records the failure, rather than asserting
   that it would fail — the precedent for demanding this empirically is
   `openspec/changes/rc-triage-verify-did-not-complete/proposal.md:51`,
   whose applied note records an assertion that "would have been green
   against the old script — vacuous".
2. **`TC-PATH-54` is proved to be a real refusal, not a coincidence.** The
   test must show the same call succeeding once the induced failure is
   removed; otherwise it proves only that something went wrong, not that a
   genuine `git mv` failure survives the precheck.
3. **`TC-PATH-55`'s control must misbehave.** The `--`-less `git ls-files`
   must be shown to fail, on the standing rule of the file it lands in: a
   test that passes without a control proves only that git accepted the
   argv.
4. **Row 4 of the unit table is not decoration.** The no-repository arm is
   the one this change must not touch, and a table without it cannot tell a
   correctly-scoped fix from one that routed everything to `os.Rename`.
5. **`make gates` exits 0 at the applying commit.** Measured at drafting on
   the pinned toolchain (`go.mod:5`, `toolchain go1.26.6`): `go tool
   govulncheck ./...` reports "No vulnerabilities found" at exit 0, so the
   `vuln` prerequisite that blocked a recent landing
   (`openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md:855-861`)
   is green again and exit 0 is a live post-condition rather than a hope.
6. **The riders' own gate.** `python3 scripts/check-test-design.py
   --manifest test/expected-fail.txt` exits 0 with recomputed counts, and
   the counts quoted in §13 are the script's.
7. **Existing rows that must stay green** are enumerated in "What changes"
   §6 and re-run, `internal/cli/testdata/paths-move.txtar` among them.

## What this change does NOT do

- **It does not catch and fall back.** A `git mv` that fails after a
  truthful precheck stays `{"code":"git"}` at exit 1 with git's message. The
  ruling forbids the other shape by name, and `TC-PATH-54` is what makes the
  prohibition testable.
- **It does not add a flag, a refusal code, or a `--json` field.** No
  `--no-git`, no `--force`, no transport override; the document `pathsMove`
  prints (`internal/verb/dict.go:456-461`) is byte-identical.
- **It does not warn when the plain-rename arm is taken inside a
  repository.** The non-git arm has always been silent and stays silent; see
  fork 1.
- **It does not change `os.Rename`'s error class.** A rename that fails
  still surfaces as `fmt.Errorf("paths move: %w", err)`
  (`internal/verb/dict.go:520-522`), not as a new refusal code. Whether the
  plain-rename arm should get a refusal class of its own is a question the
  ruling does not raise, and the smallest change consistent with it is to
  leave the class where it is.
- **It does not touch `moveSource`** (`internal/verb/dict.go:478-491`) or
  its refusals, and it does not touch **the dict-only stderr advice that
  names a re-run `moveSource` refuses** — the ruling's own last sentence
  carves that out as "a separate small item", and this amendment leaves it
  where the ruling put it.
- **It does not touch `paths set`, `import`, or the `--with-files`-less
  arm.** The files-stayed note (`internal/verb/dict.go:452-454`) and the red
  window it announces are unchanged.
- **It does not touch R2 or R3** — predicate, message, severity and
  partition all stay as they are.
- **It does not bound git's echoed stderr.** `refuse("git", "git mv failed:
  %s", …)` passes git's text through, which can contain absolute filesystem
  paths (observed while forcing the index-lock failure). That is today's
  behaviour on a path this amendment narrows rather than widens; see fork 3.
- **It does not move the transport decision out of the write
  transaction.** `moveFiles` runs inside `Write`'s callback
  (`internal/verb/dict.go:425-448`) and the precheck runs where `moveFiles`
  runs; see fork 2.
- **It does not legislate submodules, symlinked roots or sparse
  checkouts.** A root that is a submodule appears in the index as a gitlink
  and therefore takes the `git mv` arm exactly as it does today; a sparse
  checkout's excluded paths are in the index and likewise unchanged. The
  amendment moves only roots the index does not mention at all.
- **No schema change, no schema-version bump, no dump migrates, no new
  verb.**

## Consequences accepted

- **One more `git` subprocess per `--with-files` call, inside the write
  transaction.** The precheck runs where `git mv` already runs
  (`internal/verb/dict.go:440`), so the SQLite write lock is held across two
  git invocations instead of one. The added one is `git ls-files` over a
  single pathspec — the cheapest read git offers — and the alternative
  (hoisting it out of the callback) would separate the check from the
  transport it guards. Declared, not hidden; fork 2 is where the owner can
  overturn it.
- **A repository where `rev-parse` succeeds but `ls-files` fails takes the
  plain rename.** That is the "any error is false" rule doing what it is for.
  For a genuinely tracked root the consequence is that the files move without
  being staged — R2 and R3 stay green (the files are at the new root), so no
  *verify* window opens; what is lost is the staging convenience, and the
  operator's next `git status` shows the unstaged delete and the untracked
  arrival. The window between the two git calls is the only way to reach it.
- **The check is a snapshot.** A path staged between the precheck and the
  call is harmless (`git mv` still works); a path unstaged in that window
  turns the call into today's `git` refusal. Both are the correct answers
  for the state the call actually met. The reverse direction exists too:
  when the precheck finds no tracked file and takes the plain-rename arm,
  a concurrent `git add` under the root between the precheck and
  `os.Rename` leaves git's index holding a staged entry for a path that no
  longer exists once the rename completes. The tracker itself stays
  consistent — its row and files still agree — the divergence shows only
  in git's index, and it is not detected by R2 or R3. Accepted here as the
  same snapshot class, for the same single-writer-CLI reason.
- **A previously-failing call now succeeds, which is a behaviour change a
  harness can notice.** Anything asserting exit 1 with `"code":"git"` for a
  `--with-files` move on an untracked root changes with this landing.
  Measured: every `--with-files` occurrence in
  `internal/cli/testdata` and `test/e2e/testdata` was read and none asserts
  a `git` refusal; the suite's only `"code":"git"` expectations belong to
  `stale` (`internal/cli/testdata/stale-git-exit-class.txtar:19`, `:24`,
  `:36`).
- **The gitignored-root class becomes usable, and its move is invisible to
  git by construction.** That is the point: a class git was never going to
  see is one only `os.Rename` can move.
- **A second ADR-0001 class-1 site to maintain.** Every future edit to the
  precheck's argv is subject to the same `--` discipline as `git mv`'s, and
  `TC-PATH-55` is the assertion that notices if it is dropped.
- **Publication: nothing new is exposed.** The precheck prints nothing; its
  output is consumed as a boolean and never reaches stdout, stderr or the
  events trail.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one. Each
carries this proposal's recommendation.

1. **Whether the plain-rename arm announces itself inside a repository.**
   Recommended: **silent**, matching the non-git arm's
   existing behaviour and adding no output contract. The operator who expected a
   staged rename and got a plain one learns it from `git status`. This is
   also fork 1 below, because it is the one operator-visible judgment in the
   change.
2. **The helper's name and placement.** Recommended: `hasTrackedFiles`,
   immediately after `inGitRepo` (`internal/verb/dict.go:526-529`), the two
   halves of one condition sitting together.
3. **The git invocation.** Recommended: `git ls-files -- <root>` with a
   non-empty-output predicate. The alternative, `--error-unmatch`, answers
   with an exit code but on a *pathspec* rather than a directory prefix and
   makes "no match" indistinguishable from "not a repository" — the
   distinction this amendment's error handling rests on.
4. **Keeping `inGitRepo` as the first conjunct.** Recommended: **keep it**.
   One `ls-files` would subsume both facts, and the code would then state
   one condition where the specification states two.
5. **How `TC-PATH-54` forces the `git mv` failure.** Recommended:
   `.git/index.lock`, measured deterministic and requiring no permission
   manipulation. The alternative — an unwritable destination parent — works
   only where the test does not run as root and is skipped on some CI
   images.
6. **Whether `TC-PATH-53` (the gitignored root) is its own e2e fixture or a
   second scenario in `TC-PATH-52`'s.** Recommended: **its own file**, since
   §1's one-row-one-case rule is about the design document and the fixtures
   are easier to read one contract at a time; either satisfies the row.
7. **Whether the §12 T6 clause is added at all.** Recommended: **yes** — the
   example is the only other place in the spec that shows this transport,
   and an example that survives the amendment unamended is where the
   repealed rule goes on living.

## Forks for the owner

Three questions this ruling does not decide. Each is stated with the
conservative branch this proposal takes, so the landing is safe either way
and the owner can overturn any of them cheaply before the code lands.

1. **Should the plain-rename arm say so, inside a repository?** An operator
   who typed `--with-files` in a git repository may reasonably expect the
   files to arrive staged. After this change they sometimes will not, and
   nothing tells them. The conservative branch — taken here — is **silence**:
   it adds no output contract, matches the arm that has always been silent,
   and keeps `--json`'s stdout untouched. The alternative is a one-line
   stderr note in the shape `paths set`'s missing-root warning already has
   (`internal/verb/dict.go:285`, `:407`), which would cost a message, its
   test rows, and a decision about whether it fires under `--json`. Not
   taken because the ruling does not ask for it and because the note would
   fire on the *normal* state of a fresh repository, where it is noise.
2. **Should the transport decision run inside the write transaction?** It
   does today (`moveFiles` at `internal/verb/dict.go:440`, inside `Write`'s
   callback), and the precheck therefore adds a second git subprocess to the
   write-lock window. The neighbouring amendment
   `paths-set-does-not-create-the-root` deliberately moved a filesystem call
   **out** of a transaction callback for exactly this reason
   (`openspec/changes/paths-set-does-not-create-the-root/proposal.md:170-176`).
   The conservative branch — taken here — is to **leave the placement
   unchanged**: hoisting `moveFiles` out of the callback would break the
   atomicity of the row update and the file move, which is a larger design
   change than #38 asks for and one this ruling does not mandate.
3. **Should the `git` refusal bound the text it echoes?** `refuse("git",
   "git mv failed: %s", …)` carries git's stderr verbatim, which was
   observed to contain an absolute filesystem path when the failure was an
   index lock. §5.9's bounded-echo rule governs repository-supplied values
   at refusal doors, and git's own diagnostics are a third category the rule
   does not name. The conservative branch — taken here — is **no change**:
   the message is today's, on a path this amendment makes strictly rarer,
   and clipping a diagnostic the operator needs in full is its own defect.
   If the owner reads §5.9 as covering it, that is a separate small item
   beside the one the ruling already carved out.

## Evidence anchor

Measured 2026-08-29 against commit `dcf5957`, and every document citation in
this proposal was re-derived from that commit's blobs (`git show
dcf5957:<path>`) rather than from the working tree, which other work was
changing concurrently. Every
command against **this** repository was read-only; the transcripts below ran
in throwaway trackers in scratch directories created under the system
temporary directory by `mktemp -d` and removed afterwards, and no command in
this transcript touched this repository's own `.selftracked/`. Scratch paths
are written `$T` throughout. The binary was built from this working tree
with `go build ./cmd/selftracked`. Re-checked after drafting: every file
cited above is **byte-identical between `dcf5957` and the two commits that
landed while this was written** (`git diff --stat dcf5957 <head> -- <files>`
empty), and `.selftracked/dump.sql`'s line 406 — the only cited line in a
file that did change — is identical too, so every citation here reads the
same at either anchor.

**The defect, reproduced (fresh `git init`, nothing committed):**

    $ cd $T
    $ selftracked init --json
    {"forced":false,"hooks":"…","initialized":".selftracked"}     [exit 0]
    $ mkdir -p docs/research && printf 'note\n' > docs/research/note.md
    $ selftracked paths set research2 docs/research --json
    {"action":"set","root":"docs/research","token":"research2"}   [exit 0]
    $ git init -q . && git config user.email … && git config user.name …
    $ git ls-files
    (no output)
    $ selftracked paths move research2 docs/elsewhere --with-files --json
    {"error":{"code":"git","message":"git mv failed: fatal: source directory
     is empty, source=docs/research, destination=docs/elsewhere"}}  [exit 1]

**The permanent case (a repository with a commit, a gitignored root):**

    $ printf 'ignored/\n' > .gitignore
    $ mkdir -p ignored && printf 'x\n' > ignored/a.md
    $ git add .gitignore && git commit -qm c
    $ git ls-files -- ignored | wc -l
    0
    $ selftracked paths set ig ignored --json
    {"action":"set","root":"ignored","token":"ig"}                 [exit 0]
    $ selftracked paths move ig moved --with-files --json
    {"error":{"code":"git","message":"git mv failed: fatal: source directory
     is empty, source=ignored, destination=moved"}}                [exit 1]

**One tracked file is enough, and the untracked sibling rides along:**

    $ mkdir -p d && printf 'a\n' > d/tracked.md && printf 'b\n' > d/untracked.md
    $ git add d/tracked.md && git commit -qm c
    $ selftracked paths set d2 d --json
    {"action":"set","root":"d","token":"d2"}                       [exit 0]
    $ selftracked paths move d2 e --with-files --json
    {"action":"move","from":"d","to":"e","token":"d2","with_files":true}
                                                                   [exit 0]
    $ ls e
    tracked.md   untracked.md
    $ git status --porcelain
    R  d/tracked.md -> e/tracked.md
    ?? e/untracked.md

**The precheck's own behaviour, measured on all four states:**

    $ git ls-files -- -force            # tracked, option-shaped root
    -force/a.md                                                    [exit 0]
    $ git ls-files -force               # CONTROL, no terminator
    error: unknown switch `r'                                    [exit 129]
    $ git ls-files -- un                # a real directory, nothing tracked
    (no output)                                                    [exit 0]
    $ git ls-files -- .                 # outside any work tree
    fatal: not a git repository (or any of the parent directories): .git
                                                                 [exit 128]

The third line is why the predicate is **non-empty output** and not the exit
code, and the fourth is why any error answers false.

**A `git mv` failure that must survive the precheck (`TC-PATH-54`'s
trigger):**

    $ : > .git/index.lock
    $ git mv -- d e
    fatal: Unable to create '$T/.git/index.lock': File exists.
    …                                                            [exit 128]
    $ rm -f .git/index.lock && git mv -- d e                       [exit 0]

**The pinned toolchain's vulnerability status, for obligation 5:**

    $ grep -n toolchain go.mod    → go.mod:5: toolchain go1.26.6
    $ go version                  → go1.26.6
    $ go tool govulncheck ./...
    No vulnerabilities found.                                      [exit 0]

**Files read this pass, in full or at the cited ranges:**
`internal/verb/dict.go` (`:96-107` `dictToken`, `:132-137` the flag,
`:415-464` `pathsMove`, `:466-491` `moveSource`, `:493-529` `moveFiles` and
`inGitRepo`); `internal/verb/artifacts.go` (`:430-442` `rootedAtRepo` and
the working-directory invariant); `internal/verb/git_argv_test.go` (whole
file, 180 lines); `internal/verb/import_test.go` (`:28-52`, `gitRepo` and
`runGit`); `internal/cli/testdata/paths-move.txtar` (whole file, 36 lines);
`test/e2e/testdata/TC-PATH-15-paths-move-refuses-the-bare-dot-root.txtar`
(whole file); `docs/v0-spec.md` (`:13`, `:565-575`, `:1489`, `:2751-2752`,
`:2857`); `docs/v0-test-design.md` (`:3`, `:460-529` §1's rules, `:1780-1809`
the `E-PATH` rows, `:3299-3327` §10's derivation, `:3362-3364`
`TC-REG-30`–`TC-REG-32`, `:3451-3480` §13);
`docs/v0-entity-state-reference.md` (`:3`, `:2008-2030`, `:2165-2180`,
`:3590`); `scripts/check-pins.sh` (`:31-35`); `.selftracked/dump.sql`
(`:406`, task #38's row, read as text);
`openspec/changes/paths-set-does-not-create-the-root/proposal.md` and
`openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md` (whole
files, as format and precedent).

## Verification

The commands whose exit 0 closes the story, in order:

1. `go test ./internal/verb/ -run 'TestMoveFiles|TestPathsMoveTransport'` —
   exit 0, the transport table's five rows and both argv assertions.
2. The same test run against the **pre-amendment** `moveFiles` — exit
   **non-zero** on the untracked-root row, proving `TC-PATH-52`'s assertion
   discriminates rather than passing vacuously (obligation 1).
3. `go test ./internal/cli/ -run 'TestScripts/paths-move'` — exit 0, the
   existing fixture unchanged and still green on both of its transports.
4. `make test-e2e` — exit 0, including the new `TC-PATH-52` (and
   `TC-PATH-53`) fixture.
5. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed counts quoted in §13 (obligation 6).
6. `make gates` — exit 0.
7. A throwaway transcript reproducing the evidence anchor's first block
   against the **applied** binary: the same `paths move … --with-files` call
   that returns `{"code":"git"}` at exit 1 today returns the move document at
   exit 0, with the file at the new root and `verify` green — recorded in the
   application addendum.

Tracker evidence a fresh-context reviewer will look for: task **#38** moved
to its terminal status with a `status_note` naming this amendment and the
applying commit; a worklog row whose `gate` field carries the exit-0 results
of 1, 3, 4, 5 and 6 above and whose `review` field records the fresh-context
re-run; and the spec's revision line (`docs/v0-spec.md:13`) reading one
revision higher than 3.89 with the matching history entry.

## Application addendum (2026-08-29)

Proposal `4a6677e`; applying commit `eeac6c9` — seven files, 450 insertions,
25 deletions, two new (`git show --stat eeac6c9`). Citations below are the
**landed** ones, re-derived from the committed files.

1. **`hasTrackedFiles` and the `moveFiles` conjunct landed as specified**
   (`internal/verb/dict.go:519,536,554-559`): the branch reads
   `if inGitRepo(ctx) && hasTrackedFiles(ctx, oldRoot) {` (`:519`),
   `inGitRepo` is unmoved (`:536`), and `hasTrackedFiles` runs
   `git ls-files -- <root>` and answers on non-empty output, any error
   reading false (`:554-559`). No deviation from the proposal's shape.
2. **Three tests landed by name.** `TestPathsMoveTransport`
   (`internal/verb/dict_transport_test.go:43-78`) is the five-row transport
   table — tracked root (`git mv`), untracked-only, gitignored-with-commits,
   no repository, and a locked-index root that must still refuse `git` —
   each row asserting the move happened and, on the git arm, that the
   rename staged. `TestHasTrackedFilesReadsTheIndexAndNotTheDisk`
   (`internal/verb/dict_transport_test.go:224-254`) pins non-empty-output
   over exit-code and any-error-is-false, including the outside-a-work-tree
   case. `TestHasTrackedFilesTerminatesOptionsBeforeTheRoot`
   (`internal/verb/git_argv_test.go:67-84`) is the TC-PATH-55 argv row,
   beside `TestMoveFilesTerminatesOptionsBeforeTheRoots` as recommended:
   `-force` reaches `git ls-files` as a path via `--`, and the control
   without the terminator is refused by git.
3. **`docs/v0-spec.md` 3.94 → 3.95**, status line (`:13`) and history entry
   (`:676-692`). The `paths` row (`:1661`) states the two-conjunct
   condition and the precondition-not-fallback distinction verbatim as
   drafted. §12's T6 example (`:2939-2943`) gained the clause naming why the
   class is on the `git mv` arm.
4. **`docs/v0-entity-state-reference.md` rev 23 → 24** (`:3`): §6.1.1's
   `paths move` paragraph and ADR-0001 sentence (`:2044-2053`), the
   `E-PATH` card's own paragraph (`:2214-2221`), and the §11 register row
   (`:3641`, the precheck named beside `git mv` as the same class-1 site) —
   all inline text-flow edits, no revision-history paragraph, per the
   precedent this proposal cited from the sibling amendment's landing.
5. **`docs/v0-test-design.md` rev 38 → 39** (rev 33 at drafting; concurrent
   waves landed rows in between, and every id below is re-derived at
   application time, not the drafting-time numbers). `TC-PATH-27` gained "tracked" (`:1804`). New rows
   `TC-PATH-51`..`TC-PATH-55` (`:1828-1832`), `TC-REG-36` (`:3405`), all
   `spec:§6.2` rev 3.95. §10's joiner paragraph (`:3363-3373`) names `#38`
   as the seventh task filed outside the two audits — the sentence that
   makes §13's "seven filed outside" true. §13: **1703 cases** — `contract`
   1489, `char` 178, `regression` 36, `TC-PATH` 55, no `pending` row.
6. **The TC-PATH-52 txtar holds both halves**
   (`internal/cli/testdata/TC-PATH-52-paths-move-with-files-plain-renames-an-untracked-root.txtar`),
   choice 6's alternative to a second file: fresh-repository root moved,
   then the same repository gains a commit and a gitignored root moved,
   both exit 0, `verify` green, index checked empty across both.

**Judgement calls, disclosed:** ids re-derived from the live document, not
drafting numbers; `TC-PATH-53` folded into the `TC-PATH-52` fixture rather
than split out (choice 6's optional branch); the §10 stale "seven filed
outside" claim repaired to actually list `#38`; two unanticipated lint
fixes — `stringsseq`, `unparam` — applied against the new test code.

**Residue**, already in "Consequences accepted": two git subprocesses per
write transaction; a repository where `rev-parse` succeeds but `ls-files`
fails takes the plain rename untracked/unstaged; the precheck-to-call
window is a snapshot, both directions; `git`'s echoed stderr stays
unbounded (pre-existing).
**Verification status.** Red before / green after in a scratch copy
(`TestPathsMoveTransport` failed against pre-amendment `moveFiles` on the
untracked- and gitignored-root rows, per obligation 1); independently
verified; `make gates` exit 0. Behaviour check (e) — the `-force` root —
is exercised at the unit level (`TestHasTrackedFilesTerminatesOptionsBeforeTheRoot`),
not through `paths set`, which refuses a bare `-force` positional earlier.
Task **#38** moved to DONE via bookkeeping commit `5df9888` ("#38 DONE —
git-mv-needs-a-tracked-file landed end to end (eeac6c9, independently
verified)").
