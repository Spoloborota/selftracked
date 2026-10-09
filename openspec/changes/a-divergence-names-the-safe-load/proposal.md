# Change: a divergence names the safe load

Target: `docs/v0-spec.md` at revision 3.201 — §8.4 (the operator's
choice, and the scaffolded pre-commit hook), §11's `prime` field list and
the revision history. Revision bump: **3.202**. Size class **full**.
Task **#414** (its option B), epic `plugin-implementation`, story S5.

## Rationale

`docs/research/2026-10-02-adoption-friction-group-a-git-and-team.md`,
finding 2 (lines 74-133): after a teammate's pull or a branch switch,
every commit and every write is refused with "the choice is yours",
though in the common case one side holds nothing: the database's
content is already in a commit. The finding tested the condition — the
sidecar equal to the dump at the previous `HEAD` — and found `load
--force` then lost nothing in every case it ran. §8.4 keeps the choice
with the operator because "no row-count comparison can decide it"; this
test is not a row count but the selecting rule itself ("the good side is
the one holding work that exists nowhere else") answered from git, and
the proposal that set the rule anticipated it
(`openspec/changes/divergence-recipe-covers-both-directions/proposal.md:148`).

The test asks whether the database's own dump serialization is, byte for
byte, `.selftracked/dump.sql` at some commit a ref names: `HEAD`,
`HEAD@{1}`, a local branch, a remote-tracking ref or a tag. It reads the
database rather than the sidecar, so a crash between a commit and the
sidecar update cannot mislead it, and it covers the `reset`, `stash` and
conflicted-merge cases no git hook sees. It names the recovery and runs
nothing: option A of the finding (hooks that load) is a separate change.

Code obligations: one read-only git pass (`hash-object`, `for-each-ref`,
one `cat-file` batch) run only on a divergence; `prime --json` gains
`safe_load`; `prime`'s digest, the write verbs' `diverged` refusal and
the pre-commit hook name the one recovery when it holds. Tests: a
committed write then a checkout names `HEAD@{1}` and `load --force` ends
the divergence; an uncommitted write keeps both recoveries; the hook's
branch.

## Inline delta

### Edit 1 — §8.4, where the choice is provably empty

Before:

```
  recipe stops there rather than presenting either branch as safe. A missing
```

After:

```
  recipe stops there rather than presenting either branch as safe.
  **Where the choice is provably empty, it is named** (amendment
  `a-divergence-names-the-safe-load`): when this database's own dump
  serialization is byte-identical to `.selftracked/dump.sql` at a commit
  that `HEAD`, `HEAD@{1}`, a local branch, a remote-tracking ref or a tag
  names, every row the database holds exists in git, so `load --force`
  loses nothing while that ref stays. `prime --json` then carries
  `safe_load`, the first such
  ref in that order, and `prime`'s digest, the write verbs' `diverged`
  refusal and the pre-commit hook name `load --force` as the recovery
  instead of presenting the choice; nothing is loaded for the operator.
  The test runs only on a divergence and only reads git; a git failure
  leaves the choice as above. `refs/stash` is never read: a stash holds a
  working tree, not a decision to keep it. A missing
```

### Edit 2 — §8.4, the pre-commit hook

Before:

```
if printf '%s' "$divergence" | grep -q '"dump_divergence":true'; then
```

After:

```
if printf '%s' "$divergence" | grep -q '"dump_divergence":true'; then
  case $divergence in *'"safe_load":"'*)
    ref=${divergence#*\"safe_load\":\"}; ref=${ref%%\"*}
    echo "strk: the tracked dump changed under this database (a pull or a checkout); everything this database holds is committed at $ref, so 'strk load --force' loses nothing — run it, then commit" >&2; exit 1 ;;
  esac
```

### Edit 3 — §11, `prime`'s fields

Before:

```
`in_review[]`, `stale[]`, `totals{}`, `dump_divergence` (bool),
```

After:

```
`in_review[]`, `stale[]`, `totals{}`, `dump_divergence` (bool),
`safe_load` (a git ref name, present only under a divergence that §8.4's
safe-load test settles; git's ref-name rules keep it free of spaces, so
it is an identifier and not prose),
```

### Edit 4 — §1, revision history

Before:

```
(rev 3.201) → this revision.
```

After:

```
(rev 3.201) → a divergence
names the safe load: when the database's own dump is the tracked dump at
a commit a ref names, `prime` carries `safe_load` and the refusals name
`load --force` as the recovery (`a-divergence-names-the-safe-load`, §8.4,
§11; epic `plugin-implementation`, story S5, task **#414**)
(rev 3.202) → this revision.
```

## Status

Accepted; applied. Drafted 2026-10-09; size class **full**; review tier
by `.claude/critic-lenses.md` section 0 (code), replaced on the owner's
word of 2026-10-09 by independent verifiers under the main loop's
adjudication; outcome in the dated document the applying commit names.

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 2 accepted as recommended
— C in every case, then A plus B, both superseding "the choice is the
operator's" only where the choice is provably empty (#414). Owner's
word, 2026-10-09, by meaning: work autonomously and replace full critic
rounds with independent verifiers. Beyond the ruling, this text decides:
the database's serialization rather than the sidecar is compared; the
candidate refs and their order; the field name `safe_load`.
