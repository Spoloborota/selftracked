# selftracked v0 — entity & state reference

Revision 1, 2026-07-26.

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

**Provenance grammar.** Every row of every table carries a mark, and a
claim without one is a defect in this document. Four forms are in use and
they are not interchangeable:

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
- `research §N` / `research rec N` — the practices survey named above,
  cited **only** as the authority for this document's own shape (card
  fields, table completeness, callout style), never for a claim about
  what selftracked does.

Points where the specification appears to contradict itself, or where two
of its sections answer one question differently, are marked `T-n` and
collected in this reference §13. They are *recorded, not resolved* —
resolving a real tension is an amendment, not a handbook edit. One other
exit exists and is not resolution: an entry whose tension **never existed**
— this document misread the specification — is marked **withdrawn —
misfiled**, its id kept for numbering stability and its text rewritten to
say what the misreading was.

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
`E-TASK / DONE × reopen`.

## 2. Reading the transition tables

Rows are states; columns are triggering events (a verb, a verb's cascade,
or an internal action). **Every cell says what happens** — a refused pair
is a cell like any other, stating the refusal the specification specifies
(research rec 3). Tables cover transitions *of an existing
instance*; the entry edges live in the card's **Creation** field, which
names every initial state and its producer.

Two devices keep the full transition set recoverable without reading the
surrounding prose, and the promise is exactly as wide as they are. The
Creation field supplies the entry edges. Where a guard set or an
event-effect list is printed **directly beneath a table** — `epic close`'s
six preconditions and `epic dissolve`'s own list under E-EPIC (this
reference §5.1.1), the events-row mapping and the `unblock --resolution`
contract under E-STORY (this reference §5.3.1) — the cells that depend on
it name it explicitly. The story verbs' **worklog-row** mapping is not one
of these lists: it sits in E-WORKLOG's Creation field (this reference §5.4)
and is restated inline in every E-STORY cell that appends a row. Coverage
derivation therefore reads the table cells, the Creation field, **and
those referenced lists**; it does not read the free prose around them.

Cell vocabulary, defined once:

| Token | Meaning | Provenance |
|---|---|---|
| `→ X` | Specified transition; the instance ends in state X. | convention (this reference §2); each use carries its own row's `spec:§N` |
| `self` | The entity's transition trigger permits `OLD.status = NEW.status`, so the schema does not refuse this pair. What the *verb* does with it (no-op, refusal, rewrite-plus-event) is `SS-2`. | spec:§5 |
| `X:matrix` | The entity's transition trigger aborts: `illegal status transition <OLD> -> <NEW>` for tasks, `illegal story transition …` for stories, `illegal epic transition …` for epics. A SQLITE_CONSTRAINT-family failure, so **exit 1**. The JSON `error.code` token is `SS-1`. | spec:§5, §6.1 |
| `X:check` | A **non-matrix schema gate** refuses: a PRIMARY KEY, UNIQUE or CHECK constraint, or a guard trigger that is not a transition matrix, aborts. SQLITE_CONSTRAINT-family, so **exit 1**. Message shape stated only where §6.3 shows it or where the schema gives the trigger its own text; otherwise `SS-26`. | spec:§5, §6.1 |
| `X:wip` | The partial unique index `wip_one_per_epic` refuses; **exit 1**, message shape per the §6.3 example (`WIP limit: story S2 is IN-PROGRESS in epic '…'`). | spec:§5.7, §6.3 |
| `X:verb` | The verb refuses before the schema is reached; **exit 1** (§6.1 classes an understood denial as 1). Message shape as cited in the cell; JSON code `SS-1` unless the cell names one. | spec:§6.1 |
| `X:terminal` | `{"error":{"code":"terminal"}}`, **exit 1** — the terminal-epic guard. | spec:§6.4 |
| `n/a` | The event cannot address an instance in this state at all; the cell states why. | convention (this reference §2) |

Exit-code contract these tokens rest on: `0` success, `1` refusal
(understood and correctly denied — including every SQLITE_CONSTRAINT-family
failure and integrity refusals such as linking a nonexistent file), `2`
environment/infrastructure error (busy, corrupt, usage) `spec:§6.1`.

**One caveat every `X:` cell inherits, stated once.** The mapping from a
schema abort to exit 1 is not a settled fact in the specification: §6.1
says the constraint-vs-infrastructure split "relies on the driver exposing
distinguishable result codes — a §16 verification item; fallback is
matching on the error type/text", encapsulated in one mapper `spec:§6.1`.
So "SQLITE_CONSTRAINT-family, therefore exit 1" is the specified
*intent* with an open verification item behind it, and a later audit that
finds an abort mapped to 2 has found a driver/mapper question, not
necessarily a contradiction of this table.

Errors are emitted as `{"error":{"code","message"}}` on every verb
`spec:§6.1`, with one carve-out: a **help request** is not an error at
all. `-h`/`--help` (`flag.ErrHelp`) is detected by the dispatcher, which
prints the verb's usage line to **stdout** and exits **0** — explicitly
"NOT a JSON error" `spec:§3.2`.

### 2.1 The dispatcher's shape rules — shared by every verb

These bind before any verb body runs, so they are stated once rather than
repeated in nineteen cards. Their sources are §3.2's **three** stdlib
parsing obligations plus the **one further shape rule** §3.2 adds to close
the exact-arity hole, and §6.2's signature conventions. The map to the five
rows below, stated because three sources and five rows do not correspond
one to one: obligation (a) yields the first two rows (the arity check and
the leftover-token refusal), the shape rule the third, obligation (b) the
fourth and obligation (c) the fifth.

| Rule | What it does | Provenance |
|---|---|---|
| Statically known positional arity | Every verb — and every (verb, subverb) pair, the subverb token being popped first — has a statically known positional count, and the dispatcher checks the token count against it **in both directions before parsing**: too few is a usage refusal, "never an index panic" | spec:§3.2, §6.2 |
| Leftover tokens refused | After the positionals are popped and the remainder parsed, a non-empty `fs.Args()` is a usage error — leftover tokens are "never silently dropped" (stdlib parses them into `Args()` with no error of its own) | spec:§3.2 |
| A `-`-leading token is never a positional | No positional domain in the catalog — ids, slugs, S-ids, statuses, refs, roots — admits a leading `-`, so `verb --flag value` with the flags mistakenly first refuses as a usage error instead of popping flags as positionals | spec:§3.2 |
| Parse and usage errors are JSON, exit 2 | FlagSets run `ContinueOnError` with output discarded and `Usage` suppressed; parse errors are wrapped into the standard JSON error object and usage errors **exit 2**, not 1 | spec:§3.2 |
| A help request is not an error | `flag.ErrHelp` prints the verb's usage line to stdout, exit 0, outside the JSON error shape | spec:§3.2 |

Two consequences worth carrying into a later audit: a usage refusal is an
**exit-2** path while nearly every other refusal in this document is exit
1 `spec:§3.2`, `spec:§6.1`; and sibling subverbs that elide positionals in
§6.2's table "take the same leading positionals as their first-listed
sibling", which is what makes the arity static at all `spec:§6.2`.

### 2.2 Two invariants that bind every entity

Stated once here because they hold across every card below and would
otherwise be restated nineteen times or, worse, nowhere.

1. **Dates are the binary's, not the caller's.** Dates are ISO-8601 UTC
   "generated by Go only — **no verb accepts a caller-supplied event
   date**"; the one backfill door is `import`, where a row's date may
   derive from cited commits or an explicit date field on any import, with
   `--legacy` alone additionally admitting synthesized timestamps and
   imported rows events-marked either way `spec:§5`, `spec:§6.2`. This is
   why no write verb carries a `--date` flag (E-WORKLOG states the
   consequence for corrections) and why `created_at`/`updated_at`/`at`/
   `worklog.date` never appear in a signature.
2. **Control characters never enter the store.** The serializer's escape
   contract is "single-quote doubling as the only escape (control
   characters refused at write time)", so the refusal sits at the write
   boundary rather than at serialization `spec:§8.1`. Every text column in
   every card inherits it. This rule is one of the two classes the accepted
   decision record keeps **in** scope: repository-supplied text entering
   the database, bounded by the loader's whitelist and these write-time
   text rules `adr:0001`.

Both are referenced again where they bite hardest: E-EVENT's attributes
(this reference §6.5) and the derived-artifact pair (this reference §7.8).

## 3. Entity inventory

Nineteen cards follow. **Eleven** are backed by the twelve tables the
schema declares — E-ALINK covering two of them, `task_artifacts` and
`epic_artifacts`. **One** (E-SEQ) rides the store's own bookkeeping table
`sqlite_sequence`, which the schema does not declare at all. The remaining
**seven** are first-class in the specification without a table: the
instance itself, the database file, three further local files, the
generated hook pair and the generated scaffold.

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
| E-CRIT | Epic criterion | this reference §5.2 | `epic_criteria` | yes | unmet / met | spec:§5.4, §6.2 |
| E-STORY | Story | this reference §5.3 | `stories` | yes | PLANNED/READY/BLOCKED/IN-PROGRESS/DONE/DISSOLVED | spec:§5.7, §6.2 |
| E-WORKLOG | Worklog row (episode / V-row / correction) | this reference §5.4 | `worklog` | no (immutable; carries a state *value*) | — (not stateful) | spec:§5.7 |
| E-TASK | Task | this reference §5.5 | `tasks` | yes | OPEN/IN-REVIEW/NEEDS-TRIAGE/DONE/WONT-DO/DUPLICATE/LABEL — seven statuses, no more (`parked` is an orthogonal flag, this reference §8) | spec:§5.5, §6.2 |
| E-TLINK | Task link | this reference §5.6 | `task_links` | no | — (not stateful) | spec:§5.6, §6.2 |
| E-ART | Artifact | this reference §6.1 | `artifacts` | yes | live / archived | spec:§5.8, §6.2 |
| E-ALINK | Task↔artifact and epic↔artifact link | this reference §6.2 | `task_artifacts`, `epic_artifacts` | no | — (not stateful) | spec:§5.8 |
| E-PATH | Path-dictionary row | this reference §6.3 | `path_dictionary` | no | — (not stateful) | spec:§5.2, §6.2 |
| E-META | `meta` row | this reference §6.4 | `meta` | yes — for the `active_verb` row; the other keys are stateless configuration and instance facts | `active_verb`: absent / present | spec:§5.1, §6.2 |
| E-EVENT | Event row | this reference §6.5 | `events` | no (immutable) | — (not stateful) | spec:§5.9 |
| E-SEQ | `sqlite_sequence` row | this reference §6.6 | `sqlite_sequence` (store-internal) | no | — (not stateful) | spec:§7, §8.1 |
| E-INSTANCE | Instance (one tracker) | this reference §7.1 | `.selftracked/` + the working tree around it | yes | no tracker here / present, digest computable / present, path unresolvable / present, salt unreadable or unwritable | spec:§2, §9, §11.1 |
| E-SALT | Instance salt | this reference §7.2 | `.selftracked/instance.salt` | yes | absent / present / present but unreadable or unwritable | spec:§6.1, §11.1 |
| E-DB | Tracker database & its schema version | this reference §7.3 | `.selftracked/db.sqlite` | yes | absent / current (`user_version` = N) / behind (< N) / ahead (> N) / negative-marked (`-K`) | spec:§3.1, §8.6 |
| E-SIDECAR | Divergence sidecar | this reference §7.4 | `.selftracked/dump.hash` | yes | matching / mismatched-but-regeneration-equal / mismatched-and-differing / absent | spec:§8.4 |
| E-SKIP | Gate-skip marker | this reference §7.5 | `.selftracked/skip-pending` | yes | absent / pending | spec:§6.2, §7 R15, §9 |
| E-HOOKS | Generated git hooks and their per-machine activation | this reference §7.6 | `.selftracked/hooks/` | yes — but **no verb moves it**: every transition is an operator or git act outside the verb set (this reference §7.6.1) | hooksPath at `.selftracked/hooks` / incumbent with both hooks chained / pre-commit chained only / neither chained / reference present only inside a comment | spec:§7 R11, §9 |
| E-SCAFFOLD | Generated scaffold documents | this reference §7.7 | `PROMPT.md`, `AGENTS.md`, READMEs, ADR template, `.claude/` files, the seeded roots | yes | absent / present, identical to template / drifted from template | spec:§9, §16 |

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
- Integrity rule R1 *demands* that they equal their regeneration: the dump
  regenerated from the database must byte-equal the tracked file, and
  `STATE.md` must byte-equal its render (R14 folded into R1) `spec:§7`. An
  artifact obliged to equal its own recomputation carries no state of its
  own.

One qualification, stated so the decision is not read wider than it is:
the dump is a derived view **of some database, not necessarily this one**.
After a `git pull` the tracked dump can hold state the local database does
not, which is exactly the divergence condition `spec:§8.4`; and on a fresh
clone the dump is the only representation that exists, from which `load`
builds a database `spec:§8.4`, `spec:§11.1`. So the dump is the **sync
transport and review surface** for state — tracked in git, the only sync
channel `spec:§3`, `spec:§8.4` — while remaining a projection rather than
a state holder. The entity that *does* hold state not derivable from the
database is the divergence sidecar (E-SIDECAR): it records which dump this
database last produced or loaded, which no query over the database can
answer.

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

The two SQL views are derived by construction: `v_ready` (OPEN, unparked,
every `depends` target terminal, id order) and `v_backlog` (everything but
LABEL, id order) `spec:§5`.

## 5. The work-tracking entities

### 5.1 E-EPIC — Epic

1. **Identity** — `slug`, kebab-case, permanent, the primary key
   `spec:§4`, `spec:§5.3`. Slugs are never reused because rows are never
   deleted (field 6, **Deletion**, below).
2. **Purpose** — a goal that decomposes into ≥2 stories and carries goal
   text, machine-checkable acceptance criteria, stories, worklog and a
   close-out `spec:§2`.
3. **Attributes & constraints** — `goal` (non-empty, CHECK);
   `status` ∈ {BACKLOG, ACTIVE, PAUSED, CLOSED, DISSOLVED}, default
   BACKLOG; `status_note`; `close_sweep`; `created_at`. Two cross-field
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
   (d) the ≥2-stories definition of §2 is enforced **only** at the close
   boundary (close condition 6), so an ACTIVE epic with zero or one story
   is legal state `spec:§6.4` — see `T-11`;
   (e) every terminal epic must have a matching events row or an `import`
   events row, else R12 reports the raw-SQL forgery signature, red
   `spec:§7`.
5. **Creation** — two entry edges, both landing outside the transition
   table by this reference §2's rule that entry edges live here.
   (i) `epic create SLUG --goal G` → **BACKLOG**, the schema default
   `spec:§5.3`, `spec:§6.2`. Against a slug that already exists the
   PRIMARY KEY refuses — `X:check`, exit 1. The specification names no
   JSON code for that path: `epic-exists` is stated only for a corpus
   re-declaring an epic on `import` `spec:§7 R16`, so the code here is
   `SS-1`.
   (ii) `import` may insert an epic directly in any status, terminal
   included, because the transition matrices gate the UPDATE path only;
   every import writes events rows so R12 stays green `spec:§10`,
   `spec:§5`. A corpus re-declaring an existing epic is refused
   `epic-exists` `spec:§7 R16`.
6. **Deletion** — impossible. `epics` is an entity table and carries a
   BEFORE DELETE refusal trigger; "history is moved, never deleted" is
   schema-enforced `spec:§5`, `spec:§1`. The disposal route is DISSOLVED.
7. **Lifetime** — from `epic create` (or an `import` insert) to the end of
   the repository. A terminal epic keeps receiving a bounded post-close
   vocabulary (this reference §5.1.2 below) forever.

#### 5.1.1 State transitions

Columns are the four lifecycle verbs that address an existing epic;
`epic create` is an entry edge and lives in the Creation field above.
`epic close` is shown as one column; its six preconditions are listed
under the table because they are the guard — printing a guard set beneath
its own table is this document's shape convention (research §2), while
what a failed guard leaves behind is the specification's claim, not the
survey's: §6.4 states the refusal as the complete blocker list and states
the writes for the success path only — "On success, one transaction:
status→CLOSED, close_sweep→today, events row" — so a close that fails a
condition leaves no partial close `spec:§6.4`. The trigger behind every
`X:matrix` cell is `epics_transition` `spec:§5`.

| From \ Event | `epic activate` | `epic pause --why` | `epic close` | `epic dissolve --why` | Provenance |
|---|---|---|---|---|---|
| BACKLOG | `→ ACTIVE` | `X:matrix` (BACKLOG→PAUSED is not in the matrix) | `X:verb` — "close works from ACTIVE or PAUSED (BACKLOG never ran — dissolve it instead)"; also `X:matrix` behind it | `→ DISSOLVED`; `--why` required by CHECK; `epic dissolve`'s own preconditions — the second list below this table, not `epic close`'s six — and the story cascade apply | spec:§5.3, §5, §6.2 |
| ACTIVE | `self` | `→ PAUSED`, with `--why` recorded in `status_note` (CHECK) | `→ CLOSED` when all six conditions pass; otherwise `X:verb` **with the complete blocker list** | `→ DISSOLVED`, preconditions + cascade | spec:§5.3, §6.2, §6.4 |
| PAUSED | `→ ACTIVE` | `self` | `→ CLOSED` (PAUSED closes; the epic ran) | `→ DISSOLVED`, preconditions + cascade | spec:§5.3, §6.2, §6.4 |
| CLOSED | `X:matrix` | `X:matrix` | `self` on the matrix, and the close gate's `active_verb` condition is satisfied by the verb itself, so nothing in the schema refuses a re-close: `SS-14` | `X:matrix` | spec:§5, §6.4 |
| DISSOLVED | `X:matrix` | `X:matrix` | `X:matrix` | `self` on the matrix; verb behaviour `SS-2` | spec:§5 |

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

> **Not to be confused.** `CLOSED` is one status with **two provenances**.
> An epic this tracker closed through the verb, and an epic that arrived
> CLOSED through `import`, are the same status value and different
> entities to two rules: R16 re-checks only the verb-closed population,
> and the `story dissolve` carve-out is "scoped by **provenance**, not by
> status" `spec:§6.4`, `spec:§7`. The table below therefore splits the
> CLOSED column.

#### 5.1.2 Writes guarded by epic state

Rows are write classes, columns are the epic's state; this is the
transposed half of the epic machine, because the guard lives on the epic
while the write addresses something else `spec:§6.4`.

