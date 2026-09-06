# Change: import bounds the corpus it reads

Target: `docs/v0-spec.md` §6.2's verb catalog, the `import` row
(`docs/v0-spec.md:2040`), whose FIFO clause currently ends "the size of what
is read is bounded nowhere and is not this clause's subject" — that sentence
is replaced by a **stated byte bound and the refusal that names it**; and
`docs/v0-spec.md` §6.1's conventions (`:1758`), which gain **one** refusal
token, `too-large`. Revision bump: **revision next** at application time
(revision 3.110 is current at drafting, `docs/v0-spec.md:13`; the history's
last entry ends "(rev 3.110) → this revision." at `:1025`).

Code and files at application time:

- `internal/verb/import.go` — a package-level `corpusSizeCap` is declared
  beside `readCorpus`, and `readCorpus` (`internal/verb/import.go:202-218`)
  gains **one** refusal between the read and the UTF-8 judgement
  (`:213-216`). Nothing else in the function moves.
- `internal/verb/readcorpus_unix.go` — `io.ReadAll(f)` (`:35`) becomes a
  read through `io.LimitReader(f, corpusSizeCap+1)`. Its doc comment
  (`:19-24`) currently ends "The size of what is read is bounded nowhere,
  deliberately: that half of this read is a separate open task." — that
  sentence becomes false on landing and is rewritten.
- `internal/verb/readcorpus_other.go` — `os.ReadFile(file)` (`:14`) stops
  being `os.ReadFile`: it becomes `os.Open` plus the same bounded read. The
  error values are unchanged, because `os.ReadFile` **is** `os.Open`
  followed by a read to end — read this pass out of the toolchain's own
  source, `$(go env GOROOT)/src/os/file.go`:

      func ReadFile(name string) ([]byte, error) {
          f, err := Open(name)
          if err != nil {
              return nil, err
          }
          defer f.Close()

          return readFileContents(statOrZero(f), f.Read)
      }

Riders at application time: `docs/v0-test-design.md` (Revision 55 at
drafting, `docs/v0-test-design.md:3`) — two new rows in §9.1's `TC-IMP`
family (`docs/v0-test-design.md:3548`), the highest id in that family being
`TC-IMP-99` at drafting (`:3665`), so `TC-IMP-100`–`TC-IMP-101`; §13's
counts (`docs/v0-test-design.md:3960`, `| TC-EVENT | 50 | TC-IMP | 99 |`)
are recomputed by `scripts/check-test-design.py`, **never by hand**.
`docs/v0-entity-state-reference.md` (Revision 36 at drafting, `:3`) — **no
change, and this was checked rather than assumed**: `grep -n
"readCorpusFile\|corpus file\|bounded nowhere\|size of what is read\|byte
count\|LimitReader" docs/v0-entity-state-reference.md` returns **no hits**
this pass, so **no entity-reference row states the read's bound** and there
is no row for this change to correct. The reference's §10.1 mirror carries
one row per `import` obligation and one per reader-level refusal; whether
the new refusal earns a row there is the applier's call against the
document as it stands at landing, and the conservative reading is that it
does not — this refusal is a property of the read, not of a state the
reference describes.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity, no `--json` document changes and no `verify` rule moves. **One
new refusal token** — `too-large`, exit 1, verb-body class — which is the
one thing this change adds to a published surface and is argued for below
rather than assumed.

Status: **drafted, not accepted** · task **#187** ("import has no size
bound: a corpus source can be read until memory exhaustion",
`.selftracked/dump.sql:555`) · the owner's note on that task rules the shape
— "A cap is a plain fix with one refusal message" — and the split from #84
is recorded in the same note · review tier FULL (plan §5, D-EP7 — mandatory
for anything touching the spec) · **not yet applied**; the application
addendum at the end is reserved and is filled at landing.

The upstream ruling this inherits, quoted from the precedent proposal
(`openspec/changes/import-opens-the-corpus-before-it-reads-it/proposal.md:59-66`):

> Owner ruling 2026-08-13: option C - non-blocking open then blocking read
> at import.go:205, behind a unix build tag (~15 lines): a writer-less
> FIFO returns 0 bytes in ~70 microseconds (measured with a probe) and
> lands in the EXISTING empty-corpus refusal - no new refusal token;
> process substitution and /dev/stdin keep working (measured - a
> stat-based non-regular refusal would break both and was rejected).
> Tests: writer-less FIFO exits 1 within a timeout; --file with process
> substitution still parses. The unbounded-size half is #187.

Its last sentence is this proposal's whole subject. Everything that ruling
settled — the non-blocking open, the flag clear, the blocking read, the
writer-less FIFO landing in the existing empty-corpus refusal — is left
exactly as it landed.

Every line citation in this document is a **drafting-time** one, true
against commit `a1fe202` (`git rev-parse HEAD` →
`a1fe202ff2acafd5d24930a59e0b0ad787e249fa`, run this pass), every cited file
opened at the cited range in the same pass. Each is re-derived at application
time and the landed locations belong in the application addendum at the end.
Nothing outside this proposal's own directory was written by the drafting
that produced it, and no `selftracked` write verb, no `sqlite3` and no git
state-changing command ran against this repository.

## Why

### The read has no bound, and the spec says so in as many words

`readCorpusFile` on unix ends in an unbounded `io.ReadAll`
(`internal/verb/readcorpus_unix.go:35`):

    return io.ReadAll(f) //nolint:wrapcheck // os.ReadFile's own read error, verbatim

and off unix in an unbounded `os.ReadFile`
(`internal/verb/readcorpus_other.go:12-14`). The function's own doc comment
states the gap rather than hiding it (`internal/verb/readcorpus_unix.go:22-24`):

> The size of what is read is bounded nowhere, deliberately: that half of
> this read is a separate open task.

