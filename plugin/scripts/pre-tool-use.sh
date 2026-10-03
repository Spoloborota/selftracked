#!/bin/sh
# PreToolUse dispatcher of the selftracked plugin, one member per Bash call
# (specification sections 11.4 and 11.5): the version gate first, then, on a
# green gate and a strk command, section 11.4's correlation handler on the
# same input. Exit 2 refuses the call and shows stderr to the agent; every
# other path exits 0 and refuses nothing — an internal fault included.
set -u
root=${CLAUDE_PLUGIN_ROOT:-}
if [ -z "$root" ]; then
  root=$(CDPATH= cd -- "$(dirname -- "$0")/.." 2>/dev/null && pwd -P) || exit 0
fi
# `.` of a missing file ends a POSIX shell, so existence is tested first.
[ -f "$root/scripts/version-gate.sh" ] || exit 0
. "$root/scripts/version-gate.sh"

# The hook's input: one JSON object on stdin, bounded.
payload=$(head -c 262144) || payload=
# The command text, from the first "command" member, read character by
# character up to the first unescaped quote (awk: BSD sed has no alternation);
# escaped quotes and backslashes are undone, which is enough to match the
# allowlist below.
cmd=$(printf '%s' "$payload" | awk '
  { s = s $0 "\n" }
  END {
    i = index(s, "\"command\"")
    if (i == 0) exit
    s = substr(s, i + 9)
    sub(/^[ \t\r\n]*:[ \t\r\n]*"/, "", s)
    out = ""
    n = length(s)
    for (k = 1; k <= n; k++) {
      c = substr(s, k, 1)
      if (c == "\\") { k++; d = substr(s, k, 1); if (d == "n") out = out "\n"; else out = out d; continue }
      if (c == "\"") break
      out = out c
    }
    printf "%s", out
  }')

# Untracked here, or not a tracked repository: nothing to gate.
[ -d .selftracked ] || exit 0

gate_eval
case $GATE_STATE in
  red)
    # Anchored on the whole command: every segment chained with ; && || | &
    # or a newline must be a repair step, and a repair step carries no
    # variable expansion, substitution, backtick, pipe or redirection — so
    # `curl …; git status`, `curl … | sh` and `echo $(rm …)` are refused.
    allowed=1
    rest=$(printf '%s' "$cmd" | awk '{ gsub(/&&|\|\||[;|&]/, "\n"); print }')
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

# Green or unstamped: section 11.4's handler, only for a strk command and
# only when the shell's strk is the binary (it checks that itself).
case $cmd in
  strk\ *|strk) o=$(printf '%s' "$payload" | strk telemetry hook 2>/dev/null) && printf %s "$o" ;;
esac
exit 0
