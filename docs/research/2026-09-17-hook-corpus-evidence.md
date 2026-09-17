# Hook corpus evidence base for the correlation scope (S8)

Date: 2026-09-17. Epic `telemetry`, story S8. Scope: republish, as one
tracked document, the load-bearing facts a private probe corpus already
established about the Claude Code hook event stream — the event
inventory, the studied/awaited delta, and the measured conclusions a
later S8 amendment (correlating a journal row with the agent and turn a
`strk` call belongs to, via a hook the tracker would ship) needs to cite
by `file:line`. This document proposes no amendment text and settles no
question itself. Every `internal/telemetry` citation below was read at
the current HEAD (`1b0750b`) at the time of writing.

## 0. Method

A fail-open probe hook, subscribed to the full documented hook-event set
in this repository's own Claude Code settings, recorded event names,
payload key names and value shapes only — never values, never command or
prompt text — across this repository's own sessions starting
2026-09-15. The probe's own analysis script re-derives every count in
§1–§2 from the recorded log at any time; no count below was hand-copied
between documents. The event inventory in §1 is a literal name list read
out of the installed CLI itself, not a model's recollection, and is
authoritative only for the CLI build it was read from — the source notes
it needs re-extracting after every CLI upgrade.

## 1. The event inventory (33 events)

Thirty-three named hook events exist in the CLI build the probe was run
against. Twenty-eight of them are subscribed in this repository's local
hook configuration; the remaining five are not subscribed at all. Of the
28 subscribed, the probe's own delta report — run at 2026-09-15T23:30Z,
after a dedicated print-mode battery aimed at the still-unobserved
events — classes each as **STUDIED** (≥3 events seen across ≥2 sessions),
**THIN** (seen, but below that bar), or **AWAITED** (subscribed, zero
events seen). The four classes below are populated **exhaustively and
exactly** from the source documents' own explicit lists — the STUDIED and
THIN rows are the two count tables the probe's first-pass note gives
directly; the AWAITED row is that same note's own explicit list of the
twelve events still unobserved after its dedicated battery; the
UNSUBSCRIBED row is the five events the event catalog itself marks
`unsubscribed`. The arithmetic checks: 11 + 5 + 12 + 5 = 33.

| Event | Correlation-carrying payload keys (as documented/observed) | Class |
|---|---|---|
| `PreToolUse` | `session_id`, `prompt_id`, `tool_use_id`; `agent_id`/`agent_type` when the call originates inside a subagent | STUDIED |
| `PostToolUse` | same as `PreToolUse`, plus `duration_ms` | STUDIED |
| `PostToolUseFailure` | same as `PostToolUse`, plus `error` (first line carries an exit-status marker) and `is_interrupt`; no numeric exit-code field on any tool event | STUDIED |
| `PostToolBatch` | no tool-name matcher; each `tool_calls[]` entry carries `tool_name`, `tool_use_id`, `tool_input`, `tool_response` — session/prompt-level correlation fields on the outer event were not itemized in the sources (not measured) | STUDIED |
| `SubagentStop` | `session_id`, the spawning turn's `prompt_id`, `agent_id`, `agent_type`, `agent_transcript_path`, `stop_hook_active`, `last_assistant_message`; **no `tool_use_id`** | STUDIED |
| `UserPromptSubmit` | `session_id`, `prompt_id`; also fires for a harness-synthesised prompt with no accompanying human keystroke, observed once | STUDIED |
| `SubagentStart` | `session_id`, the spawning turn's `prompt_id`, `agent_id`, `agent_type`; **no `tool_use_id`** | STUDIED |
| `InstructionsLoaded` | `file_path`, `load_reason`, `memory_type`; session/prompt correlation fields not itemized beyond the common set (not measured) | STUDIED |
| `SessionStart` | `session_id`, `source`; `prompt_id` present on only a minority of observed instances (the field is documented as absent before the first user input) | STUDIED |
| `Stop` | `session_id`; other correlation fields not itemized beyond the common set (not measured) | STUDIED |
| `SessionEnd` | `session_id`, `reason`, the session's last `prompt_id` | STUDIED |
| `Notification` | `notification_type`, `message`; correlation fields not itemized (not measured) | THIN |
| `PreModelSwitch` | `from_model`, `to_model`, context/cache/pricing fields per the event catalog; correlation fields not itemized (not measured) | THIN |
| `PostModelSwitch` | as `PreModelSwitch` | THIN |
| `ConfigChange` | `source` (observed value: a plugin-install trigger); other fields not itemized (not measured) | THIN |
| `PermissionRequest` | `tool_name`, `tool_input`, `permission_suggestions`, `prompt_id`, `permission_mode`, `cwd`, `effort`, `transcript_path`; **no `tool_use_id`**, so it cannot be joined to its own blocked tool call except through the triple `(prompt_id, tool_name, tool_input)` | THIN |
| `StopFailure` | not measured — zero events observed | AWAITED |
| `PermissionDenied` | not measured — zero events observed even under a rule that blocked a call | AWAITED |
| `PreCompact` | not measured — zero events observed | AWAITED |
| `PostCompact` | not measured — zero events observed | AWAITED |
| `TaskCreated` | not measured — did not fire for a background task or an agent spawn | AWAITED |
| `TaskCompleted` | not measured — as `TaskCreated` | AWAITED |
| `UserPromptExpansion` | not measured — a print-mode prompt containing a file reference did not expand and fired nothing; expansion looks like an interactive-UI-only step | AWAITED |
| `Setup` | not measured — zero events observed | AWAITED |
| `CwdChanged` | not measured — zero events observed | AWAITED |
| `DirectoryAdded` | not measured — zero events observed | AWAITED |
| `FileChanged` | not measured — did not fire for a `Write` tool call or a shell-side file append | AWAITED |
| `TeammateIdle` | not measured — zero events observed; this project does not use in-process agent teams | AWAITED |
| `WorktreeCreate` | not subscribed | UNSUBSCRIBED |
| `WorktreeRemove` | not subscribed | UNSUBSCRIBED |
| `Elicitation` | not subscribed | UNSUBSCRIBED |
| `ElicitationResult` | not subscribed | UNSUBSCRIBED |
| `MessageDisplay` | not subscribed | UNSUBSCRIBED |

