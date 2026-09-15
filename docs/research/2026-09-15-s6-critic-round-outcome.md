# Critic round S6 — journal storage integrity: outcome

Date: 2026-09-15. Object: the code state in force at commit range
`2c42106^..2c42106` of this repository — telemetry story S6's application
of the amendment `the-journal-never-overwrites-an-archived-day`
(`openspec/changes/the-journal-never-overwrites-an-archived-day/proposal.md`),
spec revision 3.144 (14 files, 901 insertions, 101 deletions). Pin `2c42106`;
HEAD at open was `2c42106` itself, no drift. Read against
`docs/v0-spec.md` §6.1, §6.2 and §9 at revision 3.144 and the proposal's
Edits 1-4. Mode `impl`, review tier FULL (class: code, per
`.claude/critic-lenses.md` §0, restated in the proposal's own Status
paragraph), five lenses: integrity of claim/merge/recovery under locks (C),
fail-open and portability on degraded paths (F), amendment conformance (A),
empirics — real-binary reproduction and mutation probes (E), and
security-and-leak (S, the declared security lens) — one `sonnet` critic
each. The critic-ledger plugin copy used for this round was the installed
snapshot `0.3.0-dev.20260911.f5b0411`. The round is recorded under its run
id, `2026-09-15-104924-s6-journal-storage-integrity`. It ran without any
round telemetry of its own.

Before adjudication, four fresh executors ran the critics' own proposed
commands rather than resting on the claims' argument alone: X1 reproduced
every security-lens finding against a built binary; X2 reproduced the
integrity- and fail-open-lens findings, including two schedules for the
prune/claim race and a real multi-process concurrent-closer run; X3
re-ran the empirics- and amendment-lenses' mutation probes and a
real-binary before/after reproduction of the day-loss defect the amendment
fixes; X4 re-ran the closeGrace mutation and the memory and link/hard-link/
FIFO probes against the first fix batch's own commit. Two independent
verification passes followed, both over the same 15 fixed ids, the second
run cold by a fresh verifier blinded to the first pass's verdicts and to
the fixer's own reports.

Two of the round's amendments narrow its own instrument set rather than the
object: Amendment 2 restates the declared solaris build gate as
`GOOS=solaris go build ./internal/telemetry/...` rather than the whole
binary, because the whole binary does not build for solaris in this
environment for a reason unrelated to the object (below). Amendment 3 adds
the process prefix `K` for the two class-kill rows K-1 and K-2.

## What the round did

The five lenses raised twenty-three findings: three integrity (C), six
fail-open (F), two amendment-conformance (A), five empirics (E), seven
security (S). Two orchestrator-written class-kill rows, K-1 and K-2, were
added for recurring root causes the S lens's findings shared. Eight more rows
entered the ledger from the fixers' own out-of-batch observations across
two fix batches (NB-101 through NB-104, NB-201 through NB-204), and two
from the second verification pass (V2-1, V2-2), for thirty-five rows in
all.

Two fix batches were applied. Batch B1, committed as `41cb65a` (6 files,
428 insertions, 20 deletions), closed eleven rows: every open of a journal
path — the day file, the claim, the archive, the close-lock file, the prune
stamp — now goes through one helper, `openJournal`
(`internal/telemetry/open_unix.go:21-39`, `internal/telemetry/open_other.go:15-21`),
that refuses a symbolic link at the last component and refuses a file that
is not a lone-named regular file, closing S-1, S-2, S-3, S-6 and S-7 and
class-kill gate K-1; the archive's member walk now decompresses through a
bounded budget, `archiveCapBytes` (`internal/telemetry/storage.go:73-79`,
`internal/telemetry/tail.go:242-271`), and `mergeInto` refuses to rewrite
an archive that does not decode whole rather than reading it unbounded
(`internal/telemetry/storage.go:405-411`), closing S-4, S-5 and class-kill
gate K-2; `Tail` now skips a claim whose day's archive already holds its
member whole, closing C-1; and a new test asserts a finished day's file
modified within the close grace is not claimed, and is claimed once the
grace has passed, closing E-1.

