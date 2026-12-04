# A change answers a proven problem: ground and draft of a project rule

Date: 2026-12-04. Object: one new section of `.claude/CLAUDE.md`. Status: applied 2026-12-04 on the owner's word.
Review tier: MEDIUM by `.claude/critic-lenses.md` section 0; it rides the next sweep of rule (a), as rule (e) allows, and
an independent verifier reads the draft before the owner sees it.

## The owner's request, by meaning

Many earlier fixes answered very narrow cases that hardly ever occur, and each pulled in further corrections that have to
be maintained and can go stale themselves. Whether a solution is over-engineered is the first thing considered when one is
chosen. The project avoids over-engineering; a proposed change first rests on real,
checked facts and not on an idea that something might be wrong; and a proposal reaches the owner already validated, the
way the migration question was validated only after the owner asked.

## Local ground

- Size, counted with `wc -l` over the tracked files at the last commit on or before each date:

  | | 2026-09-01 | 2026-10-01 | 2026-12-04 |
  |---|---|---|---|
  | `docs/v0-spec.md` | 4254 | 5532 | 6593 |
  | Go without tests | 19363 | 27824 | 29824 |
  | Go tests | 30798 | 42492 | 46401 |

  The growth includes new functions, so it is not a measure of needless work; it is what every later change carries.
- The last round, over the migration and the safe load, changed 23 files, 1034 lines added (`db73ecd..eb0d6e6`), and the
  amendment after it 12 files, 300 lines added (`e9cc1b8..b07553a`); tests and their data are 594 of the round's lines. The invocation journal of this repository, from 2026-09-07,
  holds no refusal of the kinds they reword; it covers one user and one clone.
- Three behaviour changes left over from that round were announced to the owner as open questions before anyone had
  checked how often they occur. Two passes of experiments then supported no change
  (`docs/research/2026-12-04-migration-simplification-options.md`, sections 10 and 11).
- Simplification needs the same check: two of the removals weighed there lose or strand a row the program keeps today.

## What the rules already said

The owner's user-level rule on forks asks "is the risk real, how often, how bad" before "how to fix", but inside the
research of a fork that is neither forced nor obvious. A named architectural risk needs a reproduction or a
broken sentence of a rule. Neither asks a finding that looks like a plain defect how often it occurs and what its fix costs to keep.

## Outside ground

- Fowler, "Yagni" (martinfowler.com/bliki/Yagni.html): a capability built on a presumption has a cost of carry until it is
  used or removed; the principle does not apply to effort that makes software easier to modify.
- Anthropic, "Prompting best practices", section "Overeagerness" (platform.claude.com): named models "have a tendency to
  overengineer"; the remedy offered is specific guidance to keep solutions minimal, including no handling of scenarios that cannot happen.
- GitLab's runner team scores a bug by reach, customer impact, community signal and workaround, and closes what falls
  below a threshold (handbook.gitlab.com, "Runner Core Bug Triage Decision Matrix").
- Not found: a controlled study of whether requiring a reproduction reduces an AI reviewer's noise.

## Draft text

Stands in `.claude/CLAUDE.md`, word for word, between "Non-negotiables" and "Decision forks":

```
## Avoid over-engineering: a change answers a proven problem

The first question about any solution is whether it is over-engineered.
Work the owner requested is not re-argued, but it gets the smallest
solution that meets the request. Work the owner did not request (a fix, a
guard, an option, a rule; a task a session filed itself is no request
until the owner orders it) starts only when all three hold, checked in
this order:

1. **It happens.** It occurred, or a command reproduces it from a state
   that ordinary use reaches. "Could happen" and a reading of the code are
   leads to check, not problems.
2. **It matters here.** Name who meets it among the users the project has
   or will have at its first release, how often, and the worst outcome:
   lost for good, recoverable from git or disk, or an inconvenience.
3. **Fixing it beats leaving it.** Compare leaving it, removing the
   function that causes it, and the smallest fix. A fix costs everything
   kept afterwards: code, tests, spec sentences, messages, new states. On
   a tie it is left.

Permanent loss or silent corruption of data, a security hole and a privacy
leak are not dismissed for being rare: any state the program or outside
input can produce counts for step 1, and the fix is the smallest one.
Dismissing a security or privacy finding stays the owner's.

The rule excuses no red gate, no unmet criterion, and no defect or missing
test in the change being delivered. Every other finding of a critic, a
verifier or a researcher passes the three steps before it is fixed; a
critic round's contract lists a situation as ordinary use only with the
fact behind it.

The owner gets a proposal or a question only with the result of this check
in it. The check comes before "Decision forks" and replaces neither it nor
the non-negotiables. A proven problem that is left is recorded as a
ruling, with the fact that would reopen it.
```

## Review

First pass of an independent verifier: not acceptable, five major findings, all taken. The first draft let step 1 dismiss
permanent loss and security findings whose state is built by hand, did not reach the solution of a requested task, did not
exempt red gates and the change in hand, waived the check for any "wrong statement in a document", and asked for a record
of every idea. Replayed on fourteen past decisions, it dismissed most of the narrow cases.
Second pass over the rewritten text: acceptable, five minor findings, all taken.
