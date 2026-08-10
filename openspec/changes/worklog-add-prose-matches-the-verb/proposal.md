# Change: `worklog add`'s prose matches the verb — three refusals, and the smaller-seq clause is re-homed to the insert

Status: **accepted** · raised by task #154, which carries the two
documentation residues task #116's landing recorded · review tier FULL
(plan §5) · accepted by delegated ruling under the PO #139 autonomous
regime 2026-08-10, overridable until push · applied to the spec the same
day

## Proposal

Two corrections to prose that describes `worklog add`. Neither changes
behaviour; both state what the verb has always done.

**(i) Manual `worklog add` carries THREE refusals, not two.** Target:
`docs/v0-spec.md` §6.2's `worklog` row (whose "Both refusals an agent meets
here" enumerates two) and the entity reference's §5.4.1 sentence "Two
manual-append refusals are normative about **what they name**". Delta: the
third is `--corrects` on a **V-row** — "a V-row is not a correction; drop
`--corrects`" — which no document names, while both documents state that
`--corrects N` applies to any story and thereby imply the combination is
legal. The refusal exists because a V-row is a post-close validation row
and has nothing to correct. In the same sentence the **class pairing** is
stated: `worklog add`'s verb-body refusals pair JSON code `usage` with
**exit 1**, per §6.1's scoping of the word (amendment
`usage-names-a-code-not-an-exit-class`); today's prose names the token
without the exit, which reads as the exit-2 dispatcher class it is not.

**(ii) The smaller-seq clause is enforced by the insert mechanism, not by
a verb-level test.** Target: `docs/v0-spec.md` §7 R4 (which attributes the
whole `corrects` shape to "the verb-level rules, §5.7/§6.2, re-checked
here") and the entity reference's E-WORKLOG invariant (c) (which calls the
same set "verb-level rules re-checked by R4"). Delta: of that set, the
**original-row** and **matching-state** clauses are verb-level and
re-checked by R4; the **smaller-seq** clause is a property of the insert —
a new row's `seq` is `MAX(seq)+1` for the epic, so every appended row's seq
exceeds every existing one and no verb call can name a target that is not
smaller. `validateCorrection` carries no smaller-seq test for that reason,
and calling it a verb rule sends a reader looking for a check that is
absent by construction. R4 still re-checks the clause, which is what makes
it a rule about the **table** rather than about the verb: a raw-SQL or
migration-produced row can violate it where a verb cannot.

No code is routed: both halves state behaviour already shipped.

## Evidence anchor

Task #154 (`git show HEAD:.selftracked/dump.sql`, tasks row 154, created
2026-08-10), carrying the two residues recorded in #116's DONE note.

Code, read this pass: `internal/verb/worklog.go:106-128` —
`validateForm`'s V-row branch refuses `refuse("usage", "a V-row is not a
correction; drop --corrects")` at `:108-110`, the non-V/non-corrects branch
refuses `usage` at `:120-122`, and `requireClosedEpic` (`:130-150`) refuses
`not-closed` at `:146-147`: three refusals, all through the verb-body
`refuse` family. `:59-63` — the INSERT computes `seq` as
`COALESCE((SELECT MAX(seq) FROM worklog WHERE epic = ?1), 0) + 1`.
`:244-261+` — `validateCorrection` tests target existence, the
non-correction role and state equality, and carries no seq comparison.
The exit/code pairing is `docs/v0-spec.md` §6.1 (rev 3.45, amendment
`usage-names-a-code-not-an-exit-class`).
