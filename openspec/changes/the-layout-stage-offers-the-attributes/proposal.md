# Change: the layout stage offers the attributes

Target: `docs/v0-spec.md` at revision 3.205 — §9 stage 5 and the
revision history. Revision bump: **3.206**. Size class **full** (the
stage gains an offer). Task **#417**, epic `plugin-implementation`,
story S6.

## Rationale

`docs/research/2026-10-02-adoption-friction-group-a-git-and-team.md`,
finding 5 (lines 134-166): the tracked dump rides most commits (576 of
971 here) with lines up to 15,587 characters, and nothing folds it out
of a pull request's diff; option A, a `linguist-generated=true`
attribute, makes GitHub hide it by default. The owner's ruling after
round 445 (`docs/research/2026-10-04-round-445-owner-rulings.md`) adds
an end-of-line pin to the same offer: a clone made with
`core.autocrlf=true` checks `dump.sql` out with CRLF and `strk load`
refuses it (reproduced), and `init` writes no attributes. The
repository's `.gitattributes` is the adopter's file, so a stage offers
the lines rather than `init` writing them. The README already states
options A and D (its "Readable on demand, quiet in review" bullet), not
the end-of-line pin; this change puts the offer in the stage.

## Inline delta

### Edit 1 — §9 stage 5

Before:

```
   suggestion shaped by the repository's language, and the empty value is
   the opt-out.
```

After:

```
   suggestion shaped by the repository's language, and the empty value is
   the opt-out. The stage also offers two lines for the repository's
   `.gitattributes`, the adopter's file, diff first (amendment
   `the-layout-stage-offers-the-attributes`): the tracked dump, and
   `STATE.md` where the stage just put it, each marked
   `linguist-generated=true eol=lf` — the first attribute folds them out
   of a pull request's diff on GitHub, the second keeps a clone made with
   `core.autocrlf=true` from checking the dump out with CRLF, which `load`
   refuses. Nothing records the answer: the file is the adopter's and no
   rule reads it.
```

### Edit 2 — §1, revision history

Before:

```
(rev 3.205) → this revision.
```

After:

```
(rev 3.205) → the layout stage
offers the attributes: `linguist-generated=true eol=lf` for the tracked
dump and `STATE.md` (`the-layout-stage-offers-the-attributes`, §9; epic
`plugin-implementation`, story S6, task **#417**)
(rev 3.206) → this revision.
```

Non-spec text: the adoption skill's stage 5 carries the offer and its
two lines; the stage-9 summary names the answer.

## Status

Accepted; applied. Drafted 2026-10-09; size class **full**; review tier
by `.claude/critic-lenses.md` section 0, replaced on the owner's word of
2026-10-09 by an independent verifier under the main loop's
adjudication; outcome in the dated document the applying commit names.

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 5 accepted as recommended,
options A plus D (#417). Owner's ruling, 2026-10-04, by meaning: the
same stage offers an end-of-line pin for the instance's tracked files.
Owner's word, 2026-10-09, by meaning: work autonomously and replace full
critic rounds with independent verifiers. Beyond the rulings, this text
decides: the offer sits in stage 5, where `STATE.md`'s location is
chosen, and no `adopt.*` key records it.
