# selftracked v0 — residue register and remediation spec

Status: **DRAFT, revision 2** — for the critic round, then the coordinating
agent's refute-by-default adjudication, then the owner's ratification of the
two classes rule 6 of the former critic protocol (retired 2026-08-13; the
same reservation — publication-class findings are the owner's — now stands
in the owner's critic-ledger rules) reserves to the owner (an accepted
deviation from the spec or the plan; any privacy- or security-class finding).
No item in this document has been implemented. It exists because implementing a
finding at the moment it is found spreads unreviewed decisions across a run;
the owner's instruction of 2026-08-11 is that findings are collected here
first, critiqued as a set, and implemented only afterwards. Tracker record:
task **#167**, epic `hardening`. The tasks schema carries no story column,
so the task is not placed under a story; per the task's own note this
document is input to story **S9** (consolidation and close audit, review
tier FULL). Revision 2 applied this critic round's adjudicated corrections —
the ledger's 44 upheld findings — including items 11–15, which the round's
completeness passes restored.

Scope: everything discovered during the `hardening` run (stories S1–S8,
2026-08-10 → 2026-08-11) that is **neither landed nor explicitly accepted**.
A finding fixed inside its own landing, or accepted with a recorded reason,
is not repeated here — those live in the tracker's DONE notes and in the
stories' `review` fields.

Sources consumed: the run's close reviews and landing reports, the audit's
process findings, and tasks **#163**, **#164** and **#166** — and, added by
this round's completeness passes, the oracle's spec-silent and tension
registers (`docs/v0-entity-state-reference.md` §12–§13) and task **#143**.
The first draft named no sources and read neither of the last two, which is
why items 11, 12, 13 and 15 were absent from it by construction rather than
by judgment.

Out of scope, deliberately: the findings of the pre-publication disclosure
audit. They map this project's own exposure surface and stay in the local
untracked digest the owner reads before publishing; §6 records only the
**process** conclusions that bear on the repository's own gates.

## How to read an item

Each item carries: what was found, the **evidence** (a command or a
`file:line` verified when this document was written), why it matters, its
**class**, a **proposed disposition** — a proposal, not a decision — and
**Done when**: the command whose exit status or output proves the item
resolved, or, where no command can, an explicit declaration of the prose-only
case naming what is re-read and by whom. Non-negotiable #3 — "done means a
command exited 0" — is why the field is mandatory and why the prose-only case
is declared rather than left as a silent absence.

Classes: **code** (a defect in shipped behaviour) · **spec** (a sentence the
documents owe) · **process** (a rule or gate that failed to prevent
something) · **owner** (a judgment reserved to the owner) · **residue** (a
gap that may be accepted as stated rather than closed).

The critic round's job is to refute these, not to polish them. An item that
survives refutation is implemented; an item that does not is struck with its
reason recorded here.

---

## 1. Two verbs read like readers and are not

**Found.** An implementer running S8-B ran `criteria check` believing it a
read verb; it appended an events row, which its tail carried into the
tracked dump and `STATE.md`. The S8 close reviewer, working under an
explicitly read-only mandate, ran the property suite's red-proof toggle and
wrote a `rapid` failure artifact into the tracked tree. Two agents, two
different read-only mandates, one day.

**Evidence.** `internal/verb/criteria.go:310` returns an `Event` from
`criteriaCheck`'s write closure on a non-terminal epic (on a terminal epic
the same function returns `errReportOnly` and records nothing — the
report-only carve-out is stated in **R16's rule row under §7**,
`docs/v0-spec.md@429c56f:1395`, and in the spec's revision preamble at
`docs/v0-spec.md@429c56f:71-72`; §6.4's body does not state it).
`internal/verb/state_verb.go:32` — `stateRun` mutates no tracker
row but rewrites the tracked `STATE.md`. Neither fact appears in
`.claude/rules/selftracked.md`, whose only statement on the subject is that
"the read verbs (`list`, `show`, `log`, `prime`) are cheaper" — a sentence
about cost, not about safety.

**Why it matters.** A critic that mutates the artifact under review has
destroyed the property the review exists to establish, and neither agent
noticed until after the fact. The rule file is the one document every fresh
agent reads.

**Class:** process. **Proposed disposition:** state the trap in
`internal/scaffold/templates/claude_rule.md` and copy it to the installed
`.claude/rules/selftracked.md` (the drift gate `scripts/check-installed-copies.sh`
guards the pair, so the template is the side that changes). The sentence
names the two verbs, says what each writes, and lists the verbs that touch
nothing. Source-file citations do not belong in the template — an adopter
installs the binary, not this source tree.

**Open question for the critic:** is a rule sentence sufficient, or should
the read-only contract be mechanical — e.g. a `--dry-run` on `criteria
check`, or an environment flag a critic sets that makes every write verb
refuse? A rule that depends on being read has already failed twice.

