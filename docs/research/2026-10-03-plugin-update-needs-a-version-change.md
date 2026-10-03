# A plugin update copies nothing while the version stands still

**Question.** After critic round #386 changed files under `plugin/`, the
copy Claude Code runs for this repository was still the one installed
before the round. Does `claude plugin update selftracked@selftracked`
bring it up to date? Probed on 2026-10-03 for task #442, from inside a
running session, with Claude Code 2.1.288.

**Answer.** No. The update compares versions, not content: while
`plugin/.claude-plugin/plugin.json` says the same version, the command
reports "already at the latest version" and copies nothing. A changed
version makes it copy. For an adopter this is the intended path, since a
release bumps the version and the plugin gate refuses a change under
`plugin/` without a bump once a tag exists (`scripts/check-plugin.sh`,
item 5 of its header). For a repository that develops the plugin between
releases it means the installed copy does not follow the working tree
by that command alone.

## Probes

| # | Setup | Command | Result |
|---|---|---|---|
| 1 | this repository, project scope, installed copy eight files behind `plugin/` | `claude plugin update selftracked@selftracked --scope project --json` | exit 0, `"updateOutcome":"up_to_date"`, message "selftracked is already at the latest version (0.1.0)."; the copy still eight files behind |
| 2 | as 1, after `claude plugin marketplace update selftracked` | the same update | the same result |
| 3 | a throwaway directory marketplace with one plugin at 0.1.0, installed at project scope in a throwaway repository; one file changed, version unchanged | marketplace update, then plugin update | `up_to_date`; the installed file unchanged |
| 4 | as 3, version changed to `0.1.0-dev.abc1234` | marketplace update, then plugin update | `"updateOutcome":"updated"`, "updated from 0.1.0 to 0.1.0-dev.abc1234 … Restart to apply changes."; a new directory named by the new version holds the changed file, the old version's directory stays beside it |
| 5 | as 4, one more content change, version unchanged | uninstall, then install, at project scope | the directory of that version holds the new content; the install writes the project's `enabledPlugins` entry (the file was not read between the two commands) |

Every command ran without a prompt from inside a session (a
relative-path source; a marketplace that declares a command asks for
its acceptance, per the command's own help).

## What follows

- The sentence in `docs/research/2026-10-03-386-critic-round-outcome.md`
  that names `claude plugin update selftracked@selftracked` as the step
  after the round is wrong for this repository while the version is
  0.1.0: probe 1 is that step, and it changed nothing.
- The version in the plugin's manifest is also the binary pin the
  version gate reads (`plugin/scripts/version-gate.sh:18`), and the
  plugin gate holds it release-shaped (`scripts/check-plugin.sh:79`), so
  a development stamp cannot live in the tracked manifest.
- An updated plugin reaches a running session only after a restart; the
  update's own message says so, and
  `docs/research/2026-10-02-plugin-lifecycle-pitfalls.md` quotes the
  harness's reference on the same point.

## Not verified

- Whether a session started after probe 4 loads the new directory: the
  probes read the files on disk, no session was started against them.
- Other Claude Code versions, and a GitHub-sourced marketplace.
- When the harness removes the old version's directory.
