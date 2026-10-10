#!/bin/sh
# Red fixture for the plugin gate — docs/v0-spec.md section 16's standing rule
# that a gate which cannot fail is decoration. It copies the plugin into a
# scratch tree, plants one defect at a time and expects check-plugin.sh to
# exit 1 naming it; identity must exit 0.
#
# Each case gets its own scratch tree, so the planted runs go in parallel,
# CHECK_PLUGIN_FIXTURE_JOBS at a time (default 8); a case is asserted after
# all have run, in planting order, by the same two tests as before: red, and
# the named message on stderr.
set -eu
here=$(cd "$(dirname "$0")/.." && pwd -P)
root=$(mktemp -d "${TMPDIR:-/tmp}/check-plugin-fixture.XXXXXX")
trap 'rm -rf "$root"' EXIT
par=${CHECK_PLUGIN_FIXTURE_JOBS:-8}
n=0
running=0
fresh() {
  n=$((n + 1)); tmp=$root/c$n
  mkdir -p "$tmp/t"
  cp -R "$here/.claude-plugin" "$here/plugin" "$tmp/t/"
}
run() { (cd "$tmp/t" && PATH=$(dirname "$(command -v python3)"):/usr/bin:/bin sh "$here/scripts/check-plugin.sh" "$tmp/t" >"$tmp/out" 2>"$tmp/err"); }
expect_red() {
  printf '%s\n%s\n' "$1" "$2" > "$tmp/case"
  ( if run; then echo 0; else echo 1; fi > "$tmp/rc" ) &
  running=$((running + 1))
  if [ "$running" -ge "$par" ]; then wait; running=0; fi
}
fresh; run || { echo "check-plugin-fixture: identity must be green: $(cat "$tmp/err")" >&2; exit 1; }; echo "  ok   identity"
fresh; printf '{' > "$tmp/t/plugin/.claude-plugin/plugin.json"; expect_red "an unparseable manifest" "does not parse"
fresh; python3 - "$tmp/t" <<'PY'
import json,sys; p=sys.argv[1]+"/.claude-plugin/marketplace.json"; m=json.load(open(p)); m["plugins"][0]["name"]="other"; json.dump(m,open(p,"w"))
PY
expect_red "a marketplace entry name that differs" "names agree\|!= plugin manifest name"
fresh; python3 - "$tmp/t" <<'PY'
import json,sys; p=sys.argv[1]+"/plugin/.claude-plugin/plugin.json"; m=json.load(open(p)); m["defaultEnabled"]=True; json.dump(m,open(p,"w"))
PY
expect_red "defaultEnabled true" "defaultEnabled"
fresh; python3 - "$tmp/t" <<'PY'
import json,sys; p=sys.argv[1]+"/plugin/skills/init-tracker/settings-fragment.json"; m=json.load(open(p)); m["permissions"]["deny"]=["Bash(sqlite3:*)"]; json.dump(m,open(p,"w"))
PY
expect_red "a repository-wide deny in the fragment" "path-scoped"
fresh; python3 - "$tmp/t" <<'PY'
import json,sys; p=sys.argv[1]+"/plugin/skills/init-tracker/settings-fragment.json"; m=json.load(open(p)); m["hooks"]["SessionStart"]=[]; json.dump(m,open(p,"w"))
PY
expect_red "a fragment without the plugin-free SessionStart hook" "exactly one command hook"
fresh; printf '#!/bin/sh\nexit 1\n' > "$tmp/t/plugin/scripts/strk-shim"; expect_red "a shim that fails closed" "the shim with an empty PATH"
fresh; printf '#!/bin/sh\nexit 0\n' > "$tmp/t/plugin/scripts/session-start.sh"; expect_red "a session script that prints no install line" "session-start in a tracked directory"
fresh; printf '#!/bin/sh\necho noise\n' > "$tmp/t/plugin/scripts/session-start.sh"; expect_red "a session script that speaks in an untracked directory" "untracked directory"
fresh; python3 - "$tmp/t" <<'PY'
import sys,re; p=sys.argv[1]+"/plugin/skills/selftracked/SKILL.md"; s=open(p).read(); s=s.replace("description: ","description: "+"x"*300,1); open(p,"w").write(s)
PY
expect_red "an over-long skill description" "at most 300"
fresh; printf '#!/bin/sh\nexit 0\n' > "$tmp/t/plugin/scripts/pre-tool-use.sh"; expect_red "a dispatcher that never refuses" "a red gate must refuse"
fresh; printf '#!/bin/sh\nexit 2\n' > "$tmp/t/plugin/scripts/pre-tool-use.sh"; expect_red "a dispatcher that refuses the repair" "repair command through\|untracked directory"
fresh; grep -q '^limit=10000$' "$tmp/t/plugin/scripts/session-start.sh" || { echo "check-plugin-fixture: session-start.sh no longer carries limit=10000" >&2; exit 1; }
python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); open(p, "w").write(s.replace("\nlimit=10000\n", "\nlimit=12000\n"))
PY
expect_red "a session script with a raised output limit" "one byte past the limit"
fresh; python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); assert "sent + ${#1} + 1" in s; open(p, "w").write(s.replace("sent + ${#1} + 1", "sent"))
PY
expect_red "a session script that counts the state alone" "count the hooks warning against the limit"
fresh; python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = 'index(q[i], "strk prime")'; assert w in s; open(p, "w").write(s.replace(w, 'index(q[i], "strk-prime")'))
PY
expect_red "a session script that no longer recognises the SessionStart member" "adoption fragment's own SessionStart member"
fresh; python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = "  deferred=1\n"; assert w in s; open(p, "w").write(s.replace(w, "  exit 0\n"))
PY
expect_red "a session script that drops the rule when it defers" "must print the rule alone"
fresh; python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = "state=$(strk prime 2>&1) || { needs_migration \"$state\"; state=; }\nif"; assert w in s; open(p, "w").write(s.replace(w, "state=$(strk prime 2>/dev/null) || { needs_migration \"$state\"; state=; }\nif"))
PY
expect_red "a session script that discards strk's stderr" "print strk's stderr with the state"
fresh; python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = "loaded=$(strk load 2>&1 >/dev/null)"; assert w in s; open(p, "w").write(s.replace(w, "loaded=$(strk load >/dev/null 2>&1)"))
PY
expect_red "a session script that discards load's stderr" "load's stderr, then prime's"
fresh; python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = '-gt "$limit" ]'; assert w in s; open(p, "w").write(s.replace(w, '-ge "$limit" ]'))
PY
expect_red "a session script that sends an exact fit to the pointer" "print a state whole when everything it prints is exactly 10,000 bytes"
fresh; python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = 'unstamped) say "$(gate_notice)" ;;'; assert w in s; open(p, "w").write(s.replace(w, "unstamped) gate_notice ;;"))
PY
expect_red "a session script that leaves the unstamped notice uncounted" "count the unstamped notice against the limit"
fresh; python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = 'pk == "command" && '; assert w in s; open(p, "w").write(s.replace(w, ""))
PY
expect_red "a session script that defers to any key of a SessionStart member" "SessionStart key other than command"
# A dropped LC_ALL=C shows only where /bin/sh counts characters under a UTF-8
# locale (bash does; dash counts bytes in every locale); elsewhere this plant
# is not run, and the fixture says so.
mbn=$(LC_ALL=en_US.UTF-8 /bin/sh -c 'x=$(printf "\342\202\254"); printf "%s" "${#x}"' 2>/dev/null) || mbn=
if [ "$mbn" = 1 ]; then
  fresh; python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = "LC_ALL=C; export LC_ALL\n"; assert w in s; open(p, "w").write(s.replace(w, ":\n"))
