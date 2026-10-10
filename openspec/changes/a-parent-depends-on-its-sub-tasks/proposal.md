# Change: a parent task depends on its sub-tasks, and a wait on a task is a depends edge

Target: the agent contract `plugin/skills/selftracked/references/PROMPT.md`
(the `rel` and `park` bullets), the `rel add` and `park` help pages
(`internal/verb/help_relations.go`, `internal/verb/help_tasks.go`), their
test `TC-HELP-13`, `docs/v0-test-design.md` and the revision history of
`docs/v0-spec.md` at revision 3.215. Size class **full** (help text and a
test change). Task **#312**, epic `schema-review`, story S4.

## Rationale

The options research `docs/research/2026-10-10-schema-review-s4-options.md`
asked how a group of tasks becomes a fact of the schema (section 2) and
how a wait on a task is read (section 4). The validation
`docs/research/2026-10-10-schema-review-s4-questions-resolved.md` found:

- Both groups the tracker has held are plain `depends` edges, so no new
  type is needed (Q1).
- The trackers a model knows keep a single-parent hierarchy apart from
  blocking, and their "blocked by" points the way `depends` does.
  `blocks` is the reverse
  (`docs/research/2026-10-10-task-relations-prior-knowledge.md`).
- No parked task carries a `depends` edge. The `park` page does not say
  that a wait on a task is that edge (Q3).

This change says both in the words a model already uses. No rule,
refusal, threshold or schema changes.

## Inline delta

### Edit 1 — PROMPT.md, the `rel` bullet

Before:

```
    so ordering between tasks is this edge and never `after #NNN` prose
    in a note. `relates` is context with no ordering. `supersedes`
```

After:

```
    so ordering between tasks is this edge and never `after #NNN` prose
    in a note. It reads as "blocked by": a parent task `depends` on each
    of its sub-tasks, so it stays off ready until they all close; there
    is no `blocks` type (the reverse of `depends`) and no `parent` type.
    `relates` is context with no ordering. `supersedes`
```

### Edit 2 — PROMPT.md, the `park` bullet

Before:

```
  - `reopen <id> --why TEXT` · `park <id> --why TEXT` · `unpark <id>`
```

After:

```
  - `reopen <id> --why TEXT` · `park <id> --why TEXT` · `unpark <id>`
    — a wait on another task is a `depends` edge, not a park.
```

### Edit 3 — `internal/verb/help_relations.go`, the `rel add` page

Before:

```
		"  supersedes means the newer task replaces the older one's intent.\n",
```

After:

```
		"  supersedes means the newer task replaces the older one's intent.\n" +
		"  depends reads as \"blocked by\": a parent task depends on each of its\n" +
		"  sub-tasks. There is no blocks type and no parent type.\n",
```

### Edit 4 — `internal/verb/help_tasks.go`, the `park` page

The `helpPark` value gains a `Notes` field after its `Args` line:

```
	Notes: "  A wait on another task is a depends edge (strk rel add), not a park:\n" +
		"  the task stays off ready until the other task is finished.\n",
```

### Edit 5 — `internal/verb/help_when_rule_test.go`, `TC-HELP-13`

The `rel add` case gains the fragment
`depends reads as "blocked by": a parent task depends on each of its sub-tasks`.
A third case is added for `strk help park`, with these properties:
- its signature is `park <id> --why TEXT [--json]`;
- its fragment is `A wait on another task is a depends edge (strk rel add), not a park`;
- its examples must not write `after #`, under the same check the other
  two cases use.

The test's doc comment names the change.

### Edit 6 — `docs/v0-test-design.md`

`TC-HELP-13`'s row adds this clause: "`strk help rel add` also reads
`depends` as "blocked by" for a parent and its sub-tasks; `strk help park`
names a wait on another task as a `depends` edge". The revision line and
a revision paragraph name this change, and §13's "As of revision" line
follows the revision line. No row is added, so §13's totals are unchanged.

### Edit 7 — §1, revision history

Before:

```
(rev 3.215) → this revision.
```

After:

```
(rev 3.215) → a parent task depends on its sub-tasks, and a wait on a
task is a depends edge: the agent contract's `rel` and `park` bullets
and the two help pages say so in the words a model already knows
(`a-parent-depends-on-its-sub-tasks`, the agent contract, §6.1 help
pages; task **#312**)
(rev 3.216) → this revision.
```

## Status

Drafted and applied 2026-10-10; size class **full**. An independent
verifier reviews it in place of the round, by the owner's standing word
for autonomous runs. Verifier outcome: ACCEPTABLE, 0 BLOCKER, 0 MAJOR, 3 MINOR.
Two were fixed: the `park` note is now worded as the `rel add` page words
it, and Edits 5 and 6 name every touched line. The third, the concrete
revision numbers, follows the precedent of the change before this one.

## Ratification

Owner, 2026-10-10, by meaning: work the questions that need no owner, and
choose options in the light of what the model already knows. Q1 and Q3
dissolved under validation
(`docs/research/2026-10-10-schema-review-s4-questions-resolved.md`).
