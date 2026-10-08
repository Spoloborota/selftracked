# #355: second journal analysis, joined to the trace stream

Date: 2026-10-08. Task #355, epic `telemetry`, story S10: the telemetry
epic's usage questions (guessed syntax, dead verbs, workarounds) over the
records that carry trace context, now with the per-agent and per-turn
views the join enables. The first analysis
(`docs/research/2026-09-14-journal-first-analysis.md`) ran before record
shape 2 and before any correlation. Method: read-only, Python's standard
library over the journal and over an extract of the machine's local
OpenTelemetry stream; no tracker write, nothing opened the tracker
database. The scripts are in Appendix A. Only aggregates and argv shapes
appear below.

## 1. Data and join

- **Record set** — #377's: every journal record from 2026-09-28T10:40:51Z
  (the S9 commit) to 2026-10-08T19:46:45Z, ten UTC days, 7782 records:
  2298 `caller=claude`, 5484 `caller=hook`. 4406 of the hook records are
  the version gate's `--version` call (`<help>`, marked `caller=hook`
  from 2026-10-03; see section 6); all agent views below exclude hook
  records.
- **Join rule** — a record's `corr.span` equals `digest12` of a span id in
  the stream and its `corr.trace` equals `digest12` of that span's trace
  id; the span must be a `claude_code.tool.execution`. Its parent
  `claude_code.tool` span gives the tool-use id and, for a subagent, the
  agent id; the nearest ancestor `claude_code.tool` span carrying
  `subagent_type` gives the agent's type. The tool-use id reaches the
  stream's `tool_result` event, which carries the prompt id (the turn) and
  the full command. The parent must be a Bash call; a record under any
  other tool's span is not an agent's command.
- **Coverage** — 2042 of 2298 agent records (88.9 %) join exactly to a
  Bash call. Not joined: 243 records, all `<help>` on 2026-10-03 between
  08:29 and 09:58 UTC, sit under a subagent launch's span (183) or an
  interaction span (60) — version-gate calls that carried no hook mark
  in that window (two marked gate records fall inside it, and one session
  holds unmarked gate records before 10:00 and marked ones after; which
  hook ran them was not identified); 7 carry no trace context (bare `<help>` calls
  without `TRACEPARENT`); 6 found no span (the exporter had not flushed).
  No trace id mismatched. These 243 are hook traffic recorded as the
  agent's, and every view below leaves them out.
- **The confound** stays the first analysis's: this repository develops
  the tool, so the agents include ones testing it. The `<help>` burst of
  2026-10-01 (219 Bash-hosted agent records) falls in the help redesign's
  implementation and holds the help-topic test loop of section 3; most of
  its commands are cut short in the stream, so it was not checked call by
  call.

## 2. Who calls the tracker

| Agent | Records | Usage refusals |
|---|---|---|
| main loop | 1274 | 22 (1.7 %) |
| `ws-fork-researcher` | 370 | 7 |
| `ws-verifier` | 308 | 9 |
| `general-purpose` | 88 | 0 |
| `critic-ledger:verifier` | 2 | 0 |
| subagents together | 768 | 16 (2.1 %) |

Every other refusal code is rare: `not-found` 6 (4 from subagents),
`constraint` 3, `verify` 2, all from calls that were well formed.

**Per turn.** 213 user turns ran `strk` at least once: median 4 calls a
turn, 90th percentile 22, most 142. **Per tool call.** 651 Bash calls ran
`strk`; 293 of them (45 %) ran it two or more times.

## 3. Guessed syntax

38 agent records are `usage` refusals, in 14 of 34 sessions. By class:

