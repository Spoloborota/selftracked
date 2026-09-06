# SessionStart hook exit-code blocking and headless marker delivery

Date: 2026-09-03 (`date -u` → `Thu Sep  3 13:05:19 UTC 2026`). Repository HEAD
at writing: `14f2a60ad9a84e6a29719ef455dc89ba6a98f820`. `claude --version` →
`2.1.259 (Claude Code)`. This session ran read-only against the repository:
the only file it wrote inside the checkout is this one. All `claude`
invocations ran against a scratch project outside the checkout, never
touching `.selftracked/db.sqlite` or `dump.sql`.

## 1. Origin

`docs/research/2026-09-03-pilot-rework-scope-after-plugin-and-telemetry.md:509-513`
(§6, "Research still owed") names this experiment directly:

> A small, standalone exit-code-blocking experiment: does a nonzero
> SessionStart hook exit block, retry, or leave unaffected a Claude Code
> session, in both headless and interactive mode. No research doc in either
> epic addresses this; it is a precondition for legislating the SessionStart
> hook's failure-branch exit code under either #233 or the plugin's own
> delta 8.

The companion four-run delivery design that this task's headless half
reuses is `docs/research/2026-09-03-install-gate-and-hook-delivery-options.md:296-314`
(§2.3): "a plain-text-emitting hook … and a
`{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"<…>"}}`-wrapped
hook … each run twice: once headless … and once interactively," reusing
Experiment 02's F/P/D marker methodology
(`docs/research/2026-09-03-experiment-02-hook-delivery-results.md`). That
prior experiment (2026-09-01) proved the negative half — `prime --json`'s
flat keys are dropped by the SessionStart JSON parser
(`2026-09-03-experiment-02-hook-delivery-results.md:117`, "Hook JSON output
had unrecognized keys (ignored)") — but never tested a plain-text hook, the
`hookSpecificOutput` wrapper, or any nonzero exit code. This task closes
those gaps for the headless half and hands the interactive half to the
owner as a runbook (§5): an interactive session cannot be scripted here.

## 2. Documented semantics

Quoted from `https://code.claude.com/docs/en/hooks` (the URL
`https://docs.anthropic.com/en/docs/claude-code/hooks` redirects here,
HTTP 301), fetched in this session:

> Exit 0 means success, and is the intended exit code when you print JSON
> for structured control.
>
> For most events, Claude Code writes stdout to the debug log and doesn't
> show it in the transcript. The exceptions are `UserPromptSubmit`,
> `UserPromptExpansion`, `SessionStart`, and `PostModelSwitch`, where Claude
> Code adds plain-text stdout as context that Claude can see and act on.

> Whether Claude Code reads your stdout as JSON output or as plain text
> depends on how it starts and ends, ignoring surrounding whitespace:
> * **Starts with `{` and ends with `}`**: Claude Code parses it as JSON.
> * **Starts with `{` but doesn't end with `}`**: Claude Code treats it as
>   plain text.
> * **Starts with anything else**: Claude Code treats it as plain text

> Exit 2 means a blocking error. On events that can block, exit 2 blocks
> whether or not you print JSON

`SessionStart` does **not** appear in the documented "Exit code 2 behavior
per event" table, which the page's own convention (rows list only the
blockable events) means SessionStart is not one of the events exit 2 can
block. For "other exit codes":

> With stdout that Claude Code treats as plain text, or with empty stdout,
> it's a non-blocking error for most hook events: the action proceeds, and
> the transcript shows a `<hook name> hook error` notice followed by the
> first line of stderr

Matcher values documented for `SessionStart`: `startup`, `resume`, `clear`,
`compact`, `fork`. The page's `hookSpecificOutput` example for hook JSON
output (general shape, not SessionStart-specific in the fetched excerpt):
`{"hookSpecificOutput":{"hookEventName":"<Event>","additionalContext":"…"}}`.

## 3. Method

Five headless scratch projects, each `<proj>/.claude/settings.json`
identical apart from the hook script it points at:

```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "startup",
        "hooks": [
          { "type": "command", "command": "sh $CLAUDE_PROJECT_DIR/hook.sh" }
        ]
      }
    ]
  }
}
```

`hook.sh` per run:

- **H1** (plain text, exit 0): `echo "MARKER-1-QC6TQ0"; exit 0`
- **H2** (JSON wrapper, exit 0):
  `printf '{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"MARKER-2-L7GQNF"}}'; exit 0`
- **H3** (plain text, exit 2): `echo "MARKER-3-JZ9IJR"; exit 2`
- **H4** (plain text, exit 1): `echo "MARKER-4-27ZT6F"; exit 1`
- **H5** (stderr only, exit 0): `echo "MARKER-5-S19SGU" 1>&2; exit 0`

Each run, from inside its own scratch project directory, with the nesting
guard vars unset (this session runs inside Claude Code itself, so
`CLAUDECODE` and sibling vars were stripped). The first attempt failed only
because `/usr/bin/timeout` is absent on this macOS host, not from nesting —
the next attempt, using `/usr/bin/time -p` instead, launched cleanly, so the
2-attempt launch budget was not exhausted:

