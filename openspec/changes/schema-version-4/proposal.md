# Change: schema version 4

Target: `docs/v0-spec.md` at revision 3.218 (§5's DDL comments, §6.2's
`config` row, §8.1's header `since` field, §8.5 item 3, §8.6, §9's
`init` paragraph, the Status line
and the revision history), `docs/v0-entity-state-reference.md`,
`docs/v0-test-design.md` and the agent contract. Size class **full**
(schema, code and tests). Tasks **#494** and **#396**, epic
`schema-review`, story S4.

## Rationale

Task #416's option B, a configuration key naming the one branch tracker
writes are made on, needs a schema version: `meta` keys are a closed set
per version, and the load door refuses a key outside the dump's own
version's set
(`docs/research/2026-10-09-416-the-tracker-branch-key-needs-a-schema-version.md:8-18`).
Section 3 of the same document (lines 35-43) fixes what the key must do.
The bump also carries #396: comments in `internal/schema/ddl.sql` that
can change only with a version. That file's comments had drifted from
§5's quoted SQL, which the schema fence cannot see because it compares
SQL with comments stripped. The v4 file is therefore §5's three SQL
blocks verbatim under a header, and §5 takes #396's items 5-7, which
were stale in both. The pack is the one validated in
`docs/research/2026-10-10-schema-review-s4-questions-resolved.md:95-99`.
No table, column, index, trigger or CHECK changes; `T_3` adds one row.

## Inline delta

### Edit 1 — §5, the `meta` comment

Before:

```
-- two populations. 'active_verb' is
```

After:

```
-- two populations. Schema v4 adds `tracker_branch` (amendment
-- `schema-version-4`, task #494): the branch every tracker write is made on,
-- seeded by `init` at the EMPTY string, which enforces no branch and, unlike
-- an adoption key, `config set` can write back. 'active_verb' is
```

### Edit 2 — §5, the path-dictionary seed comment (#396 item 7)

Before:

```
-- green): research→docs/research · adr→docs/decisions · workdir→work (ephemeral)
-- · run→work/runs (ephemeral) · report→work/reports. Additional classes/scopes
-- (e.g. src→ a code root, enabling `stale` over source files) are added by the
-- adopter via `paths set` — documented in PROMPT.md. Scope roots should be
```

After:

```
-- green), each under the instance directory `.selftracked/`:
-- research→.selftracked/docs/research · adr→.selftracked/docs/decisions ·
-- workdir→.selftracked/work (ephemeral) · run→.selftracked/work/runs
-- (ephemeral) · report→.selftracked/work/reports. Additional classes/scopes
-- (e.g. src→ a code root, enabling `stale` over source files) are added by the
-- adopter via `paths set` — documented in the agent contract the plugin
-- carries. Scope roots should be
```

### Edit 3 — §5, the role vocabulary comment (#396 item 6)

Before:

```
     'workdir','output','report','run')),   -- closed vocabulary [DECIDED —
                                            -- pilot-validated in the parent]
```

After:

```
     'workdir','output','report','run')),   -- closed vocabulary [DECIDED]
```

### Edit 4 — §5, the `home` role comment (#396 item 5)

Before:

```
-- role='home': a task/epic's narrative home(s); several legal; a dangling home
```

After:

```
-- role='home': a task's, an epic's or a story's narrative home(s); several
-- legal; a dangling home
```

### Edit 5 — §6.2, the `config` row's signature

Before:

```
adopt.session_delivery\|adopt.hooks_mode> VALUE` | The sanctioned editor
```

After:

```
adopt.session_delivery\|adopt.hooks_mode\|tracker_branch> VALUE` | The sanctioned editor
```

### Edit 6 — §6.2, the `config` row's last sentence

Before:

```
`config ls` prints the two populations, configuration keys first, `adopt.*` second, each block sorted by key. |
```

After:

```
**Schema v4 adds `tracker_branch`** (amendment `schema-version-4`), a configuration key: the branch every tracker write is made on, a name git accepts as a branch (judged lexically, not by existence) **or the empty string**, which `init` seeds, enforces nothing, and — unlike an adoption key's seed — `config set` can write back. While it names a branch, every write verb refuses `wrong-branch` at exit 1, inside its transaction and before its mutation, when `HEAD` is on another branch, is detached, or git cannot name it; the message names the key's branch and, on another branch, the current one. `config set tracker_branch` itself passes on any branch, so a renamed branch can never lock the tracker, and `init`, `load`, `migrate` and the version gate's heal stay outside the guard: they author no row. Git is asked only while the key is set. `config ls` prints the two populations, configuration keys first, `adopt.*` second, each block sorted by key. |
```

