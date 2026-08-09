# Model-vs-code divergence audit — the oracle against the implementation

Date: 2026-07-27. Story: `stabilization` S3 (phase 2 of the epic's
ratified phasing; DoD owner-ratified 2026-07-27). Inputs: the oracle
`docs/v0-entity-state-reference.md` at its revision 1 (2026-07-26), the
specification `docs/v0-spec.md` at revision 3.44, and the implementation
built from the working tree at commit `b472f3a3748a` (`make binaries`).
Method per the story's DoD: for each entity card and transition table,
compare modeled behaviour to the code; for every live `SS-n` spec-silent
entry, record the code's actual answer (a ratification candidate, never an
automatic defect); for every live `T-n` tension, record which side the
code takes; adjudicate each divergence as code bug, spec gap, or
deliberate decision, and file a tracker record per adjudicated divergence.

## 1. Method and provenance

Seven fresh-context auditors ran in parallel, one per zone of the oracle,
each strictly read-only in the repository, with empirical probes confined
to per-zone scratch sandboxes (redirected `HOME`, own `git init`, the
binary run only inside the sandbox). Zones: A — E-EPIC, E-CRIT; B —
E-STORY, E-WORKLOG; C — E-TASK, E-TLINK; D — E-ART, E-ALINK, E-PATH; E —
E-META, E-EVENT, E-SEQ, E-DB; F — E-INSTANCE, E-SALT, E-SIDECAR, E-SKIP,
E-HOOKS, E-SCAFFOLD, the derived pair; G — the cross-cutting surfaces
(§2, §8, §9, §10, §11 of the oracle) plus the `stale --since` seam task
#91 parked to this audit. Auditors reported divergences with an oracle
cell address, a code reference, and the observed behaviour marked
`empirical` (command run) or `code-read` (file open); they proposed
nothing. The coordinating agent adjudicated every divergence
refute-by-default against the specification's own text (§3.2, §6.1–§6.4,
§7, §9 re-read directly), independently re-verified each finding that
grounds a tracker record by opening the cited code, and found one
additional divergence (H-1) the zone split had left uncovered.

Incident, disclosed: the zone-B auditor attempted a raw `sqlite3` probe
against a throwaway sandbox copy to force a verb-unreachable state; the
environment's deny rule blocked the attempt, no repository state was
touched (working tree verified clean), and the one claim that probe would
have settled is recorded as unverified (SS-26's story-CHECK abort text,
§4 below).

Verdict vocabulary. **code bug** — the code contradicts a spec-anchored
behaviour; filed as an OPEN task. **spec gap** — the divergence exists
because the specification is silent or internally unreconciled; filed as
an amendment proposal under `openspec/changes/`, owner review pending.
**deliberate decision** — the code's choice is coherent, spec-compatible
on the adjudicated reading, and stays; recorded here. **oracle
correction** — the oracle's cell over-committed beyond what the
specification states (the code is not wrong against the spec); the cells
are enumerated in one correction task rather than edited mid-story,
because the oracle is a DONE story's ratified artifact.

## 2. Adjudicated divergences

Finding ids keep their zone prefixes (A–G per auditor, H for the
coordinator's own). Every code reference below was either produced by an
auditor and spot-verified, or opened directly by the adjudicator; the
DoD's fresh-context review re-checked a sample against the code.

### 2.1 Code bugs (five tasks filed)

**C-1 — re-affirming DUPLICATE with a different `--dup-of` corrupts the
R7 invariant through a legitimate verb.** Oracle: E-TASK §5.5.1
`DUPLICATE × set-status … DUPLICATE --dup-of` (`self; SS-2`) and E-TASK
invariant (b) / E-TLINK invariant (c) — `duplicates` link one-to-one with
`dup_of`. Code: `internal/verb/tasks.go` `setStatus` unconditionally
`INSERT`s the `duplicates` link whenever the target is DUPLICATE, with no
existing-link check and no deletion of the old link; `duplicateTarget`
checks both chain directions but not the re-affirm case. Observed
(empirical): same `--dup-of` → raw `UNIQUE constraint failed:
task_links…`, exit 1; different `--dup-of` → exit 0, `dup_of` updated,
old link left standing — two outgoing `duplicates` edges against one
`dup_of`, and `verify` goes red on R7, flagging the stale old link
(`duplicates link #2→#1 has no matching dup_of` after `dup_of` moved to
`#3`; the fresh-context review re-ran the sequence and corrected the
originally reported arrow). A verb, not raw SQL, breaks the invariant R7
exists to guard. Verdict: **code bug** (task filed).

**E-2 — `epic activate`/`pause` on a nonexistent slug exits 0 and writes
a phantom event.** Oracle: E-EVENT §6.5 invariant (b) — every
`events.entity` resolves (R8), the exemption list being `paths`/`config`/
`gate-skip` only. Code: `internal/verb/epics.go` `epicTransition` runs
its `UPDATE … WHERE slug=?` without checking rows-affected, then
unconditionally logs the `epic` event. Observed (empirical): `epic
activate x2` with no such epic → exit 0, prints `epic:x2 -> ACTIVE`,
events gains a row R8 then flags red (`entity "epic:x2" does not exist`).
The codebase's own convention elsewhere (`editStoryFields`) checks
rows-affected and refuses `not-found`; this path omits it. Verdict:
**code bug** (task filed).

**B-8 — a story's `--title` is silently ignored by `edit`.** Oracle:
E-STORY §5.3.2 — the flags naming columns the `stories` table declares
are `--title`, `--dod`, `--consumes`, `--produces`; spec §6.2's `edit`
row lists `--title` in the one generic signature. Code:
`internal/verb/tasks.go` `runEdit`'s `ref.Story` branch tests only
`dod/consumes/produces` and never reads `f.title`. Observed (empirical):
`edit epic:SLUG/SID --title X` alone → `usage` refusal naming only the
three accepted flags; `--title X --dod Y` together → exit 0, DoD updated,
title unchanged, no error and no event mention — a silently dropped flag,
against the §3.2 ethos that nothing supplied is silently dropped. Whether
stories *should* be title-editable is the spec's open half (the generic
signature does not scope flags per entity); the silent ignore is a defect
either way. Verdict: **code bug** (task filed; the scoping question
travels with the fix).

