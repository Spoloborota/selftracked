# Three risks named after tasks #395 and #396: validation

**Question.** The session that landed `1f2a8e7` (task #395, the catalog
test, and the filing of #396) named three architectural risks outside its
scope. Three fresh-context researchers validated them on 2026-10-01, one
per risk, each free to answer "deliberate" or "drop"; the synthesis was
not written then and is written here. The key quotes and figures below
were re-checked in the main session against the cited source at
`e23d577`. Nothing is fixed by this document.

## Risk 1: the entity-state reference accumulates debt

**Verdict: real, and larger than the list task #394 carried; closed by
that task's pass.**

- **The lag.** `docs/v0-entity-state-reference.md` stood at revision 47,
  read against specification 3.146, with the specification at 3.163:
  seventeen revisions, eleven of them the schema-version-3 pack and six
  about the invocation journal and the `telemetry` verb.
- **The known list was incomplete.** A sample of three amendments outside
  #394's note found further stale statements: the reverse lookup of
  `show` listing tasks and epics only, `story_artifacts` recorded as a
  named deferral inside the link card, and the schema version stated as 2
  in the present tense.
- **Nothing reads the document mechanically.** No gate, script or test
  consumes it; `docs/v0-test-design.md` names it as its input and cites
  its table labels as addresses, while its recent revisions were written
  against the amendments themselves.
- **What was done.** Task #394's pass carried the document to revision
  48 for the eleven pack amendments, the three statements above among
  them. The six journal and `telemetry` amendments are not carried: the
  document holds no card and no row for that surface at any revision, a
  lag older than the pack, which its revision 48 paragraph states.

## Risk 2: a count stated in prose goes stale when its object grows

**Verdict: real, and small where it was measured: one stale sentence in
twenty-six verified. Not fixed; left for the owner's word.**

- **The stale sentence.** Section 7 says "Four red-capable rules sit
  outside the fast set — R1, R2, R3, R5" (`docs/v0-spec.md:3309-3310`).
  R18's own row says it is "Red in full `verify` and in `--install`; not
  in `--fast`" (`docs/v0-spec.md:3384`), which makes five. The entity-state
  reference repeats the four, following the specification.
- **The measure.** The researcher verified twenty-six count sentences of
  the specification's body against the schema, the seed rows, the rule
  code and the scripts: twenty-five correct, this one stale. Twenty-two
  further count sentences were listed and not verified, and the revision
  history was treated as history.
- **No gate reads count prose.** The fenced SQL, the hook and settings
  blocks and the links are gated; a number in a sentence is not. Five
  earlier corrections by name had a count as their cause, the amendment
  `four-columns-store-null` being the latest.
- **Cost of each cure.** Correcting the sentence is a wording amendment
  to section 7, where task #392 already waits for the next amendment
  that touches the section. A mechanical gate would need a matcher per
  kind of counted object, at least eight kinds with different sources of
  truth. Rewording so that no number stands beside an enumerated list
  fits about eighteen of the twenty-six and loses meaning where the
  number is the claim.

## Risk 3: a retired flag is recognised by the word "retired"

**Verdict: real and close to immaterial. Dropped.**

- **The mechanism.** `TestGeneratedPromptListsEverySubAndFlag` skips a
  flag the catalog does not list when its description begins with
  "retired" (`cmd/strk/catalog_doc_test.go:113`), and says why: such a
  flag "is skipped by that word rather than by a list kept here"
  (`cmd/strk/catalog_doc_test.go:53`).
- **The exposure.** By the researcher's count two flags of seventy-two
  carry the word, `edit
  --consumes` and `edit --produces` (`internal/verb/tasks_edit.go:74`,
  `:76`), both intended. An ordinary flag described that way would be
  missing from the catalog and nothing else: the help pages list every
  flag without a skip (`TestCatalogPagesListEveryFlag`), and the refusal
  of a retired flag is keyed to its name, not to its description.
- **Cost of each cure.** An allow-list in the test is about five lines
  and is the second home for one fact the comment declines; a field on
  the sub-verb registration would have the test as its only reader. One
  retirement has happened in the tracker's life.

## Outcome

Risk 1 closed by task #394's pass; risk 2 left for the owner's word on
whether the sentence joins task #392's note; risk 3 dropped.
