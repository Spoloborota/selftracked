# Change: hook commands rebuild their PATH

Target: `docs/v0-spec.md` at revision 3.181 — §11.1's quoted command and
its script sentence, §11.4's quoted members and its residue paragraph,
§11.5's quoted member and its last sentence, §16's plugin gates, §1's
history (eight edits). Revision bump: **the next free revision** at
application. Size class **full** (code, gate cases, red fixtures). Task
**#446**, epic `plugin-implementation`, story S4.

## Rationale

Under a `PATH` with an empty or a `.` component the harness ran a
working-directory file named `sh` for a hook command's first word, and
under an empty component the plugin's scripts ran working-directory files
named `git`, `head`, `sed` and `wc` — the dispatcher on every Bash call
(measured 2026-10-03,
`docs/research/2026-10-03-hook-commands-under-a-hostile-path.md`, facts
1-3). Only the `strk` lookup and the PermissionRequest member were guarded
(fact 4); §11.4 states the rest as a residue left to #446. The owner ruled
option (B) of that document on 2026-10-03
(`docs/research/2026-10-03-444-446-owner-rulings.md`, "Task #446"), and
after critic round #445 added the riders this amendment carries
(`docs/research/2026-10-04-round-445-owner-rulings.md`, security rows 1, 2
and 4, and "Riders on #446"): the two §11.4 sentences and the README row
rewritten, a planted `grep` reaching the gate library as a gate case, the
session script's settings scan made linear (quadratic today: about 0.6 MB
crosses the hook's 20-second timeout) with a gate case, §11.5's sentence
naming a member the fragment no longer carries, the session script's
silent exit on a fault of the gate library stated, and a gate case for the
`reports no version` notice.

## Inline delta

### Edit 1 — §11.1, the quoted command

Before:

```
sh "${CLAUDE_PLUGIN_ROOT}/scripts/session-start.sh"
```

After:

```
/bin/sh "${CLAUDE_PLUGIN_ROOT}/scripts/session-start.sh"
```

### Edit 2 — §11.1, the script's order

Before:

```
every Bash call there; it runs
§11.5's version gate — on a red gate it prints the refusal on stdout and
exits 0, the rule text and the state skipped, and for an unstamped build it
prints the one notice line and goes on; it defers the guard and the state
to the repository's own hook — when `.claude/settings.json` carries a `strk`
```

After:

```
every Bash call there; before its first external command it rebuilds
`PATH` from its absolute components, with shell builtins, and exports it
(§11.4); it runs
§11.5's version gate — on a red gate it prints the refusal on stdout and
exits 0, the rule text and the state skipped, for an unstamped build it
prints the one notice line and goes on, and when the gate's library cannot
be sourced or defines no gate it prints nothing and exits 0 (a fault of the
gate, which refuses nothing, §11.5); it defers the guard and the state
to the repository's own hook — the settings file read in one pass, linear
in its size, so one of hundreds of kilobytes stays inside the hook's
timeout — when `.claude/settings.json` carries a `strk`
```

### Edit 3 — §11.4, the quoted members

Before:

```
{"hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "if": "Bash(strk *)", "timeout": 5, "command": "sh -c 'o=$(strk telemetry hook 2>/dev/null) && printf %s \"$o\"; exit 0'"}]}],
  "PermissionRequest": [{"matcher": "Bash", "hooks": [{"type": "command", "if": "Bash(strk *)", "timeout": 5, "command": "sh -c 'case :$PATH: in *::*|*:[!/]*) exit 0;; esac; o=$(strk telemetry hook 2>/dev/null) && printf %s \"$o\"; exit 0'"}]}]}}
```

After:

```
{"hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "if": "Bash(strk *)", "timeout": 5, "command": "/bin/sh -c 'o=$(strk telemetry hook 2>/dev/null) && printf %s \"$o\"; exit 0'"}]}],
  "PermissionRequest": [{"matcher": "Bash", "hooks": [{"type": "command", "if": "Bash(strk *)", "timeout": 5, "command": "/bin/sh -c 'case :$PATH: in *::*|*:[!/]*) exit 0;; esac; o=$(strk telemetry hook 2>/dev/null) && printf %s \"$o\"; exit 0'"}]}]}}
```