**C-2 — DONE/WONT-DO without `--note` surfaces a raw driver message.**
Oracle: E-TASK §5.5.1, the DONE column — refusal shape per spec §6.3's
example `DONE requires --note (what closed it)`, exit 1. Code:
`setStatus` runs the `UPDATE` directly and lets the schema CHECK abort
ride to the mapper verbatim. Observed (empirical): `set-status 3 DONE` →
`{"code":"constraint","message":"constraint failed: CHECK constraint
failed: status NOT IN ('DONE','WONT-DO') OR status_note <> '' (275)"}`,
exit 1. The exit and class are right; the message is the driver's
internals where §6.3 illustrates a sentence a human can act on. §6.3 is
titled Examples and adjudicated illustrative, so this is a defect of
refusal quality rather than of contract: the one refusal an agent meets
most often on task closure explains itself worst. Verdict: **code bug**
(task filed).

**H-1 — parked NEEDS-TRIAGE tasks stay in `prime`'s triage queue.**
Spec §6.2 `park` row: "parked tasks leave `ready` AND the `prime` triage
queue but keep their status (OPEN or NEEDS-TRIAGE)". Oracle: SS-34 asked
whether `totals.triage` counts parked rows (its premise — that `triage[]`
excludes them — came from that spec sentence). Code:
`internal/verb/prime.go` `fillTaskLists` — both the `triage[]` list query
and the `totals.triage` count are `WHERE status = 'NEEDS-TRIAGE'` with no
parked exclusion (`v_ready` excludes parked; triage does not). Observed
(empirical, coordinator): create → park → `prime` shows `triage: ["#1"]`,
`totals.triage: 1`. The refinement loop's stop condition ("re-prime until
`totals.triage` reaches 0") is unreachable while any triaged-later task
is parked. Verdict: **code bug** (task filed). This also answers SS-34:
counted, in contradiction with the spec sentence — so the register entry
resolves as a defect, not a ratification candidate.

### 2.2 Spec gaps (four amendment proposals filed)

