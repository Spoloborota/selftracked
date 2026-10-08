# Change: the correlation hook retires

Target: `docs/v0-spec.md` at revision 3.191 — §11.4 (the correlation
members, the rewrite, the flag and the recipe go; the `PATH` rule stays
under a new title), §11.1's member list, §11.5's dispatcher paragraph,
the revision history. Revision bump: **the next free revision** at
application. Line numbers are of revision 3.191 (commit 31f24de). Size class **full**. Pack of three, this one first:
`the-journal-record-drops-the-hook-keys` (§6.1, §6.2, §8.6, §9) and
`the-fence-and-the-disclosures-drop-the-correlation-members` (§9 stage 7,
§14, §16, §17) complete it. Task **#481**, epic `telemetry`, story S10.

## Rationale

Story S8's hook rewrites a simple `strk` command to carry `--x-corr`
(`docs/v0-spec.md:5532-5534`); story S9 then made the binary record the
harness's trace context, and the owner kept the hook until the new
records existed (T3, `docs/research/2026-09-28-trace-context-correlation.md:109-110`).
Over the ten days since S9 landed, 2291 of 2298 agent records carry the
trace context and 2 carry the hook's keys, both also traced; no session
went without tracing; the subagent and its type are reachable through
the trace (`docs/research/2026-10-08-377-correlation-hook-fate.md`,
sections 1 and 3). Where tracing is off the hook reaches about one call
in a hundred. Keeping it costs a process on every `strk` Bash call, a
rewrite visible in permission prompts that breaks exact allow rules, and
a hidden flag on every sub (that document, section 2). The owner ruled
retirement (option R1, section 4 there). Three proposals carry it
because the delta exceeds one proposal's 16,384-byte cap
(`openspec/README.md`, "Size class").

## Inline delta

### Edit 1 — §11.4, the heading and the correlation text before the `PATH` rule

Before:

````
### 11.4 Correlation hooks

```json
{"hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "if": "Bash(strk *)", "timeout": 5, "command": "/bin/sh -c 'o=$(strk telemetry hook 2>/dev/null) && printf %s \"$o\"; exit 0'"}]}],
  "PermissionRequest": [{"matcher": "Bash", "hooks": [{"type": "command", "if": "Bash(strk *)", "timeout": 5, "command": "/bin/sh -c 'case :$PATH: in *::*|*:[!/]*) exit 0;; esac; o=$(strk telemetry hook 2>/dev/null) && printf %s \"$o\"; exit 0'"}]}]}}
```

