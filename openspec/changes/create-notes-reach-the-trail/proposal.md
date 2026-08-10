# Change: a create-time note reaches the events trail

Status: **accepted** · accepted by delegated ruling under the PO #139
autonomous regime 2026-08-10, overridable until push · raised 2026-07-27 by
the phase-2 second-pass divergence audit and filed as task #115 (epic
`hardening`) · applied the same day (spec rev 3.73 → 3.74; code and tests
ride the same landing) · review tier FULL (plan §5, D-EP7)

## Proposal

Target: `docs/v0-spec.md` §5.9's `detail` contract and §6.2's `create` row.
`internal/verb/tasks.go` — the `create` verb's events detail. Tests. No
schema change, no new flag, no change to what any verb accepts or refuses.

## Why

§5.9 states the guarantee this repository relies on for ratification
records: "Because events are append-only while `tasks.status_note` is a
single overwritten column, the events trail is where superseded verdicts
survive … this is what makes the trail, not the column, the ratification
record." §6.2's `set-status` row repeats it: "The column holds the latest
note; superseded verdicts survive verbatim in the events trail (§5.9)."

The guarantee held for every entry path except one. `create --title T --note
N` wrote N into `tasks.status_note` and emitted a `create` event whose
detail was the title alone. The first later `set-status` without `--note`
binds an empty string into the unconditional `UPDATE tasks SET status = ?,
status_note = ?` and emits a `set-status` event with an empty detail, so N
existed on **no** surface: not the column, not the tracked dump, not the
trail. Reproduced at application time on a scratch tracker — after the
transition, `grep` for the note text over `dump.sql` returns nothing.

Scope of the erasure, from task #115: only OPEN, NEEDS-TRIAGE, DUPLICATE and
the IN-REVIEW self-edge are unguarded, since `tasks_inreview_exit_note` and
the DONE/WONT-DO CHECK refuse the other targets.

## Delta

§5.9's `detail` contract names `create` alongside the transitions it already
names: for `create`, the detail is the title, **plus the `--note` text
verbatim when one was given**. §6.2's `create` row states the same in the
verb's own terms.

§5.9 does not otherwise fix `create`'s detail shape — it fixes the shape for
status transitions (the `--note` text) and for `story` events (the block
reason / unblock resolution), and leaves everything else at "the verb's
human-readable payload, VERBATIM". A create whose payload includes a note
and whose detail omits it is not the verbatim payload; carrying it is
therefore inside the contract rather than an exception to it. The delta
exists because a reader must be able to know that from the specification,
and because the shape is now something a test asserts.

## Why here and not at `set-status`

The alternative shape considered and rejected: leave `create`'s detail alone
and have `set-status` emit the note it is about to overwrite when that value
never reached the trail. It is rejected on §5.9's own text. A `set-status`
row's detail **is** the `--note` text — the specification says so twice, and
`docs/v0-test-design.md` and the entity-state reference both read it that
way — so a transition that logged some earlier verb's note would put a
second, conditional contract on one field, and a reader of the trail could
no longer tell whose words a `set-status` detail carries. It would also
require the transition to know which values have reached the trail, which
nothing records.

Writing the note where it is entered keeps one rule per field: each verb's
detail is that verb's payload.

## The note rides unbounded

`--note` is written into the detail verbatim, not bounded as `edit`'s
operands are. §5.9 bounds those because `edit` re-writes fields of
unbounded prose repeatedly and "verbatim copies would pour essay-sized text
into events forever"; a create happens once per task, and its note is the
same kind of payload — and the same size — as the `set-status --note` text
and the `epic pause` reason that already ride verbatim. Bounding it would
also defeat the purpose: a truncated note is not a surviving note.

## Consequence accepted with this change

The `create` events detail is no longer the title alone, so a consumer
reading `detail` as a title gets the title plus the note behind a `; note: `
marker. No consumer parses it — R12's task half is an existence test, and
the detail correlation is scoped to epics (`r12-scopes-detail-correlation-
to-epics`) — and the marker is stated here so a future one has a contract to
read. Tasks created before this change keep the details they have; the
append-only trail is not rewritten.
