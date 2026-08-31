# Living-spec lifecycle: methodologies, and where this repo stands

- **Date:** 2026-08-31 (from `date`).
- **Question:** the owner asked how established methodologies handle a living
  specification that grows unboundedly — in particular the transition moment
  where one spec is baselined/frozen and a successor starts — and what that
  implies for `docs/v0-spec.md` (4180 lines, 131 merged change proposals
  under `openspec/changes/`, counts as of this document's commit).
- **Method:** web research (sources linked inline) plus a read of this repo's
  own governance record. No decision is taken here; any change to the spec's
  lifecycle is the owner's and would itself travel the amendment flow.

## 1. Classic engineering baselining (IEEE 830 → ISO/IEC/IEEE 29148)

ISO/IEC/IEEE 29148:2018 supersedes IEEE 830-1998; a **baseline** is a
requirements set formally agreed and locked at a point in time. Change after
baselining goes through a **Change Control Board**: every proposed delta is
reviewed, and if accepted the requirement set is **re-baselined** — baselines
are versioned snapshots, not a single mutable document. Cited re-baseline
triggers: customer-requested change, scope change, correction of an error in
the existing baseline. The "freeze" is a governance gate (nothing ships
against a moving target), never a response to document *size*.
Sources: [IEEE 830](https://standards.ieee.org/ieee/830/1222/),
[ISO/IEC/IEEE 29148](https://www.iso.org/standard/45171.html),
[Change control board](https://en.wikipedia.org/wiki/Change_control_board)

## 2. RFC succession vs. living standard

**IETF:** an RFC, once published, is never edited. A later RFC `Obsoletes:`
it (full replacement) or `Updates:` it (partial amendment); the obsoleted RFC
becomes Historic. A new version of an established standard restarts the
entire track — succession is expensive and deliberate, which is exactly why
RFCs stay small and single-purpose.
**WHATWG** rejected this: a single **Living Standard**, continuously edited,
no version numbers. W3C's Recommendation Track wants the opposite — fixed,
dated snapshots — and the two reconciled in 2019 by W3C endorsing WHATWG's
living text. Trade-off: living standard = always current, but no stable
citation point; RFC succession = citable, auditable history, but with real
per-succession overhead and staleness between successions.
Sources: [IETF RFC process](https://www.ietf.org/process/rfcs/),
[IESG on Historic](https://www.ietf.org/blog/iesg-statement-designating-rfcs-historic/),
[W3C+WHATWG 2019](https://www.w3.org/blog/2019/w3c-and-whatwg-to-work-together-to-advance-the-open-web-platform/)

## 3. 2024–2026 spec-driven-development tooling

- **OpenSpec** (Fission-AI) — the closest analog to this repo's own flow
  (which hand-rolls OpenSpec's delta convention per
  `docs/research/2026-07-18-spec-to-execution-planning.md`). Upstream
  OpenSpec organizes the spec **by domain** (one file per subsystem), merges
  delta proposals in, archives the change folder. Its docs give **no**
  guidance on freezing or splitting a grown spec — the domain split *is* the
  anti-monolith mechanism; a single multi-thousand-line file is the case the
  convention exists to prevent. A community extension
  (`spec-driven-with-adr`) patches the rationale-loss gap: temporary
  scaffolding (proposal/design/tasks) is archived, durable artifacts (spec +
  ADRs) are kept — ADRs carry the "why", the spec stays lean and carries only
  the current "what".
- **GitHub Spec Kit** — same delta idea, heavier phase-gate ceremony.
- **Kiro** (AWS) — per-feature specs (`requirements.md`/`design.md`/
  `tasks.md` per feature, EARS syntax); there is no single growing spec, so
  the freeze question does not arise — a feature spec is superseded when the
  feature is redesigned.
Sources: [OpenSpec](https://github.com/Fission-AI/OpenSpec),
[ADR+OpenSpec pattern](https://intent-driven.dev/blog/2026/04/29/spec-driven-development-with-adr/),
[Spec Kit vs Kiro](https://codemyspec.com/blog/spec-kit-vs-kiro),
[Kiro specs](https://kiro.dev/docs/specs/)

## 4. Product practice: versioned docs and ADRs

Docs-as-code handles version growth by cutting a branch/directory per release
(Docusaurus-style versioned docs): the freeze is the release cut, immutable
history plus a new mutable head — the same shape as RFC succession, workable
only when the spec tracks releases. ADRs (Nygard 2011) are the append-only
complement at decision granularity: one immutable numbered file per decision,
superseded rather than edited — the mechanism several sources name for
pulling rationale (the main ballooning agent) out of a mutable spec.
Sources: [Docusaurus versioning](https://docusaurus.io/docs/versioning),
[Nygard, Documenting Architecture Decisions](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions),
[adr.github.io](https://adr.github.io/)

## 5. The four lifecycle patterns, with triggers and failure modes

| Pattern | Freeze/split trigger | Known failure mode |
|---|---|---|
| **A. Living standard** (WHATWG) — one document, amended in place forever | None, by design | The document outgrows its readers; WHATWG survives only because "HTML" is really several living standards split by subsystem |
| **B. Frozen-baseline succession** (ISO/IETF) — close the document, start a mutable successor, old one immutable and citable | An external milestone needing a stable citation point (release, sign-off), or ISO's listed triggers; **never size alone** | Succession overhead paid repeatedly with no stability payoff if triggered by heaviness; frozen history must stay findable or current rules disconnect from their "why" |
| **C. Modular split by subsystem** (OpenSpec domains) | A seam that already exists in the *system*, which the monolith fails to reflect | A wrong seam yields cross-file contradiction and duplication; useless when the bloat is one cohesive domain's accumulated rationale |
| **D. Core spec + append-only ADRs** | Bloat diagnosed as rationale/history bloat specifically | Does nothing for genuine requirement-count bloat; needs write-time discipline or rationale creeps back |

## 6. Where this repo stands (verified against its own record)

- The spec runs pattern **A** with OpenSpec-style deltas: one authoritative
  document (D-EP3), amended via `openspec/changes/<name>/proposal.md`
  (`docs/v0-execution-plan.md` §2.1), revision history inside the spec
  itself.
- A freeze *of growth* is already ruled: the 2026-08-30 survey's verdict is
  "freeze and adopt — the specification stops growing except where a live
  adoption produces friction or a defect is found"
  (`docs/research/2026-08-30-v0-state-and-direction.md`). This is a WHATWG
  document that stops receiving features — not a pattern-B baseline: nothing
  is closed, no successor starts.
- The **only standing trigger** for revisiting the one-document form is
  D-EP3's revisit clause: after the first post-v0 feature epic
  (`docs/v0-execution-plan.md` §2.1). No document anywhere envisions a
  "v0.1 spec" — every `v0.1` mention in the spec defers a feature, not the
  document.
- Pattern **D** has a foothold already: `docs/decisions/` exists with two
  accepted ADRs, and the amendment flow archives rationale per change — but
  the spec still carries substantial inline rationale (its densest rows run
  to thousands of words), which is D's diagnosed bloat class.

## 7. Synthesis (assessment, not a decision)

- Pattern B — a hard freeze plus a successor spec — is the one the sourced
  literature itself warns against triggering on size alone, and this repo has
  no external milestone (release line, sign-off) demanding a citable
  baseline yet. The first tagged release (#226) would be the first honest
  candidate for such a milestone if one is ever wanted.
- The heaviness complaint maps to patterns C and D, and the repo's own
  governance already names the moment to decide C: D-EP3's revisit trigger,
  the first post-v0 feature epic. OpenSpec's upstream domain layout shows
  what the split would look like; §11's integration layer and §5's data
  rules are examples of seams that exist in the system today.
- D is adoptable incrementally without any structural change: new amendments
  land their rationale as an ADR (or in the archived proposal alone) and
  write only current behavior into the spec — the `spec-driven-with-adr`
  discipline. It does not shrink the existing text, but it caps the growth
  class that produced most of the 4180 lines.
