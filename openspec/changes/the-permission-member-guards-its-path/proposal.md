# Change: the PermissionRequest member guards its PATH

Target: `docs/v0-spec.md` at revision 3.174 — §11.4 and §1's history.
Revision bump: **the next free revision** at application. Size class
**full** (a shipped hook command changes). Task **#437**, epic
`plugin-implementation`, story S3.

## Rationale

Critic round #386's fork 9
(`docs/research/2026-10-03-386-critic-round-outcome.md`, "The forks frozen
to the tracker", and its security-class row V-E-8): the plugin's
PermissionRequest member runs `strk` by its bare name
(`plugin/hooks/hooks.json`, the `PermissionRequest` command). Under a
`PATH` with an empty or relative component a shell resolves that name in
the working directory, so a file named `strk` in a cloned repository would
run when a `strk` command reaches a permission prompt — before the user
answers it. The `PATH` a hook receives is undocumented
(`docs/research/2026-10-02-plugin-pitfalls-adjudicated-a.md:43`). The
plugin's other two callers were cured in the round: the dispatcher runs
the gate's resolved path, and the shim walks absolute components only.
The member decides nothing and only counts, so doing nothing under such a
`PATH` costs a count and no behaviour. The ruled cure guards the name
`strk`; the independent verifier of this proposal showed that the word
`sh` opening the command is resolved through the same `PATH` first, as it
is for every hook command of the plugin. That is wider than fork 9 and is
stated as a residue (Edit 2) under task **#446**, not cured here.

## Inline delta

### Edit 1 — §11.4, the quoted PermissionRequest member

Before:

```
  "PermissionRequest": [{"matcher": "Bash", "hooks": [{"type": "command", "if": "Bash(strk *)", "timeout": 5, "command": "sh -c 'o=$(strk telemetry hook 2>/dev/null) && printf %s \"$o\"; exit 0'"}]}]}}
```

After:

```
  "PermissionRequest": [{"matcher": "Bash", "hooks": [{"type": "command", "if": "Bash(strk *)", "timeout": 5, "command": "sh -c 'case :$PATH: in *::*|*:[!/]*) exit 0;; esac; o=$(strk telemetry hook 2>/dev/null) && printf %s \"$o\"; exit 0'"}]}]}}
```

### Edit 2 — §11.4, the sentence that states the guard

Before:

```
blocks nothing, and it never migrates the database: `telemetry`'s
version gate is §8.6's comparison (i) alone.
```

After:

```
blocks nothing, and it never migrates the database: `telemetry`'s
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

### Edit 3 — §1, revision history

Before:

```
(rev 3.174) → this revision.
```

After:

```
(rev 3.174) → the PermissionRequest member guards its `PATH`: §11.4's
quoted member opens with a guard and does nothing under a `PATH` with an
empty or relative component (`the-permission-member-guards-its-path`,
§11.4; epic `plugin-implementation`, story S3, task **#437**)
(rev the next free revision) → this revision.
```

## Code and tests that land with the text

- `plugin/hooks/hooks.json`: the PermissionRequest command becomes Edit
  1's, byte for byte; the settings fence (`make check-settings-fence`)
  holds the two equal.
- `scripts/check-plugin.sh`: the member's command, read from
  `hooks.json`, is run under `sh` beside a planted working-directory
  `strk` with an empty, a `.` and a relative `PATH` component and must
  leave it unrun and exit 0, a relative component in the last position
  included; under an absolute `PATH` holding a fake
  `strk` it must run that one. `scripts/check-plugin-fixture.sh`: a member
  without the guard is named red.
- `plugin/README.md`: the PermissionRequest row of the "what runs" table
  names the guard.
- The shim's and the gate library's own `PATH` walks are held by the
  hostile-`PATH` case task **#439** added to the same gate.

## Status

Accepted on the ruling below; applied 2026-10-03 as revision 3.175 by the
commit that carries this proposal; an independent verifier re-derived the
text and the code the same day. Size class: full. The text
and the code land in one commit. Review tier under
`.claude/critic-lenses.md` §0: FULL (a shipped hook on the security
boundary), held with story S3's closing round (task **#445**).
Round held:
`docs/research/2026-10-04-445-critic-round-outcome.md`.

## Ratification

Owner rulings of 2026-10-03, recorded in English by meaning. On task
**#428**: the nine forks of round #386 are accepted as recommended — fork
9, option B: an inline guard that does nothing unless every `PATH`
component is absolute, the same text in §11.4 and in `hooks.json`. Row
V-E-8 was signed as residue until this cure lands.
