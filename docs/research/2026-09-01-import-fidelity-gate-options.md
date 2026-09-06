# Import fidelity gate — options, evidence, decision

Date: 2026-09-01 (clock, UTC). Read-only design research for epic
`pilot-rework` story S1, task **#236**; working tree at `c5e0636`. Nothing here
is accepted; the amendment flow and the owner decide.

## 1. The gap, as the record states it

Task #236's create event, in the tracked trail at `.selftracked/dump.sql:1837`:
"Every check used to close the import story (counts, exit codes, verify,
sampled sha resolution) is structural; a corpus contradicting its source prose
passes all of them… 48/48 imported DONE stories had no dod; 7 had no commit
evidence and are permanently outside R5." The task is OPEN, homed to
`pilot-rework` (`selftracked show 236`, run 2026-09-01).

The structural checks are structural on purpose:
- R5 — "Non-`legacy:` commits resolve via `git cat-file`" (`docs/v0-spec.md:2542`).
- R6 — "DONE story ⇔ DONE worklog row with commits, both directions"
  (`docs/v0-spec.md:2543`). It asks for *some* commits, not *these* commits.
- No rule reads `dod`. The rule table has **16 rows** (R1–R13, R15–R17; R14
  folded into R1, `docs/v0-spec.md:2538`), and the only text-reading rule, R17,
  judges form — control characters, UTF-8, identifier grammar, date shape —
  never meaning (`docs/v0-spec.md:2553`).
- The importer never looks at `dod` either: it decodes the field
  (`internal/verb/import.go:138`), maps the md-table column
  (`internal/verb/import_mdtable.go:404,475`) and passes it through the same
  text validator every other string gets (`internal/verb/import_insert.go:331`,
  `:374-381`); its only other constraint is the schema default
  `dod TEXT NOT NULL DEFAULT ''` (`internal/schema/ddl.sql:118`).
- The spec settles why: a story's DoD "is a command/invariant, never prose — an
  authoring discipline (PROMPT.md-enforced), not a schema/verb gate, since no
  check distinguishes a command from prose" (`docs/v0-spec.md:1405`). That
  enforcement claim is thin: `PROMPT.md` names DoD three times only — an `edit`
  flag (`PROMPT.md:208`), the language rule (`:314`), the privacy note
  (`:396`) — and states no authoring discipline for it.

And the guide asks for none of it. `docs/migration-guide.md` (328 lines,
headings at `:14`, `:33`, `:63`, `:93`, `:141`, `:182`, `:202`, `:230`, `:249`,
`:272`) has no Definition-of-Done section; `dod` appears twice as a field name
(`:39`, `:162`); the one content sentence about commits asks for resolvability,
not correspondence — "Cite only strings that actually resolve as commits in the
repository" (`:137-139`); and the closest done-test, §8's sufficiency criterion
(`:316-319`), consumes a "fidelity table" defined as "expected per-status task
counts and per-table row counts derived from the source prose by independent
counting" (`:302-304`) — counts only.

## 2. Constraints every option must satisfy
1. **No rule may read prose as prose** (`docs/v0-spec.md:1405`).
2. **A new `verify` rule ships with a red fixture** — "a gate that cannot fail
   is decoration" (`docs/v0-spec.md:2555`).
3. **Advisory rules refuse nothing** — R16: "because R16 is **advisory**, the
   operator's only notice is a line `verify` prints and no commit ever fails
   on" (`docs/v0-spec.md:2552`).
4. **`--legacy` relaxes exactly three things** (`docs/migration-guide.md:185`,
   restated `docs/v0-spec.md:3275-3286`), and `import-prose-matches-the-landed-door`
   fixes the taste: "the relaxation reaches the cell, never the derived status"
   (`docs/v0-spec.md:3285-3286`).
5. **The published dump is permanent** — every `dod` written lands in git and
   redaction is deferred (`PROMPT.md:392-399`).

## 3. Options
### A — guide-only procedure (the draft)

`openspec/changes/import-fidelity-is-audited-not-assumed/proposal.md` adds
guide §9 (six parts: actor, sample, check, verdict, record, DONE-story
evidence), two §4 authoring expectations and one §8 clause.
*Catches:* every content defect an auditor can see in a sampled row — wrong
status, dropped `dod`, a commit range belonging to other work, a date
contradicting the prose. It is the only option that reads meaning at all.
*Misses:* everything outside the sample, and everything if the step is skipped.
*Cost:* guide text only; per round, one auditor pass over ~20–30 rows.
*Enforcement:* none — the draft concedes this in its note 2. The guide has no
lint over it (the doc-lint core is a §17 deferral, `docs/v0-spec.md:4201-4212`),
so enforcement is a reviewer reading the import story's `gate`/`review` fields,
the same actor class that closed the observed round on structural checks.
*Interactions:* none adverse — it is authoring-and-review discipline, which is
what `docs/v0-spec.md:1405` already says DoD is.

### B — tool-emitted deterministic sample

