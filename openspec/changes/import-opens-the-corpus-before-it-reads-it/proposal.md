# Change: import opens the corpus before it reads it

Target: `docs/v0-spec.md` §6.2's verb catalog, the `import` row
(`docs/v0-spec.md:1492`), which gains **one** sentence stating that the
corpus path may be any readable file — a named pipe included — and that a
pipe with no writer reads as an empty corpus and is answered by the
refusal that row already specifies. Revision bump: the next free number at
application time (3.89 is current at drafting, `docs/v0-spec.md:13`; the
history's last entry ends "(rev 3.89) → this revision." at `:575`).

Code and files at application time:

- `internal/verb/import.go` — `readCorpus`'s single `os.ReadFile(file)`
  call (`internal/verb/import.go:204`; the ruling cites `:205`, drifted by
  one line since it was written) becomes a call to a build-tagged helper.
  Nothing else in the function moves: the `not-found` refusal, the
  UTF-8 byte check and the `format` refusal below it are untouched
  (`:203-213`).
- `internal/verb/readcorpus_unix.go` — **new**, `//go:build unix`: the
  non-blocking open, the descriptor put back into blocking mode, then a
  read to EOF. Fourteen lines of body, which is the ruling's "~15 lines".
- `internal/verb/readcorpus_other.go` — **new**, `//go:build !unix`:
  `os.ReadFile`, unchanged, because FIFO open semantics are a unix concern
  and `syscall.O_NONBLOCK` is not portable. Windows behaviour is exactly
  what it is today.

Riders at application time: `docs/v0-test-design.md` (rev 33 at drafting,
`docs/v0-test-design.md:3`) — three new rows in §9.1's `TC-IMP` family
(`docs/v0-test-design.md:3104`), the highest id in that family being
`TC-IMP-83` at drafting, so `TC-IMP-84`–`TC-IMP-86`; §13's counts are
recomputed by `scripts/check-test-design.py`, **never by hand**.
`docs/v0-entity-state-reference.md` (rev 20 at drafting, `:3`) — **no
change, and this was checked rather than assumed**. Its §10.1 mirror table
(`docs/v0-entity-state-reference.md:3517-3545`) carries one row per
`import` obligation and one per **reader-level refusal**; this amendment
adds no refusal, removes none, and changes no message, so there is no row
for it to gain. The table has no row about how the corpus file is read at
all — `grep -n "validated as bytes\|corpus file's encoding" ` over that
document returns nothing, and the UTF-8 file check, which did change an
observable refusal, reached the reference only through §2.2's invariant
(`:244-254`), not through §10.1.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity. **No new refusal code, no new refusal message, and no
existing message's text changes** — the two refusals on this path keep
their exact strings, which is measured below, not asserted. No `--json`
document changes and no `verify` rule moves.

Status: **accepted** · owner ruling on task **#84** ("import --file
pointed at a FIFO blocks forever"), option **C**, ratified 2026-08-13 and
recorded verbatim in the task's `status_note` (`.selftracked/dump.sql:452`,
read as text) · review tier FULL (plan §5, D-EP7 — mandatory for anything
touching the spec) · **not yet applied**; the application addendum at the
end is reserved and is filled at landing.

The ruling, quoted as the ground of everything below:

> Owner ruling 2026-08-13: option C - non-blocking open then blocking read
> at import.go:205, behind a unix build tag (~15 lines): a writer-less
> FIFO returns 0 bytes in ~70 microseconds (measured with a probe) and
> lands in the EXISTING empty-corpus refusal - no new refusal token;
> process substitution and /dev/stdin keep working (measured - a
> stat-based non-regular refusal would break both and was rejected).
> Tests: writer-less FIFO exits 1 within a timeout; --file with process
> substitution still parses. The unbounded-size half is #187.

The ruling's last sentence is this amendment's scope boundary and is
honoured literally: **task #187** ("import has no size bound: a corpus
source can be read until memory exhaustion", `.selftracked/dump.sql:555`)
is a separate open task, and nothing here bounds the size of what is read.
`grep -rn "LimitReader\|MaxBytes" internal cmd test` returns no hits at
drafting, exactly as #187 says, and it still returns none after this
change.

Every line citation in this document is a **drafting-time** one, true
against commit `dcf5957`, every cited file read while the working tree
still matched it. This proposal was drafted alongside others in the same
wave, and by the time it was written those siblings had begun modifying
tracked documents — `docs/v0-spec.md`, `docs/v0-test-design.md` and
`docs/v0-entity-state-reference.md` among them — so the citations here are
true against `dcf5957` and are **not** re-derived against whatever tree
the applier finds. Every one of them is re-derived at application time and
the landed locations belong in the application addendum at the end.
Nothing outside this proposal's own directory was written by the drafting
that produced it.

## Why

### The verb has one call that does two things, and one of them can never return

`readCorpus` reads the corpus with a single `os.ReadFile` (`internal/verb/import.go:204`):

    data, err := os.ReadFile(file) //nolint:gosec // the corpus path is an explicit operator argument
    if err != nil {
        return nil, refuse("not-found", "cannot read %s: %v", file, err)
    }

