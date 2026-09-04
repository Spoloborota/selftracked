# Change: the `--since` leading-dash guard is stated, and ADR-0001's class 1 covers caller-supplied values

Status: **accepted** · raised 2026-08-09 by the owner's ruling on task #91
(the guard is a deliberate defensive decision, not an accident) and drafted
2026-08-10 as task #125 (epic `hardening`) · security-class, reserved to the
owner by rule 6 of the former `.claude/rules/critic-protocol.md` (retired
2026-08-13; the reservation now stands in the owner's critic-ledger rules) ·
**ratified by the owner
2026-08-10 (chat): the WIDE class-1 formulation is chosen** — any value the
verb did not itself compose, repository- or caller-supplied, reaching a git
subprocess as an option — with the site sweep filed as its own task so the
general rule is verified against every git-argv site · review tier FULL
(plan §5, D-EP7) · applied to the spec and the ADR the same day; the
directory was renamed from `verify-since-guard-is-stated` at acceptance, as
the naming note requires

**A naming note for the ratifying reader:** the guard is on **`stale
--since`**. `--since` is declared on exactly one sub — `internal/verb/stale.go`,
the `stale` catalog entry — and on no other verb; `verify` has no such flag.
The directory name this proposal was filed under said `verify`; it was
renamed to `stale-since-guard-is-stated` at acceptance.

## Proposal

Target: `docs/v0-spec.md` §6.2's `stale` row, and `docs/decisions/ADR-0001`'s
Decision section (its numbered in-scope class 1). No code change: the guard
already ships and the exits already match. This proposal RATIFIES what is
there, so that a later reader — or a later reviewer applying the standing
security lens — meets a stated rule instead of an unexplained refusal.

`stale --since REF` passes its value to `git diff --name-only <REF>`. A value
beginning with `-` would reach git as an OPTION rather than as a revision,
and `git diff` accepts `--output=PATH`, which writes a file at a path the
caller chose. `internal/verb/stale.go`'s `gitChanged` therefore refuses a
leading-dash `--since` **before the subprocess is built**, with the §6.1
`usage` code at exit **2** — the class §6.1 already reserves for a flag value
no invocation of the verb could make valid, and which §6.1's own text already
cites this guard as an instance of.

Two facts about the guard, verified by running the shipped binary
(2026-08-10): both flag syntaxes reach it — `--since=--output=/tmp/pwn` and
`--since -x` each refuse with `{"code":"usage"}` at exit 2 — and no revision
is lost to it, because git itself refuses a branch or tag whose name starts
with `-`.

## Delta

**§6.2's `stale` row** gains one sentence: `--since` refuses a value
beginning with `-` **before git runs**, as a `usage` refusal at exit 2, under
either flag syntax; the motive is that such a value would reach `git diff` as
an option rather than as a revision, and `--output=PATH` is a
file-writing sink. No revision has that shape, so the guard costs no
legitimate input.

**ADR-0001's class 1** is widened from *repository-supplied* values to
*caller-supplied* ones. Its Decision section today reads:

> 1. Repository-supplied values reaching a `git` subprocess as an **option**
>    rather than as data (argument injection).

The `--since` sink is argv, not repository state, and the ADR's in-scope test
— "reachable from verbs an operator runs *without* electing to execute
repository state" — is satisfied by argv at least as plainly as by the path
dictionary. The class becomes: **any** value the verb did not itself compose
— repository-supplied or caller-supplied — reaching a `git` subprocess as an
option rather than as data.

That extension is what makes the guard a rule instead of a one-off. The
repository already applies it in both directions elsewhere: `paths move`
passes its roots after a `--` terminator precisely because a loaded dump can
supply a leading-dash root.

## What this does NOT propose

**No change to the containment decision.** ADR-0001's refusal to defend the
filesystem layout of a repository against itself stands untouched. Class 1 is
being read at its stated width, not traded for the symlink class the ADR
declines.

**No new refusal, and no code.** The guard, its code token, its exit and its
message are exactly what ships. If the owner declines this proposal, the
correct consequence is a decision about the CODE — keep it unstated, or
remove it — not a silent divergence between a spec that says nothing and a
binary that refuses.

**No sweep of the other subprocess sites.** `criteria check` executes shell
commands from repository state by design (§14 and ADR-0001's own citation of
it), `paths move --with-files` already terminates its git argv with `--`, and
`import`'s date resolution passes matched hex tokens. Whether each of those
deserves its own stated sentence is a separate question this proposal does
not answer.

## Why it waits for the owner

Rule 6 of the former `.claude/rules/critic-protocol.md` (retired 2026-08-13;
the reservation now stands in the owner's critic-ledger rules) escalates
two classes to the owner without exception, and this is both of them: it
states a **security** posture
and it edits an **accepted ADR**. The PO #139 autonomous regime covers
delegated rulings on ordinary amendments; it does not cover revising a
decision record the owner signed.