Batch B2, committed as `15b977f` (5 files, 133 insertions, 14 deletions),
closed four rows raised as noticed findings against B1's own delivery:
`openJournal` on unix now also sets `O_NONBLOCK` on the open and clears it
once the file is confirmed regular (`internal/telemetry/open_unix.go:16-23,32-36`),
so a FIFO planted at a journal name no longer blocks the open, closing
NB-101; the same helper now refuses a file with more than one name via a
link-count check, `hardLinked` (`internal/telemetry/open_unix.go:27,41-47`),
closing NB-102; and `writeJournal` (`internal/telemetry/storage.go:177-203`)
no longer opens an existing journal name to truncate it — it writes to a
fresh temporary name under `O_CREATE|O_EXCL` and renames over the target,
so a symbolic or hard link planted at that name is replaced rather than
truncated in place, closing NB-201 (a defect batch B1 itself introduced, by
routing the prune-stamp and off-marker writes through an `O_TRUNC` open)
and NB-203 (the same gap in `internal/telemetry/open_other.go`'s
Lstat-then-open path, off the platforms that can read a link count).

## What the round found about itself

Of the thirty-five rows, fifteen closed verified-landed, thirteen
refuted-with-reason, five out-of-scope-by-contract, and two
accepted-residue; all thirty-five are terminal.

**Verified-landed (15).** S-1 (blocker): `mergeClaim` opened a claim by a
name it had only just listed, following a symbolic link with no
Lstat/O_NOFOLLOW check, into a project-tracked gzip archive. S-2 (major):
`mergeInto` read a day's archive by its predictable name with the same
missing check, a second disclosure path. S-3 (major): the close-lock file
was opened with `O_CREATE` and no `O_EXCL`/`O_NOFOLLOW`, letting a planted
link redirect file creation or take an attacker-chosen lock. S-4
(blocker): the close/merge path decompressed an existing archive's members
with no size bound, on the ordinary write path every verb reaches. S-5
(major): `telemetry tail`'s own multi-member decode loop was unbounded per
member. S-6 (minor): the prune stamp was written by a plain truncating
`os.WriteFile` to a fixed name with no symlink guard. S-7 (major): the
routine per-invocation append and status probe opened today's day file
with no `O_EXCL`/`O_NOFOLLOW`. C-1 (major): a claim already merged into the
archive but not yet removed was read a second time by `Tail`, printing its
record twice. E-1 (major): the `closeGrace` exclusion branch was never
exercised by any of the six tests the amendment promised, because every one
of them advanced the package clock past the real filesystem clock. K-1 and
K-2 (major, class-kill): the gates for the recurring root causes
`journal-follows-links` and `unbounded-decompression`. NB-101 (major): a
FIFO planted at today's day-file name hung the verb, the open blocking
before any regular-file check ran. NB-102 (minor): a hard link under a
claim name was still opened and merged into the archive. NB-201 (major): a
hard link at the prune stamp's name still had its target truncated by
`writeJournal`'s `O_TRUNC` open. NB-203 (major): the same truncation
reachable off the flock platforms, where no link count can be read before
the open.

