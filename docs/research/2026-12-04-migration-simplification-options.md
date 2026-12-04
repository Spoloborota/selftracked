# Migration and safe load: how serious are the open problems, and could the area be simpler

Date: 2026-12-04. Status: sections 2-9 are the first pass; section 10 is the
independent attack on it and WINS wherever the two differ (options D and B, flows (i) and (iv)). Evidence base: the repository
at `b07553a`, scratch clones and builds outside the repository, the invocation journal of this clone.
Observed = a command was run and its output read. Inferred = reasoned from code. From memory = not checked here.

## 1. Question

The owner asks how serious the open problems around upgrading the local database are, whether the area can be
managed differently, whether it is over-built, and whether part of it could be removed with the project stating that
it deliberately does not go there. The open problems are the three amendment candidates of
`docs/research/2026-12-04-migrate-and-safe-load-critic-round-outcome.md` ("Amendment candidates"):

- P1 an interrupted `migrate` (killed between the negative mark and the rename) leaves a database every verb refuses.
- P2 after a database-only migrate, `strk dump` raises the shared dump's schema without saying it binds the team.
- P3 in that same state the safe-load test (`internal/verb/safeload.go`) cannot hold, so `prime` shows a two-way
  choice to a user whose database holds nothing unique.

Options: A document; B patch; C remove safe load; D remove the live-database migration source; E drop transforms
of never-shipped schema versions. This document decides nothing.

## 2. Data

Journal (`.selftracked/journal/*.jsonl*`, 30 files, 2026-09-07 .. 2026-12-04, read with `python3 -I`): 18,862
records. Observed counts by `cmd.verb`: `migrate` 1, `load` 2, `gate` 2, `dump` 1,124, `prime` 521, write verbs several
hundred. By `result.code`: usage 267, not-found 17, constraint 13, wip 4, verify 2, exists 1; zero `needs-migration`,
zero `migration-interrupted`, zero `diverged`. `state.divergence` is `False` in 108 records and absent in the rest;
never true.

Git history of the dump header (first commit of `.selftracked/dump.sql` carrying each `schema_version`, observed):
1 on 2026-07-23 (`39d786a`), 2 on 2026-09-04 (`f63ffe3`), 3 on 2026-09-30 (`eb04e9a`), 4 on 2026-10-10 (`7093c96`):
three bumps in eleven weeks, none since. The one journalled `migrate` is the 2026-10-10 v3->v4 bump of this repository:
exit 0, `wrote_file` true, `duration_ms` 4640. The earlier bumps ran inside whatever verb came first.

Limits of that data (inferred from the code unless stated): one user, one clone, no teammate ever; the journal frame
writes a record after the outcome for every dispatched call, so a `needs-migration` refusal at the dispatcher's gate
(`internal/cli/dispatch.go:249`) would be journalled with code `needs-migration` (observed in a scratch run with the journal on: `list` exit 2, code `needs-migration`, message recorded). The journal does not record the refusal's cause, the database's version, or whether a
database-only outcome happened (`migrate`'s `action` is not a journal field). Journal retention is finite (files
before 2026-09-07 do not exist), and a user who keeps a hook-less checkout, or `STRK_NO_JOURNAL`, leaves no record.
Absence of P1-P3 here says only that the one-person path (`strk migrate` run at once after the binary, dump matches
the sidecar) works; it says nothing about the team paths P2 and P3 need, which this clone has never been in.

## 3. Flows run today (observed)

The flow scripts and the prototype patch live in a scratch directory outside the repository and are not committed
(a bare origin, a clone "me" at schema 3 made by the old binary, optionally a clone "bob"; a run is `NEW=<binary> bash
flow_x.sh`); the commands each flow types are quoted below. Binaries built from a copy: `bin-v3/strk` (commit before `7093c96`, schema 3, makes the genuine old databases) and `bin-new/strk`
(`b07553a`, schema 4). Each flow builds a bare origin, "me" at schema 3, optionally "bob" at schema 4.

