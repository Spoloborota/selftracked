# Plan: the tracker moves to the model's vocabulary and structure

Date: 2026-12-06. Epic `prior-alignment`, stories S7, S2 and S8. Owner
rulings recorded on #297 (2026-12-06): rename in one migration, stored values
included; replace a name models do not understand, never alias it; at every
fork choose the full replacement; before a command, flag or stored value is
added or renamed, measure what models type for it.

## Why

The tracker was named from the inside (`prime`, `worklog`, `park`, `stale`,
`--label`, a story as the only unit "in progress"). Its user is a model
trained on GitHub Issues, Jira and Linear. Each divergence is paid in
always-loaded instructions, extra calls and refusals, or silent non-use. While
no adopter exists, the tracker moves to the model's language as a whole.

## Evidence already in hand

1. The 630-session baseline, docs/research/2026-12-06-prior-harness-baseline.md:
   the refused calls the models typed (a story as `signin/S1`, a task status
   IN-PROGRESS, verbs `search`, `history`, `status`, `close`, `attach`,
   `task`, `list --all`, a label on a task).
2. The real-session journal analysis,
   docs/research/2026-12-05-agent-priors-journal-and-vocabulary.md: the same
   guess classes from this repository's own agents.
3. The distance table, docs/research/2026-12-06-vocabulary-distance-table.md.

## Order of work

1. **S7, the work-unit model.** How a model organizes work above a task.
   - Open-ended flow cases in the harness: the model gets an idea ("add
     sign-in by email; organize the work and start") and only the binary's
     help; recorded: whether it makes an epic, how it splits the work (stories,
     tasks, sub-tasks), how it attaches tasks, what it tries to set in
     progress.
   - Upper-level operation cases: close an epic, split a story, move a task
     to another story, report progress; recorded: what it types that does
     not exist.
   - One probe without the tool: "plan this idea in a tracker", no help, to
     see the hierarchy the model builds when nothing is imposed.
   - A research document with variants: keep the structure, rename its
     levels, or replace it with the common one (for example a parent task
     with sub-tasks for a story); for each, what is lost (one story in
     progress per epic, evidence of done, epic criteria). The owner chooses.
2. **S2, the replacement table (#551).** Every verb, flag, status, relation
   kind, role and reference form: our name, the name models reach for, the
   evidence. Where the trackers disagree, GitHub's name wins. A fresh agent
   attacks it; the owner approves it. It waits for S7 on the hierarchy's
   names.
3. **S8, the migration.** One pass: specification amendment, a schema
   version with a data transform, code, tests, help and refusals, no
   aliases. Before the after-run, the cases whose wording contradicts the
   route are rewritten (#552). Then the corpus re-run against the S1
   baseline gives criterion 3's after figure.

## Known limit

A familiar name does not by itself make a model record a relation: the
journal shows `depends` rarely used though its name is familiar. That is
carried by the contract and the refusals, not by the rename.
