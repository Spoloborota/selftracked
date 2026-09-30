# Change: moving the epic never carries the story

Target: `docs/v0-spec.md` §6.2 (the `edit` row), `PROMPT.md` with its
scaffold mirror and golden, and the revision history.

Line numbers cited from `docs/v0-spec.md` are those before this change.


## Rationale

`tasks.story` is a story id scoped to `tasks.epic`, constrained as the pair
`(epic, story)` against `stories(epic, id)` (`internal/schema/ddl.sql`,
amendment `tasks-carry-their-story`). The `edit` row states how `--story`
re-homes a task inside its epic and that `--detach` clears the story with
the epic (`docs/v0-spec.md:3112`), but not two cases the code has to decide:

1. **`--epic SLUG` alone on a task that carries a story of another epic.**
   Keeping the id either fails the foreign key or, when the new epic holds
   a story of the same number, attributes the task to an unrelated story
   without a word. Clearing it silently loses the attribution unannounced.
   Refusing guesses nothing, names the two spellings that say what happens
   to the story, and can later be relaxed without breaking a caller, where
   the reverse could not. The ratified proposal already says "re-homing
   travels `--epic SLUG --story SID`"
   (`openspec/changes/tasks-carry-their-story/proposal.md:44-47`); that
   sentence never reached the spec.
2. **`--story` beside `--detach`.** The row's no-epic refusal speaks of a
   row that has no epic before the command, so it does not literally cover
   an epic-homed row that `--detach` empties. The CHECK makes a story
   without an epic unstorable; the refusal class is what this edit states.

Options, the attack on them and the chosen wording:
`docs/research/2026-09-30-b1-fork-edit-home-flags.md`; the finding is V-3
and V-6 of `docs/research/2026-09-30-b1-schema-v3-verification.md`. The
code and `TC-TASK-208`/`TC-TASK-209` land with the schema-version-3 commit
of task #344.

## Inline delta

### Edit 1 — `docs/v0-spec.md:3112` — the `edit` row

Before (unique in the file):

```
and clearing the story alone has no flag in v0.
```

After:

```
and clearing the story alone has no flag in v0. **Moving the epic over a stored story is refused** (amendment `moving-the-epic-never-carries-the-story`): `--epic SLUG` without `--story` on a task whose stored story belongs to another epic is a `usage` refusal at exit 1, the row unchanged, naming `--epic SLUG --story SID` (re-home the pair) and `--detach` (clear both) — the stored id is scoped to its old epic, so it is never kept, guessed or cleared silently; `--story` beside `--detach` is the same `usage` refusal, `--detach` leaving no epic to scope the story by.
```

### Edit 2 — `PROMPT.md`, the `edit` catalogue line, and its two mirrors

The same edit reaches `internal/scaffold/templates/PROMPT.md` and, by
`go test ./internal/scaffold -update-golden`, the golden
`internal/scaffold/testdata/golden/PROMPT.md`. Before (the After of
`tasks-carry-their-story` Edit 8(c), unique in each file):

```
    [--story SID]` — `--detach` clears the story with the epic;
```

After:

```
    [--story SID]` — `--detach` clears the story with the epic, and
    `--epic` alone on a task carrying a story is refused: move the pair
    with `--epic SLUG --story SID`;
```

### Edit 3 — the revision history and the Status line

The applier takes the next free revision number and writes it in both
places. Before (the running paragraph's tail, unique in the file):

```
→ this revision.
```

After:

```
→ moving the epic never carries the story: `edit --epic` alone on a
task carrying a story of another epic, and `--story` beside `--detach`,
are `usage` refusals, the stored id being scoped to its old epic
(`moving-the-epic-never-carries-the-story`, §6.2; task **#344**, epic
`schema-review`) (rev: next free) → this revision.
```

## Status

Accepted; Edits 1 and 3 applied (spec 3.160), Edit 2 with the code. Drafted
2026-09-30; size class **full** (a refusal is a rule; under the
16,384-byte cap). Review tier per `.claude/critic-lenses.md` §0: MEDIUM,
round replaced by the sweep of rule (a); class = normative contract text
(a refusal). Edits 1 and 3 land in a spec-only commit ahead of the
schema-version-3 commit of task #344; Edit 2 lands in that commit with the
code, `PROMPT.md` being part of it.

## Ratification

The owner's word of 2026-09-30, recorded in English by meaning: work
autonomously; research each blocker or question in a separate agent that
works out the options and picks the most suitable one, so that the work
need not block. The research picked refusal; a separate agent that tried
to refute it upheld refusal, corrected one of its reasons (a clear riding
on an epic move is not contradicted by the spec, only unannounced) and
showed that the `--story`/`--detach` case is a gap to state too, which
Edit 1 does in its wording.
