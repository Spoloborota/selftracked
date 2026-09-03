<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Design study: an invocation log for `strk` (instrumentation, not counters)

Generated: 2026-09-03T08:49Z (`date -u`)
Scope: read-only design study. No code, no tracker record, no amendment
filed. Builds on `docs/research/2026-09-03-usage-telemetry-precedents.md`
(precedents, privacy line, the `events`-is-not-a-substitute conclusion) and
`docs/research/2026-09-03-fork-q4-telemetry-default.md` (decision: local
collection on by default, export only, never an upload leg). Neither is
restated; this document designs on top of both.

Provenance marks: `✓` = a command was run or a file opened in the same pass
that produced the claim; `?` = from a document or prior context, not
re-verified here.

The question this design must eventually answer is **"is the tracker used
as designed?"**. Counters cannot answer it. "Did the agent run `prime`
before it wrote anything", "did a usage error get corrected on the next
call", "was `--help` reached for before a verb was used correctly" are all
statements about ORDER within one session. So the record is a log, not a
counter file, and the sessionizer is the load-bearing part.

---

## 1. Record shape

One JSON object per line, appended once per process exit. Fixed key set,
closed vocabulary, no nesting except `flags[]`.

```json
{"v":1,"ts":"2026-09-03T08:49:12.418Z","inst":"9f3a1c02be77","sess":"c41d…","sess_src":"env",
 "verb":"story","sub":"done","flags":["gate","json"],"pos":1,
 "exit":1,"code":"refused","ms":37,
 "caller":"claude","tty":false,"bin":"v0-9c1f2ab","os":"darwin","arch":"arm64"}
```

### Field table — source, and why it cannot carry user text

| field | value | where it is available at dispatch time | redaction proof |
|---|---|---|---|
| `v` | schema version of the record, int | constant in the writer | literal |
| `ts` | UTC, RFC3339 with ms | `time.Now().UTC()` at process entry | a clock reading |
| `inst` | 12 hex — the tracker identity | `instance.Digest(".selftracked")`, `internal/instance/instance.go:62` ✓ — SHA-256(salt‖physical wd)[:12], salt from `.selftracked/instance.salt` (`instance.go:24`, `:122`) ✓ | the path is hashed under a 32-byte per-tracker random salt (`saltBytes = 32`, `instance.go:22-40`) ✓ and truncated to 48 bits; the spec already ratified publishing this exact value in `prime` (§11.1, `docs/v0-spec.md:3840-3856`) ✓. **See the gotcha below.** |
| `sess` | 12 hex session key | see §2 | HMAC of an opaque id under the same salt; never the id itself |
| `sess_src` | `env` \| `ppid` \| `none` | see §2 | three literals |
| `verb` | registered verb name, or `<unknown>` / `<none>` / `<help>` | `verb.Name` after `resolveVerb`, `internal/cli/dispatch.go:65` ✓ | the value is a key of `Registry.verbs` (`internal/cli/cli.go:68`, populated only by `Register`, `cli.go:80`) ✓ — a compiled-in catalogue assembled in `cmd/selftracked/main.go:35-38` ✓. **The token the caller typed is never recorded**: `resolveVerb` refuses an unknown token at `dispatch.go:257-260` ✓ and the writer records the literal `<unknown>` there. |
| `sub` | registered subverb name, or `""`, or `<unknown>` | `sub.Name` after `resolveSub`, `dispatch.go:69` ✓ | same argument; the unknown branch is `dispatch.go:285` ✓ |
| `flags[]` | names only, sorted | `fs.Visit` over the parsed `*flag.FlagSet` returned by `parseFlags`, `dispatch.go:78` ✓ | `flag.FlagSet.Visit` iterates only flags that were **registered** (`flagSet`, `cli.go:169` ✓ — `--json` plus `s.Flags(fs)`) **and** set. An unregistered flag never reaches `Visit`: `fs.Parse` fails first and the run refuses at `dispatch.go:239` ✓. So `flags[]` is drawn from a set fixed at compile time. Values are read from nothing. |
| `pos` | count of positionals, int | `len(pos)` from `splitPositionals`, `dispatch.go:73` ✓ | an integer |
| `exit` | 0 / 1 / 2 | the return of `cli.Run`, `dispatch.go:40-55` ✓ | three integers, §6.1's contract (`docs/v0-spec.md:2253`) ✓ |
| `code` | `CodedError.Code` only, `""` on success | `coded.Code` at `dispatch.go:47`, else `classify(err)`'s second return, `internal/cli/exitmap.go:32` ✓ | the code vocabulary observed in-tree is `busy · clone · constraint · corrupt · error · exists · git · migration-interrupted · not-found · refused · sqlite · usage · verify · version-gate` (✓ `grep -rho 'Code: *"[a-z-]*"' internal/ --include='*.go'` plus the five literals in `exitmap.go:40-49`). `coded.Message` — the field that interpolates caller argv, which is exactly why `clip`/`tokenClip` exist at `dispatch.go:11-30` ✓ — is **never** read by the writer. A test asserts the closed set (§4). |
| `ms` | wall duration, int | wrap `runSub`, `dispatch.go:90` / `:97` ✓ | a number |
| `caller` | `claude` \| `hook` \| `tty` \| `other` | `CLAUDECODE` env; the git-hook marker; `term.IsTerminal(os.Stdout.Fd())` | four literals |
| `tty` | bool | isatty on stdout | a bool |
| `bin` | build identity | **not available today** — there is no version constant and no `-ldflags -X` in the Makefile (✓ `grep -n "go build" Makefile` shows `go build -trimpath` only, lines 26-33). Use `runtime/debug.ReadBuildInfo()`'s `vcs.revision`+`vcs.modified`, which the toolchain stamps by default for a `go build` inside a git checkout | a git object id and a bool |
| `os` / `arch` | `runtime.GOOS` / `runtime.GOARCH` | constants | literals |

