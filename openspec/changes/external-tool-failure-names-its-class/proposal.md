# Change: an external tool's failure names its exit class — could-not-run is infrastructure, ran-and-rejected is a refusal

Status: **accepted** · raised 2026-08-10 by task #111 (`stale`: a git
subprocess that could not run exits 1 instead of 2; filed by the phase-2
second-pass divergence audit, epic `stabilization`, story S5) · review tier
FULL (plan §5) · accepted by delegated ruling under the PO #139 autonomous
regime 2026-08-10, overridable until push · applied to the spec the same day

## Proposal

Target: docs/v0-spec.md §6.1's exit-code bullet. Delta, one sentence:
state that a tool the run shells out to classifies by **whether it ran**.
A tool that could not be executed at all — absent from `PATH`, or present
and not executable — is an environment/infrastructure failure at exit
**2**, because nothing was denied and the verb produced no answer; a tool
that RAN and rejected the request is an ordinary refusal at exit **1**,
carrying the tool's own diagnostic.

Why the sentence is needed rather than only the code fix: §6.1 defines
exit 1 as "understood and correctly denied" and exit 2 as
environment/infrastructure, and names neither side for a subprocess. The
shipped `stale` returned every git error through the refusal constructor
(internal/verb/stale.go:88-96), so a machine without git reported a clean
refusal for a question it never asked — the masquerade
internal/cli/exitmap.go's own comment forbids ("an unexplained failure
must not masquerade as a clean refusal"). But the opposite blanket
re-class would be wrong too: git meeting an unborn `HEAD` or a revision
the caller named and git does not know is a request understood and
correctly denied, defensible against §6.1's own exit-1 example (linking a
nonexistent file). #111's note names that boundary as the thing to settle
with the fix, and neither §6.1 nor the `stale` catalog row (§6.2) said
which side it falls on — so a code fix alone would leave the same silence
for the next verb that shells out (`verify`'s R5 and R11 already do).

Written at the class rather than at `stale`: a convention stated as one
verb's fix is one the next door does not inherit — the reason §6.1 already
gives for the constraint-refusal message rule.

The `stale` catalog row (§6.2) needs no touch-up under this delta and is
deliberately left alone: it describes what the verb computes, and the
general §6.1 sentence now covers both halves of its git subprocess without
the row restating them.

## Evidence anchor

internal/verb/stale.go:88-96 (opened this run, before the fix):
`out, err := exec.CommandContext(ctx, "git", args...).Output()` followed by
a single `return nil, refuse("git", "git %s failed%s", …)` for every error
— the `*exec.ExitError` test governed only whether stderr was appended to
the message, never the exit class. `refuse` sets `Status: refusal`
(internal/verb/tasks.go:72-74; `refusal = 1` at
internal/verb/pipeline.go:33) and `classify` passes that status through
verbatim (internal/cli/exitmap.go:32-34). The exit-2 tier was already live
in the same function — the leading-dash `--since` guard returns
`cli.Usage` (internal/cli/cli.go:172-174, `Status: exitInfra`) — and simply
was not routed to. Empirical, 2026-08-10, sandboxed testscript run: with
`git` removed from `PATH`, `selftracked stale` exited **1** with
`{"error":{"code":"git","message":"git diff --name-only HEAD failed"}}` —
no stderr detail, because there was no process to produce any.