So does the specification, at the tail of the `import` row
(`docs/v0-spec.md:2040`):

> Off unix the platform's plain read stands, FIFO open semantics being a
> unix concern; the size of what is read is bounded nowhere and is not this
> clause's subject.

And so does the precedent proposal, twice
(`openspec/changes/import-opens-the-corpus-before-it-reads-it/proposal.md:69-74`
and `:625-628`), the second time as a measured before/after check. That
check still holds: `grep -rn 'LimitReader\|MaxBytes' internal cmd test`
returns **no output** (exit 1), run this pass. There is no cap at any
layer — not in the verb, not in the helper, not in the spec.

`--file` accepts any path, and the path is the operator's argument. A
corpus that is a hundred gigabytes, or a device that never ends, is read
into one `[]byte` until the allocator gives up. That is the defect: not a
policy about how large a corpus may be, but a door whose memory cost is a
function of something the door never looks at.

### A `Stat` pre-check is the design this row already rejected once

The obvious three-line fix — stat the file, refuse if its size exceeds a
cap — is the same shape the `import` row already considered and rejected
for the FIFO case (`docs/v0-spec.md:2040`):

> The **kind** of file is never inspected: a `Stat`-based refusal of
> non-regular files was considered and rejected because process
> substitution (`<(…)`) and `/dev/stdin` are supported corpus sources and a
> kind check would refuse both.

A size pre-check inherits the same defect for the same reason. A FIFO, a
`/dev/fd/<n>` from `<(…)` and `/dev/stdin` do not carry a meaningful
`st_size`: the number is zero or unrelated to what will be read, so a
`Stat`-based cap either waves through exactly the sources that can produce
unbounded content or refuses them outright. Both outcomes contradict a
sentence the spec already ships.

The bounded **read** has neither problem. `io.LimitReader(f, cap+1)` asks
nothing about the file's kind or its declared size; it stops after `cap+1`
bytes whatever the source is, and a result longer than `cap` is the refusal
condition. Regular file, FIFO, `/dev/stdin` and `<(…)` are covered by one
mechanism and by the same words. **The FIFO semantics #84 landed are
untouched**: the open still clears `O_NONBLOCK` before the read, a
writer-less pipe still yields zero bytes and still lands in the existing
empty-corpus refusal, and the rows that pin it — `TC-IMP-84`, `TC-IMP-85`,
`TC-IMP-86`, `TC-IMP-87` (`docs/v0-test-design.md:3650-3653`) — stay green
and are not rewritten.

### The cap is 64 MiB because the allocation must be finite, not because a corpus must be small

**67108864 bytes.** The number is chosen against one measured anchor and one
stated purpose.

The anchor: this repository's own tracker, self-hosted since S10, serialises
**whole** to 659050 bytes — `wc -c .selftracked/dump.sql` → `659050`, `git
hash-object` → `04f6a5b96c…`, both run this pass. That is every task, epic,
story, worklog row, event and path in the project, in the dump's SQL form,
which is more verbose than any corpus a reader would hand to `import`. The
cap is therefore **about two orders of magnitude above a complete tracker's
worth of content** (67108864 / 659050 ≈ 102).

The purpose: `import` is the one backfill door (`docs/v0-spec.md:1322`,
"the one backfill door is `import`, §6.2"). It exists to ingest an existing
record once, not to carry a recurring high-volume feed. A corpus that
legitimately exceeds 64 MiB is a corpus this door was never for.

So the bound is not a size policy dressed as a limit. It exists so that the
worst-case allocation of a verb reading an operator-supplied path is a
number a reader can find, and 64 MiB is chosen far enough above every real
corpus that no lawful use meets it. Fixture sizes did **not** drive the
value and are not argued from here.

### The number belongs in the spec because the refusal prints it

The refusal message names the cap, so the cap is published surface: an
adopter reads the number out of a message, a test pins the message, and a
change to the number is a change to what the tool says. The spec already
states numeric bounds of exactly this class — §4's identifier ceilings
(`docs/v0-spec.md:1292-1295`): "An epic slug is 1–64 runes of the kebab
grammar above; an artifact `class` is 1–64 runes and its `scope` 0–64 …; an
artifact relpath and a `path_dictionary` root are 1–512 runes." Those
numbers are in the spec because refusals name them. This one is in the spec
for the same reason.

### No existing refusal token covers "larger than a stated bound"

§6.1 does not carry a per-token catalogue; what it fixes is the **class** a
token belongs to and the exit code that follows. Each candidate was read
against its own defining text this pass:

- **`usage`** — `docs/v0-spec.md:1788-1791`: "`usage` in that exit-2 class
  means a malformed **invocation** the dispatcher refuses — arity, an
  unknown flag, leftover tokens, or a flag value no invocation of the verb
  could make valid". `import --file big.md` is a perfectly well-formed
  invocation; the argv is faultless and nothing about it is malformed. The
  same bullet narrows the fourth item further (`:1793-1798`) to "the argv
  guards the dispatcher owns", of which "`stale --since` is the one
  instance". A file's byte count is not an argv property at all.
- **`invalid`** — `docs/v0-spec.md:1799-1804`: named as the token a
  `config set` **VALUE** outside its key's domain carries — "A value that
  merely falls outside a **closed vocabulary or a stated value domain the
  verb body owns** … `create --status` given a terminal or unknown status,
  `list --status` given a non-status, and a `config set` VALUE outside its
  key's domain … `status`, `usage` and `invalid` respectively." The value
  `--file` carries is a path, and the path is in its domain: it exists and
  it is readable. What is out of bound is the content behind it, which is
  not the flag's value.
