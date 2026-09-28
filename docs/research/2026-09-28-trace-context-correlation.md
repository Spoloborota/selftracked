# Journal correlation through the harness's trace context

Date: 2026-09-28. Follow-up to
`docs/research/2026-09-28-correlation-coverage-options.md` (task #370).
The owner accepted that document's direction - join the journal with the
agent's side of each call - but asked, before a final decision, for
three things: why transcripts were given up before (an earlier telemetry
effort in a sibling project removed a large transcript-parsing stack in
favour of hooks and OpenTelemetry), whether compound commands can be
solved rather than worked around, and how the architectural risks named
at the end of that session are handled. This document answers them and
replaces section 4's recommendation of the earlier one.

Numbers come from Appendix A and from the earlier document's Appendix A,
run on 2026-09-28 over this repository's journal, its transcripts and
the local OpenTelemetry stream the owner's machine already receives.
Counts that include 2026-09-28 change while sessions run; a same-day
re-run moved them by a few dozen, in either direction, without changing
any percentage stated.

## 1. Transcripts: why they are not a foundation

- **The vendor says so.** "The entry format is internal to Claude Code
  and changes between versions, so scripts that parse these files
  directly can break on any release. To build on session data, use
  `/export` or the script interfaces instead." (code.claude.com, "Manage
  sessions", "Where transcripts are stored").
- **The sibling project's record.** Its removal (2026-09-10) followed
  wrong numbers rather than a recorded format change: token totals read
  from a subagent's result were the last request's usage, 25-40 times
  below the run's sum, and its reader skipped every subagent record and
  reported zero instead of "not measured". Its standing lessons carry
  over: an unmeasured value is `n/a`, never `0`; one writer and one
  reader per quantity; join on documented identifiers.
- **Consequence here.** A transcript can enrich a record already joined
  by a documented key, and must fail soft to `n/a`; it must not be the
  join itself. The earlier document's O4 used transcripts as the join,
  so it is demoted to history (section 4).

## 2. The harness already hands every command its call identity

- **Documented.** "When tracing is active, Bash and PowerShell
  subprocesses automatically inherit a `TRACEPARENT` environment
  variable containing the W3C trace context of the active tool execution
  span." (code.claude.com, "Monitoring", "Traces (beta)"). Tracing is
  active with `CLAUDE_CODE_ENABLE_TELEMETRY=1`,
  `CLAUDE_CODE_ENHANCED_TELEMETRY_BETA=1` and an `OTEL_TRACES_EXPORTER`;
  behind a custom `ANTHROPIC_BASE_URL` it also needs
  `CLAUDE_CODE_PROPAGATE_TRACEPARENT=1` (same page).
- **Measured on this machine**, where all three are set:
  - the span id in `TRACEPARENT` is the `claude_code.tool.execution`
    span of that very Bash call, which carries its `tool_use_id`; the
    parent `claude_code.tool` span carries `agent_id` and
    `parent_agent_id`;
  - it changes on every call, is set inside a subagent's Bash call (whose
    parent span names that subagent), and a nested `sh -c` inherits it
    unchanged. By ordinary environment inheritance every process a call
    starts - a compound command's parts, a loop, `make`, a Python
    `subprocess`, a git hook under `git commit` - carries its call's
    identity; only the `sh -c` case was exercised.
- **So compound commands stop mattering.** A binary that records
  `TRACEPARENT` attributes every invocation to its tool call exactly,
  with no hook, no command rewrite and no permission-rule contact - the
  three costs S8's design paid (`docs/research/2026-09-17-s8-injection-mechanism.md:50-55`,
  `:82-83`) and the 1.2 % coverage it got.
- **The stream to join against is complete.** 18 037 of the 18 055 Bash
  calls in this repository's transcripts since 2026-09-08 (99.9 %) are
  present as `claude_code.tool` spans in the local stream; 14 640 of
  those spans carry `agent_id`.
