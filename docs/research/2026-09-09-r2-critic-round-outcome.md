# Critic round R2 — the nine small-fix landings: outcome

Date: 2026-09-09. Object: the code state in force across commit range
`b38c96f^..08bb6f1` of this repository, restricted to the code paths
`internal/`, `cmd/`, `test/` — the nine small-fix landings of 2026-09-06
(tasks #263, #251, #267, #285, #217, #259, #272, #252 code part, #247;
26 files, 1301 insertions, 144 deletions). Pin `08bb6f1`; HEAD at open
`9ddac79`. Read against the five proposals' inline deltas (spec
revisions 3.136–3.141), the entity-state-reference and test-design
rows the nine commits added, and the three fix-flow task notes. Mode
`impl`, tier FULL, five lenses: correctness (C), test adequacy (T),
contract conformance (K), drift survival (D), security-and-leak (S).
The contract was pre-signed 2026-09-08 with five non-goals NG-1…NG-5
and a stopping rule of one round, at most three fix batches, at most
two verification passes; two amendments were appended before open — an
experiment mode wiring tracing hooks through every spawn, and a
restatement of the privacy gate. The round is recorded under its run
id, `2026-09-09-120806-r2-small-fix-batch`. It opened 2026-09-09, ran
its five lenses, and was paused on the owner's word once all five
reports were salvaged; it resumed the same day in a fresh session
after a context compaction, and the adjudication, fix batch and
verification pass all ran in that second session.

## What the round did

The five lenses raised nine findings: one correctness, three test
adequacy, three contract conformance, none from drift survival, two
security-and-leak. Six more rows entered the ledger outside the
lenses: one from the orchestrator's own staleness sweep over the nine
landings' added lines, and five from the fixer's out-of-batch
observations made while applying the first fix — fifteen rows in all.

One fix batch was applied, committed as `007f0fa` (three files, 14
insertions, 7 deletions), preceded by a read-back from a fresh
verifier and followed by `make gates` at exit 0. It closed five
findings: a doc comment a helper extraction had left attached to the
wrong function was split so each half sits above the function it
describes; a second doc comment that cited a sibling function's
wording by absolute line numbers now cites it by name, since the
numbers had already drifted off the sentence they pointed at; the same
comment's list of screens it outranks is reordered to match the actual
call order, which it had inverted; a test asserting an event's
before/after detail was given operands whose two halves no longer
truncate to the same text, so the assertion can distinguish the fix
from its absence; and a test-data file's closing comment now says five
refusal scenarios, matching what it pins rather than the six it
claimed.

One verification pass followed, by a fresh verifier given the criteria
and the diff but not the fixer's account of its own work. It returned
five landed, zero partial, zero not-landed, zero new findings; the
batch's seven deleted lines were walked and all seven judged covered
by a successor; the test's expected string was re-derived
independently and matched byte for byte. The round stayed under the
soft threshold of twenty findings with no row ever partial or
not-landed, so the second verification pass was skipped by default. No
stop rule fired, no freeze occurred, nothing was nominated to the
residue register.

## What the round found about itself

Adjudication, run refute-by-default over all fifteen rows, upheld five
(the batch above), refuted one with reason, closed seven as
out-of-scope by the pre-signed non-goals, and left two open awaiting
the owner. Before adjudicating, a confirm-or-kill pass ran the
critics' own proposed commands rather than trusting the claims: it
reproduced that one test cannot see the regression a finding claimed
it should, since its two halves truncate identically either way, and
that another finding's premise fails to build at all against the
pre-fix state — refuting both by construction, not by argument.

The refuted finding concerned a regression guard on a code branch that
is byte-identical across the whole commit range: no test on that
branch can discriminate the fix from its absence, because the branch
holds nothing the fix changed. The landing's actual pre-fix failing
input lives in a sibling test already coupled to the seam it guards.
The demand was unsatisfiable in principle, not a missing test, and is
carried forward as a backlog idea rather than as an open row.

Two non-goals disposed of seven rows without contest: two findings
where a proposal's delta showed an edit landing inline but the code
extracted a helper instead fell under the behaviour-preserving-layout
non-goal, since the choice changed no behaviour, message, flag or exit
code; five findings raised by the fixer, about stale line-number
citations and one unused parameter in code none of the nine landings
touched, fell under the pre-existing-code non-goal.

The staleness sweep and the fixer's own observations together exposed
a gap in the sweep's method: its probe matched only the bare
`file:line` citation form and caught one drifted citation inside the
object's own comments, while the fixer's wider check found four more
stale citations of the same kind just outside the object — the
pattern was too narrow by one syntactic form, named below as
something to widen, not repaired here.

