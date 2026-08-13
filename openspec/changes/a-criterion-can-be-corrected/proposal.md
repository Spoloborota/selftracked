# Change: a criterion can be corrected

Target: `docs/v0-spec.md` §6.2's `criteria` row (`docs/v0-spec.md:1334`) —
the catalog row gains a fourth subverb and its contract — and §6.4's
terminal-write list (`docs/v0-spec.md:1400`), which enumerates the writes a
CLOSED or DISSOLVED epic refuses and must name the new door among them.
`internal/verb/criteria.go`: a new `edit` sub beside `add`, `met` and
`check` (`internal/verb/criteria.go:60-89`). Two further **spec-side**
targets. The first is not the schema: §5's `epic_criteria` block carries a
twelve-line commentary paragraph (`docs/v0-spec.md:808-819`) that exists in
the spec **only** — `internal/schema/ddl.sql:53-57` and the dump's DDL
(`.selftracked/dump.sql:54-58`) carry the five-line comment without it —
and one of its sentences, "The door is the only place it is refusable:
`epic_criteria` has no delete, so a stored one is permanent"
(`docs/v0-spec.md:813-815`), is falsified by this change. It is corrected
here at **no** schema cost, because the bytes the loader compares are
`ddl.sql`'s and this paragraph is not among them.

