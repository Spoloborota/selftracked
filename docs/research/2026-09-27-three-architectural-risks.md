# Architectural risks named on 2026-09-27: validation

**Question.** A validation pass over the ready queue on 2026-09-27 named
three architectural risks outside its scope, and each later pass that day
named three more. Is each real, how serious and how frequent is it, and
is it a simple fix or a task? Risks 1-3 were researched by separate
read-only researchers, risks 4-9 in the main session. Every finding below
was re-checked in the main session against the cited file.

## Risk 1 — `ready` overstates the startable frontier

**Verdict: partly true.** The claim has two halves, and they behave
differently.

- **Epic status is ignored by design.** `v_ready` selects OPEN, unparked
  tasks whose `depends` targets are terminal and nothing else
  (`internal/schema/ddl.sql:319-325`). The spec defines `ready` the same
  way: "OPEN, unparked, deps terminal, id order" (`docs/v0-spec.md:3073`).
  Homing a task to a BACKLOG epic is legal and tested
  (`docs/v0-test-design.md:1727`, TC-EPIC-93). So a task of a BACKLOG
  epic (on 2026-09-27: #294-#299 of `prior-alignment`) is ready by
  definition. Changing that is a policy choice and a spec change, not a
  defect fix.
- **Blockers written only in a note are invisible.** This is the real
  cost. The working loop sends every session through `prime`'s ready queue
  (`PROMPT.md:52-56`), and several ready tasks' notes said "waits for the
  owner" or "closes after round X". Task #312 already owns the general
  defect ("dependencies between tasks that verbs read (ready frontier,
  R-rules), not only display").

**Severity:** medium for the note-borne half, low for the epic-status
half. **Disposition:** the epic-status half is filed as a triage question
for the owner; the note-borne half stays with #312.

## Risk 2 — closing conditions live only in note text

**Verdict: true for the instance, and not widespread.** #318, #321, #322
and #347 each said they "close after the combined FULL critic round of
#337 step 7". No relation tied them to that round, #337 was already DONE,
and no task represented the round. Only story S6's worklog (entry 9,
`strk epic show telemetry`) recorded the wait. No other OPEN task in the
sample carried a comparable unlinked close condition.

