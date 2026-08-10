# Change: the runnable prefix classifies inclusively, and a runnable criterion names a command

Status: **accepted** · accepted by delegated ruling under the PO #139
autonomous regime 2026-08-10, overridable until push · raised 2026-07-27 by
the phase-2 second-pass divergence audit and filed as task #119 (epic
`hardening`) · applied the same day (spec rev 3.73 → 3.74; code and tests
ride the same landing) · review tier FULL (plan §5, D-EP7)

## Proposal

Target: `docs/v0-spec.md` §5.4's `epic_criteria` comment and §6.2's
`criteria` row. `internal/verb/close_conditions.go` — `runnableCommand`'s
boundary; `internal/verb/criteria.go` — one new refusal at `criteria add`.
Tests. No schema change.

## Why

§5.4 states the classifier: "criterion starting with `$ ` is RUNNABLE (a
shell command …); otherwise it is owner-attested". `runnableCommand` tested
`len(criterion) > len(prefix)`, so a criterion whose entire text is the two
characters `$ ` fell on the **attested** side — the one side §5.4 does not
put it on, and the one side from which nothing can correct it.

The chain, reproduced on a clean instance (task #119; re-derived at
application time): `criteria add SLUG --text '$ '` exits 0; `criteria met
SLUG 1 --evidence 'hand attested'` exits 0, because the runnable guard in
`criteria.go` reads this same function and does not fire; `criteria check`
prints no criterion line, because the same function excluded it from the
run; and §6.4's close condition (3) then reads `met = 1` and passes. An
epic closes on an owner's attestation of a criterion that is, by the text
the owner wrote, a command to be executed.

The neighbouring shape was already on the runnable side and shows what the
boundary costs: `$ ` followed by whitespace is longer than the prefix, so
`criteria met` refuses it (`runnable`) while `criteria check` executes an
empty command that trivially succeeds — a criterion no surface can settle
honestly.

## Delta

**Classification (§5.4).** The prefix is the whole test and its boundary is
inclusive: the two-character `$ ` is a runnable criterion with an empty
command, never an attested one.

**The door (§5.4, §6.2).** Because such a criterion names no command,
`criteria add` refuses it — the bare prefix, or the prefix followed by
whitespace only — as a `usage` refusal at exit 1, naming the shape: a
runnable criterion is `$ ` followed by the command `criteria check` runs,
and an owner-attested one does not start with `$ `.

The door is where the shape is refusable and nowhere else. `epic_criteria`
carries a no-delete trigger, so a stored criterion is permanent; the
alternatives to refusing at `criteria add` are to leave it unsettleable
forever or to add a deletion route the schema forbids.

**Rows that arrive another way.** `import`, the §8.5 `load` door and raw SQL
reach the table without passing `criteria add`, and the specification says
what happens to those: they are **classified, not attested**. Verified at
application time — a JSON corpus carrying `{"text": "$ "}` imports green,
`criteria met` then refuses the row as runnable (exit 1), and `criteria
check` executes it and records `PASS  @ <timestamp>` as its evidence. That
is the honest outcome and not a strong one: an empty command succeeds. It
is nevertheless the outcome the specification wants, because the evidence
cell now records an execution that a reader can see was empty, where before
it recorded an owner's word on a criterion the owner had written as a
command.

## Deliberately not in this change

The `import` reader is **not** given the same refusal. The ruling scopes the
gate to `criteria add`, and the import door's refusal surface is governed by
§10's own contract; widening it is a separate finding with a separate
corpus-compatibility question. The consequence is stated above rather than
left to be discovered: a corpus can still plant the shape, and the shape now
executes instead of being attested.
