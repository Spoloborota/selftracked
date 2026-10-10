# #480 F6: rulings without authority, link or supersession — options

Date 2026-10-10. Question: options to cure F6 (`docs/research/2026-10-08-tracker-failure-modes-observed.md:306-343`), cheapest first, and a recommendation. Counts are from `.selftracked/dump.sql`, header `schema_version=4 tasks=501 artifacts=136 body_sha256=0c0d1031f233...` (as of dump 0c0d1031f233), loaded into an in-memory SQLite by a script outside the repository (LIKE is case-insensitive; title and note both counted only where stated).

## 1 Answer

Which case: a genuine but small trade-off, not forced. F6 is real but narrow: three to four misreports in the record (all five F6 incidents are named in the failure-modes document), against 171 tasks that carry some ruling text. The one piece that is a defect of authority, not of style, is that delegated rulings (22 notes) never carry the `PO:` token and sit in the owner-verdict slot. The cheapest cure that touches it is a convention (a distinct token for delegated rulings, plus a "supersedes" clause and the existing `supersedes` link). A new ruling record or schema bump is not proportionate. Recommendation: option C below (convention sentence + existing link), after option A's explicit non-goals are written down.

## 2 Does it cause real errors

- Ruling-bearing tasks (title or status_note contains "Owner ruling", "PO:" or "owner's word"): 171 of 501 (query over tasks). "Owner ruling" alone 113 (94 DONE, 6 WONT-DO, 12 OPEN); "PO:" 29 (23 DONE, 1 WONT-DO, 5 IN-REVIEW); "owner's word" 73. The `PO:` token is 29 tasks and 44 events rows, so it is a minor share of how rulings are in fact written; "Owner ruling <date>" prefix dominates (104 of 113 have a date in the note).
- Delegated rulings: 22 task notes say "delegat" or "ruled by the session" (6 the latter). All 22 lack the literal `PO:`; 4 `PO:` notes mention a session. So delegated rulings are not greppable apart from owner ones, but are also not mislabelled `PO:` in the main. The spec uses "accepted by delegated ruling under the PO #139 autonomous regime" in its own change log (`docs/v0-spec.md:297,343,362,379,391,402`), so the practice is acknowledged in spec text, not in a field.
- "By meaning: accepted as recommended": 53 notes contain "by meaning", 18 "accepted as recommended" (all 18 DONE). E.g. #217, #247 (query output). The content is whatever the cited research recommended; each also names an `Applied:` proposal, so the trail is followable, though not from a field.
- Supersession: the word "supersed" appears in 24 task notes; only ONE task_links row has type `supersedes` (#280 -> #276, `dump.sql:1191`) out of 79 link rows (29 depends, 49 relates, 1 supersedes, 1 duplicates). The type exists and is acyclic-checked (`dump.sql` section 5.6 comment, lines ~181-200) but is almost unused for rulings.
- Misreports that reached the owner or a survey (from the F6 document, re-checked where the dump allows):
  1. Session-link ruling of 2026-09-06 withdrawn 2026-09-09 (`docs/research/2026-09-09-r1-queue-rulings.md:40-60` states the reversal and the superseded convention commit `f7e5d9e`); a survey on 2026-10-08 reported the earlier ruling in force (F6 document 322-326). Not re-checkable from the dump (the earlier ruling is in a private note).
  2. #226: title and link note on #474 still carry the pre-2026-10-08 sequence "audit -> push -> adoption -> tag" (`dump.sql:1169`, `strk show 226` shows it live); an agent attributed the newer order to the older date (F6 document 331-336). Reproduced: the stale text is still there.
  3. #388 grounds disproved by #257 finding F2 while #388's note is unchanged (F6 document 327-330); not re-derived here.
  4. Delegated/session recommendations on #388, #353, #354 recorded as "Owner's word" (F6 document 310-317); the 2 of 3 mismatch is from the document, not re-derived.
- Rate: 3-4 misreports over about 140 ruling-bearing closed tasks, in roughly two months of use; none changed shipped code or spec that I found (not searched exhaustively). The cost each time was a wrong statement to the owner or a survey, caught by the owner or by a later read.

## 3 What already covers part of it

- `PO:` convention: spec §6.2 `set-status`/`unblock` text (`docs/v0-spec.md:3496`, "the `PO:` prefix is an authoring convention (prompt-enforced)... schema cannot distinguish verdicts from other text"); PROMPT.md lines 221-224 ("a single `grep PO:` always finds every owner ruling"). Covers: greppable owner verdicts. Does not cover: author (delegated vs owner), date, subject, supersession.
- IN-REVIEW exit gate: trigger "leaving IN-REVIEW requires the owner verdict in --note" (the `tasks_inreview_exit_note` trigger in `.selftracked/dump.sql`, whose RAISE reads "leaving IN-REVIEW requires the owner verdict in --note"), a non-emptiness tooth only. A delegated verdict satisfies it, which is the F6 first incident.
- ADRs: `docs/decisions/README.md` — immutable, "a reversal is a NEW ADR that supersedes"; linkable with role `adr`. Covers architectural decisions with authority (Deciders field, template) and supersession for those; used for 4 ADRs only (`ls docs/decisions`).
- Proposals: `.claude/CLAUDE.md` non-negotiable 1 — each proposal has "ratification (the owner's ruling, quoted, dated)" and a status; covers spec-changing rulings fully.
- Dated ruling documents under `docs/research/` (e.g. `2026-09-09-r1-queue-rulings.md`, `2026-10-04-round-445-owner-rulings.md`, `2026-10-07-round-461-owner-items-rulings.md`) carry the ruling, date and "Applied" lines; the document supersedes by prose.
- `supersedes` link type on tasks (`dump.sql` task_links CHECK, line ~185): covers task-to-task replacement, shown by `show` as relations.
- Worklog `BLOCKED-ON-OWNER` rows and `unblock --resolution` with `PO:` (`docs/v0-spec.md:3496`): cover the story-level ruling.

Gap that remains: a ruling that is neither a proposal nor an ADR nor a story unblock (the bulk: 113 "Owner ruling" notes) has no author slot, no supersession pointer, and nothing points from later contradicting evidence back to it.

## 4 Options (cheapest first)

| # | Option | What changes | Spec / schema | Cost | Reversibility | Prior-knowledge fit (training knowledge, not verified here) |
|---|---|---|---|---|---|---|
| A | Accept and document | Write in the failure-modes document that F6 is observed at 3-4 misreports per ~140 rulings; no change | none / none | nil | full | GitHub Issues/Jira keep decisions as comment text; same state |
| B | Rule: re-read the whole note and its `Applied:`/supersession before reporting a ruling (agent instruction only) | a sentence in PROMPT.md | PROMPT.md is plugin text, not spec; none / none | low | full | n/a; owner prefers mechanical guards over instructions (memory) so weak |
| C | Convention: delegated rulings use a second literal token (e.g. `DELEGATED:`) never `PO:`; a ruling that replaces an earlier one says "Supersedes <date or #id>" and, when both are tasks, the existing `supersedes` link is added with `rel add` | amend the `PO:` sentences at spec 3496 and PROMPT.md 221-224 | one small/full proposal per `openspec/README.md` (spec sentence changes; size class to be declared); no schema | low: 1 proposal, ~2 sentences; existing rows not rewritten | full (convention) | Linear/Jira link types "supersedes/duplicates/is replaced by" exist; GitHub has "superseded by" prose only. Fits |
| D | Deterministic lint: `verify` rule flags a note matching "Owner ruling"/"ruled by the session" without `PO:`/`DELEGATED:` | new R-rule | spec amendment + test design; no schema | medium; heuristic on free prose, false positives on 171 existing notes (backfill needed) | medium | Jira has validators on transitions, not on prose |
| E | New artifact role `ruling` (closed vocabulary) so a ruling document is linkable and later findings link back | role list in 3 tables (`dump.sql:292,301,311`) | full proposal + schema v5 | medium-high: a DDL change, migration of the live tracker | low (closed vocabulary only grows) | Not in GitHub/Jira/Linear; they have no decision object |
| F | Ruling record (author, date, subject, supersedes) as a table or link role, with verbs | new table, `rulings` verbs, show/dump | full proposal + schema v5+, new verbs, test design | high | low | Jira/Linear/GitHub have no such object; ADR tools (adr-tools, MADR) do, as files |
| G | Verb-enforced author field: `set-status ... --by owner|delegate` required on IN-REVIEW exit | new flag, trigger change | full proposal + schema (events/notes shape) | medium-high | low | Jira transition screens with required fields; closest known analogue |

## 5 Recommendation and why

Recommend C, with A stated as the fallback if the owner rules the risk too small. Reasoning against the owner's standard "prove the risk is real and matters; reject complex mechanics for rare hypothetical cases":
- Real: yes, 3-4 misreports, one still reproducible (#226 stale title and link note, `dump.sql:1169`). Matters: moderately, since each misreport put a wrong ruling date or wrong status of an owner decision in front of the owner. No shipped defect found.
- Rare: about 2 incidents per month on 171 ruling-bearing tasks. That argues against D, E, F, G, which add DDL, verbs or heuristic checks for a free-prose class (spec says the schema "cannot distinguish verdicts from other text", `docs/v0-spec.md:3496`).
- C is the only option that closes the authority gap (22 delegated notes indistinguishable by token from none) at the price of two sentences and a proposal, with no schema version and no verb. It reuses `supersedes` (type already exists, 1 use of 79 links), so supersession becomes visible in `show` relations for task-to-task cases. It does not cure a ruling that supersedes a document-borne ruling (case 1 above); that stays prose, named as a limit.
- Existing conventions cover the high-authority classes (proposals, ADRs), so the new token only needs to cover the remainder.
- Not mechanical: C is an authoring convention (prompt-enforced), the same strength as `PO:`. If the owner wants mechanical, G is the nearest cure and has a real cost (schema v5 and a full proposal). I am not recommending it on 3-4 incidents.
- "Contradicting evidence points back at a ruling" (F6 question 3) is not cured by C beyond the `relates`/`supersedes` links; I did not find a cheap cure and name it as accepted residue for option A to document.

## 6 Not checked

- #388, #353, #354 mismatch figures (2 of 3) and the session-links ruling of 2026-09-06 (private note): taken from the failure-modes document, not re-derived.
- Whether any shipped code or spec text followed a superseded or delegated ruling beyond those cases (no exhaustive review of the 171 notes; counts are text-pattern matches, so some hits are mentions, not rulings).
- Training-knowledge claims on GitHub, Jira and Linear are from memory, not verified (no network).
- Whether the amendment for C needs the full or the lighter size class: `openspec/README.md` not read for caps.
- The events table (287 rows containing "Owner ruling") was counted but not analysed for supersession.

Noticed, out of scope: the `strk show 226` title still says "after the pre-publication audit and the push" while the note holds both sequences (a staleness case for F-class "stale text", not F6 as such).
