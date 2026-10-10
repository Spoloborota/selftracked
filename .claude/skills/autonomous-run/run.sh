#!/bin/sh
# run.sh - the mechanical half of the autonomous-run skill.
#
#   run.sh gates            run `make gates` once, never two at a time; record
#                           the exit code and the tree it ran on
#   run.sh fresh            exit 0 only if the last gates run was a green
#                           `make gates` AND the working tree is byte-identical
#                           to the one it ran on
#   run.sh last             print the last record and whether a run is live
#   run.sh note-status ID STATUS TEXT
#                           strk set-status that keeps the task's note: the old
#                           note, " --- ", then TEXT (never blank); exits 1
#                           if the stored note came back shorter
#
# Exit codes: 0 ok / fresh · 1 gates red · 2 usage · 3 stale or no record ·
#             4 the tree changed while gates ran (result void) · 5 a run is live
# State: ${TMPDIR}/autorun-<repo>/ (lock, gates.log, last). Writes nothing in
# the repository. POSIX sh; macOS and Linux.
set -u
ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "usage: run inside a git work tree" >&2; exit 2; }
ST="${TMPDIR:-/tmp}"; ST="${ST%/}/autorun-$(basename "$ROOT")"
mkdir -p "$ST"
CMD=${AUTORUN_GATES_CMD:-make gates}   # override only to test this script

# The tracker pair is left out of the fingerprint: every write verb rewrites
# it, the cycle runs tracker verbs between the green gates and the commit, and
# the pre-commit hook re-checks the pair itself.
EXCL=":(exclude).selftracked/dump.sql :(exclude).selftracked/STATE.md"

# The pathspecs in $EXCL are split into words on purpose.
# shellcheck disable=SC2086
fp() {  # fingerprint of HEAD + tracked changes + untracked, not ignored, files
  ( cd "$ROOT" || exit 2
    git rev-parse HEAD
    git diff HEAD --binary -- . $EXCL
    git ls-files -o --exclude-standard -- . $EXCL | while IFS= read -r f; do
      printf '%s ' "$f"; shasum < "$f"; done
  ) | shasum | cut -c1-16
}

# A lock is live while its pid runs. A lock with no pid yet is a run that is
# still writing it, unless it is older than a minute.
live() {
  [ -d "$ST/lock" ] || return 1
  if [ -f "$ST/lock/pid" ]; then kill -0 "$(cat "$ST/lock/pid")" 2>/dev/null; return; fi
  [ -n "$(find "$ST/lock" -prune -mmin -1)" ]
}

case "${1:-}" in
gates)
  if ! mkdir "$ST/lock" 2>/dev/null; then
    if live; then echo "LIVE a gates run is in progress (pid $(cat "$ST/lock/pid" 2>/dev/null))"; exit 5; fi
    rm -rf "$ST/lock"; mkdir "$ST/lock" || exit 5          # stale lock of a dead run
  fi
  echo $$ > "$ST/lock/pid"
  trap 'rm -rf "$ST/lock"' EXIT INT TERM
  before=$(fp); start=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  ( cd "$ROOT" && $CMD ) > "$ST/gates.log" 2>&1; rc=$?
  after=$(fp); end=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  printf 'exit=%s tree=%s tree_after=%s head=%s start=%s end=%s cmd=%s\n' \
    "$rc" "$before" "$after" "$(git -C "$ROOT" rev-parse --short=12 HEAD)" "$start" "$end" \
    "$(printf '%s' "$CMD" | tr ' ' '_')" > "$ST/last"
  cat "$ST/last"; tail -3 "$ST/gates.log"
  [ "$before" = "$after" ] || { echo "VOID the tree changed while gates ran"; exit 4; }
  [ "$rc" -eq 0 ] && { echo "GREEN"; exit 0; }
  echo "RED log: $ST/gates.log"; exit 1 ;;
fresh)
  [ -f "$ST/last" ] || { echo "STALE no gates record"; exit 3; }
  live && { echo "LIVE a gates run is in progress"; exit 5; }
  # The record is one line of space-separated key=value fields.
  # shellcheck disable=SC2046
  set -- $(cat "$ST/last")
  rc=${1#exit=}; tree=${2#tree=}; after=${3#tree_after=}; cmd=${7:-}
  want="cmd=$(printf '%s' "$CMD" | tr ' ' '_')"
  [ "$cmd" = "$want" ] || { echo "STALE the last run was not $CMD (${cmd:-no cmd})"; exit 3; }
  [ "$tree" = "$after" ] || { echo "STALE the last run was void"; exit 3; }
  [ "$rc" = 0 ] || { echo "RED the last run exited $rc"; exit 1; }
  [ "$(fp)" = "$tree" ] || { echo "STALE the tree changed since the last green run"; exit 3; }
  echo "FRESH $(cat "$ST/last")"; exit 0 ;;
last)
  if live; then echo "LIVE pid $(cat "$ST/lock/pid")"; fi
  if [ -f "$ST/last" ]; then cat "$ST/last"; else echo "no record"; fi
  exit 0 ;;
note-status)
  [ $# -eq 4 ] || { echo "usage: run.sh note-status ID STATUS TEXT" >&2; exit 2; }
  case $4 in *[![:space:]]*) ;; *) echo "usage: TEXT must not be blank" >&2; exit 2 ;; esac
  get() { strk show "$1" --json | python3 -I -c 'import json,sys;print(json.load(sys.stdin).get("note") or "")'; }
  old=$(get "$2") || exit 2
  if [ -n "$old" ]; then new="$old --- $4"; else new="$4"; fi
  strk set-status "$2" "$3" --note "$new" >/dev/null || exit 1
  now=$(get "$2")
  [ "${#now}" -ge "${#old}" ] || { echo "NOTE SHRANK #$2: ${#old} -> ${#now}"; exit 1; }
  echo "#$2 $3 note ${#old} -> ${#now}"; exit 0 ;;
*) sed -n '2,17p' "$0"; exit 2 ;;
esac
