# selftracked v0 — entity & state reference

Revision 64, 2026-12-04.

Status: this is the **spec-derived oracle** for selftracked v0 — epic
`stabilization`, phase 1. It catalogues every entity the specification
defines and models the full lifecycle of every stateful one, so that a
later audit can compare the *model* against the *implementation* without
the model having been read off the implementation first. Its content was
derived from exactly two **authoritative** sources: `docs/v0-spec.md`
(DRAFT revision 3.44) and the one accepted decision record,
`docs/decisions/0001-hostile-clone-filesystem-containment-is-out-of-scope.md`.
A third document is cited for **format only**, never for a claim about
behaviour: `docs/research/2026-07-26-entity-lifecycle-modeling-practices.md`,
whose recommendations 1–3, 6 and 7 shape the card and table conventions
below; its recommendations 4–5 (switch and pairwise coverage) belong to
phase 3, and no test design appears here. No source file, test, generated
document or database was consulted, by design: an oracle that has seen the
implementation cannot testify about it.

## Revision history

**Revision note.** The paragraph above describes **revision 1**, and it was
true of it. Revision 2 applies task #99: the corrections the two phase-2
divergence audits established against revision 1's cells
(`docs/research/2026-07-27-model-vs-code-divergence-audit.md`,
`docs/research/2026-07-27-divergence-audit-second-pass.md`), and the
consequential edits named by the twenty amendment proposals the owner
ratified on 2026-08-09 — so the specification this document is read against
is now **revision 3.65**, not 3.44. Two consequences a reader must carry.
First, a correction that records **observed implementation behaviour**,
which no specification sentence grounds, carries a seventh provenance mark,
`audit:first-pass §N` / `audit:second-pass §N`, resolving to those two
documents; it is not a `spec:` claim and a later divergence against it is a
question for the audit, not for the specification. Second, where a
ratified amendment states a contract the code does not yet keep — the
amendments routed their code deliverables as tasks **#126–#135** — the cell
states **both**: what the binary does today and what the amendment obliges,
with the routed task named, because this document's readers include the
phase-3 test designers, who need today's truth as much as tomorrow's
obligation. No `SS-n` or `T-n` id is deleted or renumbered by this
revision; entries the corrections settle leave by the registers' own
`withdrawn — answered` / `withdrawn — misfiled` devices.

**Revision 3** applies task **#137**: the ratified audit corpus — the second
pass's §3 register refinements together with the first pass's §4 answers — is
folded into the two registers, which are from here the corpus's single home.
A live entry now carries, after its question, the implementation's **observed
answer** under the `audit:` marks. Recording is **not** ratification: the
entry stays live, and its question column unchanged, until a ratified
specification sentence answers it. Where a folded row carries detail beyond
its compressed corpus line — `SS-1`'s added tokens, `SS-44`'s failure matrix,
`SS-7`'s detail census, `SS-22`'s replacement trichotomy, `SS-41`'s
non-integer case — or where the compressed line mis-states a detail its own
underlying finding corrects (`SS-26`'s reachability wording), the material
was re-derived at fold time from the audits' archived, refuter-confirmed
working papers, and the fold-in record
`docs/research/2026-08-10-register-fold-in.md` names each finding and
reconciliation; the register text is the durable home.

**Revision 4** applies task **#138**: the seven silences the phase-3 test
designers met outside the registers are filed as `SS-60`–`SS-66` — as
**questions only**, in the register's original form, because the probes
that answered them ran after the ratified corpus closed and an
unratified observation does not enter a row (the evidence and each
candidate's routing live in
`docs/research/2026-08-10-138-register-candidates.md`; two candidates
dissolved as spec-derivable, one contradiction routes as task #140, two
amendment proposals park for the owner). The same revision declares two
beneath-table lists §2's enumeration had omitted — E-TASK §5.5.2's
`parked`/`updated_at` notes and E-INSTANCE §7.1.1's resolution-walk
bounds — closing the coverage-derivation gap the design's P1 rule had
patched around.

**Revision 5** applies task **#144**, a consequential pass and not a new
derivation. The hardening stage landed the first five of the routed code
deliverables, so the cells that stated **both** truths for them — what the
binary did and what the amendment obliged — now state the landed one. The
five: `#129`, the load door's closed `meta` key set and the three
configuration value domains (9cf2bad); `#128`, the path-root bound at
`paths set`/`paths move`/`import`, the single resolution base, and R2's
out-of-bound report (16ede76); `#126`, R11's existence,
repository-relative resolution and executable-mode check (cb85146);
`#135` facet (a), R12's epic-half matching predicate (723ebe4); and
`#127`, `epic dissolve`'s terminal-epic precheck ahead of the cascade
(5824221). Those cells lose their "today's binary" riders and read as
`spec:` claims — the amendment's contract is what the code now keeps —
naming `landed by #N` where a reader needs the anchor, and keeping the
`audit:` mark only where the cell still narrates what the audits found as
history. Cells whose contract is still unlanded keep their revision-2
form: `#130`–`#134` are untouched, and `#135`'s two open facets — the
terminal-story discriminator and the task half's detail correlation —
keep their unlanded framing, re-pointed at the owner questions that now
carry them, `#142` and `#146`. No `SS-n` or `T-n` id is added, deleted or
renumbered. The specification made the same pass in the same stage (its
rev 3.66, task #147) and it changed no contract — the derivation base
above is still the ratified set through rev 3.65, and this pass adds no
claim that a specification sentence or a landed commit does not carry.

**Revision 6** applies the S6-opening amendment-application landing, so
the specification this document is read against is now **revision 3.69**.
Nine amendments land there, all accepted by delegated ruling under the PO
#139 autonomous regime and overridable until push; this pass carries the
consequential cells for all nine.
The cells changed: **E-TLINK**'s invariants (b) and (d) — the DUPLICATE
re-affirmation replacing the edge inside `set-status`'s own transaction
(`duplicate-reaffirm-replaces-the-edge`, landed by **#93**), and
acyclicity read **per link type** (`cycle-scope-is-stated`);
**E-WORKLOG**'s producer list, its invariant (c) and §5.4.1 — the third
manual-append refusal (`--corrects` on a V-row) and the smaller-seq
clause re-homed from the verb to the insert
(`worklog-add-prose-matches-the-verb`) — and its `commits` attribute,
whose three-form domain is now gated at both writing doors
(`worklog-commits-shape-is-gated`); **E-STORY**'s Creation and §10's
producer rows — a materialized story taking the status its own ledger
implies, the `wip` refusal of a second mid-flight story, the DONE-only
`legacy:` conversion with its loud bounded drop, and the
worklog-implied terminal story placed outside the `--legacy` relaxation
(`import-prose-matches-the-landed-door`, landed by **#109**/**#117** in
1091648); **E-EPIC**'s and **E-TASK**'s R12 invariants and §10.1's
`import` row — the detail correlation scoped to epics with the task
half's residue accepted (`r12-scopes-detail-correlation-to-epics`,
**#146**) and the DISSOLVED-story discriminator named
(`r12-story-half-names-its-discriminator`, **#142**); and **§7**'s R11
passage — the chaining clause's executable-bit condition
(`chaining-clause-requires-executability`). Two register entries leave by
the register's own device, `SS-64` and `SS-65` **withdrawn — answered**,
and `SS-26`'s contract half is ratified while its entry stays live on the
unlanded code. Where an amendment routes its code, the cell says so and
keeps today's binary beside tomorrow's obligation in the revision-2 form:
the R12 story predicate, R11's chaining mode check, the `commits` shape
gate and the composed constraint messages are all unlanded at this
revision. No `SS-n` or `T-n` id is added, deleted or renumbered.

**Revision 7** applies the R12 code landing (**#142**, **#146**), read
against specification **revision 3.70**. The R12 story predicate revision 6
recorded as routed has landed — a DISSOLVED story matching through its own
DISSOLVED worklog row or the epic's `import` events row — so the three cells
that named it as routed now name it as landed: **E-EPIC**'s invariant (e),
§10.1's `import` row and the §10 events-obligations row. That last row also
carries the landing's import-side half: §10's per-epic obligation widens to
an epic that **received terminal story rows**, because the explicit `stories`
section is the one lawful producer of a terminal story with no worklog row,
and without the row that corpus — the shape the ruling declares lawful —
imported green and left `verify` R12-red. **E-TASK**'s invariant (e) needed
no change: revision 6 already carried the existence test as the rule's own
contract, and the landing only reworded the function's doc comment to say
so. No `SS-n` or `T-n` id is added, deleted or renumbered.

**Revision 8** is the accumulated-correction pass that the hardening batches
B5-L1 to B5-L5 owed this document, read against specification **revision
3.74**. Six corrections, each carrying its own source; none adds, deletes or
renumbers an `SS-n` or `T-n` id. (a) §2's exit-2 enumeration gains the
**external tool that could not run** — a class §6.1 added at rev 3.71
(amendment `external-tool-failure-names-its-class`, task #111) and this
document had no cell for. (b) `SS-26` records that its contract half's
**first code landing has happened**: the artifact-link constraint class
composes its messages (tasks #113/#156, batch B5-L2), so the entry's live
gap is now the remaining pass-through sites and not the whole class. (c)
`SS-16` records its **answer** — `paths set` on an existing (class, scope)
is the ratified upsert (amendment `paths-set-is-the-upsert`, task #118) —
and stays live on its third question alone, whether the verb creates the
root directory. (d) Both enumerations of the refused root shapes — §6.1's
containment paragraph and **E-PATH**'s attributes — gain the **backslash**
shape (amendment `path-roots-refuse-backslash`, rev 3.72). (e) The two
qualifications on `epic close`'s "complete blocker list" are corrected
(task #114 (c)): the numbering names the **conditions and not the print
order** — revision 2 read it as the emission order, and the implementation
emits (6) before (1) — and condition (3) contributes **at most one**
failed-runnable blocker, so completeness is a property across conditions
rather than within that one. (f) Two cells gain a line the same audit
exposed through task #115: **E-EPIC**'s `PAUSED × epic activate` records
that the transition blanks `status_note` while the events trail keeps the
pause reason, and **E-TASK**'s `IN-REVIEW` self-edge records that the
rewrite sits outside `tasks_inreview_exit_note`'s WHEN clause and is
therefore unguarded.

**Revision 9** is the correction pass batch B6-L7-A owes this document, read
against specification **revision 3.76**. Three corrections, none adding,
deleting or renumbering an `SS-n` or `T-n` id. (a) §9's `prime` sentence
recorded that neither `triage[]` nor `totals.triage` excluded parked tasks —
the defect filed as task **#97**; both now do, and the sentence states the
exclusion rather than the gap. The §11 and §12 register entries that
*withdrew* `SS-34` as a code bug are left as they stand: they record where
the finding came from and name #97 as its fix, which is still what happened.
(b) §9's `show <ref>` sentence extends the forward artifact listing to
**epic** references beside task ones (task **#110**) — the reader `show
epic:SLUG` lacked, though §6.2 already promised it. (c) **E-STORY**'s
status-transition row already spelled the story edit as `edit epic:SLUG/SID
--title/--dod/--consumes/--produces`; `--title` was accepted and silently
dropped until the amendment `story-titles-are-editable` (task **#95**, spec
rev 3.76) made the row true. No cell changes for (c).

**Revision 10** carries the accepted amendment
`landed-code-clears-its-riders` into this document. That amendment's
stated target was `docs/v0-spec.md` alone, so the oracle kept rider text
the spec had already cleared and the two documents contradicted each
other on landed behaviour; this pass is the amendment's follow-up
application, not a new decision, and it adds no derivation against a
later specification revision — revision 9's base stands. Eight sites,
none adding, deleting or renumbering an `SS-n` or `T-n` id, and no rule
content changed. (a) **E-WORKLOG**'s `commits` attribute (§5.4): the
three-form gate landed (task **#158**, batch B5-L3), both writing doors
screening through one predicate, so the cell no longer says the screen
stops at non-emptiness. (b) Two sites, §7.4.1's divergence-machine prose
and its sidecar-**absent** cell: the message alignment landed (task
**#132**, batch B5-L6), the three §8.4 arms sharing their recovery and
selecting-test texts. (c) **E-HOOKS** (§7.6): R11's chaining clause
enforces the executable bit (task **#157**, batch B5-L6), so the passage
states the landed check and keeps the pre-landing silence as history,
with `TC-HOOKS-49` re-pinned by that landing. (d) §7.8's staging-file
paragraph: the gitignore template names all four patterns (task
**#133**, batch B5-L6). (e) §10.1's `import` refusal row: the
unknown-section message names the format and the heading vocabulary
(task **#134**, S5). (f) Two withdrawn register entries whose closing
sentence still routed work — `SS-43` (§12, task #133) and `SS-65` (§12,
task #158) — say that the enforcement landed. Each task was read as
DONE and each enforcement confirmed in the code before its rider was
cleared.

**Revision 11** is the correction pass story **S9**'s own close round
owes this document: the round found two defects in **revision 10's own
text** and repairs both here. It adds no derivation against a later
specification revision — revision 9's base stands — and adds, deletes
or renumbers no `SS-n` or `T-n` id; no register entry is added or
removed, and no cell content beyond the two repairs changed. (a)
Revision 10's own paragraph did not let a reader arrive at the **Eight
sites** it claims: its item (b) bundled two loci silently where item
(f) named its two explicitly, so that item now names both — §7.4.1's
divergence-machine prose and its sidecar-**absent** cell. (b) One of
revision 10's own rider-clearing sentences left `TC-HOOKS-49`
"re-pinned" without the connector this document's convention gives it;
it now reads re-pinned **on** `spec:§7 R11`.

**Revision 12** is presentational and changes no cell: a pre-publication
review of what a stranger meets on the hosting platform found this
document's opening screen ran a long revision-history block with no
navigational heading, so that history and the provenance-grammar,
section-reference and contents blocks below it now carry headings of their
own. No existing line moved, nothing was reworded, and no `SS-n` or `T-n`
id was added, deleted or renumbered. The **Contents** list still enumerates
only the numbered sections, as its own lead sentence scopes it.

**Revision 13** applies one amendment to §2.2's invariant 2, whose text
quotes §8.1's framing clause verbatim and therefore ages with it: the
amendment `invalid-utf8-is-refused-at-every-text-door` (spec rev 3.82)
re-worded that clause's possessive — "the gate's one job" became "this
gate's job" — and added a **second** write-time rule on text bytes, the
UTF-8 validity refusal. The invariant's quote is refreshed to the landed
wording and gains a rider naming the second rule; its heading, "C0 and
DEL never enter the store", is deliberately not rewritten, the invariant
it names being still true. No card, no table cell and no `SS-n` or `T-n`
id is added, removed or renumbered, and the specification this document
is read against is now **revision 3.82**.

**Revision 14** applies one amendment to §10.1, the mirror table of
`import`'s obligations and refusals, which already carries one row per
reader-level refusal: `a-corpus-is-data-not-documentation` (spec rev 3.83)
adds the md-table reader's third such refusal — a known section heading or
a pipe row found inside a fenced or an indented code block — in the same
shape as its neighbours, naming the construct set, the code and exit, what
the message names, and the placement inside the reader, which the clause
states as the deliberate exception to the empty-corpus and UTF-8 checks
sitting above the reader selection. One row is added; no existing row
moves, no card and no invariant changes, and no `SS-n` or `T-n` id is
added, removed or renumbered. The specification this document is read
against is now **revision 3.83**.

**Revision 15** applies one amendment that answers this document's own
`T-7` and half of its `SS-12`: `a-criterion-can-be-corrected` (spec rev
3.84) gives `epic_criteria` the correction path it never had, a fourth
`criteria` subverb `edit` rewriting one row's text in place at the same
`seq` and resetting `met`/`evidence` on it. Three places change. E-CRIT's
**Deletion** field (§5.2 item 6) said "No verb edits criterion text
either" and now separates the two halves the amendment separates: the row
is still undeletable, the text no longer immutable. §5.1.2's epic-status
guard table gains one row, `criteria edit`, refused on all three terminal
columns exactly as `criteria add` and `criteria met` are — the door takes
no provenance carve-out. `T-7` is **answered** and `SS-12`'s second half
with it, both kept in place with their answers recorded, the way this
document records every answered entry; no id is added, removed or
renumbered, and no card, state or invariant beyond E-CRIT's Deletion field
moves. The specification this document is read against is now **revision
3.84**.

**Revision 16** applies one amendment that answers the last open question
of this document's own `SS-16`, and CLOSES that entry:
`paths-set-does-not-create-the-root` (spec rev 3.85, joint ruling on tasks
#171 and #37) rules that `paths set` does not create the root directory the
way `init` does and warns on STDERR instead — same stream as the overlap
warning, exit 0, row written — R2 continuing to report the row until the
directory exists. Three places change, all of them restatements of the same
question: `SS-16` (§12) records the answer and closes, and the two places
E-PATH's prose carried the open question — §6.3 item 5's `import`
paragraph and the `paths move` paragraph beneath the card — state the
answer instead. No `SS-n`/`T-n` id is added, removed or renumbered, no
card, state or invariant moves, and R2's own model is untouched: the
amendment changes neither its predicate nor its message nor its `--fast`
partition, and adds no ephemeral exemption. The specification this document
is read against is now **revision 3.85**.

**Revision 17** applies one amendment to §9's observation surfaces:
`show-surfaces-what-the-row-stores` (spec rev 3.86, two owner rulings on
tasks #30 and #42, bundled by the owner as one read-surface amendment)
gives `show` four columns the schema fills and no reader printed — a
DUPLICATE task's `dup_of` and a story's `dod`, `consumes` and `produces`,
each absent when unset, none of them clipped. Two places change: the
`show <ref>` row of §9's table gains them in both its cells, and §9.1's
reading rule that this text is "fetched per entity via `show`/`log`"
records that the redirect only now delivers — `show` omitted the DoD and
`log` clips it at 40 runes. No `SS-n`/`T-n` id is added, removed or
renumbered, no card, state or invariant moves, and no entry opens or
closes: this amendment answers no question of this document's own. The
specification this document is read against is now **revision 3.86**.

**Revision 18** applies one amendment to the argument surface:
`every-door-takes-the-form-the-tool-prints` (spec rev 3.87, two owner
rulings on tasks #43 and #22, directed by the #43 ruling to be carried as
one amendment). Every door naming an epic takes the bare slug **and** the
`epic:SLUG` form the tool itself prints, a leading `epic:` stripped once
above every verb body; the six story transitions and `story add` print
`epic:SLUG/SID` where they printed the bare pair; and `list --epic` /
`ready --epic` refuse a slug that names no epic instead of answering it
with an empty listing at exit 0. Three places change: E-EPIC's **Identity**
field states the epic half of the naming convention this document had
inherited silence on, E-STORY's states what the split pair does with it and
what the story verbs now print, and §9's `list` / `ready` row states the
refusal. No `SS-n`/`T-n` id is added, removed or renumbered, no card, state
or invariant moves, and no entry opens or closes. The specification this
document is read against is now **revision 3.87**.

**Revision 19** applies one amendment to the argument surface:
`the-gate-names-its-partition` (spec rev 3.88, owner ruling on task #46).
One place changes: §9's `verify` row, whose `--fast` cell described the
partition without saying what it costs at the commit boundary. It now
states that a red only full `verify` can see does not fail a commit, that
R1 is healed by the hook's own tail while R2, R3 and R5 commit cleanly and
stay red, and that a CI step running full `verify` against the tracked
tracker is what re-checks them. The hook cells of the pair table (§7.8) and
the R1-skip passage beneath it are untouched: they already state the skip
and its ground, and this amendment makes them more precise rather than
false. No `SS-n`/`T-n` id is added, removed or renumbered — `T-16`, the
skip list's silence about R16, stays open and is deliberately not resolved
here — no card, state or invariant moves, and no entry opens or closes.
The specification this document is read against is now **revision 3.88**.

**Revision 20** applies one amendment to §9's observation surfaces:
`ci-runs-the-gate-not-a-copy-of-it` (spec rev 3.89, two owner rulings on
tasks #81 and #79, the first directing that they travel as one
amendment). CI now invokes `make gates` instead of re-typing its recipes
as workflow steps, and the docs link check joins that target behind its
own red fixture. One place changes: §9's observation table gains a row for
`make gates` — the **doc-links step**, beside the installed-copy drift
step's row — stating the tracked-set file list, the refusal on a root
that is not a git work tree, the check's self-documented ceiling and the
fixture that proves it can fail. The drift-step row and §7.7.1's card are
untouched: this amendment neither extends that step's pair list nor
changes its behaviour. No `SS-n`/`T-n` id is added, removed or
renumbered, no card, state or invariant moves, and no entry opens or
closes. The specification this document is read against is now
**revision 3.89**.

**Revision 21** applies one amendment to §5.5's `list` surface:
`a-status-filter-reaches-the-rows-it-names` (spec rev 3.90, owner ruling on
task #31). One clause of `list`'s four flags is now stated: `--labels` is
the door back to the LABEL rows, and asking for them without it —
`--status LABEL` alone — is a `usage` refusal at exit 1 rather than an
empty listing, the two clauses `list` builds being unsatisfiable together.
Three places change: the LABEL row of the value-domain table, the
`list`/`ready` row of §9's observation table, and `SS-58` in §12, which
narrows rather than closes — the `--labels` facet leaves the entry and
what `--parked` and the rest of `--status`'s membership semantics admit
stays open. No `SS-n`/`T-n` id is added, removed or renumbered, no card,
state or invariant moves, and no entry opens or closes. The specification
this document is read against is now **revision 3.90**.

**Revision 22** applies one amendment to §7 R10's idle-clock trigger (b):
`the-idle-clock-starts-when-the-epic-does` (spec rev 3.92, owner ruling on
task #69). One place changes: the R10(b) passage now states the clock's
anchor — the **later of** the last non-correction worklog append and
`epics.created_at` — so an epic with no such append at all is idle only
once the window has passed **since it was created**, never from second
zero. No `SS-n`/`T-n` id is added, removed or renumbered, no card, state
or invariant moves, and no entry opens or closes. The specification this
document is read against is now **revision 3.92**.

**Revision 23** applies one amendment to invariant (c)'s IN-REVIEW
exit-note gap: `a-given-flag-carries-text` (spec rev 3.93, owner ruling on
task #172). Two places change, both narrowing the "no verb-side layer"
claim rather than retracting it: the invariant-(c) passage records that
`set-status` now refuses a given-but-blank `--note` `usage` at exit 1
before the transaction opens, while the trigger's own bare-emptiness test
— and the `TRIM` edit that would close it, parked against the first
§8.6 schema-version bump — is unchanged; and the later passage that had
asserted no verb-side layer exists is corrected to state that one now
does, strictly narrower than and composing with the trigger rather than
replacing it. No `SS-n`/`T-n` id is added, removed or renumbered, no card,
state or invariant moves, and no entry opens or closes. The specification
this document is read against is now **revision 3.93**.

**Revision 24** applies one amendment to `paths move --with-files`'s
`git mv` transport: `git-mv-needs-a-tracked-file` (spec rev 3.95, owner
ruling on task #38). Three places change: both prose descriptions of the
flagged file move now state the two-conjunct condition — a git repository
**whose index holds at least one tracked path under the root** — rather
than git-repository membership alone, since `git mv` reads the index and
previously refused an untracked root as an empty source directory while
it held real files; and §12's ADR-0001 out-of-scope row widens Class 1 to
name the `git ls-files -- <root>` precheck beside `git mv` itself, the
same roots crossing the same `--` boundary at both calls. No `SS-n`/`T-n`
id is added, removed or renumbered, no card, state or invariant moves, and
no entry opens or closes. The specification this document is read against
is now **revision 3.95**.

**Revision 25** applies one amendment
(`a-closed-vocabulary-value-is-a-verb-refusal`, spec rev 3.97, owner ruling
of 2026-08-13 on task #170); **four §12 entries withdraw and none opens** —
`SS-62` and `SS-66` answered by that amendment, `SS-61` and `SS-63` by
amendments that landed earlier and whose rows were never carried; **no
`SS-n`/`T-n` id is added, removed or renumbered**, no card, state or
invariant moves; and the specification this document is read against is now
**revision 3.97**.

**Revision 26** applies one amendment (`the-idle-anchor-has-a-reader`, spec
rev 3.99, task #204) to the observation half of E-EPIC: `epic show` and
`show epic:SLUG` now print `epics.created_at` — the anchor §7's R10(b)
measures its idle window from — as one text line above the sections and as
one `--json` key, unclipped and unreformatted. **§9's `epic list [--active]`
/ `epic show SLUG` row and §5.1.3 record the new reader, and field 3 of the
E-EPIC card gains one clause naming it**, because a stored attribute with a
reader and one without are different model facts. `epic list`, `prime` and
`state` are unchanged; **no `SS-n`/`T-n` id is added, removed or
renumbered**, no §12 entry opens or closes, no card, state or invariant
moves, and no state machine changes; the specification this document is
read against is now **revision 3.99**.

**Revision 27** applies one amendment
(`epics-created-at-is-bounded-and-shaped`, spec rev 3.101, task #203) to two
rows this document already owns. **E-EPIC's field 3** gains the column's
form and range guards: `created_at` holds §5's one stored timestamp form,
`2006-01-02T15:04:05Z`, judged by §7's R17 at both partitions, and an
explicit corpus value — plus the `close_sweep` the importer's derived branch
may anchor on — is refused at import when it is later than the import
moment. The card previously listed the column and its two cross-field CHECKs
and said nothing about either guard. **§10's import row "Two date bounds…"**
widens its stated scope: the pair no longer covers only the explicit date
field and the import-time fallback but every date the importer did not
derive, the epic's explicit `created_at` and `close_sweep` included; without
the widening the row is drift by construction. **No `SS-n`/`T-n` id is
added, removed or renumbered**, no §12 entry opens or closes, no card, state
or invariant moves, and no state machine changes; the specification this
document is read against is now **revision 3.101**.

**Revision 28** applies one amendment
(`the-dictionary-refuses-a-class-no-reference-can-address`, spec rev 3.102,
task #36) to one row this document already owns. **E-PATH's item 3** gains
the class/scope shape clause the card never carried: the two verb doors
refuse a CLASS[@SCOPE] token §4's reference grammar could not name
afterwards, including the reserved spellings `epic` and any class beginning
with `#`, and `import` — the third door — applies none of that gate, the
asymmetry the card previously left unstated. The card documented the `root`
bound in full and said nothing about `class` or `scope` beyond the §4 rune
bounds, so this is an addition and not a correction. **No `SS-n`/`T-n` id is
added, removed or renumbered**, no §12 entry opens or closes, no card, state
or invariant moves, and no state machine changes; the specification this
document is read against is now **revision 3.102**.

**Revision 29** applies one amendment
(`a-parked-filter-names-only-the-statuses-that-can-be-parked`, spec rev
3.103, task #188) to one row this document already owns. **`SS-58`** is
ANNOTATED, not rewritten: its closing sentence routed the `--status DONE
--parked` combination to task #188, and that facet is now stated — §6.2's
`list` row records that `--parked` beside a `--status` outside `OPEN` and
`NEEDS-TRIAGE` is a `usage` refusal at exit 1, the two statuses being the
domain §5's `parked` CHECK permits. The entry's remaining scope — `config
ls`'s reach, whether `--parked` restricts or merely includes, and whether
`--status` accepts a comma list — stands unchanged, so the entry does NOT
close. **No `SS-n`/`T-n` id is added, removed or renumbered**, no §12 entry
opens or closes, no card, state or invariant moves, and no state machine
changes; the specification this document is read against is now **revision
3.103**.

**Revision 30** applies one amendment
(`the-link-door-refuses-the-glyphs-the-projection-escapes`, spec rev 3.104,
task #208) to one row this document already owns. **E-ART's item 3** gains
the character constraint the card never carried: `class`, `scope` and
`relpath` refuse `<` and `&` at `link`, the door that creates an artifacts
row — §11.1's escaped set exactly, and deliberately no wider. The clause
lands on **Attributes & constraints** and not on **Invariants**, because an
invariant here is a property `verify` re-checks on stored rows and this
amendment adds no detection rule; stating it as an invariant would promise
a check that does not exist. The card previously stated the composite FK and
the `archived` domain and said nothing about the three columns' characters
beyond §4's rune bounds, so this is an addition and not a correction. **No
`SS-n`/`T-n` id is added, removed or renumbered**, no §12 entry opens or
closes, no card, state or invariant moves, and no state machine changes; the
specification this document is read against is now **revision 3.104**.

**Revision 31** applies one amendment
(`a-trail-reader-refuses-a-reference-that-names-nothing`, spec rev 3.105,
tasks #182 and #211) to two §9 rows this document already owns. The `log`
row and the `rel tree` / `rel cycles` row each gain the existence clause
their **Reading rules** cell lacked: both verbs resolve a caller-supplied
reference against its owning table before they read, and refuse the
already-shipped `not-found` at exit 1 rather than answering with an empty
collection at exit 0. The clauses land on **Reading rules** and not on any
card's **Invariants**, because `verify` re-checks nothing new here — the
rule binds a door, not a stored row. Each also records what the emptiness
now means, which is the half a reader of this document needs: an empty
trail, or an empty tree, at exit 0 is an entity that exists and carries
nothing. **No `SS-n`/`T-n` id is added, removed or renumbered** — `SS-48`,
the ordering silence both rows cite, stays open for both verbs and is not
closed by this change — no §12 entry opens or closes, no card, state or
invariant moves, and no state machine changes; the specification this
document is read against is now **revision 3.105**.

**Revision 32** applies one amendment
(`the-evidence-sink-normalizes-what-it-captures`, spec rev 3.106, task
#193) to the **E-CRIT** card's attribute listing, which is where this
document owns `evidence`. The column has **two provenances and one
guarantee**, and the listing said neither: on the `criteria met` path the
stored value is operator text that passed §8.1's write-time gate at the
door, and on the `criteria check` path it is the normalized capture of the
criterion's own subprocess output — every byte sequence and every rune that
gate's own predicates reject replaced by `U+FFFD`, the captured line
clipped on a rune boundary, and the gate asserted over the assembled value
before the write. The clause lands on **Attributes & constraints** and not
on **Invariants**: `verify` re-checks nothing new — R17 already scans this
column and is unchanged in set, predicate, message, severity and partition
— and what moved is what a verb may put there, not what the checker looks
for. **No `SS-n`/`T-n` id is added, removed or renumbered**, no §12 entry
opens or closes, no card, state or invariant moves, no state machine
changes, and the schema-level `CHECK (met = 0 OR evidence <> '')` remains
the only guard the database itself holds; the specification this document
is read against is now **revision 3.106**.

**Revision 33** applies one amendment
(`three-doors-compose-the-refusal-the-driver-used-to-print`, spec rev
3.107, task #28) to the cells that recorded WHICH LAYER speaks at three
raw pass-through sites. In §5.5.1's transition matrix, the twelve
`set-status` cells into and out of **LABEL** — the LABEL row's six, and the
`… LABEL` column of the other six rows — move from `X:matrix` to `X:verb`
with `screenLabelEdge`'s composed message named; the `self` cell and the
`reopen` column are untouched, this change screening no self-edge and
moving no `reopen` path. In §5.5.2's park matrix the five `X:check` cells
of the `park --why` column — IN-REVIEW, DONE, WONT-DO, DUPLICATE and
LABEL — become `X:verb` with the composed message named and the CHECK named
as the backstop; the `unpark` column is untouched, this change adding no
`unpark` guard. §2's `X:check` legend gains a third case for a verb
pre-check that composes the shape; the `X:matrix` legend is **not**
rewritten — the trigger still says exactly what it quotes to any writer
that reaches it — and gains one clause recording that `set-status` no
longer does. The E-TASK card's `parked` CHECK and §5.5.1's closure
paragraph each gain a clause to the same effect, and `SS-26` is
**annotated, not rewritten**: its narrowed gap is now the residue the §8.5
`load` door reaches, which `TC-STORY-25` and `TC-DIM-10` keep pinned. One
correction rides along that this amendment did not create: the OPEN row's
DONE and WONT-DO cells still said the binary emits raw CHECK text "filed as
task **#96**", and #96 landed as `requireClosingNote`; the sentence was
stale independently and is corrected in the same pass. **No `SS-n`/`T-n` id
is added, removed or renumbered**, no §12 entry opens or closes, no card,
state or invariant moves, no state machine changes, no exit code or JSON
`code` token moves, and every schema constraint named here stays in place;
the specification this document is read against is now **revision
3.107**.

**Revision 34** applies one amendment
(`text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108, tasks
#183 and #198) to §9's observation table and to §9.1's reading rules. §9 is
where a reader learns what a surface EXPOSES, and every text-mode row became
incomplete the moment the escape landed: `show <ref>`, `list` / `ready`,
`epic list` / `epic show SLUG`, `log <ref>`, `paths ls` / `config ls`, `rel
tree` / `rel cycles`, `criteria check SLUG` and the `prime` human digest
each gain the clause naming §11.1's rendered-invisible set and its
`\u{HHHH}` / `\x{HH}` form; the **`state` / `STATE.md` projection row**
gains the same clause plus the one only it needs — the render escape runs
**after** the Markdown escape the row already implied, and that order is a
tested property rather than a comment. The `prime` JSON row and the `dump`
row gain the mirror clause saying they are **not** escaped, with the
measured `encoding/json` behaviour named, because the asymmetry IS the
contract and a reader who has to infer it infers it wrong. One row is added
to §9.1. **No `SS-n`/`T-n` id is added, removed or renumbered** — §12's
register carries no entry on render escaping and this amendment creates no
new silence, the rule stating its own set, form and sinks — no card, state
or invariant moves, no state machine changes, and no write door's set is
touched: `U+2028` and `U+2029` join the sink's set and no door's. The
specification this document is read against is now **revision 3.108**.

**Revision 35** applies one amendment
(`close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store`, spec rev
3.109, task #210) to two rows this document already owns, both of which said
only that the bounds cover "the `close_sweep` a derived value may anchor on"
— true of the anchor and silent about the column. **E-EPIC's field 3** gains
the `close_sweep` column's own guards: it holds `epic close`'s day-only
form `2006-01-02`, judged by §7's R17 at both partitions with an **empty**
value exempt by the cross-field CHECK the card already lists, and a corpus
value reaching it through `import` is canonicalized to the UTC day of the
parsed instant or refused `date`. **§10's import row "Two date bounds…"**
records the second half at the door: the same field is canonicalized as well
as bounded, and the shared explicit-date helper refuses a parse whose UTC year
leaves the four-digit range the stored forms can express, an explicit
`created_at` held to that bound too. **No `SS-n`/`T-n` id is added, removed or
renumbered**, no §12 entry opens or closes, no card, state or invariant moves,
and no state machine changes; the specification this document is read against
is now **revision 3.109**.

**Revision 36** applies one amendment
(`the-timestamp-form-is-judged-in-every-column-that-holds-it`, spec rev 3.110,
task #209) to three rows this document already owns, each of which listed a
timestamp column bare while E-EPIC's `created_at` carried a stated guard.
**E-TASK's field 3** gains the form guard on `created_at` and `updated_at`,
**E-WORKLOG's** on `date` — with the note that the same amendment bounds the
importer's git leg, the one live writer that could have violated it — and
**E-EVENT's `at` sentence** gains the detection half its global invariant never
had: R17 re-checks the stored value, which matters most on the one column whose
append-only triggers make a stored value permanent. Only the **form** half of
E-EPIC's sentence travels: none of the three has a range guard, because no
corpus field reaches any of them. **No `SS-n`/`T-n` id is added, removed or
renumbered**, no §12 entry opens or closes, no card, state or invariant moves,
no state machine changes, and no write door's set is touched; the specification
this document is read against is now **revision 3.110**.

**Revision 37** applies one amendment
(`the-discard-is-announced-only-once-nothing-can-refuse`, spec rev 3.112,
task **#186**) to the two places this document states the `load --force`
discard's ordering. **E-DB's "Deletion" bullet** carried the qualifier "it
discards nothing until the dump **parses**" — the task **#98** boundary,
narrower than the bullet's own list, which already reached "a pre-rename
battery failure". The qualifier now names the §8.5 boundary and extends the
claim from the file to the message: the discard is announced only once every
gate has passed, and the bullet's quotation of §8.3 follows that section's
own rewritten sentence. The bullet's closing sentence — "The discard is the
last step, not the first" — is kept **verbatim**, since the amendment is what
makes it true of the announcement as well as of the file. **§7.8's pair
table** held the second copy: the `load --force` column of the "sidecar
matches the tracked dump" row stated the older ordering outright ("printing
the divergence summary first") and is aligned to the same wording; the three
rows below it defer to that cell with "(row 1)" and **inherit the new wording
unedited**. Without both edits the document would assert two contradictory
orderings about the same door. **No `SS-n`/`T-n` id is added, removed or
renumbered**, no §12 entry opens or closes, no card, state or invariant
moves, no state machine changes, and no write door's set is touched; the
specification this document is read against is now **revision 3.112**.

**Revision 38** applies one amendment
(`the-hook-refuses-to-overwrite-a-pulled-dump`, spec rev 3.114, task **#185**)
to the two places this document records the generated pre-commit's behaviour
in the externally-changed state. **§7.8's pair table** — the `pre-commit hook`
column of the "externally changed (the divergence case)" row — stated the
defect as current behaviour ("the hook does not refuse for this state"); the
hook now asks `prime --json` before the overwrite and refuses the commit, so
the cell states the refusal, keeps the half that is unchanged (`verify --fast`
still **skips R1**, so no red rc arises from the divergence itself) and states
why the row's `To` column still reads *stays externally changed*: nothing was
written. **`T-21` is resolved** — the tension was that both halves were stated
and no section named the step that reconciles them, and the step is now named
in §8.4 and shipped in §9's block; its id is kept for numbering stability, and
the register keeps the row with a resolved lead rather than deleting it.
**`SS-49` stays open** and gains one clause only: the hook no longer reaches
`state` in this state, so the silence is no longer reachable *through the
hook* — it stays reachable through a bare `strk state`, which is what
`SS-49` asks about and what this amendment did not ratify. **No `SS-n`/`T-n`
id is added, removed or renumbered**, no §12 entry opens or closes, no card,
state or invariant moves, no state machine changes, and no write door's set is
touched; the specification this document is read against is now **revision
3.114**.

**Revision 39** applies one amendment
(`each-edit-branch-refuses-the-flags-it-does-not-read`, spec rev 3.115, task
**#189**) to the three places this document records `edit`'s flag set as
un-split. **`SS-60` is marked withdrawn — answered**: the silence it filed is
exactly what §6.2's `edit` row now states, both halves — which flags apply to
which reference form, and what a foreign flag gets (refused, `usage`, exit 1,
before any write, the message naming the kind's whole foreign set). Its id is
kept for numbering stability, as `SS-61`–`SS-63` keep theirs; nothing cites it
as live. **§5.3.2's preamble** said §6.2 "does not split its flag set per
entity type" and then read the story set off the `stories` columns as this
document's own inference; the split is now the spec's statement, and the
sentence says so. **§5.5.2's preamble** carried the same assertion for the
task set and gains the same qualifier. **No `SS-n`/`T-n` id is added, removed
or renumbered**, no §12 entry opens or closes, no row is added and no table
cell is invented, no card, state or invariant moves, no state machine changes,
and no write door's set is touched; the specification this document is read
against is now **revision 3.115**.

**Revision 40** applies one amendment
(`the-loop-picks-the-story-prime-names`, spec rev 3.116, task **#87**) to
the three places this document walks `prime`'s payload. **§5.3.3**,
E-STORY's observation walk, and **§5.1.3**, E-EPIC's, both enumerate the
per-epic story tally; both gain **`next`** — the one story
`rules.StoryToOffer` returns for that epic as `{id, status}`, last inside
the object, no title, its `id` under the same §4 bound its neighbours
carry, IN-PROGRESS first because the WIP index admits one per epic — and
§5.3.3 states the invariant beside the notice it already records: `next` is
absent **if and only if** that epic carries `no-workable-story` in the same
payload. **§5.5.3**, E-TASK's observation paragraph, is where the top-level
`ready[]` is already identified as the task queue, and it gains the clause
naming it as distinct from `epics_active[].stories.ready[]` — the
distinction §11.3's pick step now relies on. **No `SS-n`/`T-n` id is added,
removed, withdrawn or renumbered**, no §12 entry opens or closes, no row is
added and no table cell is invented, no card, state or invariant moves, no
state machine changes, and no write door's set is touched; the
specification this document is read against is now **revision 3.116**.

**Revision 41** applies one amendment (`the-hook-copies-are-gated`, spec
rev 3.118, task **#199**) to the seven places that stated the size or the
membership of §16's installed-copy pair list, and adds one row and one
invariant. **§7.7**, E-SCAFFOLD: field 4(c)'s pair list, §7.7.1's scoping
paragraph, its transition table's `make gates` column header and its
`present, identical × init --force` cell, and §7.7.2's observation
sentence all move from **three** pairs to **five** — the tracked
`.selftracked/hooks/` pre-commit and post-commit joining them, with the
note each place now carries that those two are **E-HOOKS's file set**
(§7.6) reached by the step and not members of this card. §7.7.1's next
sentence — that every other member of the card has no drift detector at
all — stays true and is not edited. **§9**'s observation table: the
installed-copy row takes the same figure plus the content-not-mode scope
and the installed side's identity, and a **new row** records the
**spec-fence step**, beside the installed-copy and doc-links rows and in
their shape. **§7.6**, E-HOOKS, gains invariant **(f)**: for this
repository only, three of the generated `pre-commit`'s four copies are
held equal by machines, and the recovery direction differs by copy.
`SS-44`'s text takes the corrected figure; **the silence it records is
untouched**, the code's answer already covering a missing side for any
row. **No `SS-n`/`T-n` id is added, removed, withdrawn or renumbered**,
no §12 entry opens or closes, no card, state or state machine changes,
and no write door's set is touched; the specification this document is
read against is now **revision 3.118**.

**Revision 42** applies one amendment (`an-html-comment-is-data-to-the-reader`,
spec rev 3.119, task **#195**) to §10.1's row for the md-table reader's third
reader-level refusal, which the amendment widens rather than joins: an HTML
comment is the same door, the same `format` token, the same exit, the same
message shape and the same placement inside the reader, so a fourth row would
claim a fourth reader-level refusal where there are three. The row's title now
reads "A record hidden in a code block or an HTML comment", its construct set
gains the comment's start and end conditions (`<!--` as the line's first
non-space characters below four spaces of indentation, through the first line
containing `-->`, that line included, and to the end of the file where none
does), and the cell gains the precedence rule in both directions and the
one-line comment's residue. The ordinal is unchanged, the count of
reader-level refusals being unchanged. **One row is edited and none is added,
removed or moved**, no card, state or state machine changes, no §12 entry
opens or closes, and no `SS-n`/`T-n` id is added, removed, withdrawn or
renumbered; the specification this document is read against is now **revision
3.119**.

**Revision 43** applies one amendment
(`the-dictionary-door-refuses-the-glyphs-the-projection-escapes`, spec rev
3.120, task **#212**) to **one** row this document already owns — E-PATH's
item 3, "Attributes & constraints", whose class/scope clause gains the glyph
half of its constraint: `paths set` and `paths move` now refuse either half of
the `CLASS[@SCOPE]` token carrying `<` or `&`, §11.1's escaped set exactly and
the set §4 already refuses at the `link` door. The sentence lands inside the
class/scope enumeration and **before** the `import` sentence that follows it,
so the residue already stated there — `import` applies none of this gate, the
legacy-corpus edge accepted on 2026-08-13 — covers the new refusal without a
second clause. It goes on Attributes & constraints and **not** on Invariants,
E-ART's landed precedent and for its stated reason: an invariant here is a
property `verify` re-checks on stored rows, and this amendment adds no
detection rule. **No `SS-n`/`T-n` id is added, removed, withdrawn or
renumbered**, no §12 entry opens or closes, no card, state or invariant moves,
and no state machine changes; the specification this document is read against
is now **revision 3.120**.

**Revision 44** applies one amendment
(`set-status-refuses-a-status-outside-the-vocabulary`, spec rev 3.136, task
**#285**) to **two** places this document already owns. `SS-26` gains one
sentence, immediately before the sentence that names the gap the entry stays
live on: `set-status` now screens a target the closed task-status set does not
contain, its refusal naming the task, the token and the vocabulary, with no
driver text and no extended code — one more of the "remaining pass-through
sites" that entry records, landed. The `X:matrix` legend gains the same
carve-out its LABEL clause already carries, and states what the cell still
says: a matrix-illegal edge between two REAL statuses is the trigger's, in its
own voice, that amendment moving no edge. **No `SS-n`/`T-n` id is added,
removed, withdrawn or renumbered**, no §12 entry opens or closes, no card,
state or invariant moves, and no state machine changes; the specification this
document is read against is now **revision 3.136**.

**Revision 46** applies one amendment (`edit-gains-append-note`, spec rev
3.139, task **#272**) to **two** places this document already owns, as
riders and nothing more. The generic `edit` verb's flag set, quoted where
the criteria family's correction door is distinguished from it, gains
`--append-note` beside `--note`; and the story table's closing note, which
records that `--goal` and `--note` name no `stories` column, names the new
flag with them — it is a **task** flag, and the story branch refuses it in
the same whole-foreign-set message it already gives. The column itself is
untouched: `status_note` stays one overwritten column, `--append-note`
being sugar over the same write path. **No `SS-n`/`T-n` id is added,
removed, withdrawn or renumbered**, no §12 entry opens or closes, no card,
state or invariant moves, and no state machine changes; the specification
this document is read against is now **revision 3.139**.

**Revision 47** applies one amendment: the error object gains the
optional bounded `hint` and a help request prints the sub's page
(`help-is-a-page-and-a-refusal-points-at-it`, spec 3.146). **No `SS-n`/`T-n`
id is added, removed, withdrawn or renumbered**, no §12 entry opens or
closes, no card, state or invariant moves, and no state machine changes;
the specification this document is read against is now **revision
3.146**.

**Revision 48** applies task **#394**, a consequential pass and not a new
derivation: the eleven amendments of the schema-version-3 pack, which
named this document's cells as going stale and left them for one pass
(`stories-link-their-artifacts`, the bullet saying this document "is not
edited by this proposal or by any other member of the pack"). The
amendments, by specification revision:
`tasks-carry-their-story` (3.149), `criteria-carry-their-commits` (3.150),
`link-carries-a-note` (3.151), `show-prints-the-gate-and-the-block`
(3.152), `stories-link-their-artifacts` with
`link-and-show-take-a-story-reference` (3.153),
`r13-watches-the-standalone-task` (3.154),
`show-epic-prints-no-criterion-line` (3.159),
`moving-the-epic-never-carries-the-story` (3.160),
`a-story-link-is-read-where-its-siblings-are` (3.161),
`the-schema-section-is-gated` (3.162) and `four-columns-store-null`
(3.163). The cells changed: **§3**'s table count, thirteen, and the
E-ALINK row; **E-CRIT** — the `commits` column, its door, invariant (e),
the three-column reset of `criteria edit`, and what `epic show` and
`show epic:SLUG` print of it; **E-STORY** — `consumes` and `produces`
gone, the story's `edit` branch at two flags, the task↔story correlation
**schematic** where this document recorded it as conventional, and the
Observation field; **E-WORKLOG** — `gate` and `review` on an episode
line, and the NULL-column count; **E-TASK** — the `story` column with its
CHECK and composite foreign key, `create --story` and `create --home`,
the `edit` flag domains, the two re-homing columns of §5.5.2, and R13's
population, **standalone** OPEN tasks; **E-ART** and **E-ALINK** — the
third link table `story_artifacts`, the `--note` door, the story
reference at `link`, the reverse lookup and the live-home guard taking a
story's link; **E-META** and **E-SEQ** — their Deletion fields, §5 now
writing its triggers out — with **E-EVENT**'s invariant (a), which gains
the `events` pair's message; **E-EPIC** — what `epic show` prints, in its
Observation field; **E-DB** — the schema version, 3, and the count of
`WITHOUT ROWID` tables, ten of thirteen; **§8** — the `tasks.epic`, `role = 'home'` and
`commits = 'legacy: …'` rows; **§9** — the `show`, `epic show` and `stale`
rows and a new row for the schema-fence step of `make gates`; **§11** —
two deferrals lifted. Three register entries leave by the registers' own
devices: `SS-50` and `SS-51` **withdrawn — answered** (§6.2, rev 3.161 and
3.151) and `T-1` **withdrawn — answered** (§5, rev 3.162); `SS-17` loses
the literal reading that tension shared with it and stays live on its
silence, `SS-26` is narrowed to its CHECK-abort half, `SS-11` records
that the `link` row now presupposes its answer and stays live, and
`SS-60`, already withdrawn, records how two of the three
flag domains moved. **No `SS-n` or `T-n` id is added, deleted or
renumbered**, and no state machine changes: the pack adds columns, a link
table and readers, not a state. The specification this document is read
against is now **revision 3.163 for those eleven amendments**. The six
other amendments of the same span — `the-journal-record-names-its-shape`
(3.147), `the-journal-record-carries-correlation` (3.148),
`the-telemetry-verb-never-migrates` (3.155),
`the-hook-exception-states-its-reason` (3.156),
`the-journal-record-carries-the-trace-context` (3.157) and
`an-empty-allowlisted-variable-reads-as-absent` (3.158) — are **not
carried by this pass**: they concern the invocation journal and the
`telemetry` verb, for which this document holds no card and no row at any
revision, and two of them touch text a card here does model (the
generated `pre-commit` and the SessionStart guard at 3.147, the version
gate at 3.155). A reader comparing those cards against the specification
reads them as of revision 3.146.

**Revision 49** applies task **#403**, the consequential pass the amendment
`the-ignore-file-lives-in-the-instance` (spec rev 3.164) named in its code
obligations: the ignore lines are no longer merged into the repository-root
`.gitignore` but written whole into the instance's own
`.selftracked/.gitignore`, and the state renderer's staging file sits
inside the instance. Five passages move: the single-producer paragraph
ahead of §7.1, the E-SCAFFOLD card's exclusion of the ignore entries (§7.7,
now the instance's ignore file, judged by R18 and named by the drift gate),
the E-PAIR creation note (§7.8), the staging-file paragraph (§7.8, four
patterns all inside the instance) and the `SS-43` register row. No `SS-n`
or `T-n` id is added, deleted or renumbered, and no state machine
changes. The specification this document is read against is now
**revision 3.165 for the ignore file** (the amendment is rev 3.164;
3.165, `merged-means-the-instance-file`, restates its R18 reading); one
clause is taken from revision 3.169 and says so — the drift step naming
the ignore file as the install it does not compare
(`init-narrows-to-the-instance`). The other plugin amendments of that
span (3.166–3.171: the scaffold narrowed to the instance, the generated
documents retired to the plugin, the version gate) are **not carried by
this pass** — the E-SCAFFOLD card still models the pre-plugin member set,
read as of revision 3.146.

**Revision 50** applies task **#427**, the pass Revision 49 left owed: the
E-SCAFFOLD card (§7.7 with §7.7.1 and §7.7.2) shrinks to what `init` still
writes of it — the seeded class roots under `.selftracked/`, each with its
empty `.gitkeep`, and the instance's ignore file — following the amendments
`the-tracker-arrives-as-a-plugin` (spec rev 3.166),
`init-narrows-to-the-instance` (3.169) and `seeded-roots-survive-a-clone`
(3.177), with R18's reading of the ignore file as it stands at 3.180. By
the owner's ruling recorded on that task the plugin's files are **not
modelled by this reference**: the agent contract, the skills, the rule
text and the settings fragment ship in the plugin and are written by no
verb, and the class-contract READMEs, the ADR `_template.md`, the
instruction host's file and the settings file belong to the adoption
skill's stages; the card says so in its identity field and holds no
content, state or invariant for them. Six passages outside the card
follow: the E-SCAFFOLD row of the entity table (§3), the E-PATH card's
seed (§6.3: the five roots carry the instance prefix, and the opt-in
classes are named by the documents the layout stage offers), the two
creation notes that listed "the scaffold documents" among what `init`
writes (the single-producer paragraph ahead of §7.1, §7.8), the drift step's observation row
(§9: two pairs, and `.selftracked/.gitignore` as the install it does not
compare) and `SS-44`'s figure. No `SS-n` or `T-n` id is added, deleted or
renumbered. The card's state table keeps its three rows and five event
columns, so every cell coordinate a test-design row cites still exists;
what the cells say changes. The specification this document is read
against is now **revision 3.180 for this card and those passages**. The
rest of the span 3.166–3.180 — the plugin's hook scripts and version
gate, the adoption stages, R18's instruction-host and settings clauses —
is **not carried by this pass**: it concerns files this reference does
not model, or cards this pass did not open, which are read as of the
revision their own entries above state.

**Revision 51** follows the amendment
`schema-migration-is-honest-and-self-describing` (spec rev 3.183, task
**#412**) in one passage: the E-SIDECAR card's divergence table (§7.4) no
longer calls a database ahead of its dump "migration-crash residue" — the
state is also what a `load` of an older dump leaves, and no marker tells the
two apart — so the row names both causes, as §8.4 and §8.6 now do. The
header's new `since` field is not modelled here: the reference reads the
header through `schema_version` alone, as the loader does.

**Revision 52** applies task **#402**, the pass Revision 48 left owed: a
card for the invocation journal and the `telemetry` verb, E-JOURNAL
(§7.9 with §7.9.1 to §7.9.3), modelling the final state the specification
reaches at revision 3.197 rather than each amendment in turn — record
shape 5 (`the-journal-record-moves-to-shape-five`, 3.195), the drop file
(`telemetry-status-counts-dropped-records`, 3.196), the lockless residual
(`the-lockless-residual-names-a-claim`, 3.197), `corr` holding the trace
context alone with no correlation hook (3.192-3.194), and the verb that
never migrates (3.155). Of the six amendments Revision 48 named,
`the-journal-record-carries-correlation` (3.148) is history the card does
not model, its hook retired at 3.192-3.194; the others are read in their
current wording. Outside the card: the entity table (§3) gains its row and
its counts move to twenty cards, eight without a table; §7's preamble
counts nine subsections and names the journal directory among what the
instance's ignore file covers; the spec-silent register gains `SS-67`
(the cap and the prune age, which §6.1 does not number) and `SS-68`
(which call creates the journal, what a call outside a tracker does, and
whether `clear` resets the persisted switch). No other `SS-n`
or `T-n` id is added, deleted or renumbered, and no other card's state
machine changes. The specification this document is read against is now
**revision 3.197 for this card and those passages**; the generated
`pre-commit`, the SessionStart guard and the version gate, which
Revision 48 said read as of 3.146, are not reopened by this pass. The
test design (`docs/v0-test-design.md`) gains no journal cases: the
journal's tests cite §6.1 directly, and a test-design pass is its own
task.

**Revision 53** follows the amendment `schema-versions-are-not-enumerated`
(spec revision 3.208, task **#400**): the three passages that named the
schema versions an archive boundary of 0 and the closed `meta` key set
hold for, and stopped at 2 while the schema is at 3, now say "every
schema version so far" and "every version from v2 so far". No card's state machine
changes, and no `SS-n` or `T-n` id is added, deleted or renumbered.

**Revision 54** follows spec revision 3.203 (task **#426**), which
counts the header line in §8.2's dump diff: the two passages that still
said a status flip "diffs as two lines" now say three, the review
surface's row gives `create` three lines, `story done` four and
`story unblock` three, and the story card's `story done` diff is four
lines, as §8.2 says. No card's state machine changes,
and no `SS-n` or `T-n` id is added, deleted or renumbered.

**Revision 55** follows the amendment `a-schema-bump-is-an-explicit-act`
(spec revision 3.209, task **#413**): E-DB's `behind` row now migrates
through `migrate` alone and refuses every other verb `needs-migration`,
its rename-failure and race cells name `migrate`, as do the sentinel
quotation, the lifetime and E-SIDECAR's `matches` row, the bulk-producer
row, the §8.5 step-5 quotation and the exit-2 refusal list, `SS-55` is marked moot, the observation
lines and the field list drop `prime.migrated` (the list names `safe_load`,
which §11.1 carries since revision 3.202 and this list had missed), and
the `T-5` box records why its question is gone. No `SS-n` or `T-n` id is
added, deleted or renumbered.

**Revision 56** follows the amendment
`citations-and-proposal-sizes-are-gated` (spec revision 3.210, task
**#309**), whose gate refuses a basename-only `path:line` citation: the
three such citations, two of the epic transitions' source and one of
the task-status source, now name their full paths pinned to `defb49f`,
the commit whose lines they quote. No card changes, and no `SS-n` or `T-n` id is added, deleted
or renumbered.

**Revision 57** follows the amendment `the-hook-names-the-skip-honestly`
(spec revision 3.211, task **#469**): E-HOOKS' rc-triage quotation says
"not a verify RED (STRK_SKIP=1 skips the whole gate, recorded)". No card's
state machine changes, and no `SS-n` or `T-n` id is added, deleted or
renumbered.

**Revision 58** follows the amendment
`design-targets-name-sections-that-exist` (task **#401**): §9 gains the
row for `make gates`' settings-fence step, which the test design's rows
for that step cited as a §16 this reference never had. No card changes,
and no `SS-n` or `T-n` id is added, deleted or renumbered.

**Revision 59** follows the amendment `r18-sits-outside-the-fast-set`
(spec revision 3.213, task **#392**): §9's `verify` row counts five
red-capable rules outside the fast set and lists R18 among the rules
`--fast` skips, as `T-16`'s quotation now notes, and states the
hook's R1 heal as a regeneration a serializer defect can leave red. No
card changes, and no `SS-n` or `T-n` id is added, deleted or renumbered.

**Revision 60** follows the amendment
`ready-names-an-epic-that-is-not-active` (spec revision 3.214, task
**#389**): E-TASK's observation and §9's `totals{}` row name the new
count of ready tasks in epics that are not ACTIVE. No card's state machine
changes, and no `SS-n` or `T-n` id is added, deleted or renumbered.

**Revision 61** follows the amendment `create-records-its-relations`
(spec revision 3.217, task **#499**): E-TASK's creation signature gains
`--depends` and `--relates`. No card's state machine changes, and no
`SS-n` or `T-n` id is added, deleted or renumbered.

**Revision 62** follows the amendment `show-prints-the-relations` (spec
revision 3.218, task **#500**): the read-verb sentence says `show` prints
a task's relations. No card's state machine changes, and no `SS-n` or
`T-n` id is added, deleted or renumbered.

**Revision 63** follows the amendment `schema-version-4` (spec revision
3.219, tasks **#494**, **#396**): E-META's closed key set and the load
door's step 4 gain `tracker_branch` from schema v4, E-META's field 3
states its domain and the branch guard, `init` seeds it empty, and
`config set` writes it. No card's state machine changes, and
no `SS-n` or `T-n` id is added, deleted or renumbered.

**Revision 64** follows the amendment `the-hook-promises-only-what-holds`
(spec revision 3.223, task **#510**): a `load` of a dump at an older
schema leaves a pending skip marker as it is, in E-SKIP's lifetime and
`pending` × `load` cell and in the `STRK_SKIP=1` row. No `SS-n` or `T-n`
id is added, deleted or renumbered.

## Provenance grammar, section references, and contents

**Provenance grammar.** Every row of every table carries a mark, and a
claim without one is a defect in this document. **Seven** forms are in use
— six from revision 1 and the `audit:` form revision 2 adds — and they are
not interchangeable:

- `spec:§N` — the specification states this, at that section (subsections
  cited where they exist, e.g. `spec:§8.4`); a rule id may be appended
  when the claim is one rule, as `spec:§7 R15`, and a **decision id** the
  same way when the claim is one entry of the §15 log, as `spec:§15 D8`.
- `adr:0001` — the accepted decision record states it.
- `spec-silent: inferred, needs ratification` — the specification does not
  state it. In tables this is carried by an `SS-n` id resolving to the
  register in this reference §12, whose entries are spec-silent by
  definition, so that several cells can point at one silence and the total
  stays countable; the long form is spelled out where prose needs it. **A
  spec-silent cell is never filled with a guess about what the code
  does**: naming the silence is this document's product, not its failure.
- `convention (this reference §N)` — the row states a rule this document
  makes for **itself**, which no outside authority could ground: the cell
  vocabulary of this reference §2 is the standing case. A `convention`
  mark never carries a behavioural claim; where a conventional row also
  says what selftracked does, that half carries its own `spec:§N`.
- `— (scope of this document)` — the row records something this document
  deliberately does not model. Used only in this reference §11, whose
  preamble restates it, because no specification text could ground an
  exclusion this document chose.
- `audit:first-pass §N` / `audit:second-pass §N` — **added at revision 2**.
  The claim is an **observation of the implementation**, recorded by the
  phase-2 divergence audits at the sections named, and no specification
  sentence grounds it. It appears only where a correction must say what
  the binary does — because the cell it replaces asserted something else,
  or because a ratified amendment's contract is not yet in the code — or,
  from revision 3, where a live register entry records the corpus's
  observed answer beside its still-open question. It is
  the one mark that dates: it describes the tree the audits ran against,
  and a later divergence from it is a question for the audit or for the
  routed task, never a defect of the specification. It never stands alone
  where a `spec:§N` claim is available; it stands beside one.
- `research §N` / `research rec N` — the practices survey named above,
  cited **only** as the authority for this document's own shape (card
  fields, table completeness, callout style), never for a claim about
  what selftracked does. It appears in **prose only**; no Provenance
  column carries it, a table's shape not being a claim its rows make.

Points where the specification appears to contradict itself, or where two
of its sections answer one question differently, are marked `T-n` and
collected in this reference §13. They are *recorded, not resolved* —
resolving a real tension is an amendment, not a handbook edit. Two other
exits exist and neither is resolution. An entry whose tension **never
existed** — this document misread the specification — is marked
**withdrawn — misfiled**, and its text is rewritten to say what the
misreading was. An entry the specification turns out to **answer** — the
question was real, and a section this document had not read against it
settles it — is marked **withdrawn — answered: `<where>`**, naming that
section. Both keep their ids for numbering stability, and both devices
apply to the spec-silent register of this reference §12 as well: a silence
the specification fills is withdrawn — answered there under the same rule.

**Section references.** A bare `§N` anywhere in this document means a
section of the **specification**. This document's own sections are always
cited as "this reference §N", so that no reader has to infer which
document a number belongs to.

**Contents** — this document's own sections, listed for navigation only.
The per-entity pointers are not repeated here: the inventory table in this
reference §3 carries them, one per row, in its `Card` column.

1. House convention for entity cards
2. Reading the transition tables
3. Entity inventory
4. What counts as an entity here, and why the dump does not
5. The work-tracking entities
6. The supporting entities
7. The instance and its local files
8. Orthogonal non-status dimensions
9. How a reader observes state
10. The three bulk producers
11. What this document deliberately does not model
12. Spec-silent register
13. Tension register
14. Using this in phase 2

## 1. House convention for entity cards

No off-the-shelf entity-card standard exists (research §1), so this is a
house convention, stated once here and applied uniformly below. Every card
carries the same seven fields, in this order:

1. **Identity** — what makes two mentions the same entity (the key, and
   whether it is reused).
2. **Purpose** — the one job the entity has in the model.
3. **Attributes & constraints** — the fields, their domains, and the
   constraints declared over them.
4. **Invariants** — what is true of every legal instance, and which layer
   enforces it (schema / trigger / verb / detection).
5. **Creation** — every entry edge: which producer creates an instance and
   in which initial state.
6. **Deletion** — whether an instance can be removed, and by what.
7. **Lifetime** — how long an instance lives and what ends it.

Stateful entities add a **State transitions** part: a full table, rows =
states, columns = events. Its heading is `State transitions`, or
`State transitions — <qualifier>` where a card's machine needs naming
(E-META's one stateful key, E-DB's version gate, E-SIDECAR's divergence
machine, E-HOOKS's activation). Some also add a **Status-preserving
events** table where a second family of operations addresses the entity
without moving its status (E-STORY, E-TASK), and some an **auxiliary guard
table** — one whose rows are not the entity's own states but the writes a
state of it guards, titled per card (E-EPIC's *Writes guarded by epic
state*). Non-stateful entities add whatever table their refusals still make
complete — E-WORKLOG's writes-against-an-existing-row pair, for instance —
or none at all.

**Every** card, stateful or not, ends with an **Observation** part: which
read surfaces expose the entity, kept separate from the state list on
purpose, per research §5's Stripe precedent — knowing which states exist
and knowing how to read one correctly are different questions with
different answers. Each of these parts carries a numbered `####` heading,
uniformly across this reference §5, §6 and §7, so a cell is addressable by
section as well as by name.

Cards are numbered `E-<NAME>` so that later phases can cite a cell as
`E-TASK / DONE × reopen --why` — row label, then the column header
verbatim (this reference §14 states the scheme in full, including the
form for the tables no card owns).

## 2. Reading the transition tables

Rows are states; columns are triggering events (a verb, a verb's cascade,
or an internal action). A card whose machine is moved by something no verb
produces — a file deleted on disk, a crash, a `cp`-class copy, a git
operation — carries those columns too, and **declares them in its own
preamble**, so that a reader can tell an event outside the verb set from a
column somebody forgot. **Every cell says what happens** — a refused pair
is a cell like any other, stating the refusal the specification specifies
(research rec 3). Tables cover transitions *of an existing instance*; the
entry edges live in the card's **Creation** field, which names every
initial state and its producer.

One exception to that last rule is declared here rather than left to be
noticed. The **fileborne** cards — those whose declared state space
includes `absent`: E-SALT, E-DB, E-SIDECAR, E-SKIP, E-SCAFFOLD,
E-JOURNAL and the derived pair of this reference §7.8 — may carry entry edges **as cells**,
because for them `absent` is a row like any other and the event that ends
it is an event the card's other rows also meet. Their Creation fields
still name every producer, so nothing about an entry edge is derivable
from the table alone. For a **table-backed** entity the rule stays strict,
and E-EPIC states it in as many words (this reference §5.1.1): a row that
does not exist yet is no state of its own machine, so its entry edges live
in Creation and nowhere else.

Three devices keep the full transition set recoverable without reading the
surrounding prose, and the promise is exactly as wide as they are. First,
the Creation field supplies the entry edges. Second, where a guard set or
an event-effect list is printed **directly beneath a table**, the table's
own preamble declares it, and that declaration — not the list's position
on the page — is what admits it into coverage derivation. The declared
lists are `epic close`'s six preconditions and `epic dissolve`'s own list
under E-EPIC (this reference §5.1.1); the events-row mapping and the
`unblock --resolution` contract under E-STORY (this reference §5.3.1);
`criteria check`'s run contract, threat model and no-runnable-criterion
case under E-CRIT (this reference §5.2.1); the migration's
explicit-verb-and-hydration notes under E-DB (this reference §7.3.1); the
divergence refusal's normative content, both recoveries and the selecting
test under E-SIDECAR (this reference §7.4.1); R11's detection
contract and its stated residual under E-HOOKS (this reference §7.6.1);
the `parked`/`updated_at` notes under E-TASK (this reference §5.5.2); and
the resolution walk's stated bounds under E-INSTANCE (this reference
§7.1.1) — the last two declared at revision 4, closing the gap the
phase-3 design's P1 rule had to patch around by its own authority.
Printing a guard set beneath its own table rather than inside every cell
it governs is **this document's own shape convention** (this reference
§2), adopted because a six-condition guard repeated across five columns
would be five copies to keep in step; the practices survey puts guards in
cells and says nothing about a list beneath a table, so it grounds neither
the choice nor its coverage consequence. The story verbs' **worklog-row**
mapping is not one of these lists: it sits in E-WORKLOG's Creation field
(this reference §5.4) and is restated inline in every E-STORY cell that
appends a row. Third, the **bulk-producer table** of this reference §10 is
admitted the same way: every Creation field defers to it for what
`import`, `load` and the migration rebuild can produce, rather than
restating three producers twenty times. Coverage derivation therefore
reads the table cells, the Creation field, the declared beneath-table
lists **and this reference §10**; it does not read the free prose around
them.

Cell vocabulary, defined once:

| Token | Meaning | Provenance |
|---|---|---|
| `→ X` | Specified transition; the instance ends in state X. | convention (this reference §2); each use carries its own row's `spec:§N` |
| `self` | The entity's transition trigger permits `OLD.status = NEW.status`, so the schema does not refuse this pair. What the *verb* does with it (no-op, refusal, rewrite-plus-event) is `SS-2`. | spec:§5 |
| `X:matrix` | The entity's transition trigger aborts: `illegal status transition <OLD> -> <NEW>` for tasks, `illegal story transition …` for stories, `illegal epic transition …` for epics. A SQLITE_CONSTRAINT-family failure, so **exit 1**. The JSON `error.code` token is `SS-1`. The quoted string is what the trigger says to any writer that reaches it and is **not** rewritten; `set-status` no longer reaches it for a LABEL edge, that pair being screened by the verb (task #28), nor for a target outside the task-status vocabulary, screened since task **#285** — it still says exactly this for a matrix-illegal edge between two REAL statuses, the case that amendment leaves to the trigger. | spec:§5, §6.1 |
| `X:check` | A **non-matrix schema gate** refuses: a PRIMARY KEY, UNIQUE or CHECK constraint, or a guard trigger that is not a transition matrix, aborts. SQLITE_CONSTRAINT-family, so **exit 1**. Message shape stated only where §6.3 shows it, where the schema gives the trigger its own text, or **where a verb pre-check composes it** — `park` on a non-parkable status being the instance the amendment `three-doors-compose-the-refusal-the-driver-used-to-print` lands, after which those cells carry `X:verb`; otherwise `SS-26`. | spec:§5, §6.1 |
| `X:wip` | The WIP limit refuses; **exit 1**. Two layers hold it and revision 1 named only the lower one. The **observed** refusal is the verb's own pre-query — JSON code `wip`, a message naming the story that holds the slot, and the query does not exclude the target story, so an IN-PROGRESS story "blocks" its own restart. The partial unique index `wip_one_per_epic` is the schema-level backstop behind it, binding any process rather than only the verb path; nothing in the specification assigns the order, which is `SS-57`'s family. §6.3's example string (`WIP limit: story S2 is IN-PROGRESS in epic '…'`) illustrates the message and does not contract it (this reference §2, the §6.3 note). | spec:§5.7, §6.2; audit:first-pass §2.3 (B-2) |
| `X:verb` | The verb refuses before the schema is reached. **Exit 1, without exception** — §6.1 now scopes the word `usage` rather than leaving it to be read as an exit class: the exit-2 `usage` class is a malformed **invocation** the dispatcher refuses (arity, unknown flag, leftover tokens, a flag value no invocation could make valid), while "a verb-body refusal exits **1** whatever JSON `code` token it carries, and the token `usage` on such a refusal names the caller's mistake, not the exit class" `spec:§6.1` (rev 3.45, amendment `usage-names-a-code-not-an-exit-class`). Revision 1 carried the opposite caveat here and rendered the two verb-level refusals §6.2 names `usage` as exit-2 prose; both cells are corrected (this reference §5.2, §5.4.1) and `SS-54`, which held the general question, is withdrawn. Message shape as cited in the cell; JSON code `SS-1` unless the cell names one. | spec:§6.1, §6.2 |
| `X:terminal` | `{"error":{"code":"terminal"}}`, **exit 1** — the terminal-epic guard. | spec:§6.4 |
| `n/a` | The event cannot address an instance in this state at all; the cell states why. | convention (this reference §2) |

Exit-code contract these tokens rest on: `0` success, `1` refusal
(understood and correctly denied — including every SQLITE_CONSTRAINT-family
failure and integrity refusals such as linking a nonexistent file), `2`
environment/infrastructure error (busy, corrupt, usage) `spec:§6.1`.

**No `X:` token renders an exit-2 refusal, and that is declared rather
than accidental.** Every token above renders exit 1, because every layer
they name — the transition triggers, the CHECKs, the WIP limit, the
terminal-epic guard, and the verb body — refuses there. The exit-2
refusals this document meets share no layer with each other: the
dispatcher's usage class (§3.2, §6.1), the §8.5 parser's hard refusal,
§8.6's forward-only refusal, its sentinel-mark refusal, its
`no-transform` floor, its `needs-migration` refusal (revision 55), and — added at revision 8 — the **external tool that
could not run at all**: §6.1 (rev 3.71, amendment
`external-tool-failure-names-its-class`) classes a subprocess the binary
could not execute as environment/infrastructure, exit 2, while one that ran
and rejected the request stays an ordinary exit-1 refusal carrying that
tool's own stderr. `stale`'s git subprocess is the site the boundary was
drawn at (task #111) and the class is stated at the exit-code contract
rather than at that one verb. **The two verb-level `usage` cases §6.2 names by
that word are no longer among them** — §6.1 (rev 3.45) scopes the exit-2
class to the dispatcher's malformed invocations and puts every verb-body
refusal at exit 1 whatever its `code` token, so those two are ordinary
`X:verb` cells. One token spanning the remaining set would assert a
common mechanism the specification never gives them. They are rendered
**in prose instead, each cell writing "exit 2" explicitly** and naming
the section that states it; a cell that says only "refuses" without a
code is recording a silence and cites the `SS-n` that holds it.

**§6.3 is illustrative, not a message contract — stated once here.**
Several cells below quote a refusal string from §6.3. That section is
titled *Examples*, elides with `…`, and §6.2 is the stated normative
source for a verb's usage strings, so a quoted example fixes **what a
refusal is about** and never its wording: an implementation whose message
differs from the example has not diverged from the specification. Revision
1 read three of those strings as contracts and the first-pass audit
adjudicated them illustrative; the cells now say so. One neighbouring case
is **not** covered by this rule and stayed a defect: where the binary
composes *no* message at all and lets a driver's CHECK text ride out
instead, the refusal is unreadable rather than differently worded (the
DONE/WONT-DO note refusal, task #96) `spec:§6.2`, `spec:§6.3`;
`audit:first-pass §2.3 (B-9, C-3)`, `audit:first-pass §2.1 (C-2)`.

**One caveat every `X:` cell inherits, stated once.** Two steps separate a
schema abort from the number a caller sees, and the specification states
only the second. The **first** — that a trigger's `RAISE(ABORT)` or a
partial-unique-index violation lands in the SQLITE_CONSTRAINT family — is
imported SQLite knowledge that no section of the specification asserts;
it is upstream of, and no better verified than, the mapping below. The
**second** — that a SQLITE_CONSTRAINT-family failure exits 1 — §6.1 does
state, while disclosing that the constraint-vs-infrastructure split
"relies on the driver exposing distinguishable result codes — a §16
verification item; fallback is matching on the error type/text",
encapsulated in one mapper `spec:§6.1`. So "trigger abort, therefore exit
1" is one unstated classification plus one specified *intent* with an open
verification item behind it, and a later audit that finds an abort mapped
to 2 has found a driver/mapper question, not necessarily a contradiction
of this table.

**Arrow notation, disambiguated once**, because one glyph does several
jobs. Inside a **transition table's cells** it does three, and the three
are told apart by shape. `→ X` **with a space**, X being one of the
table's own declared states, is the transition token above: the instance
ends in state X. An **edge** is named `A→B` **unspaced** —
`BACKLOG→PAUSED`, `PLANNED→IN-PROGRESS`, `terminal→OPEN` — and asserts
nothing about the cell's own outcome; it identifies which pair of the
matrix is under discussion. A **column value's** flip is written with the
two values alone and never a state name — `0→1`, `1→0` — set in a code
span where this document writes it in its own voice, and left as the
specification writes it inside a quotation. Where one cell needs two of
the three, it says which is which in words rather than resting on shape.

Outside transition-table cells the glyph also renders **mappings**, which
are never a state target and are recognisable by having no state on the
right: a seeded class to its root (`research → docs/research`), a foreign
key to its referent (`(class, scope) → path_dictionary(class, scope)`),
the artifact ordering `class → scope → relpath`, the verb →
`events.event` mapping, `old→new` in an `edit` event's detail, `vK→vN` in
`migrate`'s line, and the skill's working loop, whose steps are commands
rather than states. All of these are the specification's own notation,
restated; none is a cell's outcome.

Errors are emitted as `{"error":{"code","message","hint"}}` on every verb
`spec:§6.1`, `hint` omitted when empty and bounded to at most 120 bytes —
one runnable `strk` command or one repository-relative filename — with one
carve-out: a **help request** is not an error at
all. `-h`/`--help` (`flag.ErrHelp`) is detected by the dispatcher, which
prints the sub's help page (spec §6.1, the help surface) to **stdout** and exits **0** — explicitly
"NOT a JSON error" `spec:§3.2`.

### 2.1 The dispatcher's shape rules — shared by every verb

These bind before any verb body runs, so they are stated once rather than
repeated in twenty cards. Their sources are §3.2's **three** stdlib
parsing obligations plus the **one further shape rule** §3.2 adds to close
the exact-arity hole, and §6.2's signature conventions. The map to the six
rows below, stated because three sources and six rows do not correspond
one to one: obligation (a) yields the first two rows (the arity check and
the leftover-token refusal) **and the sixth**, its own stated exception,
the shape rule the third, obligation (b) the fourth and obligation (c) the
fifth.

| Rule | What it does | Provenance |
|---|---|---|
| Statically known positional arity | Every verb — and every (verb, subverb) pair, the subverb token being popped first — has a statically known positional count, and the dispatcher refuses a mismatch in both directions. **Mechanism, corrected at revision 2**: the pre-parse check is **one-directional** — too few refuses before parsing ("never an index panic") — while too many is caught **after** parsing by the leftover-token guard in the next row; same refusals either way, and §3.2's "both directions first" describes the outcome, not the order `audit:second-pass §4` | spec:§3.2, §6.2 · audit:second-pass §4 |
| Leftover tokens refused | After the positionals are popped and the remainder parsed, a non-empty `fs.Args()` is a usage error — leftover tokens are "never silently dropped" (stdlib parses them into `Args()` with no error of its own) | spec:§3.2 |
| A `-`-leading token is never a positional | No positional domain in the catalog — ids, slugs, S-ids, statuses, refs, roots — admits a leading `-`, so `verb --flag value` with the flags mistakenly first refuses as a usage error instead of popping flags as positionals | spec:§3.2 |
| Parse and usage errors are JSON, exit 2 | FlagSets run `ContinueOnError` with output discarded and `Usage` suppressed; parse errors are wrapped into the standard JSON error object and usage errors **exit 2**, not 1 | spec:§3.2 |
| A help request is not an error | `flag.ErrHelp` prints the sub's help page to stdout, exit 0, outside the JSON error shape | spec:§3.2 |
| A **repeated** scalar flag is last-wins, and undetected | The stated exception to "never silently dropped": stdlib consumes every occurrence of a scalar flag and overwrites on each `Set`, so a second `--status` — or any repeated scalar, on a read verb or a write verb — **wins, deliberately not detected**. The shape guards above structurally cannot see it, nothing being left over to refuse; detecting it would mean wrapping every flag registration on every verb, "a cost out of proportion to a mistake whose result is at least deterministic". The observable consequences the audit measured: `list --status OPEN --status DONE` returns the DONE rows at exit 0, and `create --title first --title second` persists only the second title | spec:§3.2 (rev 3.62, amendment `repeated-flags-are-a-stated-shape-rule`) |

Two consequences worth carrying into a later audit: a usage refusal is an
**exit-2** path — the class being the **dispatcher's**, not any verb
body's, per §6.1's scoping of the word (rev 3.45) — while every refusal a
verb body raises is exit 1 `spec:§3.2`, `spec:§6.1`; and sibling subverbs that elide positionals in
§6.2's table "take the same leading positionals as their first-listed
sibling", which is what makes the arity static at all `spec:§6.2`.

### 2.2 Two invariants that bind every entity

Stated once here because they hold across every card below and would
otherwise be restated twenty times or, worse, nowhere.

1. **Dates are the binary's, not the caller's.** Dates are ISO-8601 UTC
   "generated by Go only — **no verb accepts a caller-supplied event
   date**"; the one backfill door is `import`, where a row's date may
   derive from cited commits or an explicit date field on any import, with
   `--legacy` alone additionally admitting synthesized timestamps and
   imported rows events-marked either way `spec:§5`, `spec:§6.2`. This is
   why no write verb carries a `--date` flag (E-WORKLOG states the
   consequence for corrections) and why `created_at`/`updated_at`/`at`/
   `worklog.date` never appear in a signature.
2. **C0 and DEL never enter the store.** The serializer's escape contract
   is "single-quote doubling as the only escape (control characters refused
   at write time)", so the refusal sits at the write boundary rather than
   at serialization `spec:§8.1`. Revision 1 headed this invariant "control
   characters never enter the store" and inherited the phrase's widest
   reading, the whole Unicode `Cc` category. §8.1 now names the set:
   **deliberately C0 plus DEL** (`r < 0x20 || r == 0x7f`) and not `Cc` at
   large — "this gate's job is that data can never break the
   one-line-per-row dump grammar, every codepoint that could is in C0, and
   the C1 range and U+2028/U+2029 pass through as the ordinary text they
   are to this serializer" `spec:§8.1` (rev 3.58, amendment
   `the-control-character-gate-names-its-set`; the possessive re-worded at
   rev 3.82). So the invariant is a grammar-preservation gate, not a
   text-sanitizer: every text column in every card inherits **that** set,
   and a C1 or line-separator codepoint is stored as data. That gate is now
   **one of two** write-time rules on text bytes: §8.1 also refuses a value
   that is not valid UTF-8 — a separate predicate protecting the dump
   file's stated encoding rather than the line grammar, so a value can
   break either without breaking the other `spec:§8.1` (rev 3.82, amendment
   `invalid-utf8-is-refused-at-every-text-door`). The heading above stays
   accurate: the invariant it names is still true, and this rider records
   that it is no longer the only one. This rule is one of the two classes
   the accepted decision record keeps **in** scope: repository-supplied
   text entering the database, bounded by the loader's whitelist and these
   write-time text rules `adr:0001`. Two doors were found not passing the
   gate at all — the `paths`/`link` leading positionals (task #105) — which
   is a defect against this invariant rather than a narrowing of it
   `audit:second-pass §2.1`.

Both are referenced again where they bite hardest: E-EVENT's attributes
(this reference §6.5) and the derived-artifact pair (this reference §7.8).

## 3. Entity inventory

Twenty cards follow. **Eleven** are backed by the thirteen tables the
schema declares — E-ALINK covering three of them, `task_artifacts`,
`epic_artifacts` and, from schema version 3, `story_artifacts`. **One**
(E-SEQ) rides the store's own bookkeeping table
`sqlite_sequence`, which the schema does not declare at all. The remaining
**eight** are first-class in the specification without a table: the
instance itself, the database file, three further local files, the
generated hook pair, the generated scaffold and the invocation journal.

Stateful means: the specification defines two or more states for an
instance and at least one transition between them. Where only one row
family of an entity carries state, the cell names that family (E-META);
where every transition lies **outside the verb set**, so that no event this
document can tabulate moves the instance, the cell says that too
(E-HOOKS).

Rows follow the body's card order — the work-tracking entities of this
reference §5, then this reference §6's supporting entities, then this
reference §7's fileborne ones.

| Id | Entity | Card | Backing | Stateful | State space | Provenance |
|---|---|---|---|---|---|---|
| E-EPIC | Epic | this reference §5.1 | `epics` | yes | BACKLOG/ACTIVE/PAUSED/CLOSED/DISSOLVED | spec:§5.3, §6.4 |
| E-CRIT | Epic criterion | this reference §5.2 | `epic_criteria` | yes | unmet / met — the transition table's rows are these two crossed with the **kind** axis (runnable / owner-attested), plus one guard row keyed on the *epic's* state; both auxiliary axes are declared in that table's preamble (this reference §5.2.1) | spec:§5.4, §6.2 |
| E-STORY | Story | this reference §5.3 | `stories` | yes | PLANNED/READY/BLOCKED/IN-PROGRESS/DONE/DISSOLVED — the transition table adds one guard row keyed on the *epic's* state, declared in that table's preamble (this reference §5.3.1) | spec:§5.7, §6.2 |
| E-WORKLOG | Worklog row (episode / V-row / correction) | this reference §5.4 | `worklog` | no (immutable; carries a state *value*) | — (not stateful) | spec:§5.7 |
| E-TASK | Task | this reference §5.5 | `tasks` | yes | OPEN/IN-REVIEW/NEEDS-TRIAGE/DONE/WONT-DO/DUPLICATE/LABEL — seven statuses, no more (`parked` is an orthogonal flag, this reference §8) | spec:§5.5, §6.2 |
| E-TLINK | Task link | this reference §5.6 | `task_links` | no | — (not stateful) | spec:§5.6, §6.2 |
| E-ART | Artifact | this reference §6.1 | `artifacts` | yes | live / archived — the transition table splits `live` on whether the artifact is a live `home` of some work item, which is a property of an E-ALINK row rather than a state of this one; the split is declared in that table's preamble (this reference §6.1.1) | spec:§5.8, §6.2 |
| E-ALINK | Task↔artifact, epic↔artifact and story↔artifact link | this reference §6.2 | `task_artifacts`, `epic_artifacts`, `story_artifacts` | no | — (not stateful) | spec:§5.8 |
| E-PATH | Path-dictionary row | this reference §6.3 | `path_dictionary` | no | — (not stateful) | spec:§5.2, §6.2 |
| E-META | `meta` row | this reference §6.4 | `meta` | yes — for the `active_verb` row; the other keys are stateless configuration and instance facts | `active_verb`: absent / present | spec:§5.1, §6.2 |
| E-EVENT | Event row | this reference §6.5 | `events` | no (immutable) | — (not stateful) | spec:§5.9 |
| E-SEQ | `sqlite_sequence` row | this reference §6.6 | `sqlite_sequence` (store-internal) | no | — (not stateful) | spec:§7, §8.1 |
| E-INSTANCE | Instance (one tracker) | this reference §7.1 | `.selftracked/` + the working tree around it | yes | no tracker here / present, digest computable / present, path unresolvable / present, salt unreadable or unwritable | spec:§2, §9, §11.1 |
| E-SALT | Instance salt | this reference §7.2 | `.selftracked/instance.salt` | yes | absent / present / present but unreadable or unwritable | spec:§6.1, §11.1 |
| E-DB | Tracker database & its schema version | this reference §7.3 | `.selftracked/db.sqlite` | yes | absent / current (`user_version` = N) / behind (< N) / ahead (> N) / negative-marked (`-K`) | spec:§3.1, §8.6 |
| E-SIDECAR | Divergence sidecar | this reference §7.4 | `.selftracked/dump.hash` | yes | matching / mismatched-but-regeneration-equal / mismatched-and-differing / absent — crossed with a second, **dump-presence** dimension (tracked dump present / absent), because §8.4 now states two arms that are tested **before** the comparison and in that order: an absent sidecar refuses outright, then an absent tracked dump is its own distinct refusal (this reference §7.4.1) | spec:§8.4 (rev 3.56, amendment `divergence-refusals-state-both-directions`) |
| E-SKIP | Gate-skip marker | this reference §7.5 | `.selftracked/skip-pending` | yes | absent / pending | spec:§6.2, §7 R15, §9 |
| E-HOOKS | Generated git hooks and their per-machine activation | this reference §7.6 | `.selftracked/hooks/` | yes — but **no verb moves it**: every transition is an operator or git act outside the verb set (this reference §7.6.1) | hooksPath at `.selftracked/hooks` / incumbent with both hooks chained / pre-commit chained only / neither chained / reference present only inside a comment | spec:§7 R11, §9 |
| E-SCAFFOLD | The instance scaffold: the seeded roots and the ignore file | this reference §7.7 | the seeded class roots under `.selftracked/`, each with its `.gitkeep`; `.selftracked/.gitignore` | yes | a root: absent / present; the ignore file: absent / present, identical to template / drifted from template | spec:§9, §16 |
| E-JOURNAL | Invocation journal | this reference §7.9 | `.selftracked/journal/` | yes — a day file's lifecycle and the writer's switch | a day file: absent / open / capped / claimed / archived; the switch: on / off | spec:§6.1, §6.2, §8.6, §9 |

Derived views — not entities, per the decision in this reference §4:
`dump.sql`, `STATE.md`, `v_ready`, `v_backlog`, the `prime` payload.

## 4. What counts as an entity here, and why the dump does not

The question the phase's brief puts explicitly: are the deterministic dump
and the `STATE.md` projection entities in their own right, or derived
views? **Both are derived views.** The grounds, each from the
specification:

- The database is named the truth: "The DB is the local truth; a crash
  between steps leaves derived files stale, and the next write (or
  pre-commit hook) regenerates them" `spec:§8.3`.
- Their content is a total function of database content. The serializer
  contract fixes byte-level output — table order, row order by full
  primary key, explicit column lists, one escape form, no PRAGMAs
  `spec:§8.1` — and `state` is specified as a "deterministic rendering:
  fixed sections, fixed ordering, last 10 events" `spec:§6.2`.
- Integrity rule R1 *demands* that they equal their regeneration, in
  **three** conjuncts and not two: the dump regenerated from the database
  must byte-equal the tracked file; the **tracked dump loaded in memory,
  via the driver's Serialize/Deserialize, must re-dump byte-equally**; and
  `STATE.md` must byte-equal its render (R14 folded into R1) `spec:§7`. The
  middle conjunct is the one that reads the *tracked dump text* as input
  rather than the database, so it is what forbids a dump that only happens
  to match today's serializer output. An artifact obliged to equal its own
  recomputation, from either side, carries no state of its own.

One qualification, stated so the decision is not read wider than it is:
the dump is a derived view **of some database, not necessarily this one**.
After a `git pull` the tracked dump can hold state the local database does
not, which is exactly the divergence condition `spec:§8.4`; and on a fresh
clone the dump is the only representation that exists, from which `load`
builds a database `spec:§8.4`, `spec:§11.1`. So the dump is the **sync
transport and review surface** for state — tracked in git, the only sync
channel `spec:§3`, `spec:§8.4` — while remaining a projection rather than
a state holder. The entity whose state the dump's own freshness question
turns on, and which no query over the database can answer, is the
divergence sidecar (E-SIDECAR): it records which dump this database last
produced or loaded. It is not the only entity here holding state the
database cannot yield — the fileborne set of this reference §7 (E-SALT,
E-DB's own version mark, E-SKIP, E-HOOKS's activation, E-SCAFFOLD,
E-JOURNAL) each
hold theirs on the filesystem — but it is the one whose state is *about*
the dump, which is what this section's decision needs.

`STATE.md` is a projection with no transport role at all: it is tracked
and staged by the pre-commit hook `spec:§9` and checked by R1 `spec:§7`.
Its exclusion from the load path is stated positively rather than as an
absence: §8.5's `load` reads **the dump**, and its numbered step list names
no other input — the DDL block, the data statements, the required `meta`
rows, the version stamp, then the pre-rename battery `spec:§8.5`.

One more class is deliberately modeled as mechanism rather than as an
entity: the **staging files** the three atomic-rename producers build in
(this reference §7.8 collects them). They are transient by construction —
"interrupted builds never land" — and no operation leaves one with an
identity a later read could address, so they have nothing for an entity
card's Identity or Lifetime field to hold `spec:§8.3`, `spec:§8.6`.

The two SQL views are derived by construction, and their **shapes differ**,
which matters to a reader diffing either against an implementation.
`v_ready` projects `SELECT t.*` — the whole `tasks` row — filtered to OPEN,
unparked, every `depends` target terminal, `ORDER BY t.id`. `v_backlog`
projects a **narrowed column list with one computed column**: `id`,
`'#'||id AS ref`, `title`, `status`, `status_note`, `parked`, `epic`,
filtered to `status <> 'LABEL'`, `ORDER BY id` — so the `"#14"` rendering
this reference §9.1 records as a reading rule is materialized by that view
and by nothing in the other `spec:§5`.

## 5. The work-tracking entities

### 5.1 E-EPIC — Epic

1. **Identity** — `slug`, kebab-case, permanent, the primary key
   `spec:§4`, `spec:§5.3`. Slugs are never reused because rows are never
   deleted (field 6, **Deletion**, below). Every door naming an epic — the
   `SLUG` positional and the `--epic` flag — takes the bare slug **and**
   the `epic:SLUG` reference form, a leading `epic:` being stripped once
   before any lookup; the tolerance runs one way only, a reference door
   never taking a bare slug `spec:§6.2`.
2. **Purpose** — a goal that decomposes into ≥2 stories and carries goal
   text, machine-checkable acceptance criteria, stories, worklog and a
   close-out `spec:§2`.
3. **Attributes & constraints** — `goal` (non-empty, CHECK);
   `status` ∈ {BACKLOG, ACTIVE, PAUSED, CLOSED, DISSOLVED}, default
   BACKLOG; `status_note`; `close_sweep`; `created_at` — read by §7's
   R10(b) as its idle anchor and, since amendment
   `the-idle-anchor-has-a-reader`, printed by `epic show` and
   `show epic:SLUG` (field 3 names the reader because a stored attribute
   with one and a stored attribute without are different model facts).
   Since amendment `epics-created-at-is-bounded-and-shaped` the column is
   also **guarded at both doors**: R17 judges its **form** — §5's one stored
   timestamp shape `2006-01-02T15:04:05Z`, by parse and reformat, red in
   full `verify` and in `--fast` — and `import` bounds its **range**,
   refusing an explicit corpus value later than the import moment and the
   `close_sweep` a derived value may anchor on. The two are deliberately
   split: the store judges what a verb could have written, the door judges
   what could have been an event. Since amendment
   `close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store` the
   **`close_sweep` column itself** is guarded the same way rather than only
   as an anchor input: R17 judges its form — `epic close`'s day-only
   `2006-01-02`, by the same parse and reformat, red in both partitions, an
   **empty** value exempt because the cross-field CHECK below makes the
   column empty on every non-CLOSED epic — and `import` canonicalizes a
   corpus value to the UTC day of the parsed instant, refusing `date` what
   parses as no date and what converts to a UTC year outside `0000..9999`.
   The derived anchor keeps the timestamp form; only the column changes.
   Two cross-field
   CHECKs: `(close_sweep <> '') = (status = 'CLOSED')` and
   `status NOT IN ('PAUSED','DISSOLVED') OR status_note <> ''`
   `spec:§5.3`.
4. **Invariants** —
   (a) the pause/dissolve reason is a CHECK, so it binds *any* process,
   not only the driver `spec:§5.3`;
   (b) the close stamp is written only under `meta.active_verb =
   'epic-close'`, enforced by trigger `epics_close_gate` with message
   `CLOSED/close_sweep are written only by epic close` — an accident guard,
   explicitly not a defence against a deliberate raw-SQL writer, whom R12
   and the dump diff detect instead `spec:§5`, `spec:§1.1`;
   (c) CLOSED and DISSOLVED are terminal: **no out-edge to another state**
   exists in the matrix, and there is deliberately no epic reopen
   `spec:§5`, `spec:§17`. The no-op self-edge (`OLD.status = NEW.status`)
   *is* permitted by the trigger's first clause, so "terminal" bounds where
   the epic can go, not what the schema will accept: what the verb does
   with a self-edge is `SS-2`, and for `epic close` specifically `SS-14`;
   (d) the ≥2-stories definition of §2 binds **at the close boundary and
   only there** — close condition (6), which §6.4 states as "§2's
   'decomposing into ≥2 stories' enforced at the boundary where the epic's
   shape is adjudicated" — so an ACTIVE epic holding zero or one story is
   legal state and the definition is first met as a close-time blocker.
   The enforcement point is ratified rather than accidental: the
   specification's own revision history records the owner choosing it
   (amendment `epic-close-story-cardinality`). This document once filed
   the gap between definition and enforcement as `T-11`; that entry is
   **withdrawn — misfiled**, the observation being true model content and
   not two sections answering one question differently `spec:§2`,
   `spec:§6.4`;
   (e) every terminal epic must have a matching events row or an `import`
   events row, else R12 reports the raw-SQL forgery signature, red
   `spec:§7`. **"Matching" is now defined** and revision 1 could not say
   what it meant: a row of the entity's transition event **whose detail
   records the transition into the entity's current terminal status** —
   mere existence of a row under the entity's event name does not match,
   `create` and the terminal transitions sharing one name, "so a forged
   terminal epic holding only its `epic create` row must be red, not
   green" `spec:§7 R12` (rev 3.63, amendment
   `r12-names-what-a-matching-event-is`). That defined predicate is the
   one the binary now applies to epics — a terminal epic matches only
   through a row whose detail stamps the transition into its current
   status, and the create-only forgery this cell names is red (landed by
   **#135** facet (a)) `spec:§7 R12`. The two questions that stood beside
   it are **ruled** (rev 3.69): the detail correlation is **scoped to
   epics**, so this card's cell is the rule's full statement rather than
   one half of it, while the **task** half is the existence test with its
   forged-bare-row residue accepted in the rule text (amendment
   `r12-scopes-detail-correlation-to-epics`, owner ruling on **#146**);
   and terminal **stories** gain a half of their own — a DISSOLVED story
   matches through its own terminal worklog row or the epic's `import`
   events row, DONE stories staying R6's (amendment
   `r12-story-half-names-its-discriminator`, owner ruling on **#142**),
   and that predicate has landed with the ruling — its import-side half
   widening §10's per-epic events obligation to an epic that received
   terminal story rows, so the stories-only legacy corpus the half must not
   flag carries the row it matches on. What §1.1's "R12 is the
   compensating detection control" and §5's deliberate-raw-SQL-writer
   clause over-promise is now bounded to that one stated residue — §7 said
   so in its own words of the wider gap `audit:second-pass §2.4`.
5. **Creation** — two verb-set entry edges, both landing outside the
   transition table by this reference §2's rule that a **table-backed**
   entity's entry edges live here, plus the bulk producers.
   (i) `epic create SLUG --goal G` → **BACKLOG**, the schema default
   `spec:§5.3`, `spec:§6.2`. Against a slug that already exists the
   refusal is certain and its **layer** is not: §6.2's `epic create` row
   states no behaviour for that case and §5.3 declares `slug TEXT PRIMARY
   KEY`, so whether the verb pre-checks or reaches the INSERT — `X:verb`
   or `X:check` — is `SS-57`, the verb-guard-versus-schema-gate precedence
   this document meets in three places. Exit 1 either way; the JSON code
   is `SS-1`, `epic-exists` being stated for an `import` corpus alone
   (`SS-59`).
   (ii) `import` may insert an epic directly in any status, terminal
   included, because the transition matrices gate the UPDATE path only;
   every import writes events rows so R12 stays green `spec:§10`,
   `spec:§5`. A corpus re-declaring an epic **this tracker's verb closed**
   is refused `epic-exists` — stated inside R16's verb-closed scope, where
   it explains why the children-only corpus is the seam `spec:§7 R16`.
   Whether the same refusal covers a corpus re-declaring an epic in any
   other status is `SS-59`.
   (iii) The two whole-database producers reach `epics` without walking
   either edge: `load` inserts every row the dump carries, and the §8.6
   migration rebuild re-emits them into a fresh DB at DDL(N). What each
   can produce and what it bypasses is this reference §10's table, which
   this field defers to rather than restating `spec:§8.5`, `spec:§8.6`.
6. **Deletion** — impossible. `epics` is an entity table and carries a
   BEFORE DELETE refusal trigger; "history is moved, never deleted" is
   schema-enforced `spec:§5`, `spec:§1`. The disposal route is DISSOLVED.
7. **Lifetime** — from `epic create` (or an `import` insert) to the end of
   the repository. A terminal epic keeps receiving a bounded post-close
   vocabulary (this reference §5.1.2 below) forever.

#### 5.1.1 State transitions

Columns are the four lifecycle verbs that address an existing epic;
`epic create` is an entry edge and lives in the Creation field above,
because a row that does not exist yet is no state of this machine. That is
the **strict** form of this reference §2's entry-edge rule — the form a
table-backed entity obeys, and the one the fileborne cards of this
reference §7 are declared exempt from.

**Two lists are declared beneath this table** and are therefore part of
coverage derivation per this reference §2: `epic close`'s six
preconditions, and `epic dissolve`'s own preconditions with its story
cascade. `epic close` is shown as one column with its guard set printed
below rather than repeated in five cells — this document's own shape
convention (this reference §2), not the practices survey's, which puts
guards inside cells and says nothing about a list beneath a table. What a
failed guard leaves behind is the specification's claim: §6.4 states the
refusal as the complete blocker list and states the writes for the success
path only — "On success, one transaction: status→CLOSED,
close_sweep→today, events row" — so a close that fails a condition leaves
no partial close `spec:§6.4`. The trigger behind every `X:matrix` cell is
`epics_transition` `spec:§5`.

| From \ Event | `epic activate` | `epic pause --why` | `epic close` | `epic dissolve --why` | Provenance |
|---|---|---|---|---|---|
| BACKLOG | `→ ACTIVE` | `X:matrix` (BACKLOG→PAUSED is not in the matrix) | `X:verb` — and the message is "epic:S is BACKLOG — it never ran; dissolve it instead" and nothing else: the admissible-source half, "close works from ACTIVE or PAUSED", is printed by the CLOSED/DISSOLVED branch alone, the two branches being exclusive (`internal/verb/epics.go@defb49f:447-452`), so the composite quotation this cell carried before revision 3 was a superset of what the BACKLOG path emits (`audit:second-pass §3`); also `X:matrix` behind it | `→ DISSOLVED`; `--why` required by CHECK; `epic dissolve`'s own preconditions — the second list below this table, not `epic close`'s six — and the story cascade apply | spec:§5.3, §5, §6.2 |
| ACTIVE | `self` | `→ PAUSED`, with `--why` recorded in `status_note` (CHECK) | `→ CLOSED` when all six conditions pass; otherwise `X:verb` **with the complete blocker list** | `→ DISSOLVED`, preconditions + cascade | spec:§5, §5.3, §6.2, §6.4 |
| PAUSED | `→ ACTIVE` — and the transition **blanks `status_note`**, so the pause reason leaves the row (revision 8, task #115's neighbouring line): `epic activate` passes an empty note into the same `UPDATE epics SET status = ?, status_note = ?` every epic transition uses, and the CHECK that requires a non-empty note only binds PAUSED and DISSOLVED, so the blanking is legal rather than accidental. The reason is not lost — the `epic` events row written at pause time carries it as `paused: <why>`, which is the trail-not-the-column rule §5.9 states for tasks, holding here too `audit:second-pass §2.1` | `self` | `→ CLOSED` (PAUSED closes; the epic ran) | `→ DISSOLVED`, preconditions + cascade | spec:§5, §5.3, §6.2, §6.4 |
| CLOSED | `X:matrix` | `X:matrix` | `X:verb` — §6.2 names the verb's admissible sources exhaustively, "`close` works from ACTIVE or PAUSED", excluding BACKLOG with a reason; CLOSED is outside that set, so a re-close is refused **at the verb**. Nothing in the *schema* refuses it — the matrix permits the self-edge and the close gate's `active_verb` condition is satisfied by the verb itself — so what is open is the refusal's shape: its message, its JSON code, and whether it reads like the BACKLOG one. That residue is `SS-14` | `X:terminal` — §6.4 lists `epic dissolve` among the writes a terminal epic refuses, `{"code":"terminal"}`, exit 1, and the precheck that makes the refusal uniform stands ahead of the cascade (landed by **#127**), so nothing runs before it and revision 1's `X:matrix` names a layer the call no longer reaches. The mechanism revisions 2–3 recorded is history and is kept because neighbouring cells were built on it: §6.4 (rev 3.49) orders the **story cascade first** and the `UPDATE epics` after, so before the precheck a CLOSED epic was child-dependent — an open homed task refusing `blocked` first, else "the §5.3 matrix trigger already aborted the transaction — cascade run, then rolled back, nothing persisted, exit 1", the same exit reached by the longer route | spec:§5, §6.2, §6.4 |
| DISSOLVED | `X:matrix` | `X:matrix` | `X:verb` — §6.2 names `close`'s admissible sources exhaustively ("`close` works from ACTIVE or PAUSED"), and DISSOLVED is outside that set exactly as CLOSED is, so the verb refuses first; the matrix stands behind it. Revision 1's bare `X:matrix` named the layer the call never reaches. The refusal's shape is `SS-14`'s residue here too | `X:terminal` — §6.4 (rev 3.49) adds `epic dissolve` to the terminal-epic refusal list, `{"code":"terminal"}`, exit 1, and that contract is what the binary keeps: the precheck runs before the cascade (landed by **#127**), so the self-edge the §5.3 matrix permits is refused before anything is written — no rewritten `status_note`, no further worklog row per story, no further epic events row. This was **the one behaviourally open terminal cell**: before the precheck the self-edge carried the whole verb and the cascade re-ran and **committed** those three writes, so `SS-2`'s "what the verb does with a self-edge" read here as *rewrite plus cascade*; it now reads as the refusal | spec:§5, §6.2, §6.4 (rev 3.49) |

`epic close` preconditions, all six, refusal = the complete blocker list,
exit 1 `spec:§6.4`: (1) every story terminal; (2) the **last
non-correction** worklog row of every story terminal; (3) `criteria check`
passes for every runnable criterion and every non-runnable criterion has
`met=1`; (4) no task in OPEN / IN-REVIEW / NEEDS-TRIAGE homed to the epic;
(5) every DONE story has a DONE worklog row with non-empty commits
(`legacy:` passes, visibly); (6) at least two stories, any status. On
success one transaction: `status→CLOSED`, `close_sweep→today`, events row
`spec:§6.4`. Condition (2) against a story carrying no worklog row at all
is `SS-15`.

**Two qualifications on "the complete blocker list", added at revision 2,
both corrected at revision 8 (task #114 (c)).** (i) **The numbering names
the conditions, not the print order.** §6.4 states the six conditions as a
numbered list and states no evaluation order beyond that numbering, and no
sentence says a failing condition stops the rest; the refusal is stated as
the *complete* blocker list, which is only meaningful if the conditions
that can be evaluated are. Revision 2 went one step further and read the
numbering as the stated order; it is not. No document states an emission
order, and the implementation's is not the numbering:
`internal/verb/close_conditions.go` evaluates the story conditions first
and emits **(6) before (1)**, and inside condition (3) the owner-attested
blockers precede the failed runnable one. A reader must therefore take a
number as naming which condition failed and never as a position in the
printed list `audit:second-pass §2.1`. (ii) **Condition (3) is not
exhaustive within itself, and that is spec-mandated.** Condition (3) reads
a runnable criterion through a `criteria check` run, and §6.2 fixes that
verb's contract as stopping **at the first failure** — so the condition
contributes **at most one** failed-runnable blocker however many runnable
criteria would fail, and completeness is a property *across* conditions,
not within this one. The second-pass audit adjudicated the behaviour
deliberate and spec-mandated for exactly this reason `spec:§6.2`,
`spec:§6.4`; `audit:second-pass §2.3`.

`epic dissolve` preconditions `spec:§6.2`: refuses while a story is
IN-PROGRESS, or while a task in OPEN/IN-REVIEW/NEEDS-TRIAGE is homed to
the epic; PLANNED/READY/BLOCKED stories are auto-DISSOLVED in the same
transaction, each getting its DISSOLVED worklog row; blocker messages for
parked tasks suggest `unpark` / `edit --detach`.

> **Not to be confused.** CLOSED and DISSOLVED are both terminal, and they
> make different claims. CLOSED asserts that the six close conditions were
> met — a claim `verify` keeps re-checking afterwards (R16) and that a
> terminal epic's write refusals exist to protect. DISSOLVED asserts
> nothing was achieved; "it never passed a close gate, so it holds no
> claim to restore" `spec:§6.4`, `spec:§7`.

#### 5.1.2 Writes guarded by epic state

> **Not to be confused.** `CLOSED` is one status with **two provenances**.
> An epic this tracker closed through the verb, and an epic that arrived
> CLOSED through `import`, are the same status value and different
> entities to two rules: R16 re-checks only the verb-closed population,
> and the `story dissolve` carve-out is "scoped by **provenance**, not by
> status" `spec:§6.4`, `spec:§7`. The table below therefore splits the
> CLOSED column.

Rows are write classes, columns are the epic's state; this is the
transposed half of the epic machine, because the guard lives on the epic
while the write addresses something else `spec:§6.4`.

| Write | BACKLOG | ACTIVE | PAUSED | CLOSED (by verb) | CLOSED (by import) | DISSOLVED | Provenance |
|---|---|---|---|---|---|---|---|
| `criteria add` | allowed | allowed | allowed | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| `criteria met` | allowed | allowed | allowed | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| `criteria edit` | allowed | allowed | allowed | `X:terminal` | `X:terminal` — the door takes no provenance carve-out: `refuseTerminalEpicExcept`'s `allowClosed` is false here, as it is for `criteria add` and `criteria met` | `X:terminal` | spec:§6.2, §6.4 |
| `criteria check` | runs, records | runs, records | runs, records | runs, **records nothing**, prints that it did not | same as verb-closed — the report-only rule is §6.2's, stated for "a **terminal** epic" with no provenance clause, and R16 relies on it | runs, records nothing | spec:§6.2, §7 R16 |
| `story add` | allowed | allowed | allowed | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| story transitions (`ready`, `start`, `block`, `unblock`, `done`) | per E-STORY | per E-STORY | per E-STORY | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| `story dissolve` of a non-terminal story | per E-STORY | per E-STORY | per E-STORY | **allowed** — the named carve-out: DISSOLVED satisfies close condition (1), its worklog row satisfies (2), and (4)–(6) do not involve story status | `X:terminal` — never passed this tracker's close gate | `X:terminal` | spec:§6.4 |
| `create --epic` / `edit --epic` (homing a task here) | allowed | allowed | allowed | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| `reopen` of a task homed here | allowed | allowed | allowed | `X:terminal`; the refusal names `edit <id> --detach` as the repair | `X:terminal` | `X:terminal` | spec:§6.4, §7 R16 |
| `edit` of the epic's goal or a story's fields | allowed | allowed | allowed | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| `edit --detach` (un-homing a task) | allowed | allowed | allowed | **allowed** — removes a violation rather than creating one | allowed (§6.4 states the carve-out without a provenance split) | allowed | spec:§6.4 |
| `worklog add --story V-N` | `X:verb` code `not-closed`; the refusal names the routes that apply in the epic's current state | `X:verb` `not-closed`, routes named | `X:verb` `not-closed`, routes named | **allowed** — V-rows are the post-close work vocabulary | allowed — the V-row rule reads `status = CLOSED`, with no provenance clause | `X:verb` `not-closed` — the schema comment says the verb "refuses V-rows unless the epic is CLOSED" and §6.2 says "epic must be CLOSED"; DISSOLVED is not CLOSED. §6.4 nevertheless lists `V-n` rows in the post-close vocabulary of "a terminal epic (CLOSED **or DISSOLVED**)": `T-14` | spec:§5.7, §6.2, §6.4 |
| `worklog add --corrects N` | allowed (any story) | allowed | allowed | **allowed** | allowed; whether the provenance scoping applies here is `SS-20` | **allowed** — correction rows may target "any story incl. terminal ones" with no epic-status clause anywhere in §5.7 or §6.2; this is the half of §6.4's terminal-epic list that its DISSOLVED wording gets right, the V-row half being `T-14` | spec:§5.7, §6.2, §6.4 |
| `link` / `unlink` artifacts | allowed | allowed | allowed | **allowed** — "a retrospective attached to a closed epic breaks no condition" | allowed | allowed | spec:§6.4 |
| `import` re-declaring this epic | not stated for this status: `SS-59` | `SS-59`, as above | `SS-59`, as above | `X:verb` `epic-exists`, exit 1 — the one stated case. R16 states it inside its **verb-closed** scope, as what makes the children-only corpus the seam it describes | `SS-59` — this population never passed this tracker's close gate, and R16's sentence is scoped to the one that did | `SS-59`, as above | spec:§7 R16 |

The guard is transition-time by construction, so R16 re-checks the claim
for state that arrives by `import` or raw SQL, which no verb guard can see
`spec:§6.4`.

#### 5.1.3 Observation

`epic list [--active]` and `epic show SLUG`. `epic show SLUG` also prints
the epic's stored **`created_at`** — verbatim, unclipped, as a
`  created_at: <timestamp>` line above every section and as a `created_at`
key in `--json`; `show epic:SLUG` renders the same field through the header
reader the two verbs share, and `epic list` renders it on neither surface
(amendment `the-idle-anchor-has-a-reader`, task #204). It is the anchor
R10(b) measures its idle window from, and before that amendment the tracked
dump was its only readback `spec:§6.2`. `epic show SLUG` also prints the
epic's linked artifacts — **ordered class → scope → relpath**, archived
ones marked `(role, archived)`, in text and `--json` alike; §6.2 states
that ordering for `epic show` in the same clause that states it for `show`
`spec:§6.2`. Since rev 3.150–3.161 its sections also carry, each only
when the stored value is non-empty, a criterion's `commits` line, a
worklog line's `gate` and `review`, a story line's `blocked` reason and
each story's own artifact lines — stated where each column lives (E-CRIT,
E-WORKLOG and E-STORY's Observation fields, and this reference §9's
`epic show` row) `spec:§6.2`. `epic list` states neither an ordering nor a cap: `SS-48`.
`prime` exposes epic state as three
disjoint lists — `epics_active[]` (slug, goal, story tally
{done, in_progress, planned, ready[], blocked[], next}, `criteria_unmet` as a
**count**, never criterion text), `epics_paused[]` (slugs) and
`epics_backlog[]` (slugs); the two backlog-type epic lists are capped at
`prime_cap`, `epics_active[]` is never capped `spec:§11.1`. **A terminal
epic appears in none of `prime`'s epic lists at all** `spec:§11.3`.
`log epic:SLUG` gives the events trail `spec:§6.2`; beyond the entity
filter its index serves, no ordering is stated for it (`SS-48`). Whether
the default `epic list` and `epic show` include terminal entities is
`SS-21`.

`verify` reads epic state through **two** advisory rules, and they read
different things: R10 reads an ACTIVE epic's capacity to receive work,
R16 re-reads a CLOSED epic's claim. **R10** fires on
**two** triggers, both scoped to an ACTIVE epic — PAUSED and BACKLOG are
deliberately silent, being intentional states `spec:§7 R10`:

- **(a) no home, no window** — no story in a **non-terminal** status: none
  PLANNED, READY, BLOCKED or IN-PROGRESS, i.e. every story terminal or no
  story at all. Reported at once, independent of any window, "because that
  is the state in which work can be recorded nowhere". Deliberately
  narrower than (b)'s story clause: a PLANNED story is a home, and a
  BLOCKED story is the sanctioned PO-absent state `spec:§7 R10`,
  `spec:§11.3`.
- **(b) idle** — no READY/IN-PROGRESS story **and** no **non-correction**
  worklog append within the window. The window's input is the
  configuration key `meta.idle_days`, a positive integer validated by
  `config set` `spec:§7 R10`, `spec:§5.1`, `spec:§6.2`. Where its value
  comes from before any `config set` writes it was filed as `SS-45` and is
  now stated: `init` seeds the three configuration keys at their §5.1
  defaults alongside the two system rows, "so a configuration key is never
  absent in a database `init` produced, and no reader needs a fallback"
  `spec:§9` (rev 3.46, amendment `init-seeds-the-configuration-defaults`).
  Against a database where the row is absent anyway — raw SQL or a legacy
  artifact, routes the integrity model already classes as tampering — §9
  states three deliberately uncoordinated behaviours, and **R10's is to
  report an infrastructure failure**: the rule cannot be evaluated
  `spec:§9`. Correction rows are excluded by name so
  that an unrelated historical correction cannot reset a neglected epic's
  clock `spec:§5.7`. **The clock is anchored, not open-ended**: (b)
  measures from the **later of** the last non-correction append and the
  epic's `created_at`, so an epic with no such append at all is idle only
  once the window has passed **since it was created**, never from second
  zero. The anchor is `epics.created_at` because it is the one date every
  epic has on every route — `epic create` writes it, and `import` derives
  it deterministically for corpora that carry no activation event at all,
  which is why an activation-event anchor was rejected; without it the
  rule asserts an elapsed duration that has not elapsed and contradicts
  its own horizon `spec:§7 R10` (rev 3.92, amendment
  `the-idle-clock-starts-when-the-epic-does`).

One epic yields one line stating whichever facts hold, and trigger (a)
shares its non-terminal-story predicate with `prime`'s `no-workable-story`
notice `spec:§7 R10`, `spec:§11.1`.

**R16** is the other reader, and it reads the *claim* a CLOSED status
makes rather than the epic's activity: a CLOSED epic that no longer
satisfies the conditions it was closed on. Scoped to epics **this tracker
closed**, discriminated by an `epic` event carrying the close stamp,
because one that arrived CLOSED through `import` never passed the gate and
holds no claim to re-check; and it re-executes nothing, reading `met` **as
stored**. Three findings, and §7 obliges **every finding to name its
repair** `spec:§7 R16`:

- a **task in OPEN/IN-REVIEW/NEEDS-TRIAGE homed to the epic** → `edit <id>
  --detach`, **or** set the task terminal. Two repairs, not one, and the
  second is why `edit --detach` is not the only route out.
- a **non-terminal story** → `story dissolve <slug> <sid> --why …`, the
  carve-out §6.4 opens for exactly this (this reference §5.1.2).
- a **criterion with stored `met = 0`** → **no verb writes that state** on
  a verb-closed epic: `criteria add` and `criteria met` refuse,
  `criteria check` is report-only there, and `import` refuses to
  re-declare such an epic — so the clause is a raw-SQL signature of R12's
  family, and R16 says so rather than naming a repair that does not exist.

R16's **ordinary producer** is a repeat or delta `import`: a corpus that
omits an epic from its `epics` list and merely references the slug from a
story or a task inserts those children under an epic a verb has closed.
Because R16 is advisory, the operator's only notice is a line `verify`
prints and no commit ever fails on `spec:§7 R16`.

### 5.2 E-CRIT — Epic criterion

1. **Identity** — `(epic, seq)`, the composite primary key `spec:§5.4`.
2. **Purpose** — executable acceptance for an epic: the criteria close
   condition (3) is checked against, and the record an epic's CLOSED
   status claims `spec:§5.4`, `spec:§6.4`.
3. **Attributes & constraints** — `epic`, a **foreign key** to
   `epics(slug)`; `seq`; `criterion` (non-empty, CHECK); `met` ∈
   {0,1} default 0; `evidence`, with CHECK `met = 0 OR evidence <> ''`;
   `commits`, default `''` (below)
   `spec:§5.4`, `spec:§5`. **One column, two provenances, one guarantee**
   (amendment `the-evidence-sink-normalizes-what-it-captures`): on the
   `criteria met` path `evidence` is operator text that passed §8.1's
   write-time gate at the door, and on the `criteria check` path it is the
   **normalized** capture of the criterion's own subprocess output — every
   byte sequence and every rune that gate's predicates reject replaced by
   `U+FFFD`, the captured line clipped on a rune boundary, and the gate
   asserted over the assembled value before the write — so a value stored
   by either path satisfies the same rule, and R17, which scans this
   column, can raise no finding a verb produced `spec:§8.1`, `spec:§6.2`,
   `spec:§7`. **`commits` is the criterion's optional provenance cell**
   (rev 3.150, amendment `criteria-carry-their-commits`): it mirrors
   `worklog.commits` — §5.7's three forms, `'<sha>..<sha>'` | `'<sha>'` |
   `'legacy: <why>'` — carries **no CHECK**, and is shape-gated at its one
   writing door, `criteria met --commits`, by the same grammar-only check
   the worklog verbs run: a non-empty value matching none of the three
   forms is a `usage` refusal at exit 1, with no git resolution at write
   time. **R5 does not read this column** — resolution and reachability
   obligations stay on `worklog.commits` `spec:§5.4`, `spec:§6.2`. The FK
   is worth naming because it sits one
   enforcement tier below the CHECKs: FK enforcement is per-connection and
   off by default in SQLite, so the DSN pragma turns it on for every driver
   connection and `verify` re-checks the whole graph with
   `foreign_key_check` in Stage 0 — the tier that catches what a foreign
   process wrote with FKs off `spec:§1.1`, `spec:§7`.
   **Kind is carried in the text, not in a column**: a
   criterion starting with `'$ '` is RUNNABLE (a shell command `criteria
   check` executes); anything else is owner-attested `spec:§5.4`.
   Vocabulary note: the criterion text is `text` on both doors — the
   `criteria add` flag and the import corpus field — with `criterion`
   accepted as an alias on both, while the column stays
   `epic_criteria.criterion` `spec:§6.2`.
   **Publication note (§14):** `criterion` is one of the user-authored
   structured fields §14 names, and since rev 3.150 `commits` is another
   through its free-text `legacy:` form — "criteria commands,
   `epic_criteria.commits`'s `legacy:` text, artifact-link notes, DoD)
   that may contain local paths if written carelessly"
   — published by `dump.sql`/`STATE.md` when the repository is public, and
   made permanent by append-only storage plus git history `spec:§14`.
4. **Invariants** — (a) `met=1` always carries evidence (CHECK, binds any
   process); (b) the runnable/attested split is explicit so that "recorded
   prose is never presented as a machine-verified pass" `spec:§5.4`;
   (c) a failing re-run of a runnable criterion **flips `met` 1→0** —
   regressions cannot stay green `spec:§6.2`; (d) on a terminal epic
   nothing is recorded, because persisting would overwrite the acceptance
   record the epic was closed on, which no verb can restore and the events
   trail does not copy `spec:§6.2`, `spec:§6.4`; (e) **`criteria check`
   never writes `commits`** — it records a verdict its own subprocess
   produced, and no commit is part of that verdict, so a `check` following
   a `met` leaves the cited range standing beside the evidence it rewrites
   `spec:§6.2`.
5. **Creation** — `criteria add SLUG --text T` (alias `--criterion`) →
   `met=0`, `evidence=''`, `commits=''` `spec:§5.4`, `spec:§6.2`. Three refusals and one
   decoding obligation ride the two spellings, and §6.2 states all four.
   (1) Supplying **both** flags with different values is a `usage`
   refusal — an ordinary `X:verb` cell at **exit 1**. Revision 1 read
   §6.2's word `usage` as naming §3.2's exit class and rendered this
   refusal exit 2; §6.1 now scopes the word, and a verb-body refusal
   "exits **1** whatever JSON `code` token it carries, and the token
   `usage` on such a refusal names the caller's mistake, not the exit
   class" `spec:§6.1` (rev 3.45, amendment
   `usage-names-a-code-not-an-exit-class`); the audits measured exit 1 on
   every verb-body `usage` case they reached `audit:first-pass §2.2
   (A-1/B-7)`. (2) Supplying **neither** flag is also a refusal,
   and its message **names the other surface's spelling** — the corpus
   field — "for the reader who guesses a third". (3) Symmetrically, the
   corpus's **unknown-field** refusal names the flag's spelling. (4) The
   both-flags refusal is what obliges the corpus's two decoded fields to
   **distinguish absent from present-and-empty**: without that
   distinction an empty second field could not be told from an omitted
   one, and the refusal could not fire `spec:§3.2`, `spec:§6.2`. The verb
   takes **no seq**, while the primary key is `(epic, seq)` and `criteria
   met SLUG SEQ --evidence E` requires one, so the allocation of `seq` is
   the tool's — how, is `SS-36`, the mirror of `SS-10` for story ids
   `spec:§5.4`, `spec:§6.2`. Also by
   `import`, but **`--format json` only**: the md-table reader carries no
   `criteria` section at all, so an adopter choosing md-table loses
   criteria by choosing the format `spec:§10`. `load` and the §8.6
   migration rebuild reach the table as whole-database producers, bounded
   by this reference §10 `spec:§8.5`, `spec:§8.6`.
6. **Deletion** — impossible: `epic_criteria` is an entity table with a
   BEFORE DELETE refusal trigger `spec:§5`. The ROW is therefore permanent,
   and a criterion added by mistake stays. Its TEXT is not: since
   `a-criterion-can-be-corrected` (spec rev 3.84) a fourth `criteria`
   subverb, `criteria edit SLUG SEQ --text|--criterion T`, rewrites one
   stored criterion in place at the same `seq` and **resets `met` to 0,
   `evidence` to empty and `commits` to empty** on the edited row — the
   third column joined the reset at rev 3.150 — under every
   text gate `criteria add` carries plus a `no-change` refusal, and
   refused on a terminal epic `spec:§5`, `spec:§6.2`, `spec:§6.4`. The
   success line still reads `criterion N edited; met and evidence
   cleared`, naming two of the three `spec:§6.2`. The generic `edit`
   verb is still not that door — its flag set is `--title`, `--goal`,
   `--note`, `--append-note`, `--dod`, `--epic|--detach`, `--story`
   `spec:§6.2` — and the correction lives on the `criteria` family, where
   the epic slug and the `seq` already are. That answers `T-7` and the
   second half of `SS-12`.
7. **Lifetime** — the epic's lifetime.

#### 5.2.1 State transitions

Two auxiliary row axes are declared here rather than left to be inferred
from the row labels. The card's declared states are `unmet` and `met`
(this reference §3); the rows cross them with the **kind** axis — runnable
(`'$ '`-prefixed) versus owner-attested — because §6.2 gives the two kinds
different doors, and a table keyed on state alone could not say so. The
last row is keyed on a state of a **different** entity, the epic's, and is
the same device E-STORY uses (this reference §5.3.1): it collects what the
terminal-epic guard does to this card's writes, so that no cell above has
to carry a per-column epic condition.

**One list is declared beneath this table** and is part of coverage
derivation per this reference §2: `criteria check`'s run contract, its
threat model, and the no-runnable-criterion case that the cells above
point at.

| From \ Event | `criteria met SEQ --evidence` | `criteria check` — the criterion passes | `criteria check` — the criterion fails | `epic close` gate | Provenance |
|---|---|---|---|---|---|
| unmet, runnable (`$ ` prefix) | `X:verb` — "`met` is for owner-attested (non-runnable) criteria only"; refusal shape `SS-12` | the pass and its timestamp are **recorded as evidence**; whether the record also flips `met` `0→1` is not stated in as many words — §6.2 states the `1→0` flip only, and the register weighs the counter-reading: `SS-46` | the failure and its timestamp are **recorded as evidence** too — §6.2's "records pass/fail + timestamp as evidence" governs both outcomes; the criterion stays unmet; `check` **stops at the first failure**, so later criteria are not evaluated, and exits 1 | close condition (3) reads a runnable criterion through a `criteria check` run **at close time**, not through the stored value: the close re-executes the check and is blocked **iff** that run fails, the failure listed among the blockers. Whether the gate's own run **persists** what the verb persists — the evidence, and any `met` write — is `SS-53`; §6.4 names writes for the success path only | spec:§5.4, §6.2, §6.4 |
| unmet, attested | `→ met`, evidence required by CHECK; `--commits`, when given, is stored after the door's shape gate (`usage`, exit 1, on a value in none of §5.7's three forms), and "an omitted one leaves the column empty" | `n/a` — `check` executes only `$ `-prefixed criteria | `n/a`, as above | blocks the close: condition (3) requires `met=1` for every non-runnable criterion | spec:§5.4, §6.2, §6.4 |
| met, runnable | `X:verb` as above | stays met; evidence rewritten with the new pass + timestamp | **`→ unmet`** (`met` `1→0`), the failing run and its timestamp **recorded as evidence** exactly as a pass is — §6.2 records pass/fail on both outcomes; `check` exits 1 | the same re-execution: a stored `met = 1` does not carry a runnable criterion through condition (3), so the close's own run decides — a failure blocks, a pass does not. Whether that run **persists** anything, the `1→0` flip included, is `SS-53`: §6.2 states the flip for the *verb*, §6.4 states the gate's writes for the success path only, and §6.4's "no partial close" reading (this reference §5.1.1) cuts against a failed close leaving a flipped `met` behind | spec:§6.2, §6.4 |
| met, attested | a repeat whose effect already holds; whether evidence is overwritten is `SS-35`, and what a repeat does to a stored `commits` rides the same question — §6.2 states the omitted flag for the call ("leaves the column empty") and not for a repeat over a stored range | `n/a` — `check` executes only `$ `-prefixed criteria | `n/a`, as above | satisfies condition (3) | spec:§5.4, §6.4 |
| any state, epic terminal | `X:terminal`; on a **runnable** criterion the refusal the two runnable rows carry applies as well (`met` is for owner-attested criteria only, `X:verb`), and which of the two layers speaks first is `SS-57` | runs and **records nothing**, printing that it did not | runs, records nothing, prints that it did not — and **still exits 1**: §6.2's "exits 1 on any failure" is a clause of the verb's own contract, while the terminal carve-out is scoped by its own reasoning to *persistence* ("records NOTHING … because persisting would overwrite the acceptance record"), so it does not reach the exit code. `SS-13` is the neighbouring silence and is **not** this: it is `check` on an epic with no runnable criterion at all | not `n/a`: from a DISSOLVED epic `epic close` is `X:matrix`, and from a CLOSED one it is `X:verb`, §6.2's admissible sources being ACTIVE or PAUSED — the refusal's shape is `SS-14` (this reference §5.1.1). Were a re-close to run, the gate's six conditions would re-execute, condition (3) reading this criterion through a fresh `criteria check` run as the rows above describe — while the terminal-epic rule in this row's other columns still governs what that run may record | spec:§5, §6.2, §6.4 |

`criteria check` runs with cwd = repo root, inherited env, a per-command
timeout, stopping at the first failure `spec:§6.2`. Threat model, quoted
because the ADR leans on it: runnable criteria are shell commands from
repo state, and executing them "is the same trust decision as running the
repo's build/tests or its tracked hooks; a hostile branch already owns
those surfaces" `spec:§6.2`, `adr:0001`. The sentence lives in §6.2 and
points *at* §14; the ADR cites the two separately, and so does this
document. Behaviour on an epic with no runnable criterion at all is
`SS-13`.

> **Not to be confused.** `met = 1` means two different things depending
> on the criterion's kind: machine-verified (a `$ ` command exited 0, with
> the run recorded as evidence) or owner-attested (a human wrote evidence
> prose). The schema stores one flag; only the text's prefix distinguishes
> them `spec:§5.4`. And R16 reads `met` **as stored** — it re-executes
> nothing, deliberately, because reusing the close gate's engine would run
> repo-state shell commands inside `verify` `spec:§7`.

#### 5.2.2 Observation

`epic show SLUG` `spec:§6.2`, which prints `  commits: <value>` under the
criterion line **when the column is non-empty** and nothing when it is
empty; `show epic:SLUG` prints **no criterion line** — it shares only the
header reader with `epic show` — and so no commits line either (rev 3.150
and 3.159, amendments `criteria-carry-their-commits` and
`show-epic-prints-no-criterion-line`) `spec:§6.2`; `criteria check SLUG`
output;
`prime.epics_active[].criteria_unmet` — a **count**, never criterion text,
and only for ACTIVE epics `spec:§11.1`. R16 reports a verb-closed epic
whose stored `met` has gone to 0, and says that no verb writes that state
there, so the clause is a raw-SQL signature of R12's family `spec:§7`. The
mirror question — which door writes `met = 1` for a **runnable**
criterion, whose only *explicit* `met` write is `criteria check`'s `1→0`
flip — is `SS-46`. It was once carried further, as `T-20`, on the reading
that an epic could pass the close gate holding a runnable criterion whose
stored `met` never left 0, making R16 flag the ordinary close path. That
entry is **withdrawn — misfiled**: §6.2's own wording presupposes the
opposite direction exists, since a flip "on a failing **re-run**" and the
gloss "regressions cannot stay green" both require `met = 1` to be
reachable for a runnable criterion, and the only candidate writer on that
side is a passing check. The reading that produced the tension was this
document's `spec:§6.2`, `spec:§6.4`, `spec:§7`.

### 5.3 E-STORY — Story

1. **Identity** — `(epic, id)`, where `id` matches `S[0-9]*` (CHECK); ids
   are per-epic, and `V-<number>` is reserved for post-close validation
   worklog rows and is therefore never a story id `spec:§4`, `spec:§5.7`.
   The reference grammar for a story is `epic:SLUG/SID`, but the story
   verbs take the **split** positional pair `SLUG SID` `spec:§4`,
   `spec:§6.2`. The pair survives the epic half of that convention: the
   `SLUG` in it takes the bare slug and the `epic:SLUG` form alike, while
   the combined `epic:SLUG/SID` is never admitted as a single positional —
   the strip removes one leading `epic:` and what is left carries a `/`,
   which is not a lawful slug. The six transitions and `story add` PRINT
   `epic:SLUG/SID`, the reference form `show` takes — and, since rev
   3.153, the form `link` and `unlink` take for a story's artifact link
   `spec:§6.2`.
2. **Purpose** — one increment of an epic; its DoD is a command or
   invariant rather than prose — an authoring discipline, not a schema or
   verb gate, since no check distinguishes a command from prose
   `spec:§2`.
3. **Attributes & constraints** — `epic`, a **foreign key** to
   `epics(slug)` (the per-connection tier, re-checked by Stage 0's
   `foreign_key_check` — see E-CRIT) `spec:§5`, `spec:§1.1`, `spec:§7`;
   `id`; `title` (non-empty, CHECK); `status` ∈
   {PLANNED, READY, BLOCKED, IN-PROGRESS, DONE, DISSOLVED}, default
   PLANNED; `dod`; `blocked` (reason text). CHECK
   `NOT (status = 'IN-PROGRESS' AND blocked <> '')`. Partial unique index
   `wip_one_per_epic ON stories(epic) WHERE status = 'IN-PROGRESS'`
   `spec:§5.7`. The two free-text columns earlier revisions listed here,
   `consumes` and `produces`, are **gone with schema version 3** (rev
   3.153, amendment `stories-link-their-artifacts`): a story's inputs and
   outputs are `story_artifacts` rows — E-ALINK, this reference §6.2 —
   and `(epic, id)` is the pair two other tables now reference, that link
   table and `tasks(epic, story)` (E-TASK) `spec:§5.7`, `spec:§5.8`,
   `spec:§5.5`.
   **Publication note (§14):** `dod` is one of the user-authored
   structured fields §14 names alongside criteria commands — it "may
   contain local paths if written carelessly", it is published by
   `dump.sql`/`STATE.md` when the repository is public, and append-only
   storage plus git history make that permanent `spec:§14`.
4. **Invariants** — (a) **WIP = 1 per epic**, enforced by the index, so it
   binds any process — "a schema index, not a rule"; the limit is
   deliberately per-epic `spec:§2`, `spec:§5.7`; (b) DoR: a story starts
   only with an empty `blocked` field `spec:§2`; (c) DONE and DISSOLVED
   are terminal — "story reopening is schema-illegal on the UPDATE path,
   matching §5.7's rework-is-a-new-story rule" `spec:§5`; (d) the
   lifecycle verbs `start`, `block`, `done`, `dissolve` each append their
   worklog episode row, so "a story's last row is terminal exactly when
   the story is" `spec:§5.7`; (e) a DONE story must have a DONE worklog
   row with commits, and the converse — R6, both directions, correction
   rows excluded `spec:§7`.
5. **Creation** — `story add SLUG --title T` → **PLANNED** (schema
   default) `spec:§5.7`, `spec:§6.2`; the verb takes no S-id, so id
   allocation is the tool's (`SS-10`). Also by `import`, in any status
   including terminal ones, and the importer **must materialize a story
   row for every S-id the worklog references** (`V-` rows exempt by
   definition) **in the status that story's last episode implies** —
   resolved-date order with corpus order as the tiebreak; DONE, DISSOLVED
   and IN-PROGRESS settle it, a trailing BLOCKED-ON-OWNER row does not
   (`story unblock` appends nothing, so that row is equally the signature
   of a BLOCKED story and of an unblocked one) and falls to the **PLANNED
   floor** `spec:§6.2`, `spec:§10` (rev 3.69, amendment
   `import-prose-matches-the-landed-door`, landed by task **#109** in
   1091648; revision 5 knew only the constant PLANNED). A corpus whose
   worklog leaves **two** of an epic's stories mid-flight is refused
   `wip`, both ids named — `wip_one_per_epic` admits one, and the door
   speaks rather than the partial index `spec:§6.2`. `load` and the §8.6 migration rebuild reach
   `stories` as whole-database producers, bounded by this reference §10
   rather than restated here `spec:§8.5`, `spec:§8.6`.
6. **Deletion** — impossible; `stories` is an entity table with a BEFORE
   DELETE refusal trigger `spec:§5`. The disposal route is DISSOLVED, and
   rework of a DONE story is a **new** story — "the old story's history
   stays true" `spec:§5.7`.
7. **Lifetime** — from `story add` to the end of the repository; a
   terminal story keeps receiving correction worklog rows forever — a
   correction "may target any story incl. terminal ones" `spec:§5.7`.

#### 5.3.1 State transitions

The rows are the story's own states, plus a final row keyed on a state of
the **epic** — the same device E-CRIT uses (this reference §5.2.1) —
because §6.4's terminal-epic guard hangs on the epic and would otherwise
have to be repeated as a condition inside every cell above. Every cell
above that row therefore assumes a non-terminal epic; the row itself
states what the guard does, so the fact is a cell rather than prose.

**Three lists are declared beneath this table** and are part of coverage
derivation per this reference §2: which events row each lifecycle verb
writes, the `unblock --resolution` authoring contract, and — added at
revision 2 — the **layering note** that says why five of the seven verb
columns carry `X:verb` where revision 1 wrote `X:matrix`. The trigger
behind every `X:matrix` cell is `stories_transition` `spec:§5`.

| From \ Event | `story ready` | `story start` | `story block --reason` | `story unblock --resolution` | `story done --commits --gate` | `story dissolve --why` | `epic dissolve` cascade | Provenance |
|---|---|---|---|---|---|---|---|---|
| PLANNED | `→ READY`; no worklog row — no worklog state exists for this transition | `X:verb` — `start` requires READY; `X:matrix` behind it (PLANNED→IN-PROGRESS is not in the matrix) | `→ BLOCKED` + a BLOCKED-ON-OWNER worklog row (reason in `note`) + a `story` events row carrying the reason — prefixed, the code writing the detail as `block: <reason>` rather than the bare reason (`audit:second-pass §3`) | matrix permits PLANNED→READY, so the schema does not refuse; whether the verb does is `SS-6` | `X:verb` — `wrong-state`, sources named (the layering note below); PLANNED→DONE is absent from the matrix behind it. `SS-24` asked whether such a verb-level requirement exists at all: it does, as one branch of the shared `sources` precheck | `→ DISSOLVED` + a DISSOLVED worklog row. Where `--why`'s text lands is `SS-52`: §6.2 states the flag, and `stories` declares no reason column but `blocked`, whose own meaning is the DoR gate | `→ DISSOLVED` + a DISSOLVED worklog row, same transaction as the epic's | spec:§5, §5.7, §6.2 |
| READY | `self`; verb behaviour `SS-2` | `→ IN-PROGRESS` + an IN-PROGRESS worklog row when DoR holds (`blocked = ''`) and the epic's WIP slot is free. The two failure branches are **different refusals**: the slot already taken is `X:wip`, naming the story that holds it; a READY story whose `blocked` is non-empty cannot be represented as IN-PROGRESS at all — CHECK `NOT (status = 'IN-PROGRESS' AND blocked <> '')` — so that branch is `X:check`. Which layer speaks first, the verb's DoR test or the CHECK, is `SS-57`; the abort's message shape is `SS-26`. That branch depends on a READY story with a non-empty `blocked` being reachable at all, which is itself open in two places — whether `unblock` clears the field (`SS-5`) and whether the field may be non-empty outside BLOCKED (`SS-32`) | `→ BLOCKED` + BLOCKED-ON-OWNER row + `story` event | `self` on the matrix; `SS-6` | `X:verb` — `wrong-state`, sources named (the layering note below); READY→DONE is absent from the matrix behind it; `SS-24` as in the PLANNED row | `→ DISSOLVED` + DISSOLVED row | `→ DISSOLVED` + DISSOLVED row | spec:§5, §5.7, §6.2, §6.3 |
| BLOCKED | matrix permits BLOCKED→READY; the catalog gives that edge to `unblock --resolution`, and whether `ready` is refused here is `SS-4` | `X:matrix` (BLOCKED→IN-PROGRESS absent from the matrix); DoR also fails while `blocked <> ''` | `self`; `SS-2` | `→ READY`; `--resolution` is **required and verb-enforced only** (the schema cannot see flag text), recorded verbatim in the same transaction's `story` events row; no worklog row is appended. Whether `stories.blocked` is cleared is `SS-5` | `X:verb` — `wrong-state`, sources named (the layering note below); BLOCKED→DONE is absent from the matrix behind it; `SS-24` as in the PLANNED row | `→ DISSOLVED` + DISSOLVED row | `→ DISSOLVED` + DISSOLVED row | spec:§5, §5.7, §6.2 |
| IN-PROGRESS | `X:verb` — `wrong-state`, sources named (the layering note below); behind it there is no un-start edge in the matrix either | `self` on the matrix; the WIP slot is satisfied by the row itself — though the verb's own pre-query does not exclude the target story, so the observed refusal is `wip` naming the story itself (this reference §2, `X:wip`); `SS-2` | `→ BLOCKED` + BLOCKED-ON-OWNER row + `story` event; **frees the WIP slot** — the sanctioned move when work stops on an owner question or any other blocker | `X:verb`, as above (IN-PROGRESS→READY is absent from the matrix behind it) | `→ DONE` + a DONE worklog row with `commits`; `--commits` and `--gate` required, `--review` optional; **status flip and row are one transaction — no non-atomic path exists**. Whether the verb carries an IN-PROGRESS requirement of its own — the *existence* of that verb-level rule, which nothing in this row turns on because the matrix permits the edge — is `SS-24` | `→ DISSOLVED` + DISSOLVED row | `X:verb` — `epic dissolve` refuses while a story is IN-PROGRESS (close-grade precondition) | spec:§5, §5.7, §6.2, §11.3 |
| DONE | `X:verb` — `wrong-state`, sources named (the layering note below); DONE→READY is absent from the matrix behind it | `X:matrix` | `X:verb`, as above; DONE→BLOCKED is absent from the matrix behind it | `X:verb`, as above; DONE→READY is absent from the matrix behind it | `self` on the matrix; verb behaviour is `SS-2`, and the **second DONE worklog row** a rewriting self-edge would append — neither a status column nor an events row, so outside `SS-2`'s scope — is `SS-56` | `X:verb`, as above; DONE→DISSOLVED is absent from the matrix behind it | `n/a` — the cascade covers PLANNED/READY/BLOCKED only; a terminal story needs no cascade | spec:§5, §6.2; audit:first-pass §2.3 |
| DISSOLVED | `X:verb` — `wrong-state`, sources named (the layering note below); the matrix stands behind it | `X:matrix` | `X:verb`, as above | `X:verb`, as above | `X:verb`, as above (DISSOLVED→DONE is absent from the matrix behind it); `SS-24` asked whether a verb-level source requirement exists at all, and the same precheck answers yes for this verb | `self`; `SS-2` | `n/a`, as above | spec:§5, §6.2; audit:first-pass §2.3 |
| any state, epic terminal | `X:terminal` | `X:terminal` | `X:terminal` | `X:terminal` | `X:terminal` | **allowed on a verb-closed epic only** — the named carve-out (this reference §5.1.2): DISSOLVED satisfies close condition (1), the worklog row it appends satisfies (2), and (4)–(6) do not involve story status. On a DISSOLVED epic, and on one that arrived CLOSED through `import`, `X:terminal` — neither passed this tracker's close gate | `X:terminal` — §6.4 lists `epic dissolve` among the terminal-epic refusals, `{"code":"terminal"}`, exit 1, and the precheck that puts it ahead of the cascade has landed (**#127**): nothing is written on either terminal status, which is the outcome revision 1's "stopped before any cascade" named by the wrong route. That route is kept as history because the cells around it were built on it — §6.4 (rev 3.49) orders the story cascade **first** and the `UPDATE epics` after, so before the precheck a CLOSED epic ran the cascade and had it **rolled back** by the matrix abort (exit 1, nothing persisted) while a DISSOLVED one re-ran it and **committed**: a further DISSOLVED worklog row per re-cascaded story, a rewritten `status_note` and a further epic events row on the epic side, no per-story events row. `SS-2`'s sub-question — whether a rewriting self-edge re-runs the cascade — is answered by the refusal that now precedes it | spec:§5, §6.4 (rev 3.49, amendment `epic-dissolve-on-a-terminal-epic-is-stated`) |

**The layering note — why five columns read `X:verb`.** `story ready`,
`story block`, `story unblock`, `story done` and `story dissolve` share one
verb-level `sources` precheck, and every illegal source status reachable
through them is refused **there**: JSON code `wrong-state`, a message
naming the statuses the verb accepts, exit 1. The `stories_transition`
abort those cells named at revision 1 is **unreachable from these five
verbs**; only `story start`, which does not travel that path, genuinely
reaches the matrix, so its cells keep `X:matrix`. Nothing changes in the
outcome — the pair is refused either way — and nothing changes in the
contract §6.2 states for `start` (READY + DoR + WIP). What changes is
which layer a later reader may expect to speak, and therefore which
message and which code a caller sees. The specification states both layers
and never their order, which is the precedence silence `SS-57` already
records for three other sites, and the first-pass audit adjudicated the
arrangement a deliberate layered defence inside that silence, with
friendlier messages as its purpose; `SS-57` gains these five verbs as
decided instances `spec:§5`, `spec:§5.7`, `spec:§6.2`;
`audit:first-pass §2.3 (B-1, B-3–B-6)`.

Which events row each lifecycle verb writes is stated only for `block` and
`unblock` (`event='story'`, detail = the block reason / the unblock
resolution) `spec:§5.9`, `spec:§6.2` — and the code prefixes the first of
the two: `block` writes `block: <reason>`, while only `unblock`'s
resolution rides into the detail verbatim (`audit:second-pass §3`); for
`ready`, `start`, `done` and `dissolve` it is `SS-7`. Whether `block`'s
status flip and worklog row are one transaction was once filed as
`SS-25`; that entry is **withdrawn — answered**: §6.1's write-verb
sequence puts *every* verb's mutation and its events row inside one
transaction, and §11.2's "no transaction spans
both" — the story side and the task side of one PO question — is coherent
only if the story-side pair, status and worklog row, sits inside one
`spec:§6.1`, `spec:§11.2`.

`unblock --resolution` authoring contract, verb-enforced and
prompt-enforced rather than schema-enforced `spec:§6.2`: when the block was
an owner question, the resolution starts with the literal greppable prefix
`PO:` and quotes the verdict — "a provisional instruction … IS a verdict
and is quoted like one; a decision living only in chat does not exist";
when the block was external (a dependency, an outage), it states the
observed fact that cleared it, with no prefix. The literal token is
locale-fixed for greppability.

> **Not to be confused.** `stories.status` is the **one current-state
> surface**; the worklog is **history** `spec:§2`. A story's episodes and
> its status are kept in step by the verbs, not by a constraint — the only
> tie stated anywhere is R6's DONE⇔DONE-row rule, and it sits at the
> **verify** level rather than in the schema: §5's enforcement map files
> the R-rules under "verbs + `verify` … verify detects the rest", and §7
> lists R6 among the Stage-1 rules `spec:§5`, `spec:§7`.

> **Not to be confused.** One PO question shows up in **three
> status-bearing columns kept in step by the verbs**: the question task at
> `tasks.status='IN-REVIEW'`, the story at `stories.status='BLOCKED'` with
> the reason in `stories.blocked`, and the episode row at
> `worklog.state='BLOCKED-ON-OWNER'`. "One waiting state, three
> vocabularies by design" — and since rev 3.149 the task↔story
> correlation is **schematic**, where earlier revisions of this document
> recorded it as conventional: the question task carries `tasks.story`,
> the blocked story's id with that story's epic, so "which task answers
> which story" is a query over the `(epic, story)` pair, not a reading of
> prose. The column is the whole mechanism — no column on `stories`
> points back — and a question task left without a story "is not an
> illegal state": it falls back to the old convention, shared epic plus
> prose, as a working-contract lapse (amendment
> `tasks-carry-their-story`) `spec:§11.2`.

#### 5.3.2 Status-preserving events

`edit` never touches statuses — §6.2's `edit` row ends "Never statuses."
`spec:§6.2` — so its effect on a story is a
field rewrite with the status left where it was — the story-side mirror of
E-TASK's own status-preserving table. §6.2 states **one** `edit` row for
every reference form, and since the amendment
`each-edit-branch-refuses-the-flags-it-does-not-read` that row does split its
flag set per entity type: a story reference takes `--title` and `--dod`,
and a flag of another kind's domain is refused
`usage` at exit 1 before any write `spec:§6.2`. Those two are the flags that
name a column the `stories` table declares `spec:§6.2`, `spec:§5.7`. The
branch **lost `--consumes` and `--produces` with the columns** (rev 3.153,
amendment `stories-link-their-artifacts`): a story's inputs and outputs are
`link`ed artifacts, and either flag on a story reference is now the same
foreign-flag `usage` refusal `spec:§6.2`. Rows are
the story's status; the guard that decides every cell lives on the *epic*,
not on the story.

| Story status | `edit epic:SLUG/SID --title/--dod`, epic non-terminal | the same `edit`, epic terminal (CLOSED by verb, CLOSED by import, or DISSOLVED) | Provenance |
|---|---|---|---|
| PLANNED | fields rewritten, old and new values logged; status untouched | `X:terminal` — §6.4 names "`edit` … of a story's fields" in the closed list of writes a terminal epic refuses, `{"code":"terminal"}`, exit 1 | spec:§6.2, §6.4 |
| READY | as above | `X:terminal`, as above | spec:§6.2, §6.4 |
| BLOCKED | as above | `X:terminal`, as above | spec:§6.2, §6.4 |
| IN-PROGRESS | as above | `X:terminal`, as above — though an IN-PROGRESS story on a terminal epic is itself unreachable through verbs, `epic close` requiring every story terminal and `epic dissolve` refusing while one is IN-PROGRESS | spec:§6.2, §6.4 |
| DONE | whether the verb refuses on a **terminal story** whose epic is still active is not stated — §6.4's guard is keyed to the epic's status and §6.2's `edit` row carries no story-status clause: `SS-37` | `X:terminal`, as above | spec:§6.2, §6.4 |
| DISSOLVED | `SS-37`, as above | `X:terminal`, as above | spec:§6.2, §6.4 |

`--epic`/`--detach` are absent from this table on purpose: they re-home a
**task**, and a story's epic is half its primary key `spec:§5.7`,
`spec:§6.2`; `--story`, which attributes a task to a story, is a task flag
for the same reason. `--goal`, `--note` and `--append-note` name no
`stories` column either `spec:§5.7`.

#### 5.3.3 Observation

`show epic:SLUG/SID` — stories show their episodes, and the reference
prints what the row and its links store: `dod` (since rev 3.86) and
`blocked` (since rev 3.152), each **when non-empty**, as two
`  LABEL: VALUE` lines above the episode list — the reason text being "the only one of the three
status-bearing columns §11.2 pairs that says *what* the owner was asked" —
and the story's linked artifacts between those lines and the episodes,
under the same `  artifacts:` heading, form and ordering a task's and an
epic's use; the `--json` keys are `dod`, `blocked` and `artifacts`, the
last carried only when the story has a link, an empty field printing no
line and carrying no key; neither field is clipped (rev 3.152 and 3.153,
amendments `show-prints-the-gate-and-the-block` and
`stories-link-their-artifacts`) `spec:§6.2`;
`epic show SLUG`, whose `stories:` line gains ` blocked: <value>` when
non-empty and which prints each story's artifacts as one `  artifacts:
<line>` line per link immediately below that story's `  stories:` line —
in `--json` a `story_artifacts` array of strings, each `SID <line>`,
ordered by story and then class → scope → relpath, `[]` when no story of
the epic has a link (rev 3.161, amendment
`a-story-link-is-read-where-its-siblings-are`) `spec:§6.2`;
`prime.epics_active[].stories{done, in_progress,
planned, ready[], blocked[], next}` — `planned` is part of the tally
deliberately, so that an epic holding three PLANNED stories and an empty
epic do not render identically, and `next` is the one story
`rules.StoryToOffer` returns for that epic as `{id, status}` (no title:
that would be a third naming field), last inside the object, its `id`
under the same §4 bound `ready[]`/`blocked[]` carry, ordered IN-PROGRESS
first — the WIP index admits one per epic — then READY, BLOCKED, PLANNED,
ties by the numeric part of the id and then the raw id `spec:§11.1`;
`prime.sprint_goals[]` — every
IN-PROGRESS story as an `(epic, story, title)` tuple, **including one whose
epic is PAUSED**, which is the one window into a paused epic's in-flight
work, and never capped `spec:§11.1`. `prime.notices[]` carries
`no-workable-story` per ACTIVE epic with no story in a non-terminal status
`spec:§11.1`; `stories.next` is **absent — not null, not empty — if and
only if** that same epic carries that notice in the same payload, the two
being renderings of one predicate rather than a coincidence `spec:§11.1`. R10(a) reports the same condition in `verify` — advisory,
never affecting the exit code `spec:§7`. Whether DISSOLVED stories appear
in default listings is `SS-21`.

### 5.4 E-WORKLOG — Worklog row

1. **Identity** — `(epic, seq)`, the composite primary key, with `seq`
   **contiguous per epic**, enforced on INSERT by trigger
   `worklog_seq_contiguous`, message `worklog seq must be contiguous per
   epic` `spec:§5`, `spec:§5.7`.
2. **Purpose** — the append-only ledger of execution episodes; done is
   proven by a commit range a fresh agent can `git show` `spec:§2`. It is
   history, not a status home `spec:§5.7`.
3. **Attributes & constraints** — `epic`, a **foreign key** to
   `epics(slug)` (the per-connection tier, re-checked by Stage 0's
   `foreign_key_check` — see E-CRIT) `spec:§5`, `spec:§1.1`, `spec:§7`;
   `seq`; `story` (a story id, or `V-<n>`; **FK-free by design** because
   the target is composite and V-rows have no story row — guarded by R4
   instead, the one column here deliberately outside the FK tier);
   `date` — carrying, since amendment
   `the-timestamp-form-is-judged-in-every-column-that-holds-it`, a **form
   guard**: it holds §5's one stored timestamp form,
   `2006-01-02T15:04:05Z`, judged by §7's R17 at both partitions, and the
   same amendment bounds the one writer that could have broken it, the
   importer's git leg, whose UTC year outside `0000..9999` now disqualifies
   the leg rather than reaching the column; `state` ∈ {IN-PROGRESS,
   DONE, BLOCKED-ON-OWNER, DISSOLVED} (CHECK); `commits`
   (`'<sha>..<sha>'` | `'<sha>'` | `'legacy: <why>'` — a domain that is
   **gated at write time** at both writing doors, `story done --commits`
   and `worklog add --commits`, an out-of-form value being a verb-body
   `usage` refusal at exit 1, grammar-checked only and never resolved
   against the repository, R5 keeping the resolution obligation post-hoc;
   the enforcement landed (task **#158**, hardening batch B5-L3) — both
   doors call one `checkCommitsShape` gate answering from the single
   `commitsFormOK` predicate, so the screen no longer stops at
   non-emptiness and §8.1's control-character gate `spec:§5.7`,
   `spec:§6.2`, rev 3.69, amendment `worklog-commits-shape-is-gated`);
   `gate`; `review`;
   `corrects` (NULL normally — one of the four columns in the whole
   schema permitted to store NULL, `tasks.story` having joined the list
   with schema version 3; rev 3.163, amendment `four-columns-store-null`);
   `note` `spec:§5`, `spec:§5.7`.
   **Publication note (§14):** `commits` carries a de-anonymization
   property no other column here has — the SHAs it records "resolve, in
   any clone, to git objects carrying author name/email/timestamps",
   stated by §14 as inherent to git provenance "so nobody assumes
   otherwise"; the surrounding worklog text is published by
   `dump.sql`/`STATE.md` in a public repository like every other note
   `spec:§14`.
4. **Invariants** — (a) **no UPDATE and no DELETE**: triggers
   `worklog_no_update` / `worklog_no_delete`, both raising `worklog is
   append-only` `spec:§5`; (b) seq contiguity per epic, which also binds
   the migration rebuild path — a transform that renumbers or splits
   worklog rows must re-emit each epic's seq contiguously or the rebuild
   aborts `spec:§8.6`; (c) `corrects` must name an **original**
   (non-correction) row of the same story, with a smaller seq, and the
   correction's `state` must equal the corrected row's state — of which
   the original-row and matching-state clauses are the verb-level rules
   re-checked by R4, while the **smaller-seq** clause is enforced by the
   **insert mechanism**, an appended row's `seq` being the epic's
   `MAX(seq)+1` so that no verb call can name a target that is not
   smaller; R4 checks it as a rule about the table, which a raw-SQL or
   migration-produced row can violate where a verb cannot `spec:§7 R4`
   (rev 3.69, amendment `worklog-add-prose-matches-the-verb`; revision 5
   called the whole set verb-level). Chains therefore cannot form and "what a
   correction means never recurses" `spec:§5.7`, `spec:§7`; (d) correction
   rows are excluded **by name** from R6, from R10's idle clock, and from
   close condition (2) `spec:§5.7`; (e) `V-` rows exist only on CLOSED
   epics — verb-refused and re-checked by R4 `spec:§5.7`, `spec:§7`;
   (f) non-`legacy:` commits must resolve via `git cat-file` — R5
   `spec:§7`. R5 is one of the surfaces the accepted decision record keeps
   **in** scope while ruling filesystem containment out: a
   repository-supplied `commits` value reaches a `git` subprocess, and it
   must arrive there as data and never as an option `adr:0001`.
5. **Creation** — four producers, and one INSERT-time gate they all pass
   through. The gate first: the trigger `worklog_seq_contiguous` fires
   BEFORE INSERT and aborts with `worklog seq must be contiguous per epic`
   whenever `NEW.seq` is not `COALESCE(MAX(seq),0)+1` for that epic, so an
   accepted insert is exactly one whose seq is the epic's next
   `spec:§5`. The producers:
   (i) The story lifecycle verbs, of which the schema says "the ledger
   seeds itself": `start` → IN-PROGRESS, `block` →
   BLOCKED-ON-OWNER, `dissolve` → DISSOLVED, `done` → DONE with commits —
   §6.2 puts it as the four state-writing verbs "each append their worklog
   episode row"; `epic dissolve`'s cascade appends a DISSOLVED row per
   auto-dissolved story `spec:§5.7`, `spec:§6.2`. (ii) `worklog add SLUG
   --story V-N --state ST …` on a CLOSED epic. (iii) `worklog add …
   --corrects N` on any story, terminal ones included — but **not** on a
   `V-` row, which is a post-close validation row and has nothing to
   correct, so the two flags are never combined `spec:§6.2` (rev 3.69,
   amendment `worklog-add-prose-matches-the-verb`). Manual appends are
   **only** those two cases `spec:§6.2`. (iv) `import`, which must append
   rows in ascending per-epic order precisely because the contiguity
   trigger fires on INSERT — an order it **produces, not inherits**:
   within each epic the importer sorts the resolved episodes by their
   **resolved date** (git-derived, else the explicit date field, else
   import time) before assigning `seq`, and corpus order survives only as
   the tiebreak between rows resolving to the same date. Revision 1 read
   the "ascending per-epic order" sentence as a property of the output
   alone, which is true of the seq column and hides that corpus order is
   discarded as the primary key `spec:§6.2` (rev 3.60, amendment
   `import-worklog-ordering-is-an-operation`), `spec:§10`, `spec:§5`. Beyond the four, the two
   whole-database producers reach `worklog` without walking any of them:
   `load` inserts the dump's rows, and the §8.6 migration rebuild re-emits
   them — under the same contiguity gate, which is why invariant (b) binds
   a transform. Both are bounded by this reference §10 `spec:§8.5`,
   `spec:§8.6`.
6. **Deletion** — impossible, by trigger (invariant a).
7. **Lifetime** — permanent. Correction volume is unbounded by design; no
   rule treats N corrections of one row as anomalous, and "the dump diff
   is where a correction flood is visible" `spec:§5.7`.

#### 5.4.1 Writes against an existing row

E-WORKLOG has no state machine: a row is written once and never changes.
What a table can still say completely is what the schema does to every
attempt to alter one.

| Attempted write on an existing row | What happens | Provenance |
|---|---|---|
| any UPDATE, from a verb or a raw connection | `X:check` — the trigger `worklog_no_update` aborts with `worklog is append-only`; SQLITE_CONSTRAINT-family ⇒ exit 1 | spec:§5 |
| any DELETE, from a verb or a raw connection | `X:check` — the trigger `worklog_no_delete` aborts with the same message, exit 1 | spec:§5 |

Two things this table deliberately does not model, because neither is a
state of an existing row. **`worklog add` never targets one**: a
correction *names* a row via `--corrects` and creates a **new** row whose
`state` must equal the named row's `spec:§5.7`. And the row a
`--corrects` names is a **role**, not a state: naming a row that is
itself a correction is `X:verb` — the target must be an ORIGINAL
(non-correction) row, re-checked by R4 as the no-chains backstop
`spec:§5.7`, `spec:§7`.

The verb carries **three** refusals, not two, and every one of them is a
verb-body refusal at **exit 1** whatever JSON `code` token it names
`spec:§6.2` (rev 3.69, amendment `worklog-add-prose-matches-the-verb`;
revision 5 and its predecessors named two). Two of them are normative
about **what they name**, not about wording: the `usage` refusal of a
non-`V` `--story` without
`--corrects` — an ordinary `X:verb` cell at **exit 1**, §6.2's word
`usage` naming the caller's mistake and the JSON `code`, never the exit
class, which §6.1 scopes to the dispatcher's malformed invocations
`spec:§6.1` (rev 3.45, amendment `usage-names-a-code-not-an-exit-class`;
revision 1 rendered this refusal exit 2) — and the `not-closed` refusal of
a `V-N` row on a non-CLOSED epic, exit 1, each naming the routes that
apply in the epic's current state — the
transition verb where a non-terminal story exists; a new story (a scope
change and the owner's call) or a standalone `create` where none does
`spec:§6.2`. The **third** names no routes: `--corrects` **on a V-row** is
a `usage` refusal at exit 1, a V-row being a post-close validation row
with nothing to correct — the combination this document's own §5.4
producer list had implied was legal `spec:§6.2`. There is **no `--date` flag**: rows are dated at append time
by the binary, and the true historical date of a corrected fact belongs in
the row's `note` as content `spec:§6.2`.

> **Not to be confused.** `worklog.state` is not a status. It is a value
> fixed at INSERT on an immutable row; the row never transitions. The four
> values overlap the story vocabulary by name (IN-PROGRESS, DONE,
> DISSOLVED) and diverge at BLOCKED-ON-OWNER, which has no story-status
> twin — the story is `BLOCKED` `spec:§5.7`, `spec:§11.2`. There is no
> worklog state for the PLANNED→READY or the unblock transition at all,
> which is why those verbs append nothing `spec:§6.2`.

> **Not to be confused.** `date` carries **two regimes in one column**:
> for imported rows it means "when the increment finished (best primary
> approximation)"; for live rows, "when recorded". One column, two
> regimes, read uniformly downstream — stated by the spec as a scope, not
> as a defect `spec:§6.2`.

#### 5.4.2 Observation

`show epic:SLUG/SID` (stories show episodes) `spec:§6.2` — each episode
line carrying its `gate` and `review` values, each **when non-empty**, as
` gate: <value>` and ` review: <value>` appended after the note in that
order, and in `--json` as the `gate` and `review` keys of the episode
object, absent when empty; `epic show`'s `worklog:` lines carry the same
two additions, the two verbs reading the same rows (rev 3.152, amendment
`show-prints-the-gate-and-the-block`) `spec:§6.2`; the dump, where
a `story done` is a four-line diff (header, story, worklog, events) `spec:§8.2`.
`log` is the **events** trail, not the worklog `spec:§6.2`. R4, R5 and R6
are the integrity readers `spec:§7`.

### 5.5 E-TASK — Task

1. **Identity** — `id INTEGER PRIMARY KEY AUTOINCREMENT`. AUTOINCREMENT
   is a **correctness requirement**, not a convenience: without it SQLite
   reuses a deleted max id, and never-reuse is required `spec:§4`,
   `spec:§5.5`. The reference form is `#NN`; the CLI also accepts the bare
   integer because an unquoted `#` starts a shell comment, and JSON output
   always renders `"#14"` `spec:§4`.
2. **Purpose** — the atomic tracked unit; the backlog, with a **single
   status home** `spec:§2`.
3. **Attributes & constraints** — `title` (non-empty, CHECK); `status` ∈
   {OPEN, IN-REVIEW, NEEDS-TRIAGE, DONE, WONT-DO, DUPLICATE, LABEL},
   default NEEDS-TRIAGE; `status_note`; `parked` (non-empty = deferred
   with this reason); `dup_of` (nullable FK to `tasks(id)`); `epic`
   (nullable FK to `epics(slug)`); `story` (nullable — "the story this
   task belongs to, inside `epic`; NULL = unattributed", held by the
   composite FK `(epic, story) → stories(epic, id)`; schema version 3,
   rev 3.149, amendment `tasks-carry-their-story`); `created_at`;
   `updated_at` — since
   amendment
   `the-timestamp-form-is-judged-in-every-column-that-holds-it` both carry a
   **form guard**: each holds §5's one stored timestamp form,
   `2006-01-02T15:04:05Z`, judged by §7's R17 at both partitions. There is no
   range guard here and the asymmetry with E-EPIC's `created_at` is the
   model's, not an omission: no corpus field reaches either column, the
   importer binding a date it resolved and already bounded. Five
   cross-field CHECKs: `(status='DUPLICATE') = (dup_of IS NOT NULL)`;
   `status NOT IN ('DONE','WONT-DO') OR status_note <> ''`;
   `dup_of IS NULL OR dup_of <> id`;
   `parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')` `spec:§5.5` — whose
   write door, `park`, now composes the refusal itself, the CHECK staying
   the backstop that binds every other writer (amendment
   `three-doors-compose-the-refusal-the-driver-used-to-print`, task #28)
   — and, the fifth, `story IS NULL OR epic IS NOT NULL`: a story id
   without its epic names no row, so the pair travels together
   `spec:§5.5`.
   `dup_of`, `epic` and `story` are three of the only four columns in the
   schema permitted to store NULL, where absence is the meaning — no
   duplicate, no epic, no story `spec:§5` (rev 3.163, amendment
   `four-columns-store-null`).
   **Publication note (§14):** `title`, `status_note` and `parked` are
   task text, and §14 names task titles, notes and PO decisions among what
   `dump.sql`/`STATE.md` publish when the repository is public — permanent
   thereafter, because the store is append-only and git history keeps
   every earlier value `spec:§14`.
4. **Invariants** — (a) DUPLICATE ⇔ `dup_of` present (CHECK), and
   `dup_of` must not point at a task that is itself DUPLICATE — no chains
   or cycles, refused by `set-status` and re-checked by R7 `spec:§5.5`,
   `spec:§7`; (b) a `duplicates` link exists one-to-one with `dup_of` —
   written **only** by `set-status --dup-of`, removed **only** by
   `reopen`, and re-checked by R7 `spec:§5.6`, `spec:§7`; (c) leaving
   IN-REVIEW requires a non-empty verdict note, trigger-backed
   (`tasks_inreview_exit_note`, message `leaving IN-REVIEW requires the
   owner verdict in --note`) — an honest gap is recorded with it: the
   trigger checks non-emptiness only, so a raw UPDATE leaving a stale
   prior verdict passes `spec:§5`. **The gap is now half-closed**: the
   trigger still tests bare emptiness, so a whitespace-only verdict —
   three spaces, which satisfy every non-empty CHECK and record nothing
   — remains reachable OFF the verb path, but `set-status` refuses a
   given-but-blank `--note` `usage` at exit 1 before the transaction
   opens, so the sanctioned door no longer writes one. The trigger's
   `TRIM` edit is schema text §8.5 requires to byte-equal the
   compiled-in canonical DDL, and is parked against the first §8.6
   schema-version bump rather than activating the migration machinery
   for it (rev 3.93, amendment `a-given-flag-carries-text`); (d) **any
   status transition clears
   `parked` automatically**, events-logged, so "a parked task never trips
   the parked-CHECK on close-out, and parking never outlives
   triage/completion" `spec:§5.5`; (e) every terminal task
   (DONE/WONT-DO/DUPLICATE) must have a matching events row or an
   `import` events row — R12, red `spec:§7`. Rev 3.63 defined "matching" as
   a row whose **detail records the transition into the current terminal
   status**, a bare row under the entity's event name not being enough
   (amendment `r12-names-what-a-matching-event-is`) — and **rev 3.69
   scopes that definition to epics**, so it is no longer this card's
   reading. The
   existence test **here** is the rule's own contract as of rev 3.69, not
   a lag: the detail correlation is **scoped to epics** and the task half
   is the existence test — a terminal task with no `set-status` and no
   `import` events row at all is red — because the literal reading is
   unimplementable, a task's transition event being `set-status`, whose
   detail §5.9 fixes as the `--note` text verbatim `spec:§5.9`, so no
   task events row carries the status it moved into and a literal
   correlation would redden every verb-closed task closed without a note,
   with no rewrite able to retrofit an append-only history. The **residue
   is accepted and stated in the rule**: a forged terminal task whose only
   trail is a bare `set-status` row passes `spec:§7 R12` (amendment
   `r12-scopes-detail-correlation-to-epics`, owner ruling on **#146**;
   revision 5 carried the question as open). On the import side the obligation is now stated wider than
   "per terminal entity": **one `import` events row per imported task,
   whatever its status**, since §5's preamble obliges every imported row
   to be events-marked and a backdated non-terminal task would otherwise
   be indistinguishable from a genuine old one `spec:§10` (rev 3.53,
   amendment `import-events-obligations-match-the-writer`).
5. **Creation** — `create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE
   (default NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--story SID] [--label]
   [--home CLASS[@SCOPE]:RELPATH] [--depends <id>]... [--relates <id>]...`,
   each relation flag run as `rel add` inside the same write, printing
   `#NN`. The default is normative and stated in the signature: bare
   `create` lands **NEEDS-TRIAGE** deliberately — "an untriaged item's
   status is unknown and unknown is data" `spec:§6.2`. `--label` creates
   the LABEL marker row. Where `--note`'s text lands is `SS-52`: the
   signature carries the flag and no section says which column receives
   it, `status_note` being the only candidate the table declares.
   **`--story SID` attributes the task to a story of its epic** (rev
   3.149, amendment `tasks-carry-their-story`): `SID` is epic-scoped, so
   `--story` without an epic on the same command is a `usage` refusal at
   exit 1, checked before the insert, and the pair is stored as `(epic,
   story)` against `stories(epic, id)` `spec:§6.2`. **`--home` seats the
   new task's `home` link in the same transaction** (rev 3.154, amendment
   `r13-watches-the-standalone-task`): the flag "is exactly `link <new id>
   <ref> --role home` run inside `create`'s own write" — the same door,
   the same existence check, the same refusals in the same order — so an
   unregistered class, a dangling non-ephemeral path or a glyph the
   projection escapes refuses the **whole** `create` and no task row
   lands; the transaction writes both events, the `create` row and the
   `link` row. It exists for the class R13 still watches, a task with no
   epic `spec:§6.2`, `spec:§7`.
   **Terminal statuses at creation exist only via `import`** `spec:§6.2`,
   and the two whole-database producers — `load` and the §8.6 migration
   rebuild — reach `tasks` without walking the verb at all, bounded by
   this reference §10 `spec:§8.5`, `spec:§8.6`.
6. **Deletion** — impossible; `tasks` is an entity table with a BEFORE
   DELETE refusal trigger `spec:§5`. WONT-DO (with a note naming the
   reopen trigger) is the disposal route `spec:§5.5`.
7. **Lifetime** — permanent. A LABEL row is permanent and, per the matrix
   below, can never leave LABEL either — "reserved marker id; no
   lifecycle" `spec:§5.5`.

#### 5.5.1 State transitions

The trigger matrix `tasks_transition` `spec:§5`, restated as a table. All
`set-status` cells additionally carry the rule that any transition **out
of** IN-REVIEW requires `--note` carrying the owner's verdict `spec:§6.2`
— and the layer that enforces it is the **trigger**
`tasks_inreview_exit_note` (invariant (c) above), not a verb precheck:
revision 1 called it "the verb-level rule" in this preamble while its own
invariant named the trigger — and §5's enforcement map assigns this
invariant to the trigger by name, listing no verb-side layer for it
`spec:§5`. The consequence is the one
invariant (c) already records — the trigger tests non-emptiness only, so a
raw UPDATE carrying a stale prior verdict passes. **As of the amendment
`a-given-flag-carries-text` there IS a verb-side layer, and the two
compose rather than replace**: it is strictly NARROWER than the trigger —
it screens a `--note` that was GIVEN and carries only whitespace, refusing
`usage` at exit 1 before the transaction opens, while the trigger screens
an ABSENT one — so an omitted `--note` on the IN-REVIEW exit is still the
trigger's refusal and never reaches the verb screen at all, and the "no
verb-side layer" sentence above is corrected for the given-but-blank value
alone (rev 3.93). `LABEL` is a column because it is in the status
vocabulary the column's CHECK declares `spec:§5` and `set-status <id>
<STATUS>` takes an unenumerated `<STATUS>` positional `spec:§6.2` — so
the pair is addressable, and the matrix decides it.

| From \ Event | `set-status … OPEN` | `… IN-REVIEW` | `… NEEDS-TRIAGE` | `… DONE --note` | `… WONT-DO --note` | `… DUPLICATE --dup-of` | `… LABEL` | `reopen --why` | Provenance |
|---|---|---|---|---|---|---|---|---|---|
| OPEN | `self`; `SS-2` | `→ IN-REVIEW` | `→ NEEDS-TRIAGE` | `→ DONE`; note required by CHECK, exit 1. §6.3 **illustrates** the refusal (`DONE requires --note (what closed it)`) and does not contract its wording (this reference §2); the raw CHECK text the binary once emitted here was filed as task **#96** and has since landed as `requireClosingNote`: the verb composes `#NN → DONE needs a closing note: re-run with --note saying why it closed`, code `constraint`, exit 1, and the CHECK stays the backstop. This sentence was stale independently of the amendment that corrected it (`three-doors-compose-the-refusal-the-driver-used-to-print`) | `→ WONT-DO`; note required by CHECK; the same illustration, and the same composed refusal — `requireClosingNote` screens both closing statuses, #96 having landed | `→ DUPLICATE`; `--dup-of` **required, and the verb refuses first**: a missing `--dup-of` is `X:verb` with a `usage` code and a composed message, exit 1, and the CHECK `(status='DUPLICATE') = (dup_of IS NOT NULL)` stands behind it as the backstop that binds any process. Revision 1 attributed the refusal to the CHECK; no spec sentence assigns the layer, which is `SS-57`'s family `audit:first-pass §2.3 (C-4)`. Also writes the `duplicates` link; target must not be DUPLICATE (`X:verb`, re-checked by R7) and must not be the task itself (CHECK) | `X:verb` — `screenLabelEdge` refuses with the message it composes: `#NN is <OLD> and cannot become <NEW>: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`, code `constraint`, exit 1. `tasks_transition` names LABEL in no clause and stays the backstop that binds every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, task #28). Revision 32 recorded this cell as `X:matrix`; the trigger still says so to any other writer, but no `set-status` caller reaches it | not a terminal state, so `reopen`'s stated domain does not cover it; the matrix permits OPEN→OPEN, so nothing in the schema refuses: `SS-3` | spec:§5, §5.5, §6.2, §6.3 |
| IN-REVIEW | `→ OPEN`, `--note` required (trigger `tasks_inreview_exit_note`) | `self`; note that the exit-note trigger does **not** fire here — its target list is OPEN/NEEDS-TRIAGE/DONE/WONT-DO/DUPLICATE, so the self-edge sits outside `tasks_inreview_exit_note`'s WHEN clause entirely and is a **note rewrite the schema does not guard** (revision 8, task #115): `set-status <id> IN-REVIEW` with no `--note` blanks `status_note` while the task stays IN-REVIEW, which is why this cell is one of the four unguarded targets that regression names. The words survive on the trail — the verdict's own `set-status` row, or, for a note entered at creation, the `create` row that now carries it (amendment `create-notes-reach-the-trail`, §5.9) `audit:second-pass §2.1`; `SS-2` | `→ NEEDS-TRIAGE`, `--note` required | `→ DONE`, `--note` required; the one note serves both duties (verdict + closure reason) and is written as both | `→ WONT-DO`, `--note` required, same double duty | `→ DUPLICATE`, `--note` and `--dup-of` required | `X:verb` — `screenLabelEdge` refuses with the message it composes: `#NN is <OLD> and cannot become <NEW>: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`, code `constraint`, exit 1. `tasks_transition` names LABEL in no clause and stays the backstop that binds every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, task #28). The refusal is still the *transition* one and not the note one, and the claim is no longer about SQLite's undocumented firing order: `screenLabelEdge` runs BEFORE `screenTransitionNote`, so the pair is fixed by the order of two Go calls. LABEL stays excluded from `tasks_inreview_exit_note`'s NEW-status list, deliberately | `SS-3` | spec:§5, §6.2 |
| NEEDS-TRIAGE | `→ OPEN` | `→ IN-REVIEW` | `self`; `SS-2` | `→ DONE`, note required | `→ WONT-DO`, note required | `→ DUPLICATE`, `--dup-of` required | `X:verb`, as the OPEN row's `… LABEL` cell | `SS-3` | spec:§5, §6.2 |
| DONE | `X:verb` — `set-status` refuses terminal→OPEN, that being `reopen`'s job, exit 1. §6.3 **illustrates** the refusal with ``DONE -> OPEN goes through `reopen --why` (reopens are always explained)`` and does not contract its wording (this reference §2); the illustration is also scoped to **this** edge — it names DONE, so the two rows below inherit the refusal and not the string. The **schema permits this edge**, deliberately: §5's own comment says INSERT and UPDATE paths are "deliberately open for import" with R12 as the compensating control, and §6.2 names `reopen` as the edge's owner. Recorded once as `T-10` and **withdrawn — misfiled** on that reading | `X:matrix` | `X:matrix` | `self`; `SS-2` | `X:matrix` | `X:matrix` | `X:verb` — `screenLabelEdge` refuses with the composed message `#NN is <OLD> and cannot become LABEL: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`, code `constraint`, exit 1; the matrix stays the backstop (task #28) | `→ OPEN`; logs a `reopen` event. **No `dup_of` to clear**: this card's CHECK `(status='DUPLICATE') = (dup_of IS NOT NULL)` makes a DONE task's `dup_of` NULL by construction and its `duplicates` link absent, so the clearing clause belongs to the DUPLICATE row alone. `X:terminal` when the task is homed to a terminal epic, the refusal naming `edit <id> --detach` as the repair | spec:§5, §5.5, §5.6, §6.2, §6.3, §6.4 |
| WONT-DO | `X:verb` — the same verb-level refusal as DONE's, and **only that much is inherited**: §6.3's example string names the DONE→OPEN edge, so no message shape is stated for WONT-DO→OPEN and none is claimed here (revision 1's "as for DONE" carried the string with the rule) `audit:second-pass §6` | `X:matrix` | `X:matrix` | `X:matrix` | `self`; `SS-2` | `X:matrix` | `X:verb` — `screenLabelEdge` refuses with the composed message `#NN is <OLD> and cannot become LABEL: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`, code `constraint`, exit 1; the matrix stays the backstop (task #28) | `→ OPEN`, as for DONE — including the `X:terminal` clause and the same absence of any `dup_of` to clear | spec:§5, §5.5, §5.6, §6.2, §6.3, §6.4 |
| DUPLICATE | `X:verb` — the same verb-level refusal as DONE's, with the same scope limit on §6.3's string as the WONT-DO row records | `X:matrix` | `X:matrix` | `X:matrix` | `X:matrix` | `self`; `SS-2` | `X:verb` — `screenLabelEdge` refuses with the composed message `#NN is <OLD> and cannot become LABEL: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`, code `constraint`, exit 1; the matrix stays the backstop (task #28) | `→ OPEN`; clears `dup_of` **and** the duplicates link — the only remover of that link, and what keeps R7's one-to-one rule true across a reopen; the one row where the clearing has anything to clear. `X:terminal` when the task is homed to a terminal epic, §6.4 listing "`reopen` of a task homed there" among the terminal-epic refusals and naming `edit <id> --detach` as the repair, exactly as for DONE. Where `--why`'s text lands, and whether the terminal `status_note` the CHECK required survives the move to OPEN where it no longer does, are `SS-52` | spec:§5, §5.5, §5.6, §6.2, §6.3, §6.4 |
| LABEL | `X:verb` — `screenLabelEdge` refuses with the message it composes: `#NN is <OLD> and cannot become <NEW>: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`, code `constraint`, exit 1. `tasks_transition` names LABEL in no clause and stays the backstop that binds every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, task #28) | `X:verb`, as the OPEN cell | `X:verb`, as the OPEN cell | `X:verb`, as the OPEN cell | `X:verb`, as the OPEN cell | `X:verb`, as the OPEN cell | `self` — LABEL is **named** in no clause, but the matrix's first clause, `OLD.status = NEW.status`, names no status at all and so admits this pair implicitly; verb behaviour `SS-2` | `X:matrix` — LABEL appears in no clause as a `NEW.status`; LABEL is not terminal either, so `reopen`'s stated domain does not cover it and what the verb does before the matrix is `SS-3`, as in the three non-terminal rows above. The second pass answers the reachability half: this cell's refusal never fires, because `reopen` reaches no matrix abort on any path — the terminal-epic guard runs **before** the terminal-status check, so a task homed to a terminal epic refuses `terminal` and every other non-terminal task, LABEL included, refuses `not-terminal`, both at the verb, while the edges a successful `reopen` does write are matrix-permitted (`audit:second-pass §3`; `SS-57`) | spec:§5, §5.5 |

LABEL is **named in no clause of the matrix**, in either direction: it can
be neither entered nor left by any UPDATE. The one pair the trigger accepts
is the status-agnostic self-edge `OLD.status = NEW.status`, which mentions
no status and therefore covers LABEL→LABEL without naming it. LABEL is
reachable exactly once, at creation, via `create --label` (or `import`)
`spec:§5`, `spec:§5.5`, `spec:§6.2`. The statement stands unchanged; what
moved is who says it to a caller. Since the amendment
`three-doors-compose-the-refusal-the-driver-used-to-print` (task #28) the
refusal at every one of those twelve edges is the **verb's own** —
`screenLabelEdge`, a composed message naming the task and both statuses,
code `constraint`, exit 1 — and `tasks_transition` stays the backstop that
binds every other writer. The self-edge is deliberately outside the screen,
so the pair the matrix admits without naming is still admitted.

#### 5.5.2 Status-preserving events

Each column below covers the operations named in its header, and every
cell states what holds for **all** of them; where the specification gives
one of the paired operations no status guard at all, the cell says so
rather than inheriting its sibling's description. The `parked`/`updated_at`
notes printed beneath the table are declared here per this reference §2:
coverage derivation reads them. The `edit` field column
covers §6.2's single `edit` row, whose four field flags — `--title`,
`--goal`, `--note`, `--dod`; six until `--consumes` and `--produces` left
the row with the story columns at rev 3.153 — carry **one**
description between them: "Corrections/re-homing; old→new logged. Never
statuses" `spec:§6.2`. The description therefore holds identically for
each flag; which flags name a column a *task* declares is enumerated per
entity type since the amendment
`each-edit-branch-refuses-the-flags-it-does-not-read` — a task reference
takes `--title`, `--note`, `--epic`, `--story` and `--detach`, and a flag
of another kind's domain is refused `usage` at exit 1 before any write,
the message naming the whole foreign set in the form §6.2 still prints,
`--goal/--dod/--consumes/--produces do not apply to a task`
`spec:§6.2`. The two re-homing columns carry what schema version 3 added
to them: `--detach` **clears the story with the epic**, and `--epic`
alone over a stored story of another epic is refused (rev 3.149 and
3.160, amendments `tasks-carry-their-story` and
`moving-the-epic-never-carries-the-story`). The field column's header
keeps its label, `(all six)`, although the flags it covers are now the
four above: the label is the column's address (this reference §14), and
the test design cites it verbatim.

| State | `park --why` | `unpark` | `edit` field flags (all six) | `edit --epic SLUG` | `edit --detach` | `rel add` (as target of depends/supersedes) | `rel rm` (removing such an edge) | `link` | `unlink` | Provenance |
|---|---|---|---|---|---|---|---|---|---|---|
| OPEN | sets `parked` = reason; the task leaves `ready` **and** `prime`'s triage queue but keeps its status | clears `parked` | fields rewritten, old and new values logged; `edit` never touches statuses | re-homes; `X:terminal` if the target epic is terminal. On a task whose stored `story` belongs to another epic, `--epic SLUG` **without `--story`** is `X:verb` — `usage`, exit 1, the row unchanged, naming `--epic SLUG --story SID` (re-home the pair) and `--detach` (clear both): the stored id is scoped to its old epic and is never kept, guessed or cleared silently. `--story SID` re-homes the task inside its epic, and is `usage` at exit 1 when the row has no epic and none is supplied in the same command | clears `epic` **and the `story` with it**; allowed even when the epic is terminal; `--story` beside `--detach` is `X:verb`, `usage`, exit 1 — `--detach` leaves no epic to scope the story by — and clearing the story alone has no flag in v0 | allowed; `rel add` refuses cycles in `depends`/`supersedes` and targets in LABEL or DUPLICATE | that `rel rm` carries no status guard at any status, and what it does when the named edge does not exist, are both `SS-38` | allowed; the file must exist unless the class is ephemeral, else `X:verb` per §6.3 (`file not found: …`, exit 1) | that `unlink` carries no status guard at any status, and what it does when the named link does not exist, are both `SS-38` | spec:§5.5, §5.6, §6.2, §6.3, §6.4 |
| IN-REVIEW | `X:verb` — `park` reads the row before it writes and refuses with the composed message `#NN is IN-REVIEW and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, code `constraint`, exit 1 (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, task #28). The CHECK `parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')` stays the backstop that binds every other writer | the CHECK forbids parking here, so the effect already holds; `SS-35` | as above | as above | as above | allowed (an IN-REVIEW target is in neither refused status) | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §5.6, §6.2, §6.3, §6.4 |
| NEEDS-TRIAGE | sets `parked`; the task leaves the triage queue while keeping NEEDS-TRIAGE | clears `parked` | as above | as above | as above | allowed | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §5.6, §6.2, §6.3, §6.4 |
| DONE | `X:verb` — `park` reads the row before it writes and refuses with the composed message `#NN is DONE and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, code `constraint`, exit 1 (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, task #28). The CHECK `parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')` stays the backstop that binds every other writer | the CHECK forbids parking here, so the effect already holds; `SS-35` | as above | as above | as above | **allowed** — `rel add` refuses depends/supersedes targets in DUPLICATE or LABEL only, so DONE is an accepted target | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §5.6, §6.2, §6.3, §6.4 |
| WONT-DO | `X:verb` — `park` reads the row before it writes and refuses with the composed message `#NN is WONT-DO and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, code `constraint`, exit 1 (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, task #28). The CHECK `parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')` stays the backstop that binds every other writer | `SS-35`, as above | as above | as above | as above | allowed — accepted target, as DONE | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §5.6, §6.2, §6.3, §6.4 |
| DUPLICATE | `X:verb` — `park` reads the row before it writes and refuses with the composed message `#NN is DUPLICATE and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, code `constraint`, exit 1 (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, task #28). The CHECK `parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')` stays the backstop that binds every other writer | `SS-35`, as above | as above | as above | as above | `X:verb` — a DUPLICATE target is refused because it "masks its canonical" | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §5.6, §6.2, §6.3, §6.4 |
| LABEL | `X:verb` — `park` reads the row before it writes and refuses with the composed message `#NN is LABEL and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, code `constraint`, exit 1 (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, task #28). The CHECK `parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')` stays the backstop that binds every other writer | `SS-35`, as above | as above | as above | as above | `X:verb` — a LABEL target is refused because "a LABEL can never become terminal" | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §5.6, §6.2, §6.3, §6.4 |

The `rel add` column is scoped to the **target** endpoint on purpose, and
the scope is a finding rather than a formatting choice: §5.6 states the
refusals for `depends`/`supersedes` **targets** only, so nothing in the
specification guards the **source** endpoint by status. A LABEL row may
therefore be the source of a `depends` edge — which is what makes the
permanent-suppression consequence below reachable — and whether the
source side carries any status guard at all belongs to the same absence
`SS-38` records for the two removers: `SS-38` `spec:§5.6`.

Whether `parked` survives an `edit` or a re-homing is `SS-8` — only
*status transitions* are stated to clear it. Which operations bump
`updated_at` is `SS-9`.

> **Not to be confused.** `parked` is **not a status**. It is an
> orthogonal deferral flag legal only on OPEN and NEEDS-TRIAGE, it keeps
> the task's status, it removes the task from the ready frontier and the
> triage queue, and any status transition clears it automatically
> `spec:§5.5`, `spec:§6.2`. A parked OPEN task is "deferred-but-open"
> `spec:§5.5`.

> **Not to be confused.** IN-REVIEW is "a lifecycle state, not a kind"
> `spec:§2`. There is no `question` task kind; a question to the owner is
> a task **in** IN-REVIEW, which is also where tasks that merely await a
> verdict sit `spec:§5.5`, `spec:§15 D8`.

> **Not to be confused.** The events trail, not `status_note`, is the
> ratification record. `tasks.status_note` is a single overwritten column
> and holds only the latest note; events are append-only, so "a task
> cycling IN-REVIEW twice keeps verdict A here when the column moves on to
> B" `spec:§5.9`, `spec:§6.2`.

#### 5.5.3 Observation

`list [--status S] [--epic SLUG] [--parked] [--labels]`; `ready [--epic
SLUG]` = the `v_ready` view (OPEN, unparked, every `depends` target in
DONE/WONT-DO/DUPLICATE, id ASC); `show <ref>`, which also lists a task's,
an epic's or a story's linked artifacts as `class[@scope]:relpath (role)`,
archived marked `(role, archived)`, the link's `note` appended after the
parenthesis as ` — NOTE` when non-empty, ordered class → scope → relpath
(the epic arm landed with task #110, the note at rev 3.151, the story arm
at rev 3.153), and which prints a task's attribution as `story:SID` in
the headline slot `epic:SLUG` and `parked:REASON` occupy, with a `story`
key in `--json` — an unattributed task printing no token and carrying no
key (rev 3.149), and which prints a task's relations, its own edges and
then the inbound ones, as `relations:` lines and a `relations` array
(rev 3.218); `log <ref> [--limit
N]` `spec:§5`, `spec:§6.2`. LABEL rows are **hidden from `list` and
`ready`** — that clause and no more; `v_backlog` excludes them by its own
`WHERE status <> 'LABEL'` `spec:§5`, `spec:§5.5`. One of `list`'s four
flags is now stated: `--labels` **is** the door back to the hidden rows,
and asking for them without it — `--status LABEL` alone — is a `usage`
refusal at exit 1 rather than an empty listing, the two clauses `list`
builds being unsatisfiable together `spec:§6.2` (rev 3.90, amendment
`a-status-filter-reaches-the-rows-it-names`, task #31). What `--parked`
and `--status` otherwise select is still stated nowhere — §6.2's row
notes the refusals and no membership semantics beyond them — so that
half of the flags stays `SS-58`.
`list`'s own ordering is stated nowhere either (`SS-48`), and whether its
default includes terminal tasks is `SS-21`. `prime` exposes `ready[]`,
`triage[]` (the NEEDS-TRIAGE queue; §6.2's `park` row says parked tasks
leave it, and since task #97 both the list and `totals.triage` exclude
them — `in_review[]` is not filtered, that sentence naming two lists),
`in_review[]`, and
`totals{}` carrying the
full count of every list plus `parked`, and `ready_in_inactive_epics`,
the ready tasks whose epic is not ACTIVE (spec rev 3.214, task **#389**;
the `ready` verb's row names such an epic's status) — the capped lists are capped at
`prime_cap` (default 20) in id ASC order, and `totals{}` is the
authoritative count `spec:§6.2`, `spec:§11.1`. This top-level `ready[]` is
the **task** queue and is a different thing from
`epics_active[].stories.ready[]`, a **story** list under one epic that is
never capped: a tracker with an ACTIVE epic holding a READY story and no
OPEN task reports `"ready":[]` at the top level, which is not a statement
that there is nothing to do — the distinction §11.3's pick step relies on
`spec:§11.3`. R13 (advisory) reports **standalone** OPEN
tasks — tasks whose `epic` is NULL — with no **live** `home` link, an
archived home not counting; an epic-scoped task is outside the rule, its
narrative living in its epic's own worklog, stories and artifact links
(rev 3.154, amendment `r13-watches-the-standalone-task`; revisions before
48 recorded the rule over every OPEN task) `spec:§7`.

Note one consequence of the `v_ready` definition worth recording for a
later audit: LABEL is **not** in the terminal set the view accepts
(`DONE`, `WONT-DO`, `DUPLICATE`), so a `depends` edge pointing at a LABEL
row would suppress readiness forever — a state `rel add` refuses to
create. Which producer can still reach it is answerable **only within the
enumerated scope**, and that scope is one reader wide: `--format
md-table`'s five sections are listed exactly — `paths`, `epics`,
`stories`, `tasks`, `worklog` — and none of them writes a `task_links`
row, while `--format json` is described only as carrying "every section
the importer writes", an open set the specification never enumerates
(`SS-18`, the same silence the artifact link tables sit in) — **except
for the two fields rev 3.130 enumerates**: a JSON task row's `links[]`
is a spec-named producer of `depends`/`relates`/`supersedes` rows and
its `artifacts[]` of `artifacts`/`task_artifacts` rows (amendment
`corpus-tasks-carry-links-and-artifacts`), `duplicates` staying
`dup_of`'s own; the set is silent only for any OTHER JSON-side
`task_links` writer, which this reference names none of. Inside that
scope the honest statement is negative rather than positive: the
enumerated producers **cannot reach** such an edge, and the specification
names no other that can, which is not the same as naming raw SQL as a
producer — §1.1 discusses the deliberate raw-SQL writer as an adversary
class, not as a door `spec:§1.1`, `spec:§5`, `spec:§5.6`, `spec:§6.2`,
`spec:§10`. The md-table enumeration is what this reference §10's producer
table records.

### 5.6 E-TLINK — Task link

1. **Identity** — `(from_task, to_task, type)`, the composite primary key
   `spec:§5.6`.
2. **Purpose** — typed relations between tasks: `depends`, `relates`,
   `supersedes`, `duplicates` `spec:§5.6`.
3. **Attributes & constraints** — `type` ∈ the four values (CHECK);
   `note`; CHECK `from_task <> to_task`; both endpoints are FKs to
   `tasks(id)` `spec:§5.6`.
4. **Invariants** — (a) `relates` is **symmetric**: stored once, queried
   in both directions by every verb `spec:§5.6`; (b) `duplicates` is
   written **only** by `set-status --dup-of` and removed **only** by
   `reopen` — `rel` does not offer the type — with **one maintenance
   route inside the writing verb itself**: `set-status DUPLICATE --dup-of`
   on a task already DUPLICATE **replaces** the edge, delete plus insert
   in the same transaction, so exactly one edge per DUPLICATE task ever
   exists and a same-target repeat is a clean self-edge rather than a raw
   PRIMARY KEY abort; no other verb gains deletion rights and `reopen`
   stays the only remover outside re-affirmation `spec:§5.6` (rev 3.69,
   amendment `duplicate-reaffirm-replaces-the-edge`, landed by task
   **#93**); (c) `duplicates`
   ⇔ `dup_of`, one-to-one, re-checked by R7 `spec:§7`; (d) no cycles in
   `depends`/`supersedes`, refused by `rel add` and reported by `rel
   cycles` — **per link type**: each of the two graphs is acyclic on its
   own, a loop mixing the types is a legal state, and `rel cycles` reports
   per-type cycles only `spec:§5.6`, `spec:§6.2` (rev 3.69, amendment
   `cycle-scope-is-stated`; revision 5 read the invariant as a union
   claim, which `SS-64` had filed as the silence).
5. **Creation** — `rel add <id> <depends|relates|supersedes> <id>
   [--note]`; `set-status … DUPLICATE --dup-of` for the fourth type
   `spec:§6.2`; a **JSON** task row's `links[]` (rev 3.130, amendment
   `corpus-tasks-carry-links-and-artifacts`), whose `type` is one of
   `depends`/`relates`/`supersedes` and whose `target` is an absolute
   `#id` present before the batch or a same-batch `tasks[N]` position.
   Whether `import` can create task links was `SS-18`, the same silence
   E-ART's Creation records for artifacts; that silence now covers the
   **md-table** reader only, whose five sections write none, while the
   JSON reader's set is enumerated as `links[]` and nothing else.
   `load` and the §8.6 migration rebuild reach `task_links` as
   whole-database producers, bounded by this reference §10 `spec:§8.5`,
   `spec:§8.6`.
6. **Deletion** — **possible, and deliberately so**: the link tables carry
   no delete trigger, because "link rows are current relations whose audit
   history is the events trail (rel/link/unlink events), and their
   sanctioned deleters — `rel rm`, `unlink`, `reopen` for the duplicates
   link — could not exist otherwise (nor could R7's one-to-one rule
   survive a reopen)" `spec:§5`.
7. **Lifetime** — until removed by `rel rm` or, for `duplicates`, by
   `reopen`.

Not stateful: a link row exists or does not. Three refusals guard
creation, and they do **not** all sit at the same layer. Two are
verb-level — `X:verb`, exit 1, code `SS-1`: a cycle in
`depends`/`supersedes`, and a `depends`/`supersedes` **target** in status
LABEL or DUPLICATE; both are stated as what "`rel add` refuses"
`spec:§5.6`, `spec:§6.2`. The third is schema-level: a self-link is
`X:check`, refused by `CHECK (from_task <> to_task)` on the table itself,
so it binds any process rather than only the verb path `spec:§5`,
`spec:§5.6`. All three are scoped to the edge or to its **target**: §5.6
states no condition on the **source** endpoint's status, so a LABEL or
DUPLICATE row may be the source of an edge whose target it could never
be — an absence rather than a stated permission, filed with the other
link edge cases as `SS-38` `spec:§5.6`.

#### 5.6.1 Observation

`rel tree <id>`, `rel cycles`, `show <ref>`; R7 in `verify` `spec:§6.2`,
`spec:§7`. Neither report states an ordering or a cap, `relates` being the
only stated property of the traversal (queried undirected): `SS-48`.

## 6. The supporting entities

### 6.1 E-ART — Artifact

1. **Identity** — surrogate `id INTEGER PRIMARY KEY AUTOINCREMENT`, with
   the natural key `UNIQUE (class, scope, relpath)`. The reference grammar
   is `CLASS:RELPATH` (default scope) or `CLASS@SCOPE:RELPATH`
   `spec:§4`, `spec:§5.8`.
2. **Purpose** — a file or directory referenced as `class[@scope]:relpath`
   `spec:§2`. References are never paths, which is what makes a directory
   move a one-row update `spec:§1`.
3. **Attributes & constraints** — `class`, `scope` (default `''`),
   `relpath`, `archived` ∈ {0,1} default 0 (CHECK), `note`; composite FK
   `(class, scope) → path_dictionary(class, scope)` `spec:§5.8`. The door
   that writes `artifacts.note` is `link --note`, and **only when that
   same call creates the artifact row** — an artifact already registered
   keeps the note it has, a later link from another work item never
   rewriting the first caller's prose (rev 3.151, amendment
   `link-carries-a-note`; the question was `SS-51`, now withdrawn —
   answered) `spec:§6.2`. Beyond
   §4's rune bounds the three identifier columns carry one character
   constraint: `class`, `scope` and `relpath` refuse `<` and `&` — the two
   glyphs the `STATE.md` sink escapes, and no wider a set, a relpath being
   a filesystem path whose lawful characters a grammar cannot enumerate —
   at `link`, the door that creates the row `spec:§4`, `spec:§6.2` (rev
   3.104, amendment
   `the-link-door-refuses-the-glyphs-the-projection-escapes`). The clause
   sits here and **not** among the invariants below deliberately: an
   invariant in this document is a property `verify` re-checks on stored
   rows, and that amendment adds no detection rule, so `unlink`, `link
   archive` and `link unarchive` keep resolving a row that already carries
   a glyph and `verify` stays green on one.
4. **Invariants** — (a) an artifact cannot exist outside a registered
   (class, scope) — the composite FK, enforced per-connection by the DSN
   pragma and re-checked by `foreign_key_check` in Stage 0 `spec:§5`,
   `spec:§7`; (b) `link` refuses a relpath that does not resolve **inside**
   its class(+scope) registered root — no `..` escapes — because root
   registration is what retention and R3 reason about, and **containment
   resolves the root against the repository root, the one base every
   consumer of `path_dictionary.root` shares** `spec:§6.2`, `spec:§7`
   (rev 3.51, amendment `path-roots-are-bounded-to-the-repository`).
   Revision 1 stated the containment without either half the amendment
   had to add. First, the **bound on the root itself**: §5.2 called it a
   "repo-relative root" while no door enforced it, so an absolute or
   `..`-escaping root was accepted and functional; the three writing
   doors (`paths set`, `paths move`, `import`) now refuse absolute,
   escaping and bare-`.` roots, enforcement landed by task **#128** — and,
   from revision 8, a fourth shape: a root containing a **backslash**
   anywhere (rev 3.72, amendment `path-roots-refuse-backslash`), because
   `\` separates path components on Windows and is a legal name byte on
   unix, and the stored forward-slash form cannot tell the two readings
   apart.
   Second, the **resolution base**: `link` joined the root without a base
   while R2/R3 joined it onto the repository root, so an absolute root
   resolved two different ways and `verify` could report a root that
   exists as missing — the single base above settles it, and landed on
   the same task. A third clause is documentation rather than change: the
   shipped containment check additionally resolves **symlinks for
   non-ephemeral classes only**, recorded as-is under an ADR that
   declares filesystem containment against the repository out of scope,
   so narrowing or removing that layer travels a change proposal
   `spec:§6.2`, `adr:0001`; (c) R3
   requires every **non-archived** artifact of a **non-ephemeral** class to
   resolve on disk `spec:§7`; (d) a **dispatch** invariant the reference
   grammar must keep: `link archive|unarchive` keyword dispatch "is
   unambiguous by construction" because §4's grammar cannot produce the
   bare tokens `archive`/`unarchive` — refs are `#`-prefixed, numeric, or
   class/`epic:`-prefixed — and this is stated as an invariant the grammar
   must preserve, not as an accident of today's token set `spec:§6.2`,
   `spec:§4`.
5. **Creation** — implicitly, by `link <id|epic:SLUG|epic:SLUG/SID>
   <class[@scope]:relpath> --role R [--note]`: no `artifact` verb exists
   in the catalog, so `link` is the only candidate producer, and the
   specification does not say so in as many words (`SS-11`) — though the
   `link` row now presupposes it, `--note` reaching `artifacts.note` "only
   when this same call creates the artifact row". `create --home` is the
   same door reached from `create`'s own write, not a second producer
   `spec:§6.2`. The file must
   exist at link time — exit 1 otherwise, message shape per §6.3 — unless
   the class is ephemeral, in which case links are existence-exempt by
   design and `stale` ignores them `spec:§6.2`. What `link` does when the
   natural key `UNIQUE (class, scope, relpath)` already holds a row is
   `SS-38`. Whether `import` can create artifacts is `SS-18`. `load` and
   the §8.6 migration rebuild reach `artifacts` as whole-database
   producers, bounded by this reference §10 `spec:§8.5`, `spec:§8.6`.
6. **Deletion** — impossible: `artifacts` is an entity table with a BEFORE
   DELETE refusal trigger `spec:§5`. `unlink` removes the *link*, not the
   artifact row.
7. **Lifetime** — permanent once created; archiving is the disposal route.

#### 6.1.1 State transitions

Two declarations, so that neither the rows nor the columns read as
accidents. **Rows**: the card's declared states are `live` and `archived`
(this reference §3), and `live` is split on whether the artifact is a live
`home` of some work item — a property of an **E-ALINK** row's `role`, not
of this one, carried here because §6.2 keys `link archive`'s `--force`
requirement on it. **Columns**: the last column, `file deleted on disk`,
is an event **no verb produces**; it is in the table because R3 and R13
are specified against on-disk reality, and this document's §2 requires a
non-verb column to be declared where it appears.

| From \ Event | `link archive <ref>` | `link archive --force` | `link unarchive <ref>` | `unlink` | `paths move` re-roots the class | file deleted on disk | Provenance |
|---|---|---|---|---|---|---|---|
| live (`archived=0`), not a `home` | `→ archived` | `→ archived` | a repeat whose effect already holds; `SS-35` | link row removed; the artifact row stays live | stays live — the row stores a class-relative `relpath` against a `(class, scope)` whose **root** moved, so what changes is where the relpath resolves, not the row's state. Whether any artifact-side record changes at all is `SS-39` | R3 red while the artifact is live and its class non-ephemeral | spec:§5.8, §6.2, §7 |
| live, is a **live `home`** of a task or epic | `X:verb` — warns and requires `--force`; the row's label is kept as its address, and the guard it names is wider than the label since rev 3.161: it "counts a story's `home` link as it counts a task's or an epic's" | `→ archived` | a repeat whose effect already holds; `SS-35` | link row removed | stays live, as above; `SS-39` | R3 red, as above. **R13 stays silent**: its population is standalone OPEN tasks with no *live* `home` link, and deleting a file removes no link row and flips no `archived` flag, so the home is still live by R13's own definition — the rule cannot see the deletion | spec:§6.2, §7 |
| archived (`archived=1`) | **role-dependent, not a uniform repeat.** The `--force` guard keys on the **links'** liveness, not on the artifact's current state, so `link archive` here is a no-op success **unless the artifact still carries a live `home` link**, in which case it re-refuses `X:verb` `live-home` exactly as the live row does. §6.2's "warns and requires `--force` when the artifact is a live `home`" is satisfiable on that reading, so this is a decided instance of `SS-35` rather than a defect — revision 1's uniform "a repeat whose effect already holds" was the over-commitment `spec:§6.2`; `audit:first-pass §2.3 (D-1)` | a repeat whose effect already holds; `SS-35` | `→ live`; that this direction carries no guard at all — no `--force`, no live-`home` warning, no status condition — is `SS-47` | link row removed | stays archived, as above; `SS-39` | **not checked**: R3 stops checking an archived artifact's existence, which is exactly why R13 counts live homes only | spec:§6.2, §7 |

`paths move CLASS[@SCOPE] NEWROOT [--with-files]` is in the table because
it is the one event that changes what an artifact row *means* without
touching it: it re-roots the class. The **filesystem move is conditioned
on `--with-files`** and on nothing else — with the flag, the move goes via
`git mv` inside a git repository **whose index holds at least one path
under the root** (renaming **and** staging) or a plain rename otherwise,
"no red window either way". The "and on nothing else" is about **whether**
files move and stays true; **which transport** carries them is the two-part
condition the amendment `git-mv-needs-a-tracked-file` states (rev 3.95),
`git mv` reading the index rather than the disk, so a root with nothing
tracked under it — every class before the repository's first `git add`, and
permanently every gitignored root — plain-renames instead of being refused
as an empty source directory. The promise survives on that arm for its own
reason: with nothing tracked there is nothing to stage, and the files reach
the new root in the same transaction that re-roots the row. **Without** it the
dictionary row re-roots and the files stay where they are, which is the
window the flag's clause exists to close: R2 goes red on a root that does
not exist and R3 on every non-archived artifact of a non-ephemeral class
that no longer resolves `spec:§6.2`, `spec:§7`. What the
specification states is the dictionary-row change and the flagged file
move; what it does not state is whether anything on the artifact side is
recorded (`SS-39`). The `git mv` call **and the `git ls-files -- <root>`
precheck beside it** are one of the two classes the accepted decision
record keeps in scope: the roots they pass come from the repository's own
dictionary, and they must reach the subprocess as data rather than as
options — the same `--` boundary at both calls `adr:0001`.

> **Not to be confused.** Archived is not deleted, and an archived home is
> not a home. "History is moved, never deleted" `spec:§1`; R3 stops
> checking an archived artifact, so counting an archived home as a home
> "would let an OPEN task hold a home pointing at a deleted file with no
> signal anywhere" `spec:§7`.

#### 6.1.2 Observation

`show <ref>` in both directions: an artifact lists its
linked tasks, epics and stories (reverse lookup — a story as
`epic:SLUG/SID:role` after the epics, and under a `stories` key in
`--json`, present and `[]` when none like `tasks` and `epics`; rev 3.161),
a task, an epic or a story lists its linked
artifacts (forward lookup, also in `epic show`, text and `--json`), ordered
class → scope → relpath, with archived ones marked `(role, archived)` and
a non-empty link `note` appended as ` — NOTE` (rev 3.151)
`spec:§6.2`. `stale [--since REF] [--quiet]` computes "git-changed files ∩
resolved non-ephemeral artifact links of non-terminal work", output
ordered path ASC and deterministic `spec:§6.2`; `prime.stale[]` carries
it, capped `spec:§11.1`. Which statuses "non-terminal work" selects was
`SS-50`, and the row now names them across the three vocabularies this
document models separately: a task's link counts while the task is not
DONE, WONT-DO or DUPLICATE, an epic's while it is not CLOSED or
DISSOLVED, a story's while it is not DONE or DISSOLVED, and an archived
artifact never (rev 3.161, amendment
`a-story-link-is-read-where-its-siblings-are`) `spec:§6.2`. `stale`'s `--since` default when the verb is invoked bare is
`SS-42`; the one stated caller is the generated pre-commit, whose last
line invokes it as `strk stale --since HEAD`, which states the
hook's choice and not the verb's `spec:§9`. `--quiet`'s semantics for this
verb are stated only for `verify` (`SS-29`).

### 6.2 E-ALINK — Task↔artifact, epic↔artifact and story↔artifact link

1. **Identity** — `(task, artifact)`, `(epic, artifact)` and, for the
   story link schema version 3 adds, `(epic, story, artifact)`
   respectively; one role per key `spec:§5.8`.
2. **Purpose** — attribution: which artifact plays which role for which
   work item.
3. **Attributes & constraints** — `role` from a **closed vocabulary**
   (CHECK): `home`, `origin-research`, `evidence`, `grounding`,
   `decision-package`, `adr`, `workdir`, `output`, `report`, `run`; plus a
   free-prose `note` `spec:§5.8`. All three tables are wholly
   foreign-keyed:
   `task_artifacts.task → tasks(id)` and `.artifact → artifacts(id)`;
   `epic_artifacts.epic → epics(slug)` and `.artifact → artifacts(id)`;
   `story_artifacts (epic, story) → stories(epic, id)` and `.artifact →
   artifacts(id)`
   `spec:§5`. As everywhere, FKs are the per-connection tier — DSN pragma
   on, `foreign_key_check` in Stage 0 `spec:§1.1`, `spec:§7`. The door
   that writes each table's `note` is `link --note` (rev 3.151, amendment
   `link-carries-a-note`; the question was `SS-51`, now withdrawn —
   answered): the flag's text is written to the link row always, as an
   ordinary §6.1 value flag — an empty value is the absent-flag sentinel,
   so `--note ""` writes nothing and clears nothing — after §8.1's
   write-time text rules at the door; omitting it stores `''`, and the
   `link` **event** detail is unchanged, naming the role and the artifact
   and not the note `spec:§6.2`. **Publication note (§14):** the note is
   free prose the dump publishes, and §14's inventory of user-authored
   fields names "artifact-link notes" `spec:§14`.
4. **Invariants** — (a) several `home` roles are legal for one work item;
   (b) a dangling home is unrecordable, the artifact having to exist to be
   linked — a claim qualified by the ephemeral-class exemption, see `T-4`;
   (c) **story-level attribution is a row here** (rev 3.153, amendment
   `stories-link-their-artifacts`; revisions before 48 recorded it as a
   named deferral riding in worklog and note text): a story's inputs and
   outputs are its own `story_artifacts` rows — inputs
   `grounding`/`origin-research`/`evidence`, outputs
   `output`/`report`/`adr` — "from the one closed role vocabulary with no
   story-specific roles" `spec:§5.8`, `spec:§6.2`; (d) pointers to
   non-file targets (a worklog
   row, a prose section) are notes, not links — a documented limitation
   `spec:§5.8`.
5. **Creation** — `link <id|epic:SLUG|epic:SLUG/SID>
   <class[@scope]:relpath> --role R [--note]`
   `spec:§6.2`. A **story** reference is the §4 form `epic:SLUG/SID`,
   already this door's reference grammar; one naming no story takes the
   door's existing `not-found` refusal at exit 1, and every other clause
   of the `link` row — existence, the containment rule, the glyph
   refusal, archival — "applies to the story form verbatim, because they
   are properties of the artifact half of the pair" `spec:§6.2`. A second
   way into the same door is `create --home`, which runs `link <new id>
   <ref> --role home` inside `create`'s own transaction (E-TASK, this
   reference §5.5) `spec:§6.2`. The primary key is `(task, artifact)` /
   `(epic, artifact)` / `(epic, story, artifact)`
   with `role` an ordinary column, so a key can hold exactly one role;
   what `link` does when the pair already exists and the new `--role`
   differs is `SS-38` `spec:§5.8`. Whether `import` can create artifact
   links is `SS-18`, which governs artifacts, artifact links and task
   links alike. `load` and the §8.6 migration rebuild reach all three
   tables as
   whole-database producers, bounded by this reference §10 `spec:§8.5`,
   `spec:§8.6`.
6. **Deletion** — `unlink`; the link tables carry no delete trigger, by
   the same reasoning as E-TLINK, and §5's comment names all four of them
   — `task_links`, `task_artifacts`, `epic_artifacts`, `story_artifacts`
   `spec:§5`. What `unlink` does when the
   named link does not exist is `SS-38`.
7. **Lifetime** — until unlinked; unaffected by the linked work item
   reaching a terminal state, and explicitly still creatable on a terminal
   epic `spec:§6.4`.

Not stateful: a link row exists or does not.

#### 6.2.1 Observation

`show`, `epic show`, `stale` — the three surfaces that print a link row,
each reading all three tables since rev 3.161: `show` in both directions
(E-ART, this reference §6.1.2), `epic show` with each story's links under
that story's line (E-STORY, this reference §5.3.3), `stale` over the
links of non-terminal tasks, epics and stories. A fourth reader prints no
row: `link archive`'s live-home guard, which counts a story's `home` link
as it counts a task's or an epic's `spec:§6.2`.
Among the integrity rules only **R13** reads one, and it reads **task
homes alone**: it counts the live `home` links of a standalone OPEN task —
one whose `epic` is NULL — so neither an epic's nor a story's `home` link
enters the rule (rev 3.154 and 3.161) `spec:§7`, `spec:§6.2`. **R3 is
artifact-scoped**, not link-scoped — "every
non-archived artifact of a non-ephemeral class resolves" reads the
`artifacts` table — so it is a reader of E-ART and appears here only as
the rule whose silence on archived rows R13's live-home wording is aligned
to. `stale` is the other link reader, intersecting resolved links with
git-changed files `spec:§6.2`, `spec:§7`.

### 6.3 E-PATH — Path-dictionary row

1. **Identity** — `(class, scope)`, the composite primary key; scope
   defaults to `''` for single-root classes `spec:§4`, `spec:§5.2`.
2. **Purpose** — map an artifact class (optionally scoped) to a
   repo-relative root, so that "moving a directory is a one-row update"
   and "references were never paths" `spec:§1`, `spec:§12`.
3. **Attributes & constraints** — `root`, **bounded to the repository**:
   a repo-relative path, refused at all three writing doors (`paths set`,
   `paths move`, `import`) when it is absolute, escapes with `..`, is
   the bare `.` that would make the class root the whole repository and
   its own R3 check a duplicate of R2, or **contains a backslash**
   anywhere `spec:§5.2`, `spec:§6.2` (rev 3.51,
   amendment `path-roots-are-bounded-to-the-repository`; enforcement
   landed by task **#128** — before it the binary cleaned the value,
   applied the control-character gate and did no more). The backslash
   shape is the fourth and was added later (rev 3.72, amendment
   `path-roots-refuse-backslash`): `\` is a separator on Windows and a
   legal name byte on unix, and the stored forward-slash form cannot
   distinguish the two readings, so the shape is refused rather than
   given one of them. Every consumer
   resolves it against the **repository root** — R2, R3 and `link`'s
   containment alike, where revision 1 recorded no base at all and the
   two disagreed; `class` and `scope`, **shaped at the two verb doors**:
   `paths set` and `paths move` refuse (exit 1, `usage`) a CLASS[@SCOPE]
   token §4's reference grammar could not name afterwards — an empty
   class, a `:` in either half, an empty-but-present scope, either half
   past its §4 bound, and the reserved class spellings `epic` (scoped or
   not) and any class beginning with `#` `spec:§4`, `spec:§6.2` (rev
   3.102, amendment
   `the-dictionary-refuses-a-class-no-reference-can-address`; the earlier
   shapes landed with task **#118**). Beyond the reserved spellings,
   `class` and `scope` carry one character constraint at the two verb
   doors: either half containing `<` or `&` — §11.1's escaped set exactly
   — is refused (`usage`), and the sink already escapes both (rev 3.120,
   amendment `the-dictionary-door-refuses-the-glyphs-the-projection-escapes`,
   task **#212**). `import`, the third door, applies
   **none** of this gate — the legacy-corpus edge accepted on 2026-08-13
   — so a corpus can still seat a row the verbs would refuse, and the
   no-delete trigger makes it permanent; `ephemeral` ∈ {0,1} default 0
   (CHECK); `note` `spec:§5.2`.
4. **Invariants** — (a) it is the FK target of `artifacts(class, scope)`,
   so a class must be registered before anything can be filed under it
   `spec:§5.8`; (b) R2 requires every path root to exist, resolved
   against the repository root, and reports a root outside the §5.2 bound
   as out-of-bound rather than resolving it `spec:§7 R2`;
   (c) scope roots **should** be disjoint per class — `paths set` warns
   when two scopes of the same class overlap, which is a warning and not a
   refusal; different classes nesting is normal and silent, and the seed
   itself does it (`work/runs` and `work/reports` under `work`)
   `spec:§5.2`.
5. **Creation** — the `init` seed, default scope, every root under the
   instance: `research → .selftracked/docs/research`, `adr →
   .selftracked/docs/decisions`, `workdir → .selftracked/work` (ephemeral),
   `run → .selftracked/work/runs` (ephemeral), `report →
   .selftracked/work/reports` — "a fresh `init` seeds the class roots under
   `.selftracked/`" `spec:§9`. §5.2's seed comment writes the five arrows
   without the prefix `spec:§5.2`; this card follows §9, the later text
   (rev 3.166), and this pass enters the difference in no register — the
   comment's correction is held by task **#396**; `init` creates
   every root so that a fresh repository verifies green. Further
   classes/scopes come from `paths set CLASS[@SCOPE] ROOT [--ephemeral]
   [--note]`. Five recommended opt-in classes are documented rather than
   seeded — `runbook`, `guide`, `rfc`, `src`, `external`, named in the
   class READMEs the adoption skill's layout stage offers, registered via
   `paths set` when a project
   needs them (D14: seed kept minimal, the rest documented) `spec:§9`. §5.2
   names only `src` among them, and only as an example of what an adopter
   adds `spec:§5.2`.
   `import` can also insert path-dictionary rows — the importer registers
   **one row per (class, scope)**, and the import counts line names them
   `spec:§6.2`, `spec:§10`. `paths set` does **not** create the root
   directory the way `init` does — §5.2 states the creation for the seed
   alone, and the door warns on STDERR when the root is absent, exit 0 and
   the row written, R2 reporting it until the directory exists
   `spec:§5.2`, `spec:§6.2` (the answered third question of `SS-16`).
   `load` and the §8.6 migration rebuild reach
   `path_dictionary` as whole-database producers, bounded by this
   reference §10 `spec:§8.5`, `spec:§8.6`.
6. **Deletion** — impossible: `path_dictionary` is an entity table with a
   BEFORE DELETE refusal trigger `spec:§5`.
7. **Lifetime** — permanent.

Not stateful in status terms; the mutable field is `root`. `paths move
CLASS[@SCOPE] NEWROOT [--with-files]` re-roots the class; **the file move
rides on `--with-files`**, which performs it via `git mv` when in a git
repository **and the root holds at least one tracked file** (renaming
**and** staging), else a plain rename — "no red window either way"
`spec:§6.2`. The tracked-file half is a precondition read with `git
ls-files` before the call, never a fallback after a failed one, so a `git
mv` that fails on a genuinely tracked root is still a `git` refusal
(amendment `git-mv-needs-a-tracked-file`, rev 3.95): `git mv` reads the
index, and a root with nothing tracked under it — every class before the
first `git add`, and permanently every gitignored root — is one it refuses
as an empty source directory while the directory holds real files.
Invoked **without** the flag the row
re-roots alone and the files stay put, which is precisely the red window
the flag's clause promises to avoid: R2 goes red on a root that does not
exist, R3 on every non-archived artifact of a non-ephemeral class that no
longer resolves `spec:§7`. Whether `paths
set` against an existing (class, scope) re-roots, refuses, or duplicates
`paths move` without `--with-files`, whether `ephemeral`/`note` are
mutable afterwards, and whether `paths set` creates the root directory as
`init` does, were all `SS-16`, and all three are now answered there: the
re-set is the upsert and rewrites both fields from the flags as given, and
`paths set` does not create the root but warns on STDERR that it is absent
`spec:§6.2`.

> **Not to be confused.** `ephemeral` is a property of the **dictionary
> row**, which is keyed `(class, scope)` — not of the artifact, and not of
> the class as a whole. One scope of a class can be ephemeral while
> another is not: the column sits on `path_dictionary`, whose primary key
> is the pair, and `paths set CLASS[@SCOPE] ROOT [--ephemeral]` sets it
> per registration `spec:§5.2`, `spec:§6.2`. It exempts links in that row
> from the write-time existence check and from `stale`, and it is what a
> future `gc` would sweep — with the stated exclusions for non-ephemeral
> roots nested inside ephemeral ones and for durable link roles
> `spec:§6.2`, `spec:§17`.

#### 6.3.1 Observation

`paths ls` `spec:§6.2`, which states neither an ordering nor a cap over
the dictionary rows: `SS-48`. R2 in `verify` `spec:§7`.

### 6.4 E-META — `meta` row

1. **Identity** — `key TEXT PRIMARY KEY` `spec:§5.1`.
2. **Purpose** — instance facts plus tool configuration. **There is no
   config file**: configuration is `meta` rows edited via `config`
   `spec:§5.1`, `spec:§9`.
3. **Attributes & constraints** — `value TEXT NOT NULL`. Three populations
   from rev 3.132, where revision 1 recorded two.
   *Configuration keys*, a closed list per schema version — `production_globs`,
   `idle_days`, `prime_cap` — edited only via `config set`, events-logged,
   and **value-validated against a domain the specification now names**
   rather than leaving to the word "validated" `spec:§6.2` (rev 3.55,
   amendment `config-validation-names-its-value-domain`): `idle_days` and
   `prime_cap` are positive integers in **canonical decimal** — a sign or
   a leading zero is refused, because the shipped `Atoi` grammar accepted
   `+5` and `007`, stored them verbatim, and left R10's reader unable to
   tell them from `5` and `7`, silently voiding the "no verb could have
   written that" tamper argument for configuration values (the canonical
   check landed by task **#131**, as one predicate shared with the load
   door rather than a second copy); and `production_globs` is a
   parseable glob list in which **emptiness is the sanctioned opt-out**,
   stated as such rather than left as an accident — an empty or
   whitespace-only value disables the post-commit untraced-commit
   warning, this key's single consumer, which is then silent by
   configuration. The same domain is now enforced at the load door
   (field 5 below). **Schema v4 adds a fourth configuration key**,
   `tracker_branch` (rev 3.219, amendment `schema-version-4`, task #494):
   the branch every tracker write is made on, a name git accepts as a
   branch, judged lexically, or the empty string — `init`'s seed, which
   enforces nothing and which, unlike an adoption seed, `config set` can
   write back. While it names a branch, every write verb refuses
   `wrong-branch` at exit 1 on another branch, a detached `HEAD` or a
   `HEAD` git cannot name; `config set tracker_branch` passes on any
   branch `spec:§6.2`. *Adoption-record keys* join them at **schema v2** (rev
   3.132, amendment
   `verify-gains-an-install-partition-and-the-schema-moves-to-2`, task #232):
   `adopt.binary_channel` ∈ {`go_install`, `release_download`,
   `plugin_carried`, `path_incumbent`}, `adopt.gitignore` ∈ {`merged`,
   `declined`}, `adopt.instruction_host` ∈ {`claude_md`, `agents_md`,
   `claude_rule`, `plugin_only`}, `adopt.sql_denial` ∈ {`settings`,
   `declined`}, `adopt.session_delivery` ∈ {`plugin`, `settings_hook`,
   `none`}, `adopt.hooks_mode` ∈ {`hooks_path`, `chained`, `none`}
   `spec:§6.2`. Each is a **closed vocabulary and not a free value**, and
   each domain excludes the empty string: `""` is the seed `init` writes to
   mean "no choice recorded", the one value the machinery writes and no verb
   can — the same shape `epics.close_sweep`'s empty exemption has — and §7's
   R19 is its only reader. Their writer is `config set` and their reader is
   §7's R18/R19, which is why they are a population and not three more
   settings; `config ls` prints the two settable populations, configuration
   keys first and `adopt.*` second, each block sorted by key. Each
   configuration key has exactly one
   consumer, and naming them is what keeps the keys from reading as inert
   settings: `production_globs` is read by the **post-commit hook**, whose
   yellow untraced-commit warning fires when a commit touches
   `meta.production_globs` paths with neither `#NN` nor an epic slug in its
   message `spec:§9`; `idle_days` is R10(b)'s window `spec:§7 R10`;
   `prime_cap` caps `prime`'s backlog-type lists `spec:§11.1`. *System
   keys* — `schema_version`, `events_archived_through`, `active_verb` —
   written solely by their owning verbs and machinery and **not settable
   via `config`** `spec:§5.1`, `spec:§6.2`.
4. **Invariants** — (a) new configuration keys arrive only with a schema
   version `spec:§6.2`; (b) `events_archived_through` must be present, a
   non-negative integer, and **= 0 in every schema version so far** — no verb can write it,
   so any other value is the raw-SQL tamper signature, red in R9
   `spec:§7`; what the specification leaves unreconciled about an absent
   row is the **pipeline** — §8.2's serializer tolerance lets a database
   without the row produce a dump that §8.5 then refuses to load, `T-3`
   (`T-2` read the live-DB half as a second tension and is **withdrawn —
   misfiled**); (c)
   `active_verb` is
   transaction-internal: written and deleted by `epic close` inside its
   own transaction, so a crash rolls it back, and the serializer
   additionally excludes the key defensively so it can never reach a dump
   even if a bug leaks it `spec:§5.1`; (d) `schema_version` is mirrored by
   `PRAGMA user_version`, and the dump header's version is normative for
   the loader, a mismatch between header and `meta` row being a hard
   refusal `spec:§3.1`, `spec:§8.1`; (e) the salt behind the instance
   digest is specifically **never** a `meta` row, because `meta` is
   serialized into the tracked dump and a salt stored there "would be
   published beside the digest it salts" `spec:§11.1`.
5. **Creation** — five producers in four groups, the last two grouped
   because neither walks a verb. (i) `init` seeds **five rows**: the two
   system rows (`schema_version`, `events_archived_through = 0`) **and
   the three configuration keys at their §5.1 defaults**
   (`production_globs`, `idle_days`, `prime_cap`) — "so a configuration
   key is never absent in a database `init` produced, and no reader needs
   a fallback" `spec:§9` (rev 3.46, amendment
   `init-seeds-the-configuration-defaults`). Revision 1 wrote "and only
   those", inferring the exclusion from a §9 list that named no
   configuration key, and filed the residue as `SS-45`; the seeding was
   there all along and the sentence is what was missing. A database
   reaching a verb with a key absent anyway — raw SQL or a legacy
   artifact — meets **three deliberately uncoordinated behaviours**, also
   now stated: R10 reports an infrastructure failure, `prime` falls back
   silently to the seeded `prime_cap` default, and the post-commit
   untraced-production warning silently disarms `spec:§9`. From schema
   v4, `init` also seeds `tracker_branch` empty (rev 3.219). (ii)
   `config set` writes the configuration keys, `tracker_branch` among
   them, `spec:§6.2`. (iii) `epic
   close` writes `active_verb` `spec:§5.1`. (iv) The two whole-database
   builders, which populate `meta` without walking any of those verbs:
   `load` inserts every `meta` row the dump carries and **refuses** a dump
   whose `meta` lacks `schema_version` or `events_archived_through` (a
   missing row passes the grammar whitelist, so the required-rows check is
   explicit) or whose `schema_version` disagrees with the header
   `spec:§8.5`, `spec:§8.1` — **and, as of rev 3.52/3.65, a dump carrying
   any key outside the closed key set OF THE DUMP'S OWN SCHEMA VERSION —
   v1's five, eleven in v2 and v3 (rev 3.132, 3.208), twelve from v4 with
   `tracker_branch` (rev 3.219) — or any configuration or
   adoption value outside `config set`'s domain**: the grammar
   whitelist constrains statement *shape*, never key *vocabulary* or
   value, so the door admitted a crafted `active_verb` row (see field 7)
   and would admit `idle_days = -1`. Both are hard refusals naming the
   key — and the domain — with the dump-supplied text **bounded**, this
   door being the stated security boundary; the filter and the value
   check landed by task **#129**, so the door refuses both where it
   admitted them before `spec:§8.5` (amendments `load-validates-meta-against-a-closed-key-set`,
   `load-validates-the-configuration-values`);
   `audit:second-pass §2.4`. And the §8.6 migration rebuild produces a
   fresh DB at DDL(N) whose `user_version` is N, which §3.1 requires `meta`
   to mirror — §8.6 does not itemize which step writes the row
   `spec:§3.1`, `spec:§8.6`.
6. **Deletion** — `meta` is **not** in the list of entity tables that
   carry a no-delete trigger (`tasks`, `epics`, `stories`,
   `epic_criteria`, `artifacts`, `path_dictionary`), which is what lets
   `epic close` delete `active_verb` inside its transaction `spec:§5`,
   `spec:§5.1`. Through revision 47 this field carried a tension, `T-1`:
   the comment then closed on an abbreviation — "every other table: a
   BEFORE DELETE refusal trigger" — which read literally covered `meta`
   and would have made that deletion impossible. The abbreviation is gone:
   since rev 3.162 §5 **writes out the eight triggers it had abbreviated**,
   so ten statements stand there — the update/delete pair on `worklog`
   and on `events`, and one `…_no_delete` each for the six entity tables
   named above — and none of them is over `meta` (amendment `the-schema-section-is-gated`). `T-1` is **withdrawn —
   answered**; the same literal reading had reached `sqlite_sequence`,
   which `SS-17` records, and that entry keeps only its silence (this
   reference §6.6) `spec:§5`.
7. **Lifetime** — the tracker's lifetime, except `active_verb`, whose
   lifetime is one `epic close` transaction — **through every door, the
   load door included since #129 landed.** §8.5's
   `meta` validation was two required-row existence checks, so a crafted
   dump could plant an `active_verb` row that no verb can write, no
   serializer will emit and no verb can delete; it then outlives every
   transaction and makes `epic close` refuse on a UNIQUE constraint for
   as long as it sits there. The amendment closes the door — an unknown
   key is a hard refusal naming it, bounded (field 5) — and the filter
   landed by task **#129**, so the lifetime clause now reads without a
   rider: one `epic close` transaction, the load door refusing the key
   rather than seating it `spec:§5.1`, `spec:§8.5` (rev 3.52, security-class
   amendment `load-validates-meta-against-a-closed-key-set`);
   `audit:second-pass §2.4`.

#### 6.4.1 State transitions — the one stateful key

Only `active_verb` has states; every other key holds a value the tracker
overwrites or never writes at all. The third column, **crash mid-close**,
is an event **no verb produces** — declared here per this reference §2,
because the key's whole point is what a rollback leaves behind.

| From \ Event | `epic close` begins | `epic close` commits | crash mid-close | any close-stamping UPDATE without it | Provenance |
|---|---|---|---|---|---|
| `active_verb` absent | `→ present` (`'epic-close'`), inside the transaction | `n/a` — a commit cannot follow a transaction that never wrote the key | `n/a` — nothing to roll back | trigger `epics_close_gate` aborts: `CLOSED/close_sweep are written only by epic close`, exit 1 | spec:§5, §5.1 |
| `active_verb` present | **reachable, and revision 1's `n/a` was the claim the audit broke.** Through the verbs the old reading holds — the key exists only inside a running close, and a second close cannot begin inside it under the single-writer lock. Through the **§8.5 load door** it does not: the door validated `meta` for two required rows only, so a dump can seat an `active_verb` row that outlives every transaction, and `epic close` then begins here and refuses on the UNIQUE constraint its own INSERT trips — for the row's lifetime, with no verb able to remove it. The amendment refuses the key at the door and the filter landed by task **#129**, so the state is refused **at the door** rather than being unreachable by construction — the window in which this cell was a live state is what the second pass recorded | `→ absent` (deleted in the same transaction) | `→ absent` — the rollback removes it | the gate passes; this is the sanctioned window | spec:§3.1, §5.1, §8.5 (rev 3.52); audit:second-pass §2.4 |

#### 6.4.2 Observation

`config ls`, the listing half of the sanctioned configuration editor
`spec:§6.2`. What §6.2 constrains is `config set` — "System meta keys
(§5.1) are **not settable** here" — and it says nothing about what `ls`
prints, so whether the listing is scoped to the configuration keys or
covers the system keys too is `SS-58`; no ordering or cap is stated for it
either (`SS-48`). The
system keys surface indirectly in any case: `schema_version` through the
dump header and `migrate`'s line, `events_archived_through` through R9,
`active_verb` through nothing at all — it never reaches a dump
`spec:§5.1`, `spec:§8.1`, `spec:§11.1`.

### 6.5 E-EVENT — Event row

1. **Identity** — `seq INTEGER PRIMARY KEY AUTOINCREMENT` `spec:§5.9`.
2. **Purpose** — the append-only audit trail. It is the detection half of
   the integrity model: against a deliberate raw-SQL writer "prevention is
   impossible in an embedded database; **detection** is the contract
   instead", and the events-trail cross-check (R12) is one of the three
   detectors, with the deterministic dump and git history
   `spec:§1.1`, `spec:§7`.
3. **Attributes & constraints** — `at`; `entity` (the §4 reference
   grammar, verb-validated, re-checked by R8); `event` ∈ a closed
   19-value enum (`create`, `edit`, `set-status`, `reopen`, `park`,
   `unpark`, `rel`, `link`, `unlink`, `archive`, `unarchive`, `story`,
   `worklog`, `criteria`, `epic`, `paths`, `config`, `import`,
   `gate-skip`) (CHECK); `detail`. Index `events_entity ON
   events(entity)`, part of the canonical DDL so it rides in every dump —
   without it R12 goes quadratic with history `spec:§5.9`. `at` is where
   this reference §2.2's first global invariant bites hardest: it is
   ISO-8601 UTC generated by Go, no verb accepts a caller-supplied value,
   and the one backfill door is `import` — whose synthesized timestamps are
   themselves events-marked `spec:§5`, `spec:§6.2`. Since amendment
   `the-timestamp-form-is-judged-in-every-column-that-holds-it` the invariant
   has a **detection** half it never had: §7's R17 re-checks the stored value
   against §5's one timestamp form, `2006-01-02T15:04:05Z`, at both
   partitions. The re-check is not redundant with the invariant — the
   invariant binds the verbs, and R17's subject is a value that arrived
   through `load` or raw SQL — and it matters most here, the append-only
   trigger pair below making a stored value permanent, so the repair clause's
   first branch does not exist for this column and only the dump route
   reaches it. `detail` inherits the
   second: control characters are refused at write time `spec:§8.1`.
4. **Invariants** — (a) **no UPDATE, no DELETE** (the same trigger pair as
   `worklog`, and since rev 3.162 §5 writes the pair out with its message,
   `events is append-only` on both triggers — the half of `SS-26` that
   asked for it is answered) `spec:§5`; (b) every `events.entity` must resolve, grammar and
   existence — R8 — **except** the instance-scoped `paths`, `config` and
   `gate-skip` events, whose entity carries the affected token verbatim (a
   dictionary row or a configuration key has no §4 form; a gate skip has
   no entity at all and carries a fixed instance token); R8 skips those
   three **by event type** `spec:§5.9`, `spec:§7`; (c) the `detail`
   contract: the verb's human-readable payload **verbatim** — for status
   transitions the `--note` text, for `story` events the block reason or
   unblock resolution (so the specification states; the binary prefixes
   `block`'s detail as `block: <reason>` and only `unblock`'s resolution
   rides verbatim — `SS-7`, `audit:second-pass §3`) — except `edit`,
   whose changed field names and old→new values are **each bounded to a
   short stated prefix** (marked `'…'`), because "edit is ungated and
   its fields are unbounded prose". The full new value lives in the
   entity row and every committed dump,
   the full old value in the prior committed dump: "events carry pointers,
   not archives", with the stated limitation that a value overwritten twice
   within one session survives only as its bounded prefix `spec:§5.9`;
   (d) events are the ratification record, because they are append-only
   where `status_note` is overwritten `spec:§5.9`.
5. **Creation** — inside the same transaction as the mutation, by every
   write verb (`spec:§6.1`'s write sequence: transaction = mutate +
   events). `import`'s own obligations are three, and rev 3.53 restated
   all three to match what the writer owes (amendment
   `import-events-obligations-match-the-writer`); revision 1 transcribed
   the pre-amendment sentence. (1) **Per imported task, whatever its
   status** — not per terminal task: §5's preamble obliges every imported
   row to be events-marked, and a backdated non-terminal task would
   otherwise be indistinguishable from a genuine old one; R12's per-entity
   matching is why a single batch summary row "would leave every imported
   terminal state red", but it is not the whole reason the row exists.
   (2) **Per epic, one row for each epic that is terminal, received
   worklog rows, or received terminal story rows** — walked in slug order,
   a single row when several apply, empty detail when the epic received no
   worklog rows; not a row per imported epic and never two, which is what
   the old wording promised. Its detail carries the compact
   per-worklog-row date-source map in worklog seq order. The third arm is
   rev 3.70's, R12's story half seen from the writer's side (amendment
   `r12-story-half-names-its-discriminator`, **#142**): it is the row a
   DISSOLVED story imported with no worklog row of its own matches on, and
   the explicit `stories` section is the one lawful producer of that
   shape. (3) The map's **determinism claim is bounded to a fresh
   instance**: it is keyed on worklog seq, which continues from the
   instance's existing high-water, so "two imports of the same file
   byte-agree" holds on a fresh instance and **not** on a re-import into
   an instance already carrying that epic's rows (the duplicate-row
   consequence of such a re-import is task **#130**). R12 is unaffected
   by all three, matching on entity and event and never reading detail
   `spec:§6.2`, `spec:§10` (rev 3.53). The verb → event-type mapping **as a
   whole** — as against the fragments §5.9, §6.2 and §7 do state — is
   `SS-7`. `load` and the §8.6 migration rebuild reach `events` as
   whole-database producers, re-emitting rows rather than logging their own,
   bounded by this reference §10 `spec:§8.5`, `spec:§8.6`.
6. **Deletion** — impossible by trigger. Bulk removal is the deferred
   `events archive` verb, whose dump-format boundary is reserved now but
   inactive: the serializer emits only events with `seq >
   meta.events_archived_through`, which must equal 0 in v0
   `spec:§8.2`, `spec:§17`.
7. **Lifetime** — permanent, and permanently **published**: events are
   in-dump by decision D7, and `events.detail` payloads — verdicts,
   resolutions, `edit` old/new prefixes accumulating append-only across
   every historical edit — are part of what a public repository publishes
   `spec:§8.2`, `spec:§14`.

Not stateful: a row is written once and never changes. Every UPDATE and
DELETE is a trigger abort, exit 1 `spec:§5`, `spec:§6.1`.

#### 6.5.1 Observation

`log <ref> [--limit N]` for one entity `spec:§6.2` — the value `--limit`
takes when the flag is omitted is `SS-41`, and beyond the entity filter
the `events_entity` index serves, no ordering is stated for the output
(`SS-48`); `STATE.md`'s last-10-events
section `spec:§6.2`; the dump's tail, where a
status flip diffs as three lines — the header, the state row and the
events row `spec:§8.2`;
R8 and R12 in `verify` `spec:§7`.

### 6.6 E-SEQ — `sqlite_sequence` row

1. **Identity** — one row per AUTOINCREMENT table (`tasks`, `artifacts`,
   `events`), keyed by table name. Store-internal: the specification never
   gives it a reference form `spec:§4`, `spec:§5`.
2. **Purpose** — hold the never-reuse high-water mark that makes
   AUTOINCREMENT a correctness requirement rather than a convenience
   `spec:§4`.
3. **Attributes & constraints** — the SQLite-defined pair (table name,
   sequence value); nothing in the schema declares it, so no CHECK applies
   `spec-silent: inferred, needs ratification` (`SS-17`).
4. **Invariants** — R9: `sqlite_sequence ≥ MAX(id)` per AUTOINCREMENT
   table, an **absent row counting as 0**, and the clause applying only
   when the table has rows. R9 carries a second clause over this same
   entity, **reserved and inactive while the archive boundary is 0**:
   `sqlite_sequence(events)` ≥ that boundary. It is a third reserved
   D7-era rule alongside the events-archive dump boundary and the `load`
   high-water guard, and it is the only one of the three whose subject is
   this card `spec:§7`.
5. **Creation** — by SQLite on first insert into an AUTOINCREMENT table;
   on `load`, "loading rows with explicit ids sets the AUTOINCREMENT
   high-water marks automatically", which is why the dump needs no sequence
   data `spec:§8.1`. The §8.6 migration rebuild reaches it the same way,
   its fresh DB being built through the `load` path `spec:§8.6`.
6. **Deletion** — not addressed; no trigger is declared over it
   `spec-silent: inferred, needs ratification` (`SS-17`). Through
   revision 47 one reading reached it: §5's schema-gates comment then
   closed on "every other table: a BEFORE DELETE refusal trigger", which
   read literally covered every table the enumeration omits,
   `sqlite_sequence` among them — the reading this document also filed as
   `T-1` over `meta`. Since rev 3.162 §5 writes its triggers out and none
   names this table (amendment `the-schema-section-is-gated`), so the
   reading has no text left to stand on and what remains is the plain
   silence: nothing is stated either way (this reference §6.4) `spec:§5`.
7. **Lifetime** — the database file's lifetime; it does **not** survive
   into the dump — "`sqlite_sequence` is not serialized at all" `spec:§8.1`.

Not stateful. One reserved D7-era behaviour is stated and inactive at
every schema version so far: `load` seeds the events high-water to `max(boundary, MAX(live
seq))`, covering a dump whose events were all archived, where zero live
rows give the explicit-id mechanism nothing to work with `spec:§8.2`.

#### 6.6.1 Observation

R9 only; no verb prints it `spec:§7`.

## 7. The instance and its local files

**Eight** entities have identity and lifetime without a table of their
own, and this section carries **nine** subsections: this reference §7.8
is not an entity but the derived pair of `dump.sql` and
`STATE.md`, which this reference §4 rules out of entity status and which
is carded here anyway because its freshness states are what a later audit
will want modeled. These eight are where the tracker meets the
filesystem, and therefore where
`adr:0001`'s boundary applies: the layout of a repository is not defended
against the repository itself, and a verb that follows a symlinked path in
a clone the operator chose to run the tool inside is not treated as a
vulnerability `adr:0001`.

One property five of the cards below assert has a single named producer,
stated here rather than five times: `db.sqlite`, `dump.hash`,
`skip-pending`, `instance.salt` and the `journal/` directory are
gitignored by the instance's own ignore file, `.selftracked/.gitignore`, which `init` writes whole — the
same act that creates the seeded roots and the
hooks; the repository-root `.gitignore` is neither read nor written
(amendment `the-ignore-file-lives-in-the-instance`) `spec:§9`.

### 7.1 E-INSTANCE — Instance

1. **Identity** — two-layered, and the layers must not be conflated. The
   **thing** is "one tracker — a `.selftracked/` directory and the working
   tree around it" `spec:§2`. Its **identity value** is a 12-hex digest,
   the leading 48 bits of `SHA-256(salt || path)`, where the path half is
   the absolute path of the directory containing `.selftracked/`,
   **physically resolved** (symbolic links evaluated), with no trailing
   separator, and the salt half is E-SALT `spec:§11.1`. The physical basis
   is normative "because `os.Getwd` may return any one of several paths
   reaching a directory through symlinks, and a logical basis would make
   one tracker report two identities depending on how the session reached
   it" `spec:§11.1`.
2. **Purpose** — to say *which* tracker an output describes. The failure it
   answers is two trackers on one machine, "where a wrong working directory
   lands a write in the wrong database with nothing in any output carrying
   a cue" `spec:§11.1`.
3. **Attributes & constraints** — the digest is twelve characters from the
   fixed alphabet `[0-9a-f]`, emitted by the code that computes it and
   never written by a user, so it is an identifier by construction and not
   prose-class payload; twelve hex because `as of dump <sha12>` is the
   project's one truncation convention `spec:§9`, `spec:§11.1`.
4. **Invariants** — (a) it is **never a stored token**, so "a copy never
   reports itself as its source" `spec:§2`, `spec:§11.1`; (b) the salt is
   never a `meta` row, because `meta` is serialized into the tracked dump
   `spec:§11.1`; (c) the two failure modes — an unresolvable path, and a
   salt that cannot be read or written — both resolve to an **omitted
   field**, specifically not to an unsalted digest and not to a digest over
   an unresolved path, because "a silent downgrade would appear exactly
   where the environment is unusual, be indistinguishable from the salted
   form, and get published"; consumers therefore treat `instance` as
   optional `spec:§11.1`; (d) it needs no §14 exception — a one-way digest
   emits no path, user name or host name `spec:§11.1`, `spec:§14`.
5. **Creation** — an instance exists once `init` has created
   `.selftracked/` in the process's working directory `spec:§9`. The
   *identity value* is materialized only by `prime`, which is the one read
   verb permitted to create the salt `spec:§6.1`.
6. **Deletion** — abandonment is deleting the directory `spec:§16`.
7. **Lifetime** — the digest is **not stable** under a move or rename of
   the repository directory, nor across a second clone of the same project
   on one machine (a fresh clone has no salt and generates one) — "two
   working copies are two working trackers with two databases that can
   diverge, which is the question this field answers" `spec:§11.1`.

#### 7.1.1 State transitions

Three of the six columns are events **no verb produces** — a `cp`-class
copy of the tree, a move or rename of the directory, and the deletion of
`.selftracked/` — declared here per this reference §2. They are in the
table because the card's whole subject is an identity computed from a
path, which those three acts are exactly what moves. The resolution
walk's bounds paragraph beneath the table is likewise declared here per
this reference §2: its bounds are what row 1's refusal promises not to
do, and coverage derivation reads it.

| From \ Event | `prime` | any other verb | verb run from a subdirectory | `cp`-class copy of the tree | directory moved or renamed | `.selftracked/` deleted | Provenance |
|---|---|---|---|---|---|---|---|
| no tracker in the working directory | `X:verb`, exit 1, code `not-found`; where an **ancestor** holds one, the message **names that root** relative to the working directory and **does not mention `init`**; where none exists anywhere up the tree, the present message stands verbatim, `init` advice included; and where the walk meets an ancestor it **cannot read**, that candidate is **treated as absent** — the walk stops there, the present message stands, no permission error is surfaced and the exit code does not change | same refusal — the resolution rule binds every verb | this is that case: the verb refuses and never operates on the ancestor tracker, a **named deferral, not a refusal on merit** | `n/a` — the copy of a tree with no tracker still has no tracker; nothing about this state changes | `n/a` — likewise, a move changes a path the state does not depend on | `n/a` — there is no `.selftracked/` here to delete; this row is where the other rows' deletions land | spec:§6.1, §9 |
| tracker present, digest computable | reports `instance` as the first field of the payload struct, immediately before `epics_active[]`; first token of the first line in the human digest | the field is `prime`'s alone — no other verb is stated to carry it (`SS-19`) | the refusal **carries no digest**: its preimage is a salt file the walk promises not to read, and only `prime` may create an absent one | the copy stays in this row with a **different digest**: the salt travels but the path half differs, which is the whole design. Beyond the digest, the copy **inherits the source's configured remote verbatim**, `.git` having been duplicated wholesale — one stray push away from publishing its state on a machine with cached credentials; **severing the inherited remote is the first act on such a copy**, before `init` and before any corpus. A local `git clone` differs: it sets `origin` to the *source path*, so a stray push reaches only the repository it was cloned from | the digest changes here too; it is explicitly not stable under a move or rename | `n/a` — the state's precondition is that a tracker is present; deleting it lands in row 1 | spec:§6.1, §10, §11.1 |
| tracker present, path unresolvable | field **omitted** | `n/a` — no other verb carries the field, so there is nothing for an unresolvable path to omit | as above | `n/a` — the copy's own path is a different resolution question, answered by whichever of these rows applies to it | `n/a`, for the same reason | `n/a` — lands in row 1, as above | spec:§11.1 |
| tracker present, salt unreadable or unwritable (read-only checkout, permission error, full filesystem) | field **omitted**; no fallback digest | `n/a`, as above | as above | `n/a`, as above | `n/a`, as above | `n/a` — lands in row 1, as above | spec:§11.1 |

The resolution walk that produces row 1's refusal has stated bounds, and
they belong to the model because they are what the refusal promises not to
do. The walk is **physical** — it counts real parent directories, the same
basis §11.1 resolves the digest's path half on, so the two surfaces cannot
disagree about which directory they describe. It **stats candidates and
stops at the filesystem root**: it opens no database, parses no dump,
reads no file content and writes nothing. And a **symlinked ancestor
`.selftracked` is traversed by it** — stated positively, together with the
acknowledgement that every ancestor `Stat` is traversal the tool did not
previously perform, so the claim is that the reading is bounded and
harmless rather than that nothing new is read. This is the boundary
`adr:0001` draws around the same act: a symlink the repository supplies is
not defended against `spec:§6.1`, `adr:0001`.

Stated limits, recorded because the field is half an answer: it is
**opaque** and **retrospective** — `prime` has no memory, so a lone digest
at session start has nothing to be compared against and becomes informative
only once a reader holds two of them; it answers "is this the same tracker
I saw before?", never "which project is this?"; and it does not catch a
mid-session write to the wrong tracker, since write verbs are unchanged
`spec:§11.1`.

> **Not to be confused.** The instance digest and the resolution refusal's
> root path answer different questions and are deliberately never printed
> together: the digest says *which tracker produced state being read*, and
> a refusal produced no state; the working-directory-relative root path
> says *where a tracker is*, which the digest never says `spec:§6.1`,
> `spec:§11.1`.

#### 7.1.2 Observation

`prime` only, as an optional `instance` field `spec:§11.1`.

### 7.2 E-SALT — Instance salt

1. **Identity** — the file `.selftracked/instance.salt`; one per tracker
   `spec:§9`, `spec:§11.1`.
2. **Purpose** — make the instance digest unguessable. An unsalted digest
   of an absolute path is "a low-entropy preimage oracle": `prime` output
   is pasted into notes, the modal adopter path ends in a repository name
   already public on their remote, "and the remaining unknown is typically
   the user's own name — which one hash would then confirm" `spec:§11.1`.
3. **Attributes & constraints** — a random **per-tracker** value from a
   **cryptographic** random source, "since the whole argument … is that the
   salt is not guessable, and a predictable one restores the oracle it
   removes". Per-tracker rather than per-machine because the file lives
   inside the tracker; it is not a shared machine secret. Gitignored
   `spec:§9`, `spec:§11.1`.
4. **Invariants** — (a) never a `meta` row, so it is never published beside
   the digest it salts, and §6.2 admits new `meta` keys only with a schema
   version `spec:§11.1`; (b) it "never leaves the tracker", which is what
   makes `prime`'s write compatible with the read-verb contract in
   substance — "no database, no dump, no `STATE.md`, nothing an adopter's
   `git status` will show" `spec:§6.1`.
5. **Creation** — generated on first use **by `prime` alone**: §6.1's one
   named read-verb exception. Generating it at `init` instead was
   considered and **rejected**, because "every tracker created before the
   change would then permanently lack one, and the field would be absent on
   exactly the installed base that most needs it" `spec:§6.1`.
6. **Deletion** — not addressed by any verb `spec-silent: inferred, needs
   ratification` (`SS-22`). What a deletion *implies* is derivable: absent
   ⇒ the next `prime` generates a new one ⇒ a new digest for the same path.
7. **Lifetime** — from the first `prime` to the tracker's end; it survives
   `git` operations by being gitignored, and survives a `cp`-class copy,
   which "changes nothing, because the path half still differs"
   `spec:§11.1`.

#### 7.2.1 State transitions

The last two columns are events **no verb produces** — `git` operations
over the working tree, and a `cp`-class copy — declared here per this
reference §2. They earn their place because the file's whole design turns
on travelling with a copy and not with a clone.

| From \ Event | `prime` | `init` | any other verb | `git` operations | `cp`-class copy | Provenance |
|---|---|---|---|---|---|---|
| absent | `→ present` (generated from a cryptographic random source) | stays absent — creation at `init` was explicitly **rejected**, with a reason: every tracker created before the change would permanently lack one | stays absent; no verb but `prime` creates it, so the `instance` field is simply omitted | stays absent — gitignored, so a fresh clone has none | `n/a` — there is no file to copy; the copy is likewise absent, so the copy starts in this same row | spec:§6.1, §9, §11.1 |
| present | read; digest computed | **untouched**: §16 states the non-overwrite property outright — it "is what makes `init` safe to re-run on a live repository" — and §6.1 rejects salt creation at `init` in the first place, so neither door reaches this file. This document once filed the case as `SS-23`; that entry is **withdrawn — answered** on those two anchors | the field belongs to `prime` alone (`SS-19`); no other verb is stated to read or write it | untracked, so never committed and never pulled | copied verbatim; the digest still changes, the path half differing. The copy also inherits the source's configured remote (this reference §7.1.1), which is a property of the copy rather than of this file | spec:§6.1, §10, §11.1, §16 |
| present but unreadable/unwritable | digest field **omitted**, no fallback | untouched, as above | the field belongs to `prime` alone, as above | as above | as above | spec:§6.1, §11.1, §16 |

#### 7.2.2 Observation

Never printed; only its effect (the digest's presence or absence) is
visible `spec:§11.1`.

### 7.3 E-DB — Tracker database and its schema version

1. **Identity** — the file `.selftracked/db.sqlite`, gitignored; stamped
   with `application_id` = the project magic and `user_version` = the
   schema version, the latter mirrored in `meta` `spec:§3.1`, `spec:§9`.
   The schema version is **3**: §5 restates no number since rev 3.163 —
   it is "the `schema_version` row of `meta` and the header of every dump"
   — and names the version only where `tasks.story` "joined the list with
   schema version 3" `spec:§5`. It was **2** from rev 3.132 (amendment
   `verify-gains-an-install-partition-and-the-schema-moves-to-2`), which is
   the first entry in this document's life where a HISTORICAL version exists
   at all: §8.6's registry now carries a real `Steps[1]`, so an old dump is
   parsed against **its own** frozen DDL and column lists rather than against
   this binary's, and the golden old-dump migration corpus §16 mandates is a
   set of tracked files rather than a described obligation `spec:§8.6`,
   `spec:§16`.
2. **Purpose** — the local truth. "The DB is the local truth; a crash
   between steps leaves derived files stale, and the next write (or
   pre-commit hook) regenerates them" `spec:§8.3`.
3. **Attributes & constraints** — all tables `STRICT`, and **ten of the
   thirteen the schema declares are additionally `WITHOUT ROWID`**: `meta`,
   `path_dictionary`, `epics`, `epic_criteria`, `task_links`, `stories`,
   `worklog`, `task_artifacts`, `epic_artifacts` and, from schema version
   3, `story_artifacts`. The three that keep a
   rowid are exactly the three declaring `id`/`seq INTEGER PRIMARY KEY
   AUTOINCREMENT` — `tasks`, `artifacts`, `events` — which is what
   populates E-SEQ and why E-SEQ has three rows and not thirteen `spec:§5`.
   DSN pragmas on every
   pooled connection (`foreign_keys(1)`, `recursive_triggers(1)`,
   `trusted_schema(0)`, `busy_timeout(5000)`, `_dqs=0`); write connections
   add `locking_mode(EXCLUSIVE)` + `synchronous(FULL)`; read verbs add
   `query_only(1)`; write verbs end with `PRAGMA optimize`; journal is the
   default rollback journal and **WAL is explicitly not used**
   `spec:§3.1`.
4. **Invariants** — (a) **single writer**: the exclusive OS lock is
   acquired at the connection's first write and held until the connection
   closes, excluding all other processes from that point; a concurrent read
   verb can receive `SQLITE_BUSY` for the duration of a write verb
   including its dump-regeneration tail, both sides retrying within
   `busy_timeout`, and a final BUSY is exit 2 `{"error":{"code":"busy"}}`
   `spec:§3.1`; (b) one carve-out with **three elements**, and §3.1 now
   counts them "because a reader had counted two" — revision 1 was that
   reader. The §8.6 migration-lock connection takes the base pragmas
   plus: **(1)** fail-fast lock acquisition (`busy_timeout=0`, jittered
   retries at the gate level, the same 5000 ms budget and BUSY-exits-2
   contract); **(2) no `locking_mode(EXCLUSIVE)`** — the element revision
   1 omitted; and **(3)** `synchronous` at the **driver default**.
   Elements 1 and 2 share one reason: SQLite's busy handler holds the
   SHARED lock it already acquired while waiting, and under
   `locking_mode(EXCLUSIVE)` even a FAILED `BEGIN` keeps that lock until
   close, so "two racing gates deadlock or starve permanently (observed
   empirically at S11)". Element 3 is what this card's crash cells depend
   on: "the connection's one durable write is the sentinel mark, whose
   loss on crash is safe — the next `migrate` re-migrates" `spec:§3.1` (rev
   3.54, reworded at 3.209, amendment `migration-gate-edge-cases-are-stated`); (c) the schema
   carries the gates — CHECKs, the WIP unique index, STRICT types, NOT
   NULL bind any process; FKs bind per-connection; triggers bind the
   driver's connections and casual raw writes but not a deliberate
   INSERT-path writer `spec:§1.1`.
5. **Creation** — `init`; or `load`, which builds the new database in a
   temp file and atomically renames, so "interrupted builds never land"
   `spec:§8.3`, `spec:§9`. `load`'s build is the **only** producer that
   reaches this card's `absent` state: the §8.6 migration presupposes a
   database to gate, and §8.6 says so — "`load` on a fresh clone has no DB
   to gate: (i), then rebuild" `spec:§8.6`. The table below records that
   once here rather than in each of its rename columns.
6. **Deletion** — not a verb's job; abandonment is deleting the directory
   `spec:§16`. `load --force` is "the only operation that discards local DB
   state" and "announces that discard **last**" `spec:§8.3` — **and it
   discards nothing until the dump has passed every §8.5 gate, and announces
   the discard only then**. §8.5's gates run first: a DDL
   block that is not byte-equal to the compiled-in canonical DDL, a data
   statement outside the serializer's grammar, a `meta` failing the
   required-rows / closed-key / value checks, or a pre-rename battery
   failure all refuse **before** anything local is replaced, and the build
   is a temp file that is renamed only on success, so "interrupted builds
   never land" covers the refused ones too. The discard is the last step,
   not the first `spec:§8.3`, `spec:§8.5`.
7. **Lifetime** — per machine, never tracked; file-sync services must
   exclude `.selftracked/db.sqlite*` and the sidecar because they are
   per-machine, and §8.6's migration makes a
   file-synced database "actively dangerous: two devices can race the
   EXCLUSIVE rebuild and the sync service manufactures conflict copies"
   `spec:§8.4`.

#### 7.3.1 State transitions — the version gate

Every verb — read verbs included — begins with the version gate, and it
runs **before** the §8.4 divergence check. The gate is two ordered
comparisons: (i) the tracked dump's header `schema_version` against the
binary's N; then (ii) the database's `user_version` against N
`spec:§8.6`. Events below are the gate's outcomes plus the migration's own
steps; two of them — a **crash** between commit and rename, and a
**second verb** arriving during the swap — are events no verb produces,
declared here per this reference §2, and both are in the table because
§8.6 specifies outcomes for them.

The three gate-(ii) columns **partition** `user_version` **wherever a
database exists**: exactly one of `< N`, `= N`, `> N` then holds, so the
other two are `n/a` on that row and the cells say only which one applies.
On the `absent` row none of the three holds, there being no
`user_version` to compare, so all three are `n/a` for that reason instead.

**Two lists are declared beneath this table** and are part of coverage
derivation per this reference §2: the migration's explicit-verb-and-notice
properties, and the hydration obligations the INSERT-firing gates place
on a transform.

| From \ Event | gate (i): dump header newer than N | gate (ii): `user_version` < N | gate (ii): `user_version` = N | gate (ii): `user_version` > N | migration commits, rename succeeds | migration commits, rename **fails** | crash between commit and rename | a second verb arrives during the swap | Provenance |
|---|---|---|---|---|---|---|---|---|---|
| absent (fresh clone) | hard **exit 2** refusal naming the required upgrade — **with the `prime` carve-out revision 1 left out**: on this row `prime` has no readable database, so it refuses at exit **1**, code `not-found`, its message naming `init`, and nothing in that refusal names an upgrade. §11.1 states the limitation from the other side — the typed `dump_requires_newer_binary` field "exists only when a readable DB lets `prime` run" — so on a fresh clone whose pulled dump needs a newer binary, `load` refuses inside the SessionStart chain and the static error JSON, whose hint names the upgrade path, is all the session sees | `n/a` — no `user_version` exists to be below N; §8.6 states it: "`load` on a fresh clone has no DB to gate: (i), then rebuild" | `n/a`, same reason | `n/a`, same reason | `n/a` — the §8.6 migration does not run where there is no database to migrate, so none of its four step columns addresses this row; the build that does reach `current` from here is `load`'s own, recorded in the Creation field above | `n/a`, same reason | `n/a`, same reason | `n/a`, same reason | spec:§8.3, §8.5, §8.6, §11.1 |
| current (`user_version` = N) | hard exit-2 refusal, forward-only, permanently — "an unknown version means the tool MUST NOT operate on that repository"; `prime` reports the same condition non-fatally as `dump_requires_newer_binary` | `n/a` — this row *is* the `= N` case; the comparison cannot also be `<` | proceed | `n/a`, same reason | `n/a` — no migration is triggered from a current DB, so there is no rename to succeed | `n/a`, same reason | `n/a`, same reason | `n/a`, same reason | spec:§8.6, §11.1 |
| behind (`user_version` < N) | the dump check runs first and refuses regardless | **migrate**: hydrate rows — **from two sources, "the live DB, or … an old dump via the versioned whitelist — same engine, two sources"**, the second being the path a fresh clone's `load` takes when the tracked dump sits at a version below N — then the transform chain `T_k`, then a fresh DB built from DDL(N) in a temp file, then Stage-0 plus the §8.5 load battery, then the atomic rename — run by **`migrate` alone**; every other verb is refused `needs-migration`, exit 2, hint `strk migrate` (amendment `a-schema-bump-is-an-explicit-act`) | `n/a` — this row *is* the `< N` case | `n/a`, same reason | `→ current`; then, **only if** the §8.4 sidecar arm (snapshotted before the swap) finds no external change, re-serialize with the current serializer and update the sidecar; in the externally-changed state the migration stays **DB-side only** | `→ behind` — the failure path restores the mark to `K`, so the next `migrate` simply re-migrates — never a forced discard | **two outcomes, both stated.** §8.6 conditions the exit-2 refusal on "**a persisting** mark", so where the mark survives the crash: `→ negative-marked`. Where it does **not** survive, §3.1's carve-out states that as safe by design — `synchronous` stays at the driver default "because the connection's one durable write is the sentinel mark, whose loss on crash is safe — the next verb re-migrates" — leaving the file `behind`, exactly where this row began | a second `migrate` blocks on the lock, then re-checks `user_version` on its own handle, sees the outcome and reports nothing left to migrate; §8.6 states that for "two same-machine `migrate` runs"; any other verb is refused `needs-migration` before it reaches the lock | spec:§3.1, §8.4, §8.6 |
| ahead (`user_version` > N — a crashed newer-binary migration plus a downgrade) | refusal as above | `n/a` — this row *is* the `> N` case | `n/a`, same reason | **fails closed** with the same forward-only refusal rather than operate a schema this binary has never seen | `n/a` — the refusal is terminal for this binary; no migration runs, so no rename | `n/a`, same reason | `n/a`, same reason | `n/a`, same reason | spec:§8.6 |
| negative-marked (`-K`, superseded file or swap in flight) | gate (i) is the **first** of the two ordered comparisons and does not read `user_version` at all, so a newer dump header still refuses here first, exit 2, forward-only | `-K` is arithmetically below N, yet the mark rule mandates the **exit-2 retryable refusal** naming `load --force` rather than a migration; the step that discriminates a mark from an ordinary older version is implied, not stated: `T-15`. One exemption is now stated and revision 1 wrote the rule as universal: **`load` is exempt** — its gate skips comparison (ii) always, "precisely so `load --force` stays reachable as the recovery the persisting-mark refusal below names; a refusal whose named exit is itself gated would be a lock with the key inside" `spec:§8.6` (rev 3.54, amendment `migration-gate-edge-cases-are-stated`) | `n/a` — a negative mark is never equal to N (schema versions start at 1) | `n/a` — a negative mark is never above N | `→ current` — the marked file is the *superseded* one, which the successful rename replaces with the DDL(N) build | `→ behind` — the same failure path restores the mark to `K`, so the next `migrate` simply re-migrates, never a forced discard | every verb **refuses exit 2** with a retryable message naming `load --force` as the last-resort rebuild | a BUSY surviving the `busy_timeout` budget exits 2 with a hint that another process may be migrating — retry | spec:§8.6 |

Migration is **the explicit `strk migrate`** (amendment
`a-schema-bump-is-an-explicit-act`, spec rev 3.209): every other verb
refuses an older schema `needs-migration`, and a database at N beside an
older tracked dump (§8.4 branch (5)) as well, which `migrate` re-dumps.
The notice line always goes to stderr and no output-limiting flag
suppresses it, and `migrate` prints on stdout one line stating the
migration and its team consequence `spec:§8.6`. The INSERT-firing gates bind hydration too: transforms must
emit rows in serializer PK order, and any transform that renumbers or
splits worklog rows must re-emit each epic's seq contiguously or the
rebuild aborts on `worklog_seq_contiguous` `spec:§8.6`. v0 ships schema
version 1 and the machinery is policy — "the first transform is written
when version 2 exists" `spec:§8.6`.

> **Not to be confused.** Revision 1 read a contradiction between the
> read-verb contract and a gate that migrated ahead of the body; it was
> recorded as `T-5` and **withdrawn — misfiled**. Since spec revision 3.209
> the question is gone: the gate in front of a read verb refuses an older
> schema rather than migrating it, and "the verb's own body then runs
> `query_only`" `spec:§6.1`, `spec:§8.6`.

#### 7.3.2 Observation

No verb prints the database's state directly. It surfaces
as `migrate`'s line, the `needs-migration` refusal,
`prime.dump_requires_newer_binary`, the stderr migration notice, and `verify`'s Stage 0 (`integrity_check` plus
`foreign_key_check`) `spec:§7`, `spec:§8.6`, `spec:§11.1`.

### 7.4 E-SIDECAR — Divergence sidecar

1. **Identity** — the file `.selftracked/dump.hash`, gitignored
   `spec:§3`, `spec:§9`.
2. **Purpose** — hold the SHA-256 of "the last dump this DB produced or
   loaded". It is the one piece of tracker state **not derivable from the
   database**, and it is what makes the divergence decision procedure
   "sidecar-anchored and total" `spec:§8.4`.
3. **Attributes & constraints** — a SHA-256 digest `spec:§8.4`.
4. **Invariants** — (a) a **missing sidecar is treated as divergent** — the
   safe default; fresh clones run `load` once `spec:§8.4`; (b) the §8.6
   version gate runs **before** the comparison, "so the
   regenerate-and-compare always runs the current serializer against a
   current-schema DB" `spec:§8.4`; (c) it is **not** a shortcut for the
   `as of dump <sha12>` anchor: it tracks the working-tree dump and during
   any session with pending writes is routinely one commit ahead of HEAD
   `spec:§9`.
5. **Creation** — written by `init`, by every write verb's
   dump-regeneration tail, and by `dump` and `load` `spec:§8.4`. Each of
   those lands the triple in **matching**. The fourth state, `absent`, has
   its entry edges here rather than in the table below: a fresh clone
   carries no sidecar at all, the file being gitignored `spec:§8.4`,
   `spec:§9`. No verb removes one (field 6), so any later entry into
   `absent` is an act outside the verb set.
   **`init` writes the initial dump as well as the sidecar**, and that is
   derived rather than enumerated: §9 states that a fresh `init` leaves
   `verify` green, and R1 requires the regenerated dump to byte-equal the
   **tracked** `dump.sql` — a green verify on a tracker whose tracked dump
   did not exist is impossible, so the dump `init` hashes is one `init`
   produced. §9's prose list of what `init` creates is therefore
   incomplete rather than in conflict with §8.4. This document filed the
   gap as `T-19`; that entry is **withdrawn — answered: §9's green-verify
   clause with §7 R1** `spec:§7`, `spec:§8.4`, `spec:§9`.
6. **Deletion** — not a verb's job; an absent sidecar is a legal (divergent)
   state `spec:§8.4`.
7. **Lifetime** — per machine, like the database; excluded from file-sync
   tools `spec:§8.4`.

#### 7.4.1 State transitions — the divergence machine

This is the state of a **triple** — the database, the tracked `dump.sql`,
and the sidecar — and it is the reason the sidecar is carded as an entity
while the dump is carded as a projection (this reference §4).

The write-verb column is named at the verb's **start**, and the derived-pair
table (this reference §7.8) names it identically: §8.4's compare runs before
the verb writes anything, so a refusal is one of the event's outcomes, while
the sidecar moves only in the tail §8.3 places after the DB commit
`spec:§8.3`, `spec:§8.4`. The last two columns are the events **no verb
produces**; without them three of the four states have no in-edge in this
card's vocabulary at all — the same shape E-HOOKS records for activation
(this reference §7.6.1) — and the entry edges into `absent` are stated in
the Creation field above rather than as a column, no verb removing a
sidecar. The four rows are this reference §3's declared states in order:
`matching`, `mismatched-but-regeneration-equal`, `mismatched-and-differing`,
`absent`, and the new cells name their targets by those names.

**One list is declared beneath this table** and is part of coverage
derivation per this reference §2: the divergence refusal's normative
content — both recoveries, the test that selects between them, and the
two-writer stop. **One further declaration sits immediately below, in this
preamble** and is part of the same derivation: the dump-presence
dimension, which §8.4's two pre-arms add to every cell in the table.

**The dump-presence dimension, declared rather than tabulated.** §8.4
(rev 3.56, amendment `divergence-refusals-state-both-directions`) states
two arms that are tested **before** the regenerate-and-compare, in this
order: (1) an **absent sidecar refuses outright** — it never falls through
to the compare, "because without the anchor the compare cannot distinguish
crash residue from external change"; (2) an **absent tracked dump** is its
own distinct refusal, whose recovery re-derives the dump from the database
(`strk dump`); when both artifacts are missing, the sidecar arm
wins. The rows below are the sidecar's four states and the second
dimension is tracked-dump presence; rather than double the table, this
declaration governs every cell in it — a cell reading "regenerate and
compare" presupposes a tracked dump, and where there is none, arm (2)
decides instead. Whether the shipped refusal texts match these sentences
was the code question task **#132** carried, and the alignment landed
(hardening batch B5-L6): all three divergence refusals name **both**
recovery directions and the selecting test, from the two shared texts
`divergenceRecoveries` and `divergenceSelectingTest`.

| From \ Event | a write verb starts | `prime` | `dump` | `load` | `load --force` | a migration completes | `git pull` / checkout / hand edit of the tracked dump | crash between a dump write and the sidecar update | Provenance |
|---|---|---|---|---|---|---|---|---|---|
| sidecar **matches** the tracked dump | no external change is found, so the verb proceeds; its dump-regeneration tail rewrites the sidecar, `→ matching`. A DB `user_version` ahead of the tracked dump's header version is **a database ahead of its dump** — what a `load` of an older dump leaves and what a crash between the DB swap and its re-dump leaves, two states no marker tells apart (§8.4, amendment `schema-migration-is-honest-and-self-describing`) — which every verb but `migrate` refuses `needs-migration`, and `migrate` re-dumps (amendment `a-schema-bump-is-an-explicit-act`) | reports `"dump_divergence": false`; read-only, so the triple stands | re-serializes and rewrites the sidecar, `→ matching` | refuses — plain `load` "builds the DB when none exists and refuses any existing one" — and the triple stands; §11.1 states the refusal with **no exit code and no JSON code**, which is the second half of `SS-28` | discards local DB state, **announcing the discard only after every §8.5 gate has passed, immediately before it replaces the database**; the sidecar then records the loaded dump, `→ matching`. **Conditional on the dump parsing**, in this cell and the three below it: §8.5's gates — byte-equal DDL, the statement grammar, the `meta` required-rows / closed-key / value checks, the pre-rename battery — all refuse **before** any discard, and the rebuild lands by atomic rename, so a dump this door rejects leaves the local database exactly where it was `spec:§8.5` | re-serializes with the current serializer, then updates the sidecar, `→ matching` | `→ mismatched-and-differing` — the tracked file moved while neither the sidecar nor the database did, so the regenerate-and-compare finds bytes that differ; this is the "external change (covering crash-*plus*-pull too)" arm | `→ mismatched-but-regeneration-equal` — the tail writes dump and `STATE.md` **before** the sidecar hash, so an interruption in that window leaves a tracked dump the database still regenerates byte-for-byte | spec:§8.3, §8.4, §11.1 |
| sidecar **does not match**, regeneration from the DB **equals** the tracked file | crash residue between dump write and sidecar update: the verb **heals the sidecar and proceeds**, `→ matching` | same comparison, read-only; the triple stands | re-serializes and rewrites the sidecar, `→ matching` | refuses (a DB exists), as above; the refusal's exit code and JSON code are unstated (`SS-28`) | discards local DB state once the dump parses (row 1); the sidecar then records the loaded dump, `→ matching` | the arm the migration consults is the **sidecar arm alone**, snapshotted before the swap — it cannot tell crash residue from an external change, having no old-version serializer to regenerate with — so the migration stays **DB-side only** and the triple stands | `→ mismatched-and-differing` — the arriving dump is no longer what the database regenerates, which is precisely the compound §8.4 names, crash plus pull | stays here — a second interruption in the same window leaves the same pair of artifacts unequal in the same direction, and the state is defined by that comparison rather than by how often it was reached | spec:§8.3, §8.4, §8.6, §11.1 |
| sidecar **does not match**, regeneration **differs** | the tracked dump changed under us (a `git pull`, a checkout) and writing would clobber it, so the verb **refuses**, naming **both** recoveries and the test that selects between them; the triple stands | reports `"dump_divergence": true` so a session starts knowing; read-only and safe while diverged | the sanctioned recovery for the **local-DB-is-good** direction: re-derives the dump from the database and rewrites the sidecar, `→ matching`. Which direction holds is the operator's call, not the verb's | refuses (a DB exists), as above; code and exit `SS-28` | discards local DB state once the dump parses (row 1) — **total loss if the local DB was the good side**; the sidecar then records the loaded dump, `→ matching` | the migration completes **DB-side only** and does **not** write the dump: "nothing may overwrite a pulled dump before the divergence is reconciled"; the triple stands | stays here — a further external rewrite still leaves the tracked file differing from what the database regenerates | `→ mismatched-but-regeneration-equal` — a write verb refuses in this state before writing, so the only producer that reaches a dump write here is the sanctioned recovery `dump`; interrupted after the dump and before the sidecar hash, it leaves a tracked file the database regenerates equal, which is this table's second row by definition | spec:§8.3, §8.4, §8.6, §11.1 |
| sidecar **absent** | treated as divergent (safe default) — and it **refuses outright rather than falling through** to the regenerate-and-compare, which was revision 1's reading and contradicted invariant 4(a) on this same card: without the anchor the compare cannot tell crash residue from external change, so there is nothing for it to decide. A write verb reaches this arm only where a database exists (plain `load` refusing any existing one — §11.1), so the recovery the refusal names is the same two-direction choice as the external-change refusal, never a bare "run `load`" `spec:§8.4` (rev 3.56); the message alignment landed (task **#132**) | treated as divergent | re-serializes and writes the sidecar, `→ matching` | on a fresh clone — no DB — this is `load`'s own path: it builds the database and writes the sidecar, `→ matching`; where a DB already exists, plain `load` refuses and the triple stands, code and exit `SS-28` | discards local DB state once the dump parses (row 1); the sidecar then records the loaded dump, `→ matching` | the sidecar arm finds no match, so the migration stays **DB-side only** and the triple stands | stays absent — what is missing is the sidecar, and an absent sidecar is treated as divergent whatever the tracked dump does | stays absent — the step that did not run is the one that would have created it | spec:§8.3, §8.4, §8.5, §8.6, §11.1 |

The refusal's content is normative. Divergence "has **two directions**, and
they call for opposite, irreversible moves": if the tracked dump is the good
side (another machine's newer state arrived by a `git pull`), the recovery
is `load --force` then re-applying unsynced local writes through verbs; if
the **local database** is the good side (the working-tree dump was clobbered
by a checkout, a merge resolution or a hand edit), the recovery discards
nothing — `strk dump`, then `strk verify` (whose R1 names its
own repair when `STATE.md` was clobbered alongside), then the bookkeeping
commit that stages the tracked pair — and the recovery is not complete
before that commit lands: "until that lands, the divergence is unresolved
on the git side" `spec:§8.4`. The selecting test needs no
new surface: `git log -1 --stat -- .selftracked/dump.sql` and `git status
--short .selftracked/dump.sql` say whether the tracked dump moved because
another commit arrived or because this working tree changed it, and `prime`
says what the database holds; **"the good side is the one holding work that
exists nowhere else"** `spec:§8.4`. The choice is the operator's
deliberately: "a legitimate `load --force` discards rows on purpose, so no
row-count comparison can decide it, and the measured defect was never a
wrong recovery but a reader who was never told a decision existed"
`spec:§8.4`. When both sides hold unique work, that is the two-writer
accident, and the recipe stops there rather than presenting either branch as
safe `spec:§8.4`.

True two-writer accidents surface as textual merge conflicts in `dump.sql`
or duplicate-PK `load` failures — "loud by construction; no auto-merge
driver is shipped, deliberately" `spec:§8.4`. Neither of the two refusals
this card meets carries a stated exit code or JSON code — the §8.4
divergence refusal, and plain `load`'s refusal of an existing database —
and §6.1's classes place both at exit 1 by inference only
`spec-silent: inferred, needs ratification` (`SS-28`).

> **Not to be confused.** The two divergence directions are not two
> phrasings of one recovery — they are **opposite** recoveries, and each
> is irreversible on its own. `load --force` replaces the local database
> with the tracked dump; `dump` replaces the tracked dump from the local
> database. Running the wrong one is total loss in exactly one direction:
> "`load --force` on a good database destroys every unsynced local write".
> The sidecar cannot decide which, and neither can a row count — "a
> legitimate `load --force` discards rows on purpose". The stated rule is
> the only discriminator: **"the good side is the one holding work that
> exists nowhere else"**, and when both sides hold unique work the recipe
> stops rather than presenting either branch as safe `spec:§8.4`.

#### 7.4.2 Observation

`prime.dump_divergence` `spec:§11.1`; the **write-verb sequence's own
sidecar check**, which §6.1 places between the version gate and the
EXCLUSIVE connection and whose outcome is the refusal itself `spec:§6.1`,
`spec:§8.4`. `verify`'s R1 is **not** a reader of this file: R1 compares
the dump against its regeneration and `STATE.md` against its render, with
no sidecar input, so in the one state only the sidecar reveals — this
card's row 2, mismatched but regeneration-equal — R1 is green by
construction `spec:§7`. One further reader sits outside the verb surface: the
generated **post-commit hook** compares the just-committed `dump.sql` blob
against the sidecar hash, and a mismatch right after a commit means the
commit carried a stale dump — the signature of a bypassed pre-commit, and
"the only in-repo trace such a bypass leaves" `spec:§9`.

### 7.5 E-SKIP — Gate-skip marker

1. **Identity** — the file `.selftracked/skip-pending`, gitignored,
   transient `spec:§9`.
2. **Purpose** — record that selftracked's own commit gate was bypassed,
   without writing to the database mid-commit `spec:§6.2`.
3. **Attributes & constraints** — presence is the whole payload; the
   `gate-skip` **event** it later becomes "has no entity at all, so it
   carries a fixed instance token and records its moment in detail"
   `spec:§5.9`.
4. **Invariants** — the bypass set has **three** members, not two.
   (a) `STRK_SKIP=1` bypasses **only** selftracked's own gate and
   still writes the marker; the incumbent hook's own skip conventions are
   untouched `spec:§9`; (b) `git commit -n` skips
   the whole hook chain and writes **no** marker — the post-commit
   warn-only backstop (comparing the just-committed `dump.sql` blob against
   the sidecar) "is the only in-repo trace such a bypass leaves"
   `spec:§9`; (c) an **absent binary**: the generated pre-commit's first
   branch is `command -v strk` and, when it fails, the script
   prints one stderr line — "binary not installed — gate skipped (install
   to enable)" — and **exits 0**. No gate runs and no marker is written,
   which is the state every adopter is in before installing the binary
   `spec:§9`; (d) honest limit: the marker is **per-machine**, so "a skip
   followed by *nothing* is visible only on the machine that skipped"
   `spec:§6.2`.
5. **Creation** — `gate skip-mark`, called by the pre-commit skip path; if
   the call fails the hook prints `strk: WARNING could not record
   skip marker` and still exits 0 `spec:§6.2`, `spec:§9`.
6. **Deletion** — by conversion (below); no other remover is stated
   `spec:§6.2`.
7. **Lifetime** — from the skipped commit until the next write verb or
   `load` converts it; a `load` of a dump at an older schema leaves it
   pending for the next write verb after `migrate` `spec:§6.2`.

#### 7.5.1 State transitions

The last two columns are the two marker-free bypasses of invariant 4:
a commit with `-n`, which skips the whole chain, and a commit made while
the **binary is absent**, where the generated pre-commit's first branch
exits 0 before any gate. Neither is an event a verb produces; both are
declared here per this reference §2.

| From \ Event | `gate skip-mark` | the next **write** verb | `load` | `verify` / `verify --fast` | a commit with `-n` | a commit with the binary absent | Provenance |
|---|---|---|---|---|---|---|---|
| absent | `→ pending` | no marker to convert | no marker to convert | silent | stays absent — the whole hook chain is skipped, so no marker is written | stays absent — the hook runs but its first branch exits 0 before the skip path, so no marker is written and no gate runs | spec:§6.2, §9 |
| pending | a repeat whose effect already holds — the marker is present and presence is the whole payload; `SS-35` | `→ absent`, converting the marker into a `gate-skip` events row | `→ absent`, same conversion — `load` "is what runs after a divergence" (`T-9` on whether plain `load` can run in that state); a `load` of a dump at an older schema leaves it pending for the next write verb after `migrate`. The conversion is a **write**, and its tail regenerates the derived pair, `STATE.md` included: so on this row `load` moves the `STATE.md` half, which §8.5's step list — silent about `STATE.md` — does not by itself predict (this reference §7.8) | **R15 advisory**: reports the pending marker, in the fast partition too, so the commit boundary sees it; advisory findings never affect the exit code | stays pending | stays pending — nothing in that branch converts or removes a marker | spec:§5.9, §6.2, §7, §9 |

#### 7.5.2 Observation

`verify` R15, including `--fast`; and `--quiet`, whose one stderr line
names the advisory rules and not their instances — printed **when the run
is red-free but advisory findings exist**, which is the precondition §7
states and not an unconditional line `spec:§7`.

### 7.6 E-HOOKS — Generated git hooks and their activation

1. **Identity** — the tracked directory `.selftracked/hooks/`, holding the
   generated `pre-commit` and `post-commit` `spec:§9`.
2. **Purpose** — make the conventions executable at the commit boundary:
   the pre-commit runs `verify --fast --quiet`, refreshes and stages the
   dump/`STATE.md` pair, and prints the stale advisory; the post-commit
   warns about untraced commits — a commit touching
   `meta.production_globs` paths with neither `#NN` nor an epic slug in its
   message, that configuration key being the warning's whole input — and
   about a commit that carried a stale dump `spec:§9`.
3. **Attributes & constraints** — POSIX `sh`; v0 targets POSIX
   environments (on Windows they run under Git-for-Windows' sh; the *dump
   determinism* CI matrix includes Windows while the hook scripts are
   exercised on POSIX runners — a stated limitation) `spec:§9`. The
   generated pre-commit's **first branch precedes every rc path**:
   `command -v strk` failing prints one stderr line — "binary not
   installed — gate skipped (install to enable)" — and **exits 0**, so
   with the hooks activated but the binary absent the commit succeeds, no
   gate runs, and no R15 marker is written. Past that branch the rc triage
   is normative: `rc = 1` is RED and refuses the
   commit; any other non-zero rc is "verify did not complete … not a
   verify RED (STRK_SKIP=1 skips the whole gate, recorded)" and also
   refuses; a failed `dump`, `state` or `git
   add` aborts the commit `spec:§9`.
4. **Invariants** — (a) activation is a **per-machine, informed** step —
   "repo-tracked hooks execute on your machine — enable only on repos you
   trust" `spec:§9`, `spec:§14`; (b) `init` prints the takeover command
   **only** when `core.hooksPath` is unset and the incumbent hook location
   is empty; otherwise it prints a **chaining recipe covering both hooks**,
   because "blindly repointing hooksPath would silently disable the host
   project's existing gates" `spec:§9`; (c) the chained pre-commit line
   propagates the exit status (`… || exit $?`) — "without propagation a RED
   verify degrades to advisory" — and the post-commit line goes **at the
   top** of the incumbent, being warn-only and skippable by the incumbent's
   own early `exit` paths if appended at the bottom `spec:§9`; (d) both
   printed lines are **existence-guarded**, because they live in the host's
   hook and outlive the installation: after abandonment an unguarded line
   fails with 127 and blocks every commit in the host repository until a
   human edits its hook; the guard treats a present-but-non-executable hook
   as absent, "the semantics git itself applies to hooks" `spec:§9`;
   (e) the recipe mandates **subprocess execution, never `source`**, since
   the generated scripts contain internal `exit` statements that would
   otherwise terminate the incumbent hook `spec:§9`; (f) for **this
   repository only**, the tracked pair is on the installed-copy drift
   step's list and §9's verbatim `pre-commit` block is compared with the
   same template by the **spec-fence step**, so three of that script's
   four copies — template, golden, installed copy and specification
   block — are held equal by machines rather than by a session's
   attention; the recovery for a drifted installed hook is re-running
   `init`, which rewrites the directory unconditionally, while the
   specification's block and the template are reconciled deliberately
   `spec:§9`, `spec:§16` (amendment `the-hook-copies-are-gated`, spec rev
   3.118, task **#199**).
5. **Creation** — `init` generates the pair `spec:§9`.
6. **Deletion** — abandonment is deleting the directory; the guards are
   what make that safe for the host repository `spec:§9`, `spec:§16`.
7. **Lifetime** — tracked, so the files travel with the repository; the
   **activation** does not — it is per-machine and per-clone `spec:§9`.

Activation is the state, and R11 is its only reader. R11 resolves the
**effective hook location** (`core.hooksPath` when set, else `.git/hooks`)
and requires it either to be `.selftracked/hooks` or to contain a hook file
referencing its `.selftracked/hooks/` counterpart `spec:§7`. **The first
clause now carries an existence-and-mode condition** (rev 3.48,
security-class amendment `r11-requires-the-location-to-exist`): "being"
`.selftracked/hooks` means **resolving** — against the repository root,
wherever `verify` runs — to a directory that holds the generated
pre-commit and post-commit as **executable** files, "never matching the
path string"; a location that does not exist, exists without a hook file,
or holds one git would not run is reported per hook exactly like an
unchained one, the warning naming what is missing. Revision 1 read the
clause as satisfiable by name and filed the consequence as `SS-31` shape
(b); that reading was the code's, and the code's is a fail-open hole —
a dangling `core.hooksPath` "is the exact condition this rule exists to
warn about and must never satisfy it by name". The check, its
repository-root-relative comparison and its four red fixtures landed by
task **#126**, so the binary now reports the dangling location per hook
`spec:§7 R11`; the silence those two audits met is what their marks
record `audit:first-pass §2.2 (F-2)`, `audit:second-pass §2.2`.

**The chaining clause now carries the same mode condition** (rev 3.69,
security-class amendment `chaining-clause-requires-executability`): a hook
file at the effective location chains its `.selftracked/hooks/`
counterpart only if it is itself a file git would run — an executable bit
— and a wrapper referencing the counterpart without one is reported per
hook exactly like an unchained one, the warning naming the missing mode.
The variant table gains a fifth existence-and-mode row for it. **The
enforcement landed** (task **#157**, hardening batch B5-L6):
`hookFinding`'s chaining branch tests the executable bit after the
textual match and returns the same `notExecutable` warning the first
clause returns, so an incumbent location holding two non-executable
chaining wrappers is now reported per hook exactly like an unchained one.
Until it landed the branch asked only whether the file referenced its
counterpart, never the mode, and returned zero findings while git ran
neither — the fail-open state the rule exists to close, pinned as that
day's silence by the test design's `TC-HOOKS-49`, which the landing
re-pinned on `spec:§7 R11`.

#### 7.6.1 State transitions — activation

**No cell below carries a `→ X`, and that is the finding, not an
omission.** Every event in this card's vocabulary either reads the state
(R11), runs against it (a commit), or offers the operator a recipe without
performing it: `init` **prints** the takeover command or the two chaining
lines and edits no hook of the host's `spec:§9`. What moves activation is
an act outside the verb set entirely — running that takeover command,
setting or clearing `core.hooksPath`, hand-editing an incumbent hook,
deleting the generated pair or making it non-executable (which the guards
treat as absent, "the semantics git itself applies to hooks") `spec:§9`.
The state space is therefore real and this document's event vocabulary
cannot reach it, which is what this reference §3's `Stateful` cell records.
Two of the four columns are events no verb produces — a commit, and the
deletion of `.selftracked/` — declared per this reference §2. The other
two are verbs that touch activation without moving it: R11 only reads it,
and `init` re-run only prints a recipe.

The row set follows §7's own enumeration rather than the Cartesian
product. R11 evaluates the condition "**for each of** pre-commit and
post-commit" and then enumerates the states it covers as "unset,
set-but-unchained, and pre-commit-chained-but-post-commit-not" — an
asymmetric list. The mirror-image state, **post-commit chained and
pre-commit not**, is reachable and R11 warns on it per-hook by the
same for-each clause; it has no row of its own because §7 gives it no
separate treatment, and its cells would restate the pre-commit-only row
with the two hooks exchanged `spec:§7 R11`.

**One list is declared beneath this table** and is part of coverage
derivation per this reference §2: R11's detection contract — its two
fixtured failure directions and the one residual stated instead of
fixtured.

| From \ Event | R11 (`verify`, full runs only) | a commit | `init` re-run | `.selftracked/` deleted | Provenance |
|---|---|---|---|---|---|
| hooksPath points at `.selftracked/hooks` | silent for both hooks | the generated gate runs — subject to the script's first branch, which exits 0 with a stderr line when the binary is absent (this reference §7.5) | prints no takeover command — §9 states the non-printing condition as a **disjunction**, "if `core.hooksPath` is already set, **or** the incumbent hook location is non-empty", and here the first disjunct holds | `core.hooksPath` still names a directory that no longer exists: **no gate runs for the host's commits, and R11 must warn** — the location satisfies the rule only by resolving to a directory holding both hooks as executable files (rev 3.48), so this state is reported per hook exactly like an unchained one. `SS-31` shape (b) is withdrawn on that sentence, and the rule the binary applies is the amended one: the lexical comparison that stayed silent here was the fail-open hole task **#126** closed | spec:§7, §9 |
| incumbent location, both hooks chained (references outside a comment) | silent | incumbent runs, chained lines invoke the generated pair — again subject to the absent-binary branch | prints no takeover command — the second disjunct holds, the incumbent hook location being non-empty | the existence guards make both printed lines no-ops, which is exactly the abandonment case they were added for `spec:§9` | spec:§7, §9 |
| incumbent location, pre-commit chained, post-commit not | **warns**, naming each unchained hook — this exact state is one R11 covers, and the same per-hook evaluation covers its mirror image | the pre-commit gate runs, subject to the absent-binary branch; the post-commit warnings never fire | as above | as above | spec:§7, §9 |
| incumbent location, neither chained (or hooksPath unset) | warns, naming each unchained hook | no selftracked gate runs at all | as above where the location is non-empty; where **neither** disjunct holds — `core.hooksPath` unset and the incumbent location empty — the takeover command is printed | as above | spec:§7, §9 |
| a reference present **only inside a comment** | **warns** — "a reference counts as chained only when it appears OUTSIDE a comment": neither a line starting with `#` nor a reference after an inline `#` on a live line qualifies | no gate runs | as above | as above | spec:§7, §9 |

R11 is **advisory** and best-effort textual detection; both failure
directions ship fixtures (a matcher blind to an accepted spelling fails open
in exactly the state it exists to warn about; an over-eager matcher
false-positives on mere mentions), and one residual is stated rather than
fixtured: a quoted `#` inside a live string before the real reference can
defeat naive after-`#` stripping `spec:§7`.

R11's own precondition is a resolvable hook location, and this document
meets two shapes in which there is none. They no longer share an answer.
The one above — a `core.hooksPath` still naming `.selftracked/hooks`
after the directory was deleted — is **answered by §7 R11 itself** as of
rev 3.48: it must warn, per hook, naming what is missing. The other is a
repository with **no `.git` at all** — the effective location is
`core.hooksPath` when set, else `.git/hooks`, and where neither exists
R11 has nothing to resolve; nothing in §7 or §9 says what it reports
there, and the state is reachable, `init` resolving `.selftracked/`
against the working directory without requiring a git repository. That
shape is still `SS-31`, now narrowed to it alone, and the first-pass
audit records the code's answer as a ratification candidate: not a
per-rule advisory at all but an **environment refusal** — R5's
precondition error, which R11 shares, aborts the whole `verify` run,
`{"code":"error"}`, exit 2, the §6.1 environment class
`audit:first-pass §2.3 (F-3)`.

#### 7.6.2 Observation

R11 in full `verify` runs only: `--fast` skips it as filesystem/git-bound
`spec:§7`.

### 7.7 E-SCAFFOLD — The instance scaffold: the seeded roots and the ignore file

1. **Identity** — what `init` writes inside the instance beside the
   database, the derived pair and the hooks: the **seeded class roots**
   under `.selftracked/` (the five of this reference §6.3's seed), each
   holding an empty `.gitkeep`, and the **instance's ignore file**,
   `.selftracked/.gitignore` `spec:§9`. "`init` writes inside
   `.selftracked/` and nothing else" `spec:§9`. Three things it also
   writes there have cards of their own: `STATE.md` and `dump.sql` are
   derived views (this reference §7.8), and the generated hook pair is
   E-HOOKS's file set (this reference §7.6). **What this card no longer
   holds** (Revision 50): the documents the pre-plugin `init` generated
   into the adopter's root. The agent contract, the skills, the rule text
   and the settings fragment ship in the plugin and "are no longer written
   by any verb"; the class-contract READMEs and the ADR `_template.md` "are
   no longer written by `init`: they are offered at the layout stage"; the
   instruction host's file and the settings entry are the instruction and
   settings stages' `spec:§9`. None of them is modelled by this reference —
   the owner's ruling recorded on task **#427** — so no field, state or
   invariant below speaks of them.
2. **Purpose** — the roots exist so that a fresh `init` leaves `verify`
   green: "R2 wants every dictionary root to exist, and the instance is
   `init`'s own namespace". The `.gitkeep` is what carries a root to a
   clone: "the `.gitkeep`, once committed, is what keeps a clone green on
   the same rule, since git tracks no empty directory" `spec:§9`. The
   ignore file keeps what the tool must hide out of git without touching a
   file of the adopter's: "The repository-root `.gitignore` is the
   adopter's file: `init` neither reads nor writes it" `spec:§9`.
3. **Attributes & constraints** — the ignore file is "tracked, written
   whole by every `init` that proceeds, as the hooks are, and merged into
   nothing", its patterns "anchored to the instance directory
   (`/db.sqlite*`, `/journal/`)" `spec:§9`. A keeper is an empty file. The
   roots are directories and have no template; the ignore file has one.
4. **Invariants** — (a) **what a re-run rewrites and what it leaves.**
   `init --force` is defined (`SS-30`, `T-12` both withdrawn): on a clone
   (tracked dump present, no local database) it refuses exactly as plain
   `init` does — "the flag does not bypass the clone door, `load` is that
   door" — and on an existing tracker, where plain `init` refuses `exists`,
   it proceeds by opening the database **read-only** and regenerating only
   the derived pair, the sidecar and the instance's own generated files,
   writing and dropping no entity row `spec:§9` (rev 3.47, amendment
   `init-force-is-defined`). The two members of this card sit on opposite
   sides of that sentence. **The ignore file is rewritten**, with the hook
   scripts: "`.selftracked/hooks/` and `.selftracked/.gitignore` are
   rewritten unconditionally on any `init` run that proceeds", so "a local
   edit to a generated hook or to the ignore file does not survive
   `--force`" `spec:§9`. **The roots are not re-seeded**: "`init --force`
   on an existing tracker creates neither a root nor a `.gitkeep`"
   `spec:§9`. The never-overwrite rule the pre-plugin card stated here is
   now the adoption stages', over the documents they write, and no part of
   this card `spec:§9`. In the externally-diverged state (§8.4) `--force`
   regenerates the pair from the local database, the
   **local-DB-is-good** recovery direction performed explicitly by an
   operator rather than silently by a hook `spec:§9`;
   `audit:first-pass §2.2 (F-1)`, `audit:second-pass §2.2`; (b) a fresh
   `init` leaves `verify` green by construction, every seeded root being
   created, and a clone of a repository whose keepers were committed is
   green on R2 as well `spec:§5.2`, `spec:§9`; (c) for **this repository only**, the **installed-copy drift
   step** of `make gates` compares neither member of this card. Its pair
   list is **data** and holds two pairs, the tracked `.selftracked/hooks/`
   pre-commit and post-commit against their template counterparts —
   **E-HOOKS's file set** (this reference §7.6); "the contract, the skill
   and the rule rows left the list with amendment
   `the-tracker-arrives-as-a-plugin`". The step "names what it does not
   compare and why, `.selftracked/.gitignore` by name": "the one installed
   file left unguarded is the instance's ignore file, written whole from
   its template, whose content §7's R18 judges on every full `verify` and
   on this battery's tracked-tracker step, so a byte guard here would be a
   second gate over one fact" `spec:§16`. The scoping matters and revision
   1 elided it: the drift comparison is **one step inside `make gates`**,
   not that target's content — §16 places it there deliberately ("it runs
   inside `gates`, not as a separate ritual — a check nobody is obliged to
   run is not a gate"), beside build/vet/test, the red-fixture battery per
   V-rule and schema gate, the lint and vulnerability gates and the
   testscript e2e suite. So a green `make gates` asserts more than
   drift-freedom, and a red one need not be drift `spec:§16`;
   (d) for a tracker that
   **recorded** `adopt.gitignore = merged`, R18 requires the ignore file to
   carry "every entry of the template, each as a whole line exactly as the
   template writes it", and "no negation line"; "R18 reads this file's
   lines and not git's verdict, so a database file git already tracks, or
   one added with `git add -f`, is a stated ceiling and goes undetected"
   `spec:§7`. `init` seeds the `adopt.*` keys empty, so on a tracker no
   adoption stage recorded a choice for, R18 does not fire on this file
   `spec:§9`.
5. **Creation** — `init` `spec:§9`.
6. **Deletion** — not a verb's job.
7. **Lifetime** — tracked: the keepers once committed, the ignore file
   always. The ignore file is brought back to its template by any `init`
   run that proceeds; a root that was deleted is not brought back by
   `init --force` `spec:§9`.

#### 7.7.1 State transitions

**The states are per member, not per card.** Identity (field 1) fixes this
entity as a *set* — five roots and one file — and each member carries its
own position independently. A row below therefore reads "for a member of
the set in this state", never "for the card as a whole".

**The three states apply only to the member that has a template**, the
ignore file. The seeded roots have no template counterpart at all — a
directory is not compared byte-for-byte against anything — so for them the
space collapses to present or absent, and the `identical` / `drifted`
distinction does not arise `spec:§9`, `spec:§16`. Their two rows are stated
here rather than in the table: an absent root becomes present on a fresh
`init` and **stays absent under `init --force`**, which "creates neither a
root nor a `.gitkeep`"; a present root is untouched by `init --force` and
by an `init` that refuses (what a plain `init` that proceeds does over a
seeded directory already there is not stated); and a root
is absent in a clone unless a tracked file — the committed keeper, or
anything else filed under it — carries it there `spec:§9`.

The `make gates` column is scoped to **one step** of that target, the
installed-copy drift step (field 4(c)), and that step compares **no member
of this card**: its pair list names the two tracked hooks, which are
**E-HOOKS's file set** (this reference §7.6) reached by the step, and it
names the ignore file as the install it does not compare `spec:§16`. The
column is kept, and each of its cells states two things: what the step
does for a **pair-list member** in that row's state — the coordinate the
test design's drift-step rows target — and what it does for this card's
file, which is nothing.

Three of the five columns are events **no verb produces** — a hand edit, a
template edit upstream, and `make gates`, which is a repository command
rather than a verb — declared here per this reference §2.

| From \ Event | `init` | `init --force` | a hand edit | a template edit upstream | `make gates` — its **installed-copy drift step** (this repository; the pair list is E-HOOKS's tracked hook pair; each cell states the step's conduct for a pair-list member and for this card's file) | Provenance |
|---|---|---|---|---|---|---|
| absent | `→ present` (written whole from the template) wherever plain `init` proceeds, which is a repository with no tracker; on an existing tracker it refuses `exists` and on a clone it refuses, and the file stays absent | `→ present` on an existing tracker — the ignore file is written whole on any `init` run that proceeds; the flag's own semantics are stated (`SS-30`, `T-12` withdrawn — field 4(a)), and it refuses outright on a clone | `n/a` — a hand edit needs a file to edit; creating one by hand is not `init`'s path and lands in one of the rows below | `n/a` — a template edit changes the template, which this row's installed copy does not have | a pair-list member (E-HOOKS's hook pair): what a byte-for-byte comparison does when one side is **missing** is not stated — §16 states the comparison, the pair list and the red fixture, and none of them covers an absent installed copy — `SS-44`; this card's file: not compared, absent or present, and named as such | spec:§9, §16 |
| present, identical to its template | untouched where plain `init` refuses (an existing tracker, a clone); where it proceeds the file is written whole and is identical afterwards | **rewritten whole, and so still identical** — the ignore file and the hook pair are the stated exception to leaving a present file alone (field 4(a)) | `→ drifted` | `→ drifted` (the installed copy stands still until the next `init` run that proceeds) | a pair-list member: the step exits 0; this card's file: not compared, so it never moves the step's exit | spec:§9, §16 |
| present, drifted from its template | untouched where plain `init` refuses; where it proceeds, `→ identical` | `→ identical` — rewritten whole from the template: "a local edit … to the ignore file does not survive `--force`" | stays drifted | stays drifted | a pair-list member: the step **fails**, byte-for-byte, naming the pair; this card's file: not compared and named as such — its drift is R18's to report only where `adopt.gitignore = merged` is recorded, in full `verify` and in `--install`, and only as far as a template entry's whole line is gone or a line beginning with `!` was added (field 4(d)) | spec:§7, §9, §16 |

#### 7.7.2 Observation

`verify`, for both members. R2 requires every path root to exist, so
`verify` goes red on a deleted seeded root — and on a clone that never
received its keeper — and R3 follows for any artifact filed under it
`spec:§7`; that is also why invariant (b)'s "fresh `init` leaves `verify`
green" is a claim about this card and not only about the database. R18
reads the ignore file's lines against the template's entries where
`adopt.gitignore = merged` is recorded, in full `verify` and in `--install`
(field 4(d)) `spec:§7`. `make gates`
for this repository observes neither member: its drift step names the
ignore file as not compared (field 4(c)) `spec:§16`. No `--json` surface
prints the ignore file or a keeper.

### 7.8 Derived artifacts: `dump.sql` and `STATE.md`

Not entities (this reference §4), but they have freshness states a later
audit will want modeled, and those states belong to the **pair**, not to
either file. The pair has no `E-` id for that reason, so its table needs a
label of its own: a cell below is cited as **`PAIR / <row> × <event>`**,
the form this reference §14 records beside the `E-<NAME>` one.

**Creation.** `init` writes the first render of `STATE.md` and the
**initial `dump.sql`**, alongside the seeded roots, the hooks and the
instance's ignore file. The `STATE.md` half is
enumerated by §9; the dump half is **derived and not enumerated**, from
two statements that leave no other reading: §9 says a fresh `init` leaves
`verify` green, and R1 requires the regenerated dump to byte-equal the
**tracked** `dump.sql` — which a tracker without a tracked dump cannot
satisfy. §8.4's "the sidecar is written by `init`" then has a subject,
that sidecar being the hash of the dump the database produced. §9's prose
list is therefore incomplete, not in conflict; this document filed the
gap as `T-19` and that entry is **withdrawn — answered: §9's green-verify
clause with §7 R1** `spec:§7`, `spec:§8.4`, `spec:§9`. The producers in the
table below maintain the tracked pair from what `init` leaves.

**What the dump's header carries.** One header comment line, and only one:
`schema_version` plus the **tasks/artifacts id high-water** for human
readers — "never events/worklog seq — those change on every verb and would
put the header into every diff" `spec:§8.1`. The consequence for the review
surface is that verbs which **create entities** also bump that line, adding
one more line to the diff `spec:§8.2`.

**The two global invariants of this reference §2.2 bite here**, which is
where that section's forward reference lands. Dates: every row this pair
serializes carries a date the binary generated, no verb having a `--date`
flag, so a diff of the tracked dump never shows a caller-supplied event
date — `import`'s backfill door is the one exception, and its synthesized
timestamps are events-marked `spec:§5`, `spec:§6.2`. Control characters:
the serializer's only escape is single-quote doubling, "control characters
refused at write time", so the refusal sits at the write boundary rather
than here — which is what lets the dump's grammar stay a token-shape
whitelist with no escape machinery for the loader to get wrong
`spec:§8.1`, `spec:§8.5`.

Event vocabulary, eight events across eight columns: a write verb, named
at its **start** as in E-SIDECAR (this reference §7.4.1) — its divergence
check precedes any write and its tail rewrites the pair; `dump`; `state`,
which is a **separate column** because the two verbs' outcomes differ in
the divergence state; the pre-commit hook; `load`; a migration's
re-serialize step; a `git` operation that rewrites the working tree;
`verify`'s R1. One of the eight — a `git` operation that rewrites the
working tree — is produced by neither a verb nor an internal action, and
is declared per this reference §2; the pre-commit hook is a generated
script rather than a verb, and the migration's re-serialize is the
internal action that rule admits.

| From \ Event | a write verb starts | `dump` | `state` | pre-commit hook | `load` | migration re-serialize | `git pull` / checkout / hand edit | R1 | Provenance |
|---|---|---|---|---|---|---|---|---|---|
| fresh (both equal their regeneration) | stays fresh — the tail regenerates `dump.sql` **and** `STATE.md`, then updates the sidecar | the dump half is rewritten identically; whether the verb also re-renders `STATE.md` is `SS-27` | the `STATE.md` half is rewritten identically — "regenerates `STATE.md`" is the verb's whole stated content | regenerates both, stages them, echoes `strk: staged refreshed dump.sql + STATE.md` | plain `load` **refuses wherever a database exists**: it "builds the DB when none exists and refuses any existing one" (code and exit `SS-28`), so the only pair it meets is a fresh clone's, where it builds the DB from the tracked dump and writes the sidecar, making dump ≡ DB by construction. §8.5's step list renders no `STATE.md`, so a `STATE.md` not matching that DB stays unmatched and R1 catches it at the next full `verify`. Against an existing DB the rebuild route is `load --force`. **One qualification**: where a gate-skip marker is pending, `load` converts it into a `gate-skip` events row (this reference §7.5) — a write, whose tail regenerates the pair, `STATE.md` included, so the step list's silence is not the whole story for that case | rewrites the **dump half** — see the note beneath this table; the `STATE.md` half stays where it was (only when §8.4 finds no external change) | `→ externally changed` | green — but **conjunct 2 is gated**: the tracked dump's in-memory round trip "is skipped entirely — parse step included — while any DB-only rule (R6–R9, R12) reports a violation", conjuncts 1 and 3 always running `spec:§7 R1` (rev 3.59, amendment `r1s-second-conjunct-gate-is-stated`). So this cell reads: green on all three where the DB-only rules are clean, and green on two with the third not evaluated where they are not | spec:§6.1, §7, §8.1, §8.3, §8.5, §9, §11.1 |
| stale (a crash between DB commit and the render, or a session's pending writes) | `→ fresh` — "the next write (or pre-commit hook) regenerates them" | the dump half `→ fresh`; the `STATE.md` half moves only if this verb re-renders it, which is `SS-27` | the `STATE.md` half `→ fresh`; the dump half is untouched, `state` regenerating `STATE.md` alone | `→ fresh` — the hook runs both verbs | the same refusal: a pair can only be *stale* where a database exists, and plain `load` refuses any existing one, so neither half moves. `load --force` is what runs here, rebuilding the DB from the tracked dump — the dump half is then equal by construction while the `STATE.md` half is still not rendered by §8.5's step list — except where a pending gate-skip marker makes `load`'s conversion a write, whose tail renders both (row 1) | the version gate reads `user_version`, not the pair's freshness, so a stale pair neither prevents a migration nor triggers one; when one does run, its tail rewrites the **dump half** — **only if** the §8.4 sidecar arm, snapshotted before the swap, finds no external change — leaving the `STATE.md` half stale — so the pair **stays in this row**, the states being properties of the pair and not of either file, where revision 1 had it reach `→ fresh`; otherwise the migration stays DB-side with both halves stale (see the note beneath this table) | `→ externally changed` | **red**, and `verify` "reports a dirty dump" | spec:§7, §8.3, §8.4, §8.5, §8.6, §11.1 |
| externally changed (the divergence case) | refused before any write — see this reference §7.4 | the re-derive recovery §8.4 assigns to the **local-DB-is-good** direction, and the one verb §8.4 has running in this very state; whether it also re-renders `STATE.md` is `SS-27` | stated nowhere: §8.4 states the divergence refusal for a *write verb* and places `state` in neither that class nor `dump`'s recovery class, so whether it runs or refuses here is `SS-49` | the hook **refuses the commit** for this state (amendment `the-hook-refuses-to-overwrite-a-pulled-dump`, spec rev 3.114): past the rc triage and **before** `strk dump` it asks `strk prime --json` — §8.4's comparison read-only, so crash residue is not a false refusal — and on `"dump_divergence":true` it prints the refusal naming both recoveries and saying it chose neither, then exits 1; a `prime` that does not complete takes the rc-triage's "did not complete" class and also exits 1. `verify --fast` still **skips R1**, the one rule comparing the pair against its regeneration, so no red rc arises from the divergence itself — the refusal is the hook's own, not the gate's. `dump`, `state` and `git add` are never reached, so **nothing is written and nothing is staged**, which is why the `To` column still reads *stays externally changed*. The tension `T-21` recorded — the unconditional local-DB-is-good move on a commit made for an unrelated reason — is **resolved** by that refusal; `state`'s own behaviour when invoked directly remains `SS-49`, which the hook no longer reaches in this state. A failure of `dump`, `state` or `git add` still aborts the commit on the non-divergent path | `load --force` is the recovery when the tracked dump is the good side; plain `load` refuses here too, a database existing by definition of this state — the seam `T-9` records, code and exit `SS-28` | the migration stays **DB-side only**, writing neither half: "nothing may overwrite a pulled dump before the divergence is reconciled" | stays externally changed | red | spec:§7, §8.4, §8.6, §9, §11.1 |

**Why the migration's re-serialize is recorded as rewriting the dump half
only — a revision-2 correction.** Revision 1 derived the opposite from
two indirect statements: §8.6 excludes R1 and **R14** from the pre-rename
battery because they "compare **derived files** the re-serialize step
below has not rewritten **yet**" — plural, R14 being the rule over
`STATE.md` — and §8.3 names the write-verb tail's machinery as
"dump+STATE render to temp + atomic rename". Neither statement is about
this step's outputs, and §8.6 does name them, in the only place it
itemizes the tail at all: "re-serialize with the current serializer →
sidecar update". `STATE.md` is not in that sequence, and the second-pass
audit found the implementation writing the dump half alone. The R1/R14
exclusion is explained without it: §8.6 says in the same clause that
"full verify covers the migrated instance at its next invocation", which
is what a `STATE.md` left stale by the migration waits for. So the
derivation is withdrawn and the cells above record the dump half; what
returns the `STATE.md` half to fresh is the next write verb's tail, the
pre-commit hook, or `state` `spec:§8.3`, `spec:§8.6`.

**Every producer of a derived file or a database stages and renames.**
This is one mechanism with three call sites, and it is why an interrupted
run never leaves a half-written artifact behind: a write verb's tail
renders "dump+STATE render to temp + atomic rename, then sidecar hash
update"; `load` "builds the new DB in a temp file and atomically renames
(interrupted builds never land)"; and the §8.6 migration builds "a fresh DB
from DDL(N) in a temp file" and ends with an atomic rename `spec:§8.3`,
`spec:§8.5`, `spec:§8.6`. What crash residue means differs by call site:
for the pair it is staleness, healed by the next write or the hook
`spec:§8.3`; for the migration a **failed rename restores the sentinel
mark to `K`**, so the next `migrate` re-migrates `spec:§8.6`. The staging files
themselves are modeled as mechanism, not entities (this reference §4),
and their naming is now stated rather than open (`SS-43` withdrawn):
**four** producers, not three — `.selftracked/db.sqlite.load-*`
(`load` and the migration rebuild), `.selftracked/dump.sql.tmp-*` (the
dump serializer), `.selftracked/STATE.md.tmp-*` (the state renderer,
whose staging file sits inside the instance and is renamed to `STATE.md`
at its resolved location — amendment `the-ignore-file-lives-in-the-instance`,
so that nothing the tool must hide lies outside `.selftracked/`), and
`.selftracked/instance.salt.tmp-*` (the salt producer, the
call site the prose had not counted). The instance's ignore file is
**required to cover every staging pattern**, "not to catch some by prefix
accident" — the template update landed (task **#133**, hardening batch
B5-L6), two of the four patterns having been outside the shipped ignore
set until it named all four explicitly. A crash orphan
under these names is **inert**: gitignored, read by nothing, swept by no
verb, its removal manual until `gc` ships — safe to ignore because every
producer opens a fresh `CreateTemp` name and none ever re-reads a staging
path `spec:§9` (rev 3.57, amendment `staging-files-are-gitignored`).

Two properties bound how much a reader may infer from a fresh pair.
**State trails git by at most one commit**: the dump refreshed by the last
write of a session rides in the *next* commit, which is why the skill ends
every session with a bookkeeping commit `spec:§8.3`, `spec:§11.3`. And R1
is deliberately **skipped in `--fast`**, because the hook regenerates the
pair immediately afterwards, "so the pair is fresh by construction and the
whole hook still costs one serialization pass" `spec:§7`.

Whether `dump` also rewrites `STATE.md` (the hook invokes `dump` and
`state` separately, while a write verb's tail regenerates both), and
whether `dump --stdout` updates the sidecar, are not stated
`spec-silent: inferred, needs ratification` (`SS-27`, `SS-33`).

### 7.9 E-JOURNAL — Invocation journal

1. **Identity** — the directory `.selftracked/journal/`, gitignored by
   the one anchored pattern `/journal/` in the instance's ignore file,
   and the files in it: one plain day file per UTC day, the gzipped
   archive a closed day becomes, and the claim, lock, temporary, prune
   stamp and drop file the writer keeps beside them `spec:§6.1`,
   `spec:§9`. A day file is identified by its UTC date; a record inside
   it by `inv.id` `spec:§6.1`.
2. **Purpose** — evidence of how the tracker is used: one wide record per
   invocation, refused ones included, written at the dispatcher at the
   process's close; it is neither a tracker row nor a tracked file
   `spec:§6.1`, `spec:§14`.
3. **Attributes & constraints** — a record carries `record_shape` (5 for
   the shape stated, 4, 3 and 2 for the earlier ones, absent for shape 1)
   and eight groups — `inv`, `sess`, `caller`, `corr` (present only with
   a valid inherited trace context), `cmd`, `result`, `state` (absent
   when the call opened no database) and `env`; every field is bounded by
   the schema: positionals and flag values at 200 runes with `clipped`,
   the message at 300, a help topic and `argv` at 40, `argv` present only
   for a `usage` refusal or an unknown verb; `touched` types come from
   the closed set `task` · `story` · `epic` · `path` · `artifact` ·
   `config`; `state.divergence` and `state.stale` appear on `prime`'s
   record alone `spec:§6.1`. The level is derived from the exit and the
   code and never below `INFO` `spec:§6.1`. A record never carries an
   absolute path, an environment variable's value, the instance salt or
   a verb's output; typed values are recorded as typed `spec:§14`.
4. **Invariants** — (a) **fail-open is absolute**: no journal failure
   changes a verb's exit code or output `spec:§6.1`; (b) **an archived
   day is never overwritten**: a close claims the day file under a new
   name first and merges it into the archive as one more gzip member,
   under a lock no verb waits for `spec:§6.1`; (c) an append takes a
   shared lock on the file it opened, retried a bounded number of times
   and never waited on `spec:§6.1`; (d) **two residual losses are
   accepted**: an append that cannot take its lock in time writes
   without it and can lose its line to a close in progress, and without
   advisory locks a close claims and merges unlocked, so lines — up to
   all of a claim's — can be lost `spec:§6.1`; (e) a record the writer
   could not append — past the per-file cap, refused by its open, cut
   short by a failed write — adds one line naming its day to the drop
   file, kept to 1 MiB, past which drops go uncounted; a failure that
   leaves no directory, and the residual losses of (d), go uncounted
   `spec:§6.1`; (f) the `telemetry` verb never migrates: its gate is the
   dump-header comparison alone, and a persisting migration mark does not
   refuse it `spec:§8.6`; (g) hook traffic is marked: the generated git
   hooks and the SessionStart hook export `STRK_CALLER=hook` before their
   first call `spec:§9`.
5. **Creation** — the journal lives at `.selftracked/journal/`, one file
   per UTC day `spec:§6.1`; which call creates the directory and a day's
   file, and what a call does with no tracker in its working directory,
   are not stated `spec-silent: inferred, needs ratification` (`SS-68`).
   Under an off switch `telemetry status` never creates the directory
   `spec:§6.2`.
6. **Deletion** — day files and archives are pruned by age; `telemetry
   clear` deletes the journal files, the drop file among them, after
   naming them `spec:§6.1`, `spec:§6.2`. The age and the per-file cap are
   not stated `spec-silent: inferred, needs ratification` (`SS-67`), nor
   is whether `clear` also resets the persisted switch (`SS-68`).
7. **Lifetime** — a day file lives from its day's first record until a
   later call closes the day; the archive until pruning or `clear`
   `spec:§6.1`.

#### 7.9.1 State transitions — a day file

"Close" is the step a closing call takes on a day that has ended
`spec:§6.1`.

| From \ Event | an invocation on that day (journal on) | an invocation after that day | the per-file cap reached | prune by age | `telemetry clear` | Provenance |
|---|---|---|---|---|---|---|
| absent | `→ open`, the record appended | no file to close | — | — | silent | spec:§6.1 |
| open | stays open, one more record | `→ claimed`, then `→ archived` when the merge completes; a close lock held elsewhere, or a claim another call holds locked, leaves it to a later call | `→ capped` | not stated (`SS-67`) | `→ absent` | spec:§6.1, §6.2 |
| capped | stays capped; the record is dropped and counted in the drop file | as open | — | — | `→ absent` | spec:§6.1, §6.2 |
| claimed | — (an append that starts after the claim opens a new day file) | the next close merges a claim a killed call left behind | — | — | `→ absent` | spec:§6.1 |
| archived | — | a later claim of the same day merges in as one more member; the archive is never overwritten | — | `→ absent` once older than the retention age (`SS-67`) | `→ absent` | spec:§6.1 |

#### 7.9.2 State transitions — the writer switch

| From \ Event | `DO_NOT_TRACK` set non-empty, or `STRK_NO_JOURNAL` set | `telemetry off` | `telemetry on` | Provenance |
|---|---|---|---|---|
| on | off while the variable is set; nothing is written | `→ off`, persisted per machine | stays on | spec:§6.1, §6.2 |
| off (persisted) | stays off | stays off | `→ on` | spec:§6.1, §6.2 |

#### 7.9.3 Observation

`telemetry status` reports whether the writer is enabled and what
disabled it, whether the directory is writable — probed by a zero-length
append at the moment of asking — whether today's file is `capped`, the
records dropped today and since the last `clear`, and the share of
today's `caller=claude` records without a trace span, with a warning
line in one stated case; `telemetry tail` prints recent records as
recorded, filtered, never reading the journal whole, and names a damaged
file on stderr at exit 0; `telemetry path` prints the directory
`spec:§6.2`. No `telemetry` sub writes a tracker row; `on`, `off` and
`clear` write per-machine gitignored state only `spec:§6.2`.

## 8. Orthogonal non-status dimensions

Several dimensions modify behaviour without being lifecycle states. That
they are *independent* axes rather than statuses is **this document's
modeling premise**, stated here once so that no cell has to carry it: to
model them as statuses would multiply the state space and hide the
independence. The premise is not itself a specification claim, and the
last column keeps to what the specification says — where a section states
how a dimension interacts with a status machine, the cell states it and
anchors it; where no section does, the cell says that instead of
converting the premise into an assertion.
The second column names the **carrier** rather than an owning entity,
because these rows carry statuses, flags, values and event-derived facts,
and not all of them are columns on the entity named.

| Dimension | Carrier | Domain | What it modifies | Interaction with the status machine | Provenance |
|---|---|---|---|---|---|
| `parked` | E-TASK | free text; non-empty = deferred with this reason | removes the task from `ready` **and** from `prime`'s triage queue, keeping its status | constrained by CHECK to OPEN and NEEDS-TRIAGE only; **any status transition clears it automatically**, events-logged, so parking never outlives triage or completion | spec:§5.5, §6.2 |
| `blocked` (the reason text) | E-STORY | free text | the DoR gate: "a story starts only with an empty `blocked` field" | CHECK forbids `IN-PROGRESS` with non-empty `blocked`; `story block` writes the column — §11.2 is where that is stated, as the "story-side pair" whose reason text lands in `stories.blocked` — while moving the status to BLOCKED; whether `unblock` clears it is `SS-5`, and whether it can be non-empty while the status is not BLOCKED is `SS-32` | spec:§2, §5.7, §6.2, §11.2 |
| `archived` | E-ART | 0/1 | R3 stops checking existence; R13 stops counting the artifact as a home; `link archive` of a **live home** warns and requires `--force` | an archived artifact stays linked and stays listed, marked `(role, archived)`. No section states how the flag interacts with any work item's **status**, and the cell says so rather than asserting independence: what is stated is the interaction with `role='home'` and with the two rules above | spec:§5.8, §6.2, §7 |
| `ephemeral` | E-PATH (the dictionary row, keyed `(class, scope)`) | 0/1 | links under that row are **existence-exempt** at write time; `stale` ignores them; a future `gc` sweeps them, excluding non-ephemeral roots nested inside and durable link roles | no section states an interaction with any status machine, so none is claimed here. What §5.2 does state is the column's home: `path_dictionary`, whose primary key is `(class, scope)` — so one scope of a class can be ephemeral while another is not, and the property is the row's, not the class's and not the artifact's | spec:§5.2, §6.2, §17 |
| runnable vs owner-attested | E-CRIT | the criterion text's `'$ '` prefix | selects which door may flip `met`: `criteria check` executes runnable ones and records pass/fail as evidence; `criteria met` is "for owner-attested (non-runnable) criteria only" | close condition (3) reads both kinds, differently: runnable must pass a check, attested must be `met=1` | spec:§5.4, §6.2, §6.4 |
| `corrects` | E-WORKLOG | NULL or a seq | marks the row a **correction**; the state must equal the corrected row's state, and the target must be an original row | excluded **by name** from R6, from R10's idle clock, and from close condition (2) — without which "an append-only ledger could never close the epic again" | spec:§5.7, §7 |
| `V-<n>` in `worklog.story` | E-WORKLOG | a story id or `V-<n>` | marks the row post-close validation work; FK-free by design, guarded by R4 | admissible **only** on a CLOSED epic; a `V-N` row elsewhere is the `not-closed` refusal | spec:§5.7, §6.2, §7 |
| close **provenance** | E-EPIC | closed by this tracker's verb vs arrived CLOSED via `import` | scopes the `story dissolve` carve-out and R16's population: an imported-CLOSED epic "never passed this tracker's close gate either" | invisible in `epics.status`, which reads `CLOSED` either way; the discriminator is an `epic` event carrying the close stamp | spec:§6.4, §7 |
| `LABEL` | E-TASK | a status value that is not a lifecycle state | a reserved marker id, **hidden from `list` and `ready`** and excluded from `v_backlog` by that view's own `WHERE`; `--labels` **is** the stated door back to them, and `--status LABEL` without it is a `usage` refusal at exit 1 (`spec:§6.2` rev 3.90, amendment `a-status-filter-reaches-the-rows-it-names`, task #31) — what the other three `list` flags admit stays `SS-58` | it is **named in no clause** of the transition matrix, so it can be neither entered nor left after creation; the one pair the trigger accepts is the status-agnostic `OLD.status = NEW.status` self-edge, which names no status at all — a status column carrying a non-status | spec:§5, §5.5 |
| key family | E-META | configuration vs system | configuration keys are the only ones `config set` writes; system keys are written solely by their owning verbs and machinery | `active_verb` is additionally transaction-scoped and serializer-excluded | spec:§5.1, §6.2 |
| `--legacy` | `import` (input mode) | flag | admits synthesized timestamps (events-marked) and `commits='legacy: …'` | terminal states are insertable **on any import** because the matrices gate the UPDATE path only, so `--legacy` is not what unlocks them — but §6.2 lists terminal-state insertion among `--legacy`'s relaxations: `T-13`. A **worklog-implied terminal story** is explicitly outside the relaxation (rev 3.69, amendment `import-prose-matches-the-landed-door`): its evidence rides its own episodes, whose commits R5 checks against real git history, so a DONE episode citing no resolvable range is refused `legacy-required` exactly as a live one would be — the relaxation reaches the cell, never the derived status | spec:§5, §6.2, §10 |
| ephemeral-class link exemption | E-ALINK | derived from the class | suspends the write-time file-existence check | crosses the "a dangling home is unrecordable" claim: `T-4` | spec:§5.8, §6.2 |
| `commits = 'legacy: …'` | E-WORKLOG (a value regime of one column); since rev 3.150 `epic_criteria.commits` (E-CRIT) mirrors the same three forms behind the same grammar-only door gate, and nothing in this row's last two columns reaches it — R5 does not read that column and no close condition does | the `legacy: <why>` form, alongside `'<sha>'` and `'<sha>..<sha>'` — the three-form domain §5.7 declares in the column's own schema comment | records done work whose commit range is unrecoverable — what `import --legacy` writes where a historical record cites no resolvable sha | it never blocks closure: close condition (5) accepts it **visibly** ("`legacy:` passes, visibly"), and R5 skips it by name, checking only non-`legacy:` commits through `git cat-file`. The stated design intent is that such rows are "visible and accepted by R6/close rather than blocking closure forever" | spec:§5.7, §6.4, §7, §10 |
| `tasks.epic` (homing) | E-TASK | a nullable FK to `epics(slug)`; **absence is the meaning** — one of the four columns §5 permits to store NULL, `tasks.story` being another and never set without it (CHECK `story IS NULL OR epic IS NOT NULL`; `edit --detach` clears both, and `edit --epic` alone over a stored story of another epic is refused) | which epic's gates a task passes through, and whether it counts against them at all | seven stated consequences, six keyed on the epic rather than on the task's own status and, since rev 3.154, a seventh keyed on its absence — R13 asks a `home` only of an OPEN task whose `epic` is NULL. The six: it gates `epic close` condition (4) — no task in OPEN / IN-REVIEW / NEEDS-TRIAGE homed to the epic — and `epic dissolve`'s matching precondition; a **terminal** epic refuses `create --epic`, `edit --epic` and `reopen` of a task homed there, `{"code":"terminal"}`, exit 1, while `edit --detach` stays open as the named repair; R16 reports a homed non-terminal task on a verb-closed epic, with `edit --detach` **or** setting the task terminal as its two repairs; and `list --epic SLUG` / `ready --epic SLUG` filter on it | spec:§5, §5.5, §6.2, §6.4, §7 R16 |
| `role = 'home'` | E-ALINK | one value of the closed `role` vocabulary | marks a work item's narrative home; several are legal for one item. Two behaviours key off it: `link archive` **warns and requires `--force`** when the artifact is a live home, and R13 (advisory) reports standalone OPEN tasks — no epic — with no live home, reading task homes alone; the `--force` guard counts a story's `home` link as it counts a task's or an epic's (rev 3.154, 3.161) | no section states an interaction with a work item's status machine, so none is claimed. The stated interaction is with `archived`: "an archived home is history, not a home", and R13 counts live homes only. A future `gc` excludes artifacts whose **role** marks them durable — that list being `report`/`output`/`evidence`/`decision-package`/`adr`, **not** `home` — which §17 states as role and class being independent axes | spec:§5.8, §6.2, §7, §17 |
| `STRK_SKIP=1` | the environment of a commit (E-SKIP, E-HOOKS) | set or unset | bypasses **only** selftracked's own gate in the generated pre-commit; the incumbent hook's own skip conventions are untouched | it does not suppress the record: the skip path **still writes the R15 marker**, which the next write verb or `load` converts into a `gate-skip` events row (a `load` of a dump at an older schema leaves it pending for the next write verb after `migrate`). It is one of a **three-member** bypass set, and the only member that leaves a marker: `git commit -n` skips the whole chain and writes none, and a commit made while the **binary is absent** exits 0 at the generated pre-commit's first branch, writing none either (this reference §7.5) | spec:§6.2, §7 R15, §9 |

> **Not to be confused.** A status column can carry a non-status. `LABEL`
> sits in `tasks.status`'s vocabulary and has "no lifecycle"; `parked` is a
> separate column precisely because deferral is *not* a status
> `spec:§5.5`. Reading the two the same way produces an eight-state task
> machine that does not exist.

> **Not to be confused.** `criteria check` is the only read-shaped surface
> that **executes repository state** and **writes** to the database
> (pass/fail plus timestamp as evidence, and the 1→0 flip). R16
> deliberately does not reuse it: "reusing close condition (3)'s engine
> would run repo-state shell commands inside `verify`, which its read-only
> connection forbids and whose execution surface `verify` must not own"
> `spec:§6.2`, `spec:§7`.

## 9. How a reader observes state

Separated from the state model on purpose: knowing which states exist and
knowing how to read one correctly are different questions. Every verb
carries `--json`, and errors are `{"error":{"code","message","hint"}}`
(`hint` optional) — with the one carve-out this reference §2 records, a
help request printing the sub's help page (spec §6.1) on stdout at exit 0
rather than an error at all `spec:§6.1`, `spec:§3.2`.

| Surface | What it exposes | Ordering / caps | Provenance |
|---|---|---|---|
| `prime` | The session-start digest, fourteen fields: `instance`, `epics_active[]`, `epics_paused[]`, `epics_backlog[]`, `ready[]`, `triage[]`, `in_review[]`, `stale[]`, `dump_divergence`, `dump_requires_newer_binary`, `safe_load` (**present only under a divergence the safe-load test settles**), `sprint_goals[]`, `notices[]`, `totals{}` — listed in an order honouring the two adjacencies §11.1 pins: `instance` is the **first field of the payload struct, immediately before `epics_active[]`**, and `notices[]` sits **immediately after `sprint_goals[]` and before `totals{}`** It is **not** escaped: §11.1's text-mode render escape reaches human surfaces only, and this payload's contract is round-trip fidelity, so an agent that needs the stored bytes reads them here. `encoding/json` renders `U+001B` and `U+0000` as `\u001b`/`\u0000` and emits DEL and the bidi and format runes RAW — measured, and a gap this amendment corrects in prose rather than in code (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108). | Backlog-type lists capped at `prime_cap` (default 20): id ASC, `stale[]` path ASC, slug ASC for epic lists. `sprint_goals[]`, `epics_active[]` and `notices[]` are **never capped**. Field order is contractual, and the two adjacencies above are pinned outright; what is stated by reference to the payload struct rather than by the section's own enumeration is the order of everything else: `T-8` | spec:§11.1 |
| `prime` human digest | The same content rendered for a human; **explicitly outside the stable contract**, and the place each notice becomes a sentence before its counter line **Every stored prose value this surface prints is escaped**: §11.1's text-mode render rule replaces every member of the rendered-invisible set — an invalid UTF-8 byte, the C0 controls and DEL, §6.1's enumerated invisible set, and `U+2028`/`U+2029` — with `\u{HHHH}` or `\x{HH}`, uppercase and brace-delimited. The escape is a property of what this surface PRINTS: the stored value, the dump and every `--json` payload are unaltered by it (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108, tasks #183 and #198). | `instance` is the first token of the first line, before `active epics:` | spec:§11.1 |
| `show <ref>` | One entity, both link directions: a task, an epic or a story lists its linked artifacts (forward), an artifact lists its linked tasks, epics and stories (reverse — a story as `epic:SLUG/SID:role` after the epics, under a `stories` key in `--json`; rev 3.161), a story shows its episodes. It also exposes columns the schema fills and no other reader prints (amendment `show-surfaces-what-the-row-stores`, spec rev 3.86, and the schema-version-3 amendments after it): a **DUPLICATE** task names its canonical as `dup-of:#NN` / the `dup_of` key, read from `tasks.dup_of` directly — a second, independent reader beside `rel tree`'s reading of the `duplicates` link R7 pairs it with; a task carrying a story prints `story:SID` in the same headline slot and the `story` key (rev 3.149); a **story** prints `dod` and `blocked` when non-empty (rev 3.152; `consumes` and `produces` left with their columns at rev 3.153); and each episode line carries ` gate: <value>` and ` review: <value>`, each when non-empty, after the note, with `gate` and `review` keys on the episode object (rev 3.152). Absence is contractual on every one of them: a non-duplicate, an unattributed task and an empty field print no line and carry no key **Every stored prose value this surface prints is escaped**: §11.1's text-mode render rule replaces every member of the rendered-invisible set — an invalid UTF-8 byte, the C0 controls and DEL, §6.1's enumerated invisible set, and `U+2028`/`U+2029` — with `\u{HHHH}` or `\x{HH}`, uppercase and brace-delimited. The escape is a property of what this surface PRINTS: the stored value, the dump and every `--json` payload are unaltered by it (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108, tasks #183 and #198). | Artifacts ordered class → scope → relpath; archived marked `(role, archived)`, a non-empty link `note` appended after the parenthesis as ` — NOTE` (rev 3.151). The story's two fields ride **above** the episode list and its artifacts between them and the episodes; `dod` and `blocked` are unclipped — §11.1's render bound governs the channels that render automatically and in aggregate, not this one-entity pull surface | spec:§6.2 |
| `list` / `ready` | The backlog and the ready frontier; `ready` is `v_ready` (OPEN, unparked, every `depends` target terminal). Both `--epic` filters **refuse** a slug that names no epic — `not-found`, exit 1, nothing on stdout — rather than answering it with an empty listing at exit 0, which reads as "this epic has no tasks"; the rule is existence alone, so a malformed slug takes the same refusal, and `--epic ""` stays the absent-flag sentinel. `list` carries a second, cheaper refusal on the same argument: **`--status LABEL` without `--labels`** is `usage` at exit 1, the default LABEL hide and the `--status` equality test being unsatisfiable together (amendment `a-status-filter-reaches-the-rows-it-names`, spec rev 3.90, task #31). It costs no query, the combination being compile-time, and it stands after the status-vocabulary check and before the database opens — so a typo takes the vocabulary refusal, and an unknown `--epic` given beside `--status LABEL` is never looked up. `ready` has neither `--status` nor `--labels` and gains nothing here **Every stored prose value this surface prints is escaped**: §11.1's text-mode render rule replaces every member of the rendered-invisible set — an invalid UTF-8 byte, the C0 controls and DEL, §6.1's enumerated invisible set, and `U+2028`/`U+2029` — with `\u{HHHH}` or `\x{HH}`, uppercase and brace-delimited. The escape is a property of what this surface PRINTS: the stored value, the dump and every `--json` payload are unaltered by it (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108, tasks #183 and #198). | `ready`: id order, stated for the view itself and in the verb's own row; `list`'s ordering is stated nowhere (`SS-48`) — `v_backlog` carries `ORDER BY id`, but no section ties the verb to the view. v0 has no priority or rank ordering either (a named deferral) | spec:§5, §6.2, §17 |
| `epic list [--active]` / `epic show SLUG` | Epics, and one epic with its criteria, stories, linked artifacts and stored `created_at` **Every stored prose value this surface prints is escaped**: §11.1's text-mode render rule replaces every member of the rendered-invisible set — an invalid UTF-8 byte, the C0 controls and DEL, §6.1's enumerated invisible set, and `U+2028`/`U+2029` — with `\u{HHHH}` or `\x{HH}`, uppercase and brace-delimited. The escape is a property of what this surface PRINTS: the stored value, the dump and every `--json` payload are unaltered by it (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108, tasks #183 and #198). | `epic show SLUG` prints `created_at` — the R10(b) idle anchor — as a `  created_at: <timestamp>` line above the sections and as a `--json` key, verbatim and unclipped; `show epic:SLUG` inherits both, `epic list` carries neither (amendment `the-idle-anchor-has-a-reader`, task #204). Schema version 3 added four things to `epic show`, each conditional on a non-empty value: `  commits: <value>` under a criterion line (rev 3.150 — and `show epic:SLUG`, sharing only the header reader, prints no criterion line and so none of this, rev 3.159); ` gate: <value>` and ` review: <value>` on a `worklog:` line and ` blocked: <value>` on a `stories:` line (rev 3.152), "the section's composed line" being what `--json` carries there, that arm being an array of strings; and each story's artifacts, one `  artifacts: <line>` line per link immediately below that story's `  stories:` line, in `--json` a `story_artifacts` array of strings, each `SID <line>`, ordered by story and then class → scope → relpath, `[]` when no story of the epic has a link (rev 3.161). Whether terminal epics appear by default is `SS-21`. `epic show`'s **artifact ordering is stated** — class → scope → relpath, archived marked `(role, archived)` — in the same §6.2 clause that states it for `show`; what is stated for neither surface is an ordering over epics, criteria or stories, or any cap: `SS-48` | spec:§6.2 |
| `log <ref> [--limit N]` | The events trail for one entity — the ratification record, where superseded verdicts survive **Every stored prose value this surface prints is escaped**: §11.1's text-mode render rule replaces every member of the rendered-invisible set — an invalid UTF-8 byte, the C0 controls and DEL, §6.1's enumerated invisible set, and `U+2028`/`U+2029` — with `\u{HHHH}` or `\x{HH}`, uppercase and brace-delimited. The escape is a property of what this surface PRINTS: the stored value, the dump and every `--json` payload are unaltered by it (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108, tasks #183 and #198). | Filtered by the `events_entity` index; beyond that filter no ordering is stated for the output (`SS-48`), and `--limit`'s value when the flag is omitted is `SS-41`. **The reference is resolved against its own owning table — `tasks`, `epics`, `stories`, `artifacts` — before the trail is read** (amendment `a-trail-reader-refuses-a-reference-that-names-nothing`): an entity that does not exist is refused `not-found` at exit 1 with the message `show <ref>` prints for that kind, and an **empty trail at exit 0 means an entity that exists and has no events** — a real state, since an imported epic that is neither terminal nor worklogged and took no terminal story rows carries no per-epic `import` events row. The check is existence and never a count, and syntax still precedes it | spec:§5.9, §6.2 |
| `state` / `STATE.md` | The generated project state: fixed sections, fixed ordering, **last 10 events** **The three embedded spans are escaped twice, in a pinned order**: clipped, then Markdown-escaped for `<` and `&`, and then — LAST — written through §11.1's text-mode render escape, which replaces every member of the rendered-invisible set (an invalid UTF-8 byte, C0 plus DEL, §6.1's invisible set, `U+2028`/`U+2029`) with `\u{HHHH}` or `\x{HH}`. The order is a tested property, not a comment: both orders agree today only because the escape form carries neither `<` nor `&` (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108, tasks #183 and #198). | Deterministic by contract; R1 checks it byte-equals its render — one of R1's three conjuncts and one of the two that **always run**, the other being the dump against its regeneration; the third, the tracked dump's own in-memory round trip, is gated behind a clean DB-only set (the `verify` row above) | spec:§6.2, §7 (rev 3.59) |
| `paths ls` / `config ls` | The dictionary rows; the configuration keys **Every stored prose value this surface prints is escaped**: §11.1's text-mode render rule replaces every member of the rendered-invisible set — an invalid UTF-8 byte, the C0 controls and DEL, §6.1's enumerated invisible set, and `U+2028`/`U+2029` — with `\u{HHHH}` or `\x{HH}`, uppercase and brace-delimited. The escape is a property of what this surface PRINTS: the stored value, the dump and every `--json` payload are unaltered by it (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108, tasks #183 and #198). | neither an ordering nor a cap is stated for either listing (`SS-48`), and whether `config ls` lists the **system** keys too is `SS-58` — §6.2 constrains `config set` ("System meta keys (§5.1) are not settable here") and says nothing about what `ls` prints | spec:§6.2 |
| `stale [--since REF] [--quiet]` | git-changed files ∩ resolved non-ephemeral artifact links of **non-terminal** work — a task's while it is not DONE, WONT-DO or DUPLICATE, an epic's while it is not CLOSED or DISSOLVED, a story's while it is not DONE or DISSOLVED, an archived artifact never (rev 3.161, amendment `a-story-link-is-read-where-its-siblings-are`; the question was `SS-50`, now withdrawn — answered) | path ASC (deterministic); `--quiet` semantics stated only for `verify` (`SS-29`); the `--since` default when the verb is invoked bare is `SS-42` | spec:§6.2 |
| `criteria check SLUG` | Executes every `$ `-prefixed criterion and reports; **records** unless the epic is terminal, where it prints that it did not **Every stored prose value this surface prints is escaped**: §11.1's text-mode render rule replaces every member of the rendered-invisible set — an invalid UTF-8 byte, the C0 controls and DEL, §6.1's enumerated invisible set, and `U+2028`/`U+2029` — with `\u{HHHH}` or `\x{HH}`, uppercase and brace-delimited. The escape is a property of what this surface PRINTS: the stored value, the dump and every `--json` payload are unaltered by it (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108, tasks #183 and #198). | Stops at the first failure; **exits 1 on any failure** — a clause of the verb's contract, which the terminal carve-out does not reach, that carve-out being scoped by its own reasoning to persistence. `SS-13` is the neighbouring silence: behaviour on an epic with no runnable criterion at all | spec:§6.2 |
| `verify [--quiet] [--fast] [--install]` | Stage 0 (`integrity_check` + `foreign_key_check`) and Stage 1 (R1–R13, R15, R16); R1 itself is three conjuncts — regenerated dump ≡ tracked file, **tracked file loaded in memory via the driver's Serialize/Deserialize re-dumps byte-equally**, `STATE.md` ≡ its render (R14 folded in) — of which the **second is gated** and revision 1 stated it unconditionally: it "is skipped entirely — parse step included — while any DB-only rule (R6–R9, R12) reports a violation", because the loader re-runs those rules and would re-name the same violation as an unhelpful "does not rebuild"; conjuncts 1 and 3 always run. The named consequence is accepted, not a defect: a tracked dump that violates the load grammar goes **unreported for exactly as long as a DB-only violation stands** — `verify` is already red on that violation, so detection is delayed to the next clean run, never lost `spec:§7 R1` (rev 3.59, amendment `r1s-second-conjunct-gate-is-stated`) | `--fast` = `quick_check` + `foreign_key_check` + **every pure-SQL Stage-1 rule** + R15, and it "skips **only**" the serialization-bound R1 (R14 folded in) and the filesystem/git-bound R2, R3, R5, R11, R13, R18 (R18 since spec revision 3.213). R16 is named in neither list — the exhaustive skip clause leaves it running, while §7's parenthetical enumeration of the pure-SQL rules the partition admits (R4, R6–R10, R12) leaves it out: `T-16`. Separately, the `--quiet` example line names R13 among fast advisories: `T-6`. `--quiet`'s one stderr line is printed when the run is **red-free but advisory findings exist**. What that partition means at the commit boundary is now stated: **a red only full `verify` can see does not fail a commit**, and the gate's own RED message names the partition it ran and the classes it skips. Of the five red-capable rules outside the fast set — R1, R2, R3, R5, R18 — R1 is healed by the hook itself, whose `dump` / `state` / `git add` tail runs immediately after the gate, so the commit object carries a fresh pair, fresh as regenerated and not proven loadable (a serializer defect leaves R1's load-and-re-dump conjunct red); R2, R3, R5 and R18 commit cleanly and stay red, and what re-checks them is a CI step running full `verify` against the **tracked tracker**, on a full-history checkout and after a `load`, the database being gitignored `spec:§7`, `spec:§9`, `spec:§16` (rev 3.88, amendment `the-gate-names-its-partition`). **`--install` is the third partition** (rev 3.132, amendment `verify-gains-an-install-partition-and-the-schema-moves-to-2`, task #232), symmetric with `--fast` and a superset of nothing: `quick_check` + `foreign_key_check` + **R11, R18 and R19 and no data rule at all**, so a green `--install` is a claim about the installation and never about tracker integrity. The two selectors given together are a verb-body refusal at exit 1 carrying `usage` (`spec:§6.1`), naming the two partitions. It is the one place R11 is **red** — its severity is partition-dependent and it is the only rule whose is — and a recorded `adopt.hooks_mode = none` silences it in both partitions that run it. The partition prints one line per `adopt.*` key in §6.2's order for what it FOUND and not only for what failed, and `--quiet` composes with it unchanged | spec:§7 |
| `dump [--stdout]` and the tracked dump | The review surface and the only sync channel; a status flip diffs as three lines (the header, the state row and the events row), `create` as three, `story done` as four, and **`story unblock` as the three-line shape with its resolution prose riding in the events line** It is **not** escaped: the dump is the faithful channel and carries every stored byte as the row holds it, §11.1's text-mode render escape reaching human surfaces only (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108). | Fixed table order with `events` last; rows ORDER BY full PK | spec:§8.1, §8.2 |
| `make gates` — the **installed-copy drift step** (this repository only) | Whether an installed generated file still byte-equals the template it ships, over a **two-pair** data list — the tracked `.selftracked/hooks/` pre-commit and post-commit (amendment `the-hook-copies-are-gated`, spec rev 3.118, task **#199**), the installed side being the location `core.hooksPath` activates and never `.git/hooks/`; the contract, the skill and the rule rows left the list with the amendment `the-tracker-arrives-as-a-plugin` (spec rev 3.166), those texts shipping in the plugin with no second side to compare; the comparison is over **content**, the executable bit being R11's business (`spec:§7`) rather than this step's. It names what it does not compare (`.selftracked/.gitignore`, whose content R18 judges) and why. Scope, which revision 1 left out: this is **one step inside** `make gates`, which §16 also loads with build/vet/test, the per-rule and per-gate red fixtures, lint, govulncheck and the testscript e2e suite — so the target's exit code is not a drift verdict | Byte-for-byte, no tolerance; a red fixture proves it can fail. It runs on no adopted repository, and what it does when one side is **missing** is `SS-44` | spec:§16 |
| `make gates` — the **doc-links step** (this repository only) | Whether every relative markdown link in a **tracked** file resolves — the file list is `git ls-files '*.md'`, not a directory walk, so an untracked scratch document is nobody's contract and is not read, and a listed file the work tree no longer holds (an unstaged deletion) is skipped. The check states its own ceiling: external URLs and `mailto:` are out of scope (gates run without network), anchors are stripped, and reference-style links (`[text][ref]`) are not matched. It is **one step inside** `make gates`, so the target's exit code is not a link verdict | A root that is not a git work tree makes the gate **refuse** rather than report success; a red fixture on a scratch git work tree proves it can fail — identity exits 0, a broken link exits non-zero naming the file, an untracked file's broken link stays green — and it runs on no adopted repository | spec:§16 |
| `make gates` — the **spec-fence step** (this repository only) | Whether the body of §9's verbatim generated `pre-commit` block still byte-equals `internal/scaffold/templates/hooks/pre-commit`, the file `init` installs — the fourth copy of that script, the golden being held by `TestInitGolden` and the installed copy by the drift step above. The block is located by a stated extraction rule: the lead-in line "Generated `pre-commit`:" occurring **exactly once**, the first non-blank line after it opening a fenced block, the body every line strictly between that fence and the next closing one. It is **one step inside** `make gates`, so the target's exit code is not a fence verdict (amendment `the-hook-copies-are-gated`, spec rev 3.118, task **#199**) | `cmp` past the extraction, with no normalization — no trimmed trailing whitespace, no folded indentation, no tolerated missing final newline, and a CRLF line is a byte it sees. It **fails closed** on every way the extraction can fail: an absent marker, a marker occurring more than once, a marker not followed by a fence, a fence never closed, a missing document and a missing template are each a separate named failure at exit 1, never a skip. What it does not compare is `post-commit`, which §9 describes in narrative prose and quotes in no verbatim block, and it says so on every run. A red fixture over a synthesized scratch tree proves it can fail; the step writes no file at all | spec:§16 |
| `make gates` — the **settings-fence step** (this repository only) | Whether the `SessionStart` command §11.1 quotes, and the `PreToolUse` dispatcher member §11.5 quotes, still equal the members the plugin's `plugin/hooks/hooks.json` carries (amendment `the-fence-covers-the-sessionstart-command`, task **#262**; the plugin's copies are the only copies since `the-tracker-arrives-as-a-plugin`). Each block is located by §9's extraction rule, its lead-in heading occurring **exactly once**; past the extraction the comparison **decodes** the JSON and compares the quoted members only, not the whole `hooks` object. It is **one step inside** `make gates` | Over **decoded members**, a disagreement naming every path compared and the first differing byte of a canonical serialization. It **fails closed**: an absent marker, a doubled marker, a marker with no fence, a fence never closed, an undecodable body or file, an absent member and an absent file are each a separate named failure. It names what it does not compare — this repository's own `.claude/settings.json` and the settings fragment's `permissions` object, whose contract is §7's R18 — on every run. A red fixture over a scratch tree it synthesizes proves it can fail | spec:§16 |
| `make gates` — the **schema-fence step** (this repository only) | Whether the SQL §5 quotes still equals `internal/schema/ddl.sql`, the file the binary compiles in and every dump carries (rev 3.162, amendment `the-schema-section-is-gated`, task **#345**). **The section is the unit**: the heading line `## 5. Data model` must occur **exactly once**, the section runs from it to the next line beginning `## `, every fenced block in it opened by exactly three backticks followed by `sql` is taken in document order and the bodies concatenated; the file is compared **whole**, so a statement in it that §5 does not quote is a difference. It is **one step inside** `make gates`, and it reads the current version's file only — the frozen per-version copies the migration chain loads are history | Over **lines, comments removed, and nothing else tolerated**: a `--` comment is dropped to the end of its line in one left-to-right pass that tracks single-quoted string literals, trailing whitespace is then trimmed and a line left empty is dropped, and the lines that remain must be equal in order and with their indentation; the step says on every run that comments are not compared. It **fails closed**: an absent heading, a heading occurring more than once, a section holding no such block, a fence never closed, a string literal never closed and an absent file are each a separate named failure, never a skip. A red fixture over a scratch tree it synthesizes proves it can fail. The recovery direction is fixed: editing the file is a schema version change, so a drift that is not one is reconciled in §5 | spec:§16 |
| the migration's stderr notice | That this invocation migrated, `vK→vN` — the one surface for a state no verb prints | Always to stderr; **no output-limiting flag suppresses it**, and `migrate` reports the same fact on stdout | spec:§8.6 |
| the post-commit hook's sidecar comparison | The just-committed `dump.sql` blob against the sidecar hash: a mismatch right after a commit means the commit carried a stale dump — "the only in-repo trace" a `git commit -n` bypass leaves | Warn-only; it never fails a commit, the commit having already happened | spec:§9 |
| `git log -p .selftracked/dump.sql` | The full history of every state change, on any clone | git's own ordering | spec:§12 |
| `rel tree <id>` / `rel cycles` | The link graph around one task; the cycle report **Every stored prose value this surface prints is escaped**: §11.1's text-mode render rule replaces every member of the rendered-invisible set — an invalid UTF-8 byte, the C0 controls and DEL, §6.1's enumerated invisible set, and `U+2028`/`U+2029` — with `\u{HHHH}` or `\x{HH}`, uppercase and brace-delimited. The escape is a property of what this surface PRINTS: the stored value, the dump and every `--json` payload are unaltered by it (amendment `text-mode-shows-the-rune-instead-of-obeying-it`, spec rev 3.108, tasks #183 and #198). | `relates` queried undirected; no ordering and no cap is stated for either report: `SS-48`. **`rel tree` resolves its id against `tasks` before it reads `task_links`** (amendment `a-trail-reader-refuses-a-reference-that-names-nothing`): an id no task carries is refused `not-found` at exit 1 with `show`'s own task message, after the id's syntax check and before the link query — the rule `rel add` already applies to both endpoints; an empty tree at exit 0 stays the answer for a task that exists and has no edges. `rel cycles` takes no reference and is unaffected | spec:§6.2 |

### 9.1 Reading rules that are easy to get wrong

| Rule | Why it exists | Provenance |
|---|---|---|
| `totals{}` is the authoritative count; the lists are capped samples | One authoritative representation — `parked` has no separate scalar, it is a `totals` member; `ready_in_inactive_epics` counts the ready tasks whose epic is not ACTIVE, a part of `ready` and not a second count of it (spec rev 3.214) | spec:§11.1 |
| `criteria_unmet` is a **count**, never criterion text | `prime` carries exactly two prose-class fields: the epic `goal` line and the story `title` in `sprint_goals[]` entries | spec:§11.1 |
| `notices[]` entries are **typed** `{code, epic}`, not prose | v0 defines exactly one code, `no-workable-story`; deterministic order (code ASC, then epic ASC) | spec:§11.1 |
| A **terminal epic appears in none of `prime`'s epic lists at all** | Which is why the terminal refusal class has to be documented in the generated contract rather than discovered | spec:§9, §11.3 |
| A `sprint_goals[]` entry can belong to a **PAUSED** epic | `ready[]`/`blocked[]` nest under `epics_active[]` only, so this entry is the one window into a paused epic's in-flight work; dropping it would hide that work | spec:§11.1 |
| Advisory findings (R10, R11, R13, R15, R16) **never affect the exit code** | And `--quiet` still prints exactly one stderr line naming the advisory rules — not their instances — when the run is red-free but advisories exist | spec:§7 |
| Note, verdict, reason and DoD text never ride in `prime` | Fetched per entity via `show`/`log`; this exclusion is what keeps `prime` output O(active), never O(history). The redirect became true only at spec rev 3.86 (amendment `show-surfaces-what-the-row-stores`): until then `show` omitted a story's DoD text and `log` clipped it at 40 runes, so the named remedy reached no complete route | spec:§11.1 |
| JSON renders tasks as `"#14"`, while the CLI also accepts the bare integer | An unquoted `#` starts a shell comment | spec:§4 |
| `prime` is read-only **except** for creating the salt | The version gate ahead of it refuses an older schema `needs-migration` rather than migrating (spec rev 3.209); `T-5`, the old reading, stays **withdrawn — misfiled** | spec:§6.1, §8.6 |
| `totals.triage` counts parked NEEDS-TRIAGE tasks, and so does `triage[]` — **a defect, not a convention** | The refinement loop re-primes "until `totals.triage` reaches 0", which cannot terminate while any triaged-later task is parked. `SS-34` asked the question on the premise that `triage[]` excluded parked rows — §6.2's `park` row says parked tasks leave "`ready` AND the `prime` triage queue" — and the premise was false: neither the list nor the count excludes them. The entry is therefore withdrawn as a code bug rather than answered as a ratification candidate; the fix is task **#97** | spec:§6.2, §11.1, §11.3; audit:first-pass §2.1 (H-1) |
| What a **text-mode** surface prints is escaped; what `--json` and the dump carry is the **stored value** | §11.1's text-mode render rule replaces the runes a sink would obey instead of show — an invalid UTF-8 byte, C0 plus DEL, §6.1's invisible set, `U+2028`/`U+2029` — with `\u{HHHH}` or `\x{HH}` at every human surface, and at none of the machine ones. A reader that needs the bytes uses `--json`; a reader that needs a safe line uses the text arm. The escape is not reversible and does not need to be: a stored literal `\u{202E}` renders the same as an escaped `U+202E`, and the faithful channels are unchanged. After this landing the TEXT arm is the safer one, which inverts the intuition two earlier amendments recorded — `encoding/json` emits DEL and the bidi and format runes raw | spec:§11.1, §6.1 (rev 3.108); #183, #198 |

## 10. The three bulk producers

`import`, `load` and the schema migration create state without walking the
per-entity machines above. Each is listed with what it can produce and what
it bypasses, because a state that no verb can reach is exactly what the
detection rules exist to find.

| Producer | Can produce | Bypasses | Compensating control | Provenance |
|---|---|---|---|---|
| `import --file F [--format md-table\|json] [--legacy]` | tasks, epics, stories, worklog rows, path-dictionary rows, and (JSON only) criteria — in **any** status, terminal included. `task_links` sits outside the corpus **only as far as the enumeration reaches**: md-table's five sections are listed exactly and none of them writes a link row, while the JSON reader's set is "every section the importer writes" and is never enumerated (`SS-18`) — save for a JSON task row's `links[]`/`artifacts[]`, enumerated at rev 3.130 (amendment `corpus-tasks-carry-links-and-artifacts`) as producers of `task_links` and `artifacts`/`task_artifacts` rows. Within that md-table scope — the scope this sentence and the next are about, and the one this amendment leaves untouched — no enumerated producer can reach a `depends` edge on a LABEL row and the specification names no other that can (this reference §5.5.3). Which format applies when `--format` is omitted is `SS-40` | the transition matrices, which gate the UPDATE path only; INSERT paths are "deliberately open for import" | R12 — whose "matching" is now defined as a row of the entity's transition event **whose detail records the transition into the current terminal status**, a bare `create` row not qualifying, with terminal stories brought into scope on the honest boundary that `import`'s explicit `stories` section is a lawful producer of a rowless terminal story (rev 3.63, the boundary corrected at rev 3.64 by the S6 review; the predicate widening landed by task **#135** for **epics** — a terminal epic matches only through a row whose detail stamps the transition into its current status — while rev 3.69 rules the two open halves: the detail correlation is **scoped to epics**, the task half being the existence test with its forged-bare-row residue accepted in the rule text (**#146**, amendment `r12-scopes-detail-correlation-to-epics`), and terminal stories gain their discriminator — a DISSOLVED story matches through its own terminal worklog row or the epic's `import` events row, DONE stories staying R6's (**#142**, amendment `r12-story-half-names-its-discriminator`), and that predicate has landed with the ruling) — plus the `import` events rows the importer must write, now one **per imported task** and one per **epic** that is terminal, received worklog rows, or received terminal story rows (rev 3.53; the third clause added at rev 3.70 as the story half's import-side half, since it is what a DISSOLVED story imported with no worklog row matches on) | spec:§1.1, §5, §6.2, §7 R12, §10 |
| `load [--force]` | an entire database, rebuilt from dump text | every verb-level rule; it is a whole-DB replacement | the §8.5 parser boundary, then Stage-0 plus what §8.5 itself calls "the DB-only rule set of §7 `--fast`", its own parenthetical naming R6–R9 and R12, **before** the atomic rename. That label does not match §7's fast partition, which also admits R4 and R10: `T-17` | spec:§8.3, §8.5 |
| schema migration (`migrate`, §8.6) | an entire database at DDL(N) | the `migrate` verb, which only rebuilds; its hydration path is INSERT-based | the INSERT-firing gates bind hydration (serializer PK order; per-epic worklog seq contiguity), then Stage-0 plus the same §8.5 load battery — and the same `T-17` question about what that battery contains — before the rename | spec:§8.5, §8.6 |

### 10.1 `import` obligations and refusals

| Obligation / refusal | Content | Provenance |
|---|---|---|
| Date sourcing, per row, best primary source first | (1) the newest resolvable cited commit's git **author** date — author over committer, because "a rebase **must not** rewrite worklog chronology", a normative requirement on the choice of field rather than a claim about what git can do; and "newest" because a multi-commit or `a..b` citation dates the increment by its finish; (2) else the row's explicit date field; (3) else the import time | spec:§6.2 |
| Best-effort honesty about what that buys | The requirement is met only as far as git's own behaviour allows: "plain rebases preserve author dates, squash-merges rewrite them — recovered dates are primary-source approximations". Stated as the limit of the guarantee, beside the guarantee | spec:§6.2 |
| One dictionary row per (class, scope) | The importer **registers one dictionary row per (class, scope)** — which is why scopes exist at all: real monorepos keep one artifact class in several roots, and the counts line reports the paths inserted | spec:§6.2, §10 |
| "Slated as a future increment" maps to homing, not to parking | Rows a source corpus marks as slated for later **map to epic homing, not to `park`** — two dimensions this document models separately (this reference §8's `parked` and `tasks.epic` rows), and the obligation says which one carries the meaning | spec:§10 |
| Git outranks explicit dates | Deliberately: narrative-contaminated date fields are the §5 drift class. When (1) and (2) disagree **on the calendar day (UTC)** the importer warns, git wins, and **both values are recorded** — "the recorded disagreement is the audit trail, not a correction" | spec:§6.2 |
| Two date bounds, neither computing a date — **and both scoped to what the importer could not derive** | A date **later than the import moment is refused** (a future date is provably not an event date); a date **earlier than the earliest commit touching the source file is reported, not refused** (an older record can legitimately be transcribed into a new file). The scope revision 1 did not state: §6.2 introduces the pair as what the importer does "instead" — "bound what it cannot derive" — so the bounds apply to the **explicit date field and the import-time fallback**, and a **git-derived** date is exempt from both. That exemption is deliberate, not an oversight: a date read from a commit's author field is the primary source the bounds exist to protect, and the code comment and §6.2's sentence agree. Amendment `epics-created-at-is-bounded-and-shaped` (spec rev 3.101) **widens the scope to every non-derived date and not only those two**: an epic's explicit `created_at`, and the `close_sweep` the derived branch may anchor on, are bounded by the same pair, each refusal locating the corpus row (`epics[] row N (epic "SLUG") created_at` / `… close_sweep`). The worklog-derived candidate is not re-checked — it is a minimum over dates already bounded — and neither is the import-moment fallback, which is the moment itself. Amendment `close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store` (spec rev 3.109) adds the door's other half on the same field: a corpus `close_sweep` is **canonicalized as well as bounded** — stored as the UTC day of the parsed instant, `2026-01-05T10:20:30Z` becoming `2026-01-05` — and a value that parses as no date is refused `date` rather than silently disqualified from the anchor, the refusal carrying the same locator. The **shared explicit-date helper** also refuses, under that same code, a parse whose UTC year leaves the four-digit range `0000..9999` the stored forms can express, so an explicit `created_at` is held to that bound too — the width the future clause's lexical compare was written under | spec:§6.2, §10; audit:second-pass §2.3 |
| Commit-cell handling | Non-sha placeholder tokens (prose, template leftovers) resolve nothing and become `commits='legacy: …'`; an unresolvable **sha-shaped** token is left **verbatim** instead, so R5 flags it in full `verify` rather than the rewrite masking a typo. The conversion is **DONE-only and needs `--legacy`** (without it the row is refused `legacy-required`); a placeholder cell on a row in **any other state** stores no commits value and its text is **dropped with a bounded stderr warning** naming row, cell and state — never silently, nothing downstream being able to report a value no column holds. A bare `legacy:` prefix is canonicalised from the row's own `legacy_reason`, else the documented default, R5 skipping every `legacy:`-prefixed cell by name | spec:§6.2 (rev 3.69, amendment `import-prose-matches-the-landed-door`, landed by task **#117** in 1091648) |
| Ordering and materialization | Worklog rows are appended in ascending per-epic order (the contiguity trigger fires on INSERT) — an order the importer **produces, not inherits**: within each epic the resolved episodes are **re-sorted by resolved date** (git-derived, else the explicit date field, else import time) before `seq` is assigned, and **corpus order survives only as the tiebreak** between rows resolving to the same date. Revision 1 read the ascending-order sentence as a shape of the output, which is true of the seq column and conceals that corpus order is discarded as the primary key. A story row is materialized for every S-id the worklog references, `V-` rows exempt by definition, **in the status that story's last episode implies** — same order key; DONE, DISSOLVED and IN-PROGRESS settle it, a trailing BLOCKED-ON-OWNER row falls to the PLANNED floor — and the counts line's `N story(ies)` reports declared and materialized rows alike; a corpus leaving **two** of an epic's stories mid-flight is refused `wip`, both ids named. Ledger rows bundling several increments are split | spec:§6.2 (rev 3.60, amendment `import-worklog-ordering-is-an-operation`; rev 3.69, amendment `import-prose-matches-the-landed-door`), §10 |
| Events obligations | Five, restated at rev 3.53 to match what the writer owes; revision 1 transcribed the pre-amendment sentence. (1) An `import` events row **per imported task, whatever its status** — not per terminal task: §5's preamble obliges every imported row to be events-marked, and a backdated non-terminal task would otherwise be indistinguishable from a genuine old one. (2) **Per epic, one row for each epic that is terminal, received worklog rows, or received terminal story rows** — slug order, a single row when several apply, empty detail when the epic received no worklog rows; not a row per imported epic, and never two. Its detail carries the compact per-worklog-row date-source map in worklog seq order. The third clause is rev 3.70's, the import-side half of R12's story half (amendment `r12-story-half-names-its-discriminator`, **#142**): a DISSOLVED story matches through its own DISSOLVED worklog row or this row, and the explicit `stories` section is the one lawful producer of a terminal story with no worklog row at all, so without it a stories-only legacy corpus imported green and left `verify` R12-red on the state the door had just written. (3) That map's determinism is **bounded to a fresh instance**: it is keyed on worklog seq, which continues from the instance's high-water, so "two imports of the same file byte-agree" holds on a fresh instance and not on a re-import into an instance already carrying the epic's rows. R12 is unaffected throughout, matching on entity and event and never reading detail. A flat batch-time stamp is forbidden. (4) **Per story** — every declared or materialized story the batch inserts, entity `epic:SLUG/SID`, and (5) **per path-dictionary row** — entity `dictToken`'s `CLASS`/`CLASS@SCOPE` form, both event `import` (rev 3.129, amendment `import-events-cover-stories-and-paths`; the R8 row gains an existence-checked exemption for the path token) | spec:§6.2, §10 (rev 3.53, amendment `import-events-obligations-match-the-writer`; clause (2)'s third arm rev 3.70, amendment `r12-story-half-names-its-discriminator`) |
| Empty-corpus refusal | A corpus from which **no row of any kind** was inserted is refused: `{"code":"format"}`, exit 1. The test spans **every** section the importer writes, path-dictionary rows included and not the four entity counters, so a legitimate paths-only corpus still imports green; the rule sits at the verb because both readers produce the empty corpus | spec:§6.2 |
| The refusal message distinguishes two causes — **and a third case never reaches it** | **Nothing recognized** — naming the format used and the headings that format accepts, which serves a reader who wrote a bare table with no heading; **recognized but no rows** — every section found was empty. The case revision 1 folded into the first is a **mis-cased or otherwise unknown heading**: the md-table reader refuses it inside the reader, before the verb-level empty-corpus test runs, and §6.2 now names that reader-level `format` refusal as the stated home for the mistake — owing the same contract, naming the unknown section (**bounded**, a corpus-supplied token never reaching a refusal message unbounded), the format in use, and the headings that format accepts. The message landed with task **#134** (S5): `refuseUnknownSection` names the bounded section token, the md-table format and the heading vocabulary derived from `knownColumns`, where the shipped one had named neither format nor vocabulary | spec:§6.2 (rev 3.61, amendment `unknown-section-refusals-name-the-vocabulary`) |
| A record hidden in a code block or an HTML comment — the reader's third reader-level refusal | **A code block is data to this reader**, so a **known** section heading or a pipe row occurring inside a **fenced** code block (three or more backticks or tildes, up to a close that CommonMark judges on both dimensions — the same character, and a run at least as long as the opening one, so a shorter inner run is content) or inside an **indented** one (four spaces or a tab), or inside an **HTML comment** (`<!--` as the line's first non-space characters below four spaces of indentation, through the first line containing `-->`, that line included, and to the end of the file where none does), is refused: `{"code":"format"}`, exit 1, **whole and before any row is written**. The message names the construct it was found in, whether it was a heading or a row, the **1-based line number**, and the offending line **bounded** like every corpus-supplied token this door quotes. Placement is the deliberate exception the clause states: **inside** the md-table reader, not above the reader selection where the empty-corpus and UTF-8 file checks sit — those two sit above because both readers reach the failure, while a code block is a construct the JSON reader has no concept of. It is the loud-refusal contract's mirror case — that contract makes the reader refuse rather than read **less** than the file says, this makes it refuse rather than read **more** — and refusal is chosen over silent skipping because both need the same detector and only the refusing one fails loudly. A **known** heading is the scope: a fenced `## Tasks` keeps the unknown-section refusal, which is its stated home. The accepted cost is stated with the rule: a four-space list continuation carrying a table is an indented code block to any parser that does not become a markdown parser, and now refuses. The three constructs do not overlap, and the message names the one the author must go and find: whichever opened first owns the lines until its own close condition, so a comment marker inside an open fence or an indented block is inert, while a fence marker or an indented line inside an open comment is comment text. A comment that opens and closes on **one line** is that one line's block and hides nothing written on it: the reader's heading grammar requires a leading `## `, so `<!-- ## tasks -->` is read as no heading at all and keeps the unknown-corpus refusal it already meets | spec:§6.2, §10 (rev 3.83, amendment `a-corpus-is-data-not-documentation`; rev 3.119, amendment `an-html-comment-is-data-to-the-reader`) |
| Counts line | `imported N path(s), N epic(s), N story(ies), N task(s), N worklog row(s) from F` — five kinds, the path count included because a paths-only import is the only remaining green exit whose counts line would otherwise be all zeros. Criteria are a sixth insertable kind with no counter of its own: `T-18` | spec:§6.2 |
| Criteria are JSON-only | `--format json` carries a `criteria` section; `--format md-table` carries none, so an adopter choosing md-table loses epic criteria by choosing the format. Nothing in the counts line reports what a criteria-carrying import inserted: `T-18` | spec:§10 |
| Reader asymmetry | `--format json` carries "every section the importer writes" — an open set the specification never enumerates, which is why no reader's coverage of the link tables could be settled from the text (`SS-18`). Rev 3.130 settles one **subset** of it and no more (amendment `corpus-tasks-carry-links-and-artifacts`): the JSON reader's coverage of `task_links` via a task row's `links[]`, and of `artifacts`/`task_artifacts` via its `artifacts[]`, is now read off the text; the set stays open for every other section, and `epic_artifacts` gains no corpus-time writer. `--format md-table` carries five, enumerated exactly — `paths`, `epics`, `stories`, `tasks`, `worklog` — with lower-case exact headings | spec:§10 |
| Vocabulary rule | A field the importer accepts carries **the same name as the flag that writes it**; where history left two names, both are accepted and both surfaces' refusals name both. Aliases are "a permanent cost and accumulate" | spec:§6.2, §10 |
| Re-declaring an epic | Refused `epic-exists` — stated inside R16's **verb-closed** scope, as what makes the children-only corpus the seam it describes; whether the same refusal covers an epic in any other status is `SS-59`. The seam itself: a corpus that omits an epic from its `epics` list but references the slug from a story or task inserts those children under an epic a verb has closed — R16's **ordinary producer**, and because R16 is advisory "the operator's only notice is a line `verify` prints and no commit ever fails on" | spec:§7 |
| Two date regimes in one column | Imported rows' `date` means "when the increment finished (best primary approximation)"; live rows mean "when recorded" | spec:§6.2 |
| Out of reach in v0 | Task rows have no commits cell, so task dates come from explicit fields or import time; deriving them from the source file's git history was **evaluated and rejected** ("a maintained markdown backlog gets renamed and reformatted, and each sweep resets the apparent age of the lines it touches") | spec:§6.2 |
| What does not migrate | Prose registries, narrative planning documents, per-file status headers and their index-sync gates; pointers to non-file targets degrade to notes; owner steers recorded only in campaign prose import as task/epic notes, **not** as unblock events, there being no block row to resolve. "The migration is partial *by design*" | spec:§10 |
| Preconditions on the source | Source inconsistencies (a closed epic whose cards were never flipped) are resolved **before** import — "the close gates here are stricter than hand-kept files, and that strictness is the point" | spec:§10 |

### 10.2 `load` — the parser is the security boundary

**The step numbers here are this document's, not §8.5's**, and the mapping
is stated so that a citation of "this reference §10.2 step 4" resolves,
which no §8.5 step number would. §8.5 numbers
**four** steps: the byte-equal DDL gate (1), the data-statement grammar
(2), the loading posture and everything it wraps (3), and the mandated
fuzzing (4). Rows 1 and 2 below are §8.5's steps 1 and 2 unchanged; rows
**3–6 decompose its step 3** — the pragma posture, the required-rows
check, the version stamp, and the pre-rename battery, which §8.5 states as
one paragraph and this table splits because they fail differently; row 7
is its step 4.

| Step | Content | Provenance |
|---|---|---|
| 1 | The DDL block must **byte-equal the compiled-in canonical DDL** for the dump's schema version — "not 'look valid', byte-equal". A tampered trigger or CHECK body is thereby unloadable. **From schema v2 the same step additionally checks the header's `body_sha256`** against the SHA-256 of every byte after the header line (rev 3.132, amendment `verify-gains-an-install-partition-and-the-schema-moves-to-2`, task #169): a mismatch is this door's own hard refusal at exit 2, naming both digests and the recompute recipe. The field belongs to the **v2 header grammar** — a v1 dump carries none and is never asked for one, which is what keeps §8.6's old-dump hydration source loadable — and `load --force` does not relax it, `--force` governing the destination and never what this door accepts. It closes §8.5's dropped-row residue against **accident and not against malice**: a hostile author recomputes the digest alongside the dump | spec:§8.5, §8.1 |
| 2 | Data statements must match the serializer's exact grammar — `INSERT INTO <known-table> (<exact column list>) VALUES (...)` with literal tokens only, a token-shape whitelist with **no expression grammar at all**. Anything else — PRAGMA, ATTACH, expressions, unknown tables — is a hard refusal, **exit 2** | spec:§8.5 |
| 3 | Loading runs with `trusted_schema=OFF`, `cell_size_check=ON`, `mmap_size=0`, capped `sqlite3_limit` values; `SQLITE_DBCONFIG_DEFENSIVE` is unreachable through the pure-Go driver, which is why the whitelist parser is the primary defence | spec:§8.5 |
| 4 | `meta` validation, now in **three parts** where revision 1 recorded one. (a) Required rows: `load` refuses a dump whose `meta` lacks `schema_version` or `events_archived_through` — a *missing* row passes the grammar whitelist, so this is explicit — or whose `schema_version` row disagrees with the header. (b) **Closed key set** (rev 3.52; per-version since rev 3.132): any key outside the closed set **of the dump's own declared version** — v1's five, the eleven of v2 and v3, v4's twelve with `tracker_branch` (rev 3.219) — is a hard refusal naming the key and that version's set, **bounded** — the whitelist constrains statement shape, never key vocabulary, and the audit planted an `active_verb` row through the gap that bricked `epic close` on a UNIQUE constraint for the row's lifetime. The set is keyed by version because the door reads old dumps too (§8.6's hydration source), so a v1 dump carrying an `adopt.*` key is refused exactly as it was before schema v2 existed. (c) **Values** (rev 3.65): a `production_globs`, `idle_days` or `prime_cap` value outside the domain `config set` enforces is the same hard refusal, naming key and domain, "otherwise a crafted dump plants a value no verb could have written and R10's tamper argument goes silently void"; a legitimately old dump carrying a pre-canonical spelling refuses with the repair named. From schema v2 each `adopt.*` value is held to its §6.2 closed vocabulary **or the empty seed**, which is a value `config set` cannot write and the door must therefore admit — `init` writes six of them into every fresh dump. Parts (b) and (c) landed by task **#129** and are what the door now applies | spec:§8.1, §8.5 (amendments `load-validates-meta-against-a-closed-key-set`, `load-validates-the-configuration-values`) |
| 5 | The build stamps `PRAGMA user_version`/`application_id` from the `meta.schema_version` row, "without this stamp the next verb would take a current DB for an older one", and applies the §8.2 load guard | spec:§8.5 |
| 6 | Then Stage-0 verify plus what §8.5 calls **"the DB-only rule set of §7 `--fast`"**, its own parenthetical naming R6–R9 and R12 — "a boundary forgery or trail-less terminal state never survives to the rename" — then atomic rename. The enumeration is quoted as §8.5's label, not derived here, and it is narrower than §7's fast partition: `T-17` | spec:§8.5 |
| 7 | §16 mandates **fuzzing the parser**: it is the security boundary. This is the boundary `adr:0001` names as in-scope, in contrast to the filesystem containment it rules out | spec:§8.5, §16, adr:0001 |

The dump header's `schema_version` is normative for the loader: it selects
DDL(k)/whitelist(k) **before** parsing, "the `meta` row sits after the full
DDL block and cannot steer the parser" `spec:§8.1`.

## 11. What this document deliberately does not model

Provenance convention for this table only: rows whose exclusion is the
specification's carry its sections; rows whose exclusion is **this
document's own scope decision** are marked as such, since no specification
text could ground them.

| Out of scope here | Why | Provenance |
|---|---|---|
| Test design — switch coverage, pairwise sampling across entity-state factors | Phase 3's job; this document is the oracle those tests are derived from, not the tests | — (scope of this document) |
| Any claim about the implementation | The artifact's value is that it was written without reading it | — (scope of this document) |
| Deferred **verbs** and their machinery: `search`, `stats`, `events archive`, `gc`, `redact`, `story move`/`split`, priority/rank ordering, MCP, preupdate-hook auto-events, and the **`external` path class**. Two entries left this list with schema version 3, their deferrals lifted in §17: story-level artifact links (`story_artifacts`, E-ALINK; rev 3.153) and the schematic task↔story blocked-question link (`tasks.story`, E-TASK; rev 3.149) | Named deferrals: the verbs and the retention machinery have no v0 state. Two qualifications, because a card documents each and this reference §11 must not deny what a card records. The **`external` class**: what is deferred is the class *with its indirection* (`spec:§15 D1`); the bare *name* ships in v0 as one of the five documented opt-in classes an adopter may register with `paths set` (E-PATH, this reference §6.3). And **`gc`'s durable-role exclusion** names a `role` property that already binds v0 through `link archive`'s live-`home` guard and R13 (this reference §6.1, §6.2). Two reserved boundaries **do** bind v0 and are modeled: the events-archive dump boundary (`meta.events_archived_through` = 0, R9) and the D7-era `load` high-water guard | spec:§8.2, §9, §17 |
| `epic reopen` | Not deferred — **never**. Post-close work is V-rows; a revived goal is a new epic | spec:§5, §17 |
| Web UI; multi-writer merge; doc-lint for prose files; editing prose documents | Stated v0 non-goals; multi-writer is refused "never, by thesis" | spec:§1.1, §17 |
| The prose/authoring layer: the three durable-doc rules, the `PO:` prefix convention, DoD-as-a-command | Authoring conventions, prompt-enforced, explicitly **not** schema or verb gates — "no check distinguishes a command from prose" | spec:§2, §6.2, §9 |
| The harness integration's own configuration (the SessionStart hook JSON) | Modeled only where it touches entity state: the three-branch fallback and what each branch can and cannot report, and, from rev 3.131, the pre-branch guard that reports whether the git gate is live on this machine, and, from rev 3.133, the plain-text channel every branch writes on, which is what makes any of it reach the session | spec:§11.1 |
| Filesystem containment against a hostile clone | Out of scope by accepted decision; a finding that assumes a stricter boundary than §1.1/§8.5/§14 is a proposal to change the spec and travels the amendment flow. The same record keeps **two narrower classes in scope**, and this document models both rather than treating the ADR as an exclusion only. Class 1 — **repository-supplied** values reaching a `git` operation as an option rather than as data — covers the two the specification names: R5's `git cat-file` over `worklog.commits` (this reference §5.4) and `paths move --with-files`'s `git mv` over the dictionary's own roots — together with the `git ls-files -- <root>` transport precheck the amendment `git-mv-needs-a-tracked-file` puts beside it, the same roots across the same `--` boundary (this reference §6.1.1, §6.3). Class 2 — repository-supplied **text entering the database** — is bounded by the loader's whitelist and the write-time control-character rule (this reference §2.2, §10.2) | adr:0001 |

## 12. Spec-silent register

Every `SS-n` cited above, with the question it leaves open and the section
the silence sits in. All entries are `spec-silent: inferred, needs
ratification` by construction, so the third column is **not** a provenance
mark and carries no `spec:` token: it names where a reader would look and
find nothing, not a section that answers the question.

One exit exists and is not ratification. Where a later reading finds that
the specification **does** answer a question filed here — because a
section this document had not read against it settles it — the entry is
marked **withdrawn — answered: `<where>`**, naming that section, and its
text is rewritten to say what the answer is and where it lives. The id is
kept for numbering stability, its citing cells are rewritten to state the
answer rather than the silence, and the entry is cited by nothing as
live. This is the same device the tension register of this reference §13
carries for its own two exits, and it is declared here because a silence
that turns out to be filled must leave a trace: a register that quietly
loses an entry cannot be counted twice and compared.

**Revision 2 adds two shapes of that exit, declared rather than improvised
inside the rows that use them.** A silence can also be closed by evidence
that its *premise* was false — the question was well-formed only if the
specification said something it does not, and what the implementation does
instead **contradicts a spec sentence rather than filling a gap**. Such an
entry is withdrawn as **answered (code bug; task #N)**, naming the defect
record rather than a section, because the section it would have named is
the one the code breaks (`SS-34`). And an entry covering two shapes of one
question can be **narrowed**: the shape a later section answers is marked
answered inside the row, the shape still open stays live, and the row's
third column names only the surviving silence (`SS-31`). Both keep their
ids, and neither is ratification.

**Revision 3 adds the corpus fold-in.** A live entry now carries the code's
observed answer after its question, marked `audit:first-pass §4` or
`audit:second-pass §3`; an entry whose answer resolved as a defect names the
routed task instead. Neither is ratification, and no entry leaves the
register by either.

| Id | The open question | Where the silence sits |
|---|---|---|
| SS-1 | The JSON `error.code` token for refusals the specification does not name. The named set is **seven**, and this register states it once so the complement is countable: `busy` (§3.1, where the token is written out as `{"error":{"code":"busy"}}`), `format` (§6.2 `import`), `terminal` (§6.4), `not-found` (§6.1 resolution), `usage` (§3.2, §6.2), `not-closed` (§6.2 `worklog`), `epic-exists` (§7 R16). The count rests on tokens actually written as codes, not on the names of error *classes*: §6.1's exit-2 list reads "(busy, corrupt, usage)", and of those three `corrupt` is named nowhere as a code token — an asymmetry inside one sentence, and the reason this entry counts seven rather than eight. Every other refusal — trigger aborts, CHECK aborts, the WIP index, `rel add`'s refusals, the divergence refusal — carries an unnamed code. **The code's answer** (`audit:first-pass §4`): the complement observed by the audit, non-exhaustive by construction — `constraint` (every CHECK and every trigger abort, uniformly), `wrong-state`, `wip`, `use-reopen`, `dup-chain`, `not-terminal`, `cycle`, `bad-target`, `no-change`, `blocked`, `runnable`, `unknown-key`, `diverged`, `exists`, `stale`, `git`, `legacy-required`, `live-home`, `migration-interrupted`, `refused`, `error`, plus the verb-body `usage`. The second pass adds the observed distinct tokens `mismatch`, `chain`, `control-chars`, `containment`, `path-exists`, `future-date`, `date`, `dup-target`, `story-exists`, `status` and — with `SS-55`'s third gate branch — `migration-race` (`audit:second-pass §3`); the corpus line's "sixteen further observed tokens" counts per-zone contributions: sixteen reduce to thirteen distinct, of which two are among the specification's named seven and one (`blocked`) was already in the first-pass complement — ten new tokens from the zones, and `migration-race` rides in from `SS-55`'s third branch, outside the sixteen (the fold-in record carries the arithmetic). The named-**seven** count above is unchanged: `legacy-required` is code-chosen, not spec-named | §6.1 |
| SS-2 | What a verb does with a **status self-edge** (`OLD.status = NEW.status`, which every transition trigger permits): no-op, refusal, or a rewrite plus an events row. Scoped to status columns and to the events row; repeats of non-status operations are `SS-35`, and the **worklog** row a rewriting `story done` self-edge would append is `SS-56`, being neither. **The code's answer** (`audit:first-pass §4`): per entity. On **epics** the answer splits by verb since task #127 landed §6.4's terminal precheck: an `activate` or `pause` self-edge is an unconditional rewrite — the UPDATE re-runs and `status_note` is overwritten — plus a fresh `events` row, while `dissolve` on a DISSOLVED epic refuses `terminal` ahead of any rewrite, so that self-edge is no longer the first pass's rewrite-plus-cascade. On **tasks** `set-status` performs the same rewrite-plus-event, with the DUPLICATE case special. On **stories** every self-edge is refused: `wrong-state` from the `sources` precheck for the five `moveStory` verbs, and `wip` — naming itself — for `start` | §5, §6.2 |
| SS-3 | `reopen` against a non-terminal task; the catalog gives it the terminal→OPEN role without saying what it does elsewhere. **The code's answer** (`audit:first-pass §4`): `reopen` on any non-terminal task refuses uniformly — `not-terminal`, "#N is STATUS; reopen only reopens terminal tasks", exit 1. The second pass corrects the precedence: the terminal-**epic** guard runs *before* the status switch (`internal/verb/tasks_status.go@defb49f:403` against `:406`), so a non-terminal task homed to a terminal epic refuses `terminal`, not `not-terminal` — also a site of `SS-57` (`audit:second-pass §3`) | §6.2 |
| SS-4 | Whether `story ready` is refused on a BLOCKED story. The matrix permits BLOCKED→READY, and this document assigns that edge to `unblock --resolution` — an assignment **derived from the matrix's shape**, BLOCKED having exactly one non-DISSOLVED out-edge, not stated by the catalog: §6.2's `story` row names the flag and what it records and never names `unblock`'s target status. **The code's answer** (`audit:first-pass §4`): yes — `story ready` on a BLOCKED story is refused `wrong-state`, `sources=[PLANNED]`; BLOCKED→READY belongs to `unblock` alone, exactly as this document inferred | §5, §6.2 |
| SS-5 | Whether `story unblock` clears `stories.blocked`, or only moves the status. **The code's answer** (`audit:first-pass §4`): it clears it — `unblock` empties `stories.blocked` in the same UPDATE as the status flip | §6.2 |
| SS-6 | Whether `story unblock` is refused on a PLANNED or READY story (both edges are matrix-legal). **The code's answer** (`audit:first-pass §4`): both are refused — `unblock` on a PLANNED or a READY story is `wrong-state`, `sources=[BLOCKED]` | §5, §6.2 |
| SS-7 | The verb → `events.event` mapping **as a whole**. **Eight** fragments are stated and are not silences: `block`/`unblock` write `event='story'`, the reason or resolution riding in `detail` (§5.9, §6.2); `reopen` "logs `reopen`" (§6.2); an auto-unpark on a status transition is events-logged (§5.5); the `paths` verbs write instance-scoped `paths` events whose entity carries the affected token verbatim (§5.9, §7 R8); `config set` is events-logged and its events are instance-scoped in the same clause (§5.9, §6.2); the skip marker is converted into a `gate-skip` events row, likewise instance-scoped (§5.9, §6.2); `import` writes a row per terminal entity plus a per-epic row (§6.2, §10); and R16 discriminates a verb-closed epic by "an `epic` event carrying the close stamp" (§7). The `paths` fragment is named symmetrically with the other two instance-scoped families in the same sentence, which is what makes the count eight. What no section gives is the mapping itself — which of the 19 enum values each remaining verb writes, `story ready`/`start`/`done`/`dissolve` among them (this reference §5.3.1), and what `detail` carries where the contract's three named shapes do not reach. **The code's answer** (`audit:first-pass §4`): the story fragment only — all six story verbs write `event='story'`. The second pass fixes the `detail` shapes, which are prefixed rather than bare: `add: <title>` for `add`, the bare subverb for `ready` and `start`, `block: <reason>` for `block` — only `unblock`'s resolution rides as verbatim user text — `done: <commits>; gate: <gate>` for `done`, and `dissolve: <why>` for `dissolve` (`audit:second-pass §3`). The full verb→event mapping was answered only where the audit's zones met it and was never compiled exhaustively, so the silence stands | §5.9, §6.2 |
| SS-8 | Whether `parked` survives an `edit`, including `--epic` and `--detach`; only *status transitions* are stated to clear it. **The code's answer** (`audit:first-pass §4`): `parked` survives every `edit`, `--epic` and `--detach` included; only status transitions clear it | §5.5, §6.2 |
| SS-9 | Which operations bump `tasks.updated_at`. Still a silence, and revision 2 records the one part of it the amendment flow has since settled: `edit`'s **flag-presence and repeat semantics** are now stated — an optional string flag counts as *given* only when its value is non-empty, so an explicit `--flag ""` neither sets nor clears (clearing travels a dedicated route), and a value flag whose supplied value equals the stored one refuses `no-change` — with **`--detach` as the stated exemption**, the idempotent repair that writes and logs its event even when the task is already unhomed `spec:§6.1`, `spec:§6.2` (rev 3.50, amendment `edit-flag-presence-and-no-change-are-stated`). The consequence for this entry: `edit` bumps `updated_at` only on a real change, and `--detach` is the instance that bumps without one. What no section still states is the mapping for every other operation. **The code's answer** (`audit:first-pass §4`): the observed bump map — `create`, `set-status` (self-edges included), `reopen`, `park` and `unpark` (idempotent repeats included) all bump `updated_at`; `rel add` and `rel rm` never touch it; and `edit`'s real-change-only rule is the one this row already states | §5.5, §6.1, §6.2 |
| SS-10 | How `story add` allocates the S-id — the verb takes `SLUG` and `--title` only. **The code's answer** (`audit:first-pass §4`): `story add` allocates `MAX(CAST(substr(id,2) AS INTEGER))+1` per epic and renders it `S%d` — max plus one, gaps ignored | §6.2 |
| SS-11 | Which operation inserts the `artifacts` row; `link` is the only candidate producer in the catalog and the specification never says it inserts — though since rev 3.151 the `link` row presupposes it, `--note` reaching `artifacts.note` "only when this same call creates the artifact row"; the entry stays live, a presupposition not being the statement. **The code's answer** (`audit:first-pass §4`): `link` is the sole production inserter of `artifacts` rows; no `import` and no `load` path touches the table | §5.8, §6.2 |
| SS-12 | The refusal shape of `criteria met` on a runnable criterion, and whether any path can correct a criterion's text (no `edit` flag; no delete). **The code's answer** (`audit:first-pass §4`): `criteria met` on a runnable criterion refuses `runnable`, "criterion N is runnable; `criteria check` is its only judge", exit 1; and no path corrects a criterion's text (`T-7`). **The second half is now answered by a landed amendment** (rev 3.83→3.84, `a-criterion-can-be-corrected`, task **#65**): `criteria edit SLUG SEQ --text|--criterion T` corrects the text in place at the same `seq`, resetting `met` and `evidence` on the edited row and refusing `no-change` when the new text equals the stored one; the first half is unchanged — the runnable refusal stands, and this door gives the operator a way to fix the *command*, never a way to attest it by hand | §5.4, §6.2 |
| SS-13 | `criteria check` on an epic with **no** runnable criterion at all: §6.2 states what `check` does with the criteria it finds and never what it does with none. **Not** the exit code on the terminal-epic path — that is stated: "exits 1 on any failure" is a clause of the verb's contract, and the terminal carve-out is scoped by its own reasoning to persistence ("records NOTHING … because persisting would overwrite the acceptance record"), so it does not reach the exit code. **The code's answer** (`audit:first-pass §4`): exit 0, silent, and it still writes its `criteria` events row, `check: 0 line(s), failed=false`. The terminal-epic branch is not a ratification candidate: it resolved as defect **#122** — that run records an events row and regenerates the derived pair while printing that it recorded nothing — so the branch travels as a task (`audit:second-pass §2.1`) | §6.2 |
| SS-14 | The **shape** of `epic close`'s refusal on an already-CLOSED epic — its message, its JSON code, and whether it reads like the BACKLOG refusal. **Not** whether it refuses: §6.2 names the verb's admissible sources exhaustively, "`close` works from ACTIVE or PAUSED", excluding BACKLOG with a reason, so CLOSED is outside the set and the refusal is verb-level. What no section supplies is a mechanism, and the *schema* supplies none: the matrix permits the self-edge and the close gate's `active_verb` condition is satisfied by the verb itself. **The code's answer** (`audit:first-pass §4`): the re-close of a CLOSED epic refuses `blocked`, "epic:S is CLOSED; close works from ACTIVE or PAUSED", exit 1. The second pass corrects the first pass's superset reading: the BACKLOG refusal is not that message with a clause added — it reads only "epic:S is BACKLOG — it never ran; dissolve it instead" and drops the admissible-source half entirely; the two are exclusive branches (`internal/verb/epics.go@defb49f:447-452`) (`audit:second-pass §3`) | §5, §6.2, §6.4 |
| SS-15 | How close condition (2) reads a story with **no** worklog row at all. **The code's answer** (`audit:first-pass §4`): such a story is invisible to condition (2) — never selected, never a blocker; a DONE story in that state is caught by condition (5) instead | §6.4 |
| SS-16 | `paths set` against an existing (class, scope) — re-root, refuse, or duplicate `paths move`; whether `ephemeral`/`note` stay mutable; whether `paths set` creates the root directory the way `init` does. **The code's answer** (`audit:first-pass §4`): it upserts — re-roots the row and overwrites `ephemeral` and `note` — and it does not create the root directory. The second pass names the consequence: `pathsSet` calls no `MkdirAll` anywhere, so registering a class turns R2 red on the very next `verify` — "path root %q (%s) does not exist" — R2 stating every dictionary row and carrying no ephemeral exemption, unlike R3 (`audit:second-pass §3`). **The upsert half is now ratified** (revision 8; rev 3.72→3.73, amendment `paths-set-is-the-upsert`, task **#118**): `paths set` on an existing (class, scope) **is** the upsert — it re-roots the row and rewrites `ephemeral` and `note` **from the flags as given**, so an omitted flag clears the value the row held, the invocation stating the whole row; re-setting is therefore also the repair route for a mistyped `--note` or a wrongly-`--ephemeral` row, the dictionary having no delete. The `paths` event now records the re-root as `old→new`, both roots bounded. That answers two of this entry's three questions. **The third is now answered too, and this entry closes** (revision 16; rev 3.84→3.85, amendment `paths-set-does-not-create-the-root`, joint ruling on tasks **#171** and **#37**): `paths set` does **not** create the root directory — neither arm of the fork is taken, a `MkdirAll` greening only the machine that ran the verb (an empty directory is tracked by nothing, while `init` writes a tracked README into each seeded root) and a refusal repealing §6.2's sanctioned no-`--with-files` red window and locking the ratified re-set repair route. Instead the door **warns on STDERR** when the root does not exist — same stream, same exit 0, row written, the predicate and the base R2's own — and R2 keeps reporting the row until the directory exists. That a freshly registered class turns R2 red is therefore the stated contract, announced at the moment it is created rather than met at the next `verify` | §5.2, §6.2 |
| SS-17 | `sqlite_sequence` constraints and deletion semantics; the schema declares nothing over it. Through revision 47 one reading reached it — §5's schema-gates comment then closed on "every other table: a BEFORE DELETE refusal trigger", which read literally covered every table the enumeration omits, this one included, the same literal reading `T-1` applied to `meta`. Since rev 3.162 §5 writes its triggers out and none names this table (amendment `the-schema-section-is-gated`), so that reading is gone and the entry is the plain silence it always held beside it. **The code's answer** (`audit:first-pass §4`): nothing is declared over `sqlite_sequence` in code either — no CHECK, no trigger; only `load`'s seeding and R9's read touch it. The silence is mirrored, not resolved | §5, §8.1 |
| SS-18 | Whether `import` can create artifacts, artifact links or task links. `--format md-table`'s five sections are enumerated exactly and write none of the three; `--format json` is described only as carrying "every section the importer writes", an open set the specification never enumerates — so for the JSON reader the exclusion could not be read off the text at all. **The code's answer** (`audit:first-pass §4`), true until rev 3.130: `import` created none of the three under either reader — the corpus struct lacked the fields and the JSON decoder uses `DisallowUnknownFields`, so a stray `"artifacts"` key was refused — and the only `task_links` row it ever wrote was the `duplicates` pair riding `dup_of`. **CLOSED for the JSON reader at rev 3.130** (amendment `corpus-tasks-carry-links-and-artifacts`, task **#242**): a JSON task row's `artifacts[]` creates `artifacts` and `task_artifacts` rows and its `links[]` creates `task_links` rows of type `depends`/`relates`/`supersedes`, both resolved and refused exactly as a live `link`/`rel add` call is; `duplicates` stays `dup_of`'s alone and `epic_artifacts` gains no corpus-time writer. The **md-table** half of the answer is unchanged and is what remains of this silence: its struct still lacks both fields and `knownColumns` defines no heading for either, by the same nested-array limit that keeps an epic's `criteria` JSON-only | §6.2, §10 |
| SS-19 | Whether any verb other than `prime` reports the `instance` field. **The code's answer** (`audit:first-pass §4`): no verb but `prime` reports `instance` — it holds the only `instance.Digest` call site | §11.1 |
| SS-20 | Whether the close-**provenance** scoping reaches `--corrects` rows on an epic that arrived CLOSED through `import`. **The code's answer** (`audit:first-pass §4`): moot as scoped — no epic-status check and no provenance check exists on the `--corrects` path at all | §6.4 |
| SS-21 | Whether default listings (`list`, `epic list`, `epic show`) include terminal entities. **The code's answer** (`audit:first-pass §4`): they do — `list` includes DONE, WONT-DO and DUPLICATE, only LABEL being hidden and reopened by `--labels`; `epic list` and `epic show`'s stories and criteria are unfiltered | §6.2 |
| SS-22 | What removes `instance.salt`, and whether anything detects its replacement. **The code's answer** (`audit:first-pass §4`): nothing removes `instance.salt` and nothing detects its replacement; the only touch points are create-if-absent and read. The second pass upgrades that to an observed consequence: deleting the file silently regenerates it and the reported instance digest changes with no notice, no warning and no event — the digest flip was observed — while an empty file, an unreadable file and a directory at the path are all `decided=true, ok=false`, the omitted-field outcome, never a fallback digest (`audit:second-pass §3`) | §11.1 |
| SS-23 | **Withdrawn — answered: §16 with §6.1.** The question was what `init` does to an existing `instance.salt`. §16 states the general property outright — "it does not make `init` overwrite anything (the non-overwrite property is what makes `init` safe to re-run on a live repository)" — and §6.1 removes the case from `init`'s reach in the first place, salt generation at `init` having been considered and **rejected** by name, so the file is `prime`'s alone to create. The citing cell in E-SALT (this reference §7.2.1) states the answer with those anchors instead of citing a silence. The id is kept for numbering stability; nothing cites it as live | (formerly §6.1, §9 — answered at §16) |
| SS-24 | Whether a **verb-level** IN-PROGRESS requirement exists on `story done` at all. The question is the rule's *existence*, and what turns on it differs by row: where the matrix already refuses the transition — PLANNED, READY, BLOCKED, DISSOLVED — the only open part is which layer speaks first, and the outcome is a refusal either way; on the IN-PROGRESS row the matrix permits the edge, so nothing in that row turns on the answer. No row's outcome changes with it, which is why this is one entry and not five. **The code's answer** (`audit:first-pass §4`): effectively yes at the verb layer — `story done`'s `sources=[IN-PROGRESS]` refuses every other source `wrong-state` before the matrix would speak | §6.2 |
| SS-25 | **Withdrawn — answered: §6.1 with §11.2.** The question was whether `story block`'s status flip and its worklog row are one transaction, on the premise that atomicity is stated for `done` only. §6.1's write-verb sequence states it generally — "transaction (mutate + events)" for every write verb — and §11.2's parenthetical, "`story block` writes the story-side pair; the task moves by its own verb — no transaction spans both", is coherent only if that story-side pair is itself inside one transaction. The premise was false. The citing text in E-STORY (this reference §5.3.1) states the answer with those anchors. The id is kept for numbering stability; nothing cites it as live | (formerly §6.2 — answered at §6.1, §11.2) |
| SS-26 | The message shape of CHECK aborts generally, and of the `events` no-update/no-delete trigger pair. **The trigger-pair half is answered: §5 (rev 3.162, amendment `the-schema-section-is-gated`)** — the section writes out `events_no_update` and `events_no_delete`, each raising `events is append-only`, where it had abbreviated them as "events: same pair"; the entry is narrowed to the CHECK-abort half. **The code's answer** (`audit:first-pass §4`), in three parts. (1) The `events` pair's message is `'events is append-only'` for both triggers. (2) The generic CHECK-abort shape, answered empirically: the driver's own text rides to the caller verbatim — `constraint failed: CHECK constraint failed: <predicate source text> (<extended code>)` — with JSON code `constraint` and exit 1, the multi-line predicate source echoed newlines and indentation included (probed on the `epic_artifacts` role CHECK) (`audit:second-pass §3`). (3) The story DoR CHECK's abort, the first pass's one stated unfilled gap, was captured: `constraint failed: CHECK constraint failed: NOT (status = 'IN-PROGRESS' AND blocked <> '') (275)`, code `constraint`, exit 1 — and, correcting the first pass, the state **is** reachable: not through the verbs and not through either import reader, but through the §8.5 `load` door, whose whitelist admits a `stories` row carrying a non-empty `blocked` alongside a non-IN-PROGRESS status (`audit:second-pass §3` — whose compressed line says "alongside IN-PROGRESS", a slip its own underlying finding corrects, the CHECK forbidding exactly that pair; the reconciliation is recorded in the fold-in record the revision note names). From a BLOCKED source the matrix trigger speaks first instead — `illegal story transition BLOCKED -> IN-PROGRESS (1811)`. **The contract half is now ratified** (rev 3.69, amendment `constraint-refusals-compose-their-messages`, owner ruling on task **#113**): a constraint-class refusal carries a message **composed by the tool**, naming the entities and the conflict, and the driver's raw text is not surfaced — exit codes and JSON codes unchanged. **The artifact-link class has since landed** (revision 8; tasks **#113**/**#156**, hardening S6 batch B5-L2): `link`'s out-of-vocabulary `--role`, its duplicate `(task, artifact)` pair and its dangling task/artifact FK each carry a message the tool composes, naming the entities and the conflict, with no driver text, no embedded DDL and no extended code — `internal/verb/artifacts.go`, pinned by `TC-REG-19`. The observations above stay recorded as what the binary does at the **remaining** pass-through sites, which land as their batches touch them; the entry stays live on that narrowed gap alone. **The three sites task #28 named have since landed too** (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`): `park` on a non-parkable status, `set-status` into and out of LABEL, and each of `import`'s five INSERT sites now compose their own message, naming the task or the corpus row, with no driver text and no extended code — pinned by `TC-REG-41`, `TC-REG-42` and `TC-REG-43`. **`set-status`'s out-of-vocabulary target has since landed too** (amendment `set-status-refuses-a-status-outside-the-vocabulary`, task **#285**): a positional the closed task-status set does not contain is screened by the verb, its refusal naming the task, the token and the vocabulary, with no driver text and no extended code — pinned by `TC-REG-52`. The gap this entry stays live on is now the **residue the §8.5 `load` door reaches**: part (3) above, the `stories.blocked` CHECK, which no pre-check touches and which `TC-STORY-25` and `TC-DIM-10` keep pinned as the proof that the backstop still speaks | §5, §6.1 |
| SS-27 | Whether `dump` also rewrites `STATE.md`; the hook invokes `dump` and `state` separately while a write verb's tail regenerates both. **The code's answer** (`audit:first-pass §4`): no — `dump` writes `dump.sql` and its sidecar only, and `STATE.md` is `state`'s alone; the write-verb tail regenerates both, but the two verbs do not cross | §6.1, §6.2, §9 |
| SS-28 | The exit code and JSON code of **two** refusals this document meets as bare "refuses": the §8.4 divergence refusal, and plain `load`'s refusal of an existing database ("it builds the DB when none exists and refuses any existing one" — §11.1, stated with no code and no exit). §6.1's classes place both at exit 1 by inference only, and neither carries a named token, so both fall into `SS-1`'s complement. **The code's answer** (`audit:first-pass §4`): both exit 1 — the divergence refusal carries `diverged`, and plain `load` against an existing database carries `exists` | §6.1, §8.4, §11.1 |
| SS-29 | `stale --quiet` semantics; only `verify --quiet` is specified. **The code's answer** (`audit:first-pass §4`): `stale --quiet` is silent at exit 0 when the tree is clean, and prints `{"code":"stale","message":"N stale artifact(s)"}` at exit 1 when it is not | §6.2, §7 |
| SS-30 | **Withdrawn — answered: §9 (rev 3.47).** The question was `init --force`'s semantics, the flag sitting in the catalog and defined nowhere. §9 now defines it: on a clone (tracked dump, no local database) it **refuses exactly as plain `init` does** — the flag does not bypass the clone door, `load` is that door; on an existing tracker, where plain `init` refuses `exists`, it proceeds by opening the database **read-only** and regenerating only the derived pair and the sidecar, writing and dropping no entity row; generated scaffold documents keep the never-overwrite rule with or without it, an absent one created and a present one untouched. Two riders belong to the answer: the **hook scripts are the stated exception**, `.selftracked/hooks/` being rewritten unconditionally on any run that proceeds, so a local edit to a generated hook does not survive; and in the externally-diverged state `--force` regenerates the pair from the local database, the local-DB-is-good recovery performed explicitly by an operator (amendment `init-force-is-defined` with its second-pass addendum). The citing cells in E-SCAFFOLD (this reference §7.7) state the answer. The id is kept for numbering stability; nothing cites it as live | (formerly §6.2, §9 — answered at §9) |
| SS-31 | **Narrowed at revision 2: shape (b) is answered, shape (a) remains.** The entry covered R11 against a hook location that does not exist, in two shapes. **(b) — a `core.hooksPath` still naming `.selftracked/hooks` after that directory was deleted — is answered: §7 R11 (rev 3.48).** The rule's first clause now carries an existence-and-mode condition: "being" `.selftracked/hooks` means resolving, against the repository root, to a directory holding both generated hooks as **executable** files, "never matching the path string", and a location that does not exist, holds no hook file, or holds a non-executable one is reported per hook exactly like an unchained one — "a dangling `core.hooksPath` still naming `.selftracked/hooks` is the exact condition this rule exists to warn about and must never satisfy it by name" (security-class amendment `r11-requires-the-location-to-exist`; check and fixtures landed by task #126). **(a) — a repository with no `.git` at all — stays a silence**: the effective location is `core.hooksPath` when set, else `.git/hooks`, and where neither exists nothing in §7 or §9 says what R11 reports; the state is reachable, `init` resolving `.selftracked/` against the working directory without requiring a git repository. The first-pass audit records the code's answer as a ratification candidate: not a per-rule advisory but an **environment refusal** — R5's precondition error, whose path R11 shares, aborts the whole run, `{"code":"error"}`, exit 2. The *chained-line* half was never a silence: §9's existence guards make both printed lines no-ops after `.selftracked/` is deleted | §7 (shape (a) only; shape (b) answered at §7 R11) |
| SS-32 | Whether `stories.blocked` can be non-empty while the status is not BLOCKED (the DoR check would be redundant with the status if not). **The code's answer** (`audit:first-pass §4`): not by the verbs — every story verb rewrites `blocked` consistently with the status it moves to. The second pass narrows the producers: the state is unreachable through the verbs **and** through both `import` readers, the corpus story row carrying no `blocked` field in either, so the only producers are raw SQL and the §8.5 `load` door — which is the route by which `SS-26`'s answer was reached (`audit:second-pass §3`) | §2, §5.7 |
| SS-33 | Whether `dump --stdout` updates the sidecar. **The code's answer** (`audit:first-pass §4`): no — `dump --stdout` returns before `WriteFiles`, so neither the dump file nor the sidecar moves | §8.4 |
| SS-34 | **Withdrawn — answered (code bug; task #97).** The question was whether `totals.triage` counts parked NEEDS-TRIAGE tasks, and it rested on a premise this document took from §6.2's `park` row — that `triage[]` itself excludes them. The premise is false: neither the list nor the count applies any parked exclusion, so the refinement loop's stop condition ("re-prime until `totals.triage` reaches 0") cannot terminate while any triaged-later task is parked. The answer therefore contradicts a spec sentence rather than filling a silence, which makes it a defect and not a ratification candidate; it is filed as task **#97** and this entry leaves the register as answered rather than staying open for a sentence that already exists. The id is kept for numbering stability; nothing cites it as live | (formerly §6.2, §11.1, §11.3 — resolved as a defect against §6.2's `park` row) |
| SS-35 | What a verb does when asked to **repeat an operation whose effect already holds** — `unpark` on an unparked task, `link archive` on an archived artifact, `link unarchive` on an artifact that is already live, `criteria met` on an already-attested criterion (and whether its evidence is overwritten), `gate skip-mark` with a marker already present. Distinct from `SS-2`, which is about a status column's self-edge reaching the transition trigger; these operations reach no matrix at all. Two instances are decided and recorded here rather than left to the general silence. **`edit --detach` on an already-unhomed task**: stated as the **exemption** from the `no-change` refusal that value flags carry — an idempotent repair that writes and logs its `edit` event with empty old and new values `spec:§6.1`, `spec:§6.2` (rev 3.50, amendment `edit-flag-presence-and-no-change-are-stated`). **`link archive` on an already-archived artifact**: not a uniform repeat but role-dependent — a no-op success unless the artifact still carries a live `home` link, where it re-refuses `live-home` (this reference §6.1.1) `audit:first-pass §2.3 (D-1)`. **The code's answer** (`audit:first-pass §4`) for the remaining operations, non-uniform in the same way: a repeated `unpark` succeeds and writes a fresh events row; a repeated `criteria met` succeeds and silently overwrites the evidence; a repeated `link unarchive` is a silent no-op; and a repeated `gate skip-mark` silently overwrites, the recorded moment being last-wins | §6.2 |
| SS-36 | How `criteria add` allocates `seq` — the primary key is `(epic, seq)` and `criteria met SLUG SEQ` requires one, while `criteria add` takes only `SLUG` and the text flag. The mirror of `SS-10`. **The code's answer** (`audit:first-pass §4`): `criteria add` allocates `seq` as `COALESCE(MAX(seq),0)+1` per epic, inside the INSERT itself | §5.4, §6.2 |
| SS-37 | Whether `edit` may rewrite a **terminal story's** fields on a non-terminal epic. §6.4's guard is keyed to the *epic's* status, and §6.2's `edit` row carries no story-status clause. **The code's answer** (`audit:first-pass §4`): it may — `edit` rewrites a terminal story's fields freely on a non-terminal epic, no story-status guard existing at all, only the epic's | §6.2, §6.4 |
| SS-38 | The link and relation **edge cases**, and the status guards nothing states: `link` naming a `(class, scope, relpath)` that already has an `artifacts` row (the natural key is UNIQUE); `link` re-naming an existing `(task, artifact)` or `(epic, artifact)` pair with a different `--role` (the pair is the primary key and `role` an ordinary column); `unlink` of a link that does not exist; `rel rm` of an edge that does not exist; whether `rel rm` or `unlink` is conditioned on the task's status at all — §6.2 states no guard for either, at any status; and, on the creation side, whether `rel add` guards its **source** endpoint's status, §5.6 stating its refusals for `depends`/`supersedes` **targets** only, so a LABEL or DUPLICATE row may be the source of an edge whose target it could never be. Each is an absence rather than a stated permission. **The code's answer** (`audit:first-pass §4`): `unlink` and `rel rm` of a nonexistent edge refuse `not-found` by rows-affected, neither carries any status predicate, and `rel add` guards the target endpoint's status only — so a LABEL row can source a `depends` edge. The second pass supplies the remaining facets: re-naming an existing `(task, artifact)` pair with a different `--role` is **refused** — `constraint`, exit 1, the statement being a plain INSERT with no upsert, so the role is never updated — while an existing natural key is silently reused by resolve-or-create; `link` and `unlink` carry no status guard in either direction and succeed against a DONE task and a DISSOLVED epic; and `rel add` resolves the **target** endpoint before the source, so a call naming two nonexistent ids reports the target's id (`audit:second-pass §3`) | §5.6, §5.8, §6.2 |
| SS-39 | Whether `paths move` records anything on the **artifact side**. It re-roots the dictionary row and optionally moves files; artifact rows hold class-relative relpaths, so resolution moves with the root — but whether any artifact-side row, event or count reflects the re-rooting is unstated. **The code's answer** (`audit:first-pass §4`): nothing artifact-side — `paths move` performs one UPDATE on the dictionary row, with no artifact write and no artifact event | §5.8, §6.2 |
| SS-40 | Which reader `import` uses when `--format` is omitted; the signature offers `md-table\|json` and names no default, while the two carry different corpora. **The code's answer** (`audit:first-pass §4`): an omitted `--format` selects by content sniffing — a trimmed leading `{` selects the JSON reader, anything else the md-table reader | §6.2, §10 |
| SS-41 | The value `log --limit N` takes when the flag is omitted. **The code's answer** (`audit:first-pass §4`): bare `log` is unlimited — the whole trail — while `--limit N` returns the last N re-sorted chronological. The second pass refines the boundary: any value of zero or less, an explicit negative included, is unbounded, the gate reading `if limit > 0`; and a non-integer is a dispatcher parse error at exit 2 (`audit:second-pass §3`) | §6.2 |
| SS-42 | The `--since` default when `stale` is invoked bare. The generated pre-commit passes `--since HEAD` explicitly, which states the hook's choice and not the verb's. **The code's answer** (`audit:first-pass §4`): bare `stale` diffs against literal `HEAD` — `git diff --name-only HEAD` — so the hook's explicit choice is also the verb's default | §6.2, §9 |
| SS-43 | **Withdrawn — answered: §9 (rev 3.57).** The question was how the staging files are named and what becomes of one a crash orphans. §9 now names **four** patterns — `.selftracked/db.sqlite.load-*`, `.selftracked/dump.sql.tmp-*`, `.selftracked/STATE.md.tmp-*` (inside the instance since amendment `the-ignore-file-lives-in-the-instance`, rev 3.163, renamed to `STATE.md` at its resolved location), and `.selftracked/instance.salt.tmp-*` — correcting this register's own "all three producers", obliges the generated ignore set to cover **every** pattern rather than catching some by prefix accident (the template update landed with task #133), and states the orphan's disposition: inert, gitignored, read by nothing, swept by no verb, removal manual until `gc` ships, safe because every producer opens a fresh `CreateTemp` name and none re-reads a staging path (amendment `staging-files-are-gitignored`). The citing text in this reference §7.8 states the answer. The id is kept for numbering stability; nothing cites it as live | (formerly §8.3, §8.5, §8.6 — answered at §9) |
| SS-44 | What the `make gates` drift step does when an installed copy is **missing** rather than different. §16 states the byte-for-byte comparison, the pair list (three pairs at the time this silence was recorded; five once the hook pair joined it with the amendment `the-hook-copies-are-gated`, spec rev 3.118, task **#199**; the two hook pairs alone since `the-tracker-arrives-as-a-plugin`, spec rev 3.166 — changes of the figure and not of the silence) and a red fixture for a planted divergence, none of which covers an absent side. Distinct from `SS-30`, which is `init --force`'s undefined semantics. **The code's answer**, the completed failure-direction matrix (`audit:first-pass §4` for the missing-copy direction, `audit:second-pass §3` for the rest): a missing **installed copy** fails the drift gate exactly like a byte mismatch — "DRIFT … is missing", `failed=1`, exit 1; a missing **template** raises a pair-table error rather than a DRIFT, exit 1; with both sides missing only the template error prints, the row's `continue` ending it there; an empty pair table reports "nothing was compared" at exit 1, on the comparison run only, `--list` short-circuiting earlier and exiting 0; a symlinked or otherwise irregular component on **either** side of a pair turns the run red at the first such component; a malformed row exits 1; and a row bearing `..` refuses the whole run, `--list` included | §16 |
| SS-45 | **Withdrawn — answered: §9 (rev 3.46).** The question was where a configuration key's value comes from before any `config set` writes it, on the reading that §9's list seeded the `meta` **system** rows only. §9 now names the seeding it always performed: `init` writes the two system rows **and the three configuration keys at their §5.1 defaults**, "so a configuration key is never absent in a database `init` produced, and no reader needs a fallback" (amendment `init-seeds-the-configuration-defaults`). The register's second half — what R10(b) and `prime` read when a row is missing anyway — is answered in the same sentence and deliberately **not** unified: a database reaching a verb with a key absent (raw SQL, a legacy artifact) meets three stated, uncoordinated behaviours — R10 reports an infrastructure failure, `prime` falls back silently to the seeded `prime_cap` default, and the post-commit untraced-production warning silently disarms. The citing cells (E-META's Creation, this reference §5.1.3's R10(b)) state the answer. The id is kept for numbering stability; nothing cites it as live | (formerly §5.1, §6.2, §9, §11.1 — answered at §9) |
| SS-46 | Whether a **passing** `criteria check` flips a runnable criterion's `met` `0→1`. §6.2 states that the check "records pass/fail + timestamp as evidence" and that it "flips `met` 1→0 on a failing re-run"; the opposite direction is stated for `criteria met` alone, which refuses runnable criteria — so no sentence names the writer. **Counter-evidence, recorded because it is strong**: that same clause presupposes the flip. A failing "**re-run**" flipping `1→0`, glossed "regressions cannot stay green", requires `met = 1` to be reachable for a runnable criterion, and the only candidate writer on that side is a passing check — `criteria met` being refused there by name. So the reading that no such writer exists survives only on a literal-enumeration test, and this entry is a silence about *wording* rather than about design. `T-20` once carried the consequence as a tension and is **withdrawn — misfiled** for exactly this reason. **The code's answer** (`audit:first-pass §4`): yes — a passing `criteria check` flips `met` `0→1`, `runOne` writing it whenever it is persisting, and it is the only writer of `met = 1` for a runnable criterion, so the counter-evidence reading recorded above was right. The entry stays live: what is unstated is the wording, and only a ratified sentence closes it | §5.4, §6.2, §7 |
| SS-47 | Whether `link unarchive` carries any guard. `link archive` has one — it warns and requires `--force` against a live `home` — and §6.2 states nothing at all for the reverse direction: no `--force`, no warning, no condition on the artifact, its links or their roles. **The code's answer** (`audit:first-pass §4`): none of any kind — `link unarchive` carries no flag, no live-home check and no condition | §6.2 |
| SS-48 | The ordering and any cap of the listing surfaces that state neither. Several **do** state one, which is what makes the rest a silence rather than a convention: `stale` is "ordered path ASC (deterministic)"; the two views carry `ORDER BY id` in their own DDL, and §6.2's `ready` row restates it as "id order"; `state` renders "fixed sections, fixed ordering, last 10 events"; and `prime` caps its backlog-type lists at `prime_cap` in stated orders — id ASC, `stale[]` path ASC, slug ASC for epic lists — while `sprint_goals[]`, `epics_active[]` and `notices[]` are never capped. The surfaces stating neither are `paths ls`, `config ls`, `epic list [--active]`, `log` beyond the entity filter its index serves, and `rel tree` / `rel cycles` — and `list`, whose §6.2 row states nothing: `v_backlog`'s `ORDER BY id` is the **view's** property and no section ties the verb to the view. `epic show` is **not** in that set for its artifact list: §6.2 states "ordered class → scope → relpath" for `epic show` in the same clause that states it for `show`. What `epic show` states no order over is its criteria and stories, and no cap over anything. A dictionary, a key set, an epic list, an events trail or a link graph large enough to need an order or a cap is excluded nowhere. **The code's answer** (`audit:first-pass §4`): every surface named here as silent resolves deterministic and uncapped — `list` and `ready` by id ASC; `paths ls` by class then scope; `config ls` by key; `epic list` by slug; `epic show` its stories by id, its criteria by seq and its worklog by seq; `log` by seq ASC, the limited form re-sorted ASC; `rel tree` by type then by rendered ref lexicographically, so `#10` precedes `#2`; and `rel cycles` by numeric id per type, over the types `[depends, supersedes]`. The second pass names the mechanism behind one of them: `ready`'s id ASC is **inherited** from `v_ready`'s own `ORDER BY` surviving view flattening — the verb states none — where `list` appends an `ORDER BY id` of its own; a gap in the stated guarantee rather than a wrong answer today (`audit:second-pass §3`) | §5, §6.2, §11.1 |
| SS-49 | Whether `state` — the projection re-renderer — runs or refuses while the tracked dump is externally changed. §8.4 states the divergence refusal for a **write verb** and has `dump` running in that very state as the local-DB-is-good recovery; `state` is placed in neither class, and the generated pre-commit used to invoke it there unconditionally (this reference §7.8). **The code's answer** (`audit:first-pass §4`): `state` runs in the externally-changed state — the read pipeline never divergence-checks — rewriting `STATE.md` and leaving the changed dump alone. Since spec rev 3.114 (`the-hook-refuses-to-overwrite-a-pulled-dump`) the generated pre-commit refuses before it reaches `state`, so this silence is no longer reachable through the hook; it stays reachable through a bare `strk state`, which is what this entry asks about, and the entry stays **open** | §6.2, §8.4, §9 |
| SS-50 | **Withdrawn — answered: §6.2 (rev 3.161, amendment `a-story-link-is-read-where-its-siblings-are`).** The `stale` row now names the statuses: a task's link counts while the task is not DONE, WONT-DO or DUPLICATE — so a LABEL row's link counts — an epic's while it is not CLOSED or DISSOLVED, a story's while it is not DONE or DISSOLVED, and an archived artifact never. The story arm is new with the answer: the audits' observed predicate, kept below as history, had stories playing no role. The id is kept for numbering stability; nothing cites it as live. The question as filed: which statuses `stale`'s predicate **"non-terminal work"** selects. §6.2's `stale` row was the verb's only definition and named no vocabulary, while this document models three separately — tasks (DONE / WONT-DO / DUPLICATE terminal, plus LABEL, which is a marker rather than a lifecycle state), epics (CLOSED / DISSOLVED) and stories (DONE / DISSOLVED). Whether all three are in the predicate's domain, and where LABEL falls, decides the verb's entire selection set. **The code's answer** (`audit:first-pass §4`, corrected by the second pass): the predicate selects tasks NOT IN (DONE, WONT-DO, DUPLICATE) OR epics NOT IN (CLOSED, DISSOLVED); LABEL is **not** excluded, so a LABEL-homed artifact counts as active; and stories play no role. Correcting the first pass's published answer, the predicate **also** requires `a.archived = 0` — an archived artifact is excluded from staleness whatever its tasks' statuses, and `prime`'s `stale[]` shares the same query; three zones found the conjunct independently (`audit:second-pass §3`) | §6.2 |
| SS-51 | **Withdrawn — answered: §6.2 (rev 3.151, amendment `link-carries-a-note`).** `link` gains an optional `--note`: its text is written to the link row's `note` always, and to `artifacts.note` **only when that same call creates the artifact row**, an artifact already registered keeping the note it has; `show`'s forward artifact line prints a non-empty note after the role. `story_artifacts.note`, the fourth such column, arrived with schema version 3 behind the same door. The id is kept for numbering stability; nothing cites it as live. The question as filed: which door writes the three declared `note` columns on the artifact side — `artifacts.note`, `task_artifacts.note` and `epic_artifacts.note`, the last two commented "free prose describing the link". The only stated producer of those rows was `link`, whose signature was `link <id\|epic:SLUG> <class[@scope]:relpath> --role R` with **no `--note` flag** anywhere in the catalog; `unlink` removes rather than writes. The analogous case, `path_dictionary.note`, has a flag on `paths set` and is registered separately as `SS-16`. **The code's answer** (`audit:first-pass §4`): no door writes any of the three — `link` inserts without the column, and nothing else references them | §5.8, §6.2 |
| SS-52 | Three flag payloads whose **destination column is unstated**. `story dissolve --why`: `stories` declares no reason column but `blocked`, whose meaning is the DoR gate. `reopen --why`: §5.9's `detail` contract names "for status transitions the `--note` text" and not `--why`, and nothing says whether the terminal `status_note` the CHECK required survives the move to OPEN, where it no longer does. `create --note N`: the signature carries the flag and no section says which column receives it, `status_note` being the only candidate `tasks` declares. Contrast the two cases that *are* stated — `epic pause --why` into `status_note` by CHECK, and `park --why` into `parked`. **The code's answer** (`audit:first-pass §4`): `create --note` lands in `status_note`; `reopen --why` lands in `status_note` as well, overwriting the terminal note, the prior verdict surviving only in `events`; and `story dissolve --why` lands in the worklog row's `note` verbatim plus the `events` detail — never in `stories.blocked` | §5.5, §5.7, §5.9, §6.2 |
| SS-53 | Whether the `epic close` gate's condition-(3) `criteria check` run **persists** what the verb persists — the pass/fail evidence, and any `met` write including the `1→0` flip. §6.2 states both for the verb; §6.4 states condition (3) as "`criteria check` passes for every runnable criterion" and names the gate's writes for the **success path only** ("On success, one transaction: status→CLOSED, close_sweep→today, events row"). A failed close persisting a flipped `met` would also sit against §6.4's no-partial-close reading (this reference §5.1.1). **The code's answer** (`audit:first-pass §4`): transaction-scoped — the close-gate check runs with persistence on, but a failed close rolls back the whole transaction, so neither the flip nor the evidence survives; a successful close commits both | §6.2, §6.4 |
| SS-54 | **Withdrawn — answered: §6.1 (rev 3.45).** The question was which exit class a verb-level precondition failure falls into where no sentence names one, and it was sharpened by §6.2 naming two verb-level refusals `usage` by that word while §3.2 put usage errors at exit 2. §6.1 now scopes the word instead of leaving it to be read as a class: the exit-2 `usage` class is a **malformed invocation the dispatcher refuses** — arity, an unknown flag, leftover tokens, a flag value no invocation could make valid — and "a verb-body refusal exits **1** whatever JSON `code` token it carries, and the token `usage` on such a refusal names the caller's mistake, not the exit class" (amendment `usage-names-a-code-not-an-exit-class`). So every `X:verb` cell is exit 1 without exception, the two cells that had rendered exit 2 are corrected (this reference §5.2, §5.4.1), and the `X:verb` token in this reference §2 drops its caveat. The id is kept for numbering stability; nothing cites it as live | (formerly §3.2, §6.1, §6.2 — answered at §6.1) |
| SS-55 | **Moot since spec revision 3.209**: only `migrate` takes the migration lock, and every other verb is refused `needs-migration` before it. As first raised: what a **write** verb does when it loses a migration race. §8.6 states the outcome for "two same-machine **read** verbs": the loser blocks on the lock, re-checks `user_version` on its own handle after the wait, sees the outcome and proceeds read-only. A write verb that blocked on the same lock has no stated behaviour — it cannot "proceed read-only", and whether it re-checks and proceeds, re-checks and refuses, or re-enters the gate is not said. **The code's answer**, in three parts. (1) The first pass's code-read answer stands as the code's shape: the loser blocks, re-checks `user_version` on its own handle and proceeds into its own body when current, no write-specific branch existing (`audit:first-pass §4`). (2) The second pass upgrades "not forced" to **not reachable in this build**: `schema.Version = 1` is the only compiled version, the migration branch is entered only for `user_version = 0`, and the transform registry ships empty, so `runMigration` refuses `no-transform` — no process can be inside a migration for a second one to race (`audit:second-pass §3`). (3) `loserOutcome` carries a **third** branch that neither the two-branch framing nor this document's cell anticipates: `migration-race`, "the database changed to schema v%d under the migration lock — re-run", exit 2 (`audit:second-pass §3`) | §8.6 |
| SS-56 | What a `story done` **self-edge** on an already-DONE story does to the worklog: whether it appends a **second** DONE row. The matrix permits the self-edge, and §6.2 makes the status flip and the DONE row one transaction, so a self-edge that rewrites would carry the row with it. Distinct from `SS-2`, which is scoped to status columns and to the events row, and from `SS-35`, which is about operations reaching no matrix at all: a duplicate worklog row is neither, and R6 counts DONE rows in both directions. **The code's answer** (`audit:first-pass §4`): moot — the DONE self-edge is refused `wrong-state` before the worklog append, so a second DONE row cannot arise by this route | §5.7, §6.2 |
| SS-57 | Which layer speaks first where a **verb guard and a schema gate** both refuse the same call — the precedence question, not either rule's existence. Three sites raise it: `epic create` against an existing slug (the verb's own check versus the PRIMARY KEY); `story start` on a READY story with non-empty `blocked` (the verb's DoR test versus the CHECK); and `criteria met` on a runnable criterion of a terminal epic (the runnable refusal versus the terminal-epic guard). The specification states each rule and never their order, and the order is observable: it decides which message and which code a caller sees. **The code's answer** (`audit:first-pass §4`), decided per site: `epic create` against an existing slug lets the PRIMARY KEY speak — `constraint`, no verb pre-check; `criteria met` on a terminal epic's runnable criterion meets the terminal guard first, so the code is `terminal` and not `runnable`; `story start` on a READY story with non-empty `blocked` has no verb DoR test at all, leaving the CHECK the sole gate (the first pass called the state verb-unreachable; the second established it is reachable through the `load` door — `audit:second-pass §3`); and the five `moveStory` verbs answer uniformly — verb precheck first, matrix never. The second pass adds three further sites: `reopen`'s terminal-epic guard precedes its terminal-status check, so a homed non-terminal task refuses `terminal` and the `tasks_transition` trigger is unreachable from `reopen` on any path; `epic close`'s status precheck makes the DISSOLVED matrix cell unreachable, the refusal being `blocked`, "close works from ACTIVE or PAUSED"; and `epic dissolve` on a CLOSED epic **was** child-dependent — with an open homed task the verb refused `blocked` first, otherwise the matrix trigger aborted CLOSED → DISSOLVED (`audit:second-pass §3`) — until task #127 landed §6.4's terminal precheck, which answers `terminal` in both branches, so at this site neither the blocker list nor the matrix speaks any longer | §5, §6.2, §6.4 |
| SS-58 | The **scope and flag semantics of the two flat listing surfaces**. `config ls`: §6.2 constrains `config set` — "System meta keys (§5.1) are not settable here" — and says nothing about what `ls` prints, so whether the listing covers the system keys is unstated. `list [--status S] [--epic SLUG] [--parked] [--labels]`: §6.2 prints the signature with no note column at all, so what each flag admits is unstated — whether `--labels` is the door back to rows §5.5 hides from `list`, whether `--parked` restricts to parked rows or merely includes them, and whether `--status` accepts more than one value. **One spelling of that last half is now stated**: a *repeated* flag — `--status OPEN --status DONE` — is **last-wins and deliberately not detected** `spec:§3.2` (rev 3.62, amendment `repeated-flags-are-a-stated-shape-rule`, and this reference §2.1's sixth row); what stays unstated is the comma-list spelling and the flags' membership semantics generally. Distinct from `SS-48`, which is about ordering and caps rather than membership. **The code's answer** (`audit:first-pass §4`): `config ls` prints the closed three-key list and never the system keys; `list --labels` **widens**, dropping the LABEL filter; `--parked` restricts to parked rows only; and `--status` takes exactly one literal, a comma list silently matching nothing at exit 0. The second pass names the mechanism: `list` reads the **raw** `tasks` table rather than `v_backlog` and inlines the LABEL exclusion *before* the `--status` clause, which makes `--status LABEL` structurally unreachable; and no filter value is validated against a domain, so a typo returns an empty backlog at exit 0 (`audit:second-pass §3`). **The `--labels` facet is now stated** and leaves this entry: §6.2's `list` row records that `--labels` is the door back to the hidden rows and that `--status LABEL` without it is a `usage` refusal at exit 1, the mechanism this entry's second-pass sentence named being fixed rather than merely documented (`spec:§6.2` rev 3.90, amendment `a-status-filter-reaches-the-rows-it-names`, task #31; the typo half was closed earlier by task #98's vocabulary guard). What stays unstated, and stays this entry's, is `config ls`'s scope, whether `--parked` restricts or merely includes, and whether `--status` accepts a comma list. The `--status DONE --parked` combination — the same matches-nothing-by-construction shape in a third spelling, the `parked` CHECK permitting `parked` only on OPEN and NEEDS-TRIAGE — **is now stated too**: §6.2's `list` row records that `--parked` beside a `--status` outside `OPEN` and `NEEDS-TRIAGE` — the domain §5's `parked` CHECK permits for a non-empty value — is a `usage` refusal at exit 1 naming those two statuses, the fourth matches-nothing-by-construction filter this verb stops answering (`spec:§6.2` rev 3.103, amendment `a-parked-filter-names-only-the-statuses-that-can-be-parked`, task #188); what stays unstated, and stays this entry's, is unchanged by it | §5.5, §6.2 |
| SS-59 | Whether the `epic-exists` refusal of a re-declaring `import` corpus reaches an epic in **any status other than verb-closed**. The token is stated once, inside R16's parenthetical — "a corpus that re-declares the epic is refused `epic-exists`, so the seam is exactly the children-only shape" — and R16's whole scope is epics this tracker closed. §10's importer obligations do not restate it, and §6.2's `import` row does not name the code. So whether a corpus re-declaring a BACKLOG, ACTIVE, PAUSED, import-CLOSED or DISSOLVED epic is refused, and with what, is unstated. **The code's answer** (`audit:first-pass §4`): `epic-exists` fires for a re-declared epic in **any** status — BACKLOG, ACTIVE and verb-DISSOLVED all confirmed — the refusal being a blanket slug-existence check | §6.2, §7, §10 |
| SS-60 | The `edit` flag domains per reference form. §6.2 prints **one** flat `edit` row for every reference form and §6.1's flag-presence rules are uniform, but which flags apply to which form — and what becomes of an inapplicable flag that is supplied anyway (refused, silently ignored, or applied) — is stated nowhere: `edit epic:SLUG --title T`, or a story reference given `--title`/`--goal`/`--note`/`--epic`/`--detach`, has no stated outcome. This document's own §5.3.2 reads the story set as the story-column flags; reconciling that cell with the binary is task #140. **Withdrawn — answered: §6.2 (rev 3.115, amendment `each-edit-branch-refuses-the-flags-it-does-not-read`, task #189).** The row states the three domains: a **task** reference takes `--title`/`--note`/`--epic`/`--detach`, a **story** reference `--title`/`--dod`/`--consumes`/`--produces`, an **epic** reference `--goal` alone; an artifact reference, and any other reference form, carries no flag domain and refuses every `edit` outright. A flag of another kind's domain is **refused** — a verb-body refusal, code `usage`, exit 1, **before any write** — and the message names that kind's whole foreign set rather than the one flag supplied (`--goal/--dod/--consumes/--produces do not apply to a task`). Schema version 3 moved two of the three domains without reopening the question: the task set gained `--story` (rev 3.149) and the story set is `--title`/`--dod` alone, `--consumes`/`--produces` having left with their columns and taking the same foreign-flag refusal on a story reference (rev 3.153). The narrower `--title`-on-a-story half was closed earlier by `story-titles-are-editable` (task #140). The id is kept for numbering stability; nothing cites it as live | §6.1, §6.2 |
| SS-61 | `criteria add` given `--text` and `--criterion` **both present with identical values**. §6.2 states the refusal for differing values only; whether an equal pair is accepted — and, if so, which spelling the value is attributed to for downstream quoting (the §8.1 control-character refusal names the flag) — is unstated. **Withdrawn — answered: §6.2 (rev 3.40, amendment `one-name-for-the-criterion-field`), with the attribution half at `code:`.** The two spellings are **one flag**, so an equal pair is accepted and only a differing pair is the stated `usage` refusal; the value is attributed to **`--text`** whenever both were supplied, which is the spelling a downstream §8.1 refusal then names, and to `--criterion` only when `--criterion` was the one supplied (`criterionFlag`, `internal/verb/criteria.go`). The id is kept for numbering stability; nothing cites it as live | §6.2 |
| SS-62 | Which layer refuses `create --status` with a value outside the stated three-value domain (a terminal status, or an unknown one): §6.1's exit-2 dispatcher class ("a flag value no invocation of the verb could make valid") or a verb-body refusal at exit 1. "Terminal statuses at creation exist only via `import`" names no layer, no code and no exit, and the two candidate classes differ in all three. **Withdrawn — answered: §6.1 (rev 3.97, amendment `a-closed-vocabulary-value-is-a-verb-refusal`).** The **verb body** speaks, at exit **1**, code `status` — the owner's Option A of 2026-08-13, which the code has always implemented (`createTarget`) and which §6.1's exit-2 class now excludes in terms: a closed vocabulary or a stated value domain the verb body owns is never the dispatcher's exit-2 class, whatever `code` token the refusal carries and whether or not the value starts with `-`. The id is kept for numbering stability; nothing cites it as live | §6.1, §6.2 |
| SS-63 | `rel add` of an already-existing `(from, type, to)` edge: verb pre-check or PRIMARY KEY abort — which layer speaks, with what code and message, and whether a differing `--note` re-roots the stored note or is discarded. §5.6's stated refusals are cycles and LABEL/DUPLICATE targets only, and E-TLINK's Identity states the composite key without a re-add clause; the message-shape half belongs to the same raw-driver constraint class #113 resolves for `SS-26`. **Withdrawn — answered: §6.1 (rev 3.69, amendment `constraint-refusals-compose-their-messages`, owner ruling on task **#113**), landed at this site in the B5-L2 batch.** A **verb pre-check** speaks — `refuseExistingEdge`, `internal/verb/relations.go` — with code `constraint` and exit **1**, carrying a message the tool composes that names both endpoints and the type and points at `rel rm`; the composite PRIMARY KEY stays as the backstop and its raw text is not surfaced. A differing `--note` on the repeat is **discarded**, not re-rooted: `rel add` INSERTs and never rewrites, so the stored note is the one the first call wrote (`code:`). The id is kept for numbering stability; nothing cites it as live | §5.6, §6.2 |
| SS-64 | Whether the `depends`/`supersedes` acyclicity invariant is computed **per link type or over the union** of both types. "Refuses cycles (depends/supersedes)" does not say whether the two directed types form one graph or two, R7 covers `duplicates` chains only, and no `verify` rule covers these two types at all — so the legality of a mixed-type loop (`A depends B`, `B supersedes A`), and whether `rel cycles` would report one, is unstated. **Withdrawn — answered: §5.6/§6.2 (rev 3.69, amendment `cycle-scope-is-stated`).** Acyclicity is computed **per link type**: each graph is acyclic on its own, a mixed-type loop is a legal state, and `rel cycles` reports per-type cycles only. The id is kept for numbering stability; nothing cites it as live | §5.6, §6.2, §7 |
| SS-65 | The enforcement layer of the worklog `commits` three-form domain (`<sha>` \| `<sha>..<sha>` \| `legacy: <why>`). The domain lives in the column's own schema comment, §6.2's `story` row requires only presence and its `worklog` row never constrains shape, and no CHECK or verb validation is stated — so whether an out-of-form value is refused at write time, or surfaces only post-hoc through R5 against an **append-only** table (leaving no correction path but a `--corrects` row R5 does not read as superseding), is unstated. **Withdrawn — answered: §5.7/§6.2 (rev 3.69, amendment `worklog-commits-shape-is-gated`).** Both writing doors refuse an out-of-form value at write time as a verb-body `usage` refusal at exit 1, grammar-checked only and never resolved against the repository — R5 keeps the resolution obligation post-hoc; the enforcement landed with task #158. The id is kept for numbering stability; nothing cites it as live | §5.7, §6.2, §7 |
| SS-66 | Which layer speaks on a `config set` VALUE that violates the key's stated value domain **while also starting with `-`** — §3.2's leading-dash positional guard (exit 2, dispatcher) and §6.2's value-domain refusal (verb body) both claim it and no order is stated. A sibling of `SS-57`, at the dispatcher/verb boundary rather than the verb/schema one. **Withdrawn — answered: §3.2 (rev 3.97, amendment `a-closed-vocabulary-value-is-a-verb-refusal`).** Both halves. **Order**: §3.2's leading-dash positional rule runs **first** and alone (`splitPositionals` counts leading non-dash tokens before popping any), so a VALUE spelled with a leading `-` is the dispatcher's exit **2** and never reaches the verb body. **Domain**: §3.2's positional catalog now names `config set`'s KEY and VALUE, and states that every VALUE not starting with `-` belongs to §6.2's per-key value domain and refuses at exit **1** — so the two guards partition the token instead of both claiming it. The id is kept for numbering stability; nothing cites it as live | §3.2, §6.2 |
| SS-67 | The invocation journal's **per-file cap and prune age** (E-JOURNAL, this reference §7.9). §6.1 says each day file is "capped per file, pruned by age" and names neither number, nor whether a day file still open can be pruned; §6.2's `telemetry status` reports `capped` without the cap's size. | §6.1, §6.2 |
| SS-68 | The invocation journal's **creation and its edges** (E-JOURNAL, this reference §7.9): which call creates `.selftracked/journal/` and a day's file, what a call made outside any tracker writes, and whether `telemetry clear` also resets the persisted `off` switch. §6.1 names the location and the off switches, §6.2 says `clear` deletes "the journal files" and that `on`/`off` set a per-machine switch, and neither answers these. | §6.1, §6.2 |

## 13. Tension register

Points where the two authoritative inputs answer one question in two ways,
or where a stated rule and a stated mechanism do not fit. **Recorded, not
resolved**: resolving a real one is an amendment, not a handbook edit.
Two other routes out exist and neither is resolution. **Withdrawn —
misfiled**: a later reading showed the tension never existed and the
misreading was this document's. **Withdrawn — answered: `<where>`**: the
question was real and a section this document had not read against it
settles it, named in the mark. An entry leaving by either route keeps its
id for numbering stability, states what the misreading or the answer was,
and is cited by nothing as live. The spec-silent register of this
reference §12 carries the second device for its own entries by the same
rule.

The **Where it bites** column points at this document, uniformly: each
pointer names the card by its `E-` id and, where the entry bites in one
part of that card rather than the whole of it, adds a "this reference §N"
pointer. Names in that column that carry neither — a rule id, a verb — are
the specification's own vocabulary, which needs no pointer to be found.

| Id | The tension | Where it bites | Provenance |
|---|---|---|---|
| T-1 | **Withdrawn — answered: §5 (rev 3.162).** The tension it raised was real while the text stood: the schema-gates comment listed the entity tables that carry a no-DELETE trigger, exempted the link tables explicitly, and then said "every other table: a BEFORE DELETE refusal trigger" — read literally that covered `meta`, whose `active_verb` key must be **deleted** by `epic close` inside its own transaction. The amendment `the-schema-section-is-gated` replaced the abbreviation with the statements themselves: §5 now writes out the eight triggers it had abbreviated, ten statements with the `worklog` pair that already stood there — the update/delete pair on `worklog` and on `events`, and a `…_no_delete` for each of `tasks`, `epics`, `stories`, `epic_criteria`, `artifacts` and `path_dictionary` — and none is over `meta`, so the stated deletion contradicts nothing. The same literal reading had also reached `sqlite_sequence`; `SS-17` keeps the silence that remains there. The id is kept for numbering stability; nothing cites it as live | E-META's Deletion field (this reference §6.4); `epic close` | spec:§5, §5.1 |
| T-2 | **Withdrawn — misfiled.** The reading that raised it was that R9's clause — "`meta.events_archived_through` present, a non-negative integer, and **= 0 in schema v1** — no verb can write it, so any other value is the raw-SQL tamper signature … red" — and §8.2's "treated as `0` when the row is absent" answer the absent-row question differently, and therefore describe different populations without saying so. Both govern the **live database**: the serializer reads `meta` from the database it is serializing, so §8.2's tolerance is the serializer refusing to drop events over a row R9 would already have reported red — defence in depth, not two answers. What the specification does leave unreconciled is the **pipeline** those two sections sit in — a rowless database serializing a dump the loader then refuses — which is `T-3`. The id is kept for numbering stability; nothing cites it as live | (formerly R9; the serializer; E-META) | spec:§7, §8.2 |
| T-3 | A **pipeline** conflict, not two answers to one question: §8.2 has the serializer treat `meta.events_archived_through` as `0` "when the row is absent (a missing row must never drop events)", so a database without the row still serializes a dump; §8.1's serializer contract states no synthesis of a missing `meta` row — it fixes table order, row order by full PK, explicit column lists, one escape form and no PRAGMAs, all over the rows the database holds — so that dump's `meta` lacks the row too; and §8.5 then **refuses** to load a dump whose `meta` lacks it. The tolerance upstream produces output the loader downstream rejects, and no section names the step that would reconcile them | the serializer; `load`; E-META's absent-row invariant (this reference §6.4) | spec:§8.1, §8.2, §8.5 |
| T-4 | "A dangling home is unrecordable (the artifact must exist to be linked)" versus ephemeral dictionary rows being existence-exempt by design — a `home` role filed under an ephemeral row is both recordable and dangling, and `stale` ignores it. The second pass widens the bite from recordable to **counted**: R13's `NOT EXISTS` clause tests only `role='home' AND archived=0` — never whether the dictionary row exists, never whether it is ephemeral — so the dangling home satisfies it and the OPEN task holding it is suppressed from the exact advisory whose stated rationale is catching that state; R3 and `stale` skip the row as well (`audit:second-pass §3`) | E-ALINK's invariants (this reference §6.2); R3; R13 | spec:§5.8, §6.2 |
| T-5 | **Withdrawn — misfiled.** The reading that raised it was that "no side effects on tracker state, with exactly one named exception" is contradicted by the version gate's migration. §6.1's sentence scopes the promise to the verb's own body and discloses the escalation ahead of it, in the same sentence: gate first, "the verb's own body **then** runs `query_only`". So the exception count and the escalation describe different phases and never competed. The id is kept for numbering stability; nothing cites it as live | (formerly `prime` and every read verb; E-DB) | spec:§6.1, §8.6 |
| T-6 | R13 is listed among the filesystem/git-bound rules `--fast` skips, yet §7's own `--quiet` example line reads `verify: advisory R10, R13 (run 'strk verify' for detail)` — the pre-commit path cannot report a rule it does not run | `verify --fast --quiet` (this reference §9); the pre-commit hook (this reference §7.6) | spec:§7 |
| T-7 | **Answered: §6.2 (rev 3.84).** The tension it raised was real and was measured live: `epic_criteria` carried a no-delete trigger and `edit`'s flag set had no criteria flag, so a typo in a criterion — including a runnable one the close gate executes — had no correction path, against `edit`'s stated role as the corrections door. A misworded RUNNABLE criterion was the severe case: `criteria met` refuses a runnable one, `criteria check` re-runs the stored command and fails forever, and close condition (3) consumes that same engine, so the epic was permanently uncloseable and `epic dissolve` was the only terminal state left. The amendment `a-criterion-can-be-corrected` (owner-ratified 2026-08-13, task **#65**) resolves it without touching the schema: a fourth `criteria` subverb, `edit`, rewrites the text in place at the same `seq` and resets `met`/`evidence` on the edited row, the trigger banning DELETE and not UPDATE. It resolves the tension in the direction the entry named and not by widening `edit`: the corrections door for a criterion is `criteria edit`, where the epic slug and the `seq` already are, and §6.2's `edit` row is unchanged. The residue the amendment declares rather than closes: the ROW is still undeletable, and a criterion an epic already closed on stays misworded, the terminal guard being absolute at this door. The id and its row stay in place: this is where a reader arriving from E-CRIT's Deletion field, from `SS-12`, or from the test design's `TC-CRIT-20` meets the resolution | E-CRIT (this reference §5.2); `epic close` condition (3) | spec:§5, §5.4, §6.2 |
| T-8 | `prime`'s field order is declared "part of this contract" while the same paragraph admits its own enumeration "has never been in payload order" and directs the reader to the struct instead, so the normative order is stated by reference to an artifact this document cannot read. The tension is **narrower than the whole payload**: §11.1 pins two adjacencies in contract text rather than by struct reference — `instance` is the first field of the payload struct, "immediately before `epics_active[]`", and `notices[]` sits "immediately after `sprint_goals[]` and before `totals{}`". What this entry keeps open is the order of everything else — and the second pass finds one divergence inside it: both pinned adjacencies hold in the payload struct, but the struct declares `dump_divergence`, `dump_requires_newer_binary` and `migrated` **after** `totals{}`, where this reference §9's fourteen-field enumeration lists the three between `stale[]` and `sprint_goals[]` (`audit:second-pass §3`) | `prime`'s payload; this reference §9's `prime` row | spec:§11.1 |
| T-9 | The skip marker is converted by "the next write verb — **or `load`**, which is what runs after a divergence", but plain `load` "refuses any existing" database, and after a divergence one exists; only `load --force` can run there, and that is the branch that discards state | E-SKIP (this reference §7.5); §8.4's recovery | spec:§6.2, §8.4, §11.1 |
| T-10 | **Withdrawn — misfiled.** The reading that raised it was that the matrix permitting DONE/WONT-DO/DUPLICATE → OPEN while `set-status` refuses that edge is two answers to one question. It is one design, stated: §5's schema-gates comment says "Transition matrices (UPDATE paths). INSERT paths are deliberately open for import (§1.1); **R12 is the compensating detection control**"; §1.1 gives the reason, "prevention is impossible in an embedded database; **detection** is the contract instead"; and §6.2 names the edge's owner, `set-status` refusing terminal→OPEN "(that is `reopen`'s job)". Looseness, owner and controls are all named — R12 for forged terminal state, R7 for the `dup_of`/duplicates-link invariant a raw UPDATE would break. The observation the entry carried, that a raw UPDATE reaches OPEN without `reopen`'s clearing, is true model content and lives in E-TASK's DONE row. The id is kept for numbering stability; nothing cites it as live | (formerly E-TASK's DONE row; R7) | spec:§1.1, §5, §6.2, §7 |
| T-11 | **Withdrawn — misfiled.** The reading that raised it was that §2's "a goal decomposing into ≥2 stories" and an enforcement binding only at close are two answers. They are one answer with its enforcement point named: close condition (6) reads "§2's 'decomposing into ≥2 stories' **enforced at the boundary where the epic's shape is adjudicated**", with its own reasoning stated beside it (all statuses count — "a DISSOLVED second story must not hold the close hostage"), and the specification's revision history records the owner choosing that boundary (amendment `epic-close-story-cardinality`). What the entry observed — a zero- or one-story ACTIVE epic is legal state until close — is true model content and lives in E-EPIC's invariant (d). The id is kept for numbering stability; nothing cites it as live | (formerly E-EPIC; close condition (6)) | spec:§2, §6.4 |
| T-12 | **Withdrawn — answered: §9 (rev 3.47).** The reading that raised it was that `init [--force]` sits in the verb catalog while §9 never defines it and §16 makes non-overwrite "what makes `init` safe to re-run on a live repository", leaving a flag whose only stated property contradicted its name. §9 now defines the flag and the two statements reconcile without either giving way: `--force` refuses on a clone exactly as plain `init` does, and over an existing tracker it regenerates only the derived pair and the sidecar from a **read-only** database — so §16's non-overwrite property is about the **scaffold documents**, which `--force` leaves untouched, while the flag's subject is the derived pair. The one member it does rewrite unconditionally is the generated **hook pair**, stated as the deliberate exception (amendment `init-force-is-defined` with its second-pass addendum). The id is kept for numbering stability; nothing cites it as live | (formerly E-SCAFFOLD's invariants; this reference §7.7) | spec:§6.2, §9, §16 |
| T-13 | `--legacy`'s scope: §6.2 lists "terminal states insertable" among its relaxations, while §5 and §10 derive terminal insertion from the INSERT path being open on **any** import, and §5's parenthetical says `--legacy` *alone* additionally admits synthesized timestamps | `import`; this reference §8's dimension table | spec:§5, §6.2, §10 |
| T-14 | §6.4's post-close vocabulary is introduced for "a terminal epic (**CLOSED or DISSOLVED**)" and its closed list names `V-n` rows first — but §5.7's schema comment says the verb "refuses V-rows unless the epic is CLOSED" and §6.2's `worklog` row says "V-N rows (epic must be CLOSED)". A DISSOLVED epic is terminal and not CLOSED, so §6.4's list is over-broad for it by exactly one item; the `--corrects` half of the same list carries no epic-status condition anywhere and is consistent | E-EPIC's post-close rows (this reference §5.1.2); E-WORKLOG; the `not-closed` refusal | spec:§5.7, §6.2, §6.4 |
| T-15 | §8.6's gate (ii) is stated as "the DB's `user_version` vs N — older triggers migration", with no carve-out for the negative sentinel mark. A `-K` mark is arithmetically older than N, so the stated comparison sends it to migration, while the mark rule in the same section mandates an **exit-2 retryable refusal** naming `load --force`. Both are stated; the step that tells one from the other is implied and never written | E-DB's version gate, the negative-marked row (this reference §7.3.1) | spec:§8.6 |
| T-16 | Whether R16 runs under `verify --fast`, stated both ways by omission in one passage: the skip clause is exhaustive — `--fast` "skips **only**" the serialization-bound R1 (R14 folded in) and the filesystem/git-bound R2, R3, R5, R11, R13 (R18 joined the list at spec revision 3.213) — and R16 is not among them, which leaves it running; but the parenthetical enumerating the pure-SQL rules the fast partition admits, "(R4, R6–R10, R12)", also omits it, which leaves it out. Same class as `T-6`, and the neighbour of `T-17`, which is about the same partition named from a different section. R16 being advisory, no exit code moves either way: the difference surfaces only in `--quiet`'s one stderr line, which names the advisory rules that ran | `verify --fast [--quiet]`; the pre-commit hook's advisory line; this reference §9's `verify` row | spec:§7 |
| T-17 | §8.5 calls its pre-rename battery "the DB-only rule set of §7 `--fast`" and enumerates it as **(R6–R9, R12)**, while §7's own fast partition is **R4, R6–R10, R12 plus R15** — R4 named there explicitly as pure-SQL ("R4's correction-row structure check among them, so a malformed correction is caught at the commit boundary") and R10 moved into the partition by a named amendment. So either §8.5's label is loose and its list is the accurate one, or the list is stale against the partition it names; a load or a migration rebuild that skips R4 admits a malformed correction row the commit boundary would have caught. Sibling of `T-16`, which is the same partition read from §7's side. The second pass makes the last clause observed rather than conditional: R4 is deliberately outside `rules.DBOnly`, the code's own comment naming the exclusion, so a malformed correction row survives both `load`'s pre-rename battery and the §8.6 migration rebuild — admitted by the two doors where the commit boundary would have caught it (`audit:second-pass §3`) | `load`'s step 6 and the §8.6 rebuild (this reference §10, §10.2) | spec:§7, §8.5, §8.6 |
| T-18 | Every insertable kind has a counter in `import`'s counts line except one: §6.2 fixes the line at five kinds — `path(s)`, `epic(s)`, `story(ies)`, `task(s)`, `worklog row(s)` — and states that the path count was added precisely so no green exit reports all zeros, while §10 gives the JSON reader a `criteria` section whose rows the same line cannot report. A corpus carrying criteria therefore passes the empty-corpus test — which spans "every section the importer writes" — and reports nothing of what it inserted. **The illustration is corrected at revision 2, the tension is not.** Revision 1 rendered the consequence as a counts line of *five zeros*, "the exact shape §6.2's reasoning set out to remove". That shape is unreachable: the JSON corpus nests `criteria` under a **mandatory `epics[]` row**, so a criteria-carrying corpus necessarily inserts or names an epic and the line prints at least `1 epic(s)`. What survives, and is what the entry is about, is a sixth insertable kind with no counter of its own — inserted rows the counts line cannot report, on a green exit | `import`'s counts line; E-CRIT's Creation (this reference §5.2, §10.1) | spec:§6.2, §10; audit:first-pass §2.3 (G-10) |
| T-19 | **Withdrawn — answered: §9's green-verify clause with §7 R1.** The reading that raised it was that §9's list of what `init` creates names no `dump.sql` while §8.4 has `init` writing the divergence sidecar, defined as the hash of "the last dump this DB produced or loaded" — leaving a disjunction with no section to settle it. §9 settles it: "`init` creates every seeded root (**fresh `init` ⇒ `verify` green**)", and R1 requires the regenerated dump to byte-equal the **tracked** `dump.sql`. A tracker holding no tracked dump cannot be verify-green, so the dump `init` hashes is one `init` produced, and §9's prose enumeration is incomplete rather than in conflict with §8.4. The two Creation fields that had inherited the disjunction now state the derivation (this reference §7.4, §7.8). The id is kept for numbering stability; nothing cites it as live | (formerly `init`; E-SIDECAR's Creation; the derived pair's Creation) | spec:§7, §8.4, §9 |
| T-20 | **Withdrawn — misfiled.** The reading that raised it was that close condition (3) gates a **runnable** criterion on a check run rather than on the stored value, so an epic could pass the gate with `met` still 0 — the exact state R16 calls a raw-SQL signature — while no verb was stated to write `met = 1` there. The second half does not survive the sentence it rests on: §6.2's "flips `met` **1→0** on a failing **re-run** (regressions cannot stay green)" presupposes that a runnable criterion can hold `met = 1`, and `criteria met` is refused for runnable criteria by name, so the only candidate writer on that side is a passing check. On that reading nothing carries an epic through the gate at `met = 0` and the tension dissolves. What remains is the wording-level silence `SS-46`, which now records this counter-evidence. The id is kept for numbering stability; nothing cites it as live | (formerly R16; `epic close` condition (3); E-CRIT) | spec:§6.2, §6.4, §7 |
| T-21 | **Resolved — the hook now refuses and chooses neither direction: amendment `the-hook-refuses-to-overwrite-a-pulled-dump` (spec rev 3.114, §7, §8.4, §9; task #185).** Before regenerating the pair the generated pre-commit asks `strk prime --json`, and on `"dump_divergence":true` it refuses the commit (exit 1) with a message naming **both** recoveries in §8.4's own words and stating that the hook chose neither; a `prime` that does not complete is refused as the rc-triage's "did not complete" class. Nothing is written and nothing is staged, so the pulled dump survives and the choice returns to the operator, which is what this tension asked for; the id is kept for numbering stability. `verify --fast` still skips R1 — that half was never the defect. The tension as recorded: the generated pre-commit regenerated and staged the tracked pair **unconditionally** — past the rc triage it ran `strk dump`, then `strk state`, then `git add .selftracked/dump.sql STATE.md`, with no divergence check of its own, and `verify --fast` **skips R1**, the one rule that would have compared the pair against its regeneration, so nothing in the chain went red for a divergence. §8.4 states that "**nothing may overwrite a pulled dump before the divergence is reconciled**", and makes the direction the **operator's** choice deliberately: "a legitimate `load --force` discards rows on purpose, so no row-count comparison can decide it". So in the externally-changed state the shipped hook performed the local-DB-is-good move, on a commit the operator made for an unrelated reason: both halves were stated and no section named the step that reconciled them — the step the amendment above now names | the generated pre-commit (this reference §7.6); the derived pair's externally-changed row (this reference §7.8); §8.4's decision procedure | spec:§7, §8.4, §9 |

## 14. Using this in phase 2

Three properties make this document diffable against an implementation.

**One: every claim carries a mark, and the mark says what a divergence
means.** Every card field and every table cell about selftracked's
behaviour is either spec-anchored or named as a silence, so a behavioural
divergence is one of three things: the code contradicts a `spec:§N` cell
(a defect in one of them), the code decides an `SS-n` (which should become
a ratified spec sentence, not a silent convention), or the code picks a
side in a `T-n` (which is an amendment). Two further mark forms exist and
neither can be diffed against code, which is why they are named here
rather than left to surprise a reader: `convention (this reference §N)`,
carried by the cell-vocabulary rows of this reference §2, and `— (scope of
this document)`, carried by the two rows of this reference §11 that record
what this document chose not to model. Both are declared in this reference
§1's provenance grammar. A cell bearing either states a rule about this
document, not about the tool, and code cannot contradict it. A **third**
form joined them at revision 2 and diffs differently again: `audit:` marks
a claim the phase-2 audits **read off the implementation**, so a diff
against it measures drift since those audits rather than conformance to
the specification — and where such a cell also names a routed task
(**#126–#135**), the divergence it records is one the project has already
adjudicated and scheduled, not one a new audit discovers.

**Two: every cell has an address.** The general form is
**`this reference §N / <row> [× <column>]`** — the section number, the row
label verbatim, and the column header verbatim where the table has event
columns. A card's tables may drop the section number in favour of the
card's id, which is shorter and unambiguous: `E-TASK / DONE × reopen
--why`. Two shapes need naming because they do not follow the row × event
pattern. The transposed table of this reference §5.1.2 has **write classes
as rows and epic states as columns**, so a cell there is cited
`this reference §5.1.2 / worklog add --story V-N × CLOSED (by import)`.
And **thirteen** tables belong to no card, all of them in this reference:
the cell vocabulary of §2, the dispatcher rules of §2.1, the inventory of
§3, the derived pair of §7.8, and the tables of §8, §9, §9.1, §10, §10.1,
§10.2, §11, §12 and §13 — section numbers of **this** document throughout
that sentence, which is the one place the "this reference §N" prefix is
carried by a list rather than repeated. All thirteen are cited by the
general form, `this reference §9 / list / ready`, with one exception that
keeps a short label of its own: the derived pair is cited
`PAIR / <row> × <event>`, its rows being states and its columns events
exactly as a card's are.

**Three: a clean diff proves only that a section was checked.** This
reference §12 and §13 are where this document states what it could not
settle, and an audit that reports no divergence without walking them has
measured its own coverage rather than the code's conformance.

