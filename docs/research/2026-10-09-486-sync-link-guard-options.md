# #486: the journal's link guard under a file-sync client - what it guards, options, benchmark

Date: 2026-10-09. Task #486, epic `telemetry`, story S11. Input:
`docs/research/2026-10-09-482-audit-follow-up-checks.md` section 2. The
owner ruled on 2026-10-09 that the loss is cured by all three options of
#486 - (a) a counter of refused appends, (b) the move of the checkout out
of the synced folder (#346), (c) a relaxed guard - with (c) only after a
benchmark, and asked what the guard is for and whether it is needed. This
document answers that and benchmarks the forms (c) can take. Binaries
were built from 4803a04 with one patch per variant and run against
throwaway trackers under `TMPDIR`; nothing tracked was changed, and the
live rows of section 5 added ordinary records to this checkout's
journal.

## 1. Answer

The second name is the sync client's upload snapshot: before it uploads a
changed file it makes a hard link to it, and removes the link a few
seconds later. The journal opens every one of its files through one
helper that refuses a file with more than one name
(`internal/telemetry/open_unix.go:27`, `hardLinked` at `:43-46`). The
refusal was added by a fixer in round S6 (2026-09-15, row NB-102, commit
15b977f) against a hard link planted under a claim name; the
specification says nothing about it, and the append path inherited it
because it shares the helper. On the append path it guards against
nothing that the planter could not do without the journal (section 3).

Benchmarked over five workloads at two timings with a simulator of the sync client, the
current code keeps 12 to 60 percent of records; tolerating a second name
on the append keeps all of them at unchanged latency; waiting for the
link to go away keeps 25 to 60 percent and adds about half a second to
every call; writing to an overflow file when the day file has a second
name keeps all of them without tolerating a second name (section 5).
Recommendation: tolerate a second name on the append and the status
probe, keep the refusal everywhere else (section 6).

## 2. What holds the second link

The sync client's own log names the operation. Its
`content_sync_manager` registers an upload by creating a hard link to the
changed file; the log keeps only the failures, for example (2026-10-02,
this checkout): `RegisterUpload Creating hard link to
.../.selftracked/db.sqlite-journal returned with NOT_FOUND: link failed
during CreateHardLink`. 36 such failures are logged since the log began,
all on short-lived files of repositories under the synced folder. A
successful link is not logged, which is what the journal meets: its day
file stays at two links for about five to six seconds after each write
(measured on 2026-10-09, section 2 of the follow-up checks). While the
link is held:

- an append is refused and the record is lost (`storage.go:249-251`,
  `:261-264`);
- `telemetry status` reports `writable: false` (the probe opens the day
  file through the same helper, `storage.go:602`);
- `telemetry tail` skips the file: a scratch tracker with six records
  printed none while a second link was held, and six after it was
  removed;
- a close leaves a linked claim on disk for the next close (the merge
  opens it through the helper, `storage.go:396`); nothing is lost.

Re-measured live in this checkout once sync was running again (three
single calls): the second link appears about 1.0 s after the write and
is gone 6.2 to 7.5 s after it.

## 3. What the guard protects against

The helper refuses three things at a journal name: a symbolic link
(`O_NOFOLLOW`), a FIFO or other non-regular file, and a regular file with
a second name. Only the third is in question here. Its threat: a hard
link planted under a predictable journal name makes `strk` append its
record to, read, or archive the file the link names.

Who can plant it:

- **A git clone cannot.** Git stores no hard links; a symbolic link it
  can carry is refused by `O_NOFOLLOW`, which stays in every variant.
  ADR 0001 also puts filesystem containment against a hostile clone out
  of scope.
- **Another local user cannot,** unless the journal directory was
  widened by hand: `strk` creates it `0750` (`storage.go:40`), so only
  its owner can create a name in it. The mode of a directory that already
  exists is never changed (`storage.go:35-39`), so a widened one stays
  widened.
- **A process running as the owner can,** and macOS lets it link even a
  file it cannot write (a link to a root-owned `0644` file was created in
  this session). But such a process can already write any file the owner
  can write, so the journal is no extra door. The one case where it adds
  one is a process confined by a path-based sandbox that may create links
  but not write the target; whether a sandbox in use here allows that
  was not checked.

What the guard costs: every record written within about five seconds of
the previous one, in any checkout inside a folder synced by a client that
snapshots by hard link, with no trace (#486).

Planted-link checks in a scratch tracker, the target holding one line:

| Variant | Hard link at today's name | Symbolic link at today's name |
|---|---|---|
| v0 current | target unchanged, record lost | target unchanged |
| v1 tolerate on append | **two records appended to the target** | target unchanged |
| v3 overflow file | target unchanged, record in the overflow file | target unchanged |

The existing tests pass unchanged under v1, v2 and v3 (`go test
./internal/telemetry`): of NB-102's guard only the claim case is tested
(the `hard-link` subtest, `internal/telemetry/telemetry_test.go:1252`);
the `hard-link-stamp` subtest beside it covers the prune stamp (NB-201),
and no test plants a hard link on the append path.

## 4. Variants benchmarked

- **v0** - 4803a04 as is.
- **v1** - the append (`storage.go:249`, `:261`) and the status probe
  (`:602`) open through a copy of the helper without the link-count
  check; reads, claims, the close lock and the archive keep it.
- **v2** - before appending, wait while the day file has two names, up
  to ten times 50 ms.
- **v3** - when the day file is refused as not regular, append to the
  first of `<day>.jsonl.s1` to `.s8` that opens; the prototype does not
  teach `tail`, the close, the prune or `clear` to read those files.

The simulator watches the journal files every 20 ms; after a change it
waits D seconds, links each changed file outside the journal, holds the
link H seconds and removes it. With D = 0.5 and H = 5.5 it reproduces the
live figure (five calls two seconds apart, two records); the live hold
measured in section 2 is a little longer, so the simulated loss of v0
and v2 is if anything understated. It holds one batch of links at a time, so it may under-model a
client that snapshots several files at once.

## 5. Results

Records kept of calls made; each call is `strk --version` in a fresh
tracker; latency is the median wall time per call.

| Workload (D, H) | v0 | v1 | v2 | v3 |
|---|---|---|---|---|
| five calls 2 s apart (0.5, 5.5) | 2/5 | 5/5 | 2/5 | 5/5 |
| eight calls 0.7 s apart, one agent command (0.5, 5.5) | 1/8 | 8/8 | 2/8 | 8/8 |
| ten commits, five hook calls each (0.5, 5.5) | 20/50 | 50/50 | 30/50 | 50/50 |
| 100 calls 0.38 s apart (0.5, 5.5) | 14/100 | 100/100 | 26/100 | 100/100 |
| 60 calls, random gaps, mean 1.9 s (0.5, 5.5) | 22/60 | 60/60 | - | 60/60 |
| five calls 2 s apart (2.0, 5.0) | 2/5 | 5/5 | 3/5 | - |
| eight calls 0.7 s apart (2.0, 5.0) | 3/8 | 8/8 | 4/8 | - |
| ten commits (2.0, 5.0) | 30/50 | 50/50 | 30/50 | - |
| **live client**, five calls 2 s apart, run twice | 2/5, 2/5 | 5/5, 5/5 | - | - |

Latency: v0 and v1 both 17.5-18.6 ms median over 40 calls with and
without the simulator, no call over 100 ms; v2's median was 278-529 ms in six of
its seven simulated runs (18.7 ms in the seventh); v3 13-16 ms. One v1 call of 545 ms, the
first run of a newly built binary, did not recur in 160 calls. The live rows
ran the v0 and v1 binaries in this checkout with sync running; v3 was
not run live, because its overflow files would stay in the real journal
that no released reader knows. The live
commit figure (pre-commit records for 58 of 180 commits, 32 percent) is
below both simulated commit rows (40 and 60 percent), consistent with a
real hold longer than the simulated one.

v3 needed only `.s1` in every run: the simulator never held a link on
the overflow file at the next call. Under the real client, which links
every changed file, the number of overflow files in use is not measured.

## 6. Options for (c), with the recommendation

- **v1, tolerate a second name on the append and the probe.** Loses
  nothing in every workload; latency unchanged; a few lines in
  `open_unix.go` and three call sites. Residual: a link planted by a
  process that can create names in the journal directory makes `strk`
  append its own records to the linked file (section 3: the planter
  could write that file itself, save under a sandbox that allows links
  and not writes). `tail` and `status` still read nothing during the
  window unless the read side is relaxed as well, which would print a
  planted file's content.
- **v3, overflow files.** Loses nothing and keeps the guard whole. Cost:
  a new family of journal files that `tail`, the close, the prune,
  `clear` and the cap must all learn, more files for the sync client to
  upload, and a test suite for each; on the scale of the S6 storage
  amendment rather than of a fix.
- **v2, wait for the link to go away.** Rejected by the data: keeps
  25-60 percent and adds half a second to every call in a synced folder.
- **v0, keep the guard and rely on (a) and (b).** The counter shows the
  loss; the move removes it here; any other adopter in a synced folder
  keeps losing records.

Recommendation: v1, landed with (a) in #483's section 6.1 amendment, with
a sentence that the append tolerates a second name and why, and that the
other journal opens refuse one. Reasoning: on the append the guard
protects against no planter that lacks its own route to the file, while
it costs most records of every synced checkout; v3 buys the remaining
sandbox case at the price of a storage redesign. This reverses part of a
security-class fix (NB-102 was noticed by a fixer and confirmed by both
verification passes, never ruled by the owner), so it is the owner's to
ratify. (b) stays worthwhile on its own (#248's missing objects).

## 7. Not checked

Whether
a sandbox in use here lets a confined process create a hard link to a
file it may not write; Linux, where `fs.protected_hardlinks` already
forbids linking another user's file; other sync clients (Dropbox,
iCloud); v3's overflow-file count under the real client; `tail`, close
and prune behaviour of v3's files (not implemented in the prototype).
