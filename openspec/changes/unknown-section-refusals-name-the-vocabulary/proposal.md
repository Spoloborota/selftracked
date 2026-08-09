# Change: the import format-refusal message the oracle describes is structurally unreachable

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.61 spec-side (stabilization S6; code routed as a task) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: openspec/changes/an-import-that-inserted-nothing-refuses, plus the import row in docs/v0-spec.md §6.2 and the "refusal message distinguishes two causes" row in docs/v0-entity-state-reference.md §10.1. Delta: the spec sentence claims the nothing-recognized message redirects "a reader who mis-cased a heading or wrote a bare table with none", but md-table refuses an unrecognized heading inside the reader (internal/verb/import_mdtable.go:57-58) before the verb-level empty-corpus test (internal/verb/import.go:195-196) runs, and that earlier message names neither the format nor its accepted headings — so only the bare-table half of the stated audience is served. The addendum states one of two positions: either the reader-level unknown-section refusal is the intended home for a mis-cased heading, and the spec drops the mis-cased clause from the empty-corpus rationale and gains a sentence specifying that refusal's own message contract; or the mis-cased case belongs in the empty-corpus branch, and the reader-level refusal must carry the format and vocabulary the spec promises. Either way the stale rationale comment at internal/verb/import.go:250-251 is corrected in the same change, since it repeats a promise the code does not keep.

## Evidence anchor

internal/verb/import_mdtable.go:57-58 (read this run): `if _, ok := knownColumns[sec.kind]; !ok {` / `return corpus{}, refuse("format", "unknown section %q", sec.kind)` — the reader refuses before internal/verb/import.go:195-196 (`if c.rows() == 0 {` / `return refuseEmptyCorpus(data, reader, file)`). The spec's rationale for the nothing-recognized message is at docs/v0-spec.md:849: "redirecting a reader who mis-cased a heading or wrote a bare table with none". The code's own comment at internal/verb/import.go:250-251 repeats it ("usually a mis-cased heading or a bare table with none above it").
