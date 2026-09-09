# Owner rulings on critic round R1's queued rows

Date: 2026-09-09. HEAD at the time of writing: `d271e3e`. Object: the eleven
rows critic round R1 left queued as residual risk, listed in
`docs/research/2026-09-08-r1-critic-round-outcome.md` section "What waits on
the owner" (lines 69-105). The owner gave all eleven rulings in one sitting
on 2026-09-09; each ruling below names the artifact that applies it — a file
rewritten in the commit that lands with this document, or a new ADR and
proposal pair created alongside it. This document is itself the tracked
record the applying edits, the applying commit and future task notes cite;
it restates no fact from elsewhere without a citation.

## The security-class row: harness attribution lines in published commits

The round's row (`docs/research/2026-09-08-r1-critic-round-outcome.md:91-104`)
found six commits inside the round's scope carrying an AI-harness co-author
trailer that the rule then in force forbade, in a public repository. An
independent blinded re-check, given the finding and the object but not the
adjudicator's reasoning, returned a partial agreement
(`docs/research/2026-09-08-r1-critic-round-outcome.md:94-105`): it confirms
the six commits and the rule text, notes that four of the six predate any
such rule and the other two fall inside a window in which the rule then in
force permitted the trailer, and on the security question itself disagrees
with the framing — the trailer names no person, no account, no machine and
no path, and discloses nothing beyond what a tracked file already states
about this repository, so it reads the row as a convention mismatch rather
than a disclosure. Its recommendation was to accept the published history as
it stands, the only alternative being a rewrite of already-published
commits.

The measured scale, re-derived at HEAD `d271e3e` (all counts below are commit
counts, not line counts):

| Measure | Command | Count |
|---|---|---|
| Total commits, all refs | `git rev-list --all \| wc -l` | 760 |
| Commits with a `Co-Authored-By: Claude` trailer | `git rev-list --all` filtered by `git log -1 --format=%B <c> \| grep -q '^Co-Authored-By: Claude'`, one test per commit | 594 |
| Commits with a `Claude-Session:` line | same, filtered on `^Claude-Session:` | 358 |
| Published commits (`origin/main`) | `git rev-list --count origin/main` | 696 |
| — of those, with the trailer | same per-commit filter over `git rev-list origin/main` | 565 |
| — of those, with the session line | same, filtered on `^Claude-Session:` | 358 |
| Unpublished commits (`origin/main..HEAD`) | `git rev-list --count origin/main..HEAD` | 64 |
| — of those, with the trailer | same per-commit filter over `git rev-list origin/main..HEAD` | 29 |
| — of those, with the session line | same, filtered on `^Claude-Session:` | 0 |

