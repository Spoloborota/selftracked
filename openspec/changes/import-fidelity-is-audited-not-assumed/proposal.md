# Change: import fidelity is audited, not assumed

Target: `docs/v0-spec.md` §10 (the migration posture, heading at
`docs/v0-spec.md:3268`) — one new bullet stating that import's and `verify`'s
checks are **structural** and that the content gate is the migration guide's
fidelity protocol, which is part of an import round's definition of done.
Revision bump: **revision next** at application time (revision 3.123 is current
in the working tree at drafting, `docs/v0-spec.md:13`; the history's last line
is "(rev 3.123) → this revision." at `docs/v0-spec.md:1316`) — stated as "next"
because a sibling S1 amendment may land first. The **primary text lands in
`docs/migration-guide.md` as riders**: a new section 9, "Definition of Done for
an import round"; two additions to §4 (`docs/migration-guide.md:93`); and one
clause added to §8's sufficiency criterion (`docs/migration-guide.md:316-319`).
No code change, no schema change, no verb change, no verify rule change.

## Why

**Every check used to close an import story is structural.** Task **#236**'s
create event, in the tracked trail at `.selftracked/dump.sql:1837`, states the
finding from the 2026-08-31 import-verification round (V-2 blocker, with V-3,
V-14 and V-15 as its systemics):

> Every check used to close the import story (counts, exit codes, verify,
> sampled sha resolution) is structural; a corpus contradicting its source
> prose passes all of them. verify's 17 rules never read detail text.
> Candidates: a fidelity protocol in the migration guide's DoD (independent
> sampled prose-vs-row audit by a fresh actor with a stated sample size), plus
> guide guidance that DONE stories should carry dod and commit evidence where
> recoverable (48/48 imported DONE stories had no dod; 7 had no commit evidence
> and are permanently outside R5).

Those two counts are the shape of the hole: **48 of 48** imported DONE stories
carried no `dod`, and **7** carried no commit evidence — the second set being
permanently outside R5, which reads only non-`legacy:` cells it can resolve.
Nothing was red anywhere.

**The structural checks are structural by design, not by oversight.** R6 asks
"DONE story ⇔ DONE worklog row with commits, both directions"
(`docs/v0-spec.md:2543`) — a DONE story must have a DONE worklog row citing
*some* commits. R5 asks whether those commits resolve in git
(`docs/v0-spec.md:2542`). Neither reads whether the cited range is *this
story's* work, and no rule reads `dod` at all. That is the spec's own settled
position: a story's DoD "is a command/invariant, never prose — an authoring
discipline (PROMPT.md-enforced), **not a schema/verb gate**, since no check
distinguishes a command from prose" (`docs/v0-spec.md:1405`). So the fidelity
gate cannot be verb logic. It must be a **documented procedure** — which is
precisely why it belongs in the guide and needs saying in the spec.

**The guide currently says none of it.** Read at drafting
(`docs/migration-guide.md`, 328 lines, headings at `:14`, `:33`, `:63`, `:93`,
`:141`, `:182`, `:202`, `:230`, `:249`, `:272`):