**Refuted-with-reason (13).** V2-2 (minor): the unconditional `O_NONBLOCK`
on every journal open costs one extra `fcntl` syscall — refuted as not a
defect, the cost unmeasured and below any threshold the amendment names.
NB-202 (minor): off the flock platforms a FIFO created between the Lstat
check and the open could still block — refuted, since it needs a planter
racing the open on a platform outside the flock set, and Windows, the one
such platform this project builds for, has no FIFOs. NB-103 (minor): a
planted link at the close-lock or prune-stamp name could make close and
prune give up silently and permanently — refuted, no record is lost, the
plain day files stay on disk and `tail` still reads them. NB-104 (minor):
the off marker's presence check still stats through a link — refuted, a
linked off marker disables the writer exactly as a plain off file the same
planter could create already does. C-2 (blocker as raised): `prune` could
delete a not-yet-merged, expired claim while advisory locks are fully
functional — refuted: the probed loss occurs only when the close lock is
busy and the claim's day is already past the 180-day retention cutoff; with
the lock free, the claim is merged before the same call's `prune` step
runs. C-3 (minor): a backward clock step could invert two same-day claims'
order in `tail` — refuted, no line is lost or duplicated, and no ordering
stronger than the wall clock is promised. F-3 (major): `telemetry status`
under an off switch could transiently create, and on a kill leave, a new
day file — refuted: the spec promises no new journal *directory* under
off, which holds, and the transient file did not persist after any of 50
normal (non-killed) completions. F-6 (minor): the negative build tag
routing every non-listed platform to the lock-unavailable stub forecloses
`flock`-capable platforms like illumos without discussion — refuted on the
`§6.1` residual the contract already accepts; the illumos/aix/solaris
whole-binary build failures found are inside a third-party dependency, not
in the lock files (below). E-2 (major): two promised tests silently skip
when locks are unavailable, with no probe confirming the sandbox supports
`flock` first — refuted for the reviewed environment: `flock` is available
and both tests ran and passed rather than skipping. E-3 (major): the
"exits 0" promise is checked only at the Go-function level, never through a
real process exit — refuted, a nil verb error is exit 0 by the dispatcher's
own mapping, which is what the assertion tests. E-4 (major): four richer
tests bypass `write()` and call `closeFinishedDays` directly — refuted, the
write-to-close wiring is exercised by an existing test, and a hypothetical
future regression is not a defect of this object. E-5 (minor): a
concurrency test asserts zero tolerance for the documented residual-loss
path without separately bounding it — refuted, race runs and repeated
tries showed no flake.

**Out-of-scope-by-contract (5).** NB-204 (minor, Non-Goal on doc-comment
breadth): `prune`'s and `sweepTmp`'s doc comments still describe temporary
files as archives only, a wording gap that changes no behaviour. F-1
(major, Non-Goal on the stated lock-unavailable residual): off-unix or
lock-unavailable, two concurrent closers could erase an already-merged
archive member — confined inside the residual §6.1 already accepts for
that path. F-2 (major, Non-Goal on code the object did not change):
`Probe`'s create-write-remove sequence — see the triage candidate below.
F-4 (minor, same Non-Goal): `Record.Close` dereferences two fields before
its recover-guarded `write()` call — byte-identical to before the object,
unreachable from any call site. F-5 (minor, same Non-Goal): `telemetry
tail`'s exit-0 guarantee does not cover a directory-level read failure on
the journal directory itself — that error path is byte-identical to before
the object.

**Accepted-residue (2).** A-1 (minor): the proposal's descriptive "Code, no
spec text" list says `anyDay` learned the claim, lock and temporary names;
the delivered `anyDay` only learned the claim name, the other two being
recognised by separate literal checks elsewhere — a record-of-change
inaccuracy that misleads no reader about behaviour. A-2 (minor): the same
list promises a clock seam for four clock reads; six call sites use it.

## Measured evidence

The day-loss defect the amendment fixes was reproduced with real binaries
built from both sides of the range: with a plain day file re-seeded over
an already-archived day and a second close triggered, the binary built
from `2c42106^` (before the amendment) held one record in the final
archive — the earlier one lost — while the binary built from `2c42106`
(the object) held both.

A single gzip member decompressing to roughly 300 MiB was planted at a
day's archive name and measured with `/usr/bin/time -l`, in two separate
probe runs against the object `2c42106`, before the round's own fix batch.
An ordinary `telemetry status` invocation peaked at 827,441,152 bytes
(~789 MiB) resident in the first run and at 827,260,928 bytes in the
second; an explicit `telemetry tail` invocation
peaked at 1,354,022,912 bytes (~1.26 GiB) in the first run and at
2,063,482,880 bytes (~1.97 GiB) in the second, independent run. Against
`15b977f`, after fix batch B1, the same two commands were re-measured:
`telemetry status` peaked at 36,683,776 bytes (~35 MiB) and `telemetry
tail` peaked at 41,648,128 bytes (~40 MiB) — both well under the 100 MB
bar the round's criteria set for this measurement.

