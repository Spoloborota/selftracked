#!/bin/sh
# Plugin gate — docs/v0-spec.md section 16, amendment
# openspec/changes/the-tracker-arrives-as-a-plugin (Edit 11): the plugin's own
# gates. It runs inside `make gates`.
#
#   1. the marketplace manifest and the plugin manifest parse, the marketplace
#      entry's name equals the plugin manifest's name, the entry's source is
#      the plugin directory, and the adoption skill's settings fragment
#      carries the scaffold template's plugin-free hook and the path-scoped
#      deny entry and enables exactly <plugin manifest name>@<marketplace
#      manifest name>;
#   2. the shim is fail-open: run with an empty PATH it exits 0, prints nothing
#      on stdout and exactly one line on stderr naming the adoption skill; it
#      carries the executable bit; with a fake strk on PATH it hands that strk
#      every argument, and a copy of it first on PATH as strk, the guard
#      library beside it, exits 0 instead of running itself (these two run in
#      step 7, beside the fakes);
#   3. the session-start script with an empty PATH, in a tracked scratch
#      directory, exits 0 and prints the install line, and so it does with a
#      PATH that resolves sh and no strk; in an untracked scratch directory it
#      exits 0 and prints nothing;
#   4. each skill's frontmatter description, its value as YAML gives it (a
#      block scalar's lines joined), is at most 300 characters (the harness
#      truncates the always-on text at 1,536 for the whole plugin);
#   5. at a release tag (GITHUB_REF_NAME = vX.Y.Z) the plugin manifest's
#      version equals the tag without its v, and when the previous tag exists
#      any change under plugin/ since it came with a version bump;
#   7. the version gate: with fake strk binaries, a red gate refuses an
#      ordinary call with exit 2 naming both versions and the repair, also
#      from a subdirectory of the tracked root, refuses a non-repair command
#      behind ; or & or a JSON escape after a repair step, a payload at the
#      read bound and a go install at the pin with its dots replaced, lets
#      the repair allowlist's commands (at the pin's tag) through,
#      is silent in an untracked directory, and the session script prints
#      the refusal alone (one line, no line of the rule); the pinned version
#      passes; the pin with one more character, or an rc of it, is red; an
#      unstamped build passes with the notice line, and so does a
#      release-shaped tail behind a non-release prefix; on a green gate the
#      session script prints the rule, then the state (a pointer past the
#      limit, which counts the bytes of every line printed, the unstamped
#      notice included, under a UTF-8 locale too; load, then prime again,
#      when prime fails; every strk call the gate and the session script make run with STRK_CALLER=hook), the hooks warning first where no active pre-commit
#      hook is found, the ancestor notice in a subdirectory, and the rule
#      alone when the repository's own SessionStart member runs strk prime —
#      a synthetic member and the adoption fragment's own (an allow rule,
#      another event's hook or a key of the member other than command does
#      not count); and the dispatcher passes a strk command on a green
#      gate silently and never runs strk telemetry;
#   8. `claude plugin validate --strict` over the marketplace root and over
#      plugin/, when the claude CLI is on PATH. When it is not, the step is
#      NOT run and says so — CI installs the CLI, so the run that gates a
#      merge always has it.
#   9. a hostile PATH (run before step 8, beside the fakes): with an empty,
#      a "." or a relative PATH component and a strk in the working
#      directory, neither the shim nor the gate library finds that strk.
#  10. the PATH guard (section 11.4, amendment hook-commands-rebuild-their-
#      path): with executables named sh, git, sed, grep, awk, head, wc,
#      dirname, basename and strk planted in the working directory and the
#      hostile PATH values of step 9 (an absolute bin with the fakes added),
#      the session script, the dispatcher, the shim and the fragment's
#      member run none of them and still do their work; guard_path leaves
#      IFS (set or unset) and the noglob flag as it found them and keeps a
#      component holding a space; under a PATH whose one absolute directory
#      lacks sed and is followed by a relative one, no planted tool runs; a
#      guard library that is absent or defines no guard_path makes the
#      session script and the dispatcher exit 0 silent and the shim print
#      its one line; with CLAUDE_PLUGIN_ROOT unset the two find the plugin
#      from a relative or bare $0 with builtins; every hook command in
#      hooks.json and the fragment starts /bin/sh; a 600 KB settings file
#      carrying a strk prime member and a 20,000-character line of escaped
#      quotes is scanned and deferred to within 3 seconds; a fake strk
#      whose version line fails the character test makes the session script
#      print the "reports no version" notice.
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
# the plugin it enables is named by the two manifests: <plugin>@<marketplace>
key = f"{p.get('name')}@{m.get('name')}"
if frag.get("enabledPlugins") != {key: True}:
    print(f"check-plugin: the fragment's enabledPlugins must enable exactly {key} (the plugin manifest's name at the marketplace manifest's name)", file=sys.stderr); sys.exit(1)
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
[ -x plugin/scripts/strk-shim ] || red "the shim must carry the executable bit"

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
o=$(cd "$tmp/tracked" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=/usr/bin:/bin /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null; echo "x$?")
case $o in
  *"no strk binary is on PATH. Run /selftracked:init-tracker and take stage 3 (Binary)"*x0) ;;
  *) red "session-start in a tracked directory with sh on PATH and no strk must exit 0 and print the install line; got: $(printf '%s' "$o" | tail -n 2)" ;;
esac

