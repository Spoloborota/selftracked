# Change: create records its relations

Target: `docs/v0-spec.md` at revision 3.216 (§6.2's `create` row and the
revision history), the agent contract
`plugin/skills/selftracked/references/PROMPT.md` (the `create` bullet),
`docs/v0-test-design.md` and `docs/v0-entity-state-reference.md`. Size class **full** (code and tests). Task
**#499**, epic `schema-review`, story S4.

## Rationale

The owner ruled on 2026-10-10 to do Q4 of
`docs/research/2026-10-10-schema-review-s4-questions-resolved.md` now:
`create` takes `--depends <id>` and `--relates <id>`, each repeatable,
in the tracker's own words. The vocabulary audit of the prior-alignment
epic may rename them later. The prior is `gh issue create
--blocked-by/--blocking`, and `depends` already points the way "blocked
by" does (`docs/research/2026-10-10-task-relations-prior-knowledge.md`).

The flags are `rel add <new id> <type> <id>` run inside create's own
write, the way `--home` is `link` run there. They use the same door, so
the same checks and refusals apply, and a refusal aborts the whole
create. The invocation journal records a value as typed, since §6.1 types
a flag that takes a reference, and a task id is one. The journal's
structured set therefore names both flags. §6.1 had no form for a
repeated flag, so Edit 6 states one. The entity-state reference's
creation signature follows (its revision 61). No schema change.

## Inline delta

### Edit 1 — §6.2, the `create` signature

Before:

```
| `create` | `create --title T [--status OPEN\|IN-REVIEW\|NEEDS-TRIAGE (default NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label] [--home CLASS[@SCOPE]:RELPATH] [--json]` |
```

After:

```
| `create` | `create --title T [--status OPEN\|IN-REVIEW\|NEEDS-TRIAGE (default NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label] [--home CLASS[@SCOPE]:RELPATH] [--depends <id>]... [--relates <id>]... [--json]` |
```

### Edit 2 — §6.2, the `create` row's last sentence

Before:

```
It exists for the class R13 still watches — a task with no epic, which by definition has no epic trail to carry its narrative. |
```

After:

```
It exists for the class R13 still watches — a task with no epic, which by definition has no epic trail to carry its narrative. **`--depends <id>` and `--relates <id>` seat the new task's relations in the same transaction** (amendment `create-records-its-relations`, task **#499**): each is repeatable, and each occurrence is exactly `rel add <new id> depends|relates <id>` run inside `create`'s own write, after `--home`, depends first and then in flag order — the same checks, the same refusals, so a missing or non-workable target, an edge named twice or the new task's own id refuses the **whole** `create` with `rel add`'s own code and no task row lands. Each token is parsed as a §4 task reference in the verb body, before the instance is opened, where `rel add` parses its own, so a malformed id is the same `usage` refusal at exit 1; an empty occurrence is §6.1's absent flag. Each edge writes its own `rel` event after the `create` event, the trail the two-step door produces. A new task has no incoming edge, so no cycle through another task can form. |
```

### Edit 3 — PROMPT.md, the `create` bullet

Before:

```
    [--home CLASS[@SCOPE]:RELPATH]` — `--story` attributes the task to a
```

After:

```
    [--home CLASS[@SCOPE]:RELPATH] [--depends <id>]... [--relates
    <id>]...` — `--depends`/`--relates` write `rel add <new> depends|relates
    <id>` in the same write, repeatable; `--story` attributes the task to a
```

### Edit 4 — `docs/v0-test-design.md`

Two `contract` rows follow `TC-TASK-212`:
- `TC-TASK-213`: the edges land with the task, one `rel` event each after
  `create`, depends first, and the new task is off ready while a depends
  target is open.
- `TC-TASK-214`: a missing target, a LABEL depends target or an edge named
  twice refuses the whole create with `rel add`'s code, and no task row
  lands. A malformed id is `usage` at exit 1, and an empty occurrence is
  absent.

§13 is recounted: TC-TASK goes 212 → 214 and the total 1958 → 1960. The
revision line and a revision paragraph name this change.

### Edit 6 — §6.1, the journal record's flag values

Before:

```
  citation's `legacy:` reason excepted; every other flag's value, free
```

After:

```
  citation's `legacy:` reason excepted, a repeatable flag's occurrences
  joined by commas in the order typed; every other flag's value, free
```

### Edit 5 — §1, revision history

Before:

```
(rev 3.216) → this revision.
```

After:

```
(rev 3.216) → create records its relations: `--depends <id>` and
`--relates <id>`, repeatable, run `rel add` inside create's own write
(`create-records-its-relations`, §6.2, the agent contract; task **#499**)
(rev 3.217) → this revision.
```

## Status

Drafted and applied 2026-10-10. Size class **full**. An independent
verifier reviews it in place of the round, by the owner's standing word
for autonomous runs.

## Ratification

Owner, 2026-10-10, by meaning, on Q4: "do it now".