Two errata were recorded against the round's own contract rather than
the object: its summary table described one commit as renaming two
environment variables when it renamed only one, the second added by a
later commit in the same range; and an earlier round's fix batch had
touched one file inside this round's object outside the three commits
that earlier round declared as its own scope, without reaching any
assertion the nine fixes depend on — drift survival confirmed all nine
fixes present and tested at HEAD regardless.

## What waits on the owner

Two findings, both from the security-and-leak lens, both refuted with
reason, remain open and wait for the owner's own word: by rule a
security-class row never closes on a pre-signed non-goal alone. Both
were re-checked blind by a fresh actor shown the finding, the object
and the fact that it carries a security-class label, but not the
adjudicator's reasoning; both agreed the finding does not hold.

The first concerns a new function that reads the full output of a
local, fixed-argument history-listing command with no size bound. The
command runs only against the operator's own local repository, takes
no argument derived from outside data, and its output is exactly the
set of commits the function must enumerate to answer its question — a
bound would make it under-report reachable commits, and the same
unbounded pattern already exists elsewhere in this repository's own
reachability code. The second concerns two places on a newly
introduced write-transaction path where an underlying database error
is forwarded through standard error-wrapping rather than replaced with
a composed message: both errors report an internal fault of the
operator's own local database, not a refusal the specification
promises a composed message for; the wrapping is what the downstream
exit-code classification relies on to tell two kinds of internal fault
apart; a sibling landing already in the codebase wraps identically;
and the text never leaves the operator's own terminal.

Neither finding is being asked to be undone or defended further — both
wait purely on the owner's signature, which this round's rule reserves
for security-class rows regardless of how the reasoning reads.

Signed 2026-09-13. The owner signed the refusal of both rows on
2026-09-13; each terminal cell now carries the machine literal with the
owner's own words quoted beside it, the recount printed the closable
bucket with zero non-terminal rows, and the ledger state moved to
closed on that date. The round's machine summary of 2026-09-09 stands
unchanged as its measured record: a re-issue after the signature would
have dropped the token and cost figures it carries, and the signature
changes only two counts in it, two open rows becoming two refused rows.
Everything else this document says about the round stands as written.

## Backlog and triage candidates

Four items surfaced that this round's own non-goals kept it from
acting on. First, four stale line-number citations inside comments of
one file outside the nine landings, each pointing a few lines off from
the schema fact it once matched, together with the idea of a gate that
would kill the class at once: a check that no comment in this
codebase's Go source cites a `path:line` location at all. Second, one
function parameter accepted and then explicitly discarded by every
caller, predating this round's object. Third, the two proposals whose
inline delta describes an edit landing directly inside an existing
function where the landed code instead extracted a small helper — an
erratum of the delta's own shape, whose route, if the owner wants the
delta re-described to match, is the same amendment flow that revises
any other proposal text. Fourth, the test-strengthening idea behind
the refuted regression-guard finding, kept separate from that row
because it closed as unsatisfiable, not as pending.

## Limits of this round

The round ran one round, one fix batch against an allowance of up to
three, and one verification pass against an allowance of up to two —
the second pass skipped under the round's own soft threshold, not
omitted for lack of time. The advisory residual-defect estimate for
the round is 16.2 against nine distinct findings raised by the lenses;
it is reported and acted on by nothing.

Wallclock from open to close was 11470 seconds, of which 8313 seconds
was the pause awaiting the owner's word to resume after compaction.
Total cost was 34.39 USD, split roughly as 23.38 for the orchestrating
session, 8.29 for the five critics, 1.50 for the fixer, 0.87 for the
two blind re-checks, and 0.35 for the verification pass. Trace
coverage across the round's window was 0.9711. The per-lens sustained
rate — findings surviving adjudication against findings raised — was
1.0 for correctness, 0.67 for test adequacy, 0.33 for contract
conformance (both its refutations fell under the
behaviour-preserving-layout non-goal), and 0.0 for security-and-leak
(both refutations still owner-pending, neither shelved); drift
survival raised nothing to rate.

The round hit no stop condition and came near none. What helped most
was having the five pre-signed non-goals settle seven of fifteen rows
without a live question, and having the confirm-or-kill step reproduce
a critic's claim before it was adjudicated rather than resting on the
claim's own argument. What the round would add next time: folding the
shapes the tracing schema kept refusing into the operator's own usage
notes so they stop being discovered mid-round, and widening the
staleness sweep's citation pattern to the form its narrower probe
missed this time.

Nothing here supersedes an accepted ADR or a ratified proposal. The one
row that touches a proposal's own text — the delta-shape erratum named
above — is named as a candidate for the amendment flow, not decided by
this document.
