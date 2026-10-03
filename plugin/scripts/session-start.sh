#!/bin/sh
# SessionStart hook of the selftracked plugin (specification section 11.1).
#
# Every byte this prints is plain text: a hook's stdout that starts with '{'
# is parsed as the hook-output protocol and delivers nothing to the session
# (task #233, measured). It exits 0 in every branch: a non-zero SessionStart
# exit discards stdout. Nothing here writes a file the adopter owns.
set -u

root=${CLAUDE_PLUGIN_ROOT:-}
if [ -z "$root" ]; then
  root=$(CDPATH= cd -- "$(dirname -- "$0")/.." 2>/dev/null && pwd -P) || root=.
fi
shim=$root/scripts/strk-shim

# --- 1. Find the tracker: the current directory, or an ancestor ---------
if [ ! -d .selftracked ]; then
  # Builtins only (pwd, parameter expansion): this branch must terminate
  # even on a PATH that resolves nothing.
  dir=$(pwd -P 2>/dev/null) || exit 0
  up=
  while [ -n "$dir" ] && [ "$dir" != "/" ]; do
    dir=${dir%/*}
    up=${up}../
    if [ -d "${dir:-/}/.selftracked" ]; then
      echo "strk: this directory is inside a tracked repository whose root is ${up%/}; strk runs only from the root — start the session there."
      exit 0
    fi
  done
  # Untracked, and enabled here on purpose (project scope): silent by the
  # owner's ruling of 2026-09-06 (fork P-D1); adoption is /selftracked:init-tracker.
  exit 0
fi

# --- 2. The version gate (section 11.5): on red, the refusal and nothing
#        else; an unstamped build gets its one notice line and goes on.
[ -f "$root/scripts/version-gate.sh" ] || exit 0
. "$root/scripts/version-gate.sh"
gate_eval
case $GATE_STATE in
  red) gate_refusal; exit 0 ;;
  unstamped) gate_notice ;;
esac
# From here on strk is reached through the shim, by path (defined after the
# gate, whose `command -v strk` must see the binary and not this function).
strk() { sh "$shim" "$@"; }

# --- 3. Defer to the repository's own hook ------------------------------
# A repository that carries its own strk SessionStart member (an earlier
# adoption's, or the plugin-free hook committed for cloud sessions) already
# prints the rule and the state; printing them twice is noise.
# The member, not the file: an allow rule such as Bash(strk prime*) also
# mentions the words, so the match is anchored on a hook command string.
if [ -f .claude/settings.json ] && grep -q '"command":[[:space:]]*"\([^"\\]\|\\.\)*strk prime' .claude/settings.json 2>/dev/null; then
  exit 0
fi

# --- 4. The hooks-active guard (section 11.1), ahead of the rule and the
#        state, so it survives the harness's 2,000-character preview of a
#        capped output.
h=$(git rev-parse --git-path hooks 2>/dev/null)
if [ -z "$h" ] || [ ! -x "$h/pre-commit" ] || ! sed "s/#.*//" "$h/pre-commit" 2>/dev/null | grep -Fq -e ": strk-gate" -e .selftracked/hooks/; then
  echo "strk: WARNING git hooks are NOT active in this clone — the pre-commit gate will not run, and the tracked dump and STATE.md will not be refreshed or staged. If this repository runs no git hooks of its own, activate with: git config core.hooksPath .selftracked/hooks — if it does run its own, chain .selftracked/hooks/pre-commit from them instead, because repointing core.hooksPath would disable them; /selftracked:init-tracker stage 8 prints both recipes. (repo-tracked hooks execute on your machine — enable only on repos you trust.)"
fi

STRK_CALLER=hook; export STRK_CALLER

# --- 5. The rule (builtins only, so it prints on any PATH) ---------------
while IFS= read -r line || [ -n "$line" ]; do printf '%s\n' "$line"; done < "$root/hooks/rule.txt"

# --- 6. Binary absent ----------------------------------------------------
if ! command -v strk >/dev/null 2>&1 || ! strk --version >/dev/null 2>&1; then
  echo "strk: this repository is tracked (.selftracked/ is present) but no strk binary is on PATH. Run /selftracked:init-tracker and take stage 3 (Binary) to install the version this plugin pins; the tracker's state is unavailable until then."
  exit 0
fi

# --- 7. The state: prime, or load then prime on a fresh clone -----------
# Past about 8,000 characters the harness caps the whole output at 10,000
# and shows a 2,000-character preview; a pointer then beats a cut digest.
state=$(strk prime 2>/dev/null) || state=
if [ -z "$state" ]; then
  if strk load >/dev/null 2>&1; then
    state=$(strk prime 2>/dev/null) || state=
  fi
fi
if [ -z "$state" ]; then
  echo "strk: state unavailable — run strk load (if load refuses a newer dump, upgrade strk); see .selftracked/dump.sql"
  exit 0
fi
if [ "$(printf '%s' "$state" | wc -c)" -gt 8000 ]; then
  echo "strk: the state digest exceeds the hook output cap; run strk prime to read it in full."
  printf '%s\n' "$state" | head -n 1
  exit 0
fi
printf '%s\n' "$state"
exit 0