# 4. skill descriptions: the value as YAML gives it, read from the
# frontmatter by hand (no YAML library) — a block scalar (`description: >`
# or `|`, with or without indicators) is its indented lines joined, a plain
# or quoted scalar its first line with any indented continuation lines, its
# quotes dropped; the measure is the value's characters (decoded, not its
# UTF-8 bytes)
python3 - plugin/skills/*/SKILL.md <<'PY' || fail=1
import sys
bad = 0
for f in sys.argv[1:]:
    lines = open(f, encoding="utf-8").read().split("\n")
    fm = []
    if "---" in lines:
        for l in lines[lines.index("---") + 1:]:
            if l == "---":
                break
            fm.append(l)
    value = ""
    for i, l in enumerate(fm):
        if not l.startswith("description:"):
            continue
        head = l[len("description:"):].strip()
        cont = []
        for c in fm[i + 1:]:
            if c.strip() and not c[:1].isspace():
                break
            cont.append(c.strip())
        while cont and not cont[-1]:
            cont.pop()
        if head[:1] in (">", "|"):
            value = ("\n" if head[0] == "|" else " ").join(cont)
        else:
            value = " ".join(c for c in [head] + cont if c)
            if len(value) >= 2 and value[0] == value[-1] and value[0] in "\"'":
                value = value[1:-1]
        break
    n = len(value)
    if not value:
        print(f"check-plugin: {f} has no frontmatter description", file=sys.stderr); bad = 1
    elif n > 300:
        print(f"check-plugin: {f} description is {n} characters; at most 300", file=sys.stderr); bad = 1
sys.exit(bad)
PY

# 5. release tag coupling
if [ -n "${GITHUB_REF_NAME:-}" ]; then
  case $GITHUB_REF_NAME in
    v*)
      want=${GITHUB_REF_NAME#v}
      have=$(python3 -c 'import json; print(json.load(open("plugin/.claude-plugin/plugin.json"))["version"])')
      [ "$have" = "$want" ] || red "release tag $GITHUB_REF_NAME but plugin.json version is $have"
      # A shallow checkout lacks the tag's parent, and describe would then
      # find no previous tag and skip the bump check in silence: refuse.
      git rev-parse --verify -q "$GITHUB_REF_NAME^" >/dev/null 2>&1 \
        || red "release tag $GITHUB_REF_NAME: its parent commit is not in this checkout (a shallow clone?); the version-bump check needs the history"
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
for c in 'strk --version' 'strk version' 'command -v strk' "go install github.com/Spoloborota/selftracked/cmd/strk@v$pin" 'claude plugin update selftracked@selftracked' 'gh attestation verify strk.tar.gz --repo Spoloborota/selftracked' 'sha256sum -c checksums.txt --ignore-missing'; do
  [ "$(dispatch "$gt/repo" "$c")" = 0 ] || red "a red gate must let the repair command through: $c"
done
[ "$(dispatch "$gt/repo" 'echo hi; rm -rf x')" = 2 ] || red "a compound command with a non-repair segment must be refused under red"
[ "$(dispatch "$gt/repo" 'curl -fsSLO https://example.invalid/x.tar.gz | sh')" = 2 ] || red "a piped repair step must be refused under red"
[ "$(dispatch "$gt/repo" 'X=1 rm -rf x')" = 2 ] || red "an assignment prefix must not smuggle a command under red"
[ "$(dispatch "$gt/repo" 'go install github.com/Spoloborota/selftracked/cmd/strk@v9.8.7')" = 2 ] || red "go install at a tag other than the pin must be refused under red"
# the pin's dots are literal dots: the pin with each dot replaced is another tag
pinx=$(printf '%s' "$pin" | tr . x)
[ "$(dispatch "$gt/repo" "go install github.com/Spoloborota/selftracked/cmd/strk@v$pinx")" = 2 ] || red "go install at the pin with its dots replaced (v$pinx) must be refused under red"
[ "$(dispatch "$gt/repo" 'curl -fsSLO https://example.invalid/x; rm -rf x')" = 2 ] || red "a non-repair command behind ; after a repair step must be refused under red"
[ "$(dispatch "$gt/repo" 'curl -fsSLO https://example.invalid/x & rm -rf x')" = 2 ] || red "a non-repair command behind & after a repair step must be refused under red"
mkdir -p "$gt/repo/sub"
[ "$(dispatch "$gt/repo/sub" 'git status')" = 2 ] || red "a red gate must refuse git status from a subdirectory of the tracked root"
# JSON escapes (written raw into the payload): decoded before the allowlist
[ "$(dispatch "$gt/repo" 'curl -fsSLO https://example.invalid/x;\trm -rf x')" = 2 ] || red "a non-repair command behind an escaped tab must be refused under red"
[ "$(dispatch "$gt/repo" 'curl -fsSLO https://example.invalid/x\nrm -rf x')" = 2 ] || red "a non-repair command behind an escaped newline must be refused under red"
[ "$(dispatch "$gt/repo" 'curl\t-fsSLO https://example.invalid/x')" = 0 ] || red "a repair step whose words an escaped tab separates must pass under red"
# a payload at the read bound (262144 bytes) cannot be judged and is refused;
# the same payload under the bound passes
padded() { awk -v k="$1" 'BEGIN { s = "xxxxxxxxxxxxxxxx"; for (i = 0; i < 6; i++) s = s s; printf "{\"tool_input\":{\"command\":\"strk --version\"},\"pad\":\""; for (i = 0; i < k; i++) printf "%s", s; printf "\"}" }' 2>/dev/null; }
o=$(cd "$gt/repo" && padded 260 | CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin /bin/sh "$root/plugin/scripts/pre-tool-use.sh" >/dev/null 2>&1; echo $?)
[ "$o" = 2 ] || red "a payload at the read bound must be refused under red (exit $o)"
o=$(cd "$gt/repo" && padded 200 | CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin /bin/sh "$root/plugin/scripts/pre-tool-use.sh" >/dev/null 2>&1; echo $?)
[ "$o" = 0 ] || red "a repair command in a payload under the read bound must pass under red (exit $o)"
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
[ "$(printf '%s\n' "$o" | wc -l | tr -d ' ')" = 2 ] || red "session-start under red must print the refusal alone, one line; got: $(printf '%s' "$o" | head -c 400)"
while IFS= read -r l || [ -n "$l" ]; do
  [ -z "$l" ] || ! printf '%s\n' "$o" | grep -Fqx -e "$l" || red "session-start under red must not print the rule; it printed: $l"
done < "$root/plugin/hooks/rule.txt"
mkstrk "$pin"
[ "$(dispatch "$gt/repo" 'git status')" = 0 ] && [ "$(dispatch "$gt/repo" 'strk list')" = 0 ] || red "the pinned version must pass every call"
mkstrk 0.0.0-dev
[ "$(dispatch "$gt/repo" 'git status')" = 0 ] || red "an unstamped build must pass"
o=$(cd "$gt/repo" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin /bin/sh "$root/plugin/scripts/session-start.sh" | head -n 1)
case $o in "strk 0.0.0-dev is a development build; the plugin's version pin ($pin) is not enforced.") ;; *) red "session-start with an unstamped build must print the notice line first; got: $o" ;; esac
# exact equality and the release shape: near misses of the pin are red, a
# release-shaped tail behind a non-release prefix is unstamped
mkstrk "${pin}1"
[ "$(dispatch "$gt/repo" 'git status')" = 2 ] || red "a binary reporting the pin with one more character (${pin}1) must be refused as red"
rcv=${pin%%-*}-rc.1; [ "$rcv" != "$pin" ] || rcv=${pin%%-*}-rc.2
mkstrk "$rcv"
[ "$(dispatch "$gt/repo" 'git status')" = 2 ] || red "a binary reporting $rcv is release-shaped and not the pin: it must be refused as red"
mkstrk dev-1.2.3
[ "$(dispatch "$gt/repo" 'git status')" = 0 ] || red "a version with a non-release prefix (dev-1.2.3) is unstamped and must pass"
o=$(cd "$gt/repo" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null | head -n 1)
[ "$o" = "strk dev-1.2.3 is a development build; the plugin's version pin ($pin) is not enforced." ] || red "session-start with a version dev-1.2.3 must print the unstamped notice first; got: $o"

# The working path (section 11.1) and the green dispatcher (section 11.5): a
# fake strk reports the pin, answers prime, load and telemetry from files
# under $f, records the STRK_CALLER prime ran with, and logs every call with
# its STRK_CALLER to $f/calls (task #484: a hook call journalled without the
# mark reads as the agent's); a fake git names a hooks directory holding an
# active pre-commit while $f/hooks exists.
f=$gt/f; mkdir -p "$f/hooks" "$gt/repo/sub"
printf '%s\n' "$pin" > "$f/version"
printf 'state-line-1\nstate-line-2\n' > "$f/state"
printf '#!/bin/sh\n: strk-gate\n' > "$f/hooks/pre-commit"; chmod +x "$f/hooks/pre-commit"
{ printf '#!/bin/sh\nf=%s\n' "'$f'"; cat <<'FAKE'
printf '%s %s\n' "${1:-}" "${STRK_CALLER:-}" >> "$f/calls"
case ${1:-} in
  --version) echo "strk $(cat "$f/version")" ;;
  prime) printf '%s\n' "${STRK_CALLER:-}" > "$f/caller"
    if [ -e "$f/primefail" ] && [ ! -e "$f/loaded" ]; then exit 1; fi
    if [ -e "$f/needsmig" ] || { [ -e "$f/needsmig-loaded" ] && [ -e "$f/loaded" ]; }; then
      echo '{"error":{"code":"needs-migration","message":"the database is schema v2","hint":"strk migrate"}}' >&2
      exit 2
    fi
    [ -e "$f/notice" ] && echo "strk: a stderr notice" >&2
    cat "$f/state" ;;
  load) [ -e "$f/notice" ] && echo "strk: built the database at schema v3 from the v2 tracked dump" >&2
    : > "$f/loaded" ;;
  telemetry) cat > "$f/telemetry.in"; echo telemetry-out ;;
esac
exit 0
FAKE
} > "$gt/bin/strk"; chmod +x "$gt/bin/strk"
{ printf '#!/bin/sh\nf=%s\n' "'$f'"; cat <<'FAKE'
if [ -d "$f/hooks" ] && [ "$*" = "rev-parse --git-path hooks" ]; then echo "$f/hooks"; exit 0; fi
exit 1
FAKE
} > "$gt/bin/git"; chmod +x "$gt/bin/git"
session_out() { # $1 cwd; prints the session script's stdout, then x<exit code>
  (cd "$1" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin STRK_CALLER= /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null; echo "x$?")
}
rule_text() { while IFS= read -r l || [ -n "$l" ]; do printf '%s\n' "$l"; done < "$root/plugin/hooks/rule.txt"; }
exp_main=$(rule_text; printf 'state-line-1\nstate-line-2\n'; echo x0)
o=$(session_out "$gt/repo")
[ "$o" = "$exp_main" ] || red "session-start on a green gate must print the rule, then the state, and exit 0; got: $(printf '%s' "$o" | head -c 400)"
[ "$(cat "$f/caller" 2>/dev/null)" = hook ] || red "session-start must run strk prime with STRK_CALLER=hook"
# strk's stderr is joined to the state (section 8.6's migration notice), and
# the state's own first line still follows it.
: > "$f/notice"
o=$(session_out "$gt/repo")
[ "$o" = "$(rule_text; printf 'strk: a stderr notice\nstate-line-1\nstate-line-2\n'; echo x0)" ] || red "session-start must print strk's stderr with the state; got: $(printf '%s' "$o" | tail -n 4 | head -c 400)"
rm -f "$f/notice"
awk 'BEGIN { print "big-head"; for (i = 0; i < 200; i++) print "0123456789012345678901234567890123456789012345678" }' > "$f/state"
o=$(session_out "$gt/repo")
[ "$o" = "$(rule_text; echo "strk: the state digest exceeds the hook output cap; run strk prime to read it in full."; echo big-head; echo x0)" ] || red "session-start with a state past the cap must print the pointer line and the state's first line only; got: $(printf '%s' "$o" | tail -n 3 | head -c 400)"
# The limit counts everything printed: a one-line state sized so that the
# rule plus the state is exactly 10,000 bytes is printed whole, one byte
# more yields the pointer with the first line cut at 200 bytes, and the
# exact state yields the pointer once the hooks warning precedes it.
ptr="strk: the state digest exceeds the hook output cap; run strk prime to read it in full."
rb=$(rule_text | wc -c | tr -d ' ')
xs() { awk -v n="$1" 'BEGIN { for (i = 0; i < n; i++) printf "x"; printf "\n" }'; }
xs $((9999 - rb)) > "$f/state"
o=$(session_out "$gt/repo")
[ "$o" = "$(rule_text; cat "$f/state"; echo x0)" ] && [ "$(printf '%s' "$o" | wc -c | tr -d ' ')" = 10002 ] || red "session-start must print a state whole when everything it prints is exactly 10,000 bytes; got $(printf '%s' "$o" | wc -c | tr -d ' ') bytes ending: $(printf '%s' "$o" | tail -c 60)"
mv "$f/hooks" "$f/hooks.off"
o=$(session_out "$gt/repo")
case $o in "strk: WARNING git hooks are NOT active in this clone"*"$ptr"*x0) ;; *) red "session-start must count the hooks warning against the limit: the exactly-10,000 state after a warning must yield the pointer; got $(printf '%s' "$o" | wc -c | tr -d ' ') bytes" ;; esac
mv "$f/hooks.off" "$f/hooks"
xs $((10000 - rb)) > "$f/state"
o=$(session_out "$gt/repo")
[ "$o" = "$(rule_text; echo "$ptr"; xs 200; echo x0)" ] || red "session-start one byte past the limit must print the pointer and the first 200 bytes of the state's first line; got: $(printf '%s' "$o" | tail -n 3 | head -c 400)"
# The unstamped notice counts too: with the fake reporting 0.0.0-dev, a state
# sized so that the notice, the rule and the state are one byte past 10,000
# bytes yields the pointer.
notice="strk 0.0.0-dev is a development build; the plugin's version pin ($pin) is not enforced."
nb=$(printf '%s\n' "$notice" | wc -c | tr -d ' ')
printf '%s\n' 0.0.0-dev > "$f/version"
xs $((10000 - rb - nb)) > "$f/state"
o=$(session_out "$gt/repo")
printf '%s\n' "$pin" > "$f/version"
[ "$o" = "$(echo "$notice"; rule_text; echo "$ptr"; xs 200; echo x0)" ] || red "session-start must count the unstamped notice against the limit: a state one byte past 10,000 bytes after the notice must yield the pointer; got $(printf '%s' "$o" | wc -c | tr -d ' ') bytes"
# The limit is in bytes in every locale: a one-line state of 4,000 three-byte
# characters (U+20AC) is 12,000 bytes and 4,000 characters, so under a UTF-8
# locale it must still yield the pointer, with the first line cut at 200
# bytes (66 characters and two bytes of the 67th). Where that locale is
# missing, or /bin/sh counts bytes in every locale, the case holds as well.
mb() { awk -v n="$1" -v cut="$2" 'BEGIN { for (i = 0; i < n; i++) printf "\342\202\254"; if (cut == 1) printf "\342\202"; printf "\n" }'; }
mb 4000 0 > "$f/state"
o=$(cd "$gt/repo" && LC_ALL=en_US.UTF-8 CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin STRK_CALLER= /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null; echo "x$?")
[ "$o" = "$(rule_text; echo "$ptr"; mb 66 1; echo x0)" ] || red "session-start must count the state's bytes, not its characters: a 12,000-byte state of 4,000 characters under a UTF-8 locale must yield the pointer and the first 200 bytes of its first line; got $(printf '%s' "$o" | wc -c | tr -d ' ') bytes"
printf 'state-line-1\nstate-line-2\n' > "$f/state"
: > "$f/primefail"; rm -f "$f/loaded"
o=$(session_out "$gt/repo")
[ "$o" = "$exp_main" ] && [ -e "$f/loaded" ] || red "session-start must run strk load, then strk prime again, when the first prime fails; got: $(printf '%s' "$o" | tail -n 3 | head -c 400)"
# On that fresh-clone path load's stderr (the build notice) comes first,
# then prime's, then the state (section 8.6).
: > "$f/primefail"; : > "$f/notice"; rm -f "$f/loaded"
o=$(session_out "$gt/repo")
[ "$o" = "$(rule_text; printf 'strk: built the database at schema v3 from the v2 tracked dump\nstrk: a stderr notice\nstate-line-1\nstate-line-2\n'; echo x0)" ] || red "session-start must print load's stderr, then prime's, then the state on a fresh clone; got: $(printf '%s' "$o" | tail -n 5 | head -c 400)"
# A prime refused needs-migration (section 8.6, amendment
# a-schema-bump-is-an-explicit-act) is printed after "strk: " in the
# state's place, and load does not run; on the fresh-clone path load's line
# comes first.
rm -f "$f/primefail" "$f/notice" "$f/loaded"; : > "$f/needsmig"
refusal='strk: {"error":{"code":"needs-migration","message":"the database is schema v2","hint":"strk migrate"}}'
o=$(session_out "$gt/repo")
[ "$o" = "$(rule_text; printf '%s\n' "$refusal"; echo x0)" ] && [ ! -e "$f/loaded" ] || red "session-start must print a needs-migration refusal in the state's place and not run load; got: $(printf '%s' "$o" | tail -n 3 | head -c 400)"
: > "$f/primefail"; : > "$f/notice"; : > "$f/needsmig-loaded"; rm -f "$f/needsmig" "$f/loaded"
o=$(session_out "$gt/repo")
[ "$o" = "$(rule_text; echo 'strk: built the database at schema v3 from the v2 tracked dump'; printf '%s\n' "$refusal"; echo x0)" ] || red "session-start must print load's line, then the needs-migration refusal, on a fresh clone of an older dump; got: $(printf '%s' "$o" | tail -n 3 | head -c 400)"
rm -f "$f/primefail" "$f/loaded" "$f/notice" "$f/needsmig-loaded"
# The plugin-free hook of the adoption fragment (section 9 stage 7) prints the
# same refusal in the state's place, on both prime positions.
frag_cmd=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["hooks"]["SessionStart"][0]["hooks"][0]["command"])' "$root/plugin/skills/init-tracker/settings-fragment.json")
frag_out() { (cd "$gt/repo" && PATH=$gt/bin:/usr/bin:/bin /bin/sh -c "$frag_cmd" 2>/dev/null) | tail -n 2; }
: > "$f/needsmig"
o=$(frag_out)
[ "$o" = "$refusal" ] && [ ! -e "$f/loaded" ] || red "the fragment's hook must print a needs-migration refusal in the state's place and not run load; got: $(printf '%s' "$o" | head -c 400)"
rm -f "$f/needsmig"; : > "$f/primefail"; : > "$f/notice"; : > "$f/needsmig-loaded"
o=$(frag_out)
[ "$o" = "$(echo 'strk: built the database at schema v3 from the v2 tracked dump'; printf '%s\n' "$refusal")" ] || red "the fragment's hook must print load's line, then the needs-migration refusal, on a fresh clone of an older dump; got: $(printf '%s' "$o" | head -c 400)"
rm -f "$f/primefail" "$f/loaded" "$f/notice" "$f/needsmig-loaded"
mv "$f/hooks" "$f/hooks.off"
o=$(session_out "$gt/repo")
case $o in "strk: WARNING git hooks are NOT active in this clone"*"state-line-2"*x0) ;; *) red "session-start must print the hooks warning first where no active pre-commit hook is found; got: $(printf '%s' "$o" | head -c 200)" ;; esac
mv "$f/hooks.off" "$f/hooks"
o=$(session_out "$gt/repo/sub")
case $o in "strk: this directory is inside a tracked repository whose root is ..; strk runs only from the root"*x0) ;; *) red "session-start in a subdirectory of a tracked repository must print the ancestor notice; got: $o" ;; esac
mkdir -p "$gt/defer/.selftracked" "$gt/defer/.claude" "$gt/nodefer/.selftracked" "$gt/nodefer/.claude"
printf '%s\n' '{"hooks": {"SessionStart": [{"hooks": [{"type": "command", "command": "strk prime"}]}]}}' > "$gt/defer/.claude/settings.json"
printf '%s\n' '{"permissions": {"allow": ["Bash(strk prime*)"]}, "hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "command": "strk prime"}]}]}}' > "$gt/nodefer/.claude/settings.json"
[ "$(session_out "$gt/defer")" = "$(rule_text; echo x0)" ] || red "session-start must print the rule alone, leaving the guard and the state to a strk prime command in the repository's own SessionStart member"
# The adoption fragment's own SessionStart member, not a synthetic one, is
# what a repository commits: the script must recognise it. With no active
# pre-commit hook the warning would print first if it did not.
mkdir -p "$gt/fragdefer/.selftracked" "$gt/fragdefer/.claude"
python3 - "$gt/fragdefer/.claude/settings.json" <<'PY' || red "the settings fragment's SessionStart member could not be written into a scratch settings file"
import json, sys
frag = json.load(open("plugin/skills/init-tracker/settings-fragment.json"))
json.dump({"hooks": {"SessionStart": frag["hooks"]["SessionStart"]}}, open(sys.argv[1], "w"), indent=2)
PY
mv "$f/hooks" "$f/hooks.off"
[ "$(session_out "$gt/fragdefer")" = "$(rule_text; echo x0)" ] || red "session-start must defer its guard and state to the adoption fragment's own SessionStart member and print the rule alone"
mv "$f/hooks.off" "$f/hooks"
[ "$(session_out "$gt/nodefer")" = "$exp_main" ] || red "session-start must not defer to an allow rule or another event's hook naming strk prime"
# Only a "command" string counts: strk prime in another key of a SessionStart
# member (here statusMessage) is not the member the script defers to.
mkdir -p "$gt/keynodefer/.selftracked" "$gt/keynodefer/.claude"
printf '%s\n' '{"hooks": {"SessionStart": [{"statusMessage": "strk prime", "hooks": [{"type": "command", "command": "echo hi"}]}]}}' > "$gt/keynodefer/.claude/settings.json"
[ "$(session_out "$gt/keynodefer")" = "$exp_main" ] || red "session-start must not defer when strk prime stands in a SessionStart key other than command"
rm -f "$f/telemetry.in"
[ "$(dispatch "$gt/repo" 'strk list')" = 0 ] && [ ! -s "$gt/out" ] && [ ! -e "$f/telemetry.in" ] || red "on a green gate a strk command must pass with nothing printed and never reach strk telemetry"
[ "$(dispatch "$gt/repo" 'git status')" = 0 ] && [ ! -s "$gt/out" ] || red "on a green gate a non-strk command must pass with nothing printed"

# The shim on PATH (item 2): it hands every argument to the strk it finds,
# and a copy of it first on PATH as strk ends instead of running itself (a
# watchdog bounds the run, since a shim that runs itself never ends). The
# copy has the guard library beside it, as the plugin ships the two, so it
# reaches its self-re-entry check rather than its faulty-library exit.
mkdir -p "$gt/argbin" "$gt/self"
printf '#!/bin/sh\nprintf "[%%s]" "$@"\n' > "$gt/argbin/strk"; chmod +x "$gt/argbin/strk"
o=$(PATH=$gt/argbin:/usr/bin:/bin /bin/sh plugin/scripts/strk-shim a 'b c' '' d 2>/dev/null)
[ "$o" = '[a][b c][][d]' ] || red "the shim must hand every argument to the strk on PATH; got: $o"
cp plugin/scripts/strk-shim "$gt/self/strk"; cp plugin/scripts/path-guard.sh "$gt/self/"; chmod +x "$gt/self/strk"
( PATH=$gt/self:$gt/argbin:/usr/bin:/bin /bin/sh "$gt/self/strk" x >/dev/null 2>&1 & echo $! > "$gt/sh2.pid"; wait $!; echo $? > "$gt/sh2.rc" ) &
n=0
while [ ! -s "$gt/sh2.rc" ] && [ "$n" -lt 10 ]; do sleep 1; n=$((n+1)); done
if [ -s "$gt/sh2.rc" ]; then
  [ "$(cat "$gt/sh2.rc")" = 0 ] || red "a copy of the shim first on PATH as strk must exit 0; exit $(cat "$gt/sh2.rc")"
else
  kill -9 "$(cat "$gt/sh2.pid" 2>/dev/null)" 2>/dev/null
  red "a copy of the shim first on PATH as strk must not run itself (still running after 10 s)"
fi
wait

# 9. a hostile PATH: the two PATH walks (the shim's and the gate library's)
# count only a component that begins with /, so a strk in the working
# directory is never found through an empty, "." or relative component.
hp=$gt/hostile; mkdir -p "$hp/rel"
printf '#!/bin/sh\n: > "%s/ran"\necho "strk %s"\n' "$hp" "$pin" > "$hp/strk"; chmod +x "$hp/strk"; cp "$hp/strk" "$hp/rel/strk"
for p in ":/usr/bin:/bin" "/usr/bin::/bin" "/usr/bin:/bin:" ".:/usr/bin:/bin" "rel:/usr/bin:/bin" "./rel:/usr/bin:/bin"; do
  rm -f "$hp/ran"
  o=$(cd "$hp" && PATH=$p STRK_CALLER=harness /bin/sh "$root/plugin/scripts/strk-shim" --version 2>/dev/null; echo "x$?")
  [ "$o" = x0 ] && [ ! -e "$hp/ran" ] || red "the shim must not run a working-directory strk through PATH=$p"
  o=$(cd "$hp" && PATH=$p /bin/sh -c '. "$1/plugin/scripts/version-gate.sh"; gate_eval "$1/plugin"; printf "%s|%s" "$GATE_STATE" "$GATE_PATH"' sh "$root" 2>/dev/null)
  [ "$o" = "absent|" ] && [ ! -e "$hp/ran" ] || red "the version gate must not find a working-directory strk through PATH=$p (got: $o)"
done

# 10. the PATH guard: planted tools beside a hostile PATH, none may run
pg=$gt/guard; rm -rf "$pg"; mkdir -p "$pg/.selftracked" "$pg/rel" "$pg/.claude"
plant() { # $1 dir: an executable of every tool name the scripts and the fragment call, each leaving a marker
  for n in sh git sed grep awk head wc dirname basename strk; do
    printf '#!/bin/sh\n: > "%s/ran-%s"\nexit 1\n' "$pg" "$n" > "$1/$n"; chmod +x "$1/$n"
  done
}
plant "$pg"; plant "$pg/rel"
ran() { ls "$pg"/ran-* 2>/dev/null | sed 's|.*/ran-||' | tr '\n' ' '; }
frag=$(python3 -c 'import json; print(json.load(open("plugin/skills/init-tracker/settings-fragment.json"))["hooks"]["SessionStart"][0]["hooks"][0]["command"])')
rm -f "$f/primefail" "$f/loaded"; printf 'state-line-1\nstate-line-2\n' > "$f/state"
for p in ":$gt/bin:/usr/bin:/bin" "$gt/bin:/usr/bin::/bin" "$gt/bin:/usr/bin:/bin:" ".:$gt/bin:/usr/bin:/bin" "rel:$gt/bin:/usr/bin:/bin" "./rel:$gt/bin:/usr/bin:/bin" "$gt/bin:/usr/bin:/bin:rel"; do
  rm -f "$pg"/ran-*
  o=$(cd "$pg" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$p STRK_CALLER= /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null; echo "x$?")
  case $o in *"state-line-1"*x0) ;; *) red "session-start under PATH=$p must still print the state and exit 0; got: $(printf '%s' "$o" | tail -c 200)" ;; esac
  [ -z "$(ran)" ] || red "session-start under PATH=$p ran a planted tool: $(ran)"
  rm -f "$pg"/ran-*
  o=$(cd "$pg" && printf '{"tool_name":"Bash","tool_input":{"command":"strk list"}}' | CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$p /bin/sh "$root/plugin/scripts/pre-tool-use.sh" 2>/dev/null; echo "x$?")
  [ "$o" = "x0" ] || red "the dispatcher under PATH=$p must still pass a strk command on a green gate; got: $o"
  [ -z "$(ran)" ] || red "the dispatcher under PATH=$p ran a planted tool: $(ran)"
  rm -f "$pg"/ran-*
  o=$(cd "$pg" && PATH=$p STRK_CALLER=harness /bin/sh "$root/plugin/scripts/strk-shim" --version 2>/dev/null; echo "x$?")
  case $o in "strk ${pin}"*x0) ;; *) red "the shim under PATH=$p must still run the strk found in an absolute component; got: $o" ;; esac
  [ -z "$(ran)" ] || red "the shim under PATH=$p ran a planted tool: $(ran)"
  rm -f "$pg"/ran-*
  o=$(cd "$pg" && PATH=$p /bin/sh -c "$frag" 2>/dev/null; echo "x$?")
  case $o in *"state-line-1"*x0) ;; *) red "the fragment's SessionStart member under PATH=$p must still print the state and exit 0; got: $(printf '%s' "$o" | tail -c 200)" ;; esac
  [ -z "$(ran)" ] || red "the fragment's SessionStart member under PATH=$p ran a planted tool: $(ran)"
