<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Can a marketplace plugin replace `selftracked init`? — mechanics research

Salvaged verbatim from a sonnet subagent's final message (2026-09-02; its Write was refused by the harness). Main-loop note: not yet re-verified line by line. Subagent's own provenance note: several WebFetch results came back summarized rather than verbatim; claims it could not re-verify against a directly quoted string are marked `?`/NOT DOCUMENTED.

Fetched 2026-09-02 (`date -u`: Wed Sep 2 20:41:46 UTC 2026). No doc-version/date stamp is shown on the fetched pages themselves. Sources: `discover-plugins.md`, `plugins.md`, `plugins-reference.md`, `plugin-marketplaces.md`, `hooks-guide.md`, `hooks.md`, `skills.md`, `settings-reference.md` — all under `https://code.claude.com/docs/en/`.

This assumes the reader has already read `2026-09-01-plugin-distribution-feasibility.md` (its condensed public form). It answers the ten questions specific to *replacing `init`*.

## Q1. Install UX for a team: commands, `--scope`, what gets written, auto-install?

**Commands** (`discover-plugins.md`, directly quoted):
> "/plugin marketplace add anthropics/claude-code" … "/plugin install commit-commands@claude-code-plugins"

**`--scope` options** (`discover-plugins.md`, "Install plugins"):
> "Choose an installation scope: **User scope**: install for yourself across all projects. **Project scope**: install for all collaborators on this repository, which adds the plugin to `.claude/settings.json`. **Local scope**: install for yourself in this repository only, not shared with collaborators."

CLI: `claude plugin install formatter@your-org --scope project`; `claude plugin install` "installs to user scope unless you pass `--scope`."

**What's written where:** user scope → `~/.claude/settings.json` `enabledPlugins`; project scope → `.claude/settings.json` `enabledPlugins` (committed); local scope → `.claude/settings.local.json` (gitignored). `extraKnownMarketplaces` is the sibling key registering a marketplace. Full inline JSON schema for `enabledPlugins`/`extraKnownMarketplaces` was **not independently confirmed verbatim** this pass — mark that specific schema detail `?`.

**Can a committed project `.claude/settings.json` auto-install/auto-enable for every teammate?** No — quoted, `discover-plugins.md`:
> "Team admins can set up automatic marketplace installation for projects by adding marketplace configuration to `.claude/settings.json`. Once a team member trusts the repository folder, Claude Code adds these marketplaces without a further prompt. As of Claude Code v2.1.195, adding the marketplace doesn't install plugins that come from an external source, on any path that loads plugins. A plugin that only the project's `.claude/settings.json` enables, and that comes from an external source such as a GitHub repository or npm package, doesn't load until the team member installs it. Until then, Claude Code reports the plugin as not installed and shows the `claude plugin install` command to run."

**What prompt do teammates see?** Two moments: (1) folder-trust dialog gates whether project settings (marketplace registration) apply at all — registration then happens "without a further prompt"; (2) the plugin itself shows as "not installed" with the exact `claude plugin install` command surfaced for the teammate to run manually. No separate "accept this plugin?" consent dialog was found beyond the general trust warning: *"Make sure you trust a plugin before installing it. Anthropic doesn't control what MCP servers, files, or other software are included in plugins and can't verify that they work as intended."*

**So what:** there is **no committed-file mechanism that installs the plugin for a teammate** — every teammate must run one explicit install command themselves.

## Q2. Can a plugin ship rules/CLAUDE.md, and what's the component/permissions list?

**NOT DOCUMENTED** — no `rules/` directory, no CLAUDE.md manifest field, confirmed again this pass. New finding: the plugin-root `settings.json` is explicitly restricted:
> "Plugins can include a `settings.json` file at the plugin root to apply default configuration when the plugin is enabled. Currently, only the `agent` and `subagentStatusLine` keys are supported." … "Settings from `settings.json` take priority over `settings` declared in `plugin.json`. Unknown keys are silently ignored." (`plugins.md`)

So a plugin's `settings.json` **cannot** ship `permissions.deny` or any other permissions key — only `agent` and `subagentStatusLine` are honored; anything else is silently dropped.

Full documented component list: `skills`, `commands`, `agents`, `workflows`, `hooks`, `mcpServers`, `lspServers`, `outputStyles`, `experimental.themes`, `experimental.monitors`, `bin/`, `settings.json` (agent/subagentStatusLine only), plus identity fields.

**Closest documented always-on mechanism:** a `SessionStart` hook writing plain stdout or `hookSpecificOutput.additionalContext` — a per-session re-injection, not a persistent committed rules file; costs context every session and disappears when the plugin is disabled.

**So what:** today's `.claude/rules/selftracked.md` and `AGENTS.md`/`PROMPT.md` content has no direct plugin-shipped equivalent. A plugin replacing `init` must either scaffold those files into the repo on first use (Q4), or fold the same instructions into a `SessionStart` hook's `additionalContext` every session.

