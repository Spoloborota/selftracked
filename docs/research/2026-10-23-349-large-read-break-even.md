# The large-read break-even (#349, step 2)

Date: 2026-10-23. Scope: the same sessions as
`docs/research/2026-10-12-regime-measurements-283-348-349.md` (this
repository's main-loop sessions whose transcript was modified on or after
2026-09-27): 45 sessions with priced depth-1 spawns, 695 such spawns, 271
of them of class research, other or explore. Main-loop models: Opus 5.5 in
394 spawns, Fable 5.1 in 301. Prices: the user-level metrics script's
tariff table (Anthropic list prices, snapshot 2026-09-25; Opus 5.5 cache
read 0.20 and 1-hour cache write 8.00 USD per million tokens). Tokens of a
read are its characters divided by four, an estimate.

## 1. Answer

The cost break-even of case (c) is not a read size, under the model of
section 2, whose inline side is a counterfactual. Delegating a read
costs less than reading inline as soon as the main loop would need about
two to three turns of its own to do the read (a median of 1.8 to 3.3
turns in every read-size band, the break-even table in section 3),
because each main-loop turn re-reads a context whose median is 166K to
460K tokens. The read's size moves the break-even
little. The main loop reopens a small part of what a subagent read: 28%
of the characters for reads under 10K tokens, falling to 6% at 40K-80K
(the reopened-share table in section 3). The
coarse 2026-10-12 signal (a spawn with at least one reopened path, 70% to
72%) overstated it. On cost alone the measurements do not support a
threshold of 20-30K tokens. Whether the clause should change is the
owner's question, because the regime is the owner's ruling; the clause's
other grounds (the lossy boundary, the cost of reading twice) are about
quality and are not measured here.

## 2. Method

For every depth-1 spawn with a priced subagent transcript:

- **R**, the read: the characters of every tool result in the subagent's
  transcript, divided by four.
- **f**, the reopened share: the characters of the subagent's file reads
  (Read, and `cat`/`sed`/`head`/`tail`/`less`/`more` in Bash, the metrics
  script's read pattern) whose path the main loop reads again after the
  spawn and before the next compaction, divided by all the subagent's
  tool-result characters. A Bash result naming several paths is split
  evenly between them.
- **C**, the main loop's context at the spawn: the prompt tokens of the
  main-loop turn that made the spawn.
- **T**, the turns that carry it: main-loop turns after the spawn and
  before the next compaction or the session's end.
- **Delegated cost**, observed: the subagent's own cost, plus the brief
  (main-loop output, then carried), the report and the reopened part fR
  (carried), plus two main-loop turns that re-read C (the spawn and the
  report's arrival). Carrying one token costs one 1-hour cache write plus
  T cache reads at the main loop's price.
- **Inline cost**, counterfactual: R carried for T turns, plus k extra
  main-loop turns to do the read, each re-reading C plus half of R. **k\***
  is the k at which the two costs are equal. A negative k\* means the
  delegation is cheaper even if the main loop needed no extra turn.

## 3. Results

Reopened share by read size (research, other and explore spawns):

| read R (tokens) | spawns | f, weighted by R |
|---|---|---|
| under 10K | 108 | 0.28 |
| 10K-20K | 93 | 0.20 |
| 20K-40K | 45 | 0.13 |
| 40K-80K | 22 | 0.06 |
| 80K and more | 3 | 0.00 |

Break-even turns k\* by read size:

| read R (tokens) | spawns | k\* median (p25 / p75) | cheaper with no inline turn | subagent turns, median | C median |
|---|---|---|---|---|---|
| under 10K | 108 | 3.0 (2.2 / 3.8) | 2 | 7 | 265K |
| 10K-20K | 93 | 1.8 (-0.8 / 3.5) | 28 | 12 | 258K |
| 20K-40K | 45 | 1.9 (-4.5 / 6.1) | 18 | 18 | 166K |
| 40K-80K | 22 | 2.9 (-2.2 / 29.8) | 7 | 33 | 300K |
| 80K and more | 3 | 3.3 (1.3 / 3.9) | 0 | 39 | 460K |

With an Opus 5.5 main loop alone the medians are 3.2, 1.8, 2.0 and 2.1
for the first four bands (51, 51, 32 and 14 spawns); with Fable 2.8, 1.7,
0.4 and 29.9 (57, 42, 13 and 8).

The subagent itself took a median of 7 to 39 turns, so a main loop that
needed half of them would pass the median break-even in every band, and
a fifth of them in every band from 10K tokens up. The spread is wide (a
p75 of 29.8 at 40K-80K) and the bands above 40K tokens are thin. Of
the 70 case (c)-shaped spawns of the 2026-10-12 table (research, other or
explore, reading at least 80,000 characters), 20 sessions, the reopened
share is 0.09 weighted.

## 4. Not checked

- How many turns an inline read would take. It is a counterfactual; the
  main loop may batch reads more tightly than a fresh subagent does.
- An inline read also brings the next compaction forward. That raises the
  inline cost and is left out, so the inline side is understated.
- Quality: whether the main loop decides better with the material in its
  own context, and what a lossy report costs in a redo. Not measured.
- Token counts are characters divided by four, and the prices are a
  snapshot.
- Whether f is the right measure of reading twice: a path reopened for an
  edit, not a re-read, counts as reopened. f is also understated: Grep
  and Glob results stay in its denominator but never in its numerator,
  and paths are matched as exact strings, so a relative and an absolute
  spelling of one file do not match.
- A session is priced at its most frequent main-loop model, so a session
  that changed models uses one rate.
- No new sessions were run. The battery the task names was conditional
  on fewer than 10 case (c) spawns, and 70 were observed.
