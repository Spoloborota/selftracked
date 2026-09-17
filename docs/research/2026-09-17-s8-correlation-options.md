# S8 "hook-supplied correlation" — options for the journal's agent and turn keys

Date: 2026-09-17. Epic `telemetry`, story S8: "which agent and which turn
a `strk` invocation belongs to, injected by a PreToolUse hook the tracker
ships, since the environment alone carries only the parent session id".
The owner ruled (task #337) that S8's fields ride the same record-shape
version as S7's (`docs/research/2026-09-15-s7-record-shape-options.md`),
with both amendments applied before one implementation commit. This
document works out S8's forks against the code, the spec, the accepted
proposals and the evidence base
(`docs/research/2026-09-17-hook-corpus-evidence.md`, cited below as
"evidence"). It proposes no amendment text. Every repository citation was
read at HEAD `eb1e3fa`. Claude Code's hook and permission contracts are
cited from the public pages `code.claude.com/docs/en/hooks` and
`code.claude.com/docs/en/permissions`, read on 2026-09-17, by section,
because those pages carry no stable line numbers.

---

## 1. Delivery vehicle before the plugin exists

### What exists today

The scaffold writes one Claude Code settings file,
`internal/scaffold/templates/claude_settings.json:1-19`, which carries a
`permissions.deny` entry and a single `hooks.SessionStart` member. `init`
never overwrites an existing `.claude/settings.json`. It prints the
object to merge instead, rendered from the same embedded template
(`docs/v0-spec.md:3956-3972`). The settings-fence gate compares only the
decoded `hooks.SessionStart` member across spec, template and golden. By
its own text, "a template that later carried a second hook event must not
redden a block that never claimed to quote it"
(`docs/v0-spec.md:5084-5088`). A new `PreToolUse` member would therefore
be unguarded today.

The plugin proposal is accepted but mostly unapplied. It says the plugin
"carries four things and no fifth", and a PreToolUse hook is not one of
them (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:341-345`).
Task #338 records that the scaffolded hook and the plugin's `hooks.json`
command are "two hand-kept copies of one command with no shared source
and no test that they agree". Its note also sets the precedent: the
amendment that changes the scaffolded hook "also names the matching
change to edit 8".

### Options

**(A) The scaffolded template only.** Consequence: #338's gap repeats
for a second hook.

**(B) The plugin's `hooks.json` only.** Consequence: S8 waits for
plugin-implementation, against the epic's recorded priority, "this epic
is worked before the plugin-distribution implementation" (`strk epic
show telemetry`).

**(C) Both at once.** The scaffold template carries the hook now, and the
S8 amendment names the matching rider to the plugin proposal: its "four
things" sentence and edit 8. Agreement between the copies is carried by
two means:
- **Keep each copy trivial.** The hook's logic lives in the binary (§2),
  so each copy is one command line plus a matcher.
- **Extend the settings-fence gate** to the `PreToolUse` member of spec,
  template and golden. The plugin copy joins the gate when edit 8 is
  applied, which is #338's own route.

### Verdict

FORCED: (C). Option (B) is foreclosed by the epic's recorded priority.
Option (A) repeats the exact defect #338 names. The #338 note already
prescribes naming the plugin rider inside the amendment that changes the
scaffolded hook. Whether the scaffolded hook is installed by default is a
separate question, settled in §2.

---

## 2. Injection mechanism

### The constraint

The binary cannot learn the agent or the turn from its environment
(evidence C-2, `:121-130`). The only per-call channel the evidence
exercised is a PreToolUse hook on `Bash` that rewrites the tool input
(C-6, `:163-172`). Per the hooks page ("PreToolUse decision control"),
`updatedInput` "replaces the entire input object", and Claude Code
"evaluates permission rules … against the input your hook returns, not
the input Claude sent". The only per-session channel, `CLAUDE_ENV_FILE`,
is given only to the SessionStart, Setup, CwdChanged and FileChanged
hooks (hooks page, "Persist environment variables"). None of them fires
per call, so it cannot carry a per-call or per-agent value.

### 2.1 Measurement, 2026-09-17

All batches ran in a throwaway repository with Claude Code as of
2026-09-17, in print mode with the default permission mode. The
PreToolUse hook on `Bash` rewrote the command through `updatedInput` and
never returned a `permissionDecision`, except in run (d).

**First batch: a built-in command.** The hook rewrote `echo probe-ok`
into `STRK_X=probe echo probe-ok REWRITTEN`.

| run | allow rule `Bash(echo *)` | hook decision | outcome |
|---|---|---|---|
| a | no | none | refused; the denial carries the **rewritten** text |
| b | yes | none | refused |
| c | yes | no hook | ran |
| d | yes | `"allow"` | the rewritten command ran |

What this batch shows, and what it does not:
- **Correction.** `echo` is a built-in read-only command and runs with
  no allow rule at all. Runs (a)–(d) therefore show only that an
  environment prefix strips that built-in exemption. They say nothing
  about rule matching.
- **They do show that a decision-less `updatedInput` is applied.** The
  denial in (a) names the rewritten text.
- **They show that a hook `"allow"` authorises the rewrite on its own**
  (run d).
- **Confounded follow-ups.** Planned follow-ups with `echo` were
  confounded by the same exemption. The only informative one: a compound
  `echo a && echo b`, which the hook left untouched, ran unchanged.
- **Unusable vehicle.** A relative-path script was refused under every
  rule form even with the hook off, so it cannot serve as a probe.

**Clean batch: a non-built-in command `<cmd>` found on `PATH`.** Rules
were passed on the command line (`--allowedTools`).

| rule | hook | outcome |
|---|---|---|
| none | off | refused |
| `Bash(<cmd> *)` | off | ran |
| `Bash(<cmd> *)` | appends ` --x-corr=probe` | ran; the appended argument reached the program |
| `Bash(<cmd> hello)` | off | ran |
| `Bash(<cmd> hello)` | appends ` --x-corr=probe` | refused; the denial holds the rewritten text |
| `Bash(<cmd> *)` | prefixes `CORR_X=probe ` | refused |

**Conclusions.**
- **Argument injection keeps wildcard allow rules.**
- **It breaks exact-match rules.**
- **An environment prefix breaks wildcard rules on a non-built-in
  command.** This matches the permissions page ("Wrappers"): "An allow
  rule won't match past an assignment of any other variable".

**Measurement gaps.**
- **Interactive sessions.** No interactive session was measured: there,
  a lost match is expected to prompt rather than refuse.
- **Settings-file rules (measured in a fourth batch).** A project
  settings `permissions.allow` rule was ignored in print mode because the
  throwaway workspace was not trusted (Claude Code said so on stderr), not
  because of the hook. The same rules loaded from a file passed with
  `--settings` behaved as the command-line rules did: the wildcard rule
  ran both unmodified and with the appended argument, the exact rule ran
  unmodified and was refused with it (the denial holds the rewritten
  text).

### Options

**(A) Environment prefix, no decision.** The hook turns `strk …` into
`STRK_…=<id> … strk …`.
- It gives an exact join: the ids reach the process they describe.
- Measured cost (§2.1, clean batch): a wildcard allow rule stops
  matching, so every correlated call is refused in print mode. An
  interactive prompt is expected but not measured.
- The only escape inside (A) is an allow rule that spells the assignment
  itself. Its matching is not measured, and it is not the prefix form
  the permission dialog saves (permissions page, "Wildcard patterns").

**(A′) Environment prefix plus `"allow"`.** Rejected. Run (d) shows that
`"allow"` authorises whatever the rewritten command contains, including
anything a compound command chains after `strk`. The hooks page says
`"allow"` "skips the permission prompt"; only deny and ask rules are
still evaluated. That hands the tracker an approval the adopter never
gave. The `"ask"` form prompts on every call.

**(B) A sidecar written by the hook, joined at analysis time.** The hook
never touches the command. It writes its own record (session, call,
agent, turn, time), and analysis joins it to journal rows by session and
time window.
- No permission interaction.
- A second writer and a second file format.
- The join is ambiguous exactly when two agents in one session run Bash
  concurrently, the case S8 exists for: `sess.key` is shared (C-2), and
  no per-call key reaches the binary.

**(C) Defer S8** until Claude Code exposes an agent-identifying variable
to the tool environment. That is not documented today (C-2).

**(D) Argument injection, no decision.** The hook inserts one hidden
correlation flag (for example `--x-corr=<ids>`) into a single, simple
`strk` invocation, so the command still begins `strk <verb>`. Details
follow in the next subsection.

**(D′) As (D), plus `"allow"` only for a single simple `strk`
command.** Rejected, for three reasons:
- **It is still an approval the adopter never gave.** With no strk
  allow rule, `strk init --force` or `strk telemetry clear` (which
  deletes journal files, `docs/v0-spec.md:2970`) would run unprompted.
  Only deny and ask rules survive a hook `"allow"` (hooks page,
  "PreToolUse decision control").
- **"Simple" is a shell-parsing claim the hook would have to get exactly
  right** against what the permissions page ("Compound commands") says
  Claude Code checks: separators, subshells, command substitutions and
  control-flow bodies. A redirection such as `strk show 1 > file` has no
  separator and still writes a file.
- **The hook cannot tell whether the adopter's rules allow the
  original** (they merge from several sources).

### Argument injection against the code and the docs

**Where a flag can go.** The CLI parses fixed positions:
- `resolveVerb` takes `args[0]` as the verb and refuses anything else as
  an unknown verb (`internal/cli/dispatch.go:404-415`). A flag before the
  verb is a refusal.
- `resolveSub` refuses a dash token in the subverb slot
  (`dispatch.go:514-519`).
- `splitPositionals` counts the leading non-dash tokens and refuses when
  there are fewer than the sub's arity (`dispatch.go:532-549`), so a flag
  inserted before the positionals turns a valid call into a refusal.
- The stdlib parser then reads the flags. A parse error, including an
  unknown flag, becomes a `usage` refusal, exit 2
  (`dispatch.go:352-360`), and leftover tokens are refused
  (`dispatch.go:361-374`).

The only safe insertion point is therefore **immediately after the
positionals, before the caller's own flags**. There the injected flag is
parsed first, and a caller's `--` or trailing token behaves exactly as
before.

Appending at the end is unsafe in two ways:
- After a caller's `--`, the flag becomes a leftover and is refused
  (`dispatch.go:365-373`).
- After a value-taking flag the caller left without a value, the
  appended token becomes that flag's value.

Finding the insertion point needs the verb's registry: which sub, and
what arity. The hook is the binary itself (see "Mechanics"), so it can
reuse `resolveVerb`/`resolveSub` and the arity. Anything it cannot
resolve (an unknown verb, a help token, too few positionals) is left
untouched.

**What the binary must change.**
- **Registration.** The flag is registered on every sub, beside
  `--json`, which the registry already adds (`internal/cli/cli.go:70-71`,
  `:378`).
- **Help.** It is kept off help pages, which list flags through
  `VisitAll` (`internal/cli/help.go:264`, `cli.go:309`).
- **`cmd.flags`.** It is excluded from `cmd.flags`, which records every
  flag set (`dispatch.go:205-209`).
- **`cmd.argv`.** It is stripped from `rec.Argv`, which is assigned the
  whole argv (`dispatch.go:68`) and emitted on `usage` refusals
  (`internal/telemetry/record.go:235`).
- **The argv strip precedes S7's clip** (#328,
  `docs/research/2026-09-15-s7-record-shape-options.md:543-550`), which
  would cut the flag rather than remove it.

**Permission matching.**
- Bash rules match "everything before the first `*` as written"
  (permissions page, "Wildcard patterns"), and the permission dialog
  saves this prefix form. So `Bash(strk *)` and `Bash(strk list *)` keep
  matching `strk list --x-corr=…`. This is measured on `<cmd>` in §2.1's
  clean batch.
- An exact rule such as `Bash(strk list)` stops matching, which is also
  measured there.
- A rule with a mid-pattern `*` and a literal tail, such as
  `Bash(strk * --json)`, keeps matching only because the flag is inserted
  before the caller's flags.
- Deny and ask rules still apply to the rewritten text.
- Compound commands are matched per subcommand (permissions page,
  "Compound commands"). The hook leaves every compound command, pipeline,
  substitution or redirection untouched (fail-open), so
  `cd x && strk …` stays uncorrelated (§5).

**Residual risks.**
- **Version skew is not fail-open.** An older `strk` that does not know
  the flag refuses the call (`dispatch.go:354-360`). Skew arises when the
  hook's `strk` and the Bash tool's `strk` resolve to different binaries.
  The plugin shim resolves `PATH` first, then the plugin's data directory
  (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:343-345`),
  and the hook process's `PATH` is not guaranteed to equal the tool's.
  Mitigation: the hook rewrites only when the `strk` it would invoke is
  the binary the hook itself is running. That is a check in the hook, and
  still a residual risk.
- **Shell lexing.** Proving "simple" needs a POSIX word lexer (the
  standard library has none). The tail after the insertion point is kept
  byte for byte.

**Measured status.** Every planned run is done (§2.1) except the
interactive one; settings-file rules were measured with the same result.

### Mechanics common to (A) and (D)

- **Filter before spawning.** The handler carries
  `"if": "Bash(strk *)"`. The `if` field strips leading assignments and
  checks each subcommand (hooks page, "Bash matching table").
- **Fail-open.** A hook that cannot start exits 127 and "lands in the
  same non-blocking bucket" (hooks page, "Other exit codes"), and a
  timed-out command hook "doesn't block the tool call" (hooks page,
  "Timeouts"). The hook therefore:
  - never exits 2;
  - never emits a `permissionDecision` (§2.1 shows none is needed);
  - on any fault, exits 0 with empty stdout;
  - carries a short explicit `timeout`.
- **In the binary, not `sh`.** The existing SessionStart command is POSIX
  `sh` (`internal/scaffold/templates/claude_settings.json:13`), which
  cannot parse JSON unaided. A `strk` subverb stays stdlib-only
  (`internal/telemetry/detect.go:73-75`), and it adds a subverb to the
  `telemetry` row (`docs/v0-spec.md:2970`), which is an amendment
  surface.
- **Injection safety.**
  - A value is admitted only within a closed charset with a length cap:
    ASCII letters, digits, `_`, `-`, and `:` for plugin-scoped agent
    names (hooks page, `agent_type`).
  - Anything else is dropped. Harness text is never shell-escaped into
    the command.
  - Only `command` changes; every other field is echoed as received.
- **Attribution is advisory.** A caller can type the flag itself. No
  spec passage makes the journal a security boundary; the amendment
  states as its own rule that the fields are advisory.
- **One rewriting handler.** Matching hooks run in parallel (hooks
  page, "Hook handler fields"), so a second rewriting hook can race this
  one; the loss is fail-open.
- **The hook's own invocations are not journalled** (else two records
  per call), a named exception to "every invocation is journalled"
  (`docs/v0-spec.md:2770-2775`).
