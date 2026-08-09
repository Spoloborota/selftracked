# Change: internal/migrate/gate.go's version-gate branches have edge-case behaviors the §7.3.1 table does not enumerate

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.54 (stabilization S6) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: openspec/changes/migration-gate-mechanics, extending docs/v0-spec.md §8.6 (version gate) and §8.4 (divergence branch 5), with the mirrored cells in docs/v0-entity-state-reference.md §7.3.1. Delta: narrow three §8.6 universals to what the gate does — "a FAILED rename restores the mark to K, so the next verb simply re-migrates" becomes conditional on the restore succeeding, with the double-failure end state named (the file stays at -K and every later verb refuses exit 2 naming load --force, the forced discard the restore exists to prevent); "a persisting mark makes every verb refuse exit 2" carves out load, whose gate skips comparison (ii) precisely so load --force stays reachable as the recovery the refusal names; and the migrate arm gains the not-a-selftracked-database outcome, where a user_version carrying no transform chain refuses no-transform exit 2 instead of migrating. §8.4 must additionally state whether the branch-5 heal may fire from a read verb: the spec says prime performs the comparison read-only, while the gate rewrites dump.sql and its sidecar from prime once schema version N reaches 2 — that clause is an owner-ratified deviation, not an editorial fix. Separately, the reference's §7.3.1 absent row needs the prime carve-out the current row already carries (exit 1 not-found naming init, no upgrade named); the spec already records that limitation, so that one is an oracle correction with no spec delta.

Second-pass riders: the migration connection also omits `locking_mode(EXCLUSIVE)` from the pragma carve-out (the reference counts two elements; three exist), and no document states the file mode of the rebuilt database.


## Evidence anchor

Re-read this run, internal/migrate/gate.go. :90-95 `if mode.SkipMigration {` … `return Result{}, nil` returns before os.Stat (:99) and readUserVersion (:103). In gateDatabase (:112-139) the `uv == currentVersion` arm at :126 is not a bare proceed — :130 `if headerOK && headerV < uv && sidecarMatchesTracked(dir) {` runs redump; `default: // uv < currentVersion` (:137-138) calls runMigration, whose Steps miss refuses no-transform (:149-153); :276-279 returns on a restoreMark failure with no further recovery. Per-verb modes: cligate.go:19-28.