**Two hooks tie a journal record to its agent and turn** (amendment
`the-journal-record-carries-correlation`; story S8). The plugin carries the
PermissionRequest member as quoted and runs the PreToolUse handler from
§11.5's dispatcher, after the gate, with the same input, the same output
and the same exit 0 on any fault; the PreToolUse member quoted above is
that handler's shape, carried verbatim by no shipped file since the
scaffold's settings template retired (amendment
`init-narrows-to-the-instance`); the recipe `telemetry correlation on`
prints carries both members as quoted. **No adoption stage writes a
correlation member unasked** (amendment
`execution-paths-disclosed-and-correlation-members-on-demand`, task
**#420**): the plugin's PermissionRequest member and its dispatcher's
handler stay inert until the switch is on, and §9 stage 7 offers the two
quoted members only to a repository that does not enable the plugin at
project scope (no `enabledPlugins` entry for it, whether stage 1 or the
team-enable fragment wrote it) and has turned correlation on — a repository with the plugin would otherwise run two
copies, which count twice — so a committed hook that rewrites the agent's
command exists only where correlation was chosen. Both are inert until **the switch** is on:
`STRK_CORRELATION=1` (exactly `1`; any other value is off) in the
environment Claude Code gives its hooks
(per machine — a shell profile or the `env` key of the user's settings;
a shared project file's `env` applies once the folder is trusted, so a
trusted repository can turn it on), or `telemetry correlation on`'s
marker in `.selftracked/journal/` (per repository; `correlation off`
removes only the marker; `telemetry clear` keeps it, as it keeps
`off`'s). Any §6.1 off switch silences both. The
command exits 0 whatever `strk` does, so a binary without the subverb
blocks nothing, and it never migrates the database: `telemetry`'s
version gate is §8.6's comparison (i) alone. **No hook command of the
plugin runs a working-directory file through `PATH`** (amendment
````

After:

```
### 11.4 Hook commands and `PATH`

**No hook command of the
plugin runs a working-directory file through `PATH`** (amendment
```

### Edit 2 — §11.4, the PermissionRequest member's guard

Before:

```
The PermissionRequest member keeps its guard and does nothing — no count,
no message — under such a `PATH`, since its one command is the bare
`strk`; the dispatcher of §11.5 runs `strk` by the path the gate resolved
among absolute components, and its tools through the rebuilt `PATH`.
```

After:

```
The dispatcher of §11.5 runs `strk` by the path the gate resolved
among absolute components, and its tools through the rebuilt `PATH`.
```

### Edit 3 — §11.4, the residue's unguarded member and everything after it

Before:

```
of its own under such a `PATH` is the harness's. The rebuilt `PATH` keeps
every absolute component in the user's order, so what an absolute directory
there holds runs as the user's own; and the PreToolUse member quoted above,
which carries no guard, assumes the user's `PATH` holds no empty, `.` or
other relative component: where one is present and the working directory
holds a `strk`, that working-directory `strk` runs on each `strk` Bash call
the member sees (amendment
`round-461-stage-five-move-and-disclosures`, task **#472**).

**On PreToolUse**, `telemetry hook` rewrites a simple `strk` command —
no separator, pipeline, substitution or redirection — to carry
`--x-corr=call=…,turn=…,agent=…,role=…,role_key=…` right after its
positionals, removing any caller-typed `--x-corr` first, and prints only
`hookSpecificOutput` with `hookEventName` and an `updatedInput` that is
the received `tool_input` with only `command` replaced, never a
`permissionDecision`. It rewrites only when `strk` on its `PATH` is the
binary running it, and leaves alone what it cannot resolve: an unknown
verb, a help token, too few positionals. Each raw harness value is
checked before digesting: ASCII letters, digits, `_`, `-` and `:`, at
most 128 bytes; an id failing the check drops its key, a role failing it
is `invalid`; when no key survives, it prints nothing. Ids are digested, so no raw harness id reaches the
command. On any
fault it prints nothing. Two installed copies compute the same rewrite.
**On PermissionRequest** it decides nothing: it counts a request whose
command carries the flag, in a file in `.selftracked/journal/` that
`telemetry clear` deletes (two installed copies count twice), and prints a `systemMessage` naming the rewrite,
which print mode does not show.

The dispatcher accepts `--x-corr` on every sub and keeps it off help
pages, `cmd.flags` and `cmd.argv` (before the clip). Its value is
comma-separated `key=value` pairs, each of `call`, `turn`, `agent`,
`role`, `role_key` at most once, `role` a §6.1 word, `role_key` only
beside `role=plugin` or `role=custom`, and every other value exactly 12
lowercase hex characters; anything else is a `usage` refusal.

**`telemetry correlation on` prints the recipe**: an exact allow rule
(`Bash(strk list)`) stops matching a rewritten call and prompts, or
refuses in print mode, while `Bash(strk *)` and `Bash(strk <verb> *)`
keep matching; the hook's and the shell's `strk` must be one build, else
the flag is refused; compound commands stay uncorrelated; deny and ask
rules see the rewritten text, which shows in prompts and denials; keep
one installed copy; the two switch sources, the trust caveat, that
the variable is turned off only where it was set, and — for a repository
without the plugin, which carries no correlation member until it commits
them — the two members quoted at the head of this section, verbatim.
```

After:

```
of its own under such a `PATH` is the harness's. The rebuilt `PATH` keeps
every absolute component in the user's order, so what an absolute directory
there holds runs as the user's own.
```

### Edit 4 — §11.1, the plugin's closed member list

Before:

```
nowhere else and, finding none, prints the install instruction and exits 0;
§11.4's **correlation hooks**, inert until their switch is on; and the
**version gate** (§11.5): a PreToolUse dispatcher on every Bash call and
the script it runs, which also runs §11.4's PreToolUse handler. The
plugin README states §11.4's recipe, the working-loop skill carries §9's
two `--x-corr` sentences, and §16's settings-fence step compares the
plugin's PermissionRequest copy with §11.4 and its PreToolUse member — the
dispatcher — with §11.5.
```

After:

```
nowhere else and, finding none, prints the install instruction and exits 0;
and the **version gate** (§11.5): a PreToolUse dispatcher on every Bash
call and the script it runs. §16's settings-fence step compares the
plugin's PreToolUse member — the dispatcher — with §11.5.
```

### Edit 5 — §11.5, the dispatcher runs the gate alone

Before:

```
**The dispatcher is one hook command** (option 7C): the plugin's PreToolUse
member runs `scripts/pre-tool-use.sh`, which evaluates the gate and then,
when the command matches `Bash(strk *)` and the gate is not red, runs `strk
telemetry hook` on the same input and prints its output unchanged — one
member per Bash matcher, so the two never race; on any fault of the handler
it prints nothing and exits 0, as §11.4 requires. The plugin-free settings
file (§9 stage 7) carries its SessionStart hook and no gate, and §11.4's
two correlation members only where stage 7 offered them (correlation on,
no project-scope plugin).
```

After:

```
**The dispatcher is one hook command** (option 7C): the plugin's PreToolUse
member runs `scripts/pre-tool-use.sh`, which evaluates the gate. The
plugin-free settings file (§9 stage 7) carries its SessionStart hook and
no gate.
```

### Edit 6 — §1, revision history

Before:

```
(rev 3.191) → this revision.
```

After:

```
(rev 3.191) → the correlation hook retires: §11.4 keeps only the hook
commands' `PATH` rule, its correlation members, rewrite, flag and recipe
removed; §11.1's member list and §11.5's dispatcher lose the handler
(`the-correlation-hook-retires`, §11.1, §11.4, §11.5; epic `telemetry`,
story S10, tasks **#377** and **#481**)
(rev the next free revision) → this revision.
```

## Code and plugin text that land with the pack

The pack is applied in one commit with this code; the obligations of all
three proposals are listed here once.

- `internal/verb/telemetry_hook.go` is deleted; `internal/verb/telemetry.go`
  loses the `hook` and `correlation` subs, `correlationRecipe`, and the
  status lines `correlation`, `corr_today`, `claude_without_corr` and
  `permission_requests_correlated` (`claude_without_trace` and the
  trace warning stay); `internal/verb/help_session.go` loses their pages.
- `internal/cli/corr.go` and `internal/cli/xcorr_test.go` are deleted;
  `internal/cli/dispatch.go` and `internal/cli/cli.go` stop extracting
  and judging `--x-corr` and stop exempting `telemetry hook` from the
  journal, so a typed `--x-corr` reaches the sub's flag set and is
  refused as any unknown flag is.
- `internal/telemetry`: `observer.go` and the observer counter, the
  correlation marker and switch (`storage.go`, `switches.go`), the hook
  keys and role vocabulary (`detect.go`, `record.go`) go; `RecordShape`
  becomes 4; tests follow.
- `plugin/scripts/pre-tool-use.sh` runs the gate alone;
  `plugin/hooks/hooks.json` loses the PermissionRequest member and its
  description the correlation clause; `plugin/README.md`, `README.md`,
  `plugin/skills/selftracked/SKILL.md`,
  `plugin/skills/selftracked/references/PROMPT.md` and
  `plugin/skills/init-tracker/SKILL.md` lose the correlation text;
  `scripts/check-settings-fence.py`, its fixture and `Makefile` drop the
  PermissionRequest row; `scripts/check-plugin.sh` and its fixture
  follow; `test/jsonsweep/jsonsweep_test.go` drops the two
  `telemetry correlation` rows.

## Status

Drafted 2026-10-08; size class **full**; review tier **FULL** (hooks and
code, `.claude/critic-lenses.md` §0), one round over the applied pack and
its code. Pack order: 1 of 3, applied first. Accepted 2026-10-08 on the
ratification below; applied as revision 3.192 by the commit that carries
the pack and its code. The owner replaced the FULL round with
independent verifiers under the main loop's adjudication (2026-10-08):
`docs/research/2026-10-08-481-verifier-review-outcome.md`.

## Ratification

Owner ruling, 2026-10-08, by meaning: option R1 of
`docs/research/2026-10-08-377-correlation-hook-fate.md` — retire the
hook. Beyond the ruling, this text decides: §11.4 keeps its number and
the `PATH` rule under a new title, so every existing citation of that
rule still resolves; the change travels as a pack of three because of
the size cap.

The owner ratified the pack's text and the decisions beyond the
ruling stated above as drafted, 2026-10-08, by meaning.