done
# No absolute component at all: an empty PATH makes bash (macOS /bin/sh)
# search the working directory, so the rebuild must leave a dead absolute
# component instead. Nothing planted may run; the runners fail open.
for p in "" "." "rel" ".:rel"; do
  rm -f "$pg"/ran-*
  o=$(cd "$pg" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$p STRK_CALLER= /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null; echo "x$?")
  case $o in *x0) ;; *) red "session-start under PATH=$p must exit 0; got: $(printf '%s' "$o" | tail -c 200)" ;; esac
  [ -z "$(ran)" ] || red "session-start under PATH=$p ran a planted tool: $(ran)"
  rm -f "$pg"/ran-*
  o=$(cd "$pg" && printf '{"tool_name":"Bash","tool_input":{"command":"strk list"}}' | CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$p /bin/sh "$root/plugin/scripts/pre-tool-use.sh" 2>/dev/null; echo "x$?")
  [ "$o" = x0 ] || red "the dispatcher under PATH=$p must exit 0 and print nothing; got: $o"
  [ -z "$(ran)" ] || red "the dispatcher under PATH=$p ran a planted tool: $(ran)"
  rm -f "$pg"/ran-*
  o=$(cd "$pg" && PATH=$p STRK_CALLER=harness /bin/sh "$root/plugin/scripts/strk-shim" --version 2>/dev/null; echo "x$?")
  [ "$o" = x0 ] || red "the shim under PATH=$p must exit 0 and print nothing on stdout; got: $o"
  [ -z "$(ran)" ] || red "the shim under PATH=$p ran a planted tool: $(ran)"
  rm -f "$pg"/ran-*
  o=$(cd "$pg" && PATH=$p /bin/sh -c "$frag" 2>/dev/null; echo "x$?")
  case $o in *x0) ;; *) red "the fragment's SessionStart member under PATH=$p must exit 0; got: $(printf '%s' "$o" | tail -c 200)" ;; esac
  [ -z "$(ran)" ] || red "the fragment's SessionStart member under PATH=$p ran a planted tool: $(ran)"
