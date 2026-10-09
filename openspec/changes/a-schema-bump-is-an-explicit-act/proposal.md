# Change: a schema bump is an explicit act

Target: `docs/v0-spec.md` at revision 3.202 — §8.6 (the version gate,
the migration's trigger, its notice and race), §6.2 (the verb catalog
gains `migrate`), §11.1 (`prime`'s `migrated` field), the D12 row and
the revision history. Revision bump: the next free revision. Size class
**full**. Task **#413**, epic `plugin-implementation`, story S5.

## Rationale

`docs/research/2026-10-02-adoption-friction-group-b-binary-and-schema.md`,
finding 3: a per-machine binary migrates the schema of every repository
it opens, at the first read verb — the SessionStart `prime` — and the
migrated dump rides the upgrader's next commit, unannounced, after
which every teammate on the older binary is refused at every commit.
The migrated artifact is the committed, shared dump, so jj's precedent
(an automatic upgrade of a store local to the clone) does not transfer;
Terraform draws the line this proposal draws, a read never updating
shared state (hashicorp/terraform#24271, quoted in the finding).
Revision 3.183 (`schema-migration-is-honest-and-self-describing`, the
finding's option 3B) made the migration visible; this change, option
3C, makes it consented.

Variant 3C' — consent as a committed `config` row naming the schema the
repository allows — needs a new `meta` key, and new keys arrive only
with schema versions (§6.2's `config` row), so 3C' could exist only from
the version after the one it governs; 3C needs no key.

## Decisions this text makes (for the owner's ruling)

1. **One verb, `strk migrate`**, does what the gate's migrate arm does
   today, and nothing else migrates. It hydrates from the database when
   there is one and from the tracked dump when there is none (a fresh
   clone of an older dump), runs the transform chain, re-dumps, writes
   the sidecar and prints the consequence line §8.6 already defines. It
   takes no flag. With nothing to migrate it says so and exits 0.
2. **Every other verb refuses an older schema**, exit 2, code
   `needs-migration`, naming `strk migrate` as the hint and the team
   consequence in the message: an older database (`user_version` below
   N), and `load` given an older dump. `telemetry` and `uninstall` keep
   their gates (neither opens the database). `prime` refuses like the
   rest: it cannot read a schema the binary no longer serializes, and
   §8.6 already rules out a held mode.
3. **The branch-(5) re-dump moves into `migrate`**: a database at N
   beside a dump at K < N is refused `needs-migration` too, and
   `migrate` re-dumps it.
4. **`prime`'s `migrated` field is withdrawn**: `prime` no longer
   migrates, so the field could never be set. `migrate`'s own output
   carries the line.
5. **The plugin's SessionStart script prints `prime`'s refusal** when
   its code is `needs-migration`, instead of falling through to `load`,
   whose `exists` refusal would hide it.
6. **The persisting-mark refusal and the two-process race keep their
   text** with "verb" read as `migrate`: only `migrate` escalates.

What stays: forward-only refusal of a newer dump or database; D12's
versioned rebuild, the transform chain and the golden corpus; the
notice on stderr.

## Inline delta

### Edit 1 — §8.6, the gate's second comparison

Before:

```
  DB's `user_version` vs N — older triggers migration (`load` on a fresh
  clone has no DB to gate: (i), then rebuild — and `load`'s gate skips
```

After:

```
  DB's `user_version` vs N — older is refused `needs-migration`, exit 2,
  naming `strk migrate` (amendment `a-schema-bump-is-an-explicit-act`)
  (`load` on a fresh
  clone has no DB to gate: (i), then rebuild, an older dump refused
  `needs-migration` like an older database — and `load`'s gate skips
```

### Edit 2 — §8.6, who migrates

Before:

```
  `no-transform`, exit 2, instead of migrating. A read verb finding
  `user_version` behind escalates for the migration only: it drops
  `query_only`, opens the write connection, takes the EXCLUSIVE lock,
  migrates, then reopens read-only — so the first post-upgrade `prime`
  (SessionStart) migrates, not just the first write. Migration: hydrate rows
```

After:

```
  `no-transform`, exit 2, instead of migrating. **Only `strk migrate`
  migrates**: a schema bump rewrites the committed, shared dump, so it is
  an act the operator takes and commits on its own, never a side effect
  of a read (finding 3 of
  `docs/research/2026-10-02-adoption-friction-group-b-binary-and-schema.md`).
  `migrate` takes no flag; with nothing to migrate it says so and exits 0;
  with no database it hydrates from the tracked dump. Migration: hydrate rows
```

### Edit 3 — §8.6, the notice and the re-dump

Before:

```
  re-dump). Automatic, no user-facing
  `migrate` command; the notice line always goes to stderr (no
  output-limiting flag suppresses it), and `prime` additionally reports
  `"migrated": "vK→vN"` in its JSON and prints, in its text digest, one
  line stating the migration and its consequence: the tracked dump now
```

After:

```
  re-dump). The notice line always goes to stderr (no
  output-limiting flag suppresses it), and `migrate` prints on stdout one
  line stating the migration and its consequence: the tracked dump now
```

### Edit 4 — §8.6, the branch-(5) re-dump

Before:

```
  `schema-migration-is-honest-and-self-describing`, task **#412**). The
  branch-(5) re-dump's notice names the state and not a cause: a database
```

After:

```
  `schema-migration-is-honest-and-self-describing`, task **#412**). A
  database at N beside a tracked dump at an older version is refused
  `needs-migration` too, and `migrate` re-dumps it. The
  branch-(5) re-dump's notice names the state and not a cause: a database
```

### Edit 5 — §8.6, the race

Before:

```
  notice is the one a session reads (§8.4 names the state the same way). Two same-machine read verbs may race
```

After:

```
  notice is the one a session reads (§8.4 names the state the same way). Two same-machine `migrate` runs may race
```

### Edit 6 — §6.2, the verb catalog

Before:

```
| `dump` / `load` | `dump [--stdout]` · `load [--force]` | §8. |
```

After:

```
| `dump` / `load` | `dump [--stdout]` · `load [--force]` | §8. |
| `migrate` | `migrate` | §8.6's one migrating verb (amendment `a-schema-bump-is-an-explicit-act`): migrates an older database, or hydrates from an older tracked dump where there is no database, re-dumps, and prints the consequence line; exit 0 with nothing to migrate. |
```

### Edit 7 — §11.1, `prime`'s fields

Before:

```
start), `migrated` (present only when this invocation migrated, §8.6),
```

After:

```
start),
```

### Edit 8 — the D12 row

Before:

```
| D12 | Schema evolution = versioned rebuild, forward-only dumps; no migration tool (§8.6) | db-migrations |
```

After:

```
| D12 | Schema evolution = versioned rebuild, forward-only dumps; no migration tool; the bump is the explicit `strk migrate` (§8.6) | db-migrations, adoption-friction-group-b |
```

### Edit 9 — §1, revision history

Before:

```
(rev 3.202) → this revision.
```

After:

```
(rev 3.202) → a schema bump is
an explicit act: only `strk migrate` migrates, every other verb refuses
an older schema `needs-migration` naming it, and `prime`'s `migrated`
field is withdrawn (`a-schema-bump-is-an-explicit-act`, §6.2, §8.6, §11.1;
epic `plugin-implementation`, story S5, task **#413**)
(rev 3.203) → this revision.
```

## Status

Drafted 2026-10-09; size class **full**; not applied. Awaits the
owner's ratification (#413's note names the owner as the ratifier of
this superseding proposal), then the FULL review tier of
`.claude/critic-lenses.md` section 0 or the verifiers the owner names
instead. Code, tests, the corpus cases and the SessionStart script land
after the ruling.

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 3 accepted; option 3C,
with 3C' to be weighed at drafting; the owner ratifies the superseding
proposal (#413). Pending: the ruling on this text.
