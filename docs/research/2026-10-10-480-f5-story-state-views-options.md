# #480 F5: two views of a story's state — options

Date 2026-10-10. Class F5 of `docs/research/2026-10-08-tracker-failure-modes-observed.md:276-304`.
Dump anchor: `head -1 .selftracked/dump.sql` -> `schema_version=4 tasks=501 artifacts=136 body_sha256=0c0d1031f233...` (as of dump 0c0d1031f233).

## 1 Answer

F5 is real but rare and already bounded: today exactly one story (process-review S10, status READY,
last worklog row BLOCKED-ON-OWNER) shows it. The cheapest proportionate cure is option A, accept and
document, which is what Q6 of the S4 questions document already ruled in substance. If the owner
wants a mechanism, the only one that needs no schema and no new worklog state is B (render-only:
`epic show` annotates a story whose status disagrees with its last worklog row). C (a worklog row
written by `story unblock`) is the costliest and contradicts the spec's stated design.

## 2 Does it still occur

Method: parsed `.selftracked/dump.sql` (INSERT rows of `stories`, `worklog`, `events`) with a script
kept outside the repository; `strk epic show`, `strk show epic:SLUG/SID`, `strk log` read verbs.

- Stories by (status, last worklog state): DONE/DONE 91, DISSOLVED/DISSOLVED 3, PLANNED/no row 7,
  BLOCKED/BLOCKED-ON-OWNER 2 (consistent), READY/BLOCKED-ON-OWNER 1 (process-review S10 — the only
  disagreement; 104 stories in all, 218 worklog rows).
- Block events: `story` events whose detail starts `block` = 23 (script over `events`); 2 stories are
  still BLOCKED, so at most 21 blocks were resolved. Unblock events carry the bare resolution text
  (no `unblock` prefix), so they cannot be counted by name; the figure 21 is inferred, not read.
- Incidents: S9 (stale from unblock event 1820, 2026-09-26, until `story start` appended row 31 on
  2026-10-09 — `strk log epic:process-review/S9`) and S10 (still stale). Both are in the epic that
  was blocked for the longest owner waits. Everywhere else `story start` or `story done` followed
  the unblock and the last row became IN-PROGRESS/DONE.
- Since F5 was filed, `show epic:SLUG/SID` prints the story's worklog rows
  (`strk show epic:process-review/S10` -> header `[READY]` then rows 24-30), so the "prints only the
  title line" half of the Related paragraph (`...failure-modes-observed.md:293-295`) is cured. It
  prints no dod (`grep -c "dod\|criteria"` on that output -> 0); the dod half is unverified as intended.
- The status is not hidden: `strk epic show process-review` line 4 prints `S10 [READY]` and line 12
  `S9 [DONE]`. The misreading came from the worklog section below it (lines 42-45) ending in a row
  that says "waits for the owner".
- Aggravation found: the 2026-10-08 correction rows (S9 row 28, S10 rows 29-30) are written with
  state BLOCKED-ON-OWNER, because the worklog state vocabulary has no other word
  (`.selftracked/dump.sql:216-228`, CHECK list). Correcting a stale "blocked" row therefore extends
  the stale last-state; `epic show` does not print the `corrects` number (row 28 prints as plain
  text).
- Frequency: 2 incidents in 21 resolved blocks, both with the stale window ending at the next
  `story start`. Cost seen: ten survey readers plus three correction rows (F5 text, lines 286-290).

Spec on the design: the worklog is "Episode history, not a status home" (dump DDL comment,
`.selftracked/dump.sql:230-232`); `docs/v0-spec.md:5580-5590` says one waiting state lives in three
status-bearing places, "One waiting state, three vocabularies by design — stated here so an audit
does not read the spread as drift"; `docs/v0-spec.md:3894` says `story unblock` is the three-line
shape; the import clause says `story unblock` "appends nothing, so that row is equally the signature
of a BLOCKED story and of an unblocked one" (`docs/v0-spec.md:3501`, quoted).

Q6 (`docs/research/2026-10-10-schema-review-s4-questions-resolved.md:84-88`): "Dissolved: nothing.
`story unblock` returns the story to READY, and `story start` then appends the IN-PROGRESS row. The
stale BLOCKED row lasts only while the story sits READY, by design. One story shows it today:
process-review S10." So Q6 settled the unblock-writes-a-row question (C) as "no, by design" and
named the incident count; it did not weigh B or an agent-facing sentence, and it was framed as
"epic show prints the unblock vs a new worklog state", not as documentation.

