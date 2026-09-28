# Architectural risks named after the S3 planning session: validation

Date (UTC): 2026-09-28. **Question.** Closing the session that planned
story S3 of `plugin-implementation`
(`docs/research/2026-09-28-s3-application-plan.md`), three risks outside
its scope were named. Is each real, and does it need an edit?

## Risk 1: SessionStart records carry another session's trace context

**Claim.** Two `prime` records written by the SessionStart hook carry a
`sess.key` that differs from their span's `session.id`, so the
trace-context join rejects them and the second journal analysis (#355)
would lose them.

**Finding: real behaviour, wrong conclusion.** Of the 15 `caller=hook`
`prime` records in the day file after S9 landed, the two mismatches both
follow a `/clear`. Their span is the *previous* session's
`claude_code.interaction` span whose `user_prompt` is `/clear `. Their
`sess.key` is the new session's, and the new session's own spans start
20 to 27 seconds later. Two other hook `prime` records, written at a fresh
start-up, carry no trace context at all, which matches experiments case 9
(`docs/research/2026-09-28-s9-traceparent-experiments.md:37`). The
experiments covered `/compact` (case 10, same session, joined) but not
`/clear`.

The records are not lost. `sess.key` comes from the environment and names
the right session, and `caller=hook` marks the traffic. Only the trace
attribution is withheld, which is correct: the Q13 join rule accepts a
span only when its session digests to the record's `sess.key`, and it
already counts "a value ... inherited from another session" as not
attributed and reports it under the reason "span of another session"
(`docs/research/2026-09-28-s9-record-shape-options.md:186-190`,
`:202-203`).

**Edit.** No code or spec change. The `/clear` case is recorded on #355,
so the analysis reads these records as the documented `/clear`
inheritance rather than as forged values.

## Risk 2: a tracker note misstates a proposal's content

**Claim.** #338's note says the plugin proposal's Edit 8 "now carries the
caller marker and the marker-based detector"; the text carries only the
marker.

**Finding: confirmed.** Commit 79352ca added exactly one line to Edit 8,
`STRK_CALLER=hook; export STRK_CALLER`
(`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:383`). The
same commit applied the detector to §11.1 and to the scaffold template,
not to Edit 8. Applied as written, Edit 8 would drop the hooks-active
guard of rev 3.130 from the plugin's hook. The S3 plan now names the
guard as a carried-forward obligation, and task #382's title includes it.

**Edit.** A correction is appended to #338's note. No new rule: the
failure is one paraphrase, and the S3 plan's per-edit table, which quotes
the current text, is what caught it.

## Risk 3: tasks name their story only in the title

**Claim.** `create` and `edit` have no `--story`, although the spec
describes the task-to-story column, so tasks are attributed to stories by
a title prefix.

**Finding: real, already tracked.** The spec's `create` and `edit` rows
carry `--story SID` (amendment `tasks-carry-their-story`, rev 3.148). The
column arrives with schema version 3. That amendment is proposal 1 of the
schema-version-3 pack
(`docs/research/2026-09-07-schema-bump-amendment-pack.md:23`), whose code
is task #344's batch B1 (epic `schema-review`, story S2). The amendment
says existing rows migrate NULL and are attributed by hand; nine open
tasks carry a story only as an `S<n>` title prefix today.

**Edit.** A note on #344: after B1, attribute the open title-prefixed
tasks through `edit --story`.
