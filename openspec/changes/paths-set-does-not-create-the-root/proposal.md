# Change: `paths set` does not create the root, and says so

Target: `docs/v0-spec.md` §5.2's `path_dictionary` commentary
(`docs/v0-spec.md:797-804`, the block that states the creation for the
**seed** and nowhere else) and §6.2's `paths` row
(`docs/v0-spec.md:1358`), which states every other thing `set` does and is
silent on this one. `internal/verb/dict.go`'s `pathsSet`
(`internal/verb/dict.go:229-279`): one added warning, no change to the
statement it guards. Riders at application time:
`docs/v0-test-design.md`'s `E-PATH` block — `TC-PATH-35`
(`docs/v0-test-design.md:1696`) flips `char` → `contract` and the §4.3
`TC-PATH` preamble (heading `docs/v0-test-design.md:1632`, the paragraph
`docs/v0-test-design.md:1648-1658`) loses the open-question clause it
carries; `docs/v0-entity-state-reference.md`'s
`SS-16` (`docs/v0-entity-state-reference.md:3555`), which stays live on
this question alone and **closes** here, plus the two places its third
question is restated in prose (`:2069-2071` and `:2086-2090`); the
generated agent contract (`internal/scaffold/templates/PROMPT.md:232-235`,
with `PROMPT.md` and `internal/scaffold/testdata/golden/PROMPT.md`
regenerated with it).

**No schema change, no schema-version bump, no edit to
`internal/schema/ddl.sql` or to the spec's §5 DDL block** — §5.2's target
is the prose commentary beneath the table, not the table. **No change to
R2**: not its predicate, not its message, not its non-`--fast` partition,
and no ephemeral exemption. The call keeps **exit 0** and writes the row it
writes today. Revision bump: the next free number at application time (3.84
is current at drafting, `docs/v0-spec.md:13`).

Status: **accepted** · one **joint** owner ruling on two tasks, user-signed
2026-08-13 and recorded verbatim in each task's `status_note` — **#171**
(the fork itself: no creation, plus the stderr warning) and **#37** (the
refuse arm of the same fork, which the ruling does not take) · raised
2026-08-11 as task #171 by the residue register's item 13 (epic
`hardening`, story S9) and 2026-07-25 as task #37 · **not yet applied**;
this proposal is the artifact the ruling names · review tier FULL (plan §5,
D-EP7 — mandatory for anything touching the spec).

Every line citation in the body is a **drafting-time** one, true against
commit `e01a1a0`.

## Why

