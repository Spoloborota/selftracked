<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated 2026-09-01 as in its header. -->

# Can a Claude Code plugin/skill carry or bootstrap a compiled Go CLI binary?

Sourced exclusively from the official Claude Code docs (code.claude.com/docs/en/...), fetched 2026-09-01.
Primary pages used: `plugins.md`, `plugins-reference.md`, `plugin-marketplaces.md`, `skills.md`, `hooks-guide.md`, `mcp.md`.

---

## 1. Plugin anatomy — allowed dirs, arbitrary files, size limits

Plugin root layout, per `plugins.md` (https://code.claude.com/docs/en/plugins.md) and `plugins-reference.md` (https://code.claude.com/docs/en/plugins-reference.md):

> "| Directory | Location | Purpose | | `.claude-plugin/` | Plugin root | Contains `plugin.json` manifest (optional if components use default locations) | | `skills/` | Plugin root | Skills as `<name>/SKILL.md` directories | | `commands/` | Plugin root | Skills as flat Markdown files. Use `skills/` for new plugins | | `agents/` | Plugin root | Custom agent definitions | | `hooks/` | Plugin root | Event handlers in `hooks.json` | | `.mcp.json` | Plugin root | MCP server configurations | | `.lsp.json` | Plugin root | LSP server configurations for code intelligence | | `monitors/` | Plugin root | Background monitor configurations in `monitors.json` | | `bin/` | Plugin root | Executables added to the Bash tool's `PATH` while the plugin is enabled. You can't include this directory in a plugin you distribute through claude.ai organization settings | | `settings.json` | Plugin root | Default settings applied when the plugin is enabled |"

`plugins-reference.md`'s full directory-structure listing shows `bin/` explicitly holding a binary:

> "├── bin/ # Executables added to Bash tool PATH\n│   └── my-tool"

**Answer: yes, a plugin directory may contain arbitrary extra files, including a compiled `bin/mytool` binary.** `bin/` is a first-class, documented component whose entire purpose is to ship an executable — "Executables added to the Bash tool's `PATH` while the plugin is enabled" (plugins.md, plugins-reference.md). Nothing in the manifest schema restricts file types; `scripts/` for "Utility scripts for hooks/MCP" is likewise documented and shown holding a `.sh`/`.py`/`.js` mix, with no statement that only those extensions are allowed.

**Documented restriction on `bin/`:** it cannot ship in a plugin distributed "through claude.ai organization settings" (plugins.md → plugin-marketplaces.md#keep-executables-out-of-the-top-level-bin-directory) — this is an org-distribution-channel restriction, not a general prohibition on shipping executables.

**Size/type limits found:**
- No documented size or file-type limit for a plugin's own file contents in general.
- For plugin **sources**, two size caps are documented in `plugin-marketplaces.md` (https://code.claude.com/docs/en/plugin-marketplaces.md):
  - `command` source, copy mode: "256 MiB size limit, 20,000 entry limit"
  - `archive` (zip) source: "256 MiB size limit"
  - `command` source, link mode: "No size limits" (files stay in place, not copied)
  - No cap is stated for `git`/`github` sources.
- LSP servers have protocol message-size limits ("Message headers: up to 64 KiB … Message body: up to 32 MiB") — irrelevant to shipping a binary file, only to LSP JSON-RPC traffic.

A 10–20 MB Go binary is well under every documented cap (256 MiB), so nothing in the docs prohibits it.

---

## 2. How marketplace plugins are fetched/cached; install/update semantics

Source: `plugin-marketplaces.md` (https://code.claude.com/docs/en/plugin-marketplaces.md).

**Git/GitHub source** — cloned and copied:
> "Claude Code: 1. **Clones the repository** to a local cache at `~/.claude/plugins/cache` 2. **Resolves the pinned commit** if you specify `ref` (branch/tag) or `sha` (exact commit) 3. **Copies the plugin directory** into the versioned cache location 4. **Installs Node.js dependencies** into the cached copy"

**Local `path` source (in a marketplace's own repo/dir)** — also copied, not read in place:
> "Claude Code: 1. **Resolves the path** relative to the marketplace root (the directory containing `.claude-plugin/`) 2. **Copies the plugin directory** into `~/.claude/plugins/cache` 3. **Installs dependencies** into the cached copy" … "**Key difference**: Local paths are resolved against your local marketplace clone, not fetched fresh each time."

**Exception — `command` source in `link` mode** is the one case that is *not* copied:
> "For `command` sources with `"mode": "link"`, Claude Code uses the plugin directory **in place** without copying."

**File permissions / executable bits:**
> "File permissions and executable bits are **preserved during the copy** into the plugin cache. This allows plugins to include executable scripts (referenced via `${CLAUDE_PLUGIN_ROOT}/scripts/...` in hooks or MCP servers)."

**`claude plugin install` behavior** (no install-time hook):
> "What happens: 1. Claude Code fetches/clones the plugin source 2. **Copies the plugin into** `~/.claude/plugins/cache/<marketplace>/<plugin>/<version>/` 3. Installs eligible Node.js package dependencies 4. Records the installation in settings (`enabledPlugins`, `pluginConfigs`) 5. If successful, prompts to run `/reload-plugins` to activate. **No install-time hooks run**. The plugin is inert until you reload."

Node dependency install specifics, from `plugins-reference.md`:
> "Claude Code automatically runs `npm ci` or `bun install` on copied plugins with lockfiles: Supported lockfiles: `bun.lock`, `bun.lockb`, `npm-shrinkwrap.json`, `package-lock.json`. Skips: `yarn.lock`, `pnpm-lock.yaml`. Constraints: frozen resolution, no lifecycle scripts (`--ignore-scripts`), 60-second timeout."

**Exception that behaves like an install-time bootstrap hook — `command` source:**
> "Command sources allow plugins to be generated dynamically by running a local command… The command must print exactly one line on stdout (an absolute directory path) and exit with code 0. Claude Code runs the command when installing and re-runs it once per session in the background. Timeout default is 60 seconds (maximum: 600)."

This is the one documented mechanism where an arbitrary command runs at install time (and once per session) as part of plugin resolution — e.g. a build/fetch script that compiles or downloads the Go binary and prints the directory containing it. This is *not* a "hook" in the Hooks-system sense; it is a property of the marketplace entry's `source` field.

**Version/update semantics:**
> "Version resolution order: 1. Explicit `version` in marketplace entry or `plugin.json` 2. For git sources: the resolved commit SHA 3. For archive sources: the SHA-256 digest 4. For command sources: a hash of the directory contents" … "If versions match → skip (already cached). If versions differ → re-clone/download, copy to new cache path, reload in session." … "If you set `version` and push new commits without changing the version field, existing users keep the cached copy. You must bump the version on every release or omit it entirely." (Exception: `command` sources ignore `version` — they hash the output directory.)

Cache location and cleanup, `plugins-reference.md`:
> "Marketplace plugins are copied to `~/.claude/plugins/cache/`. Each version gets a separate directory. Orphaned versions are marked and removed after ~14 days."

Path-escape restriction relevant to a binary that lives outside the plugin dir:
> "Plugins cannot reference files outside their directory (e.g., `../shared-utils`). Claude Code rejects paths that escape the plugin root and loads without that component."

`claude plugin validate` (used before distributing, also run by the community-marketplace review pipeline) — checks `plugin.json` schema and that skill/command/agent/hook/MCP files exist and parse; nothing size/type-related beyond that is documented (`plugins.md`).

---

## 3. `${CLAUDE_PLUGIN_ROOT}` substitution and running a shipped binary from a hook

Source: `plugins-reference.md` (https://code.claude.com/docs/en/plugins-reference.md), `skills.md` (https://code.claude.com/docs/en/skills.md).

Substitution table (`plugins-reference.md`):
> "| Component | Fields where substitution works | |Skill and agent content | Anywhere the placeholder appears | |Hook and monitor commands | Anywhere the placeholder appears | |MCP stdio servers | `command`, `args`, `env` | |MCP http/sse/ws servers | `url`, `headers`, `headersHelper` | |LSP servers | `command`, `args`, `env`, `workspaceFolder` |"

Skills.md confirms substitution is skill-scoped for `${CLAUDE_PLUGIN_ROOT}`:
> "`${CLAUDE_PLUGIN_ROOT}` | The plugin's installation directory. Substituted only in plugin skills. Use this to reference scripts or files bundled anywhere in the plugin, including resources shared between the plugin's skills."
> "Claude Code substitutes `${CLAUDE_SKILL_DIR}` and `${CLAUDE_PROJECT_DIR}` in two places: the skill's markdown content, and Bash rules in the `allowed-tools` frontmatter. In a plugin skill, Claude Code substitutes `${CLAUDE_PLUGIN_ROOT}` and `${CLAUDE_PLUGIN_DATA}` in the same two places."

**Can a hook command run a plugin-shipped binary?** Yes, explicit example in `plugins-reference.md`:
> "**Hook command referencing a shipped binary:** Yes, hook commands can reference `${CLAUDE_PLUGIN_ROOT}/bin/mytool`. Example: `{"hooks": {"PostToolUse": [{"matcher": "Write|Edit", "hooks": [{"type": "command", "command": "\"${CLAUDE_PLUGIN_ROOT}\"/bin/format-tool"}]}]}}` … The plugin's `bin/` directory contents are added to the Bash tool's PATH, making them invokable as bare commands. The explicit path above also works."

Same pattern is documented for an MCP server `command` (`plugins-reference.md` and `mcp.md`, https://code.claude.com/docs/en/mcp.md):
> "`{"mcpServers": {"plugin-database": {"command": "${CLAUDE_PLUGIN_ROOT}/servers/db-server", "args": ["--config", "${CLAUDE_PLUGIN_ROOT}/config.json"], "env": {"DB_PATH": "${CLAUDE_PLUGIN_DATA}"}}}}`"

`${CLAUDE_PLUGIN_DATA}` is a third variable, "`~/.claude/plugins/data/{id}/` - persistent across updates", documented use case "Dependencies, generated code, caches" — i.e. the documented place to cache something a bootstrap step produced/downloaded so it survives a plugin version bump.

---

## 4. Hooks shipped by plugins

Source: `hooks-guide.md` (https://code.claude.com/docs/en/hooks-guide.md).

Hook-location/merge table:
> "| Location | Scope | Shareable | |`~/.claude/settings.json` | All your projects | No, local to your machine | |`.claude/settings.json` | Single project | Yes, can be committed to the repo | |`.claude/settings.local.json` | Single project | No, gitignored… | |Managed policy settings | Organization-wide | Yes, admin-controlled | |Plugin `hooks/hooks.json` | When plugin is enabled | Yes, bundled with the plugin | |Skill frontmatter | The rest of the session once the skill is invoked | Yes, defined in the skill file | |Subagent frontmatter | While that subagent is running | Yes, defined in the subagent file |"

Merge behavior across sources (same page):
> "When multiple hooks match the same event, every hook's command runs to completion before Claude Code merges the results. One hook returning `deny` doesn't stop sibling hooks from executing… After all matching hooks finish, Claude Code combines their outputs. For `PreToolUse` permission decisions, the most restrictive answer applies, in the order `deny`, `defer`, `ask`, `allow`. Text from `additionalContext` is kept from every hook and passed to Claude together."

So a plugin's `hooks/hooks.json` entries run **alongside** (not instead of) the user's/project's settings.json hooks for the same event; outputs are merged rather than one source overriding another.

**Event list includes `SessionStart`** ("When a session begins or resumes") with documented `source` values `startup`, `resume`, `clear`, `compact`, `fork`.

**Can a plugin `SessionStart` hook inject text into context?** Yes — documented generically for `SessionStart` (this is a hook-system capability, and `hooks-guide.md` states plugin hooks use the identical `hooks/hooks.json` schema as settings.json hooks, so the same output channels apply):
> "For `UserPromptSubmit`, `UserPromptExpansion`, `SessionStart`, and `PostModelSwitch` hooks, Claude Code adds stdout it treats as plain text to Claude's context." (exit-code-0 behavior)
> Structured form: "For `UserPromptSubmit` hooks, use `hookSpecificOutput.additionalContext` instead to inject text into Claude's context. Nest `additionalContext` inside `hookSpecificOutput`…" — the merge section confirms `additionalContext` text is kept and passed to Claude "from every hook" that supplies it, not just `UserPromptSubmit`.
- Worked example from `hooks-guide.md` (a plain settings.json hook, but same `hooks.json` schema a plugin uses): a `SessionStart` hook with `matcher: "compact"` running `echo 'Reminder: …'`, captioned "Claude Code adds plain text your command writes to stdout to Claude's context."

---

## 5. Skills: scripts/, "read in place", plugin vs project skills

Source: `skills.md` (https://code.claude.com/docs/en/skills.md).

**Skills can ship a `scripts/` directory the model runs.** Worked example: a skill at `~/.claude/skills/codebase-visualizer/SKILL.md` instructing Claude to run `python3 ${CLAUDE_SKILL_DIR}/scripts/visualize.py .`, with the script saved to `~/.claude/skills/codebase-visualizer/scripts/visualize.py`. The doc frames this as a general pattern: "This pattern works for any visual output… The bundled script does the work while Claude handles orchestration."

**Where skills live / "in place" vs copied:**
> "| Location | Path | Applies to | |Personal | `~/.claude/skills/<skill-name>/SKILL.md` | All your projects | |Project | `.claude/skills/<skill-name>/SKILL.md` | This project only | |Plugin | `<plugin>/skills/<skill-name>/SKILL.md` | Where plugin is enabled |"

Project/personal skills are watched live on disk, not copied anywhere:
> "**Live change detection** … Claude Code watches skill directories for file changes. When you add, edit, or remove a skill under `~/.claude/skills/`, the project `.claude/skills/`, or a `.claude/skills/` inside an `--add-dir` directory, Claude Code picks up the change within the current session, without a restart."

For a **project skill folder that is also a skills-directory plugin** (has its own `.claude-plugin/plugin.json`), only the `SKILL.md` text is live-reloaded:
> "Live change detection covers `SKILL.md` text only. For a skill folder that is also a plugin, changes to `hooks/`, `.mcp.json`, `agents/`, and `output-styles/` need `/reload-plugins` to take effect."

**Skills can come from plugins** — explicitly, `<plugin>/skills/<skill-name>/SKILL.md`, namespaced `/plugin-name:skill-name` "so they can't conflict with other levels" (skills.md conflict-resolution section).

**Difference in what a plugin skill may contain vs a project skill:** the substantive difference documented is *environment-variable scope*, not permitted file types: `${CLAUDE_PLUGIN_ROOT}` and `${CLAUDE_PLUGIN_DATA}` are "Substituted only in plugin skills" — a project/personal skill has no equivalent stable root variable other than `${CLAUDE_SKILL_DIR}` (which does work for all three: personal, project, plugin). No documented restriction on what file types a plugin skill's directory may contain vs a personal/project skill's directory — both are described identically as "a folder containing a SKILL.md file" plus arbitrary supporting files (docs, references, scripts, "or any other files your skill needs" — plugins-reference directory-structure example shows `code-reviewer/{SKILL.md, reference.md, scripts/}`).

**Shell execution can be globally disabled** regardless of source: `"disableSkillShellExecution": true` in settings replaces every skill/command's shell commands (user, project, plugin, or additional-directory sourced) with `[shell command execution disabled by policy]` — "Bundled and managed skills are not affected." This is a deployment-time kill switch an org could use against a bootstrapping skill/plugin.

---

## 6. Can a plugin ship `.claude/rules/*.md`-equivalent content, CLAUDE.md content, or git hooks?

**NOT DOCUMENTED as a plugin capability — expect no, confirmed by omission.**

The full `plugin.json` manifest schema (`plugins-reference.md`) lists exactly these component fields: `skills`, `commands`, `agents`, `hooks`, `mcpServers`, `outputStyles`, `lspServers`, `experimental.{themes,monitors}`, `userConfig`, `channels`, `dependencies`, `defaultEnabled`, plus identity/metadata fields (`name`, `displayName`, `version`, `description`, `author`, `homepage`, `repository`, `license`, `keywords`, `metadata`). Neither the schema nor the plugin directory-structure table (`.claude-plugin/`, `skills/`, `commands/`, `agents/`, `workflows/`, `output-styles/`, `themes/`, `monitors/`, `hooks/`, `bin/`, `.mcp.json`, `.lsp.json`, `scripts/`, `settings.json`, `LICENSE`, `CHANGELOG.md`) includes a `rules/` directory or a `CLAUDE.md` field. There is no documented way for a plugin to inject always-on CLAUDE.md/rules text as a first-class component.

Separately, `hooks-guide.md`'s event table documents `InstructionsLoaded`: "When a CLAUDE.md or `.claude/rules/*.md` file is loaded into context. Fires at session start and when files are lazily loaded during a session" — this confirms CLAUDE.md/rules are a distinct, hook-*observable* concept from plugin components; a plugin can react to their loading via a hook, but nothing documents a plugin shipping/injecting such content directly as a manifest component. (A plugin's `SessionStart` hook injecting `additionalContext`, §4 above, is the closest documented substitute — functionally similar but mechanically a hook payload, not a rules file.)

**Git hooks (pre-commit etc.):** NOT DOCUMENTED anywhere in `plugins.md`, `plugins-reference.md`, or `plugin-marketplaces.md`. No component type, manifest field, or install step for installing OS/git-level hooks (e.g. `.git/hooks/pre-commit`) is mentioned. Plugin "hooks" refer exclusively to Claude Code's own lifecycle-event hooks (`hooks/hooks.json`), an unrelated mechanism with the same word.

---

## 7. Bootstrapping alternatives the docs actually enable

**(a) SessionStart hook that checks/installs a tool.** Fully supported by the general hook mechanism: a plugin's `hooks/hooks.json` can register a `SessionStart` handler whose `command` is any shell command, including one shipped in the plugin's own `bin/`/`scripts/` (`${CLAUDE_PLUGIN_ROOT}/scripts/bootstrap.sh`). The docs show the `SessionStart` event firing on `startup`/`resume`/`clear`/`compact`/`fork`, and that exit-0 stdout for `SessionStart` is added to Claude's context (hooks-guide.md, §4 above). Nothing in the docs specifically illustrates a `command -v mytool && go install …` example, but every mechanical piece (event, plugin-scoped path variable, PATH injection via `bin/`) is documented, so this is a **directly composable** documented pattern — not itself a single quoted recipe.

**(b) Plugin MCP server whose `command` is a shipped binary.** Directly documented, `mcp.md` (https://code.claude.com/docs/en/mcp.md):
> "**Path placeholders**: `${CLAUDE_PLUGIN_ROOT}` resolves to the plugin's installation directory… Substitution applies to: `stdio` servers: `command`, `args`, `env`" with the worked example `"command": "${CLAUDE_PLUGIN_ROOT}/servers/db-server"`. Tool names from such a server are exposed as `mcp__plugin_<plugin-name>_<server-name>__<tool-name>`, and the server itself registers as `plugin:<plugin-name>:<server-name>`.

**(c) `command`-source plugin (the closest documented "build/fetch at install time" primitive).** From `plugin-marketplaces.md` (§2 above): the marketplace entry's `source` can be `{"source": "command", "command": "my-tool claude-plugin-path"}`; Claude Code "runs the command when installing and re-runs it once per session in the background," the command must print an absolute directory path and exit 0, and that directory becomes the plugin (copy or link mode). This is the one place the docs describe an arbitrary program running as part of resolving/updating a plugin — a `command` source's script is a documented way to, e.g., `go build`/`go install`/download a release binary and hand back the directory containing it, run fresh on every session.

**(d) Platform-specific binaries (darwin/linux/arm64/amd64).** **NOT DOCUMENTED.** No page in the plugin/marketplace/skills/hooks/MCP docs mentions OS or CPU-architecture detection, multi-platform binary selection, or any built-in mechanism for shipping different binaries per platform. The closest documented lever is again the `command` source (7c): since it runs an arbitrary local command to produce the plugin directory, an author could have that command itself perform platform detection and hand back (or generate) the right binary — but this is an inference from a general-purpose primitive, not something the docs describe as a platform-binary feature.

---

## 8. Local/dev marketplaces and testing without publishing

Source: `plugin-marketplaces.md`, `plugins.md`.

Creating a marketplace from a local directory — full worked example (`plugin-marketplaces.md`):
> "mkdir -p my-marketplace/.claude-plugin … cat > my-marketplace/.claude-plugin/marketplace.json << 'EOF' {"name": "my-marketplace", "owner": {...}, "plugins": [{"name": "my-plugin", "source": "./plugins/my-plugin", "description": "My plugin"}]} EOF … claude plugin marketplace add ./my-marketplace … claude plugin install my-plugin@my-marketplace"

Interactive equivalent: `/plugin marketplace add ./my-marketplace` then `/plugin install my-plugin@my-marketplace` ("The install command opens a details view where you select an installation scope (user, project, or local).")

Testing without publishing, `plugins.md`:
> "Use the `--plugin-dir` flag to test plugins during development. This loads your plugin directly without requiring installation. `claude --plugin-dir ./my-plugin` … The flag also accepts a `.zip` archive of the plugin directory… When a `--plugin-dir` plugin has the same name as an installed marketplace plugin, the local copy takes precedence for that session… As you make changes to your plugin, run `/reload-plugins` to pick up the updates without restarting."
> Multiple plugins: `claude --plugin-dir ./plugin-one --plugin-dir ./plugin-two`.
> Remote zip testing: `--plugin-url` fetches a hosted `.zip` at startup, session-only.

Also documented: `claude plugin init my-tool` scaffolds a skills-directory plugin at `~/.claude/skills/my-tool/` that auto-loads next session as `my-tool@skills-dir` with "no marketplace or install step" (plugins.md).

`claude plugin validate .` / `/plugin validate .` (plugin-marketplaces.md): checks `plugin.json` schema, that skill/command/agent/hook/MCP files exist and parse, frontmatter YAML validity, marketplace-level duplicate names and path-traversal; prints `✔ Validation passed` (or "with warnings"; `--strict` promotes warnings to errors). This is the same check the community-marketplace review pipeline runs on submission.

---

## 9. `claude plugin eval` / `/skill-doctor` for validating a CLI-wrapping plugin

**Not sourced from a public docs page** — no such page exists yet; this section is from the embedded offline reference in my system prompt, not code.claude.com, and is flagged accordingly.

- `claude plugin eval` is Claude Code's plugin **behavior**-testing harness (distinct from `claude plugin validate`, which only checks structure): it runs eval cases — a prompt plus graders — in an isolated `claude -p` session with only the plugin under test loaded, several times, and scores the result; it can also run a no-plugin baseline arm for delta comparison.
- Relevant to a plugin that bootstraps a Go binary: an eval case's `tool_used` grader can assert the plugin actually invoked the shipped binary (e.g. via a `Bash` call matching the binary path, or a `mcp__plugin_<name>_<server>__<tool>` call if it's wrapped as an MCP server), and a `file_exists`/`regex`-over-`last_message` grader can assert the CLI's expected output/artifact appeared. Cases needing `Bash` require `--allow-tools Bash`.
- **Availability in this session: NOT enabled.** `claude plugin eval` is early access, enabled per organization; in this session it exists but prints "currently in early access" rather than running. `/skill-doctor` (an in-session skill-usage/context-cost report, separate from both `validate` and `eval`) is likewise not available here.
- Neither tool is a substitute for `claude plugin validate` (structural check) — `eval` tests behavior, `validate` tests structure.

---

## Bottom line

A Claude Code plugin **can** carry a compiled Go binary (`bin/mytool`, `scripts/…`, or an MCP-server binary under any name) as an ordinary file in its directory — this is explicitly documented, with `bin/` a first-class component whose stated purpose is exactly this, executable bits preserved through the git/local-path copy-to-cache path, and `${CLAUDE_PLUGIN_ROOT}` documented as the way hooks, MCP `command`, and skill content reference it. A skill (project, personal, or plugin-provided) can equally ship and invoke a `scripts/` file. What is **not** documented is any install-time hook that runs arbitrary setup logic on `claude plugin install` for ordinary git/local-path/npm/archive sources ("No install-time hooks run. The plugin is inert until you reload." — plugin-marketplaces.md) — the one documented exception is a `command`-source plugin, whose resolution command runs at install and once per session and is the closest thing to a scripted bootstrap step the docs describe. Platform-specific binary selection, plugin-shipped git hooks, and plugin-shipped CLAUDE.md/rules content are all NOT DOCUMENTED as plugin capabilities.
