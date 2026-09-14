# Invocation journal: problems found, and the work they suggest

Date: 2026-09-14. Epic **telemetry**. Scope: a problem hunt over the
invocation journal after its first analysis
(`docs/research/2026-09-14-journal-first-analysis.md`). Four read-only
research passes ran in parallel — storage mechanics, record content,
privacy and exposure, external practice — with experiments only in
throwaway trackers outside this repository. Their load-bearing claims were
then re-derived independently: two by the real `strk` binary in a fresh
tracker, the rest by a fresh-context verifier against the code and the
journal. Counts over this repository's journal are as of 2026-09-14,
1,141 records.

Already known and not repeated here: tasks #315, #316 and #321-#325, and
the rows of critic round R3 (`docs/research/2026-09-14-r3-critic-round-outcome.md`).

## 1. Conclusions

1. **The journal can lose a whole archived day, and this is reproduced.**
   It is the one finding that loses more than a single record.
2. **Loss is invisible.** Neither a dropped record nor a lost day leaves a
   trace, and `telemetry status` reports `writable: true` while records
   are being dropped.
3. **The record shape is not yet fit for repeated analysis.** Beyond #321
   and #322 it carries no version of its own, no read/write marker, and
   untyped touched ids. Each shape change costs every later loader a
   special case, so the changes are cheaper landed together.
4. **Privacy findings are real but small.** Most free text in the journal
   is already readable through the tracker's own read verbs.
5. **The concurrency model holds where it matters most.** Concurrent
   appends do not interleave.

## 2. Storage integrity

### 2.1 A reappearing plain file overwrites the day's archive — confirmed

`gzipDay` opens the archive with `O_TRUNC`
(`internal/telemetry/storage.go:169`) and never checks whether an archive
for that day already exists. When a plain file for an already-archived day
appears again, the next invocation compresses it over the archive.

**Reproduced with the real binary** in a fresh tracker:

- the archive of the previous UTC day held 2 records;
- a plain file for the same day was added, holding 1 line;
- one `strk list` ran;
- the archive then held exactly 1 line, the late one. Both archived
  records were gone, with no message.

**Two ways a plain file reappears:**

- **Concurrent invocations across midnight UTC.** `write` takes `now`
  (`storage.go:77`), then runs `closeFinishedDays` and `prune`
  (`:78-79`) — directory reads, compressions, removals — and only then
  appends (`:84`). A second process whose clock already reads the next
  day can archive and remove the first process's day file inside that
  window. The first process's append then recreates the plain file with
  `O_CREATE` (`:122`), and the next invocation overwrites the archive.
- **The clock stepping back** onto a date that is already archived inside
  the retention window.

**Two smaller losses share the same unlocked sequence:**

- **One line lost.** An append that lands between `gzipDay`'s read
  (`:164`) and its removal of the source (`:182`) is in neither file.
  Reproduced by a harness mirroring those functions.
- **A corrupt archive.** Two closers whose reads differ write the same
  `O_TRUNC` archive concurrently. The interleaving mechanism is
  reproduced; a corrupt archive then reads as "no records", because
  `tail`'s reader swallows the gzip error.

The storage comment's claim that day-named files "cannot" race a
concurrent appender (`storage.go:35-37`) holds for rename-based rotation,
not for this read-compress-remove sequence.

**Likelihood.** It needs concurrent invocations at midnight UTC or a
backward clock step. This is rare, but git hooks run several verbs per
commit and agents run in parallel, so it is not hypothetical.

**Fix shape (code only, no spec text changes):**

- compress to a temporary name and rename it into place;
- when an archive already exists, append a new gzip member instead of
  truncating — Go's gzip reader reads multistream files by default;
- optionally, skip a source modified within the last few seconds.

Code, so tier FULL with a critic round.

### 2.2 The cap drops records silently, and status says the writer is healthy — confirmed

Past the 8 MiB per-file cap the record is dropped with no trace
(`storage.go:81-83`, by design). `Probe`, which answers `telemetry status`'s
`writable`, does a zero-length write (`storage.go:252`) and never consults
the cap.

Reproduced with the real binary: today's file set to exactly 8,388,608
bytes, `telemetry status --json` printed `"writable":true`, and a following
`strk list` left the file size unchanged.

External practice leaves a trace instead: journald logs a "Suppressed N
messages" line after rate limiting.

**Fix shape:** `status` also reports the cap condition, and one sentinel
record is written the first time the cap trips on a day. A new status
field is an output-shape change, so it needs a light amendment.

### 2.3 Checked and not defects

- **Concurrent appends do not interleave.** 60 concurrent `strk`
  processes and 40 goroutines writing 70 KB lines produced no broken line
  on APFS. The one external claim of a 256-byte ceiling on macOS is a
  contested blog comment.
- **A future-dated day file** is never compressed or pruned early. It is
  inert rather than lossy.
