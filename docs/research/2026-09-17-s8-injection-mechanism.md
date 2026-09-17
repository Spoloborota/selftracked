# S8 injection mechanism — the wider solution space

Date: 2026-09-17. Epic `telemetry`, story S8. Question: how does each
journal record learn which Claude Code agent and which turn a `strk`
invocation belongs to? This document widens §2 of
`docs/research/2026-09-17-s8-correlation-options.md` (cited as "options")
and does not redo its measurements (options §2.1) or the evidence base
(`docs/research/2026-09-17-hook-corpus-evidence.md`, cited as
"evidence"). It proposes no amendment text. Repository citations were
read at HEAD `d9c7fa2`. Claude Code contracts are quoted from the public
pages `code.claude.com/docs/en/hooks`, `/permissions`, `/settings` and
`/env-vars`, read on 2026-09-17, by section, since they carry no stable
line numbers.

## 1. The constraint, restated once

- The binary's environment names the session, not the agent: the
  env-vars page says `CLAUDE_CODE_SESSION_ID` is "Set automatically to
  the current session ID in Bash and PowerShell tool subprocesses … this
  matches the `session_id` field in the hook JSON input". A subagent's
  calls carry the parent's value (evidence C-2, `:121-130`).
- Per-call ids exist only in hook input. The hooks page ("Hooks from
  settings files…"): tool events inside a subagent carry "the `agent_id`
  and `agent_type` common input fields that identify the subagent";
  `tool_use_id` and `prompt_id` are in the PreToolUse example input.
- The core requirement is exactness under concurrent subagents; the
  standing principle is to refuse rather than guess (`.claude/CLAUDE.md`,
  "Decision forks").
- The writer is fail-open: "no verb changes its exit code or its output
  because of it" (`docs/v0-spec.md:2815-2819`). The journal never holds
  an environment variable's value (`docs/v0-spec.md:4794-4797`); the
  `env` group is a closed name allowlist
  (`internal/telemetry/detect.go:42-49`).

## 2. Inventory of mechanisms

**M1 — a documented per-call or per-agent environment variable.** None
exists. The env-vars page documents the session id above and
`CLAUDE_CODE_CHILD_SESSION`, "Set to `1` in subprocesses Claude Code
spawns via the Bash, PowerShell, and Monitor tools, hook commands…",
which is a boolean, not an id. No variable names an agent, a tool call
or a turn. Verdict: not available; this is options (C), defer.

**M2 — `CLAUDE_ENV_FILE`.** Per session, not per call: "`CLAUDE_ENV_FILE`
is available for SessionStart, Setup, CwdChanged, and FileChanged
hooks. Other hook types don't have access to this variable" (hooks page,
"Persist environment variables"). The file is per session, not per
call. Verdict: cannot carry an agent id.

