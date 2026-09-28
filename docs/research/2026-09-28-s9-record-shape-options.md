# The trace-context record: shape and rules (options)

Date: 2026-09-28. Task #372 of story S9 (telemetry epic). The owner ruled
T1 with T3 of `docs/research/2026-09-28-trace-context-correlation.md`
the same day: "When `TRACEPARENT` is present and valid, the record's
`corr` group gains the trace id and the span id"
(`docs/research/2026-09-28-trace-context-correlation.md:94-96`), and the
S8 hook stays, so "Both fields may appear on one record"
(`:109-110`). This document settles how. Inputs: the experiments of
`docs/research/2026-09-28-s9-traceparent-experiments.md` (cited below
as "the experiments", with their case numbers), `docs/v0-spec.md` §6.1,
§11.4 and §14, the code under `internal/telemetry/`, and the W3C Trace
Context Recommendation (https://www.w3.org/TR/trace-context/).

## 1. Summary

| # | Question | Outcome | Answer |
|---|---|---|---|
| Q1 | Raw ids or digests | forced | `digest12` of each, as every other harness id in the record |
| Q2 | Group and key names | pre-answered, names by convention | `corr.trace` and `corr.span` |
| Q3 | Record the sampled flag | forced by "no reader" | no |
| Q4 | How a present but malformed value shows | forced by the allowlist rule | `env.TRACEPARENT` becomes an allowlisted presence boolean; no new marker |
| Q5 | Validation rule | forced by the W3C grammar | strict, no normalisation, bounded (section 2.5) |
| Q6 | `record_shape` | forced by §6.1's definition | 3 |
| Q7 | Interplay with `--x-corr` | pre-answered | independent keys, no precedence |
| Q8 | Which callers | forced by the general-contract principle and case 2 | every caller kind |
| Q9 | Which switch | forced by §11.4's reason for its switch | the journal's own; not the correlation switch |
| Q10 | §14 wording | follows Q1 | extend the one existing exception |
| Q11 | Status coverage line | forced by #377's stated input and the status read path | `claude_without_trace: D/T`, today's file; the two corr measures narrow to the hook's keys |
| Q12 | A coverage warning | **owner's call** | recommended: warn only when this process sees tracing and today's claude records carry none |
| Q13 | The analysis join rule | forced by the experiments and the accepted risk table | by id and session only, never by time; the span's name decides call or turn |

Twelve of the thirteen dissolve; Q12 is a value trade-off and goes to
the owner (section 3).

## 2. The questions

### 2.1 Q1 - raw or digest

- §14 says the journal's fields never carry "an environment variable's
  value" and names one exception, `--x-corr`, "which §6.1 records only
  as `corr`'s bounded values" (`docs/v0-spec.md:5014-5018`).
- The session key is digested for exactly this reason: "§14 forbids an
  environment variable's value in a record, and a session id is one"
  (`internal/telemetry/detect.go:97-98`), and S8's hook digests the
  harness ids "so no raw harness id reaches the command"
  (`internal/telemetry/detect.go:127-129`).
- The join stays exact: the analysis digests each span id it reads from
  the stream, as the measurement script of the accepted document already
  does for session ids (`docs/research/2026-09-28-trace-context-correlation.md:181-182`, `:228`).
  The join is also restricted to one session (Q13), so a 48-bit collision
  would have to fall among one session's spans: a few thousand, odds
  below one in ten million.
- A raw id can leave the machine: behind a custom base URL with the
  propagation switch the same trace context goes to the gateway as a
  header (experiments, case 16). A raw id in an exported journal would
  match that gateway's logs; a digest does not.
- Raw has no reader that needs it. Forced: `digest12`.

### 2.2 Q2 - group and names

The group is pre-answered by the ruling's text (`corr`,
`docs/research/2026-09-28-trace-context-correlation.md:95-96`). The
existing keys are bare nouns naming what the digest stands for - `call`
for the tool-use id, `turn` for the prompt id, `agent` for the agent id
(`docs/v0-spec.md:2886-2889`) - so the new ones are `trace` (the trace
id: one interaction, a user turn with all its subagents, experiments
section 1) and `span` (the span id: one tool call, or a turn for a
hook-written record, experiments cases 1 and 8). `trace_id`/`span_id`
would be the OpenTelemetry spelling of a raw id, which these are not.

