# #350: should a hook force the re-read after a compaction?

Date: 2026-10-11. Task #350, epic `process-review`, story S10. Follows
`docs/research/2026-10-10-350-re-read-after-compaction-compliance.md`
(11 of 14 compactions complied, 79%; 12 of 14 counting a debatable case;
the line for asking about a hook was 80%). This document asks whether
the three misses did harm, what already exists, and what a hook would
cost. Cited as "session prefix, record N" for transcript records (the
record index in that session's transcript file) and "gate script" for
the user-level context-gate hook script.

## 1. Answer

No hook is warranted now. Recommended: option B-lite (no new
mechanism; at most one added sentence in the existing post-compaction
message), and the owner decides.

- None of the three misses caused a wrong action, a rework or a
  contradicted decision that the transcripts show (section 2). Two of
  the three first actions were the next step the pre-compaction state
  itself named, and one of those two was the last step of the
  pre-compact sweep, not new work.
- A session start hook already runs after every compaction in this
  repository and prints the rule and the tracker state (section 3). A
  post-compaction message already tells the agent to resume and where
  the sweep saved its state.
- A blocking guard (option C) is feasible but costs a new stateful
  script, has a real false-block case, and would be aimed at a failure
  that has produced no observed harm in 14 cases.
- Caveat: "no harm shown" is not "no harm". The transcripts show what
  the agent did, not which decision it would have remembered or
  forgotten. The check cannot see a decision silently violated and
  never noticed (section 6).

## 2. What the misses cost (per case)

### 2.1 `1e9f6f38`, 2026-10-07 16:07Z, record 2237

- First call (record 2269): an edit of the memory index. This was the
  last step of a pre-compact sweep that the compaction interrupted
  (the assistant's message at record 2288 says the state "before
  compaction is recorded"). It was not new work.
- Records 2285-2288: a grep for the sweep entries in the round's notes,
  then a closing message. The owner then wrote that the compaction had
  already happened and to continue (record 2292).
- Records 2304-2308: the agent read the round's notes from the sweep
  entry onward, then re-ran `make gates` because the earlier run "was
  cut off by the compaction" (record 2336). The re-run was forced by
  the interruption, not by a skipped read.
- Rest of the item: the outcome document was committed (record 2361,
  commit 4cf83ba per the transcript), the second verification pass
  returned all four rows landed, six small remarks were checked at the
  source (records 2463-2481). No contradiction, no rework traced to the
  miss.
- Verdict: no harm. The classification as a miss comes from the order
  of calls, not from any action.

### 2.2 `755b0b1d`, 2026-10-06 06:15Z, record 905

- First call (record 937): the round's tool that records the two
  executors' hand-backs and a check of a mutation sweep. The summary's
  first request in the new context named exactly this next step.
- Within 40 seconds the agent re-read the stage-6 reference, the
  readiness scale, a precedent round's tools and the ledger rows
  (records 980-1002), and later the contract's non-goals, stopping rule
  and owner-item list (records 1047-1053, 1099) before it adjudicated
  anything. The binding decisions were read before the first
  decision-bearing act.
- The session was cut by a usage limit at about 06:30Z (record 1244)
  and the agent wrote a handover note (record 1253). Nothing was
  adjudicated in the wrong order.
- Verdict: no harm. The earlier note that this case is "debatable" holds:
  the first call was the procedure's next mechanical step.

### 2.3 `69143636`, 2026-10-10 21:17Z, record 12754

- First calls (records 12788-12808): a tree check, greps and an edit of
  a test export file, continuing the schema-version-4 test fixes. The
  summary ended with an explicit "next step" naming the same files
  (the summary's closing section 9).
- At 21:25 (record 13032) the agent read the run log's plan and
  decisions section, then continued; the first-hand read came after
  about 15 test edits, before any decision-bearing edit (the branch
  validator, the refusal code and the spec text).
- A later independent opus verification returned NOT ACCEPTABLE with one
  blocker (the since-version mark had moved from schema 3 to schema 4
  in code while the spec was silent, record 13672). All six findings
  were fixed and the re-check returned ACCEPTABLE (record 13680). The
  transcript does not show that this blocker is a decision the run log
  recorded and the agent forgot; it reads as a missing spec edit, which
  is the verifier's job to catch. Not shown to be caused by the order of
  reads.
- Verdict: no harm shown; one open doubt (see section 6).

### 2.3.1 Did reading help in the compliant cases

Not measurable here. In the compliant cases of the same session the
first calls after a compaction were status checks and reads of tracker
records (records 981, 6635) or a continuation of an edit named in the
summary (record 3775); no assistant message in the sampled cases says
the read changed the plan. The earlier document counts reads, not
effects. The only measured effect of a post-compaction read in these
transcripts is time: a re-read of long state costs a few tool calls.

## 3. What exists today

All in the user-level configuration, read-only here.

- Hook wiring: the user's settings register the context gate script on
  PreCompact, PostToolUse, UserPromptSubmit and SessionStart with the
  matcher `compact`, plus a separate PreToolUse guard on subagent
  spawns.
- Gate script behaviour (its module docstring and constants, around
  lines 36-48 and 104-124): before a compaction it asks for the
  `pre-compact` sweep (a state-fixation skill that writes state into the
  project's own artifacts); after a compaction that followed a recorded
  sweep, a SessionStart `compact` hook injects one text: "the context was
  just compacted after an automatic pre-compact sweep. Resume the
  interrupted task; the sweep's report (the last one before this
  compaction) names where its state was saved."
- It does not name any file itself, does not mention the task statement
  or the accepted decisions, and sends nothing after a manual compaction
  or one without a recorded sweep (lines 324-337: it stays silent unless a
  sweep was recorded).
- The sweep's report ends with a continuation block that must point at
  durable state with exact pointers: path plus heading or row, check
  commands, standing orders quoted, "Do not redo" and "Unverified"
  (the skill's continuation reference). So the intended mechanism is
  "the state is in the repository", and the agent's own summary also
  carries it.
- The project plugin (`plugin/hooks/hooks.json`) registers a
  SessionStart hook with the matcher `startup|resume|clear|compact`.
  After a compaction it prints the verbs rule plus the tracker state
  (4,752 characters in `755b0b1d`, record 905 onward: the "state changes
  only through verbs" rule, the in-review and in-flight items). So the
  tracker state is re-injected on every compaction already.
- The compaction summary itself (the agent's own, built by Claude Code)
  carried a named next step in all three cases and told where the full
  transcript is.
- Hook facts from the official hooks reference (fetched 2026-10-11; the
  fetch covered the first 100,000 of 266,639 characters, so later
  sections were not read):
  - SessionStart matcher `compact` fires on auto or manual compaction;
    `additionalContext` is inserted as a system reminder; strings over
    10,000 characters are saved to a file with a 2,000-character
    preview; the page advises factual wording over imperatives.
  - PreToolUse can block: exit code 2 (stderr is the reason) or JSON
    `permissionDecision: deny`; matcher `Edit|Write` targets those
    tools. A timed-out hook does not block by default.
  - Hook input has `session_id`, `transcript_path` (written
    asynchronously, may lag), `tool_name`, `tool_input`; no
    "tool calls so far" field.
  - PostCompact exists, has no decision control. PreCompact can block.

## 4. Options

| Option | What it is | Cost | False blocks | How it fails | Maintenance |
|---|---|---|---|---|---|
| A. No hook | Accept 79-86% | None | None | Silent miss; none shown to harm | None |
| B. Name the files in the post-compaction text | Extend the gate's resume text (and optionally the plugin's SessionStart output) with: "before the next edit, re-read the task record and the run's decisions named in the sweep report" | One edited string in the user-level script (about one line); no state | None (advice, never blocks) | The agent can ignore it (this is today's failure mode, only less likely); wording of an imperative may be softened by the platform's advice to prefer facts | Low; the string lives in one script that already has tests |
| C. PreToolUse guard on Edit, Write and Bash writes | Block the first mutating call after a compaction until a Read of a state file occurred | A new stateful script: it must remember "compaction happened, no qualifying read yet" per session (the gate script already keeps per-session state), and detect reads by parsing the transcript tail (the gate script already does this for context size; the file may lag) | Real: the legitimate first step in all three misses was mechanical (finishing the sweep's memory edit, an executor hand-back, a test edit the summary named); a guard would block those until a read is performed and recorded. Also Bash writes (python, sed, redirects) are hard to classify, as the first measurement showed (9 of 13 before the gap was found) | Fail-open on error (as the gate does) means a silent no-op; fail-closed stalls a session; a read of the wrong file satisfies the guard without reading decisions | Highest: a definition of "state file" per project, a Bash-write classifier, tests; every project convention change touches it |
| D1. Hybrid: one-shot nudge on the first mutation | A PreToolUse hook on first mutation after compaction that does not block but injects a reminder (additionalContext) once | Same state and transcript parsing as C | None (no block) | Same as B, but arrives at the moment of the edit rather than at session start | Medium |
| D2. Check afterwards | A scheduled re-measure with the #350 sweep (for example after the next 10 compactions) | One run of an existing method, no hook | None | Finds drift only after the fact | Low; the method script exists |

The first sweep also showed why classification is hard: a mechanical
"read before the first write" rule marked 7 of 14 as compliant while
the hand reading found 11 of 14. A mechanical guard would have
inherited that 4-case gap (a guard blocks the 4 reads it did not
recognise).

## 5. Recommendation

1. Do not build option C. The evidence for it is a rate (79%) just
   under a line that was set before any harm was known; the 3 misses
   show no harm, two were procedure-mandated next steps, and the guard
   would block exactly those. The owner's own earlier rulings (a guard
   must be deterministic, no complex mechanics for rare hypothetical
   cases, weigh the risk first) point the same way.
2. Option B, as a one-line text change, is cheap and has no false
   block, but it is aimed at an agent behaviour whose cost has not been
   shown. It is optional. If the owner wants it, the change sits in the
   user-level gate script's resume string, not in this repository, so
   it is the owner's to apply or to hand over; this research edits
   nothing there.
3. Option D2 keeps the question honest: repeat the #350 sweep after
   about ten more compactions, and count not only order but whether a
   later verifier or owner correction traces to a decision that was in
   the run log. A harm finding (a contradicted decision) is the
   trigger to revisit C or D1.
4. Whether the 80% line was the right trigger is the owner's call. This
   research suggests the line should have been set on harm per
   compaction, not on the rate of re-reads, because a re-read that
   changes nothing is not a benefit.

## 6. Not checked

- Whether the agent's forgetting a decision without a visible effect
  occurred; the transcripts show actions, not memory.
- Compliant cases beyond a sample of the first calls after four
  compactions of one session (records 943, 3743, 6594, 9575): whether
  any read changed an action was not traced item by item.
- The owner's pasted messages after compaction (for example records 963,
  6617, 9599) acted as a re-read prompt in four cases; compactions where
  the owner did this are not separated from those where the agent
  re-read on its own.
- The last 166,639 characters of the hooks reference page were not read,
  so hook features documented there (for example an event with richer
  input) are not excluded.
- No hook was built or run; the false-block cases in option C are
  derived from the three transcripts, not from a trial.
- The remaining 11 compliant compactions were not re-traced for
  harm of their own.
