# Change: imported worklog rows are re-sorted by resolved date, not preserved in corpus order

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.60 (stabilization S6) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Spec gap: import's worklog ordering describes the output, not the operation

Target: docs/v0-spec.md §6.2, the `import` verb row (around the "must append worklog rows in ascending per-epic order" sentence), with a mirrored addendum to docs/v0-entity-state-reference.md's §10.1 "Ordering and materialization" row and the worklog producer-list item (iv). Delta: add one sentence stating that within each epic the importer sorts the resolved episodes by resolved date (git-derived date, then explicit date field, then import time) before assigning seq, and that corpus/input order is preserved only as the tiebreak when two rows resolve to the same date. Current wording ("appended in ascending per-epic order") states the resulting seq column's shape and is technically true of the output, but a reader cannot tell from it that corpus order is discarded as the primary key. Code (internal/verb/import_insert.go:636-658) already implements and documents this correctly (own doc comment cites INV-269/443); no code change needed, only the spec/reference sentence.

## Evidence anchor

internal/verb/import_insert.go:638-643 — `sort.SliceStable(rows, func(i, j int) bool { if rows[i].date != rows[j].date { return rows[i].date < rows[j].date }; return rows[i].order < rows[j].order })` — primary key is the resolved `date`, corpus `order` is only the tiebreak; seq is assigned afterward at :648-649 from the post-sort index. docs/v0-spec.md:849 states only the output shape — "The importer must append worklog rows in ascending per-epic order (the contiguity trigger fires on INSERT)" — and never states that the corpus is re-sorted by resolved date or that corpus order survives only as a same-date tiebreak.
