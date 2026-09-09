# The review tier follows the riskiest object the change touches

## Rationale

The three review tiers exist since the bootstrap plan (D-EP7,
`docs/v0-execution-plan.md:294-308`) and are restated as the live
definition in `docs/v0-refactoring-testing-spec.md:377-394`. Their trigger
makes the grading inert: FULL is "mandatory … for anything touching the
spec" (`docs/v0-execution-plan.md:304`), and every amendment touches the
spec by definition. Measured over the whole history
(`docs/research/2026-09-05-review-depth-by-object-class.md`, as of dump
6a33193453b0): 98 proposals declare FULL, 1 MEDIUM, 0 LIGHT; 21 rounds
were held on 144 amendments; no proposal cites the round it declares.

The same document measures where serious findings come from, per item
reviewed: hooks and scripts 5.00, normative contract text 1.29, Go code
0.67, pure wording 0.00. Simulating "the tier follows the riskiest object
class touched" over the reviewed history loses 1 serious finding of 71;
simulating "documents leave the rounds" loses 32 of 87, including every
leak-class finding, which no gate, test or hook has ever caught. The one
measured full round ran 9 agents for 43 minutes; a two-lens round projects
to 2–3 agents.

The installed `critic-ledger` plugin plans a "profile" that scales
verification depth after the fan-out, by findings count. That is a
different stage from the pre-round tier chosen here; the two vocabularies
are kept apart on purpose ("tier" is this repository's, "profile" the
plugin's).

## Inline delta

### `.claude/critic-lenses.md` — new section inserted before `## 1. security-and-leak (every round)`

Before: (no section; the file opens with the preamble and `## 1.`)

After:

```
## 0. Review tiers — which round a change gets

The tier follows the riskiest object class the change touches; when the
class is uncertain, the tier goes up, never down.

| Tier | Round | Object classes |
|---|---|---|
| FULL | the plugin's full panel plus the standing lenses below | code, scripts, hooks, `Makefile`, the database schema, anything on the security boundary, any document as a whole before publication, a story or epic close |
| MEDIUM | two lenses: the domain lens and security-and-leak | normative contract text — a rule, a threshold, a refusal text, an acceptance criterion, a tier or procedure definition |
| LIGHT | no round: the pre-commit checks plus the lead agent's own read | a wording clarification that changes no rule, threshold or criterion |

Three rules make the grading real. (a) A sweeping FULL round over all
changed tracked prose precedes any publication; it replaces the per-amendment
rounds LIGHT and MEDIUM no longer hold, and it is where every leak-class
finding in this repository's history was caught. (b) The tier is verifiable:
a proposal's status names the round's ledger path, or states "LIGHT, no
round, class = <object class>". (c) "Tier" is this repository's word for the
pre-round choice; "profile" stays the `critic-ledger` plugin's word for how
deep a running round verifies. Decided by ADR 0003; evidence in
`docs/research/2026-09-05-review-depth-by-object-class.md`.

```

### `.claude/CLAUDE.md` — non-negotiable 5

Before:

```
5. **Reviews report, they do not fix.** Read-only, evidence-cited, no
   proposals; privacy, security and spec deviations are ratified by the
   owner. The installed `critic-ledger` plugin is the only critic procedure
   here (the owner's user-level CLAUDE.md names what it leaves to the
   owner). The lenses this
   repository adds to every round are in `.claude/critic-lenses.md`.
```

After:

```
5. **Reviews report, they do not fix.** Read-only, evidence-cited, no
   proposals; privacy, security and spec deviations are ratified by the
   owner. The installed `critic-ledger` plugin is the only critic procedure
   here (the owner's user-level CLAUDE.md names what it leaves to the
   owner). Which round a change gets follows the riskiest object class it
   touches, and the lenses this repository adds to every round are in
   `.claude/critic-lenses.md` (§0 tiers, §1–2 lenses; ADR 0003).
```

### `docs/v0-refactoring-testing-spec.md` — §6, the "Review tiers" bullet, after the sentence ending "S9 (epic-close audit) takes FULL."

Before:

```
  S1 and S8 (infrastructure) take MEDIUM; S9 (epic-close audit) takes
  FULL.
```

After:

```
  S1 and S8 (infrastructure) take MEDIUM; S9 (epic-close audit) takes
  FULL. For work after 2026-09-05 the tier follows the riskiest object
  class the change touches (ADR 0003, `.claude/critic-lenses.md` §0); the
  phase-4 assignments above stand as recorded.
```

### `docs/decisions/0003-the-review-tier-follows-the-riskiest-object.md` — new file

Before: (absent)

After: the ADR as committed with this change (context, decision,
consequences, evidence), status accepted, date 2026-09-05.

## Status

Accepted; applied. Review tier under the rule this change installs:
MEDIUM (normative contract text — a tier definition). Round: held
2026-09-08 in one sitting with the other S5 amendments of epic
`process-review` (the owner's batched mode), FULL tier, five lenses;
outcome `docs/research/2026-09-08-r1-critic-round-outcome.md`. Clause (b)
of this delta is superseded on 2026-09-09 by ADR 0004 through
`openspec/changes/the-tier-rule-is-executable-from-tracked-files/`.

## Ratification

Owner ruling, 2026-09-05, recorded by meaning: "Card 5 accepted in the
modified form — three tiers chosen by the riskiest object touched, the
sweeping round before publication, the tier verifiable in the proposal;
keep 'tier' for our choice and 'profile' for the plugin's; an amendment
plus an ADR." Tracker: task #275 (rulings ledger), story
`epic:process-review/S5`.
