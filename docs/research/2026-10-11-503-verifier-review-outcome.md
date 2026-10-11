# #503: verifier review outcome

Date: 2026-10-11. Task #503: `list --story SID` beside `--epic`, and a
`story` key in `list --json` rows, as the full amendment
`list-filters-by-story` (spec rev 3.220; test design revision 123, row
`TC-TASK-216`). Grounding: `docs/research/2026-10-11-480-f10-validation.md`
section 6.

## Verification

Two sonnet verifiers in place of a FULL round, by the owner's standing
word for verifiers instead of a FULL round, each given the task, the
spec text and the diff, never the author's reasoning:

- Spec text and amendment flow: ACCEPTABLE, 1 MINOR. The proposal's
  rationale cited the research's answer section for the workaround loop,
  which section 3 of the research describes; fixed by adding that
  citation. Ran `python3 scripts/check-citations.py` and
  `python3 scripts/check-test-design.py` (exit 0, 1965 cases), and matched
  every Before block at HEAD byte for byte.
- Code against the spec text: ACCEPTABLE, no finding. Ran `go build`,
  `go vet`, the list and ready tests, and the CLI cases on a scratch
  tracker under `TMPDIR`: the two `usage` refusals before the database
  opens, `not-found` after the epic's existence check, exit 1 with empty
  stdout, the `story` key only on attributed rows, `ready --json`
  unchanged.

## Gate

`make gates` exit 0 on this tree before the MINOR's one-line citation fix
in the proposal; `python3 scripts/check-citations.py` exit 0 after it.
Two earlier gate runs failed and were fixed before that: the agent
contract's verb catalog lacked `--story` (a test that pins the catalog to
the verbs), and lint flagged the list verb's complexity, cured by moving
the query builder into its own function.