### `caller` — can the scaffolded hook mark itself without a spec change?

`CLAUDECODE=1` is documented as set "in subprocesses Claude Code spawns
(Bash and PowerShell tools, tmux sessions, hook commands, status line
commands, stdio MCP server subprocesses)"
(https://code.claude.com/docs/en/env-vars, fetched this pass ✓) and is
present in this very Bash subprocess (✓ `env | grep -i '^CLAUDE'` →
`CLAUDECODE=1`). So `claude` is free.

`hook` is not free but is nearly so. The generated pre-commit hook is a
plain `sh` script (✓ `internal/scaffold/templates/hooks/pre-commit`) that
calls `selftracked verify`, `prime`, `dump`, `state`, `stale`. Prefixing
those five calls with `SELFTRACKED_CALLER=hook` costs one word per line.
But: the hook script's exact text is **quoted verbatim in the spec** at
`docs/v0-spec.md:3381-3395` ✓, and §9 governs the generated tree. Changing
it is a spec edit, therefore an amendment — small, but not "no spec
change". Recommendation: do it in the same amendment, because without it
every commit's five invocations are indistinguishable from agent traffic
and the "sessions without prime first" signal is poisoned by the hook's own
`prime` call.

Precedence, so one invocation gets one label: `hook` (explicit marker) >
`claude` (`CLAUDECODE`) > `tty` (isatty) > `other`.

### The three awkward paths

**`--help`.** Three distinct exits, all at exit 0 with `done=true` and a
nil error: top-level (`printTopUsage`, `dispatch.go:253-256`), verb-level
(`printVerbUsage`, `dispatch.go:274-277`), sub-level (`printSubUsage`,
`dispatch.go:235-238` and `:301-304`) ✓. Record all three with
`"code":"help"` and `exit:0`, `verb` set to whatever was resolved
(`<help>` for the top-level form, where no verb exists yet). This is the
single most valuable field for the "help-before-verb" signature and it is
free — the resolution has already happened.

**Unknown verb / unknown subverb.** The token is caller-authored text.
Record `verb:"<unknown>"`, `code:"usage"`, `exit:2`. This deliberately
loses *what* was mistyped — the binary can only ever say "a wrong token was
typed", never which. That loss is the whole reason §5 exists.

**Panics.** There is no `recover()` anywhere in the dispatcher or main (✓
`grep -rn "recover()" internal/ cmd/ --include='*.go'` returns zero hits, tests included). The
outer frame is `run()` at `cmd/selftracked/main.go:25`, called by `main()`
at `:19-21` ✓. Design:

```go
func run() (code int) {
    rec := telemetry.Begin()            // captures ts, inst, sess, caller, bin
    defer func() {
        if p := recover(); p != nil {
            rec.Exit, rec.Code = 2, "panic"
            rec.Frames = telemetry.OwnFrames(3)  // module-prefixed file:line only
            code = 2
            fmt.Fprintln(os.Stderr, `{"error":{"code":"panic","message":"internal error"}}`)
            debug.PrintStack()          // keeps today's diagnosability
        }
        rec.Close(code)                 // one append, always
    }()
    ...
}
```
`OwnFrames` walks `runtime.Callers` and keeps only frames whose file path
carries the module prefix `github.com/Spoloborota/selftracked` (✓
`go list -m`), emitting `file:line` — no argument values, no locals. That
is Go telemetry's own stack-privacy line (base findings §1 ?). Note the
behaviour change: today an unrecovered panic prints Go's runtime trace and
exits 2; the recovered form prints the §6.1 JSON error object *and* the
trace, and still exits 2. Swallowing the trace would be a regression.

### The gotcha nobody has flagged yet ✓

`instance.Digest` **creates the salt on first use** — `ensureSalt`,
`internal/instance/instance.go:122`, and the spec calls that "§6.1's one
read-verb exception ... only `prime` calls this"
(`docs/v0-spec.md:3844-3846`, and `instance.go:53-59`) ✓. If the telemetry
writer calls `Digest`, **every verb becomes a salt-creating verb**, which
contradicts a stated spec sentence. Fix: the writer uses a read-only
variant (`instance.DigestIfSalted`) that returns `ok=false` when the salt
file is absent, and records `"inst":""` in that case. The first `prime` of
the tracker's life creates the salt, and everything after it is attributed.
This must be named in the amendment.

---

## 2. Session correlation without a server

### (a) Claude Code's session id

Documented surface: hooks receive `session_id` in their input JSON, along
with `prompt_id`, `transcript_path`, `cwd`, `permission_mode`,
`hook_event_name` (https://code.claude.com/docs/en/hooks, fetched ✓). The
env-vars page does **not** document `CLAUDE_SESSION_ID` or any session
identifier as exported to Bash-tool subprocesses (fetched ✓ — this
confirms the base findings' UNVERIFIED note).

**But it is there, undocumented.** In this Bash subprocess (✓ run this
pass, values withheld):

```
CLAUDECODE=1
CLAUDE_CODE_SESSION_ID     len=36, UUID shape
CLAUDE_CODE_BRIDGE_SESSION_ID  len=32
CLAUDE_CODE_CHILD_SESSION=1
CLAUDE_CODE_ENTRYPOINT=cli
CLAUDE_PID=23180
```

`CLAUDE_CODE_SESSION_ID` is a UUID and stable within a session. It is
**not in the public docs**, so it is an implementation detail that can
disappear in any release, and `CLAUDE_CODE_CHILD_SESSION=1` here shows that
a subagent gets its own value — which is arguably the *right* granularity
for "did this agent follow the loop", but is a behaviour nobody has
promised. Design rule: use it, HMAC it, and never require it.

Could a plugin SessionStart hook write it somewhere instead? It could —
hooks get `session_id` in their stdin JSON, and hook scripts are spawned
with `CLAUDE_PROJECT_DIR`, `CLAUDE_PLUGIN_ROOT` and `CLAUDE_PLUGIN_DATA`
exported (docs, fetched ✓). But the docs are explicit that a hook **cannot
set environment variables visible to later tool calls** — "a hook process
inherits the parent environment, apart from the `OTEL_*` exporter variables
Claude Code removes" — so the filesystem is the only channel. A single
`${CLAUDE_PLUGIN_DATA}/session` file is then **racy in exactly the way that
matters**: two Claude Code windows on the same machine (a normal state for
this owner) overwrite each other's file, and every invocation from either
window reads whichever wrote last. Session boundaries would be silently
wrong, and wrong session boundaries are worse than none — they fabricate
"prime was not run first" findings. A per-cwd file
(`${CLAUDE_PLUGIN_DATA}/sessions/<hash of cwd>`) narrows but does not close
the race (two sessions in one repo is exactly the parallel-work case).
**Reject the hook-file channel.**

### (b) Process-tree heuristics

`os.Getppid()` is portable (`syscall.Getppid` on unix, emulated on
Windows); walking *further* up is not — there is no stdlib parent-chain
walk, and getting the grandparent means `/proc/<pid>/stat` on Linux,
`sysctl KERN_PROC` on darwin, and a toolhelp snapshot on Windows. In this
process the chain is one hop (✓ `ps -o pid,ppid,comm`: the Bash tool's
`/bin/zsh` has ppid 23180 = `claude`), but a hook, a `make` target or a
`sh -c` wrapper adds hops, so one hop is not a rule. Worse, pids are
reused, so `HMAC(salt, ppid)` collides across time and would silently merge
two sessions. **Use `CLAUDE_PID` (✓ present, and it names the `claude`
process directly) as a fallback, never a `ppid` walk** — same value for
every invocation of a session, no walk needed, no portability problem. It
inherits the same "undocumented" caveat.

### (c) Time-window sessionization at report time

The 30-minute inactivity gap is the web-analytics convention (Google
Analytics' default session timeout; the IAB/ABC "30 minutes of inactivity"
rule). For a CLI driven by an agent it is far too long: an agent's verbs
land seconds apart inside a turn, and a human's terminal session can be
resumed hours later. The gaps in this tool's own traffic are bimodal —
intra-turn (sub-second to seconds) and inter-session (minutes to days) —
so the cut point is not sensitive. **Recommend 20 minutes**, and record it
in the report output so a reader knows what a "session" meant.

### Recommendation

A **three-tier key recorded at write time, with report-time gap
sessionization as the always-present backstop**:

1. `CLAUDE_CODE_SESSION_ID` present → `sess = HMAC-SHA256(salt, id)[:12]`,
   `sess_src="env"`.
2. else `CLAUDE_PID` present → `sess = HMAC-SHA256(salt, "pid:"+pid+":"+boot-ish)[:12]`,
   `sess_src="ppid"`. (Pid reuse is bounded by adding the day: `pid:<pid>:<YYYY-MM-DD>`.)
3. else `sess=""`, `sess_src="none"`.

The reporter **always** applies the 20-minute gap rule *within* a
`(inst, sess)` group, so tier 3 degrades to pure time-windowing and tiers
1–2 get their long-lived ids split at real gaps (a session left open
overnight is not one behavioural session). HMAC under the tracker salt is
what keeps a raw Claude session id out of an exported bundle.

Failure modes, stated: (i) the env var vanishes in a Claude Code release →
everything silently falls to tier 2/3 and the report's `sess_src` histogram
shows it — make that histogram part of the report so the degradation is
visible, not inferred; (ii) subagents get their own session id, so a
parent-plus-three-forks turn reads as four sessions — accept it and say so
in the report's legend, because the alternative (merging by cwd+time) would
also merge two real parallel windows; (iii) the salt is absent (a tracker
whose `prime` has never run) → `sess` is unsalted-impossible, so the writer
records `sess=""` and the reporter falls to gaps.

---

## 3. Storage

### Location: XDG, with the instance digest as a column

The base findings recommend `$XDG_STATE_HOME/…` for cross-project
aggregation ?; q4 confirms an untracked sibling under `.selftracked/` trips
no rule ?. Both are true, and the fork dissolves: **one XDG log with an
`inst` field on every record gives per-project analysis AND cross-project
aggregation from a single store**, because `inst` is already a stable
per-tracker identity the spec ratified (§11.1) ✓. A per-repo log gives only
the first, and forces the reporter to know where every tracker on the
machine lives. Recommend:

```
$XDG_STATE_HOME/strk/log/2026-09-03.jsonl     (default ~/.local/state/strk/log/)
```
on darwin, follow the same XDG path rather than `~/Library/Application
Support` — Go's `os.UserConfigDir()` would give the Apple location and
split one user's history across platforms for no benefit; Go's own
telemetry uses `os.UserConfigDir()` ? but its records are per-machine
counters, not a cross-project log.

Independently re-verified this pass that nothing in the tracker's own rules
enumerates directory contents: `r2` and `r3` are driven by
`path_dictionary` / `artifacts` rows and only `os.Stat` the roots those
rows name (`internal/verify/rules_fs.go:171-260`) ✓; `R11` looks for
exactly two file names under `.selftracked/hooks/`
(`internal/verify/r11.go:32-58`, `:154`) ✓; `R15` checks
`.selftracked/skip-pending` (`rules_fs.go:660`) ✓; the dump serializer does
no `ReadDir`/`Walk` at all (✓ `grep -rn "ReadDir\|filepath.Walk"
internal/dump internal/verify` — no non-test hits). So **no new verify rule
is needed, and an in-repo variant would also be safe** — the XDG choice is
about aggregation, not safety.

### File shape, rotation, caps

Day-named files, not size-rotation. A rename-based rotation races with
concurrent appenders; a new file name each day cannot. At ~200 B/record,
10k invocations ≈ 2 MB ✓ (arithmetic), which is a heavy year for one
machine. Caps:

- per-file hard cap 8 MiB — past it the writer stops appending for that day
  and sets `"truncated":true` in a one-line marker; a runaway loop must not
  fill a disk.
- retention 180 days, pruned at most once per day (guarded by a `.pruned`
  stamp file's mtime), so pruning never runs on the pre-commit critical path
  more than once.

### Append atomicity

Open with `O_WRONLY|O_APPEND|O_CREATE`, mode `0600` (matching the salt's
owner-only posture, `instance.go:22-30`) ✓, and write the **entire line
including the newline in one `Write` call**. POSIX guarantees that with
`O_APPEND` the offset is set to end-of-file before each write with no
intervening modification (IEEE Std 1003.1 `open()`/`write()`,
https://pubs.opengroup.org/onlinepubs/9699919799/functions/write.html), so
concurrent appenders cannot overwrite each other. The `PIPE_BUF` bound is
about pipes, not regular files; the real regular-file hazard is a **short
write**, which is why the record must be small and written once — a ~200 B
line is far below any plausible short-write threshold and below `PIPE_BUF`
(4096) as a belt-and-braces margin. Known exception, stated: `O_APPEND` is
not atomic over NFS (`man 2 open`, https://man7.org/linux/man-pages/man2/open.2.html
— "O_APPEND may lead to corrupted files on NFS filesystems"); a home
directory on NFS can interleave two records. Consequence is a malformed
line, which the reader skips and counts (§4) — never a wrong answer.

### fsync

**None.** Not per record, not per process. This data is advisory; a crash
losing the last few records changes no conclusion, and an `fsync` on every
invocation would put a disk flush inside the pre-commit hook's five calls
(✓ the template calls the binary five times per commit). State this
explicitly in the amendment so nobody "fixes" it later.

### Fail-open — and how the failure is visible

Every telemetry failure is swallowed: a read-only filesystem, a full disk,
`$HOME` unset in CI, an `EACCES`, a marshal error. The verb's exit code and
output are never affected. The writer holds a process-local `err` and
does nothing with it.

The counter this needs is **not** in the log (an unwritable log cannot
record that it is unwritable). Instead `strk telemetry status` performs a
live probe — resolve the dir, `O_APPEND` a zero-length open, report
`writable: yes/no (<errno class>)`. That is honest: the health of the log
is a question you ask now, not a number you read out of the thing that is
broken. The reporter additionally counts **malformed lines skipped** and
prints that count — the NFS/short-write and truncated-tail cases surface
there.

Disable paths, in order: `DO_NOT_TRACK` non-empty and not `0` → off (?
convention, base findings §3); `STRK_NO_TELEMETRY` → off; a `meta`-free
local mode file under the XDG dir written by `telemetry off`. Note that
because storage is XDG and mode is a file beside it, telemetry mode is
per-user, not per-repo, and does not touch `meta` (which is serialized into
the tracked dump — `docs/v0-spec.md:3852-3855`) ✓.

---

## 4. The report verb

```
strk telemetry report [--since DUR|DATE] [--inst SELF|ALL|<digest>] [--json]
strk telemetry status
strk telemetry export [--since …] [--out FILE]
strk telemetry off | on
```

### Query model: in-memory scan, not SQLite

The codebase already links `modernc.org/sqlite` ?, so a temp table is
available. Reject it anyway:

- Every signature below is **ordinal within a session** — "the verb before
  this one", "the next call after a usage error", "the first write of the
  session". In SQL those are window functions over a session-partitioned
  ordering; in Go they are a single pass over a slice already sorted by
  `(inst, sess, ts)`. The Go version is shorter and directly testable.
- The gap-sessionization step (§2) has to run *before* any grouping, so the
  data must be walked in Go regardless. Loading it into SQLite afterwards
  buys nothing.
- A year of one machine's traffic is ~2–10 MB ✓ — one `bufio.Scanner` pass,
  no index, no schema, no migration story, no second `schema_version`.

So: scan → decode (skipping and counting malformed lines) → sort → assign
session ids → walk once, updating one accumulator per signature.

### Signatures (the sibling research defines them; this is where they compute)

| signature | computed as |
|---|---|
| verb frequencies | count by `(verb, sub)`; also by `caller` so hook traffic can be excluded |
| dead verbs | registry catalogue (`Registry.Names()`, `cli.go:145` ✓) minus observed keys — the report knows the closed set at compile time, so a never-used verb is *named*, not merely absent |
| help-before-verb | for each session, a record with `code=="help"` for verb V occurring before the first successful record for V |
| usage-error-then-retry chain | maximal runs of consecutive same-`verb` records where all but the last have `code=="usage"`; report chain length distribution and the terminal outcome (fixed / abandoned) |
| sessions without `prime` first | sessions whose first record (excluding `caller=="hook"`) is not `verb=="prime"` |
| write-before-read | first record of a session is a write verb (the closed write set is compile-time knowledge, `.claude/rules/selftracked.md` names the read set ?) |
| refusal-without-correction | a record with `exit==1` not followed in the same session by a successful record of the same `(verb, sub)` |
| latency | p50/p95 of `ms` per `(verb, sub)` |
| session-source health | histogram of `sess_src` (§2 failure mode (i)) |

### Output

Text: one block per section, aligned columns, counts and percentages,
prefixed by a legend line stating the window, the gap constant, the number
of sessions and the malformed-line count. JSON: the same numbers as a
single document, keys mirroring the text output — §6.1's stated rule for
`--json` success shapes (`docs/v0-spec.md:2236-2250`) ✓.

### `telemetry export` and the redaction test

`export` writes the **report's aggregates**, never raw records — no `ts`,
no `sess`, no `inst` unless `--include-instance` is passed. That is what
makes "paste this into an issue" safe by construction.

The test that matters is an allowlist walk, not a denylist:

```go
// unmarshal the export into map[string]any, walk recursively
// fail if any key is outside exportKeys, or any string LEAF is outside
// the union of: registry verb names, registry sub names, registered flag
// names, the error-code set, the caller enum, the sess_src enum, GOOS/GOARCH.
```
The second half is the part usually skipped and the part that catches a
regression: an allowlist on *keys* alone still passes if someone puts
`coded.Message` into a field named `code`. Both halves are computable at
test time from the registry itself (`Registry.Verbs()` exists precisely so
"the registry's guarantees are only guarantees if a test can enumerate what
carries them", `cli.go:152-157`) ✓, so the test does not carry a hand-copied
list that goes stale.

---

## 5. Capturing the same data OUTSIDE the binary

### (a) A plugin `PostToolUse` hook on Bash

The plugin already ships `hooks/hooks.json` with a SessionStart entry ?
(the plugin-install draft (kept local), around line 22), so a
second entry is near-zero marginal packaging cost. The input a PostToolUse
hook receives for a Bash call (docs, fetched ✓): `tool_name:"Bash"`,
`tool_input:{command, description, timeout, run_in_background}`,
`tool_use_id`, and `tool_response:{type, content, is_error, exit_code,
stdout, stderr, duration_ms}` — plus the common `session_id`,
`transcript_path`, `cwd`.

That is **strictly more** than the binary can see: the literal command
line, so a mistyped verb (`strk stroy done S1`) and an unknown flag are
recoverable as text, where the binary can only record `<unknown>` (§1). It
also gets `exit_code` and `duration_ms` for free, and a real session id.

Cost: it only fires inside Claude Code; it captures a *command line*, which
is user text (`--title "…"`), so it needs its own redaction (parse the
argv, keep the verb/sub/flag names, drop values — i.e. reimplement the
binary's own vocabulary in a hook script, in shell or Python, and keep it
in sync with the registry). That duplication is the honest cost.

### (b) Transcript mining of `~/.claude/projects/*.jsonl`

Documented as "full conversation transcript: every message, tool call, and
tool result", stored **unencrypted at rest**, at
`projects/<project>/<session>.jsonl` with `subagents/` subdirectories
(https://code.claude.com/docs/en/claude-directory, fetched ✓). Richest by
far: the agent's own reasoning *around* each call is what actually answers
"is it used as designed" — a usage error followed by the model saying "the
flag must be `--gate`" is the doc-defect, stated in words.

Two blockers. No documented schema or stability guarantee was found ✓, so a
miner breaks on any release. And the file holds the entire conversation —
this repository's own privacy line treats far less than that as sensitive
(§14, `docs/v0-spec.md:4078-4092`) ✓. Usable as an **owner-local research
instrument on the owner's own machine**; never as something shipped to
adopters, and never as an input to an export.

### (c) Claude Code's OTel export

Enabled by `CLAUDE_CODE_ENABLE_TELEMETRY=1` plus the `OTEL_*` exporter
variables (docs, fetched ✓). Per tool call it emits `claude_code.tool_decision`
and `claude_code.tool_result`; `tool_result` carries `duration_ms`,
`success`, `tool_input_size_bytes`, `tool_result_size_bytes` by default.
The **Bash command string is redacted by default** and appears
(`tool_parameters.bash_command` / `full_command`) only under
`OTEL_LOG_TOOL_DETAILS=1` ✓. So out of the box OTel answers "how many Bash
calls, how long, did they succeed" and nothing about `strk` specifically —
it cannot even tell a `strk` call from a `git` call without the opt-in
detail flag. It also requires a collector, which reintroduces exactly the
network dependency the base findings rejected ?. Relevant footnote: Claude
Code **strips `OTEL_*` from every subprocess it spawns** (docs, fetched ✓),
so the `strk` binary can never accidentally inherit an exporter config.

### Matrix

| | captures agent intent | captures mistyped verbs/flags | works outside Claude Code | privacy risk | effort | needs binary change |
|---|---|---|---|---|---|---|
| **binary invocation log** (§1–4) | no | no (`<unknown>` only) | **yes** — terminal, git hooks, CI, any harness | lowest: closed vocabulary by construction | medium (new package + verb + amendment) | **yes** |
| **PostToolUse hook** | weakly (the command line) | **yes, verbatim** | no | medium: raw command lines need their own redactor | low-medium (hook script + a redactor duplicating the registry) | no |
| **transcript mining** | **yes** — the reasoning around each call | yes | no | **high**: whole conversations, plaintext at rest, no schema guarantee | high, and ongoing (breaks on releases) | no |
| **Claude Code OTel** | no | no (redacted by default) | no | low by default, high with `OTEL_LOG_TOOL_DETAILS=1` | medium (needs a collector) | no |

### Recommendation

They are not competitors; they answer different halves.

- **For the owner's own projects:** binary log **+** transcript mining, run
  ad hoc. The log gives the skeleton (order, timing, exits, dead verbs)
  across every caller including git hooks; the transcript supplies the
  *why* for the handful of sessions the log flags as anomalous. Correlation
  between them is possible because `sess` is `HMAC(salt, CLAUDE_CODE_SESSION_ID)`
  and the owner holds the salt — a deliberate, local-only join the owner can
  perform and nobody else can. Skip OTel entirely.
- **For adopters at large:** the binary log **only**. It is the one source
  that works when the caller is a terminal, a CI job or a git hook; it is
  the only one whose payload is closed-vocabulary by construction; and it
  is the only one that survives the plugin being disabled. The PostToolUse
  hook is a tempting add — it is the only way to see *what* was mistyped —
  but shipping a shell redactor that must track the verb registry is a
  second source of truth for the closed vocabulary, and the first time it
  drifts it leaks a `--title` value into a log an adopter later exports.
  If the mistyped-token signal proves necessary, get it the honest way:
  have the binary record a **shape class** of the unknown token
  (`levenshtein-1-from-a-known-verb` / `known-verb-wrong-position` /
  `unrecognized`) — a closed enum computed from the registry, no user text,
  no second implementation.

---

## 6. Effort by package, and the spec touch points

| unit | work | size |
|---|---|---|
| `internal/telemetry/writer.go` | env/mode resolution, path resolution, record struct, single-write append, day file, size cap, prune stamp, total fail-open | ~250 LOC + tests |
| `internal/telemetry/session.go` | the three-tier key, HMAC under the salt, the 20-min gap sessionizer used by the reporter | ~120 LOC |
| `internal/telemetry/report.go` | scan/decode/sort/sessionize, the nine signatures, text + JSON rendering | ~400 LOC |
| `internal/telemetry/export.go` + redaction test | aggregate-only bundle, allowlist key **and leaf** walk driven off the registry | ~150 LOC, test is the point |
| `internal/instance` | new `DigestIfSalted` (read-only, no `ensureSalt`) — see §1's gotcha | ~20 LOC |
| `internal/cli/dispatch.go` | begin/close around `Run` (`:40`) and the timing wrap around `runSub` (`:90`); the resolution points already hold every field | ~30 LOC |
| `cmd/selftracked/main.go` | the recover frame (§1) and registering the `telemetry` verb in the catalogue (`:35-38`) | ~25 LOC |
| `internal/scaffold/templates/hooks/pre-commit` | `SELFTRACKED_CALLER=hook` on five call sites | 5 lines |
| `internal/scaffold/templates/gitignore` + repo `.gitignore` | **nothing, if storage is XDG.** Only needed for an in-repo variant (`/.selftracked/telemetry/`). Both files ✓ read this pass | 0–2 lines |
| `internal/verify` | **no new rule.** Nothing enumerates `.selftracked/` contents (§3, verified ✓); a rule asserting the log's health would fail on read-only filesystems, contradicting fail-open | 0 |

Roughly **1000 LOC plus the amendment**, of which the redaction test and
the sessionizer carry all the risk.

### Spec sections the amendment must touch

Per non-negotiable 1 this travels as `openspec/changes/<name>/`, not as
code. The sections, from a grep of `docs/v0-spec.md` this pass ✓:

- **§6.1 Conventions (`:2226`)** — the new verb family, its `--json` success
  shape, and one normative sentence that telemetry failure never changes a
  verb's exit code. This is where the exit contract lives (`:2253`).
- **§6.2 Verb catalog (`:2432`)** — `telemetry` is a new member of the
  **closed** verb set; §1's "an agent never gets a verb that does not fully
  work" (`cmd/selftracked/main.go:32-34`) ✓ makes catalogue membership a
  spec fact, not an implementation detail.
- **§9 Repository layout (`:3151`)** — two edits: the hook script quoted at
  `:3381-3395` gains the `SELFTRACKED_CALLER=hook` prefix, and §9 gains one
  sentence naming the XDG log as an **out-of-repo, per-user operational
  file** — the layout diagram is exhaustive today, so a file class that is
  deliberately *not* in the tree needs to be stated somewhere, and §9 is
  where a reader looks. (An in-repo variant would instead add a line to the
  diagram at `:3155-3162` and to the gitignore audit at `:3165-3180`.)
- **§11.1 (`:3621`, salt paragraph at `:3840-3856`)** — the read-verb
  exception sentence must be amended or the read-only digest variant named,
  per §1's gotcha. **This is the one place the design is currently in
  conflict with a written spec sentence.**
- **§14 Privacy & publication (`:4078`)** — the closed vocabulary, what is
  never recorded, `DO_NOT_TRACK`, and the fact that the log is per-user and
  outside the repository so it is never published by a `git push`.
- **§17 Explicit deferrals (`:4373`)** — `stats` is listed there ✓ and
  `telemetry report` overlaps it in the reader's mind. Either say
  explicitly that `stats` (tracker-content statistics) and `telemetry`
  (tool-usage statistics) are different verbs answering different
  questions, or fold one into the other. Leaving both unqualified invites
  someone to implement `stats` as a duplicate.

No new §. An operational-file class is a §9 concern and a privacy concern,
and splitting it into a new section would leave two homes for one rule.

---

## Decisions this design needs from the owner

**D1. Does the invocation log exist at all, given that it is a per-session
behavioural trace and not a counter file?**
The base findings and q4 sanctioned *counters*. This is a different object:
timestamped, ordered, session-correlated. Nothing about it leaves the
machine without `telemetry export`, and export emits aggregates only — but
the local artifact is genuinely more revealing than what was previously
approved (it reconstructs the shape of a working day, which Go's weekly
bucketing was explicitly designed to prevent ?).
**Recommendation: yes, build it** — because the owner's actual question
("is the tracker used as designed") is ordinal, and every ordinal signature
in §4 is uncomputable from counters. The privacy cost is contained by the
fact that the trace never leaves the machine and the export layer is
aggregate-only, which is a stronger guarantee than Go's (Go's aggregates do
leave the machine).

**D2. XDG per-user log, or `.selftracked/telemetry/` per repo?**
§3 shows the fork mostly dissolves — one XDG log carrying `inst` serves both
per-project and cross-project questions, and verify is indifferent either
way ✓.
**Recommendation: XDG.** The residual argument for in-repo is that an
adopter can see and delete the file trivially, and that a shared machine
account does not blend two people's traffic. Both are real but minor; the
cross-project question is the one the owner actually asked, and only XDG
answers it without a discovery mechanism for finding every tracker on the
machine.

**D3. Does the scaffolded pre-commit hook mark itself with
`SELFTRACKED_CALLER=hook`?**
It costs five words and one spec edit (`docs/v0-spec.md:3381-3395` quotes
the script verbatim ✓). Without it the hook's own `prime`/`verify`/`dump`/
`state`/`stale` calls — five per commit, on every commit — are
indistinguishable from agent traffic and corrupt the "sessions without
prime first" and "verb frequency" signatures.
**Recommendation: yes**, in the same amendment. The alternative (filter by
heuristic in the reporter) is guessing at report time about something the
producer knows for certain.

**D4. Does `strk` depend on an undocumented Claude Code env var
(`CLAUDE_CODE_SESSION_ID`)?**
It is present and UUID-shaped in a Bash-tool subprocess ✓ but absent from
the public env-vars page ✓, so it can vanish without notice.
**Recommendation: use it, never require it.** The three-tier design (§2)
degrades to `CLAUDE_PID` and then to pure time-windowing, and the report
prints the `sess_src` histogram so a silent degradation is visible rather
than inferred. The alternative — refusing to touch undocumented surface —
buys nothing, since nothing breaks when it disappears.

**D5. Is the `PostToolUse` hook shipped alongside the binary log?**
It is the only way to learn *what* an agent mistyped, and it needs a shell
redactor that duplicates the verb registry's closed vocabulary.
**Recommendation: no, not for adopters.** Ship the binary log alone, and if
the mistyped-token signal proves necessary, get it as a closed enum
computed inside the binary from the registry (§5) rather than as a second,
drift-prone copy of the vocabulary in a hook script. Owner-local use of the
hook for the owner's own projects is a separate, lower-stakes call.
