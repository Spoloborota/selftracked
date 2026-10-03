#!/bin/sh
# Binary-name gate — docs/v0-spec.md section 16, amendment
# openspec/changes/the-old-binary-name-is-gated/ (task #320).
#
# The binary was renamed to strk (section 6.1, amendments
# the-binary-is-named-strk and the-env-vars-follow-the-binary-rename): strk is
# the only name an invocation, usage string, version string, hook, generated
# document or example uses, while `selftracked` keeps every non-invocation use —
# the project's name, the module path, the .selftracked/ directory, the
# SELFTRACKED_* variables, the plugin's name. Only a sweep typed into one critic
# round's contract guarded the rename; this gate makes the sweep mechanical.
#
# What is refused is the OLD NAME IN AN INVOCATION SHAPE: the old name (bare,
# after `./` or with `.exe`), then whitespace, optional `--flag` or
# `--flag=value` words and a verb of section 6.2 (or `--version` or `--json`
# alone), in prose, in a code span or on a command line alike; and an `exec`
# of the old name, the old name under bin/, or the old package path
# cmd/selftracked, alone or with a path below it. Prose that
# names the project, the directory or a variable does not match, so the
# allowlist is the ratified sentence itself and not a list of files — plus one
# short list of VERBATIM LINES, scripts/check-binary-name-allow.txt, for the
# pre-rename invocations a living document quotes as its own history
# (docs/v0-spec.md's revision entries); an entry is a path, a tab and the line
# text, and a hit is dropped only when both match, so the same text in another
# file is not covered. Two verbs are left off the list because the same word is a
# noun the sentence keeps: `dump` — the dump header `-- selftracked dump …`
# (section 8.5's format, where `selftracked` is the project) and "a selftracked
# dump" in prose — and `gate` — "the selftracked gate" in section 9's prose;
# `strk gate` runs only inside the generated hooks, which the hook fence holds
# to section 9 verbatim, and an old-name `dump` invocation is the one shape
# this gate knowingly lets through, as is a
# prose phrase such as "the selftracked list" that happens to pair the name
# with a verb — such a line is reworded, the gate being the stricter side.
# Tracked files that quote the past on purpose are left out by name: dated
# evidence under docs/research/ and docs/stage-openings/, proposals under
# openspec/changes/ (their Before blocks), the accepted decision records under
# docs/decisions/ (immutable once accepted), the frozen
# docs/v0-execution-plan.md, the bootstrap corpus docs/v0-bootstrap-corpus.json,
# and the tracker's own data (.selftracked/dump.sql, STATE.md); this script,
# its fixture and the allow file carry the pattern and are left out too.
#
# Usage:
#   check-binary-name.sh          sweep the tracked files of this repository
#   check-binary-name.sh ROOT     sweep every regular file under ROOT (the
#                                 fixture's scratch tree)
#
# Exits 0 when nothing matches, 1 naming every match as file:line:text.
set -eu

verbs='init|verify|prime|list|show|log|create|edit|set-status|park|unpark|rel|link|unlink|epic|story|criteria|worklog|paths|config|load|state|import|stale|ready|reopen|telemetry|help|version'
pattern="(^|[^-./A-Za-z0-9_])(\./)?selftracked(\.exe)?[[:space:]]+(--[a-z-]+(=[^[:space:]]*)?[[:space:]]+)*($verbs|--version|--json)([^-A-Za-z0-9_]|\$)|(^|[^-A-Za-z0-9_])(exec[[:space:]]+selftracked|bin/selftracked)([^-A-Za-z0-9_/]|\$)|(^|[^-A-Za-z0-9_])cmd/selftracked([^-A-Za-z0-9_]|\$)"
# Resolved before the ROOT branch changes directory.
allow="$(cd "$(dirname "$0")" && pwd -P)/check-binary-name-allow.txt"

if [ "$#" -ge 1 ]; then
  root=$1
  [ -n "$root" ] && [ -d "$root" ] || {
    echo "check-binary-name: ROOT '$root' is not a directory" >&2
    exit 1
  }
  files=$(cd "$root" && find . -type f | sed 's|^\./||' | sort)
  cd "$root"
else
  files=$(git ls-files | grep -v -e '^docs/research/' -e '^docs/stage-openings/' \
    -e '^openspec/changes/' -e '^docs/decisions/' -e '^docs/v0-execution-plan\.md$' \
    -e '^docs/v0-bootstrap-corpus\.json$' \
    -e '^\.selftracked/dump\.sql$' -e '^STATE\.md$' \
    -e '^scripts/check-binary-name\.sh$' -e '^scripts/check-binary-name-fixture\.sh$' \
    -e '^scripts/check-binary-name-allow\.txt$')
fi

[ -n "$files" ] || {
  echo "check-binary-name: no files to sweep" >&2
  exit 1
}

# -I skips binary files; -H prints the file even for a single operand; the
# file list is fed through xargs so a tree of any size is swept.
hits=$(printf '%s\n' "$files" | tr '\n' '\0' | xargs -0 grep -nHIE -- "$pattern" 2>/dev/null || true)
# Drop a hit whose path and whole line text form an entry of the allow file.
tab=$(printf '\t')
if [ -n "$hits" ] && [ -f "$allow" ]; then
  hits=$(printf '%s\n' "$hits" | while IFS= read -r hit; do
    file=${hit%%:*}; text=${hit#*:}; text=${text#*:}
    if grep -v '^#' "$allow" | grep -qxF -- "$file$tab$text"; then continue; fi
    printf '%s\n' "$hit"
  done)
fi
count=$(printf '%s\n' "$files" | grep -c .)
if [ -n "$hits" ]; then
  echo "check-binary-name: the old binary name appears as an invoked command:" >&2
  printf '%s\n' "$hits" >&2
  echo "  the binary is strk (spec section 6.1); selftracked keeps only its non-invocation uses" >&2
  exit 1
fi
echo "check-binary-name: $count files swept, the old binary name invokes nothing"
