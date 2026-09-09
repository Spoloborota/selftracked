# Change: `set-status` refuses a target the task vocabulary does not contain

Target: the raw pass-through site `#28`'s batch left standing at the
`set-status` door — a positional that is not a task status at all. Licensed
**by class** by `docs/v0-spec.md:2504-2524` (**A constraint-class refusal
composes its own message**, amendment
`constraint-refusals-compose-their-messages`, owner ruling on task #113),
which says the convention applies at the remaining raw sites "as their
batches touch them". This is that batch, for task **#285**.

**No normative spec sentence changes.** The spec takes a revision-history
entry, the observable message having changed and `docs/v0-test-design.md`
pinning the string. One `code` token **does** move on one input combination —
the ruling this proposal asks for.

**Citation provenance.** Citations are drafting-time ones, taken 2026-09-06.
Every revision number, count and line citation is **re-derived at
application time**, never inherited from this text.

## Rationale

### The ruling asked

Two observable moves follow; the second needs the owner's word.

1. **The intended one, message only.** `set-status <id> <not-a-status>`
   moves from `constraint failed: illegal status transition <OLD> ->
   <TOKEN> (1811)` to `#NN cannot become "<TOKEN>": that is not a task
   status; the vocabulary is OPEN, IN-REVIEW, NEEDS-TRIAGE, DONE, WONT-DO,
   DUPLICATE, LABEL`. Code `constraint`, exit 1 — unchanged, that being the
   token the driver's abort already produced here
   (`internal/verb/pipeline.go:56`).
2. **A `code` token moves on one input combination.** `set-status <id> BOGUS
   --note '   '` is answered today by `refuseBlankGiven` with code `usage`
   (`internal/verb/pipeline.go:524-529`, reached from
   `internal/verb/tasks.go:1043`); with the vocabulary screen first it is
   `constraint`. §6.1's bullet scopes itself to "the `message` field alone"
   (`docs/v0-spec.md:2512-2513`), so this is **not** covered by it and is put
   to the owner.

**The alternative ordering, and its cost.** Placing the new screen *after*
`screenTransitionNote` preserves the `usage` token, at two costs. (a) A LABEL
row given `BOGUS` would be answered by `screenLabelEdge`
(`internal/verb/tasks.go:1082`) with "#3 is LABEL and cannot become BOGUS:
the LABEL marker status is entered only at creation" — a sentence treating
`BOGUS` as a status and telling the caller something false about why. (b) It
contradicts the ordering already ruled here: `checkStatusFilter` runs ahead
of `checkLabelFilter`, "vocabulary first, combination second"
(`internal/verb/tasks.go:784-785`).

**Recommendation: take the move, screen first.** One refusal class on one
malformed-plus-blank combination is a smaller price than a door reasoning
about a status that does not exist, and nothing pins that combination:
`set-status`'s blank-`--note` `usage` refusal is asserted once, at
`test/surface/surface_test.go:872-876`, over the in-vocabulary `OPEN`.

### What the door does now

`set-status` takes its target as a bare positional and never checks it
against the vocabulary — `target := pos[len(pos)-1]`
(`internal/verb/tasks.go:943`) — and `setStatus` (`:984-1024`) runs only
edge-specific screens: `screenReopenEdge` (`:991`), `screenLabelEdge`
(`:995`), `screenTransitionNote` (`:999`), then the UPDATE at `:1009`, caught
by `tasks_transition` (`internal/schema/ddl.sql:270-276`), whose
`RAISE(ABORT,…)` fires for any pair outside its allow-list — an
out-of-vocabulary `NEW.status` included — with no message composed.
Reproduced on a throwaway tracker: `BOGUS`, the case typo `open` and the
empty string each yield `constraint failed: illegal status transition
NEEDS-TRIAGE -> <token> (1811)` under code `constraint` at exit 1 — a string
naming a status that is not one, naming no task, carrying an extended result
code: the three properties §6.1's bullet exists to remove.

The shape is already paid for and this change only assembles it:
`screenImportStatus` (`internal/verb/import_insert.go:38-45`) is the closed
vocabulary refusal — `refuseConstraint` + `bounded(value)` +
`strings.Join(vocabulary, ", ")`; `checkStatusFilter`
(`internal/verb/tasks.go:758-774`) is its wording for this vocabulary;
`statusVocabulary` (`:753-755`) is a slice, its comment says, "so the refusal
can PRINT it"; `screenLabelEdge` (`:1082-1093`) composes a `set-status`
refusal naming the task by `#NN`.

### Two neighbouring leaks are out of scope

An **in-vocabulary but matrix-illegal** edge still emits `illegal status
transition DONE -> WONT-DO (1811)` — the matrix speaking about two real
statuses, which `docs/v0-entity-state-reference.md:960` records as **not**
rewritten — and leaving IN-REVIEW with an omitted `--note` still emits its
CHECK's text, a known not-yet-landed site (`docs/v0-spec.md:2517-2518`,
pinned by `test/surface/surface_test.go:1023-1030`). So the tests below must
**not** assert `illegal status transition` absent from `set-status`
generally, only from the out-of-vocabulary case.

