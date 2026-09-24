# M-I runs before implementation — resolving the apparent contradiction

Date: 2026-09-24. Epic `telemetry`, story S8, task #340 ("Interactive
measurement M-I for the S8 correlation hook, run by hand before S8's
implementation"). Owner ruling #339 (2026-09-17) requires M-I to be run
by hand before implementation, and a failure reopens the injection
choice. This document resolves the apparent contradiction between that
ruling and M-I's own definition text, and hands the owner a
self-contained kit to run it. Repository citations were read at HEAD
`79352ca`. It proposes no amendment text.

## 1. The apparent contradiction

M-I's definition
(`docs/research/2026-09-17-s8-injection-mechanism.md:372-381`) sits
under a section header whose intro line reads:

> "All in a throwaway git repository with the implementing build on
> `PATH` as `strk`, the hook subverb installed from the scaffold
> template, and the correlation switch on."
> (`docs/research/2026-09-17-s8-injection-mechanism.md:368-370`)

Read literally, that presupposes S8's implementation already exists.
But section 7.1, dated the same day, says:

> "Four of the five were run the same day in a throwaway repository, in
> print mode, with a stub standing in for `strk` on `PATH`, rules passed
> by `--allowedTools` or `--settings`, and every logged id reduced to a
> 12-hex digest."
> (`docs/research/2026-09-17-s8-injection-mechanism.md:408-411`)

and "M-I: not run. It needs an interactive session."
(`:428`) — not "it needs the real binary". So on 2026-09-17, before any
implementation existed, four of the five measurements in the same
section — including M-C, the load-bearing concurrency property — were
already run against a stub, and the only reason M-I specifically did
not run was the lack of an interactive session, never the lack of a
real `strk`.

Confirming that nothing has changed since: the tree at HEAD `79352ca`
still has no `telemetry hook` subverb and no `--x-corr` handling
anywhere (`grep -rn "x-corr\|telemetry hook" internal/` returns
nothing; `internal/cli/` has no `hook.go`). S8 is unimplemented today,
exactly as it was on 2026-09-17.

**Verdict: the intro line at `:368-370` describes the full
production-realistic configuration the recommendation ultimately needs
validated against (real binary, real subverb, real switch) — it is
aspirational, not a precondition for running M-I now.** Section 7.1 is
the established precedent that this same battery of measurements is run
against a stub while the implementation does not exist yet, and nothing
in M-I's own three steps needs more than that same substitution.

## 2. What M-I actually tests

M-I's three steps
(`docs/research/2026-09-17-s8-injection-mechanism.md:372-381`):

1. `Bash(strk list)` (exact rule) → run `strk list`. Expected: a prompt
   whose text shows the injected flag; after approval, one journal row
   carrying the correlation group.
2. `Bash(strk list *)` (wildcard rule) → same. Expected: no prompt, one
   correlated row.
3. No rule, "Yes, and don't ask again". Expected: the saved rule has
   the prefix form. Record the saved text.

All three check **Claude Code's own permission-rule matcher and
permission-dialog behaviour** on a command text a PreToolUse hook has
rewritten via `updatedInput` — specifically:
- whether an exact-match allow rule (`Bash(strk list)`) stops matching
  the rewritten text and produces an interactive prompt, and whether
  that prompt's displayed text includes the inserted flag;
- whether a wildcard rule (`Bash(strk list *)`) keeps matching
  (permissions page, "Wildcard patterns": a rule matches "everything
  before the first `*` as written" — already the basis for the
  print-mode result at options `:256-259`,
  `docs/research/2026-09-17-s8-correlation-options.md`);
- what rule text the permission dialog's "always allow" option
  persists to `.claude/settings.local.json` when it wrote the approval
  itself (scope table,
  `docs/research/2026-09-03-plugin-mechanics-doc-quotes.md:103`);
