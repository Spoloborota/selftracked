# Journal correlation coverage: what agents actually type, and the options

Date: 2026-09-28. Question put by the owner the same day: the telemetry
epic exists to show how well agents understand the tracker - which verbs
they use, which they never use although they should, where they guess
syntax, and what they meant when they typed a command. Correlation
(story S8) was switched on in this repository at 2026-09-27 21:49:29 UTC,
and task #355 waits for seven days of correlated records. Does the
mechanism deliver the data that goal needs, how was it meant to work, and
what should be done so that the second analysis has data?

Scope: this repository's own journal (`.selftracked/journal/`, records
from 2026-09-07) and the harness's per-project transcript files for this
repository (main-loop and subagent transcripts, Bash tool calls from
2026-09-08, the first full day after the binary took its current name).
Every number below comes from the script in Appendix A, run on
2026-09-28; it reads both sources and prints aggregates only. Counts that
include 2026-09-28 grow while sessions run; a re-run the same day showed
only such drift.

## 1. How S8 was designed to work

- **What it carries.** A PreToolUse hook rewrites a Bash call to insert
  `--x-corr=call=…,turn=…,agent=…,role=…` after the positionals of a
  `strk` command; the record's `corr` group then holds `digest12` of the
  harness's tool-use, prompt and agent ids and a closed-vocabulary role
  (`docs/v0-spec.md:2886-2894`). It carries identifiers, never the
  agent's intent: no prompt text, no command description.
- **What it leaves alone, by design.** Only a "simple" command is
  rewritten: "no separator, pipeline, substitution or redirection"
  (`docs/v0-spec.md:4859-4860`), "compound commands stay uncorrelated"
  (`docs/v0-spec.md:4889`). The code adds a second bound: any quote,
  backslash, tab, carriage return or doubled space refuses the rewrite
  (`internal/verb/telemetry_hook.go:53`, `:61`, `:70-79`, `:145-156`),
  so a `--note "…"` or `--title "…"` argument is never correlated.
- **Why it is shaped this way.** The design goal was exactness under
  concurrent subagents for any adopter, under the standing principle to
  "refuse and ask the author rather than guess" (`.claude/CLAUDE.md:63`,
  restated at `docs/research/2026-09-17-s8-injection-mechanism.md:26-27`).
  A join by time window was rejected on that principle: "Ambiguous
  whenever two agents in one session run Bash at once. Out by the
  principle." (`docs/research/2026-09-17-s8-injection-mechanism.md:82-83`).
  An environment prefix was rejected because it breaks wildcard allow
  rules (`:50-55`).
- **What was known and not measured.** Uncorrelated compound commands
  were named as side effect E3 (`:268-269`). The interactive measurement
  saw an agent chain its very first call (`strk list; echo "exit=$?"`)
  and deferred the frequency question: "How often agents chain a `strk`
  call is a question for the journal once S8 lands."
  (`docs/research/2026-09-26-m-i-interactive-results.md:66-72`). No
  document measured the share of simple calls before the design was
  ratified.
- **What was planned for monitoring.** `telemetry status` prints
  `corr_today` and `claude_without_corr` (`internal/verb/telemetry.go:153-156`),
  as `docs/research/2026-09-17-s8-injection-mechanism.md:294-297`
  planned; no threshold or action was defined for low coverage.
- **Transcripts were the planned source of intent** for the owner's own
  projects: "binary log **+** transcript mining, run ad hoc … the
  transcript supplies the *why*" (`docs/research/2026-09-03-instrumentation-design.md:487-493`).
  S8 did not plan that join; its correlation key happens to make it
  exact, because `digest12` is an unsalted truncated SHA-256
  (`internal/telemetry/detect.go:118-125`) that the owner can recompute
  from a transcript's tool-use id.

Platform facts the options below rely on (Claude Code documentation,
fetched 2026-09-28): the hook `if` field "Uses the same syntax as
permission rules" and evaluates Bash patterns against subcommands (hooks
page, "Common fields"), so `Bash(strk *)` does fire on `cd x && strk
list`; the rewrite is refused by the hook itself, not by the filter. The
PreToolUse input carries `tool_input.description` next to `command`
(hooks page, "Common input fields"). No environment variable carries a
per-call id to the Bash child. Transcripts are stored "for 30 days by
default … Adjust the period with `cleanupPeriodDays`" (data-usage page,
"Data retention"); the oldest transcript of this repository is dated
2026-08-29.

