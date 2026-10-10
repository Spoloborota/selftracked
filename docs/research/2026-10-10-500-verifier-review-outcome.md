# Verifier review outcome: show prints the relations (#500)

Date: 2026-10-10. Object: the application of
`openspec/changes/show-prints-the-relations/proposal.md`.

- Revisions: spec 3.218, test design 121, entity-state reference 62.
- Behaviour: `show` on a task prints its `task_links` edges, in text and
  in `--json`.
- Code: `internal/verb/tasks_show.go`.
- Test: `TC-TASK-215`.

The change grew out of Q2 of
`docs/research/2026-10-10-schema-review-s4-questions-resolved.md`. The
format and the key names are the session's decision; a later amendment
may change them once the prior-alignment vocabulary audit names the keys.

In place of the round, under the owner's standing word for autonomous
runs, one independent verifier reviewed the change (ws-verifier, sonnet),
followed by a narrow re-check.

## Pass 1: NOT ACCEPTABLE (0 BLOCKER, 1 MAJOR, 2 MINOR)

- V-1 (MAJOR): a `relates` edge was marked "(inbound)" from its target's
  side. `relates` is symmetric (§5.6), and `rel tree` never marks it, so
  the same edge read differently from its two ends. Fixed: only directed
  types are marked inbound. Edit 1 states this, and the test pins it.
- V-2: the text claimed `rel tree`'s order. Fixed: the order is stated by
  type and then by numeric id.
- V-3: a DUPLICATE task prints its edge both as `dup-of:` and as a
  relation line. Kept and stated in Edit 1: the two are independent
  readers of one fact.

## Pass 2: ACCEPTABLE (1 MINOR)

The fixes were confirmed on the live tracker (`show 226`, `show 229`,
`show 324`, `rel tree 226`).

V-4: the JSON side of the unmarked `relates` edge was unpinned. Fixed
with a `show 1 --json` assertion.

Deterministic results:
- `make lint`: 0 issues;
- `go test -count=1 ./internal/verb/ ./internal/cli/ ./test/e2e/`: ok;
- `check-citations.py` and `check-test-design.py`: exit 0.

Not checked: LABEL endpoints. The code filters no status, so a LABEL
endpoint prints `(LABEL)`.
