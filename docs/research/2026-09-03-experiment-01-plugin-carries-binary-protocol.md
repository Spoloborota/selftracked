<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated 2026-09-01 as in its header. -->

# Experiment 01 — can a Claude Code plugin carry and run the selftracked binary?

Written 2026-09-01. Throwaway; everything lives under a session-scoped
temporary directory (SCRATCH) and is removed at the end. This repository is NEVER modified (read + copy only).
claude version at run time: `claude --version`.

Questions (each gets an OBSERVED yes/no with the command output):
- Q1  `--plugin-dir` (in-place load): does a plugin SessionStart hook that
      runs `${CLAUDE_PLUGIN_ROOT}/bin/selftracked prime --json` deliver the
      prime JSON into the model's context?
- Q2  Is the plugin's `bin/` on the Bash tool's PATH — does bare
      `selftracked list` work inside the session when the repo's own bin/
      is stripped from PATH?
- Q3  Local-marketplace install: is the 11.9 MB Mach-O binary copied to
      `~/.claude/plugins/cache/...` intact (size, `file`, exec bit) and does
      the cached copy run?
- Q4  Does the plugin-provided skill appear (skill listed / invokable)?
- Q5  (optional) marketplace `command` source in `link` mode — is the dir
      used in place (no cache copy)?

## Layout under SCRATCH

    probe-mkt/
      .claude-plugin/marketplace.json     name: selftracked-probe-mkt
      plugins/selftracked-probe/
        .claude-plugin/plugin.json        name: selftracked-probe, version 0.0.1
        bin/selftracked                   cp of repo bin/selftracked (+x)
        hooks/hooks.json                  SessionStart -> "${CLAUDE_PLUGIN_ROOT}"/bin/selftracked prime --json
        skills/selftracked-probe/SKILL.md 10-line skill: "run selftracked prime --json"
    adopter/                              git init; `selftracked init` run with the repo binary;
                                          THEN delete adopter/.claude/settings.json so the ONLY
                                          SessionStart hook is the plugin's; commit.

## Runs

R1 (Q1, Q2, Q4) — from adopter/, with PATH stripped of every entry containing
"selftracked" (echo the stripped PATH; `command -v selftracked` must fail):

    claude --plugin-dir SCRATCH/probe-mkt/plugins/selftracked-probe \
      --allowedTools "Bash(selftracked:*)" "Bash(command:*)" --output-format json -p \
      'Three things, no commentary: (1) paste verbatim any JSON a SessionStart hook put in your context, or say NONE; (2) run `command -v selftracked && selftracked list` and paste the raw output; (3) list the names of skills available to you.'

Record: exit code, the JSON `result` field, and stderr. Also `claude --plugin-dir ... --debug hooks -p ...` if the hook did not fire, capturing lines matching SessionStart.

R2 (Q3) — from adopter/:
    claude plugin marketplace add SCRATCH/probe-mkt --scope local
    claude plugin install selftracked-probe@selftracked-probe-mkt --scope local
    ls -la ~/.claude/plugins/cache/selftracket-probe-mkt* 2>/dev/null; find ~/.claude/plugins/cache -path '*selftracked-probe*' -name selftracked -exec ls -la {} \; -exec file {} \;
    cmp <cached binary> bin/selftracked && echo IDENTICAL
    <cached binary> prime --json | head -c 300          (run inside adopter/)
    grep -n selftracked-probe ~/.claude/plugins/installed_plugins.json ~/.claude/plugins/known_marketplaces.json adopter/.claude/settings.local.json
Then R1's `claude -p` again WITHOUT --plugin-dir (installed plugin should provide the hook).

R3 (Q5, optional, only if R1+R2 done cleanly) — second marketplace entry with
`"source": {"source": "command", "command": "echo SCRATCH/probe-mkt/plugins/selftracked-probe", "mode": "link"}`,
install, check whether a cache copy appears.

## Cleanup (mandatory, verified)
    claude plugin uninstall selftracked-probe@selftracked-probe-mkt --scope local
    claude plugin marketplace remove selftracked-probe-mkt
    grep -c selftracked-probe ~/.claude/plugins/installed_plugins.json ~/.claude/plugins/known_marketplaces.json   -> 0 each
    find ~/.claude/plugins -path '*selftracked-probe*' -> none (or list what remains)
SCRATCH dirs may stay (session-scoped) — do not rm -rf anything outside SCRATCH.

## Results file
2026-09-03-experiment-01-plugin-carries-binary-results.md next to this file: per question OBSERVED/NOT OBSERVED with the raw output (≤40 lines each), claude version, date, and the exact cleanup verification output.