**Ruling:** the owner withdraws the convention itself. A commit message may
carry a harness's co-author trailer and a session-link line; the published
history is accepted as it stands, no rewrite. This restores the earlier
rulings recorded on task #165 (2026-08-10) and task #174 (2026-08-12): #165
ruled that `Claude-Session` trailers stay in the published history — opaque
identifiers, no personal data, an openly agent-authored repository, and a
strip would cost a rewrite plus re-signing plus citation repair for no
identified risk; #174 ruled, on the same grounds, that `Co-Authored-By`
model-name trailers stay, because the names are publicly announced product
names carrying no personal or machine-identifying data and removal would
require a history rewrite that breaks commit signatures and invalidates the
tracker's own commit citations. The convention that superseded both — added
2026-09-07 by commit `f7e5d9e` ("Conventions: commit messages carry no agent
trailer; repository conventions override harness attribution defaults") — is
reversed.

**Applied:** the Conventions bullet in `.claude/CLAUDE.md` (lines 77-82 at
HEAD, "Tracked text never describes...") and the AI-contribution-clause
bullet in `CONTRIBUTING.md` (lines 27-34 at HEAD, "Provenance is carried by
the work...") are rewritten in the commit that lands with this document, so
neither instructs the stripped trailer any longer. The local hook layer no
longer checks a commit message for those lines; its tests are inverted
accordingly. Task #300 closes on this ruling: the precedence question it was
opened to reconcile no longer has a rule to reconcile against. The DCO
`Signed-off-by:` requirement (`CONTRIBUTING.md`, "Developer Certificate of
Origin", lines 11-17 at HEAD) is untouched — it is a different trailer,
carrying sign-off responsibility rather than harness attribution, and
neither ruling nor round touches it. Both rule-home edits are normative
text, MEDIUM under `.claude/critic-lenses.md` §0, and under its rule (e)
they ride the next sweep of rule (a).

## One rule, three homes: the verifiability clause

`.claude/critic-lenses.md` rule (b) (lines 29-30 at HEAD) now reads: "a
proposal's status names the round's dated outcome document under
`docs/research/`". ADR 0003 (`docs/decisions/0003-the-review-tier-follows-the-riskiest-object.md:43`)
and the proposal that ratified it
(`openspec/changes/the-review-tier-follows-the-riskiest-object/proposal.md:54`)
still read "names the round's ledger path". This is round R1's own
`rule-home-divergence` finding (rows V1-1 and V2-1 of the round, one from
each verification pass): the fix that made rule (b) executable landed in the
rule home but left the same clause reading incompatibly in the other two.

**Ruling:** accepted. The ledger-path form cannot work from a clone, because
a round's ledger is local; the clause is superseded by a new ADR,
`docs/decisions/0004-the-tier-rule-is-executable-from-tracked-files.md`,
through the full proposal
`openspec/changes/the-tier-rule-is-executable-from-tracked-files/`. Both are
created by the same session, alongside this document. ADR 0003 itself is
immutable (`docs/decisions/README.md:3`, "immutable once accepted") and is
not edited at all; the supersession is recorded in ADR 0004 and in the
ratified proposal's own Status section, which gains a note pointing at the
new ADR and proposal rather than a rewrite of its ratified text.

## Three ruled design questions on the tier rule

All three are applied by the same ADR 0004 and full proposal as the clause
above, since all three touch the rule's own homes.

**The domain lens of a MEDIUM round** (row O-4): a MEDIUM round already
takes a fixed lens count — "two lenses: the domain lens and security-and-leak"
(`.claude/critic-lenses.md:20`) — rather than the plugin's per-object
derivation of however many lenses a change calls for. Ruling: the domain
lens itself is now a closed list of three, written into
`.claude/critic-lenses.md`: normative consistency, domain correctness, and
citation accuracy. This is a repository-level override of the plugin's
per-object lens derivation, in the same way the fixed lens count already is.

**The pre-publication sweep's trigger** (row NB-3): rule (a) of
`.claude/critic-lenses.md` (lines 23-29 at HEAD) names the sweep but not who starts it or on
what event. Ruling: the sweep starts on the owner's word, before the owner
publishes; the agent never initiates it and never publishes. This restates
non-negotiable 6 of `.claude/CLAUDE.md` (line 52, "Commit freely, never
push. Publishing is the owner's act alone") rather than adding a new rule:
only the owner pushes.

**Whether the tier rule binds edits to its own rule homes** (row NB-2):
ruling — yes, from 2026-09-09 on. Not retroactively: the 2026-09-07 edit
that raised the question is not re-reviewed under it.

## Two definitions under one vocabulary

Row N-3. `docs/v0-refactoring-testing-spec.md` §6 "Working rules for every
batch", the "Review tiers" bullet (lines 377-396 at HEAD), defines
FULL/MEDIUM/LIGHT by reviewer presence — verification commands, a
fresh-context reviewer count, a checklist — and then states, in its own last
sentence, "For work after 2026-09-05 the tier follows the riskiest object
class the change touches (ADR 0003, `.claude/critic-lenses.md` §0)", where
the same three names mean object classes, not reviewer presence. Two
definitions share one vocabulary in one document.

**Ruling:** the bullet is rewritten in one place so it states the current
rule (object-class tiers per ADR 0003) as the live definition, and keeps the
phase-4 reviewer-presence definitions as an explicitly historical record of
what the words meant before 2026-09-05. No renaming: both readings keep
FULL/MEDIUM/LIGHT. Applied by the light proposal
`openspec/changes/the-testing-spec-defers-its-tiers-to-adr-0003/`.

## Two gates to build

Row CK-1: nothing in the repository checks that a `path:line` citation in
tracked prose resolves at HEAD — the citation-drift class the round itself
produced twice inside one series of fix batches
(`docs/research/2026-09-08-r1-critic-round-outcome.md:52-59`) is evidence
that hand-fixing does not kill it. Row NB-1: nothing checks that a proposal
under `openspec/changes/` stays within its declared size-class ceiling
(`openspec/README.md`, "Size class", lines 14 and 17: 4096 bytes light,
16384 bytes full).

**Ruling:** build both as one gate under `make gates`. Registered as a
tracker task, `task #309`. The gate is code, so it lands under a FULL
round; it is built outside story S5, since S5 is the amendment story and a
gate is implementation.

## Two gaps accepted as residual risk

Row CK-2: nothing mechanically checks that two homes of one normative clause
agree — the exact divergence this document's section "One rule, three homes"
closes was found by a human read across three files, not by a check. Row
NB-202: nothing checks that an applying commit matches the inline delta its
proposal was ratified as.

**Ruling:** both accepted as residual risk, parked in the tracker as two
tasks, `task #310` and `task #311`. No gate is built for either
now. The concrete divergence CK-2 observed in this round is closed by ADR
0004 above; the gap it names — that nothing catches the next one
mechanically — stays open and parked.

## What this document does not decide

It does not close critic round R1: R1 closed 2026-09-08, and this document
disposes of the rows it left queued, which is a different act. It does not
sign the round's local ledger; that signature is recorded separately and is
not referenced here. It does not build either gate named above, or the
citation and size-ceiling checks they compose — both are tracked tasks for
later implementation, not work this document performs. It does not
re-review the 2026-09-07 rule-home edit that row NB-2 asked about, per that
row's own ruling.