## Q3. Skill discovery/triggering, `disable-model-invocation`, `user-invocable`, namespacing, plugin scripts

**Auto-injected descriptions**, `skills.md`:
> "Claude Code loads a listing of skill names and descriptions into context so Claude knows what's available. The listing always contains every skill name, but if you have many skills, Claude Code shortens descriptions to fit the listing's character budget… The budget scales at 1% of the model's context window."

Visibility table:
> "(default) | Yes | Yes | Description always in context, full skill loads when invoked | `disable-model-invocation: true` | Yes | No | Description not in context, full skill loads when you invoke | `user-invocable: false` | No | Yes | Description always in context, full skill loads when invoked"

**`disable-model-invocation`:** "Set to `true` to prevent Claude from automatically loading this skill. Use for workflows you want to trigger manually with `/name`. Also prevents the skill from being preloaded into subagents... Default: `false`."

**`user-invocable`:** "Set to `false` when only Claude should invoke the skill: Claude Code hides it from the `/` menu and doesn't run it when you type `/name`... Default: `true`."

**Namespacing:** "Plugin skills use a `plugin-name:skill-name` namespace, so they can't conflict with other levels." — `my-plugin/skills/review/SKILL.md` → `/my-plugin:review`.

**Plugin scripts + `${CLAUDE_PLUGIN_ROOT}`:** "`${CLAUDE_PLUGIN_ROOT}`... Substituted only in plugin skills... In a plugin skill, Claude Code substitutes `${CLAUDE_PLUGIN_ROOT}` and `${CLAUDE_PLUGIN_DATA}` in the same two places [markdown content and `allowed-tools` Bash rules]. Using the same variable in both places lets a skill run a bundled script without a permission prompt."

**So what:** a `selftracked:init`-equivalent skill can be model-invocable by default or forced manual (`disable-model-invocation: true`) — both fully supported, no gap.

## Q4. First-use scaffolding — documented ways for a plugin to create files in the adopting repo

**(a) SessionStart hook.** Documented `source` matrix: `startup`, `resume`, `clear`, `compact`, `fork` (`hooks-guide.md` matcher table and input-fields description).

**Does SessionStart run in `-p` headless / subagents?** **NOT DOCUMENTED explicitly.** General statement found: hooks "fire the same hook events wherever it runs: sessions in the terminal, IDE extensions, the Desktop app, and Claude Code on the web" (`hooks.md`) — never states `-p`/subagent behavior for `SessionStart` specifically. `SubagentStart`/`SubagentStop` are listed as distinct events, weakly suggesting a subagent spawn isn't itself a `SessionStart` occurrence — an inference (marked `?`). [Main-loop note: E02 in this folder OBSERVED SessionStart firing in `-p` mode on 2.1.252.]

**Caveats on scaffolding side effects in SessionStart:** none quoted. Only a general trust warning exists (plugins/hooks "can execute arbitrary code on your machine with your user privileges" — `discover-plugins.md` Security section).

**(b) User-invoked skill/command**, e.g. `/selftracked:init` — fully documented, no caveats, goes through ordinary Write/Bash tool-permission prompts.

**(c) `command`-source marketplace entry** — resolves the *plugin itself*, not a mechanism for writing into the adopter's repo.

**Doc guidance on plugins writing into the user's project:** **NOT DOCUMENTED** as a distinct topic. Closest analog: the `security-guidance` plugin causes edits by instructing Claude, which then uses its own tool calls under normal permission prompts — not a hook silently writing files.

**So what:** the safest documented replacement for `init` is **(b)** — a `/selftracked:init` skill invoked once, going through the audited tool-permission flow.

## Q5. `${CLAUDE_PLUGIN_DATA}` exact semantics

- **Resolves to:** `~/.claude/plugins/data/{id}/`, `{id}` = plugin identifier with non-alphanumerics replaced by `-`.
- **Scope:** per plugin (not per version, not per project).
- **Survives updates:** yes — "persistent across updates," contrasted with `${CLAUDE_PLUGIN_ROOT}` which "changes on update."
- **Survives uninstall:** no by default (deleted when uninstalled from all scopes); `--keep-data` preserves it.
- **Path stable across version bumps:** yes — derived from plugin id, not version.
- **Created:** on first reference.

**Can `core.hooksPath` point there?** No explicit quote (no doc page discusses git hooks at all), but the documented stability property makes it the only sensible documented target. This is an **inference**, not a quoted recommendation.

## Q6. Hook merging — plugin SessionStart + repo's own settings.json SessionStart

Confirmed, `hooks-guide.md`:
> "When multiple hooks match the same event, every hook's command runs to completion before Claude Code merges the results. One hook returning `deny` doesn't stop sibling hooks from executing... After all matching hooks finish, Claude Code combines their outputs. For `PreToolUse` permission decisions, the most restrictive answer applies, in the order `deny`, `defer`, `ask`, `allow`. Text from `additionalContext` is kept from every hook and passed to Claude together."

