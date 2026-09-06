# Change: the discard is announced only once nothing can refuse

Target: `docs/v0-spec.md` §8.3 — the sentence that gives `load --force` its
announcement contract (`docs/v0-spec.md:2369-2371`), which is rewritten; and
§8.4's restatement of the same contract inside the divergence recipe
(`docs/v0-spec.md:2396`), which is aligned to it. Revision bump: the next
free number at application time (3.110 is current at drafting,
`docs/v0-spec.md:13`); the history list ends at `(rev 3.110) → this
revision.` (`docs/v0-spec.md:1025`) and gains one entry, **revision next**.

Code at application time: `internal/load/verb.go` only — the announcement
call site (`internal/load/verb.go:86-90`, inside `run`) moves so that it is
reached only after `Build` has returned successfully
(`internal/load/verb.go:107`) and immediately before the atomic rename
(`internal/load/verb.go:113`). `printDiscardSummary` itself
(`internal/load/verb.go:207-233`) is not rewritten and its three strings are
unchanged.

Riders at application time: `docs/v0-test-design.md` (rev 55 at drafting,
`docs/v0-test-design.md:3`) — one new `TC-REG` row for this task, an amended
`TC-DB-58` case text (`docs/v0-test-design.md:2603`), and §13's counts
(`docs/v0-test-design.md:3945-3946`), recomputed by
`scripts/check-test-design.py`, **never by hand**;
`docs/v0-entity-state-reference.md` (rev 36 at drafting, `:3`), whose E-DB
"Deletion" bullet (`docs/v0-entity-state-reference.md:3116-3126`) carries
the claim this change makes true of the announcement as well as of the file,
and whose §7.8 pair table states the older ordering outright in the
`load --force` column of its first row
(`docs/v0-entity-state-reference.md:3278`, with `:3279-3281` deferring to it).

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no new refusal token,
no exit-code change, no change to any `--json` document. The refusal a
Build-stage gate raises stays `{"code":"refused"}` at exit 2
(`internal/load/verb.go:199-205`, where `classifyRefusal` maps every
`ErrRefused` to `Status: 2` whichever §8.5 item raised it; the exit class
itself is the general contract at `docs/v0-spec.md:340`, "one that could not
be executed at all is environment/infrastructure (exit 2)").

Status: **proposed** · task **#186** ("`load --force` announces the discard
before Build-stage validation refuses", filed 2026-08-12 as the residue of
#98/#44's parse-stage half) · touches the load door, which is the stated
security boundary, so the security-and-leak lens applies · review tier FULL,
the spec being edited.

Every line citation in this document is a **drafting-time** one, true
against commit `a1fe202ff2ac`; the landed locations are named in the
application addendum at the end.

## Why

### The announcement is a promise the tool has not yet earned the right to make

§8.3 says `load --force` "is the only operation that discards local DB
state; it prints the divergence summary first" (`docs/v0-spec.md:2369-2371`).
"First" is satisfied today by printing the summary before anything that
could still refuse. `run` parses (`internal/load/verb.go:82`), prints
(`:86-90`), and only then calls `land` (`:91`), inside which `Build`
(`:107`) applies the DDL, inserts every row under the real constraints,
checks the required `meta` rows and runs the pre-rename battery. A dump that
parses but fails any of those refuses at `internal/load/verb.go:109` and the
rename at `:113` is never reached — while the sentence "discarding local
database: …" is already on the operator's terminal.

Measured, not inferred (full transcript in the evidence anchor): a dump
whose single `tasks` INSERT carries a status value outside the column's
CHECK prints `discarding local database: 1 task(s), 0 epic(s), 1 event(s)`,
then refuses at **exit 2**, and the database file is byte-identical before
and after — same size, same SHA-1 — with `show '#1'` still returning the row
the announcement said was being discarded. The one message the operator
received said the opposite of what happened.

### The half that landed as code, and why this half cannot

The parse-stage half of exactly this defect was task #44, fixed under #98 by
moving the same call site below `parseAndMigrate`; the code comment that
records the reasoning is still in place (`internal/load/verb.go:74-81`) and
its regression is
`test/surface/surface_test.go:155-164`. That landing needed no amendment:
"first" tolerates "first, after the parser". It tolerates the current
ordering too — which is the problem. The spec sentence cannot distinguish
the behaviour the tool has from the behaviour the tool should have, so a
code-only fix here would leave §8.3 equally satisfied by both, and the next
gate added below the announcement would re-open the defect with the spec's
blessing. This change makes the ordering a stated contract instead of an
implementation detail that happens to be right.

### The document that already claims it, for the file but not for the message

`docs/v0-entity-state-reference.md:3116-3126` enumerates the refusals that
happen "**before** anything local is replaced" and includes "a pre-rename
battery failure" — the exact class measured above — closing with "The
discard is the last step, not the first". That is true of the **file** and
false of the **announcement**, and the bullet's qualifier is narrower than
its own list: it says `load --force` "discards nothing until the dump
**parses**", which is the #98 boundary, not the §8.5 one.

## What changes

### 1. §8.3 — the announcement's position becomes the contract

`docs/v0-spec.md:2369-2371` is rewritten. Proposed wording, replacing the
sentence from "`load --force` is the only operation" through "divergence
summary first":

> `load --force` is the only operation that discards local DB state, and it
> announces that discard **last**: the divergence summary is printed only
> after every §8.5 gate has passed, immediately before the atomic rename
> that performs the discard, so **no gate can refuse after the announcement
> has been made**. A dump that parses and then fails a build-stage gate
> refuses in silence on that message. The one path that can still leave the
> announcement standing over an unchanged database is the rename itself
> failing, which is an infrastructure error (exit 2) that names itself, not
> a refusal.

The following sentence — "`load` builds the new DB in a temp file and
atomically renames (interrupted builds never land)" — is kept verbatim: it
states the mechanism this ordering leans on and nothing in it changes.

### 2. §8.4 — the recipe's restatement is aligned, not re-argued

`docs/v0-spec.md:2396` names `load --force` as "the §8.3 discard floor,
which prints what it discards first". Proposed wording: "the §8.3 discard
floor, which prints what it discards immediately before discarding it". One
clause, so the divergence recipe cannot be read as licensing the older
ordering; §8.4 gains no new argument of its own and stays a pointer to §8.3.

### 3. The code — a reorder, and only a reorder

`Build` runs, then the announcement, then the rename. Two facts make this
pure messaging rather than a behavioural change:

- **`Build` has no dependency on the old database.** It builds into a fresh
  temp file inside the instance directory (`os.CreateTemp(dir,
  "db.sqlite.load-*")`, `internal/load/build.go:25`) and never reads,
  opens or removes `db.sqlite`; the incumbent is touched for the first time
  by `os.Rename` at `internal/load/verb.go:113`. Nothing in `Build`
  requires the discard to have happened or to have been announced.
- **The announcement is a read of the incumbent, and the incumbent is still
  there.** `printDiscardSummary` opens `dbPath` read-only and counts
  (`internal/load/verb.go:207-231`); at the new call site the file is
  untouched, so the counts it prints are the same counts it prints today.

**The two degraded variants move with the call by construction.**
`"replacing an unreadable local database"` (`internal/load/verb.go:210-213`)
and `"replacing a local database that resists inspection"`
(`internal/load/verb.go:225-228`) are branches *inside*
`printDiscardSummary`, not separate call sites, so relocating the one call
relocates all three messages; they carry the same false-when-Build-refuses
hazard today and are cured by the same move, with no edit of their own.

**`--force` over a non-existent database prints nothing today and still
prints nothing.** The announcement sits behind `if exists`
(`internal/load/verb.go:86`, `exists` computed at `:68-69`), and that guard
travels with the call. Measured: with no `db.sqlite` present, `load --force`
exits 0 with **empty stderr** (evidence anchor).

### 4. The entity reference — the claim it already makes, made whole

`docs/v0-entity-state-reference.md:3116-3126` (E-DB, bullet 6, "Deletion")
carries the qualifier "**and it discards nothing until the dump parses**"
(`:3118-3119`). Parsing is the #98 boundary, not this one, and the same
bullet's own list already reaches "a pre-rename battery failure". Proposed
wording for that clause: "**and it discards nothing until the dump has
passed every §8.5 gate, and announces the discard only then**". The bullet's
closing sentence — "The discard is the last step, not the first
`spec:§8.3`, `spec:§8.5`" — is kept verbatim, since the amendment is what
makes it true of the announcement as well as of the file.

**A second copy of the same claim lives in §7.8's pair table and is amended
with it.** The `load --force` column of the "sidecar **matches** the tracked
dump" row (`docs/v0-entity-state-reference.md:3278`) opens "discards local DB
state, printing the divergence summary first" — the older ordering, stated
in as many words. Proposed wording, aligned to the E-DB bullet above:
"discards local DB state, **announcing the discard only after every §8.5
gate has passed, immediately before it replaces the database**". The rest of
that cell — the "**Conditional on the dump parsing**" sentence and its §8.5
gate list — is kept verbatim. The three rows below it
(`docs/v0-entity-state-reference.md:3279`, `:3280`, `:3281`) do not restate
the claim: each defers to this cell with "(row 1)", so they **inherit the new
wording unchanged and are not edited**. Without this the document would
assert two contradictory orderings about the same door.

The document's revision goes **36 → next**, with a `**Revision N** applies one amendment …`
paragraph in the revision list, the form every entry from `**Revision 32**`
(`docs/v0-entity-state-reference.md:517`) through `**Revision 36**` (`:607`)
uses. No `SS-n`/`T-n` id is added, removed or renumbered, and no entry opens
or closes.

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand** — the invocation is
`python3 scripts/check-test-design.py --manifest test/expected-fail.txt`.

1. **One `TC-REG` row for task #186**, per §10's derivation rule — "one case
   per adjudicated defect task, none omitted"
   (`docs/v0-test-design.md:3759-3760`). The next free id at drafting is
   **`TC-REG-46`** (`TC-REG-45` is the last, `docs/v0-test-design.md:3851`);
   the applier takes whatever is free at landing. The case has **two legs,
   in one fixture**, because the defect is an ordering and only a pair
   distinguishes "moved" from "deleted":
   - **Refusal leg.** A tracked dump that parses cleanly but trips a
     Build-stage CHECK — the measured shape: one `INSERT INTO tasks` whose
     `status` literal is outside the column's vocabulary, the DDL block left
     byte-identical so the §8.5 item-1 refusal is not what fires — under
     `load --force` on a live database prints **no** `discarding local
     database` line (and neither degraded variant), exits **2** with code
     `refused`, and leaves `.selftracked/db.sqlite` byte-identical (size and
     digest compared before and after).
   - **Happy leg.** The same fixture with a valid dump: `load --force` still
     prints the announcement, **exactly one** line, with the byte-identical
     text `discarding local database: %d task(s), %d epic(s), %d event(s)`
     rendered, and exits 0. Without this leg a fix that simply removed the
     announcement would pass.
2. **Where the case lives is disclosed, not left to the applier's silence.**
   Recommended: `test/surface/surface_test.go`, beside case 6
   (`test/surface/surface_test.go:155-164`,
   `"6-load-force-announces-the-discard-only-after-the-dump-parses"`), which
   is this defect's other half and already carries the scratch-instance
   idiom, the exit assertion and the `NotContains` on the same string. The
   alternative — an e2e txtar — is weighed in the unpinned choices.
3. **`TC-DB-58`'s case text is amended** (`docs/v0-test-design.md:2603`). It
   reads today: "refuses before anything local is replaced; the database's
   rows are unchanged and the discard is the last step, not the first". That
   sentence is about the DB file; the amendment extends it to the
   announcement — the discard is the last step **and the message that
   announces it is printed no earlier**, so a §8.5-gate refusal is silent on
   it. The row is **not** wired to a fixture by id (an exact-id search over
   `internal/` and `test/` found none), so the new regression case above is
   named as its evidence rather than a fixture being invented for it.
4. **The happy-path rows keep their meaning and are NOT rewritten.**
   `TC-SIDE-06` (`docs/v0-test-design.md:2652`), `TC-SIDE-14` (`:2660`),
   `TC-SIDE-23` (`:2669`), `TC-SIDE-33` (`:2679`) and `TC-PAIR-33`
   (`:2969`) all describe a `load --force` "with a parsing dump", i.e. the
   leg where `Build` succeeds; on that leg the announcement is still printed,
   still once, still before the discard it announces. The happy leg of
   obligation 1 asserts that in the same case, so a reader does not have to
   take the compatibility on trust.
5. **The `TC-LOAD` Stage-0 rows stay green and are NOT rewritten.**
   `TC-LOAD-29` (`docs/v0-test-design.md:3719`), `TC-LOAD-30` (`:3720`),
   `TC-LOAD-31` (`:3721`) and `TC-LOAD-32` (`:3722`) assert DB-file
   immutability on a build-stage refusal and say nothing about stderr; this
   change adds an assertion beside them rather than altering theirs.
6. **The #98 regression stays green untouched.**
   `test/surface/surface_test.go:155-164` asserts no announcement on a
   **parse**-refused dump. That holds under either ordering, and a landing
   that broke it would have broken the earlier half.
7. **`make gates` exits 0 at the applying commit**, and the new case is
   proved **red against the pre-amendment code** — run against HEAD's
   `internal/load/verb.go` it must fail on the refusal leg, so the assertion
   is not vacuous. The manifest `test/expected-fail.txt` is comment-only at
   drafting (it holds no ids); whether the new row transits it is the
   applier's call under the refactoring-testing spec's own rule.

## What this change does NOT do

- **It does not add a refusal token, change an exit code, or change a
  message's text.** A Build-stage refusal stays `{"code":"refused"}` at exit
  2 (`classifyRefusal`, `internal/load/verb.go:199-205`, which maps every
  `ErrRefused` to `Status: 2` whichever §8.5 item raised it; the exit class
  is the general contract at `docs/v0-spec.md:340`), and all three strings
  inside `printDiscardSummary` are byte-identical afterwards.
- **It does not change what `load` validates or in what order it
  validates.** §8.5's numbered sequence (`docs/v0-spec.md:2469-2480` and
  below) is untouched; no gate is added, removed, moved or relaxed, and
  `internal/load/build.go` is not edited.
