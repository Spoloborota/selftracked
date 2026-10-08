# Critic round over #462 and #472 — the stage-five move and the security disclosures: outcome

Date: 2026-10-07. Object: the change proposal
`openspec/changes/round-461-stage-five-move-and-disclosures/proposal.md`
as drafted (commit `e8655f5`, 177 lines), before its application: §9
stage 5 and the adoption skill's stage 5 move `STATE.md` by `git mv`
only when git tracks it, by `mv` otherwise, and stop on an occupied
destination (task #462); §11.4's residue names the kept absolute `PATH`
components and the unguarded PreToolUse member's assumption, and §14 and
both READMEs say what the approval record does not guard against (task
#472). Mode `plan`, review tier MEDIUM (`.claude/critic-lenses.md` §0).
The owner signed the round's contract before it opened (Non-Goals NG-1
no guard, code or mechanism beyond the ruled wording; NG-2 text outside
the seven edits unless an edit creates a contradiction; NG-3 the
deferred tasks and the separate approval-record wording amendment; NG-4
the owner's signed security rulings; a stopping rule of one round, two
fix batches and one verification pass, with one micro-batch allowed for
minors of the last pass). Run
`2026-10-07-203410-462-472-stage5-disclosures`. No round telemetry.

## What the round did

Two lenses, one `sonnet` critic each: D domain correctness and S
security-and-leak (the declared security lens). They raised 15 findings
(2 major, 13 minor, no blocker): D 10, S 5. The orchestrator probed the
two hypotheses the critics could not run: with a symlinked
`.selftracked/` git cannot track the state file at all (`git add` exits
128, "beyond a symbolic link"), so `git mv` never ran there and the plain
`mv` does what the adopter's answer asks; a dangling link at the
destination is missed by `test -e` and seen by `ls -ld`.

Adjudication upheld 10 of the critics' rows (three of them duplicates of a
primary across the two lenses) and refuted 5. Fixers raised four
NOTICED rows (two upheld, two refuted), the verifier's first pass three
(two upheld, one refuted), and one class-kill row closes the 23 rows.

## The fixes

- Batch B1 (`83550ed`): the "does not guard against" sentence (Edits
  4-6) also names a process that can run `criteria add` or `criteria
  edit`, which approve the runnable text they store (major D-1 = S-1:
  the sentence understated the boundary §6.2 already states); the record
  is placed under the git common directory, not the git directory (D-2 =
  S-2); the skill's stage 5 names the test for an occupied destination
  (`ls -ld`, which sees a dangling link) and the tracked-file test for
  either direction (S-4 = D-5, D-6); Edit 3 states what a relative
  component does when present (S-5); the Ratification records that Edit
  3's assumption covers every relative component (D-7); the rationale
  cites lines (D-10).
- Batch B2 (`8060c62`): the Ratification names every departure from the
  signed wording (N-1, N-2).
- Micro-batch B3 (`41b5b5c`): the Ratification quotes the signed S-8
  sentence as signed and names Edit 3's stated consequences as a
  departure (V1-1, V1-2).

`make gates` exited 0 before each batch commit.

## Class-kill

The class `unrecorded-widening` — an After block departs from the
owner's signed wording and the Ratification does not say so — recurred
three times (D-7, N-1, V1-1). Its kill is a convention of the object
checked by a gate of the round: the Ratification names every departure,
and the gate fails while one of the four known departures is missing
from it. It passed after B2 and again after B3. The recount also printed
`CLASS-KILL DUE` for `security-pii` over D-1 and N-1, both classed by
judgment; that tag is a classification and not a recurring mistake, so
no gate was built and the decision is left to the owner.

Owner's ruling, 2026-10-08: no gate is built for `security-pii`; the
tag stays a classification.

## Verification

Pass 1, one fresh `sonnet` verifier over all 13 upheld rows with a full
re-inspection (26.6 % of the object's lines changed): 13 landed, no
partial, no not-landed; three new minors. Pass 2, one fresh verifier
over the micro-batch: 2 landed, no new finding; the earlier criteria
re-run green. The verdict streak is met on two clean passes.

## Outcome

23 rows, all terminal: 15 `verified-landed`, 8 `refuted-with-reason`;
no residue, no `out-of-scope-by-contract`, no frozen row. Exit family
clean-streak; ledger closed 2026-10-07. Every row of the security class
was fixed, so none waits for the owner's signature. The refuted security
row S-3 (the plain `mv` through a symlinked instance) was declassed in
writing: no attacker and no privilege boundary, and the move goes where
the adopter asked.
