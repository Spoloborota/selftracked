# #482: follow-up checks of the telemetry audit

Date: 2026-10-09. Task #482, epic `telemetry`, story S11. The audit
(`docs/research/2026-10-08-482-telemetry-data-quality-audit.md`) left four
items unchecked (its section 8). The owner accepted the audit's five
recommendations on 2026-10-08 and asked for one researcher per unchecked
item, with experiments. A fifth check followed an anomaly the fourth
found. Experiments ran against throwaway trackers under `TMPDIR` with a
binary built from c5cfba4; the main loop re-ran the decisive ones (marked
"re-run"). Windows: W as in the audit, 2026-09-28T10:40:51Z to
2026-10-08T19:46:45Z, 180 commits.

## 1. Answer

The journal silently drops records in this checkout (section 2): every
count of the first and second analyses is a lower bound, biased against
bursts. The writer itself is sound under concurrency and killed closes;
two narrow defects were found on a full disk and under very large
parallel records (section 3). Every record the earlier analyses could not
join is explained, and none points at a defect in `strk` (section 4). One
refusal quotes its token unbounded (section 5). The new tasks are #486 to
#490; findings that feed prior-alignment went into #485.

## 2. Records dropped while a sync client holds a second link

The checkout lives in a file-synced folder (#346). For about five
seconds after each write the sync client gives the journal's day file a
second hard link. `openJournal` refuses any file whose link count is
above one (`internal/telemetry/open_unix.go:27`, `hardLinked` at
`:43-46`, a guard against a planted link), and the append returns without
a trace (`internal/telemetry/storage.go:249-251`, `:261-264`).

- **Re-run:** after one append `stat` showed a link count of 2 for six
  seconds; five `strk --version` calls two seconds apart left 2 records;
  five calls within one second left 5 (the second link appears a moment
  after the write).
- **Hooks:** all 180 commits in W ran their hooks (no `--no-verify`, no
  `core.hooksPath`, one worktree), yet the pre-commit chain's records
  landed for 58 commits and post-commit's `config ls` for 63. Loss is
  heaviest one to six seconds after the previous append, usually the
  version gate's own record.
- **Agents:** one Bash call that ran eight `strk` commands left four
  records; 70 of 275 agent Bash calls running `strk` left none (calls
  blocked before they ran are not separated from this).
- **Control:** a scratch repository outside the synced folder, same
  hooks, lost nothing in 11 commits.
- `telemetry status` reports `capped` only
  (`internal/telemetry/storage.go:659-662`); a dropped record reads as a
  call that never happened.

Filed as #486, related to #346.

## 3. The writer under stress

| Experiment | Result |
|---|---|
| 50, 100, 200 parallel appends, three runs each; 30 KB and 200 KB records; appends racing a close; a real UTC midnight under load (1572 records) | Every record present, none torn, duplicated or missing its newline |
| 62 random `kill -9` 0-60 ms into a close; injected leftover claims and temp files | 400 of 400 records readable by `tail` every time; recovery after one call (a stale temp file after two) |
| Full disk (a 4 MB disk image) | Fail-open held: eight verbs byte-identical to a control run. **Defect:** a short write left a 132-byte fragment without a newline, which swallowed the next record; the write result is ignored (`internal/telemetry/storage.go:254`, `:265`) |
| 50 parallel `show` calls with 900 KB arguments | **Defect:** the cap check (`storage.go:149-151`) races the append; the day file reached 11.7 MB, past the 9 MiB archive bound, and after archiving `tail` returned 10 of 13 records |
| No file locks (simulated by a patched copy; Windows builds with `lock_other.go`) | Whole 85-record claims lost (400, 315, 230, 400, 230 of 400), where §6.1 says such a platform "can lose lines"; v0 targets POSIX |
| `touched` `path` and `artifact` | Produced by `paths set`, `import`, `paths move` and by `link archive`, `link unarchive` |

`telemetry status` reads `writable: true` on a full disk, because the
probe is a zero-length write (`storage.go:606`), as specified. Filed as
#487; the record bounds of #483 make the cap overshoot need thousands of
parallel calls.

## 4. Records the joins could not place

- **No trace context, 7 records.** Five on 2026-09-28 came from a critic
  round's check that removed `TRACEPARENT` on purpose (`env -u
  TRACEPARENT`, visible in the span's command); two on 2026-10-03 were the
  version gate's call at session start before 3b4b06b marked it.
- **No span, 6 records.** One Bash call on 2026-10-03 at 22:48Z whose
  trace batch was lost while the local receiver did not answer for 139 s;
  the only gap of 60 s or more while sessions were active, and 1 of
  18,245 `tool_result` events without a tool span.
- **Hook-shaped agent records.** Seven `verify --fast --quiet` records
  marked `claude` were agents timing the gate by hand (`time strk verify
  --fast --quiet`); the mark is right.
- **Hook `dump` and `state` at twice the commit rate.** 332 pairs come
  from a repository-local hook outside `strk` that fires on any command
  containing both `git` and `commit`; not a `strk` hook.
- **The 2026-10-01 help burst.** 213 of 219 records are the tool's own
  development (24 Bash calls; three scripts enumerated every help topic).
  Without it, help reads fall from 327 to 108 and usage refusals from 38
  to 33; the unused-surface set is unchanged. A rule that flags it
  without the transcript: a `<help>` record whose `corr.span` is shared
  by ten or more, a `strk` run off `PATH`, a nested `claude -p` — 100 %
  precision and 85 % recall on the burst.

## 5. Agents re-running `prime`

48 agent `prime` records in 16 sessions. Start-of-session re-reads by the
main loop in 9 sessions are redundant: the hook's state is in each
transcript and nothing was written in between; no re-read follows a
compaction. Three sources say "prime first" and none says the hook did
it: the opening prompt, the table of `.claude/CLAUDE.md` ("read first in
every session") and step 1 of `plugin/skills/selftracked/SKILL.md` ("Run
`strk prime --json`"). The other calls follow a write, measure `prime`
itself, or run in a subagent, which receives no hook output. Recorded in
#485 for prior-alignment's contract trim.

## 6. Earlier sessions' doubts

Fifteen doubts about the journal in the transcripts of 2026-09-03 to
2026-09-27: twelve resolved or moot, one in part (the cap drop, now
#356's WONT-DO), two still holding:

- **A flag-parse refusal quotes its token whole.**
  `internal/cli/dispatch.go:391` wraps the parser's error verbatim, while
  the refusal at `:404-405` clips at 40 runes. **Re-run:** a
  1000-character flag name gave 1102 bytes on stderr. The journal holds a
  `result.message` of 200,038 characters (2026-09-15). First noted as a
  triage candidate in
  `docs/research/2026-09-15-s2-help-critic-round-outcome.md:72`, never
  filed. Filed as #488; the message bound joins #483.
- **A future-dated day file is never pruned**
  (`internal/telemetry/storage.go:511-527`), called inert in 2026-09-14's
  logging study. Filed with two small surface defects as #489.

## 7. Signatures S-20 to S-30 and W-1 to W-12

Of 23, 9 are computable today, 6 partly and 8 not. Gaps: no blocked-story
or active-story count in `state` (S-20), no rule ids in a red `verify`
(S-23, W-4), no journalled record per commit (S-27, W-9), no process on
a denied call (S-29, W-3). Definitions the data broke: S-26 and W-10 must
exclude help reads; every per-commit signature must take its commits
from git, read a missing hook record as unknown (section 2), pair pre-
and post-commit records by `corr.span` (equal in all 36 commits where
both landed) and exclude that repository-local hook's records. Filed as #490.

## 8. Not checked

Which sync process holds the second link and for how long by rule;
Windows itself, Linux and network filesystems; `telemetry clear` racing a
close; subagent transcripts and gitignored round directories for older
doubts; what caused the receiver's 139 s stall.