`import` (or a new read verb) emits a sample list seeded by the corpus hash.
*Catches:* nothing extra; it makes the sample provably fixed before checking.
*Misses:* the observed failure was not a gamed sample, it was no sample at all.
*Cost:* a new flag or verb, spec text, a fixture, tests — in a project whose
amendments repeatedly close with "no new verb, no new flag"
(`docs/v0-spec.md:556`, `:571`, `:673`, `:832`). *Enforcement:* none; emitting
a list refuses nothing.
**The useful half is free.** The same property comes from a stated derivation
in the guide: `shasum -a 256` the corpus, take its leading hex digits mod k as
the offset, sample every k-th row. The seed is public, the sample is
recomputable by the reviewer, and no code moves. Fold into A, drop the rest.

### C — an advisory `verify` rule (R18)

Count DONE stories with empty `dod`, and DONE worklog rows on `legacy:` commits.
*Catches:* the residue, on every tracker forever — natively authored rows
included, which A never touches. *Misses:* every content defect; a row with a
plausible wrong `dod` is green. *Cost:* the highest of the set — new R-id, code
in `internal/rules/`, a red fixture (constraint 2), a spec rule row, a
`docs/v0-test-design.md` rider. *Enforcement:* by constraint 3 an advisory
prints a line and refuses nothing — the identical visibility is what A's part 6
counts buy at zero cost.
*Interaction with `docs/v0-spec.md:1405`:* counting an **empty** column is a
presence check, not a reading of prose, so it does not contradict 1405. But if
the placeholder (G) lands, the rule must match the *text* `legacy: …` to tell
placeholder from real DoD — and that does. **Verdict: not now**; a real
candidate for a later native-side rule, filed as a task, not folded into #236.

### D — a corpus-level refusal (`import` refuses DONE + empty `dod`)
*Catches:* the exact observed shape, at the door, unconditionally. *Misses:* a
corpus that satisfies it with boilerplate — which is what it would mostly
produce. *Cost:* code, a new refusal token, spec §10 text, a fixture.
*Enforcement:* real (exit 1) — the only option that refuses at the door.
*Why it loses:* it is a **fourth relaxation** against a sentence saying
"exactly three things, nothing else" (`docs/migration-guide.md:185`), and it
points the wrong way against `docs/v0-spec.md:3285-3286`, which lets a
relaxation reach a cell whose evidence is unrecoverable but never *demands* a
cell be filled. Worse, it converts "the source said nothing" into a mandatory
string: under constraint 5 the observed corpus would have written 48 identical
`legacy: …` cells into a permanent published dump, and `show` prints `dod`
whenever it is non-empty (`docs/v0-spec.md:2363`), so each would render as a
Definition of Done. **Rejected.**

### E — the audit as a tracker criterion on the adopting epic

