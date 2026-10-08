# Tracker failure modes observed in this repository's own use

Date: 2026-10-08. Working material for the schema-review epic: where the
tracker's data model and verbs let work get lost, go stale, drift between
two homes, or be misread by agents. It records incidents and their
evident causes; it decides nothing and proposes no design. Each class
ends with the questions it puts to the schema review, so the agent who
takes the topic up can go straight to the records and documents named.

Numbers taken from the database are as of dump `5e3568fa31ce` (HEAD
`e550b29`) unless a line says otherwise. Every task, story, document and
commit named below resolves in this repository; "re-checked" means the
record was read with a read verb on 2026-10-08.

## 1. Sources

- **Seven working sessions** between 2026-09-30 and 2026-10-08 in which
  agents worked this tracker (sessions of 2026-09-30, 2026-10-03,
  2026-10-05, 2026-10-05/06, 2026-10-07, 2026-10-08 morning, 2026-10-08
  afternoon). Each was read by a separate researcher against one brief
  (incident classes, evidence, root cause, current state); the
  afternoon session of 2026-10-08 is the one that wrote this document.
  Two further sessions of 2026-10-07/08 were read and held no tracker
  work; they are not used.
- **A ten-researcher survey of open work** run on 2026-10-08, which
  independently found the same stale and untracked records from the
  tracker, the plans, the rulings and the openspec corpus.
- **The binary's journal** for 2026-09-28 to 2026-10-08: usage refusals
  of agent calls (the counts are in
  `docs/research/2026-10-08-279-contract-delivery-after-the-plugin.md`,
  section 2).
- **Measurements on the current tracker** (section 2), and the records
  corrected on 2026-10-08 in commits `44612c5`, `d631f1c`, `3faaef9`,
  `c805cc4`, `e550b29`, whose messages list what was stale.

Related documents an agent should read with this one:
`docs/research/2026-09-05-schema-column-usage.md` (S1's column-usage
evidence), `docs/research/2026-09-27-three-architectural-risks.md`
(risk 8: a park reason goes stale), `docs/research/2026-09-30-three-owner-questions-verified.md`
(#353 ready-frontier policy), `docs/research/2026-10-08-residue-register-pass.md`
(the register outside the tracker),
`docs/research/2026-10-08-279-contract-delivery-after-the-plugin.md`
(guessed syntax).

## 2. The tracker as it stands (as of dump `5e3568fa31ce`)

| Measure | Value |
|---|---|
| Tasks / non-terminal | 479 / 75 |
| Status note length: median, 90th percentile, maximum | 569, 1,374, 15,056 characters (#344) |
| Notes over 2,000 / over 4,000 characters | 30 / 9 |
| Non-terminal tasks that are parked | 22 |
| Non-terminal tasks with no epic / with an epic but no story | 16 / 35 |
| Non-terminal tasks with any relation (`rel tree` non-empty) | 15 of 75 |
| Parked tasks whose reason is a prose trigger ("next change to ...", "when ...") | 8: #249, #463, #465, #469, #470, #471, #477, #478 |
| Prose ordering between two open tasks with no relation edge | 4: #226 "waits on #411", #355 "after #377", #356 "waits for #355", #390 "before #309" |
| DONE tasks whose note still ends in a wait | 3: #345, #445, #461 |

How the measures were taken: every task exported with `strk show N
--json`; relations with `strk rel tree N` for each non-terminal task;
prose ordering by a pattern over notes, park reasons and titles
(`before|after|follows|waits for|waits on|once|depends on|gated on|blocked by`
followed by `#N`), keeping only targets that are non-terminal and not
already related.

## 3. Failure classes

### F1. Waits and triggers written as prose, which nothing evaluates

A wait is written into a note, a park reason or a title. When its
condition is met, nothing shows it, because a parked task leaves the
ready frontier and prose is read only when someone opens the record.

Incidents:

- **#355 and #377** (telemetry S10) were parked "Waits for story S9 ...
  then days of records". S9 and #375 closed on 2026-09-28; the condition
  held for ten days before anyone looked (the 2026-10-08 survey).
  Meanwhile the telemetry epic, which the owner ranked first on
  2026-09-03, showed no ready work. Re-checked: the reasons were
  rewritten on 2026-10-08 (`strk log 355`, `strk log 377`); both stay
  parked.
- **#392** says "correct the sentence in the next amendment that touches
  section 7". By the 2026-10-08 survey's count seven later amendments
  changed section 7 (two methods gave overlapping but different commit
  lists), and the sentence is still in `docs/v0-spec.md` section 7.
  Two survey researchers disagreed on whether the trigger had fired; the
  main loop needed a hand-written git loop over hunk headers to settle it.
- **#279** waited on "the next critic-ledger plugin release (#277)" in its
  note and in its proposal's Status
  (`openspec/changes/the-hook-prints-the-contract-sections/proposal.md:332-333`).
  #277 closed; for about four weeks no one noticed (history in
  `docs/research/2026-10-08-279-contract-delivery-after-the-plugin.md`,
  section 1). A `depends` edge keeps a task off the ready frontier until
  the other is finished (`strk help rel add`), so #279 would have
  re-entered `ready` when #277 closed.
- **#463, #465, #469, #470, #471** (round #461's deferrals, 2026-10-07)
  carry triggers such as "the next change to the generated pre-commit"
  and "the next change to plugin/scripts/pre-tool-use.sh". For #469-#471
  the park reason is only a pointer, "deferred with a trigger:
  docs/research/2026-10-07-round-461-owner-items-rulings.md"; the trigger
  is two documents away. Nothing connects a commit touching those paths
  to these tasks. #477 and #478 (filed 2026-10-08) repeat the pattern.
- **#257** holds owner rows that fire "after the first push" (an event
  the owner controls); nothing watches the event.
