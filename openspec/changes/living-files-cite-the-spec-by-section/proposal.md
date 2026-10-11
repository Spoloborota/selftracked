# Change: living files cite the spec by section

Target: `docs/v0-spec.md` at revision 3.220 (§16's citation-and-size step
and the revision history). Size class **full** (a gate rule; the script and
its fixture). Task **#504**, epic `process-review`.

## Rationale

The citation step checks only that a cited line lies inside its file, so a
line citation of the specification keeps resolving while every revision
moves the text under it. All eight line citations living files held were
wrong when counted, and none had failed the gate; living files already
cite the specification by section 6,812 times
(`docs/research/2026-10-11-390-revision-history-validation.md:8`,
`docs/research/2026-10-11-390-revision-history-validation.md:25`). Those
eight were repaired by #390; this change keeps new ones out.

## Inline delta

### Edit 1 — §16, the citation-and-size step, property (1)

Before:

```
  starts. A basename alone is not a path. The size half compares the
```

After:

```
  starts. A basename alone is not a path. **A line citation of this
  document is refused in the living set** (amendment
  `living-files-cite-the-spec-by-section`): a citation whose path is
  `docs/v0-spec.md` fails even when it resolves, since every revision
  moves this document's lines under it; a living file cites a section
  (`§N`) or pins the commit it read (`docs/v0-spec.md@<sha>:N`, a form the
  token pattern does not match). An unapplied proposal is outside this
  rule, its Before text being re-found at HEAD before it is applied
  (`openspec/README.md`), and the snapshot classes keep theirs. The size
  half compares the
```

### Edit 2 — §16, the same step, property (3)

Before:

```
  citation, an unapplied proposal one byte over its ceiling and one
  declaring no class each exit non-zero naming the file; and the same
```

After:

```
  citation, a resolving line citation of the specification, an unapplied
  proposal one byte over its ceiling and one declaring no class each exit
  non-zero naming the file; a commit-pinned citation of the specification,
  and a line citation of it in an unapplied proposal, stay green; and the
  same
```

### Edit 3 — §1, revision history

Before:

```
(rev 3.220) → this revision.
```

After:

```
(rev 3.220) → living files cite the spec by section: the citation step
refuses a line citation of the specification in the living set, even one
that resolves (`living-files-cite-the-spec-by-section`, §16; task
**#504**)
(rev 3.221) → this revision.
```

The Status line moves from revision 3.220 to 3.221.

### Edit 4 — the script and its fixture

`scripts/check-citations.py`: a citation whose path is the specification
fails, naming the citing file and line and the two accepted forms; the
header says so. `scripts/check-citations-fixture.sh`: one red case (a
resolving `docs/v0-spec.md:N` in a living document) and two green cases
(the commit-pinned form in a living document, and the bare form in an
unapplied proposal).

Why unapplied proposals are outside the rule: at the time of writing the one unapplied proposal
holds 13 such citations, all written against one commit; pinning them to
it was tried and pushed that proposal 93 bytes over its full-class
ceiling, while `openspec/README.md` ("Before text") already makes the
applier re-find its target at HEAD before the applying commit.

## Status

Drafted and applied 2026-10-11; size class **full**. An independent
verifier reviews it in place of a FULL round, by the owner's standing word
(2026-10-10) for verifiers instead of a FULL round.

## Ratification

Ruled by the session on the owner's delegation (2026-10-11; the owner
keeps only principle questions), recorded in #390's note: "A gate against
new bare line citations is #504." A gate on this repository's own prose
changes no shipped behaviour of the tool, so it is of the session's scope.
The message wording is the session's, revertible by a later amendment.
