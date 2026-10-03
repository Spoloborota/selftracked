#!/bin/sh
# Red fixture for the binary-name gate — docs/v0-spec.md section 16's standing
# rule that a gate which cannot fail is decoration. It builds a scratch tree,
# proves the permitted uses of the old name pass, plants each refused shape in
# turn and expects the gate to exit 1 naming the file and line; identity must
# exit 0. No tracked file is read, written or diffed.
set -eu
gate="$(dirname "$0")/check-binary-name.sh"
[ -f "$gate" ] || { echo "check-binary-name-fixture: $gate not found" >&2; exit 1; }
fail() { echo "check-binary-name-fixture: FAILED — $*" >&2; exit 1; }
work=$(mktemp -d "${TMPDIR:-/tmp}/check-binary-name.XXXXXX")
trap 'rm -rf "$work"' EXIT INT TERM
mkdir -p "$work/docs"
# The allow file is read from beside the gate; its first entry (a path, a
# tab, the line text) must pass on a scratch tree at that path and fail at
# any other, so the allowance is proven file-scoped.
entry=$(grep -v '^#' "$(dirname "$0")/check-binary-name-allow.txt" | head -1)
[ -n "$entry" ] || fail "the allow file carries no entry to prove the allowance"
allowed_path=${entry%%	*}; allowed=${entry#*	}
[ "$allowed_path" != "$entry" ] || fail "the allow file's entry carries no tab-separated path: $entry"

# Every non-invocation use the ratified sentence keeps, on one file.
cat >"$work/docs/clean.md" <<'CLEAN'
selftracked is a local-first tracker; the module is github.com/Spoloborota/selftracked.
The instance lives in .selftracked/ and the dump at .selftracked/dump.sql.
STRK_SKIP=1 and SELFTRACKED_SKIP=1 are environment variables; the plugin is selftracked@selftracked.
Run `strk prime` first; `strk verify` and `strk init --force` are verbs.
The selftracked-init skill and a selftracked.init file name no command.
-- selftracked dump schema_version=3 tasks=0 artifacts=0 is the dump header; no selftracked gate runs here.
the selftracked plugin verifies nothing here
CLEAN
mkdir -p "$work/$(dirname "$allowed_path")"
printf '%s\n' "$allowed" >"$work/$allowed_path"
out=$(sh "$gate" "$work" 2>&1) || fail "identity must exit 0:
$out"
case "$out" in *"2 files swept"*) ;; *) fail "the gate must report the files it swept; printed:
$out" ;; esac

plant() { # plant LABEL LINE — the line must turn the gate red naming docs/bad.md:1
  printf '%s\n' "$2" >"$work/docs/bad.md"
  if out=$(sh "$gate" "$work" 2>&1); then fail "'$1' did not fail the gate:
$out"; fi
  printf '%s\n' "$out" | grep -qF "docs/bad.md:1:" || fail "'$1' failed without naming docs/bad.md:1:
$out"
  rm "$work/docs/bad.md"
}
plant "the old name before a verb" 'run selftracked prime at session start'
plant "the old name before a hyphenated verb" 'then selftracked set-status 3 DONE'
plant "the old name in a code span" 'run `selftracked verify` before committing'
plant "the old name with a flag before the verb" 'selftracked --json prime'
plant "the old name with a bare flag" 'selftracked --version'
plant "the old name and more than one space" 'selftracked   verify'
plant "exec of the old name" 'exec selftracked verify'
plant "the old build path" 'use ./bin/selftracked instead'
plant "an allowed line in another file" "$allowed"
plant "the old main package" 'go build ./cmd/selftracked'
plant "the old name after ./" 'run ./selftracked verify now'
plant "the old name under an absolute bin/" 'run /usr/local/bin/selftracked init now'
plant "the old name with .exe" 'run selftracked.exe verify'
plant "the old name with a =-valued flag before the verb" 'run selftracked --db=x verify'
plant "a file of the old main package" 'see ./cmd/selftracked/main.go'
plant "the old main package's tree" 'go test ./cmd/selftracked/...'

out=$(sh "$gate" "$work" 2>&1) || fail "restoring the tree left the gate red:
$out"
echo "check-binary-name-fixture: the permitted uses and an allowed line at its own path exit 0; the old name before a verb, before a hyphenated verb, in a code span, with a flag before the verb, with a bare flag, with more than one space, after exec, as bin/, as cmd/, after ./, under an absolute bin/, with .exe, with a =-valued flag before the verb, as a path below cmd/ and the allowed line at another path each exit 1 naming the line"
