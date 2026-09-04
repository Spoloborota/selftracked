# Working in this repository

selftracked is a local-first self-tracking system for small AI-agent crews:
a SQLite database plus a Go CLI with a fixed verb set, a deterministic SQL
dump tracked in git, and a path dictionary. The project is self-hosted:
`.selftracked/` tracks it, and `selftracked prime` (or `STATE.md`) says how
far it has got. Revision numbers are deliberately absent from this file:
each document states its own.

## Read these before doing anything

| Artifact | What it is |
|---|---|
| `docs/v0-spec.md` | The specification: the single authoritative description of v0. |
| `selftracked prime` / `STATE.md` + `PROMPT.md` | The living project state and the working contract — read first in every session, update the tracker last. |
| `docs/research/` | The evidence base. Every design decision in the spec cites a document here. |
| `docs/decisions/` | Accepted ADRs, including the ones that say a thing is deliberately *not* done. A finding that contradicts one is a proposal to supersede it — the amendment flow, not the fix flow. |

## Non-negotiables

1. **The spec is authoritative.** A deviation from `docs/v0-spec.md` is
   written as a change proposal under `openspec/changes/<name>/` and
   reviewed before the deviating code merges — never as a code comment, a
   task note or a silent choice. An approval given in conversation is not
   an amendment: the proposal exists first, the code lands after. One
   change is one directory holding exactly one `proposal.md` with four
   parts: **rationale** (why, with evidence cited to file and line),
   **inline delta** (the exact before/after text of every edit, in the
   proposal itself, no parallel tree), **status** (accepted / applied, and
   the review tier), **ratification** (the owner's ruling, quoted, dated).
   No `tasks.md`, no `design.md`; tracking lives in `.selftracked/`, never
   in the change directory. (The convention is D-EP15 of the frozen
   `docs/v0-execution-plan.md`; history only.)
2. **Every obligation is accounted for.** Added scope needs a tracker record
   (story, task or criteria row) and, if the spec did not ask for it, an
   amendment whose applier re-walks the affected obligations.
3. **Done means a command exited 0**, with the evidence in the tracker
   (worklog `gate`/`review`, criteria `evidence`) and re-run by a
   fresh-context reviewer. An agent's assertion is not evidence.
4. **The implementing agent never edits its own stage's scope or definition
   of done.** Those changes travel the amendment flow.
5. **Reviews report, they do not fix.** Read-only, evidence-cited, no
   proposals; privacy, security and spec deviations are ratified by the
   owner. The installed `critic-ledger` plugin is the only critic procedure
   here (the owner's user-level CLAUDE.md names what it leaves to the
   owner); every earlier or in-house scheme is retired. The lenses this
   repository adds to every round are in `.claude/critic-lenses.md`.
6. **Commit freely, never push.** Publishing is the owner's act alone: never
   run `git push`, never suggest a workflow whose next step is one.

## Scope discipline

The stage or story in progress is the session's goal. Anything outside it —
the owner's request or your own discovery — is named out loud, then routed:
under ~15 minutes and unblocking → do it now; otherwise → a tracker task
(`selftracked create`, `park` if deferred; worth an epic → propose one),
written immediately, not at the session's end. Switching is the owner's
explicit choice; on silence, park it and return.

## Decision forks — research first, ask only what survives

A fork between designs, fixes or readings of the spec is never taken
straight to the owner. First an options research is run, as a dated
document under `docs/research/`: where the fork came from, what each reading
costs or breaks, each claim cited `file:line`. Standing principles already
given: prefer the most general contract over one shaped by a single pilot;
facing an ambiguous corpus, refuse and ask the author rather than guess. A
fork the research dissolves (one option left standing; the others
contradicted by code, an accepted ADR or an earlier ruling) is reported and
work continues; a fork that
survives reaches the owner in the format of the owner's user-level
CLAUDE.md ("Presenting decision forks to me"). In batched mode (the owner's
choice per epic) the surviving forks are put to the owner in one sitting, and
an amendment counts as accepted when an independent verifier returns
ACCEPTABLE and the text follows the ruled option.

## Conventions

- Everything committed — documentation, code, comments, commit messages,
  quoted decisions — is in English. An owner's ruling given in another
  language is recorded in English by meaning, never pasted verbatim.
- Research, review and analysis results are dated documents under
  `docs/research/`, not conversation.
- Durable documents never duplicate state a verb or `STATE.md` can print;
  numbers quoted from the database carry an `as of dump <sha12>` anchor;
  dates come from the clock or git, never from a session's narrative. The
  full authoring rules are in `PROMPT.md` (spec §9).
