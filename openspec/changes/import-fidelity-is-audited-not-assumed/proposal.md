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
an import round" — including the instruction to put a runnable criterion naming
the audit document on the adoption epic, which is what makes `epic close` refuse
without it; two additions to §4 (`docs/migration-guide.md:93`); and one clause
added to §8's sufficiency criterion (`docs/migration-guide.md:316-319`).
No code change, no schema change, no verb change, no verify rule change — the
criterion uses `criteria add` and `epic close` exactly as they already behave.

## Why

**Every check used to close an import story is structural.** Task **#236**'s
create event, in the tracked trail at `.selftracked/dump.sql:1838`, states the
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

One correction to the quoted note, made here rather than in the trail it is
quoted from: `verify`'s table carries **16 rule rows**, not 17 — R1–R13 and
R15–R17, with R14 folded into R1 and the row saying so
(`docs/v0-spec.md:2538`). The count in the quote is the reporter's; every count
this amendment states in its own voice is 16. The finding is unaffected: none
of the 16 reads detail text, and the only text-reading rule, R17, judges form —
control characters, UTF-8 validity, identifier grammar, date shape — never
meaning (`docs/v0-spec.md:2553`).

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

No code changes. One spec bullet names the boundary; the guide gains the
procedure that sits on the far side of it, plus one instruction that wires the
procedure's output into a close condition the existing verbs already execute.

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
5. **The audit's existence becomes an executable close condition.** The guide
   instructs the adopter to put a runnable criterion on the adoption epic —
   `criteria add <slug> --text '$ test -f <path of the audit document>'` —
   before the import story closes. `criteria check` **executes** every
   `$ `-prefixed criterion (`docs/v0-spec.md:2373`) and `epic close` refuses
   unless it passes for every runnable criterion
   (`docs/v0-spec.md:2425-2427`), so a missing audit document blocks the close
   with a non-zero exit rather than with a reviewer's attention. This is the
   only enforcement available without new code, and its two limits are stated
   rather than glossed: the criterion must be **authored before the close** —
   nothing forces it to exist — and it binds only epics **this tracker
   closes**, since an epic arriving CLOSED through `import` never passed the
   gate (`docs/v0-spec.md:2552`). The adoption epic is created live, which is
   why it is inside the gate.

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

