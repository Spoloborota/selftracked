# Change: R5 honours a correction row

Target: `docs/v0-spec.md` at revision 3.198 — §5.7 (the worklog
comments on correction rows and on the commits gate), §7 (R5) and the
revision history. Revision bump: **3.199**. Size class
**full**. Task **#415**, epic `plugin-implementation`, story S5.

## Rationale

`docs/research/2026-10-02-adoption-friction-group-a-git-and-team.md`,
finding 6 (lines 167-201): a branch whose `story done` cites its own
commit turns full `verify` red for good once the branch is squash-merged
or rebased and deleted — R5 reports the citation as reachable from no
ref, then as unresolvable after gc. The repair the review named does not
exist: a `worklog add --corrects N --commits <the squash commit>` row was
appended and R5 stayed red on the original, because R5 "reads every
non-`legacy:` row with no notion of supersession" (§5.7, the commits-gate
comment); the only way out is an owner-authorised dump edit through
§8.5's `load --force`. A plain `git rebase main` triggers it too, and the
README advises rebasing a second branch's verbs.

A correction row already exists for exactly this: it names the original
it corrects, carries the original's state (R4), and is the sanctioned
repair for a wrong cell in an append-only ledger. Letting its own
non-empty commits cell stand in for the original's gives the orphaned
citation a repair a verb can make, and changes nothing for a tracker that
has no correction rows. A correction with an empty commits cell corrects
some other column and leaves the citation in force; of several
corrections the latest decides, as a later correction of the same
original already replaces an earlier one (§5.7: "correcting a correction
is a second correction of the same original").

Code obligations: `r5Citations` reads, of each family (an original and
the correction rows naming it), only the latest row with a non-empty
commits cell, the `legacy:` exclusion unchanged; tests for a reachable
correction, a `legacy:` one, an empty one, two in either order, and a
correction of another row. Non-spec text: the working loop's step 4 and
the agent contract's Sync section say to run `story done` after a squash
or rebase merge, citing the commit on the main line, and name the
correction row as the repair; the README states the merge-mode
constraint next to its rebase advice.

## Inline delta

### Edit 1 — §5.7, the correction-row comment

Before:

```
-- correction is a second correction of the same original, so chains cannot
-- form and "what a correction means" never recurses. Correction volume is
```

After:

```
-- correction is a second correction of the same original, so chains cannot
-- form and "what a correction means" never recurses. For R5 an original and
-- its corrections are one family, read through its latest non-empty commits
-- cell (§7, amendment `r5-honours-a-correction-row`). Correction volume is
```

### Edit 2 — §5.7, the commits-gate comment

Before:

```
-- sentence: without it a mistyped cell exits 0 and permanently reddens the
-- instance — the worklog is append-only, R5 reads every non-`legacy:` row with
-- no notion of supersession and splits prose into one violation per word, and
-- the only repair is an owner-authorised dump edit through the §8.5 `load
-- --force` door the security posture wants rare. The gate converts a permanent
-- integrity red into an immediate, correctable refusal.
```

After:

```
-- sentence: without it a mistyped cell exits 0 and reddens the instance —
-- R5 splits prose into one violation per word, and the worklog being
-- append-only, the repair is one more row, a correction whose own commits
-- cell supersedes the typo (§7). The gate converts that lasting red into an
-- immediate, correctable refusal.
```

### Edit 3 — §7, R5

Before:

```
because the repairs differ: the first is a typo in the cell, the second is an **orphaned or rewritten-away** commit. **Stated residue**:
```

After:

```
because the repairs differ: the first is a typo in the cell, the second is an **orphaned or rewritten-away** commit. **A correction row supersedes** (amendment `r5-honours-a-correction-row`): an original row and the correction rows naming it (`--corrects N`, §5.7) are one family, and R5 reads only the family's latest row whose commits cell is non-empty — so a citation a squash or rebase merge orphaned is repaired by `worklog add SLUG --story SID --state DONE --corrects N --commits <the commit on the main line>`, a correction citing `legacy: <why>` retires it as any `legacy:` cell is skipped, and a correction with an empty commits cell, which corrects another column, leaves the citation in force. **Stated residue**:
```

### Edit 4 — §1, revision history

Before:

```
(rev 3.198) → this revision.
```

After:

```
(rev 3.198) → R5 honours a
correction row: an original and its corrections are one family, read
through its latest non-empty commits cell, so an orphaned citation has a
verb-made repair (`r5-honours-a-correction-row`, §5.7, §7; epic
`plugin-implementation`, story S5, task **#415**)
(rev 3.199) → this revision.
```

## Status

Accepted; applied. Drafted 2026-10-09; size class **full**; review tier **FULL** by
`.claude/critic-lenses.md` section 0 (a rule and code), replaced on the
owner's word of 2026-10-09 by two independent verifiers under the main
loop's adjudication; outcome in the dated document the applying commit
names.

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 6 accepted as recommended
— option A (R5 honours a correction row, amending R5 and §5.7), option B
(the skill records evidence after the merge, citing the commit on main)
and option E's sentence at adoption (#415). Owner's word, 2026-10-09, by
meaning: work autonomously and replace full critic rounds with a couple
of independent verifiers. Beyond the ruling, this text decides: the
family's latest non-empty cell is read rather than any of its cells; an
empty correction cell supersedes nothing; a `legacy:` correction retires
the citation.