| Write | BACKLOG | ACTIVE | PAUSED | CLOSED (by verb) | CLOSED (by import) | DISSOLVED | Provenance |
|---|---|---|---|---|---|---|---|
| `criteria add` | allowed | allowed | allowed | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| `criteria met` | allowed | allowed | allowed | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| `criteria check` | runs, records | runs, records | runs, records | runs, **records nothing**, prints that it did not | same as verb-closed — the report-only rule is §6.2's, stated for "a **terminal** epic" with no provenance clause, and R16 relies on it | runs, records nothing | spec:§6.2, §7 R16 |
| `story add` | allowed | allowed | allowed | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| story transitions (`ready`, `start`, `block`, `unblock`, `done`) | per E-STORY | per E-STORY | per E-STORY | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| `story dissolve` of a non-terminal story | per E-STORY | per E-STORY | per E-STORY | **allowed** — the named carve-out: DISSOLVED satisfies close condition (1), its worklog row satisfies (2), and (4)–(6) do not involve story status | `X:terminal` — never passed this tracker's close gate | `X:terminal` | spec:§6.4 |
| `create --epic` / `edit --epic` (homing a task here) | allowed | allowed | allowed | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| `reopen` of a task homed here | allowed | allowed | allowed | `X:terminal`; the refusal names `edit <id> --detach` as the repair | `X:terminal` | `X:terminal` | spec:§6.4, §7 R16 |
| `edit` of the epic's goal or a story's fields | allowed | allowed | allowed | `X:terminal` | `X:terminal` | `X:terminal` | spec:§6.4 |
| `edit --detach` (un-homing a task) | allowed | allowed | allowed | **allowed** — removes a violation rather than creating one | allowed (§6.4 states the carve-out without a provenance split) | allowed | spec:§6.4 |
| `worklog add --story V-N` | `X:verb` code `not-closed`; the refusal names the routes that apply in the epic's current state | `X:verb` `not-closed`, routes named | `X:verb` `not-closed`, routes named | **allowed** — V-rows are the post-close work vocabulary | allowed — the V-row rule reads `status = CLOSED`, with no provenance clause | `X:verb` `not-closed` — the schema comment says the verb "refuses V-rows unless the epic is CLOSED" and §6.2 says "epic must be CLOSED"; DISSOLVED is not CLOSED. §6.4 nevertheless lists `V-n` rows in the post-close vocabulary of "a terminal epic (CLOSED **or DISSOLVED**)": `T-14` | spec:§5.7, §6.2 |
| `worklog add --corrects N` | allowed (any story) | allowed | allowed | **allowed** | allowed; whether the provenance scoping applies here is `SS-20` | **allowed** — correction rows may target "any story incl. terminal ones" with no epic-status clause anywhere in §5.7 or §6.2; this is the half of §6.4's terminal-epic list that its DISSOLVED wording gets right, the V-row half being `T-14` | spec:§5.7, §6.2 |
| `link` / `unlink` artifacts | allowed | allowed | allowed | **allowed** — "a retrospective attached to a closed epic breaks no condition" | allowed | allowed | spec:§6.4 |
| `import` re-declaring this epic | `X:verb` `epic-exists` | `X:verb` `epic-exists` | `X:verb` `epic-exists` | `X:verb` `epic-exists` | `X:verb` `epic-exists` | `X:verb` `epic-exists` | spec:§7 R16 |

The guard is transition-time by construction, so R16 re-checks the claim
for state that arrives by `import` or raw SQL, which no verb guard can see
`spec:§6.4`.

#### 5.1.3 Observation

`epic list [--active]` and `epic show SLUG` (the latter also printing the
epic's linked artifacts) `spec:§6.2`. `prime` exposes epic state as three
disjoint lists — `epics_active[]` (slug, goal, story tally
{done, in_progress, planned, ready[], blocked[]}, `criteria_unmet` as a
**count**, never criterion text), `epics_paused[]` (slugs) and
`epics_backlog[]` (slugs); the two backlog-type epic lists are capped at
`prime_cap`, `epics_active[]` is never capped `spec:§11.1`. **A terminal
epic appears in none of `prime`'s epic lists at all** `spec:§11.3`.
`log epic:SLUG` gives the events trail `spec:§6.2`. Whether the default
`epic list` includes terminal epics is `SS-21`.

`verify`'s advisory R10 is the second reader of epic state, and it fires on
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
  `config set` `spec:§7 R10`, `spec:§5.1`, `spec:§6.2`; where its value
  comes from before any `config set` writes it is `SS-45`, `init` seeding
  only the system rows `spec:§9`. Correction rows are excluded by name so
  that an unrelated historical correction cannot reset a neglected epic's clock
  `spec:§5.7`.

One epic yields one line stating whichever facts hold, and trigger (a)
shares its non-terminal-story predicate with `prime`'s `no-workable-story`
notice `spec:§7 R10`, `spec:§11.1`.

### 5.2 E-CRIT — Epic criterion

1. **Identity** — `(epic, seq)`, the composite primary key `spec:§5.4`.
2. **Purpose** — executable acceptance for an epic: the criteria close
   condition (3) is checked against, and the record an epic's CLOSED
   status claims `spec:§5.4`, `spec:§6.4`.
3. **Attributes & constraints** — `epic`, a **foreign key** to
   `epics(slug)`; `seq`; `criterion` (non-empty, CHECK); `met` ∈
   {0,1} default 0; `evidence`, with CHECK `met = 0 OR evidence <> ''`
   `spec:§5.4`, `spec:§5`. The FK is worth naming because it sits one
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
4. **Invariants** — (a) `met=1` always carries evidence (CHECK, binds any
   process); (b) the runnable/attested split is explicit so that "recorded
   prose is never presented as a machine-verified pass" `spec:§5.4`;
   (c) a failing re-run of a runnable criterion **flips `met` 1→0** —
   regressions cannot stay green `spec:§6.2`; (d) on a terminal epic
   nothing is recorded, because persisting would overwrite the acceptance
   record the epic was closed on, which no verb can restore and the events
   trail does not copy `spec:§6.2`, `spec:§6.4`.
5. **Creation** — `criteria add SLUG --text T` (alias `--criterion`) →
   `met=0`, `evidence=''` `spec:§5.4`, `spec:§6.2`. Supplying both flags
   with different values is a `usage` refusal `spec:§6.2`. The verb takes
   **no seq**, while the primary key is `(epic, seq)` and `criteria met
   SLUG SEQ --evidence E` requires one, so the allocation of `seq` is the
   tool's — how, is `SS-36`, the mirror of `SS-10` for story ids
   `spec:§5.4`, `spec:§6.2`. Also by
   `import`, but **`--format json` only**: the md-table reader carries no
   `criteria` section at all, so an adopter choosing md-table loses
   criteria by choosing the format `spec:§10`.
6. **Deletion** — impossible: `epic_criteria` is an entity table with a
   BEFORE DELETE refusal trigger `spec:§5`. No verb edits criterion text
   either — `edit`'s flag set is `--title`, `--goal`, `--note`, `--dod`,
   `--consumes`, `--produces`, `--epic|--detach` `spec:§6.2` — so a
   criterion is permanent and immutable once added (`SS-12`, `T-7`).
7. **Lifetime** — the epic's lifetime.

#### 5.2.1 State transitions

| From \ Event | `criteria met SEQ --evidence` | `criteria check` — the criterion passes | `criteria check` — the criterion fails | `epic close` gate | Provenance |
|---|---|---|---|---|---|
| unmet, runnable (`$ ` prefix) | `X:verb` — "`met` is for owner-attested (non-runnable) criteria only"; refusal shape `SS-12` | the pass and its timestamp are **recorded as evidence**; that the record also flips `met` 0→1 is stated nowhere — §6.2 states the 1→0 flip only: `SS-46` | the failure and its timestamp are **recorded as evidence** too — §6.2's "records pass/fail + timestamp as evidence" governs both outcomes; the criterion stays unmet; `check` **stops at the first failure**, so later criteria are not evaluated, and exits 1 | close condition (3) reads a runnable criterion through a `criteria check` run **at close time**, not through the stored value: the close re-executes the check and is blocked **iff** that run fails, the failure listed among the blockers. A criterion carried through the gate by a passing run while its stored `met` stays 0 is what R16 reads afterwards: `T-20` | spec:§5.4, §6.2, §6.4 |
| unmet, attested | `→ met`, evidence required by CHECK | `n/a` — `check` executes only `$ `-prefixed criteria | `n/a`, as above | blocks the close: condition (3) requires `met=1` for every non-runnable criterion | spec:§5.4, §6.2, §6.4 |
| met, runnable | `X:verb` as above | stays met; evidence rewritten with the new pass + timestamp | **`→ unmet`** (`met` 1→0), the failing run and its timestamp **recorded as evidence** exactly as a pass is — §6.2 records pass/fail on both outcomes; `check` exits 1 | the same re-execution: a stored `met = 1` does not carry a runnable criterion through condition (3), so the close's own run decides — a failure blocks (and flips `met` 1→0), a pass does not | spec:§6.2, §6.4 |
| met, attested | a repeat whose effect already holds; whether evidence is overwritten is `SS-35` | `n/a` — `check` executes only `$ `-prefixed criteria | `n/a`, as above | satisfies condition (3) | spec:§5.4, §6.4 |
| any state, epic terminal | `X:terminal`; on a **runnable** criterion the refusal the two runnable rows carry applies as well (`met` is for owner-attested criteria only, `X:verb`), and which of the two layers speaks first is not stated | runs and **records nothing**, printing that it did not | runs, records nothing, prints that it did not; whether exit-1-on-failure still holds on this path is `SS-13`, which covers exactly that question | not `n/a`: from a DISSOLVED epic `epic close` is `X:matrix`, and from a CLOSED one nothing in the schema refuses a re-close — the matrix permits the self-edge and the gate's `active_verb` condition is satisfied by the verb itself, so whether the verb refuses is `SS-14` (this reference §5.1.1). Where a re-close does run, the gate's six conditions re-execute, condition (3) reading this criterion through a fresh `criteria check` run as the rows above describe — while the terminal-epic rule in this row's other columns still governs what that run may record | spec:§5, §6.2, §6.4 |

`criteria check` runs with cwd = repo root, inherited env, a per-command
timeout, stopping at the first failure `spec:§6.2`. Threat model, quoted
because the ADR leans on it: runnable criteria are shell commands from
repo state, and executing them "is the same trust decision as running the
repo's build/tests or its tracked hooks; a hostile branch already owns
those surfaces" `spec:§6.2`, `spec:§14`, `adr:0001`. Behaviour on an epic
with no runnable criterion at all is `SS-13`.

> **Not to be confused.** `met = 1` means two different things depending
> on the criterion's kind: machine-verified (a `$ ` command exited 0, with
> the run recorded as evidence) or owner-attested (a human wrote evidence
> prose). The schema stores one flag; only the text's prefix distinguishes
> them `spec:§5.4`. And R16 reads `met` **as stored** — it re-executes
> nothing, deliberately, because reusing the close gate's engine would run
> repo-state shell commands inside `verify` `spec:§7`.

#### 5.2.2 Observation

`epic show SLUG` `spec:§6.2`; `criteria check SLUG` output;
`prime.epics_active[].criteria_unmet` — a **count**, never criterion text,
and only for ACTIVE epics `spec:§11.1`. R16 reports a verb-closed epic
whose stored `met` has gone to 0, and says that no verb writes that state
there, so the clause is a raw-SQL signature of R12's family `spec:§7`. The
mirror question — which door writes `met = 1` for a **runnable** criterion,
whose only stated `met` write is `criteria check`'s 1→0 flip — is `SS-46`.
Its consequence is a tension of its own, `T-20`: close condition (3) gates
a runnable criterion on the **check outcome**, not on the stored value, so
an epic can pass the gate holding a runnable criterion whose stored `met`
is still 0 — the exact state R16 reports, while R16's own repair clause
says no verb writes it `spec:§6.4`, `spec:§7`.

### 5.3 E-STORY — Story

1. **Identity** — `(epic, id)`, where `id` matches `S[0-9]*` (CHECK); ids
   are per-epic, and `V-<number>` is reserved for post-close validation
   worklog rows and is therefore never a story id `spec:§4`, `spec:§5.7`.
   The reference grammar for a story is `epic:SLUG/SID`, but the story
   verbs take the **split** positional pair `SLUG SID` `spec:§4`,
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
   PLANNED; `dod`; `consumes`; `produces`; `blocked` (reason text). CHECK
   `NOT (status = 'IN-PROGRESS' AND blocked <> '')`. Partial unique index
   `wip_one_per_epic ON stories(epic) WHERE status = 'IN-PROGRESS'`
   `spec:§5.7`.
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
   definition) `spec:§10`.
6. **Deletion** — impossible; `stories` is an entity table with a BEFORE
   DELETE refusal trigger `spec:§5`. The disposal route is DISSOLVED, and
   rework of a DONE story is a **new** story — "the old story's history
   stays true" `spec:§5.7`.
7. **Lifetime** — from `story add` to the end of the repository; a
   terminal story keeps receiving correction worklog rows forever — a
   correction "may target any story incl. terminal ones" `spec:§5.7`.

#### 5.3.1 State transitions

All cells assume the epic is non-terminal. On a terminal epic every
column except `story dissolve` (verb-closed epics only) **and the `epic
dissolve` cascade** is `X:terminal` per this reference §5.1.2 `spec:§6.4`.
The cascade is the exception because it is not a write addressed to the
story at all: on a terminal epic `epic dissolve` is itself `X:matrix` from
CLOSED and a self-edge from DISSOLVED (this reference §5.1.1), so no
cascade ever reaches these stories `spec:§5`. The trigger behind every
`X:matrix` cell is `stories_transition` `spec:§5`.

| From \ Event | `story ready` | `story start` | `story block --reason` | `story unblock --resolution` | `story done --commits --gate` | `story dissolve --why` | `epic dissolve` cascade | Provenance |
|---|---|---|---|---|---|---|---|---|
| PLANNED | `→ READY`; no worklog row — no worklog state exists for this transition | `X:verb` — `start` requires READY; `X:matrix` behind it (PLANNED→IN-PROGRESS is not in the matrix) | `→ BLOCKED` + a BLOCKED-ON-OWNER worklog row (reason in `note`) + a `story` events row carrying the reason | matrix permits PLANNED→READY, so the schema does not refuse; whether the verb does is `SS-6` | `X:matrix` (PLANNED→DONE is not in the matrix); whether a verb-level IN-PROGRESS requirement refuses ahead of it is `SS-24` | `→ DISSOLVED` + a DISSOLVED worklog row | `→ DISSOLVED` + a DISSOLVED worklog row, same transaction as the epic's | spec:§5, §5.7, §6.2 |
| READY | `self`; verb behaviour `SS-2` | `→ IN-PROGRESS` + an IN-PROGRESS worklog row when DoR holds (`blocked = ''`) and the epic's WIP slot is free. The two failure branches are **different refusals**: the slot already taken is `X:wip`, naming the story that holds it; a READY story whose `blocked` is non-empty cannot be represented as IN-PROGRESS at all — CHECK `NOT (status = 'IN-PROGRESS' AND blocked <> '')` — so that branch is `X:check`. Which layer speaks first, the verb's DoR test or the CHECK, is not stated; the abort's message shape is `SS-26`. That branch depends on a READY story with a non-empty `blocked` being reachable at all, which is itself open in two places — whether `unblock` clears the field (`SS-5`) and whether the field may be non-empty outside BLOCKED (`SS-32`) | `→ BLOCKED` + BLOCKED-ON-OWNER row + `story` event | `self` on the matrix; `SS-6` | `X:matrix` (READY→DONE is not in the matrix); whether a verb-level IN-PROGRESS requirement refuses ahead of it is `SS-24` | `→ DISSOLVED` + DISSOLVED row | `→ DISSOLVED` + DISSOLVED row | spec:§5, §5.7, §6.2, §6.3 |
| BLOCKED | matrix permits BLOCKED→READY; the catalog gives that edge to `unblock --resolution`, and whether `ready` is refused here is `SS-4` | `X:matrix` (BLOCKED→IN-PROGRESS absent from the matrix); DoR also fails while `blocked <> ''` | `self`; `SS-2` | `→ READY`; `--resolution` is **required and verb-enforced only** (the schema cannot see flag text), recorded verbatim in the same transaction's `story` events row; no worklog row is appended. Whether `stories.blocked` is cleared is `SS-5` | `X:matrix` (BLOCKED→DONE is not in the matrix); whether a verb-level IN-PROGRESS requirement refuses ahead of it is `SS-24` | `→ DISSOLVED` + DISSOLVED row | `→ DISSOLVED` + DISSOLVED row | spec:§5, §5.7, §6.2 |
| IN-PROGRESS | `X:matrix` — there is no un-start edge | `self` on the matrix; the WIP index is satisfied by the row itself; `SS-2` | `→ BLOCKED` + BLOCKED-ON-OWNER row + `story` event; **frees the WIP slot** — the sanctioned move when work stops on an owner question or any other blocker | `X:matrix` | `→ DONE` + a DONE worklog row with `commits`; `--commits` and `--gate` required, `--review` optional; **status flip and row are one transaction — no non-atomic path exists**. Whether the verb carries an IN-PROGRESS requirement of its own — the *existence* of that verb-level rule, which nothing in this row turns on because the matrix permits the edge — is `SS-24` | `→ DISSOLVED` + DISSOLVED row | `X:verb` — `epic dissolve` refuses while a story is IN-PROGRESS (close-grade precondition) | spec:§5, §5.7, §6.2, §11.3 |
| DONE | `X:matrix` | `X:matrix` | `X:matrix` | `X:matrix` | `self` on the matrix; verb behaviour and the second DONE row it would append are `SS-2` | `X:matrix` — DONE→DISSOLVED is not an edge | `n/a` — the cascade covers PLANNED/READY/BLOCKED only; a terminal story needs no cascade | spec:§5, §6.2 |
| DISSOLVED | `X:matrix` | `X:matrix` | `X:matrix` | `X:matrix` | `X:matrix` (DISSOLVED→DONE is not in the matrix); whether a verb-level IN-PROGRESS requirement refuses ahead of it is `SS-24` | `self`; `SS-2` | `n/a`, as above | spec:§5, §6.2 |

Which events row each lifecycle verb writes is stated only for `block` and
`unblock` (`event='story'`, detail = the block reason / the unblock
resolution) `spec:§5.9`, `spec:§6.2`; for `ready`, `start`, `done` and
`dissolve` it is `SS-7`. Whether `block`'s status flip and worklog row are
one transaction is stated for `done` only (`SS-25`).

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
> schema-level tie is R6's DONE⇔DONE-row rule, checked by `verify`, not
> enforced at write time `spec:§7`.

> **Not to be confused.** One PO question shows up in **three
> status-bearing columns kept in step by the verbs**: the question task at
> `tasks.status='IN-REVIEW'`, the story at `stories.status='BLOCKED'` with
> the reason in `stories.blocked`, and the episode row at
> `worklog.state='BLOCKED-ON-OWNER'`. "One waiting state, three
> vocabularies by design" — and the task↔story correlation is
> **conventional** (shared epic plus matching prose), not schematic:
> nothing in the data model says which task answers which story
> `spec:§11.2`.

