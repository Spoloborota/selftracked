# Change: import gives up on a source that stops

Target: `docs/v0-spec.md` §6.1's conventions (`docs/v0-spec.md:1926`), which
gain **one** refusal token, `timeout`, on the precedent of `too-large`
(`:1976-1982`); and §6.2's verb catalog, the `import` row
(`docs/v0-spec.md:2214`), whose read clause gains the time bound it does not
state today. Revision bump: **revision next** at application time (revision
3.117 is current in the working tree at drafting, `docs/v0-spec.md:13`; the
history's last line is "(rev 3.117) → this revision." at `:1171`).

Code and files at application time:

- `internal/verb/import.go` — a package-level `corpusReadIdle` is declared
  beside `corpusSizeCap` (`:197`), and `readCorpus`
  (`internal/verb/import.go:208-235`) gains **one** refusal, above the
  `not-found` branch (`:217`) and therefore above the `too-large` branch
  (`:226-228`). Nothing else in the function moves.
- `internal/verb/readcorpus.go` — **new file, no build tag**: the chunked
  read loop that both build-tagged variants call, plus the sentinel error it
  returns when the source stops delivering.
- `internal/verb/readcorpus_unix.go` — the two lines that wrap and drain the
  descriptor (`:36-37`) become one call into that loop; the `O_NONBLOCK` open
  (`:28`) and the `syscall.SetNonblock` clear (`:33`) are untouched.
- `internal/verb/readcorpus_other.go` — the same two lines (`:24-25`) become
  the same call, so the bound is not a unix-only property.

Riders at application time: `docs/v0-test-design.md` (Revision 64 at
drafting, `docs/v0-test-design.md:3`) — three new rows in §9.1's `TC-IMP`
family (`:3754`), the highest id in that family being `TC-IMP-101` at
drafting (`:3873`, and `| TC-EVENT | 50 | TC-IMP | 101 |` at `:4172`); §13's
counts (`:4150-4172`) are recomputed by `scripts/check-test-design.py`,
**never by hand**. `docs/v0-entity-state-reference.md` (Revision 40 at
drafting, `:3`) — **no change, and this was checked rather than assumed**:
`grep -n "readCorpusFile\|LimitReader\|read deadline\|corpus read"
docs/v0-entity-state-reference.md` returns **no hits** this pass, so no
entity-reference row states anything about this read, and the same reasoning
`too-large` landed on (its choice 6) applies unchanged.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity, no `--json` document changes and no `verify` rule moves. **One
new refusal token** — `timeout`, exit 1, verb-body class — which is the one
thing this change adds to a published surface and is argued for below rather
than assumed. `grep -rn '"timeout"' internal cmd test docs/v0-spec.md`
returns **no output** at drafting: the token exists nowhere in the tool or
the specification today.

Status: **drafted, not accepted** · task **#206** ("import has no read
deadline: a writer that attaches to the corpus FIFO and never writes blocks
import forever") · review tier FULL (plan §5, D-EP7 — mandatory for anything
touching the spec) · **not yet applied**; the application addendum at the end
is reserved and is filled at landing.