PY
  expect_red "a session script that counts characters under a UTF-8 locale" "count the state's bytes"
else
  echo "  NOT run  a session script that counts characters under a UTF-8 locale (/bin/sh counts bytes under en_US.UTF-8 here)"
fi
walk='case $d in (/*) ;; (*) continue ;; esac'
for f in strk-shim version-gate.sh; do
  fresh; grep -Fq "$walk" "$tmp/t/plugin/scripts/$f" || { echo "check-plugin-fixture: $f no longer carries the PATH walk's component test" >&2; exit 1; }
  python3 - "$tmp/t/plugin/scripts/$f" "$walk" <<'PY'
import sys; p, w = sys.argv[1], sys.argv[2]; s = open(p).read(); open(p, "w").write(s.replace(w, ":"))
PY
  # The shim's PATH guard (section 11.4) now strips the hostile components
  # before the walk sees them, so the walk's own test is the second line of
  # defence: it is planted with the guard removed, and must still hold.
  [ "$f" = strk-shim ] && python3 - "$tmp/t/plugin/scripts/$f" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); assert "\nguard_path\n" in s; open(p, "w").write(s.replace("\nguard_path\n", "\n:\n", 1))
PY
  case $f in
    strk-shim) expect_red "a shim that walks a relative PATH component (its guard removed)" "the shim must not run a working-directory strk" ;;
    *) expect_red "a gate library that walks a relative PATH component" "the version gate must not find a working-directory strk" ;;
  esac
