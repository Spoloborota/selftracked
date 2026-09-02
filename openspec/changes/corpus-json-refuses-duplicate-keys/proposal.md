# Change: a JSON corpus with a duplicate key is refused

Target: `docs/v0-spec.md` §6.2's `import` catalog cell (the single long table row at
`docs/v0-spec.md:2433`), where the corpus-shape `format` refusals — invalid UTF-8, a
record hidden in a code block, a record hidden in an HTML comment — already sit, plus
the status line (`docs/v0-spec.md:13`) and the revision history's closing line
(`docs/v0-spec.md:1370`). Revision bump: **revision next** at application time (revision
3.125 is current in the working tree at drafting, `docs/v0-spec.md:13`) — stated as
"next" because two sibling S2 amendments land in the same batch. Riders:
`docs/v0-test-design.md` (`TC-IMP-119`; revision 72 at drafting,
`docs/v0-test-design.md:3`) and the code — `internal/verb/import.go` with its tests. No
schema change, no new refusal token, no new flag, no new dependency.

## Why

Task **#241**'s create event, in the tracked trail at `.selftracked/dump.sql:1847`,
states the finding from the 2026-08-31 import-verification round:

> Importer: duplicate JSON keys in a corpus are last-wins and pass
> DisallowUnknownFields; note: Latent defect, import-verification 2026-08-31 (code read:
> internal/verb/import.go:454, as reported). A corpus accidentally carrying the same key
> twice imports the second value silently. Candidate: a duplicate-key check at decode
> time; low severity, decide at triage.

**The code path is exactly as reported.** `parseJSON`
(`internal/verb/import.go:448-489`, re-opened in this session) builds a decoder, calls
`dec.DisallowUnknownFields()` (`:454` — the reported line) and then `dec.Decode(&c)`
(`:455`). `DisallowUnknownFields` rejects a key with no matching struct field; it says
nothing about a **known** field name appearing twice in one object, which
`encoding/json` resolves last-write-wins. A corpus whose task row carries `"status"`
twice imports the second value at exit 0, with no error and no warning.

**The spec never mentions duplicate keys.** Confirmed in the options research across
`docs/v0-spec.md`, `docs/migration-guide.md`, `docs/v0-test-design.md` and
`internal/verb/*.go`: zero hits for duplicate/repeated-key wording (research §3.1).
`DisallowUnknownFields` itself is documented only through its effects — the
unknown-field refusal contract in the `import` cell (`docs/v0-spec.md:2433`) and the
two-tier criteria redirect (`internal/verb/import.go:456-486`). So a duplicate-key
refusal adds scope the spec does not ask for, which is what makes this small fix an
amendment.

**The severity is low and the reason it still matters is stated.** The corpus is the one
backfill door (§10), the worklog it writes is append-only, and a wrong value that
arrives through a typo cannot be withdrawn by any verb — the same argument the
`worklog-exists` and code-block clauses already turn on.

## What changes

1. **A pre-pass walks the corpus before it is decoded.** In `parseJSON`, after the
   `looksJSON` guard (`internal/verb/import.go:449-451`) and **before** `dec.Decode(&c)`
   (`:455`), a helper walks the raw bytes once with `encoding/json`'s `Decoder.Token()`
   API, keeping a **stack** of per-object key sets — a stack because the corpus nests
   objects inside arrays (`epics[].criteria[]`, `worklog[].increments[]`), and the same
   key name in a sibling or a nested object is lawful. The first key repeated **within
   one object** is the refusal.
2. **The refusal reuses `format`.** `{"code":"format"}`, exit 1, whole corpus rejected
   before any row is read — matching the seven other `format` refusals in this file
   (`internal/verb/import.go`) and the spec's own stated reason for not minting a token
   here: "`format` already names a corpus the reader cannot take as data"
   (`docs/v0-spec.md:2433`, the HTML-comment clause). This sits inside the **reader**,
   which is where `format` belongs — the sibling amendment
   `worklog-mixed-increments-shape-is-refused` takes `usage` for a decoded row whose
   fields contradict each other, and the two together keep the reader/verb division the
   cell already draws. Exit 1 is every importer refusal's status (`refuse`,
   `internal/verb/tasks.go:117-119`; `refusal = 1`, `internal/verb/pipeline.go:36`).
3. **The message: the key, bounded, and where it was.** `invalid import JSON: duplicate
   key "<key>" in <path>` — the key **bounded** (`bounded`,
   `internal/verb/tasks.go:1426`), for the same reason the unknown-field refusal bounds
   its key: a JSON key has no length limit and the message is read by an agent, so an
   unbounded echo lets a corpus paste an arbitrary payload into that agent's context
   (`internal/verb/import.go:462-467`). **The path is included**, because the pre-pass
   already holds the stack it is built from: object keys and array indices, rendered as
   `tasks[2]` or `epics[0].criteria[1]`, and as `the top-level object` at the root.
   Nothing further is promised — in particular the message does **not** claim a byte
   offset or a line number.
