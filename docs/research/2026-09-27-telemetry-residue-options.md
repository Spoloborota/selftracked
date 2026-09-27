# Telemetry epic residue after round #352: options for #356-#363 and S4

Date: 2026-09-27. Scope: the open tasks the combined critic round #352
left in epic `telemetry` (its outcome document,
`docs/research/2026-09-27-352-critic-round-outcome.md`, sections "The four
questions" and "For the owner"), the cap-trip sentinel task #356, and the
home of story S4, which blocks the epic's close. Each question is worked
out against the code and the spec as they stand at `1ce8089`; every
claim is cited `file:line`. Numbers about the journal are
file sizes measured on 2026-09-27, never record contents.

Summary of where each question landed:

| Task | Question | Outcome |
|---|---|---|
| #357 | `telemetry hook` and the §8.6 version gate | trade-off; recommend option C (the verb never migrates) |
| #358 | journal a refused `telemetry hook` call? | dissolves to "keep the exception"; one optional LIGHT wording fix |
| #359 | the hooks-active detector in this repository's own settings | small local choice; recommend adding it |
| #360 | `criterion` and `link` in the `touched` vocabulary | trade-off; recommend deciding with #355's data |
| #356 | the cap-trip sentinel | trade-off; recommend deferring behind #355 |
| #361 | incomplete file lists in two applied proposals' Status | dissolves: no correction |
| #362 | the journal `off` marker follows a link | dissolves to one option: `Lstat`, any entry counts |
| #363 | two copies of sub resolution in `internal/cli/corr.go` | refactor, no fork |
| S4 | where the deferred aggregate layer lives when the epic closes | recommend a new BACKLOG epic |

Every code change above is a FULL-tier object (`.claude/critic-lenses.md`
§0: code), so the code items are meant to ride one combined FULL round.

## #357 — `telemetry hook` passes the version gate

**Facts.** The dispatcher runs the gate for every verb, keyed by verb name
(`internal/cli/dispatch.go:213`), as §8.6 requires ("Every verb — read
verbs included — begins with the version gate", `docs/v0-spec.md:3734`).
`CLIGate` gives two verbs a mode: `prime` skips the newer-dump refusal and
`load` skips the migration arm (`internal/migrate/cligate.go:19`, `:24`).
Neither is exempt from the gate itself, so "exempt like prime and load"
has no precedent. With `SkipMigration`, the gate still checks the
tracked dump's header, then returns without opening the database
(`internal/migrate/gate.go:93-99`). No `telemetry` sub opens the database
(`internal/verb/telemetry.go:26-29`). Therefore everything the hook does
to the database today, it does through the gate: open it, compare
versions, and, behind schema, migrate.

Two consequences of migrating inside the hook:

- The migration notice goes to stderr (`internal/migrate/cligate.go:38`),
  and the settings command discards the hook's stderr
  (`docs/v0-spec.md:4825-4826`, `2>/dev/null`). A migration the hook
  performs is announced to nobody, and the agent's own command that
  follows finds the database already migrated.
- A kill by the 5-second timeout between the migration's commit and its
  rename leaves the `-K` mark, and then every verb but `load` refuses exit
  2 until a retry or `load --force` (`docs/v0-spec.md:3786-3789`,
  `internal/migrate/gate.go:117-119`). The window is narrow: a kill before
  the commit rolls back, and the next verb migrates again. It is
  reachable only on the first `strk` call after a binary upgrade.

**Options.**
- A. Keep the gate as today: no change. The costs are the two
  consequences above and 0.006 s per hook call (outcome document, Q2).
- B. Exempt the verb from the gate entirely. This removes the
  forward-only newer-dump refusal as well, which the hook does not need
  but which costs it nothing, and it contradicts §8.6's "every verb" more
  than C does.
- C. Give the `telemetry` verb `load`'s mode: the newer-dump check stays,
  and the migration arm and the database open go. The reason is the one
  `load` already carries: comparison (ii) has no subject in a verb that
  never uses the database. The mode is keyed by verb name, so it applies
  to every `telemetry` sub, and each of them is database-free by the
  fact above.

**Assessment.** Not forced: A is legal and safe from data loss.
Recommendation C: it is a one-case change in `CLIGate` plus a test. The
first post-upgrade migration then happens in a verb whose stderr someone
reads. §8.6 needs a clause naming the mode for `telemetry`, and §11.4 needs
a pointer to it, in a FULL-class amendment (code and tests,
`openspec/README.md` "Size class").

## #358 — a refused `telemetry hook` call leaves no record

**Facts.** The exception is set as soon as the sub resolves
(`internal/cli/dispatch.go:197`), so it covers the whole invocation, the
version-gate refusal at `:213` included. §6.1 states its reason as "which
would double every correlated call" (`docs/v0-spec.md:2863-2866`). The
settings command passes no argument (`docs/v0-spec.md:4825-4826`), and the
sub's help says "it is never invoked by hand"
(`internal/verb/help_session.go:124-125`). A usage refusal can therefore
come only from a call outside the shipped contract. The only refusal the
shipped path can meet is the version gate. That same gate then refuses
the agent's own following call too, which is journalled like any other
refusal.

**Options.** A: keep the exception whole. B: journal a refused hook
call.

**Assessment.** It dissolves toward A. Under B, the one reachable refusal
would add a second record for every correlated call in the newer-dump
state. That is the doubling the exception exists to prevent, and the
agent's own refused call already records the condition. B's only other
yield is hand calls, which the contract rules out. If C is taken for
#357, the gate refusal stays reachable (the newer-dump check remains),
so the reasoning holds either way. What remains is the stated reason,
which covers less than the rule does. An optional LIGHT wording fix
would give the reason as "it is never invoked by hand, and journalling
it would double every correlated call". That changes no rule, so it
needs no round (`.claude/critic-lenses.md` §0).

## #359 — the hooks-active detector in this repository's own settings

**Facts.** The scaffold template's SessionStart command warns when the
clone's pre-commit hook does not reach the tracker's gate
(`internal/scaffold/templates/claude_settings.json:13`). This
repository's own command carries the caller export only
(`.claude/settings.json:15`), as the S7 proposal's Status lists
(`openspec/changes/the-journal-record-names-its-shape/proposal.md:331`).
That Status line describes what the application changed; no rule forbids
the detector here. The gates that call this file "the pair that must stay
unguarded" (`scripts/check-installed-copies.sh:108-114`) mean that no
byte-equality gate compares it with the template. It is local
configuration and legitimately different. They do not mean a guard
clause may not appear in it. Run in this clone, the detector's test is
silent, because the local pre-commit hook chains the tracker's hook
(command run 2026-09-27: `SILENT`). In a fresh clone, with no local
hook, it would warn.

**Options.** A: add the detector to this repository's command. B: leave
it as it is.

**Assessment.** No spec text is touched either way. A costs one line in a
tracked settings file. It pays off in the one situation it exists for: a
fresh clone of this repository, for instance a checkout moved out of the
synced folder (#346), where the local hook would have to be re-created.
The edit is a hook (FULL tier), so it would ride the combined round.
Recommendation A. It is an owner call only because S7's Status recorded
the narrower scope.

## #360 — `criterion` and `link` in the `touched` vocabulary

**Facts.** §6.1 draws `t` "from the closed set" of eight types, including
`criterion` and `link` (`docs/v0-spec.md:2900-2902`). `touched` is
derived from the invocation's events rows alone
(`internal/verb/telemetry.go:440-456`), and `touchedOf` has no arm
producing either type (`internal/verb/telemetry.go:467-486`). A criteria
event's entity is its epic (`internal/verb/criteria.go:252`). A link
event's entity is the link's target (`internal/verb/artifacts.go:275`).
A `rel add` event's entity is its `from` task only
(`internal/verb/relations.go:143`). §4 has no identifier form for a
criterion or a link (`docs/v0-spec.md:2111-2119`). The S7 test checks
membership only, not coverage (`internal/verb/journal_shape_test.go:63-68`).

**Options.**
- A. Drop the two types from §6.1, `record.go` and the test. This is
  code, so it is FULL class, however small.
- B. Emit them. This needs new §4 identifier forms first, the largest
  option.
- C. Keep text and code as they are. A closed set is an upper bound, so
  there is no contradiction.
- D. A form the research brief did not list: drop the two unused types,
  and let `link` also list its artifact (type `artifact`, which has a §4
  form) and `rel add`/`rel rm` list both tasks. This needs no new
  grammar, but it needs a publish path beside the events rows, because
  the events model carries one entity per row.

**Assessment.** A genuine trade-off, but a cheap one to postpone. What
`touched` must carry depends on what the second journal analysis (#355,
not before 2026-10-04) asks of it: per-entity views would want D, and no
use would favour A or C. Recommendation: decide with #355's data. Until
then C holds at no cost.

## #356 — the cap-trip sentinel

**Facts.** Past the 8 MiB per-file cap the writer drops records silently
(`internal/telemetry/storage.go:93-97`). `telemetry status` reports only
whether today's file is capped now (`internal/telemetry/storage.go:319-323`,
`:680-683`); nothing is kept across rotation. The sentinel was proposed
as the in-journal trace of a drop
(`docs/research/2026-09-14-journal-logging-problems.md:103-105`). It was
moved to S7 as a record-shape change
(`docs/research/2026-09-15-journal-storage-integrity-options.md:192-197`),
and S7 never took it up. A sentinel is not an invocation record, so it
would carve an exception into §6.1's "one wide record per invocation".
That makes it a structural, FULL-class amendment. In this repository the
largest day so far holds 1,411,744 bytes uncompressed (16.8 % of the cap;
the day of 2026-09-15, `gzip -l`).
A capped day stays visible after the fact by its file size alone.

**Options.** A: implement. B: dissolve as covered by `status`. This is
contradicted: `status` keeps nothing across a day. C: defer behind #355,
which can measure per-day sizes against the cap.

**Assessment.** A trade-off between A and C. Recommendation C: park #356
until #355. A parked task still blocks the epic's close (condition 4
of `epic close`), so the epic closes only after #356 is settled either
way. If no day of real use comes near the cap, #356 dissolves on
that evidence. Otherwise it becomes one §6.1 amendment, together with
#360 if that one moves too.

## #361 — incomplete Status file lists in the S7 and S8 proposals

**Facts.** The complete lists are recorded in the round's outcome
document (`docs/research/2026-09-27-352-critic-round-outcome.md:143-147`).
The S7 proposal is 16,366 bytes against the 16,384-byte FULL ceiling
(`wc -c`), so it cannot hold the full list. No rule, gate or tier choice
reads a Status file list: both proposals were already FULL, the highest
tier.

**Assessment.** It dissolves: no correction. The tracked record of the
full lists already exists.

## #362 — the journal `off` marker follows a link

**Facts.** The `off` marker is read with `os.Stat`
(`internal/telemetry/switches.go:52-56`); the correlation marker with
`os.Lstat` and a regular-file test (`:116-120`). A probe on 2026-09-27
showed two things. A dangling link named `off` reads as absent under
`os.Stat`, so the journal stays on, and as present under `os.Lstat`. A
directory named `off` is present under `os.Lstat` but not a regular file.

**Assessment.** It dissolves to one option. Both switches should fail
toward not recording. That is why the correlation switch, an "on"
switch, demands a regular file. For an "off" switch the same principle
forces the opposite test: any entry, of any type, counts as off.
Aligning with the correlation marker (`Lstat` plus a regular-file test)
would turn a directory or a link named `off` into "journal on", the
wrong direction. The fix is `os.Lstat` with no type test, plus a test
for the dangling link. No spec text names how the marker is read. This
is code (FULL tier) and rides the combined round.

## #363 — sub resolution kept in two places

A refactor with no fork: one shared helper for `subFlagSet` and
`PositionalsEnd` in `internal/cli/corr.go`, both already pinned by
`internal/cli/xcorr_test.go`. It rides the combined round after the
rulings above land.

## S4 — the deferred aggregate layer and the epic's close

**Facts.** `epic close` refuses unless every story is DONE or DISSOLVED
and no open task is homed in the epic (`strk epic close --help`,
conditions 1 and 4), and S4 is PLANNED. The owner's ruling of 2026-09-15 (#327)
keeps S4 deferred until external adopters exist and closes the epic once
the hook work has landed and no further task has appeared. There is no
verb that moves a story between epics. `epic create` opens an epic in
BACKLOG, and epic `prior-alignment` is an existing BACKLOG epic.

**Options.** A: a new BACKLOG epic carrying the aggregate layer as its
first story, and S4 dissolved with a reason naming it. B: dissolve S4
and file a parked task. A parked task in `telemetry` would itself block
the close by condition 4, so it would need another home. C: keep `telemetry` open until adopters exist,
indefinitely.

**Assessment.** Recommendation A. The layer is epic-sized (an export
verb, a redaction test, a report), and A keeps its scope text intact. It
lets `telemetry` close once #355 and the items above are done.
