# Verifier review outcome: the reference follows §8.2's diff counts (revision 54)

Date: 2026-10-09. Object: `docs/v0-entity-state-reference.md`, revision 54.
Origin: a named risk of the plugin S5/S6 run, assessed in
`docs/research/2026-10-09-named-risks-assessment.md` (R1, FIX).

## What changed

Spec revision 3.203 (task #426) counts the dump header in §8.2's diff
counts: a status flip and `create` are three lines, `story done` four,
`story unblock` three. The reference still said a status flip "diffs as
two lines" in two passages, and the story card called `story done` a
three-line diff. All three passages now follow §8.2, and the
Revision 54 paragraph records the change.

## Verifier passes

- Pass 1 (ws-verifier, sonnet): NOT ACCEPTABLE, one MAJOR: the story
  card's `story done` passage still said three lines. It was taken into
  scope.
- Pass 2: ACCEPTABLE, no findings. Checks: `grep -n "two lines\|two-line"`
  matches only the quoted phrase in the Revision 54 paragraph; every
  changed count equals §8.2; nothing outside the three passages, the
  header and the paragraph changed.

## Risks assessed and not fixed

R2 (the session rule text keeps "End every session with a bookkeeping
commit") and R3 (safe_load and archived events) are recorded NO-FIX in
the assessment: R2 is the keep the amendment
`the-working-loop-narrows-to-the-tracker` states, and R3 has no code
path today (`events archive` is a deferred verb).
