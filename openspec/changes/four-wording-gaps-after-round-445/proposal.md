# Change: four wording gaps after round 445

Target: `docs/v0-spec.md` at revision 3.204 — §9 stage 6, §11.2 and the
revision history. Revision bump: **3.205**. Size class **light**. Task
**#457**, epic `plugin-implementation`, story S6.

## Rationale

The closing critic round of story S3 left four wording candidates
(`docs/research/2026-10-04-445-critic-round-outcome.md`, rows T-9, T-11,
T-12 and K-11), ruled into one light amendment on 2026-10-04
(`docs/research/2026-10-04-round-445-owner-rulings.md`). §11.2 says the
hook states the rule "every session" while §11.1 limits it to a session
started at the repository's root; §9 stage 6 names "a `.claude/rules/`
entry" while R18 reads exactly `.claude/rules/selftracked.md`, and
offers every legacy copy for removal while the adoption skill already
spares the file the chosen option writes; and the skill's option C
copies the rule text's closing line, "The state below …", into a file
with no state below it. No rule changes: each edit states what the
code, R18 or the skill already does.

## Inline delta

### Edit 1 — §9 stage 6, the rules entry

Before: ``one, a `.claude/rules/` entry, or nothing at all — relying on the plugin``

After: ``one, `.claude/rules/selftracked.md`, or nothing at all — relying on the plugin``

### Edit 2 — §9 stage 6, the legacy copies

Before: `and each legacy copy stage 2 found is offered for removal, diff first.`

After: ``and each legacy copy stage 2 found is offered for removal, diff first, except the file the chosen option writes (`AGENTS.md` or `.claude/rules/selftracked.md`), which is then R18's evidence.``

### Edit 3 — §11.2, when the hook states the rule

Before: `session hook every session — rule text plus state, in a tracked repository`

After: `session hook in every session started at the repository's root (§11.1) — rule text plus state, in a tracked repository`

### Edit 4 — §1, revision history

Before:

```
(rev 3.204) → this revision.
```

After:

```
(rev 3.204) → four wording gaps
after round 445 (`four-wording-gaps-after-round-445`, §9, §11.2; epic
`plugin-implementation`, story S6, task **#457**)
(rev 3.205) → this revision.
```

The fourth gap is skill text, outside the specification: option C of
the adoption skill writes the rule text without its closing line and
ends with the data sentence the other options carry.

## Status

Accepted; applied. Size class **light**; review tier LIGHT
(`.claude/critic-lenses.md` section 0).

## Ratification

Owner's ruling, 2026-10-04, by meaning: the four candidates are one
light amendment, re-classed full before the edit where one changes a
rule (#457).