`SS-16` bundled three questions in one breath. Two were answered by
`paths-set-is-the-upsert` (spec rev 3.73, task #118). The third —
**whether `paths set` creates the root directory the way `init` does** —
was left open, and it is the only reason `SS-16` is still live
(`docs/v0-entity-state-reference.md:3555`).

Today the answer is "no", by silence: `pathsSet` calls no `MkdirAll`
anywhere (`internal/verb/dict.go:229-279` — the function reads the
dictionary for an overlap, writes one upsert, and prints), so registering a
class at a directory that does not exist exits 0 with nothing on stderr,
and the next `verify` reports R2 (`internal/verify/rules_fs.go:189-193`).
No document says whether that red is the contract or a defect, which is
what #171 was filed to decide and what #37 (filed as a defect, "the mistake
surfaces later as RED R2") assumed it was.

**Measured 2026-08-13** against a binary built from this working tree, in a
throwaway tracker in a scratch directory outside this repository (no
command touched this repository's own `.selftracked/`). Full transcript in
"Evidence anchor" below; the four load-bearing facts:

1. `paths set notes docs/notes` with `docs/notes` absent → stdout
   `notes -> docs/notes`, **stderr empty**, exit 0, row written. The
   operator is told nothing.
2. `verify` afterwards → `FAIL R2: path root "docs/notes" (notes) does not
   exist`, exit 1. The red arrives at an unrelated later moment.
3. `verify --fast` in the same state → `0 violation(s)`, exit 0. R2 is not
   in the fast partition (`docs/v0-spec.md:1482`), so the pre-commit gate
   was **never** blocked by this — #37's original "bricks the gate" claim
   was corrected in its own note before the ruling, and the correction
   holds under measurement.
4. `init`'s five seeded roots each contain a tracked `README.md`
   (`docs/research/README.md`, `docs/decisions/README.md`,
   `work/README.md`, `work/runs/README.md`, `work/reports/README.md`), and
   `git add -A` on an empty directory stages **nothing**.

Fact 4 is why the creation arm is factually broken as a fix, and it is the
ruling's stated ground: a `MkdirAll` in `pathsSet` would make the tracker
green **on the machine that ran the verb only**. The directory is not a
tracked object; a clone or a fresh checkout would arrive without it and go
red at exactly the same R2 line, so the "fix" moves the failure from the
author's terminal to everyone else's. `init`'s roots survive a clone
because `init` writes a file into each of them, and a verb that created
silent empty directories would be manufacturing that difference invisibly.

Fact 3 (with facts 1 and 2) is why the refuse arm is not taken either.
Refusing a `paths set` whose root is absent would repeal a window the
specification sanctions on purpose: `paths move` **without** `--with-files`
re-roots the row and leaves the files, which is a documented red window
(`docs/v0-spec.md:1358`; `docs/v0-entity-state-reference.md:2082-2086`).
Worse, it would lock the repair route the project ratified three weeks ago:
re-setting is the **only** way to fix a mistyped `--note` or a wrongly
`--ephemeral` row, the dictionary having no delete
(`paths-set-is-the-upsert`; `internal/schema/ddl.sql:255-256`, the
`path_dictionary_no_delete` trigger). A refusal keyed on the filesystem
would make a row
whose root was mistyped **unrepairable** until the operator first created a
directory named after the typo.

What is left is the status quo, and the status quo's one real defect is
that it is **silent**. The overlap case in the same function already
answers this shape: an ownership ambiguity is warned, not refused, the row
is written, the exit stays 0 (`internal/verb/dict.go:336-364`, §5.2). The
missing root is the same kind of fact — the write is lawful, the operator
needs to know something the write did not decide — and the mechanism to
say so is already present, tested and precedented in this exact function.

## What changes

### §5.2 — the creation is the seed's, and the row's red is stated

The commentary block beneath `path_dictionary` (`docs/v0-spec.md:797-804`)
already says "init CREATES every root so a fresh repo verifies green" and
then says additional classes are added by the adopter via `paths set`,
leaving the reader to infer whether that clause carries the creation with
it. Proposed wording, appended to that block after the "Additional
classes/scopes … added by the adopter via `paths set`" sentence:

> `paths set` does **not** create the root directory (amendment
> `paths-set-does-not-create-the-root`): it registers the row, warns on
> STDERR when the root does not exist, and exits 0 with the row written.
> The creation above is the **seed's** alone, and `init` writes a tracked
> README into each seeded root — which is what carries those roots through
> a clone. A directory created by a verb and left empty is tracked by
> nothing, so creating one here would make the instance green on the
> machine that ran the verb and red on every other. Until the adopter
> creates the root and puts a tracked file in it, R2 reports the row: that
> red is the stated contract, not a defect.

### §6.2 — the `paths` row states the warning beside the other one

The row already states the overlap warning in five words ("`set` warns on
overlapping roots of the same class only"). Proposed wording, immediately
after that sentence:

> `set` also warns — same stream, same exit 0, row written — when the ROOT
> **does not exist** on disk, resolved against the repository root, the
> base R2 uses; `set` never creates it (amendment
> `paths-set-does-not-create-the-root`), so R2 reports the row until the
> directory exists.

The existing "`set` warns on overlapping roots of the same class only"
keeps its `only`: it scopes the *overlap* warning to same-class roots and
says nothing about how many warnings `set` has. Both sentences are in the
same cell so a reader meets them together.

### The warning's contract, modelled on the overlap warning

The ruling names the overlap warning as the byte-for-byte model on three
axes — mechanism, stream, json-mode. Each is stated here against the code
it is copied from, so an implementer needs no inference.

**Mechanism.** `overlapWarning` computes a string inside the write's
callback and stores it in a `warned` variable captured by the closure
(`internal/verb/dict.go:241-250`); after `Write` returns, and **only if it
returned no error**, `pathsSet` emits it (`:274-276`) and then calls
`reportPathsSet` (`:278`). The new warning follows the same three beats:
computed into its own captured variable, emitted only after a successful
write, emitted before the verb's own report. A refused or failed write
therefore prints **no** warning of either kind, which is already true of
the overlap warning and is the property that keeps the warnings from
describing a row that does not exist. One beat diverges by contract: the
`os.Stat` runs **after** `Write` has committed, never inside the closure —
the overlap warning's value comes from queries the transaction is making
anyway, whereas a filesystem call placed in the callback would hold the
SQLite write lock for as long as the stat takes, which a slow or
unavailable symlinked target can stretch without bound, and the warning is
contracted to fire only after a successful write in any case.

**Stream and form.** `fmt.Fprintln(e.Stderr, …)` — one line, one trailing
newline, on STDERR (`internal/verb/dict.go:275`). Not a refusal, no error
envelope, exit unchanged at 0.

**JSON mode.** Nothing changes. The overlap warning is emitted before
`reportPathsSet` branches on `e.JSON`, so it rides STDERR identically in
both modes — the behaviour `reportPathsSet`'s own comment states as the
rule ("the overlap warning stays on STDERR under `--json` as it is under
text: stdout carries the one document (§6.1, task #108)",
`internal/verb/dict.go:281-284`) and which `paths move`'s files-stayed note
follows too (`:403-406`). Measured both ways below. STDOUT's JSON document
gains **no** field.

**The predicate.** The root exists iff `os.Stat` on it returns no error,
resolved through `rootedAtRepo` (`internal/verb/artifacts.go:432-442`) —
the helper that joins the value against the repository root, the tracker
directory's parent, which is exactly how `r2` computes its base
(`internal/verify/rules_fs.go:161`). Using the same base is not a detail:
a warning computed against the process working directory would disagree
with R2 in every invocation from a subdirectory, and a warning that
disagrees with the rule it announces is worse than none.

Two consequences of copying R2's predicate rather than inventing one:

- A **regular file** at the root path does not warn, because `os.Stat`
  succeeds and R2 does not report it either. Tightening that is a change to
  R2's predicate and is not in this amendment.
- An **ephemeral** row warns like any other. R2 has no ephemeral exemption
  — `r2` selects every dictionary row (`internal/verify/rules_fs.go:162`)
  while `r3` filters `p.ephemeral = 0` (`:212`) — so an ephemeral root that
  does not exist is R2-red today, and a warning that stayed quiet there
  would announce less than the rule it points at.

**The message.** Proposed shape, structurally the overlap warning's
(`warning: ` · token · ` root ` · `%q` · predicate · parenthetical):

    warning: notes root "docs/notes" does not exist (R2 reports it until it does)

with the token rendered by `dictToken` (`internal/verb/dict.go:102-107`),
the row's own `CLASS[@SCOPE]` spelling — the same one `r2`'s `classScope`
prints (`internal/verify/rules_fs.go:563-569`) and the same one the `paths`
event carries as its entity. See "Choices this ruling does not pin" for why
this is `dictToken` and not the overlap warning's own `%s@%s`.

**Ordering.** Both warnings can fire on one call (an overlapping root that
also does not exist — reproduced below). Proposed: the overlap line first,
the existence line second, each `Fprintln`'d on its own line, both before
the verb's report. Nothing in the ruling pins the order; what it must not
do is merge them into one line, because each names a different fact and a
reader greps for one of them.

### The generated agent contract

`internal/scaffold/templates/PROMPT.md:232-235` carries a parenthetical on
the `paths` catalog line that already states the upsert. Proposed addition
inside the same parenthesis: `set` registers the row and does **not**
create the directory — it warns on stderr when the root is missing, and
`verify` reports it until it exists. `PROMPT.md` and
`internal/scaffold/testdata/golden/PROMPT.md` are regenerated with the
template, as every contract change does.

## Test obligations

1. **`TC-PATH-35` flips `char` → `contract`**
   (`docs/v0-test-design.md:1696`). Its case today reads "pin whether the
   root directory is created as `init` does". Proposed case: `paths set
   notes docs/notes` where `docs/notes` does not exist → the row is
   written, exit **0**, the directory is **not** created, STDOUT carries
   only the `notes -> docs/notes` line, and STDERR carries the
   missing-root warning naming the token and the root. Cites gain
   `spec:§5.2` and `spec:§6.2` at the applied revision beside `SS-16`.
2. **The `--json` row** (next free id, `TC-PATH-43` at drafting — 42 rows
   exist and the maximum is `TC-PATH-42`, `docs/v0-test-design.md:1703`):
   the same call with `--json` → STDOUT is exactly the one document
   `{"action":"set","root":…,"token":…}` and the warning is on STDERR,
   the precedent being the overlap warning measured in both modes.
3. **The negative control** (next free id after that): `paths set` at a
   root that **does** exist → STDERR empty, exit 0. Without it the suite
   cannot tell a correct warning from an unconditional one.
4. **The both-warnings row**: a root that overlaps a same-class scope
   **and** does not exist → two STDERR lines, both facts named, exit 0,
   row written. This is the row that pins the ordering §"What changes"
   proposes.
5. **The §4.3 `TC-PATH` preamble** (heading
   `docs/v0-test-design.md:1632`, the paragraph
   `docs/v0-test-design.md:1648-1658`) loses its closing clause — "and
   TC-PATH-35 is the one still pinning an open question" — and records
   the landing instead. That is the test document's own wording; the
   register's is separate and closes with it — `SS-16`'s third question
   is there called "unanswered"
   (`docs/v0-entity-state-reference.md:3555`), and that word goes with
   the entry, per "`SS-16` closes" below. The revision note gains this
   batch and §13's counts are **recomputed by
   `scripts/check-test-design.py`**, never by hand.
6. Existing rows that must stay green and are **not** rewritten:
   `TC-PATH-19` (an in-bound root accepted, exit 0), `TC-PATH-24` (a
   deleted root → R2 red), `TC-PATH-26` (the overlap warning, exit 0, both
   rows written), `TC-PATH-33`/`TC-PATH-34` (the upsert). A warning added
   to `set` must not disturb any of them; `TC-PATH-19`'s call is the
   negative control's twin and shows whether the warning leaked into the
   ordinary path.

## `SS-16` closes, and #37's disposition

`SS-16` (`docs/v0-entity-state-reference.md:3555`) is answered in full when
this lands: the upsert half was ratified at rev 3.73, and the third
question is answered here — `paths set` does not create the root, it warns,
and the row is written. The entry records the answer and closes; the two
prose restatements of the open question are rewritten with it
(`:2069-2071`, "Whether `paths set` creates the root directory the way
`init` does is part of `SS-16`", and `:2086-2090`, "…are all `SS-16`").
The reference's own revision note records the landing.

**#37** closes as **answered-by-amendment** when this lands. It is the
refuse arm of the same question and is not independently fixable: taking it
would repeal §6.2's sanctioned red window and lock the ratified repair
route (see "Why"). Its corrected note already withdrew the claim that the
pre-commit gate was bricked — measured again here, `verify --fast` is exit
0 with eight R2 violations outstanding — so nothing of #37 survives this
ruling except the observation that the silence was wrong, which is what the
warning fixes. **#171** closes on the same landing.

## What this change does NOT do

- **It does not create a directory anywhere**, and adds no `--create` or
  `--mkdir` flag. That arm was ruled out on the tracked-object ground, not
  deferred.
- **It does not refuse anything.** No new exit class, no new error code,
  no condition under which `paths set` starts failing.
- **It does not touch R2** — predicate, message, partition and the absence
  of an ephemeral exemption all stay as they are. R2 remains the durable
  detector; the warning is a courtesy at the moment of the write and is
  lost the moment stderr is discarded.
- **It does not touch `import`**, the third door that writes
  `path_dictionary` rows. The ruling names `paths set`; a bulk corpus door
  whose report is a counts line is a different surface and is not
  legislated here by analogy.
- **It does not touch `paths move`.** Its no-`--with-files` red window
  keeps its existing `note: files stayed at …` line
  (`internal/verb/dict.go:403-406`) and gains nothing.
- **It does not change the JSON document** on STDOUT, in either verb.
- **It does not re-litigate the upsert** (`paths-set-is-the-upsert`), the
  root bound (`path-roots-are-bounded-to-the-repository`,
  `path-roots-refuse-backslash`), or the open class vocabulary (§9, D14).
- **It does not fix the overlap warning's own default-scope spelling**
  (see below) — that is a separate defect in a shipped message.
- **No schema change and no schema-version bump.**

## Consequences accepted

- A freshly registered class still leaves the instance R2-red until the
  adopter creates the root and puts a tracked file in it. That is now
  **stated** and **announced at the moment it is created**, instead of
  discovered at the next `verify`.
- The warning is advisory and lossy: a caller redirecting stderr to
  `/dev/null`, or a script reading only the JSON document, sees nothing.
  This is accepted deliberately — the alternative is a refusal, which the
  ruling rejects — and it is why R2 is named in the message.
- The check is a snapshot: the directory can appear a second later, or
  vanish a second after a silent call. The warning describes the moment of
  the write; the rule describes the state.
- A **re-set** onto a not-yet-created directory warns too, since the
  warning is keyed on the root and not on whether the row is new. That is
  consistent: the upsert moves the population R2 reads, exactly as a
  first set does.
- `paths set` gains a filesystem `stat` per call. One `os.Stat` on a write
  door that already opens a database and runs a transaction.
- The trigger for one existing oracle widens. `os.Stat` follows symlinks,
  so a lexically in-bound root that points outside the repository through a
  symlink already lets `verify` answer whether that outside path exists —
  the asymmetry ADR 0001 accepts and §6.2 states rather than closes
  (`internal/pathroot/pathroot.go:14-17`). Copying R2's predicate means the
  same answer now surfaces automatically on every `paths set` and re-set of
  such a row, instead of only when someone runs `verify`: the same oracle,
  on an earlier and quieter trigger. Accepted, with ADR 0001 as its
  covering record; narrowing it would be a change to R2's predicate, which
  this amendment does not make.
- Two calls that are lawful today start printing to stderr. Any test or
  harness asserting an empty stderr for `paths set` at a missing root
  changes with this landing — `TC-PATH-35` is exactly that assertion, and
  it is flipped here rather than left to fail.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation; all are cheap to overturn
before the code lands.

1. **The token spelling in the message.** The overlap warning formats
   `%s@%s` from the raw class and scope (`internal/verb/dict.go:362-363`),
   which renders a **default-scope** row as `research@` — measured. `r2`
   and the `paths` event both use the trailing-`@`-free form
   (`internal/verify/rules_fs.go:563-569`,
   `internal/verb/dict.go:102-107`). Recommended: `dictToken`, so the
   warning and the R2 line an operator will meet next name the row
   identically. The divergence from the model is deliberate and is named
   here because "byte-for-byte" would otherwise import a defect.
2. **Whether the overlap warning's own `research@` is corrected.**
   Recommended: **not here**. It changes a shipped message with its own
   test rows, and this amendment's subject is a different warning.
3. **The exact words after `warning: `.** The shape is proposed above;
   the wording is the applier's, subject to §5.9's bounded-echo rule for
   the root (a dump-supplied value can reach this door via a re-set).
4. **The order of the two warnings when both fire.** Recommended: overlap
   first, existence second, one line each.
5. **The non-directory case** (a regular file at the root path).
   Recommended: no warning, mirroring R2's `os.Stat`.
6. **Whether `import` and `paths move` gain the same warning.**
   Recommended: no, on the scope ground in "What this change does NOT do".
7. **Whether `internal/scaffold/templates/readme_work.md:17-19`** — "The
   seed is deliberately minimal (five classes). Register more with
   `selftracked paths set <class>[@scope] <root>` only when a project needs
   them" — gains a clause saying the directory is the adopter's to create.
   Recommended: yes, one clause; it is the sentence an adopter reads
   immediately before making this exact mistake. Cost: the golden scaffold
   fixtures regenerate and `internal/scaffold/content_test.go`'s `work/README.md`
   assertions are re-read (they are substring checks, so an added sentence
   does not break them — verify, do not assume).
8. **The new `TC-PATH` ids.** `TC-PATH-43` onward at drafting; the applier
   takes the next free ids at application time and lets the script
   recount.

## Evidence anchor

Measured 2026-08-13 against a binary built from this working tree at commit
`e01a1a0`, in a throwaway tracker in a scratch directory outside this
repository. No command in this transcript ran against this repository's own
`.selftracked/`.

Today's silence, and the delayed red:

    $ selftracked paths set notes docs/notes        # docs/notes absent
    notes -> docs/notes                             # STDOUT
                                                    # STDERR: empty
    exit=0
    $ selftracked verify
    FAIL R2: path root "docs/notes" (notes) does not exist
    ...
    verify full: 8 violation(s), 2 advisory
    exit=1
    $ selftracked verify --fast
    verify --fast: 0 violation(s), 0 advisory
    exit=0

The model the warning is copied from, in both modes:

    $ selftracked paths set research@b docs/research/sub
    STDOUT: research@b -> docs/research/sub
    STDERR: warning: research@b root "docs/research/sub" overlaps
            scope "" root "docs/research", scope "a" root "docs/research"
            (ownership ambiguity)
    exit=0
    $ selftracked paths set research@c docs/research/sub2 --json
    STDOUT: {"action":"set","root":"docs/research/sub2","token":"research@c"}
    STDERR: warning: research@c root "docs/research/sub2" overlaps
            scope "" root "docs/research", scope "a" root "docs/research"
            (ownership ambiguity)
    exit=0

Both of those roots are also absent from disk, which is why R2 above
reports eight rows and not five — the same call that warned about the
overlap said nothing about the missing directory. That is the gap this
amendment closes.

The default-scope spelling, measured:

    $ selftracked paths set research docs/research/deep
    STDOUT: research -> docs/research/deep
    STDERR: warning: research@ root "docs/research/deep" overlaps
            scope "a" root "docs/research" (ownership ambiguity)

while R2 names the same row `research`, without the `@`.

`init`'s roots, and why an empty directory is not a fix:

    $ ls docs/research docs/decisions work work/runs work/reports
    docs/decisions: README.md  _template.md
    docs/research:  README.md
    work:           README.md  reports  runs
    work/reports:   README.md
    work/runs:      README.md
    $ mkdir -p docs/notes && git add -A docs/notes && git status --porcelain -- docs/notes
                                                    # no output: nothing staged

Code read this pass: `internal/verb/dict.go` — `pathsSet` (`:229-279`, no
`MkdirAll`), `reportPathsSet` (`:281-292`, the json-mode precedent),
`overlapWarning` (`:328-364`, the model), `dictToken` (`:102-107`),
`pathsMove`'s stderr note (`:403-406`);
`internal/verify/rules_fs.go` — `r2` (`:156-200`, base and predicate),
`r3`'s ephemeral filter (`:212`), `classScope` (`:563-569`);
`internal/verb/artifacts.go` — `rootedAtRepo` (`:432-442`);
`internal/schema/ddl.sql` — `path_dictionary_no_delete` (`:255-256`).
