# Critic round R3 — the invocation journal: outcome

Date: 2026-09-14. Object: the code state in force across commit range
`f45ee22^..f58d9fc` of this repository — the invocation journal of epic
`telemetry` story S2 (two commits, 24 files, 2466 insertions, 17
deletions). Pin `f58d9fc`; HEAD at open `f7e2641`. Read against the
design record's proposal
(`openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md`)
and `docs/v0-spec.md` §6.1, §6.2, §9, §11.1, §14 and §17 at spec revision
3.143. Mode `impl`, tier FULL, five lenses: correctness (C), fail-open
(F), contract conformance (K), design-versus-spec coherence (G) and
security-and-leak (S, the declared security lens) — one `sonnet` critic
each. The contract was pre-signed 2026-09-08 with five non-goals
NG-1...NG-5 and a stopping rule of one round, at most three fix batches
and at most two verification passes; three amendments dated 2026-09-13
were appended before the round opened: the plugin's own round telemetry
retired from the contract, a second declared drift commit named, and the
privacy-gate answer restated — the project's remote is public. The round
is recorded under its run id, `2026-09-13-231223-r3-telemetry-journal`.
It ran without any telemetry of its own.

## What the round did

The five lenses raised nineteen findings: five correctness, three
fail-open, two contract conformance, five design-versus-spec coherence,
four security-and-leak. Two more rows entered the ledger outside the
lenses: one from a fixer's own out-of-batch observation (NB-201) and one
from the first verification pass (V1-1) — twenty-one rows in all.
Adjudication upheld two of the twenty-one (both raised by lenses, F-1 and
K-2) and refuted nineteen. By severity: zero blocker, nine major, twelve
minor.

Two fix batches were applied. Batch B1, committed as `897be56` (3 files,
6 insertions, 3 deletions), closed K-2 by rewriting the PROMPT catalog
line so the five telemetry subverbs are listed one by one instead of
pipe-joined, keeping the template, the golden and the installed copy
byte-identical. Batch B2, committed as `d412503` (1 file, 171 insertions,
no deletion), closed F-1 by adding a dispatcher-level test for the six
remaining fail-open conditions, with production code unchanged.

Two verification passes followed. The first, over both batches, returned
two landed, zero partial, zero not-landed, and raised one new finding,
V1-1 (major); the batches' deleted lines were walked fully (3 of 3) and
the rework share measured at 2.06 percent (180 changed lines over the
object's 8722). The second pass, run cold over the same two ids with the
verified and terminal cells hidden from the verifier, returned the same
two landed, zero new findings, and the same full deleted-line walk — the
contract's second and last allowed pass.

## What the round found about itself

Adjudication closed the round's twenty-one rows as follows: two
verified-landed (F-1, K-2), twelve refuted-with-reason (V1-1, NB-201,
C-2, C-3, C-4, F-2, F-3, K-1, G-2, G-4, G-5, S-4), four
out-of-scope-by-contract under the pre-signed non-goals (C-1 and C-5
under NG-5, G-1 and G-3 under NG-1), and three left non-terminal, all
carrying the security-and-leak class and awaiting the owner's own word
(S-1, S-2, S-3). Eighteen of twenty-one rows are terminal; three are not.

Before adjudicating, two fresh executors ran the critics' own proposed
commands rather than resting on the claims' own argument: their probes
killed S-1's premise outright (a legacy absolute path-dictionary root,
once joined onto a relative base, loses its leading slash, so the
refusal the row worried about can only ever name a repository-relative
path), and separately confirmed that no production Go source in the
object or the wider binary contains a `panic(` call, which the row S-2
needed to exist. Because the executors were spawned before those rulings and saw none
of their reasoning, the same probes doubled as the blind re-checks of
S-1, S-2 and S-3, and agreed with each refutation. A fourth
security row, S-4, conceded in its own text that the value it worried
about is already carried elsewhere in the same record; it was declassed
in writing rather than argued down, then refuted.

The one new finding raised inside the round, V1-1, questioned whether
F-1's own fix — a dispatcher-level test comparing stdout and exit code
across six fail-open conditions — could ever fail from a real
regression, since the writer's own recovery frame already isolates it
from the caller. The round settled this by mutation rather than by
argument: an executor mutated the dispatcher itself so that the
journal's state leaked into stdout or into the exit code, and the
unmutated test's equality assertions failed exactly where that leak
occurred, in every case tried. V1-1 was refuted on that evidence, and no
rework followed from it.