#### 5.3.2 Status-preserving events

`edit` "never touches statuses" `spec:§6.2`, so its effect on a story is a
field rewrite with the status left where it was — the story-side mirror of
E-TASK's own status-preserving table. §6.2 states **one** `edit` row for
every reference form and does not split its flag set per entity type; the
flags that name a column the `stories` table declares are `--title`,
`--dod`, `--consumes` and `--produces` `spec:§6.2`, `spec:§5.7`. Rows are
the story's status; the guard that decides every cell lives on the *epic*,
not on the story.

| Story status | `edit epic:SLUG/SID --title/--dod/--consumes/--produces`, epic non-terminal | the same `edit`, epic terminal (CLOSED by verb, CLOSED by import, or DISSOLVED) | Provenance |
|---|---|---|---|
| PLANNED | fields rewritten, old and new values logged; status untouched | `X:terminal` — §6.4 names "`edit` … of a story's fields" in the closed list of writes a terminal epic refuses, `{"code":"terminal"}`, exit 1 | spec:§6.2, §6.4 |
| READY | as above | `X:terminal`, as above | spec:§6.2, §6.4 |
| BLOCKED | as above | `X:terminal`, as above | spec:§6.2, §6.4 |
| IN-PROGRESS | as above | `X:terminal`, as above — though an IN-PROGRESS story on a terminal epic is itself unreachable through verbs, `epic close` requiring every story terminal and `epic dissolve` refusing while one is IN-PROGRESS | spec:§6.2, §6.4 |
| DONE | whether the verb refuses on a **terminal story** whose epic is still active is not stated — §6.4's guard is keyed to the epic's status and §6.2's `edit` row carries no story-status clause: `SS-37` | `X:terminal`, as above | spec:§6.2, §6.4 |
| DISSOLVED | `SS-37`, as above | `X:terminal`, as above | spec:§6.2, §6.4 |

`--epic`/`--detach` are absent from this table on purpose: they re-home a
**task**, and a story's epic is half its primary key `spec:§5.7`,
`spec:§6.2`. `--goal` and `--note` name no `stories` column either
`spec:§5.7`.

#### 5.3.3 Observation

`show epic:SLUG/SID` — stories show their episodes `spec:§6.2`;
`epic show SLUG`; `prime.epics_active[].stories{done, in_progress,
planned, ready[], blocked[]}` — `planned` is part of the tally
deliberately, so that an epic holding three PLANNED stories and an empty
epic do not render identically `spec:§11.1`; `prime.sprint_goals[]` — every
IN-PROGRESS story as an `(epic, story, title)` tuple, **including one whose
epic is PAUSED**, which is the one window into a paused epic's in-flight
work, and never capped `spec:§11.1`. `prime.notices[]` carries
`no-workable-story` per ACTIVE epic with no story in a non-terminal status
`spec:§11.1`. R10(a) reports the same condition in `verify` — advisory,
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
   `date`; `state` ∈ {IN-PROGRESS,
   DONE, BLOCKED-ON-OWNER, DISSOLVED} (CHECK); `commits`
   (`'<sha>..<sha>'` | `'<sha>'` | `'legacy: <why>'`); `gate`; `review`;
   `corrects` (NULL normally — one of the three columns in the whole
   schema permitted to store NULL); `note` `spec:§5`, `spec:§5.7`.
4. **Invariants** — (a) **no UPDATE and no DELETE**: triggers
   `worklog_no_update` / `worklog_no_delete`, both raising `worklog is
   append-only` `spec:§5`; (b) seq contiguity per epic, which also binds
   the migration rebuild path — a transform that renumbers or splits
   worklog rows must re-emit each epic's seq contiguously or the rebuild
   aborts `spec:§8.6`; (c) `corrects` must name an **original**
   (non-correction) row of the same story, with a smaller seq, and the
   correction's `state` must equal the corrected row's state — verb-level
   rules re-checked by R4; chains therefore cannot form and "what a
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
   --corrects N` on any story, terminal ones included. Manual appends are
   **only** those two cases `spec:§6.2`. (iv) `import`, which must append
   rows in ascending per-epic order precisely because the contiguity
   trigger fires on INSERT `spec:§10`, `spec:§5`.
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

Two manual-append refusals are normative about **what they name**, not
about wording: the `usage` refusal of a non-`V` `--story` without
`--corrects`, and the `not-closed` refusal of a `V-N` row on a non-CLOSED
epic, each naming the routes that apply in the epic's current state — the
transition verb where a non-terminal story exists; a new story (a scope
change and the owner's call) or a standalone `create` where none does
`spec:§6.2`. There is **no `--date` flag**: rows are dated at append time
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

`show epic:SLUG/SID` (stories show episodes) `spec:§6.2`; the dump, where
a `story done` is a three-line diff (story, worklog, events) `spec:§8.2`.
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
   (nullable FK to `epics(slug)`); `created_at`; `updated_at`. Four
   cross-field CHECKs: `(status='DUPLICATE') = (dup_of IS NOT NULL)`;
   `status NOT IN ('DONE','WONT-DO') OR status_note <> ''`;
   `dup_of IS NULL OR dup_of <> id`;
   `parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')` `spec:§5.5`.
   `dup_of` and `epic` are two of the only three columns in the schema
   permitted to store NULL, where absence is the meaning `spec:§5`.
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
   prior verdict passes `spec:§5`; (d) **any status transition clears
   `parked` automatically**, events-logged, so "a parked task never trips
   the parked-CHECK on close-out, and parking never outlives
   triage/completion" `spec:§5.5`; (e) every terminal task
   (DONE/WONT-DO/DUPLICATE) must have a matching events row or an
   `import` events row — R12, red `spec:§7`.
5. **Creation** — `create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE
   (default NEEDS-TRIAGE)] [--note N] [--epic SLUG] [--label]`, printing
   `#NN`. The default is normative and stated in the signature: bare
   `create` lands **NEEDS-TRIAGE** deliberately — "an untriaged item's
   status is unknown and unknown is data" `spec:§6.2`. `--label` creates
   the LABEL marker row. **Terminal statuses at creation exist only via
   `import`** `spec:§6.2`.
6. **Deletion** — impossible; `tasks` is an entity table with a BEFORE
   DELETE refusal trigger `spec:§5`. WONT-DO (with a note naming the
   reopen trigger) is the disposal route `spec:§5.5`.
7. **Lifetime** — permanent. A LABEL row is permanent and, per the matrix
   below, can never leave LABEL either — "reserved marker id; no
   lifecycle" `spec:§5.5`.

#### 5.5.1 State transitions

The trigger matrix `tasks_transition` `spec:§5`, restated as a table. All
`set-status` cells additionally carry the verb-level rule that any
transition **out of** IN-REVIEW requires `--note` carrying the owner's
verdict `spec:§6.2`. `LABEL` is a column because it is in the status
vocabulary the column's CHECK declares `spec:§5` and `set-status <id>
<STATUS>` takes an unenumerated `<STATUS>` positional `spec:§6.2` — so
the pair is addressable, and the matrix decides it.

| From \ Event | `set-status … OPEN` | `… IN-REVIEW` | `… NEEDS-TRIAGE` | `… DONE --note` | `… WONT-DO --note` | `… DUPLICATE --dup-of` | `… LABEL` | `reopen --why` | Provenance |
|---|---|---|---|---|---|---|---|---|---|
| OPEN | `self`; `SS-2` | `→ IN-REVIEW` | `→ NEEDS-TRIAGE` | `→ DONE`; note required by CHECK, refusal shape per §6.3: `DONE requires --note (what closed it)`, exit 1 | `→ WONT-DO`; note required by CHECK | `→ DUPLICATE`; `--dup-of` required by CHECK; also writes the `duplicates` link; target must not be DUPLICATE (`X:verb`, re-checked by R7) and must not be the task itself (CHECK) | `X:matrix` — LABEL is in no clause as a `NEW.status` | not a terminal state, so `reopen`'s stated domain does not cover it; the matrix permits OPEN→OPEN, so nothing in the schema refuses: `SS-3` | spec:§5, §5.5, §6.2, §6.3 |
| IN-REVIEW | `→ OPEN`, `--note` required (trigger `tasks_inreview_exit_note`) | `self`; note that the exit-note trigger does **not** fire here — its target list is OPEN/NEEDS-TRIAGE/DONE/WONT-DO/DUPLICATE; `SS-2` | `→ NEEDS-TRIAGE`, `--note` required | `→ DONE`, `--note` required; the one note serves both duties (verdict + closure reason) and is written as both | `→ WONT-DO`, `--note` required, same double duty | `→ DUPLICATE`, `--note` and `--dup-of` required | `X:matrix` — and the refusal is the *transition* one, not the note one: LABEL is excluded from `tasks_inreview_exit_note`'s NEW-status list, deliberately, so `tasks_transition` reports this pair "regardless of firing order" (SQLite trigger order being no documented contract) | `SS-3` | spec:§5, §6.2 |
| NEEDS-TRIAGE | `→ OPEN` | `→ IN-REVIEW` | `self`; `SS-2` | `→ DONE`, note required | `→ WONT-DO`, note required | `→ DUPLICATE`, `--dup-of` required | `X:matrix`, as above | `SS-3` | spec:§5, §6.2 |
| DONE | `X:verb` — `set-status` refuses terminal→OPEN, that being `reopen`'s job; §6.3 gives the message shape: `DONE -> OPEN goes through 'reopen --why' (reopens are always explained)`, exit 1. The **schema permits this edge** — see `T-10` | `X:matrix` | `X:matrix` | `self`; `SS-2` | `X:matrix` | `X:matrix` | `X:matrix` | `→ OPEN`; clears `dup_of` and the duplicates link; logs a `reopen` event; `X:terminal` when the task is homed to a terminal epic, the refusal naming `edit <id> --detach` as the repair | spec:§5, §6.2, §6.3, §6.4 |
| WONT-DO | `X:verb`, as for DONE | `X:matrix` | `X:matrix` | `X:matrix` | `self`; `SS-2` | `X:matrix` | `X:matrix` | `→ OPEN`, as for DONE | spec:§5, §6.2 |
| DUPLICATE | `X:verb`, as for DONE | `X:matrix` | `X:matrix` | `X:matrix` | `X:matrix` | `self`; `SS-2` | `X:matrix` | `→ OPEN`; clears `dup_of` **and** the duplicates link — the only remover of that link, and what keeps R7's one-to-one rule true across a reopen | spec:§5, §5.6, §6.2 |
| LABEL | `X:matrix` | `X:matrix` | `X:matrix` | `X:matrix` | `X:matrix` | `X:matrix` | `self` — LABEL is **named** in no clause, but the matrix's first clause, `OLD.status = NEW.status`, names no status at all and so admits this pair implicitly; verb behaviour `SS-2` | `X:matrix` — LABEL appears in no clause as a `NEW.status`; LABEL is not terminal either, so `reopen`'s stated domain does not cover it and what the verb does before the matrix is `SS-3`, as in the three non-terminal rows above | spec:§5, §5.5 |

LABEL is **named in no clause of the matrix**, in either direction: it can
be neither entered nor left by any UPDATE. The one pair the trigger accepts
is the status-agnostic self-edge `OLD.status = NEW.status`, which mentions
no status and therefore covers LABEL→LABEL without naming it. LABEL is
reachable exactly once, at creation, via `create --label` (or `import`)
`spec:§5`, `spec:§5.5`, `spec:§6.2`.

#### 5.5.2 Status-preserving events

Each column below covers the operations named in its header, and every
cell states what holds for **all** of them; where the specification gives
one of the paired operations no status guard at all, the cell says so
rather than inheriting its sibling's description. The `edit` field column
covers §6.2's single `edit` row, whose six field flags — `--title`,
`--goal`, `--note`, `--dod`, `--consumes`, `--produces` — carry **one**
description between them: "Corrections/re-homing; old→new logged. Never
statuses" `spec:§6.2`. The description therefore holds identically for
each flag; which flags name a column a *task* declares is not enumerated
per entity type.

| State | `park --why` | `unpark` | `edit` field flags (all six) | `edit --epic SLUG` | `edit --detach` | `rel add` (as target of depends/supersedes) | `rel rm` (removing such an edge) | `link` | `unlink` | Provenance |
|---|---|---|---|---|---|---|---|---|---|---|
| OPEN | sets `parked` = reason; the task leaves `ready` **and** `prime`'s triage queue but keeps its status | clears `parked` | fields rewritten, old and new values logged; `edit` never touches statuses | re-homes; `X:terminal` if the target epic is terminal | clears `epic`; allowed even when the epic is terminal | allowed; `rel add` refuses cycles in `depends`/`supersedes` and targets in LABEL or DUPLICATE | that `rel rm` carries no status guard at any status, and what it does when the named edge does not exist, are both `SS-38` | allowed; the file must exist unless the class is ephemeral, else `X:verb` per §6.3 (`file not found: …`, exit 1) | that `unlink` carries no status guard at any status, and what it does when the named link does not exist, are both `SS-38` | spec:§5.5, §5.6, §6.2, §6.3, §6.4 |
| IN-REVIEW | `X:check` — `parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')` | the CHECK forbids parking here, so the effect already holds; `SS-35` | as above | as above | as above | allowed (an IN-REVIEW target is in neither refused status) | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §6.2 |
| NEEDS-TRIAGE | sets `parked`; the task leaves the triage queue while keeping NEEDS-TRIAGE | clears `parked` | as above | as above | as above | allowed | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §6.2 |
| DONE | `X:check` | the CHECK forbids parking here, so the effect already holds; `SS-35` | as above | as above | as above | **allowed** — `rel add` refuses depends/supersedes targets in DUPLICATE or LABEL only, so DONE is an accepted target | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §5.6, §6.2 |
| WONT-DO | `X:check` | `SS-35`, as above | as above | as above | as above | allowed — accepted target, as DONE | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §5.6 |
| DUPLICATE | `X:check` | `SS-35`, as above | as above | as above | as above | `X:verb` — a DUPLICATE target is refused because it "masks its canonical" | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §5.6 |
| LABEL | `X:check` | `SS-35`, as above | as above | as above | as above | `X:verb` — a LABEL target is refused because "a LABEL can never become terminal" | as above — no guard, `SS-38` | as above | as above — no guard, `SS-38` | spec:§5.5, §5.6 |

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
DONE/WONT-DO/DUPLICATE, id ASC); `show <ref>`, which also lists the task's
linked artifacts as `class[@scope]:relpath (role)`, archived marked
`(role, archived)`, ordered class → scope → relpath; `log <ref> [--limit
N]` `spec:§5`, `spec:§6.2`. LABEL rows are hidden from `list` and `ready`
and reachable via `--labels`; `v_backlog` excludes them `spec:§5`,
`spec:§5.5`. `prime` exposes `ready[]`, `triage[]` (the NEEDS-TRIAGE
queue, parked tasks excluded), `in_review[]`, and `totals{}` carrying the
full count of every list plus `parked` — the capped lists are capped at
`prime_cap` (default 20) in id ASC order, and `totals{}` is the
authoritative count `spec:§6.2`, `spec:§11.1`. R13 (advisory) reports OPEN
tasks with no **live** `home` link, an archived home not counting
`spec:§7`.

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
(`SS-18`, the same silence the artifact link tables sit in). Inside that
scope, raw SQL is the only producer the specification names for such an
edge `spec:§5`, `spec:§5.6`, `spec:§6.2`, `spec:§10`. The md-table
enumeration is what this reference §10's producer table records.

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
   `reopen` — `rel` does not offer the type `spec:§5.6`; (c) `duplicates`
   ⇔ `dup_of`, one-to-one, re-checked by R7 `spec:§7`; (d) no cycles in
   `depends`/`supersedes`, refused by `rel add` and reported by `rel
   cycles` `spec:§5.6`, `spec:§6.2`.
5. **Creation** — `rel add <id> <depends|relates|supersedes> <id>
   [--note]`; `set-status … DUPLICATE --dup-of` for the fourth type
   `spec:§6.2`.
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
`spec:§5.6`.

#### 5.6.1 Observation

`rel tree <id>`, `rel cycles`, `show <ref>`; R7 in `verify` `spec:§6.2`,
`spec:§7`.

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
   `(class, scope) → path_dictionary(class, scope)` `spec:§5.8`.
4. **Invariants** — (a) an artifact cannot exist outside a registered
   (class, scope) — the composite FK, enforced per-connection by the DSN
   pragma and re-checked by `foreign_key_check` in Stage 0 `spec:§5`,
   `spec:§7`; (b) `link` refuses a relpath that does not resolve **inside**
   its class(+scope) registered root — no `..` escapes — because root
   registration is what retention and R3 reason about `spec:§6.2`; (c) R3
   requires every **non-archived** artifact of a **non-ephemeral** class to
   resolve on disk `spec:§7`; (d) a **dispatch** invariant the reference
   grammar must keep: `link archive|unarchive` keyword dispatch "is
   unambiguous by construction" because §4's grammar cannot produce the
   bare tokens `archive`/`unarchive` — refs are `#`-prefixed, numeric, or
   class/`epic:`-prefixed — and this is stated as an invariant the grammar
   must preserve, not as an accident of today's token set `spec:§6.2`,
   `spec:§4`.
5. **Creation** — implicitly, by `link <id|epic:SLUG>
   <class[@scope]:relpath> --role R`: no `artifact` verb exists in the
   catalog, so `link` is the only candidate producer, and the
   specification does not say so in as many words (`SS-11`). The file must
   exist at link time — exit 1 otherwise, message shape per §6.3 — unless
   the class is ephemeral, in which case links are existence-exempt by
   design and `stale` ignores them `spec:§6.2`. What `link` does when the
   natural key `UNIQUE (class, scope, relpath)` already holds a row is
   `SS-38`. Whether `import` can create artifacts is `SS-18`.
6. **Deletion** — impossible: `artifacts` is an entity table with a BEFORE
   DELETE refusal trigger `spec:§5`. `unlink` removes the *link*, not the
   artifact row.
7. **Lifetime** — permanent once created; archiving is the disposal route.

#### 6.1.1 State transitions