- **Cap overshoot.** The cap is a check-then-append, so concurrent writers
  overshoot it by tens of bytes. The bound still holds in practice.
- **Housekeeping on every call.** `closeFinishedDays` reads the directory
  on every invocation (`storage.go:146`), bounded by retention at about
  180 entries.
- **The prune stamp** is written before the removals, a documented
  trade-off (`storage.go:185-189`): a crash mid-prune delays the rest by
  at most one day.
- **Compression backlog.** Compression of accumulated days runs on the
  calling verb, bounded by the number of idle days since the last call.

## 3. Record content

1. **No version of the record shape.** No record carries a shape version;
   `state.schema_version` is the tracker database's. The loader design
   wanted one (`docs/research/2026-09-03-journal-schema-and-loader.md:471`).
   The shape already changed once on 2026-09-07 and will change again with
   #321 and #322.
2. **No read/write marker.** Every signature that needs "was this a write"
   derives it from the read-verb list in `.claude/rules/selftracked.md`,
   a second hand-kept home of a fact the code knows. Most verbs pass
   through `Write` or `Read` (`internal/verb/pipeline.go:155`, `:314`),
   but `load` mutates the database through neither
   (`internal/load/verb.go:100-148`), so the marker is not free to thread.
3. **Touched ids carry no type.** They come from five producers:
   - tasks, `#NN`;
   - epics and stories, `epic:SLUG` and `epic:SLUG/SID`;
   - path-dictionary tokens, with no prefix (`internal/verb/dict.go:174-178`);
   - config keys, with no prefix (`internal/verb/dict.go:806`);
   - the literal `skip-pending` (`internal/verb/gate.go:28`).

   Epic slugs have no shape check, so a config key and a slug can be
   string-identical.
4. **Row counts.** `result.rows` is set by four list-shaped verbs only. It
   is probably deliberate, and not counted as a defect.

Checked and not defects:

- the absence of a divergence field (§6.1 excludes it);
- the panic-to-ERROR path (wired, currently unreachable);
- the gate-skip bypass (recorded, through `touched`);
- flags recorded as typed.

## 4. Privacy and hygiene

1. **Free text exposed through `telemetry tail`.** The journal holds 101
   free-text flag values, 29,128 bytes, the largest 1,431 bytes.
   - 94 of them (27,737 bytes) come from successful invocations whose
     values are already stored in the tracker and printed by `show` and
     `worklog log` (`internal/verb/tasks.go:216`, `:382`,
     `internal/verb/worklog.go:72`).
   - Only 7 values (1,391 bytes), from refused invocations, exist in the
     journal alone.
   - `telemetry tail` is listed in the contract's verb catalog with no
     caveat (`PROMPT.md:258`), so an agent can read them. The incremental
     exposure is small.
2. **No per-value bound.** There is none on recorded flags, positionals or
   argv. The only clip is used for refusal-message text
   (`internal/cli/dispatch.go:23-33`), and the tracker's text door checks
   encoding and control characters but not length
   (`internal/verb/pipeline.go:580-599`). A refused invocation with a huge
   value is recorded whole.
3. **A stale comment.** The `UnknownVerb` comment says the mistyped token
   is not recorded (`internal/telemetry/record.go:33-37`), while the code
   records argv for exactly that case (`record.go:227-239`, ruling J-2).
4. **Existing wider directory modes are kept.** `MkdirAll` never tightens
   an existing directory, for the journal and for `.selftracked/` itself
   (`internal/scaffold/scaffold.go:198`). Files stay 0600. It needs a
   directory already made wider by hand.
5. **Off still creates the directory.** `telemetry status` under an off
   switch creates the journal directory through `Probe`
   (`storage.go:241-243`); no content is written.

A journal inside a checkout that a file-sync client watches inherits that
client's behaviour. This is a property of where a checkout lives, outside
the product.

## 5. Options for further work

| Option | Contents | Weight | Recommendation |
|---|---|---|---|
| A. Storage integrity pack | §2.1 atomic archive and multistream merge, §2.2 cap signal in `status`, and the small hygiene items §4.3-§4.5 in the same code change | code plus one light amendment for the status field; one FULL critic round | **first** — the only data-loss class |
| B. Record shape v2 | a shape version field, the caller marker (#321), the help marker (#322), a read/write marker including `load`, typed or prefixed touched ids, a bound on recorded values of refused invocations | one full amendment to §6.1, one code change, one FULL critic round | **second**, before the next analysis, so the shape changes once |
| C. Contract caveat | one line at `telemetry tail` in the contract saying it prints other invocations' raw values | light amendment | ride with A or B |
| D. Defer | keep the journal as is; the loss needs midnight concurrency or a clock step | none | not recommended for A; acceptable for B until the next analysis is due |

A and B are independent. Both touch the §6.1 journal text and the
`internal/telemetry` package, so running them one after the other avoids
a merge between two amendments.