### What this change does not do

The exit code does not move, nor the `code` token on any invocation but the
one the ruling names; `not-found` stands, the screen running after `scanTask`.
No DDL edit, version bump or migration: `tasks_transition`
(`internal/schema/ddl.sql:270-276`) stays the backstop binding every writer,
§8.5's `load` door included ("a precheck binds this door, the constraint
binds every writer", `internal/verb/tasks.go:121-129`). No edge moves — every
`statusVocabulary` member reaches the screens below, the matrix decides the
same pairs, and neither the matrix-illegal refusal nor the IN-REVIEW `--note`
CHECK is rewritten. No `//nolint:wrapcheck` return is removed, no verb, flag,
positional or usage string changes, so no installed `PROMPT.md` moves.

## Inline delta

### 1. `internal/verb/tasks.go` — the screen

Before (the comment block opening `screenTransitionNote`, `:1027-1029`):

    // screenTransitionNote runs the two `--note` screens `set-status` owes, in
    // the order that decides which one answers (amendment
    // `a-given-flag-carries-text`).

After:

    // screenStatusTarget refuses a `set-status` target the task vocabulary does
    // not contain (task #285, the residue #28's batch left at this door). The
    // positional used to ride straight into the UPDATE, where `tasks_transition`
    // (internal/schema/ddl.sql:270-276) aborted on a NEW.status no task can
    // carry and the driver's own text rode out verbatim — `illegal status
    // transition NEEDS-TRIAGE -> BOGUS (1811)`, a trigger's string naming a
    // status that is not one, no task, and an extended result code. The trigger
    // stays the backstop for every other writer and for every matrix-illegal
    // edge BETWEEN real statuses, which it still reports in its own voice.
    //
    // It stands FIRST among this verb's screens: a token that is not a status
    // at all is the least contingent fact about the invocation, so it outranks
    // the reopen edge, the LABEL edge and the note screens — the order
    // `checkStatusFilter` takes ahead of `checkLabelFilter` (:784-785,
    // "vocabulary first, combination second"). It runs AFTER `scanTask`, so the
    // missing-row door keeps its `not-found`. It prints the whole vocabulary
    // rather than the legal TARGETS: narrowing the set here would restate
    // `screenLabelEdge`'s rule in a second place.
    func screenStatusTarget(id int64, target string) error {
        if slices.Contains(statusVocabulary, target) {
            return nil
        }

        return refuseConstraint("%s cannot become %q: that is not a task status; the vocabulary is %s",
            ref.TaskRef(id), bounded(target), strings.Join(statusVocabulary, ", "))
    }

    // screenTransitionNote runs the two `--note` screens `set-status` owes, in
    // the order that decides which one answers (amendment
    // `a-given-flag-carries-text`).

No import changes: `slices`, `strings` and `.../internal/ref` are already
imported here.

