# Schema-review S4: the seven owner questions after validation

Date: 2026-10-10. Object: the seven owner questions in section 9 of
`docs/research/2026-10-10-schema-review-s4-options.md`. Each question was
put to a fresh researcher. That researcher re-derived the figures from the
tracked dump, attacked the recommendation and looked for a better option.
At the owner's request, a further researcher then weighed questions 1-4
against what a model already knows about trackers
(`docs/research/2026-10-10-task-relations-prior-knowledge.md`). The figures
below are those researchers' re-derivations at HEAD, recorded on 2026-10-10.

## Answer

Five of the seven questions dissolve. Two need the owner:
- question 4, whether `create` gains relation flags now or the
  prior-alignment vocabulary audit names them first;
- question 5, confirming the withdrawal of #405, which the owner filed.

Two findings change the work list:
- `show` prints none of a task's relations;
- #473's park condition is met.

## Per question

**Q1, a group of tasks. Dissolved: 1A.**
- 1D is ruled out: a story holds tasks of one epic
  (`internal/schema/ddl.sql:96-97`), and #277's parts sit in four epics.
- 1B and 1C serve one group in 497 tasks. The no-over-engineering
  ruling rejects them (`docs/research/2026-10-07-round-461-owner-items-rulings.md:16-18`).
- A second, reversed group exists: #318, #321, #322, #328 and #347
  depend on #352. Plain `depends` expresses both groups; a part-to-umbrella
  type would express only one.
- 1B also adds a loop that `rel cycles` cannot see. Cycles are checked
  per type, and a mixed-type loop is legal (`docs/v0-spec.md:3470`).
- The prior agrees. The common trackers keep a single-parent hierarchy
  apart from blocking. "Umbrella" and "part-of" appear in none of them.
  Our `depends` already points the way "blocked by" does.
- Cure: one contract and help sentence in the prior's words: a parent
  task `depends` on each sub-task, so it does not close before them.
  `blocks` is never an alias, because it points the other way.

**Q2, closing a task whose dependency is open. Dissolved: no close guard.**
- Across all 700 committed dumps, no task ever closed DONE while a
  `depends` target was open. No reopen ever touched a target.
- Both cited incidents were missing links, not early closes. A guard
  cannot act on a link that does not exist
  (`docs/research/2026-09-27-three-architectural-risks.md:39`, `:48`).
- The prior shows blocking and does not prevent it by default. The
  half we lack is the showing: `show` never reads `task_links`
  (`internal/verb/tasks_show.go:57-128`). `strk show 226` omits its
  three `depends` edges, which `strk rel tree 226` prints.
- Cure: `show` prints a task's relations, in text and `--json`. This is a
  §6.2 amendment and a verb change.

**Q3, waiting on a whole story. Dissolved: 3A only.**
- The one live story-wait, #473 "after S5 and S6", is already met: both
  stories are DONE.
- 3B would find 0 today, because no parked task has a `depends` edge.
- The contract already says ordering is a `depends` edge
  (`plugin/skills/selftracked/references/PROMPT.md:273-276`). The `park`
  help does not.
- Cure: one sentence in the `park` help. #473 is re-parked under the
  owner's postponement of 2026-10-10.

**Q4, relations at creation. Survives, narrowed.**
- Mechanically, the flag saves a command and recovers no lost link.
  45 of 78 `rel add` events come within two minutes of a create. 11 of
  those point into the new task, which a `create` flag cannot write.
- The phrase hint is right about half the time: 14 of 26 hits.
- The prior's shape is `gh issue create --blocked-by/--blocking/--parent`.
- What survives: whether to add the flags now, in our words, or to let
  the prior-alignment vocabulary audit (its S2) name them first. The
  hint is the prior-alignment S4 shape and is not taken here.

**Q5, #405. Dissolved to 5C, pending the owner's confirmation.**
- The only reader of the value behaves correctly:
  `internal/verify/install.go` checks the instance file when the value
  is `merged` and passes otherwise.
- `declined` is a defined opt-out (`docs/v0-spec.md:3477`), not a dead
  value.
- A rename needs per-version vocabularies and a migration, and it buys
  only reading.

**Q6, the unblocked story's view. Dissolved: nothing.**
- `story unblock` returns the story to READY, and `story start` then
  appends the IN-PROGRESS row. The stale BLOCKED row lasts only while
  the story sits READY, by design.
- One story shows it today: process-review S10.

**Q7, order. Dissolved: separately, as ready.**
- S4's "one amendment pack" binds the schema riders only.
- Items 2-4 add no migration whatever their order, and nothing is
  published before the postponed round #473.

## The bump pack after validation

The bump carries #494 (the tracker branch key, ruled 2026-10-09) and #396
(the DDL comments), and #405 only if the owner keeps it. Separate changes
that need no bump:
- the Q1 and Q3 contract and help sentences (light);
- `show` printing relations (full).

## Not checked

- That GitHub and Linear let a blocked issue close. Their docs are
  silent; this comes from training knowledge.
- Whether a golden test pins `epic show` or the `park` help wording.
