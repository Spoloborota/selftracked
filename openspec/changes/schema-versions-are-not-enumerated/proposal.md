# Change: schema versions are not enumerated

Target: `docs/v0-spec.md` at revision 3.207 — §7's R9 row, §8.5 step 4
(b) and the revision history. Revision bump: **3.208**. Size class
**full** (R9's finding text is code). Task **#400**, epic
`schema-review`, story S3.

## Rationale

`docs/research/2026-10-01-three-risks-after-394-validated.md`, Risk 2:
three texts enumerate schema versions and stop at 2 while the schema is
at 3 — R9's row ("= 0 in schema v1 and v2"), §8.5's closed `meta` key
set ("schema v1's five … and schema v2's eleven"), and R9's finding
text (`internal/rules/rules.go`, `boundaryViolation`), with the
entity-state reference repeating the first two. The behaviour at 3 is
right: R9 requires the boundary to be "0" with no version check, and the
key set is chosen by version 2 or later (`internal/load/meta.go`,
`metaKeysFor`). Wording that names a version range grows stale at every
bump; wording that names what holds does not.

## Inline delta

### Edit 1 — §7, R9

Before: `**= 0 in schema v1 and v2** (the archive boundary stays unopened through the v2 bump — amendment `verify-gains-an-install-partition-and-the-schema-moves-to-2`; D7 still owns opening it)`

After: `**= 0 in every schema version so far** (the archive boundary stays unopened until D7 opens it — amendments `verify-gains-an-install-partition-and-the-schema-moves-to-2` and `schema-versions-are-not-enumerated`)`

### Edit 2 — §8.5 step 4 (b)

Before:

```
   `prime_cap`) and schema v2's eleven — those five plus
```

After:

```
   `prime_cap`) and, in every version from v2 so far, eleven — those five plus
```

### Edit 3 — §1, revision history

Before:

```
(rev 3.207) → this revision.
```

After:

```
(rev 3.207) → schema versions
are not enumerated: R9's row and finding say "every schema version so
far", §8.5's key set "every version from v2 so far"
(`schema-versions-are-not-enumerated`, §7, §8.5; epic `schema-review`,
story S3, task **#400**)
(rev 3.208) → this revision.
```

Code and reference in the same pass: R9's finding text and its comment
say "in every schema version so far"; the entity-state reference's three
enumerating passages follow, in its next revision.

## Status

Accepted; applied. Drafted 2026-10-09; size class **full**; review tier
by `.claude/critic-lenses.md` section 0 (code), replaced on the owner's
word of 2026-10-09 by an independent verifier under the main loop's
adjudication; outcome in the dated document the applying commit names.

## Ratification

Filed on the owner's word of 2026-10-01 (#400, by meaning: one full
amendment with wording that does not grow per bump, the code message
and the reference in the same pass). Owner's word, 2026-10-09, by
meaning: work autonomously and replace full critic rounds with
independent verifiers.