done
# guard_path gives back what it borrows: IFS, set (to x) or unset, and the
# noglob flag, on or off, are as they were before the call, and a PATH
# component holding a space survives the rebuild whole.
gp() { # $1 the state set before the call; prints IFS|noglob|PATH after it
  /bin/sh -c '. "$1"; eval "$2"; PATH="/a b:rel:/c"; guard_path
    case $- in *f*) f=on ;; *) f=off ;; esac; printf "%s|%s|%s" "${IFS-unset}" "$f" "$PATH"' sh "$root/plugin/scripts/path-guard.sh" "$1"
}
o=$(gp 'IFS=x; set -f')
[ "$o" = "x|on|/a b:/c" ] || red "guard_path must leave IFS set to x and noglob on, as it found them, and keep the PATH component /a b; got: $o"
o=$(gp 'unset IFS; set +f')
[ "$o" = "unset|off|/a b:/c" ] || red "guard_path must leave IFS unset and noglob off, as it found them, and keep the PATH component /a b; got: $o"
# A relative component after the only absolute one: that one is a scratch
# directory holding every tool the runners call but sed, and rel, where sed
# is planted, comes last. In the values above that put an empty or relative
# component after an absolute one, every planted name is found first in an
# absolute directory, which would hide a guard that keeps such a component;
# here the planted sed is the only sed on PATH.
sd=$gt/nosed; mkdir -p "$sd"
for n in sh grep awk head wc dirname basename cat; do
  t=$(command -v "$n") || { red "the tool $n was not found to build the sed-less PATH directory"; continue; }
  printf '#!/bin/sh\nexec "%s" "$@"\n' "$t" > "$sd/$n"; chmod +x "$sd/$n"
