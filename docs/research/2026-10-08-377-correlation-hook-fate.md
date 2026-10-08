# #377: the fate of the S8 correlation hook, measured against ten days of trace context

Date: 2026-10-08. Task #377 asks whether the S8 hook - the PreToolUse
handler that rewrites a simple `strk` command to carry `--x-corr`
(`docs/v0-spec.md:5532-5534`) - stays as a fallback for sessions without
tracing, or is retired by an amendment, once story S9's trace-context
records exist. The owner's ruling of 2026-09-28 kept it until then
(option T3, `docs/research/2026-09-28-trace-context-correlation.md:109-110`).
This document measures what the hook added over the records written
since S9 landed and lays out the options. Nothing is changed by it.

## 1. Data

The repository's own journal (`.selftracked/journal/`, untracked), every
`invocation` record from 2026-09-28T10:40:51Z (the S9 commit) to
2026-10-08T19:46:45Z: 7782 records on 10 distinct UTC days, all of record
shape 3. The correlation switch was on throughout (the per-repository
marker, set 2026-09-27). The script is in Appendix A; it prints
aggregates only.

| Caller | Records | With trace context (`corr.span`) | With the hook's keys (`call`, `turn`, `agent`, `role`, `role_key`) |
|---|---|---|---|
| `claude` | 2298 | 2291 (99.7 %) | 2 (0.09 %) |
| `hook` | 5484 | 5403 | 0 |

- **The 7 `claude` records without trace context** are all bare
  `<help>` calls whose `env.TRACEPARENT` is false (5 on 2026-09-28, 2 on
  2026-10-03). Every `claude` record whose process carried the variable
  carries the trace context, as the first data point on #377 found for a
  single day.
- **The 2 records with the hook's keys** (2026-10-01T13:31:40Z, `prime`
  and `show`, keys `call` and `turn`) carry `corr.span` and `corr.trace`
  as well. Neither is a record the trace context missed.
- **No session went without tracing.** All 34 session keys among the
  `claude` records have at least one record with trace context.
- **Before S9**, over the whole journal, 3 records carry the hook's keys
  (one typed by hand during S8's implementation, two from deliberate
  simple calls; `docs/research/2026-09-28-correlation-coverage-options.md:129-132`).
- **No PermissionRequest was counted.** The hook's PermissionRequest half
  writes a counter file into `.selftracked/journal/`; none exists there
  on 2026-10-08.

The hook's coverage here (0.09 %) is below the 1.2 % its own rule would
reach over the transcripts of 2026-09-08 to 2026-09-28
(`docs/research/2026-09-28-correlation-coverage-options.md:93`): it
rewrites only a command with no separator, pipeline, substitution,
redirection or quote, and agents rarely type one.

## 2. What keeping the hook costs

- **Per call.** On every Bash call that starts with `strk`, the plugin's
  dispatcher runs `strk telemetry hook` after the version gate
  (`plugin/scripts/pre-tool-use.sh:144`); measured on this machine as the
  wall-clock time of `strk telemetry hook` alone, fed a stored PreToolUse
  payload for `strk list` on stdin, gate excluded, 30 runs: median 9.3 ms,
  p90 11.3 ms. The PermissionRequest member runs the
  same command on each permission prompt for a `strk` call
  (`plugin/hooks/hooks.json:36`).
- **Behaviour an adopter sees.** A rewritten command shows its
  `--x-corr` in permission prompts and denials, and an exact allow rule
  such as `Bash(strk list)` stops matching it (`docs/v0-spec.md:5558-5563`).
- **Surface.** Section 11.4's correlation text, the hidden `--x-corr`
  flag accepted on every sub, the `telemetry correlation on|off` switch
  and its marker, the observer counter, section 9 stage 7's offer of the
  two members, the `corr_today` and `claude_without_corr` status lines;
  in code, `internal/verb/telemetry_hook.go` (317 lines) and parts of 16
  other files under `internal/` and `plugin/` (listed by
  `grep -rlE "x-corr|XCorr|xCorr|telemetry hook|subHook" internal cmd plugin`).
  All of it ships in v0.1.0 unless retired first.

The hook's other keys, `agent`, `role` and `role_key`, name the
subagent and its type. With tracing on the stream supplies both: the
Bash tool span carries `agent_id` (and `parent_agent_id` at depth two),
and the Agent tool span above it carries `subagent_type`
(`docs/research/2026-09-28-s9-traceparent-experiments.md:34-35`).

## 3. What the hook would add where tracing is off