**M3 — environment prefix via `updatedInput` (options A).** Measured to
break wildcard allow rules on a non-built-in command (options §2.1); the
permissions page ("Wrappers"): "An allow rule won't match past an
assignment of any other variable." The known-safe variable list is not
documented, and not configurable ("This wrapper list is built in and is
not configurable"). Verdict: out.

**M4 — any rewrite paired with `"allow"` (options A′, D′).** The hooks
page ("PreToolUse decision control"): `"allow"` "skips the permission
prompt"; only "Deny and ask rules … are still evaluated". It grants an
approval the adopter never gave. Verdict: out.

**M5 — a hidden correlation flag via `updatedInput` (options D) and its
variants.** The hooks page: Claude Code "evaluates permission rules …
against the input your hook returns, not the input Claude sent".
- **D-mid** (options' form): the flag goes right after the positionals,
  before the caller's flags. Measured: `Bash(<cmd> *)` keeps matching,
  exact rules stop (options §2.1).
- **D-lead**: `strk --x-corr=… show 12`. `resolveVerb` takes `args[0]` as
  the verb (`internal/cli/dispatch.go:396`), so the parser changes, and a
  prefix rule `Bash(strk show *)` no longer matches because the rule
  matches "the whole command text" (permissions page, "Bash"). Out.
- **D-tail**: appended. Unsafe after a caller's `--` or a valueless flag
  (options, "Argument injection against the code and the docs"). Out.
- **D-digest**: as D-mid, but the hook passes `digest12` values, not raw
  ids. The command text, which a denial echoes (options §2.1 run a), then
  carries no raw harness id. Same permission profile as D-mid. Adopted
  as a refinement (§5).
- **D-nonce**: the flag carries a random nonce, the ids go to a spool
  file keyed by it. Same permission profile as D-mid plus a second
  writer; its only gain (shorter argv) D-digest already delivers. Out.

**M6 — sidecar joined by time window (options B).** Ambiguous whenever
two agents in one session run Bash at once. Out by the principle.

**M7 — an argv-keyed spool consumed by the binary (new).** The hook
leaves the command untouched. For each `strk` invocation it can lex, it
writes an entry keyed by `digest(session id, argv)` and holding the ids.
`strk` computes the same key from `CLAUDE_CODE_SESSION_ID` and its own
`os.Args`, claims the single matching entry by an atomic rename, and
records its ids. Two entries under one key mean ambiguity: take none.
- **Gains.** No permission contact at all, no CLI surface change, no
  version-skew refusal (an older binary ignores the spool), and compound
  commands can be correlated (the key does not depend on the text around
  the invocation).
- **Undetectable misattribution remains in three realistic cases.** Each
  needs two calls in one session with byte-identical argv:
  1. The other call's hook did not write: it timed out ("A timed-out
     `command` … hook doesn't block the tool call", hooks page,
     "Timeouts") or could not start (exit 127, "the action proceeds",
     "Other exit codes").
  2. The other call is not lexable, for example `strk show "$ID"`. The
     hook cannot key it, but its argv expands to the pending entry's key.
  3. The other invocation is nested, for example a script or `make`
     target that runs `strk`. The `if` filter never fires for it, yet
     the binary sees a matching key.

  Case 2 is closable with an "unkeyed pending" marker that blocks every
  claim in the session until PostToolUse clears it. Cases 1 and 3 are
  not closable without running the hook on every Bash call and poisoning
  on every concurrent one. That loses correlation exactly in the
  concurrent case S8 exists for.
- **Orphans.** A call refused at the permission step leaves its entry
  behind. `PermissionDenied` "only fires in auto mode: it doesn't run
  when you manually deny a permission dialog … or when a `deny` rule
  matches" (hooks page, "PermissionDenied"). Cleanup therefore needs a
  TTL. An interactive prompt can wait for minutes after PreToolUse,
  which fires before the permission flow ("Runs after Claude creates tool
  parameters and before processing the tool call"), so the TTL must be
  long. An orphan then turns a later identical call into ambiguity for
  that whole period.
- **Lexing.** The hook must reproduce the shell's word splitting exactly,
  or the keys never meet. That is the same lexer D needs.
- **Verdict.** A close second. It trades D's permission and skew costs
  for a rare but *silent* guess, which the principle forbids.

**M8 — PostToolUse join keyed by an argv digest (new, B′).** The binary
records `digest(argv)` in every row. A PostToolUse or PostToolUseFailure
hook writes `(tool_use_id, agent, turn, argv digests of the command)`,
and analysis joins them. The spec forbids changing a verb's output
(`docs/v0-spec.md:2818-2819`), and `updatedToolOutput` "only changes
what Claude sees. The tool has already run" (hooks page, "PostToolUse
decision control"), so nothing can travel back into the row. Its
ambiguity is M7's, detected later. It adds a second file format and an
offline joiner. Verdict: dominated by M7.

**M9 — `CLAUDE_CODE_SHELL_PREFIX` wrapper (new).** The env-vars page says
it wraps "Bash tool calls, hook commands, status line commands, and
stdio MCP server startup commands", and that "`$1` contains the full
shell invocation Claude Code assembles, including environment setup,
not only the command". The wrapper sees text, not ids, so it still
needs M7's spool and inherits M7's residuals. It is a user-level variable
that wraps every subprocess, which is not something a tracker should
install. Verdict: out.

**M10 — process ancestry (`ppid` chain).** No documented contract ties a
process ancestor to an agent. The shell wrapper's form is undocumented
(M9's quote). Reading another process's argv is platform-specific,
against the stdlib-only rule (`internal/telemetry/detect.go:73-75`).
C-2 shows that subagents share the session, and nothing documented
separates their process trees. Verdict: out, as not robust.

**M11 — PreToolUse on the `Agent` tool, rewriting the subagent's prompt
to tell it its identity.** The model would have to type the id itself.
That is advisory, carries no turn or call id, and the `agent_id` is not
in the Agent tool's input before the spawn. Verdict: out.

**M12 — `strk` behind an MCP server.** It changes the product's calling
contract (a CLI verb set, `PROMPT.md:257-262`), and no
documented MCP request field carries the agent id. Verdict: out.

**M13 — PermissionRequest observer (auxiliary, not a carrier).**
"PermissionRequest hooks receive `tool_name` and `tool_input` fields like
PreToolUse hooks, but without `tool_use_id`", and they "run only when
Claude Code is about to ask you for permission, or when it would
otherwise auto-deny a call that can't prompt" (hooks page). Because rules
are evaluated against the rewritten input, a rewritten `strk` command
that reaches this event is one the harness itself would not auto-allow.
The judgement comes from Claude Code, over every rule source. Used in §6.

## 3. Comparison

| Mechanism | Exact under concurrent subagents? | Permission impact | Fail-open | CLI/spec surface | Verdict |
|---|---|---|---|---|---|
| M1 env var | would be | none | yes | allowlist names | not available (defer) |
| M2 env file | no (per session) | none | yes | — | out |
| M3 env prefix | yes | breaks wildcard allow rules (measured) | no | allowlist names | out |
| M4 rewrite + allow | yes | grants unasked approval | — | — | out |
| M5 D-mid / D-digest | **yes, by construction** | breaks exact allow rules (measured); wildcard kept | no on version skew; yes otherwise | hidden flag, argv strip, hook subverb | **recommended** (§5) |
| M5 D-lead / D-tail | yes | breaks prefix rules / unsafe parse | no | — | out |
| M6 time sidecar | no, guesses | none | yes | second format | out |
| M7 argv spool | detects most ambiguity; **silent guess** in cases 1 and 3 | none | yes (skew-proof) | spool dir, hook subverb, TTL | runner-up |
| M8 post-hoc argv join | as M7, detected later | none | yes | argv digest field, joiner | dominated |
| M9 shell prefix | as M7 | none | yes | user-level env | out |
| M10 ppid | no contract | none | yes | platform code | out |
| M11 prompt rewrite | advisory | none | yes | — | out |
| M12 MCP | unknown | new tool surface | — | whole contract | out |

## 4. D against M7, the only live contest

D is exact because the ids travel inside the argv of the very process
they describe. Only a caller typing the flag can make a row lie, and §5
removes the realistic form of that. M7 is exact only when every
concurrent identical call went through a working hook. When that fails,
nothing in the row says the attribution was guessed, so an analysis
cannot discount it.

D's costs are all *visible* events:
- a prompt or a refusal naming the rewritten text (options §2.1);
- a refusal from an older binary (`dispatch.go:352-360`).

Visible costs can be documented and counted (§6); a silent guess cannot.
That asymmetry decides it under the repository's principle.

## 5. Recommendation: D-mid with digests, opt-in, observed

The mechanism is options (D). This document adds five refinements to it.

1. **Carry digests.** The hook passes `digest12` of `tool_use_id`,
   `agent_id` and `prompt_id` (`internal/telemetry/detect.go:118-124`),
   plus the role under whichever §14 form the owner rules (options §4).
   The binary accepts only 12 lowercase hex characters for the three ids.
   No raw harness id then reaches the command text, the denial message or
   the journal.
2. **Replace, never add.** Before inserting, the hook removes every
   caller-typed correlation token from the command. A model that
   imitates a flag it saw would otherwise pass a stale value. The stdlib
   parser keeps the last occurrence, and the injected flag stands before
   the caller's flags. Whether the model sees the rewritten text at all is
   measurement M-T (§7).
3. **Guard against skew.** The hook rewrites only when the `strk` the
   Bash tool will run is the binary running the hook. The hook compares
   `exec.LookPath("strk")` under its own `PATH` with `os.Executable()`.
   This guard holds only if the hook's `PATH` equals the tool's, which is
   measurement M-P. If the two differ in practice, the guard is unsound,
   and skew stays a refusal risk that §6 must document.
4. **Opt in through a per-machine switch, not only a recipe.** Edit 8 of
   `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:370-375`
   ships hooks in the plugin's `hooks.json`, and nothing in that text
   makes a shipped hook conditional. So once the plugin carries this
   hook, every install that keeps the plugin enabled runs it (inference;
   the only documented switch, `claude plugin disable`, turns off the
   whole plugin with its skill and shim — plugins reference page). The
   opt-in must therefore be
   a state the hook subverb reads: per-machine and gitignored, like the
   persisted `telemetry off` (`docs/v0-spec.md:2970`). Allow rules are
   per-user as well. This amends options' proposed "printed recipe only"
   ruling. The recipe still exists (§6); the switch is what makes the
   plugin copy safe.
5. **Observe, never decide.** The same subverb, subscribed to
   PermissionRequest with `if: Bash(strk *)`, counts rewritten commands
   that reached a prompt or an auto-deny, and emits no decision. M13 says
   why that count is authoritative.

Everything else stays as options §2 "Mechanics" and §3 fixed it:
`if: Bash(strk *)`, exit 0 on every fault, no `permissionDecision`,
simple commands only, and silence under an off switch.

**The choice flips when:**
- **Claude Code documents a per-agent variable in the tool environment
  (M1).** Reading it beats everything; S8 becomes an allowlist change.
- **Measurement M-I shows the interactive rewrite misbehaving,** for
  example the prompt hides the rewrite. Then **M7** is next: the owner
  accepts its silent-guess residual, stated in the amendment, in exchange
  for zero permission contact.
- **Measurement M-P shows hook and tool `PATH` differ routinely, and the
  owner rates a refused call worse than a rare wrong row.** Then **M7**,
  for the same reason.
- **Claude Code stops honouring a decision-less `updatedInput`,** or
  starts re-prompting on every rewrite. Then **M7**, or defer.

## 6. How the side effects reach the user

D's user-visible side effects:
- **(E1)** An exact allow rule such as `Bash(strk list)` stops matching a
  rewritten call: a prompt when interactive (unmeasured), a refusal in
  print mode (measured).
- **(E2)** A version-skewed binary refuses the flag with a `usage` error.
- **(E3)** Compound commands, pipelines and redirections stay
  uncorrelated.
- **(E4)** Deny and ask rules still apply to the rewritten text. This is
  harmless, but a denial message shows the flag.
- **(E5)** The rewritten text appears in prompts and denials.

Today nothing states any of them. Where each belongs:

- **The opt-in recipe `init` prints.** Spec §9's printed-recipe posture
  (`docs/v0-spec.md:3960-3972`) renders the object to merge from the
  embedded template. The PreToolUse member follows it (options §1). The
  lines printed with it:
  - E1, with the rule form that keeps working (`Bash(strk *)` or
    `Bash(strk <verb> *)`) and the form that stops (any `Bash(strk …)`
    without `*`);
  - E2 and its cause: the hook's `strk` and the shell's `strk` must be
    the same build;
  - E3 and E5;
  - the off route: the switch, which leaves the hook installed but
    silent, or removing the member.

  §11.1's SessionStart restatement pattern (`docs/v0-spec.md:3948-3953`)
  suggests one more line: while correlation is on and the counter below
  is non-zero, the SessionStart text names it once per session.
- **`strk telemetry status`** (`docs/v0-spec.md:2970`) gains:
  - `correlation: on|off` (the switch);
  - `hook seen: yes|no`, derivable from today's journal as "any row
    carries the correlation group";
  - the share of `caller=claude` rows without it, which counts E3 and
    silent hook failures;
  - `permission requests on rewritten calls: N` (§5 item 5), with the
    E1 remedy printed beside a non-zero N.

  The counter needs a small per-machine file beside the journal,
  `.selftracked/journal/` (`internal/telemetry/storage.go:104-107`).
  `status` already probes that directory's health.
- **`PROMPT.md`.** The agent contract's `telemetry` line
  (`PROMPT.md:259-262`) gains two sentences:
  - never type the correlation flag;
  - a refused `strk` call whose text shows it was rewritten by the
    correlation hook, so the agent reports it rather than retrying
    variants.

  Under the plugin, `PROMPT.md` "is gone from every adopter"
  (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:361-363`).
  The same two sentences then belong in the working-loop skill.
- **The plugin README.** The proposal's rider rewrites the install
  section (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:453-457`),
  and its "four things and no fifth" sentence (`:341-345`) must name the
  fifth, the PreToolUse hook. The README states E1–E5, that the hook is
  inert until the switch is on (§5 item 4), and the two commands that
  show and change it.

### Could the hook detect an exact rule and skip the rewrite?

The idea: read the settings files' `permissions.allow`, and skip the
rewrite for a command that only an exact rule allows. It fails open, and
it can only ever reduce rewrites. But it cannot be made complete, for
five reasons:
- **Sources the hook cannot read as files.** Rules also come from
  managed settings delivered "by a `managed-settings.json` file, an MDM
  policy, or server-managed settings", and from "Command line
  arguments" (settings page, "Settings precedence"). Options §2.1 used
  exactly such rules (`--allowedTools`, `--settings`).
- **Merging.** Lists "combine … instead of picking one" (settings page,
  "Lists merge instead of overriding"), so every source matters.
- **Trust-gated project rules.** Project allow rules apply "only after
  you accept the workspace trust dialog" (permissions page, "Project
  allow rules and workspace trust"). A local file's rules depend on
  whether git tracks it ("When your local settings file needs trust").
  The hook would have to re-derive both.
- **Approvals outside any list.** Session approvals, the auto-mode
  classifier and sandbox auto-allow ("sandboxed Bash commands run without
  prompting", permissions page, `autoAllowBashIfSandboxed`) never appear
  in a rule list.
- **Matcher drift.** Reimplementing the matcher (wrapper stripping, an
  undocumented known-safe variable list, compound splitting) would drift
  silently with CLI releases. Evidence C-5 already shows that settings
  change inside a session.

A byte-equality check against the three readable files is sound in its
direction, but gives false comfort. Verdict: too fragile to be the
mitigation.

Instead the hook uses the harness's own verdict (M13):
1. PermissionRequest fires for a rewritten call.
2. The observer increments the counter.
3. The observer returns only `systemMessage`, a "Warning message shown
   to the user" (hooks page, "JSON output"), saying that the command was
   rewritten by the correlation hook and that an exact allow rule does
   not match it.
4. Optionally, it writes a per-session suppress marker keyed by the
   original command's digest, so the PreToolUse half stops rewriting that
   command for the rest of the session.

The first occurrence is still prompted or refused. That residual is
stated in the recipe, and it is why the mechanism stays opt-in.

## 7. Measurements the recommendation needs

All in a throwaway git repository with the implementing build on `PATH`
as `strk`, the hook subverb installed from the scaffold template, and the
correlation switch on.

- **M-I (interactive, options' open gap).**
  1. Interactive `claude` with user settings `allow: ["Bash(strk list)"]`;
     ask for `strk list`. Expected: a prompt whose text shows the injected
     flag; after approval, one journal row carrying the correlation group.
  2. The same with `Bash(strk list *)`. Expected: no prompt, one
     correlated row.
  3. The same with no rule, choosing "Yes, and don't ask again".
     Expected: the saved rule has the prefix form (permissions page: "The
     permission dialog writes the space-separated form"). Record the
     saved text.
- **M-R (observer).** Print mode, rule `Bash(strk list)`, PermissionRequest
  observer on. Expected: the call is refused, the counter is 1, and
  `tool_input.command` in the observer's input holds the flag. Repeat
  interactively and record whether the `systemMessage` is shown.
- **M-P (skew guard).** A PreToolUse hook that writes `command -v strk`
  and a Bash call `command -v strk`, in one interactive and one print-mode
  session, with a login-profile `PATH` entry that places a different
  `strk` first. Expected, for the guard to be sound: the same path from
  both. A difference makes §5 item 3 unsound (§5 "flips").
- **M-T (does the model see the rewrite).** After a correlated call, ask
  the model to repeat its last command verbatim, and search the session
  transcript for the flag name. Expected: the flag is absent from the
  model's own tool-use input. If present, §5 item 2 is load-bearing and a
  PROMPT sentence is not enough.
- **M-C (concurrency, the core property).** Two subagents launched in
  one turn, each told to run the same `strk list` twenty times. Expected:
  forty rows, every one correlated, exactly two distinct agent digests,
  and each row's call digest distinct. Any row whose agent digest
  disagrees with the subagent that ran it fails D.

Each result is recorded as dated evidence under `docs/research/` before
the implementation commit, and re-checked after CLI upgrades (evidence
`:21-24`).

### 7.1 Results, 2026-09-17

Four of the five were run the same day in a throwaway repository, in
print mode, with a stub standing in for `strk` on `PATH`, rules passed
by `--allowedTools` or `--settings`, and every logged id reduced to a
12-hex digest.

- **M-C: pass.** Two subagents launched in one turn made ten calls
  each (twenty rather than forty). All twenty calls carried the
  inserted value; the values formed exactly two agent groups, and each
  group held only its own subagent's calls. No call was misattributed.
- **M-P: pass, single-`PATH` case only.** The hook and the Bash tool
  resolved the same binary. A second, divergent binary earlier on
  `PATH` was not exercised.
- **M-T: pass.** The model's own tool input carried no flag; the
  inserted value appeared only in the command's output.
- **M-R: partial.** PermissionRequest fired for the rewritten call,
  its `tool_input.command` held the flag, and the call ended refused.
  The hook's `systemMessage` appeared nowhere in the print-mode output
  (the final result or the verbose stream). The observer can still
  count such calls for `telemetry status`; whether its message reaches
  an interactive user is part of M-I.
- **M-I: not run.** It needs an interactive session.

## Summary

| Item | Verdict |
|---|---|
| Documented per-call env channel | none (M1, M2) |
| Recommended | D-mid with digest values, caller-token replacement, skew guard, per-machine opt-in switch, PermissionRequest observer |
| Runner-up | M7 argv-keyed spool: no permission contact, but a silent guess when a hook is skipped or a nested call repeats argv |
| Out | env prefix, any `"allow"`, D-lead, D-tail, D-nonce, time sidecar, post-hoc join, shell prefix, ppid, prompt rewrite, MCP |
| Hook reads allow rules to skip exact-rule commands | too fragile (managed, CLI, session and sandbox sources are invisible to it); use the harness's PermissionRequest verdict instead |
| Surfacing | init recipe, `telemetry status`, `PROMPT.md` (skill under the plugin), plugin README, observer `systemMessage` |
| Measurements | M-C, M-P, M-T pass; M-R partial (no `systemMessage` in print mode); M-I not run (§7.1) |
