# ADR 0002: the governance apparatus is the method, not the product

- **Status:** accepted
- **Date:** 2026-08-30
- **Deciders:** repository owner

## Context

`selftracked init` scaffolds a tracker from templates under
`internal/scaffold/templates/`: the `staticFiles` table
(`internal/scaffold/scaffold.go:60-72`) writes PROMPT.md, AGENTS.md, the
ADR/research/work READMEs, the ADR template, `.claude/rules/selftracked.md`,
`.claude/skills/selftracked/SKILL.md`, and `.claude/settings.json`; the
`hookFiles` table (`internal/scaffold/scaffold.go:138-141`) writes the
tracked `pre-commit`/`post-commit` hooks. `scripts/check-installed-copies.sh`
gates three of those pairs byte-for-byte against this repository's own live
copies — as of commit 74c1bfe it reports "3 guarded pairs identical to their
templates" and exits 0 — so this repository's PROMPT.md, skill, and rule are
provably the same thing an adopting repository would receive, not a drifted
descendant of it.

What an adopter does *not* receive: grepping
`internal/scaffold/templates/` for `openspec` and for `critic` returns no
matches for either term. The amendment flow that routes a spec deviation
through `openspec/changes/<name>/`, the critic-ledger round protocol, and
the assertion-provenance Stop-hook (`.claude/hooks/assertion_check.py`,
removed with its rule on 2026-09-04 by owner ruling) are
declared only in this repository's own checked-in `.claude/CLAUDE.md` and
`.claude/hooks/`, none of which is a scaffold template or a generated file.
A second repository running `init` gets the tool and the agent contract, not
this repository's development process.

## Decision

We will keep the amendment flow, the critic-round procedure, and the
assertion-provenance hook as this repository's own method for developing
selftracked, and we will not fold any of them into `init` or the scaffold
templates. What `init` installs is the agent contract (PROMPT.md, AGENTS.md,
the rule, the skill) and the tracker itself; how a given repository is
allowed to change its own conventions is a decision that repository's owner
makes, not one the tool ships pre-made.

## Consequences

Easier: one install path stays honest — everything `staticFiles` and
`hookFiles` write is genuinely portable, verified byte-identical to what
this repository runs, with no unstated governance opinion riding along
inside it. An adopter reading the generated PROMPT.md is reading the whole
contract, not a partial one with hidden process debt.

Harder: an adopting repository that wants to change selftracked's own spec
has no in-repo flow handed to it — it inherits none of the amendment
discipline, critic rounds, or assertion checks that keep this repository's
own spec changes reviewed. `docs/v0-spec.md` stays authoritative for the
tool's behavior regardless; only the *process* for proposing a deviation is
absent elsewhere. A crew that wants this repository's rigor has to author it
themselves, or copy the non-generated files by hand.

This locks in a boundary, not a gap to close later: `init` scaffolds a tool,
not a methodology. Extending the scaffold to carry governance is a distinct
proposal against `internal/scaffold/`, not a default this ADR implies.

## Evidence

`docs/research/2026-08-30-v0-state-and-direction.md`;
`docs/research/2026-07-24-pilot-import-rehearsal.md`.
