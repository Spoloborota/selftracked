# Three risks named after task #450: validation

**Question.** The session that landed tasks #448–#450
(`docs/research/2026-10-03-three-risks-after-447-validated.md`) named
three more risks outside that scope. On the owner's word of 2026-10-03
(recorded by meaning: consider them for fixing, where they are worth
it) three fresh-context researchers validated them, one per risk, each given the
risk as a claim to attack. The key measurements were repeated in the
main session at `2b8f027bab22`.

**Answer.** Two are fixed under task #451: the timing window of one test
and the record of two applied proposals. The third is mostly not real at
that commit; its one remaining case is left and stated.

## Risk 1: `TestBatteryJudgesOneInstant` can fail with no defect

**Verdict: real; a window in the test, not in the code under test.**
The test proves obligation 2 of the amendment
`a-durable-artifact-is-read-from-one-instant` (§3.1): a writer arriving
between two rules of the full battery waits for the whole battery or
ends BUSY. It compared the write's time with an instant taken after
`verify.Run` returned. `Run` rolls its read transaction back before it
returns, so a writer that waited correctly could commit between the
rollback and that instant and be read as having landed inside. Observed
once, in a full gate run with other Go processes on the machine: the
write was stamped 1.4 ms before the instant.

Measured on a copy: with a 20 ms pause inserted after the rollback, and
the locking untouched, the test failed 20 of 20 runs. Unmodified, it did
not fail in 200 runs alone, with one CPU, under the race detector, or
under eight CPU-bound processes; how often it fails in a full gate run
is not measured. The sibling test of the dump's pass takes its instant
before the rollback and is not exposed.

**Options.** (A) A test-only seam called before the rollback, where the
test takes the battery's end. (B) Assert on state instead of time: needs
the same instant and reduces to (A). (C) A tolerance or a retry: an
early release shorter than the tolerance would pass. (D) Leave.
**Taken: (A)** — `beforeClose` in `internal/verify/verify.go`, nil in
production. Controls: with the pause after the rollback the test passes
(10 of 10); with the seam moved after the rollback and the pause, it
fails. The residue is on the safe side: the instant is taken a moment
before the release, so the test can miss a write that lands in that
moment and cannot raise a false alarm. As before, a writer that ends
BUSY passes the test, and the test shows how long the lock is held, not
that every rule reads through the transaction.

## Risk 2: a failed `init` leaves an instance no verb repairs

**Verdict: mostly not real at the cited commit.** The stuck state
recorded in the earlier document came from the keeper's confinement
failing again on each retry; task #448 removed it. Measured with a
build of the cited commit, in scratch repositories:

| What `init` finds in the instance | `init` | `init --force` |
|---|---|---|
| an empty directory; directories and hooks only; those and the ignore file | exit 0, `verify` green | exit 0 |
| a valid database, no dump, state file or hooks | exit 1 `exists` | exit 0, `verify` green |
| a write failure mid-way (hooks directory read-only), permissions restored | exit 1 `exists` | exit 0, `verify` green |
| a zero-byte `db.sqlite` | exit 2 `no-transform` | exit 2 |
| a `db.sqlite` that is not a database, or is a directory | exit 2 | exit 2 |

`init` treats an instance directory without a database as fresh, and
`--force` rebuilds the derived files over a valid database. The cases
that stay stuck have a `db.sqlite` that is not a readable database; the
schema gate that every verb passes refuses before `init` runs, and its
message names no repair. Removing that one file by hand and running
`init` again gives a green tracker. `init` creates the file empty before
SQLite opens it, so the zero-byte case needs the process to die between
that step and the schema's commit. The specification has no sentence on
an interrupted `init`.

**Options.** (B) `init` removes the empty file when it fails: does not
cover a killed process. (C) The gate's message names the repair for an
empty database file: a few lines in a message every verb shares. (D)
Leave. **Taken: (D).** (C) is the cheap improvement if the case is ever
met; nothing is started.

Not verified: a real kill or a full disk during `init`; a partly
written schema.

## Risk 3: two applied proposals describe what later commits replaced

**Verdict: real, small.** The code list of
`openspec/changes/seeded-roots-survive-a-clone/proposal.md` says the
keeper is written through a confined handle, which task #448 removed;
Edit 1's After sentence of
`openspec/changes/r18-refuses-a-negated-ignore-entry/proposal.md` was
replaced in the specification at revision 3.180. Neither proposal said
so. No gate reads a proposal's After text against the specification, so
the only reader misled is a person or a critic lens comparing the two.

No rule covers an applied proposal that is later replaced. The Status
section has been extended after application before — "Corrected by
round #397 on 2026-10-01 under the same ratification"
(`openspec/changes/four-columns-store-null/proposal.md`) — in another
wording than the one used here; a proposal's
Edits, Rationale and Ratification have not been.

**Options.** (A) One Status sentence in each proposal naming what
replaced it. (B) Nothing. (C) A rule in `openspec/README.md` for
recording a later change: an edit to a rule home, with a round of its
own. **Taken: (A)**, each sentence opening "Later change:". (C) is not
proposed.
