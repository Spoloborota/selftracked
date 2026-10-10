# Change: a schema bump is an explicit act

Target: `docs/v0-spec.md` at revision 3.208 — §3.1 (the sentinel), §6.1 (read verbs), §6.2
(the verb catalog gains `migrate`), §8.6 (the version gate, who
migrates, its notice, the branch-(5) state and the race), §8.4's
branch-(5) heal and file-sync paragraph, §8.5's version stamp, §9's pre-commit hook (an older schema's
branch) and stage 7's plugin-free hook, §11.1 (`prime`'s `migrated` field and the
SessionStart script), the D12 row and the revision history. Revision
bump: the next free revision. Size class **full**. Task **#413**, epic
`plugin-implementation`, story S5.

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

## Decisions this text makes

1. **One verb, `strk migrate`**, does what the gate's migrate arm did,
   and nothing else migrates the database or rewrites the dump for a
   schema. It migrates the database when there is one; with none, it
   builds one from the tracked dump as `load` does. Either way it
   re-dumps, writes the sidecar and prints the consequence line §8.6
   already defines. It takes no flag. With nothing to migrate it says so
   and exits 0.
2. **Every other verb refuses an older database**, exit 2, code
   `needs-migration`, naming `strk migrate` as the hint and the team
   consequence in the message. `load`, `telemetry` and `uninstall` keep
   their gates. `load` keeps building an older dump at N: it rewrites no
   tracked file, so the shared dump stays as committed, and the state it
   leaves is decision 3's. `prime` refuses like the rest.
3. **The branch-(5) re-dump moves into `migrate`**: a database at N
   beside a dump at K < N is refused `needs-migration` too, and
   `migrate` re-dumps it.
4. **`prime`'s `migrated` field is withdrawn**: `prime` no longer
   migrates, so the field could never be set.
5. **The plugin's SessionStart script, and the plugin-free hook, print `prime`'s refusal** when
   its code is `needs-migration`, instead of falling through to `load`.
6. **The persisting-mark refusal and the race keep their text** with
   the racing parties read as `migrate` runs.

What stays: forward-only refusal of a newer dump or database; D12's
versioned rebuild, the transform chain and the golden corpus; the
notice on stderr.

## Inline delta

### Edit 1 — §6.1, read verbs

Before:

```
- Read verbs: the same §8.6 version gate runs first and may escalate into a
  migration (which rewrites DB and dump — §8.6) or perform the §8.4
  crash-residue redump heal (which rewrites the dump and sidecar; inert
  until a second schema version exists) — both are gate writes, outside
  the verb body this bullet governs; the verb's own body then
```

After:

```
- Read verbs: the same §8.6 version gate runs first and refuses an older
  schema `needs-migration`, naming `strk migrate` (amendment
  `a-schema-bump-is-an-explicit-act`); the verb's own body then
```

### Edit 2 — §8.6, the gate's second comparison

Before:

```
  DB's `user_version` vs N — older triggers migration (`load` on a fresh
```

After:

```
  DB's `user_version` vs N — older is refused `needs-migration`, exit 2,
  naming `strk migrate` (amendment `a-schema-bump-is-an-explicit-act`)
  (`load` on a fresh
```

### Edit 3 — §8.6, who migrates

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
  `migrate`'s gate is (i) alone; it takes the EXCLUSIVE lock, takes no
  flag, says so and exits 0 with nothing to migrate, and with no database
  builds one from the tracked dump as `load` does. Migration: hydrate rows
```

### Edit 4 — §8.6, after the rename

Before:

```
  atomic rename → the verb reopens the renamed file
  on a fresh connection appropriate to itself (write verbs: EXCLUSIVE;
  escalated read verbs: back to `query_only`) — the swap gap is benign under
```

After:

```
  atomic rename — the swap gap is benign under
