# "No clone" in §9 and §14 for the approval record — options

Date: 2026-10-07. Facts checked at commit `0c3831f`. A fork raised by the
closing round of story S4 and frozen to the tracker: two applied
sentences place the record "in no clone" while §6.2 places it in one
clone's git directory.

## The fact

- `docs/v0-spec.md:4128-4130` (§9): the record "lives in the git common
  directory, outside this tree, in no checkout and no clone".
- `docs/v0-spec.md:5757-5758` (§14): "the approval record lives in the
  git common directory, outside every checkout and every clone".
- `docs/v0-spec.md:3307` (§6.2): "shared by the worktrees of one clone
  and absent from every other clone".
- All three are verbatim from the ratified proposal
  `runnable-criteria-run-only-when-approved-here` (`proposal.md:58`,
  `:95-96`, `:139-140`; revision 3.181, commit `11f32e7`). "Clone" in the
  §9/§14 sentences can be read as "what a clone copies" (the record is
  never cloned) or as "a clone's directory" (false: it is in `.git`).

## Options

(a) Reword §9 and §14 to §6.2's form: "in the clone's git directory,
    shared by its worktrees, absent from every other clone and outside
    every checkout". Cost: two sentences; picks a reading, so an owner's
    word.
(b) Keep the wording and add a definition: "no clone copies it". Cost:
    one clause.
(c) Leave as is; §6.2 is the precise sentence and the others summarise.

## Recommendation

(a): one wording for one fact, matching the sentence that defines it;
the change is meaning-preserving under the "never copied" reading the
ruling evidently intended.
