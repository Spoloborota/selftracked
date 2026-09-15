# Options: journal storage integrity (story S6 of epic telemetry)

Date: 2026-09-15. Epic **telemetry**, story S6. Scope: options research for
option A of `docs/research/2026-09-14-journal-logging-problems.md` §5, with
option C riding, as ruled on task #326. Read-only against this repository;
every experiment ran in a throwaway directory outside it, against copies of
the storage functions at HEAD `d1728cd`. The numbers are from macOS (APFS,
10 cores, Go 1.26.6) unless marked otherwise. Each fork below states the
option taken and why the others fall away; none survived to the owner.

## 1. Conclusions

1. **The archive can be made loss-free without changing the spec's storage
   sentence.** Claim the day file by rename, merge it into the day's archive
   as an additional gzip member under a non-blocking close lock, and let the
   appender and the closer meet on a shared lock (§2). In stress runs at a
   simulated day boundary it lost and duplicated nothing, where the current
   code lost 260,460 of 264,997 records.
2. **A time grace alone does not close the one-line loss**; the appender
   handshake does (§2.3).
3. **The cap becomes visible as a new `capped` field of `telemetry status`**;
   `writable` keeps its meaning (§3.1).
4. **`status` under an off switch stops creating the journal directory**
   (§3.2).
5. **Existing directory modes are left as they are** — a deliberate
   narrowing of S6's title (§3.3).
6. **The cap-trip sentinel record moves to story S7**, because the spec
   defines a record as one per invocation (§3.4).

## 2. Loss-free archiving

### 2.1 Baseline, reproduced

The causal chain of `docs/research/2026-09-14-journal-logging-problems.md:52-70`
holds. A harness copied `closeFinishedDays` and `gzipDay`
(`internal/telemetry/storage.go:137-183`) and the append
(`storage.go:121-128`), with an injected clock whose `now` is taken before
housekeeping, as `storage.go:77-84` does.

| Run | Written | Readable | Lost | Undecodable archives |
|---|---|---|---|---|
| 32 goroutines, simulated day 200 ms, clock skew 20 ms | 264,997 | 4,537 | 260,460 | 7 |
| same, no skew | 261,678 | 219,172 | 42,506 | 8 |
| 16 spawners, one OS process per invocation | 18,103 | 45 | 18,058 | — |

Stress rates at a boundary are several orders of magnitude above real ones:
the counts prove that a loss exists or is absent, not how often it happens.
Deterministic interleavings reproduce each defect alone: a reappearing
plain file (1 of 3 records readable), an append between read and removal
(1 of 2), two concurrent truncating closers (2 of 5).

### 2.2 Options

| Option | Whole-day loss | One-line loss | Corrupt archive | Spec storage sentence | Size |
|---|---|---|---|---|---|
| **O1** claim by rename, merge as a new gzip member by rewrite-and-rename, non-blocking close lock, appender handshake, time grace | none (0 of 151,478; 0 of 17,065 in process mode) | none | none (0 undecodable in every run) | stays true | ~150 lines |
| O1 without the close lock | 774 of 222,353 lost | reduced | none | stays true | ~140 |
| O2 a new uniquely named archive per close, never merged | none | none with the handshake | none | becomes false (`docs/v0-spec.md:2726-2727`); four readers change name parsing (`storage.go:205`, `:280`; `tail.go:88`, `:94-95`) | ~160 |
| O3 append a whole gzip member into the archive with `O_APPEND` | none, but at-least-once: 2 duplicates after a kill in a single scenario | only with the handshake | remains: a torn member reads as 0 of 4 records under today's reader | stays true | ~140, deduplication unsolved |
| An `O_EXCL` lock file with stale takeover | — | — | — | — | rejected: two takers both held it |

