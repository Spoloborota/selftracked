# Change: the sidecar-divergence decision procedure has untested paths the §7.4.1 table does not index

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.56 spec-side (stabilization S6; code routed as a task) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: `docs/v0-spec.md` §8.4 (the sidecar-anchored decision procedure) and, as a consequential correction, `docs/v0-entity-state-reference.md` §7.4.1 E-SIDECAR row `absent` plus §3's E-SIDECAR state set.

Delta: §8.4 calls the procedure "sidecar-anchored and total", then describes only the arms in which a sidecar and a tracked dump both exist; the implementation adds two prior arms the spec does not describe and the reference table cannot index. The amendment states in §8.4 (1) that an absent sidecar refuses outright rather than falling through to the regenerate-and-compare — the behaviour its own "safe default" sentence implies and the code implements — and what recovery that refusal names, given that plain `load` refuses whenever a database exists (§11.1) and a write verb reaches this arm only when one does; and (2) that an absent tracked dump is a distinct refusal with its own recovery, plus the order in which the two absences are tested when both hold. §7.4.1's `absent` cell drops "so the regenerate-and-compare above decides which of the two preceding rows the verb is really in", which contradicts invariant 4(a) on the same card, and the table gains the dump-presence dimension the third arm needs. No verb behaviour changes under this addendum; whether the refusal texts must then move is a separate decision that follows the spec sentence, not the reverse.

Second-pass rider: the §8.4 divergence refusal message names only the tracked-dump-is-good recovery; §8.4 makes the direction the operator's choice, so the message (or the generated contract text it points to) should name both directions and the selecting test.


## Evidence anchor

internal/verb/pipeline.go:289-307 (opened this run). Both artefacts are read at :290-291, then the procedure short-circuits twice: :292 `if sidecarErr != nil {` → `Message: "no dump sidecar; run selftracked load first",` (:297), and :301 `if trackedErr != nil {` → `Message: "the tracked dump is missing; run selftracked dump (or load) first",` (:304). The hash compare (:308-311), Serialize (:313-321) and the heal-and-proceed arm (:322-328) all sit below both. The doc comment at :285-288 lists the total state set as "match / crash-residue heal / external-change refuse / missing sidecar" — the missing-dump arm is absent from it.
