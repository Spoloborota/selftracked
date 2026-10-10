# Change: the pre-commit hook names the skip honestly

Target: `docs/v0-spec.md` at revision 3.210 — §9's verbatim pre-commit
block (two lines) and the revision history. Revision bump: the next free
revision. Size class **full** (the applying commit carries the hook
template, its golden and installed copies, and the test pins). Task
**#469**, epic `plugin-implementation`.

## Rationale

The generated pre-commit ends two refusals — `verify` that did not
complete, `prime` that did not complete — with "re-run; not bypassable as
RED". The hook honours `STRK_SKIP=1` before either runs, so the phrase is
false as a claim; it was meant as a label, that the refusal is no verify
RED (`docs/research/2026-10-07-round-461-owner-items-rulings.md`, item 4,
ruled 2026-10-07 on the owner's delegation: the reword rides the next
change to the generated pre-commit, which `a-schema-bump-is-an-explicit-act`
was). The new text states the label and the skip as they are: the
refusal is not a verify RED, and `STRK_SKIP=1` skips the whole gate,
recorded — the same "(recorded)" the RED line already names.

## Inline delta

### Edit 1 — §9, the verify branch

Before:

```
  echo "strk: verify did not complete (rc=$rc — interrupted or environment failure) — re-run; not bypassable as RED" >&2; exit 1
```

After:

```
  echo "strk: verify did not complete (rc=$rc — interrupted or environment failure) — re-run; not a verify RED (STRK_SKIP=1 skips the whole gate, recorded)" >&2; exit 1
```

### Edit 2 — §9, the prime branch

Before:

```
divergence=$(strk prime --json) || { echo "strk: prime did not complete (rc=$? — the divergence check could not run) — re-run; not bypassable as RED" >&2; exit 1; }
```

After:

```
divergence=$(strk prime --json) || { echo "strk: prime did not complete (rc=$? — the divergence check could not run) — re-run; not a verify RED (STRK_SKIP=1 skips the whole gate, recorded)" >&2; exit 1; }
```

### Edit 3 — §1, revision history

Before:

```
(rev 3.210) → this revision.
```

After:

```
(rev 3.210) → the pre-commit hook names the skip honestly: its two
"did not complete" lines said "not bypassable as RED", false under
`STRK_SKIP=1`, which the hook honours before `verify` runs; they now say
"not a verify RED (STRK_SKIP=1 skips the whole gate, recorded)"
(`the-hook-names-the-skip-honestly`, §9; epic `plugin-implementation`,
task **#469**)
(rev 3.211) → this revision.
```

## Status

Drafted and applied 2026-10-09; size class **full**. Review: an
independent verifier in place of the FULL round, as the owner allowed for
the autonomous run of 2026-10-09.

## Ratification

Ruled 2026-10-07 by the session on the owner's delegation
(`docs/research/2026-10-07-round-461-owner-items-rulings.md`, item 4):
the reword rides the next change to the generated pre-commit. Owner
ruling 2026-10-09, by meaning: work autonomously on whatever is not
blocked.