`depends` gates only the ready frontier (`v_ready` above;
`internal/verb/help_relations.go:20`: "15 depends 14 keeps #15 off ready
until #14 is finished"). It does not stop an early `set-status DONE`.

**Severity:** medium. The tasks could be forgotten, not closed silently.
**Disposition:** fixed with existing verbs on 2026-09-27. Task #352 now
stands for the round, and the four tasks depend on it. The general
defect stays with #312.

## Risk 3 — accepted, unapplied proposals drift from their targets

**Verdict: confirmed, measured.** There were two accepted, unapplied
proposals at HEAD:

| proposal | before-blocks | verbatim | missing |
|---|---:|---:|---:|
| `citations-and-proposal-sizes-are-gated` | 4 | 4 | 0 |
| `the-hook-prints-the-contract-sections` (#279) | 6 | 3 | 3 |

Two of #279's three misses are revision numbers (Edit 9 quotes "revision
3.134"). `openspec/README.md` already has the applier assign the number
at apply time (section "Revision number"), so these are expected. The
third is real content drift. Edit 6 quotes the "Maintenance & state"
bullet of `internal/scaffold/templates/PROMPT.md` at lines 250-255. A later
proposal inserted the `telemetry` verbs into that bullet, which now starts
at line 260 with a different body. Edit 6 also cites
`cmd/selftracked/catalog_doc_test.go`, which the rename moved to
`cmd/strk/catalog_doc_test.go`. The proposal is also 16415 bytes, over the
16384 ceiling (already recorded in #279).

**Nothing checks before-text.** `openspec/README.md` asks the applier for
a byte count and a revision number, not a re-match. The #309 gate checks
path:line citations and sizes only. #311 (parked, accepted as residual
risk on 2026-09-09, `docs/research/2026-09-09-r1-queue-rulings.md:165-172`)
covers the neighbouring gap: whether an applying commit matches its
ratified delta. This risk is the gap before that one, in which the
ratified delta no longer fits its target.

**Severity:** medium. An exact-match edit fails loudly at apply time, so
the drift is caught late rather than never. A hand apply could drop the
later insertion. **Disposition:** #279's note records the rebase its
proposal needs before its round, and the general check is filed as a
triage question beside #311.

## Follow-up: three more risks named the same day

Counts are as of dump `1d6baafee7d0`.

### Risk 4 — R13 warns on almost every OPEN task

**Verdict: true now, and already scheduled to shrink.** `strk verify`
reports R13 ("OPEN task has no home link") for 39 of the 39 OPEN tasks, so
the advisory carries no signal. The accepted proposal
`r13-watches-the-standalone-task` narrows R13 to tasks with no epic and
adds `create --home`. Its spec text is applied, and its code is step B5
of #344. After that step the rule would name 9 tasks: the OPEN tasks with
no epic. **Disposition:** no new work. #344 already owns it.

### Risk 5 — a task that waits for a story's commit shows as ready

**Verdict: true.** #352, the combined critic round, cannot start before
story S8's implementation is committed. `depends` joins two tasks only,
and no task stands for S8's implementation. The project already has an
established form for "waits for X" when X is not a task: `park --why`
(for example #345, "Waits for #344"). `park` leaves the ready frontier
and keeps the status. It does not touch the note (`strk park --help`).
While checking this, #328 turned out to be implemented in the same S7
commit (`475c3c0`, whose message names #328) and to wait for the same
round, with no link to #352. **Disposition:** fixed with verbs. #352 is
parked until S8's implementation lands, and #328 depends on #352.

### Risk 6 — a status change silently replaces the note

**Verdict: true, spec-sanctioned, and the contract over-promises.**
`set-status` writes `status_note` from `--note` unconditionally
(`internal/verb/tasks_status.go:96`). The spec sanctions blanking it:
"`set-status` without `--note` blanks the note" (`docs/v0-spec.md:2810`).
`PROMPT.md:221-223` warns about this, but it adds that "superseded notes
survive in the events trail". That holds only for notes written by
`create` or `set-status`, whose event detail is the full text
(`internal/verb/tasks_status.go:100`). A note written by `edit --note` or
`--append-note` is kept in its event only as two 40-rune clips (`bounded`,
`internal/verb/tasks_edit.go:38`; `strk log 312`). `strk set-status
--help` does not mention the rewrite at all. #335 already owns the loss.
The two contract points are added to it. **Disposition:** no new task.
The fix changes spec-sanctioned behaviour, so it goes through #335's
amendment.

## Second follow-up: frequency first

Each risk below was measured against the event trail before it was
judged: is it real, and does it recur? Counts are as of dump
`a3e2d7c93578`.

### Risk 7 — a status change clears `parked`

**Verdict: real, documented, harmless in practice.** The contract states
it: "any transition clears `parked`" (`PROMPT.md:281-282`). The schema
also requires it for every non-open status: `CHECK (parked = '' OR status
IN ('OPEN','NEEDS-TRIAGE'))` (`internal/schema/ddl.sql:89`). The clear is
recorded as its own event ("unpark auto-cleared by status transition"),
and the park reason stays in full in the park event. Across the trail, a
status change hit a parked task 12 times. Seven were closes, where the
clear is required. Three (#15, #169, #215) were re-parked 7 to 17 seconds
later. Two (#250, #251) were unparked on purpose, to be worked. None did
harm. **Disposition:** none.

### Risk 8 — a park reason goes stale

**Verdict: real but rare.** Of 14 parked tasks, one names a condition
that has been met: #215 is "Deferred behind #177's landing; ... the owner
may fold or drop", and #177 has been DONE since 2026-08-29. One reason
was inaccurate without effect: #328 already depended on #352. The other
twelve name open conditions, owner rulings or scope notes that still
hold. A mechanical check would need park reasons to reference tasks
structurally, which is #312's ground. A read of `strk list --parked`
takes one command. **Disposition:** no task. #328's reason was
refreshed. #215's fold-or-drop call goes to the owner, as its reason
already says.

### Risk 9 — this document's title

It named three risks while the document held six. **Disposition:** the
title was corrected in place. The file name keeps its original form,
because it is linked as evidence from four tasks.
