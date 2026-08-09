# Change: R12's terminal-event predicate is satisfiable by unrelated events and does not cover stories

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.63 spec-side (stabilization S6; code routed as a task) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: docs/v0-spec.md §7 — the R12 row of the rules table, and the importer-obligations clause requiring an `import` events row per terminal entity (each terminal task, each terminal epic). Delta: define what makes an events row "matching", and state whether terminal stories are in R12's scope. The R12 row asks for "a matching events row" and then glosses the red condition as "a terminal state with no trail"; the code implements only the second reading — a per-entity existence test on the event name — which lets a terminal epic holding nothing but its `epic create` row pass (create and the terminal transitions share one event name) and lets import-materialized terminal stories pass (no story events row is written at all). The amendment must either narrow the rule's promise or widen the predicate to correlate the row with the terminal transition and to cover stories: the schema comment that INSERT paths are "deliberately open for import (§1.1); R12 is the compensating detection control", and §5's claim that the epic close gate leaves a deliberate raw-SQL writer to R12, both over-promise on the epic clause this gap disarms.

## Evidence anchor

internal/rules/rules.go:312-314 (re-read this run), the terminal-epic half of r12:

    WHERE e.status IN ('CLOSED','DISSOLVED') AND NOT EXISTS (
        SELECT 1 FROM events ev
        WHERE ev.entity = 'epic:' || e.slug AND ev.event IN ('epic','import'))

The task half at rules.go:300-302 has the same shape with ('set-status','import'). Neither tests the row's detail, its time, or the target status; the function body (rules.go:296-319) holds no stories clause. Spec docs/v0-spec.md:976 defines R12 over "every CLOSED/DISSOLVED epic and DONE/WONT-DO/DUPLICATE task" and asks for "a matching events row", without defining "matching".