`os.ReadFile` opens **blocking**. On unix, opening a FIFO read-only
without `O_NONBLOCK` blocks in `open(2)` until some process opens the same
FIFO for writing. There is no timeout, no signal handling and no
cancellation on that path, so `import --file <fifo>` with no writer never
reaches the parser, never reaches the empty-corpus refusal, and never
exits.

Measured at drafting, on a throwaway instance under the system temporary
directory, with a binary built from this worktree:

    $ mkfifo fifo.md
    $ perl -e 'alarm 5; system(@ARGV); exit($?>>8)' ./stbin import --file fifo.md
    exit=142

142 is 128 + SIGALRM(14): the five-second bound fired while the process
was still inside the call, and nothing was printed on either stream. The
`import` child was still running after the wrapper died and had to be
killed. This is not a slow verb; it is a verb that does not return.

### The empty-corpus refusal is already the right answer, and it already exists

The ruling's insight is that a writer-less FIFO is not a new kind of
failure. Read it non-blocking and it yields **zero bytes**, and a
zero-byte corpus is a case `import` already specifies and already refuses.
The refusal sits at `internal/verb/import.go:235-241` and its message is
built by `refuseEmptyCorpus` (`:326-336`). Measured against an empty
regular file, which is byte-for-byte the state a drained pipe presents:

    $ ./stbin import --file empty.md
    {"error":{"code":"format","message":"empty.md: no md-table section was
    recognized, so no row was imported; md-table reads the lowercase headings
    \"## paths\", \"## epics\", \"## stories\", \"## tasks\", \"## worklog\",
    each followed by one pipe table"}}
    exit=1

`--file /dev/null` produces the same refusal, measured. So the fix needs
no refusal code, no message and no new exit: it needs the read to return.

### The rejected alternative is rejected for a reason that is measurable

A `Stat`-based refusal of non-regular files would close the FIFO case in
three lines. The ruling rejects it because it would also close two corpus
sources that work today, and both were re-measured at drafting rather than
taken from the ruling. Under a probe using the proposed open sequence:

    /dev/fd/63     (process substitution, `<(cat corpus.md)`)   50 bytes, 43µs
    /dev/stdin     (stdin a pipe)                               50 bytes, 73µs

Neither is a regular file. A `Stat`-based door would refuse both, and
`import --file <(…)` is the shape an adopter reaches for first when the
corpus is generated rather than stored. The ruling's choice is therefore
not a preference between two clean designs; the alternative is a
regression with two named victims.

### The naive form of "non-blocking open" does not work, and this is why the sequence is spelled out

The ruling says "non-blocking open then blocking read" and stops there,
which leaves the syscall sequence open (W17's context pass listed it as
open question 1). It matters, because the reading most people write first
is **wrong on this platform**. Three variants were built and measured
against a FIFO whose writer attaches immediately and writes one second
later — the case that separates "does not block" from "does not read":

| variant | open | after open | delayed-writer FIFO |
|---|---|---|---|
| A | `syscall.Open` with `O_NONBLOCK` | `os.NewFile`, flag kept | **hangs** — killed at the 6 s bound after `OPENED` printed at 33 µs |
| B | `syscall.Open` with `O_NONBLOCK` | `syscall.SetNonblock(fd, false)`, then `os.NewFile` | correct — 9 bytes at 1.010 s |
| C | `os.OpenFile` with `O_NONBLOCK` | flag kept | **wrong** — `read f2: resource temporarily unavailable` at 71 µs |

Variant A keeps the descriptor non-blocking and hands it to `os.NewFile`,
which registers it with the runtime poller; the read never woke on this
host. Variant C returns `EAGAIN` to the caller, which would turn a
perfectly good slow writer into a refusal. Only the variant that **clears
the flag after the open** does what the ruling describes: the open cannot
block, and the read then behaves exactly as it does today.

## What changes

### 1. §6.2 — the `import` row states what the corpus path may be

One sentence, added to the `import` row (`docs/v0-spec.md:1492`) in that
cell's house style — a bold lead, the amendment named parenthetically,
then the properties. Proposed wording:

> **The corpus path may be any readable file, and it is opened without
> waiting for a writer** (amendment `import-opens-the-corpus-before-it-reads-it`):
> on unix the file is opened with `O_NONBLOCK` and then read to its end
> with the descriptor back in blocking mode, so a **named pipe with no
> writer attached** yields zero bytes and lands in the empty-corpus
> refusal above — the same code, the same message, the same exit — instead
> of blocking the verb with no timeout and no output, while a pipe whose
> writer is already attached is read to its end however slowly it is
> filled. **No new refusal token**: a drained pipe is an empty corpus and
> the door that already names that case answers it. The **kind** of file is
> never inspected: a `Stat`-based refusal of non-regular files was
> considered and rejected because process substitution (`<(…)`) and
> `/dev/stdin` are supported corpus sources and a kind check would refuse
> both. What "opened without waiting" costs is stated with it — a writer
> that attaches **after** the open reads as an empty corpus rather than as
> a wait, which is the shape of "does not block" and not a defect in it.
> Off unix the platform's plain read stands, FIFO open semantics being a
> unix concern; the size of what is read is bounded nowhere and is not this
> clause's subject.

### 2. The revision-history entry

`docs/v0-spec.md:575` currently ends the history with
"(rev 3.89) → this revision."; the new entry is inserted in that place and
the closing line moves to the next free number. Proposed shape, matching
the entry above it (`:559-574`):

> (rev 3.89) → import opens the corpus before it reads it: `import --file`
> used one blocking call for both the open and the content, so a named
> pipe with no writer blocked the verb forever — measured, the process
> still running after a five-second bound with nothing on either stream.
> On unix the corpus is now opened with `O_NONBLOCK` and read with the
> descriptor put back into blocking mode, behind a build tag; a
> writer-less pipe reads as zero bytes and falls into the **existing**
> empty-corpus refusal, so no refusal code, no message and no exit
> changes, and process substitution and `/dev/stdin` keep working because
> the file's kind is never inspected — a `Stat`-based refusal of
> non-regular files was considered and rejected for exactly that reason.
> Off unix the plain read stands. The unbounded-size half of the same read
> is deliberately untouched. No schema change, no new verb, no new flag,
> no `--json` document changes
> (`import-opens-the-corpus-before-it-reads-it`, §6.2; owner ruling
> **user-signed 2026-08-13** on task #84)
> (rev 3.90) → this revision.

### 3. `internal/verb/import.go` — one call becomes one call

`readCorpus` keeps its comment, its two refusals and its shape. Its first
statement becomes:

    data, err := readCorpusFile(file)

and nothing else in the function moves. The `//nolint:gosec` comment and
its reason travel to the helper, where the operator-supplied path is now
opened.

### 4. `internal/verb/readcorpus_unix.go` (new)

    //go:build unix

    package verb

    import (
        "io"
        "os"
        "syscall"
    )

    // readCorpusFile opens the corpus without waiting for a writer, then
    // reads it whole. The two steps are separate because O_NONBLOCK is
    // wanted for exactly one of them: a FIFO with no writer blocks in
    // open(2) forever, while a FIFO that HAS a writer must still be read
    // to its end however slowly it is filled. Clearing the flag before
    // the read is what buys the second half — a descriptor left
    // non-blocking either returns EAGAIN to the caller or, handed to the
    // runtime poller, does not wake at all. The error values are the ones
    // os.ReadFile would have produced, so the caller's refusal message is
    // unchanged.
    func readCorpusFile(file string) ([]byte, error) {
        f, err := os.OpenFile(file, os.O_RDONLY|syscall.O_NONBLOCK, 0) //nolint:gosec // the corpus path is an explicit operator argument
        if err != nil {
            return nil, err
        }
        defer func() { _ = f.Close() }()
        if err := syscall.SetNonblock(int(f.Fd()), false); err != nil {
            return nil, err
        }
        return io.ReadAll(f)
    }

Four properties of this body are load-bearing and were each measured:

1. **`os.OpenFile`, not `syscall.Open`.** `os.OpenFile` returns an
   `*os.PathError`, so a missing path produces
   `open nosuch.md: no such file or directory` — **byte-identical** to
   what `os.ReadFile` produces today, which is what keeps the `not-found`
   refusal's text unchanged. A raw `syscall.Open` returns a bare `Errno`
   and would silently reword a shipped message.
2. **The read error keeps its wrapper too.** `os.ReadFile` reports a
   directory as `read .: is a directory`; so does `io.ReadAll` over the
   same `*os.File`. Both texts were compared against an `os.ReadFile`
   control in the evidence anchor.
3. **`f.Fd()` before `SetNonblock`.** Go's `os.File.Fd` puts a
   poller-registered descriptor back into blocking mode as a documented
   side effect; the explicit `SetNonblock(…, false)` states the intent
   rather than relying on it, and is cheap.
4. **`syscall`, not `golang.org/x/sys/unix`.** The dependency policy is a
   gate in this repository (`scripts/check-pins.sh`), and nothing here
   needs a constant the standard library does not have.

The file compiles for `darwin/arm64` and `linux/amd64`, measured.

### 5. `internal/verb/readcorpus_other.go` (new)

    //go:build !unix

    package verb

    import "os"

    // readCorpusFile has no non-blocking variant off unix: FIFO open
    // semantics are a unix concern and syscall.O_NONBLOCK is not portable.
    // The platform's plain read is what the corpus door has always used
    // and what it keeps.
    func readCorpusFile(file string) ([]byte, error) {
        return os.ReadFile(file) //nolint:gosec // the corpus path is an explicit operator argument
    }

`//go:build unix` covers aix, android, darwin, dragonfly, freebsd, hurd,
illumos, ios, linux, netbsd, openbsd and solaris; the `!unix` half
therefore carries windows, plan9, js and wasip1. Both files compile for
`windows/amd64` and `js/wasm`, measured.

## Test obligations

Rows land in `docs/v0-test-design.md` §9.1 (`:3104`); §13's counts are
recomputed by `scripts/check-test-design.py`, **never by hand**. The
highest `TC-IMP` id at drafting is `TC-IMP-83`.

1. **`TC-IMP-84` — the writer-less FIFO, which is the defect.** Vehicle
   `unit`, class `contract`. A FIFO with no writer is passed to `import`;
   the verb refuses with the **existing** empty-corpus refusal
   (`{"code":"format"}`, exit 1, the "no md-table section was recognized"
   message) and the call **returns inside a generous bound the test
   enforces** — a goroutine plus a `select` on `time.After`, since no
   context is plumbed through `runImport`. The bound is **2 s**, not the
   ruling's ~70 µs measurement: this row is a hang detector, and a
   microsecond assertion would be a timing benchmark that goes red on a
   loaded CI runner for reasons that have nothing to do with the door.
   **Red against the pre-amendment code by construction** — the
   pre-amendment call never returns, so the bound fires and the test
   fails. The applier records that red run rather than asserting it.
2. **`TC-IMP-85` — a writer that is attached but slow.** Vehicle `unit`,
   class `contract`. A FIFO whose writer opens **before** the verb and
   writes its content after a delay: the whole content is read and the
   corpus imports. This is the row that discriminates the correct
   implementation from the two wrong ones — variant A hangs it and
   variant C refuses it, both measured — and without it "does not block"
   could be satisfied by a read that never waits for anything.
3. **`TC-IMP-86` — the sources a kind check would have broken, and the
   refusals that must not move.** Vehicle `unit`, class `contract`. Three
   legs: `/dev/fd/<n>` of an in-process `os.Pipe` imports (the
   process-substitution shape, reachable without a shell — measured at
   drafting); a missing path still refuses `not-found` with the message
   text **compared against an `os.ReadFile` control** rather than against
   a hard-coded string; a directory still refuses `not-found` likewise.
4. **Placement and skipping.** The FIFO rows need `mkfifo`, so they live
   in a test file carrying `//go:build unix` rather than a runtime
   `GOOS` check — the same mechanism the code under test uses, so the
   test cannot exist where the code it exercises does not.
5. **A throwaway end-to-end transcript, before and after.** The applier
   records the `mkfifo` + `import --file` run under a five-second bound
   against the **pre-amendment** binary (exit 142, no output, child still
   running) and against the applying commit (the empty-corpus refusal,
   exit 1, well inside the bound). The before half is the one that cannot
   be reconstructed later.
6. **Existing rows that must stay green and are NOT rewritten:** every
   `TC-IMP` row about the empty-corpus refusal and its message
   (`TC-IMP-41`–`TC-IMP-45`, `docs/v0-test-design.md:3163-3167`) and the
   UTF-8 door rows (`TC-IMP-69`–`TC-IMP-71`, `:3190-3192`). This
   amendment changes what the bytes are read **through**, never what is
   done with them.
7. **`make gates` exits 0 at the applying commit**, and `go test
   ./internal/verb/` exits 0 — the package the new files join.

## What this change does NOT do

- **It does not bound the size of what is read.** That is task **#187**
  (`.selftracked/dump.sql:555`), split from #84 for exactly this reason,
  and `--file /dev/zero` reads until memory exhaustion before and after
  this change. No `LimitReader`, no `MaxBytes`, no cap — measured absent
  at drafting and deliberately still absent.
- **It does not add, remove or reword a refusal.** The `not-found`
  refusal's message and the empty-corpus refusal's message are unchanged,
  and the error values feeding the first are byte-identical to
  `os.ReadFile`'s, which is measured rather than assumed.
- **It does not inspect the kind of the corpus file.** No `Stat`, no
  `Lstat`, no mode test — the rejected design, named so it is not
  re-proposed.
- **It does not touch any other read site.** `--file` is registered
  exactly once in this codebase (`internal/verb/import.go:50`,
  `fs.StringVar(&file, "file", "", "the corpus file to import (required)")`),
  and every other `os.ReadFile`/`os.Open`/`os.OpenFile` in `internal/` and
  `cmd/` reads a fixed `.selftracked/` path, the repository's own hook
  path, or `init`'s target `.gitignore` — enumerated in the evidence
  anchor. No other verb takes an operator-supplied file path, `load`
  included, whose `readTrackedDump` reads the fixed tracked-dump path
  (`internal/load/verb.go:142-144`).
- **It does not change `import`'s parsing, ordering, materialization,
  events obligations or counts line.** Nothing below `readCorpus` is
  aware that the open changed.
- **It does not change Windows behaviour.** The `!unix` file is today's
  `os.ReadFile`, stated rather than left to be inferred from the tag.
- **No schema change, no schema-version bump, no dump migrates, no new
  verb, no new flag, no `--json` document changes.**

## Consequences accepted

- **A writer that attaches after the open reads as an empty corpus.**
  This is the price of not waiting, and it is a real behaviour change, not
  a theoretical one: measured, a FIFO whose writer opened 0.5 s **after**
  the verb started returned 0 bytes in 21 µs and would refuse with the
  empty-corpus message. So `mkfifo f; selftracked import --file f &
  producer > f` is racy, while `mkfifo f; producer > f & selftracked
  import --file f` works (measured, 50 bytes). The refusal is loud, exits
  1, and names the file, so the failure is visible and retryable — which
  is why it is accepted over the alternative, a verb that hangs. §6.2's
  sentence states it rather than leaving an adopter to discover it.
- **A writer that attaches and then never writes still blocks the read,
  not the open.** Fork 1's conservative branch leaves this unfixed: the
  non-blocking open only ends the wait for a writer that never *attaches*;
  once one attaches, `io.ReadAll` blocks exactly as before if it never
  writes or closes. This is a read deadline gap, distinct from #187 (a
  size bound on an ongoing read, not a zero-growth stall), and it is not
  fixed by this amendment — a distinct task is filed at application time
  rather than folded into #187 or into this change.
- **`--file /dev/stdin` briefly toggles a flag on a descriptor the shell
  shares.** Measured on darwin: opening `/dev/stdin` does **not** create a
  new open file description — a parent that had read `line1` from a
  three-line file saw the child consume the remaining 12 bytes and got
  end-of-file on its next read. So `SetNonblock(fd, false)` is applied to
  a description the calling shell also holds. The net effect is to leave
  it **blocking**, which is its ordinary state and the state
  `os.ReadFile` relied on; a caller who had deliberately set `O_NONBLOCK`
  on that description would find it cleared. Accepted: the alternative is
  to not clear the flag, which is measured variant A (hangs) or C
  (refuses a slow writer).
- **Two files where there was one line.** `readCorpus`'s read now lives
  behind a build tag, so a reader of `import.go` must follow one hop to
  see how the corpus is opened. The comment at the call site and the
  helper's own comment both state the reason, and the alternative — a
  `runtime.GOOS` branch in one file — would compile `syscall.O_NONBLOCK`
  on platforms that do not define it.
- **The non-unix half is asserted by compilation, not by a test.** No CI
  leg runs windows, plan9, js or wasip1 tests; what is provable locally is
  that both files build for `windows/amd64` and `js/wasm`, which is what
  the evidence anchor records. The `!unix` body is `os.ReadFile`, so the
  claim being trusted is "today's code still does today's thing".
- **The gate suite gets three more unit rows and a `mkfifo` per FIFO
  row.** Both are cheap; the FIFO rows create their pipes under the
  test's own temporary directory and nothing outside it is touched.
- **Publication: nothing new is exposed.** The refusals name the corpus
  path the operator supplied, exactly as they did before; no descriptor
  number, no environment value and no machine identity reaches any
  message.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation.

1. **The exact open sequence.** The ruling says "non-blocking open then
   blocking read" and names neither the call nor the mechanism.
   Recommended: `os.OpenFile(file, os.O_RDONLY|syscall.O_NONBLOCK, 0)`,
   then `syscall.SetNonblock(int(f.Fd()), false)`, then `io.ReadAll` —
   the variant measured correct in the table above, and the only one of
   the three that keeps the `not-found` message byte-identical.
   `syscall.Open` plus `os.NewFile` **hangs** on a delayed writer on this
   host and must not be taken as the obvious reading of the ruling.
2. **Helper name and file names.** Recommended: `readCorpusFile` in
   `readcorpus_unix.go` / `readcorpus_other.go` beside `import.go`. Purely
   cosmetic; the `_unix`/`_other` pair is the shape the standard library
   uses and the tag, not the filename, is what selects.
3. **Whether the late-writer case gets its own row.** The three rows
   above are the ruling's own test list. Recommended: **add a fourth**,
   `TC-IMP-87`, pinning that a FIFO whose writer attaches after the open
   refuses with the empty-corpus message rather than waiting — it is the
   one behaviour this amendment *creates*, it is measured (0 bytes,
   21 µs), and an unpinned created behaviour is the thing a later reader
   files as a bug. If the owner prefers the ruling's list exactly, the
   behaviour is still stated in §6.2's sentence and in "Consequences
   accepted".
4. **Whether the `!unix` file gets a build-tagged test at all.**
   Recommended: **no test, a compile check instead** — the applier runs
   `GOOS=windows go build ./...` and records it, since a `!unix` test
   would need a `!unix` runner this project does not have and a test that
   cannot run is not a gate.
5. **Where the sentence sits inside §6.2's `import` cell.** Recommended:
   immediately after the empty-corpus and UTF-8 clauses it depends on, so
   "lands in the empty-corpus refusal" reads forward rather than back.
   Cosmetic; the cell is one paragraph.

## Forks for the owner

Neither is decided here. Each names this proposal's conservative branch,
which is the one the applier takes on silence.

1. **Should `--file` also stop reading forever from a source that never
   ends?** The non-blocking open fixes the pipe that has *no* writer. A
   pipe whose writer attaches and then never closes — `mkfifo f; sleep
   infinity > f &` — still blocks the read, now inside `io.ReadAll`
   instead of inside `open(2)`. That is a read deadline concern, not an
   open flag, and it is not what ruling C describes; it is adjacent to but
   distinct from #187, whose note covers only the unbounded-*size* half of
   an ongoing read (a cap on bytes read) and not a *zero-growth* stall — a
   `LimitReader` would not end a hang against a writer that attaches and
   then writes nothing at all. **Conservative branch, taken on silence:**
   land ruling C as written and leave the never-ending-writer stall
   unfixed here. It is not covered by #187, so it is not left to #187's
   disposition; instead a distinct task is filed at application time,
   titled "import has no read deadline: a writer that attaches to the
   corpus FIFO and never writes blocks import forever (adjacent to #187's
   size bound, not covered by it)". The alternative — a read deadline —
   changes an exit path the ruling said would not change and needs its
   own refusal token, which ruling C explicitly forbids here.
2. **Does the `/dev/stdin` flag toggle need a guard?** Because
   `/dev/stdin` shares the caller's open file description on darwin
   (measured), the helper clears `O_NONBLOCK` on a descriptor the calling
   shell also holds. The net state is the ordinary blocking one, so no
   caller in this repository's own flows is affected; a caller who had
   deliberately set the flag would find it cleared. A guard would mean
   reading the flag before the open and restoring it after, which is
   racy in its own right and buys a case nobody has reported.
   **Conservative branch, taken on silence:** no guard, and the behaviour
   stated in "Consequences accepted" so it is on the record rather than
   discovered.

## Evidence anchor

Measured 2026-08-29 against commit `dcf5957`. Every command below is
read-only with respect to this repository: the binary was built with `go
build` into the system temporary directory, every tracker instance used
was a throwaway `init` under that same directory, no `selftracked` write
verb ran against this repository's `.selftracked/`, no `sqlite3` ran at
all, and both task notes were read from the tracked `dump.sql` as text.
The temporary tree and the built binary were removed afterwards.

The blocking read, reproduced (macOS has no `timeout(1)`, so `perl`'s
`alarm` is the bound):

    $ mkfifo fifo.md
    $ perl -e 'alarm 5; system(@ARGV); exit($?>>8)' ./stbin import --file fifo.md
    exit=142                       # 128 + SIGALRM(14), no stdout, no stderr

The refusal a drained pipe lands in, and the one that must not move:

    $ ./stbin import --file empty.md
    {"error":{"code":"format","message":"empty.md: no md-table section was
      recognized, so no row was imported; …"}}                        [exit 1]
    $ ./stbin import --file /dev/null
    … the same `format` refusal …                                     [exit 1]
    $ ./stbin import --file nosuch.md
    {"error":{"code":"not-found","message":"cannot read nosuch.md: open
      nosuch.md: no such file or directory"}}                         [exit 1]
    $ ./stbin import --file .
    {"error":{"code":"not-found","message":"cannot read .: read .: is a
      directory"}}                                                    [exit 1]

The three open variants, against a FIFO whose writer attaches at once and
writes one second later (`( sleep 1; printf '## tasks\n' ) > f2 &`):

    A  syscall.Open O_NONBLOCK + os.NewFile, flag kept
       OPENED at 33.375µs, then killed at the 6 s bound        [exit 142]
    B  syscall.Open O_NONBLOCK + SetNonblock(false) + os.NewFile
       OPENED at 27.958µs, bytes=9 err=<nil> at 1.010118625s   [exit 0]
    C  os.OpenFile O_NONBLOCK, flag kept
       OPENED at 22.125µs, read f2: resource temporarily
       unavailable at 71µs                                     [exit 0]

The proposed sequence (`os.OpenFile` + `SetNonblock(false)` + `io.ReadAll`)
across every source kind:

    writer-less FIFO                bytes=0    err=<nil>            51.958µs
    FIFO, writer already attached   bytes=50   err=<nil>            1.588417ms
    FIFO, writer attaches at +1s    bytes=9    err=<nil>            1.013344375s
    FIFO, writer attaches at +0.5s
      AFTER the open                bytes=0    err=<nil>            21.583µs
    regular file                    bytes=50   err=<nil>            46.375µs
    /dev/null                       bytes=0    err=<nil>            31.708µs
    /dev/fd/63 (process subst.)     bytes=50   err=<nil>            29.625µs
    /dev/stdin (stdin a pipe)       bytes=50   err=<nil>            25.792µs
    /dev/fd/N of an in-process pipe bytes=9    err=<nil>            (unit-test shape)
    missing path                    open error "open nosuch.md: no such file
                                    or directory"                   21.292µs
    directory                       read error "read .: is a directory"
                                                                    57.042µs

The error texts, against an `os.ReadFile` control on the same paths:

    os.ReadFile   nosuch.md   "open nosuch.md: no such file or directory"
    proposed      nosuch.md   "open nosuch.md: no such file or directory"
    os.ReadFile   .           "read .: is a directory"
    proposed      .           "read .: is a directory"

`/dev/stdin` shares the caller's open file description on this host — the
parent read one line, the child read the remaining 12 bytes, and the
parent's next read returned end-of-file:

    $ { read -r a; echo "parent-first=$a";  <probe> /dev/stdin;
        read -r b; echo "parent-after=[$b]"; } < multi.txt
    parent-first=line1
    /dev/stdin bytes=12
    parent-after=[]

The two build-tagged files compile everywhere the tag partition sends
them, in a scratch module carrying both:

    $ go build ./...                              ok   (darwin/arm64)
    $ GOOS=linux   GOARCH=amd64 go build ./...    ok
    $ GOOS=windows GOARCH=amd64 go build ./...    ok
    $ GOOS=js      GOARCH=wasm  go build ./...    ok

Scope, measured rather than asserted. `--file` is defined once:

    $ grep -rn 'StringVar(&file' cmd internal
    internal/verb/import.go:50:  fs.StringVar(&file, "file", "", "the corpus file to import (required)")

Every non-test read site in `internal/` and `cmd/`, and what each reads:

    internal/dump/serialize.go:128      fixed .selftracked dump path
    internal/dump/verb.go:135           fixed .selftracked hash path
    internal/verify/r11.go:107          the repository's own hook path
    internal/verify/rules_fs.go:57,98   fixed dump / STATE.md paths
    internal/load/verb.go:144           fixed tracked-dump path
    internal/verb/prime.go:521,522      fixed dump / hash paths
    internal/verb/import.go:204         ← the corpus path, this amendment
    internal/verb/pipeline.go:358,359   fixed dump / hash paths
    internal/verb/gate.go:107           fixed .selftracked skip-marker path
    internal/migrate/gate.go:413        fixed .selftracked dump path
    internal/instance/instance.go:165   fixed .selftracked path
    internal/scaffold/scaffold.go:311   init's target .gitignore

The size bound #187 owns is absent before and after:

    $ grep -rn 'LimitReader\|MaxBytes' internal cmd test
    (no output)

Revisions and ids at drafting:

    docs/v0-spec.md:13                     revision 3.89
    docs/v0-spec.md:575                    "(rev 3.89) → this revision."
    docs/v0-spec.md:1492                   the `import` row in §6.2's catalog
    docs/v0-test-design.md:3               revision 33
    docs/v0-test-design.md:3104            §9.1 TC-IMP heading
    highest TC-IMP id                      TC-IMP-83
    docs/v0-entity-state-reference.md:3    revision 20
    .selftracked/dump.sql:452              task #84's row and its ruling
    .selftracked/dump.sql:555              task #187's row

The toolchain the measurements ran on: `go version go1.26.6 darwin/arm64`,
matching `go.mod:5` (`toolchain go1.26.6`) and `Makefile:9`
(`export GOTOOLCHAIN := go1.26.6`).

Code and files read this pass, in full or at the cited ranges:
`internal/verb/import.go` (`:44-56`, `:194-213`, `:215-245`, `:305-400`);
`internal/verb/import_test.go` (`:995-1062`, the `func Test` index);
`internal/load/verb.go` (`:130-150`); `internal/verify/r11.go`
(`:100-112`); `internal/scaffold/scaffold.go` (`:305-315`);
`internal/dump/serialize.go` (`:124-140`); `.golangci.yml` (`:1-60`);
`go.mod` (`:1-8`); `Makefile` (`:9`); `docs/v0-spec.md` (`:13`,
`:556-576`, `:1429`, `:1492`); `docs/v0-test-design.md` (`:3`, `:436-456`,
`:3104-3200`, `:3450-3470`); `docs/v0-entity-state-reference.md` (`:3`,
`:240-270`, `:3517-3546`);
`openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md` (whole
file, as the format template).

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0; and `GOOS=windows GOARCH=amd64 go build
   ./...` — exit 0, the `!unix` half's only provable claim.
2. `go test ./internal/verb/ -run Corpus` — exit 0, covering the new rows
   (the actual `-run` pattern is whatever the applier names the tests; the
   package run in 3 is the binding one).
3. `go test ./internal/verb/` — exit 0.
4. The **red proof** for `TC-IMP-84`: the same test run against the
   pre-amendment `readCorpus` — the bound fires and the test **fails**.
   Recorded as a transcript, not asserted; a hang-detector row that was
   never red against the hang proves nothing.
5. A throwaway transcript, under the system temporary directory, on a
   throwaway instance: `mkfifo fifo.md` then
   `perl -e 'alarm 5; system(@ARGV); exit($?>>8)' ./selftracked import
   --file fifo.md` — against the applying commit, the empty-corpus
   refusal (`{"code":"format"}`) at exit 1, well inside the bound; against
   the pre-amendment binary, exit 142 with no output and the child still
   running. Both halves recorded.
6. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed §13 counts quoted (also run by `make gates`;
   named separately because those counts are the rider's evidence).
7. `make gates` — exit 0.
8. `git diff --check` — exit 0 for whitespace.

Tracker evidence a fresh-context reviewer will look for: task **#84**
moved to its terminal status with a `status_note` naming this amendment
and the applying commit; task **#187** left **OPEN** and its note
unchanged, since nothing here closes it; a worklog row whose `gate` field
carries the exit-0 results of 1, 3, 6 and 7 above and whose `review` field
records the fresh-context re-run; and the spec's revision line
(`docs/v0-spec.md:13`) reading one revision higher than 3.89 with the
matching history entry.

## Application addendum (2026-08-29)

Proposal `6e444f4`; applying commit `db18600` — six files, 321 insertions,
9 deletions, three new (`git show --stat db18600`). Citations below are the
**landed** ones, re-derived from the committed files.

1. **The call site landed as specified.** `readCorpus` in
   `internal/verb/import.go` calls `data, err := readCorpusFile(file)`
   (`internal/verb/import.go:209`), replacing the single blocking call; the
   not-found refusal keeps `os.ReadFile`'s own error text unchanged, per the
   comment directly above the call.
2. **`readCorpusFile` landed as two new files, one per platform.**
   `internal/verb/readcorpus_unix.go` (`//go:build unix`) opens
   `O_RDONLY|syscall.O_NONBLOCK` (`:27`), clears the flag with
   `syscall.SetNonblock(int(f.Fd()), false)` (`:32`), then reads with
   `io.ReadAll(f)` (`:35`) — the three-step shape the proposal specified,
   each step's error returned raw. `internal/verb/readcorpus_other.go`
   (`//go:build !unix`) keeps the plain `os.ReadFile(file)` call, unchanged
   behaviour off unix.
3. **Four tests landed by name** in `internal/verb/import_fifo_test.go`:
   `TestImportFIFOWithoutWriterRefusesWithinBound` (TC-IMP-84, `:91`),
   `TestImportFIFOWithAttachedWriterImports` (TC-IMP-85, `:123`),
   `TestImportReadsNonRegularSourcesAndKeepsErrorTexts` (TC-IMP-86, `:168`),
   `TestImportFIFOLateWriterReadsAsEmpty` (TC-IMP-87, `:216`). Measured wall
   times: TC-IMP-84 0.02 s, TC-IMP-85 0.13 s, TC-IMP-86 0.02 s, TC-IMP-87
   0.01 s — all well inside TC-IMP-84's 2 s bound. The red proof (obligation
   4) ran the same test against the pre-amendment `readCorpus`: 2.46 s,
   the bound firing and the test failing, against a call that never returns
   on its own.
4. **`docs/v0-spec.md` 3.95 → 3.96**, status line (`:13`) and history entry
   (`:693-711`) matching the proposal's drafted text: the `import` row
   states the open/read split, the build tag, the writer-less-pipe-as-
   empty-corpus behaviour, and that no refusal code, message or exit changes.
5. **`docs/v0-test-design.md` rev 39 → rev 40** (`:3`). `TC-IMP-84`..
   `TC-IMP-87` (`:3233-3236`) landed as the hang-detector, the
   writer-attached-before-open discriminator, the three non-regular-source
   legs, and the after-open-writer pin, each citing `spec:§6.2 (rev 3.96),
   #84`. §13: **1707 cases**, `TC-IMP` row now **87** (`:3503`, `:3518`).
6. **`docs/v0-entity-state-reference.md` is untouched** — absent from
   `db18600`'s changed-file list, confirmed against `git show --stat
   db18600`; nothing in this amendment touches a card, state or invariant
   the reference describes.

**Judgement calls, disclosed:** the three `//nolint:gosec`/`//nolint:wrapcheck`
directives in `readcorpus_unix.go` (`:26`, `:29`, `:33`, `:35`) and
`readcorpus_other.go`, lint-driven and reasoned inline — the corpus path is
an explicit operator argument, and wrapping any of the three errors would
reword text the spec fixes as `os.ReadFile`'s own; the test corpus needed a
concrete `date` value, supplied in the fixtures; TC-IMP-85's writer attaches
through a parked read end rather than a live pipe write, matching the "writer
attached before the verb, content delayed" case as specified;
`GOOS=js GOARCH=wasm go vet ./...` fails on a pre-existing sqlite/libc
reason, proven identical against `HEAD` (unrelated to this change);
`GOOS=windows GOARCH=amd64 go build ./...` succeeds.

**Residue:** task **#206** (import has no read deadline — a writer that
attaches and never writes still blocks import forever; filed IN-REVIEW,
owner decides whether a timed-out read is a new refusal token or the
existing `format` refusal) and task **#187** (the unbounded-size half of
the same read, left OPEN and untouched, as stated in "What this change does
NOT do").

**Verification status.** Before/after transcript: pre-amendment binary
hangs, `perl -e 'alarm 5; …'` exits 142 after the 5 s bound with nothing on
either stream and the child still running; applied binary returns the
existing `{"code":"format"}` empty-corpus refusal in roughly 15 ms.
Independently verified; `make gates` exit 0. Task **#84** moved to DONE and
task **#206** filed IN-REVIEW via bookkeeping commit `16bf8a9` ("#84 DONE —
import-opens-the-corpus-before-it-reads-it landed end to end (db18600,
independently verified); read-deadline residue filed IN-REVIEW (#206)").
