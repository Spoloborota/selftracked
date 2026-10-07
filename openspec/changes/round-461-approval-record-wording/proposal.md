# Change: round 461 approval record wording

Target: `docs/v0-spec.md` §6.2 (the `criteria` row, two phrases), §9 (the
approval-record sentence under the layout tree), §14 (the runnable-criteria
bullet) and the revision history. Size class **light**: wording that alters
no rule, threshold or criterion. Tasks **#466** (carrier), **#467** and the
owner item Q13 of critic round **#461** (epic `plugin-implementation`,
story S4).

## Rationale

`docs/research/2026-10-07-round-461-owner-items-rulings.md`, item 2: §6.2's
"before their transaction" is false of the code, which opens the record
inside the transaction and still refuses before any write — "before the row
is written" is true of both orders (#466); "in no clone" (§9, §14) and
"absent from every other clone" (§6.2) state one fact two ways (#467); and
the specification never states the record's relation to ADR 0001, so
critics rediscover it (Q13; no new ADR, the ADR untouched).

## Inline delta

Every Before block is one hit in `docs/v0-spec.md` (`grep -F -c`).

### Edit 1 — §6.2, the `criteria` row: when `add` and `edit` open the record

Before:

```
they **open the record for append before their transaction** (creating directory and file)
```

After:

```
they **open the record for append before the row is written** (creating directory and file)
```

### Edit 2 — §6.2, the `criteria` row: the relation to ADR 0001

Before:

```
shared by the worktrees of one clone and absent from every other clone. **Keyed by text**
```

After:

```
shared by the worktrees of one clone and absent from every other clone. The record lives under the git common directory, never under `.selftracked/`, so its `record` refusal leaves every layout ADR 0001 keeps working, a symlinked `.selftracked/` included, and that ADR's decision stands. **Keyed by text**
```

### Edit 3 — §9, under the layout tree

Before:

```
lives in the git common directory, outside this tree, in no checkout and
no clone.
```

After:

```
lives in the clone's git common directory, outside this tree and every
checkout, shared by its worktrees and absent from every other clone.
```

### Edit 4 — §14, the runnable-criteria bullet

Before:

```
  text (§6.2, `criteria approve`); the approval record lives in the git
  common directory, outside every checkout and every clone. An approved
```

After:

```
  text (§6.2, `criteria approve`); the approval record lives in the clone's
  git common directory, outside every checkout, shared by its worktrees and
  absent from every other clone. An approved
```

### Edit 5 — `docs/v0-spec.md:13` and the revision history

The applier takes the **next free** revision number and writes it in the
status line and in place of "next free" below.

Before:

```
→ this revision.
```

After:

```
→ round 461 approval record wording: `criteria add`/`edit` open the
record before the row is written, one wording for where the record lives,
its relation to ADR 0001 stated (`round-461-approval-record-wording`,
§6.2, §9, §14; epic `plugin-implementation`, story S4, tasks **#466** and
**#467**, critic round **#461**'s owner item Q13)
(rev: next free) → this revision.
```

## Status

Accepted; applied (spec 3.190). Drafted 2026-10-07; size class **light** (under
the 4,096-byte cap); an independent verifier returned ACCEPTABLE on the
drafted text, one minor taken (Q13 named in Edit 5). Review tier per `.claude/critic-lenses.md` §0: LIGHT,
no round, class = wording clarification.

## Ratification

The session's ruling on the owner's delegation of 2026-10-07, recorded in
English by meaning in `docs/research/2026-10-07-round-461-owner-items-rulings.md`
(item 2): one shared wording amendment for §6.2, §9 and §14, LIGHT if it
fits the light cap.
