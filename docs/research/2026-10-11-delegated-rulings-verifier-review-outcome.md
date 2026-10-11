# Delegated rulings: verifier review outcome

Date: 2026-10-11. Object: the rewrite of `.claude/CLAUDE.md` section
"Decision forks" (with non-negotiables 1 and 5) and the matching edits to
`.claude/skills/autonomous-run/SKILL.md`, which let the session rule on
forks and blockers of its own scope after research, an attack, a
re-derivation and an independent check, and keep principle-level,
costly-to-reverse and owner-only-knowledge questions with the owner.
Grounding research, read before the third draft:
`2026-10-11-agent-autonomy-escalation-boundary.md`,
`2026-10-11-agent-autonomy-verification.md`,
`2026-10-11-agent-autonomy-failure-modes.md`,
`2026-10-11-agent-autonomy-human-oversight.md`.

## 1. Passes

| Pass | Angle, model | Verdict | Findings |
|---|---|---|---|
| 1 (draft 1) | intent, sonnet | NOT ACCEPTABLE | 3 MAJOR, 3 MINOR |
| 1 (draft 1) | loopholes, opus | NOT ACCEPTABLE | 1 BLOCKER, 6 MAJOR, 4 MINOR |
| 2 (draft 3) | intent, sonnet | NOT ACCEPTABLE | 1 MAJOR, 4 MINOR |
| 2 (draft 3) | loopholes, opus | NOT ACCEPTABLE | 1 BLOCKER, 6 MAJOR, 3 MINOR |
| 3 (draft 4) | narrow re-check, opus | ACCEPTABLE | 3 MINOR, all 12 earlier closed |
| 4 (draft 5) | narrow re-check, sonnet | ACCEPTABLE | 1 MINOR (section 5) |

Every verifier got the owner's request, the diff and the gate commands,
never the author's reasoning.

## 2. Effect of the research on the text (draft 3)

- Before an experiment runs, the researcher writes down which result
  would refute the option (verification report, implications on decisive
  experiments).
- A verdict that leaves a problem as it is names the check that could
  have shown the problem matters, and its result (failure-modes report,
  implication 7).
- The attacker reports what it ran; a verdict with nothing run does not
  count (verification report, "a verdict without a run is a re-read").
- The main loop never accepts an agent's word that a command ran or
  passed (failure-modes report, implication 4).
- Every ruling records how to revert it; the boundary between the two
  scopes changes only by the owner's word (escalation-boundary report,
  implications 6 and 10 of the failure-modes report).
- Questions to the owner go one at a time; the skill's remaining "batch"
  wording was replaced (human-oversight report, implication 5).

## 3. Adjudication of pass 2

Accepted and fixed in draft 4:
- V-1 (BLOCKER): the scope guard covered only the stage being
  implemented. Now removing or weakening the scope, criteria or
  thresholds of any stage is the owner's.
- V-2: a blocker ruling had no allowed outcomes. Now it ends in a fix,
  a park with a named trigger, or an owner question; no ruling stands in
  for a verdict a verifier did not give.
- V-3: "take the option cheapest to revert, provisional" let a problem be
  left as is unchecked. Replaced by parking with the deciding evidence
  named as the trigger.
- V-4: the side of the line was unrecorded. Every ruling, forced and
  obvious ones included, is a tracker note naming why it is the
  session's, and the final verifier checks that too.
- V-5: an owner-list item stays the owner's inside an owner-ruled step
  unless that ruling settled it.
- V-6: "adding" is limited to what leaves every shipped behaviour as it
  was; changing what a shipped item does is the owner's.
- V-7: the override names the user-level "acceptable" rule for verdicts
  of the session's scope; a red result is still never acceptable.
- V-8, V-9, V-10, F1, F2: an untestable option says why; a ruled rule is
  defined; the final verifier is not the attacker; questions carry no
  task numbers, hashes or option letters; a new general principle is the
  owner's.

Rejected:
- F3: the batched-mode clause already puts questions "one after
  another".
- F4: naming the other open questions in one line each is a preview;
  answers still come one at a time.

Not adopted, recorded for later: escalating by a pattern of repeated
rulings, tracking the share of rulings the owner reverses, and verifier
independence by model family (one model vendor is available).

## 4. Pass 3 residue, fixed in draft 5

- V-n1: a blocker that comes back after its cause was fixed parks the
  item, which bounds the fix and re-verify cycle.
- V-n2: only an owner's ruling licenses a change to an owner-ruled rule.
- V-n3: when a blocker's cause is fixed as its own item, the blocked
  item's hunks are saved outside the tree meanwhile.

Gate line: `python3 scripts/check-citations.py` exit 0,
`sh scripts/check-doc-links.sh` exit 0, on every pass.

## 5. Pass 4

ACCEPTABLE: V-n1, V-n2 and V-n3 closed, one MINOR: the skill's section 8
named only the question outcome of a blocker ruling. Fixed: it now names
the fix, the park with a trigger and the question, and that a blocker
coming back after its fix parks the item.