done
# The PATH guard (section 11.4): each runner without its rebuild runs a
# planted tool; a hook command opening with bare sh; the fragment's member
# without its inline rebuild.
for f in session-start.sh pre-tool-use.sh; do
  fresh; grep -q '^guard_path$' "$tmp/t/plugin/scripts/$f" || { echo "check-plugin-fixture: $f no longer calls guard_path on a line of its own" >&2; exit 1; }
  python3 - "$tmp/t/plugin/scripts/$f" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); open(p, "w").write(s.replace("\nguard_path\n", "\n:\n", 1))
PY
  case $f in
    session-start.sh) expect_red "a session script without the PATH guard" "session-start under PATH=.* ran a planted tool" ;;
    *) expect_red "a dispatcher without the PATH guard" "the dispatcher under PATH=.* ran a planted tool" ;;
  esac
done
fresh; grep -q '^guard_path$' "$tmp/t/plugin/scripts/strk-shim" || { echo "check-plugin-fixture: strk-shim no longer calls guard_path on a line of its own" >&2; exit 1; }
python3 - "$tmp/t/plugin/scripts/strk-shim" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); open(p, "w").write(s.replace("\nguard_path\n", "\n:\n", 1))
PY
expect_red "a shim without the PATH guard" "the shim under PATH=.* ran a planted tool"
fresh; python3 - "$tmp/t/plugin/skills/init-tracker/settings-fragment.json" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = "p=; IFS=:; set -f; for d in $PATH; do case $d in /*) p=$p:$d;; esac; done; set +f; unset IFS; PATH=${p#:}; [ -n \\\"$PATH\\\" ] || PATH=/dev/null/no-path; export PATH; "; assert w in s; open(p, "w").write(s.replace(w, ""))
PY
expect_red "a fragment member without its inline PATH rebuild" "the fragment's SessionStart member under PATH=.* ran a planted tool"
fresh; python3 - "$tmp/t/plugin/hooks/hooks.json" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = '"command": "/bin/sh \\"${CLAUDE_PLUGIN_ROOT}/scripts/pre-tool-use.sh\\""'; assert w in s; open(p, "w").write(s.replace(w, '"command": "sh \\"${CLAUDE_PLUGIN_ROOT}/scripts/pre-tool-use.sh\\""'))
PY
expect_red "a hook command opening with bare sh" "does not start with /bin/sh"
# The notice the session script prints for a version line that fails the
# character test, reworded where it is written (the gate library).
fresh; python3 - "$tmp/t/plugin/scripts/version-gate.sh" <<'PY'
import sys; p = sys.argv[1]; s = open(p).read(); w = "strk on PATH reports no version;"; assert w in s; open(p, "w").write(s.replace(w, "strk on PATH reports nothing;"))
PY
expect_red "a gate library whose 'reports no version' notice is reworded" "reports no version"
# The settings scan's timing case: the session script with the earlier form
# of its scan spliced in, the whole file concatenated into one string and
# walked with substr(), must cross the case's 3-second bound over the
# gate's settings file. That form is quadratic on the awk it was measured
# on, about 0.6 MB crossing the hook's 20-second timeout
# (docs/research/2026-10-04-round-445-owner-rulings.md, security row 4).
fresh; python3 - "$tmp/t/plugin/scripts/session-start.sh" <<'PY'
import sys
p = sys.argv[1]; s = open(p).read()
a = "if [ -f .claude/settings.json ] && awk '\n"; b = "' .claude/settings.json 2>/dev/null; then\n"
assert a in s and b in s
i = s.index(a) + len(a); j = s.index(b, i)
scan = r'''  { s = s $0 "\n" }
  END {
    n = length(s); depth = 0; ss = -1; kv = 0; hk = 0; found = 0
    for (K = 1; K <= n; K++) {
      c = substr(s, K, 1)
      if (c == "\"") {
        st = K + 1
        for (K = K + 1; K <= n; K++) {
          c = substr(s, K, 1)
          if (c == "\\") K++
          else if (c == "\"") break
        }
        t = substr(s, st, K - st)
        if (kv) { if (ss >= 0 && pk == "command" && index(t, "strk prime")) found = 1; kv = 0; hk = 0 }
        else { hk = 1; lk = t }
      } else if (c == ":") { kv = hk; pk = lk; hk = 0 }
      else if (c == "{" || c == "[") {
        if (kv && ss < 0 && pk == "SessionStart") ss = depth
        depth++; kv = 0; hk = 0
      } else if (c == "}" || c == "]") { depth--; if (depth == ss) ss = -1; kv = 0; hk = 0 }
      else if (c != " " && c != "\t" && c != "\n" && c != "\r") { kv = 0; hk = 0 }
    }
    exit (found ? 0 : 1)
  }'''
