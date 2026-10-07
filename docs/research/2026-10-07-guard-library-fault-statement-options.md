# The PATH-guard library's fault branch — options

Date: 2026-10-07. Facts checked at commit `0c3831f`. A fork raised by the
closing round of story S4 and frozen to the tracker: what the plugin's
scripts do, and what the specification says they do, when the PATH-guard
library cannot be sourced is a sentence no ratified text decides.

## The fact

- `plugin/scripts/session-start.sh:30` and `plugin/scripts/pre-tool-use.sh:17`:
  `( . "$root/scripts/path-guard.sh" ) >/dev/null 2>&1 || exit 0` — a
  missing or faulty library ends the script silently, exit 0. For the
  session script that skips the rule text, the state and the version
  gate; for the dispatcher it skips the gate check.
- `plugin/scripts/strk-shim:24-30`: the same fault prints the install
  line, "no strk binary on PATH; run /selftracked:init-tracker and take
  stage 3 (Binary) …", although a binary may be installed; the comment
  calls this failing open "the way a missing binary does".
- `docs/v0-spec.md:4960-4962` (§11.1, applied by
  `hook-commands-rebuild-their-path`, its proposal at `:68`) states the
  silent exit for the GATE's library only: "when the gate's library cannot
  be sourced or defines no gate it prints nothing and exits 0". No
  sentence of the specification or the READMEs names the guard library's
  fault (a grep for `path-guard|guard_path|guard library` over them
  returns nothing).
- The hook-commands proposal's ruling covers the guard and the gate
  library's fault; it does not decide the guard library's own fault or
  the shim's message for it. A first draft that wrote both was found
  unruled by an independent verifier.

## Options

(a) Spec only: §11.1 gains "and when the PATH-guard library cannot be
    sourced the script prints nothing and exits 0, as for the gate's
    library" beside the existing clause; the shim's comment-level claim
    is stated in §11.4. Code unchanged. Cost: two sentences.
(b) (a) plus the shim names the cause: a guard-library fault prints
    "selftracked: the plugin's PATH guard could not be loaded; reinstall
    the plugin. Command skipped." instead of the install line. Cost: one
    message, one check-plugin case.
(c) The session script prints one stderr line naming the guard fault
    instead of exiting silently. Cost: the SessionStart hook is
    plain-text and silent in an untracked repository by ruling; a line
    there touches that contract.

## Recommendation

(b): a fault of the plugin's own file should say so, and a message that
sends the user to install a binary they have misdirects the repair; the
silence of the session script stays as §11.1 already rules for the
gate's library.