- **It does not change the parse-stage behaviour.** `parseAndMigrate`
  (`internal/load/verb.go:178-193`) still refuses before the announcement is
  reachable at all; the `schema migrated v→v` line it prints (`:191`) keeps
  its position.
- **It does not touch the rename, the sidecar write or the gate-skip
  conversion** (`internal/load/verb.go:113`, `:122-127`, `:133-135`), nor
  the unforced-replace refusal (`:70-72`).
- **It does not widen the announcement's coverage.** `--force` over a
  non-existent database still prints nothing, the `if exists` guard being
  unchanged.
- **It does not close the question of whether the two degraded variants
  deserve their own test.** They move by construction and are argued, not
  fixtured; obligation 1's fixture exercises the countable-summary path
  only, which is the path every existing row exercises.
- **It does not make the announcement unreachable over an unchanged
  database in every case, and it adds no fixture for the one case left.** A
  failing `os.Rename` (`internal/load/verb.go:113-117`) still returns after
  the announcement was printed, leaving the incumbent in place — the
  residual named under "Consequences accepted". No rename-failure leg is
  added to the regression case: the refusal leg is built from a Build-stage
  CHECK failure, and injecting a rename error needs test scaffolding this
  suite does not have. The residual is therefore documented and untested,
  which is a stated position and not an oversight.
