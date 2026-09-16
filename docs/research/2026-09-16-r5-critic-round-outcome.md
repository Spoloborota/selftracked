# Critic round R5 — the schema-version-3 amendment pack: outcome

Date: 2026-09-16. Object: `docs/research/2026-09-07-schema-bump-amendment-pack.md`
(the pack index) plus, as its sections in application order, the eight
proposals it names — `openspec/changes/tasks-carry-their-story`,
`criteria-carry-their-commits`, `link-carries-a-note`,
`show-prints-the-gate-and-the-block`, `stories-link-their-artifacts`,
`link-and-show-take-a-story-reference`, `r13-watches-the-standalone-task`
and `the-contract-says-when-a-link-is-made`. Mode `plan`. Pin `65eda00`;
HEAD at close `f52bbf4`. Task #307, epic `schema-review` story S2. Run
`2026-09-15-235250-r5-schema-pack`.

Panel: six `sonnet` critics, one per lens — **B** before/after integrity of
the pack's fenced Before/After pairs and their chaining, **N** normative
consistency of the obligations the pack installs across every home they
touch, **E** evidence and ruling validity of every rationale and
ratification, **M** migration and data safety of the shared schema
migration, **O** operability of the pack as written, and **S**
security-and-leak (the round's declared security lens).

## What the round did

The six lenses raised 22 findings — B 3, N 4, E 5, M 6, O 2, S 2 — two of
them blockers, M-1 and O-1. A pre-adjudication staleness sweep and the
fixers' own out-of-batch noticing across four fix batches raised the rest;
the ledger closed at 50 rows: 41 verified-landed, 4 refuted-with-reason, 5
awaiting-signature. Both blockers landed in the first fix batch and closed
verified-landed.

Before adjudication, mechanical probes fixed the ground the critics argued
over: a citation resolver checked every `path:line` citation in the pack
against the live tree, and targeted greps and a byte count checked the
pack's own numeric claims — rather than resting on the claims' prose alone.

Four fix batches landed, in order: `338cf65` (B1), `5255ce7` (B2),
`710c40b` (B3), and a fourth batch in two commits, `df807f3` (B4's text)
and `f52bbf4` (B4's measured values, taken last by an executor with a
shell rather than by the fixer or the adjudicator, because an earlier
batch had already staled one measured table before its own edits landed).
`make gates` exited 0 at `f52bbf4` with a clean tree both before and after
the run (checked 2026-09-16).

The round built three of its own gates rather than re-arguing each
recurrence by hand: one resolves every `path:line` citation the pack
carries and fails on a citation naming no file or landing past its file's
end; one checks every statement the pack makes about the schema version
against the landing the index's own section 6 fixes for the shared bump,
and that each of the pack's shared artefacts — the frozen DDL with its
`Steps` entry, and the shared v2 migration fixture — has exactly one
proposal that creates it; and one checks the 33 stale citation pairs a
full audit of all 92 spec-and-`PROMPT.md` citation occurrences in the nine
object files found (39 stale occurrences in all). Two recurring defect
classes were killed this way rather than fixed row by row: citation
unresolved (14 upheld rows besides the gate's own) and bump ownership (7
upheld rows besides the gate's own) — both gates green at HEAD.

Refuted, each with its one-line reason: **M-6** (the `stories.dod`
append's separator has no established meaning by the proposal's own
design point, and no Go code under `internal/` parses the `dod` column, so
no consumer exists to read a doubled separator as ambiguous); **E-1**
(the per-item ruling texts the finding called unreconstructable survive
verbatim across 25 commits of the tracked dump's history, including the
pack's own ratification commit — the critic's copy carried only HEAD, and
the round asked for no git history); **NB-206** (the cited Edit header's
Before block quotes exactly the two lines it cites; the off-by-one the
fixer read into it belonged to a different citation in the same critic's
report); **NB-208** (the two files the finding names are already-applied
proposals recording what a different, earlier amendment saw — not inside
this round's object).

## What the round found about itself

The candid finding of this round is about its own adjudicator, not about
the pack: five criteria it wrote were defective, and every one was caught
by a different actor rather than by the adjudicator re-reading its own
work.

A citation-completeness finding's first criterion measured staleness over
the whole of `openspec/changes/`, where 170 proposals live, and named
thirteen literal citations where the finding itself claimed every
citation in the pack was affected — the fixer returned it
criterion-unworkable rather than force a fix through an unworkable
measure, and a full audit that followed found the true scope: 39 stale
occurrences across 33 file-and-literal pairs in the nine object files, not
the thirteen first named.

A pair-count finding's first criterion demanded the removal of a dated
figure that the finding's own text called true as written — the criterion
contradicted the finding it was meant to close, and was rewritten to state
the pack's current count beside the dated one rather than replace it.

A byte-count criterion froze a measured value as a literal inside its own
definition of done; a later batch's other edits to the same file moved
that value before the criterion was ever checked, so the criterion became
unsatisfiable by any correct state of the object — caught by the first
verification pass, and closed by re-deriving the criterion in a
value-independent form.

And the round's own precedent file once recorded a false ground for
narrowing a definition-of-done gate after that gate had already fired: it
claimed a phrase collision between the gate's check and a quoted owner
ruling that, re-derived at three separate revisions of the file, never
existed. A fresh verifier re-derived the claim from the file itself, found
it false, and the narrowing was reverted; the precedent entry was
corrected in place rather than rewritten, so the wrong ruling stays
visible beside its correction.

Two further, smaller self-findings: the citation gate itself has a blind
spot it did not disclose — it does not parse a bare `:line` continuing an
earlier path written on the same line — and a targeted probe over all nine
object files found exactly one citation of that shape past its file's end,
carried to the owner as residue rather than silently absorbed as covered.
And the pack's own byte table was staled twice by the round's later edits
to the same files, which is why its final measured values were taken last,
after every text edit had landed, by an executor with a shell who was
neither the fixer nor the adjudicator.

## What waits on the owner

Five rows are nominated to the residue register, review-by 2026-10-16,
none in a pre-ratified residue class:

- **NB-401** (minor) — one proposal's own summary of what it touches
  mislabels the section its language edit falls in, and never names the
  privacy-list span a sibling edit in the same proposal touches; every
  individual edit heading in the file still cites the right lines.
- **NB-402** (minor) — the same proposal's status claims every edit not
  separately listed carries the text its file holds today, but one edit
  it does not list in fact depends on two earlier proposals landing first.
- **NB-403** (minor) — a reference document quotes the project's privacy
  list in a form the pack rewrites, and the pack's own note about needing
  to refresh that document does not name this occurrence among the ones
  it lists.
- **NB-405** (minor) — one proposal's status names the spans a sibling
  proposal leaves untouched and omits two spans this round itself added;
  the claim it supports stays true regardless.
- **NB-404** (major) — a proposal's citation into the code names a line
  range that runs past the end of the file it names, after a prior,
  unrelated split moved the code the citation was pointing at. When it
  was nominated, the correct citation needed 26 bytes more than the dead
  one and the proposal had 7 bytes free under its size-class ceiling; a
  fresh verifier's look concluded it is real residual risk — not a blocker
  (the wrong range is self-evidently impossible to any reader, since it
  names a line past the end of a file a fraction that long) and not
  trivially fixable within that headroom. The round's closing rewrite of
  the proposal's Status then freed 35 bytes, so the fix now fits (42 bytes
  free). The row therefore reaches the owner with two options rather than
  one: a single-id correction, or ratification as residue.

None of the five is of the security class.

The round also produced a set of traps recorded for the critic-ledger
project's own usage notes — a record of round mechanics worth keeping for
future rounds, not a finding about this pack. Its placement in those notes
is the owner's act; it is named here only so the owner knows it exists and
awaits that placement.

Signed 2026-09-16. The owner ratified NB-401, NB-402, NB-403 and NB-405
as accepted residue in one act, and ordered NB-404 corrected rather than
ratified. The correction landed as a single-id batch, `f3c25b8`, which
re-points the citation pair to the exact spans of the two functions it
names, `internal/verb/tasks.go:178-196` and
`internal/verb/tasks_show.go:53-104`; the proposal now stands 16 bytes
under its class ceiling, and the index's byte table, which that edit and
the closure's Status rewrite had each staled, was re-measured after both
(`1cac3c7`, `fbb99c8`). A fresh verifier confirmed the correction and the
table, the recount printed the closable bucket with zero non-terminal rows
out of 50 — 42 verified-landed, 4 refuted, 4 accepted as residue — and the
ledger state moved to closed on that date. Everything else this document
says about the round stands as written.

## Backlog and triage candidates

The pack's measured figures — a byte table, a pair count — are anchored in
its own prose to the commit they were measured at, by design; any later
edit to a proposal stales them again, exactly as happened twice inside
this round. A freshness gate that checks a measured claim's anchor commit
against the file's actual last edit would close this permanently rather
than leaving it to be caught by chance in a future round.

The pack's Before/After quoting convention is inconsistent in a smaller
way: some quotations reproduce a full line, others deliberately quote a
truncated tail, with no stated rule for which applies when. Nothing in
this round rested on the difference, but a future editor of the pack has
no written guidance either way.

Proposal 1 stood 7 bytes under its size-class ceiling after this round's
fix batches, and 42 bytes under after the closing Status rewrite. That is
room for NB-404's correction and little more: any further correction to
that proposal has almost nothing to spend without trimming something else
first, so its implementation-time Application addendum, not a further
edit to the proposal body, is where such corrections belong from here.

## Limits of this round

This round ran in plan mode: nothing was applied to the codebase, and the
pack it reviewed still only describes code to be written. Its three gates
are built for this pack specifically — keyed to its own directory names,
its own application order, its own citation set — and carry no claim to
generalize past it. The round's second verification pass was
residue-scoped to ten ids and one fresh verifier by the owner's own word,
not a literal repeat of the first pass's three-way split; nothing wider
than that scope was independently re-verified in the second pass.

Verification: pass 1 ran three verifiers across batches B1–B3, 26 landed,
0 partial, 1 not landed (a byte-count row whose criterion the round's own
later batches had already staled), all 187 of the batches' 187 deleted
lines walked with no fix-loss found. Pass 2 ran one verifier over batch
B4's rows plus the reverted gate-narrowing finding and a whole-object
consistency check between the index's sections and the eight proposals'
Status sections, 8 landed, 2 partial (the same byte-count row, now
re-adjudicated to a value-independent criterion, and its duplicate), 0 not
landed, all 37 of the batch's deleted lines walked with no fix-loss found,
and the project's privacy-list chain confirmed intact end to end with both
inventory homes naming the same surfaces.

No finding of this round was closed out-of-scope-by-contract.

The security lens raised two findings, both upheld and both landed and
verified; a third, fixer-noticed row over the same privacy inventory was
also landed and verified. No security-class row was refused or accepted
as residue this round, so no blind re-check of a refusal was owed.

Two stops reached the owner mid-round, neither a blocker: whether the
round may correct the ratified proposals in place (answered yes, with the
2026-09-08 ratification standing over the corrected text and each
correction recorded in the proposal's own Status), and, after the first
verification pass reported a high fix-injection rate on two of the three
initial batches (22.2% for `338cf65` and 20.0% for `710c40b`, as the
recount printed them when the owner was asked; a later recount prints
25.0% for `338cf65`, because one of its rows was afterwards credited to
the fourth batch, which shrank that batch's denominator), whether a
fourth batch beyond the
round's own three-batch limit was warranted for the eight rows still open
(answered yes, together with narrowing the second verification pass to
that batch's residue).

This document is the citation this round's closure targets need: task
#307, task #292's own note, the eight proposals' `Status` sections (each
now naming this document), and one line on the umbrella task #277 — each
of those is a tracker or spec write the orchestrator performs separately,
never restated here as already done.

## Autonomy retro

| Stops | Near-stops | What helped | What to add or refine |
|---|---|---|---|
| Two stops went to the owner, neither a blocker: before the first batch, whether a review round may edit ratified proposals (answered: yes, in place, ratification standing); after the first pass, a high injection rate with the three-batch limit reached and eight rows open (answered: a fourth batch and a residue-scoped second pass). Both blockers were fixed in the first batch. The stop rule was reached at the second pass with the clean-pass streak unmet; exit family residual-risk; five rows await ratification. | Five defective criteria by the adjudicator, each caught by a fixer's back channel or a fresh verifier; a proposal running at 62 and then 7 bytes under its class ceiling, where even the closure's Status marker fitted only because the stale "round postponed" clause was the one rewritten; a four-wave cascade of fixer-noticed findings. | Confirm-or-kill probes before any ruling (they refuted E-1 and M-6 and grounded the rest); two class-kill gates that held later variants inside their classes; a third gate built from a full citation audit; an executor with a shell for measured values; the fresh look before queueing a major nominee; negative controls run against the pre-round text whenever a gate was changed. | A criterion must never embed a measured value; scope every grep criterion to the object's file list, never a directory; the staleness sweep and the citation gate must parse bare `:line` continuations; never edit a gate while a verifier is reading it; a round that will edit ratified proposals should carry the owner's ruling in its contract before it opens. |