- **#385** (the plugin cutover) was to land "after the live verifications
  of #257 pass". #385 went DONE on 2026-10-03 with #257 OPEN; `strk rel
  tree 385` is empty. Whether the condition held is recorded only in a
  later note on #257 (2026-10-08).
- **Dates as waits:** "#355 not before 2026-10-04" lived in a note and a
  private plan; an owner's "continue after 04:15" was enforced by a
  harness timer (session of 2026-10-05).

Root cause: the `parked` column is free text, and relations exist only as
whole-task `depends` / `relates` / `supersedes` between two tasks. A
condition on an event (a commit touching a path, a push, a date, a
story's state) or on part of a task has no representation. The `depends`
verb exists and was rarely used: 15 of 75 open tasks have any relation,
and four prose orderings between open tasks have no edge (section 2).

Already filed: **#312** (relations live only in prose; schema-review S4)
is the closest home. The 2026-09-27 risk 8 ("a park reason goes stale")
named the park half.

Questions for the review: which waits are worth a typed form (task,
story, path-touched, date, external event) and which stay prose; whether
a parked task with a typed condition should resurface by itself in
`ready` or `prime`; whether `rel add` should be prompted when a note
says "after #N".

### F2. Obligations that are not units of work have no home

The tracker knows tasks, stories and epics. Gates, milestones, ordering
between stories or epics, and questions waiting for a review round are
none of those, so they were written into the nearest note.

Incidents:

- **The pre-publication gates.** The security self-audit, the sweeping
  FULL critic round and the owner's spec review existed only as
  sentences in the notes of #226 and #438, and in #139 (a DONE task
  holding "the owner's live review is deferred to pre-push"). Eight
  researchers of the 2026-10-08 survey found independently that `strk
  ready` could never show them. The owner asked whether the sweep had
  been done, and then commissioned the survey. They became #473 and #474
  on 2026-10-08. Ten applied proposals promise to name the sweep's
  outcome document (`grep -l 'replaced by the sweep'
  openspec/changes/*/proposal.md` prints 10); the count grew from 4 to 10
  while the list lived in a grep.
- **Story-to-story ordering made a cycle.** Until 2026-10-08 story S6's
  title said "may run beside S5 once S4 closes" (rewritten that day). S4 closes only after #438's first CI
  run, which needs a push; on 2026-10-08 the owner ruled that the push
  waits for S5 and S6. With "one IN-PROGRESS story per epic" (`strk help
  story start`), S5 cannot start until S4 leaves IN-PROGRESS. The chain
  "S5 and S6 -> sweep -> self-audit -> push -> #438 first CI run -> S4
  done -> adoption -> tag" exists only in the notes of #226, #438 and
  #257.
- **Epic-to-epic priority.** "Telemetry before plugin" (owner,
  `docs/research/2026-09-03-telemetry-two-tiers-and-rulings.md:34`)
  lives in two epic-goal sentences. Plugin S1-S4 ran while telemetry S10
  waited; survey researchers read this both as honoured and as drifted.
- **Release milestones.** "Lands before the first tagged release" (#419),
  "release blocker for #226" (#412), "before the plugin is offered"
  (#420): `strk rel tree 412` and `419` print nothing; #226 depends only
  on #474, #475, #476 (filed 2026-10-08).
- **Questions for a review round.** Under the owner's rule that named
  risks become questions of the next scheduled round, the questions for
  round #461 were appended to the notes of #421, #446, #412, #420 and
  #419 and harvested by a regular expression over those notes before the
  round. They became #462-#472 only afterwards.
- **Owner questions.** #423 was moved to IN-REVIEW to mean "waits for the
  owner's answer" when no review existed (tasks have no blocked state).
  The proposal-size ceiling question was restated to the owner three
  times in one session with no record until it was ruled
  (`docs/research/2026-10-07-round-461-owner-items-rulings.md`, Q14).

Root cause: no entity or relation for a gate, a milestone (push, tag), a
review round's question list, or an ordering whose endpoint is a story or
an epic.

Questions for the review: is a gate a task with a kind, or a separate
object; can a relation point at a story; is "waits for the owner" a task
status, a relation to an owner-question record, or a story worklog row
as it is today.

### F3. One note per task: replaced, overgrown, read from the wrong end

A task has one free-text status note. `set-status` replaces it, and DONE
and WONT-DO require one (`status NOT IN ('DONE','WONT-DO') OR
status_note <> ''`). `edit --append-note` appends, but `set-status` has
no append form.

Incidents:

- **Notes lost by replacement.** On #423 (2026-10-05), `set-status
  IN-REVIEW --note` wiped the evidence pointer and the owner's ruling of
  2026-10-03; the note now starts "2026-10-05, to the owner:". On #388,
  #353 and #354 (2026-09-30), one closing call replaced the question,
  options and measured evidence. In both cases only 40-rune clips remain
  in `strk log`, and the full text only in the git history of
  `.selftracked/dump.sql`. This is the open defect **#335**.
- **The ritual that avoids the loss.** Agents read the note with `show
  --json`, concatenate the old note and the new text, call `set-status`,
  re-read and compare lengths. Observed six times in the session of
  2026-10-08 morning, seven times in that of 2026-10-03, and for seven
  closures in that of 2026-10-07. Each call carries a literal of 400 to
  5,000 characters; one quoting error would destroy a ruling. A
  hand-retyped note was saved only because the status in the same call
  was illegal (#320, IN-PROGRESS on a task).
- **Overgrowth.** #344 holds 15,056 characters: it served as the
  hand-over for 59 uncommitted files, with four open questions for a
  later round and a "do not run make gates" hazard. #257 holds 5,492,
  #406 5,357, #408 5,116, #226 4,639. Agents read them with `head -c
  3000` or `note[:1500]`; since rulings are appended at the end, a
  head-truncated read hides the newest ruling.
- **The head is the oldest, often superseded, text.** Early in #408's
  note stands "Drafted as one full proposal after #381 lands", and 1.5 KB
  later "ORDER REVERSED". #461 (DONE) ends "Waiting on the owner: the three reserved
  items ... and tasks #462-#467", all ruled the same day. #462, #466 and
  #467 (DONE) open "Question for the owner ... nothing is applied before
  the owner's word". #385 holds both an inferred claim ("a bare
  /selftracked runs nothing") and the verifier's correction.

Root cause: one field serves as question, working log, hand-over,
ruling, evidence and closing verdict; there is no entry structure, no
"current" marker, no way to retract a segment, and the status verb owns
the field.

Questions for the review: dated note entries instead of one field; an
append mode for `set-status`, or a refusal to replace a non-empty note
without a flag; where a hand-over or a working state belongs.

### F4. One fact in two places, kept by hand, drifting

Incidents:

- **Story ids in task titles.** Fourteen open tasks of S5 and S6 were
  titled "S4 ..." until 2026-10-08 (the 14 retitled that day; the survey
  had counted 20 titles). #388 is titled "S3 PO:" and has no
  story. #463 and #465 say "S4 fork" (correct today). Survey researchers
  rated the same 20 titles "ok" and "contradiction".
- **Task lists in story titles.** S4's title lists eight tasks and none of
  #461-#472, which carry story S4 or relate to it. S10 of process-review
  listed #276 (WONT-DO), #280 and #281 (DONE) until 2026-10-08. S6's
  title said "#417 waits on #423" with #423 DONE (rewritten 2026-10-08). A session took S4's
  task list from the title because `list` has no story filter.
- **State and options in titles.** #388's title keeps the recommendation
  that lost ("recommended work"). #406's title keeps "minimum" and "a
  bin/strk wrapper", both overturned by rulings in its own note. #383 and
  #381 keep a design and a revision number that changed. The titles of
  #469 and #471 carry "- deferred".
- **Counts and line ranges typed into notes.** #226 said "4" proposals
  ride the sweep (10 by 2026-10-08). #390's title says "lines 15-1850"
  (the history now ends near 2028). #351 says "379 lines" (387). #353
  cited `docs/v0-spec.md:3073` (moved to 3108).
- **Proposal Status headers.** 37 proposals say proposed, accepted or
  "owner ratification pending" though applied; the truth is in a
  trailing "Application addendum" (survey of 2026-10-08; also the case
  list on #309). The spec's own status line still reads "DRAFT, revision
  3.191 - for owner review" (`docs/v0-spec.md:13`) after the owner
  replaced that review with the sweep (#139, #226, 2026-10-08).

Root cause: attributes that the database holds (story, status) or could
derive (counts, membership) are also written into free text, and no
check compares the two.

Already filed: #393 (labels spelled in two places), #310 (one clause in
several homes; accepted residual risk), #309 (citation gate), #390 (the
spec's history placement).

Questions for the review: should titles be refused or warned when they
carry a story id or a status word; can story text reference its tasks
by query instead of by enumeration; should proposal status be a tracker
field.

### F5. Two views of a story's state that disagree

A story's state has three homes: its status, its worklog rows (which
`epic show` prints) and the event trail (which `strk log` prints).

Incident: process-review S9's worklog ends with row 23,
"BLOCKED-ON-OWNER: Waits for the owner's ratification ...". The owner
ratified on 2026-09-26, and the resolution was recorded: `story unblock`
writes it into the event (`strk log epic:process-review/S9`, event 1820:
"Owner ratified openspec/changes/citations-and-proposal-sizes-are-gated
on 2026-09-26 as drafted ..."). The status is READY. But `epic show`
prints the worklog, whose last row says the story waits for the owner.
Ten survey researchers and the main loop all read it as "still waiting";
on 2026-10-08 the main loop appended correction rows 28-30, which repeat
what event 1820 already held. S10 is the same (rows 25 and 27); row 30 then corrected row 29's
  own mistake about S10's tasks.

Related: `strk show epic:SLUG/SID` prints only the story's title line, so
a story's notes, criteria and dod are invisible from the reference
(survey of 2026-10-08). Story S2 of schema-review stood IN-PROGRESS for
24 days with an empty dod while its remaining work lived in #344's note
(session of 2026-09-30).

Root cause: the unblock writes no worklog row, and the view agents read
first omits the event trail.

Questions for the review: should `story unblock` write a worklog row;
should `epic show` print the latest event of a blocked-then-unblocked
story; should `show epic:SLUG/SID` print the story's full record.

### F6. Rulings are prose, without authority, link or supersession

Incidents:

- **Delegated rulings look like the owner's.** The exits of #462-#467 and
  the deferrals #463, #465, #469-#471 say "ruled by the session on the
  owner's delegation" inside the note, in the slot `set-status` documents
  as "the owner verdict on IN-REVIEW exits". #464 went WONT-DO by a
  researcher chain. On 2026-09-30 #388, #353 and #354 recorded "Owner's
  word ... decide by the main session's recommendation" with an option
  the owner had not seen (2 of 3 differed from what was presented); the
  recommendations themselves were in no record.
- **"By meaning: accepted as recommended."** The notes of #419, #420
  and #424 record a 2026-10-03 ruling only as that phrase (#423 held it
  too, until its note was replaced; see F3); the
  content is whatever the research document recommended.
- **Silent supersession.** The owner's 2026-09-06 ruling "drop session
  links from future commits" (a private note) was withdrawn on 2026-09-09
  (`docs/research/2026-09-09-r1-queue-rulings.md:46-48`) without citing
  it; on 2026-10-08 a survey researcher reported the earlier ruling as
  still in force and the main loop repeated that to the owner.
- **A ruling's grounds disproved and not revisited.** #388's ruling chose
  the skill name `selftracked` because "a skill name also claims the bare
  command"; the live check of 2026-10-03 (#257, finding F2) found that no
  bare `/selftracked` exists. #388's note is unchanged.
- **Successive rulings in one blob.** #226 holds "Sequence: pre-publication
  audit -> push -> adoption -> tag" (2026-08-31) and "Sequence now: S5 and
  S6 -> sweep -> ..." (2026-10-08); its title says "after the
  pre-publication audit and the push". An agent attributed the newer
  order to the older date when presenting it to the owner.

Root cause: a ruling is a sentence in a note or a document; it has no
author field, no link to what it supersedes, and no link from later
evidence that contradicts its grounds.

Questions for the review: is an owner ruling a record (author, date,
subject, supersedes) or a link role on a task; how a delegated ruling is
marked; whether a contradicting finding can point back at a ruling.

### F7. Risks, residue and follow-ups outside the tracker

Incidents:

- **Risk dispositions "left" or "tracked" with no id.** The survey of the
  2026-09-27 to 2026-10-07 risk-validation documents found eight with no
  record, among them: no rule for recording a later change to an applied
  proposal and an unbounded read pool
  (`docs/research/2026-10-03-three-risks-after-451-validated.md`, risks 2
  and 3), the "recompute the digest" refusal text
  (`docs/research/2026-10-03-three-risks-sixth-set-validated.md`, risk 2)
  and the mutation-check script left "for the owner's word". One document
  says "Not fixed; tracked" and later "No code, spec or tracker change".
  Three risks of 2026-10-07 had no record until #477 and #478.
- **The residue register.** The critic-ledger register holds accepted
  risks with review-by dates outside the tracker; one row was eight days
  past its date and 26 more reached theirs by 2026-10-16 without any
  tracker record (`docs/research/2026-10-08-residue-register-pass.md`).
  Accepted security residues of round #461 exist in the round's ledger,
  the register and a rulings document, with tasks only as prose bridges.
- **Follow-ups promised in notes.** #421's note lists test-design and
  reference rows "not done here"; #408's note claimed to carry a verdict
  item no clause carried (caught only by a verifier); a session's three
  named risks crossed a hand-over as prose and two of their premises
  turned out wrong.

Root cause: the tracker has no record for a risk, a trigger or a
review-by date; "named, not started" leaves the risk in a document.

Already filed: #310 and #311 are risks recorded as parked tasks; #477 and
#478 are triggered risks recorded the same way.

Questions for the review: is a parked task with a typed trigger enough
for a risk; should review-by dates of the register be visible in
`prime`; is "tracked" in a document allowed without a record id.

### F8. Scope absorbed or partly met, with no cross-record

Incidents: #319's verdict was written into #383's note and #319 stayed
OPEN for a day citing deleted lines; #416's README fix landed with no
note; #424 "may only need closing" for days with nobody confirming; #388
"blocks #382's skill directories only" (a gate on part of a task); #257
was met "in substance for the local part" before the cutover, recorded
only five days later.

Root cause: a relation is whole-task, and nothing links a record whose
scope another task absorbed.

Questions for the review: whether `supersedes` or a partial relation
covers absorption; whether closing a task should name tasks whose scope
it absorbed.

### F9. Vocabulary and verb affordances that agents guess wrong

From the journal (2026-10-03 to 2026-10-08, 20 usage refusals of agent
calls, details in
`docs/research/2026-10-08-279-contract-delivery-after-the-plugin.md`) and
the sessions:

- **Story statuses passed to task filters or verbs:** `list --status`
  with READY, PLANNED, IN-PROGRESS, BLOCKED, PARKED (6 refusals in the
  journal); `set-status N IN-PROGRESS` on a task (sessions of 2026-10-03
  and 2026-10-05).
- **Missing filter:** `list --story` (5 refusals in the journal, and in
  the sessions of 2026-10-03 and 2026-10-05); a story-completeness check
  by grep missed #257, which gates S3 but has no story field.
- **Missing or guessed forms:** `story show`, `epic ls`, `show task 388`,
  `show S4` (bare story id); JSON keys guessed as `id`, `task`,
  `status_note` (the key is `ref`, and there is no `id`); `epic show
  --json` shape guessed.
- **No text search:** every researcher of the 2026-10-08 survey and the
  main loop ran `strk list | grep -i`; the claim "no task exists for the
  audit" rested on that grep.
- **Hidden state:** #249 is NEEDS-TRIAGE and parked, so `prime` prints
  "triage: 0".

Already filed: #279 (deliver the syntax and status vocabulary; options
re-ruled after #355), #389 (ready and prime show the epic status of ready
work).

Questions for the review: a `--story` filter, a `story show`, one status
vocabulary or a refusal hint naming the entity a status belongs to,
`ref` and a numeric id in JSON.

### F10. Wrong facts reported because the records cannot be queried

Incidents: a survey researcher wrote that S4 was "closed by round #461"
(the round closed; the story is IN-PROGRESS); researchers counted 20
stale titles where 14 were open ones; a researcher read the 2026-09-09
ruling as silent on session links when it names them; the main loop
attributed #348-#350 to process-review S10 in a story title on
2026-10-08 and corrected it the same hour, because no record said which
tasks belong to S10; the main loop repeated to the owner a memory claim
("the audit skill debt is open") that had been fixed a month earlier;
counts in briefs written from memory (45 paths where `git status` showed
63).

Related cost: tracker writes were deferred for hours during a long
`make gates` run because the build rebuilds the binary the verbs run
(session of 2026-10-05), so the tracker lagged the repository, and the
hand-over for that time lived in a private plan.

Root cause: membership, ordering and authority live in prose, so an
agent answers from its reading, and a wrong reading has nothing to fail
against.

## 4. Open tasks that already own part of this

| Task | What it owns | Classes |
|---|---|---|
| #312 (schema-review S4) | a schema home for task relations: umbrella/part, dependency, status coupling | F1, F2, F8 |
| #335 | a replaced note is lost | F3 |
| #389 | ready and prime show the epic status of ready work | F9 |
| #393 | labels spelled in two places | F4 |
| #309, #390 | citation and size gate; the spec's history placement | F4 |
| #310, #311 | accepted residual risks recorded as parked tasks | F4, F7 |
| #279 | deliver verb syntax and status vocabulary to agents | F9 |
| #396, #405, #463 | riders of the next schema version | (schema bump) |
| #460 | artifact classes for agentic development (research) | F2, F7 |

## 5. Not verified

- The incidents taken from sessions were read by researchers from the
  session records; the main loop re-checked against the tracker the
  records named in sections 2 and 3 (#423, #461, #344, #257, #408, #406,
  #226, #438, the S6 title, the relation trees of #385, #383, #412, #413,
  #417, #419, the help of `list` and `story`, event 1820), not every
  incident's transcript line.
- Counts per session of the note read-modify-write ritual are the
  researchers' counts.
- Whether #396 already lists the DDL comment one session named as a new
  risk.
- No session before 2026-09-30 was read.