**Adjudicated default (the question stays open, the item does not).** The
rule sentence **is** the disposition and lands now, on its own. The
mechanical-enforcement option is routed as a **separate tracker task for the
owner's triage**, and its non-resolution does not block the rule sentence:
an unanswered "should this also be mechanical?" is not a reason to leave the
two verbs undocumented for another run.

**Owner routing (2026-08-11).** The mechanical-enforcement option is now
tracker task **#168**, awaiting the owner's triage, as the adjudicated default
required.

**Done when.** The new rule sentence is present in **both**
`internal/scaffold/templates/claude_rule.md` and the installed
`.claude/rules/selftracked.md` (the same `grep -n` for it finds it in each),
`make gates` exits 0 with its `scripts/check-installed-copies.sh` step passing
on the pair, and the separate mechanical-enforcement task exists in the
tracker for the owner's triage.

## 2. The property suite writes its failure artifacts into the tracked tree

**Found.** `SELFTRACKED_PROP_REDPROOF=1 go test ./test/prop` produces a
`rapid` failure file under `test/prop/testdata/rapid/`. Nothing ignores it.

**Evidence.** `git check-ignore -v test/prop/testdata/rapid/TestX-20260811.fail`
→ no output, exit 1 (not ignored). The toggle is documented as a permanent
part of the suite at `test/prop/prop_test.go:134-149`.

**Why it matters.** The documented way to demonstrate the suite can fail
leaves an untracked artifact in a repository whose working tree is expected
to be clean, and `rapid`'s replay mechanism (TC-SW-21) depends on that file
existing — so it cannot simply be deleted by the test.

**Class:** process. **Proposed disposition:** the **`.gitignore` route**,
**decided at adjudication** — this is a technical implementation detail, not
a judgment reserved to the owner, and it is settled here rather than routed:
`.gitignore` ignores rapid's failure-artifact path under `test/prop/`
(`test/prop/testdata/rapid/`). That satisfies TC-SW-21, whose contract is
that a persisted failure replays — the file keeps existing and rapid keeps
finding it; only git stops seeing it. Directing the artifact elsewhere is
not taken. `test/prop/prop_test.go`'s red-proof documentation says where the
file lands and that it is ignored rather than tracked.

**Done when.** `SELFTRACKED_PROP_REDPROOF=1 go test ./test/prop` is re-run,
`git status --porcelain` then reports no untracked artifact, and
`git check-ignore -v` on the produced path exits 0.

## 3. A stale in-code comment contradicts what landed

**Found.** `internal/verify/verify_test.go:1310` describes the rule-fixture
population as "Stage 0's fk plus every Stage-1 rule except R14, deferred to
S8c". R14 landed: the same file at `:92` says the assertion "(the folded
R14, S8c) now asserts STATE.md byte-equals its render."

**Evidence.** Both lines read when this document was written; they
contradict each other inside one file.

**Why it matters.** Small, but it is the class this project has been burned
by: a comment that describes an earlier world, read later as current fact.

**Class:** code (comment). **Proposed disposition:** correct `:1310` to
describe the landed state.

**Done when.** `grep -n "deferred to S8c" internal/verify/verify_test.go`
returns nothing — the stale phrase is gone — and the corrected comment at
that site agrees with the landed state described at
`internal/verify/verify_test.go:92`.

## 4. `NOTICE` omits test-only dependencies, one of them weak-copyleft

**Found.** S8-A added `pgregory.net/rapid v1.3.0` (MPL-2.0) — the first
weak-copyleft library in the test path. `NOTICE` does not list it, and does
not list the two test-only libraries that predate it.

**Evidence.** `go.mod:16` (`pgregory.net/rapid v1.3.0`), `go.mod:13-14`
(`github.com/rogpeppe/go-internal`, `github.com/stretchr/testify`). `NOTICE`
read in full (26 lines): it lists build-time tools (golangci-lint GPL-3.0,
govulncheck) and runtime dependencies linked into the binary (the four
`modernc.org` libraries), and no test-only library. `scripts/check-pins.sh`
grepped for a licence clause: none — nothing gates this.

**Why it matters.** `NOTICE` already carries a build-time GPL tool *with a
stated reason*, which sets the precedent that non-linked tooling is listed
when the licence warrants a note. rapid is unmodified and not linked into
the released binary, so the omission is defensible — but it is currently
implicit, and the next test-only dependency inherits the same silence.

**Class:** owner **and** process — the split item 7 already demonstrates.
Owner for the licensing-content judgment, which stays reserved to the owner;
process for the ungated check: no script and no gate would catch a future
test-only dependency missing from `NOTICE` (`scripts/check-pins.sh` carries
no licence clause — "nothing gates this", above), which is this document's
own definition of a process defect. **Proposed disposition:** the owner
decides between listing test-only dependencies in `NOTICE` under their own
heading with the not-linked reason stated, and stating once — in `NOTICE`
itself — that test-only dependencies are deliberately not listed and why.
Either closes the silence; the coordinating agent should not pick for the
owner, because the choice is about what this project asserts publicly about
its licensing.