The owner's ruling of 2026-08-30, recorded on the task and quoted here as the
ground of everything below: the refusal carries a **new** token, `timeout`,
added by a §6.1 amendment on the precedent of `too-large` (#187), because
neither the empty-corpus refusal nor `too-large` describes a read that
started and never finished; ruling C of #84 — no token for the **open** of a
writer-less FIFO — is untouched, this being the READ; reusing `format` was
put and rejected, as naming the wrong cause; and a live reproduction was a
precondition of drafting, now satisfied (below, and again in the Evidence
anchor). The **deadline value** and the **idle-versus-total** semantics were
left to this proposal and are stated here as reversible rulings, each with
its evidence, under "Choices this ruling does not pin".

This change was born in the FIFO amendment's own forks section
(`openspec/changes/import-opens-the-corpus-before-it-reads-it/proposal.md:490-507`),
which named the case, declined to fix it under ruling C, and filed the task:

> A pipe whose writer attaches and then never closes — `mkfifo f; sleep
> infinity > f &` — still blocks the read, now inside `io.ReadAll` instead
> of inside `open(2)`. That is a read deadline concern, not an open flag
> ... The alternative — a read deadline — changes an exit path the ruling
> said would not change and needs its own refusal token, which ruling C
> explicitly forbids **here**.

and again in the size amendment's "What this change does NOT do"
(`openspec/changes/import-bounds-the-corpus-it-reads/proposal.md:488-493`):
"a limit bounds bytes, not time."

Every line citation in this document is a **drafting-time** one, taken
against commit `557a11b` with two caveats stated rather than hidden: the
working tree carried an uncommitted `docs/v0-spec.md` (a sibling amendment of
the same pile mid-application) when the spec lines were read, and four
sibling proposal directories were untracked beside this one. The tree moved
under this drafting twice — the specification went from revision 3.116 to
3.117 between the first and second read of the same section — so **every
citation below is re-derived at application time**, and each edit site is
also identified by a quoted, greppable sentence so that a moved line number
cannot send the applier to the wrong place. Nothing outside this proposal's
own directory was written by the drafting that produced it, and no
`selftracked` write verb, no `sqlite3` and no git state-changing command ran
against this repository.

## Why

### The hang is reproduced, not inferred

Two shapes were run live against the built binary this pass, each in the
background under a watchdog (start, `sleep 15`, `ps`, `kill -9`), in a
throwaway instance outside this repository:

**(a) A FIFO whose writer attaches and never writes.** `mkfifo corpus.fifo;
sleep 60 > corpus.fifo &`, then `selftracked import --file corpus.fifo
--format md-table`. After 15 seconds the process was **still running**
(`ps` state `S`, elapsed `00:15`) and had written **zero bytes** to stdout
and **zero** to stderr. It was killed with `-9`; nothing else ends it.

**(c) Process substitution that delivers a partial corpus and then stops.**
`selftracked import --file <( printf '## tasks\n| id | title |\n|---|---|\n';
sleep 60 ) --format md-table`. Same outcome: still running after 15 seconds,
both streams empty, killed with `-9`. This is a second door onto the same
block — the bytes already delivered are held in `io.ReadAll`'s buffer and the
next `Read` never returns — and it matters because it needs no `mkfifo` and
no named path: any generator a shell can spawn reaches it.

**(b) The control, which is NOT this defect.** A fresh FIFO with no writer
ever attached returns immediately — measured at **exit 1 in 24 ms**, with the
existing empty-corpus `{"code":"format"}` refusal naming the file. That is
ruling C working exactly as #84 landed it, and this proposal leaves it alone.

The measured numbers for all three are in the Evidence anchor. The defect is
therefore not "a FIFO is dangerous" but something narrower and worse: **a
corpus source that is open and not delivering makes the verb wait forever,
silently, with no output on either stream and no exit code for the caller to
branch on.** A verb that neither answers nor fails is the one failure mode
this tool's exit-code contract cannot express.

### The byte bound cannot end a stall, and says so

`readCorpusFile` bounds what it reads at `corpusSizeCap+1` bytes on both
platforms (`internal/verb/readcorpus_unix.go:36-37`,
`internal/verb/readcorpus_other.go:24-25`). That bound is reached by **bytes
arriving**. A source that delivers nothing never approaches it, so
`io.LimitReader` cannot end the wait; the size amendment stated this in as
many words when it landed
(`openspec/changes/import-bounds-the-corpus-it-reads/proposal.md:488-493`):

> **It does not end a read that never grows.** A writer that attaches to a
> corpus FIFO and then never writes still blocks inside the read; a limit
> bounds bytes, not time. That is task **#206**.

Nor does anything else in the door. `readCorpus`
(`internal/verb/import.go:208-235`) has no `context.Context` at all: the only
one `import` builds is created **after** the read, at
`internal/verb/import.go:267` (`ctx := context.Background()`), by which point
the corpus is already bytes in memory. And a `context` would not help by
itself — `os.File.Read` is not cancellable through one.

### The only timeout this codebase has is a subprocess budget, not a read budget

`executeCriterion` (`internal/verb/criteria.go:50-51`) wraps each runnable
criterion in `context.WithTimeout(ctx, criterionTimeout)` with
`criterionTimeout = 5 * time.Minute` (`:42`). It is the wrong shape for this
door twice over. Its mechanism is `exec.CommandContext`, whose cancellation
the standard library integrates for it and which has no counterpart on a
plain file read. And its expiry mints **no token**: a timed-out criterion
folds into the ordinary FAIL return, which is a defensible answer for a check
that reports a verdict and an indefensible one for a verb that must tell its
caller why it produced nothing. Its number is also unpublished — the spec
says only "per-command timeout" — which is the second thing this change does
differently, and deliberately.

### No existing refusal token covers "a read that started and never finished"

§6.1 does not carry a per-token catalogue; it fixes the **class** a token
belongs to and the exit code that follows. Each candidate was read against
its own defining text this pass:

- **`usage`** (`docs/v0-spec.md:1956-1958`) — a malformed **invocation** the
  dispatcher refuses: arity, an unknown flag, leftover tokens, or a flag
  value no invocation of the verb could make valid. `import --file
  corpus.fifo` is a faultless invocation; nothing about the argv is
  malformed, and the source's behaviour is not an argv property.
- **`invalid`** (`docs/v0-spec.md:1966-1972`) — a value outside a closed
  vocabulary or a stated value domain the verb body owns. The value `--file`
  carries is a path, and the path is in its domain: it exists, it is
  readable, and it was successfully opened. What failed is not the value.
- **`format`** — has no defining sentence in §6.1 at all; it is defined by
  use in the `import` row (`docs/v0-spec.md:2214`), where every occurrence is
  a judgement about **what the corpus says**: an empty corpus, an
  unrecognised or mis-cased heading, a record hidden in a code block, bytes
  that are not valid UTF-8. Each is reached after something was read and
  understood. Here nothing was read to a conclusion, the content is unknown,
  and the corpus may be flawless — the operator would be sent to look for a
  defect in text that has none. This is the reading the owner rejected in as
  many words: `format` names the wrong cause.
- **`not-found`** (`internal/verb/import.go:217`) — the file could not be
  read at all. Here it was opened successfully and read partially; a
  `not-found` message would quote an OS error that never occurred.
- **`too-large`** (`docs/v0-spec.md:1976-1982`) — "an input **larger than a
  bound the verb body states**". The stalled source is not larger than
  anything; it may have delivered zero bytes. The token names a size, and a
  size is exactly what this refusal cannot report.

So this change adds **`timeout`** and states it in §6.1's vocabulary. It is
the second new refusal token of this line of work, `too-large` having been
the first, and it is taken on the same reasoning that one recorded: a token
is cheaper to carry than a message that misdirects.

### The bound is IDLE, not total

The deadline bounds the time **between two successive deliveries of bytes**,
not the duration of the whole read. Three reasons, in the order they bind:

1. **A live but slow source must keep working.** `TC-IMP-85`
   (`internal/verb/import_fifo_test.go:123-159`,
   `docs/v0-test-design.md:3857`) is the row that pins "a FIFO whose writer
   is attached is read to its end **however slowly it is filled**" — a
   phrase §6.2 itself uses (`docs/v0-spec.md:2214`). A total deadline puts a
   ceiling on the whole transfer, so it either flakes that contract or is set
   so high that it stops bounding the hang.
2. **It matches the defect.** The observed failure is zero progress, not slow
   progress; the task's own title is a writer that attaches and never writes.
3. **It is the semantics the operator can reason about.** "No byte for 30
   seconds" is a statement about the source; "the read took longer than 30
   seconds" is a statement about the corpus's size and the machine's
   throughput, which is not a property this door should be legislating.

The cost is stated with it: an idle bound cannot end a source that trickles
one byte every 29 seconds forever. That source is pathological rather than
slow, and bounding it is what `corpusSizeCap` already does — a trickle still
terminates at the byte bound.

### Thirty seconds, and the number is published

**`corpusReadIdle = 30 * time.Second`.** No source that delivers nothing for
thirty seconds is a corpus a session is waiting on: `import` is the one
backfill door (`docs/v0-spec.md:1490`), invoked by an agent or an operator
who is holding a terminal, and thirty seconds is already far past the point
at which a human concludes the tool is broken. The other number in this
codebase, `criterionTimeout`'s five minutes, is a **subprocess** budget sized
for a test suite (`internal/verb/criteria.go:39-42`, "long enough for a test
suite"); a read budget is not that, and copying the number would import a
justification that does not apply.

The number is **stated in the spec**, unlike `criterionTimeout`'s, for the
reason `too-large` published its 64 MiB: the refusal message names the bound,
so the bound is published surface — an adopter reads it out of a message, a
test pins the message, and a change to it is a change to what the tool says.
§4's rune ceilings and §6.2's 67108864 bytes are in the spec on exactly this
rule.

## What changes

### 1. §6.1 — the token joins the vocabulary

One sentence, in §6.1's exit-code bullet, immediately **after** `too-large`'s
sentence, which ends "the message names the bound rather than the value it
could not finish reading." (`docs/v0-spec.md:1982`), and **before** "a
verb-body refusal exits **1** whatever JSON `code` token it carries"
(`:1983`). Those two quoted sentences are the anchors; the line numbers are
re-derived at application time.

> A source that **stops delivering** while the verb body is reading it is a
> verb-body refusal at exit **1** carrying the token `timeout` (amendment
> `import-gives-up-on-a-source-that-stops`): the invocation was well-formed
> and the source was opened and read, so neither `usage` nor `not-found`
> names it; nothing about the content was judged, so `format` does not
> either; and nothing exceeded a size, so `too-large` does not — the message
> names the **idle** bound the read gave up at, not a duration of the whole
> read and not a byte count it never reached.

### 2. §6.2 — the `import` row states the time bound beside the byte bound

The read clause of the `import` cell (`docs/v0-spec.md:2214`) currently ends
its size half with "...`import` is the one backfill door (§10), and a corpus
past 64 MiB is one it was not built for." The following is appended
immediately after that sentence, in the cell's house style (bold lead,
amendment named parenthetically, then the properties), and before the code
block clause that begins "**A code block is data to this reader**":

> **What is read is also bounded in TIME, at 30 seconds of no delivery**
> (amendment `import-gives-up-on-a-source-that-stops`): the corpus is read in
> chunks, and a source that delivers no byte for 30 seconds is refused —
> `{"code":"timeout"}`, exit 1 — the message naming the corpus path
> (**bounded**, §11.1) and the idle bound, and nothing of the content or of
> how much of it had arrived. The bound is **idle and not total**: it
> measures the gap between successive deliveries, so a pipe whose writer is
> attached is still read to its end however slowly it is filled, which is
> the property the clause above states and this one must not withdraw. It
> covers the **read** only: the open is already non-blocking on unix, a
> writer-less pipe still yields zero bytes and still lands in the
> empty-corpus refusal, and no new token names that case. Bytes already
> received are **discarded** — a corpus is read whole or not at all, and a
> partially delivered corpus is not a smaller corpus. The two read bounds
> cannot both fire: the byte bound is reached only by bytes actually
> delivered, so a source that reaches it has by definition not been idle and
> the read returns at the limit for `too-large` to answer; the time bound is
> reached only when the read did not return at all. Off unix the same idle
> bound applies, the mechanism being a plain read loop rather than a platform
> facility.

### 3. The revision-history entry

`docs/v0-spec.md:1171` currently ends the history with "(rev 3.117) → this
revision."; the new entry is inserted in that place and the closing line
moves to the next free number. Proposed shape, matching the entries above it:

> (rev 3.117) → `import` gives up on a source that stops: the corpus read
> was bounded in bytes and in nothing else, so a source that was open and
> not delivering — a FIFO whose writer attaches and never writes, a `<(…)`
> generator that emits a partial table and then sleeps — held the verb
> inside `io.ReadAll` forever, with nothing on stdout, nothing on stderr and
> no exit code for the caller to branch on (both shapes reproduced live
> before this entry was written). The read is now bounded in **time** as
> well, at **30 seconds of no delivery**, and a source that stops is refused
> with the **new** token `timeout`, exit 1, the message naming the corpus
> path bounded and the idle bound and nothing of the content. The bound is
> **idle, not total** — it measures the gap between successive deliveries —
> because the same row promises a pipe with an attached writer is read to
> its end however slowly it is filled, and a total budget would have to
> break that promise or stop bounding the hang. It covers the **read**
> only: #84's non-blocking open, the flag clear and the
> writer-less-pipe-as-empty-corpus behaviour are unchanged, and the open
> still mints no token. The mechanism is a chunked read loop shared by both
> platforms rather than `os.File.SetReadDeadline`, which was measured on
> this door's own descriptor and returns `os.ErrNoDeadline`. §6.1 gains the
> token and nothing else: no schema change, no schema-version bump, no new
> verb, no new flag, no `--json` document changes
> (`import-gives-up-on-a-source-that-stops`, §6.2, §6.1; task **#206**, the
> residue of **#84**, owner-ruled 2026-08-30)
> (rev **next**) → this revision.

### 4. `internal/verb/import.go` — the bound, the sentinel and the refusal ordering

The bound is declared once, package-level, beside `corpusSizeCap` (`:193-197`
today), for the same reason and in the same pattern:

    // corpusReadIdle bounds the time the corpus door will wait between two
    // successive deliveries of bytes (§6.2). It is IDLE and not total: a
    // source that keeps delivering is read to its end however slowly it is
    // filled, which §6.2 promises and a total budget could not keep. It is
    // a var and not a const for exactly one reason: the tests lower it,
    // because a test that waited the real bound would take 30 seconds to
    // prove a refusal. Nothing else writes it.
    var corpusReadIdle = 30 * time.Second

`readCorpus` (`internal/verb/import.go:208-235`) gains one branch, **above**
the `not-found` refusal:

    data, err := readCorpusFile(file)
    // The stall refusal precedes the not-found refusal because the sentinel
    // arrives in the same slot as an OS error and is not one: the file was
    // opened, and read, and simply stopped delivering (amendment
    // import-gives-up-on-a-source-that-stops). The message names the idle
    // bound and the bounded path and nothing of the content -- not even how
    // many bytes had arrived, which is a fact about the source and not about
    // what the operator must do.
    if errors.Is(err, errCorpusStalled) {
        return nil, refuse("timeout",
            "%s delivered no byte for %s, so the corpus read gave up",
            bounded(file), corpusReadIdle)
    }
    if err != nil {
        return nil, refuse("not-found", "cannot read %s: %v", file, err)
    }
    if len(data) > corpusSizeCap {
        return nil, refuse("too-large", …)   // unchanged, unmoved
    }

Four properties are load-bearing:

1. **The refusal sits in `readCorpus`, not in the reader helper**, which is
   the placement `too-large` landed on and this reuses: `cli.CodedError`
   stays out of the build-tagged files, all four refusals of this door stay
   in one function, and the helper returns a plain sentinel it can build
   without knowing about refusal classes.
2. **It sits above `not-found`**, because the sentinel and an OS error share
   the error slot and the sentinel is not an OS error. Placing it after
   `not-found` would render every stall as `cannot read <path>: corpus read
   stalled`, which names the wrong class and quotes an internal string.
3. **`bounded(file)`** (`internal/verb/tasks.go:1426`, clipping at
   `editPrefix = 40` runes, `:1410`) is applied to the path, per §11.1's
   render bound, which §6.1 requires of every value a `message` quotes
   (`docs/v0-spec.md:1932`). This follows `too-large`'s landed message and
   not the neighbouring `not-found` one, which quotes the path unbounded and
   is deliberately left alone here for the reason `too-large` gave.
4. **`corpusReadIdle` renders itself.** `%s` on a `time.Duration` prints
   `30s` at the shipped value and `1s` under a test that lowers it, so
   the message and the test agree by construction and no literal is written
   twice.

The `too-large` branch (`:226-228`) does not move and is not rewritten. The
ordering between the two is settled by the mechanism rather than by a
priority rule, and the reason belongs in the code: the byte bound is reached
only by bytes actually delivered, so a source that reaches it has not been
idle, the read returns normally at `corpusSizeCap+1`, and the size branch
answers it exactly as it does today. A source that stalls **at or below** the
bound never reaches the size branch, because the read never returns. The two
conditions are therefore mutually exclusive at the point of judgement, and
`too-large` wins whenever both could be said to apply. A simultaneous
readiness of both `select` cases is a tie Go does not order, and it is not
reachable in practice — the byte bound's EOF arrives synchronously on the
delivery that fills the quota, and that delivery has just re-armed the timer —
so the tie is stated rather than defended against: either outcome is a correct
refusal of the same corpus, differing only in which of the two bounds it
names.

### 5. `internal/verb/readcorpus.go` — the chunked read loop (new file, no build tag)

    package verb

    import (
        "errors"
        "io"
        "os"
        "time"
    )

    // errCorpusStalled is the sentinel readCorpus turns into the timeout
    // refusal (§6.1, §6.2). It is a plain error and not a cli.CodedError so
    // that the read helpers stay free of refusal classes, exactly as the
    // size bound left them.
    var errCorpusStalled = errors.New("the corpus source stopped delivering")

    // corpusReadChunk is the read granularity. It is io.Copy's own buffer
    // size: large enough that a 64 MiB corpus is ~2048 iterations rather
    // than a syscall per line, small enough that the idle bound is checked
    // often enough to mean what it says.
    const corpusReadChunk = 32 << 10

    // readCorpusBytes reads f whole under two bounds -- corpusSizeCap bytes
    // and corpusReadIdle of silence -- and TAKES OWNERSHIP of f. The reading
    // goroutine owns the descriptor and closes it when its read finishes,
    // which is why the caller must not defer a Close of its own: closing a
    // descriptor another goroutine is parked in read(2) on is how a reused
    // fd number ends up under a live reader.
    //
    // The goroutine closes done AFTER that Close, and on every path where
    // the reader has finished -- EOF and a read error alike -- this function
    // waits for done before returning. So the descriptor is shut before the
    // caller gets its bytes, which is the guarantee today's synchronous
    // defer in readCorpusFile gives and this loop must not quietly drop. The
    // give-up path is the one that does not wait: the reader is parked in
    // read(2) there and will not reach the Close until the process exits.
    //
    // The loop exists because there is no portable read deadline for this
    // door. (*os.File).SetReadDeadline returns os.ErrNoDeadline on the
    // descriptor readCorpusFile produces -- measured on this platform for a
    // FIFO, a /dev/fd pipe and a regular file alike -- because the runtime
    // deliberately keeps files it opened out of the poller for these types
    // (see the darwin/BSD branch of newFile in the toolchain's own
    // os/file_unix.go, citing golang.org/issue/24164). A goroutine and a
    // timer need no such support and behave the same everywhere.
    //
    // Each chunk is COPIED out before it is sent. The buffer must not be
    // shared with the caller: after the idle bound fires the caller returns
    // while this goroutine may still be inside Read, and a shared buffer
    // would be a data race the race detector would find in the one run that
    // mattered least.
    func readCorpusBytes(f *os.File) ([]byte, error) {
        type chunk struct {
            b   []byte
            err error
        }
        ch := make(chan chunk, 1)
        done := make(chan struct{})
        go func() {
            // Closed here and only here: on the give-up path this goroutine
            // is parked in Read and the process is on its way out. done
            // closes after it (LIFO defers), so a receive means fd shut.
            defer close(done)
            defer func() { _ = f.Close() }()
            limited := io.LimitReader(f, int64(corpusSizeCap)+1)
            buf := make([]byte, corpusReadChunk)
            for {
                n, err := limited.Read(buf)
                c := chunk{err: err}
                if n > 0 {
                    c.b = append([]byte(nil), buf[:n]...)
                }
                // Blocks forever once the caller has given up, which is the
                // disclosed leak: it lasts until the process exits, and the
                // refusal above it is the last thing the process does.
                ch <- c
                if err != nil {
                    return
                }
            }
        }()

        var out []byte
        idle := time.NewTimer(corpusReadIdle)
        defer idle.Stop()
        for {
            select {
            case c := <-ch:
                out = append(out, c.b...)
                if c.err != nil {
                    // The reader has returned, so this cannot block: it
                    // waits only for the deferred Close above it.
                    <-done
                    if errors.Is(c.err, io.EOF) {
                        return out, nil
                    }
                    return nil, c.err
                }
                // Re-armed on every delivery: that is what makes the bound
                // idle rather than total. Go 1.23 made a Timer's channel
                // synchronous, so Reset needs no drain and cannot deliver a
                // stale tick (time.NewTimer's doc; go.mod says 1.25.0).
                idle.Reset(corpusReadIdle)
            case <-idle.C:
                // Partial bytes are dropped on the floor: a corpus is read
                // whole or not at all. done is NOT waited for here -- the
                // reader is parked in read(2), and waiting is the hang.
                return nil, errCorpusStalled
            }
        }
    }

Three notes the applier should not have to re-derive:

- **The byte bound moved, it did not change.** `io.LimitReader(f,
  int64(corpusSizeCap)+1)` is the same wrap the two build-tagged files carry
  today (`readcorpus_unix.go:36`, `readcorpus_other.go:24`), lifted into the
  one place that now reads. Its value, its `+1`, and the over-bound refusal
  it feeds are untouched, and `TC-IMP-100`/`TC-IMP-101` must stay green
  without edits.
- **The error values stay raw.** A read error that is not the sentinel is
  returned exactly as the platform produced it, which is what keeps
  `not-found`'s shipped text byte-identical and what `TC-IMP-86`'s
  `os.ReadFile` control leg pins.
- **`io.ReadAll` is gone from this door**, and with it the ~2x transient peak
  the size amendment disclosed (`import-bounds-the-corpus-it-reads`
  proposal, "Consequences accepted"): `append` growth over 32 KiB chunks has
  its own doubling, so the peak is the same order and no claim about it
  improves.

### 6. `readcorpus_unix.go` and `readcorpus_other.go` — one call each

Unix (`internal/verb/readcorpus_unix.go:26-38`): the open (`:28`), the
deferred close, and the `SetNonblock` clear (`:33`) are **unchanged in
behaviour**, except that the deferred `f.Close()` (`:32`) is removed and the
descriptor is handed to `readCorpusBytes`. The two error returns above it are
not symmetric and must not be written as if they were: the `SetNonblock`
error path (`:34`) has an open `f` and closes it **explicitly**, while the
`os.OpenFile` error path (`:30`) has nothing to close, no descriptor having
been produced. `:36-37` then become:

    return readCorpusBytes(f)

Off unix (`internal/verb/readcorpus_other.go:17-26`): the same two lines
become the same call and the deferred close (`:23`) is dropped the same way,
the handover being simpler still — the single error return above it (`:21`)
is an `os.Open` failure, so there too nothing is open to close. Both files
keep their doc
comments' first halves and lose the sentence about the read stopping one byte
past `corpusSizeCap`, which now describes a different function; each gains
one sentence saying the read is bounded in time as well as in bytes and that
`readCorpusBytes` owns the descriptor.

The result is that the idle bound is **not** a unix-only property, which is
the branch #84's platform gap could not take: nothing in the loop is a
syscall, a flag or a poller behaviour.

## Test obligations

Rows land in `docs/v0-test-design.md` §9.1 (`:3754`); §13's counts
(`:4150-4172`) are recomputed by `scripts/check-test-design.py`, **never by
hand**. The highest `TC-IMP` id at drafting is **`TC-IMP-101`** (`:3873`,
`:4172`), so the ids below are written as `TC-IMP-102`–`TC-IMP-104`
**tentatively**. They are **re-derived at application time by re-running the
max**, because at least one sibling amendment of the same pile adds `TC-IMP`
rows and lands ahead of this one; the applier takes the three consecutive
ids above whatever `grep -o 'TC-IMP-[0-9]*' docs/v0-test-design.md | sed
's/.*-//' | sort -n | tail -1` reports at that moment, and the ids in this
document are then wrong and are corrected, not preserved.

1. **`TC-IMP-102` — the idle bound, at the helper, both directions.** Vehicle
   `unit`, class `contract`. Placed in a **new file without a build tag**,
   `internal/verb/import_idle_test.go`, mirroring `import_size_test.go`: the
   loop is platform-independent, so one file exercises it wherever the suite
   runs, and the seam is `readCorpusBytes`. Every leg lowers `corpusReadIdle`
   to **1 s** through a `lowerCorpusReadIdle(t, d)` helper written in the
   `lowerCorpusCap` pattern (`internal/verb/import_size_test.go:37-43` —
   package `var`, saved, restored via `t.Cleanup`), so no test waits 30
   seconds and none of them is parallel. The lowered bound is **1 s and not
   the ~200 ms the legs strictly need**, on `TC-IMP-84`'s own stated
   principle (`internal/verb/import_fifo_test.go:87-90`): a row like this is
   a **hang detector, not a timing benchmark**, and a tight bound goes red on
   a loaded runner for reasons that have nothing to do with the door —
   doubly so here, where the suite runs under `-race` (`Makefile:36`), which
   stretches every gap it schedules. A stalling leg still costs ≈1 s. Four
   legs, over an `os.Pipe` whose write end the test controls (a real
   descriptor, since the helper takes an `*os.File`):
   (i) a writer that attaches and never writes → `readCorpusBytes` returns
   `errCorpusStalled` after roughly the lowered bound and **within** a 5 s
   test-side guard, and returns **no bytes**. This leg strands a reader, so
   the test **keeps the pipe's write end and closes it in `t.Cleanup`**,
   which is what lets the parked goroutine see EOF and exit before the test
   binary does;
   (ii) a writer that sends **six** chunks, each preceded by a **200 ms**
   pause, and then closes → the whole content comes back with a nil error.
   Six gaps of 200 ms under a 1 s bound is a **5× margin per gap**, and
   that ratio is what the leg is built on: it pins that the timer is re-armed
   on **every** delivery, so any number of gaps inside the bound is absorbed
   and the read finishes. At these numbers the leg also refutes a total
   budget by arithmetic — ~1.2 s of total elapsed time sits above the same
   1 s, so a total-budget bound would refuse this leg while the idle bound
   admits it, which is what lets the leg discriminate idle from total. The
   idle-versus-total choice is argued above ("The bound is IDLE, not total")
   and carried in the loop by its single `Reset` site;
   (iii) a writer that sends a partial corpus and then stops → the sentinel
   again, and the bytes already delivered are **discarded** (asserted against
   a marker the fixture plants, the way `TC-IMP-100` asserts content never
   reaches a message). As in leg (i), the refusal is observed within a 5 s
   test-side guard, and the test **keeps the pipe's write end and closes it
   in `t.Cleanup`** so the reader it strands sees EOF and exits before the
   test binary does;
   (iv) with `corpusSizeCap` also lowered, a writer that delivers
   `corpusSizeCap+1` bytes and then stops → **no sentinel**: the read returns
   exactly `corpusSizeCap+1` bytes, which is what leaves the over-bound case
   to `readCorpus`'s existing `too-large` branch and pins the ordering
   between the two bounds.
   Red against the pre-amendment tree by construction: `readCorpusBytes` does
   not exist, and the `io.ReadAll` it replaces returns from none of legs
   (i), (iii) or (iv).
2. **`TC-IMP-103` — the refusal an operator meets, on a FIFO.** Vehicle
   `unit`, class `contract`. Placed in `internal/verb/import_fifo_test.go`
   (`//go:build unix`), beside the four rows it must not disturb, reusing
   `newFIFO` (`:40`), `importPath` (`:59`) and `requireRefusal` (`:68`).
   With `corpusReadIdle` lowered to 1 s: a FIFO whose writer is attached
   **before** the verb and never writes → `import --file` refuses
   `{"code":"timeout"}` at exit 1, within an outer 5 s guard (a hang
   detector, as `TC-IMP-84`'s 2 s bound is, not a timing benchmark). The
   message must contain the file's base name and `corpusReadIdle.String()`,
   and must contain **no byte** of a marker the writer never sent — trivially
   true here, which is why leg (iii) of `TC-IMP-102` carries the discard
   assertion. The test closes its write end in `t.Cleanup` so the abandoned
   reader goroutine sees EOF and finishes before the binary exits.
3. **`TC-IMP-104` — the second door: a source with no name.** Vehicle `unit`,
   class `contract`, same file. A `/dev/fd/<n>` of an in-process `os.Pipe`
   whose writer emits a partial md-table corpus and then holds the pipe open
   → the same `timeout` refusal, showing that the bound is a property of the
   **read** and not of FIFOs: this is the process-substitution shape
   reproduced live as shape (c), reached without a shell, and it is the same
   vehicle `TC-IMP-86` (`:3858`) and `TC-IMP-101` (`:3873`) already use. The
   leg skips itself where `/dev/fd` is absent, as `TC-IMP-101`'s does. It
   runs with `corpusReadIdle` lowered to 1 s and observes the refusal within
   a 5 s guard, and because it too strands a reader it **keeps the pipe's
   write end and closes it in `t.Cleanup`**, so that goroutine sees EOF and
   exits before the test binary does.
4. **The four #84 rows and the two #187 rows are cited, not duplicated, and
   must stay green unedited.** `TC-IMP-84` (`:3856`) — a writer-less FIFO
   still returns at once with the empty-corpus refusal, no idle timer ever
   firing, because the first read returns EOF. `TC-IMP-85` (`:3857`) — the
   writer waits 100 ms, three orders of magnitude inside the shipped 30 s
   bound, and that test does **not** lower the var, so it is untouched by
   construction. `TC-IMP-86` (`:3858`), `TC-IMP-87` (`:3859`), `TC-IMP-100`
   and `TC-IMP-101` (`:3872-3873`) likewise. If any of them needs an edit,
   that is a signal the change did more than it claims, and the applier stops
   and says so rather than editing the row.
5. **`test/expected-fail.txt`** — this change adds no ids to it: all three
   rows land green in the applying commit. `python3
   scripts/check-test-design.py --manifest test/expected-fail.txt` exits 0
   and its recomputed §13 counts are quoted in the addendum.
6. **The document's own revision line moves.** `docs/v0-test-design.md:3`
   goes from "Revision 64, 2026-08-30" to **revision next**, and a successor
   paragraph joins the series at `:1001` (the current last entry, "Revision
   64 records the amendment ..."), naming this amendment, the three added
   rows, and the six neighbouring rows left untouched — written as "Revision
   **next** records ..." until the applier fixes the number.
7. **`make gates` exits 0 at the applying commit**, and the suite runs under
   `-race` (`Makefile:35-36`, `CGO_ENABLED=1 $(GO) test -race`), which is the
   check that matters most for a change that introduces a goroutine: the
   copy-per-chunk design exists to survive it.

## What this change does NOT do

- **It does not touch the open, or ruling C.** The `O_NONBLOCK` open
  (`internal/verb/readcorpus_unix.go:28`), the `SetNonblock` clear (`:33`),
  and the writer-less pipe reading as an empty corpus are all unchanged, and
  **no token is minted for the open**. The measured control (shape (b),
  Evidence anchor) shows there is nothing to fix there: the open returns
  immediately and the refusal is the existing `format` one.
- **It does not change `criterionTimeout`** (`internal/verb/criteria.go:42`),
  its five-minute value, its unpublished status, or the fact that a
  timed-out criterion mints no token. That door is a subprocess budget and is
  out of scope.
- **It adds no flag.** A `--timeout` (or `--read-timeout`) flag is named here
  as a **non-goal**: the bound is a build-time value published in the spec,
  and a per-invocation override would make the refusal's number unpinnable
  by any test and would hand the operator a way to reinstate the hang.
- **It changes no stdin door, because there is none to change.** `grep -rn
  'stdin' internal/verb/import.go cmd/selftracked/*.go` returns **no
  output** this pass, and no `--file -` special case exists: `-` is a
  literal path, and `/dev/stdin` and `/dev/fd/<n>` are ordinary paths that
  go through `readCorpusFile` like any other, so they are covered by the
  same loop, on the same terms, with no separate rule.
- **It does not make the read cancellable.** No `context.Context` is plumbed
  into `readCorpus`; `runImport`'s context is still created after the read
  (`internal/verb/import.go:267`). A caller's `Ctrl-C` behaves exactly as it
  does today.
- **It does not bound any other read.** `--file` is the only
  operator-supplied path any verb takes; every other read in `internal/` and
  `cmd/` reads a fixed `.selftracked/` path, the repository's own hook path,
  or `init`'s target `.gitignore`.
- **It does not change `import`'s parsing, ordering, materialization, events
  obligations or counts line**, and it reworded no existing refusal:
  `not-found`, `too-large`, the empty-corpus pair and the invalid-UTF-8
  message keep their exact strings.
- **No schema change, no schema-version bump, no dump migrates, no new verb,
  no new flag, no arity change, no `--json` document changes.**

## Consequences accepted

- **A legitimately slow source that pauses for more than 30 seconds is now
  refused where it previously succeeded.** This is a real behaviour change.
  It is loud (exit 1, a message naming the bound and the path), the
  operator's recourse is to make the source deliver or to write it to a file
  first, and the number is a one-line amendment away from being changed. The
  shapes it hits are generators that block on something slower than
  themselves — a network fetch inside a `<(…)` — and for those the honest
  answer is that `import` reads a corpus, it does not supervise a pipeline.
- **A second new refusal token enters the vocabulary.** `too-large` was the
  first of this line and recorded that a token is the heavier choice. The
  alternative here was `format`, which the owner rejected by name, and the
  reason is worth keeping: `format` sends the reader to look for a defect in
  a corpus that may be flawless and that the tool never finished reading.
- **A goroutine is abandoned on the give-up path, and it holds the
  descriptor.** It is parked in `read(2)`, it holds one 32 KiB buffer and one
  open file, and it ends when the process does — which, after a verb-body
  refusal, is immediately: the refusal returns up through `runImport` to the
  dispatcher, which exits 1. Closing the descriptor from the caller to hurry
  it along would be the worse bug, since a closed fd number can be reused
  while another goroutine is still reading it. **In tests the process does
  not exit**, so every test that strands a reader releases it in `t.Cleanup`
  by closing the write end, which is what `newFIFO`
  (`internal/verb/import_fifo_test.go:40-54`) already does for a reader
  parked in `open(2)`; `TC-IMP-102` legs (i) and (iii), `TC-IMP-103` and
  `TC-IMP-104` each state that obligation on their own row rather than
  inheriting it from this paragraph.
  **The give-up path is the only one that abandons anything.** The reading
  goroutine closes a `done` channel after its deferred `f.Close()`, and both
  terminal branches of the loop — EOF and a raw read error — wait on `done`
  before returning, so the descriptor is shut before the caller sees the
  bytes. That is the guarantee today's synchronous `defer f.Close()` in
  `readCorpusFile` gives, and the loop keeps it rather than trading it for a
  faster return; only the timer branch skips the wait, because waiting there
  is the hang.
- **The read is no longer one `io.ReadAll` call.** It is a loop with a
  channel and a timer, which is more moving parts than the line it replaces,
  and the reason is measured rather than stylistic: the mechanism that would
  have kept it a one-liner does not work on this door's descriptor (below).
  The peak allocation is unchanged in order — `corpusSizeCap+1` accumulated
  plus one chunk buffer, with `append`'s doubling in place of `io.ReadAll`'s.
- **The bound is idle, so a slow trickle is not bounded by it.** A source
  delivering one byte every 29 seconds is refused only when it crosses
  `corpusSizeCap`, which for a 64 MiB bound is a wait no operator will sit
  through. Bounding that shape needs a total budget, which costs the
  slow-writer contract §6.2 states; this proposal takes the trade in the
  direction the existing contract points, and says so.
- **Two bounds now govern one read**, and a reader of §6.2 must hold both.
  They are stated adjacently and the cell says explicitly that they cannot
  both fire, which is the cheapest form that ambiguity can take.
- **Publication: nothing new is exposed.** The refusal names the corpus path
  the operator supplied, bounded, and a constant. No byte of content, no
  count of bytes received, no descriptor number, no environment value and no
  machine identity reaches the message.

## Choices this ruling does not pin

The owner's ruling fixed the token, the amendment route and the scope
boundary. Everything below is this proposal's own call, listed with the
evidence behind it so that reversing one is a decision and not a rewrite.

1. **Idle rather than total semantics.** Evidence: `TC-IMP-85`
   (`internal/verb/import_fifo_test.go:123-159`) and the §6.2 sentence it
   pins, "read to its end however slowly it is filled"
   (`docs/v0-spec.md:2214`), which a total budget must either break or set
   so high it stops bounding the observed hang (measured at "still running
   after 15 s", shapes (a) and (c)). Reversal cost: the loop is the same, the
   timer is armed once instead of re-armed, and `TC-IMP-102` leg (ii)
   becomes an assertion of the opposite. Recommended: **idle**.
2. **Thirty seconds.** Evidence: there is no numeric precedent for a read of
   this kind — `criterionTimeout = 5 * time.Minute`
   (`internal/verb/criteria.go:42`) is a subprocess budget, and the two
   bounds in `import_fifo_test.go` (2 s at `:107`, 10 s at `:155`) are
   test-side hang detectors, not policy. Thirty seconds is chosen against
   the door's purpose (`import` is the one backfill door,
   `docs/v0-spec.md:1490`) rather than against a measurement, and no
   measurement could produce it. Reversal cost: one line of code, one number
   in §6.2, one in the history entry. Recommended: **30 s**.
3. **The bound covers the read only, and applies off unix too.** Evidence:
   the open cannot hang on unix (shape (b), measured in milliseconds; #84
   measured ~70 microseconds), so covering it would legislate a case that
   does not occur; and the loop needs no platform facility, so declining to
   apply it off unix would create a gap for no reason. Reversal cost: an open
   guarded by the same timer, which needs the open moved into a goroutine and
   gives the writer-less FIFO a second way to be answered — the case ruling C
   settled. Recommended: **read only, both platforms**.
4. **A goroutine and a timer, not `SetReadDeadline`.** This was **measured,
   not assumed** — see the Evidence anchor. `(*os.File).SetReadDeadline`
   returns `os.ErrNoDeadline` on the descriptor this door produces, for a
   FIFO, for a `/dev/fd` pipe and for a regular file, with the flag cleared
   through `Fd()` as the code does today and through `SyscallConn` as it
   could, and with the descriptor left non-blocking; the toolchain's own
   `os/file_unix.go` says why. Reversal is therefore not available on this
   platform without changing the open, which ruling C forbids. Recommended:
   **the loop**, with the abandoned goroutine disclosed above.
5. **The message wording.** Recommended: `"%s delivered no byte for %s, so
   the corpus read gave up"` with `bounded(file)` and `corpusReadIdle`. What
   §6.2 fixes is what the message must name — the path bounded, the idle
   bound, no content — not this phrasing. It is one sentence, it names the
   bound before the consequence, and it renders as `corpus.fifo delivered no
   byte for 30s, so the corpus read gave up`. Reversal cost: one format
   string in `readCorpus` and the substring assertions of `TC-IMP-103` and
   `TC-IMP-104`; §6.2 needs no edit, because it fixes what the message names
   and not how it says it.
6. **Where `readCorpusBytes` lives.** Recommended: a **new**
   `internal/verb/readcorpus.go` with no build tag, beside the two tagged
   variants it serves, so the three files that own this read sit together.
   The alternative is `import.go` beside `corpusSizeCap`; it is a placement
   preference and nothing depends on it. Reversal cost: a file move inside
   one package — no behaviour change, no test edit, no document edit beyond
   this proposal's own citations.
7. **The chunk size, 32 KiB.** Recommended as `io.Copy`'s own default. Larger
   chunks check the bound less often on a trickling source; smaller ones cost
   syscalls. Nothing in the contract depends on the number, and no test
   should assert it. Reversal cost: one constant, and nothing else — which is
   precisely why no test may assert it.
8. **Whether the entity reference gains a row.** Recommended: **no row**, on
   the reading `too-large` landed (its choice 6): this refusal is a property
   of the read, not of a state the reference describes. The grep quoted at
   the top shows the document says nothing about this read today; the applier
   re-checks it as it stands at landing. Reversal cost: one row in
   `docs/v0-entity-state-reference.md` plus that document's revision line and
   history entry.
9. **Whether `TC-IMP-85` gains an assertion that the idle bound did not
   fire.** Recommended: **no**. It already asserts a successful import, which
   is the same fact stated where a reader will look for it, and editing a
   #84 row under this amendment would blur which change owns it. Reversal
   cost: one assertion in `TestImportFIFOWithAttachedWriterImports` and the
   `TC-IMP-85` row's text — cheap in lines, but it edits a #84 row, which is
   the cost that matters.

## Evidence anchor

Read and measured **2026-08-30** against commit `557a11b`
(`git rev-parse HEAD` → `557a11bdcdeb4b2e1d6d30b52ac3a705bb3d688e`), with the
working tree carrying an uncommitted `docs/v0-spec.md` and four untracked
sibling proposal directories, all from other amendments of the same pile.
The tracked dump at that moment: `git hash-object .selftracked/dump.sql` →
`8564c1114213873df49fbe0cb551c6ffe3d9c22a`, `wc -c` → `682294`. **Rows
affected: none** — this is a behavioural fix at a read, and no row of the
dump records a source that is still open, so the usual count does not apply
and is flagged rather than silently omitted.

Every command below is **read-only** with respect to this repository: no
`selftracked` write verb ran against it, no `sqlite3` ran at all, no git
state-changing command ran, and the reproduction ran entirely inside a
throwaway instance under the system temporary directory, created by this pass
and removed by it.

**The `SetReadDeadline` experiment (the mechanism, decided by measurement).**
A standalone program outside this repository, built with the pinned toolchain
(`go version go1.26.6 darwin/arm64`, matching `Makefile`'s `GOTOOLCHAIN`),
constructed a FIFO with a writer attached and silent — the #206 shape — and
tried a 300 ms read deadline seven ways. Every variant that reproduces the
descriptor this door actually produces returned `os.ErrNoDeadline` **from
`SetReadDeadline` itself**, before any read:

    A  os.OpenFile(O_RDONLY|O_NONBLOCK) + syscall.SetNonblock(Fd(), false)
       -- the production sequence                            os.ErrNoDeadline
    B  the same open, flag cleared through SyscallConn (Fd() never called)
                                                             os.ErrNoDeadline
    C  the same open, left non-blocking (poller-managed)      os.ErrNoDeadline
    D  /dev/fd/<n> of an in-process os.Pipe, production seq   os.ErrNoDeadline
    E  a regular file, production sequence                    os.ErrNoDeadline
    F  B plus a writer that writes after 100 ms               os.ErrNoDeadline
    G  A plus a writer that writes after 100 ms               os.ErrNoDeadline

The reason is in the toolchain's own source, `os/file_unix.go`, in `newFile`,
quoted from the GOROOT in use:

    // In addition to the behavior described above for regular files,
    // on Darwin, kqueue does not work properly with fifos:
    // closing the last writer does not cause a kqueue event
    // for any readers. See issue #24164.
    if (runtime.GOOS == "darwin" || runtime.GOOS == "ios") && typ == syscall.S_IFIFO {
        pollable = false
    }

That branch runs for `kind == kindOpenFile` — that is, for exactly the files
`os.OpenFile` returns — and the same block excludes regular files and
directories on darwin and the BSDs. A file the runtime keeps out of its
poller has no deadline to set, which is what `os.ErrNoDeadline` says.

The one construction where the deadline **does** work was measured too, and
is not available here: `syscall.Open` + `os.NewFile` takes the
`kind == kindNewFile` path, skips the exclusion, and a 300 ms deadline then
fires as `os.ErrDeadlineExceeded` after 300 ms on the stalled FIFO (and a
writer delivering at 100 ms is still read). It is rejected because it changes
the **open**, which is precisely what ruling C settled and what the owner's
#206 ruling excluded from scope; because it opts a darwin FIFO into a poller
the standard library excludes it from on stated grounds; and because it would
still leave the regular-file and off-unix cases without a deadline, so a
second mechanism would be needed anyway. The chunked loop needs none of that
and behaves identically on every platform.

**The reproduction (the owner's precondition, re-run this pass).** Throwaway
instance under the system temporary directory, its path asserted non-empty
and equal to `$PWD` before anything was written, `selftracked init` exit 0.
Each import of a FIFO or a process substitution ran in the **background**,
followed by a 15 s wait, a `ps`, and a `kill -9`; every writer and every
import started was killed, `ps` showed no leftovers, and the directory was
removed and its absence confirmed. Results:

    (a) FIFO, writer attached, never writes
        still running after 15 s (ps state S, elapsed 00:15); stdout 0 bytes,
        stderr 0 bytes; ended only by kill -9
    (c) <( printf '## tasks\n| id | title |\n|---|---|\n'; sleep 60 )
        still running after 15 s (ps state S, elapsed 00:15); stdout 0 bytes,
        stderr 0 bytes; ended only by kill -9
    (b) FIFO with no writer ever (the control, ruling C's case)
        exit 1, elapsed 24 ms, the existing {"code":"format"} empty-corpus
        refusal naming the file -- not a hang, and not this change's subject

Shape (c) needed a shell with process substitution: the first attempt ran
under /bin/sh, which has none, and the shape was re-run under bash. That is
recorded because the failure was a harness defect and not a result.

**The code sites, quoted from the files:**

    internal/verb/import.go:197        var corpusSizeCap = 64 << 20
    internal/verb/import.go:208        func readCorpus(file string) ([]byte, error)
    internal/verb/import.go:215        data, err := readCorpusFile(file)
    internal/verb/import.go:217        refuse("not-found", "cannot read %s: %v", file, err)
    internal/verb/import.go:226-228    the too-large branch
    internal/verb/import.go:230-232    the invalid-UTF-8 branch
    internal/verb/import.go:249        data, err := readCorpus(file)
    internal/verb/import.go:267        ctx := context.Background()   // AFTER the read
    internal/verb/readcorpus_unix.go:28   os.OpenFile(file, os.O_RDONLY|syscall.O_NONBLOCK, 0)
    internal/verb/readcorpus_unix.go:33   syscall.SetNonblock(int(f.Fd()), false)
    internal/verb/readcorpus_unix.go:36-37  io.LimitReader(f, int64(corpusSizeCap)+1); io.ReadAll
    internal/verb/readcorpus_other.go:24-25 the same two lines off unix
    internal/verb/tasks.go:117         func refuse(code, format string, args ...any) error
    internal/verb/tasks.go:1410        const editPrefix = 40
    internal/verb/tasks.go:1426        func bounded(s string) string
    internal/verb/pipeline.go:36       refusal = 1
    internal/verb/pipeline.go:42       codeNotFound = "not-found"
    internal/verb/criteria.go:42       const criterionTimeout = 5 * time.Minute
    internal/verb/criteria.go:50-51    executeCriterion, context.WithTimeout
    internal/verb/import_size_test.go:33     const testCorpusCap = 4097
    internal/verb/import_size_test.go:37-43  lowerCorpusCap, t.Cleanup-restored
    internal/verb/import_fifo_test.go:40,59,68  newFIFO, importPath, requireRefusal
    internal/verb/import_fifo_test.go:91,123,168,216  TC-IMP-84..87
    Makefile:35-36                     CGO_ENABLED=1 $(GO) test -race
    .github/workflows/ci.yml:36        os: [ubuntu-latest, macos-latest]   # gates

The token does not exist yet:

    $ grep -rn '"timeout"' internal cmd test docs/v0-spec.md
    (no output)

There is no stdin door to change:

    $ grep -rn 'stdin' internal/verb/import.go cmd/selftracked/*.go
    (no output)

**The spec text this change edits or rests on**, each opened at the cited
line this pass:

    docs/v0-spec.md:13         Status: DRAFT, revision 3.117
    docs/v0-spec.md:1171       "(rev 3.117) → this revision."
    docs/v0-spec.md:1490       "the one backfill door is `import`, §6.2"
    docs/v0-spec.md:1926       "### 6.1 Conventions"
    docs/v0-spec.md:1932       a message quotes bounded by §11.1's render bound
    docs/v0-spec.md:1956-1972  usage / invalid, the verb-body class
    docs/v0-spec.md:1976-1982  too-large's defining sentence
    docs/v0-spec.md:1983       the sentence the new one is inserted before
    docs/v0-spec.md:2124       "### 6.2 Verb catalog"
    docs/v0-spec.md:2214       the `import` row (one cell)
    docs/v0-spec.md:3079       "## 10. Adopting on an existing project"

**§10 needs no mirror, and this was checked rather than assumed.** `grep -n
'too-large\|67108864\|named pipe\|without waiting for a writer'
docs/v0-spec.md` returns five hits — `:694` and `:1080-1081` in the revision
history, `:1978` in §6.1, `:2214` in §6.2 — and **none inside §10**
(`:3079` onward). §10's `import` obligations enumerate the content-side
refusals (the inserted-nothing refusal, the UTF-8 refusal, the code-block
refusal) and no read-side one: neither the FIFO open nor the byte bound is
mirrored there, so a time bound is not either, and adding one would be a new
obligation rather than a mirror.

**The riders, at drafting:**

    docs/v0-test-design.md:3        Revision 64, 2026-08-30
    docs/v0-test-design.md:1001     "Revision 64 records the amendment ..."
    docs/v0-test-design.md:3754     "### 9.1 TC-IMP — import (the reference §10.1)"
    docs/v0-test-design.md:3856-3859  TC-IMP-84..87, the #84 rows
    docs/v0-test-design.md:3872-3873  TC-IMP-100..101, the #187 rows
    docs/v0-test-design.md:4150     "## 13. Traceability"
    docs/v0-test-design.md:4157     "As of revision 64: 1788 cases across 28 prefixes"
    docs/v0-test-design.md:4172     "| TC-EVENT | 50 | TC-IMP | 101 |"
    docs/v0-entity-state-reference.md:3   Revision 40, 2026-08-30

    $ grep -n "readCorpusFile\|LimitReader\|read deadline\|corpus read" docs/v0-entity-state-reference.md
    (no output)

**The timer semantics the loop relies on**, quoted from the toolchain's
`time/sleep.go`: "As of Go 1.23, the channel is synchronous (unbuffered,
capacity 0), eliminating the possibility of those stale values", and, on
`Reset`: "as of Go 1.23, any receive from t.C after Reset has returned is
guaranteed not to receive a time value corresponding to the previous timer
settings". The module declares `go 1.25.0` (`go.mod:3`) with `toolchain
go1.26.6` (`:5`), so those semantics apply and the loop needs no drain.

**Files read this pass**, in full or at the cited ranges:
`internal/verb/readcorpus_unix.go` (whole), `internal/verb/readcorpus_other.go`
(whole), `internal/verb/import_fifo_test.go` (whole),
`internal/verb/import.go` (`:188-301`), `internal/verb/import_size_test.go`
(`:1-60`), `internal/verb/criteria.go` (`:35-65`), `internal/verb/tasks.go`
and `internal/verb/pipeline.go` (at the cited symbols); `docs/v0-spec.md`
(`:13`, `:1070-1095`, `:1158-1172`, `:1940-1992`, `:2214`, `:3120-3170`);
`docs/v0-test-design.md` (`:1-5`, `:860-880`, `:1001-1014`, `:3754-3760`,
`:3856-3873`, `:4150-4176`); `docs/v0-entity-state-reference.md` (`:1-5`);
`Makefile`, `.golangci.yml` and `.github/workflows/ci.yml` at the cited
lines; `$(go env GOROOT)/src/os/file_unix.go` and
`$(go env GOROOT)/src/time/sleep.go`; and both precedent proposals in full,
`openspec/changes/import-opens-the-corpus-before-it-reads-it/proposal.md` and
`openspec/changes/import-bounds-the-corpus-it-reads/proposal.md`.

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0; and `GOOS=windows GOARCH=amd64 go build ./...`
   — exit 0, the `!unix` half's only provable claim, matching both
   precedents' treatment of the same file.
2. `go test ./internal/verb/ -run Corpus` and `-run FIFO` — exit 0 (the
   actual `-run` patterns are whatever the applier names the tests; the
   package run in 4 is the binding one).
3. The **red proof** for `TC-IMP-102` and `TC-IMP-103`: the same tests run
   against the pre-amendment `readCorpusFile` — the stall legs do not fail,
   they **hang**, which is the defect, so the proof is recorded as a
   transcript of the test binary killed at its own guard rather than as a
   green/red flip.
4. `go test ./internal/... ./test/...` — exit 0, and `make test` (which adds
   `-race`) — exit 0. The race leg is not optional here: it is the check the
   copy-per-chunk design exists to pass.
5. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt` —
   exit 0, its recomputed §13 counts quoted in the addendum.
6. `make gates` — exit 0.
7. `git diff --check` — exit 0 for whitespace.
8. **A manual end-to-end run, recorded as a transcript under the system
   temporary directory and not added to the suite**: the shape (a)
   reproduction above, now answered. It runs under the **same watchdog idiom
   the reproduction used** — background, wait, `ps`, `kill -9` — and **never
   as a bare foreground import of a FIFO**, because the thing under test is
   whether the verb returns at all, and a foreground run of a broken build
   blocks the applier's shell with nothing to kill it:

       mkfifo f
       sleep 120 > f &                 # the writer that never writes
       selftracked import --file f --format md-table >out 2>err &
       pid=$!
       sleep 35                        # the 30 s bound plus margin
       ps -p $pid                      # MUST be gone; a hit is a failure
       kill -9 $pid 2>/dev/null        # safety net, not the expected path
       wait $pid; echo "exit $?"       # the refusal's own status
       cat err                         # {"code":"timeout"}, bound, path

   The pass condition is three-part: `ps -p $pid` finds nothing at 35 s, the
   status read from `wait` is **1**, and `err` carries `{"code":"timeout"}`
   with the bound and the bounded path and no content. The writer and any
   survivor are killed afterwards and `ps` is re-run to confirm none is left.

Tracker evidence a fresh-context reviewer will look for: task **#206** moved
to its terminal status with a `status_note` naming this amendment and the
applying commit; a worklog row whose `gate` field carries the exit-0 results
of 1, 4, 5 and 6 and whose `review` field records the fresh-context re-run;
the spec's revision line (`docs/v0-spec.md:13`) one revision above whatever
it reads at landing, with the matching history entry;
`docs/v0-test-design.md` one revision above 64 with three new `TC-IMP` rows
at the re-derived ids; and `docs/v0-entity-state-reference.md` unchanged
unless the applier's own re-check says otherwise.

## Application addendum

Proposal commit `6cf54a0`, applied at `a731813`, bookkept at `b90569a`.
Revisions: `docs/v0-spec.md` 3.121 → 3.122 (`:13`); `docs/v0-test-design.md`
69 → 70 (`:3`); `docs/v0-entity-state-reference.md` unchanged at 43 (`:3`,
checked, not assumed). The tentative ids `TC-IMP-102`–`104` were already
consumed by #195's comment-hiding rows (`docs/v0-test-design.md:4029-4031`,
`; #195`) by the time this change landed; the max-id re-run gave
`TC-IMP-113`–`115` (`:4040-4042`), landed under §9.1's new subsection "The
corpus read is bounded in time at a stated idle bound". §13: `python3
scripts/check-test-design.py --manifest test/expected-fail.txt` → `OK: 1816
cases, 28 prefixes`; manifest gains no id.

**Where each piece landed**, re-derived by grep this pass: the §6.1 sentence
sits in the `import` catalogue-row cell at `docs/v0-spec.md:2360`, not as a
separate §6.1 bullet — the row and the convention text were merged during
drafting's sibling amendments and the applier followed the merged shape; the
row's own time-bound clause ("What is read is also bounded in TIME") is the
same cell, same line; the history entry is `:1275-1297`, `(rev 3.121) → …`
through `(rev 3.122) → this revision.`. `corpusReadIdle` is declared at
`internal/verb/import.go:207`, `readCorpus` at `:218`, the stall branch at
`:233-236`. `readcorpus.go` is 109 lines; `errCorpusStalled` at `:13`,
`corpusReadChunk` at `:20`, the loop `readCorpusBytes` at `:50`.

**Choices, as landed**, each against the proposal's own list: (1) idle, not
total — `readCorpusBytes`'s single `idle.Reset` site, per landed leg (ii).
(2) 30 s shipped (`import.go:207`), lowered to 1 s only in tests. (3) READ
only, both platforms — the open and `SetNonblock` clear are byte-identical
to before. (4) goroutine + timer, not `SetReadDeadline` — the Evidence
anchor's seven-way measurement (`os.ErrNoDeadline` on every production
construction) stands unrevisited. (5) message
`"%s delivered no byte for %s, so the corpus read gave up"`, landed verbatim
at `import.go:234-236`. (6) new file `internal/verb/readcorpus.go`, no build
tag, landed as proposed. (7) chunk size 32 KiB (`readcorpus.go:20`),
unasserted by any test. (8) no entity-reference row — checked this pass,
none added. (9) `TC-IMP-85` untouched — `docs/v0-test-design.md` carries it
unedited at its pre-existing text.

**Deviations from the proposal's letter, disclosed:**

1. `lowerCorpusReadIdle(t)` (`internal/verb/import_idle_test.go:45`) takes no
   duration, against the proposal's `lowerCorpusReadIdle(t, d)`: every leg
   wants the same lowered bound, and a parameter fed one constant is what
   `unparam` fails lint on; `testCorpusReadIdle = 1 * time.Second` is a
   package-level const instead (`:33`).
2. `TC-IMP-113` (`TestImportCorpusReadIdleBound`,
   `internal/verb/import_idle_test.go:102`) carries all four legs of the Test
   obligations as one row, including leg (iv), the byte-vs-idle ordering leg
   ("the byte bound is reached, not the idle one") — the proposal's own text
   already folds all four under one id.
3. `TC-IMP-114` (`internal/verb/import_fifo_test.go:270-273`) imports the
   FIFO by its base name (`filepath.Base(path)`), not the full temp path,
   because `bounded` (`internal/verb/tasks.go:1410,1426`) clips at 40 runes
   and a `t.TempDir()` path routinely exceeds that, which would make the
   substring assertion depend on the runner's temp-dir length rather than on
   the refusal.

**Verifier evidence, nine PASS, independent pass 2026-08-30:** both hang
shapes (writer-attached FIFO, `/dev/fd` process-substitution generator) exit
1 with `{"code":"timeout"}` at ~30 s under the `mkfifo`/background/`ps`/
`kill -9` watchdog of the Verification section, a writer-less FIFO still
answers `{"code":"format"}` in ~22 ms (ruling C untouched), and a regular
file imports at exit 0. `go test ./internal/... ./test/... -race` exit 0;
`make lint` exit 0, two `//nolint:wrapcheck` removed from
`readcorpus_unix.go`/`readcorpus_other.go`'s old read lines and none added
in `readcorpus.go` or the two new test files. `GOOS=windows GOARCH=amd64 go
build ./...` exit 0; `make gates` exit 0.

Dump `git rev-parse b90569a:.selftracked/dump.sql | cut -c1-12` →
`60ac4e0d8460`. Date: 2026-08-30.
