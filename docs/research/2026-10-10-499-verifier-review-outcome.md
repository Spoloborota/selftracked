# Verifier review outcome: create records its relations (#499)

Date: 2026-10-10. Object: the application of
`openspec/changes/create-records-its-relations/proposal.md`.

- Spec revision 3.217, test design revision 120, entity-state reference
  revision 61.
- `create` gains `--depends <id>` and `--relates <id>`. Each is
  repeatable and runs as `rel add` inside create's own write.
- Code: `internal/verb/tasks_create.go`, and the journal's structured
  flag set in `internal/telemetry/record.go`.
- Tests: `TC-TASK-213` and `TC-TASK-214`, plus the re-pinned e2e line of
  `TC-TASK-210`.

The owner ruled on Q4 on 2026-10-10: do it now. In place of the round,
by the owner's standing word for autonomous runs: one independent
verifier (ws-verifier, opus) checked spec-against-ruling and the code,
then a narrow sonnet re-check followed.

## Pass 1: NOT ACCEPTABLE (1 BLOCKER, 0 MAJOR, 5 MINOR)

- V-1 (BLOCKER): the e2e pin of `create`'s usage line no longer matched.
  Fixed by re-pinning it.
- V-2: help named neither the new writes nor the value type. Fixed:
  `writes:` names the rows, and the flags read `string` as `--dup-of`
  does.
- V-3: "no cycle can form" was false for the new task's own id. Fixed:
  that id takes `rel add`'s refusal, and no cycle through another task
  can form.
- V-4: a malformed id exited 2 at flag parse, while `rel add` exits 1.
  Fixed: tokens are parsed in the verb body, giving the same `usage`
  refusal at exit 1.
- V-5: an empty occurrence was refused. Fixed: it is §6.1's absent flag.
- V-6: the journal recorded normalised values. Fixed: values are kept as
  typed, joined by commas. §6.1 states that form for a repeatable flag
  (Edit 6).
- Also: the entity-state reference's creation signature lagged. Fixed in
  revision 61.

## Pass 2: ACCEPTABLE (0 findings)

Every fix was confirmed by scratch-tracker probes and the exact-block
check.

Commands run:
- `go test -count=1 ./internal/verb/ ./internal/telemetry/ ./internal/cli/ ./test/e2e/`: ok;
- `check-citations.py` and `check-test-design.py`: exit 0;
- `gofmt -l internal`: no output.

Not checked: whether the prior-alignment vocabulary audit will rename
the flags. The owner left that to the audit.

## After pass 2: a lint-driven refactor

The first gates run failed `make lint` on three findings:
- `createVerb`'s complexity and length;
- one long test line;
- `tokenList`'s mixed receivers.

Fixes:
- The epic and story placement moved into `createPlacement`.
- Parsing the link flags moved into `createLinkArgs`, which returns a
  `linkArgs` value.
- Seating moved into `seatLinks`.
- The receivers were made uniform.

No behaviour changed. `TC-TASK-211` to `TC-TASK-214` and the package
tests cover the moved code, and `make lint` reports 0 issues.