done
cp "$gt/bin/git" "$gt/bin/strk" "$sd/"
rm -f "$pg"/ran-*
o=$(cd "$pg" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$sd:rel STRK_CALLER= /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null; echo "x$?")
case $o in *"state-line-1"*x0) ;; *) red "session-start under PATH=$sd:rel must still print the state and exit 0; got: $(printf '%s' "$o" | tail -c 200)" ;; esac
o=$(cd "$pg" && printf '{"tool_name":"Bash","tool_input":{"command":"strk list"}}' | CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$sd:rel /bin/sh "$root/plugin/scripts/pre-tool-use.sh" 2>/dev/null; echo "x$?")
[ "$o" = "x0" ] || red "the dispatcher under PATH=$sd:rel must still pass a strk command on a green gate; got: $o"
[ -z "$(ran)" ] || red "a runner under PATH=$sd:rel, whose one absolute directory lacks sed, ran a planted tool: $(ran)"
# A guard library that is absent, or that sources cleanly and defines no
# guard_path, is the plugin's fault: under a hostile PATH the session script
# and the dispatcher end at once, silent, at exit 0, the shim prints its one
# stderr line and exits 0, and none of them runs a planted tool.
for lib in absent noguard; do
  r=$gt/guardlib-$lib; rm -rf "$r"; cp -R "$root/plugin" "$r"
  case $lib in
    absent) rm "$r/scripts/path-guard.sh"; d="an absent guard library" ;;
    *) printf ':\n' > "$r/scripts/path-guard.sh"; d="a guard library that defines no guard_path" ;;
  esac
  rm -f "$pg"/ran-*
  o=$(cd "$pg" && CLAUDE_PLUGIN_ROOT=$r PATH=".:$gt/bin:/usr/bin:/bin" STRK_CALLER= /bin/sh "$r/scripts/session-start.sh" 2>&1; echo "x$?")
  [ "$o" = x0 ] || red "session-start with $d must print nothing and exit 0; got: $(printf '%s' "$o" | tail -c 200)"
  o=$(cd "$pg" && printf '{"tool_name":"Bash","tool_input":{"command":"strk list"}}' | CLAUDE_PLUGIN_ROOT=$r PATH=".:$gt/bin:/usr/bin:/bin" /bin/sh "$r/scripts/pre-tool-use.sh" 2>&1; echo "x$?")
  [ "$o" = x0 ] || red "the dispatcher with $d must print nothing and exit 0; got: $(printf '%s' "$o" | tail -c 200)"
  o=$(cd "$pg" && PATH=".:$gt/bin:/usr/bin:/bin" STRK_CALLER=harness /bin/sh "$r/scripts/strk-shim" --version 2>"$gt/shim.err"; echo "x$?")
  [ "$o" = x0 ] && [ "$(wc -l < "$gt/shim.err" | tr -d ' ')" = 1 ] || red "the shim with $d must exit 0 with nothing on stdout and one stderr line; got: $o, stderr: $(head -c 200 "$gt/shim.err")"
  [ -z "$(ran)" ] || red "a runner with $d ran a planted tool: $(ran)"
