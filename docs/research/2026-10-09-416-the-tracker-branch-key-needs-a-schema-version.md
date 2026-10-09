# #416: the tracker-branch key needs a schema version

Date: 2026-10-09. Task #416, epic `plugin-implementation`, story S5.
Evidence: `docs/research/2026-10-02-adoption-friction-group-a-git-and-team.md`,
finding 1, options A and B (owner ruling 2026-10-03: A now, B as the
mechanical guard).

## 1. Answer

Option B — a configuration key naming the one branch tracker writes are
made on — cannot land without a schema version. Configuration lives in
`meta` rows, and the `load` door admits a closed key set per schema
version: §6.2's `config` row calls the key list a "closed list **per
schema version** — new keys arrive only with schema versions", and §5.1's
`meta` comment and §8.5 step 4 say the load door refuses any key outside
the dump's own version's set (the same rule heads `metaKeysV1` in
`internal/load/meta.go`). A dump carrying an extra key
under schema 3 is refused by every binary, this one included.

So B rides the next schema version, which story S4 of epic
`schema-review` plans with its waiting riders (#396). Option A — the
single-writer statement first in the README and in `init`'s output, the
citation fixed, hash ids and a merge driver recorded as non-goals for
parallel-branch teams — needs no schema change and lands now.

## 2. Options weighed

| Option | Cost | Why not, or why |
|---|---|---|
| A schema version for this key alone, now | A migration and a version every teammate must install; then a second bump for S4's riders | Two bumps in a row double the cost finding 3 of the same review names for teams; rejected |
| The key outside `meta`: per-clone `git config` | No schema change | Each clone sets it itself, so the second writer the guard is for is exactly the clone that lacks it; rejected |
| The key in a new tracked file beside the dump | No schema change | A second configuration home with its own format, outside the verbs, against the "state changes only through verbs" rule; rejected |
| Ride S4's schema version | B waits for that bump | Chosen: one bump carries every rider |

## 3. What B must state when it lands

Carried from the finding so the rider loses nothing: the key's default
is empty (no enforcement); the write verbs refuse on any other branch,
naming it, and on a detached `HEAD`; `config set` of the key itself is
allowed on any branch, so a renamed branch cannot lock the tracker;
`load` and the version gate's heal stay outside the guard, since they
author no row; the check reads the branch from git, so the write path
gains a git call only when the key is set.

## 4. Not checked

Whether S4's bump will be scheduled before story S5 of
`plugin-implementation` is otherwise ready to close; that sequencing is
the owner's.