## 2. Measurements

### 2.1 The journal since correlation was switched on

348 records between 2026-09-27 21:49:29 UTC and the run; 232 with caller
`claude`; 2 carry `corr`, both produced by deliberate simple calls made
while writing this document. Before them, no `claude` record since the
switch carried `corr`.

### 2.2 What agents type (transcripts, 2026-09-08 onward)

| Measure | Count |
|---|---|
| Bash calls that invoke `strk` | 1139 (537 main loop, 602 subagents) |
| `strk` invocations inside them | 2079 |
| calls holding two or more invocations | 511 (45 %) |
| calls the hook would rewrite (its own rule, reproduced) | **14 (1.2 %)** |
| single-invocation calls that become simple after peeling a leading `cd <dir> &&`, a trailing `2>&1` and a trailing `\| head`-style filter | 194 (17 %) |

Blockers among the 1125 non-simple calls (a call can have several):
stderr or `/dev/null` redirect 852, quote or backslash 841, pipe 825,
semicolon 706, `&&` chain 342, `$` 317, multi-line 315, leading `cd`
142, loop 124, other redirect 80.

Per invocation: 701 write-verb invocations, 301 of them with a quoted or
escaped argument; 1322 read invocations, 301 quoted.

### 2.3 A join without the flag: session key plus time window

Every `claude` record since 2026-09-07 (2989) was matched against the
transcript Bash calls of the session whose id digests to the record's
`sess.key`, keeping a call when the record's run lies inside the call's
span (tool-use to tool-result timestamp, ±1 s).

| Class | Records | Share |
|---|---|---|
| A unique call in the window, `strk <verb>` in its text | 1362 | 45.6 % |
| B unique call in the window, verb not in its text | 514 | 17.2 % |
| C several calls, one left after matching verb and positionals in the text | 814 | 27.2 % |
| D ambiguous, resolved by a sibling record with the same `ppid` | 73 | 2.4 % |
| E ambiguous, unresolved | 183 | 6.1 % |
| no call in the window | 33 | 1.1 % |
| no transcript for the session | 10 | 0.3 % |

Class B is mostly nested routes the text does not show: `make` targets,
Python `subprocess` calls, help and unknown verbs, a verb reached through
a shell variable or loop, and, before 2026-09-25, the pre-commit hook's
`dump` and `state` recorded with caller `claude` (the attribution defect
of `docs/research/2026-09-14-journal-first-analysis.md` Finding 1).
Classes A, C and D (75.2 %) carry textual confirmation; A to D together
are 92.4 %.

Ground truth: 3 records carry `corr`. The join names the same tool call
for the 2 that the hook produced; the third carries a flag typed by hand
during S8's implementation (its call id is in no transcript), and the
join names the call that typed it.

Agent attribution: every subagent transcript has a sibling `.meta.json`
naming its `agentType` (1526 `.meta.json` files beside 1526 subagent
transcripts, counted by listing the directory). Of the 2763
joined records (A to D), 1457 map to a main-loop call and 1306 to a
subagent call whose type is known, so a per-role view needs no hook.

Intent fields in the same corpus: `description` is present on 537 of 537
main-loop calls and 239 of 602 subagent calls; the user's prompt of the
turn and the preceding assistant text are in the transcript in every
case.

## 3. What each analysis question needs

| Question | Journal alone | + S8 flag as it is | + transcript join |
|---|---|---|---|
| Which verbs are used, which are dead | yes | - | - |
| Guessed syntax (refusals and their argv) | yes | - | what was meant |
| Usage per agent, per subagent role, per turn | no | ~1 % of calls | ~75-92 % of calls |
| Intent against the command typed | no | no | yes |
| Workarounds (doing by hand what a verb does) | no: a call that is not `strk` never reaches the journal | no | yes |
| A verb that should have been used and was not | no | no | yes, by reading the situation |

## 4. Options

**O1 - keep S8 as it is and let #355 wait for seven days of `corr`.**
Nothing changes. At the measured 1.2 %, the window from 2026-09-27 to
2026-10-04 yields a few dozen correlated records at most, none from a
write verb with a note or title. #355's per-agent questions stay
unanswered; intent is not in scope.

