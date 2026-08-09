# Change: verify's R1 second conjunct silently skips when any DB-only rule already failed

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.59 (stabilization S6) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: docs/v0-spec.md §7, the R1 row of the Stage-1 rule table; mirrored afterwards in docs/v0-entity-state-reference.md §9 (the `verify` row) and §8's dump-freshness table row reading "green — all three conjuncts".

Delta: R1's second conjunct — the tracked dump reloaded in memory and re-dumped byte-equally — does not run unconditionally. The implementation skips it whenever any DB-only rule (R6-R9, R12) reported a violation on the live database, because the loader re-runs those same rules and would report the already-named violation a second time as an R1 "does not rebuild" failure; conjuncts 1 and 3 are unaffected. The spec states the three conjuncts without condition and no amendment records the gate, so the behaviour currently rests on a code comment, which the repository's first non-negotiable forbids as the home for a deviation.

Open point for the owner, to settle inside the same amendment: the gate is applied before the parse step as well as the rebuild step, and the parse step cannot re-surface a data rule — a dump that violates the whitelist grammar therefore goes unreported for as long as any DB-only violation stands, and is reported only after that violation clears. The amendment must say whether the sentence describes the gate as implemented or narrows it to the rebuild step.

## Evidence anchor

internal/verify/rules_fs.go:76-78 — the early return sits after conjunct 1 (bytes.Equal, :63) and conjunct 3 (r1StateCheck, :69) and before reloadRedump (:79):

    if !dbOnlyClean {
        return out, nil // check 2 would only re-surface the DB-only violation
    }

The flag comes from internal/verify/verify.go:131 `dbOnlyClean := len(dbOnly) == 0`, fed only by rules.DBOnly, and is passed at verify.go:150. Spec side re-read this run: docs/v0-spec.md:965 (§7 R1 row) and docs/v0-entity-state-reference.md:2631 (§9 verify row) both state the three conjuncts with no condition.