**O1 is taken.** O2 is equally loss-free but falsifies the storage sentence
and every reader of day names, for the benefit of never rewriting an
archive — a rewrite that happens only when a day already archived receives
a late file, and costs at most one 8 MiB archive. O3 duplicates records
after a crash and needs a tolerant reader. The lock-file takeover is
unsafe. Go's gzip reader reads multi-member files by default, so today's
`tail` reads an O1 archive unchanged; the two-member scenarios confirmed it.

### 2.3 The one-line loss needs the handshake

An appender that opened the day file before the claim and writes after the
closer read it puts its line into the claimed file, which the closer then
removes — the gap between two adjacent calls, `storage.go:122` and `:126`.

- **Without a handshake** O1 lost 6 of 287,016 records unamplified and
  2,910-4,432 with a 2 ms stall injected.
- **A time grace does not help**: a descriptor that has not yet written does
  not move the file's modification time, so a claim with a one-hour-old
  mtime still lost 1 of 2 lines in the deterministic scenario.
- **The handshake closes it.** The appender takes a shared non-blocking lock
  on the file it opened and checks that it is still the file at the day's
  name; the closer takes an exclusive non-blocking lock on the claim before
  reading it and leaves it for a later call when refused. The kernel
  releases both locks when a process dies. With the handshake and a grace
  together: 0 lost, 0 dropped.
- **Refinement taken**: when the appender's retries run out it writes
  without the lock instead of dropping the record.

### 2.4 Cost and failure behaviour

- **Hot path.** 180 archives present, per invocation: current 91.7 µs, O1
  with the lock 120.9 µs; the append alone 17.0-19.0 µs with or without the
  handshake. Taking the close lock only after the directory read found a
  candidate adds nothing when there is nothing to close (not measured in
  that order). Single runs.
- **A process killed mid-close** leaves a claim file, which the next close
  merges; a claim whose member is already in the archive (the member's
  gzip header name is the claim id) is removed without a duplicate. A kill
  after writing the temporary archive leaves a temporary file, which needs
  an age-based sweep.
- **New names in the directory**: the close lock, claim files and temporary
  archives. `anyDay` (`storage.go:227-233`) must learn them, so that `prune`
  ages them out and `telemetry clear` lists them.
- **Where locking is unavailable** (`ENOTSUP`, `ENOLCK`, or a platform
  without advisory locks) the appender writes without it and the closer
  claims and merges without it (§2.5, W3): no archive is overwritten, and
  an append racing a close, or two calls closing the same day at once, can
  lose lines.
- **An append out of lock retries** writes without the lock and can lose
  its line to a close in progress — the residual measured in §2.3 without
  the handshake.
- **A corrupt archive** today reads as zero records (`tail.go:111-114`).
  O1 no longer produces one; power loss without `fsync` still can. `tail`
  salvages every complete line before the damage and prints one notice line
  on stderr at exit 0 — the advisory-line precedent of
  `docs/v0-spec.md:3007` and `:3568`.

### 2.5 Windows

The telemetry package must compile on Windows: the dump-determinism job
runs on a Windows runner (`.github/workflows/ci.yml:77`), and its packages
depend on `internal/telemetry` (`GOOS=windows go list -deps` over them).
Advisory locks have no importable portable standard-library call — the
toolchain's own is internal to `cmd/go` — and `golang.org/x/sys` is only an
indirect dependency (`go.mod:224`). v0 targets POSIX
(`docs/v0-spec.md:3925-3927`).

- W1, `LockFileEx` through `golang.org/x/sys/windows`: a new direct
  dependency for a platform v0 does not target.
- W2, never close a day without locks: days stay plain, which contradicts
  "gzipped once the day closes" (`docs/v0-spec.md:2725-2727`).
- **W3, close without the lock**: the claim and the merge still run, so
  the whole-day overwrite is gone; only two calls closing the same day at
  once can lose lines. It matches the repository's one platform split,
  which keeps the outcome with a plain call off unix
  (`internal/verb/readcorpus_other.go:8-10`). **Taken**, for any platform
  or filesystem that refuses the lock, stated as a limitation in §6.1.
  A rename of a file another process holds open may fail on Windows; the
  close then leaves the day for a later call.