- **It does not fold in any other open load-door item**, and it supersedes
  no accepted amendment: none of `load-prose-matches-load`,
  `load-validates-meta-against-a-closed-key-set`,
  `load-validates-the-configuration-values` or
  `migration-verify-battery-is-the-load-battery` addresses announcement
  timing.
- **No schema change, no schema-version bump, no dump migrates, no new
  verb, no new flag, no `--json` document change.**

## Consequences accepted

- **An operator watching a slow `load --force` loses the early warning.**
  The summary now appears after the build instead of before it, so on a
  large dump the terminal is quiet for the duration of the build where it
  used to speak immediately. Accepted deliberately: an early message that is
  wrong whenever the build refuses is worse than a late message that is
  always true, and the discard it announces is itself instantaneous — the
  operator has never had a window in which to act on the early form.
- **The announcement stops being reachable by any path that does not
  discard.** That is the change's whole content, and it means the message
  can no longer serve as a "load is starting" signal; nothing in the spec or
  the tests used it that way, but a habit might have.
- **A future gate added between the announcement and the rename would
  re-open the defect.** The contract now names the boundary
  ("after every §8.5 gate", "immediately before the atomic rename"), so such
  a gate is a stated violation rather than a tolerated ordering — but the
  spec cannot enforce placement, and only the regression case will catch it.
  The case is therefore load-bearing, not decorative.
