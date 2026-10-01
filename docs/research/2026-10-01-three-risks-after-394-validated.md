# Three risks named after task #394: validation

**Question.** The session that carried the entity-state reference to
revision 48 (task #394, commit `e5fe220`) named three architectural risks
outside its scope. On the owner's word of 2026-10-01, three fresh-context
researchers validated them, one per risk, each given the risk as a claim
to test and free to answer "deliberate", "already guarded" or "drop". The
key quotes and figures below were re-checked in the main session against
the cited source at `a5c4562`. Nothing is fixed by this document; each
risk was filed as a task on the owner's word of the same day.

## Risk 1: the entity-state reference has no card for the journal or the `telemetry` verb

**Verdict: real and small, and stated openly by the document itself.
Filed as task #402.**

- **The claim holds.** The revision-48 entry names six amendments
  (3.147, 3.148, 3.155, 3.156, 3.157, 3.158) as not carried by its
  pass: "they concern the invocation journal and the `telemetry` verb,
  for which this document holds no card and no row at any revision"
  (`docs/v0-entity-state-reference.md:855-857`).
- **Two modelled cards are behind.** The same entry says two of the six
  touch text a card does model — the generated `pre-commit` and the
  SessionStart guard at 3.147, the version gate at 3.155 — so those
  cards read as of revision 3.146.
- **No decision excludes the surface.** The preamble says the document
  "catalogues every entity the specification defines"
  (`docs/v0-entity-state-reference.md:6-7`); the researcher found no
  recorded exclusion of the journal in the document's out-of-scope
  section or in the amendments it sampled.
- **The test design follows.** `docs/v0-test-design.md` contains the
  word "telemetry" on one line, a scaffold case that names two
  sub-verbs; it has no case for the journal or the verb's behaviour. The
  package's own tests (40 test functions in
  `internal/telemetry/telemetry_test.go`) cite the specification
  directly.
- **Nothing reads the reference mechanically,** as the validation of
  the earlier risks already found
  (`docs/research/2026-10-01-three-risks-after-395-validated.md`, Risk 1).
- **Cost of each cure.** A card and a revision-49 pass, about the size
  of #394, plus a test-design pass if cases are wanted; a sentence of
  exclusion would contradict the preamble and leave the two stale cards;
  doing nothing leaves the revision-48 caveat as the reader's only
  notice.

## Risk 2: version enumerations that stop at 2

**Verdict: real and small, wider than named: the specification is silent
at version 3 rather than wrong, and a finding message repeats the list.
Filed as task #400.**

- **Two normative sentences.** R9's row requires the archive boundary to
  be "= 0 in schema v1 and v2" (`docs/v0-spec.md:3376`), and the closed
  `meta` key set is given as "schema v1's five […] and schema v2's
  eleven" (`docs/v0-spec.md:3728-3730`). The other mentions of schema v2
  the researcher found are history or open-ended ("from schema v2 on").
- **The code is right at version 3.** R9 compares the value with `"0"`
  under no version condition (`internal/rules/rules.go:412`), and the
  key set is chosen by `version >= metaKeySetV2From`
  (`internal/load/meta.go:79`); the schema is at version 3
  (`internal/schema/schema.go:28`).
- **The list is also printed.** R9's finding says the value "must be
  exactly "0" in schema v1 and v2" (`internal/rules/rules.go:416`), on a
  tracker that is at version 3.
- **The reference repeats it** at `docs/v0-entity-state-reference.md:3099`
  and `:3360`.
- **Missed, not deferred.** By the researcher's reading the version-3
  pack's proposals mention neither R9 nor the key set, while the
  version-2 amendment edited these sites by explicit delta. No gate
  reads this prose.
- **Cost of each cure.** Appending "and v3" is a wording change in the
  specification and the reference but a code change in the message, so
  the proposal is of the full class either way, and it recurs at every
  bump; wording that names no version list is the same one proposal and
  ends the recurrence.

## Risk 3: test-design targets cite the reference by label, unchecked

**Verdict: real, and not as the session stated it: the example given
resolves, and the hard cases are eight rows citing a section that does
not exist. Filed as task #401.**

- **What a target is.** The test design defines the column as "The cell,
  rule or claim under test, in the reference's own address scheme"
  (`docs/v0-test-design.md:1516`).
- **What is checked.** `make check-test-design` asserts that a case
  row's `target` cell is non-empty and its `cites` cell matches a
  provenance pattern (`scripts/check-test-design.py`, docstring item 3);
  it never opens the reference.
- **The measure.** 695 lines of the test design contain "this reference
  §". Eight of them cite "this reference §16"
  (`docs/v0-test-design.md:4287-4290`, the settings-fence step, and
  `:4292-4295`, the schema-fence step), and the reference's last section
  is §14 (`docs/v0-entity-state-reference.md:4656`). The schema-fence
  row stands in the reference's §9
  (`docs/v0-entity-state-reference.md:4397`); the reference holds no row
  for the settings-fence step.
- **The session's own example was wrong.** The row at
  `docs/v0-test-design.md:4152` cites §9's `epic show` row, which
  exists; the count of four stated to the owner is withdrawn.
- **Softer drift.** The researcher listed four more targets whose label
  names something the cited section does not hold (`:4291`, `:4234`,
  `:2218`, `:2227`); its matching method was loose and these were not
  re-checked here.
- **Harm.** Each row's `cites` column still names the specification
  section, so the oracle is recoverable; no gate and no lens navigates
  by the label.
- **Cost of each cure.** A step that every cited section number exists
  is exact and catches the eight; checking the label text would need a
  stricter label grammar. Correcting the eight needs one new row in the
  reference.

## Outcome

Nothing fixed. Filed on the owner's word of 2026-10-01: #402 (risk 1),
#400 (risk 2), #401 (risk 3).
