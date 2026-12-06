# Vocabulary distance table

Date: 2026-12-06. Task #297, story S2 of `prior-alignment`, epic criterion 2.
Every name the tracker exposes is set against GitHub Issues, Jira and Linear,
with its distance and whether the deviation is ruled. The measurements behind
it (journal guesses, the one-time rename variant) are in
`docs/research/2026-12-05-agent-priors-journal-and-vocabulary.md`, which this
document completes rather than repeats.

Distance: **same** (the name and meaning match at least one of the three),
**close** (a matching notion under another name), **none** (no counterpart),
**collision** (the same word means something else there).

Ruling: **stored** means the owner's ruling of 2026-12-05 on #297, by meaning:
no serious schema change, stored values keep their names; the journal analysis
requires none. Every status, relation kind and artifact role is a stored value
under a CHECK constraint (`internal/schema/ddl.sql`). **unruled** means no
owner ruling covers the name yet.

## Sources

- GitHub Issues and Jira Cloud: the official-documentation reading of the
  2026-12-05 document.
- Linear: <https://linear.app/docs/issue-property> (statuses, relations,
  labels), <https://linear.app/docs/parent-and-sub-issues>,
  <https://linear.app/docs/triage>, <https://linear.app/docs/projects>,
  fetched 2026-12-06. Default statuses: "Backlog > Todo > In Progress > Done >
  Canceled"; a reserved Duplicate status; Triage "acts as an Inbox"; relations
  "blocked, blocking, related, and duplicate".

## Task statuses

| Here | GitHub | Jira | Linear | Distance | Ruling |
|---|---|---|---|---|---|
| OPEN | open | To Do | Todo / Backlog | same | stored |
| NEEDS-TRIAGE | a `needs triage` label by convention | none by default | Triage | close | stored |
| IN-REVIEW (waits for the owner's decision) | none | In Review (a common custom status, code review) | In Review (custom, code review) | collision | stored |
| DONE | closed, completed | Done | Done | same | stored |
| WONT-DO | closed, not planned | resolution Won't Do | Canceled | same | stored |
| DUPLICATE | closed, duplicate | resolution Duplicate | Duplicate | same | stored |
| LABEL (a marker row, not work) | a label tags an issue | a label tags an issue | a label tags an issue | collision | stored |
| no in-progress task status (a story holds work in progress) | Projects status In Progress | In Progress | In Progress | none | stored |
| parked (a flag with a reason) | none | none | none | none | stored |

## Relations

| Here | GitHub | Jira | Linear | Distance | Ruling |
|---|---|---|---|---|---|
| depends | blocked by | is blocked by | blocked by | close | stored |
| relates | none | relates to | related | same | stored |
| duplicates (`set-status DUPLICATE --dup-of`) | duplicate | duplicates | duplicate | same | stored |
| supersedes | none | none by default | none | none | stored |
| no parent and sub-task | sub-issues | sub-task | sub-issues | none | stored |

## Containers

| Here | GitHub | Jira | Linear | Distance | Ruling |
|---|---|---|---|---|---|
| epic (goal, criteria, close) | milestone or parent issue | Epic | Project | close | stored |
| epic statuses BACKLOG, ACTIVE, PAUSED, CLOSED, DISSOLVED | open / closed | To Do / In Progress / Done | project statuses, renameable | close | stored |
| story (the unit of execution and the WIP slot, no estimate) | none | Story (a user story issue type) | none | collision | stored |
| story statuses PLANNED, READY, BLOCKED, IN-PROGRESS, DONE, DISSOLVED | none | To Do / In Progress / Done | Todo / In Progress / Done / Canceled | close | stored |
| criteria (an epic's acceptance criteria) | none | none by default | none | none | stored |
| worklog states IN-PROGRESS, DONE, BLOCKED-ON-OWNER, DISSOLVED | none | none | none | none | stored |

## Artifact roles

home, origin-research, evidence, grounding, decision-package, adr, workdir,
output, report, run: none of the three has typed document links; each attaches
a free link or a document page. Distance none, ruling stored.

## Verbs and flags

| Here | Common name | Distance | Ruling |
|---|---|---|---|
| create, list, show, edit, reopen, `--title` | the same in `gh issue` | same | — |
| set-status | `gh issue close` / Jira transition | close | unruled |
| rel add / rel rm | Jira link issues; Linear add relation | close | unruled |
| park / unpark | none (Linear's snooze is per inbox) | none | unruled |
| dissolve | close as not planned / cancel | close | unruled |
| prime, ready, verify, state | none | none | unruled |
| stale (files changed under unfinished work) | GitHub's stale = inactive for a time | collision | unruled |
| link / unlink (attach a document) | Jira's link = a relation between issues | collision | unruled |
| worklog | Jira's worklog = time spent | collision | unruled |
| `--label` / `--labels` (LABEL marker rows) | tag or filter issues by label | collision | unruled |

## What the journal says about the deviations

Of the deviations above, only the task statuses drew guesses: in-progress,
BLOCKED, PARKED, READY and TODO passed to `list --status` or `set-status`
(classes 2 and 7 of the 2026-12-05 document). They are answered by refusals
that name the right command (#519). In the whole journal (22,703 records to
2026-12-06) no call, refused or not, reads `stale` as inactivity, `link` as a
relation between two tasks, `worklog` as time spent or `--label` as a tag, and
no refusal comes from the direction of `depends`. Three refusals, on
2026-09-07, 09-08 and 09-15, used `worklog add` for a story's progress row,
which the story verbs write; the refusal names them, and none followed.

## Not verified

- Whether a collision costs silent misuse that no refusal records, for example
  an agent reading `worklog` as time spent. That needs the scenario corpus of
  story S1.
- Linear's default project status names: the fetched pages do not list them.