| From \ Event | `link archive <ref>` | `link archive --force` | `link unarchive <ref>` | `unlink` | `paths move` re-roots the class | file deleted on disk | Provenance |
|---|---|---|---|---|---|---|---|
| live (`archived=0`), not a `home` | `→ archived` | `→ archived` | a repeat whose effect already holds; `SS-35` | link row removed; the artifact row stays live | stays live — the row stores a class-relative `relpath` against a `(class, scope)` whose **root** moved, so what changes is where the relpath resolves, not the row's state. Whether any artifact-side record changes at all is `SS-39` | R3 red while the artifact is live and its class non-ephemeral | spec:§5.8, §6.2, §7 |
| live, is a **live `home`** of a task or epic | `X:verb` — warns and requires `--force` | `→ archived` | a repeat whose effect already holds; `SS-35` | link row removed | stays live, as above; `SS-39` | R3 red, as above; R13 additionally reports an OPEN task whose only home is gone | spec:§6.2, §7 |
| archived (`archived=1`) | a repeat whose effect already holds; `SS-35` | a repeat whose effect already holds; `SS-35` | `→ live`; that this direction carries no guard at all — no `--force`, no live-`home` warning, no status condition — is `SS-47` | link row removed | stays archived, as above; `SS-39` | **not checked**: R3 stops checking an archived artifact's existence, which is exactly why R13 counts live homes only | spec:§6.2, §7 |

`paths move CLASS[@SCOPE] NEWROOT [--with-files]` is in the table because
it is the one event that changes what an artifact row *means* without
touching it: it re-roots the class, performing the filesystem move via
`git mv` inside a git repository (renaming **and** staging) or a plain
rename otherwise — "no red window either way" `spec:§6.2`. What the
specification states is the dictionary-row change and the file move; what
it does not state is whether anything on the artifact side is recorded
(`SS-39`). The `git mv` call is one of the two classes the accepted
decision record keeps in scope: the roots it passes come from the
repository's own dictionary, and they must reach the subprocess as data
rather than as options `adr:0001`.

> **Not to be confused.** Archived is not deleted, and an archived home is
> not a home. "History is moved, never deleted" `spec:§1`; R3 stops
> checking an archived artifact, so counting an archived home as a home
> "would let an OPEN task hold a home pointing at a deleted file with no
> signal anywhere" `spec:§7`.

#### 6.1.2 Observation

`show <ref>` in both directions: an artifact lists its
linked tasks and epics (reverse lookup), a task or epic lists its linked
artifacts (forward lookup, also in `epic show`, text and `--json`), ordered
class → scope → relpath, with archived ones marked `(role, archived)`
`spec:§6.2`. `stale [--since REF] [--quiet]` intersects git-changed files
with the resolved non-ephemeral artifact links of **non-terminal** work,
path ASC `spec:§6.2`; `prime.stale[]` carries it, capped `spec:§11.1`.
`stale`'s `--since` default when the verb is invoked bare is `SS-42`.
`--since REF` is the third surface at which a value this document tracks
reaches a `git` subprocess, and the only one whose value is **caller- or
hook-supplied** rather than repository-supplied — the generated pre-commit
passes the literal `selftracked stale --since HEAD` `spec:§9`. It
therefore sits **outside** the accepted decision record's class-1 scoping
as written: that class covers *repository*-supplied values reaching `git`
as an option rather than as data, the classes being kept in scope because
they are reachable from verbs run without electing to execute repository
state `adr:0001`. Whether the same argument-injection concern nonetheless
reaches a caller-supplied ref is not a question the record answers.

### 6.2 E-ALINK — Task↔artifact and epic↔artifact link

1. **Identity** — `(task, artifact)` and `(epic, artifact)` respectively;
   one role per pair `spec:§5.8`.
2. **Purpose** — attribution: which artifact plays which role for which
   work item.
3. **Attributes & constraints** — `role` from a **closed vocabulary**
   (CHECK): `home`, `origin-research`, `evidence`, `grounding`,
   `decision-package`, `adr`, `workdir`, `output`, `report`, `run`; plus a
   free-prose `note` `spec:§5.8`. Both tables are wholly foreign-keyed:
   `task_artifacts.task → tasks(id)` and `.artifact → artifacts(id)`;
   `epic_artifacts.epic → epics(slug)` and `.artifact → artifacts(id)`
   `spec:§5`. As everywhere, FKs are the per-connection tier — DSN pragma
   on, `foreign_key_check` in Stage 0 `spec:§1.1`, `spec:§7`.
4. **Invariants** — (a) several `home` roles are legal for one work item;
   (b) a dangling home is unrecordable, the artifact having to exist to be
   linked — a claim qualified by the ephemeral-class exemption, see `T-4`;
   (c) story-level attribution does not exist in v0: it rides in worklog
   and note text, and `story_artifacts` is a named deferral
   `spec:§5.8`, `spec:§17`; (d) pointers to non-file targets (a worklog
   row, a prose section) are notes, not links — a documented limitation
   `spec:§5.8`.
5. **Creation** — `link <id|epic:SLUG> <class[@scope]:relpath> --role R`
   `spec:§6.2`. The primary key is `(task, artifact)` / `(epic, artifact)`
   with `role` an ordinary column, so a pair can hold exactly one role;
   what `link` does when the pair already exists and the new `--role`
   differs is `SS-38` `spec:§5.8`.
6. **Deletion** — `unlink`; the link tables carry no delete trigger, by
   the same reasoning as E-TLINK `spec:§5`. What `unlink` does when the
   named link does not exist is `SS-38`.
7. **Lifetime** — until unlinked; unaffected by the linked work item
   reaching a terminal state, and explicitly still creatable on a terminal
   epic `spec:§6.4`.

Not stateful: a link row exists or does not.

#### 6.2.1 Observation

`show`, `epic show`, `stale`; R3 and R13 `spec:§6.2`, `spec:§7`.

### 6.3 E-PATH — Path-dictionary row

1. **Identity** — `(class, scope)`, the composite primary key; scope
   defaults to `''` for single-root classes `spec:§4`, `spec:§5.2`.
2. **Purpose** — map an artifact class (optionally scoped) to a
   repo-relative root, so that "moving a directory is a one-row update"
   and "references were never paths" `spec:§1`, `spec:§12`.
3. **Attributes & constraints** — `root`; `ephemeral` ∈ {0,1} default 0
   (CHECK); `note` `spec:§5.2`.
4. **Invariants** — (a) it is the FK target of `artifacts(class, scope)`,
   so a class must be registered before anything can be filed under it
   `spec:§5.8`; (b) R2 requires every path root to exist `spec:§7`;
   (c) scope roots **should** be disjoint per class — `paths set` warns
   when two scopes of the same class overlap, which is a warning and not a
   refusal; different classes nesting is normal and silent, and the seed
   itself does it (`work/runs` and `work/reports` under `work`)
   `spec:§5.2`.
5. **Creation** — the `init` seed, default scope: `research →
   docs/research`, `adr → docs/decisions`, `workdir → work` (ephemeral),
   `run → work/runs` (ephemeral), `report → work/reports`; `init` creates
   every root so that a fresh repository verifies green. Further
   classes/scopes come from `paths set CLASS[@SCOPE] ROOT [--ephemeral]
   [--note]`. Five recommended opt-in classes are documented rather than
   seeded — `runbook`, `guide`, `rfc`, `src`, `external`, named in the
   class READMEs `init` writes, registered via `paths set` when a project
   needs them (D14: seed kept minimal, the rest documented) `spec:§9`. §5.2
   names only `src` among them, and only as an example of what an adopter
   adds `spec:§5.2`.
   `import` can also insert path-dictionary rows — one row per (class,
   scope), and the import counts line names them `spec:§6.2`, `spec:§10`.
6. **Deletion** — impossible: `path_dictionary` is an entity table with a
   BEFORE DELETE refusal trigger `spec:§5`.
7. **Lifetime** — permanent.

Not stateful in status terms; the mutable field is `root`. `paths move
CLASS[@SCOPE] NEWROOT [--with-files]` re-roots the class, performing the
move via `git mv` when in a git repository (renaming **and** staging), else
a plain rename — "no red window either way" `spec:§6.2`. Whether `paths
set` against an existing (class, scope) re-roots, refuses, or duplicates
`paths move` without `--with-files`, and whether `ephemeral`/`note` are
mutable afterwards, is `SS-16`.

> **Not to be confused.** `ephemeral` is a property of the **class**, not
> of the artifact. It exempts links in that class from the write-time
> existence check and from `stale`, and it is what a future `gc` would
> sweep — with the stated exclusions for non-ephemeral roots nested inside
> ephemeral ones and for durable link roles `spec:§6.2`, `spec:§17`.

#### 6.3.1 Observation

`paths ls` `spec:§6.2`; R2 in `verify` `spec:§7`.

### 6.4 E-META — `meta` row

1. **Identity** — `key TEXT PRIMARY KEY` `spec:§5.1`.
2. **Purpose** — instance facts plus tool configuration. **There is no
   config file**: configuration is `meta` rows edited via `config`
   `spec:§5.1`, `spec:§9`.
3. **Attributes & constraints** — `value TEXT NOT NULL`. Two populations.
   *Configuration keys*, a closed list in schema v1 — `production_globs`,
   `idle_days`, `prime_cap` — edited only via `config set`, values
   validated (`idle_days`/`prime_cap` positive integers,
   `production_globs` parseable globs), events-logged. Each has exactly one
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
   non-negative integer, and **= 0 in schema v1** — no verb can write it,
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
   because neither walks a verb. (i) `init` seeds the system rows
   (`schema_version`, `events_archived_through = 0`) — **and only those**:
   §9's list of what `init` writes names no configuration key, which is
   where `SS-45` sits `spec:§9`. (ii)
   `config set` writes the configuration keys `spec:§6.2`. (iii) `epic
   close` writes `active_verb` `spec:§5.1`. (iv) The two whole-database
   builders, which populate `meta` without walking any of those verbs:
   `load` inserts every `meta` row the dump carries and **refuses** a dump
   whose `meta` lacks `schema_version` or `events_archived_through` (a
   missing row passes the grammar whitelist, so the required-rows check is
   explicit) or whose `schema_version` disagrees with the header
   `spec:§8.5`, `spec:§8.1`; and the §8.6 migration rebuild produces a
   fresh DB at DDL(N) whose `user_version` is N, which §3.1 requires `meta`
   to mirror — §8.6 does not itemize which step writes the row
   `spec:§3.1`, `spec:§8.6`.
6. **Deletion** — `meta` is **not** in the list of entity tables that
   carry a no-delete trigger (`tasks`, `epics`, `stories`,
   `epic_criteria`, `artifacts`, `path_dictionary`), which is what lets
   `epic close` delete `active_verb` inside its transaction `spec:§5`,
   `spec:§5.1` — but the same comment ends "every other table: a BEFORE
   DELETE refusal trigger", which read literally covers `meta` and would
   make that deletion impossible: `T-1`.
7. **Lifetime** — the tracker's lifetime, except `active_verb`, whose
   lifetime is one `epic close` transaction.

#### 6.4.1 State transitions — the one stateful key

Only `active_verb` has states; every other key holds a value the tracker
overwrites or never writes at all.

| From \ Event | `epic close` begins | `epic close` commits | crash mid-close | any close-stamping UPDATE without it | Provenance |
|---|---|---|---|---|---|
| `active_verb` absent | `→ present` (`'epic-close'`), inside the transaction | `n/a` — a commit cannot follow a transaction that never wrote the key | `n/a` — nothing to roll back | trigger `epics_close_gate` aborts: `CLOSED/close_sweep are written only by epic close`, exit 1 | spec:§5, §5.1 |
| `active_verb` present | `n/a` — the key exists only inside a running close, and a second close cannot begin inside it under the single-writer lock | `→ absent` (deleted in the same transaction) | `→ absent` — the rollback removes it | the gate passes; this is the sanctioned window | spec:§3.1, §5.1 |

#### 6.4.2 Observation

`config ls` for the configuration keys `spec:§6.2`. The
system keys surface indirectly: `schema_version` through the dump header
and `prime.migrated`, `events_archived_through` through R9, `active_verb`
through nothing at all — it never reaches a dump `spec:§5.1`,
`spec:§8.1`, `spec:§11.1`.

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
   themselves events-marked `spec:§5`, `spec:§6.2`. `detail` inherits the
   second: control characters are refused at write time `spec:§8.1`.
4. **Invariants** — (a) **no UPDATE, no DELETE** (the same trigger pair as
   `worklog`; the message text for the events pair is not given —
   `SS-26`) `spec:§5`; (b) every `events.entity` must resolve, grammar and
   existence — R8 — **except** the instance-scoped `paths`, `config` and
   `gate-skip` events, whose entity carries the affected token verbatim (a
   dictionary row or a configuration key has no §4 form; a gate skip has
   no entity at all and carries a fixed instance token); R8 skips those
   three **by event type** `spec:§5.9`, `spec:§7`; (c) the `detail`
   contract: the verb's human-readable payload **verbatim** — for status
   transitions the `--note` text, for `story` events the block reason or
   unblock resolution — except `edit`, whose changed field names and
   old→new values are **each bounded to a short stated prefix** (marked
   `'…'`), because "edit is ungated and its fields are unbounded prose".
   The full new value lives in the entity row and every committed dump,
   the full old value in the prior committed dump: "events carry pointers,
   not archives", with the stated limitation that a value overwritten twice
   within one session survives only as its bounded prefix `spec:§5.9`;
   (d) events are the ratification record, because they are append-only
   where `status_note` is overwritten `spec:§5.9`.
5. **Creation** — inside the same transaction as the mutation, by every
   write verb (`spec:§6.1`'s write sequence: transaction = mutate +
   events). `import` writes an events row **per terminal entity** — each
   DONE/WONT-DO/DUPLICATE task, each CLOSED/DISSOLVED epic — because R12
   matches per entity and "a single batch summary row would leave every
   imported terminal state red"; plus a **per-epic** import events row
   whose detail carries the compact per-worklog-row date-source map, in
   worklog seq order, deterministic so two imports of the same file
   byte-agree `spec:§6.2`, `spec:§10`. The verb → event-type mapping **as a
   whole** — as against the fragments §5.9, §6.2 and §7 do state — is
   `SS-7`.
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
takes when the flag is omitted is `SS-41`; `STATE.md`'s last-10-events
section `spec:§6.2`; the dump's tail, where a
status flip diffs as two lines — state row plus events row `spec:§8.2`;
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
   when the table has rows `spec:§7`.
5. **Creation** — by SQLite on first insert into an AUTOINCREMENT table;
   on `load`, "loading rows with explicit ids sets the AUTOINCREMENT
   high-water marks automatically", which is why the dump needs no sequence
   data `spec:§8.1`.
6. **Deletion** — not addressed; no trigger is declared over it
   `spec-silent: inferred, needs ratification` (`SS-17`).
7. **Lifetime** — the database file's lifetime; it does **not** survive
   into the dump — "`sqlite_sequence` is not serialized at all" `spec:§8.1`.

Not stateful. One reserved D7-era behaviour is stated and inactive at
schema v1: `load` seeds the events high-water to `max(boundary, MAX(live
seq))`, covering a dump whose events were all archived, where zero live
rows give the explicit-id mechanism nothing to work with `spec:§8.2`.

#### 6.6.1 Observation

R9 only; no verb prints it `spec:§7`.

## 7. The instance and its local files

These seven entities have identity and lifetime without a table of their
own. They are where the tracker meets the filesystem, and therefore where
`adr:0001`'s boundary applies: the layout of a repository is not defended
against the repository itself, and a verb that follows a symlinked path in
a clone the operator chose to run the tool inside is not treated as a
vulnerability `adr:0001`.

One property four of the cards below assert has a single named producer,
stated here rather than four times: `db.sqlite`, `dump.hash`,
`skip-pending` and `instance.salt` are gitignored **because `init` writes
the `.gitignore` entries** — the same act that creates the seeded roots,
the scaffold documents and the hooks `spec:§9`. Nothing else makes them
untracked, and a tracker whose `.gitignore` entries were removed would
publish all four.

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

| From \ Event | `prime` | any other verb | verb run from a subdirectory | `cp`-class copy of the tree | directory moved or renamed | `.selftracked/` deleted | Provenance |
|---|---|---|---|---|---|---|---|
| no tracker in the working directory | `X:verb`, exit 1, code `not-found`; where an **ancestor** holds one, the message **names that root** relative to the working directory and **does not mention `init`**; where none exists anywhere up the tree, the present message stands verbatim, `init` advice included | same refusal — the resolution rule binds every verb | this is that case: the verb refuses and never operates on the ancestor tracker, a **named deferral, not a refusal on merit** | `n/a` — the copy of a tree with no tracker still has no tracker; nothing about this state changes | `n/a` — likewise, a move changes a path the state does not depend on | `n/a` — there is no `.selftracked/` here to delete; this row is where the other rows' deletions land | spec:§6.1, §9 |
| tracker present, digest computable | reports `instance` as the first field of the payload struct, immediately before `epics_active[]`; first token of the first line in the human digest | the field is `prime`'s alone — no other verb is stated to carry it (`SS-19`) | the refusal **carries no digest**: its preimage is a salt file the walk promises not to read, and only `prime` may create an absent one | the copy stays in this row with a **different digest**: the salt travels but the path half differs, which is the whole design | the digest changes here too; it is explicitly not stable under a move or rename | `n/a` — the state's precondition is that a tracker is present; deleting it lands in row 1 | spec:§6.1, §11.1 |
| tracker present, path unresolvable | field **omitted** | `n/a` — no other verb carries the field, so there is nothing for an unresolvable path to omit | as above | `n/a` — the copy's own path is a different resolution question, answered by whichever of these rows applies to it | `n/a`, for the same reason | `n/a` — lands in row 1, as above | spec:§11.1 |
| tracker present, salt unreadable or unwritable (read-only checkout, permission error, full filesystem) | field **omitted**; no fallback digest | `n/a`, as above | as above | `n/a`, as above | `n/a`, as above | `n/a` — lands in row 1, as above | spec:§11.1 |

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

| From \ Event | `prime` | `init` | any other verb | `git` operations | `cp`-class copy | Provenance |
|---|---|---|---|---|---|---|
| absent | `→ present` (generated from a cryptographic random source) | stays absent — creation at `init` was explicitly rejected | stays absent; the field is simply omitted, no verb creating it | stays absent — gitignored, so a fresh clone has none | `n/a` — there is no file to copy; the copy is likewise absent, so the copy starts in this same row | spec:§6.1, §9, §11.1 |
| present | read; digest computed | untouched (`init` does not overwrite — `SS-23`) | read where the verb needs it; no verb but `prime` writes it | untracked, so never committed and never pulled | copied verbatim; the digest still changes, the path half differing | spec:§6.1, §11.1 |
| present but unreadable/unwritable | digest field **omitted**, no fallback | as above | as above | as above | as above | spec:§11.1 |

#### 7.2.2 Observation