### 2.3 Q3 - the sampled flag

Every observed value carried `01`. No analysis question reads the flag:
an unsampled span is not exported, which the join already counts as
"span not in the stream". The record carries what an analysis reads
(`docs/v0-spec.md:2917-2919`: "the journal records the *shape* of an
output ... never the output"). Not recorded.

### 2.4 Q4 - present but malformed

The package's own rule: "a variable the writer consults is a variable
whose PRESENCE the record states" (`internal/telemetry/detect.go:11-14`),
through the closed allowlist of names with a boolean presence
(`docs/v0-spec.md:2916-2917`). Reading `TRACEPARENT` therefore adds it
to the allowlist. Then every state is visible without a new marker:
`env.TRACEPARENT` false - absent; true with `corr.span` - valid; true
without it - rejected by Q5's rule. A separate `status: invalid` key
would restate the same fact twice.

### 2.5 Q5 - validation

The W3C grammar, applied as written, with the project's existing
strictness for `--x-corr` values (lowercase hex only, no repair,
`docs/v0-spec.md:4882-4883`):

- read at most 256 bytes; a longer value is rejected unread;
- version: two lowercase hex digits, `ff` invalid; version `00` is
  exactly 55 characters, four fields; a higher version needs at least
  the same four fields and ignores what follows (W3C §3.2.4,
  "Versioning of traceparent");
- trace id 32 and span id 16 lowercase hex characters, neither all zeros
  (W3C §3.2.2.3, §3.2.2.4); flags two lowercase hex digits, their value
  unread (Q3);
- no trimming, no case folding: an upper-case or space-padded value is
  rejected, as the W3C grammar has no production for it (`HEXDIGLC`).

Rejection is fail-open: it drops the two keys and changes nothing else
(§6.1: the journal never changes a verb's output or exit). `TRACESTATE`
is not read.

### 2.6 Q6 - `record_shape`

§6.1 defines the number as naming the stated shape: "**2** for the shape
stated here, a record without the field being shape 1"
(`docs/v0-spec.md:2879-2881`). Adding keys changes the shape stated
there. The one precedent of extending a shape without raising it was
taken before any record of that shape existed: the S8 amendment
"**extends shape 2 rather than raising it again**, so one implementation
commit moves the shape once"
(`openspec/changes/the-journal-record-names-its-shape/proposal.md:25-27`).
Shape 2 records exist now, so the shape moves to 3. It also answers the
analysis's first question about an old record: shape 2 means the binary
did not look for the variable; shape 3 without `corr.span` means it
looked and found none or a rejected one (Q4).

### 2.7 Q7 - interplay with `--x-corr`

Pre-answered by T3 (`docs/research/2026-09-28-trace-context-correlation.md:109-110`).
The two sources write disjoint keys; `corr` is present when either wrote
one. §6.1's "advisory fields, a caller being able to type the flag"
(`docs/v0-spec.md:2894`) holds for the new keys too - anyone can set the
variable - and Q13's session rule is what makes that harmless.

### 2.8 Q8 - which callers

The variable is a general OpenTelemetry carrier, not a Claude Code
signal (`docs/research/2026-09-28-trace-context-correlation.md:84-88`),
and the git hooks under a Bash `git commit` carry the calling tool's
span (experiments, case 2): their records, with caller `hook`, become
attributable to the call that committed. Recording only for caller
`claude` would drop exactly those. Every caller kind.

### 2.9 Q9 - which switch

§11.4's switch exists because the hook rewrites the agent's command:
permission rules, prompts and denials see the rewritten text
(`docs/v0-spec.md:4880-4892`). Reading an inherited variable rewrites
nothing and touches no permission; the session key, read the same way,
sits under the journal's own switches only. The trace-context keys
follow the journal's switches (`DO_NOT_TRACK`, `STRK_NO_JOURNAL`,
`telemetry off`), not the correlation switch.

### 2.10 Q10 - §14

The exception becomes: "except `--x-corr` and `TRACEPARENT`, which §6.1
records only as `corr`'s bounded values". The telemetry epic's
criterion 2 ("the journal never contains the instance salt or
environment values") stays true as worded, as it does for the session
key.

### 2.11 Q11 - the status line

- `telemetry status` reads today's day file only, "the journal is never
  read whole" (`internal/telemetry/observer.go:73-76`), and computes
  `corr_today` and `claude_without_corr` in one pass
  (`internal/telemetry/observer.go:98-124`, printed at
  `internal/verb/telemetry.go:143`, `:154`); a trace line costs nothing
  more in the same pass.
- #377's decision input is "the share of claude records carrying trace
  context against those carrying the hook's corr" (the task's note). If
  `corr`'s presence alone kept deciding the existing two measures, a
  traced record would count as hook-correlated and the comparison would
  be lost. So `corr_today` and `claude_without_corr` narrow to the
  hook's keys (`call`, `turn`, `agent`, `role`), and a new
  `claude_without_trace: D/T` counts today's `caller=claude` records
  without `corr.span`.
- `prime` does not read the journal (its notices come from the database,
  `internal/verb/prime.go:535-562`), and the SessionStart hook computes
  its warnings without it; the line lives in `status` only.

### 2.12 Q13 - the analysis join rule

For task #355, not the binary:

- join `corr.span` to `digest12` of each span id in the stream, and
  accept only when that span's `session.id` digests to the record's
  `sess.key` (the accepted risk table,
  `docs/research/2026-09-28-trace-context-correlation.md:127`); a value
  typed by hand or inherited from another session - the child
  `SessionStart` of experiments case 12 - is counted and not attributed;
- never require the record to fall inside the span's time window: a
  background call's span ends when it is backgrounded and a process can
  outlive its call (experiments, cases 4 and 5);
- resolve the span's name: `claude_code.tool.execution` is a tool call
  (its parent carries `tool_use_id`, `agent_id`, `parent_agent_id`);
  `claude_code.interaction` is a turn, written by a hook command
  (experiments, cases 8 and 10), attributed to the turn and never to a
  call;
- a call may have many records (experiments, case 2): order them by
  `inv.start` and `inv.pid`;
- report the unjoined with their reason: variable absent, rejected, span
  not in the stream (receiver down, unsampled), span of another session.

## 3. The question for the owner - Q12, a coverage warning

The earlier silent failure: correlation was switched on and for hours no
`claude` record carried it, and nothing said so
(`docs/research/2026-09-28-correlation-coverage-options.md:81-84`).
Q11 makes coverage visible to whoever runs `status`; Q12 asks whether
`status` also warns.

- **A - report only.** Nothing warns; the analysis and whoever reads
  `status` see the share. A machine without tracing reads 0 of N and is
  told nothing, correctly.
- **B - warn on a fixed share** (for instance below 90 %). Every adopter
  without tracing - tracing is off by default in the harness - would be
  warned on every `status`, forever.
- **C - warn on evidence** (recommended). A process under a traced tool
  call sees `TRACEPARENT` itself, while `OTEL_*` variables are withheld
  from it (experiments, section 1). So `status` warns only when its own
  environment carries a valid `TRACEPARENT`, today's file holds
  `caller=claude` records, and none of them carries `corr.span` - the
  exact state of the earlier failure. A machine without tracing never
  sees it; the cost is a few lines in `status`, which already reads the
  day file. It does not catch a partial loss (say half the records), and
  when `status` is run from a terminal rather than by an agent it has no
  evidence and stays silent.

## 4. Not checked

- The `env` allowlist's list of names in the spec's other sections
  (the amendment re-walks them).
- Whether any external reader of the journal keys on `record_shape == 2`;
  the only in-repository reader of records, `tail`, reads `cmd.verb`
  alone.
- Behaviour of other harnesses that may set the variable.