- **`printDiscardSummary` now runs with a fully built temp database sitting
  in the instance directory.** It opens the incumbent read-only and the temp
  file has a distinct name (`db.sqlite.load-*`,
  `internal/load/build.go:25`), so the two do not interact; the cost is one
  extra file alive during the read, which the pre-rename window already had.
- **One residual window survives, and it is named rather than hidden.** The
  announcement is printed after every §8.5 gate has passed and immediately
  before `os.Rename` (`internal/load/verb.go:113`). If the rename itself
  fails, `land` removes the built temp file and returns a plain
  `fmt.Errorf("load: rename: %w", err)` (`internal/load/verb.go:113-117`) —
  not a `CodedError`, so it surfaces as exit **2** with code `error` — while
  the incumbent database, never touched by a rename that did not complete,
  stays exactly where it was and the announcement is already on the
  terminal. So the invariant this change buys is precise, not absolute: **no
  gate can refuse after the announcement**; the announcement can still stand
  over an unchanged database if the rename fails. That residual is accepted:
  it is a different kind of event — an infrastructure failure (permissions,
  ENOSPC on the directory entry, external interference on the target path)
  that names itself as one — rather than a validation verdict the tool
  reached deliberately after promising the opposite, and it is unreachable
  by any dump the operator supplies.
