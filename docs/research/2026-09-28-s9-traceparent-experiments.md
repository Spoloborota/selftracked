# Where the harness sets TRACEPARENT, and which span it names

Date: 2026-09-28. Task #371 of story S9 (telemetry epic). Input to the
record-shape options research (#372). Section 6 of
`docs/research/2026-09-28-trace-context-correlation.md` listed what had
not been exercised: only the main loop, one subagent and a nested `sh -c`
were measured there. This document runs the remaining cases.

Setup: Claude Code 2.1.283 on macOS, tracing on through the user
settings (`CLAUDE_CODE_ENABLE_TELEMETRY=1`,
`CLAUDE_CODE_ENHANCED_TELEMETRY_BETA=1`, `OTEL_TRACES_EXPORTER=otlp`),
spans exported to a local OTLP receiver that appends them to a JSONL
file. Each case prints `$TRACEPARENT` from the process under test; the
span id it carries is then looked up in the tail of the receiver's file
with the script in Appendix A, which prints span names, the parent chain
and which identifying attributes are present, never their values. Cases
that need other settings run headless (`claude -p --model haiku`) in a
scratch directory whose project settings attach one hook command to each
of `SessionStart`, `UserPromptSubmit`, `PreToolUse`, `PostToolUse` and
`Stop`, each printing the variable it received. Settings variants are
passed with `--settings`; headless runs start from an environment with
`TRACEPARENT` removed unless the case says otherwise. No identifier
appears below.

## 1. Results

| # | Case | `TRACEPARENT` | The span it names |
|---|---|---|---|
| 1 | Main-loop Bash call | set | that call's `claude_code.tool.execution`; parent `claude_code.tool` (`tool_name` Bash, `tool_use_id`) |
| 2 | Inside one call: `sh -c`, a `make` recipe, a Python `subprocess`, a git `pre-commit` hook under `git commit` | set, byte-identical to the call's in all four | the call's execution span |
| 3 | A child started with `env -i` | absent | - |
| 4 | Background Bash call (`run_in_background`) | set, its own | its own execution span, which **ended 23 ms after it started** while the command kept running for 3 s |
| 5 | A process that outlives its call (`( … ) &` in an ordinary call) | set, the call's | the call's execution span, which **ended about 20 s before** the process printed |
| 6 | Subagent, depth one | set | execution ← `claude_code.tool` Bash with `agent_id` ← execution ← `claude_code.tool` Agent with `subagent_type` |
| 7 | Subagent launched by a subagent, depth two | set | the Bash `claude_code.tool` span carries both `agent_id` and `parent_agent_id`; the chain passes through two Agent tool spans |
| 8 | `UserPromptSubmit`, `PreToolUse`, `PostToolUse`, `Stop` hook commands | set, one value for all four within a turn | the turn's `claude_code.interaction` span (no `tool_use_id`) - **not** the tool call a `PreToolUse` or `PostToolUse` hook is about |
| 9 | `SessionStart` hook, at start-up and on resume | absent | - |
| 10 | `SessionStart` hook fired by `/compact` | set | a `claude_code.interaction` span |
| 11 | Bash calls after `/compact`, in a resumed session | set | their own execution spans |
| 12 | `claude -p` started from inside a Bash call that has `TRACEPARENT` | set in the child's calls | the child session's interaction is parented under the calling Bash's execution span and keeps its trace id; the child's `SessionStart` hook inherits the outer value unchanged |
| 13 | Tracing off - any one of `CLAUDE_CODE_ENHANCED_TELEMETRY_BETA=0`, `OTEL_TRACES_EXPORTER=none`, `CLAUDE_CODE_ENABLE_TELEMETRY=0` | absent in every hook and call | no span of those runs reached the stream |
| 14 | OTLP endpoint unreachable | set | the spans never reached the stream, so the id cannot be joined |
| 15 | Custom `ANTHROPIC_BASE_URL` (a local forwarding proxy), no `CLAUDE_CODE_PROPAGATE_TRACEPARENT` | absent in every hook and call | the run's spans **were** exported to the local stream |
| 16 | The same with `CLAUDE_CODE_PROPAGATE_TRACEPARENT=1` | set | execution span; the model requests of this run carried a `traceparent` header to the proxy (2 of 2), those of the run without the variable none (0 of 2) |
| 17 | Sandbox enabled, unsandboxed fallback disallowed (a write to the home directory was blocked) | set | execution span |

The trace id is the interaction: every call of one user turn - the main
loop's and those of subagents at both depths - carried the same trace
id, and every headless turn (including each turn of a resumed session)
began a new one. The span id distinguishes the calls.

`OTEL_*` variables themselves are not in a Bash call's environment
(`env` inside a call lists none of the settings' `OTEL_*` entries), as
the monitoring page states: "Claude Code doesn't pass `OTEL_*`
environment variables to the subprocesses it spawns". A process under a
call can therefore not tell "tracing is off" from "tracing is on and
this is not a tool call"; only `TRACEPARENT`'s presence is visible.

## 2. What this means for the record and the join

- **The join is by id alone.** Cases 4 and 5 put a live process outside
  its span's time window by seconds. A rule that also requires the record
  to fall inside the span, as the time-window joins of the earlier
  documents did, would reject exactly the background and long-running
  commands; the id is exact without it.
- **One span, many records.** Case 2 gives every process of one call the
  same value, so every `strk` run in a compound command, a `make` target
  or a git hook maps to the one call. Tool call to record is one to many;
  the record's own `inv` fields (pid, ppid, start) order them.
- **Not every span is a tool call.** A record written from a hook
  command (case 8) or from the compaction's `SessionStart` (case 10)
  names an interaction span; the analysis must resolve the span's name
  and attribute such a record to the turn, not to a call. In this
  repository the correlation hook (`telemetry hook`) is not journalled
  (spec section 11.4), and the `SessionStart` hook's `strk` runs start
  without the variable except after compaction.
- **The trace id is worth keeping.** It groups the records of one turn,
  across subagents, without the stream; the span id alone needs the
  stream for that.
- **Absent does not mean broken.** The variable is missing when tracing
  is off (case 13), behind a custom base URL without the propagation
  switch (case 15), at session start-up (case 9), and under an
  environment-clearing wrapper (case 3). Present but unjoinable when the
  receiver is down (case 14). A coverage measure must count these
  separately from malformed values.
- **A raw id leaves the machine in one configuration.** With a custom
  base URL and the propagation switch, the same trace context is sent as
  a header to that gateway (case 16); an id recorded raw in an exported
  journal would match the gateway's logs. This bears on the raw-or-digest
  question of #372.

## 3. Not checked

- A Workflow agent: not run (a workflow needs the owner's explicit
  opt-in). Its agents are subagents to the harness; not measured.
- Hooks in an interactive session: hooks were measured headless only;
  the main loop's own hook commands were not instrumented.
- PowerShell on Windows, MCP server subprocesses, the status line
  command: not run.
- One call running `strk` twice is inferred from case 2 (identical value
  in four child processes), not run with `strk` itself, which does not
  record the variable yet.
- Behaviour on other Claude Code versions; the span schema is beta.

## Appendix A. The span lookup script

Run as `python3 spanlook.py SPANID [SPANID…]` after the spans have been
exported (the receiver writes a span when it ends: a lookup from inside
the same call finds nothing).

```python
#!/usr/bin/env python3
"""spanlook.py SPANID [SPANID...] - stream the tail of the OTel stream, describe each span and its parent chain.
Prints span names, parent chain names, and attribute KEYS plus a few safe values (tool_name, agent presence)."""
import json, os, sys
f = os.path.expanduser('~/.claude/otel/claude-otel.jsonl')
TAIL = int(os.environ.get('TAIL', 60_000_000))
spans = {}
with open(f, 'rb') as fh:
    size = os.path.getsize(f)
    fh.seek(max(0, size - TAIL))
    fh.readline()
    for line in fh:
        if b'"spanId"' not in line:
            continue
        try:
            body = json.loads(line).get('body') or {}
        except ValueError:
            continue
        for rs in body.get('resourceSpans', []):
            for ss in rs.get('scopeSpans', []):
                for sp in ss.get('spans', []):
                    at = {a['key']: list(a['value'].values())[0] if a['value'] else None for a in sp.get('attributes', [])}
                    spans[sp['spanId']] = (sp.get('name'), sp.get('parentSpanId'), sp.get('traceId'), at)
def desc(s):
    if s not in spans:
        return 'NOT FOUND'
    n, p, t, at = spans[s]
    keep = {k: at[k] for k in ('tool_name', 'subagent_type', 'hook_event', 'hook_name') if k in at}
    flags = {k: bool(at.get(k)) for k in ('tool_use_id', 'agent_id', 'parent_agent_id', 'session.id', 'full_command')}
    return f'{n} {keep} {flags}'
for s in sys.argv[1:]:
    chain, cur, depth = [], s, 0
    while cur and depth < 8:
        chain.append(desc(cur))
        cur = spans.get(cur, (None, None))[1]
        depth += 1
    print(s[:4] + '…', '\n   <- '.join(chain))
```

The headless hook command was `cat >/dev/null; echo "$TAG hook-$1
[$TRACEPARENT]" >> "$LOG"`, one entry per event in the scratch
directory's `.claude/settings.json`. The proxy of cases 15 and 16 was a
stdlib `http.server` that forwarded each request to the vendor's API
unchanged and logged only whether a `traceparent` header had arrived.
