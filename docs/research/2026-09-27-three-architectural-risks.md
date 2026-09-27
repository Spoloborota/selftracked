# Three architectural risks named on 2026-09-27: validation

**Question.** A validation pass over the ready queue on 2026-09-27 named
three architectural risks outside its scope. Is each real, how serious is
it, and is it a simple fix or a task? Each risk was researched by a
separate read-only researcher; every finding below was re-checked in the
main session against the cited file.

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