**O2 - instruct agents to call `strk` as a plain command** (working
contract and skill). Cost: 45 % of calls batch several invocations and
would become several tool calls; the instruction runs against the
agents' habit of `2>&1` and `| head`; a write with a note stays
uncorrelated whatever the instruction says, because the hook refuses any
quote. It also changes the behaviour the epic sets out to observe.

**O3 - teach the hook compound and quoted commands**: find every `strk`
invocation in the command with a shell lexer and insert the flag into
each. The `if` filter already delivers these calls. Cost: a hand-written
lexer (the binary is stdlib-only, `internal/telemetry/detect.go:73-75`)
whose mistakes would change what a command does, an amendment to
section 11.4, and a FULL critic round. Its reach stops at invocations
written literally in the command text; nested `make` or `subprocess`
routes stay out. It still carries no intent. It is the only option that
serves adopters, who have no transcripts to join.

**O4 - join the journal with local transcripts in the owner's analysis**
(#355). No product change. This is the time-window join S8's design
rejected (M6, section 1), and the rejection's reason still holds for the
product: a record written by the binary cannot say that its attribution
was inferred, and an adopter's analysis would inherit the error unseen.
O4 differs in what reaches a conclusion: the owner's own offline
analysis labels every match with its basis, accepts classes A, C and D,
reports B separately by route, and excludes E with its share stated, so
an ambiguous record is refused rather than guessed, which is what the
principle asks. Whether that distinction is enough is the owner's call.
O4 supplies intent, per-agent and per-role views and workarounds.
Conditions: transcripts are private and stay on the machine, only
aggregates reach `docs/research/`; transcripts expire after 30 days by
default, so the journal's first days
(2026-09-07) lose their transcripts from 2026-10-07 unless the retention
is raised or the join is extracted first; the owner's ruling of
2026-09-14 against a permanent analysis store
(`docs/research/2026-09-14-persistent-journal-analysis-store-options.md:429-433`)
then decides where an extracted join may live. #355's start condition,
seven days of `corr`, would no longer apply: the data exists now.

**O5 - O4 now, O3 later for adopters.** The owner's analysis runs on the
join; S8's flag stays as it is, as exact ground truth where it fires; O3
is filed for the moment the plugin reaches external adopters.

## 5. Recommendation

O5. The goal is a question about intent, and only transcripts hold
intent; the flag would at best make the join exact, and in practice it
covers 1.2 % of calls. O4 answers every row of section 3 for this
repository today. O2 distorts what is being measured. O3 is expensive and
still intent-blind; its value appears only with adopters.

## 6. Not checked

- Other repositories and the adopters' situation: only this repository's
  journal and transcripts were read.
- Whether O4's class B records attribute correctly case by case; they
  are reported, not accepted.
- The per-turn view: a matched call's turn is reachable through the
  transcript's message chain to the user prompt, but no count of it was
  taken.
- The reach of O3 was not measured with a real shell lexer; the 17 %
  peeling figure is a lower bound for a simple extension, not O3's reach.
- Transcript line format is not documented beyond prose (hooks and
  data-usage pages); the join depends on `sessionId`, `timestamp`,
  `tool_use` and `tool_result` fields as observed on 2026-09-28.

## Appendix A. The measurement script

Run as `python3 corr_coverage.py <repo> <transcript-dir>`; `<repo>` is
the repository root, `<transcript-dir>` the harness's per-project
transcript directory for it.

```python
#!/usr/bin/env python3
"""Correlation coverage measurements (2026-09-28).

Usage: corr_coverage.py REPO TRANSCRIPT_DIR [SINCE]
  REPO            the repository root (its .selftracked/journal/ is read)
  TRANSCRIPT_DIR  the harness's per-project transcript directory for REPO
  SINCE           ISO date lower bound for the transcript corpus (default 2026-09-08)

Prints aggregates only; reads, never writes.
"""
import collections
import datetime as dt
import glob
import gzip
import hashlib
import json
import re
import sys

REPO, TDIR = sys.argv[1], sys.argv[2]
SINCE = sys.argv[3] if len(sys.argv) > 3 else '2026-09-08'
SWITCH_ON = '2026-09-27T21:49:29Z'

# internal/verb/telemetry_hook.go: hookMeta, hookUnsafeChar, hookSimpleTokens, hookStrkArgs
HOOK_META = re.compile(r'[;&|`$<>\n]')
HOOK_UNSAFE = re.compile(r'["\'\\\t\r]')
INVOKE = re.compile(r'(?:^|[;&|(\s])(strk|selftracked)(?=\s+[a-z-])')
SEG = re.compile(r'(?:^|[;&|(\s])(?:strk|selftracked)\s+([a-z][a-z-]*)([^;&|\n]*)')
WRITE_VERBS = {'create', 'edit', 'set-status', 'worklog', 'park', 'link', 'story',
               'epic', 'criteria', 'alias', 'rel'}


