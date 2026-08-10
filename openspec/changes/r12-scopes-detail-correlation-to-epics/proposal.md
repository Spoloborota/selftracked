# Change: R12's detail correlation is scoped to epics; the task half is the existence test, and its residue is stated

Status: **accepted** · owner ruling on task #146 (option 1), given
2026-08-10 and recorded in the task's events trail · continues amendment
`r12-names-what-a-matching-event-is`, whose task half rev 3.66/3.67 left
as a routed owner question · security-class per the critic protocol §8 (a
detection control's scope) · review tier FULL (plan §5) · accepted by
delegated ruling under the PO #139 autonomous regime 2026-08-10,
overridable until push · applied to the spec the same day

## Proposal

Target: `docs/v0-spec.md` §7 R12's row, and the entity reference's
matching cells (E-TASK's invariant (e), E-EPIC's invariant (e), §10.1's
`import` row).

R12 as ratified at rev 3.63 says a terminal entity matches only through a
row of its transition event **whose detail records the transition into the
entity's current terminal status**. For a task that is unimplementable, not
merely unlanded: a task's transition event is `set-status`, and §5.9 fixes
a `set-status` row's `detail` as the `--note` text **verbatim**. No task
events row carries the status the task moved into, and no rewrite can
retrofit an append-only history, so a literal reading reddens every
verb-closed task that closed without a note — including every such row
already in every instance.

Delta:

- The **detail-correlation clause is scoped to EPICS**. A terminal epic
  matches only through a row whose detail stamps the transition into its
  current status; a create-only trail is red.
- The **task half is the existence test**, stated as the rule's contract
  rather than as a lag: a terminal task with **no** `set-status` or
  `import` events row for its entity at all is red.
- The **residue is stated in the rule text as accepted**: a forged terminal
  task whose only trail is a bare `set-status` row — a row the forger also
  wrote — passes. Option (2), stamping the status into `set-status`'s
  detail, was rejected by the owner because it cannot retrofit the existing
  history, so the rule would stay unimplementable for every row already
  written; option (1) loses little, a create-only forgery being red under
  the existence test either way. §1.1's "R12 is the compensating detection
  control" and §5's deliberate-raw-SQL-writer clause over-promise exactly
  to the width of this residue, and the rule says so.

**The code already implements exactly this.** `internal/rules/rules.go`
`r12()` runs two queries: the task query tests only `e.event IN
('set-status','import')` for the entity, and the epic query correlates the
close/dissolve stamps with `e.status`. So this amendment ratifies shipped
behaviour and routes **no** predicate change. What it does route is the
rule-text comment block above `r12()` (`internal/rules/rules.go:311-315`),
which today calls the task residue "reported, not decided here" — that
wording is stale the moment this lands and is re-worded **with the R12 code
landing** that also carries the story half, not by this proposal.
TC-TASK-153's disposition rides the same code landing.

## Evidence anchor

Owner ruling, task #146's events trail (`git show
HEAD:.selftracked/dump.sql`, events seq 611, 2026-08-10): "option (1) —
amend R12 to scope the detail correlation to epics, naming the task half's
existence test as the stated residue. Option (2) (stamping status into
set-status detail) cannot retrofit the append-only history, so the rule
would stay unimplementable for every existing row; (1) loses little — a
forged terminal task with a create-only trail is still red under the
existence test."

Code, read this pass: `internal/rules/rules.go:318-356` — the task query
(`:320-324`) is `SELECT t.id FROM tasks t WHERE t.status IN
('DONE','WONT-DO','DUPLICATE') AND NOT EXISTS (SELECT 1 FROM events e WHERE
e.entity = '#' || t.id AND e.event IN ('set-status','import'))`, a pure
existence test; the epic query (`:343-350`) correlates
`ClosedByVerbSQL`/`dissolvedByVerbSQL` with `e.status`. The stale comment
is at `:311-315`. §5.9's detail contract is `docs/v0-spec.md:771-773`.
