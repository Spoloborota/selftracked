# Verifier review outcome: `ready` names an epic that is not ACTIVE (#389)

Date: 2026-10-10. Object: the application of
`openspec/changes/ready-names-an-epic-that-is-not-active/proposal.md`
(spec revision 3.214) with its code — the `ready` row's epic status
(text suffix, `epic_status` in `--json`), `prime`'s
`totals.ready_in_inactive_epics` and its digest parenthesis — test design
revision 118 and entity-state reference revision 60. One independent
verifier (ws-verifier, sonnet) in place of the FULL round, as the owner
allowed for the autonomous run of 2026-10-09.

## Verdict: ACCEPTABLE (0 BLOCKER, 0 MAJOR, 2 MINOR)

- Matches the ruling (option D of #353): no schema change, the telemetry
  snapshot still counts `v_ready`, `list` output unchanged; a row with no
  epic or an ACTIVE one carries nothing, every other epic status is named;
  `ready --epic` on a non-ACTIVE epic names it on every row.
- `tasks-read.txtar` pins both directions: a BACKLOG epic's row, key and
  count, then none after `epic activate`, and a no-epic row unsuffixed.

## Minor findings

- The revision-history entry said "BACKLOG or PAUSED" while the code and
  §6.2 say "not ACTIVE", which also covers an OPEN task under a terminal
  epic. Reworded to "not ACTIVE".
- Only BACKLOG is tested, not PAUSED or a terminal epic; the predicate is
  one `<> 'ACTIVE'` test. Kept. A typo in the proposal's Edit 2 heading
  is fixed.

Noted, not a finding: the count is a separate statement from the ready
list, as `prime`'s parked count already is; a write between them can make
the two disagree by one for that invocation.
