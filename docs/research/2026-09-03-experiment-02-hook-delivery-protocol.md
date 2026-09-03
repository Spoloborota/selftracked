<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated 2026-09-01 as in its header. -->

# Experiment 02 — why did the plugin SessionStart hook not deliver prime? (diagnosis of E01/Q1)

Written 2026-09-01. Reuses SCRATCH/probe-mkt/plugins/selftracked-probe and SCRATCH/adopter
from E01 (no marketplace install this time; `--plugin-dir` only). Repo stays read-only.

Separate three things with objective evidence, not model self-report:
  F  = the hook FIRED   -> marker file appended by the hook command itself
  P  = prime PRODUCED   -> hook's stderr file empty and stdout captured by tee
  D  = context DELIVERED -> model quotes a token that exists ONLY in prime's output, with Bash disallowed

Setup:
  - in adopter/: `selftracked create --title "MARKER-7731 probe task"` (repo binary ok) so prime --json contains MARKER-7731; verify with `selftracked prime --json | grep -c MARKER-7731` (must be ≥1).
  - rewrite probe plugin hooks/hooks.json SessionStart command to:
      sh -c 'date -u >> SCRATCH/e02-fired.txt; "${CLAUDE_PLUGIN_ROOT}"/bin/selftracked prime --json 2>>SCRATCH/e02-err.txt | tee -a SCRATCH/e02-out.txt'
    (keep ${CLAUDE_PLUGIN_ROOT} literal in the JSON; SCRATCH expanded to the absolute path)
  - also try to find where hook debug goes: `claude --help | grep -i debug`; if a `--debug-file`/`--debug-to-stderr` exists use it; otherwise after each run `grep -rl SessionStart ~/.claude/debug/ 2>/dev/null | tail -2` and grep those for 'plugin\|hook' lines (≤30 lines).

Runs (all from adopter/, PATH stripped as in E01, alarm 240):
  R1 plugin hook:   claude --plugin-dir <probe> --disallowedTools Bash --output-format json -p 'Without running any tool: does your context contain the string MARKER-7731? Answer YES or NO, then quote the line containing it or say NONE.'
  R2 control, project hook: write adopter/.claude/settings.json with the SAME SessionStart command but marker files e02c-fired/out/err and the repo binary's absolute path instead of ${CLAUDE_PLUGIN_ROOT}; run the same prompt WITHOUT --plugin-dir. (Tells whether -p mode delivers SessionStart stdout at all.)
  R3 plugin hook, interactive-like: same as R1 but `--output-format stream-json --verbose` (with `--print`), and grep the stream for "hook" / "SessionStart" / "MARKER-7731" (≤30 lines).
  Restore adopter/.claude/settings.json removal after R2 (delete it again).

After each run record: F (marker file line count delta), P (err file size, out file grep -c MARKER-7731), D (model answer), debug-log lines if found.

Results -> 2026-09-03-experiment-02-hook-delivery-results.md next to this file: F/P/D table for R1–R3, raw outputs ≤30 lines each, claude version, date -u. Cleanup: nothing installed, so only confirm `grep -c selftracked-probe ~/.claude/plugins/installed_plugins.json` is 0 and adopter/.claude/settings.json is deleted.
