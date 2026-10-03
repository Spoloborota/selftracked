# Plugin live verifications (task #257)

Date: 2026-10-03. Claude Code 2.1.288, `strk 0.0.0-dev` built from this
repository at commit bf4203f (`make build`), plugin version 0.1.0. Every
row below was run from a scratch tree under `$TMPDIR` (never inside this
repository), headless (`claude -p`) where a model was needed, or by running
the plugin's scripts directly where the script is the hook. Observed output
is quoted; nothing is inferred from documentation. Rows the owner's
interactive session must still run are listed at the end.

## Method

- Scratch trackers: `strk init` in a fresh `git init` directory; the "big"
  tracker holds 60 active epics; the "gate" tracker has a fake `strk` first
  on `PATH` that answers `--version` with `strk 9.9.9`.
- The plugin was loaded three ways: `--plugin-dir` on the working tree's
  `plugin/`; `--plugin-dir` on a scratch copy whose manifest sets
  `defaultEnabled: true`; and the real route — the repository registered
  as a local-path marketplace (`claude plugin marketplace add <repo>`),
  then `claude plugin install selftracked@selftracked --scope project` in
  the scratch repository.
- Delivery probe: a marker string in an active epic's goal (which `prime`
  prints) and a headless session with every tool disallowed, asked whether
  the marker and the rule's first line are in its context.

## Rows