**Owner ruling (2026-08-11).** The blanket-sentence option: NOTICE now states
that test-only dependencies are neither vendored nor linked and are therefore
not listed. The itemized per-dependency listing is declined (nothing gates
NOTICE, so a hand-kept list would rot). Research established zero legal
obligation under any of the three licenses — the binaries link none of the
test-only modules (`go version -m`), and no source is vendored — so the
sentence is voluntary disclosure; the ungated-process half stays recorded
above.

**Done when — the prose-only case, stated rather than left implicit.** No
command confirms this item: nothing reads `NOTICE`, so there is no gate to
exit 0. Done is a **human re-read** of `NOTICE` against `go.mod`'s test-only
dependency list — the owner's chosen wording present, and every test-only
module in `go.mod` either listed under it or covered by the blanket sentence.
The check becomes mechanical only if the process half above is closed by a
gate; until then this item is confirmed by reading, and says so.

## 5. The dump's accepted mutation class owes a spec sentence

**Found.** S8-A's mutation battery classifies 31 byte-level mutations of a
valid dump. One — deleting a whole, internally consistent `task_links` row —
is **accepted** by the load door and produces a different database. It is
pinned as an explicit third expectation kind so a future widening shows as a
diff, and the argument for accepting it is that §8.5's parser validates
grammar and §7's DB-only rules validate internal consistency, so neither has
an external truth against which a removed-but-consistent row is missing; the
controls that do see it are §8.4's sidecar, R1's first check, and the
tracked dump's own git diff.

**Evidence.** The class table in `test/mutation/mutation_test.go`; the
argument is recorded in the S8-A landing commit and in the test's own
comment, and nowhere in `docs/v0-spec.md`.

**Why it matters.** The load door's perimeter is a security boundary the
spec describes at length. A stated boundary with an unstated hole is the
shape this project's own §8.5 exists to avoid.

**Class:** spec. **Proposed disposition:** one sentence in §8.5 naming the
residue and its three watchers, through the amendment flow. Whether the hole
should instead be *closed* is a separate question the critic round should
put: a row-count or checksum in the dump header would close it — and a new
dump-header field is a **schema-version change**, which in this project means
the entire §8.6 versioned-rebuild subsystem for the new version
(`docs/v0-spec.md@db9fe4c:1655`): a compiled-in canonical DDL for it, a loader
whitelist for it, a pure-Go row transform `T_k`, and the migration-gate work
around them — the read-verb escalation out of `query_only`, the EXCLUSIVE
lock, the re-run of the Stage-0 and §8.5 load battery over the rebuilt file,
and the atomic rename. That is one of the largest single obligations the spec
defines; it is the cost of closing the hole, not a caveat trailing a one-line
fix.

**Adjudicated default (precedence between the two halves).** (a) The §8.5
sentence proceeds **unconditionally**, through the amendment flow, whatever
answer (b) receives and whenever it receives it: a stated boundary with an
unstated hole is wrong to leave standing even for a hole that is later
closed, and the sentence costs nothing that closing would waste. (b) —
closing the hole — is a **separate question reserved to the owner**, because
it re-scopes a §8.5 security boundary (and, per the paragraph above, buys a
§8.6 rebuild); its being open does **not** block (a).

**Owner ruling (2026-08-11).** Half (b) is resolved: the hole stays open by
decision. A dump-header row-count/checksum is recorded as a piggyback
candidate riding the first future §8.6 schema-version bump — tracker task
**#169**, parked — because the checksum defends only against accidental
truncation (a hostile author forges it alongside the dump) and alone would
cost the entire §8.6 subsystem. Research traced the two scenarios no watcher
covers automatically (`load --force` recovery and a fresh clone) and both fall
to that accidental-or-hostile split. Half (a)'s §8.5 sentence proceeds through
the amendment flow in S9 as adjudicated.

**Done when.** `grep -n` over `docs/v0-spec.md` finds the new §8.5 sentence
naming the accepted `data-line-dropped` residue (the dropped, internally
consistent `task_links` row) together with its three watchers — §8.4's
sidecar, R1's first check, and the tracked dump's git diff — and that sentence
landed through an accepted amendment under `openspec/changes/`, not as a bare
edit.

## 6. The pre-publication audit run did not close, and its evidence is unconfirmed

**Found.** A pre-publication disclosure audit of the unpushed range was run
on 2026-08-10/11 with the owner's private tooling. Its independent
confirmation stage did not complete, so the run's evidence is **not
machine-confirmed** — and any statement this repository makes about having
been audited before publication must carry that qualifier.

