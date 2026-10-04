# Change: the layout stage offers the class documents

Target: §9's staged adoption, stage 5 (`docs/v0-spec.md`, the line
beginning `5. **Layout**`), and the same stage in the accepted proposal
`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md` (Edit 4's
After text, the line beginning `> 5. **Layout**`). Size class **light**.

## Rationale

Edit 3 of the plugin proposal says the class-contract READMEs and the ADR
`_template.md` "are offered at the layout stage below"; stage 5 names no
such offer (found by the independent verifier of task **#381**,
2026-10-03). One sentence closes the gap; no rule changes.

## Inline delta

Before (both files; the proposal's copy carries a `> ` prefix on each line):

```
   (`paths set`); the default is everything under `.selftracked/`. The same
   stage asks whether `STATE.md` stays in the instance or goes to the
```

After:

```
   (`paths set`); the default is everything under `.selftracked/`. For each
   root it keeps, the stage offers the class-contract README and, for the
   ADR class, the `_template.md`, diff first. The same
   stage asks whether `STATE.md` stays in the instance or goes to the
```

## Status

Accepted (a wording clarification under the plugin proposal's 2026-09-06
ratification; no rule, threshold or criterion changes); applied (spec 3.166).
Review tier under `.claude/critic-lenses.md` §0: LIGHT,
no round, class = wording clarification.
Critic round #386 read it with the commit it landed in; round held:
`docs/research/2026-10-03-386-critic-round-outcome.md`.

## Ratification

Owner ruling of 2026-09-06 (the plugin proposal accepted as written, Edit
3's offer included); the owner's standing instruction of 2026-10-03 that
the session proceeds autonomously on this epic.
