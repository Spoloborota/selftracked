# ADR 0003: the review tier follows the riskiest object the change touches

- **Status:** accepted
- **Date:** 2026-09-05
- **Deciders:** repository owner

## Context

Three review tiers — LIGHT, MEDIUM, FULL — have existed since the
bootstrap plan (D-EP7, `docs/v0-execution-plan.md:294-308`) and are
restated as the live definition in `docs/v0-refactoring-testing-spec.md:377-394`.
Their trigger reads "FULL is mandatory for anything touching the spec".
Every amendment touches the spec, so the grading never operated: over the
whole history 98 proposals declare FULL, 1 MEDIUM, 0 LIGHT, while 21 rounds
were actually held on 144 amendments and no proposal cites the round it
declares (`docs/research/2026-09-05-review-depth-by-object-class.md`, as
of dump 6a33193453b0).

Serious findings are not evenly distributed over what is reviewed. Per
item, hooks and scripts yield 5.00 serious findings, normative contract
text 1.29, Go code 0.67, pure wording 0.00. Two simulations over the
reviewed history bound the trade-off: choosing the tier by the riskiest
object class touched loses 1 serious finding of 71; removing documents
from rounds altogether loses 32 of 87, including every leak-class finding,
none of which any gate, test or hook has ever caught. A full round costs
9 agents and 43 minutes; a two-lens round projects to 2–3 agents.

The installed `critic-ledger` plugin plans a "profile" mechanism that
scales verification depth inside a running round by the number of
findings. It does not choose whether a round runs, and it has no
"no round" state.

## Decision

We will choose the review tier by the riskiest object class the change
touches, uncertainty resolving upward: FULL for code, scripts, hooks, the
`Makefile`, the database schema, the security boundary, any document as a
whole before publication, and a story or epic close; MEDIUM (domain lens
plus security-and-leak) for normative contract text; LIGHT (no round,
pre-commit checks plus the lead agent's read) for wording that changes no
rule, threshold or criterion. A sweeping FULL round over all changed
tracked prose precedes any publication. The tier is verifiable: a proposal
names the round's ledger path or states "LIGHT, no round, class = X". The
table lives in `.claude/critic-lenses.md` §0; "tier" is this repository's
word, "profile" stays the plugin's.

## Consequences

Easier: an ordinary contract amendment drops from about nine agents to two
or three, and a wording fix needs no round at all; the declared tier
becomes checkable instead of a formula; the pre-publication sweep keeps
the one class of finding — leaks — that only prose review has ever caught.

Harder: one serious finding in seventy-one, by the measured history, goes
uncaught until the sweep; the sweep itself becomes a hard gate before
publication that nobody may skip; and the object-class reading of a change
is a judgment the lead agent makes before the work, with the upward rule
as the only guard against self-serving classification. Two things this
ADR forbids: taking documents out of rounds, and reading "code" as "Go
only" — scripts and hooks are the riskiest class measured.

## Evidence

`docs/research/2026-09-05-review-depth-by-object-class.md`;
`openspec/changes/the-review-tier-follows-the-riskiest-object/proposal.md`;
ADR 0002 (the review procedure is this repository's method, not the
tool's).
