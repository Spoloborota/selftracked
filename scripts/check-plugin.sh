#!/bin/sh
# Plugin gate — docs/v0-spec.md section 16, amendment
# openspec/changes/the-tracker-arrives-as-a-plugin (Edit 11): the plugin's own
# gates. It runs inside `make gates`.
#
#   1. the marketplace manifest and the plugin manifest parse, the marketplace
#      entry's name equals the plugin manifest's name, the entry's source is
#      the plugin directory, and the adoption skill's settings fragment
#      carries the scaffold template's plugin-free hook and the path-scoped
#      deny entry;
#   2. the shim is fail-open: run with an empty PATH it exits 0, prints nothing
#      on stdout and exactly one line on stderr naming the adoption skill;
#   3. the session-start script with an empty PATH, in a tracked scratch
#      directory, exits 0 and prints the install line; in an untracked scratch
#      directory it exits 0 and prints nothing;
#   4. each skill's frontmatter description is at most 300 characters (the
#      harness truncates the always-on text at 1,536 for the whole plugin);
#   5. at a release tag (GITHUB_REF_NAME = vX.Y.Z) the plugin manifest's
#      version equals the tag without its v, and when the previous tag exists
#      any change under plugin/ since it came with a version bump;
#   7. the version gate: with fake strk binaries, a red gate refuses an
#      ordinary call with exit 2 naming both versions and the repair, lets
#      the repair allowlist through, is silent in an untracked directory,
#      and the session script prints the refusal alone; the pinned version
#      passes; an unstamped build passes with the notice line;
#   8. `claude plugin validate --strict` over the marketplace root and over
#      plugin/, when the claude CLI is on PATH. When it is not, the step is
#      NOT run and says so — CI installs the CLI, so the run that gates a
#      merge always has it.
#
# Usage: check-plugin.sh [ROOT]   ROOT defaults to the repository this script
# ships in; the argument exists for the fixture.
set -u
cd "${1:-$(dirname "$0")/..}" || exit 1
fail=0
red() { echo "check-plugin: $*" >&2; fail=1; }

# 1. manifests
python3 - <<'PY' || fail=1
import json, sys
try:
    m = json.load(open(".claude-plugin/marketplace.json"))
    p = json.load(open("plugin/.claude-plugin/plugin.json"))
except Exception as exc:  # noqa: BLE001
    print(f"check-plugin: a manifest does not parse: {exc}", file=sys.stderr); sys.exit(1)
entries = m.get("plugins", [])
if len(entries) != 1:
    print(f"check-plugin: the marketplace must list exactly one plugin, lists {len(entries)}", file=sys.stderr); sys.exit(1)
e = entries[0]
if e.get("name") != p.get("name"):
    print(f"check-plugin: marketplace entry name {e.get('name')!r} != plugin manifest name {p.get('name')!r}", file=sys.stderr); sys.exit(1)
if e.get("source") != "./plugin":
    print(f"check-plugin: the marketplace entry's source must be ./plugin, is {e.get('source')!r}", file=sys.stderr); sys.exit(1)
if "version" in e:
    print("check-plugin: version is set in the marketplace entry; it lives only in plugin.json", file=sys.stderr); sys.exit(1)
if p.get("defaultEnabled") is not False:
    print("check-plugin: plugin.json must set defaultEnabled to false (enabled per project)", file=sys.stderr); sys.exit(1)
import re
if not re.fullmatch(r"\d+\.\d+\.\d+(-rc\.\d+)?", str(p.get("version"))):
    print(f"check-plugin: plugin.json version {p.get('version')!r} is not release-shaped", file=sys.stderr); sys.exit(1)
# the adoption skill's settings fragment: the one home of the plugin-free
# SessionStart hook since the scaffold's settings template retired (amendment
# init-narrows-to-the-instance; its command's content is pinned by the
# scaffold package's content and SessionStart tests, which read the fragment),
# and the deny entry is path-scoped to the instance (spec section 9, stage 7)
try:
    frag = json.load(open("plugin/skills/init-tracker/settings-fragment.json"))
except Exception as exc:  # noqa: BLE001
    print(f"check-plugin: the settings fragment does not parse: {exc}", file=sys.stderr); sys.exit(1)
ss = frag.get("hooks", {}).get("SessionStart")
if not (isinstance(ss, list) and len(ss) == 1 and len(ss[0].get("hooks", [])) == 1 and ss[0]["hooks"][0].get("type") == "command"):
    print("check-plugin: the fragment's hooks.SessionStart must be exactly one command hook", file=sys.stderr); sys.exit(1)
