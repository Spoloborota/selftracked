# The testing spec's review-tiers bullet states the current rule first

## Rationale

`docs/v0-refactoring-testing-spec.md:377-396` (before this change) defines
FULL/MEDIUM/LIGHT by reviewer presence, calling itself the live authority
for phase-4 tiers, while its last sentence defers work after 2026-09-05 to
ADR 0003's object-class table at `.claude/critic-lenses.md:17-21` under
those same names. R1 named this at
`docs/research/2026-09-08-r1-critic-round-outcome.md:86-88`.

## Inline delta

### §6 "Review tiers" bullet (`docs/v0-refactoring-testing-spec.md:377-396`)

Before:
```
- **Review tiers.** Three tiers, defined here in place: **FULL** —
  verification commands, a fresh-context reviewer, and the full review
  checklist; mandatory for the batch-story closes of B1 and B2 and for
  the close audit. **MEDIUM** — verification commands plus one
  fresh-context reviewer, without the full checklist. **LIGHT** —
  verification commands only, no reviewer. The vocabulary is restated
  from the bootstrap execution plan §5, which froze at S10 close as a
  historical record; THIS specification is the live authority for
  phase-4 tiers, and the three names are written in upper case
  throughout. Applied: B1 and B2 land under FULL — a fresh-context critic
  round per the `critic-ledger` plugin, which on 2026-08-13 replaced the
  retired `.claude/rules/critic-protocol.md`, with the standing
  security-and-leak lens; B3–B6 land under MEDIUM — a fresh-context reviewer
  re-running the verification commands. No batch lands under
  LIGHT: a batch that gets a reviewer pass at all is MEDIUM by
  definition, and the third tier is stated for completeness. Stories
  S1 and S8 (infrastructure) take MEDIUM; S9 (epic-close audit) takes
  FULL. For work after 2026-09-05 the tier follows the riskiest object
  class the change touches (ADR 0003, `.claude/critic-lenses.md` §0); the
  phase-4 assignments above stand as recorded.
```

After:
```
- **Review tiers.** The tier of a change follows the riskiest object class
  it touches (ADR 0003; the table and its rules in
  `.claude/critic-lenses.md` §0), and the three names FULL, MEDIUM and
  LIGHT mean what that table says: a full panel, two lenses, no round.
  Phase 4 was reviewed before that rule under a definition by reviewer
  presence, kept here as a historical record only and not as a live
  definition: FULL — verification commands, a fresh-context reviewer and
  the full review checklist (the batch-story closes of B1 and B2, and S9,
  the epic-close audit; B1 and B2 ran as a fresh-context critic round per
  the `critic-ledger` plugin, which on 2026-08-13 replaced the retired
  `.claude/rules/critic-protocol.md`, with the standing security-and-leak
  lens); MEDIUM — verification commands plus one fresh-context reviewer
  (B3–B6, S1 and S8); LIGHT — verification commands only, no reviewer (no
  batch). The vocabulary came from the bootstrap execution plan §5, frozen
  at S10 close. Those phase-4 assignments stand as recorded.
```

### Revision line (3) and §8 history

Before: `Revision 2, 2026-08-10.`; no Revision 3 entry.

After: `Revision <the next free revision>, 2026-09-09.` / appended:
```
- Revision <the next free revision> (2026-09-09, epic `process-review`, story S5's queue
  rulings): the §6 "Review tiers" bullet states the current rule (ADR
  0003, tier by riskiest object class) first, keeping the phase-4
  reviewer-presence definitions as history only. No batch membership,
  order, seam or acceptance clause changed; no tier assignment is renamed.
```
The applying commit assigns the number (`openspec/README.md`, "Revision
number").

## Status

Accepted; applied. Size class: full — the edit moves which text holds the
live tier definition, and an uncertain class takes the higher tier. Review
tier under ADR 0003: MEDIUM (a tier definition), round replaced by the sweep
of rule (a); the sweep's dated outcome document is named here once the
sweep has run.

## Ratification

Owner ruling, 2026-09-09, recorded by meaning: the two definitions are
reconciled in the one place that carries the older one; the phase-4
definition stays as history; nothing is renamed. Tracker: story
`epic:process-review/S5`; rulings record
`docs/research/2026-09-09-r1-queue-rulings.md`.