## 2. The studied/awaited delta

- **STUDIED (11):** `PreToolUse`, `PostToolUse`, `PostToolUseFailure`,
  `PostToolBatch`, `SubagentStop`, `UserPromptSubmit`, `SubagentStart`,
  `InstructionsLoaded`, `SessionStart`, `Stop`, `SessionEnd`. These are
  the eleven events with a non-trivial count in the probe's own
  first-pass count table, taken from a window spanning seven distinct
  harness sessions.
- **THIN (5):** `Notification`, `PreModelSwitch`, `PostModelSwitch`,
  `ConfigChange`, `PermissionRequest` — seen at least once, below the
  ≥3-events/≥2-sessions bar the probe's delta report applies.
- **AWAITED (12):** `StopFailure`, `PermissionDenied`, `PreCompact`,
  `PostCompact`, `TaskCreated`, `TaskCompleted`, `UserPromptExpansion`,
  `Setup`, `CwdChanged`, `DirectoryAdded`, `FileChanged`, `TeammateIdle`
  — subscribed, zero events observed even after a dedicated print-mode
  battery aimed at forcing several of them.
- **UNSUBSCRIBED (5):** `WorktreeCreate`, `WorktreeRemove`,
  `Elicitation`, `ElicitationResult`, `MessageDisplay` — never wired to
  the probe at all; the source's own judgement for all five is that no
  telemetry question stands behind them for this project today.

This delta is a snapshot at the probe's stated timestamp
(2026-09-15T23:30Z); the corpus has continued to grow since, and the
delta is only as current as the last time the probe's own analysis
script was re-run against it.

## 3. The nine measured conclusions

Each conclusion below is stated with the measurement that backs it, as
recorded by the probe's first-pass note. None restates a value, an id or
command/prompt text from the corpus.

**C-1 — the session key is available without any hook.** Every Bash
tool call runs with an environment variable equal to the harness's own
session id — the same value the hook payloads carry as `session_id`.
Measurement: confirmed by direct comparison of the two within one
measured session (n = 1 session; window: 2026-09-15). This parallels
`internal/telemetry/detect.go:107-116` (`sessionKey`), which already
reads the same environment variable, digests it, and records the
digest rather than the value, and `internal/telemetry/detect.go:21`
(`envClaudeSess = "CLAUDE_CODE_SESSION_ID"`), the constant naming it.

**C-2 — but the environment cannot say WHICH agent called.** A
subagent's tool-call environment carries the PARENT's session id and no
agent-identifying variable at all. Measurement: confirmed with one
subagent instance spawned for the purpose (n = 1 subagent call; window:
2026-09-15) — identical session-id value to the parent, no agent-id
environment variable present. Per-agent attribution of a `strk` call
therefore has no environment-only fix; it needs a value injected by a
hook that fires inside the subagent, which the probe separately
confirmed is possible for a `PreToolUse` hook on `Bash` (§4 below,
C-6).

**C-3 — a privacy rule the data forces.** The same tool-call environment
also carries an account-linked session identifier distinct from the
harness session id (plus a local messaging socket and token). Because
that identifier is present in the same environment block as the useful
session id, only a NAMED ALLOWLIST of environment markers may ever be
recorded by a journal reading this environment — never the environment
wholesale. `internal/telemetry/detect.go:47-49` already applies exactly
this pattern for the CLI's own process environment (a fixed `allowlist`
slice of seven variable names, each recorded as a presence boolean,
never a value, per `internal/telemetry/detect.go:53-60`); any hook-fed
extension of that allowlist inherits the same constraint.

