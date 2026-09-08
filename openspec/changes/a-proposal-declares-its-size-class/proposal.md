# A proposal declares its size class before the edit

## Rationale

The proposal form (`.claude/CLAUDE.md:21-32`, from D-EP15
`docs/v0-execution-plan.md:84-101`) has no size guidance, and proposals
grew fourteen-fold while the work they carried did not: the median
proposal went from 2.9 KB in July to 39.7 KB in August, the median spec
edit stayed at 48 and 45.5 lines
(`docs/research/2026-09-05-proposal-size-and-light-form.md`, as of dump
6a33193453b0). Over the whole history of 144 proposals the median is
5.3 KB and the largest 102 KB; 64 exceed 8 KB, 56 exceed 16 KB, 53 exceed
24 KB — the count barely moves between 12 KB and 24 KB, so the ceiling's
exact value inside that band separates the same set of proposals: the
ones that restate their evidence inside themselves.

Four of the 48 proposals in the measured window were pure wording changes;
none of the four spec-versus-code divergences in that window was found by
a proposal document — critics and code landings found them all. A
lighter form loses nothing the full form was catching, provided the
before/after block and the ratification quote survive, and provided the
class is checked mechanically rather than self-declared: the applying
commit of a light proposal must touch no code and no tests.

## Inline delta

### `.claude/CLAUDE.md` — non-negotiable 1, after "…tracking lives in `.selftracked/`, never in the change directory."

Before:

```
   No `tasks.md`, no `design.md`; tracking lives in `.selftracked/`, never
   in the change directory.
```

After:

```
   No `tasks.md`, no `design.md`; tracking lives in `.selftracked/`, never
   in the change directory. A proposal declares its size class before the
   edit and names it in the applying commit's title: **light** — at most
   4 KB, the before/after, a one-line rationale and the ratification
   quote — for a wording change that alters no rule, threshold or
   criterion; **full** — at most 16 KB — otherwise. Evidence lives under
   `docs/research/` and is cited, never restated. A light proposal whose
   applying commit touches code or tests was misclassed: redo it as full.
```

## Status

Accepted; applied. Size class of this proposal: full (it changes a rule).
Review tier under `.claude/critic-lenses.md` §0: MEDIUM (normative
contract text). Round: held 2026-09-08 in one sitting with the other S5
amendments of epic `process-review`, FULL tier, five lenses; outcome
`docs/research/2026-09-08-r1-critic-round-outcome.md`.

## Ratification

Owner ruling, 2026-09-05, recorded by meaning: "Card 4 accepted in the
modified form — a short amendment form up to 4 KB with before/after, a
one-line rationale and the ratification quote; the class recorded before
the edit and shown in the applying commit's title; a post-hoc mechanical
check; a size ceiling also for the full form, the number to be set when
the amendment is drafted." Owner ruling on the number, 2026-09-05,
recorded by meaning: "act on the recommendation — 16 KB for the full
form." Tracker: task #275, story `epic:process-review/S5`.