```

### Edit 5 — §8.6, the notice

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

### Edit 6 — §8.6, the branch-(5) state

Before:

```
  `schema-migration-is-honest-and-self-describing`, task **#412**). The
  branch-(5) re-dump's notice names the state and not a cause: a database
  ahead of the tracked dump is what a `load` of an older dump leaves (the
  dump-side hydration source rewrites no tracked file) as much as what a
  crash before the re-dump leaves, and the notice says both and ends with the
  migration line's consequence, since on a fresh clone of an older dump this
  notice is the one a session reads (§8.4 names the state the same way). Two same-machine read verbs may race
```

After:

```
  `schema-migration-is-honest-and-self-describing`, task **#412**). A
  database at N beside a tracked dump at an older version is refused
  `needs-migration` too, and `migrate` re-dumps it. The refusal and
  `migrate`'s re-dump notice name the state and not a cause: a database
  ahead of the tracked dump is what a `load` of an older dump leaves (the
  dump-side hydration source rewrites no tracked file) as much as what a
  crash before the re-dump leaves; both say both and end with the
  migration line's consequence, since on a fresh clone of an older dump the
  refusal is what a session reads (§8.4 names the state the same way). Two same-machine `migrate` runs may race
```

### Edit 7 — §8.6, the race's loser

Before:

```
  own handle after the wait, sees the outcome, and proceeds read-only; a
```

After:

```
  own handle after the wait, sees the outcome, and reports nothing left
  to migrate; a
```

### Edit 8 — §8.4, file-synced repositories

Before:

```
  §8.6's automatic session-start migration makes a file-synced DB actively
```

After:

```
  §8.6's migration makes a file-synced DB actively
```

### Edit 9 — §6.2, the verb catalog

Before:

```
| `dump` / `load` | `dump [--stdout]` · `load [--force]` | §8. |
```

After:

```
| `dump` / `load` | `dump [--stdout]` · `load [--force]` | §8. |
| `migrate` | `migrate` | §8.6's one migrating verb (amendment `a-schema-bump-is-an-explicit-act`): migrates an older database, or builds one from the tracked dump where there is none, re-dumps, and prints the consequence line; exit 0 with nothing to migrate. Under `--json` one document `{"action", "from", "to"}`, `action` one of `migrated`, `migrated-database-only`, `re-dumped`, `none`. |
```

### Edit 10 — §11.1, `prime`'s fields

Before:

```
start), `migrated` (present only when this invocation migrated, §8.6),
```

After:

```
start),
```

### Edit 11 — §11.1, the SessionStart script's state

Before:

```
clone, the stderr of `prime` and of `load` joined to the state it prints,
so §8.6's migration and re-dump notices reach the session (amendment
```

After:

```
clone, the stderr of `prime` and of `load` joined to the state it prints,
and a `prime` refused `needs-migration` printed in the state's place
(amendment `a-schema-bump-is-an-explicit-act`),
so §8.6's notices reach the session (amendment
```

### Edit 12 — the D12 row

Before:

```
| D12 | Schema evolution = versioned rebuild, forward-only dumps; no migration tool (§8.6) | db-migrations |
```

After:

```
| D12 | Schema evolution = versioned rebuild, forward-only dumps; no migration tool; the bump is the explicit `strk migrate` (§8.6) | db-migrations, adoption-friction-group-b |
```

### Edit 13 — §9, the pre-commit hook's verify branch

Before:

```
    echo "strk: the tracked dump, or this database, carries a schema newer than this strk (the line above names which, and the release when the dump's header carries one) — upgrade strk, then commit; STRK_SKIP=1 commits without the gate, and this strk cannot record the skip" >&2; exit 1 ;;
  esac
```

After:

```
    echo "strk: the tracked dump, or this database, carries a schema newer than this strk (the line above names which, and the release when the dump's header carries one) — upgrade strk, then commit; STRK_SKIP=1 commits without the gate, and this strk cannot record the skip" >&2; exit 1 ;;
  *'"needs-migration"'*)
    echo "strk: this database, or the tracked dump, carries a schema older than this strk (the line above names which) — run 'strk migrate', commit the dump it rewrites on its own, then commit; every teammate then needs this strk or newer to commit" >&2; exit 1 ;;
  esac