def d12(s):
    return hashlib.sha256(s.encode()).hexdigest()[:12]


def ts(s):
    return dt.datetime.fromisoformat(s.replace('Z', '+00:00')).timestamp()


def hook_simple(cmd):
    if HOOK_META.search(cmd) or HOOK_UNSAFE.search(cmd):
        return False
    if cmd != cmd.strip() or '  ' in cmd:
        return False
    return cmd.split(' ')[0] == 'strk'


def blockers(cmd):
    s = cmd.lstrip()
    r = set()
    if re.search(r'2>&1|2>/dev/null|>\s*/dev/null|&>', cmd):
        r.add('stderr or /dev/null redirect')
    elif re.search(r'[<>]', cmd):
        r.add('other redirect')
    if HOOK_UNSAFE.search(cmd):
        r.add('quote or backslash')
    if re.search(r'(?<!\|)\|(?!\|)', cmd):
        r.add('pipe')
    if ';' in cmd:
        r.add('semicolon')
    if '&&' in cmd:
        r.add('&& chain')
    if '$' in cmd:
        r.add('$ (variable or substitution)')
    if '\n' in cmd:
        r.add('multi-line')
    if re.match(r'cd\s', s):
        r.add('leading cd')
    if re.search(r'\b(for|while)\b.*\bdo\b', cmd, re.S):
        r.add('loop')
    return r


def peeled(cmd):
    c = cmd.strip()
    c = re.sub(r'^cd\s+\S+\s*&&\s*', '', c)
    c = re.sub(r'(\s*\|\s*(head|tail|grep|sed|cut|wc|sort|jq|cat)\b[^|;&]*)+$', '', c)
    c = re.sub(r'\s*2>(&1|/dev/null)\s*$', '', c)
    return not HOOK_META.search(c) and c.split(' ')[0] == 'strk'


# ---- transcripts
calls = collections.defaultdict(list)
by_id = {}
corpus = collections.Counter()
block = collections.Counter()
seg = collections.Counter()
for f in glob.glob(TDIR + '/**/*.jsonl', recursive=True):
    origin = 'subagent' if '/subagents/' in f else 'main'
    role = 'main loop'
    if origin == 'subagent':
        try:
            role = json.load(open(f[:-len('.jsonl')] + '.meta.json')).get('agentType') or 'unknown'
        except (OSError, ValueError):
            role = 'unknown'
    for line in open(f, errors='replace'):
        try:
            m = json.loads(line)
        except ValueError:
            continue
        msg = m.get('message')
        content = msg.get('content') if isinstance(msg, dict) else None
        if not isinstance(content, list):
            continue
        for b in content:
            if not isinstance(b, dict):
                continue
            if b.get('type') == 'tool_use' and b.get('name') == 'Bash' and m.get('sessionId') and m.get('timestamp'):
                inp = b.get('input') or {}
                cmd = inp.get('command', '')
                c = {'id': b['id'], 't0': ts(m['timestamp']), 't1': None, 'cmd': cmd, 'role': role}
                calls[d12(m['sessionId'])].append(c)
                by_id[b['id']] = c
                n = len(INVOKE.findall(cmd))
                if n and m['timestamp'] >= SINCE:
                    corpus['commands'] += 1
                    corpus['invocations'] += n
                    corpus['commands with 2+ invocations'] += n >= 2
                    corpus[origin + ' commands'] += 1
                    corpus[origin + ' with description'] += bool(inp.get('description'))
                    if hook_simple(cmd):
                        corpus['simple (hook would rewrite)'] += 1
                    else:
                        for x in blockers(cmd):
                            block[x] += 1
                        if n == 1 and peeled(cmd):
                            corpus['single call, simple after peeling cd/2>&1/pipe-tail'] += 1
                    for v, rest in SEG.findall(cmd):
                        k = 'write' if v in WRITE_VERBS else 'read'
                        seg[k] += 1
                        seg[k + ' with quote/backslash'] += bool(re.search(r'["\'\\]', rest))
            elif b.get('type') == 'tool_result' and b.get('tool_use_id') in by_id and m.get('timestamp'):
                by_id[b['tool_use_id']]['t1'] = ts(m['timestamp'])

