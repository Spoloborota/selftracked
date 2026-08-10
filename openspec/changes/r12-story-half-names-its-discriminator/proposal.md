# Change: R12's story half names its discriminator — a DISSOLVED story matches through its own terminal row or the epic's import row

Status: **accepted** · owner ruling on task #142 (`#135` facet b), given
2026-08-10 and recorded in the task's events trail · closes the design
question amendment `r12-names-what-a-matching-event-is` left open at rev
3.63 and rev 3.64 restated · security-class per the critic protocol §8 (a
detection control's coverage) · review tier FULL (plan §5) · accepted by
delegated ruling under the PO #139 autonomous regime 2026-08-10,
overridable until push · applied to the spec the same day

## Proposal

Target: `docs/v0-spec.md` §7 R12's row — the clause that today states the
DISSOLVED-without-ledger discriminator as an **open design question**
("separate rowless-forgery from lawful legacy import, or record the
accepted residue — is the routed code task's design question, the owner
ratifying the outcome") — and the entity reference sentences carrying the
same open question (E-EPIC's invariant (e) residue clause, §10.1's
`import` row).

Delta: R12 gains a **story half** for DISSOLVED stories, on the
**symmetric provenance discriminator**. A DISSOLVED story matches through
either

- **its OWN terminal worklog row** — `story dissolve` appends a DISSOLVED
  row, and `epic dissolve`'s cascade appends one per auto-dissolved story,
  so every verb-produced DISSOLVED story carries one; or
- **the epic's `import` events row** — the row §10 already obliges the
  importer to write for every epic that is terminal or received worklog
  rows, matched on entity and event alone, its detail never read.

A DISSOLVED story with **neither** is red. **DONE stories stay R6's**,
which already cross-checks them bidirectionally against a DONE worklog row
with commits; R12 does not duplicate that.

Why this shape and not another: it is the discriminator the **landed epic
half already uses** — an `import` events row matches without reading
detail, precisely so lawful legacy corpora are not false-positived. A
legacy corpus whose explicit `stories` section declares a DISSOLVED story
with no ledger carries that epic's import events row by the same §10
obligation, so it matches; a raw-SQL writer who flips a story to DISSOLVED
writes neither the worklog row nor the import row, so it does not. The
alternative the rev-3.63 text offered — record the whole case as accepted
residue — leaves the one story-level forgery signature undetected while
the epic and task halves are watched, and the asymmetry would be in the
control's coverage rather than in what it can implement.

**The import-side half discovered at landing time (spec rev 3.70).** The
"by the same §10 obligation" claim above did not hold as written: the
importer wrote the per-epic import events row only for epics that are
terminal or received worklog rows, so a stories-only `--legacy` corpus
declaring a DISSOLVED story into a non-terminal, non-worklogged epic
imported lawfully and then went red under the new story half (probed
empirically before the fix). The obligation is therefore widened as this
amendment's import-side half: the importer writes the row also for every
epic that **received a terminal story row** (§10 and §6.2's `import` row,
rev 3.70; `epicEvents` in `internal/verb/import_insert.go`), which is what
makes the discriminator's lawful-corpus arm true.

Code is **routed to the R12 code landing** — the next commit of this same
story, which also carries the `r12-scopes-detail-correlation-to-epics`
rule-text comment re-wording. TC-IMP-07's flip rides that landing.

## Evidence anchor

Owner ruling, task #142's events trail (`git show
HEAD:.selftracked/dump.sql`, events seq 610, 2026-08-10): "R12's story half
covers DISSOLVED via the symmetric provenance discriminator — a DISSOLVED
story matches through its OWN terminal worklog row (story dissolve appends
one) OR the epic's import events row; a story with neither is red. Forced
by symmetry with the landed epic half (import rows already match without
reading detail); legacy corpora carry the epic import event so no false
positives; DONE stories stay R6's (bidirectional). Code rides the run (R12
story half + TC-IMP-07's flip)."

Code, read this pass: `internal/rules/rules.go:318-356` — `r12()` queries
`tasks` and `epics` only; no story clause exists, which is what the routed
landing adds. The producers the discriminator relies on are
`docs/v0-spec.md` §5.7's ledger-seeds-itself comment (`story dissolve`
appends a DISSOLVED row), §6.2's `epic` row (the cascade appends one per
auto-dissolved story) and §10's per-epic `import` events obligation
(amendment `import-events-obligations-match-the-writer`). The open
question this closes is quoted from `docs/v0-spec.md` §7 R12 at rev 3.68.
