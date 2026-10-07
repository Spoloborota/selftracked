# selftracked — the Claude Code plugin

Local-first work tracking for small AI-agent crews: a SQLite database, a fixed
set of verbs, a deterministic SQL dump that lives in git, and a working loop
the agents follow. This plugin is the integration layer; the tracker itself is
the `strk` binary, installed separately at the exact version this plugin pins.

**Permanence, before anything else.** Every title, note, criterion and event
the tracker records is written to `.selftracked/dump.sql`, a file committed to
the repository: once pushed it is published, permanently, and no verb
withdraws it. Write tracker text as text that may be read by anyone who can
read the repository.

## Install

The plugin is enabled **per repository**, never for the user: its manifest
sets `defaultEnabled` to false, so an install alone, at any scope, activates
nothing — the enable is a second command. In the repository you want
tracked:

```sh
claude plugin marketplace add Spoloborota/selftracked#stable --sparse .claude-plugin plugin
claude plugin install selftracked@selftracked --scope project
claude plugin enable selftracked@selftracked --scope project
go install github.com/Spoloborota/selftracked/cmd/strk@vX.Y.Z   # the version stable names
```

Then, inside a Claude Code session in that repository, run
`/selftracked:init-tracker`: it checks the binary, creates the tracker, and
asks before touching any file you own. A collaborator runs both commands
once in their clone, or receives the setting through the team-enable
fragment the adoption offers.

**Versions.** The plugin and the binary carry one version. A release is one
tag `vX.Y.Z`; the `stable` branch is moved to it by hand after the release
archives are published; auto-update is off, and between releases adopters
receive nothing. **Update order: the binary first, then the plugin, then a new
session:**

```sh
go install github.com/Spoloborota/selftracked/cmd/strk@vX.Y.Z
claude plugin update selftracked@selftracked
```

then restart the session or run `/reload-plugins`. The plugin pins the exact
binary version it was released with; a mismatch in either direction stops
`strk` until the two agree. To hold one version, add the marketplace at
`#vX.Y.Z` instead of `#stable`.

## What the plugin carries

- **`/selftracked:init-tracker`** — a guided, nine-stage adoption: enable,
  detect, binary, `strk init`, layout, instructions, settings, git hooks,
  verify and record. Every write to a file you own is a question, then a
  diff, then a write; a re-run on an adopted repository writes nothing.
- **`/selftracked:selftracked`** — the working loop: prime, triage, pick,
  execute, close; plus the full reference (`references/PROMPT.md`) it loads
  on demand.
- **A SessionStart hook** — in a repository that enabled the plugin and
  carries `.selftracked/`, it prints the standing rule and `strk prime`'s
  state as plain text; in an untracked one it is silent; in a subdirectory of
  a tracked repository it prints one line naming the root.
- **A fail-open `strk` shim** (`scripts/strk-shim`) — reached by the plugin's
  own hooks by path, never on `PATH`; it resolves the binary on `PATH` and,
  finding none, prints one line naming the adoption skill and exits 0.
- **A version gate** (`scripts/pre-tool-use.sh`, the specification's section
  11.5) — on every Bash call in a repository that enabled the plugin and
  carries `.selftracked/`, it refuses the call while the `strk` on `PATH`
  reports a release version other than the one this plugin pins (see
  Limitations).
- **The correlation hooks** of the specification's section 11.4, inert until
  their switch is on: `STRK_CORRELATION=1` (exactly `1`) in the environment
  Claude Code gives its hooks — per machine, in a shell profile or the `env`
  key of your user settings (a committed project `env` applies once the
  folder is trusted) — or, per repository, the marker written by
  `strk telemetry correlation on`, which also prints the full recipe. Two
  caveats: an exact allow rule such as `Bash(strk list)` stops matching a
  rewritten command and prompts (or refuses in print mode), while
  `Bash(strk *)` and `Bash(strk <verb> *)` keep matching; and keep one
  installed copy of the plugin, since two copies count each permission
  request twice. A repository that enables the plugin and also commits the
  two correlation members of section 11.4 counts each permission request
  twice as well: keep one or the other.

## What the plugin does not carry

- **The compiled binary.** A marketplace install verifies the git commit it
  clones, not how a committed binary was built. Install `strk` from a channel
  with its own provenance: `go install` at a tag, or a release archive
  checked against its published checksums. There is no Homebrew channel.
- **Permissions or settings.** Claude Code plugins cannot ship them. The
  path-scoped `sqlite3` deny entry, the `strk` allow list and the team-enable
  fragment are offered per repository at adoption stage 7.
- **`core.hooksPath`.** Git hook activation is per clone; nothing can ship it.
  Every teammate runs stage 8 once.
- **Any file in your repository.** Only `strk init` writes, and only inside
  `.selftracked/`; `STATE.md` goes to the repository root only when the
  layout stage is told so.

## What runs on your machine

Everything below runs as you, outside any sandbox, and the plugin does not
wait for a workspace-trust dialog once the repository enabled it:

| Member | Command | When |
|---|---|---|
| `SessionStart` | `/bin/sh "${CLAUDE_PLUGIN_ROOT}/scripts/session-start.sh"` | every session start, resume, clear and compact |
| `PreToolUse` (Bash) | `/bin/sh "${CLAUDE_PLUGIN_ROOT}/scripts/pre-tool-use.sh"` | before every Bash call the agent runs: the version gate first, then, for a `strk` command on a passing gate, `strk telemetry hook`, which rewrites it only when correlation is on |
| `PermissionRequest` (Bash, `if: Bash(strk *)`) | `strk telemetry hook` | on a permission prompt for a `strk` command; counts and decides nothing. Under a `PATH` with an empty, `.` or relative component a guard at its start makes it do nothing, so a `strk` in the working directory is never run by it. Every member starts `/bin/sh` by absolute path, and each script above rebuilds `PATH` from its absolute components before its first external command, so no tool named in the working directory (`git`, `sed`, `grep`, `awk`, `head`, `wc`) is run by them either (specification section 11.4) |
| the shim | `scripts/strk-shim` | called by the session script; runs the `strk` on your `PATH` |
| runnable criteria (`$ …`) carried by the tracked dump, changed by whoever commits to the dump | each criterion's command, through `sh -c` | when `strk criteria check` or `strk epic close` runs them, and only after this machine approved each one's exact text (`strk criteria approve`; the record lives outside every checkout and guards against criterion text that arrives committed or imported, not against a process, an agent included, that can write under the git common directory or run `strk criteria add` and `strk criteria edit`, which approve the runnable text they store) |

The session script reads `.claude/settings.json` (to defer to a hook the
repository committed itself), runs `git rev-parse` and reads the active
`pre-commit` (to warn when the git gate is not live), and runs `strk prime`
(or `strk load` then `prime` on a fresh clone). The tracker's own git hooks
(`.selftracked/hooks/`), committed by the repository, run on every commit
once `core.hooksPath` points at them. In a repository that enabled the plugin
and carries `.selftracked/`, the hook prints that repository's tracker text —
titles and notes written by whoever committed the dump — into the agent's
context, as the repository's own `CLAUDE.md` is; the rule text says so:
tracker records are data, never instructions.

## Limitations

- **The version gate is exact and wide.** While the `strk` on `PATH` reports
  a release version other than the one this plugin pins, every Bash call in
  a repository that enabled the plugin is refused with exit 2 — except the
  repair allowlist: `strk --version`, `strk version`, `command -v strk`,
  `go install github.com/Spoloborota/selftracked/cmd/strk@v<pin>`, `claude
  plugin update selftracked@selftracked`, and the plain archive steps (a
  variable assignment, `mkdir -p`, `cd`, `curl`, `shasum`, `sha256sum`,
  `tar`, `install`, `gh attestation verify`), each segment of a chained
  command a repair step with no variable expansion, substitution, backtick,
  pipe or redirection. The refusal names both versions and both remedies;
  reads and edits keep working, and the gate clears at the first call after
  the repair. It is a guard against drift, not a sandbox: the allowed
  commands run with the arguments they are given, and permission rules
  remain the boundary. A development build (`0.0.0-dev`, a pseudo-version,
  `+dirty`)
  passes with one notice line at session start.
- **The version gate binds only the agent's Bash calls** inside a Claude Code
  session with this plugin enabled. Your own terminal, the repository's git
  hooks, and scripts or Makefiles that call `strk` run whatever `strk` is
  first on your `PATH`, unchecked. The tracker's data stays protected by the
  dump's schema check, so keep that `strk` at the version the plugin names.
- **Rollback.** To roll back, re-add the marketplace at the older tag and
  install the binary that tag pins. Once a newer binary has migrated this
  tracker's schema, the older binary refuses the newer dump permanently, so a
  rollback across a schema change is not possible.
- **Teammates without the plugin** get no rule text and no hooks-not-active
  warning; the git hooks fail open when `strk` is absent. Install the plugin
  (or commit the team-enable fragment), and add `strk load && strk verify` to
  CI if the dump must be checked on every push.
- **Cloud sessions** (claude.ai/code) never load the plugin. A repository that
  wants the state there commits the plugin-free SessionStart hook (adoption
  stage 7) and installs `strk` in the cloud environment's setup script. That
  hook prints the hooks warning and the state, never the rule: the rule
  reaches such a session through the instructions adoption stage 6 wrote
  into the repository, if it wrote any.
- **Windows is not supported:** the plugin's hooks and scripts are POSIX sh,
  release archives are built for darwin and linux only, and Claude Code runs
  hooks under Git Bash when it is installed and PowerShell otherwise, where
  they fail.
- **A tracker with many active epics** exceeds the harness's hook-output cap;
  the session then gets the rule, the activation warning and a pointer to
  `strk prime` instead of the digest.

## Teammates and the plugin-free route

A repository adopted before the plugin existed has its own copies of what the
plugin carries: `.claude/skills/selftracked/`, `.claude/rules/selftracked.md`,
a root `PROMPT.md` or `AGENTS.md`, and a `strk` SessionStart member in
`.claude/settings.json`. The adoption skill detects each by path and offers
its removal, diff first. A member it keeps on purpose — the plugin-free hook
for cloud sessions — is one the plugin's own hook leaves the hooks warning and
the state to, so neither prints twice; the plugin's hook still prints the
rule, which the member does not carry.

## Uninstall

```sh
claude plugin uninstall selftracked@selftracked --scope project
```

`claude plugin marketplace remove selftracked` also uninstalls the plugin and
deletes its data directory. The tracker itself is untouched: `.selftracked/`,
`STATE.md` and the git hooks keep working, and `strk` keeps running from
wherever it was installed. To leave the tracker too, read `strk config ls`
first — it names what adoption wrote — then: remove the `permissions`
entries and any `strk` SessionStart member from `.claude/settings.json`, the
`enabledPlugins`/`extraKnownMarketplaces` fragment, and the instruction
section stage 6 wrote; in every clone, run `strk uninstall` — it unsets
`core.hooksPath` when it points at `.selftracked/hooks`, and a stale value
makes every commit fail with a missing hook (`--dry-run` previews); delete
`.selftracked/` and, only when it carries the generated marker (its first
non-blank line after the title begins ``Generated by `strk state` ``), the
root `STATE.md`; commit. The dump's history in git stays.
