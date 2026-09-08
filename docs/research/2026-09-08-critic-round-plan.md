# The postponed critic rounds, re-partitioned: five rounds instead of one aggregate

Date: 2026-09-08. Filed on `epic process-review` story **S5** and task
**#277**, which by this date had accumulated every critic-round
obligation of the repository into one note: the three S5 process
amendments (2026-09-05), ten FULL-tier landings of 2026-09-06, the
eight-proposal schema-version-3 pack (drafted 2026-09-07), and, recorded
in their own worklog rows rather than in #277, the binary rename
(plugin-implementation S1) and the telemetry journal writer (telemetry
S2). Counts of tracker rows are as of dump `2384562bf083`; commit sizes
are `git diff --stat` at HEAD. Method: read-only — `strk show`, `strk epic
show --json`, `git show --stat`, `git log`, and the installed plugin's own
skill text; no write verb, no `sqlite3`.

## 1. Why the aggregate cannot run as one round

The installed critic-ledger plugin takes **one object and one mode per
round**: its argument shape is `plan <path> | impl <path|commit-range>`,
the stage-2 scope step fixes "the object (paths/commits), mode", and the
round-contract template has a single `Object:` and a single `Mode:` slot.
Its only provision for more material than one round holds is *more
rounds*: an implementation object "is split into sub-objects along module
boundaries, one round each; the split is fixed at stage 2"; a large
normative document is read "by sections, one ledger" — sections of the
same document, not several documents. The zone map "must partition the
object" and the Non-Goals must be coherent, neither of which can be
written for a set of unrelated targets. Nothing in the plugin text
forbids batching in words; every mechanism simply assumes one coherent
object.

Cost does not fall by batching either. A round's spend is driven by the
lens count (floor 2, ceiling 7, hard budget 12 simultaneous agents), the
number of fixer batches (≤10 findings each, strictly sequential) and the
verification passes (a fresh actor on every pass) — all keyed to findings
against one scope. This repository's own tier rule makes a mixed batch
*more* expensive: "the tier follows the riskiest object class the change
touches" (`.claude/critic-lenses.md` §0, ADR 0003), so one code diff among
text proposals drags every proposal to FULL. The only measured figure on
record — ADR 0003's "a full round costs 9 agents and 43 minutes; a
two-lens round projects to 2–3 agents" — is a single-object figure.

What batching *can* save is the per-object overhead of separate rounds
where objects are genuinely one thing: one amendment pack, one commit
range of same-module fixes, one story's implementation. That is the
partition below.

## 2. The objects, classified