4. **No new dependency and no toolchain experiment.** `go.mod` pins `go 1.25.0`
   (`go.mod:3`) and toolchain `go1.26.6` (`go.mod:5`); `encoding/json/v2`, which would
   answer this natively, exists in that toolchain only behind `GOEXPERIMENT=jsonv2` and
   outside the Go 1 compatibility promise (research §3.2), so it is rejected here — a
   build-system-wide decision is not the price of a low-severity decode gap. The
   pre-pass uses `Decoder.Token()`, stable stdlib, and adds no module requirement.

## What does not change

- **The md-table reader.** It parses no JSON, so nothing about it changes and no clause
  is written for it.
- **`DisallowUnknownFields` and the two-tier unknown-field redirect**
  (`internal/verb/import.go:454`, `:456-486`) stay exactly as they are; the pre-pass
  runs before them and answers a different question. A corpus with both a duplicate key
  and an unknown key now meets the duplicate-key refusal first — stated, because it is
  an observable ordering.
- **Every currently-accepted corpus stays accepted.** No fixture in the suite carries a
  duplicate key (research §3.3), so this is purely additive.
- **No schema change, no schema-version bump, no new verb, no new flag, no new refusal
  token, no exit-code change, no `verify` rule.**
- **The cost is one extra linear pass** over bytes already in memory, inside a door
  already bounded at 64 MiB and a 30 s idle read (`docs/v0-spec.md:2433`). It is not
  optimised away, and the clause does not pretend it is free.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §6.2 — the `import` cell

Appended at the end of the cell (`docs/v0-spec.md:2433`), immediately after the
code-block and HTML-comment clauses, which is where this cell's corpus-shape `format`
refusals already live. Before, the cell's closing sentence:

> A comment that opens and closes on **one line** is that one line's block, and a heading or a row written on it is not hidden by it: the reader's heading grammar requires the line to begin with `## ` and its row grammar a leading `\|`, so `<!-- ## tasks -->` is read as neither and keeps the refusal it already meets. |

After (the same sentence, then the new clause, the cell's closing `|` moving to the
end):

> A comment that opens and closes on **one line** is that one line's block, and a heading or a row written on it is not hidden by it: the reader's heading grammar requires the line to begin with `## ` and its row grammar a leading `\|`, so `<!-- ## tasks -->` is read as neither and keeps the refusal it already meets. **A JSON corpus may not repeat a key inside one object** (amendment `corpus-json-refuses-duplicate-keys`): the JSON reader walks the corpus once before it decodes it, keeping a stack of the keys seen in each open object, and the first key repeated **within the same object** is refused — `{"code":"format"}`, exit 1, before any row is read — the message naming the duplicated key (**bounded**, §11.1 — a corpus-supplied token never reaches a refusal message unbounded) and the object it was found in, rendered from that stack as a path such as `tasks[2]` or `epics[0].criteria[1]`. The stack is what makes the rule correct rather than merely strict: the same key name in a sibling or a nested object is lawful and stays lawful. The decoder alone cannot answer this — the unknown-field gate rejects a key with **no** matching field and says nothing about a **known** field written twice, which the standard decoder resolves last-wins, so a typo'd corpus imported its second value at exit 0 with nothing on either stream. **No new refusal token**: `format` already names a corpus the reader cannot take as data, and a repeated key is exactly that — the file admits two answers to one question and the reader may not pick one. The check belongs to the **JSON reader**, not above the reader selection: a repeated key is a JSON construct the md-table reader has no concept of, the mirror of the code-block rule's placement inside the md-table reader. Its cost is one extra linear pass over bytes already read, inside a door already bounded at 64 MiB and at 30 seconds of idle read. |

### 2. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: "revision 3.125" → the next revision. The history's closing line
"(rev 3.125) → this revision." (`docs/v0-spec.md:1370`) becomes, in the established
shape (`<prev>` being the revision this one follows):