- whether the PermissionRequest observer's `systemMessage` reaches the
  user interactively (already known **not** to surface in print mode:
  `docs/research/2026-09-17-s8-injection-mechanism.md:424-425`, "The
  hook's `systemMessage` appeared nowhere in the print-mode output").

None of this depends on:
- the correctness of digest computation beyond "produces a
  distinguishable 12-hex value" — the harness does not interpret the
  flag's contents, only whether the command text as a whole still
  matches a rule;
- the real subverb's verb-registry lookup, help-page exclusion,
  `cmd.flags`/`cmd.argv` stripping
  (`docs/research/2026-09-17-s8-correlation-options.md:239-247`) — those
  are `strk`-internal concerns, invisible to Claude Code's permission
  matcher, which only ever sees the rewritten command string;
- the skew guard (measurement M-P, already run and passed in the
  single-`PATH` case, `docs/research/2026-09-17-s8-injection-mechanism.md:417-419`);
- concurrent subagents (measurement M-C, already passed against a stub,
  `:413-416`) — M-I's three steps are single-turn, single-agent by
  construction.

The clean batch in the options document already established the same
insertion recipe (append right after positionals, before the caller's
flags) against a **non-`strk` placeholder command `<cmd>` on `PATH`**,
in print mode, with rules passed via `--allowedTools`/`--settings`
rather than the real hook subverb
(`docs/research/2026-09-17-s8-correlation-options.md:120-135`), and
found exactly the wildcard-keeps/exact-breaks split M-I step 1/2 are
designed to confirm interactively. M-I is the interactive twin of that
same batch, not a different kind of check.

**No M-I step genuinely needs the real implementation.** A prototype
PreToolUse hook that performs the documented D-mid rewrite verbatim,
paired with a stub `strk` that accepts and logs any argv, is faithful
for all three steps, exactly as a stub already stood in for M-C/M-P/M-T
and the print-mode half of M-R on 2026-09-17.

## 3. Verdict

**DISSOLVED.** The apparent contradiction is an aspirational
description (`:368-370`, the ideal end-state configuration) read as a
precondition. The established practice in the same document's §7.1, and
the earlier options document's clean batch, is to substitute a stub for
the not-yet-built binary and hook subverb for this exact battery of
measurements. M-I checks only Claude Code's harness behaviour
(permission matching, prompt text, saved-rule form, `systemMessage`
delivery) against a rewritten command — properties that do not depend
on `strk`'s own internals. M-I can and should be run before
implementation, as ruled, using a stub kit. Owner ruling #339 stands
unmodified; task #340 can proceed with the kit below.

## 4. The kit

A throwaway kit outside the repository (not tracked, not part of this
change) reproduces the D-mid rewrite from the ratified proposal's new
§11.4 (`openspec/changes/the-journal-record-carries-correlation/proposal.md:176-224`,
the hook JSON at `:179-180` and the flag form
`--x-corr=call=…,turn=…,agent=…,role=…,role_key=…` at `:198-200`) and
the digest form from `internal/telemetry/detect.go:118-125`
(`digest12` = truncated SHA-256 hex).

It contains:
- `setup.sh` — creates three throwaway git repos,
  `workspace-step1/2/3`, one per M-I step, each with its own
  `.claude/settings.json` (hooks identical across all three; only the
  `permissions.allow` rule differs: `["Bash(strk list)"]`,
  `["Bash(strk list *)"]`, `[]`).
- `bin/strk` — a POSIX `sh` stub: accepts any argv, appends a line to
  `argv.log` in the current directory (the workspace), and exits 0. It
  is not a real build; the owner must put its directory first on `PATH`
  before launching `claude`.
- `hooks/pretooluse.py` — reproduces the D-mid rewrite for the single
  recognized call `strk list`: strips any caller-typed `--x-corr=`,
  inserts `--x-corr=call=<digest12>,turn=<digest12>,agent=<digest12>,role=<main|subagent>`
  right after the positionals and before the caller's own flags, and
  emits `{"hookSpecificOutput": {"hookEventName": "PreToolUse",
  "updatedInput": {...}}}` with no `permissionDecision`. Any command
  that is not exactly `strk list` (plus optional caller flags), or
  carries a shell separator/pipe/substitution/redirection, is left
  untouched. Any exception is swallowed and nothing is printed
  (fail-open), matching the proposal's own fault posture.
- `hooks/permissionrequest.py` — counts a rewritten call
  (`--x-corr=` present in `tool_input.command`) into
  `permission-requests.count`, and returns only a `systemMessage`,
  never a decision.
- `RUN.md` — the exact three-step procedure, what to look for at each
  step, and a results template (prompt shown yes/no with its text,
  saved rule text, whether `argv.log` gained a correlated line,
  `permission-requests.count`, whether the `systemMessage` was shown).

### What was and was not run

`setup.sh` was run once; it created the three workspaces and valid
`.claude/settings.json` files (`permissions.allow` confirmed to hold
exactly the intended three forms). Both hook scripts were smoke-tested
directly (piping synthetic PreToolUse/PermissionRequest JSON on stdin,
not through a live `claude` session):
- a simple `strk list` from a main-agent-shaped payload produced the
  expected rewritten command with three digest12 fields and `role=main`;
- a subagent-shaped payload (`agent_id` present) with a caller flag
  (`strk list --json`) inserted the flag before `--json` and set
  `role=subagent`;
- a caller-typed stale `--x-corr=...` was stripped and replaced;
- a compound command (`strk list && echo hi`) and a non-Bash tool call
  were both left untouched (no stdout, matching "leaves alone what it
  cannot resolve");
- the PermissionRequest hook counted exactly one rewritten call, did
  not count an unrewritten one, and returned the expected
  `systemMessage`;
- the stub `strk` logged the received argv to `argv.log` in its
  current directory.

No interactive `claude` session was launched, and no `claude -p`
print-mode smoke test was run (per the task's own instruction, that
call is skipped when unsure whether it needs a credentials prompt; it
was not attempted). Running the three interactive steps themselves —
the actual measurement M-I asks for — is the owner's hand-run step,
using `RUN.md`.

## 5. What the owner should know before running it

- Export the kit's `bin/` first on `PATH` in the shell `claude` is
  launched from, every time (`RUN.md`'s setup section); a real `strk`
  build earlier on `PATH` would silently defeat the stub.
- The prototype hook only recognizes the literal call `strk list`
  (optionally with extra caller flags after it); anything else is left
  untouched by design, so the three steps must ask for exactly
  `strk list`.
- Step 3's saved-rule check reads `.claude/settings.local.json` inside
  that workspace after choosing "always allow" — this file is
  per-workspace and gitignored by Claude Code's own convention, not by
  anything this kit adds.
- A failure at any step (prompt hides the flag, an unexpected rule form
  saved, wildcard rule still prompts, `systemMessage` not shown) is the
  trigger named in owner ruling #339: it reopens the injection choice
  toward M7, per
  `docs/research/2026-09-17-s8-injection-mechanism.md:248-252` ("the
  choice flips when ... Measurement M-I shows the interactive rewrite
  misbehaving").
