# The #397 round's waiting rows and two earlier questions: options and rulings

**Question.** The critic round over the schema-version-3 implementation
(outcome `docs/research/2026-10-01-397-critic-round-outcome.md`) left five
security-class rows waiting for the owner: S-3, S-8, NB-1, NB-2 and V2-3.
Two further questions waited from the risk validations of the same day:
a stale count in section 7 of the specification
(`docs/research/2026-10-01-three-risks-after-395-validated.md`, Risk 2)
and the mutation check each implementation round builds anew
(`docs/research/2026-10-01-three-397-risks-validated.md`, Risk 3). The
session held a recommendation on each. On 2026-10-01 five fresh-context
researchers were each given one recommendation as a hypothesis to refute
and asked for a better option; the section 7 count was re-checked in the
main session. The key quotes and figures below were re-checked in the
main session against the cited source at `a5c4562`, and the two raw-output
cases were reproduced on a throwaway tracker. The owner then ruled on
each item separately; the rulings are recorded here by meaning.

## S-3: what the schema-fence gate trims at a line's end

**Recommendation: leave the code; the reading of "whitespace" stays a
spec-delta candidate. Attack: stands.**

- The gate trims with a bare `rstrip()`
  (`scripts/check-schema-fence.py:184`), which removes every Unicode
  space; section 16 says "trailing whitespace is then trimmed"
  (`docs/v0-spec.md:5432`) and defines no set.
- The file side is closed by another check: `TestDDLIsByteStable`
  compares the compiled-in text with a pinned sha256
  (`internal/schema/schema_test.go:114`), so no byte of
  `internal/schema/ddl.sql` changes unnoticed. Only the specification's
  side is open, and no gate or script scans it for such a character.
- A scan of both files on 2026-10-01 found no line ending in a
  whitespace character other than space, tab or carriage return.
- By the researcher's probe SQLite does not read U+00A0, U+2028 or
  U+0085 as whitespace, so the consequence of such a character in the
  specification's SQL is a parse error for a reader who copies it; the
  binary embeds the file, not the specification.
- Narrowing the trim, or adding a refusal of such characters, each
  departs from section 16's sentence and so needs an amendment of the
  full class (a proposal whose commit touches code,
  `openspec/README.md:14-25`) and a FULL round for the script
  (`.claude/critic-lenses.md`, section 0).

**Ruling (owner, 2026-10-01): the code is not changed.** The row closes
as a refusal signed by the owner; the question stays among the outcome
document's spec-delta candidates.

## S-8: a comment phrase of the schema text in the frozen copies

**Recommendation: out of scope for the round; the phrase joins task
#396's list. Attack: stands, with one correction.**

- The comment line stands in eleven tracked files: the live schema text
  and section 5, two tracked dumps, the two frozen per-version copies
  (`internal/load/ddl_v1.sql`, `internal/load/ddl_v2.sql`) and five
  migration corpora under `test/migration/testdata/`.
- The frozen copies are held by `TestFrozenDDLDigests`
  (`internal/load/frozen_ddl_test.go:17`) and the live text by the digest
  above; the corpora are the migration tests' fixed inputs and expected
  outputs.
- The correction: a rewording at the next schema version reaches the
  live schema text, section 5 and the regenerated dumps. The frozen
  copies and the corpora of earlier versions keep the line by
  construction.
- The schema-fence gate leaves comments out of its comparison, so the
  specification's copy could be reworded alone; that is one file of
  eleven for the price of a proposal.

**Ruling (owner, 2026-10-01): out of scope for the round, and the line
is appended to #396's note.**

## NB-1, NB-2: two values `show <task>` prints raw

**Recommendation: one task for both tokens. Attack: overturned in scope.**

- **`epic:` needs no change.** The value is a foreign key to an epic's
  slug (`internal/schema/ddl.sql:85`); `epic create` refuses a slug that
  is not kebab-case, and R17 re-checks the grammar of every stored slug
  (`internal/rules/r17.go:69-70`). Slugs print raw everywhere by the
  amendment's own design
  (`openspec/changes/text-mode-shows-the-rune-instead-of-obeying-it/proposal.md:594-598`).
