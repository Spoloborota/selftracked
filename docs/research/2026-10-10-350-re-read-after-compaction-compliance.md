# #350: does the main loop re-read its task after a compaction?

Date: 2026-10-10. Task #350, epic `process-review`, story S10. A check
with no experiment. The session transcripts of this repository since
2026-09-27 are swept for every compaction boundary, and the first tool
calls after each one are classed.

## 1. Answer

All 14 boundaries since 2026-09-27 were read by hand: 11 comply and 3
do not, which is 79%. One of the three is debatable: a critic round's
own tool, run first, which records a step in the round's folder. Counted
as compliant, the rate is 12 of 14, 86%. The result therefore straddles
the 80% line that #350's note sets for asking the owner whether to
enforce the rule mechanically, with a hook. So the question goes to the
owner.

The three first writes were a memory index line, a round step and a
test edit continuing work in flight. The sweep did not look at whether
any of them contradicted a decision.

## 2. Method

- Source: the transcript files of this repository's sessions. Subagent
  records (`isSidechain`) are skipped, so only the main loop is
  counted.
- Boundary: a record with `subtype` `compact_boundary` and a timestamp
  on or after 2026-09-27: 14, in 9 sessions.
- Mutation:
  - an `Edit`, `Write` or `NotebookEdit` call;
  - a Bash call that runs `git commit` or a tracker verb that writes;
  - a Bash call that writes a file: a python `open(…, 'w')`,
    `perl -pi`, `sed -i`, `tee`, a `cp` into the repository, or a
    redirect into a source or document file.
- Mechanical strict read: a `Read` of a path under the private working
  folder, `docs/research/`, `openspec/`, `.claude/skills/`, a memory
  folder, a `CLAUDE.md` or `STATE.md`; or a Bash call that runs
  `strk show`, `prime`, `epic show`, `list`, `log` or `ready`, or names
  `STATE.md`, the private working folder, `openspec/changes/`,
  `docs/research/`, a skill file or a proposal.
- Judged by hand: for every boundary, the main-loop calls up to the
  first mutation are read. A read counts if it is of the task's tracker record, the run or
  round folder holding the work's state and rulings, the plan the
  session works from, or the proposal or decisions it applies.

A first pass of the classifier missed Bash file writes and reported 9
of 13 compliant. A verifier found the gap.

## 3. Results

| Measure | Count |
|---|---|
| Boundaries since 2026-09-27 | 14 (9 sessions) |
| Followed by a mutation | 14 |
| Mechanical strict read before the first mutation | 7 of 14 |
| Compliant, judged by hand | 11 of 14 (12 of 14 counting the round tool) |

The three that do not comply, by session id prefix:
- `1e9f6f38`, 2026-10-07: the first call edited the memory index; the
  round's notes were read after it.
- `755b0b1d`, 2026-10-06: the first call ran the critic round's tool
  that records an executor's hand-back in the round's folder. This is
  the debatable one, since it is the procedure's next step, but no read
  preceded it.
- `69143636`, 2026-10-10: two code greps, then a test file edit
  continuing a schema bump in flight. Neither the task nor the run log
  was read first.

Mechanically flagged but compliant when read by hand: `61f59f7b`,
`7a507e91` (10:06), `c96b79d1` (they read the round's folder or the
round procedure's stage reference first) and `8e4f4b0b` (it read the
plan file it then edited). The other seven passed the mechanical check
and were confirmed by hand.

## 4. Not checked

- Whether what was read covered the accepted decisions. The check sees
  only that a read came first.
- Sessions before 2026-09-27, and sessions of other repositories.
- Compactions after which the first mutation came from a subagent.