### Edit 4 — §11.4, the residue paragraph

Before:

```
version gate is §8.6's comparison (i) alone. The PermissionRequest member
opens with a guard and does nothing — no count, no message — under a
`PATH` that has an empty or relative component, so a file
named `strk` in the working directory is never run by it; the dispatcher
of §11.5 needs no such guard, since it runs the path the gate resolved
among absolute components. The guard covers the name `strk` and nothing
before it: the word `sh` that opens this command, and every other hook
command the plugin and the settings fragment carry, is resolved, where a
shell starts the hook, by that shell through the same `PATH` (how the
harness starts a hook is not established) — a residue stated here and
left to task **#446**.
```

After:

```
version gate is §8.6's comparison (i) alone. **No hook command of the
plugin runs a working-directory file through `PATH`** (amendment
`hook-commands-rebuild-their-path`; task **#446**): every member the plugin
carries, and the settings fragment's member (§9 stage 7), starts `/bin/sh`
by absolute path, and each of the plugin's scripts — the session script,
the dispatcher and the shim — rebuilds `PATH` from its components that
begin with `/`, with shell builtins, exports it, and only then runs its
first external command; the fragment's member does the same inline, right
after its `STRK_CALLER` export. Measured: with an empty or a `.` component
in `PATH` the harness ran a working-directory `sh` for a hook's first word,
and with an empty component the scripts ran working-directory `git`,
`sed`, `head` and `wc`
(`docs/research/2026-10-03-hook-commands-under-a-hostile-path.md`). A
fragment member committed before this amendment keeps its bare `sh` until
the adopter replaces it through the settings stage (§9 stage 7), as §11.1
says of older members.
The PermissionRequest member keeps its guard and does nothing — no count,
no message — under such a `PATH`, since its one command is the bare
`strk`; the dispatcher of §11.5 runs `strk` by the path the gate resolved
among absolute components, and its tools through the rebuilt `PATH`.
Residue: a system without `/bin/sh` — a few exist; macOS and the
mainstream Linux distributions have it, and v0 targets POSIX environments
(§9) — runs no hook of the plugin, and what the harness runs for commands
of its own under such a `PATH` is the harness's.
```

### Edit 5 — §11.5, the quoted member

Before:

```
{"hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "timeout": 5, "command": "sh \"${CLAUDE_PLUGIN_ROOT}/scripts/pre-tool-use.sh\""}]}]}}
```

After:

```
{"hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "timeout": 5, "command": "/bin/sh \"${CLAUDE_PLUGIN_ROOT}/scripts/pre-tool-use.sh\""}]}]}}
```

### Edit 6 — §11.5, the plugin-free settings file

Before:

```
it prints nothing and exits 0, as §11.4 requires. The plugin-free settings
file keeps §11.4's direct member; it has no gate.
```

After:

```
it prints nothing and exits 0, as §11.4 requires. The plugin-free settings
file (§9 stage 7) carries one member, its SessionStart hook: no
correlation member and no gate.
```

### Edit 7 — §16, the plugin's gates

Before:

```
  is executable and fail-open (it exits 0 and prints the install instruction
  when no binary resolves), and so does the session hook's script run with
  an empty `PATH`; and at a release tag the plugin's manifest `version`
```

After:

```
  is executable and fail-open (it exits 0 and prints the install instruction
  when no binary resolves), and so does the session hook's script run with
  an empty `PATH`; with executables named `sh`, `git`, `sed`, `grep`,
  `awk`, `head`, `wc`, `dirname`, `basename` and `strk` planted in the
  working directory and a `PATH` holding an empty, `.` or relative
  component, the session script, the dispatcher, the shim and the
  fragment's member run none of them and still do their work, and a red
  fixture drops the rebuild from each in turn; a `.claude/settings.json`
  of 600 KB carrying a `strk prime` member is scanned and deferred to
  within the hook's timeout; a fake `strk` whose version line fails the
  character test makes the session script print the `reports no version`
  notice (§11.5); and at a release tag the plugin's manifest `version`
```