**C-4 — "a session" in the hook stream is not "a working session."**
Clearing the conversation mints a brand-new harness session id
mid-work; the boundary is visible as an end/start pair on adjacent
events, but the start side does not name the session id it replaced —
only that the boundary was a clear. Measurement: one observed
clear-boundary pair (n = 1 occurrence; window: 2026-09-15). Any
journal metric stated "per session" must say whether it counts harness
session ids or an owner's working session spanning several of them.

**C-5 — the event stream's own schema is not stable within one session
id.** A live widening of the hook subscription list took effect inside
an already-running session within roughly twenty seconds of the
settings file changing, with no restart. Measurement: one observed
widening, timed against the settings file's own modification time (n =
1 occurrence; window: 2026-09-15). A `ConfigChange` event announces the
change when it is a plugin-install trigger (one observed instance).
Anything a journal builds from this stream needs to tolerate a
mid-session shape change.

**C-6 — a `PreToolUse` hook on `Bash` can rewrite the tool's input
before execution, and this was directly exercised.** The rewrite
mechanism the probe used to prove per-agent injection is possible is
also the one the official hook documentation describes for input
rewriting: it replaces the whole input object rather than merging into
it, so a rewriting hook must echo back the fields it does not change.
Measurement: exercised in an interactive session as part of the probe's
own instrumentation (n = 1 measured session; window: 2026-09-15),
consistent with the publicly documented contract at
`code.claude.com/docs/en/hooks`.

**C-7 — a refused tool call is visible to the hook stream but not to
the binary.** A call blocked before execution shows up in the hook
stream as a "before" event with no matching "after" event, plus (when
the block is a permission gate rather than a disallow rule) a distinct
permission-request event carrying no `tool_use_id` of its own.
Measurement: reproduced in two blocking configurations of the
print-mode battery, three forced refusals in all (two under a
permission gate, one under a disallow rule; window: 2026-09-15). Because a refused call never reaches the binary,
the CLI's own invocation journal cannot record it by any means; a hook
is the only source for "what an agent tried and was refused."

**C-8 — a subagent's own stop event is not a reliable count of
subagents.** The population of stop-side events attributable to an
announced subagent start is a small minority of the total stop-side
events observed; the majority carry no matching start and an empty
agent-type field. Measurement: counted over the full first-pass corpus
window (2104 tool events at the count's cutoff, 766 stop-side subagent events, 98
matched starts; seven sessions; window 2026-09-15T15:30:55Z–23:00Z, per
the probe's own count table) — the start-side event is the reliable
count, the stop-side event is not, and must be filtered against an
announced start before being treated as one.

**C-9 — the two record-shape markers already in the S7 backlog are
untouched by any of this.** The caller marker (task #321) and the help
marker (task #322) are properties of the invocation the binary itself
resolves, recorded inside the journal record the binary already writes
(`docs/v0-spec.md:2770-2789`, the `cmd`/`caller` groups). What a hook
adds is WHO called and IN WHICH TURN — an external correlation key —
not WHAT was called; the two backlogged markers and any hook-supplied
correlation field are additive, not overlapping. Not an independent
measurement — a structural observation over the other eight.

## 4. What this implies for S8 — open questions, no recommendations

- Which unit does a hook-derived journal row key on — a single tool
  call, a batch, a turn, or a prompt? The corpus supports building a
  correlation key at any of these granularities; they differ by roughly
  two orders of magnitude in volume within the same window (§3, C-8's
  count table).
- Which identity tuple does a hook-injected marker carry, and what does
  a row do when part of the tuple is absent — specifically, a
  main-loop call, which has no `agent_id` at all?
- How does a journal reading this stream tell a crew-spawned subagent
  from the population C-8 describes as unannounced, and what does
  filtering against `SubagentStart` cost to maintain?
- Given C-4, is a harness session id the right aggregation unit for a
  journal correlation field, or does S8 need to reconstruct an
  owner-sense "working session" across a clear boundary some other way?
- Given C-5, what does a journal row do with a call made in the window
  where the hook subscription set itself just changed?
- Given C-7, does S8 want the journal (or a sibling record fed by the
  same hook) to represent a refused call at all, given the binary
  itself structurally cannot see one?
- Given C-3, which exact names join the existing
  `internal/telemetry/detect.go:47-49` allowlist, and does a hook-fed
  marker live in the same `env` group or a new one?
- Which of the twelve AWAITED and five THIN events in §1–§2 are worth a
  permanent subscription for S8's purpose, versus being dropped once
  the specific question behind each one is answered?

## Not measured

Two claims recorded in the source material are not probe measurements
and are excluded from §3. First, when the `agent_id` / `agent_type`
fields reached `PreToolUse`/`PostToolUse`: the Claude Code changelog
lists "Added `agent_id` (for subagents) and `agent_type` (for subagents
and `--agent`) to hook events" in its release of 2026-03-05, while a
second reading of the same question, against a narrower changelog
window, left it unverified; the release date is a documented fact, not
a measurement here. Second, whether `SessionEnd` fires on an interrupted
or crashed session: unverified, in contrast to `Stop`, which is
documented not to fire on a user interrupt.
