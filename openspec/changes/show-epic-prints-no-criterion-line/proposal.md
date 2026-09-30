# Change: `show epic:SLUG` prints no criterion line

Target: `docs/v0-spec.md` §6.2 (the `criteria` row) and the revision
history.

Line numbers cited from `docs/v0-spec.md` are those before this change.


## Rationale

The `criteria` row says "`epic show` and `show epic:SLUG` print `  commits:
<value>` under the criterion line" (`docs/v0-spec.md:3116`). `show
epic:SLUG` prints no criterion line to print it under: the `show` row lists
an epic's `created_at` and its linked artifacts and nothing else
(`docs/v0-spec.md:3106`), the `epic` row and §5 say the two verbs share one
header reader and no section (`docs/v0-spec.md:3115`, `:757`), and
`showEpic` has never read `epic_criteria`
(`internal/verb/tasks_show.go:175-203`). The sentence came from amendment
`criteria-carry-their-commits`, whose code obligation took the shared
header reader for a shared criteria reader
(`openspec/changes/criteria-carry-their-commits/proposal.md:281-282`); that
premise was wrong. Making `show epic:SLUG` print criteria would widen the
`show` row, a feature nothing asks for. The options, and an independent
attempt to refute this one, are in
`docs/research/2026-09-30-b1-fork-show-epic-commits.md`; the finding is V-2
of `docs/research/2026-09-30-b1-schema-v3-verification.md`.

## Inline delta

### Edit 1 — `docs/v0-spec.md:3116` — the `criteria` row

Before (unique in the file):

```
`epic show` and `show epic:SLUG` print `  commits: <value>` under the criterion line **when the column is non-empty** and print nothing when it is empty, the conditional-field convention §6.2's other show surfaces already keep.
```

After:

```
`epic show` prints `  commits: <value>` under the criterion line **when the column is non-empty** and prints nothing when it is empty, the conditional-field convention §6.2's other show surfaces already keep; `show epic:SLUG` prints no criterion line, sharing only the header reader with `epic show`, so it prints no commits line either (amendment `show-epic-prints-no-criterion-line`).
```

### Edit 2 — the revision history and the Status line

The applier takes the next free revision number and writes it in both
places. Before (the running paragraph's tail, unique in the file):

```
→ this revision.
```

After:

```
→ `show epic:SLUG` prints no criterion line: the `criteria` row
said it printed the commits line under one, but it shares only the header
reader with `epic show` (`show-epic-prints-no-criterion-line`, §6.2; task
**#344**, epic `schema-review`) (rev: next free) → this revision.
```

## Status

Accepted; applied (spec 3.159). Drafted 2026-09-30; size class **full**
(spec text only; under the 16,384-byte cap). Review tier per `.claude/critic-lenses.md` §0: MEDIUM,
round replaced by the sweep of rule (a); class = normative contract text.
Applied in a spec-only commit ahead of the schema-version-3 commit of task
#344, whose test design (`TC-EPIC-179`) and test already assert the
corrected reading.

## Ratification

The owner's word of 2026-09-30, recorded in English by meaning: work
autonomously; research each blocker or question in a separate agent that
works out the options and picks the most suitable one, so that the work
need not block. The research picked this option, and a separate agent that
tried to refute it found no better one.
