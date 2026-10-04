# Change: seeded roots survive a clone

Target: `docs/v0-spec.md` at revision 3.176 — §5.2's dictionary comment,
§9's `init` paragraph and stage 5, and §1's history. Revision bump: **the
next free revision** at application. Size class **full** (`init` writes
five more files). Task **#434**, epic `plugin-implementation`, story S3.

## Rationale

Critic round #386's fork 6
(`docs/research/2026-10-03-386-critic-round-outcome.md`, "The forks frozen
to the tracker"): `init` seeds five class roots as empty directories
(`internal/scaffold/scaffold.go`, `makeDirs`), git tracks no directory,
and so a clone that runs `load` and `verify` is red on R2 once per root
(reproduced in the round on a throwaway tracker: five R2 lines). §5.2
still says a tracked README carries the seeded roots through a clone,
while §9 says `init` no longer writes the READMEs
(`the-tracker-arrives-as-a-plugin`). An earlier ruling keeps verbs from
creating directories that nothing tracks and makes "R2 reports the row"
the contract for an absent root
(`openspec/changes/paths-set-does-not-create-the-root/proposal.md`), so
the cure is a tracked file, not a change to `load` or to R2: `init` owns
the seeded roots and writes one there; the adoption skill writes one into
a root the adopter maps.

## Inline delta

### Edit 1 — §5.2, the path dictionary's comment

Before:

```
-- The creation above is the SEED's alone, and init writes a tracked README
-- into each seeded root — which is what carries those roots through a
-- clone. A directory created by a verb and left empty is tracked by
```

After:

```
-- The creation above is the SEED's alone, and init writes an empty
-- `.gitkeep` into each seeded root, to be tracked — which is what carries
-- those roots through a clone (the class READMEs are not init's: the
-- layout stage offers them, §9). A directory created by a verb and left
-- empty is tracked by
```

### Edit 2 — §9, what `init` writes

Before:

```
instance's own ignore file (`.selftracked/.gitignore`) and the seeded class
roots, under `.selftracked/` (fresh `init` ⇒ `verify` green: R2 wants every
dictionary root to exist, and the instance is `init`'s own namespace); it
```

After:

```
instance's own ignore file (`.selftracked/.gitignore`) and the seeded class
roots, under `.selftracked/`, each holding an empty `.gitkeep` (fresh
`init` ⇒ `verify` green: R2 wants every dictionary root to exist, and the
instance is `init`'s own namespace; the `.gitkeep`, once committed, is what
keeps a clone green on the same rule, since git tracks no empty directory;
`init --force` on an existing tracker creates neither a root nor a
`.gitkeep`); it
```

### Edit 3 — §9 stage 5, a root the adopter maps

Before:

```
   (`paths set`); the default is everything under `.selftracked/`. For each
```

After:

```
   (`paths set`); the default is everything under `.selftracked/`. A root
   the stage maps elsewhere is created with an empty `.gitkeep` in it,
   command shown first: `paths set` creates nothing, and a directory that
   holds no tracked file is absent from every clone. For each
```

### Edit 4 — §1, revision history

Before:

```
(rev 3.176) → this revision.
```

After:

```
(rev 3.176) → seeded roots survive a clone: `init` leaves an empty
`.gitkeep` in each seeded root and the layout stage in each root it maps,
so R2 is green on a clone (`seeded-roots-survive-a-clone`, §5.2, §9; epic
`plugin-implementation`, story S3, task **#434**)
(rev the next free revision) → this revision.
```

## Code, plugin text and tests that land with the text

- `internal/scaffold`: a fresh `init` writes an empty `.gitkeep` into each
  seeded root, leaving one already there untouched, through a handle
  confined to the repository root, so a symbolic link on the way to a
  seeded root cannot place the file outside the repository (the
  directories themselves are still made by an unconfined `mkdir`, as before
  this change, so such a link does get directories made behind it before
  `init` fails); tests for the
  five files, for a copy of the files alone still holding every root, and
  for the link; the golden tree gains the five files.
- `plugin/skills/init-tracker/SKILL.md`, stage 5: the command for a mapped
  root becomes `mkdir -p <root> && touch <root>/.gitkeep`, with the reason.
- §5's SQL fence is compared with the compiled-in schema after comments
  are dropped (§16), so Edit 1 changes no schema text.

## Status

Accepted on the ruling below; applied 2026-10-03 as revision 3.177 by the
commit that carries this proposal; an independent verifier re-derived the
text and the code the same day. Size class: full. The text
and the code land in one commit. Review tier under
`.claude/critic-lenses.md` §0: FULL (code changes), held with story S3's
closing round (task **#445**). Later change: the
keeper's write is no longer confined to the repository root (task
**#448**, commit `2b8f027`;
`docs/research/2026-10-03-three-risks-after-447-validated.md`, Risk A).
Round held:
`docs/research/2026-10-04-445-critic-round-outcome.md`.

## Ratification

Owner ruling of 2026-10-03 on task **#428**, recorded in English by
meaning: the nine forks of round #386 are accepted as recommended — fork
6, options A and D together: `init` writes an empty tracked placeholder
into each seeded root, and the adoption skill writes one for a root the
adopter maps.
