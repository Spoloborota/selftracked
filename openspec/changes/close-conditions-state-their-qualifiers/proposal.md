# Change: `epic close`'s conditions state the qualifiers they are enforcing

Status: **accepted** · accepted by delegated ruling under the PO #139
autonomous regime 2026-08-10, overridable until push · raised 2026-07-27 by
the phase-2 second-pass divergence audit and filed as task #114 (epic
`hardening`) · applied the same day (spec rev 3.73 → 3.74; tests ride the
same landing, no code change) · review tier FULL (plan §5, D-EP7)

## Proposal

Target: `docs/v0-spec.md` §6.4's condition list, §5.7's correction-exclusion
list, and §6.2's `worklog` row where that list is restated. Two conditions
carry a conjunct in `internal/verb/close_conditions.go` that no document
states; the ruling **keeps both conjuncts and states them**, so the code is
unchanged and the specification gains two qualifiers.

## Delta 1 — condition (5)'s witness is an original row

`close_conditions.go` searches for the DONE-with-commits witness under
`w.corrects IS NULL`, while §6.4 (5) states no correction qualifier and
§5.7 names a **closed** three-member exclusion list — R6, R10's idle clock,
close rule (2). The conjunct is therefore either an undocumented deviation
or a fourth member; it is ruled a fourth member.

The reason is the same one that puts rule (2) on the list, read the other
way round: a correction mirrors the state of the row it corrects, so it
testifies to the record's shape and never to whether the work landed. A
DONE story's commits evidence is its own DONE episode. Admitting a
correction as the witness would let a row appended purely to fix a
transcription stand in for the episode that finished the story.

The exclusion is **latent-defensive today** and is recorded as such rather
than presented as live enforcement: every sanctioned door forces the
original DONE row's commits non-empty — `story done --commits` is required
and shape-gated, and neither `import` reader carries a `corrects` cell at
all (verified by reading both readers) — so no reachable state changes the
close outcome either way. What the conjunct binds is the raw-SQL and §8.5
`load` producers §1.1 leaves open. It is listed because a list of three
that the code implements as four is how the mismatch was read as a
deviation in the first place: the value of a closed list is that it is
closed.

§5.7's list gains the fourth member with that reasoning; §6.2's `worklog`
row, which restates the list in compressed form ("excluded from R6,
R10-idle and close-rule-2 accounting"), is updated in the same landing so
the two enumerations do not diverge; §6.4 (5) gains the word.

## Delta 2 — condition (2)'s domain is the story rows

`close_conditions.go` restricts condition (2)'s predicate to worklog rows
whose `story` matches `S[0-9]*`. §6.4 says "every story" and the
entity-state reference leaves the filter unstated.

The filter is not an optimisation. A `V-` row can reach a **non-CLOSED**
epic through `import`: the corpus is not gated on the epic's status, the
importer materializes no story for a `V-` id, and R4 — which requires V-rows
to sit on CLOSED epics — reports that combination detectively rather than
refusing it at the door. Without the filter such an epic's trailing V-row,
in any non-terminal state, blocks condition (2) permanently: the repair
would be a terminal V-row, and `worklog add --story V-N` requires the epic to
be CLOSED already. The epic could never close, and no verb could clear the
blocker.

Reproduced at application time on a scratch tracker: an md-table corpus
declaring one DONE and one DISSOLVED story plus a `V-1` worklog row in
`IN-PROGRESS` imports green into a BACKLOG epic, and `epic close` then exits
0 — the behaviour the specification now describes.

§6.4 (2) therefore states the domain: the condition reads worklog rows whose
`story` is a story id, and a `V-` row — post-close validation, not any
story's episode — falls outside it.

## Deliberately not in this change

- **The import gate.** That a `V-` worklog row is insertable against a
  non-CLOSED epic at all is a door question, not a close-condition question.
  It stays with task #114's third route and is not settled here.
- **`internal/schema/ddl.sql`'s mirrored comment.** The schema comment
  carries the same three-member exclusion list, and extending it there would
  be right if the file were prose. It is not: §8.5 has `load` compare a
  dump's DDL block against that text **byte for byte**, and every tracked
  dump embeds it, so a comment edit invalidates every existing dump and
  moves the schema version (`internal/schema/golden_objects_test.go`'s
  digest pin states this in as many words). The specification's §5 fence and
  `ddl.sql` have already diverged for the same reason on §5.7's commits-gate
  paragraph and §5.9's entity clause. The mirror is left to the next
  deliberate schema version.