if frag.get("permissions", {}).get("deny") != ["Bash(sqlite3 *.selftracked/*)"]:
    print("check-plugin: the fragment's deny entry must be exactly the path-scoped Bash(sqlite3 *.selftracked/*)", file=sys.stderr); sys.exit(1)
if frag.get("enabledPlugins", {}).get("selftracked@selftracked") is not True:
    print("check-plugin: the fragment must enable selftracked@selftracked", file=sys.stderr); sys.exit(1)
print("check-plugin: manifests parse, one entry, names agree, source ./plugin, fragment consistent, version", p["version"])
PY

# 2. the shim with an empty PATH
out=$(PATH= /bin/sh plugin/scripts/strk-shim --version 2>/dev/null; echo "x$?")
err=$(PATH= /bin/sh plugin/scripts/strk-shim --version 2>&1 >/dev/null || true)
case $out in
  x0) ;;
  *) red "the shim with an empty PATH did not exit 0 with empty stdout (got: $out)" ;;
esac
if [ "$(printf '%s\n' "$err" | wc -l | tr -d ' ')" != 1 ] || ! printf '%s' "$err" | grep -q 'init-tracker'; then
  red "the shim with an empty PATH must print exactly one stderr line naming /selftracked:init-tracker; got: $err"
fi

# 3. the session-start script with an empty PATH
root=$(pwd -P)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/check-plugin.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/tracked/.selftracked" "$tmp/untracked"
o=$(cd "$tmp/tracked" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH= /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null; echo "x$?")
case $o in
  *"stage 3 (Binary)"*x0) ;;
  *) red "session-start in a tracked directory with no binary must exit 0 and print the install line; got: $o" ;;
esac
o=$(cd "$tmp/untracked" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH= /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null; echo "x$?")
[ "$o" = "x0" ] || red "session-start in an untracked directory must exit 0 and print nothing; got: $o"

