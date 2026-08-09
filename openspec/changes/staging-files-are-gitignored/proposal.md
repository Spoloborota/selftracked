# Change: generated .gitignore does not cover all staging-file patterns

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.57 spec-side (stabilization S6; code routed as a task) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: docs/v0-spec.md §9 (repository layout; the `.gitignore` entries `init` creates), cross-referenced from the staging-and-rename clauses in §8.3, §8.5 and §8.6.

Delta: §9's tree enumerates four gitignored local files (db.sqlite, dump.hash, skip-pending, instance.salt) and the generated template matches that enumeration exactly, but the spec never names the staging files the atomic-rename producers write. As a result the ignore set covers `db.sqlite.load-*` and `instance.salt.tmp-*` only by prefix accident, while `.selftracked/dump.sql.tmp-*` and root-level `STATE.md.tmp-*` fall outside it — a crash orphan is untracked, stageable, swept by no verb, and unguarded by any default hook. The addendum should state the staging-file naming per call site (four sites, including the `instance.salt` producer the current prose does not count), say whether the generated ignore set is required to cover every staging pattern, and say what becomes of an orphan a crash leaves behind. This is the question already registered as the open silence SS-43; code and spec do not contradict each other here, so the resolution is a spec sentence rather than a code fix, and only the sentence decides whether the ignore template changes.

## Evidence anchor

internal/scaffold/templates/gitignore:4-7 is the complete generated ignore set — four root-anchored patterns for db.sqlite*, dump.hash, skip-pending, instance.salt* — and scaffold merges no other ignore source. Against the two uncovered producers, re-read this run: internal/dump/verb.go:91 `tmp, err := os.CreateTemp(dir, dumpFile+".tmp-*")` (dumpFile = "dump.sql"), and internal/verb/state_verb.go:68 `tmp, err := os.CreateTemp(dir, filepath.Base(target)+".tmp-*")` reached from renderState with target = <repo root>/STATE.md. In this repository `git check-ignore -v .selftracked/dump.sql.tmp-X STATE.md.tmp-X` exits 1 — no rule matches either.
