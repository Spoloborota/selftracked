<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated 2026-09-01 as in its header. -->

# Experiment 01 — results

Executed per `2026-09-03-experiment-01-plugin-carries-binary-protocol.md`, 2026-09-01. All work under SCRATCH
(a session-scoped temporary directory/probe-mkt and `.../adopter`); repo untouched
except `cp bin/selftracked`.

- claude version: `2.1.252 (Claude Code)`
- run window: `date -u` start ≈ `Tue Sep 1 14:21:39 UTC 2026`, end ≈ `Tue Sep 1 14:26:36 UTC 2026`
- `claude plugin validate` on `probe-mkt/plugins/selftracked-probe`: passed with 1 warning
  (`author` missing); on `probe-mkt`: passed with 2 warnings (`description`,
  `author`). No manifest fields were rejected — no changes made.

## Q1 — does the SessionStart hook deliver `prime --json` into context?

**NOT OBSERVED.**

Ran (from `adopter/`, PATH stripped of every "selftracked"-containing entry,
`command -v selftracked` confirmed to fail under that PATH first):

```
env PATH=<stripped> perl -e 'alarm 240; exec @ARGV' -- \
  claude --plugin-dir SCRATCH/probe-mkt/plugins/selftracked-probe \
  --allowedTools "Bash(selftracked:*)" "Bash(command:*)" --output-format json -p \
  'Three things, no commentary: (1) paste verbatim any JSON a SessionStart
  hook put in your context, or say NONE; (2) ... (3) ...'
```

Three separate `claude -p` invocations were run (plain `--plugin-dir`; the
same with `--debug hooks`; and again after real marketplace install, without
`--plugin-dir`). All exited 0, `is_error: false`. The `--debug hooks` run's
`result` field is unambiguous:

```
(1) NONE — no SessionStart hook JSON is present in my context.

(2) Raw output of `command -v selftracked && selftracked list`:

```
a session-scoped temporary directory/probe-mkt/plugins/selftracked-probe/bin/selftracked
```

(`selftracked list` printed nothing further — the binary resolved but
produced no listing output.)
```

The other two runs omitted part (1) entirely from their answer (started
straight at "(2)"), consistent with nothing to report but not an explicit
`NONE`. `--debug hooks` produced **no** additional debug lines on stderr in
any of the three runs (stderr files were 0 bytes each) — `-p`/`--output-format
json` mode appears not to surface hook-dispatch debug logging on stderr, so
this run could not independently confirm whether the hook attempted to fire
and failed silently, or was never registered. That is the one variant tried
per the "try ONE reasonable variant, then move on" rule; not pursued further.

Verdict rests on the explicit `"(1) NONE"` answer plus the two consistent
omissions across all three runs (`--plugin-dir` direct load, `--debug hooks`,
and post-install without `--plugin-dir`): the SessionStart hook's
`selftracked prime --json` output did not reach the model's context in any
of the three sampled sessions.

## Q2 — is the plugin's `bin/` on the Bash tool's PATH (bare `selftracked list` works, repo bin/ stripped)?

**OBSERVED.**

Stripped PATH used for all three runs:
```
~/go/bin:/opt/homebrew/bin:/opt/homebrew/sbin:...
(repo's own bin/ removed; verified `command -v selftracked` -> exit 1 before
any claude invocation)
```

In every run, `command -v selftracked && selftracked list` resolved:
```
a session-scoped temporary directory/probe-mkt/plugins/selftracked-probe/bin/selftracked
```
`selftracked list` then ran (no "command not found", no error text reported)
producing no rows — expected, since the freshly-`init`'d adopter/ tracker has
no stories yet. Confirmed identically for: the `--plugin-dir` run, the
`--debug hooks` run, and — notably — the post-install run **without**
`--plugin-dir` (plugin now loaded only via the local marketplace install).

**Caveat worth recording**: even after real marketplace install (Q3), the
resolved path in the post-install run was still the *original SCRATCH source*
path, not the `~/.claude/plugins/cache/...` copy — suggesting a local
"directory"-sourced marketplace plugin may execute from its declared source
path rather than the cache copy at runtime, even though a real cache copy is
also materialized (see Q3). Not independently confirmed beyond this one
observation; out of scope to chase further.

## Q3 — local-marketplace install: is the binary copied to cache intact, and does it run?

**OBSERVED.**

```
$ claude plugin marketplace add SCRATCH/probe-mkt --scope local
✔ Successfully added marketplace: selftracked-probe-mkt (declared in local settings)
$ claude plugin install selftracked-probe@selftracked-probe-mkt --scope local
✔ Successfully installed plugin: selftracked-probe@selftracked-probe-mkt (scope: local)

$ find ~/.claude/plugins/cache -path '*selftracked-probe*' -name selftracked -exec ls -la {} \; -exec file {} \;
-rwxr-xr-x@ 1 user staff 11945042 Sep 1 14:21 ~/.claude/plugins/cache/selftracked-probe-mkt/selftracked-probe/0.0.1/bin/selftracked
.../bin/selftracked: Mach-O 64-bit executable arm64

$ cmp <cached> bin/selftracked && echo IDENTICAL
IDENTICAL

$ <cached> prime --json   (run inside adopter/)
{"instance":"8cbd3d22afb4","epics_active":[],...,"totals":{"ready":0,...},"dump_divergence":false,...
exit: 0
```