**Evidence.** None inside this tree. The audit's artifacts live outside this
repository by policy, and nothing here can confirm or refute the run's
outcome. This item's factual base is therefore declared **unverifiable from
this repository**; the register states that provenance plainly rather than
pretending to the `file:line` standard the other items meet.

**Why it matters, precisely.** No finding of that audit is machine-confirmed;
its results rest on the reporting units' own word. A publication decision
taken on that basis is taken without the independent check the audit existed
to provide.

**Class:** process, with a security-and-publication dimension: the question
it raises is whether this repository is published on the strength of an
audit whose evidence is not machine-confirmed. **Per rule 6 of the former
critic protocol (retired 2026-08-13; the same reservation —
publication-class findings are the owner's — now stands in the owner's
critic-ledger rules) this item escalates to the owner** — that publication
decision is the
owner's alone, and this register routes the question upward rather than
presupposing the owner already knows it is open.

**Proposed disposition:** none inside this repository — the audit tooling is
the owner's and lives outside this tree. What belongs here is the standing
consequence: **any statement this repository makes about having been audited
before publication must name the run's confirmation status**, or it
overstates. The rule's proposed home is `CONTRIBUTING.md`'s publication
paragraph — the "publishing is a deliberate, separate act" sentence at
`CONTRIBUTING.md:47` — and its adoption is the owner's to ratify, alongside
the rule-6 escalation above. If the owner wants the run closed rather than
caveated, that is a fresh run of the owner's own tooling — work that is not
this repository's.

**Owner ruling (2026-08-11).** The confirmation-status rule is adopted and
landed: `CONTRIBUTING.md`'s publication paragraph now carries it. The
publication decision itself remains held — the owner re-runs the audit in a
fresh session before any push.

**Done when — the prose-only case, and an owner ruling.** No command confirms
this item: the audit's evidence lies outside this tree, so there is nothing
here to exit 0. Done is the owner having ruled on the rule-6 escalation and,
if the confirmation-status rule is adopted, the sentence requiring any
audited-before-publication claim to name the run's confirmation status being
present in `CONTRIBUTING.md`'s publication paragraph — confirmed by reading
it there. A ruling that declines the rule closes the item equally, with the
decision recorded.

## 7. Four of the epic's stories carry no definition of done

**Found.** Stories **S6, S7, S8 and S9** of epic `hardening` have an empty
`dod` field; **S1–S5 each carry substantial DoD text** and are not part of
this gap. The universal form of the claim — *every* story S1–S9 — was
inherited verbatim from task **#166**'s note and repeated here without a
dump read of its own; this register corrects both the note and the item.
The emptiness is also not confined to `dod`: S6–S9's `consumes` and
`produces` are empty in the same rows, where S1–S5 populate all three.
The phase-4 spec obliges the opposite: stories are created with DoDs derived
from its §2, and "the DoD text of each story is owner-visible in the tracker
before its work starts, per the standing rule that the implementing agent
never edits its own stage's scope."

**Evidence.** The story rows read from the tracked dump
(`.selftracked/dump.sql:544-552`, one row per story): the `dod`, `consumes`
and `produces` columns are empty for **S6, S7, S8 and S9**, and all three
are non-empty for S1–S5. Task **#166**, filed 2026-08-11, carries the
original reproduction, which read only S7, S8 and S9 and generalized from
them to "every story (S1..S9)" — the false universal claim this item
inherited.

**Why it matters.** Three DONE stories — **S6, S7 and S8** — were
implemented and closed against the spec's §2/§3 text rather than against a
tracker-visible DoD, and **S9** (PLANNED) has none yet; the other five DONE
stories closed against DoDs recorded in the tracker. The *gate* held
— every close carries gate and review evidence — but the property the rule
protects (scope fixed and visible before the implementer starts) did not.

**Class:** process, with an owner half. **Proposed disposition:** two
separable halves, and the critic round should keep them separate. (a)
Backfill the record for the four stories that lack it. For the **three
closed stories S6–S8** this is documentation after the fact. **S9's own DoD
must not be written by S9's implementer**: the **orchestrating (coordinating)
agent** writes it, derives it from the phase-4 spec §2 story-table row for
S9, and records it in the tracker **before S9's implementation begins** —
writer, source and timing all fixed here so the bar names an alternate hand
rather than leaving a vacancy. (b) Decide whether the spec sentence should be
amended to describe what this epic actually did — that half is the owner's
and must not be self-resolved.

The item also carries the question neither #166 nor its first draft asked:
**when and why did the recording practice stop after S5** — a deliberate
change made at S6 or silent drift? It is routed with the same disposition as
the halves above rather than filed as its own item, and (b) cannot be
answered honestly without it.

