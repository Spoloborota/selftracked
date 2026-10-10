# Task relations (#312) re-judged against what an agent already knows about task tracking

Date: 2026-10-10. Epic `schema-review`, story S4, read through the premise of
epic `prior-alignment` (the driving model carries priors from GitHub Issues,
Jira and Linear; each deviation costs guesses and instruction surface).
Class: options research; it decides nothing. It re-weighs the four #312
sub-questions of `docs/research/2026-10-10-schema-review-s4-options.md`
(sections 2-5, "the options doc" below) and restates the mechanical
validations made for them the same day. Tracker reads were taken at HEAD
1af138bba4a5 with read verbs only.

## Answer first

| Q | Prior (what all three trackers do) | Recommendation |
|---|---|---|
| Q1 group | A **parent / sub-issue** (Jira: sub-task) hierarchy, separate from blocking | **1A now**, worded in prior vocabulary ("parent depends on each sub-task"); no `part-of`. If a typed form is ever taken, it is a `parent` on the child (`create --parent N`), i.e. 1C, not 1B |
| Q2 close guard | **Shown, not prevented**: GitHub and Linear document no enforcement; Jira enforces only by an opt-in workflow condition | **2D** (advisory rule) plus **`show` printing the task's relations**; 2B stays a P2-versus-P1 call for the owner, with a lower prior cost than it looks (Jira's condition is a known pattern) |
| Q3 wait on a story | Blocking is issue-to-issue; a group is waited on through its parent issue | **3A** (park help says a wait on a task is a `depends` edge); no 3C; 3B not earned (0 findings today) |
| Q4 relations at creation | `gh issue create --blocked-by/--blocking/--parent` exists | **4A** (`create --depends N`, `--relates N`, repeatable); 4B optional; a `--blocked-by` alias goes to the vocabulary audit (prior-alignment S2) |

The prior lens changes the mechanical picture in one place (Q2: the
"shown" half of "shown, not prevented" is missing today, because `show`
prints no relations) and confirms it in two (Q1: the prior's `parent` is
single-parent and separate, so a `part-of` type is the farthest option;
Q4: creation-time relation flags are standard in `gh`).

## What the three trackers do

