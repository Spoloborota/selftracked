---
name: selftracked
description: The selftracked working loop — prime, refine the backlog, pick and execute a story, close out the session. Invoke at the start of any work session in a repository tracked by selftracked (one that carries .selftracked/).
---

# The selftracked working loop

The full reference — the verb catalog, the divergence procedure, where new
work goes, the closed-epic refusal routes, the durable-doc rules — is this
skill's `references/PROMPT.md`
(`${CLAUDE_PLUGIN_ROOT}/skills/selftracked/references/PROMPT.md`). Read the
section named, not the whole file.

0. **Is this repository tracked, and is `strk` here?** If there is no
   `.selftracked/` directory in the repository root, or `strk --version`
   does not answer, stop and hand over to `/selftracked:init-tracker`: the
   adoption skill creates the tracker and installs the binary at the version
   this plugin pins. Nothing below runs without both.
1. **`prime`.** The session-start hook has already printed `prime`'s state
   into this session; run `strk prime --json` only when you need its
   fields, after a write, or in a subagent, which gets no hook output. If
   it reports `dump_divergence: true`, stop — do not write over a diverged
   tracker. The reference's "Reconciling dump divergence" (§8.4) is the
   full procedure; this step defers to it rather than restating it.
2. **Backlog refinement** when `totals.triage > 0`: triage each
   NEEDS-TRIAGE task to `OPEN`, `IN-REVIEW`, park it, or `WONT-DO`. The
   `triage[]` list is capped (`prime_cap`), so when the queue is larger,
   re-`prime` between passes until `totals.triage` reaches 0.
3. **Pick** by consulting `epics_active[]` first: when it is non-empty, the
   pick is each active epic's `stories.next` — the one story the tracker
   will let you work on. An IN-PROGRESS one is a sprint goal, so finish it
   or choose explicitly, never silently; multiple entries mean the same.
   Only with **no** active epic, or when every active epic reports
   `no-workable-story`, does the pick come from the task queue `ready[]`.
   The two `ready` lists are different things: top-level **`ready[]` is the
   task queue** (OPEN tasks, capped at `prime_cap`), while
   `epics_active[].stories.ready[]` is a **story** list under one epic. A
   top-level `"ready":[]` is not a statement that there is nothing to do.
   **Work that did not come from `ready[]`** — an owner's request, a defect
   found mid-task, a follow-up, which is how most work arrives — is
   classified before any write by the reference's "Where new work goes":
   work advancing an ACTIVE epic's goal is a **story** under it, and
   opening one is a scope change the owner authorizes: an owner's request
   in the conversation is that authorization, so the branch **stops for
   the owner** only for work you start yourself; anything else is a
   **task**. Work matching no existing task, story or epic becomes a
   `create`, named out loud first — `prime`'s `no-workable-story` notice
   names the epic-scoped case. This branch is for work you are **taking
   up now**; work you merely *notice* while a story is in progress is the
   drift rule below.
   **Work touching an epic `prime` reports as neither active nor paused**
   may be homed to a terminal one (`CLOSED` or `DISSOLVED`), whose writes
   refuse with `{"code":"terminal"}`, exit 1. Do not re-shape the write
   until you have read the reference's "When a verb refuses because the
   epic is closed": it holds the closed list of what stays open after a
   close, and that list has one home. The reference's `rel` and
   `set-status` lines say WHEN a link or a DUPLICATE is recorded; read them
   before writing "after #NNN" or "same as #N" into a note.
4. **Execute:** `story start` → do the work → commit with `#NN` and/or the
   epic slug in the message → `story done --commits … --gate …`. Run the
   gate, read its exit code, and only then — in a separate command — run
   the verb that records it: a gate string recorded before the result is
   read is a claim in an append-only worklog, repairable only by a
   `--corrects` row.
   On a branch that will be squash- or rebase-merged, run `story done`
   after the merge, citing the commit on the main line: the branch's own
   commits do not survive the merge (Sync).
5. **At epic end:** `epic close` (it lists every runnable criterion not yet
   approved on this machine as a blocker — `criteria approve` each first —
   then runs the approved criteria, sweeps the stories, and stamps the close
   in one transaction).
6. **End every session that wrote the tracker with a bookkeeping commit**
   — the dump refreshed by your last write must reach git, or the next
   `verify` reports a dirty dump; a session that wrote nothing owes none.
   Stage explicitly (`git add .selftracked/dump.sql .selftracked/STATE.md && git
   commit`; `STATE.md` at the root instead where the layout stage put it):
   a commit whose only content is what the pre-commit hook stages is
   refused by git when the index started empty.

## Drift rule

A new idea **discovered while a story is in progress** is **`create` +
park, one command** — capture it, do not pivot to it, whatever its size.
Work you are taking up now, with no story holding it, is step 3's
classification instead: the two answer different questions, and this one
answers only "something surfaced mid-story".

## When the product owner is absent

If every remaining story is blocked and `in_review` is non-empty:

- **Stop.** Do not pivot to out-of-scope work, and never answer the PO
  questions yourself.
- Ensure each open question is an `IN-REVIEW` task, so it surfaces in every
  future `prime`.
- If an in-progress story is what blocks, `story block --reason` it to free
  the WIP slot.