`grep -n selftracked-probe ~/.claude/plugins/installed_plugins.json`:
```
72:    "selftracked-probe@selftracked-probe-mkt": [
75:        "installPath": "~/.claude/plugins/cache/selftracked-probe-mkt/selftracked-probe/0.0.1",
```
`grep -n selftracked-probe ~/.claude/plugins/known_marketplaces.json`:
```
50:  "selftracked-probe-mkt": {
```
`grep -n selftracked-probe adopter/.claude/settings.local.json`:
```
3:    "selftracked-probe-mkt": {
11:    "selftracked-probe@selftracked-probe-mkt": true
```

Size (11,945,042 bytes), exec bit, `file` type, and `cmp` all match the repo
binary exactly, and the cached copy executes correctly.

## Q4 — does the plugin-provided skill appear (listed / invokable)?

**OBSERVED.**

Part (3) of every `claude -p` run's answer listed skill names including
`selftracked-probe:selftracked-probe` alongside the user's other installed
skills, both when loaded via `--plugin-dir` and when loaded via the real
marketplace install (no `--plugin-dir`):

```
(3) Skills available:
- post-compact
- pre-compact
- ...
- selftracked
- selftracked-probe:selftracked-probe
- modern-go-guidelines:use-modern-go
- ...
```

Not independently confirmed that the skill was *invoked* (only that it
appeared in the listing) — the protocol's Q4 wording ("listed / invokable")
is satisfied by the listing; invocation was not separately exercised.

## Q5 (optional) — marketplace `command` source in `link` mode: no cache copy?

**NOT RUN.**

Built a second marketplace `probe-mkt2` with a plugin entry:
```json
{
  "name": "selftracked-probe-link",
  "source": {
    "source": "command",
    "command": "echo SCRATCH/probe-mkt/plugins/selftracked-probe",
    "mode": "link"
  }
}
```
`claude plugin validate` on `probe-mkt2` passed with only the same
"missing description" warning. `claude plugin marketplace add SCRATCH/probe-mkt2 --scope local` succeeded. Install failed both without and with `-y`:

```
$ claude plugin install selftracked-probe-link@selftracked-probe-mkt2 --scope local
"selftracked-probe-link" is installed by running a command from marketplace
"selftracked-probe-mkt2" on this machine:
  echo SCRATCH/probe-mkt/plugins/selftracked-probe
  (mode "link": its output directory is used in place (linked, not copied))
Not an interactive terminal, so the command was only displayed, not accepted.
...has not been reviewed yet, so it was not run.
exit: 1

$ claude plugin install selftracked-probe-link@selftracked-probe-mkt2 --scope local -y
...
-y/--yes is ignored inside a Claude Code session: run this in your own
terminal to accept the command shown above.
...has not been reviewed yet, so it was not run.
exit: 1
```

The one variant tried per protocol (`-y`/`--yes`, discovered via
`claude plugin install --help`) was explicitly and deliberately rejected by
the CLI itself: command-source plugin installs require true interactive
terminal approval and cannot be forced from inside a running Claude Code
session (this agent's own execution environment). No further variant
attempted; Q5 left unanswered by design of that guard, not by an
experiment defect.

## Cleanup (mandatory, verified)

```
$ claude plugin uninstall selftracked-probe@selftracked-probe-mkt --scope local
✔ Successfully uninstalled plugin: selftracked-probe (scope: local)
$ claude plugin marketplace remove selftracked-probe-mkt
✔ Successfully removed marketplace: selftracked-probe-mkt
$ claude plugin marketplace remove selftracked-probe-mkt2
✔ Successfully removed marketplace: selftracked-probe-mkt2

$ grep -c selftracked-probe ~/.claude/plugins/installed_plugins.json
0
$ grep -c selftracked-probe ~/.claude/plugins/known_marketplaces.json
0

$ find ~/.claude/plugins -path '*selftracked-probe*'
~/.claude/plugins/cache/selftracked-probe-mkt
~/.claude/plugins/data/selftracked-probe-inline   (empty dir)
~/.claude/plugins/cache/selftracked-probe-mkt/selftracked-probe
~/.claude/plugins/cache/selftracked-probe-mkt/selftracked-probe/0.0.1
  (.orphaned_at present, timestamp 1788272758293 — Claude Code's own
  bookkeeping marks this cache entry orphaned after uninstall+marketplace
  removal; the registration files show 0 references)
~/.claude/plugins/cache/selftracked-probe-mkt/selftracked-probe/0.0.1/{bin,hooks,skills,.claude-plugin}/...
```

Registration state (`installed_plugins.json`, `known_marketplaces.json`,
adopter's `.claude/settings.local.json`) is fully clean (0 matches each).
`claude plugin prune` reported "Nothing to prune (no auto-installed plugins
at user scope)" — does not apply to this leftover, which is orphaned-cache
bookkeeping rather than an auto-installed dependency. Per protocol's explicit
allowance ("none (or list what remains)"), the remaining files are listed
above rather than force-deleted — deleting `~/.claude/plugins/cache/**`
directly is outside SCRATCH and outside the mandated cleanup command set, so
it was left as Claude Code's own orphan-marked state rather than manually
`rm -rf`'d.

SCRATCH dirs (`probe-mkt`, `probe-mkt2`, `adopter`) were left in place per
protocol (session-scoped, not removed).
