# Change: show prints the relations

Target: `docs/v0-spec.md` at revision 3.217 (§6.2's `show` row and the
revision history), `docs/v0-entity-state-reference.md` and
`docs/v0-test-design.md`. Size class **full** (code and tests). Task
**#500**, epic `schema-review`, story S4.

## Rationale

Q2 of `docs/research/2026-10-10-schema-review-s4-questions-resolved.md`
asked whether to stop a task from closing while a task it depends on is
open. The question dissolved: across 700 committed dumps, no task ever
closed that way. The trackers a model knows show blocking on the task
and do not prevent the close
(`docs/research/2026-10-10-task-relations-prior-knowledge.md`).
This tracker had no such display: `show` read no `task_links`, and
`strk show 226` omitted the three `depends` edges that `rel tree 226`
prints.

This change adds that display in the tracker's own words. Direction is
marked as `rel tree` marks it, `relates` unmarked from either end. Key names that match a model's priors are left to the
vocabulary audit of the prior-alignment epic. Verb only: no schema change.

## Inline delta

### Edit 1 — §6.2, the `show` row

Before:

```
so the absence of an attribution is legible as absence rather than as an empty value. It is read from `tasks.dup_of` directly
```

After:

```
so the absence of an attribution is legible as absence rather than as an empty value. **A task reference also prints its relations** (amendment `show-prints-the-relations`, task **#500**): one `  relations: TYPE #NN (STATUS)` line per `task_links` edge the task holds, then one `  relations: TYPE (inbound) #NN (STATUS)` line per directed edge another task holds to it — `relates` being symmetric, it prints unmarked from either end, as `rel tree` prints it — each group ordered by type and then by the other task's numeric id, the edge's `note` appended as ` — NOTE` when non-empty, the lines printed before the artifact lines; in `--json`, a `relations` array of `{type, task, status, inbound, note}` objects in the same order, `task` the `#NN` string, `note` absent when empty, the array present and `[]` when the task has none. A DUPLICATE task's `duplicates` edge therefore prints twice, as the headline's `dup-of:` token and as a relation line, the two being independent readers of one fact. The trackers a model knows show what blocks a task on the task itself, and before this `show` read no `task_links`; `rel tree` remains the multi-level reader. It is read from `tasks.dup_of` directly
```

### Edit 2 — the reference's read-verb sentence

Before:

```
key in `--json` — an unattributed task printing no token and carrying no
key (rev 3.149); `log <ref> [--limit
```

After:

```
key in `--json` — an unattributed task printing no token and carrying no
key (rev 3.149), and which prints a task's relations, its own edges and
then the inbound ones, as `relations:` lines and a `relations` array
(rev 3.218); `log <ref> [--limit
```

The reference's revision line and a revision paragraph name this change.

### Edit 3 — `docs/v0-test-design.md`

One `contract` row follows `TC-TASK-214`. `TC-TASK-215` checks:
- the relation lines and their order;
- the inbound spelling;
- the note;
- the `--json` array, which is `[]` for a task with no edge.

§13 is recounted: TC-TASK goes from 214 to 215, and the total from 1960
to 1961. The revision line and a revision paragraph name this change.

### Edit 4 — §1, revision history

Before:

```
(rev 3.217) → this revision.
```

After:

```
(rev 3.217) → show prints the relations: a task reference lists its own
edges and the inbound ones, with the other task's status, in text and
`--json` (`show-prints-the-relations`, §6.2; task **#500**)
(rev 3.218) → this revision.
```

## Status

Drafted and applied 2026-10-10; size class **full**. An independent
verifier reviews it in place of the round, by the owner's standing word
for autonomous runs.

## Ratification

Owner, 2026-10-10, by meaning: work through, without the owner, the
questions that need no owner, choosing in the light of what the model
already knows. Q2 dissolved into this display. The format and the key
names are the session's decision, revertible by a later amendment.