- There is **no Definition-of-Done section and no "DoD" heading** anywhere in
  the file. The word `verify` appears only as the CLI command used as a gate
  inside recipes (`docs/migration-guide.md:213`, "the round's gate: 0
  violations"; and at `:238`, `:264-266`).
- The closest thing to a done-statement is §6's rehearsal loop
  (`docs/migration-guide.md:224-228`: "until `verify` is green and the
  advisories are ones you have read and accepted") and §8's **sufficiency
  criterion** (`docs/migration-guide.md:316-319`), whose "fidelity table" is
  defined two paragraphs earlier as "expected per-status task counts and
  per-table row counts derived from the source prose by independent counting"
  (`docs/migration-guide.md:302-304`) — **count-level only**. A corpus with the
  right number of rows and the wrong content matches it exactly.
- `dod` appears twice, both times purely as a field name — in the migrates-list
  (`docs/migration-guide.md:39-40`) and in the md-table column table
  (`docs/migration-guide.md:162`). **No sentence tells an author to populate it
  faithfully.** Commit evidence is the same: `commits` is named as a column
  (`docs/migration-guide.md:47-48`, `:164`), the git-first date rule is
  explained (`docs/migration-guide.md:133-139`), and the one content sentence
  that exists — "Cite only strings that actually resolve as commits in the
  repository" (`docs/migration-guide.md:137-139`) — asks for *resolvability*,
  not correspondence to the story's real work.

**So the residue is invisible by construction.** An importer that drops every
`dod` and cites nothing recoverable produces a corpus that imports green,
verifies green, matches its fidelity table, and misstates its source — and the
only person who could notice is the one who derived it.

## What changes

Nothing executable. One spec bullet names the boundary; the guide gains the
procedure that sits on the far side of it.

1. **Spec §10 states the boundary.** Import's refusals and `verify`'s rules are
   structural — counts, bounds, refusals, R5's resolution, R6's
   correspondence — and cannot detect a corpus that contradicts its source
   prose. The content gate is the migration guide's fidelity protocol, and it
   is part of an import round's definition of done, not an optional extra.
2. **The guide gains section 9, "Definition of Done for an import round"** —
   the protocol in six numbered parts (actor, sample, check, verdict, record,
   DONE stories), stated below as normative text.
3. **The guide's §4 gains the two authoring expectations** the fields have
   never carried: a DONE story's `dod` is filled faithfully or explicitly
   marked unrecoverable, and its worklog row's `commits` cite the work that
   closed it rather than any resolvable sha.
4. **§8's sufficiency criterion gains one clause** — "and the fidelity audit
   passed" — so the handoff's own done-test cannot be satisfied by the
   count-level table alone.

### Placement of the new guide section — the choice and its reason

**Placed as a new terminal section 9, after §8, rather than after §6.** The
protocol is a gate over *every* import round the guide describes: the §6
rehearsal rounds, the §7 live install, the §7.1 repeat/delta import and §8's
agent-executed handoff. A section wedged after §6 would sit *before* the live
install and before the very sufficiency criterion it amends, and would read as
a rehearsal-only step — which is the reading that produced the finding, since
the rehearsal rounds are exactly where the structural checks all passed. A
terminal section named for the round's definition of done reads as the closing
gate over everything above it, and §8's criterion can cite it forward by
number. The cost, stated: §8's sufficiency criterion at
`docs/migration-guide.md:316-319` will reference a section that appears after
it. That is accepted — the alternative puts the gate before the thing it gates.

## The fidelity protocol (normative text)

The values below — the sample floor, the percentage, the fail-list — are
**proposed, and are the owner's to change**. They are stated as numbers rather
than as "an adequate sample" because an unstated sample size is the shape of
the defect this protocol exists to close.

1. **Actor.** The audit is run by someone who did **not** author the corpus and
   has **not** read the derivation notes — a fresh-context agent or a second
   person. The deriver's own re-reading is not an audit: it re-runs the
   judgement that produced the corpus.
2. **Sample.** At least **20 rows or 10 % of the corpus, whichever is larger**,
   drawn by a **stated rule** — for example, every k-th row in table order from
   a stated offset — **stratified** so that every table with rows contributes at
   least one row, and so that **every DONE story is included when there are 20
   or fewer of them**. The sample list is written down **before** checking
   starts; a sample chosen while checking is a sample chosen for its answer.
3. **Check.** For each sampled row the auditor locates the source prose it came
   from and compares **every field that carries meaning** — title, status,
   `dod`, `commits`, dates, note — recording **match / mismatch /
   unverifiable** per field. "Unverifiable" is a real third verdict: it is what
   the source not saying anything looks like, and collapsing it into "match" is
   how a silent drop becomes a green audit.
4. **Verdict.** Any mismatch in **status, `dod`, `commits` or a date** fails the
   round: re-derive, re-import on a fresh copy, and re-audit **with a fresh
   sample**. Mismatches confined to wording pass, with the list recorded. The
   asymmetry is deliberate — a reworded note is a transcription artefact, a
   wrong status or a wrong commit range is a false record of what happened.
5. **Record.** The sample, the per-row results and the verdict are saved as a
   **dated document** alongside the corpus's derivation notes, and the import
   story's `gate`/`review` fields cite it. An audit whose result lives only in a
   session is not evidence.
6. **DONE stories carry their evidence, and the residue is counted.** An
   imported DONE story carries a `dod` whenever the source states or implies
   what closed it; where the source does not, `dod` is set **explicitly** to
   `legacy: not recorded in the source` rather than left empty, so an absent
   DoD is a recorded fact and not an omission. Its DONE worklog row cites the
   commits that did the work when they are recoverable, and a `legacy:` cell
   with its reason otherwise. The fidelity table reports **two counts** — "DONE
   stories whose `dod` is the `legacy:` placeholder" and "DONE stories on
   `legacy:` commits" — so the unverifiable residue is a number a reviewer
   reads, not something they find by accident.

## What does not change

- **No verb, schema or verify-rule change.** No new flag, no new refusal token,
  no exit-code change, no schema-version bump. The importer accepts exactly what
  it accepts today.
- **R5 and R6 stay structural.** R5 keeps resolving non-`legacy:` cells
  (`docs/v0-spec.md:2542`) and R6 keeps its bidirectional DONE-story ⇔
  DONE-worklog-row correspondence (`docs/v0-spec.md:2543`). Neither learns to
  read prose, and this change proposes no rule that would.
- **DoD stays outside the verb gate.** `docs/v0-spec.md:1405` is untouched:
  the fidelity protocol is authoring-and-review discipline, which is what that
  sentence already says DoD is.
- **§8's fidelity table survives.** The count-level table is not replaced; it
  gains two counts (protocol part 6) and one clause on the criterion that
  consumes it.
- **The `--legacy` relaxations are untouched** (`docs/migration-guide.md:182`):
  the protocol asks an author to *record* what is unrecoverable, never to
  fabricate it.

## Status

Status: **drafted 2026-09-01, not yet accepted** · task **#236** ("Import has
no fidelity gate: structural checks pass while the imported rows misstate the
prose"), homed to epic `pilot-rework` (story S1) · review tier **FULL** (plan
§5, D-EP7 — mandatory for anything touching the spec).

Owner's ruling: _pending_ — including on the protocol's numbers (sample floor
20, 10 %, the four fail-fields). To be quoted here verbatim with its date and
where it is recorded, before any delta is applied.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §10 — one new bullet

Inserted as the last bullet of §10's closing list, **after** the rehearsal-copy
bullet that ends "…teach a wrong model of what `git clone` does."
(`docs/v0-spec.md:3430`) and before the section's closing `---`
(`docs/v0-spec.md:3432`):

> - **Import's checks are structural, and the content gate is the guide's**
>   (amendment `import-fidelity-is-audited-not-assumed`; task **#236**). Every
>   check this section and §7 place on an import is a check of *shape*:
>   counts, bounds, refusals, R5's resolution of cited commits, R6's
>   DONE-story ⇔ DONE-worklog-row correspondence. **None of them reads detail
>   text**, so a corpus whose rows contradict the prose they were derived from
>   passes all of them — the observed case being an import round closed on
>   counts, exit codes and `verify` in which every DONE story had arrived with
>   an empty `dod`. That is not a gap in the rules: story DoD is authoring
>   discipline and not a schema gate by §2's own definition, because no check
>   distinguishes a command from prose. The content gate is therefore a
>   **documented procedure, not verb logic** — the migration guide's fidelity
>   protocol: an independent sampled prose-versus-row audit by an actor who did
>   not author the corpus, with a stated sample rule, a recorded per-field
>   verdict and a dated record the import story's `gate`/`review` fields cite.
>   It is part of an import round's definition of done, and a round closed
>   without it has been checked for shape only.

### 2. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: "revision 3.123" → the next revision. The history's
closing line "(rev 3.123) → this revision." (`docs/v0-spec.md:1316`) becomes:

> (rev 3.123) → import fidelity is audited, not assumed: every check an import
> round closes on — counts, exit codes, refusals, R5's commit resolution, R6's
> DONE-story correspondence — is a check of shape, and none of `verify`'s rules
> reads detail text, so a corpus that contradicts the prose it was derived from
> passes all of them; the observed round closed with 48 of 48 imported DONE
> stories carrying no `dod` and 7 carrying no commit evidence at all, with
> nothing red anywhere. §10 now states the boundary and names the content gate:
> a **documented procedure and not verb logic**, because §2 already settles
> that story DoD is authoring discipline rather than a schema gate. The
> procedure itself is the migration guide's new fidelity protocol — an
> independent sampled prose-versus-row audit by an actor who did not author the
> corpus, a stated sample rule, a per-field match/mismatch/unverifiable
> verdict, a dated record the import story's `gate`/`review` fields cite, and
> two counted residue figures so an unfilled `dod` is a number rather than an
> omission — with §4 gaining the authoring expectations for a DONE story's
> `dod` and commits and §8's sufficiency criterion gaining the clause that the
> audit passed. No code change, no schema change, no verb change, no verify
> rule change: R5 and R6 stay structural and no rule learns to read prose
> (`import-fidelity-is-audited-not-assumed`, §10; task **#236**, from the
> 2026-08-31 import-verification round)
> (rev <next>) → this revision.

### 3. `docs/migration-guide.md` — new section 9

Appended at the end of the file, after §8's closing "Multi-subproject hosts"
paragraph (`docs/migration-guide.md:322-328`):

> ## 9. Definition of Done for an import round
>
> Everything above this section checks **shape**. `import` refuses a corpus it
> cannot read; `verify` checks that rows resolve, correspond and count. No rule
> reads what a row *says*: a corpus whose statuses, DoDs, commit ranges and
> dates contradict the prose they came from imports green, verifies green and
> matches a count-level fidelity table. A round is done when the shape checks
> pass **and** the content has been audited by someone other than the person who
> derived it.
>
> **1. Actor.** The audit is run by an auditor who did not author the corpus and
> has not read the derivation notes — a fresh-context agent or a second person.
> The deriver re-reading their own work re-runs the judgement that produced it.
>
> **2. Sample.** At least **20 rows, or 10 % of the corpus, whichever is
> larger**, drawn by a **stated rule** (for example: every k-th row in table
> order, from a stated offset), **stratified** so every table with rows
> contributes at least one, and so that **every DONE story is in the sample when
> there are 20 or fewer of them**. Write the sample list down **before**
> checking starts.
>
> **3. Check.** For each sampled row, find the source prose it came from and
> compare every field that carries meaning — title, status, `dod`, `commits`,
> dates, note — recording **match**, **mismatch** or **unverifiable** per field.
> Keep "unverifiable" as a real verdict: it is what "the source never said" looks
> like, and folding it into "match" is how a silent drop becomes a green audit.
>
> **4. Verdict.** Any mismatch in **status, `dod`, `commits` or a date** fails
> the round: re-derive, re-import on a fresh copy, re-audit with a **fresh
> sample**. Mismatches confined to wording pass, with the list recorded. A
> reworded note is a transcription artefact; a wrong status or commit range is a
> false record of what happened.
>
> **5. Record.** Save the sample, the per-row results and the verdict as a dated
> document alongside the corpus's derivation notes, and cite it from the import
> story's `gate`/`review` fields. An audit whose result lives only in a session
> is not evidence.
>
> **6. DONE stories carry their evidence, and the residue is counted.** An
> imported DONE story carries a `dod` whenever the source states or implies what
> closed it; where the source does not, set `dod` explicitly to
> `legacy: not recorded in the source` rather than leaving it empty, so a
> missing DoD is a recorded fact. Its DONE worklog row cites the commits that
> did the work where they are recoverable and a `legacy:` cell with its reason
> otherwise. Add two counts to the fidelity table — **DONE stories whose
> `dod` is the `legacy:` placeholder** and **DONE stories on `legacy:`
> commits** — so the unverifiable residue is a number a reviewer reads rather
> than something they find by accident.

### 4. `docs/migration-guide.md` §4 — the two authoring expectations

Appended to the git-first paragraph that closes §4
(`docs/migration-guide.md:133-139`). Before, the paragraph's last sentence:

> Cite only strings that actually resolve as commits in the repository: a
> sha-shaped string that does not resolve imports silently and fails later at
> `verify` (R5).

After:

> Cite only strings that actually resolve as commits in the repository: a
> sha-shaped string that does not resolve imports silently and fails later at
> `verify` (R5). Resolving is the floor, not the bar — R5 asks whether a sha
> exists, never whether it is *this* story's work, so cite the commits that
> actually closed the increment and use a `legacy: <why>` cell where they are
> not recoverable. The same holds for a DONE story's **`dod`**: fill it from
> what the source says closed the story, and where the source says nothing,
> write `legacy: not recorded in the source` rather than leaving the field
> empty — nothing in the importer or in `verify` reads `dod`, so an empty one is
> indistinguishable from an absent source statement unless you make the
> difference explicit. Section 9 is where both are audited.

### 5. `docs/migration-guide.md` §8 — the sufficiency criterion

`docs/migration-guide.md:316-319`. Before:

> **Sufficiency criterion:** a fresh-context agent given ONLY the handoff
> reaches `verify` green with the fidelity table matching, no improvised
> recovery and no questions asked. Validate by actually running one — twice,
> on two fresh copies — before calling the handoff done.

After:

> **Sufficiency criterion:** a fresh-context agent given ONLY the handoff
> reaches `verify` green with the fidelity table matching **and the section 9
> fidelity audit passed**, no improvised recovery and no questions asked. The
> added clause is not a formality: the table and `verify` are both shape checks,
> so a handoff that satisfies them alone has been shown to produce the right
> *number* of rows and nothing about what they say. Validate by actually running
> one — twice, on two fresh copies — before calling the handoff done.

### 6. Riders — checked rather than assumed

- **`docs/v0-test-design.md`: no change.** The protocol is a procedure carried
  out by people and agents, not a behaviour of the binary; nothing here is
  executable, so there is no case to design. Precedent for a spec-revision bump
  with no test-design rider:
  `openspec/changes/guide-documents-the-format-and-the-remote/proposal.md`
  ("No code change, no schema change, no verb change").
- **`docs/v0-entity-state-reference.md`: no change.** No entity moves between
  states; `dod` and `commits` keep the values and shapes they already have.
- **`scripts/check-doc-links.sh`** runs at landing: the guide gains one internal
  forward reference (§8 → §9) and §4 gains one (§4 → §9).

## Drafter's notes

1. **The sample floor is guessable, not derived.** "20 rows or 10 %" has no
   evidence behind it in this repository — it is a stated number chosen so the
   rule is checkable, which is better than "an adequate sample" but is not the
   same as calibrated. Whatever the owner picks, the property that matters is
   that it is written down.
2. **Nothing enforces this.** The protocol lives in a guide with no doc-lint
   over it (§17's deferred lint core), so its only enforcement is the reviewer
   who reads the import story's `gate`/`review` fields — the same class of
   actor that closed the observed round on structural checks. Part 5's "cite the
   dated record" is the thin thread the whole gate hangs from.
3. **`legacy: not recorded in the source` in `dod` is a new convention** with
   no verb support and no grammar behind it, unlike `commits`' `legacy:` form
   which R5 skips by name. It is prose in a prose field; a later reader could
   reasonably mistake it for a real DoD. Worth the owner's eye.
