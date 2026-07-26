# Cataloguing entities and modeling their lifecycles: a practices survey

Revision 1, 2026-07-26.

Status: research input for epic `stabilization`, phase 0 (story S1). It
grounds the format decision for phase 1 — the spec-derived entity & state
reference — and the pruning vocabulary for phase 3 test design. Nothing
here is ratified design; the recommendations are proposals the phase-1
story adopts or argues with explicitly.

Method: one research subagent ran a pre-scoped web survey (five fixed
questions, ~25-call timebox, read-only), returning findings with per-claim
source tiers; the coordinating agent synthesized this document from that
report. Source tiers used throughout: **primary** (fetched and read),
**official-domain synthesis** (official docs seen via search results, not
deep-fetched), **blog-tier** (practitioner or tutorial content). A claim's
tier is stated where it matters; the source list carries every tier.

---

## 1 Entity catalogue formats: no single standard exists

The survey's clearest negative result: there is **no off-the-shelf
"entity card" standard** covering identity, attributes, invariants,
lifecycle and lifetime in one template. Three adjacent traditions supply
fragments:

- **arc42 building-block view** (primary): per-block fields are
  *Purpose/Responsibility*, *Interface(s)*, *Quality characteristics*,
  *Location*, *Fulfilled requirements*, *Open issues/risks*. It is a
  structural/component template — no lifecycle or state field — and its
  own guidance says to document only the "important, surprising, risky,
  complex or volatile" blocks: a triage principle worth keeping.
- **DDD glossary tradition** (community/primary-adjacent): defines an
  *Entity* by identity that persists through attribute change, distinct
  from value objects, and prescribes a ubiquitous-language glossary for
  naming. Supplies identity/ownership semantics, no field template.
- **ISO/IEC/IEEE 24765** is a vocabulary standard, not a documentation
  template — citing it as a card format would be a category error.
  **C4** explicitly delegates entity-level detail to "existing modelling
  techniques such as UML or ER diagrams" (primary); it places a catalogue
  within an architecture doc set but does not shape its internals.

Consequence: an entity card here is necessarily a **house convention** —
arc42's field discipline plus DDD's identity framing plus fields no
source supplies natively (attributes with constraints, invariants,
creation/deletion semantics, lifetime). The convention must be written
down once in the handbook's header and applied uniformly, or reviewers
will disagree on what a complete card is.

## 2 State modeling notations

- UML state machines are a formalized descendant of **Harel statecharts**;
  Harel's additions over flat FSMs are hierarchy, orthogonality and
  history states (secondary + a respected embedded-systems primer).
- A **state-transition table** (rows = states, columns = events, cells =
  target state / guard / action) is the tabular counterpart. Multiple
  test-design sources agree a *complete* table lists **invalid pairs
  too**, each with its specified refusal behavior (blog-tier but
  consistent across sources, and matching ISTQB framing).
- Guards are boolean gates: a false guard consumes the event with no
  effect (tertiary aggregator of standard UML semantics).

Assessment for this project's purpose: a **table beats a diagram for an
oracle document** — every state × event pair is a cell, so an omission is
structurally visible, where a diagram hides a missing arrow. Harel
notation earns its complexity only for nested or concurrent states.

## 3 Deriving tests from a state model

- **Chow's N-switch coverage** (ISTQB vocabulary; formulas confirmed via
  glossary mirror and blog-tier sources — the CTAL-TA v4.0 primary PDF
  was located but not fetched): 0-switch = every valid transition once
  (the standard floor); 1-switch = every valid pair of consecutive
  transitions; higher orders are reserved in practice for safety-critical
  domains.
- The standard derivation recipe: enumerate states → events/guards per
  state → build the full table including invalid pairs → walk it to the
  required switch depth, one test per sequence; invalid-pair tests assert
  the specified refusal.
- **Cross-entity combinations** are where the strongest evidence sits:
  NIST SP 800-142 "Practical Combinatorial Testing" (primary, official)
  reports empirically that failures are overwhelmingly triggered by 1–2
  factor interactions, tailing off rapidly beyond 3. This makes
  **pairwise (2-wise) sampling over entity-state factors** an
  evidence-based reduction of the Cartesian product, not a convenience.
  A practitioner source describes the concrete layering: n-switch path
  coverage *within* a machine × n-wise combination coverage *across*
  state variables, tool-generated because hand enumeration does not scale.

## 4 Spec-first modeling and the oracle problem

- **Characterization tests** (Feathers; secondary summaries) document
  actual behavior explicitly without blessing it — "making it visible,
  not validating it" — and Feathers scopes them to code being actively
  touched. Deriving an oracle from the code is the failure mode this
  technique works around, not a cure for it: an independent, spec-derived
  oracle is a different artifact doing a different job.
- Model-based-testing literature stresses the model must be built
  independently of the implementation for its oracle value to exist at
  all; state invariants from the model can then serve directly as
  oracles (academic source, seen via search synthesis only).
- **SPECA** (2026 arXiv preprint; primary, read in full) is the closest
  precedent found: it converts a natural-language spec into a traceable
  checklist (anchored to spec text with explicit IDs) and audits
  implementations against the checklist rather than against each other,
  specifically to catch **shared misinterpretations** that differential
  testing cannot see. Two of its findings transfer directly: (a) a large
  share of apparent divergences were scope misalignments until the
  claim boundary of the spec was pinned first; (b) a spec-anchored
  checklist proved highly reusable across implementations.
- An explicit **"spec-silent" annotation / divergence log** was *not*
  found as an established industry practice — it is this repository's
  own device, consistent with its existing assertion-provenance
  convention (`✓`/`?`), extended to a new artifact.

## 5 Precedents in mature projects