(i) Teammate bumps and pushes a row; I pull; my database is v3 and holds nothing unique. `list` is refused
`needs-migration` (text: migrate "leaves the tracked dump as it is, because it is not the one this database last wrote
or loaded"). `migrate` exits 0: "migrated: schema v3->v4, the database only ... strk prime names the recoveries".
`prime` prints `dump_divergence: stop and reconcile ...`, the two recoveries and the selecting test; `prime --json`
has `dump_divergence:true` and no `safe_load`: P3 reproduced. The user's way out is `load --force`, which prints
"discarding nothing the tracked dump lacks: every local row is in it" and lands bob's row (variant b). The tempting
other branch, `strk dump` (variant c), exits 0 silently, writes a v4 dump with 2 tasks over bob's 3: bob's row is
reverted in the working tree (still in `HEAD` and on origin). Observed also: `load --force` run WITHOUT a prior migrate
(variant a without --force is refused `exists`; with --force, flow ii "a") works across versions and counts the discard.
So in flow (i) the whole migrate step is a detour: `load --force` alone does the job and states what it discards.

(ii) Same with an uncommitted write (`git pull` refuses; `git stash; git pull`): `migrate` goes database-only;
`prime` gives the two-way choice (correct here: the database does hold a unique row); `load --force` prints
"discarding 2 local row(s) the tracked dump lacks or holds differently: tasks 1, events 1" and the row survives only
in the stash (and in the v3 dump committed nowhere). Same output with or without migrate first.

(iii) Upgrade strk first, nobody bumped: `list` refused `needs-migration` ("commit the tracked dump it rewrites on its
own, and every teammate needs this strk or newer to commit"); `migrate` exits 0, header becomes v4; second `migrate`
"nothing to migrate". Clean; here the dump matches the sidecar and the live-database source and a dump source give the
same result (inferred; prototype below tests it).

(iv) Kill during migrate. NOT RUN by me: the environment's permission classifier denied the command that writes a
negative `user_version` into a scratch database (the method of critic round command 2); script
`flow_iv.sh` exists but did not run. Evidence instead: the critic round's own execution (outcome document: each
upheld finding's command was run on scratch copies) and the repository's tests of the mark (`internal/migrate/gate_test.go`).
P1's precondition, by the code (`internal/migrate/gate.go:403-416`): the process dies after `COMMIT` of the mark and
before `os.Rename`, a window of two syscalls on a local file, after `HydrateCorpus`, `MigrateCorpus` and `Build` have
already run (the long part: 4.6 s in the one journalled migrate of this repo; the kill must land in the window after
that, not during it, because a kill earlier leaves the file unmarked and plain re-runnable). Data lost: none for good
if the user copies the file aside first (the refusal now says so, `fc9979d`); the old rows are in the marked file,
which `load --force` replaces.

(v) Crash between a write's COMMIT and its dump, then upgrade (simulated by restoring the pre-write dump and sidecar
after a v3 write; `flow_v.sh`): today `migrate` hydrates from the live database; the unique row survives, header v4,
`list` shows 3 tasks. Under D the same state is the dangerous one (section 5).

P2 run alone (`flow_p2.sh`; a v3 teammate pushes a row, I pull with a v3 database and the new binary): `migrate` goes
database-only; `strk dump` exits 0 and prints nothing; the header becomes `schema_version=4 tasks=2`, the pulled v3
row is gone from the working tree, `git show HEAD:.selftracked/dump.sql` still reads v3 with 3 tasks; `verify`
exits 0. P2 and the row reversion are one act. Recoverable from git; the team binding is silent.

## 4. Option D prototype: criteria, then results

Prototype: a copy at `b07553a` with a patch script applied (scratch, not committed). `migrate` on an older database
refuses unless the tracked dump matches the sidecar; if it does, it rebuilds the database from the tracked dump through
`load`'s own `land` (which prints load's discard count) and the existing branch-(5) re-dump finishes. Deleted:
`runMigration`, `rebuildCurrent`, `rebuildError`, `swapAndRelease`, `restoreMark`, `acquireExclusive`, `loserOutcome`,
`finishMigration`, the negative-mark arm of the gate. `HydrateCorpus` could NOT be deleted: `load`'s discard summary for an
older local database still reads the old database through it (`internal/load/verb.go:459`).

Written before the first run, D is refuted if: R1 flow (v) loses the unique row with no printed count and no copy; R2
flow (i) or (iii) fails or is worse for a user whose database holds nothing unique; R3 net production lines removed are
under a quarter of the migrate package's 754 (`gate.go` 562, `verb.go` 144, `cligate.go` 48) or the new code is over half
of what is removed; R4 any existing test fails for a reason that is not a deliberately dropped obligation.

