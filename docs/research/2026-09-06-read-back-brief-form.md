# Research: read-back brief form and a leaner template

**Question.** Read-back subagents (per the standing rule: a cheap model
re-reads a changed region against a stated post-condition before the main
loop signs "done") are briefed as multi-item checklists. How big are those
briefs and their reports relative to what the orchestrating session actually
uses afterward, and what would a leaner template save?

**Corpus.** 44 read-back spawns recovered from this project's session
transcripts, 4 sessions, dated turns 2026-08-29 through 2026-09-06. All 44
run on the haiku tier, matching the rule that mandates a haiku read-back.
(The metrics tool's automatic classifier flagged 47 spawns as read-backs by
keyword heuristic; 3 were confirmed to be misclassified fixer/implementer
briefs that happened to use the word "post-condition" for their own goal
rather than someone else's — excluded. All 3 excluded were non-haiku,
reinforcing that the true class is haiku-only.)

## Task taxonomy

Each brief is a numbered checklist; clauses were matched against keyword
rules (a clause can match more than one type). Checks per brief: min 1,
median 6.5, max 14. Distinct task types per brief: min 2, median 5, max 7.

| task type | n briefs (of 44) | median brief chars | median report chars |
|---|---:|---:|---:|
| citation/anchor resolution (`file:line`, pattern search) | 37 | 1209 | 970 |
| leak/gitignored-path scan | 35 | 1209 | 894 |
| line count | 35 | 1159 | 880 |
| forbidden-phrase / stale-reference scan | 26 | 1180 | 878 |
| section-heading order check | 25 | 1218 | 1247 |
| non-English-text scan | 16 | 1319 | 2170 |
| diff-only-added-lines check | 10 | 1414 | 2120 |
| test/gate run | 5 | 1554 | 1879 |
| cross-reference consistency | 4 | 1978 | 2850 |
| placement check | 4 | 1514 | 2678 |
| byte/text identity check | 2 | 1716 | 1796 |

The five cheapest, most common task types are all reducible to a single
deterministic command with a literal expected result.

## Brief-form measurements

- Median brief: 1213.5 chars — of which median 255.5 chars is repeated
  preamble/boilerplate (path, "read-only, no git mutation", output-format
  instruction) and median 948.5 chars is the actual checklist.
- Median 1 absolute path per brief (max 5).
- 38/44 (86%) briefs state the output format explicitly.
- In every task type above, the checklist item is already phrased as an
  exact shell command (`grep`, `wc -l`, `git diff`) with a literal
  expected-empty/expected-count result — i.e. already inline-runnable text,
  just addressed to a subagent instead of executed directly.

## Report-form measurements

For every one of the 44, the very next orchestrator turn's own text (before
its next tool call) was captured as a proxy for "what was actually used."

| report class | n | median report chars |
|---|---:|---:|
| pass/fail only (<300 chars) | 3 | 47 |
| pass/fail + specifics (300-1200) | 21 | 710 |
| long narrative (>1200) | 20 | 2485 |

Median next-turn text: **68 chars**. 43/44 reports are longer than what the
very next turn used — the median report is roughly 15x that. Long-narrative
reports (20/44) carried no more decision-relevant content in practice than
the terse ones; they were not re-read or quoted afterward in the cases
sampled.

## The low-leverage ninth

9 of 44 read-backs had leverage (subagent-read-chars / report-chars) under
3 — the traditional "should this have been inline" signal. Reading their
briefs in full: every one of the 9 was already a checklist of literal
commands with a stated PASS/FAIL rule (grep-for-token-absence, heading
position, commit-hash count, phrase presence) — none required judgment
beyond string or count matching. All 9 could have been answered by the
orchestrator running the same commands itself.

## Proposed leaner form

**Brief template:**

```
class: read-back
file(s): <absolute path(s)>
post-condition: <one sentence>
checks (run each, report PASS/FAIL + line(s) seen):
  1. <exact command> -> <expected result>
  2. ...
constraints: read-only; no git mutation; no tracker write verb
output: PASS/FAIL per check, <=N lines, no prose
```

**Return contract:**

```
PASS <check-id> <file:line>
FAIL <check-id> <file:line> — <one-line reason>
HITS:
<raw output for FAILing checks only>
```

**When not to spawn at all:** run inline (no subagent) when the check
reduces to a single `grep`/`wc -l` with a literal expected result, a single
`git diff`/`git status --porcelain` read against a fixed hunk/file-list
post-condition, or a byte/text identity command. Still spawn for multi-file
cross-referencing, a test/gate run needing failure interpretation, or a
judgment call about whether a hit "matches the current state" versus being
stale.

## Estimated savings, this corpus

- Collapsing the boilerplate preamble to a fixed header: ~105 chars/brief
  saved (sum 9694 chars across 44).
- Collapsing the report to one PASS/FAIL line per check: ~647 chars/report
  saved (sum 55837 chars across 44) — consistent with the report-form
  finding that the median report is ~15x what gets used.
- Not spawning the mechanically-inline-replaceable subset (18/44, 41%, by a
  proxy of "subagent tool-call count close to check count and modest
  read volume"): removes their full per-spawn overhead (sum ~57400 chars)
  at the cost of the orchestrator running the checks itself (~14200 chars
  estimated) — net ~43300 chars.
- Combined: roughly a 60% cut in what read-backs currently add to
  orchestrator context on this corpus (from ~177200 chars total down to
  roughly 68000-70000), averaging in the range of several thousand to a few
  tens of thousands of chars per session depending on how many read-backs
  that session runs.

**Assumptions:** per-line report cost (~55 chars) and per-check inline cost
(~120 chars) are estimated from PASS/FAIL lines observed in this corpus, not
a measured floor; the "inline-replaceable" count uses a mechanical proxy
rather than a full manual read of all 44 briefs (a manual subset of 9 was
read in full and confirmed inside this proxy's selection).

## Limitations

- Task-taxonomy counts are keyword-regex over checklist clauses, not a full
  manual read of every clause; categories can overlap.
- "What was used" is approximated by the immediately following turn's text;
  a later silent re-read of a report would not be caught.
- The corpus spans 4 sessions and one project; one session contributes 70%
  of the 44 read-backs, so corpus medians largely reflect that session.
  No claim is made about read-back form in other projects.
