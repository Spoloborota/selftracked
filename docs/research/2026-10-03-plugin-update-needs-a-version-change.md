# Which plugin copy a session runs, and what a plugin update copies

**Revised the same day.** The first version of this document asked why
"the copy Claude Code runs" lagged behind `plugin/` and assumed that
copy was the one in the plugin cache. Probe 6 refuted the assumption;
the document is rewritten around what was observed. Probes of
2026-10-03 for task #442, from inside a running session, with Claude
Code 2.1.288.

**Question.** After critic round #386 changed files under `plugin/`:
which copy of the plugin do this repository's sessions run, and does
`claude plugin update selftracked@selftracked` change it?

**Answer.**

1. For a marketplace added from a local directory, a plugin whose
   source is a relative path is read in place from that directory
   (probes 6 and 7). The copy in the plugin cache, which
   `claude plugin list` reports as `installPath`, was not read. With
   the marketplace registered from the repository root, the sessions
   read `plugin/` of the working tree.
2. `claude plugin update` compares versions, not content: at an
   unchanged version it reports "already at the latest version" and
   copies nothing into the cache; a changed version makes it copy
   (probes 1 to 5). In the setup of point 1 that cache copy is not what
   loads, so the command changes nothing a session sees.

## Probes of the update command (they concern the cache copy only)

| # | Setup | Command | Result |
|---|---|---|---|
| 1 | this repository, project scope; the cache copy differs from `plugin/` in eight files | `claude plugin update selftracked@selftracked --scope project --json` | exit 0, `"updateOutcome":"up_to_date"`, message "selftracked is already at the latest version (0.1.0)."; the cache copy unchanged |
| 2 | as 1, after `claude plugin marketplace update selftracked` | the same update | the same result |
| 3 | a throwaway directory marketplace with one plugin at 0.1.0, installed at project scope in a throwaway repository; one file changed, version unchanged | marketplace update, then plugin update | `up_to_date`; the cached file unchanged |
| 4 | as 3, version changed to `0.1.0-dev.abc1234` | marketplace update, then plugin update | `"updateOutcome":"updated"`, "updated from 0.1.0 to 0.1.0-dev.abc1234 … Restart to apply changes."; a new cache directory named by the new version holds the changed file, the old version's directory stays beside it |
| 5 | as 4, one more content change, version unchanged | uninstall, then install, at project scope | the cache directory of that version holds the new content; the install writes the project's `enabledPlugins` entry (the file was not read between the two commands) |

Every command ran without a prompt from inside a session (a
relative-path source; a marketplace that declares a command asks for
its acceptance, per the command's own help).

## Probes of what a session reads

| # | Setup | Command | Result |
|---|---|---|---|
| 6 | this repository, its marketplace registered from the repository root | `claude -p "Reply with the single word ok." --debug-file <log>` | the log reads `hooks.json` and `skills` of plugin `selftracked` from `plugin/` of the working tree; the cache directory is named only by the cache sweep |
| 7 | `claude plugin marketplace add <dir>` with a second directory holding the same marketplace name (a copy of `.claude-plugin/` and `plugin/`) | then the command of probe 6 | the add reports that the name "now points at" the new directory and that installed plugins update from it; the repository's tracked settings file shows no difference from its committed state; the log reads `hooks.json` and `skills` from the new directory and names the working tree's `plugin/` 0 times |

## What follows

- While the marketplace was registered from the repository root, the
  sessions read `plugin/` in place. The fixes of round #386 were
  therefore not "behind" in any copy a session used. That a session
  also sees an edit not yet committed follows from reading the
  directory in place; no probe changed a file to observe it.
- The item of `docs/research/2026-10-03-386-critic-round-outcome.md`
  about the installed copy was wrong on both counts (where the hooks
  came from, and the update as the next step); it is corrected there.
- The version in the plugin's manifest is also the binary pin the
  version gate reads (`plugin/scripts/version-gate.sh:18`), and the
  plugin gate holds it release-shaped (`scripts/check-plugin.sh:79`),
  so a development stamp cannot live in the tracked manifest.
- Between releases the plugin gate does not ask for a version bump
  (`scripts/check-plugin.sh`, item 5 of its header: the rule applies
  when a previous tag exists).

## Not verified

- The rule of answer 1 rests on one debug log per probe; the harness's
  reference was not re-read for it, and other Claude Code versions were
  not tried.
- A marketplace added from a repository URL: not probed. Whether an
  adopter's copy behaves as probes 3 and 4 show for a directory
  marketplace is an expectation, not an observation.
- Whether a session started after probe 4 loads the new cache
  directory: the probes read the files on disk.
- That an uncommitted edit under `plugin/` reached a session in the
  setup of probe 6: inferred, not observed.
- When the harness removes an old version's cache directory.