The second is **R16's own enumeration** (`docs/v0-spec.md:1494`), which
names, by name, the verbs that write no state for an unmet criterion on a
verb-closed epic: "`criteria add`/`met` refuse, `criteria check` is
report-only, `import` refuses to re-declare an existing epic". `criteria
edit` joins that class the day it exists — the terminal guard refuses it
there exactly as it refuses `add` and `met` (see "Interaction" below) — so
R16's underlying claim survives untouched while its enumeration goes
silently incomplete the moment the verb lands. The edit is
**additive and one word class wide**: the parenthesis is to read
"`criteria add`/`met`/`edit` refuse, `criteria check` is report-only,
`import` refuses to re-declare an existing epic", and nothing else in R16
moves. A reader auditing the rule would otherwise meet an enumeration that
silently omits a fourth verb in the class it enumerates.

Riders at application time:
`docs/v0-entity-state-reference.md` §5.2 item 6 ("Deletion", `:1104-1108`),
whose sentence "No verb edits criterion text either" this change falsifies,
and its §5.1.2 epic-status guard table (`:942-944`), which carries a row per
criteria subverb; `docs/v0-test-design.md`'s `E-CRIT` block, where
`TC-CRIT-20` (`docs/v0-test-design.md:785`) pins the very absence being
removed; the generated agent contract
(`internal/scaffold/templates/PROMPT.md:225-226` for the catalog line and
`:264` for the terminal-refusal list, with `PROMPT.md` and
`internal/scaffold/testdata/golden/PROMPT.md` regenerated with it).

**No schema change, no schema-version bump, and no edit to
`internal/schema/ddl.sql` or to the spec's §5 DDL block.** Revision bump:
the next free number at application time (3.83 is current at drafting,
`docs/v0-spec.md:13`).

Status: **accepted** · owner ruling **user-signed 2026-08-13** (option
beta), recorded verbatim in task #65's `status_note`, with the severity
re-derived in the same ruling · raised 2026-07-25 as task #65, unhomed,
from the spec-derived oracle's `T-7`
(`docs/v0-entity-state-reference.md:3609`) and `SS-12` (`:3524`) · review
tier FULL (plan §5, D-EP7) · **applied rev 3.84 spec-side** (§5's
`epic_criteria` commentary, §6.2's `criteria` row, §6.4's terminal list,
§7 R16's enumeration) on 2026-08-13, with
`docs/v0-entity-state-reference.md` rev 15 and
`docs/v0-test-design.md` rev 28 riding along and the generated agent
contract regenerated with them; **code applied 2026-08-13** — the
`criteria edit` sub, the text gate it and `criteria add` now share, and
the twenty-four test shapes below.

Every line citation in the body below is a **drafting-time** one, true
against commit `8c11010`; the riders this landing edited moved some of
them, and the landed locations are named in the two application addenda at
the end.

## Why

`epic_criteria` has no correction path of any kind. The table's only
trigger is a `BEFORE DELETE` refusal — `grep -n "ON epic_criteria"
internal/schema/ddl.sql` returns exactly one line,
`internal/schema/ddl.sql:251` — and the `criteria` verb offers three
subverbs, `add`, `met` and `check` (`internal/verb/criteria.go:60-89`;
the binary answers `criteria needs a subverb; one of: add met check`).
`edit`'s flag set never reaches the table: its branches rewrite a task's
`title`/`note`/`epic`, an epic's `goal`
(`internal/verb/tasks.go:1279-1296`) and a story's
`title`/`dod`/`consumes`/`produces` (`internal/verb/tasks.go:1355-1394`),
and nothing else.

For an **owner-attested** criterion that is a nuisance: the wording is
wrong, `criteria met` will still attest it, and the epic closes on a
criterion that says the wrong thing. For a **runnable** one it is a dead
end, and the ruling's re-derived severity is the measured one.

**Measured 2026-08-13** against a binary built from this working tree, in a
throwaway tracker created in a scratch directory outside this repository
(no command touched this repository's own `.selftracked/`). An ACTIVE epic
`demo`, one runnable criterion carrying a typo, `$ go tset ./...`:

1. `criteria check demo` →
   `criterion 1: FAIL go tset ./...: go tset: unknown command (exit status
   2)`, then `{"code":"criteria","message":"a runnable criterion failed"}`,
   **exit 1**. It will fail identically forever: the command is stored, and
   nothing rewrites it.
2. `criteria met demo 1 --evidence "corrected by hand"` →
   `{"code":"runnable","message":"criterion 1 is runnable; \`criteria
   check\` is its only judge"}`, **exit 1**
   (`internal/verb/criteria.go:229-231`). The attested route is closed by
   design, and correctly so — an owner's word must not stand in for an
   execution (§5.4).
3. `criteria edit demo 1 --text '$ go test ./...'` →
   `{"code":"usage","message":"unknown criteria subverb \"edit\"; one of:
   add met check"}`, **exit 2**. There is no door.
4. Adding the corrected criterion beside the broken one does not help:
   after `criteria add demo --text '$ go test ./...'`, both stories driven
   to DONE with commits and gates, `epic close demo` →
   `{"code":"blocked","message":"epic:demo cannot close:\n  (3) criterion 1
   failed: go tset ./..."}`, **exit 1**. Close condition (3)
   (`docs/v0-spec.md:1385-1386`) consumes the same engine `criteria check`
   does — `runCriteria`, `internal/verb/close_conditions.go:138-175` — so
   the broken criterion blocks the close whatever else the epic carries.
   The epic is **permanently uncloseable**.
5. The only terminal state still reachable is abandonment:
   `epic dissolve demo --why "…"` → `epic:demo -> DISSOLVED`, exit 0, and
   `criteria check` there is report-only. An epic whose goal was achieved
   is recorded as dissolved because one criterion holds a typo.

All five reproduced. That is the whole premise: **a misworded runnable
criterion has no route at all today**, and the loss is not a wrong word in
a record but an epic that can never be closed honestly.

**Why an edit and not a delete.** The ruling names option beta and the
schema agrees with it: the trigger bans DELETE, not UPDATE
(`internal/schema/ddl.sql:251`, the only trigger on the table), so a
correction is expressible without touching the DDL, while a removal is
not — a `criteria rm` would need the trigger relaxed, which is a
schema-version change and a hole in "history is moved, never deleted"
(`internal/schema/ddl.sql:229-231`). An in-place UPDATE with an `old→new`
event is also the shape the corrections door already uses everywhere else
it exists: the epic goal and all four story fields are rewritten in place
and logged `old→new`, both operands bounded
(`internal/verb/tasks.go:1294`, `:1388`).

## The contract

**Signature.** `criteria edit SLUG SEQ --text|--criterion T [--json]` — the
epic slug, the criterion's `seq`, and the replacement text. `seq` is
positional, exactly as `criteria met SLUG SEQ --evidence E` takes it; the
subverb's arity is 2.

**The text flag is the one flag under two names.** `--text` and
`--criterion` resolve through the same `criterionFlag` helper `criteria
add` uses (`internal/verb/criteria.go:105-129`), including its refusal when
both are supplied with **different** values, and the resolved flag name is
carried into the text refusals so a message quotes the spelling the caller
typed. The alias is not re-litigated here: `one-name-for-the-criterion-field`
made `criterion` an accepted spelling of this field on every door it has,
and a fourth door that accepted only one of them would re-create the
mistake that amendment closed.

**Refusal set.** Every row is a verb-body refusal at **exit 1** unless
marked otherwise; the JSON error envelope is §6.1's and is untouched.

| Condition | `code` | Notes |
|---|---|---|
| The epic is CLOSED or DISSOLVED | `terminal` | `refuseTerminalEpic` (`internal/verb/terminal_epic.go:55`), the same guard `criteria add` and `criteria met` already carry (`internal/verb/criteria.go:164`, `:222`) — no carve-out, `allowClosed` false. The message names the routes the epic's own status admits, per `terminal-route-clauses-apply`. |
| No epic by that slug | `not-found` | The guard resolves the slug first and reports a missing epic rather than passing silently (`internal/verb/terminal_epic.go:121-134`). |
| No criterion at that `seq` on that epic | `not-found` | `lookupCriterion` (`internal/verb/criteria.go:193-205`), which distinguishes `sql.ErrNoRows` from a driver failure — the latter rides out wrapped to exit 2, established by task #120 and not renegotiated here. |
| `SEQ` is not an integer | `usage` | `criteria met`'s precedent verbatim (`internal/verb/criteria.go:210-213`), the token bounded. |
| Neither text flag given, or the value is blank | `usage` | `blankText` (`internal/verb/pipeline.go:436`); the message names **both** spellings, as `criteria add`'s does (`internal/verb/criteria.go:140-142`), for the reader who arrived from the corpus side. |
| The value is not valid UTF-8 | `invalid-utf8` | `validateText` (`internal/verb/pipeline.go:463`), naming the byte offset and nothing of the content — the rev-3.82 gate `invalid-utf8-is-refused-at-every-text-door`, which is a gate on **every text door** and therefore on this new one by its own terms, not by analogy. |
| The value carries a C0 control character or DEL | `control-chars` | The same call, the same closed set (`the-control-character-gate-names-its-set`); the offending rune is rendered `0x%02x`, never raw. |
| The value is runnable but names no command — `$ `, or `$ ` and whitespace only | `usage` | The `criteria add` gate (`internal/verb/criteria.go:156-161`, amendment `runnable-criteria-name-a-command`) applied at this door too. Without it `criteria edit` is a **bypass** of a gate the project shipped deliberately: a criterion no surface settles honestly could be written by editing a lawful one into that shape. |
| The new text equals the stored text | `no-change` | **Derived, not ruled** — see "Choices this ruling does not pin". The ground is the reset below: an edit that changes nothing would still blank `met` and `evidence`, destroying a valid attestation for no benefit. `edit`'s task branch already refuses `no-change` (`internal/verb/tasks.go:1436`, amendment `edit-flag-presence-and-no-change-are-stated`). |

Dispatcher-level failures — an unknown flag, the wrong argument count —
stay **exit 2** and are not this verb's to shape (§6.1,
`usage-names-a-code-not-an-exit-class`).

