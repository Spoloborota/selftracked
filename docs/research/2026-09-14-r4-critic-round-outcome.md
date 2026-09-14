# Critic round R4 — the binary rename: outcome

Date: 2026-09-14. Object: the code state in force across commit range
`3854ce5^..cf20e25` of this repository — the binary rename to `strk`
(epic `plugin-implementation` story S1, task #255): two commits, 211
files, 1821 insertions, 1792 deletions. Pin `cf20e25`; HEAD at open
`b8d39e1`. Read against `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md`
Edit 1 and Edit 6, `docs/research/2026-09-07-binary-rename-outcome.md`,
and `openspec/changes/the-env-vars-follow-the-binary-rename/proposal.md`
as record only, not as this object. Mode `impl`, tier FULL (the round
story S1's own review had named as postponed under umbrella task #277),
five lenses: completeness (P), adopter surface (U), build and channel
(B), test surface (T) and security-and-leak (S, the declared security
lens) — one `sonnet` critic each. The contract was pre-signed 2026-09-08
with five non-goals NG-1...NG-5 and a stopping rule of one round, at
most three fix batches and at most two verification passes; six
amendments dated 2026-09-13 and 2026-09-14 were appended before the
round opened: the plugin's own round telemetry retired, two known-drift
corrections, the privacy-gate answer restated (the project's remote is
public), a new autonomy rule applied to a security-class row (AR-30),
and a note that the round's own scripts run from the installed snapshot
while the development tree's copy of the same scripts differs. The
round is recorded under its run id, `2026-09-14-005117-r4-binary-rename`.
It ran without any telemetry of its own.

## What the round did

The five lenses raised eleven findings: six completeness, two
adopter-surface, one build-and-channel, one test-surface, one
security-and-leak. No row entered the ledger outside the lenses. By
severity as raised: zero blocker, four major (P-1, P-2, U-1, B-1) and
seven minor. Adjudication upheld B-1 but read its severity down to
minor, since the line it touches is a test-file comment no adopter
reads, no assertion or build depends on it, and the code it describes
is already correct; no other severity was rewritten.

Before adjudication, three fresh executors ran the critics' own
proposed commands rather than resting on the claims' argument alone:
one executor covered the build-and-channel and security findings
together, one covered completeness, and one covered the adopter-surface
findings with a scratch build of the `strk` binary itself (`--version`,
`version`, bare and `--help` invocations, and the shell-example comment
columns in `PROMPT.md`).

One fix batch was applied. Batch B1, committed as `03a68df` (1 file, 2
insertions, 2 deletions), closed B-1 and its cross-lens duplicate T-1 by
rewriting the `TestMain` doc comment in `internal/cli/script_test.go` —
left by the rename's own mechanical substitution describing two names
and an alias where the registration map now holds exactly one — to name
the single entrypoint name.

One verification pass followed, over both ids: two landed, zero
partial, zero not-landed, zero new findings; the batch's deleted lines
were walked fully (2 of 2) and the rework share measured at 0.008
percent (4 changed lines over the object's 47274 lines at the pin).
Because no row of this round was ever partial or not-landed, and the
round held eleven findings under the soft threshold of twenty, the
second verification pass was skipped by default rather than owed.

## What the round found about itself

Adjudication closed the round's eleven rows as follows: two
verified-landed (B-1, T-1), six refuted-with-reason (P-1, P-2, P-3,
P-4, P-6, U-1), two out-of-scope-by-contract under the pre-signed
non-goal NG-5 (P-5, U-2), and one refused-user-signed under a
newly-applied autonomy rule, AR-30 (S-1). All eleven rows are terminal;
the ledger closed 2026-09-14.

The decisive ruling of the round, precedent P-1, reads the object's own
ratified text rather than the round contract's own summary of it:
`docs/v0-spec.md` section 6.1, lines 2528-2532, keeps every
non-invocation use of the project's name — the module path, the
`.selftracked/` directory, its environment-variable family, and the
plugin's own name. Against that text, the un-renamed test-harness
environment variables (P-1, P-2), the skill and rule artifact paths
(P-3) and the scratch-directory name prefixes (P-6) are declared
survivals rather than residue, even though the round contract's own
section 1 survival list omitted that whole class of occurrence. That
omission is recorded as a contract-drafting imprecision (P-4) for the
round's own retrospective, not as a defect of the object, since no
ruling of the round rested on the contract's summary rather than on the
spec text itself.

U-1 found that no verb or flag in the shipped catalog prints the
version string the rename itself carries correctly (`internal/version`
returns `strk` plus the build identity). A scratch build confirmed the
gap is real — both `strk --version` and `strk version` refuse at exit 2
with an unknown-verb usage error — but the gap predates the range: the
version package has had no caller since before this range's own
commits, and the absent surface is already owned by the help-surface
amendment, task #256. U-1 was refuted on that ground: the rename did
not create, widen or hide it; every surface that does print the tool's
name prints `strk`.

Two minor findings closed as out-of-scope under the contract's non-goal
NG-5, which routes a naming, layout or comment preference that changes
no string an adopter sees: U-2, a shell-example comment column in
`PROMPT.md` left seven columns out of alignment by the shorter command
name, and P-5, a fake `os.Args[0]` value naming the old binary inside a
test file neither commit of the range touched and that no production
code ever reads.

S-1 read the SessionStart hook's own hooks-active detector, which still
matches the literal string of the old project name inside its `grep`
stage. The finding's facts were confirmed — the pattern was left
untouched while every other token on the same line was renamed — but
its inferred consequence did not hold up: the match runs only through
the pre-commit hook's own dump-staging line, which still names the
`.selftracked/` directory that section 6.1 keeps, and a blind
behavioural probe showed that removing that line makes the pattern stop
matching and routes the command to print the warning rather than to
stay silent — the coupling fails loud, not silently. S-1 was refuted,
then closed as `refused-user-signed` under the newly-applied autonomy
rule AR-30, on the strength of that probe: it was deterministic, run by
a fresh executor spawned before the ruling with the probe steps alone
and none of the adjudicator's reasoning, and it agreed with the
refutation. The row is listed to the owner in the closing signal rather
than waited on.

## What waits on the owner

No row of this round is non-terminal, and none waits on a live
signature. The round's one security-and-leak row, S-1, closed under
the pre-signed AR-30 rule on a probe's blind agreement rather than on a
fresh signature, and is carried here only as a matter of record for the
owner to see.

Two of this round's rulings are named as candidates the owner might
reasonably reverse, not as a recommendation either way. U-2 closed the
comment-column misalignment in `PROMPT.md` as a layout preference under
NG-5 rather than as a defect the rename itself introduced; an owner who
weighs a rename-caused misalignment in an adopter-read document more
heavily than the contract's layout carve-out could reopen this one.
U-1 closed the absent version-printing surface as a pre-existing gap
the rename neither created nor widened; an owner who reads the round's
own stated goal — that usage and `version` print `strk` — as reaching
the surface's existence and not only its spelling could reopen this
one too.

## Backlog and triage candidates

Two shapes surfaced without being fixed, both named as candidates for
later attention rather than decided here. The contract-drafting lesson
of P-4: a round's own declared survival list should be derived from the
object's ratified text (here, `docs/v0-spec.md` section 6.1) rather
than reconstructed from memory, so a future contract does not again
omit a whole class its own object keeps. The completeness-sweep gap of
P-6: the sweep's regular expression cannot see an uppercase
environment-variable token, a hyphenated or attributive use of the
project's name, or the name followed by a bare noun instead of one of
its listed verbs; every occurrence the gap let through this round was
still ruled on its own merits (P-1, P-2, P-3, P-6), but the instrument's
own blind spot is worth widening or declaring outright. The absent
version-printing surface named by U-1 stays exactly where it already
lived before this round, with task #256.

## Limits of this round

The round ran one round, one fix batch against an allowance of up to
three, and one verification pass against the allowance of two — the
second skipped by default, not owed, because the first pass never
returned a partial or not-landed verdict and the round's eleven
findings stayed under the soft threshold of twenty. No blocker fired,
the round never paused, and the stopping rule did not fire; the round's
exit family is recorded as clean-streak. Nothing was nominated to the
residue register this round; its thirteen carried rows, all already
ratified, remain unchanged and none of them concerns this object.

`make gates` exited 0 at HEAD `b8d39e1` before the first lens was
spawned; it exited 0 again over batch B1's uncommitted working tree
before that batch was committed; and it exited 0 at `03a68df`, the
clean HEAD, after the verification pass. The stage-6.12 staleness
sweep, run once before the first fix batch, found no `path:line`
citation on any line the range itself added.

What the confirm-or-kill step added again this round: its behavioural
probe of the hook detector is the blind deterministic re-check that let
the one security-class row close without waiting on a live signature;
its history probes confirmed the facts of P-1 and P-2 and placed the
variables before the range, in a directory neither commit touched,
which is what the refutation against section 6.1 then rested on; and
its scratch build settled U-1 by running the binary rather than by
reading it.

This document is the citation this round's closure targets need: task
#306, the design record's own `Status` field for Edit 1 and Edit 6,
plugin-implementation story S1's worklog review, and one line on
umbrella task #277 — each of those is a tracker or spec write the
orchestrator performs separately, never restated here as already done.

Nothing here supersedes an accepted ADR or a ratified proposal. The two
rulings named above as candidates the owner might reverse, U-1 and
U-2, are the owner's to reopen as findings, not decided by this
document.
