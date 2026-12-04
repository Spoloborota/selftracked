# Critic round over the migration and the safe load: outcome

Date: 2026-12-04. Object: the code that decides what happens to a user's
database and tracked dump when their schema or content move, as changed
between `6c430bd` and `db73ecd`: fifteen files under `internal/migrate/`,
`internal/load/`, `internal/verb/safeload.go` and
`test/surface/safe_load_test.go` (852 lines added, 139 removed), and three
regions that print its answers, in `internal/verb/pipeline.go`,
`internal/verb/prime.go` and the pre-commit hook template. Mode `impl`,
pin `db73ecd`. The owner signed the round's contract on 2026-12-03: one
round, two fix cycles, two verification passes. Run
`2026-12-04-004513-migrate-and-safe-load`.

## What the round did

Five lenses, one `sonnet` critic each: M migration, D discard and
divergence, C conformance to the specification, T test strength, S security
and leak. M and D had a second independent pass (MB, DB), because the claims
they test are the ones that lose data. The seven critics raised 64 findings
(19 major, 45 minor, no blocker). Their commands were run on scratch copies
before adjudication, which upheld 55 rows (32 distinct defects, 23
duplicates), refuted 6 and closed 3 by the contract.

The fixers, the verifiers and the orchestrator raised 17 more rows, 81 in
all. Each upheld primary has its own criterion command, which failed on the
unfixed code.

## The fixes

First cycle, 51 rows:

- `b8393c9`: `load` of an older dump no longer rewrites the tracked dump
  through a pending skip marker (M-1); `load --force` over an older database
  counts what it discards instead of calling the file unreadable (M-3), reads
  the local side at one instant (D-6) and refuses a locked database instead
  of replacing it uncounted (DB-2); a refusal bounds the dump text it echoes
  (S-1) and the dump is read up to 256 MiB (S-2); an older dump is held to
  its own `meta` rows before it is migrated (DB-4); the hook prints a ref
  name holding `&`, `<` or `>` as it is (S-4).
- `fb8f0c5`: a database whose rows the current rules refuse is told a repair
  that works (C-3); `migrate --json` always carries `from` (C-6); the safe
  load is not recommended where `load` would refuse the tracked dump (D-2);
  a missing `HEAD@{1}` no longer ends the safe-load test (D-3); that test
  never fetches or prompts (S-5).
- `5b0c42b`: tests for the safe-load candidates, the excluded stash, an
  instance in a subdirectory and the discard line (T-2, T-3, T-4, T-14).
- `fc9979d`: the refusal of an interrupted migration calls `load --force`
  the last resort, says what it discards and tells the user to copy the
  database aside first (M-2, where following the old text lost a row); the messages of
  `load`, `migrate` and `prime` state what they know and not a guessed cause
  (M-5, M-6, C-7, C-8, C-9, D-4).

Second cycle, 13 rows:

- `0aec50b`: the two tests and the linter that the first cycle left red
  (T-1, NB-1, NB-9); a ref name outside printable ASCII is escaped (S-3); the
  write verbs, `prime` and `verify` read the tracked dump under the same
  bound (V1-2).
- `13bf24e`: a test of the digest's safe-load sentence (T-5).
- `eb0d6e6`: the agent contract says what to do where `load` would refuse
  the tracked dump (NB-4).

The commits `b8393c9` to `fc9979d` are red on their own: `b8393c9` and
`fc9979d` each reworded a message that a test outside the batch quoted.
That class, `stale-quote`, was closed by running the whole test suite and the
copy checks as a criterion of the batch (CK-1).

## Verification

Pass 1, one fresh `sonnet` verifier over 53 rows with a full re-inspection:
51 landed, 2 partial (T-1 and its duplicate T-11, the red test above), five
findings entered from its report (1 major, 4 minor) and a sixth entered by
the orchestrator as NB-8. Pass 2, another fresh verifier over the 13 rows of
the second cycle: 13 landed, one new minor.

`make gates` exited 0 at `eb0d6e6`. All 36 criteria were run again on a copy
of that commit and passed.

## Outcome

81 rows, all terminal: 64 `verified-landed`, 6 `refuted-with-reason`, 10
`out-of-scope-by-contract`, 1 `refused-user-signed`; nothing frozen, no
residue. The contract's limit of two verification passes was reached and only
the second pass was clean, so the round closed by the stop rule and not by a
streak: exit family residual-risk, ledger closed 2026-12-04.

Every upheld row of the security class was fixed (S-1, S-2, S-3, S-5, V1-2
and its duplicate). S-4 was declassed in writing and fixed. V2-1, a ref name
made of shell metacharacters and printed as it is, was refuted: the name is
shown and never run, and the command the reader is told to run is fixed. A
second agent, blind to that ruling, concluded the same, and the owner signed
on 2026-12-04 that it is not fixed.

Not done: the pass that reads the whole object for contradictions after the
last fix cycle. The two signed passes were spent on the two cycles.

## Effect on published output

`--json` documents now print `&`, `<` and `>` as themselves and not as
unicode escapes (NB-8). Every JSON reader gets the same value; only the
bytes differ.

## Amendment candidates

Each needs a change of the specification, so none was fixed in the round.

- The pre-commit hook's text, which the specification quotes: it promises a
  rewritten dump where `migrate` leaves it alone (M-6), does not know a
  missing dump (D-4), recommends `load --force` without asking whether `load`
  would accept the dump (V1-4, and NB-10 for the agent contract's sentence
  about it), and cuts a ref name at a double quote (V1-3).
- §6.2's `gate skip-mark` row has `load` convert a pending skip marker, §8.4
  and §8.6 have `load` rewrite no tracked file. The code now follows the
  latter for an older dump, and that row does not say so (M-1, NB-2).
- After `migrate` changed only the database, the safe-load test cannot hold,
  because git still carries the older format (MB-6).
- `migrate` could finish a migration that was interrupted, instead of
  refusing it as every verb does (MB-2).
- `strk dump` after a database-only migration raises the tracked dump's
  schema without saying that this binds the team (MB-3).
- `load` and `migrate` running at once: §8.6 calls the gap benign under its
  single-writer axiom; the harm was not reproduced (M-8).