- **Publication: nothing new is exposed.** The message's text, its counts
  and the refusal JSON are unchanged; only the moment of printing moves.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.

1. **The plumbing shape of the reorder.** The announcement needs the
   `*cli.Env` writer, which `land` does not currently receive — its
   signature is `land(ctx context.Context, dir, dbPath string, text []byte,
   parsed *Dump) error` (`internal/load/verb.go:106`) and its only caller is
   `run` (`internal/load/verb.go:91`). Two shapes reach the same behaviour:
   widen `land` to carry the writer (one call site to update), or split
   `land` into a build half and a seat half so `run` can print between them.
   **This proposal pins neither and recommends neither** — the observable
   contract is identical under both, and the choice is the applier's,
   declared in the application addendum.
2. **Where the regression case lives** — a Go case in
   `test/surface/surface_test.go` beside case 6, or an e2e txtar under the
   existing testdata trees. Recommended: the Go case, because both legs need
   a byte-comparison of the database file before and after, which the txtar
   idiom does not express as directly; the txtar route's advantage is that
   it exercises the real CLI door end to end, which the surface suite also
   does through its scratch instance.
3. **Whether `TC-DB-58` is amended in place or joined by a new
   `contract` row.** Recommended: **amend in place** — the row already
   claims "the discard is the last step, not the first" and the amendment
   makes that claim true of the message too; a second row would split one
   sentence's subject across two ids.