### 2. `internal/verb/tasks.go` — the call site

Before (`:990-993`; `*from = cur.Status` occurs once):

        *from = cur.Status
        if err := screenReopenEdge(id, cur.Status, target); err != nil {
            return nil, err
        }

After:

        *from = cur.Status
        if err := screenStatusTarget(id, target); err != nil {
            return nil, err
        }

        if err := screenReopenEdge(id, cur.Status, target); err != nil {
            return nil, err
        }

### 3. Tests

- **`internal/verb/tasks_test.go`** gains
  `TestSetStatusScreensAnOutOfVocabularyTarget`, a pure-function table over
  `"BOGUS"`, `"open"`, `"IN-PROGRESS"`, `""`, `"OPEN "`. Per case:
  `refusalCode(err) == codeConstraint` (`internal/verb/pipeline.go:56`,
  helper at `internal/verb/terminal_epic_test.go:72-81`); the message carries
  `#7 cannot become`, `that is not a task status` and
  `strings.Join(statusVocabulary, ", ")` — the last stops the printed set
  drifting from a §5 edit — and carries **neither** `illegal status
  transition` nor `constraint failed:`. A second loop asserts every
  `statusVocabulary` member passes. No new import.
- **`test/e2e/testdata/TC-REG-52-set-status-refuses-a-target-outside-the-task-vocabulary.txtar`**,
  new; `test/e2e/e2e_test.go:144-145` runs every file under `testdata`, so
  creating it is the whole registration. Six sections: (1) `set-status 1
  BOGUS` → exit 1, `"code":"constraint"`, the three message fragments, `!
  stderr` on `illegal status transition`, `constraint failed:` and `1811`;
  (2) `open` and `IN-PROGRESS` reach the same door; (3) a LABEL row given
  `BOGUS` takes this refusal, `! stderr 'LABEL marker status'`; (4)
  **negative control**, `set-status <DONE task> WONT-DO --note n` still
  prints `illegal status transition DONE -> WONT-DO`; (5) `#3 is LABEL and
  cannot become OPEN` and `"code":"use-reopen"` still answer their own
  targets; (6) a lawful transition exits 0, `verify` reports `0 violation`.
- **`internal/cli/testdata/tasks-set-status.txtar:19`** is NOT touched: its
  `stderr 'illegal status transition'` is an in-vocabulary edge.

### 4. `docs/v0-spec.md` — revision history only

`:13` — `Status: **DRAFT, revision 3.134 — for owner review.**` becomes
`… revision 3.135 …`. `:1640` — before:

    `pilot-rework`) (rev 3.134) → this revision.