- **What the stream gives per call:** `tool_use_id` ("so you can join
  the span to those records", same page), `agent_id`, `parent_agent_id`,
  `prompt.id` on the `tool_result` and `tool_decision` events, the
  turn's `user_prompt` event; `full_command` and `subagent_type` only
  with `OTEL_LOG_TOOL_DETAILS=1`, prompt text only with
  `OTEL_LOG_USER_PROMPTS=1` (both unset here: prompts arrive as
  `<REDACTED>`). The Bash tool's `description` - the agent's own words
  for what the call is for - is in no OTel attribute; it exists only in
  the transcript and in the PreToolUse hook payload.
- **Without the variable** (records written before a change), a time
  window against execution spans is weak: of 2930 `claude` records since
  2026-09-08, 1728 match one span (59.0 %), 817 several (27.9 %), 385
  none (13.1 %), against 75.2 % text-confirmed for the transcript join.

Generality: the environment carrier is an OpenTelemetry specification at
release-candidate status (opentelemetry.io, "Environment Variables as
Context Propagation Carriers"); `otel-cli` and the Jenkins OpenTelemetry
plugin read or set it; among agent harnesses only Claude Code documents
setting it. The format is W3C Trace Context
(`version-traceid-parentid-flags`, lowercase hex, all-zero ids invalid),
a few lines to validate with the standard library.

## 3. Options

**T1 - the binary records the trace context it is given.** When
`TRACEPARENT` is present and valid, the record's `corr` group gains the
trace id and the span id. Analysis joins the span id to the OTel stream
exactly, then reaches `tool_use_id`, the agent, the turn, and - by
`tool_use_id`, still exact - the transcript's `description` as optional
enrichment that degrades to `n/a`. Cost: one full amendment (section 6.1
`corr`; section 14, because today the journal's fields never carry
"an environment variable's value", `docs/v0-spec.md:5014-5015`), the code, a
FULL critic round. Reach: every `strk` run under a Claude Code call with
tracing on; nothing where tracing is off.

**T2 - T1 and retire the S8 hook.** Removes the hook, the hidden flag
and the permission caveats in one amendment. The hook's only remaining
value would be adopters who run without tracing, where it covers ~1 %.

**T3 - T1 and keep the S8 hook as it is.** Both fields may appear on one
record; nothing breaks. Retirement is decided after T1 has data.

**History (unchanged need).** Records from before T1 can only be joined
by time; the transcript text join of the earlier document (75.2 %
confirmed, ambiguity excluded) stays the best route for them, under
section 1's rule: one analysis, results labelled with their basis, no
code kept.

**Machine settings (owner's, not the product's).** `OTEL_LOG_TOOL_DETAILS=1`
adds the full command and the subagent type to the local stream;
`OTEL_LOG_USER_PROMPTS=1` adds the prompt text. Both only widen what the
local receiver writes to disk.

## 4. The earlier session's risks, and new ones

| Risk | Handling under T1 |
|---|---|
| A caller can type `--x-corr` by hand (`docs/v0-spec.md:2894`); one hand-typed record exists | A trace id is accepted by the analysis only when its span exists in the stream for the same session; a forged or stale value is detected, not trusted |
| Transcript format is undocumented | The join uses documented identifiers; transcripts are enrichment only, `n/a` on failure |
| Low coverage is silent (`claude_without_corr` has no threshold) | Coverage becomes measurable per record (trace context present or not) and is reported in the analysis; a status threshold is a separate small change |
| New: traces are beta | The attribute tables are documented with version notes; a change would surface as unmatched span ids, which the analysis counts |
| New: the receiver is local and fail-open | Measured loss 0.1 % of Bash calls since 2026-09-08 |
| New: the stream has no retention | 2.5 GB since 2026-09-08 in 256 MB rotated files, none deleted; a retention rule is the owner's |

## 5. Recommendation

T1 with T3: record the trace context, keep the hook until T1's data
shows whether it still adds anything. The analysis #355 then has an
exact source from the day T1 lands, and the history route for the
records before it. Turning on `OTEL_LOG_TOOL_DETAILS` makes the stream
hold the full command, which the journal refuses to store for a
successful call; that is worth it for the "what did the agent type"
question and is the owner's call.

## 6. Not checked

- Whether `TRACEPARENT` is set when the Bash tool runs in the sandbox or
  in background mode; whether PowerShell behaves the same on Windows.
- Other harnesses: absence of documentation, not a measured negative.
- Depth-two subagents: `parent_agent_id` is documented, not exercised
  here.
- Whether the beta span schema changed across releases before
  2026-09-08; the stream on this machine starts that day.

## Appendix A. The OTel measurement script

Run as `python3 otel_measures.py <repo> <transcript-dir> <otel-dir>`.

```python
#!/usr/bin/env python3
"""OTel-side measurements (2026-09-28).

Usage: otel_measures.py REPO TRANSCRIPT_DIR OTEL_DIR
  REPO            the repository root (its .selftracked/journal/ is read)
  TRANSCRIPT_DIR  the harness's per-project transcript directory for REPO
  OTEL_DIR        the directory of a local OTLP receiver's JSONL files

Prints aggregates only; reads, never writes.
"""
import collections
import datetime as dt
import glob
import gzip
import hashlib
import json
import sys

REPO, TDIR, ODIR = sys.argv[1:4]
SINCE = '2026-09-08'


def d12(s):
    return hashlib.sha256(s.encode()).hexdigest()[:12]


def ts(s):
    return dt.datetime.fromisoformat(s.replace('Z', '+00:00')).timestamp()


# Bash tool calls in this repository's transcripts
sessions, t_ids = set(), set()
for f in glob.glob(TDIR + '/**/*.jsonl', recursive=True):
    for line in open(f, errors='replace'):
        if '"tool_use"' not in line:
            continue
        try:
            m = json.loads(line)
        except ValueError:
            continue
        content = (m.get('message') or {}).get('content') if isinstance(m.get('message'), dict) else None
        if not isinstance(content, list):
            continue
        for b in content:
            if isinstance(b, dict) and b.get('type') == 'tool_use' and b.get('name') == 'Bash' \
                    and m.get('timestamp', '') >= SINCE:
                t_ids.add(b['id'])
                sessions.add(m.get('sessionId'))

# Bash tool spans and their execution spans in the OTel stream
bash_spans, subagent_spans, execs = set(), 0, {}
for f in sorted(glob.glob(ODIR + '/*.jsonl')):
    for line in open(f, 'rb'):
        if b'claude_code.tool' not in line:
            continue
        try:
            body = json.loads(line).get('body') or {}
        except ValueError:
            continue
        for rs in body.get('resourceSpans', []):
            for ss in rs.get('scopeSpans', []):
                for sp in ss.get('spans', []):
                    at = {a['key']: list(a['value'].values())[0] for a in sp.get('attributes', [])}
                    u = at.get('tool_use_id')
                    if sp.get('name') == 'claude_code.tool' and at.get('tool_name') == 'Bash' \
                            and at.get('session.id') in sessions and u not in bash_spans:
                        bash_spans.add(u)
                        subagent_spans += bool(at.get('agent_id'))
                    elif sp.get('name') == 'claude_code.tool.execution' and u:
                        execs[u] = (d12(at.get('session.id', '')), int(sp['startTimeUnixNano']) / 1e9,
                                    int(sp['endTimeUnixNano']) / 1e9)

print('## OTel completeness for this repository, Bash calls since', SINCE)
print('  transcript Bash calls                ', len(t_ids))
print('  of which found as OTel Bash spans    ', len(t_ids & bash_spans))
print('  OTel Bash spans carrying agent_id    ', subagent_spans)

# Time-window join of journal records to Bash execution spans (no command text)
by_sess = collections.defaultdict(list)
for u, (s, a, b) in execs.items():
    if u in bash_spans:
        by_sess[s].append((a, b))
join = collections.Counter()
for f in sorted(glob.glob(REPO + '/.selftracked/journal/*.jsonl*')):
    op = gzip.open if f.endswith('.gz') else open
    for line in op(f, 'rt'):
        try:
            r = json.loads(line)
        except ValueError:
            continue
        if r['caller'].get('kind') != 'claude' or r['inv']['start'] < SINCE:
            continue
        join['claude records'] += 1
        s = ts(r['inv']['start'])
        e = s + (r['inv'].get('duration_ms') or 0) / 1000.0
        n = sum(1 for a, b in by_sess.get(r['sess'].get('key'), []) if a - 1 <= s and e <= b + 1)
        join['unique' if n == 1 else 'none' if n == 0 else 'ambiguous'] += 1
print('## time-window join, journal to OTel Bash execution spans')
for k in sorted(join):
    print(f'  {k:37} {join[k]}')
```