open(p, "w").write(s[:i] + scan + s[j:])
PY
expect_red "a session script whose settings scan is the earlier quadratic whole-file form" "the scan must be linear"
fresh; sed 's/GATE_BIN=$(STRK_CALLER=hook "$GATE_PATH"/GATE_BIN=$("$GATE_PATH"/' "$here/plugin/scripts/version-gate.sh" > "$tmp/t/plugin/scripts/version-gate.sh"
! grep -q 'STRK_CALLER=hook "$GATE_PATH"' "$tmp/t/plugin/scripts/version-gate.sh" || { echo "check-plugin-fixture: the caller-mark plant did not apply" >&2; exit 1; }
expect_red "a version gate whose --version call carries no caller mark" "must carry STRK_CALLER=hook"
wait
i=1
while [ "$i" -le "$n" ]; do
  d=$root/c$i; i=$((i + 1))
  [ -f "$d/case" ] || continue
  name=$(sed -n 1p "$d/case"); needle=$(sed -n 2p "$d/case")
  [ -f "$d/rc" ] || { echo "check-plugin-fixture: the run for '$name' did not finish" >&2; exit 1; }
  [ "$(cat "$d/rc")" = 1 ] || { echo "check-plugin-fixture: expected RED for '$name', got green" >&2; exit 1; }
  grep -q "$needle" "$d/err" || { echo "check-plugin-fixture: RED for '$name' did not name it: $(cat "$d/err")" >&2; exit 1; }
  echo "  red  $name"
done
echo "check-plugin-fixture: every planted defect was named; identity green"