**Owner ruling (2026-08-11).** Half (b) is resolved: the phase-4 spec's
sentence stays strict — no amendment softens the pre-registration guarantee.
S6–S8 remain a recorded violation of it; compliance is restored by the
backfill, and future stories get their DoD before work starts, as the sentence
has always required.

**Done when.** The four stories' records are backfilled: the tracked dump's
story rows for **S6, S7 and S8** carry non-empty `dod` (with the
`consumes`/`produces` emptiness either populated in the same pass or routed as
its own recorded question), **S9**'s `dod` is recorded by the orchestrating
agent before S9's implementation begins, and task **#166**'s false universal
sentence — "every story (S1..S9)" — is corrected to name S6–S9.

## 8. Whitespace-only values pass the non-empty check on most flags

**Found.** B6-L7B screened `--reason` and `--resolution` for whitespace-only
values, as its task scoped. The wider class was left: `--why`, `--title`,
`--goal`, `--evidence` and `--commits` still accept a value that is non-empty
by `len()` and empty in meaning. The class is defined mechanically, not by
example: **every free-text flag value read through the verbs' flag doors and
checked today by a bare `== ""` rather than by `strings.TrimSpace(…) == ""`**,
enumerated by grepping those flag-reading sites under `internal/verb/`. The
enumeration rule is itself the scope definition, so completeness is checkable
by re-running the same grep rather than by trusting a hand-written list.

**Evidence.** Task **#163**, filed 2026-08-10, carries the enumeration
instruction; the sites themselves are to be enumerated from the code by
whoever implements it, not from that note.

**Class:** code. **Proposed disposition:** one shared trimmed-non-empty
predicate applied at the flag-reading doors, with the site list derived from
the code. The critic round should ask whether any door legitimately wants a
whitespace-only value — the expected answer was no, and an expected answer is
exactly the kind a critic should try to break.

**The expectation breaks once, and the break bounds the class.** The spec
already sanctions a whitespace-only value: `docs/v0-spec.md@db9fe4c:1242`, the
`config` verb row, states that an empty or whitespace-only `production_globs`
is a **sanctioned opt-out** — it disables the post-commit untraced-production
warning, that key's single consumer, and the silence is then configuration,
not a defect. That value reaches the binary as a positional VALUE of `config
set`, not through a `flag.Parse` flag, so it lies outside this item, whose
class is hereby bounded to the **flag-reading doors** (`flag.Parse`-based
flags) and does not extend to positional operands. The trimmed predicate must
therefore not be carried over to `production_globs`.

**Done when.** The shared trimmed-non-empty predicate exists and is applied at
the flag-reading doors; re-running the item's own enumeration grep — bare
`== ""` checks on free-text flag values under `internal/verb/` — returns only
the sites that intentionally remain (`production_globs`'s sanctioned opt-out
and any door recorded here as deliberately unchanged); and each changed door
has a test that fails on a whitespace-only value.

## 9. The git-argv sweep's remainder

**Found.** Task **#164** commissioned a sweep of every git subprocess site
against ADR-0001's widened class 1. S8-B executed it: thirteen sites
classified, five carrying a non-composed element, every one already
defended, three defenses given tests they lacked. The task is still open
because the sweep also **corrected its own commissioning note** — the note
claimed a `--` terminator at a site where there is none and must be none,
because git reads a pathspec after `--` and the argument there is a
revision.

**Evidence.** `docs/research/2026-08-11-git-argv-sweep.md` carries the table
and the correction; the three new controls live in
`internal/verb/git_argv_test.go`.

**A second remainder from the same sweep: its F4.** The paragraphs above
carry only the sweep's **F1** (the corrected commissioning note). Its **F4**
is open too: `pathroot.Bound` does not refuse an option-shaped
(leading-dash) root, **by design**. `internal/pathroot/pathroot.go:74`
refuses four shapes — absolute, escaping, the bare `.`, and
backslash-bearing — and a leading dash is none of them, so a stored root
**can** begin with `-`, which makes site 5's `--` terminator load-bearing
rather than defensive luxury. The alternative — refuse leading-dash roots at
the door — would be a change to spec §5.2 and travels the amendment flow,
not the fix flow. It is therefore carried as its **own open
amendment-flow question**: the owner decides whether to pursue it, and this
register cannot close it. Evidence: F4 of
`docs/research/2026-08-11-git-argv-sweep.md`.

**Class:** residue. **Proposed disposition:** close #164 against the landed
sweep, and decide whether the "`--` defends paths; revisions are defended by
shape or refusal" rule earned by that correction deserves a sentence in
ADR-0001 beside the class-1 text it qualifies. If it does, the route is named
and is not a bare edit: `docs/decisions/README.md:3` holds an accepted ADR
"immutable once accepted (a reversal is a NEW ADR that supersedes, never an
edit)". That sentence targets **reversals**; a clarifying addition to an
accepted ADR has a sanctioned precedent — commit `3235a0d` edited accepted
ADR-0001 in place under the owner-ratified amendment
`stale-since-guard-is-stated`. So any ADR-0001 sentence travels as an
owner-ratified amendment under `openspec/changes/` (the `3235a0d`
precedent); were it a reversal rather than a clarification, it would travel
as a new superseding ADR instead. Never as an edit made outside either
route.

