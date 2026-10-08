# #481: verifier review of the correlation hook's retirement

Date: 2026-10-08. Object: the applied amendment pack
`the-correlation-hook-retires`, `the-journal-record-drops-the-hook-keys`,
`the-fence-and-the-disclosures-drop-the-correlation-members` (spec
3.192-3.194) and its code, commit f2029c8. Their Status named a FULL
round (`.claude/critic-lenses.md` section 0: code and hooks). The owner
ruled on 2026-10-08, by meaning: instead of the full critic round, run
several independent verifier subagents over the change from different
angles, their findings adjudicated by the main loop.

## The review

Three fresh-context verifiers, read-only, each given the task statement
and the ratified pack, never the author's reasoning:

| Angle | Verdict | Findings |
|---|---|---|
| Normative consistency of the specification after the cut | ACCEPTABLE | 2 minor |
| Go code: dead code, behaviour beyond the decisions, lost test coverage | ACCEPTABLE | 1 minor |
| Plugin hook scripts, gates, security and agent-facing text | ACCEPTABLE | 2 minor |

Before them, the applied text and code were re-derived by a fourth
verifier ahead of the commit: the specification byte-identical to the
pack applied to its base, `make gates` and `make lint` exit 0 after one
lint defect and one garbled docstring were fixed.

## Adjudication

| Finding | Ruling | Action |
|---|---|---|
| §17 keeps the deferral of a record of a call refused before it ran, "until `PermissionDenied` is observed", although its amendment's hook retired | Refuted | The deferral waits on the harness event, not on the hook; the owner ratified keeping it (`the-fence-and-the-disclosures-drop-the-correlation-members`, Ratification) |
| §6.1's shape-3 sentence names the retired keys without defining them | Refuted | The revision history names the amendment that defined them; no rule depends on the definition |
| The dispatcher's population of `cmd.flags` lost its only end-to-end test with the hidden flag's tests | Accepted | `TestAnExplicitFlagReachesCmdFlags` in `internal/cli/journal_shape_test.go` |
| The adoption skill's stage 7 still says a rewritten, correlated command matches the wildcard allow rule | Accepted | Sentence removed from `plugin/skills/init-tracker/SKILL.md` |
| A reflowed comment line in the settings-fence fixture exceeds the file's width | Accepted | Re-wrapped |

Two observations were not findings: nothing asserts that `hooks.json`
carries no PermissionRequest member (a regression guard with no present
defect, so not added), and the plugin-fixture run had not finished
inside one verifier's budget (it exits 0 in the main loop's
`make gates`).

## The named risk

The version gate's `--version` call journals one record per Bash call
(4406 of 7782 records in #377's window). A separate researcher confirmed
the mechanism is deliberate (`caller=hook` was added by round #386,
commit 3b4b06b), that the busiest day used 18 % of the 8 MiB per-file
cap and that the cost is cosmetic: analyses filter it with one predicate.
Ruling: left as is (option A); it is reopened if a day file passes
4 MiB or `telemetry status` reports `capped` while gate records dominate.