**The write.** One statement inside one transaction:

    UPDATE epic_criteria SET criterion = ?, met = 0, evidence = ''
    WHERE epic = ? AND seq = ?

`seq` is never reallocated: the criterion keeps its identity, which is what
makes the event's `old→new` readable and what keeps every reference to
"criterion 3" — in a blocker line, in a prior events row, in an owner's
note — pointing at the same row. The row's ordering in the dump is
`(epic, seq)`, so an in-place rewrite moves nothing and the dump stays
deterministic.

**Why `met` and `evidence` reset.** An attestation attests a **wording**.
`evidence` on an attested criterion is the owner's prose about the
criterion as it then read; `evidence` on a runnable one is a recorded
`PASS`/`FAIL` line naming the command that ran
(`internal/verb/close_conditions.go:219`). Neither survives a change of
the thing it is about: keeping `met=1` across an edit would let an epic
close on a criterion whose text nobody ever attested and whose command
never ran — a rewrite of the acceptance record with the acceptance left
standing, which is the exact failure `terminal-epics-refuse-reopening-writes`
protects the closed case from. The reset makes the correction honest and
cheap: the next `criteria check` re-executes and re-records, or the owner
re-attests with `criteria met`. The schema permits the pair without
argument — the CHECK is `met = 0 OR evidence <> ''`
(`internal/schema/ddl.sql:64`), so `met=0, evidence=''` is the same
state `criteria add` creates.

**The event.** One row, `entity = epic:SLUG`, `event = 'criteria'` — the
family every criteria write already uses (`internal/verb/criteria.go:173`,
`:237-240`, `:326-329`) — with an **edit-class detail** in §5.9's `old→new`
form:

    edit N: <old text>→<new text>

**both operands bounded** at the 40-rune `editPrefix` with the `…` marker
(`internal/verb/tasks.go:1072`, `:1088-1095`), which is §5.9's stated
`detail` contract for edits and §11.1's render bound for what a surface
emits (`docs/v0-spec.md:2353-2361`). Criterion text is unbounded prose and
the trail carries pointers, not archives: the full new value is in the row
and in every dump after this write, the full old value in the prior
committed dump **where one exists** — a qualifier that carries weight and is
stated under "Consequences accepted".

**The detail names what the write destroyed.** A row standing at `met=1`
carries that fact into its own event:

    edit N (was met; evidence cleared): <old text>→<new text>

A row at `met=0` that nonetheless held an evidence line — a recorded
`FAIL`, or an attestation `criteria check`'s regression flip already
cleared — reads `edit N (evidence cleared): …`, and a row that carried
neither takes the plain form above. The parenthesis is not a second copy of
the contract: the reset is this verb's fixed semantics and needs no
per-row restatement, but *which* of those states this row stood in before
the write is a fact about the row, and nothing else records it.
For a criterion seated by `import` it is the only record there will ever
be: `insertCriteria` inserts `met` and `evidence` directly and returns no
event at all (`internal/verb/import_insert.go:512-525`), so an
import-seeded attestation has no creation row in the trail — this edit
event is where its destruction is traced, or nowhere.

**Success output.** Text: one line naming what happened to both halves,
`criterion N edited; met and evidence cleared`. Under `--json`, one
document and nothing beside it (§6.1, `json-success-shapes-are-stated`),
its keys mirroring that line and carrying the affected identifiers and the
action: `{"epic": SLUG, "seq": N, "action": "edit", "met": false}`. Exit 0.

The write's tail is the ordinary one: the tracked `.selftracked/dump.sql`
and `STATE.md` regenerate, as they do after any tracker write.

## Interaction with close condition (3) and `criteria check`

Three interactions, all of them consequences of the reset rather than new
rules:

- **Close condition (3) is unchanged and is the point.** Condition (3)
  passes when `criteria check` passes for every runnable criterion and
  every non-runnable one has `met=1` (`docs/v0-spec.md:1385-1386`). After
  an edit, the corrected runnable criterion is re-executed by the close's
  own run — condition (3) reads a runnable criterion **through a run at
  close time**, not through the stored `met` — so a corrected command that
  now passes unblocks the close on the spot. An edited **attested**
  criterion, by contrast, blocks the close until it is re-attested, which
  is the reset working as intended.
