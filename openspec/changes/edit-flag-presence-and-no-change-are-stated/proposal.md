# Change: edit --detach is exempt from no-change detection and empty flags are ambiguous

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.50 (stabilization S6) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Amendment addendum — target: docs/v0-spec.md §6.2 verb catalog, the `edit` row, with the flag-presence convention stated in §6.1.

The spec never names the `no-change` refusal and never says how `edit` decides that a field flag was given, so two code behaviours sit unreconciled: `--detach` always writes (a repeat detach on an already-unhomed task exits 0 and appends an `edit epic: ->` event with empty old and new values), while `--title`/`--note` refuse when the supplied value equals the stored one. The same silence makes an empty string mean "flag absent", so `--note ""` is refused as "no field flag" on its own and is silently dropped when paired with a changing `--title`, leaving `status_note` unclearable through `edit` (though `set-status` without `--note` still blanks it). The amendment should state (a) per flag, whether a repeat that changes nothing refuses or appends an event, and (b) whether an explicit empty value clears a field or is rejected with a diagnostic that says so rather than claiming no flag was given. Both readings are defensible — an idempotent repair path matching `unpark`'s repeat semantics, versus a uniform no-change refusal — so this is a sentence the spec owes rather than a choice an implementer may make silently; whichever way it is settled, the audit's SS-9 row ("`edit` bumps only on a real change") and its SS-35 repeat-operation row both need the `--detach` instance recorded.

## Evidence anchor

internal/verb/tasks.go:975-977, re-opened this run:

	switch {
	case detach:
		set = append(set, "epic = NULL")

There is no comparison against cur.Epic, so len(set) >= 1 whenever detach is true, which makes the refusal at :949-950 (len(set) == 0 -> refuse "no-change") unreachable on that path. The sibling branches at :967 and :971 do compare (title != "" && title != cur.Title; note != "" && note != cur.Note), and the flags are plain StringVar with "" defaults (:778-779), so an explicit empty value is indistinguishable from an absent flag; validateEdit at :929-930 applies the same emptiness test to mean "no flag given".