Results (observed):
- R1, first build (the rebuild ran with `load`'s stderr muted): FLOW (v) LOST THE ROW. `migrate` exit 0, `list` shows 2
  tasks, no count, no copy. Refuted as built. Second build, D' (load's count printed, the old file copied to
  `db.sqlite.v3.aside`, which `.selftracked/.gitignore` covers by `/db.sqlite*`): `migrate` prints "discarding 2 local row(s)
  the tracked dump lacks or holds differently: tasks 1, events 1" and "the schema v3 database is kept as ...aside"; exit 0;
  `list` shows 2 tasks. The row is gone from the live database; it is on disk in a file no strk verb reads (inferred:
  recovering it needs the old binary, or `sqlite3`; not exercised). Not refuted by R1's wording, and worse than today for
  this one state (today `list` shows 3 tasks).
- R2: flow (iii) identical to today (same lines, header v4, second `migrate` "nothing to migrate"). Flow (i): `migrate`
  exit 2 `migrate-needs-matching-dump`, text names `load --force`; `prime`, `list`, `dump`, `verify` all stay refused
  `needs-migration`; `load --force` then prints "discarding nothing ..." and lands bob's row (observed, same final state as
  today's variant b, one command fewer). Flow (ii): `migrate` refused the same way; `load --force` counts "tasks 1, events 1"
  as today. P2 (`strk dump` raising the dump) cannot happen: `dump` stays refused. Not refuted; two costs: `prime` (the
  session-start read) is refused until the user acts, where today it prints the divergence narrative; and the refusal text of
  the other verbs still says "migrate migrates the database and leaves the tracked dump as it is" (stale in the prototype).
- R3: gate.go 562 -> 317 (-245 +1), verb.go +41, load/verb.go +15: net -189 of 754 (25.1%), a half line above the
  threshold. Not in the prototype, inferred from the code read: the negative-mark refusal in `internal/verb/pipeline.go:105-117`
  (~13 lines), the `migrated-database-only` branch of `report` (`internal/migrate/verb.go:108-113`), a few lines of spec;
  that would put it near 30 %. Test lines of `internal/migrate/gate_test.go` for the removed behaviour: 13 tests, 401 lines
  of 1,102 (the prototype deleted 4 of them, 173 lines, because they no longer compile, and 9 more fail).
- R4: `go test ./...` in the prototype: 10 failures, nothing else red (43 s). Nine in `internal/migrate`
  (`TestGateMigratesABehindDatabase`, `TestGateRefusesRowsTheCurrentSchemaRefuses`, `TestGateStaysDBSideWhenDiverged`,
  `TestGateStaysDBSideWhenTheDumpIsMissing`, `TestTheSwapIsJournalledAsAFileWrite`, `TestGateRefusesAnInterruptedMigration`,
  `TestPrimeRefusesAndMigrateMigrates`, `TestGateIsIdempotentAfterAMigration`, `TestMigrationCommutesAcrossSources`) and one in
  `test/migration` (`TestMigrateOfAPopulatedOlderDatabase`, v1/v2/v3). Reasons, from the failure lines: the diverged /
  dump-missing database-only outcome (2), the negative mark (1; in `test/migration` the same, the mark arm now reads
  `no-transform`), the live-versus-dump source commutativity (1), DB-source row refusal code `refused` (1): deliberately
  dropped obligations. The other four drive the migration through `Gate` with the white-box synthetic version seam
  (`currentVersion` in `internal/migrate/gate.go`), which does not reach `load`'s own version, so they fail on shape and
  would be rewritten at the CLI level (`TestPrimeRefusesAndMigrateMigrates` exits 2 after printing "discarding nothing"
  because the seam's v5 is not load's v4). I did not rewrite them, so "no regression" is established for the rest of
  the suite and for the corpus (`TestGoldenCorpusMigratesToTheFrozenExpectedDump`, `TestMigrationCommutesAcrossTheCorpus`,
  the populated-database `migrate` up to the mark step: all pass), not for those four behaviours. Not run: `make gates`
  (lint, spec-quote and copy checks).

## 5. The options, measured

P1 reachability (inferred from `internal/migrate/gate.go:403-416`, observed by the critic round): the process must die after
the mark's COMMIT and before the rename, i.e. across two `Close` calls; the 4.6 s the one journalled migrate took is spent
before the mark, under the lock, where a kill leaves the file unmarked and plainly re-runnable. Old rows stay in the marked
file; `load --force` replaces it, and counts what it discards (the existing test `TestLoadForceCountsWhatAnOlderLocalDatabaseHolds`
exercises a marked file). Without a concurrent write or pull the tracked dump holds those rows, so the loss is nil.

