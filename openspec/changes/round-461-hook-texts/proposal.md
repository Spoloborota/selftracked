# Change: round 461 hook texts

Target: `docs/v0-spec.md` at revision 3.187 — §9's generated
`pre-commit` listing and §1's history (two edits). Revision bump:
**3.188**. Size class **full** (the hook template with its golden and
installed copy, a hook test). Critic round **#461** (the closing round
of story S4, epic `plugin-implementation`).

## Rationale

One restoring correction to text revision 3.183 applied, which the
ratified proposal behind it already decides:

The generated pre-commit's `needs-newer-binary` branch asserts "the
tracked dump was written by a newer strk than this one (the line above
names it)", but the code it matches marks both forward-only refusals
(`internal/migrate/gate.go`, the constant's comment: "marks both
forward-only refusals (§8.6): a tracked dump, or a database"); for a
database ahead of the binary the line above says "the database is schema
vN" and names no release
(`docs/research/2026-10-07-461-restoring-corrections-evidence.md`, item
1: a stub `verify` returning that refusal drove the branch). The
Ratification of `schema-migration-is-honest-and-self-describing` (3.183)
accepts "honest messages and a release in the header", and its Rationale
names this hook's message for the same refusal as one that misdescribed
it: the pre-commit, it says, calls the refusal "interrupted … not
bypassable" when `STRK_SKIP=1` bypasses it. A message that claims a dump
for a database refusal misdescribes it the same way.

## Inline delta

### Edit 1 — §9, the generated `pre-commit`

Before:

```
    echo "strk: the tracked dump was written by a newer strk than this one (the line above names it) — upgrade strk, then commit; STRK_SKIP=1 commits without the gate, and this strk cannot record the skip" >&2; exit 1 ;;
```

After:

```
    echo "strk: the tracked dump, or this database, carries a schema newer than this strk (the line above names which, and the release when the dump's header carries one) — upgrade strk, then commit; STRK_SKIP=1 commits without the gate, and this strk cannot record the skip" >&2; exit 1 ;;
```

### Edit 2 — §1, revision history

Before:

```
(rev 3.187) → this revision.
```

After:

```
(rev 3.187) → round 461 hook texts: the generated pre-commit's
forward-only branch names both refusals, a tracked dump or a database
(`round-461-hook-texts`, §9; epic `plugin-implementation`, story S4,
critic round **#461**)
(rev 3.188) → this revision.
```

## Code that lands with the text

- `internal/scaffold/templates/hooks/pre-commit`: the line of Edit 1; the
  scaffold golden and this repository's installed copy follow
  (`check-copies`, `check-hook-fence`); `internal/scaffold/hookscript_test.go`:
  the stub gains the database-ahead refusal and a row drives it, asserting
  the message names neither a dump alone nor the `not bypassable as RED`
  class.

## Status

Accepted under the pre-signature below; applied as revision 3.188
by the commit that carries this proposal, text and code in one commit,
after an independent verifier returned ACCEPTABLE on the correction's
restoring character (two passes: the first on a four-edit draft returned
this edit acceptable and three others not, which left the round for the
owner; the second on this text). Size class **full**. Tier: the closing
round of story S4 (round **#461**), whose outcome document records the
verification.

## Ratification

The owner's pre-signature of 2026-10-06 on the contract of critic round
#461, recorded by meaning: a correction that restores what a ratified
proposal or a recorded ruling already says is applied by the round once
an independent verifier returns ACCEPTABLE, and is listed to the owner at
closure.