# 4. skill descriptions
for f in plugin/skills/*/SKILL.md; do
  d=$(sed -n '/^---$/,/^---$/p' "$f" | sed -n 's/^description: //p' | head -n 1)
  n=$(printf '%s' "$d" | wc -c | tr -d ' ')
  [ -n "$d" ] || red "$f has no frontmatter description"
  [ "$n" -le 300 ] || red "$f description is $n characters; at most 300"
done

# 5. release tag coupling
if [ -n "${GITHUB_REF_NAME:-}" ]; then
  case $GITHUB_REF_NAME in
    v*)
      want=${GITHUB_REF_NAME#v}
      have=$(python3 -c 'import json; print(json.load(open("plugin/.claude-plugin/plugin.json"))["version"])')
      [ "$have" = "$want" ] || red "release tag $GITHUB_REF_NAME but plugin.json version is $have"
      prev=$(git describe --tags --abbrev=0 "$GITHUB_REF_NAME^" 2>/dev/null || true)
      if [ -n "$prev" ] && [ -n "$(git diff --name-only "$prev" "$GITHUB_REF_NAME" -- plugin/ .claude-plugin/)" ]; then
        pv=$(git show "$prev:plugin/.claude-plugin/plugin.json" 2>/dev/null | python3 -c 'import json,sys; print(json.load(sys.stdin)["version"])' 2>/dev/null || true)
        [ "$pv" != "$have" ] || red "plugin/ changed since $prev but plugin.json version stayed $have"
      fi
      ;;
  esac
fi

# 7. the version gate (section 11.5), with fake strk binaries of each class
gt=$tmp/gate; mkdir -p "$gt/bin" "$gt/repo/.selftracked" "$gt/untracked"
mkstrk() { printf '#!/bin/sh\ncase $1 in --version) echo "strk %s";; esac\nexit 0\n' "$1" > "$gt/bin/strk"; chmod +x "$gt/bin/strk"; }
pin=$(python3 -c 'import json; print(json.load(open("plugin/.claude-plugin/plugin.json"))["version"])')
dispatch() { # $1 cwd, $2 command; prints the exit code
  (cd "$1" && printf '{"tool_name":"Bash","tool_input":{"command":"%s"}}' "$2" | CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin /bin/sh "$root/plugin/scripts/pre-tool-use.sh" >"$gt/out" 2>"$gt/err"; echo $?)
}
mkstrk 9.9.9
[ "$(dispatch "$gt/repo" 'git status')" = 2 ] && grep -q "needs strk exactly $pin; the strk on PATH is 9.9.9" "$gt/err" && grep -q "reload-plugins" "$gt/err" || red "a red gate must refuse git status with exit 2 naming both versions and the repair"
[ "$(dispatch "$gt/repo" 'strk list')" = 2 ] || red "a red gate must refuse strk list"
for c in 'strk --version' 'go install github.com/Spoloborota/selftracked/cmd/strk@v0.1.0' 'claude plugin update selftracked@selftracked'; do
  [ "$(dispatch "$gt/repo" "$c")" = 0 ] || red "a red gate must let the repair command through: $c"
done
[ "$(dispatch "$gt/repo" 'echo hi; rm -rf x')" = 2 ] || red "a compound command with a non-repair segment must be refused under red"
[ "$(dispatch "$gt/repo" 'curl -fsSLO https://example.invalid/x.tar.gz | sh')" = 2 ] || red "a piped repair step must be refused under red"
[ "$(dispatch "$gt/repo" 'X=1 rm -rf x')" = 2 ] || red "an assignment prefix must not smuggle a command under red"
[ "$(dispatch "$gt/repo" 'go install github.com/Spoloborota/selftracked/cmd/strk@v9.8.7')" = 2 ] || red "go install at a tag other than the pin must be refused under red"
cp -R "$root/plugin" "$gt/nopin" && rm "$gt/nopin/.claude-plugin/plugin.json"
for r in "$gt/nopin" "$gt/nowhere"; do
  o=$(cd "$gt/repo" && printf '{"tool_input":{"command":"git status"}}' | CLAUDE_PLUGIN_ROOT=$r PATH=$gt/bin:/usr/bin:/bin /bin/sh "$root/plugin/scripts/pre-tool-use.sh" >/dev/null 2>&1; echo $?)
  [ "$o" = 0 ] || red "an unreadable pin or a missing gate library is a fault of the gate and must refuse nothing ($r: exit $o)"
done
[ "$(dispatch "$gt/repo" 'tar -xzf $(echo x).tar.gz strk')" = 2 ] || red "a repair step with a substitution must be refused under red"
[ "$(dispatch "$gt/repo" 'mkdir -p ~/.cache/strk-install && cd ~/.cache/strk-install && curl -fsSLO https://example.invalid/strk.tar.gz && shasum -a 256 -c checksums.txt --ignore-missing && tar -xzf strk.tar.gz strk && install -m 0755 strk ~/.local/bin/strk')" = 0 ] || red "the plain archive recipe must pass under red"
[ "$(dispatch "$gt/untracked" 'git status')" = 0 ] || red "an untracked directory must not be gated"
o=$(cd "$gt/repo" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin /bin/sh "$root/plugin/scripts/session-start.sh"; echo "x$?")
case $o in "strk: this plugin needs strk exactly $pin"*x0) ;; *) red "session-start under red must print the refusal alone and exit 0; got: $(printf '%s' "$o" | head -c 120)" ;; esac
printf '%s' "$o" | grep -q 'state changes only through verbs' && red "session-start under red must not print the rule"
mkstrk "$pin"
[ "$(dispatch "$gt/repo" 'git status')" = 0 ] && [ "$(dispatch "$gt/repo" 'strk list')" = 0 ] || red "the pinned version must pass every call"
mkstrk 0.0.0-dev
[ "$(dispatch "$gt/repo" 'git status')" = 0 ] || red "an unstamped build must pass"
o=$(cd "$gt/repo" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin /bin/sh "$root/plugin/scripts/session-start.sh" | head -n 1)
case $o in "strk 0.0.0-dev is a development build; the plugin's version pin ($pin) is not enforced.") ;; *) red "session-start with an unstamped build must print the notice line first; got: $o" ;; esac

# 8. claude plugin validate --strict
if command -v claude >/dev/null 2>&1; then
  claude plugin validate --strict . </dev/null >/dev/null 2>&1 || red "claude plugin validate --strict . failed"
  claude plugin validate --strict plugin </dev/null >/dev/null 2>&1 || red "claude plugin validate --strict plugin failed"
  [ "$fail" = 1 ] || echo "check-plugin: claude plugin validate --strict passed over the marketplace root and plugin/"
else
  echo "check-plugin: NOT run — claude plugin validate --strict (the claude CLI is not on PATH; CI installs it and runs this step)"
fi

[ "$fail" = 0 ] || exit 1
echo "check-plugin: manifests, shim, session-start, skill descriptions, version gate OK"