done
# With CLAUDE_PLUGIN_ROOT unset the session script and the dispatcher find
# the plugin from their own path, ./name or a bare name, with builtins: run
# from a tracked plugin copy's scripts directory where every tool name is
# planted and PATH opens with ".", they do their work as with the variable
# set and run none of the planted tools.
pl=$pg/pl; rm -rf "$pl"; cp -R "$root/plugin" "$pl"; mkdir -p "$pl/scripts/.selftracked"; plant "$pl/scripts"
for s in ./session-start.sh session-start.sh; do
  rm -f "$pg"/ran-*
  o=$(cd "$pl/scripts" && unset CLAUDE_PLUGIN_ROOT && PATH=".:$gt/bin:/usr/bin:/bin" STRK_CALLER= /bin/sh "$s" 2>/dev/null; echo "x$?")
  [ "$o" = "$exp_main" ] || red "session-start run as $s with CLAUDE_PLUGIN_ROOT unset must print the rule, then the state, and exit 0; got: $(printf '%s' "$o" | tail -c 200)"
  [ -z "$(ran)" ] || red "session-start run as $s with CLAUDE_PLUGIN_ROOT unset ran a planted tool: $(ran)"
done
for s in ./pre-tool-use.sh pre-tool-use.sh; do
  rm -f "$pg"/ran-*
  o=$(cd "$pl/scripts" && unset CLAUDE_PLUGIN_ROOT && printf '{"tool_name":"Bash","tool_input":{"command":"strk list"}}' | PATH=".:$gt/bin:/usr/bin:/bin" /bin/sh "$s" 2>/dev/null; echo "x$?")
  [ "$o" = "x0" ] || red "the dispatcher run as $s with CLAUDE_PLUGIN_ROOT unset must pass a strk command on a green gate; got: $o"
  [ -z "$(ran)" ] || red "the dispatcher run as $s with CLAUDE_PLUGIN_ROOT unset ran a planted tool: $(ran)"
