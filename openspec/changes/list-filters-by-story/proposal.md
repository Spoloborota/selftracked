# Change: list filters by story

Target: `docs/v0-spec.md` at revision 3.219 (§6.2's `list` row and the
revision history) and `docs/v0-test-design.md`. Size class **full** (a
new flag; code and tests). Task **#503**, epic `schema-review`.

## Rationale

Agents asked `list` for one story's tasks and could not: the journal holds
15 refusals of `list --story` over 6 days, each followed by a workaround
loop (`docs/research/2026-10-11-480-f10-validation.md:11-33`,
`docs/research/2026-10-11-480-f10-validation.md:75-97`). The task's
story already lives in `tasks.story` (§5) and `show` prints it; `list` has
no filter on it and its `--json` rows carry no story key, so the only
route was reading every task. The recommended scope is exactly one verb
(`docs/research/2026-10-11-480-f10-validation.md:171-189`). Verb only: no
schema change.

## Inline delta

### Edit 1 — §6.2, the `list` row's signature

Before:

```
| `list` | `list [--status S] [--epic SLUG] [--parked] [--labels]` |
```

After:

```
| `list` | `list [--status S] [--epic SLUG] [--story SID] [--parked] [--labels]` |
```

### Edit 2 — §6.2, the end of the `list` row

Before:

```
so `--status LABEL --parked` without `--labels` keeps the LABEL refusal and an unknown `--epic` given beside a refused pair is never looked up. |
```

After:

```
so `--status LABEL --parked` without `--labels` keeps the LABEL refusal and an unknown `--epic` given beside a refused pair is never looked up. **`--story SID` lists the tasks attributed to one story of `--epic`** (amendment `list-filters-by-story`): it is an equality test on `tasks.story` beside the epic's, so it takes the screens `create --story` takes — a value that is not `S<number>`, or a `--story` with no `--epic`, is refused `usage` before the database opens, and a story the epic does not hold is refused `not-found`, exit 1, nothing on stdout, after the epic's own existence check. A task with no story is never listed under one. A `--json` row carries a `story` key when its task is attributed, beside `epic`, and omits it otherwise; the text row is unchanged. |
```

### Edit 3 — `docs/v0-test-design.md`

One `contract` row follows `TC-TASK-215`. `TC-TASK-216` checks:
- `list --epic E --story S1` lists only the tasks attributed to S1;
- `--story` without `--epic`, a malformed id and a story the epic does not
  hold are refused with the tokens above;
- the `--json` row carries `story` only for an attributed task.

§13 is recounted: TC-TASK goes from 215 to 216, and the total from 1964
to 1965. The revision line and a revision paragraph name this change.

### Edit 4 — §1, revision history

Before:

```
(rev 3.219) → this revision.
```

After:

```
(rev 3.219) → list filters by story: `list --story SID` beside `--epic`,
and a `story` key in `list --json` rows (`list-filters-by-story`, §6.2;
task **#503**)
(rev 3.220) → this revision.
```

The Status line moves from revision 3.219 to 3.220.

### Edit 5 — the code, the help and the agent contract

`internal/verb/tasks_list.go` takes `--story`, screened by the helpers
`create --story` uses, and its `--json` row gains `story`;
`internal/verb/help_tasks.go` adds an example; the agent contract's verb
catalog line for `list` names `[--story SID]`. The test is
`TestListFiltersByStory` (`TC-TASK-216`).

## Status

Drafted and applied 2026-10-11; size class **full**. An independent
verifier reviews it in place of a FULL round, by the owner's standing
word (2026-10-10) for verifiers instead of a FULL round.

## Ratification

Ruled by the session on the owner's delegation (2026-10-11; the owner
keeps only principle questions), after a validating researcher
(`docs/research/2026-10-11-480-f10-validation.md`), recorded in #480's
note: "list --story with a story JSON key as its own small change now".
Adding a flag and an omitted-when-empty `--json` key leaves every shipped
behaviour as it was, so it is of the session's scope. The refusal tokens
and the key's name are the session's, revertible by a later amendment.
