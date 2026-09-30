# The applier re-finds the Before text

## Rationale

An accepted proposal can wait while its target moves. Of the two accepted,
unapplied proposals measured on 2026-09-27, one had a Before block that no
longer matched for a content reason, and nothing checked for it
(`docs/research/2026-09-27-three-architectural-risks.md:53-86`). On
2026-09-30 a warn-only or failing gate step was weighed and set aside in
favour of one procedure rule
(`docs/research/2026-09-30-three-owner-questions-verified.md`, section
"#354"). That rule is Edit 1.

`openspec/README.md` is reached only through non-negotiable 1 of
`.claude/CLAUDE.md`, which names it as read "when a proposal is
drafted". Two of its rules already act later: the size check before the
applying commit and the revision number the applying commit assigns.
Edit 1 adds a third. An applier or a round-opener is never sent to the
file (`docs/research/2026-09-30-three-risks-validated.md`, "Risk 1").
Edit 2 fixes the pointer.

## Inline delta

### Edit 1 — `openspec/README.md`

Before (lines 6-7):

```
This file holds the one rule that is read only while a proposal is being
drafted.
```

After:

```
This file holds the rules read while a proposal is drafted and before
it is applied.
```

And a new last section, after "Revision number":

```
## Before text

An accepted proposal can wait while its target moves on. Before its
review round opens, and again before its applying commit, the applier
re-finds every Before block at HEAD, byte for byte; a revision-history
Before block is expected to differ (see "Revision number"). A block that
no longer matches is rebased in the proposal first, never adapted in the
target while applying.
```

### Edit 2 — `.claude/CLAUDE.md`, non-negotiable 1

Before:

```
   their caps are in `openspec/README.md`, read when a proposal is
   drafted. Evidence lives under `docs/research/` and is cited, never
   restated.
```

After:

```
   their caps are in `openspec/README.md`, read when a proposal is
   drafted, before its review round opens and before it is applied.
   Evidence lives under `docs/research/` and is cited, never restated.
```

## Status

Applied 2026-09-30; size class **full**, since both edits are rule text.
Edit 1 landed in commit `8a9a4f5` with the ruling on #354 but without
this record. Rule (e) of `.claude/critic-lenses.md` §0 grades an edit to
`openspec/README.md` like any other, and this proposal supplies that
grading. Edit 2 lands in the commit that adds this file. Review tier per
`.claude/critic-lenses.md` §0: MEDIUM, round replaced by the sweep of
rule (a); class = normative procedure text. An independent verifier
checked both edits before the applying commit and returned PASS, with
two wording notes on this Status, both taken.

## Ratification

The owner's word of 2026-09-30, recorded in English by meaning. First:
decide the pending questions by the main session's recommendations after
separate agents have checked them. That ruled #354 option B, which is
Edit 1. Second: validate the three named risks with separate subagents and
fix those that are real and serious. That covers Edit 2.