done
# every hook command starts /bin/sh
python3 - <<'PY' || red "every hook command of hooks.json and the fragment must start with /bin/sh"
import json, sys
cmds = []
for path in ("plugin/hooks/hooks.json", "plugin/skills/init-tracker/settings-fragment.json"):
    for ev, groups in json.load(open(path))["hooks"].items():
        for g in groups:
            for h in g["hooks"]:
                cmds.append((path, ev, h["command"]))
bad = [c for c in cmds if not c[2].startswith("/bin/sh ")]
for c in bad:
    print("check-plugin: hook command does not start with /bin/sh:", c[0], c[1], c[2][:60], file=sys.stderr)
sys.exit(1 if bad else 0)
PY
# Besides 12,000 short lines the file holds one line of 20,000 characters, a
# string of 10,000 escaped quotes: the long line and the run of escaped
# quotes the scan's own comment names as the inputs it must stay linear in.
# the settings scan is linear: a 600 KB file carrying the member defers within
# 3 seconds. The linear scan takes about 0.07 s on it and the earlier
# quadratic form about 10.5 s (2026-10-09); a 10-second bound read in whole
# seconds let the quadratic form pass now and then, so the bound sits well
# between the two.
awk 'BEGIN { print "{\"permissions\":{\"allow\":["; for (i = 0; i < 12000; i++) printf "    %s\"Bash(strk show-%d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx*)\"\n", (i ? "," : ""), i
  printf "    ,\"Bash(echo "; for (i = 0; i < 10000; i++) printf "%s", "\\\""; print ")\""
  print "]},\"hooks\":{\"SessionStart\":[{\"hooks\":[{\"type\":\"command\",\"command\":\"sh -c '"'"'strk prime'"'"'\"}]}]}}" }' > "$pg/.claude/settings.json"
