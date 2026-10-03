#!/bin/sh
# The version gate of the selftracked plugin (specification section 11.5).
#
# Sourced by the plugin's own scripts; never run by the agent. They call
# `gate_eval "$root"` with the plugin directory they resolved
# (CLAUDE_PLUGIN_ROOT, or their own location when it is unset), whose
# manifest holds the pin; the working directory is never read for it.
# gate_eval sets:
#   GATE_PIN    the version the plugin manifest declares (the pin)
#   GATE_BIN    the version the strk on PATH reports, without "strk " and a leading v
#               (empty when that line fails the character test)
#   GATE_PATH   where that strk is: the first executable strk in a PATH directory
#               that begins with /, or empty; the gate and its callers run it by
#               this path, never by the bare name
#   GATE_STATE  absent | green | red | unstamped
# and prints nothing. String equality decides; there is no ordering.
gate_eval() {
  GATE_PIN=$(sed -n 's/^[[:space:]]*"version":[[:space:]]*"\([^"]*\)".*/\1/p' "${1:-}/.claude-plugin/plugin.json" 2>/dev/null | head -n 1)
  # The lookup walks PATH itself (no `command -v`, whose answer for an empty
  # or relative component varies by shell): only a component that begins
  # with / counts, since any other names the working directory, and the
  # first <component>/strk that is an executable regular file is the binary.
  GATE_PATH=$(IFS=:; set -f
    for d in ${PATH-}; do
      case $d in (/*) ;; (*) continue ;; esac
      if [ -f "$d/strk" ] && [ -x "$d/strk" ]; then printf '%s' "$d/strk"; break; fi
    done) || GATE_PATH=
  GATE_BIN=
  GATE_STATE=absent
  # A pin that cannot be read is a fault of the gate: it refuses nothing.
  [ -n "$GATE_PIN" ] || return 0
  [ -n "$GATE_PATH" ] || return 0
  # The gate's own call is hook traffic (section 6.1), journalled as such.
  GATE_BIN=$(STRK_CALLER=hook "$GATE_PATH" --version 2>/dev/null | head -n 1) || GATE_BIN=
  GATE_BIN=${GATE_BIN#strk }
  GATE_BIN=${GATE_BIN#v}
  # A line that fails the character test is no version: it is dropped, so
  # it never reaches the notice, which then says the binary reports none.
  case $GATE_BIN in
    *[!0-9A-Za-z.+-]*|"") GATE_BIN=; GATE_STATE=unstamped; return 0 ;;
  esac
  # release-shaped: X.Y.Z or X.Y.Z-rc.N (digits only in X, Y, Z, N)
  if printf '%s' "$GATE_BIN" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$'; then
    if [ "$GATE_BIN" = "$GATE_PIN" ]; then GATE_STATE=green; else GATE_STATE=red; fi
  else
    GATE_STATE=unstamped
  fi
}

# gate_refusal prints the section 11.5 refusal, both directions in one message.
gate_refusal() {
  printf '%s\n' "strk: this plugin needs strk exactly $GATE_PIN; the strk on PATH is $GATE_BIN ($GATE_PATH). This is the plugin's version gate, not a user denial: strk and every other Bash call are blocked until the two match. Install $GATE_PIN: go install github.com/Spoloborota/selftracked/cmd/strk@v$GATE_PIN, or the release archive for $GATE_PIN checked against its checksums, then retry. If $GATE_BIN is the newer one, update the plugin instead: claude plugin update selftracked@selftracked, then /reload-plugins or a new session. Do not install an older strk over a tracker the newer one has already migrated (§8.6)."
}

# gate_notice prints the one notice line for an unstamped build.
gate_notice() {
  if [ -n "$GATE_BIN" ]; then
    printf '%s\n' "strk $GATE_BIN is a development build; the plugin's version pin ($GATE_PIN) is not enforced."
  else
    printf '%s\n' "strk on PATH reports no version; the plugin's version pin ($GATE_PIN) is not enforced."
  fi
}