- **`format`** — has no defining sentence in §6.1 at all; it is defined by
  use in the `import` row (`docs/v0-spec.md:2040`), where every occurrence
  is a judgement about **what the corpus says**: an empty corpus, an
  unrecognised or mis-cased heading, a record hidden in a code block,
  bytes that are not valid UTF-8. Each of those is reached after something
  was read and understood. A file refused by size was never parsed, never
  had a section recognised, and may be a flawless md-table corpus; calling
  its refusal `format` would tell the reader to go looking for a defect in
  text that has none.
- **`not-found`** — `internal/verb/import.go:210-212`, and
  `docs/v0-spec.md:1908` for its other use: the file could not be read at
  all. Here it was read, and read successfully, up to the bound.

None fits by meaning, so this change adds **`too-large`** and states it in
§6.1's vocabulary. It is the **first new refusal token of the 2026-08-29
batch**: five landed history entries disclaim adding one explicitly — "no
new refusal token" at `docs/v0-spec.md:825`, `:877`, `:895` and `:959`, "no
new refusal code" at `:690` (the `git-mv-needs-a-tracked-file` entry), and
the #84 entry itself says "no refusal code, no message and no exit changes"
(`:700`), each read this pass — and this is the first door whose
condition no shipped token names. Adding a token is the heavier choice and
it is taken deliberately, not by default.

## What changes

### 1. §6.2 — the `import` row states the bound and the refusal

The last clause of the FIFO sentence (`docs/v0-spec.md:2040`) — "Off unix
the platform's plain read stands, FIFO open semantics being a unix concern;
the size of what is read is bounded nowhere and is not this clause's
subject." — keeps its first half and loses its second, and the following is
appended in the cell's house style (bold lead, amendment named
parenthetically, then the properties):

> Off unix the platform's plain read stands, FIFO open semantics being a
> unix concern. **What is read is bounded at 67108864 bytes (64 MiB)**
> (amendment `import-bounds-the-corpus-it-reads`): the corpus is read
> through a limit of one byte past that bound and a read that yields more
> than the bound is refused — `{"code":"too-large"}`, exit 1 — the message
> naming the corpus path (**bounded**, §11.1) and the bound in bytes, and
> nothing of the content. The bound is enforced by the **read**, never by a
> size or kind pre-check: the same `Stat` objection above applies to a size
> pre-check, since a FIFO, a `/dev/fd/<n>` from `<(…)` and `/dev/stdin`
> carry no meaningful declared size, so a bounded read is what covers every
> supported corpus source with one rule and one message. The refusal
> precedes the empty-corpus and UTF-8 judgements because it is a property of
> the read and not of the content — a corpus over the bound is refused
> whether or not it would have parsed. The message cannot name the file's
> actual size, the read having stopped at the bound; naming the bound is
> what tells the operator what to do. The bound exists to keep the door's
> allocation finite, not to police corpus size: `import` is the one backfill
> door (§10), and a corpus past 64 MiB is one it was not built for.

### 2. §6.1 — the token joins the vocabulary

One sentence, in §6.1's exit-code bullet (`docs/v0-spec.md:1785-1822`),
after the verb-body-refusal paragraph that ends at `:1808` and before the
`usage-names-a-code-not-an-exit-class` sentence at `:1809`:

> An input **larger than a bound the verb body states** is a verb-body
> refusal at exit **1** carrying the token `too-large` (amendment
> `import-bounds-the-corpus-it-reads`): the invocation was well-formed and
> the source was readable, so neither `usage` nor `not-found` names it, and
> nothing about the content was judged, so `format` does not either — the
> message names the bound rather than the value it could not finish
> reading.

### 3. The revision-history entry

`docs/v0-spec.md:1025` currently ends the history with "(rev 3.110) → this
revision."; the new entry is inserted in that place and the closing line
moves to the next free number. Proposed shape, matching the entries above
it:

