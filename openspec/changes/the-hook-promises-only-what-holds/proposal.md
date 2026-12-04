# Change: the hook promises only what holds

Target: `docs/v0-spec.md` at revision 3.222 — §9's generated `pre-commit`
(three refusals), §6.2's `gate skip-mark` row and the revision history.
Revision bump: **3.223**. Size class **full** (the hook
template, its two copies and the hook tests move with the text). Task
**#510**.

## Rationale

The critic round over the migration and the safe load corrected what the
binary prints and left two places that only an amendment may change
(`docs/research/2026-12-04-migrate-and-safe-load-critic-round-outcome.md`,
"Amendment candidates", the first two items).

**The hook's refusals.** Each was run on a throwaway tracker with the
binary built at `e9cc1b8`, old text against new:

| State | What the hook says today | What is true |
|---|---|---|
| older database, the dump not the one it last wrote, or missing | "commit the dump it rewrites on its own" | `migrate` leaves the dump as it is, and the refusal printed on the line above says so |
| the database is in a commit, the tracked dump is damaged | "'strk load --force' loses nothing — run it, then commit" | `load --force` refuses the file, exit 2, until it is restored |
| the commit's ref is named `a"b` | "committed at refs/heads/a\" | no such ref; `strk prime` prints the name whole |
| the tracked dump is missing | "the tracked dump changed", then `load --force` | `load --force` refuses, exit 1, until the file is restored |

The last row holds for a missing sidecar too: nothing is known to have
changed.

Words are enough. `prime --json` does not tell the hook whether `load`
would accept the dump, nor that a file is missing, so each sentence
states its condition and the reader meets the case that applies. A new
field would be a published interface for a refusal that loses no data.
The safe-load refusal stops naming the ref and points at `strk prime`,
which prints it: the ref is information and no command needs it, and the
shell cut that mangles it goes away. Exit codes, the branches and their
order are unchanged.

**The skip marker.** §6.2 has `load` convert a pending marker, with no
exception. The conversion re-dumps, so a `load` of an older dump would
rewrite the tracked dump at the new schema, which §8.4 ("rewrites no
tracked file") and §8.6 ("Only `strk migrate` migrates") forbid. Since
`b8393c9` the code follows those two: the marker stays pending and the
next write verb after `migrate` converts it. The row now says so; no code
moves for it.

## Inline delta

### Edit 1 — §9, the generated `pre-commit`, an older schema

Before:

```
    echo "strk: this database, or the tracked dump, carries a schema older than this strk (the line above names which) — run 'strk migrate', commit the dump it rewrites on its own, then commit; every teammate then needs this strk or newer to commit" >&2; exit 1 ;;
```

After:

```
    echo "strk: this database, or the tracked dump, carries a schema older than this strk (the line above names which) — run 'strk migrate'; if it rewrites the tracked dump, commit that dump on its own, then commit, and every teammate then needs this strk or newer to commit; if it leaves the dump as it is, 'strk prime' names the recoveries" >&2; exit 1 ;;
```

### Edit 2 — §9, the generated `pre-commit`, the safe load

Before:

```
  case $divergence in *'"safe_load":"'*)
    ref=${divergence#*\"safe_load\":\"}; ref=${ref%%\"*}
    echo "strk: the tracked dump changed under this database (a pull or a checkout); everything this database holds is committed at $ref, so 'strk load --force' loses nothing — run it, then commit" >&2; exit 1 ;;
```

After:

```
  case $divergence in *'"safe_load":"'*)
    echo "strk: the tracked dump changed under this database (a pull or a checkout); everything this database holds is committed ('strk prime' names where), so 'strk load --force' loses nothing — run it, then commit; if it refuses the tracked dump (a conflicted merge or a damaged file), finish the merge or restore the file from git, then run it again" >&2; exit 1 ;;
```

### Edit 3 — §9, the generated `pre-commit`, the divergence

Before:

```
  echo "strk: the tracked dump changed under this database (a pull or a checkout) — refusing to overwrite it; this hook chose neither recovery and the choice is yours: if the tracked dump is the good side run 'strk load --force' (it replaces the local database, discarding every unsynced local write), if the local database is the good side run 'strk dump' (it keeps the database and reverts any rows the pull brought), then 'strk verify' and the 'strk state' its R1 may name, then commit; 'strk prime' says what this database holds" >&2; exit 1
```

After:

```
  echo "strk: the tracked dump changed under this database (a pull or a checkout), or the dump or its sidecar dump.hash is missing — refusing to overwrite it; this hook chose neither recovery and the choice is yours: if the tracked dump is the good side run 'strk load --force' (it replaces the local database, discarding every unsynced local write; a missing or damaged dump is restored from git first), if the local database is the good side run 'strk dump' (it keeps the database and reverts any rows the pull brought), then 'strk verify' and the 'strk state' its R1 may name, then commit; 'strk prime' says what this database holds" >&2; exit 1
```

### Edit 4 — §6.2, the `gate skip-mark` row

Part of one table row; the rest of the row is unchanged.

Before:

```
The next write verb — or `load`, which is what runs after a divergence — converts the marker into a `gate-skip` events row;
```

After:

```
The next write verb — or `load`, which is what runs after a divergence — converts the marker into a `gate-skip` events row; a `load` of a dump at an older schema leaves the marker pending, because the conversion re-dumps and only `migrate` rewrites the tracked dump for a schema (§8.4, §8.6), and the next write verb after `migrate` converts it;
```

### Edit 5 — §1, revision history

Before:

```
(rev 3.222) → this revision.
```

After:

```
(rev 3.222) → the hook promises only what holds: the pre-commit's
older-schema, safe-load and divergence refusals state what they can know,
and a `load` of an older dump leaves a pending skip marker to the next
write verb (`the-hook-promises-only-what-holds`, §6.2, §9; task **#510**)
(rev 3.223) → this revision.
```

The Status line takes the same number.

## What lands with the text

- `internal/scaffold/templates/hooks/pre-commit`: Edits 1-3; the scaffold
  golden and this repository's installed copy follow (`check-copies`,
  `check-hook-fence`).