4. **The exact §8.3 and §8.4 wording.** The ruling fixes the content — the
   announcement is last, printed only once nothing can refuse — not the
   string. Recommended: the wording in "What changes" §1 and §2.
5. **Whether the two degraded variants gain assertions of their own.**
   Recommended: **no** — they are branches inside the moved function, not
   call sites, and a fixture for them must first manufacture an unreadable
   database, which is a state no verb produces.

## Evidence anchor

Measured 2026-08-29 against a binary built from this working tree with
`go build -trimpath ./cmd/selftracked`, commit `a1fe202ff2ac`. Every tracker
command below ran in a **throwaway instance** created under the session's
temporary directory, asserted non-empty before any write and removed
afterwards. **No command in this transcript wrote to this repository's own
`.selftracked/`.**

Premise 1 — the announcement is printed and then the load refuses, with the
database provably untouched. Seed: `init`, `create --title "seed task"` →
`#1`, `dump`; then the single `INSERT INTO tasks` row's status literal
edited from `'NEEDS-TRIAGE'` to `'BOGUS-STATUS'`, the DDL block left
untouched so the §8.5 item-1 byte-equality gate is not the one that fires:

    $ shasum -a 1 .selftracked/db.sqlite   # before
    7328d502d432c4c3fb0c558b7647ec8edca0a44a   (size 90112)
    $ selftracked load --force
    (stdout: empty)                                                  [exit 2]
    stderr, two lines, verbatim:
      discarding local database: 1 task(s), 0 epic(s), 1 event(s)
      {"error":{"code":"refused","message":"dump refused: tasks row: constraint failed: CHECK constraint failed: status IN ('OPEN','IN-REVIEW','NEEDS-TRIAGE','DONE','WONT-DO','DUPLICATE','LABEL') (275)"}}
    $ shasum -a 1 .selftracked/db.sqlite   # after
    7328d502d432c4c3fb0c558b7647ec8edca0a44a   (size 90112)
    $ selftracked show '#1'
    #1 seed task [NEEDS-TRIAGE]

The digest, the size and the row are all unchanged: nothing was discarded,
and the first stderr line said otherwise.

Premise 2 — the happy path prints the announcement once and succeeds, so the
regression's second leg has a live subject:

    $ selftracked dump                     # restore a valid tracked dump
    $ selftracked load --force
    stderr: discarding local database: 1 task(s), 0 epic(s), 1 event(s)
                                                                     [exit 0]

Premise 3 — `--force` with no incumbent database prints nothing (the
`if exists` guard, `internal/load/verb.go:86`):

    $ (db.sqlite moved aside)
    $ selftracked load --force
    stdout: loaded .selftracked/db.sqlite from .selftracked/dump.sql
    stderr: (empty)                                                  [exit 0]

Code read this pass: `internal/load/verb.go` (`run` `:58-101` with the
announcement at `:86-90` and `land` called at `:91`; `land` `:106-138` with
`Build` at `:107`, `classifyRefusal` at `:109` and `os.Rename` at `:113`;
`parseAndMigrate` `:178-193`; `classifyRefusal` `:199-205`;
`printDiscardSummary` `:207-233`, the three messages at `:212`, `:226`,
`:230-231`); `internal/load/build.go` (`Build` `:24-52`, the temp file at
`:25`; the INSERT loop `:108-127` with the `ErrRefused` wrap at `:124-126`;
`requireMetaRows` called at `:129`); `test/surface/surface_test.go:155-164`;
`docs/v0-spec.md` §8.3 (`:2365-2372`), §8.4's clause (`:2396`), §8.5's
opening and its exit statement (`:2469-2484`), the history tail (`:1025`)
and the status line (`:13`); `docs/v0-test-design.md` §10's derivation rule
(`:3757-3771`), `TC-DB-58` (`:2603`), the `TC-SIDE`/`TC-PAIR` happy rows
(`:2652`, `:2660`, `:2669`, `:2679`, `:2969`), the `TC-LOAD` rows
(`:3719-3722`), the last `TC-REG` row (`:3851`) and §13
(`:3938-3946`); `docs/v0-entity-state-reference.md` (the E-DB Deletion
bullet `:3116-3126`, the status line `:3`, the revision-list entries `:517`
and `:607`, and §7.8's pair table at `:3278-3281` — the first row's
`load --force` cell and the three rows that defer to it with "(row 1)"). `ls openspec/changes/` at drafting holds no directory naming
this change, and none of the four `load`-named ones addresses announcement
timing.

