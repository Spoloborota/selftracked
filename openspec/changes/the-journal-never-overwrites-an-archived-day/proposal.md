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
  word in the contract (`docs/research/2026-09-14-journal-logging-problems.md:160-170`),
  and reads a damaged archive as no records at all
  (`internal/telemetry/tail.go:111-114`).

The storage sentence of §6.1 already promises what the fix delivers — one
file per UTC day, gzipped once the day closes — so Edit 1 states how the
close keeps that promise under concurrency rather than changing it. The
cap-trip sentinel record
(`docs/research/2026-09-14-journal-logging-problems.md:103-105`) is a record-shape
change and rides story S7 (options document §3.4). Existing directory modes
are left as they are (options document §3.3). The binary must still build
where advisory locks do not exist: the Windows dump-determinism job
compiles the telemetry package (options document §2.5).

## Inline delta

### Edit 1 — §6.1, the storage and fail-open sentences

Before (`docs/v0-spec.md:2725-2731`):

> **Storage** is
> `.selftracked/journal/`, gitignored (§9), one file per UTC day,
> gzipped once the day closes, capped per file, pruned by age, never
> `fsync`ed. **Fail-open is absolute**: any journal failure — read-only
> filesystem, full disk, permissions, a marshalling error — is
> swallowed, and no verb changes its exit code or its output because of
> it; health is what `telemetry status` probes for.

After:

> **Storage** is
> `.selftracked/journal/`, gitignored (§9), one file per UTC day,
> gzipped once the day closes, capped per file, pruned by age, never
> `fsync`ed. **An archived day is never overwritten**: a closing call
> first claims the day file under a new name, so an append that starts
> after the claim opens a new day file, and merges the claimed lines into
> the day's archive as one more gzip member, under a lock no verb waits
> for — a call that finds the close lock held, or a claim another call
> holds locked, leaves that close to a later call, while a claim a killed
> call left behind is merged by the next. An append takes a shared lock
> on the file it opened, retried a bounded number of times and never
> waited on, so a close never reads a file an append is still writing. Two
> residual losses are accepted: an append that cannot take its lock in
> time writes without it and can lose its line to a close in progress, and
> where advisory file locks are unavailable — a platform without them, v0
> targeting POSIX (§9), or a filesystem refusing them — the close claims
> and merges without the lock, so an append racing a close, or two calls
> closing the same day at once, can lose lines there. **Fail-open is
> absolute for the writer**: any journal failure — read-only
> filesystem, full disk, permissions, a marshalling error — is
> swallowed, and no verb changes its exit code or its output because of
> it; health is what `telemetry status` probes for. A damaged file met
> while reading is reported by `telemetry tail` alone (§6.2).

### Edit 2 — §6.2, the `telemetry` catalog row

Before (`docs/v0-spec.md:2881`):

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

Before (same row):

> `tail` prints recent records, filtered — the journal is never read whole.

After:

> `tail` prints recent records, filtered — the journal is never read
> whole — as recorded: the values other invocations typed, refused
> invocations' included, which exist nowhere else. An archive it cannot
> fully decode yields every complete record before the damage and one
> notice line on stderr, at exit 0.

### Edit 3 — §9, the ignore requirement

Before (`docs/v0-spec.md:3664-3666`):

> It covers the
> daily files, their gzipped predecessors, the prune stamp and any
> analysis database placed there.

After:

> It covers the
> daily files, their gzipped predecessors, the claim, lock and temporary
> files a close leaves behind, the prune stamp and any analysis database
> placed there.

### Edit 4 — the contract's verb list

In `internal/scaffold/templates/PROMPT.md:258`, and so in the generated
`PROMPT.md` and the golden copy under `internal/scaffold/testdata/golden/`:

Before:

>   `telemetry tail [--since REF] [--verb V] [--limit N]` · `init`.

After:

>   `telemetry tail [--since REF] [--verb V] [--limit N]` (prints other
>   invocations' typed values, refused ones included) · `init`.

### Edit 5 — the revision history

Before (`docs/v0-spec.md:1740-1741`, wrapped as in the spec):

> (`journal-wording-matches-the-writer`, §6.1, §14; epic `telemetry`) (rev
> 3.143) → this revision.

After:

> (`journal-wording-matches-the-writer`, §6.1, §14; epic `telemetry`) (rev
> 3.143) → the journal never overwrites an archived day: a close claims
> the day file by rename and merges it into the archive as a further gzip
> member under a non-waiting lock, an append meets it on a shared lock, the
> two residual losses — an append out of lock retries, a platform or
> filesystem without locks — are stated, fail-open is scoped to the
> writer, §9's ignore coverage names the claim, lock and temporary files,
> `telemetry status` gains `capped` and neither creates the
> directory under an off switch nor calls an absent one writable, and
> `telemetry tail` states that it prints other invocations' typed values
> and salvages a damaged archive with a stderr notice
> (`the-journal-never-overwrites-an-archived-day`, §6.1, §6.2, §9; story
> S6, epic `telemetry`) (rev 3.144) → this revision.

The Status line (`docs/v0-spec.md:13`) takes the same number.

### Code, no spec text

- `internal/telemetry/storage.go`: claim by rename, member merge by
  rewrite-and-rename with the claim id as the member name, non-blocking
  close lock taken only once a candidate exists, the appender's shared-lock
  handshake with a lock-free write when its retries run out, a
  modification-time grace, `anyDay` learning the claim, lock and temporary
  names, an age-based sweep of temporary files, `Probe` creating the
  directory only when enabled, a `Capped` reader, the storage comment at
  `:29-37` restated.
- A lock file pair split by build tag, as `internal/verb/readcorpus_unix.go`
  and `readcorpus_other.go` are: `flock` under `unix`; off unix every lock
  call reports the lock unavailable, and the close and the append proceed
  without it.
- `internal/telemetry/tail.go`: member-by-member salvage and the stderr
  notice (`:107-165`).
- `internal/verb/telemetry.go`: the `capped` key in both output forms.
- `internal/telemetry/record.go:33-37`: the `UnknownVerb` comment matches
  ruling J-2.
- A package-level clock seam for the four clock reads.

### Gates to re-run after applying

- `go test ./internal/scaffold/... -run TestInitGolden -update-golden`, then
  `go test ./...` and `make lint`, all exit 0.
- `GOOS=windows go build ./...` and `GOOS=linux go build ./...`, exit 0.
- New tests: a reappearing plain file for an archived day keeps every
  record; an append between claim and read is never lost while locks work;
  concurrent closers of one day leave a decodable archive holding every
  record; a claim left by a killed close is merged once; `status` reports
  `capped: true` at the cap and creates no directory under an off switch;
  `tail` salvages a truncated member and prints one stderr line at exit 0.
- `wc -c` of this file at or below 16384.

## Status

Drafted 2026-09-15; size class **full** (the applying commit touches code
and tests, `openspec/README.md`). Review tier per
`.claude/critic-lenses.md` §0: **FULL** (class = code), one critic round
over the applied change, its outcome document under `docs/research/`.
Independent verification before ratification: NOT ACCEPTABLE on the first
draft, ACCEPTABLE on the revision, its findings applied. **ACCEPTED
2026-09-15; applied** (spec 3.144) — see the applying commit. The FULL
round was held 2026-09-15: `docs/research/2026-09-15-s6-critic-round-outcome.md`.

## Ratification

Owner ruling 2026-09-15, by meaning: the proposal is ratified as drafted,
and the implementation proceeds.
