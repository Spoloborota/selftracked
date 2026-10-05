#!/bin/sh
# PreToolUse dispatcher of the selftracked plugin, one member per Bash call
# (specification sections 11.4 and 11.5): the version gate first, then, on a
# green gate and a strk command, section 11.4's correlation handler on the
# same input. Exit 2 refuses the call and shows stderr to the agent; every
# other path exits 0 and refuses nothing — an internal fault included.
set -u
# The plugin directory, resolved with builtins: nothing external may run
# before the PATH guard (section 11.4).
root=${CLAUDE_PLUGIN_ROOT:-}
if [ -z "$root" ]; then
  case $0 in */*) here=${0%/*} ;; *) here=. ;; esac
  root=$(CDPATH= cd -- "$here/.." 2>/dev/null && pwd -P) || exit 0
fi
# The PATH guard: only absolute components from here on. A faulty guard
# library is the plugin's fault and refuses nothing: exit 0.
( . "$root/scripts/path-guard.sh" ) >/dev/null 2>&1 || exit 0
. "$root/scripts/path-guard.sh"
command -v guard_path >/dev/null 2>&1 || exit 0
guard_path
# `.` of a missing, unreadable or unparsable file ends a POSIX shell with a
# non-zero status, which a PreToolUse hook may read as a refusal; the library
# is sourced in a subshell first, and a fault there is the gate's: exit 0.
( . "$root/scripts/version-gate.sh" ) >/dev/null 2>&1 || exit 0
. "$root/scripts/version-gate.sh"
# A library that sources cleanly but defines no gate_eval is the same fault.
command -v gate_eval >/dev/null 2>&1 || exit 0

# The hook's input: one JSON object on stdin, bounded. The trailing dot
# keeps the substitution from stripping trailing newlines, so the byte count
# is the payload's own. A payload that reaches the bound may have been cut:
# its command cannot be judged and none is extracted (a red gate refuses it).
payload=$(head -c 262144; echo .)
payload=${payload%.}
over=0
[ "$(printf '%s' "$payload" | wc -c)" -lt 262144 ] || over=1
# The command text: the string member "command" of the top-level member
# "tool_input", found by a small JSON scan (awk: BSD sed has no alternation),
# so a member value equal to the word, or a "command" member anywhere else,
# is not taken for it. Its escapes are decoded as JSON defines them, so the
# allowlist below sees the text the shell runs; a \uXXXX escape outside
# ASCII becomes "?", which the allowlist treats as that character.
cmd=
[ "$over" = 1 ] || cmd=$(printf '%s' "$payload" | awk '
  function hex4(h,   i, x, v) {
    v = 0
    for (i = 1; i <= 4; i++) {
      x = index("0123456789abcdef", tolower(substr(h, i, 1)))
      if (x == 0) return -1
      v = v * 16 + x - 1
    }
    return v
  }
  # jstr decodes the string whose opening quote is at K and leaves K on its
  # closing quote; plain runs are appended whole, escapes one at a time.
  function jstr(   t, c, d, st, v) {
    t = ""; st = K + 1
    for (K = K + 1; K <= n; K++) {
      c = substr(s, K, 1)
      if (c == "\"") break
      if (c != "\\") continue
      t = t substr(s, st, K - st); K++; d = substr(s, K, 1)
      if (d == "n") t = t "\n"
      else if (d == "t") t = t "\t"
      else if (d == "r") t = t "\r"
      else if (d == "b") t = t "\b"
      else if (d == "f") t = t "\f"
      else if (d == "u") { v = hex4(substr(s, K + 1, 4)); K += 4; t = t ((v > 0 && v < 128) ? sprintf("%c", v) : "?") }
      else t = t d
      st = K + 1
    }
    return t substr(s, st, K - st)
  }
  { s = s $0 "\n" }
  END {
    n = length(s); depth = 0; ti = 0; kv = 0; hk = 0; got = 0; cmd = ""
    for (K = 1; K <= n; K++) {
      c = substr(s, K, 1)
      if (c == "\"") {
        t = jstr()
        if (kv && ti && depth == 2 && pk == "command" && !got) { cmd = t; got = 1 }
        if (kv) { kv = 0; hk = 0 }
        else { hk = 1; lk = t }
      } else if (c == ":") { kv = hk; pk = lk; hk = 0 }
      else if (c == "{" || c == "[") {
        if (c == "{" && kv && depth == 1 && pk == "tool_input") ti = 1
        depth++; kv = 0; hk = 0
      } else if (c == "}" || c == "]") { depth--; if (depth < 2) ti = 0; kv = 0; hk = 0 }
      else if (c != " " && c != "\t" && c != "\n" && c != "\r") { kv = 0; hk = 0 }
    }
    printf "%s", cmd
  }')

# Not inside a tracked repository: nothing to gate. The tracker is found as
# the session script finds it (section 11.1): in the current directory or,
# walking up the physical parents with builtins only, in an ancestor.
dir=$(pwd -P 2>/dev/null) || exit 0
while [ ! -d "${dir:-/}/.selftracked" ]; do
  [ -n "$dir" ] && [ "$dir" != / ] || exit 0
  dir=${dir%/*}
done

gate_eval "$root"
case $GATE_STATE in
  red)
    # Anchored on the whole command: every segment chained with ; && || | &
    # or a newline must be a repair step, and a repair step carries no
    # variable expansion, substitution, backtick, pipe or redirection — so
    # `curl …; git status`, `curl … | sh` and `echo $(rm …)` are refused.
    # A payload that reached the read bound has no command that can be
    # judged, and is refused. A tab separates words as a space does, so it
    # is matched as one.
    allowed=1
    [ "$over" = 0 ] || allowed=0
    rest=$(printf '%s' "$cmd" | awk '{ gsub(/\t/, " "); gsub(/&&|\|\||[;|&]/, "\n"); print }')
    while IFS= read -r seg; do
      seg=$(printf '%s' "$seg" | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')
      [ -n "$seg" ] || continue
      pin_re=$(printf '%s' "$GATE_PIN" | sed 's/\./\\./g')
      if ! printf '%s' "$seg" | grep -Eq '^([A-Z_]+=[^ $`<>]*|mkdir -p [^$`<>]*|cd [^$`<>]*|curl [^$`<>]*|shasum [^$`<>]*|sha256sum [^$`<>]*|tar [^$`<>]*|install [^$`<>]*|gh attestation verify [^$`<>]*|command -v [^$`<>]*|go install github\.com/Spoloborota/selftracked/cmd/strk@v'"$pin_re"'|strk --version|strk version|claude plugin update selftracked@selftracked)$'; then
        allowed=0; break
      fi
    done <<SEGS
$rest
SEGS
    [ "$allowed" = 1 ] && exit 0
    gate_refusal >&2
    exit 2
    ;;
esac

# Every state but red — green, unstamped, and absent (which keeps the found
# binary's path when the pin is unreadable): section 11.4's handler, only at
# the tracked root itself (strk runs only there), only for a strk command,
# its first word ended by a blank as the shell ends it, and only when the
# shell's strk is the binary (it checks that itself).
[ -d .selftracked ] || exit 0
# Only the strk the gate resolved is run, by its path (the function below):
# the bare name would follow an empty or relative PATH component into the
# working directory.
[ -n "$GATE_PATH" ] || exit 0
strk() { "$GATE_PATH" "$@"; }
case $cmd in
  strk[[:blank:]]*|strk) o=$(printf '%s' "$payload" | strk telemetry hook 2>/dev/null) && printf %s "$o" ;;
esac
exit 0
