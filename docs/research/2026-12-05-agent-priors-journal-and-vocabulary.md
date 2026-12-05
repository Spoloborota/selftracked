# Where the agent's priors meet the interface: journal and vocabulary

Date: 2026-12-05. Tasks #518 and #297, story S2 of `prior-alignment`. Two
measurements, each made by its own researcher, read and re-checked by the
session. The owner ordered them on 2026-12-05: interface parts that match what
the driving model already knows make work faster and errors fewer. This
document measures and recommends. Renames, new aliases and new flags are the
owner's decisions.

## Data

- **The journal.** 7,042 agent records from 2026-09-07 to 2026-12-05, of which
  328 are refusals. 96 refusals are development traffic and are left out: test
  loops, calls with no matching agent command, and help sweeps. That leaves
  232 refusals in 43 sessions. Counts before 2026-10-09 are lower bounds,
  because records were lost while the checkout synced (#486).
- **Session transcripts.** Each refused call is paired with the agent's next
  tracker call in the same session, and reads that go around the verbs are
  counted. These counts mix in test and audit reads.
- **Official documentation** of GitHub Issues and the `gh` CLI, Jira Cloud and
  Linear, for the vocabulary table. The Linear pages on relations and workflow
  states could not be fetched, so Linear claims on those topics are
  unverified.

## Guesses, ranked

| Class | What the agent typed | Refusals / sessions | After 2026-10-12 | Prior it reflects |
|---|---|---|---|---|
| 1 | a story or task named the wrong way: `show S4`, `show slug/S4`, `show task:12` | 43 / 15 | 1 | a short key resolves alone (Jira key, `#N`) |
| 2 | a story or foreign status in `list --status`: IN-PROGRESS, BLOCKED, PARKED, READY, TODO | 24 / 11 | 6 | Jira "In Progress", "To Do"; `gh --state` |
| 3 | `list --story` | 15 / 9 | 0 | cured by #503 |
| 4 | `log` with a selector flag or no reference | 19 / 7 | 1 | `git log -n` |
| 5 | `story show`, `story list` | 11 / 9 | 2 | noun-verb `gh issue view` |
| 6 | a story verb given one `epic:SLUG/SID` token where it takes `SLUG SID` | 12 / 4 | 2 | one reference form everywhere |
| 7 | `set-status N IN-PROGRESS` | 6 / 6 | 0 | "In Progress" is a task status elsewhere |
| 8 | `task …`, `show task N`, `list tasks` | 16 / 7 | 0 | noun-verb CLIs |
| 9 | `set-status N DONE` without `--note` | 5 / 4 | 0 | `gh issue close` needs no comment |

Classes 10 to 14 are isolated cases in 1 to 3 sessions each, with none after
2026-10-12.

**Cost.** In 190 of the 222 refusals that are followed by a tracker call, that
next call is not refused. An agent needs 1.0 to 1.6 calls to recover. Only 14
refusals in 4 sessions fall after 2026-10-12. A wrong guess therefore costs
one call, and fewer calls go wrong than before. The session that wrote this
document made a class 6 guess itself.

**What the refusals say.** Some refusals name the right form: an invalid
reference names `epic:SLUG/SID`, and `--story` without `--epic` asks for the
epic. Others list the legal values but not the way to what the agent wanted:
the `--status` refusal, and `unknown story subverb "show"`. Some name nothing
useful: `unknown verb "task"` and `list --all`.

## Work around the verbs

These counts come from transcripts and mix in test and audit reads.

- **One field of one task.** `show N --json` piped into a script 234 times in
  35 sessions, reading `note`, `status`, `title` or `parked`. `show N | head`
  another 236 times. `show` has no field or summary form.
- **Text search.** `list | grep` 63 times in 22 sessions, and a word search
  over the dump 199 times in 39. `list` has no text filter.
- **Rows that only `epic show` prints.** Criteria, worklog rows and stories
  are read from the dump, between 34 and 43 times each.

## Vocabulary against the common trackers

- **Task statuses.** The largest gap. A task has no in-progress, blocked or
  parked status: here work in progress is a story's, and parking is a flag.
  Jira and GitHub Projects make "In Progress" a task status, and GitHub derives
  "blocked" from dependencies. These are the values agents pass in class 2 and
  class 7.
- **`depends`.** The common words are "blocked by" and "blocks". `blocks`
  points the other way, so a direction trap goes with the name. No refusal in
  the journal comes from it.
- **No parent and sub-task relation.** GitHub, Jira and Linear all have one.
  The journal shows no attempt to use one.
- **`--label` and `--labels`.** Here they create or list LABEL marker rows;
  in `gh` they tag or filter issues. `link` and `worklog` carry other meanings
  in Jira.
- **Same or close:** OPEN, DONE, DUPLICATE, WONT-DO (GitHub's "not planned",
  Jira's "Won't do"), `relates`, `create`, `list`, `edit`, `reopen`, `--title`.

Renaming a status or a relation type means changing a stored value under a
CHECK constraint. That is a schema bump and a data migration in every adopted
tracker. Renaming a verb or a flag touches only the help, the code, the tests
and the specification, but it is still a shipped name.

## Recommendation

1. **Rename nothing.** The divergent names cost one call at most, they fail
   rarely now, and the statuses could only move through a migration.
2. **Make the four live refusals name the right command** (classes 1, 2, 5
   and 7). Examples: "IN-PROGRESS is a story status: stories are listed by
   `strk epic show SLUG`; ready tasks by `strk ready`". For `story show`:
   "a story is shown by `strk show epic:SLUG/SID`". This is message text only.
3. **Let the story verbs accept the form `show` prints** (class 6):
   `story start epic:SLUG/S2` as well as `story start SLUG S2`. This widens a
   shipped verb's input, so the owner decides.
4. **Fix the contract text.** It tells the agent to begin with `prime`
   (`plugin/skills/selftracked/SKILL.md` step 1, PROMPT.md "Start every
   session with `prime`"), while the session-start hook has already printed
   prime's state. Agents re-ran prime in 16 of 35 measured sessions (#485). One
   sentence should say the hook's output is prime's, to re-run only after a
   write or in a subagent.
5. **Left:** classes 3, 4, 8, 9 and 10 to 14, cured already or with no
   refusal since 2026-10-12. Text search, counts and a field form of `show`
   are the largest workarounds. They are new flags and go to the owner as a
   separate question.

## Not verified

- Whether every excluded refusal was really development traffic, and whether
  every next call was the intended correction. Only "the next call was not
  refused" was measured.
- The Linear claims on relations and statuses.
- The workaround counts include test and audit reads.

## The one-time rename variant

The owner asked on 2026-12-05, by meaning, whether everything should be
renamed once, now, while no adopter exists, to the names the model knows best.
One researcher designed the variant and a second attacked it.

- **Stored values.** These are the statuses and the relation kinds. Every
  candidate drew 0 to 3 refusals in the journal: TRIAGE 2, TODO 2, PARKED 3.
  depends, DISSOLVED, IN-REVIEW, WONT-DO and supersedes drew none. The attack
  also measured silent non-use:
  - Before 2026-10-10, 37 tasks wait on another task in prose, and only 7 of
    them carry a `depends` edge.
  - In the same period there were 26 successful `depends` calls under today's
    name, and no `rel` refusal at all.
  - After the relation conventions landed on 2026-10-10, such prose appears
    on 1 task of 27.

  Non-use is therefore real but not explained by the name, and the contract
  already says `depends` reads as "blocked by" (PROMPT.md). Renaming stored
  values cures no measured class.
- **Its cost.** A schema version 5 with a data transform, the open points of
  #512 weighed at that bump, about 400 hand edits in 25 to 40 files, and about
  360 regenerated test lines to review. DISSOLVED to CANCELED would also leave
  the `dissolve` verbs out of step. A prototype of the transform rewrote 36
  values in a copy of this tracker, with the integrity check clean.
- **Input forms.** These cure measured classes with nothing stored changed:
  - story verbs accept `epic:SLUG/SID` (class 6);
  - `story show` works (class 5);
  - `list --status PARKED` means `--parked`;
  - the refusals of IN-PROGRESS, READY and PLANNED name `epic show` or `ready`
    (classes 2 and 7).

  A derived `--status BLOCKED` would match only 3 tasks today. What agents
  mostly write is a wait on the owner, not on a task: 31 of 66 park reasons,
  and 26 worklog rows BLOCKED-ON-OWNER. That filter would not reach it.

Recommendation: the input-form package and the refusal texts now, with no
stored rename. If the owner still wants the stored renames, the candidates
are NEEDS-TRIAGE to TRIAGE, DISSOLVED to CANCELED, and depends to blocked-by.
Not verified: whether models raise their use of a relation under a familiar
name, which would need a model experiment.
