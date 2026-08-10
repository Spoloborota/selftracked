# Change: the import prose matches the door that landed — materialized story status, the `legacy:` narrowing, and the second-WIP refusal

Status: **accepted** · raised 2026-08-10 by tasks #109 and #117 (hardening
S5 group 1, landed in 1091648), whose amendment halves were carried into
this landing by task #153 · review tier FULL (plan §5) · accepted by
delegated ruling under the PO #139 autonomous regime 2026-08-10,
overridable until push · applied to the spec the same day

## Proposal

Five sentences the code already keeps and the documents do not state. Each
was checked against the source in this pass, not against the tasks' notes.

**(i) A materialized story takes the status its ledger implies.** Target:
`docs/v0-spec.md` §6.2's `import` row and §10's importer-obligations
bullet. Delta: a story row materialized for a worklog-referenced S-id is
written in the status its **last** episode implies — "last" in the order
the rows will be appended in, resolved date first with corpus order as the
tiebreak, the same key `insertWorklog` sorts by — DONE, DISSOLVED and
IN-PROGRESS settling the status while a trailing BLOCKED-ON-OWNER row does
**not** (`story unblock` appends nothing, so that row is equally the
signature of a BLOCKED story and of an unblocked one) and falls to the
**PLANNED floor**, which claims neither. The counts line's `N story(ies)`
counts the rows the import actually wrote — declared **and** materialized.
Before the landing the importer wrote every materialized story PLANNED and
counted none of them, so a corpus whose worklog carried a DONE episode
imported green and went R6-red immediately afterwards.

**(ii) The placeholder→`legacy:` conversion is DONE-only, and the drop is
loud.** Target: `docs/v0-spec.md` §6.2's `import` row, the sentence
stating that non-sha placeholder tokens "resolve nothing and fall through,
becoming `commits='legacy: …'`". Delta: that conversion applies to **DONE**
worklog rows only and needs `--legacy` (without it the row is refused
`legacy-required`); a placeholder cell on a row in any other state stores
no commits value and the cell text is **dropped with a bounded warning on
stderr naming the row, the cell and the state**. A bare `legacy:` prefix is
canonicalised from the row's own `legacy_reason`, else the documented
default, because R5 skips every `legacy:`-prefixed cell by name and an
unexplained prefix would otherwise ride through full `verify` as if it were
evidence.

**(iii) R12's materialization premise is reworded.** Target:
`docs/v0-spec.md` §7 R12's terminal-story clause, which reads
"worklog-referenced placeholder stories materialize as PLANNED". Delta: the
clause states the derivation instead — a materialized story takes the
status its ledger implies, so `import` is a producer of terminal stories
**that carry their own worklog rows**, and the rowless terminal story stays
the explicit `stories` section's alone. The premise as written is now
false, and R12's honest boundary was reasoned from it.

**(iv) A worklog-implied terminal story is outside the `--legacy`
relaxation.** Target: `docs/v0-spec.md` §10's `import --legacy` bullet.
Delta: `--legacy` relaxes what **unverifiable** history must supply; a
story materialized as terminal by its own episodes is not that case — its
evidence rides the episodes themselves, whose commits R5 checks against
real git history like any other row. The relaxation therefore does not
extend to it, and a DONE episode without a resolvable range is refused
`legacy-required` exactly as a live one would be.

**(v) A second mid-flight story in a corpus refuses `wip` by name.**
Target: `docs/v0-spec.md` §6.2's `import` row. Delta: deriving a
materialized story's status made IN-PROGRESS reachable from the worklog,
and `wip_one_per_epic` (§5.7) admits one such story per epic — so a corpus
whose worklog leaves two of an epic's stories mid-flight describes an
instance the schema cannot hold, and the door refuses it the way
`story start` does: the same `wip` code, both story ids named, bounded,
rather than letting the partial index speak the message. The check runs
inside the import transaction, so it sees the instance's existing stories
and the rows this batch has already written. §6.2 states the `wip` refusal
for the story verbs and no sentence gives `import` its own; this is the
smaller wording fix of naming the door, not a new rule.

## Evidence anchor

Read this pass: `internal/verb/import_insert.go:500-526`
(`worklogStoryStatus` — the three-entry map, and the comment stating why
BLOCKED-ON-OWNER is absent), `:651-683` (`lastEpisodeStatus` — resolved
date first, `ep.order` as the tiebreak, PLANNED as the floor and as the
no-episode arm), `:620-649` (`refuseSecondWIP` — `refuse("wip", …)` naming
epic, incumbent and newcomer, all `bounded`), `:606-616` (materialization
writes the derived status);  `internal/verb/import.go:182-190`
(`storiesInserted` counts declared and materialized rows), `:249-250` (the
counts line binds it to `N story(ies)`);
`internal/verb/import_dates.go:368-387` (`legacyCell` — bare-prefix
fallback to `legacy_reason`, then `defaultLegacyReason`), `:389-417`
(`nonCitationCell` — the DONE-only conversion, the `legacy-required`
refusal without `--legacy`, and the bounded `warnf` on a dropped
placeholder cell in any other state). Tracker: #109 and #117, both DONE,
their notes naming commit 1091648 and routing the amendment halves to
#153.
