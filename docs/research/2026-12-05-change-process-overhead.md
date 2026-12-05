# Where the change process spends its effort

Date: 2026-12-05. Task #517. The owner, 2026-12-05, by meaning: preparing and
landing a change has become heavy and slow; measure it and list what can be
cut. One researcher measured the history since 2026-09-01. The session
re-derived the figures marked "re-checked". Every cut below changes a rule the
owner ruled, a review tier or a gate, so each is the owner's decision.

## Measurements

| What | Figure | Basis |
|---|---|---|
| Commits since 2026-09-01 | 581, of which 432 touch no Go or test file (re-checked) | `git log --since=2026-09-01`, by path |
| Change proposals | 244 directories, about 4 MB; 88 at or under 4 KB (re-checked: count and size) | `openspec/changes` |
| Research documents | 297, about 4.3 MB; 63 named as outcome, verifier or review documents (re-checked) | `docs/research` |
| Specification | 556 KB, from 142 KB on 2026-08-01; its revision history alone is 150 KB, 27 % (re-checked) | `docs/v0-spec.md` |
| Agent spawns | 2,245 in 76 sessions, median 14 per session: research 526, verifier 429, critic 337, fixer 259, draft 127, other 309 | the owner's session-metrics script |
| `make gates` | about 203 s by target on a clone; `make test` 100 s and the plugin check 73 s are 85 % of it | timed per target |
| Commit hooks | about 0.2 s in all | timed per part |
| A landed change | median 2 commits, 3 hours from first to last | task numbers in commit subjects |

**What the reviews caught.** Critic rounds over code and hooks found major
defects each time: 7 of 18 rows, 11 of 18, 17 of 112, 32 of 131. Most verifier
outcome documents read ACCEPTABLE with zero to two minor findings. One
verifier pass caught 13 wrong citations. The catch rate per rule was not
tallied in full.

## Where the effort goes

1. **Agent spawns around each change.** Research, verifiers, critics and
   fixers, about 14 per session.
2. **Prose around each change.** A proposal directory per specification
   deviation, an outcome document per review, the specification's revision
   history, and research documents. About three quarters of all commits touch
   no code.
3. **Gates and hooks are minor.** The full gate set runs about three and a half
   minutes, and the hooks take a fraction of a second.

## Cuts the owner can choose

| Cut | Saves | Gives up |
|---|---|---|
| A. A verifier's verdict goes into the tracker's worklog, not into its own outcome document | about 1 document per verified change, 17 % of research bytes | a document others can re-run the review from |
| B. The specification's revision history moves to its own file | 27 % of the specification, read on every spec edit | the history in the same file |
| C. A wording-only correction of the specification is made without a proposal directory, recorded in the commit | 88 of 244 proposals are this small | the proposal trail of non-negotiable 1 for wording |
| D. A fast gate set of about 30 s for commits that touch no code; the full set when a stage closes | about 170 s on those commits | a regression check on prose-only commits |
| E. A size or object-class threshold for verifiers and critic rounds (the owner's user-level rule) | part of 429 verifier and 337 critic spawns | independent re-derivation of small changes |

The critic rounds' record of major findings on code argues for keeping them on
code and hooks. Cuts A, B and C reduce prose. Cut E reduces spawns.

## Not verified

- The catch rate per rule. Only about 12 outcome documents were read in full.
- The gate timing was taken target by target, not as one run.
- The figures that are not marked re-checked are the researcher's.