### 2.6 Not verified

Linux filesystems, network filesystems and file-sync folders (flock
semantics, rename over an open file); real-world loss rates; power-loss
behaviour of rename-published archives; `telemetry clear` racing a closer
(a claim renamed after `clear` listed the directory survives it, by
reasoning only).

## 3. The other items of option A

### 3.1 Cap visibility

`Probe` never consults the cap (`storage.go:241-261`); the status document
is a map literal (`internal/verb/telemetry.go:110-115`).

- **(a) A new boolean `capped`**: today's file has reached the per-file cap,
  so a record written now is dropped. One extra `stat`. **Taken.**
- (b) `writable: false` when capped contradicts the definition of `writable`
  at `docs/v0-spec.md:2881` — a broken directory, not a full file.
- (c) A per-day drop counter in a side file: three more readers learn a new
  name (`anyDay`, `DataFiles`, `prune`), for a count nobody reads without
  `status` either. No option makes a drop visible at the moment it happens,
  because fail-open forbids any output change (`docs/v0-spec.md:2728-2731`).

### 3.2 `status` under an off switch

`Probe`'s `MkdirAll` (`storage.go:242`) runs whatever the switch
(`internal/verb/telemetry.go:106-108`). The directory already exists in the
`off` marker's case (`internal/telemetry/switches.go:62-71`), so `status`
creates it only for a fresh tracker switched off by the environment.

- (a) Skip the probe when disabled: `writable` becomes false for every
  disabled reason, losing a real answer in the common case.
- **(b) Inside `Probe`, create the directory only when enabled; when disabled
  and the directory is absent, answer not writable without creating it.**
  **Taken.**

### 3.3 Directory modes

`MkdirAll` never tightens an existing directory. Every journal file is
opened with mode 0600 whatever the directory's mode, so a widened directory
exposes file names — activity dates — never content. Tightening on each
call adds a system call to every invocation and silently overrides a mode
someone widened on purpose, which fail-open cannot report. **Left as is**,
with the file-mode guarantee stated in the storage comment. This narrows the
wording of S6's title ("tightening existing directory modes"); the finding
that motivated it is covered by the file modes. The tracker database file
itself is created with no explicit mode and lands at 0644 under a default
umask; that is task #329, outside this story.

### 3.4 The cap-trip sentinel

A sentinel record describes the writer's condition rather than one
invocation, while §6.1 defines the journal as one record per invocation
(`docs/v0-spec.md:2698-2700`). Adding it is a record-shape change, which
story S7 makes once for all shape changes. **Moved to S7.**

### 3.5 Hygiene and the contract caveat

- **The stale comment** at `internal/telemetry/record.go:33-37` says the
  mistyped token is not recorded; `record.go:227-239` records `argv` in that
  case (ruling J-2, `docs/research/2026-09-03-journal-schema-and-loader.md:844-854`).
  Corrected. That ruling also proposed clipping `argv`, which the code does
  not do (`internal/cli/dispatch.go:65`) and §6.1 does not require
  (`docs/v0-spec.md:2707`): task #328, input to S7.
- **The storage comment** at `storage.go:35-37` holds for rename-based
  rotation only; reworded with the claim design.
- **Clock seam**: one package-level `now` variable replaces the four direct
  clock reads (`storage.go:77`, `:245`, `record.go:110`, `detect.go:113`).
  No test in the package runs in parallel.
- **Option C**: `telemetry tail` gains an inline clause in the contract's
  verb list (`internal/scaffold/templates/PROMPT.md:258` and its two copies)
  and a sentence in the §6.2 catalog row, saying it prints other
  invocations' typed values, refused ones included. An inline clause rather
  than a paragraph follows the precedent at `docs/v0-spec.md:1544-1546`.
