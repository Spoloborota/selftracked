# Change: init states the single-writer thesis

Target: `docs/v0-spec.md` at revision 3.199 — §9 (what `init` prints),
§17 (the multi-writer non-goal) and the revision history. Revision bump:
**3.200**. Size class **full** (the applying commit touches code). Task
**#416**, epic `plugin-implementation`, story S5.

## Rationale

`docs/research/2026-10-02-adoption-friction-group-a-git-and-team.md`,
finding 1 (lines 21-72): two writers of one tracker on two branches
conflict on every pair of writes, whatever rows they touch, because every
verb appends an events row and changes the dump's header digest; the
D2 table's "Edits to different rows | AUTO-MERGED" does not hold. The
owner accepted option A now and B as the mechanical guard (2026-10-03).
B needs a schema version and rides the next one
(`docs/research/2026-10-09-416-the-tracker-branch-key-needs-a-schema-version.md`).

A states the constraint where an adopter meets it before the second
writer exists: the README already opens with "One writer at a time"; the
rest is a line from `init` and the non-goal named with its two
rejected cures, hash-style ids and a regenerating merge driver (finding
1, options C and D: the first still collides on the events sequence,
the second is ignored by GitHub's server-side merge).

Code obligations: `init` prints the line after the journal line; the
quiet-run test names it. Non-spec text: none (the README's first screen
already states the thesis and cites §1's non-goals).

## Inline delta

### Edit 1 — §9, what `init` prints

Before:

```
It also prints one line naming the journal (§6.1): where it lives, that a
free-text flag is kept as its length and digest, and `strk telemetry off`.
```

After:

```
It also prints one line naming the journal (§6.1): where it lives, that a
free-text flag is kept as its length and digest, and `strk telemetry off`.
Then one line states the single-writer thesis (§17): one writer at a
time, since two branches that both write the tracker conflict on every
pair of writes.
```

### Edit 2 — §17, the multi-writer non-goal

Before:

```
in notes) · multi-writer anything (never, by thesis).
```

After:

```
in notes) · multi-writer anything (never, by thesis), hash-style ids and a
regenerating merge driver included: the first still collides on the
events sequence, and GitHub's server-side merge ignores the second
(amendment `init-states-the-single-writer-thesis`).
```

### Edit 3 — §1, revision history

Before:

```
(rev 3.199) → this revision.
```

After:

```
(rev 3.199) → `init` states the
single-writer thesis, and §17 names hash-style ids and a merge driver as
non-goals (`init-states-the-single-writer-thesis`, §9, §17; epic
`plugin-implementation`, story S5, task **#416**)
(rev 3.200) → this revision.
```

## Status

Accepted; applied. Drafted 2026-10-09; size class **full**; review tier
by `.claude/critic-lenses.md` section 0 (code), replaced on the owner's
word of 2026-10-09 by an independent verifier under the main loop's
adjudication; outcome in the dated document the applying commit names.

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 1 accepted as recommended
— option A now (the single-writer sentence first in the README and in
`init`'s output, the citation fixed), option B as the mechanical guard,
options C and D recorded as deliberate non-goals for parallel-branch
teams (#416). Owner's word, 2026-10-09, by meaning: work autonomously
and replace full critic rounds with independent verifiers. Beyond the
ruling, this text decides: B waits for the next schema version, for the
reason the research document above gives.