- **Kubernetes Pod lifecycle** (primary): a two-layer model — coarse
  mutually-exclusive `phase` plus finer `conditions` — with an explicit
  callout warning readers not to mistake the UI display string for the
  model field. Weakness worth not copying: transitions live in scattered
  prose, so the reader assembles the matrix themselves.
- **Jira workflows** (official-domain synthesis): transitions are
  first-class named objects (one-way; a round trip is two transitions),
  each carrying its own validators/permissions — structurally close to
  this project's SQL-trigger transition matrix.
- **Stripe PaymentIntent** (official-domain synthesis): separates "what
  states exist" from "how to correctly observe one" into distinct
  documents — a pattern that maps onto this project's recorded-state vs
  derived-state distinction.
- **AWS Step Functions** (official-domain synthesis): the foil — an
  executable state DSL where doc and implementation are one artifact.
  For selftracked, whose machine already lives in SQL triggers, a second
  executable model would be a second source of truth to keep in sync.

---

## Recommendations

Proposals for phase 1; each names its tradeoff.

1. **Entity cards as a written-down house convention**: arc42 field
   discipline + DDD identity framing + attributes/constraints,
   invariants, creation/deletion semantics, lifetime. Tradeoff: it is a
   house format — state it once in the handbook header, apply uniformly.
2. **A full state-transition table per entity as the primary notation**,
   not UML/Harel diagrams — mirroring the fact that the real transitions
   are literal trigger matrices, and making omissions visible. Tradeoff:
   tables do not compress hierarchy/concurrency; no current entity
   appears to need it, and one that does earns a supplementary diagram.
3. **Every table is complete: refused transitions are cells too**, each
   stating the specified refusal behavior. Tradeoff: none material —
   this is the point of the artifact.
4. **0-switch coverage as the mandatory floor per entity; 1-switch
   reserved for high fan-in/fan-out or guard-history-sensitive states.**
   Tradeoff: order-sensitive bugs deeper than one pair are not
   systematically enumerated — acceptable for a non-safety-critical tool,
   and recoverable via scenario tests.
5. **Pairwise sampling across entity-state factors for cross-entity
   combinations, escalating to 3-wise only where coupling is known.**
   Grounded in NIST's interaction rule. Tradeoff: sampling, not proof —
   a 4-way-only bug can slip; full Cartesian coverage is infeasible by
   hand and unsupported by failure evidence.
6. **Every handbook row carries provenance: `spec: <section>` or
   `spec-silent: inferred, needs ratification`.** Grounded in SPECA's
   spec-anchoring result and the characterization-test trap. Tradeoff:
   near-doubles authoring effort — but an unmarked model quietly stops
   being an independent oracle, which defeats the artifact.
7. **Prose-plus-tables, not an executable DSL** — with Kubernetes-style
   confusion callouts and Stripe-style separation of "what states exist"
   from "how to observe one". Tradeoff: no automatic self-consistency
   checking; the phase-2 model-vs-code diff supplies that check once,
   deliberately, instead of continuously.

## Sources

Tier legend: P = primary (fetched), O = official-domain synthesis,
B = blog-tier/practitioner, S = secondary. All accessed 2026-07-26.

1. P — https://docs.arc42.org/section-5/ — arc42 building-block view template.
2. O — https://www.iso.org/standard/71952.html · https://standards.ieee.org/ieee/24765/6800/ — ISO/IEC/IEEE 24765 (vocabulary standard; metadata only).
3. S — https://www.dddcommunity.org/resources/ddd_terms/ — DDD glossary (Entity, Ubiquitous Language).
4. P — https://c4model.com/abstractions/component · https://c4model.com/diagrams/code — C4 scope statements.
5. S — https://en.wikipedia.org/wiki/UML_state_machine — UML vs Harel lineage.
6. S — https://www.state-machine.com/doc/AN_Crash_Course_in_UML_State_Machines.pdf — Samek, UML state machine primer.
7. S — https://www.sciencedirect.com/topics/computer-science/guard-condition — guard semantics aggregator.
8. S — https://istqb-glossary.page/chow-s-coverage-metrics/ — ISTQB glossary mirror, Chow's metrics.
9. B — http://myideasandexperiences.blogspot.com/2017/12/state-transition-switch-coverage.html · https://getsoftwareservice.com/state-transition-testing/ — N-switch formulas (not verified against the CTAL-TA v4.0 PDF, which was located but not fetched).
10. B — https://www.testmuai.com/learning-hub/state-transition-testing/ · https://fastercapital.com/topics/state-transition-testing.html — STT derivation incl. invalid transitions.
11. B — https://www.protos.de/en/combinatorial-state-transition-tests/ — layering n-switch with n-wise coverage.
12. P — https://nvlpubs.nist.gov/nistpubs/legacy/sp/nistspecialpublication800-142.pdf · https://csrc.nist.gov/Projects/automated-combinatorial-testing-for-software — NIST SP 800-142, interaction rule.
13. S — https://www.albany.edu/faculty/offutt/research/papers/testOracle.pdf — Offutt, test oracle strategies for MBT (search synthesis only).
14. P — https://arxiv.org/html/2602.07513v2 — SPECA: spec-to-checklist auditing.
15. S — https://grokipedia.com/page/Characterization_test — characterization tests (book not fetched).
16. P — https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/ — Kubernetes Pod lifecycle.
17. O — https://www.atlassian.com/software/jira/guides/workflows/overview · https://support.atlassian.com/jira-cloud-administration/docs/work-with-issue-workflows/ — Jira workflow model.
18. O — https://docs.stripe.com/payments/payment-intents · https://docs.stripe.com/payments/payment-intents/verifying-status — Stripe PaymentIntent lifecycle.
19. O — https://docs.aws.amazon.com/step-functions/latest/dg/concepts-amazon-states-language.html — Amazon States Language.