Never printed; only its effect (the digest's presence or absence) is
visible `spec:§11.1`.

### 7.3 E-DB — Tracker database and its schema version

1. **Identity** — the file `.selftracked/db.sqlite`, gitignored; stamped
   with `application_id` = the project magic and `user_version` = the
   schema version, the latter mirrored in `meta` `spec:§3.1`, `spec:§9`.
2. **Purpose** — the local truth. "The DB is the local truth; a crash
   between steps leaves derived files stale, and the next write (or
   pre-commit hook) regenerates them" `spec:§8.3`.
3. **Attributes & constraints** — all tables `STRICT`, and **nine of the
   twelve the schema declares are additionally `WITHOUT ROWID`**: `meta`,
   `path_dictionary`, `epics`, `epic_criteria`, `task_links`, `stories`,
   `worklog`, `task_artifacts`, `epic_artifacts`. The three that keep a
   rowid are exactly the three declaring `id`/`seq INTEGER PRIMARY KEY
   AUTOINCREMENT` — `tasks`, `artifacts`, `events` — which is what
   populates E-SEQ and why E-SEQ has three rows and not twelve `spec:§5`.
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
   `spec:§3.1`; (b) one carve-out: the §8.6 migration-lock connection uses
   fail-fast lock acquisition (`busy_timeout=0`, jittered retries at the
   gate level, the same 5000 ms budget and BUSY-exits-2 contract), because
   SQLite's busy handler holds the SHARED lock it already acquired while
   waiting and under `locking_mode(EXCLUSIVE)` even a FAILED `BEGIN` keeps
   that lock until close, so "two racing gates deadlock or starve
   permanently (observed empirically at S11)" `spec:§3.1`; (c) the schema
   carries the gates — CHECKs, the WIP unique index, STRICT types, NOT
   NULL bind any process; FKs bind per-connection; triggers bind the
   driver's connections and casual raw writes but not a deliberate
   INSERT-path writer `spec:§1.1`.
5. **Creation** — `init`; or `load`, which builds the new database in a
   temp file and atomically renames, so "interrupted builds never land"
   `spec:§8.3`, `spec:§9`.
6. **Deletion** — not a verb's job; abandonment is deleting the directory
   `spec:§16`. `load --force` is "the only operation that discards local DB
   state" and prints the divergence summary first `spec:§8.3`.
7. **Lifetime** — per machine, never tracked; file-sync services must
   exclude `.selftracked/db.sqlite*` and the sidecar because they are
   per-machine, and §8.6's automatic session-start migration makes a
   file-synced database "actively dangerous: two devices can race the
   EXCLUSIVE rebuild and the sync service manufactures conflict copies"
   `spec:§8.4`.

#### 7.3.1 State transitions — the version gate

Every verb — read verbs included — begins with the version gate, and it
runs **before** the §8.4 divergence check. The gate is two ordered
comparisons: (i) the tracked dump's header `schema_version` against the
binary's N; then (ii) the database's `user_version` against N
`spec:§8.6`. Events below are the gate's outcomes plus the migration's own
steps.

The three gate-(ii) columns **partition** `user_version`: exactly one of
`< N`, `= N`, `> N` holds for a given database, so the other two are `n/a`
on every row and the cells say only which one applies.

| From \ Event | gate (i): dump header newer than N | gate (ii): `user_version` < N | gate (ii): `user_version` = N | gate (ii): `user_version` > N | migration commits, rename succeeds | migration commits, rename **fails** | crash between commit and rename | a second verb arrives during the swap | Provenance |
|---|---|---|---|---|---|---|---|---|---|
| absent (fresh clone) | hard **exit 2** refusal naming the required upgrade; `load` inside the SessionStart chain refuses here and the static error JSON is all the session sees | `n/a` — `load` on a fresh clone has no DB to gate: (i), then rebuild | `n/a` — no `user_version` exists to equal N; the whole gate-(ii) comparison is skipped | `n/a`, same reason | `→ current` — this is `load`'s own build-in-a-temp-file-then-rename, whose interrupted builds never land | `n/a` — the §8.6 migration does not run on a fresh clone; the rebuild is `load`'s | `n/a`, same reason | `n/a`, same reason | spec:§8.3, §8.5, §8.6, §11.1 |
| current (`user_version` = N) | hard exit-2 refusal, forward-only, permanently — "an unknown version means the tool MUST NOT operate on that repository"; `prime` reports the same condition non-fatally as `dump_requires_newer_binary` | `n/a` — this row *is* the `= N` case; the comparison cannot also be `<` | proceed | `n/a`, same reason | `n/a` — no migration is triggered from a current DB, so there is no rename to succeed | `n/a`, same reason | `n/a`, same reason | `n/a`, same reason | spec:§8.6, §11.1 |
| behind (`user_version` < N) | the dump check runs first and refuses regardless | **migrate**: hydrate rows, then the transform chain `T_k`, then a fresh DB built from DDL(N) in a temp file, then Stage-0 plus the §8.5 load battery, then the atomic rename, after which the verb reopens on a connection appropriate to itself; a **read** verb drops `query_only`, takes the EXCLUSIVE lock, migrates, then reopens read-only | `n/a` — this row *is* the `< N` case | `n/a`, same reason | `→ current`; then, **only if** the §8.4 sidecar arm (snapshotted before the swap) finds no external change, re-serialize with the current serializer and update the sidecar; in the externally-changed state the migration stays **DB-side only** | the mark is restored to `K`, so "the next verb simply re-migrates — never a forced discard" | `→ negative-marked` — the mark the winner wrote before renaming persists | it blocks on the lock, then re-checks `user_version` on its own handle, sees the outcome and proceeds read-only | spec:§8.4, §8.6 |
| ahead (`user_version` > N — a crashed newer-binary migration plus a downgrade) | refusal as above | `n/a` — this row *is* the `> N` case | `n/a`, same reason | **fails closed** with the same forward-only refusal rather than operate a schema this binary has never seen | `n/a` — the refusal is terminal for this binary; no migration runs, so no rename | `n/a`, same reason | `n/a`, same reason | `n/a`, same reason | spec:§8.6 |
| negative-marked (`-K`, superseded file or swap in flight) | gate (i) is the **first** of the two ordered comparisons and does not read `user_version` at all, so a newer dump header still refuses here first, exit 2, forward-only | `-K` is arithmetically below N, yet the mark rule mandates the **exit-2 retryable refusal** naming `load --force` rather than a migration; the step that discriminates a mark from an ordinary older version is implied, not stated: `T-15` | `n/a` — a negative mark is never equal to N (schema versions start at 1) | `n/a` — a negative mark is never above N | `→ current` — the marked file is the *superseded* one, which the successful rename replaces with the DDL(N) build | `→ behind` — the same failure path restores the mark to `K`, so the next verb simply re-migrates, never a forced discard | every verb **refuses exit 2** with a retryable message naming `load --force` as the last-resort rebuild | a BUSY surviving the `busy_timeout` budget exits 2 with a hint that another process may be migrating — retry | spec:§8.6 |

Migration is **automatic, with no user-facing `migrate` command**; the
notice line always goes to stderr and no output-limiting flag suppresses
it, and `prime` additionally reports `"migrated": "vK→vN"` in its JSON
`spec:§8.6`. The INSERT-firing gates bind hydration too: transforms must
emit rows in serializer PK order, and any transform that renumbers or
splits worklog rows must re-emit each epic's seq contiguously or the
rebuild aborts on `worklog_seq_contiguous` `spec:§8.6`. v0 ships schema
version 1 and the machinery is policy — "the first transform is written
when version 2 exists" `spec:§8.6`.

> **Not to be confused.** A **read** verb can rewrite the database — and
> this is not a contradiction in the specification, though it reads like
> one at first. §6.1 scopes the read-verb contract to the verb's own body
> and discloses the escalation in the same sentence: "the same §8.6 version
> gate runs first and may escalate into a migration (which rewrites DB and
> dump); **the verb's own body then** runs `query_only`, no side effects on
> tracker state — with exactly one named exception", the salt. So the
> exception count is about the body, and the gate is disclosed rather than
> omitted; "the first post-upgrade `prime` (SessionStart) migrates, not
> just the first write" `spec:§6.1`, `spec:§8.6`. Recorded as `T-5` and
> **withdrawn — misfiled** on that reading.

#### 7.3.2 Observation

No verb prints the database's state directly. It surfaces
as `prime.migrated`, `prime.dump_requires_newer_binary`, the stderr
migration notice, and `verify`'s Stage 0 (`integrity_check` plus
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
   its entry edges here rather than in the table below: a tracker sits in
   it before the first of those writers runs, and a fresh clone carries no
   sidecar at all, the file being gitignored `spec:§8.4`, `spec:§9`. No
   verb removes one (field 6), so any later entry into `absent` is an act
   outside the verb set. That `init` is named a writer of the sidecar
   while §9's list of what `init` creates names no `dump.sql` — and this
   file is defined as the hash of the last dump the database *produced or
   loaded* — is `T-19`.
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

| From \ Event | a write verb starts | `prime` | `dump` | `load` | `load --force` | a migration completes | `git pull` / checkout / hand edit of the tracked dump | crash between a dump write and the sidecar update | Provenance |
|---|---|---|---|---|---|---|---|---|---|
| sidecar **matches** the tracked dump | no external change is found, so the verb proceeds; its dump-regeneration tail rewrites the sidecar, `→ matching`. A DB `user_version` ahead of the tracked dump's header version is **migration-crash residue** (a crash between the DB swap and its re-dump), healed by re-running the re-dump | reports `"dump_divergence": false`; read-only, so the triple stands | re-serializes and rewrites the sidecar, `→ matching` | refuses — plain `load` "builds the DB when none exists and refuses any existing one" — and the triple stands | discards local DB state, printing the divergence summary first; the sidecar then records the loaded dump, `→ matching` | re-serializes with the current serializer, then updates the sidecar, `→ matching` | `→ mismatched-and-differing` — the tracked file moved while neither the sidecar nor the database did, so the regenerate-and-compare finds bytes that differ; this is the "external change (covering crash-*plus*-pull too)" arm | `→ mismatched-but-regeneration-equal` — the tail writes dump and `STATE.md` **before** the sidecar hash, so an interruption in that window leaves a tracked dump the database still regenerates byte-for-byte | spec:§8.3, §8.4, §11.1 |
| sidecar **does not match**, regeneration from the DB **equals** the tracked file | crash residue between dump write and sidecar update: the verb **heals the sidecar and proceeds**, `→ matching` | same comparison, read-only; the triple stands | re-serializes and rewrites the sidecar, `→ matching` | refuses (a DB exists), as above | discards local DB state; the sidecar then records the loaded dump, `→ matching` | the arm the migration consults is the **sidecar arm alone**, snapshotted before the swap — it cannot tell crash residue from an external change, having no old-version serializer to regenerate with — so the migration stays **DB-side only** and the triple stands | `→ mismatched-and-differing` — the arriving dump is no longer what the database regenerates, which is precisely the compound §8.4 names, crash plus pull | stays here — a second interruption in the same window leaves the same pair of artifacts unequal in the same direction, and the state is defined by that comparison rather than by how often it was reached | spec:§8.3, §8.4, §8.6 |
| sidecar **does not match**, regeneration **differs** | the tracked dump changed under us (a `git pull`, a checkout) and writing would clobber it, so the verb **refuses**, naming **both** recoveries and the test that selects between them; the triple stands | reports `"dump_divergence": true` so a session starts knowing; read-only and safe while diverged | the sanctioned recovery for the **local-DB-is-good** direction: re-derives the dump from the database and rewrites the sidecar, `→ matching`. Which direction holds is the operator's call, not the verb's | refuses (a DB exists), as above | discards local DB state — **total loss if the local DB was the good side**; the sidecar then records the loaded dump, `→ matching` | the migration completes **DB-side only** and does **not** write the dump: "nothing may overwrite a pulled dump before the divergence is reconciled"; the triple stands | stays here — a further external rewrite still leaves the tracked file differing from what the database regenerates | `→ mismatched-but-regeneration-equal` — a write verb refuses in this state before writing, so the only producer that reaches a dump write here is the sanctioned recovery `dump`; interrupted after the dump and before the sidecar hash, it leaves a tracked file the database regenerates equal, which is this table's second row by definition | spec:§8.3, §8.4, §8.6 |
| sidecar **absent** | treated as divergent (safe default), so the regenerate-and-compare above decides which of the two preceding rows the verb is really in | treated as divergent | re-serializes and writes the sidecar, `→ matching` | on a fresh clone — no DB — this is `load`'s own path: it builds the database and writes the sidecar, `→ matching`; where a DB already exists, plain `load` refuses and the triple stands | discards local DB state; the sidecar then records the loaded dump, `→ matching` | the sidecar arm finds no match, so the migration stays **DB-side only** and the triple stands | stays absent — what is missing is the sidecar, and an absent sidecar is treated as divergent whatever the tracked dump does | stays absent — the step that did not run is the one that would have created it | spec:§8.3, §8.4, §8.5, §8.6, §11.1 |

The refusal's content is normative. Divergence "has **two directions**, and
they call for opposite, irreversible moves": if the tracked dump is the good
side (another machine's newer state arrived by a `git pull`), the recovery
is `load --force` then re-applying unsynced local writes through verbs; if
the **local database** is the good side (the working-tree dump was clobbered
by a checkout, a merge resolution or a hand edit), the recovery discards
nothing — `selftracked dump`, then `selftracked verify` (whose R1 names its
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
driver is shipped, deliberately" `spec:§8.4`. The exit code and JSON code of
the divergence refusal are not stated; §6.1's classes place it at exit 1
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

`prime.dump_divergence`; `verify`'s R1; the refusal itself `spec:§7`,
`spec:§8.4`, `spec:§11.1`. One reader sits outside the verb surface: the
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
4. **Invariants** — (a) `SELFTRACKED_SKIP=1` bypasses **only**
   selftracked's own gate and still writes the marker; the incumbent hook's
   own skip conventions are untouched `spec:§9`; (b) `git commit -n` skips
   the whole hook chain and writes **no** marker — the post-commit
   warn-only backstop (comparing the just-committed `dump.sql` blob against
   the sidecar) "is the only in-repo trace such a bypass leaves"
   `spec:§9`; (c) honest limit: the marker is **per-machine**, so "a skip
   followed by *nothing* is visible only on the machine that skipped"
   `spec:§6.2`.
5. **Creation** — `gate skip-mark`, called by the pre-commit skip path; if
   the call fails the hook prints `selftracked: WARNING could not record
   skip marker` and still exits 0 `spec:§6.2`, `spec:§9`.
6. **Deletion** — by conversion (below); no other remover is stated
   `spec:§6.2`.
7. **Lifetime** — from the skipped commit until the next write verb or
   `load` converts it `spec:§6.2`.

#### 7.5.1 State transitions

| From \ Event | `gate skip-mark` | the next **write** verb | `load` | `verify` / `verify --fast` | a commit with `-n` | Provenance |
|---|---|---|---|---|---|---|
| absent | `→ pending` | no marker to convert | no marker to convert | silent | stays absent — the whole hook chain is skipped, so no marker is written | spec:§6.2, §9 |
| pending | a repeat whose effect already holds — the marker is present and presence is the whole payload; `SS-35` | `→ absent`, converting the marker into a `gate-skip` events row | `→ absent`, same conversion — `load` "is what runs after a divergence" (`T-9` on whether plain `load` can run in that state) | **R15 advisory**: reports the pending marker, in the fast partition too, so the commit boundary sees it; advisory findings never affect the exit code | stays pending | spec:§5.9, §6.2, §7 |

#### 7.5.2 Observation

`verify` R15, including `--fast`; `--quiet` prints exactly
one stderr line naming the advisory rules and not their instances
`spec:§7`.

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
   pre-commit's rc triage is normative: `rc = 1` is RED and refuses the
   commit; any other non-zero rc is "verify did not complete … not
   bypassable as RED" and also refuses; a failed `dump`, `state` or `git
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
   otherwise terminate the incumbent hook `spec:§9`.
5. **Creation** — `init` generates the pair `spec:§9`.
6. **Deletion** — abandonment is deleting the directory; the guards are
   what make that safe for the host repository `spec:§9`, `spec:§16`.
7. **Lifetime** — tracked, so the files travel with the repository; the
   **activation** does not — it is per-machine and per-clone `spec:§9`.

Activation is the state, and R11 is its only reader. R11 resolves the
**effective hook location** (`core.hooksPath` when set, else `.git/hooks`)
and requires it either to be `.selftracked/hooks` or to contain a hook file
referencing its `.selftracked/hooks/` counterpart `spec:§7`.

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

| From \ Event | R11 (`verify`, full runs only) | a commit | `init` re-run | `.selftracked/` deleted | Provenance |
|---|---|---|---|---|---|
| hooksPath points at `.selftracked/hooks` | silent for both hooks | the generated gate runs | prints no takeover command — the condition for printing it is that `core.hooksPath` is **unset** *and* the incumbent hook location is empty, and here the first disjunct already fails | `core.hooksPath` still names a directory that no longer exists; what that leaves for the host's commits, and what R11 makes of it, is `SS-31` | spec:§7, §9 |
| incumbent location, both hooks chained (references outside a comment) | silent | incumbent runs, chained lines invoke the generated pair | prints no takeover command — the incumbent hook location is non-empty, the second disjunct | the existence guards make both printed lines no-ops, which is exactly the abandonment case they were added for `spec:§9` | spec:§7, §9 |
| incumbent location, pre-commit chained, post-commit not | **warns**, naming each unchained hook — this exact state is one R11 covers | the pre-commit gate runs; the post-commit warnings never fire | as above | as above | spec:§7, §9 |
| incumbent location, neither chained (or hooksPath unset) | warns, naming each unchained hook | no selftracked gate runs at all | as above where the location is non-empty; where `core.hooksPath` is unset **and** the incumbent location is empty, the takeover command is printed | as above | spec:§7, §9 |
| a reference present **only inside a comment** | **warns** — "a reference counts as chained only when it appears OUTSIDE a comment": neither a line starting with `#` nor a reference after an inline `#` on a live line qualifies | no gate runs | as above | as above | spec:§7, §9 |

R11 is **advisory** and best-effort textual detection; both failure
directions ship fixtures (a matcher blind to an accepted spelling fails open
in exactly the state it exists to warn about; an over-eager matcher
false-positives on mere mentions), and one residual is stated rather than
fixtured: a quoted `#` inside a live string before the real reference can
defeat naive after-`#` stripping `spec:§7`.

#### 7.6.2 Observation

R11 in full `verify` runs only: `--fast` skips it as filesystem/git-bound
`spec:§7`.

### 7.7 E-SCAFFOLD — Generated scaffold documents

1. **Identity** — the documents `init` writes: `PROMPT.md`, `AGENTS.md`,
   class-contract READMEs, the ADR `_template.md`, `.claude/`
   files, plus the seeded roots themselves `spec:§9`. Two things `init`
   also writes are deliberately **not** in this card. `STATE.md` is a
   derived view under this reference §4's decision, not a scaffold
   document — `init` writes its
   first render, a fact recorded in this reference §7.8's creation notes
   `spec:§9`. And the **`.gitignore` entries** are appended lines in a host
   file rather than a generated document of selftracked's own: they have
   no template counterpart, and the drift gate below does not reach them
   `spec:§9`, `spec:§16`.
2. **Purpose** — carry the conventions a fresh agent needs before its first
   verb. `PROMPT.md` is the largest of them: the verb catalog, the §11.2
   rule, three **operating sections**
   (running the tool — the binary's name and, when it is not on `PATH`,
   the two working invocations stated as shapes; the terminal refusal
   class and its routes, quoted
   from §6.4 rather than paraphrased; the language of what you write —
   one language per repository, English as the shipped default, "a
   **default, not a prohibition**", ungated by construction), and three
   **durable-doc authoring rules** (prose never duplicates DB-enumerable
   state; a DB-derived number is anchored `as of dump <sha12>` against the
   last **committed** dump; event dates and date-bearing filenames come
   from the system clock) `spec:§9`. The rest of the set carries content
   too, one bullet each — the skill file's being much the longest, since
   §11.3 specifies a working loop and four branches rather than a pointer:
   - `AGENTS.md` — a short **harness-agnostic pointer**: the verbs, the
     rule, `prime`; its content is specified in the implementation plan
     rather than here `spec:§9`.
   - the **class-contract READMEs** — name the five recommended **opt-in**
     classes with conventional roots (`runbook`, `guide`, `rfc`, `src`,
     `external`), registered via `paths set` when a project needs them,
     plus the Keep-a-Changelog `CHANGELOG.md` file convention `spec:§9`.
   - the **`work/` README** — states the cleanup expectation for ephemeral
     classes: manual until `gc` ships `spec:§9`, `spec:§17`.
   - the **generated docs collectively** — recommend periodic `git
     repack`, because a rewritten multi-MB dump leaves one full blob per
     commit between repacks `spec:§9`.
   - the **skill file** — the working loop: `prime` → stop and reconcile
     on `dump_divergence`, pointing at the contract's two branches and
     §8.4's test rather than reaching for `load --force` → backlog
     refinement while `totals.triage > 0` → pick from `ready` **honoring
     `sprint_goals`** → `story start` → work → commit → `story done` → at
     epic end `epic close` → end every session with a bookkeeping commit.
     Plus the **drift rule** (new idea = `create` + park, one command,
     scoped to work discovered *while a story is in progress*), the
     work-classification rule it is scoped against, the terminal-epic
     branch, and the **PO-absent branch** (every story blocked and
     `in_review` non-empty → stop; make each open question an IN-REVIEW
     task; `story block --reason` an in-progress blocker; never answer PO
     questions) `spec:§11.3`.
   - the ADR **`_template.md`** — `init` writes it; §9 states no content
     for it.
3. **Attributes & constraints** — honest status: the authoring rules are
   "authoring guidance in a generated instruction file, not gated
   conventions", prose files being a stated v0 non-goal for machine
   checking `spec:§1.1`, `spec:§9`. §14's rule reaches this text: because
   `init` is a verb and `PROMPT.md` is what it writes, the two fallback
   invocations are stated "**as shapes and never as literal paths**"
   `spec:§9`, `spec:§14`.
4. **Invariants** — (a) `init` **does not overwrite**: the non-overwrite
   property "is what makes `init` safe to re-run on a live repository"
   `spec:§16` — against which the `init [--force]` flag in the catalog is
   never defined (`SS-30`, `T-12`); (b) a fresh `init` leaves `verify`
   green by construction, every seeded root being created `spec:§5.2`,
   `spec:§9`; (c) for **this repository only**, `make gates` fails when an
   installed copy differs from the template it ships — byte-for-byte, over
   a pair list that is **data** (`PROMPT.md`, the skill file and the rule
   file against their template counterparts), naming what it does not
   compare and why (`.claude/settings.json`, which legitimately differs),
   proved by a red fixture; it runs on no adopted repository `spec:§16`.
5. **Creation** — `init` `spec:§9`.
6. **Deletion** — not a verb's job.
7. **Lifetime** — tracked; they drift from their templates over time, which
   is the drift the gate above exists to catch `spec:§16`.

#### 7.7.1 State transitions

The `make gates` column is scoped to the **pair list**, which is data and
names exactly three installed copies — `PROMPT.md`, the skill file and the
rule file, against their template counterparts `spec:§16`. Every other
document in this card (`AGENTS.md`, the class READMEs, the ADR template,
`.claude/settings.json`) has **no drift detector at all**: `settings.json`
is excluded by name and with a stated reason, the others are simply not on
the list, so their drift is undetected rather than tolerated `spec:§16`.

| From \ Event | `init` | `init --force` | a hand edit | a template edit upstream | `make gates` (this repository, pair-list documents only) | Provenance |
|---|---|---|---|---|---|---|
| absent | `→ present` (generated) | semantics not stated (`SS-30`) | `n/a` — a hand edit needs a file to edit; creating one by hand is not `init`'s path and lands in one of the rows below | `n/a` — a template edit changes the template, which this row's installed copy does not have | what a byte-for-byte comparison does when one side is **missing** is not stated: §16 states the comparison, the pair list and the red fixture, and none of them covers an absent installed copy — `SS-44` | spec:§9, §16 |
| present, identical to its template | untouched — `init` overwrites nothing | as above | `→ drifted` | `→ drifted` (the installed copy stands still) | exits 0 | spec:§9, §16 |
| present, drifted from its template | untouched | as above | stays drifted | stays drifted | **fails**, byte-for-byte, naming the pair | spec:§16 |

#### 7.7.2 Observation

`make gates` for this repository, over the three-pair list; nothing in the
verb surface reads any of these documents `spec:§16`.

### 7.8 Derived artifacts: `dump.sql` and `STATE.md`

Not entities (this reference §4), but they have freshness states a later
audit will want modeled, and those states belong to the **pair**, not to
either file. The pair has no `E-` id for that reason, so its table needs a
label of its own: a cell below is cited as **`PAIR / <row> × <event>`**,
the form this reference §14 records beside the `E-<NAME>` one.

**Creation.** `init` writes the first render of `STATE.md`, alongside the
seeded roots, the scaffold documents, the hooks and the `.gitignore`
entries `spec:§9`. The tracked `dump.sql` has **no stated creation edge**:
§9's list of what `init` writes names it nowhere, while §8.4 has `init`
writing the divergence sidecar, whose definition is the hash of the last
dump this database produced or loaded — a dump no section says `init`
produced (`T-19`). The producers in the table below are the ones §8 does
name, and they maintain the tracked dump from whatever the first one
leaves.

**What the dump's header carries.** One header comment line, and only one:
`schema_version` plus the **tasks/artifacts id high-water** for human
readers — "never events/worklog seq — those change on every verb and would
put the header into every diff" `spec:§8.1`. The consequence for the review
surface is that verbs which **create entities** also bump that line, adding
one more line to the diff `spec:§8.2`.

Event vocabulary: a write verb, named at its **start** as in E-SIDECAR
(this reference §7.4.1) — its divergence check precedes any write and its
tail rewrites the pair; `dump`; `state`; the pre-commit hook; `load`; a
migration's re-serialize step; a `git` operation that rewrites the working
tree; `verify`'s R1.

| From \ Event | a write verb starts | `dump` / `state` | pre-commit hook | `load` | migration re-serialize | `git pull` / checkout / hand edit | R1 | Provenance |
|---|---|---|---|---|---|---|---|---|
| fresh (both equal their regeneration) | stays fresh — the tail regenerates `dump.sql` **and** `STATE.md`, then updates the sidecar | rewritten identically | regenerates both, stages them, echoes `selftracked: staged refreshed dump.sql + STATE.md` | plain `load` **refuses wherever a database exists**: it "builds the DB when none exists and refuses any existing one", so the only pair it meets is a fresh clone's, where it builds the DB from the tracked dump and writes the sidecar, making dump ≡ DB by construction. §8.5's step list renders no `STATE.md`, so a `STATE.md` not matching that DB stays unmatched and R1 catches it at the next full `verify`. Against an existing DB the rebuild route is `load --force` | rewrites the dump (only when §8.4 finds no external change) | `→ externally changed` | green | spec:§6.1, §7, §8.1, §8.3, §8.5, §9, §11.1 |
| stale (a crash between DB commit and the render, or a session's pending writes) | `→ fresh` — "the next write (or pre-commit hook) regenerates them" | `→ fresh` | `→ fresh` | the same refusal: a pair can only be *stale* where a database exists, and plain `load` refuses any existing one, so neither half moves. `load --force` is what runs here, rebuilding the DB from the tracked dump — the dump half is then equal by construction while the `STATE.md` half is still not rendered by §8.5's step list | the version gate reads `user_version`, not the pair's freshness, so a stale pair neither prevents a migration nor triggers one; when one does run, its tail rewrites the dump — **only if** the §8.4 sidecar arm, snapshotted before the swap, finds no external change — leaving the dump half fresh and `STATE.md` untouched, and otherwise stays DB-side with both halves stale | `→ externally changed` | **red**, and `verify` "reports a dirty dump" | spec:§7, §8.3, §8.4, §8.5, §8.6, §11.1 |
| externally changed (the divergence case) | refused before any write — see this reference §7.4 | `dump` is the re-derive recovery when the local DB is the good side; what `state` does in this condition is stated nowhere (`SS-49`) | the hook cannot see this state and does not refuse for it: `verify --fast` **skips R1**, the one rule comparing the pair against its regeneration, so no red rc arises here; the hook then runs `selftracked dump` and `selftracked state` and stages both, which is the move §8.4 assigns to the **local-DB-is-good** direction, taken without the operator choosing it. What is anchored about the chain's writers is asymmetric: §8.4's refusal is stated for a *write verb*, and `dump` is the verb §8.4 has **running in this very state** as that recovery, so neither of those two refuses for the divergence, while `state` — the projection re-renderer, which the specification places in neither class — is stated neither way (`SS-49`). A failure of `dump`, `state` or `git add` aborts the commit, but a divergence is not one of them | `load --force` is the recovery when the tracked dump is the good side; plain `load` refuses here too, a database existing by definition of this state — the seam `T-9` records | the migration stays **DB-side only** | stays externally changed | red | spec:§7, §8.4, §8.6, §9, §11.1 |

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
mark to `K`**, so the next verb re-migrates `spec:§8.6`. The staging files
themselves are modeled as mechanism, not entities (this reference §4);
their naming and what becomes of an orphan left by a crash is `SS-43`.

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

## 8. Orthogonal non-status dimensions

Several dimensions modify behaviour without being lifecycle states.
Modeling them as statuses would be wrong twice over — it would multiply the
state space and it would hide that they are *independent* axes. Each is
listed with its interaction with the status machine it rides alongside;
where the specification does not state that interaction, the cell says so.
The second column names the **carrier** rather than an owning entity,
because these rows carry statuses, flags, values and event-derived facts,
and not all of them are columns on the entity named.

| Dimension | Carrier | Domain | What it modifies | Interaction with the status machine | Provenance |
|---|---|---|---|---|---|
| `parked` | E-TASK | free text; non-empty = deferred with this reason | removes the task from `ready` **and** from `prime`'s triage queue, keeping its status | constrained by CHECK to OPEN and NEEDS-TRIAGE only; **any status transition clears it automatically**, events-logged, so parking never outlives triage or completion | spec:§5.5, §6.2 |
| `blocked` (the reason text) | E-STORY | free text | the DoR gate: "a story starts only with an empty `blocked` field" | CHECK forbids `IN-PROGRESS` with non-empty `blocked`; `story block` writes it while moving the status to BLOCKED; whether `unblock` clears it is `SS-5`, and whether it can be non-empty while the status is not BLOCKED is `SS-32` | spec:§2, §5.7, §6.2 |
| `archived` | E-ART | 0/1 | R3 stops checking existence; R13 stops counting the artifact as a home; `link archive` of a **live home** warns and requires `--force` | independent of every work item's status; an archived artifact stays linked and stays listed, marked `(role, archived)` | spec:§5.8, §6.2, §7 |
| `ephemeral` | E-PATH (class-level) | 0/1 | links in the class are **existence-exempt** at write time; `stale` ignores them; a future `gc` sweeps them, excluding non-ephemeral roots nested inside and durable link roles | orthogonal to everything; it is a property of the class, never of one artifact | spec:§5.2, §6.2, §17 |
| runnable vs owner-attested | E-CRIT | the criterion text's `'$ '` prefix | selects which door may flip `met`: `criteria check` executes runnable ones and records pass/fail as evidence; `criteria met` is "for owner-attested (non-runnable) criteria only" | close condition (3) reads both kinds, differently: runnable must pass a check, attested must be `met=1` | spec:§5.4, §6.2, §6.4 |
| `corrects` | E-WORKLOG | NULL or a seq | marks the row a **correction**; the state must equal the corrected row's state, and the target must be an original row | excluded **by name** from R6, from R10's idle clock, and from close condition (2) — without which "an append-only ledger could never close the epic again" | spec:§5.7, §7 |
| `V-<n>` in `worklog.story` | E-WORKLOG | a story id or `V-<n>` | marks the row post-close validation work; FK-free by design, guarded by R4 | admissible **only** on a CLOSED epic; a `V-N` row elsewhere is the `not-closed` refusal | spec:§5.7, §6.2, §7 |
| close **provenance** | E-EPIC | closed by this tracker's verb vs arrived CLOSED via `import` | scopes the `story dissolve` carve-out and R16's population: an imported-CLOSED epic "never passed this tracker's close gate either" | invisible in `epics.status`, which reads `CLOSED` either way; the discriminator is an `epic` event carrying the close stamp | spec:§6.4, §7 |
| `LABEL` | E-TASK | a status value that is not a lifecycle state | a reserved marker id, hidden from `list` and `ready`, excluded from `v_backlog`, reachable via `--labels` | it is **named in no clause** of the transition matrix, so it can be neither entered nor left after creation; the one pair the trigger accepts is the status-agnostic `OLD.status = NEW.status` self-edge, which names no status at all — a status column carrying a non-status | spec:§5, §5.5 |
| key family | E-META | configuration vs system | configuration keys are the only ones `config set` writes; system keys are written solely by their owning verbs and machinery | `active_verb` is additionally transaction-scoped and serializer-excluded | spec:§5.1, §6.2 |
| `--legacy` | `import` (input mode) | flag | admits synthesized timestamps (events-marked) and `commits='legacy: …'` | terminal states are insertable **on any import** because the matrices gate the UPDATE path only, so `--legacy` is not what unlocks them — but §6.2 lists terminal-state insertion among `--legacy`'s relaxations: `T-13` | spec:§5, §6.2, §10 |
| ephemeral-class link exemption | E-ALINK | derived from the class | suspends the write-time file-existence check | crosses the "a dangling home is unrecordable" claim: `T-4` | spec:§5.8, §6.2 |
| `commits = 'legacy: …'` | E-WORKLOG (a value regime of one column) | the `legacy: <why>` form, alongside `'<sha>'` and `'<sha>..<sha>'` | records done work whose commit range is unrecoverable — what `import --legacy` writes where a historical record cites no resolvable sha | it never blocks closure: close condition (5) accepts it **visibly** ("`legacy:` passes, visibly"), and R5 skips it by name, checking only non-`legacy:` commits through `git cat-file`. The stated design intent is that such rows are "visible and accepted by R6/close rather than blocking closure forever" | spec:§6.4, §7, §10 |
| `role = 'home'` | E-ALINK | one value of the closed `role` vocabulary | marks a work item's narrative home; several are legal for one item. Two behaviours key off it: `link archive` **warns and requires `--force`** when the artifact is a live home, and R13 (advisory) reports OPEN tasks with no live home | orthogonal to every status; it interacts with `archived` instead, since "an archived home is history, not a home" and R13 counts live homes only. A future `gc` excludes artifacts whose **role** marks them durable — and that list is `report`/`output`/`evidence`/`decision-package`/`adr`, **not** `home`: role and class are independent axes | spec:§5.8, §6.2, §7, §17 |
| `SELFTRACKED_SKIP=1` | the environment of a commit (E-SKIP, E-HOOKS) | set or unset | bypasses **only** selftracked's own gate in the generated pre-commit; the incumbent hook's own skip conventions are untouched | it does not suppress the record: the skip path **still writes the R15 marker**, which the next write verb or `load` converts into a `gate-skip` events row. Its opposite is `git commit -n`, which skips the whole chain and writes no marker at all | spec:§9, §6.2, §7 R15 |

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
carries `--json`, and errors are `{"error":{"code","message"}}` — with
the one carve-out this reference §2 records, a help request being usage
text on stdout at exit 0 rather than an error at all `spec:§6.1`,
`spec:§3.2`.

| Surface | What it exposes | Ordering / caps | Provenance |
|---|---|---|---|
| `prime` | The session-start digest: `instance`, `epics_active[]`, `epics_paused[]`, `epics_backlog[]`, `ready[]`, `triage[]`, `in_review[]`, `stale[]`, `totals{}`, `dump_divergence`, `dump_requires_newer_binary`, `migrated`, `sprint_goals[]`, `notices[]` | Backlog-type lists capped at `prime_cap` (default 20): id ASC, `stale[]` path ASC, slug ASC for epic lists. `sprint_goals[]`, `epics_active[]` and `notices[]` are **never capped**. Field order is contractual but stated by reference to the payload struct rather than to the section's own enumeration: `T-8` | spec:§11.1 |
| `prime` human digest | The same content rendered for a human; **explicitly outside the stable contract**, and the place each notice becomes a sentence before its counter line | `instance` is the first token of the first line, before `active epics:` | spec:§11.1 |
| `show <ref>` | One entity, both link directions: a task or epic lists its linked artifacts (forward), an artifact lists its linked tasks and epics (reverse), a story shows its episodes | Artifacts ordered class → scope → relpath; archived marked `(role, archived)` | spec:§6.2 |
| `list` / `ready` | The backlog and the ready frontier; `ready` is `v_ready` (OPEN, unparked, every `depends` target terminal) | `ready`: id order, stated for the view itself and in the verb's own row; `list`'s ordering is stated nowhere (`SS-48`) — `v_backlog` carries `ORDER BY id`, but no section ties the verb to the view. v0 has no priority or rank ordering either (a named deferral) | spec:§5, §6.2, §17 |
| `epic list [--active]` / `epic show SLUG` | Epics, and one epic with its criteria, stories and linked artifacts | Whether terminal epics appear by default is `SS-21`; neither an ordering nor a cap is stated for either surface: `SS-48` | spec:§6.2 |
| `log <ref> [--limit N]` | The events trail for one entity — the ratification record, where superseded verdicts survive | Filtered by the `events_entity` index; beyond that filter no ordering is stated for the output (`SS-48`), and `--limit`'s value when the flag is omitted is `SS-41` | spec:§5.9, §6.2 |
| `state` / `STATE.md` | The generated project state: fixed sections, fixed ordering, **last 10 events** | Deterministic by contract; R1 checks it byte-equals its render | spec:§6.2, §7 |
| `paths ls` / `config ls` | The dictionary rows; the configuration keys (never the system keys) | neither an ordering nor a cap is stated for either listing: `SS-48` | spec:§6.2 |
| `stale [--since REF] [--quiet]` | git-changed files ∩ resolved non-ephemeral artifact links of **non-terminal** work | path ASC (deterministic); `--quiet` semantics stated only for `verify` (`SS-29`); the `--since` default when the verb is invoked bare is `SS-42` | spec:§6.2 |
| `criteria check SLUG` | Executes every `$ `-prefixed criterion and reports; **records** unless the epic is terminal, where it prints that it did not | Stops at the first failure; exits 1 on any failure — stated for the recording path, and whether the terminal-epic report-only path still exits 1 on a failing command is `SS-13` | spec:§6.2 |
| `verify [--quiet] [--fast]` | Stage 0 (`integrity_check` + `foreign_key_check`) and Stage 1 (R1–R13, R15, R16) | `--fast` = `quick_check` + `foreign_key_check` + **every pure-SQL Stage-1 rule** + R15, and it "skips **only**" the serialization-bound R1 (R14 folded in) and the filesystem/git-bound R2, R3, R5, R11, R13. R16 is named in neither list — the exhaustive skip clause leaves it running, while §7's parenthetical enumeration of the pure-SQL rules the partition admits (R4, R6–R10, R12) leaves it out: `T-16`. Separately, the `--quiet` example line names R13 among fast advisories: `T-6` | spec:§7 |
| `dump [--stdout]` and the tracked dump | The review surface and the only sync channel; a status flip diffs as two lines, `story done` as three | Fixed table order with `events` last; rows ORDER BY full PK | spec:§8.1, §8.2 |
| `git log -p .selftracked/dump.sql` | The full history of every state change, on any clone | git's own ordering | spec:§12 |
| `rel tree <id>` / `rel cycles` | The link graph around one task; the cycle report | `relates` queried undirected; no ordering and no cap is stated for either report: `SS-48` | spec:§6.2 |

### 9.1 Reading rules that are easy to get wrong

| Rule | Why it exists | Provenance |
|---|---|---|
| `totals{}` is the authoritative count; the lists are capped samples | One authoritative representation — `parked` has no separate scalar, it is a `totals` member | spec:§11.1 |
| `criteria_unmet` is a **count**, never criterion text | `prime` carries exactly two prose-class fields: the epic `goal` line and the story `title` in `sprint_goals[]` entries | spec:§11.1 |
| `notices[]` entries are **typed** `{code, epic}`, not prose | v0 defines exactly one code, `no-workable-story`; deterministic order (code ASC, then epic ASC) | spec:§11.1 |
| A **terminal epic appears in none of `prime`'s epic lists at all** | Which is why the terminal refusal class has to be documented in the generated contract rather than discovered | spec:§9, §11.3 |
| A `sprint_goals[]` entry can belong to a **PAUSED** epic | `ready[]`/`blocked[]` nest under `epics_active[]` only, so this entry is the one window into a paused epic's in-flight work; dropping it would hide that work | spec:§11.1 |
| Advisory findings (R10, R11, R13, R15, R16) **never affect the exit code** | And `--quiet` still prints exactly one stderr line naming the advisory rules — not their instances — when the run is red-free but advisories exist | spec:§7 |
| Note, verdict, reason and DoD text never ride in `prime` | Fetched per entity via `show`/`log`; this exclusion is what keeps `prime` output O(active), never O(history) | spec:§11.1 |
| JSON renders tasks as `"#14"`, while the CLI also accepts the bare integer | An unquoted `#` starts a shell comment | spec:§4 |
| `prime` is read-only **except** for creating the salt, and any verb may migrate | Not two contradictory claims: §6.1 scopes "no side effects" to the verb's **own body** and discloses the version-gate escalation in the same sentence. Recorded as `T-5`, **withdrawn — misfiled** on that reading | spec:§6.1, §8.6 |
| Whether `totals.triage` counts parked NEEDS-TRIAGE tasks | The refinement loop re-primes "until `totals.triage` reaches 0", which never terminates if parked tasks are counted, while `triage[]` itself excludes them: `SS-34` | spec:§6.2, §11.1, §11.3 |

## 10. The three bulk producers

`import`, `load` and the schema migration create state without walking the
per-entity machines above. Each is listed with what it can produce and what
it bypasses, because a state that no verb can reach is exactly what the
detection rules exist to find.

| Producer | Can produce | Bypasses | Compensating control | Provenance |
|---|---|---|---|---|
| `import --file F [--format md-table\|json] [--legacy]` | tasks, epics, stories, worklog rows, path-dictionary rows, and (JSON only) criteria — in **any** status, terminal included. `task_links` sits outside the corpus **only as far as the enumeration reaches**: md-table's five sections are listed exactly and none of them writes a link row, while the JSON reader's set is "every section the importer writes" and is never enumerated (`SS-18`). Within that md-table scope, a `depends` edge on a LABEL row can arrive by raw SQL alone (this reference §5.5.3). Which format applies when `--format` is omitted is `SS-40` | the transition matrices, which gate the UPDATE path only; INSERT paths are "deliberately open for import" | R12 (every terminal state needs an events row) and the per-entity `import` events rows the importer must write | spec:§1.1, §5, §6.2, §10 |
| `load [--force]` | an entire database, rebuilt from dump text | every verb-level rule; it is a whole-DB replacement | the §8.5 parser boundary, then Stage-0 plus what §8.5 itself calls "the DB-only rule set of §7 `--fast`", its own parenthetical naming R6–R9 and R12, **before** the atomic rename. That label does not match §7's fast partition, which also admits R4 and R10: `T-17` | spec:§8.3, §8.5 |
| schema migration (automatic, §8.6) | an entire database at DDL(N) | nothing at the verb level — it is not a verb; but its hydration path is INSERT-based | the INSERT-firing gates bind hydration (serializer PK order; per-epic worklog seq contiguity), then Stage-0 plus the same §8.5 load battery — and the same `T-17` question about what that battery contains — before the rename | spec:§8.5, §8.6 |

### 10.1 `import` obligations and refusals

| Obligation / refusal | Content | Provenance |
|---|---|---|
| Date sourcing, per row, best primary source first | (1) the newest resolvable cited commit's git **author** date — author over committer, so a rebase cannot rewrite worklog chronology, and "newest" because a multi-commit or `a..b` citation dates the increment by its finish; (2) else the row's explicit date field; (3) else the import time | spec:§6.2 |
| Git outranks explicit dates | Deliberately: narrative-contaminated date fields are the §5 drift class. When (1) and (2) disagree **on the calendar day (UTC)** the importer warns, git wins, and **both values are recorded** — "the recorded disagreement is the audit trail, not a correction" | spec:§6.2 |
| Two date bounds, neither computing a date | A date **later than the import moment is refused** (a future date is provably not an event date); a date **earlier than the earliest commit touching the source file is reported, not refused** (an older record can legitimately be transcribed into a new file) | spec:§6.2 |
| Commit-cell handling | Non-sha placeholder tokens (prose, template leftovers) resolve nothing and become `commits='legacy: …'`; an unresolvable **sha-shaped** token is left **verbatim** instead, so R5 flags it in full `verify` rather than the rewrite masking a typo | spec:§6.2 |
| Ordering and materialization | Worklog rows are appended in ascending per-epic order (the contiguity trigger fires on INSERT); a story row is materialized for every S-id the worklog references, `V-` rows exempt by definition; ledger rows bundling several increments are split | spec:§6.2, §10 |
| Events obligations | An `import` events row **per terminal entity** (each DONE/WONT-DO/DUPLICATE task, each CLOSED/DISSOLVED epic), because R12 matches per entity; plus a **per-epic** import events row whose detail carries the compact per-worklog-row date-source map in worklog seq order — deterministic, so two imports of the same file byte-agree. A flat batch-time stamp is forbidden | spec:§6.2, §10 |
| Empty-corpus refusal | A corpus from which **no row of any kind** was inserted is refused: `{"code":"format"}`, exit 1. The test spans **every** section the importer writes, path-dictionary rows included and not the four entity counters, so a legitimate paths-only corpus still imports green; the rule sits at the verb because both readers produce the empty corpus | spec:§6.2 |
| The refusal message distinguishes two causes | **Nothing recognized** — naming the format used and the headings that format accepts; **recognized but no rows** — every section found was empty | spec:§6.2 |
| Counts line | `imported N path(s), N epic(s), N story(ies), N task(s), N worklog row(s) from F` — five kinds, the path count included because a paths-only import is the only remaining green exit whose counts line would otherwise be all zeros. Criteria are a sixth insertable kind with no counter of its own: `T-18` | spec:§6.2 |
| Criteria are JSON-only | `--format json` carries a `criteria` section; `--format md-table` carries none, so an adopter choosing md-table loses epic criteria by choosing the format. Nothing in the counts line reports what a criteria-carrying import inserted: `T-18` | spec:§10 |
| Reader asymmetry | `--format json` carries "every section the importer writes" — an open set the specification never enumerates, which is why no reader's coverage of the link tables can be settled from the text (`SS-18`); `--format md-table` carries five, enumerated exactly — `paths`, `epics`, `stories`, `tasks`, `worklog` — with lower-case exact headings | spec:§10 |
| Vocabulary rule | A field the importer accepts carries **the same name as the flag that writes it**; where history left two names, both are accepted and both surfaces' refusals name both. Aliases are "a permanent cost and accumulate" | spec:§6.2, §10 |
| Re-declaring an epic | Refused `epic-exists`. The remaining seam is the **children-only** corpus: a corpus that omits an epic from its `epics` list but references the slug from a story or task inserts those children under an epic a verb has closed — R16's **ordinary producer**, and because R16 is advisory "the operator's only notice is a line `verify` prints and no commit ever fails on" | spec:§7 |
| Two date regimes in one column | Imported rows' `date` means "when the increment finished (best primary approximation)"; live rows mean "when recorded" | spec:§6.2 |
| Out of reach in v0 | Task rows have no commits cell, so task dates come from explicit fields or import time; deriving them from the source file's git history was **evaluated and rejected** ("a maintained markdown backlog gets renamed and reformatted, and each sweep resets the apparent age of the lines it touches") | spec:§6.2 |
| What does not migrate | Prose registries, narrative planning documents, per-file status headers and their index-sync gates; pointers to non-file targets degrade to notes; owner steers recorded only in campaign prose import as task/epic notes, **not** as unblock events, there being no block row to resolve. "The migration is partial *by design*" | spec:§10 |
| Preconditions on the source | Source inconsistencies (a closed epic whose cards were never flipped) are resolved **before** import — "the close gates here are stricter than hand-kept files, and that strictness is the point" | spec:§10 |

### 10.2 `load` — the parser is the security boundary

| Step | Content | Provenance |
|---|---|---|
| 1 | The DDL block must **byte-equal the compiled-in canonical DDL** for the dump's schema version — "not 'look valid', byte-equal". A tampered trigger or CHECK body is thereby unloadable | spec:§8.5 |
| 2 | Data statements must match the serializer's exact grammar — `INSERT INTO <known-table> (<exact column list>) VALUES (...)` with literal tokens only, a token-shape whitelist with **no expression grammar at all**. Anything else — PRAGMA, ATTACH, expressions, unknown tables — is a hard refusal, **exit 2** | spec:§8.5 |
| 3 | Loading runs with `trusted_schema=OFF`, `cell_size_check=ON`, `mmap_size=0`, capped `sqlite3_limit` values; `SQLITE_DBCONFIG_DEFENSIVE` is unreachable through the pure-Go driver, which is why the whitelist parser is the primary defence | spec:§8.5 |
| 4 | Required-rows check: `load` refuses a dump whose `meta` lacks `schema_version` or `events_archived_through` — a *missing* row passes the grammar whitelist, so this is explicit — or whose `schema_version` row disagrees with the header | spec:§8.1, §8.5 |
| 5 | The build stamps `PRAGMA user_version`/`application_id` from the `meta.schema_version` row, "without this stamp the next verb would spuriously re-migrate a current DB", and applies the §8.2 load guard | spec:§8.5 |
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
| Deferred **verbs** and their machinery: `search`, `stats`, `events archive`, `gc`, `redact`, `story move`/`split`, priority/rank ordering, MCP, preupdate-hook auto-events, story-level artifact links, a schematic task↔story blocked-question link, and the **`external` path class** | Named deferrals: the verbs and the retention machinery have no v0 state. Two qualifications, because a card documents each and this reference §11 must not deny what a card records. The **`external` class**: what is deferred is the class *with its indirection* (`spec:§15 D1`); the bare *name* ships in v0 as one of the five documented opt-in classes an adopter may register with `paths set` (E-PATH, this reference §6.3). And **`gc`'s durable-role exclusion** names a `role` property that already binds v0 through `link archive`'s live-`home` guard and R13 (this reference §6.1, §6.2). Two reserved boundaries **do** bind v0 and are modeled: the events-archive dump boundary (`meta.events_archived_through` = 0, R9) and the D7-era `load` high-water guard | spec:§8.2, §9, §17 |
| `epic reopen` | Not deferred — **never**. Post-close work is V-rows; a revived goal is a new epic | spec:§5, §17 |
| Web UI; multi-writer merge; doc-lint for prose files; editing prose documents | Stated v0 non-goals; multi-writer is refused "never, by thesis" | spec:§1.1, §17 |
| The prose/authoring layer: the three durable-doc rules, the `PO:` prefix convention, DoD-as-a-command | Authoring conventions, prompt-enforced, explicitly **not** schema or verb gates — "no check distinguishes a command from prose" | spec:§2, §6.2, §9 |
| The harness integration's own configuration (the SessionStart hook JSON) | Modeled only where it touches entity state: the three-branch fallback and what each branch can and cannot report | spec:§11.1 |
| Filesystem containment against a hostile clone | Out of scope by accepted decision; a finding that assumes a stricter boundary than §1.1/§8.5/§14 is a proposal to change the spec and travels the amendment flow. The same record keeps **two narrower classes in scope**, and this document models both rather than treating the ADR as an exclusion only: repository-supplied values reaching a `git` subprocess as an **option** rather than as data — R5's `git cat-file` over `worklog.commits` and `paths move --with-files`'s `git mv` (this reference §5.4, §6.1.1); `stale --since REF` is not in this enumeration, its value being caller- or hook-supplied rather than repository-supplied (this reference §6.1.2) — and repository-supplied **text entering the database**, bounded by the loader's whitelist and the write-time control-character rule (this reference §2.2, §10.2) | adr:0001 |

## 12. Spec-silent register

Every `SS-n` cited above, with the question it leaves open and the section
the silence sits in. All entries are `spec-silent: inferred, needs
ratification` by construction, so the third column is **not** a provenance
mark and carries no `spec:` token: it names where a reader would look and
find nothing, not a section that answers the question.

| Id | The open question | Where the silence sits |
|---|---|---|
| SS-1 | The JSON `error.code` token for refusals the specification does not name. The named set is **seven**, and this register states it once so the complement is countable: `busy` (§3.1, where the token is written out as `{"error":{"code":"busy"}}`), `format` (§6.2 `import`), `terminal` (§6.4), `not-found` (§6.1 resolution), `usage` (§3.2, §6.2), `not-closed` (§6.2 `worklog`), `epic-exists` (§7 R16). The count rests on tokens actually written as codes, not on the names of error *classes*: §6.1's exit-2 list reads "(busy, corrupt, usage)", and of those three `corrupt` is named nowhere as a code token — an asymmetry inside one sentence, and the reason this entry counts seven rather than eight. Every other refusal — trigger aborts, CHECK aborts, the WIP index, `rel add`'s refusals, the divergence refusal — carries an unnamed code | §6.1 |
| SS-2 | What a verb does with a **status self-edge** (`OLD.status = NEW.status`, which every transition trigger permits): no-op, refusal, or a rewrite plus an events row. Scoped to status columns; repeats of non-status operations are `SS-35` | §5, §6.2 |
| SS-3 | `reopen` against a non-terminal task; the catalog gives it the terminal→OPEN role without saying what it does elsewhere | §6.2 |
| SS-4 | Whether `story ready` is refused on a BLOCKED story — the matrix permits BLOCKED→READY, and the catalog gives that edge to `unblock --resolution` | §5, §6.2 |
| SS-5 | Whether `story unblock` clears `stories.blocked`, or only moves the status | §6.2 |
| SS-6 | Whether `story unblock` is refused on a PLANNED or READY story (both edges are matrix-legal) | §5, §6.2 |
| SS-7 | The verb → `events.event` mapping **as a whole**. Seven fragments are stated and are not silences: `block`/`unblock` write `event='story'`, the reason or resolution riding in `detail` (§5.9, §6.2); `reopen` "logs `reopen`" (§6.2); an auto-unpark on a status transition is events-logged (§5.5); `config set` is events-logged (§6.2); the skip marker is converted into a `gate-skip` events row (§6.2); `import` writes a row per terminal entity plus a per-epic row (§6.2, §10); and R16 discriminates a verb-closed epic by "an `epic` event carrying the close stamp" (§7). What no section gives is the mapping itself — which of the 19 enum values each remaining verb writes, `story ready`/`start`/`done`/`dissolve` among them (this reference §5.3.1), and what `detail` carries where the contract's three named shapes do not reach | §5.9, §6.2 |
| SS-8 | Whether `parked` survives an `edit`, including `--epic` and `--detach`; only *status transitions* are stated to clear it | §5.5, §6.2 |
| SS-9 | Which operations bump `tasks.updated_at` | §5.5 |
| SS-10 | How `story add` allocates the S-id — the verb takes `SLUG` and `--title` only | §6.2 |
| SS-11 | Which operation inserts the `artifacts` row; `link` is the only candidate producer in the catalog and the specification never says it inserts | §5.8, §6.2 |
| SS-12 | The refusal shape of `criteria met` on a runnable criterion, and whether any path can correct a criterion's text (no `edit` flag; no delete) | §5.4, §6.2 |
| SS-13 | `criteria check` on an epic with **no** runnable criterion, and whether the terminal-epic report-only path still exits 1 on a failing command | §6.2 |
| SS-14 | Whether `epic close` on an already-CLOSED epic is refused; the matrix self-edge is legal and the close gate's `active_verb` condition is satisfied by the verb itself | §5, §6.4 |
| SS-15 | How close condition (2) reads a story with **no** worklog row at all | §6.4 |
| SS-16 | `paths set` against an existing (class, scope) — re-root, refuse, or duplicate `paths move`; whether `ephemeral`/`note` stay mutable; whether `paths set` creates the root directory the way `init` does | §5.2, §6.2 |
| SS-17 | `sqlite_sequence` constraints and deletion semantics; the schema declares nothing over it | §5, §8.1 |
| SS-18 | Whether `import` can create artifacts, artifact links or task links. `--format md-table`'s five sections are enumerated exactly and write none of the three; `--format json` is described only as carrying "every section the importer writes", an open set the specification never enumerates — so for the JSON reader the exclusion cannot be read off the text at all | §6.2, §10 |
| SS-19 | Whether any verb other than `prime` reports the `instance` field | §11.1 |
| SS-20 | Whether the close-**provenance** scoping reaches `--corrects` rows on an epic that arrived CLOSED through `import` | §6.4 |
| SS-21 | Whether default listings (`list`, `epic list`, `epic show`) include terminal entities | §6.2 |
| SS-22 | What removes `instance.salt`, and whether anything detects its replacement | §11.1 |
| SS-23 | What `init` does when `instance.salt` already exists | §6.1, §9 |
| SS-24 | Whether `story done` is refused at the verb level on a non-IN-PROGRESS story (the matrix refuses the transition regardless) | §6.2 |
| SS-25 | Whether `story block`'s status flip and worklog row are one transaction; atomicity is stated for `done` only | §6.2 |
| SS-26 | The message shape of CHECK aborts generally, and of the `events` no-update/no-delete trigger pair | §5 |
| SS-27 | Whether `dump` also rewrites `STATE.md`; the hook invokes `dump` and `state` separately while a write verb's tail regenerates both | §6.1, §6.2, §9 |
| SS-28 | The exit code and JSON code of the §8.4 divergence refusal | §6.1, §8.4 |
| SS-29 | `stale --quiet` semantics; only `verify --quiet` is specified | §6.2, §7 |
| SS-30 | `init --force` semantics — the flag is in the catalog and defined nowhere | §6.2, §9 |
| SS-31 | R11 against a **hook location that does not exist**, in either of the two shapes this document meets. (a) A repository with **no `.git` at all**: the effective location is `core.hooksPath` when set, else `.git/hooks`, and neither is there. (b) A `core.hooksPath` still naming `.selftracked/hooks` after that directory was deleted: §7 states the rule as a location that must either *be* `.selftracked/hooks` or *contain* a hook file referencing it, and a dangling path satisfies the first clause by name while holding no hook file at all — so both what R11 reports and what the condition leaves for the host's commits are unstated. The *chained-line* half is **not** a silence: §9's existence guards make both printed lines no-ops after `.selftracked/` is deleted | §7, §9 |
| SS-32 | Whether `stories.blocked` can be non-empty while the status is not BLOCKED (the DoR check would be redundant with the status if not) | §2, §5.7 |
| SS-33 | Whether `dump --stdout` updates the sidecar | §8.4 |
| SS-34 | Whether `totals.triage` counts parked NEEDS-TRIAGE tasks; the refinement loop re-primes until it reaches 0, while `triage[]` excludes them | §6.2, §11.1, §11.3 |
| SS-35 | What a verb does when asked to **repeat an operation whose effect already holds** — `unpark` on an unparked task, `link archive` on an archived artifact, `link unarchive` on an artifact that is already live, `criteria met` on an already-attested criterion (and whether its evidence is overwritten), `gate skip-mark` with a marker already present. Distinct from `SS-2`, which is about a status column's self-edge reaching the transition trigger; these operations reach no matrix at all | §6.2 |
| SS-36 | How `criteria add` allocates `seq` — the primary key is `(epic, seq)` and `criteria met SLUG SEQ` requires one, while `criteria add` takes only `SLUG` and the text flag. The mirror of `SS-10` | §5.4, §6.2 |
| SS-37 | Whether `edit` may rewrite a **terminal story's** fields on a non-terminal epic. §6.4's guard is keyed to the *epic's* status, and §6.2's `edit` row carries no story-status clause | §6.2, §6.4 |
| SS-38 | The link and relation **edge cases**, and the absence of any status guard over the two removers: `link` naming a `(class, scope, relpath)` that already has an `artifacts` row (the natural key is UNIQUE); `link` re-naming an existing `(task, artifact)` or `(epic, artifact)` pair with a different `--role` (the pair is the primary key and `role` an ordinary column); `unlink` of a link that does not exist; `rel rm` of an edge that does not exist; and whether `rel rm` or `unlink` is conditioned on the task's status at all — §6.2 states no guard for either, at any status, which is an absence rather than a stated permission | §5.8, §6.2 |
| SS-39 | Whether `paths move` records anything on the **artifact side**. It re-roots the dictionary row and optionally moves files; artifact rows hold class-relative relpaths, so resolution moves with the root — but whether any artifact-side row, event or count reflects the re-rooting is unstated | §5.8, §6.2 |
| SS-40 | Which reader `import` uses when `--format` is omitted; the signature offers `md-table\|json` and names no default, while the two carry different corpora | §6.2, §10 |
| SS-41 | The value `log --limit N` takes when the flag is omitted | §6.2 |
| SS-42 | The `--since` default when `stale` is invoked bare. The generated pre-commit passes `--since HEAD` explicitly, which states the hook's choice and not the verb's | §6.2, §9 |
| SS-43 | The naming of the **staging files** all three atomic-rename producers build in, and what becomes of one orphaned by a crash. "Interrupted builds never land" states the safety property, not the cleanup | §8.3, §8.5, §8.6 |
| SS-44 | What the `make gates` drift step does when an installed copy is **missing** rather than different. §16 states the byte-for-byte comparison, the three-pair list and a red fixture for a planted divergence, none of which covers an absent side. Distinct from `SS-30`, which is `init --force`'s undefined semantics | §16 |
| SS-45 | Where a configuration key's value comes from before any `config set` writes it. §9's list of what `init` writes seeds the `meta` **system** rows only; §5.1 carries parenthetical values for all three keys (`production_globs 'internal/** cmd/**'`, `idle_days '14'`, `prime_cap '20'`) and §11.1 calls 20 `prime_cap`'s default — but no section says whether the rows are seeded, whether an absent row falls back to a default, or what R10(b) and `prime` read when one is missing | §5.1, §6.2, §9, §11.1 |
| SS-46 | Whether a **passing** `criteria check` flips a runnable criterion's `met` 0→1. §6.2 states that the check "records pass/fail + timestamp as evidence" and that it "flips `met` 1→0 on a failing re-run"; the opposite direction is stated for `criteria met` alone, which refuses runnable criteria. What R16 later reads as a verb-closed epic's stored `met` therefore has no stated writer on the runnable side | §5.4, §6.2, §7 |
| SS-47 | Whether `link unarchive` carries any guard. `link archive` has one — it warns and requires `--force` against a live `home` — and §6.2 states nothing at all for the reverse direction: no `--force`, no warning, no condition on the artifact, its links or their roles | §6.2 |
| SS-48 | The ordering and any cap of the listing surfaces that state neither. Several **do** state one, which is what makes the rest a silence rather than a convention: `stale` is "ordered path ASC (deterministic)"; the two views carry `ORDER BY id` in their own DDL, and §6.2's `ready` row restates it as "id order"; `state` renders "fixed sections, fixed ordering, last 10 events"; and `prime` caps its backlog-type lists at `prime_cap` in stated orders — id ASC, `stale[]` path ASC, slug ASC for epic lists — while `sprint_goals[]`, `epics_active[]` and `notices[]` are never capped. The surfaces stating neither are `paths ls`, `config ls`, `epic list [--active]`, `epic show`, `log` beyond the entity filter its index serves, and `rel tree` / `rel cycles` — and `list`, whose §6.2 row states nothing: `v_backlog`'s `ORDER BY id` is the **view's** property and no section ties the verb to the view. A dictionary, a key set, an epic list, an events trail or a link graph large enough to need an order or a cap is excluded nowhere | §5, §6.2, §11.1 |
| SS-49 | Whether `state` — the projection re-renderer — runs or refuses while the tracked dump is externally changed. §8.4 states the divergence refusal for a **write verb** and has `dump` running in that very state as the local-DB-is-good recovery; `state` is placed in neither class, and the generated pre-commit invokes it there unconditionally (this reference §7.8) | §6.2, §8.4, §9 |

## 13. Tension register

Points where the two authoritative inputs answer one question in two ways,
or where a stated rule and a stated mechanism do not fit. **Recorded, not
resolved**: resolving a real one is an amendment, not a handbook edit.
An entry can leave this register by one other route, which is not
resolution: **withdrawn — misfiled**, where a later reading showed the
tension never existed and the misreading was this document's. Such an entry
keeps its id for numbering stability, states what the misreading was, and
is cited by nothing as live.

| Id | The tension | Where it bites | Provenance |
|---|---|---|---|
| T-1 | The schema-gates comment lists the entity tables that carry a no-DELETE trigger, exempts the link tables explicitly, and then says "every other table: a BEFORE DELETE refusal trigger" — read literally that covers `meta`, whose `active_verb` key must be **deleted** by `epic close` inside its own transaction | E-META deletion semantics; `epic close` | spec:§5, §5.1 |
| T-2 | **Withdrawn — misfiled.** The reading that raised it was that R9's "present, non-negative, = 0 in schema v1" clause and §8.2's "treated as `0` when the row is absent" answer the absent-row question differently, and therefore describe different populations without saying so. Both govern the **live database**: the serializer reads `meta` from the database it is serializing, so §8.2's tolerance is the serializer refusing to drop events over a row R9 would already have reported red — defence in depth, not two answers. What the specification does leave unreconciled is the **pipeline** those two sections sit in — a rowless database serializing a dump the loader then refuses — which is `T-3`. The id is kept for numbering stability; nothing cites it as live | (formerly R9; the serializer; E-META) | spec:§7, §8.2 |
| T-3 | A **pipeline** conflict, not two answers to one question: §8.2 has the serializer treat `meta.events_archived_through` as `0` "when the row is absent (a missing row must never drop events)", so a database without the row still serializes a dump; §8.1's serializer contract states no synthesis of a missing `meta` row — it fixes table order, row order by full PK, explicit column lists, one escape form and no PRAGMAs, all over the rows the database holds — so that dump's `meta` lacks the row too; and §8.5 then **refuses** to load a dump whose `meta` lacks it. The tolerance upstream produces output the loader downstream rejects, and no section names the step that would reconcile them | the serializer; `load`; E-META's absent-row invariant | spec:§8.1, §8.2, §8.5 |
| T-4 | "A dangling home is unrecordable (the artifact must exist to be linked)" versus ephemeral classes being existence-exempt by design — a `home` role on an ephemeral class is both recordable and dangling, and `stale` ignores it | E-ALINK invariants; R3; R13 | spec:§5.8, §6.2 |
| T-5 | **Withdrawn — misfiled.** The reading that raised it was that "no side effects on tracker state, with exactly one named exception" is contradicted by the version gate's migration. §6.1's sentence scopes the promise to the verb's own body and discloses the escalation ahead of it, in the same sentence: gate first, "the verb's own body **then** runs `query_only`". So the exception count and the escalation describe different phases and never competed. The id is kept for numbering stability; nothing cites it as live | (formerly `prime` and every read verb; E-DB) | spec:§6.1, §8.6 |
| T-6 | R13 is listed among the filesystem/git-bound rules `--fast` skips, yet §7's own `--quiet` example line reads `verify: advisory R10, R13 (run 'selftracked verify' for detail)` — the pre-commit path cannot report a rule it does not run | `verify --fast --quiet`; the pre-commit hook | spec:§7 |
| T-7 | A criterion's text is permanent: `epic_criteria` carries a no-delete trigger and `edit`'s flag set has no criteria flag, so a typo in a criterion — including a runnable one the close gate executes — has no correction path, against `edit`'s stated role as the corrections door | E-CRIT; `epic close` condition (3) | spec:§5, §5.4, §6.2 |
| T-8 | `prime`'s field order is declared "part of this contract" while the same paragraph admits its own enumeration "has never been in payload order" and directs the reader to the struct instead — the normative order is stated by reference to an artifact this document cannot read | `prime` JSON contract | spec:§11.1 |
| T-9 | The skip marker is converted by "the next write verb — **or `load`**, which is what runs after a divergence", but plain `load` "refuses any existing" database, and after a divergence one exists; only `load --force` can run there, and that is the branch that discards state | E-SKIP; §8.4 recovery | spec:§6.2, §8.4, §11.1 |
| T-10 | The task transition matrix permits DONE/WONT-DO/DUPLICATE → OPEN while `set-status` refuses exactly that edge, reserving it for `reopen`. The schema is deliberately looser than the verb, so a raw UPDATE reaches OPEN **without** the `dup_of` and duplicates-link clearing `reopen` performs — which is what R7 then has to catch | E-TASK; R7 | spec:§5, §6.2, §7 |
| T-11 | §2 defines an epic as "a goal decomposing into ≥2 stories", but the cardinality binds only at the close boundary, so a zero- or one-story ACTIVE epic is legal state and the definition is discovered as a blocker at close time | E-EPIC; close condition (6) | spec:§2, §6.4 |
| T-12 | `init [--force]` is in the verb catalog; §9 never defines it, and §16 makes non-overwrite "what makes `init` safe to re-run on a live repository" | E-SCAFFOLD | spec:§6.2, §9, §16 |
| T-13 | `--legacy`'s scope: §6.2 lists "terminal states insertable" among its relaxations, while §5 and §10 derive terminal insertion from the INSERT path being open on **any** import, and §5's parenthetical says `--legacy` *alone* additionally admits synthesized timestamps | `import`; this reference §8's dimension table | spec:§5, §6.2, §10 |
| T-14 | §6.4's post-close vocabulary is introduced for "a terminal epic (**CLOSED or DISSOLVED**)" and its closed list names `V-n` rows first — but §5.7's schema comment says the verb "refuses V-rows unless the epic is CLOSED" and §6.2's `worklog` row says "V-N rows (epic must be CLOSED)". A DISSOLVED epic is terminal and not CLOSED, so §6.4's list is over-broad for it by exactly one item; the `--corrects` half of the same list carries no epic-status condition anywhere and is consistent | E-EPIC's post-close rows (this reference §5.1.2); E-WORKLOG; the `not-closed` refusal | spec:§5.7, §6.2, §6.4 |
| T-15 | §8.6's gate (ii) is stated as "the DB's `user_version` vs N — older triggers migration", with no carve-out for the negative sentinel mark. A `-K` mark is arithmetically older than N, so the stated comparison sends it to migration, while the mark rule in the same section mandates an **exit-2 retryable refusal** naming `load --force`. Both are stated; the step that tells one from the other is implied and never written | E-DB's version gate, the negative-marked row (this reference §7.3.1) | spec:§8.6 |
| T-16 | Whether R16 runs under `verify --fast`, stated both ways by omission in one passage: the skip clause is exhaustive — `--fast` "skips **only**" the serialization-bound R1 (R14 folded in) and the filesystem/git-bound R2, R3, R5, R11, R13 — and R16 is not among them, which leaves it running; but the parenthetical enumerating the pure-SQL rules the fast partition admits, "(R4, R6–R10, R12)", also omits it, which leaves it out. Same class as `T-6`, and the neighbour of `T-17`, which is about the same partition named from a different section. R16 being advisory, no exit code moves either way: the difference surfaces only in `--quiet`'s one stderr line, which names the advisory rules that ran | `verify --fast [--quiet]`; the pre-commit hook's advisory line; this reference §9's `verify` row | spec:§7 |
| T-17 | §8.5 calls its pre-rename battery "the DB-only rule set of §7 `--fast`" and enumerates it as **(R6–R9, R12)**, while §7's own fast partition is **R4, R6–R10, R12 plus R15** — R4 named there explicitly as pure-SQL ("R4's correction-row structure check among them, so a malformed correction is caught at the commit boundary") and R10 moved into the partition by a named amendment. So either §8.5's label is loose and its list is the accurate one, or the list is stale against the partition it names; a load or a migration rebuild that skips R4 admits a malformed correction row the commit boundary would have caught. Sibling of `T-16`, which is the same partition read from §7's side | `load`'s step 6 and the §8.6 rebuild (this reference §10, §10.2) | spec:§7, §8.5, §8.6 |
| T-18 | Every insertable kind has a counter in `import`'s counts line except one: §6.2 fixes the line at five kinds — `path(s)`, `epic(s)`, `story(ies)`, `task(s)`, `worklog row(s)` — and states that the path count was added precisely so no green exit reports all zeros, while §10 gives the JSON reader a `criteria` section whose rows the same line cannot report. A corpus whose only rows are criteria therefore passes the empty-corpus test — which spans "every section the importer writes" — and prints a counts line of five zeros, the exact shape §6.2's reasoning set out to remove | `import`'s counts line; E-CRIT's Creation (this reference §5.2, §10.1) | spec:§6.2, §10 |
| T-19 | §9's list of what `init` creates names every seeded root, the class READMEs, the ADR template, `PROMPT.md`, `STATE.md`, `AGENTS.md`, the `.claude/` files, the hooks, the `.gitignore` entries and the `meta` system rows — and **no `dump.sql`**. §8.4 nevertheless has the divergence sidecar "written by `init`", and defines that sidecar as the hash of "the last dump this DB produced or loaded". The two statements do not fit: either `init` produces a dump §9 does not mention, or it writes a hash of a dump that does not exist, and no section says which | `init`; E-SIDECAR's Creation (this reference §7.4); the derived pair's Creation (this reference §7.8) | spec:§8.4, §9 |
| T-20 | R16 reports a verb-closed epic holding "a criterion with stored `met = 0`" and states that **no verb writes that state** there, making the clause a raw-SQL signature of R12's family — but close condition (3) gates a **runnable** criterion on the outcome of a `criteria check` run at close time, not on the stored value, and the only stated `met` write on the runnable side is that check's 1→0 flip (`SS-46`). An epic can therefore pass the gate holding a runnable criterion whose stored `met` never left 0, in which case R16 flags the ordinary close path and names it a forgery signature | R16; `epic close` condition (3); E-CRIT (this reference §5.2.1, §5.2.2) | spec:§6.2, §6.4, §7 |

## 14. Using this in phase 2

Three properties make this document diffable against an implementation.
Every card field and every table cell is either spec-anchored or named as a
silence, so a divergence is always one of three things: the code contradicts
a `spec:§N` cell (a defect in one of them), the code decides an `SS-n`
(which should become a ratified spec sentence, not a silent convention), or
the code picks a side in a `T-n` (which is an amendment). Cells are citable
as `E-TASK / DONE × reopen`; the one table that belongs to no card, the
derived pair of this reference §7.8, is cited as `PAIR / <row> × <event>`
by the same scheme. And a clean diff over a section proves only
that the section was checked — this reference §12 and §13 are where this
document states what it could not settle.

