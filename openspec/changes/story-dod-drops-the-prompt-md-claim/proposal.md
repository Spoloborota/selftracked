# Change: the story-DoD line drops its unproven PROMPT.md claim

Target: `docs/v0-spec.md:1729`, the Story row's DoD clause.

## Rationale

`docs/research/2026-09-06-defect-triage-batch.md:137-153` (task **#250**)
confirms `docs/v0-spec.md:1729`'s parenthetical "(PROMPT.md-enforced)" is
false: neither `PROMPT.md` nor the tracked, generated
`internal/scaffold/templates/PROMPT.md` states the "DoD is a
command/invariant, never prose" discipline anywhere, so nothing in the
onboarding document teaches or enforces it. This is the research's option
(a) — drop the parenthetical — the one option that edits spec prose only
and touches no code, no template and no test golden, keeping the change
light per `.claude/CLAUDE.md` non-negotiable 1.

## Inline delta

### `docs/v0-spec.md:1729` — the Story row

Before:

> | **Story** | One increment of an epic (`S1`…); DoD is a command/invariant, never prose — an authoring discipline (PROMPT.md-enforced), not a schema/verb gate, since no check distinguishes a command from prose. |

After:

> | **Story** | One increment of an epic (`S1`…); DoD is a command/invariant, never prose — an authoring discipline, not a schema/verb gate, since no check distinguishes a command from prose. |

Nothing else on the row changes: the claim that DoD shape is an authoring
discipline verified by review rather than a schema/verb gate is untouched
and stands independently (see `openspec/changes/dod-shape-is-authoring-convention/proposal.md`,
already applied) — only the false attribution of *which* document enforces
it is removed. No rule, threshold or criterion changes.

### `docs/v0-spec.md:13` — status line

Before: `Status: **DRAFT, revision 3.134 — for owner review.**`

After: `Status: **DRAFT, revision 3.135 — for owner review.**` (re-derived
at application if another proposal lands first, per this repository's
standing practice for every spec-text edit).

### `docs/v0-spec.md:1639-1640` — revision history's closing line

Before:

> ```
> (`the-fence-covers-the-sessionstart-command`, §16; task **#262**, epic
> `pilot-rework`) (rev 3.134) → this revision.
> ```

After:

> ```
> (`the-fence-covers-the-sessionstart-command`, §16; task **#262**, epic
> `pilot-rework`) (rev 3.134) → the story-DoD line drops its unproven
> PROMPT.md claim: the parenthetical over-claimed what the generated
> onboarding document teaches (`story-dod-drops-the-prompt-md-claim`;
> task **#250**) (rev 3.135) → this revision.
> ```

## Status

Size class: **light** (at most 4 KB; wording only; no code, template or
test change). Status: **ACCEPTED 2026-09-06; applied — see the applying commit.**
Review tier per `.claude/critic-lenses.md` §0: **LIGHT — no round: the
pre-commit checks plus the lead agent's own read**, object class "a
wording clarification that changes no rule, threshold or criterion."

## Ratification

Owner ruling, 2026-09-06, recorded by meaning: "Accepted as recommended — drop the parenthetical; nothing is added to PROMPT.md." Tracker: task #250.
