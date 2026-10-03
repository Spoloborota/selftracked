---
name: autonomous-run
description: Autonomous backlog run — drive every open epic's next stories to the point where a critic round or an owner-only decision is needed, in parallel streams, with no owner in the loop. Invoke as /autonomous-run, or when the owner asks in any wording to "run everything the backlog allows without me".
---

# Autonomous backlog run

The owner is away. Everything the tracker already allows is executed;
nothing is asked mid-run; the run ends with one list. The working
contract (`plugin/skills/selftracked/references/PROMPT.md`) and
`.claude/CLAUDE.md` stay in force; this
skill only fixes the order and the stop rules.

## 1. Entry

1. `strk prime`. A diverged dump stops the run (the contract's §8.4).
2. `strk show <work-plan task>` when the owner named one, else
   `strk list --status OPEN` for the tasks the run may take.
   The owner's orders recorded in that task are followed literally,
   including any ordering between streams and any epic marked
   "untouched".
3. Read the project memory index for standing postponements (today: no
   critic-ledger round until the next plugin release).
4. Working tree clean before the first spawn (`git status --porcelain`
   empty); otherwise stop and report.

## 2. Streams

- One stream per ACTIVE epic, run in parallel; one IN-PROGRESS story per
  epic (the WIP index enforces it). `story ready` then `story start`
  the epic's next story. A BACKLOG epic is never activated by this run.
- When a story closes or blocks, the same stream opens the epic's next
  story and continues, until the epic has no story that can proceed.
- An epic the owner excluded by name is not touched even for bookkeeping.

## 3. Per story

1. **Probe first.** One `class: probe` agent (sonnet) gathers the
   obligations and the code touch points into a fact sheet in the
   scratchpad, every claim `file:line`. The main loop reads it and rules
   on every ambiguity it lists, in writing, inside the fixer brief.
2. **Forks.** A fork between designs or readings goes to a
   `class: research` agent (sonnet) that writes a dated options
   document under `docs/research/` and ends with a verdict: dissolved
   (one option left standing) or survives. A dissolved fork is
   implemented; a surviving fork is recorded for the end report and the
   story continues on every part that does not depend on it.
3. **Work.** Implementation and drafting go to `ws-fixer` (opus when
   design judgment is needed, sonnet otherwise) or a `class: draft`
   agent for proposals and documents; one writer per file set at a
   time. A proposal is drafted with the pack's application order fixed
   and every Before quoted as the earlier proposal leaves it.
4. **Check.** `ws-readback` (haiku) runs the gates and tests against a
   literal expected line; `ws-verifier` (opus for an applied batch or
   a proposal pack, sonnet otherwise) re-derives what was claimed.
   Findings come back to the main loop, which adjudicates and briefs the
   next fixer; the loop repeats until the read-back is green.
5. **Evidence.** A story's gate evidence is a tracked dated document
   under `docs/research/` (the outcome, the decisions taken, the test
   run's result line), never an agent's assertion and never a
   gitignored path. Epic criteria are marked met with that document as
   evidence when the run satisfies them.
6. **Tracker before commit.** The tracker verbs for a change run
   before its commit so the hook folds the dump in; `story done` cites
   the commit it lands in and the evidence document; the next story is
   opened in the same step.

## 4. Stop rules

A stream stops, with its story left IN-PROGRESS and its evidence
recorded, when the next step would be:

- a critic round (any tier) — never started by this run;
- a ruling only the owner can give (privacy, security, a spec
  deviation, a value trade-off that survived research);
- a `git push` or any publication;
- a schema-version bump or an amendment's application before the
  owner's ratification of the proposal.

The run ends when every stream has stopped or when the tracker offers
no story that can proceed.

## 5. Exit

1. Bookkeeping commit of the refreshed dump and `STATE.md`, staged by
   exact path; a harness's attribution lines may stay in the message
   (`.claude/CLAUDE.md`, Conventions).
2. One report to the owner, in the owner's language, grouped by stream:
   what landed (commits), what stopped and on which rule, every
   surviving fork with worked options and a recommendation, and the
   open items that wait for the owner, each as a task id.
