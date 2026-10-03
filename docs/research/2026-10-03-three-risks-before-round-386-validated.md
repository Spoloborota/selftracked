# Three risks named before round #386: validation

**Question.** The session that validated the risks named after the S3
cutover (`docs/research/2026-10-03-three-risks-after-s3-cutover-validated.md`)
named three further architectural risks outside its scope. On the owner's
word of 2026-10-03, before the critic round over story S3 (task #386)
opens, three fresh-context researchers validated them, one per risk, each
given the risk as a claim to test and free to answer "deliberate",
"already guarded" or "drop". The key facts below were re-checked in the
main session against the cited source at `086a8786dd4e`.

**Answer.** All three are real; none needs an edit before the round
opens. One has no home yet (Risk 1), two are already held by a task.

## Risk 1: R18 finds the selftracked section by a substring

**Verdict: real; should be fixed, does not block v0.1.0.** R18 asks that
the instruction host's file "exists and carries the selftracked section"
(`docs/v0-spec.md:3428`); the spec does not say what the section is. The
predicate is `strings.Contains(string(body), "selftracked")`
(`internal/verify/install.go:226`), so a file that mentions the word
anywhere — a path under `.selftracked/` is enough — is green with no
section in it. The code comment calls this "the same ceiling R11's
chaining detection states" (`internal/verify/install.go:212-215`); R11's
row does state "best-effort textual detection" (`docs/v0-spec.md:3422`),
R18's row states no such ceiling, and no ADR, proposal or research
document was found that does.

The one test of the predicate corroborates with the file `"# selftracked\n"`
(`internal/verify/install_test.go:371-374`); there is no must-not-match
case. This repository records `plugin_only`, which names no file, so the
predicate does not run here.

**Cost.** Lower than named: the adoption skill already gives each of its
three forms a heading that begins with the word — two as heading lines
(`plugin/skills/init-tracker/SKILL.md:244`, `:263`), the third named in
prose (`:284`) — so a
heading-anchored check needs no new anchor in the skill — a few lines in
`install.go`, the must-not-match tests, and a proposal. A formerly green
case turning red touches code, so the proposal is full class
(`openspec/README.md:25-26`). Stating the ceiling in R18's row instead
is a wording proposal and leaves the false green.

**Recommendation.** No edit before the round. The earlier validation
records that the round "reviews the skill, R18's code and the applied
text" and carries the `claude_md` defect of the same function to it as a
question (`docs/research/2026-10-03-three-risks-after-s3-cutover-validated.md:43-45`).
As read in the main session, the round's contract does not name this
weakness, and it is left unnamed. If the round
does not raise it, a task is offered to the owner after the round
closes, taken with the `claude_md` correction.

## Risk 2: no gate holds a proposal's size cap

**Verdict: real, already ruled and held; nothing to do before the
round.** `make gates` has no size step (`Makefile:210`). The finding is
row NB-1 of the R1 queue, ruled "build both as one gate under
`make gates`" and registered as task #309
(`docs/research/2026-09-09-r1-queue-rulings.md:150-156`). The amendment
that specifies the gate is accepted and "not applied"
(`openspec/changes/citations-and-proposal-sizes-are-gated/proposal.md:226-229`).
That gate checks only proposals not yet applied (the same file, `:20-22`),
so it would not have covered the applied proposals a critic round edits.

The free-byte figures the round relies on were re-measured with `wc -c`
at `086a8786dd4e` against the ceilings of `openspec/README.md:21-22`:

| Proposal | Class | Bytes | Free |
|---|---|---|---|
| `the-adoption-begins-by-enabling-the-plugin` | full | 9170 | 7214 |
| `the-adoption-stages-are-nine` | full | 10746 | 5638 |
| `the-plugin-finds-the-tracker-and-pins-its-binary` | full | 15617 | 767 |
| `the-plugin-pins-the-binary-it-was-released-with` | full | 14462 | 1922 |
| `init-narrows-to-the-instance` | full | 12425 | 3959 |
| `the-old-binary-name-is-gated` | full | 5576 | 10808 |
| `the-ignore-file-lives-in-the-instance` | full | 10972 | 5412 |
| `enabling-takes-two-commands` | light | 3086 | 1010 |
| `merged-means-the-instance-file` | light | 2658 | 1438 |
| `the-layout-stage-offers-the-class-documents` | light | 1657 | 2439 |

Every figure matches the one the round was given.

**Cost.** Not "one step": the gate is a full-class amendment with its own
round, which is what #309 already carries.

**Recommendation.** Nothing filed. During the round the orchestrating
session re-runs `wc -c` on every proposal a batch touched before that
batch is committed.

## Risk 3: the test design's section 5.7 and the E-SCAFFOLD card disagree

**Verdict: real, narrower than named, already held by #427.** The
section's preamble was rewritten by the test design's revision 102
(`docs/v0-test-design.md:1503`) and does not contradict the spec. What
disagrees is the rows' locators and the reference's card, which the
earlier validation recorded as declared stale. Of the 65 `TC-SCAF` rows,
three cite "member class" labels (`docs/v0-test-design.md:3640-3642`)
that occur nowhere in `docs/v0-entity-state-reference.md`; the researcher
counted about 25 rows pointing at superseded card locations, a count by
reading that was not re-derived.

The gate `check-test-design` (`Makefile:194-197`) recomputes counts and
checks cell shape; it does not resolve a row's target against the
reference, so it cannot see this. No coverage hole was found: the two
tests that carry a `TC-SCAF` id assert the post-plugin behaviour
(`internal/scaffold/scaffold_test.go:519`, `:530`).

Task #427 — the E-SCAFFOLD pass of the reference, run after round #386 —
already names "the test design's section 5.7 where it cites the card" in
its note, which covers the line the risk named: the section's heading,
"### 5.7 TC-SCAF — E-SCAFFOLD (the reference §7.7)"
(`docs/v0-test-design.md:3585`). The round's non-goals name the card under #427 and do not name
section 5.7; a critic may report the disagreement, and such a finding is
disposed by pointing at #427.

**Recommendation.** Nothing filed, nothing edited before the round.

## Not checked

- Risk 1's false-green scenario was derived from the code; neither the Go
  tests nor `strk verify --install` were run.
- Risk 3's count of about 25 rows; whether every `TC-SCAF` row has a test.
- Whether a round's verifier re-measures a proposal on its own (Risk 2).