- **Off switches** (`docs/v0-spec.md:2820-2822`): no rewrite while the
  journal is off.

### Verdict

**(A) is out.** It was measured to break wildcard allow rules, and so
to refuse every correlated call in print mode. **(A′) and (D′) are rejected**: each hands the
tracker an approval the adopter never gave.

**OPEN (owner)** between:
- **(D)**: an exact join; wildcard allow rules keep matching
  (measured). Its costs are refused exact-match rules (measured),
  uncorrelated compound commands, a version-skew refusal risk and a
  shell lexer.
- **(B)**: no permission contact, but a guessed join under concurrency.
- **(C)**: defer.

**Recommendation: (D), opt-in.**
- **Why not (B).** The repository's standing principle for an ambiguous
  corpus is to refuse rather than guess (`.claude/CLAUDE.md`, "Decision
  forks"). (B)'s join is ambiguous exactly where S8 matters.
- **Why opt-in.** The skew and exact-rule cases can still turn an
  approved call into a refusal. The writer's contract is that a journal
  concern never changes a verb's outcome ("fail-open is absolute for the
  writer", `docs/v0-spec.md:2815-2818`).
- **Open gap.** One measurement is still missing: an interactive
  session (§2.1). It is recorded as dated evidence before the
  implementation commit. A failure reopens this fork; it does not
  silently pass.

**The opt-in surface is OPEN (main loop).** Proposed ruling: a printed
recipe, so that no new `adopt.*` key or R18 predicate
(`docs/v0-spec.md:3181`) is needed before the adoption stages exist.

---

## 3. Which ids, and how they reach the binary

### What the payload offers

Per evidence `:45`, PreToolUse carries `session_id`, `prompt_id` and
`tool_use_id` on every call. It also carries `agent_id`, which the hooks
page ("Common input fields") says is present "only when the hook fires
inside a subagent call", and `agent_type`, present inside a subagent or
under `--agent`. The tool environment also holds an
account-linked identifier that must never be recorded (C-3, `:132-142`).

| id | answers | decision |
|---|---|---|
| `tool_use_id` | which tool call | **record**. It is the documented join key, and its presence proves the hook ran. |
| `agent_id` | which agent instance | **record**. This is S8's headline question (C-2). |
| `prompt_id` | which turn | **record** |
| `agent_type` | which role | **record** (form in §4) |
| `session_id` | which harness session | **do not inject**. It is already digested into `sess.key` (C-1, `:111-119`; `detect.go:107-116`). |
| `transcript_path`, `cwd` | where | **never**. They are absolute paths (`docs/v0-spec.md:4796-4797`). |
| `permission_mode`, `effort` | how | **out**. They are not correlation keys. |

### Carrier names

**Under (D)**, the four ids travel in one flag whose value is a
charset-bounded `key=value` list, or in four flags. The allowlist is
untouched, because nothing new is read from the environment.

**Under (A)**, the names would be `STRK_TOOL_USE_ID`, `STRK_AGENT_ID`,
`STRK_AGENT_TYPE` and `STRK_PROMPT_ID`. They would join the closed
allowlist by the file's own invariant, "every name here is also a member
of the allowlist" (`detect.go:11-14`, `:42-49`).

In both variants:
- the allowlist never gains the account-linked identifier (C-3);
- the hook never sets `STRK_CALLER`, because `hook` means the tracker's
  own automation (`detect.go:65-67`, `:76-79`), and a correlated call is
  still an agent's call.

### Verdict

FORCED:
- the id set above;
- no `STRK_CALLER`;
- the allowlist is extended only if (A) were chosen.

The carrier spelling is OPEN (main loop). Proposed ruling: one flag
carrying a `key=value` list.

---

## 4. Record shape

### Constraints already fixed

- **Digests, not values.** `digest12` is documented as the truncated
  SHA-256 "both the session key and any later correlation field share"
  (`detect.go:118-120`). The session key is digested because §14 forbids
  an environment value (`docs/v0-spec.md:4797`, `detect.go:97-100`). The
  three opaque ids are recorded as `digest12` whichever carrier is used.
  Under (D), §14's "recorded as typed" clause for flag values
  (`docs/v0-spec.md:4798-4799`) does not apply: the flag is injected, not
  caller-typed, and the amendment names it.
- **Absent, not empty.** The `state` group is omitted when it does not
  apply (`docs/v0-spec.md:2782-2785`), and `Stale` is nil rather than 0
  (`internal/telemetry/record.go:69-73`). By that precedent:
  - keys are omitted one by one;
  - the whole group is omitted when nothing was injected;
  - a main-loop call carries call and turn without `agent`.
- **The same shape version as S7 (#337).** S7 ruled the version a
  top-level scalar (`docs/research/2026-09-15-s7-record-shape-options.md:81-94`).
- **`TestRecordCarriesTheSevenGroups`** (`internal/telemetry/telemetry_test.go:83-101`)
  admits exactly seven group keys, so a new group edits its `known` map.

### Placement options

**(A) A new group**, for example `corr`, holding `call`, `agent`, `turn`
and `role`.
- It is one absent-or-present unit.
- §6.1's "Seven groups" (`docs/v0-spec.md:2774`) becomes eight, in a
  passage the S7 amendment already edits.

**(B) Widen `sess`** (`detect.go:91-105`; the phrase "session correlation
without a server" is at `detect.go:91`).
- There is no new key.
- `sess` stops being "session key and its source"
  (`docs/v0-spec.md:2778-2779`).
- `sess` is always emitted, so the absent-group rule is lost.

**(C) Split `role` and `agent` under `caller`, and `call` and `turn`
under `sess`.** Two groups change meaning, and no single test says "the
hook ran".

### `agent_type`: value or digest

A role name is only useful as text. The journal already records whatever
a caller typed (`docs/v0-spec.md:4793-4794`), and redaction is deferred
to export. But custom agent names are chosen by the adopter and may name
private things. Neither carrier is covered by §14 for raw text today.

### Verdict

**Placement: OPEN (main loop).** Proposed ruling: (A). It is the only
option that keeps "absent means no hook" a single test.

**`agent_type` form: OPEN (owner).** The choice is a named §14 exception
admitting the role as charset-bounded text, or a digest.
- **Recommendation: the exception.** A digested role cannot answer the
  per-role usage question.
- **Why it is contained.** The exception is bounded by the §2 charset,
  and it stays in a local, untracked file whose export is reviewed by
  hand (`docs/v0-spec.md:4800-4802`).

---

## 5. Behaviour without the hook

Other harnesses, humans, CI, adopters who did not opt in, and compound
commands the hook declines all inject nothing. The group is absent, and
`sess` and `caller` behave as today (`detect.go:76-116`).

Nothing is inferred from `inv.ppid`, timing or `sess.key` (§2(B)'s
guess); a call during a subscription change (C-5, `:153-161`) is
recorded truthfully either way.

Verdict: FORCED, by the absent-not-fabricated precedent and the
refuse-rather-than-guess principle.

---

## 6. Refused and blocked calls

A refused call never reaches the binary (C-7, `:174-183`; §2.1's
refused runs are more such calls), so it has no row, while S8 asks for
correlation "for journal rows". Representing it would need a second
record kind, a join for permission refusals that carry no `tool_use_id`
(evidence `:60`), and `PermissionDenied`, which is still AWAITED
(evidence `:62`).

Verdict: FORCED out of S8. It becomes a separate backlog candidate only
on the owner's word, after `PermissionDenied` has been observed.

---

## 7. The evidence document's §4 residue

The evidence document lists open questions at `:206-232`:
- **Granularity.** One row per invocation (`docs/v0-spec.md:2770-2772`),
  keyed to the call by `tool_use_id`. Two `strk` calls in one command
  (possible only under (A)) share it and differ by `inv.id`. FORCED.
- **A missing tuple part.** `agent` absent means main loop (§4). FORCED.
- **`SubagentStart` filtering (C-8, `:185-194`).** Not needed, because
  PreToolUse carries `agent_id` directly (evidence `:45`). FORCED.
- **Working session across a clear (C-4, `:144-151`).** This is
  analysis-side. FORCED out of the record.
- **C-5** is covered in §5, **C-7** in §6, and **C-3** in §3.
- **Subscriptions.** Exactly one ships: PreToolUse on `Bash`,
  `if`-filtered. The probe is a local instrument. FORCED by the
  most-general-contract principle.

---

## 8. Tests

What can be pinned without a live harness:

1. **The hook subverb, over fixture payloads on stdin.**
   - Main-loop and subagent payloads for `strk show 12 --json` yield a
     command with the flag inserted after `12`, and every other field
     echoed.
   - Each of the following yields exit 0 and empty stdout:
     - a compound command, pipeline, substitution or redirection;
     - an unknown verb, a help token, or too few positionals;
     - malformed JSON;
     - an out-of-charset or over-long value;
     - an active off switch.
   - No output ever carries `permissionDecision`.
2. **The dispatcher.**
   - The flag is accepted on every sub.
   - The flag is absent from every help page.
   - The flag is absent from `cmd.flags`.
   - On a `usage` refusal, the flag is absent from `cmd.argv`, before
     S7's clip.
   - A caller's `--` still behaves as today.
3. **The writer.**
   - Ids are recorded as `digest12`.
   - The group is absent without injection.
   - `agent` is absent for a main-loop call.
   - The §14 test (`internal/telemetry/telemetry_test.go:371-373`) gains
     a planted raw id that must not appear.
4. **The scaffold.** The golden settings file and the settings-fence gate
   are extended to `PreToolUse`, with the red fixture gaining one
   divergence (`docs/v0-spec.md:5098-5100`).

What no test pins is the harness's rewrite and permission behaviour. That
is §2.1 plus its two open gaps, recorded as dated evidence and
re-checked after CLI upgrades, as the evidence document requires of its
own inventory (`:21-24`). The review tier is FULL
(`docs/decisions/0003-the-review-tier-follows-the-riskiest-object.md:36`).

Verdict: FORCED.

---

## Summary

| # | Item | Verdict |
|---|---|---|
| 1 | Delivery vehicle | FORCED: scaffold template now, plugin rider named in the S8 amendment (#338 route), settings-fence extended to `PreToolUse` |
| 2 | Injection mechanism | OPEN (owner): (D) argument injection (measured: keeps wildcard allow rules, breaks exact rules; also uncorrelated compounds, skew refusals) vs (B) sidecar (guesses under concurrency) vs (C) defer. Recommend (D), opt-in. (A) env prefix measured to break wildcard rules; (A′) and (D′) `"allow"` rejected. Open gap: interactive session (settings-file rules measured, same result). Opt-in surface OPEN (main loop): printed recipe |
| 2a | Hook mechanics | FORCED: a `strk` subverb, `if: Bash(strk *)`, exit 0 on every fault, no `permissionDecision`, short timeout, charset-bounded values, simple commands only, insertion after positionals, not journalled, silent under an off switch |
| 2b | Dispatcher under (D) | FORCED: flag on every sub, hidden from help, removed from `cmd.flags` and from `cmd.argv` before the clip |
| 3 | Which ids and carrier | FORCED: call, agent, turn, role; no session, path or mode; no `STRK_CALLER`; allowlist grows only under (A). Carrier spelling OPEN (main loop): one `key=value` flag |
| 4 | Record shape | Placement OPEN (main loop): one new group, absent without injection, ids as `digest12`, same shape version as S7. `agent_type` form OPEN (owner) |
| 5 | Without the hook | FORCED: group absent, nothing inferred |
| 6 | Refused calls | FORCED: out of S8 |
| 7 | Evidence §4 residue | FORCED: row per invocation, no start/stop events, working session analysis-side, one subscription |
| 8 | Tests | FORCED: hook fixtures, dispatcher exclusions, writer digests, golden plus fence; harness behaviour pinned by dated evidence |

### Owner questions that survive

1. **Injection variant (§2).**
   - **(D) argument injection:** an exact per-agent join that keeps
     wildcard `strk` allow rules working (measured). Its costs:
     - exact-match rules stop matching (measured);
     - compound commands stay uncorrelated;
     - a mismatched older binary refuses the call.
   - **(B) sidecar:** never touches the call, but cannot tell concurrent
     agents apart.
   - **(C) defer.**

   Recommendation: (D), opt-in. The interactive session is still
   unmeasured and must be recorded before implementation; a failure
   reopens the choice.
2. **Role name form (§4).** Either §14 gains a named, charset-bounded
   exception recording the agent role as text, or the role is digested.
   Recommendation: the exception, because a digested role cannot answer
   the per-role usage question the epic exists for.