## Verification

At the applying commit, in this order:

1. `go test ./internal/... ./test/...` — exits 0, with the new regression
   case among the run cases.
2. The new regression case run against HEAD's pre-amendment
   `internal/load/verb.go` — **fails** on the refusal leg, which is what
   makes the assertion non-vacuous; recorded in the application addendum as
   a measurement, not as a claim.
3. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exits 0, and §13's counts are taken from its output.
4. `make gates` — exits 0.

## Application addendum (2026-08-29)

Proposal `64b7287`; applying commit `f03e81f` — 5 files, 271 insertions, 33
deletions (`git show --stat f03e81f`). Bookkeeping `7d905ae` (#186 DONE).
Citations below are the **landed** ones, re-derived from the committed files
at that commit. `selftracked show '#186' --json` at closing: `"status":"DONE"`,
note recording proposal `64b7287`, applied `f03e81f`, spec 3.112, test-design
rev 57, entity-ref rev 37, and the critic round's A-1 (§7.8 pair-table cell),
A-2 and B-1 (rename-failure residual named) as applied.

**The five unpinned choices (§"Choices this ruling does not pin"), each
landed as its recommended outcome:**

1. **`land` widened to carry the writer and the `exists` verdict, not
   split.** `land`'s signature is now `land(ctx context.Context, e *cli.Env,
   dir, dbPath string, text []byte, parsed *Dump, exists bool) error`
   (`internal/load/verb.go:108-110`), one call site updated at
   `internal/load/verb.go:86` (`if err := land(ctx, e, dir, dbPath, text,
   parsed, exists); err != nil`). The announcement call moved inside `land`
   at `internal/load/verb.go:117-123`, between `Build` (`:111`) and
   `os.Rename` (`:126`).
2. **The regression case lives in `test/surface/surface_test.go`, as a Go
   case.** `TestLoadForceAnnouncesTheDiscardLast`
   (`test/surface/surface_test.go:230-285`), two subtests: leg 1
   `1-a-build-stage-refusal-is-silent-on-the-discard` (`:241-270`) asserts
   exit 2, no announcement (three message strings checked absent,
   `:256-263`), and the database byte-identical (size and sha256 compared
   before/after, `:265-269`); leg 2
   `2-a-passing-dump-still-announces-the-discard-once` (`:272-284`) asserts
   exit 0, the announcement printed exactly once
   (`strings.Count(r.Stderr, ...) == 1`, `:280-281`), with the rendered
   counts text unchanged (`:282-283`). The doc comment
   (`test/surface/surface_test.go:212-229`) names it `TC-REG-48`.
3. **`TC-DB-58` amended in place**, not joined by a new row —
   `docs/v0-test-design.md:2662`: the sentence now reads "...and the discard
   is the last step, not the first — and the message that ANNOUNCES the
   discard is printed no earlier, so a §8.5-gate refusal is silent on it
   (the gate battery itself is §9's; evidenced by `TC-REG-48`, no fixture
   binding this row by id)". `TC-REG-48` itself is the new row at
   `docs/v0-test-design.md:3921`.
4. **§8.3/§8.4 wording landed verbatim as recommended in "What changes"
   §1/§2.** §8.3, `docs/v0-spec.md:2451-2453`: "`load --force` is the only
   operation that discards local DB state, and it announces that discard
   **last**: the divergence summary is printed only after every §8.5 gate
   has passed, immediately before the atomic rename that performs the
   discard, so **no gate can refuse after the announcement has been made**."
   §8.4's aligned clause, `docs/v0-spec.md:2483-2485`: "the §8.3 discard
   floor, which prints what it discards immediately before discarding it".
5. **No assertions for the two degraded announcement variants.** Neither
   `"replacing an unreadable local database"` nor `"replacing a local
   database that resists inspection"` gets its own fixture; leg 1 only
   asserts their absence alongside the primary message
   (`test/surface/surface_test.go:256-263`), matching the recommendation
   that they are branches inside the moved function, not call sites.

