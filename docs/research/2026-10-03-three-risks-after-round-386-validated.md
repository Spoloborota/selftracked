# Three risks named after round #386: validation

**Question.** The session that held critic round #386 over story S3
(`docs/research/2026-10-03-386-critic-round-outcome.md`) named three
architectural risks outside the round's scope. On the owner's word of
2026-10-03 three fresh-context researchers validated them, one per risk,
each given the risk as a claim to attack. The key facts below were
re-checked in the main session against the cited source at
`de3d78842604`.

**Answer.** All three are real and minor; none blocks story S3. Each has
a cheap mechanical guard and none needs a specification amendment.
Risk 3 has the least slack and interacts with two of the forks the owner
decided the same day (tasks #431 and #432). Nothing is started: a risk
becomes work on the owner's word.

## Risk 1: the PATH walk exists in two scripts

**Verdict: real, minor.** The loop that finds `strk` among the absolute
components of `PATH` is written twice: `plugin/scripts/version-gate.sh:23-27`
and `plugin/scripts/strk-shim:27-31`. With the variable name normalised
the two are identical today (a `diff` of the two blocks is empty). Both
landed together in commit `16b6668`. The shim's comment names the gate; the
gate's does not name the shim; the specification quotes neither.

What follows the loop differs on purpose: the shim resolves the
candidate and skips its own copy; the gate has no such step because it
is never installed under the name `strk`.

No gate fails if one copy drifts. `scripts/check-plugin.sh` runs the
shim with an empty `PATH` and with absolute components, and tests that a
shim copy does not re-enter itself; no case puts an executable `strk`
into the working directory under a `PATH` with an empty, `.` or relative
component. A copy that began to accept such a component would pass every
gate.

The scenario needs a later edit to one copy only and an unusual `PATH`.
The gate is the stronger side (it refuses calls); the shim is a fallback.

**Options.** (A) A behaviour case in `scripts/check-plugin.sh` and its
red fixture: both the shim and the gate, run with `PATH=:/usr/bin`,
`PATH=.:/usr/bin` and a relative component, ignore a `strk` of the
working directory; optionally a comparison of the two blocks. About
twenty lines, two files, no specification text. (B) One function in the
gate library, sourced by the shim. This gives the one script whose
contract is never to fail its caller a load-time failure mode, or a
fallback that is the second copy again. (C) Leave it.
**Recommended: (A).**

Not verified: neither script was run under a hostile `PATH` in this
validation; the round's own probes did that for the gate's resolver
before the walk was copied.

## Risk 2: the plugin-free SessionStart member and the plugin's matcher

**Verdict: real, minor; the claim as first worded was partly wrong.**
The member's command is not in the skill's text: its one copy is
`plugin/skills/init-tracker/settings-fragment.json`, and the skill
points at it. The command is not ungated either: Go tests pin its
clauses and run it under `/bin/sh` (`internal/scaffold/content_test.go`,
`internal/scaffold/sessionstart_test.go`).

Two gaps remain.

1. No test feeds the fragment's real command to the plugin's session
   script and expects it to defer. The deferral test writes a synthetic
   member whose command is the bare `strk prime`
   (`scripts/check-plugin.sh:307-308`). The settings fence compares the
   specification with `plugin/hooks/hooks.json` only.
2. The matcher is a substring test: a `command` value under
   `SessionStart` that contains `strk prime`
   (`plugin/scripts/session-start.sh:72`). A member that runs a wrapper
   script, or spells the call differently, is not recognised and the
   state prints twice. In the other direction, any SessionStart command
   containing the two words silences the plugin, including one that
   prints no state or one whose `matcher` covers only `startup`; the
   scan does not read the `matcher` field.

The owner's ruling on the round's fork 5 (task #433: the plugin keeps
printing the rule and defers only the state and the guard) narrows the
harm of a false match from "no rule and no state" to "no state", and
leaves both gaps as they are.

**Options.** (A) One test: the fragment's own command, written into a
throwaway settings file, makes the session script defer. About twenty
lines beside `scripts/check-plugin.sh:307`. (B) A specification fence
quoting the fragment's command: an amendment and a long command
duplicated into the text. (C) A stricter matcher, or a sentence in
section 11.1 stating its ceiling: an amendment. (D) Name the fragment in
the fence's not-compared notice.
**Recommended: (A); (C)'s ceiling sentence can ride task #433's
proposal, which edits the same paragraph.**

Not verified: the variants in gap 2 were derived by reading the scan,
not by running it.

## Risk 3: the output threshold counts the state alone

**Verdict: real, minor, with the least slack of the three.** The session
script replaces the state by a pointer when the state alone exceeds
8000 bytes (`plugin/scripts/session-start.sh:121`); the comment above it
gives the harness limit as 10,000 characters for the whole output
(`plugin/scripts/session-start.sh:109-110`), which
`docs/research/2026-10-02-three-plugin-risks-validated.md` quotes from
the harness's reference. The script prints more than the state. Sizes
at the cited commit:

| Part | Bytes |
|---|---|
| the inactive-hooks warning (`plugin/scripts/session-start.sh:91`) | 540 |
| the development-build notice | about 88 |
| the rule (`plugin/hooks/rule.txt`) | 1276 |
| a state at the threshold, with its newline | 8001 |

With every part printed the total is about 9905, some 95 bytes under
the limit; with the rule and the state alone, 9277. No gate bounds the
rule's size or the total: `scripts/check-plugin.sh:294` asserts the
pointer's shape for a large state and nothing about headroom.

The harness documents that past the limit it replaces the output by a
file path and a preview of its first 2,000 characters, so the state
would be lost without a message. It bites only for a state just under the threshold in a clone
with inactive hooks, which is rare; the slack is what makes it worth a
guard. Two accepted forks touch it: task #432 widens section 11.2 and
holds the rule text to it (content, not size), and task #431 states the
threshold in section 11.1. Neither adds a mechanism, and a rule that
grows by a clause of 100 bytes crosses the limit in the full case.

The byte count is conservative for a non-ASCII state: the pointer
appears earlier, never later.

**Options.** (a) The script compares what it has already printed plus
the state against the limit, instead of the state against 8000; one
variable in the script and one more case in `scripts/check-plugin.sh`.
(b) A gate asserting that the fixed parts plus 8001 stay under 10,000;
it cannot see a line it does not measure. (c) Both.
**Recommended: (a), decided together with task #431, whose sentence
then states the total rather than a number for the state alone.**

Not verified: the harness's behaviour past the limit was never observed
live; the script was not run at the boundary (the totals are sums of
`wc -c` figures). Noticed beside it: the pointer branch prints the
state's first line with no length bound
(`plugin/scripts/session-start.sh:123`).