> (rev \<prev\>) → a JSON corpus with a duplicate key is refused: the importer's decoder
> rejects a key with no matching field and says nothing about a **known** field written
> twice, which `encoding/json` resolves last-wins — so a corpus that carried `"status"`
> or `"title"` twice in one object imported its second value at exit 0, with no error,
> no warning and nothing for `verify` to read afterwards, the first value having reached
> no column. The JSON reader now walks the corpus once **before** it decodes it, keeping
> a stack of the keys seen in each open object, and refuses the first key repeated
> **within one object** —
> `{"code":"format"}`, exit 1, before any row is read — naming the duplicated key
> **bounded** and the object it sat in, rendered from that same stack as a path such as
> `tasks[2]`. The stack is the rule's precision as much as its enforcement: one key name
> repeated across sibling or nested objects is lawful and stays lawful, and the refusal
> claims no byte offset it cannot honestly produce. **No new refusal token** — `format`
> already names a corpus the reader cannot take as data, which is what a file admitting
> two answers to one question is — and the check sits **inside the JSON reader**, the
> mirror of the code-block rule's placement inside the md-table reader, since a repeated
> key is a construct the md-table reader has no concept of. The mechanism is stdlib
> `Decoder.Token()`: no new dependency, and `encoding/json/v2` — which would
> answer this natively but exists only behind `GOEXPERIMENT=jsonv2` and outside the Go 1
> compatibility promise — is rejected as a build-system-wide decision far larger than
> the gap it would close. The cost is one extra linear pass over bytes already read,
> inside a door already bounded at 64 MiB and at 30 seconds of idle read. No schema
> change, no new verb, no new flag, no exit-code change
> (`corpus-json-refuses-duplicate-keys`, §6.2; task **#241**, from the 2026-08-31
> import-verification round)
> (rev \<next\>) → this revision.

## Riders — checked rather than assumed