- **`parked:` is one raw site.** `show` prints the reason raw
  (`internal/verb/tasks_show.go:92`); no other text-mode reader prints
  it, and `log` prints the same text escaped
  (`internal/verb/relations.go:441`). Reproduced: `park --why` with a
  value carrying U+202E exits 0 and `show` emits the bytes `e2 80 ae`
  after `parked:`.
- **A second site of the same kind, not a row of the round.** `paths ls`
  prints the token and the root raw and only the note escaped
  (`internal/verb/dict.go:254`). Reproduced: `paths set` accepts a root
  carrying U+202E, and `paths ls` emits it raw. R17 bounds the root's
  length (`internal/rules/r17.go:66`), not its runes.
- **The write door is not the place.** The write-time set is closed by
  amendment: "bidi, format and §6.1's invisible runes pass through"
  (`docs/v0-spec.md:914`), and `load`, `import` and a raw write bypass
  any door.
- **Other raw families.** `worklog.date` and `events.at` are written by
  the clock and shaped by R17. Of the messages `verify` composes, the
  one checked (R2's, for a missing root) showed the rune escaped; the
  helper `Escape` covers C0 and DEL only
  (`internal/textrules/textrules.go:236-238`), and the remaining
  messages were not traced.
- **Cost.** Wrapping `parked:` contradicts the sentence that lists a
  `parked` reason among the values that "are not stored prose and are
  not wrapped", so an amendment of the full class comes first; the code
  change is FULL tier.

**Ruling (owner, 2026-10-01): both rows are out of scope for the round;
one task is filed** (#399) for the `parked:` text and the root in
`paths ls`, the amendment first, with the untraced `verify` messages in
its scope.

## V2-3: the gate's echo escape was held by no test

**Recommendation: fix it. Attack: stands on the fix; the route was
corrected.**

- The fix is one fixture case that needs no raw rune in a tracked file:
  the fixture already builds a tab and a carriage return with `printf`.
  The researcher ran it on copies: with the case, a gate whose echo is
  reverted to raw makes the fixture exit 1.
- The round's fix batches were spent, so a bare "fix it" would have
  returned the row to an open finding of a round that can fix nothing
  more. Ratifying the row as residue and fixing it by a task outside the
  round closes both.
- A script change takes the FULL tier; its review rides the next round
  that covers scripts.

**Ruling (owner, 2026-10-01): ratified as accepted residue and fixed at
once.** Task #398, commit `c149976`: case 17 of
`scripts/check-schema-fence-fixture.sh`. The fixture exits 0 on the
tree and exits 1 on a scratch copy whose gate echoes the line raw;
`make gates` and `make lint` exited 0 on the committed tree.

## The count in section 7

Section 7 says "Four red-capable rules sit outside the fast set — R1,
R2, R3, R5" (`docs/v0-spec.md:3309-3310`), and R18's row says "Red in
full `verify` and in `--install`; not in `--fast`"
(`docs/v0-spec.md:3384`).

**Ruling (owner, 2026-10-01): the sentence joins task #392's note** and
is corrected by the next amendment that touches section 7.

## The mutation check

**Recommendation: a task for one line in `.claude/critic-lenses.md`.
Attack: overturned.**

- The two sweeps were not unasked. Both rounds defined a lens for them:
  "empirics — executed reproductions and mutation probes"
  (`docs/research/2026-09-28-375-critic-round-outcome.md:17`) and lens E
  of round #397. The critic plugin lists an empirics lens among its
  examples for implementation rounds, and its class-kill rule requires a
  mechanical gate at a class's second recurrence, which is what each
  round's gate K-1 was.
- The lens file is the wrong home: it holds standing lenses and the tier
  table, and an edit to it is graded by its own rule (e), so it takes a
  round or waits for a sweep.
- Materiality is low: round #375's sweep found conditions no test held
  and no behavioural defect; the #397 rows of the class are all minor.
- A rule in the test design that every stated condition names its
  pinning test would act at authoring time; it is a specification
  amendment and a pass over the test design.

**Ruling (owner, 2026-10-01): no task and no change to a rule file.**
An implementation round's panel is drafted with the empirics lens and a
mutation sweep over the conditions its object adds.

## Outcome

The round's ledger is closed: 83 rows, all terminal. Filed on the
owner's word: task #398 (done), task #399 for `parked:` and `paths ls`,
and the notes of #396 and #392. Story S2 of `schema-review` closes on
the outcome document as its review.
