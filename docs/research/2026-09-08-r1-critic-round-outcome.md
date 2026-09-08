# Critic round R1 — the S5 process amendments: outcome

Date: 2026-09-08. Object: the text in force at the round's pin `f0d6ef7` of
the three S5 amendments of epic `process-review` and the rule homes they
installed — the three proposals under `openspec/changes/`, ADR 0003, the two
research documents of 2026-09-05, `.claude/critic-lenses.md` §0,
`.claude/CLAUDE.md` (non-negotiables 1 and 5 and the Conventions bullets),
`openspec/README.md` "Size class", `docs/v0-refactoring-testing-spec.md` §6,
the working-loop skill with its template and golden copy, and the scaffold
content test. Mode: `plan`. Tier: FULL, five lenses.

This document is the round's tracked record: every fact below is stated here
rather than referred to elsewhere.

## What the round did

Five read-only critic lenses ran in parallel over the object — normative
consistency, evidence validity, operability, security-and-leak, and a
skill-delta regression lens — and raised 21 findings. Sixteen more entered the
ledger from the fixers' out-of-batch observations, from the orchestrator's own
staleness sweep and from the two verification passes, for 39 rows in all. Of
those, 30 were upheld and 9 refuted.

Four fix batches were applied by separate fixer agents, each batch committed on
its own, each preceded by a read-back from a fresh actor and followed by
`make gates` and `make check-copies` at exit 0:

- `402b91f` — the two 2026-09-05 research documents state a tier tally that
  re-derives (the earlier figure had been measured by a same-line-only search
  that lost two proposals whose declaration wrapped), cite a line range that
  resolves, and stop attributing a criterion to a source that does not carry
  it.
- `ecaef71` — the two rules become executable from their own homes: the
  sweeping-round rule regains its grammar, the size-class ceilings gain byte
  values and a named command, the tier's verifiability stops resting on a path
  no clone can resolve, `CONTRIBUTING.md` stops instructing the trailer the
  conventions forbid, and a dead commit reference in the scaffold test is
  replaced by a reachable one.
- `500fe6f` — the citation the previous batch had re-staled inside the same
  round is re-pointed, and `CONTRIBUTING.md` reconciles its two instructions
  about trailers by naming the DCO sign-off as the one trailer the repository
  keeps.
- `e826f10` — a research document's citation of non-negotiable 5 lands on
  non-negotiable 5, and the security lens counts its own facets.

Two verification passes followed, each by a fresh verifier that was given the
criteria and the diffs but never a fixer's account of what it had done. Both
walked the full deleted-line list of all four commits — 28 lines, judged 28 of
28, no obligation found deleted without a successor. Seventeen rows are
`verified-landed`; no row came back PARTIAL or NOT LANDED in either pass.

## What the round found about itself

Three of its own rows exist because a fix of this round created the defect the
next finding names. The sharpest is the citation one batch corrected and the
next batch re-staled by editing the file that citation points into. That is the
`citation-drift` class, six upheld rows of it, and the round's conclusion is
that no further hand-fixing kills it: only a mechanical check over `path:line`
citations in tracked prose would.

The second verification pass found, independently of the first and blinded to
its report, that correcting the tier's verifiability in the rule home left the
same clause saying something incompatible in its two other homes — an accepted
ADR and a ratified proposal, neither of which a review round may edit. Two
findings, one from each pass, name it. That is a second class,
`rule-home-divergence`, and it too is carried with a named gate rather than a
fix.

## What waits on the owner

Eleven rows are queued as residual risk and wait for a signature; one more was
accepted under a disposition the round contract had pre-ratified. Each names
the reason it could not be closed inside a `plan` round rather than the effort
it would have taken:

- Two gates the repository does not have: a check that every `path:line`
  citation in tracked prose resolves at HEAD, and a check that two homes of one
  normative clause do not disagree. Building either is implementation.
- The verifiability clause now reading differently in `.claude/critic-lenses.md`
  than in ADR 0003 and in the proposal that ratified it. Closing it is an
  openspec amendment the owner ratifies, and that amendment is also what
  ratifies the wording this round already landed in the rule home.
- Four questions of ruled design, not of consistency: which admissible domain
  lenses a MEDIUM round may pick from; whether the tier rule binds edits to its
  own rule homes; who triggers the pre-publication sweep and on what event; and
  which of two spec-class texts governs when they define the tiers by different
  properties.
- Two process gaps with no mechanical check behind them: nothing compares an
  applying commit against the inline delta it was ratified as, and nothing
  enforces the proposal size ceiling.
- One security-class row, which by rule can close on no pre-signature and needs
  the owner's live word: six commits inside the round's scope carry an
  AI-harness co-author trailer that the rule now in force forbids, in a public
  repository. An independent re-checker, given the finding and the object but
  not the adjudicator's reasoning, returned a partial agreement: it confirms the
  six commits and the rule text, and adds that four of them predate any such
  rule while the other two were made inside a window in which the rule then in
  force explicitly permitted the trailer, so none broke a rule that existed when
  it was written. On the security question specifically it disagrees with the
  framing: the trailer names no person, no account, no machine and no path, and
  discloses nothing beyond what a tracked file already states about this
  repository, so it reads the row as a convention mismatch rather than a
  disclosure. Its recommendation is to accept the published history as it
  stands. The only alternative is a rewrite of already-published commits, which
  is the owner's act alone.

## Limits of this round

The round ran one round, four fix batches and two verification passes. Its
contract allowed three fix batches plus one micro-batch for trivially fixable
findings raised late; the fourth batch met every quantitative condition of that
allowance but its two findings came from a fixer's observation rather than from
a verifier, so the allowance covers it by intent and not by its words. That gap
is recorded rather than read away.

The advisory residual-defect estimate for the round is 36 against 20 distinct
findings raised by the lenses; it is reported and acted on by nothing.

Nothing in this document supersedes an accepted ADR or a ratified proposal. The
rows that would require one are named above as needing an amendment, which is
the flow non-negotiable 1 reserves for them.
