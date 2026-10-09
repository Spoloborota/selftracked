#!/bin/sh
# SessionStart hook of the selftracked plugin (specification section 11.1).
#
# Every byte this prints is plain text: a hook's stdout that starts with '{'
# is parsed as the hook-output protocol and delivers nothing to the session
# (task #233, measured). It exits 0 in every branch: a non-zero SessionStart
# exit discards stdout. Nothing here writes a file the adopter owns.
set -u

# The harness delivers this hook's output whole up to 10,000 characters and
# past that replaces it by a file path and a 2,000-character preview
# (section 11.1). `say` prints one line and counts its bytes, newline
# included, so the state branch below can tell whether the state still
# fits; under LC_ALL=C the shell's ${#x} is a byte count, never fewer than
# the characters.
LC_ALL=C; export LC_ALL
limit=10000
sent=0
say() { printf '%s\n' "$1"; sent=$((sent + ${#1} + 1)); }

# The plugin directory, resolved with builtins: nothing external may run
# before the PATH guard below (section 11.4).
root=${CLAUDE_PLUGIN_ROOT:-}
if [ -z "$root" ]; then
  case $0 in */*) here=${0%/*} ;; *) here=. ;; esac
  root=$(CDPATH= cd -- "$here/.." 2>/dev/null && pwd -P) || root=.
fi
# --- 0. The PATH guard: only absolute components from here on ------------
# A faulty guard library is the plugin's fault and refuses nothing: exit 0.
( . "$root/scripts/path-guard.sh" ) >/dev/null 2>&1 || exit 0
. "$root/scripts/path-guard.sh"
command -v guard_path >/dev/null 2>&1 || exit 0
guard_path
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
# `.` of a missing, unreadable or unparsable file ends a POSIX shell with a
# non-zero status, which drops this hook's output; the library is sourced in
# a subshell first, and a fault there is the gate's: exit 0.
( . "$root/scripts/version-gate.sh" ) >/dev/null 2>&1 || exit 0
. "$root/scripts/version-gate.sh"
# A library that sources cleanly but defines no gate_eval is the same fault.
command -v gate_eval >/dev/null 2>&1 || exit 0
gate_eval "$root"
case $GATE_STATE in
  red) gate_refusal; exit 0 ;;
  unstamped) say "$(gate_notice)" ;;
esac
# From here on strk is reached through the shim, by path; the shim resolves
# the binary on PATH by the gate's rule (absolute components only).
strk() { sh "$shim" "$@"; }

# --- 3. Defer the guard and the state to the repository's own hook ------
# A repository that carries its own strk SessionStart member (an earlier
# adoption's, or the plugin-free hook committed for cloud sessions) already
# prints the hooks warning and the state; printing them twice is noise. It
# does not print the rule, so step 5 still runs.
# The member, not the file: an allow rule such as Bash(strk prime*) also
# mentions the words, and a statusLine or another event's hook may run strk
# prime too, so only a "command" string inside the value of a "SessionStart"
# member counts, found by a small JSON scan (awk; JSON whitespace may stand
# on either side of a colon). The scan is one pass, linear in the file's
# size (section 11.1): each line is split on its quotes, so a string is
# taken whole, and only the text between strings is walked character by
# character. A quote preceded by an odd run of backslashes is an escaped one
# inside its string; the pieces it cuts are never joined — the words looked
# for hold no quote, so a match lies inside one piece, and a key cut by an
# escaped quote is no key this scan compares against. The earlier form
# concatenated the file and took substr() over the whole, which is
# quadratic on this platform's awk and crossed the hook's timeout near
# 0.6 MB; appending a string piece by piece would be quadratic in its
# escaped quotes. A JSON string never spans a line, so a string left open
# at a line's end is the file's own fault and is dropped.
deferred=0
if [ -f .claude/settings.json ] && awk '
  BEGIN { depth = 0; ss = -1; kv = 0; hk = 0; found = 0 }
  {
    n = split($0, q, "\"")
    i = 1
    while (i <= n) {
      m = split(q[i], ch, "")
      for (k = 1; k <= m; k++) {
        c = ch[k]
        if (c == ":") { kv = hk; pk = lk; hk = 0 }
        else if (c == "{" || c == "[") {
          if (kv && ss < 0 && pk == "SessionStart") ss = depth
          depth++; kv = 0; hk = 0
        } else if (c == "}" || c == "]") { depth--; if (depth == ss) ss = -1; kv = 0; hk = 0 }
        else if (c != " " && c != "\t" && c != "\r") { kv = 0; hk = 0 }
      }
      if (i == n) break
      i++; first = i; hit = 0; closed = 0
      while (i <= n) {
        if (index(q[i], "strk prime")) hit = 1
        if (i == n) break
        # The trailing backslashes, counted as the empty fields a split on
        # the backslash leaves at the end — array reads, no substr() over
        # the piece (positional on this awk) and no end-anchored regex
        # (retried from every start of a long run): a piece of backslashes
        # alone yields one empty field more than its length, hence the cap.
        nb = split(q[i], bsl, "\\"); bs = 0
        while (bs < nb && bsl[nb - bs] == "") bs++
        if (nb > 0 && bs > nb - 1) bs = nb - 1
        if (bs % 2 == 0) { closed = 1; break }
        i++
      }
      if (!closed) break
      if (kv) { if (ss >= 0 && pk == "command" && hit) found = 1; kv = 0; hk = 0 }
      else { hk = 1; lk = (i == first) ? q[i] : "" }
      i++
    }
  }
  END { exit (found ? 0 : 1) }' .claude/settings.json 2>/dev/null; then
  deferred=1
fi

# --- 4. The hooks-active guard (section 11.1), ahead of the rule and the
#        state, so it survives the harness's 2,000-character preview of a
#        capped output.
h=
[ "$deferred" = 1 ] || h=$(git rev-parse --git-path hooks 2>/dev/null)
if [ "$deferred" = 1 ]; then
  :
elif [ -z "$h" ] || [ ! -x "$h/pre-commit" ] || ! sed "s/#.*//" "$h/pre-commit" 2>/dev/null | grep -Fq -e ": strk-gate" -e .selftracked/hooks/; then
  say "strk: WARNING git hooks are NOT active in this clone — the pre-commit gate will not run, and the tracked dump and STATE.md will not be refreshed or staged. If this repository runs no git hooks of its own, activate with: git config core.hooksPath .selftracked/hooks — if it does run its own, chain .selftracked/hooks/pre-commit from them instead, because repointing core.hooksPath would disable them; /selftracked:init-tracker stage 8 prints both recipes. (repo-tracked hooks execute on your machine — enable only on repos you trust.)"
fi

STRK_CALLER=hook; export STRK_CALLER

# --- 5. The rule (builtins only, so it prints on any PATH) ---------------
while IFS= read -r line || [ -n "$line" ]; do say "$line"; done < "$root/hooks/rule.txt"

# The member the script deferred to prints the state itself.
[ "$deferred" = 0 ] || exit 0

# --- 6. Binary absent ----------------------------------------------------
# The gate's lookup decides (GATE_PATH, made before the strk function
# existed): `command -v strk` here finds that function, and the shim exits 0
# with no binary, so neither can tell an absent binary.
if [ -z "$GATE_PATH" ] || ! strk --version >/dev/null 2>&1; then
  echo "strk: this repository is tracked (.selftracked/ is present) but no strk binary is on PATH. Run /selftracked:init-tracker and take stage 3 (Binary) to install the version this plugin pins; the tracker's state is unavailable until then."
  exit 0
fi

# --- 7. The state: prime, or load then prime on a fresh clone -----------
# When what was printed above plus the state would pass the harness limit,
# a pointer and the head of the state's first line beat a cut digest.
# strk's stderr is joined to the state (section 8.6), so its notices reach
# the session. A prime refused needs-migration is printed in the state's
# place, after "strk: " and the line load printed when there was one: load
# would only rebuild the same older schema, and strk migrate is the one
# verb that moves it (section 8.6). Any other failed prime contributes
# nothing; a failed load's stderr — the refusal of a newer dump names the
# release to upgrade to — is printed after "strk: " ahead of the
# state-unavailable line, so the coded error object never opens a line of
# its own.
nl='
'
refused=
needs_migration() {
  case $1 in *'"needs-migration"'*)
    [ -z "${2:-}" ] || printf '%s\n' "$2"
    printf 'strk: %s\n' "$1"
    exit 0 ;;
  esac
}
state=$(strk prime 2>&1) || { needs_migration "$state"; state=; }
if [ -z "$state" ]; then
  if loaded=$(strk load 2>&1 >/dev/null); then
    state=$(strk prime 2>&1) || { needs_migration "$state" "$loaded"; state=; }
    if [ -n "$state" ] && [ -n "$loaded" ]; then
      state=$loaded${nl}$state
    fi
  else
    refused=$loaded
  fi
fi
if [ -z "$state" ]; then
  [ -z "$refused" ] || printf 'strk: %s\n' "$refused"
  echo "strk: state unavailable — run strk load (if load refuses a newer dump, upgrade strk); see .selftracked/dump.sql"
  exit 0
fi
if [ $((sent + ${#state} + 1)) -gt "$limit" ]; then
  echo "strk: the state digest exceeds the hook output cap; run strk prime to read it in full."
  printf '%.200s\n' "${state%%
*}"
  exit 0
fi
printf '%s\n' "$state"
exit 0
