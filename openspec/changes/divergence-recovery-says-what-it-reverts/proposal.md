# Change: the divergence recovery says what it reverts

Target: `docs/v0-spec.md` at revision 3.200 — §8.3 (what `load --force`
announces), §8.4 (the database-side recovery, and the scaffolded
pre-commit hook's refusal text) and the revision history. Revision bump:
**3.201**. Size class **full**. Task **#414** (its option C), epic
`plugin-implementation`, story S5.

## Rationale

`docs/research/2026-10-02-adoption-friction-group-a-git-and-team.md`,
finding 2 (lines 74-133). After a teammate's write arrived by `git
pull`, the "local database is the good side" recovery (`strk dump`,
`strk state`, commit) succeeded and reverted the teammate's task to
OPEN, `verify` green: "it discards nothing" is true of the database and
false of the tracked dump. And `load --force` announced
`discarding local database: 8 task(s), 0 epic(s), 10 event(s)` —
totals, which cannot tell the operator which way to choose, since the
rule that selects is "the good side is the one holding work that exists
nowhere else" (§8.4).

Option C corrects the sentence and makes the announcement name the
delta: the rows the local database holds that the database replacing it
does not hold as they stand. Both are compared as their dump
serializations — one line per row, one writer — so a row changed
locally counts too, and a database the dump holds row for row says it
discards nothing the dump lacks. Options A and B of the same finding
(hooks that load when it is provably safe, and a decisive refusal) are
separate changes.

Code obligations: `load --force` prints `discarding N local row(s) the
tracked dump lacks or holds differently: <table> <n>, …` in the dump's
table order, or `discarding nothing the tracked dump lacks: every local
row is in it`; the two wreckage lines stay. The divergence refusal, the
scaffolded pre-commit hook and the agent contract's recipe say the
database-side recovery keeps the database and reverts any rows the pull
brought. Tests for both announcements and for the wording.

## Inline delta

### Edit 1 — §8.3, what the announcement names

Before:

```
been made**. A dump that parses and then fails a build-stage gate refuses in
```

After:

```
been made**. The announcement names what only the local database holds
(amendment `divergence-recovery-says-what-it-reverts`): the rows its
dump serialization carries that the incoming database's does not, line
for line, counted per table in the dump's table order — or that there
are none. Totals would not say which side holds work that exists
nowhere else, which is the test §8.4 selects a recovery by. A dump that
parses and then fails a build-stage gate refuses in
```

### Edit 2 — §8.4, the database-side recovery

Before:

```
  writes that never reached git — the recovery discards nothing and
  re-derives the dump from the database: `strk dump`, then
```

After:

```
  writes that never reached git — the recovery keeps the database and
  re-derives the dump from it, reverting any rows a pull brought into
  the dump (git history still holds them): `strk dump`, then
```

### Edit 3 — §8.4, the pre-commit hook's refusal text

Before:

```
if the local database is the good side run 'strk dump' (it discards nothing), then 'strk verify'
```

After:

```
if the local database is the good side run 'strk dump' (it keeps the database and reverts any rows the pull brought), then 'strk verify'
```

### Edit 4 — §1, revision history

Before:

```
(rev 3.200) → this revision.
```

After:

```
(rev 3.200) → the divergence
recovery says what it reverts: the database-side recovery keeps the
database and reverts any rows a pull brought, and `load --force`
announces the local rows the tracked dump lacks, per table, instead of
totals (`divergence-recovery-says-what-it-reverts`, §8.3, §8.4; epic
`plugin-implementation`, story S5, task **#414**)
(rev 3.201) → this revision.
```

## Status

Accepted; applied. Drafted 2026-10-09; size class **full**; review tier
by `.claude/critic-lenses.md` section 0 (code), replaced on the owner's
word of 2026-10-09 by independent verifiers under the main loop's
adjudication; outcome in the dated document the applying commit names.

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 2 accepted as recommended
— option C in every case, then A plus B (#414). Owner's word,
2026-10-09, by meaning: work autonomously and replace full critic rounds
with independent verifiers. Beyond the ruling, this text decides: the
delta is computed over the two dump serializations, a locally changed
row counting as one the dump lacks; the announcement's wording.