- **`criteria check`'s regression flip is untouched.** The `1→0` flip on a
  failing re-run (`internal/verb/close_conditions.go:217-237`) is a
  different mechanism with a different trigger; the edit's reset does not
  replace it, extend it, or interact with it beyond leaving `met` at the
  value a fresh criterion has.
- **`prime`'s `criteria_unmet` count rises by one** for an ACTIVE epic at
  the moment of an edit that cleared a `met=1` row, and falls again when
  the criterion is re-checked or re-attested. That is the count reporting
  the truth; no surface needs a change.
- **R16 cannot be reached from this door.** R16 reports a stored `met = 0`
  on an epic **this tracker closed by verb**; the terminal guard refuses
  this verb there, so no `criteria edit` can produce an R16 finding. That
  refusal is precisely why R16's enumeration of the verbs that write no such
  state gains this one (`docs/v0-spec.md:1494`, the additive edit stated in
  "Target").

## Test obligations

Each shape asserts the exit code, the JSON `code` where one is expected,
and the **stored state after the call** — a correction verb whose refusal
fires after the UPDATE would be the defect in its own repair.

1. **The motivating case, end to end.** ACTIVE epic, two stories DONE with
   commits and gates, one runnable criterion holding a typo →
   `epic close` blocked naming criterion 1 → `criteria edit SLUG 1 --text
   '$ <a command that passes>'` → exit 0 → `epic close` exits 0. This is
   the red-then-green proof of the premise measured above; without it the
   suite pins a verb but not the thing the verb exists for.
2. **`met` and `evidence` reset.** An attested criterion at `met=1` with
   evidence → edit → the row reads `met=0`, `evidence=''`; and separately,
   a runnable criterion whose `criteria check` recorded a `PASS` line →
   edit → the same two columns cleared. Both assert on the stored row, not
   on the printed line.
