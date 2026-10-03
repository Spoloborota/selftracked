#!/bin/sh
# Red fixture for the plugin gate — docs/v0-spec.md section 16's standing rule
# that a gate which cannot fail is decoration. It copies the plugin into a
# scratch tree, plants one defect at a time and expects check-plugin.sh to
# exit 1 naming it; identity must exit 0.
set -eu
here=$(cd "$(dirname "$0")/.." && pwd -P)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/check-plugin-fixture.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
fresh() {
  rm -rf "$tmp/t"; mkdir -p "$tmp/t"
  cp -R "$here/.claude-plugin" "$here/plugin" "$tmp/t/"
}
run() { (cd "$tmp/t" && PATH=$(dirname "$(command -v python3)"):/usr/bin:/bin sh "$here/scripts/check-plugin.sh" "$tmp/t" >"$tmp/out" 2>"$tmp/err"); }
expect_red() {
  if run; then echo "check-plugin-fixture: expected RED for '$1', got green" >&2; exit 1; fi
  grep -q "$2" "$tmp/err" || { echo "check-plugin-fixture: RED for '$1' did not name it: $(cat "$tmp/err")" >&2; exit 1; }
  echo "  red  $1"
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
echo "check-plugin-fixture: every planted defect was named; identity green"
