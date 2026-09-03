<!-- Filed 2026-09-03 as #235's deliverable, feeding the plugin proposal's stage-4 layout menu. Content dated as in its header. -->
# Research: extending the path-class taxonomy from real project docsystems

Generated: 2026-09-03 (see Verification commands). Scope: research only,
read-only against the repository and public sources. No schema, seed, or
menu change proposed here — this is #235's output, which the plugin
proposal (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md`)
depends on for stage 4's content only.

---

## 1. Origin

Task **#235**: *"Research: extend the path-class taxonomy from real project
docsystems (feeds #234 stage 2)"* — re-scoped 2026-09-03 to be "the one
research deliverable the plugin proposal depends on for content (its
stage-4 layout menu ships with the five-class seed until this lands)...
Public generic document; consumer observations to the private archive; any
seed change is its own amendment" (`./bin/selftracked show 235`).

Task **#234**: *"Redesign init as a staged install..."* — absorbed into the
plugin proposal, which names #235 explicitly: *"The path-class taxonomy
that stage 4 offers: #235's research, below"* and, in its per-task
interaction table, *"#235 — left, and depended upon for content only. Stage
4 offers a layout; which classes it offers beyond the current seed is
#235's output, and its note is explicit that any seed change travels as its
own amendment. This proposal changes no class seed."*
(`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:465`,
`:507-509`).

**The current seed** (five classes, D14 minimal seed): `research` →
`docs/research`, `adr` → `docs/decisions`, `workdir` → `work` (ephemeral),
`run` → `work/runs` (ephemeral), `report` → `work/reports`
(`internal/scaffold/scaffold.go:50-63`, comment at `:49` "the five classes
every tracker starts with"). The spec states the identical seed and its
rationale for keeping it minimal: adopter-specific roots such as `src` are
added later via `paths set`, and scope roots of the *same* class should stay
disjoint (`docs/v0-spec.md:1900-1907`). This repository's own dictionary
carries exactly those five rows, confirmed live:

```
adr -> docs/decisions
report -> work/reports
research -> docs/research
run -> work/runs (ephemeral)
workdir -> work (ephemeral)
```
(`./bin/selftracked paths ls`).

**The stage-4 menu**, from the plugin proposal's design draft: *"Stage 3 —
Layout (path dictionary). Choice: keep everything under `.selftracked/`
(recommended for repos with their own docs system) or map roots via `paths
set` (docs, research, decisions, work). Default answers derive from Stage 0"*
(`docs/research/2026-09-03-plugin-install-stages-and-rulings.md:36-37`). The
menu as drafted only re-offers the existing five classes against
adopter-chosen roots; it names no additional classes. That is the gap this
document fills.

**Governing ADR.** ADR 0002 ("the governance apparatus is the method, not
the product") holds that `init`/the scaffold installs the tool and the agent
contract, never this repository's own development *process* — the amendment
flow, critic-ledger rounds, and the assertion-provenance hook are declared
only in this repository's own checked-in files and are not scaffold
templates (`docs/decisions/0002-the-governance-apparatus-is-the-method-not-the-product.md`).
This bounds §4 below: a candidate that would smuggle *this project's own
process* into the seed or menu (rather than a portable filesystem
convention) is out of scope regardless of how often it is observed here.

---

## 2. Method and sources

Two source types, kept structurally apart per the task's confidentiality
constraint: public conventions (named, cited by URL) and private
observations (two private consumer projects, referred to only collectively
as "a private consumer", without distinguishing between them — no name,
domain, person, or path identifying either is used below or anywhere in
this document).

| # | Source | Type | What it shows |
|---|---|---|---|
| 1 | Diátaxis | public convention | tutorial / how-to / reference / explanation split — https://diataxis.fr/ |
| 2 | arc42 | public template | 12-section architecture doc, incl. "Architectural Decisions" as one section among many — https://arc42.org/overview/ |
| 3 | MADR / adr-tools | public convention | one-file-per-decision under `docs/decisions/`, `NNNN-title.md` — https://adr.github.io/madr/ |
| 4 | Keep a Changelog | public convention | single running `CHANGELOG.md`, dated sections, closed vocabulary of change types — https://keepachangelog.com/en/1.0.0/ |
| 5 | Kubernetes KEPs | public repo convention | `keps/sig-*/NNNN-title/` per-proposal directories — https://github.com/kubernetes/enhancements/tree/master/keps |
| 6 | Rust RFCs | public repo convention | `text/NNNN-title.md` for *accepted* RFCs only — https://github.com/rust-lang/rfcs |
| 7 | Python PEPs | public repo convention | `peps/pep-NNNN.rst`, one file per proposal, auto-indexed — https://github.com/python/peps |
| 8 | Django | public repo convention | `docs/releases/X.Y.txt`, one file per shipped version, instead of one changelog — https://github.com/django/django/tree/main/docs/releases |
| 9 | Ansible | public repo convention | `changelogs/fragments/*.yaml`, one small file per PR, merged at release time — https://docs.ansible.com/projects/antsibull-changelog/changelogs/ |
| 10 | OpenSpec | public tool convention | `openspec/changes/<name>/{proposal,design,tasks}.md` + `specs/` deltas, archived on completion — https://github.com/Fission-AI/OpenSpec (already the shape of this repo's own unregistered `openspec/` tree) |
| 11 | Google SRE postmortems | public practice | dated incident write-up: summary, timeline, root cause, action items — https://sre.google/sre-book/postmortem-culture/ |
| 12 | Runbook vs. playbook | public practice (multi-source) | living, in-place-edited operational procedure, distinct from a decision record — https://www.cortex.io/post/runbooks-vs-playbooks, https://medium.com/@squadcast/runbooks-vs-playbooks-a-guide-to-understanding-operational-documentation-d111027b7761 |
| 13 | Handoff documents | public practice (multi-source) | dated or single-overwritten transition snapshot — https://whatfix.com/blog/handover-documentation/, https://www.simplethread.com/handing-off-a-software-project/ |
| 14 | GitLab handbook | public practice | one durable knowledge base for process/policy, not dated — https://handbook.gitlab.com/ |
| 15 | Private consumer project | private, observed | docsystem observed privately at directory level only; observations below are attributed to "a private consumer" without saying which |
| 16 | Private consumer project | private, observed | same as 15 |

Sources 1–14 are public and cited by URL; 15–16 are private, read at the
directory-tree and filename level only (no content bodies), per the task's
confidentiality constraint. A private companion note (not published) holds
the raw observations.

---

## 3. Observed conventions, per source

- **Diátaxis** (1): four documentation *purposes*, not directory names —
  tutorial, how-to, reference, explanation. No single canonical directory
  layout; projects that adopt it typically nest under `docs/tutorials/`,
  `docs/how-to/`, `docs/reference/`, `docs/explanation/`.
- **arc42** (2): one file (or a numbered section series) per architecture
  doc; "Architectural Decisions" is section 9 of 12 — i.e. arc42 treats a
  decision record as a *subsection* of one architecture document, not a
  directory of many, which is the opposite shape from MADR.
- **MADR / adr-tools** (3): `docs/decisions/` (or `docs/adr/`),
  `NNNN-title.md`, one immutable file per decision, optionally an index
  generated from all of them. This is exactly this project's own `adr`
  class shape.
- **Keep a Changelog** (4): one root `CHANGELOG.md`, sections
  `## [X.Y.Z] - YYYY-MM-DD`, closed vocabulary `Added/Changed/Deprecated/
  Removed/Fixed/Security`.
- **Kubernetes KEPs** (5): one numbered directory per enhancement proposal,
  under a SIG subdirectory; a KEP's status (`provisional`/`implementable`/
  `implemented`) lives in its own front matter, not in its location.
- **Rust RFCs** (6): proposals are PRs against `text/`; only *accepted*
  RFCs land as files there — an unaccepted proposal leaves no file, so the
  directory is a record of decisions, not of discussion.
- **Python PEPs** (7): one file per proposal, auto-indexed by a generator
  script from front-matter metadata (status, type, author).
- **Django** (8): release notes are **per-version files**, not one running
  log — the alternative shape to Keep a Changelog for the same
  "what changed per release" need.
- **Ansible** (9): changelog content is **per-PR fragment files**, merged
  into a release note at release time — a build-time input, not the
  published artifact itself.
- **OpenSpec** (10): a change is a self-contained directory with a
  proposal, an optional design doc, a task checklist, and delta specs;
  completed changes move to `changes/archive/`. This is structurally
  identical to what this repository's own `openspec/changes/<name>/` already
  does, unregistered in the path dictionary.
- **Google SRE postmortems** (11): dated, one per incident, fixed shape
  (summary/timeline/root cause/action items), stored as Google Docs in the
  source material — the *practice* is public, its storage location is not a
  filesystem convention to borrow from.
- **Runbook vs. playbook** (12): both are living documents edited in place;
  neither is dated or superseded the way an ADR is — multiple sources
  explicitly warn the runbook/playbook distinction is a convention, not a
  standard, and terminology varies by organization.
- **Handoff documents** (13): a snapshot at a transition point; some teams
  keep one file overwritten each time, others date each one. Universally
  described as informal and a substitute for a live state store — which
  matters for §4's recommendation.
- **GitLab handbook** (14): one large, continuously-edited, non-dated
  knowledge base; the opposite lifecycle from an ADR or a changelog entry.
- **Private consumers** (15–16): between them, observed at directory level
  only: dated verification write-ups (the same *kind* of artifact this
  project's own `report` class already holds — this repository generated
  several `2026-09-0[12]-*-verification.md` reports this same week); a
  data-fixture area (inputs plus a manifest — not a documentation class);
  numbered pre-decision design drafts; plural per-change specs (the
  OpenSpec shape); per-version release notes (the Django shape); one
  running decisions log (the arc42 shape, against the MADR shape this
  project already uses); one running open-questions list; dated review
  folders with handoff and retrospective sub-folders; and a critic
  plugin's per-round folders.

---

## 4. Candidate taxonomy

Naming style follows the existing seed: short, singular, lower-case nouns
(`research`, `adr`, `report`), not phrases (`internal/scaffold/scaffold.go:50-63`).

| Candidate | Holds | Lifecycle | Typical dirs seen | Occurrences (sources) | New CLASS or @SCOPE? | Seed / Menu / Discard |
|---|---|---|---|---|---|---|
| `changelog` | Per-release, user-facing summary of what changed | Two shapes: one running file (append per release) or one file per shipped version; entries close at release, are never rewritten after | `CHANGELOG.md`, `docs/releases/`, per-version release-notes dir | 3: Keep a Changelog (4), Django (8), one private consumer (15–16) — one of the most universal OSS conventions in existence | new CLASS (distinct audience/lifecycle from `report`: user-facing and published, not internal audit output) | **Menu** — strongest candidate here; flagged as the closest thing to seed-worthy, but a seed change is its own amendment (per #235's task note) and is not decided in this document |
| `spec` | Plural, per-feature/per-change specification text (this project's own spec is a single tracked file, so its own use case doesn't need this class) | Created per change, authoritative once merged, superseded by its own next revision or archived | `openspec/changes/*/specs/`, `rfcs/text/`, `keps/sig-*/NNNN-*/`, `peps/`, a per-change specs dir (private) | 5: OpenSpec (10), Rust (6), Kubernetes (5), Python (7), one private consumer (15–16) | new CLASS | **Menu** — for adopters whose spec is naturally plural; registering the class is only a root mapping and carries none of ADR 0002's governance apparatus (the amendment flow itself is still not scaffolded) |
| `design` | Pre-decision solution write-up, reviewed before a decision is made | Drafted, revised, then promoted to a decision or superseded by a later draft | `docs/design/`, numbered design drafts (private), Google Design Docs, RFC processes that conflate design+decision | 4: one private consumer (15–16), Google Design Docs (industry-documented practice, no single canonical repo layout), Rust/K8s/Python RFC-style processes (5,6,7, though these conflate proposal+design+decision in one file) | would be new CLASS, **but see recommendation** | **Discard** — dissolves on inspection (§5): this project's own schema already has a slot for exactly this lifecycle stage, the `decision-package` artifact-link role (`docs/v0-spec.md:2113-2116`), attachable to an existing `research`-class artifact. A new class would duplicate machinery the schema already offers rather than fill a gap |
| `postmortem` | Dated incident/retrospective write-up: what happened, root cause, action items | Closed once action items land; never superseded, append-only history | `postmortems/`, `retros/`, retrospective sub-folders of dated review dirs (private) | 2: Google SRE practice (11), one private consumer (15–16) | would be new CLASS | **Discard** — overlaps the existing `report` class rather than needing its own: this project's own `work/reports` already holds exactly this shape of dated audit/verification write-up (this week's own `*-verification.md` reports are the same genre), and most real repos do not keep postmortems in a directory separate from general reports/docs at all |
| `runbook` | Living, in-place-edited operational procedure | Revised in place, not dated, not superseded by a new file | `runbooks/`, `docs/runbooks/` | 1: runbook/playbook industry convention (12), multiple articles but one genre; 0 private occurrences | new CLASS | **Menu only** — legitimate generic doc type, but unobserved in either private consumer (neither runs ops/IaC-heavy work) and not part of this tool's own bookkeeping domain; include in the menu for completeness, not a seed candidate |
| `handoff` | Session/agent-transition snapshot: current state, open threads, next steps | Either one file overwritten each transition, or a dated series; explicitly informal per every public source | a root-level handoff file, handoff sub-folders of dated review dirs (private) | 3: generic "handoff document" industry convention (13, multi-source), one private consumer (15–16), two shapes | would be new CLASS | **Discard, on principle rather than absence of evidence** — every public source describing this convention calls it a stopgap for state that isn't tracked anywhere durable; this project's own practice already treats a handoff file as something that stays gitignored/local rather than tracked (a decision this session's own working context reflects), because the tracker's whole thesis is that state belongs in queryable rows, not prose snapshots. Seeding or menu-listing a tracked `handoff` class would normalize the exact anti-pattern this tool exists to replace |
| `decisions-log` (single running log, vs. MADR's one-file-per-decision) | Same content as `adr`, different authoring shape | Append-only running log rather than immutable per-decision files | a single running decisions-log file (private) | 1: one private consumer (15–16) only, against the opposite and more widely attested MADR shape (3) already adopted here | not a new class — an alternative *authoring style* for the existing `adr` class | **Discard** — a single-adopter shape contradicted by the broader public convention this project already follows; the owner's standing principle (prefer the general contract over one shaped by a single adopter) resolves this without a fork |
| `open-questions` | A running list of undecided forks | Continuously edited, no closing event of its own | a single running open-questions file (private) | 1: one private consumer (15–16) only; usually a *section* inside a design/research doc elsewhere, not a standalone convention | not a distinct class — content, not a filesystem convention | **Discard** — single adopter, and this project already has a structural equivalent (`story block --reason` plus a `NEEDS-TRIAGE`-routed task, `.claude/rules/selftracked.md`) that keeps the same information in the tracker rather than in a file |
| `example` | Worked, runnable illustration of usage | Living, revised alongside the feature it illustrates; no dating or closing event | `examples/`, a plugin's worked-example dir (private) | 2: one private consumer (15–16), near-ubiquitous public convention (not separately cited here — same genre as Diátaxis's "tutorial" purpose, source 1) | would be new CLASS | **Discard** — source-adjacent, not process-tracking: it evolves with the shipped code the way a `src` root does, which the spec already tells an adopter to add themselves (`docs/v0-spec.md:1900-1907`), and no §5.8 artifact-link role names it distinctly (closest is the generic `output`) |
| `corpus` / data fixtures | Input data + provenance notes for a specific pipeline | Static once frozen; revised only when the pipeline's inputs change | a data-fixture dir with inputs, a manifest and provenance notes (private) | 1: one private consumer (15–16) only | not a documentation class | **Discard** — data, not documentation; single adopter; out of the path dictionary's own scope statement (§5.2's "artifact classes") |
| `.critic-ledger`-style round folders | Per-round critic/fix-ledger artifacts | One folder per round, closed when the round converges | a critic plugin's dated per-round folders, a gitignored working area in this repository and observed once privately | 2: this repository and one private consumer (15–16) | not a general filesystem convention — a specific plugin's own working area | **Discard**, explicitly per ADR 0002: this is process apparatus belonging to a specific tool's adoption, not a portable documentation shape any project organically converges on |

---

## 5. Recommendation

**Seed changes recommended: none.** No candidate here clears the bar for
touching the five-class D14 seed — the seed is deliberately minimal
(`internal/scaffold/scaffold.go:49`), and per #235's own task note "any seed
change is its own amendment" (`./bin/selftracked show 235`), so even the one
candidate that comes closest (`changelog`, by occurrence count and
universality) is left for a future amendment to decide, not asserted here.

**Recommended for the stage-4 menu, as additional CLASS offerings beyond
the current seed:**
1. `changelog` — strongest evidence (§4), user-facing, near-universal.
2. `spec` — for adopters whose specification is naturally plural (OpenSpec/
   RFC/KEP/PEP-shaped), distinct from this project's own single tracked
   `docs/v0-spec.md`.
3. `runbook` — legitimate generic type, offered for completeness even
   though unobserved in either private consumer.

**Recommended against, with reasons already stated per-row in §4:**
`design` and `postmortem` (both dissolve into existing schema machinery —
the `decision-package` role and the `report` class respectively), `handoff`
(contradicts the tool's own thesis), `decisions-log` and `open-questions`
(single-adopter shapes with a stronger general alternative already in use),
`example` and `corpus` (out of the path dictionary's own domain), and
`.critic-ledger`-style round folders (explicitly excluded by ADR 0002 as
process apparatus, not a portable convention).

**No fork reaches the owner from this document.** Every candidate that
could plausibly have been a genuine seed-vs-menu-vs-discard judgment call
dissolved under research — either against this project's own schema (design,
postmortem), against its own stated seed-minimalism and amendment-gating
(changelog), against a governing ADR (`.critic-ledger` folders), or against
the owner's standing "prefer the general contract over one shaped by a
single adopter" principle (decisions-log, open-questions, corpus, runbook's
seed candidacy). What remains is a menu-only addition (`changelog`, `spec`,
`runbook`), which is squarely inside #235's own stated scope ("its note is
explicit that any seed change travels as its own amendment").

---

## 6. Open points

1. **`changelog`'s seed candidacy is a live question for a future
   amendment**, not settled here: its occurrence count and universality are
   the strongest of any candidate in this document, but seeding it is out of
   #235's scope by its own task note and needs its own proposal.
2. **Whether the stage-4 menu should also let an adopter *rename* a menu
   class** (e.g., calling `spec` something else) is a plugin-proposal UX
   question, not a taxonomy question, and is left to that proposal.
3. **The `decision-package` role's fit for `design`-shaped content** (§4) is
   this document's own inference from the schema, not something exercised
   against a real corpus; a future story that actually offers `design` via
   `link --role decision-package` should confirm the fit holds in practice
   before treating this as closed.

---

## Verification commands

```
./bin/selftracked show 235
./bin/selftracked show 234
./bin/selftracked paths ls
grep -n 'path dictionary\|path_dictionary\|CLASS@SCOPE' docs/v0-spec.md
sed -n '1897,1907p' docs/v0-spec.md
sed -n '2099,2131p' docs/v0-spec.md
grep -n "init seed (default scope" docs/v0-spec.md
sed -n '1,90p' internal/scaffold/scaffold.go
grep -n 'stage 4\|layout\|taxonomy\|five-class\|menu\|#235\|#234' \
  openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md \
  docs/research/2026-09-03-plugin-install-stages-and-rulings.md
ls docs/decisions/
cat docs/decisions/0002-the-governance-apparatus-is-the-method-not-the-product.md
```