### Edit 7 — §8.5 item 3, the per-version key sets

Before:

```
   `prime_cap`) and, in every version from v2 so far, eleven — those five plus
```

After:

```
   `prime_cap`) and, in v2 and v3, eleven — those five plus
```

Before:

```
   admit. The set is keyed by version because the door reads old dumps too
```

After:

```
   admit; and in every version from v4, twelve — those eleven plus
   `tracker_branch`, held to §6.2's branch-name domain or the empty value
   (amendment `schema-version-4`). The set is keyed by version because the door reads old dumps too
```

### Edit 7a — §8.1, the header's `since` field

Before:

```
schema version a release has carried (`since=0.1.0` for v3; a per-schema
```

After:

```
schema version a release has carried (`since=0.1.0` for v4 — v3, which no
release carried, gave the value up with the bump, the v3 dumps written
before it keeping theirs — amendment `schema-version-4`; a per-schema
```

No tag exists, so 0.1.0, the first release, compiles v4.

### Edit 8 — §8.6, a bullet after the `T_1` bullet

Before:

```
  whitelist's column lists are identical for the two versions and `T_1`
  moves no data between tables.
```

After:

```
  whitelist's column lists are identical for the two versions and `T_1`
  moves no data between tables.
- **v3 → v4 is `T_3`, and it has `T_1`'s shape** (amendment
  `schema-version-4`): it appends the `tracker_branch` `meta` row at the
  empty seed and re-sorts `meta` by key. DDL(4) differs from DDL(3) in
  comments only — §5's, corrected (task **#396**) — so the column lists
  are identical and `T_3` moves no data between tables.
```

### Edit 9 — §9, what `init` seeds

Before:

```
`verify-gains-an-install-partition-and-the-schema-moves-to-2`). The seeding
```

After:

```
`verify-gains-an-install-partition-and-the-schema-moves-to-2`) — **and,
from schema v4 on, `tracker_branch` at the empty seed** (amendment
`schema-version-4`). The seeding
```

### Edit 10 — the Status line and the revision history

The Status line moves to the next free revision. The history's
"this revision" line becomes:

```
(rev <previous>) → schema version 4: `meta` gains `tracker_branch`, the
branch every tracker write is made on, seeded empty, which enforces
nothing; the DDL's comments are corrected (`schema-version-4`, §5,
§6.2, §8.1, §8.5, §8.6, §9; tasks **#494**, **#396**)
(rev <next>) → this revision.
```

### Edit 11 — the reference, the test design and the agent contract

The reference (revision paragraph 63) states the twelve-key v4 set at
E-META's load-door sentence and at §10.2 step 4, the key's domain and
the guard at E-META's field 3, and `init`'s and `config set`'s part in
E-META's creation. The test design (revision
122) adds `TC-META-64` (the guard), `TC-META-65` (the domain) and
`TC-MIG-17` (`T_3`), extends `TC-LOAD-35`'s seed family to the v4 key
and recounts §13. The agent contract's `config set`
signature gains `tracker_branch`, with one parenthesis saying what the
guard refuses, that the key is settable anywhere and that `""` turns it
off.

## Status

Accepted and applied in the same change. Review tier: one opus
verifier instead of a FULL round (the owner's standing word for
autonomous runs, 2026-10-10).

## Ratification

Owner ruling 2026-10-03, on #416 (recorded by meaning): accepted as
recommended — option A now, and option B, the enforced tracker branch.
Owner ruling 2026-10-09 (by meaning): option B rides the schema version
of `schema-review` story S4, carried as #494. Task #396 is that
version's rider list.

Decided by the session beyond those rulings, put to the owner for
ratification in an `IN-REVIEW` task filed by the applying commit:
- the refusal token `wrong-branch` at exit 1, as every verb-body
  refusal (§6.1);
- a `HEAD` git cannot name is refused like a detached one;
- `migrate` and `init` join `load` and the heal outside the guard;
- the branch name is judged lexically, by git's ref-format rules, and
  the bare `@`, which git expands to the current branch, is refused;
- the header's `since=0.1.0` moves from v3 to v4, v3 never having been
  released;
- the key prints among the configuration keys in `config ls`;
- the DDL file's comments are taken from §5 verbatim, so v4 also
  carries every comment by which the v3 file had drifted from §5 (20
  diff hunks between the two files, the header's version line
  included).