> (rev 3.110) → `import` bounds the corpus it reads: the `import` row said
> in as many words that "the size of what is read is bounded nowhere", and
> the code matched it — an unbounded `io.ReadAll` on unix and a plain
> `os.ReadFile` off it, so `--file` pointed at an endless source read until
> the allocator gave up. What is read is now bounded at **67108864 bytes
> (64 MiB)** and a corpus over it is refused with the **new** token
> `too-large`, exit 1, the message naming the corpus path bounded and the
> bound in bytes and nothing of the content. The bound is enforced by the
> **read** and not by a `Stat` size pre-check, which is the design this row
> already rejected for the file's **kind**: process substitution and
> `/dev/stdin` carry no meaningful declared size, so only a bounded read
> covers every supported source with one rule. The deferral rev 3.96
> recorded — "The unbounded-size half of the same read is deliberately
> untouched" — is closed by this revision; the non-blocking open, the flag
> clear and the writer-less-pipe-as-empty-corpus behaviour it landed are
> unchanged. §6.1 gains the token and nothing else: no schema change, no
> schema-version bump, no new verb, no new flag, no `--json` document
> changes (`import-bounds-the-corpus-it-reads`, §6.2, §6.1; task #187,
> split from #84)
> (rev **next**) → this revision.

### 4. `internal/verb/import.go` — the cap and one refusal

The cap is declared once, package-level, beside `readCorpus`, so that both
build-tagged variants read the same number and a test can lower it:

    // corpusSizeCap bounds what the corpus door reads (§6.2). It is a var
    // and not a const for exactly one reason: the tests lower it, because
    // a test that allocated the real bound would allocate 64 MiB to prove
    // an off-by-one. Nothing else writes it.
    var corpusSizeCap = 64 << 20 // 67108864 bytes

`readCorpus` (`internal/verb/import.go:202-218`) gains one branch, between
the read and the UTF-8 judgement:

    data, err := readCorpusFile(file)
    if err != nil {
        return nil, refuse("not-found", "cannot read %s: %v", file, err)
    }
    if len(data) > corpusSizeCap {
        return nil, refuse("too-large",
            "%s is larger than the %d-byte corpus bound",
            bounded(file), corpusSizeCap)
    }
    if at, bad := textrules.InvalidUTF8(data); bad {
        …

Three properties are load-bearing:

1. **The refusal sits in `readCorpus`, above the UTF-8 check and above the
   reader selection**, for the reason its doc comment already gives about
   the checks around it (`internal/verb/import.go:193-201`): a size refusal
   is a property of the read, so it precedes every judgement about content.
   A corpus over the bound is refused whether or not it is valid UTF-8 and
   whether or not it would have parsed.
2. **`readCorpusFile` keeps returning raw OS errors and adds no refusal of
   its own.** It reads at most `corpusSizeCap+1` bytes and hands them back;
   the caller owns the judgement. This keeps the two build-tagged files free
   of `cli.CodedError`, keeps `not-found`'s text byte-identical, and puts
   the refusal where the other two already live.
3. **`bounded(file)`** (`internal/verb/tasks.go:1426-1432`, clipping at
   `editPrefix = 40` runes, `internal/verb/tasks.go:1410`) is applied to the
   path, per §11.1's render bound, which covers "argv token and stored value
   alike" (`docs/v0-spec.md:1763-1768`). The neighbouring `not-found`
   refusal quotes the path unbounded and is **not** touched here — see
   "Choices this ruling does not pin".

### 5. `internal/verb/readcorpus_unix.go` — the read gains a limit

`io.ReadAll(f)` (`:35`) becomes:

    return io.ReadAll(io.LimitReader(f, int64(corpusSizeCap)+1)) //nolint:wrapcheck // os.ReadFile's own read error, verbatim

Everything above it — the `O_NONBLOCK` open (`:27`), the `SetNonblock(…,
false)` (`:32`), the deferred `Close` (`:31`) — is unchanged. The doc
comment's last sentence (`:22-24`) is rewritten, because it becomes false:

    // Every error below is returned RAW, which is what the wrapcheck
    // directives record: os.OpenFile yields the same *os.PathError
    // os.ReadFile does, so the caller's not-found refusal keeps its shipped
    // text byte for byte, and any wrapping here would reword a message the
    // spec fixes. The read stops one byte past corpusSizeCap, so the
    // allocation is finite for every source kind; the caller refuses the
    // over-bound case, because the limit is a property of the read and the
    // refusal is a property of the verb.

(No `'` pairs in that comment, deliberately: gofmt rewrites them to typographic
quotes and the leak gate reads the result as non-ASCII.)

### 6. `internal/verb/readcorpus_other.go` — `os.ReadFile` stops being `os.ReadFile`

    //go:build !unix

    package verb

    import (
        "io"
        "os"
    )

    // readCorpusFile has no non-blocking variant off unix: FIFO open
    // semantics are a unix concern and syscall.O_NONBLOCK is not portable.
    // The read is os.ReadFile taken apart — os.Open plus a read to end,
    // which is what os.ReadFile itself does — so that the end can carry the
    // same one-byte-past-corpusSizeCap limit the unix half carries. The
    // error values are the ones os.ReadFile produced, open error and read
    // error alike, so no refusal message off unix changes.
    func readCorpusFile(file string) ([]byte, error) {
        //nolint:gosec // the corpus path is an explicit operator argument
        f, err := os.Open(file)
        if err != nil {
            return nil, err //nolint:wrapcheck // os.ReadFile's own open error, verbatim
        }
        defer func() { _ = f.Close() }()
        return io.ReadAll(io.LimitReader(f, int64(corpusSizeCap)+1)) //nolint:wrapcheck // os.ReadFile's own read error, verbatim
    }

`//go:build unix` covers aix, android, darwin, dragonfly, freebsd, hurd,
illumos, ios, linux, netbsd, openbsd and solaris; the `!unix` half therefore
carries windows, plan9, js and wasip1. The behavioural claim being made off
unix is "today's error texts, plus a limit", and it rests on the stdlib
source quoted at the top of this proposal rather than on an assertion.

## Test obligations

Rows land in `docs/v0-test-design.md` §9.1 (`:3548`); §13's counts
(`:3960`) are recomputed by `scripts/check-test-design.py`, **never by
hand**. The highest `TC-IMP` id at drafting is `TC-IMP-99` (`:3665`).

1. **`TC-IMP-100` — the bound, both sides of it.** Vehicle `unit`, class
   `contract`. The test lowers `corpusSizeCap` to a small value for its
   duration and restores it, so **no test allocates 64 MiB**. Two legs
   against a regular file: a file of exactly `corpusSizeCap` bytes is
   **accepted** by `readCorpus` and falls through to the next judgement
   (whatever the content makes it — empty, invalid UTF-8, or a corpus that
   imports); a file of `corpusSizeCap+1` bytes is **refused**
   `{"code":"too-large"}`, exit 1, the message naming the bound in bytes and
   the path, and naming no byte of content. A third leg asserts the read
   itself: `readCorpusFile` returns exactly `corpusSizeCap` bytes for the
   first file and exactly `corpusSizeCap+1` — not more — for a file much
   larger than the bound, which is what proves the limit is on the **read**
   and not merely on a check after it.
2. **`TC-IMP-101` — the bound reaches a source with no declared size.**
   Vehicle `unit`, class `contract`. The same over-bound content delivered
   through a `/dev/fd/<n>` of an in-process `os.Pipe` — the
   process-substitution shape, reachable without a shell, the same vehicle
   `TC-IMP-86` already uses (`docs/v0-test-design.md:3652`) — is refused
   `too-large` exactly as a regular file is. This is the row that
   discriminates a bounded read from a `Stat`-based cap: a size pre-check
   passes this leg silently, because the source declares no size.
3. **The #84 rows are cited, not duplicated.** `<(…)` and `/dev/stdin`
   still importing is already pinned by `TC-IMP-86`
   (`docs/v0-test-design.md:3652`, "the sources a kind check would have
   broken … `/dev/fd/<n>` of an in-process `os.Pipe` imports"), and the FIFO
   half by `TC-IMP-84`, `TC-IMP-85` and `TC-IMP-87` (`:3650`, `:3651`,
   `:3653`). All four **must stay green and are not rewritten** — this
   change alters how many bytes the read will take, never how the open
   behaves or what is done with the bytes.
4. **Placement.** The new tests go in `internal/verb/import_size_test.go`,
   **without** a build tag: `readCorpusFile` has the same signature in both
   variants, so one test file exercises whichever one the platform
   compiled. `make gates` runs on `ubuntu-latest` and `macos-latest`
   (`.github/workflows/ci.yml:36`), both of which satisfy `//go:build unix`,
   so **the unix variant is the one CI executes**; the `!unix` variant's
   only provable claim is that it compiles, which is a Verification item
   below and matches the precedent's own treatment of the same file.
5. **`test/expected-fail.txt`** carries **no case ids** today — its four
   lines are all `#` comments (`cat test/expected-fail.txt`, run this pass)
   — and this change adds none: both new rows land green in the applying
   commit. `python3 scripts/check-test-design.py --manifest
   test/expected-fail.txt` exits 0, and its recomputed §13 counts are
   quoted in the addendum.
6. **The document's own revision line moves.**
   `docs/v0-test-design.md:3` goes from "Revision 55, 2026-08-29" to
   **revision next**, and the "Revision 55 records the amendment …"
   paragraph (`docs/v0-test-design.md:815`) gains its successor entry
   naming this amendment, the two new rows and the four #84 rows left
   untouched — written as "Revision **next** records …" until the applier
   fixes the number.
7. **`make gates` exits 0 at the applying commit**, and `go test
   ./internal/... ./test/...` exits 0.

## What this change does NOT do

- **It does not inspect the corpus file's size or kind.** No `Stat`, no
  `Lstat`, no mode test, no `st_size` read — the design the `import` row
  rejected for the file's kind (`docs/v0-spec.md:2040`) and which this
  proposal rejects for its size, named here so it is not re-proposed.
- **It does not change the FIFO behaviour #84 landed.** The `O_NONBLOCK`
  open, the `SetNonblock(…, false)`, the writer-less pipe reading as zero
  bytes and landing in the existing empty-corpus refusal are all untouched,
  and `TC-IMP-84`–`TC-IMP-87` stay green.
- **It does not end a read that never grows.** A writer that attaches to a
  corpus FIFO and then never writes still blocks inside the read; a limit
  bounds bytes, not time. That is task **#206**, filed IN-REVIEW as the
  residue of the FIFO amendment
  (`openspec/changes/import-opens-the-corpus-before-it-reads-it/proposal.md:750-755`),
  and it is neither closed nor folded in here.
- **It does not reword any existing refusal.** `not-found`'s message, the
  empty-corpus messages (`internal/verb/import.go:331-341`) and the
  invalid-UTF-8 message (`:213-216`) keep their exact strings, and the error
  values feeding `not-found` stay `os.Open`'s and the read's own on both
  platforms.
- **It does not bound any other read.** `--file` is the only
  operator-supplied path any verb takes; every other read in `internal/`
  and `cmd/` reads a fixed `.selftracked/` path, the repository's own hook
  path, or `init`'s target `.gitignore` — the enumeration in the precedent's
  evidence anchor
  (`openspec/changes/import-opens-the-corpus-before-it-reads-it/proposal.md:610-623`).
  `firstCommitDate` (`internal/verb/import_dates.go`) shells out to git for
  commit dates and reads no corpus bytes; it is out of scope.
- **It does not change `import`'s parsing, ordering, materialization,
  events obligations or counts line.** Nothing below `readCorpus` learns
  that the read gained a limit.
- **No schema change, no schema-version bump, no dump migrates, no new
  verb, no new flag, no arity change, no `--json` document changes.**

## Consequences accepted

- **A new refusal token enters the vocabulary — the first of the
  2026-08-29 batch.** Five landed amendments in the current history state
  that no refusal token or code is added (`docs/v0-spec.md:690`, `:700`,
  `:825`, `:877`, `:895`, `:959`); this one cannot. The alternative was to
  stretch `format`
  over a case where nothing about the format was judged, which would tell an
  operator to look for a defect in text that may be flawless. A token is
  cheaper to carry than a message that misdirects.
- **A number enters the spec, and numbers age.** 67108864 is stated in
  §6.2 and printed by a refusal, so changing it later is an amendment, not
  a constant edit. That is the point: a bound a message names is published
  surface, exactly as §4's rune ceilings are.
- **A corpus over 64 MiB now fails where it previously succeeded** — if the
  machine had the memory for it. This is a real behaviour change and not a
  theoretical one. It is loud (exit 1, a message naming the bound), it names
  the path, and the operator's recourse — split the corpus, `import` being a
  batch door that can run more than once — is the same recourse the door's
  other refusals leave. Measured against this repository's own tracker, the
  whole dump is 659050 bytes, so the change is invisible to any corpus this
  project has produced.
- **The peak allocation is `corpusSizeCap+1` bytes, not `corpusSizeCap`.**
  `io.ReadAll` over a `LimitReader` of `cap+1` grows its buffer to hold the
  extra byte before the caller can refuse, so a hostile source still costs
  ~64 MiB once. That is the price of detecting the over-bound case without
  a size pre-check, and it is bounded, which is the whole objective. The
  **transient** peak is higher than that: this toolchain's `io.ReadAll`
  accumulates exponentially growing chunks and then allocates one
  perfectly-sized final slice and copies every chunk into it, so during that
  final copy both the chunks and the final slice are live and the peak
  reaches up to about `2×(corpusSizeCap+1)` — roughly 128 MiB — before the
  chunks become garbage. That factor is an **implementation detail of the
  toolchain's `io.ReadAll`**, not a property this change fixes, and it can
  differ across Go versions; what the change guarantees is that the peak is
  a bounded multiple of the cap rather than a function of the source. The
  order-of-magnitude claim is unchanged.
- **A cap-sized corpus is a bounded CPU cost, not a second vector.** The
  parser reached after the bound is linear in the input: `parseMdTable` walks
  the sections once (`internal/verb/import_mdtable.go:76`), and the two
  line-level passes under it — `refuseHiddenRecords`
  (`internal/verb/import_mdtable.go:145`) and `splitSections`
  (`internal/verb/import_mdtable.go:256`) — are each a single
  `strings.SplitSeq(doc, "\n")` walk, with no nested pass over the lines and
  no quadratic string accumulation. So bounding the bytes bounds the work
  that follows them.
- **`corpusSizeCap` is a package-level `var`, so the tests that lower it
  cannot run in parallel with each other.** `gochecknoglobals` is disabled
  in this repository with its reason stated (`.golangci.yml:26-29`), and
  `paralleltest` is already excluded for `_test.go`
  (`.golangci.yml:57`, `:73`), so neither is a new exception. A `const` plus an
  injected parameter would thread a size through two build-tagged files to
  buy a property no other test in this package has.
- **Off unix the read is no longer literally `os.ReadFile`.** The claim
  that its error texts are unchanged rests on `os.ReadFile` being `os.Open`
  plus a read to end, quoted from the toolchain source at the top of this
  proposal, and on compilation for `windows/amd64` and `js/wasm`. No CI leg
  runs a `!unix` test — the windows CI job runs only
  `./internal/dump/... ./test/determinism/...`
  (`.github/workflows/ci.yml:90`) — so this is the same trust the precedent
  accepted for the same file.
- **Publication: nothing new is exposed.** The refusal names the corpus
  path the operator supplied, bounded, and a constant. No byte of content,
  no descriptor number, no environment value and no machine identity
  reaches the message.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation.

1. **Where the refusal is raised.** The task note rules "a cap is a plain
   fix with one refusal message" and says nothing about which function
   raises it. Recommended: **`readCorpus` raises it, `readCorpusFile`
   returns `cap+1` bytes and no verdict** — it keeps `cli.CodedError` out of
   both build-tagged files, keeps the three refusals of this door in one
   place, and means the unit assertions split cleanly (`readCorpusFile`
   pins the truncation point, `readCorpus` pins the refusal). The
   alternative — refusing inside `readCorpusFile` — needs the refusal
   written twice, once per build tag, which is two copies of one message.
2. **`var` vs. a lowered cap injected as a parameter.** Recommended: the
   package-level `var`, lowered and restored by the test, so that no test
   allocates 64 MiB and no production call site grows an argument. See
   "Consequences accepted" for what it costs.
3. **Whether the over-bound case also gets an e2e txtar leg.**
   Recommended: **no.** A txtar fixture cannot lower `corpusSizeCap`, so
   the leg would need a real 67108865-byte file. `truncate -s` creates one
   sparsely in milliseconds (`/usr/bin/truncate` is present on this host,
   `command -v` this pass), but the gate would then read 64 MiB into memory
   on every run on every runner, and `truncate(1)` is not portable enough to
   rest a gate on. The unit rows assert the same contract at the same door
   for the cost of a few kilobytes. If the owner wants an end-to-end
   transcript anyway, the applier can record one under the system temporary
   directory as evidence without adding it to the suite.
4. **The exact message wording.** Recommended: `"%s is larger than the
   %d-byte corpus bound"` with `bounded(file)` and `corpusSizeCap`. The
   contract §6.2 fixes is what the message must name — the path bounded, the
   bound in bytes, no content — not this phrasing.
5. **Whether the neighbouring `not-found` refusal should also bound the
   path.** `internal/verb/import.go:211` quotes `file` unbounded, while
   §11.1's render bound covers argv tokens (`docs/v0-spec.md:1763-1768`).
   Recommended: **leave it alone here.** It is a real inconsistency, it is
   not this task's subject, and changing a shipped message's text under a
   size amendment would smuggle an unrelated behaviour change past the
   review that ratifies this one. If it is worth fixing it is worth a task.
6. **Whether §10.1 of the entity reference gains a row.** The reference
   states nothing about the read's bound today (grep quoted above).
   Recommended: **no row**, on the reading that this refusal is a property
   of the read rather than of a state the reference describes. The applier
   re-checks the document as it stands at landing.
7. **Where the §6.1 sentence sits.** Recommended: in the exit-code bullet
   after the verb-body-refusal paragraph (`docs/v0-spec.md:1808`), so it
   reads as one more instance of the class that paragraph defines.
   Cosmetic.

## Evidence anchor

Read and measured 2026-08-29 against commit `a1fe202`
(`git rev-parse HEAD` → `a1fe202ff2acafd5d24930a59e0b0ad787e249fa`). Every
command below is **read-only** with respect to this repository: no binary
was built against it, no `selftracked` write verb ran, no `sqlite3` ran at
all, no git state-changing command ran, and both the task row and the
tracked dump were read as text. Nothing outside this proposal's directory
was written.

The bound does not exist, before this change:

    $ grep -rn 'LimitReader\|MaxBytes' internal cmd test
    (no output, exit 1)

The two read sites, quoted from the files:

    internal/verb/readcorpus_unix.go:35   return io.ReadAll(f)
    internal/verb/readcorpus_other.go:14  return os.ReadFile(file)
    internal/verb/readcorpus_unix.go:22-24
        "The size of what is read is bounded nowhere, deliberately: that
         half of this read is a separate open task."

The call site and the refusals it already carries:

    internal/verb/import.go:209   data, err := readCorpusFile(file)
    internal/verb/import.go:211   refuse("not-found", "cannot read %s: %v", file, err)
    internal/verb/import.go:214   refuse("format", "%s is not valid UTF-8 …")
    internal/verb/import.go:230   refuse("usage", "import requires --file")
    internal/verb/import.go:331-341  refuseEmptyCorpus, the two `format` messages
    internal/verb/tasks.go:117    func refuse(code, format string, args ...any) error
    internal/verb/tasks.go:1410   const editPrefix = 40
    internal/verb/tasks.go:1426   func bounded(s string) string

The calibration anchor, measured:

    $ git hash-object .selftracked/dump.sql
    04f6a5b96ccc2b6c3ba21105c3642360860db50e
    $ wc -c < .selftracked/dump.sql
    659050

    67108864 / 659050 ≈ 102

The spec text this change edits or rests on, each opened at the cited line:

    docs/v0-spec.md:13        Status: DRAFT, revision 3.110
    docs/v0-spec.md:1025      "(rev 3.110) → this revision."
    docs/v0-spec.md:1292-1295 §4's rune ceilings (64 / 64 / 512)
    docs/v0-spec.md:1322      "the one backfill door is `import`, §6.2"
    docs/v0-spec.md:1758      "### 6.1 Conventions"
    docs/v0-spec.md:1763-1768 §11.1's render bound, "argv token and stored value alike"
    docs/v0-spec.md:1785-1791 exit classes; `usage` as a malformed invocation
    docs/v0-spec.md:1799-1808 the verb-body class; `status`, `usage`, `invalid`
    docs/v0-spec.md:1908      code `not-found` on an unresolved tracker root
    docs/v0-spec.md:1950      "### 6.2 Verb catalog"
    docs/v0-spec.md:2040      the `import` row (one cell), the clause replaced
    docs/v0-spec.md:690,700,825,877,895,959  landed entries disclaiming a new token/code
    docs/v0-spec.md:3206-3208 the render bound's own statement

The riders, at drafting:

    docs/v0-test-design.md:3       Revision 55, 2026-08-29
    docs/v0-test-design.md:815     "Revision 55 records the amendment"
    docs/v0-test-design.md:3548    "### 9.1 TC-IMP — import (the reference §10.1)"
    docs/v0-test-design.md:3650-3653  TC-IMP-84..87, the #84 rows that stay green
    docs/v0-test-design.md:3665    TC-IMP-99, the highest id in the family
    docs/v0-test-design.md:3960    "| TC-EVENT | 50 | TC-IMP | 99 |"
    docs/v0-entity-state-reference.md:3  Revision 36, 2026-08-29
    .selftracked/dump.sql:555      task #187's row

The entity reference states nothing about this read:

    $ grep -n "readCorpusFile\|corpus file\|bounded nowhere\|size of what is read\|byte count\|LimitReader" docs/v0-entity-state-reference.md
    (no output)

The expected-fail manifest holds no ids:

    $ cat test/expected-fail.txt
    # Expected-fail manifest (docs/v0-refactoring-testing-spec.md section 5): one
    # case id per line, `#` comments and blank lines ignored. Three states per
    # listed id: no authored test = outstanding (tolerated); an authored test that
    # FAILS = expected; one that PASSES = stale. A landing flips by DELETING its ids.

The gate matrix, and where the `!unix` half is and is not exercised:

    .github/workflows/ci.yml:36    os: [ubuntu-latest, macos-latest]        # gates
    .github/workflows/ci.yml:77    os: [ubuntu-latest, macos-latest, windows-latest]
    .github/workflows/ci.yml:90    go test ./internal/dump/... ./test/determinism/...

Lint posture relevant to the change (`.golangci.yml`): `default: all`
(`:7`), with `gochecknoglobals` disabled and its reason stated (`:26-29`)
and `wrapcheck` (`:70`), `gosec` (`:71`) and `paralleltest` (`:73`) excluded
for `_test.go` under the `- path: '_test\.go'` rule (`:57`). A named
`corpusSizeCap` also keeps the numeric literal out of every call site.

`os.ReadFile`'s definition, read from the toolchain in use
(`$(go env GOROOT)/src/os/file.go`), is quoted at the top of this proposal.
The toolchain: `go version go1.26.6 darwin/arm64`, matching `go.mod:5`
(`toolchain go1.26.6`) and `Makefile:9` (`export GOTOOLCHAIN := go1.26.6`).

Files read this pass, in full or at the cited ranges:
`internal/verb/readcorpus_unix.go` (whole, 36 lines);
`internal/verb/readcorpus_other.go` (whole, 15 lines);
`internal/verb/import.go` (`:190-259`, `:331-345`);
`internal/verb/tasks.go` (`:110-124`, `:1410`, `:1416-1437`);
`internal/verb/import_fifo_test.go` (`:1-20`);
`docs/v0-spec.md` (`:1-20`, `:1290-1301`, `:1758-1832`, `:1900-1919`,
`:2040`, `:3088-3105`, `:3195-3216`, `:1000-1026`);
`docs/v0-test-design.md` (`:1-5`, `:3548-3552`, `:3650-3653`, `:3660-3670`,
`:3960`); `docs/v0-entity-state-reference.md` (`:1-5`);
`.github/workflows/ci.yml` (`:20-45`, `:65-104`); `.golangci.yml`
(`:1-79`); `test/expected-fail.txt` (whole);
`openspec/changes/import-opens-the-corpus-before-it-reads-it/proposal.md`
(whole file, as the precedent and the format template).

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0; and `GOOS=windows GOARCH=amd64 go build
   ./...` — exit 0, the `!unix` half's only provable claim, matching the
   precedent's treatment of the same file.
2. `go test ./internal/verb/ -run Corpus` — exit 0, the two new unit legs
   (the actual `-run` pattern is whatever the applier names the tests; the
   package runs in 3 are binding).
3. `go test ./internal/... ./test/...` — exit 0.
4. The **red proof** for `TC-IMP-100`: the same test run against the
   pre-amendment `readCorpus` — the over-bound leg fails, there being no
   refusal to produce. Recorded as a transcript, not asserted.
5. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed §13 counts quoted (also run by `make gates`;
   named separately because those counts are the rider's evidence).
6. `make gates` — exit 0.
7. `git diff --check` — exit 0 for whitespace.

Tracker evidence a fresh-context reviewer will look for: task **#187**
moved to its terminal status with a `status_note` naming this amendment and
the applying commit; task **#206** left as it stands, since nothing here
closes it; a worklog row whose `gate` field carries the exit-0 results of 1,
3, 5 and 6 above and whose `review` field records the fresh-context re-run;
and the spec's revision line (`docs/v0-spec.md:13`) reading **revision
next** above 3.110 with the matching history entry, `docs/v0-test-design.md`
one revision above 55, and `docs/v0-entity-state-reference.md` unchanged at
36 unless the applier's own re-check of §10.1 says otherwise.

## Application addendum (2026-08-29)

Proposal `64b7287`; applying commit `c2ee48b` — 6 files, 283 insertions, 19
deletions (`git show --stat c2ee48b`). Bookkeeping `deb9e8f` (#187 DONE).
`selftracked show '#187' --json` at closing: `"status":"DONE"`, note
recording proposal `64b7287`, applied `c2ee48b`, spec 3.113, test-design rev
58, `io.LimitReader(cap+1)` in both `readCorpusFile` variants, cap
`67108864` bytes stated in §6.2, new §6.1 token `too-large`,
`TC-IMP-100..101`, critic round's B-1 (peak allocation ~2x transient) and
B-2 (linear parser) recorded, independently verified including a
67108865-byte sparse file refused and a 67108864-byte one passed through.

**The seven unpinned choices (§"Choices this ruling does not pin"), each
landed as its recommended outcome:**

1. **Refusal raised in `readCorpus`, `readCorpusFile` returns `cap+1`
   bytes and no verdict.** `internal/verb/import.go:226-228`: `if
   len(data) > corpusSizeCap { return nil, refuse("too-large", … ) }`,
   placed above the UTF-8 judgement. Both `readCorpusFile` variants only
   read and return —
   `internal/verb/readcorpus_unix.go:36-37`,
   `internal/verb/readcorpus_other.go:24-25` — neither constructs a
   `cli.CodedError`.
2. **`corpusSizeCap` is a package-level `var`, lowered and restored by the
   test.** `internal/verb/import.go:197`: `var corpusSizeCap = 64 << 20 //
   67108864 bytes`. `internal/verb/import_size_test.go:35-43`
   (`lowerCorpusCap`) sets it and restores it via `t.Cleanup` at `:42`.
3. **No e2e txtar leg, and no manual demo by the implementer.** The
   verifier ran the sparse-file demo independently: a 67108865-byte source
   was refused `too-large` at exit 1; a 67108864-byte source landed a
   `format` refusal (the size judgement itself passed).
4. **Message wording landed verbatim as recommended.**
   `internal/verb/import.go:227-228`: `"%s is larger than the %d-byte
   corpus bound"` with `bounded(file)` and `corpusSizeCap`.
5. **The neighbouring `not-found` message left unbounded.**
   `internal/verb/import.go:217`: `refuse("not-found", "cannot read %s:
   %v", file, err)` still quotes `file` raw, not `bounded(file)` —
   unchanged by this amendment, as recommended.
6. **No entity-reference row.** `docs/v0-entity-state-reference.md:3`
   stands at Revision 37, whose own scope note (`:623-625`) names only
   `the-discard-is-announced-only-once-nothing-can-refuse` (#186); this
   amendment added no row.
7. **The §6.1 sentence sits in the exit-code bullet after the verb-body
   paragraph.** `docs/v0-spec.md:1899-1902`: "An input **larger than a
   bound the verb body states** is a verb-body refusal at exit **1**
   carrying the token `too-large` …", placed after the `status`/`usage`/
   `invalid` verb-body paragraph and before the "verb-body refusal exits 1
   whatever JSON `code` token" sentence, as recommended.

**Additional applier choices, not among the seven, disclosed and
confirmed:** the test cap is `4097` bytes
(`internal/verb/import_size_test.go:33`, "larger than one page and not a
round power of two"); `TestImportCorpusSizeBoundOnSourceWithoutDeclaredSize`
(TC-IMP-101) skips itself where `/dev/fd` is absent
(`internal/verb/import_size_test.go:156-159`); and the `io.LimitReader`
call is split onto its own line in both variants —
`internal/verb/readcorpus_unix.go:36-37`,
`internal/verb/readcorpus_other.go:24-25` — for the `lll` line-length
linter.

**Red proof, §"Verification" step 4:** the implementer's report is that
removing the refusal branch (`internal/verb/import.go:226-228`) and
re-running `TestImportCorpusSizeBound` and
`TestImportCorpusSizeBoundOnSourceWithoutDeclaredSize` failed both
over-bound legs — the `readCorpus` leg got a `nil` error where a
`too-large` refusal was asserted, and the verb-surfacing leg got the
pre-existing `format` (empty-corpus) code instead. Recorded as the
implementer's report; not independently re-executed against pre-amendment
code by the verifier.

**Verification evidence, re-run:**

1. `make gates` — exit 0.
2. `GOOS=windows GOARCH=amd64 go build ./...` — exit 0.
3. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — `OK: 1774 cases, 28 prefixes`.

**Anchor note (not this amendment's doing):** during drafting the working
tree's `.selftracked/dump.sql` differed from the proposal's `a1fe202`
evidence anchor because task #214 had been filed in the interim (critic
finding A-1 on this pile) — a bookkeeping commit unrelated to this
amendment's own scope.
