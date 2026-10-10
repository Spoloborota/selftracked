# Change: R18 sits outside the fast set

Target: `docs/v0-spec.md` at revision 3.212 — §7's `--fast` paragraph,
§16's CI step and the revision history. Size class **light** (wording only). Task **#392**.

## Rationale

`docs/research/2026-10-01-three-b2-risks-validated.md`, Risk 1: §7 says R1
is healed by the hook, but a freshly regenerated dump that fails to load
stays R1-red; two commits were made so. The owner added on 2026-10-01
(`docs/research/2026-10-01-397-waiting-rows-rulings.md`, "The count in
section 7") that the count is wrong: R18 is red in full `verify` and absent
from `--fast` (`internal/verify/install.go`, `r18`'s comment), so five
rules, not four. R16, advisory and also outside `--fast`, is the
reference's open `T-16` and not this change's.

## Inline delta

### Edit 1 — §7, the rules `--fast` skips

Before:

```
only the serialization-bound rules (R1, and R14 folded into it) and the
filesystem/git-bound ones (R2, R3, R5, R11, R13). R10 joined the fast set
```

After:

```
only the serialization-bound rules (R1, and R14 folded into it) and the
filesystem/git-bound ones (R2, R3, R5, R11, R13, R18). R10 joined the fast set
```

### Edit 2 — §7, the red-capable rules outside the fast set

Before:

```
boundary. Full Stage 1 runs in `verify` proper and CI. **A red only full
`verify` can see therefore does not fail a commit.** Four red-capable rules
sit outside the fast set — R1, R2, R3, R5 — and R1 is healed by the hook
itself **in the non-divergent state**, which regenerates and stages the
dump/`STATE.md` pair immediately after the gate (§9), so a commit made while
R1 was red still carries a fresh pair; **in the externally-changed state the
hook refuses instead (§8.4), and no commit is made at all**; R2, R3 and R5
commit cleanly and stay red afterwards, which is why the
```

After:

```
boundary. Full Stage 1 runs in `verify` proper and CI. **A red only full
`verify` can see therefore does not fail a commit.** Five red-capable rules
sit outside the fast set — R1, R2, R3, R5, R18 — and R1 is healed by the hook
itself **in the non-divergent state**, which regenerates and stages the
dump/`STATE.md` pair immediately after the gate (§9), so a commit made while
R1 was red still carries a fresh pair — fresh as regenerated, not proven
loadable: a serializer defect that writes a dump `load` refuses leaves R1's
load-and-re-dump conjunct red, and the hook does not heal it; **in the
externally-changed state the hook refuses instead (§8.4), and no commit is
made at all**; R2, R3, R5 and R18 commit cleanly and stay red afterwards,
which is why the
```

### Edit 3 — §16, the CI step's residue

Before:

```
  residue (§7) — R2, R3 and R5 commit cleanly and nothing else re-checks
  them — and it ships **no red fixture of its own**: it is an invocation
```

After:

```
  residue (§7) — R2, R3, R5 and R18 commit cleanly and nothing else
  re-checks them — and it ships **no red fixture of its own**: it is an invocation
```

### Edit 4 — §1, revision history

Before:

```
(rev 3.212) → this revision.
```

After:

```
(rev 3.212) → R18 sits outside the fast set: it joins §7's
list of filesystem-bound rules outside `--fast` and its count of
red-capable ones, five, and the hook's R1 heal is stated as a
regeneration that a serializer defect can leave red
(`r18-sits-outside-the-fast-set`, §7, §16; task **#392**, epic
`process-review`)
(rev 3.213) → this revision.
```

## Status

Drafted and applied 2026-10-10; size class **light**; an independent
verifier reviews it, as the owner allowed for this run.

## Ratification

Owner's word, 2026-10-01, by meaning: the count is corrected in the same
amendment as the wording; the task rides the next §7 amendment, light or
with one. Owner ruling 2026-10-09: work autonomously on what is not
blocked.
