# Plugin distribution feasibility: can a Claude Code plugin carry or bootstrap the selftracked binary?

Date: 2026-09-01. Epic `plugin-distribution`, story S1, task #229.
Environment: Claude Code 2.1.252 (`claude --version`), macOS arm64,
`bin/selftracked` = Mach-O 64-bit arm64, 11,945,042 bytes (built 2026-08-31).
Target location of this document: `docs/research/2026-09-01-plugin-distribution-feasibility.md`.

## 1. Question

The first pilot installed selftracked by copying: `go install` (or `make
binaries`) put the binary on PATH, then `selftracked init` scaffolded the
skill, the rule, the SessionStart hook and the git hooks into the adopting
repository. The epic asks whether the same could instead be delivered as a
Claude Code **skill or plugin** (a marketplace package), and specifically
whether such a package can **carry or bootstrap the compiled Go binary**, or
whether binary distribution must stay a separate channel (a tagged release
artifact, #226; `go install`) with the plugin wrapping only the skill text
and hooks.

The outcome is evidence for a decision (S2), not code. No CLI code was
changed.

## 2. Method

Four sources, in this order of authority:

1. **Official Claude Code documentation** (`code.claude.com/docs/en/`:
   `plugins`, `plugins-reference`, `plugin-marketplaces`, `skills`,
   `hooks-guide`, `mcp`), quoted verbatim below. Anything the docs do not say
   is marked NOT DOCUMENTED.
2. **Two throwaway experiments** on this machine (§4, §5), with observed
   command output. Everything lived under a session scratch directory and a
   throwaway local marketplace; the install was reverted and the
   `installed_plugins.json` / `known_marketplaces.json` entries verified gone.
3. **Inspection of this machine's plugin cache** (`~/.claude/plugins/`),
   which already holds seven plugin installs from six marketplaces,
   including one installed from a local directory marketplace.
4. **Prior art** on GitHub: plugins that ship or bootstrap a compiled CLI,
   and the `anthropics/claude-code` issue tracker.

## 3. What the documentation says a plugin can and cannot carry

**A binary is a first-class plugin component.** The plugin file-locations
table lists:

> "Executables | `bin/` | Executables added to the Bash tool's `PATH` and
> invokable as bare commands while the plugin is enabled. You can't include
> this directory in a plugin you distribute through claude.ai organization
> settings." (plugins-reference)

`scripts/` is documented as "Utility scripts for hooks/MCP"; no file-type restriction
exists. The only size caps found are 256 MiB for `archive` and
`command`-copy sources; no cap is stated for `git`/`github` sources
(plugin-marketplaces). A 12 MB binary is well inside every cap.

**Install copies the plugin wholesale and keeps permissions.**

> "File permissions and executable bits are preserved during the copy into
> the plugin cache. This allows plugins to include executable scripts
> (referenced via `${CLAUDE_PLUGIN_ROOT}/scripts/...` in hooks or MCP
> servers)." (plugin-marketplaces)

> "Copies the plugin into `~/.claude/plugins/cache/<marketplace>/<plugin>/<version>/`
> … No install-time hooks run. The plugin is inert until you reload."
> (plugin-marketplaces)

So there is **no install-time script**. The single exception is a marketplace
entry with `"source": "command"`: "The command must print exactly one line on
stdout (an absolute directory path) and exit with code 0. Claude Code runs
the command when installing and re-runs it once per session in the
background" — the one documented place where an arbitrary program (e.g. a
build-or-download step) runs as part of plugin resolution. Experiment 01
found that installing such a source non-interactively is refused (§4, Q5).

**`${CLAUDE_PLUGIN_ROOT}` reaches hooks, MCP servers and plugin skills.**
The docs give the exact shape this project needs — a hook running a shipped
binary:

> `{"hooks": {"PostToolUse": [{"matcher": "Write|Edit", "hooks": [{"type":
> "command", "command": "\"${CLAUDE_PLUGIN_ROOT}\"/bin/format-tool"}]}]}}`
> (plugins-reference)