### Edit 8 — §1, revision history

Before:

```
(rev 3.181) → this revision.
```

After:

```
(rev 3.181) → hook commands rebuild their PATH: every hook member starts
`/bin/sh`, each plugin script and the fragment's member rebuild `PATH`
from its absolute components before the first external command, the
settings scan is linear, the gate-library fault is a stated silent exit
(`hook-commands-rebuild-their-path`, §11.1, §11.4, §11.5, §16; epic
`plugin-implementation`, story S4, task **#446**)
(rev the next free revision) → this revision.
```

## Code, plugin text and tests that land with the text

- `plugin/scripts/path-guard.sh` (new): `guard_path` rebuilds `PATH` from
  its `/`-prefixed components with builtins and exports it; sourced by
  `session-start.sh`, `pre-tool-use.sh` and `strk-shim` before their first
  external command, each resolving its own directory with builtins.
- `session-start.sh`: the deferral's awk scan reads the file line by line
  (linear), same recognition; the gate-library fault branch unchanged, now
  stated by §11.1.
- `plugin/hooks/hooks.json`: the three members start `/bin/sh`;
  `plugin/skills/init-tracker/settings-fragment.json`: `/bin/sh -c`, the
  inline rebuild after `STRK_CALLER`'s export; `plugin/README.md`: the
  member table and the PermissionRequest row.
- `scripts/check-plugin.sh`: a step planting the named tools beside the
  hostile `PATH` values of step 9 against all four runners (none runs,
  work still done — the planted `grep` covers the gate library), the
  600 KB settings scan, the `reports no version` notice;
  `scripts/check-plugin-fixture.sh`: the rebuild dropped from each script
  and from the fragment's member, a member opening with bare `sh`.
- The settings fence (`scripts/check-settings-fence.py`) compares the
  quoted members with `hooks.json`: Edits 1, 3 and 5 keep it green.

## Status

Accepted on the ruling below; applied 2026-10-05 as revision 3.182 by the
commit that carries this proposal, text and code in one commit. Size class
**full**. Tier **FULL** (hook commands, the security boundary,
`.claude/critic-lenses.md` §0), held as round #461 (round held:
docs/research/2026-10-07-461-critic-round-outcome.md). Text
verified independently (pass 1 FAIL, six findings fixed; pass 2 PASS); the
applied text and code were re-derived by an independent verifier before the
commit (outcome in the applying commit's message).

## Ratification

Owner ruling, 2026-10-03, by meaning: option (B) — each plugin script
rebuilds `PATH` from its absolute components before its first external
command and the hook members start `/bin/sh`; a full amendment over the
members quoted in §11.1, §11.4 and §11.5, with a fence update, a gate case
(planted tools beside a hostile `PATH`, none may run) and red fixtures;
the fragment's member takes the guard inline or stays a stated residue,
the proposal saying which — here: inline. Owner rulings, 2026-10-04, after
round #445, by meaning: the amendment rewrites §11.4's residue sentence,
its "needs no such guard" sentence and the README row mirroring them; a
planted `grep` reaching the gate library is a gate case; the cure lands
before the first plugin tag or marketplace announcement, publication of
the repository does not wait for it; the settings scan becomes linear with
a gate case, no fixed size cap; riders — §11.5's sentence naming §11.4's
direct member, the silent exit on a gate-library fault stated in §11.1, a
gate case for the `reports no version` notice. Beyond the rulings, this
text decides: the rebuild is one sourced library rather than three copies;
the planted-tool list is the tools the scripts and the fragment's member
call by bare name, plus `strk`; the 600 KB figure is the measured crossing
of the timeout.
