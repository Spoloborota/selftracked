# Change: the write-time control-character gate covers only C0+DEL, not the full Unicode Cc/line-separator set

Status: **accepted** · ratified 2026-08-09 by the owner (task #100) · applied rev 3.58 (stabilization S6) · raised 2026-07-27 by the phase-2 second-pass
divergence audit (epic `stabilization`, story S5; the second-pass audit
document under docs/research/ carries the finding and its adjudication)
· review tier FULL (plan §5, D-EP7) · owner ratification pending.

## Proposal (adjudicated second-pass finding)

Target: docs/v0-spec.md §8.1, the escape-contract parenthetical "control characters refused at write time" (a new change proposal; nothing under openspec/changes/ currently touches it). Delta: §8.1 must name the refused set explicitly instead of leaving "control characters" to the reader, because the implemented gate is C0 plus DEL while the phrase reads, in the Unicode sense, as the whole Cc category — and the derived invariant in docs/v0-entity-state-reference.md §2.2 inherits the wider reading verbatim. Two settlements are available and the choice is the owner's: state that the refusal is deliberately the dump-grammar-preserving set (C0 + DEL) and correct the reference's absolute "never enter the store" wording to match; or widen the write-time predicate to the full Cc category and, if the intent extends to line-structure risk in downstream renderers, to U+2028/U+2029 — a change that starts refusing input the binary accepts today and therefore travels the amendment flow before the code lands. The proposal should carry the bound established during the audit: the current narrow domain does not break the dump's one-line-per-row layout, since none of the escaping codepoints is 0x0A, so this is a wording-versus-domain reconciliation, not a serializer defect.

## Evidence anchor

internal/verb/pipeline.go:343-355 (re-read this run; the comment at 340-342 gives the motive as "so the one-line-per-row dump grammar can never be broken by data"):
343: func validateText(flagName, s string) error {
344: 	for _, r := range s {
345: 		if r < 0x20 || r == 0x7f {
Spec anchor: docs/v0-spec.md:1018-1020 — "single-quote doubling as the only escape (control characters refused at write time)", with no definition of which set "control characters" denotes. Oracle: docs/v0-entity-state-reference.md:304-306 restates that parenthetical verbatim under the heading "Control characters never enter the store".