After:

    `pilot-rework`) (rev 3.134) → `set-status` screens its target against the
    task-status vocabulary: a positional the closed set does not contain used
    to ride into the UPDATE, where `tasks_transition` aborted and the driver's
    own text reached the caller — a trigger's string naming a status that is
    not one, no task, and an extended result code. The verb now composes the
    refusal §6.1's constraint-class bullet requires, naming the task, the
    token and the closed set; the matrix stays the backstop for every other
    writer and for every matrix-illegal edge between two real statuses. No
    normative sentence changes, §6.1 being the authority. One JSON `code`
    token moves with it, outside that bullet's message-only scoping and
    ratified by the owner: `set-status <id> <not-a-status> --note '   '`,
    `usage` today, is `constraint` under the screen that now stands first
    (`set-status-refuses-a-status-outside-the-vocabulary`, §6.1; task **#285**)
    (rev 3.135) → this revision.

The applier assigns the **next free** revision, not `3.135`.

### 5. `docs/v0-test-design.md` — one new regression row

The deltas below are stated against the file as of 2026-09-06 and are
**re-derived by the applier** — other proposals may land first, moving every
number and line here (`scripts/check-test-design.py` checks the counts and
fails without them):

| where | now | must become |
|---|---|---|
| `:3` | `Revision 84, 2026-09-06.` | `Revision 85, ` + application date |
| after `:4482` (`TC-REG-51`, last in §10) | — | the new six-cell row below |
| `:4576` | `As of revision 84: **1881 cases** across 28 section prefixes —` | `As of revision 85: **1882 cases** across 28 section prefixes —` |
| `:4577` | `` `contract` 1654, `char` 176, `regression` 51, and no `pending` row left. `` | the same with `` `regression` **52** `` |
| `:4594` | `\| TC-REG \| 51 \| TC-SW \| 21 \|` | `\| TC-REG \| 52 \| TC-SW \| 21 \|` |

Prefix count stays 28; `char` and `contract` are unchanged. The new row,
whose `cites` cell must match `CITES_OK`
(`scripts/check-test-design.py:47-52`):

    | TC-REG-52 | `#285` — `spec:§6.1` / `set-status`; a target outside the task-status vocabulary | regression | cli | a positional the closed set does not contain (`BOGUS`, the case typo `open`, the plausible-but-absent `IN-PROGRESS`) → exit 1, code `constraint`, and a message the tool composed: the task by `#NN`, the token given, and the seven statuses — with NONE of `illegal status transition`, `constraint failed:` or `1811`, where the trigger's own text used to ride to the caller verbatim. ORDERING: a LABEL row given `BOGUS` takes this refusal and not `screenLabelEdge`'s, which would otherwise call the row unable to "become BOGUS" as though BOGUS were a status — vocabulary first, combination second. NEGATIVE CONTROL in the same fixture: a matrix-illegal edge between two REAL statuses (DONE → WONT-DO) still prints `illegal status transition DONE -> WONT-DO`, separating "composed a message" from "moved an edge" | `#285`, `spec:§6.1`, `SS-26` |

§13's "thirteen filed outside the two audits" sentence is tracked as task
**#291** and is not part of this proposal.

### 6. `docs/v0-entity-state-reference.md` — two riders

`:3` — `Revision 43, 2026-08-30.` becomes the next revision + date, and a
`**Revision 44** applies one amendment …` paragraph is added after the
`**Revision 43** applies …` one (`:748`), in its shape.

`SS-26`, `:4290` — one sentence is **inserted** immediately before the
entry's final sentence, which begins `The gap this entry stays live on is now
the **residue the §8.5 `load` door reaches**:`; the rest is byte-identical:

    **`set-status`'s out-of-vocabulary target has since landed too** (amendment `set-status-refuses-a-status-outside-the-vocabulary`, task **#285**): a positional the closed task-status set does not contain is screened by the verb, its refusal naming the task, the token and the vocabulary, with no driver text and no extended code — pinned by `TC-REG-52`.

The `X:matrix` legend, `:960` — the cell's clause `` …screened by the verb
(task #28). `` becomes:

    …screened by the verb (task #28), nor for a target outside the task-status vocabulary, screened since task **#285** — it still says exactly this for a matrix-illegal edge between two REAL statuses, the case that amendment leaves to the trigger.

## Status

Size class **full** — `.claude/CLAUDE.md` non-negotiable 1: "A light proposal
whose applying commit touches code or tests was misclassed: redo it as full."
This one touches `internal/verb/tasks.go`, two test files, the spec, the test
design and the entity-state reference. Review tier **FULL** —
`.claude/critic-lenses.md` §0: the tier follows the riskiest object class
touched, here **code**, which §0's table places at FULL. The FULL round was
held on 2026-09-09 as critic round R2 (task **#304**, run
2026-09-09-120806-r2-small-fix-batch); its outcome is recorded in
`docs/research/2026-09-09-r2-critic-round-outcome.md`.

Task **#285** ("`set-status` leaks a raw SQLite extended code for an
out-of-vocabulary target status"). Status: **ACCEPTED 2026-09-06; applied — see the
applying commit.**

## Ratification

Owner ruling, 2026-09-06, recorded by meaning: "Accepted as recommended — the vocabulary screen stands first; the `usage` → `constraint` move on the blank-note combination is accepted." Tracker: task #285.
