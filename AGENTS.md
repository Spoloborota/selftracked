# AGENTS.md

This repository tracks its own work with **selftracked**. Whatever harness
you run under:

- **Read the state first.** Run `strk prime --json` at the start of a
  session for the current epics, ready work, blocked questions, and totals.
  `STATE.md` is the human-readable projection.
- **Change state only through verbs.** Never touch `.selftracked/db.sqlite`
  or hand-edit `.selftracked/dump.sql`. The full rule and the verb catalog
  are the agent contract, `plugin/skills/selftracked/references/PROMPT.md`.
- **Never answer product-owner questions.** Raise them (`story block
  --reason`, an IN-REVIEW task) instead.

Full instructions: `plugin/skills/selftracked/references/PROMPT.md` (the
selftracked plugin's `/selftracked:selftracked` loads it).