and an MCP server whose `command` is `${CLAUDE_PLUGIN_ROOT}/servers/db-server`
(mcp). `${CLAUDE_PLUGIN_DATA}` (`~/.claude/plugins/data/{id}/`, "persistent
across updates", for "Dependencies, generated code, caches") is the
documented home for anything a bootstrap step downloads.

**Plugin hooks merge with, not replace, the repository's hooks.** "Plugin
`hooks/hooks.json` | When plugin is enabled | Yes, bundled with the plugin"
sits in the same table as `.claude/settings.json`; "when multiple hooks match
the same event, every hook's command runs… Text from `additionalContext` is
kept from every hook and passed to Claude together" (hooks-guide).

**What a plugin cannot carry (NOT DOCUMENTED, confirmed by omission from
the `plugin.json` schema and the directory table):** git hooks, `.claude/rules/*.md`
always-on rules, CLAUDE.md content. Nothing in the plugin pages reviewed
covers `.gitignore` lines or permission `deny` entries either. Plugins also "cannot reference files outside their directory";
paths that escape the plugin root are rejected.

**Platform-specific binaries: NOT DOCUMENTED.** No page mentions OS/CPU
detection or per-platform binary selection. A plugin that must run on
darwin/linux × arm64/amd64 has to solve this itself (§6.3).

**Testing without publishing:** `claude --plugin-dir ./my-plugin` "loads your
plugin directly without requiring installation"; `claude plugin validate .`
checks the manifests; a local directory can be a marketplace
(`claude plugin marketplace add ./my-marketplace`).

## 4. Experiment 01 — a plugin bundling `bin/selftracked`

A throwaway plugin `selftracked-probe` (manifest, `bin/selftracked` copied
from this repository's build, a `hooks/hooks.json` with a SessionStart hook
running `"${CLAUDE_PLUGIN_ROOT}"/bin/selftracked prime --json`, and a
10-line skill) inside a local marketplace `selftracked-probe-mkt`; an
adopting throwaway repository with `selftracked init` run and its
`.claude/settings.json` deleted so the plugin's hook was the only SessionStart
hook. Every `claude -p` run used a PATH from which every entry containing
`selftracked` was stripped, with `command -v selftracked` verified to fail
first.

| Q | Result | Evidence |
|---|---|---|
| Q1 SessionStart hook delivers `prime --json` into the model's context | **not observed** | three runs (`--plugin-dir`; the same with `--debug hooks`; after a real marketplace install): an explicit `(1) NONE` in the `--debug hooks` run, the item silently omitted in the other two; diagnosed in §5 |
| Q2 plugin `bin/` is on the Bash tool's PATH | **observed** | `command -v selftracked` → `…/plugins/selftracked-probe/bin/selftracked` in all three runs, including after install without `--plugin-dir` |
| Q3 marketplace install copies the binary intact and it runs | **observed** | cached copy under `~/.claude/plugins/cache/selftracked-probe-mkt/selftracked-probe/0.0.1/`, `cmp` against the source binary → IDENTICAL, mode `-rwxr-xr-x`, `file` → Mach-O 64-bit arm64, `prime --json` from the cached path succeeded in the adopting repository |
| Q4 plugin-provided skill is visible | **observed** | `selftracked-probe:selftracked-probe` listed in every run |
| Q5 `command`-source marketplace entry in `link` mode | **not run** | `claude plugin install` refuses to accept a command-source plugin non-interactively from inside a Claude Code session (explicit refusal message); it needs an interactive confirmation |

Cleanup: `claude plugin uninstall` + `claude plugin marketplace remove`;
`grep -c selftracked-probe` on `installed_plugins.json` and
`known_marketplaces.json` → 0 each. The cache directory itself is left to
Claude Code's own orphan sweep ("orphaned versions are marked and removed
after ~14 days").

**Answer to the core unknown: a plugin can carry the binary.** The copy is
byte-identical, executable, on PATH, and runs. Nothing in the docs or the
experiment blocks it for a git or local marketplace source.

## 5. Experiment 02 — why the SessionStart hook did not deliver `prime`

Q1's negative was the model's self-report, so the second experiment separated
three facts with objective markers: **F** the hook fired (the hook command
itself appended `date -u` to a marker file), **P** prime was produced (the
hook's stderr captured to a file, stdout tee'd to a file), **D** the context
was delivered (the model, with the Bash tool disallowed, asked whether its
context contains a token `MARKER-7731` that exists only in prime's output —
seeded as an epic goal, since task titles never appear in `prime --json` by
design).

| Run | Hook source | F | P | D |
|---|---|---|---|---|
| R1 | plugin `hooks/hooks.json`, `--plugin-dir`, `-p --output-format json` | fired | produced, stderr empty, marker present in stdout | **not delivered** |
| R2 | **control**: the same command in the adopting repository's own `.claude/settings.json`, no plugin | fired | produced | **not delivered** |
| R3 | plugin hook, `--print --output-format stream-json --verbose` | fired | produced | **not delivered** |

`--debug-file` gave the cause, identical in the plugin run and the control:

> `[DEBUG] Hook JSON output had unrecognized keys (ignored): instance,
> epics_active, epics_paused, epics_backlog, ready, triage, in_review, stale,
> sprint_goals, notices, totals, dump_divergence, dump_requires_newer_binary.`

Claude Code parses a hook's stdout: if it is valid JSON it is read as the
hook-output protocol (`hookSpecificOutput.additionalContext` and its
siblings) and unknown keys are dropped; for SessionStart "Claude Code adds
stdout it treats as plain text to Claude's context" (hooks-guide). `prime
--json` emits a flat JSON object with none of those keys, so the hook
"succeeds" and delivers nothing. The stream-json run shows the same: a
`hook_response` event carries the full prime payload, and the model's context
does not.

Two consequences:

1. **This is not a plugin problem.** The control run (R2) was a project
   hook in `.claude/settings.json` emitting the same stdout as the hook
   `selftracked init` scaffolds (`sh -c 'selftracked prime --json …'`): the
   identical JSON object, which the parser drops the same way (R2 differed
   only in instrumentation — absolute binary path, marker files, no
   `load` fallback). The
   SessionStart delivery that the first pilot's adoption criterion relies on
   (#226: "the SessionStart hook delivers prime into the agent's context") is
   not happening in `-p` mode on 2.1.252 with the current output shape. Task
   #233 (epic pilot-rework: "SessionStart hook exits 0 in every branch and
   headless prime delivery is unproven") now has a root cause; the fix — emit plain text, or wrap the JSON as
   `{"hookSpecificOutput": {"hookEventName": "SessionStart",
   "additionalContext": "<prime>"}}` — belongs to that epic, not this one.
2. For a plugin, the same fix applies to the plugin's `hooks/hooks.json`;
   nothing plugin-specific stands in the way once the output shape is right.

## 6. What a plugin would wrap

### 6.1 `init` today versus a plugin

From `internal/scaffold/scaffold.go` (`staticFiles`, lines 69–79;
`hookFiles`, lines 153–154) `init` writes: `PROMPT.md`, `AGENTS.md`,
`docs/decisions/_template.md`, three `docs/**/README.md` and three
`work/**/README.md`, `.claude/rules/selftracked.md`,
`.claude/skills/selftracked/SKILL.md`, `.claude/settings.json` (SessionStart
hook + `Bash(sqlite3:*)` deny), the tracked git hooks
`.selftracked/hooks/{pre-commit,post-commit}`, the database, the dump,
`STATE.md`, and a `.gitignore` section; git-hook activation
(`core.hooksPath`) is printed as advice, not performed.

| `init` artifact | Plugin can carry it? | Note |
|---|---|---|
| the binary | **yes** (§4) | `bin/` → on PATH; or `scripts/` + `${CLAUDE_PLUGIN_ROOT}` |
| `.claude/skills/selftracked/SKILL.md` | yes | namespaced `selftracked:<skill>`; live-reload of SKILL.md text |
| SessionStart prime hook | yes | `hooks/hooks.json`; merges with the repository's own hooks — **removes the settings-merge barrier** (`init` skips an existing `.claude/settings.json`, so repositories with prior Claude Code config get no hook today) |
| `Bash(sqlite3:*)` deny | NOT DOCUMENTED | stays in the repository's settings |
| `.claude/rules/selftracked.md` | no | stays scaffolded |
| git hooks + `core.hooksPath` | no | stays scaffolded and manually activated (#231, epic pilot-rework: activation is machine-local) |
| `PROMPT.md`, `AGENTS.md`, README templates, `.gitignore` | no | repository-tracked content by design |
| database, dump, `STATE.md` | no | per-repository state |

So a plugin replaces the **binary + skill + SessionStart hook** trio and
`init` keeps the repository-tracked scaffold. The two coexist rather than
compete: `init` would stop writing the skill and the settings hook (or keep
writing them for non-plugin users) — a spec-touching change for S2.

### 6.2 Bootstrap instead of carry

Alternatives if the binary is not bundled:

- **SessionStart hook bootstraps**: `command -v selftracked || go install
  github.com/Spoloborota/selftracked/cmd/selftracked@vX.Y.Z` needs a Go
  toolchain on the adopter's machine and a tag to pin (none exists; #226).
  A `curl` of a GitHub release asset into `${CLAUDE_PLUGIN_DATA}` needs the
  release pipeline first (§7) and a network call on the first session.
- **`command`-source marketplace entry** running a build/download script:
  documented, runs at install and once per session, but needs an interactive
  confirmation at install (§4, Q5) — unsuitable for an agent-driven install.
- **Prerequisite on PATH, documented in README**: the status quo; the
  pattern LSP-server plugins use.

Carrying is the simplest and needs no network or toolchain at session time;
its costs are per-platform binaries (§6.3) and a version bump per release.

### 6.3 The platform problem

The bundled binary is one OS/arch. Claude Code has no per-platform selection
(NOT DOCUMENTED). The precedent solves it with a shim: `claude-code-harness`
(github.com/Chachamaru127/claude-code-harness, Go engine, MIT) ships
`bin/harness-darwin-arm64`, `bin/harness-windows-amd64.exe`, … behind a
`bin/harness` shell script that picks the binary by `uname`; its docs state
"The Go binary (`bin/harness`) is pre-built and bundled with the plugin. No
local Go installation is required for most users." At ~12 MB per binary, a
darwin/linux × arm64/amd64 matrix is ~48 MB per version inside the
marketplace repository — under every documented cap, but every version bump
adds it to the marketplace's git history.

### 6.4 Prior art in one paragraph

Three patterns exist in the wild: (a) bundle per-platform binaries with a
shim (`claude-code-harness`, the direct precedent); (b) declare the binary a
PATH prerequisite (LSP plugins, e.g. DataDog's `datadog-agent-gopls`); (c) an
npm wrapper with per-platform `optionalDependencies` (`googleapis/mcp-toolbox`,
a Go MCP server; the esbuild/biome/turbo pattern). For Go itself the
conventional release channel is goreleaser → GitHub Releases with
per-platform archives and `checksums.txt`, optionally cosign/SLSA
provenance — which also produces exactly the files pattern (a) bundles.

## 7. Risks and constraints found

- **Executable-bit loss** is a recurring Claude Code deployment defect:
  anthropics/claude-code #39798 ("Plugin deployment strips execute bit from
  hook shell scripts"), #38686 (the same in the official `ralph-wiggum`
  plugin, "the underlying bug was never fixed"), and #39931, #40187, #39607,
  #39378, #39802 — all shell scripts, none a compiled binary, but the
  described mechanism (new inode, mode from umask) would hit a binary the
  same way. Experiment 01 preserved the bit on 2.1.252/macOS. Mitigation for
  a binary: a `chmod +x` guard in the shim before exec.
- **`bin/` is rejected on the claude.ai organization-settings channel**
  ("Plugin contains a top-level bin/ directory"); `scripts/` +
  `${CLAUDE_PLUGIN_ROOT}` works on every channel. Bare-command invocation
  (`selftracked …` in the skill text) needs `bin/`; otherwise the skill must
  spell `${CLAUDE_PLUGIN_ROOT}/scripts/selftracked`.
- **Version semantics**: "If you set `version` and push new commits without
  changing the version field, existing users keep the cached copy" — a
  release process must bump the plugin version whenever the binary changes.
- **`disableSkillShellExecution`** lets an organization neuter every
  skill's shell commands; a plugin whose skill drives a CLI is affected the
  same way a project skill is.
- **#40013** (stale): hooks from non-enabled marketplace plugins still fired
  during SessionStart — relevant to a plugin whose SessionStart hook runs
  `prime` in repositories that have no `.selftracked/`.
- The tracked git hooks and `core.hooksPath` activation stay outside any
  plugin (#231).

## 8. Answer

1. **Can a plugin carry the binary?** Yes — observed: a 12 MB Mach-O binary
   in `bin/` is copied byte-identical and executable into the plugin cache by
   a marketplace install, is on the Bash tool's PATH under a bare name, and
   runs `prime` in an adopting repository. The documentation names `bin/`
   as the component for exactly this.
2. **Can a plugin bootstrap it instead?** Only through a hook that runs
   `go install`/`curl` at session start (needs a tag and either a toolchain
   or a release pipeline) or a `command` source (needs an interactive
   confirmation at install). Bootstrapping is possible but strictly weaker
   than carrying for an agent-driven install.
3. **What would a plugin wrap?** The binary, the skill and the SessionStart
   hook. `init` remains for the repository-tracked scaffold (rule, git hooks,
   PROMPT.md/AGENTS.md, database). The plugin's own hook merges with any
   existing `.claude/settings.json`, which removes the pilot's settings-merge
   barrier.
4. **Binary distribution still needs the separate channel.** Per-platform
   binaries have to be built and versioned somewhere; a goreleaser release at
   the v0.1.0 tag (#226) is both the artifact for a bootstrap path and the
   input a bundling plugin copies in. The tag precedes any plugin.
5. **Independent of the decision**, the SessionStart hook as scaffolded today
   does not deliver `prime` into the context in `-p` mode (2.1.252): its
   JSON is parsed as hook protocol and dropped. This is #233's root cause and
   travels in epic pilot-rework.

## 9. Inputs to the decision record (S2)

Options the ADR/proposal should weigh, with what this research measured:

- **A. Plugin bundling per-platform binaries** (harness pattern): zero
  network/toolchain at session time; ~48 MB per version in the marketplace
  repository; needs a shim, exec-bit guard, and a release step that builds
  four binaries and bumps the plugin version.
- **B. Plugin with a bootstrap hook** pulling the tagged release into
  `${CLAUDE_PLUGIN_DATA}`: small plugin; first-session network call; needs
  the release pipeline and pinned-tag verification (checksums).
- **C. Status quo + plugin for text only**: binary via `go install`/release,
  plugin wraps skill and hook; keeps the PATH prerequisite the pilot had.
- **D. Not pursued**: `init` continues to scaffold everything; the
  settings-merge barrier is fixed inside `init` instead (pilot-rework).

Every option except D depends on #226 (a tag) and on the prime-output fix
(#233). The research does not decide; it records that A and B are feasible
and C is the fallback the epic text anticipated.
