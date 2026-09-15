# Change: the journal never overwrites an archived day

## Rationale

Story S6 of epic `telemetry` (task #326, owner ruling 2026-09-15: option A
of `docs/research/2026-09-14-journal-logging-problems.md` §5, with option C
riding). The options and their measurements are
`docs/research/2026-09-15-journal-storage-integrity-options.md`.

- **An archived day can be lost whole.** Closing a day truncates its
  archive unconditionally (`internal/telemetry/storage.go:169`); a plain
  file that reappears for an archived day — concurrent invocations across
  UTC midnight, or a backward clock step — overwrites it. Reproduced with
  the real binary (`docs/research/2026-09-14-journal-logging-problems.md:42-48`)
  and in stress runs (options document §2.1). The same unlocked sequence
  loses single lines and corrupts archives (`:62-70`).
- **The cap is silent.** Past the per-file cap every record is dropped,
  while `telemetry status` answers `writable: true`
  (`docs/research/2026-09-14-journal-logging-problems.md:89-98`).
- **`status` creates the journal directory under an off switch**
  (`storage.go:242`; options document §3.2).
- **`telemetry tail` prints other invocations' typed values** without a
  word in the contract (`docs/research/2026-09-14-journal-logging-problems.md:160-170`).

The storage sentence of §6.1 already promises what the fix delivers — one
file per UTC day, gzipped once the day closes — so Edit 1 states how the
close keeps that promise under concurrency rather than changing it. The
cap-trip sentinel record of the same document (`:103-105`) is a record-shape
change and rides story S7 (options document §3.4). Existing directory modes
are left as they are (options document §3.3).

## Inline delta

### Edit 1 — §6.1, the storage sentence

Before:

> **Storage** is
> `.selftracked/journal/`, gitignored (§9), one file per UTC day,
> gzipped once the day closes, capped per file, pruned by age, never
> `fsync`ed.

After:

> **Storage** is
> `.selftracked/journal/`, gitignored (§9), one file per UTC day,
> gzipped once the day closes, capped per file, pruned by age, never
> `fsync`ed. **An archived day is never overwritten**: a closing call
> first claims the day file under a new name, so an append that arrives
> late starts a new day file rather than landing in a file being
> compressed, and merges the claimed lines into the day's archive as one
> more gzip member, under a lock no verb ever waits for — a call that
> finds the lock or a claim taken leaves the close to a later call. A
> reader of an archive decodes every member.

### Edit 2 — §6.2, the `telemetry` catalog row

Before:

> `status` reports whether the writer is enabled, what disabled it
> (`DO_NOT_TRACK`, `STRK_NO_JOURNAL`, `off`) and whether the directory is
> writable — probed by a zero-length append at the moment of asking, since
> a broken writer cannot report its own breakage;

After:

> `status` reports whether the writer is enabled, what disabled it
> (`DO_NOT_TRACK`, `STRK_NO_JOURNAL`, `off`), whether the directory is
> writable — probed by a zero-length append at the moment of asking, since
> a broken writer cannot report its own breakage — and whether today's
> file has reached the per-file cap (`capped`), past which each record is
> dropped; under an off switch it never creates the journal directory, and
> a directory that does not exist reads as not writable;

Before:

> `tail` prints recent records, filtered — the journal is never read whole.

After:

> `tail` prints recent records, filtered — the journal is never read
> whole — as recorded: the values other invocations typed, refused
> invocations' included, which exist nowhere else. An archive it cannot
> fully decode yields every complete record before the damage and one
> notice line on stderr, at exit 0.

### Edit 3 — §9, the ignore requirement

Before:

> It covers the
> daily files, their gzipped predecessors, the prune stamp and any
> analysis database placed there.

After:

> It covers the
> daily files, their gzipped predecessors, the claim, lock and temporary
> files a close leaves behind, the prune stamp and any analysis database
> placed there.

### Edit 4 — the contract's verb list

In `internal/scaffold/templates/PROMPT.md`, and so in the generated
`PROMPT.md` and the golden copy under `internal/scaffold/testdata/golden/`:

Before:

>   `telemetry tail [--since REF] [--verb V] [--limit N]` · `init`.

After:

>   `telemetry tail [--since REF] [--verb V] [--limit N]` (prints other
>   invocations' typed values, refused ones included) · `init`.

### Edit 5 — platforms without advisory file locks

Appended to Edit 1's new sentences:

> Where advisory file locks are unavailable — a platform without them, v0
> targeting POSIX (§9), or a filesystem refusing them — the close claims
> and merges without the lock, so two calls closing the same day at once
> can still lose lines there.

### Edit 6 — the revision history

Appended after the entry ending `(rev 3.143) → this revision.`, which
becomes `(rev 3.143) →`:

> the journal never overwrites an archived day: a close claims the day
> file by rename and merges it into the archive as a further gzip member
> under a non-waiting lock, `telemetry status` gains `capped` and stops
> creating the directory under an off switch, and `telemetry tail` states
> that it prints other invocations' typed values
> (`the-journal-never-overwrites-an-archived-day`, §6.1, §6.2, §9; story
> S6, epic `telemetry`) (rev <the next free revision>) → this revision.

The Status line takes the same number.

### Code, no spec text

- `internal/telemetry/storage.go`: claim by rename, member merge by
  rewrite-and-rename, non-blocking close lock taken only once a candidate
  exists, the appender's shared-lock handshake with a lock-free write when
  its retries run out, a modification-time grace, `anyDay` learning the
  claim, lock and temporary names, an age-based sweep of temporary files,
  `Probe` creating the directory only when enabled, a `Capped` reader, the
  storage comment at `:29-37` restated.
- `internal/telemetry/tail.go`: member-by-member salvage and the stderr
  notice (`:107-165`).
- `internal/verb/telemetry.go`: the `capped` key in both output forms.
- `internal/telemetry/record.go:33-37`: the `UnknownVerb` comment matches
  ruling J-2.
- A package-level clock seam for the four clock reads.

### Gates to re-run after applying

- `go test ./internal/scaffold/... -run TestInitGolden -update-golden`, then
  `go test ./...` and `make lint`, all exit 0.
- New tests: a reappearing plain file for an archived day keeps every
  record; an append between claim and read is never lost; concurrent
  closers of one day leave a decodable archive holding every record; a
  claim left by a killed close is merged once; `status` reports
  `capped: true` at the cap and creates no directory under an off switch;
  `tail` salvages a truncated member.
- `wc -c` of this file at or below 16384.

## Status

Drafted 2026-09-15; size class **full** (the applying commit touches code
and tests, `openspec/README.md`). Review tier per
`.claude/critic-lenses.md` §0: **FULL** (class = code), one critic round
over the applied change, its outcome document under `docs/research/`.

## Ratification

Pending.