**Owner ruling (2026-08-11).** Both halves are resolved by owner-accepted
research. No ADR-0001 sentence: the ADR states the trust-boundary scope, not
defense technique, and the sweep document is the rule's durable home — no
realistic misreading of the ADR exists for the sentence to prevent. No §5.2
leading-dash refusal: residual risk is zero today — the single reachable site
is `--`-terminated and pinned by a test with a control proving the terminator
load-bearing. Task #164's close cites the sweep (S9).

**Done when.** Task **#164** is DONE citing
`docs/research/2026-08-11-git-argv-sweep.md` as its evidence, and each of the
two open halves — the ADR-0001 sentence question and the sweep's F4
(leading-dash roots at `pathroot.Bound`) — carries either a recorded owner
ruling or an owning amendment proposal under `openspec/changes/`.

## 10. A commit message misstates a count it can no longer correct

**No action — already recorded.** This item is resolved as it stands: the
correction is recorded verbatim in story **S8**'s worklog `review` field, so
this document's own scope rule — "a finding … accepted with a recorded reason
is not repeated here" — excludes it. It survives in the register only because
it was drafted before that rule was applied to it. Its number and heading are
kept because other items cite item numbers and renumbering would break those
citations. **An implementer should skip this item**; what follows is the
record, not a work order.

**Found.** The S8-A landing commit message says the property suite declares
"23 legal + 14 illegal action kinds". The code declares 24 and 16.

**Evidence.** The S8 close reviewer extracted and deduplicated every `case`
label in `applyLegal` and `applyIllegal` and reported 24 and 16; the
discrepancy exists only in the commit message, which no source comment or
design row repeats.

