#!/bin/sh
# The PATH guard of the selftracked plugin (specification section 11.4,
# amendment `hook-commands-rebuild-their-path`).
#
# Sourced by the plugin's own scripts before their first external command;
# never run by the agent. Under a PATH with an empty, "." or relative
# component a bare tool name — git, sed, head, wc, grep, awk — resolves to a
# file in the working directory, which for a cloned repository is a
# committed file (measured; docs/research/2026-10-03-hook-commands-under-a-
# hostile-path.md). guard_path keeps only the components that begin with /,
# in their order, and exports the result; it uses builtins alone, so it runs
# the same under any PATH. A PATH left with no absolute component is set to
# /dev/null/no-path — an absolute component that can never resolve, since
# /dev/null is a file on every POSIX system — because an EMPTY PATH is not
# safe: bash, which is /bin/sh on macOS, searches the working directory for
# an empty PATH. Every bare command then fails with status 127, and the
# scripts' fail-open branches for a missing tool apply.
guard_path() {
  _gp_ifs_set=${IFS+set}; _gp_ifs=${IFS-}
  case $- in (*f*) _gp_f=1 ;; (*) _gp_f= ;; esac
  IFS=:; set -f
  _gp=
  for _gp_d in ${PATH-}; do
    case $_gp_d in (/*) _gp=$_gp:$_gp_d ;; esac
  done
  [ -n "$_gp_f" ] || set +f
  if [ -n "$_gp_ifs_set" ]; then IFS=$_gp_ifs; else unset IFS; fi
  PATH=${_gp#:}; [ -n "$PATH" ] || PATH=/dev/null/no-path; export PATH
  unset _gp _gp_d _gp_f _gp_ifs _gp_ifs_set
}
