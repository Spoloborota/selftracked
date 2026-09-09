# The tier rule is executable from tracked files

## Rationale

Critic round R1 left the tier rule's verifiability clause saying three
different things in its three homes. The rule home has a proposal's status
name the round's dated outcome document under `docs/research/`
(`.claude/critic-lenses.md:29-32` (at HEAD `d271e3e`)); ADR 0003 (`:42-43`) and the proposal that
ratified it
(`openspec/changes/the-review-tier-follows-the-riskiest-object/proposal.md:53-55`)
have it name the round's ledger path. That path resolves only inside a
gitignored directory, so a clone cannot follow it and the clause is not
checkable from tracked files. The round records the divergence as a class it
carries rather than fixes, because a review round may not edit an accepted ADR
or a ratified proposal
(`docs/research/2026-09-08-r1-critic-round-outcome.md:61-67`, `:79-82`).

The same round left three questions of ruled design open: which domain lenses
a MEDIUM round may pick from, who triggers the pre-publication sweep and on
what event, and whether the tier rule binds edits to its own rule homes
(`docs/research/2026-09-08-r1-critic-round-outcome.md:83-87`). The owner has
now ruled all four (`docs/research/2026-09-09-r1-queue-rulings.md`).

An ADR is immutable once accepted — a reversal is a new ADR that supersedes,
never an edit (`docs/decisions/README.md:3-4`). So the fix is ADR 0004
superseding clause (b) of ADR 0003 and restating it, without editing ADR
0003 itself, the ratified proposal's status pointing at this change, and the
rule home ratified as it stands plus the three new rulings.
The evidence for the tier scheme itself is not restated here; it is in
`docs/research/2026-09-05-review-depth-by-object-class.md`.

## Inline delta

### A. `docs/decisions/0004-the-tier-rule-is-executable-from-tracked-files.md` — new file

Before: no file.

After:

```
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
   publishes (non-negotiable 6, `.claude/CLAUDE.md:52-53`).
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
```

### B. `openspec/changes/the-tier-rule-is-executable-from-tracked-files/proposal.md` — new file

Before: no file.

After: this proposal.

### C. `.claude/critic-lenses.md` — §0, the rules paragraph

Before:

```
Three rules make the grading real. (a) A sweeping FULL round over all
changed tracked prose precedes any publication and, for the prose it
covers, replaces the per-amendment LIGHT and MEDIUM rounds, which no
longer hold there, and it is where leak-class findings are caught; a
sweep that has been held is recorded as a dated document under
`docs/research/`, so a reader of tracked files alone can tell whether it
has run. (b) The tier is verifiable:
a proposal's status names the round's dated outcome document under
`docs/research/`, or states "LIGHT, no
round, class = <object class>". (c) "Tier" is this repository's word for the
pre-round choice; "profile" stays the `critic-ledger` plugin's word for how
deep a running round verifies. Decided by ADR 0003; evidence in
`docs/research/2026-09-05-review-depth-by-object-class.md`.
```

After:

```
Five rules make the grading real. (a) A sweeping FULL round over all
changed tracked prose precedes any publication and, for the prose it
covers, replaces the per-amendment LIGHT and MEDIUM rounds, which no
longer hold there, and it is where leak-class findings are caught; a
sweep that has been held is recorded as a dated document under
`docs/research/`, so a reader of tracked files alone can tell whether it
has run. The sweep starts on the owner's word and runs before the owner
publishes; an agent never initiates it and never publishes
(non-negotiable 6). (b) The tier is verifiable: a proposal's status names
the round's dated outcome document under `docs/research/`, states "LIGHT,
no round, class = <object class>", or, for prose the sweep of rule (a)
covers, states "<tier>, round replaced by the sweep of rule (a)" and names
the sweep's dated outcome document once the sweep has run. (c) "Tier" is
this repository's word for the pre-round choice; "profile" stays the
`critic-ledger` plugin's word for how deep a running round verifies. (d) A
MEDIUM round's domain lens is one of
exactly three: normative consistency (the object does not contradict its
own other stated homes), domain correctness (the rule, threshold, refusal
text or acceptance criterion is substantively right for what it gates), or
citation accuracy (every citation the object rests on resolves at HEAD and
supports the claim); security-and-leak stays the fixed second lens. This
closed list overrides the plugin's per-object derivation of a lens set, as
the fixed lens count of a MEDIUM round already does. (e) An edit to a rule
home of this tier rule — this file, the non-negotiables and Conventions of
`.claude/CLAUDE.md`, `openspec/README.md`, the ADRs — is graded by these
same rules, from 2026-09-09 forward and not retroactively; such an edit
takes a round of its own or rides the next sweep of rule (a). Decided by
ADR 0003 and, for (a)'s trigger, (b)'s outcome document, (d) and (e),
by ADR 0004; evidence in
`docs/research/2026-09-05-review-depth-by-object-class.md`.
```

### D. `openspec/changes/the-review-tier-follows-the-riskiest-object/proposal.md` — `## Status`, appended sentence

Before:

```
outcome `docs/research/2026-09-08-r1-critic-round-outcome.md`.
```

After:

```
outcome `docs/research/2026-09-08-r1-critic-round-outcome.md`. Clause (b)
of this delta is superseded on 2026-09-09 by ADR 0004 through
`openspec/changes/the-tier-rule-is-executable-from-tracked-files/`.
```

## Status

Accepted; applied. Size class: full. Review tier under ADR 0003: MEDIUM
(normative contract text — a tier and procedure definition), round replaced
by the sweep of rule (a); the sweep's dated outcome document is named here
once the sweep has run.

## Ratification

Owner ruling, 2026-09-09, recorded by meaning: the outcome-document form of
the verifiability clause is the one that works and stands as the rule home
already words it, so the two homes that say "ledger path" — an accepted ADR
and a ratified proposal, neither editable — are settled by a new ADR that
supersedes clause (b) of ADR 0003. A MEDIUM round's domain lens is picked from
a closed list of three, normative consistency, domain correctness and citation
accuracy, with security-and-leak fixed as the second lens; this is a
repository-level override of the plugin's per-object lens derivation, of the
same kind as the fixed lens count already is. The pre-publication sweep starts
on the owner's word and before the owner publishes, never on an agent's
initiative. The tier rule binds edits to its own rule homes from 2026-09-09
forward and not retroactively. Tracker: story `epic:process-review/S5`;
rulings record `docs/research/2026-09-09-r1-queue-rulings.md`.