```

### Edit 14 — §8.4, the branch-(5) heal

Before:

```
  healed by re-running the re-dump — a heal the version gate may perform
  from **any** verb, read verbs included: the gate runs before the verb
  body, `prime`'s read-only contract (§6.1) binds the body alone, and
  this sentence is the owner-ratified sanction of that write rather than
  an editorial aside (amendment `migration-gate-edge-cases-are-stated`;
  live once a second schema version exists). Tracked dump **does not match** the
```

After:

```
  healed by re-running the re-dump — a re-dump only `strk migrate`
  performs: every other verb is refused `needs-migration` in this state
  (§8.6, amendment `a-schema-bump-is-an-explicit-act`, which supersedes
  the any-verb heal of `migration-gate-edge-cases-are-stated`). Tracked dump **does not match** the
```

### Edit 15 — §3.1, the sentinel's durability

Before:

```
  durable write is the sentinel mark, whose loss on crash is safe — the
  next verb re-migrates (amendment `migration-gate-mechanics`).
```

After:

```
  durable write is the sentinel mark, whose loss on crash is safe — the
  next `migrate` re-migrates (amendment `migration-gate-mechanics`).
```

### Edit 16 — §8.5, the build's version stamp

Before:

```
   this stamp the next verb would spuriously re-migrate a current DB) and
```

After:

```
   this stamp the next verb would take a current DB for an older one) and
```

### Edit 17 — §8.6, the race

Before:

```
  the escalation: the winner marks the superseded file with a negative
```

After:

```
  the lock: the winner marks the superseded file with a negative
```

### Edit 18 — §8.6, a failed rename

Before:

```
  mark to `K` **when the restore itself succeeds**, so the next verb
  simply re-migrates — never a forced discard (amendment
```

After:

```
  mark to `K` **when the restore itself succeeds**, so the next
  `migrate` simply re-migrates — never a forced discard (amendment
```

### Edit 19 — §9 stage 7, the plugin-free hook

Before:

```
   of `prime` and of `load` joined to it, so §8.6's notices reach the
   session (amendment
   `schema-migration-is-honest-and-self-describing`, task **#412**) — and
   never the
```

After:

```
   of `prime` and of `load` joined to it, so §8.6's notices reach the
   session (amendment
   `schema-migration-is-honest-and-self-describing`, task **#412**), and a
   `prime` refused `needs-migration` printed in the state's place (amendment
   `a-schema-bump-is-an-explicit-act`) — and never the
```

### Edit 20 — §1, revision history

Before:

```
(rev 3.208) → this revision.
```

After:

```
(rev 3.208) → a schema bump is
an explicit act: only `strk migrate` migrates, every other verb refuses
an older schema `needs-migration` naming it, and `prime`'s `migrated`
field is withdrawn (`a-schema-bump-is-an-explicit-act`, §3.1, §6.1, §6.2,
§8.4-§8.6, §9, §11.1; epic `plugin-implementation`, story S5, task **#413**)
(rev 3.209) → this revision.
```

## Status

Drafted 2026-10-09; size class **full**. Ratified 2026-10-09; the
owner named independent verifiers in place of the FULL round for this
run. Applied in the commit that carries its code and tests.

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 3 accepted; option 3C,
with 3C' to be weighed at drafting; the owner ratifies the superseding
proposal (#413). Owner ruling, 2026-10-09, by meaning: the draft is
accepted as recommended. Two decisions were refined at application and
are put to the owner: decision 2 — `load` keeps building an older dump,
since it rewrites no tracked file, so a checkout of an older dump beside
a current database keeps `load --force` as its recovery; decision 5 —
the plugin-free SessionStart hook prints the refusal as the plugin's
script does, found missing by the verifier.
Owner ruling, 2026-10-10, by meaning: the changes made at application are
accepted; both refinements are kept (#496).
