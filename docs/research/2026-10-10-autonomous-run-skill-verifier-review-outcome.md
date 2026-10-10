# Verifier review outcome: the autonomous-run skill rewritten

Date: 2026-10-10. Object: `.claude/skills/autonomous-run/SKILL.md`, which
replaces the earlier version, and its new helper
`.claude/skills/autonomous-run/run.sh`. The owner asked for a skill adapted
from a neighbouring project's version and from this repository's past
autonomous runs. The owner's rulings of 2026-10-10, by meaning:

- the run arms a self-wake watchdog that stops itself when only the
  owner's answers remain, built on `/loop` in dynamic mode;
- the gates guard is a script beside the skill;
- verifiers keep replacing full critic rounds in autonomous runs, as a
  standing rule for now.

One independent verifier (ws-verifier, opus) reviewed the change, and a
narrow sonnet re-check followed.

## Pass 1: NOT ACCEPTABLE (0 BLOCKER, 2 MAJOR, 6 MINOR)

- V-1 (MAJOR): the item cycle wrote the outcome document after the gates
  run. The new file made `run.sh fresh` stale every time. Fixed: the
  order is now verify, outcome document, gates, tracker verbs, commit.
  Any edit after the gates run means a new run.
- V-2 (MAJOR): the watchdog was armed only at launch, so work restarted by
  an owner answer ran without it. Fixed: the restarting turn re-arms it.
- V-3: `note-status` accepted blank text. Fixed: it now exits 2.
- V-4: the helper's header overstated "refuses". Fixed in the wording.
- V-5: a lock with no pid yet counted as dead. Fixed: such a lock counts
  as live for a minute.
- V-6: the gates record did not name its command. Fixed: the record
  carries `cmd=`, and `fresh` requires it to match the command in force.
- V-7: an answer's tracker note lacked the contract's `PO:` token. Fixed.
- V-8: two home-relative paths. Fixed.

## Pass 2: ACCEPTABLE (1 MINOR)

All eight were confirmed fixed by scratch runs and by reading the text.
V-9 was a cosmetic line wrap, also fixed.

Deterministic results:
- `shellcheck` and `sh -n` on the helper exit 0;
- `grep -nE '~/|/Users/|work/local'` over both files finds nothing;
- in scratch repositories, each exit code of the helper behaves as its
  header states: 0, 1, 2, 3, 4 and 5.

Not checked:
- whether a scheduled wakeup fires after a turn that died on an API
  error; the skill says so and keeps the owner's "continue" as the
  fallback;
- a real `make gates` through the helper.