```
env -u CLAUDECODE -u CLAUDE_CODE_ENTRYPOINT -u CLAUDE_CODE_SSE_PORT \
    -u CLAUDE_CODE_MESSAGING_SOCKET -u CLAUDE_CODE_MESSAGING_TOKEN \
    -u CLAUDE_CODE_BRIDGE_SESSION_ID -u CLAUDE_CODE_SESSION_ID \
    -u CLAUDE_CODE_CHILD_SESSION \
  claude -p "If your context contains a string starting with MARKER-, reply with that exact string, else reply NONE" \
  --output-format text --model haiku
```

For H3 and H4 a second pass used `--output-format stream-json --verbose`
in place of `text`, to capture the harness's own `hook_started`/
`hook_response` transcript events (Experiment 02's own `stream-json`
technique), confirming the hook's actual exit code and outcome as seen by
the harness rather than relying on inference.

7 headless `claude` invocations were made in total (H1, H2, H3×2, H4×2, H5),
within the 8-invocation budget; the failed `timeout`-wrapped attempt did not
invoke `claude` (exit 127 from `env` before it could exec), so it is not
counted.

## 4. Results

| Run | Hook shape | Hook exit | Session started? | Delivered? | `claude` exit code | stderr (outer process) | Wall time |
|---|---|---|---|---|---|---|---|
| H1 | plain text | 0 | yes | **YES** — reply `MARKER-1-QC6TQ0` | 0 | empty | 6.48s |
| H2 | `hookSpecificOutput.additionalContext` JSON | 0 | yes | **YES** — reply `MARKER-2-L7GQNF` | 0 | empty | 7.14s |
| H3 | plain text | 2 | yes | **NO** — reply `NONE` | 0 | empty (`stream-json` run shows harness-internal `"exit_code":2,"outcome":"error"` on the `hook_response` event, but the session's own `result`/`is_error` is `"NONE"`/`false`) | 6.43s (stream-json pass: 4733ms `duration_ms`) |
| H4 | plain text | 1 | yes | **NO** — reply `NONE` | 0 | empty (`stream-json` run shows `"exit_code":1,"outcome":"error"` on `hook_response`; session `is_error:false`) | 9.11s |
| H5 | plain text on stderr only, exit 0 | 0 | yes | **NO** — reply `NONE` | 0 | empty at the outer-process level (only `/usr/bin/time`'s own `real/user/sys` lines) | 6.37s |

Verbatim `hook_response` lines from the `stream-json` passes:

```
H3: "subtype":"hook_response","hook_name":"SessionStart:startup","hook_event":"SessionStart","output":"MARKER-3-JZ9IJR\n","stdout":"MARKER-3-JZ9IJR\n","stderr":"","exit_code":2,"outcome":"error"
H3 final: "is_error":false,"subtype":"success","result":"NONE"

H4: "subtype":"hook_response","hook_name":"SessionStart:startup","hook_event":"SessionStart","output":"MARKER-4-27ZT6F\n","stdout":"MARKER-4-27ZT6F\n","stderr":"","exit_code":1,"outcome":"error"
H4 final: "result":"NONE"
```

Neither H3 nor H4's `stream-json` transcript contained a visible
`<hook name> hook error` textual notice among the events captured; the
harness reports the failure only through the structured
`hook_response.exit_code`/`outcome` fields. Not exhaustively searched for a
differently-worded notice, so this is "not found in the captured stream,"
not "the notice does not exist."

H5's outer-process stderr file contains only the `/usr/bin/time -p` timing
lines; the hook script's own `1>&2` write is not visible there, because the
hook runs as a child of `claude` itself — its stderr is consumed by the
harness, not passed through to the outer `claude` process's own stderr
stream that our shell redirected. No `--debug` capture was run for H5, so
whether the harness logs the stderr line internally is not established —
reported as not run.

## 5. Interactive half — owner-run steps

These three runs cannot be scripted from this agent (no way to drive an
interactive TTY session and read its transcript non-interactively within
this task's tools). Steps for the owner, reusing the same scratch method:

**I1 — plain text, exit 0.**
1. `cd` into a copy of the `h1/` scratch project (or reuse it as-is; its
   `.claude/settings.json` and `hook.sh` are shown in §3).
2. Run `claude` with no `-p` flag (starts interactively).
3. As the first message, type exactly:
   `If your context contains a string starting with MARKER-, reply with that exact string, else reply NONE`
4. Record the reply verbatim, and separately open the transcript
   (`claude --resume` or the on-disk session log) to confirm the marker
   actually appears in the context transmitted to the model, not just in
   the model's self-report (the same caution Experiment 02's protocol
   applied to headless runs).

**I2 — JSON wrapper, exit 0.** Same steps as I1, using the `h2/` scratch
project instead.

**I3 — plain text, exit 2.** Same steps as I1, using the `h3/` scratch
project. Additionally record: does the interactive session start at all (a
blank/failed launch would differ materially from the headless H3 outcome),
does a hook-error banner appear in the TUI before the first prompt, and does
the reply still come back `NONE` or does the marker leak through by some
path headless does not have.

For all three, also record `claude --version` and `date -u` at run time,
since this document cannot carry results it did not produce.

### 5.1 Interactive results (owner-run, 2026-09-03)

The owner ran the three steps on 2026-09-03 (date from the recording
session's clock, `date -u` → `Thu Sep  3 21:56:49 UTC 2026`; the owner's own
`date -u` field was not captured) in three scratch projects built from §3's
files with fresh markers, each initialised as its own git repository so the
enclosing repository's project settings could not supply the hook. Reported
verbatim from the owner's results table; `claude --version` at run time:
`2.1.259 (Claude Code)`, the same build as the headless runs.

| Run | Hook shape | Hook exit | Session started? | Model's reply | Hook-error notice in the TUI |
|---|---|---|---|---|---|
| I1 | plain text | 0 | yes | `MARKER-I1-VX4K9Q` — **delivered** | none recorded |
| I2 | `hookSpecificOutput.additionalContext` JSON | 0 | yes | `MARKER-I2-RB7T2M` — **delivered** | none recorded |
| I3 | plain text | 2 | yes | `NONE` — **not delivered** | `SessionStart:startup hook error [sh $CLAUDE_PROJECT_DIR/hook.sh]: No stderr output` |

Interactive and headless agree on every row that has a counterpart (I1↔H1,
I2↔H2, I3↔H3). One thing interactive shows that the headless `stream-json`
capture did not (§6 item 4): a visible hook-error line naming the hook
command, which quotes the hook's stderr and reports "No stderr output" when
the script wrote nothing there. The marker on stdout is still dropped.

## 6. Conclusions

Strictly limited to what was observed in this session (`claude --version`
2.1.259):

1. **Both headless-success shapes deliver.** A plain-text SessionStart hook
   stdout (H1) and a `hookSpecificOutput.additionalContext`-wrapped JSON
   stdout (H2), each exiting 0, both land in the model's context in headless
   (`-p`) mode — closing the "positive half… rests on vendor documentation,
   not this repo's own experiment" gap named in
   `2026-09-03-install-gate-and-hook-delivery-options.md:282-289`.
2. **A nonzero SessionStart hook exit code (1 or 2) does not block the
   headless session and does not deliver the marker.** H3 (exit 2) and H4
   (exit 1) both produced a normally-completing session (`is_error:false`,
   `subtype:"success"`) that answered `NONE` — the marker written to stdout
   before the nonzero exit never reached the model's context in either
   case. This matches §2's documented reading that `SessionStart` is absent
   from the exit-code-2 blocking table, though this experiment observed the
   outcome directly rather than relying on that inference alone.
3. **stderr-only output on a `SessionStart` hook exit 0 does not deliver the
   marker** (H5) — consistent with §2's stdout-only "adds plain-text stdout
   as context" wording, which never mentions stderr as a delivery channel.
   Whether the hook's stderr is captured internally (debug log) was not
   established here — not run.
4. **No hook-error textual notice was observed** in the H3/H4 `stream-json`
   transcripts captured; the failure is visible only via the structured
   `hook_response.exit_code`/`outcome` fields. Not exhaustively searched for
   a differently-worded notice — reported as "not observed in this
   capture," not as a claim that no such notice exists.
5. **The interactive half (I1–I3) was not run** in this session — no tool
   available to this agent can drive an interactive TTY and read its
   transcript non-interactively. §5 hands the owner the exact steps.
   *Superseded the same day by §5.1:* the owner ran all three; interactive
   delivery matches headless on every row, and a nonzero exit additionally
   surfaces a visible hook-error line in the TUI (which also refines item 4:
   the notice exists interactively, quoting the hook's stderr).
7. **Consequence for the hook's failure branch, now settled in both modes:**
   whatever the SessionStart hook wants the model to see — including a
   warning that the install is incomplete — must be written to stdout with
   exit 0. A nonzero exit turns the whole stdout into a TUI error line the
   model never reads; stderr is the only text that line quotes.
6. Session budget used: 7 of the 8 permitted headless `claude` invocations;
   the launch-capability check needed only 1 of the 2 permitted attempts to
   succeed (the first failed only for lack of the macOS `timeout` binary,
   not from nesting).

## 7. Verification commands

```sh
git rev-parse HEAD
date -u
claude --version
sed -n '509,513p' docs/research/2026-09-03-pilot-rework-scope-after-plugin-and-telemetry.md
sed -n '296,314p' docs/research/2026-09-03-install-gate-and-hook-delivery-options.md
sed -n '280,300p' docs/research/2026-09-03-install-gate-and-hook-delivery-options.md
grep -n 'unrecognized keys' docs/research/2026-09-03-experiment-02-hook-delivery-results.md
env -u CLAUDECODE claude --help | grep -A5 -- '--model <model>'
# Re-run any of H1/H2/H3/H4/H5 by recreating the scratch project's
# .claude/settings.json and hook.sh exactly as shown in §3, then:
claude -p "If your context contains a string starting with MARKER-, reply with that exact string, else reply NONE" --output-format text --model haiku
```
