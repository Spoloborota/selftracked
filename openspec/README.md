# Change proposals

A deviation from `docs/v0-spec.md` travels as one directory under
`changes/<name>/` holding exactly one `proposal.md` with four parts:
**rationale** (why, with evidence cited to file and line), **inline
delta** (the exact before/after text of every edit, in the proposal
itself, no parallel tree), **status** (accepted / applied, and the review
tier), **ratification** (the ruling, quoted and dated: the owner's, or
for a deviation of the session's scope the session's own decision with
its evidence). No `tasks.md`, no `design.md`; tracking lives in
`.selftracked/`, never in the change directory. Evidence lives under
`docs/research/` and is cited, never restated. That the proposal exists
before the deviating code lands is non-negotiable 1 of `.claude/CLAUDE.md`.
This file holds the rules read while a proposal is drafted and before
it is applied.

## Size class

A proposal declares its size class before the edit and names it in the
applying commit's title:

- **light** — at most 4 KB (4096 bytes): the before/after, a one-line
  rationale and the ratification quote — for a wording change that alters
  no rule, threshold or criterion.
- **full** — at most 16 KB (16384 bytes) — otherwise.

The ceiling is checked by a command, not by eye: run `wc -c
openspec/changes/<name>/proposal.md` before the applying commit; the
class holds when the byte count is at or below its ceiling — 4096 for
light, 16384 for full — and a count above it means the proposal is
misclassed.

A light proposal whose applying commit touches code or tests was
misclassed: redo it as full.

## Revision number

A proposal's revision-history edit names no number: it writes "the next
free revision" and the applying commit assigns the number from the spec's
Status line at that moment, in both places. Two drafts written the same
day otherwise claim the same number.

## Before text

An accepted proposal can wait while its target moves on. Before its
review round opens, and again before its applying commit, the applier
re-finds every Before block at HEAD, byte for byte; a revision-history
Before block is expected to differ (see "Revision number"). A block that
no longer matches is rebased in the proposal first, never adapted in the
target while applying.