3. **The event, in all three of its shapes.** After an edit, the epic's
   trail carries exactly one new `criteria` row: `edit N: old→new` on a row
   that was neither met nor evidenced, `edit N (was met; evidence cleared):
   old→new` on a `met=1` row, and `edit N (evidence cleared): old→new` on a
   `met=0` row holding a recorded `FAIL` line. The three are asserted
   separately, because the parenthesis is the only trace the destroyed
   attestation leaves. An old value longer than 40 runes is clipped with the
   `…` marker, asserted against an independent oracle rather than by calling
   the bounding function under test (precedent:
   `internal/verb/artifacts_test.go:122-125`'s `boundedCut`).
4. **Terminal guard, both statuses and both provenances.** Verb-closed,
   import-closed and DISSOLVED epics → `{"code":"terminal"}`, exit 1, the
   criterion row byte-identical after. The import-closed case is asserted
   explicitly because `refuseTerminalEpicExcept`'s carve-out exists and
   this door does not take it.
5. **Unknown `seq`, unknown slug, non-integer `seq`** → `not-found`,
   `not-found`, `usage`; no row anywhere changed.
6. **The both-flags refusal and its boundary.** `--text A --criterion B` →
   `usage`, nothing written; `--text A --criterion A` → the refusal does
   **not** fire and the edit lands — the stated condition is *different*
   values (`internal/verb/criteria.go:115-123`).
7. **The text gates at this door.** A blank value, an invalid UTF-8
   sequence, a C0 control character, and a bare `$ ` (and `$ ` plus
   whitespace) → the four refusals in the table above, each naming the flag
   spelling the caller used, and the stored criterion unchanged in every
   case. The bare-`$ ` case is the bypass test: it must refuse here exactly
   as it refuses at `criteria add`.
8. **`no-change`.** An edit whose text equals the stored text → `no-change`,
   exit 1, **and `met`/`evidence` unchanged** — the second assertion is the
   one that matters, since the refusal exists to protect them.
9. **Kind flip in both directions.** An attested criterion edited into a
   runnable one becomes executable by `criteria check`; a runnable one
   edited into attested prose becomes attestable by `criteria met` and is
   no longer executed. Both assert the post-edit classification through the
   behaviour of the other verb, not through a stored flag — kind is carried
   in the text and there is no column to inspect.
10. **`--json` on success** parses as one document with the four keys and
    nothing beside it, and its keys carry what the text line says — both
    assertions belong to **this subverb's own test**, because the sweep
    below does not make them. The registry-walking sweep
    `json-success-shapes-are-stated` installed
    (`TestEveryRegisteredVerbHasJSON`,
    `internal/cli/dispatch_test.go:227-238`) walks the registry and asserts
    that every registered sub **declares a `--json` flag** — flag presence,
    not document content — and it must continue to pass with a fourth
    `criteria` sub registered. (§6.1's own phrasing, "the registry-walking
    test that drives every sub" (`docs/v0-spec.md:1174`), reads wider than
    what that test does; the imprecision is inherited, is noted here so this
    obligation does not repeat it, and is not repaired by this change.)
11. **`TC-CRIT-20` is re-scoped, not deleted.** Its current text pins that
    "no route rewrites the text and none removes the row"
    (`docs/v0-test-design.md:785`). Half of that is now false and half
    stays true: the row still cannot be **removed**, and the delete
    trigger's refusal is the assertion worth keeping.

## What this change does NOT do

- **It does not touch `internal/schema/ddl.sql`, comments included.** That
  file is emitted verbatim into every dump and the loader refuses a dump
  whose DDL block does not match it byte for byte
  (`.selftracked/dump.sql:2-9`), so **even a comment edit there is a
  schema-version change**, not a patch — the file says so itself. No
  column, no trigger, no DDL comment moves, and no dump migrates. The
  spec-side §5 commentary corrected by this change
  (`docs/v0-spec.md:808-819`) is **not** in those bytes:
  `internal/schema/ddl.sql:53-57` and `.selftracked/dump.sql:54-58` carry
  the shorter comment, verified by reading all three.
- **It does not add a delete.** `epic_criteria` keeps its `BEFORE DELETE`
  refusal (`internal/schema/ddl.sql:251-252`) and a criterion added by
  mistake is still permanent as a **row**; what changes is that its text is
  no longer permanent. Correcting a superfluous criterion into an
  already-satisfied or plainly-attestable one is the route that exists,
  and it is deliberately not disguised as a removal.
- **It does not touch `criteria met`'s runnable refusal.** A runnable
  criterion is still `criteria check`'s alone to judge
  (`internal/verb/criteria.go:229-231`); this change gives the operator a
  way to fix the *command*, never a way to attest it by hand.
- **It does not make `criteria check` or close condition (3) forgiving.**
  A failing command still fails, still stops the run at the first failure,
  and still blocks the close.
- **It does not extend the generic `edit` verb.** The correction lives on
  the `criteria` family, where the epic slug and the `seq` already are;
  `edit`'s reference grammar addresses tasks, epics and stories, and a
  `(epic, seq)` pair is not a `ref.Ref`. §6.2's `edit` row is unchanged.
- **It does not reach `import` or `load`.** Both still seat criteria rows
  directly, including rows this door would refuse; that is §8.5's and §10's
  stated posture. **No rule catches what they seat here**, and this proposal
  claims none: R17 checks stored text for UTF-8 validity, the C0/DEL set,
  and §4's grammar and bounds for a named identifier list
  (`docs/v0-spec.md:1495`) — `epic_criteria.criterion` is unbounded prose,
  is not in that list, and the runnable-but-names-no-command shape is not in
  R17's checked set at all. A bare-`$ ` criterion seated by `import` or
  `load` is therefore invisible to `verify`. That is the live gap the code
  itself records at the bare-`$ ` gate, in the comment standing over it
  (`internal/verb/criteria.go:147-155`): such a row makes `criteria check`
  and close condition (3) "execute an empty command that trivially succeeds
  and record that as evidence (task #119)" (`:151-152`). What this change
  adds for it is a **repair** — the kind flip of obligation 9 — not a
  detection control.

## Consequences accepted

- **The bare-`$ ` refusal keeps its force and loses one of its reasons.**
  `docs/v0-spec.md:813-815` justifies refusing the bare prefix at the door
  partly by permanence — "the door is the only place it is refusable …
  a stored one is permanent". After this change a stored one is
  correctable, so that half of the justification goes; the refusal itself
  stays, and gains a second door (this one) rather than losing its own.
  The paragraph is corrected in the same landing, which is possible only
  because it is spec commentary and not part of the compared DDL bytes —
  had the sentence lived in `ddl.sql` it would have cost a schema-version
  change and a migration of every tracked dump, for a comment.
- **An edit is not undoable.** The old text survives only as the bounded
  prefix in the events row and in full in the prior committed dump — §5.9's
  stated limitation, which this door inherits unchanged: a criterion edited
  twice between commits leaves its first text nowhere but two bounded
  prefixes. The stronger case is the one worth stating plainly, because the
  fallback it names does not exist: `dump.sql` regenerates in the working
  tree after every write but reaches git only at a commit, so a criterion
  **added and then edited inside one uncommitted session** has no prior
  committed dump holding its text at all. Beyond the 40-rune prefix in its
  event, the original wording is then gone permanently — not recoverable
  from a stale copy, because there is no earlier copy.
- **The door can also weaken a criterion, and that is a review matter, not
  a gate.** The corrections door is symmetric: `criteria edit SLUG N --text
  '$ true'` (or `$ exit 0`) replaces a legitimately failing command with a
  trivially passing one. It is a syntactically valid runnable criterion, so
  every gate in the table above passes it — including the bare-`$ ` refusal,
  which only catches a prefix naming no command — and close condition (3),
  which re-executes at close time
  (`internal/verb/close_conditions.go:138-175`), then passes on the weakened
  text and the epic closes. This is the flip side of the door: what today
  makes an epic permanently uncloseable, forcing a real fix or a `dissolve`,
  becomes something an operator can also settle by lowering the bar. **No new gate
  is invented for it**, because no gate can tell a correction from a
  capitulation by reading the replacement text — the ruling pinned an
  in-place UPDATE, not an adjudicated one. The trust model is the one that
  already governs `edit --goal` and a story's DoD, and it is the same
  channel: the change is *visible*. The dump diff carries the new criterion
  text and the cleared `met` side by side in one review, the `criteria`
  event names the bounded old text and, when there was an attestation, that
  it was destroyed (see "The event"), and weakening a criterion is the
  owner's to catch there — exactly as weakening a DoD is.
- **A misworded criterion an epic already closed on stays misworded.** The
  terminal guard is absolute here, and correcting the record of a closed
  acceptance is precisely the rewrite §6.4 forbids. The route for a closed
  epic remains what §6.4 already names.

## Choices this ruling does not pin

Each of these was decided in the contract above by consistency with a
landed rule rather than by the ruling's own words, and each is overridable
by the owner without disturbing the rest.

1. **The event name.** The ruling says "edit-class event with bounded
   old-to-new". Two readings are available and both are lawful under the
   `events.event` CHECK: `event='criteria'` with an edit-shaped detail (the
   contract above), or `event='edit'` on the `epic:SLUG` entity, which is
   what `edit --goal` writes (`internal/verb/tasks.go:1292-1295`). The
   contract takes the first because it keeps every criteria-related event
   under the one name an agent filters on, and because `edit` on an
   `epic:SLUG` entity already means "the epic's goal changed" — a second
   meaning under the same name, distinguished only by a detail prefix, is
   the ambiguity the first reading avoids.
2. **The `no-change` refusal.** The ruling is silent. The contract refuses,
   on the ground that the alternative silently discards an attestation. The
   opposite precedent exists and is deliberate: the story branch applies
   every flag it is given and compares against nothing
   (`internal/verb/tasks.go:1349-1354`), and `edit --goal` likewise. If the
   owner prefers the permissive reading, the reset makes it a data-losing
   no-op rather than a harmless one, which is why the contract chose
   otherwise.
3. **The `--criterion` alias on this door.** Derived from
   `one-name-for-the-criterion-field`, which speaks of "both doors" — the
   flag and the corpus field — and not of a door that did not exist. The
   contract extends it; the narrower reading would accept `--text` only.
4. **Whether the text output mentions the reset.** The contract prints
   `criterion N edited; met and evidence cleared` and carries `"met": false`
   in the JSON, so the caller sees the second effect — the same fact the
   event's detail records for the reader who arrives later ("The event"),
   which is what makes the three surfaces agree. A bare
   `criterion N edited` would match `criteria add`'s terser style at the
   cost of hiding the destructive half.
5. **Whether an edit that changes a criterion's KIND is refused.** The
   contract allows it in both directions, and test obligation 9 pins it —
   it is the repair for a bare-`$ ` row seated by `import` or `load`, which
   is otherwise unsettleable. A stricter door could refuse a kind flip and
   would close that repair.
6. **Nothing in this proposal chooses the criterion's `seq` semantics.**
   `seq` is preserved; a re-numbering or a "supersede with a new seq"
   design was not considered, because the ruling's "in-place UPDATE of the
   wording" excludes it.

## Evidence anchor

Owner ruling, task #65's `status_note` (`.selftracked/dump.sql:433`),
recorded 2026-08-13, its opening stamp and its closing bookkeeping clause
elided and marked: "… option beta via amendment
(a-criterion-can-be-corrected): a criteria edit subverb - in-place UPDATE
of the wording, refuseTerminalEpic guard, edit-class event with bounded
old-to-new, and met/evidence reset on the edited row. Severity re-derived:
a misworded RUNNABLE criterion has no route at all today (criteria met
refuses runnable; check fails forever; close condition 3 consumes that
engine - the epic is permanently uncloseable; demonstrated live). No schema
change: the trigger bans DELETE, not UPDATE, and edit already rewrites
goals/DoDs in place with old-to-new events. …"

The task it rules on is #65, "A criterion cannot be corrected: no verb
edits or removes an epic_criteria row", created 2026-07-25, unhomed. Its
upstream is the spec-derived oracle: `T-7`
(`docs/v0-entity-state-reference.md:3609`) — "a typo in a criterion —
including a runnable one the close gate executes — has no correction path,
against `edit`'s stated role as the corrections door" — and `SS-12`
(`:3524`), which asked the question and recorded the code's answer.

Code and schema, read this pass: `internal/verb/criteria.go:60-89` (three
subverbs, no fourth), `:156-161` (the bare-`$ ` gate this door inherits),
`:193-205` (`lookupCriterion`), `:229-231` (the runnable refusal),
`:232-234` (the UPDATE `criteria met` already performs on this table);
`internal/verb/close_conditions.go:138-175` (`runCriteria`, shared by
`criteria check` and close condition (3)), `:217-237` (`runOne`, the
evidence line and the regression flip);
`internal/verb/terminal_epic.go:55`, `:121-134` (the guard and its
not-found); `internal/verb/tasks.go:1072`, `:1088-1095` (the 40-rune bound
and its `…` marker), `:1294`, `:1388` (the two landed `old→new` details);
`internal/verb/pipeline.go:436`, `:463` (the blank and text gates), `:44`,
`:49` (the `control-chars` and `invalid-utf8` tokens);
`internal/schema/ddl.sql:58-66` (the table and its CHECKs), `:251-252` (the
only trigger on it — `grep -n "ON epic_criteria" internal/schema/ddl.sql`
returns that one line and no other).

The five-step reproduction in "Why" was run 2026-08-13 against a binary
built from this working tree, in a throwaway tracker under a scratch
directory outside this repository; no command in it touched this
repository's own `.selftracked/`.

## Application addendum (2026-08-13, spec-side application)

Recorded at application time, when the proposal's wording met the live
documents. Every judgment call the proposal did not pin is declared here.

1. **Revision 3.83 → 3.84**, the status line (`docs/v0-spec.md:13`) and the
   history entry (`:459`) both. The entry states the premise the change
   exists for — the misworded runnable criterion with no route at all — the
   four sections touched, and the "no schema change" reason, and it says
   plainly what did NOT change: the row stays permanent, only its text does
   not.
2. **The §6.2 contract landed as one paragraph at the END of the `criteria`
   cell, after `met`'s sentence and before the threat model**
   (`docs/v0-spec.md:1355`). Placement is not arbitrary: the threat model is
   the cell's closing clause and is about `check`'s execution surface, so an
   insertion after it would have separated that clause from the verb it
   describes; and the paragraph's first sentence leans on `met`'s, which now
   sits immediately above it.
3. **The catalog signature lists `edit` LAST**, after `check`
   (`docs/v0-spec.md:1355`). The proposal fixes no order. Last rather than
   beside `add` because the three existing subverbs are in the order an
   epic's criteria are worked — declare, attest, execute — and a correction
   door is what is reached after all three, not between two of them.
4. **§6.4's list gains `criteria edit` immediately after `criteria met`**
   (`docs/v0-spec.md:1422`), and the parenthetical amendment list gains this
   slug as its third member. **One sentence was added that the proposal did
   not specify**: that this entry takes no provenance carve-out, an
   import-closed epic refusing it exactly as a verb-closed one does. It is
   stated because §6.4's neighbourhood is where `refuseTerminalEpicExcept`'s
   one carve-out is documented, and a reader meeting a new entry in that
   list has no way to tell which side of it the entry falls on.
5. **R16's enumeration gained exactly one word class** (`docs/v0-spec.md:1519`):
   `criteria add`/`met` became `criteria add`/`met`/`edit`. Nothing else in
   R16 moved, as the proposal's "Target" requires.
6. **§5's commentary was corrected, not deleted, and the correction is
   longer than the sentence it replaces** (`docs/v0-spec.md:829-836`). The
   proposal says one sentence is falsified. Applied, the paragraph had to
   separate two claims that its original wording ran together — "the door is
   the only place it is refusable" and "a stored one is permanent" — because
   after this change the first is still true (of two doors now) and the
   second is true of the ROW and false of the TEXT. The applied text says
   both write doors refuse the shape, that the row cannot be removed, that
   the text can be rewritten, and that the rewrite is the repair for a shape
   another door seated. `internal/schema/ddl.sql` was **not** touched: its
   `epic_criteria` comment (`:53-57`) carries none of this material, which
   is what made the correction free.
7. **`docs/v0-entity-state-reference.md` rev 14 → 15, three places.** E-CRIT's
   Deletion field (`:1122`) is rewritten to separate the row from its text;
   §5.1.2's guard table gains one row, `criteria edit` (`:961`), placed
   after `criteria met` and before `criteria check` so the three criteria
   writes read in the order §6.2 now lists them minus `check`'s special
   case; `T-7` (`:3636`) is marked **answered** and `SS-12` (`:3551`) records
   the answer to its second half. No `SS-n`/`T-n` id is added, removed or
   renumbered.
8. **`T-7` is "Answered", not "Withdrawn — misfiled".** The two existing
   forms in that table are different verdicts: `T-2`, `T-5`, `T-10` and
   `T-11` say the tension never existed, while `T-12` says it existed and a
   revision answered it. `T-7` is the second kind — the tension was real and
   was measured live — so it takes `T-12`'s form. It also **departs from
   `T-12`'s closing clause**: `T-12` ends "nothing cites it as live", which
   would be false here, since `TC-CRIT-20` cites `T-7` in its provenance
   cell. The row says instead that it is where a reader arriving from those
   citations meets the resolution.
9. **`docs/v0-test-design.md` rev 27 → 28, twenty-four rows added
   (`TC-CRIT-60`–`TC-CRIT-83`, `:877`–`:900`) and one rewritten.**
   Twenty-four rather than eleven: the proposal's obligations 3, 4, 5, 6, 7
   and 9 each name two to four distinct shapes, and §1's rule is one row per
   case with no ranges, so each shape is its own row. `TC-CRIT-20`'s
   **class changes**, `char` → `contract` (`:811`): it characterized an
   unanswered question (`T-7`, `SS-12`), the question is answered, and what
   is left is a stated contract. That is the landing's only class change and
   the only rewritten row; every added row is `contract`, per §13's rule
   that the `regression` class is the audit tasks' and #65 is not one of
   them. §13's counts were recomputed by `scripts/check-test-design.py`,
   never by hand.
10. **The generated agent contract states the reset, not just the
    signature** (`internal/scaffold/templates/PROMPT.md:225-230`, with
    `PROMPT.md` and `internal/scaffold/testdata/golden/PROMPT.md`
    regenerated). The proposal asks for the catalog line; the applied line
    carries a parenthetical saying the edit clears `met`/`evidence` and that
    the row is undeletable, because the catalog is the only place an agent
    meets this verb and a signature alone would hide the destructive half —
    the same reason the success line names it. The terminal-refusal list
    gains `criteria edit` (`:268`).
11. **No `docs/migration-guide.md` change.** The guide documents the corpus
    formats and the adopter's import path; `criteria edit` is a live verb
    reachable only after import, and the guide's §4.1 refusal list is the
    md-table reader's. Checked and deliberately not edited.

## Application addendum, code side (2026-08-13)

Each item is an implementation judgment the proposal did not pin.

1. **The four text gates were EXTRACTED into `criterionText`**
   (`internal/verb/criteria.go:179`), which `criteria add` and `criteria
   edit` both call. The proposal specifies that the correction door carries
   the same gates; sharing one function is what makes that a mechanical
   guarantee rather than a duplicated spelling that drifts. `criteria add`'s
   messages are byte-identical to what they were, the door name having been
   the only thing hard-coded in them.
2. **`criterionFlag` gained a `door` parameter**
   (`internal/verb/criteria.go:139`). Its both-flags refusal spelled
   "criteria add:" literally; reused unchanged at the new door it would have
   named the wrong verb. The parameter is the minimal fix and leaves
   `criteria add`'s message unchanged.
3. **`lookupCriterion` now returns a `storedCriterion` value**
   (`internal/verb/criteria.go:249`, `:268`) rather than the text alone.
   `criteria edit` needs `met` and `evidence` to name what it destroyed, and
   a second reader would have duplicated the `sql.ErrNoRows`-versus-driver-
   failure classification task #120 landed — the exact defect that split
   costs. `criteria met`'s one call site travels with it; its behaviour is
   unchanged.
4. **The three event shapes are one helper, `clearedNote`**
   (`internal/verb/criteria.go:283`), stated as an exhaustive switch whose
   comment records why the three arms are exhaustive: the §5.4 CHECK makes
   `met = 1` imply non-empty evidence, so the met arm subsumes the evidence
   one and there is no fourth state.
5. **The refusal ORDER is: seq parse, then the text gates, then — inside the
   transaction — the terminal guard, the row lookup, `no-change`, and only
   then the UPDATE** (`internal/verb/criteria.go:311`). The proposal fixes
   no order; this one puts every refusal before the write, which is what the
   test obligations' "the stored state after the call" demands, and it puts
   the argv-shaped refusals (a non-integer `seq`, a malformed text) outside
   the transaction, where they cost no database work.
6. **The `no-change` message names the epic as well as the seq** —
   `criterion N on epic "SLUG" already reads that`. The slug is bounded, as
   every argv identifier a refusal echoes is.
7. **The sub is registered LAST among the four**
   (`internal/verb/criteria.go:109`), matching the catalog order item 3 of
   the spec-side addendum explains, and its name is a new constant `subEdit`
   rather than the existing `evEdit`: `evEdit` names the events family `edit
   --goal` writes on an `epic:` entity, and this write stays in the
   `criteria` family, so reusing the constant would have made the code say
   the opposite of choice 1 in "Choices this ruling does not pin".
8. **A `metName` constant was added** (`internal/verb/criteria.go:28`) for
   the word `met`, which after this change occurs three times in the file —
   the subverb's name and the key in two success documents — and tripped the
   `goconst` gate. The constant is documented as the column's one spelling.
9. **The tests are split across three files by what each vehicle can see.**
   `internal/cli/testdata/criteria-edit.txtar` carries the scenarios the CLI
   states end to end: the red-then-green close, the three event shapes read
   out of the dump, the kind flip in both directions, the `--json`
   document's exact bytes, and the refusal set.
   `internal/cli/testdata/terminal-epic.txtar` gains the guard's three
   provenances beside the guard's other writes, where the verb-closed,
   import-closed and DISSOLVED epics already exist — a fourth fixture would
   have rebuilt them. `internal/verb/criteria_edit_test.go` carries what a
   fixture cannot see: the stored columns after the reset and after the
   `no-change` refusal, the bound checked against an independent oracle, and
   the invalid-UTF-8 and control-character cases, whose values are built
   from escaped Go literals so no tracked file in this repository holds
   them.
10. **Two sweeps outside the amendment's scope needed a row each, and both
    are gates rather than fixtures**: `test/jsonsweep`'s
    `TestEveryRegisteredSubEmitsJSONOnSuccess` requires a success document
    from every registered sub and went red on the fourth `criteria` sub the
    moment it registered — its scenario now edits the criterion and
    re-attests it before the close, because the reset would otherwise block
    close condition (3); and `test/surface`'s whitespace-only free-text
    sweep gains the two spellings of this door's flag. Neither is a test
    obligation of this proposal; both are the existing gates noticing the
    new door, which is what they exist for.
11. **`internal/schema/ddl.sql` is untouched, no dump migrates, no schema
    version moves**, as the proposal excludes: the changed code is
    `internal/verb/criteria.go` and the test files above, plus the two sweep
    scenarios. `make gates` exits 0.
