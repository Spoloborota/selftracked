# Change: enabling takes two commands

Target: `docs/v0-spec.md` at revision 3.170 — §9 stage 1 and §11's
preamble. Revision bump: **the next free revision** at application. Size
class **light** (a wording change that alters no rule: the stage's command
list). Task **#257**, epic `plugin-implementation`, story S3.

## Rationale

Live verification (`docs/research/2026-10-03-plugin-live-verifications.md`,
F1): with `defaultEnabled: false`, `claude plugin install
selftracked@selftracked --scope project` writes `"selftracked@selftracked":
false` and prints "disabled by default — enable it with: claude plugin
enable"; the hooks and skills load only after `claude plugin enable
selftracked@selftracked --scope project`. The stage-1 text names one
command where the harness needs two.

## Inline delta

### Edit 1 — §9 stage 1

Before:

```
   nowhere else: `claude plugin install selftracked@selftracked --scope
   project` (or the `/plugin` menu), the marketplace having been added at
   its `stable` ref (§11). The manifest sets `defaultEnabled` to false, so
   a user-scope install activates nothing; a collaborator runs the same
   install once in their clone. This is the one stage the adoption skill
```

After:

```
   nowhere else: `claude plugin install selftracked@selftracked --scope
   project`, then `claude plugin enable selftracked@selftracked --scope
   project` (or the `/plugin` menu), the marketplace having been added at
   its `stable` ref (§11). The manifest sets `defaultEnabled` to false, so
   an install alone, at any scope, activates nothing — the enable is the
   second command, and the team-enable fragment (stage 7) carries the
   same setting for collaborators; a collaborator without it runs both
   commands once in their clone. This is the one stage the adoption skill
```

### Edit 2 — §11 preamble

Before:

```
for the user**: its manifest sets `defaultEnabled` to false, adoption begins
with a project-scope install (§9, stage 1), and its hooks therefore never
```

After:

```
for the user**: its manifest sets `defaultEnabled` to false, adoption begins
with a project-scope install and enable (§9, stage 1), and its hooks
therefore never
```

### Edit 3 — §1, revision history

Before:

```
(rev 3.170) → this revision.
```

After:

```
(rev 3.170) → enabling takes two commands: stage 1 names the `enable` that
follows the project-scope install (`enabling-takes-two-commands`, §9, §11;
live verification of task **#257**)
(rev the next free revision) → this revision.
```

## Status

Accepted — a measured fact of the harness, not a design choice; applied
2026-10-03 as revision 3.171 by the commit that carries this proposal.
Size class: light. Review tier under `.claude/critic-lenses.md` §0: LIGHT,
held with story S3's round (task **#386**) — round held: `docs/research/2026-10-03-386-critic-round-outcome.md`. An independent verifier
re-derived it on 2026-10-03.

## Ratification

The owner's rulings of 2026-10-02 (the plugin is enabled only per project,
`defaultEnabled` false) stand; this records what the harness requires to
honour them, recorded in English by meaning.
