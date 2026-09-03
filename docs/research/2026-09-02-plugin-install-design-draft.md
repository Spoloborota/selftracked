# Design draft: selftracked as a marketplace plugin (replacing `init` as the user-facing installer)

Date: 2026-09-02 (written), filed 2026-09-03. Status: DRAFT input to story S2 of epic plugin-distribution, not yet ratified. Sources: 2026-09-01-plugin-distribution-feasibility.md, the Claude Code plugin documentation as fetched on 2026-09-02, task #234 (owner ruling 2026-08-31).

## Thesis

The plugin carries everything that is identical for every adopter (binary, working-loop skill, SessionStart hook, reference docs — confirmed byte-identical between the scaffold templates and this repository's own copies). The repository receives only per-repository state (`.selftracked/` with db, dump, hooks, STATE.md) plus two small settings edits. `init` stops being the user-facing installer; it survives as the internal stage-1 scaffolder (writes `.selftracked/` only, per #234) that the plugin's `/selftracked:init` skill runs.

## Plugin layout (single-repo marketplace at the selftracked repo root)

```
selftracked/                          (this repo)
├── .claude-plugin/marketplace.json   → plugins[0].source = "./plugin"
└── plugin/
    ├── .claude-plugin/plugin.json    name=selftracked, version=X.Y.Z (bump per binary change)
    ├── bin/
    │   ├── selftracked               shim: uname → exec bin/selftracked-<os>-<arch>; chmod +x guard
    │   ├── selftracked-darwin-arm64
    │   ├── selftracked-darwin-amd64
    │   ├── selftracked-linux-arm64
    │   └── selftracked-linux-amd64
    ├── hooks/hooks.json              SessionStart (startup|resume|clear|compact)
    ├── skills/
    │   ├── selftracked/SKILL.md      today's working-loop skill (5.7 KB, generic) + references/PROMPT.md
    │   └── init/SKILL.md             /selftracked:init — first-use adoption (3 stages of #234)
    └── docs/                         README, adoption notes
```

## SessionStart hook (plain text, fixes the #233 shape problem)

```
if [ -d .selftracked ]; then
  printf '%s\n' "<short rule: verbs only; two verbs write; never answer PO questions>"
  selftracked prime 2>/dev/null || selftracked load >/dev/null 2>&1 && selftracked prime
else
  echo "selftracked plugin is installed but this repository is not tracked; run /selftracked:init to adopt it."
fi
```
Text output, never JSON (E02 proved JSON is swallowed). Silent-ish in untracked repos because a user-scope plugin fires in every repo.

## Adoption on the example adopter (a plugin-development repository with its own hand-maintained roadmap)

1. `/plugin marketplace add Spoloborota/selftracked` → `~/.claude/plugins/known_marketplaces.json`
2. `/plugin install selftracked@selftracked --scope project` → binary in `~/.claude/plugins/cache/...`, `.claude/settings.json` gains `enabledPlugins` (+ `extraKnownMarketplaces`) — teammates get told to run the install command after trusting the folder (no auto-install, Q1).
3. First session: hook prints the "not tracked" line; skill descriptions are in context.
4. `/selftracked:init` (agent-driven, ordinary permission prompts):
   - stage 1: `selftracked init` → `.selftracked/{db.sqlite,dump.sql,hooks/,STATE.md...}` only (per #234; today it also drops PROMPT.md/AGENTS.md/docs/work into the root — that part goes away).
   - stage 2: layout via path dictionary (`paths set`) — keep under `.selftracked/` or adapt (the example adopter keeps its own roadmap folder; STATE.md may stay inside `.selftracked/`).
   - stage 3: integration — merge `permissions.deny Bash(sqlite3:*)` into the existing `{}` settings (plugins cannot ship permissions, Q2); add a 5-line section to the project's own CLAUDE.md pointing at the plugin skill (replaces `.claude/rules/selftracked.md` + AGENTS.md); activate git hooks: `git config core.hooksPath .selftracked/hooks` (per clone, #231).
5. Bookkeeping commit. Next session: hook delivers `prime` as text.

## What changes in the instruction surface

| channel today | after |
|---|---|
| PROMPT.md at repo root (20.7 KB generic) | plugin `skills/selftracked/references/PROMPT.md`; skill text points at `${CLAUDE_PLUGIN_ROOT}` |
| AGENTS.md at root | optional, stage-3 choice (kept only for non-Claude harnesses) |
| `.claude/skills/selftracked/SKILL.md` | plugin skill `selftracked:selftracked` |
| `.claude/rules/selftracked.md` | hook-injected short rule every session + CLAUDE.md fragment written at stage 3 |
| settings.json SessionStart hook | plugin `hooks/hooks.json`; the repo one is removed on cutover (both would run, Q6) |
| settings.json `Bash(sqlite3:*)` deny | still per-repo; stage 3 merges it |
| `.selftracked/hooks/*` + core.hooksPath | unchanged: repo-tracked scripts, per-clone activation |
| STATE.md, db, dump | unchanged, per repo |

## Forks for the owner

F1. `bin/` (bare `selftracked` on the Bash PATH; rejected on the claude.ai org-settings channel) vs `scripts/` + `${CLAUDE_PLUGIN_ROOT}` (works everywhere, bare name lost). Recommend `bin/`.
F2. Binary reachability OUTSIDE Claude Code: the tracked git hooks do `command -v selftracked` on the shell PATH; the plugin cache is not on the terminal's PATH, so a human committing from a terminal gets "gate skipped". Options: (a) accept degradation, (b) stage 3 symlinks the shim into `~/.local/bin` (machine-local, outside the plugin), (c) hooks fall back to `~/.claude/plugins/data/selftracked/bin` maintained by the SessionStart hook. Recommend (b) as an explicit stage-3 question.
F3. Is a skill needed? Yes: the skill is the only plugin-shipped, persistent, auto-discovered instruction carrier (description in context each session, body on demand); rules cannot be shipped. Prose drives everything, but the prose has to live somewhere the plugin controls.
F4. Fate of PROMPT.md as a repo file: move into the plugin (generic) — spec §9 "generated PROMPT.md" changes → amendment.
F5. Per-platform matrix: darwin/linux × arm64/amd64 (~48 MB/version) vs darwin-arm64 only for the first release.

## Dependencies on pilot-rework (must not pre-empt)
#234 (staged init — this design IS its plugin-shaped realisation), #233 (hook output shape: this design chooses plain text), #231 (hooksPath activation: stage 3), #230 (deny merge: stage 3), #232 (verify as install-success signal).