Two of the contract's five pre-signed non-goals closed four rows without
a live question. NG-5 (a naming, layout or comment preference that changes
no behaviour, record field, test assertion or message) covered C-1 (an
override channel documented as per-verb but never produced) and C-5 (the
tracker directory name declared as an independent constant in two
packages rather than one). NG-1 (a claim that the ratified design should
have been different) covered G-1 (the design record's summary drops the
evidence base's precondition that an export door exist before any export
is authorized) and G-3 (the design record's field enumeration omits a
field, `inv.cwd_rel`, that the evidence base treated as a firm decision).

## What waits on the owner

Three rows remain non-terminal and wait purely on the owner's signature,
by the rule that a security-and-leak row never closes on adjudication
alone. S-1 claimed a composed refusal message could carry an absolute
local filesystem path; S-2 claimed the panic-recovery frame's message is
unbounded and unscrubbed; S-3 claimed the one test asserting no absolute
path in the record cannot catch either channel. All three were refuted
with reason, and each refutation was re-checked by a fresh, blind actor
before the ruling was written, using the same deterministic probes
described above; both re-checks agreed. Neither S-1, S-2 nor S-3 is being
asked to be undone or defended further — the ledger stays open until the
owner signs the refusal of each.

Two of this round's rulings are named as candidates the owner might
reasonably reverse, not as a recommendation either way. G-1 closed on
NG-1 because the ratified design lets the owner export the whole journal,
reviewed by hand, where the evidence base it cites had asked for an
export door to exist before the first export took place; an owner who
weighs the evidence base's precondition more heavily than the
ratification that superseded it could reopen this one. C-2 was refuted
because a write to shared state outside the package's own mutex cannot
currently race — one process serves one invocation, and no test in the
object runs two invocations of the writer concurrently — but the write
itself still sits outside the mutex in the code as it stands, and an
owner who weighs that shape over the absence of a live path today could
reopen this one too.

Signed 2026-09-14. The owner signed the refusal of all three rows, S-1,
S-2 and S-3, on 2026-09-14, after the closing signal that set out each
refutation with its blind re-check. The three rows are now terminal as
refused with the owner's signature, all twenty-one rows of the round are
terminal, and the round's recount reports it closable; the round is
closed on 2026-09-14.

## Backlog and triage candidates

Two code shapes surfaced under NG-5 without being fixed: the
override channel `Env.State`/`Env.Touched` that no production code
produces, and the tracker directory name declared as an independent
constant in each of two packages instead of from one shared source —
both are named as candidates for a later layout pass, not decided here.
NG-1 closed two design-record readings without contest: whether the
design record's own text should be amended to restate the export-door
precondition it currently omits (G-1), and whether it should be amended
to name `inv.cwd_rel` as a deliberately dropped field rather than a
silent one (G-3); either route, if the owner wants the design record's
own words to say more than they do today, is the amendment flow that
revises any other proposal text, not this document.

## Limits of this round

The round ran one round, two fix batches against an allowance of up to
three, and two verification passes against the allowance of two — both
used, not skipped, because the first pass raised V1-1 and broke the
clean-pass streak the stopping rule needs. No blocker fired and the
round never paused. The stopping rule fired at the second verification
pass with that streak unmet, so the round's exit family is recorded as
residual-risk rather than clean-streak: three rows (S-1, S-2, S-3) are
still non-terminal, but as refusals awaiting a signature the rule
reserves for security-class rows, not as open findings the rule itself
would nominate to residue. Nothing was nominated to the residue register
this round; its thirteen carried rows, all already ratified, remain
unchanged and none of them concerns this object.

`make gates` exited 0 at HEAD `f7e2641` before the first lens was
spawned; it exited 0 again over batch B1's commit together with batch
B2's not-yet-committed working tree, before B2 itself was committed; and
it exited 0 at `d412503`, the clean HEAD, after the second verification
pass. One deviation is
recorded rather than smoothed over: batch B1 was committed on its own
criterion's commands (a scaffold check and a scoped `go test`) before a
full `make gates` had run over it at all; the first full run afterward,
covering B1's commit plus B2's working tree, came back green, so no
batch ever landed on a red gate, but B1's own commit briefly preceded its
own full gate.

What the confirm-or-kill step added again this round: two of the three
security rows were killed by a deterministic probe before adjudication
ever had to weigh an argument, and the round's one new finding, V1-1,
was settled the same way, by mutation rather than by reasoning about
vacuity in the abstract.

This document is the review citation this round's closure targets need:
task #305, the design record's own `Status` field, telemetry story S2's
`story done` review, telemetry criterion 4, and one line on umbrella task
#277 — each of those is a tracker or spec write the orchestrator performs
separately, never restated here as already done.

Nothing here supersedes an accepted ADR or a ratified proposal. The two
rows that touch the design record's own text — G-1 and G-3, named above
as backlog candidates — are candidates for the amendment flow, not
decided by this document.
