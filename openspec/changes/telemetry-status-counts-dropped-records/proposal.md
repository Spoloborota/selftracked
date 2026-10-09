# Change: telemetry status counts dropped records

Target: `docs/v0-spec.md` at revision 3.194 — §6.1, the writer's
fail-open sentence; §6.2's `telemetry` row (two spans of one table
line); the revision history. Revision bump: **the next free revision**
at application. Size class **full**. Pack of two, this one second, after
`the-journal-record-moves-to-shape-five`. Task **#486**, epic
`telemetry`, story S11.

## Rationale

The journal dropped records with no trace: in this repository's synced
checkout the pre-commit hook's records landed for 58 of 180 commits, and
`telemetry status` showed nothing but `capped`
(`docs/research/2026-10-09-482-audit-follow-up-checks.md` section 2).
The cause there, a refusal of a file with a second hard link, is gone
(`docs/research/2026-10-09-486-sync-link-guard-options.md`), but the
writer still drops a record past the cap, when its open is refused and
when a write fails, and a dropped record reads as a call that never
happened. A count makes every later analysis say whether its figures
are complete.

One line per drop, appended with `O_APPEND`, needs no lock and loses no
count to concurrent drops; the bound keeps a runaway loop from filling a
disk through the counter. A drop that happens because the directory
itself cannot be written usually cannot be counted either, which the
text states.

Code obligations: the writer appends the day to `.dropped` when the cap
is reached, the open is refused or the write is short; `telemetry
status` prints `dropped: N today, M since cleared` and `--json` carries
`dropped_today` and `dropped_total`; `clear` lists and deletes the file;
the `status` help notes name the field. Tests for each.

## Inline delta

### Edit 1 — §6.1, the writer's fail-open sentence

Before:

```
  it; health is what `telemetry status` probes for. A damaged file met
```

After:

```
  it; health is what `telemetry status` probes for. A record the writer
  could not append — past the per-file cap, refused by its open, or cut
  short by a failed write — adds one line naming its UTC day to the
  journal directory's **drop file**, appended without a lock and kept to
  1 MiB, past which further drops go uncounted, so `telemetry status` can
  count it; a failure that leaves no journal directory to hold the file
  goes uncounted, and so do the two residual losses above. A damaged file met
```

### Edit 2 — §6.2, the `telemetry` row: `status`

Before:

```
whether today's file has reached the per-file cap (`capped`), past which each record is dropped, and the share
```

After:

```
whether today's file has reached the per-file cap (`capped`), past which each record is dropped, how many records the writer dropped today and since the journal was last cleared (`dropped`, `dropped_today` and `dropped_total` under `--json`, read from §6.1's drop file), and the share
```

### Edit 3 — §6.2, the `telemetry` row: `clear`

Before:

```
`clear` deletes the journal files after naming them;
```

After:

```
`clear` deletes the journal files, the drop file among them, after naming them;
```

### Edit 4 — §1, revision history

Before:

```
(rev the next free revision) → this revision.
```

After:

```
(rev the next free revision) → `telemetry
status` counts dropped records: the writer appends a line per record it
could not append to the journal's drop file, `status` reports today's and
the total since the last `clear`
(`telemetry-status-counts-dropped-records`, §6.1, §6.2; epic
`telemetry`, story S11, task **#486**)
(rev the next free revision) → this revision.
```

## Status

Drafted 2026-10-09; size class **full**; review tier **FULL** by
`.claude/critic-lenses.md` section 0 (code), replaced on the owner's
word of 2026-10-09 by two independent verifiers under the main loop's
adjudication; outcome in
`docs/research/2026-10-09-483-verifier-review-outcome.md` (both
ACCEPTABLE, nine minor findings, eight applied, one answered).
Pack order: 2 of 2; Edit 4's Before is the history line pack member 1
leaves. Accepted 2026-10-09 on the ratification below;
applied as revision 3.196 by the commit that carries the pack and its
code.

## Ratification

Owner ruling, 2026-10-09, by meaning: cure the journal's record loss
(#486) by all three options, (a) among them — count the records the
writer refuses and report them in `telemetry status`. Owner's word,
2026-10-09, by meaning: work autonomously and replace full critic rounds
with a couple of independent verifiers. Beyond the ruling, this text
decides: the drop file's format (one line per day of drop) and its 1 MiB
bound; the count covers every drop the writer observes at append time,
not only the refusal that caused #486, while §6.1's two residual losses
stay uncounted; `clear` resets it.