The fallback case T3 kept the hook for is an adopter who runs with
tracing off: `TRACEPARENT` is then absent in every hook and call
(`docs/research/2026-09-28-s9-traceparent-experiments.md:41`), so the
record carries no trace context. There the hook still correlates only
the simple commands - 1.2 % of calls by its rule over this repository's
transcripts, 0.09 % observed in the journal. The analysis route for such
records is the time-window join to local transcripts, which attributed
92.4 % of records to a tool call
(`docs/research/2026-09-28-correlation-coverage-options.md:126-127`);
the hook's keys would confirm a small fraction of what that join already
names.

## 4. Options

**R1 - retire the hook (T2).** One full amendment removes the PreToolUse
handler, the PermissionRequest member and its counter, the `--x-corr`
flag, the correlation switch and marker, stage 7's offer and the two
status lines, and narrows the record's `corr` group to `trace` and
`span`. Records already written keep their keys; the analysis reads
them as JSON. Cost: the amendment, the code removal and a FULL critic
round (`.claude/critic-lenses.md` section 0: code and hooks), which can
ride a round already scheduled for other plugin code. v0.1.0 ships
without the rewrite, its permission caveats and the per-call process.

**R2 - keep the hook as it is (T3 continued).** Nothing changes now.
v0.1.0 ships a mechanism that, in ten days of this repository's use,
produced 2 records out of 2298, both duplicating trace context; the
permission caveats and the per-call cost stay for every adopter who
turns correlation on.

**R3 - switch it off here, decide later.** `strk telemetry correlation
off` removes this repository's marker; the hook stays in the product,
inert until switched on. No amendment and no round now; the per-call
process in this repository stops. The retirement question returns before
the tag, where R1's cost is the same.

## 5. Recommendation

R1. The data answers the question T3 left open: with tracing on, the
hook added no correlation that the trace context did not already carry,
and with tracing off it reaches about one call in a hundred, below what
the transcript join gives without any product code. Retiring it before
the first publication removes a visible command rewrite and a hidden
flag that no adopter has yet come to depend on; after publication the
same removal becomes a compatibility question. R3 is the fallback if
the round cannot be scheduled before the tag.

## 6. Not checked

- Other repositories and adopters' set-ups: only this repository's
  journal was read; no adopter exists yet.
- Why the 2 records of 2026-10-01 were simple calls (a deliberate check
  or an agent's habit); their transcripts were not read.
- Whether a PermissionRequest counter file existed and was deleted by
  `telemetry clear` during the window; only its absence on 2026-10-08 was
  observed.
- The join of these records to the OpenTelemetry stream: that is #355's
  work on the same record set.

## Appendix A. The measurement script

Run as `python3 -I hook377.py .selftracked/journal`.

```python
import gzip, json, glob, os, sys, collections
J = sys.argv[1]; SINCE, UNTIL = '2026-09-28T10:40:51Z', '2026-10-08T19:46:45Z'
HOOKKEYS = {'call', 'turn', 'agent', 'role', 'role_key'}
recs = []
for f in sorted(glob.glob(os.path.join(J, '2026-*.jsonl*'))):
    op = gzip.open if f.endswith('.gz') else open
    with op(f, 'rt') as fh:
        for line in fh:
            try: r = json.loads(line)
            except Exception: continue
            if r.get('msg') == 'invocation' and r.get('time', '') <= UNTIL:
                recs.append(r)
post = [r for r in recs if r.get('time', '') >= SINCE]
has_trace = lambda r: 'span' in (r.get('corr') or {})
has_hook = lambda r: bool(HOOKKEYS & set((r.get('corr') or {}).keys()))
print(len(post), len({r['time'][:10] for r in post}))
for kind in ('claude', 'hook'):
    rs = [r for r in post if r.get('caller', {}).get('kind') == kind]
    print(kind, len(rs), sum(map(has_trace, rs)), sum(map(has_hook, rs)))
cl = [r for r in post if r.get('caller', {}).get('kind') == 'claude']
print(collections.Counter((r['cmd'].get('verb'), r.get('env', {}).get('TRACEPARENT'))
                          for r in cl if not has_trace(r)))
print([(r['time'], r['cmd'].get('verb'), sorted(r['corr'])) for r in post if has_hook(r)])
sess = collections.defaultdict(int)
for r in cl: sess[r.get('sess', {}).get('key')] |= has_trace(r)
print(len(sess), [k for k, v in sess.items() if not v])
print(sum(1 for r in recs if r.get('time', '') < SINCE and has_hook(r)))
```
