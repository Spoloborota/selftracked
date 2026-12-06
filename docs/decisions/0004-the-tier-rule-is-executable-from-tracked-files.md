# ADR 0004: the tier rule is executable from tracked files

- **Status:** accepted
- **Date:** 2026-09-09
- **Deciders:** repository owner

## Context

ADR 0003 installed the review tier table and the three rules that were meant
to make the grading real. Critic round R1 found four gaps in that text
(`docs/research/2026-09-08-r1-critic-round-outcome.md`).

The verifiability clause now says three different things in its three homes.
The rule home has a proposal's status name the round's dated outcome document
under `docs/research/` (`.claude/critic-lenses.md:29-32` (at HEAD `d271e3e`)), while ADR 0003
(`:42-43`) and the proposal that ratified it
(`openspec/changes/the-review-tier-follows-the-riskiest-object/proposal.md:53-55`)
have it name the round's ledger path. A ledger path resolves only inside a
gitignored directory, so a clone cannot follow it and the clause is not
checkable from tracked files; the round names this divergence as a class it
carries rather than fixes, because a review round may not edit an accepted ADR
or a ratified proposal (`:61-67`, `:79-82`).

Three further questions were left for a ruling rather than a review: which
domain lenses a MEDIUM round may pick from, who triggers the pre-publication
sweep and on what event, and whether the tier rule binds edits to its own rule
homes (`:83-87`).

An ADR is immutable once accepted — a reversal is a new ADR that supersedes,
never an edit (`docs/decisions/README.md:3-4`). Clause (b) of ADR 0003 is
therefore superseded here and restated, not corrected in place.

## Decision

We will make the tier rule executable from tracked files alone, in four parts.

1. A proposal's status names the round's dated outcome document under
   `docs/research/`, states "LIGHT, no round, class = `<object class>`", or,
   for prose the sweep of rule (a) covers, states "<tier>, round replaced by
   the sweep of rule (a)" and names the sweep's dated outcome document once
   the sweep has run. This restates and supersedes clause (b) of ADR 0003,
   whose "ledger path" form points outside the tracked tree.
2. A MEDIUM round's domain lens is one of exactly three — **normative
   consistency** (the object does not contradict its own other stated homes),
   **domain correctness** (the rule, threshold, refusal text or acceptance
   criterion is substantively right for what it gates), **citation accuracy**
   (every citation the object rests on resolves at HEAD and supports the
   claim) — with security-and-leak as the fixed second lens.
3. The pre-publication sweep of ADR 0003's rule (a) starts on the owner's word
   and runs before the owner publishes; an agent never initiates it and never
   publishes (non-negotiable 6, `.claude/CLAUDE.md:44-45`).
4. The tier rule binds edits to its own rule homes — `.claude/critic-lenses.md`,
   the non-negotiables and Conventions of `.claude/CLAUDE.md`,
   `openspec/README.md`, and the ADRs — from 2026-09-09 forward, not
   retroactively.

All four are written into `.claude/critic-lenses.md` §0, which stays the single
rule home; this ADR decides them and does not become a second home.

## Consequences

Easier: a proposal's declared tier is now checkable by a reader who has only
the tracked tree, because the artifact it names is tracked; a MEDIUM round's
lead picks its domain lens from three named options instead of deriving one,
which makes two MEDIUM rounds comparable; and the sweep has one trigger and one
actor, so it can neither be started by an agent nor forgotten silently before a
publication.

Harder: a MEDIUM round can no longer reach for a lens outside the three when
the object would suit one better — the escalation is upward to FULL, not
sideways; every edit to a rule home now carries a round of its own or waits for
the next sweep, which slows rule maintenance; and the closed lens list is the
second repository-level override of the plugin's dynamic per-object lens
derivation, after the fixed two-lens count of a MEDIUM round, so the two
vocabularies drift further apart and the plugin's derivation is now
authoritative here only inside a FULL round.

Locked in: the outcome-document form of the verifiability clause, and with it
the rule that nothing a tracked file must be checkable against may live only
under a gitignored path.

## Evidence

`docs/research/2026-09-08-r1-critic-round-outcome.md` (the four gaps, and the
round's own account of why it could not close them);
`docs/research/2026-09-09-r1-queue-rulings.md` (the owner's rulings this ADR
records); `docs/research/2026-09-05-review-depth-by-object-class.md` (the
measurements ADR 0003 rests on, including the lens names of the FULL panel);
ADR 0003, whose clause (b) this supersedes.
