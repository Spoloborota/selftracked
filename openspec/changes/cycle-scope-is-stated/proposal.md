# Change: the acyclicity invariant states its graph — per link type, so a mixed-type loop is legal

Status: **accepted** · raised 2026-08-10 by task #138 (register candidates
from the phase-3 design; evidence in
docs/research/2026-08-10-138-register-candidates.md, item 5) · files the
silence as SS-64 · review tier FULL (plan §5) · accepted by delegated ruling under the PO #139 autonomous regime 2026-08-10, overridable until push · applied to the spec the same day

## Proposal

Target: docs/v0-spec.md §5.6's schema comment and §6.2's `rel` row — the
clause "refuses cycles (depends/supersedes)". Delta, one sentence: state
that acyclicity is computed **per link type** — the `depends` graph and
the `supersedes` graph are each acyclic on their own, a loop mixing the
two types is a legal state, and `rel cycles` reports per-type cycles
only. This ratifies the shipped behaviour: `wouldCycle` walks edges of
the single type being added (internal/verb/relations.go:152-179,
`outEdges` filters `type = ?`), and `relCycles` scans the two types in
separate recursive CTEs (:266-287). Without the sentence, "refuses
cycles" reads equally as a union claim, and a reader auditing the graph
would call the accepted mixed loop (`A depends B`, `B supersedes A` —
probe: both exit 0, `rel cycles` prints "no cycles") a defect. The
alternative — union acyclicity — is a code change with a migration
question (existing mixed loops would become unrepresentable) and no
stated motivation: the two types answer different questions (ordering
work vs replacing it), and a mixed loop asserts no contradiction the way
a same-type loop does.

## Evidence anchor

internal/verb/relations.go:139-148 (`wouldCycle(ctx, tx, typ, from,
to)` — the single added type), :177-179 (`outEdges`: `SELECT to_task
FROM task_links WHERE from_task = ? AND type = ?`), :266-287
(`relCycles` loops `[depends, supersedes]` with `type = ?1` inside the
CTE). Sandboxed probe 2026-08-10: `rel add 1 depends 2` exit 0; `rel add
2 supersedes 1` exit 0; `rel cycles` → "no cycles"; same-type control
`rel add 2 depends 1` → `{"code":"cycle"}` exit 1. verify has no rule
over these two types (docs/v0-spec.md §7 R7 is `duplicates` chains
only).
