---
name: autonomous-run
description: Autonomous backlog run - the owner says "work through everything that does not need me"; the session works every tracker item it can carry to done or up to a researched owner question, sends questions in batches while it keeps working, and applies the owner's answers as they arrive. Use only on the owner's explicit request (/autonomous-run, /loop /autonomous-run, or the request in any wording) or when a launch prompt names this skill; never self-invoked.
---

# Autonomous run

The owner is reachable but not watching. The session drives the backlog
itself: it takes every item whose next act needs no owner, carries
each item it can to done, and carries the rest up to a researched
question. It sends those questions in batches and keeps working while
they are read. The agent contract (`plugin/skills/selftracked/references/PROMPT.md`),
`.claude/CLAUDE.md` and the owner's user-level CLAUDE.md stay in force:
the main loop does the work, every change is checked before and read
back after, and nothing is pushed. This skill fixes only what to pick,
how to run in parallel without breaking the tree, how to verify, how to
ask, and when to stop.

## 1. Where the run's state lives

Nothing of the run lives only in the context. A compaction or a network
failure must lose nothing.

- **The tracker is the queue and the question list.** Workable items are
  `strk ready` plus the IN-PROGRESS stories' tasks. A question to the
  owner is a task in `IN-REVIEW`, and its note carries the question in
  one line. A story that cannot move without the answer is
  `story block`ed, naming that task. Answers leave `IN-REVIEW` through
  `--note` with the owner's verdict.
- **The run log** is a dated `<YYYY-MM-DD>-autonomous-run.md` in the
  private folder `.claude/CLAUDE.md` names for private material, beside
  the other working plans there. It is written in English. It holds only what the tracker cannot hold:
  - the mandate, quoted verbatim with its time;
  - the pre-answers in force (section 2);
  - each batch sent: its number, time and task ids;
  - each answer received, quoted, with "recorded in the tracker: yes/no";
  - one **in-flight line**: the item, its exact sub-step, the files it
    has touched, and the gates record;
  - the decisions the session took itself, each with its evidence and
    how to revert it.
  The log is rewritten at every item boundary and before every wait
  longer than a minute. It is the pre-compact sweep's target for this
  run.
- **Evidence** goes to the homes the project already has: the dated
  `docs/research/<date>-<id>-verifier-review-outcome.md`, options
  documents under `docs/research/`, and the commits.
- **The gates record** is kept by `run.sh` under `$TMPDIR`
  (section 7).

## 2. Launch

