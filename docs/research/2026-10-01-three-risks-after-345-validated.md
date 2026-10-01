# Three risks named after task #345: validation

**Question.** The session that landed `0c8b7d0` (task #345, the
schema-fence gate) named three architectural risks outside its scope. On
the owner's word of 2026-10-01, three fresh-context researchers validated
them, one per risk, each free to answer "deliberate" or "drop". The key
quotes and figures below were re-checked in the main session against the
cited source. A risk is fixed only if it is real and the fix is
proportionate. Line numbers read the tree at `0c8b7d0`.

## Risk 1: the DDL file's comments are frozen with its schema version

**Verdict: real; the corrections now have a place to wait — task #396.**

- **The premise holds.** The loader requires a dump's DDL block to
  byte-equal the compiled-in file, comments included
  (`internal/load/parse.go:119-123`), and a digest of the whole file is
  pinned (`internal/schema/golden_objects_test.go:62`). A comment is
  therefore corrected only when the version moves; the version-2 and
  version-3 bumps each did edit comment lines.
- **What is inaccurate today.** Five places in
  `internal/schema/ddl.sql`:
  - the trigger comment's first paragraph lists the link tables under "no
    DELETE" (`:257-260`) while its second says they carry no such trigger
    (`:265-269`) — a contradiction left by the commit that removed those
    triggers and rewrote only the neighbouring paragraph;
  - "The specification's shorthand is written out here" (`:265`), false
    since spec 3.162 wrote the triggers out;
  - the link-table list at `:267` lacks `story_artifacts`;
  - the correction-row comment (`:166-173`) names three of the four
    exclusions the specification lists;
  - the `role='home'` comment (`:216`) speaks of a task's or an epic's
    home, a story's being possible since version 3.
- **Nothing collected them.** §17, the pack's documents and the tracker
  held no list of corrections waiting for a bump; one sentence of the
  amendment `the-schema-section-is-gated` covered the second item alone.
- **Who is hurt.** A reader of a dump's DDL block; no rule, gate or verb
  reads the comments, and the specification is the authority.
- **Options weighed.** A fourth schema version that moves no object costs
  a migration step, a frozen copy, a corpus pair and their tests — far out
  of proportion to five comments. A line in §17 is a spec edit for a note
  about the code's comments.
- **Fix taken.** Task #396 (epic `schema-review`, parked until a bump is
  planned) lists the five and takes whatever else must wait.

## Risk 2: §5's opening paragraph was stale

**Verdict: real, and wider than named; fixed by amendment
`four-columns-store-null` (spec 3.163).**

- **The count.** §5 said "No column ever **stores** NULL except
  `tasks.dup_of`, `tasks.epic` and `worklog.corrects`"
  (`docs/v0-spec.md:2200-2201`). Schema version 3 added `tasks.story`,
  declared without `NOT NULL` (`internal/schema/ddl.sql:86-87`). It is the
  only omission: the DDL's other columns without `NOT NULL` are the three
  listed and the rowid aliases the paragraph sets aside.
- **The same count stood in four more places**: §8.1's serializer clause,
  "the three columns §5 permits to store it" (`docs/v0-spec.md:3469`) —
  a statement about the dump that this tracker's own dump contradicted on
  381 of its 394 task rows, each carrying NULL for its story; the comment on `writeLiteral`
  (`internal/dump/serialize.go:343`); `TC-WLOG-29`
  (`docs/v0-test-design.md:2290`); and two passages of the entity-state
  reference (`docs/v0-entity-state-reference.md:2177`, `:4115`).
- **Missed, not decided.** `tasks-carry-their-story`, its critic round and
  the verification of the bump do not mention the sentence.
- **Not load-bearing for code.** R17 reads the DDL, scans `tasks.story`
  and maps NULL to the empty string as it does for `tasks.epic`
  (`internal/rules/r17.go:339-345`).
- **"Schema v1."** opened the paragraph (`docs/v0-spec.md:2199`),
  unedited since the specification's first commit across two bumps.
- **Fix taken.** The amendment names the four columns in §5 and §8.1 and
  replaces the version number with where the version is stated; the code
  comment and the test-design row follow in the same commit; the two
  passages of the reference join task #394.

## Risk 3: a verb's signature is kept in three places by hand

**Verdict: real in one pair, deliberate in the other; the real half is
fixed and guarded — task #395.**

- **Measured.** All 57 registered subverbs, 59 usage lines, compared
  across the §6.2 table, the binary's help and `PROMPT.md`'s catalog.
- **Specification against binary: deliberate.** 42 lines agree exactly;
  15 differ only by the table's compressed spelling — `[--note]` for
  `[--note N]`, a subverb row that writes its positionals once — one by
  the `[--json]` the registry adds, one by an ellipsis. No flag or
  subverb is missing on either side, and the spec keeps the per-sub texts
  in the registry, "not copied here" (`docs/v0-spec.md:2743`). Left
  as it is: a strict comparison would re-spell fifteen cells to guard a
  difference that has not produced a wrong signature.
- **Catalog against binary: real.** `PROMPT.md`, which calls its list "The
  catalog, with signatures" (`PROMPT.md:217`), lacked `verify --install`
  — since the flag landed four weeks earlier — `stale --quiet`,
  `init --force`, and the subverbs `telemetry correlation` and
  `telemetry hook`; one shorthand, `link archive|unarchive <artifact-ref>
  [--force]`, offered `unarchive` a flag it does not take. The existing
  test compared verb names only (`cmd/strk/catalog_doc_test.go:17-22`),
  so a verb listed without one of its flags passed.
- **Fix taken.** The catalog lists the five and splits the shorthand, in
  the three copies of `PROMPT.md`. `TestGeneratedPromptListsEverySubAndFlag`
  now holds the generated file to the registry one level down: every
  subverb opens a code span, and every flag its FlagSet declares stands in
  a span that subverb opens. It compares the set, not the spelling, skips
  a flag declared only to be refused by the word its description opens
  with, and failed on the catalog before the fix, naming each of the five.
  A Go test beside the one it extends, it adds no §16 step.

## Verification

An independent fresh-context verifier checked the uncommitted fixes:
the amendment ACCEPTABLE, the catalog fix PASS, six minor findings and no
critical or major one. With a parser of its own it found the DDL's
NULL-storing columns to be exactly the four; the new catalog test failed
on the catalog before the fix with the five expected lines and failed
again on two planted omissions; its own measurement of the fixed catalog
against every usage line found no miss.

The findings, adjudicated: the proposal's status said "not yet applied"
and one of its citations began a line early — both corrected; this
document's count of contradicting dump rows was a wrong figure and one
citation was loose — corrected above; the registry's 57 subverbs, which
the verifier could not confirm from the help page, were recounted from
the registry itself. The catalog test's limits are recorded in its own
comment: it pools the flags of every span a command opens and checks
presence, not position. One question is the owner's and is put to them:
the amendment rests on the owner's word to consider the risks for fixing,
with no wording ruled.

## Outcome

Two risks fixed in the commits that carry this document — one through a
spec amendment — and one filed as task #396.
