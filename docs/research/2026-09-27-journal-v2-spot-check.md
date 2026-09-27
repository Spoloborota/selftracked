# Journal record shape 2 in real use: a spot check

**Question.** Record shape 2 (spec 3.147, telemetry S7) has been written
since 2026-09-24. Before the combined FULL critic round (#352), does
what the local journal actually holds follow section 6.1 of the spec
(`docs/v0-spec.md`, the "Every invocation is journalled" bullet)? This is
a conformance check, not the second usage analysis. That analysis waits
for S8's correlation fields and is filed as its own task.

**Corpus.** Every shape-2 record in this repository's journal, from
2026-09-24 to 2026-09-27: 659 records over 4 days. There are 2768
shape-1 records before them, and none of those were used. Only counts
and field names were read. No argv, positional or message value is
reproduced here.

## Checks and results

| # | Spec rule (section 6.1) | Result |
|---|---|---|
| 1 | every record carries `record_shape` and the groups `inv`, `sess`, `caller`, `cmd`, `result`, `env`; `state` only from a connection the verb holds | holds: all 659 records carry the six groups; `state` is present on 502 and null on 157 |
| 2 | `caller` is one of hook, claude, tty, other | holds: claude 400, hook 259. The hook-marked calls are `dump` 92, `state` 92, `prime` 23, `config` 18, `verify` 17, `stale` 17, which are the git hooks and the SessionStart prime. Of 27 `prime` calls, 23 are hook-marked, so #321's marker works in real sessions |
| 3 | `help` true only when a help page answered; a help token in the verb slot is the verb `<help>`; `version` leaves `help` false | holds: 34 help pages, 26 of them verb-level (`set-status`, `create`, `list`, `edit`, `story`, `show`, `rel`, `link`, `park`), which #322 made visible. One `<help>` record has `help` false, exit 0 and no flags or positionals, the shape the spec gives `version` |
| 4 | `argv` only on a `usage` refusal or an unknown verb, each token clipped to 40 runes | holds: 7 records carry `argv`, all `usage`; no `usage` refusal lacks it; no token exceeds 40 runes (#328) |
| 5 | `wrote_row` / `wrote_file` | holds: no read verb sets either. All 47 `wrote_row` records also set `wrote_file`. `dump` and `state` set `wrote_file` and not `wrote_row` (92 each), as the spec defines |
| 6 | `touched` types from the closed set | holds, with one observation below: `task` 43, `story` 4, nothing outside the set |
| 7 | level derived from exit and code | holds: 0 mismatches. The three `usage` refusals at exit 1 are the verb-body `usage` refusals the spec places at exit 1 (for example `docs/v0-spec.md:845`) |
| 8 | `corr` present only with a valid `--x-corr` | holds: 0 records carry `corr`, as expected before S8's implementation |

## One observation for the round

The closed set of `touched` types names `criterion` and `link`
(`internal/telemetry/record.go:97-99`), but the mapper that derives
`touched` from events rows has no branch that emits either
(`internal/verb/telemetry.go:366-388`). It types an entity by its events
row. A `link` call is therefore recorded as touching its task, not the
artifact or link row it created, and in this corpus `rel add` lists one
task, not the pair. Whether that meets "the touched entities" of section
6.1, or leaves two vocabulary values that are never emitted, is a
question for the combined FULL round (#352). It is not a defect this
check can decide.

## Not checked

- Shape-1 records and the pre-S7 data.
- `sess` beyond its source (all 659 are `env`).
- Values of any field (by design).
- Behaviour under concurrency or a journal cap. Nothing in this corpus
  exercised either.
