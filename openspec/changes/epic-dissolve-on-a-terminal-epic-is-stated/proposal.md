# Change: epic dissolve's cascade runs before any terminal-status precheck

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.49 spec-side (stabilization S6; code routed as a task) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: docs/v0-spec.md §6.4 (the closed list of writes a terminal epic refuses) and the §12 verb-table row for `epic`; consequential edit to the `any state, epic terminal` x `epic dissolve cascade` cell of docs/v0-entity-state-reference.md.

Delta: the spec must state what `epic dissolve` does when the epic is already terminal, which it currently does not. §6.4 refuses "every story transition" on a terminal epic and scopes the `story dissolve` carve-out to epics this tracker closed by verb, explicitly excluding DISSOLVED ones — yet `epic dissolve` on a DISSOLVED epic cascades exactly that story transition and commits it, because no precheck stands before the cascade (internal/verb/epics.go:143-167 calls no terminal-epic guard, and dissolveStories at :152 runs before the `UPDATE epics` at :155). The amendment should either add `epic dissolve` on a terminal epic to §6.4's refusal list, or declare the cascade a sanctioned post-terminal write and specify its durable effects: the rewritten `status_note`, one further worklog row per re-cascaded story, one further epic events row, and no per-story events row. It should also record that from CLOSED the outcome is already a matrix refusal at exit 1 with nothing persisted, so only the DISSOLVED self-edge is behaviourally open, and that the reference cell's "stopped before any cascade" wording overstates the mechanism in both cases — the cascade always runs first and is merely rolled back from CLOSED. Resolving this closes the reference's open sub-question of whether a rewriting self-edge re-runs the cascade; today it does.

Second-pass rider (adjudicated same day): §6.4's closed refusal list also leaves `set-status` self-edges on tasks homed to a terminal epic outside the list — a harmless rewrite today; the list should state whether that is intended.


## Evidence anchor

internal/verb/epics.go:152-156, re-opened this run: inside the single Write transaction the cascade precedes the epic UPDATE, and no terminal-epic precheck stands before either (grep confirms refuseTerminalEpic is called from tasks.go, criteria.go and stories.go, never from epics.go):
`		if err := dissolveStories(ctx, tx, slug, why); err != nil {`
`			`UPDATE epics SET status = 'DISSOLVED', status_note = ? WHERE slug = ?`,`
internal/schema/ddl.sql:297, verified verbatim, is what lets the transaction commit rather than abort:
`  WHEN NOT (OLD.status = NEW.status`