| Class | Refusals | Sessions | Shapes |
|---|---|---|---|
| `list --story`, a filter that does not exist | 6 | 5 | `list --epic E --story S4` |
| a story or epic named the wrong way | 7 | 7 | `show S3`, `show S9 --epic E`, `show <slug>`, `story show E S3` |
| a story status passed to `list --status` | 6 | 2 | `READY`, `PLANNED`, `IN-PROGRESS`, `BLOCKED`, `PARKED` (five in one researcher's sweep) |
| a flag of another verb | 3 | 3 | `story unblock --reason` (the flag is `--resolution`) ×2, `edit --story` before schema 3 |
| a two-level verb without its subverb | 3 | 3 | `worklog`, `epic`, `epic ls` |
| other | 13 | 5 | help topics a test loop passed as one quoted token ×9; `help add` ×2; `help story create`; `show --json 421` |

What the same session's next agent call was, after a refusal: the same
verb succeeding 12 times, the same verb failing again 8 times (4 at
exit 1, 4 at exit 2), another verb 17 times, none once.

The first three classes are the ones #279 names
(`docs/research/2026-10-08-279-contract-delivery-after-the-plugin.md`,
section 2) and they persist across the main loop and two subagent types:
19 of the 29 refusals outside the help test loop. Each refusal's message
already names the right form (`an epic is epic:SLUG and a story is
epic:SLUG/SID`; `--status takes one of: …`); the cost is the extra call,
not a dead end.

## 4. The surface nobody used

Registered (verb, sub) pairs with no successful agent call in the window
(the root page lists 57): `stale`, `rel cycles`, `criteria add`, `met`,
`check`, `edit`, `epic create`, `activate`, `pause`, `dissolve`, `close`,
`paths set`, `move`, `rel rm`, `reopen`, `story dissolve`, `unlink`,
`telemetry on`, `off`, `path`, `clear`, `tail`, `dump`, `import`, `load`.
Hooks ran `stale` and `dump`; the rest ran for nobody. Most are
lifecycle verbs whose occasion did not arise in ten days (no epic was
created or closed); the window cannot call them dead.

Most used: `show` 1043, `<help>` 327 (see section 1), `edit` 121, `list`
106, `create` 95, `rel tree` 81, `set-status` 48, `prime` 48,
`epic show` 42, `verify` 34. 349 joined agent records are help or
version calls.

## 5. Working around the verbs

- **Output trimmed after the fact.** In the 651 Bash calls, a `strk`
  call is piped into `head` 181 times, `python3` 87, `grep` 81, `cut` 43,
  `sed` 34; `show` is the piped verb 310 times. Agents cut a long `show`
  to its first lines or parse `--json` with a script.
- **Tracker files read directly.** Across 11,734 Bash calls of these
  sessions (every call the stream held for them at the extract,
  2026-10-08T22:20Z, so later calls of a still-running session move these
  counts slightly on a rerun): `grep` and friends over the dump 94 times, `git log`, `show`
  or `diff` of the dump 72, `STATE.md` read 109, the journal files 33
  (patterns in Appendix A).
  Every agent type does it, critics included. The dump reads are mostly
  counts and lookups the read verbs do not offer — rows of one table,
  every story across epics, a row by id — and diffs of the dump in a
  reviewed commit, which no verb shows. Reading `STATE.md` is sanctioned
  by the working contract.
- **Session start.** The plugin's SessionStart hook runs `prime` for the
  agent; the first agent call of a session was `show` in 11 of 34
  sessions, `prime` in 9, `<help>` in 7.

## 6. What the journal itself misses

- **The help topic is not recorded.** `strk help create` is recorded as
  verb `<help>` with no positional, so the journal alone cannot say
  which help pages agents read; the topic is visible only in the stream's
  command text.
- **The gate's own call is more than half of the journal's records**
  in this window (4406 of 7782). It is marked `caller=hook` and filtered by one
  predicate; it costs no cap headroom (the busiest day reached 18 % of
  the 8 MiB per-file cap). Left as is: a separate risk check found the
  harm cosmetic.

## 7. What this means for the dependants

- **#279** (verb syntax delivery): the classes in section 3's first three
  rows are the ones a binary-side cure would remove — a `list --story`
  filter now that tasks carry their story (schema 3), a reference parser
  that accepts a bare story id when one epic is in scope or names the
  exact `epic:SLUG/SID` it would mean, and a `list --status` refusal that
  says the value is a story status and points at `epic show`. Each is a
  candidate, not a decision.
- **#480** (schema review, class F9): sections 3 and 5 are its evidence —
  the story is the unit agents reach for (`list --story`, `show S3`,
  `story show`), and counts and cross-epic story lists are read from the
  dump because no verb gives them.

## 8. Not checked

- Other repositories; the confound of section 1.
- Whether a refusal was followed by the call the agent meant: only the
  next record's verb and exit were compared.
- The workaround patterns are matched by regular expression over the
  command text; a read inside a script file is not seen.
- Turns are counted by the `tool_result` event's prompt id; a call whose
  event was not exported is missing from the per-turn view.

## Appendix A. Scripts

Extract (run once over the stream files written since 2026-09-28):
`python3 -I extract.py <journal-dir> <out.jsonl> <stream files…>`. It keeps
only spans and events of sessions whose `digest12` appears in the journal,
and drops identity attributes.

```python
import sys, json, gzip, glob, os, hashlib
J, OUT, files = sys.argv[1], sys.argv[2], sys.argv[3:]
d12 = lambda s: hashlib.sha256(s.encode()).hexdigest()[:12]
keys = set()
for f in glob.glob(os.path.join(J, '2026-*.jsonl*')):
    op = gzip.open if f.endswith('.gz') else open
    for l in op(f, 'rt'):
        try: r = json.loads(l)
        except Exception: continue
        if r.get('time', '') >= '2026-09-28T10:40:51Z' and r.get('sess', {}).get('key'):
            keys.add(r['sess']['key'])
def attrs(lst):
    return {x['key']: next(iter(x.get('value', {}).values()), None) for x in lst or []}
KEEP = {'session.id', 'tool_use_id', 'agent_id', 'parent_agent_id', 'subagent_type', 'tool_name', 'full_command'}
with open(OUT, 'w') as o:
    for f in files:
        for l in open(f):
            try: d = json.loads(l)
            except Exception: continue
            b = d.get('body', {})
            for rs in b.get('resourceSpans', []):
                for ss in rs.get('scopeSpans', []):
                    for sp in ss.get('spans', []):
                        a = attrs(sp.get('attributes'))
                        if a.get('session.id') and d12(a['session.id']) not in keys: continue
                        o.write(json.dumps({'t': 'span', 'id': sp['spanId'], 'parent': sp.get('parentSpanId'),
                            'trace': sp['traceId'], 'name': sp['name'], 'a': {k: v for k, v in a.items() if k in KEEP}}) + '\n')
            for rl in b.get('resourceLogs', []):
                for sl in rl.get('scopeLogs', []):
                    for r in sl.get('logRecords', []):
                        a = attrs(r.get('attributes'))
                        if not a.get('session.id') or d12(a['session.id']) not in keys: continue
                        if a.get('event.name') == 'tool_result' and a.get('tool_name') in ('Bash', 'Agent', 'Task'):
                            o.write(json.dumps({'t': 'tool', 'tool': a['tool_name'], 'tool_use_id': a.get('tool_use_id'),
                                'session': d12(a['session.id']), 'prompt': a.get('prompt.id'), 'input': a.get('tool_input')}) + '\n')
```

Join and role, an excerpt of the analysis script (`journal_records` reads
every `invocation` record of the day files; the counts of sections 2-5
are computed over `joined`):

```python
SINCE, UNTIL = '2026-09-28T10:40:51Z', '2026-10-08T19:46:45Z'
recs = [r for r in journal_records(J) if SINCE <= r['time'] <= UNTIL]   # msg == 'invocation'
spans = {r['id']: r for r in stream if r['t'] == 'span'}
tools = {r['tool_use_id']: r for r in stream if r['t'] == 'tool'}
by_d = {d12(i): s for i, s in spans.items()}
def role(ex):
    tool = spans.get(ex['parent'])
    if not tool['a'].get('agent_id'): return 'main', tool
    cur = tool
    while (p := spans.get(cur['parent'])):
        if p['name'] == 'claude_code.tool' and p['a'].get('subagent_type'): return p['a']['subagent_type'], tool
        cur = p
    return 'subagent:unknown', tool
joined = []
for r in recs:
    if r['caller']['kind'] != 'claude': continue
    s = by_d.get((r.get('corr') or {}).get('span'))
    if s and d12(s['trace']) == r['corr']['trace'] and s['name'] == 'claude_code.tool.execution':
        rl, tool = role(s)
        if tool['a'].get('tool_name') == 'Bash':
            joined.append((r, rl, tool, tools.get(tool['a'].get('tool_use_id'), {})))
```

Section 3's "next call" is the next record of `joined` in the same
session, ordered by `inv.start` then `inv.pid`. Section 5's patterns: a
pipe counts per match, a read once per Bash call. The pipes are matched in
the `full_command`
attribute of a joined call's `claude_code.tool` span, which is complete;
the reads in the `command` of every Bash `tool_result` event of the 34
sessions, whose text the stream cuts short in 3040 of the 13,565 Bash
calls whose span and event both reached the extract, so
the read counts are lower bounds:

```python
PIPE = r'\bstrk\s+([a-z-]+)(?:\s+([a-z-]+))?[^|;&\n]*\|\s*([A-Za-z0-9_./-]+)'   # counted per match, by the piped command's basename
READS = {'dump': r'(cat|grep|sed|awk|head|tail|rg|less)\b[^|;&\n]*dump\.sql',
         'dump history': r'git (log|show|diff)[^|;&\n]*dump\.sql',
         'STATE.md': r'(cat|grep|sed|head|tail)\b[^|;&\n]*STATE\.md',
         'journal': r'\.selftracked/journal'}
```