- **`docs/v0-test-design.md`** (revision 72 at drafting, `docs/v0-test-design.md:3`; the
  family's highest id is `TC-IMP-115` at `docs/v0-test-design.md:4095`). One row in the
  `TC-IMP` table, under a new behavior heading `A duplicate key in a JSON corpus`:

> | TC-IMP-119 | this reference §10.1 / A duplicate key in a JSON corpus | contract | cli | JSON corpus whose `tasks[]` row carries `"title"` twice → `import` → `{"code":"format"}`, exit 1, nothing inserted, the message naming the bounded key and the object path; and the negative half in the same case: a corpus repeating one key name across **different** objects (a `title` in each of two task rows, a `note` nested under an increment) imports green | spec:§6.2; #241 |

  Header revision 72 → next with the landing date; §13's counts are recomputed
  by `scripts/check-test-design.py`, never by hand.
- **`docs/v0-entity-state-reference.md`: no change** — checked rather than assumed: the
  refusal writes nothing, and no entity moves between states.
- **`docs/migration-guide.md`: no change** — checked rather than assumed. The guide
  describes the JSON corpus's sections and fields, and nowhere shows or sanctions a
  repeated key.
- **`scripts/check-doc-links.sh`** runs at landing; this delta adds no relative links.

## Evidence

The design is the one adopted in
`docs/research/2026-09-02-importer-defect-batch-options.md`:

- **§3** — the code path re-derived and the mechanism named (`encoding/json`'s
  documented last-wins resolution, not project logic).
- **§3.1** — the spec's total silence on duplicate keys, across all three documents and
  the importer's own code.
- **§3.2** — the toolchain survey: `go.mod`'s pins, `encoding/json/v2`'s `GOEXPERIMENT`
  gate, v1's absence of any duplicate-key strictness, and the token-walk as the one
  realistic mechanism.
- **§3.3 A** — the adopted option, with its cost (one extra linear pass) and its reuse
  of `format`; **B and C** — the experiment flag and the do-nothing option, both
  rejected.
- **§4** — the refusal-token vocabulary and the exit-1 convention every importer refusal
  follows.

## Status

Status: **drafted 2026-09-02; design ruled by the owner 2026-09-02 (option A of the
options research); accepted 2026-09-02; applied 2026-09-02 — spec revision 3.128,
test-design revision 75, applied in the commit that cites #241; its hash is recorded
here by the bookkeeping commit that follows it** · task **#241** ("Importer:
duplicate JSON keys in a corpus are last-wins and pass DisallowUnknownFields"), homed to
epic `pilot-rework` (story S2) · review tier **FULL** (plan §5, D-EP7)

The owner's ruling of 2026-09-02, recorded here in English by meaning: **option A is
adopted — the token-walk pre-pass inside the existing JSON reader, reusing `format`,
with no fork of the decoder and no new dependency**. Option B (`GOEXPERIMENT=jsonv2`)
was declined as a build-system-wide decision out of proportion to the gap, and option C
(document the limitation) was declined because the silent last-wins value survives it.
Where a corpus is ambiguous, the owner chose refusal-and-ask-the-author over the tool
guessing.

## Drafter's notes

1. **The object path is included because it is already in hand, not because the walk was
   extended to produce it.** The stack the check needs for correctness carries the key
   names and array indices the path renders; had it not, the message would have named
   the key alone. A byte offset is likewise obtainable from `Decoder.InputOffset()` and
   is deliberately **not** promised in the normative clause — the applier may add it to
   the message, but the spec sentence must not assert what a future implementation might
   drop.
2. **The ordering against the unknown-field refusal is a real, if small, behaviour
   change.** A corpus carrying both faults used to report the unknown field and now
   reports the duplicate key. It is stated in "What does not change" rather than left
   for a reader to discover from a test.
3. **Landing order.** These three S2 amendments land in sequence; the applier assigns
   3.126 / 3.127 / 3.128 in landing order, replaces `<prev>` and `<next>` in the history
   entry above with the actual numbers, and assigns the matching test-design revisions
   and `TC-IMP` ids contiguously from the then-current highest (`TC-IMP-115` at
   drafting). The §6.2 delta above is an **append** to the `import` cell, so if a
   sibling lands first the anchor is that sibling's final sentence, not the one quoted
   here.

## Application addendum (2026-09-02)

Applied 2026-09-02 — 4 files edited and 1 added: `docs/v0-spec.md`,
`docs/v0-test-design.md`, `internal/verb/import.go`, this proposal, plus the new
`internal/verb/import_duplicate_keys_test.go`. The citations below are the **landed**
ones, re-derived from the edited files after the edits.

1. **Re-anchoring: both spec Before blocks moved, one materially.** This amendment
   landed **last** of the three S2 siblings. `import-tasks-refuse-a-repeat-corpus`
   (#239) took revision 3.126 and `worklog-mixed-increments-shape-is-refused` (#240)
   took 3.127, so this one took **3.128**, not the "next" the draft left open, and its
   history entry opens `(rev 3.127) →` rather than the drafted `(rev 3.125) →`. The
   **§6.2 delta's anchor changed**, exactly as the drafter's landing-order note
   anticipated: the `import` cell's final sentence at landing was #240's "…the md-table
   reader cannot express an increment at all, so the shape is reachable only from a JSON
   corpus.", not the drafted one-line-HTML-comment sentence, so the new clause was
   appended after **that** sentence. Every drafted line number is stale by construction
   and is superseded by the list below.
2. **Spec: revision 3.128.** `docs/v0-spec.md:13` reads "DRAFT, revision 3.128 — for
   owner review."; the history entry opens at `:1433` (`(rev 3.127) → a JSON corpus with
   a duplicate key is refused:…`) and the history's closing line
   `(rev 3.128) → this revision.` is at `:1459`. The §6.2 `import` cell is the single
   table line at `:2522`, its new clause appended at the end after #240's. No other
   section changed: `docs/v0-entity-state-reference.md` and `docs/migration-guide.md`
   were re-checked and need none, for the reasons the Riders section states — the
   refusal writes nothing and moves no entity, and the guide nowhere shows or sanctions
   a repeated key.
3. **Test-design: revision 75.** `docs/v0-test-design.md:3` reads "Revision 75,
   2026-09-02."; the revision-75 paragraph opens at `:1250`; row `TC-IMP-119` landed at
   `:4164`, in the slot revision 73 reserved for it — between `TC-IMP-118` (`:4163`) and
   `TC-IMP-120` (`:4165`) — which closes the batch's reservation. §13's figures,
   recomputed by `scripts/check-test-design.py` and never by hand, read **1831 cases** /
   `contract` 1605 at `:4451-4452` and `TC-IMP | 120` at `:4466`. The landed row is
   wider than the drafted one: it names the two red legs' paths (`tasks[0]` and
   `worklog[0].increments[1]`), the red measurement, and the malformed-corpus leg — the
   drafted wording is superseded, not silently dropped.
4. **Code.** The pre-pass is `checkDuplicateJSONKeys`
   (`internal/verb/import.go:613`), called from `parseJSON` at `:648` — after the
   `looksJSON` guard and **before** the decoder is built, so a corpus carrying both a
   duplicate key and an unknown key meets this refusal first, the ordering "What does
   not change" states. The refusal is at `:637`. The walk is split across a small
   scanner rather than one function, `make lint` having refused the single-function
   form at cyclomatic 11 against its ceiling of 10: `jsonScope` (`:487`) is one open
   container, `dupKeyScan` (`:500`) the stack, and `top`/`open`/`closeScope`/`value`/
   `step`/`path` (`:504`, `:513`, `:534`, `:542`, `:568`, `:584`) its moves.
   `DisallowUnknownFields`
   (`:653`) and the two-tier criteria redirect are untouched, `internal/schema/ddl.sql`
   was **not** edited, and `go.mod` gained nothing.
5. **The tokeniser-error decision, and one shape decided at application.** (a) A
   tokeniser error **discards the finding and returns nil**, leaving the syntax error to
   `Decode` — the "run the pre-pass only when the document tokenises cleanly" branch of
   the brief, taken because the alternative maps two different faults onto one message.
   The walk therefore also **stops where `Decode` stops**, when the top-level value
   closes, so trailing bytes decide nothing here that they do not decide there; the
   `nilerr` linter's objection is answered in place with a `//nolint:nilerr` carrying
   that reason. `TestMalformedCorpusKeepsItsSyntaxRefusal` pins it. (b) **Both** message
   operands ride `bounded` (§11.1), not the key alone: the path is built from
   corpus-supplied key names, so bounding the key and echoing the path unbounded would
   leave the flood door the clause's parenthetical closes. A realistic path
   (`epics[0].criteria[1]` is 20 runes) is far inside the 40-rune bound and is never
   clipped. No byte offset is promised or printed, as the normative clause requires.
   (c) **One ordering consequence, named rather than left general.** Because the
   pre-pass runs before `Decode`, a duplicate key sitting *inside* an unknown field —
   `{"tasks":[{"title":"a","x":{"title":"q","title":"r"}}]}` — is reported as
   `duplicate key "title" in tasks[0].x`, where the pre-amendment door reported
   `unknown field "x"`, arguably the more actionable message since the whole `x`
   object is unreachable anyway. Both faults are the author's to fix and the corpus
   is refused either way; the order is disclosed here so it is not mistaken for a
   regression. (d) Two post-verification shapes, same landing: the pre-pass reads the
   corpus through `bytes.NewReader(data)` rather than a second `string(data)` copy (the
   verifier measured the copy at roughly the corpus's own size in retained heap), and
   `value()` keeps the key/value phase in step on a duplicate hit even though only
   the first hit is reported.
6. **Tests.** New file `internal/verb/import_duplicate_keys_test.go`, five leaves over
   the shared assertion `assertDuplicateKeyRefused` (`:45`) and the shared green fixture
   `dupKeyGreenCorpus` (`:29`). TC-IMP-119's red half:
   `TestImportRefusesADuplicateKeyInATaskRow` (`:79`, `"title"` twice in `tasks[0]`) and
   `TestImportRefusesADuplicateKeyInANestedIncrement` (`:87`, `"note"` twice two arrays
   down, asserting the rendered `worklog[0].increments[1]`); both pin the `format` code,
   exit 1 (`refusal`), the key and the path in the message, and the three assertions the
   exit code cannot make — zero task, epic and worklog rows after the refused corpus.
   TC-IMP-119's green half: `TestImportAdmitsARepeatedKeyNameInDifferentObjects`
   (`:100`) imports one corpus repeating `title` across two **sibling** task rows and
   `note` across **nesting levels** (a task and two increments), asserting both task rows
   and both split episodes landed. Two further leaves pin the edges the design names
   rather than the story: `TestMalformedCorpusKeepsItsSyntaxRefusal` (`:118`) and
   `TestDuplicateKeyAtTheRootNamesTheTopLevelObject` (`:130`, the root's `the top-level
   object` wording).
   **The red legs were measured against the pre-pass disabled**: with the call's
   condition short-circuited in a working copy of `internal/verb/import.go` — restored
   from a backup taken before the edit, no git command run — all three duplicate-key
   leaves fail with "got &lt;nil&gt;", i.e. exit 0, which is the silent last-wins shape
   itself and not a different failure; the green leaf and the malformed leaf stayed green
   in that same run, which is what shows they are not measuring the new door.
7. **No existing test changed.** The full suite passed unmodified both before and after
   the pre-pass landed: no fixture in the tree carries a duplicate key, which the options
   research (§3.3) had predicted and the run confirms.

**Gates at landing.** `go build ./...` exit 0; `go vet ./...` exit 0; `go test ./...`
exit 0; `gofmt -l internal/` exit 0 (no file listed); `make lint` exit 0 (0 issues);
`make gates` exit 0 — which includes `scripts/check-test-design.py` (1831 cases) and
`scripts/check-doc-links.sh`; `bash scripts/check-doc-links.sh` exit 0 ("all relative
links resolve"); `./bin/selftracked verify` exit 0, reporting `verify full: 0
violation(s), 18 advisory`.

**Verification.** A FULL-tier critic round is owed at landing per plan §5 / D-EP7; the
evidence belongs on the tracker's story S2 of epic `pilot-rework`.