1. **Actor, defined as an input set.** The auditor is **given** the source prose
   and the imported corpus (or the dump rendered from it), and is **not given**
   anything from the derivation: no derivation notes, no mapping table, no
   session transcript, no conversation with the deriver. The auditor is not the
   person or agent that authored the corpus. Freshness is stated this way — as
   what was handed over — because that is the only form an agent can be held to
   and the only one the audit record can name; it is the same construction §8's
   sufficiency criterion already uses for its handoff test ("a fresh-context
   agent given **ONLY the handoff**", `docs/migration-guide.md:316-319`). The
   deriver's own re-reading is not an audit: it re-runs the judgement that
   produced the corpus.
2. **Sample.** At least **20 rows or 10 % of the corpus, whichever is larger**,
   drawn by a **stated rule**: `shasum -a 256` the corpus file, take its leading
   hex digits mod k as the offset, and sample every k-th row in table order from
   there. The seed is a public property of the artefact being audited, so the
   sample is **recomputable by the reviewer** and cannot have been chosen after
   the answers were known — which is the only useful half of a tool-emitted
   sample, obtained with no new flag and no new verb. The draw is
   **stratified** so that every table with rows contributes at least one row,
   and so that **every DONE story is included when there are 20 or fewer of
   them**. The sample list is written down **before** checking starts; a sample
   chosen while checking is a sample chosen for its answer.

   **What 20 buys, stated so the number is defended rather than asserted.** For
   a defect present at rate `p`, a sample of `n` catches at least one with
   probability `1 − (1 − p)^n`: at n = 20 that is about **88 %** for a 10 %
   defect rate. Read the other way, a **clean** sample of 20 bounds the true
   defect rate at roughly **15 %**, not at zero — 29 rows would bound it at
   10 %, 59 at 5 %. The floor is therefore about *scattered* defects. The defect
   this protocol exists for was **systematic** — 48 of 48 — and a systematic
   defect shows at n = 1, which is why the load-bearing clauses are the
   stratification and the per-field completeness of part 3, not the size of the
   sample.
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
5. **Record, and one criterion that refuses without it.** The sample, its
   derivation (the corpus hash and the offset it produced), the per-row results
   and the verdict are saved as a **dated document** alongside the corpus's
   derivation notes, and the import story's `gate`/`review` fields cite it. An
   audit whose result lives only in a session is not evidence. Before the
   import story closes, the adoption epic carries a runnable criterion naming
   that document's path —
   `criteria add <slug> --text '$ test -f <path of the audit document>'` — so
   the document's absence is caught by a **command**: `criteria check` executes
   every `$ `-prefixed criterion (`docs/v0-spec.md:2373`) and `epic close`
   refuses unless it passes for every runnable one
   (`docs/v0-spec.md:2425-2427`). Its limits are part of the protocol, not
   footnotes to it: the criterion proves the document **exists**, never that its
   content is honest; it must be authored before the close, and nothing forces
   an adopter to author it; and it binds only an epic **this tracker closes** —
   an epic that arrived CLOSED through `import` never passed the gate
   (`docs/v0-spec.md:2552`). The adoption epic is created live, so it is inside
   the gate.
6. **DONE stories carry their evidence, and the residue is counted.** An
   imported DONE story carries a `dod` whenever the source states or implies
   what closed it. Where the source does not, `dod` may be set to
   `legacy: not recorded in the source` — **permitted, not required**: it is a
   convention no verb supports, `show` renders any non-empty `dod` as a
   Definition of Done (`docs/v0-spec.md:2363`), and requiring it would write N
   identical strings into a dump that is published and permanent. The fact it
   would record is already recorded twice over — by part 3's *unverifiable*
   verdict, with the row named, and by the counts below. Its DONE worklog row
   cites the commits that did the work when they are recoverable, and a
   `legacy:` cell with its reason otherwise. The fidelity table reports **two
   counts** — "DONE stories whose `dod` is empty" and "DONE stories on
   `legacy:` commits" — so the unverifiable residue is a number a reviewer
   reads, not something they find by accident. The first count is on emptiness
   rather than on the placeholder precisely because the placeholder is
   optional: an empty `dod` is the fact that needs a number.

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
- **`criteria` and `epic close` are used, not changed.** Protocol part 5's
  criterion is an ordinary `criteria add` on an ordinary epic, executed by the
  `criteria check` engine that already runs `$ `-prefixed criteria
  (`docs/v0-spec.md:2373`) at the close condition that already exists
  (`docs/v0-spec.md:2425-2427`). No verb learns anything, and no rule does.
- **No new `verify` rule.** Counting DONE stories with an empty `dod` inside
  `verify` was considered and is not proposed here: an advisory rule refuses
  nothing (`docs/v0-spec.md:2552`), so it would buy the same visibility the
  fidelity table's two counts already buy, at the cost of a rule id, code, a
  red fixture and a test-design rider. It stays a candidate for natively
  authored rows, which the guide never sees, and belongs to a task of its own.
- **The `--legacy` relaxations are untouched** (`docs/migration-guide.md:182`):
  the protocol asks an author to *record* what is unrecoverable, never to
  fabricate it.

## Status

Status: **accepted by the owner, 2026-09-01; applied 2026-09-02** · task
**#236** ("Import has no fidelity gate: structural checks pass while the
imported rows misstate the prose"), homed to epic `pilot-rework` (story S1) ·
review tier **FULL** (plan §5, D-EP7 — mandatory for anything touching the
spec) · **applied in the commit that cites #236; its hash is recorded here by
the bookkeeping commit that follows it**; the application addendum is at the
end of this document.

The owner's ruling of 2026-09-01, recorded here in English by meaning:
**accept as revised, with the drafter's three recommendations confirmed** —
(1) the protocol's numbers stand as proposed: a sample floor of 20 rows or
10 % of the corpus, whichever is larger, and the four fail-fields (status,
`dod`, `commits`, date); (2) of the options research's two enforcement
candidates, option E — the runnable criterion on the adoption epic — is
applied now, and option C — an advisory `verify` rule counting DONE stories
with an empty `dod` — is filed as task **#249** rather than folded in;
(3) the protocol governs **every** import round, rehearsals included, which is
why the guide's new section sits after §8 as the closing gate over §6, §7,
§7.1 and §8 alike. The revision this document carries after the options
research (`docs/research/2026-09-01-import-fidelity-gate-options.md`) is the
one accepted; nothing in it was amended at acceptance.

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
>   protocol: an independent sampled prose-versus-row audit by an actor given
>   the source prose and the corpus and nothing from the derivation, with a
>   sample rule whose offset is derived from the corpus's own hash so the
>   reviewer can recompute it, a recorded per-field verdict and a dated record
>   the import story's `gate`/`review` fields cite. It is part of an import
>   round's definition of done, and a round closed without it has been checked
>   for shape only. **One half of it is executable**: the guide has the adopter
>   put a runnable criterion naming the audit document's path on the adoption
>   epic, so `epic close`'s condition (3) refuses while the document is absent —
>   existence by command, content by review. That gate reaches only epics this
>   tracker closes; one arriving CLOSED through `import` never passed it.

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
> independent sampled prose-versus-row audit by an actor given the source prose
> and the corpus and nothing from the derivation, a sample whose offset is
> derived from the corpus file's SHA-256 so the reviewer can recompute it and
> whose floor is stated with what it does and does not buy, a per-field
> match/mismatch/unverifiable verdict, a dated record the import story's
> `gate`/`review` fields cite, and two counted residue figures — DONE stories
> whose `dod` is empty, and DONE stories on `legacy:` commits — so an unfilled
> `dod` is a number rather than an omission. The document's **existence** is
> enforced by a command rather than by attention: the guide has the adopter put
> a runnable criterion naming its path on the adoption epic, and `epic close`
> refuses while `criteria check` cannot pass it; its content stays a reviewer's
> subject, and an epic arriving CLOSED through `import` is outside the gate.
> §4 gains the authoring expectations for a DONE story's `dod` and commits and
> §8's sufficiency criterion gains the clause that the audit passed. No code
> change, no schema change, no verb change, no verify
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
> **What enforces what, plainly.** One thing here is executable and the rest is
> not. Part 5 has you add a runnable criterion naming the audit document's path
> to the adoption epic, so `epic close` refuses while that document is missing —
> that is a command, and it checks **existence only**. Whether the audit was
> honestly conducted, and whether its verdict was right, is a reviewer's
> judgement reading the document and the import story's `gate`/`review` fields.
> Nothing lints this guide, so the rest of this section is discipline you keep,
> not a gate you pass.
>
> **1. Actor.** The audit is run by an auditor who did not author the corpus and
> who is **given** the source prose and the imported corpus (or the dump) and
> **nothing from the derivation** — no derivation notes, no mapping table, no
> session transcript, no walkthrough from the deriver. Stating it as an input
> set is what makes it checkable: the audit record can name what was handed
> over, where "has a fresh mind" names nothing. The deriver re-reading their own
> work re-runs the judgement that produced it.
>
> **2. Sample.** At least **20 rows, or 10 % of the corpus, whichever is
> larger**, drawn by a **stated rule**: `shasum -a 256` the corpus file, take
> its leading hex digits mod k as the offset, and take every k-th row in table
> order from there. Record the hash and the offset — the reviewer recomputes
> them, which is what stops a sample from being chosen after its answers are
> known. **Stratify** so every table with rows contributes at least one, and so
> that **every DONE story is in the sample when there are 20 or fewer of them**.
> Write the sample list down **before** checking starts.
>
> Twenty is a floor with a known reach: it catches a defect present in 10 % of
> rows about **88 %** of the time, and a clean twenty bounds the real defect
> rate near **15 %**, not at zero (29 rows would bound it at 10 %, 59 at 5 %).
> Raise it if you want a tighter bound. The systematic defects this section
> exists for — a derivation script that dropped a field, a prose convention read
> the wrong way — show up at the first row that has them, which is why the
> stratification and the per-field completeness below matter more than the
> number.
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
> **5. Record, and make its absence fail a command.** Save the sample, its
> derivation (the corpus hash and the resulting offset), the per-row results and
> the verdict as a dated document alongside the corpus's derivation notes, and
> cite it from the import story's `gate`/`review` fields. An audit whose result
> lives only in a session is not evidence.
>
> Then make that document a close condition. On the adoption epic, **before the
> import story closes**:
>
> ```sh
> selftracked criteria add <slug> --text '$ test -f docs/research/<date>-import-fidelity-audit.md'
> ```
>
> `criteria check` executes every criterion whose text starts with `$ `, and
> `epic close` refuses unless it passes for every runnable criterion — so the
> epic cannot be closed while the audit document is absent. Two limits, so you
> do not over-read it: it proves the file **exists** and nothing about what is
> in it, and it only binds an epic *this* tracker closes — an epic that arrived
> already CLOSED through `import` never went through that gate. Your adoption
> epic is created live, so it does.
>
> **6. DONE stories carry their evidence, and the residue is counted.** An
> imported DONE story carries a `dod` whenever the source states or implies what
> closed it. Where the source says nothing, leaving `dod` empty is fine; you may
> instead write `legacy: not recorded in the source`, but it is **not
> required** — `show` prints any non-empty `dod` as a Definition of Done, and
> the string lands permanently in a published dump, so a corpus with fifty such
> stories would carry fifty identical sentences that read like DoDs and are not.
> The counts below record the same fact without that cost. Its DONE worklog row
> cites the commits that did the work where they are recoverable and a `legacy:`
> cell with its reason otherwise. Add two counts to the fidelity table — **DONE
> stories whose `dod` is empty** and **DONE stories on `legacy:` commits** — so
> the unverifiable residue is a number a reviewer reads rather than something
> they find by accident.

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
> what the source says closed the story. Where the source says nothing, leave
> the field empty and let the count carry it — nothing in the importer or in
> `verify` reads `dod`, so section 9 has you report the number of DONE stories
> whose `dod` is empty rather than write a placeholder into every one of them.
> Section 9 is where both are audited.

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
> *number* of rows and nothing about what they say. The handoff therefore also
> carries section 9's close criterion — `criteria add <slug> --text '$ test -f
> <audit document path>'` on the adoption epic — so a fresh agent following it
> cannot close the epic on shape alone. Validate by actually running one —
> twice, on two fresh copies — before calling the handoff done.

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

## Evidence

The design decided here is the one adopted in
`docs/research/2026-09-01-import-fidelity-gate-options.md`, which compared eight
options against the constraints the spec already fixes:

- **§1–§2** — the gap as the record states it, and the four constraints no
  option may break (no rule reads prose, `docs/v0-spec.md:1405`; a new rule
  ships with a red fixture; an advisory refuses nothing; `--legacy` relaxes
  exactly three things; a published dump is permanent).
- **§3 A, B, F, H** — the deltas this revision applies to the protocol: the
  actor clause as an **input set** (H), the SHA-256-derived sample offset as a
  recipe rather than as a new flag (B), and the sample-size calibration and its
  limit (F).
- **§3 E** — the runnable criterion on the adoption epic, with the close
  condition it leans on (`docs/v0-spec.md:2425-2427`, `docs/v0-spec.md:2373`)
  and both of its limits (`docs/v0-spec.md:2552`).
- **§3 C, D, G** — the three rejections this proposal now states rather than
  leaves implicit: an advisory `verify` rule (visibility already bought, at the
  cost of a rule), a door-level `import` refusal (a fourth relaxation, and
  permanent boilerplate), and a **required** `dod` placeholder — demoted to
  permitted, with the residue count moved onto emptiness.
- **§4** — the decision (A amended, plus E) and the eight deltas, of which this
  revision applies seven; the eighth, `docs/v0-spec.md:1405`'s unbacked
  "PROMPT.md-enforced" claim, is out of this amendment's scope and is a task.

## Drafter's notes

1. **Nothing enforces the protocol's *content*.** The audit document's
   existence is now a command (part 5's criterion), but the guide itself has no
   doc-lint over it (§17's deferred lint core, `docs/v0-spec.md:4201-4212`), so
   whether the audit was honestly conducted still rests on the reviewer who
   reads the import story's `gate`/`review` fields — the same class of actor
   that closed the observed round on structural checks. The criterion converts
   "someone must notice the audit is missing" into "a command fails"; it does
   not convert "someone must read it" into anything.
2. **The criterion is authored by the same actor it constrains.** Nothing forces
   an adopter to add it, and `$ test -f` passes on an empty file. It is the
   strongest gate available without new code, and it is worth the owner knowing
   that its floor is that low.

## Application addendum (2026-09-02)

Applied 2026-09-02 — 2 files: `docs/v0-spec.md`, `docs/migration-guide.md`,
plus this proposal. No code, schema, verb or verify-rule file changed. The
citations below are the **landed** ones, re-derived with `grep -n` on the
edited files after the edits landed.

1. **Spec: revision 3.125.** `docs/v0-spec.md:13` reads "DRAFT, revision
   3.125 — for owner review."; the new §10 bullet opens at `:3490`; the
   rev-3.124 history entry (this amendment's) opens at `:1342` and the
   closing line "(rev 3.125) → this revision." is at `:1370`. Note that the
   entry follows the rev-3.123 entry of `r5-reachable-not-merely-resolvable`,
   which landed first — hence 3.125 and not the "next" the draft left open.
2. **Guide.** §4's git-first paragraph now carries the two authoring
   expectations at `:139-148`; §8's sufficiency criterion with the "section 9
   fidelity audit passed" clause is at `:344-353`; the new §9 heading is at
   `:364` and the section runs to the end of the file (`:454`); its
   `criteria add` recipe is at `:431`.
3. **Proposal.** Status and ruling updated as above.
4. **Riders checked.** `docs/v0-test-design.md`: no change (no executable
   behaviour changes) — confirmed by `make gates`, which reports the case
   count unchanged at 1826. `docs/v0-entity-state-reference.md`: no change
   (no entity moves between states). No code, schema, verb or verify-rule
   change — the edited set is exactly the three documents named above.
5. **Gates at landing.** `scripts/check-doc-links.sh` exit 0 ("all relative
   links resolve"); `make gates` exit 0 — including
   `scripts/check-test-design.py` ("OK: 1826 cases, 28 prefixes", by class
   char=176/contract=1600/regression=50, unchanged) and
   `scripts/check-doc-links.sh` a second time inside the `make gates`
   pipeline.
6. **Verification.** A FULL-tier verification is owed at landing per plan §5 /
   D-EP7; the evidence belongs on story S1 of epic `pilot-rework`.
