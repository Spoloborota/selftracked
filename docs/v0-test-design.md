# selftracked v0 — test-case design

Revision 125, 2026-12-05.

Status: this is the **phase-3 deliverable** of epic `stabilization` (story
S4, epic criterion 4): the test-case design over the state space the
spec-derived oracle models. It enumerates state and cross-entity
combinations from exactly these inputs — `docs/v0-entity-state-reference.md`
(Revision 2, "the reference" below), the two divergence audits
(`docs/research/2026-07-27-model-vs-code-divergence-audit.md`,
`docs/research/2026-07-27-divergence-audit-second-pass.md`), and the
adjudicated defect tasks they filed — with explicit pruning rules, and
states what it deliberately does not cover. Its format authority for how
cases will eventually be implemented is
`docs/research/2026-07-26-go-testing-practices.md`; its coverage-technique
authority is `docs/research/2026-07-26-entity-lifecycle-modeling-practices.md`
recommendations 4–5 (0-switch floor with reserved 1-switch escalation;
pairwise across entity-state factors), which that document assigned to
phase 3. **This document designed tests; phase 4 implements them.** The
implementation vehicle, ordering and governance are phase 4's to settle.

## Revision history

Revision 2 records phase 4's first landing, task **#129**: the nine `pending`
rows the load door's amendments carried are `contract`, and the four paired
rows that pinned the pre-fix door are re-pointed at the amended contract.
Revision 3 records the second, task **#128**: the twelve `pending` rows of
the path-root bound are `contract`, and the three paired rows that pinned
the pre-fix doors and the pre-fix resolution base travel with them.
Revision 4 records the third, task **#126**: R11's four `pending` rows —
the existence, mode and relativity conditions of the effective hook
location — are `contract`, and the `char` row that pinned the pre-fix
lexical comparison is re-pinned on the answered register entry.
Revision 5 records the fourth, task **#135** facet (a): R12's epic half now
correlates the matching events row with the terminal transition, so
`TC-EPIC-165` is added for the forged-epic fixture and `TC-IMP-06` is
`contract`; the two rows that read `detail` into the import provenance row
(`TC-EVENT-40`, `TC-IMP-40`) are re-pointed at the amended contract.
`TC-TASK-153` stayed `pending` at that revision — the task half's detail
correlation has no detail to read (§5.9 fixes a `set-status` row's detail as
the `--note` text) — and facet (b)'s `TC-IMP-07` moved to the owner's
design-ruling task; revision 12 records both as `contract` on the rulings.
Revision 6 records the fifth, task **#127**: `epic dissolve`'s terminal-epic
precheck now stands ahead of the cascade, so the three `pending` rows
(`TC-EPIC-28`, `TC-EPIC-33`, `TC-STORY-75`) are `contract`; the four rows
that pinned the pre-fix cells — `TC-EPIC-29` and `TC-STORY-73` (the CLOSED
end state, reached before by a cascade the matrix rolled back), `TC-STORY-74`
(the DISSOLVED self-edge that committed) and the `char` row `TC-EPIC-34`
(`SS-2`'s per-epic answer, which the landing splits by verb) — travel with
them, and `TC-EPIC-166` is added for the layer-precedence `SS-57` recorded
for this site as child-dependent.
Revision 7 records the sixth, task **#131**: `config set` now enforces
§6.2's canonical-decimal spelling for `idle_days` and `prime_cap`, so the
five `pending` rows of that domain (`TC-META-08`, `TC-META-09`,
`TC-META-12`, `TC-META-13` and the fuzz row `TC-META-15`) are `contract`.
The landing closes the round trip the load door's own refusal names: the
value domain is one predicate now, shared by both doors, so a spelling
`config set` writes is one `load` admits.
Revision 8 adds one `char` row, `TC-HOOKS-49`, from story S2's close
critic round: R11's chaining clause carries no executable-bit condition
— rev 3.48 attached the mode check to the first clause only — so an
incumbent wrapper that chains the generated pair while git will not run
it leaves R11 silent. The row pins that silence as a drift guard while
the amendment proposal `chaining-clause-requires-executability` is open,
and it asserts no correctness: a failure there is a question for the
proposal. No existing row changes class, and §13's counts are recomputed
by the script.
Revision 9 records the seventh landing, task **#122**'s consequence: the
amendment `terminal-epics-refuse-reopening-writes` made `criteria check`
on a terminal epic record nothing, which is the first exception to the
four rows that generalized over "any write verb". `TC-PAIR-03` and
`TC-PAIR-17` name it — the pair is not regenerated, so a fresh pair stays
fresh by being left alone and a stale one stays stale — while `TC-PAIR-27`
and `TC-SW-01` record that the exception does **not** reach their
refusal arm, the divergence check standing ahead of the transaction that
decides to record nothing. `TC-REG-28` remains the row that asserts the
exception itself. No row changes class and no row is added or removed.
Revision 10 records the eighth landing, task **#130**: the amendment
`reimport-into-a-carrying-epic-refuses` closes the silent duplication a
re-import produced, so `TC-EVENT-39` turns from `pending` to `contract`
— exit 1, code `worklog-exists`, no row appended — and `TC-SW-19`, the
`char` row that pinned the duplication, is re-pinned on the refusal it
now observes. No row is added or removed, and §13's counts are
recomputed by the script.
Revision 11 records the ninth landing, task **#134** (carrying #150's
overlapping half): the amendment
`unknown-section-refusals-name-the-vocabulary` gives the md-table reader's
unknown-heading refusal the same three parts the empty-corpus refusal
carries — the section bounded, the format, the closed heading vocabulary —
so `TC-IMP-46` turns from `pending` to `contract`. No row is added or
removed, and §13's counts are recomputed by the script.
Revision 12 records the tenth landing, the R12 code change carrying both
owner design rulings: `r12-story-half-names-its-discriminator` (**#142**)
and `r12-scopes-detail-correlation-to-epics` (**#146**). `TC-IMP-07` turns
from `pending` to `contract` on the ruled pair — the lawful stories-only
legacy corpus stays `verify`-green because §10's per-epic obligation
widened with the rule to cover an epic that received terminal story rows,
and the trail-less DISSOLVED story is refused at `load`'s pre-rename
battery, which is the only door left once no lawful import produces the
shape. `TC-TASK-153` turns `contract` on the ratified existence test, and
its vehicle moves from `cli` to `unit` to sit beside `TC-IMP-06`, the
sibling row of the same rule: the code already satisfied it, so the row is
a ratification pin against silent widening and not a red-to-green proof.
No row is added or removed, and §13's counts are recomputed by the script.
Revision 13 records the eleventh landing, the exit-class batch: **#103**
(`set-status --dup-of` reaches the §4 grammar the positional uses), **#111**
(the amendment `external-tool-failure-names-its-class`) and **#120** (the
criterion lookup tells a missing row from a driver failure). No row changes
class — all three are `regression` rows, and a regression flips by the
manifest deletion, not by a class change — but two rows lose a deferral
their landing closed: `TC-REG-09` now asserts the exit-1 class of a
malformed `--dup-of` value, and `TC-REG-17` names the exit-1 half the
amendment assigns instead of deferring to a ruling that had not been made.
§14 drops **#103** and **#111** from the amendment-flow halves it lists as
not covered: #111's half is the landed amendment, and #103's was settled as
a code fix under §6.1 as already written, with no amendment needed. No row
is added or removed, and §13's counts are recomputed by the script.
Revision 14 records the twelfth landing, the dictionary-token batch: **#118**
(the `CLASS[@SCOPE]` shapes a reference cannot address are refused, the
current-root move is refused on both arms, and the amendment
`paths-set-is-the-upsert` states the re-set semantics `SS-16` left open) and
**#152** (the amendment `duplicate-points-backward`: `--dup-of` points at the
older task). `TC-REG-24` keeps its `regression` class and loses the deferral
its case carried to "whatever SS-16's amendment settles"; the two `char` rows
that pinned the unstated re-set (`TC-PATH-33`, `TC-PATH-34`) are `contract` on
the amendment, `TC-PATH-35` staying `char` because the third question `SS-16`
bundles — whether `paths set` creates the root directory — is unanswered;
`TC-TASK-201` is **added** for #152, which had no row, the defect having been
found while authoring `TC-REG-01` rather than by the audits §10 is derived
from. §14 drops **#118** from the amendment-flow halves it lists as not
covered. §13's counts are recomputed by the script.
Revision 15 records the thirteenth landing, the terminal-and-qualifier batch:
**#101** (`terminal-route-clauses-apply` — a `worklog add` refusal names only
routes the epic's terminal status still admits), **#114**
(`close-conditions-state-their-qualifiers` — close condition (5)'s witness is
an original row, joining §5.7's exclusion list, and condition (2)'s domain is
the story rows), **#119** (`runnable-criteria-name-a-command` — the runnable
prefix classifies inclusively and `criteria add` refuses a runnable criterion
that names no command) and **#115** (`create-notes-reach-the-trail` — a
`create` events row's detail carries the `--note` text). Four rows —
`TC-REG-07`, `TC-REG-20`, `TC-REG-21`, `TC-REG-25` — keep their `regression`
class and lose the deferrals their cases carried to "whichever the task
settles"; each now names the amendment that settled it. `TC-REG-20`'s case
additionally records that its condition-(5) half rides the unit suite while
its `cli` vehicle carries the condition-(2) half, the (5) state being
reachable through no door. §14 drops **#114** from the amendment-flow halves
it lists as not covered. No row is added or removed, and §13's counts are
recomputed by the script.
Revision 16 records the fourteenth landing, which empties the `pending`
class: **#132** (`divergence-refusals-state-both-directions` — each of the
three §8.4 refusals names both recovery directions and the git test that
selects between them, and the absent-sidecar arm drops the `run selftracked
load first` advice a database-bearing tracker can never take) turns
`TC-SIDE-19`, `TC-SIDE-28`, `TC-SIDE-39`, `TC-SIDE-44` and `TC-SW-02` from
`pending` to `contract`; **#133** (`staging-files-are-gitignored` — the
generated `.gitignore` covers all four staging patterns explicitly rather
than two of them by prefix accident) turns `TC-PAIR-47`–`TC-PAIR-50` with
them. The same landing carries **#157**
(`chaining-clause-requires-executability`, spec rev 3.69): R11's chaining
clause now enforces the executable bit its first clause always did, so
`TC-HOOKS-49` — the `char` row that pinned the silence while the amendment
was a proposal — is `contract` on the enforced warning and re-cites #157 in
place of #126. It is the third `char` row re-classed by the landing that
answered the question it pinned, after `TC-EPIC-34` and `TC-SW-19`. No row
is added or removed, and §13's counts are recomputed by the script.
Revision 17 records the fifteenth landing, the B6 batch: **#95**
(`story-titles-are-editable`, spec rev 3.76 — `--title` applies to a story
reference too, and the story `edit` event records `title: old→new`), **#97**
(the `prime` triage list and total exclude parked tasks, as §6.2's `park` row
already said they do) and **#110** (`show epic:SLUG` lists its linked
artifacts forward, text and `--json`). One row — `TC-REG-03` — keeps its
`regression` class and loses the deferral its case carried to "either applied
… or refused", now naming the amendment that settled it; `TC-REG-05` and
`TC-REG-16` needed no edit, their cases having stated the settled behaviour
already. No row is added or removed, and §13's counts are recomputed by the
script.
Revision 18 records the sixteenth landing, the B6-L7B batch: **#108** (every
registered sub honours `--json` on success as one JSON document,
`json-success-shapes-are-stated`, spec rev 3.77), **#98** (the ten-item
minor-warts bundle) and **#162** (the three verb-surface residues of B6-L7A).
Two rows are edited to say what landed rather than what was expected:
`TC-REG-14` now states that the sweep is driven off the registry table and
that the per-verb shapes are code rather than spec rows, the amendment having
settled the CLASS rule alone; and `TC-REG-06`'s checklist items (4) and (10)
name their settled outcomes — the `--force` condition on a live home stands
and only its message changes, and `normalizeGit`'s error loses its §6.1
refusal class rather than becoming reachable. Both ids leave
`test/expected-fail.txt`, which the flip empties. No row is added or removed,
and §13's counts are recomputed by the script.
Revision 19 records the seventeenth landing, S8's property and mutation
suites: `TC-SW-20` and `TC-SW-21` now have their `prop` vehicle
(`test/prop`, pgregory.net/rapid), and `TC-SW-21`'s replay contract is
driven against rapid's own persistence machinery. One row is edited to say
what landed rather than what was expected: `TC-SW-20`'s invariant CADENCE is
now stated — the pure-SQL `verify --fast` partition after every action and
the full `verify` at the end of every generated sequence, instead of a full
run per action. The change is a cadence, not a weakening: the full-only
rules are functions of the final state, the write pipeline regenerates the
tracked dump after every action, and the split is what keeps the suite
inside a gate's budget (measured: ~30x per invocation). No row is added or
removed, no class changes, and §13's counts are recomputed by the script.
Revision 20 records the eighteenth landing, S8's landing B: the dump
byte-determinism matrix, the schema-gate completeness gate, the git-argv
sweep of task **#164** and R11's variant-table extension. Eighteen rows are
ADDED and none is edited or removed: `TC-OBS-87`-`TC-OBS-93` (the
serializer's determinism, seam by seam, and the cross-runner digest
comparison the CI matrix owns), `TC-DB-73`/`TC-DB-74` (every CHECK and
trigger the DDL declares must name a red fixture, plus the guard on the
parser that enumerates them), `TC-HOOKS-50`-`TC-HOOKS-55` (§7's chaining
spellings and its two must-not-match comment directions, driven through R11
itself rather than through the matcher alone), `TC-PATH-39`, `TC-IMP-64` and
`TC-IMP-65` (the three git-argv defenses that had no test: the `--`
terminator at `paths move` and at `import`'s source-file bound, and the
shape bound that keeps a non-citation `commits` cell away from `git show`).
Section 12's platform row gains a named carve-out, cross-OS dump equality
being §16's own gate rather than a platform semantic. No class changes and
section 13's counts are recomputed by the script.
Revision 21 records a design correction rather than a landing, the one task
**#143** filed when #129 landed: `TC-META-35` asserted **exit 1** for a dump
whose `meta` lacks `schema_version`, while §8.5 refuses exactly that dump in
its explicit required-rows check (`docs/v0-spec.md` §8.5 step 3) and states
exit 2 as what a failure at this boundary carries (`docs/v0-spec.md` §8.5
step 2, where the whitelist's "hard refusal (exit 2)" is spelled out), and
`internal/load/verb.go`'s `classifyRefusal` maps every refusal to 2 — the
neighbouring `TC-META-37` already asserted exit 2 for the same door and the
same section. The cell now reads exit 2. One row is edited, none is added
or removed, no class changes, and section 13's counts are unaffected.
Revision 22 records the nineteenth landing, task **#163** — the residue
register's item 8, which widens to its whole class what #98 landed on
`--reason` and `--resolution` alone: one shared trimmed-non-empty predicate
at every free-text flag door, with the doors deliberately left on the bare
`== ""` test naming their reason in the code. One row is ADDED,
`TC-REG-30`, and none is edited or removed; §10's preamble names it as the
one member of the regression population filed outside the two audits, and
its case states the class's BOUND as well as the class — `config set
production_globs` keeps the spec's sanctioned whitespace opt-out, positional
operands being outside the flag-door class. No class changes; section 13's
counts move by that one row and are recomputed by the script.
Revision 23 records what story S9's own close round found in revisions 21
and 22, and repairs both in place. `TC-REG-30`'s enumeration gains the
`set-status --note` door: revision 22's sweep read the class as the doors
written `== ""`, so the one door written `!= ""` — the closing-note gate,
which a whitespace-only note passed into the append-only events trail — was
never seen, and revision 22's claim that the doors left bare "name their
reason in the code" was not true of it. Revision 21's citation is corrected
too: §8.5 refuses a dump whose `meta` lacks `schema_version` in its
required-rows check at step 3, and states exit 2 at step 2, where the
whitelist's "hard refusal (exit 2)" is spelled out; the paragraph had put
both on step 2. One row is edited, none added or removed, no class changes,
and section 13's counts are unaffected.
Revision 24 is presentational and adds no case: a pre-publication review of
what a stranger meets on the hosting platform found this document's opening
screen carried a fifteen-hundred-word revision-history run with no
navigational heading, so the history now sits under a heading of its own.
The same bump also carries a rendering repair made earlier, while the
document still bore revision 23: `TC-DB-31` and `TC-DIM-41` each quote a
verb's refusal message around a bare placeholder, and GitHub's renderer
takes such an angle-bracket run for an unknown HTML tag and drops it from
the page, so both messages reached a reader with the placeholder they pin
missing; the `<N>` placeholder in each cell — inside `schema v<N>` in the
first and `criterion <N>` in the second — now carries backticks of its
own. Beyond those two cells no line moved and nothing was reworded, and
section 13's counts are untouched.
Revision 25 records the twentieth landing, the code half of the amendment
`text-rules-gain-a-bound-and-a-detection-half` (spec rev 3.81, commit
`72de5af`), whose own application addendum routes this document as the
follow-up. **Thirty-three rows are ADDED** and none is removed. R17, the
detection half of the write-time text rules, is covered by
`TC-OBS-94`–`TC-OBS-104`: one row per clause of the rule (control character,
the NUL a SQL predicate cannot see, the kebab grammar, the five identifier
bounds, the story id the schema's `GLOB` admits), the repair clause every
finding carries, the safety of the rule's own output asserted on bytes, its
quoting rule, its green side including this repository's own tracked dump,
its partition membership asserted directly rather than inferred, and the
joint load-then-`verify` reproduction. §11.1's render bound is covered at
`TC-OBS-105`–`TC-OBS-107` (`prime --json` and the human digest) and
`TC-OBS-108`–`TC-OBS-110` (`STATE.md`, both of its sinks, the
Recent-activity `detail` included), each set carrying the invariant in the
other direction — a value a write door would have accepted is never altered
by a renderer. §4's bounds at the write doors are `TC-EPIC-167`,
`TC-PATH-40`–`TC-PATH-42`, `TC-ALINK-22`/`TC-ALINK-23` and
`TC-IMP-66`–`TC-IMP-68`; the story-id ceiling is `TC-STORY-111` with the id
domain at `TC-STORY-112`; the shared predicate both halves call is
`TC-EPIC-168` (shape and bound are separate questions) and `TC-DISP-47` (the
control set and the rune-counted position); and the dispatcher's four
argv echoes, the echo half's residue, are `TC-DISP-44`–`TC-DISP-46`.
Three rows are edited to say what the landing made true rather than what
preceded it: `TC-OBS-45` and `TC-OBS-50` name R17 in the full partition and
in `--fast` — the fast set is no longer "every pure-SQL Stage-1 rule + R15",
R17 fetching by SQL and judging in Go — and `TC-REG-18`'s case records that
its long-story-id leg no longer reaches the echo path it was written for,
§4's bounds now refusing that id at the identifier battery first; the
fixture's slug leg was re-seeded inside the 64-rune bound and the story-id
assertion moved to `TC-IMP-67`. Section 12 loses the slug-kebab half of one
omission row, the grammar having gained a stated gate at both layers. No
class changes — every added row is `contract` — and section 13's counts are
recomputed by the script.
Revision 26 records the twenty-first landing, the amendment
`invalid-utf8-is-refused-at-every-text-door` (spec rev 3.82), applied spec
and code together. **Nine rows are ADDED** and one is REWRITTEN. The
argv doors are `TC-DISP-48` (the refusal itself, over a seven-door column
sample), `TC-DISP-49` (the two tracked artifacts still decoding, asserted
on their bytes), `TC-DISP-50` (`epic dissolve --why`, the door that
reached neither write-time text rule — task **#194** — with its three
write sites), `TC-DISP-51` (the shared predicate, including the lawfully
encoded U+FFFD that separates the rule from a decoder's substitution) and
`TC-DISP-52` (lawful multi-byte content still stored). The corpus file is
`TC-IMP-69`–`TC-IMP-71`, the JSON half carrying the assertion no exit code
can make — that the store holds no `EF BF BD` the operator never wrote.
R17's new clause is `TC-OBS-111`, reached the only way its state is
reachable. `TC-DISP-43` is REWRITTEN rather than extended: its property
now reads as three disjuncts, the invalid-UTF-8 seed moves to the refused
side — the row previously certified the defect by leaving that seed on the
stored side and asserting it round-trips — the round-trip clause is scoped
to stored values, and the artifacts-decode clause joins it. Its
neighbours `TC-DISP-34`, `TC-DISP-35` and `TC-DISP-40` are untouched:
they are about valid UTF-8 throughout. No class changes — every added row
is `contract` — and section 13's counts are recomputed by the script.
Revision 27 records the twenty-second landing, the amendment
`a-corpus-is-data-not-documentation` (spec rev 3.83), applied spec and code
together. **Twelve rows are ADDED and none is edited**, the sweep the
proposal ran having found no tracked fixture, corpus or template whose
behaviour the rule changes — the change is purely additive against the
fixture population, so every row below needed a new fixture rather than an
adapted one. The four shapes the ruling names are `TC-IMP-72`–`TC-IMP-75`,
each asserting **no row of any kind was written** rather than the exit code
alone; the state machine's own termination behaviour is `TC-IMP-77` and
`TC-IMP-78` (the close rule in both dimensions, the red case the naive
reading imports green) and its precedence `TC-IMP-79`/`TC-IMP-80`, which
pin the two states in both directions so neither an early exit nor a
stuck-open state is discovered after the fact. `TC-IMP-76` is the
over-detection regression and `TC-IMP-83` its accepted counterpart — the
four-space list continuation that now refuses, where what is pinned is the
refusal's quality rather than a green exit. `TC-IMP-81` is the bound and
`TC-IMP-82` the JSON reader, untouched by a rule that lives inside the
md-table one. No class changes — every added row is `contract` — and
section 13's counts are recomputed by the script.
Revision 28 records the twenty-third landing, the amendment
`a-criterion-can-be-corrected` (spec rev 3.84), applied spec and code
together. **Twenty-four rows are ADDED and one is REWRITTEN.** The added
block is `TC-CRIT-60`–`TC-CRIT-83`, one per shape of the new `criteria
edit` door: the red-then-green motivating case (`TC-CRIT-60`, the only row
that pins what the verb EXISTS for rather than what it does), the reset on
both routes an acceptance arrives by (`TC-CRIT-61`, `TC-CRIT-62`), the
event in all three of its shapes plus its bound (`TC-CRIT-63`–`TC-CRIT-66`,
the bound asserted against an independent oracle rather than by calling the
bounding function under test), the terminal guard on all three terminal
provenances (`TC-CRIT-67`–`TC-CRIT-69`, the import-closed one explicit
because the carve-out exists and this door does not take it), the
identifier refusals (`TC-CRIT-70`–`TC-CRIT-72`), the two-spellings pair and
its boundary (`TC-CRIT-73`, `TC-CRIT-74`), the four text gates including
the bare-prefix bypass test (`TC-CRIT-75`–`TC-CRIT-78`), `no-change`
(`TC-CRIT-79`), the kind flip in both directions (`TC-CRIT-80`,
`TC-CRIT-81`), and the `--json` document with the registry sweep beside it
(`TC-CRIT-82`, `TC-CRIT-83`). `TC-CRIT-20` is REWRITTEN, not deleted:
exactly half of its claim — that no route rewrites a criterion's text — is
now false, the other half — that no route removes the row, and that the
generic `edit` verb still does not reach criterion text — stays true and is
what it now asserts. That row also changes CLASS, `char` → `contract`: it
was a characterization of an unanswered question (`T-7`, `SS-12`), and the
question is answered, so what remains is a stated contract. It is the only
class change; every added row is `contract`. Section 13's counts are
recomputed by the script.

Revision 29 records the twenty-fourth landing, the amendment
`paths-set-does-not-create-the-root` (spec rev 3.85), applied spec and code
together. **Eight rows are ADDED and one is REWRITTEN.** The added block is
`TC-PATH-43`–`TC-PATH-50`, one per shape of the new missing-root warning:
the `--json` mode, where STDOUT stays the one document and the warning rides
STDERR as the overlap warning does (`TC-PATH-43`); the negative control
without which an unconditional warning would pass (`TC-PATH-44`); the
both-warnings call that pins their order (`TC-PATH-45`); the ephemeral row,
warned because R2 has no ephemeral exemption (`TC-PATH-46`); the re-set,
warned because the warning is keyed on the root and not on the row's
novelty (`TC-PATH-47`); the default-scope token spelling, which is
`dictToken`'s and not the overlap warning's `research@` (`TC-PATH-48`); the
R2 arc from the warned set to green (`TC-PATH-49`); and the regular file at
the root path, which does not warn because R2 does not report it either
(`TC-PATH-50`). `TC-PATH-35` is REWRITTEN and changes CLASS, `char` →
`contract`: it characterized the last open question of `SS-16` — whether
`paths set` creates the root as `init` does — and the question is answered,
so what remains is a stated contract. It is the only class change and the
only rewritten row; every added row is `contract`. Section 13's counts are
recomputed by the script. With this landing §4.3's `TC-PATH` preamble no
longer names an open question, `SS-16` having closed in the reference.

Revision 30 records the twenty-fifth landing, the amendment
`show-surfaces-what-the-row-stores` (spec rev 3.86), applied spec and code
together. **Eight rows are ADDED and none is rewritten or reclassified.**
The block is `TC-OBS-112`–`TC-OBS-119` in §8.2, beside the `show` rows it
extends. Three cover the DUPLICATE half: the canonical named in text and
`--json` with the `"#NN"` string form §4 fixes (`TC-OBS-112`), the negative
control without which an unconditional key would pass (`TC-OBS-113`), and
the disappearance after `reopen`, the one path that clears `dup_of`
(`TC-OBS-114`). Five cover the story half: all three fields
(`TC-OBS-115`), exactly one of them with the other two absent rather than
present-and-empty (`TC-OBS-116`), none of them on a bare `story add` with
the episodes still rendering (`TC-OBS-117`), a `dod` past §11.1's
1024-rune prose bound emitted whole (`TC-OBS-118`), and the placement of
the field lines above the episode lines (`TC-OBS-119`). `TC-OBS-13`–
`TC-OBS-17` are untouched and must stay green — `TC-OBS-15`, the story's
episode listing, is the closest neighbour and the new lines ride above it.
Every added row is `contract`; no class changes. Section 13's counts are
recomputed by the script.

Revision 31 records the twenty-sixth landing, the amendment
`every-door-takes-the-form-the-tool-prints` (spec rev 3.87), applied spec
and code together. **Two rows are ADDED and none is rewritten or
reclassified**, both `regression`: `TC-REG-31` for task **#43** and
`TC-REG-32` for task **#22**, the two tasks the #43 ruling directed to be
carried as one amendment. Two rows rather than one because §10's derivation
is one case per adjudicated defect task and a shared row would leave one
task id untraceable here; `TC-REG-31` is a checklist case over the
tolerance's nine obligations, the shape `TC-REG-06` already uses for a
bundle, and the registry-driven obligation inside it follows `TC-REG-14`'s
precedent of a single registry-walking case rather than twenty-two copies of
one. §10's naming paragraph gains both tasks, since neither belongs to the
population that section derives itself from. Five rows named by the
amendment stay green and are NOT rewritten — `TC-REG-02`, `TC-TASK-181`,
`TC-DIM-24`, `TC-OBS-115` and `TC-OBS-119`. Section 13's counts are
recomputed by the script.

Revision 32 records the twenty-seventh landing, the amendment
`the-gate-names-its-partition` (spec rev 3.88), applied spec, hooks and CI
together. **Two rows are ADDED and none is rewritten or reclassified**,
both `contract`. `TC-HOOKS-56` sits beside `TC-HOOKS-32` in §5.6: the
rc-triage RED row asserts the refusal, and the new row asserts what the
refusal now SAYS — the partition it ran and the rule classes it skipped —
so the message contract and the exit contract fail separately.
`TC-PAIR-56` sits beside `TC-PAIR-08` and `TC-PAIR-54` in §5.8, the
fresh-clone `load` cell and the R1-in-`--fast` row: it pins the CI step
§16 now carries, `load` then full `verify` against this repository's own
tracked tracker. Neither row is a `regression` case and no `TC-REG` row is
added for task **#46**: the family §10 derives is one expected-fail case
per adjudicated code defect, and what this landing asserts is a message's
wording and a repository gate's contract, both traced through the `cites`
cells instead. `TC-HOOKS-32`, the rest of the `TC-HOOKS` rc-triage and
chaining families, `TC-PAIR-07`, `TC-PAIR-20` and `TC-SCAF-17` stay green
and are NOT rewritten. Section 13's counts are recomputed by the script.

Revision 33 records the twenty-eighth landing, the amendment
`ci-runs-the-gate-not-a-copy-of-it` (spec rev 3.89), applied spec, CI and
scripts together. **Three rows are ADDED and none is rewritten or
reclassified**, all `contract`: `TC-OBS-120`, `TC-OBS-121` and
`TC-OBS-122` sit beside `TC-OBS-54`–`TC-OBS-57` in §8.3, the family the
installed-copy drift step uses — one row per normative property of §16's
new doc-links step (the tracked-set file list with its refusal and its
unstaged-deletion skip; the check's stated ceiling; the red fixture). No
`TC-SCAF` row and no `E-SCAFFOLD` card column is added: the doc-links
gate observes markdown links rather than scaffold members, and §7.7.1's
card is about the latter. No `TC-REG` row is added for tasks **#81** and
**#79** either — §10's family is one expected-fail case per adjudicated
code defect, and what this landing asserts is a repository gate's
contract, traced through the `cites` cells instead. `TC-SCAF-46`, which
asserts that `make gates`' exit code is not a drift verdict, becomes more
true with a further step inside the target and is NOT rewritten;
`TC-OBS-54`–`TC-OBS-57` and the rest of the `TC-SCAF` drift family stay
green. Section 13's counts are recomputed by the script.

Revision 34 records the twenty-ninth landing, the amendment
`a-status-filter-reaches-the-rows-it-names` (spec rev 3.90), applied spec
and code together. **One row is ADDED and one is rewritten, neither
reclassified**: `TC-REG-33` (regression, task **#31**) pins the new
`--status LABEL` / `--labels` refusal, its positive and negative controls,
and the ordering against the vocabulary refusal; `TC-OBS-21` is widened to
record that reaching the hidden LABEL class now requires `--labels`, while
the recorded default it already asserted stays unchanged. Section 13's
counts are recomputed by the script.

Revision 35 records the thirtieth landing, the amendment
`the-projection-escapes-the-text-it-embeds` (spec rev 3.91), applied spec
and code together. **Four rows are ADDED and none is rewritten or
reclassified**, all `contract`: `TC-OBS-123`–`TC-OBS-126` sit beside the
render-bound family in §8.4/§8.5, one row per facet of the new Markdown
escape — the `textrules` helper's own truth table, the Active-epics span,
the Recent-activity span (and the clip-then-escape composition order), and
the empty-tracker document pinned whole against a pre-change literal.
Section 13's counts are recomputed by the script.

Revision 36 records the thirty-first landing, the amendment
`the-idle-clock-starts-when-the-epic-does` (spec rev 3.92), applied spec
and code together. **One row is ADDED and none is rewritten or
reclassified**: `TC-EPIC-169` (contract, task **#69**) sits beside the R10
family, asserting that a freshly created and activated epic with no
worklog row at all stays silent under trigger (b), since the clock now
measures from the later of the last non-correction append and
`epics.created_at`. Section 13's counts are recomputed by the script.

Revision 37 records the thirty-second landing, the amendment
`a-given-flag-carries-text` (spec rev 3.93), applied spec and code
together. **One row is ADDED and one is rewritten, neither reclassified**:
`TC-REG-30` is split into two named classes — the bare-emptiness doors
task **#163** already carried, and the never-tested doors task **#172**'s
amendment newly screens — since the two were reached by different
findings and carry different message shapes; `TC-REG-34` (regression, task
**#172**) carries that second class's negative controls, the `set-status`
ordering against the closing-note gate, the `rel add` render fix, the
corpus door, and the accepted trigger residue, asserted as still open.
Section 13's counts are recomputed by the script.

Revision 38 records the thirty-third landing, the amendment
`blank-text-names-its-invisible-set` (spec rev 3.94), applied spec and
code together. **Two rows are ADDED and none is rewritten or
reclassified**: `TC-CRIT-84` (contract, task **#173**) pins a criterion
text built entirely of invisible runes refused at the existing door
message, unchanged in wording; `TC-REG-35` (regression, task **#173**)
re-asserts the class `TC-REG-30`/`TC-REG-34` state for white space, now
for the enumerated invisible set — one case per named class and singleton,
with the negative controls that keep genuine text, combining marks and
private-use code points admitted. Section 13's counts are recomputed by
the script.

Revision 39 records the thirty-fourth landing, the amendment
`git-mv-needs-a-tracked-file` (spec rev 3.95), applied spec and code
together. **Six rows are ADDED and one is rewritten, none reclassified**:
`TC-PATH-51`–`TC-PATH-55` (contract) form a fifth partition of the
`--with-files` transport-condition block — the tracked root, the
repository with nothing tracked, the gitignored root, a genuine `git mv`
failure surviving a truthful precheck, and the precheck's own ADR-0001
class-1 argv; `TC-REG-36` (regression, task **#38**) carries the same
partition's negative controls and the fallback-on-error case a fixed
precheck must not become. `TC-PATH-27` gains the word its case always
assumed — the artifacts are **tracked** — a clarification and not a
reclassification; `TC-PATH-24`, `TC-PATH-28`–`TC-PATH-30` and `TC-PATH-39`
are the arms this amendment must not disturb and are unchanged. Section
13's counts are recomputed by the script.

Revision 40 records the thirty-fifth landing, the amendment
`import-opens-the-corpus-before-it-reads-it` (spec rev 3.96), applied spec
and code together. **Four rows are ADDED and none is rewritten or
reclassified**, all `contract`: `TC-IMP-84`–`TC-IMP-87` sit in §9.1's
reader family, one row per facet of the non-blocking open — a writer-less
FIFO taking the existing empty-corpus refusal inside a 2s hang-detector
bound rather than blocking forever, a delayed writer still being read in
full, the process-substitution and missing-path/directory refusals
surviving unmoved, and a writer that attaches only after the open still
producing the empty-corpus refusal by name rather than a wait. Section
13's counts are recomputed by the script.

Revision 41 records the amendment
`a-closed-vocabulary-value-is-a-verb-refusal` (spec rev 3.97). **One row is
rewritten and none is added or reclassified** — `TC-META-11`, whose exit and
citing cells now match the amended §3.2 and which closes rider task
**#179**; `TC-META-10` (`config set idle_days 0`), the same
positive-integer domain refused in-domain at exit 1, is the row it now
points at and is **not** rewritten; §13's counts are recomputed by the
script and are unchanged, the row count being unmoved.

Revision 42 records the amendment `the-design-gate-reads-its-own-summary`
(spec rev 3.98), applied spec and script together. **One row is ADDED and
none is rewritten or reclassified**: `TC-OBS-127` (contract, task **#202**)
sits beside the doc-links gate's `TC-OBS-120`–`TC-OBS-122`, asserting that
the S4 gate now compares §13's stated figures with the figures its own scan
computes and that its red fixture plants four distinct defects — a stale
total, a stale per-prefix row, a stale "as of" revision and a duplicated
anchor. §13's counts are recomputed by the script — which, from this
revision on, also **checks** them.

Revision 43 records the amendment `the-idle-anchor-has-a-reader` (spec rev
3.99, task **#204**), which gives `epics.created_at` — the anchor §7's
R10(b) measures its idle window from — its first reader outside the tracked
dump. **Seven rows are ADDED and none is rewritten or reclassified**:
`TC-EPIC-170`–`TC-EPIC-176`, one per obligation, beside the
`E-EPIC / observation: epic show` family they extend. Two of the seven are
negative controls — `TC-EPIC-173` for `epic list` and `TC-EPIC-174` for
`prime` — and they carry more weight here than usual, because this field is
unconditional and therefore reaches every `epic show` output on every
tracker: they are what distinguishes a scoped landing from a leak through
the headline function the listing shares. `TC-EPIC-141`–`TC-EPIC-143` and
every R10 row (`TC-EPIC-151`, `TC-EPIC-169`, `TC-EPIC-152`–`TC-EPIC-157`)
were re-checked and stay true unrewritten: none claims a key set or a line
count, and this amendment computes nothing and changes no verdict. §13's
counts are recomputed by the script, which also checks them.

Revision 44 records the amendment
`the-projection-escapes-the-reference-it-prints` (spec rev 3.100, task
**#201**), which adds `events.entity` to §11.1's Markdown escape — the
third span in the same sink, left open on purpose by the rev-3.91 landing.
**One row is ADDED and one is rewritten, neither reclassified**:
`TC-OBS-128` (contract, unit) sits beside `TC-OBS-123`–`TC-OBS-126` and
asserts the entity span on an event with an EMPTY `detail`, the shape an
`archive` event actually writes, so no other escape on the line can mask
the result; `TC-OBS-125` is rewritten only in the clause that claimed
`entity` renders as stored, its subject — the Recent-activity `detail`
span and the composition order — unchanged, which is why the id is
preserved rather than superseded. The residue the amendment does NOT close
— R17 still carries no grammar check for `entity`, so a tag-shaped token
leaves `verify` green — is pinned by a characterization test rather than a
new row. §13's counts are recomputed by the script, which also checks them.

Revision 45 records the amendment `epics-created-at-is-bounded-and-shaped`
(spec rev 3.101, task **#203**), which closes both doors on
`epics.created_at` — the anchor R10 trigger (b) has measured from since spec
rev 3.92 and which, until now, no bound and no shape check had ever seen.
**Five rows are ADDED and none is rewritten or reclassified**: `TC-IMP-88`–
`TC-IMP-90` in §9.1's import family for the door, `TC-OBS-129` and
`TC-OBS-130` in §8.3's R17 run for the store. The two halves are separated
on purpose and the row pair `TC-IMP-88` / `TC-OBS-130` is where that shows:
the door judges **range** — a date later than the import moment is not an
event date — and the rule judges **form** — a value no verb could have
written — so a correctly shaped far-future stamp is a refusal at one and
green at the other, and a row asserting otherwise at either place would make
the rule's own sentence false. `TC-IMP-90`'s three derivation legs and
`TC-OBS-130`'s partition leg are the negative controls: the first proves the
new call did not become a second bound on values already bounded, the second
that R17's placement is unchanged and `load` still accepts the crafted dump.
`TC-OBS-102`'s green half — this repository's own tracked dump — was
re-checked against the new clause and stays true unrewritten, every epic row
here already carrying the canonical form. §13's counts are recomputed by the
script, which also checks them.

Revision 46 records the fix for task **#197**, a rendering defect and not an
amendment: `paths set`'s overlap warning now routes its token through
`dictToken`, so a default-scope row reads `research` and not `research@`.
`TC-PATH-48`'s row is REWRITTEN to expect the two warnings to agree; no row is
added, deleted or reclassified, and §13's counts do not change.

Revision 47 records the amendment
`the-dictionary-refuses-a-class-no-reference-can-address` (spec rev 3.102,
task **#36**), which closes `classScope` — the one shape test `paths set`
and `paths move` share — on the two class spellings §4's reference grammar
reserves. **Four rows are ADDED and none is rewritten or reclassified**:
`TC-PATH-56`–`TC-PATH-59` in §9's E-PATH block, three refusal rows (the
`epic` class scoped and unscoped, a `#`-prefixed class word-shaped and
task-shaped, and the same two tokens at the second door) and one negative
control. `TC-PATH-40`–`TC-PATH-42`, the §4-bound rows the new ones sit
beside, are **not** touched: the bound and the reservation are two different
questions about the same token, and a rewrite there would mean this
amendment had moved a bound, which it does not. `TC-PATH-59` is what
separates the reservation from a general suspicion of odd class names — a
numerically-spelled class parses as an artifact class and fails only at the
store, so it stays lawful and written. §13's counts are recomputed by the
script, which also checks them.

Revision 48 records the amendment
`a-parked-filter-names-only-the-statuses-that-can-be-parked` (spec rev
3.103, task **#188**), which stops `list` answering a fifth spelling of the
matches-nothing-by-construction filter: §5's `tasks` CHECK permits a
non-empty `parked` only on `OPEN` and `NEEDS-TRIAGE`, so `--parked` beside
any other `--status` is refused `usage` at exit 1 rather than answered with
an empty listing. **One row is ADDED and none is rewritten or
reclassified**: `TC-REG-37` in §10, on the derivation §13 states for that
section — one row per adjudicated defect task. `TC-REG-33` (#31's LABEL
row), `TC-REG-32` (#22's `--epic` row) and `TC-REG-06` item (2) (#98's
vocabulary row) share this verb and none of the new row's clauses, and are
**not** touched; nor are `TC-TASK-183` and `TC-DIM-17`, the two
characterization rows that ask whether `--parked` restricts or merely
includes — a question this amendment deliberately does not answer. §13's
counts are recomputed by the script, which also checks them.

Revision 49 records the amendment
`the-link-door-refuses-the-glyphs-the-projection-escapes` (spec rev 3.104,
task **#208**), which closes the door half of the pair whose sink half
landed as `the-projection-escapes-the-reference-it-prints`: §4 now refuses
`<` and `&` — §11.1's escaped set exactly — in an artifact `class`, `scope`
and relpath, at `link`, the door that creates an artifacts row. **One row is
ADDED and none is rewritten or reclassified**: `TC-ART-49` in §4.1's E-ART
block, carrying all eight legs in one assertion cell (the 2 × 3 refusal
matrix, the regression control and the crafted-dump legacy-row `unlink`) —
eight ids for one predicate at one site would inflate §13's counts without
adding a contract. `TC-ART-33`, the containment fuzz seed family over the
relpath domain, is **not** widened: `<` and `&` are not containment-relevant
and a path-shape row must not come to assert a charset contract. No `TC-REG`
row is added — the new row asserts the contract directly at the door and the
trace runs through its `cites` cell, as the sibling amendment's landing did.
§13's counts are recomputed by the script, which also checks them.

Revision 50 records the amendment
`a-trail-reader-refuses-a-reference-that-names-nothing` (spec rev 3.105,
tasks **#182** and **#211**), which closes the existence gap the two trail
readers shared: `log` resolves its reference against the owning table and
`rel tree` resolves its id against `tasks` before either reads, and a
reference naming nothing takes the already-shipped `not-found` at exit 1
instead of an empty collection at exit 0. **Two rows are ADDED and none is
rewritten or reclassified**: `TC-REG-38` for #182 and `TC-REG-39` for #211,
one per adjudicated defect task as §10's derivation requires, in §10 rather
than under a per-verb family — `log`'s existing cases are spread across six
prefixes with no single family owning the verb, and no `TC-REL` prefix
exists in §13's closed prefix table at all. `TC-EVENT-44`…`-46`,
`TC-OBS-24`…`-28`, `TC-OBS-32`…`-34`, `TC-TLINK-42`…`-44`, `TC-REG-03` and
`TC-REG-32` all exercise valid references or the ordering silences, share no
clause with this change and stay green unchanged. §13's `regression`
provenance paragraph names both tasks among the rows filed outside the two
audits; its counts are recomputed by the script, which also checks them.

Revision 51 records the amendment
`the-evidence-sink-normalizes-what-it-captures` (spec rev 3.106, task
**#193**), which closes the one write into a TEXT column with no gate on
its path: `criteria check` stored a criterion's captured output raw, so a
control byte reached `epic_criteria.evidence` and a no-newline capture was
cut at a raw BYTE index that could fall inside a multi-byte rune — either
one making `verify` report an R17 finding whose own message says no verb
wrote the value. The ruling is **normalize at the sink, never refuse**.
**Five rows are ADDED and none is rewritten or reclassified**:
`TC-CRIT-85`…`TC-CRIT-88` in §7's `E-CRIT` family, one per shape the sink
must answer for — a control byte, an invalid sequence, the straddling-rune
clip, and the invisible rune the sink deliberately does NOT touch — and
`TC-REG-40` in §10 for the adjudicated defect task, carrying the
byte-identical ASCII half that keeps the normalizer from becoming a
rewrite of every evidence line. `TC-CRIT-27`, `TC-CRIT-29`, `TC-CRIT-37`,
`TC-CRIT-38` and the terminal-epic pair `TC-CRIT-46`/`TC-CRIT-47` assert
the pass/fail-plus-timestamp shape and the `persist=false` branch this
change never reaches, share no clause with it and stay green unchanged;
`TC-REG-13`, the `#107` rune-boundary precedent, is EXTENDED BY
`TC-CRIT-87` rather than rewritten — the clip site is a different one.
`TC-CRIT-88` pins a deliberate NON-widening, so a later reader does not
read the omission as an oversight: §6.1's invisible set is a flag-door
rule §8.1's gate has never carried, and the sink mirrors that gate's set
by construction. §13's `regression` provenance paragraph names #193 among
the rows filed outside the two audits; its counts are recomputed by the
script, which also checks them.

Revision 52 records the amendment
`three-doors-compose-the-refusal-the-driver-used-to-print` (spec rev 3.107,
task **#28**), which closes the last three raw pass-through sites #28 names,
all of them already licensed **by class** by §6.1's constraint-refusal rule
and its "as their batches touch them" clause: `park` on a non-parkable
status, `set-status` into and out of LABEL, and every one of `import`'s five
INSERT sites. Exit codes and JSON `code` tokens are UNCHANGED — the ruling
governs the `message` field alone — and every schema constraint stays in
place as the backstop that binds every writer, §8.5's `load` door included.
**Three rows are ADDED and fifteen are re-pinned.** The added ones are
`TC-REG-41`, `TC-REG-42` and `TC-REG-43` in §10, one per door. The re-pinned
ones are of two kinds. Four QUOTED the raw string and are re-pinned to the
composed message: `TC-TASK-07`, `TC-TASK-15` (whose "regardless of trigger
order" claim survives as a statement about the ORDER OF TWO GO CALLS,
`screenLabelEdge` standing before `screenTransitionNote`), `TC-TASK-168`
(re-pinned AND reclassified `char` → `contract`: the row's whole subject was
that no section stated a shape, and one is now stated for this door) and
`TC-DIM-14` (`X:matrix` → `X:verb`). Ten ATTRIBUTED the refusal to the
matrix without quoting it — `TC-TASK-23`, `-31`, `-39`, `-47`, `-49`, `-50`,
`-51`, `-52`, `-53`, `-54` — and are re-pinned to the verb screen with the
matrix named as the backstop; their exit code and `code` token were right
and stay. `TC-REG-02` gains one clause: `park`'s `not-found` is now spoken
by `scanTask` rather than by the #94 RowsAffected sweep, byte-identically,
the sweep staying as the backstop, and the row's other five verbs are
unchanged. `TC-TASK-57` is amended without changing what it asserts, gaining
the clause that the refusal is the verb's own and that the LABEL→LABEL
self-edge is outside "into and out of". `TC-TASK-55` (that self-edge),
`TC-TASK-56` (`reopen` on a LABEL row, a different verb) and every
`set-status` row that does not involve LABEL stay green UNCHANGED. So do
`TC-STORY-25` and `TC-DIM-10`, deliberately: they pin the `stories.blocked`
CHECK reached through the §8.5 `load` door, which no pre-check here touches,
and they are the proof that this change composed three doors rather than
muting a class — no new row is added for the raw-text fallback, because
those two already are it. A later pass finds six more rows that also
attributed the `park` refusal to the `parked` CHECK and had gone unlisted
above: `TC-TASK-67`, `TC-TASK-85`, `TC-TASK-94`, `TC-TASK-103`,
`TC-TASK-112` and `TC-DIM-02`, re-pinned to the same composed-message
wording as `TC-TASK-168`. §13's `regression` provenance paragraph names #28
among the rows filed outside the two audits; its counts are recomputed by
the script, which also checks them.

Revision 53 records the amendment
`text-mode-shows-the-rune-instead-of-obeying-it` (spec rev 3.108, tasks
**#183** and **#198**), which closes the render side of two rune classes at
once: §11.1 stated ONE shape transform on a stored value and stated it with
an exclusivity clause, so every text-mode render emitted the value's bytes
unaltered by contract — a lawfully admitted bidi override reversed the
operator's line, and a `load`-seated or raw-SQL-seated control byte opened a
CSI sequence in the terminal across seven columns. The rule §11.1 gains is
class-wide, its set closed and stated once, and the escape runs AT THE SINK
ONLY: no write door changes, and `--json` and the dump stay the faithful
channels. **Thirteen rows are ADDED and none is rewritten or reclassified.**
The added ones are `TC-OBS-131` (the helper's own table, with the negative
controls that are the row's load-bearing half), `TC-OBS-132` (the three
`STATE.md` spans and the pinned composition order) and `TC-OBS-133`
(`prime`'s digest against its JSON payload); `TC-TASK-202` and `TC-TASK-203`
for `show`, `list` and `ready`; `TC-EPIC-177` for the epic surfaces,
carrying the artifacts sub-row that proves the composed-line reading of site
9; `TC-STORY-113`, `TC-EVENT-50`, `TC-TLINK-46`, `TC-PATH-60` and
`TC-CRIT-89` for the remaining site families, one per family because a
single combined assertion would pass with fifteen of seventeen sites
unpatched; and `TC-REG-44` and `TC-REG-45` in §10, one per adjudicated
defect task, the first planted through an ORDINARY door and the second
through a CRAFTED DUMP — the two planting routes both exercised, because a
fixture that planted everything by crafted dump would leave unproved the
fact that makes #183 a defect at all. `TC-REG-35` stays green with its
ASSERTIONS UNCHANGED and only its call sites renamed to
`textrules.Invisible`, which is the proof §6.1's predicate MOVED rather
than being copied; `TC-OBS-123`–`TC-OBS-126` (the Markdown escape's own
family), `TC-OBS-108`–`TC-OBS-110` (the render-bound family), `TC-EPIC-176`
(`created_at` is not clipped — the escape adds no clip) and `TC-CRIT-88`
(the sink's deliberate non-widening, a STORAGE question this render rule
does not touch) all stay green unchanged. §13's `regression` provenance
paragraph names both tasks among the rows filed outside the two audits; its
counts are recomputed by the script, which also checks them.

Revision 54 records the amendment
`close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store` (spec rev
3.109, task **#210**), which closes both doors on `epics.close_sweep` — the
one column of the six that holds a DIFFERENT canonical form from
`epics.created_at`, and the reason revision 45's clause could not simply be
widened. The column had two writers with two shapes: `epic close` wrote the
UTC day, `import` bound the raw corpus field, and the literal word `swept`
imported at exit 0 — asserted green by this repository's own e2e suite until
this revision. **Ten rows are ADDED and none is rewritten or
reclassified**: `TC-OBS-134` and `TC-OBS-135` in §8.3's R17 run for the
store, `TC-IMP-91`–`TC-IMP-98` in §9.1's import family for the door. The
pair `TC-OBS-134` / `TC-OBS-129` is where the two canonical forms show: the
**day-only** value revision 45's clause reds for `created_at` is the one
`close_sweep` requires, and the **timestamp** value that clause accepts is
red here — a row asserting one shared predicate would make both clauses
false. `TC-IMP-93` and `TC-IMP-94` are the placement discriminators: a
corpus row carrying BOTH an explicit `created_at` and a `close_sweep`
reaches the INSERT through a branch that skips the anchor derivation
entirely, so a resolver placed there leaves exactly that row unparsed.
`TC-IMP-96`–`TC-IMP-98` pin the year guard the same door gains, one row per
consumer plus the low end. `TC-IMP-88`–`TC-IMP-90` and `TC-EPIC-175` stay
green with their fixtures UNCHANGED and un-re-dated — the derived anchor
keeps its timestamp form and only the column changes — and `TC-REG-43`'s row
records the one fixture value this amendment re-dates, its own subject
untouched. §13's counts are recomputed by the script, which also checks them.

Revision 55 records the amendment
`the-timestamp-form-is-judged-in-every-column-that-holds-it` (spec rev 3.110,
task **#209**), which finishes what revision 45 began: R17's date-shape clause
landed on `epics.created_at` alone, and the four columns beside it holding the
SAME form — `tasks.created_at`, `tasks.updated_at`, `worklog.date` and
`events.at` — carried no shape verdict at all, so four letters seated by a
crafted dump or raw SQL left both `verify` partitions green. **Five rows are
ADDED and none is rewritten or reclassified**: `TC-OBS-136`–`TC-OBS-139` in
§8.3's R17 run for the store, `TC-IMP-99` in §9.1's import family for the one
live writer that could produce the state. The per-column split of
`TC-OBS-136`–`TC-OBS-138` is the rows' load-bearing property, not verbosity:
the four bindings are four separate table entries, so an assertion made once
over the set cannot see one of them missing, and each fixture's anchor is a
stamp unique to its column because the fixture mutates the serialized dump as
TEXT. `TC-OBS-139` carries the placement and far-future legs `TC-OBS-130`
carries for the epic column, plus the seed's own green leg — the four lawful
rows must leave R4, R8 and R12 silent, or the red legs prove nothing about R17.
`TC-IMP-99` is the door's only half here and it adds NO refusal: an author date
whose UTC year leaves `0000..9999` disqualifies the git leg the way an
unparseable one already does, and the explicit date wins. `TC-OBS-129`,
`TC-OBS-130` and `TC-OBS-134`–`TC-OBS-135` stay green with their fixtures
UNCHANGED — the predicate they assert is the one this revision reuses. §13's
counts are recomputed by the script, which also checks them.

Revision 56 records the amendment
`a-durable-artifact-is-read-from-one-instant` (spec rev 3.111, task **#180**):
the standalone `dump` verb and `verify` composed a durable artifact and a
verdict from MANY instants — one `dump` is 16 independent statements against a
pool that pins nothing, a full `verify` up to 42 — so a concurrent write landing
between any two of them produced a dump whose header disagreed with its own
rows, or a verdict about no state. §3.1 gains the read-side twin of its BUSY
sentence and each pass now runs inside one deferred read transaction, released
before the first output byte. **Six rows are ADDED and none is rewritten or
reclassified**: `TC-REG-46` and `TC-REG-47` in §10 for the two seams, one per
surface, because the derivation there is one case per adjudicated defect task
and these two are the halves #180's own direction names in order; `TC-DB-75` in
§5.3's posture family for the negative control on the reader's FIRST statement;
`TC-OBS-140` and `TC-OBS-141` in §8.4 for the close point and for determinism;
`TC-OBS-142` in §8.3 for the one read that stays OUTSIDE the transaction. The
split between the two regression rows is load-bearing rather than verbose: the
serializer's seam and the battery's seam are different mechanisms at different
granularities, and a shared row would leave a missing binding at either seam
invisible. `TC-OBS-141` is the control that keeps the whole set honest — with no
concurrent writer not a byte moves, and the determinism suite proves it with its
fixtures UNCHANGED and its digest unmoved. Nothing in `internal/dump`'s or
`internal/verify`'s existing suites is edited: they keep passing a `*sql.DB`
where the new interface is taken, which is the measurement that the signature
change is source-compatible for pool callers. §13's counts are recomputed by the
script, which also checks them.

Revision 58 records the amendment `import-bounds-the-corpus-it-reads` (spec rev
3.113, task **#187**): `readCorpusFile` ended in an unbounded read on both
platforms — `io.ReadAll` on unix, `os.ReadFile` off it — so `import --file`
pointed at an endless source was read into one `[]byte` until the allocator
gave up. What is read is now bounded at 67108864 bytes and `readCorpus` refuses
a longer corpus with the **new** token `too-large`, exit 1, above the
empty-corpus and UTF-8 judgements. **Two rows are ADDED and none is amended or
reclassified**: `TC-IMP-100` in §9.1's import family for the bound itself —
both sides of it plus the leg that proves the limit is on the read and not on a
check after it — and `TC-IMP-101` for the source a `Stat`-based cap would wave
through, a `/dev/fd/<n>` of an in-process `os.Pipe`. `TC-IMP-84`–`TC-IMP-87`,
the rows the FIFO amendment landed, stay green **and are not rewritten**: this
change alters how many bytes the read will take, never how the open behaves or
what is done with the bytes. §13's counts are recomputed by the script, which
also checks them.

Revision 57 records the amendment
`the-discard-is-announced-only-once-nothing-can-refuse` (spec rev 3.112, task
**#186**): `load --force` printed "discarding local database: …" before
`Build` ran, so a dump that parsed and then failed a §8.5 build-stage gate
refused at exit 2 with the announcement already on the operator's terminal and
the database byte-identical. §8.3 now states the ordering as the contract — the
summary is printed only after every gate has passed, immediately before the
atomic rename — and the code is a reorder and nothing else. **One row is ADDED
and one is AMENDED IN PLACE, none is reclassified**: `TC-REG-48` in §10, per
that section's one-case-per-adjudicated-defect-task rule, carrying both legs in
one fixture because an ordering defect is only pinned by a pair — a refusal leg
that asserts silence plus a byte-identical database, and a happy leg that
asserts the announcement is still printed exactly once with its text unchanged,
without which deleting the message would pass; and `TC-DB-58` in §5.3, whose
sentence already claimed "the discard is the last step, not the first" about
the DB file and now extends it to the message, `TC-REG-48` named as its
evidence since no fixture binds that row by id. A second row was weighed and
refused: splitting one sentence's subject across two ids would leave the
E-DB "Deletion" claim answerable in two places. The happy-path rows are NOT
rewritten — `TC-SIDE-06`, `TC-SIDE-14`, `TC-SIDE-23`, `TC-SIDE-33` and
`TC-PAIR-33` all describe a `load --force` "with a parsing dump", the leg where
`Build` succeeds and the announcement is still printed — and neither are the
Stage-0 `TC-LOAD-29` … `TC-LOAD-32`, which assert DB-file immutability on a
build-stage refusal and say nothing about stderr: this change asserts beside
them rather than altering them. The two degraded announcement variants gain no
row of their own: they are branches INSIDE the moved function, not call sites,
and a fixture for them must first manufacture an unreadable database, a state
no verb produces. The residual is stated and untested by decision — a failing
`os.Rename` still leaves the announcement standing over an untouched database,
which is an infrastructure error that names itself, and injecting a rename
failure needs scaffolding this suite does not have. §13's counts are recomputed
by the script, which also checks them.

Revision 59 records the amendment
`the-hook-refuses-to-overwrite-a-pulled-dump` (spec rev 3.114, task **#185**):
past the rc triage the generated pre-commit ran `dump`, `state` and `git add`
unconditionally, and `verify --fast` skips R1, so in the externally-changed
state it performed the local-DB-is-good move §8.4 reserves for the operator —
tension `T-21`. The hook now asks `strk prime --json` before the
overwrite and refuses the commit on `"dump_divergence":true`. **One row is
RECLASSIFIED and one is ADDED.** `TC-PAIR-30` moves `char` → `contract`: it
pinned the overwrite as observed behaviour, and it now asserts the mandated
chain — divergent state, hooks activated, `git commit` refused at exit 1, the
message naming both recoveries, and `.selftracked/dump.sql` and `STATE.md`
untouched **and unstaged**. The staging half is not decoration: the defect is
the overwrite, so a row asserting only the exit code would go green against a
hook that refused *after* `git add`. `TC-HOOKS-57` is added beside
`TC-HOOKS-56`, the precedent for a wording contract that fails separately from
an exit contract; it pins the phrases an operator needs and nothing about the
exit, which `TC-PAIR-30` owns. `TC-PAIR-29` is **not** moved: it pins a bare
`strk state` in the same state (`SS-49`), which this amendment does not
touch, and neither are the eleven rc-triage rows of §5.6 — the new check sits
after the triage and answers non-divergently for them. §13's counts are
recomputed by the script, which also checks them.

Revision 60 records the fix for task **#178**, a documentation correction and
not an amendment: `TC-TLINK-01` still attributed the repeat `rel add`'s refusal
to the composite PRIMARY KEY as an `X:check` abort, where since the amendment
`constraint-refusals-compose-their-messages` the verb pre-check
`refuseExistingEdge` (`internal/verb/relations.go`) refuses it first, with code
`constraint` and a composed message naming both endpoints and the type and
pointing at `rel rm`, the PRIMARY KEY left as an unsurfaced backstop — the
attribution `SS-63` already carries. **One row is REWRITTEN.**
`TC-TLINK-01` is re-worded to that mechanism and re-cited to `spec:§6.1`
beside `spec:§5.6`; no row is added, deleted or reclassified, and §13's counts
do not change.

Revision 61 records the amendment
`each-edit-branch-refuses-the-flags-it-does-not-read` (spec rev 3.115, task
**#189**): §6.2's `edit` row stated the generic signature and said nothing
about a flag from one reference kind's subset given against another kind's
reference, while the code has screened all three branches since task **#162**;
the row now states the three domains and contracts the refusal — `usage`,
exit 1, before any write, the message naming the kind's whole foreign set.
**One row is ADDED and none is edited, deleted or reclassified.**
`TC-EPIC-178` joins the family whose reference-§5.1.2 row already spans both
doors this regression drives (`edit` of the epic's goal or a story's fields),
and it is widened past the two branches the existing regression drove to all
three reference domains. Its no-write half is not decoration: the screening
lands ahead of the write, so a row asserting only the exit code would go green
against a branch that refused *after* applying its own flags. The row is
class `contract`, not `regression`: §10's population is closed by
construction and #189 is not of it. It is **not** added to
`test/expected-fail.txt` — the test it pins is already green. §13's counts are
recomputed by the script, which also checks them.

Revision 62 records the fix for task **#181**, a rendering defect and not an
amendment: `prime`'s human digest — the surface a session reads FIRST — named
`load` alone on a diverged tracker, the direction that replaces the local
database and discards every unsynced local write, where §8.4 obliges a
divergence message to name both recoveries and the test that selects between
them; the digest now renders `internal/verb/pipeline.go`'s
`divergenceRecoveries` and `divergenceSelectingTest` themselves, the same
constants `divergenceCore`'s three write-verb refusals compose. **One row is
REWRITTEN and one is ADDED.** `TC-OBS-12`'s disclaimer narrows to the digest's
LAYOUT, so it no longer covers the divergence wording it left unpinned, and
`TC-OBS-143` pins that wording by reference to the constants rather than by a
second copy of the recipe. No row is deleted or reclassified, and `TC-OBS-143`
is **not** added to `test/expected-fail.txt` — the test it pins is green once
the fix lands. §13's counts are recomputed by the script, which also checks
them.

Revision 63 records the fix for task **#50**, a mechanization of an existing
gate and not an amendment: §16's rule half asserted its coverage against a
hand-typed list of rule names, so a rule the engine emits but the list omits
was never seeded and never checked — R17 shipped that way and the gate stayed
green. The list is now held to the engine's own source, the two packages that
construct `Violation` parsed for every composite and the rule id each names,
compared in both directions and on the count, with `integrity` excluded by an
allow-list that carries the gate's stated reason. The schema half's identical
mechanization landed as `TC-DB-73`/`TC-DB-74` with no amendment; this follows
that precedent, and the two rows mirror those two 1:1. **Two rows are ADDED
and none is edited, deleted or reclassified.** `TC-OBS-144` pins the
completeness comparison and `TC-OBS-145` the parser behind it, because a
parser that returned nothing would report perfect agreement with an empty
list. They join `TC-OBS` rather than `TC-DB` because their subject is the §7
rule engine behind `verify`, not the DDL. Neither is added to
`test/expected-fail.txt` — the tests they pin are green once the fix lands.
§13's counts are recomputed by the script, which also checks them.

Revision 64 records the amendment `the-loop-picks-the-story-prime-names`
(task **#87**, spec revision 3.116): `prime`'s per-epic tally gains `next`,
the one story `rules.StoryToOffer` returns for that epic as `{id, status}`,
absent if and only if that epic carries a `no-workable-story` notice; §11.3's
pick step consults `epics_active[]` before the task queue and names the two
lists spelled `ready` apart; and the tracked `STATE.md`'s story tally gains
`planned` as an implementation-only half, pinned by no spec text. **Nine
rows are ADDED and none is edited, deleted or reclassified** —
`TC-STORY-114`–`TC-STORY-122`, one per case as §1 requires. They join
`TC-STORY` because their subject is E-STORY's observation through `prime`,
where `TC-STORY-104`–`TC-STORY-108` already pin the tally's shape; those
rows stay true, a sixth key having been added to an object none of them
claims is closed. `TC-STORY-115` and `TC-STORY-116` are two rows and not
one on purpose: a single row asserting one direction of the invariant passes
against an implementation computing `next` from a second, divergent
predicate. `TC-STORY-120` takes its own scenario file under `test/e2e`
because the state it asserts — a story id past its §4 bound — is reachable
through `load` alone, and it carries the `cli` vehicle like every other
scenario driven through the real binary.
None is added to `test/expected-fail.txt`: all nine are green once the
amendment lands. §13's counts are recomputed by the script, which also
checks them.

Revision 65 records the fix for task **#216**, a mechanization of an
existing gate and not an amendment: §16's rule battery asserted each
rule's severity against a second hand-typed map of advisory ids, a copy of
the engine's own `advisoryRules` that nothing held to it. A severity
changed in the engine and not in the test surfaced as the test's map
disagreeing with what `verify` had just done, never as a claim to be
checked against §7. The test's map stays, as an independent statement of
what §7's Stage-1 table marks Advisory; what is mechanized is its
agreement with the engine's literal, read out of `internal/verify`'s own
source and compared in both directions and on the count. Task #50's
identical mechanization of the rule LIST landed as
`TC-OBS-144`/`TC-OBS-145` with no amendment; this follows that precedent
one level down, and the two rows mirror those two 1:1. **Two rows are
ADDED and none is edited, deleted or reclassified.** `TC-OBS-146` pins the
comparison and `TC-OBS-147` the extractor behind it. Neither is added to
`test/expected-fail.txt` — the tests they pin are green once the fix
lands. §13's counts are recomputed by the script, which also checks
them.

Revision 66 records the amendment `the-hook-copies-are-gated` (task
**#199**, spec revision 3.118): the generated `pre-commit` exists four
times — the template, its golden, this repository's installed hook and
§9's verbatim block — and exactly one of those pairs was held equal by
anything. §16's installed-copy step now guards **five** pairs instead of
three, the tracked `.selftracked/hooks/` pre-commit and post-commit
joining it as rows rather than as a code path, and the battery gains a
**spec-fence step** that extracts §9's block by a stated rule and `cmp`s
it against the template with no normalization. **Six rows are ADDED and
four are REWRITTEN; none is deleted or reclassified.** The added rows are
`TC-SCAF-47` and `TC-SCAF-48` in §5.7, in the "(hook rider)" shape
`TC-SCAF-17` already established there for a hook fact inside the
E-SCAFFOLD card, and `TC-OBS-148`–`TC-OBS-151` in §8.3, the family every
§16 battery entry uses — one row for the widened pair list and three for
the fence step, one per normative property. They join `TC-OBS` and
`TC-SCAF` rather than `TC-PAIR`: §5.8's `TC-PAIR` is the **derived pair**
(`dump.sql` and `STATE.md`) and its freshness states, a different sense
of the word. The rewritten rows are `TC-SCAF-10`, `TC-SCAF-46` and
`TC-OBS-54`, whose text stated the figure three, and §5.7's P3 partition
paragraph, whose class (i) enumerated the list; `TC-SCAF-15`,
`TC-SCAF-16` and `TC-SCAF-17` are worded over one pair-list document or
over `init`'s unconditional hook rewrite and stay true unedited. No row
is added to `test/expected-fail.txt` — the gates these rows pin are green
at the landing. §13's counts are recomputed by the script, which also
checks them.

Revision 67 records the amendment `an-html-comment-is-data-to-the-reader`
(task **#195**, spec revision 3.119): the md-table reader's hidden-record
pre-pass grows from two constructs to three, an HTML comment joining the
fenced and the indented code block under the same `format` token, the same
exit and the same message shape. **Eleven rows are ADDED and none is
edited, deleted or reclassified** — `TC-IMP-102`–`TC-IMP-112`, one per
case as §1 requires. They join `TC-IMP` beside `TC-IMP-72`–`TC-IMP-83`,
the code-block landing's own rows, whose text stays true: none of them
claims the construct set is closed, and the sweep the proposal ran found
no tracked fixture, corpus or template whose behaviour the rule changes,
so every row below needed a new run-time corpus rather than an adapted
one. `TC-IMP-102` and `TC-IMP-110` are the two shapes the ruling names,
each asserting **no row of any kind was written** rather than the exit
code alone; `TC-IMP-104` and `TC-IMP-105` are the state machine's own
termination behaviour, the second being the one place a plausible
implementation imports a record silently; `TC-IMP-106`–`TC-IMP-108` pin
the three-state precedence in both directions and at the four-space
boundary, so neither an early exit nor a stuck-open state is discovered
after the fact. `TC-IMP-109` is the over-detection regression and
`TC-IMP-111` the JSON reader, untouched by a rule that lives inside the
md-table one. `TC-IMP-112` is its own row and not a leg of another:
what it pins is that a line ending is invisible to every predicate in the
walk, and folding it into a row that also varies the comment shape would
leave a failure ambiguous between the two. The rows are `contract` and
not `regression`: §13 fixes that class to the audit tasks, one row per
task, and their ids drive `test/expected-fail.txt`'s inversion logic, so
a row for a defect fixed in the same landing must not enter it. None is
added to `test/expected-fail.txt` — all eleven are green once the
amendment lands. §13's counts are recomputed by the script, which also
checks them.

Revision 68 records the amendment
`the-dictionary-door-refuses-the-glyphs-the-projection-escapes` (task
**#212**, spec revision 3.120): the two dictionary doors, `paths set` and
`paths move`, now refuse either half of a `CLASS[@SCOPE]` token carrying `<`
or `&` — §11.1's escaped set exactly, the set §4 already refuses at the
`link` door. **One row is ADDED and none is edited, deleted or
reclassified** — `TC-PATH-61`, which holds the eight-leg two-door matrix and
its two controls in one assertion cell, `TC-ART-49`'s shape for the sibling
amendment at the artifact door. In particular `TC-PATH-56`–`TC-PATH-59`, the
reserved-class rows it sits beside, are untouched: the reservation and the
glyph refusal are two different questions about the same token, and the
reserved spelling is still named first because `reservedClass` runs ahead of
the glyph walk inside the one guard. The row is `contract` and not
`regression`: §13 fixes that class to the audit tasks, one row per task, and
their ids drive `test/expected-fail.txt`'s inversion logic. None is added to
`test/expected-fail.txt` — the row is green once the amendment lands. §13's
counts are recomputed by the script, which also checks them.

Revision 69 records the amendment
`the-verdict-and-the-state-are-read-from-one-instant` (task **#214**, spec
revision 3.121): §3.1's durable-artifact bullet already required a verb
composing a durable artifact or a verdict to read it inside one deferred
transaction, and its enumeration now names the two passes the code did not
yet meet — `prime`'s divergence serialization, on the branch where the
sidecar disagrees, and the standalone `state` verb's whole `STATE.md`
render. **Five rows are ADDED and none is edited, deleted or reclassified**:
`TC-REG-49` and `TC-REG-50` in §10 for the two seam-driven ordering rows,
`TC-REG-46`/`TC-REG-47`'s shape for the sibling amendment one verb over,
and `TC-OBS-152`/`TC-OBS-153` in §8.1 and `TC-OBS-154` in §8.4 for the two
close points and the matching-sidecar control, `TC-OBS-140`'s shape. The two
`regression` rows are the amendment's own, one per pass, on the derivation
§13 states for that class; the three `TC-OBS` rows are `contract` because
they pin a cost bound rather than an adjudicated defect. Neither negative
control is probabilistic: both drive the tear through a `schema.Queryer` that
lands one committed write at a chosen statement of the pass, so the pool's
torn bytes are produced deterministically. None is added to
`test/expected-fail.txt` — the rows are green once the amendment lands.
§13's counts are recomputed by the script, which also checks them.

Revision 70 records the amendment `import-gives-up-on-a-source-that-stops`
(task **#206**, spec revision 3.122): the corpus read was bounded in bytes
and in nothing else, so a source that was open and not delivering held the
verb inside `io.ReadAll` forever. The read is now bounded in **time** as
well, at 30 seconds of no delivery, and a source that stops is refused with
the new token `timeout`. **Three rows are ADDED and none is edited, deleted
or reclassified** — `TC-IMP-113` at the helper, `TC-IMP-114` at the FIFO an
operator meets, and `TC-IMP-115` at the `/dev/fd` source with no name. The
six neighbouring rows this amendment must not disturb stay green unedited:
`TC-IMP-84` (a writer-less FIFO still returns at once with the empty-corpus
refusal, the first read returning EOF and no idle timer ever firing),
`TC-IMP-85` (its writer waits 100 ms, three orders of magnitude inside the
shipped bound, and that test does not lower the var), `TC-IMP-86`,
`TC-IMP-87`, `TC-IMP-100` and `TC-IMP-101` — an edit to any of them would
have been a signal the change did more than it claims. `TC-IMP-113` carries
no build tag, because the bound is a goroutine and a timer rather than a
platform facility and is therefore not a unix-only property; `TC-IMP-114`
and `TC-IMP-115` join the `//go:build unix` FIFO file, reusing its `newFIFO`,
`importPath` and `requireRefusal`. The rows are `contract` and not
`regression`: §13 fixes that class to the audit tasks, one row per task, and
their ids drive `test/expected-fail.txt`'s inversion logic. None is added to
`test/expected-fail.txt` — all three are green once the amendment lands.
§13's counts are recomputed by the script, which also checks them.

Revision 71 records the amendment `init-names-what-it-preserved` (task
**#222**, spec revision 3.123): `init`'s never-overwrite rule for the
generated documents held silently, so on an adopting repository that
already carried `.claude/settings.json` the SessionStart hook was not
installed and nothing said so. A proceeding run now names every preserved
relative path. **Four rows are ADDED and none is edited, deleted or
reclassified** — `TC-SCAF-49` for the preserved-list line itself,
`TC-SCAF-50` for the `.claude/settings.json` case that adds the
consequence and the mergeable hook object, `TC-SCAF-51` for the `--json`
arm's `preserved` field, and `TC-SCAF-52` for the quiet run, whose output
must stay byte-identical to its pre-amendment shape. The four are
`contract` and not `regression`: §13 fixes that class to the audit tasks,
one row per task, and their ids drive `test/expected-fail.txt`'s inversion
logic. None is added to `test/expected-fail.txt` — all four are green once
the amendment lands. §13's counts are recomputed by the script, which also
checks them.

Revision 72 records the amendment `r5-reachable-not-merely-resolvable`
(task **#237**, spec revision 3.124): R5's whole normative text asked
cited commits to resolve via `git cat-file`, which consults the object
store and no ref, so a parentless commit pointed at by no ref passed as
evidence while §16's full-history CI checkout and any negotiated fetch
would report it red. R5 now requires resolution **and** reachability from
at least one ref or from `HEAD`, `refs/remotes` counting and reflog-only
survival not, with two distinct messages because the repairs differ.
**Four rows are ADDED and none is edited, deleted or reclassified** —
`TC-WLOG-49` for the orphan citation and its own message, `TC-WLOG-50` for
tag-only reachability (the case that separates "reachable from at least
one ref" from "ancestor of `HEAD`"), `TC-WLOG-51` for `refs/remotes`-only
reachability, and `TC-WLOG-52` for the separation of the two messages. The
four are `contract` and not `regression`: §13 fixes that class to the
audit tasks, one row per task, and their ids drive
`test/expected-fail.txt`'s inversion logic. None is added to
`test/expected-fail.txt` — all four are green once the amendment lands.
§13's counts are recomputed by the script, which also checks them. The
same amendment's application-time hardening — the batch pass's tokens
travel NUL-delimited, and a residue check catches a desynced reply —
adds two more rows in the same application: `TC-WLOG-53` for a NUL byte
inside a citation token (excluded and reported like the leading-dash
guard, leaving a co-cited good token to judge clean) and `TC-WLOG-54`
for a range cell whose two endpoints carry different verdicts (`HEAD`
reachable, an orphan not).

Revision 73 records the amendment `import-tasks-refuse-a-repeat-corpus`
(task **#239**, spec revision 3.126): every entity the importer writes
had a collision door — `epic-exists`, `story-exists`, `worklog-exists` —
except tasks, which carry no natural key and no uniqueness constraint, so
a byte-identical corpus imported twice inserted every task it declared a
second time at exit 0. The corpus is now fingerprinted with SHA-256 and
the digest recorded as one `import` events row under the entity
`corpus:<64 lowercase hex>`, in the import's own transaction; a
fingerprint already present refuses the batch
`{"code":"corpus-already-imported"}` at exit 1 before any row is written,
and §7's R8 gains the matching exemption, scoped by event type **and**
token. **Three rows are ADDED and none is edited, deleted or
reclassified** — `TC-IMP-116` for the refused repeat, `TC-IMP-117` for
the delta round that must still land, and `TC-IMP-120` for R8's
exemption and its red near misses. The ids are not contiguous by design:
`TC-IMP-118` and `TC-IMP-119` are **reserved** for the two sibling
amendments of the same batch (`worklog-mixed-increments-shape-is-refused`
and `corpus-json-refuses-duplicate-keys`), which land after this one. The
three are `contract` and not `regression`: §13 fixes that class to the
audit tasks, one row per task, and their ids drive
`test/expected-fail.txt`'s inversion logic. None is added to
`test/expected-fail.txt` — all three are green once the amendment lands.
§13's counts are recomputed by the script, which also checks them.

Revision 74 records the amendment `worklog-mixed-increments-shape-is-refused`
(task **#240**, spec revision 3.127): the importer splits a bundling worklog
row into one episode per increment and reads each episode's commits and gate
from that increment alone, so a row carrying `increments[]` **and** its own
top-level `commits` or `gate` had those cells read by nothing — not merged,
not warned about, not stored — and the loss was invisible afterwards, no
column holding the value. The mixed shape is now refused in the resolver
**before** the split, `{"code":"usage"}` at exit 1 with the whole import
aborted before any row is written, the message naming the epic, the story, the
row's 1-based position in the corpus's worklog section and both offending
field names. **One row is ADDED and none is edited, deleted or reclassified**
— `TC-IMP-118`, which takes the id revision 73 reserved for it; `TC-IMP-119`
stays reserved for the remaining sibling of the same batch
(`corpus-json-refuses-duplicate-keys`). The row is `contract` and not
`regression`: §13 fixes that class to the audit tasks, one row per task. It is
not added to `test/expected-fail.txt` — it is green once the amendment lands.
The green control is not a new row: `TC-IMP-31` already pins a bundling row
with no top-level cells splitting per increment. §13's counts are recomputed
by the script, which also checks them.

Revision 75 records the amendment `corpus-json-refuses-duplicate-keys` (task
**#241**, spec revision 3.128): the corpus decoder's unknown-field gate rejects
a key with **no** matching field and says nothing about a **known** field
written twice, which `encoding/json` resolves last-wins, so a corpus whose task
row carried `"title"` twice imported its second value at exit 0 — no error, no
warning, and nothing for `verify` to read afterwards, the first value having
reached no column. The JSON reader now walks the corpus once **before** it
decodes it, keeping a stack of the keys seen in each open object, and refuses
the first key repeated **within one object** — `{"code":"format"}` at exit 1,
before any row is read — naming the duplicated key bounded and the object it
sat in, rendered from that stack as a path such as `tasks[2]`. **One row is
ADDED and none is edited, deleted or reclassified** — `TC-IMP-119`, the id
revision 73 reserved for it and the last of the three-sibling batch, which
closes that reservation. The row is `contract` and not `regression`: §13 fixes
that class to the audit tasks, one row per task. It is not added to
`test/expected-fail.txt` — it is green once the amendment lands. The green
half rides in the same row rather than in a second one, because it is what
makes the rule correct rather than merely strict: one key name repeated across
sibling objects and across nesting levels is lawful and must stay lawful.
§13's counts are recomputed by the script, which also checks them.

Revision 76 records the amendment `import-events-cover-stories-and-paths`
(task **#238**, spec revision 3.129): the importer wrote one `import` events
row per task unconditionally and one aggregate row per epic that was terminal,
received worklog rows or received a terminal story, but **never** a row for a
story as its own entity or for a path-dictionary row — a rehearsal import left
89 events rows against 199 imported entities, while `docs/migration-guide.md`
claimed that every imported entity still got one. Every declared or
materialized story now gets its own row under its §4 entity `epic:SLUG/SID`,
and every imported path-dictionary row gets one under its own `dictToken`;
neither write is conditional, unlike the epic's aggregate row, which is
unchanged. §7's R8 gains a third exemption, narrower than the
corpus-fingerprint one it sits beside, that resolves an `import` event's
path-dictionary token against `path_dictionary(class, scope)` directly, since
that token carries no colon and is not a §4 reference at all. A worklog row
still gets none — the §4 grammar has no production for one. **Three rows are
ADDED and none is edited, deleted or reclassified** — `TC-IMP-121` and
`TC-IMP-122`, the two positive halves (a story's own row, declared and
materialized; a path row's own row, with `verify` and the `load` round trip
over the new R8 exemption), and `TC-IMP-123`, the negative one: a worklog row
still gets no row of its own and R8/R12 stay exactly as green or red as they
were. All three are `contract` and not `regression`: §13 fixes that class to
the audit tasks, one row per task. None is added to `test/expected-fail.txt` —
they are green once the amendment lands. §13's counts are recomputed by the
script, which also checks them.

Revision 77 records the amendment `corpus-tasks-carry-links-and-artifacts`
(task **#242**, spec revision 3.130): a rehearsal import left 17 R13
advisories ("OPEN tasks with no live `home` link") because the JSON corpus
format had no field on a task row for either a task-to-task relation or a
task-to-artifact link — `tasks.epic`, the one field that existed, is never
read by R13 at all. A JSON task row now carries `links[]` (`type` one of
`depends`/`relates`/`supersedes`, never `duplicates`, which `dup_of` owns
exclusively; `target` an absolute `#id` present **before this batch**, or a
same-batch positional `tasks[N]`) and `artifacts[]` (`role` one of §5.8's
closed vocabulary, `path` a §4 artifact reference resolved exactly as a live
`link` call resolves it, on-disk existence included). All four validation
stages — shape, vocabulary, target resolution, artifact existence — run
before any row is written, so one bad entry anywhere in `tasks[]` refuses
the whole corpus. md-table carries neither field, by the existing `criteria`
precedent. **Seven rows are ADDED and none is edited, deleted or
reclassified** — `TC-IMP-124`..`TC-IMP-130`, under a new behavior heading
`A task's links[] and artifacts[]` in §9.1's import family. `TC-TLINK-11` is
the one row this amendment REWORDS rather than adds: its "the JSON reader's
set is never enumerated" premise is exactly what this amendment ends for the
JSON reader, whose set is now enumerated as `links[]`/`artifacts[]` and
nothing else. All seven new rows are `contract` and not `regression`: §13
fixes that class to the audit tasks, one row per task. None is added to
`test/expected-fail.txt` — they are green once the amendment lands. §13's
counts are recomputed by the script, which also checks them.

Revision 84 records the fix for task **#267**, a mechanization defect and
not an amendment: revision 65's severity gate compared the engine's
`advisoryRules` literal with `TestRuleFixtureCoverage`'s own `advisory` map
over RULE IDS only, and the `--install` partition later made exactly one
rule's severity depend on who asked (R11: advisory in full `verify` and
`--fast`, red in `--install`, §7). The extractor parsed each entry's
partition list, validated it, and discarded it before the comparison, so R11
gaining `--install` or losing `--fast` in the engine alone left the gate
green. The extractor now returns the partitions, the test's map states them,
the comparison runs per partition, and the fixture run reads advisory-ness
at the partition its fixture runs under. **No row is added, deleted or
reclassified**: `TC-OBS-146` and `TC-OBS-147` are REWORDED to describe the
partition-aware shape, and §13's counts are unchanged, the script checking
them as always. No production code changes — `advisoryRules` was already
right; the gate protecting it was not.

Revision 86 records the amendment
`the-pre-write-divergence-check-reads-from-one-instant` (task **#217**):
§3.1's read-side rule already required a verb composing a durable artifact or
a verdict to read it inside one deferred transaction, and its enumeration now
names the last member the code did not yet meet — the write pipeline's own
pre-write divergence check, the regeneration behind the `diverged` refusal
that decides whether a write may run at all. **Two rows are ADDED and none is
edited, deleted or reclassified**: `TC-REG-53` in §10 for the seam-driven
ordering row, `TC-REG-49`'s shape one caller over, and `TC-OBS-164` in §8.4
for the matching-sidecar cost bound, `TC-OBS-153`'s shape. The `regression`
row is the amendment's own, on the derivation §13 states for that class; the
`TC-OBS` row is `contract` because it pins a cost bound rather than an
adjudicated defect. The ordering row's negative control is not duplicated: it
is the deterministic pool control `TC-REG-49` already ships, over the same
pass and the same fixture, and the row says so. Neither row is added to
`test/expected-fail.txt` — both are green once the amendment lands. §13's
counts are recomputed by the script, which also checks them.

Revision 89 records the amendment
`import-dates-only-from-a-reachable-commit` (task **#247**): §6.2's date
ladder took its step-1 date from the newest **resolvable** cited commit,
while R5 has judged the same citations by resolution **and** reachability
since `r5-reachable-not-merely-resolvable` (task **#237**), so an orphaned or
rewritten-away commit dated a worklog row at source `g` and `verify` reported
that citation red the moment it landed. **One row is ADDED and none is
edited, deleted or reclassified**: `TC-IMP-132` in §9.1, which pins the
ladder's step 1 on R5's own predicate across five clauses — the orphan dates
no row, it does not outrank a reachable commit, a range's unreachable end is
judged too, the token is stored verbatim under the reachable-from-no-ref
warning rather than the typo's, and a row with no other date source is
refused `legacy-required`. It is `contract` because it pins normative §6.2
text rather than an adjudicated defect, and it is not added to
`test/expected-fail.txt` — it is green once the amendment lands. §13's
counts are recomputed by the script, which also checks them.

Revision 90 is presentational and adds no case: task **#291** found the §13
narrative's "thirteen filed outside the two audits" count already stale —
`TC-REG-46` through `TC-REG-53` filed six more regression tasks since
revision 22 without the sentence tracking any of them, and a hand-kept count
beside a table that already states it goes stale at the rate the table
grows. The sentence now points at §10's `TC-REG` table instead of naming or
counting its members. No row is added, edited, deleted or reclassified, and
§13's totals table is unaffected.

Revision 91 applies amendment `help-is-a-page-and-a-refusal-points-at-it`
(spec 3.146, task #256). §6.1's TC-DISP-17 admits the optional bounded
`hint` in the refusal shape; TC-DISP-18, 19 and 27 name the sub's help page
instead of a usage line; TC-DISP-20 moves from `char` to `contract`, its
probe now answered by the spec — a help token is served before the arity
count, so `criteria met -h` with zero positionals prints the page at exit 0.
A new §6.4 adds the `TC-HELP` family: twelve `contract` rows adopted from
the help design's test list with the amendment's four departures. §13's
totals move to 1899 cases across 29 section prefixes.

Revision 92 applies amendment `the-tracker-database-is-created-owner-only`
(spec 3.145, task #329). §9 now states that `db.sqlite` lands at mode 0600
however it comes to exist, and §5.3 registers the obligation as two
`contract` rows: `TC-DB-77` pins the mode of the database `init` builds,
`TC-DB-78` the mode of the one `load` puts in place — the §8.6 migration
rebuild sharing that build and needing no row of its own. Both are
`E-DB / Creation` cases, the producers that reach `current` from `absent`
carrying their own cases by this card's preamble. No row is edited, deleted
or reclassified. §13's totals move to 1901 cases across 29 section prefixes.

Revision 93 carries the test obligations of the schema-version-3 batch B1
(task #344): amendments `tasks-carry-their-story`, `criteria-carry-their-commits`
and `stories-link-their-artifacts`, with the rows `link-and-show-take-a-story-reference`
amends because B1's code already removes the story's `consumes`/`produces`.
Eleven `contract` rows are added: `TC-TASK-206`..`TC-TASK-209` (`create`/`edit
--story`, `--detach` clearing the story with the epic, and the refusal of `--epic`
alone on a task carrying a story, amendment `moving-the-epic-never-carries-the-story`), `TC-OBS-165` (`show`'s
conditional `story` token and key), `TC-CRIT-90`..`TC-CRIT-93` (`criteria met
--commits`'s shape gate and event, `criteria edit`'s reset, `criteria check`
leaving the column), `TC-EPIC-179` (`epic show`'s conditional commits line) and
`TC-MIG-16` (`T_2`'s three reshapes). Amended in place: `TC-EPIC-178`
(`--story` and the two retired flags join the story's foreign set, `--story`
the epic's), §3.3's flag partition, `TC-STORY-11`, `TC-STORY-113` (its
`U+007F` leg moves into `dod`), `TC-OBS-115`, `TC-OBS-116`, `TC-OBS-119`,
`TC-REG-08`, `TC-REG-30`, and §9.3's preamble with `TC-MIG-12` and `TC-MIG-14`,
which now run per corpus version against the frozen `expected-v3.sql`.
`TC-STORY-97` and `TC-STORY-98` become one row, `TC-STORY-97`, asserting both
flags refused; `TC-STORY-98` is deleted. The `story_artifacts` rows of
`link`/`unlink`/`show` wait for that door's code. §13's totals move to 1911
cases across 29 section prefixes.

Revision 94 adds two `contract` rows for a defect schema version 3 brought
to the dump (task #344): `tasks.story` references `stories`, but the
serializer still emitted `tasks` first, so once a task carried its story
every task row carrying one was checked against a stories row not yet
loaded and the tracked dump stopped rebuilding. The serializer now emits
`stories` ahead of `tasks`. `TC-OBS-166` pins the parents-before-children
order against every foreign key the DDL declares; `TC-LOAD-39` pins that a
task carrying its story loads and that a dangling story reference is still
refused at its own insert. No row is edited, deleted or reclassified.
§13's totals move to 1913 cases across 29 section prefixes.

Revision 95 carries the test obligation of batch B2 of task #344, amendment
`link-carries-a-note`: one `contract` row, `TC-ART-50`, covering the
flag's legs — the link-row note, the artifact-row note written only by the
creating call, the unchanged event detail, `show`'s ` — NOTE` suffix in
text and `--json` and its absence for an empty note, and the two text
refusals. No row is edited, deleted or reclassified. §13's totals move to
1914 cases across 29 section prefixes.

Revision 96 carries the test obligations of batch B3 of task #344,
amendment `show-prints-the-gate-and-the-block`: four `contract` rows,
`TC-OBS-167`..`TC-OBS-170` — `show`'s episode gate and review suffixes with
and without a review, a story's `blocked` line and its absence, and `epic
show`'s composed lines agreeing with `show`. One e2e fixture carries all
four, named for the lead id. No row is edited, deleted or reclassified.
§13's totals move to 1918 cases across 29 section prefixes.

Revision 97 carries the test obligations of batch B4 of task #344,
amendments `link-and-show-take-a-story-reference` and
`a-story-link-is-read-where-its-siblings-are`: seven `contract` rows,
`TC-ART-51`..`TC-ART-57` — `link` and `unlink` on a story reference, the
story's artifacts in `show` and under the story in `epic show`, the reverse
lookup naming the story, the live-home guard and `stale` reading the story's
links, and the text-mode escape of every `show` artifact line. Four rows
are amended in place: `TC-OBS-115` gains the artifacts section beside
`dod`, `TC-STORY-113` the story's artifact line among its escaped spans,
and `TC-OBS-37` and `TC-ART-45` re-record `stale`'s selection with the
story arm the amendment states. No row is deleted or reclassified. §13's totals move to 1925 cases across
29 section prefixes.

Revision 98 carries the test obligations of batch B5 of task #344,
amendment `r13-watches-the-standalone-task`: four `contract` rows —
`TC-TASK-210`, R13 silent on an epic-scoped OPEN task and reporting it once
detached; `TC-TASK-211` and `TC-TASK-212`, `create --home` seating the
`home` link in create's own write and a refusing reference landing nothing;
`TC-ALINK-24`, the pair `create --home` seated met by a later `link`. One
e2e fixture carries all four, named for the lead id, beside unit tests.
Eight rows are amended in place, each gaining the qualifier that its OPEN
task carries no epic and nothing else: `TC-TASK-199`, `TC-TASK-200`,
`TC-ART-12`, `TC-ALINK-19`, `TC-ALINK-20`, `TC-DIM-26`, `TC-DIM-36` and
`TC-DIM-37`. No row is deleted or reclassified. §13's totals move to 1929
cases across 29 section prefixes.

Revision 99 carries the test obligations of batch B6 of task #344,
amendment `the-contract-says-when-a-link-is-made`: two `contract` rows —
`TC-HELP-13`, the `rel add` and `set-status` help pages stating when a
`depends` edge and a `DUPLICATE` are recorded, as page prose under an
unchanged signature; `TC-SCAF-64`, the generated skill file pointing at
the contract's two lines that carry the rule. No row is edited, deleted or
reclassified. §13's totals move to 1931 cases across 29 section prefixes.

Revision 100 carries the test obligations of task #345, amendment
`the-schema-section-is-gated`: four `contract` rows, `TC-OBS-171`..
`TC-OBS-174` — the schema-fence step's section-scoped extraction, its
line comparison with comments removed, its literal-tracking comment pass,
and its fail-closed refusals with the not-compared note — all driven by
the step's own red fixture, `scripts/check-schema-fence-fixture.sh`, which
`make gates` runs before the step. One row is amended in place:
`TC-META-42` says which wording it pins against, that wording having left
§5 with this amendment. No row is deleted or reclassified. §13's totals
move to 1935 cases across 29 section prefixes.

Revision 101 carries two corrections found by the validation of the risks
named after task #345 (`docs/research/2026-10-01-three-risks-after-345-validated.md`).
One `contract` row is added: `TC-SCAF-65`, the generated `PROMPT.md`'s
catalog held to the registry at the level of subverbs and flags, where
the existing check compared verb names alone. One row is amended in
place: `TC-WLOG-29` counts four NULL-storing columns, as amendment
`four-columns-store-null` now states. No row is deleted or reclassified.
§13's totals move to 1936 cases across 29 section prefixes.

Revision 102 re-points E-SCAFFOLD at the plugin and the adoption stages
(task **#384**, after the amendments `the-tracker-arrives-as-a-plugin` and
`init-narrows-to-the-instance`, spec revisions 3.166 and 3.169): `init`
writes inside `.selftracked/` and nothing else, the contract, the skills,
the rule and the settings fragment ship in the plugin and are held by the
scaffold package's content tests over the plugin's files, the class READMEs
and the ADR template are offered by the layout stage, the drift step guards
the two hook pairs and names the instance's ignore file, the settings fence
compares the plugin's `hooks.json`, and the never-overwrite rule and the
preserved-names line belong to the adoption stages. §5.7's preamble and
**forty-four `TC-SCAF` rows are amended in place** — the member classes, the
pair count, the text the rows pin and the file that carries the SessionStart
command — no row is added, deleted or reclassified, and `TC-HOOKS` and
`TC-INST` name nothing the scaffold retired. The four rows that now pin a
stage's conduct (`TC-SCAF-06`, `-11`, `-49`, `-50`) keep the `cli` vehicle:
the stage-9 summary is session output with no fixture in this repository,
and its exercise is still owed: the owner's interactive row of task
**#257**'s live verifications (the adoption skill run twice on a copy),
which is open. §13's totals are unchanged.

Revision 103 follows the reference's Revision 50 (task **#427**), which
shrank the E-SCAFFOLD card to the two things `init` still writes of it —
the seeded roots with their keepers and the instance's ignore file — and
states that the plugin's files and the adoption stages' files are not
modelled by the reference. §5.7's preamble is rewritten to say which of
its member classes are members of the card and which are not, and what the
rows over the others rest on. No row is added, deleted or reclassified;
**two are amended in place**: `TC-SCAF-02` no longer says the absent member
is created "exactly as without the flag" (plain `init` refuses on an
existing tracker), and `TC-SCAF-20` names the instance's own generated
files among what `init --force` regenerates, as §9 does. The card keeps
its three state rows, its five event columns and its invariant letters,
and each drift-step cell states the step's conduct for a pair-list member
beside its conduct for the card's file, so every state-by-event and
invariant target still names a cell that says what the row expects; a
target that names a
field of the pre-plugin card (`field 2`, `field 3`), an adoption stage or
the plugin-free SessionStart hook names text the reference no longer
carries and is grounded by the row's `cites` column alone. §13's totals
are unchanged.

Revision 104 follows the closing critic round of story S4 (round **#461**,
epic `plugin-implementation`). No row is added, deleted or reclassified;
**four are amended in place**: `TC-SCAF-01` no longer names a root
`STATE.md` among what lies outside the instance, `TC-EPIC-73` and
`TC-REG-25` say a runnable criterion that arrived by import, or carries the
bare prefix, is refused `unapproved` until this machine approves its text
(amendment `runnable-criteria-run-only-when-approved-here`), and
`TC-SIDE-02` names a database ahead of its dump as two states no marker
tells apart (§8.4). §13's totals are unchanged.

Revision 105 follows the same round (**#461**, its residue rows V-D-2,
G-19, V-F-1 and V-C-1). No row is added, deleted or reclassified; **three
are amended in place**: `TC-REG-25` no longer says the import-planted bare
prefix is refused `unapproved` until this machine approves its text —
`criteria approve` refuses that shape `usage` and `criteria edit` is its
repair, so revision 104's sentence holds for `TC-EPIC-73` and not for this
row — and `TC-SCAF-60` and `TC-SCAF-62` say that the plugin-free
SessionStart member prints a failed `load`'s refusal after `strk: `, ahead
of the unavailable line. §13's totals are unchanged.

Revision 106 follows the amendment
`free-text-flags-are-journalled-as-length-and-digest` (spec rev 3.198,
task **#422**), which makes `init` print one line naming the journal. No
row is added, deleted or reclassified; `TC-SCAF-52` is amended in place to
name the quiet run's lines, the journal line among them. §13's totals are
unchanged.

Revision 107 follows the amendment `r5-honours-a-correction-row` (spec
rev 3.199, task **#415**), under which R5 reads an original worklog row
and its correction rows as one family, through the family's latest
non-empty commits cell. Five `contract` rows are added, `TC-WLOG-55`
through `TC-WLOG-59`; §13's totals are recounted.

Revision 108 follows the amendment `init-states-the-single-writer-thesis`
(spec rev 3.200, task **#416**), which makes `init` print one more line,
stating the single-writer thesis. No row is added, deleted or
reclassified; `TC-SCAF-52` is amended in place to name it. §13's totals
are unchanged.

Revision 109 follows the amendment
`divergence-recovery-says-what-it-reverts` (spec rev 3.201, task
**#414**): `load --force` announces the local rows the tracked dump
lacks instead of totals, and the database-side recovery says what it
reverts. `TC-REG-48` is amended in place for the new announcement,
`TC-HOOKS-57` and `TC-PAIR-30` for the recovery's new wording, and one `contract` row is added, `TC-LOAD-40`, for a
database ahead of its dump; §13's totals are recounted.

Revision 110 follows the amendment `a-divergence-names-the-safe-load`
(spec rev 3.202, task **#414**): a divergence whose database is all in
a commit names `load --force` as the recovery. Three `contract` rows
are added, `TC-HOOKS-60`, `TC-PAIR-57` and `TC-PAIR-58`; §13's totals
are recounted.

Revision 111 records task **#454**, the repair matrix: one `regression`
row, `TC-REG-54`, walks every damaged-instance state to a green `verify`
through the repairs the refusals name. No amendment: the refusal texts
it completed are not fixed by the specification. §13's totals are
recounted.

Revision 112 follows the amendment
`dump-diff-counts-follow-the-header-digest` (spec rev 3.203, task
**#426**): each diff count of §8.2 gains the header line. No row is
added, deleted or reclassified; `TC-EVENT-48`, `TC-OBS-62`, `TC-OBS-63`
and `TC-OBS-64` are amended in place. §13's totals are unchanged.

Revision 113 records three tasks of story S6 that change no
specification text: R18's section recogniser reads past a byte-order
mark and its finding names an accepted heading form (**#458**), the
adoption skill's bookkeeping commit is tied to the roots `init` seeds
(**#459**), and R18's instruction-host homes to the skill's stage 6
(**#319**). Three `contract` rows are added, `TC-OBS-175`, `TC-OBS-176`
and `TC-SCAF-66`; §13's totals are recounted.

Revision 114 follows the amendment `a-schema-bump-is-an-explicit-act`
(spec rev 3.209, task **#413**): only `migrate` migrates, every other
verb refuses an older schema `needs-migration`, and `prime`'s `migrated`
field is withdrawn. `TC-DB-15`, `TC-DB-20` to `TC-DB-22`, `TC-DB-27`,
`TC-DB-29`, `TC-DB-30`, `TC-DB-47`, `TC-DB-50`, `TC-DB-52`, `TC-SIDE-02`, `TC-SW-09`, `TC-META-54`, `TC-OBS-01`,
`TC-OBS-04`, `TC-OBS-69`, `TC-OBS-86`, `TC-SW-06` and the sixteen
`TC-MIG-01` to `TC-MIG-16`, whose target no longer says automatic, are
amended in place; seven `contract` rows are added, `TC-DB-79` to `TC-DB-82`,
`TC-HOOKS-61`, `TC-OBS-177` and `TC-SCAF-67`; §13's totals are recounted.

Revision 115 follows the amendment `the-hook-names-the-skip-honestly`
(spec rev 3.211, task **#469**): the pre-commit's two "did not complete"
lines say "not a verify RED" and name `STRK_SKIP=1` as skipping the whole
gate. `TC-HOOKS-33` and §5's rc-triage class are amended in place; no row
is added; §13's totals are unchanged.

Revision 116 follows the amendment
`design-targets-name-sections-that-exist` (task **#401**): a target
citing `this reference §N` must name a numbered heading the reference
carries, which `scripts/check-test-design.py` now checks. The eight
settings-fence and schema-fence rows, `TC-OBS-160` to `TC-OBS-163` and
`TC-OBS-171` to `TC-OBS-174`, cited a §16 the reference never had and now
cite its §9, which gains the settings-fence row. The `TC-SCAF` rows that
named what the reference's E-SCAFFOLD card no longer models since its
revision 50 — `TC-SCAF-06`, `TC-SCAF-11`, `TC-SCAF-24`, `TC-SCAF-28`, `TC-SCAF-29` to
`TC-SCAF-43`,
`TC-SCAF-49` to `TC-SCAF-67` — and `TC-OBS-164`, whose cited §9 holds no
row for the pre-write read transaction, now target specification
coordinates. No row is added; §13's totals are unchanged.

Revision 117 follows the amendment `r18-sits-outside-the-fast-set`
(spec rev 3.213, task **#392**): `TC-OBS-50`'s list of the rules `--fast`
skips gains R18. No row is added; §13's totals are unchanged.

Revision 118 follows the amendment `ready-names-an-epic-that-is-not-active`
(spec rev 3.214, task **#389**): two `contract` rows are added,
`TC-OBS-178` and `TC-OBS-179`; §13's totals are recounted.

Revision 119 follows the amendment `a-parent-depends-on-its-sub-tasks`
(spec rev 3.216, task **#312**): `TC-HELP-13` also pins the `rel add`
page's "blocked by" reading and the `park` page's depends-edge sentence.
No row is added; §13's totals are unchanged.

Revision 120 follows the amendment `create-records-its-relations`
(spec rev 3.217, task **#499**): two `contract` rows are added,
`TC-TASK-213` and `TC-TASK-214`; §13's totals are recounted.

Revision 121 follows the amendment `show-prints-the-relations` (spec rev
3.218, task **#500**): one `contract` row is added, `TC-TASK-215`; §13's
totals are recounted.

Revision 122 follows the amendment `schema-version-4` (spec rev 3.219,
tasks **#494**, **#396**): three `contract` rows are added, `TC-META-64`
and `TC-META-65` (the branch guard and its key's domain) and `TC-MIG-17`
(`T_3`); `TC-MIG-12` and `TC-MIG-14` now walk a v3 corpus too, their rows
unchanged; `TC-LOAD-35`'s seed family names the v4 key set and
`tracker_branch`'s values; §13's totals are recounted.

Revision 123 follows the amendment `list-filters-by-story` (spec rev
3.220, task **#503**): one `contract` row is added, `TC-TASK-216`; §13's
totals are recounted.

Revision 124 follows the amendment `the-hook-promises-only-what-holds`
(spec rev 3.223, task **#510**): the pre-commit's older-schema, safe-load
and divergence refusals state their conditions, and a `load` of an older
dump leaves the skip marker pending. `TC-HOOKS-57`, `TC-HOOKS-60`,
`TC-HOOKS-61` and `TC-SKIP-09` are amended in place; §13's totals are
unchanged.

Revision 125 follows the amendment `the-tool-meets-the-agents-guesses`
(spec rev 3.224, tasks **#519** and **#521**): the story verbs take
`epic:SLUG/SID` as one positional, `story show` prints a story, and the
status refusals of `list` and `set-status` name the way. Four `contract`
rows are added, `TC-STORY-123`, `TC-STORY-124`, `TC-TASK-217` and
`TC-TASK-218`; §13's totals are recounted.


## 1. How to read this document

**Case identity.** Every case has an id `TC-<SECTION>-<n>`, unique within
its section table; the section prefixes are fixed in the section headings
below. A case is one row of one table. Ranges never appear: one row, one
case.

**Row format.** Every case table carries the same six columns:

| Column | Content |
|---|---|
| `id` | `TC-<SECTION>-<n>` |
| `target` | The cell, rule or claim under test, in the reference's own address scheme (`E-TASK / DONE × reopen`, `this reference §2.1 / leftover tokens`, `PAIR / <row> × <event>`) — or a task id for regression cases |
| `class` | One of the four case classes below |
| `vehicle` | The implementation shape the case is designed for: `unit` (table-driven against real SQLite), `cli` (testscript end-to-end, exit codes and messages), `prop` (rapid state-machine / property), `fuzz` (a seed family for the §16-mandated fuzzing) — per the format authority's recommendations 1, 6 and 8 |
| `case` | Setup → action → expected outcome, terse |
| `cites` | The provenance the expectation rests on: the reference's cell address is the target column's job, so this column carries what grounds the *expected value*. The admitted grounds are exactly the set the S4 gate's `CITES_OK` accepts, enumerated here so that prose and gate cannot diverge: `spec:§N` as the reference's cell states it; an `SS-n`/`T-n` id; an `audit:` mark; `#N` for a task, or `pending #N` for the amendment task a `pending` case rides; `adr:0001` for a claim the accepted decision record grounds; `the reference §N` for a claim grounded in the oracle's own conventions rather than in a spec clause; the two authority forms, `format authority §N` and `coverage-technique authority`; and, for a claim resting on a stated `convention` or on the `scope of this document`, those two forms. A `contract` case additionally needs its `spec:§N` anchor per its class definition below, whichever other grounds it carries |

**The four case classes.**

- `contract` — the expectation is a spec-anchored claim the reference
  carries with a `spec:§N` mark and the shipped binary is expected to meet
  today. A failure is a defect in the code or the spec. Refused
  transitions and refusal shapes are `contract` cases like any other —
  a refused cell is a cell (the reference §2).
- `pending` — the expectation is a ratified amendment's contract the code
  does not yet keep; the reference states both truths and names the routed
  task. The case asserts the **amended** contract and is expected to fail
  until its task lands; its `cites` cell names the task (`pending #N`).
  Where today's behaviour is itself load-bearing (a recovery path, a
  security posture), a paired `contract` case pins it explicitly; otherwise
  the pending case stands alone and today's behaviour is not asserted.
- `char` — characterization: the case pins **observed behaviour** where
  the reference records a silence (`SS-n`), a tension (`T-n`), or an
  `audit:` observation, so that phase 4 detects *drift*, not correctness.
  A `char` case never asserts that the pinned behaviour is right, and a
  failure is a question for the register entry it cites, not a defect
  verdict.
- `regression` — the case is constructed from an adjudicated defect task
  (#93–#98, #101–#123): it asserts the **fixed** contract the adjudication
  established and is expected to fail until the fix lands. Every one of
  the **29** defect tasks in that range — the 28 adjudicated defects the
  audits count plus the #98 bundle, which the audit's "5 + 23" arithmetic
  lists but does not count — has exactly one such case in §10: by
  construction, none omitted.

**The both-truths device, inherited.** The reference (Revision 2) states,
for every cell whose ratified contract rides an unlanded code task, both
what the binary does today and what the amendment obliges. This document
inherits that split as the `contract`/`pending` class pair: no single case
ever asserts both truths, and no `pending` case is counted as coverage of
today's behaviour. The paired today-truth case takes the class its own
anchor gives it: `contract` where the reference states today's behaviour
with a `spec:§N` mark, `char` where the only anchor is an `audit:`
observation — an audit-observed today-truth is a drift pin, not a
contract.

**Citation contract.** Every case cites its oracle row (the `target`
column, in the reference's §14 address scheme) or its audit finding / task
id (regression cases). A row missing both is a defect in this document.
The traceability counts in §13 are computed by script over these columns,
never by hand.

**What "expected" means for exit codes and messages.** Exit codes are
asserted literally (`0`/`1`/`2` per the reference §2's contract). Message
text is asserted only where the reference marks it normative; §6.3-example
strings are asserted as *topic, not wording* (the reference §2, "§6.3 is
illustrative"). A case that needs a message merely to disambiguate which
refusal fired says so in its `case` cell.

## 2. Coverage model and pruning rules

The coverage model is stated as numbered pruning rules P1–P9. Every case
table below is derived under them, and every deliberate omission in §12
names the rule that prunes it. The rules are the phase-3 halves of the
coverage-technique authority's recommendations 4–5, plus the domain rules
the reference's own structure dictates.

- **P1 — transition-cell coverage, 0-switch floor, no sampling.** Every
  cell of every transition table in the reference — specified transitions,
  refused cells, `self` cells, `n/a` cells — gets exactly one case, unless
  a later rule prunes it by name. Matrix cells are **not** sampled down to
  representatives: the transition matrices are data (per-pair trigger
  clauses), a wrong entry is exactly the defect class under test, and a
  table-driven case per cell is one line each (format authority §3). Entry
  edges are covered from the Creation fields, per the reference §2's
  derivation rule; the declared beneath-table lists and the reference §10
  are in scope by the same rule. The admitted sources are wider than those
  three devices, and are named here so that no cell is pruned for sitting
  outside them: besides **Creation**, this document derives cases from the
  cards' other stated fields — **Invariants**, **Attributes &
  constraints**, **Deletion**, **Lifetime**, **Observation** — and from
  normative prose printed directly beneath a transition table where a
  covered cell rests on it (the E-TASK `parked`/`updated_at` notes beneath
  the reference §5.5.2; the E-INSTANCE resolution walk's bounds beneath the
  reference §7.1.1). What is admitted here is admitted everywhere: prose
  that states what a covered cell promises is part of that cell's
  expectation, not free prose around it.
- **P2 — 1-switch escalation, reserved and named.** Consecutive-pair
  sequences are enumerated only for the machines where a guard reads
  history or a prior event arms a later one — the reserve the
  coverage-technique authority's recommendation 4 grants. The escalated
  set is fixed in §11: the E-SIDECAR divergence machine, the E-DB version
  gate and its migration race, the E-SKIP marker's write-then-convert
  pair, the WIP slot across `story start`/restart, the terminal-epic
  post-close write set, `reopen`'s auto-unpark chain, and re-`import` into
  a carrying instance. Everything else stays at the 0-switch floor;
  order-sensitive bugs deeper than one pair are accepted as uncovered
  (§12).
- **P3 — equivalence classes over value domains.** Every value domain the
  reference declares (status vocabularies, key families, role vocabulary,
  the `commits` three-form domain, flag payloads, reference forms) is
  partitioned into equivalence classes; one representative case per class.
  A partition and its classes are named in the section that uses them.
- **P4 — boundary values at every declared boundary.** Where a domain has
  a stated edge, the cases sit on both sides of it: the C0+DEL write gate
  (`0x1F` refused, `0x20` stored, `0x7E` stored, `0x7F` refused, `0x80`
  and U+2028 stored — spec:§8.1's deliberate set), `prime_cap` at the cap
  and cap+1, `idle_days` at 0 and 1, canonical-decimal spellings per the
  #131 domain, the empty string as the absent-flag sentinel, and the
  `--limit`/cap edges each listing surface states.
- **P5 — pairwise across orthogonal dimensions.** The reference §8's
  dimensions are crossed with entity states by pairwise (2-wise) sampling,
  not Cartesian product; escalation to 3-wise only where the reference
  states a three-way coupling (named in §7: `parked` × status × terminal
  epic; `archived` × `role='home'` × `link archive`; `--legacy` × terminal
  insertion × events marking). NIST's interaction rule grounds the
  sampling (coverage-technique authority, recommendation 5); a 4-way-only
  defect is accepted as uncovered (§12).
- **P6 — shared rules proven once, sampled per verb.** The dispatcher
  shape rules (the reference §2.1) and the two every-entity invariants
  (the reference §2.2) are proven as rules — each against a small set of
  deliberately different verbs — plus a pairwise sample of (rule × verb)
  pairs, never the full verb × rule Cartesian. Which verbs represent
  which shape is fixed in §6.
- **P7 — live spec-silent entries get characterization only where a
  covered cell carries them.** A live `SS-n` cited by a transition-table
  cell, a Creation field or a producer row this document covers gets one
  `char` case **per carrying cell** — P1's one-case-per-cell floor
  outranks any one-per-id reading, and a register id cited by several
  covered cells yields one row at each, the multiplicity declared in the
  section's preamble. A live `SS-n` that surfaces in no covered cell —
  register-only silences — is excluded and listed in §12 with its id. No
  `SS-n` gets a `contract` case: a silence has no contract to assert (the
  reference §14).
- **P8 — live tensions are pinned, never resolved.** A live `T-n` gets at
  most one `char` case **per carrying cell**, pinning the behaviour the
  binary exhibits at that point of tension, cited to the `T-n`; no case
  asserts either reading as correct, and no two rows pin the same cell.
  Tensions unreachable without raw-SQL tampering are excluded and listed
  in §12.
- **P9 — out of scope by the reference's own scope table.** Everything
  the reference §11 excludes stays excluded here: deferred verbs and
  machinery, `epic reopen` (never), multi-writer, the prose/authoring
  layer, harness configuration beyond the three-branch fallback, hostile
  filesystem containment (adr:0001), and any claim about implementation
  internals the oracle does not model. Fuzzing is designed as seed
  families only (`fuzz` vehicle rows name the domain and the boundary
  they seed); the fuzzing campaign itself is §16's mandate and phase 4's
  work. Performance, concurrency beyond the stated migration races, and
  platform-specific filesystem semantics are uncovered and say so in §12.

**Vehicle mapping, stated once.** Matrix and trigger cells → `unit`
(table-driven, real SQLite, never a mock — format authority recommendations
1–2); verb-surface refusals, exit codes, JSON shapes, hook behaviour →
`cli` (testscript; binary coverage via `GOCOVERDIR` per recommendation 8);
the §11 sequence suite and the verb-sequence invariants → `prop`
(`pgregory.net/rapid` state machine, recommendation 6); parser boundaries →
`fuzz` seed families (spec:§16). A case's vehicle is a design assignment,
not an implementation promise; phase 4 may re-vehicle a case with its
reasons on record.


## 3. The work-tracking entities

The five cards of the reference §5 hold the tracker's own subject matter, and
the two below are the ones the rest of that section leans on: the epic owns the
terminal guard every other write class is measured against, and the criterion
owns the close gate's only executable condition. Both carry a transition table
whose cells this section covers one-for-one under P1, plus the declared
beneath-table lists the reference §2 admits into derivation.

### 3.1 TC-EPIC — E-EPIC (the reference §5.1)

State space BACKLOG / ACTIVE / PAUSED / CLOSED / DISSOLVED, with CLOSED and
DISSOLVED terminal and no `epic reopen` (spec:§17, out of scope by P9). The
reference §5.1.1's event columns are the four lifecycle verbs — `epic
activate`, `epic pause --why`, `epic close`, `epic dissolve --why` — with the
entry edges in the Creation field. The reference §5.1.2 is **transposed**:
write classes are rows, epic states are columns, and CLOSED is split by
provenance (by verb / by import), so its cells are cited `this reference
§5.1.2 / <row> × <col>`. Equivalence classes declared for this subsection
(P3): homed-task statuses partition into `{OPEN, IN-REVIEW, NEEDS-TRIAGE}`
(blocking, representative OPEN) and `{DONE, WONT-DO, DUPLICATE, LABEL}`
(non-blocking, representative DONE); story statuses partition into
`{PLANNED, READY, BLOCKED}` (cascade-eligible), `{IN-PROGRESS}` (dissolve
blocker) and `{DONE, DISSOLVED}` (terminal); the `commits` domain is
E-WORKLOG's and only its `legacy:` boundary — named by close condition (5) —
is exercised here. Boundaries (P4): `prime_cap` at cap and cap+1, `idle_days`
at 1 with an append inside and outside the window, `status_note` empty versus
non-empty, and the one-story / two-story edge of close condition (6).

**Creation, deletion and card-level invariants.**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-EPIC-01 | `E-EPIC / Creation (i)` | contract | cli | no epic with this slug → `epic create SLUG --goal G` → exit 0, row at BACKLOG (schema default), `epic` events row | spec:§5.3, §6.2 |
| TC-EPIC-02 | `E-EPIC / attributes: goal non-empty` | contract | unit | fresh DB → INSERT an epic with `goal = ''` → CHECK aborts, exit 1, no row | spec:§5.3 |
| TC-EPIC-03 | `E-EPIC / Creation (i), existing slug` | contract | cli | epic `e` exists → `epic create e --goal G2` → exit 1, `goal` unchanged, no second row | spec:§5.3, §6.2 |
| TC-EPIC-04 | `E-EPIC / Creation (i), existing slug` | char | cli | epic `e` exists → `epic create e --goal G2` → pin which layer refuses (verb pre-check vs PRIMARY KEY) and the JSON `error.code` emitted | SS-57, SS-1 |
| TC-EPIC-05 | `E-EPIC / Creation (ii)` | contract | cli | corpus declaring an epic at CLOSED → `import` → row inserted at CLOSED, transition matrix not consulted (INSERT path), events rows written so R12 stays green | spec:§10, §5 |
| TC-EPIC-06 | `E-EPIC / Creation (iii)` | contract | cli | dump carrying `epics` rows → `load` on a clone, and a `user_version < N` DB → migration rebuild → rows re-seated without walking an entry edge; producer detail deferred to the reference §10 | spec:§8.5, §8.6 |
| TC-EPIC-07 | `E-EPIC / Deletion` | contract | unit | epic row present → `DELETE FROM epics` on an open handle → BEFORE DELETE trigger aborts, row survives | spec:§5, §1 |
| TC-EPIC-08 | `E-EPIC / invariant 4(b)` | contract | unit | ACTIVE epic, no `meta.active_verb` row → `UPDATE epics SET status='CLOSED', close_sweep='…'` → `epics_close_gate` aborts with `CLOSED/close_sweep are written only by epic close` | spec:§5, §1.1 |
| TC-EPIC-09 | `E-EPIC / invariant 4(a)` | contract | unit | ACTIVE epic → `UPDATE epics SET status='PAUSED'` leaving `status_note` empty → CHECK aborts (binds any process, not only the driver) | spec:§5.3 |
| TC-EPIC-10 | `E-EPIC / attributes: close_sweep cross-field CHECK` | contract | unit | ACTIVE epic → `UPDATE` setting `close_sweep` non-empty while status stays ACTIVE → CHECK aborts | spec:§5.3 |
| TC-EPIC-11 | `E-EPIC / attributes: close_sweep cross-field CHECK` | contract | unit | fresh DB → INSERT an epic at CLOSED with `close_sweep = ''` → CHECK aborts | spec:§5.3 |
| TC-EPIC-12 | `E-EPIC / invariant 4(d)` | contract | cli | ACTIVE epic holding exactly one story → `epic pause --why`, `epic activate`, `story add` → all exit 0: a zero/one-story epic is legal state, the ≥2 rule binding only at close | spec:§2, §6.4 |

**The reference §5.1.1 — state transitions.** One case per cell; the two
`self` cells are `char` because what the verb does with a permitted self-edge
is `SS-2`.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-EPIC-13 | `E-EPIC / BACKLOG × epic activate` | contract | cli | BACKLOG epic → `epic activate` → exit 0, status ACTIVE | spec:§5.3, §6.2 |
| TC-EPIC-14 | `E-EPIC / BACKLOG × epic pause --why` | contract | unit | BACKLOG epic → `epic pause --why R` → exit 1, `epics_transition` aborts (`illegal epic transition BACKLOG -> PAUSED`), status unchanged | spec:§5, §5.3 |
| TC-EPIC-15 | `E-EPIC / BACKLOG × epic close` | contract | cli | BACKLOG epic → `epic close` → exit 1 at the verb, refusal about `close` working from ACTIVE or PAUSED and pointing at dissolve; status unchanged | spec:§6.2, §6.4 |
| TC-EPIC-16 | `E-EPIC / BACKLOG × epic dissolve --why` | contract | cli | BACKLOG epic, no blocking child → `epic dissolve --why R` → exit 0, status DISSOLVED, `R` in `status_note` | spec:§5.3, §6.2 |
| TC-EPIC-17 | `E-EPIC / ACTIVE × epic activate` | char | cli | ACTIVE epic → `epic activate` → pin the self-edge outcome: no-op, refusal, or rewrite plus events row | SS-2 |
| TC-EPIC-18 | `E-EPIC / ACTIVE × epic pause --why` | contract | cli | ACTIVE epic → `epic pause --why R` → exit 0, status PAUSED, `status_note = R` | spec:§5.3, §6.2 |
| TC-EPIC-19 | `E-EPIC / ACTIVE × epic close` | contract | cli | ACTIVE epic satisfying all six conditions → `epic close` → exit 0 and one transaction: `status→CLOSED`, `close_sweep→today`, one events row | spec:§6.4 |
| TC-EPIC-20 | `E-EPIC / ACTIVE × epic dissolve --why` | contract | cli | ACTIVE epic, no blocking child → `epic dissolve --why R` → exit 0, DISSOLVED, cascade applied | spec:§6.2, §6.4 |
| TC-EPIC-21 | `E-EPIC / PAUSED × epic activate` | contract | cli | PAUSED epic → `epic activate` → exit 0, status ACTIVE | spec:§5.3, §6.2 |
| TC-EPIC-22 | `E-EPIC / PAUSED × epic pause --why` | char | cli | PAUSED epic → `epic pause --why R2` → pin the self-edge outcome, `status_note` rewrite included | SS-2 |
| TC-EPIC-23 | `E-EPIC / PAUSED × epic close` | contract | cli | PAUSED epic satisfying all six conditions → `epic close` → exit 0, status CLOSED (the epic ran) | spec:§6.2, §6.4 |
| TC-EPIC-24 | `E-EPIC / PAUSED × epic dissolve --why` | contract | cli | PAUSED epic, no blocking child → `epic dissolve --why R` → exit 0, DISSOLVED, cascade applied | spec:§6.2, §6.4 |
| TC-EPIC-25 | `E-EPIC / CLOSED × epic activate` | contract | unit | CLOSED epic → `epic activate` → exit 1, matrix abort, status unchanged | spec:§5, §5.3 |
| TC-EPIC-26 | `E-EPIC / CLOSED × epic pause --why` | contract | unit | CLOSED epic → `epic pause --why R` → exit 1, matrix abort, status unchanged | spec:§5, §5.3 |
| TC-EPIC-27 | `E-EPIC / CLOSED × epic close` | contract | cli | CLOSED epic → `epic close` → exit 1 at the verb (`close` works from ACTIVE or PAUSED); no schema layer is reached, `close_sweep` unchanged | spec:§6.2, §6.4 |
| TC-EPIC-28 | `E-EPIC / CLOSED × epic dissolve --why` | contract | cli | CLOSED epic with PLANNED stories → `epic dissolve --why R` → `{"error":{"code":"terminal"}}`, exit 1, refused **before** the story cascade runs — and the discriminator is the code, not the end state: reaching the `UPDATE epics` is what produced the pre-fix `constraint` refusal ("illegal epic transition CLOSED -> DISSOLVED"), so its absence is the evidence the cascade was never entered. The refusal holds on an epic this tracker closed BY VERB, the one population §6.4 opens a carve-out for: that carve-out is `story dissolve`'s alone and does not reach the epic-level verb | spec:§6.4 (rev 3.49), #127 |
| TC-EPIC-29 | `E-EPIC / CLOSED × epic dissolve --why` | contract | cli | CLOSED epic with PLANNED stories → `epic dissolve --why R` → exit 1 and nothing persisted: story statuses, worklog and events identical before and after — the end state the pre-fix route reached by running the cascade and rolling it back with the matrix abort, and the one the precheck now reaches without running it at all; the pair's state half, re-pointed at the amended contract when #127 landed | spec:§6.4 (rev 3.49), #127 |
| TC-EPIC-30 | `E-EPIC / DISSOLVED × epic activate` | contract | unit | DISSOLVED epic → `epic activate` → exit 1, matrix abort, status unchanged | spec:§5, §5.3 |
| TC-EPIC-31 | `E-EPIC / DISSOLVED × epic pause --why` | contract | unit | DISSOLVED epic → `epic pause --why R` → exit 1, matrix abort, status unchanged | spec:§5, §5.3 |
| TC-EPIC-32 | `E-EPIC / DISSOLVED × epic close` | contract | cli | DISSOLVED epic → `epic close` → exit 1 at the verb, DISSOLVED being outside `close`'s admissible sources exactly as CLOSED is | spec:§6.2 |
| TC-EPIC-33 | `E-EPIC / DISSOLVED × epic dissolve --why` | contract | cli | DISSOLVED epic with PLANNED stories → `epic dissolve --why R2` → `{"error":{"code":"terminal"}}`, exit 1, nothing written — asserted as a byte comparison of the tracked dump and then per durable effect the unguarded self-edge used to produce: no rewritten `status_note`, no further worklog row per re-cascaded story, no further epic events row. This cell had no layer behind it to roll a transaction back, which is why it was the one that committed | spec:§6.4 (rev 3.49), #127 |
| TC-EPIC-34 | `E-EPIC / DISSOLVED × epic dissolve --why` | char | cli | DISSOLVED epic with PLANNED stories → `epic dissolve --why R2` → pin the self-edge outcome now that #127 has landed: `SS-2`'s recorded answer for epics — an unconditional rewrite plus an events row "for `activate`, `pause` and `dissolve` alike" — splits by verb, `dissolve` refusing `terminal` ahead of both the rewrite and the cascade while the other two keep the rewrite the rows above pin. Re-pinned when #127 landed; the live write it pinned before is the amendment's closed hole | SS-2, #127 |
| TC-EPIC-35 | `E-EPIC / CLOSED × epic close` | char | cli | CLOSED epic, then DISSOLVED epic → `epic close` on each → pin the refusal's JSON code and message shape, and whether either reads like the BACKLOG refusal | SS-14 |

**`epic close`'s six preconditions** — the first list declared beneath the
reference §5.1.1's table, in coverage scope by the reference §2. Refusal is
the complete blocker list, exit 1.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-EPIC-36 | `E-EPIC / epic close condition (1)` | contract | cli | ACTIVE epic, two stories, one PLANNED → `epic close` → exit 1, blocker list names the non-terminal story | spec:§6.4 |
| TC-EPIC-37 | `E-EPIC / epic close condition (1)` | contract | cli | ACTIVE epic, one DONE and one DISSOLVED story, other conditions met → `epic close` → condition (1) does not appear among blockers | spec:§6.4 |
| TC-EPIC-38 | `E-EPIC / epic close condition (2)` | contract | cli | ACTIVE epic, DONE story whose last non-correction worklog row is non-terminal → `epic close` → exit 1, blocker names condition (2) | spec:§6.4 |
| TC-EPIC-39 | `E-EPIC / epic close condition (2)` | contract | cli | same epic with a terminal last non-correction row followed by a `--corrects` row → `epic close` → (2) reads the non-correction row and does not block | spec:§5.7, §6.4 |
| TC-EPIC-40 | `E-EPIC / epic close condition (2)` | char | cli | ACTIVE epic, terminal story carrying no worklog row at all → `epic close` → pin whether (2) passes, blocks, or errors | SS-15 |
| TC-EPIC-41 | `E-EPIC / epic close condition (3)` | contract | cli | ACTIVE epic, one runnable criterion whose command exits non-zero → `epic close` → exit 1, the failing criterion listed among the blockers | spec:§6.4 |
| TC-EPIC-42 | `E-EPIC / epic close condition (3)` | contract | cli | ACTIVE epic, two runnable criteria both failing → `epic close` → only the first is named; the list is complete over conditions, not over criteria | spec:§6.2, §6.4, audit:second-pass §2.3 |
| TC-EPIC-43 | `E-EPIC / epic close condition (4)` | contract | cli | ACTIVE epic with an OPEN task homed to it, all else met → `epic close` → exit 1, blocker names the task | spec:§6.4 |
| TC-EPIC-44 | `E-EPIC / epic close condition (4)` | contract | cli | same epic with the task moved to DONE → `epic close` → (4) does not appear among blockers | spec:§6.4 |
| TC-EPIC-45 | `E-EPIC / epic close condition (5)` | contract | cli | ACTIVE epic, DONE story whose DONE worklog row has empty `commits` → `epic close` → exit 1, blocker names condition (5) | spec:§6.4 |
| TC-EPIC-46 | `E-EPIC / epic close condition (5)` | contract | cli | same story with `commits` spelled `legacy:` → `epic close` → (5) passes, and the refusal-free path is visibly reached with the `legacy:` form intact | spec:§6.4 |
| TC-EPIC-47 | `E-EPIC / epic close condition (6)` | contract | cli | ACTIVE epic with exactly one story, all else met → `epic close` → exit 1, blocker names the ≥2-stories condition | spec:§2, §6.4 |
| TC-EPIC-48 | `E-EPIC / epic close condition (6)` | contract | cli | ACTIVE epic with one DONE and one DISSOLVED story → `epic close` → (6) satisfied: any status counts | spec:§6.4 |
| TC-EPIC-49 | `E-EPIC / epic close, complete blocker list` | contract | cli | ACTIVE epic failing (1) and (4) at once → `epic close` → one refusal naming both, not the first alone | spec:§6.4 |
| TC-EPIC-50 | `E-EPIC / epic close, no partial close` | contract | cli | ACTIVE epic failing one condition → `epic close` → status, `close_sweep`, events and `meta.active_verb` all unchanged afterwards | spec:§6.4 |

**`epic dissolve`'s preconditions and story cascade** — the second declared
list beneath the same table.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-EPIC-51 | `E-EPIC / epic dissolve preconditions` | contract | cli | ACTIVE epic with an IN-PROGRESS story → `epic dissolve --why R` → exit 1, epic and story unchanged | spec:§6.2 |
| TC-EPIC-52 | `E-EPIC / epic dissolve preconditions` | contract | cli | ACTIVE epic with an IN-REVIEW task homed to it → `epic dissolve --why R` → exit 1, blocker names the task | spec:§6.2 |
| TC-EPIC-53 | `E-EPIC / epic dissolve preconditions` | contract | cli | ACTIVE epic with a parked OPEN task homed to it → `epic dissolve --why R` → exit 1, blocker message suggests `unpark` / `edit --detach` | spec:§6.2 |
| TC-EPIC-54 | `E-EPIC / epic dissolve cascade` | contract | cli | ACTIVE epic with one PLANNED, one READY and one BLOCKED story → `epic dissolve --why R` → exit 0, all three DISSOLVED in the same transaction, each with a DISSOLVED worklog row | spec:§6.2 |
| TC-EPIC-55 | `E-EPIC / epic dissolve cascade` | contract | cli | ACTIVE epic with a DONE and an already-DISSOLVED story → `epic dissolve --why R` → neither is re-written and no extra worklog row appears for them | spec:§6.2 |
| TC-EPIC-56 | `E-EPIC / epic dissolve preconditions` | contract | cli | ACTIVE epic with an IN-PROGRESS story and a PLANNED story → `epic dissolve --why R` → exit 1 and the PLANNED story is still PLANNED (no half-applied cascade) | spec:§6.2, §6.4 |
| TC-EPIC-166 | `E-EPIC / epic dissolve preconditions` | char | cli | CLOSED epic holding an imported IN-PROGRESS story — a blocking child on a terminal epic, reachable only through the `import` seam → `epic dissolve --why R` → pin which layer speaks: since #127 the terminal precheck stands at the top of the transaction, so the code is `terminal` and not the `blocked` blocker list, the refusal being a property of the epic's own status rather than of its children. `SS-57` recorded the pre-#127 answer for this site as child-dependent; the spec states both rules and not their order, which is why the row is `char` | SS-57, #127 |

**The reference §5.1.2 — writes guarded by epic state.** Transposed table:
one case per cell, fourteen write classes across six state columns.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-EPIC-57 | `this reference §5.1.2 / criteria add × BACKLOG` | contract | cli | BACKLOG epic → `criteria add SLUG --text T` → exit 0, row stored | spec:§6.4 |
| TC-EPIC-58 | `this reference §5.1.2 / criteria add × ACTIVE` | contract | cli | ACTIVE epic → `criteria add SLUG --text T` → exit 0, row stored | spec:§6.4 |
| TC-EPIC-59 | `this reference §5.1.2 / criteria add × PAUSED` | contract | cli | PAUSED epic → `criteria add SLUG --text T` → exit 0, row stored | spec:§6.4 |
| TC-EPIC-60 | `this reference §5.1.2 / criteria add × CLOSED (by verb)` | contract | cli | verb-closed epic → `criteria add SLUG --text T` → `{"code":"terminal"}`, exit 1, no row | spec:§6.4 |
| TC-EPIC-61 | `this reference §5.1.2 / criteria add × CLOSED (by import)` | contract | cli | epic imported at CLOSED → `criteria add SLUG --text T` → `{"code":"terminal"}`, exit 1, no row | spec:§6.4 |
| TC-EPIC-62 | `this reference §5.1.2 / criteria add × DISSOLVED` | contract | cli | DISSOLVED epic → `criteria add SLUG --text T` → `{"code":"terminal"}`, exit 1, no row | spec:§6.4 |
| TC-EPIC-63 | `this reference §5.1.2 / criteria met × BACKLOG` | contract | cli | BACKLOG epic, attested criterion → `criteria met SLUG SEQ --evidence E` → exit 0, `met=1` | spec:§6.4 |
| TC-EPIC-64 | `this reference §5.1.2 / criteria met × ACTIVE` | contract | cli | ACTIVE epic, attested criterion → `criteria met SLUG SEQ --evidence E` → exit 0, `met=1` | spec:§6.4 |
| TC-EPIC-65 | `this reference §5.1.2 / criteria met × PAUSED` | contract | cli | PAUSED epic, attested criterion → `criteria met SLUG SEQ --evidence E` → exit 0, `met=1` | spec:§6.4 |
| TC-EPIC-66 | `this reference §5.1.2 / criteria met × CLOSED (by verb)` | contract | cli | verb-closed epic, attested criterion → `criteria met …` → `{"code":"terminal"}`, exit 1, `met` unchanged | spec:§6.4 |
| TC-EPIC-67 | `this reference §5.1.2 / criteria met × CLOSED (by import)` | contract | cli | import-closed epic, attested criterion → `criteria met …` → `{"code":"terminal"}`, exit 1, `met` unchanged | spec:§6.4 |
| TC-EPIC-68 | `this reference §5.1.2 / criteria met × DISSOLVED` | contract | cli | DISSOLVED epic, attested criterion → `criteria met …` → `{"code":"terminal"}`, exit 1, `met` unchanged | spec:§6.4 |
| TC-EPIC-69 | `this reference §5.1.2 / criteria check × BACKLOG` | contract | cli | BACKLOG epic with a runnable criterion → `criteria check SLUG` → runs and records the evidence | spec:§6.2 |
| TC-EPIC-70 | `this reference §5.1.2 / criteria check × ACTIVE` | contract | cli | ACTIVE epic with a runnable criterion → `criteria check SLUG` → runs and records the evidence | spec:§6.2 |
| TC-EPIC-71 | `this reference §5.1.2 / criteria check × PAUSED` | contract | cli | PAUSED epic with a runnable criterion → `criteria check SLUG` → runs and records the evidence | spec:§6.2 |
| TC-EPIC-72 | `this reference §5.1.2 / criteria check × CLOSED (by verb)` | contract | cli | verb-closed epic with a runnable criterion → `criteria check SLUG` → runs, records nothing (`evidence`/`met` byte-identical after), prints that it did not | spec:§6.2 |
| TC-EPIC-73 | `this reference §5.1.2 / criteria check × CLOSED (by import)` | contract | cli | import-closed epic with a runnable criterion → `criteria check SLUG` → refused `unapproved` until `criteria approve` on this machine, then the same report-only behaviour, no provenance clause applying | spec:§6.2, §7 R16 |
| TC-EPIC-74 | `this reference §5.1.2 / criteria check × DISSOLVED` | contract | cli | DISSOLVED epic with a runnable criterion → `criteria check SLUG` → runs, records nothing | spec:§6.2 |
| TC-EPIC-75 | `this reference §5.1.2 / story add × BACKLOG` | contract | cli | BACKLOG epic → `story add SLUG --title T` → exit 0, story at PLANNED | spec:§6.4 |
| TC-EPIC-76 | `this reference §5.1.2 / story add × ACTIVE` | contract | cli | ACTIVE epic → `story add SLUG --title T` → exit 0, story at PLANNED | spec:§6.4 |
| TC-EPIC-77 | `this reference §5.1.2 / story add × PAUSED` | contract | cli | PAUSED epic → `story add SLUG --title T` → exit 0, story at PLANNED | spec:§6.4 |
| TC-EPIC-78 | `this reference §5.1.2 / story add × CLOSED (by verb)` | contract | cli | verb-closed epic → `story add …` → `{"code":"terminal"}`, exit 1, no story | spec:§6.4 |
| TC-EPIC-79 | `this reference §5.1.2 / story add × CLOSED (by import)` | contract | cli | import-closed epic → `story add …` → `{"code":"terminal"}`, exit 1, no story | spec:§6.4 |
| TC-EPIC-80 | `this reference §5.1.2 / story add × DISSOLVED` | contract | cli | DISSOLVED epic → `story add …` → `{"code":"terminal"}`, exit 1, no story | spec:§6.4 |
| TC-EPIC-81 | `this reference §5.1.2 / story transitions × BACKLOG` | contract | cli | BACKLOG epic, PLANNED story → `story ready` → no terminal guard fires; the outcome is E-STORY's | spec:§6.4 |
| TC-EPIC-82 | `this reference §5.1.2 / story transitions × ACTIVE` | contract | cli | ACTIVE epic, READY story → `story start` → no terminal guard fires; the outcome is E-STORY's | spec:§6.4 |
| TC-EPIC-83 | `this reference §5.1.2 / story transitions × PAUSED` | contract | cli | PAUSED epic, IN-PROGRESS story → `story block` → no terminal guard fires; the outcome is E-STORY's | spec:§6.4 |
| TC-EPIC-84 | `this reference §5.1.2 / story transitions × CLOSED (by verb)` | contract | cli | verb-closed epic, story present → each of `ready`, `start`, `block`, `unblock`, `done` → `{"code":"terminal"}`, exit 1 | spec:§6.4 |
| TC-EPIC-85 | `this reference §5.1.2 / story transitions × CLOSED (by import)` | contract | cli | import-closed epic, story present → the same five verbs → `{"code":"terminal"}`, exit 1 | spec:§6.4 |
| TC-EPIC-86 | `this reference §5.1.2 / story transitions × DISSOLVED` | contract | cli | DISSOLVED epic, story present → the same five verbs → `{"code":"terminal"}`, exit 1 | spec:§6.4 |
| TC-EPIC-87 | `this reference §5.1.2 / story dissolve of a non-terminal story × BACKLOG` | contract | cli | BACKLOG epic, PLANNED story → `story dissolve … --why R` → no terminal guard; the outcome is E-STORY's | spec:§6.4 |
| TC-EPIC-88 | `this reference §5.1.2 / story dissolve of a non-terminal story × ACTIVE` | contract | cli | ACTIVE epic, READY story → `story dissolve … --why R` → no terminal guard; the outcome is E-STORY's | spec:§6.4 |
| TC-EPIC-89 | `this reference §5.1.2 / story dissolve of a non-terminal story × PAUSED` | contract | cli | PAUSED epic, BLOCKED story → `story dissolve … --why R` → no terminal guard; the outcome is E-STORY's | spec:§6.4 |
| TC-EPIC-90 | `this reference §5.1.2 / story dissolve of a non-terminal story × CLOSED (by verb)` | contract | cli | verb-closed epic left holding a PLANNED story → `story dissolve … --why R` → exit 0, the named carve-out: story DISSOLVED with its worklog row | spec:§6.4 |
| TC-EPIC-91 | `this reference §5.1.2 / story dissolve of a non-terminal story × CLOSED (by import)` | contract | cli | import-closed epic holding a PLANNED story → `story dissolve … --why R` → `{"code":"terminal"}`, exit 1: this population never passed the close gate | spec:§6.4 |
| TC-EPIC-92 | `this reference §5.1.2 / story dissolve of a non-terminal story × DISSOLVED` | contract | cli | DISSOLVED epic holding a PLANNED story → `story dissolve … --why R` → `{"code":"terminal"}`, exit 1 | spec:§6.4 |
| TC-EPIC-93 | `this reference §5.1.2 / create --epic / edit --epic × BACKLOG` | contract | cli | BACKLOG epic → `create --epic SLUG` and `edit N --epic SLUG` → exit 0, task homed | spec:§6.4 |
| TC-EPIC-94 | `this reference §5.1.2 / create --epic / edit --epic × ACTIVE` | contract | cli | ACTIVE epic → `create --epic SLUG` and `edit N --epic SLUG` → exit 0, task homed | spec:§6.4 |
| TC-EPIC-95 | `this reference §5.1.2 / create --epic / edit --epic × PAUSED` | contract | cli | PAUSED epic → `create --epic SLUG` and `edit N --epic SLUG` → exit 0, task homed | spec:§6.4 |
| TC-EPIC-96 | `this reference §5.1.2 / create --epic / edit --epic × CLOSED (by verb)` | contract | cli | verb-closed epic → `create --epic SLUG` → `{"code":"terminal"}`, exit 1, no task homed | spec:§6.4 |
| TC-EPIC-97 | `this reference §5.1.2 / create --epic / edit --epic × CLOSED (by import)` | contract | cli | import-closed epic → `edit N --epic SLUG` → `{"code":"terminal"}`, exit 1, homing unchanged | spec:§6.4 |
| TC-EPIC-98 | `this reference §5.1.2 / create --epic / edit --epic × DISSOLVED` | contract | cli | DISSOLVED epic → `create --epic SLUG` → `{"code":"terminal"}`, exit 1 | spec:§6.4 |
| TC-EPIC-99 | `this reference §5.1.2 / reopen of a task homed here × BACKLOG` | contract | cli | BACKLOG epic, DONE task homed to it → `reopen N --why R` → exit 0, task OPEN | spec:§6.4 |
| TC-EPIC-100 | `this reference §5.1.2 / reopen of a task homed here × ACTIVE` | contract | cli | ACTIVE epic, DONE task homed to it → `reopen N --why R` → exit 0, task OPEN | spec:§6.4 |
| TC-EPIC-101 | `this reference §5.1.2 / reopen of a task homed here × PAUSED` | contract | cli | PAUSED epic, DONE task homed to it → `reopen N --why R` → exit 0, task OPEN | spec:§6.4 |
| TC-EPIC-102 | `this reference §5.1.2 / reopen of a task homed here × CLOSED (by verb)` | contract | cli | verb-closed epic, DONE task homed to it → `reopen N --why R` → `{"code":"terminal"}`, exit 1, and the refusal names `edit <id> --detach` as the repair | spec:§6.4, §7 R16 |
| TC-EPIC-103 | `this reference §5.1.2 / reopen of a task homed here × CLOSED (by import)` | contract | cli | import-closed epic, DONE task homed to it → `reopen N --why R` → `{"code":"terminal"}`, exit 1 | spec:§6.4 |
| TC-EPIC-104 | `this reference §5.1.2 / reopen of a task homed here × DISSOLVED` | contract | cli | DISSOLVED epic, DONE task homed to it → `reopen N --why R` → `{"code":"terminal"}`, exit 1 | spec:§6.4 |
| TC-EPIC-105 | `this reference §5.1.2 / edit of the epic's goal or a story's fields × BACKLOG` | contract | cli | BACKLOG epic → `edit` the epic's goal, then a story's title → exit 0 both | spec:§6.4 |
| TC-EPIC-106 | `this reference §5.1.2 / edit of the epic's goal or a story's fields × ACTIVE` | contract | cli | ACTIVE epic → `edit` the epic's goal, then a story's title → exit 0 both | spec:§6.4 |
| TC-EPIC-107 | `this reference §5.1.2 / edit of the epic's goal or a story's fields × PAUSED` | contract | cli | PAUSED epic → `edit` the epic's goal, then a story's title → exit 0 both | spec:§6.4 |
| TC-EPIC-108 | `this reference §5.1.2 / edit of the epic's goal or a story's fields × CLOSED (by verb)` | contract | cli | verb-closed epic → `edit` its goal → `{"code":"terminal"}`, exit 1, goal unchanged | spec:§6.4 |
| TC-EPIC-109 | `this reference §5.1.2 / edit of the epic's goal or a story's fields × CLOSED (by import)` | contract | cli | import-closed epic → `edit` a story's title → `{"code":"terminal"}`, exit 1 | spec:§6.4 |
| TC-EPIC-110 | `this reference §5.1.2 / edit of the epic's goal or a story's fields × DISSOLVED` | contract | cli | DISSOLVED epic → `edit` its goal → `{"code":"terminal"}`, exit 1 | spec:§6.4 |
| TC-EPIC-111 | `this reference §5.1.2 / edit --detach × BACKLOG` | contract | cli | BACKLOG epic, task homed to it → `edit N --detach` → exit 0, task unhomed | spec:§6.4 |
| TC-EPIC-112 | `this reference §5.1.2 / edit --detach × ACTIVE` | contract | cli | ACTIVE epic, task homed to it → `edit N --detach` → exit 0, task unhomed | spec:§6.4 |
| TC-EPIC-113 | `this reference §5.1.2 / edit --detach × PAUSED` | contract | cli | PAUSED epic, task homed to it → `edit N --detach` → exit 0, task unhomed | spec:§6.4 |
| TC-EPIC-114 | `this reference §5.1.2 / edit --detach × CLOSED (by verb)` | contract | cli | verb-closed epic, OPEN task homed to it → `edit N --detach` → exit 0: the guard does not fire on a write that removes a violation | spec:§6.4 |
| TC-EPIC-115 | `this reference §5.1.2 / edit --detach × CLOSED (by import)` | contract | cli | import-closed epic, OPEN task homed to it → `edit N --detach` → exit 0 (the carve-out carries no provenance split) | spec:§6.4 |
| TC-EPIC-116 | `this reference §5.1.2 / edit --detach × DISSOLVED` | contract | cli | DISSOLVED epic, OPEN task homed to it → `edit N --detach` → exit 0 | spec:§6.4 |
| TC-EPIC-117 | `this reference §5.1.2 / worklog add --story V-N × BACKLOG` | contract | cli | BACKLOG epic → `worklog add --story V-1 …` → exit 1, code `not-closed`, message naming the routes that apply in this state | spec:§5.7, §6.2 |
| TC-EPIC-118 | `this reference §5.1.2 / worklog add --story V-N × ACTIVE` | contract | cli | ACTIVE epic → `worklog add --story V-1 …` → exit 1, code `not-closed`, routes named | spec:§5.7, §6.2 |
| TC-EPIC-119 | `this reference §5.1.2 / worklog add --story V-N × PAUSED` | contract | cli | PAUSED epic → `worklog add --story V-1 …` → exit 1, code `not-closed`, routes named | spec:§5.7, §6.2 |
| TC-EPIC-120 | `this reference §5.1.2 / worklog add --story V-N × CLOSED (by verb)` | contract | cli | verb-closed epic → `worklog add --story V-1 …` → exit 0, V-row appended (the post-close work vocabulary) | spec:§5.7, §6.2, §6.4 |
| TC-EPIC-121 | `this reference §5.1.2 / worklog add --story V-N × CLOSED (by import)` | contract | cli | import-closed epic → `worklog add --story V-1 …` → exit 0: the V-row rule reads `status = CLOSED` with no provenance clause | spec:§5.7, §6.2 |
| TC-EPIC-122 | `this reference §5.1.2 / worklog add --story V-N × DISSOLVED` | char | cli | DISSOLVED epic → `worklog add --story V-1 …` → pin the outcome at the point of tension: `not-closed` refusal (§5.7, §6.2) versus §6.4 listing V-rows for a terminal epic "CLOSED or DISSOLVED" | T-14 |
| TC-EPIC-123 | `this reference §5.1.2 / worklog add --corrects N × BACKLOG` | contract | cli | BACKLOG epic, story with a worklog row → `worklog add --corrects N …` → exit 0, correction row appended | spec:§5.7, §6.2 |
| TC-EPIC-124 | `this reference §5.1.2 / worklog add --corrects N × ACTIVE` | contract | cli | ACTIVE epic → `worklog add --corrects N …` → exit 0, correction row appended | spec:§5.7, §6.2 |
| TC-EPIC-125 | `this reference §5.1.2 / worklog add --corrects N × PAUSED` | contract | cli | PAUSED epic → `worklog add --corrects N …` → exit 0, correction row appended | spec:§5.7, §6.2 |
| TC-EPIC-126 | `this reference §5.1.2 / worklog add --corrects N × CLOSED (by verb)` | contract | cli | verb-closed epic, terminal story → `worklog add --corrects N …` → exit 0, correction row appended | spec:§5.7, §6.2, §6.4 |
| TC-EPIC-127 | `this reference §5.1.2 / worklog add --corrects N × CLOSED (by import)` | char | cli | import-closed epic → `worklog add --corrects N …` → pin whether the close-provenance scoping reaches correction rows here | SS-20 |
| TC-EPIC-128 | `this reference §5.1.2 / worklog add --corrects N × DISSOLVED` | contract | cli | DISSOLVED epic, terminal story → `worklog add --corrects N …` → exit 0: correction rows carry no epic-status clause | spec:§5.7, §6.2, §6.4 |
| TC-EPIC-129 | `this reference §5.1.2 / link / unlink artifacts × BACKLOG` | contract | cli | BACKLOG epic, artifact present → `link epic:SLUG …` then `unlink` → exit 0 both | spec:§6.4 |
| TC-EPIC-130 | `this reference §5.1.2 / link / unlink artifacts × ACTIVE` | contract | cli | ACTIVE epic → `link epic:SLUG …` then `unlink` → exit 0 both | spec:§6.4 |
| TC-EPIC-131 | `this reference §5.1.2 / link / unlink artifacts × PAUSED` | contract | cli | PAUSED epic → `link epic:SLUG …` then `unlink` → exit 0 both | spec:§6.4 |
| TC-EPIC-132 | `this reference §5.1.2 / link / unlink artifacts × CLOSED (by verb)` | contract | cli | verb-closed epic → `link epic:SLUG …` (a retrospective) → exit 0, link stored | spec:§6.4 |
| TC-EPIC-133 | `this reference §5.1.2 / link / unlink artifacts × CLOSED (by import)` | contract | cli | import-closed epic → `link epic:SLUG …` → exit 0, link stored | spec:§6.4 |
| TC-EPIC-134 | `this reference §5.1.2 / link / unlink artifacts × DISSOLVED` | contract | cli | DISSOLVED epic → `link epic:SLUG …` then `unlink` → exit 0 both | spec:§6.4 |
| TC-EPIC-135 | `this reference §5.1.2 / import re-declaring this epic × BACKLOG` | char | cli | BACKLOG epic, corpus re-declaring the slug in its `epics` list → `import` → pin the outcome and any code emitted | SS-59 |
| TC-EPIC-136 | `this reference §5.1.2 / import re-declaring this epic × ACTIVE` | char | cli | ACTIVE epic, corpus re-declaring the slug → `import` → pin the outcome and any code emitted | SS-59 |
| TC-EPIC-137 | `this reference §5.1.2 / import re-declaring this epic × PAUSED` | char | cli | PAUSED epic, corpus re-declaring the slug → `import` → pin the outcome and any code emitted | SS-59 |
| TC-EPIC-138 | `this reference §5.1.2 / import re-declaring this epic × CLOSED (by verb)` | contract | cli | verb-closed epic, corpus re-declaring the slug → `import` → exit 1, code `epic-exists` | spec:§7 R16 |
| TC-EPIC-139 | `this reference §5.1.2 / import re-declaring this epic × CLOSED (by import)` | char | cli | import-closed epic, corpus re-declaring the slug → `import` → pin the outcome; R16's sentence is scoped to the verb-closed population | SS-59 |
| TC-EPIC-140 | `this reference §5.1.2 / import re-declaring this epic × DISSOLVED` | char | cli | DISSOLVED epic, corpus re-declaring the slug → `import` → pin the outcome and any code emitted | SS-59 |

**The reference §5.1.3 — observation.**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-EPIC-141 | `E-EPIC / observation: epic show` | contract | cli | epic with artifacts across two classes and two scopes, one archived → `epic show SLUG` and `epic show SLUG --json` → artifacts ordered class → scope → relpath, the archived one marked `(role, archived)`, in both renderings | spec:§6.2 |
| TC-EPIC-142 | `E-EPIC / observation: default listings` | char | cli | CLOSED and DISSOLVED epics present → `epic list` (no flag) and `epic show` on a terminal slug → pin whether terminal entities appear | SS-21 |
| TC-EPIC-143 | `E-EPIC / observation: listing order and cap` | char | cli | many epics, many epic events → `epic list`, `log epic:SLUG`, `epic show` → pin the ordering and any cap of the epic list, the events trail beyond its entity filter, and `epic show`'s criteria and stories | SS-48 |
| TC-EPIC-170 | `E-EPIC / observation: epic show created_at` | contract | cli | epic created through `epic create` → `epic show SLUG` and `epic show SLUG --json` → a `  created_at: <timestamp>` line and a `created_at` key, each carrying the canonical value the tracked dump holds for that epics row — equality with the STORED value, not the presence of a timestamp-shaped string | spec:§6.2, #204 |
| TC-EPIC-171 | `E-EPIC / observation: show epic:SLUG created_at` | contract | cli | the same epic → `show epic:SLUG` and `show epic:SLUG --json` → the same line and the same key with the same stored value: the two verbs share one header reader but have separate render bodies, so one arm can carry the field while the other does not | spec:§6.2, #204 |
| TC-EPIC-172 | `E-EPIC / observation: created_at position` | contract | cli | epic with stories, criteria, artifacts and worklog all non-empty → `epic show SLUG` and `show epic:SLUG` → the `created_at:` line precedes every section line, and on the `show` arm every `artifacts:` line; no section line precedes it | spec:§6.2, #204 |
| TC-EPIC-173 | `E-EPIC / observation: epic list carries no created_at` | contract | cli | an epic whose `epic show` prints the line → `epic list` and `epic list --json` → no `created_at` line and no `created_at` key: the field rides the show verbs' own header query, not the headline function the listing shares with them | spec:§6.2, #204 |
| TC-EPIC-174 | `E-EPIC / observation: prime carries no created_at` | contract | cli | one ACTIVE epic whose `epic show` prints the line → `prime --json` → `epics_active[]` keeps its four fields (`slug`, `goal`, `stories`, `criteria_unmet`) and gains no `created_at` | spec:§11.1, #204 |
| TC-EPIC-175 | `E-EPIC / observation: an imported epic's created_at` | contract | cli | epic materialized by `import`, whose `created_at` comes from the deterministic anchor rules and not from the import moment → `epic show SLUG` and `show epic:SLUG`, both renderings → the derived stored value, which is the route R10(b)'s anchor amendment was written for | spec:§6.2, #204 |
| TC-EPIC-176 | `E-EPIC / observation: created_at is not clipped` | contract | cli | a `created_at` far past §11.1's identifier bound, seatable only through `load` → `epic show SLUG` and `show epic:SLUG`, both renderings → the value renders whole, with no clip marker and no reformatting: §11.1's bound governs the channels that render automatically and in aggregate, and a clipped anchor would name a value no rule uses | spec:§6.2, §11.1, #204 |
| TC-EPIC-177 | E-EPIC / `epic show`, `show epic:SLUG` and `epic list` — sites 3, 4 and 9 | contract | cli | `goal`, `created_at`, a criterion's text, a story headline and a worklog note each render escaped, through the headline, the anchor line and the four SQL-composed sections. AND THE ARTIFACTS SUB-ROW, the leg that proves the composed-line reading of site 9: an artifact whose `relpath` carries `U+202E` renders escaped inside the composed `class[@scope]:relpath (role)` line with the rest of that line byte-identical, planted by seating the store directly because #208's door refuses only `<` and `&` and admits every other glyph, so an invisible rune in a relpath is a lawful stored value no door stops. `show epic:SLUG` and `epic list` inherit sites 3 and 4 only; the `artifacts:` list `show` composes in Go is fork 2's stated residue and is asserted neither way | `#183`, `#198`, `spec:§11.1`, `spec:§6.2` |
| TC-EPIC-178 | `E-EPIC / edit's flag domains per reference form` | contract | cli | epic with a story and a task → `edit epic:SLUG/SID --dod D` beside each of `--goal`/`--note`/`--epic`/`--detach`/`--story`/`--consumes`/`--produces` — the last two joining the story's foreign set when schema v3 dropped their columns (amendment `stories-link-their-artifacts`), `--story` being a task flag (amendment `tasks-carry-their-story`) — `edit epic:SLUG --goal G` beside each of `--title`/`--note`/`--dod`/`--consumes`/`--produces`/`--epic`/`--detach`/`--story`, and the task ref given each of `--goal`/`--dod`/`--consumes`/`--produces` in turn → every call `{"code":"usage"}`, exit 1, the message naming the kind's whole foreign set (`do not apply to a story` / `do not apply to an epic` / `do not apply to a task`) and **no field rewritten on any row**: the screening lands ahead of the write, so a case asserting only the exit code would go green against a branch that refused after applying its own flags | `spec:§6.1`, `spec:§6.2`, `#162`, `#189`, `#292` |
| TC-EPIC-179 | E-EPIC / `epic show` × a criterion carrying commits | contract | cli | criteria met with and without `--commits` → text prints `  commits: <value>` on the line right under each criterion line whose column is non-empty, and nothing under one whose column is empty; `--json`'s `criteria` array carries the value appended to that criterion's composed line as ` commits: <value>`, the form `#344` records where §6.2 names none; `show epic:SLUG` prints no criterion line, so no commits line either (amendment `show-epic-prints-no-criterion-line`) | `spec:§6.2`, `#292`, `#344` |
| TC-EPIC-144 | `E-EPIC / observation: log epic:SLUG` | contract | cli | epic with create, activate and close events, plus events of another epic → `log epic:SLUG` → only this epic's trail is returned | spec:§6.2 |
| TC-EPIC-145 | `E-EPIC / observation: prime` | contract | cli | one ACTIVE (with stories in each status), one PAUSED, one BACKLOG epic → `prime` → three disjoint lists: `epics_active[]` with slug, goal and the story tally `{done, in_progress, planned, ready[], blocked[]}`; `epics_paused[]` and `epics_backlog[]` as slugs only | spec:§11.1 |
| TC-EPIC-146 | `E-EPIC / observation: prime cap` | contract | cli | `prime_cap = k`, then k and k+1 BACKLOG epics and the same for PAUSED → `prime` → both backlog-type lists hold exactly k entries at the boundary and are truncated at k+1 | spec:§11.1 |
| TC-EPIC-147 | `E-EPIC / observation: prime cap` | contract | cli | `prime_cap = k`, k+2 ACTIVE epics → `prime` → `epics_active[]` carries all of them: it is never capped | spec:§11.1 |
| TC-EPIC-148 | `E-EPIC / observation: prime, terminal epics` | contract | cli | one CLOSED and one DISSOLVED epic → `prime` → neither appears in any of the three epic lists | spec:§11.3 |
| TC-EPIC-149 | `E-EPIC / observation: R10(a)` | contract | cli | ACTIVE epic whose every story is terminal, and a second with no story at all → `verify` → R10 reports both at once, independent of any window | spec:§7 R10 |
| TC-EPIC-150 | `E-EPIC / observation: R10(a)` | contract | cli | ACTIVE epic holding one PLANNED story, another holding one BLOCKED story → `verify` → trigger (a) fires for neither: a PLANNED story is a home, a BLOCKED story is the sanctioned PO-absent state | spec:§7 R10, §11.3 |
| TC-EPIC-151 | `E-EPIC / observation: R10(b)` | contract | cli | ACTIVE epic with no READY or IN-PROGRESS story and no non-correction worklog append inside `idle_days` → `verify` → R10 reports it idle | spec:§7 R10 |
| TC-EPIC-169 | `E-EPIC / observation: R10(b) anchor` | contract | cli | ACTIVE epic created and activated now, holding one PLANNED story (so trigger (a) is silent) and no worklog row at all → `verify` → R10 is silent: (b) measures from the later of the last non-correction append and `epics.created_at`, so no window has elapsed yet | spec:§7 R10, #69 |
| TC-EPIC-152 | `E-EPIC / observation: R10(b) window boundary` | contract | cli | `idle_days = 1`; one epic whose last non-correction append is inside the window and one whose last is outside it → `verify` → only the second is reported | spec:§7 R10, §5.1 |
| TC-EPIC-153 | `E-EPIC / observation: R10(b) correction exclusion` | contract | cli | ACTIVE epic idle past the window, then a `--corrects` row appended today → `verify` → still reported: correction rows do not reset the clock | spec:§7 R10, §5.7 |
| TC-EPIC-154 | `E-EPIC / observation: R10(b), absent idle_days` | contract | unit | database whose `meta.idle_days` row is absent (raw-SQL or legacy artifact) → `verify` → R10 reports an infrastructure failure: the rule cannot be evaluated | spec:§9 |
| TC-EPIC-155 | `E-EPIC / observation: R10 scope` | contract | cli | PAUSED epic and BACKLOG epic, both with no story and no recent append → `verify` → R10 is silent for both: it is scoped to ACTIVE epics | spec:§7 R10 |
| TC-EPIC-156 | `E-EPIC / observation: R10 output shape` | contract | cli | ACTIVE epic satisfying both triggers → `verify` → one line for the epic stating whichever facts hold, not one line per trigger | spec:§7 R10 |
| TC-EPIC-157 | `E-EPIC / observation: R10(a) and prime` | contract | cli | ACTIVE epic with no non-terminal story → `verify` and `prime` → R10 trigger (a) and `prime`'s `no-workable-story` notice select the same epic | spec:§7 R10, §11.1 |
| TC-EPIC-158 | `E-EPIC / observation: R16 finding 1` | contract | cli | verb-closed epic with an OPEN task still homed to it → `verify` → R16 reports it and names two repairs: `edit <id> --detach` or setting the task terminal | spec:§7 R16 |
| TC-EPIC-159 | `E-EPIC / observation: R16 finding 2` | contract | cli | verb-closed epic left holding a non-terminal story → `verify` → R16 reports it, naming `story dissolve <slug> <sid> --why …` | spec:§7 R16 |
| TC-EPIC-160 | `E-EPIC / observation: R16 finding 3` | contract | unit | verb-closed epic whose criterion carries a stored `met = 0` → `verify` → R16 reports it as a raw-SQL signature of R12's family and names no repair | spec:§7 R16 |
| TC-EPIC-161 | `E-EPIC / observation: R16 scope` | contract | cli | epic imported at CLOSED, holding an OPEN homed task and a non-terminal story → `verify` → R16 stays silent: it never passed this tracker's close gate | spec:§7 R16 |
| TC-EPIC-162 | `E-EPIC / observation: R16 discriminator` | contract | unit | two CLOSED epics, one with an `epic` event carrying the close stamp and one without → `verify` → R16 re-checks only the first | spec:§7 R16 |
| TC-EPIC-163 | `E-EPIC / observation: R16 reads met as stored` | contract | cli | verb-closed epic whose runnable criterion stores `met = 1` while its command would now fail → `verify` → R16 is silent and executes nothing | spec:§7 R16 |
| TC-EPIC-164 | `E-EPIC / observation: R16 ordinary producer` | contract | cli | verb-closed epic; delta corpus omitting it from `epics` but referencing the slug from a story and a task → `import` then `verify` → children inserted, R16 reports, exit code unaffected (advisory) | spec:§7 R16 |
| TC-EPIC-165 | `E-EPIC / invariant (e) — R12 matching event` | contract | unit | epic forged into a terminal status by raw SQL, holding nothing but its `epic create` row → `verify` → R12 red: `create`, `close` and `dissolve` share the one event name `epic`, so matching reads the detail's stamp and correlates it with the status the epic is IN — a close stamp on a DISSOLVED epic (and the reverse) is red too, while an `import` row matches on entity and event alone | spec:§7 R12 (rev 3.63), #135 |
| TC-EPIC-167 | `E-EPIC / Creation (i), the slug bound` | contract | unit | seeded instance → `epic create` with a 65-rune slug → exit 1, JSON code `usage`, and a message the tool composed naming §4's 64-rune bound on an epic slug; no driver CHECK or `constraint failed` text, and the caller's own flood echoed no further than the argv bound | spec:§4, §6.1 |
| TC-EPIC-168 | `E-EPIC / attributes: slug grammar and slug bound are separate questions` | contract | unit | the predicate the write door and §7's R17 share → a 65-rune run of lowercase letters is still kebab-shaped and is out of bounds, so a refusal can say which of the two a value broke; exactly 64 runes is in bounds, the bound being inclusive; `Not-Kebab`, `a--b` and `-a` fail the grammar at any length | spec:§4 |

### 3.2 TC-CRIT — E-CRIT (the reference §5.2)

The card's declared states are `unmet` and `met`; the reference §5.2.1's rows
cross them with a second, **kind** axis — runnable (`'$ '`-prefixed text)
versus owner-attested — and add one guard row keyed on the *epic's* state, so
a cell is addressed `E-CRIT / <row> × <column>` with the columns `criteria met
SEQ --evidence`, `criteria check` — the criterion passes, `criteria check` —
the criterion fails, and `epic close` gate. Equivalence classes declared here
(P3): the **kind** domain partitions criterion text into `$ `-prefixed
(runnable) and everything else (attested); the **evidence** domain partitions
into empty and non-empty, the CHECK `met = 0 OR evidence <> ''` sitting on
that edge; the **spelling** domain of the text has two doors, the flag pair
`--text`/`--criterion` and the corpus field pair, each with the states absent,
present-and-empty, and present-and-non-empty. Boundaries (P4): `'$ '` against
`'$'` without the space and against a leading space before it; empty against
non-empty for both `criterion` and `evidence`.

**Card: creation, deletion, attributes and invariants.**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-CRIT-01 | `E-CRIT / Creation` | contract | cli | ACTIVE epic → `criteria add SLUG --text T` → exit 0, row stored with `met = 0` and `evidence = ''` | spec:§5.4, §6.2 |
| TC-CRIT-02 | `E-CRIT / Creation, flag alias` | contract | cli | ACTIVE epic → `criteria add SLUG --criterion T` → exit 0, the same row: `--criterion` is an accepted alias and the column stays `epic_criteria.criterion` | spec:§6.2 |
| TC-CRIT-03 | `E-CRIT / Creation, refusal (1)` | contract | cli | `criteria add SLUG --text A --criterion B` → exit 1, JSON code `usage`, no row: a verb-body refusal exits 1 whatever token it carries | spec:§6.1, §6.2, audit:first-pass §2.2 (A-1/B-7) |
| TC-CRIT-04 | `E-CRIT / Creation, refusal (1) boundary` | contract | cli | `criteria add SLUG --text A --criterion A` → the both-flags refusal does not fire (the stated condition is *different* values); one row added | spec:§6.2 |
| TC-CRIT-05 | `E-CRIT / Creation, refusal (2)` | contract | cli | `criteria add SLUG` with neither flag → exit 1, message naming the other surface's spelling — the corpus field | spec:§6.2 |
| TC-CRIT-06 | `E-CRIT / Creation, refusal (3)` | contract | cli | JSON corpus whose criteria entry carries an unknown field name → `import --format json` → exit 1, message naming the flag's spelling | spec:§6.2 |
| TC-CRIT-07 | `E-CRIT / Creation, decoding obligation (4)` | contract | cli | JSON corpus with `text` present-and-empty **and** `criterion` non-empty → `import --format json` → the both-fields refusal fires, so absent is decoded distinctly from present-and-empty | spec:§3.2, §6.2 |
| TC-CRIT-08 | `E-CRIT / Creation, decoding obligation (4)` | contract | fuzz | seed family over the corpus's two text fields: both absent, one absent, both present-and-empty, one empty one not, both non-empty and equal, both non-empty and different | spec:§3.2, §6.2 |
| TC-CRIT-09 | `E-CRIT / attributes: criterion non-empty` | contract | unit | INSERT an `epic_criteria` row with `criterion = ''` → CHECK aborts, exit 1 | spec:§5.4, §5 |
| TC-CRIT-10 | `E-CRIT / attributes: kind carried in the text` | contract | cli | criterion text `$ true` → `criteria check SLUG` → the criterion is executed: it is RUNNABLE | spec:§5.4 |
| TC-CRIT-11 | `E-CRIT / attributes: kind boundary` | contract | cli | criterion text `$true` (no space after the sigil) → `criteria check SLUG` → not executed; `criteria met` accepts it as owner-attested | spec:§5.4 |
| TC-CRIT-12 | `E-CRIT / attributes: kind boundary` | contract | cli | criterion text ` $ true` (a leading space before the sigil) → `criteria check SLUG` → not executed; the prefix test is on the text's start | spec:§5.4 |
| TC-CRIT-13 | `E-CRIT / attributes: kind carried in the text` | contract | fuzz | seed family for the kind classifier: `$ `, `$`, `$\t`, ` $ `, `$$ `, the empty string, and a text whose `$ ` occurs later than position 0 | spec:§5.4 |
| TC-CRIT-14 | `E-CRIT / invariant 4(a)` | contract | cli | attested criterion at `met = 0` → `criteria met SLUG SEQ --evidence ""` → exit 1, `met` unchanged | spec:§5.4 |
| TC-CRIT-15 | `E-CRIT / invariant 4(a)` | contract | unit | `UPDATE epic_criteria SET met = 1` leaving `evidence = ''` on an open handle → CHECK aborts: it binds any process | spec:§5.4, §5 |
| TC-CRIT-16 | `E-CRIT / attributes: FK to epics(slug)` | contract | cli | no epic with this slug → `criteria add SLUG --text T` → exit 1, no row (the DSN pragma has FK enforcement on for every driver connection) | spec:§5.4, §1.1 |
| TC-CRIT-17 | `E-CRIT / attributes: FK tier` | contract | unit | criterion row written by a connection with `foreign_keys` off, naming a slug no epic holds → `verify` → Stage 0 `foreign_key_check` reports it | spec:§1.1, §7 |
| TC-CRIT-18 | `E-CRIT / Creation, seq allocation` | char | cli | ACTIVE epic → three `criteria add` calls, then one on a second epic → pin the `seq` values allocated and whether they are per-epic | SS-36 |
| TC-CRIT-19 | `E-CRIT / Deletion` | contract | unit | criterion row present → `DELETE FROM epic_criteria` → BEFORE DELETE trigger aborts, row survives | spec:§5 |
| TC-CRIT-20 | `E-CRIT / Deletion, and the generic edit verb` | contract | cli | criterion holding a typo → `edit` with each of its flags, and a delete attempt → the row is neither rewritten nor removed by either: the generic `edit` verb still addresses tasks, epics and stories only, and `epic_criteria` still has no delete. Half of this row's original claim — that NO route rewrites the text — was answered by `a-criterion-can-be-corrected` and moves to TC-CRIT-60–83; the half asserted here is the half that stayed true | spec:§5, §6.2, #65 |
| TC-CRIT-21 | `E-CRIT / unmet, runnable ($ prefix) × criteria met SEQ --evidence` | char | cli | runnable criterion → `criteria met SLUG SEQ --evidence E` → pin the refusal's message and JSON code | SS-12 |
| TC-CRIT-22 | `E-CRIT / Creation, import` | contract | cli | JSON corpus carrying a `criteria` section under an `epics[]` row → `import --format json` → rows inserted; producer detail deferred to the reference §10 | spec:§10 |
| TC-CRIT-23 | `E-CRIT / Creation, import` | contract | cli | md-table corpus → `import --format md-table` → no criteria reach the table: the md-table reader carries no `criteria` section at all | spec:§10 |
| TC-CRIT-24 | `E-CRIT / Creation, whole-database producers` | contract | cli | dump carrying `epic_criteria` rows → `load`, and a behind-version DB → migration rebuild → rows re-seated, bounded by the reference §10 | spec:§8.5, §8.6 |
| TC-CRIT-25 | `E-CRIT / publication note (§14)` | contract | cli | criterion text carrying a distinctive token → `dump` and `state` → the token appears verbatim in `dump.sql` and in `STATE.md`: `criterion` is a published user-authored field | spec:§14 |

**The reference §5.2.1 — state transitions.** One case per cell; the `n/a`
cells are cases like any other.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-CRIT-26 | `E-CRIT / unmet, runnable ($ prefix) × criteria met SEQ --evidence` | contract | cli | ACTIVE epic, unmet runnable criterion → `criteria met SLUG SEQ --evidence E` → exit 1, `met` and `evidence` unchanged | spec:§5.4, §6.2 |
| TC-CRIT-27 | `E-CRIT / unmet, runnable ($ prefix) × criteria check — the criterion passes` | contract | cli | unmet runnable criterion whose command exits 0 → `criteria check SLUG` → the pass and its timestamp are recorded as `evidence` | spec:§6.2 |
| TC-CRIT-28 | `E-CRIT / unmet, runnable ($ prefix) × criteria check — the criterion passes` | char | cli | same setup → `criteria check SLUG` → pin whether the passing run also flips `met` `0→1` | SS-46 |
| TC-CRIT-29 | `E-CRIT / unmet, runnable ($ prefix) × criteria check — the criterion fails` | contract | cli | unmet runnable criterion whose command exits non-zero → `criteria check SLUG` → the failure and its timestamp recorded as `evidence`, criterion stays unmet, exit 1 | spec:§6.2 |
| TC-CRIT-30 | `E-CRIT / unmet, runnable ($ prefix) × epic close gate` | contract | cli | ACTIVE epic otherwise closeable, one unmet runnable criterion whose command exits 0 → `epic close` → closes; flip the command to non-zero → `epic close` → blocked, the criterion among the blockers | spec:§6.4 |
| TC-CRIT-31 | `E-CRIT / unmet, runnable ($ prefix) × epic close gate` | char | cli | ACTIVE epic, runnable criterion; run a failing `epic close` and then a passing one → pin whether the gate's own run persists evidence or any `met` write | SS-53 |
| TC-CRIT-32 | `E-CRIT / unmet, attested × criteria met SEQ --evidence` | contract | cli | ACTIVE epic, unmet attested criterion → `criteria met SLUG SEQ --evidence E` → exit 0, `met = 1`, evidence stored | spec:§5.4, §6.2 |
| TC-CRIT-33 | `E-CRIT / unmet, attested × criteria check — the criterion passes` | contract | cli | unmet attested criterion whose text would exit 0 if run → `criteria check SLUG` → not executed and nothing recorded: `check` executes only `$ `-prefixed criteria | spec:§6.2 |
| TC-CRIT-34 | `E-CRIT / unmet, attested × criteria check — the criterion fails` | contract | cli | unmet attested criterion whose text would exit non-zero if run → `criteria check SLUG` → not executed, no evidence written, no failure counted | spec:§6.2 |
| TC-CRIT-35 | `E-CRIT / unmet, attested × epic close gate` | contract | cli | ACTIVE epic otherwise closeable, one attested criterion at `met = 0` → `epic close` → blocked: condition (3) requires `met = 1` for every non-runnable criterion | spec:§6.4 |
| TC-CRIT-36 | `E-CRIT / met, runnable × criteria met SEQ --evidence` | contract | cli | runnable criterion already at `met = 1` → `criteria met SLUG SEQ --evidence E2` → exit 1, row unchanged | spec:§6.2 |
| TC-CRIT-37 | `E-CRIT / met, runnable × criteria check — the criterion passes` | contract | cli | runnable criterion at `met = 1`, command exits 0 → `criteria check SLUG` → stays met, `evidence` rewritten with the new pass and timestamp | spec:§6.2 |
| TC-CRIT-38 | `E-CRIT / met, runnable × criteria check — the criterion fails` | contract | cli | runnable criterion at `met = 1`, command now exits non-zero → `criteria check SLUG` → `met` `1→0`, the failing run and its timestamp recorded as evidence, exit 1 | spec:§6.2 |
| TC-CRIT-39 | `E-CRIT / met, runnable × epic close gate` | contract | cli | ACTIVE epic otherwise closeable, runnable criterion stored at `met = 1` whose command now fails → `epic close` → blocked: the stored value does not carry it through condition (3) | spec:§6.4 |
| TC-CRIT-40 | `E-CRIT / met, attested × criteria met SEQ --evidence` | char | cli | attested criterion already at `met = 1` with evidence E → `criteria met SLUG SEQ --evidence E2` → pin the outcome and whether the stored evidence is overwritten | SS-35 |
| TC-CRIT-41 | `E-CRIT / met, attested × criteria check — the criterion passes` | contract | cli | attested criterion at `met = 1`, text that would exit 0 → `criteria check SLUG` → not executed, evidence untouched | spec:§6.2 |
| TC-CRIT-42 | `E-CRIT / met, attested × criteria check — the criterion fails` | contract | cli | attested criterion at `met = 1`, text that would exit non-zero → `criteria check SLUG` → not executed, `met` stays 1 | spec:§6.2 |
| TC-CRIT-43 | `E-CRIT / met, attested × epic close gate` | contract | cli | ACTIVE epic otherwise closeable, attested criterion at `met = 1` with evidence → `epic close` → condition (3) satisfied by this criterion | spec:§6.4 |
| TC-CRIT-44 | `E-CRIT / any state, epic terminal × criteria met SEQ --evidence` | contract | cli | verb-closed epic, attested criterion at `met = 0` → `criteria met SLUG SEQ --evidence E` → `{"code":"terminal"}`, exit 1, row unchanged | spec:§6.4 |
| TC-CRIT-45 | `E-CRIT / any state, epic terminal × criteria met SEQ --evidence` | char | cli | terminal epic, **runnable** criterion → `criteria met SLUG SEQ --evidence E` → pin which of the two refusals speaks: the runnable-kind refusal or the terminal-epic guard | SS-57 |
| TC-CRIT-46 | `E-CRIT / any state, epic terminal × criteria check — the criterion passes` | contract | cli | terminal epic, runnable criterion whose command exits 0 → `criteria check SLUG` → runs, records nothing (`met`/`evidence` byte-identical after), prints that it did not | spec:§6.2 |
| TC-CRIT-47 | `E-CRIT / any state, epic terminal × criteria check — the criterion fails` | contract | cli | terminal epic, runnable criterion whose command exits non-zero → `criteria check SLUG` → runs, records nothing, prints that it did not, and still exits 1 | spec:§6.2 |
| TC-CRIT-48 | `E-CRIT / any state, epic terminal × epic close gate` | contract | cli | CLOSED epic, and a DISSOLVED epic, each holding an unmet runnable criterion → `epic close` → exit 1 before any condition-(3) run; the criterion's `met` and `evidence` unchanged | spec:§6.2, §6.4, SS-14 |

**`criteria check`'s run contract, threat model and the no-runnable-criterion
case** — the list declared beneath the reference §5.2.1's table.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-CRIT-49 | `E-CRIT / criteria check run contract: cwd` | contract | cli | criterion whose command reads a path relative to the repository root; invoke from a subdirectory → `criteria check SLUG` → passes: cwd is the repo root | spec:§6.2 |
| TC-CRIT-50 | `E-CRIT / criteria check run contract: env` | contract | cli | an exported environment variable in the caller's environment; criterion whose command asserts it → `criteria check SLUG` → passes: the environment is inherited | spec:§6.2 |
| TC-CRIT-51 | `E-CRIT / criteria check run contract: timeout` | contract | cli | criterion whose command never exits → `criteria check SLUG` → the command is cut off by the per-command timeout and the criterion is recorded as failed, exit 1 (the timeout's value is not asserted) | spec:§6.2 |
| TC-CRIT-52 | `E-CRIT / criteria check run contract: first failure` | contract | cli | epic with a failing runnable criterion at `seq` 1 and a second runnable criterion whose command writes a marker file → `criteria check SLUG` → marker absent: the second is never executed | spec:§6.2 |
| TC-CRIT-53 | `E-CRIT / criteria check run contract: exit code` | contract | cli | epic with one failing runnable criterion → `criteria check SLUG` → exit 1 | spec:§6.2 |
| TC-CRIT-54 | `E-CRIT / criteria check threat model` | contract | cli | criterion text `$ <command writing a file outside .selftracked>` → `criteria check SLUG` → the command runs with the caller's privileges and its effect is visible: the verb claims no containment | spec:§6.2, adr:0001 |
| TC-CRIT-55 | `E-CRIT / criteria check, no runnable criterion` | char | cli | epic holding only attested criteria, and an epic holding none at all → `criteria check SLUG` → pin the output and the exit code in both | SS-13 |

**The reference §5.2.2 — observation.**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-CRIT-56 | `E-CRIT / observation: epic show` | contract | cli | epic with one runnable and one attested criterion, one met → `epic show SLUG` → both criteria appear with their `met` state and evidence | spec:§6.2 |
| TC-CRIT-57 | `E-CRIT / observation: criteria check output` | contract | cli | epic with two runnable criteria, the first passing → `criteria check SLUG` → the output reports the pass/fail outcome of each criterion it reached | spec:§6.2 |
| TC-CRIT-58 | `E-CRIT / observation: prime.criteria_unmet` | contract | cli | ACTIVE epic with two unmet criteria carrying distinctive text → `prime` → `epics_active[].criteria_unmet` is the count 2 and no criterion text appears anywhere in the payload | spec:§11.1 |
| TC-CRIT-59 | `E-CRIT / observation: prime.criteria_unmet scope` | contract | cli | PAUSED and BACKLOG epics with unmet criteria → `prime` → their list entries carry slugs only, no `criteria_unmet` field | spec:§11.1 |

**The correction door** — `criteria edit SLUG SEQ --text|--criterion T`,
added by the amendment `a-criterion-can-be-corrected` (task #65). Every row
asserts the **stored** row after the call and not only the exit code: a
correction verb whose refusal fires after the UPDATE would be the defect in
its own repair.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-CRIT-60 | `E-CRIT / correction: the motivating case` | contract | cli | ACTIVE epic, two stories DONE with commits and gates, one runnable criterion holding a typo → `epic close` blocked naming criterion 1 → `criteria edit SLUG 1 --text '$ <a command that passes>'` → exit 0 → the same `epic close` → exit 0. The red-then-green proof of the premise: before the door, this epic was permanently uncloseable | spec:§6.2, §6.4, #65 |
| TC-CRIT-61 | `E-CRIT / correction: met and evidence reset (attested)` | contract | cli | attested criterion at `met = 1` with evidence → `criteria edit` → the stored row reads `met = 0`, `evidence = ''` | spec:§6.2, #65 |
| TC-CRIT-62 | `E-CRIT / correction: met and evidence reset (runnable)` | contract | cli | runnable criterion whose `criteria check` recorded a `PASS` line → `criteria edit` → the same two columns cleared, asserted on the stored row and not on the printed line | spec:§6.2, #65 |
| TC-CRIT-63 | `E-CRIT / correction: the event, plain shape` | contract | cli | criterion at `met = 0` with empty evidence → `criteria edit` → exactly one new `criteria` events row on the epic, detail `edit N: old→new` | spec:§5.9, §6.2, #65 |
| TC-CRIT-64 | `E-CRIT / correction: the event names a destroyed attestation` | contract | cli | criterion at `met = 1` → `criteria edit` → detail `edit N (was met; evidence cleared): old→new` — the parenthesis is the only trace the destroyed attestation leaves | spec:§5.9, §6.2, #65 |
| TC-CRIT-65 | `E-CRIT / correction: the event names a cleared evidence line` | contract | cli | criterion at `met = 0` holding a recorded `FAIL` line → `criteria edit` → detail `edit N (evidence cleared): old→new` | spec:§5.9, §6.2, #65 |
| TC-CRIT-66 | `E-CRIT / correction: both operands bounded` | contract | unit | old and new texts each longer than the 40-rune edit bound → `criteria edit` → both operands clipped with the `…` marker, the expectation built by an INDEPENDENT oracle rather than by calling the bounding function under test; the stored row keeps the full new value | spec:§5.9, §11.1, #65 |
| TC-CRIT-67 | `E-CRIT / correction × epic terminal (verb-closed)` | contract | cli | epic closed by this tracker's `epic close` → `criteria edit` → `{"code":"terminal"}`, exit 1, the criterion row byte-identical after | spec:§6.4, #65 |
| TC-CRIT-68 | `E-CRIT / correction × epic terminal (import-closed)` | contract | cli | epic that arrived CLOSED through `import` → `criteria edit` → `{"code":"terminal"}`, exit 1, row unchanged: this door does not take `refuseTerminalEpicExcept`'s provenance carve-out | spec:§6.4, #65 |
| TC-CRIT-69 | `E-CRIT / correction × epic terminal (DISSOLVED)` | contract | cli | DISSOLVED epic → `criteria edit` → `{"code":"terminal"}`, exit 1, row unchanged | spec:§6.4, #65 |
| TC-CRIT-70 | `E-CRIT / correction: unknown seq` | contract | cli | ACTIVE epic, no criterion at that `seq` → `criteria edit SLUG 9 --text T` → `{"code":"not-found"}`, exit 1, no row anywhere changed | spec:§6.1, §6.2, #65 |
| TC-CRIT-71 | `E-CRIT / correction: unknown slug` | contract | cli | no epic by that slug → `criteria edit` → `{"code":"not-found"}`, exit 1: the guard resolves the slug first rather than passing silently | spec:§6.1, §6.2, #65 |
| TC-CRIT-72 | `E-CRIT / correction: non-integer seq` | contract | cli | `criteria edit SLUG one --text T` → `{"code":"usage"}`, exit 1, the token bounded — `criteria met`'s precedent verbatim | spec:§6.1, §6.2, #65 |
| TC-CRIT-73 | `E-CRIT / correction: the both-flags refusal` | contract | cli | `criteria edit SLUG N --text A --criterion B` → `{"code":"usage"}`, exit 1, nothing written, the message naming this door and both spellings | spec:§6.2, #65 |
| TC-CRIT-74 | `E-CRIT / correction: the both-flags boundary` | contract | cli | `criteria edit SLUG N --text A --criterion A` → the refusal does **not** fire and the edit lands: the stated condition is *different* values | spec:§6.2, #65 |
| TC-CRIT-75 | `E-CRIT / correction: blank text` | contract | cli | neither text flag given, and a whitespace-only value → `{"code":"usage"}`, exit 1, the message naming **both** spellings, the stored criterion unchanged | spec:§6.2, #65 |
| TC-CRIT-76 | `E-CRIT / correction: invalid UTF-8` | contract | cli | replacement value carrying an invalid UTF-8 sequence → `{"code":"invalid-utf8"}`, exit 1, the message naming the byte offset and the flag spelling the caller used and quoting none of the bytes; the derived pair byte-identical after | spec:§8.1, §6.2, #65 |
| TC-CRIT-77 | `E-CRIT / correction: control character` | contract | cli | replacement value carrying a C0 control character → `{"code":"control-chars"}`, exit 1, the rune rendered `0x%02x` and never raw, the flag spelling named, the stored criterion unchanged | spec:§8.1, §6.2, #65 |
| TC-CRIT-78 | `E-CRIT / correction: the bare runnable-prefix bypass test` | contract | cli | replacement value `$ `, and `$ ` followed by whitespace only → `{"code":"usage"}`, exit 1: the runnable-names-a-command gate refuses here exactly as it refuses at `criteria add`, so the correction door is not a bypass of a gate the creation door holds | spec:§5.4, §6.2, #65 |
| TC-CRIT-79 | `E-CRIT / correction: no-change` | contract | cli | replacement text equal to the stored text → `{"code":"no-change"}`, exit 1, **and `met`/`evidence` unchanged** — the second assertion is the one that matters, the refusal existing to protect them | spec:§6.2, #65 |
| TC-CRIT-80 | `E-CRIT / correction: kind flip, attested → runnable` | contract | cli | attested criterion edited into `$ <command>` → `criteria check` now executes it and `criteria met` refuses it as runnable: the post-edit classification asserted through the other verbs' behaviour, kind having no column | spec:§5.4, §6.2, #65 |
| TC-CRIT-81 | `E-CRIT / correction: kind flip, runnable → attested` | contract | cli | runnable criterion edited into attested prose → `criteria met` accepts it and `criteria check` no longer executes it; this is the repair for a bare-`$ ` row seated by `import` or `load`, which is otherwise unsettleable | spec:§5.4, §6.2, §10, #65 |
| TC-CRIT-82 | `E-CRIT / correction: --json success shape` | contract | cli | `criteria edit … --json` → stdout parses as ONE document carrying exactly `epic`, `seq`, `action` and `met`, nothing beside it, its keys carrying what the text line says and agreeing with the stored row | spec:§6.1, #65 |
| TC-CRIT-83 | `E-CRIT / correction: the registry sweep still passes` | contract | unit | the registry-walking `--json` sweep run with a fourth `criteria` sub registered → it still passes; it asserts flag PRESENCE and never document content, which is why TC-CRIT-82 exists beside it | spec:§6.1, #65 |
| TC-CRIT-84 | `E-CRIT / correction: criterion text carrying no text` (amendment `blank-text-names-its-invisible-set`); the `criteria add --text`/`--criterion` and `criteria edit` doors | contract | cli | `criteria edit epic:SLUG N --text <one zero-width space>` and the same value at `criteria add` → both refuse `usage` at exit 1 with the door's EXISTING message, unchanged in wording and naming no rune, and the tracked `dump.sql`/`STATE.md` pair is byte-identical across the refusal — the row that keeps this door from stating a narrower rule than the predicate behind it, its blank case having been whitespace-only until §6.1's invisible set widened it. The value is built from an ESCAPED literal, never pasted. The bounds in the same case: `--text "a"` followed by a zero-width space still writes at exit 0 and stores the value VERBATIM, invisible rune included (this rule admits, it never edits), and `epic_criteria`'s `CHECK (criterion <> '')` is asserted as the WEAKER guard it remains — a raw INSERT of an invisible-only criterion still passes it, the schema being unedited by this amendment | spec:§6.1, spec:§5.4, spec:§6.2, #173 |
| TC-CRIT-85 | `E-CRIT / met=0, runnable ($ prefix) x criteria check — the command prints a control byte` (amendment `the-evidence-sink-normalizes-what-it-captures`); the `criteria check` evidence sink | contract | unit | a runnable criterion whose command is `printf 'ok\001\n'; exit 1` -> `criteria check` records evidence whose CAPTURED LINE is `ok` plus **exactly one** U+FFFD, where the byte was. One, not two: the command's trailing newline is consumed by the raw split before the normalizer runs, which is why the split reads raw bytes and the normalizer runs on the SELECTED LINE and never on the whole capture. Nothing else moves — the verdict is still FAIL, the exit code is still 1, `met` is unchanged, and the criterion does not fail for what its command printed. The assertion that matters beyond the content: the assembled evidence passes the write-time gate (`validateText`), so `verify` reports **no R17 finding** and the tracked `dump.sql` decodes as UTF-8, where today the raw `0x01` is stored and R17 goes red with a message saying no verb wrote the value. The byte is built from an ESCAPED literal, never pasted | `#193`, `spec:§8.1`, `spec:§6.2` |
| TC-CRIT-86 | `E-CRIT / met=0, runnable ($ prefix) x criteria check — the command prints an invalid sequence` (same amendment); the same sink | contract | unit | a runnable criterion whose command is `printf 'bad\377\n'; exit 1` -> the captured line is `bad` plus **exactly one** U+FFFD, the verdict and exit code unchanged, and the tracked `dump.sql` DECODES as UTF-8 — the half that broke the artifact the whole section 8 contract is about, the serializer copying column bytes rather than transcoding them. `validateText` passes over the assembled value and `verify` reports no R17 finding. A lawfully encoded U+FFFD arriving in the output is NOT rewritten and is not mistaken for an invalid sequence, the distinction `InvalidUTF8String` draws by decoded width. Escaped literals throughout | `#193`, `spec:§8.1`, `spec:§6.2` |
| TC-CRIT-87 | `E-CRIT / met=0, runnable ($ prefix) x criteria check — a capture with no newline` (same amendment); the clip at the evidence sink | contract | unit | the straddling shape measured on the defect: a criterion whose command prints `a` followed by 61 U+00E9 runes and **no newline** — 123 bytes, perfectly valid UTF-8, not one control byte — which the pre-amendment raw 120-BYTE cut split INSIDE the 61st rune, leaving evidence that did not decode and an R17 finding manufactured out of clean input. Now the bound is counted in RUNES: 62 runes is inside it, so the value is stored WHOLE and the dump decodes. Past the bound the cut still happens and is rune-safe and MARKED: 130 U+00E9 runes with no newline -> 120 runes plus `ClipMark`, ending on a rune boundary. This is `TC-REG-13`'s class at the one clip site that did not go through `textrules.Clip`; the two consequences the row also pins are that the unit moved from bytes to runes and that a clipped line now carries a visible marker | `#193`, `#107`, `spec:§8.1`, `spec:§11.1` |
| TC-CRIT-88 | `E-CRIT / met=0, runnable ($ prefix) x criteria check — an invisible rune in the output` (same amendment); the deliberate NON-widening | contract | unit | a runnable criterion whose command prints a zero-width space (`printf 'z\342\200\213y\n'; exit 1`) -> the captured line is stored **VERBATIM**, invisible rune included, and is NOT replaced. The sink's set is section 8.1's write-time gate's set by construction — invalid UTF-8, and C0 plus DEL — and section 6.1's invisible set is a **flag-door** rule that gate has never carried (amendment `blank-text-names-its-invisible-set`); a sink enforcing a stricter rule than the gate it mirrors is exactly the drift the post-normalization `validateText` assertion exists to prevent. The row exists so a later reader does not read the omission as an oversight. Bidi and format runes pass through on the same ground, their RENDERING being tasks #183 and #198 and not this change. Escaped literal, never pasted | `#193`, `spec:§8.1`, `spec:§6.1` |
| TC-CRIT-89 | E-CRIT / `criteria check` — site 14, the per-criterion line, and `epic close`'s condition-(3) report, its second reader | contract | cli | a criterion whose own text carries `U+202E` — lawful at `criteria add`, one visible rune making the whole value text — is executed, and the composed `criterion N: PASS …` line renders `\u{202E}` escaped, WHILE the stored `epic_criteria.evidence` in the regenerated dump carries the rune VERBATIM: the sink renders, it does not normalize, which is what keeps the boundary with #193 visible. `epic close` prints the same per-criterion lines as its condition-(3) report on a successful close, through the same composition, and escapes them the same way. The planted rune is §6.1's half of the set and not a control byte, and that is forced rather than chosen — since `the-evidence-sink-normalizes-what-it-captures` landed, the assembled evidence is asserted against §8.1's gate before it is written, so no C0 byte can be STORED on this path at all; a `load`-seated control byte reaches the same line through the same wrapper | `#198`, `#193`, `spec:§11.1`, `spec:§6.2` |
| TC-CRIT-90 | `#292` — E-CRIT / `criteria met --commits` × the shape gate | contract | cli | on owner-attested criteria, `--commits` given each of §5.7's three forms (`<sha>`, `<sha>..<sha>`, `legacy: <why>`) → exit 0 and the value stored in `epic_criteria.commits`; the flag omitted → the met lands and the column stays empty; a fourth shape → `usage`, exit 1, `checkCommitsShape`'s own message naming the three forms, the tracked dump byte-unchanged; no git resolution at write time | `spec:§6.2`, `spec:§5.7`, `#292` |
| TC-CRIT-91 | `#292` — E-CRIT / `criteria met` × the `criteria` event | contract | cli | `criteria met … --commits C` → the event detail reads `met N: <evidence>; commits: C`, the value bounded per §5.9; a `met` without the flag → the detail ends at the evidence, with no `commits:` suffix | `spec:§6.2`, `spec:§5.9`, `#292` |
| TC-CRIT-92 | `#292` — E-CRIT / `criteria edit` × a criterion carrying commits | contract | cli | a criterion met with `--commits` → `criteria edit … --text T2` → `met` 0 and `evidence` and `commits` both empty from the same statement, the success line still `criterion N edited; met and evidence cleared` | `spec:§6.2`, `#292` |
| TC-CRIT-93 | `#292` — E-CRIT / `criteria check` × a criterion carrying commits | contract | cli | a criterion met with `--commits`, then `criteria check` over its epic (which runs a runnable sibling) → the stored `commits` value stands unchanged: `check` records a verdict its own subprocess produced and writes no commit column | `spec:§6.2`, `#292` |


### 3.3 TC-STORY — E-STORY (the reference §5.3)

The story machine has six states — PLANNED, READY, BLOCKED, IN-PROGRESS,
DONE, DISSOLVED — and the reference §5.3.1 adds a seventh row keyed on the
**epic's** terminality, so the terminal-epic guard is a cell rather than a
condition repeated in every cell above it. The event columns are `story
ready`, `story start`, `story block --reason`, `story unblock
--resolution`, `story done --commits --gate`, `story dissolve --why` and
the `epic dissolve` cascade; every cell above the last row assumes a
non-terminal epic. Three declared beneath-table lists ride the table and
are covered as cells are (the reference §2): the events-row mapping, the
`unblock --resolution` authoring contract, and the revision-2 layering
note. **P3 partitions used below**: the story-id domain `S[0-9]*` splits
into {matching with digits, matching with zero digits, non-matching,
`V-`-reserved}; `title` into {empty, non-empty}; `status` into {the six
declared values, a seventh}; the `edit` flag set into the two flags
naming a `stories` column (`--title`, `--dod`)
and the flags naming none; the terminal-epic column into its three
declared provenances (CLOSED by verb, CLOSED by import, DISSOLVED).
**P7 note**: `SS-2` is cited by five distinct `self` cells, one per verb,
and each cell keeps its own `char` case under P1 — the pinned behaviour is
per-verb, not one fact.

**A — Creation, identity and value domains.**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-STORY-01 | E-STORY / Creation × `story add SLUG --title T` | contract | cli | ACTIVE epic → `story add SLUG --title T` → exit 0, story row at PLANNED by schema default, no worklog row | spec:§5.7, §6.2 |
| TC-STORY-02 | E-STORY / Creation × S-id allocation | char | cli | epic already holding S1 and S2 → `story add` (the verb takes no S-id) → pin the allocated id | SS-10 |
| TC-STORY-03 | E-STORY / Creation × bulk producers | contract | cli | corpus declaring one PLANNED and one DONE story → `import` → both rows created in the declared statuses, terminal included; the producer contract, incl. materializing a story row for every S-id the worklog references with `V-` rows exempt, is the reference §10's | spec:§10, this reference §10 |
| TC-STORY-04 | E-STORY / Attributes × `id` CHECK `S[0-9]*` | contract | unit | insert story id `S1` → accepted; `X1` → CHECK abort, exit 1 | spec:§4 |
| TC-STORY-05 | E-STORY / Attributes × `id` CHECK, zero-digit boundary | contract | unit | insert story id `S` (pattern admits zero digits) → accepted, pinning the declared edge on the permissive side | spec:§4 |
| TC-STORY-06 | E-STORY / Identity × `V-` reservation | contract | unit | insert story id `V-1` → refused; `V-<number>` is reserved for post-close validation worklog rows and is never a story id | spec:§4, §5.7 |
| TC-STORY-07 | E-STORY / Attributes × `title` non-empty CHECK | contract | unit | `title=''` → CHECK abort, exit 1; `title='x'` → accepted (both sides of the declared edge) | spec:§5.7 |
| TC-STORY-08 | E-STORY / Attributes × `status` vocabulary | contract | unit | each of the six declared statuses inserts; a seventh value → CHECK abort, exit 1 | spec:§5.7 |
| TC-STORY-09 | E-STORY / Identity × reference grammar | contract | cli | `show epic:SLUG/SID` resolves the story, while `story ready epic:SLUG/S1` — the combined form where the verbs take the split positional pair — is a malformed invocation the dispatcher refuses, exit 2 | spec:§4, §6.2 |
| TC-STORY-10 | E-STORY / Invariant (a) × `wip_one_per_epic` | contract | unit | epic holding an IN-PROGRESS story → raw UPDATE setting a second story IN-PROGRESS → partial-unique-index abort, exit 1; the index binds any process, not only the verb path | spec:§2, §5.7 |
| TC-STORY-11 | E-STORY / Publication note (§14) | contract | cli | story with `--dod` set → `dump` then `state` → the value appears verbatim in `dump.sql` and `STATE.md`; schema v3 dropped `consumes`/`produces` (amendment `stories-link-their-artifacts`), so `dod` is the story's one stored prose field left to publish | spec:§14 |

**B — the reference §5.3.1 lifecycle transition table.** One case per cell;
cells declaring more than one outcome (READY × `start`, the terminal-epic
row's last two columns) carry one case per declared branch.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-STORY-12 | E-STORY / PLANNED × `story ready` | contract | cli | PLANNED story → `story ready` → exit 0, status READY, and no worklog row appended — no worklog state exists for this transition | spec:§5, §5.7, §6.2 |
| TC-STORY-13 | E-STORY / PLANNED × `story start` | contract | cli | PLANNED story → `story start` → exit 1 at the verb (`start` requires READY), status unchanged, no worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-14 | E-STORY / PLANNED × `story block --reason` | contract | cli | PLANNED story → `story block --reason R` → exit 0, status BLOCKED, a BLOCKED-ON-OWNER worklog row with R in `note`, and a `story` events row carrying R | spec:§5, §5.7, §6.2 |
| TC-STORY-15 | E-STORY / PLANNED × `story unblock --resolution` | char | cli | PLANNED story (matrix permits PLANNED→READY) → `story unblock --resolution X` → pin whether the verb refuses and with what code | SS-6 |
| TC-STORY-16 | E-STORY / PLANNED × `story done --commits --gate` | contract | cli | PLANNED story → `story done --commits C --gate G` → exit 1, `wrong-state`, status unchanged, no worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-17 | E-STORY / PLANNED × `story dissolve --why` | contract | cli | PLANNED story → `story dissolve --why W` → exit 0, status DISSOLVED, one DISSOLVED worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-18 | E-STORY / PLANNED × `story dissolve --why` (flag destination) | char | unit | the same call → pin which column receives `--why`'s text, `stories` declaring no reason column but `blocked` | SS-52 |
| TC-STORY-19 | E-STORY / PLANNED × `epic dissolve` cascade | contract | cli | ACTIVE epic with a PLANNED story → `epic dissolve` → story DISSOLVED plus a DISSOLVED worklog row, in the same transaction as the epic's own write | spec:§5, §5.7, §6.2 |
| TC-STORY-20 | E-STORY / READY × `story ready` | char | cli | READY story → `story ready` → pin the verb's handling of the status self-edge the matrix permits (no-op, refusal, or rewrite plus events row) | SS-2 |
| TC-STORY-21 | E-STORY / READY × `story start` (success branch) | contract | cli | READY story, `blocked` empty, epic's WIP slot free → `story start` → exit 0, IN-PROGRESS plus an IN-PROGRESS worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-22 | E-STORY / READY × `story start` (WIP branch) | contract | cli | another story already IN-PROGRESS in the same epic → `story start` → exit 1, JSON code `wip`, message naming the story that holds the slot (topic asserted, not §6.3's wording) | spec:§5.7, §6.2, §6.3 |
| TC-STORY-23 | E-STORY / READY × `story start` (CHECK branch) | contract | unit | READY story with non-empty `blocked` → `story start` → exit 1; a READY story with a non-empty `blocked` cannot be represented as IN-PROGRESS at all, CHECK `NOT (status = 'IN-PROGRESS' AND blocked <> '')` | spec:§5, §5.7 |
| TC-STORY-24 | E-STORY / READY × `story start` (layer precedence) | char | cli | the same setup → pin which layer speaks first, the verb's DoR test or the CHECK, by the code and message the caller sees | SS-57 |
| TC-STORY-25 | E-STORY / READY × `story start` (abort message shape) | char | cli | the same setup, CHECK path reached → pin the recorded abort verbatim: `constraint failed: CHECK constraint failed: NOT (status = 'IN-PROGRESS' AND blocked <> '') (275)`, JSON code `constraint`, exit 1 — no section states a shape, the reference records this one | SS-26, audit:second-pass §3 |
| TC-STORY-26 | E-STORY / READY × `story start` (branch reachability) | char | unit | attempt to reach a READY story whose `blocked` is non-empty through verbs → pin whether the field may be non-empty outside BLOCKED at all | SS-32 |
| TC-STORY-27 | E-STORY / READY × `story block --reason` | contract | cli | READY story → `story block --reason R` → exit 0, BLOCKED, a BLOCKED-ON-OWNER worklog row, a `story` events row | spec:§5, §5.7, §6.2 |
| TC-STORY-28 | E-STORY / READY × `story unblock --resolution` | char | cli | READY story (matrix self-edge) → `story unblock --resolution X` → pin whether the verb refuses | SS-6 |
| TC-STORY-29 | E-STORY / READY × `story done --commits --gate` | contract | cli | READY story → `story done --commits C --gate G` → exit 1, `wrong-state`, status unchanged, no worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-30 | E-STORY / READY × `story dissolve --why` | contract | cli | READY story → `story dissolve --why W` → exit 0, DISSOLVED plus a DISSOLVED worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-31 | E-STORY / READY × `epic dissolve` cascade | contract | cli | ACTIVE epic with a READY story → `epic dissolve` → story DISSOLVED plus a DISSOLVED worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-32 | E-STORY / BLOCKED × `story ready` | char | cli | BLOCKED story (matrix permits BLOCKED→READY, the edge this reference assigns to `unblock`) → `story ready` → pin whether the verb refuses | SS-4 |
| TC-STORY-33 | E-STORY / BLOCKED × `story start` | contract | unit | BLOCKED story → `story start` → exit 1, transition-matrix abort `illegal story transition BLOCKED -> IN-PROGRESS`; DoR also fails while `blocked` is non-empty | spec:§5, §5.7, §6.2 |
| TC-STORY-34 | E-STORY / BLOCKED × `story block --reason` | char | cli | BLOCKED story → `story block --reason R2` → pin the verb's handling of the self-edge the matrix permits | SS-2 |
| TC-STORY-35 | E-STORY / BLOCKED × `story unblock --resolution` | contract | cli | BLOCKED story → `story unblock --resolution X` → exit 0, READY, X recorded verbatim in the same transaction's `story` events row, and **no** worklog row appended | spec:§5, §5.7, §6.2 |
| TC-STORY-36 | E-STORY / BLOCKED × `story unblock --resolution` (`blocked` field) | char | unit | the same call → pin whether `stories.blocked` is cleared or only the status moves | SS-5 |
| TC-STORY-37 | E-STORY / BLOCKED × `story done --commits --gate` | contract | cli | BLOCKED story → `story done --commits C --gate G` → exit 1, `wrong-state`, no status change, no worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-38 | E-STORY / BLOCKED × `story dissolve --why` | contract | cli | BLOCKED story → `story dissolve --why W` → exit 0, DISSOLVED plus a DISSOLVED worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-39 | E-STORY / BLOCKED × `epic dissolve` cascade | contract | cli | ACTIVE epic with a BLOCKED story → `epic dissolve` → story DISSOLVED plus a DISSOLVED worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-40 | E-STORY / IN-PROGRESS × `story ready` | contract | cli | IN-PROGRESS story → `story ready` → exit 1, `wrong-state`; there is no un-start edge in the matrix behind it either | spec:§5, §5.7, §6.2 |
| TC-STORY-41 | E-STORY / IN-PROGRESS × `story start` | char | cli | IN-PROGRESS story → `story start` (its own slot) → pin the observed refusal: the verb's WIP pre-query does not exclude the target story, so the story "blocks" its own restart, code `wip` naming itself | audit:first-pass §2.3 (B-2), SS-2 |
| TC-STORY-42 | E-STORY / IN-PROGRESS × `story block --reason` | contract | cli | IN-PROGRESS story → `story block --reason R` → exit 0, BLOCKED, BLOCKED-ON-OWNER row, `story` event, and the epic's WIP slot freed — a second story can then `start` | spec:§5, §5.7, §6.2, §11.3 |
| TC-STORY-43 | E-STORY / IN-PROGRESS × `story unblock --resolution` | contract | cli | IN-PROGRESS story → `story unblock --resolution X` → exit 1, `wrong-state`; IN-PROGRESS→READY is absent from the matrix behind it | spec:§5, §5.7, §6.2 |
| TC-STORY-44 | E-STORY / IN-PROGRESS × `story done --commits --gate` | contract | cli | IN-PROGRESS story → `story done --commits C --gate G` → exit 0, DONE plus a DONE worklog row carrying `commits` | spec:§5, §5.7, §6.2 |
| TC-STORY-45 | E-STORY / IN-PROGRESS × `story done` (transaction shape) | contract | unit | `story done` whose worklog INSERT aborts (contiguity gate armed) → nothing persists: status still IN-PROGRESS, no worklog row, no events row — no non-atomic path exists | spec:§5.7, §6.2, §11.3 |
| TC-STORY-46 | E-STORY / IN-PROGRESS × `story done` (`--review` optional) | contract | cli | `story done --commits C --gate G` with `--review` omitted → exit 0, DONE row written with an empty `review` | spec:§6.2 |
| TC-STORY-47 | E-STORY / IN-PROGRESS × `story done` (verb-level source rule) | char | cli | compare `story done` refusals across PLANNED, READY, BLOCKED and DISSOLVED → pin whether a verb-level IN-PROGRESS requirement exists at all, nothing in the IN-PROGRESS row turning on it | SS-24 |
| TC-STORY-48 | E-STORY / IN-PROGRESS × `story dissolve --why` | contract | cli | IN-PROGRESS story → `story dissolve --why W` → exit 0, DISSOLVED plus a DISSOLVED worklog row | spec:§5, §5.7, §6.2 |
| TC-STORY-49 | E-STORY / IN-PROGRESS × `epic dissolve` cascade | contract | cli | ACTIVE epic with an IN-PROGRESS story → `epic dissolve` → exit 1 at the verb, close-grade precondition; nothing persisted for epic or story | spec:§5, §5.7, §6.2, §11.3 |
| TC-STORY-50 | E-STORY / DONE × `story ready` | contract | cli | DONE story → `story ready` → exit 1, `wrong-state`; DONE→READY absent from the matrix behind it | spec:§5, §6.2 |
| TC-STORY-51 | E-STORY / DONE × `story start` | contract | unit | DONE story → `story start` → exit 1, transition-matrix abort `illegal story transition DONE -> IN-PROGRESS` | spec:§5, §6.2 |
| TC-STORY-52 | E-STORY / DONE × `story block --reason` | contract | cli | DONE story → `story block --reason R` → exit 1, `wrong-state`; DONE→BLOCKED absent from the matrix behind it | spec:§5, §6.2 |
| TC-STORY-53 | E-STORY / DONE × `story unblock --resolution` | contract | cli | DONE story → `story unblock --resolution X` → exit 1, `wrong-state` | spec:§5, §6.2 |
| TC-STORY-54 | E-STORY / DONE × `story done --commits --gate` | char | cli | DONE story → `story done --commits C2 --gate G2` → pin the verb's handling of the permitted self-edge on the status column and the events row | SS-2 |
| TC-STORY-55 | E-STORY / DONE × `story done` (second worklog row) | char | unit | the same call → pin whether a **second** DONE worklog row is appended, and whether R6, which counts DONE rows in both directions, then reports | SS-56 |
| TC-STORY-56 | E-STORY / DONE × `story dissolve --why` | contract | cli | DONE story → `story dissolve --why W` → exit 1, `wrong-state`; DONE→DISSOLVED absent from the matrix behind it | spec:§5, §6.2 |
| TC-STORY-57 | E-STORY / DONE × `epic dissolve` cascade | contract | cli | ACTIVE epic with one DONE and one PLANNED story → `epic dissolve` → the PLANNED story cascades; the DONE story is untouched and gets no worklog row — the cascade covers PLANNED/READY/BLOCKED only | spec:§5, §6.2; audit:first-pass §2.3 |
| TC-STORY-58 | E-STORY / DISSOLVED × `story ready` | contract | cli | DISSOLVED story → `story ready` → exit 1, `wrong-state`, the matrix standing behind it | spec:§5, §6.2 |
| TC-STORY-59 | E-STORY / DISSOLVED × `story start` | contract | unit | DISSOLVED story → `story start` → exit 1, transition-matrix abort `illegal story transition DISSOLVED -> IN-PROGRESS` | spec:§5, §6.2 |
| TC-STORY-60 | E-STORY / DISSOLVED × `story block --reason` | contract | cli | DISSOLVED story → `story block --reason R` → exit 1, `wrong-state` | spec:§5, §6.2 |
| TC-STORY-61 | E-STORY / DISSOLVED × `story unblock --resolution` | contract | cli | DISSOLVED story → `story unblock --resolution X` → exit 1, `wrong-state` | spec:§5, §6.2 |
| TC-STORY-62 | E-STORY / DISSOLVED × `story done --commits --gate` | contract | cli | DISSOLVED story → `story done --commits C --gate G` → exit 1, `wrong-state` from the shared `sources` precheck; DISSOLVED→DONE absent from the matrix behind it | spec:§5, §6.2 |
| TC-STORY-63 | E-STORY / DISSOLVED × `story dissolve --why` | char | cli | DISSOLVED story → `story dissolve --why W2` → pin the verb's handling of the permitted self-edge | SS-2 |
| TC-STORY-64 | E-STORY / DISSOLVED × `epic dissolve` cascade | contract | cli | ACTIVE epic with one DISSOLVED and one READY story → `epic dissolve` → only the READY story cascades; the DISSOLVED story receives no further worklog row | spec:§5, §6.2; audit:first-pass §2.3 |
| TC-STORY-65 | E-STORY / any state, epic terminal × `story ready` | contract | cli | PLANNED story on a CLOSED epic → `story ready` → `{"error":{"code":"terminal"}}`, exit 1, nothing written | spec:§5, §6.4 |
| TC-STORY-66 | E-STORY / any state, epic terminal × `story start` | contract | cli | READY story on a CLOSED epic → `story start` → `{"error":{"code":"terminal"}}`, exit 1 | spec:§5, §6.4 |
| TC-STORY-67 | E-STORY / any state, epic terminal × `story block --reason` | contract | cli | READY story on a CLOSED epic → `story block --reason R` → `{"error":{"code":"terminal"}}`, exit 1, no worklog row | spec:§5, §6.4 |
| TC-STORY-68 | E-STORY / any state, epic terminal × `story unblock --resolution` | contract | cli | BLOCKED story on a CLOSED epic → `story unblock --resolution X` → `{"error":{"code":"terminal"}}`, exit 1 | spec:§5, §6.4 |
| TC-STORY-69 | E-STORY / any state, epic terminal × `story done --commits --gate` | contract | cli | story on a CLOSED epic → `story done --commits C --gate G` → `{"error":{"code":"terminal"}}`, exit 1, no worklog row | spec:§5, §6.4 |
| TC-STORY-70 | E-STORY / any state, epic terminal × `story dissolve --why` (verb-closed epic) | contract | cli | non-terminal story on an epic this tracker closed by verb → `story dissolve --why W` → exit 0, DISSOLVED plus a DISSOLVED worklog row — the named carve-out, close conditions (1) and (2) satisfied and (4)–(6) untouched | spec:§5, §6.4 |
| TC-STORY-71 | E-STORY / any state, epic terminal × `story dissolve --why` (DISSOLVED epic) | contract | cli | non-terminal story on a DISSOLVED epic → `story dissolve --why W` → `{"error":{"code":"terminal"}}`, exit 1 — the epic never passed this tracker's close gate | spec:§5, §6.4 |
| TC-STORY-72 | E-STORY / any state, epic terminal × `story dissolve --why` (import-CLOSED epic) | contract | cli | non-terminal story on an epic that arrived CLOSED through `import` → `story dissolve --why W` → `{"error":{"code":"terminal"}}`, exit 1 | spec:§5, §6.4 |
| TC-STORY-73 | E-STORY / any state, epic terminal × `epic dissolve` cascade (from CLOSED) | contract | cli | CLOSED epic holding a story → `epic dissolve` → the terminal precheck refuses ahead of the cascade, exit 1, nothing persisted. The route this row pinned before #127 — cascade first, `UPDATE epics` into the matrix, whole transaction rolled back — reached the same end state, so the assertion that separates them is the JSON code (`terminal`, not `constraint`) and not the state; re-pointed at the amended contract when #127 landed | spec:§5, §6.4 (rev 3.49), #127 |
| TC-STORY-74 | E-STORY / any state, epic terminal × `epic dissolve` cascade (from DISSOLVED) | contract | cli | DISSOLVED epic holding a previously cascaded story → `epic dissolve` again → refused `{"error":{"code":"terminal"}}`, exit 1: the self-edge the matrix permits no longer carries the verb, so no further DISSOLVED worklog row per re-cascaded story, no rewritten `status_note` and no further epic events row. What this row pinned before #127 was the amendment's motivating defect — the one durable post-terminal write with no layer behind it — and it is re-pointed at the amended contract | spec:§5, §6.4 (rev 3.49), #127 |
| TC-STORY-75 | E-STORY / any state, epic terminal × `epic dissolve` cascade | contract | cli | terminal epic (CLOSED or DISSOLVED) holding a story → `epic dissolve` → the precheck lands ahead of the cascade: `{"error":{"code":"terminal"}}`, exit 1, no worklog row appended in either case — both statuses driven in one fixture, uniformity being the contract: before the precheck one discarded the cascade and the other committed it, so a guard landing on one status alone would still look right from the other's end state | spec:§6.4 (rev 3.49), #127 |

**C — the three declared beneath-table lists (the reference §5.3.1).**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-STORY-76 | E-STORY / events-row mapping list | contract | cli | `story block --reason R` then `story unblock --resolution X` → two `events` rows with `event='story'`, `detail` carrying R and X respectively | spec:§5.9, §6.2 |
| TC-STORY-77 | E-STORY / events-row mapping list | char | cli | run `story ready`, `story start`, `story done` and `story dissolve` → pin which of the 19 `events.event` values each writes and what `detail` carries; only `block`/`unblock` are stated | SS-7 |
| TC-STORY-78 | E-STORY / events-row mapping list (atomicity) | contract | unit | `story block` whose events INSERT aborts → neither the status flip nor the worklog row persists: every write verb's mutation and its events row are one transaction, and the story-side pair sits inside it | spec:§6.1, §11.2 |
| TC-STORY-79 | E-STORY / `unblock --resolution` contract | contract | cli | BLOCKED story → `story unblock` with `--resolution` omitted → exit 1, verb-enforced only, the schema being unable to see flag text; status unchanged | spec:§6.2 |
| TC-STORY-80 | E-STORY / `unblock --resolution` contract | contract | cli | block raised by an owner question → `story unblock --resolution "PO: <verdict>"` → exit 0 and the events `detail` holds the literal `PO:` prefix verbatim, greppable, the token being locale-fixed | spec:§6.2 |
| TC-STORY-81 | E-STORY / `unblock --resolution` contract | contract | cli | block raised by an external dependency → `story unblock --resolution "<observed fact>"` with no prefix → exit 0; the prefix is an authoring discipline, not a verb gate | spec:§6.2 |
| TC-STORY-82 | E-STORY / layering note | char | cli | drive each of `story ready`, `block`, `unblock`, `done`, `dissolve` into an illegal source status → pin that the shared `sources` precheck answers — JSON `wrong-state`, a message naming the accepted statuses, exit 1 — and that `stories_transition` is never reached | audit:first-pass §2.3 (B-1, B-3–B-6), SS-57 |

**D — the reference §5.3.2, status-preserving `edit`.** Rows are the
story's status; the guard that decides every cell lives on the epic.
`--title` is the representative flag for the twelve cells; the other three
flags naming a `stories` column get their own class representatives.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-STORY-83 | this reference §5.3.2 / PLANNED × `edit`, epic non-terminal | contract | cli | PLANNED story, ACTIVE epic → `edit epic:SLUG/SID --title T2` → exit 0, field rewritten, old and new values logged, status still PLANNED | spec:§6.2, §6.4 |
| TC-STORY-84 | this reference §5.3.2 / READY × `edit`, epic non-terminal | contract | cli | READY story → `edit … --title T2` → exit 0, field rewritten, status still READY | spec:§6.2, §6.4 |
| TC-STORY-85 | this reference §5.3.2 / BLOCKED × `edit`, epic non-terminal | contract | cli | BLOCKED story → `edit … --title T2` → exit 0, status still BLOCKED and `blocked` untouched | spec:§6.2, §6.4 |
| TC-STORY-86 | this reference §5.3.2 / IN-PROGRESS × `edit`, epic non-terminal | contract | cli | IN-PROGRESS story → `edit … --title T2` → exit 0, status still IN-PROGRESS, WIP slot unaffected | spec:§6.2, §6.4 |
| TC-STORY-87 | this reference §5.3.2 / DONE × `edit`, epic non-terminal | char | cli | DONE story on an ACTIVE epic → `edit … --title T2` → pin whether the verb refuses on a terminal **story**; §6.4's guard is keyed to the epic and §6.2's `edit` row carries no story-status clause | SS-37 |
| TC-STORY-88 | this reference §5.3.2 / DISSOLVED × `edit`, epic non-terminal | char | cli | DISSOLVED story on an ACTIVE epic → `edit … --title T2` → pin the same question | SS-37 |
| TC-STORY-89 | this reference §5.3.2 / PLANNED × the same `edit`, epic terminal | contract | cli | PLANNED story on an epic CLOSED by verb → `edit … --title T2` → `{"error":{"code":"terminal"}}`, exit 1, field unchanged | spec:§6.2, §6.4 |
| TC-STORY-90 | this reference §5.3.2 / PLANNED × the same `edit`, epic terminal | contract | cli | the same call against the column's other two declared provenances — an epic CLOSED by `import`, and a DISSOLVED epic — refuses identically, exit 1 | spec:§6.2, §6.4 |
| TC-STORY-91 | this reference §5.3.2 / READY × the same `edit`, epic terminal | contract | cli | READY story on a terminal epic → `edit … --title T2` → `{"error":{"code":"terminal"}}`, exit 1 | spec:§6.2, §6.4 |
| TC-STORY-92 | this reference §5.3.2 / BLOCKED × the same `edit`, epic terminal | contract | cli | BLOCKED story on a terminal epic → `edit … --title T2` → `{"error":{"code":"terminal"}}`, exit 1 | spec:§6.2, §6.4 |
| TC-STORY-93 | this reference §5.3.2 / IN-PROGRESS × the same `edit`, epic terminal | contract | cli | IN-PROGRESS story on a terminal epic, a state reached only by `import` since `epic close` requires every story terminal and `epic dissolve` refuses while one is IN-PROGRESS → `edit … --title T2` → `{"error":{"code":"terminal"}}`, exit 1 | spec:§6.2, §6.4 |
| TC-STORY-94 | this reference §5.3.2 / DONE × the same `edit`, epic terminal | contract | cli | DONE story on a terminal epic → `edit … --title T2` → `{"error":{"code":"terminal"}}`, exit 1 | spec:§6.2, §6.4 |
| TC-STORY-95 | this reference §5.3.2 / DISSOLVED × the same `edit`, epic terminal | contract | cli | DISSOLVED story on a terminal epic → `edit … --title T2` → `{"error":{"code":"terminal"}}`, exit 1 | spec:§6.2, §6.4 |
| TC-STORY-96 | this reference §5.3.2 / flag set | contract | cli | READY story → `edit … --dod D2` → exit 0, `dod` rewritten, old and new logged, status untouched | spec:§6.2, §5.7 |
| TC-STORY-97 | this reference §5.3.2 / flag set | contract | cli | story → `edit … --consumes C2`, and separately `edit … --produces P2` → each `usage`, exit 1, the story's whole-foreign-set message (`do not apply to a story`), nothing written and status untouched: both columns left the schema in v3 (amendment `stories-link-their-artifacts`) and the two flags stay declared as that refusal (§6.2's `edit` row) | spec:§6.2, §5.7 |
| TC-STORY-99 | this reference §5.3.2 / flag set (flags naming no `stories` column) | char | cli | READY story → `edit epic:SLUG/SID --goal G`, then `--note N`, then `--epic E`, then `--detach` → pin each outcome; §6.2 states one `edit` row for every reference form and splits no flag set per entity type, while a story's epic is half its primary key | spec:§6.2, §5.7 |

**E — invariants and the reference §5.3.3 observation.**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-STORY-100 | E-STORY / Invariant (d) | contract | prop | drive a story through `start`, `block`, `unblock`, `done` in sequence → after every step the story's last worklog row is terminal exactly when the story is | spec:§5.7 |
| TC-STORY-101 | E-STORY / Invariant (e) | contract | unit | DONE story with no DONE worklog row carrying commits → R6 red; a DONE row with commits under a non-DONE story → R6 red; correction rows counted in neither direction | spec:§7 |
| TC-STORY-102 | this reference §5.3.3 / `show epic:SLUG/SID` | contract | cli | story with three worklog rows → `show epic:SLUG/SID` → the story renders with its episodes | spec:§6.2 |
| TC-STORY-103 | this reference §5.3.3 / `epic show SLUG` | contract | cli | epic with stories in four statuses → `epic show SLUG` → all four listed | spec:§6.2 |
| TC-STORY-104 | this reference §5.3.3 / `prime.epics_active[].stories` | contract | cli | ACTIVE epic with one DONE, one IN-PROGRESS, one PLANNED, one READY and one BLOCKED story → `prime` → `stories{done, in_progress, planned, ready[], blocked[]}` reports each in its own field | spec:§11.1 |
| TC-STORY-105 | this reference §5.3.3 / `prime.epics_active[].stories.planned` | contract | cli | an epic holding three PLANNED stories and an empty epic → `prime` → the two render differently, `planned` being part of the tally deliberately | spec:§11.1 |
| TC-STORY-106 | this reference §5.3.3 / `prime.sprint_goals[]` | contract | cli | one IN-PROGRESS story on an ACTIVE epic and one on a PAUSED epic → `prime` → both appear as `(epic, story, title)` tuples, the paused epic's in-flight work having this as its one window | spec:§11.1 |
| TC-STORY-107 | this reference §5.3.3 / `prime.sprint_goals[]` (cap boundary) | contract | cli | `prime_cap` IN-PROGRESS stories, then `prime_cap`+1 → `prime` → both render in full; `sprint_goals[]` is never capped | spec:§11.1 |
| TC-STORY-108 | this reference §5.3.3 / `prime.notices[]` | contract | cli | ACTIVE epic whose only stories are DONE and DISSOLVED → `prime` → one `no-workable-story` notice; add a PLANNED story → the notice is gone | spec:§11.1 |
| TC-STORY-109 | this reference §5.3.3 / R10(a) | contract | cli | the same epic → `verify` → R10(a) reports the condition and the exit code is unaffected, the rule being advisory | spec:§7 |
| TC-STORY-110 | this reference §5.3.3 / default listings | char | cli | epic holding a DISSOLVED story → `list`, `epic list`, `epic show SLUG` → pin whether the DISSOLVED story appears | SS-21 |
| TC-STORY-111 | E-STORY / Creation × the story-id ceiling | contract | unit | epic whose highest story number is already `S9223372036854775807` → `story add SLUG --title T` → exit 1, JSON code `ceiling`, and a composed message naming the epic, the saturated id, and that there is deliberately no big-integer story id; never the driver's account of `ddl.sql`'s `CHECK (id GLOB 'S[0-9]*')`, which the wrapped successor used to reach | spec:§4, §6.1 |
| TC-STORY-112 | E-STORY / Attributes × `id` inside §4's int64 ceiling | contract | unit | the shared id predicate against the schema's own `CHECK (id GLOB 'S[0-9]*')`, whose `*` constrains nothing after the first digit: `S1` and `S9223372036854775807` accepted; `S1x` and `S1.5` — both admitted by the GLOB — refused, with `S0`, `S9223372036854775808`, a longer run of digits, a bare `S`, `V-1` and the empty string | spec:§4 |
| TC-STORY-113 | E-STORY / `show <story-ref>` — sites 5, 6 and 7 | contract | cli | `title`, `dod`, an artifact line with its link note (amendment `link-and-show-take-a-story-reference`) and an episode row's `commits` and `note` each render escaped across the five spans — `U+202E`, `U+001B` and `U+007F` between them, the `U+007F` leg riding in `dod` since schema v3 dropped `consumes`/`produces` (amendment `stories-link-their-artifacts`) — the labels, the story ref, the seq, the date and the state beside them byte-identical, and no member of the set surviving into the render | `#183`, `#198`, `spec:§11.1`, `spec:§6.2` |
| TC-STORY-114 | this reference §5.3.3 / `prime.epics_active[].stories.next` | contract | cli | ACTIVE epic with one READY story → `prime --json` → `stories.next` is `{"id":"S1","status":"READY"}`, and the digest's per-epic line carries the same id and status | spec:§11.1 |
| TC-STORY-115 | this reference §5.3.3 / `stories.next` × no workable story | contract | cli | ACTIVE epic whose only stories are DONE and DISSOLVED → `prime --json` → the `stories` object carries **no `next` key at all** (absent, not `null`) and `notices[]` carries `no-workable-story` for that epic | spec:§11.1 |
| TC-STORY-116 | this reference §5.3.3 / `stories.next` × the other direction | contract | cli | the same epic gains one PLANNED story → `prime --json` → the notice is gone **and** `next` is `{"id":"S…","status":"PLANNED"}`; two rows and never one, since one direction alone passes against a second, divergent predicate | spec:§11.1 |
| TC-STORY-117 | this reference §5.3.3 / `stories.next` × WIP=1 priority | contract | cli | ACTIVE epic with `S1` IN-PROGRESS and `S2` READY → `prime --json` → `stories.ready` is `["S2"]` **and** `stories.next` is `{"id":"S1","status":"IN-PROGRESS"}` — without this row an implementation offering the first READY id advises the `story start` the WIP index refuses | spec:§11.1 |
| TC-STORY-118 | this reference §5.3.3 / `stories.next` × tie-breaking | contract | unit | ACTIVE epic with `S2` and `S10` both READY and nothing IN-PROGRESS → `prime` → `next.id` is `S2`, the numeric part of the id ordering first, asserted through the contract channel and not only through the rules package | spec:§11.1 |
| TC-STORY-119 | this reference §5.3.3 / the digest's per-epic line | contract | cli | two ACTIVE epics, one with a workable story and one without → `prime` (text) → the first epic's line carries the `next:` segment with id and status, the second carries no such segment, and the `no-workable-story` sentence prints below unchanged in wording | spec:§11.1 |
| TC-STORY-120 | this reference §5.3.3 / `stories.next.id` × the render bound | contract | cli | a story id longer than the §4 bound, seatable only through `load` → `prime` → `next.id` renders clipped at 20 runes with the trailing `…` marker in both the JSON and the digest, the same value `stories.ready[]` carries for the same story in the same payload | spec:§11.1, spec:§4 |
| TC-STORY-121 | this reference §5.3.3 / `STATE.md`'s story tally | contract | unit | an ACTIVE epic holding two PLANNED stories and an ACTIVE epic holding none → `state` → the two render **differently**, the first as `(stories: 0 done, 0 in progress, 2 planned, 0 ready, 0 blocked)`; the ordering mirrors `prime`'s tally field order | spec:§6.2 |
| TC-STORY-122 | this reference §5.3.3 / the two `ready` lists | contract | cli | one ACTIVE epic holding a READY story and **no** OPEN task → `prime --json` → top-level `"ready"` is `[]` while `epics_active[0].stories.ready` is `["S1"]` and `stories.next` is that story — the two lists are disjoint namespaces | spec:§11.1, spec:§11.3 |
| TC-STORY-123 | `#521` — E-STORY / the one-token story reference | contract | unit | two epics walk ready, start, block, unblock, start, done and dissolve, one spelling each story `epic:SLUG/SID` as one positional and the other `SLUG SID` → both end in the same states; `story ready` given `epic:E`, `epic:E/`, `E/S1` or `epic:E/S1/x` alone keeps the arity refusal, `usage` at exit 2; `help refs` names the one-token form | spec:§6.2 |
| TC-STORY-124 | `#521` — E-STORY / `story show` | contract | unit | `story show E S1` and `story show epic:E/S1` print what `show epic:E/S1` prints, in text and with `--json`; the dump is unchanged | spec:§6.2 |

### 3.4 TC-WLOG — E-WORKLOG (the reference §5.4)

E-WORKLOG has **no state machine**: a row is written once and never
changes, so the reference §5.4.1's table has attempted writes as rows —
any UPDATE, any DELETE — rather than states, and both are `X:check`. What
is still stateful about the entity is its **write gate** (`(epic, seq)`
with the BEFORE INSERT trigger `worklog_seq_contiguous`) and its value
regimes, which is where the boundary and partition cases sit. **P3
partitions used below**: `state` into the four declared values plus a
fifth; `commits` into its three declared forms — range, single sha, and
the `legacy: <why>` escape — plus the non-resolving and the option-shaped
value; `story` into an existing S-id, a dangling S-id and a `V-<n>` mark;
`corrects` into NULL, a valid original, and the four refused shapes
(correction target, other story, larger seq, equal seq, state mismatch).
**P4 boundaries**: `seq` at `MAX(seq)`, `MAX(seq)+1`, `MAX(seq)+2`, `0`,
and the first row of an empty epic. The importer's resolved-date ordering
is named here and derived in the reference §10, per the bulk-producer
deferral.

**A — the reference §5.4.1, writes against an existing row, and the
refusals the same subsection declares.**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-WLOG-01 | E-WORKLOG / any UPDATE, from a verb or a raw connection × the schema | contract | unit | existing worklog row → `UPDATE worklog SET note='x'` on a raw connection → trigger `worklog_no_update` aborts with `worklog is append-only`, exit 1, row unchanged | spec:§5 |
| TC-WLOG-02 | E-WORKLOG / any DELETE, from a verb or a raw connection × the schema | contract | unit | existing worklog row → `DELETE FROM worklog` on a raw connection → trigger `worklog_no_delete` aborts with the same message, exit 1, row still present | spec:§5 |
| TC-WLOG-03 | E-WORKLOG / this reference §5.4.1 / `worklog add` never targets a row | contract | cli | original row N → `worklog add … --corrects N` → exit 0 and a **new** row is created; row N is byte-identical afterwards and the new row's `state` equals N's | spec:§5.7 |
| TC-WLOG-04 | E-WORKLOG / this reference §5.4.1 / `--corrects` names a role | contract | cli | correction row M → `worklog add … --corrects M` → exit 1 at the verb; the target must be an ORIGINAL, non-correction row, so chains cannot form | spec:§5.7 |
| TC-WLOG-05 | E-WORKLOG / this reference §5.4.1 / `--corrects` no-chains backstop | contract | unit | a correction-of-a-correction planted by raw SQL → `verify` → R4 red, the re-check behind the verb rule | spec:§5.7, §7 |
| TC-WLOG-06 | E-WORKLOG / this reference §5.4.1 / the `usage` manual-append refusal | contract | cli | CLOSED epic → `worklog add SLUG --story S1 --state DONE …` with no `--corrects` → exit **1**, JSON code `usage`, the word naming the caller's mistake and not the exit class; manual appends are only the V-row and the correction cases | spec:§6.1, §6.2 |
| TC-WLOG-07 | E-WORKLOG / this reference §5.4.1 / the `not-closed` manual-append refusal | contract | cli | ACTIVE epic holding a non-terminal story → `worklog add SLUG --story V-1 --state DONE …` → exit 1, code `not-closed`, and the message names the route that applies in that state (the transition verb) | spec:§6.2 |
| TC-WLOG-08 | E-WORKLOG / this reference §5.4.1 / the `not-closed` refusal on a DISSOLVED epic | char | cli | DISSOLVED epic — terminal but not CLOSED — → `worklog add SLUG --story V-1 --state DONE …` → pin the outcome; §6.4's post-close list names `V-n` rows for any terminal epic while §5.7 and §6.2 require CLOSED | T-14 |
| TC-WLOG-09 | E-WORKLOG / this reference §5.4.1 / no `--date` flag | contract | cli | `worklog add SLUG --story V-1 --state DONE --date 2026-01-01` → the dispatcher refuses the unknown flag, exit 2; rows are dated at append time by the binary | spec:§6.2, §3.2 |
| TC-WLOG-10 | E-WORKLOG / this reference §5.4.1 / `date`'s two regimes | contract | cli | one imported row and one live row → `show` → the imported row carries the resolved "when the increment finished" date and the live row the append date, both read uniformly downstream | spec:§6.2 |
| TC-WLOG-11 | E-WORKLOG / this reference §5.4.1 / `worklog.state` is not a status | contract | unit | row at `state='BLOCKED-ON-OWNER'` → any attempt to move it to another declared value → the no-update trigger refuses; the row never transitions, and BLOCKED-ON-OWNER has no story-status twin | spec:§5.7, §11.2 |
| TC-WLOG-12 | E-WORKLOG / this reference §5.4.1 / transitions with no worklog state | contract | cli | PLANNED story → `story ready`, then BLOCKED story → `story unblock --resolution X` → neither appends a worklog row, there being no worklog state for either transition | spec:§6.2 |

**B — identity and the INSERT-time contiguity gate (P4 boundaries).**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-WLOG-13 | E-WORKLOG / Identity × `(epic, seq)` | contract | unit | epic already holding seq 3 → insert a second row at seq 3 → PRIMARY KEY abort, exit 1 | spec:§5, §5.7 |
| TC-WLOG-14 | E-WORKLOG / Creation × `worklog_seq_contiguous` | contract | unit | epic whose MAX(seq) is 4 → insert seq 5 → accepted, seq being `COALESCE(MAX(seq),0)+1` | spec:§5 |
| TC-WLOG-15 | E-WORKLOG / Creation × `worklog_seq_contiguous` (upper boundary) | contract | unit | the same epic → insert seq 6 → BEFORE INSERT abort with the normative message `worklog seq must be contiguous per epic`, exit 1 | spec:§5, §5.7 |
| TC-WLOG-16 | E-WORKLOG / Creation × `worklog_seq_contiguous` (empty-epic boundary) | contract | unit | epic with no worklog rows → insert seq 1 → accepted, the COALESCE arm exercised | spec:§5 |
| TC-WLOG-17 | E-WORKLOG / Creation × `worklog_seq_contiguous` (lower boundary) | contract | unit | epic with no worklog rows → insert seq 0 → abort with the same message, exit 1 | spec:§5 |
| TC-WLOG-18 | E-WORKLOG / Identity × per-epic scoping | contract | unit | epic A holding seq 1–5 → first insert into epic B at seq 1 → accepted; contiguity is per epic, not global | spec:§5, §5.7 |

**C — value regimes (P3 classes, P4 edges).**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-WLOG-19 | E-WORKLOG / Attributes × `state` CHECK | contract | unit | each of IN-PROGRESS, DONE, BLOCKED-ON-OWNER and DISSOLVED inserts; a fifth value → CHECK abort, exit 1 | spec:§5, §5.7 |
| TC-WLOG-20 | E-WORKLOG / Attributes × `commits` (range form) | contract | unit | DONE row with `commits` in the `<sha>..<sha>` form, both ends resolvable → stored, and R5 green | spec:§5.7, §7 |
| TC-WLOG-21 | E-WORKLOG / Attributes × `commits` (single-sha form) | contract | unit | DONE row with `commits` a single resolvable sha → stored, R5 green | spec:§5.7, §7 |
| TC-WLOG-22 | E-WORKLOG / Attributes × `commits` (`legacy:` form) | contract | unit | DONE row with `commits` of the form `legacy: <why>` → stored, and R5 does not resolve it — the escape is exempt by name | spec:§5.7, §7 |
| TC-WLOG-23 | E-WORKLOG / Invariant (f) × R5 | contract | unit | DONE row whose non-`legacy:` `commits` names a sha absent from the repository → `verify` → R5 red | spec:§7 |
| TC-WLOG-24 | E-WORKLOG / Invariant (f) × adr:0001 | contract | cli | row whose `commits` value is option-shaped (leading `-`, an `=`-bearing long-option spelling, an embedded space) → the `git` subprocess receives it as **data and never as an option**: no flag is interpreted, R5 reports on the value itself | adr:0001, spec:§7 |
| TC-WLOG-25 | E-WORKLOG / Invariant (f) × adr:0001 (seed family) | contract | fuzz | seed family over the `commits` domain: the three declared forms, an argv separator, leading dashes, embedded whitespace and newlines, at the R5 subprocess boundary | adr:0001, spec:§7 |
| TC-WLOG-26 | E-WORKLOG / Attributes × `story` (existing S-id) | contract | unit | row naming an existing story of the same epic → accepted, R4 green | spec:§5.7, §7 |
| TC-WLOG-27 | E-WORKLOG / Attributes × `story` (dangling S-id) | contract | unit | row naming an S-id with no story row → INSERT accepted, the column being FK-free by design → `verify` → R4 red, the guard that replaces the FK | spec:§5, §5.7, §7 |
| TC-WLOG-28 | E-WORKLOG / Attributes × `story` (`V-<n>` mark) | contract | unit | row on a CLOSED epic naming `V-1` → accepted with no story row present, V-rows having none by definition | spec:§5.7 |
| TC-WLOG-29 | E-WORKLOG / Attributes × `corrects` (NULL) | contract | unit | ordinary episode row → `corrects` stores NULL, one of the four columns in the whole schema permitted to | spec:§5, §5.7 |
| TC-WLOG-30 | E-WORKLOG / Invariant (c) × `corrects` (valid) | contract | cli | original DONE row at seq 2 of story S1 → `worklog add … --story S1 --state DONE --corrects 2` → exit 0, correction stored | spec:§5.7 |
| TC-WLOG-31 | E-WORKLOG / Invariant (c) × `corrects` (other story) | contract | cli | original row of story S1 → `worklog add … --story S2 --corrects <that seq>` → exit 1; the target must be a row of the same story | spec:§5.7 |
| TC-WLOG-32 | E-WORKLOG / Invariant (c) × `corrects` (seq boundary, above) | contract | cli | `--corrects` naming a row whose seq is **greater** than the new row's would-be seq → exit 1 | spec:§5.7 |
| TC-WLOG-33 | E-WORKLOG / Invariant (c) × `corrects` (seq boundary, equal) | contract | cli | `--corrects` naming the row that would be its own seq → exit 1; "smaller seq" is strict | spec:§5.7 |
| TC-WLOG-34 | E-WORKLOG / Invariant (c) × `corrects` (state mismatch) | contract | cli | original row at `state='DONE'` → `worklog add … --state IN-PROGRESS --corrects <its seq>` → exit 1; the correction's state must equal the corrected row's | spec:§5.7 |
| TC-WLOG-35 | E-WORKLOG / Lifetime × correction volume | contract | cli | twenty corrections of one original row → all accepted, no rule treating N corrections as anomalous, and the dump diff carrying all twenty | spec:§5.7 |
| TC-WLOG-49 | E-WORKLOG / Invariant (f) × R5 (reachability) | contract | unit | DONE row citing a parentless commit built with `git write-tree` + `git commit-tree` and pointed at by no ref → `verify` → R5 red with the **reachable-from-no-ref** message, not the "does not resolve" one | spec:§7, `#237` |
| TC-WLOG-50 | E-WORKLOG / Invariant (f) × R5 (tag-only reachability) | contract | unit | DONE row citing a commit reachable only through a tag (committed on a branch, tagged, branch deleted) → `verify` → R5 green; the case that separates "reachable from at least one ref" from "ancestor of `HEAD`" | spec:§7, `#237` |
| TC-WLOG-51 | E-WORKLOG / Invariant (f) × R5 (`refs/remotes` reachability) | contract | unit | DONE row citing a commit reached only by a `refs/remotes/origin/*` ref, no local branch or tag reaching it → `verify` → R5 green; the case that forbids narrowing the walk to `--branches --tags` | spec:§7, `#237` |
| TC-WLOG-52 | E-WORKLOG / Invariant (f) × R5 (the two messages) | contract | unit | one tracker carrying an unresolvable sha-shaped token, an unreachable-but-resolvable object and a `legacy:` cell → `verify` → exactly two R5 violations, each with its own message, the `legacy:` cell exempt | spec:§7, `#237` |
| TC-WLOG-53 | E-WORKLOG / Invariant (f) × R5 (NUL-byte token) | contract | unit | commits cell holding a well-formed reachable sha and a second token containing a NUL byte → `verify` → exactly one R5 violation, the NUL token carrying the "is not a revision" message and the other token judged clean, on its own | spec:§7, `#237` |
| TC-WLOG-54 | E-WORKLOG / Invariant (f) × R5 (range endpoint reachability) | contract | unit | commits cell `HEAD..<orphan>` where the orphan is a parentless commit pointed at by no ref → `verify` → exactly one R5 violation, naming the orphan endpoint with the reachable-from-no-ref message, `HEAD` judged clean | spec:§7, `#237` |
| TC-WLOG-55 | E-WORKLOG / Invariant (f) × R5 (a correction supersedes) | contract | unit | DONE row citing an orphaned commit, then a `--corrects` row of it citing a reachable commit → `verify` → R5 green | spec:§7, `#415` |
| TC-WLOG-56 | E-WORKLOG / Invariant (f) × R5 (a `legacy:` correction) | contract | unit | DONE row citing an orphaned commit, then a `--corrects` row of it citing `legacy: <why>` → `verify` → R5 green | spec:§7, `#415` |
| TC-WLOG-57 | E-WORKLOG / Invariant (f) × R5 (an empty correction) | contract | unit | DONE row citing an orphaned commit, then a `--corrects` row of it with an empty commits cell → `verify` → R5 red naming the orphan | spec:§7, `#415` |
| TC-WLOG-58 | E-WORKLOG / Invariant (f) × R5 (the family's latest cell) | contract | unit | an orphaned original corrected twice, once with a reachable and once with an unresolvable citation, in either order → `verify` → R5 judges only the later correction's citation | spec:§7, `#415` |
| TC-WLOG-59 | E-WORKLOG / Invariant (f) × R5 (another family) | contract | unit | DONE row citing an orphaned commit, a later original row and a correction of that later row, both reachable → `verify` → R5 red naming the orphan | spec:§7, `#415` |

**D — Creation producers and the remaining invariants.**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-WLOG-36 | E-WORKLOG / Creation (i) | contract | unit | drive `story start`, `story block`, `story dissolve`, `story done` on one story → the appended rows carry IN-PROGRESS, BLOCKED-ON-OWNER, DISSOLVED and DONE-with-commits respectively | spec:§5.7, §6.2 |
| TC-WLOG-37 | E-WORKLOG / Creation (i), cascade | contract | cli | ACTIVE epic with two non-terminal stories → `epic dissolve` → one DISSOLVED worklog row per auto-dissolved story, seqs contiguous | spec:§5.7, §6.2 |
| TC-WLOG-38 | E-WORKLOG / Creation (ii) | contract | cli | CLOSED epic → `worklog add SLUG --story V-1 --state DONE …` → exit 0, row appended at the epic's next seq | spec:§6.2 |
| TC-WLOG-39 | E-WORKLOG / Creation (iii) | contract | cli | DISSOLVED story on an ACTIVE epic → `worklog add … --corrects N` → exit 0; a correction may target any story, terminal ones included | spec:§5.7, §6.2 |
| TC-WLOG-40 | E-WORKLOG / Creation (iv) and the whole-database producers | contract | cli | corpus carrying worklog episodes → `import` → rows appended under the same contiguity gate; the producer contract — the importer's resolved-date ordering (git-derived, else the explicit date field, else import time, corpus order only as tiebreak) and `load`/the §8.6 rebuild — is the reference §10's | spec:§6.2, §8.5, §8.6, §10, this reference §10 |
| TC-WLOG-41 | E-WORKLOG / Invariant (b) × a transform | contract | unit | migration transform that renumbers or splits worklog rows and re-emits a gap in one epic's seq run → the rebuild aborts at the contiguity gate | spec:§8.6 |
| TC-WLOG-42 | E-WORKLOG / Invariant (d) | contract | unit | DONE story whose only DONE-with-commits row is a **correction** → `verify` → R6 red, correction rows being excluded from R6 by name | spec:§5.7, §7 |
| TC-WLOG-43 | E-WORKLOG / Invariant (e) | contract | unit | `V-` row planted on a non-CLOSED epic by raw SQL → `verify` → R4 red, the re-check behind the verb refusal | spec:§5.7, §7 |
| TC-WLOG-44 | E-WORKLOG / Publication note (§14) | contract | cli | DONE row with commits and a note → `dump` then `state` → the commit range and the note text are published in `dump.sql` and `STATE.md`, and the SHAs resolve in any clone to git objects carrying author name, email and timestamps | spec:§14 |

**E — the reference §5.4.2 observation.**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-WLOG-45 | this reference §5.4.2 / `show epic:SLUG/SID` | contract | cli | story with an IN-PROGRESS and a DONE row → `show epic:SLUG/SID` → both episodes render | spec:§6.2 |
| TC-WLOG-46 | this reference §5.4.2 / the dump | contract | cli | IN-PROGRESS story → `story done --commits C --gate G` → `dump` → a three-line diff against the previous dump: the story row, the worklog row, the events row | spec:§8.2 |
| TC-WLOG-47 | this reference §5.4.2 / `log` | contract | cli | epic with worklog rows and events rows → `log` → the events trail only; worklog rows are not among its output | spec:§6.2 |
| TC-WLOG-48 | this reference §5.4.2 / R4, R5, R6 | contract | cli | tracker whose worklog rows satisfy the correction structure, resolve their commits and match their stories' DONE state → `verify` → R4, R5 and R6 all green, the three being the worklog's integrity readers | spec:§7 |


### 3.5 TC-TASK — E-TASK (the reference §5.5)

The state space is the seven values of the `status` CHECK — OPEN, IN-REVIEW,
NEEDS-TRIAGE, DONE, WONT-DO, DUPLICATE, LABEL — of which LABEL is a marker
rather than a lifecycle state and is named in no clause of `tasks_transition`
in either direction. The event columns are the eight of the reference §5.5.1
(`set-status` into each of the seven statuses, plus `reopen --why`) and the
nine status-preserving operations of the reference §5.5.2 (`park --why`,
`unpark`, the six `edit` field flags as one column, `edit --epic`,
`edit --detach`, `rel add` as target, `rel rm`, `link`, `unlink`). Per P1
each of the 56 + 63 cells is exactly one row below; where a cell states a
guard as well as an outcome (a required `--note`, a required `--dup-of`, the
terminal-epic branch), the cell's row asserts the outcome and the guard's own
partition sits in the terminal-guard table or the value-domain table that
follows. P3 partitions declared here and used below: the `status_note`
domain at the `status NOT IN ('DONE','WONT-DO') OR status_note <> ''` CHECK
— {flag absent}, {empty string}, {non-empty} — with DUPLICATE as the far side
of the CHECK's two-status scope; the `--dup-of` target domain — {a
non-DUPLICATE task}, {a DUPLICATE task}, {the task itself}, {a nonexistent
id}, {flag absent}; the `create --status` domain — {OPEN, IN-REVIEW,
NEEDS-TRIAGE}, {DONE, WONT-DO, DUPLICATE}, {LABEL}, {absent}; the reference
form — {`#NN`}, {bare integer}, with `"#14"` the JSON rendering; and `title`
at its non-empty CHECK. P4 boundaries: the empty string as the absent-flag
sentinel, a one-character title and note, and `prime_cap` at the cap and
cap+1.

**Table 1 — the reference §5.5.1 transition matrix, cell by cell (P1).**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-TASK-01 | E-TASK / OPEN × `set-status … OPEN` | char | cli | OPEN task → `set-status <id> OPEN` → pin what the verb does with the matrix-permitted self-edge (no-op, refusal, or rewrite plus events row) and its exit code | `SS-2` |
| TC-TASK-02 | E-TASK / OPEN × `… IN-REVIEW` | contract | unit | OPEN task → `set-status <id> IN-REVIEW` → status IN-REVIEW, exit 0 | `spec:§5`, `spec:§6.2` |
| TC-TASK-03 | E-TASK / OPEN × `… NEEDS-TRIAGE` | contract | unit | OPEN task → `set-status <id> NEEDS-TRIAGE` → status NEEDS-TRIAGE, exit 0 | `spec:§5`, `spec:§6.2` |
| TC-TASK-04 | E-TASK / OPEN × `… DONE --note` | contract | unit | OPEN task → `set-status <id> DONE --note "closed by X"` → status DONE, note stored, exit 0 | `spec:§5`, `spec:§5.5`, `spec:§6.2` |
| TC-TASK-05 | E-TASK / OPEN × `… WONT-DO --note` | contract | unit | OPEN task → `set-status <id> WONT-DO --note "superseded"` → status WONT-DO, exit 0 | `spec:§5`, `spec:§5.5`, `spec:§6.2` |
| TC-TASK-06 | E-TASK / OPEN × `… DUPLICATE --dup-of` | contract | unit | OPEN task plus a canonical OPEN task C → `set-status <id> DUPLICATE --dup-of C` → status DUPLICATE, `dup_of` = C, exactly one `duplicates` link row | `spec:§5.5`, `spec:§5.6` |
| TC-TASK-07 | E-TASK / OPEN × `… LABEL` | contract | unit | OPEN task → `set-status <id> LABEL` → the VERB screen refuses with the message it composes — `#NN is OPEN and cannot become LABEL: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it` — code `constraint`, exit 1. `tasks_transition` names LABEL in no clause in either direction and stays the backstop that binds every other writer; the trigger's own text no longer reaches a `set-status` caller (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-08 | E-TASK / OPEN × `reopen --why` | char | cli | OPEN task → `reopen <id> --why r` → pin the outcome: the matrix permits OPEN→OPEN and `reopen`'s stated domain is terminal only, so nothing in the schema refuses | `SS-3` |
| TC-TASK-09 | E-TASK / IN-REVIEW × `set-status … OPEN` | contract | cli | IN-REVIEW task → `set-status <id> OPEN --note "verdict"` → status OPEN, exit 0 | `spec:§5`, `spec:§6.2` |
| TC-TASK-10 | E-TASK / IN-REVIEW × `… IN-REVIEW` | char | cli | IN-REVIEW task → `set-status <id> IN-REVIEW` with no `--note` → pin verb behaviour on the self-edge; `tasks_inreview_exit_note` must not fire (IN-REVIEW is absent from its NEW-status list) | `SS-2`, `spec:§5` |
| TC-TASK-11 | E-TASK / IN-REVIEW × `… NEEDS-TRIAGE` | contract | cli | IN-REVIEW task → `set-status <id> NEEDS-TRIAGE --note "verdict"` → status NEEDS-TRIAGE, exit 0 | `spec:§5`, `spec:§6.2` |
| TC-TASK-12 | E-TASK / IN-REVIEW × `… DONE --note` | contract | cli | IN-REVIEW task → `set-status <id> DONE --note "approved, closed"` → status DONE; the one note serves as verdict and closure reason and is written as both | `spec:§5`, `spec:§6.2` |
| TC-TASK-13 | E-TASK / IN-REVIEW × `… WONT-DO --note` | contract | cli | IN-REVIEW task → `set-status <id> WONT-DO --note "rejected"` → status WONT-DO, same double duty | `spec:§5`, `spec:§6.2` |
| TC-TASK-14 | E-TASK / IN-REVIEW × `… DUPLICATE --dup-of` | contract | cli | IN-REVIEW task, canonical C → `set-status <id> DUPLICATE --note "verdict" --dup-of C` → status DUPLICATE; both flags required | `spec:§5`, `spec:§5.6`, `spec:§6.2` |
| TC-TASK-15 | E-TASK / IN-REVIEW × `… LABEL` | contract | unit | IN-REVIEW task → `set-status <id> LABEL --note "v"` → the *transition* refusal fires, not the note one, and the message is the verb's composed one — `#NN is IN-REVIEW and cannot become LABEL: …` — code `constraint`, exit 1. The ordering claim survives the layer move and is now a statement about CODE rather than about SQLite's undocumented trigger order: `screenLabelEdge` runs BEFORE `screenTransitionNote`, so the pair is fixed by the sequence of two Go calls (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-16 | E-TASK / IN-REVIEW × `reopen --why` | char | cli | IN-REVIEW task → `reopen <id> --why r` → pin the outcome; the catalog gives `reopen` no non-terminal role | `SS-3` |
| TC-TASK-17 | E-TASK / NEEDS-TRIAGE × `set-status … OPEN` | contract | unit | NEEDS-TRIAGE task → `set-status <id> OPEN` → status OPEN, exit 0 | `spec:§5`, `spec:§6.2` |
| TC-TASK-18 | E-TASK / NEEDS-TRIAGE × `… IN-REVIEW` | contract | unit | NEEDS-TRIAGE task → `set-status <id> IN-REVIEW` → status IN-REVIEW, exit 0 | `spec:§5`, `spec:§6.2` |
| TC-TASK-19 | E-TASK / NEEDS-TRIAGE × `… NEEDS-TRIAGE` | char | cli | NEEDS-TRIAGE task → `set-status <id> NEEDS-TRIAGE` → pin verb behaviour on the self-edge and the exit code | `SS-2` |
| TC-TASK-20 | E-TASK / NEEDS-TRIAGE × `… DONE --note` | contract | unit | NEEDS-TRIAGE task → `set-status <id> DONE --note n` → status DONE, exit 0 | `spec:§5`, `spec:§6.2` |
| TC-TASK-21 | E-TASK / NEEDS-TRIAGE × `… WONT-DO --note` | contract | unit | NEEDS-TRIAGE task → `set-status <id> WONT-DO --note n` → status WONT-DO, exit 0 | `spec:§5`, `spec:§6.2` |
| TC-TASK-22 | E-TASK / NEEDS-TRIAGE × `… DUPLICATE --dup-of` | contract | unit | NEEDS-TRIAGE task, canonical C → `set-status <id> DUPLICATE --dup-of C` → status DUPLICATE, `dup_of` = C, `duplicates` link written | `spec:§5`, `spec:§5.6`, `spec:§6.2` |
| TC-TASK-23 | E-TASK / NEEDS-TRIAGE × `… LABEL` | contract | unit | NEEDS-TRIAGE task → `set-status <id> LABEL` → the verb screen refuses with the composed message naming the task and both statuses (`#NN is NEEDS-TRIAGE and cannot become LABEL: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`), code `constraint`, exit 1; `tasks_transition` names LABEL in no clause and stays the backstop for every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-24 | E-TASK / NEEDS-TRIAGE × `reopen --why` | char | cli | NEEDS-TRIAGE task → `reopen <id> --why r` → pin the outcome | `SS-3` |
| TC-TASK-25 | E-TASK / DONE × `set-status … OPEN` | contract | cli | DONE task → `set-status <id> OPEN` → verb-level refusal, exit 1; message asserted as topic only (it points at `reopen --why`), §6.3 being illustrative | `spec:§6.2`, `spec:§6.3` |
| TC-TASK-26 | E-TASK / DONE × `… IN-REVIEW` | contract | unit | DONE task → `set-status <id> IN-REVIEW` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-27 | E-TASK / DONE × `… NEEDS-TRIAGE` | contract | unit | DONE task → `set-status <id> NEEDS-TRIAGE` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-28 | E-TASK / DONE × `… DONE --note` | char | cli | DONE task → `set-status <id> DONE --note n` → pin verb behaviour on the self-edge (rewrite of `status_note`? second events row?) | `SS-2` |
| TC-TASK-29 | E-TASK / DONE × `… WONT-DO --note` | contract | unit | DONE task → `set-status <id> WONT-DO --note n` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-30 | E-TASK / DONE × `… DUPLICATE --dup-of` | contract | unit | DONE task → `set-status <id> DUPLICATE --dup-of C` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-31 | E-TASK / DONE × `… LABEL` | contract | unit | DONE task → `set-status <id> LABEL` → the verb screen refuses with the composed message naming the task and both statuses (`#NN is DONE and cannot become LABEL: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`), code `constraint`, exit 1; `tasks_transition` names LABEL in no clause and stays the backstop for every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-32 | E-TASK / DONE × `reopen --why` | contract | cli | DONE task homed to a non-terminal epic → `reopen <id> --why r` → status OPEN, a `reopen` events row; `dup_of` was NULL by the DUPLICATE CHECK and no `duplicates` link is touched | `spec:§5.5`, `spec:§5.6`, `spec:§6.2` |
| TC-TASK-33 | E-TASK / WONT-DO × `set-status … OPEN` | contract | cli | WONT-DO task → `set-status <id> OPEN` → verb-level refusal, exit 1; **no** message shape asserted — §6.3's string names the DONE edge only | `spec:§6.2`, `audit:second-pass §6` |
| TC-TASK-34 | E-TASK / WONT-DO × `… IN-REVIEW` | contract | unit | WONT-DO task → `set-status <id> IN-REVIEW` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-35 | E-TASK / WONT-DO × `… NEEDS-TRIAGE` | contract | unit | WONT-DO task → `set-status <id> NEEDS-TRIAGE` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-36 | E-TASK / WONT-DO × `… DONE --note` | contract | unit | WONT-DO task → `set-status <id> DONE --note n` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-37 | E-TASK / WONT-DO × `… WONT-DO --note` | char | cli | WONT-DO task → `set-status <id> WONT-DO --note n` → pin verb behaviour on the self-edge | `SS-2` |
| TC-TASK-38 | E-TASK / WONT-DO × `… DUPLICATE --dup-of` | contract | unit | WONT-DO task → `set-status <id> DUPLICATE --dup-of C` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-39 | E-TASK / WONT-DO × `… LABEL` | contract | unit | WONT-DO task → `set-status <id> LABEL` → the verb screen refuses with the composed message naming the task and both statuses (`#NN is WONT-DO and cannot become LABEL: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`), code `constraint`, exit 1; `tasks_transition` names LABEL in no clause and stays the backstop for every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-40 | E-TASK / WONT-DO × `reopen --why` | contract | cli | WONT-DO task on a non-terminal epic → `reopen <id> --why r` → status OPEN, `reopen` events row, nothing to clear on the `dup_of` side | `spec:§5.5`, `spec:§5.6`, `spec:§6.2` |
| TC-TASK-41 | E-TASK / DUPLICATE × `set-status … OPEN` | contract | cli | DUPLICATE task → `set-status <id> OPEN` → verb-level refusal, exit 1; no message shape asserted | `spec:§6.2`, `audit:second-pass §6` |
| TC-TASK-42 | E-TASK / DUPLICATE × `… IN-REVIEW` | contract | unit | DUPLICATE task → `set-status <id> IN-REVIEW` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-43 | E-TASK / DUPLICATE × `… NEEDS-TRIAGE` | contract | unit | DUPLICATE task → `set-status <id> NEEDS-TRIAGE` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-44 | E-TASK / DUPLICATE × `… DONE --note` | contract | unit | DUPLICATE task → `set-status <id> DONE --note n` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-45 | E-TASK / DUPLICATE × `… WONT-DO --note` | contract | unit | DUPLICATE task → `set-status <id> WONT-DO --note n` → matrix abort, exit 1 | `spec:§5` |
| TC-TASK-46 | E-TASK / DUPLICATE × `… DUPLICATE --dup-of` | char | cli | DUPLICATE task with `dup_of` = C → `set-status <id> DUPLICATE --dup-of C2` → pin verb behaviour on the self-edge, including whether `dup_of` and the `duplicates` link are rewritten. Re-pinned when #93 landed: `SS-2`'s "rewrite plus an events row" holds for the status columns, and BOTH halves of the duplicate fact are now rewritten together — `dup_of` by the UPDATE and the single `duplicates` edge by a delete-then-insert pair in the same transaction, so a re-affirm against a different canonical leaves exactly one edge and a re-affirm against the same one is a clean self-edge rather than the raw PRIMARY KEY abort it used to be. The contract half is TC-REG-01 | `SS-2`, #93 |
| TC-TASK-47 | E-TASK / DUPLICATE × `… LABEL` | contract | unit | DUPLICATE task → `set-status <id> LABEL` → the verb screen refuses with the composed message naming the task and both statuses (`#NN is DUPLICATE and cannot become LABEL: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`), code `constraint`, exit 1; `tasks_transition` names LABEL in no clause and stays the backstop for every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-48 | E-TASK / DUPLICATE × `reopen --why` | contract | cli | DUPLICATE task with `dup_of` = C and its `duplicates` link, non-terminal epic → `reopen <id> --why r` → status OPEN, `dup_of` NULL, the `duplicates` link removed, `reopen` events row | `spec:§5.5`, `spec:§5.6`, `spec:§6.2` |
| TC-TASK-49 | E-TASK / LABEL × `set-status … OPEN` | contract | unit | LABEL row → `set-status <id> OPEN` → the verb screen refuses with the composed message naming the task and both statuses (`#NN is LABEL and cannot become OPEN: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`), code `constraint`, exit 1; `tasks_transition` names LABEL in no clause and stays the backstop for every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-50 | E-TASK / LABEL × `… IN-REVIEW` | contract | unit | LABEL row → `set-status <id> IN-REVIEW` → the verb screen refuses with the composed message naming the task and both statuses (`#NN is LABEL and cannot become IN-REVIEW: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`), code `constraint`, exit 1; `tasks_transition` names LABEL in no clause and stays the backstop for every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-51 | E-TASK / LABEL × `… NEEDS-TRIAGE` | contract | unit | LABEL row → `set-status <id> NEEDS-TRIAGE` → the verb screen refuses with the composed message naming the task and both statuses (`#NN is LABEL and cannot become NEEDS-TRIAGE: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`), code `constraint`, exit 1; `tasks_transition` names LABEL in no clause and stays the backstop for every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-52 | E-TASK / LABEL × `… DONE --note` | contract | unit | LABEL row → `set-status <id> DONE --note n` → the verb screen refuses with the composed message naming the task and both statuses (`#NN is LABEL and cannot become DONE: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`), code `constraint`, exit 1; `tasks_transition` names LABEL in no clause and stays the backstop for every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-53 | E-TASK / LABEL × `… WONT-DO --note` | contract | unit | LABEL row → `set-status <id> WONT-DO --note n` → the verb screen refuses with the composed message naming the task and both statuses (`#NN is LABEL and cannot become WONT-DO: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`), code `constraint`, exit 1; `tasks_transition` names LABEL in no clause and stays the backstop for every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-54 | E-TASK / LABEL × `… DUPLICATE --dup-of` | contract | unit | LABEL row → `set-status <id> DUPLICATE --dup-of C` → the verb screen refuses with the composed message naming the task and both statuses (`#NN is LABEL and cannot become DUPLICATE: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`), code `constraint`, exit 1; `tasks_transition` names LABEL in no clause and stays the backstop for every other writer (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | `spec:§5`, `spec:§5.5`, `spec:§6.1` |
| TC-TASK-55 | E-TASK / LABEL × `… LABEL` | char | cli | LABEL row → `set-status <id> LABEL` → pin verb behaviour on the self-edge the matrix's status-agnostic `OLD.status = NEW.status` clause admits without naming LABEL | `SS-2` |
| TC-TASK-56 | E-TASK / LABEL × `reopen --why` | char | cli | LABEL row → `reopen <id> --why r` → exit 1; pin which layer speaks (a verb precheck vs `illegal status transition`) and the code token, LABEL being neither terminal nor a matrix `NEW.status` | `SS-3` |
| TC-TASK-57 | E-TASK / §5.5.1 closure statement (LABEL named in no clause) | contract | unit | tasks in all seven statuses → every `set-status` UPDATE into and out of LABEL → refused in both directions; LABEL is entered only at creation, so the LABEL row is a closed component of the machine. The refusal is now the VERB's own — `screenLabelEdge`'s composed message, code `constraint`, exit 1 — with the matrix as the backstop, and the assertion is unchanged by that (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28). The LABEL→LABEL self-edge is OUTSIDE "into and out of": the matrix's status-agnostic `OLD.status = NEW.status` clause admits it without naming LABEL, the screen deliberately exempts it, and `TC-TASK-55` is its untouched characterization | `spec:§5`, `spec:§5.5`, `spec:§6.2`, `spec:§6.1` |

**Table 2 — the reference §5.5.2 status-preserving events, cell by cell (P1).**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-TASK-58 | E-TASK / OPEN × `park --why` | contract | cli | OPEN task appearing in `ready` → `park <id> --why r` → `parked` = r, status still OPEN, task absent from `ready` | `spec:§5.5`, `spec:§6.2` |
| TC-TASK-59 | E-TASK / OPEN × `unpark` | contract | cli | parked OPEN task → `unpark <id>` → `parked` empty, task back in `ready`, status unchanged | `spec:§5.5`, `spec:§6.2` |
| TC-TASK-60 | E-TASK / OPEN × `edit` field flags (all six) | contract | cli | OPEN task → `edit <id> --title T2` → title rewritten, old and new values logged on the `edit` event, status untouched | `spec:§6.2` |
| TC-TASK-61 | E-TASK / OPEN × `edit --epic SLUG` | contract | cli | OPEN task, ACTIVE epic E → `edit <id> --epic E` → `epic` = E, old→new logged, status untouched | `spec:§6.2` |
| TC-TASK-62 | E-TASK / OPEN × `edit --detach` | contract | cli | OPEN task homed to a non-terminal epic → `edit <id> --detach` → `epic` NULL, event logged | `spec:§6.2` |
| TC-TASK-63 | E-TASK / OPEN × `rel add` (as target of depends/supersedes) | contract | cli | tasks A and B (B OPEN) → `rel add A depends B` → edge created, exit 0 | `spec:§5.6`, `spec:§6.2` |
| TC-TASK-64 | E-TASK / OPEN × `rel rm` (removing such an edge) | char | cli | edge A depends B with B OPEN → `rel rm A depends B`, then repeat on the now-absent edge → pin both: no status guard at OPEN, and the missing-edge outcome | `SS-38` |
| TC-TASK-65 | E-TASK / OPEN × `link` | contract | cli | OPEN task, an existing file under a non-ephemeral class → `link <id> class:relpath --role home` → link created, exit 0; the same call for a missing file → exit 1, refusal about a file not found (topic, not wording) | `spec:§6.2`, `spec:§6.3` |
| TC-TASK-66 | E-TASK / OPEN × `unlink` | char | cli | linked OPEN task → `unlink` the link, then `unlink` it again → pin both: no status guard at OPEN, and the missing-link outcome | `SS-38` |
| TC-TASK-67 | E-TASK / IN-REVIEW × `park --why` | contract | unit | IN-REVIEW task → `park <id> --why r` → the composed message, `#NN is IN-REVIEW and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, JSON code `constraint`, exit 1 — the verb's status pre-check speaks first; the `parked` CHECK stays the backstop | `spec:§5.5` |
| TC-TASK-68 | E-TASK / IN-REVIEW × `unpark` | char | cli | IN-REVIEW task (unparkable by construction) → `unpark <id>` → pin what the verb does when the effect already holds | `SS-35` |
| TC-TASK-69 | E-TASK / IN-REVIEW × `edit` field flags (all six) | contract | cli | IN-REVIEW task → `edit <id> --title T2` → field rewritten, old→new logged, status untouched | `spec:§6.2` |
| TC-TASK-70 | E-TASK / IN-REVIEW × `edit --epic SLUG` | contract | cli | IN-REVIEW task, ACTIVE epic E → `edit <id> --epic E` → re-homed, status untouched | `spec:§6.2` |
| TC-TASK-71 | E-TASK / IN-REVIEW × `edit --detach` | contract | cli | homed IN-REVIEW task → `edit <id> --detach` → `epic` NULL | `spec:§6.2` |
| TC-TASK-72 | E-TASK / IN-REVIEW × `rel add` (as target) | contract | cli | target task in IN-REVIEW → `rel add A depends B` → allowed; IN-REVIEW is in neither refused status | `spec:§5.6` |
| TC-TASK-73 | E-TASK / IN-REVIEW × `rel rm` | char | cli | edge whose target is IN-REVIEW → `rel rm` → pin: no status guard here either | `SS-38` |
| TC-TASK-74 | E-TASK / IN-REVIEW × `link` | contract | cli | IN-REVIEW task, existing file → `link` → allowed; missing file → exit 1 | `spec:§6.2`, `spec:§6.3` |
| TC-TASK-75 | E-TASK / IN-REVIEW × `unlink` | char | cli | IN-REVIEW task → `unlink` an existing and then a nonexistent link → pin both | `SS-38` |
| TC-TASK-76 | E-TASK / NEEDS-TRIAGE × `park --why` | contract | cli | NEEDS-TRIAGE task in `prime.triage[]` → `park <id> --why r` → `parked` = r, status still NEEDS-TRIAGE, task leaves the triage queue | `spec:§5.5`, `spec:§6.2` |
| TC-TASK-77 | E-TASK / NEEDS-TRIAGE × `unpark` | contract | cli | parked NEEDS-TRIAGE task → `unpark <id>` → `parked` cleared, status unchanged | `spec:§5.5`, `spec:§6.2` |
| TC-TASK-78 | E-TASK / NEEDS-TRIAGE × `edit` field flags | contract | cli | NEEDS-TRIAGE task → `edit <id> --title T2` → rewritten and logged, status untouched | `spec:§6.2` |
| TC-TASK-79 | E-TASK / NEEDS-TRIAGE × `edit --epic SLUG` | contract | cli | NEEDS-TRIAGE task → `edit <id> --epic E` (E ACTIVE) → re-homed | `spec:§6.2` |
| TC-TASK-80 | E-TASK / NEEDS-TRIAGE × `edit --detach` | contract | cli | homed NEEDS-TRIAGE task → `edit <id> --detach` → `epic` NULL | `spec:§6.2` |
| TC-TASK-81 | E-TASK / NEEDS-TRIAGE × `rel add` (as target) | contract | cli | target in NEEDS-TRIAGE → `rel add A depends B` → allowed | `spec:§5.6` |
| TC-TASK-82 | E-TASK / NEEDS-TRIAGE × `rel rm` | char | cli | edge whose target is NEEDS-TRIAGE → `rel rm`, then a nonexistent edge → pin both | `SS-38` |
| TC-TASK-83 | E-TASK / NEEDS-TRIAGE × `link` | contract | cli | NEEDS-TRIAGE task → `link` an existing file → allowed; missing file → exit 1 | `spec:§6.2`, `spec:§6.3` |
| TC-TASK-84 | E-TASK / NEEDS-TRIAGE × `unlink` | char | cli | NEEDS-TRIAGE task → `unlink` present then absent link → pin both | `SS-38` |
| TC-TASK-85 | E-TASK / DONE × `park --why` | contract | unit | DONE task → `park <id> --why r` → the composed message, `#NN is DONE and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, JSON code `constraint`, exit 1 — the verb's status pre-check speaks first; the `parked` CHECK stays the backstop | `spec:§5.5` |
| TC-TASK-86 | E-TASK / DONE × `unpark` | char | cli | DONE task → `unpark <id>` → pin the repeat-of-an-already-holding-effect outcome | `SS-35` |
| TC-TASK-87 | E-TASK / DONE × `edit` field flags | contract | cli | DONE task → `edit <id> --title T2` → rewritten and logged; `edit` never touches statuses | `spec:§6.2` |
| TC-TASK-88 | E-TASK / DONE × `edit --epic SLUG` | contract | cli | DONE task, ACTIVE epic E → `edit <id> --epic E` → re-homed, status still DONE | `spec:§6.2` |
| TC-TASK-89 | E-TASK / DONE × `edit --detach` | contract | cli | DONE task homed to an epic → `edit <id> --detach` → `epic` NULL | `spec:§6.2` |
| TC-TASK-90 | E-TASK / DONE × `rel add` (as target) | contract | cli | target task in DONE → `rel add A depends B` → **allowed**; the refusal names DUPLICATE and LABEL only | `spec:§5.6` |
| TC-TASK-91 | E-TASK / DONE × `rel rm` | char | cli | edge whose target is DONE → `rel rm`, then a nonexistent edge → pin both | `SS-38` |
| TC-TASK-92 | E-TASK / DONE × `link` | contract | cli | DONE task → `link` an existing file → allowed; missing file → exit 1 | `spec:§6.2`, `spec:§6.3` |
| TC-TASK-93 | E-TASK / DONE × `unlink` | char | cli | DONE task → `unlink` present then absent link → pin both | `SS-38` |
| TC-TASK-94 | E-TASK / WONT-DO × `park --why` | contract | unit | WONT-DO task → `park <id> --why r` → the composed message, `#NN is WONT-DO and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, JSON code `constraint`, exit 1 — the verb's status pre-check speaks first; the `parked` CHECK stays the backstop | `spec:§5.5` |
| TC-TASK-95 | E-TASK / WONT-DO × `unpark` | char | cli | WONT-DO task → `unpark <id>` → pin the outcome | `SS-35` |
| TC-TASK-96 | E-TASK / WONT-DO × `edit` field flags | contract | cli | WONT-DO task → `edit <id> --title T2` → rewritten and logged, status untouched | `spec:§6.2` |
| TC-TASK-97 | E-TASK / WONT-DO × `edit --epic SLUG` | contract | cli | WONT-DO task → `edit <id> --epic E` (E ACTIVE) → re-homed | `spec:§6.2` |
| TC-TASK-98 | E-TASK / WONT-DO × `edit --detach` | contract | cli | homed WONT-DO task → `edit <id> --detach` → `epic` NULL | `spec:§6.2` |
| TC-TASK-99 | E-TASK / WONT-DO × `rel add` (as target) | contract | cli | target in WONT-DO → `rel add A supersedes B` → allowed, as for DONE | `spec:§5.6` |
| TC-TASK-100 | E-TASK / WONT-DO × `rel rm` | char | cli | edge whose target is WONT-DO → `rel rm`, then a nonexistent edge → pin both | `SS-38` |
| TC-TASK-101 | E-TASK / WONT-DO × `link` | contract | cli | WONT-DO task → `link` an existing file → allowed; missing file → exit 1 | `spec:§6.2`, `spec:§6.3` |
| TC-TASK-102 | E-TASK / WONT-DO × `unlink` | char | cli | WONT-DO task → `unlink` present then absent link → pin both | `SS-38` |
| TC-TASK-103 | E-TASK / DUPLICATE × `park --why` | contract | unit | DUPLICATE task → `park <id> --why r` → the composed message, `#NN is DUPLICATE and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, JSON code `constraint`, exit 1 — the verb's status pre-check speaks first; the `parked` CHECK stays the backstop | `spec:§5.5` |
| TC-TASK-104 | E-TASK / DUPLICATE × `unpark` | char | cli | DUPLICATE task → `unpark <id>` → pin the outcome | `SS-35` |
| TC-TASK-105 | E-TASK / DUPLICATE × `edit` field flags | contract | cli | DUPLICATE task → `edit <id> --title T2` → rewritten and logged, status untouched | `spec:§6.2` |
| TC-TASK-106 | E-TASK / DUPLICATE × `edit --epic SLUG` | contract | cli | DUPLICATE task → `edit <id> --epic E` (E ACTIVE) → re-homed | `spec:§6.2` |
| TC-TASK-107 | E-TASK / DUPLICATE × `edit --detach` | contract | cli | homed DUPLICATE task → `edit <id> --detach` → `epic` NULL | `spec:§6.2` |
| TC-TASK-108 | E-TASK / DUPLICATE × `rel add` (as target) | contract | cli | target in DUPLICATE → `rel add A depends B` → verb-level refusal, exit 1 (a DUPLICATE target masks its canonical) | `spec:§5.6`, `spec:§6.2` |
| TC-TASK-109 | E-TASK / DUPLICATE × `rel rm` | char | cli | an existing edge whose target is DUPLICATE (created before the target became one) → `rel rm` → pin: no status guard on removal | `SS-38` |
| TC-TASK-110 | E-TASK / DUPLICATE × `link` | contract | cli | DUPLICATE task → `link` an existing file → allowed; missing file → exit 1 | `spec:§6.2`, `spec:§6.3` |
| TC-TASK-111 | E-TASK / DUPLICATE × `unlink` | char | cli | DUPLICATE task → `unlink` present then absent link → pin both | `SS-38` |
| TC-TASK-112 | E-TASK / LABEL × `park --why` | contract | unit | LABEL row → `park <id> --why r` → the composed message, `#NN is LABEL and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, JSON code `constraint`, exit 1 — the verb's status pre-check speaks first; the `parked` CHECK stays the backstop | `spec:§5.5` |
| TC-TASK-113 | E-TASK / LABEL × `unpark` | char | cli | LABEL row → `unpark <id>` → pin the outcome | `SS-35` |
| TC-TASK-114 | E-TASK / LABEL × `edit` field flags | contract | cli | LABEL row → `edit <id> --title T2` → rewritten and logged, status still LABEL | `spec:§6.2` |
| TC-TASK-115 | E-TASK / LABEL × `edit --epic SLUG` | contract | cli | LABEL row → `edit <id> --epic E` (E ACTIVE) → re-homed | `spec:§6.2` |
| TC-TASK-116 | E-TASK / LABEL × `edit --detach` | contract | cli | homed LABEL row → `edit <id> --detach` → `epic` NULL | `spec:§6.2` |
| TC-TASK-117 | E-TASK / LABEL × `rel add` (as target) | contract | cli | target is a LABEL row → `rel add A depends B` → verb-level refusal, exit 1 (a LABEL can never become terminal) | `spec:§5.6`, `spec:§6.2` |
| TC-TASK-118 | E-TASK / LABEL × `rel rm` | char | cli | an existing edge whose target is a LABEL row → `rel rm` → pin: no status guard on removal | `SS-38` |
| TC-TASK-119 | E-TASK / LABEL × `link` | contract | cli | LABEL row → `link` an existing file → allowed; missing file → exit 1 | `spec:§6.2`, `spec:§6.3` |
| TC-TASK-120 | E-TASK / LABEL × `unlink` | char | cli | LABEL row → `unlink` present then absent link → pin both | `SS-38` |

**Table 3 — what the reference §5.5.2 states beneath its table, and the
`parked` and `edit` rules the cells rest on.**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-TASK-121 | E-TASK / §5.5.2 note on `parked` and `edit` | char | cli | parked OPEN task → `edit <id> --title T2`, then `edit <id> --epic E`, then `edit <id> --detach` → pin whether `parked` survives each; only status transitions are stated to clear it | `SS-8` |
| TC-TASK-122 | E-TASK / §5.5.2 note on `updated_at` | char | cli | task touched by `park`, `unpark`, `link`, `rel add` and `set-status` in turn → pin which operations bump `updated_at` | `SS-9` |
| TC-TASK-123 | E-TASK / OPEN × `edit` field flags (flag-presence boundary) | contract | cli | OPEN task with a non-empty title → `edit <id> --title ""` → the flag counts as not given: nothing set, nothing cleared | `spec:§6.1`, `spec:§6.2` |
| TC-TASK-124 | E-TASK / OPEN × `edit` field flags (`no-change`) | contract | cli | OPEN task with title T → `edit <id> --title T` → refused `no-change`, exit 1 | `spec:§6.1`, `spec:§6.2` |
| TC-TASK-125 | E-TASK / OPEN × `edit --detach` (stated exemption) | contract | cli | already-unhomed OPEN task → `edit <id> --detach` → succeeds and logs an `edit` event with empty old and new values — the stated exemption from `no-change` | `spec:§6.1`, `spec:§6.2`, `SS-35` |
| TC-TASK-126 | E-TASK / invariant (d) — auto-unpark | contract | cli | parked OPEN task → `set-status <id> IN-REVIEW` → `parked` cleared automatically and the clearing is events-logged | `spec:§5.5` |
| TC-TASK-127 | E-TASK / invariant (d) — close-out | contract | cli | parked OPEN task → `set-status <id> DONE --note n` → succeeds: the transition clears `parked` first, so the `parked` CHECK is never tripped on close-out | `spec:§5.5` |
| TC-TASK-128 | E-TASK / OPEN × `park --why` (payload destination) | contract | cli | OPEN task → `park <id> --why r` → the `--why` text lands in the `parked` column, the CHECK being what states it (contrast `SS-52`'s three destinations, which no section states and whose observed columns the reference now records) | `spec:§5.5`, `spec:§6.2` |

**Table 4 — the terminal-epic guard cells (`spec:§6.4`).** A terminal epic is
CLOSED or DISSOLVED; the guard renders `{"error":{"code":"terminal"}}`, exit 1.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-TASK-129 | E-TASK / OPEN × `edit --epic SLUG` (terminal target) | contract | cli | OPEN task, CLOSED epic E → `edit <id> --epic E` → `terminal` code, exit 1 | `spec:§6.4` |
| TC-TASK-130 | E-TASK / OPEN × `edit --epic SLUG` (terminal target) | contract | cli | OPEN task, DISSOLVED epic E → `edit <id> --epic E` → `terminal` code, exit 1 | `spec:§6.4` |
| TC-TASK-131 | E-TASK / OPEN × `edit --detach` (terminal home) | contract | cli | OPEN task homed to a CLOSED epic → `edit <id> --detach` → allowed, exit 0 — detach is explicitly permitted from a terminal epic | `spec:§6.4` |
| TC-TASK-132 | E-TASK / DONE × `reopen --why` (terminal home) | contract | cli | DONE task homed to a CLOSED epic → `reopen <id> --why r` → `terminal` code, exit 1; the refusal names `edit <id> --detach` as the repair | `spec:§6.4` |
| TC-TASK-133 | E-TASK / WONT-DO × `reopen --why` (terminal home) | contract | cli | WONT-DO task homed to a terminal epic → `reopen <id> --why r` → `terminal` code, exit 1 | `spec:§6.4` |
| TC-TASK-134 | E-TASK / DUPLICATE × `reopen --why` (terminal home) | contract | cli | DUPLICATE task homed to a terminal epic → `reopen <id> --why r` → `terminal` code, exit 1, and neither `dup_of` nor the `duplicates` link is cleared | `spec:§5.6`, `spec:§6.4` |

**Table 5 — Creation, identity and lifetime (the reference §5.5 fields 1, 5,
6, 7).** The `create --status` partition is the one declared in the preamble;
bulk creation defers to the reference §10 by a single row (P1).

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-TASK-135 | E-TASK / Creation | contract | cli | empty tracker → `create --title T` → task lands **NEEDS-TRIAGE**, the stated default, and the verb prints `#NN` | `spec:§6.2` |
| TC-TASK-136 | E-TASK / Creation | contract | cli | `create --title T --status OPEN` → status OPEN | `spec:§6.2` |
| TC-TASK-137 | E-TASK / Creation | contract | cli | `create --title T --status IN-REVIEW` → status IN-REVIEW | `spec:§6.2` |
| TC-TASK-138 | E-TASK / Creation | contract | cli | `create --title T --status NEEDS-TRIAGE` → status NEEDS-TRIAGE (explicit spelling of the default) | `spec:§6.2` |
| TC-TASK-139 | E-TASK / Creation (terminal class) | contract | cli | `create --title T --status DONE` → refused; terminal statuses at creation exist only via `import` | `spec:§6.2` |
| TC-TASK-140 | E-TASK / Creation (terminal class) | contract | cli | `create --title T --status WONT-DO` → refused, same reason | `spec:§6.2` |
| TC-TASK-141 | E-TASK / Creation (terminal class) | contract | cli | `create --title T --status DUPLICATE` → refused, same reason (and `create` offers no `--dup-of`) | `spec:§5.5`, `spec:§6.2` |
| TC-TASK-142 | E-TASK / Creation (LABEL class) | contract | cli | `create --title T --status LABEL` → refused; LABEL is outside the signature's enumerated set and `--label` is its only door | `spec:§5.5`, `spec:§6.2` |
| TC-TASK-143 | E-TASK / Creation (`--label`) | contract | cli | `create --title T --label` → a LABEL marker row is created, exit 0 | `spec:§5.5`, `spec:§6.2` |
| TC-TASK-144 | E-TASK / Lifetime (LABEL is reachable exactly once) | contract | cli | LABEL row created by `create --label` → every later `set-status` attempt (Table 1) → the row never leaves LABEL; the marker has no lifecycle | `spec:§5`, `spec:§5.5` |
| TC-TASK-145 | E-TASK / Creation (`--epic`) | contract | cli | ACTIVE epic E → `create --title T --epic E` → task homed to E | `spec:§6.2` |
| TC-TASK-146 | E-TASK / Creation (`--note`) | char | cli | `create --title T --note N` → pin which column receives N (`status_note` is the only candidate the table declares) | `SS-52` |
| TC-TASK-147 | E-TASK / Identity (AUTOINCREMENT) | contract | unit | tasks created to id N, the highest terminal-closed → `create` again → the new id is N+1 and no earlier id is ever reused | `spec:§4`, `spec:§5.5` |
| TC-TASK-148 | E-TASK / Identity (reference form) | contract | cli | task `#14` → `show #14` and `show 14` → both resolve the same task, the bare integer being accepted because an unquoted `#` starts a shell comment | `spec:§4` |
| TC-TASK-149 | E-TASK / Identity (JSON rendering) | contract | cli | task 14 → any JSON payload naming it → the id renders as the string `"#14"`, never a bare integer | `spec:§4` |
| TC-TASK-150 | E-TASK / Identity (reference form) | contract | fuzz | seed family over the `<ref>` positional: `#14`, `14`, `#`, `#0`, a leading-zero spelling, a non-numeric remainder, an over-long digit run | `spec:§4` |
| TC-TASK-151 | E-TASK / Creation (bulk producers) | contract | cli | one case deferring to the reference §10: `import`, `load` and the §8.6 migration rebuild reach `tasks` without walking `create`, and their per-producer enumeration lives there | `spec:§6.2`, `spec:§8.5`, `spec:§8.6` |
| TC-TASK-152 | E-TASK / invariant (e) — import events obligation | contract | cli | corpus carrying one terminal and one non-terminal task → `import` → **one `import` events row per imported task, whatever its status** | `spec:§10` |
| TC-TASK-153 | E-TASK / invariant (e) — R12 matching event | contract | unit | the ratified existence test: a DONE task with **no** `set-status` and no `import` events row at all → `verify` → R12 red; the paired arm pins the stated residue — a DONE task whose only trail is a bare `set-status` row passes, the detail correlation being scoped to epics | `spec:§7 R12` (rev 3.69), amendment `r12-scopes-detail-correlation-to-epics`, `#146` |
| TC-TASK-154 | E-TASK / Publication note (§14) | contract | cli | task created with a distinctive `title`, `status_note` and `parked` reason → `dump` and `state` → all three texts appear in the tracked pair, permanently thereafter | `spec:§14` |
| TC-TASK-155 | E-TASK / Deletion | contract | unit | any task row → a raw `DELETE FROM tasks` → the BEFORE DELETE refusal trigger aborts; no verb offers deletion, WONT-DO being the disposal route | `spec:§5`, `spec:§5.5` |

**Table 6 — value domains (P3) and their boundaries (P4).**

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-TASK-156 | E-TASK / `status_note` domain — flag absent | contract | cli | OPEN task → `set-status <id> DONE` with no `--note` → the CHECK `status NOT IN ('DONE','WONT-DO') OR status_note <> ''` aborts, exit 1 (refusal topic only; the message defect is task #96's regression case) | `spec:§5.5`, `spec:§6.3` |
| TC-TASK-157 | E-TASK / `status_note` domain — empty string | contract | cli | OPEN task → `set-status <id> DONE --note ""` → refused; the empty string is the absent-flag sentinel and cannot satisfy `status_note <> ''` | `spec:§5.5` |
| TC-TASK-158 | E-TASK / `status_note` domain — minimal non-empty | contract | cli | OPEN task → `set-status <id> DONE --note "x"` → accepted, exit 0: one character is on the permitted side of the boundary | `spec:§5.5` |
| TC-TASK-159 | E-TASK / `status_note` domain — WONT-DO side | contract | cli | OPEN task → `set-status <id> WONT-DO` with no `--note` → CHECK aborts, exit 1 | `spec:§5.5` |
| TC-TASK-160 | E-TASK / `status_note` domain — DUPLICATE is outside the CHECK | contract | cli | OPEN task, canonical C → `set-status <id> DUPLICATE --dup-of C` with **no** `--note` → accepted: the CHECK names DONE and WONT-DO only | `spec:§5.5` |
| TC-TASK-161 | E-TASK / `title` CHECK — empty | contract | cli | `create --title ""` → the non-empty `title` CHECK aborts, exit 1 | `spec:§5.5` |
| TC-TASK-162 | E-TASK / `title` CHECK — minimal non-empty | contract | cli | `create --title "x"` → accepted, exit 0 | `spec:§5.5` |
| TC-TASK-163 | E-TASK / `--dup-of` domain — a DUPLICATE target | contract | cli | task D already DUPLICATE → `set-status <id> DUPLICATE --dup-of D` → verb-level refusal, exit 1 (no chains or cycles), and R7 re-checks the same rule | `spec:§5.5`, `spec:§7` |
| TC-TASK-164 | E-TASK / `--dup-of` domain — the task itself | contract | unit | task N → `set-status N DUPLICATE --dup-of N` → the CHECK `dup_of IS NULL OR dup_of <> id` aborts, exit 1 | `spec:§5.5` |
| TC-TASK-165 | E-TASK / `--dup-of` domain — a nonexistent id | contract | cli | no task 9999 → `set-status <id> DUPLICATE --dup-of 9999` → exit 1; `dup_of` is a FK to `tasks(id)` and that is the stated gate | `spec:§5.5` |
| TC-TASK-166 | E-TASK / `--dup-of` domain — flag absent | contract | cli | OPEN task → `set-status <id> DUPLICATE` → the **verb** refuses first, exit 1, JSON code `usage`, with a composed message; the CHECK `(status='DUPLICATE') = (dup_of IS NOT NULL)` is the backstop that binds any other process | `spec:§5.5`, `audit:first-pass §2.3 (C-4)` |
| TC-TASK-201 | `#152` — E-TASK / `--dup-of` domain — a LATER task | contract | cli | tasks 1 and 2 → `set-status 1 DUPLICATE --dup-of 2` → the verb refuses the forward reference (exit 1) naming both ids and the repair, no row and no edge written; the same pair the other way round is accepted and its dump rebuilds (`load --force`, `verify` green) — the bound `docs/migration-guide.md` §3 documents for the import door, now at the verb door too | `#152`, `spec:§6.2` (rev 3.73), `spec:§5.5` |
| TC-TASK-202 | E-TASK / `show <task>` — sites 1 and 2 | contract | cli | a `title` carrying `U+202E` beside real text and a `status_note` carrying `U+001B` each render escaped, on their own lines, the rest of each line byte-identical, and no member of the set survives anywhere in the render. AND THE LINE-SEPARATOR LEG: a title planted through an ordinary `create --title` carrying `U+2028`, which no write door refuses, is admitted at exit 0, stored verbatim, and renders `\u{2028}` on ONE line — the assertion that the single-line invariant is enforced at the sink and not assumed | `#183`, `#198`, `spec:§11.1` |
| TC-TASK-203 | E-TASK / `list` and `ready` — site 8 | contract | cli | the same bidi-bearing title renders escaped on one line under both verbs, and a lawful title carrying `>` renders byte-identically to today — nothing outside the set is escaped, which is the half that distinguishes this rule from one that escapes everything non-ASCII | `#183`, `spec:§11.1` |
| TC-TASK-204 | `#272` — E-TASK / `edit` — the task branch's note doors | contract | unit | task whose `status_note` is empty → `edit <id> --append-note N` → the column carries `N` alone, no leading separator; on a non-empty column the same call writes `old --- N`, a second append chains a second ` --- `, and appending text the note already ends with still writes (no `no-change` refusal is reachable through this flag); the stored value grows while the `edit` event's `detail` stays `note: <40-rune prefix>…→<40-rune prefix>…` — §5.9's bound is a LOG bound, not a column bound. The separator is that one inline token because §8.1 refuses every C0 control character at every text door | `#272`, `spec:§6.2`, `spec:§8.1` |
| TC-TASK-205 | `#272` — E-TASK / `edit` — the note flags' refusals | contract | cli | `edit <id> --note X --append-note Y` → `usage`, exit 1, `--note and --append-note are mutually exclusive`, nothing written; a given-but-blank `--append-note` takes the blank-overwrite message, a control character and an invalid UTF-8 byte their own §8.1 codes; a **story** and an **epic** reference carrying `--append-note` refuse `usage` with the whole-foreign-set message, now widened by the flag | `#272`, `spec:§6.2`, `spec:§8.1` |
| TC-TASK-206 | `#292` — E-TASK / `create --story` | contract | cli | `create --title T --epic SLUG --story S1` on an epic holding S1 → exit 0, the dump's `tasks` row carrying the pair `(epic, story)`; each refusal writes nothing: `--story` with no `--epic` on the same command → `usage`, exit 1, `needs an epic`; a value that is not `S<number>` → `usage`; a story the epic does not hold → `not-found` (`no story S9 in epic …`), screened before the insert rather than left to the `(epic, story)` foreign key | `spec:§6.2`, `spec:§5.5`, `#292` |
| TC-TASK-207 | `#292` — E-TASK / `edit --story` | contract | cli | a task in an epic → `edit <id> --story S2` re-homes it inside that epic and logs `story: S1→S2`; an unattributed task's first attribution logs the empty old side, `story: →S1`; the same story again → `no-change`; an epicless task → `edit <id> --story S1` → `usage`, exit 1, `needs an epic`, while `edit <id> --epic SLUG --story S1` lands the pair in one command; a story the stored or given epic does not hold → `not-found` | `spec:§6.2`, `#292` |
| TC-TASK-208 | `#292` — E-TASK / `edit --detach` × a task carrying a story | contract | cli | `edit <id> --detach` on a task carrying `(epic, story)` → both columns NULL in one write, the event reading `epic: SLUG→; story: SID→`, `show` printing neither token and `--json` carrying no `story` key; `edit <id> --story S1 --detach` → `usage`, exit 1, `mutually exclusive`, nothing written (amendment `moving-the-epic-never-carries-the-story`); a story reference and an epic reference given `--story` → `usage`, the whole-foreign-set message `TC-EPIC-178` pins | `spec:§6.2`, `#292` |
| TC-TASK-209 | `#344` — E-TASK / `edit --epic` × a task carrying a story | contract | cli | a task carrying story S1 of epic A → `edit <id> --epic B` alone → `usage`, exit 1, the message naming the stored story and the two spellings that say what happens to it (`--epic SLUG --story SID`, `--detach`), the row unchanged; `edit <id> --epic B --story S2` then moves the pair: the stored id is scoped to the old epic, so it is never kept, guessed or cleared silently (amendment `moving-the-epic-never-carries-the-story`) | `spec:§6.2`, `#344` |
| TC-TASK-167 | E-TASK / invariant (c) — exit-note trigger message | contract | cli | IN-REVIEW task → `set-status <id> OPEN` with no `--note` → exit 1 with the trigger's own text, `leaving IN-REVIEW requires the owner verdict in --note` (the schema gives this trigger its message, so it is not §6.3-illustrative) | `spec:§5` |
| TC-TASK-168 | E-TASK / §2 `X:check` token as it lands on a task | contract | cli | DONE task → `park <id> --why r` → the composed message, `#NN is DONE and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, JSON code `constraint`, exit 1 — no driver text, no predicate source, no extended code. The row was `char` while no section stated a shape and the reference merely recorded the driver's; §6.1's constraint-class rule now states one for this door, so the class is `contract` (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28). The `parked` CHECK stays the backstop for every other writer | `spec:§6.1`, `SS-26`, `audit:second-pass §3` |

**Table 7 — observation (the reference §5.5.3).** `ready` is the `v_ready`
view: OPEN, unparked, every `depends` target in DONE/WONT-DO/DUPLICATE, id
ASC. The P3 partition over the view's terminal set is {DONE, WONT-DO,
DUPLICATE} accepted against {OPEN, IN-REVIEW, NEEDS-TRIAGE, LABEL} not; the
P4 boundaries are `prime_cap` at the cap and cap+1.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-TASK-169 | E-TASK / §5.5.3 — LABEL hidden from `list` | contract | cli | a LABEL row and an OPEN task → `list` → the LABEL row is absent; `v_backlog` excludes it by its own `WHERE status <> 'LABEL'` | `spec:§5`, `spec:§5.5` |
| TC-TASK-170 | E-TASK / §5.5.3 — LABEL hidden from `ready` | contract | cli | a LABEL row → `ready` → absent | `spec:§5`, `spec:§5.5` |
| TC-TASK-171 | E-TASK / §5.5.3 — `ready` admits OPEN only | contract | cli | IN-REVIEW and NEEDS-TRIAGE tasks with no dependencies → `ready` → neither appears | `spec:§6.2` |
| TC-TASK-172 | E-TASK / §5.5.3 — `ready` excludes parked | contract | cli | parked OPEN task → `ready` → absent; `unpark` then `ready` → present | `spec:§6.2` |
| TC-TASK-173 | E-TASK / §5.5.3 — `depends` target OPEN | contract | cli | A OPEN depends on B OPEN → `ready` → A absent | `spec:§6.2` |
| TC-TASK-174 | E-TASK / §5.5.3 — `depends` target DONE | contract | cli | A OPEN depends on B DONE → `ready` → A present | `spec:§6.2` |
| TC-TASK-175 | E-TASK / §5.5.3 — `depends` target WONT-DO | contract | cli | A OPEN depends on B WONT-DO → `ready` → A present | `spec:§6.2` |
| TC-TASK-176 | E-TASK / §5.5.3 — `depends` target DUPLICATE | contract | cli | A OPEN depends on B, B then set DUPLICATE → `ready` → A present | `spec:§6.2` |
| TC-TASK-177 | E-TASK / §5.5.3 — `depends` target NEEDS-TRIAGE | contract | cli | A OPEN depends on B NEEDS-TRIAGE → `ready` → A absent (boundary of the view's terminal set) | `spec:§6.2` |
| TC-TASK-178 | E-TASK / §5.5.3 — `depends` target IN-REVIEW | contract | cli | A OPEN depends on B IN-REVIEW → `ready` → A absent | `spec:§6.2` |
| TC-TASK-179 | E-TASK / §5.5.3 note — a `depends` edge onto a LABEL row | contract | cli | LABEL row L → `rel add A depends L` → refused, so no enumerated producer can create the permanent-suppression state; LABEL is not in `v_ready`'s terminal set | `spec:§5`, `spec:§5.6`, `spec:§6.2` |
| TC-TASK-180 | E-TASK / §5.5.3 — `ready` ordering | contract | cli | several ready tasks created out of id order → `ready` → id ASC | `spec:§6.2` |
| TC-TASK-181 | E-TASK / §5.5.3 — `ready --epic` | contract | cli | ready tasks in two epics → `ready --epic E` → only E's | `spec:§6.2` |
| TC-TASK-182 | E-TASK / §5.5.3 — `list --status` | char | cli | tasks in several statuses → `list --status OPEN` → pin what the flag admits, and whether more than one value is accepted | `SS-58` |
| TC-TASK-183 | E-TASK / §5.5.3 — `list --parked` | char | cli | parked and unparked tasks → `list --parked` → pin whether the flag restricts to parked rows or merely includes them | `SS-58` |
| TC-TASK-184 | E-TASK / §5.5.3 — `list --labels` | char | cli | a LABEL row → `list --labels` → pin whether the flag is the door back to the rows §5.5 hides | `SS-58` |
| TC-TASK-185 | E-TASK / §5.5.3 — `list` ordering | char | cli | tasks created out of order → `list` → pin the order; `v_backlog`'s `ORDER BY id` is the view's property and no section ties the verb to it | `SS-48` |
| TC-TASK-186 | E-TASK / §5.5.3 — `list` default membership | char | cli | one OPEN and one DONE task → bare `list` → pin whether terminal tasks appear by default | `SS-21` |
| TC-TASK-187 | E-TASK / §5.5.3 — `show <ref>` artifact lines | contract | cli | task with two links → `show #NN` → each artifact rendered `class[@scope]:relpath (role)` | `spec:§6.2` |
| TC-TASK-188 | E-TASK / §5.5.3 — `show <ref>` archived marking | contract | cli | task with an archived link → `show #NN` → that line reads `(role, archived)` | `spec:§6.2` |
| TC-TASK-189 | E-TASK / §5.5.3 — `show <ref>` artifact ordering | contract | cli | task with links across two classes, two scopes and several relpaths → `show #NN` → ordered class → scope → relpath | `spec:§6.2` |
| TC-TASK-190 | E-TASK / §5.5.3 — `log <ref>` | contract | cli | task with several events → `log #NN` → the task's events, filtered to that entity | `spec:§6.2` |
| TC-TASK-191 | E-TASK / §5.5.3 — `log --limit N` | contract | cli | task with five events → `log #NN --limit 2` → two rows | `spec:§6.2` |
| TC-TASK-192 | E-TASK / §5.5.3 — `prime.triage[]` | contract | cli | NEEDS-TRIAGE and OPEN tasks → `prime` → `triage[]` carries the NEEDS-TRIAGE queue only | `spec:§6.2`, `spec:§11.1` |
| TC-TASK-193 | E-TASK / §5.5.3 — `prime.in_review[]` | contract | cli | an IN-REVIEW task → `prime` → it appears in `in_review[]` | `spec:§6.2`, `spec:§11.1` |
| TC-TASK-194 | E-TASK / §5.5.3 — `prime.ready[]` | contract | cli | a ready and a parked OPEN task → `prime` → only the ready one is in `ready[]` | `spec:§6.2`, `spec:§11.1` |
| TC-TASK-195 | E-TASK / §5.5.3 — `prime_cap` at the cap | contract | cli | exactly `prime_cap` (default 20) ready tasks → `prime` → `ready[]` holds 20 and `totals` reports 20 | `spec:§11.1` |
| TC-TASK-196 | E-TASK / §5.5.3 — `prime_cap` at cap+1 | contract | cli | 21 ready tasks → `prime` → `ready[]` holds 20, `totals` reports 21, and `totals{}` is the authoritative count | `spec:§11.1` |
| TC-TASK-197 | E-TASK / §5.5.3 — capped-list order | contract | cli | 21 ready tasks created out of id order → `prime` → the capped list is the first 20 in id ASC | `spec:§11.1` |
| TC-TASK-198 | E-TASK / §5.5.3 — `totals.parked` | contract | cli | three parked tasks → `prime` → `totals` carries a `parked` count of 3 | `spec:§11.1` |
| TC-TASK-199 | E-TASK / §5.5.3 — R13 | contract | cli | OPEN task with no epic and no `home` link → `verify` → R13 reports it, advisory | `spec:§7` |
| TC-TASK-200 | E-TASK / §5.5.3 — R13, archived home | contract | cli | OPEN task with no epic whose only `home` link is archived → `verify` → R13 still reports it; an archived home does not count | `spec:§7` |
| TC-TASK-210 | `#344` — E-TASK / §5.5.3 — R13 asks only of the standalone task | contract | cli | two OPEN tasks, neither with a `home` link, one carrying an epic → `verify` → R13 silent on the epic-scoped one and reporting the other as `standalone OPEN task #NN has no home link`; `edit <id> --detach` on the first → `verify` → R13 reports both (amendment `r13-watches-the-standalone-task`) | `spec:§7`, `#344` |
| TC-TASK-211 | `#344` — E-TASK / `create --home` | contract | cli | `create --title T --status OPEN --home CLASS:RELPATH` naming a registered class and an existing file → exit 0, stdout the new id alone (`{"ref":"#NN"}` under `--json`); one task, one live `home` link whose note is empty, a `create` and then a `link` event on the task, `show` listing the artifact, R13 silent on it. An empty `--home` is the absent flag; an epic-scoped task and a LABEL row take a home as `link` would give them one | `spec:§6.2`, `spec:§7`, `#344` |
| TC-TASK-212 | `#344` — E-TASK / `create --home` — a reference that refuses | contract | cli | `create --title T --home <ref>` with an unregistered class, a dangling non-ephemeral path, a path escaping its root, a `<` glyph, a token that is no artifact reference, a blank value, a control character → each exit 1 in `link`'s own §6.1 code and message, and **no** task row, artifact row or event lands: the transaction is one. A call also wrong in a flag `create` itself owns answers for that flag; an ephemeral class is existence-exempt as at `link` | `spec:§6.2`, `spec:§6.1`, `#344` |
| TC-TASK-213 | `#499` — E-TASK / `create --depends` / `--relates` | contract | unit | `create --title T --status OPEN --relates 1 --depends 1 --depends #2` → exit 0, stdout the new id alone; `task_links` holds depends→1, depends→2, relates→1 from the new task; its events are `create` then one `rel` event per edge, depends first; the new task is absent from `v_ready` while a depends target is open (amendment `create-records-its-relations`) | `spec:§6.2`, `#499` |
| TC-TASK-214 | `#499` — E-TASK / `create --depends` / `--relates` — a refused edge | contract | unit | a missing target refuses `not-found`, a LABEL depends target `bad-target`, the same edge named twice `constraint`, a malformed id `usage`, each at exit 1; after the four refusals the instance holds no new task row, and an empty occurrence is the absent flag (amendment `create-records-its-relations`) | `spec:§6.2`, `#499` |
| TC-TASK-215 | `#500` — E-TASK / `show` prints the relations | contract | unit | `show <task>` prints one `  relations: TYPE #NN (STATUS)` line per edge the task holds, then `  relations: TYPE (inbound) #NN (STATUS)` per directed edge another task holds to it, a `relates` edge unmarked from either end, each group by type then id, a non-empty edge note after ` — `; `show --json` carries the same edges as a `relations` array of `{type, task, status, inbound, note}`, `[]` for a task with no edge (amendment `show-prints-the-relations`) | `spec:§6.2`, `#500` |
| TC-TASK-216 | `#503` — E-TASK / `list --story` | contract | unit | tasks in epic E, two attributed to S1, one to S2, one with no story → `list --epic E --story S1` lists only the two S1 tasks; `--story S1` without `--epic` and `--story X1` are refused `usage`, `--epic E --story S9` is refused `not-found`, nothing on stdout; `list --json` carries `story` on the attributed rows and omits it on the unattributed one (amendment `list-filters-by-story`) | `spec:§6.2`, `#503` |
| TC-TASK-217 | `#519` — E-TASK / the `list --status` refusal names the way | contract | unit | `list --status IN-PROGRESS`, `PARKED` and `TODO` are each refused `usage` at exit 1, and the message names `strk epic show SLUG`, `--parked` and `strk ready` | spec:§6.2 |
| TC-TASK-218 | `#519` — E-TASK / the `set-status` target refusal names the way | contract | unit | `set-status N IN-PROGRESS` on an OPEN task is refused `constraint` at exit 1, and the message names `strk story start SLUG SID` and `strk park ID` | spec:§6.2 |

### 3.6 TC-TLINK — E-TLINK (the reference §5.6)

E-TLINK is **not stateful**: a link row exists or it does not, so there is no
transition table and no `self`/`n/a` cell to cover. Coverage is over the
composite identity `(from_task, to_task, type)`, the four-value `type`
domain, the three creation refusals — two verb-level (`X:verb`, exit 1) and
one schema-level (`X:check`) — the four invariants, the two deletion routes,
and the reference §5.6.1's two reports. P3 partitions declared here: the
`type` domain — {`depends`, `supersedes`} (cycle-guarded and target-guarded),
{`relates`} (symmetric and unguarded), {`duplicates`} (not offered by `rel`
at all), {a value outside the four} (CHECK on `type`); and the
`depends`/`supersedes` **target-status** domain — {LABEL, DUPLICATE} refused
against {OPEN, IN-REVIEW, NEEDS-TRIAGE, DONE, WONT-DO} accepted, whose
task-side cells are TC-TASK-63/72/81/90/99/108/117. P4 boundaries: the third
component of the primary key (same pair, different type), the self-link at
the `from_task <> to_task` CHECK, and the type-scope edge where `relates`
sits opposite the two guarded types. Per P7 the SS-38 edge-case cluster —
`rel rm` of an edge that does not exist, and the unguarded **source**
endpoint — is pinned by `char` cases, never asserted. Its declared
multiplicity over `E-TLINK / the source endpoint's absent guard` is **two**:
one representative per status class the target-side guard refuses, LABEL
(TC-TLINK-35) and DUPLICATE (TC-TLINK-36), the two classes the target-status
partition above names — the question being whether the same status is
refused in the source position, which one representative cannot answer for
both. The `rel rm` half is a different cell and carries one row
(TC-TLINK-37).

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-TLINK-01 | E-TLINK / Identity — composite PK | contract | unit | `rel add A depends B` → repeat the same call → the second is refused by the verb pre-check `refuseExistingEdge` (`internal/verb/relations.go`), a `X:verb` abort, code `constraint`, exit 1, the composed message naming both endpoints and the type and pointing at `rel rm`; the composite PRIMARY KEY on `(from_task, to_task, type)` stays the backstop and its raw text is not surfaced | `spec:§5.6`, `spec:§6.1` |
| TC-TLINK-02 | E-TLINK / Identity — PK third component | contract | cli | `rel add A depends B` then `rel add A relates B` → both accepted; two rows exist for the same ordered pair | `spec:§5.6` |
| TC-TLINK-03 | E-TLINK / `type` domain — `depends` | contract | cli | tasks A, B → `rel add A depends B` → row created with `type='depends'`, exit 0 | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-04 | E-TLINK / `type` domain — `relates` | contract | cli | tasks A, B → `rel add A relates B` → row created with `type='relates'`, exit 0 | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-05 | E-TLINK / `type` domain — `supersedes` | contract | cli | tasks A, B → `rel add A supersedes B` → row created with `type='supersedes'`, exit 0 | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-06 | E-TLINK / invariant (b) — `rel` does not offer `duplicates` | contract | cli | tasks A, B → `rel add A duplicates B` → refused, exit 1; the type is written only by `set-status --dup-of` | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-07 | E-TLINK / invariant (b) — removal is `reopen`'s alone | contract | cli | a `duplicates` row written by `set-status --dup-of` → `rel rm A duplicates B` → refused, exit 1; `rel` offers the type in neither direction | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-08 | E-TLINK / `type` domain — outside the four | contract | cli | tasks A, B → `rel add A blocks B` → refused, exit 1; the CHECK on `type` is the stated backstop behind whatever layer speaks first | `spec:§5.6` |
| TC-TLINK-09 | E-TLINK / Creation — `--note` | contract | cli | tasks A, B → `rel add A relates B --note "why"` → the note is stored on the row | `spec:§6.2` |
| TC-TLINK-10 | E-TLINK / Creation — bulk producers | contract | cli | one case deferring to the reference §10: `load` and the §8.6 migration rebuild reach `task_links` as whole-database producers; their enumeration lives there | `spec:§8.5`, `spec:§8.6` |
| TC-TLINK-11 | E-TLINK / Creation — the importer's reach | char | cli | corpus carrying task relations → `import --format md-table` and `import --format json` → pin whether either creates a `task_links` row; md-table's five sections write none, and the JSON reader's set is enumerated at spec rev 3.130 as exactly a task row's `links[]` (`depends`/`relates`/`supersedes`, never `duplicates`) and `artifacts[]`, and nothing else — the silence `SS-18` recorded now covers the md-table reader only | `SS-18` |
| TC-TLINK-12 | E-TLINK / refusal 3 — self-link | contract | unit | task A → `rel add A depends A` → the table's own `CHECK (from_task <> to_task)` aborts, exit 1; a schema gate, so it binds any process and not only the verb path | `spec:§5`, `spec:§5.6` |
| TC-TLINK-13 | E-TLINK / Attributes — FK on `to_task` | contract | cli | no task 9999 → `rel add A depends 9999` → exit 1; both endpoints are FKs to `tasks(id)` | `spec:§5.6` |
| TC-TLINK-14 | E-TLINK / Attributes — FK on `from_task` | contract | cli | no task 9999 → `rel add 9999 depends B` → exit 1 | `spec:§5.6` |
| TC-TLINK-15 | E-TLINK / invariant (a) — `relates` stored once | contract | cli | `rel add A relates B` → `dump` → exactly one `task_links` row, not a mirrored pair | `spec:§5.6` |
| TC-TLINK-16 | E-TLINK / invariant (a) — queried both directions | contract | cli | `rel add A relates B` → `rel tree B` → the edge to A appears; the traversal queries `relates` undirected | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-17 | E-TLINK / invariant (a) — `show` side | contract | cli | `rel add A relates B` → `show #B` → the relation to A appears | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-18 | E-TLINK / invariant (b) — the only writer | contract | cli | tasks A, C → `set-status A DUPLICATE --dup-of C` → exactly one `duplicates` row A→C exists | `spec:§5.6` |
| TC-TLINK-19 | E-TLINK / invariant (b) — the only remover | contract | cli | the state of TC-TLINK-18 → `reopen A --why r` → the `duplicates` row is gone and no other verb removed it | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-20 | E-TLINK / invariant (c) — R7 after the write | contract | cli | the state of TC-TLINK-18 → `verify` → R7 green: `duplicates` and `dup_of` agree one-to-one | `spec:§7` |
| TC-TLINK-21 | E-TLINK / invariant (c) — R7 across a reopen | contract | cli | the state of TC-TLINK-19 → `verify` → R7 green: `dup_of` NULL and no `duplicates` row survives | `spec:§7` |
| TC-TLINK-22 | E-TLINK / invariant (d) — two-node `depends` cycle | contract | cli | `rel add A depends B` → `rel add B depends A` → refused, exit 1 | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-23 | E-TLINK / invariant (d) — three-node `depends` cycle | contract | cli | `rel add A depends B`, `rel add B depends C` → `rel add C depends A` → refused, exit 1 | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-24 | E-TLINK / invariant (d) — `supersedes` cycle | contract | cli | `rel add A supersedes B` → `rel add B supersedes A` → refused, exit 1 | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-25 | E-TLINK / invariant (d) — `relates` is outside the guard | contract | cli | `rel add A relates B` → `rel add B relates A` → the cycle guard names `depends`/`supersedes` only, so the second call meets no cycle refusal (the PK still distinguishes the ordered pairs) | `spec:§5.6` |
| TC-TLINK-26 | E-TLINK / invariant (d) — mixed-type cycle | contract | cli | `rel add A depends B` → `rel add B supersedes A` → best-effort expectation: refused, the guard covering the combined `depends`/`supersedes` subgraph | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-27 | E-TLINK / invariant (d) — `rel cycles` on an acyclic graph | contract | cli | a `depends` chain A→B→C → `rel cycles` → empty report, exit 0 | `spec:§6.2` |
| TC-TLINK-28 | E-TLINK / invariant (d) — `rel cycles` reports what `rel add` refused | contract | cli | a dump carrying a `depends` cycle → `load` → `rel cycles` → the cycle is reported; the verb refuses to create one, the report is the detection half | `spec:§5.6`, `spec:§6.2`, `spec:§8.5` |
| TC-TLINK-29 | E-TLINK / refusal 2 — `depends` onto a LABEL target | contract | cli | LABEL row L → `rel add A depends L` → verb-level refusal, exit 1 ("a LABEL can never become terminal") | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-30 | E-TLINK / refusal 2 — `supersedes` onto a LABEL target | contract | cli | LABEL row L → `rel add A supersedes L` → verb-level refusal, exit 1 | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-31 | E-TLINK / refusal 2 — `depends` onto a DUPLICATE target | contract | cli | DUPLICATE task D → `rel add A depends D` → verb-level refusal, exit 1 ("masks its canonical") | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-32 | E-TLINK / refusal 2 — `supersedes` onto a DUPLICATE target | contract | cli | DUPLICATE task D → `rel add A supersedes D` → verb-level refusal, exit 1 | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-33 | E-TLINK / refusal 2 — `relates` onto a LABEL target | contract | cli | LABEL row L → `rel add A relates L` → accepted; §5.6 states the refusal for `depends`/`supersedes` targets only | `spec:§5.6` |
| TC-TLINK-34 | E-TLINK / refusal 2 — `relates` onto a DUPLICATE target | contract | cli | DUPLICATE task D → `rel add A relates D` → accepted, same scope limit | `spec:§5.6` |
| TC-TLINK-35 | E-TLINK / the source endpoint's absent guard | char | cli | LABEL row L → `rel add L depends B` → pin the outcome; §5.6 states no condition on the source endpoint's status, so a LABEL row may be the source of an edge whose target it could never be | `SS-38` |
| TC-TLINK-36 | E-TLINK / the source endpoint's absent guard | char | cli | DUPLICATE task D → `rel add D supersedes B` → pin the outcome, same absence | `SS-38` |
| TC-TLINK-37 | E-TLINK / `rel rm` of an edge that does not exist | char | cli | no edge between A and B → `rel rm A depends B` → pin the outcome and its exit code | `SS-38` |
| TC-TLINK-38 | E-TLINK / the two verb-level refusals' code token | char | cli | the calls of TC-TLINK-22 and TC-TLINK-29 → pin the JSON `error.code` each carries; neither is in the specification's named set of seven | `SS-1` |
| TC-TLINK-39 | E-TLINK / Deletion — no delete trigger on the link tables | contract | unit | one `task_links` row → a raw `DELETE` of it → succeeds, where the same statement against an entity table aborts; the link tables are exempt deliberately | `spec:§5` |
| TC-TLINK-40 | E-TLINK / Deletion — `rel rm` and the events trail | contract | cli | edge A depends B → `rel rm A depends B` → the row is gone and the `rel` events row remains as its audit history | `spec:§5`, `spec:§6.2` |
| TC-TLINK-41 | E-TLINK / Lifetime | contract | cli | edge created by `rel add` and a `duplicates` row created by `set-status --dup-of` → neither expires nor is swept; each survives until `rel rm` or `reopen` respectively | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-42 | E-TLINK / §5.6.1 — `rel tree` on an isolated task | contract | cli | task with no edges → `rel tree <id>` → empty tree, exit 0 | `spec:§6.2` |
| TC-TLINK-43 | E-TLINK / §5.6.1 — `rel tree` traversal | contract | cli | A depends B, C supersedes A, A relates D → `rel tree A` → all three edges reachable, `relates` traversed undirected | `spec:§5.6`, `spec:§6.2` |
| TC-TLINK-44 | E-TLINK / §5.6.1 — ordering and cap | char | cli | a task with many edges and a graph with several cycles → `rel tree` and `rel cycles` → pin the order rows come back in and whether either report caps; neither states one | `SS-48` |
| TC-TLINK-45 | E-TLINK / `type` positional parsing | contract | fuzz | seed family over the `<type>` positional: the four values, case variants, a leading/trailing space, the empty string, and a value outside the CHECK | `spec:§5.6` |
| TC-TLINK-46 | E-TLINK / `rel list` and `rel tree` — site 10 | contract | cli | a `task_links.note` carrying `U+001B` renders `\u{1B}` on the edge line, the two refs and the link type beside it byte-identical | `#198`, `spec:§11.1`, `spec:§5.6` |


## 4. The supporting entities

The six cards of the reference §6 — the artifact, its two link tables, the
path dictionary, the `meta` row, the event row and the `sqlite_sequence`
row. Two of them are stateful and carry a transition table (E-ART's
live/archived machine with its live-`home` split, E-META's `active_verb`
key); the other four are enumerated from their Creation, Invariants,
Deletion, Lifetime and Observation fields under P1, with their value
domains partitioned under P3/P4. One reading is declared here rather than
left implicit: where a single `SS-n` **enumerates several distinct
operations** (SS-16, SS-35, SS-38) and more than one of them is carried by
a cell or field this section covers, each covered operation gets its own
`char` row — P1's per-cell floor outranks P7's one-case allowance, which
governs an `SS-n` reached through a single cell.

### 4.1 TC-ART — E-ART (the reference §6.1)

State space: `live` (`archived=0`) and `archived` (`archived=1`), with
`live` split on whether the artifact is a live `home` of some work item —
a property of an E-ALINK row's `role`, carried in this table because §6.2
keys `link archive`'s `--force` requirement on it. Event columns: `link
archive <ref>`, `link archive --force`, `link unarchive <ref>`, `unlink`,
`paths move` re-roots the class, and `file deleted on disk` — the last an
event no verb produces, declared in the card's own preamble.
P3 partitions used below. **Reference form**: `CLASS:RELPATH` (default
scope) versus `CLASS@SCOPE:RELPATH`, plus the non-ref third class the
dispatch invariant needs — a bare token the §4 grammar cannot produce.
**Containment**: a relpath resolving inside the class(+scope) root; a
relpath escaping it with `..`; a relpath reaching outside through a
symlink under a non-ephemeral class; the same under an ephemeral class.
**Class existence-exemption**: non-ephemeral (file must exist at link
time, R3 checks it) versus ephemeral (existence-exempt, `stale` ignores).

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-ART-01 | E-ART / live (`archived=0`), not a `home` × `link archive <ref>` | contract | cli | artifact linked with a non-`home` role → `link archive <ref>` → `archived=1`, exit 0 | spec:§6.2 |
| TC-ART-02 | E-ART / live (`archived=0`), not a `home` × `link archive --force` | contract | cli | same artifact → `link archive --force` → `archived=1`, exit 0; the flag changes nothing where no live `home` exists | spec:§6.2 |
| TC-ART-03 | E-ART / live (`archived=0`), not a `home` × `link unarchive <ref>` | char | cli | live artifact, no `home` link → `link unarchive <ref>` → pin exit code, message and whether an events row is written for a repeat whose effect already holds | SS-35 |
| TC-ART-04 | E-ART / live (`archived=0`), not a `home` × `unlink` | contract | cli | task linked to a live artifact → `unlink` → link row gone, artifact row present and `archived=0` | spec:§5.8, spec:§6.2 |
| TC-ART-05 | E-ART / live (`archived=0`), not a `home` × `paths move` re-roots the class | contract | unit | artifact under class root R → `paths move CLASS NEWROOT` → artifact row unchanged and still live; its class-relative relpath now resolves under NEWROOT | spec:§5.8, spec:§6.2 |
| TC-ART-06 | E-ART / live (`archived=0`), not a `home` × file deleted on disk | contract | cli | live artifact of a non-ephemeral class, file removed → `verify` → R3 red | spec:§7 |
| TC-ART-07 | E-ART / live, is a live `home` of a task or epic × `link archive <ref>` | contract | cli | artifact is the live `home` of an OPEN task → `link archive <ref>` → refused with a warning naming the `--force` requirement, exit 1, `archived` unchanged | spec:§6.2 |
| TC-ART-08 | E-ART / live, is a live `home` of a task or epic × `link archive --force` | contract | cli | same setup → `link archive --force` → `archived=1`, exit 0 | spec:§6.2 |
| TC-ART-09 | E-ART / live, is a live `home` of a task or epic × `link unarchive <ref>` | char | cli | live artifact carrying a live `home` link → `link unarchive <ref>` → pin the repeat's outcome; the `home` role makes no stated difference in this direction | SS-35 |
| TC-ART-10 | E-ART / live, is a live `home` of a task or epic × `unlink` | contract | cli | task with a `home` link to a live artifact → `unlink` → link row removed, artifact row untouched and still live | spec:§5.8, spec:§6.2 |
| TC-ART-11 | E-ART / live, is a live `home` of a task or epic × `paths move` re-roots the class | contract | unit | live `home` artifact → `paths move CLASS NEWROOT` → row stays live, relpath resolves under NEWROOT | spec:§6.2 |
| TC-ART-12 | E-ART / live, is a live `home` of a task or epic × file deleted on disk | contract | cli | live `home` of an OPEN task with no epic, non-ephemeral class, file removed → `verify` → R3 red and R13 silent, the home still counting as live | spec:§7 |
| TC-ART-13 | E-ART / archived (`archived=1`) × `link archive <ref>` | contract | cli | archived artifact carrying no live `home` link → `link archive <ref>` → no-op success, exit 0, `archived` stays 1 | spec:§6.2, audit:first-pass §2.3 (D-1) |
| TC-ART-14 | E-ART / archived (`archived=1`) × `link archive <ref>` | contract | cli | archived artifact that still carries a live `home` link → `link archive <ref>` → re-refuses `live-home`, exit 1; the guard keys on the links, not on the artifact's state | spec:§6.2, audit:first-pass §2.3 (D-1) |
| TC-ART-15 | E-ART / archived (`archived=1`) × `link archive --force` | char | cli | archived artifact → `link archive --force` → pin the repeat's exit code and whether an events row is written | SS-35 |
| TC-ART-16 | E-ART / archived (`archived=1`) × `link unarchive <ref>` | contract | cli | archived artifact → `link unarchive <ref>` → `archived=0`, exit 0 | spec:§6.2 |
| TC-ART-17 | E-ART / archived (`archived=1`) × `link unarchive <ref>` | char | cli | archived artifact that is the `home` of a DONE task → `link unarchive <ref>` → pin that no `--force`, no warning and no status condition applies in this direction | SS-47 |
| TC-ART-18 | E-ART / archived (`archived=1`) × `unlink` | contract | cli | archived artifact with a link → `unlink` → link row removed, artifact row stays `archived=1` | spec:§5.8, spec:§6.2 |
| TC-ART-19 | E-ART / archived (`archived=1`) × `paths move` re-roots the class | contract | unit | archived artifact → `paths move CLASS NEWROOT` → row stays archived, relpath resolves under NEWROOT | spec:§6.2 |
| TC-ART-20 | E-ART / archived (`archived=1`) × file deleted on disk | contract | cli | archived artifact of a non-ephemeral class, file removed → `verify` → R3 does not check it, no red | spec:§7 |
| TC-ART-21 | E-ART / live (`archived=0`), not a `home` × `paths move` re-roots the class | char | unit | artifact under class root → `paths move CLASS NEWROOT` → pin whether any artifact-side row, event or count records the re-rooting | SS-39 |
| TC-ART-22 | E-ART / Creation | contract | cli | no `path_dictionary` row for `(class, scope)` → `link <id> class:rel --role evidence` → composite FK refusal, exit 1, no `artifacts` row | spec:§5, spec:§5.8 |
| TC-ART-23 | E-ART / Creation | char | cli | registered class, file present → `link <id> class:rel --role evidence` → pin that the `artifacts` row is inserted by this verb, with `archived=0` and `scope=''` for a default-scope class | SS-11 |
| TC-ART-24 | E-ART / Creation | contract | cli | registered non-ephemeral class, file absent → `link` → exit 1, message on the topic of the missing file (§6.3 illustrative, topic not wording) | spec:§6.2 |
| TC-ART-25 | E-ART / Creation | contract | cli | registered ephemeral class, file absent → `link` → accepted, exit 0; the link is existence-exempt by design | spec:§6.2 |
| TC-ART-26 | E-ART / Creation | char | cli | `(class, scope, relpath)` already holds an `artifacts` row → `link` naming it again → pin the outcome against the UNIQUE natural key | SS-38 |
| TC-ART-27 | E-ART / Creation | char | cli | `import` corpus in each of `md-table` and `json` form → pin whether artifacts, artifact links or task links are created | SS-18 |
| TC-ART-28 | E-ART / Creation | contract | cli | dump carrying `artifacts` rows → `load` into an empty instance → rows present with their explicit ids; the producer enumeration itself defers to the reference §10 | spec:§8.5, spec:§8.6 |
| TC-ART-29 | E-ART / Invariants (b) | contract | cli | registered class root `docs/research` → `link <id> research:../../etc/passwd --role evidence` → containment refusal, exit 1, no row | spec:§6.2, spec:§7 |
| TC-ART-30 | E-ART / Invariants (b) | contract | cli | same root, relpath resolving inside it → `link` → accepted, exit 0 (the accepted side of the containment edge) | spec:§6.2, spec:§7 |
| TC-ART-31 | E-ART / Invariants (b) | contract | cli | class registered with an absolute root — reachable only as a legacy row since the three writing doors refuse one — artifact inside it → `link` → the root is resolved against the repository root, the one base R2, R3 and `link` share, and containment is computed on it, so a name existing only at the absolute location is not found | spec:§6.2, spec:§5.2 (rev 3.51), #128 |
| TC-ART-32 | E-ART / Invariants (b) | contract | cli | class registered with an absolute root that exists → `verify` → the row is reported as out-of-bound by R2, not as a missing directory, and `link` resolves it against the same base, so the two can no longer disagree about it; the recovery-path half of the pair, re-pointed at the amended contract when #128 landed | #128, spec:§6.2, spec:§7 |
| TC-ART-33 | E-ART / Invariants (b) | contract | fuzz | seed family over the relpath domain at the `link` door: `..` segments, absolute forms, `.` segments, empty, trailing separators, encoded separators, symlink targets | spec:§6.2, spec:§16 |
| TC-ART-34 | E-ART / Invariants (b) | contract | cli | non-ephemeral class root containing a symlink that points outside → `link` through it → refused; the same shape under an ephemeral class → the symlink layer does not run | spec:§6.2, adr:0001 |
| TC-ART-35 | E-ART / Invariants (c) | contract | cli | ephemeral-class artifact, `archived=0`, file removed → `verify` → R3 green; R3 reads non-archived artifacts of non-ephemeral classes only | spec:§7 |
| TC-ART-36 | E-ART / Invariants (d) | contract | cli | `link archive <ref>` and `link unarchive <ref>` with a `#`-prefixed, a numeric and a `class:`-prefixed ref → the keyword branch is taken unambiguously in each | spec:§4, spec:§6.2 |
| TC-ART-37 | E-ART / Invariants (d) | contract | cli | a class literally registered as `archive` → `link archive archive:notes.md` → the second token parses as a §4 ref, not as the bare keyword; the grammar cannot produce the bare token | spec:§4, spec:§6.2 |
| TC-ART-38 | E-ART / Deletion | contract | unit | `artifacts` row present → raw `DELETE FROM artifacts` → BEFORE DELETE refusal trigger aborts, SQLITE_CONSTRAINT family, exit 1 | spec:§5 |
| TC-ART-39 | E-ART / Attributes & constraints | char | unit | every door that writes an `artifacts` row → pin that `artifacts.note` is never written, `link` carrying no `--note` flag; same silence covers `task_artifacts.note` and `epic_artifacts.note` | SS-51 |
| TC-ART-40 | this reference §6.1.2 / `show <ref>` | contract | cli | artifact linked to two tasks and one epic → `show <artifact ref>` → reverse lookup lists all three | spec:§6.2 |
| TC-ART-41 | this reference §6.1.2 / `show <ref>` | contract | cli | task with artifacts across two classes and two scopes, one archived → `show <id>` → forward list ordered class → scope → relpath, the archived one marked `(role, archived)` | spec:§6.2 |
| TC-ART-42 | this reference §6.1.2 / `show <ref>` | contract | cli | epic with linked artifacts → `epic show SLUG` and `epic show SLUG --json` → both carry the forward list in the same order | spec:§6.2 |
| TC-ART-43 | this reference §6.1.2 / `stale` | contract | cli | git-changed files overlapping resolved non-ephemeral links of non-terminal work → `stale --since REF` → exactly the intersection, ordered path ASC, deterministic across runs | spec:§6.2 |
| TC-ART-44 | this reference §6.1.2 / `stale` | contract | cli | git-changed file linked only through an ephemeral-class row → `stale --since REF` → not listed | spec:§6.2 |
| TC-ART-45 | this reference §6.1.2 / `stale` | char | cli | one changed file linked from work in each terminal and non-terminal status of all three vocabularies — task, epic and story, the last selecting since amendment `a-story-link-is-read-where-its-siblings-are` → `stale` → pin which statuses the predicate selects; the story arm's statuses are asserted by `TC-ART-56` | SS-50 |
| TC-ART-46 | this reference §6.1.2 / `stale` | char | cli | `stale` invoked bare → pin the `--since` default the verb applies | SS-42 |
| TC-ART-47 | this reference §6.1.2 / `stale` | char | cli | `stale --quiet` with a non-empty and with an empty result → pin output and exit code | SS-29 |
| TC-ART-48 | this reference §6.1.2 / `stale` | contract | cli | stale set larger than `prime_cap` → `prime` → `prime.stale[]` carries the same set, capped | spec:§11.1 |
| TC-ART-49 | E-ART / Creation | contract | cli | registered class, file present → `link` over the full 2 × 3 matrix of the two glyphs §11.1 escapes (`<`, `&`) in a relpath, in a `class` and in a `scope` → the six exit 1 with a `usage` refusal naming **which** of the three fields carries the glyph, and each leaves the door's own trail empty — no `artifacts` row **and** no `events` row, the check running ahead of the write transaction; a plain dotted relpath in the same test still exits 0 and inserts its row (the control that keeps the refusal from becoming a grammar); and a glyph-bearing `artifacts` row planted through a crafted-dump `load` — §8.5's own door, the fixture route R17's rows use — is still `unlink`-able at exit 0, `unlink`, `link archive` and `link unarchive` getting past the shared parse so a legacy row stays removable by its own token | spec:§4, spec:§6.2, spec:§11.1, #208 |
| TC-ART-50 | E-ART / Creation | contract | cli | `link --note` (amendment `link-carries-a-note`): two tasks link one ephemeral artifact with different notes, an epic links one artifact with the flag omitted and another with a note, and a task links one with `--note ""` → each `task_artifacts.note` and `epic_artifacts.note` holds its own call's text, empty for the omitted flag and for the empty value (the absent-flag sentinel); `artifacts.note` holds the **creating** call's text and is not rewritten by the second link, and is empty when created without one; the `link` event detail stays `role artifact`, the note absent; `show` text and `--json` print the noted line as `run:a.txt (run) — NOTE`, `epic show` prints its noted line the same way in text and `--json` and the un-noted lines bare; a whitespace-only `--note` is the given-but-blank `usage` refusal and a C0 character the control-character refusal, both at exit 1 with no `artifacts`, `task_artifacts` or `events` row written. Fail-before: on the tree of 283da1f `--note` is an undefined flag (exit 2) | spec:§6.2 `link` row, spec:§6.2 `show` row; #292, #344 |
| TC-ART-51 | E-ART / Creation | contract | cli | `link epic:SLUG/SID` (amendment `link-and-show-take-a-story-reference`): the call writes a `story_artifacts` row carrying the role and the `--note` by `link-carries-a-note`'s rule, `artifacts.note` taken from the creating call, and an `events` row whose entity is the story's §4 token `epic:SLUG/SID` and whose detail is `role artifact`; a second link of the pair is the composed `constraint` refusal naming the story and the incumbent role; a missing file is `not-found` and an escaping relpath `containment`, as on a task; a reference naming no story, in a real or an absent epic, is `not-found` (`no story SID in epic "SLUG"`) and writes nothing; `unlink` deletes the row with its `unlink` event, and a repeat, or one naming no story, is `not-found`. Fail-before: on the tree of 2a5d8ec the first `link` is the `usage` refusal "links attach to tasks or epics" | spec:§6.2 `link` row; #292, #344 |
| TC-ART-52 | E-ART / Creation | contract | cli | story with a `dod`, two links (one noted) and an episode → `show epic:SLUG/SID` prints the `dod` line, then one `  artifacts:` line per link in class → scope → relpath order in the task and epic lookups' form, then the episodes; `--json` carries the `artifacts` array; a story with no link prints no `artifacts:` line and carries no `artifacts` key | spec:§6.2 `show` row; #344 |
| TC-ART-53 | E-ART / Creation | contract | cli | epic with a linked story, two unlinked stories and an epic-level link → `epic show` prints each of the story's links as `  artifacts: <line>` immediately below that story's `  stories:` line, and the epic's own link in its section after the criteria; `--json` carries `story_artifacts` as `SID <line>` strings in story then class → scope → relpath order, while `stories` keeps one element per story; an epic with no story link carries `"story_artifacts":[]` | spec:§6.2 `link` row (amendment `a-story-link-is-read-where-its-siblings-are`); #344 |
| TC-ART-54 | E-ART / Creation | contract | cli | artifact linked to a task, an epic and a story, another to an epic alone → `show <artifact ref>` prints `linked: #N:role epic:SLUG:role epic:SLUG/SID:role`, the story after the tasks and epics; `--json` carries a `stories` key, and every unlinked side — `stories`, `tasks` or `epics` — is `[]`, never `null` (§6.1) | spec:§6.2 `show` row, spec:§6.1; #344 |
| TC-ART-55 | E-ART / live (`archived=0`), a `home` × `link archive <ref>` | contract | cli | artifact that is a story's `home` and no task's or epic's → `link archive <ref>` → the `live-home` refusal counting one entity; with `--force` → archived | spec:§6.2 `link` row (amendment `a-story-link-is-read-where-its-siblings-are`); #344 |
| TC-ART-56 | this reference §6.1.2 / `stale` | contract | cli | one changed file linked from an IN-PROGRESS story, another from a PLANNED story → `stale` lists both and `prime --json`'s `stale[]` carries both; the IN-PROGRESS story closed DONE → its file drops out; the PLANNED story DISSOLVED → its file drops out | spec:§6.2 `stale` row; #344 |
| TC-ART-57 | this reference §6.1.2 / `show <ref>` | contract | cli | a task, an epic and a story each linked with a link note carrying a member of §11.1's rendered-invisible set, and an artifact relpath carrying one → `show` on each prints its `artifacts:` line escaped whole, identifier and note alike, and no member survives raw; the `--json` arms of `show #1` and `show epic:SLUG/SID` carry the stored bytes (`TestJSONArmsCarryTheStoredBytes`). Fail-before: on the tree of 2a5d8ec the escaped `artifacts:` line is absent from `show #1`, `show epic:SLUG` and `show epic:SLUG/SID` | spec:§11.1, spec:§6.2 `show` row; #344 |

### 4.2 TC-ALINK — E-ALINK (the reference §6.2)

Not stateful: a link row exists or it does not, so the cases come from the
card's Creation, Invariants, Deletion, Lifetime and Observation fields.
P3 partition over the `role` closed vocabulary: (a) `home`, the one role a
guard and a rule read (`link archive --force`, R13); (b) the nine other
declared roles — `origin-research`, `evidence`, `grounding`,
`decision-package`, `adr`, `workdir`, `output`, `report`, `run` —
indistinguishable to every stated rule; (c) any value outside the
vocabulary, which the CHECK refuses. P4 sits on the flag payload: the
empty string as the absent-flag sentinel, and a case-variant spelling.
SS-18 and SS-51 are carried here too and are pinned once, at TC-ART-27 and
TC-ART-39.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-ALINK-01 | E-ALINK / Creation | contract | cli | task and registered artifact path → `link <id> research:doc.md --role home` → `task_artifacts` row `(task, artifact, role='home')`, exit 0 | spec:§5.8, spec:§6.2 |
| TC-ALINK-02 | E-ALINK / Attributes & constraints | contract | cli | same setup → `--role evidence` → accepted; representative of the nine non-`home` roles | spec:§5.8 |
| TC-ALINK-03 | E-ALINK / Attributes & constraints | contract | unit | `--role reviewer`, outside the closed vocabulary → CHECK aborts, SQLITE_CONSTRAINT family, exit 1 | spec:§5.8 |
| TC-ALINK-04 | E-ALINK / Attributes & constraints | contract | cli | `link <id> research:doc.md --role ""` → refused; the empty string is the absent-flag sentinel and `--role` is required | spec:§5.8, spec:§6.2 |
| TC-ALINK-05 | E-ALINK / Attributes & constraints | contract | unit | `--role HOME` → CHECK aborts; the vocabulary is the literal token set | spec:§5.8 |
| TC-ALINK-06 | E-ALINK / Invariants (a) | contract | cli | one task, two distinct artifacts → `link` each `--role home` → both accepted; several `home` roles are legal for one work item | spec:§5.8 |
| TC-ALINK-07 | E-ALINK / Creation | char | cli | `(task, artifact)` pair already exists with `role='evidence'` → `link` the same pair `--role report` → pin the outcome; the pair is the primary key and `role` an ordinary column | SS-38 |
| TC-ALINK-08 | E-ALINK / Deletion | char | cli | no link between the named task and artifact → `unlink <id> research:doc.md` → pin exit code and message | SS-38 |
| TC-ALINK-09 | E-ALINK / Attributes & constraints | contract | cli | `link 9999 research:doc.md --role evidence` with no task 9999 → integrity refusal, exit 1 | spec:§5, spec:§6.1 |
| TC-ALINK-10 | E-ALINK / Attributes & constraints | contract | cli | `link epic:no-such-slug research:doc.md --role adr` → integrity refusal, exit 1 | spec:§5, spec:§6.1 |
| TC-ALINK-11 | E-ALINK / Attributes & constraints | contract | cli | orphan `task_artifacts` row planted by raw SQL → `verify` → Stage 0's `foreign_key_check` reports it | spec:§1.1, spec:§7 |
| TC-ALINK-12 | E-ALINK / Invariants (b) | char | cli | artifact under an ephemeral dictionary row, file never created → `link <id> … --role home` → pin that the `home` is recordable and dangling, R3 silent and `stale` ignoring it | T-4 |
| TC-ALINK-13 | E-ALINK / Invariants (c) | contract | cli | `link` given a story reference → refused; `link` takes `<id / epic:SLUG>` only and `story_artifacts` is a named deferral | spec:§5.8, spec:§17 |
| TC-ALINK-14 | E-ALINK / Deletion | contract | cli | existing link → `unlink <id> research:doc.md` → row gone, exit 0, artifact row untouched | spec:§6.2 |
| TC-ALINK-15 | E-ALINK / Deletion | contract | unit | link row present → raw `DELETE FROM task_artifacts` → succeeds; the link tables carry no delete trigger | spec:§5 |
| TC-ALINK-16 | E-ALINK / Lifetime | contract | cli | CLOSED epic → `link epic:SLUG research:doc.md --role report` → accepted, exit 0 | spec:§6.4 |
| TC-ALINK-17 | E-ALINK / Lifetime | contract | cli | task with links → move it to DONE → link rows unchanged and still readable through `show` | spec:§6.4 |
| TC-ALINK-18 | E-ALINK / Creation | contract | cli | dump carrying `task_artifacts` and `epic_artifacts` rows → `load` → both tables restored; the producer enumeration defers to the reference §10 | spec:§8.5, spec:§8.6 |
| TC-ALINK-19 | this reference §6.2.1 / R13 | contract | cli | OPEN task with no epic and one live `home` link → `verify` → R13 green | spec:§7 |
| TC-ALINK-20 | this reference §6.2.1 / R13 | contract | cli | OPEN task with no epic whose only `home` link points at an archived artifact → `verify` → R13 counts it home-less and reports | spec:§7 |
| TC-ALINK-21 | this reference §6.2.1 / `show` | contract | cli | link created with a role → `show <id>` and `epic show SLUG` → the role is printed on the link row | spec:§6.2 |
| TC-ALINK-22 | E-ALINK / Creation, the relpath bound | contract | unit | `link <id> CLASS:RELPATH --role home` with a 513-rune relpath → exit 1, code `usage`, the message naming 513 runes and §4's 512-rune bound | spec:§4, §6.1 |
| TC-ALINK-23 | E-ALINK / Creation, the class bound | contract | unit | the same door with a 65-rune CLASS and a lawful relpath → exit 1, code `usage`, "is 65 runes; §4 bounds it to 64": a class and a relpath are separately bounded because they are separately shaped, one token-sized and one path-sized | spec:§4, §6.1 |
| TC-ALINK-24 | E-ALINK / Creation — `create --home` then `link` on the same pair | contract | cli | task created with `--home CLASS:RELPATH` → `link <id> CLASS:RELPATH --role home` → exit 1, code `constraint`, the existing-link refusal naming the pair and the role `home`: the two doors share one order of refusals (amendment `r13-watches-the-standalone-task`) | spec:§6.2, #344 |

### 4.3 TC-PATH — E-PATH (the reference §6.3)

Not stateful in status terms; the mutable field is `root`, and the card's
cases come from its Creation, Invariants, Deletion and Observation fields
plus the `paths move` clause. P3 partitions. **Class/scope token
domain**: a seeded non-ephemeral default-scope class (`research`); a
seeded ephemeral class (`run`); an unseeded documented opt-in class
(`src`); an explicitly scoped registration (`CLASS@SCOPE`); a second scope
of an already-registered class. **Root domain (P4, the §5.2 bound)**:
refused side — absolute, `..`-escaping, and the bare `.`; accepted side —
an ordinary repo-relative root, and a root nested under another class's
root. The bound's enforcement at the three writing doors landed with task
#128, so those rows are `contract`; the two paired rows that pinned the
pre-fix truth where the reference states it and it is load-bearing
(TC-PATH-21, TC-PATH-22) were re-pointed at that landing under the
acceptance wiring's paired-case clause (docs/v0-refactoring-testing-spec.md
§5), as was E-ART's TC-ART-32. Per P7
the declared multiplicity of `SS-16` over `E-PATH / Creation` is **three**:
the register entry bundles three distinct questions the reference states in
one breath — whether a repeat `paths set` re-roots, refuses or duplicates
`paths move` without `--with-files`; whether `ephemeral` and `note` stay
mutable afterwards; and whether `paths set` creates the root directory as
`init` does — and each got its own `char` row (TC-PATH-33, TC-PATH-34,
TC-PATH-35), none asserting a contract. The amendment
`paths-set-is-the-upsert` (spec rev 3.73, task #118) answered the first two:
those rows are `contract` on the stated upsert. The third is answered by
`paths-set-does-not-create-the-root` (spec rev 3.85, tasks #171 and #37):
`paths set` does not create the root, it warns on STDERR when the root is
absent, and R2 reports the row until the directory exists — so TC-PATH-35 is
`contract` too and no row of this block pins an open question.

The amendment `git-mv-needs-a-tracked-file` (spec rev 3.95, task #38) adds a
**fifth partition to this block, over the `--with-files` transport
condition**, which was one condition short: `git mv` reads the index, so the
`git mv` arm was taken for roots the index had never heard of and the call
refused them as an empty source directory. The condition is now two
conjuncts, and the partition is one row per state that distinguishes them —
the tracked root (TC-PATH-51), the repository with nothing tracked at all
(TC-PATH-52), the gitignored root (TC-PATH-53), the genuine `git mv` failure
that must survive a truthful precheck (TC-PATH-54) and the precheck's own
ADR-0001 class-1 argv (TC-PATH-55). TC-PATH-27's case gains the word its
expectation always assumed — the artifacts are **tracked**, which is what
put that row on the `git mv` arm — a clarification and not a
reclassification; TC-PATH-28 (outside a repository), TC-PATH-29 (no flag),
TC-PATH-30 and TC-PATH-39 (the option-shaped root at `git mv`) and
TC-PATH-24 are the arms this amendment must NOT disturb and are unchanged.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-PATH-01 | E-PATH / Creation | contract | cli | fresh repository → `init` → five default-scope rows: `research → .selftracked/docs/research`, `adr → .selftracked/docs/decisions`, `workdir → .selftracked/work`, `run → .selftracked/work/runs`, `report → .selftracked/work/reports` | spec:§9, spec:§5.2 |
| TC-PATH-02 | E-PATH / Creation | contract | cli | after `init` → `paths ls` → `workdir` and `run` are `ephemeral=1`, the other three `ephemeral=0` | spec:§5.2, spec:§9 |
| TC-PATH-03 | E-PATH / Creation | contract | cli | fresh `init` → every seeded root exists on disk and `verify` is green | spec:§9, spec:§7 |
| TC-PATH-04 | E-PATH / Creation | contract | cli | after `init` → `paths ls` has no `runbook`, `guide`, `rfc`, `src` or `external` row; the five opt-in classes are documented, not seeded | spec:§9, spec:§5.2 |
| TC-PATH-05 | E-PATH / Creation | contract | cli | `paths set src src` → row `(src, '')` with root `src`, exit 0 | spec:§5.2, spec:§6.2 |
| TC-PATH-06 | E-PATH / Creation | contract | cli | `paths set research@team docs/research/team` → a scoped row beside the seeded default-scope one, both present | spec:§5.2 |
| TC-PATH-07 | E-PATH / Creation | contract | cli | `paths set scratch work/scratch --ephemeral --note "…"` → row with `ephemeral=1` and the note stored | spec:§5.2, spec:§6.2 |
| TC-PATH-08 | E-PATH / Attributes & constraints | contract | cli | one class with an ephemeral scope and a non-ephemeral scope → `link` a missing file under each → refused under the non-ephemeral scope, accepted under the ephemeral one | spec:§5.2, spec:§6.2 |
| TC-PATH-09 | E-PATH / Attributes & constraints | contract | unit | raw UPDATE setting `ephemeral=2` → CHECK aborts, exit 1 | spec:§5.2 |
| TC-PATH-10 | E-PATH / Attributes & constraints | contract | cli | `paths set notes /var/tmp/notes` → refused as an absolute root, exit 1, no row written | spec:§5.2 (rev 3.51), #128 |
| TC-PATH-11 | E-PATH / Attributes & constraints | contract | cli | `paths set notes ../outside` → refused as a `..`-escaping root, exit 1; a root that escapes only after cleaning is the same refusal | spec:§5.2 (rev 3.51), #128 |
| TC-PATH-12 | E-PATH / Attributes & constraints | contract | cli | `paths set notes .` → refused as the bare `.` that would make the class root the whole repository; every spelling that cleans to `.`, the empty string included, is the same refusal | spec:§5.2 (rev 3.51), #128 |
| TC-PATH-13 | E-PATH / Attributes & constraints | contract | cli | registered class → `paths move research /var/tmp/x` → refused as absolute, root unchanged | spec:§5.2 (rev 3.51), spec:§6.2, #128 |
| TC-PATH-14 | E-PATH / Attributes & constraints | contract | cli | registered class → `paths move research ../outside` → refused as escaping, root unchanged, `--with-files` included — the bound precedes the transaction that would rename the directory | spec:§5.2 (rev 3.51), spec:§6.2, #128 |
| TC-PATH-15 | E-PATH / Attributes & constraints | contract | cli | registered class → `paths move research .` → refused as the bare `.`, root unchanged | spec:§5.2 (rev 3.51), spec:§6.2, #128 |
| TC-PATH-16 | E-PATH / Creation | contract | cli | `import` corpus registering a class at an absolute root → refused at the import door, exit 1, no path row and no other row of the batch | spec:§5.2 (rev 3.51), spec:§6.2, #128 |
| TC-PATH-17 | E-PATH / Creation | contract | cli | `import` corpus registering a class at a `..`-escaping root → refused, no path row; an in-bound corpus root imports and is stored CLEANED, the door having skipped the cleaning too | spec:§5.2 (rev 3.51), spec:§6.2, #128 |
| TC-PATH-18 | E-PATH / Creation | contract | cli | `import` corpus registering a class at the bare `.`, or at the empty string that cleans to it → refused, no path row | spec:§5.2 (rev 3.51), spec:§6.2, #128 |
| TC-PATH-19 | E-PATH / Attributes & constraints | contract | cli | `paths set notes docs/notes` → accepted, exit 0, row stores the repo-relative root verbatim (accepted side of the bound) | spec:§5.2 |
| TC-PATH-20 | E-PATH / Invariants (c) | contract | cli | `run → work/runs` nested under `workdir → work` → `paths set` accepted with no warning; different classes nesting is normal | spec:§5.2 |
| TC-PATH-21 | E-PATH / Attributes & constraints | contract | cli | the security posture the pair pinned: an out-of-bound root is now reachable at no writing door, so a dictionary row carrying one is provably the product of tampering outside every verb (raw SQL, a loaded dump) rather than of a door that cleaned the value and applied the control-character gate only; the security-posture half of the pair, re-pointed at the amended contract when #128 landed | #128, spec:§5.2 (rev 3.51) |
| TC-PATH-22 | E-PATH / Attributes & constraints | contract | cli | the base the pair pinned: class at an absolute root that exists → `link` under it and `verify` → both resolve the root against the repository root, so the value `link` accepts and the value R2 judges are the same one and an existing root is never reported missing by a difference of base; re-pointed at the amended contract when #128 landed | #128, spec:§6.2, spec:§7 |
| TC-PATH-23 | E-PATH / Attributes & constraints | contract | fuzz | seed family over the root value domain at the three writing doors: absolute forms, `..` segments, `.`, empty, whitespace, trailing separators, control characters; the three doors must answer alike and the stored value must be in bound and cleaned | spec:§5.2 (rev 3.51), spec:§16, #128 |
| TC-PATH-24 | E-PATH / Invariants (b) | contract | cli | registered root deleted from disk → `verify` → R2 red, resolved against the repository root | spec:§7 R2 |
| TC-PATH-25 | E-PATH / Invariants (b) | contract | cli | root outside the §5.2 bound present in the dictionary → `verify` → R2 reports it as out-of-bound rather than resolving it, naming which of the three shapes it is, and creating the demoted path does not clear the finding; an artifact filed under such a root (accepted by `link`, whose demoted join finds the file) is reported by R3 in the same terms, never as an unresolved file | spec:§7 R2, spec:§7 R3, spec:§5.2 (rev 3.51), #128 |
| TC-PATH-26 | E-PATH / Invariants (c) | contract | cli | `paths set research@a docs/research` then `paths set research@b docs/research/sub` → warning on the overlap, exit 0, both rows written; a warning, not a refusal | spec:§5.2 |
| TC-PATH-27 | E-PATH / not stateful in status terms | contract | cli | class with **tracked** artifacts, inside a git repository → `paths move CLASS NEWROOT --with-files` → files renamed via `git mv` and staged, row re-rooted, `verify` green | spec:§6.2 |
| TC-PATH-28 | E-PATH / not stateful in status terms | contract | cli | same class outside a git repository → `paths move CLASS NEWROOT --with-files` → plain rename, row re-rooted, no red window | spec:§6.2 |
| TC-PATH-29 | E-PATH / not stateful in status terms | contract | cli | same class → `paths move CLASS NEWROOT` without the flag → row re-roots, files stay; `verify` → R2 red on the new root and R3 red on every non-archived artifact of the non-ephemeral class | spec:§6.2, spec:§7 |
| TC-PATH-30 | E-PATH / not stateful in status terms | contract | cli | `paths move CLASS --weird-root --with-files` where the new root begins with `-` → the root reaches `git mv` as data, never as an option | spec:§6.2, adr:0001 |
| TC-PATH-31 | E-PATH / Creation | contract | cli | corpus naming two classes and one extra scope → `import` → one row per `(class, scope)`, and the counts line names the path count; the producer detail defers to the reference §10 | spec:§6.2, spec:§10 |
| TC-PATH-32 | E-PATH / Creation | contract | cli | dump carrying `path_dictionary` rows → `load` into an empty instance → rows restored; producer detail defers to the reference §10 | spec:§8.5, spec:§8.6 |
| TC-PATH-33 | E-PATH / Creation | contract | cli | `(class, scope)` already registered → `paths set` it again at a different root → it RE-ROOTS the row, the re-set being the upsert, and the `paths` event records the change `old→new`; it neither refuses nor duplicates `paths move` without `--with-files`, which keeps its own refusals and its files-stayed note | `SS-16`, `spec:§6.2` (rev 3.73) |
| TC-PATH-34 | E-PATH / Creation | contract | cli | registered row → `paths set` it again with `--ephemeral` and a new `--note` → both fields are rewritten from the flags AS GIVEN, so a later re-set that omits them clears them: the invocation states the whole row | `SS-16`, `spec:§6.2` (rev 3.73) |
| TC-PATH-35 | E-PATH / Creation | contract | cli | `paths set notes docs/notes` where `docs/notes` does not exist → the row is written, exit 0, the directory is NOT created, STDOUT carries only the `notes -> docs/notes` line, and STDERR carries the missing-root warning naming the token and the root | `SS-16`, `spec:§5.2` (rev 3.85), `spec:§6.2` (rev 3.85) |
| TC-PATH-36 | E-PATH / Deletion | contract | unit | registered row → raw `DELETE FROM path_dictionary` → BEFORE DELETE refusal trigger aborts, exit 1 | spec:§5 |
| TC-PATH-37 | this reference §6.3.1 / `paths ls` | contract | cli | seeded instance plus two added rows → `paths ls` → every registered row printed with its root and ephemeral flag | spec:§6.2 |
| TC-PATH-38 | this reference §6.3.1 / `paths ls` | char | cli | many registered rows → `paths ls` → pin the ordering and whether any cap applies | SS-48 |
| TC-PATH-39 | `E-PATH / paths move --with-files, git transport × an option-shaped root` | contract | unit | dictionary root spelled `-force` (in bound: §5.2 refuses absolute, escaping, whole-repo and backslash-bearing roots, not option-shaped ones), tracked, inside a git repository → `moveFiles` → `git mv -- <old> <new>` moves it as a PATH, and the control running the same two roots without the `--` is refused by git. ADR-0001 class 1 (widened 2026-08-10): a repository-supplied value must never reach git as an option | spec:§6.2, spec:§14, adr:0001 |
| TC-PATH-40 | E-PATH / Creation, the class and scope bounds | contract | unit | `paths set` with a 65-rune CLASS, then again with a 65-rune SCOPE under a lawful class → exit 1 on each, JSON code `usage`, the message naming the measured 65 runes and §4's 64-rune bound on that token | spec:§4, §6.1 |
| TC-PATH-41 | E-PATH / Creation, the root bound | contract | unit | `paths set CLASS ROOT` with a 513-rune ROOT → exit 1, code `usage`, "ROOT is 513 runes; §4 bounds a path-dictionary root to 512" | spec:§4, §6.1 |
| TC-PATH-42 | `E-PATH / paths move`, the root bound | contract | unit | `paths move CLASS ROOT` with the same 513-rune ROOT → refused identically: §4's bound sits at every write door, not only at the first one a reader thinks of | spec:§4, §6.1 |
| TC-PATH-43 | E-PATH / Creation, the missing-root warning | contract | cli | the same call with `--json` → STDOUT is exactly the one document `{"action":"set","root":…,"token":…}` and the warning is on STDERR, the overlap warning being the precedent measured in both modes | `spec:§6.1`, `spec:§6.2` (rev 3.85), #171 |
| TC-PATH-44 | E-PATH / Creation, the missing-root warning | contract | cli | `paths set` at a root that DOES exist → STDERR empty, exit 0: the negative control without which the suite cannot tell a correct warning from an unconditional one | `spec:§6.2` (rev 3.85), #171 |
| TC-PATH-45 | E-PATH / Creation, the missing-root warning | contract | cli | a root that overlaps a same-class scope AND does not exist → two STDERR lines, the overlap first and the existence second, each naming its own fact, exit 0, row written | `spec:§5.2` (rev 3.85), `spec:§6.2` (rev 3.85), #171 |
| TC-PATH-46 | E-PATH / Creation, the missing-root warning | contract | cli | `paths set scratch work/scratch --ephemeral` at an absent root → warned like any other row: R2 selects every dictionary row and carries no ephemeral exemption, unlike R3, so a warning silent here would announce less than the rule it points at | `spec:§5.2` (rev 3.85), `spec:§7` R2, #171 |
| TC-PATH-47 | E-PATH / Creation, the missing-root warning | contract | cli | registered row → re-set onto a still-absent root → warned again: the warning is keyed on the ROOT, not on whether the row is new, the upsert moving the population R2 reads exactly as a first set does | `spec:§6.2` (rev 3.85), #171 |
| TC-PATH-48 | E-PATH / Creation, the missing-root warning | contract | cli | default-scope class at an absent root that also overlaps → BOTH warnings name the row `CLASS`, without a trailing `@`, the overlap warning having been routed through `dictToken` (#197), so the two warnings and the R2 line the operator meets next name the row identically | `spec:§6.2` (rev 3.85), #171, #197 |
| TC-PATH-49 | E-PATH / Invariants (b) | contract | cli | warned `paths set` at an absent root → `verify` red on R2 for that row; the directory is then created → `verify` green: the arc the warning announces, and the reason the row's red is the stated contract rather than a defect | `spec:§5.2` (rev 3.85), `spec:§7` R2, #171 |
| TC-PATH-50 | E-PATH / Creation, the missing-root warning | contract | cli | a regular FILE at the root path → no warning, exit 0: the predicate is R2's `os.Stat` verbatim, and R2 does not report that row either; tightening it is a change to R2's predicate and is not this amendment's | `spec:§7` R2, #171 |
| TC-PATH-51 | `E-PATH / paths move --with-files, the transport condition` | contract | unit | root inside a git repository holding one tracked file and one untracked sibling → `moveFiles` → the `git mv` transport: both files at the destination, the tracked one staged as a rename (`R  <old>/… -> <new>/…`), the untracked one carried along and still untracked — one tracked path under the root is the whole precondition | `spec:§6.2` (rev 3.95), #38 |
| TC-PATH-52 | `E-PATH / paths move --with-files, the transport condition` | contract | cli | git repository with **no** tracked path (fresh `git init`, nothing added), root holding a real file → `paths move CLASS NEWROOT --with-files` → **exit 0**, plain rename, the file at the new root, the row re-rooted, `verify` green, and the index unchanged — the exact call that failed with `{"code":"git"}` and git's own "source directory is empty" before the amendment | `spec:§6.2` (rev 3.95), #38 |
| TC-PATH-53 | `E-PATH / paths move --with-files, the transport condition` | contract | cli | gitignored root inside a repository **with** commits → the same call → exit 0, plain rename, `verify` green: the permanent case, which no number of commits ever moves onto the `git mv` arm, nothing under an ignored root being able to enter the index while the rule holds | `spec:§6.2` (rev 3.95), #38 |
| TC-PATH-54 | `E-PATH / paths move --with-files, the transport condition` | contract | unit | root holding a tracked file, `git mv` made to fail after a truthful precheck (the index locked) → the refusal is **`{"code":"git"}`** at exit 1 carrying git's own message, and the source is still at the old root; removing the induced failure lets the same call succeed, so the case proves a real git failure survives the precheck rather than that something merely went wrong — the precondition is not a rescue | `spec:§6.2` (rev 3.95), #38 |
| TC-PATH-55 | `E-PATH / paths move --with-files, the transport precheck × an option-shaped root` | contract | unit | tracked root spelled `-force` → the precheck runs `git ls-files -- <root>` and reports it tracked, and the CONTROL running the same argument without the `--` is refused by git. ADR-0001 class 1, the sibling of `TC-PATH-39`'s assertion about `git mv`: the amendment adds a second class-1 site and changes neither the first one's argv nor its assertions | `spec:§6.2` (rev 3.95), `spec:§14`, adr:0001, #38 |
| TC-PATH-56 | E-PATH / Creation, the reserved class `epic` | contract | unit | `paths set epic ROOT`, and again as `paths set epic@SCOPE ROOT` → exit 1 on each, JSON code `usage`, the message echoing the token and naming §4's epic reference as what claims the spelling — the scoped form refusing as the reserved CLASS and not as a scope defect, the class branch running before the scope branches | `spec:§4`, `spec:§6.2`, #36 |
| TC-PATH-57 | E-PATH / Creation, a `#`-prefixed class | contract | unit | `paths set '#foo' ROOT`, and again with the task-shaped `'#12'` → exit 1 on each, code `usage`, the message echoing the token and naming §4's task id as what claims a leading `#`; the task-shaped spelling is refused for the same reason as the word-shaped one, `#NN` being no more nameable as a class than `#foo` | `spec:§4`, `spec:§6.2`, #36 |
| TC-PATH-58 | `E-PATH / paths move CLASS[@SCOPE] NEWROOT`, the CLASS token | contract | unit | `paths move epic NEWROOT` and `paths move '#foo' NEWROOT` → refused identically to `paths set`: both writing verbs read the positional through the one `classScope` call, so the reservation sits at every write door and not only at the first one a reader thinks of — the shape `TC-PATH-42` asserts for the ROOT bound | `spec:§4`, `spec:§6.2`, #36 |
| TC-PATH-59 | E-PATH / Creation, the classes the grammar admits | contract | unit | the negative control: `paths set 12 ROOT` (a numerically-spelled class, which `internal/ref` parses as an artifact class — `12:f.md` fails at the store with `not-found`, never at the grammar), a class merely containing a `#` away from the first rune, and an ordinary kebab class → accepted, exit 0, rows written; a reservation that refused these would be a shape rule the grammar does not have | `spec:§4`, `spec:§6.2`, #36 |
| TC-PATH-60 | E-PATH / `paths ls` — site 12 | contract | cli | a `path_dictionary.note` carrying `U+001B` renders `\u{1B}`, with the token, the root and the ephemeral marker beside it byte-identical | `#198`, `spec:§11.1`, `spec:§6.2` |
| TC-PATH-61 | E-PATH / Creation and `paths move`, the two glyphs §11.1 escapes | contract | unit | `paths set` and `paths move` over the full **2 × 2 × 2 matrix**: each of `<` and `&`, in each of the token's two halves (`a<b`, `a&b`, `x@s<c`, `y@s&c`), at each of the two writing doors → all eight exit 1 with a `usage` refusal echoing the token and naming **which half** carries the glyph, and each leaves the door's own trail empty — no `path_dictionary` row and **no `events` row**, the check running ahead of the write; plus two controls in the same row — `a>b`, the glyph the sink does not escape, and an ordinary kebab class, both accepted at exit 0 with their rows written, which is what keeps the refusal from becoming a grammar | `spec:§4`, `spec:§6.2`, `spec:§11.1`, #212 |

### 4.4 TC-META — E-META (the reference §6.4)

Two populations, and only one key has states. P3 partition over the key
domain: (a) the three configuration keys `production_globs`, `idle_days`,
`prime_cap`, settable through `config set` and events-logged; (b) the
three system keys `schema_version`, `events_archived_through`,
`active_verb`, written solely by their owning machinery and not settable;
(c) any key outside the closed schema-v1 set. P4 sits on the value
domains: the canonical-decimal spelling of `idle_days`/`prime_cap`
(refused — a sign, a leading zero, a non-positive value; accepted — a bare
positive decimal), the empty and whitespace-only `production_globs` as
the sanctioned opt-out, `prime_cap` at the cap and cap+1, and `idle_days`
at the R10(b) window edge and one day past it. The canonical check landed
with task #131 — `config set` and the load door now apply one predicate,
so a spelling one accepts is a spelling the other admits — so those rows
are `contract`; the load-door filter landed with #129, so its rows are
`contract` and the two rows that pinned the pre-fix door (TC-META-40,
TC-META-48) were re-pointed at that landing. §6.4.1's
table has rows `active_verb absent` / `active_verb present` and four event
columns, the third — `crash mid-close` — declared as an event no verb
produces.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-META-01 | E-META / Creation | contract | cli | fresh repository → `init` → five `meta` rows: `schema_version`, `events_archived_through = 0`, and `production_globs`, `idle_days`, `prime_cap` at their §5.1 defaults | spec:§9 |
| TC-META-02 | E-META / Creation | contract | cli | seeded instance → `config set idle_days 7` → row updated and one `config` event written in the same transaction | spec:§6.2, spec:§5.9 |
| TC-META-03 | E-META / Attributes & constraints | contract | cli | `config set schema_version 2` → refused, exit 1, row unchanged; system keys are not settable here | spec:§5.1, spec:§6.2 |
| TC-META-04 | E-META / Attributes & constraints | contract | cli | `config set active_verb epic-close` → refused, exit 1, no row created | spec:§5.1, spec:§6.2 |
| TC-META-05 | E-META / Attributes & constraints | contract | cli | `config set events_archived_through 1` → refused, exit 1, row still 0 | spec:§5.1, spec:§6.2 |
| TC-META-06 | E-META / Attributes & constraints | contract | cli | `config set some_new_key 1` → refused; the configuration list is closed in schema v1 | spec:§6.2 |
| TC-META-07 | E-META / Attributes & constraints | contract | cli | `config set idle_days 5` → accepted, exit 0, value stored as `5` (accepted side of the decimal domain) | spec:§6.2 |
| TC-META-08 | E-META / Attributes & constraints | contract | cli | `config set idle_days +5` → refused as non-canonical, exit 1, row unchanged | spec:§6.2, #131 |
| TC-META-09 | E-META / Attributes & constraints | contract | cli | `config set idle_days 007` → refused as a leading-zero spelling, exit 1 | spec:§6.2, #131 |
| TC-META-10 | E-META / Attributes & constraints | contract | cli | `config set idle_days 0` → refused; the domain is positive integers | spec:§6.2 |
| TC-META-11 | E-META / Attributes & constraints | contract | cli | `config set prime_cap -1` → refused by §3.2's leading-dash positional guard before the value domain is reached, `usage`, exit **2** — the negative spelling is refused by shape, not by the key's domain (`TC-META-10`, `config set idle_days 0`, is the same domain's in-domain refusal at exit 1) | spec:§3.2, spec:§6.2, #179 |
| TC-META-12 | E-META / Attributes & constraints | contract | cli | `config set prime_cap +7` → refused as non-canonical | spec:§6.2, #131 |
| TC-META-13 | E-META / Attributes & constraints | contract | cli | `config set prime_cap 007` → refused as a leading-zero spelling | spec:§6.2, #131 |
| TC-META-14 | E-META / Attributes & constraints | contract | cli | `config set prime_cap 7` → accepted, value stored as `7` | spec:§6.2 |
| TC-META-15 | E-META / Attributes & constraints | contract | fuzz | seed family over the canonical-decimal domain: signs, leading zeros, surrounding whitespace, `_` separators, non-ASCII digits, values past 64-bit range | spec:§6.2, spec:§16, #131 |
| TC-META-16 | E-META / Attributes & constraints | contract | cli | `config set production_globs ""` → accepted; the empty value is the sanctioned opt-out and the post-commit untraced-commit warning is disarmed | spec:§6.2, spec:§9 |
| TC-META-17 | E-META / Attributes & constraints | contract | cli | `config set production_globs "   "` → accepted as the same opt-out, warning disarmed | spec:§6.2 |
| TC-META-18 | E-META / Attributes & constraints | contract | cli | `config set production_globs` with an unparseable glob list → refused, exit 1, row unchanged | spec:§6.2 |
| TC-META-19 | E-META / Attributes & constraints | contract | cli | `production_globs` matching `docs/**`, commit touching `docs/x.md` with neither `#NN` nor an epic slug in its message → post-commit yellow untraced-commit warning | spec:§9 |
| TC-META-20 | E-META / Attributes & constraints | contract | cli | same commit whose message carries `#12` → post-commit silent | spec:§9 |
| TC-META-21 | E-META / Attributes & constraints | contract | cli | same commit whose message carries an epic slug → post-commit silent | spec:§9 |
| TC-META-22 | E-META / Attributes & constraints | contract | cli | `idle_days = 3`, task last touched exactly 3 days ago → `verify` → R10(b) at the window edge | spec:§7 R10 |
| TC-META-23 | E-META / Attributes & constraints | contract | cli | `idle_days = 3`, task last touched 4 days ago → `verify` → R10(b) reports it | spec:§7 R10 |
| TC-META-24 | E-META / Attributes & constraints | contract | cli | `prime_cap = N` with exactly N items in a backlog-type list → `prime` → all N printed | spec:§11.1 |
| TC-META-25 | E-META / Attributes & constraints | contract | cli | `prime_cap = N` with N+1 items → `prime` → the list holds N | spec:§11.1 |
| TC-META-26 | E-META / Invariants (b) | contract | cli | `events_archived_through` set to 1 by raw SQL → `verify` → R9 red; no verb can write it, so any non-zero value is the tamper signature | spec:§7 |
| TC-META-27 | E-META / Invariants (b) | contract | cli | `events_archived_through` set to `-1` by raw SQL → `verify` → R9 red; the value must be a non-negative integer and present | spec:§7 |
| TC-META-28 | E-META / Invariants (c) | contract | cli | database carrying an `active_verb` row → `dump` → the serialized `meta` excludes the key defensively; `active_verb` never reaches a dump | spec:§5.1 |
| TC-META-29 | E-META / Invariants (d) | contract | unit | any instance → read `meta.schema_version` and `PRAGMA user_version` → the two agree | spec:§3.1 |
| TC-META-30 | E-META / Invariants (d) | contract | cli | dump whose header version disagrees with its `meta.schema_version` row → `load` → hard refusal, the header being normative | spec:§8.1, spec:§8.5 |
| TC-META-31 | E-META / Invariants (e) | contract | cli | instance with a salt → `config ls` and the tracked dump → no `meta` key carries the salt; it is never a `meta` row | spec:§11.1 |
| TC-META-32 | E-META / Creation | contract | cli | `idle_days` row removed by raw SQL → `verify` → R10 reports an infrastructure failure | spec:§9 |
| TC-META-33 | E-META / Creation | contract | cli | `prime_cap` row removed by raw SQL → `prime` → falls back silently to the seeded default, no warning | spec:§9 |
| TC-META-34 | E-META / Creation | contract | cli | `production_globs` row removed by raw SQL → commit touching production paths → the post-commit warning silently disarms | spec:§9 |
| TC-META-35 | E-META / Creation | contract | cli | dump whose `meta` lacks `schema_version` → `load` → hard refusal naming the missing row, **exit 2** (§8.5's own exit for input that failed the boundary) | spec:§8.5 |
| TC-META-36 | E-META / Creation | contract | cli | dump whose `meta` lacks `events_archived_through` → `load` → hard refusal naming the missing row | spec:§8.5 |
| TC-META-37 | E-META / Creation | contract | cli | dump carrying a `meta` key outside the closed schema-v1 set → `load` → hard refusal naming the key, **exit 2** (§8.5's own exit for input that failed the boundary, as its step-2 refusals carry), database not built | spec:§8.5, #129 |
| TC-META-38 | E-META / Creation | contract | cli | dump carrying `idle_days = -1` → `load` → hard refusal naming the key and the domain `config set` enforces | spec:§8.5 (rev 3.65), #129 |
| TC-META-39 | E-META / Creation | contract | cli | dump carrying an unknown key whose name is long and hostile → `load` → the refusal bounds the dump-supplied text, this door being the stated security boundary | spec:§8.5, #129 |
| TC-META-40 | E-META / Lifetime | contract | cli | crafted dump carrying an `active_verb` row → `load` → refused at the door, the incumbent database untouched and no row admitted to outlive a transaction; the security-posture half of the pair, re-pointed at the amended contract when #129 landed — and on the length dimension the unknown-key text the door echoes is now bounded by the refusal itself, no longer only by §8.5's step-3 caps, the capped `sqlite3_limit` values of the load posture this reference §10.2 step 3 tabulates | #129, spec:§8.5, audit:second-pass §2.4 |
| TC-META-41 | E-META / Creation | contract | cli | older database → migration to DDL(N) → `PRAGMA user_version` is N and `meta.schema_version` mirrors it | spec:§3.1, spec:§8.6 |
| TC-META-42 | E-META / Deletion | char | unit | ACTIVE epic meeting the close gate → `epic close` → `active_verb` is deleted inside the transaction; pin that no BEFORE DELETE trigger covers `meta`, against the literal "every other table" reading of the shorthand §5 carried until amendment `the-schema-section-is-gated` wrote the triggers out | T-1 |
| TC-META-43 | E-META / `active_verb` absent × `epic close` begins | contract | unit | no `active_verb` row → `epic close` starts → the key is present with value `'epic-close'` inside the transaction | spec:§5, spec:§5.1 |
| TC-META-44 | E-META / `active_verb` absent × `epic close` commits | contract | unit | no `active_verb` row → no close transaction commits without having written the key first; the cell is `n/a` by construction | spec:§5.1 |
| TC-META-45 | E-META / `active_verb` absent × crash mid-close | contract | cli | no `active_verb` row → process killed before any close began → the key is still absent, nothing to roll back | spec:§5.1 |
| TC-META-46 | E-META / `active_verb` absent × any close-stamping UPDATE without it | contract | unit | no `active_verb` row → raw UPDATE stamping `CLOSED`/`close_sweep` → `epics_close_gate` aborts, `CLOSED/close_sweep are written only by epic close`, exit 1 | spec:§5, spec:§5.1 |
| TC-META-47 | E-META / `active_verb` present × `epic close` begins | contract | cli | dump seating an `active_verb` row → `load` refuses it at the door, so this state is not entered and a later `epic close` runs normally | spec:§8.5, spec:§5.1, #129 |
| TC-META-48 | E-META / `active_verb` present × `epic close` begins | contract | cli | `active_verb` row planted by raw SQL — the load door refuses the key since #129, so tampering outside every verb is the only route left → `epic close` → refuses on the UNIQUE constraint its own INSERT trips, and keeps refusing for the row's lifetime; the recovery-path half of the pair, re-pointed at that landing | #129, spec:§8.5, audit:second-pass §2.4 |
| TC-META-49 | E-META / `active_verb` present × `epic close` commits | contract | unit | `active_verb` written by a running close → the close commits → the key is absent, deleted in the same transaction | spec:§5.1 |
| TC-META-50 | E-META / `active_verb` present × crash mid-close | contract | cli | `active_verb` written by a running close → process killed before commit → the key is absent, the rollback having removed it | spec:§5.1 |
| TC-META-51 | E-META / `active_verb` present × any close-stamping UPDATE without it | contract | unit | `active_verb` present inside the close transaction → the close's own stamping UPDATE → `epics_close_gate` passes; the sanctioned window | spec:§5, spec:§5.1 |
| TC-META-52 | this reference §6.4.2 / `config ls` | char | cli | seeded instance → `config ls` → pin whether the listing is scoped to the three configuration keys or covers the system keys too | SS-58 |
| TC-META-53 | this reference §6.4.2 / `config ls` | char | cli | seeded instance → `config ls` → pin the ordering and whether any cap applies | SS-48 |
| TC-META-54 | this reference §6.4.2 / observation | contract | cli | instance at schema v1 → `dump` header and `migrate`'s line after a migration → `schema_version` surfaces in the header and in `migrate`'s line as `vK→vN` | spec:§8.1, spec:§8.6 |
| TC-META-55 | this reference §6.4.2 / observation | contract | cli | instance at schema v1 → `verify` → `events_archived_through` surfaces only through R9, no verb printing the row | spec:§7 |
| TC-META-56 | this reference §6.4 / E-META field 3 — the adoption population | contract | unit | each of the six `adopt.*` keys admits exactly its §6.2 closed vocabulary through `config set`, and the accepted value is stored VERBATIM — `config set` is the only writer of a recorded choice, so a value it accepts is one R18 reads back | spec:§6.2; #232 |
| TC-META-57 | this reference §6.4 / E-META field 3 — the adoption population | contract | unit | a value outside a key's vocabulary is the verb-body refusal §6.1 fixes for that class — exit 1, the message naming the key's domain — and the row is left exactly as it was, a refused `config set` never half-writing | spec:§6.2, spec:§6.1; #232 |
| TC-META-58 | this reference §6.4 / E-META field 3 — the empty seed | contract | unit | the EMPTY string is refused at `config set` on every one of the six keys: it is the seed `init` writes to mean "no choice recorded", the one value the machinery writes and no verb can, and §7's R19 is its only reader — a verb that could write it back would let an operator un-record a choice and call it configuration | spec:§6.2, spec:§7 R19; #232 |
| TC-META-59 | this reference §6.4 / E-META field 3 — the closed list | contract | unit | an unknown key inside the `adopt.` namespace is the `unknown-key` refusal, and the message names the WHOLE closed list, both populations, so an operator who mistyped is told what the set is | spec:§6.2; #232 |
| TC-META-60 | this reference §6.4 / E-META field 3 — `config ls` | contract | unit | `config ls` prints the TWO settable populations, configuration keys first and `adopt.*` second, each block sorted by key, and it prints an adoption key at the empty seed rather than hiding a key with no value | spec:§6.2; #232 |
| TC-META-61 | this reference §6.4 / E-META invariant (a) — `init` seeding | contract | unit | `init` seeds all six `adopt.*` rows at the empty string. The seeding is not optional and is not a default in the reader's sense: `config set` can only UPDATE a row, so a key `init` did not seed is a key no verb can ever write | spec:§9, spec:§5.1; #232 |
| TC-META-62 | this reference §10.2 / step 4 (b) — the v2 key set | contract | unit | the load door admits the ELEVEN-key schema-v2 set — v1's five plus the six `adopt.*` — and refuses a twelfth, the refusal naming the dump's own version's set; the door's vocabulary is pinned against what `init` actually seeds, so neither can move alone | spec:§8.5; #232 |
| TC-META-63 | this reference §10.2 / step 4 (b) — the set is per version | contract | unit | a V1-header dump carrying an `adopt.*` key is refused exactly as it was before schema v2 existed, the message naming the schema-v1 five: the set is keyed by the dump's DECLARED version, so transit through the migration cannot launder a key its own version never admitted | spec:§8.5, spec:§8.6; #232 |
| TC-META-64 | this reference §5.1 (E-META) × the branch guard | contract | unit | the seeded empty `tracker_branch` lets a write land on any branch; once it names a branch, a write verb on another branch or on a detached `HEAD` is refused `wrong-branch` at exit 1, the message naming the key's branch (and the current one), and nothing lands; `config set tracker_branch` moves and clears the key from any branch, a detached `HEAD` included | spec:§6.2; #494 |
| TC-META-65 | this reference §5.1 (E-META) × `tracker_branch`'s domain | contract | unit | `config set tracker_branch` refuses `invalid` at exit 1 a value git would not accept as a branch name, judged lexically (whitespace, `..`, `@{`, a trailing `/` or `.lock`, a leading `.`, `~`, the bare `@`), and accepts a plain or slashed name and the empty value | spec:§6.2; #494 |

### 4.5 TC-EVENT — E-EVENT (the reference §6.5)

Not stateful: a row is written once and never changes, so every UPDATE and
DELETE is a trigger abort. The P1 cells here are the two immutability
triggers, the closed 19-value `event` enum, R8's three instance-scoped
exemptions, the `detail` shape contracts, and `import`'s three restated
obligations. P3 partition over the `event` domain: the 19 enum members
versus any value outside them. P4 sits on two edges: the C0+DEL write gate
as it reaches `detail` (`0x1F` refused, `0x20` stored, `0x7E` stored,
`0x7F` refused, `0x80` stored, U+2028 stored), and the `edit` detail
prefix bound on both sides. SS-7's whole-mapping silence gets one `char`
row; the fragments the reference names as stated are asserted where the
cells that carry them live.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-EVENT-01 | E-EVENT / Attributes & constraints | contract | unit | insert one row for each of the 19 enum values → all accepted; the enum is `create`, `edit`, `set-status`, `reopen`, `park`, `unpark`, `rel`, `link`, `unlink`, `archive`, `unarchive`, `story`, `worklog`, `criteria`, `epic`, `paths`, `config`, `import`, `gate-skip` | spec:§5.9 |
| TC-EVENT-02 | E-EVENT / Attributes & constraints | contract | unit | insert an `events` row with `event='promote'` → CHECK aborts, SQLITE_CONSTRAINT family, exit 1 | spec:§5.9 |
| TC-EVENT-03 | E-EVENT / Invariants (a) | char | unit | trigger the `events` no-update and no-delete pair → pin that both raise the same recorded text, `'events is append-only'`; the schema gives it no stated shape | SS-26, audit:first-pass §4 |
| TC-EVENT-04 | E-EVENT / Invariants (a) | contract | unit | existing events row → raw `UPDATE events SET detail=…` → trigger aborts, exit 1, row unchanged | spec:§5, spec:§6.1 |
| TC-EVENT-05 | E-EVENT / Invariants (a) | contract | unit | existing events row → raw `DELETE FROM events` → trigger aborts, exit 1, row present | spec:§5, spec:§6.1 |
| TC-EVENT-06 | E-EVENT / Creation | char | cli | one invocation of each write verb → pin the `events.event` value each writes; the mapping as a whole is stated only in fragments | SS-7 |
| TC-EVENT-07 | E-EVENT / Attributes & constraints | contract | cli | any write verb → the row's `at` is ISO-8601 UTC, and no write verb's signature accepts a caller-supplied timestamp | spec:§5 |
| TC-EVENT-08 | E-EVENT / Attributes & constraints | contract | cli | corpus whose rows carry no timestamps → `import` → the synthesized timestamps are themselves events-marked | spec:§6.2 |
| TC-EVENT-09 | E-EVENT / Attributes & constraints | contract | cli | note payload containing `0x1F` → the write is refused, no events row | spec:§8.1 |
| TC-EVENT-10 | E-EVENT / Attributes & constraints | contract | cli | note payload containing `0x20` → accepted, stored verbatim in `detail` | spec:§8.1 |
| TC-EVENT-11 | E-EVENT / Attributes & constraints | contract | cli | note payload containing `0x7E` → accepted, stored verbatim | spec:§8.1 |
| TC-EVENT-12 | E-EVENT / Attributes & constraints | contract | cli | note payload containing `0x7F` (DEL) → refused, no events row | spec:§8.1 |
| TC-EVENT-13 | E-EVENT / Attributes & constraints | contract | cli | note payload containing `0x80` → accepted, stored verbatim | spec:§8.1 |
| TC-EVENT-14 | E-EVENT / Attributes & constraints | contract | cli | note payload containing U+2028 → accepted, stored verbatim | spec:§8.1 |
| TC-EVENT-15 | E-EVENT / Attributes & constraints | contract | fuzz | seed family over the `detail` write gate: the C0 range, DEL, C1 range, U+2028/U+2029, lone surrogates, overlong encodings, embedded NUL | spec:§8.1, spec:§16 |
| TC-EVENT-16 | E-EVENT / Attributes & constraints | contract | cli | any instance → `dump` → the emitted DDL carries `events_entity ON events(entity)`; the index is canonical and rides in every dump | spec:§5.9 |
| TC-EVENT-17 | E-EVENT / Invariants (b) | contract | cli | events row whose `entity` names a task that does not exist → `verify` → R8 red on grammar-and-existence | spec:§5.9, spec:§7 |
| TC-EVENT-18 | E-EVENT / Invariants (b) | contract | cli | `paths set` writes an instance-scoped `paths` event whose entity carries the dictionary token verbatim → `verify` → R8 skips it by event type, green | spec:§5.9, spec:§7 |
| TC-EVENT-19 | E-EVENT / Invariants (b) | contract | cli | `config set` writes a `config` event whose entity carries the configuration key verbatim → `verify` → R8 skips it by event type, green | spec:§5.9, spec:§7 |
| TC-EVENT-20 | E-EVENT / Invariants (b) | contract | cli | a gate skip writes a `gate-skip` event carrying the fixed instance token → `verify` → R8 skips it by event type, green | spec:§5.9, spec:§7 |
| TC-EVENT-21 | E-EVENT / Invariants (c) | contract | cli | `set-status` with `--note "text"` → the events row's `detail` carries the note text verbatim | spec:§5.9 |
| TC-EVENT-22 | E-EVENT / Invariants (c) | contract | cli | `story block --reason "text"` → a `story` event whose `detail` carries the reason verbatim | spec:§5.9, spec:§6.2 |
| TC-EVENT-23 | E-EVENT / Invariants (c) | contract | cli | `story unblock --resolution "text"` → a `story` event whose `detail` carries the resolution verbatim | spec:§5.9, spec:§6.2 |
| TC-EVENT-24 | E-EVENT / Invariants (c) | contract | cli | `edit` changing two fields with long values → `detail` names the changed fields and carries `old→new` bounded to the stated prefix, marked `'…'` | spec:§5.9 |
| TC-EVENT-25 | E-EVENT / Invariants (c) | contract | cli | `edit` whose new value is shorter than the bound → `detail` carries it whole, unmarked | spec:§5.9 |
| TC-EVENT-26 | E-EVENT / Invariants (c) | contract | cli | `edit` whose new value sits exactly at the bound and one character past it → unmarked at the bound, truncated and marked past it | spec:§5.9 |
| TC-EVENT-27 | E-EVENT / Invariants (c) | contract | cli | one field edited twice within a session → only the bounded prefix of the intermediate value survives in `events`; the full value is in neither the row nor a committed dump | spec:§5.9 |
| TC-EVENT-28 | E-EVENT / Invariants (d) | contract | cli | two `set-status` calls with different notes → both notes survive in `events` while `status_note` holds only the last | spec:§5.9 |
| TC-EVENT-29 | E-EVENT / Creation | contract | cli | write verb whose mutation is refused → no events row is left behind; mutation and events row share one transaction | spec:§6.1 |
| TC-EVENT-30 | E-EVENT / Creation | contract | unit | write verb that succeeds → exactly one events row committed with the mutation, in the same transaction | spec:§6.1 |
| TC-EVENT-31 | E-EVENT / Creation | contract | cli | corpus of tasks in mixed statuses → `import` → one events row per imported task, terminal and non-terminal alike | spec:§6.2, spec:§10 |
| TC-EVENT-32 | E-EVENT / Creation | contract | cli | corpus with a backdated OPEN task → `import` → the task is events-marked, so it is distinguishable from a genuine old one | spec:§10 |
| TC-EVENT-33 | E-EVENT / Creation | contract | cli | corpus with three epics, two of them terminal or worklog-receiving → `import` → one row for each of those two, walked in slug order | spec:§10 |
| TC-EVENT-34 | E-EVENT / Creation | contract | cli | epic that is both terminal and worklog-receiving → `import` → a single row, never two | spec:§10 |
| TC-EVENT-35 | E-EVENT / Creation | contract | cli | terminal epic that received no worklog rows → `import` → one row with empty detail | spec:§10 |
| TC-EVENT-36 | E-EVENT / Creation | contract | cli | non-terminal epic that received no worklog rows → `import` → no epic row for it; the obligation is not a row per imported epic | spec:§10 |
| TC-EVENT-37 | E-EVENT / Creation | contract | cli | epic receiving several worklog rows → `import` → its event's detail carries the compact per-worklog-row date-source map in worklog seq order | spec:§10 |
| TC-EVENT-38 | E-EVENT / Creation | contract | cli | one corpus imported twice into two fresh instances → the two epic-event details byte-agree | spec:§10 |
| TC-EVENT-39 | E-EVENT / Creation | contract | cli | instance already carrying an epic's worklog rows → `import` a corpus supplying worklog rows for that epic → exit 1, code `worklog-exists`, the whole batch rejected and no row appended, so the map's seq keying cannot diverge | spec:§6.2, spec:§10; #130 |
| TC-EVENT-40 | E-EVENT / Creation | contract | cli | imported corpus of all three shapes → `verify` → R12 matches the `import` rows on entity and event, reading no `detail`, green — the detail correlation the amendment defines binds the entity's own transition event, never the import provenance row | spec:§6.2, spec:§7 R12 (rev 3.63); #135 |
| TC-EVENT-41 | E-EVENT / Creation | contract | cli | dump carrying events rows → `load` → the rows are re-emitted with their own seq values and no new events are logged for the load; producer detail defers to the reference §10 | spec:§8.5, spec:§8.6 |
| TC-EVENT-42 | E-EVENT / Deletion | contract | cli | instance with events and `events_archived_through = 0` → `dump` → every row with `seq > 0` is emitted; the boundary is reserved and inactive at v1 | spec:§8.2 |
| TC-EVENT-43 | E-EVENT / Lifetime | contract | cli | status transition carrying a `--note` → the committed dump carries the `detail` payload verbatim; events are in-dump and permanently published | spec:§8.2, spec:§14 |
| TC-EVENT-44 | this reference §6.5.1 / `log <ref>` | contract | cli | entity with more events than N → `log <ref> --limit N` → at most N rows, all for that entity | spec:§6.2 |
| TC-EVENT-45 | this reference §6.5.1 / `log <ref>` | char | cli | `log <ref>` invoked without `--limit` → pin the number of rows returned | SS-41 |
| TC-EVENT-46 | this reference §6.5.1 / `log <ref>` | char | cli | entity with events written out of seq order relative to `at` → `log <ref>` → pin the output ordering | SS-48 |
| TC-EVENT-47 | this reference §6.5.1 / `STATE.md` | contract | cli | instance with more than ten events → `state` → `STATE.md`'s events section carries the last ten | spec:§6.2 |
| TC-EVENT-48 | this reference §6.5.1 / the dump's tail | contract | cli | one status flip → `dump` → the diff against the previous dump is three lines, the header, the state row and the events row | spec:§8.2, `#426` |
| TC-EVENT-49 | this reference §6.5.1 / R12 | contract | cli | terminal task whose matching events row is missing → `verify` → R12 red | spec:§7 |
| TC-EVENT-50 | E-EVENT / `log <ref>` — site 11 | contract | cli | an `events.detail` carrying `U+001B` renders `\u{1B}` on the trail line, with the `seq`, the `at` timestamp and the schema-pinned `event` vocabulary beside it byte-identical | `#198`, `spec:§11.1`, `spec:§5.9` |

### 4.6 TC-SEQ — E-SEQ (the reference §6.6)

Not stateful, store-internal, and reachable through no verb: the cases
come from the card's Invariants (R9's two clauses), Creation (SQLite on
first insert, and `load`'s explicit-id mechanism), Lifetime (never
serialized) and Observation (R9 only). P4 sits on R9's comparison: seq
below, equal to and above `MAX(id)`, plus the absent-row-counts-as-0 edge
against both an empty and a non-empty table. SS-17 is the card's one live
silence and gets a single `char` row; the same literal reading as it
applies to `meta` is pinned at TC-META-42 under `T-1`.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-SEQ-01 | E-SEQ / Identity | contract | unit | fresh instance → insert one row into each of `tasks`, `artifacts`, `events` → one `sqlite_sequence` row per table, keyed by table name | spec:§4, spec:§5 |
| TC-SEQ-02 | E-SEQ / Purpose | contract | unit | create three tasks → `sqlite_sequence(tasks)` is 3 and does not fall back on any later operation; the high-water is never reused | spec:§4 |
| TC-SEQ-03 | E-SEQ / Invariants | contract | cli | `sqlite_sequence(tasks)` equal to `MAX(tasks.id)` → `verify` → R9 green at the boundary | spec:§7 |
| TC-SEQ-04 | E-SEQ / Invariants | contract | cli | `sqlite_sequence(tasks)` set below `MAX(tasks.id)` by raw SQL → `verify` → R9 red | spec:§7 |
| TC-SEQ-05 | E-SEQ / Invariants | contract | cli | `sqlite_sequence(tasks)` above `MAX(tasks.id)` → `verify` → R9 green | spec:§7 |
| TC-SEQ-06 | E-SEQ / Invariants | contract | cli | empty `artifacts` table with no `sqlite_sequence` row → `verify` → R9 green; the clause applies only when the table has rows | spec:§7 |
| TC-SEQ-07 | E-SEQ / Invariants | contract | cli | `artifacts` holding rows while its `sqlite_sequence` row is removed by raw SQL → `verify` → R9 red, the absent row counting as 0 | spec:§7 |
| TC-SEQ-08 | E-SEQ / Invariants | contract | cli | `events_archived_through = 0` and events present → `verify` → R9's second clause, `sqlite_sequence(events)` ≥ the boundary, is satisfied and never red at v1 | spec:§7 |
| TC-SEQ-09 | E-SEQ / Attributes & constraints | char | unit | raw INSERT of a nonsense pair and raw DELETE of a row in `sqlite_sequence` → pin what happens; the schema declares neither a CHECK nor a delete trigger over it | SS-17 |
| TC-SEQ-10 | E-SEQ / Creation | contract | cli | dump whose `tasks` rows carry explicit ids up to K → `load` → `sqlite_sequence(tasks)` is K without the dump carrying sequence data | spec:§8.1 |
| TC-SEQ-11 | E-SEQ / Lifetime | contract | cli | instance with all three AUTOINCREMENT tables populated → `dump` → the dump contains no `sqlite_sequence` statement of any form | spec:§8.1 |
| TC-SEQ-12 | E-SEQ / Creation | contract | cli | older database with populated tables → migration rebuild → the fresh DB's high-water marks match, being set through the `load` path; producer detail defers to the reference §10 | spec:§8.6 |
| TC-SEQ-13 | E-SEQ / not stateful | contract | cli | dump with `events_archived_through = 0` and live events rows → `load` → the events high-water is `max(boundary, MAX(live seq))`, which at v1 is `MAX(live seq)` | spec:§8.2 |
| TC-SEQ-14 | this reference §6.6.1 / observation | contract | cli | populated instance → every read verb's output → no surface prints a sequence value; R9 is the only reader | spec:§7 |


## 5. The instance and its local files

The five cards below are where the tracker meets the filesystem, so their
machines are moved by events **no verb produces** — a `cp`-class copy, a
directory rename, a `git pull`, a crash between two writes, a commit made
with `-n` — and each such column is a P1 cell like any other, with the
vehicle stated honestly (`cli` for nearly all of them: the event is staged
by the test script, the assertion is on the next verb's exit code and
output). Four of the five are **fileborne** in the reference §2's sense —
`absent` is a row of the machine, not a pre-state — so their entry edges
may arrive as table cells rather than only from the Creation field; the
Creation fields are still walked, because a producer named there and
absent from the table (E-DB's `init`, E-SIDECAR's `init`) has no cell to
be covered by. Bulk production by `import`, `load` and the migration
rebuild is **not** enumerated here: those cases belong to §9, and the rows
below stop at the machines' states and gates.

### 5.1 TC-INST — E-INSTANCE (the reference §7.1)

State space: four rows — `no tracker in the working directory`,
`tracker present, digest computable`, `tracker present, path unresolvable`,
`tracker present, salt unreadable or unwritable`. Six event columns, of
which three are events no verb produces (`cp`-class copy of the tree,
directory moved or renamed, `.selftracked/` deleted), declared in the
card's own preamble per the reference §2. E-INSTANCE is **table-backed in
the strict sense** — it is not in the reference §2's fileborne list — so
its entry edges come from Creation only.

**P3 partition — what the upward resolution walk meets** (three classes,
declared by the row-1 × `prime` cell): (a) no tracker anywhere up the
tree; (b) a readable ancestor holding one; (c) an ancestor candidate the
walk cannot read. **P3 partition — the digest domain**: present (twelve
characters over `[0-9a-f]`) versus omitted; the reference states no third
form, and "omitted" is the only stated failure value.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-INST-01 | E-INSTANCE / Creation | contract | cli | empty directory → `init` → `.selftracked/` exists and an instance exists; no identity value has been materialized yet | spec:§9 |
| TC-INST-02 | E-INSTANCE / Creation | contract | cli | tracker with no salt → `prime` → identity value materialized, `prime` being the one read verb permitted to create the salt | spec:§6.1, spec:§11.1 |
| TC-INST-03 | E-INSTANCE / Attributes & constraints | contract | cli | tracker → `prime` → `instance` is exactly twelve characters over the alphabet `[0-9a-f]` (leading 48 bits of the digest) | spec:§11.1 |
| TC-INST-04 | E-INSTANCE / no tracker in the working directory × `prime` | contract | cli | directory with no tracker and none up the tree → `prime` → exit 1, code `not-found`, the present message verbatim including its `init` advice | spec:§6.1, spec:§9 |
| TC-INST-05 | E-INSTANCE / no tracker in the working directory × `prime` | contract | cli | working directory whose ancestor holds a tracker → `prime` → exit 1, code `not-found`, message names that root relative to the working directory and does not mention `init` | spec:§6.1, spec:§9 |
| TC-INST-06 | E-INSTANCE / no tracker in the working directory × `prime` | contract | cli | ancestor candidate made unreadable → `prime` → candidate treated as absent, walk stops there, the present message stands, no permission error surfaced, exit code still 1 | spec:§6.1, spec:§9 |
| TC-INST-07 | E-INSTANCE / no tracker in the working directory × any other verb | contract | cli | no tracker → a write verb (`task create`) → the same `not-found` refusal; the resolution rule binds every verb, not `prime` alone | spec:§6.1 |
| TC-INST-08 | E-INSTANCE / no tracker in the working directory × verb run from a subdirectory | contract | cli | tracker at the repository root, verb run from a subdirectory that holds none → verb refuses and never operates on the ancestor tracker (a named deferral, not a refusal on merit) | spec:§6.1, spec:§9 |
| TC-INST-09 | E-INSTANCE / no tracker in the working directory × `cp`-class copy of the tree | contract | cli | tree with no tracker → `cp -a` the tree → the copy still has no tracker; the state is unchanged and no verb behaves differently in it | spec:§9 |
| TC-INST-10 | E-INSTANCE / no tracker in the working directory × directory moved or renamed | contract | cli | tree with no tracker → rename its directory → nothing changes; the state does not depend on the path | spec:§9 |
| TC-INST-11 | E-INSTANCE / no tracker in the working directory × `.selftracked/` deleted | contract | cli | no tracker present → nothing to delete; assert this row is the landing place of the other rows' deletions, i.e. after deleting a live `.selftracked/` a verb produces exactly the row-1 refusal | spec:§6.1, spec:§9 |
| TC-INST-12 | E-INSTANCE / tracker present, digest computable × `prime` | contract | cli | live tracker → `prime` → `instance` is the first field of the JSON payload, immediately before `epics_active[]`, and the first token of the first line of the human digest | spec:§11.1 |
| TC-INST-13 | E-INSTANCE / tracker present, digest computable × any other verb | char | cli | live tracker → each non-`prime` verb → pin that none of them emits an `instance` field, `prime` holding the only digest call site | SS-19, audit:first-pass §4 |
| TC-INST-14 | E-INSTANCE / tracker present, digest computable × verb run from a subdirectory | contract | cli | live tracker at the root, verb run from a subdirectory → the refusal carries no digest; no salt file is created or read by the walk | spec:§6.1, spec:§11.1 |
| TC-INST-15 | E-INSTANCE / tracker present, digest computable × `cp`-class copy of the tree | contract | cli | `prime` on the source, record the digest → `cp -a` the tree elsewhere → `prime` in the copy reports a different digest (salt travels, path half differs); a copy never reports itself as its source | spec:§2, spec:§11.1 |
| TC-INST-16 | E-INSTANCE / tracker present, digest computable × `cp`-class copy of the tree | contract | cli | source with a configured remote → `cp -a` → the copy's `git remote -v` is the source's remote verbatim; contrast a local `git clone`, whose `origin` is the source path | spec:§10, spec:§11.1 |
| TC-INST-17 | E-INSTANCE / tracker present, digest computable × directory moved or renamed | contract | cli | `prime`, record the digest → rename the containing directory → `prime` reports a different digest; the value is explicitly not stable under a move | spec:§11.1 |
| TC-INST-18 | E-INSTANCE / tracker present, digest computable × `.selftracked/` deleted | contract | cli | live tracker → delete `.selftracked/` → the instance does not remain in this row; the next verb lands in row 1's refusal | spec:§11.1 |
| TC-INST-19 | E-INSTANCE / tracker present, path unresolvable × `prime` | contract | cli | tracker whose containing path cannot be physically resolved → `prime` → the `instance` field is omitted; assert specifically that no unsalted digest and no digest over an unresolved path is emitted | spec:§11.1 |
| TC-INST-20 | E-INSTANCE / tracker present, path unresolvable × any other verb | contract | cli | same setup → a non-`prime` verb → nothing to omit, since no other verb carries the field; the verb's own output is unaffected | spec:§11.1 |
| TC-INST-21 | E-INSTANCE / tracker present, path unresolvable × verb run from a subdirectory | contract | cli | same setup, verb run from a subdirectory with no tracker → the row-1 refusal, carrying no digest, as in the computable row | spec:§11.1 |
| TC-INST-22 | E-INSTANCE / tracker present, path unresolvable × `cp`-class copy of the tree | contract | cli | same setup → `cp -a` → the copy's own resolvability decides which row it is in; the source's unresolvability does not travel | spec:§11.1 |
| TC-INST-23 | E-INSTANCE / tracker present, path unresolvable × directory moved or renamed | contract | cli | same setup → rename → resolvability is re-decided at the new path, not inherited | spec:§11.1 |
| TC-INST-24 | E-INSTANCE / tracker present, path unresolvable × `.selftracked/` deleted | contract | cli | same setup → delete `.selftracked/` → the next verb lands in row 1, not in an unresolvable-path state | spec:§11.1 |
| TC-INST-25 | E-INSTANCE / tracker present, salt unreadable or unwritable × `prime` | contract | cli | read-only checkout (or an unwritable `.selftracked/`) → `prime` → `instance` omitted, no fallback digest, exit unchanged; consumers may treat the field as optional | spec:§11.1 |
| TC-INST-26 | E-INSTANCE / tracker present, salt unreadable or unwritable × any other verb | contract | cli | same setup → a non-`prime` verb → no field to omit and no salt access attempted | spec:§11.1 |
| TC-INST-27 | E-INSTANCE / tracker present, salt unreadable or unwritable × verb run from a subdirectory | contract | cli | same setup, verb run from a subdirectory with no tracker → the row-1 refusal, carrying no digest | spec:§11.1 |
| TC-INST-28 | E-INSTANCE / tracker present, salt unreadable or unwritable × `cp`-class copy of the tree | contract | cli | same setup → `cp -a` → the copy's own salt readability decides its row | spec:§11.1 |
| TC-INST-29 | E-INSTANCE / tracker present, salt unreadable or unwritable × directory moved or renamed | contract | cli | same setup → rename → readability is re-decided at the new path | spec:§11.1 |
| TC-INST-30 | E-INSTANCE / tracker present, salt unreadable or unwritable × `.selftracked/` deleted | contract | cli | same setup → delete `.selftracked/` → the next verb lands in row 1 | spec:§11.1 |
| TC-INST-31 | E-INSTANCE / the resolution walk's stated bounds — physical walk, stops at the root | contract | cli | no tracker anywhere up the tree → a verb run from a deep subdirectory → the walk ascends real parent directories only, stats each candidate, stops at the filesystem root and refuses once; it neither ascends past the root nor re-visits a candidate | spec:§6.1, adr:0001 |
| TC-INST-32 | E-INSTANCE / the resolution walk's stated bounds — stat only, no read, no write | contract | unit | an ancestor holding a populated `.selftracked/` (database, dump, salt) → resolve from a subdirectory beneath it → the walk opens no database, parses no dump and reads no file content: no `-wal`/`-shm` companion appears, no salt file is created, and no file under the candidate's tree is written | spec:§6.1, adr:0001 |
| TC-INST-33 | E-INSTANCE / the resolution walk's stated bounds — symlinked ancestor traversed | contract | cli | an ancestor whose `.selftracked` is a symlink to a directory elsewhere → a verb run beneath it → the walk traverses it and resolves that ancestor rather than treating the symlink as absent; the containment question the traversal raises stays out of scope by P9 (adr:0001 does not defend against a repository-supplied symlink) | spec:§6.1, adr:0001 |

### 5.2 TC-SALT — E-SALT (the reference §7.2)

State space: three rows — `absent`, `present`, `present but
unreadable/unwritable`. Five event columns, of which two are events no
verb produces (`git` operations over the working tree, a `cp`-class copy),
declared in the card's own preamble per the reference §2. E-SALT is
**fileborne**: `absent` is a row, so the one entry edge into `present`
arrives as the `absent × prime` cell rather than only from Creation.

**P3 partition — salt readability** (three classes, and they are the
rows): absent, readable, present-but-inaccessible. The card declares no
value domain over the salt's bytes beyond "a random per-tracker value from
a cryptographic random source", so the value cases below are distinctness
cases, not boundary cases.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-SALT-01 | E-SALT / absent × `prime` | contract | cli | tracker with no `instance.salt` → `prime` → the file is created and a digest is reported; the generated value comes from a cryptographic random source | spec:§6.1, spec:§11.1 |
| TC-SALT-02 | E-SALT / absent × `init` | contract | cli | empty directory → `init` → no `instance.salt` is written; salt creation at `init` was explicitly rejected | spec:§6.1 |
| TC-SALT-03 | E-SALT / absent × any other verb | contract | cli | tracker with no salt → a write verb, then a non-`prime` read verb → no salt file appears and no `instance` field is emitted | spec:§6.1, spec:§11.1 |
| TC-SALT-04 | E-SALT / absent × `git` operations | contract | cli | tracker with no salt → commit, then clone the repository → the clone has no salt; the file is gitignored and cannot arrive by `git` | spec:§9, spec:§11.1 |
| TC-SALT-05 | E-SALT / absent × `cp`-class copy | contract | cli | tracker with no salt → `cp -a` the tree → the copy also has no salt; there is no file to copy, so the copy starts in this same row | spec:§11.1 |
| TC-SALT-06 | E-SALT / present × `prime` | contract | cli | tracker with a salt → `prime` twice → the file is read, not rewritten, and the digest is identical across both runs at the same physical path | spec:§11.1 |
| TC-SALT-07 | E-SALT / present × `init` | contract | cli | tracker with a salt → re-run `init` (and `init --force`) → the salt file's bytes and mtime are unchanged; the non-overwrite property is what makes `init` safe to re-run | spec:§6.1, spec:§16 |
| TC-SALT-08 | E-SALT / present × any other verb | contract | cli | tracker with a salt → a write verb and a non-`prime` read verb → the salt file's bytes are unchanged; the file belongs to `prime` alone | spec:§6.1, spec:§11.1 |
| TC-SALT-09 | E-SALT / present × `git` operations | contract | cli | tracker with a salt → `git add -A` and commit → `git ls-files` does not list `.selftracked/instance.salt` and `git status --short` is clean; it is never committed and never pulled | spec:§9, spec:§11.1 |
| TC-SALT-10 | E-SALT / present × `cp`-class copy | contract | cli | tracker with a salt → `cp -a` the tree → the copy's salt is byte-identical, yet `prime` in the copy reports a different digest, the path half differing | spec:§11.1 |
| TC-SALT-11 | E-SALT / present but unreadable/unwritable × `prime` | contract | cli | salt file made unreadable → `prime` → the `instance` field is omitted with no fallback digest, and no replacement salt is written | spec:§6.1, spec:§11.1, spec:§16 |
| TC-SALT-12 | E-SALT / present but unreadable/unwritable × `init` | contract | cli | same setup → `init` (and `init --force`) → the file is untouched, neither read nor rewritten | spec:§6.1, spec:§16 |
| TC-SALT-13 | E-SALT / present but unreadable/unwritable × any other verb | contract | cli | same setup → a write verb and a non-`prime` read verb → both succeed; neither attempts to read the salt | spec:§6.1, spec:§11.1 |
| TC-SALT-14 | E-SALT / present but unreadable/unwritable × `git` operations | contract | cli | same setup → commit and clone → the file is still untracked; inaccessibility changes nothing about its git status | spec:§9, spec:§11.1 |
| TC-SALT-15 | E-SALT / present but unreadable/unwritable × `cp`-class copy | contract | cli | same setup → `cp -a` → the file and its mode travel; the copy's own readability decides its row | spec:§11.1, spec:§16 |
| TC-SALT-16 | E-SALT / Deletion | char | cli | `prime`, record the digest → delete `instance.salt` → `prime` again → pin that a fresh salt is generated, that the digest for the same path differs, and that nothing reports the replacement | SS-22 |
| TC-SALT-17 | E-SALT / Attributes & constraints | contract | cli | two trackers created on one machine, each primed → their salts differ and their digests differ; the value is per-tracker, not per-machine | spec:§11.1 |
| TC-SALT-18 | E-SALT / Invariants (a) | contract | cli | `prime` on a fresh tracker → no `meta` row holds the salt and the tracked `dump.sql` contains no occurrence of the salt's bytes | spec:§11.1 |
| TC-SALT-19 | E-SALT / Invariants (b) | contract | cli | clean working tree with no salt → `prime` → `git status --short` is still empty; no database write, no dump rewrite, no `STATE.md` change | spec:§6.1, spec:§11.1 |

### 5.3 TC-DB — E-DB (the reference §7.3)

State space of the **version gate**: five rows — `absent (fresh clone)`,
`current`, `behind`, `ahead`, `negative-marked`. Eight event columns: the
four gate outcomes, the migration's two rename outcomes, and two events no
verb produces (a crash between commit and rename, a second verb arriving
during the swap), declared in the card's own preamble per the reference
§2. E-DB is **fileborne** (`absent` is a row), but the two producers that
reach `current` from `absent` — `init` and `load`'s build — appear in the
Creation field and in no column, so they carry their own cases.

**P3/P4 partition — the `user_version` domain.** The three gate-(ii)
columns partition it wherever a database exists, so the rows *are* the
partition and its boundary set: no `user_version` at all (absent), `N-1`
(behind), `N` (current), `N+1` (ahead), and the negative sentinel `-K`,
which is arithmetically below N yet is not the `< N` class. **P3
partition — hydration source** (declared by the `behind × user_version <
N` cell, "same engine, two sources"): the live database, or an old dump
via the versioned whitelist. Reachability note: v0 shipped schema version
1 with an empty transform registry, and every migration-step column below
was written against a synthetic version-2 fixture binary. Since revision
79 the shipped schema version is 2 and `T_1` is a real compiled-in
transform (`internal/load/steps_v1.go`), so those columns also have a
non-synthetic exercise — §16's golden corpus under
`test/migration/testdata/` — beside the synthetic fixtures the cases here
still use.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-DB-01 | E-DB / absent (fresh clone) × gate (i): dump header newer than N | contract | cli | fresh clone whose tracked dump header is newer than N → `load` → exit 2, refusal naming the required upgrade; inside the SessionStart chain the static error JSON's hint names the upgrade path | spec:§8.5, spec:§8.6 |
| TC-DB-02 | E-DB / absent (fresh clone) × gate (i): dump header newer than N | contract | cli | same clone → `prime` → the carve-out: exit **1**, code `not-found`, message names `init`, nothing names an upgrade, and no `dump_requires_newer_binary` field is emitted | spec:§8.6, spec:§11.1 |
| TC-DB-03 | E-DB / absent (fresh clone) × gate (ii): `user_version` < N | contract | cli | fresh clone, no database → any verb → no `< N` comparison is made; `load` takes gate (i) then rebuilds | spec:§8.6 |
| TC-DB-04 | E-DB / absent (fresh clone) × gate (ii): `user_version` = N | contract | cli | same setup → no `= N` comparison is made, there being no `user_version` to read | spec:§8.6 |
| TC-DB-05 | E-DB / absent (fresh clone) × gate (ii): `user_version` > N | contract | cli | same setup → no `> N` comparison is made, for the same reason | spec:§8.6 |
| TC-DB-06 | E-DB / absent (fresh clone) × migration commits, rename succeeds | contract | cli | fresh clone → `load` → the state reaches `current` by `load`'s own build, not by a migration rename; no migration notice is printed | spec:§8.3, spec:§8.6 |
| TC-DB-07 | E-DB / absent (fresh clone) × migration commits, rename fails | contract | cli | same setup → no migration runs, so no rename can fail; a failed `load` build leaves no database behind | spec:§8.3, spec:§8.6 |
| TC-DB-08 | E-DB / absent (fresh clone) × crash between commit and rename | contract | cli | same setup, `load` interrupted mid-build → no sentinel mark exists to persist and no partial database lands; the row is still `absent` | spec:§8.3, spec:§8.6 |
| TC-DB-09 | E-DB / absent (fresh clone) × a second verb arrives during the swap | contract | cli | fresh clone, two verbs racing `load` → there is no migration swap to arrive during; assert the loser's outcome is `load`'s own contention path, not the gate's | spec:§8.6 |
| TC-DB-10 | E-DB / current (`user_version` = N) × gate (i): dump header newer than N | contract | cli | `user_version` = N, tracked dump header > N → any write verb → exit 2, forward-only refusal, and it repeats on every retry (permanent, not retryable) | spec:§8.6 |
| TC-DB-11 | E-DB / current (`user_version` = N) × gate (i): dump header newer than N | contract | cli | same setup → `prime` → the condition is reported non-fatally as `dump_requires_newer_binary`, exit 0 | spec:§11.1 |
| TC-DB-12 | E-DB / current (`user_version` = N) × gate (ii): `user_version` < N | contract | cli | `user_version` = N → the `< N` branch never fires; assert no migration notice on stderr for any verb | spec:§8.6 |
| TC-DB-13 | E-DB / current (`user_version` = N) × gate (ii): `user_version` = N | contract | cli | `user_version` = N, dump header = N → any verb → the gate passes and the verb proceeds, exit 0 | spec:§8.6 |
| TC-DB-14 | E-DB / current (`user_version` = N) × gate (ii): `user_version` > N | contract | cli | `user_version` = N → the `> N` branch never fires; no forward-only refusal is emitted | spec:§8.6 |
| TC-DB-15 | E-DB / current (`user_version` = N) × migration commits, rename succeeds | contract | cli | current database → any verb → no migration is triggered, so no rename occurs and `prime` carries no `migrated` field | spec:§8.6 |
| TC-DB-16 | E-DB / current (`user_version` = N) × migration commits, rename fails | contract | cli | current database → no migration, so no rename to fail; the database file is never replaced | spec:§8.6 |
| TC-DB-17 | E-DB / current (`user_version` = N) × crash between commit and rename | contract | cli | current database, verb killed mid-run → no sentinel mark is written, so no negative mark can appear; the next verb proceeds normally | spec:§3.1, spec:§8.6 |
| TC-DB-18 | E-DB / current (`user_version` = N) × a second verb arrives during the swap | contract | cli | current database, two concurrent verbs → no swap exists to arrive during; contention resolves by the ordinary lock path, not by the migration gate | spec:§3.1, spec:§8.6 |
| TC-DB-19 | E-DB / behind (`user_version` < N) × gate (i): dump header newer than N | contract | cli | `user_version` = N-1 **and** tracked dump header > N → any verb → the dump check runs first and refuses exit 2; no migration is attempted | spec:§8.6 |
| TC-DB-20 | E-DB / behind (`user_version` < N) × gate (ii): `user_version` < N | contract | cli | `user_version` = N-1, dump header = N → `migrate` → hydrate from the live database, run the transform chain, build a fresh DDL(N) database in a temp file, run Stage 0 plus the §8.5 battery, rename atomically, then re-dump | spec:§8.6 |
| TC-DB-21 | E-DB / behind (`user_version` < N) × gate (ii): `user_version` < N | contract | cli | fresh clone whose tracked dump sits below N → `load` → the same engine hydrates from the **old dump via the versioned whitelist** instead of from a live database, and the tracked dump is not rewritten | spec:§8.6 |
| TC-DB-22 | E-DB / behind (`user_version` < N) × gate (ii): `user_version` < N | contract | cli | `user_version` = N-1 → a **read** verb → refused `needs-migration`, exit 2, hint `strk migrate`, the message stating the team consequence; the database stays at N-1 and its body does not run | spec:§6.1, spec:§8.6 |
| TC-DB-23 | E-DB / behind (`user_version` < N) × gate (ii): `user_version` = N | contract | cli | `user_version` = N-1 → the `= N` branch never fires; the verb does not proceed without migrating | spec:§8.6 |
| TC-DB-24 | E-DB / behind (`user_version` < N) × gate (ii): `user_version` > N | contract | cli | `user_version` = N-1 → the `> N` branch never fires; no forward-only refusal is emitted | spec:§8.6 |
| TC-DB-25 | E-DB / behind (`user_version` < N) × migration commits, rename succeeds | contract | cli | `user_version` = N-1, sidecar arm finds no external change → migration completes → state is `current`, the dump is re-serialized with the current serializer and the sidecar is updated | spec:§8.4, spec:§8.6 |
| TC-DB-26 | E-DB / behind (`user_version` < N) × migration commits, rename succeeds | contract | cli | `user_version` = N-1, tracked dump changed externally before the swap → migration completes → state is `current` but the migration stays **DB-side only**: the tracked dump and the sidecar are untouched | spec:§8.4, spec:§8.6 |
| TC-DB-27 | E-DB / behind (`user_version` < N) × migration commits, rename fails | contract | cli | `user_version` = N-1, rename made to fail → the mark is restored to K and the state is `behind`; the next `migrate` simply re-migrates and nothing is discarded | spec:§8.6 |
| TC-DB-28 | E-DB / behind (`user_version` < N) × crash between commit and rename | contract | cli | crash injected after commit and before rename, sentinel mark **persisting** → the state is `negative-marked` and the next verb meets the mark rule | spec:§8.6 |
| TC-DB-29 | E-DB / behind (`user_version` < N) × crash between commit and rename | contract | cli | same crash, sentinel mark **not durable** (`synchronous` at the driver default) → the state is still `behind` and the next `migrate` re-migrates; the loss is safe by design | spec:§3.1, spec:§8.6 |
| TC-DB-30 | E-DB / behind (`user_version` < N) × a second verb arrives during the swap | contract | prop | two same-machine `migrate` runs racing → the loser blocks on the lock, re-checks `user_version` on its own handle, sees the completed migration and reports nothing left to migrate | spec:§8.6 |
| TC-DB-31 | E-DB / behind (`user_version` < N) × a second verb arrives during the swap | char | unit | drive the gate function `loserOutcome` directly and pin its three recorded branches — a re-check that sees the current version proceeds; a negative sentinel gives the stated `migration-interrupted`-class refusal; a version changed under the lock gives `migration-race`, "the database changed to schema v`<N>` under the migration lock — re-run", exit 2 — the race itself being unreachable in a shipped binary, which compiles one schema version and ships an empty `Steps` registry | SS-55, audit:second-pass §3 |
| TC-DB-32 | E-DB / ahead (`user_version` > N) × gate (i): dump header newer than N | contract | cli | `user_version` = N+1 **and** dump header > N → any verb → the gate-(i) refusal fires first, exit 2, forward-only | spec:§8.6 |
| TC-DB-33 | E-DB / ahead (`user_version` > N) × gate (ii): `user_version` < N | contract | cli | `user_version` = N+1 → the `< N` branch never fires; no migration is attempted | spec:§8.6 |
| TC-DB-34 | E-DB / ahead (`user_version` > N) × gate (ii): `user_version` = N | contract | cli | `user_version` = N+1 → the `= N` branch never fires; the verb does not proceed | spec:§8.6 |
| TC-DB-35 | E-DB / ahead (`user_version` > N) × gate (ii): `user_version` > N | contract | cli | `user_version` = N+1, dump header = N → any verb → fails closed with the forward-only refusal, exit 2; no schema this binary has not seen is operated on | spec:§8.6 |
| TC-DB-36 | E-DB / ahead (`user_version` > N) × migration commits, rename succeeds | contract | cli | `user_version` = N+1 → the refusal is terminal for this binary, so no migration runs and no rename occurs | spec:§8.6 |
| TC-DB-37 | E-DB / ahead (`user_version` > N) × migration commits, rename fails | contract | cli | `user_version` = N+1 → no migration, so no rename to fail; the database file is never replaced | spec:§8.6 |
| TC-DB-38 | E-DB / ahead (`user_version` > N) × crash between commit and rename | contract | cli | `user_version` = N+1, verb killed mid-run → no migration commit exists to crash between, so no negative mark appears | spec:§8.6 |
| TC-DB-39 | E-DB / ahead (`user_version` > N) × a second verb arrives during the swap | contract | cli | `user_version` = N+1, two concurrent verbs → both meet the same terminal refusal; there is no swap to arrive during | spec:§8.6 |
| TC-DB-40 | E-DB / negative-marked (`-K`) × gate (i): dump header newer than N | contract | cli | `user_version` = `-K` **and** dump header > N → any verb → gate (i) refuses first, exit 2, forward-only; gate (i) reads no `user_version` at all | spec:§8.6 |
| TC-DB-41 | E-DB / negative-marked (`-K`) × gate (ii): `user_version` < N | contract | cli | `user_version` = `-K`, dump header = N → any verb other than `load` → exit 2 retryable refusal naming `load --force`, not a migration | spec:§8.6 |
| TC-DB-42 | E-DB / negative-marked (`-K`) × gate (ii): `user_version` < N | contract | cli | same setup → `load` (and `load --force`) → the gate skips comparison (ii) entirely, so the named recovery stays reachable | spec:§8.6 |
| TC-DB-43 | E-DB / negative-marked (`-K`) × gate (ii): `user_version` < N | char | cli | `-K` versus an ordinary `K < N` on otherwise identical databases → pin the observable discriminator (which value routes to the mark refusal and which to migration); the step that tells them apart is implied, never written | T-15 |
| TC-DB-44 | E-DB / negative-marked (`-K`) × gate (ii): `user_version` = N | contract | cli | `user_version` = `-K` → the `= N` branch never fires; schema versions start at 1, so a negative mark is never equal to N | spec:§8.6 |
| TC-DB-45 | E-DB / negative-marked (`-K`) × gate (ii): `user_version` > N | contract | cli | `user_version` = `-K` → the `> N` branch never fires; a negative mark is never above N | spec:§8.6 |
| TC-DB-46 | E-DB / negative-marked (`-K`) × migration commits, rename succeeds | contract | cli | marked (superseded) file, migration's rename completes → the marked file is replaced by the DDL(N) build and the state is `current` | spec:§8.6 |
| TC-DB-47 | E-DB / negative-marked (`-K`) × migration commits, rename fails | contract | cli | marked file, rename made to fail → the mark is restored to K and the state is `behind`; the next `migrate` re-migrates, never a forced discard | spec:§8.6 |
| TC-DB-48 | E-DB / negative-marked (`-K`) × crash between commit and rename | contract | cli | mark persisting after a crash → every verb refuses exit 2 with a retryable message naming `load --force` as the last-resort rebuild | spec:§8.6 |
| TC-DB-49 | E-DB / negative-marked (`-K`) × a second verb arrives during the swap | contract | cli | swap in flight, a second verb arrives and its BUSY survives the `busy_timeout` budget → exit 2 with a hint that another process may be migrating, advising retry | spec:§3.1, spec:§8.6 |
| TC-DB-50 | E-DB / this reference §7.3.1, declared list 1 (migration notices) | contract | cli | `strk migrate` is a registered verb, the one that migrates; every other verb meeting an older schema is refused `needs-migration` naming it | spec:§6.2, spec:§8.6 |
| TC-DB-51 | E-DB / this reference §7.3.1, declared list 1 (migration notices) | contract | cli | migration triggered under every output-limiting flag the verb accepts → the notice line appears on stderr every time; no flag suppresses it | spec:§8.6 |
| TC-DB-52 | E-DB / this reference §7.3.1, declared list 1 (migration notices) | contract | cli | migration run by `migrate` → its stdout line names `vK→vN` and the team consequence, and its JSON carries `"action": "migrated"` with `from` and `to` | spec:§8.6 |
| TC-DB-53 | E-DB / this reference §7.3.1, declared list 2 (hydration obligations) | contract | unit | transform emitting rows out of serializer PK order → the rebuild's INSERT-firing gates abort; ordered emission of the same rows succeeds | spec:§8.6 |
| TC-DB-54 | E-DB / this reference §7.3.1, declared list 2 (hydration obligations) | contract | unit | transform that renumbers worklog rows leaving a gap in an epic's seq → rebuild aborts on `worklog_seq_contiguous`; the contiguous re-emission of the same rows succeeds | spec:§8.6 |
| TC-DB-55 | E-DB / Creation | contract | unit | empty directory → `init` → the database is stamped `application_id` = the project magic and `user_version` = N | spec:§3.1, spec:§9 |
| TC-DB-56 | E-DB / Creation | contract | unit | same database → the schema version is mirrored in `meta`, matching `user_version` | spec:§3.1 |
| TC-DB-57 | E-DB / Creation | contract | cli | fresh clone, `load` interrupted mid-build → no `db.sqlite` lands; the build is a temp file renamed atomically only on success | spec:§8.3 |
| TC-DB-58 | E-DB / Deletion | contract | cli | live database with local rows, tracked dump that fails a §8.5 gate → `load --force` → refuses before anything local is replaced; the database's rows are unchanged and the discard is the last step, not the first — and the message that ANNOUNCES the discard is printed no earlier, so a §8.5-gate refusal is silent on it (the gate battery itself is §9's; evidenced by `TC-REG-48`, no fixture binding this row by id) | spec:§8.3, spec:§8.5 |
| TC-DB-59 | E-DB / Attributes & constraints | contract | unit | fresh database → every one of the twelve declared tables is `STRICT` | spec:§5 |
| TC-DB-60 | E-DB / Attributes & constraints | contract | unit | fresh database → exactly nine tables are `WITHOUT ROWID`: `meta`, `path_dictionary`, `epics`, `epic_criteria`, `task_links`, `stories`, `worklog`, `task_artifacts`, `epic_artifacts` | spec:§5 |
| TC-DB-61 | E-DB / Attributes & constraints | contract | unit | fresh database → exactly three tables keep a rowid — `tasks`, `artifacts`, `events` — each declaring `INTEGER PRIMARY KEY AUTOINCREMENT`, which is why E-SEQ has three rows | spec:§5 |
| TC-DB-62 | E-DB / Attributes & constraints | contract | unit | any pooled connection → `foreign_keys` = 1, `recursive_triggers` = 1, `trusted_schema` = 0, `busy_timeout` = 5000, `_dqs` = 0 | spec:§3.1 |
| TC-DB-63 | E-DB / Attributes & constraints | contract | unit | a write verb's connection → `locking_mode` = EXCLUSIVE and `synchronous` = FULL, in addition to the base pragmas | spec:§3.1 |
| TC-DB-64 | E-DB / Attributes & constraints | contract | unit | a read verb's connection → `query_only` = 1 for the verb's own body | spec:§3.1 |
| TC-DB-65 | E-DB / Attributes & constraints | contract | unit | a write verb → `PRAGMA optimize` runs at the end of its connection's life | spec:§3.1 |
| TC-DB-66 | E-DB / Attributes & constraints | contract | unit | any connection → `journal_mode` is the default rollback journal and never `wal`; no `-wal` file appears beside the database | spec:§3.1 |
| TC-DB-67 | E-DB / Invariants (a) | contract | prop | write verb holding a connection → the exclusive OS lock is taken at the first write and held until the connection closes, excluding other processes from that point | spec:§3.1 |
| TC-DB-68 | E-DB / Invariants (a) | contract | prop | read verb concurrent with a write verb including its dump-regeneration tail → it retries within `busy_timeout`; a final BUSY is exit 2 with `{"error":{"code":"busy"}}` | spec:§3.1 |
| TC-DB-69 | E-DB / Invariants (b) | contract | unit | the §8.6 migration-lock connection → `busy_timeout` = 0, with jittered retries at the gate level inside the same 5000 ms budget, and a final BUSY exits 2 | spec:§3.1 |
| TC-DB-70 | E-DB / Invariants (b) | contract | unit | the same connection → `locking_mode` is **not** EXCLUSIVE, so a failed `BEGIN` does not hold the SHARED lock until close | spec:§3.1 |
| TC-DB-71 | E-DB / Invariants (b) | contract | unit | the same connection → `synchronous` is at the driver default, the sentinel mark being its one durable write and its loss on crash being safe | spec:§3.1 |
| TC-DB-72 | E-DB / Invariants (c) | contract | unit | a connection opened without the DSN pragmas → CHECKs, the WIP unique index, STRICT typing and NOT NULL still bind, while foreign keys do not; FKs bind per-connection and the rest bind any process | spec:§1.1 |
| TC-DB-73 | E-DB / Attributes & constraints | contract | unit | the compiled-in DDL parsed for every CHECK constraint and every trigger it declares → each must name a red fixture that exists, and each named fixture must be a declared subtest → a planted extra trigger, a reworded CHECK and a mistyped fixture name all fail, in both directions and on the count | spec:§5, spec:§16 |
| TC-DB-74 | E-DB / Attributes & constraints | contract | unit | the same parser driven directly → it finds at least 30 gates and names two known ones; the completeness gate above is only evidence while the parser reads the schema, and an empty parse would report perfect agreement with an empty map | spec:§5, spec:§16 |

| TC-DB-75 | E-DB / Invariants (a) — the read side's first statement | contract | unit | the negative control of amendment `a-durable-artifact-is-read-from-one-instant`: a reader that STARTS while a write verb holds the exclusive lock is unchanged by the fact that its pass now runs inside one transaction — `schema.BeginRead` either fails busy/locked itself or returns a transaction whose FIRST statement does, and neither reads through the lock. Asserted as a leg of the existing exclusive-lock gate, on the connection that already holds it, so the row costs no second `busy_timeout` wait. Without it, a transaction taken one statement earlier is exactly where the exit-2 `busy` contract of `TC-DB-68` would shift silently | spec:§3.1, #180 |
| TC-DB-76 | E-DB / the schema's own teeth — `tasks_inreview_exit_note` at schema v2 | contract | unit | a raw `UPDATE` leaving IN-REVIEW with a WHITESPACE-ONLY `status_note` is refused by the trigger, an EMPTY one is still refused, and a real verdict is still admitted. The refusal is identified by the trigger's own RAISE text and not by "an error happened" — several other teeth on this table abort too — and the case is carried in the DDL package's own gate corpus as well, which is where the raw-UPDATE floor belongs. No verb's behaviour changes — the verb path has refused a blank verdict since rev 3.93 — what rose is the raw-UPDATE floor, and the edit could move only with the first §8.6 schema-version bump | spec:§5, spec:§8.6; #261 |
| TC-DB-77 | E-DB / Creation — the database file's mode | contract | unit | empty directory → `init`'s build → `db.sqlite` is at mode 0600 whatever the process umask, the file being created owner-only before SQLite opens it rather than left to the umask | spec:§9; #329 |
| TC-DB-78 | E-DB / Creation — the database file's mode | contract | unit | tracked dump → `load`'s build → the database it puts in place is at mode 0600 whatever the process umask, the temp file the build makes being the one SQLite fills and the one the rename lands. The §8.6 migration rebuild reaches the same `load.Build` and is pinned by this row, not by one of its own | spec:§8.6, spec:§9; #329 |
| TC-DB-79 | E-DB / current (`user_version` = N) × tracked dump header below N, sidecar matching | contract | cli | §8.4 branch (5) → any verb but `migrate` → refused `needs-migration`, exit 2, the message naming the state and both causes and no crash; the tracked dump is untouched | spec:§8.4, spec:§8.6 |
| TC-DB-80 | E-DB / current (`user_version` = N) × tracked dump header below N, sidecar matching | contract | cli | §8.4 branch (5) → `migrate` → re-dump with the stderr notice and the `re-dumped` line; dump header at N, sidecar follows | spec:§8.4, spec:§8.6 |
| TC-DB-81 | E-DB / absent (fresh clone) × tracked dump below N | contract | cli | no database → `migrate` → builds the database from the tracked dump as `load` does, then re-dumps at N | spec:§8.6 |
| TC-DB-82 | E-DB / current (`user_version` = N) × `migrate` | contract | cli | current database and dump → `migrate` → exit 0, `nothing to migrate`, JSON `"action": "none"`, nothing written | spec:§8.6 |

### 5.4 TC-SIDE — E-SIDECAR (the reference §7.4)

State space of the **divergence machine** — the state of a triple
(database, tracked `dump.sql`, sidecar): four rows —
`sidecar matches the tracked dump`,
`sidecar does not match, regeneration from the DB equals the tracked file`,
`sidecar does not match, regeneration differs`, `sidecar absent`. Eight
event columns, of which two are events no verb produces (`git pull` /
checkout / hand edit of the tracked dump, a crash between a dump write and
the sidecar update), declared in the card's own preamble per the reference
§2; the write-verb column is named at the verb's **start**, so a refusal
is one of the event's outcomes. E-SIDECAR is **fileborne**, but the
entries into `absent` sit in the Creation field, no verb removing a
sidecar.

**The dump-presence dimension**, declared in the card's preamble and part
of coverage derivation, is crossed with the four rows by **P5** pairwise
sampling rather than doubling the table: arm (1) an absent sidecar refuses
outright; arm (2) an absent tracked dump is its own refusal whose recovery
re-derives the dump from the database; when both are missing the sidecar
arm wins. **P3 partition — the operator's recovery direction** (declared
by the beneath-table list): tracked dump is the good side; local database
is the good side; both sides hold unique work, where the recipe stops.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-SIDE-01 | E-SIDECAR / sidecar matches the tracked dump × a write verb starts | contract | cli | matching triple → a write verb → no external change is found, the verb proceeds, and its dump-regeneration tail rewrites the sidecar, leaving `matching` | spec:§8.3, spec:§8.4 |
| TC-SIDE-02 | E-SIDECAR / sidecar matches the tracked dump × a write verb starts | contract | cli | matching triple whose database `user_version` is ahead of the tracked dump's header version (two states no marker tells apart, §8.4) → the write verb is refused `needs-migration`, exit 2, naming `strk migrate`, which alone re-dumps it | spec:§8.4, spec:§8.6 |
| TC-SIDE-03 | E-SIDECAR / sidecar matches the tracked dump × `prime` | contract | cli | matching triple → `prime` → `"dump_divergence": false`, read-only, and the triple is unchanged afterwards | spec:§11.1 |
| TC-SIDE-04 | E-SIDECAR / sidecar matches the tracked dump × `dump` | contract | cli | matching triple → `dump` → the dump is re-serialized and the sidecar rewritten, leaving `matching` | spec:§8.3, spec:§8.4 |
| TC-SIDE-05 | E-SIDECAR / sidecar matches the tracked dump × `load` | char | cli | matching triple with a database present → plain `load` → pin the refusal as the recorded exit 1 with JSON `code` `exists`; the specification states neither | SS-28, audit:first-pass §4 |
| TC-SIDE-06 | E-SIDECAR / sidecar matches the tracked dump × `load --force` | contract | cli | matching triple → `load --force` with a parsing dump → the divergence summary is printed first, local database state is discarded, and the sidecar records the loaded dump, leaving `matching` | spec:§8.3, spec:§8.5 |
| TC-SIDE-07 | E-SIDECAR / sidecar matches the tracked dump × a migration completes | contract | cli | matching triple, migration completes → the dump is re-serialized with the current serializer and the sidecar updated, leaving `matching` | spec:§8.4, spec:§8.6 |
| TC-SIDE-08 | E-SIDECAR / sidecar matches the tracked dump × `git pull` / checkout / hand edit of the tracked dump | contract | cli | matching triple → hand-edit the tracked dump → the state is `mismatched-and-differing`: the tracked file moved while neither sidecar nor database did | spec:§8.4 |
| TC-SIDE-09 | E-SIDECAR / sidecar matches the tracked dump × crash between a dump write and the sidecar update | contract | cli | matching triple, write verb killed after the dump and `STATE.md` are written and before the sidecar hash → the state is `mismatched-but-regeneration-equal` | spec:§8.3, spec:§8.4 |
| TC-SIDE-10 | E-SIDECAR / sidecar does not match, regeneration from the DB equals the tracked file × a write verb starts | contract | cli | crash residue in place → a write verb → it heals the sidecar and proceeds, leaving `matching`; no refusal | spec:§8.4 |
| TC-SIDE-11 | E-SIDECAR / sidecar does not match, regeneration from the DB equals the tracked file × `prime` | contract | cli | same state → `prime` → the comparison runs read-only and the triple is unchanged; the reported flag is whatever the comparison yields, and nothing is written | spec:§8.4, spec:§11.1 |
| TC-SIDE-12 | E-SIDECAR / sidecar does not match, regeneration from the DB equals the tracked file × `dump` | contract | cli | same state → `dump` → re-serializes and rewrites the sidecar, leaving `matching` | spec:§8.3, spec:§8.4 |
| TC-SIDE-13 | E-SIDECAR / sidecar does not match, regeneration from the DB equals the tracked file × `load` | contract | cli | same state, a database exists → plain `load` → refuses and the triple stands unchanged | spec:§11.1 |
| TC-SIDE-14 | E-SIDECAR / sidecar does not match, regeneration from the DB equals the tracked file × `load --force` | contract | cli | same state → `load --force` with a parsing dump → local database state is discarded and the sidecar records the loaded dump, leaving `matching` | spec:§8.3, spec:§8.5 |
| TC-SIDE-15 | E-SIDECAR / sidecar does not match, regeneration from the DB equals the tracked file × a migration completes | contract | cli | same state, migration completes → the sidecar arm alone was snapshotted before the swap, so the migration stays DB-side only and the triple stands | spec:§8.4, spec:§8.6 |
| TC-SIDE-16 | E-SIDECAR / sidecar does not match, regeneration from the DB equals the tracked file × `git pull` / checkout / hand edit of the tracked dump | contract | cli | same state → a pull rewrites the tracked dump → the state becomes `mismatched-and-differing` (the crash-plus-pull compound) | spec:§8.4 |
| TC-SIDE-17 | E-SIDECAR / sidecar does not match, regeneration from the DB equals the tracked file × crash between a dump write and the sidecar update | contract | cli | same state, a second interruption in the same window → the state is unchanged; it is defined by the comparison, not by how often it was reached | spec:§8.3, spec:§8.4 |
| TC-SIDE-18 | E-SIDECAR / sidecar does not match, regeneration differs × a write verb starts | contract | cli | tracked dump changed under the database → a write verb → it refuses before writing anything and the triple stands; nothing overwrites the pulled dump | spec:§8.4 |
| TC-SIDE-19 | E-SIDECAR / sidecar does not match, regeneration differs × a write verb starts | contract | cli | same setup → the refusal's text names **both** recovery directions and the test that selects between them | spec:§8.4 (rev 3.56), #132 |
| TC-SIDE-20 | E-SIDECAR / sidecar does not match, regeneration differs × `prime` | contract | cli | same state → `prime` → `"dump_divergence": true`, exit 0, read-only and safe while diverged | spec:§11.1 |
| TC-SIDE-21 | E-SIDECAR / sidecar does not match, regeneration differs × `dump` | contract | cli | same state → `dump` → the sanctioned local-database-is-good recovery: the dump is re-derived from the database and the sidecar rewritten, leaving `matching` | spec:§8.3, spec:§8.4 |
| TC-SIDE-22 | E-SIDECAR / sidecar does not match, regeneration differs × `load` | contract | cli | same state, a database exists → plain `load` → refuses and the triple stands | spec:§11.1 |
| TC-SIDE-23 | E-SIDECAR / sidecar does not match, regeneration differs × `load --force` | contract | cli | same state, local database holding rows the dump lacks → `load --force` with a parsing dump → those rows are gone and the sidecar records the loaded dump, leaving `matching`; total loss in this direction is the specified outcome, not a defect | spec:§8.3, spec:§8.5 |
| TC-SIDE-24 | E-SIDECAR / sidecar does not match, regeneration differs × a migration completes | contract | cli | same state, migration completes → DB-side only: the tracked dump is not written and the triple stands | spec:§8.4, spec:§8.6 |
| TC-SIDE-25 | E-SIDECAR / sidecar does not match, regeneration differs × `git pull` / checkout / hand edit of the tracked dump | contract | cli | same state → a further external rewrite → the state is unchanged; the tracked file still differs from the regeneration | spec:§8.4 |
| TC-SIDE-26 | E-SIDECAR / sidecar does not match, regeneration differs × crash between a dump write and the sidecar update | contract | cli | same state → `dump` (the only producer that reaches a dump write here) interrupted before the sidecar hash → the state becomes `mismatched-but-regeneration-equal` | spec:§8.3, spec:§8.4 |
| TC-SIDE-27 | E-SIDECAR / sidecar absent × a write verb starts | contract | cli | database present, sidecar deleted, tracked dump present → a write verb → it refuses outright and does **not** fall through to the regenerate-and-compare; nothing is written | spec:§8.4 |
| TC-SIDE-28 | E-SIDECAR / sidecar absent × a write verb starts | contract | cli | same setup → the refusal names the same two-direction recovery choice as the external-change refusal, never a bare "run `load`" | spec:§8.4 (rev 3.56), spec:§11.1, #132 |
| TC-SIDE-29 | E-SIDECAR / sidecar absent × `prime` | contract | cli | sidecar absent → `prime` → the state is treated as divergent and reported as such, read-only | spec:§8.4, spec:§11.1 |
| TC-SIDE-30 | E-SIDECAR / sidecar absent × `dump` | contract | cli | sidecar absent, database present → `dump` → re-serializes and writes the sidecar, leaving `matching` | spec:§8.3, spec:§8.4 |
| TC-SIDE-31 | E-SIDECAR / sidecar absent × `load` | contract | cli | fresh clone: no database, no sidecar → `load` → the database is built and the sidecar written, leaving `matching` | spec:§8.3, spec:§8.5 |
| TC-SIDE-32 | E-SIDECAR / sidecar absent × `load` | contract | cli | sidecar absent but a database exists → plain `load` → refuses and the triple stands | spec:§11.1 |
| TC-SIDE-33 | E-SIDECAR / sidecar absent × `load --force` | contract | cli | sidecar absent, database present → `load --force` with a parsing dump → local state is discarded and the sidecar records the loaded dump, leaving `matching` | spec:§8.3, spec:§8.5 |
| TC-SIDE-34 | E-SIDECAR / sidecar absent × a migration completes | contract | cli | sidecar absent, migration completes → the sidecar arm finds no match, so the migration stays DB-side only and no sidecar is created | spec:§8.4, spec:§8.6 |
| TC-SIDE-35 | E-SIDECAR / sidecar absent × `git pull` / checkout / hand edit of the tracked dump | contract | cli | sidecar absent → a pull rewrites the tracked dump → the sidecar is still absent and the state is still divergent, whatever the dump does | spec:§8.4 |
| TC-SIDE-36 | E-SIDECAR / sidecar absent × crash between a dump write and the sidecar update | contract | cli | sidecar absent, a dump write interrupted before the sidecar step → the sidecar is still absent; the step that did not run is the one that would have created it | spec:§8.3, spec:§8.4 |
| TC-SIDE-37 | E-SIDECAR / this reference §7.4.1, dump-presence dimension | contract | cli | sidecar present, tracked `dump.sql` deleted → a write verb → the arm-(2) refusal fires, distinct from the absent-sidecar refusal, and nothing is written | spec:§8.4 |
| TC-SIDE-38 | E-SIDECAR / this reference §7.4.1, dump-presence dimension | contract | cli | both sidecar and tracked dump deleted → a write verb → the **sidecar** arm wins; the message is arm (1)'s, not arm (2)'s | spec:§8.4 |
| TC-SIDE-39 | E-SIDECAR / this reference §7.4.1, dump-presence dimension | contract | cli | absent tracked dump → the arm-(2) refusal names both recovery directions and the selecting test, its own recovery being `strk dump` | spec:§8.4 (rev 3.56), #132 |
| TC-SIDE-40 | E-SIDECAR / this reference §7.4.1, dump-presence dimension | contract | cli | sidecar present, tracked dump deleted → `strk dump` → the dump is re-derived from the database and the sidecar updated, leaving `matching` | spec:§8.4 |
| TC-SIDE-41 | E-SIDECAR / this reference §7.4.1, declared list (the refusal's normative content) | contract | cli | tracked dump is the good side (another machine's state arrived by pull) → `load --force`, then re-apply the unsynced local writes through verbs → the triple ends `matching` and the re-applied work is present | spec:§8.4 |
| TC-SIDE-42 | E-SIDECAR / this reference §7.4.1, declared list (the refusal's normative content) | contract | cli | local database is the good side (working-tree dump clobbered) → `dump`, then `verify`, then the bookkeeping commit staging the tracked pair → nothing is discarded, and the divergence is unresolved on the git side until that commit lands | spec:§8.4 |
| TC-SIDE-43 | E-SIDECAR / this reference §7.4.1, declared list (the refusal's normative content) | contract | cli | diverged tracker → the selecting test runs on the shipped surface alone: `git log -1 --stat -- .selftracked/dump.sql`, `git status --short .selftracked/dump.sql`, and `prime` for what the database holds; no new verb or flag is required | spec:§8.4 |
| TC-SIDE-44 | E-SIDECAR / this reference §7.4.1, declared list (the refusal's normative content) | contract | cli | both sides hold work that exists nowhere else → the refusal stops at the two-writer accident and presents neither branch as safe | spec:§8.4 (rev 3.56), #132 |
| TC-SIDE-45 | E-SIDECAR / this reference §7.4.1, declared list (the refusal's normative content) | contract | cli | a true two-writer accident → it surfaces loudly as a textual merge conflict in `dump.sql` or a duplicate-PK `load` failure; no auto-merge driver is shipped or configured for the path | spec:§8.4 |
| TC-SIDE-46 | E-SIDECAR / Creation | contract | cli | empty directory → `init` → both the tracked `dump.sql` and the sidecar exist, the triple is `matching`, and `verify` is green | spec:§7, spec:§8.4, spec:§9 |
| TC-SIDE-47 | E-SIDECAR / Creation | contract | cli | committed tracker → clone it → the clone has no `dump.hash` at all, the file being gitignored, so it starts in `absent` | spec:§8.4, spec:§9 |
| TC-SIDE-48 | E-SIDECAR / Invariants (b) | contract | prop | database `behind` **and** the tracked dump externally changed → a verb → the §8.6 version gate runs first and the §8.4 comparison second, so the compare always runs the current serializer against a current-schema database | spec:§8.4, spec:§8.6 |
| TC-SIDE-49 | E-SIDECAR / Invariants (c) | contract | cli | write verb run without committing → the sidecar matches the working-tree dump, not the committed blob; it is legitimately one commit ahead of HEAD and is not the `as of dump <sha12>` anchor | spec:§8.4, spec:§9 |
| TC-SIDE-50 | E-SIDECAR / Observation (this reference §7.4.2) | contract | prop | write verb on a diverged tracker → the sidecar check fires between the version gate and the acquisition of the EXCLUSIVE connection; no exclusive lock is taken before the refusal | spec:§6.1, spec:§8.4 |
| TC-SIDE-51 | E-SIDECAR / Observation (this reference §7.4.2) | contract | cli | state `mismatched-but-regeneration-equal` → `verify` → R1 is green, taking no sidecar input; only the sidecar reveals this state | spec:§7 |
| TC-SIDE-52 | E-SIDECAR / Observation (this reference §7.4.2) | contract | cli | commit made with the pre-commit bypassed so a stale `dump.sql` blob lands → the generated post-commit hook compares that blob against the sidecar and warns; this is the only in-repo trace of the bypass | spec:§9 |
| TC-SIDE-53 | E-SIDECAR / sidecar matches the tracked dump × crash between a dump write and the sidecar update, then a write verb starts | contract | prop | matching → crash in the tail → next write verb → the sidecar is healed and the verb proceeds, ending `matching`; the pair is the reserved 1-switch sequence | spec:§8.3, spec:§8.4 |
| TC-SIDE-54 | E-SIDECAR / sidecar matches the tracked dump × `git pull`, then a write verb starts | contract | prop | matching → pull rewrites the tracked dump → next write verb → refusal, and the triple is byte-identical to before the attempt | spec:§8.4 |
| TC-SIDE-55 | E-SIDECAR / sidecar does not match, regeneration differs × a migration completes, then `dump` | contract | prop | differing → migration completes DB-side only → `dump` → the dump is re-derived with the current serializer and the sidecar rewritten, ending `matching` | spec:§8.4, spec:§8.6 |

### 5.5 TC-SKIP — E-SKIP (the reference §7.5)

State space: two rows — `absent`, `pending`; presence of
`.selftracked/skip-pending` is the whole payload. Six event columns, of
which two are events no verb produces (a commit with `-n`, a commit made
with the binary absent), declared in the card's own preamble per the
reference §2. E-SKIP is **fileborne**, so the entry edge
`absent × gate skip-mark → pending` arrives as a cell.

**P3 partition — the bypass set** (invariant 4, three members):
`STRK_SKIP=1`, which bypasses only selftracked's own gate and still
writes the marker; `git commit -n`, which skips the whole chain and writes
none; and an absent binary, where the generated pre-commit's first branch
exits 0 before any gate.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-SKIP-01 | E-SKIP / absent × `gate skip-mark` | contract | cli | no marker → `gate skip-mark` → `.selftracked/skip-pending` exists, exit 0, and no database row is written | spec:§6.2 |
| TC-SKIP-02 | E-SKIP / absent × the next write verb | contract | cli | no marker → a write verb → nothing to convert; no `gate-skip` events row is appended | spec:§5.9, spec:§6.2 |
| TC-SKIP-03 | E-SKIP / absent × `load` | contract | cli | no marker → `load` → nothing to convert; no `gate-skip` events row is appended | spec:§6.2 |
| TC-SKIP-04 | E-SKIP / absent × `verify` / `verify --fast` | contract | cli | no marker → `verify` and `verify --fast` → R15 is silent; no advisory finding is reported | spec:§7 |
| TC-SKIP-05 | E-SKIP / absent × a commit with `-n` | contract | cli | no marker → `git commit -n` → still no marker; the whole hook chain is skipped so nothing runs to write one | spec:§9 |
| TC-SKIP-06 | E-SKIP / absent × a commit with the binary absent | contract | cli | no marker, `strk` not on `PATH` → commit → still no marker: the hook runs but its first branch exits 0 before the skip path | spec:§9 |
| TC-SKIP-07 | E-SKIP / pending × `gate skip-mark` | char | cli | marker present → `gate skip-mark` again → pin the exit code and output of a repeat whose effect already holds, and that the marker is silently overwritten rather than left untouched, its recorded moment last-wins | SS-35, audit:first-pass §4 |
| TC-SKIP-08 | E-SKIP / pending × the next write verb | contract | cli | marker present → a write verb → the marker is gone and exactly one `gate-skip` events row exists | spec:§5.9, spec:§6.2 |
| TC-SKIP-09 | E-SKIP / pending × `load` | contract | cli | marker present, `load` able to run → the marker is converted the same way, and the conversion being a write, its tail regenerates the derived pair including `STATE.md`; a `load` of a dump at an older schema leaves it pending for the next write verb after `migrate`, and the dump is not rewritten | spec:§6.2, spec:§8.5, spec:§8.6 |
| TC-SKIP-10 | E-SKIP / pending × `load` | char | cli | marker present **and** a database exists (the post-divergence situation the cell describes) → plain `load` → pin what happens, plain `load` refusing any existing database while the cell names it as a converter | T-9 |
| TC-SKIP-11 | E-SKIP / pending × `verify` / `verify --fast` | contract | cli | marker present → `verify` and `verify --fast` → R15 reports the pending marker in both partitions, and the exit code is unaffected by the advisory finding | spec:§7 |
| TC-SKIP-12 | E-SKIP / pending × a commit with `-n` | contract | cli | marker present → `git commit -n` → the marker is still present; nothing in the skipped chain converts it | spec:§9 |
| TC-SKIP-13 | E-SKIP / pending × a commit with the binary absent | contract | cli | marker present, binary off `PATH` → commit → the marker is still present; the first branch converts and removes nothing | spec:§9 |
| TC-SKIP-14 | E-SKIP / Creation | contract | cli | pre-commit skip path where `gate skip-mark` fails → the hook prints `strk: WARNING could not record skip marker` and still exits 0, so the commit proceeds | spec:§6.2, spec:§9 |
| TC-SKIP-15 | E-SKIP / Invariants (a) | contract | cli | `STRK_SKIP=1 git commit` → selftracked's own gate does not run, and the marker **is** written | spec:§9 |
| TC-SKIP-16 | E-SKIP / Invariants (a) | contract | cli | incumbent pre-commit hook present alongside the generated one, `STRK_SKIP=1` → the incumbent's own skip conventions are untouched and it still runs | spec:§9 |
| TC-SKIP-17 | E-SKIP / Invariants (b) | contract | cli | `git commit -n` landing a stale `dump.sql` → no marker exists afterwards, and the post-commit warn-only comparison is the only in-repo trace of the bypass | spec:§9 |
| TC-SKIP-18 | E-SKIP / Invariants (c) | contract | cli | `strk` not on `PATH` → commit → exactly one stderr line, "binary not installed — gate skipped (install to enable)", exit 0, no gate run and no marker written | spec:§9 |
| TC-SKIP-19 | E-SKIP / Invariants (d) | contract | cli | marker written on one machine, repository committed and cloned → the clone has no marker, the file being gitignored; a skip followed by nothing is visible only where it happened | spec:§6.2, spec:§9 |
| TC-SKIP-20 | E-SKIP / Attributes & constraints | contract | cli | marker converted by a write verb → the `gate-skip` events row carries the fixed instance token (it has no entity) and records its moment in `detail` | spec:§5.9 |
| TC-SKIP-21 | E-SKIP / Observation (this reference §7.5.2) | contract | cli | marker present, run otherwise red-free → `verify --quiet` → one stderr line naming the advisory rules that fired, not their instances | spec:§7 |
| TC-SKIP-22 | E-SKIP / Observation (this reference §7.5.2) | contract | cli | marker present **and** a red finding → `verify --quiet` → the advisory line is not printed; it is conditioned on a red-free run, not unconditional | spec:§7 |
| TC-SKIP-23 | E-SKIP / absent × `gate skip-mark`, then the next write verb | contract | prop | no marker → `gate skip-mark` → a write verb → the marker exists after the first step and is gone after the second, with exactly one `gate-skip` events row; the reserved 1-switch write-then-convert pair | spec:§5.9, spec:§6.2 |


### 5.6 TC-HOOKS — E-HOOKS (the reference §7.6)

Activation is the state and no verb moves it: the reference §7.6.1's table
carries five activation states (hooksPath at `.selftracked/hooks`; incumbent
location with both hooks chained; incumbent with pre-commit chained only;
incumbent with neither chained or hooksPath unset; a reference present only
inside a comment) against four events, two of which no verb produces (a
commit, `.selftracked/` deleted) and two of which touch activation without
moving it (R11 in a full `verify`, an `init` re-run). Entry edges come from
Creation — `init` generates the pair. The declared beneath-table list is
R11's detection contract: its two fixtured failure directions and its one
stated residual.

**P3 partitions used here.** (i) *Chaining spelling* — a reference outside a
comment (chained) / a reference on a line starting `#` (not chained) / a
reference after an inline `#` on a live line (not chained); the two
non-chained classes are the P4 boundary pair around "outside a comment".
(ii) *pre-commit rc triage* — `rc = 0` (green), `rc = 1` (RED), any other
non-zero (verify did not complete, not a verify RED); the binary-absent branch
sits **before** the triage and is its own class. (iii) *post-commit warning
input* — a commit touching `meta.production_globs` paths × a message
carrying `#NN` / carrying an epic slug / carrying neither; plus the
non-production-path class, `production_globs` being the warning's whole
input. (iv) *R11 hook-location resolution* (the #126 contract, landed) —
resolves to a directory holding both hooks executable / does not exist /
exists without a hook file / holds a non-executable hook / matches by path
string but resolves elsewhere against the repository root. Those four rows
are `contract` since the landing, and the `char` row that pinned the
pre-fix lexical comparison (TC-HOOKS-07) was re-pinned with them under the
acceptance wiring's paired-case clause
(`docs/v0-refactoring-testing-spec.md` §5). (v) *R11 chaining-clause mode*
— §7 attaches the executable-bit condition to the **first** clause only,
so an incumbent wrapper that chains the generated pair while carrying no
executable bit is a location git runs nothing from and R11 is silent.
One `char` row pins that silence while the amendment proposal
`chaining-clause-requires-executability` is open; it asserts no
correctness, and a failure there is a question for the proposal, not a
defect verdict.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-HOOKS-01 | `E-HOOKS / Creation` | contract | cli | fresh tracker → `init` → `.selftracked/hooks/` holds a generated `pre-commit` and `post-commit` | spec:§9 |
| TC-HOOKS-02 | `E-HOOKS / hooksPath points at .selftracked/hooks × R11 (verify, full runs only)` | contract | cli | `core.hooksPath` set to `.selftracked/hooks`, both hooks present and executable → `verify` → R11 silent for both hooks | spec:§7 R11 |
| TC-HOOKS-03 | `E-HOOKS / hooksPath points at .selftracked/hooks × a commit` | contract | cli | same activation, binary on `PATH` → `git commit` → the generated gate runs (verify gate + staged refresh) | spec:§9 |
| TC-HOOKS-04 | `E-HOOKS / hooksPath points at .selftracked/hooks × a commit` | contract | cli | same activation, `command -v strk` fails → `git commit` → one stderr line ("binary not installed — gate skipped"), hook exits 0, commit succeeds, no gate runs, no R15 marker written | spec:§9 |
| TC-HOOKS-05 | `E-HOOKS / hooksPath points at .selftracked/hooks × init re-run` | contract | cli | same activation → `init` re-run → prints no takeover command (the §9 disjunction's first disjunct holds: `core.hooksPath` is set) | spec:§9 |
| TC-HOOKS-06 | `E-HOOKS / hooksPath points at .selftracked/hooks × .selftracked/ deleted` | contract | cli | `core.hooksPath` still naming `.selftracked/hooks` after the hook directory is deleted → `verify` → warns **per hook**, naming what is missing, exactly like an unchained one, and the run still exits 0; the tracker itself is left in place, since deleting it would make `verify` refuse before any rule ran | spec:§7 R11 (rev 3.48), #126 |
| TC-HOOKS-07 | `E-HOOKS / hooksPath points at .selftracked/hooks × .selftracked/ deleted` | char | cli | same state, shipped binary → `verify` → the lexical path comparison is gone: the state that was silent warns per hook, so a return of the pre-fix silence is drift this row catches; re-pinned when #126 landed, its register entry (`SS-31` shape (b)) withdrawn on §7 R11's own sentence | audit:second-pass §2.2; audit:first-pass §2.2 (F-2); #126 |
| TC-HOOKS-08 | `E-HOOKS / incumbent location, both hooks chained (references outside a comment) × R11 (verify, full runs only)` | contract | cli | incumbent `.git/hooks` pre-commit and post-commit each reference their `.selftracked/hooks/` counterpart outside a comment → `verify` → silent | spec:§7 R11 |
| TC-HOOKS-09 | `E-HOOKS / incumbent location, both hooks chained (references outside a comment) × a commit` | contract | cli | same → `git commit` → the incumbent runs and its chained lines invoke the generated pair | spec:§9 |
| TC-HOOKS-10 | `E-HOOKS / incumbent location, both hooks chained (references outside a comment) × init re-run` | contract | cli | same → `init` re-run → prints no takeover command (second disjunct: the incumbent hook location is non-empty) | spec:§9 |
| TC-HOOKS-11 | `E-HOOKS / incumbent location, both hooks chained (references outside a comment) × .selftracked/ deleted` | contract | cli | same, then `.selftracked/` deleted → `git commit` → both chained lines are no-ops via their existence guards; the commit succeeds, no 127 | spec:§9, spec:§16 |
| TC-HOOKS-12 | `E-HOOKS / incumbent location, pre-commit chained, post-commit not × R11 (verify, full runs only)` | contract | cli | incumbent pre-commit chained, post-commit not → `verify` → warns, naming the unchained post-commit hook | spec:§7 R11 |
| TC-HOOKS-13 | `E-HOOKS / §7.6.1 mirror-image state (post-commit chained, pre-commit not)` | contract | cli | incumbent post-commit chained, pre-commit not → `verify` → warns, naming the unchained pre-commit hook, by the same for-each clause | spec:§7 R11 |
| TC-HOOKS-14 | `E-HOOKS / incumbent location, pre-commit chained, post-commit not × a commit` | contract | cli | same → `git commit` → the pre-commit gate runs; the post-commit warnings never fire | spec:§9 |
| TC-HOOKS-15 | `E-HOOKS / incumbent location, pre-commit chained, post-commit not × init re-run` | contract | cli | same → `init` re-run → no takeover command (incumbent location non-empty) | spec:§9 |
| TC-HOOKS-16 | `E-HOOKS / incumbent location, pre-commit chained, post-commit not × .selftracked/ deleted` | contract | cli | same, then `.selftracked/` deleted → `git commit` → the guarded chained line is a no-op, commit succeeds | spec:§9 |
| TC-HOOKS-17 | `E-HOOKS / incumbent location, neither chained (or hooksPath unset) × R11 (verify, full runs only)` | contract | cli | incumbent hooks present, neither referencing the generated pair → `verify` → warns, naming each unchained hook | spec:§7 R11 |
| TC-HOOKS-18 | `E-HOOKS / incumbent location, neither chained (or hooksPath unset) × a commit` | contract | cli | same → `git commit` → no selftracked gate runs at all; no staged refresh, no untraced-commit warning | spec:§9 |
| TC-HOOKS-19 | `E-HOOKS / incumbent location, neither chained (or hooksPath unset) × init re-run` | contract | cli | `core.hooksPath` unset, incumbent location **non-empty** → `init` re-run → prints the chaining recipe covering both hooks, no takeover command | spec:§9 |
| TC-HOOKS-20 | `E-HOOKS / incumbent location, neither chained (or hooksPath unset) × init re-run` | contract | cli | `core.hooksPath` unset **and** the incumbent hook location empty — neither disjunct holds → `init` re-run → prints the takeover command | spec:§9 |
| TC-HOOKS-21 | `E-HOOKS / incumbent location, neither chained (or hooksPath unset) × .selftracked/ deleted` | contract | cli | same, then `.selftracked/` deleted → `git commit` → unchanged; nothing selftracked runs and nothing fails | spec:§9 |
| TC-HOOKS-22 | `E-HOOKS / a reference present only inside a comment × R11 (verify, full runs only)` | contract | unit | incumbent hook whose only reference sits on a line starting `#` → R11's matcher → not chained, warns | spec:§7 R11 |
| TC-HOOKS-23 | `E-HOOKS / a reference present only inside a comment × R11 (verify, full runs only)` | contract | unit | incumbent hook whose only reference follows an inline `#` on an otherwise live line → R11's matcher → not chained, warns (boundary partner of TC-HOOKS-08's outside-a-comment reference) | spec:§7 R11 |
| TC-HOOKS-24 | `E-HOOKS / a reference present only inside a comment × a commit` | contract | cli | same → `git commit` → no gate runs | spec:§9 |
| TC-HOOKS-25 | `E-HOOKS / a reference present only inside a comment × init re-run` | contract | cli | same → `init` re-run → no takeover command (incumbent location non-empty) | spec:§9 |
| TC-HOOKS-26 | `E-HOOKS / a reference present only inside a comment × .selftracked/ deleted` | contract | cli | same, then `.selftracked/` deleted → `git commit` → unchanged, no 127 | spec:§9 |
| TC-HOOKS-27 | `E-HOOKS / §7.6.1 detection contract — fixtured direction 1` | contract | unit | incumbent hook chaining the counterpart in an accepted spelling the matcher might miss → R11 → silent; the red fixture proves a blind matcher cannot fail open in the state the rule exists to warn about | spec:§7 R11 |
| TC-HOOKS-28 | `E-HOOKS / §7.6.1 detection contract — fixtured direction 2` | contract | unit | incumbent hook carrying a mere mention of `.selftracked/hooks/` that is no invocation (commented / documentation line) → R11 → warns; the red fixture proves an over-eager matcher cannot false-positive | spec:§7 R11 |
| TC-HOOKS-29 | `E-HOOKS / §7.6.1 (R11 is advisory)` | contract | cli | any warning state above, all other rules green → `verify` → exit 0; the R11 warning never affects the exit code | spec:§7 |
| TC-HOOKS-30 | `E-HOOKS / §7.6.2 Observation` | contract | cli | any warning state above → `verify --fast` → R11 not evaluated, no warning; the same tree under a full `verify` warns | spec:§7 |
| TC-HOOKS-31 | `E-HOOKS / §7.6.1 (R11's unresolvable location, shape (a))` | char | cli | `init` in a working directory with **no `.git` at all** → `verify` → pins the observed answer: R5's precondition error aborts the whole run, `{"code":"error"}`, exit 2 | SS-31 shape (a); audit:first-pass §2.3 (F-3) |
| TC-HOOKS-32 | `E-HOOKS / field 3 (rc triage)` | contract | cli | hooks activated, tree with a RED verify finding → `git commit` → `rc = 1` is RED, the commit is refused | spec:§9 |
| TC-HOOKS-33 | `E-HOOKS / field 3 (rc triage)` | contract | cli | hooks activated, `verify` exits non-zero for a non-RED reason (environment class) → `git commit` → refused as "verify did not complete", labelled not a verify RED and naming `STRK_SKIP=1` as skipping the whole gate, recorded | spec:§9 |
| TC-HOOKS-34 | `E-HOOKS / field 3 (rc triage)` | contract | cli | hooks activated, green verify, then `dump` (or `state`, or `git add`) fails → `git commit` → the commit is aborted, nothing staged half-way | spec:§9 |
| TC-HOOKS-35 | `E-HOOKS / field 2 (post-commit warning)` | contract | cli | commit touching a `meta.production_globs` path, message carrying neither `#NN` nor an epic slug → post-commit → warns about the untraced commit | spec:§9 |
| TC-HOOKS-36 | `E-HOOKS / field 2 (post-commit warning)` | contract | cli | same paths, message carrying `#NN` → post-commit → silent | spec:§9 |
| TC-HOOKS-37 | `E-HOOKS / field 2 (post-commit warning)` | contract | cli | same paths, message carrying an epic slug → post-commit → silent | spec:§9 |
| TC-HOOKS-38 | `E-HOOKS / field 2 (post-commit warning)` | contract | cli | commit touching **no** `production_globs` path, message carrying neither marker → post-commit → silent; the configuration key is the warning's whole input | spec:§9 |
| TC-HOOKS-39 | `E-HOOKS / field 2 (post-commit warning)` | contract | cli | commit that carried a stale dump → post-commit → warns about the stale dump | spec:§9 |
| TC-HOOKS-40 | `E-HOOKS / invariant 4(a)` | contract | cli | `init` on a fresh repository → the activation instructions carry the trust warning (repo-tracked hooks execute on your machine — enable only on repos you trust); topic, not wording | spec:§9, spec:§14 |
| TC-HOOKS-41 | `E-HOOKS / invariant 4(c)` | contract | cli | `init` where the incumbent location is non-empty → the printed pre-commit chaining line propagates the exit status (`… \|\| exit $?`); pasting it into an incumbent and running a RED tree refuses the commit | spec:§9 |
| TC-HOOKS-42 | `E-HOOKS / invariant 4(c)` | contract | cli | same recipe → the post-commit line is placed **at the top** of the incumbent, so an incumbent with an early `exit` still reaches it | spec:§9 |
| TC-HOOKS-43 | `E-HOOKS / invariant 4(d)` | contract | cli | same recipe → both printed lines carry an existence guard around their `.selftracked/hooks/` counterpart | spec:§9 |
| TC-HOOKS-44 | `E-HOOKS / invariant 4(d)` | contract | cli | chained incumbent, generated hook present but **non-executable** → `git commit` → the guard treats it as absent, the line is a no-op, the commit succeeds | spec:§9 |
| TC-HOOKS-45 | `E-HOOKS / invariant 4(e)` | contract | cli | same recipe → both lines invoke the generated script as a **subprocess**, never `source`, so the script's internal `exit` cannot terminate the incumbent hook | spec:§9 |
| TC-HOOKS-46 | `E-HOOKS / §7.6.1 (R11 existence condition, #126 fixture 2)` | contract | cli | `core.hooksPath` resolving to a directory that exists but holds **no** hook file → `verify` → warns per hook, naming what is missing; restoring one hook clears exactly that hook's finding, the rule being evaluated per hook | spec:§7 R11 (rev 3.48), #126 |
| TC-HOOKS-47 | `E-HOOKS / §7.6.1 (R11 mode condition, #126 fixture 3)` | contract | cli | `core.hooksPath` resolving to a directory holding a **non-executable** generated hook → `verify` → warns for that hook and only that hook; git would not run it, so it does not satisfy the rule, and restoring the bit clears the finding | spec:§7 R11 (rev 3.48), #126 |
| TC-HOOKS-48 | `E-HOOKS / §7.6.1 (R11 relativity condition, #126 fixture 4)` | contract | cli | tracker one directory below the repository root, so the two candidate bases differ: a relative `core.hooksPath` whose string is `.selftracked/hooks` — right from the tracker's own directory, wrong where git reads it — → `verify` → warns; the same directory named as the repository root sees it (`proj/.selftracked/hooks`) → silent. The rule never matches by path string, and it resolves where git runs hooks from | spec:§7 R11 (rev 3.48), #126 |
| TC-HOOKS-49 | `E-HOOKS / §7.6.1 (R11's chaining clause and the executable bit)` | contract | unit | `core.hooksPath` at an incumbent directory whose pre-commit and post-commit both chain the generated pair **and carry no executable bit** (0644) → R11 → warns once per hook, each warning naming the missing mode, exactly as an unchained hook is reported. The chaining clause carries the same executable-bit condition as the first (amendment `chaining-clause-requires-executability`), so a location git will run nothing from satisfies neither. The row pinned that state's SILENCE as a `char` case while the amendment was a proposal | spec:§7 R11 (rev 3.69), #157 |
| TC-HOOKS-50 | `E-HOOKS / §7.6.1 (R11 chaining spelling: sh-prefixed)` | contract | unit | incumbent `.git/hooks` holding executable wrappers spelled `sh .selftracked/hooks/<name>` → R11 → silent. §7's variant table names the hand-edited spellings; driven through the rule, not only through the matcher, because a spelling the matcher accepts and the rule then discards leaves the gate silent in exactly the state it exists to warn about | spec:§7 R11, spec:§16 |
| TC-HOOKS-51 | `E-HOOKS / §7.6.1 (R11 chaining spelling: quoted path)` | contract | unit | same layout, wrappers spelled `"$(dirname "$0")/.selftracked/hooks/<name>" "$@"` → R11 → silent | spec:§7 R11, spec:§16 |
| TC-HOOKS-52 | `E-HOOKS / §7.6.1 (R11 chaining spelling: variable-prefixed)` | contract | unit | same layout, wrappers spelled `HOOK=.selftracked/hooks/<name>; exec "$HOOK" "$@"` → R11 → silent | spec:§7 R11, spec:§16 |
| TC-HOOKS-53 | `E-HOOKS / §7.6.1 (R11 must-not-match: whole-line comment)` | contract | unit | same layout, wrappers naming the counterpart only on a `#` line and running something else → R11 → warns per hook, `does not chain .selftracked/hooks/<name>`. §16 names this must-not-match case; silence here is the fail-open direction, a disabled chain reading as a live one | spec:§7 R11, spec:§16 |
| TC-HOOKS-54 | `E-HOOKS / §7.6.1 (R11 must-not-match: trailing inline comment)` | contract | unit | same layout, wrappers whose only reference sits after an inline `#` on a LIVE line → R11 → warns per hook. The case a line-starts-with-`#` filter plus a substring search gets wrong | spec:§7 R11, spec:§16 |
| TC-HOOKS-55 | `E-HOOKS / §7.6.1 (R11 unrelated hook)` | contract | unit | same layout, wrappers running an unrelated tool and naming no counterpart → R11 → warns per hook. §7's variant table names the unrelated hook as a must-warn row | spec:§7 R11, spec:§16 |
| TC-HOOKS-56 | `E-HOOKS / field 3 (rc triage) — what the RED refusal says` | contract | unit | hooks activated, `rc = 1` → the refusal message names the partition the gate ran (`RED in the --fast partition`) **and** the rule classes it skipped (`serialization; filesystem/git`), **and** still carries the bypass hint (`STRK_SKIP=1 bypasses ONCE`): a green gate is a weaker statement than a green `verify`, and an assertion pinning only one of the three would go green against a message that dropped the others. Topic and those phrases; TC-HOOKS-32 keeps the exit contract, so wording and refusal fail separately | spec:§7, spec:§9, `#46` |
| TC-HOOKS-57 | `E-HOOKS / §8.4 divergence check — what the refusal says` | contract | unit | hooks activated, `prime --json` reporting `"dump_divergence":true` → the refusal message states that the tracked dump changed under this database or that the dump or its sidecar is missing, says a missing or damaged dump is restored from git first, names `strk load --force` **with its discard** ("discarding every unsynced local write"), names `strk dump` with "keeps the database and reverts any rows the pull brought", and says the hook **chose neither** recovery: §8.4 reserves the direction for the operator, and a message naming one recovery would make the choice by omission. Topic and those phrases only; `TC-PAIR-30` keeps the exit and non-overwrite contract, so wording and refusal fail separately | spec:§8.4, spec:§9, `#185` |
| TC-HOOKS-58 | `E-HOOKS / §7 R11 — partition-dependent severity` | contract | unit | ON THE SAME STATE (a fresh repository with no chained hooks) R11 is **advisory** under full `verify`, **red** under `--install`, and absent from `--fast`. It is the only rule whose severity depends on who asked: its own detection is documented best-effort with a stated false-negative ceiling and must not fail an ordinary run, while `--install` is the partition whose entire question it answers | spec:§7 R11; #232 |
| TC-HOOKS-59 | `E-HOOKS / §7 R11 — the recorded silence` | contract | unit | a RECORDED `adopt.hooks_mode = none` silences R11 in both partitions that run it — a warning about an absence the operator chose and recorded is noise, not a finding — while any other recorded value leaves it speaking, and the EMPTY seed silences nothing: only a recorded decision can | spec:§7 R11, spec:§6.2; #232 |
| TC-HOOKS-60 | `E-HOOKS / §8.4 divergence check — the safe load` | contract | unit | hooks activated, `prime --json` reporting `"dump_divergence":true` with `"safe_load":"HEAD@{1}"` → the commit is refused, exit 1, the message saying that `strk load --force` loses nothing, that `strk prime` names where the database is committed and what to do if `load` refuses the dump, printing no ref and not saying the hook chose neither | spec:§8.4, `#414` |
| TC-HOOKS-61 | `E-HOOKS / pre-commit verify — an older schema` | contract | unit | `verify --fast` refused `needs-migration` → the hook re-echoes the refusal, names `strk migrate`, the dump commit on its own and the team consequence for a run that rewrites the dump, `strk prime` for one that leaves it, exits 1, and claims no interrupted class | spec:§9, spec:§8.6 |

### 5.7 TC-SCAF — E-SCAFFOLD (the reference §7.7)

The reference §7.7.1's states are **per member**, not per card: `absent`,
`present, identical to its template`, `present, drifted from its template`,
against five events, three of which no verb produces (a hand edit, a
template edit upstream, `make gates`' installed-copy drift step). Entry
edges are cells, this card being fileborne (the reference §2). The
`make gates` column is scoped to one step of that target and, inside it, to
the pair list. Since the reference's Revision 50 the card's members are
the instance's ignore file and the seeded roots alone — classes (ii) and
(iv) below. Class (i) was never a member (it is E-HOOKS's file set): its
rows target the card's drift-step cells, each of which states the step's
conduct for a pair-list member. Class (iii) and the files the adoption
stages write are **not modelled by
the reference**: the rows that pin them keep this section's `E-SCAFFOLD`
label and their ids, and rest on the specification sections their `cites`
column names, not on a cell or field of the card.

**P3 partition over what this section's rows pin** (the drift detector is
what the classes differ in; revision 102, after the scaffold narrowed to
the instance; revision 103, after the card shrank with it): (i) **pair-list templated** — the tracked `.selftracked/hooks/`
pre-commit and post-commit, since the amendment `the-hook-copies-are-gated`
(spec rev 3.118, task **#199**) the two pairs the drift step compares, both
belonging to **E-HOOKS's file set** (the reference §7.6) and sitting on the
step's list without being members of this card; (ii) **templated, off the
list, judged elsewhere** — the instance's ignore file
`.selftracked/.gitignore`, written whole from its template and judged by
R18 rather than by the drift step, the one install the step names as not
compared; (iii) **carried by the plugin, written by no verb** — the agent
contract, the two skills, the rule text and the settings fragment, held by
the scaffold package's content tests over the plugin's files, and the class
READMEs and ADR `_template.md` the layout stage offers; (iv)
**untemplated** — the seeded roots under `.selftracked/`: the three-state
space collapses to present/absent. The never-overwrite rule is the
adoption stages' (spec §9, the re-homed `init-names-what-it-preserved`):
`init` writes into no adopter-owned file. P4 boundary on the drift step:
byte-identical versus a one-byte difference, the comparison having no
tolerance.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-SCAF-01 | `E-SCAFFOLD / absent × init` | contract | cli | fresh repository → `init` → each member `init` owns is generated `→ present`: the database, the tracked dump, the hooks, the instance's ignore file, the seeded roots under `.selftracked/`, and nothing outside the instance | spec:§9 |
| TC-SCAF-02 | `E-SCAFFOLD / absent × init --force` | contract | cli | existing tracker with a hook or the ignore file deleted → `init --force` → the absent member is created, written whole as on any `init` run that proceeds (plain `init` refuses `exists` on an existing tracker) | spec:§9, spec:§16 |
| TC-SCAF-03 | `E-SCAFFOLD / absent × a hand edit` | contract | cli | member absent → attempt the event → `n/a`: a hand edit needs a file to edit, and creating one by hand is not `init`'s path; the resulting file is judged by the identical/drifted rows | spec:§9 |
| TC-SCAF-04 | `E-SCAFFOLD / absent × a template edit upstream` | contract | unit | member absent, its template edited upstream → the installed-copy state is unchanged: `n/a`, there being no installed copy to move | spec:§16 |
| TC-SCAF-05 | `E-SCAFFOLD / absent × make gates — its installed-copy drift step` | char | cli | pair-list document deleted from the installed copy → run the drift step → pin what a byte-for-byte comparison does with a **missing** side; §16 covers only a planted difference | SS-44 |
| TC-SCAF-06 | `spec:§9, §16` / present, identical to its template × an adoption stage | contract | cli | an adopter-owned file a stage would write (the instruction section, a settings member, a class README) already present and identical → the stage → untouched, named in the stage-9 summary as preserved; `init` has no such member, it writes into no adopter-owned file | spec:§9, spec:§16 |
| TC-SCAF-07 | `E-SCAFFOLD / present, identical to its template × init --force` | contract | cli | the hook pair and the ignore file present and identical → `init --force` on an existing tracker → rewritten whole with the same bytes; the never-overwrite rule governs the stages, not `init`'s own namespace | spec:§9 (rev 3.47) |
| TC-SCAF-08 | `E-SCAFFOLD / present, identical to its template × a hand edit` | contract | cli | identical member → one byte edited by hand → `→ drifted`; the next drift step run fails on it if it is on the pair list | spec:§16 |
| TC-SCAF-09 | `E-SCAFFOLD / present, identical to its template × a template edit upstream` | contract | unit | identical member, its template edited upstream → `→ drifted`, the installed copy standing still | spec:§16 |
| TC-SCAF-10 | `E-SCAFFOLD / present, identical to its template × make gates — its installed-copy drift step` | contract | cli | both pair-list members byte-identical to their templates → the drift step → exits 0 | spec:§16 |
| TC-SCAF-11 | `spec:§9, §16` / present, drifted from its template × an adoption stage | contract | cli | an adopter-owned file a stage would write, present and edited away → the stage → offered as a diff, never overwritten unasked; `init` overwrites nothing of the adopter's because it writes nothing of the adopter's | spec:§9, spec:§16 |
| TC-SCAF-12 | `E-SCAFFOLD / present, drifted from its template × init --force` | contract | cli | a hook or the ignore file drifted → `init --force` → rewritten whole from the template; the flag is not a re-sync path for the stages' writes, which it never touches, and §16 ships none | spec:§9 (rev 3.47), spec:§16 |
| TC-SCAF-13 | `E-SCAFFOLD / present, drifted from its template × a hand edit` | contract | cli | drifted member → a further hand edit → stays drifted | spec:§16 |
| TC-SCAF-14 | `E-SCAFFOLD / present, drifted from its template × a template edit upstream` | contract | unit | drifted member → template edited again upstream → stays drifted | spec:§16 |
| TC-SCAF-15 | `E-SCAFFOLD / present, drifted from its template × make gates — its installed-copy drift step` | contract | cli | one pair-list document differs from its template → the drift step → **fails**, naming the pair | spec:§16 |
| TC-SCAF-16 | `E-SCAFFOLD / present, drifted from its template × make gates — its installed-copy drift step` | contract | cli | pair-list document differing by exactly one byte (a trailing newline) → the drift step → fails; boundary partner of TC-SCAF-10, the comparison having no tolerance | spec:§16 |
| TC-SCAF-17 | `E-SCAFFOLD / present, identical to its template × init --force` (hook rider) | contract | cli | `.selftracked/hooks/pre-commit` edited locally → any `init` run that proceeds (with or without `--force`) → the hook pair is rewritten unconditionally and the local edit does not survive; the stated exception to never-overwrite | spec:§9 (rev 3.47); audit:second-pass §2.2 |
| TC-SCAF-18 | `E-SCAFFOLD / invariant 4(a) — init --force on a clone` | contract | cli | fresh clone: tracked `dump.sql` present, no local database → `init --force` → refuses exactly as plain `init` does; the flag does not bypass the clone door, `load` is that door | spec:§9 (rev 3.47) |
| TC-SCAF-19 | `E-SCAFFOLD / invariant 4(a) — plain init on an existing tracker` | contract | cli | existing tracker (local database present) → `init` → refuses `exists` | spec:§9 |
| TC-SCAF-20 | `E-SCAFFOLD / invariant 4(a) — init --force on an existing tracker` | contract | cli | existing tracker → `init --force` → proceeds, opens the database **read-only**, regenerates only the derived pair, the sidecar and the instance's own generated files (the hook pair and the ignore file); no entity row written and none dropped (row counts and `sqlite_sequence` unchanged) | spec:§9 (rev 3.47) |
| TC-SCAF-21 | `E-SCAFFOLD / invariant 4(a) — init --force while externally diverged` | contract | cli | tracker in the §8.4 externally-changed state → `init --force` → regenerates the pair from the local database; the local-DB-is-good recovery performed explicitly by an operator | spec:§9 (rev 3.47); audit:first-pass §2.2 (F-1) |
| TC-SCAF-22 | `E-SCAFFOLD / invariant 4(b)` | contract | cli | fresh `init` on an empty repository → `verify` → green, every seeded root created | spec:§5.2, spec:§9 |
| TC-SCAF-23 | `E-SCAFFOLD / §7.7.1 (member class ii)` | contract | cli | `.selftracked/.gitignore` differing from its template → the drift step → exits 0 and names the file as not compared, with its reason: R18 judges its content | spec:§16 |
| TC-SCAF-24 | `spec:§16` / a layout-stage document edited away from the plugin's copy | contract | cli | a class README or the ADR `_template.md` the layout stage wrote, edited away from the plugin's copy → the drift step → still exits 0; they are the adopter's files, their drift undetected, not tolerated | spec:§16 |
| TC-SCAF-25 | `E-SCAFFOLD / §7.7.1 (member class iv)` | contract | cli | a seeded root → the drift step compares nothing; its only states are present and absent, no `identical`/`drifted` distinction arising | spec:§9, spec:§16 |
| TC-SCAF-26 | `E-SCAFFOLD / §7.7.2 Observation` | contract | cli | a seeded root deleted → `verify` → red on R2, every path root being required to exist | spec:§7 |
| TC-SCAF-27 | `E-SCAFFOLD / §7.7.2 Observation` | contract | cli | a seeded root deleted with an artifact filed under it → `verify` → R3 red as well as R2 | spec:§7 |
| TC-SCAF-28 | `spec:§9, §16` / no --json surface prints a plugin text or layout document | contract | cli | any plugin text or layout document present → every `--json` read surface → none prints its content; no verb reads it | spec:§9, spec:§16 |
| TC-SCAF-29 | `spec:§9, §14` / §14's rule reaches this text | contract | unit | the plugin's agent contract states the one fallback invocation **as a shape**, never as a literal path (no absolute machine path in the file), and the one `.md` document `init` writes carries none either | spec:§9, spec:§14 |
| TC-SCAF-30 | `spec:§9` / the agent contract | contract | unit | the plugin's `references/PROMPT.md` carries the verb catalog and the §11.2 rule | spec:§9 |
| TC-SCAF-31 | `spec:§9` / the agent contract's operating sections | contract | unit | the plugin's contract carries the three operating sections: running the tool, the terminal refusal class and its routes, the language of what you write | spec:§9 |
| TC-SCAF-32 | `spec:§9, §6.4` / the agent contract's operating sections | contract | unit | the contract's terminal-refusal section **quotes** §6.4 rather than paraphrasing it | spec:§9, spec:§6.4 |
| TC-SCAF-33 | `spec:§9` / the agent contract's operating sections | contract | unit | the contract's language section states one language per repository with English as the shipped **default, not a prohibition**, and no verb gates it | spec:§9 |
| TC-SCAF-34 | `spec:§9` / the agent contract's authoring rules | contract | unit | the contract carries the three durable-doc authoring rules: prose never duplicates DB-enumerable state; a DB-derived number is anchored `as of dump <sha12>` against the last **committed** dump; event dates and date-bearing filenames come from the system clock | spec:§9 |
| TC-SCAF-35 | `spec:§9` / the AGENTS.md text | contract | unit | the adoption skill's stage-6 `AGENTS.md` text is a short harness-agnostic pointer naming the verbs, the rule and `prime` | spec:§9 |
| TC-SCAF-36 | `spec:§9` / class-contract READMEs | contract | unit | the class-contract READMEs the layout stage offers (`references/layout/`) name the five recommended **opt-in** classes (`runbook`, `guide`, `rfc`, `src`, `external`), registered via `paths set`, plus the Keep-a-Changelog `CHANGELOG.md` convention | spec:§9 |
| TC-SCAF-37 | `spec:§9, §17` / the workdir README | contract | unit | the `workdir` class README the layout stage offers states the cleanup expectation for ephemeral classes: manual until `gc` ships | spec:§9, spec:§17 |
| TC-SCAF-38 | `spec:§9` / the contract | contract | unit | the contract recommends periodic `git repack`, a rewritten multi-MB dump leaving one full blob per commit | spec:§9 |
| TC-SCAF-39 | `spec:§11.3` / skill file | contract | unit | the plugin's working-loop skill states the loop in order: `prime` → backlog refinement while `totals.triage > 0` → pick from `ready` → `story start` → work → commit → `story done` → `epic close` → bookkeeping commit | spec:§11.3 |
| TC-SCAF-40 | `spec:§11.3` / skill file | contract | unit | the skill's `dump_divergence` step says stop and reconcile, pointing at the contract's two branches and §8.4's test rather than reaching for `load --force` | spec:§11.3 |
| TC-SCAF-41 | `spec:§11.3` / skill file | contract | unit | the skill states the drift rule: a new idea is `create` + park, one command, scoped to work discovered while a story is in progress, with its work-classification rule | spec:§11.3 |
| TC-SCAF-42 | `spec:§11.3` / skill file | contract | unit | the skill states the terminal-epic branch and the PO-absent branch (every story blocked and `in_review` non-empty → stop; open questions become IN-REVIEW tasks; `story block --reason` the in-progress blocker; never answer PO questions) | spec:§11.3 |
| TC-SCAF-43 | `spec:§11.3` / skill file | contract | unit | the skill's pick step honours `sprint_goals` when choosing from `ready` | spec:§11.3 |
| TC-SCAF-44 | `E-SCAFFOLD / field 1 (.gitignore entries)` | contract | cli | repository with an existing root `.gitignore` → `init` → the host file is byte-identical afterwards, and the entries are in the instance's own `.selftracked/.gitignore`; with no root `.gitignore`, `init` creates none | spec:§9 |
| TC-SCAF-45 | `E-SCAFFOLD / field 1 (.gitignore entries)` | contract | cli | `.selftracked/.gitignore` edited by hand → `init --force` → the file is the template again, byte for byte: it is written whole on every `init` that proceeds, as the hooks are, and the root `.gitignore` stays untouched on that path too | spec:§9 |
| TC-SCAF-46 | `E-SCAFFOLD / invariant 4(c) (scoping)` | contract | cli | both pair-list members identical but a build/vet/test/lint step failing → `make gates` → red without a drift finding; the target's exit code is not a drift verdict, and the drift step reports separately | spec:§16 |
| TC-SCAF-47 | `E-SCAFFOLD / present, identical to its template × make gates — its installed-copy drift step` (hook rider) | contract | cli | both tracked hooks byte-identical to their templates → the drift step → exits 0, its summary naming two guarded pairs and its not-compared note naming one, the instance's ignore file | spec:§16, `#199` |
| TC-SCAF-48 | `E-SCAFFOLD / present, drifted from its template × make gates — its installed-copy drift step` (hook rider) | contract | cli | a one-byte divergence planted in either tracked hook → the drift step → **fails**, naming that pair; proven by the existing fixture's per-row red cases with no fixture code added, the fixture reading the table through `--list` | spec:§16, `#199` |
| TC-SCAF-49 | `spec:§9` / present × an adoption stage — the preserved-list line | contract | cli | at least one adopter-owned file a stage would have written already present → the stage-9 summary names every preserved relative path; the preservation is the never-overwrite rule working, reported and never refused, no exit status changed | spec:§9, `#222` |
| TC-SCAF-50 | `spec:§9, §11.1` / present .claude/settings.json × the settings stage — consequence and recipe | contract | cli | `.claude/settings.json` present before the settings stage → the summary states which members were not merged and prints the object to merge, rendered from the plugin's settings fragment the stage would have written | spec:§9, spec:§11.1, `#222` |
| TC-SCAF-51 | `spec:§9` / init --json — the preserved field | contract | cli | `init --json` on any repository → the document carries `preserved`, an empty array, never null: the narrowed `init` writes into no adopter-owned file and has nothing to preserve | spec:§9, `#222` |
| TC-SCAF-52 | `spec:§9` / init — the quiet run | contract | cli | a proceeding `init` prints its lines — the initialised line, the hook activation, the line naming the journal and the single-writer line — and no preserved line, whatever the repository holds | spec:§9, `#222`, `#422`, `#416` |
| TC-SCAF-53 | `spec:§9, §11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — the gate is live | contract | cli | `core.hooksPath` at a `.selftracked/hooks` holding both generated hooks executable → the shipped SessionStart command → exit 0, the `prime` payload alone, **no warning line**: the first R11 clause satisfied is silence | spec:§9, spec:§11.1, `#231` |
| TC-SCAF-54 | `spec:§9, §11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — unset and unchained | contract | cli | `core.hooksPath` unset and the incumbent hook location holding no `pre-commit` → exit 0, one warning line **before** the payload, naming `git config core.hooksPath .selftracked/hooks` **and** the chaining alternative **and** the trust note; the payload bytes that follow it are unchanged (the case asserts bytes only; the delivery mode the whole stdout then takes is `TC-SCAF-61`'s subject) | spec:§9, spec:§11.1, `#231` |
| TC-SCAF-55 | `spec:§9, §11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — a chained incumbent | contract | cli | `core.hooksPath` unset and an executable incumbent `pre-commit` carrying the line `init` prints (`[ ! -x .selftracked/hooks/pre-commit ] \|\| .selftracked/hooks/pre-commit \|\| exit $?`) → exit 0, **no warning line**. The row exists for the false positive: a predicate reading `core.hooksPath` alone would warn every session at an adopter who chained exactly as §9 told them to | spec:§9, spec:§11.1, `#231` |
| TC-SCAF-56 | `spec:§7, §11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — the must-warn incumbents | contract | cli | three legs, each → exit 0 with the warning line: an incumbent `pre-commit` naming the counterpart only after a `#` (R11's own must-not-match case, `TC-HOOKS-53`/`-54`), a chaining wrapper at mode 0644 (R11's mode condition, `TC-HOOKS-49`), and a `core.hooksPath` naming a location that holds no `pre-commit` at all — an absent directory and an empty one, which R11 reports identically (`internal/verify/r11.go:96-99`; R11's existence condition, `TC-HOOKS-46`). The hook's verdict matches R11's on every leg | spec:§7 R11, spec:§11.1, `#231` |
| TC-SCAF-57 | `spec:§11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — no git to ask | contract | cli | two legs → exit 0 in each: the tracker in a directory that is in no git repository, and the same tracker with no `git` on `PATH`. Each prints the warning and then runs the chain normally. R11 treats an undeterminable location as §6.1's environment class and aborts the run (`internal/verify/r11.go:37-42`); the hook may not, a SessionStart hook that fails delivers nothing | spec:§11.1, `#231` |
| TC-SCAF-58 | `spec:§11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — the warning rides every branch | contract | cli | gate inactive, database removed and the tracked dump made unloadable so both `prime` and `load` fail → exit 0, the warning line **first** and the plain-text failure line after it; the same corpus with the gate active prints the failure line alone. The guard is ahead of the chain, so no branch can lose it and none can change the exit status | spec:§11.1, `#231` |
| TC-SCAF-59 | `spec:§11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — the success branch writes plain text | contract | cli | gate active, healthy tracker → the shipped SessionStart command → exit 0 and the digest: an `active epics:` line and the `sprint goals: … · parked: …` counter line, **no** `"epics_active"` and the stream does not start with `{`. The row is the delivery property, not a rendering preference: a stream starting `{` is parsed as the hook-output protocol and its keys dropped | spec:§11.1, `#233` |
| TC-SCAF-60 | `spec:§11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — the failure branch prints and exits 0 | contract | cli | gate active, database removed and the tracked dump made unloadable so both `prime` and `load` fail → exit 0 and stdout ending in the line `strk: state unavailable — run strk load (if load refuses a newer dump, upgrade strk); see .selftracked/dump.sql`, preceded only by the failed `load`'s own refusal after `strk: ` when `load` wrote one. Exit 0 is the assertion, not an incidental: a nonzero SessionStart exit discards stdout and the session sees nothing | spec:§11.1, `#233` |
| TC-SCAF-61 | `spec:§11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — no state starts the stream with a brace | contract | cli | the first byte of stdout across six states — gate active and gate inactive × healthy `prime`, missing DB, and irreconcilable — is never `{`. The one row that pins the delivery contract itself rather than a branch's wording, and the one that goes red if a future branch reintroduces a JSON object | spec:§11.1, `#233` |
| TC-SCAF-62 | `spec:§6.1, §11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — a refusal never reaches stdout | contract | cli | the tracker's database and dump both removed so `prime` refuses with its coded error object → that object appears on **stderr** and stdout carries no `{`; the member prints a call's output only when the call succeeded (its stderr joined, amendment `schema-migration-is-honest-and-self-describing`), except a failed `load`'s refusal, printed after `strk: ` ahead of the unavailable line, so the object never opens the stream. Without this row the brace-free guarantee holds only for the digest and not for the refusal path that shares the same branch; driven by a direct `strk prime` in the fixture, not by `sessionstart`, so the leg pins where the object goes rather than that the member hid it | spec:§6.1, spec:§11.1, `#233` |
| TC-SCAF-63 | `spec:§8.4, §11.1` / the plugin-free SessionStart hook (the settings fragment's) × SessionStart — divergence survives the channel change | contract | cli | a present database whose tracked dump has moved under it → exit 0, the digest's `dump_divergence: stop and reconcile before working` line **and** its `recoveries:` and `selecting test:` lines, and no fall through to `load` or the failure branch (INV-455). The JSON flag was one boolean; the row exists because the digest states it in prose and a channel change must not lose §8.4's two-direction recipe | spec:§8.4, spec:§11.1, `#233` |
| TC-SCAF-64 | `spec:§11.3` / skill file | contract | unit | the plugin's working-loop skill's step 3 sends the reader to the contract's `rel` and `set-status` lines for WHEN a link or a DUPLICATE is recorded, before `after #NNN` or `same as #N` goes into a note — asserted on the whitespace-normalised fragment (amendment `the-contract-says-when-a-link-is-made`) | `spec:§11.3`, `#344` |
| TC-SCAF-65 | `spec:§6.2` / the agent contract — the verb catalog against the registry | contract | unit | the plugin's `references/PROMPT.md` → every registered subverb opens a code span of the catalog, and every flag its FlagSet declares stands in a span that subverb opens; `--json` is not looked for and a flag declared only to be refused (its description opening `retired`) is skipped. The set is compared, not the spelling: the check that found `verify --install`, `stale --quiet`, `init --force` and two `telemetry` subverbs missing | `spec:§6.2`, `#395` |
| TC-SCAF-66 | `spec:§9` / the adoption skill's bookkeeping commit | contract | unit | the skill's keeper-staging `git add` line stages exactly the `.gitkeep` of each root `init` seeds, no other keeper under the instance, and the prose before it names each root | spec:§9, `#459` |
| TC-SCAF-67 | `spec:§9, §8.6` / the adoption fragment's plugin-free SessionStart hook × an older schema | contract | cli | `prime` refused `needs-migration` → the hook prints the refusal after `strk: ` in the state's place without running `load`; on a fresh clone of an older dump, `load`'s line then the refusal; never the state-unavailable line | spec:§9, spec:§8.6 |

### 5.8 TC-PAIR — the derived pair (the reference §7.8)

`dump.sql` and `STATE.md` are not entities but the **pair** has freshness
states — `fresh`, `stale`, `externally changed` — against eight events: a
write verb starting, `dump`, `state`, the pre-commit hook, `load`, a
migration's re-serialize step, a `git` operation that rewrites the working
tree, and `verify`'s R1. Two of the eight are produced by neither a verb nor
an internal action or are not verbs (the git operation, the pre-commit
hook), declared per the reference §2. Cells are addressed
`PAIR / <row> × <event>` per the reference §14. Creation is `init`, which
writes the first `STATE.md` render and the initial `dump.sql`.

**P3/P4 domains used here.** (i) *`load`'s door* — no database (fresh clone,
the only pair plain `load` meets) / a database exists (refused, code and exit
`SS-28`) / `load --force` (the rebuild route). (ii) *R1's conjunct-2 gate* —
DB-only rules (R6–R9, R12) clean / at least one violating, the boundary being
whether the round trip runs at all. (iii) *migration re-serialize* — the
§8.4 sidecar arm, snapshotted before the swap, finding no external change /
finding one. (iv) *staging-file patterns* — the four producer names, each a
distinct case for the generated ignore set (#133). (v) *dump header* — a
write that creates an entity (high-water bumps) / a write that creates none
(header byte-identical).

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-PAIR-01 | `PAIR / Creation` | contract | cli | empty repository → `init` → a tracked `dump.sql` and a first `STATE.md` render exist alongside the seeded roots, hooks and the instance's ignore file | spec:§7, spec:§8.4, spec:§9 |
| TC-PAIR-02 | `PAIR / Creation` | contract | cli | fresh `init` → `verify` → R1 green, the regenerated dump byte-equalling the tracked one, and the sidecar holds the hash of that dump | spec:§7 R1, spec:§8.4, spec:§9 |
| TC-PAIR-03 | `PAIR / fresh (both equal their regeneration) × a write verb starts` | contract | cli | fresh pair → any write verb → stays fresh: the tail regenerates `dump.sql` **and** `STATE.md`, then updates the sidecar. One exception, and only one: `criteria check` on a **terminal** epic records nothing (§6.2's "records NOTHING" sentence, amendment `terminal-epics-refuse-reopening-writes`), so it regenerates nothing either and the pair stays fresh by having been left alone; TC-REG-28 asserts that arm | spec:§8.3, spec:§6.2 |
| TC-PAIR-04 | `PAIR / fresh (both equal their regeneration) × dump` | contract | cli | fresh pair → `dump` → the dump half is rewritten byte-identically | spec:§8.1, spec:§8.3 |
| TC-PAIR-05 | `PAIR / fresh (both equal their regeneration) × dump` | char | cli | fresh pair, `STATE.md` touched to a distinguishable render → `dump` → pin whether the verb also re-renders `STATE.md` | SS-27 |
| TC-PAIR-06 | `PAIR / fresh (both equal their regeneration) × state` | contract | cli | fresh pair → `state` → the `STATE.md` half is rewritten identically; the dump half untouched, regenerating `STATE.md` being the verb's whole stated content | spec:§6.2, spec:§11.1 |
| TC-PAIR-07 | `PAIR / fresh (both equal their regeneration) × pre-commit hook` | contract | cli | fresh pair, hooks activated, green verify → `git commit` → both halves regenerated and staged, with the staged-refresh line echoed (topic, not wording) | spec:§9 |
| TC-PAIR-08 | `PAIR / fresh (both equal their regeneration) × load` | contract | cli | fresh clone: tracked dump present, **no** database → `load` → builds the DB from the tracked dump and writes the sidecar; dump ≡ DB by construction | spec:§8.5 |
| TC-PAIR-09 | `PAIR / fresh (both equal their regeneration) × load` | contract | cli | fresh pair with a database present → plain `load` → refuses; it builds the DB when none exists and refuses any existing one | spec:§11.1 |
| TC-PAIR-10 | `PAIR / fresh (both equal their regeneration) × load` | char | cli | same refusal → pin its exit code and JSON `error.code`, neither stated | SS-28 |
| TC-PAIR-11 | `PAIR / fresh (both equal their regeneration) × load` | contract | cli | fresh clone whose tracked `STATE.md` does not match the loaded DB → `load` → §8.5's step list renders no `STATE.md`, so it stays unmatched; the next **full** `verify` goes red at R1 | spec:§7 R1, spec:§8.5 |
| TC-PAIR-12 | `PAIR / fresh (both equal their regeneration) × load` | contract | cli | fresh clone with a **pending gate-skip marker** → `load` → the marker is converted into a `gate-skip` events row; that write's tail regenerates the pair, `STATE.md` included | spec:§5.9, spec:§8.5 |
| TC-PAIR-13 | `PAIR / fresh (both equal their regeneration) × migration re-serialize` | contract | cli | fresh pair, DB at version K, sidecar arm finding no external change → run the migration → the **dump half** is rewritten; the `STATE.md` half stays where it was | spec:§8.6 |
| TC-PAIR-14 | `PAIR / fresh (both equal their regeneration) × git pull / checkout / hand edit` | contract | cli | fresh pair → a git operation rewriting the tracked `dump.sql` → `→ externally changed` | spec:§8.4 |
| TC-PAIR-15 | `PAIR / fresh (both equal their regeneration) × R1` | contract | cli | fresh pair, every DB-only rule (R6–R9, R12) clean → `verify` → R1 green on all three conjuncts | spec:§7 R1 (rev 3.59) |
| TC-PAIR-16 | `PAIR / fresh (both equal their regeneration) × R1` | contract | cli | fresh pair with a DB-only rule violating → `verify` → conjunct 2 skipped entirely, the parse step included; conjuncts 1 and 3 still run | spec:§7 R1 (rev 3.59) |
| TC-PAIR-17 | `PAIR / stale (a crash between DB commit and the render, or a session's pending writes) × a write verb starts` | contract | cli | stale pair → any write verb → `→ fresh`; the next write regenerates them. One exception, and only one: `criteria check` on a **terminal** epic records nothing (§6.2's "records NOTHING" sentence, amendment `terminal-epics-refuse-reopening-writes`), so it regenerates nothing and the pair stays **stale** — the state moves on the next write that does record something; TC-REG-28 asserts that arm | spec:§8.3, spec:§6.2 |
| TC-PAIR-18 | `PAIR / stale (a crash between DB commit and the render, or a session's pending writes) × dump` | contract | cli | stale pair → `dump` → the dump half `→ fresh`; whether the `STATE.md` half moves is the silence TC-PAIR-05 pins | spec:§8.3 |
| TC-PAIR-19 | `PAIR / stale (a crash between DB commit and the render, or a session's pending writes) × state` | contract | cli | stale pair → `state` → the `STATE.md` half `→ fresh`, the dump half untouched | spec:§6.2, spec:§11.1 |
| TC-PAIR-20 | `PAIR / stale (a crash between DB commit and the render, or a session's pending writes) × pre-commit hook` | contract | cli | stale pair, hooks activated → `git commit` → `→ fresh`, the hook running both verbs | spec:§9 |
| TC-PAIR-21 | `PAIR / stale (a crash between DB commit and the render, or a session's pending writes) × load` | contract | cli | stale pair (a database exists by definition) → plain `load` → refuses; neither half moves | spec:§11.1 |
| TC-PAIR-22 | `PAIR / stale (a crash between DB commit and the render, or a session's pending writes) × load` | contract | cli | stale pair → `load --force` → the DB is rebuilt from the tracked dump, the dump half equal by construction, the `STATE.md` half still unrendered by §8.5's step list | spec:§8.5 |
| TC-PAIR-23 | `PAIR / stale (a crash between DB commit and the render, or a session's pending writes) × migration re-serialize` | contract | cli | stale pair, sidecar arm finding no external change → migration runs → the dump half is rewritten, the `STATE.md` half stays stale, and the pair **stays in the stale row** | spec:§8.4, spec:§8.6 |
| TC-PAIR-24 | `PAIR / stale (a crash between DB commit and the render, or a session's pending writes) × migration re-serialize` | contract | cli | stale pair, sidecar arm finding an external change → migration runs → it stays DB-side, writing neither half; both halves stale | spec:§8.4, spec:§8.6 |
| TC-PAIR-25 | `PAIR / stale (a crash between DB commit and the render, or a session's pending writes) × git pull / checkout / hand edit` | contract | cli | stale pair → a git operation rewriting the tracked dump → `→ externally changed` | spec:§8.4 |
| TC-PAIR-26 | `PAIR / stale (a crash between DB commit and the render, or a session's pending writes) × R1` | contract | cli | stale pair → full `verify` → **red**, reporting a dirty dump | spec:§7 R1 |
| TC-PAIR-27 | `PAIR / externally changed (the divergence case) × a write verb starts` | contract | cli | tracked dump rewritten under the tracker → any write verb → refused **before any write**, the refusal naming both recoveries and the selecting test. The records-nothing exception of TC-PAIR-03/17 (§6.2's "records NOTHING" sentence, amendment `terminal-epics-refuse-reopening-writes`, asserted by TC-REG-28) does **not** reach this row: the divergence check precedes the transaction that decides to record nothing, so `criteria check` on a terminal epic refuses here like every other write verb — assert it in that shape | spec:§8.4, spec:§6.2 |
| TC-PAIR-28 | `PAIR / externally changed (the divergence case) × dump` | contract | cli | divergent state → `dump` → runs: re-derives the dump from the database and rewrites the sidecar, the sanctioned local-DB-is-good recovery | spec:§8.4 |
| TC-PAIR-29 | `PAIR / externally changed (the divergence case) × state` | char | cli | divergent state → `state` → pin whether it runs or refuses, and with what code and exit | SS-49 |
| TC-PAIR-30 | `PAIR / externally changed (the divergence case) × pre-commit hook` | contract | cli | divergent state, hooks activated → `git commit` → the commit is **refused, exit 1**; the refusal names **both** recoveries (`load --force` with its discard, `strk dump` with "keeps the database and reverts any rows the pull brought") and says the hook chose neither; `.selftracked/dump.sql` and `STATE.md` are **untouched (byte-identical) and unstaged** — the empty git index is the half an exit-code assertion misses, since a hook refusing *after* `git add` would satisfy the code alone. `verify --fast` still skips R1, so the refusal is the hook's own and not the gate's; `strk dump` then reconciles and the same commit succeeds | T-21; spec:§7, §8.4, §9; `the-hook-refuses-to-overwrite-a-pulled-dump` |
| TC-PAIR-31 | `PAIR / externally changed (the divergence case) × pre-commit hook` | contract | cli | divergent state, `dump` (or `state`, or `git add`) made to fail → `git commit` → the commit aborts; a divergence itself is not one of those failures | spec:§9 |
| TC-PAIR-32 | `PAIR / externally changed (the divergence case) × load` | char | cli | divergent state → plain `load` → pin the refusal (a database exists by definition of this state), the seam between "`load` is what runs after a divergence" and plain `load` refusing any existing DB | T-9; SS-28 |
| TC-PAIR-33 | `PAIR / externally changed (the divergence case) × load` | contract | cli | divergent state, the tracked dump being the good side → `load --force` → the local DB state is discarded once the dump parses, the sidecar then records the loaded dump | spec:§8.4, spec:§8.5 |
| TC-PAIR-34 | `PAIR / externally changed (the divergence case) × migration re-serialize` | contract | cli | divergent state, DB at an older version → migration → completes **DB-side only**, writing neither half; nothing overwrites a pulled dump before reconciliation | spec:§8.4, spec:§8.6 |
| TC-PAIR-35 | `PAIR / externally changed (the divergence case) × git pull / checkout / hand edit` | contract | cli | divergent state → a further external rewrite → stays externally changed | spec:§8.4 |
| TC-PAIR-36 | `PAIR / externally changed (the divergence case) × R1` | contract | cli | divergent state → full `verify` → **red** | spec:§7 R1 |
| TC-PAIR-37 | `PAIR / dump header` | contract | unit | tracker with tasks and artifacts → `dump` → the header is exactly **one** comment line carrying `schema_version` plus the tasks/artifacts id high-water | spec:§8.1 |
| TC-PAIR-38 | `PAIR / dump header` | contract | unit | write that creates no entity (a status change) → `dump` → the header line is byte-identical; events/worklog seq never appear in it | spec:§8.1, spec:§8.2 |
| TC-PAIR-39 | `PAIR / dump header` | contract | unit | write that creates an entity (`create`) → `dump` → the high-water bumps, adding exactly one more line to the diff | spec:§8.2 |
| TC-PAIR-40 | `PAIR / §2.2 invariant — dates` | contract | cli | any write verb → the dump diff → every serialized date is binary-generated; no verb accepts a `--date` flag | spec:§5, spec:§6.2 |
| TC-PAIR-41 | `PAIR / §2.2 invariant — dates` | contract | cli | `import`'s backfill door → the dump diff → synthesized timestamps appear and are **events-marked**; the one exception to the previous case | spec:§5, spec:§6.2 |
| TC-PAIR-42 | `PAIR / §2.2 invariant — control characters` | contract | fuzz | seed family over serialized text values at the dump-grammar boundary: single quotes (the serializer's only escape, doubled), U+2028, and bytes ≥ 0x80 → round trip through `dump` and `load` → byte-stable, no escape machinery beyond quote doubling | spec:§8.1, spec:§8.5 |
| TC-PAIR-43 | `PAIR / §2.2 invariant — control characters` | contract | cli | a value carrying a C0 control character → the write verb → refused at the write boundary, so no control character ever reaches the dump | spec:§8.1 |
| TC-PAIR-44 | `PAIR / staging note — write-verb tail` | contract | cli | write verb interrupted mid-tail → inspect the tree → no half-written `dump.sql` or `STATE.md`; the render goes to a temp file and lands by atomic rename | spec:§8.3 |
| TC-PAIR-45 | `PAIR / staging note — load` | contract | cli | `load` interrupted mid-build → inspect the tree → the previous database is intact; the new DB is built in a temp file and renamed atomically | spec:§8.5 |
| TC-PAIR-46 | `PAIR / staging note — migration` | contract | cli | migration whose final rename fails → next verb → the sentinel mark is back at `K` and the migration is re-run | spec:§8.6 |
| TC-PAIR-47 | `PAIR / staging note — .gitignore coverage` | contract | cli | `init` → the instance's ignore file covers `.selftracked/db.sqlite.load-*`; `git status` after planting one shows nothing untracked | spec:§9 (rev 3.57, rev 3.164), #133 |
| TC-PAIR-48 | `PAIR / staging note — .gitignore coverage` | contract | cli | `init` → the instance's ignore file covers `.selftracked/dump.sql.tmp-*`; a planted orphan is ignored | spec:§9 (rev 3.57, rev 3.164), #133 |
| TC-PAIR-49 | `PAIR / staging note — .gitignore coverage` | contract | cli | `init` → the instance's ignore file covers `.selftracked/STATE.md.tmp-*`, where the state renderer stages; a planted orphan is ignored, and a same-named file at the repository root is **not** covered | spec:§9 (rev 3.57, rev 3.164), #133 |
| TC-PAIR-50 | `PAIR / staging note — .gitignore coverage` | contract | cli | `init` → the instance's ignore file covers `.selftracked/instance.salt.tmp-*`; a planted orphan is ignored — the fourth producer the prose had not counted | spec:§9 (rev 3.57, rev 3.164), #133 |
| TC-PAIR-51 | `PAIR / staging note — orphan inertness` | contract | cli | one orphan planted under each of the four staging patterns → `verify`, `prime`, a write verb → all unaffected and `verify` green; no producer re-reads a staging path and no verb sweeps one | spec:§9 (rev 3.57) |
| TC-PAIR-52 | `PAIR / staging note — producer count` | contract | cli | run each of the four producers (`load`/migration rebuild, the dump serializer, the state renderer, the salt producer) under an interruption → each stages under its own documented name before renaming | spec:§8.3, spec:§8.5, spec:§8.6, spec:§9 |
| TC-PAIR-53 | `PAIR / §7.8 bounding property — state trails git by one commit` | contract | cli | write verb, no commit → compare `HEAD`'s `.selftracked/dump.sql` with the working tree → they differ; the refreshed dump rides in the **next** commit | spec:§8.3, spec:§11.3 |
| TC-PAIR-54 | `PAIR / §7.8 bounding property — R1 in --fast` | contract | cli | stale pair → `verify --fast` → R1 not evaluated, no dirty-dump finding; the same tree under a full `verify` goes red | spec:§7 |
| TC-PAIR-55 | `PAIR / §7.8 closing silences` | char | cli | fresh pair → `dump --stdout` → pin whether the sidecar is updated | SS-33 |
| TC-PAIR-56 | `PAIR / fresh (both equal their regeneration) × load — §16's tracked-tracker CI step` | contract | cli | a full-history checkout carrying the tracked dump and **no** database → `load` → full `verify` → exit 0, the run's advisories (R11 gate-inactive, R13 no-home) not affecting it; the same sequence on a tracker carrying a planted R2, R3 or R5 violation exits 1 — the fast partition's red-capable residue, which the commit gate waves through (§7) and this step is the only thing that re-checks. A shallow checkout is the boundary partner: R5 resolves cited commits against git, so a depth-1 clone reports them absent wholesale | spec:§7, spec:§16, `#46` |
| TC-PAIR-57 | `PAIR / externally changed, the database committed × prime and a write verb` | contract | cli | a write committed on a second branch, then a forced checkout of the first → `prime --json` reports `dump_divergence` true and `safe_load` `HEAD@{1}`; a write verb is refused exit 1 naming the ref and that `strk load --force` loses nothing; after `load --force`, `prime` reports no divergence | spec:§8.4, `#414` |
| TC-PAIR-58 | `PAIR / externally changed, an uncommitted write × prime and a write verb` | contract | cli | a write left uncommitted on a second branch, then a forced checkout of the first → `prime --json` reports `dump_divergence` true and no `safe_load`; a write verb's refusal names both recoveries and not the safe load | spec:§8.4, `#414` |


## 6. The dispatcher and the shared invariants

The reference §2.1 and §2.2 are the only two places the oracle states a rule
that binds **every** verb, so they are covered as rules rather than
per-verb. P6 governs throughout: each rule is proven against a small set of
deliberately different verbs, and the (rule × verb) sample below is an
each-choice covering set — every rule appears at least once, every
representative verb appears at least once — escalated only to the pairs the
reference's own text names (the subverb arity inheritance, the two repeated-flag
consequences the audit measured, and the corrected two-directional arity
mechanism). The full 6 × 7 Cartesian is never enumerated.

**The seven representative verbs, fixed here.** `prime` — a no-positional,
no-flag read verb. `list [--status S] [--epic SLUG] [--parked] [--labels]` —
a flag-only read verb. `create --title T [--note N] [--epic SLUG]` — a
flag-heavy write verb with no positional. `criteria met SLUG SEQ` — a
two-positional write verb. `epic create SLUG --goal G` / `epic pause --why` —
a subverb pair whose second member elides its leading positional in §6.2's
table and therefore inherits it from the first-listed sibling.
`log <ref> [--limit N]` — a positional-then-flag read verb. `paths set
CLASS[@SCOPE] ROOT [--ephemeral] [--note N]` — a two-positional write verb
whose leading positional carries a class token and whose second carries a
root, the shape the `-`-leading rule's root domain needs. This roster fixes
the verbs of the (rule × verb) sample over the reference §2.1's six shape
rules and is the only roster the denominator below counts; the two reference
§2.2 invariants declare their own write-verb and column samples in §6.2 and
§6.3, which are neither part of this roster nor counted against it.

**The sampled (rule × verb) pairs.** R1 × {`criteria met`, `epic pause`,
`prime`}; R2 × {`prime`, `list`, `create`}; R3 × {`log`, `epic create`,
`paths set`}; R4 × {`list`, `log`, `criteria met`}; R5 × {`create`,
`epic pause`, `criteria met`}; R6 × {`list`, `create`, `epic create`}.
Eighteen pairs of a possible forty-two — the six shape rules R1–R6 crossed
with the seven representatives above; the twenty-four unsampled pairs are
pruned by P6 and named in §12 by rule id.

### 6.1 TC-DISP — the six shape rules (the reference §2.1)

The rules bind before any verb body runs, so every expectation here is an
exit code plus an output shape, never an entity state. Two exit classes are
in play and the section keeps them apart deliberately: a **dispatcher**
refusal is exit 2 with a JSON error object, and every **verb-body** refusal
is exit 1 whatever JSON `code` token it carries — §6.1's scoping of the word
`usage` (rev 3.45), which the last row of the R4 block pins as the contrast
case. P3 partition for R3: the six positional domains the rule enumerates —
ids, slugs, S-ids, statuses, refs, roots — of which refs, slugs and roots are
sampled as representatives, the other three being the same shape.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-DISP-01 | this reference §2.1 / Statically known positional arity | contract | cli | tracker with one epic → `criteria met SLUG` (one positional short of `SLUG SEQ`) → exit 2, JSON error object, no index panic and no partial write | spec:§3.2, §6.2 |
| TC-DISP-02 | this reference §2.1 / Statically known positional arity | contract | cli | `criteria met SLUG SEQ EXTRA` → exit 2, JSON error object; the extra token is refused, never silently consumed | spec:§3.2, §6.2 |
| TC-DISP-03 | this reference §2.1 / Statically known positional arity | char | cli | instrument the two directions separately: too-few refuses **before** the FlagSet parses (no flag-parse side effect observable), too-many refuses **after** parsing via the leftover guard — pin the order | audit:second-pass §4 |
| TC-DISP-04 | this reference §2.1 / Statically known positional arity | contract | cli | `epic pause --why R` with no SLUG → exit 2: the eliding sibling takes the same leading positional as its first-listed sibling `epic create SLUG` | spec:§6.2 |
| TC-DISP-05 | this reference §2.1 / Statically known positional arity | contract | cli | `epic pause SLUG --why R` → parses as arity-valid (the pair's static count is 1) and reaches the verb body | spec:§6.2 |
| TC-DISP-06 | this reference §2.1 / Statically known positional arity | contract | cli | `prime SLUG` — one positional against a statically-zero-positional verb → exit 2, JSON error object | spec:§3.2 |
| TC-DISP-07 | this reference §2.1 / Leftover tokens refused | contract | cli | `prime extra` → non-empty `fs.Args()` after the parse → usage error, exit 2; the token is never dropped | spec:§3.2 |
| TC-DISP-08 | this reference §2.1 / Leftover tokens refused | contract | cli | `list --status OPEN stray` → exit 2; contrast with TC-DISP-21, where a repeat leaves nothing over and is not refused | spec:§3.2 |
| TC-DISP-09 | this reference §2.1 / Leftover tokens refused | contract | cli | `create --title T extra` (flag-heavy, zero-positional write verb) → exit 2, and no task row is inserted | spec:§3.2 |
| TC-DISP-10 | this reference §2.1 / A `-`-leading token is never a positional | contract | cli | ref domain: `log --limit 5 #14` (flags mistakenly first) → the first positional would be `--limit` → usage error, exit 2, not a ref lookup of the string `--limit` | spec:§3.2 |
| TC-DISP-11 | this reference §2.1 / A `-`-leading token is never a positional | contract | cli | slug domain: `epic create --goal G my-slug` → exit 2; the slug domain admits no leading `-` so the flag is never popped as the positional | spec:§3.2 |
| TC-DISP-12 | this reference §2.1 / A `-`-leading token is never a positional | contract | cli | root domain: `paths set --ephemeral research docs/research` → exit 2 (`--ephemeral` in the CLASS position) | spec:§3.2 |
| TC-DISP-13 | this reference §2.1 / A `-`-leading token is never a positional | contract | cli | boundary, other side: the same three invocations with the positionals first and the flags after → parse succeeds, exit 0 or a verb-body outcome, never exit 2 | spec:§3.2 |
| TC-DISP-14 | this reference §2.1 / Parse and usage errors are JSON, exit 2 | contract | cli | `list --nosuch` → exit 2, exactly one JSON error object on the error stream, and **nothing** written by the flag package itself (output discarded, `Usage` suppressed) | spec:§3.2 |
| TC-DISP-15 | this reference §2.1 / Parse and usage errors are JSON, exit 2 | contract | cli | `log #14 --limit abc` — a flag value no invocation could make valid → parse error wrapped into the standard JSON error object, exit 2 | spec:§3.2 |
| TC-DISP-16 | this reference §2.1 / Parse and usage errors are JSON, exit 2 | contract | cli | contrast: a **verb-body** refusal of `criteria met` carrying the JSON code `usage` → exit **1**, not 2 — the token names the caller's mistake, not the exit class | spec:§6.1 |
| TC-DISP-17 | this reference §2.1 / Parse and usage errors are JSON, exit 2 | contract | cli | every exit-2 dispatcher refusal above emits the `{"error":{"code","message"[,"hint"]}}` shape (`hint` omitted when empty, bounded per spec §6.1), with `--json` and without it | spec:§6.1, §3.2 |
| TC-DISP-18 | this reference §2.1 / A help request is not an error | contract | cli | `create -h` → the sub's help page on **stdout**, exit **0**, and no JSON error object anywhere | spec:§3.2, §6.1 |
| TC-DISP-19 | this reference §2.1 / A help request is not an error | contract | cli | `epic pause --help` → the (verb, subverb) pair's help page on stdout, exit 0 | spec:§3.2, §6.1 |
| TC-DISP-20 | this reference §2.1 / A help request is not an error | contract | cli | `criteria met -h` with zero positionals → the sub's help page on stdout, exit 0: a help token is served before the too-few arity check | spec:§6.1, §3.2 |
| TC-DISP-21 | this reference §2.1 / A repeated scalar flag is last-wins, and undetected | contract | cli | `list --status OPEN --status DONE` → the **DONE** rows, exit 0; no usage error is raised | spec:§3.2 |
| TC-DISP-22 | this reference §2.1 / A repeated scalar flag is last-wins, and undetected | contract | cli | `create --title first --title second` → exactly one task inserted, its title `second`, exit 0 | spec:§3.2 |
| TC-DISP-23 | this reference §2.1 / A repeated scalar flag is last-wins, and undetected | contract | cli | `epic create SLUG --goal a --goal b` → the epic's goal is `b`, exit 0 — the rule holds on a subverb as on a bare verb | spec:§3.2 |
| TC-DISP-24 | this reference §2.1 / A repeated scalar flag is last-wins, and undetected | contract | cli | structural claim: the repeat leaves `fs.Args()` empty, so TC-DISP-07's leftover guard cannot see it — assert exit 0 and an empty leftover set on TC-DISP-21's invocation | spec:§3.2 |
| TC-DISP-44 | this reference §2.1 / Parse and usage errors are JSON, exit 2 — the echoed token | contract | unit | each of the four sites the dispatcher quotes a caller's token back from — an unknown verb, an unknown subverb, an unexpected trailing token, and a `-`-leading token that cannot be a first positional — driven with a 200 000-rune argument → the echo carries no more than the landed 40-rune argv bound §11.1 keeps, counted by an oracle that never calls the clip under test. The dispatcher runs before any verb, so no verb-level bound stands in front of it | spec:§6.1, §11.1 |
| TC-DISP-45 | this reference §2.1 / Parse and usage errors are JSON, exit 2 — the echoed token | contract | unit | a token one rune past the bound → the echo ends in the trailing `…` marker, so a clipped token is visibly clipped; a token of exactly 40 runes → echoed byte-identical and unmarked | spec:§6.1, §11.1 |
| TC-DISP-46 | this reference §2.1 / Parse and usage errors are JSON, exit 2 — the echoed token | contract | unit | a token past the bound spelled in three-byte runes → the cut falls on a rune boundary and the JSON error document stays valid UTF-8; a byte-wise slice at the bound would put a lone lead byte into it | spec:§6.1, §11.1 |

### 6.2 TC-DISP — invariant 1, dates are the binary's (the reference §2.2)

The invariant has one positive form (`created_at`/`updated_at`/`at`/
`worklog.date` never appear in a signature) and one negative form (no write
verb carries `--date`). Both are proven as rules over a P6 sample of write
verbs: `create`, `set-status`, `worklog add`, `story done`. The one backfill
door — `import`, where a row's date may derive from cited commits or an
explicit date field on any import, `--legacy` alone additionally admitting
synthesized timestamps — is **named here and tested in §9** with the bulk
producers; §7's `--legacy` rows cover only its dimension crosses.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-DISP-25 | this reference §2.2 / invariant 1 | contract | cli | `create --title T --date 2020-01-01` → unknown flag → exit 2, JSON error object, no row inserted | spec:§5, §6.2 |
| TC-DISP-26 | this reference §2.2 / invariant 1 | contract | cli | the same probe over the sampled write verbs `set-status`, `worklog add`, `story done`: `--date` is an unknown flag on each → exit 2 | spec:§5, §6.2 |
| TC-DISP-27 | this reference §2.2 / invariant 1 | contract | cli | `-h` on each sampled write verb → the sub's help page names no `--date`, `--created-at`, `--at` or `--updated-at` flag | spec:§5, §6.2 |
| TC-DISP-28 | this reference §2.2 / invariant 1 | contract | unit | two writes in one test run → every persisted `created_at`/`updated_at`/`at` is ISO-8601 UTC and monotone against the process clock, never a caller-supplied string | spec:§5 |
| TC-DISP-29 | this reference §2.2 / invariant 1 | contract | cli | E-WORKLOG's stated consequence: a wrong-dated worklog row has no date-editing door — the correction route is a `--corrects` row, whose own date is the binary's | spec:§5, §5.7 |

### 6.3 TC-DISP — invariant 2, C0 and DEL never enter the store (the reference §2.2)

P4 partition over the codepoint domain, exactly as §8.1 names the set
(`r < 0x20 || r == 0x7f`), with a case on both sides of both edges: **0x1F
refused**, **0x20 stored**, **0x7E stored**, **0x7F refused**, **0x80
stored**, **U+2028 stored**. TAB (0x09) and LF (0x0A) are carried as separate
refused-class representatives because they are the two C0 members a
first-pass author most plausibly special-cases. The boundary table runs
against one column (`tasks.title` via `create --title`); the two decisive
edges are then sampled across four further text columns per P6 —
`epics.goal` (`epic create --goal`), `tasks.parked` (`park --why`),
`epic_criteria.text` (`criteria add --text`), `stories.blocked` (`story block
--reason`) — plus one **positional-carried** column, `meta.value` via `config
set`, since every other representative arrives on a flag. The two doors found
not passing the gate at all — the `paths`/`link` leading positionals — are
task **#105** and belong to §10; they are deliberately not used as
representatives here and are not duplicated.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-DISP-30 | this reference §2.2 / invariant 2 | contract | unit | `create --title` with `\x1f` embedded → refused at the write boundary, exit 1, no row inserted | spec:§8.1 |
| TC-DISP-31 | this reference §2.2 / invariant 2 | contract | unit | `create --title` with `\x20` (SPACE) embedded → stored verbatim, exit 0 | spec:§8.1 |
| TC-DISP-32 | this reference §2.2 / invariant 2 | contract | unit | `create --title` with `\x7e` (`~`) embedded → stored verbatim, exit 0 | spec:§8.1 |
| TC-DISP-33 | this reference §2.2 / invariant 2 | contract | unit | `create --title` with `\x7f` (DEL) embedded → refused, exit 1, no row inserted | spec:§8.1 |
| TC-DISP-34 | this reference §2.2 / invariant 2 | contract | unit | `create --title` with U+0080 (C1) embedded → **stored**: the gate is C0+DEL, not `Cc` at large | spec:§8.1 |
| TC-DISP-35 | this reference §2.2 / invariant 2 | contract | unit | `create --title` with U+2028 embedded → **stored** as ordinary text | spec:§8.1 |
| TC-DISP-36 | this reference §2.2 / invariant 2 | contract | unit | refused-class representatives: TAB (0x09) and LF (0x0A) in `--title` → refused, exit 1 — no C0 member is exempted | spec:§8.1 |
| TC-DISP-37 | this reference §2.2 / invariant 2 | contract | cli | column sample, refused side: `\x1f` into `epic create --goal`, `park --why`, `criteria add --text`, `story block --reason` → refused on each, exit 1 | spec:§8.1 |
| TC-DISP-38 | this reference §2.2 / invariant 2 | contract | cli | column sample, stored side: U+0080 into the same four columns → stored on each, exit 0 | spec:§8.1 |
| TC-DISP-39 | this reference §2.2 / invariant 2 | contract | cli | positional-carried column: `config set` writing a configuration key whose **value** carries `\x1f` → refused, exit 1; the same value with U+0080 → stored | spec:§8.1, §6.2 |
| TC-DISP-40 | this reference §2.2 / invariant 2 | contract | cli | grammar-preservation claim: a title holding U+2028 and U+0080 → `dump` → the dump is still one line per row, and a `load` of it round-trips byte-equally | spec:§8.1 |
| TC-DISP-41 | this reference §2.2 / invariant 2 | char | cli | the gate's refusal carries a JSON `error.code` the specification never names — pin the token the binary emits | SS-1 |
| TC-DISP-42 | this reference §2.2 / invariant 2 | contract | unit | the escape contract behind the gate: a title holding a single quote → stored, and the dump escapes it by doubling only, no backslash form | spec:§8.1 |
| TC-DISP-43 | this reference §2.2 / invariant 2 | contract | fuzz | seed family for the §16 campaign: the write-gate domain seeded at `\x00`, `\x1f`, `\x20`, `\x7e`, `\x7f`, U+0080, U+2028, U+2029 and an invalid UTF-8 byte, over `create --title` — property, **three disjuncts**: a value is refused exactly when it holds a codepoint below `\x20`, or equal to `\x7f`, **or is not valid UTF-8**. The invalid-UTF-8 seed sits on the **refused** side, said outright rather than left to be derived from the predicate — that derivation is what put it on the stored side before. **Every value that is stored survives a dump/load round trip**, that clause scoped to stored values because a refused one has nothing to round-trip; and after any refusal in this family `dump.sql` and `STATE.md` **decode as UTF-8**, which is the damage the rule exists to prevent and what no other row asserts | spec:§8.1, §16 |
| TC-DISP-47 | this reference §2.2 / invariant 2 — the shared predicate | contract | unit | the one predicate the write door and §7's R17 both call, over §8.1's set: NUL at the head and NUL past it, TAB, LF, `\x1f` and DEL are found; SPACE, U+0080 and U+2028 are not; and the position a finding reports is counted in RUNES, not bytes. Stating the class once is what keeps the detection half from drifting from the door it re-checks | spec:§8.1 |
| TC-DISP-48 | this reference §2.2 / invariant 2 — the UTF-8 validity refusal | contract | cli | a lone `0xff` into `create --title`, `edit <id> --title`, `epic create --goal`, `park --why`, `criteria add --text`, `story block --reason` and **`epic dissolve --why`** → refused on each, exit 1, `{"code":"invalid-utf8"}`, the message naming the field and the byte offset of the first invalid sequence and quoting no fragment of the value; no row inserted. The last door is the one that reached no gate at all, which is why a sample built from the doors that already validate would have passed green over it | spec:§8.1, §6.1 |
| TC-DISP-49 | this reference §2.2 / invariant 2 — the artifacts | contract | cli | after every refusal of TC-DISP-48, `dump.sql` and `STATE.md` decode as UTF-8 and are byte-unchanged, asserted on the file bytes. This is the assertion that failed before the rule landed: a test checking only the exit code passes against the broken binary for the doors it does not cover | spec:§8.1 |
| TC-DISP-50 | this reference §2.2 / invariant 2 — `epic dissolve --why` | contract | cli | the door that reached **neither** write-time text rule (#194): `--why` carrying a lone `0xff`, and `--why` carrying `\x1f`, each landed raw in the dump through the verb's three write sites — the epic's `status_note`, the epic event's `detail`, and every auto-dissolved story's worklog note. Both are refused now, `invalid-utf8` and `control-chars`, and the store is byte-unchanged after each, which is what covers the cascade a check on the first site alone would leave writing | spec:§8.1, #194 |
| TC-DISP-51 | this reference §2.2 / invariant 2 — the shared predicate | contract | unit | the validity predicate both write doors and §7's R17 call: a lone `0xff`, an invalid byte at the head, a truncated three-byte sequence and a lone continuation byte are found, each with the **byte** offset of the sequence — bytes, not runes, an invalid sequence being no codepoint; plain ASCII, U+0080, U+2028 and a **lawfully encoded U+FFFD** are not found, the last being what separates the rule from a decoder's own replacement character. Both entry points, over bytes and over a string, answer alike | spec:§8.1 |
| TC-DISP-52 | this reference §2.2 / invariant 2 — lawful content | contract | cli | `create --title` carrying U+2605, U+0080 and U+2028 → stored, and the value reaches `dump.sql` verbatim. The regression this guards is a validity check written as an ASCII check, which would refuse the two codepoints the control-character gate deliberately stores | spec:§8.1 |

### 6.4 TC-HELP — the help surface (spec §6.1)

The help surface of amendment `help-is-a-page-and-a-refusal-points-at-it`
(spec §6.1). The rows adopt the help design's test list
(`docs/research/2026-09-03-agent-facing-help-design.md:821-834`) with four
departures: TC-HELP-01 — a bare `strk` exits 2, not 0; TC-HELP-09 — no
`-V`; TC-HELP-11 — the hint is one `strk` command or one
repository-relative filename and echoes no token that resolved to no
registered name; TC-HELP-12 — a summary is compared with the registry, not
with a §6.2 `Summary` cell.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-HELP-01 | spec §6.1 / the help surface | contract | cli | `strk --help`, `strk -h` and `strk help` print byte-identical stdout, exit 0, empty stderr; a bare `strk` prints the same stdout bytes, exits 2 and writes the `usage` error object with hint `strk help` to stderr | spec:§6.1 |
| TC-HELP-02 | spec §6.1 / the help surface | contract | unit | the root page names every registered (verb, subverb) exactly once, one line each — a registry walk in both directions, so a sub added without a line fails | spec:§6.1 |
| TC-HELP-03 | spec §6.1 / the help surface | contract | unit | every sub declares a summary, a group, a write marker, one gloss per positional and at least one example, and registration refuses a sub lacking any of them; the root page names `criteria check` and `state` as the two that read like readers | spec:§6.1 |
| TC-HELP-04 | spec §6.1 / the help surface | contract | unit | the write marker printed for every sub equals its registered declaration, and `criteria check` and `state` are both marked | spec:§6.1 |
| TC-HELP-05 | spec §6.1 / the help surface | contract | cli | `strk help <verb> [<sub>]` and `strk <verb> [<sub>] --help` are byte-identical for every registered pair — a registry walk | spec:§6.1 |
| TC-HELP-06 | spec §6.1 / the help surface | contract | unit | every sub's page prints every flag its FlagSet declares, `--json` included, with its description — a `VisitAll` walk against the rendered text | spec:§6.1 |
| TC-HELP-07 | spec §6.1 / the help surface | contract | cli | determinism: identical bytes with `TERM=dumb`, `COLUMNS=40` and `NO_COLOR=1` set and unset; no ESC byte anywhere; LF line ends only | spec:§6.1 |
| TC-HELP-08 | spec §6.1 / the help surface | contract | unit | `strk help refs` prints the glossary, exit 0, and it defines every placeholder (UPPERCASE and `<…>` tokens) any registered signature uses, and names no placeholder no signature uses — both directions | spec:§6.1 |
| TC-HELP-09 | spec §6.1 / the help surface | contract | cli | `strk --version` and `strk version` print `strk <version>` to stdout, exit 0; with `--json` the one document `{"name","version"}`; there is no `-V` | spec:§6.1 |
| TC-HELP-10 | spec §6.1 / the help surface | contract | cli | `strk help epic`, `strk epic help` and `strk epic --help` print the epic subverb index, exit 0; `strk epic` with no subverb prints the same index to stdout and is a `usage` refusal at exit 2 | spec:§6.1 |
| TC-HELP-11 | spec §6.1 / the help surface | contract | unit | every dispatcher `usage` refusal carries a hint; every hint is at most 120 bytes, one `strk` command or one repository-relative filename, and echoes no token that resolved to no registered name | spec:§6.1 |
| TC-HELP-12 | spec §6.1 / the help surface | contract | unit | the root page's summary for every sub equals the summary the registry declares for it | spec:§6.1 |
| TC-HELP-13 | `#344` — the `rel add` and `set-status` pages / the when-rule | contract | unit | `strk help rel add` names `depends` as ordering and the `after #NN` prose it replaces; `strk help set-status` names `DUPLICATE --dup-of <older>` as the answer to a restated task and the `same as #NN` note it replaces; on both the signature line stays the §6.2 signature, the rule being page prose, and no example writes the prose the rule names (amendment `the-contract-says-when-a-link-is-made`); `strk help rel add` also reads `depends` as "blocked by" for a parent and its sub-tasks, and `strk help park` names a wait on another task as a `depends` edge (amendment `a-parent-depends-on-its-sub-tasks`) | `spec:§6.1`, `#344` |

## 7. Orthogonal dimensions — the pairwise plan

P5 governs this section: the reference §8's sixteen dimension rows crossed
with entity states by 2-wise sampling, escalated to 3-wise only at the three
couplings the reference states. The sampling rule is stated here so that the
pruning is auditable rather than asserted.

**Factor A — the dimension**, sixteen levels, the reference §8's rows in
order: D1 `parked`, D2 `blocked` (the reason text), D3 `archived`, D4
`ephemeral`, D5 runnable vs owner-attested, D6 `corrects`, D7 `V-<n>` in
`worklog.story`, D8 close provenance, D9 `LABEL`, D10 key family, D11
`--legacy`, D12 ephemeral-class link exemption, D13 `commits = 'legacy: …'`,
D14 `tasks.epic` (homing), D15 `role = 'home'`, D16 `STRK_SKIP=1`.

**Factor B — the state of the coupled machine**, collapsed into equivalence
classes by P3: task `non-terminal` {OPEN, NEEDS-TRIAGE, IN-REVIEW} /
`terminal` {DONE, WONT-DO, DUPLICATE} / `LABEL`; epic `BACKLOG` / `live`
{ACTIVE, PAUSED} / `terminal` {CLOSED, DISSOLVED} / `CLOSED (by import)`;
story `pre-start` {PLANNED, READY} / `IN-PROGRESS` / `BLOCKED` / `terminal`
{DONE, DISSOLVED}; artifact `live` / `archived`; dictionary row `ephemeral=0`
/ `ephemeral=1`.

**The sampled pair list.** For each dimension the sampled pairs are exactly
the interactions the reference's own **"Interaction with the status machine"**
and **"What it modifies"** columns state, one pair per stated interaction,
plus the register entry (`SS-n`/`T-n`) each row carries. Where the column
explicitly declines to claim an interaction — D3 `archived` × status, D4
`ephemeral` × status, D15 `role='home'` × status — **no pair is sampled**:
there is no contract to assert and no register entry to pin, and P5 prunes
them by name (§12). The resulting list, dimension by dimension: D1 ×
{OPEN/NEEDS-TRIAGE, other statuses, any transition, `ready`}; D2 ×
{IN-PROGRESS, `pre-start`, BLOCKED}; D3 × {R3, R13, `link archive`, listing};
D4 × {`link` write check, `stale`, sibling scope}; D5 × {`criteria check`,
`criteria met`, close condition (3) both kinds}; D6 × {corrected row's state,
original-row target, R6, R10's idle clock, close condition (2), CLOSED (by
import)}; D7 × {CLOSED, non-CLOSED, DISSOLVED, R4}; D8 × {verb-closed,
CLOSED (by import), R16, `story dissolve`}; D9 × {`list`, `ready`,
`v_backlog`, matrix entry, matrix exit, self-edge}; D10 × {configuration key,
system key, `active_verb`}; D11 × {timestamps, `commits`, terminal insertion};
D12 × {`home` role, `stale`}; D13 × {three forms, close condition (5), R5};
D14 × {close condition (4), `epic dissolve`, terminal epic, `edit --detach`,
R16, `list --epic`}; D15 × {R13, live vs archived home}; D16 × {the generated
pre-commit, the R15 marker, the three-member bypass set}.

**The three 3-wise escalations**, named by P5 and enumerated here: (A)
`parked` × status × terminal epic — TC-DIM-06, TC-DIM-07; (B) `archived` ×
`role='home'` × `link archive` — TC-DIM-28, TC-DIM-29, TC-DIM-30; (C)
`--legacy` × terminal insertion × events marking — TC-DIM-68, TC-DIM-69,
TC-DIM-70.

Cells of the per-entity transition tables are P1's and are covered in the
entity sections; this section asserts only what the reference §8's rows
state. The bulk producer behind D11 is §9's; only its dimension crosses
appear here.

### 7.1 TC-DIM — work-item dimensions (the reference §8)

D1 `parked`, D2 `blocked`, D9 `LABEL`, D14 `tasks.epic`. Two of the three
3-wise escalations touch this subsection; (A) sits here. `parked`'s
`prime`-triage half is task **#97** and is covered once in §10 — the rows
below assert only the `ready` half.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-DIM-01 | this reference §8 / `parked` | contract | unit | `park --why R` on an OPEN task and on a NEEDS-TRIAGE task → accepted, `parked` non-empty, status unchanged | spec:§5.5, §6.2 |
| TC-DIM-02 | this reference §8 / `parked` | contract | unit | `park --why R` on an IN-REVIEW task → the composed message, `#NN is IN-REVIEW and cannot be parked: a task carries a parked reason only while it is OPEN or NEEDS-TRIAGE`, JSON code `constraint`, exit 1 — the verb's status pre-check speaks first; the `parked` CHECK stays the backstop | spec:§5.5 |
| TC-DIM-03 | this reference §8 / `parked` | contract | unit | parked OPEN task → any status transition → `parked` cleared automatically and the clear is events-logged | spec:§5.5 |
| TC-DIM-04 | this reference §8 / `parked` | contract | cli | parked OPEN task → `ready` → the task is absent from the frontier; `unpark` → it returns | spec:§5.5, §6.2 |
| TC-DIM-05 | this reference §8 / `parked` | char | cli | whether `parked` survives an `edit` — including `--epic` and `--detach` — is unstated; pin the recorded answer, that it survives every `edit`, `--epic` and `--detach` included, only a status transition clearing it | SS-8, audit:first-pass §4 |
| TC-DIM-06 | this reference §8 / `parked` × E-TASK status × terminal epic | contract | cli | 3-wise (A): parked OPEN task homed to a CLOSED epic → `set-status … DONE` → `{"error":{"code":"terminal"}}`, exit 1; `parked` is **unchanged**, the auto-clear never running | spec:§6.4, §5.5 |
| TC-DIM-07 | this reference §8 / `parked` × E-TASK status × terminal epic | contract | cli | 3-wise (A): the same task → `edit <id> --detach` → accepted, the named repair; the task leaves the epic and the terminal guard no longer applies | spec:§6.2, §6.4 |
| TC-DIM-08 | this reference §8 / `blocked` (the reason text) | contract | unit | `story block --reason R` → one transaction: status → BLOCKED and `stories.blocked` = R | spec:§11.2, §6.1 |
| TC-DIM-09 | this reference §8 / `blocked` (the reason text) | contract | unit | direct write of IN-PROGRESS with non-empty `blocked` → the CHECK refuses (`X:check`), exit 1 | spec:§2, §5.7 |
| TC-DIM-10 | this reference §8 / `blocked` (the reason text) | char | cli | `story start` on a READY story with non-empty `blocked`, a state reachable only through the §8.5 `load` door: no verb DoR test exists, so the CHECK is the sole gate — pin its abort, `constraint failed: CHECK constraint failed: NOT (status = 'IN-PROGRESS' AND blocked <> '') (275)`, code `constraint`, exit 1 | SS-57, SS-26, audit:second-pass §3 |
| TC-DIM-11 | this reference §8 / `blocked` (the reason text) | char | cli | whether `story unblock` clears `stories.blocked` or only moves the status — pin the column's value after `unblock --resolution` | SS-5 |
| TC-DIM-12 | this reference §8 / `blocked` (the reason text) | char | unit | whether `blocked` can be non-empty while the status is not BLOCKED — pin whether any door produces that state | SS-32 |
| TC-DIM-13 | this reference §8 / `LABEL` | contract | cli | a LABEL row → `list` and `ready` → hidden from both; `v_backlog` excludes it by the view's own `WHERE` | spec:§5.5 |
| TC-DIM-14 | this reference §8 / `LABEL` | contract | unit | `set-status <open-id> LABEL` → LABEL is named in no clause of the matrix → `X:verb`, the composed message `#NN is OPEN and cannot become LABEL: the LABEL marker status is entered only at creation, and no verb moves a row into or out of it`, code `constraint`, exit 1; the matrix stays the backstop (amendment `three-doors-compose-the-refusal-the-driver-used-to-print`, #28) | spec:§5, §5.5, §6.1 |
| TC-DIM-15 | this reference §8 / `LABEL` | contract | unit | `set-status <label-id> OPEN` → `X:matrix`, exit 1: a LABEL row can be neither entered nor left after creation | spec:§5, §5.5 |
| TC-DIM-16 | this reference §8 / `LABEL` | char | unit | the one pair the trigger accepts is the status-agnostic self-edge `LABEL → LABEL` — pin whether the verb no-ops, refuses, or rewrites plus events row | SS-2 |
| TC-DIM-17 | this reference §8 / `LABEL` | char | cli | what `list --labels` admits — and whether `--parked` restricts to parked rows or merely includes them — is unstated; pin the recorded membership, `--labels` widening by dropping the LABEL filter and `--parked` restricting to parked rows only | SS-58, audit:first-pass §4 |
| TC-DIM-18 | this reference §8 / `tasks.epic` (homing) | contract | cli | epic with one task in each of OPEN, IN-REVIEW, NEEDS-TRIAGE → `epic close` → condition (4) refuses, exit 1 | spec:§6.4 |
| TC-DIM-19 | this reference §8 / `tasks.epic` (homing) | contract | cli | the same fixture → `epic dissolve` → the matching precondition refuses, exit 1 | spec:§6.4 |
| TC-DIM-20 | this reference §8 / `tasks.epic` (homing) | contract | cli | CLOSED epic → `create --epic SLUG` → `{"error":{"code":"terminal"}}`, exit 1, no row inserted | spec:§6.4 |
| TC-DIM-21 | this reference §8 / `tasks.epic` (homing) | contract | cli | CLOSED epic, DONE task homed there → `reopen --why W` → `{"error":{"code":"terminal"}}`, exit 1 | spec:§6.4 |
| TC-DIM-22 | this reference §8 / `tasks.epic` (homing) | contract | cli | the same task → `edit <id> --detach` → accepted; the repair stays open through the terminal guard | spec:§6.2, §6.4 |
| TC-DIM-23 | this reference §8 / `tasks.epic` (homing) | contract | cli | verb-closed epic with a homed OPEN task → `verify` → R16 reports it, with `edit --detach` or setting the task terminal named as the two repairs; advisory, exit unchanged | spec:§7 R16 |
| TC-DIM-24 | this reference §8 / `tasks.epic` (homing) | contract | cli | `list --epic SLUG` and `ready --epic SLUG` → only tasks homed to SLUG; an unhomed task (NULL — absence is the meaning) appears in neither | spec:§5, §6.2 |

### 7.2 TC-DIM — artifact and dictionary dimensions (the reference §8)

D3 `archived`, D4 `ephemeral`, D12 the ephemeral-class link exemption, D15
`role = 'home'`. Escalation (B) sits here. Three dimension × status crosses
are pruned by P5, the reference declining to claim them (see §12).

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-DIM-25 | this reference §8 / `archived` | contract | cli | artifact whose file is deleted, then archived → `verify` → R3 stops checking its existence, no finding | spec:§5.8, §7 |
| TC-DIM-26 | this reference §8 / `archived` | contract | cli | OPEN task with no epic whose only `home` artifact is archived → `verify` → R13 reports it as having no live home | spec:§7 |
| TC-DIM-27 | this reference §8 / `archived` | contract | cli | archived artifact → `show` on the task that links it → the artifact is still listed and still linked, marked `(role, archived)` | spec:§6.2 |
| TC-DIM-28 | this reference §8 / `archived` × `role='home'` × `link archive` | contract | cli | 3-wise (B): artifact carrying a **live `home`** link → `link archive <ref>` without `--force` → warns and refuses, exit 1 | spec:§5.8, §6.2 |
| TC-DIM-29 | this reference §8 / `archived` × `role='home'` × `link archive` | contract | cli | 3-wise (B): the same artifact → `link archive <ref> --force` → archived; the `home` link survives, and R13 stops counting it as a home | spec:§6.2, §7 |
| TC-DIM-30 | this reference §8 / `archived` × `role='home'` × `link archive` | char | cli | 3-wise (B): `link archive` on an **already-archived** artifact still carrying a live `home` — recorded as re-refusing `live-home` rather than no-op success; pin it | SS-35, audit:first-pass §2.3 (D-1) |
| TC-DIM-31 | this reference §8 / `archived` | char | cli | `link unarchive` carries no stated guard at all — no `--force`, no warning, no condition on the artifact or its roles; pin what it accepts | SS-47 |
| TC-DIM-32 | this reference §8 / `ephemeral` | contract | cli | dictionary row with `ephemeral=1` → `link` naming a relpath under it that does not exist → accepted, the write-time existence check being suspended | spec:§5.2, §6.2 |
| TC-DIM-33 | this reference §8 / `ephemeral` | contract | cli | the same link, file present and git-changed → `stale` → ignored, ephemeral links being outside the intersection | spec:§6.2 |
| TC-DIM-34 | this reference §8 / `ephemeral` | contract | unit | one class, two scopes: `research@a` ephemeral, `research@b` not → the exemption applies to `@a` only, the property being the `(class, scope)` row's | spec:§5.2 |
| TC-DIM-35 | this reference §8 / ephemeral-class link exemption | char | cli | `home` role filed under an ephemeral row → recordable **and** dangling, against the "a dangling home is unrecordable" claim; pin what R3, R13 and `stale` each report | T-4 |
| TC-DIM-36 | this reference §8 / `role = 'home'` | contract | cli | OPEN task with no epic and no `home` link at all → `verify` → R13 reports it (advisory); adding a live `home` clears the finding | spec:§5.8, §7 |
| TC-DIM-37 | this reference §8 / `role = 'home'` | contract | cli | several `home` links on one work item, an OPEN task with no epic → all legal, none refused; R13 counts live ones only | spec:§5.8, §7 |

### 7.3 TC-DIM — worklog and criteria dimensions (the reference §8)

D5 runnable vs owner-attested, D6 `corrects`, D7 `V-<n>`, D13
`commits = 'legacy: …'`. Two P3/P4 partitions are declared here. **The
runnable prefix**: a criterion is runnable iff its text carries the `'$ '`
prefix — classes {`$ cmd` runnable, `$cmd` not runnable (no space),
` $ cmd` not runnable (leading space), `cmd` not runnable}, boundaries on
both sides of the prefix. **The `commits` three-form domain** §5.7 declares
in the column's own schema comment: `'<sha>'`, `'<sha>..<sha>'`,
`'legacy: <why>'`, with a fourth form as the outside-the-domain boundary.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-DIM-38 | this reference §8 / runnable vs owner-attested | contract | unit | criterion text `$ true` → `criteria check SLUG` executes it and records pass as evidence | spec:§5.4, §6.2 |
| TC-DIM-39 | this reference §8 / runnable vs owner-attested | contract | unit | boundaries on the prefix: `$cmd` (no space) and ` $ cmd` (leading space) → **not** runnable, neither executed by `check` | spec:§5.4 |
| TC-DIM-40 | this reference §8 / runnable vs owner-attested | contract | cli | `criteria met SLUG SEQ` against a **runnable** criterion → refused (`X:verb`), exit 1: `met` is for owner-attested criteria only | spec:§6.2 |
| TC-DIM-41 | this reference §8 / runnable vs owner-attested | char | cli | the refusal **shape** of `criteria met` on a runnable criterion — message and JSON code — is unstated; pin the recorded refusal, code `runnable`, "criterion `<N>` is runnable; `criteria check` is its only judge", exit 1 | SS-12, audit:first-pass §4 |
| TC-DIM-42 | this reference §8 / runnable vs owner-attested | contract | cli | close condition (3), runnable half: epic whose runnable criterion fails a fresh check → `epic close` refuses, exit 1 | spec:§6.4 |
| TC-DIM-43 | this reference §8 / runnable vs owner-attested | contract | cli | close condition (3), attested half: epic whose only criterion is attested with `met=0` → `epic close` refuses; with `met=1` → the condition passes | spec:§6.4 |
| TC-DIM-44 | this reference §8 / `corrects` | contract | unit | `worklog add --corrects N` whose state differs from row N's state → refused: a correction's state must equal the corrected row's | spec:§5.7 |
| TC-DIM-45 | this reference §8 / `corrects` | contract | unit | `worklog add --corrects N` where N is itself a correction row → refused: the target must be an original row | spec:§5.7 |
| TC-DIM-46 | this reference §8 / `corrects` | contract | cli | correction rows are excluded **by name** from R6 → a correction of a DONE row does not double the DONE count R6 checks | spec:§7 |
| TC-DIM-47 | this reference §8 / `corrects` | contract | cli | correction rows are excluded from R10's idle clock → appending one does not reset `idle_days` | spec:§7 |
| TC-DIM-48 | this reference §8 / `corrects` | contract | cli | correction rows are excluded from close condition (2) → an epic whose only new rows are corrections still closes | spec:§6.4 |
| TC-DIM-49 | this reference §8 / `corrects` × close provenance | char | cli | whether the close-provenance scoping reaches `--corrects` rows on an epic that arrived CLOSED through `import` — pin whether such a row is admitted | SS-20 |
| TC-DIM-50 | this reference §8 / `V-<n>` in `worklog.story` | contract | cli | `worklog add --story V-1` on a **CLOSED** epic → accepted; the row is FK-free by design and no `stories` row is required | spec:§5.7, §6.2 |
| TC-DIM-51 | this reference §8 / `V-<n>` in `worklog.story` | contract | cli | the same on an ACTIVE epic → the `not-closed` refusal, exit 1 | spec:§6.2 |
| TC-DIM-52 | this reference §8 / `V-<n>` in `worklog.story` | char | cli | a **DISSOLVED** epic is terminal and not CLOSED: §6.4's post-close list admits `V-n` there while §5.7 and §6.2 require CLOSED — pin which the binary applies | T-14 |
| TC-DIM-53 | this reference §8 / `V-<n>` in `worklog.story` | contract | cli | R4 is the guard behind the FK-free design → `verify` reports a structurally malformed `V-n` row | spec:§7 |
| TC-DIM-54 | this reference §8 / `commits = 'legacy: …'` | contract | unit | the three-form domain, one representative each: `'<sha>'`, `'<sha>..<sha>'`, `'legacy: why'` → all three accepted by the column | spec:§5.7 |
| TC-DIM-55 | this reference §8 / `commits = 'legacy: …'` | contract | unit | boundary outside the domain: a fourth form (neither a sha, a range, nor `legacy: …`) → refused by the column's declared domain, exit 1 | spec:§5.7 |
| TC-DIM-56 | this reference §8 / `commits = 'legacy: …'` | contract | cli | close condition (5) accepts `legacy:` **visibly** → an epic whose worklog carries only `legacy:` rows closes, and the acceptance is reported rather than silent | spec:§6.4 |
| TC-DIM-57 | this reference §8 / `commits = 'legacy: …'` | contract | cli | R5 skips `legacy:` by name and checks only non-`legacy:` commits through `git cat-file` → a `legacy:` row with an unresolvable why is green; a `'<sha>'` row naming a nonexistent object is red | spec:§7 |

### 7.4 TC-DIM — instance and producer dimensions (the reference §8)

D8 close provenance, D10 key family, D11 `--legacy`, D16
`STRK_SKIP=1`. Escalation (C) sits here. D16's P3 partition is the
**three-member bypass set** the reference names: `STRK_SKIP=1` (the
only member that leaves a marker), `git commit -n` (whole chain skipped, no
marker), and a commit made while the **binary is absent** (exit 0 at the
generated pre-commit's first branch, no marker). The marker's
write-then-convert **pair** is P2's 1-switch escalation and belongs to the
sequence suite; only the write half is asserted here.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-DIM-58 | this reference §8 / close provenance | contract | cli | epic closed by `epic close` → the discriminator is an `epic` event carrying the close stamp; `epics.status` reads CLOSED either way | spec:§6.4, §7 |
| TC-DIM-59 | this reference §8 / close provenance | contract | cli | epic that arrived CLOSED via `import` → the `story dissolve` carve-out does **not** apply, that epic never having passed this tracker's close gate | spec:§6.4 |
| TC-DIM-60 | this reference §8 / close provenance | contract | cli | R16's population is verb-closed epics only → an import-CLOSED epic with a homed OPEN task raises no R16 finding | spec:§7 R16 |
| TC-DIM-61 | this reference §8 / close provenance | char | cli | whether the `epic-exists` refusal of a re-declaring corpus reaches an epic in any status other than verb-closed — pin BACKLOG, ACTIVE, import-CLOSED and DISSOLVED | SS-59 |
| TC-DIM-62 | this reference §8 / key family | contract | cli | a **configuration** key (e.g. `prime_cap`) → `config set` writes it, events-logged, instance-scoped | spec:§5.1, §6.2 |
| TC-DIM-63 | this reference §8 / key family | contract | cli | a **system** key → `config set` refuses ("System meta keys (§5.1) are not settable here"), exit 1 | spec:§6.2 |
| TC-DIM-64 | this reference §8 / key family | contract | unit | `active_verb` is transaction-scoped and **serializer-excluded** → a dump taken while no verb runs carries no `active_verb` row | spec:§5.1, §8.1 |
| TC-DIM-65 | this reference §8 / `--legacy` | contract | cli | `import --file F --legacy` admitting a synthesized timestamp → accepted, and the imported rows are **events-marked** | spec:§5, §6.2 |
| TC-DIM-66 | this reference §8 / `--legacy` | contract | cli | plain `import --file F` (no `--legacy`) carrying a synthesized timestamp → not admitted; a row's date derives from cited commits or an explicit date field instead | spec:§5, §6.2 |
| TC-DIM-67 | this reference §8 / `--legacy` | contract | cli | `import --file F --legacy` writing `commits='legacy: why'` → accepted; the same value on a plain import → the relaxation is `--legacy`'s | spec:§6.2, §10 |
| TC-DIM-68 | this reference §8 / `--legacy` × terminal insertion × events marking | contract | cli | 3-wise (C): **plain** `import` inserting a DONE task → succeeds, the matrices gating the UPDATE path only; its events row carries no `--legacy` mark | spec:§5, §10 |
| TC-DIM-69 | this reference §8 / `--legacy` × terminal insertion × events marking | contract | cli | 3-wise (C): `import --legacy` inserting a DONE task with a synthesized timestamp → succeeds and the row is events-marked | spec:§5, §6.2, §10 |
| TC-DIM-70 | this reference §8 / `--legacy` × terminal insertion × events marking | char | cli | 3-wise (C): §6.2 lists terminal insertion among `--legacy`'s relaxations while §5 and §10 make it open on **any** import — pin which reading the binary implements | T-13 |
| TC-DIM-71 | this reference §8 / `STRK_SKIP=1` | contract | cli | commit with `STRK_SKIP=1` → selftracked's own gate in the generated pre-commit is bypassed; an incumbent hook chained behind it still runs by its own conventions | spec:§6.2, §9 |
| TC-DIM-72 | this reference §8 / `STRK_SKIP=1` | contract | cli | the same commit → the **R15 marker is still written**: the bypass does not suppress the record | spec:§7 R15, §9 |
| TC-DIM-73 | this reference §8 / `STRK_SKIP=1` | contract | cli | bypass-set member 2: `git commit -n` → the whole chain is skipped and **no** marker is written | spec:§9 |
| TC-DIM-74 | this reference §8 / `STRK_SKIP=1` | contract | cli | bypass-set member 3: commit made while the **binary is absent** → the generated pre-commit exits 0 at its first branch, no marker written | spec:§9 |

## 8. The observation surfaces

The reference §9's eighteen surface rows and §9.1's reading rules. One case
per surface contract — the field-order pins, the caps, and the orderings the
specification actually states — with the `SS-48`/`SS-58` family pinned as
`char` at each surface whose cell carries it, and `T-6`, `T-8` and `T-16`
pinned once each per P8. Two adjudicated defects are §10's and are not
duplicated here: **#97** (`triage[]`/`totals.triage` counting parked
NEEDS-TRIAGE tasks) and **#108** (an ignored `--json`).

Two P4 partitions are declared for this section. **`prime_cap`**: cases at
the cap (exactly `prime_cap` rows) and at cap+1 (one more), against both a
capped list and a never-capped one. **`state`'s event window**: exactly 10
events and 11 events.

### 8.1 TC-OBS — `prime` and its human digest (the reference §9)

`prime` is the only surface whose **field order** is contractual, and the
oracle pins exactly two adjacencies outright while leaving the rest stated by
reference to a payload struct — `T-8`, pinned once below and never resolved.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-OBS-01 | this reference §9 / `prime` | contract | cli | `prime --json` on a seeded tracker → the payload carries exactly the fourteen named fields and no `migrated` field | spec:§11.1 |
| TC-OBS-02 | this reference §9 / `prime` | contract | cli | field-order pin 1: `instance` is the **first** field of the payload, immediately before `epics_active[]` | spec:§11.1 |
| TC-OBS-03 | this reference §9 / `prime` | contract | cli | field-order pin 2: `notices[]` sits immediately after `sprint_goals[]` and immediately before `totals{}` | spec:§11.1 |
| TC-OBS-04 | this reference §9 / `prime` | contract | cli | `migrated` is **absent** on every invocation: `prime` never migrates, and an older schema refuses it `needs-migration` | spec:§11.1, §8.6 |
| TC-OBS-05 | this reference §9 / `prime` | char | cli | the order of every field other than the two pinned adjacencies is stated by struct reference only — pin the emitted order so drift is detectable | T-8 |
| TC-OBS-06 | this reference §9 / `prime` | contract | cli | cap boundary: exactly `prime_cap` (default 20) backlog rows → all 20 returned; `totals{}` reads 20 | spec:§11.1 |
| TC-OBS-07 | this reference §9 / `prime` | contract | cli | cap boundary + 1: 21 backlog rows → 20 returned, `totals{}` reads **21** — the list is a capped sample, the total is authoritative | spec:§11.1 |
| TC-OBS-08 | this reference §9 / `prime` | contract | cli | `config set prime_cap 5` → the capped lists return 5, the cap following the configuration key rather than the literal 20 | spec:§11.1, §5.1 |
| TC-OBS-09 | this reference §9 / `prime` | contract | cli | never-capped lists: 21 active epics, 21 `sprint_goals[]` entries and 21 notices → **all** returned, no truncation | spec:§11.1 |
| TC-OBS-10 | this reference §9 / `prime` | contract | cli | orderings: backlog-type lists id ASC, `stale[]` path ASC, epic lists slug ASC — fixtures inserted in a different order than they must be emitted | spec:§11.1 |
| TC-OBS-11 | this reference §9 / `prime` human digest | contract | cli | `prime` without `--json` → `instance` is the first token of the first line, before `active epics:` | spec:§11.1 |
| TC-OBS-12 | this reference §9 / `prime` human digest | contract | cli | each notice is rendered as a sentence **before** its counter line; the digest's LAYOUT is otherwise outside the stable contract and nothing else about its arrangement is asserted — its divergence wording is not covered by that disclaimer and is pinned by `TC-OBS-143` | spec:§11.1 |
| TC-OBS-143 | this reference §9 / `prime` human digest — §8.4's two directions | contract | unit | `printPrimeDigest` over a payload with `dump_divergence` true, rendered without a database → the output contains `divergenceRecoveries` and contains `divergenceSelectingTest`, does NOT contain the retired one-direction instruction (`reconcile with load before working`), and lays the block out as the `dump_divergence:` keyword line followed by those two on the two-space continuation indent; a second render with `dump_divergence` false contains neither constant, so the first two assertions cannot pass against an unconditional print. The test REFERENCES the `internal/verb/pipeline.go` constants rather than copying their prose, which is what makes the row a drift guard between the digest and `divergenceCore`'s refusals rather than a second copy of the recipe | spec:§8.4, spec:§11.1; #181 |
| TC-OBS-105 | this reference §9 / `prime` — §11.1's render bound | contract | unit | ACTIVE epic whose `goal` and whose IN-PROGRESS story title are 500 000 runes each, seated by raw SQL — the state §8.5's door seats and no write door ever saw → `prime --json` → each value is clipped to the prose bound plus the trailing `…` marker, and the whole payload lands under a stated ceiling; the human digest renders the same clipped payload and is measured under the same ceiling, so the flood reaches the session through neither channel | spec:§11.1 |
| TC-OBS-106 | this reference §9 / `prime` — §11.1's render bound | contract | unit | the same flood spelled in three-byte runes → every cut falls on a rune boundary, each clipped value keeps exactly the prose bound in RUNES, and the marshalled payload is valid UTF-8 | spec:§11.1 |
| TC-OBS-107 | this reference §9 / `prime` — the invariant in the other direction | contract | unit | an epic created through the verb with a slug of exactly §4's 64 runes → `prime --json` → the slug renders byte-identical to the stored one, the payload carries no clip marker anywhere, and the rendered token still selects its row — the round trip, not the byte equality alone: no value a verb could have written is ever altered by the renderer | spec:§11.1, §4 |
| TC-OBS-152 | this reference §9 / `prime --json` — the divergence report's read transaction, amendment `the-verdict-and-the-state-are-read-from-one-instant` | contract | unit | the cost bound of the amendment, and the row without which a `defer`-only close would pass every other case here: at the point `prime`'s divergence serialization is over the read transaction is ALREADY closed — an attempted use of it fails — and the verb's stream is still empty. Both halves are asserted at that one point, because either alone is satisfied by the wrong implementation: a closed transaction after the bytes were written, or an empty stream with the lock still held. The close is before the `regen == tracked` comparison as well, so the verdict is not merely printed after the lock is back, it is COMPUTED after it | spec:§3.1, spec:§8.1; #214 |
| TC-OBS-153 | this reference §9 / `prime --json` — the matching-sidecar branch takes no transaction | contract | unit | the cost bound in the other direction: with a sidecar that matches the tracked dump's hash, `divergenceReport` returns before touching the database at all — the seam never fires, so no `BEGIN` is taken, and a concurrent `OpenWrite` commit runs to completion during the whole `prime` invocation without waiting and without BUSY. The row exists so a later refactor cannot hoist the transaction out of the mismatch branch and put a SHARED lock on the verb every agent session starts with | spec:§3.1, spec:§11.1; #214 |

### 8.2 TC-OBS — the entity read surfaces (the reference §9)

`show`, `list`/`ready`, `epic list`/`epic show`, `log`, `paths ls`/`config ls`,
`rel tree`/`rel cycles`. This is where `SS-48` lives: several surfaces state
an ordering and the rest state none, which is what makes the remainder a
silence rather than a convention. Each silent surface gets its own `char`
row; `epic show`'s artifact list is **not** among them, its ordering being
stated.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-OBS-13 | this reference §9 / `show <ref>` | contract | cli | task with linked artifacts → `show` lists them (forward direction) | spec:§6.2 |
| TC-OBS-14 | this reference §9 / `show <ref>` | contract | cli | artifact ref → `show` lists the tasks **and** epics that link it (reverse direction) | spec:§6.2 |
| TC-OBS-15 | this reference §9 / `show <ref>` | contract | cli | story ref → `show` lists its episodes | spec:§6.2 |
| TC-OBS-16 | this reference §9 / `show <ref>` | contract | cli | artifacts ordered class → scope → relpath, with the fixture inserted in the reverse of that order | spec:§6.2 |
| TC-OBS-17 | this reference §9 / `show <ref>` | contract | cli | an archived artifact is marked `(role, archived)` in the listing | spec:§6.2 |
| TC-OBS-112 | this reference §9 / `show <ref>` | contract | cli | task in status DUPLICATE → `show` names its canonical: the inline `dup-of:#NN` token in text and the `dup_of` key in `--json`, whose value is the `"#NN"` **string** §4 fixes for output and never the integer the import corpus takes as input | `spec:§4`, `spec:§6.2` (rev 3.86), #30 |
| TC-OBS-113 | this reference §9 / `show <ref>` | contract | cli | a task in any non-DUPLICATE status → no `dup-of` token in text and **no `dup_of` key** in `--json`: the negative control without which the suite cannot tell a correct conditional from an unconditional one | `spec:§6.2` (rev 3.86), #30 |
| TC-OBS-114 | this reference §9 / `show <ref>` | contract | cli | DUPLICATE task → `reopen`, which clears `dup_of` → the following `show` loses both the token and the key: the absence is as contractual as the presence, and this is the only path that produces it | `spec:§6.2` (rev 3.86), #30 |
| TC-OBS-115 | this reference §9 / `show <ref>` | contract | cli | story carrying a `dod` and one link → one `dod: VALUE` line and one `dod` key, then the story's `  artifacts:` section and its `artifacts` key, text and `--json`, and no `consumes`/`produces` line or key: schema v3 dropped both columns (amendment `stories-link-their-artifacts`) and a story's inputs and outputs are its links (amendment `link-and-show-take-a-story-reference`); a story with no link carries no `artifacts` key | `spec:§6.2` (rev 3.86), #42 |
| TC-OBS-116 | this reference §9 / `show <ref>` | contract | cli | story with an empty `dod` → `edit … --consumes C` and `edit … --produces P` each refused `usage` before any write (`do not apply to a story`), and `show` then prints no field line and carries no field key — **absent** rather than present-and-empty (amendment `stories-link-their-artifacts`) | `spec:§6.2` (rev 3.86), #42 |
| TC-OBS-117 | this reference §9 / `show <ref>` | contract | cli | story as a bare `story add` leaves it → no field lines, no field keys, and the episodes still render: the row that proves the change is byte-invisible on the common path, `TC-OBS-15` being its neighbour | `spec:§6.2` (rev 3.86), #42 |
| TC-OBS-118 | this reference §9 / `show <ref>` | contract | cli | `dod` longer than §11.1's 1024-rune prose bound → `show` emits it whole in both modes, asserted on the FULL length and on the absence of the `…` clip marker; the `edit` event beside it still clips both operands at 40 runes | `spec:§6.2` (rev 3.86), `spec:§11.1`, #42 |
| TC-OBS-119 | this reference §9 / `show <ref>` | contract | cli | story with `dod` set AND episodes present → the `dod` line precedes the episode lines: the episode list grows without bound, and a field printed after it walks off the screen at exactly the age when the story is worth reading | `spec:§6.2` (rev 3.86), #42 |
| TC-OBS-165 | this reference §9 / `show <ref>` × a task's story | contract | cli | a task carrying a story → text prints `story:SID` in the inline token slot right after `epic:SLUG`, and `--json` carries the key `story` holding the bare id; an unattributed task prints no `story:` token and carries no `story` key — **absent**, never present-and-empty, on `dup_of`'s model | `spec:§6.2`, `#292` |
| TC-OBS-167 | this reference §9 / `show <ref>` × an episode's gate and review | contract | cli | a story closed with `--gate` and `--review` → its `DONE` episode line ends ` gate: <G> review: <R>`, after the note and gate first, and the `--json` episode object carries `gate` and `review` (amendment `show-prints-the-gate-and-the-block`) | `spec:§6.2` `show` and `epic` rows; #292, #344 |
| TC-OBS-168 | this reference §9 / `show <ref>` × an episode's gate and review | contract | cli | a story closed with `--gate` and no review → the gate suffix alone; no ` review:` token in the text and **no** `review` key in the episode object — absent, never present-and-empty | `spec:§6.2` `show` and `epic` rows; #292, #344 |
| TC-OBS-169 | this reference §9 / `show <ref>` × a story's blocked reason | contract | cli | a story blocked with `--reason` → a `  blocked: <reason>` line with the whole text, among the story fields **above** the episode list, and the `blocked` key; a story never blocked prints no such line and carries no such key; a 1200-rune reason prints whole, past §11.1's prose bound, with no clip marker; and a render-hostile rune (U+202E) in a gate prints escaped as `\u{202E}` in `show` and `epic show` text | `spec:§6.2` `show` and `epic` rows; #292, #344 |
| TC-OBS-170 | this reference §9 / `epic show` × the same rows | contract | cli | `epic show` over the fixture of TC-OBS-167..169 → the `worklog:` lines carry the same gate and review suffixes, the blocked story's `stories:` line ends ` blocked: <reason>`, an unblocked story's line carries none, and `--json` carries the same composed lines — the two verbs agreeing on which values are legible | `spec:§6.2` `show` and `epic` rows; #292, #344 |
| TC-OBS-18 | this reference §9 / `list` / `ready` | contract | cli | `ready` is `v_ready`: OPEN, unparked, every `depends` target terminal → a task with one non-terminal `depends` target is absent; with all targets terminal it appears | spec:§5, §6.2 |
| TC-OBS-19 | this reference §9 / `list` / `ready` | contract | cli | `ready` emits id order, stated for the view and restated in the verb's row | spec:§5, §6.2 |
| TC-OBS-20 | this reference §9 / `list` / `ready` | char | cli | `list`'s own ordering is stated nowhere — `v_backlog`'s `ORDER BY id` is the view's property and no section ties the verb to it; pin what `list` emits | SS-48 |
| TC-OBS-21 | this reference §9 / `list` / `ready` | char | cli | whether the default `list`, `epic list` and `epic show` include **terminal** entities is unstated; pin each surface's recorded default — `list` includes DONE, WONT-DO and DUPLICATE and hides only LABEL, while `epic list` and `epic show`'s stories and criteria are unfiltered. Reaching the hidden class now **requires** `--labels`, and asking for it without the flag is a refusal, not an empty listing: `--status LABEL` alone is `usage` at exit 1 (amendment `a-status-filter-reaches-the-rows-it-names`, spec rev 3.90, task #31), which `TC-REG-33` pins; the recorded default this row asserts — what the bare `list` and `--labels` each emit — is unchanged by it | SS-21, audit:first-pass §4, #31 |
| TC-OBS-22 | this reference §9 / `epic list [--active]` / `epic show SLUG` | contract | cli | `epic show SLUG` artifact ordering **is** stated — class → scope → relpath, archived marked `(role, archived)` — asserted against a reverse-ordered fixture | spec:§6.2 |
| TC-OBS-23 | this reference §9 / `epic list [--active]` / `epic show SLUG` | char | cli | no ordering over epics, and none over `epic show`'s criteria or stories, and no cap over anything — pin what each emits | SS-48 |
| TC-OBS-24 | this reference §9 / `log <ref> [--limit N]` | contract | cli | `log <ref>` returns the events of **that entity only**, the `events_entity` index filter being the stated contract | spec:§5.9, §6.2 |
| TC-OBS-25 | this reference §9 / `log <ref> [--limit N]` | contract | cli | an entity whose verdict was superseded → both the superseded and the current verdict appear: the trail is the ratification record | spec:§5.9 |
| TC-OBS-26 | this reference §9 / `log <ref> [--limit N]` | contract | cli | `--limit 1` against an entity with three events → exactly one row | spec:§6.2 |
| TC-OBS-27 | this reference §9 / `log <ref> [--limit N]` | char | cli | the value `--limit` takes when the flag is **omitted** is unstated — pin the row count against an entity with many events as the whole trail, bare `log` being recorded unbounded | SS-41, audit:first-pass §4 |
| TC-OBS-28 | this reference §9 / `log <ref> [--limit N]` | char | cli | beyond the entity filter no ordering is stated for `log`'s output — pin the emitted order | SS-48 |
| TC-OBS-29 | this reference §9 / `paths ls` / `config ls` | contract | cli | `paths ls` lists the dictionary rows, each with its `(class, scope)`, root and `ephemeral` flag | spec:§6.2 |
| TC-OBS-30 | this reference §9 / `paths ls` / `config ls` | char | cli | whether `config ls` lists the **system** keys as well as the configuration keys is unstated — §6.2 constrains `config set` and says nothing about `ls`; pin the key set, recorded as the closed three-key configuration list and never the system keys | SS-58, audit:first-pass §4 |
| TC-OBS-31 | this reference §9 / `paths ls` / `config ls` | char | cli | neither an ordering nor a cap is stated for either listing — pin both surfaces' emitted order against a multi-row fixture | SS-48 |
| TC-OBS-32 | this reference §9 / `rel tree <id>` / `rel cycles` | contract | cli | `relates` is queried **undirected**: an edge stored A→B is returned by `rel tree` rooted at B as well as at A | spec:§6.2 |
| TC-OBS-33 | this reference §9 / `rel tree <id>` / `rel cycles` | contract | cli | a cycle among `relates` edges → `rel cycles` reports it; an acyclic graph → empty report | spec:§6.2 |
| TC-OBS-34 | this reference §9 / `rel tree <id>` / `rel cycles` | char | cli | no ordering and no cap is stated for either report — pin both against a fixture large enough to show an order | SS-48 |

### 8.3 TC-OBS — the checking surfaces (the reference §9)

`stale`, `criteria check`, `verify` and the `make gates` drift step. `verify`
carries the most contract of any surface here — R1's three conjuncts with the
second one **gated**, and `--fast`'s two-sided partition — and it carries two
of the three tensions this section pins, `T-6` and `T-16`. Since spec rev
3.81 it also carries **R17**, the detection half of the write-time text
rules; its rows sit at the end of the table because its fixtures are built
the only way its state is reachable — a crafted dump `load`ed into a scratch
tracker and then verified — rather than by driving a verb.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-OBS-35 | this reference §9 / `stale [--since REF] [--quiet]` | contract | cli | git-changed files ∩ resolved non-ephemeral artifact links of non-terminal work → only files satisfying **both** halves are reported | spec:§6.2 |
| TC-OBS-36 | this reference §9 / `stale [--since REF] [--quiet]` | contract | cli | output ordered path ASC, deterministic across two runs on the same fixture | spec:§6.2 |
| TC-OBS-37 | this reference §9 / `stale [--since REF] [--quiet]` | char | cli | which statuses "non-terminal work" selects is unstated across three vocabularies, LABEL included — pin the recorded selection: tasks NOT IN (DONE, WONT-DO, DUPLICATE) OR epics NOT IN (CLOSED, DISSOLVED) OR stories NOT IN (DONE, DISSOLVED), LABEL not excluded, the whole predicate conjoined with `a.archived = 0` and shared verbatim by `prime`'s `stale[]`; the story arm, asserted for IN-PROGRESS, PLANNED, DONE and DISSOLVED by `TC-ART-56`, is the one amendment `a-story-link-is-read-where-its-siblings-are` states in the `stale` row, re-recorded here from "stories playing no role", which held while no story could carry a link | SS-50, audit:second-pass §3 |
| TC-OBS-38 | this reference §9 / `stale [--since REF] [--quiet]` | char | cli | the `--since` default when `stale` is invoked bare is unstated (the hook passes `--since HEAD` explicitly, which states the hook's choice) — pin the verb's, recorded as the same literal `HEAD`, the diff being `git diff --name-only HEAD` | SS-42, audit:first-pass §4 |
| TC-OBS-39 | this reference §9 / `stale [--since REF] [--quiet]` | char | cli | `stale --quiet` semantics are stated only for `verify` — pin what `--quiet` suppresses and what it still prints | SS-29 |
| TC-OBS-40 | this reference §9 / `criteria check SLUG` | contract | cli | epic with two runnable criteria, the first failing → the run **stops at the first failure** and the second is not executed | spec:§6.2 |
| TC-OBS-41 | this reference §9 / `criteria check SLUG` | contract | cli | any failure → **exit 1**, and pass/fail plus timestamp is recorded as evidence on a non-terminal epic | spec:§6.2 |
| TC-OBS-42 | this reference §9 / `criteria check SLUG` | contract | cli | terminal epic → the run happens, **records nothing**, prints that it did not, and still exits 1 on a failure: the carve-out is scoped to persistence | spec:§6.2, §6.4 |
| TC-OBS-43 | this reference §9 / `criteria check SLUG` | char | cli | an epic with **no runnable criterion at all** is unstated — pin the recorded outcome: exit 0, silent, and a `criteria` events row still written, `check: 0 line(s), failed=false` | SS-13, audit:first-pass §4 |
| TC-OBS-44 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | cli | Stage 0 is `integrity_check` + `foreign_key_check`; a database failing either is reported before any Stage-1 rule runs | spec:§7 |
| TC-OBS-45 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | cli | Stage 1 runs R1–R13, R15, R16 and R17 on a full `verify`; each rule id is reachable in the output | spec:§7 |
| TC-OBS-46 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | cli | R1's conjuncts 1 and 3 **always run**: a tracked dump differing from its regeneration is red, and a `STATE.md` differing from its render is red, on any database | spec:§7 R1 |
| TC-OBS-47 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | cli | R1's conjunct 2 gate, closed side: with a DB-only rule (R6–R9, R12) reporting a violation → the Serialize/Deserialize round trip is **skipped entirely, parse step included** | spec:§7 R1 |
| TC-OBS-48 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | cli | R1's conjunct 2 gate, open side: with every DB-only rule green → the round trip runs and a tracked dump that violates the load grammar is reported | spec:§7 R1 |
| TC-OBS-49 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | cli | the accepted consequence: a load-grammar-violating dump stays unreported for exactly as long as a DB-only violation stands, and is reported on the next clean run — detection delayed, never lost | spec:§7 R1 |
| TC-OBS-50 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | cli | `--fast` = `quick_check` + `foreign_key_check` + every pure-SQL Stage-1 rule + R15 + **R17**, which fetches by SQL and judges in Go and joins the fast set on the enumeration's own grounds, and skips **only** R1, R2, R3, R5, R11, R13 and R18 | spec:§7 |
| TC-OBS-51 | this reference §9 / `verify [--quiet] [--fast] [--install]` | char | cli | whether R16 runs under `--fast` is stated both ways by omission in one passage — pin it via `--quiet`'s stderr line, which names the advisory rules that ran | T-16 |
| TC-OBS-52 | this reference §9 / `verify [--quiet] [--fast] [--install]` | char | cli | `--fast` skips R13 while §7's own `--quiet` example line names R13 among the advisories it prints — pin what `verify --fast --quiet` actually names | T-6 |
| TC-OBS-53 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | cli | `--quiet` prints **exactly one** stderr line when the run is red-free but advisory findings exist; with no advisories and no reds it prints none | spec:§7 |
| TC-OBS-54 | this reference §9 / `make gates` — the installed-copy drift step | contract | cli | byte-for-byte with no tolerance over the five-pair data list; a planted one-byte divergence is red | spec:§16 |
| TC-OBS-55 | this reference §9 / `make gates` — the installed-copy drift step | contract | cli | the step names what it does **not** compare (`.claude/settings.json`) and a divergence there is not reported | spec:§16 |
| TC-OBS-56 | this reference §9 / `make gates` — the installed-copy drift step | contract | cli | the drift step is **one step inside** `make gates` — the target also loads build/vet/test, the red fixtures, lint, govulncheck and the e2e suite — so the target's exit code is not a drift verdict | spec:§16 |
| TC-OBS-57 | this reference §9 / `make gates` — the installed-copy drift step | char | cli | what the comparison does when one side is **missing** rather than different is unstated — pin the recorded outcome for an absent installed copy: it fails the drift gate exactly like a byte mismatch, "DRIFT … is missing", `failed=1`, exit 1 | SS-44, audit:first-pass §4 |
| TC-OBS-120 | this reference §9 / `make gates` — the doc-links step | contract | cli | the file list is the **tracked set**, `git ls-files '*.md'`, not a directory walk: a broken relative link in a tracked file is red; a listed file the work tree no longer holds (an unstaged deletion) is skipped rather than read; and a root that is not a git work tree makes the gate **refuse** rather than report success | spec:§16 |
| TC-OBS-121 | this reference §9 / `make gates` — the doc-links step | contract | cli | the check states its own ceiling: external URLs and `mailto:` are out of scope (gates run without network), an anchor is stripped before the target is resolved, and a reference-style link (`[text][ref]`) is **not matched** — the limit the script's own header carries, so adding one silently escapes the check | spec:§16 |
| TC-OBS-122 | this reference §9 / `make gates` — the doc-links step | contract | cli | the red fixture: on a scratch git work tree it builds itself, identity exits 0, one deliberately broken relative link exits non-zero **naming the file**, and an **untracked** file carrying a broken link leaves the gate green — the assertion that pins the tracked-set list rather than restating it; no tracked file is read, written or diffed | spec:§16 |
| TC-OBS-127 | this reference §9 / `make gates` — the design-counts step | contract | cli | the stated side is compared with the computed side, and the red fixture proves it: an unmodified copy exits 0, while a planted stale total, a planted stale per-prefix row, a planted stale "as of" revision and a planted **duplicate** anchor each exit non-zero **naming the disagreeing or duplicated field** — four plants, since a check reading only the prose sentence passes the first and a check ignoring multiplicity passes the fourth. Absence fails closed: a missing heading, sentence, table header or numeric field is a violation naming the field, never a skip. The narrative paragraphs are **not** compared, by the step's own stated ceiling | spec:§16 |
| TC-OBS-148 | this reference §9 / `make gates` — the installed-copy drift step | contract | cli | the pair list carries **five** rows, the tracked `.selftracked/hooks/pre-commit` and `.selftracked/hooks/post-commit` among them, each byte-for-byte against its `internal/scaffold/templates/hooks/` counterpart with no tolerance; the installed side is the location `core.hooksPath` activates and not `.git/hooks/`, and the comparison is over content, the executable bit being R11's | spec:§16, `#199` |
| TC-OBS-149 | this reference §9 / `make gates` — the spec-fence step | contract | cli | §9's verbatim `pre-commit` block is extracted by the stated rule — the lead-in "Generated `pre-commit`:" occurring exactly once, the first non-blank line after it opening a fence, the body strictly between that fence and the next closing one — and `cmp`ed against the template with no normalization; identity exits 0 and a one-character difference in the body is red naming the document | spec:§16, `#199` |
| TC-OBS-150 | this reference §9 / `make gates` — the spec-fence step | contract | cli | the step **fails closed**: an absent marker, a marker occurring more than once, a marker not followed by a fence, a fence never closed, an absent template and an absent document are each a separate named failure at exit 1 — never a skip and never a silent match on the first occurrence | spec:§16, `#199` |
| TC-OBS-151 | this reference §9 / `make gates` — the spec-fence step | contract | cli | the step **names what it does not compare**: §9's `post-commit` is narrative prose with no verbatim block, so it has no specification copy to guard, and the note says so on every run; the step is **one step inside** `make gates`, so the target's exit code is not a fence verdict | spec:§16, `#199` |
| TC-OBS-94 | this reference §9 / `verify` — R17, the control-character clause | contract | unit | crafted dump seating `\x01` inside an epic `goal` and DEL inside a story `title`, LOADED by plain `load` with no `--force` → full `verify` → red, R17 naming the row, the column, the byte as `0x01`/`0x7f` and the offset in runes. The fixture's hostile bytes are constructed from escaped Go literals, so no tracked file stores a raw control character | spec:§7 R17, §8.1 |
| TC-OBS-95 | this reference §9 / `verify` — R17, the NUL clause | contract | unit | the same door seating a NUL-PREFIXED goal → `SELECT LENGTH(goal)` reads **0** while the stored bytes are the whole value → R17 red naming `0x00` at rune 0. This is the case a pure-SQL predicate cannot see, and therefore the one that proves the verdict is computed in Go | spec:§7 R17 |
| TC-OBS-96 | this reference §9 / `verify` — R17, the grammar clause | contract | unit | a loaded slug `Not_Kebab` → R17 red naming §4's kebab grammar; the value arrived through a door that validates statement shape and no value domain | spec:§7 R17, §4 |
| TC-OBS-97 | this reference §9 / `verify` — R17, the bound clause | contract | unit | one loaded fixture per bounded token — a 65-rune slug, a 65-rune artifact class, a 65-rune scope, a 513-rune relpath and a 513-rune path root → one R17 finding each, naming the measured rune count and the §4 bound it passed | spec:§7 R17, §4 |
| TC-OBS-98 | this reference §9 / `verify` — R17, the story-id clause | contract | unit | loaded story ids `S1x` — the shape `ddl.sql`'s `CHECK (id GLOB 'S[0-9]*')` admits, its `*` constraining nothing after the first digit — and `S9223372036854775808`, one past §4's ceiling → R17 red on each: the shape is re-checked in Go rather than left to the CHECK | spec:§7 R17, §4 |
| TC-OBS-99 | this reference §9 / `verify` — R17's repair clause | contract | unit | every finding of every fixture above → each carries the statement that no verb wrote the value, per R16's convention that a finding says what can and cannot clear it | spec:§7 R17, §7 R16 |
| TC-OBS-100 | this reference §9 / `verify` — R17's own output is safe | contract | unit | a fixture whose slug is 4000 filler runes ending in `\x01` → the findings are asserted on BYTES, not on a human reading of the report: no raw control byte anywhere, and no quoted run past §11.1's identifier bound, the oracle counting runes independently of the clip under test | spec:§7 R17, §11.1 |
| TC-OBS-101 | this reference §9 / `verify` — R17's quoting rule | contract | unit | the shared quoting helper → a control byte renders as `0x%02x` and a value carrying none is returned untouched; the clip is measured on the STORED value BEFORE the escape expands it, so a finding quotes a recognisable prefix rather than a wall of hex | spec:§7 R17, §11.1 |
| TC-OBS-102 | this reference §9 / `verify` — R17 green | contract | unit | a tracker whose every row a verb could have written, and this repository's own tracked dump built into a scratch database → no R17 finding in either partition; the tracked dump is the population §4's bounds were sized against, and it is read rather than touched | spec:§7 R17 |
| TC-OBS-103 | this reference §9 / `verify [--quiet] [--fast] [--install]` — R17's partition membership | contract | unit | asserted directly, never inferred: one red fixture reports R17 under full `verify` **and** under `--fast`, R17 is red and never advisory in either, and `rules.DBOnly` — the set `load` runs alone — returns no R17 finding at all, §8.5's door staying bounded to grammar and execution posture | spec:§7 R17, §8.5 |
| TC-OBS-104 | this reference §9 / `verify` — the joint reproduction | contract | unit | end to end: a hostile dump is ACCEPTED by §8.5's door (plain `load`, no `--force`) and the very next `verify` is red naming R17 — the write-time text rules' detection half, standing against the one door that bypasses write time | spec:§7 R17, §8.5 |
| TC-OBS-129 | this reference §9 / `verify [--fast]` — R17's date-shape clause | contract | unit | a crafted dump seating a non-canonical `epics.created_at`, loaded into a scratch tracker through §8.5's own door, in five legs — a value in no timestamp form at all, a **fractional second**, a numeric **offset**, a **lowercase** spelling, and a **day-only** value → each is R17-**red** naming the column, quoting the value at the identifier bound and carrying the repair clause. The fractional-second leg is the one that discriminates the implementation: Go's seconds element accepts a fractional part the layout does not carry, so a `time.Parse` alone passes it and only the parse-**and**-reformat round trip rejects it | spec:§7 R17, §5, §8.5; #203 |
| TC-OBS-130 | this reference §9 / `verify [--fast]` — the clause's placement and its subject | contract | unit | two assertions the clause must not move, both direct rather than inferred: the malformed-`created_at` fixture is red under full `verify` **and** under `--fast` while `rules.DBOnly` returns no R17 finding, so a crafted dump still `load`s at exit 0 and the next `verify` is what reports it; and a correctly shaped **far-future** stamp stays **green** in both partitions, because R17 asks whether a verb could have written the value and `now()` will write one in that year — the range is the import door's business (`TC-IMP-88`), never the rule's | spec:§7 R17, §8.5, §10; #203 |
| TC-OBS-134 | this reference §9 / `verify [--fast]` — R17's day-shape clause on `epics.close_sweep` | contract | unit | a crafted dump seating a `close_sweep` on a CLOSED epic, loaded into a scratch tracker through §8.5's own door, in six legs. **Green**: the **day-only** value `2026-01-05` — the form `epic close` writes and the importer now canonicalizes to — and, on a non-CLOSED epic, the **empty** value, asserted directly rather than inferred from §5.3's cross-field CHECK, a predicate redding it redding every BACKLOG epic in existence. **Red** naming the column, quoting the value at the identifier bound and carrying the repair clause: the **timestamp form** `2026-01-05T00:00:00Z`, a **day carrying a zone** `2026-01-05+02:00`, **non-date text** `swept`, and an **impossible day** `2026-02-30`. The timestamp leg is the one that discriminates the implementation — it is the exact shape a predicate shared with `created_at` (`TC-OBS-129`) would have accepted, and the shape the pre-amendment importer would have written | spec:§7 R17, §5, §5.3, §8.5; #210 |
| TC-OBS-135 | this reference §9 / `verify [--fast]` — the day clause's placement | contract | unit | the assertion the clause must not move, direct rather than inferred, mirroring `TC-OBS-130`'s partition leg: the malformed-`close_sweep` fixture is red under full `verify` **and** under `--fast` while `rules.DBOnly` returns no R17 finding for the column, so a crafted dump still `load`s at exit 0 and the next `verify` — either partition — is what reports it, §8.5's door staying bounded to grammar and execution posture. The fixture seeds the epic's close events row: R12 **is** in `rules.DBOnly`, so a CLOSED epic with no trail would make the door refuse the dump and the row would be testing the loader | spec:§7 R17, §8.5; #210 |
| TC-OBS-136 | this reference §9 / `verify [--fast]` — R17's timestamp clause on `tasks.created_at` and `tasks.updated_at` | contract | unit | the `tasks` half of the amendment `the-timestamp-form-is-judged-in-every-column-that-holds-it`, mirroring `TC-OBS-129`'s legs against a column the clause did not reach before: a crafted dump seating a non-canonical value, loaded into a scratch tracker through §8.5's own door, in the same five legs — a value in no timestamp form at all, a **fractional second**, a numeric **offset**, a **lowercase** spelling, and a **day-only** value → each is R17-**red** naming `task #N` and the column, quoting the value at the identifier bound and carrying the repair clause. **Both** columns are asserted, each off its OWN anchor: the seed gives them distinct stamps, because a textual replacement shared between the two would seat the defect in both rows at once and neither assertion would discriminate a missing binding. The fractional-second leg discriminates the implementation for `TC-OBS-129`'s reason | spec:§7 R17, §5, §8.5; #209 |
| TC-OBS-137 | this reference §9 / `verify [--fast]` — R17's timestamp clause on `worklog.date` | contract | unit | the `worklog` half, the same five legs off the column's own anchor, each R17-**red** naming `worklog "SLUG"/SEQ` and the column. The seeded row must be lawful in R4's eyes — a real story of its epic at a contiguous seq — so R17 is the only rule with anything to say and the row is not testing the ledger's structure instead. This is the one of the four columns with a live writer that could produce a non-canonical value before the amendment: the git leg, whose bound is `TC-IMP-99` | spec:§7 R17, §5, §8.5; #209 |
| TC-OBS-138 | this reference §9 / `verify [--fast]` — R17's timestamp clause on `events.at` | contract | unit | the `events` half, the same five legs off the column's own anchor, each R17-**red** naming `events seq N` and the column. The seeded row's `entity` must resolve (R8) for the same reason `TC-OBS-137`'s row must satisfy R4. The column has no corpus-supplied path at all — every writer goes through the one per-transaction stamp — so the row's population is a crafted dump or raw SQL, and the append-only triggers make a value once stored permanent: the repair clause's first branch does not exist here and only the dump route reaches it | spec:§7 R17, §5, §5.9, §8.5; #209 |
| TC-OBS-139 | this reference §9 / `verify [--fast]` — the widened clause's placement and its subject, per column | contract | unit | `TC-OBS-130`'s two assertions repeated for EACH of the four columns rather than once for the set, because a binding omitted from one of the four scans is exactly the defect a single shared assertion cannot see: each malformed fixture is red under full `verify` **and** under `--fast` while `rules.DBOnly` returns no R17 finding for that column, so a crafted dump still `load`s at exit 0; and a correctly shaped **far-future** stamp in each column stays **green** in both partitions, R17 judging the writer's grammar and never the clock. A third leg asserts the seed itself: the four lawful rows leave R17 silent AND leave R4, R8 and R12 silent, without which the red legs above could be red for another rule's reason | spec:§7 R17, §8.5, §10; #209 |
| TC-OBS-131 | this reference §9 / `textrules.EscapeInvisible` — §11.1's rendered-invisible set | contract | unit | one case per member class: an invalid UTF-8 byte (rendering `\x{80}`), C0 including TAB, LF and NUL, DEL, the `Cf` class (`U+202E`, `U+200B`, `U+200D`, `U+FEFF`), the C1 controls, both variation-selector blocks, the Hangul fillers, `U+2800`, and the two line separators `U+2028` and `U+2029` rendering `\u{2028}` and `\u{2029}`. And the half without which the row proves nothing, the NEGATIVE CONTROLS: ASCII prose, an ideograph, a combining acute `U+0301`, the grapheme joiner `U+034F`, a private-use code point, a no-break space, `>`, a double quote, a literal backslash and a stored literal `\u{202E}` all return BYTE-IDENTICAL. Idempotence is asserted on every case; a second row pins that the escape form survives `EscapeMarkdown` in either order, which is why the form is brace-delimited and carries neither escaped glyph. Escaped literals, never pasted | `#183`, `#198`, `spec:§11.1`, `spec:§6.1` |
| TC-OBS-132 | this reference §9 / `state` — the three `STATE.md` spans and the composition order | contract | unit | a `goal` carrying both `<` and `U+202E` renders `\<` and `\u{202E}` on ONE line; the `events.detail` span the same for `U+001B` and `U+2028`; the `events.entity` span the same for `U+202E`. No rendered line breaks, and no member of the set survives. The ORDER is pinned rather than assumed — clip, then `EscapeMarkdown`, then `EscapeInvisible` — and the NEGATIVE CONTROL is a projection carrying no member of the set, which renders byte-identically with `>` and a literal backslash intact; `TestRenderEmptyIsByteIdentical` stays green UNTOUCHED | `#183`, `#198`, `spec:§11.1` |
| TC-OBS-133 | this reference §9 / `prime` — the human digest against the JSON payload | contract | cli | the active-epics goal line of the human digest renders `\u{202E}` escaped, while `prime --json`'s `epics_active[].goal` carries the stored bytes unaltered. The asymmetry IS the contract, and the row exists because a reader who has to infer it infers it wrong: after this landing the TEXT arm is the safer one | `#183`, `spec:§11.1` |
| TC-OBS-111 | this reference §9 / `verify` — R17, the UTF-8 validity clause | contract | unit | a crafted dump seating an invalid sequence inside an epic `goal`, LOADED by plain `load` (no `--force`) — after this amendment the only remaining way to reach the state, no door producing it — → `verify` red naming R17, the finding naming the column and the **byte** offset, quoting nothing of the value, carrying the repair clause, and itself valid UTF-8 | spec:§7 R17, §8.1 |

| TC-OBS-142 | this reference §9 / `verify` — R1 check 2's nested pass, amendment `a-durable-artifact-is-read-from-one-instant` | contract | unit | the battery reads one instant inside a single transaction, and R1's check-2 pass is the ONE read that stays outside it: `reloadRedump` rebuilds the tracked dump into a **private temp** database and re-serializes it on that database's own `OpenRead` pool, which has no concurrent writer and is not the live tracker. Driven with the live read transaction open: the nested pass completes, reports no round-trip defect on a clean tracker, and the live transaction is still usable afterwards. The row exists so a later refactor cannot fold the private rebuild into the live pass — which would make the battery wait on a lock it holds itself | spec:§3.1, §7 R1, §8.5; #180 |
| TC-OBS-144 | this reference §9 / `verify [--quiet] [--fast] [--install]` — the §7 rule battery's fixture coverage | contract | unit | the non-test sources of `internal/verify` and `internal/rules` parsed for every `Violation` composite and the rule id each names — a string literal, a package-level `const`, or a drain helper's rule parameter resolved at that helper's call sites, anything else fatal rather than skipped → the declared set must equal the fixture gate's rule list in **both directions and on the count**, `integrity` excluded by an allow-list carrying the gate's own stated reason (its red state is not constructible hermetically without risking an unopenable DB) → a planted extra rule, a rule dropped from the list and a declared rule with no red fixture each fail. The list was hand-kept until this row, which is how R17 shipped outside the battery | spec:§7, spec:§16 |
| TC-OBS-145 | this reference §9 / `verify [--quiet] [--fast] [--install]` — the fixture-coverage parser itself | contract | unit | the same parser driven directly → it finds at least fifteen rule ids and names three known ones, one per resolution shape (a literal, a package `const`, a helper parameter); the completeness gate above is only evidence while the parser reads the engine, and an empty parse would report perfect agreement with an empty list | spec:§7, spec:§16 |
| TC-OBS-146 | this reference §9 / `verify [--quiet] [--fast] [--install]` — the §7 red/advisory partition against the engine's own literal | contract | unit | `internal/verify`'s non-test sources parsed for the package-level `advisoryRules` map, the rule id each of its keys names and the **partition list** each value carries — a declaration count other than one, a non-string key, a value that is not a non-empty composite literal of partition identifiers, an identifier naming none of the three §7 partitions, a partition repeated inside one list, and an empty literal each fatal rather than skipped → the engine's advisory claim must equal the fixture gate's own `advisory` map in **both directions, on the count, and PER PARTITION**, every failure naming the id, the engine's live `file:line` and both partition lists. Per partition is the substance: §7 makes exactly one rule's severity partition-dependent (R11 — advisory in full `verify` and `--fast`, red in `--install`), so a comparison over rule ids alone reports agreement while that severity regresses in either direction (`#267`), and the fixture run reads advisory-ness at the partition its own fixture runs under rather than flatly. That map STAYS a hand-written statement of what §7's Stage-1 table marks Advisory and in which partition, exactly as the gate's rule list stays a hand-written statement of membership; what is mechanized is the agreement between the two, so a severity flipped in the engine alone can no longer be repaired by editing the test to match | spec:§7, spec:§16, `#267` |
| TC-OBS-147 | this reference §9 / `verify [--quiet] [--fast] [--install]` — the severity extractor itself | contract | unit | the same extraction driven directly → a non-empty advisory set, a `file:line` inside `internal/verify`, every id it returns one the rule walker independently finds the engine declaring, every id carrying a non-empty partition list, and NOT every rule advisory in all three partitions — §7 makes one rule's severity partition-dependent, so an extractor that collapsed the dimension would compare equal with a test map that had lost the same distinction (`#267`); a literal renamed, moved out of the package or reduced to nothing fails here rather than reporting perfect agreement with an empty set. The row exists for `TC-OBS-145`'s reason one level down: the comparison above is only evidence while the extractor reads the engine | spec:§7, spec:§16, `#267` |

### 8.4 TC-OBS — the file, dump and history surfaces (the reference §9)

`state`/`STATE.md`, `dump` and the tracked dump, the migration's stderr
notice, the post-commit sidecar comparison, and `git log -p`. These are the
surfaces whose contract is a byte sequence rather than a field set, so the
cases assert determinism and diff shape.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-OBS-58 | this reference §9 / `state` / `STATE.md` | contract | cli | fixed sections in a fixed order; two renders of the same database are byte-identical | spec:§6.2 |
| TC-OBS-59 | this reference §9 / `state` / `STATE.md` | contract | cli | event-window boundary: exactly 10 events → all 10 rendered; 11 events → the **last 10** only | spec:§6.2 |
| TC-OBS-60 | this reference §9 / `state` / `STATE.md` | contract | cli | R1's third conjunct: a hand-edited `STATE.md` no longer byte-equals its render → `verify` red, and this conjunct runs even when conjunct 2 is gated shut | spec:§7 R1 |
| TC-OBS-61 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | unit | fixed table order with `events` **last**, and rows `ORDER BY` the full primary key — asserted against a fixture inserted in a different order | spec:§8.1 |
| TC-OBS-166 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | unit | the serializer's table order is **parents before children** over every foreign key the compiled-in DDL declares — each referenced table emitted before the table that references it, a self-reference exempt — read from `pragma_foreign_key_list` rather than restated, so a schema change that adds a reference to a later table fails here instead of in the first dump that holds the reference. Fail-before: the order of 2d426c1 emits `tasks` before `stories` | spec:§8.1, spec:§6.2; #344 |
| TC-OBS-62 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | cli | a status flip diffs as **three** lines against the previous dump, the header among them | spec:§8.2, `#426` |
| TC-OBS-63 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | cli | `story done` diffs as **four** lines: the header, the story, the worklog row and the events row | spec:§8.2, `#426` |
| TC-OBS-64 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | cli | `story unblock` diffs as the **three-line** shape, the header among them, its resolution prose riding in the events line rather than in a fourth line | spec:§8.2, `#426` |
| TC-OBS-65 | this reference §9 / `dump [--stdout]` and the tracked dump | char | cli | whether `dump --stdout` updates the divergence sidecar is unstated — pin the sidecar's value before and after as identical, the verb returning before `WriteFiles` so neither the dump file nor the sidecar moves | SS-33, audit:first-pass §4 |
| TC-OBS-66 | this reference §9 / `dump [--stdout]` and the tracked dump | char | cli | whether `dump` also rewrites `STATE.md` is unstated (the hook invokes `dump` and `state` separately) — pin `STATE.md`'s mtime and content across a bare `dump` as untouched, `dump` writing `dump.sql` and its sidecar alone | SS-27, audit:first-pass §4 |
| TC-OBS-67 | this reference §9 / the migration's stderr notice | contract | cli | an invocation that migrates prints `vK→vN` to **stderr**; one that does not prints nothing | spec:§8.6 |
| TC-OBS-68 | this reference §9 / the migration's stderr notice | contract | cli | **no output-limiting flag suppresses it**: the notice still appears under `--json` and under `--quiet` | spec:§8.6 |
| TC-OBS-69 | this reference §9 / the migration's stderr notice | contract | cli | `migrate`'s stdout line and the stderr notice report the same migration on the same invocation | spec:§8.6 |
| TC-OBS-70 | this reference §9 / the post-commit hook's sidecar comparison | contract | cli | a commit carrying a stale `dump.sql` → the post-commit hook warns on the blob/sidecar mismatch — the only in-repo trace a `git commit -n` bypass leaves | spec:§9 |
| TC-OBS-71 | this reference §9 / the post-commit hook's sidecar comparison | contract | cli | warn-only: the comparison never fails a commit, the commit having already happened — exit 0 with the warning present | spec:§9 |
| TC-OBS-72 | this reference §9 / `git log -p .selftracked/dump.sql` | contract | cli | a fresh clone → `git log -p .selftracked/dump.sql` reproduces every state change in git's own ordering, with no local database present | spec:§12 |
| TC-OBS-108 | this reference §9 / `state` / `STATE.md` — §11.1's render bound | contract | unit | a database seating a 500 000-rune slug, a 500 000-rune goal and a 500 000-rune `events.detail` → `state` → the slug renders at §4's own 64-rune bound, the goal and the `detail` the Recent-activity section prints verbatim at the prose bound, each clipped value carrying the `…` marker, and the whole file lands in kilobytes. §11.1 names STATE.md as a whole, so both sections are sinks | spec:§11.1 |
| TC-OBS-109 | this reference §9 / `state` / `STATE.md` — §11.1's render bound | contract | unit | the same flood in three-byte runes → the render stays valid UTF-8 and keeps exactly the prose bound in runes. The file is tracked and R1's third conjunct asserts it byte-equals this render, so a severed rune would be permanent rather than transient | spec:§11.1, §7 R1 |
| TC-OBS-110 | this reference §9 / `state` / `STATE.md` — the invariant in the other direction | contract | unit | a slug at exactly 64 runes, a goal at exactly the prose bound and an `events.detail` at exactly the prose bound → each appears in `STATE.md` whole and the projection carries no clip marker: the bound is invisible to every value a write door would have accepted | spec:§11.1 |
| TC-OBS-123 | this reference §9 / `state` / `STATE.md` — §11.1's Markdown escape | contract | unit | the `textrules` helper's own table: `<` alone, `&` alone, both in one value, every occurrence rather than the first, a value carrying neither, and a value already holding a backslash → each `<` and `&` gains exactly one leading backslash and nothing else is altered. The negative cases carry the weight: `>`, `\|` and the backslash gain none, and a value with neither glyph is returned unchanged — without them an implementation escaping every punctuation mark in Unicode would pass | spec:§11.1, #176 |
| TC-OBS-124 | this reference §9 / `state` / `STATE.md` — §11.1's Markdown escape | contract | unit | the Active-epics span: an ACTIVE epic whose `goal` holds `<b>bold</b> &amp;` → the rendered line carries `\<b>bold\</b> \&amp;`, the `>` untouched, and the slug — not a prose span — rendered as stored. The two spans are asserted by two tests and never by one: a combined test passes with either site unpatched | spec:§11.1, #176 |
| TC-OBS-125 | this reference §9 / `state` / `STATE.md` — §11.1's Markdown escape | contract | unit | the Recent-activity span: an `events.detail` holding the same → the same escape appears after the `event` token, while `at` and `event` render as stored. Beside it the composition ORDER, which no other assertion can see: a `goal` of exactly 1024 `&` runes renders as 2048 runes with **no** clip marker, escaping first having spent the rune budget on backslashes | spec:§11.1, #176 |
| TC-OBS-126 | this reference §9 / `state` / `STATE.md` — the escape's invariance | contract | unit | the empty-tracker document pinned **whole** against one literal captured from the pre-change binary, not by substrings: a freshly created database renders byte-identically before and after the escape, there being no free text to act on. R1's third conjunct compares the tracked file with this render, so a silent change to the renderer's fixed text is a diff nobody reviews unless a test holds the document | spec:§11.1, §7 R1, #176 |
| TC-OBS-128 | this reference §9 / `state` / `STATE.md` — §11.1's Markdown escape | contract | unit | the Recent-activity **entity** span: an `events.entity` holding an artifact token shaped `research:<b>evil.md`, on an event with an **empty `detail`** so no other escape can mask the result → the rendered line carries `research:\<b>evil.md`, with the `<` escaped, the `>` untouched, and `at` still backtick-wrapped and `event` still rendered as stored. The empty `detail` is the load-bearing half: it is the shape the `archive` event actually writes, and on a row with a `detail` a reader cannot tell which span produced the backslash | spec:§11.1, #201 |

| TC-OBS-140 | this reference §9 / `dump [--stdout]` — the read transaction's close point | contract | unit | the cost bound of amendment `a-durable-artifact-is-read-from-one-instant`, and the row without which a `defer`-only close would pass every other case here: at the point `dump`'s verb branches into its output the read transaction is ALREADY closed — an attempted use of it fails — and the output stream is still empty. Both halves are asserted at that one point, because either alone is satisfied by the wrong implementation: a closed transaction after the bytes were written, or an empty stream with the lock still held. Under `--stdout` the target is a real pipe, so a lock released only behind the write would be held for as long as a consumer takes to drain | spec:§3.1, §8.1; #180 |
| TC-OBS-141 | this reference §9 / `dump`, the tracked dump — determinism across the same amendment | contract | unit | the control that the read transaction buys consistency and changes no byte: with no concurrent writer — every test, every hook run and nearly every human invocation — `dump` and `verify` produce exactly what they produced before. Traced to the determinism suite UNCHANGED and green: two serializations in one process, two fresh processes, and the fixture dump's digest. A moved digest would mean the transaction changed a byte, which the amendment states it does not; no fixture is re-dated and no digest moves | spec:§8.1, §3.1; #180 |
| TC-OBS-154 | this reference §9 / `state` / `STATE.md` — the render's read transaction, amendment `the-verdict-and-the-state-are-read-from-one-instant` | contract | unit | the same close point one verb over, and the reason the render and the file write are two calls rather than one: at the point the three-pass render is over the read transaction is ALREADY closed — an attempted use of it fails — and `STATE.md` is still ABSENT on a first write. A `defer`-only close would hold the SHARED lock across the temp-file create, the write and the rename, which is I/O on whatever filesystem the repository lives on and is bounded by nothing the verb controls. The file exists after the run, without which an implementation that wrote nothing would pass | spec:§3.1, spec:§6.2, spec:§7 R1; #214 |
| TC-OBS-155 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | unit | the PARTITION: `--install` runs Stage 0's `quick_check` plus R11, R18 and R19 and **no data rule at all**. The discriminator is a state that is red under full `verify` and invisible here — a forged `events_archived_through` (R9's own red fixture) — so a green `--install` is a claim about the installation and never about tracker integrity. Stage 0 is asserted in its own right and by its LABEL: a physically corrupted b-tree page (the root page of a table this partition never reads) is reported under `quick_check` here and under `integrity_check` in full `verify`, so the partitions differ in which check runs and not in whether Stage 0 runs | spec:§7, spec:§6.2; #232 |
| TC-OBS-156 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | unit | the REPORT: exactly one line per `adopt.*` key, in §6.2's order, whatever the verdict — the partition prints what it FOUND and not only what failed, because one run serves both the detection before an adoption's stages and the gate after them. All four verdict shapes in one run: `FAIL R19` for an unrecorded key, `FAIL R18` for a recorded one disk contradicts, `skip` for a recorded value with no repository-side predicate, `ok` for a recorded value the working tree corroborates — the `ok` line asserted too, since a report that printed only failures would answer the gate question and not the detection one; and an empty value is R19's alone, R18 never evaluates it | spec:§7, spec:§6.2; #232 |
| TC-OBS-157 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | cli | the two PARTITION SELECTORS are alternatives: `--fast --install` is a **verb-body** refusal at exit **1** carrying `usage` (both flags are registered and both parse, so the dispatcher cannot see it), naming the two partitions, with nothing on stdout and the same verdict in either flag order. `--quiet` composes with the partition unchanged — stdout byte-empty, the exit code the whole answer — both while choices are unrecorded (exit 1) and once every one is recorded and corroborated (exit 0) | spec:§6.1, spec:§6.2, spec:§7; #232 |
| TC-OBS-158 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | unit | the `--json` document gains `"install": bool` beside the existing `"fast"`, making the mode three-valued, and an `"ok"` array of `{rule, element, detail}` objects alongside `red` and `advisory` — one entry per non-failing `adopt.*` key, and rendered `[]` and never `null` when the partition did not run | spec:§7, spec:§11.1; #232 |
| TC-OBS-159 | this reference §9 / `verify [--quiet] [--fast] [--install]` | contract | unit | plain `verify` gains exactly ONE thing — R18, red — and does NOT run R19: a tracker that recorded no choice makes no claim and stays green, which is every tracker that installed the tool the plain way, while a recorded choice disk contradicts is red. `--fast`'s membership is unchanged in both directions, so no commit can newly fail | spec:§7; #232 |
| TC-OBS-160 | this reference §9 / `make gates` — the settings-fence step | contract | cli | §11.1's fenced block is extracted by the spec-fence step's rule — the heading lead-in occurring exactly once, the first non-blank line after it opening a fence, the body strictly between that fence and the next closing one — decoded as JSON, and its `hooks.SessionStart` member compared with the same member of `internal/scaffold/templates/claude_settings.json` **and** of `internal/scaffold/testdata/golden/.claude/settings.json`; identity exits 0 and a one-byte difference in the command exits non-zero naming **all three paths** and the first differing byte | spec:§16, `#262` |
| TC-OBS-161 | this reference §9 / `make gates` — the settings-fence step | contract | cli | the comparison is over the **decoded member**, and both halves of that are asserted: a copy re-indented, re-ordered at the object level, or with the fragment's `permissions` presence changed is **green** — none of that reaches the member — while the same three plants applied *inside* the command string are **red**. The naive design, `cmp` against the template file, is red on the untouched tree, §11.1 quoting a fragment at its own indentation | spec:§16, `#262` |
| TC-OBS-162 | this reference §9 / `make gates` — the settings-fence step | contract | cli | the step **fails closed**: an absent marker, a marker occurring more than once, a marker not followed by a fence, a fence never closed, a body that is not valid JSON, a template or golden that is not valid JSON, the member absent from any of the three copies, an absent file and an **empty table** are each a separate named failure at exit 1 — never a skip and never a silent match | spec:§16, `#262` |
| TC-OBS-163 | this reference §9 / `make gates` — the settings-fence step | contract | cli | the step **names what it does not compare**: this repository's own `.claude/settings.json`, which the installed-copy step names as the pair that must stay unguarded, and the `permissions` object, whose contract is §7's R18 — the note printed on every run, green or red; the step is **one step inside** `make gates`, so the target's exit code is not a fence verdict | spec:§16, `#262` |
| TC-OBS-164 | `spec:§3.1, §8.4` / a write verb — the pre-write divergence check's read transaction, amendment `the-pre-write-divergence-check-reads-from-one-instant` | contract | unit | the cost bound that keeps the amendment off every ordinary write's hot path: with a sidecar that MATCHES the tracked dump's hash — the common case of every write verb — `divergenceCore` returns after two file reads and a hash compare, touching no database at all, so no `BEGIN` is taken and a second process's `OpenWrite` commit runs to completion during the whole check without waiting and without BUSY. The row exists so a later refactor cannot hoist the transaction out of the mismatch branch and put a SHARED lock ahead of every write, which is the one place §3.1's read-side rule would cost something at this repository's scale | spec:§3.1, spec:§8.4; #217 |
| TC-OBS-171 | this reference §9 / `make gates` — the schema-fence step | contract | cli | the heading `## 5. Data model` occurring exactly once opens the section, which ends at the next line beginning `## `; every fenced block in it opened by a line that is exactly three backticks and `sql` is taken in document order, a block opened by another fence line being walked to its closing fence and left out, as is a block standing past the section; the bodies concatenated are compared with the **whole** of `internal/schema/ddl.sql`; identity exits 0 naming the number of blocks taken (amendment `the-schema-section-is-gated`) | spec:§16, `#345` |
| TC-OBS-172 | this reference §9 / `make gates` — the schema-fence step | contract | cli | the comparison is **over lines with comments removed, and tolerates nothing else**: a difference in `--` comments alone, on either side, exits 0; a one-character difference in a statement, a statement present on one side only (each direction), two statements exchanged and a changed indentation each exit non-zero naming both paths and the first differing line of each with its line number, or that one side has no further line | spec:§16, `#345` |
| TC-OBS-173 | this reference §9 / `make gates` — the schema-fence step | contract | cli | the comment pass is **one pass that tracks single-quoted literals**: a difference standing after a `--` inside a string literal exits non-zero — the literal is content, so cutting the line at the dashes would miss it — while an apostrophe inside a comment and a doubled quote inside a literal leave identity green; a literal never closed is a named failure | spec:§16, `#345` |
| TC-OBS-174 | this reference §9 / `make gates` — the schema-fence step | contract | cli | the step **fails closed and names what it does not compare**: an absent heading, a heading occurring twice, a section holding no `sql` block, a fence never closed inside the section and each of the two files missing in turn are each a separate named failure at a non-zero exit; every run, green or red, prints that comments are not compared | spec:§16, `#345` |
| TC-OBS-175 | this reference §9 / `verify` — R18's instruction-host section | contract | unit | `adopt.instruction_host = agents_md` and `AGENTS.md` opening with a UTF-8 byte-order mark then `# selftracked` → R18 green; the mark before a later line's heading → R18 red; a red finding names an accepted heading form, `## selftracked` | spec:§7 (R18), `#458` |
| TC-OBS-176 | this reference §9 / `verify` — R18's instruction-host homes | contract | unit | every home R18 reads for a recorded instruction host (`CLAUDE.md`, `.claude/CLAUDE.md`, `AGENTS.md`, `.claude/rules/selftracked.md`) is spelled in the adoption skill's stage 6, and every value naming a file is recorded there | spec:§7 (R18), spec:§9, `#319` |
| TC-OBS-177 | this reference §9 / the SessionStart script | contract | cli | a fresh clone of an older dump → the script's `load` builds the database, the next `prime` is refused `needs-migration` → the script prints `load`'s line and the refusal after `strk: ` in the state's place, and not the state-unavailable line | spec:§11.1, spec:§8.6 |
| TC-OBS-178 | `spec:§6.2` / `ready` — a row whose epic is not ACTIVE | contract | cli | an OPEN task homed to a BACKLOG epic and one to no epic → `ready` → the first row ends "— epic SLUG is BACKLOG" and `--json` carries `"epic_status":"BACKLOG"` on it alone; the epic activated → no row carries the status | spec:§6.2 |
| TC-OBS-179 | `spec:§11.1` / `prime.totals.ready_in_inactive_epics` | contract | cli | the same tracker → `prime --json` counts the one ready task in a non-ACTIVE epic, the text digest prints "ready: N (1 in epics not ACTIVE)"; activated → 0 and no parenthesis | spec:§11.1 |

### 8.5 TC-OBS — the reading rules (the reference §9.1)

The eleven rules that are easy to get wrong. Two are excluded here and named
in the trailer: the `totals.triage`/`triage[]` row is task **#97** and belongs
to §10, and `T-5` is **withdrawn — misfiled** so P8 gives it no case (its
underlying rule, `prime` being read-only except for the salt while any verb
may migrate, is asserted below as an ordinary contract). P3 partition for the
reference-form rule: `#14` (the JSON rendering), `14` (the bare integer the
CLI also accepts), `epic:SLUG`, `SLUG/SID`.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-OBS-73 | this reference §9.1 / `totals{}` is the authoritative count | contract | cli | with more rows than `prime_cap`, `totals{}` reports the true counts while the lists carry capped samples | spec:§11.1 |
| TC-OBS-74 | this reference §9.1 / `totals{}` is the authoritative count | contract | cli | `parked` has **no separate scalar**: it is a `totals` member and appears nowhere else in the payload | spec:§11.1 |
| TC-OBS-75 | this reference §9.1 / `criteria_unmet` is a count, never criterion text | contract | cli | an epic with two unmet criteria → `criteria_unmet` is the integer 2; no criterion text appears in the payload | spec:§11.1 |
| TC-OBS-76 | this reference §9.1 / `criteria_unmet` is a count, never criterion text | contract | cli | `prime` carries exactly two prose-class fields — the epic `goal` line and the story `title` in `sprint_goals[]` entries — and no third | spec:§11.1 |
| TC-OBS-77 | this reference §9.1 / `notices[]` entries are typed `{code, epic}` | contract | cli | a notice renders as `{code, epic}`, never prose; v0 emits exactly one code, `no-workable-story` | spec:§11.1 |
| TC-OBS-78 | this reference §9.1 / `notices[]` entries are typed `{code, epic}` | contract | cli | notices are ordered code ASC then epic ASC, deterministic across two runs on a multi-notice fixture | spec:§11.1 |
| TC-OBS-79 | this reference §9.1 / A terminal epic appears in none of `prime`'s epic lists at all | contract | cli | a CLOSED epic and a DISSOLVED epic → absent from `epics_active[]`, `epics_paused[]` **and** `epics_backlog[]` | spec:§9, §11.3 |
| TC-OBS-80 | this reference §9.1 / A `sprint_goals[]` entry can belong to a PAUSED epic | contract | cli | PAUSED epic with an IN-PROGRESS story → its `sprint_goals[]` entry is present, while `ready[]`/`blocked[]` nest under `epics_active[]` only | spec:§11.1 |
| TC-OBS-81 | this reference §9.1 / Advisory findings never affect the exit code | contract | cli | a run whose only findings are R10, R11, R13, R15 and R16 → exit 0 | spec:§7 |
| TC-OBS-82 | this reference §9.1 / Advisory findings never affect the exit code | contract | cli | `--quiet` on that run → one stderr line naming the advisory **rules**, not their instances | spec:§7 |
| TC-OBS-83 | this reference §9.1 / Note, verdict, reason and DoD text never ride in `prime` | contract | cli | a task with a note, a story with a DoD and a blocked story with a reason → none of those strings appears in `prime`'s payload; each is reachable via `show`/`log` | spec:§11.1 |
| TC-OBS-84 | this reference §9.1 / JSON renders tasks as `"#14"` | contract | cli | JSON output renders a task id as the string `"#14"`; the CLI accepts `14`, `#14`, `epic:SLUG` and `SLUG/SID` as refs, an unquoted `#` starting a shell comment | spec:§4 |
| TC-OBS-85 | this reference §9.1 / `prime` is read-only except for creating the salt | contract | cli | `prime` on a tracker with no salt → the salt is created and nothing else is written; the verb's own body is otherwise read-only | spec:§6.1, §11.1 |
| TC-OBS-86 | this reference §9.1 / `prime` is read-only except for creating the salt | contract | cli | the version gate runs ahead of the body: a read verb against an older `user_version` is refused `needs-migration` and its body does not run | spec:§6.1, §8.6 |
| TC-OBS-87 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | unit | fixed corpus of planted rows (no clock, no git object) built into a fresh database → serialize twice in ONE process → byte-equal; catches per-call iteration order | spec:§8.1, spec:§16 |
| TC-OBS-88 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | unit | the same corpus built by TWO fresh processes, each into its own database → the two dumps' digests agree with each other and with the spawning process's; catches per-process randomness one process cannot observe | spec:§8.1, spec:§16 |
| TC-OBS-89 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | unit | the same dump → no carriage return anywhere and a trailing newline; §8.1 fixes LF on every platform | spec:§8.1, spec:§16 |
| TC-OBS-90 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | unit | corpus carrying case-twin keys (`Alpha`/`alpha`, `Research`/`research`) inserted out of primary-key order → the dump orders rows by BYTE, not by a locale-aware or case-folding collation, and emission order is the serializer's ORDER BY rather than insertion order | spec:§8.1, spec:§16 |
| TC-OBS-91 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | unit | corpus of forward-slash roots and relpaths and stored date strings → the dump carries no backslash and copies every timestamp verbatim; neither the host separator nor a locale re-render reaches the bytes | spec:§8.1, spec:§16 |
| TC-OBS-92 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | unit | corpus carrying a quote, the three NULL-bearing columns and the code points U+0080 and U+2028 → the doubled quote is the only escape, NULL is emitted bare, and both code points survive as UTF-8 bytes | spec:§8.1, spec:§16 |
| TC-OBS-93 | this reference §9 / `dump [--stdout]` and the tracked dump | contract | unit | each CI runner (ubuntu, macos, windows) recomputes the same corpus's dump digest and uploads it; a job needing all three requires exactly three digests and one distinct value. Nothing golden is committed — a stored digest would go stale on the next schema change and be refreshed by whoever broke it | spec:§8.1, spec:§16 |


## 9. The bulk producers

Three producers create state without walking the per-entity machines: `import`,
`load` and the §8.6 schema migration. The reference §2 admits its §10 table into
coverage derivation on the same footing as a transition table and every Creation
field defers to it, so this section carries the cases the entity sections do not
restate. Its three tables are P1 cells throughout: the producer table's three
rows (§10, four content columns), the twenty obligation rows of §10.1, and the
seven step rows of §10.2 — refusals included, a refused cell being a cell.

Two boundaries with neighbouring sections are named once here. **Sequences** —
re-`import` into an instance already carrying an epic's worklog rows, and the
E-DB version gate's migration race — are P2 escalations and live in §11; every
case below is 0-switch, and the events-determinism case is therefore stated on
fresh instances only. **Adjudicated defects** on this surface — #109
(materialized stories' status and their absence from the counts line), #117
(the placeholder→`legacy:` conversion firing only on DONE rows), #123 (an `a..b`
citation resolving only its right endpoint) and #112 (corpus-supplied tokens
echoed unbounded into refusals) — carry their regression cases in §10 and are
not duplicated here; the cases below assert only the obligation-row halves those
tasks do not own. **#130** (duplicate rows on re-import) is not one of them: it
falls outside §10's stated population (#93–#98, #101–#123), so it carries no
regression case there, and the refusal it landed — a corpus supplying worklog
rows for an epic that already carries them is refused `worklog-exists` — is
asserted by TC-EVENT-39 alone, `contract` since that landing.

### 9.1 TC-IMP — import (the reference §10.1)

The state space is a source corpus and the rows it inserts; the "events" are the
importer's own steps — date resolution, ordering, materialization, events
marking, the counts line, and the two refusal doors. Equivalence-class
partitions used below, named per P3. **D1, the date-source ladder** (§10.1 row
1): {git-derived from the newest resolvable cited commit's author date; the
row's explicit date field; the import time}. **D2, the commit cell** (row 7):
{resolvable sha; sha-shaped but unresolvable; non-sha placeholder token}. **D3,
git-vs-explicit agreement** (row 5): {same UTC calendar day; different UTC
calendar day}. **D4, corpus emptiness** (rows 10–11): {no row of any kind; paths
only; entity rows present; unknown or mis-cased heading}. **D5, reader** (row
14): {`md-table`, five enumerated lower-case sections; `json`, an open set}.
P4 boundaries sit on both sides of the two date bounds — the import moment and
the earliest commit touching the source file — each with its git-derived exempt
counterpart.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-IMP-01 | this reference §10 / `import --file F [--format md-table\|json] [--legacy]` × Can produce | contract | cli | corpus declaring a DONE task, a WONT-DO task and a CLOSED epic → `import` → all three inserted in terminal status, exit 0 (matrices gate the UPDATE path only) | spec:§1.1, §5, §10 |
| TC-IMP-02 | this reference §10 / `import --file F …` × Can produce | char | cli | one corpus per reader carrying artifact, artifact-link and task-link shaped sections → import → pin, per reader, which of the three tables receives rows | SS-18 |
| TC-IMP-03 | this reference §10 / `import --file F …` × Can produce | char | cli | corpus parseable by exactly one reader, `--format` omitted → import → pin which reader runs and the exit | SS-40 |
| TC-IMP-04 | this reference §10 / `import --file F …` × Can produce | char | cli | corpus inserting a DONE task **without** `--legacy` → import → pin whether terminal insertion is admitted outside `--legacy` | T-13 |
| TC-IMP-05 | this reference §10 / `import --file F …` × Compensating control | contract | cli | terminal task imported with the importer's `import` events row present → `verify` R12 → clean, exit 0 | spec:§7 R12 |
| TC-IMP-06 | this reference §10 / `import --file F …` × Compensating control | contract | unit | DONE task whose only events row is a bare `create` → `verify` R12 → flagged: a `create` row is the entity's creation, never its transition, so it satisfies neither reading of "matching" | spec:§7 R12 (rev 3.63), #135 |
| TC-IMP-07 | this reference §10 / `import --file F …` × Compensating control | contract | cli | the ruled pair: (i) `--legacy` corpus whose `stories` section declares a DISSOLVED story in a non-terminal epic with no worklog rows → `import` writes the epic's `import` events row (§10's obligation, widened to "received terminal story rows") → `verify` green; (ii) a dump carrying a DISSOLVED story with neither discriminator → `load` refused at §8.5's pre-rename battery, exit 2, R12 named | spec:§7 R12, spec:§10 (rev 3.70), amendment `r12-story-half-names-its-discriminator`, #142 |
| TC-IMP-08 | this reference §10.1 / Date sourcing, per row, best primary source first | contract | cli | worklog row citing one resolvable sha whose author and committer dates differ → import → row date is the **author** date | spec:§6.2 |
| TC-IMP-09 | this reference §10.1 / Date sourcing, per row, best primary source first | contract | cli | row with no commit cell and an explicit date field → import → row date is the explicit field (ladder step 2) | spec:§6.2 |
| TC-IMP-10 | this reference §10.1 / Date sourcing, per row, best primary source first | contract | cli | row with neither commit nor explicit date → import → row date is the import time (ladder step 3) | spec:§6.2 |
| TC-IMP-11 | this reference §10.1 / Best-effort honesty about what that buys | contract | cli | row citing a squash-merge commit whose author date was rewritten → import → the rewritten author date is taken as written, no compensation applied | spec:§6.2 |
| TC-IMP-12 | this reference §10.1 / One dictionary row per (class, scope) | contract | cli | corpus listing two paths sharing one (class, scope) → import → exactly one dictionary row | spec:§6.2, §10 |
| TC-IMP-13 | this reference §10.1 / One dictionary row per (class, scope) | contract | cli | corpus listing one class under two scopes → import → two dictionary rows, counts line reports the paths inserted | spec:§6.2, §10 |
| TC-IMP-14 | this reference §10.1 / "Slated as a future increment" maps to homing, not to parking | contract | cli | corpus row marked slated for a later increment → import → `tasks.epic` set to the homing epic and `parked` stays 0 | spec:§10 |
| TC-IMP-15 | this reference §10.1 / Git outranks explicit dates | contract | cli | resolvable commit and explicit date field on the same UTC calendar day → import → no warning, exit 0 | spec:§6.2 |
| TC-IMP-16 | this reference §10.1 / Git outranks explicit dates | contract | cli | commit author date 23:50 UTC day D, explicit field 00:10 UTC day D+1 (boundary) → import → warning emitted, git date wins, both values recorded | spec:§6.2 |
| TC-IMP-17 | this reference §10.1 / Two date bounds, neither computing a date — and both scoped to what the importer could not derive | contract | cli | explicit date field exactly equal to the import moment → import → accepted, exit 0 | spec:§6.2 |
| TC-IMP-18 | this reference §10.1 / Two date bounds, neither computing a date … | contract | cli | explicit date field one second after the import moment → import → refused | spec:§6.2 |
| TC-IMP-19 | this reference §10.1 / Two date bounds, neither computing a date … | contract | cli | explicit date field exactly equal to the earliest commit touching F → import → accepted, nothing reported | spec:§6.2 |
| TC-IMP-20 | this reference §10.1 / Two date bounds, neither computing a date … | contract | cli | explicit date field one day before the earliest commit touching F → import → **reported, not refused**, row inserted, exit 0 | spec:§6.2 |
| TC-IMP-21 | this reference §10.1 / Two date bounds, neither computing a date … | contract | cli | clock-skewed commit whose author date is after the import moment, cited by a row → import → git-derived date exempt from the future bound, accepted | spec:§6.2; audit:second-pass §2.3 |
| TC-IMP-22 | this reference §10.1 / Two date bounds, neither computing a date … | contract | cli | cited commit older than the earliest commit touching F (a copied-in file) → import → git-derived date exempt from the lower bound, nothing reported | spec:§6.2; audit:second-pass §2.3 |
| TC-IMP-23 | this reference §10.1 / Two date bounds, neither computing a date … | contract | cli | row falling through to the import-time fallback → import → neither bound fires, exit 0 | spec:§6.2 |
| TC-IMP-24 | this reference §10.1 / Commit-cell handling | contract | cli | DONE row whose commit cell holds a non-sha placeholder (template leftover prose) → import → `commits='legacy: …'` | spec:§6.2 |
| TC-IMP-25 | this reference §10.1 / Commit-cell handling | contract | cli | DONE row whose commit cell holds a sha-shaped but unresolvable token → import → stored **verbatim**; full `verify` R5 flags it | spec:§6.2 |
| TC-IMP-26 | this reference §10.1 / Ordering and materialization | contract | unit | one epic's episodes listed in descending resolved-date order in the corpus → import → `seq` assigned in ascending resolved-date order, corpus order discarded | spec:§6.2 (rev 3.60), §10 |
| TC-IMP-27 | this reference §10.1 / Ordering and materialization | contract | unit | two episodes of one epic resolving to the same date → import → corpus order decides their relative `seq`, and only theirs | spec:§6.2 (rev 3.60) |
| TC-IMP-28 | this reference §10.1 / Ordering and materialization | contract | unit | multi-epic corpus → import → each epic's `seq` run is contiguous and the contiguity trigger fires clean on INSERT | spec:§6.2, §10 |
| TC-IMP-29 | this reference §10.1 / Ordering and materialization | contract | cli | worklog referencing `S-7` with no `stories` row for it → import → a story row for S-7 exists afterwards | spec:§6.2, §10 |
| TC-IMP-30 | this reference §10.1 / Ordering and materialization | contract | cli | worklog referencing `V-2` → import → no story row is materialized for it | spec:§6.2, §10 |
| TC-IMP-31 | this reference §10.1 / Ordering and materialization | contract | cli | one ledger row bundling three increments → import → three worklog rows | spec:§6.2, §10 |
| TC-IMP-32 | this reference §10.1 / Events obligations | contract | unit | corpus of one BACKLOG task and one DONE task → import → one `import` events row per imported task, both | spec:§6.2, §10 (rev 3.53) |
| TC-IMP-33 | this reference §10.1 / Events obligations | contract | unit | epic that is terminal **and** received worklog rows → import → exactly one epic `import` events row, never two | spec:§6.2, §10 (rev 3.53) |
| TC-IMP-34 | this reference §10.1 / Events obligations | contract | unit | terminal epic that received no worklog rows → import → one epic row with empty detail | spec:§6.2, §10 (rev 3.53) |
| TC-IMP-35 | this reference §10.1 / Events obligations | contract | unit | non-terminal epic that received no worklog rows → import → no epic `import` events row | spec:§6.2, §10 (rev 3.53) |
| TC-IMP-36 | this reference §10.1 / Events obligations | contract | unit | three qualifying epics with unsorted slugs in the corpus → import → their rows appear in slug order | spec:§6.2, §10 (rev 3.53) |
| TC-IMP-37 | this reference §10.1 / Events obligations | contract | unit | epic receiving worklog rows from all three ladder classes → import → detail carries the per-row date-source map in worklog `seq` order | spec:§6.2, §10 (rev 3.53) |
| TC-IMP-38 | this reference §10.1 / Events obligations | contract | unit | same corpus → import → detail is a per-row map, not a single flat batch-time stamp | spec:§6.2, §10 (rev 3.53) |
| TC-IMP-39 | this reference §10.1 / Events obligations | contract | cli | one file imported into two **fresh** instances → the two epic rows' details byte-agree (the determinism claim's stated bound) | spec:§6.2, §10 (rev 3.53) |
| TC-IMP-40 | this reference §10.1 / Events obligations | contract | unit | imported terminal task whose `import` events row carries an arbitrary detail payload → `verify` R12 → clean; for an `import` row matching reads entity and event only | spec:§7 R12, §6.2 |
| TC-IMP-41 | this reference §10.1 / Empty-corpus refusal | contract | cli | corpus from which no row of any kind is inserted → import → `{"code":"format"}`, exit 1 | spec:§6.2 |
| TC-IMP-42 | this reference §10.1 / Empty-corpus refusal | contract | cli | paths-only corpus (boundary: zero on all four entity counters) → import → exit 0, green | spec:§6.2 |
| TC-IMP-43 | this reference §10.1 / Empty-corpus refusal | contract | cli | JSON corpus of one `epics[]` row carrying only `criteria` → import → not empty, exit 0 (the test spans every section the importer writes) | spec:§6.2 |
| TC-IMP-44 | this reference §10.1 / The refusal message distinguishes two causes — and a third case never reaches it | contract | cli | bare table with no heading at all → import → refusal names the format in use and the headings that format accepts | spec:§6.2 |
| TC-IMP-45 | this reference §10.1 / The refusal message distinguishes two causes … | contract | cli | every recognized section present but empty → import → refusal says "recognized but no rows", distinguishable from the nothing-recognized message | spec:§6.2 |
| TC-IMP-46 | this reference §10.1 / The refusal message distinguishes two causes … | contract | cli | md-table corpus with a mis-cased heading `## Tasks` → import → exit 1, `{"code":"format"}` from the reader, the message naming the unknown section (bounded at 40 runes, so an oversized heading is cut and marked), the format that read the file, and all five accepted `## <kind>` headings; no row written, and the verb's empty-corpus message is not the one that fires | spec:§6.2 (rev 3.61, bounded qualifier rev 3.64), #134 |
| TC-IMP-47 | this reference §10.1 / The refusal message distinguishes two causes … | contract | cli | corpus that is both unknown-headed and otherwise empty → import → the reader-level refusal fires first, before the verb-level empty-corpus test | spec:§6.2 (rev 3.61) |
| TC-IMP-48 | this reference §10.1 / Counts line | contract | cli | corpus inserting all five kinds → import → `imported N path(s), N epic(s), N story(ies), N task(s), N worklog row(s) from F`, counts matching the rows | spec:§6.2 |
| TC-IMP-49 | this reference §10.1 / Counts line | char | cli | JSON corpus of one epic carrying criteria → import → pin the green exit and the counts line reporting `1 epic(s)` and nothing of the criteria inserted | T-18 |
| TC-IMP-50 | this reference §10.1 / Criteria are JSON-only | contract | cli | JSON corpus with `criteria` nested under an `epics[]` row → import → criteria rows inserted, exit 0 | spec:§10 |
| TC-IMP-51 | this reference §10.1 / Criteria are JSON-only | contract | cli | md-table corpus carrying a `criteria` heading → import → refused; md-table's section set has no criteria section | spec:§10, §6.2 |
| TC-IMP-52 | this reference §10.1 / Reader asymmetry | contract | cli | md-table corpora exercising each of `paths`, `epics`, `stories`, `tasks`, `worklog` with exact lower-case headings → import → all five accepted, and no sixth heading is | spec:§10 |
| TC-IMP-53 | this reference §10.1 / Vocabulary rule | contract | cli | corpus field named after the flag that writes it → import → accepted; the same field under a non-flag name → refused | spec:§6.2, §10 |
| TC-IMP-54 | this reference §10.1 / Vocabulary rule | contract | cli | a field history left two names for → import under each name → both accepted, and the refusal on both surfaces names both | spec:§6.2, §10 |
| TC-IMP-55 | this reference §10.1 / Re-declaring an epic | contract | cli | corpus re-declaring an epic this tracker closed by verb → import → `epic-exists`, exit 1 | spec:§7 |
| TC-IMP-56 | this reference §10.1 / Re-declaring an epic | char | cli | corpora re-declaring a BACKLOG, ACTIVE, PAUSED, import-CLOSED and DISSOLVED epic → import → pin each outcome and its code | SS-59 |
| TC-IMP-57 | this reference §10.1 / Re-declaring an epic | contract | cli | children-only corpus referencing a verb-closed epic's slug → import → children inserted, exit 0; `verify` prints R16's advisory line and still exits 0 | spec:§7 |
| TC-IMP-58 | this reference §10.1 / Two date regimes in one column | contract | cli | import a worklog row with a resolvable commit, then `worklog add` a live row → the imported row's date is the resolved increment-finish date, the live row's is the record time | spec:§6.2 |
| TC-IMP-59 | this reference §10.1 / Out of reach in v0 | contract | cli | task rows in a source file with a long git history → import → task dates come from the explicit field or the import time, never from the file's git history | spec:§6.2 |
| TC-IMP-60 | this reference §10.1 / What does not migrate | contract | cli | corpus pointer to a non-file target → import → degrades to a note; no path-dictionary or artifact row | spec:§10 |
| TC-IMP-61 | this reference §10.1 / What does not migrate | contract | cli | owner steer recorded in campaign prose → import → lands as a task/epic note and **no** unblock events row is written | spec:§10 |
| TC-IMP-62 | this reference §10.1 / What does not migrate | contract | cli | corpus carrying a prose registry, a narrative planning document and per-file status headers with index-sync gates → import → nothing is inserted for any of the three | spec:§10 |
| TC-IMP-63 | this reference §10.1 / Preconditions on the source | contract | cli | corpus whose closed epic still carries non-terminal task cards → import → inserted as given, no reconciliation by the importer; the inconsistency surfaces only at `verify` | spec:§10 |
| TC-IMP-64 | this reference §10.1 / the source-file date bound | contract | unit | corpus file named `-oneline`, committed with a known author date → `firstCommitDate` → `git log --format=%aI --follow -- <file>` reads it as a PATH and returns the bound, while the control without the `--` is refused by git. The caller-supplied path is ADR-0001 class 1 since the 2026-08-10 widening | spec:§6.2, spec:§14, adr:0001 |
| TC-IMP-66 | this reference §10.1 / Preconditions on the source × §4's identifier bounds | contract | unit | JSON corpus declaring a 65-rune epic slug → `import` → refused, §6.1's coded error at exit 1 naming §4's 1-64-rune bound; `import` is the second write door and §4 binds it as it binds the verbs | spec:§4, §10, §6.1 |
| TC-IMP-67 | this reference §10.1 / Preconditions on the source × the story-id domain | contract | unit | corpus declaring `S9223372036854775808`, then one declaring `S1x` — the shape `ddl.sql`'s GLOB admits → `import` → refused on both at exit 1, the message naming §4's int64 ceiling. The identifier battery stands ahead of `validateTerminal`, which is why TC-REG-18's story-id leg is pinned here rather than there | spec:§4, §10 |
| TC-IMP-68 | this reference §10.1 / Preconditions on the source × the dictionary bounds | contract | unit | corpus declaring a 65-rune path class, then one declaring a 513-rune root → `import` → refused on each at exit 1, naming §4's bound for that token | spec:§4, §10 |
| TC-IMP-69 | this reference §10.1 / Preconditions on the source × the corpus file's encoding | contract | unit | md-table corpus whose `## tasks` cell carries a lone `0xff` → `import` → refused, exit 1, `{"code":"format"}`, the message naming the file and the byte offset of the first invalid sequence and nothing of its content; no row inserted, both artifacts unchanged and valid UTF-8 | spec:§6.2, §10 |
| TC-IMP-70 | this reference §10.1 / Preconditions on the source × the corpus file's encoding | contract | unit | the same byte inside a JSON string → `import` → refused **before decoding**, and — the assertion that matters — **no `EF BF BD` anywhere in the store**, checked on the dump bytes. The JSON reader substituted U+FFFD at exit 0 with no warning, so a test asserting only the exit code cannot tell this door from a decoder that substituted and then refused for another reason | spec:§6.2, §10 |
| TC-IMP-71 | this reference §10.1 / Preconditions on the source × lawful content | contract | unit | a corpus carrying U+2605, U+0080 and U+2028 in a task title → imports and stores, the value reaching the dump verbatim: the file-level byte check refuses invalid sequences, never multi-byte text | spec:§6.2, §10 |
| TC-IMP-65 | this reference §10.1 / commits-cell classification | contract | unit | option-shaped `commits` cells — including hex-only ones with a leading dash (`-e0decaf`, `-deadbee..-deadbef`) — → never classify as a citation, and `gitDate` on any non-citation class resolves nothing, so `git show -s --format=%aI <sha>^{commit}` never receives them. The argument is a REVISION, which `--` cannot defend (git reads a pathspec after it), so the defense is the shape bound; a bare sha still resolves, as the positive control shows | spec:§6.2, spec:§14, adr:0001 |
| TC-IMP-72 | this reference §10.1 / A record hidden in a code block | contract | unit | prose plus one ```` ```markdown ```` block holding `## tasks` and a data row → `import` → exit 1, `{"code":"format"}`, the message naming a **fenced code block**, a **section heading**, the 1-based line and the bounded heading; **no task inserted**, asserted on the serialized store rather than on the exit code. The same document with the fence removed imports, so the fence and not the prose is the discriminator | spec:§6.2, §10 (rev 3.83), #85 |
| TC-IMP-73 | this reference §10.1 / A record hidden in a code block | contract | unit | a lawful `## tasks` section whose block also carries a fenced pipe row → `import` → exit 1, the message naming a **pipe row** and its line; **neither** row inserted, the lawful one included, the batch being refused whole | spec:§6.2, §10 (rev 3.83), #85 |
| TC-IMP-74 | this reference §10.1 / A record hidden in a code block | contract | unit | a `## worklog` section carrying a genuine `IN-PROGRESS` episode for `S1` and a fenced `DONE` illustration of the same story → `import` → exit 1, and the assertions the exit code cannot make: **no worklog row** and **no story `S1`**, read off the store as the refusal left it. A refusal firing after the append would leave exactly the rows no verb can withdraw | spec:§6.2, §10 (rev 3.83), #85 |
| TC-IMP-75 | this reference §10.1 / A record hidden in a code block | contract | unit | `## tasks` and its table indented four spaces, then the same indented with a tab → `import` → exit 1 on both, the message naming an **indented code block**; the reader's `TrimSpace` treats the two alike, so excluding tabs would leave a hole shaped like the one being closed | spec:§6.2, §10 (rev 3.83), #85 |
| TC-IMP-76 | this reference §10.1 / A record hidden in a code block | contract | unit | the over-detection regression: a lawful table whose cells hold backticks and the word `code`, a table led by one to three spaces, and a corpus whose fence carries no record at all → `import` → all import; the rule is about a line's POSITION in a block, never about its content, and CommonMark's ATX allowance below four spaces is what every existing fixture relies on | spec:§6.2 (rev 3.83) |
| TC-IMP-77 | this reference §10.1 / A record hidden in a code block | contract | unit | a corpus whose fence opens and never closes, a lawful heading and table following it → `import` → refused; everything after an unclosed opening fence is inside the block, and the state machine's termination behaviour is pinned rather than discovered | spec:§6.2 (rev 3.83) |
| TC-IMP-78 | this reference §10.1 / A record hidden in a code block | contract | unit | the close rule in both dimensions: a four-backtick fence holding a three-backtick line, then `## tasks` and a row → refused, the shorter run being content; and a `~~~` fence holding a ```` ``` ```` line → refused likewise. The naive reading — any run of three or more toggling the state — imports both green, which is this defect re-created inside its own repair | spec:§6.2 (rev 3.83) |
| TC-IMP-79 | this reference §10.1 / A record hidden in a code block | contract | unit | a four-space-indented region containing a fence line and then `## tasks` and a row → exit 1, the message naming an **indented code block**: the indent opened first and owns the lines, and the fence line inside it opened nothing | spec:§6.2 (rev 3.83) |
| TC-IMP-80 | this reference §10.1 / A record hidden in a code block | contract | unit | an open fence containing four-space-indented lines and then `## tasks` and a row → exit 1, the message naming a **fenced code block** and not an indented one, the refusal firing at the fence's close rule rather than at a dedent. With TC-IMP-79 this pins the precedence in both directions, so neither an early state exit nor a stuck-open state is discovered after the fact | spec:§6.2 (rev 3.83) |
| TC-IMP-81 | this reference §10.1 / A record hidden in a code block | contract | unit | an offending line of 500 runes → the refusal quotes it clipped at the 40-rune bound with the `…` marker, asserted against an independent oracle rather than by calling the function under test, and the payload riding past the bound is absent from the message | spec:§6.2, §11.1 (rev 3.83) |
| TC-IMP-82 | this reference §10.1 / Reader asymmetry × A record hidden in a code block | contract | unit | a JSON corpus whose string value contains ```` ``` ```` and a four-space-indented line → `import` → green, the value surviving verbatim: the rule sits inside the md-table reader, a code block being a construct the JSON reader has no concept of | spec:§6.2 (rev 3.83) |
| TC-IMP-83 | this reference §10.1 / A record hidden in a code block | contract | unit | the accepted false positive, asserted rather than avoided: a corpus whose list continuation carries a table indented four spaces → refused, where it imported at `2 task(s)` before. What is pinned is the refusal's QUALITY — the construct and the line number that point at the single dedent that repairs it | spec:§6.2 (rev 3.83), #85 |
| TC-IMP-84 | this reference §10.1 / The corpus is opened without waiting for a writer | contract | unit | a FIFO with **no writer** → `import --file` → the EXISTING empty-corpus refusal (`{"code":"format"}`, exit 1, "no md-table section was recognized"), and the call returns inside a bound the test enforces with a goroutine and a `select` on `time.After`, no context being plumbed through `runImport`. The bound is **2 s** and not the microseconds the open costs: this row is a hang detector, and a timing assertion would go red on a loaded runner for reasons that have nothing to do with the door. Red against the pre-amendment read by construction — that call never returns | spec:§6.2 (rev 3.96), #84 |
| TC-IMP-85 | this reference §10.1 / The corpus is opened without waiting for a writer | contract | unit | a FIFO whose writer is attached **before** the verb and writes only after a delay → the whole content is read and the corpus imports. This is the row that discriminates the correct implementation from the two wrong ones — a descriptor left non-blocking either returns `EAGAIN` to the caller or, handed to the runtime poller, never wakes — and without it "does not block" could be satisfied by a read that waits for nothing | spec:§6.2 (rev 3.96), #84 |
| TC-IMP-86 | this reference §10.1 / The corpus is opened without waiting for a writer | contract | unit | the sources a kind check would have broken and the refusals that must not move, in three legs: `/dev/fd/<n>` of an in-process `os.Pipe` imports (the process-substitution shape, reached without a shell); a missing path and a directory each still refuse `not-found`, their message compared against an `os.ReadFile` **control** on the same path rather than against a hard-coded string, which is what pins byte-identical error text rather than byte-identical on the day it was written | spec:§6.2 (rev 3.96), #84 |
| TC-IMP-87 | this reference §10.1 / The corpus is opened without waiting for a writer | contract | unit | the behaviour the amendment CREATES, pinned so a later reader does not file it as a bug: a writer that attaches **after** the open → the empty-corpus refusal naming the file, not a wait. The FIFO rows live in a file carrying `//go:build unix` rather than a runtime `GOOS` check — the same mechanism the code under test uses, so the test cannot exist where the code it exercises does not; the `!unix` half is asserted by a cross-compile, no runner for it existing | spec:§6.2 (rev 3.96), #84 |
| TC-IMP-88 | this reference §10.1 / An epic's explicit `created_at` is bounded like every non-derived date | contract | unit | a corpus whose epic carries an explicit `created_at` later than the import moment → `import` → refused `{"code":"future-date"}`, exit 1, the message naming `epics[] row 1`, the bounded slug and the field, in `checkBounds`'s own words so an operator who has met the refusal on a worklog row meets the same sentence here. Red against the pre-amendment importer by construction: that corpus imported at exit 0 and stored the future anchor, which switches R10 trigger (b) off for the epic's whole life | spec:§6.2, §10, §7 R10; #203 |
| TC-IMP-89 | this reference §10.1 / An epic's explicit `created_at` is bounded like every non-derived date | contract | unit | the derived branch's own corpus-supplied input: a CLOSED epic with **no worklog rows** and a `close_sweep` later than the import moment → `import` → refused `future-date`, the message naming the row, the epic and **`close_sweep`** — the field, not `created_at`, because the value the operator must fix is the one the corpus supplied. The check runs before the candidate can win as the anchor; the earliest-worklog candidate is not re-checked, being bounded already where the worklog date is resolved | spec:§6.2, §10; #203 |
| TC-IMP-90 | this reference §10.1 / An epic's explicit `created_at` is bounded like every non-derived date | contract | unit | the accepting half, five legs, because a bound tested only on its refusing side is indistinguishable from a bound that refuses everything: an explicit `created_at` **exactly equal to** the import moment is accepted; an explicit past value normalises and is kept; an epic with no explicit field takes its earliest worklog date; a CLOSED epic with a **past** `close_sweep` and no worklog takes that value; and an epic with neither falls to the import moment. The three derivation legs are the direct check that the new call did not become a second bound on values already bounded | spec:§6.2, §10; #203 |
| TC-IMP-91 | this reference §10.1 / A corpus `close_sweep` is canonicalized at the import door | contract | unit | the reformat leg: a corpus whose CLOSED epic carries `"close_sweep": "2026-01-05T10:20:30Z"` → `import` exits 0 and the column holds `2026-01-05`, the UTC day of the parsed instant, read from the database rather than inferred from the corpus. Red against the pre-amendment importer by construction: it bound the raw corpus field and stored the RFC3339 string verbatim | spec:§6.2, §10, §7 R17; #210 |
| TC-IMP-92 | this reference §10.1 / A corpus `close_sweep` is canonicalized at the import door | contract | unit | the verbatim leg: `"close_sweep": "2026-01-05"` stores `2026-01-05` unchanged. A canonicalizer tested only on the values it rewrites is indistinguishable from one that rewrites everything | spec:§6.2, §10; #210 |
| TC-IMP-93 | this reference §10.1 / A corpus `close_sweep` is canonicalized at the import door | contract | unit | the first both-fields leg, one half of the pair that pins WHERE the resolver lives: a CLOSED epic carrying **both** an explicit `created_at` and an RFC3339 `close_sweep` → exit 0, the column stores `2026-01-05` **and** the corpus's explicit `created_at` is kept as the epic's `created_at`, unchanged. Against a resolver placed in the anchor helper this leg stores the raw string: that branch never runs for a row with an explicit `created_at` | spec:§6.2, §10; #210 |
| TC-IMP-94 | this reference §10.1 / A corpus `close_sweep` is canonicalized at the import door | contract | unit | the second both-fields leg, the refusing half: the same row shape with a garbage `close_sweep` (`swept`) is **refused** `{"code":"date"}`, exit 1, the message naming `close_sweep` and not `created_at`. Against the same misplaced resolver it imports at exit 0. No fixture in the suite exercised this combination before | spec:§6.2, §10; #210 |
| TC-IMP-95 | this reference §10.1 / A corpus `close_sweep` is canonicalized at the import door | contract | unit | the refusal leg: `"close_sweep": "swept"` is refused `{"code":"date"}`, exit 1, the message naming `epics[] row N`, the bounded slug and **`close_sweep`** — the field, not `created_at`, because the value the operator must fix is the one the corpus supplied. Asserted on the message and not only on the code, the way the bounded-message table already asserts its `close_sweep` locator. Green against the pre-amendment importer by construction: that is what `TC-REG-43` asserted | spec:§6.2, §10, §6.1; #210 |
| TC-IMP-96 | this reference §10.1 / A corpus `close_sweep` is canonicalized at the import door | contract | unit | the high year-boundary leg for the guard the shared explicit-date helper gains: `"close_sweep": "9999-12-31T23:00:00-05:00"` — valid RFC3339, UTC year **10000** — is refused `{"code":"date"}`, exit 1, the message naming the row, the bounded slug and `close_sweep`. Red against the pre-amendment tree by construction: it parsed, converted to `10000-01-01T04:00:00Z`, and passed the future bound's **lexical** compare, `'1' < '2'` reading as "not future" | spec:§6.2, §10, §5; #210 |
| TC-IMP-97 | this reference §10.1 / A corpus `close_sweep` is canonicalized at the import door | contract | unit | the low year-boundary leg: `"close_sweep": "0000-01-01T00:30:00+01:00"` — UTC year **-1** — is refused the same way naming `close_sweep`; `'-' < '2'` is the compare that let it through before | spec:§6.2, §10, §5; #210 |
| TC-IMP-98 | this reference §10.1 / A corpus `close_sweep` is canonicalized at the import door | contract | unit | the guard's **second consumer**: a corpus `created_at` of `9999-12-31T23:00:00-05:00` is refused `{"code":"date"}` naming `created_at`, the bound sitting in the helper both corpus date doors share. It records the latent gap `epics-created-at-is-bounded-and-shaped` left when it bounded the range but not the year's width — that value stored as `10000-01-01T04:00:00Z`, which R17 then redded on the next `verify` | spec:§6.2, §10, §5, §7 R17; #210 |
| TC-IMP-99 | this reference §10.1 / A git author date whose UTC year leaves the stored range disqualifies the git leg | contract | unit | the one live writer that could seat a non-canonical `worklog.date` before amendment `the-timestamp-form-is-judged-in-every-column-that-holds-it`: `normalizeGit` re-renders the author date as `t.UTC()`, and `9999-12-31T23:00:00-05:00` — valid RFC3339 — renders `10000-01-01T04:00:00Z`, a year §5's stored form cannot express in four digits. The unit legs assert both ends, `9999-12-31T23:00:00-05:00` and `0000-01-01T00:30:00+01:00`, return an error that is **not** a `*cli.CodedError` — the bound must not smuggle in a §6.1 classification no caller can surface — while the in-range neighbours still normalise, so the bound is not a silent widening. The call-site leg is the one that pins the behaviour: an episode citing a commit forged with that author date, plus an explicit `date`, resolves to the **explicit** one with `source == srcExplicit` and the import still exits 0. It is a DISQUALIFICATION and not a refusal: the leg drops out exactly as an unparseable author date already makes it drop out, and no refusal class, code or token is added | spec:§10, §6.2, §5, §7 R17; #209 |
| TC-IMP-100 | this reference §10.1 / The corpus read is bounded at a stated byte count | contract | unit | the bound, both sides of it, and the proof that it lives in the **read**. The test lowers `corpusSizeCap` for its duration and restores it, so no test allocates 64 MiB to prove an off-by-one. A file of **exactly** `corpusSizeCap` bytes is accepted by `readCorpus` and falls through to the judgements below the read; a file of `corpusSizeCap+1` bytes is refused `{"code":"too-large"}`, exit 1, the message naming the bound in bytes and the bounded path and carrying **no byte of the content** (asserted against a marker the fixture plants). A third leg asserts the read itself — `readCorpusFile` returns exactly `corpusSizeCap` bytes for the first file and exactly `corpusSizeCap+1`, not more, for a file four times the bound — which is what distinguishes a limited read from a check placed after an unbounded one; a fourth runs the whole verb so the refusal is pinned where an operator meets it. Red against the pre-amendment tree by construction: with no refusal to produce, the over-bound legs return the empty-corpus `format` refusal instead | spec:§6.2, §6.1, §11.1; #187 |
| TC-IMP-101 | this reference §10.1 / The corpus read is bounded at a stated byte count | contract | unit | the bound reaches a source with **no declared size**: the same over-bound content delivered through a `/dev/fd/<n>` of an in-process `os.Pipe` — the process-substitution shape, reachable without a shell, the same vehicle `TC-IMP-86` uses — is refused `too-large` exactly as a regular file is. This is the row that discriminates a bounded **read** from a `Stat`-based size cap: a size pre-check passes this leg silently, the source declaring no size. The leg skips itself where `/dev/fd` is absent, the regular-file legs of `TC-IMP-100` still binding there | spec:§6.2, §6.1; #187 |
| TC-IMP-102 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | prose plus a `<!--` block holding `## tasks` and a data row → `import` → exit 1, `{"code":"format"}`, the message naming **an HTML comment**, a **section heading**, the 1-based line and the bounded heading; **no task inserted**, asserted on the serialized store. Red against the pre-amendment reader by measurement, not by construction: the same corpus imported `{"tasks":1}` at exit 0, so a block a renderer prints nothing at all for landed as a backlog item | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-103 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | a lawful `## tasks` section followed by a commented illustration row → `import` → exit 1, the message naming a **pipe row** and its line; **neither** row inserted, the lawful one included, the batch being refused whole. Red by measurement: `{"tasks":2}` at exit 0, both rows landing | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-104 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | the unterminated comment: a `<!--` that never closes, then a lawful heading and table → refused, everything after the opener being inside the block to the end of the file. The state machine's termination is pinned rather than discovered, exactly as `TC-IMP-77` pins the unclosed fence's; the accepted cost — a stray marker swallowing the remainder of a document — is asserted here as behaviour | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-105 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | the closing line is **inside** the block it closes: a comment whose `-->` line is itself a pipe row → refused, the message naming that line and its number. This is the one place a plausible implementation — clearing the state before the line is checked — silently imports a record, and no other corpus in the family shows it | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-106 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | the indentation boundary, both sides: a `<!--` at **three** spaces opens the comment and the refusal names **an HTML comment**; the same marker at **four** spaces opens nothing and the refusal names the **indented code block**, which already refuses the same records under its own name. CommonMark's own threshold, and the reason the comment adds no new door at four spaces | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-107 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | precedence, comment against fence, in three shapes: a `<!--` inside an open fence is inert and the refusal names a **fenced code block**; a fence marker inside an open comment is inert and the refusal names **an HTML comment**; and the green half — a fence that holds a `<!--` and then **closes** leaves no comment open, so the lawful section after it imports. The third is where a wrong precedence turns a lawful corpus into a refusal rather than one refusal into another | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-108 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | precedence, comment against indent, both ways: a `<!--` inside an indented block is inert and the refusal names an **indented code block**; a four-space line inside an open comment is comment text and the refusal names **an HTML comment**. The second half is red on the message against the pre-amendment reader, which named the indented block the author cannot see | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-109 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | the over-detection regression: a closed one-line comment before a lawful section, a multi-line comment carrying no record, a `-->` in prose with no comment open, a `-->` inside a lawful table cell, and a **`<!--` inside** a lawful table cell (`\| a <!-- b \| OPEN \|`) → all import. The rule is about a line's position in a block, never about a string appearing in it; the opener in particular must be the line's **first non-space bytes**, so a marker arriving mid-cell opens nothing, which is what an unanchored substring test would get wrong | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-110 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | the unwithdrawable case through the comment door: a `## worklog` section carrying a genuine `IN-PROGRESS` episode for `S1` and a commented `DONE` illustration of the same story → `import` → exit 1, and the assertions the exit code cannot make — **no worklog row** and **no story `S1`** in the serialized store. Red by measurement: `2 worklog row(s)` at exit 0, the story settling on the illustration as its last episode, and the worklog is append-only | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-111 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | the JSON reader is untouched: a JSON corpus whose string value contains `<!--` and `-->` beside the backticks it already carried → `import` → green, every marker surviving verbatim. The rule sits **inside** the md-table reader, an HTML comment being a construct the JSON reader has no concept of, exactly as `TC-IMP-82` states for the code block | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-112 | this reference §10.1 / A record hidden in a code block or an HTML comment | contract | unit | line endings decide nothing, both ways: `TC-IMP-102`'s corpus written with **CRLF** endings refuses with the same message and the same line number as its LF twin, and a lawful CRLF corpus imports green. Lines come from a `\n` split, so every line carries a trailing `\r` that the opener's prefix test and the closer's substring test cannot see and the recognizers' `TrimSpace` erases — stated once here rather than re-derived by whoever next meets a Windows-authored corpus | spec:§6.2, §10 (rev 3.119); #195 |
| TC-IMP-113 | this reference §10.1 / The corpus read is bounded in time at a stated idle bound | contract | unit | the idle bound at the helper, both directions, over an `os.Pipe` whose write end the test controls. Every leg lowers `corpusReadIdle` to **1 s** — `lowerCorpusCap`'s pattern for the other bound of the same door — so no leg waits the shipped 30 s, and each observes its result inside a **5 s** test-side guard, a hang detector as `TC-IMP-84`'s 2 s bound is and not a timing benchmark; the lowered bound is 1 s and not the ~200 ms the legs strictly need because a tight bound goes red on a loaded runner, doubly so under `-race`. Four legs: (i) a writer that attaches and never writes → `errCorpusStalled`, **no bytes**, and not before the bound could have fired; (ii) a writer that sends **six** chunks each preceded by a **200 ms** pause and then closes → the whole content with a nil error: six gaps at a 5x margin pin that the timer is re-armed on **every** delivery, and the ~1.2 s of elapsed time sits above the same 1 s, so a **total** budget would refuse the leg the idle bound admits — which is what lets it discriminate idle from total; (iii) a writer that sends a partial corpus and then stops → the sentinel again and the bytes already delivered **discarded**, asserted against a marker the fixture plants; (iv) with `corpusSizeCap` lowered too, a writer that delivers `corpusSizeCap+1` bytes and then stops → **no sentinel**, exactly `corpusSizeCap+1` bytes returned, which leaves the over-bound case to `readCorpus`'s existing `too-large` branch and pins the ordering between the two bounds. Legs (i), (iii) and (iv) strand a reader, so each closes the pipe's write end in `t.Cleanup` — in a test the process does not exit after the refusal the way the verb's does. The file carries **no build tag**: the loop is a goroutine and a timer, not a syscall or a poller behaviour, so it is exercised wherever the suite runs. Red against the pre-amendment tree by construction — `readCorpusBytes` does not exist, and the `io.ReadAll` it replaces returns from none of legs (i), (iii) or (iv) | spec:§6.2, §6.1 (rev 3.122); #206 |
| TC-IMP-114 | this reference §10.1 / The corpus read is bounded in time at a stated idle bound | contract | unit | the refusal an operator meets, on a FIFO: a writer attached **before** the verb and never writing → `import --file` → `{"code":"timeout"}`, exit 1, observed inside a 5 s guard with `corpusReadIdle` lowered to 1 s. The corpus is named by its **base name** from the instance's own directory, so §11.1's render bound leaves the path whole and the assertion is about the message rather than about the length of a temporary directory's path; the message must carry that path and `corpusReadIdle.String()`. Red against the pre-amendment tree not as a failure but as a **hang** — this is the shape reproduced live before the amendment was drafted, still running after 15 s with zero bytes on either stream and ended only by `kill -9` — so the proof is a killed transcript and not a green/red flip. The test closes its write end in `t.Cleanup` so the abandoned reader goroutine sees EOF and finishes before the binary exits | spec:§6.2, §6.1 (rev 3.122); #206 |
| TC-IMP-115 | this reference §10.1 / The corpus read is bounded in time at a stated idle bound | contract | unit | the second door, a source with no name: a `/dev/fd/<n>` of an in-process `os.Pipe` whose writer emits a partial md-table corpus and then holds the pipe open → the same `timeout` refusal, the message naming the path and the idle bound and carrying **no byte** of the partial content. This is the process-substitution shape reproduced live, reached without a shell — the vehicle `TC-IMP-86` and `TC-IMP-101` already use — and it is what shows the bound is a property of the **read** and not of FIFOs: it needs no `mkfifo` and no named path, so any generator a shell can spawn reaches it. The leg skips itself where `/dev/fd` is absent, as `TC-IMP-101`'s does, and closes its write end in `t.Cleanup` for the reader it strands | spec:§6.2, §6.1 (rev 3.122); #206 |
| TC-IMP-116 | this reference §10.1 / Re-importing the same corpus | contract | cli | a corpus with a `tasks[]` row imported twice, byte-identical → second `import` → `{"code":"corpus-already-imported"}`, exit 1, the message naming the bounded base name and the earlier import's `at`; the tracker holds exactly one task row and exactly one `corpus:` events row | spec:§6.2, §7; #239 |
| TC-IMP-117 | this reference §10.1 / Re-importing the same corpus | contract | cli | the delta round stays green: a second corpus differing in bytes (one more `tasks[]` row the first corpus did not carry) → `import` → exit 0, its rows inserted, and a second `import` events row present under a **different** `corpus:` entity; the guard is byte identity and not logical similarity | spec:§6.2, §10; #239 |
| TC-IMP-118 | this reference §10.1 / A worklog row that mixes increments with its own cells | contract | cli | a JSON corpus whose **second** worklog row carries one `increments[]` entry **and** a top-level `commits` → `import` → `{"code":"usage"}`, exit 1, the message naming the epic, the story, `worklog row 2` (the 1-based position, asserted against a position it cannot reach by accident) and the offending field; the refused batch writes **nothing** — zero worklog, task and epic rows, the check preceding the split and every write. A second leg carries a top-level `gate` alone and must name `gate` and **not** `commits`, so an author who set one cell is not sent looking for the other. Red against the pre-amendment tree as **exit 0**, which is the silent-drop shape itself. The green control is `TC-IMP-31`'s, not duplicated here: a bundling row with no top-level cells still splits per increment | spec:§6.2, §10.1; #240 |
| TC-IMP-119 | this reference §10.1 / A duplicate key in a JSON corpus | contract | cli | a JSON corpus whose `tasks[0]` row carries `"title"` twice → `import` → `{"code":"format"}`, exit 1, the message naming the bounded key and the object it sat in as `tasks[0]`; the refused corpus writes **nothing** — zero task, epic and worklog rows, the pre-pass preceding the decode and every write. A second leg puts the duplicate two arrays down, in `worklog[0].increments[1]`, where a flat key set would either miss it or fire on the lawful repetitions above it, and asserts that rendered path. Both legs are red against the pre-amendment tree as **exit 0** — the last-wins shape itself and not a different failure. The green half is the same case's other side and is asserted in a third leg: one key name repeated across **sibling** objects (`title` in each of two task rows) and across **nesting levels** (`note` on a task and `note` on an increment) imports green, both task rows and both episodes landing. A malformed corpus keeps exactly one message and it is the decoder's: the pre-pass drops what it found when the document does not tokenise to the close of its top-level value | spec:§6.2, §10.1; #241 |
| TC-IMP-120 | this reference §7 / R8's fingerprint exemption | contract | cli | a tracker holding a `corpus:` events row stays green: `verify` (full and `--fast`) reports no R8 finding, and its dump round-trips through `load`, which runs `DBOnly`; the negative half in the same case: an `import` events row whose entity is `corpus:` plus a non-hex or wrong-length tail is **red** under R8 (the R8 rule half and the load half are unit tests in internal/rules and internal/load; the verify half is the cli txtar) | spec:§7, §8.5; #239 |
| TC-IMP-121 | this reference §10.1 / Every story and every path row gets an import events row | contract | cli | a JSON corpus whose `stories[]` declares a **non-terminal, worklog-less** story (`PLANNED`, say) under an epic that is itself non-terminal and receives no worklog rows → `import` → exit 0, and the tracker holds exactly one `import` events row under entity `epic:SLUG/SID`, detail `import PLANNED`; a second leg materializes a story purely from the worklog (no `stories[]` row) and asserts the same shape with the worklog-derived status | spec:§6.2, §10.1; #238 |
| TC-IMP-122 | this reference §10.1 / Every story and every path row gets an import events row | contract | cli | a JSON corpus's `paths[]` row → `import` → exit 0, and the tracker holds exactly one `import` events row under entity `dictToken(class, scope)`, detail `import <token> -> <root>`; `verify` (full and `--fast`) reports no R8 finding and the dump round-trips through `load` | spec:§6.2, §7, §10.1; #238 |
| TC-IMP-123 | this reference §10.1 / Every story and every path row gets an import events row | contract | cli | a worklog row still gets no events row of its own: after a corpus with tasks, a story, a path row and worklog rows imports, the ordered list of `events` entities is exactly the fingerprint, the tasks, the stories, the path tokens and the qualifying epics — no worklog-shaped entity — and the DB-only rules (R8 included) stay green; `TC-IMP-31`'s and `TC-IMP-116`'s fixtures run unmodified under the same gate | spec:§6.2, §7, §10.1; #238 |
| TC-IMP-124 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | a JSON corpus whose one task carries `artifacts: [{"path": "...", "role": "home"}]` against a registered, existing path → `import` → exit 0, `task_artifacts` holds the row, and `verify` reports no R13 advisory for that task where an unmodified sibling corpus (no `artifacts[]`) still reports one | spec:§6.2, §7 R13; #242 |
| TC-IMP-125 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | an `artifacts[].path` naming an unregistered `(class, scope)`, and a second leg naming a registered root whose file is absent on disk → `import` → `{"code":"not-found"}`, exit 1 in each leg, no row written in either | spec:§6.2; #242 |
| TC-IMP-126 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | an `artifacts[].role` outside §5.8's vocabulary → `import` → `{"code":"constraint"}`, exit 1, the message naming the vocabulary; a second leg puts `duplicates` in `links[].type` → `{"code":"usage"}`, exit 1, distinguishing the two tokens for the two mistakes | spec:§6.2; #242 |
| TC-IMP-127 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | `links[].target` spelled `"tasks[N]"` pointing at a **later** task in the same corpus → `import` → exit 0, `task_links` holds the resolved `(from_task, to_task, type)` pair with the batch's own assigned ids; an out-of-range index → `{"code":"not-found"}`, exit 1 | spec:§6.2; #242 |
| TC-IMP-128 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | `links[].target` spelled `"#N"` against an **already-present** task from a prior import → `import` → exit 0, the cross-batch pair resolved; the same spelling against a nonexistent id → `{"code":"not-found"}`, exit 1 | spec:§6.2; #242 |
| TC-IMP-129 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | an equivalent md-table corpus has no `links`/`artifacts` columns to author at all — `knownColumns` accepts no such heading — so the case is a documentation leg, not a refusal leg: an md-table corpus importing the same task with no link/artifact fields still imports green, and the guide states the exclusion | spec:§6.2, §10; #242 |
| TC-IMP-130 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | `links[].target` spelled `"#N"` where `#N` resolves to a task this same batch inserted (its id is among the batch's own assigned ids) → `import` → `{"code":"usage"}`, exit 1, nothing written, the message naming the `tasks[N]` spelling to use instead | spec:§6.2; #242 |
| TC-IMP-131 | this reference §10.1 / A task's links[] and artifacts[] | contract | cli | one task's `artifacts[]` naming the **same** artifact twice — two entries at one path, under two different roles → `import` → `{"code":"constraint"}`, exit 1, nothing written, the message composed by the door and naming the row, both `artifacts[]` indices and the role the earlier entry claimed, never the driver's `UNIQUE constraint failed: task_artifacts.task, task_artifacts.artifact` (§6.1's composed constraint-refusal rule). `role` is not part of `task_artifacts`' `PRIMARY KEY (task, artifact)`, so the repeat collides under a different role exactly as under the same one; the control leg is what that key permits — one artifact named by **two** tasks, which imports green with both link rows written | spec:§6.1, §6.2; #251 |
| TC-IMP-132 | this reference §10.1 / Git-first date priority takes R5's predicate | contract | unit | worklog episode citing a parentless commit built with `git commit-tree` and pointed at by no ref → `import` → the orphan contributes no date: the row falls to its explicit date (`srcExplicit`), a cell mixing the orphan with a reachable commit dates by the reachable one, a range whose end is the orphan dates by its reachable end, the token is stored verbatim under the **reachable-from-no-ref** warning rather than the "resolves to no commit" one, and a row with no other source is refused `legacy-required` | spec:§6.2, §7 R5; #247, #237 |

### 9.2 TC-LOAD — load (the reference §10.2)

`load` is a whole-database replacement, so the "state" is a dump text and the
"events" are §10.2's seven steps in their stated order: the byte-equal DDL gate
(1), the grammar whitelist (2), the loading posture (3), `meta` validation in
three parts (4), the version stamp and load guard (5), Stage-0 plus the pre-rename
battery (6), and §16's mandated fuzzing (7). Two P3 partitions are used.
**S1, statement shape** at step 2: {conforming `INSERT` into a known table with
the exact column list and literal tokens; a non-`INSERT` statement verb; an
expression or function token inside `VALUES`; an unknown table; a known table
with a wrong column list}. **S2, `meta` content** at step 4: {the schema-v1 five,
well-formed; a required row missing; a row disagreeing with the header; a key
outside the five; a value outside the domain `config set` enforces}. Parts (b)
and (c) of step 4 landed with task **#129**, so each is a `contract` case; the
paired rows that pinned the pre-fix truth — a security posture, the door that
admitted the planted row being what bricked `epic close` and what voided R10's
tamper argument — were re-pointed at that landing under the acceptance wiring's
paired-case clause (docs/v0-refactoring-testing-spec.md §5).
`T-17`, which step 6 carries, is pinned once in §9.3 per P8. `--force`'s own
semantics (the divergence recovery, the persisting-mark exit) belong to E-SIDECAR
and E-DB and are not restated here.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-LOAD-01 | this reference §10 / `load [--force]` × Bypasses | contract | cli | dump whose rows sit in statuses no matrix path reaches from the live DB → `load` → whole DB replaced, no transition trigger fires, exit 0 | spec:§8.3, §8.5 |
| TC-LOAD-02 | this reference §10.2 / step 1 | contract | cli | dump whose DDL block byte-equals the compiled-in canonical DDL for the header's version → parsing proceeds to step 2 | spec:§8.5 |
| TC-LOAD-03 | this reference §10.2 / step 1 | contract | cli | DDL block differing from canonical by one whitespace character → refused; "not 'look valid', byte-equal" | spec:§8.5 |
| TC-LOAD-04 | this reference §10.2 / step 1 | contract | cli | DDL block with a transition trigger's body relaxed → refused, unloadable | spec:§8.5 |
| TC-LOAD-05 | this reference §10.2 / step 1 | contract | cli | DDL block with a CHECK body widened → refused, unloadable | spec:§8.5 |
| TC-LOAD-06 | this reference §10.2 / the dump header's `schema_version` is normative | contract | cli | dump header naming version k with a `meta.schema_version` row naming j≠k → DDL(k)/whitelist(k) are selected before parsing and the disagreement is caught at step 4(a); the `meta` row never steers the parser | spec:§8.1 |
| TC-LOAD-07 | this reference §10.2 / step 2 | contract | unit | `INSERT INTO <known table> (<exact column list>) VALUES (<literal tokens>)` → accepted by the whitelist | spec:§8.5 |
| TC-LOAD-08 | this reference §10.2 / step 2 | contract | cli | a `PRAGMA` statement in the data region → hard refusal, **exit 2** | spec:§8.5 |
| TC-LOAD-09 | this reference §10.2 / step 2 | contract | cli | an `ATTACH` statement in the data region → hard refusal, exit 2 | spec:§8.5 |
| TC-LOAD-10 | this reference §10.2 / step 2 | contract | cli | arithmetic expression `1+1` as a `VALUES` token → hard refusal, exit 2 (no expression grammar at all) | spec:§8.5 |
| TC-LOAD-11 | this reference §10.2 / step 2 | contract | cli | function call or sub-`SELECT` as a `VALUES` token → hard refusal, exit 2 | spec:§8.5 |
| TC-LOAD-12 | this reference §10.2 / step 2 | contract | cli | `INSERT` into a table the schema does not define → hard refusal, exit 2 | spec:§8.5 |
| TC-LOAD-13 | this reference §10.2 / step 2 | contract | cli | known table with the column list reordered, truncated or extended → hard refusal, exit 2 | spec:§8.5 |
| TC-LOAD-14 | this reference §10.2 / step 2 | contract | cli | a non-`INSERT` statement verb (`UPDATE`, `DELETE`, `INSERT OR REPLACE`) in the data region → hard refusal, exit 2 | spec:§8.5 |
| TC-LOAD-15 | this reference §10.2 / step 3 | contract | unit | observe the loading connection → `trusted_schema=OFF`, `cell_size_check=ON`, `mmap_size=0` and the capped `sqlite3_limit` values are in force | spec:§8.5 |
| TC-LOAD-16 | this reference §10.2 / step 4 (a) | contract | cli | dump whose `meta` omits `schema_version` → refused (a missing row passes the grammar whitelist, so the check is explicit) | spec:§8.1, §8.5 |
| TC-LOAD-17 | this reference §10.2 / step 4 (a) | contract | cli | dump whose `meta` omits `events_archived_through` → refused | spec:§8.1, §8.5 |
| TC-LOAD-18 | this reference §10.2 / step 4 (a) | contract | cli | dump whose `meta.schema_version` row disagrees with the header → refused | spec:§8.1, §8.5 |
| TC-LOAD-19 | this reference §10.2 / step 4 (b) | contract | cli | dump seating a twelfth `meta` key `active_verb` → hard refusal naming the key, bounded | spec:§8.5, #129 |
| TC-LOAD-20 | this reference §10.2 / step 4 (b) | char | cli | the same dump on the binary since #129 → the load is refused at step 4 (b), so the `epic close` brick the audit observed — the UNIQUE constraint its own INSERT trips, for the row's lifetime, with no verb able to remove it — is unreachable through the door; re-pinned at that landing, the audit's observation answered | audit:second-pass §2.4, #129 |
| TC-LOAD-21 | this reference §10.2 / step 4 (c) | contract | cli | `idle_days` value outside the domain `config set` enforces → hard refusal naming key and domain | spec:§8.5 (rev 3.65), #129 |
| TC-LOAD-22 | this reference §10.2 / step 4 (c) | contract | cli | `prime_cap` value outside its domain → hard refusal naming key and domain | spec:§8.5 (rev 3.65), #129 |
| TC-LOAD-23 | this reference §10.2 / step 4 (c) | contract | cli | `production_globs` value outside its domain → hard refusal naming key and domain | spec:§8.5 (rev 3.65), #129 |
| TC-LOAD-24 | this reference §10.2 / step 4 (c) | contract | cli | legitimately old dump carrying a pre-canonical spelling of a config value → refusal naming the repair | spec:§8.5 (rev 3.65), #129 |
| TC-LOAD-25 | this reference §10.2 / step 4 (c) | contract | cli | any of the above on the binary since #129 → the value is refused at the door, so a value a loaded database carries is one a verb could have written and R10's tamper argument holds; re-pointed at that landing from the pre-fix truth it pinned | spec:§8.5 (rev 3.65), #129 |
| TC-LOAD-26 | this reference §10.2 / step 5 | contract | cli | successful load → `PRAGMA user_version` and `application_id` are stamped from the `meta.schema_version` row | spec:§8.5 |
| TC-LOAD-27 | this reference §10.2 / step 5 | contract | cli | the verb immediately after a successful load → no migration notice on stderr, no re-migration | spec:§8.5, §8.6 |
| TC-LOAD-28 | this reference §10.2 / step 5 | contract | cli | successful load → the §8.2 load guard is applied to the built database | spec:§8.5, §8.2 |
| TC-LOAD-29 | this reference §10.2 / step 6 | contract | cli | dump whose build fails Stage-0 (`integrity_check` / `foreign_key_check`) → refused; the atomic rename never happens and the incumbent DB is unchanged | spec:§8.5 |
| TC-LOAD-30 | this reference §10.2 / step 6 | contract | cli | dump carrying a boundary forgery R6–R9 catch → refused before the rename | spec:§8.5 |
| TC-LOAD-31 | this reference §10.2 / step 6 | contract | cli | dump carrying a trail-less terminal state R12 catches → refused before the rename | spec:§8.5 |
| TC-LOAD-32 | this reference §10.2 / step 6 | contract | cli | any step-6 refusal → the temp build is discarded and the original database file is byte-identical afterwards | spec:§8.5 |
| TC-LOAD-33 | this reference §10.2 / step 7 | contract | fuzz | seed family **DDL-block mutations** — byte flips inside the canonical block, whitespace insertion and removal, trigger and CHECK body edits, statement reordering, truncation at each statement boundary; seeds step 1's byte-equality boundary | spec:§8.5, §16, adr:0001 |
| TC-LOAD-34 | this reference §10.2 / step 7 | contract | fuzz | seed family **grammar-shape mutations** — statement-verb substitution, expression and function tokens in `VALUES`, unknown and renamed tables, column-list permutation and truncation, quoting/escape and literal-form variants, nesting and length extremes; seeds step 2's whitelist boundary | spec:§8.5, §16 |
| TC-LOAD-35 | this reference §10.2 / step 7 | contract | fuzz | seed family **meta key/value mutations** — keys outside the dump's own closed set (the schema-v4 twelve for a current dump), duplicated and missing required keys, header/row version disagreement, out-of-domain and pre-canonical values for the four config keys, `tracker_branch` among them (rev 122); seeds step 4's three parts | spec:§8.5, §16 |
| TC-LOAD-36 | this reference §10.2 / step 1 — the v2 header digest | contract | unit | a v2 dump whose body was mutated by ONE byte is refused in the door's own hard-refusal class at exit 2, the message naming BOTH digests and the recompute recipe. `load --force` refuses it exactly as plain `load` does: `--force` governs what happens to the destination (§8.3's discard floor) and never what this door accepts, and the destructive path is the one where an accidentally truncated dump costs everything | spec:§8.5, spec:§8.1; #169 |
| TC-LOAD-37 | this reference §10.2 / step 1 — the v2 header digest | contract | unit | the serializer's own output loads, and the digest the header carries is re-derived here from the body rather than read back from the field it is checking — a check that trusted the header would be asserting the writer against itself | spec:§8.1, spec:§8.5; #169 |
| TC-LOAD-38 | this reference §10.2 / step 1 — the v1 header grammar | contract | unit | a v1 dump carries NO digest field and is never asked for one, and loads under `Steps[1]`'s registered grammar — which is what keeps §8.6's own old-dump hydration source loadable, and the reason the check could arrive only with a version | spec:§8.1, spec:§8.5, spec:§8.6; #169 |
| TC-LOAD-39 | this reference §10.2 / step 3 — the loading posture | contract | unit | a dump holding a task that carries its story loads and re-dumps byte-equal, the serializer emitting `stories` ahead of `tasks` so the loader's file-order replay with foreign keys on meets the parent first; a task naming a story the dump does not hold is refused at its own insert, the `tasks` row named. Fail-before: on the tree of 2d426c1 the first leg is refused at the `tasks` row | spec:§8.1, spec:§8.5; #344 |
| TC-LOAD-40 | `E-LOAD / load --force — the discard announcement counts the unsynced rows` | contract | cli | a database holding one task and its events row that the tracked dump lacks (the dump restored from before the write) → `load --force` → exit 0, and stderr carries `discarding 2 local row(s) the tracked dump lacks or holds differently: tasks 1, events 1` | spec:§8.3, `#414` |

### 9.3 TC-MIG — the schema migration (the reference §10 row 3)

The migration is not a verb, so it bypasses nothing at the verb level; what binds
it is the INSERT-firing gates on hydration (serializer PK order; per-epic worklog
`seq` contiguity), then Stage-0 plus the same §8.5 load battery, then the atomic
rename. Hydration has two declared sources — the live DB, or an old dump through
the versioned whitelist. TC-MIG-01..11 were designed while v0 still shipped
schema version 1 against an empty transform registry, so each is driven by a
synthetic DDL(2) plus transform fixture; that is why the vehicle is `unit`
throughout. Since revision 79 the shipped schema version is 2 and `T_1` is a
real compiled-in transform (`internal/load/steps_v1.go`), which is what
TC-MIG-12..15 exercise against §16's frozen corpus under
`test/migration/testdata/`; since revision 93 the shipped version is 3, `T_2`
(`internal/load/steps_v2.go`) joins the chain, and the corpus carries a v1 and a
v2 dump, each with its frozen `expected-v3.sql` — the synthetic fixtures stay because a synthetic
version keeps the machinery's own columns reachable independently of whatever
transform happens to be shipped. The E-DB version-gate matrix (this reference
§7.3.1) and the migration race are covered by their own section and by §11's P2
set, not here. `T-17` — §8.5's battery label naming R6–R9 and R12 against §7's
fast partition, which also admits R4 and R10 — is pinned once, here, for both
producers that carry it.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-MIG-01 | this reference §10 / schema migration (`migrate`, §8.6) × Bypasses | contract | unit | rows in terminal statuses hydrated into the DDL(N) build → no transition matrix is consulted (the hydration path is INSERT-based), rebuild succeeds | spec:§8.5, §8.6 |
| TC-MIG-02 | this reference §10 / schema migration (`migrate`, §8.6) × Can produce | contract | unit | migration from version 1 to a synthetic version 2 → the renamed file is a database at DDL(2) carrying every hydrated row | spec:§8.6 |
| TC-MIG-03 | this reference §10 / schema migration (`migrate`, §8.6) × Compensating control | contract | unit | hydration sourced from the live DB → rows emitted in serializer PK order → the INSERT-firing gates pass | spec:§8.6 |
| TC-MIG-04 | this reference §10 / schema migration (`migrate`, §8.6) × Compensating control | contract | unit | hydration sourced from an old dump through the versioned whitelist (the fresh-clone path where the tracked dump sits below N) → same gates, rebuild succeeds | spec:§8.6 |
| TC-MIG-05 | this reference §10 / schema migration (`migrate`, §8.6) × Compensating control | contract | unit | transform emitting rows out of serializer PK order → the rebuild aborts on the INSERT-firing gate | spec:§8.6 |
| TC-MIG-06 | this reference §10 / schema migration (`migrate`, §8.6) × Compensating control | contract | unit | transform renumbering worklog rows and leaving a gap in one epic's `seq` → rebuild aborts on `worklog_seq_contiguous` | spec:§8.6 |
| TC-MIG-07 | this reference §10 / schema migration (`migrate`, §8.6) × Compensating control | contract | unit | transform splitting one worklog row into two with each epic's `seq` re-emitted contiguously → rebuild passes | spec:§8.6 |
| TC-MIG-08 | this reference §10 / schema migration (`migrate`, §8.6) × Compensating control | contract | unit | hydrated build failing Stage-0 → abort before the atomic rename, the original database untouched | spec:§8.5, §8.6 |
| TC-MIG-09 | this reference §10 / schema migration (`migrate`, §8.6) × Compensating control | contract | unit | hydrated build carrying a boundary forgery R6–R9 catches → abort before the rename | spec:§8.5, §8.6 |
| TC-MIG-10 | this reference §10 / schema migration (`migrate`, §8.6) × Compensating control | contract | unit | hydrated build carrying a trail-less terminal state R12 catches → abort before the rename | spec:§8.5, §8.6 |
| TC-MIG-11 | this reference §10 / schema migration (`migrate`, §8.6) × Compensating control | char | unit | hydrated build carrying both a malformed correction row (R4) and an R10 violation → pin which of the two, if either, the pre-rename battery catches, for the migration and for `load` step 6 alike | T-17 |
| TC-MIG-12 | this reference §10 / schema migration (`migrate`, §8.6) × the §16 golden corpus | contract | cli | each frozen historical dump (v1 and v2) loads under ITS OWN grammar, migrates through the chain, passes full `verify`, and re-serializes **byte-equal to its frozen expected dump at this binary's version** — the expected output being frozen too is what makes the byte-determinism claim checkable rather than self-referential, a test comparing a re-serialization against its own asserting nothing. A second serialization of the same database is the same bytes | spec:§8.6, spec:§16; #232 |
| TC-MIG-13 | this reference §10 / schema migration (`migrate`, §8.6) × transform output order | contract | unit | `T_1` lands the six `adopt.*` rows in `meta`'s **key order** and not appended: the serializer orders that table by `key` and `adopt.binary_channel` sorts ahead of `events_archived_through`, while `meta` carries no INSERT-firing gate — so a naive append does not abort the rebuild, it produces a database whose next dump differs from the golden one for a reason no gate would explain | spec:§8.6; #232, #169 |
| TC-MIG-14 | this reference §10 / schema migration (`migrate`, §8.6) × commutativity | contract | unit | migrating via the live database and via the dump reach the same bytes, and both reach the frozen expected dump — asserted at `events_archived_through = 0`, the only v0 state (D7 revisits). Run per corpus version, the live-database source is materialized from that version's FROZEN DDL plus the frozen dump's own rows, with no transform run before hydration, and the case guards that (the source's `schema_version` row and the absence of what that version's transform introduces — `T_1`'s `adopt.*` rows, `T_2`'s `story_artifacts` table — are asserted): a source built by migrating first would leave both sides of the comparison descended from one transformed corpus | spec:§8.6, spec:§16; #232 |
| TC-MIG-15 | this reference §10 / schema migration (`migrate`, §8.6) × forward-only | contract | unit | the corpus's refusal leg: a header-only dump declaring one version PAST this binary is refused forward-only before any data is read — the parser resolves the version first, so the absent DDL block never gets a say | spec:§8.6, spec:§16 |
| TC-MIG-16 | this reference §10 / schema migration (`migrate`, §8.6) × `T_2` | contract | unit | `T_2` on one row per table: `tasks` gains `story` NULL right after `epic`; `epic_criteria` gains `commits` empty in last position; a story row loses `consumes`/`produces`, a non-empty pair folded into `dod` as `inputs: C; outputs: P` — an empty half omitted with its label, both empty leaving `dod` as it was, a non-empty `dod` keeping its text with the line appended behind ` --- ` — and nothing parsed into `story_artifacts`; a row of the wrong width in any of the three tables, or a non-text `dod`/`consumes`/`produces`, is refused rather than reshaped | spec:§8.6, `#292` |
| TC-MIG-17 | this reference §10 / schema migration (`migrate`, §8.6) × `T_3` | contract | unit | `T_3` appends the `tracker_branch` `meta` row at the empty seed and re-sorts `meta` by key, so the row lands after `schema_version`; the v3 corpus, like v1 and v2, migrates byte-equal to its frozen `expected-v4.sql` (`TC-MIG-12`) and commutes across both sources (`TC-MIG-14`) | spec:§8.6; #494 |


## 10. Regression cases — the adjudicated defects

This section is derived by construction, not by selection: **one case per
adjudicated defect task, none omitted**. The population is the tasks the two
phase-2 divergence audits filed and the coordinator adjudicated — the first
pass's five code bugs plus its minor-wart bundle (#93–#98) and the second
pass's twenty-three (#101–#123), enumerated in `audit:first-pass §2.1`/`§2.3`
and `audit:second-pass §2.1`. Rows are ordered by task id; every row is class
`regression` and asserts the **fixed** contract the adjudication established,
so every one is expected to fail until its task lands. Where a task's note
leaves the fix *shape* open — a ruling, an amendment, or an owner call still
owed — the case asserts the defect's **absence** (the observable that was
wrong no longer occurs) and names whose decision fixes the rest; it never
invents a contract the note does not state. #98 is a bundle task and carries
one checklist case over its ten items, cited to `#98` as a whole.

One row joins that population from outside it, and is named here so the
derivation rule above stays readable: **#163**, filed by the hardening run
and adjudicated in the residue register (`docs/v0-residue-spec.md` item 8),
carries the class `#98`'s item (7) opened and did not close — the
whitespace-only value at every OTHER free-text flag door. It sits beside
`TC-REG-06` rather than in the entity sections because its subject is the
same surface that row pins, and a whitespace contract split across five
sections is one a reader finds by luck.

Two more join it from outside the population, for the same reason and named
for the same one: **#43** and **#22**, both raised 2026-07-25 and adjudicated
together by two owner rulings user-signed 2026-08-13, the #43 ruling
directing that they be carried as one amendment. They take one row each —
`TC-REG-31` and `TC-REG-32` — because the derivation above is one case per
adjudicated defect task, and a shared row would leave one of the two task ids
untraceable in §13. `TC-REG-31` is a checklist case over its amendment's
obligations, as `TC-REG-06` is over #98's items.

Five more join them on the same ground, each raised outside the two audits
and adjudicated by an owner ruling, and each taking one row for the same
traceability reason: **#31** (`TC-REG-33`, the amendment
`a-status-filter-reaches-the-rows-it-names`), **#172** (`TC-REG-34`, the
amendment `a-given-flag-carries-text`), **#173** (`TC-REG-35`, the amendment
`blank-text-names-its-invisible-set`) and **#38** (`TC-REG-36`, the
amendment `git-mv-needs-a-tracked-file`, raised 2026-07-25 and adjudicated
by an owner ruling user-signed 2026-08-13 — the transport of `paths move
--with-files` inside a repository holding nothing tracked under the root),
and **#188** (`TC-REG-37`, the amendment
`a-parked-filter-names-only-the-statuses-that-can-be-parked`, the fourth
matches-nothing-by-construction filter this verb stops answering and the
one task #31's ruling routed out of its own scope).

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-REG-01 | `#93` — `E-TASK / DUPLICATE × set-status … DUPLICATE --dup-of`; E-TASK invariant (b) | regression | cli | task A DUPLICATE `--dup-of B` → `set-status A DUPLICATE --dup-of C` → exactly one `duplicates` edge (A→C) and `dup_of = C`, `verify` green on R7; re-affirming the **same** target no longer surfaces a raw `UNIQUE constraint failed: task_links…` abort | `#93`, `audit:first-pass §2.1 (C-1)`, `spec:§5.6`, `spec:§7 R7` |
| TC-REG-02 | `#94` — `E-EVENT / §6.5 invariant (b)` (R8); `E-EPIC / BACKLOG × epic activate`, `× epic pause --why`, `× epic dissolve --why` | regression | cli | no such epic slug / no such task id → `epic activate`, `epic pause`, `epic dissolve`, `park`, `unpark` and `config set` each refuse `not-found` at exit 1 with **no** events row written (the RowsAffected sweep, not the one function — except `park`, whose status pre-check reads the row first and speaks the same `not-found`), and `verify` stays R8-green with no later exit-2 death | `#94`, `audit:first-pass §2.1 (E-2)`, `audit:second-pass §2.1`, `spec:§7 R8` |
| TC-REG-03 | `#95` — `E-STORY / §5.3.2 / PLANNED × edit … --title` (epic non-terminal) | regression | cli | story on a non-terminal epic → `edit epic:SLUG/SID --title X --dod Y` → `--title` is not silently dropped; exit 0 never leaves the title unchanged without a word. The amendment `story-titles-are-editable` settles which of the two arms the row left open: the flag is **applied**, alone or beside the other story flags, and the story's `edit` event records `title: old→new` with both operands bounded (the #102 convention). `--title ""` stays the absent-flag sentinel, the usage refusal names `--title` among the flags a story edit takes, and the terminal-epic guard still refuses the whole branch on a CLOSED or DISSOLVED epic | `#95`, `audit:first-pass §2.1 (B-8)`, `spec:§6.2` (rev 3.76) |
| TC-REG-04 | `#96` — `E-TASK / OPEN × set-status … DONE --note` and `× … WONT-DO --note` | regression | cli | OPEN task → `set-status <id> DONE` with no `--note` → exit 1, code `constraint`, and a **composed** message on the topic §6.3 illustrates (the missing closure note); no raw driver CHECK text and no SQLite extended code in `message` | `#96`, `audit:first-pass §2.1 (C-2)`, `spec:§6.2`, `spec:§6.3` |
| TC-REG-05 | `#97` — `this reference §9.1 / totals.triage counts parked NEEDS-TRIAGE tasks`; `§9 / prime` | regression | cli | NEEDS-TRIAGE task, then `park --why R` → `prime --json` → the task is absent from `triage[]` **and** uncounted by `totals.triage` (parked leaves `ready` AND the triage queue), while `totals.parked` counts it | `#97`, `audit:first-pass §2.1 (H-1)`, `spec:§6.2`, `spec:§11.1` |
| TC-REG-06 | `#98` — bundle; the ten surfaces the task names (no single oracle cell) | regression | cli | one checklist case, all ten items: (1) `story start` on an IN-PROGRESS story is not refused by a WIP message naming that same story; (2) `list --status A,B` does not silently match nothing at exit 0; (3) a repeated gate skip-mark does not silently overwrite the recorded moment; (4) `link archive` on an already-archived live `home` refuses readably — the `--force` condition stands (§6.2), the message names the already-archived state instead of advising a re-run that would flip nothing; (5) `r11.go`'s "never fails the run" comment matches the no-git abort path (source check); (6) `load --force` prints its discarding summary only **after** the dump parses; (7) a whitespace-only `--resolution`/`--reason` is refused; (8) the use-`reopen` message uses one reference form throughout; (9) the overlap warning names every overlapping root, not only the first; (10) `normalizeGit`'s unparseable-date error carries no §6.1 refusal class, no caller being able to surface one (unit) | `#98`, `audit:first-pass §2.3`, `audit:second-pass §2.1` |
| TC-REG-07 | `#101` — `this reference §5.1.2 / worklog add --story V-N × CLOSED (by verb) / CLOSED (by import) / DISSOLVED`; `E-WORKLOG / §5.4.1 manual-append refusals` | regression | cli | CLOSED and DISSOLVED epics → `worklog add SLUG --story S1 --state DONE` (no `--corrects`), and on DISSOLVED `worklog add SLUG --story V-1` → each refusal names only routes the terminal-epic guard admits: no `story add`, no story transition, and no self-referential `worklog add --story V-N`; exit 1. Per the landed amendment `terminal-route-clauses-apply` the named set is the V-row plus the correction row on CLOSED (plus `story dissolve` of a non-terminal story where one exists **and** the epic was closed by verb), and the correction row **alone** on DISSOLVED; a non-terminal epic's story-axis clause is asserted unchanged in the same case | `#101`, `audit:second-pass §2.1`, `spec:§6.2` (rev 3.74), `spec:§6.4` |
| TC-REG-08 | `#102` — `E-STORY / §5.3.2 / PLANNED × edit …`; `E-EVENT / §6.5 invariant (c)` | regression | unit | story with a non-empty `dod` → `edit epic:SLUG/SID --dod new` → the `edit` events detail reads `dod: old→new` with **both** operands present and each bounded, as the epic-goal and task paths already emit; status untouched. `--consumes`/`--produces` left this case with their columns in schema v3 (amendment `stories-link-their-artifacts`), being the `usage` refusal `TC-STORY-97` pins | `#102`, `audit:second-pass §2.1`, `spec:§5.9`, `spec:§6.2` |
| TC-REG-09 | `#103` — `E-TASK / OPEN × set-status … DUPLICATE --dup-of`; `this reference §9.1 / JSON renders tasks as "#14"` | regression | cli | canonical task reference → `set-status <id> DUPLICATE --dup-of '#14'` is accepted exactly as `--dup-of 14` (the value reaches `ref.Parse`), and the dup-chain refusal's printed `#NN` is a token the same flag accepts — the round trip closes; a malformed value is a verb-body refusal at exit **1** like every other bad reference, never the flag package's exit 2, and the empty value stays the absent-flag sentinel so the missing-flag refusal still reads it as not given | `#103`, `audit:second-pass §2.1`, `spec:§4`, `spec:§6.1`, `spec:§6.2` |
| TC-REG-10 | `#104` — `E-TASK / DONE × reopen --why`; E-TASK invariant (d) | regression | unit | a terminal task row whose `parked` is non-empty (the branch exercised directly) → `reopen --why R` → an `unpark` events row with detail "auto-cleared by status transition" is appended beside the `reopen` row, mirroring `set-status` | `#104`, `audit:second-pass §2.1`, `spec:§5.5`, `spec:§6.2` |
| TC-REG-11 | `#105` — `this reference §2.2 / invariant 2`; `E-PATH / Creation (paths set, paths move)`; `E-TASK / §5.5.2 × link` | regression | cli | `paths set 'cls<TAB>' work`, `paths move 'cls<LF>@s' work`, `link <id> 'doc:a<DEL>.md' --role evidence` → each refused at write time on the §8.1 set (`0x1F` and `0x7F` refused; `0x20`, `0x7E`, `0x80` and U+2028 stored), exit 1, nothing reaching `path_dictionary`, `artifacts` or `events`, and the tracked dump still parses under the §8.5 grammar | `#105`, `audit:second-pass §2.1`, `spec:§8.1` |
| TC-REG-12 | `#106` — `E-EVENT / §6.5 invariant (b)` (R8 and its three-event exemption) | regression | unit | linked artifact reachable as `doc:./note.md` → `link archive <id> 'doc:./note.md'`, plus `config set idle_days 7` and `paths set research docs/research` → `events.entity` carries the **canonical** token in each case (the cleaned relpath as a §4 reference; the bare key; the bare `CLASS[@SCOPE]`), the value riding in `detail`; R8 resolves every non-exempt row and a lookup by the row's own token retrieves its history | `#106`, `audit:second-pass §2.1`, `spec:§5.9`, `spec:§7 R8` |
| TC-REG-13 | `#107` — `E-EVENT / §6.5 invariant (c)`; `PAIR / fresh × a write verb starts` | regression | unit | an `edit` value whose multi-byte rune straddles the 40-byte edit prefix → the detail is cut at the **preceding rune boundary**; the regenerated `dump.sql` and `STATE.md` are valid UTF-8 (the serializer fixture carrying a `detail` value), and `import`'s identifier refusals bound the same way | `#107`, `audit:second-pass §2.1`, `spec:§8.1`, `spec:§5.9` |
| TC-REG-14 | `#108` — `this reference §9 / preamble` (every verb carries `--json`) | regression | cli | driven off the REGISTRY table, not a verb list: for every registered (verb, subverb) pair → a **successful** run with `--json` writes exactly one JSON document on stdout at exit 0 and nothing beside it; the flag is never accepted and ignored. The per-verb shapes are not asserted here and are not spec rows — #108's amendment states the CLASS rule (keys mirror the text output, empty collections as `[]`, a bare confirmation carries its identifier(s) and the action) and leaves the shapes to the code | `#108`, `audit:second-pass §2.1`, `spec:§6.1` |
| TC-REG-15 | `#109` — `this reference §10.1 / Ordering and materialization`; `§10.1 / Counts line` | regression | cli | md-table corpus whose worklog carries a DONE row with non-empty `commits` for a story the `stories` section omits → `import` materializes that story with the status its worklog rows imply (not the constant PLANNED), `verify` is green on R6, `load` accepts the dump the same import refreshed, and the counts line reports **rows inserted** including materialized stories, per the one-sentence clarification the fix lands | `#109`, `audit:second-pass §2.1`, `spec:§6.2`, `spec:§7 R6` |
| TC-REG-16 | `#110` — `this reference §9 / show <ref>` | regression | cli | epic with one linked artifact → `show epic:SLUG` lists it forward as `class[@scope]:relpath (role)`, archived marked `(role, archived)`, ordered class → scope → relpath, and `show epic:SLUG --json` carries an `artifacts` key (empty slice, never nil, when there are none) | `#110`, `audit:second-pass §2.1`, `spec:§6.2` |
| TC-REG-17 | `#111` — `this reference §9 / stale [--since REF] [--quiet]`; `this reference §2` exit-code contract | regression | cli | git not executable in the sandboxed environment → `stale` exits **2** (environment/infrastructure), not 1: nothing was denied and the verb produced no answer; a git process that RAN and rejected a caller-supplied revision (an unborn `HEAD`, an unknown ref) stays exit **1** carrying git's own stderr, the boundary the amendment `external-tool-failure-names-its-class` assigns, and the leading-dash `--since` guard stays exit 2 as a malformed invocation | `#111`, `audit:second-pass §2.1`, `spec:§6.1` |
| TC-REG-18 | `#112` — `this reference §10.1 / Two date bounds, neither computing a date`; `§10.1 / The refusal message distinguishes two causes` (bounded echo) | regression | cli | corpus carrying a long printable task title and a long epic slug → the refusals from `validateTerminal` (epic slug, task title, story epic) and `validateFutureIncrement` (task title) each echo the offending value **bounded** at the 40-rune argv tier and quoted, exactly as `refuseIdentifier` already does, and a test pins the bound. The fixture's identifiers are seeded inside §4's bounds, which the amendment `text-rules-gain-a-bound-and-a-detection-half` put AHEAD of these refusals: the slug is re-seeded past the 40-rune echo bound this row pins and inside the 64-rune one, so the terminal refusal is still the leg reached, and the long-story-id leg is gone — a story id long enough to reach the 40-rune cut is past §4's int64 ceiling by construction, so `validateIdentifiers` refuses it first and TC-IMP-67 pins it at that door instead | `#112`, `audit:second-pass §2.1`, `audit:second-pass §2.4 (4)` |
| TC-REG-19 | `#113` — `this reference §2 / X:check` (`SS-26`); `E-ALINK / Creation (link)` | regression | cli | `link` with an out-of-vocabulary `--role`, a duplicate `(task, artifact)` pair, and a dangling task/artifact FK → all three stay exit 1 with code `constraint`, and all three carry the message shape #113's ruling fixes for this class — applied identically to the four observed shapes (embedded DDL newlines and indentation, the appended extended code, a PRIMARY KEY reported as "UNIQUE constraint failed", an FK text naming neither side) | `#113`, `SS-26`, `audit:second-pass §2.1`, `spec:§6.1` |
| TC-REG-20 | `#114` — `E-EPIC / epic close preconditions (5)` and `(2)` (the list declared beneath §5.1.1) | regression | cli | epic whose only DONE-with-commits witness for a DONE story is a **correction** row, and an epic whose trailing worklog row for a `V-` story is non-terminal → `epic close` decides each per the reconciled text, which amendment `close-conditions-state-their-qualifiers` settles by **keeping both conjuncts and stating them**: condition (5)'s witness is an original row (§5.7's exclusion list gains close rule (5) beside rule (2)) and condition (2)'s domain is the story rows, `V-` rows falling outside it. The condition-(2) half is the live one and rides the `cli` vehicle — the state arrives through `import` on a non-CLOSED epic, and the epic then closes; the condition-(5) half is reachable through **no** door (`story done --commits` is required; neither `import` reader carries a `corrects` cell) and is pinned in the unit suite beside the other unreachable-via-CLI conditions, as this document's §"a case's vehicle is a design assignment" note permits. The blocker list's **content** is asserted, its emission order is not — no document states one | `#114`, `audit:second-pass §2.1`, `spec:§6.4` (rev 3.74), `spec:§5.7` |
| TC-REG-21 | `#115` — `E-TASK / Creation (--note; SS-52)` × `set-status` without `--note` | regression | cli | `create --title T --note N` → `set-status <id> OPEN` with no `--note` → N still exists on the events trail. Amendment `create-notes-reach-the-trail` settles which of the two candidate shapes carries it: the **create** event does (`<title>; note: <N>`), not the transition — §5.9 fixes a `set-status` row's detail as the `--note` text, so a transition logging an earlier verb's note would put a second contract on one field. Asserted over the four unguarded targets — OPEN, NEEDS-TRIAGE, DUPLICATE and the IN-REVIEW self-edge — against the tracked dump, plus the note-less create whose detail stays the bare title | `#115`, `audit:second-pass §2.1`, `spec:§6.2` (rev 3.74), `spec:§5.9` |
| TC-REG-22 | `#116` — `E-WORKLOG / §5.4.1 manual-append refusals`; `this reference §5.1.2 / worklog add --story V-N × CLOSED (by verb)` | regression | cli | CLOSED epic → `worklog add SLUG --story V-abc --state DONE` and `--story V-` → refused at exit 1 on R4's `V-[0-9]+` shape with no row appended, while `--story V-1` is still accepted; `verify --fast` and the commit gate stay green (the table being append-only, no row may be admitted that R4 then flags) | `#116`, `audit:second-pass §2.1`, `spec:§7 R4`, `spec:§5.7` |
| TC-REG-23 | `#117` — `this reference §10.1 / Commit-cell handling` | regression | cli | corpus with (a) a non-DONE row whose commit cell is a placeholder token and (b) a DONE row whose cell is a bare `legacy:` → the discarded cell text is at least warned on stderr as the unresolvable-sha case is, and the `legacy:` value stored is never the bare prefix (the empty reason defaulted, as the placeholder branch already does), so R5's skip-by-name does not hide an unexplained prefix; the DONE-only narrowing holds only as far as #117's §6.2 amendment writes it | `#117`, `audit:second-pass §2.1`, `spec:§6.2` |
| TC-REG-24 | `#118` — `E-PATH / Creation (paths set CLASS[@SCOPE] ROOT)`; `SS-16` | regression | cli | `paths set 'cls@' work`, `paths set 'cls@a:b' work`, and `paths move CLASS <its current root>` → the empty-but-present scope and the colon-inside-scope are refused exactly as the artifact-reference parser refuses them (exit 1, no row written, no event, the seeded default row untouched), and the current-root move behaves the same with and without `--with-files` rather than refusing `exists` on one path and writing a self-referential `X -> X` event on the other; and a re-set of an existing `(class, scope)` is the upsert SS-16's amendment `paths-set-is-the-upsert` settles — it re-roots the row and rewrites `ephemeral`/`note` from the flags as given, with the event recording the re-root `old→new` | `#118`, `audit:second-pass §2.1`, `spec:§5.2`, `spec:§6.2` (rev 3.73) |
| TC-REG-25 | `#119` — `E-CRIT / unmet, runnable ('$ ' prefix) × criteria met SEQ --evidence`; `E-EPIC / epic close precondition (3)` | regression | cli | criterion whose entire text is the two characters `$ ` → it is no longer attestable past execution. Amendment `runnable-criteria-name-a-command` takes **both** routes rather than choosing: the classifier's boundary is inclusive, so the shape is runnable (`criteria met` refuses it `runnable`, and condition (3) executes rather than reading `met=1`), **and** `criteria add` refuses it — the bare prefix and the prefix-plus-whitespace alike, under both flag spellings — as a `usage` refusal writing nothing. A row planted through `import`, the door the gate does not stand on, is asserted to be refused `unapproved` by `criteria check` and listed as not approved by `epic close`, while `criteria approve` refuses its text `usage` as `criteria add` does, so the row is never approved and `criteria edit` is its repair (amendment `runnable-criteria-run-only-when-approved-here`); the exit-0 hand-attestation no longer occurs anywhere | `#119`, `audit:second-pass §2.1`, `spec:§5.4` (rev 3.74), `spec:§6.2`, `spec:§6.4` |
| TC-REG-26 | `#120` — `E-CRIT / unmet, attested × criteria met SEQ --evidence` | regression | unit | criterion lookup against a corrupt or busy database → exit **2** in the environment/infrastructure class carrying the driver failure, never the `not-found` refusal; a genuinely absent SEQ still refuses `not-found` at exit 1 | `#120`, `audit:second-pass §2.1`, `spec:§6.1` |
| TC-REG-27 | `#121` — `E-HOOKS / incumbent location, neither chained (or hooksPath unset) × init re-run`; E-HOOKS invariant (b) | regression | cli | host repository whose only incumbent hook is `commit-msg` (then `prepare-commit-msg`, then `pre-push`) → `init` prints the **chaining recipe covering both hooks** and never the `core.hooksPath` takeover command, the takeover printing only where `core.hooksPath` is unset **and** the incumbent hook location is empty; following the printed advice disables no host gate | `#121`, `audit:second-pass §2.1`, `audit:second-pass §2.4 (5)`, `spec:§9` |
| TC-REG-28 | `#122` — `this reference §5.1.2 / criteria check × CLOSED (by verb) / CLOSED (by import) / DISSOLVED` | regression | cli | terminal epic (all three provenances) carrying one runnable criterion → `criteria check SLUG` records **nothing**: no `criteria` events row, no `dump.sql`/`STATE.md`/sidecar regeneration, and it prints that it did not, while still exiting 1 on a failing criterion — unless the owner's ruling on #122 amends the §6.2 sentence instead | `#122`, `audit:second-pass §2.1`, `spec:§6.2`, `spec:§6.4` |
| TC-REG-29 | `#123` — `this reference §10.1 / Date sourcing, per row, best primary source first` | regression | cli | corpus row citing `a..b` where `b` is unresolvable and `a` resolves, and a second row whose range is written newest-to-oldest → the row is dated by the newest **resolvable** cited commit's author date rather than falling through to the explicit date, and a calendar-day (UTC) disagreement warns with both values recorded | `#123`, `audit:second-pass §2.1`, `spec:§6.2` |
| TC-REG-30 | `#163` and `#172` — continues `TC-REG-06` item (7): the free-text flag doors of `E-TASK`, `E-EPIC`, `E-STORY` and `E-CRIT` | regression | cli | a free-text flag value that is whitespace only is refused at exit 1, writing nothing, at every door in the catalog — asserted as TWO classes, because the doors were reached by two different findings and their messages differ. **Class one, the bare-emptiness doors (#163):** `create --title`, `epic create --goal`, `epic pause`/`epic dissolve --why`, `story add --title`, `story done --commits`/`--gate`, `story dissolve --why`, `reopen --why`, `park --why`, `set-status --note` on a DONE/WONT-DO close (the one door written `!= ""`, which the `== ""` sweep did not see and the S9 close round found), `criteria add --text`/`--criterion`, `criteria met --evidence`, and `edit`'s `--title`/`--note`/`--goal`/`--dod` — a `usage` refusal at every flag door and, at `set-status --note`, the `constraint` class its own gate composes; ONE shared trimmed predicate stands at all of them and `--reason`/`--resolution` migrate to it. **Class two, the never-tested doors (#172, amendment `a-given-flag-carries-text`):** `create --note`, `worklog add --note`/`--gate`/`--review`, `story done --review`, `paths set --note`, `rel add --note`, and `set-status --note` on a NON-closing transition, which class one's enumeration excluded because a sweep over an existing spelling could not see a door that tested emptiness not at all — all eight `usage`, all eight carrying their own message shape `<door> <flag> was given but carries no text; omit the flag instead`, these flags being OPTIONAL and a refusal calling an optional flag required being a wrong sentence in the caller's terms. Every case also asserts the tracked `dump.sql`/`STATE.md` pair byte-unchanged across the refusal, the assertion that catches a screen placed after the write. The BOUNDS are asserted in the same case: `config set production_globs '   '` still succeeds, that value being a positional operand and the spec's sanctioned opt-out rather than a flag door, and `worklog add --commits '   '` keeps `checkCommitsShape`'s OWN message naming the three forms, so the two gates cannot be collapsed by a later tidy-up. On `edit` the empty string stays the absent-flag sentinel — a blank value is refused as an overwrite carrying no text, not read as a flag not given. Class two's other half — the negative controls, the ordering at `set-status`, the `rel add` render, the corpus door and the accepted residue — is `TC-REG-34` | `#163`, `#172`, `spec:§6.2`, `spec:§6.1` |
| TC-REG-31 | `#43` — `spec:§6.2 signature conventions` (the epic half, stated nowhere); the twenty-two slug doors of `E-EPIC`, `E-CRIT`, `E-STORY`, `E-WORKLOG` and `E-TASK` | regression | cli | one checklist case over the tolerance the amendment `every-door-takes-the-form-the-tool-prints` lands, all nine items: (1) driven off the REGISTRY table and not a door list, the way `TC-REG-14` is driven off it — for **every** registered door carrying the strip marker, the same invocation with `SLUG` and with `epic:SLUG` produces byte-identical stdout, exit code and resulting dump, and the four `--epic` doors carry the same assertion for `--epic=epic:SLUG` as for `--epic epic:SLUG`, the strip being defined over the parsed value; (2) ONE strip, not a loop — `epic:epic:SLUG` refuses at every door and the refusal quotes what was TYPED, never the `epic:SLUG` residue this amendment makes a valid spelling (asserted on the message, not only on the code); (3) leading and exact case only — `EPIC:SLUG` and `SLUG:epic` are refused, each in its own door's existing class (`usage` at `epic create`, which shape-checks before it writes; `not-found` at the twenty-one resolving doors), the divergence asserted deliberately rather than papered into one class; (4) the combined form is still not a positional — `story ready epic:SLUG/SID` refuses on arity at exit 2, and beside a story id it refuses because the residue carries a `/`; (5) the prefix reaches no column — `stories.epic` holds the bare slug, `events.entity` the unchanged combined form, and the regenerated dump is the one the bare invocation produces (asserted on the dump, not on the verb's echo); (6) the reverse tolerance is ABSENT deliberately — `show`, `log`, `edit` and `link` still refuse a bare slug, `link archive <artifact-ref>` still dispatches on the keyword with an epic named `archive` present, and the reference door's refusal names the prefixed forms; (7) each of the seven story print sites emits `epic:SLUG/SID` and the emitted token is fed to `show` in the same case and accepted — the round trip closing is the contract, not the string; (8) the story transitions' `--json` is unchanged, three split keys, no combined one; (9) the bare token `epic:` is refused `usage` at exit 1 at **every** door, positional and flag alike, never read as an absent flag or a missing argument, and asserted against the dump at the write doors, driven off the same registry walk as item (1) | `#43`, `spec:§6.2`, `spec:§4`, `spec:§6.1` |
| TC-REG-32 | `#22` — `spec:§6.2 / list [--epic SLUG]` and `/ ready [--epic SLUG]`; `E-TASK` read surface | regression | cli | `list --epic` and `ready --epic` over an epic that exists and one that does not: an unknown slug refuses `not-found` at exit 1 with empty stdout, where both flags used to append an equality test with no existence check and answer at exit 0 — indistinguishable from "this epic has no tasks"; a malformed slug takes the SAME refusal, existence being the one rule and no second shape gate standing at these two doors; `epic:<existing>` returns exactly the rows the bare form returns at exit 0; `--epic ""` stays §6.1's absent-flag sentinel and lists everything at exit 0 (the sentinel's negative control); and `--epic epic:` — the value that becomes empty BY the strip — refuses `usage` at exit 1 with empty stdout, the case whose regression is silent, an unrefused `epic:` printing the whole backlog at exit 0 | `#22`, `spec:§6.2`, `spec:§6.1` |
| TC-REG-33 | `#31` — `spec:§6.2 / list [--status S] … [--labels]`; `E-TASK` read surface, the LABEL marker class | regression | cli | `list --status LABEL` with and without `--labels` over a fixture carrying one LABEL row and one ordinary task: without the flag the verb refuses `usage` at exit 1 with empty stdout and a message naming BOTH `--status LABEL` and `--labels` (asserted on the message, a refusal naming neither flag being the failure mode the guard exists to prevent), where it used to append `AND status <> 'LABEL'` ahead of the `--status` equality test and answer the unsatisfiable pair with an empty listing at exit 0; `--status LABEL --labels` returns the marker row at exit 0 and not the ordinary task (the positive control, without which the suite cannot tell this change from one that broke `--status LABEL` outright); the bare `list` and `--labels` alone are unchanged, the first hiding the marker row and the second widening to it without filtering (the negative controls, which `internal/cli/testdata/tasks-read.txtar` pins in the same script); ORDERING is asserted in the same case — `--status LABELS --labels`, a typo inside the vocabulary's neighbourhood, takes the VOCABULARY refusal whose message prints the seven statuses, while `--status LABEL` takes the combination refusal, the two messages differing; `--status ""` stays §6.1's absent-flag sentinel, listing everything at exit 0 with LABEL still hidden; `list --status LABEL --epic no-such-epic` refuses with the LABEL message and never names the epic, the guard standing before the `Read` that opens the database while `checkEpicFilter` runs inside it; and the tracked `dump.sql`/`STATE.md` pair is byte-identical after every refusal, the way `TC-REG-02`'s RowsAffected sweep asserts it for the `not-found` doors. `TC-REG-32` (#22's `--epic` row) and `TC-REG-06` item (2) (#98's vocabulary row) share this verb and none of this row's clauses, and are NOT rewritten | `#31`, `spec:§6.2`, `spec:§6.1` |
| TC-REG-34 | `#172` — `spec:§6.2` signature-conventions preamble, the given-but-blank half of §6.1's flag-presence rule; `E-TASK` invariant (c) and its accepted residue | regression | cli | the half `TC-REG-30` does not carry, for the seven doors that tested emptiness NOT AT ALL plus the corpus door the ruling sends with them. NEGATIVE CONTROLS, which are what keep this change from turning seven optional flags into required ones: each door with the flag OMITTED writes at exit 0; each with the flag carrying REAL text writes at exit 0 and stores the value VERBATIM, leading and trailing whitespace included (`blankText` decides admission, it never edits); and `--note ""`, the explicit empty string, behaves exactly as omission does, §6.1's absent-flag sentinel being untouched by this amendment. ORDERING at `set-status`: `#N DONE --note '   '` and `#N WONT-DO --note '   '` take `constraint` with the closing-note message — `requireClosingNote` runs FIRST and a `usage` there would mean the new screen overtook it — while every non-closing target takes `usage`, and `#N OPEN` with NO `--note` from IN-REVIEW takes the trigger's `constraint` refusal unchanged, the absent-flag case never reaching the new screen. RENDER at `rel add`, mechanical fix 1, asserted on the detail STRING and not on an exit code, only the string showing it: a note-less add emits `add relates #NN` with no trailing `": "`, where it used to emit a colon followed by invisible bytes, and a real note still emits `add relates #NN: <note>` with the note's own padding intact. CORPUS door: a JSON corpus whose `criteria[]` row carries `"text":"   "` is refused `usage` at exit 1 with nothing inserted, in the message and locator the absent-text shape already takes — `epics[] row N (epic "SLUG") criteria[] row M carries no criterion text; supply "text", or "criterion", the corpus's historical spelling` — and the alias spelling `"criterion":"   "` takes the identical refusal, the two spellings being one field; the locator's indices are asserted on a corpus whose SECOND epic's SECOND criterion is the blank one, proving they are the corpus's 1-based positions and not the loop's; `"text":""` keeps its refusal unchanged in class, message and locator, and `"text":"a real criterion"` still imports at exit 0 — together the assertion that this widened a predicate and did not rewrite a door. RESIDUE, CLOSED at schema v2 (amendment `verify-gains-an-install-partition-and-the-schema-moves-to-2`, task #261): `internal/schema/ddl.sql`'s trigger `tasks_inreview_exit_note` now tests `TRIM(NEW.status_note) = ''`, so a whitespace-only `status_note` written off the verb path is refused exactly as an EMPTY one is; the edit was schema text §8.5 requires to byte-equal the compiled-in canonical DDL and could move only with the first §8.6 schema-version bump, which is where it moved. This row's own assertion flips with it — the gap it kept measurable is the gap that closed, and the case stays here rather than being deleted, so the closure is as measured as the gap was | `#172`, `spec:§6.2`, `spec:§6.1`, `spec:§10` |
| TC-REG-35 | `#173` — `spec:§6.1`'s new text-at-a-flag-door bullet, the enumerated invisible set; the free-text flag doors of `E-TASK`, `E-EPIC`, `E-STORY` and `E-CRIT` that `TC-REG-30` and `TC-REG-34` already enumerate | regression | cli | the class those two rows state for WHITE SPACE, re-asserted for the runes white space does not cover: a flag value that is nothing but INVISIBLE runes is refused at exit 1, writing nothing, and its message is the door's existing one, BYTE-IDENTICAL and naming no rune — the deliberate trade, an operator learning that the value carries no text and not which rune made it so. Every hostile value is built from an ESCAPED literal and never pasted, on `internal/verb/utf8_doors_test.go`'s convention: no tracked file in this repository holds these runes. The set is asserted ONE CASE PER CLASS AND PER NAMED SINGLETON, so a predicate that lost one clause is a failure and not a silent narrowing — the `Cf` class (`U+200B`, `U+200C`, `U+200D`, `U+2060`, `U+FEFF`, `U+00AD`, `U+200E`, `U+202A`, `U+180E`), the C1 controls (`U+0080`, `U+009F`), the variation selectors (`U+FE00`, `U+FE0F`, `U+E0100`, `U+E01EF`), the Hangul fillers (`U+115F`, `U+1160`, `U+3164`, `U+FFA0`) and the blank braille pattern (`U+2800`), each alone and all of them mixed together. THE HALF THAT MATTERS is the negative control, without which this row cannot tell the amendment from one that refused everything: `a` followed by `U+200B`, `U+200B` followed by `a`, `e` followed by the combining acute `U+0301`, an emoji ZWJ sequence, a word carrying an internal `U+200C`, a CJK ideograph, and a Hangul filler beside a real syllable all write at exit 0 and reach the dump VERBATIM, invisible runes included — this rule admits, it never normalizes. Runes deliberately OUTSIDE the set are asserted outside it: the lone combining grapheme joiner `U+034F` and a private-use code point are text, and `U+0000` and `U+007F` are `validateText`'s C0-plus-DEL set and take `control-chars` under their own name, the disjointness that keeps §8.1's ratified gate (R17) unmoved by this amendment. The white-space cases `TC-REG-30` already carries stay green unchanged — the empty string, three spaces, `U+00A0`, `U+2028` — and `U+0085` NEL, the one member of both sets, is asserted blank on either path. THE DOOR half, on `create --title`: exit 1, `{"code":"usage"}`, the message `create requires --title carrying text`, and the derived pair byte-identical after, a refusal that wrote a row not being a refusal. BOUNDS: `config set production_globs` with an invisible-only value is NOT this predicate's business and is not made the sanctioned opt-out either, that opt-out being white space at a positional operand; and no `verify` rule gains a clause, so a tracker already holding an invisible-only value stays green — the residue this amendment deliberately leaves, repaired only by `edit` | `#173`, `spec:§6.1`, `spec:§8.1`, `spec:§7 R17` |
| TC-REG-36 | `#38` — `spec:§6.2 / paths move CLASS[@SCOPE] NEWROOT [--with-files]`, the transport condition; `E-PATH / not stateful in status terms` | regression | cli | `--with-files` inside a git repository with nothing tracked under the root no longer refuses `git` with git's own "source directory is empty" while the directory holds real files: it plain-renames at exit 0, files and row together, `verify` green and the index unchanged — asserted for BOTH states that reach it, the fresh repository before its first `git add` and the gitignored root in a repository with commits, the second being permanent rather than transient. The NEGATIVE CONTROLS are what keep this from being a change that routed every move to `os.Rename`: a root with one tracked file still takes the `git mv` arm and still arrives STAGED (the untracked sibling riding along, unstaged), and a call outside any git repository still plain-renames as it always did. The precondition is not a rescue, and that half is asserted too: a `git mv` made to fail after a truthful precheck (the index locked) still refuses `git` at exit 1 with git's own message and moves nothing, and the same call succeeds once the induced failure is removed — a fallback-on-error shape would have turned a locked index into a green exit. The `--` boundary is asserted at the new call as it is at `git mv`'s (`TC-PATH-55`), the precheck being a second ADR-0001 class-1 site | `#38`, `spec:§6.2`, adr:0001 |
| TC-REG-37 | `#188` — `spec:§6.2 / list [--status S] … [--parked]`; `E-TASK` read surface, the `parked` CHECK's status domain | regression | cli | `list --parked` beside a `--status` no parked task can carry over a fixture holding a parked OPEN task, an unparked OPEN task, a parked NEEDS-TRIAGE task and an unparked one: `--status DONE --parked` refuses `usage` at exit 1 with empty stdout and a message naming `--parked`, the status TYPED and BOTH `OPEN` and `NEEDS-TRIAGE` (asserted on the message and not only on the code, a refusal naming neither the flag nor the domain being the failure mode the guard exists to prevent), in both surfaces — `--json` and the plain form — where it used to append `status = ?` and `parked <> ''` side by side and answer the pair the CHECK makes unsatisfiable with an empty listing at exit 0. THE WHOLE REFUSED SET, one case per status so a predicate that lost a clause is a failure and not a silent narrowing: `IN-REVIEW`, `DONE`, `WONT-DO` and `DUPLICATE` each refuse with `--parked`, and `--status LABEL --labels --parked` refuses too, LABEL not being in the allow-list. THE POSITIVE CONTROLS, without which the suite cannot tell this change from one that broke `--parked` outright: `--status OPEN --parked` returns the parked OPEN row and not the unparked one, and `--status NEEDS-TRIAGE --parked` returns the parked NEEDS-TRIAGE row. THE EMPTY-BUT-LEGAL CONTROL, which is the whole point of an allow-list: over a fixture with NO parked NEEDS-TRIAGE task the same call exits **0** with an empty listing and not a refusal, that emptiness being a real and changeable state of the backlog. Bare `--parked` with no `--status` is untouched and lists every parked task across both statuses, and `--status ""` stays §6.1's absent-flag sentinel and behaves exactly as bare `--parked` does. ORDERING is asserted in the same case — `--status LABELS --parked` takes the VOCABULARY refusal, `--status LABEL --parked` without `--labels` keeps #31's LABEL refusal, and `--status LABEL --labels --parked` takes the parked one, the three messages differing; `list --status DONE --parked --epic no-such-epic` refuses with the parked message and never names the epic, this guard standing before the `Read` that opens the database while `checkEpicFilter` runs inside it; and the tracked `dump.sql`/`STATE.md` pair is byte-identical after every refusal, the way `TC-REG-33` asserts it for #31's guard. THE ALLOW-LIST IS TIED TO THE DDL by a unit case that reads the compiled-in `ddl.sql`, extracts the status literals of `CHECK (parked = '' OR status IN ('OPEN','NEEDS-TRIAGE'))` and asserts that set equals `parkableStatuses` — the constant and the CHECK state one domain in two languages, and a future §5 change that moved one and not the other would otherwise drift unnoticed. `TC-REG-33`, `TC-REG-32` and `TC-REG-06` item (2) share this verb and none of this row's clauses, and are NOT rewritten; `TC-TASK-183` and `TC-DIM-17`, which pin whether `--parked` restricts or merely includes, stay characterization — this change does not answer that | `#188`, `spec:§6.2`, `spec:§6.1`, `spec:§5` |
| TC-REG-38 | `#182` — `spec:§6.2 / log <ref> [--limit N]`; `E-TASK`, `E-EPIC`, `E-STORY`, `E-ART` read surface | regression | cli | `log` resolves its reference against the OWNING TABLE before it reads the trail, over a fixture holding a task with events, an epic with a story and a linked artifact, and one epic imported from a JSON corpus: all four kinds it accepts — `log '#9999'`, `log epic:ghost`, `log epic:demo/S99` and `log adr:no-such.md` — refuse `not-found` at exit 1 with **empty stdout**, where each used to answer `{"entity":…,"events":[]}` at exit 0. THE MESSAGE IS ASSERTED, not only the code: each refusal is matched against what `show` prints for the SAME reference on the same fixture (`no task #9999`, `no epic "ghost"`, `no story S99 in epic "demo"`, `no artifact adr:no-such.md`) — two doors answering one reference with two different strings being the shape this change exists to remove, which a code-only assertion would not see. BOTH SURFACES per §6.1: the JSON error document under `--json` and the message on stderr with stdout byte-empty without it. THE ZERO-EVENTS POSITIVE CONTROL, which is the whole reason the check reads the owning table and never a count: a corpus carrying one non-terminal epic, no worklog rows and no terminal stories writes no per-epic `import` events row at all (the `import` row of §6.2), so `log epic:ghosttown` exits **0** with `{"entity":"epic:ghosttown","events":[]}` and never `null` — an events-count test would refuse that live epic. It must be an imported fixture: every epic created through `epic create` takes a `create` event immediately, so no live instance exhibits the case. THE REMAINING POSITIVE CONTROLS: `log '#1'`, `log epic:demo`, `log epic:demo/S1`, `log adr:real.md` and `log '#1' --limit 1` each return exactly what they return today. `--limit` is unaffected — `log '#9999' --limit 1` takes the same refusal, the check preceding the query the flag reshapes. ORDERING is contractual: `log 'stab/S1'` keeps `ref.Parse`'s `usage` refusal and never becomes `not-found` and never opens the database. BOUNDING: an over-long epic slug and an over-long artifact token in a refused reference are clipped at 40 runes exactly as `show`'s refusals clip them, so the new door does not become the one place a caller-supplied token reaches a message unbounded; the story id needs no leg, an over-long one not being a valid story id and taking the parser's refusal first. NOTHING IS WRITTEN: both refusals happen inside a `Read`, and the tracked `dump.sql`/`STATE.md` pair is byte-identical after them, the way `TC-REG-02` asserts it for the other `not-found` doors. `TC-EVENT-44`/`-45`/`-46`, `TC-OBS-24`…`-28` and `TC-REG-03` exercise valid references only, share no clause with this row and are NOT rewritten | `#182`, `spec:§6.2`, `spec:§6.1` |
| TC-REG-39 | `#211` — `spec:§6.2 / rel tree <id>`; `E-TLINK` read surface | regression | cli | `rel tree` resolves its id against `tasks` before it reads `task_links`: `rel tree '#9999'` refuses `not-found` at exit 1 with **empty stdout** and the message `show` and `rel add` already print for a task (`no task #9999`, asserted against both of those doors on the same fixture), where it used to answer `{"edges":[],"ref":"#9999"}` at exit 0 — the identical gap `log` had, in the same file, `rel add`'s own endpoint precheck already holding the rule on the write side. BOTH SURFACES, JSON and text, per §6.1. THE POSITIVE CONTROLS: `rel tree '#1'` on a task with a `relates` edge returns it unchanged, and `rel tree '#3'` on an EXISTING task with no edges exits **0** with `{"edges":[],"ref":"#3"}` and an empty text arm — the emptiness this change deliberately preserves and which `TC-TLINK-42` states. ORDERING: `rel tree epic:demo` keeps `taskID`'s `usage` refusal (`"epic:demo" is not a task id`) and never becomes `not-found`. `rel cycles` takes no reference and is untouched; `rel add` and `rel rm` are not touched at all. NOTHING IS WRITTEN: the refusal is inside a `Read` and the tracked `dump.sql`/`STATE.md` pair is byte-identical after it. `TC-TLINK-42`/`-43`/`-44` and `TC-OBS-32`…`-34` exercise valid references and are NOT rewritten | `#211`, `spec:§6.2`, `spec:§6.1` |
| TC-REG-40 | `#193` — `spec:§6.2 / criteria check`; `E-CRIT` write path | regression | unit | the regression half of amendment `the-evidence-sink-normalizes-what-it-captures`: a runnable criterion whose command prints **plain ASCII** and exits non-zero (`printf 'plain ok\n'; exit 1`) stores evidence BYTE-IDENTICAL to what it stored before the change — same verdict, same captured line, same exit code, same `met`. This is the row that keeps the normalizer from being a rewrite of every evidence line: the sink is the IDENTITY on any value the write-time gate already accepts, and only a byte sequence or a rune that gate rejects is replaced. It is asserted at the same door `TC-CRIT-85`…`TC-CRIT-88` exercise, over the SAME assembled value, so a drift that widened the replaced set would fail here and not only in the unit table. `TC-CRIT-27`, `TC-CRIT-29`, `TC-CRIT-37` and `TC-CRIT-38` already assert the pass/fail-plus-timestamp shape and are NOT rewritten; the terminal-epic pair `TC-CRIT-46`/`TC-CRIT-47` covers the `persist=false` branch this change never reaches | `#193`, `spec:§6.2`, `spec:§8.1` |
| TC-REG-41 | `#28` — `spec:§6.2 / park <id> --why`; `E-TASK / §2 X:check` | regression | cli | the first of the three doors amendment `three-doors-compose-the-refusal-the-driver-used-to-print` composes: `park` READS the row before it writes, so a task no non-empty `parked` may sit on is refused by a message the tool composed — the task by `#NN`, its own status, and both parkable statuses joined from `parkableStatuses` — where the caller used to get the driver's echo of the CHECK's own predicate source, naming NO task. The WHOLE refused set is walked, not one member: `IN-REVIEW`, `DONE`, `WONT-DO`, `DUPLICATE` and `LABEL` each refuse at exit 1 with code `constraint`, and the POSITIVE CONTROLS `OPEN` and `NEEDS-TRIAGE` each park at exit 0 — one case per status over the closed seven, so a predicate that lost a clause is a failure and not a silent narrowing. NEGATIVELY: no message carries `CHECK constraint failed`, `constraint failed:`, `(275)` or any `(` immediately preceded by a digit. THE LAYER MOVE IS PINNED AT THE OBSERVABLE: `park` on an id no task carries still refuses `not-found` with the byte-identical `no task #NN`, now spoken by `scanTask` rather than by the #94 RowsAffected sweep, which stays as the backstop — `TC-REG-02` records that exception. The `parked` CHECK is NOT removed and binds every other writer | `#28`, `spec:§6.1`, `spec:§5.5`, `SS-26` |
| TC-REG-42 | `#28` — `spec:§6.2 / set-status <id> LABEL`; `E-TASK / LABEL` | regression | cli | the second door: every `set-status` UPDATE into or out of LABEL is refused by `screenLabelEdge` with a composed message naming the task, both statuses and the fact that the LABEL marker status is entered only at creation — all six edges OUT of LABEL and all six INTO it, exit 1, code `constraint`, and `illegal status transition` absent from every one. THE NEGATIVE CONTROL that separates composing a message from moving an edge: `set-status <label-row> LABEL`, the self-edge the matrix's status-agnostic `OLD.status = NEW.status` clause admits without naming LABEL, is UNCHANGED and stays `TC-TASK-55`'s characterization. ORDERING: `set-status <label-row> DONE` with no `--note` takes the LABEL message and not `requireClosingNote`'s, the screen standing before `screenTransitionNote`; and the screen ABOVE it is untouched, a terminal task asked for OPEN still taking `use-reopen`. `tasks_transition` still names LABEL in no clause and stays the backstop | `#28`, `spec:§6.1`, `spec:§5.5`, `SS-2` |
| TC-REG-43 | `#28` — `spec:§8.4 / import`; `E-TASK`, `E-EPIC`, `E-STORY`, `E-CRIT` write paths | regression | cli | the third door: each of `import`'s five INSERT sites pre-checks the row it is about to write, so the column CHECK no longer speaks for the corpus — it used to echo its whole enum and name NO row, not the index, not the title, not even which of `tasks`, `epics` and `stories` carried the value. Four sites check a status vocabulary (`statusVocabulary`, `epicStatusVocabulary`, `rules.StoryStatuses()` twice) and the fifth, `epic_criteria`, gets the pre-check its own `met = 0 OR evidence <> ''` CHECK asks for, the epic locator threaded into `insertCriteria` so the refusal can name both coordinates. THE ROW IS NAMED: each bad value sits in the SECOND row of its corpus section, so the assertion proves the locator's index is the corpus's own 1-based position and not the loop's — `tasks[] row 2 (task "…")`, `epics[] row 2 (epic "…")`, `stories[] row 2 (story "…"/"…")` and `epics[] row 2 (epic "…") criteria[] row 2`. NOTHING IS WRITTEN: the tracked dump is snapshotted before each refusing import and compared byte for byte after it, and `verify` is `0 violation` afterwards. THE POSITIVE CONTROLS: all seven task statuses, all five epic statuses, all six story statuses and a `met` criterion carrying real evidence still import at exit 0. Exit 1 and code `constraint` are unchanged at every leg, and no message carries driver text. The fifth pre-check on MATERIALIZED stories is a defensive assertion, unreachable by any corpus today because `lastEpisodeStatus` cannot return a non-vocabulary value; it is stated as such and not counted as coverage. The CLOSED positive control's `close_sweep` carried the literal `swept` until amendment `close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store` (spec rev 3.109, **#210**) made that value a refusal at the import door; it is re-dated to the day-only `2026-01-05` so the leg still exits 0, and this row's own subject — the five pre-checks and their locators — is untouched | `#28`, `spec:§6.1`, `spec:§8.4`, `SS-26`, `#210` |
| TC-REG-44 | `#183` — `spec:§11.1` / `show`, `list`, `state`; E-TASK render paths | regression | cli | the mixed-title bidi half, planted THROUGH AN ORDINARY DOOR: `create --title` carrying `U+202E` beside real text is admitted at exit 0, one visible rune making the whole value text, so `blankText` admits it and R17 has nothing to say about it — a lawful row forever. It renders `\u{202E}` escaped at `list`, at `show` and in the tracked `STATE.md`, while the dump carries the stored title VERBATIM. The ordinary door is itself the assertion: a fixture that planted this by crafted dump would leave unproved the fact that makes #183 a defect at all, that the title is LAWFUL | `#183`, `spec:§11.1`, `spec:§6.1` |
| TC-REG-45 | `#198` — `spec:§11.1` / `show`; the class-wide C0 and DEL half | regression | cli | planted through a CRAFTED DUMP loaded by the plain `load` door, on `internal/verify/r17_test.go`'s own fixture precedent: `validateText` refuses C0 and DEL at every live write door, so a crafted dump is the only way to reach the state, exactly as R17's tests do it. A `status_note` carrying `U+001B` and `U+007F` renders `\u{1B}` and `\u{7F}` at `show`, while `show --json` carries the stored bytes unaltered. NEGATIVE CONTROLS: the crafted dump still LOADS at exit 0, and R17's set, predicate, message, severity and partition are unchanged — pinned by that package's own rows, which stay green UNTOUCHED | `#198`, `spec:§11.1`, `spec:§7 R17`, `spec:§8.5` |

| TC-REG-46 | `#180` — `spec:§3.1` / `dump`; the standalone serialization pass | regression | unit | the tear the task measured, driven at a SEAM between two of the pass's table reads rather than probabilistically: a second `OpenWrite` connection attempts a commit at that seam while the pass is inside its read transaction, and it either waits and lands only after the pass's last statement or ends BUSY — never in between. The bytes carry the second assertion: the header's `MAX(tasks.id)` high-water equals the count of `tasks` rows the SAME pass serialized, which is the exact disagreement the note recorded. The seam is an unexported package-level hook, nil in production and set only by an in-package test, so no production surface is added; the negative control is that the same test fails with a pool passed in place of the transaction | `#180`, `spec:§3.1`, `spec:§8.1` |
| TC-REG-47 | `#180` — `spec:§3.1` / `verify`; the rule battery's verdict | regression | unit | the same shape at rule granularity: a seam after R1's LIVE serialization pass — the pass whose tear the task measured — and before the next rule of `stage1`'s full-only slice, with a concurrent `OpenWrite` commit attempted there. The writer waits until the whole battery is over or ends BUSY, so the verdict's two halves describe one instant and never two committed states. The clean tracker's report stays free of red findings in the same run, without which the ordering could hold over a battery that had stopped judging anything. R1's check-2 pass over the rebuilt private database is deliberately NOT in this transaction — `TC-OBS-142` | `#180`, `spec:§3.1`, `spec:§7` |
| TC-REG-48 | `#186` — `spec:§8.3` / `load --force`; the discard announcement's position | regression | cli | the build-stage half of the defect whose parse-stage half is `TC-REG-06`'s item 6: TWO LEGS in one fixture, because the defect is an ordering and only a pair distinguishes "moved" from "deleted". REFUSAL LEG: a tracked dump that parses cleanly but trips a build-stage CHECK — the single `INSERT INTO tasks` row's `status` literal put outside the column's vocabulary, the DDL block left byte-identical so the §8.5 item-1 gate is not what fires — under `load --force` on a live database prints NO `discarding` line and neither degraded variant, exits **2** with code `refused`, and leaves `.selftracked/db.sqlite` byte-identical, size and digest compared before and after. HAPPY LEG: the same fixture restored to the valid dump still prints the announcement, EXACTLY ONE line, which for a database the dump holds row for row is `discarding nothing the tracked dump lacks: every local row is in it`, at exit 0 — without which a fix that simply deleted the announcement would pass. It is also the named evidence for `TC-DB-58`, which no fixture binds by id | `#186`, `#414`, `spec:§8.3`, `spec:§8.4`, `spec:§8.5` |
| TC-REG-49 | `#214` — `spec:§3.1` / `prime`; the divergence verdict's serialization pass | regression | unit | the same shape as `TC-REG-46` one verb over, driven at a SEAM inside `prime` rather than probabilistically. Fixture: §8.4's crash-residue state — the tracked dump byte-equals the database's serialization and only the sidecar is stale — which is the ONE state that reaches the serialization and whose correct verdict is `dump_divergence` **false**; the tracked dump and the sidecar are held static throughout, only the database changes. At the open seam the test reads THROUGH the transaction to take the SHARED lock the pass's first statement would take, launches a second `OpenWrite` connection committing a task row and its event, and asserts the writer has neither landed nor been refused yet; the writer then either waits and lands only after the pass's last statement or ends BUSY — never in between — and the verdict is `false`. NEGATIVE CONTROL, deterministic rather than probabilistic: the same pass over the POOL with the write landing between the header and the first table produces a header high-water of `tasks=1` against two serialized task rows — bytes equalling no committed state — which differ from the tracked dump and would report the divergence the generated pre-commit turns into a non-bypassable abort | `#214`, `spec:§3.1`, `spec:§8.1`, `spec:§8.4` |
| TC-REG-50 | `#214` — `spec:§3.1` / `state`; the `STATE.md` render | regression | unit | the same shape over the render, whose tear is CROSS-SECTION and not count-versus-list: the concurrent write inserts a task row and an event row together, so it moves two of the render's three sections at once — the task queue and the recent-activity window — because a single-section write could not expose a mixture. At the open seam the test primes the lock, snapshots `state.Render` through the transaction, launches the writer and asserts it is still blocked; afterwards the `STATE.md` the verb wrote byte-equals that snapshot and the writer waited or ended BUSY. NEGATIVE CONTROL, deterministic: the same render over the POOL with the write landing before the third section produces bytes matching NEITHER the pre-write render nor the post-write one — the cross-section tear task #2 measured and left unfixed, and the file R1 requires to byte-equal a render `verify` has composed from one instant since #180 | `#214`, `spec:§3.1`, `spec:§6.2`, `spec:§7 R1` |
| TC-REG-51 | `#263` — `spec:§9` / the generated `post-commit`; the untraced-production warning's glob loop | regression | unit | a commit touching a path NESTED under a `meta.production_globs` glob (`internal/sub/y.go` against `internal/**`), message carrying neither `#NN` nor an epic slug → the hook warns. The nesting is the assertion: with pathname expansion left on the loop words, the stored glob is replaced by the entries of a directory that exists, so `case` compares a path against a path and matches only at the depth the expansion happens to reach — which is why `TC-HOOKS-35`'s one-level fixture went green against the defect. NEGATIVE CONTROL in the same case: a commit touching no `production_globs` path stays silent, so suppressing the expansion cannot be mistaken for warning unconditionally. The hook still exits 0 in both legs | `#263`, `spec:§9` |
| TC-REG-52 | `#285` — `spec:§6.1` / `set-status`; a target outside the task-status vocabulary | regression | cli | a positional the closed set does not contain (`BOGUS`, the case typo `open`, the plausible-but-absent `IN-PROGRESS`) → exit 1, code `constraint`, and a message the tool composed: the task by `#NN`, the token given, and the seven statuses — with NONE of `illegal status transition`, `constraint failed:` or `1811`, where the trigger's own text used to ride to the caller verbatim. ORDERING: a LABEL row given `BOGUS` takes this refusal and not `screenLabelEdge`'s, which would otherwise call the row unable to "become BOGUS" as though BOGUS were a status — vocabulary first, combination second. NEGATIVE CONTROL in the same fixture: a matrix-illegal edge between two REAL statuses (DONE → WONT-DO) still prints `illegal status transition DONE -> WONT-DO`, separating "composed a message" from "moved an edge" | `#285`, `spec:§6.1`, `SS-26` |
| TC-REG-53 | `#217` — `spec:§3.1` / a write verb; the pre-write divergence check's regeneration | regression | unit | the same shape as `TC-REG-49` on the write pipeline's own check, driven at a SEAM inside `divergenceCore` rather than probabilistically. Fixture: §8.4's crash-residue state — the tracked dump byte-equals the database's serialization and only the sidecar is stale — which is the ONE state that reaches the regeneration and whose correct verdict is "proceed"; the tracked dump and the sidecar are held static, only the database changes. At the open seam the test reads THROUGH the transaction to take the SHARED lock the pass's first statement would take, launches a second `OpenWrite` connection committing a task row and its event, and asserts that writer has neither landed nor been refused yet; it then either waits and lands only after the pass's last statement or ends BUSY — never in between — and the check returns no refusal. The close is asserted at the same run: when the pass ends the transaction is already unusable, so the SHARED lock is back before the sidecar heal touches the filesystem and before the verb asks `OpenWrite` for the exclusive lock. NEGATIVE CONTROL, deterministic rather than probabilistic and SHARED with `TC-REG-49`: the identical serialization pass over the POOL, on the identical crash-residue fixture, with the write landing between the tasks table and the header produces a header high-water of `tasks=2` against one serialized task row — bytes equalling no committed state — which differ from the tracked dump; only the consequence differs between the two rows, and here it is a `diverged` refusal of a legitimate write rather than a false report | `#217`, `spec:§3.1`, `spec:§8.1`, `spec:§8.4` |
| TC-REG-54 | `#454` — `spec:§6.1`, `spec:§8.4`, `spec:§8.5`, `spec:§8.6` / the repair matrix | regression | cli | for each of the database present, absent, empty and not a SQLite database, crossed with the tracked dump valid, absent, emptied, without its header, cut short, a body line edited and its digest edited: `verify` exits 0 where both are sound and otherwise 1 (a present database beside a damaged dump, or no database) or 2 (an empty or non-SQLite file); while the state is red, every refusal met — `verify`'s and each repair's own — exits 1 or 2 and names a repair (a `strk` command or `git checkout HEAD -- .selftracked/dump.sql`), the first named is taken, and within eight rounds `verify` exits 0; where no usable database is left beside a damaged dump, the walk passes through the restore from git. The divergence recipe is walked from a write verb's exit-1 refusal for an uncommitted and a committed write followed by a checkout, and for an uncommitted write over a damaged dump. A dump header of a newer schema is refused exit 2 naming the upgrade, which no test performs. A refusal naming no repair, or a cycle of refusals naming one another, fails the row | `#454`, `spec:§6.1`, `spec:§8.4`, `spec:§8.5` |


## 11. The sequence suite — the 1-switch escalations

P2 grants consecutive-pair coverage only to the machines where a guard
reads history or a prior event arms a later one; this section is that
reserve, enumerated. Everything not listed here stays at the 0-switch
floor of §§3–9. Two umbrella property rows close the section: the rapid
state-machine model (format authority, recommendation 6) exercises random
verb sequences against the table-backed machines with the transition
matrices as preconditions and a green `verify` as the invariant, which
covers pair orderings this enumeration does not name; the fileborne
machines are excluded from the property model because their events are
filesystem and git acts no in-process action generator can produce
honestly (their pairs are the `cli` rows below). Those two rows —
TC-SW-20 and TC-SW-21 — address the property-testing mechanism over the
reference §3's table-backed machines as a set rather than any single
oracle cell, and carry an `(umbrella)` mark in their `target` after the
`this reference §3` anchor: they are the one declared exception to §1's
cell-address form for the `target` column, and no other row may take it.

| id | target | class | vehicle | case | cites |
|---|---|---|---|---|---|
| TC-SW-01 | E-SIDECAR / matching × external dump edit, then a write verb | contract | cli | commit a good pair → edit tracked `dump.sql` externally → any write verb refuses the divergence; `dump` then regenerates the pair (local-DB-is-good recovery, an operator act) → the next write verb succeeds. The refusal arm admits no exception — the divergence check precedes the transaction — but the succeeding arm has one: `criteria check` on a **terminal** epic succeeds while recording nothing and moving no sidecar (§6.2's "records NOTHING" sentence, amendment `terminal-epics-refuse-reopening-writes`, asserted by TC-REG-28), so the third step is driven by a verb that does record | spec:§8.4, spec:§6.2 |
| TC-SW-02 | E-SIDECAR / divergence refusal message names both directions | contract | cli | same setup as TC-SW-01 → the refusal names both recovery directions and the selecting git test | spec:§8.4 (rev 3.56), #132 |
| TC-SW-03 | E-SIDECAR / absent × write verb, then `init --force` | contract | cli | delete `.selftracked/dump.hash` → a write verb refuses outright (the first pre-comparison arm) → `init --force` regenerates the derived pair and sidecar from the read-only DB → the write verb succeeds | spec:§8.4 (rev 3.56), spec:§9 (rev 3.47) |
| TC-SW-04 | E-SIDECAR / tracked dump absent × write verb | contract | cli | delete tracked `dump.sql` with the sidecar present → the write verb's refusal is the second pre-comparison arm's own message, distinct from TC-SW-03's | spec:§8.4 (rev 3.56) |
| TC-SW-05 | E-SIDECAR / pulled-dump-is-good recovery, then the skip marker | contract | cli | diverged state with a skip marker pending → `load --force` (the pulled-dump-is-good recovery) → the database is rebuilt and the marker is converted into its `gate-skip` events row; plain `load`'s behaviour in this state is pinned by TC-SKIP-10 and TC-PAIR-32, not asserted here | spec:§6.2, §7 R15, §8.4 |
| TC-SW-06 | E-DB / behind × any verb, then the same verb again | contract | cli | open a v(N−1) database → any verb but `migrate` is refused `needs-migration` → `migrate` migrates (stderr `vK→vN`, its stdout line) → `migrate` re-run reports nothing to migrate and prints no notice, and the first verb now runs | spec:§8.6, §11.1 |
| TC-SW-07 | E-DB / negative-marked × verb, then `load --force` | contract | cli | a `-K`-marked database → any verb refuses exit 2, retryable, naming `load --force` → `load --force` rebuilds → the verb succeeds | spec:§8.6 |
| TC-SW-08 | E-DB / the gate's (ii) comparison against the mark | char | unit | a `-K` mark is arithmetically older than N: pin that the gate refuses rather than migrating — the step §8.6 implies and never writes | T-15 |
| TC-SW-09 | E-DB / two `migrate` runs race the migration | contract | prop | two same-machine `migrate` runs on a behind database → the loser blocks on the lock, re-checks `user_version` on its own handle, reports nothing left to migrate without a second migration | spec:§8.6 |
| TC-SW-10 | E-DB / a write verb loses the same race | char | prop | two same-machine verbs, one a write verb, contending on the gate lock with no migration pending — the one interleaving reachable in this build → pin that the loser blocks, re-checks `user_version` on its own handle and proceeds into its own body; the migration-race interleaving itself is unreachable in a shipped binary (one compiled schema version, empty transform registry) and its loser outcomes are pinned at the gate function by TC-DB-31 | SS-55, `audit:second-pass §3` |
| TC-SW-11 | E-SKIP / pending × next write verb | contract | cli | `STRK_SKIP=1 git commit` writes the marker → the next write verb converts it into a `gate-skip` events row and removes the file → `verify` reports nothing pending | spec:§7 R15, §9 |
| TC-SW-12 | E-SKIP / the two traceless bypasses | contract | cli | `git commit -n` (whole chain skipped) and a commit with the binary absent (first-branch exit 0) → no marker, no `gate-skip` event — the absence asserted by events count before/after | spec:§9; the reference §7.5 |
| TC-SW-13 | E-STORY / WIP slot across two stories | contract | cli | `story start` S1 → `story start` S2 refuses `wip` naming S1 → `story done` S1 → `story start` S2 succeeds | spec:§5.7, §6.2 |
| TC-SW-14 | E-STORY / the WIP self-block | char | cli | `story start` S1 → `story start` S1 again → the pre-query does not exclude the target story, so S1 "blocks" its own restart — pinned as observed | audit:first-pass §2.3 (B-2), SS-57 |
| TC-SW-15 | E-EPIC / close, then the post-close write set | contract | cli | `epic close` → `worklog add --story V-1 --state DONE …` succeeds — the V-row door opens exactly at CLOSED; the DISSOLVED side of the same door is pinned by TC-EPIC-122 and TC-WLOG-08, not asserted here | spec:§5.7, §6.2, §6.4 |
| TC-SW-16 | E-EPIC / close provenance scopes the story-dissolve carve-out | contract | cli | an epic arrived CLOSED via `import` (no close-stamp `epic` event) → the provenance-scoped `story dissolve` carve-out reads the discriminator — behaviour differs from a verb-closed epic per the §8 dimension row | spec:§6.4, §7 R16 |
| TC-SW-17 | E-TASK / park, then a status transition | contract | unit | `park` an OPEN task → `set-status IN-REVIEW` → `parked` cleared automatically with its events row | spec:§5.5, §6.2 |
| TC-SW-18 | E-TASK / reopen's auto-unpark emits its event | char | unit | a parked terminal task — a row the `parked` CHECK forbids, so it is planted rather than driven — → `reopen --why R` → an `unpark` events row carrying "auto-cleared by status transition" is appended beside the `reopen` row, the same observable `set-status`'s auto-unpark produces. Re-pinned when #104 landed; the silent clearing this row pinned before — `parked` emptied with no `unpark` row — is the closed gap, and the contract half is TC-REG-10 | audit:second-pass §2.1; #104 |
| TC-SW-19 | this reference §10 / re-import into a carrying instance | char | cli | `import` a corpus → `import` a corpus supplying worklog rows for the same epic again → the second import is refused `worklog-exists` and appends nothing, so the epic's seq high-water is the one the first import left. Re-pinned when #130 landed; the silent duplication this row pinned before — every row appended a second time, contiguous and `verify`-green — is the closed gap, and the contract half is TC-EVENT-39 (#130 is an amendment-routed task and has no §10 regression row) | audit:second-pass; #130 |
| TC-SW-20 | this reference §3 / the table-backed machines (umbrella) | contract | prop | rapid state machine: random verb sequences over epics/stories/tasks/criteria/links with matrix-derived preconditions → after every action the pure-SQL `verify --fast` partition is green and no matrix-illegal state is reachable, and the FULL `verify` exits 0 at the end of every generated sequence. The split cadence is the landed one and is measured rather than assumed: a full run rebuilds the database from the tracked dump (R1 check 2) and shells out to git (R5), which the write pipeline's own per-action dump regeneration makes redundant mid-sequence — the reasoning is recorded at `test/prop/prop_test.go`'s package comment | the reference §3; spec:§5, §7 |
| TC-SW-21 | this reference §3 / the table-backed machines × failure replay (umbrella) | contract | prop | any TC-SW-20 failure shrinks to a minimal action sequence and replays from the persisted failure file | format authority §5 |

## 12. What is deliberately not covered

Every omission below names the pruning rule that makes it deliberate.
An omission this table does not name is a defect in this document, not a
decision.

| Not covered | Rule | Why |
|---|---|---|
| T-3's pipeline (a rowless `meta.events_archived_through` serialized, then refused by `load`) | P8 | the initiating state is unreachable without raw-SQL tampering; the loader-side refusal is covered as TC-LOAD contract cases |
| The withdrawn register entries — SS-23/25/30/34/43/45/54, T-2/5/10/11/12/19/20 | P7, P8 | not live; where a withdrawal ratified an answer, that answer is covered as `contract` cases (e.g. `init --force` at TC-SCAF-17…21, the staging patterns at TC-PAIR-52, the seeding at TC-META rows) |
| Order-sensitive defects deeper than one consecutive pair | P2 | the 1-switch reserve covers the named machines only; TC-SW-20's property model reaches deeper orderings probabilistically, not exhaustively |
| Interactions of three or more orthogonal dimensions beyond the three named 3-wise escalations | P5 | NIST interaction rule; a 4-way-only defect escapes this design |
| The three dimension × status crosses §7 declines to sample: D3 `archived` × status, D4 `ephemeral` × status, D15 `role='home'` × status | P5 | the reference §8's rows for these three dimensions explicitly decline to claim an interaction with the status machine, so there is no contract to assert and no register entry to pin |
| The 24 unsampled dispatcher (rule × verb) pairs; the id / S-id / status positional domains under the `-`-leading rule | P6 | shared rules are proven as rules plus a pairwise sample, never the verb × rule Cartesian |
| The fuzzing campaign over the load parser | P9 | §16's mandate and phase 4's work; this design ships seed families only (TC-LOAD-33/34/35, TC-DISP-43, TC-PATH and TC-META seed rows) |
| Hostile-clone filesystem containment, incl. symlinked-ancestor traversal | P9 | adr:0001 places it out of scope; the two in-scope classes it keeps are covered (TC-ART/TC-PATH git-argument cases, the C0+DEL gate rows) |
| Multi-writer merge, the web UI, doc-lint for prose, the prose/authoring layer, harness configuration beyond the three-branch fallback | P9 | the reference §11's stated v0 non-goals and exclusions |
| Deferred verbs and machinery: `search`, `stats`, `events archive`, `gc`'s sweep and durable-role list, `redact`, `story move`/`split`, priority ordering, MCP, preupdate-hook auto-events, story-level artifact links, the `external` class's indirection | P9 | named deferrals with no v0 state; the two reserved boundaries that do bind v0 are covered (R9's zero boundary, the load high-water guard) |
| `epic reopen` | P9 | not deferred — never (spec:§5, §17); its absence is asserted by TC-EPIC refusal rows rather than covered as a verb |
| The POSIX-sh hook scripts on non-POSIX shells; platform-specific filesystem semantics | P9 | §9 states the hooks are exercised on POSIX runners; nothing platform-conditional is modeled by the reference. One carve-out, named because §16 asks for it by name: the dump's byte equality ACROSS operating systems is covered, at TC-OBS-87…93 — the property is the serializer's, not the platform's, and its cross-runner half is a CI job rather than a `go test` |
| R11's quoted-`#`-in-a-live-string residual | P9 | the reference §7.6.1 states it as an accepted residual; there is no contract to assert |
| Performance and latency; concurrency beyond the stated same-machine migration races | P9 | the reference models neither; SS-55's write-verb race is pinned at the gate function `loserOutcome` (TC-DB-31), the race itself being unreachable in this build, and deeper interleavings are not enumerated |
| The amendment-flow halves of #108, #109, #113, #116, #117 | P9 | their regression rows (§10) assert only the adjudicated halves; the halves awaiting a ruling have no contract yet to assert |
| `criteria check`'s per-command timeout duration | P9 | unstated; TC-CRIT-51 asserts termination-and-failure and no duration |
| `met ∈ {0,1}` enforcement | P9 | no gate is modeled by the reference. Slug kebab-case spelling left this row at revision 25: §7's R17 and §4's bounds give the grammar a stated gate at both the write door and the detection half, covered at TC-EPIC-168 and TC-OBS-96 |
| `sqlite_sequence` deletion semantics beyond the covered SS-17 pin | P7 | the schema declares nothing; SS-17 carries the question |

Register coverage, stated for §14-style honesty: all 52 `SS-n` entries
live when this design closed are cited by at least one case row; of the
14 live `T-n` entries, 13 are pinned and T-3 is the one deliberate
exclusion above. The withdrawn entries are cited by no case as live.
Questions this design met that sit in neither register were not silently
absorbed: they were filed as task #138, whose execution (2026-08-10)
routed them — `SS-60`–`SS-66` now hold the seven that were genuine
silences (filed after this design closed and therefore outside the
52-entry claim; the rows that met each question are the design's own
edit/criteria/create/rel/worklog/config rows, and re-citing them by id
is phase-4 wiring), two dissolved as spec-derivable, one routes as task
#140, and two ride amendment proposals
(docs/research/2026-08-10-138-register-candidates.md).

## 13. Traceability

Counts are computed by `scripts/check-test-design.py` (the S4 gate: the
document exists, is English-only, every case row is six-cell with a
non-empty target and an allowed provenance pattern, and no case id
repeats). Never recount by hand; re-run the script.

As of revision 125: **1969 cases** across 29 section prefixes —
`contract` 1740, `char` 175, `regression` 54, and no `pending` row left.

| Prefix | Cases | Prefix | Cases |
|---|---|---|---|
| TC-EPIC | 179 | TC-SALT | 19 |
| TC-CRIT | 93 | TC-DB | 82 |
| TC-STORY | 123 | TC-SIDE | 55 |
| TC-WLOG | 59 | TC-SKIP | 23 |
| TC-TASK | 218 | TC-HOOKS | 61 |
| TC-TLINK | 46 | TC-SCAF | 67 |
| TC-ART | 57 | TC-PAIR | 58 |
| TC-ALINK | 24 | TC-DISP | 52 |
| TC-PATH | 61 | TC-DIM | 74 |
| TC-META | 65 | TC-OBS | 179 |
| TC-EVENT | 50 | TC-IMP | 132 |
| TC-SEQ | 14 | TC-LOAD | 40 |
| TC-INST | 33 | TC-MIG | 17 |
| TC-REG | 54 | TC-SW | 21 |
| TC-HELP | 13 | | |

The `pending` class is EMPTY as of revision 16: every routed amendment task
it traced to has landed (#132 landed, its five rows now `contract`; #133
landed, its four with them; #129 landed,
its nine rows now `contract`; #128 landed, its twelve now `contract` too;
#126 landed, its four with them; #135's facet (a) landed, TC-IMP-06 with
it; #127
landed, its three now `contract`; #131 landed, its five — the four
`config set` refusals and the canonical-decimal fuzz row — with them; #130
landed, its one, TC-EVENT-39, with them; #134 landed, its one, TC-IMP-46,
with them; the owner design rulings #142 and #146 landed as one R12 code
change, #135's facet (b) row TC-IMP-07 with the first and TC-TASK-153 with
the second).
The `regression` rows trace to #93–#98 and #101–#123, one row per task, plus
every task filed outside the two audits — each named individually, with its
own amendment, in its own row of §10's `TC-REG` table, which is the count.
This sentence does not recount them: a number kept here beside a table that
already states it goes stale at the same rate the table grows, as it did
between revision 22 (thirteen such tasks) and revision 89 (nineteen, per
`TC-REG-14` through `TC-REG-53`) without this sentence tracking any of the
six added after revision 25. Consult §10 directly for the current set.
#172 is the one of those that also REWRITES an existing row: `TC-REG-30`'s enumeration was
exhaustive, so after the landing it named a strictly smaller set than the
code enforces, and a list that is wrong is worse than a list that is
longer. When one of those tasks
lands, its `regression` cases flip from expected-fail to
required-pass, and the flip is the landing's acceptance evidence — phase
4 wires that mechanism.
