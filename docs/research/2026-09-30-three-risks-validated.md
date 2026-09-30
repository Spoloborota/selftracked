# Three risks named after the 2026-09-30 rulings: validation

**Question.** The session that ruled #388, #353 and #354
(`docs/research/2026-09-30-three-owner-questions-verified.md`) named three
architectural risks outside its scope. On the owner's word of the same day,
each was validated by one fresh-context researcher and every finding below
was re-checked in the main session against the cited source. A risk is
fixed only if it is real and serious.

## Risk 1 — the applier is never sent to `openspec/README.md`

**Verdict: real; low to medium.** Non-negotiable 1 of `.claude/CLAUDE.md`
names `openspec/README.md` as "read when a proposal is drafted". No other
text sends anyone there: `PROMPT.md`, `docs/v0-spec.md` and the scaffold
templates never mention the file. Yet two of its three rules act after
drafting. The size check runs "before the applying commit", and the
revision number is assigned by the applying commit. The new "Before text"
rule acts before the review round and before the applying commit. The gap
dates from commit `e31c71b`, which moved the size classes out of
`.claude/CLAUDE.md` and kept only a pointer for the drafting phase.
A sweep of the commit titles since then found no applying commit that
omits its size class; byte counts and revision numbers were not re-checked
per commit.

**Fix:** the pointer in non-negotiable 1 now also reads "before its
review round opens and before it is applied". The edit touches a rule home
under rule (e) of `.claude/critic-lenses.md` §0. It therefore travels as
`openspec/changes/the-applier-re-finds-the-before-text/proposal.md`, which
also records the tier of the "Before text" rule itself.

## Risk 2 — nothing checks the names the plugin's skills surface under

**Verdict: partly real; low to medium.** The ruling on #388 relies on the
harness behaving as documented: the loop skill as `/selftracked:selftracked`
and bare `/selftracked`, the adoption skill as `/selftracked:init-tracker`.
Neither #257 (the live verifications) nor #382 (the plugin build) nor #385
(the cutover) held that check. Two facts make it more than a formality.
The project copy's frontmatter says `name: selftracked-loop`
(`.claude/skills/selftracked/SKILL.md:2`, and its template
`internal/scaffold/templates/claude_skill.md:2`), yet the harness lists it
as `selftracked`. And per the skills reference, a plugin skill's bare name
works only "unless another command already uses that name". Until #385
removes the project copy, the project skill and the plugin skill both
claim `selftracked` in this repository.

**Fix:** tracker notes, not a spec change, because the ratified proposal
names neither skill. #257 now verifies the three surfaced names live and
records which skill the bare `/selftracked` runs while the project copy
exists. #385 removes the project copy only after that check passes. The
S3 plan's fork F4 is marked superseded by the ruling.

## Risk 3 — the #309 gate's applied/unapplied classifier

**Verdict: latent, not current; low.** The ratified, unapplied proposal
`openspec/changes/citations-and-proposal-sizes-are-gated/proposal.md`
reads a proposal as applied "on positive evidence alone" in a fixed order.
The order is an application addendum, then the directory name in the
spec's revision history, then the Status text. A proposal that none of
these classifies "is checked, never exempted" (`proposal.md:142-149`).
The researcher ran that order faithfully over 177 proposals as of
`8a9a4f5`: 174 were applied, 3 unapplied, and none was misclassified.
The Status text is heterogeneous: 35 applied proposals say "proposed",
"drafted" or nothing at all. The classifier survives that only because
Status comes last. Two parser traps exist. Two proposals open with a line
pointing at their later `## Status` section. Two quote a spec
`Status: DRAFT` line inside their text. A silent skip would need a new,
unapplied proposal whose Status wrongly reads as applied.

**Fix:** a note on #309 naming these cases for its fixtures. The proposal
already fails closed and leaves the phrasings to the script's header, so
it needs no edit.

## Not verified

- The live behaviour of bare skill names; that is #257's work.
- The #309 classifier's real phrase lists, which are not written yet. The
  measurement used the researcher's approximation of them.