**A sixth item, not among the five listed above but disclosed by the
implementer and independently confirmed:** no `test/expected-fail.txt`
manifest entry was added — the fix (`internal/load/verb.go`) and the
regression test (`test/surface/surface_test.go`) landed in the one
commit `f03e81f`, so the case was never in a red-and-unmerged state the
manifest exists to track.

**Red-against-old-code, §"Verification" step 2:** the implementer's report
is that the new regression case was run against HEAD's pre-reorder
`internal/load/verb.go` (announcement printed at the top of `run`, before
`parseAndMigrate`/`land`) and leg 1
(`1-a-build-stage-refusal-is-silent-on-the-discard`) failed, because the
announcement was present on stderr before the build-stage CHECK refusal —
this run is recorded as the implementer's report and was not independently
re-executed against pre-amendment code. What the verifier independently
re-derived instead is non-vacuousness from HEAD's `run()`/`land()` ordering
itself: reading `internal/load/verb.go:58-151` at commit `f03e81f` shows
`parseAndMigrate` (`:82`) runs before `land` (`:86`), and inside `land`,
`Build` (`:111`) runs and returns before the `if exists { printDiscardSummary
... }` block (`:117-123`), which itself precedes `os.Rename` (`:126`) — so a
`Build` failure returns via `classifyRefusal` (`:113`) before the
announcement site is ever reached, confirming the ordering the test's leg 1
depends on is real at HEAD and not merely asserted.

**Deviation from the proposal's letter, disclosed:** the E-DB "Deletion"
bullet's opening quotation of §8.3 — "prints the divergence summary first"
— was rewritten to "announces that discard **last**"
(`docs/v0-entity-state-reference.md:3140`) rather than left as a bare
quotation update, because leaving the old quoted fragment standing would
have put a "first" claim in the same sentence as the bullet's own new
"discards nothing until the dump has passed every §8.5 gate, and announces
the discard only then" qualifier (`docs/v0-entity-state-reference.md:3140-3142`)
— a direct contradiction within one bullet. The proposal's "What changes" §4
did not spell out this specific wording change in advance; it follows from
the same non-contradiction requirement the proposal states for §7.8's pair
table ("Without both edits the document would assert two contradictory
orderings about the same door").

**Verification evidence, re-run:**

1. `make gates` — exit 0.
2. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — `OK: 1772 cases, 28 prefixes` (`docs/v0-test-design.md:4029-4030`:
   `contract` 1547, `char` 177, `regression` 48).
3. The verifier's own throwaway demo, independent of the implementer's
   report: a bogus-status dump (`tasks` row status literal outside the
   CHECK vocabulary, DDL block untouched) fed to `load --force` on a live
   database exits 2 with no announcement line and the incumbent
   `db.sqlite`'s digest unchanged before/after; the same fixture restored
   to a valid dump then prints exactly one `discarding local database: …`
   line and exits 0.

Not independently re-executed by the verifier: the implementer's
red-against-old-code run of leg 1 against pre-amendment
`internal/load/verb.go` (recorded above as the implementer's report only).