[ "$(wc -c < "$pg/.claude/settings.json")" -ge 600000 ] || red "the big settings fixture is smaller than 600 KB: $(wc -c < "$pg/.claude/settings.json")"
t0=$(date +%s)
o=$(cd "$pg" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin STRK_CALLER= /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null; echo "x$?")
t1=$(date +%s)
[ "$o" = "$(rule_text; echo x0)" ] || red "session-start must defer to the member a 600 KB settings file carries and print the rule alone; got: $(printf '%s' "$o" | tail -c 200)"
[ $((t1 - t0)) -le 3 ] || red "session-start took $((t1 - t0)) s over a 600 KB settings file; the scan must be linear (hook timeout 20 s)"
rm -f "$pg/.claude/settings.json"
# Every strk call the hook scripts made above, through the version gate and
# the session script alike, carried STRK_CALLER=hook (task #484).
[ -s "$f/calls" ] || red "the fake strk logged no call; the caller-mark check measured nothing"
# The gate's own direct shim calls stand for an agent's and carry the mark
# harness, so they are left out.
unmarked=$(grep -v -e ' hook$' -e ' harness$' "$f/calls" | sort -u | head -n 3)
[ -z "$unmarked" ] || red "every strk call a hook script makes must carry STRK_CALLER=hook; unmarked: $unmarked"
# the "reports no version" notice: a version line that fails the character test
printf '#!/bin/sh\ncase $1 in --version) echo "strk ??? what";; esac\nexit 0\n' > "$gt/bin/strk"; chmod +x "$gt/bin/strk"
o=$(cd "$gt/repo" && CLAUDE_PLUGIN_ROOT=$root/plugin PATH=$gt/bin:/usr/bin:/bin /bin/sh "$root/plugin/scripts/session-start.sh" 2>/dev/null | head -n 1)
[ "$o" = "strk on PATH reports no version; the plugin's version pin ($pin) is not enforced." ] || red "session-start with a version line failing the character test must print the 'reports no version' notice first; got: $o"
[ "$(dispatch "$gt/repo" 'git status')" = 0 ] || red "a binary whose version line fails the character test is unstamped and must pass"

# 8. claude plugin validate --strict
if command -v claude >/dev/null 2>&1; then
  claude plugin validate --strict . </dev/null >/dev/null 2>&1 || red "claude plugin validate --strict . failed"
  claude plugin validate --strict plugin </dev/null >/dev/null 2>&1 || red "claude plugin validate --strict plugin failed"
  [ "$fail" = 1 ] || echo "check-plugin: claude plugin validate --strict passed over the marketplace root and plugin/"
else
  echo "check-plugin: NOT run — claude plugin validate --strict (the claude CLI is not on PATH; CI installs it and runs this step)"
fi

[ "$fail" = 0 ] || exit 1
echo "check-plugin: manifests, shim, session-start, skill descriptions, version gate, PATH guard OK"