- `internal/scaffold/hookscript_test.go`: the older-schema, divergence and
  safe-load rows assert the conditional sentences, and the safe-load row
  that no ref is printed.
- `internal/verb/safeload.go`: the comment on `asciiRef` says the hook of
  an earlier template cuts the name out; the encoding stays, because an
  adopter's installed hook keeps that template.
- `docs/v0-entity-state-reference.md`, E-SKIP: the lifetime field and the
  `pending` × `load` cell gain Edit 4's exception, and so does the
  `STRK_SKIP=1` row of that document's section 8.
- `docs/v0-test-design.md`: `TC-HOOKS-57`, `TC-HOOKS-60` and `TC-HOOKS-61`
  are amended in place; the E-SKIP `pending` × `load` row gains the older
  dump, which
  `TestLoadOfAnOlderDumpKeepsThePendingSkipMarker` already drives.

Read and left as they are: the agent contract's sentence that the
refusals say where `load` would refuse the dump (the hook cannot know
that; it now says what to do if `load` refuses) and its catalog line on
`migrate`, "commit the dump it rewrites", which does not cover the run
that rewrites none, where `migrate`'s own line says so; `TC-PAIR-12`, `TC-SW-05` and `T-9`, whose dump is at
the current schema.

## Not in this change

Finishing an interrupted migration, a warning in `strk dump`, and the
safe-load test after a database-only migration change behaviour and are
separate questions to the owner.

## Status

Accepted; applied 2026-12-04 as revision 3.223, text and code in one
commit. Size class **full**. Tier by `.claude/critic-lenses.md` section 0:
FULL, because the hook is code; by the owner's word below, independent
verifiers review it in place of the round, outcome in
`docs/research/2026-12-04-510-verifier-review-outcome.md`.

## Ratification

Owner ruling, 2026-12-04, by meaning: yes, approved. It answers the
question whether the owner approves this amendment, its substance shown
in plain words, and whether independent verifiers may review its
application instead of a full critic round.

Ruled by the session on the owner's delegation (2026-12-04), both being
how the owner's step is carried out: no shipped field, flag, exit code or
branch moves, and reverting the applying commit undoes them.

- Words, and no new `prime --json` field. The words were true in every
  state the table names; a field would add a published interface, which
  is the owner's to grant and costly to withdraw, and the hook would still
  need the same words.
- The safe-load refusal names no ref. Keeping it needs a JSON string
  decoder in `sh`, or a cut that another legal name breaks; `strk prime`
  already prints it. The cost is one more command for a reader who wants
  the name.