The `closeGrace` exclusion branch (E-1) was confirmed load-bearing by
mutation: at `15b977f`, `TestAFreshFinishedDayIsNotClaimed` passes; with
the grace comparison removed from `closeCandidates` in an extracted copy of
the same commit, the identical test fails, reporting "a close claimed a
day file inside the grace".

Post-fix link probes against a built `15b977f` binary found: a symlinked
claim and a symlinked archive both left their target's content out of
every journal file; a symlinked close-lock name pointing at a nonexistent
outside path still did not exist after the verb ran; a symlinked prune
stamp left its target's content unchanged, the stamp's own name becoming a
regular file in place of the symlink; a symlinked day file left its
target's content unchanged, with `telemetry status` itself reporting
`writable: false` while the symlink was in place; a hard-linked prune stamp
left its target's content unchanged, its own name becoming a new,
differently-inoded regular file; and a FIFO planted at today's day-file
name let the verb return in about 0.016 seconds instead of hanging.

## Security-class rows

Every row this round tagged `class:security-pii` — NB-102, NB-201, NB-203
and all seven of S-1 through S-7, ten rows in all — closed
verified-landed. Each of S-1 through S-7 was OBSERVED AS CLAIMED by a
fresh executor running the critic's own reproduction against a built
binary before any ruling. NB-102, NB-201 and NB-203 were not critic
claims: the fixer of batch B1 noticed NB-102 while applying B1, the fixer
of batch B2 noticed NB-201 and NB-203 while applying B2, and all three
were confirmed after the fix rather than reproduced before a ruling.
Each of the ten fixes was independently confirmed by both verification
passes.
None of the ten is refused and none is accepted residue, so none of this
round's security rows waits on the owner.

## What waits on the owner: reversal candidates

None of the round's thirty-five rows is non-terminal, and none waits on a
live signature — the round closed on adjudication and two verification
passes alone. Four facts are named here as candidates the owner might
reasonably reweigh, not as a recommendation either way.

**V2-1.** `openJournal`'s hard-link refusal (`internal/telemetry/open_unix.go:27`,
`hardLinked` rejecting any file with `Nlink > 1`) now applies
unconditionally. A day file that legitimately acquires a second name while
`strk` is not looking — a hard-link-based local backup scheme, or any
script a user runs that links a live journal file for its own purposes —
would have every append against it refused for as long as the extra link
exists, since `write()` swallows every error (`internal/telemetry/record.go:129-133`,
`internal/telemetry/storage.go:107-108`). This is a third kind of residual
loss beyond the two `docs/v0-spec.md` §6.1 (lines 2739-2759 at revision
3.144) enumerates, and it is untested and undocumented there. The round's
adjudication refuted this finding — no tool on the reviewed machine links a
live journal file this way, and the drop is not silent, since `telemetry
status` reports `writable: false` through the same helper — but the
mechanism itself, an unconditional refusal on any second name, is a
verifiable code fact independent of that refutation.

**The prune stamp and the off marker are replaced, not refused, when their
name is a link.** `writeJournal` (`internal/telemetry/storage.go:177-203`)
writes new content to a fresh temporary name and renames it over the
target path; a rename replaces the name a link occupies rather than the
file it names, so a symbolic or hard link planted at the prune-stamp or
off-marker name loses its own identity there on the next write, with no
error raised and no notice given that the name changed kind.

**The member-walk budget.** `archiveCapBytes` is `fileCapBytes` (8 MiB)
plus 1 MiB (`internal/telemetry/storage.go:67-79`). `mergeInto`
(`internal/telemetry/storage.go:412-440`) reads an existing day's archive
through this one shared budget, by way of `hasMember`/`eachMember`
(`internal/telemetry/tail.go:242-271`); once a day's archive already holds
decompressed members that exceed the budget, the walk reports the archive
as not fully decoded, and `mergeInto`'s own doc records the consequence
plainly: "An archive that does not decode whole — torn, or inflating past
`archiveCapBytes` — is never rewritten: the claim stays beside it"
(`internal/telemetry/storage.go:409-411`). A day whose archive has
legitimately accumulated past that budget over many ordinary close cycles
— not only a planted bomb — stops accepting further merges for that day;
the unmerged claim persists on disk (`mergeClaim` removes it only once
`mergeInto` returns true or the claim decodes empty,
`internal/telemetry/storage.go:377-384`) rather
than being read as a failure elsewhere.