| Commit(s) | Task / story | Code lines | Text lines | Class |
|---|---|---:|---:|---|
| `fd67c26`, `c9bd617`, `94beab9` | S5 process amendments (#275) | 0 | 525 | text only |
| `2afcf9f` | S5, skill points at the contract | 155 (`internal/scaffold` test, template, golden) | 392 | split: text plus the scaffold delta |
| `b38c96f` `4b51728` `42d4eb7` `0b6915e` `6a78e11` `185e35b` `30d7fb0` `08bb6f1` | #263 #251 #267 #285 #217 #259 #272 #247 | 1393 | 487 | code in `internal/verb`, `internal/verify`, `internal/scaffold`, `test/e2e`; spec and proposal text |
| `33aeab8` | #252 journal design record (telemetry S1) | 66 (`internal/scaffold`) | 134 | split: spec 3.140 design text plus scaffold hooks |
| `3854ce5`, `cf20e25` | #255 binary rename (plugin-implementation S1) | 3327 | 280 | repo-wide mechanical rename, every package |
| `f45ee22`, `f58d9fc` | telemetry S2 journal writer | 2498 | 3 | new `internal/telemetry` plus `internal/cli`, `internal/instance`, `internal/verb`, `test/jsonsweep` |
| eight proposals of `docs/research/2026-09-07-schema-bump-amendment-pack.md` | schema-review S2 (#292) | 0 (not applied) | 2228 | drafted normative text, not yet ratified |
| `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md` | plugin-distribution (closed), Edits 2–5 and 7–11 unapplied, #257 | — | — | decision record; most of its object not yet on disk |

Two corrections to #277's own wording surfaced here: `2afcf9f` and
`33aeab8` are not text-only, and the rename and the journal writer owe a
round by their own worklog rows (`plugin-implementation` S1 DONE with
review "FULL round postponed (#277)"; telemetry S2 "stays IN-PROGRESS for
the FULL round") although #277's note never lists their commits.

## 3. The five rounds

Order is by readiness and by what each round protects, not by story: the
rounds are independent of one another (§4), so the order is a choice.

| Round | Mode | Object | Size | Owner | Precondition beyond the plugin release |
|---|---|---|---|---|---|
| **R1** process amendments | plan | the three S5 proposals as applied, ADR 0003, the amended regions of `.claude/critic-lenses.md` §0, `.claude/CLAUDE.md` (non-negotiables 1 and 5, Conventions incl. `94beab9`), `docs/v0-refactoring-testing-spec.md` §6, `.claude/skills/selftracked/SKILL.md`, and the scaffold delta of `2afcf9f` | 917 text diff lines (525 + 392) + 155 code lines | process-review S5 | none — the contract draft of 2026-09-05 exists in the private working folder, unsigned; its commit references predate the history rewrite of `119c2eb` and are refreshed to `fd67c26 c9bd617 2afcf9f 94beab9` before signing |
| **R2** small-fix batch | impl | commit range `b38c96f^..08bb6f1` restricted to code paths: nine commits, 1301 insertions and 144 deletions over 26 files in `internal/verb`, `internal/verify`, `internal/scaffold`, `test/e2e`; the ten intervening commits touch no code path (verified by `git show --name-only` on each), so the range equals the union of the nine | 1445 diff lines | process-review (sibling of #277) | none |
| **R3** telemetry journal | impl | commit range `f45ee22^..f58d9fc` (24 files, 2466 insertions) read against the design record `openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md` and spec §6.1 rev 3.140 as the contract; the design record's own text edits (#252, "design edits only" in #277) are reviewed in this round by a design-versus-spec lens rather than in a separate plan round | 2483 diff lines + 134 design lines | telemetry S2 (closes S1's owed round too) | S2's code is final at `f58d9fc` (`make gates` exit 0, `docs/research/2026-09-07-journal-writer-outcome.md`); the light proposal `journal-wording-matches-the-writer` needs the owner's ruling but no round |
| **R4** binary rename | impl | commit range `3854ce5^..cf20e25` (211 files, 1821 insertions, 1792 deletions) | 3613 diff lines | plugin-implementation S1 (DONE, review pending) | none; one fork below (§5, single round or split) |
| **R5** schema-version-3 pack | plan | the pack as one document: `docs/research/2026-09-07-schema-bump-amendment-pack.md` as the index and its eight proposals as sections, in the pack's application order | 2228 proposal lines + index | schema-review S2 (#292) | the owner's ratification of the pack, including questions (a)–(d) of the index §5; the index §6 places the round after ratification and before application |

Not scheduled: the plugin decision record and its unapplied Edits 2–5,
7–11 with the live verifications of #257. Its ratification is settled
(2026-09-06), but the object is mostly not on disk; its round is an impl
round over the commits that apply those edits, opened when they land, and
it belongs to the plugin-implementation epic, which at this date has no
story that can receive work (`strk prime` notice). #256 (help redesign)
is in the same position. Both are the subject of a separate homing
research, not of this plan.

Five rounds replace one aggregate of 22 listed objects; a sixth arrives
with the plugin edits.

## 4. Dependencies and the first round

No round depends on another's outcome: R1 reviews rules that R2–R5
already apply as installed text (every pack proposal sizes itself by the
misclass rule R1's amendments installed), but a finding in R1 changes
those rules through the amendment flow, not the other rounds' ledgers.
The pack proposals cross-quote only each other. R3 does not wait for S2's
criteria 2 and 3, which are the ratification of the light proposal and
the first analysis, neither a round object. R4 is self-contained.

**R1 is recommended first.** It is the only round with a drafted
contract, its object is the smallest, and it reviews the review regime
itself — the tier rule, the size classes and the skill's divergence
pointer — that every later round is tiered and scoped by. Then R2 (small,
homogeneous fixes, the cheapest impl round), then R3 and R4 (the two
large implementations, in either order), and R5 as soon as the pack is
ratified — R5 may overtake R3 and R4 if the ratification comes first,
since nothing orders them.

Before every round, per #277's checklist and the plugin's usage notes:
record the installed plugin version as `claude plugin list --json` reports
it, re-read the machine-local usage notes, take a fresh stage-0 clock
reading, confirm the privacy-gate answer (the remote exists and is
private), and obtain both owner signatures on that round's contract.
These are per-round, not per-session. The git precondition (a git work
tree; uncommitted changes allowed) is met.

## 5. Forks that survive

- **R4, one round or three.** The plugin's module-boundary rule would cut
  a 3613-line object by package; the change is one mechanical
  substitution whose defect class (a missed occurrence, a compatibility
  leftover) is cross-package, so a per-package split multiplies overhead
  and loses the completeness check. Recommendation: one round with the
  zone map by directory group (`cmd/strk` + `internal/cli` +
  `internal/instance`; the remaining `internal/*`; `internal/scaffold` +
  `test/*`) and a Non-Goal excluding the unapplied plugin edits.
- **R3 folds the design record into the impl round.** #277 lists #252 as
  a plan-mode object ("design edits only"). Reading the design text as
  the contract of the writer's impl round covers it with one lens instead
  of a separate round; what it gives up is a plan-mode critique of the
  design's premises independent of the code. Recommendation: fold, with
  the design-versus-spec lens named in the contract.
- **R1 keeps the scaffold delta of `2afcf9f`.** The alternative, folding
  its 155 code lines into R2's range, would break R2's contiguity (the
  commit predates `b38c96f`). The 2026-09-05 contract draft already lists
  `internal/scaffold/content_test.go`, the template and the golden in its
  object, with the skill-delta regression lens; keeping them there is the
  no-change option.

## 6. What this plan changes in the tracker

Task #277 becomes the plan's umbrella (its note points here and keeps the
owner's postponement orders by meaning); one task per round carries that
round's object, mode, owner story and precondition, filed in the epic
that owns the object: R1 and R2 in `process-review`, R3 in `telemetry`,
R4 in `plugin-implementation`, R5 in `schema-review`. Each round's
closure records the ledger path in the Status section of every proposal
the round covered (#277's existing on-closure rule) and in the owning
story's `review`. The postponement stays: no round opens before the next
critic-ledger plugin release ships, by the owner's orders of 2026-09-05
and 2026-09-07.

## 7. Delta of 2026-09-08 (later the same day)

The postponement in §6 was lifted by the owner on 2026-09-08: the plugin
release shipped (the installed copy is recorded in each round's ledger
header at open time). R5's precondition in §3 is met — the pack was
ratified the same day (`docs/research/2026-09-07-schema-bump-amendment-pack.md`
§5). All five contracts are drafted and pre-signed in the private
working folder for autonomous runs, one round per fresh context after a
compaction, in the order §4 recommends; each round's closure produces a
dated outcome document here, which the covered proposals' Status
sections and the owning story's review cite (ledgers are local and are
never cited from a tracked file). Task #277's note carries the same.
