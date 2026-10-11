# #502: verifier review outcome

Date: 2026-10-11. Task #502: say in the `story unblock` help and the agent
contract that a story's status is its current state and its worklog is
history, since `story unblock` adds no worklog row and a READY story can
end on a `BLOCKED-ON-OWNER` row (option A of
`docs/research/2026-10-11-480-f5-validation.md`, section 4).

## Change

- `internal/verb/help_stories.go`: a Notes field on `story unblock`.
- `plugin/skills/selftracked/references/PROMPT.md`: one sentence after the
  story status vocabulary.

## Ruling

Ruled by the session on the owner's delegation (2026-10-11), forced: no
spec amendment. Neither text is quoted in `docs/v0-spec.md`, and the
sentence states behaviour the spec already gives: the verbs that append
worklog rows are listed without `story unblock` (the `worklog` table's
DDL comment in section 5 of `docs/v0-spec.md`, "Episode history, not a
status home") and `story unblock` is "the three-line
shape" of section 8.2, with no worklog line. Revert: drop the two
additions.

## Verification

One sonnet verifier, given the task, the research and the diff:
ACCEPTABLE, 0 BLOCKER, 0 MAJOR, 1 MINOR. The MINOR: the spec implies
rather than states in one sentence that unblock writes no worklog row;
the ruling above cites the implying passages. It ran
`sh scripts/check-plugin.sh` (exit 0), `python3 scripts/check-citations.py`
(exit 0), a build outside `bin/` showing the note, and
`go test ./internal/verb/ ./internal/cli/` (ok).

Gate: `make gates` exit 0 on this tree.
