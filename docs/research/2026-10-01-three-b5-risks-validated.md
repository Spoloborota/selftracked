# Three risks named after batch B5: validation

**Question.** The session that landed `a7f9c1e` (batch B5 of task #344,
`r13-watches-the-standalone-task`) named three architectural risks outside
its scope. On the owner's word of 2026-10-01, three fresh-context
researchers validated them, one per risk, each free to answer "deliberate"
or "drop". The key quotes and figures below were re-checked in the main
session against the cited source. A risk is fixed only if it is real and
the fix is proportionate.

## Risk 1: the entity-state reference lags the schema-version-3 pack

**Verdict: real and deliberate; the pass the pack promised had no record.
Filed as task #394.**

- **The lag.** `docs/v0-entity-state-reference.md` is at revision 47 of
  2026-09-15 and names revision 3.146 as the specification it is read
  against (`:800-801`); the spec's status line reads 3.161. About twelve locations are
  stale for the pack alone, among them R13 stated without the no-epic
  qualifier (`:2395`, `:2691`, `:4116`), the story's `consumes` and
  `produces` (`:1795`, `:1799`) and story-level artifact links listed as
  deferred (`:4257`).
- **It is the pack's own choice.** `stories-link-their-artifacts` says the
  document "is not edited by this proposal or by any other member of the
  pack", being "corrected in one pass per batch of ratified amendments",
  and names five cells that go stale
  (`openspec/changes/stories-link-their-artifacts/proposal.md:205-217`).
  No instruction file obliges an amendment to edit the document; earlier
  passes of this kind were tracked tasks (#99, #137, #144).
- **The gap.** No tracker record carried the promised pass, and nothing
  reads the document mechanically: no gate, script or test consumes it.
  `docs/v0-test-design.md` names it as its input, so a test author
  deriving cells from it reads the state before the pack.
- **Fix taken.** Task #394 (epic `schema-review`, story S2) records the
  pass, to run after #344 and #345 land. Its scope — the pack's cells, or
  every spec revision since 3.146 — is settled when it is picked up: the
  "read against" line can move only as far as the pass covers.

## Risk 2: R13's SQL was restated by hand in the `verb` tests

**Verdict: real; fixed — the tests now run the rule itself.**

- **The mechanism.** `r13Query` in
  `internal/verb/import_links_artifacts_test.go` restated the rule's query
  as a count, and `a7f9c1e` had to add the epic qualifier to it by hand.
  Left at its old text, each of its four uses would still have passed:
  every fixture task was either standalone or homed, so no assertion told
  the two predicates apart. The rule itself is guarded where it lives
  (`TestR13AsksOnlyOfTheStandaloneTask`, the e2e fixture `TC-TASK-210`);
  only the copy could drift unseen.
- **The stated reason was false.** The comment said the query was restated
  "without importing the rule package"; `go list -deps ./internal/verify`
  lists no `internal/verb` package, so a `verb` test may import `verify`
  with no cycle.
- **Fix taken.** `r13Count` runs `verify.Run` on the fixture's instance
  and counts the R13 advisories; the constant is gone and its four uses
  (`TC-IMP-124` in the import tests, `TC-TASK-211` in
  `internal/verb/create_home_test.go`) ask the rule. About thirty lines in
  two test files, no production code.

## Risk 3: one argument, two spellings in the signatures

**Verdict: real and deliberate — the tree's older mixed style. Dropped.**

- **The fact.** An artifact reference is `<class[@scope]:relpath>` in the
  `link` row and `CLASS[@SCOPE]:RELPATH` in the `create` row
  (`docs/v0-spec.md:3127`, `:3118`), and the help glossary carries both as
  terms of one entry.
- **It did not start with `--home`.** The only written rule is the
  tokenizer's: "a signature's placeholders are its <…> spans and its
  UPPERCASE words" (`internal/cli/help_catalog_test.go:175-176`). Usage
  strings already mix the two for positionals — `SLUG` in eighteen, `<id>`
  in seven, `<ref>` in three — and the spec's own reference grammar spells
  the form in upper case (`docs/v0-spec.md:2148`) and its prose in lower
  (`:1914`). Every flag value is upper case, which is the habit `--home`
  followed.
- **Nobody is misled.** `strk help create` ends "see: strk help refs", and
  that page defines the upper-case spelling beside the other two.
- **Cost of a change.** Aligning either row moves a §6.2 signature, a
  usage string, `PROMPT.md` in three copies and the glossary: a **full**
  amendment, since `openspec/README.md` calls a light proposal that
  touches code or tests misclassed — for a difference no reader trips on.

## Outcome

One risk fixed in the commit that carries this document, one filed as task
#394, one dropped.
