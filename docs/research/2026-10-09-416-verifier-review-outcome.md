# #416: verifier review of the single-writer statement

Date: 2026-10-09. Task #416, epic `plugin-implementation`, story S5.
Object: the change proposal
`openspec/changes/init-states-the-single-writer-thesis/proposal.md`
(spec revision 3.200), `init`'s new line, and the argument of
`docs/research/2026-10-09-416-the-tracker-branch-key-needs-a-schema-version.md`
that option B waits for the next schema version. The review the
proposal's tier requires was replaced, on the owner's word of
2026-10-09, by an independent verifier under the main loop's
adjudication.

## 1. Answer

ACCEPTABLE, no blocker and no major finding; both minor findings were
applied. The verifier found the B deferral forced by the specification
and the code as written — no sanctioned way to add a configuration key
under schema version 3 — and named one call as the owner's: whether B
waits for the next planned schema version or gets one of its own.

## 2. Findings

| Id | Finding | Disposition |
|---|---|---|
| V-1 | `init`'s line added advice §9 does not state ("merge one before the other writes") | Applied: the clause is dropped |
| V-2 | The research document's quote pointed at §8.5 step 4, while its words are §6.2's `config` row | Applied: the quote is §6.2's, verbatim, and §5.1 and §8.5 are named for the load door's refusal |

## 3. Left to the owner

Option B (the configuration key and the refusal on another branch) is
not landed. Task #416 stays open on it, and when B lands is a scheduling
call between this epic's story S5 and the schema version that story S4
of `schema-review` plans.

## 4. Gates

`make gates` exit 0 on the tree carrying this change and the
`divergence-recovery-says-what-it-reverts` change together, before the
two minor fixes; `go test -count=1 ./internal/scaffold/` exit 0 after
them.