**Precedent P-5.** The round's own recount step flags a class-kill as due
for the tag `security-pii`, because every S-lens row's
`class-origin:adjudicator` cell carries that tag alongside its real class
slug. Per the standing ruling this round applied rather than reopened,
`security-pii` is the security lens's mandatory classification, not itself
a recurring defect class, so no gate was built for it here — the real
recurring classes, `journal-follows-links` and `unbounded-decompression`,
already carry their own gates, K-1 and K-2. This is recorded as a decision
taken on precedent, for the owner to see, not a question this round asked.

## Backlog and triage candidates

Five rows closed out-of-scope-by-contract without a live question, on two
Non-Goals. NB-204 and F-1 through F-5 above give their per-row reasons.

One of the out-of-scope rows is named here as a triage candidate rather
than decided. **F-2**: `Probe`'s create-write-remove sequence on a fresh
day file has a TOCTOU race with a concurrent append — measured at 1,940
of 2,000 stress iterations losing the concurrently-written record on the
reviewed platform. The exact statements this race lives in are
byte-identical between `2c42106^` and `2c42106`, so the defect predates
this round's own object and the round's Non-Goal on unchanged code applies
to it; it is named here because the measurement is new even though the
code is not.

## Corrections this round made

The object's own commit message (`2c42106`) states its gates as "go build
for darwin, linux, windows and solaris ... all exit 0". An executor found
this holds only for `internal/telemetry` in isolation: the whole `strk`
binary does not build for illumos, aix, or solaris in the reviewed
environment, in every case failing inside a third-party dependency
(`modernc.org/sqlite`, `modernc.org/libc`), not inside
`internal/telemetry`; building `internal/telemetry` alone for illumos
succeeds, and the windows and linux whole-binary builds both succeed. The
round's contract was amended accordingly (Amendment 2) to scope its own
solaris build gate to `internal/telemetry` rather than the whole binary,
and Amendment 3 added the process prefix `K` for the two class-kill rows.

## Limits of this round

`make gates`, `make lint`, `go vet`, and `go test -race -count=5` over
`internal/telemetry`, `internal/verb` and `internal/cli`, together with
windows and linux builds and a solaris build of `internal/telemetry`,
exited 0 before each of the two fix-batch commits, `41cb65a` and
`15b977f`, per both commits' own recorded gate lines.

The round raised thirty-five rows: three blocker, eighteen major, fourteen
minor by severity; seventeen upheld at adjudication against eighteen
refuted; eight rows carry the tag `journal-follows-links`, two carry
`unbounded-decompression`, ten carry `security-pii`. The two fix batches'
injection rate — a new defect the batch itself introduced, over the ids it
fixed — was 1 of 11 (9.1%) for batch B1 (`41cb65a`, the `O_TRUNC` gap NB-201
and NB-203 later closed) and 0 of 4 (0.0%) for batch B2 (`15b977f`). The
advisory residual-defect estimate the round's recount computed is 41.4
(D 23 raised, f1 23, k 5, in the recount's own notation) — advisory only,
no part of the round's stop rule. The new-findings curve across the round's
two verification passes ran 0 then 2, the second pass's two new findings
being V2-1 and V2-2, both refuted.

The round's stop rule reached its two allowed verification passes with the
clean-pass streak unmet, because the second pass raised a major finding,
V2-1, which was refuted at adjudication rather than fixed — nothing was
left open to route to a further batch. A-1 and A-2 closed as accepted
residue under the round contract's pre-ratified residue class. The round's
exit family is accordingly recorded as residual-risk rather than
clean-streak. The ledger closed 2026-09-15.

Nothing here supersedes an accepted ADR or a ratified proposal. The four
facts named above as reversal candidates are candidates for the owner to
reopen as findings, not decided by this document.
