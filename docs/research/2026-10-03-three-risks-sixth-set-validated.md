# Three risks, sixth set: validation

**Question.** The session that wrote
`docs/research/2026-10-03-three-risks-after-452-validated.md` named
three more risks. On the owner's word of 2026-10-03 two fresh-context
researchers validated them — the first two share one set of refusal
messages and went to one researcher as two claims. The key facts were
re-checked in the main session at `2dc453593f0e`.

**Answer.** One is fixed under task #453: `init`'s refusal on a clone
names the git command that restores a damaged dump. The second is the
specified behaviour. The third rests on a wrong premise.

## Risk 1: no message names the repair for a damaged tracked dump

**Verdict: true as a gap in one message.** Measured in scratch
repositories with the dump committed, then damaged (emptied; the header
line removed; cut short; a body line edited; the header's digest
edited):

| Database | Verb | Result |
|---|---|---|
| present | `verify` | exit 1, R1: the tracked dump does not match |
| present | `load --force` | exit 2 `refused`, naming the defect |
| removed | `verify`, `prime` | exit 1 `not-found`, "run strk init first" |
| removed | `init` | exit 1 `clone`, "run strk load to rebuild it" |
| removed | `load` | exit 2 `refused`, naming the defect |

With the database removed the three messages point at one another and
none names the repair, which for a tracked file is git's: `git checkout
-- .selftracked/dump.sql`, then `strk load`, gave a green `verify` in
every row. With the database present the same restore alone does.

The specification fixes neither `init`'s `clone` text nor `load`'s
header text. Refusal messages already name git commands
(`internal/verb/pipeline.go`, the divergence messages), and §6.1's bound
is on the hint, not the message.

**Options.** (A) `init`'s `clone` refusal — where a user with no
database lands — gains one clause naming the restore. (A') The same in
`load`'s header refusal: `load` cannot tell a tracked dump from another
file. (B) Leave. **Taken: (A)**, in `internal/scaffold/scaffold.go`
with an assertion in `TestInitRefusesOnClone` (task #453). The clause
is conditional on `load` refusing the dump and says that the command
discards uncommitted edits to the file; `init` does not ask git whether
the dump is tracked, and where it is not the command fails and changes
nothing. Measured after the change: the path the message names ends in
a green `verify`.

## Risk 2: the digest refusal tells the user to recompute the digest

**Verdict: specified; left.** `load` refuses a dump whose body does not
match the header's `body_sha256` and prints the command that recomputes
it. §8.5 requires exactly that — the refusal is "naming both digests and
the recompute recipe" — and says what the check is for: it closes the
door "against **accidental** mutation of any shape" while "closing
nothing against a hostile author, who recomputes it". A recomputed
digest does not make `load` accept a damaged body unchecked: the DDL
block must still byte-equal the canonical one and the rows still pass
the schema's constraints (measured: a duplicate key and a terminal task
with an empty note are each refused after a recompute; an edited title
loads, which is the ceiling the section states).

**Options.** (A) Reword the message to name git first. (B) Leave.
**Taken: (B)**: the text follows the section; a change of emphasis there
is a change to what §8.5 asks the refusal to name.

## Risk 3: a test hands the rules a pool where production uses a transaction

**Verdict: not real.** The premise was that production never runs the
rules on a bare pool. It does: `load` runs the database-only rule set on
its build pool before the rename (`internal/load/build.go`,
`finalChecks`), while `verify` passes its read transaction. The
interface the rules take is documented for both — "Both *sql.DB and
*sql.Tx satisfy it, which is the point" (`internal/schema/schema.go`) —
and the test's helper says it asks "the same code `verify` and `load`
ask". Twelve other test call sites hand the rules a pool. Nothing to
change.
