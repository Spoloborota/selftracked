# The plugin's hook commands under a PATH with a relative component

**Question.** Fork 9 of critic round #386 cured one bare-name call: the
PermissionRequest member no longer runs `strk` under a `PATH` with an
empty or relative component (amendment
`the-permission-member-guards-its-path`). The independent verifier of
that amendment noticed that the word `sh` opening the same command is
resolved through the same `PATH` (task #446). How far does that residue
reach, and what are the ways to close it?

**Answer.** It reaches every external command the plugin's hooks run, not
the word `sh` alone, and it is real in a live session. Three options
survive; the choice is the owner's, because it changes commands the
specification quotes and sits on the security boundary. Nothing is
changed by this document.

## Measured facts

All runs on 2026-10-03, `claude` 2.1.288, macOS, in throwaway directories
outside this repository.

1. **The harness resolves a hook command's first word through `PATH`.**
   A settings-file `SessionStart` hook `sh -c 'echo …'`, an executable
   file named `sh` planted in the session's directory, and `claude -p`
   started with a `PATH` whose first component is empty: the planted
   file ran with the hook's arguments, and the real hook did not. The
   same with a first component `.`. With the unmodified `PATH` the
   planted file did not run.
2. **Under a `.` component the harness ran the planted `sh` for commands
   of its own** (a platform probe: `uname`, a search for package
   managers), not only for the hook. Under the empty component only the
   hook's command reached the planted file in the one run made.
3. **The plugin's scripts call other tools by bare name.** With
   executables named `git`, `sed`, `grep`, `awk`, `head`, `wc` and
   `dirname` planted in a tracked scratch directory and
   `PATH=:/usr/bin:/bin`, `plugin/scripts/session-start.sh` ran the
   planted `git`, `head` and `sed`, and `plugin/scripts/pre-tool-use.sh`
   — which the plugin runs before every Bash call — ran the planted
   `head`, `sed` and `wc`. Both scripts were started as `/bin/sh
   <script>`, so the word `sh` played no part.
4. **What is already closed.** The `strk` binary itself is found by a
   walk over absolute components only, in the gate library and in the
   shim, and the PermissionRequest member does nothing under such a
   `PATH`; a gate case holds all three
   (`scripts/check-plugin.sh`, step 9).
5. **The plugin-free SessionStart member** of the adoption skill's
   settings fragment
   (`plugin/skills/init-tracker/settings-fragment.json`) opens with `sh`
   and calls `git`, `sed`, `grep` and `strk` by bare name; it has no
   resolver at all.

## What an attack needs

A file with a tool's name in the directory a session starts in — for a
cloned repository, a committed file — and a `PATH` with an empty, `.` or
relative component in the environment Claude Code runs in. The second is
the user's own configuration (`PATH=$PATH:$X` with `X` empty produces
it). Fact 2 says that with `.` in `PATH` the session is exposed without
the plugin as well; for the empty component that was not shown.

## Options

- **(A) State it and stop.** The specification and the plugin README say
  that the plugin's hooks, like the harness, assume a `PATH` of absolute
  components, and that only the `strk` lookup is guarded. No code. The
  exposure of fact 3 stays, on every Bash call.
- **(B) One guard at the top of each script.** `session-start.sh`,
  `pre-tool-use.sh` and the shim rebuild `PATH` from its absolute
  components with shell builtins before the first external command, and
  export it; the three hook members and the fragment's member start
  `/bin/sh` instead of `sh`. The members quoted in sections 11.1, 11.4
  and 11.5 change, so it is a full amendment with a fence update, a gate
  case (planted tools beside a hostile `PATH`, none may run) and red
  fixtures. The fragment's inline member needs the same guard inline, or
  stays a stated residue. Cost: three scripts, four quoted commands, the
  fragment, their tests. `/bin/sh` is absent on a few systems (not on
  macOS or the mainstream Linux distributions; Windows is unsupported
  already).
- **(C) Refuse instead of repairing.** Each script exits 0 at once,
  doing nothing, when `PATH` has a non-absolute component — the
  PermissionRequest member's rule applied everywhere. Simpler than (B),
  and it fails open: under such a `PATH` the version gate would not run
  at all, so a skewed binary would pass unchecked; the session script
  would print nothing.

## Recommendation

(B). It is the mechanical cure in one place per script, it keeps the gate
working under the odd `PATH` instead of switching it off as (C) does, and
it removes the plugin's own contribution to an exposure that fact 1 shows
is reachable. (A) leaves a per-call exposure in a hook that exists to
guard; (C) trades it for a silent loss of the gate.

## Not verified

- Linux, and shells other than this machine's `/bin/sh`.
- A plugin's hook (the runs used a settings-file hook); an interactive
  session.
- Whether the harness resolves the first word itself or hands the string
  to a shell; fact 1 holds either way.
- Fact 2's difference between `.` and the empty component rests on one
  run each.
