#!/bin/sh
# Red fixture for the release-version gate - section 16's standing rule that
# a gate which cannot fail is decoration. It builds a scratch tree with its
# own manifest and fake strk binaries, expects identity to exit 0 and each
# disagreement to exit 1 naming it. No tracked file is read, written or
# diffed.
set -eu
gate="$(cd "$(dirname "$0")" && pwd)/check-release-version.sh"
[ -f "$gate" ] || { echo "check-release-version-fixture: $gate not found" >&2; exit 1; }
fail() { echo "check-release-version-fixture: FAILED - $*" >&2; exit 1; }
work=$(mktemp -d "${TMPDIR:-/tmp}/check-release-version.XXXXXX")
trap 'rm -rf "$work"' EXIT INT TERM
mkdir -p "$work/plugin/.claude-plugin"
manifest() { printf '{"name": "selftracked", "version": "%s"}\n' "$1" >"$work/plugin/.claude-plugin/plugin.json"; }
fake() { printf '#!/bin/sh\necho "%s"\n' "$1" >"$work/strk"; chmod +x "$work/strk"; }
run() { (cd "$work" && sh "$gate" "$@" 2>&1); }

manifest 0.1.0; fake "strk 0.1.0"
out=$(run v0.1.0 "$work/strk") || fail "identity must exit 0:
$out"
manifest 0.1.0-rc.1; fake "strk 0.1.0-rc.1"
out=$(run v0.1.0-rc.1 "$work/strk") || fail "an rc identity must exit 0:
$out"

red() { # red LABEL WANT-SUBSTRING ARGS... - the gate must exit 1 printing WANT
  label=$1 want=$2; shift 2
  set +e; out=$(run "$@"); rc=$?; set -e
  [ "$rc" -eq 1 ] || fail "'$label' exited $rc, want 1:
$out"
  printf '%s\n' "$out" | grep -qF "$want" || fail "'$label' did not name '$want':
$out"
}
manifest 0.1.0; fake "strk 0.1.0"
red "manifest behind the tag" "plugin.json version is 0.1.0" v0.1.1 "$work/strk"
manifest 0.1.1; fake "strk 0.0.0-dev"
red "an unstamped binary" "prints 'strk 0.0.0-dev'" v0.1.1 "$work/strk"
fake "strk 0.1.0"
red "a binary stamped with another release" "prints 'strk 0.1.0'" v0.1.1 "$work/strk"
red "a tag that is not release-shaped" "not release-shaped" v0.1 "$work/strk"
red "a missing binary" "not found" v0.1.1 "$work/absent"
set +e; out=$(run v0.1.1); rc=$?; set -e
[ "$rc" -eq 2 ] || fail "a missing argument exited $rc, want 2:
$out"
echo "check-release-version-fixture: ok - identity passes, five disagreements refused, usage exits 2"
