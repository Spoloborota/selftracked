# Critic round #366 — the round #352 residue code: outcome

Date: 2026-09-28 (opened 2026-09-27). Object: three commits reviewed as
one change set — `7fc6bf2` (#362: the journal off marker read with
`os.Lstat`, any entry counting; #363: one sub resolution, `subOf`, in
`internal/cli/corr.go`; #359: this repository's own SessionStart command
gains the scaffold template's hooks-active detector), `5eb269d` (#357: the
`telemetry` case in `internal/migrate/cligate.go` and two tests in
`internal/migrate/gate_test.go`) and `f85b0c0` (#365: `epic close`'s
condition (4) names a parked blocker's way out, with a test). The tracker
files are not object. Pin `f85b0c0`. Read against `docs/v0-spec.md` at
revision 3.156 (§6.1, §6.2's `epic` row, §6.4 condition (4), §8.6, §11.1,
§11.4, §16) and against
`openspec/changes/the-telemetry-verb-never-migrates/proposal.md`. Mode
`impl`, review tier FULL (the dispatcher's gate, a hook and the journal
writer's switch, per `.claude/critic-lenses.md` §0). The owner added #365
to the object before the round, so its code landed first, and signed the
round contract's Non-Goals, lens panel and stopping rule live, with
sanction for the orchestrator's batch commits. The critic-ledger plugin
copy used was the installed snapshot `0.4.0-dev.20260921.9afbee3`. Run id
`2026-09-27-232400-366-telemetry-residue`; no round telemetry.

## What the round did

Six lenses, one `sonnet` critic each: the version gate (G), the
dispatcher refactor and `epic close` condition (4) (D), the switches and
the SessionStart hook (M), conformance to the applied amendment and the
template (A), empirics — commands for executors (E), and security-and-leak
(S, the declared security lens). Four questions went to the critics as
questions, not findings (below).

Before adjudication, five fresh executors ran the critics' commands on
scratch copies, against binaries built from the pin: every `telemetry`
sub against a newer tracked dump; the `hook` sub's test with
`STRK_CORRELATION=1` and an open, unfed stdin; the off marker as a
directory, a dangling link and a link to a file; the journal directory
at mode 0000; `telemetry on` over a non-empty directory at the marker's
name; `epic close` and `epic dissolve` on one fixture; the SessionStart
command under `sh` in a fresh clone and in a clone with
`core.hooksPath` set; a 96 MB executable pre-commit hook; and three
mutation probes, one per hunk that carries behaviour.

The critics raised 18 findings (0 blocker, 7 major, 11 minor). The fixer
noticed nothing beside its batch. Of the 18 rows:

| Terminal status | Rows | Ids |
|---|---|---|
| verified-landed | 1 | A-1 |
| refuted-with-reason | 14 | G-1, G-2, G-3, D-1, D-2, M-1, E-1, E-2, E-3, E-4, E-5, E-6, E-7, S-1 |
| out-of-scope-by-contract | 3 | M-2 and E-8 (NG-3), S-2 (NG-4) |

One fix batch, committed by the orchestrator after `make gates` and
`make lint` exited 0 and the row's criterion printed its target:

- `6b3c1ad` (B1: A-1). The proposal's Status said a test pins that a
  `telemetry` sub "neither opens nor migrates" a database behind schema.
  The test itself states that a sub which opened the database and
  swallowed the error would still pass. The Status now says what the test
  pins — no sub migrates the database, and a sub that opens it and
  reports the failure is caught — and names that bound.

One verification pass, a fresh `sonnet` verifier that was not shown the
fixer's report: 1 LANDED, 0 PARTIAL, 0 NOT LANDED, no new finding, 2 of 2
deleted lines judged. The rework share was 0.19 % (6 changed lines over
the 3,243 lines of the eight object files at the pin), under the full
re-inspection threshold. The profile was F (1 confirmed finding),
no row was ever PARTIAL or NOT LANDED, and so the second pass was skipped
by default. Exit family: clean-streak.

## The four questions

- **Q1 — does any `telemetry` sub open the database?** No sub does:
  reads of `internal/verb/telemetry.go`, `internal/verb/telemetry_hook.go`
  and `internal/telemetry` find no call that opens `db.sqlite`.
  `TestEveryTelemetrySubLeavesTheDatabaseAlone` enumerates the subs from
  the verb, so a new sub is covered. It catches a sub that opens the
  database and reports the failure; a sub that opened it and swallowed
  the error would pass, as the test states (G-1, refuted as a code
  defect; the Status wording is A-1).
- **Q2 — is `subOf` behaviour-preserving?** The critic traced the three
  removed resolutions against `subOf` for no sub, an unknown sub, a
  one-level verb, a two-level verb and a flag before the sub, and found
  the same result in each. A verb without subs is refused at
  registration. An executed probe resolved `duo -x add y` to `(0,false)`.
- **Q3 — the SessionStart detector in this repository.** A fresh clone
  warned; a clone with `core.hooksPath` set to `.selftracked/hooks` was
  silent; both still printed the state. The detector is byte-identical
  to the template's up to the fallback message, which the Goals allow to
  differ. The no-git branch was traced from the code, not executed: the
  probe meant for it ran inside the copy's own repository.
- **Q4 — which entries now read as "journal off"?** Only a dangling link
  is new: `os.Stat` already succeeded on a directory and on a link to an
  existing file. Through the built binary a directory, a dangling link
  and a link to a file all printed `disabled_by` `off`.

## Measured evidence

- Mutation probes: with the `telemetry` case removed from `cligate.go`,
  both new tests fail. With `os.Lstat` put back to `os.Stat`, the
  dangling-link subtest fails and the directory subtest passes. The
  directory subtest pins the ruled "any entry counts" against a
  regular-file test, which would fail it (E-2, refuted). With the
  condition (4) CASE reverted, `TestCloseConditionFourNamesTheParkedWayOut`
  fails.
- Newer dump: `strk telemetry status` against a tracked dump claiming
  `schema_version=99` exits 2 with `needs-newer-binary`.
- The `hook` subtest with `STRK_CORRELATION=1` and an open stdin that
  never delivers input passed in 0.581 s under a 10-second alarm (G-2,
  refuted).
- Oversized hook (S-1): the detector took 1.415 s on a 96,000,000-byte
  executable pre-commit hook and 0.026 s on a one-line one.
- Wording (E-8): for one unparked IN-REVIEW task, `epic close` printed
  `(4) task #900002 (IN-REVIEW) is homed here` and `epic dissolve`
  printed `task #900002 is IN-REVIEW and homed here`. Both printed the
  parked task as `is parked here — unpark it or edit --detach`.

## Security-class rows

S-1 and S-2 were raised by the security lens. S-2 (the detector's two
`grep -e` patterns quoted inconsistently) was declassed in writing: a
literal with no shell metacharacter carries no security content. It
closed under NG-4. S-1 (the detector's read of the pre-commit hook has
no size bound) was refuted. The file is the clone's own pre-commit
hook, whose author already runs code on every commit, and the cost is
linear and bounded by the file. The detector is the one §11.1 prints
and the template has shipped since `79352ca`. A blind re-check by a
fresh agent, not shown the ruling, found that S-1 holds at minor severity
and that no Non-Goal covers it wholly. The disagreement went to the
owner, who ruled refute and signed on 2026-09-28.

## For the owner: triage candidates

Filed on the owner's word as NEEDS-TRIAGE tasks with no epic:

- #367 (M-2, NG-3): `strk telemetry on` exits 2 with "directory not
  empty" when a non-empty directory sits at the off marker's name, and
  the journal stays off.
- #368 (M-1, refuted, logged): with the journal directory at mode 0000,
  `telemetry status` prints `enabled` true and `writable` false after the
  off marker was set. No record is written.
- #369 (E-8, NG-3): `epic close` and `epic dissolve` word the same
  unparked blocker differently (above).

`spec-delta-candidate`: none.

## Corrections this round made

- A-1: the proposal's Status now states the test's bound (batch B1).
- The round contract's object line said #365 takes "the same CASE"
  `dissolveBlockers` uses. Only the parked branch is shared, as
  `f85b0c0`'s message says; the unparked line keeps close's own wording
  (E-4, refuted).

## Gates

`make gates` exit 0 and `make lint` exit 0 at `f85b0c0` and again at
`6b3c1ad`; `strk prime` exit 0 after each.

## Limits of this round

- The behind-schema case was not rebuilt through the built binary: the
  executor could not run `sqlite3` to lower a fixture's `user_version`.
  `TestEveryTelemetrySubLeavesTheDatabaseAlone` covers that case through
  the dispatcher and fails without the case.
- Claude Code's own execution of the SessionStart command was not
  exercised (NG-5). The command ran under `sh` in throwaway clones.
- Symlink and marker behaviour ran on macOS (darwin) only. Linux and
  Windows are exercised by CI after a push, which is the owner's act.