| # | Row (#257's list) | Method | Observed | Verdict |
|---|---|---|---|---|
| 1 | The hook's text reaches the model | marker in an active epic's goal; headless, tools disallowed | `YES` + the goal line quoted verbatim; the rule's first line `YES` — through `--plugin-dir` (enabled copy) and through the project-scope install alike | PASS |
| 2 | `prime`'s plain text never starts with `{` | TC-SCAF-59..63 (fixtures in `internal/cli/testdata/sessionstart*.txtar`) | covered by the gate battery; not repeated live | PASS (by fixture) |
| 3 | `${CLAUDE_PLUGIN_DATA}` in a skill-driven Bash call | — | moot: the shim resolves `strk` on `PATH` only and has no data-directory fallback (amendment `the-tracker-arrives-as-a-plugin`, corrected under #408) | n/a |
| 4 | Exec bit after a real install | `ls -l ~/.claude/plugins/cache/selftracked/selftracked/0.1.0/scripts/` after the local-marketplace install | `-rwxr-xr-x session-start.sh` (the hooks run it through `sh` anyway) | PASS |
| 5 | The shim's recursion guard | the shim symlinked as `strk` into the only `PATH` directory, then `sh strk-shim --version` | one stderr line naming `/selftracked:init-tracker` and stage 3, `exit=0`, no loop | PASS |
| 6 | Hook timeout (20 s) | `strk prime` on this repository's tracker; `strk load` on a fresh `--no-local` clone of it | `prime` 0.02 s; `load` 3.37 s | PASS |
| 7 | Subdirectory and worktree | `session-start.sh` run from `sub/deeper/`; `git worktree add` then the script in the worktree | subdirectory: the one line `strk: this directory is inside a tracked repository whose root is ../..; strk runs only from the root — start the session there.`, exit 0; worktree (dump present, no database): the notice, the hooks warning, the rule, then the state — `load` ran and `db.sqlite` exists afterwards | PASS |
| 8 | Hooks-active guard, chained incumbent | TC-SCAF-55 (`internal/cli/testdata/sessionstart-guard.txtar`) | covered by fixture | PASS (by fixture) |
| 9 | `marketplace add` on the repository as it stands | `claude plugin marketplace add <repo path> --json` | `{"outcome":"ok","marketplace":"selftracked"}`; `claude plugin validate --strict` is the gate's step | PASS (local path; the GitHub `#stable --sparse` form needs a pushed repository — owner) |
| 11 | Duplicate SessionStart output | scratch repository whose `.claude/settings.json` carries a `strk prime` SessionStart member, the plugin's script run directly | the gate's notice line only (89 bytes); no rule, no state: the plugin defers | PASS |
| 12 | Session in a subdirectory | row 7 | one root-naming line | PASS |
| 13 | Worktree | row 7 | `load` then `prime`; two worktrees are two databases by construction (the database is gitignored) | PASS |
| 14 | Nested tracker | — | not run: §6.1 operates on the working directory's tracker or none, and the session script's walk-up stops at the first ancestor holding one | not observed |
| 15 | Hook `PATH` and the plugin's `bin/` | — | moot: the plugin has no `bin/`; the session script reaches `strk` through the shim by path, and the shim resolves `strk` on the session's `PATH` (row 5 and the binary-absent branch cover both outcomes) | n/a |
| 16 | Timeout behaviour | row 6 | far inside 20 s on the largest tracker available; what the model sees on a timeout was not provoked | PASS (bound); timeout path not observed |
| 17 | The 10,000-character cap | the big tracker (`prime` = 16,105 bytes) with the script run directly | the rule's lines, then `strk: the state digest exceeds the hook output cap; run strk prime to read it in full.` and `prime`'s first line (`… active epics: 60`); the activation warning precedes the rule, so it survives any preview | PASS (cap avoided by design; the harness's own over-cap rendering not observed) |
| 22 | The loop skill in an untracked repository | skill text (`plugin/skills/selftracked/SKILL.md`, step 0 hands over to `/selftracked:init-tracker`) | not run live | by text |
| 21 | Always-on token cost | `claude plugin details selftracked@selftracked` | `Always-on: ~185 tok` (init-tracker ~110, selftracked ~80); hooks "harness-only — no model context cost" | PASS |
| 23 | Adoption skill twice on a copy | — | needs an interactive session (the skill asks); owner | OPEN (owner) |
| — | Per-project enablement | headless in an untracked repository and in a tracked one where the plugin is not enabled | rule in context: `NO` in both; `YES` only in the repository that enabled it | PASS |
| — | Surfaced names | headless, scratch repository (plugin only), then this repository with `--plugin-dir` beside its project skill | plugin skills surface as `selftracked:init-tracker` and `selftracked:selftracked`; **no bare `selftracked` alias exists** — in the scratch repository the model reports a bare `/selftracked` runs nothing; in this repository the project skill `.claude/skills/selftracked` is what a bare `/selftracked` runs | PASS, with a text correction (below) |
| gate | PreToolUse refusal under the wide gate, what the model sees and does | `strk 9.9.9` first on `PATH`; the dispatcher fed `{"tool_input":{"command":"strk prime"}}`; then a headless agent with Bash allowed asked to run `strk prime` | dispatcher: the refusal text on stderr, `exit=2`; the agent quoted the refusal verbatim, named it "the plugin's version gate, not a user denial", ran nothing else and handed the choice (install 0.1.0 or update the plugin) back | PASS |
| 34 | `permissions.deny` under bypass mode | removed from the list on 2026-10-02 (deny rules hold in every mode, documented) | — | n/a |

## Findings

**F1 — `claude plugin install --scope project` leaves the plugin disabled.**
With `defaultEnabled: false` in the manifest, the install writes
`"enabledPlugins": {"selftracked@selftracked": false}` into
`.claude/settings.json` and prints `This plugin is disabled by default —
enable it with: claude plugin enable selftracked@selftracked`; a headless
run in that repository then logs `Read hooks.json for plugin selftracked
(enabled=false; will NOT register, plugin is disabled)`. The same manifest
makes a `--plugin-dir` load count the plugin among the disabled ones
(`Found 10 plugins (7 enabled, 3 disabled)`, no `Loading hooks from plugin:
selftracked`, no skills loaded from it; with `defaultEnabled: true` on a
scratch copy the counts read `8 enabled, 2 disabled` and the hook and both
skills load): no hook, no skill either way. Enabling is a
second command, `claude plugin enable selftracked@selftracked --scope
project`, after which the setting reads `true` and the hooks and skills
load. Every text that states the install sequence as one command (spec §9
stage 1 and the §11 preamble, the plugin README, the repository README, the
adoption skill's stage 1) is corrected by the applying commit; the team-enable
fragment already writes `true`, so a teammate who trusts the folder needs no
enable step.

**F2 — there is no bare `/selftracked`.** The plugin's skills are
`/selftracked:init-tracker` and `/selftracked:selftracked`; a bare
`/selftracked` runs nothing in a repository that has no project skill of
that name, and runs the project's own skill where one exists (this
repository until #385 removes it). No tracked text claims a bare
`/selftracked`; the claim lived only in task #257's note.

## Rows for the owner's session

- Item 23: run `/selftracked:init-tracker` twice on a copy; the second run
  must be detect → verify with no writes.
- The GitHub marketplace form (`#stable --sparse .claude-plugin plugin`)
  after the first push; the install on a second machine.
- The interactive rendering of a capped hook output (over 10,000
  characters) — the script avoids the cap, so only a deliberately oversized
  hook shows it.

## What this changes

The cutover of this repository (#385) can proceed: delivery, enablement,
the gate and the deferral hold; the project skill's removal is what makes
`/selftracked:selftracked` the only `selftracked` skill here (F2). The
scratch marketplace registration and the scratch install were removed after
the run (`claude plugin uninstall … --scope project` in the scratch,
`claude plugin marketplace remove selftracked`); the cache directory
`~/.claude/plugins/cache/selftracked/` outlives the removal. Rows 4, 6 and
11 quote one run's numbers and are not re-derivable from the repository.