P2 and P3 are one state: a database older than the binary beside a tracked dump that is not the one the sidecar records.
In practice this is: a teammate bumped and pushed, or any pull of a dump that moved, while this database is older.

| | P1 | P2 | P3 | cost / what it keeps |
|---|---|---|---|---|
| A document | stays | stays | stays | zero code; spec and contract gain accepted-risk sentences |
| B patch | `migrate` un-marks (`restoreMark`, `gate.go:441`) and re-runs: ~5 lines plus a test; the race with a swap still in flight is not tested | `dump` prints the consequence: a new sentence in a write verb's output, a changed `--json`/stdout of a shipped verb | the safe-load test must compare across versions: parse and migrate each candidate blob (`load.parseAndMigrate`, `internal/load/verb.go:285`) and serialize at v4 before the byte compare; one pass per DISTINCT blob; ~40-60 lines plus tests, not prototyped, cost on a large history not measured | keeps every current path |
| C remove safe load | stays | stays | the sentence is always the two-way choice | removes `safeload.go` (119), the `safe_load` field and sentence code in `prime.go` (~27 lines) and `pipeline.go` (~43), 3 hook lines, ~6 contract lines, ~30 spec lines, tests (`test/surface/safe_load_test.go` 228, a hook case, a prime test row); one `--json` field (`safe_load`). Brings back, for EVERY divergence after a pull, the friction `a-divergence-names-the-safe-load` removed (its rationale) |
| D live source out | gone (nothing writes a mark) | gone (`dump` refused until `load`) | gone (no database-only state; the user is sent to `load --force`, which prints "discarding nothing") | -189 net production lines (25 %), ~400 test lines rewritten or dropped; flow (v) loses a row from the live database (D' keeps a copy) |
| E drop v1-v3 transforms | untouched | untouched | untouched | see below; reduces what must be right at the first bump |

Option E, measured: `git tag` prints nothing; `internal/schema/schema.go:33-38` says versions 1, 2 and 3 were never in a
release and only 4 has a `since` (0.1.0). Files: `steps_v1.go` 134, `steps_v2.go` 150, `steps_v3.go` 69, `ddl_v1..v3.sql` 1,001,
`steps_test.go` 316, `steps_v2_test.go` 111, `frozen_ddl_test.go` 38, corpora `test/migration/testdata/v{1,2,3}` (about 3,400 lines);
`steps.go` stays (the chain machine) and a v4 step is written at the next bump. No code reads an old dump out of git to parse it
(`grep` of non-test `git show|cat-file|log` calls: only `safeload.go:47` byte comparison, `import_dates.go`, `rules_fs.go:769`), so
the history of this repository's own dumps does not need the transforms; reading one by hand means `git show <sha>:... >
dump.sql` and `load`, which needs them. Who holds a v1-v3 database or dump (this repository's own tracker was moved to v4 on
2026-10-10; any other adopter checkout) only the owner knows. `no-transform` ("one older than any shipped version",
`docs/v0-spec.md` §8.6, the migrate arm's floor) already names the refusal such a holder would get. E removes none of
P1-P3's mechanism: it only makes the first reachable exposure the v4 -> v5 bump, not a v1-v3 holder's.

Timing (inferred from the above): with no tag and 0.1.0 the only release, a database older than the binary can exist today only
for holders of v1-v3. The exposure to P1-P3 for adopters starts at the first schema bump after the release; four versions
in the first three months of this repository's history (section 2) says the cadence before the release, not after.

## 6. The flows, option by option (observed unless marked)

| flow | today | B | C | D |
|---|---|---|---|---|
| (i) teammate bumped, mine older, nothing unique | `list` refused; `migrate` "database only"; `prime` two-way choice (no `safe_load`); `load --force` correct, `dump` reverts bob's row | `prime` names `load --force` (inferred) | same as today | `migrate` refused -> `load --force` ("discarding nothing") |
| (ii) same, one uncommitted row | same; `load --force` counts "tasks 1, events 1"; row only in the stash | same | same | refused -> `load --force` counts; same loss unless the user ran the old binary's `dump` first |
| (iii) upgrade first, nobody bumped | `migrate` re-dumps, header v4 | same | same | same (observed) |
| (iv) kill in the mark window | refused `migration-interrupted`; `load --force` (not run, see 9) | `migrate` finishes (inferred) | same | no mark exists |
| (v) crash between COMMIT and dump, then upgrade | `migrate` keeps the row (observed) | same | same | row removed from the live db, kept in `.aside` (D'), `list` shows 2 of 3 |

## 7. What each option overturns

- B changes §6.2's `dump` row and §8.4/§8.6 text only; it supersedes nothing. A new stdout line of `dump` is a shipped output
  (the owner's scope, `.claude/CLAUDE.md` "Decision forks").
- C reverses amendment `a-divergence-names-the-safe-load` (openspec/changes/a-divergence-names-the-safe-load/proposal.md; evidence
  `docs/research/2026-10-02-adoption-friction-group-a-git-and-team.md` finding 2: after a pull every commit is refused though one
  side holds nothing); it removes a public `--json` field; spec §8.4 (spec lines near 4019-4030), §11.1 (5354), §9's hook
  (4841), `PROMPT.md` "When `prime` reports `safe_load`".
- D reverses `a-schema-bump-is-an-explicit-act`'s keeping of the live-database source (proposal decision 1: "does what the
  gate's migrate arm did"), the lock/mark paragraph of §8.6 (spec 4283-4300) and amendments `migration-gate-mechanics` and
  `migration-gate-edge-cases-are-stated` (the persisting mark, the restore); §8.6's "hydrate rows (from the live DB, or from an
  old dump ...) same engine, two sources" and the commutativity CI line become one source; and §8.3's "The DB is the local
  truth" for the one act of migrating (the dump becomes the truth). Why the live source was chosen:
  `docs/research/2026-07-18-db-migrations.md` lines 292-294 ("Old live DB (normal upgrade: user installs new release, runs any
  verb)"), written when the upgrade was automatic at the first verb; the 2026-10-02 finding then made it explicit (`migrate`),
  after which the live source's reason (an upgrade that runs inside whatever verb comes first, with no stop) no longer applies
  to a user-typed verb (inferred; the document does not say this). The same research (lines 148-168) already says the interchange
  file, not the database, is the migration medium that works in beads' case, and treats the database as fossil's rebuildable
  derivative; D follows that reading, while §8.3 keeps the database "the local truth".
- E reverses nothing ruled; it touches the `no-transform` floor text and the golden corpus requirement ("one dump per historical
  schema version", §8.6 CI line, "tracked artefact from v2 on").

## 8. How other tools do it

From `docs/research` (cited there with URLs): Fossil keeps durable artifacts and a derived cache and `fossil rebuild` after a
binary upgrade recomputes the cache; "forgetting it fails loudly and loses nothing durable" (`2026-07-18-db-migrations.md` line
421-425, 148-160): the nearest model to D, with the difference that here the derived database can briefly hold a row the durable file
does not (§8.3). beads, same architecture: its documented recovery is export, init fresh, import (lines 170-182), i.e. the
interchange file as the medium; non-automatic migration produced broken installs. jj upgrades a store local to the clone
automatically with a notice; Terraform refuses to let a read update shared state
(`2026-10-02-adoption-friction-group-b-binary-and-schema.md` lines 66-70): the reason `migrate` is explicit. Git's index and
commit-graph (from memory, not in the repository's research): derived files, deleted and rebuilt on any format mismatch with no
migration code. Nothing in the research addresses a derived store that is "the local truth" for a short window; that part is
selftracked's own.

## 9. Not verified

- bears: flow (iv) was NOT run: the environment denied the command that writes a negative `user_version` into a scratch
  database. P1's frequency rests on the code reading of the window and the critic round's runs, not on my reproduction.
- bears: option B's three patches were not prototyped; the cross-version safe-load cost on a long history and the un-mark race
  with a swap still in flight are unmeasured.
- bears: the four gate-seam failures of the D prototype were not rewritten at the CLI level, so those four behaviours (journalled
  `wrote_file`, idempotence, prime refusal then migrate, row refusal text) are unconfirmed under D.
- D'' (refuse rather than discard when the database holds rows the dump lacks, using the count `load` already computes) was
  not built; whether it removes flow (v)'s loss without a live source is inferred.
- `make gates`, a test run with hooks enabled in the scratch repositories, Windows and file-sync (cloud-drive) behaviour.
- Who holds v1-v3 databases or dumps, and the real post-release bump cadence: only the owner knows.
- The repository advanced by one commit (`7305658`, tests only) while this ran; binaries and the prototype are at `b07553a`.

Noticed, out of scope: the stale refusal text under D; `migrate` on a fresh clone creates the database while reporting
"nothing to migrate" (outcome document, MB-7).

## 10. The attack: corrections and further options

A second agent re-ran the flows and built six more variants on copies at `7305658`. Marked [re-run] where the main
session repeated the command and saw the same result.

**Corrections to the sections above**
- **D loses a row for good**, which sections 4-7 miss [re-run]. State: an uncommitted write, the dump reset by `git
  checkout`, a pull of a newer-schema dump, the upgrade. `migrate`, `dump` and `list` are refused, `load --force` discards
  the row, and the `.aside` copy is not made, because only `migrate` makes it. Today's `migrate` in that state exits 0
  and shows the row [re-run]. The "database only" outcome is what keeps it reachable.
- **P1 was measured without writing a mark by hand**: 250 SIGKILLs at random moments over `migrate` of a 500-task
  version-3 tracker. 229 landed, none left the negative mark, all 229 re-ran to 500 tasks (an upper bound of about 1.3 %
  per killed `migrate`). Not repeated by the main session.
- **P3 depends on how the teammate commits.** Where the bump is committed on its own, as `migrate` instructs, and is
  pulled before any further tracker commit, no divergence is reported [re-run]. P3 appears once a row follows the bump;
  flow (i) puts both in one commit and shows the worst case.
- **The old transforms have cost no repair work**: each of `steps_v1.go`, `steps_v2.go`, `steps_v3.go` and the three
  `ddl_v*.sql` has one commit, its creation [re-run].

**A state neither the round nor the first pass named**, independent of any schema change [re-run]: `load --force`, then the
earlier `db.sqlite` put back by hand. `load` has moved the sidecar, so the old database passes for current:
`dump_divergence` is false and the next write removes the teammate's rows from the working dump. They stay in `HEAD`.
Deleting `dump.hash` together with the copy-back makes the divergence visible (attack run). The interrupted-migration
refusal advises the copy (`internal/migrate/gate.go:176-178`) and does not say this.

**Further options**

| option | effect | result |
|---|---|---|
| E, all of v1-v3 dropped | -973 production lines, 354 of them Go | 706 of this repository's 723 dump commits no longer load; `serializeLocal` and `readLocal` lose all test coverage; a bump saves three generated files of about 515 lines |
| E, only v3 to v4 kept | -685 production lines, 285 of them Go | 544 of 723 no longer load; coverage unchanged; a bump saves two such files |
| F, no "database only" outcome | -28 +12 lines | strands the row of the state above: no `strk` command reads it, and the one named exit destroys it [re-run] |
| G, no migration code until the first post-release bump | about -1,780 lines, E included | a later binary can still migrate a tracker made by it; the code has to be rebuilt at that bump |
| H, plain `load` prints what `--force` would discard | +8 lines | cannot replace the safe-load test: it reports a loss when a teammate only edited a row [re-run], and 81 % of the steps between this repository's dump commits change or remove a row |
| K, `load --force` keeps the replaced database | +8 lines | makes the one permanent loss undoable, if the undo also deletes `dump.hash` |
| L, the safe-load test also reads the last 200 dump commits | +4 lines | removes P3 where the bump was committed on its own; changes what `safe_load` may hold |

## 11. What the evidence supports

Keep the behaviour, add nothing, remove nothing now. No migration path lost a row for good by itself; permanent loss
needs an uncommitted write, its dump reset, and `load --force`, which prints the count. Each removal that would simplify
the logic (D, F) strands or loses a row kept today; the removal that is safe for released users (E) takes out code that
has needed no repair. P1-P3 need a schema bump: after the release they start at version 5, so K, L and the cost of the old
transforms are best weighed when version 5 is proposed, against that change.

The strongest argument against: at that bump teammates will meet a confusing choice guarded by a sentence, while this
project prefers mechanical guards. The ruling is the owner's and is not made here.

Not checked: Windows, cloud-synchronised folders, concurrent `load` and `migrate`, the full test suites of G and L, and whether
anyone holds a version 1-3 tracker.
