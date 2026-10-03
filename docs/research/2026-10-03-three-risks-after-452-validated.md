# Three risks named after task #452: validation

**Question.** The session that landed task #452
(`docs/research/2026-10-03-three-risks-after-451-validated.md`) named
three more risks outside that scope. On the owner's word of 2026-10-03
three fresh-context researchers validated them, one per risk, each given
the risk as a claim to attack. The key facts were re-checked in the main
session at `e68c4d086dbe`.

**Answer.** None of the three calls for a change to tracked code or
text. Two are left with reasons; the third concerned the local contract
of the closing critic round of story S3 (task #445) and was settled in
that contract's unsigned sections.

## Risk 1: the hint for an empty database is wrong when the dump is unusable

**Verdict: true, low stakes; left.** `refuseEmpty`
(`internal/migrate/gate.go`) chooses the `strk load --force` repair when
the tracked dump exists, without reading it. Measured with a build of
the cited commit, the database of zero bytes in every row:

| Tracked dump | `load --force` |
|---|---|
| valid | exit 0, `verify` green |
| empty, other bytes, or no header line | exit 2, "missing or malformed header line" |
| header intact, body cut short | exit 2, the DDL block does not match |
| body digest altered | exit 2, the body was modified after it was written |
| header of a newer schema | exit 2 `needs-newer-binary`, naming the upgrade |

Nothing is destroyed: `load --force` refuses before it replaces
anything. The second refusal names the actual defect. A header check in
`refuseEmpty` (`dump.TrackedHeaderVersion` reads the first line only)
would tell three of the failing rows apart and leave the cut-short and
altered-digest rows as they are.

The state these rows share is older than task #452: with no usable
database and an unusable dump, `init` refuses `clone` and points at
`load`, and `load` reports the dump's defect; no message names restoring
the tracked dump from git, which is the repair.

**Options.** (A) Read the header in `refuseEmpty`: a partial cure. (B)
Leave. (C) Have `load`'s and `init`'s refusals name the restore from
git: the cure where the dead end lives, in messages outside this
change. **Taken: (B).** (C) is named for the owner; nothing is started.

## Risk 2: the closing round's object grew past its drafted size

**Verdict: partly real, narrow; settled without a signature.** The
round's contract was drafted over 27 files and 1,740 added lines, 466
of them in Go, shell and JSON files, tests included; after four sets of
risk fixes its object is 32 files and 2,124 added lines, 741 of them in
such files. Two changes are no part of the
fork amendments the round is named for: the battery's closing seam
(task #451) and the schema gate's refusal for an empty database (task
#452).

Every added file has a lens: one lens owns all Go behaviour and one
owns all tests. What was missing was in the contract's unsigned text —
the four added files were not named in its group lists, and the row for
the binary cited neither §3.1, §6.1 nor §8.6. Both were added there.
The signed blocks — the Non-Goals, the panel and the stopping rule —
are unchanged.

Whether the stopping rule's five fix batches suffice cannot be
forecast: the rate of round #386
(`docs/research/2026-10-03-386-critic-round-outcome.md`) scaled by
lines and scaled by files gives figures that differ fivefold, and that
round's object was new files where this one is mostly amended ones.
The Non-Goal on risks a validation document dropped now reaches four
documents; by its own text a reproduction or a broken specification
sentence keeps a finding in scope, and the contract says that no
Non-Goal closes a security-class row.

**Options.** (A) Leave the object. (B) Cut the two changes out:
`.claude/critic-lenses.md` §0 grades code FULL and offers no later
sweep for it, so they would need a second FULL round. (C) Re-sign the
panel and the stopping rule with a sixth batch. (D) Complete the
unsigned text only. **Taken: (D).** (C) stays the owner's if the round
shows the limit binding.

## Risk 3: the read pool is not bounded to one connection

**Verdict: a real tripwire with a worse failure mode; left.** No
production code sets a bound on either pool; the specification says
nothing on pool size. Every site that opens a read transaction passes
only the transaction on, and none queries the pool while it is open.

On a copy, with `OpenRead` bounded to one connection: the suite passes
except one test of `internal/verb`, which hands a bare pool to rule R8,
and R8 holds a cursor open while it queries again
(`internal/rules/rules.go`, `r8`) — a second connection the bound does
not give. In production R8 receives a transaction, where this is one
connection either way. The reverse probe — the pool handed to the
battery's second stage in place of the transaction — passes silently
without the bound and, with it, blocks until the test timeout.

That block is the cost: a wait for a pool connection is not covered by
`busy_timeout`, and verbs run under a context with no deadline, so the
same mistake reaching a release would hang a verb where today it reads
the same committed state as the transaction (the rollback journal;
`docs/research/2026-10-03-three-risks-after-451-validated.md`, Risk 3).

**Options.** (A) Bound the read pool: on the copy, six lines and one
test helper changed; a regression shows as a hang. (B) Leave. (C) A check that
refuses a pool where a transaction is expected: not tried.
**Taken: (B).**