**A-1 / B-7 — the exit class of the two verb refusals §6.2 names
`usage`.** Spec §6.1 puts `usage` in the exit-2 class ("environment/
infrastructure error (busy, corrupt, usage)"); §6.2 names two verb-level
refusals `usage` by that word (`criteria add` with both flags at
differing values; `worklog add` non-`V` `--story` without `--corrects`);
§3.2's "usage errors exit 2" clause is scoped to the dispatcher's own
parse errors. The code implements one coherent split: every verb-body
refusal built by `refuse()` carries exit 1 whatever its JSON code —
including the two named `usage` — while only dispatcher shape violations
(and `stale`'s `--since` guard, which calls `cli.Usage` directly) exit 2.
Observed (empirical): all three named-`usage` verb refusals exit 1. The
spec's own words support both readings, which is the definition of a gap;
the oracle asserted exit 2 in two cells while registering the general
question as SS-54 — an internal inconsistency listed for the oracle
correction task. Verdict: **spec gap** — amendment proposal
`usage-names-a-code-not-an-exit-class` (owner review pending).

**E-1 — `init` seeds the three configuration defaults; §9's enumeration
does not say so.** Spec §9: `init` "seeds the `meta` system rows
(`schema_version`, `events_archived_through` = 0)"; §5.1 carries
parenthetical values for the three configuration keys; §11.1 calls 20
`prime_cap`'s default; no sentence names the seeder (the oracle's SS-45).
Code: `internal/schema/schema.go` `seedRows` writes all five rows at
`init` with exactly the §5.1 values — no configuration key is ever absent
in a database `init` produced, and no fallback path exists or is needed.
Observed (empirical): fresh `init` → `config ls` prints all three.
Verdict: **spec gap** — the code's answer is the sensible resolution of
SS-45 and should become a spec sentence; amendment proposal
`init-seeds-the-configuration-defaults` (owner review pending). The
oracle's E-META Creation cell said "and only those" — its own inference,
listed for correction.

**F-1 — `init --force` has full semantics the spec never defines.** The
catalog lists `init [--force]`; §9 never defines the flag; §16 makes
non-overwrite "what makes `init` safe to re-run" (the oracle's T-12 and
SS-30). Code: `--force` refuses on a clone (tracked dump, no local DB)
exactly as plain `init` does; on an existing tracker it opens the
database read-only and re-renders only the derived pair (dump, STATE.md,
sidecar), dropping no row; generated documents are written by the same
non-overwriting `writeStatic` with or without the flag. Observed
(empirical): `init --force` on a live sandbox tracker exits 0 and
preserves the database; plain `init` there refuses `exists`, exit 1.
Verdict: **spec gap** — amendment proposal `init-force-is-defined`
(owner review pending). Resolves T-12 (side: the flag is defined, the
spec text is what lags) and SS-30.

**F-2 — R11 goes silent when `core.hooksPath` names a deleted
`.selftracked/hooks` (security-class, fails open).** Spec §7 R11: the
effective hook location "must either **be** `.selftracked/hooks` or
contain a hook file referencing" it — the oracle's SS-31 shape (b)
already observed that a dangling path satisfies the first clause by name.
Code: `internal/verify/r11.go` `samePath` falls back to lexical
comparison when `filepath.EvalSymlinks` fails on the nonexistent path, so
the dangling location is treated as "is our hooks dir" and R11 reports
nothing — no directory, no hook file, no warning. Observed (empirical):
`core.hooksPath` set, `.selftracked/hooks` deleted → full `verify`
advisory array identical to the healthy state. The rule's stated
fail-open ceiling covers comment detection, not existence; a gate whose
inactive state is invisible is the exact condition R11 exists to warn
about. Verdict: **spec gap with a security note** — the letter of the
rule is implemented, the letter has a hole; amendment proposal
`r11-requires-the-location-to-exist` (owner review pending; escalated as
security-class per the critic protocol).

### 2.3 Deliberate decisions and adjudicated non-defects (recorded, no action)

**B-1, B-3–B-6 — verb prechecks pre-empt the transition matrix.** The
oracle's unhedged `X:matrix` cells for `story ready`/`block`/`unblock`/
`done`/`dissolve` refusals do not match the observable refusal:
`moveStory`'s `sources` precheck (`internal/verb/stories.go`) intercepts
every reachable illegal transition first — code `wrong-state`, a
message naming the applicable source statuses — and the schema trigger's
`illegal story transition` abort is reachable from these five verbs never
(only `story start`, which bypasses `moveStory`, genuinely reaches the
matrix, empirically confirmed three ways). The spec states both layers
and never their order — the precedence question the oracle itself
registered as SS-57 for three other sites. Behaviourally the spec's
"start: READY + DoR + WIP" contract holds. Verdict: **deliberate
decision** (layered defence with friendlier messages) inside a spec
silence; the five oracle cells over-committed and are listed for
correction. SS-57 gains three more decided instances (§4).

**B-2 — `story start` self-edge is refused by the WIP precheck naming
itself.** The WIP query does not exclude the target story, so an
IN-PROGRESS story "blocks" its own restart: `WIP limit: story S1 is
IN-PROGRESS in epic "test-epic" — finish or block it first`. Decides
SS-2 for this verb (refusal, not rewrite); the self-referential message
is listed in the minor-warts task. Verdict: **deliberate/no-defect** at
the contract level (the refusal is correct; only its prose misleads).

**C-4 — `DUPLICATE` without `--dup-of` refuses at the verb, not the
CHECK.** The oracle attributed the refusal to the schema CHECK; the code
refuses first with a clean `usage` message and the CHECK stands behind it
as the backstop. No spec sentence assigns the layer. Verdict:
**non-defect**; oracle mechanism cell listed for correction.

**B-9 / C-3 — refusal wording differs from §6.3's examples.** The WIP
message quotes the epic with `%q` double quotes where §6.3 shows single;
the terminal→OPEN message reads "terminal→OPEN is reopen's job:
selftracked reopen 3 --why ..." where §6.3 shows "DONE -> OPEN goes
through `reopen --why` (reopens are always explained)". §6.3 is titled
Examples, elides with `…`, and §6.2 is the stated normative source for
usage strings — adjudicated illustrative. The code's terminal→OPEN
message is more actionable than the example. Verdict: **non-defect**;
the oracle's treatment of §6.3 as a message contract is listed for
correction. (C-2 is the exception, kept as a bug above: there the code
has *no* composed message at all, only the driver's.)

**E-3 — R9's boundary check is textual (`!= "0"`), stricter than "a
non-negative integer = 0".** The code comment states the strictness is
deliberate: `+0`/`00` spellings are exactly the raw-SQL tamper signature
the rule hunts. Verdict: **deliberate decision**; the oracle cell's
arithmetic paraphrase is noted, no action.

**F-3 — `verify` in a repository with no `.git` aborts the whole run,
exit 2.** R5's precondition error (and R11's identical path) is an
unclassified error → `{"code":"error"}`, exit 2 — the environment class
§6.1 defines. Answers SS-31 shape (a): not a per-rule advisory, an
environment refusal. Verdict: **deliberate/acceptable** (a git-less
repository is outside the product's stated posture; exit 2 is the right
class); the `r11.go` comment "never fails the run" overpromises — noted
in the warts task.

**D-1 — `link archive` on an already-archived artifact still refuses
`live-home` without `--force`.** The guard keys on the links' liveness,
not the artifact's current state, so the "archived × archive = repeat"
cell is role-dependent: no-op success unless the artifact still carries a
live `home` link, then a re-refusal. Spec §6.2's "warns and requires
`--force` when the artifact is a live `home`" is satisfiable on this
reading. Verdict: **deliberate/no-defect**; decides SS-35's
`link archive` instance non-uniformly; the idempotency wart is listed in
the minor-warts task; the oracle row's uniform-repeat framing listed for
correction.

**G-10 — T-18's "five zeros" illustration is unreachable.** The core of
T-18 holds and is now empirically grounded: criteria are a sixth
insertable kind with no counter in the counts line
(`insertCriteria` increments nothing printed). But the JSON schema nests
criteria under a mandatory `epics[]` row, so a criteria-only corpus
prints `1 epic(s)`, never five zeros. Verdict: tension **confirmed with a
narrowing**; the register's illustration listed for oracle correction;
resolution stays amendment work (register's own rule).

### 2.4 The #91 seam — `stale --since` and the leading-dash guard

Task #91 (parked to this audit by the owner's 2026-07-26 deferral) asked
whether the code's guard on `stale --since` needs an ADR-0001 class-1
scoping ruling. The audit's facts (zone G, empirical): the guard at
`internal/verb/stale.go` (`gitChanged`) refuses any `--since` value whose
first byte is `-` before a `git` subprocess ever runs — in both
`--since -foo` and `--since=-foo` forms, which the dispatcher's own
leading-dash rule (positionals only) does not reach. Message `--since
"-foo" is not a revision`, JSON code `usage`, exit 2 (via `cli.Usage`,
the one verb-body path that uses the dispatcher's helper). The code's
comment states the motive: a leading-dash value would reach `git diff` as
an option (`--output=PATH` writes a file), and no legitimate revision has
that shape. No spec sentence asks for the guard; no spec sentence forbids
it. Adjudication offered to the owner on #91 (now IN-REVIEW): the guard
is a **deliberate defensive decision** against an argument-injection
sink, recommended kept and ratified as a spec sentence; any ADR-0001
scoping change travels the amendment flow from the owner's verdict.

## 3. Tension register — the side the code takes

Every live `T-n` is answered. Withdrawn entries (T-2, T-5, T-10, T-11,
T-19, T-20) were skipped per the register's own marks.

| Id | Side the code takes | Evidence |
|---|---|---|
| T-1 | The enumerated trigger list is authoritative, not the "every other table" phrase: `meta` carries no delete trigger and `epic close` inserts then deletes `active_verb` in its own transaction. | `ddl.sql` trigger set; `epics.go` (empirical: zero `active_verb` rows post-close) |
| T-3 | Both halves implemented, unreconciled — the gap is real end-to-end: a rowless database dumps green (serializer COALESCEs to 0), `verify` R9 flags it, and `load --force` refuses that very dump (`meta lacks the events_archived_through row`, exit 2). | `dump/serialize.go`, `load/build.go` (empirical, full pipeline) |
| T-4 | The ephemeral exemption crosses "a dangling home is unrecordable": a `role=home` link to a never-existing path succeeds under an ephemeral class; `stale` ignores it. | `artifacts.go` `containedPath` (empirical) |
| T-6 | R13 is genuinely excluded from `verify --fast`; the spec's `--quiet` example line naming R13 under `--fast` cannot occur against this binary. | `verify/verify.go` (empirical) |
| T-7 | Permanent, no correction path: `epic_criteria` has a delete-refusal trigger and no verb writes `criterion`. | `ddl.sql`; `criteria.go` (code-read) |
| T-8 | `prime`'s JSON field order matches the struct's declared order, `instance` first, `notices` between `sprint_goals` and `totals` — the two contract-pinned adjacencies hold. | `prime.go` `primeOutput` (code-read) |
| T-9 | Only `load --force` converts the skip marker once a database exists (the post-divergence case); plain `load` converts only on the fresh-clone door. The ordinary converter in practice is the next write verb. | `load/verb.go`, `verb/pipeline.go` (empirical) |
| T-12 | The flag is fully defined in code; the spec text is what lags (see F-1, amendment proposed). | `scaffold/scaffold.go` (empirical) |
| T-13 | `--legacy` gates terminal-state INSERT at the importer (`legacy-required`, exit 1 without it) — the §6.2 reading; the schema's INSERT path stays open beneath it. | `import_insert.go` (empirical) |
| T-14 | The §6.2/§5.7 literal side: V-rows require `status = 'CLOSED'` exactly; DISSOLVED refuses `not-closed`. §6.4's "terminal epic" framing is over-broad by exactly that item. | `worklog.go` `requireClosedEpic` (empirical) |
| T-15 | The code discriminates where the spec's comparison does not: `uv < 0` is tested before `uv < currentVersion`, so a negative sentinel can never reach migration — it refuses `migration-interrupted`, exit 2, for read and write verbs alike. | `migrate/gate.go` (empirical) |
| T-16 | R16 does not run under `--fast` — the parenthetical enumeration's side, not the exhaustive-skip-clause side. | `verify/verify.go` (empirical via the shared path) |
| T-17 | `load`'s pre-rename battery is exactly `rules.DBOnly` = R6–R9, R12 — §8.5's enumerated list is accurate and its "the §7 `--fast` set" label is the loose half (fast also runs R4, R10, R15). | `load/build.go`; `rules/rules.go` (code-read) |
| T-18 | Criteria are a sixth insertable kind with no counter (confirmed); the "five zeros" shape is unreachable — criteria nest under a mandatory epic row (see G-10). | `import.go`, `import_insert.go` (empirical) |
| T-21 | Confirmed with no counter-mechanism: the generated pre-commit runs `verify --fast --quiet` (R1 skipped), then unconditional `dump`, `state`, `git add` — the local-DB-is-good move, silently, in the externally-diverged state (`dump` and `state` never divergence-check: SS-27/SS-49). | hook template; `dump/verb.go`; `state_verb.go` (code-read + empirical halves) |

## 4. Spec-silent register — the code's answers

All 57 live `SS-n` entries (SS-23 and SS-25 are withdrawn in the
register itself) carry the code's actual answer. Each is a ratification
candidate for a future spec sentence, never an automatic defect; the two
that resolved as defects (SS-34) or amendment material (SS-45, SS-30,
SS-31, SS-54) say so. File references are to the state at commit
`b472f3a3748a`.

| Id | The code's answer | Evidence |
|---|---|---|
| SS-1 | The unnamed-token complement observed in this audit (non-exhaustive by construction): `constraint` (every CHECK/trigger abort uniformly), `wrong-state`, `wip`, `use-reopen`, `dup-chain`, `not-terminal`, `cycle`, `bad-target`, `no-change`, `blocked`, `runnable`, `unknown-key`, `diverged`, `exists`, `stale`, `git`, `legacy-required`, `live-home`, `migration-interrupted`, `refused`, `error`, plus verb-body `usage`. `legacy-required` is code-chosen, not spec-named, so the register's seven-count stands. | all zones, empirical |
| SS-2 | Per entity. Epics: a self-edge is an unconditional rewrite (UPDATE re-run, `status_note` overwritten) plus a fresh events row — `activate`/`pause`/`dissolve` alike. Tasks: same rewrite-plus-event via `set-status`, with the DUPLICATE special case (C-1). Stories: every self-edge is refused — `wrong-state` from the `sources` precheck for the five `moveStory` verbs, `wip` (naming itself) for `start`. | `epics.go`, `tasks.go`, `stories.go` (empirical) |
| SS-3 | `reopen` on any non-terminal task refuses uniformly: `not-terminal`, "#N is STATUS; reopen only reopens terminal tasks", exit 1. | `tasks.go` (empirical) |
| SS-4 | Yes — `story ready` on a BLOCKED story is refused `wrong-state` (`sources=[PLANNED]`); BLOCKED→READY belongs to `unblock` alone, as the oracle inferred. | `stories.go` (code-read; column verified empirically) |
| SS-5 | Yes — `unblock` clears `stories.blocked` to empty in the same UPDATE as the status flip. | `stories.go` (code-read) |
| SS-6 | Yes, both refused — `unblock` on PLANNED or READY is `wrong-state` (`sources=[BLOCKED]`). | `stories.go` (empirical) |
| SS-7 | The story fragment: all six story verbs write `event='story'`; detail is the bare subverb for `ready`/`start`, `done: <commits>; gate: <gate>` for `done`, `dissolve: <why>` for `dissolve`, the reason/resolution for `block`/`unblock`. (The full verb→event mapping was answered only where zones met it; not compiled exhaustively.) | `stories.go` (empirical + code-read) |
| SS-8 | `parked` survives every `edit` including `--epic` and `--detach`; only status transitions clear it. | `tasks.go` (empirical) |
| SS-9 | `updated_at` bumps on `create`, `set-status` (incl. self-edges), `reopen`, `park`, `unpark` (incl. idempotent repeats); `edit` bumps only on a real change (no-op edit refuses `no-change`); `rel add`/`rm` never touch it. | `tasks.go`, `relations.go` (empirical) |
| SS-10 | `story add` allocates `MAX(CAST(substr(id,2) AS INTEGER))+1` per epic, rendered `S%d` — max+1, gaps ignored. | `stories.go` (code-read) |
| SS-11 | `link` is the sole production inserter of `artifacts` rows; no import/load path touches the table. | `artifacts.go` (code-read + grep) |
| SS-12 | `criteria met` on a runnable criterion: `runnable`, "criterion N is runnable; `criteria check` is its only judge", exit 1. No path corrects a criterion's text (T-7). | `criteria.go` (empirical) |
| SS-13 | `criteria check` with no runnable criterion: exit 0, silent, still writes its `criteria` events row (`check: 0 line(s), failed=false`). | `criteria.go`, `close_conditions.go` (empirical) |
| SS-14 | Re-close of a CLOSED epic: `blocked`, "epic:S is CLOSED; close works from ACTIVE or PAUSED", exit 1 — same code as the BACKLOG refusal, different message (BACKLOG's adds "dissolve it instead"). | `epics.go` (empirical) |
| SS-15 | A story with zero worklog rows is invisible to close condition (2) — never selected, never a blocker (a DONE story in that state is caught by condition (5) instead). | `close_conditions.go` (empirical via `--legacy`) |
| SS-16 | `paths set` on an existing `(class, scope)` upserts: re-roots and overwrites `ephemeral` and `note`; it does not create the root directory. | `dict.go` (empirical) |
| SS-17 | Nothing is declared over `sqlite_sequence` in code either — no CHECK, no trigger; only `load`'s seeding and R9's read touch it. The silence is mirrored, not resolved. | `ddl.sql`, `load/build.go` (code-read) |
| SS-18 | `import` creates none of the three link/artifact tables under either reader: the corpus struct lacks the fields, JSON decoding uses `DisallowUnknownFields` (a stray `"artifacts"` key refuses), and the only `task_links` row it ever writes is the `duplicates` pair riding `dup_of`. | `import.go`, `import_insert.go` (code-read) |
| SS-19 | No verb but `prime` reports `instance` — the only `instance.Digest` call site. | `prime.go` (code-read, exhaustive grep) |
| SS-20 | Moot as scoped: no epic-status or provenance check exists on the `--corrects` path at all. | `worklog.go` (code-read) |
| SS-21 | Terminal entities appear in default listings: `list` includes DONE/WONT-DO/DUPLICATE (only LABEL is hidden, reopened by `--labels`); `epic list` and `epic show`'s stories/criteria are unfiltered. | `tasks.go`, `epics.go` (empirical) |
| SS-22 | Nothing removes or detects a replaced `instance.salt`; the only touch points are create-if-absent and read. | `instance/instance.go` (code-read) |
| SS-24 | Effectively yes at the verb layer: `story done`'s `sources=[IN-PROGRESS]` refuses every other source `wrong-state` before the matrix would. | `stories.go` (empirical) |
| SS-26 | The events pair's message is `'events is append-only'` for both triggers. The story DoR CHECK has no companion RAISE trigger; its driver-generic abort text was not captured (the probe was blocked — §1) and the state is verb-unreachable (SS-32), so the gap is stated, not filled. | `ddl.sql` (code-read; partially unverified) |
| SS-27 | No — `dump` writes `dump.sql` + sidecar only; `STATE.md` is `state`'s alone (the write-verb tail regenerates both, the verbs do not cross). | `dump/verb.go` (empirical) |
| SS-28 | Both exit 1: the divergence refusal is `diverged`; plain `load` on an existing database is `exists`. | `pipeline.go`, `load/verb.go` (empirical) |
| SS-29 | `stale --quiet`: silent exit 0 when clean; `{"code":"stale","message":"N stale artifact(s)"}`, exit 1 when not. | `stale.go` (empirical) |
| SS-30 | `init --force` is fully defined — see F-1 (amendment proposed). | `scaffold/scaffold.go` (empirical) |
| SS-31 | Shape (a): no `.git` → the whole `verify` run aborts, `{"code":"error"}`, exit 2 (R5 first; R11 shares the path). Shape (b): a dangling `core.hooksPath` naming `.selftracked/hooks` satisfies the lexical comparison and R11 reports nothing — see F-2 (amendment proposed, security note). | `verify/`, `r11.go` (empirical) |
| SS-32 | Not reachable by verbs: every story verb rewrites `blocked` consistently with its target status, so non-empty `blocked` outside BLOCKED exists only for raw SQL or import to produce. | `stories.go` (code-read) |
| SS-33 | No — `dump --stdout` returns before `WriteFiles`; neither the dump file nor the sidecar moves. | `dump/verb.go` (empirical) |
| SS-34 | Yes — parked NEEDS-TRIAGE rows are in both `triage[]` and `totals.triage`; resolved as code bug H-1, not a ratification candidate. | `prime.go` (empirical) |
| SS-35 | Non-uniform by operation: `unpark` repeat — success plus a fresh event row; `criteria met` repeat — success, evidence silently overwritten; `link unarchive` repeat — silent no-op; `link archive` repeat — no-op unless a live `home` link exists, then re-refusal (D-1); `gate skip-mark` repeat — silent overwrite, the recorded moment last-wins. | zones A, C, D, F (empirical) |
| SS-36 | `criteria add` allocates `seq` as `COALESCE(MAX(seq),0)+1` per epic, in the INSERT itself. | `criteria.go` (code-read) |
| SS-37 | `edit` rewrites a terminal story's fields freely on a non-terminal epic — no story-status guard exists, only the epic's. | `tasks.go` (empirical) |
| SS-38 | `link` on an existing natural key / re-role of an existing pair: verified as matching the oracle's absence-of-guard reading (zone D probes); `unlink` and `rel rm` of a nonexistent edge refuse `not-found` via rows-affected; neither carries any status predicate; `rel add` guards target status only — a LABEL row can source a `depends` edge. | `artifacts.go`, `relations.go` (empirical) |
| SS-39 | `paths move` records nothing artifact-side — one UPDATE on the dictionary row, no artifact write, no artifact event. | `dict.go` (code-read) |
| SS-40 | `--format` omitted → content sniffing: trimmed leading `{` selects JSON, else md-table. | `import.go` (empirical) |
| SS-41 | `log` without `--limit` is unlimited (the whole trail); `--limit N` returns the last N re-sorted chronological. | `relations.go` (empirical) |
| SS-42 | Bare `stale` diffs against literal `HEAD` (`git diff --name-only HEAD`) — the hook's explicit choice is also the verb's default. | `stale.go` (empirical) |
| SS-43 | Staging names are per call site (`dump.sql.tmp-*`, `STATE.md.tmp-*`, `db.sqlite.load-*`); no verb ever cleans an orphan. | `dump/verb.go`, `state_verb.go`, `load/build.go` (code-read) |
| SS-44 | A missing installed copy fails the drift gate exactly like a byte mismatch ("DRIFT … is missing", `failed=1`). | `scripts/check-installed-copies.sh` (code-read) |
| SS-45 | Seeded by `init` with the §5.1 values — see E-1 (amendment proposed). | `schema.go` (empirical) |
| SS-46 | Yes — a passing `criteria check` flips `met` 0→1 (`runOne` writes it whenever persisting), and it is the only writer of `met=1` for runnable criteria. The register's own counter-evidence reading was right. | `close_conditions.go` (empirical) |
| SS-47 | `link unarchive` carries no guard of any kind — no flag, no live-home check, no condition. | `artifacts.go` (empirical) |
| SS-48 | Every surface named as silent resolves deterministic and uncapped: `list`/`ready` id ASC; `paths ls` class, scope; `config ls` key; `epic list` slug; `epic show` stories id / criteria seq / worklog seq; `log` seq ASC (limited form re-sorted ASC); `rel tree` type then rendered ref lexicographic (`#10` before `#2`); `rel cycles` per-type numeric id, types `[depends, supersedes]`. | zones C, D, E, G (code-read; list empirical) |
| SS-49 | `state` runs in the externally-changed state — the read pipeline never divergence-checks; it rewrites `STATE.md` and leaves the changed dump alone. | `state_verb.go`, `pipeline.go` (empirical) |
| SS-50 | The predicate is tasks NOT IN (DONE, WONT-DO, DUPLICATE) OR epics NOT IN (CLOSED, DISSOLVED); LABEL is not excluded (a LABEL-homed artifact counts as active); stories play no role — artifacts never link to stories. | `stale.go` (code-read) |
| SS-51 | No door writes any of the three artifact-side `note` columns — `link` inserts without the column and no other verb references them. | `artifacts.go` (code-read + grep) |
| SS-52 | `create --note` → `status_note`. `reopen --why` → `status_note`, overwriting the terminal note (the prior verdict survives only in events). `story dissolve --why` → the worklog row's `note` verbatim plus the events detail; never `stories.blocked`. | `tasks.go`, `stories.go` (empirical) |
| SS-53 | Transaction-scoped: the close-gate check runs with persistence on, but a failed close rolls back the whole transaction — no flip and no evidence survive; a successful close commits them. | `pipeline.go`, `close_conditions.go` (empirical) |
| SS-54 | Verb-body refusals via `refuse()` are exit 1 uniformly, whatever the JSON code — including ones coded `usage`; the dispatcher's shape errors and the one verb-body `cli.Usage` call (`stale --since`) are exit 2. See A-1 (amendment proposed). | `tasks.go`, `cli.go` (empirical) |
| SS-55 | A write verb that loses the race behaves exactly like a read verb: blocks, re-checks `user_version` on its own handle, proceeds into its own body when current. No write-specific branch exists. (Code-read only; a true two-writer race was not forced.) | `migrate/gate.go` (code-read) |
| SS-56 | Moot — the DONE self-edge is refused `wrong-state` before the worklog append, so a second DONE row cannot arise by this route. | `stories.go` (empirical) |
| SS-57 | Decided per site: `epic create` on an existing slug → the PRIMARY KEY speaks (`constraint`), no verb pre-check; `criteria met` on a terminal epic's runnable criterion → the terminal guard speaks first (`terminal`, not `runnable`); `story start` on READY-with-blocked → no verb DoR test exists, the CHECK would be the sole gate, and the state is verb-unreachable (SS-32). The five `moveStory` verbs add: verb precheck first, matrix never (B-1/B-3–B-6). | `epics.go`, `criteria.go`, `stories.go` (empirical) |
| SS-58 | `config ls` prints the closed three-key list, never system keys. `list --labels` widens (drops the LABEL filter); `--parked` restricts to parked rows only; `--status` takes exactly one literal — a comma list silently matches nothing, exit 0. | `dict.go`, `tasks.go` (empirical) |
| SS-59 | `epic-exists` fires for a re-declared epic in any status — BACKLOG, ACTIVE, and verb-DISSOLVED all confirmed; the refusal is a blanket slug-existence check. | `import_insert.go` (empirical) |

## 5. Coverage — what was audited and what was not

Audited fully (card fields, every transition-table cell including refused
cells and their shapes, observation rows): E-EPIC, E-CRIT, E-STORY,
E-WORKLOG, E-TASK, E-TLINK, E-ART, E-ALINK, E-PATH, E-META, E-EVENT,
E-SEQ, E-DB (version-gate table across all rows), E-INSTANCE, E-SALT,
E-SIDECAR, E-SKIP, E-HOOKS, E-SCAFFOLD, the derived pair (§7.8 all rows ×
columns), the dispatcher shape rules (§2.1 — all probed, all matched),
the §8 dimension table, the §9 observation table, and §10 with both
importer readers. All 57 live SS entries and all 15 live T entries are
answered above.

Known gaps, stated rather than absorbed:

- **SS-26, story-CHECK half**: the DoR CHECK's driver-generic abort text
  is unverified (probe blocked; state verb-unreachable). The events-pair
  message half is verified.
- **SS-55**: code-read only; no true concurrent two-writer race was
  forced.
- **Migration mechanics** (§7.3's behind-row internals: commit/rename/
  crash columns) and crash-window rows generally: code-read only — this
  build ships schema v1 and the seams are not reachable from the compiled
  binary; SQLite journal atomicity was not fault-injected.
- **`internal/verb/import_dates.go`** (git-first date sourcing, the
  future/earliest-date bounds): not audited by any zone this round — the
  one named code surface the zone split left unread.
- **WONT-DO's matrix cells** were verified code-read as DONE's shared
  path, not separately re-run; likewise a handful of story-table cells
  noted in zone B's coverage as spot-confirmed on proven-identical paths.
- **R12** was located and classified code-read; empirically forcing it
  requires raw-SQL forgery, out of bounds for this audit's sandboxes.
- `epic show`/`show`/`log` observation internals beyond the cells cited
  were code-read, not fuzzed.

## 6. Records filed

Tasks (bugs): C-1 (duplicates-link corruption), E-2 (phantom epic
event), B-8 (story `--title` silently dropped), C-2 (raw driver text on
the DONE-note refusal), H-1 (parked tasks in the triage queue) — plus one
minor-warts task (self-naming WIP message; silent `--status` multi-value
no-match; `gate skip-mark` silent timestamp overwrite; re-archive
refusal on an archived live home; `r11.go`'s "never fails the run"
comment) and one oracle-corrections task enumerating every cell §2.3
adjudicated against the oracle.

Amendment proposals (spec gaps, owner review pending):
`usage-names-a-code-not-an-exit-class`,
`init-seeds-the-configuration-defaults`, `init-force-is-defined`,
`r11-requires-the-location-to-exist` (security-class).

Task #91: unparked to IN-REVIEW carrying §2.4's facts; the verdict is the
owner's.

The SS answers above are the ratification corpus for future spec
sentences; the T sides feed the amendment backlog the registers already
anchor. Neither is re-filed as tasks here — the registers stay the single
home, per the oracle's own rule.