| Concept | GitHub Issues | Linear | Jira | selftracked today |
|---|---|---|---|---|
| Ordering relation, names | "blocked by" / "blocking"; feature page titled "issue dependencies" [G1] | blocks / blocked by (UI), related, duplicate; API enum `blocks`, `duplicate`, `related`, `similar` [L1, L3] | link type Blocks: outward "blocks", inward "is blocked by" [J1] | `depends` (A depends B = A is blocked by B; `internal/schema/ddl.sql:115`) |
| Context / duplicate | (cross-reference by `#N`); duplicate close reason | related; duplicate (merge) [L1] | Relates, Duplicate, Clones [J1] | `relates`; `duplicates` via `set-status --dup-of` |
| Hierarchy | parent issue / sub-issue, one parent, up to 100 children, 8 levels [G2] | parent / sub-issue, `parentId` on the issue, not a relation [L2, L3] | `parent` field (replaced Epic Link) for epic > story > sub-task [J3] | epic > story > task; no task-to-task parent |
| Relation at creation | `gh issue create --blocked-by`, `--blocking`, `--parent`; `gh issue edit --add-blocked-by`, `--add-sub-issue`, `--remove-parent` [G1, G2, G3] | API and keyboard; creation-time relation not verified | link added on create screen (not verified this pass) | `create` has no relation flag (`strk create --help`) |
| Close while blocked | docs say nothing; blocked issues get a "Blocked" icon [G1, G4] | docs say nothing; blocker shown with a flag that turns green when resolved [L1] | links enforce nothing; opt-in workflow conditions and apps do [J1, J2] | allowed; no verb or rule reads `depends` (options doc section 1) |
| Close parent with open children | not described [G2] | optional per-team automation: parent auto-closes when all sub-issues are done; open sub-issues auto-close with the parent [L2, L4] | built-in "Sub-Task Blocking Condition" (opt-in) hides the close transition until sub-tasks reach chosen statuses [J2] | the umbrella (#277) is kept off ready by its `depends` edges (`ddl.sql:342-348`), not refused |
| Relation display on the item | `gh issue view` shows relationships; `--json blockedBy,blocking` [G1] | sidebar "Blocked by" [L1] | issue links panel | `show` prints no relation (`internal/verb/tasks_show.go:57-128` never reads `task_links`; `show --json` keys: artifacts, epic, note, parked, ref, status, title); only `rel tree` does |

An agent-oriented tracker an agent may also know, beads, phrases the same
edge as ours: `bd dep add A B` means A depends on (is blocked by) B, with
`--blocked-by` and `--depends-on` accepted as aliases, and `parent-child`
as a separate type [B1].

**Word proxy.** In the three products' own documentation and `gh`, the
relation is named "blocked by" / "blocks"; "dependency" is the family noun
(GitHub's page title), never the relation name, except in beads. The
hierarchy word is "parent" everywhere, the child "sub-issue" (GitHub,
Linear) or "sub-task" (Jira). "Umbrella" and "part-of" appear in none of
them. Our `depends` points the same way as "blocked by", so its distance is
the word only, not the direction; `blocks` is the reverse direction.

**What agents actually typed here.** The journal's 38 `usage` refusals of
agent calls (2026-10-03 to 2026-10-08) contain no `rel` class at all
(`docs/research/2026-10-08-355-journal-second-analysis.md:66-86`); `rel
tree` was the sixth most used verb with 81 calls and `rel rm`, `rel cycles`
had no successful agent call (same doc :94-103). F9's guessed forms are
statuses, story references, `--story` and JSON keys
(`docs/research/2026-10-08-tracker-failure-modes-observed.md:397-428`), and
include `BLOCKED` and `PARKED` passed as task statuses: an agent reaches for
"blocked" as a state, as GitHub derives it. The relation failure observed
is non-use, not misuse: #312's group was held in note prose, with no link row.
`rel add` with an unknown word refuses with `unknown relation type "X"` and
no hint (`internal/verb/relations.go:83`), so a guessed `blocks`,
`blocked-by` or `parent` gets no direction to the right form.

No earlier owner ruling names a relation word as a deliberate deviation
(searched `docs/research` and `docs/decisions` for "deliberate" near
vocabulary). The duplicate study compared the three trackers from training
knowledge and found the fix that mattered was "surfacing the action, not
changing what gets written"
(`docs/research/2026-09-07-duplicate-mechanism-options.md:220-243`).

## Q1. A group of tasks (umbrella and parts)

**Prior.** A group is a parent with sub-issues: a single-parent tree,
stored on the child, created with `--parent`, kept apart from blocking. No
tracker models it as "the parent is blocked by its children" by default;
Jira's opt-in Sub-Task Blocking Condition and Linear's opt-in auto-close
are the closest, and both treat closing order, not start order.

**Mechanical facts (restated from the validation).** One umbrella in 497
tasks (#277 over #303-#307, five `depends` rows with the note "umbrella
closes when this round's task is DONE"); one reversed group, members gated
by a review task (#318, #321, #322, #328, #347 each `depends` #352, note
"closes only after the combined FULL critic round"); the umbrella's parts
span four epics, so a story cannot hold them (`ddl.sql:96-97`). Neither 1B
nor 1C would have prevented #312's origin: no edge of any kind was written.
1B adds a cross-type deadlock the cycle check cannot see, because
acyclicity is per link type and "a loop mixing the two types is a legal
state" (`docs/v0-spec.md:3470`). The contract defines `depends` as "cannot
start until" (`plugin/skills/selftracked/references/PROMPT.md:273-274`),
but both groups use it as "does not close before".

**Distance.** 1A: the word `parent` finds nothing, so an agent with the
prior writes prose or guesses `--parent` (refused with no hint); once
taught, "the parent depends on each sub-task" is Jira's blocking-condition
reading and needs one sentence. 1B `part-of`: a new word the prior does
not have, and it would sit in the relation table, where Linear and GitHub
explicitly do not put hierarchy. 1C parent column: closest to the prior
(single parent, on the child, `--parent` flag), but it duplicates the fact
the `depends` edges already state and does not cover the reversed #352
shape, which in the prior is plain "blocked by".

**Recommendation: 1A**, with the contract and `rel add` help sentence
written in prior words: "a parent task with sub-tasks is recorded as the
parent `depends` on each sub-task; `depends` means the first does not
start, or for a parent does not close, before the second is finished".
Pair it with a refusal hint (cheap, verb text only) when `rel add` meets
`parent`, `blocked-by` or `blocks`, naming the `depends` form and its
direction; `blocks` is refused with the reversed command shown, never
aliased, because it flips the direction (P4: refuse and ask, never guess).
1B is the worst on both axes. 1C is the right shape if the vocabulary
audit and the discoverability cases (prior-alignment S2, S3) later show
agents reaching for `--parent` often; it would then be named `parent` on
the child, single-valued, with `create/edit --parent N`, and display-only
unless the owner wants Jira's blocking condition. Not now: one instance.

## Q2. Closing a task while a task it depends on is open

**Prior.** Blocking is shown, not prevented. GitHub and Linear document
display (an icon, a sidebar flag) and no refusal; Jira's link types
enforce nothing and enforcement is a per-workflow opt-in condition or an
app [G1, L1, J1, J2]. A model therefore expects `set-status DONE` on a
blocked task to succeed, and expects `show` to tell it the task is blocked.

**Mechanical facts.** 0 of 21 terminal `depends` pairs closed before their
target, so 2B would have refused nothing; 2D finds 0 today (options doc
section 3). New here: the "shown" half is absent. `show` prints the title,
status, note, park reason and artifacts and nothing from `task_links`
(`internal/verb/tasks_show.go:57-128`); `strk show 226` omits its
`depends` edge to #476. Only `rel tree` shows relations, and `ready` shows
their effect by omission.

**Distance.** 2A: matches the prior's enforcement, misses its display. 2D
(advisory rule): matches the prior (reported, not prevented). 2B (verb
refusal): a deviation from GitHub and Linear defaults, but a recognisable
one (Jira's condition) and self-teaching if the refusal names the open
target and the two exits (`WONT-DO`, or `rel rm` when the edge is wrong).
2C (trigger): the same deviation, unexplained at the raw-SQL door.

**Recommendation: 2D plus a display change**: `show` (text and `--json`,
key names to be chosen with prior-alignment S2; `gh` uses `blockedBy` and
`blocking`) prints the task's relations, and an open `depends` target reads
as "blocked by #N (STATUS)". The display is the prior's own mechanism and
helps every question here; it is verb-only, no schema version. 2B is not
contradicted by the prior, only not required by it: P2 (mechanical guards)
favours it, P1 (0 measured occurrences) does not, and that weighing is the
owner's. If 2B is taken, its refusal text carries the teaching.

## Q3. A task waiting on a whole story

**Prior.** Blocking runs issue to issue. Waiting on a group means being
blocked by the group's parent issue (in Jira an epic is an issue and can be
a link target; GitHub's blocked-by and parent are both issues). Our story
is not a task, so the prior has no direct counterpart; the existing
workaround (a task that stands for the story's commit, used for #352,
`docs/research/2026-09-27-three-architectural-risks.md:110-113`) is the
prior's shape.

**Mechanical facts (restated).** Three story-wait facts in 497 tasks: #352
(closed), #473 (park reason "after S5 and S6") and the push gate on #226
and #438 (one ruling). #473's wait is already met (stories S5 and S6 of
plugin-implementation are DONE) and nothing shows it. Of 17 parked
non-terminal tasks, none has an outgoing `depends` edge, so 3B fires on 0
today. The contract already says ordering is a `depends` edge and never
prose (`PROMPT.md:273-276`); the `park` help says nothing about it.

**Distance.** 3A uses the prior's own edge. 3C (story-targeted `depends`)
invents a target kind no tracker of the three has. 3B is neutral.

**Recommendation: 3A** (one sentence in the `park` help and the contract:
a park reason that waits on a task is a `depends` edge). 3C and 3D not
taken. 3B not earned at 0 findings; if a guard is wanted, Q2's display is
the prior-aligned one. #473's met wait is a bookkeeping item, outside this
document.

## Q4. Relations at creation

**Prior.** `gh issue create --blocked-by N --blocking N --parent N` and
`gh issue edit --add-blocked-by/--remove-blocked-by/--add-sub-issue`
[G1, G2, G3]; beads takes the edge in the dependency verb with
`--blocked-by` / `--depends-on` aliases [B1]. A `#N` in text is, in GitHub,
a cross-reference (a timeline mention), not a dependency.

**Mechanical facts.** 24 of 79 existing links are not cited in either
endpoint's text, so they came from knowledge at the time, not prose; 579 of
649 cited pairs carry no link (options doc section 5).

**Distance.** 4A is the prior's form; only the flag word differs. 4B (a
hint on ordering phrases with `#N`) has no prior but is harmless as a hint.
4C/4D contradict the prior's reading of `#N` as a mention, which the 579
of 649 figure confirms.

**Recommendation: 4A**, `create --depends N` and `--relates N`,
repeatable, the flag words equal to the `rel` types so one vocabulary
serves both doors. Whether `--blocked-by` is also accepted (an alias in the
same direction, the precedent being `criteria add --text/--criterion`,
`docs/research/2026-09-03-cli-conventions-audit.md:96`) belongs to the
vocabulary audit, which decides aliases across all verbs at once. A
`--parent` flag only with 1C. 4B optional.

## Conflicts with earlier rulings, and how they are weighed

- **No over-engineering** (`docs/research/2026-10-07-round-461-owner-items-rulings.md:16-18`):
  prior alignment would favour a `parent` relation (1C) and a refusal
  (2B), but there is one umbrella and zero early closes. Weighed by cost:
  the prior is honoured where it is cheap and verb-only (help words,
  refusal hints, `show` printing relations, `create` flags) and not where
  it needs a schema type for one instance. The prior lens does not prove a
  risk real; prior-alignment S1/S3 are the instrument that would, and the
  `--parent` question is handed to them as a case.
- **Mechanical guards over instructions** (P2): favours 2B; the prior
  favours display. Both are compatible: display now, the guard on the
  owner's word.
- **Refuse and ask, never guess** (P4): forbids aliasing `blocks` (reverse
  direction); permits a hint.
- No relation word was ever ruled a deliberate deviation, so `depends`
  versus "blocked by" is open for S2 to classify.

## Overlap with prior-alignment (not written there)

- S2 (vocabulary audit): `depends`/"blocked by", `relates`/"related",
  parent/sub-task, `park`/"blocked" state, the `show --json` relation keys
  and the `--blocked-by` alias are rows of its distance table.
- S3 (discoverability cases): "record that #A waits on #B", "group these
  tasks under #U", "close #A while #B is open" are cases whose result
  decides 1C and 2B on evidence.
- S4 (just-in-time): the `rel add` refusal hints and the `park` help
  sentence are its kind of change; #279 (in that epic) already names
  "accept or hint what agents guess"
  (`docs/research/2026-10-08-279-contract-delivery-after-the-plugin.md:97-101`).

## What was not checked

- Whether GitHub and Linear refuse closing a blocked issue: their docs
  [G1, L1] are silent; "not enforced" is training knowledge, not tested.
- Linear's issue-relations page returned 404 to the fetch; its content is
  from the search index and third-party API wrappers [L1, L3].
- Jira's create-screen link field and Linear's creation-time relations
  were not verified.
- Word frequency is a proxy from documentation wording, not a corpus
  count; no agent was given these situations (that is prior-alignment S1/S3).
- The mechanical figures are restated from the options doc and its
  validations (dump b4b8d63c62a2 and HEAD b10a5b5), not re-derived here.

## Sources

- [G1] GitHub Docs, Creating issue dependencies: https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/creating-issue-dependencies
- [G2] GitHub Docs, Adding sub-issues: https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/adding-sub-issues
- [G3] GitHub CLI manual, gh issue create: https://cli.github.com/manual/gh_issue_create
- [G4] GitHub changelog, August 2025 (issue dependencies generally available): https://github.blog/changelog/month/08-2025/page/2/
- [L1] Linear Docs, Issue relations: https://linear.app/docs/issue-relations (via search index)
- [L2] Linear Docs, Parent and sub-issues: https://linear.app/docs/parent-and-sub-issues
- [L3] Linear relation API, third-party wrapper descriptions: https://glama.ai/mcp/servers/adelaidasofia/linear-mcp/tools/create_issue_relation ; https://support.fivetran.com/hc/en-us/community/posts/41770023984791-Add-Linear-Issue-Relations-to-Fivetran
- [L4] Linear changelog 2024-09-06, auto-close parent and sub-issues: https://linear.app/changelog/2024-09-06-auto-close-parent-and-sub-issues
- [J1] Atlassian, Jira REST API, issue link types: https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issue-link-types/
- [J2] Atlassian KB, Preventing issues from being closed while their sub-tasks are still open: https://confluence.atlassian.com/jirakb/preventing-issues-from-being-closed-while-their-sub-task-are-still-open-724928276.html
- [J3] Atlassian, Epic link replaced with parent: https://support.atlassian.com/jira-software-cloud/docs/upcoming-changes-epic-link-replaced-with-parent
- [B1] beads CLI reference, dep: https://beads.gascity.com/cli-reference/dep.md
