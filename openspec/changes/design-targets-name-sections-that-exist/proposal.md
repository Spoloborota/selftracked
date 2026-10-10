# Change: a test-design target names a section that exists

Target: `docs/v0-spec.md` at revision 3.211 — §16's design-counts step
and the revision history. Revision bump: the next free revision. Size
class **full** (the applying commit changes `scripts/check-test-design.py`
and its fixture). Task **#401**, epic `process-review`.

## Rationale

Eight test-design rows cited "this reference §16" for the settings-fence
and schema-fence steps; the entity-state reference ends at §14, holds the
schema-fence row in its §9 and held no settings-fence row
(`docs/research/2026-10-01-three-risks-after-394-validated.md`, Risk 3).
Nothing reads a target, so the drift was silent. The owner filed #401 on
2026-10-01 — correct the rows and have the design gate refuse a cited
section that does not exist, the label after the number staying
unchecked — and widened it on 2026-10-04
(`docs/research/2026-10-04-round-445-owner-rulings.md`, "The two risks"):
rows that name what the reference's E-SCAFFOLD card no longer models are
re-pointed to specification coordinates. Those row edits and the
reference's new row are the derived documents' own revisions; this text
states the gate's new property.

## Inline delta

### Edit 1 — §16, the design-counts step's property count

Before:

```
  to run is not a gate. Three properties are normative. (1) The
  **computed side and the stated side are compared, not merely both
```

After:

```
  to run is not a gate. Four properties are normative. (1) The
  **computed side and the stated side are compared, not merely both
```

### Edit 2 — §16, the fourth property

Before:

```
  every defect in the copy, so no run can strand a mutilated document
  in the work tree.
- **Spec-fence step** (amendment `the-hook-copies-are-gated`):
```

After:

```
  every defect in the copy, so no run can strand a mutilated document
  in the work tree. (4) A **target names a section that exists**
  (amendment `design-targets-name-sections-that-exist`, task **#401**):
  a case row's target citing `this reference §N` must name a numbered
  heading of the entity-state reference read beside the document, and a
  missing reference is a named failure; the label after the number is
  informal and not checked, and the fixture plants one such citation and
  runs once with no reference beside the copy.
- **Spec-fence step** (amendment `the-hook-copies-are-gated`):
```

### Edit 3 — §1, revision history

Before:

```
(rev 3.211) → this revision.
```

After:

```
(rev 3.211) → a test-design target names a section that exists: the
design-counts step also refuses a target citing `this reference §N` for a
section the entity-state reference does not carry
(`design-targets-name-sections-that-exist`, §16; task **#401**, epic
`process-review`)
(rev 3.212) → this revision.
```

## Status

Drafted and applied 2026-10-10; size class **full**. Review: an
independent verifier in place of the FULL round, as the owner allowed for
the autonomous run of 2026-10-09.

## Ratification

Owner rulings, by meaning: 2026-10-01 — #401 filed with this work, the
cited section checked and its label not; 2026-10-04 — the scope widens to
targets naming what the E-SCAFFOLD card lacks, re-pointed to
specification coordinates; 2026-10-09 — work autonomously on what is not
blocked.