`criteria add <slug> --text '$ test -f docs/research/<date>-import-fidelity-audit.md'`
on the adoption epic, before the import story closes.
*Catches:* the audit's **absence**. `epic close` refuses unless "(3) `criteria
check` passes for every runnable criterion and every non-runnable criterion is
`met=1`" (`docs/v0-spec.md:2425-2427`), and `criteria check` EXECUTES every
`$ `-prefixed criterion (`docs/v0-spec.md:2373`). A missing audit document
blocks the close with a non-zero exit — a command, not a reviewer's attention.
*Misses:* the document's *content*; it proves only that a file exists.
*Cost:* one line of guide text plus one `criteria add` per adoption epic — no
code, no spec rule, no schema. *Enforcement:* the strongest available without
new code and the only one producing a refusal, with two honest limits: the
criterion must be authored before the close (nothing forces it to exist), and
it binds only epics **this tracker closes** — an epic arriving CLOSED through
`import` never passes the gate (`docs/v0-spec.md:2552`, R16's scoping). The
adoption epic is created live, so it is inside the gate.
*Interactions:* none. `criteria` are already the epic's acceptance surface; the
md-table corpus's missing `criteria` section (`docs/migration-guide.md:144-147`)
does not matter here, because this criterion is authored live, not imported.

### F — sample-size calibration
For a defect present at rate `p`, a sample of `n` rows catches at least one with
probability `1 − (1 − p)^n`. At **n = 20**: 88 % at p = 0.10, 64 % at p = 0.05,
99 % at p = 0.20. Inverted (`n ≈ ln(1−c)/ln(1−p)`, c = 0.95): 29 rows for
p = 0.10, 59 for p = 0.05. By the rule of three, a **clean** sample of 20 bounds
the true defect rate at roughly **15 %**, not at zero; 29 bounds it at 10 %,
59 at 5 %.
The decisive observation: **the defect that actually occurred had p = 1.0**
(48 of 48). Any sample containing one DONE story catches it. Sample size
governs *scattered* defects — a handful of wrong statuses — while systematic
ones, which is what a derivation script or a mis-read prose convention
produces, show at n = 1. So the load-bearing clauses are stratification and
per-field completeness, not the floor. **Keep 20 rows / 10 %**, and state the
calibration and its limit so the number is defended, not asserted — this
answers the draft's note 1.

### G — the `legacy: not recorded in the source` placeholder

Reserved-token check: the `legacy:` prefix has a defined meaning in **one**
column. R5 skips `legacy:`-prefixed **commits** cells by name
(`docs/v0-spec.md:2542`), the importer canonicalises a bare prefix from
`legacy_reason` "because R5 skips every `legacy:`-prefixed cell by name"
(`docs/v0-spec.md:2379`), and `--legacy` relaxation 2 defines the form for
done-work commits (`docs/migration-guide.md:189-192`). Nothing reserves it in
`dod`, and no reader treats it specially there.
Against the placeholder: a new convention with no verb support (the draft's
note 3 concedes this); `show` prints a non-empty `dod` as a DoD
(`docs/v0-spec.md:2363`), so it renders as one; it writes N identical permanent
strings into a published dump (constraint 5); and the distinction it claims to
record — "the source said nothing" versus "the deriver dropped it" — is exactly
what A part 3's third verdict (*unverifiable*) records, in the audit document,
with the row named. A dedicated column is worse still: a schema change plus a
version bump for a fact one count already carries.
*Decision:* make the placeholder **permitted, not required**; keep the two
counts, with the second reworded to count **empty** `dod`, which is the fact
that actually needs a number.

### H — making "a fresh actor" checkable

The guide already owns the mechanism: §8's sufficiency criterion is "a
fresh-context agent given **ONLY the handoff**… Validate by actually running
one — twice, on two fresh copies" (`docs/migration-guide.md:316-319`). That
defines freshness as an **input set**, not a state of mind, which is the only
form an agent can be held to. Restate protocol part 1 the same way: the auditor
gets the source prose and the imported corpus (or the dump) and nothing from the
derivation — no notes, no session, no mapping table. "Has not read the
derivation notes" then becomes a statement about what was handed over, which the
audit record can name.

## 4. Decision

**A, amended, plus E.** The content gate is a documented procedure (constraints
1–4 leave no alternative that reads meaning), and E is the one mechanism in the
existing tool that *refuses* when the procedure is skipped — an executable
close condition rather than a reviewer's diligence. B's useful property is
folded into A at zero cost; F calibrates A's number; G is demoted; H rewords
A's actor clause into something checkable.

Runners-up: **C** buys the same visibility as A's residue counts, refuses
nothing (constraint 3), and costs a rule, a fixture and a spec row — it
survives as a later candidate for natively authored rows. **D** is the only
door-level refusal and loses on constraint 4 plus the permanent boilerplate it
would create. **B** as code loses to B as a recipe; **G**'s placeholder loses
to G's counts.

### Deltas to apply to the draft proposal
1. **Part 1 (actor)** — replace "has not read the derivation notes" with the
   input-set form (H), naming what the auditor is given and what they are not.
2. **Part 2 (sample)** — add the derivation that fixes the sample publicly
   (B-as-recipe): offset from the corpus file's SHA-256, stated in the record,
   recomputable by the reviewer.
3. **Part 2, new sentence** — F's calibration: 20 rows catches a 10 % defect
   rate ~88 % of the time and a clean 20 bounds it near 15 %, not zero; the
   systematic defects this exists for show at any n, which is why stratification
   and per-field completeness carry the weight. Delete drafter's note 1.
4. **Part 6** — the placeholder becomes permitted, not required; the second
   count becomes "DONE stories whose `dod` is **empty**". Drop drafter's note 3.
5. **Part 5 (record) and guide §8** — add E: the adoption epic carries a
   runnable criterion citing the audit document's path, so `epic close` refuses
   without it (`docs/v0-spec.md:2425-2427`), with its two limits stated (author
   it before the close; an epic arriving CLOSED through `import` is outside the
   gate, `docs/v0-spec.md:2552`).
6. **Guide §9 opening** — say plainly what enforces this: one executable
   criterion for the document's existence, review for its content. The guide is
   not lint-gated (`docs/v0-spec.md:4201-4212`).
7. **Accuracy** — where the amendment speaks in its own voice, `verify` has
   **16 rule rows**, R14 folded into R1 (`docs/v0-spec.md:2538`); "17 rules"
   stands only inside the quoted #236 note.
8. **Out of scope, worth a task** — `docs/v0-spec.md:1405` calls DoD discipline
   "PROMPT.md-enforced" while `PROMPT.md` states no such discipline
   (`PROMPT.md:208`, `:314`, `:396`).

## 5. Open questions for the owner
1. **The numbers** — 20 rows / 10 %, and the four fail-fields (status, `dod`,
   `commits`, date). F defends 20 as a floor and says what it does not buy;
   raising it to 29 buys a 10 % bound at ~50 % more auditor time.
2. **The placeholder** — permitted (recommended) or required? Required makes an
   absent DoD explicit, and writes identical permanent strings into a published
   dump that `show` renders as DoDs.
3. **Enforcement appetite** — accept E's criterion as the enforcement, or also
   commission C (an advisory rule with its fixture and spec row) so the residue
   is verb output on every tracker rather than a number in a document?
4. **Scope** — every import round including rehearsals, or the live install
   only? The draft places §9 as a terminal section over all of them; the
   rehearsal rounds are where the structural checks all passed, which argues for
   all, at a per-rehearsal cost.
