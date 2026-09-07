# Journal writer: outcome of telemetry story S2

Date: 2026-09-07. Filed on epic **telemetry** story **S2** ("the invocation
journal writer, dispatcher frame and `telemetry` verb family"), covering
tasks **#252**, **#253** and **#254**, the story implementing amendment
`the-binary-keeps-a-journal-of-every-invocation` (S1, spec rev 3.140, §6.1).
Method: read-only — `git show --stat` on the two implementing commits, the
added packages for `file:line` cites, and the light wording proposal
following the 2026-09-07 verification. No `sqlite3`, no hand-edit of the
dump or `STATE.md`, no tracker write verb.

## 1. Scope

Commit `f45ee22` lands the story; commit `f58d9fc` fixes two verification
findings on top of it.

- **Writer package** `internal/telemetry` (`record.go`, `detect.go`,
  `storage.go`, `switches.go`, `tail.go`, `publish.go`): the seven-group
  JSON record, caller/session detectors, day-file storage with gzip close
  and retention prune, the three off-switches, and a tail reader opening
  day files newest-first, stopping once enough records match.
- **Dispatcher frame** `internal/cli/dispatch.go:44-85` `Run`: a
  `defer`/`recover` mapping a panic to an infrastructure exit and writing
  the journal record after the outcome is known, so a panicked invocation
  journals like any other exit.
- **Six telemetry subverbs** in `internal/verb/telemetry.go` (`status`,
  `on`, `off`, `path`, `clear`, `tail`), registered in `Verbs()`
  (`internal/verb/tasks.go`).
- **Two env switches and the persisted marker**: `DO_NOT_TRACK`,
  `STRK_NO_JOURNAL` (`detect.go:16-24`), and the `.selftracked/journal/
  off` marker file (`switches.go`), OR'd and disable-only.
- **Read-without-create identity accessor** `instance.DigestIfSalted`
  (`internal/instance/instance.go:74-97`): Digest's read-only variant,
  `ok=false` with nothing written when no salt exists yet.
- **Tests**: `internal/telemetry/telemetry_test.go` (shape, level rule,
  switches, fail-open, day close/cap/prune, salt/path absence),
  `internal/cli/journal_test.go` (panic-to-ERROR, byte-identical exit/
  stdout healthy vs. broken), `internal/verb/telemetry_test.go` and
  `rows_test.go` (subverb behavior, events-count invariance, `result.rows`
  population).

## 2. Decisions taken inside the spec

Rulings E.1-E.9 from the story's implementation brief, restated: **E.1** `STRK_NO_JOURNAL`, matching the spec text and the #259 naming
precedent, not `STRK_TELEMETRY_DISABLED`. **E.2** the record is built and
written inside `cli.Run`, the single dispatcher — the only frame seeing
every invocation's final outcome; `main.go` needed no change. **E.3** the
persisted off-switch is a marker file inside the journal directory, so the
existing `/.selftracked/journal/` ignore pattern already covers it with no
spec change; `clear` deletes data files only, never the marker. **E.4** an
8 MiB per-file hard cap (`fileCapBytes`, `storage.go:44-47`) past which a
record is silently dropped for that day, 180-day retention
(`retentionDays`, `storage.go:49-50`), pruned at most once per UTC day
behind a `.pruned` stamp written before the removals. **E.5** a day closes
lazily on each write: any `.jsonl` dated before today's UTC date is
gzipped and the plain file removed, best-effort and fail-open
(`closeFinishedDays`, `storage.go:137-156`). **E.6** caller precedence is
`STRK_CALLER=hook` → `hook`, else `CLAUDECODE` non-empty → `claude`, else
`os.Stdout` a character device → `tty`, else `other` (`detect.go:62-88`),
stdlib-only. **E.7** the env allowlist is closed, presence-only, never a
value: `DO_NOT_TRACK`, `STRK_NO_JOURNAL`, `STRK_CALLER`, `STRK_SKIP`,
`CLAUDECODE`, `CLAUDE_CODE_SESSION_ID`, `CI` (`detect.go:16-24,44-50`).
**E.8** `cli.Env` gained a carrier the verbs fill: `Rows` (-1 = absent),
`Touched []string`, and a `*StateSnapshot` published by the pipeline from
the connection it already holds, absent when none was opened
(`internal/telemetry/publish.go`). **E.9** the writer lives in new package
`internal/telemetry`; the verb file is `internal/verb/telemetry.go`,
registered in `Verbs()`.

Two decisions beyond the lettered rulings: the **session key** is a
12-hex SHA-256 digest of `CLAUDE_CODE_SESSION_ID`, not the value itself
(`detect.go:96-101,119-126`), since §14 forbids an env value in a record;
the **panic frame** prints the JSON envelope then the stack to stderr, but
the record keeps only the panic value behind a `panic: <value>` marker,
never the stack, since a stack trace carries absolute paths §14 forbids
(`internal/cli/dispatch.go:50-61`).

## 3. Verification 2026-09-07

Independent re-derivation on scratch trackers: **privacy** — records read
back carry no absolute working-directory path, no salt content, no env
value; **levels** — exit 0 → INFO, exit 1 → WARN, exit 2/`usage` → WARN,
any other exit 2 including a panic → ERROR (`record.go:149-151`);
**switches** — `DO_NOT_TRACK`, `STRK_NO_JOURNAL`, and the `off` marker
each independently suppress writing, in the stated precedence, none
force-overridable; **fail-open** — a read-only journal directory and an
absent `.selftracked/` both leave the writer silent, no panic, no change
to the verb's exit code or stdout; **read-without-create** —
`DigestIfSalted` returns `ok=false` without creating the salt on a fresh
tracker, matches `Digest` once salted; **storage** — day-file naming, the
8 MiB cap, gzip-on-close and the 180-day/once-per-day prune behave as
specified; **read-only subverbs** — none of the six `telemetry` subs
changes the `events` row count or opens the database.

Five findings and their disposition:

**V-1** (stale fabricated) — `state.stale` was written as `0` on every
non-`prime` invocation instead of omitted; fixed in `f58d9fc` by making
`StateSnapshot.Stale` a `*int`, present only when `prime` measured it
(`record.go`, `internal/verb/prime.go`). **V-2** (rows never populated) —
`result.rows` was never set; fixed in `f58d9fc` for `list`/`ready`
(`listQuery`, `internal/verb/tasks.go`), `log` and `stale` (`relations.go`,
`stale.go`), `telemetry tail` (`internal/verb/telemetry.go`). **V-3**
(caller-typed absolute paths reach `cmd.flags`/positionals/argv) — not a
code defect: owner ruling J-1 records values as typed, redacts at export;
§14's blanket sentence is narrowed by proposal
`journal-wording-matches-the-writer` to scope "never an absolute path" to
the journal's own fields (`inv.repo` is a basename), not to caller-typed
content. **V-4/V-5** (session-key digest; flags nesting) — same proposal:
§6.1's "is `CLAUDE_CODE_SESSION_ID`" becomes "a digest of," and "nested
exactly two levels" gains an exception for the `cmd.flags` map, already
forced one level deeper by "flag names with their values."

Test defect found on the way: a directory's write bit governs only entry
creation/removal, so with the day file already present a read-only
journal *directory* alone left `O_APPEND` legal on that file; the
fail-open test now also removes the file's own write bit
(`internal/cli/journal_test.go:166-178`).

## 4. Gates and residue

`make gates` exits 0 at `f58d9fc` — build, vet, test, lint, fix-check,
vuln, pins, copies, hook fence, settings fence, doc links, test design,
e2e, binaries. The FULL critic round is postponed under task #277's
pack-wide batching and has not run over this story. The light proposal
`journal-wording-matches-the-writer` (three §6.1/§14 wording edits, no
rule or threshold change) awaits ratification. Story S3, the first
analysis loop over the journal, needs a week of real use of this build.