1. `strk prime`. A diverged dump stops the run (contract, "Reconciling
   dump divergence").
2. `git status --porcelain` lists every dirty path. A path the run did
   not make is left alone: the run works only on files disjoint from
   it and names it in the first report.
3. Freeze check. If the project memory records a self-audit freeze
   still in force, there are no commits and no tracker writes; stop.
4. Read the memory index for standing rulings and postponements.
5. Write the run log. Quote the mandate. List the pre-answers in force,
   each quoted from the owner with its date, as the memory index and
   the tracker record them: excluded epics, postponed rounds, parked
   work. Two hold for every run until the owner withdraws them:
   - forks are researched and the best option is taken; a decision
     that truly needs the owner is set aside and the next task taken;
   - verifiers replace the critic round for the run's items (section 5).
6. Arm the watchdog (section 9): the run executes under `/loop` in
   dynamic mode. When it was invoked without `/loop`, the first
   `ScheduleWakeup` is still made if the tool is available; if it is
   not, the run says once that `/loop /autonomous-run` would let it
   resume by itself after a failure.

## 3. Picking work

Classify, never guess. Each pass runs these read verbs: `strk prime`,
`strk ready`, `strk list --status IN-REVIEW`, `strk list --parked`, and
`strk epic show <slug>` for each ACTIVE epic. Each candidate gets one
class, by its **next act**, not by its last one:

| Class | Meaning | Recognised by |
|---|---|---|
| W | can be carried to done | none of the rows below applies |
| Q | can be carried up to an owner question: research, options document, draft proposal | its finish needs a ruling no recorded owner word gives: a value trade-off that survived research; a schema decision; a change to an owner-signed rule whose option no ruling chose; privacy, security or publication |
| O | its next act is the owner's | a "Never" row (section 8); a live interactive check in a second session; an edit in the user-level configuration directory |
| T | its trigger has not fired | parked, with a `--why` whose condition is not met now; a title that names a count of future sessions; a "rides the next schema version" rider |
| X | outside the mandate | the epic is BACKLOG or excluded by name; the task is already `IN-REVIEW` |

- Q is workable. The item is researched and drafted up to the question,
  and stops only there. A run that stops at the first sign of a future
  owner decision leaves work undone.
- Checking whether a T trigger has fired is itself a W item when the
  check is a read (a count, a grep).
- **Order.** First, answers that have arrived. Next, items that unblock
  others. Then W before Q. Then items of an IN-PROGRESS story before
  tasks with no story. A READY story is started (`story start`) when
  its epic has none IN-PROGRESS. A story is never added and a BACKLOG
  epic never activated: that is a scope change.
- The run ends only when a full classification pass yields no W and
  no Q.

## 4. The cycle of one item

All of it runs in the main loop (user-level Prime directive). Subagents
run only for the cases in section 5.

1. Write the run log's in-flight line. Read the task (`strk show`), its
   story, and the rulings it cites. Pre-check the anchors: grep, read,
   list.
2. Forks. Research them first: inline for one or two questions, one
   `ws-fork-researcher` per question for three or more independent
   ones. Each fork is written as a dated options document under
   `docs/research/` with `file:line` evidence.
   - A fork **dissolves** when one option is forced. It is forced by
     code, an accepted ADR or an earlier ruling, or it is best on all
     of: closer to the goal, fewer future owner decisions, cheaper,
     easier to revert. The session takes that option and logs it as
     "decided by the session", with how to revert it.
   - Before the session rules on a fork it did not see dissolve, one
     fresh agent attacks the recommendation and looks for a better
     option (memory "verify recommendations before ruling").
   - "Is the risk real, how often, how bad?" comes before "how to fix"
     (memory "no over-engineering"). WONT-DO and accept-and-document
     are legitimate outcomes.
   - A fork that survives becomes a Q (section 6). Work continues on
     every part of the item that does not depend on it.
3. Spec deviation. A change to `docs/v0-spec.md` goes through
   `openspec/changes/<name>/proposal.md`. Read `openspec/README.md` for
   the size class first. The proposal is applied in this run only if
   an owner ruling already chose its option and the task does not
   reserve ratification to the owner. The Ratification section quotes
   that ruling and lists every decision taken beyond it. If those
   decisions change a rule, the applying commit files an `IN-REVIEW`
   task asking the owner to ratify them (precedent: #496). Otherwise
   the proposal is a Q item.
4. Edit, inline. Only one item's hunks may be in tracked files at a time
   (section 7).
5. Verify (section 5), iterating with fast checks, and adjudicate.
   Then write the outcome document: every tracked or untracked file
   the commit will carry exists before the gates run.
6. Gates: `sh .claude/skills/autonomous-run/run.sh gates`, in the
   background (section 7). Any file edit after it, a fix for a late
   finding included, means a new gates run. Then run the tracker
   verbs; they come before the commit, so the hook folds the dump in,
   and they sit outside the gates fingerprint. A status move that must
   keep the note uses `run.sh note-status`.
7. `run.sh fresh` must exit 0; on STALE, run gates again. Then
   `git status --porcelain`, accounting for every line, and a commit
   staged by exact path. The commit title names the size class when a
   proposal is applied.
8. Update the run log: the item is done, and the next item is chosen
   by section 3.

## 5. Verification and parallel lanes

A verifier replaces the FULL or MEDIUM round of `.claude/critic-lenses.md`
section 0 for the run's items, by the owner's standing word for
autonomous runs, until the owner withdraws it. It is never the actor.
- **Opus `ws-verifier`** for the riskier objects:
  - a full proposal that changes a rule, refusal, threshold or the
    schema;
  - code or scripts on a hook, the shim, the version gate or the
    journal writer;
  - a story or epic close.
- **Sonnet `ws-verifier`** for the rest: light proposals, tests-only
  changes, documents, and research outputs.
- **Code changes get two angles:** the spec text and the code against
  it.
- Each verifier brief gives the task statement and the rulings, the
  diff and files, and the exact gate commands with their expected
  results. It never gives the author's reasoning.
- Re-checks are narrow: they cover only the previous findings plus the
  diff since then, at sonnet or the same tier. After the **third** pass
  that is NOT ACCEPTABLE, the item becomes a Q with the open findings.
- **Adjudication:** the main loop, refute-by-default. Every finding is
  re-derived at its `file:line` before it is fixed or rejected. The
  outcome document records each finding's disposition, the residue and
  the gate line.
- A hand-back that is empty, says "placeholder", or stops at a turn
  limit is re-asked once through SendMessage. If it fails again, it is
  re-run fresh once more. After that the item becomes a Q.

**Parallel lanes**, launched while the main loop works or waits:
- research for the next items' forks;
- verifiers;
- probes on a scratch tracker under `"${TMPDIR%/}/<name>"`, never the
  scratchpad (memory "scratch trackers under TMPDIR");
- drafts the main loop will rewrite.

None of them writes tracked files, except a researcher's own report
under `docs/research/`, which is a new file disjoint from the item.
Every brief opens with its `class:` line and names a literal model.

## 6. Questions to the owner, and answers

- **When.** A Q item becomes a question once its research is done. The
  run does not hold questions until the end. A batch goes out when:
  - a question blocks a chain;
  - three or more are ready;
  - or no W item is left.
  After sending, the run keeps working.
- **How it is recorded first.** For each question:
  `run.sh note-status <id> IN-REVIEW "PO: <question in one line>"`;
  `story block` if its story cannot move; and the batch line in the
  run log.
- **The message** is in the owner's language, in plain words, with every id explained
  in one or two sentences (`.claude/CLAUDE.md`, "Talking to the owner").
  It holds no pointers to research documents; the conclusions are in
  the text.
  - The batch is numbered. Questions are numbered `1, 2, …` and options
    lettered in the message's alphabet, so the owner can answer with a
    number and a letter per question.
  - Each question carries: the question in one sentence; where it came
    from; what is at stake; the options with measured consequences; the
    recommendation and why.
  - The message ends with what the run is doing next.
- **Answers.** An answer can arrive in the middle of an item, or after
  the run stopped. Then:
  1. Quote it into the run log at once. If the watchdog was stopped,
     re-arm it (section 2, step 6).
  2. At the item's boundary, record it in the tracker (`set-status
     … --note "PO: <verdict, by meaning, in English>"`, `story unblock`).
  3. Queue its application ahead of new work.
  Never switch items mid-edit. A ruling given in another language is recorded in
  English by meaning.

## 7. Gates and the shared tree

The working tree, `bin/strk` and the tracker are shared by everything
the run does. `make gates` rebuilds `bin/strk`, which every `strk` call
and every hook uses (memory "strk on PATH is the repo bin").
- **One gates run at a time.** Always run `run.sh gates`, never a bare
  `make gates`; the script holds a lock and refuses a second run with
  exit 5. Start it with `run_in_background` and wait for the
  completion notification; never poll.
- **While gates run, tracked files are not edited.** The script voids a
  run whose tree changed (exit 4). Meanwhile the main loop reads,
  researches, drafts in the scratchpad, briefs agents, and writes the
  owner's questions. Tracker verbs are allowed, because the dump and
  `STATE.md` are outside the fingerprint.
  A new untracked file voids a run the same way, so a researcher whose
  report lands under `docs/research/` mid-run costs a re-run.
- **Only one item's hunks may be in the tree.** A gate verdict covers
  the whole tree, while a commit covers only its paths; two items in
  the tree make the verdict belong to neither. The next item's edits
  are drafted in the scratchpad until the current item's commit lands.
- **A commit only on `run.sh fresh` = 0.** That requires the last run
  to be green on exactly this tree. Fast checks (`go test ./pkg`,
  `scripts/check-citations.py`) are for iterating, not for the commit.
- A schema-version change is validated with `go build` and `go test`
  only, never with the make targets, and it migrates the live tracker
  once, inside its own commit. If its decisions are not the owner's
  already, it is a Q item.

## 8. Never, and stops

**Never in a run.** No pre-answer licenses these:
- `git push`, a tag, a release, or any publication;
- blanket staging (`git add -A`, `.`, `-u`, `commit -a`), or
  `--no-verify`;
- opening a critic-ledger round, including one the owner postponed;
- any write about the epic `prior-alignment`, bookkeeping included;
- activating a BACKLOG epic, or adding a story;
- edits in the user-level configuration directory, a plugin install or refresh, or widening
  the local guard;
- `sqlite3` on `.selftracked/db.sqlite`;
- deleting a file the run did not create;
- editing this skill;
- calling a red result "acceptable".

**An item is set aside as a Q**, and the run goes on, when:
- its next act is on the list above;
- a gate fails twice for one cause the item did not create;
- a verifier is NOT ACCEPTABLE on its third pass;
- the auto-mode classifier refuses an act that is essential to the
  item. Never rephrase to get past it.

**The run stops** when:
- `strk prime` reports divergence;
- the tree holds changes nobody can account for, and they overlap the
  current item;
- the owner says stop;
- a classification pass finds no W and no Q.

## 9. Interruptions

- **Compaction.** The context gate asks for the pre-compact sweep, which
  updates the run log. Afterwards, re-read this file and the run log,
  run `strk prime` and `git status --porcelain`, and compare them with
  the in-flight line. Then continue.
- **The watchdog.** The run paces itself with `ScheduleWakeup`
  (`/loop` dynamic mode), passing the same `/loop` prompt back each
  time. While an item is in flight, the wakeup is a long fallback
  heartbeat (1200-1800 s), since agent and background-command
  notifications are the primary wake signal. On a wake, the run reads
  its state (as on "continue", below) and either resumes the item in
  flight or picks the next one. The watchdog stops itself
  (`ScheduleWakeup` with `stop: true`) exactly when the run stops
  (section 8): a classification pass finds no W and no Q and only the
  owner's answers or acts remain, or the owner says stop. An answer
  from the owner restarts the run by its own turn, and that turn
  re-arms the watchdog as at launch (section 2, step 6) before it
  takes any work. Whether a wakeup
  fires after a turn that died on an API error is not verified; until
  it is, the owner's "continue" remains the fallback.
- **Network failure or a dead turn.** On "continue", or on a
  watchdog wake, do the same re-read. Also run `run.sh last`
  to see whether a gates run finished, its exit code, and its tree.
- **Usage limit.** The harness waits for the reset; then continue.
- **A command longer than ten minutes.** Run it in the background and
  wait for its notification.

## 10. Close-down and the final report

1. Finish the item in hand or set it aside cleanly. Make a bookkeeping
   commit of the dump and `STATE.md`, staged by exact path.
2. In the run log: state `stopped` and why, the exact next act, and who
   must take it.
3. One message to the owner, in the owner's language, in plain words:
   - what landed (commits, one line each, ids explained);
   - the open question batch, repeated whole if some of it is
     unanswered;
   - what waits for the owner's acts (push, live checks), and what
     each one unblocks;
   - **what the run would take next after the owner's answers**, so the owner does
     not have to ask;
   - at most three architectural risks, each with its evidence
     (user-level rule).