**Both run**, no documented source-priority ordering, no dedup. **Matcher** pipe-alternation applies to `SessionStart`'s matcher values, so `"matcher": "startup|resume"` is valid.

**So what:** cutover must delete the old repo-committed `SessionStart` hook when the plugin is adopted — nothing merges/dedupes automatically.

## Q7. Hooks output shape for SessionStart — exact JSON, plain stdout, size limits

**Plain stdout injected on exit 0**, `hooks.md`:
> "For most events, Claude Code writes stdout to the debug log and doesn't show it in the transcript. The exceptions are `UserPromptSubmit`, `UserPromptExpansion`, `SessionStart`, and `PostModelSwitch`, where Claude Code adds plain-text stdout as context that Claude can see and act on."

**Structured `hookSpecificOutput.additionalContext`:**
> "Nest `additionalContext` inside `hookSpecificOutput`; if you place it at the top level of the JSON, Claude Code silently ignores it." Example: `{ "hookSpecificOutput": { "additionalContext": "Current branch: release-42. Deploy freeze until Friday." } }`

The doc's own worked `SessionStart` example (`hooks-guide.md`, matcher `"compact"`) uses **plain stdout** (`echo 'Reminder: …'`).

**Size limit on stdout/`additionalContext`:** **NOT DOCUMENTED**.

## Q8. Plugin updates — command, auto-update, pinned versions

`discover-plugins.md`, "Configure auto-updates":
> "Claude Code can automatically update marketplaces and their installed plugins in the background after startup... Claude Code checks for marketplace and plugin updates after your session starts, with a random delay of up to ten minutes... If any plugins were updated, you'll see a notification prompting you to run `/reload-plugins`, or the new versions load on your next launch." … "`claude-plugins-official` and most other official Anthropic marketplaces have auto-update enabled by default. Third-party and local development marketplaces have auto-update disabled by default."

**Manual refresh:** `/plugin marketplace update marketplace-name` (directly quoted). `/plugin update` referenced but not re-quoted verbatim — `?`.

**Version pinning**, `plugins.md`:
> "`version` | Optional. If set, users only receive updates when you bump this field, except for a `command` source... If omitted, the version comes from the next source in version management."

**Pin in project settings:** NOT DOCUMENTED (no per-project version pin field found).

## Q9. Marketplace hosting — single-repo vs separate-repo, source forms, GitHub Release assets

**Single-repo pattern** (same repo as plugin): `source` is a **relative path**:
```json
{"name": "my-plugins", "owner": {"name": "Your Name"},
 "plugins": [{"name": "quality-review-plugin", "source": "./plugins/quality-review-plugin", "description": "..."}]}
```

**Separate-repo pattern:** `source` is an object, e.g. `{"source": "github", "repo": "owner/plugin-repo"}`.

**Documented source forms:** relative path, `github` (`owner/repo`), `url` (arbitrary git host), `git-subdir` (git URL + `path`), `npm` package, `archive` (zip via direct URL, optional `sha256`), `command` (local command printing a directory path).

**GitHub Release asset instead of git?** No first-class type; achieved via `archive` pointed at the Release asset's direct download URL:
```json
{"source": {"source": "archive", "url": "https://github.com/owner/repo/releases/download/v1.0.0/plugin.zip", "sha256": "..."}}
```

## Q10. Documented limits — size, file count, binaries, `.gitignore`, symlinks

- **Size caps:** `command` source copy mode "256 MiB size limit, 20,000 entry limit"; `archive` (zip) source "256 MiB size limit"; link mode "No size limits." No cap stated for `git`/`github` sources.
- **Binary files:** no restriction found.
- **`.gitignore` respected on install:** **NOT DOCUMENTED** either way.
- **Symlinks:** within the plugin's own directory → preserved as relative symlink in cache; elsewhere in same marketplace → dereferenced; outside the marketplace → "skipped for security."

## Summary of the biggest gaps/blockers for "drop `init`, ship a plugin instead"

1. **No install-for-everyone lever** (Q1) — every teammate must still run `/plugin install` themselves at least once; a committed settings file can only pre-register the marketplace and pre-declare intent to enable.
2. **No plugin-shipped rules/CLAUDE.md** (Q2) — `.claude/rules/selftracked.md` and `AGENTS.md`/`PROMPT.md` have no first-class plugin component; the only substitute (`SessionStart` `additionalContext`) is per-session, not persistent, and vanishes when the plugin is disabled.
3. **First-use scaffolding via automatic SessionStart is unconfirmed under `-p`/headless/subagent contexts** (Q4) — the only fully-safe documented path is a user/model-invoked `/selftracked:init` skill through ordinary tool-permission prompts.
4. **`${CLAUDE_PLUGIN_DATA}` is the only path stable enough for `core.hooksPath`**, but nothing in the docs explicitly blesses that use — inferred from documented persistence semantics.