# ---- journal
recs = []
for f in sorted(glob.glob(REPO + '/.selftracked/journal/*.jsonl*')):
    op = gzip.open if f.endswith('.gz') else open
    for line in op(f, 'rt'):
        try:
            recs.append(json.loads(line))
        except ValueError:
            pass
since_on = [r for r in recs if r['inv']['start'] >= SWITCH_ON]
jr = collections.Counter()
jr['records since switch-on'] = len(since_on)
jr['  of which caller claude'] = sum(r['caller'].get('kind') == 'claude' for r in since_on)
jr['  of which carrying corr'] = sum(bool(r.get('corr')) for r in since_on)

# ---- post-hoc join
join = collections.Counter()
roles = collections.Counter()
pick, amb = {}, []
truth = collections.Counter()
for r in recs:
    if r['caller'].get('kind') != 'claude':
        continue
    join['claude records'] += 1
    sess = r.get('sess') or {}
    if sess.get('source') != 'env' or sess.get('key') not in calls:
        join['no transcript session'] += 1
        continue
    s = ts(r['inv']['start'])
    e = s + (r['inv'].get('duration_ms') or 0) / 1000.0
    cand = [c for c in calls[sess['key']] if c['t1'] and c['t0'] - 1 <= s and e <= c['t1'] + 1]
    verb = r['cmd'].get('verb') or ''
    txt = [c for c in cand if re.search(r'\b(strk|selftracked)\s+' + re.escape(verb) + r'\b', c['cmd'])]
    pos = [str(p) for p in (r['cmd'].get('positionals') or [])]
    txt2 = [c for c in txt if all(p.lstrip('#') in c['cmd'] for p in pos)] if pos else txt
    if not cand:
        join['no call in window'] += 1
        continue
    if len(cand) == 1 and txt:
        join['A unique in window, verb in text'] += 1
        pick[r['inv']['id']] = cand[0]['id']
    elif len(cand) == 1:
        join['B unique in window, verb not in text'] += 1
        pick[r['inv']['id']] = cand[0]['id']
    elif len(txt2) == 1:
        join['C unique after verb+positional text match'] += 1
        pick[r['inv']['id']] = txt2[0]['id']
    else:
        amb.append((r, cand))
        continue
    cc = r.get('corr') or {}
    if cc.get('call'):
        truth['agrees' if d12(pick[r['inv']['id']]) == cc['call'] else 'disagrees'] += 1
grp = collections.defaultdict(set)
for r in recs:
    if r['inv']['id'] in pick:
        grp[(r['sess']['key'], r['inv']['ppid'])].add(pick[r['inv']['id']])
for r, cand in amb:
    g = grp.get((r['sess']['key'], r['inv']['ppid']), set()) & {c['id'] for c in cand}
    join['D ambiguous, resolved by a ppid sibling' if len(g) == 1 else 'E ambiguous, unresolved'] += 1
    if len(g) == 1:
        pick[r['inv']['id']] = next(iter(g))
for rid, cid in pick.items():
    roles['main loop' if by_id[cid]['role'] == 'main loop' else 'subagent, type known'
          if by_id[cid]['role'] != 'unknown' else 'subagent, type unknown'] += 1

for title, c in (('transcript corpus since ' + SINCE, corpus), ('blockers among non-simple commands', block),
                 ('strk invocations by class', seg), ('journal since correlation switch-on', jr),
                 ('post-hoc join, all claude records', join), ('join vs corr ground truth', truth),
                 ('joined records (A-D) by the matched call\'s agent', roles)):
    print('## ' + title)
    for k in sorted(c):
        print(f'  {k:55} {c[k]}')
```
