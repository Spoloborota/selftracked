# Three risks named after task #451: validation

**Question.** The session that landed task #451
(`docs/research/2026-10-03-three-risks-after-450-validated.md`) named
three more risks outside that scope. On the owner's word of 2026-10-03
three fresh-context researchers validated them, one per risk, each given
the risk as a claim to attack. The key facts were re-checked in the main
session at `38f9ed8c397e`.

**Answer.** One is fixed under task #452: the schema gate's refusal for
an empty database file names the repair. The other two are left: a rule
for recording a later change to an applied proposal, and a guard that
every rule of the battery reads through its transaction. Neither is a
present defect, and nothing is started on them.

## Risk 1: the refusal for an unreadable database names no repair

**Verdict: real for one case.** A `db.sqlite` of zero bytes is what an
`init` or a `load` leaves when it stops between creating the file and
committing the schema; a file emptied some other way reads the same and
takes the same repair. Measured with a build of the cited commit:

| Instance | Verb | Result |
|---|---|---|
| empty database, no dump | `init`, `init --force`, `verify`, `prime` | exit 2, `no-transform`: "not a selftracked database, or an incompatible build" |
| empty database, no dump | the file removed, then `init` | exit 0 |
| empty database and a tracked dump | `init`, `verify`, `prime` | exit 2, the same message |
| empty database and a tracked dump | `load --force` | exit 0, `verify` green |
| empty database and a tracked dump | the file removed, then `init` | exit 1 `clone` |
| a file of other bytes | every verb but `load` | exit 2, `corrupt` |

The message was the general one for a file with no transform chain and
named neither repair. Which repair is right depends on the dump: with
none, removing the file and running `init`; with one, `load --force`
(removing the file there ends in `init`'s `clone` refusal).

§8.6 fixes the refusal's code and exit, not its text, and no golden file
holds the text. §6.1 bounds a hint to "one runnable `strk` command or
one repository-relative filename", so `load --force` can be a hint and
"remove the file" cannot.

**Options.** (A) For a regular file of zero bytes the refusal keeps its
code and names the repair — in the message, and as the hint when the
repair is the runnable command. A file with content keeps the general
message: it may be another application's. (B) `init` treats an empty
file as absent: the gate would pass a state §8.6 says it refuses — an
amendment — and a verb would replace a file it did not write. (C) Leave.
**Taken: (A)** — `refuseEmpty` in `internal/migrate/gate.go` and
`TestGateNamesTheRepairForAnEmptyDatabase` (task #452). Measured after
the change: both repairs end in a green `verify`.

Not verified: a real kill during `init`; an empty main file beside a
surviving journal.

## Risk 2: no rule says how an applied proposal records a later change

**Verdict: real, small, and left.** No rule home covers it; commit
`38f9ed8` added two "Later change:" sentences by precedent. Of the 202
proposals, a script that extracts fenced After blocks found 57 with a
block no longer present in the specification, about 40 of them with no
word of it in their Status. The figure is an upper bound and was not
classified: a block can be absent because of wrapping, a target other
than the specification, or a commit that was not a proposal.

No gate reads an applied proposal's After text, and a round contract
asks a lens to compare only the proposals of its own object. The reader
this misleads is someone tracing an old sentence, who has the
specification's revision history naming every amendment by directory.

**Options.** (A) A rule in `openspec/README.md`: an edit to a rule home
with a round of its own, enforced by nothing, and silent on the
proposals already applied. (C) A gate: some sixty to ninety lines, red on
about 57 proposals at the cited commit, whose Status sections would have
to be edited, with false positives from the three causes above. (D)
Leave; the precedent stands for proposals a session itself replaces.
**Taken: (D).**

## Risk 3: nothing guards that every rule reads through the transaction

**Verdict: a regression surface only; left.** `verify.Run` opens one
read transaction and hands only it to the rules; no rule's signature
takes the pool. A rule could still re-open the live database by path,
and no test or lint rule would object: with a rule changed that way on a
copy, `TestBatteryJudgesOneInstant` still passed. The two places under
`internal/verify` that open a database are `Run` itself and R1's private
rebuild, which the amendment's obligation 8 requires.

Under the journal mode in use it makes no difference to what is read:
the specification rules WAL out, the default rollback journal stands
(`internal/schema/schema.go`), and while the battery's SHARED lock is
held no writer can commit, so a second connection reads the same
committed state. No obligation of
`a-durable-artifact-is-read-from-one-instant` says that each rule reads
through the transaction; obligation 2 is the lock held across the
rules, which the test proves.

**Options.** (A) A test that parses the package's sources and fails on
a database open outside the two allowed places: some sixty lines, tried
on a copy; it misses an aliased import and a helper in another package.
(C) A lint pattern. (D) Leave.
**Taken: (D).** The guard would be worth its lines if the journal mode
ever changed, and that change is itself an amendment where this can be
raised.
