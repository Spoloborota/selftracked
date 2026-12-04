# Critic round over the verbs and the branch guard: outcome

Date: 2026-12-04. Object: the tracker's verbs and the rest of the Go code
changed between `6c430bd` and `bcb63f0`, without the migration and the load,
which the round of the same day covered
(`docs/research/2026-12-04-migrate-and-safe-load-critic-round-outcome.md`),
and without the invocation journal's own package: 32 non-test Go files (775
lines added, 234 removed), the comments of `internal/schema/ddl.sql`, 31 Go
test files and 7 `.txtar` scripts. Mode `impl`, pin `bcb63f0`. The owner
signed the round's contract on 2026-12-04: one round, four fix cycles. Run
`2026-12-04-162839-verbs-and-branch-guard`.

## What the round did

Five lenses, one `sonnet` critic each: W writes and the branch guard, R reads
and rules, C conformance to the specification, T test strength, S security
and leak. W had a second independent pass (WB). The six critics raised 56
findings (10 major, 46 minor, no blocker). Their commands were run on scratch
copies before adjudication.

The fixers, the verifiers and the orchestrator raised 22 more rows, all
minor, 78 in all. Every row that was fixed has a criterion command, or is a
duplicate of a row that has one.

The owner ruled three times in the round, by meaning:

- the repository's rule "Avoid over-engineering" is senior to the round's
  habit of fixing every true finding: a true finding whose only harm is an
  inconvenience, and whose cure would add code, a check or a message, is
  listed and not fixed (NG-8 below);
- S-2 stays as it is (see Outcome);
- one fix cycle more, the fifth, for missing tests alone.

## The fixes

Nine non-test Go files changed, 48 lines added and 33 removed; the rest is
tests. The program:

- `4afa36d`: the branch guard's refusal cuts a branch name at 512 characters
  and no longer at 40, inside the command it tells the reader to run (WB-3);
  it escapes invisible characters in the names, and `config ls` does so in
  the key's value (S-5); a `git` that
  fails with an error is no longer reported as a detached `HEAD` (W-6); a
  `git` that cannot be started no longer puts its absolute path into the
  refusal and the journal (S-4). The help page of `config set` names its last
  key (C-3).
- `2f21b4d`: a branch name that ends in a no-break space is compared as it is
  (WB-4): with the guard on `main`, a write on `main` plus that character
  passed. The reason given after `legacy:` is kept out of the journal when
  white space stands before the word (S-1). Slugs and ids in `ready`, `show`,
  `epic show` and `prime` are escaped (S-6).
- `ab17be9`, `6dd4595`: one `relates` relation recorded from both ends is
  listed once by `show` (R-1) and by `rel tree` (NB-7), unless the two
  records carry different notes, which are two facts (NB-10).
- `4d30a3c`, `950b8ab`: every other text output that printed a stored value
  raw escapes it, so that a pulled dump cannot write a control sequence to
  the terminal: `show`, `log`, `paths ls`, `paths move`, `verify` (CK-1, NB-5,
  NB-6, NB-8, NB-12). One script that runs the text outputs over a tracker
  with hostile stored values closed the class.
- `6d0b970`: one line the linter refused (NB-14).

The tests:

- `2f21b4d`, `ab17be9`, `4d30a3c`: thirteen places where a reverted behaviour
  left the tests green, among them a guard that refuses and still commits the
  write (T-1), a guard that asks git while its key is empty (T-5), `create`
  with a home and relations (T-7), and a correction row of another epic
  (T-10).
- `06c5589`: the round's own fixes had been held by the round's scripts alone
  and by no test of the project (V5-1, V5-2, V5-3). Each new test was shown to
  go red when the fix it holds is taken back.

`4d30a3c`, `6dd4595` and `950b8ab` fail the linter on their own, because of
the line `6d0b970` breaks.

## Verification

Each cycle had a pass by a fresh `sonnet` verifier: 28, 5, 2, 1 and 3 rows,
39 in all, every one landed. After the fourth cycle one more verifier read
the whole object for contradictions and found the three missing tests of
`06c5589`. The last two passes found no blocker and no major, so the round
closed by the streak.

`make gates` exited 0 on a copy of `06c5589`, and the script of the class
CK-1 passes at that commit. The criteria of the earlier cycles were run again
at `6d0b970` and passed; `06c5589` changed tests alone, and its own three
criteria passed on it.

## Outcome

78 rows, all terminal: 39 `verified-landed` (30 distinct defects, 7
duplicates, 2 rows closed with the class), 15 `refuted-with-reason`, 23
`out-of-scope-by-contract`, 1 `refused-user-signed`; nothing frozen, no
residue. Exit family clean-streak, ledger closed 2026-12-04.

- S-2: a name flag (`--epic`, `--commits` and the like) that is given prose is
  recorded in the journal as typed, up to 200 characters, also when the call
  is refused. §6.1 and §14 of the specification prescribe it, and the journal
  is local and untracked. A second agent, blind to that ruling, found it
  acceptable, and the owner signed on 2026-12-04 that it stays.
- S-3, an absent `tracker_branch` row lets every write through, was declassed
  from security in writing: the key is a stop between writers who cooperate,
  and whoever can edit the dump can empty the key. A second, blind agent
  agreed.
- Three critics held that `dump` and `state` must stand behind the branch
  guard (WB-2, W-1, C-1). Refuted: they author no row, the commit hook calls
  them on every branch, and the guard's recorded validation
  (`docs/research/2026-10-11-501-v4-decisions-validation.md`) left them
  outside.

Two batches in succession brought findings of their own above the round's 7 %
mark (`ab17be9` 2 of 7 rows, `4d30a3c` 2 of 4). The contract answered that
signal in advance: go on, and name it here.

## True defects left as they are

Reproduced, and outside the object or left by NG-8.

- NB-11: `stale` does not name a changed linked file whose name is not plain
  ASCII. `gitChanged` in `internal/verb/stale.go` reads `git diff --name-only`,
  which prints such a name quoted, and compares it as printed. Of two changed
  linked files, `plain.md` and `é.md`, `stale --since HEAD~1` named the first
  alone, at exit 0. This is the one that gives a wrong answer silently.
- NB-15: `story done --commits ' legacy: why'`, with a leading space, is
  accepted, and `verify` then fails R5 for it. A correction row repairs it.
- NB-16, R-2: `rel rm` removes one direction of a relation recorded from both
  ends; a second call from the other end removes the rest.
- C-2 (with W-8, WB-5): `create --depends N --depends N` is refused with the
  right code and creates nothing, but its advice names a task that does not
  exist.
- NB-1: seven comments cite lines of `internal/schema/ddl.sql` that have
  moved.

## Amendment candidates

Each needs a change of the specification, so none was made in the round.
S-2 would need one too, of §6.1 and §14; the owner ruled that it stays.

- §6.2's sentence on what stands outside the branch guard does not name
  `dump` and `state` (WB-2, W-1, C-1), and says that `load` authors no row,
  while `load` turns a pending skip marker into an event (WB-6).
- §6.2 lets the guard's key be changed on any branch, and does not say that
  the divergence check still comes first (WB-1, W-2, W-4).
- §7's R18 does not say that a byte-order mark in an instruction file is read
  past (C-5).
- `init --json` lacks two lines that the text output has (C-7), and
  `ready --json` lacks the `story` key that `list --json` has (R-4).
- §11.1's list of the places that escape stored text lacks `config ls`,
  `verify` and `paths move`, which do since `4afa36d` and `950b8ab`; `STATE.md` escapes three spans
  only, as §11.1 says.
