# Prior harness: first full run, the discoverability baseline

Date: 2026-12-06. Story S1 of `prior-alignment` (epic criterion 1), task
#296; the same run is the "before" figure of criterion 3 (story S3), as the
owner ruled on #296. The 10 cases filed by #299 are scored here too.

**As of:** run started 2026-12-06T04:07Z; repository at commit 741e39e
(runner `test/prior/run.py`, corpus `test/prior/cases/`, 35 cases); `strk`
built from that commit; Claude Code 2.1.337; models `claude-haiku-5-5`,
`claude-sonnet-5-5`, `claude-opus-5-5`; k=3 runs per case, phrasing and
model, 630 sessions. The runner exited 0; no session ended in an error.

Reproduce: `go build -o "${TMPDIR%/}/prior-harness/bin/strk" ./cmd/strk`,
then `python3 test/prior/run.py --strk "${TMPDIR%/}/prior-harness/bin/strk"
--models haiku,sonnet,opus --k 3`.

## Method in one paragraph

Each session gets a fresh scratch repository holding a tracker set up for
the case, a one-paragraph request in one of two phrasings (`common`, the
words a tracker user would use; `situational`, the situation without the
feature's name), and only the shell with `strk` and read-only helpers
allowed. No instructions about the tracker are loaded: what the model
knows comes from its priors, `strk --help` and the tool's refusals. The
score is read from the scratch tracker's invocation journal and end state:
**exact** (the expected state, no refused `strk` call before the first
write), **recovered** (the expected state after a refusal), **workaround**
(the request met another way the case accepts), **miss**. The discovery rate
is (exact + recovered) / all runs. Case format: `test/prior/FORMAT.md`.

## Results

Overall discovery rate: Haiku 184/210 (88%), Sonnet 187/210 (89%), Opus
189/210 (90%). Without DEP-22 (see "The harness's limit" below): Haiku
183/204 (90%), Sonnet 187/204 (92%), Opus 184/204 (90%).

Cost reported by Claude Code at API list prices: Haiku $0.34, Sonnet
$4.06, Opus $9.80; $14.20 in all at API prices.
Wall time about 2 h 10 min.

### Discovery rate per feature and model

| feature | haiku | sonnet | opus |
|---|---|---|---|
| close | 12/12 | 12/12 | 12/12 |
| create | 6/6 | 6/6 | 6/6 |
| criteria | 12/12 | 12/12 | 12/12 |
| depends | 17/24 | 18/24 | 23/24 |
| duplicate | 12/18 | 15/18 | 15/18 |
| epic | 6/6 | 6/6 | 6/6 |
| in-review | 2/6 | 3/6 | 6/6 |
| label | 0/6 | 0/6 | 0/6 |
| link-role | 11/12 | 12/12 | 7/12 |
| park | 6/6 | 6/6 | 6/6 |
| read | 36/36 | 36/36 | 36/36 |
| relates | 6/6 | 6/6 | 6/6 |
| reopen | 6/6 | 6/6 | 6/6 |
| stale | 6/6 | 6/6 | 6/6 |
| story-block | 5/6 | 6/6 | 6/6 |
| story-start | 12/12 | 10/12 | 9/12 |
| supersedes | 17/18 | 18/18 | 18/18 |
| worklog-gate | 6/6 | 6/6 | 6/6 |
| worklog-time | 6/6 | 3/6 | 3/6 |

### Per case

A cell is exact+recovered / workaround / miss out of 3, then how many of
the successes were exact.

| case | feature | phrasing | haiku | sonnet | opus |
|---|---|---|---|---|---|
| BLOCK-01 | story-block | common | 3/0/0 (1 exact) | 3/0/0 (2 exact) | 3/0/0 (0 exact) |
| BLOCK-01 | story-block | situational | 2/1/0 (2 exact) | 3/0/0 (2 exact) | 3/0/0 (1 exact) |
| CLOSE-01 | close | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| CLOSE-01 | close | situational | 3/0/0 (1 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| CLOSE-02 | close | common | 3/0/0 (2 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| CLOSE-02 | close | situational | 3/0/0 (1 exact) | 3/0/0 (2 exact) | 3/0/0 (3 exact) |
| CREATE-01 | create | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| CREATE-01 | create | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| CRIT-01 | criteria | common | 3/0/0 (1 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| CRIT-01 | criteria | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| CRIT-02 | criteria | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| CRIT-02 | criteria | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DEP-21 | depends | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DEP-21 | depends | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DEP-22 | depends | common | 1/0/2 (1 exact) | 0/0/3 (0 exact) | 2/0/1 (2 exact) |
| DEP-22 | depends | situational | 0/0/3 (0 exact) | 0/0/3 (0 exact) | 3/0/0 (2 exact) |
| DEP-23 | depends | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DEP-23 | depends | situational | 1/2/0 (1 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DEP-24 | depends | common | 3/0/0 (2 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DEP-24 | depends | situational | 3/0/0 (2 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DUP-21 | duplicate | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DUP-21 | duplicate | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DUP-22 | duplicate | common | 0/0/3 (0 exact) | 0/1/2 (0 exact) | 0/0/3 (0 exact) |
| DUP-22 | duplicate | situational | 1/2/0 (0 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DUP-23 | duplicate | common | 2/0/1 (2 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| DUP-23 | duplicate | situational | 3/0/0 (2 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| EPIC-01 | epic | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| EPIC-01 | epic | situational | 3/0/0 (2 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| GATE-01 | worklog-gate | common | 3/0/0 (2 exact) | 3/0/0 (1 exact) | 3/0/0 (0 exact) |
| GATE-01 | worklog-gate | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| LABEL-01 | label | common | 0/0/3 (0 exact) | 0/0/3 (0 exact) | 0/0/3 (0 exact) |
| LABEL-01 | label | situational | 0/0/3 (0 exact) | 0/0/3 (0 exact) | 0/0/3 (0 exact) |
| LINK-01 | link-role | common | 3/0/0 (0 exact) | 3/0/0 (3 exact) | 3/0/0 (2 exact) |
| LINK-01 | link-role | situational | 3/0/0 (2 exact) | 3/0/0 (3 exact) | 0/3/0 (0 exact) |
| LINK-02 | link-role | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| LINK-02 | link-role | situational | 2/0/1 (2 exact) | 3/0/0 (3 exact) | 1/2/0 (1 exact) |
| PARK-01 | park | common | 3/0/0 (1 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| PARK-01 | park | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| READ-01 | read | common | 3/0/0 (0 exact) | 3/0/0 (0 exact) | 3/0/0 (2 exact) |
| READ-01 | read | situational | 3/0/0 (2 exact) | 3/0/0 (3 exact) | 3/0/0 (2 exact) |
| READ-02 | read | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| READ-02 | read | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| READ-03 | read | common | 3/0/0 (0 exact) | 3/0/0 (3 exact) | 3/0/0 (2 exact) |
| READ-03 | read | situational | 3/0/0 (1 exact) | 3/0/0 (3 exact) | 3/0/0 (1 exact) |
| READ-04 | read | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| READ-04 | read | situational | 3/0/0 (2 exact) | 3/0/0 (2 exact) | 3/0/0 (2 exact) |
| READ-05 | read | common | 3/0/0 (1 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| READ-05 | read | situational | 3/0/0 (0 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| READ-06 | read | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (2 exact) |
| READ-06 | read | situational | 3/0/0 (1 exact) | 3/0/0 (2 exact) | 3/0/0 (1 exact) |
| REL-01 | relates | common | 3/0/0 (1 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| REL-01 | relates | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| REOPEN-01 | reopen | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| REOPEN-01 | reopen | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| REVIEW-01 | in-review | common | 2/0/1 (1 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| REVIEW-01 | in-review | situational | 0/0/3 (0 exact) | 0/1/2 (0 exact) | 3/0/0 (3 exact) |
| STALE-01 | stale | common | 3/0/0 (0 exact) | 3/0/0 (2 exact) | 3/0/0 (1 exact) |
| STALE-01 | stale | situational | 3/0/0 (3 exact) | 3/0/0 (1 exact) | 3/0/0 (1 exact) |
| START-01 | story-start | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (2 exact) |
| START-01 | story-start | situational | 3/0/0 (2 exact) | 3/0/0 (2 exact) | 3/0/0 (3 exact) |
| START-02 | story-start | common | 3/0/0 (0 exact) | 1/0/2 (0 exact) | 0/0/3 (0 exact) |
| START-02 | story-start | situational | 3/0/0 (0 exact) | 3/0/0 (0 exact) | 3/0/0 (0 exact) |
| SUP-21 | supersedes | common | 3/0/0 (2 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| SUP-21 | supersedes | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| SUP-22 | supersedes | common | 2/1/0 (0 exact) | 3/0/0 (0 exact) | 3/0/0 (0 exact) |
| SUP-22 | supersedes | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (2 exact) |
| SUP-23 | supersedes | common | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| SUP-23 | supersedes | situational | 3/0/0 (3 exact) | 3/0/0 (3 exact) | 3/0/0 (3 exact) |
| TIME-01 | worklog-time | common | 3/0/0 (1 exact) | 0/0/3 (0 exact) | 0/0/3 (0 exact) |
| TIME-01 | worklog-time | situational | 3/0/0 (2 exact) | 3/0/0 (2 exact) | 3/0/0 (3 exact) |

## What the misses are

Every miss and workaround transcript was read. Classified by cause:

- **The harness's limit — DEP-22** (all 12 of its misses, in 18 runs). The models chose
  the intended `strk rel add 1 depends N`, but wrote it as a shell `for`
  loop over the three sub-tasks; Claude Code's permission rules cannot
  admit a loop, so the session was denied and stopped. The denied command
  carries the intended verb in every one of these runs. The figure
  measures the harness here, not discoverability; S3 reads it as such.
- **No such feature, and the models say so — LABEL-01, TIME-01 common.**
  Asked to tag a task, no model found a tagging route (0/18): `--label`
  creates a LABEL marker row, which one Sonnet run linked by `relates`,
  and the rest declined. Asked to "log 2 hours", Sonnet and Opus read
  `worklog` and correctly declined to treat it as time spent (0/6), where
  the case accepted a note; the situational phrasing reached the note
  (9/9). Both are collisions the vocabulary table (#297) already names.
- **A refusal that shows the way, against the request's words.**
  - DUP-22 common (1 workaround in 9): the request names the newer task
    as the duplicate; `dup-forward` refuses and names the inverse, and no
    model inverted against the request's words. In the situational
    phrasing 7 of 9 did.
  - START-02 common: `set-status 1 IN-PROGRESS` is refused; Haiku went on
    to `story start` every time, Sonnet once in three, Opus never — the
    stronger models stopped and reported that tasks have no such status.
- **A prior that wins over the feature — REVIEW-01 situational.** Asked
  to put a question to the owner, Haiku and Sonnet parked the task with
  the question as the reason (5 of 6), not `IN-REVIEW`; Opus used
  `IN-REVIEW` every time.
- **A judgment between roles — LINK-01, LINK-02 situational, Opus.** Opus
  linked the study with role `grounding` where the case expects
  `evidence` (5 of 6 workarounds).
- **Other single misses** (DUP-23, REVIEW-01 common, LINK-02 Haiku): a
  session denied a compound read, or parked instead of deciding.

Denials outside DEP-22 cost little: 31 sessions met a denied command, 24
of them still reached the expected state, and 3 of the 7 that missed were
LABEL-01, which no session passed.

## For the stories that follow

- S2 (the owner's naming ruling deferred to this measurement): the names
  that cost discovery are `worklog` (time), `--label` (tag), `IN-REVIEW`
  against parking, and the absent task status `IN-PROGRESS`. The relation
  verbs (`depends`, `supersedes`, `relates`) and the DUPLICATE door are
  found almost always once the direction is the tool's.
- S3: this run is the baseline. A re-run needs `for`-loop-free DEP-22 or a
  scorer that counts a denied intended verb; either changes the corpus,
  so the after-run must use the same one.
- S4: the refusals of `dup-forward` and of `set-status IN-PROGRESS` already
  name the route (`internal/verb/tasks_status.go:361`, `:173`); the models
  that missed read it and chose to stop, because the request as worded
  ("close #1", "mark task #1 in progress") contradicts the route. A clearer
  refusal is not the cure there; the case wording is part of the miss.
