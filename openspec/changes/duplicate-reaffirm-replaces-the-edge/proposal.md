# Change: a DUPLICATE re-affirmation replaces the duplicates edge — set-status maintains its own link

Status: **accepted** · raised 2026-08-10 by hardening S4 (task #93's
landing) · review tier FULL (security-and-leak lens rode the S4 close) · accepted by delegated ruling under the PO #139 autonomous regime 2026-08-10, overridable until push · applied to the spec the same day

## Proposal

Target: docs/v0-spec.md §5.6's clause "written ONLY by `set-status
--dup-of` and removed ONLY by `reopen`". Delta, one sentence: a
re-affirmation — `set-status DUPLICATE --dup-of` on a task already
DUPLICATE — REPLACES the existing duplicates edge inside the same
transaction (delete + insert), so exactly one edge per DUPLICATE task
ever exists (R7's invariant), and a same-target repeat is a clean
self-edge rather than a raw PRIMARY KEY abort. The replace is
`set-status` maintaining the edge it alone writes, not a widening of
the remover set: no other verb gains deletion rights, and `reopen`
stays the only remover of a DUPLICATE task's edge outside
re-affirmation. Why ratify rather than revert: without the replace, a
legitimate verb call corrupts R7 (two edges against one dup_of — the
adjudicated defect #93); the alternative reading (refuse re-affirmation
entirely) contradicts the oracle's SS-2 answer for tasks
(rewrite-plus-event) and would leave a mis-filed duplicate
uncorrectable without a reopen round-trip.

## Evidence anchor

internal/verb/tasks.go writeDuplicatesLink (delete+insert, one
transaction; landed with #93); the audit's C-1 finding
(docs/research/2026-07-27-model-vs-code-divergence-audit.md §2.1);
TC-REG-01's contract row and fixture; R7's invariant (spec §7).