## 3 Options

| Opt | What changes | Spec / schema | Cost | Reversible | Prior-knowledge fit (training knowledge, unverified here) |
|---|---|---|---|---|---|
| A. Accept and document | Nothing in code. One sentence in the contract / `story unblock` help: "the status is the header; the last worklog row is history, a stale BLOCKED-ON-OWNER row on a READY story means unblocked, read `strk log`." | Light amendment at most (help text, `internal/verb/help_stories.go:58` area; contract `plugin/skills/selftracked/references/PROMPT.md`); no schema | Minimal; leaves one stale row (S10) until it starts | Fully | Good: GitHub, Jira, Linear show status on the issue header and the comment/activity stream separately; nobody treats an old comment as state |
| B. `epic show` / `show` annotate a mismatch | When a story's status is READY/PLANNED and its last worklog state is BLOCKED-ON-OWNER, print one line after the row, e.g. `(unblocked 2026-09-26: <resolution from the unblock event>)` | Full proposal (spec text of both read verbs); no schema; one `events` lookup per story, read-only | Small code plus golden tests (Q6 notes a golden test on `epic show` may pin the format, unchecked) | Fully (render only, `docs/v0-spec.md` stores nothing) | Good: Jira/Linear activity feeds interleave "status changed" with comments; a rendered annotation mimics it |
| C. `story unblock` writes a worklog row | New row state, since the CHECK allows only IN-PROGRESS/DONE/BLOCKED-ON-OWNER/DISSOLVED (`.selftracked/dump.sql:216-228`) and IN-PROGRESS would be false (READY is not in progress) | Full proposal plus schema v5 (new state, migration); reverses `docs/v0-spec.md:3894,3501` and Q6 | Highest: verbs, import status derivation (`internal/verb/import_insert.go:780-790`), close rule 2, tests, dump churn on every unblock | Hard: rows are append-only and enter every dump | Mixed: trackers log a transition event, not a comment, which is exactly what `events` already holds |
| D. `verify` rule flagging READY + last BLOCKED row | A violation for the mismatch | Spec + rule | Medium; fires by design on every unblocked-not-started story, so it is noise, not signal (S10 would be red now) | Easy | Poor: a lint on a legal state |
| E. `story unblock` may refuse until a worklog correction is added, or `worklog add` gains state READY | Vocabulary change | Schema | High; same cost as C with an agent step added | Hard | Poor |

Neither B nor A needs a schema version. C and E do. D needs only a verify rule but is a rule against a
state the spec calls normal.

## 4 Recommendation and why

A as the proposal, B only if the owner thinks agent attention is the scarce thing.

1. The risk is real but small: 1 of 104 stories shows it now; 2 of about 21 resolved blocks ever did,
   each lasting until the next `story start`. The owner's standard (reject complex mechanics for
   rare cases) points to the cheapest cure.
2. The design is stated and was ruled on today (Q6 "by design"); C would reverse it for the cost of a
   schema bump. Not forced, but contradicted by a ruling, so it would be a supersession proposal.
3. The header already prints the status next to each story in `epic show`; what failed was reading
   order. One sentence in the unblock help and in the contract is deterministic enough for a rule
   that costs nothing, though it is an agent instruction, which the owner ranks below a mechanism.
4. If a mechanism is wanted, B is the one that fits the "prefer deterministic" standard without a
   schema: it prints the resolution that the verb already stores in the event.
5. Separately, the correction-row problem (state vocabulary extends staleness) is a distinct small
   issue; B's annotation would also tell a reader that row 28-30 are corrections.

Nothing here is forced by code or ADR; Q6 pre-answers C ("by design") and partly A.

## 5 Not checked

- Whether a golden test pins `epic show` per-story form (Q6 also left it open,
  `...questions-resolved.md:107`).
- Exact number of unblocks (inferred as 21 from 23 block events minus 2 still BLOCKED; unblock events
  have no distinct label).
- Whether `story done` straight from BLOCKED is allowed; counted as resolved without checking.
- Prior-knowledge claims about GitHub, Jira and Linear are from training knowledge only.
- Whether `show` omitting dod is intended.

Noticed, out of scope: a worklog correction row must carry a state, so it can repeat the stale state;
`epic show` does not print `corrects`.