**Class:** residue. **Disposition: resolved — no action** (as stated in this
item's opening; the line below is the recorded reason, not a pending choice).
Accepted as stated. Correcting it means rewriting a commit, and this project has already learned what a
history rewrite costs — it invalidates signatures and the tracker's own
commit citations. The correction is recorded in story S8's `review` field,
which is where a reader of the tracker meets it.

**Done when.** None — resolved-no-action; the record stands.

## 11. A design row and the load door disagree on a refusal's exit class

**Found.** Task **#143** — OPEN, epic `hardening`, filed 2026-08-10 during S2
and never touched since (its `created_at` and `updated_at` are the same
instant) — records a live design-versus-code contradiction this register
omitted. `docs/v0-test-design.md:1572`'s **TC-META-35** asserts "hard refusal
naming the missing row, exit 1" for a dump whose `meta` lacks
`schema_version`, while `internal/load/verb.go:197-201` maps **every**
`ErrRefused` to exit 2, and §8.5 puts a boundary refusal at exit 2
(`docs/v0-spec.md@2d04ccf:1610`). The spec and the code agree, so the design cell is
the likely defect — exit 1 → exit 2, a design correction rather than a code
change. Apart from **#167**, this register's own task, #143 is the epic's
only non-DONE task, and all three of this round's completeness passes found
it independently.

**Evidence.** `docs/v0-test-design.md:1572` — the TC-META-35 row, `contract`
class, asserting exit 1 and citing `spec:§8.5`. `internal/load/verb.go:197-201`
— `classifyRefusal` returns `&cli.CodedError{… Status: infra}` with
`const infra = 2` for every `ErrRefused`, its comment naming §8.5.
`docs/v0-spec.md@2d04ccf:1610` — §8.5 step 2, "is a hard refusal (exit 2)" — with
`docs/v0-spec.md@2d04ccf:1611-1615`, step 3's explicit required-rows check, which is
the branch TC-META-35 exercises. The task row: `.selftracked/dump.sql:511`.
The neighbouring design row `docs/v0-test-design.md:1574` (TC-META-37) already
asserts **exit 2** for the closed-key-set refusal at the same door, citing the
same section — so the two cells contradict each other inside one table.

**Why it matters.** A §8.5 security-boundary exit class is asserted two
different ways by two normative documents. TC-META-35 is a **contract** row,
so the wrong cell would eventually pin a wrong test.

**Class:** code/design. **Proposed disposition:** adjudicate the cell as S9
work — correct TC-META-35 to exit 2 citing §8.5, and close #143 with that
evidence.

**Done when.** `grep -n "TC-META-35" docs/v0-test-design.md` shows the row
asserting exit 2, and task **#143** is DONE.

## 12. Four oracle open questions were filed during the run and never routed

**Found.** `SS-61`, `SS-62`, `SS-63` and `SS-66` of the oracle's spec-silent
register (`docs/v0-entity-state-reference.md:3479-3484`, §12) were filed
**during** this run — by task **#138**'s candidate sweep, whose DONE note
records "SS-60..SS-66 filed as questions (oracle revision 4)" — and none of
the four has since been answered, withdrawn, or given an owning task. They
were missed by construction: this register's first draft named no sources at
all, and the oracle's SS/T register was not among the inputs it read.

**Evidence.** `docs/v0-entity-state-reference.md:3479` (SS-61 — `criteria add`
given `--text` and `--criterion` with identical values), `:3480` (SS-62 —
which layer refuses a `create --status` value outside the stated domain),
`:3481` (SS-63 — the re-added `(from, type, to)` edge: verb pre-check or
PRIMARY KEY abort), `:3484` (SS-66 — dispatcher-versus-verb order on a
`config set` VALUE that both violates the key's domain and begins with `-`).
None carries a "Withdrawn" marker or a task id, unlike `SS-64` and `SS-65`
between them, which do (`:3482`, `:3483`). Task **#138**'s row:
`.selftracked/dump.sql:506` (DONE). `SS-60`, filed by the same sweep, is
deliberately **not** in this item: its reconciliation is already task **#140**
(`docs/v0-entity-state-reference.md:3478`).

**Why it matters.** Each of the four is a stated-behaviour gap the oracle
itself marks unstated. Leaving them unrouted when the epic closes orphans
them: the sweep that produced them is DONE, so nothing else will come back
for them.

**Class:** process/spec. **Proposed disposition:** route them as S9 work —
either answer each through the adjudication route the run's **#140–#153**
tasks travelled, or file one tracker task carrying all four for post-close
triage. The register's sources sentence gains the oracle register in the same
pass (front matter, above), so the omission cannot recur silently.

**Done when.** Each of the four has an owning tracker task or a recorded
answer in the oracle.

## 13. SS-16's third question — whether `paths set` creates the root — was never answered

**Found.** `docs/v0-entity-state-reference.md:3434` records SS-16 as answered
on two of its three questions and live on the third: whether `paths set`
creates the root directory as `init` does — "which is unanswered and is why a
freshly registered class still turns R2 red". Task **#118** (DONE) landed the
other halves — the `CLASS[@SCOPE]` token-validation defects and the ratified
upsert — and touched directory creation nowhere. The code agrees the gap is
real: `pathsSet` calls no `MkdirAll`, and the file's only `MkdirAll` sits in a
different function. No tracker task names the question.

**Evidence.** `docs/v0-entity-state-reference.md:3434` (the entry, with its
"stays live on the third" clause). `internal/verb/dict.go:211-261` — the whole
of `pathsSet`: token parse, root bound, `--note` validation, one upsert into
`path_dictionary` and its `paths` event, no filesystem call of any kind.
`internal/verb/dict.go:439` — `os.MkdirAll(filepath.Dir(newRoot), dirMode)`,
inside `moveFiles` (`:428`), the root-move path. Task #118's row:
`.selftracked/dump.sql:486`, whose note enumerates what landed and names no
directory creation.

**Why it matters.** The unanswered half is the one with a visible
consequence: registering a class turns R2 red on the very next `verify`, and
until the question is ruled, no document says whether that red is the
intended contract or a defect.

**Class:** spec/code. **Proposed disposition:** route as S9 work or as its own
task — decide whether `paths set` creates the root; if the answer changes
§5.2's stated behaviour it travels the amendment flow, not the fix flow.

**Done when.** The question has an owning task or a recorded ruling.

## 14. `make fuzz` cannot run the fuzz targets, and its fallback misreports why

**Found.** `Makefile:79-82`'s `fuzz` target runs
`$(GO) test -run '^$$' -fuzz . -fuzztime 10s $(PKGS)` with `PKGS := ./...`
(`Makefile:13`). The go command refuses `-fuzz` when the pattern matches more
than one package ("cannot use -fuzz flag with multiple packages"), `2>/dev/null`
discards that refusal, and the `|| echo "fuzz: no fuzz targets yet"` fallback
then prints a reason that is false: four fuzz targets exist, in two packages.
The target predates the epic — its help text still reads "seeds only until a
target exists" — and S2 and S8 added the targets without revisiting it.

**Evidence.** `Makefile:79-82` (the target), `Makefile:13` (`PKGS := ./...`).
The four targets: `FuzzWhitelistParser` (`internal/load/fuzz_test.go:19`),
`FuzzLoadDoorMeta` (`internal/load/fuzz_meta_test.go:30`),
`FuzzPathRootDoors` (`internal/verb/fuzz_pathroot_test.go:36`) and
`FuzzConfigSetIntegerDomain` (`internal/verb/fuzz_configdomain_test.go:31`).
Nothing catches the breakage: `fuzz` is absent from the `gates` prerequisite
list (`Makefile:117`), and `.github/workflows/ci.yml` contains no occurrence of
`fuzz` (grepped case-insensitively over `.github/`, no match). The go command's
refusal text is quoted from the toolchain's own behaviour and was not re-run
when this item was written.

**Why it matters.** Epic `hardening`'s criterion 5 names whitelist fuzzing
among the §16 gate classes that must "exist and are green in CI"
(`.selftracked/dump.sql:350`; `met = 0`, evidence empty). A criteria recount
that trusted `make fuzz`'s output would score a broken entry point as green
by silence — the target exits 0 while executing nothing.

**Class:** code. **Proposed disposition:** S9 work — run the fuzz targets per
package (loop over the packages that contain `Fuzz` functions, or fuzz one
package at a time), and make the fallback message honest.

**Done when.** `make fuzz` exits 0 having actually executed the four targets,
and the false fallback message is gone.

## 15. The oracle kept four riders the amendment already cleared in the spec

**Found.** The accepted amendment `landed-code-clears-its-riders` corrected
six "routed as a task" riders whose enforcement had landed, but its stated
target is `docs/v0-spec.md` alone. `docs/v0-entity-state-reference.md` — the
oracle the test design reads — still carries at least four of the same rider
sites, which now contradict the corrected spec text. One site the amendment's
own delta names, `SS-26`, **was** updated in the oracle, so the sweep was
partial rather than absent.

**Evidence.** `openspec/changes/landed-code-clears-its-riders/proposal.md:9`
("Target: `docs/v0-spec.md`") and `:16-34` (the six-site delta, naming tasks
#157, #132, #133, #158, #113 and #134). The four stale oracle sites:
`docs/v0-entity-state-reference.md:1299` — E-WORKLOG's `commits` attribute,
"enforcement routed as a code task", against task **#158**'s landed
`commitsFormOK` (`.selftracked/dump.sql:526`, DONE); `:2863` — "routed as a
code task with the re-pin" on `hookFinding`'s chaining branch, against task
**#157**'s landed exec-bit check (`.selftracked/dump.sql:525`, DONE); `:3322`
— "The message is routed as task **#134**", against its landed
`refuseUnknownSection` (`.selftracked/dump.sql:502`, DONE); `:3461` — SS-43's
"(template update routed as task #133)", against the four staging patterns
task **#133** landed (`.selftracked/dump.sql:501`, DONE). The updated site is
`docs/v0-entity-state-reference.md:3444`, which records the landed
artifact-link class where a rider used to stand.

**Why it matters.** Two normative documents now contradict each other on four
landed behaviours, and the oracle is the **test design's** oracle: a stale
rider seeds a wrong expectation in whatever the design derives from it.

**Class:** spec/docs. **Proposed disposition:** S9 work — sweep the oracle's
rider sites against DONE tasks and clear the stale ones through the same
amendment's documented mechanism: a follow-up application of an accepted
amendment, not a new decision.

**Done when.** `grep -n "routed as a code task\|routed as a task"
docs/v0-entity-state-reference.md` returns no site whose task is DONE with the
enforcement landed.

---

## What this document does not claim

It does not claim to be complete. It was assembled from one run's reviews
and reports by an agent that participated in that run, which is the weakest
possible provenance for a completeness claim — the critic round should treat
"what is missing" as its first question, not its last.

That same participation is a constraint, not only a caveat. This register is
S9's de facto work list, so the agent that drafted and adjudicated it must
not implement the surviving items unmediated — non-negotiable #4 governs
this document itself, not merely the definition-of-done sub-case item 7
describes. The named mediation is the critic round's ledger discipline plus
the owner's ratification of the two reserved classes.

Three specific places to look: the four INFO findings the audit's own units
filed but no ledger row cites; the parked task list, which was **not** re-read against the
epic's current state since S5 — its security-adjacent members are tasks
**#71**, **#72** and **#73** (the unbounded identifier, story-id and slug
length classes, measured at up to ~200 KB of refusal output pushed into the
session-start channel), and the phase-4 spec §7 already routes every parked
pre-hardening task to post-close re-triage, which is where those three go;
this register records the gap rather than implying the check happened; and
the eight closed stories' `review` fields, whose findings were fixed at close: the paired today-truth rows for
the three decision-gated cases — #113, the SS-16 half of #118, and #119 —
were never independently re-walked after their rulings landed, and that
re-walk rides S9's close audit.

Nor does it claim the epic is at its gate. Epic `hardening`'s criteria 2–5
currently stand unmet, with empty evidence cells in the tracker; recording
their evidence via a programmatic recount is S9's own remaining work, not a
lost obligation.
