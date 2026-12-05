# Critic rounds over the invocation journal: outcome

Date: 2026-12-05. Object: stage 3 of the plan of code rounds, the invocation
journal: `internal/telemetry`, `internal/verb/telemetry.go` and the journal's
part of `internal/cli/dispatch.go`, as changed between `6c430bd` and
`63dd9e4`. Two full `critic-ledger` rounds, mode `impl`, ran on two separate
copies of the repository at `63dd9e4`, one after the other, by the owner's
order. Neither copy touched this repository. The fixes of both rounds were
merged into one series of seven patches and applied here.

## What the rounds did

- **Round 1** (run `2026-12-05-005806-invocation-journal`). Four critics
  (journal, conformance, tests, security). 47 rows: 34 upheld, 13 refuted,
  no blocker. Two fix cycles, three verification passes, and a whole-object
  read at the end.
- **Round 2** (run `2026-12-05-031347-invocation-journal`). The same object
  with four fresh critics. 26 rows. Three fix cycles.

In both rounds every fixed row has a criterion command that runs red
without its fix. `make gates` exited 0 on each copy after its last cycle.

## The fixes

What changes for a user of the tracker:

- A free-text flag's value is no longer recorded as typed on any path. The
  rounds found it on three paths: a refusal message that echoed the flag
  parser's text, the tokens after `help` or `--version`, and `--consumes`
  and `--produces`.
- The text form of `strk telemetry tail` writes every rune a terminal would
  obey or swallow as its JSON escape. The line still decodes to the same
  record.
- A call whose output reader has gone (`strk list | head -1`) leaves a
  record. Before, the signal ended the process before the deferred write.
  The record carries exit 141, the status a shell reports for such a call.
- The 180-day retention also holds under an off switch.
- The status probe neither creates nor removes today's file, and it opens
  that file as the writer does.
- `strk telemetry on` names the environment switch that still keeps the
  journal off.
- `prime` records no `stale` count when git could not answer the scan.

The rest is tests that pin the values of record fields, and corrected
comments.

Four small defects the first round left for later are fixed in the same
commit: two comments that described the old cost of a disabled journal or a
removed marker, a help sentence that promised a line only the text form
prints, and a test that did not plant three of the runes the escape covers.
Each of the three clauses is now caught when removed.

## Verification here

- The seven patches apply in order to `8ca701f`, and change nothing outside
  `internal/`.
- `make gates` exited 0 on the series, and exited 0 again after the four
  small fixes.
- A fresh verifier compared the working tree with the patches and with the
  rows of both ledgers before the commit, and passed it. Its checks: the
  tree equals the seven patches plus the four small fixes and nothing else;
  every fixed row of the second round is present by behaviour; the three
  rows the second round left for later (the broken pipe, pruning under an
  off switch, an untested build revision) are already cured by the first
  round's fixes; `go vet` and the tests of the three packages exit 0; no
  verb, flag or exit code is added. It noted two output changes:
  `telemetry on --json` now answers `enabled: false` when an environment
  switch keeps the journal off, and the text form of `tail` escapes runes.
  Both were in the list of fixes the owner ordered included (2026-12-05,
  by meaning: take every fix the rounds passed on), so they are the owner's
  ruling.

## Ruling of the session

Ruled by the session on the owner's delegation (2026-12-05). The record of a
call ended by a broken pipe carries exit 141, which the specification's list
of exit codes (section 6.1: 0, 1, 2) does not name. This is not a deviation
that needs an amendment before the code. The list describes what the binary
returns, and such a process already ended by the signal before the change.
The record's `exit` field is not enumerated in the specification. By the
level rule there, an exit outside the classified ones is `ERROR`. The
specification may name the value when section 6.1 is next amended.

## The owner questions of the rounds

Each was researched by its own agent against the repository's rule "Avoid
over-engineering". The decisive figures were re-run by the session.

1. **Records of the earlier shapes keep free text** (round 1, S-4). Records
   written before record shape 6 (commit `1402963`, 2026-10-09) hold the text
   of free-text flags. No tag or release of the project exists, so no
   adopter can hold such records. Only this machine's gitignored journal
   does, and its last such day expires by the 180-day rule in April 2027.
   Recommended: leave it. Clearing the journal would also remove the
   records the third journal analysis needs.
2. **`telemetry tail --json` prints control runes raw** (round 1, VW-2). This
   is not special to the journal: `list --json` and `show --json` print a
   stored control rune the same way. Section 11.1 of the specification keeps
   `--json` untouched on purpose. Recommended: leave it.
3. **A refused call keeps its extra words as typed** (round 2, S-1). Section
   6.1 prescribes this, and the analysis of guessed syntax reads those
   words. The case the round built, words after a free-text flag's value,
   occurs in none of the about 270 agent usage refusals in this repository's journal. The README
   promises only that a free-text flag's value is never recorded, and that
   holds. Recommended: leave it.
4. **The size of one record is not bounded** (round 2, S-4). The claimed harm
   does not reproduce. A record that starts below the 8 MiB cap is written
   whole, the following ones are dropped and counted, and no line is torn.
   The largest real record is 400,650 bytes, and the busiest day reached
   about 22% of the cap. Ruled by the session: left. Reopen if a real record
   passes about 1 MB or a real day file reports `capped: true`.
5. **A git diagnostic can carry an absolute path** (round 2, S-5, refuted by
   the round). The refutation holds for the probe the round ran, and fails
   for two cases. `GIT_DIR` pointing at a missing directory makes `strk
   uninstall` record git's message with the absolute path. A worktree whose
   `.git` file names a moved directory does the same for `stale`. Both
   reproduce. Section 14 says the journal's own fields never carry an
   absolute path, while the same sentence records a typed positional as
   typed, which may itself be a path. Recommended: leave the code. Correct
   that sentence the next time section 14 is amended, so that it names a
   tool's diagnostic beside typed positionals.

Questions 1, 2, 3 and 5 are of the privacy or security class, so their
dismissal is the owner's. The owner ruled on 2026-12-05, by meaning: all four
are left as they are.

## Amendment candidates

These are left for the next amendment of section 6.1 or 6.2. None is a
defect of the tracker's data.

- `telemetry status` answers `writable: true` on a full disk, because the
  probe section 6.2 prescribes is a zero-length append (round 1 J-4 and C-1,
  round 2 C-2).
- The flag parser's refusal of a malformed boolean value echoes that value
  in the message (round 1, V2-1). A boolean flag carries no free text.
