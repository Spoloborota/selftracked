# Change: an HTML comment is data to the reader

Target: `docs/v0-spec.md` §6.2's verb catalog, the `import` row
(`docs/v0-spec.md:2214`), whose hidden-construct clause gains **one**
sentence naming a third construct — the HTML comment — with the same
refusal code, the same exit, the same message shape and the precedence
rule the two existing constructs already obey; and §10's
importer-obligations bullet (`docs/v0-spec.md:3175-3180`), whose mirror
clause gains the same construct in its enumeration.

Revision bump: call **N** the next free spec revision at application
time, which is the number at `docs/v0-spec.md:13` plus one. That number
was **3.117** when these anchors were last re-derived (2026-08-30), so N
is 3.118 only if no sibling lands first. The history's tail carries a
placeholder for the entry not yet written — at re-derivation
`(rev 3.117) → this revision.` at `docs/v0-spec.md:1171` — and the
applier fills that line with this amendment's own entry, in the shape
`(rev N-1) → an HTML comment is data to the reader: <the entry>`, then
follows it
with a fresh `(rev N) → this revision.` line. No literal revision number
is written from this paragraph. Sibling amendments in this same pile also
touch the spec, so the applier assigns the number it actually lands on
and does not trust this paragraph's arithmetic.

Code and files at application time:

- `internal/verb/import_mdtable.go` — the pre-pass `refuseHiddenRecords`
  (`internal/verb/import_mdtable.go:142-167`) grows from two tracked
  constructs to three. Two new constants beside `minFenceRun` and
  `indentLead` (`:25-28`), one new `codeBlock` value beside `fencedBlock`
  and `indentedBlock` (`:36-37`), one new predicate `opensComment`, and a
  restructured per-line dispatch (the current shape plus a third arm
  measures over the `cyclop` ceiling — see "The pre-pass grows a third
  state"). `refuseHidden` (`:175-191`), `closesFence` (`:199-203`),
  `fenceMarker` (`:208-222`), `indentedLine` (`:229-231`), `mdHeading`
  (`:235-238`) and `mdPipeRow` (`:240-242`) are called, not changed.
- `internal/verb/import_codeblocks_test.go` — the per-amendment test file
  the code-block sibling established (307 lines at drafting). Its five
  test functions gain subtests; no new test file, and **no txtar**, every
  hostile corpus being built at run time from Go string literals.
- `docs/v0-entity-state-reference.md` (rev 40 at drafting, `:3`) — §10.1's
  existing row `A record hidden in a code block` (`:4046`) is **edited**,
  not doubled: it is the same reader-level refusal, the same token and the
  same class, so the construct set inside it widens rather than a fourth
  row appearing. Disclosed as a choice below.
- `docs/migration-guide.md` §4.1 (`:141`) — the refusal enumeration at
  `:166-172` already names the fenced and the indented block for the
  corpus author; the comment joins that enumeration, with the repair
  spelled for the author who commented a section out on purpose.
- `docs/v0-test-design.md` (rev 64 at drafting, `:3`) — new rows in §9.1's
  `TC-IMP` family, the highest id at drafting being `TC-IMP-101`
  (`docs/v0-test-design.md:3873`), so `TC-IMP-102` onward. §13's counts
  are recomputed by `scripts/check-test-design.py`, **never by hand**
  (`docs/v0-test-design.md:4155`).

**No new refusal token**: `format` already names a corpus the reader
cannot take as data, and every reader-level refusal at this door carries
it. **No schema change, no schema-version bump, no dump migrates, no edit
to `internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity, no `--json` document changes, no `verify` rule moves, and no
change to the JSON reader, to `parseCorpus`'s reader selection, or to the
two checks that sit above it. **`bounded` and `refuse`
(`internal/verb/tasks.go:1426-1432` and `:117-119`) are not touched** —
the new arm calls the same `refuseHidden` the two existing arms call, so
the bound, the rune-safe cut and the `format`/exit-1 classification are
inherited rather than restated.

Status: **proposed** · owner ruling on task **#195** ("md-table imports an
HTML-comment-wrapped corpus green (same hidden-construct class as the
code-block door)"), option **A**, given 2026-08-30 and recorded in the
task's `note` · review tier FULL (plan §5, D-EP7 — mandatory for anything
touching the spec) · **not yet applied**; the application addendum at the
end is reserved and is filled at landing.

The ruling, quoted as the ground of everything below (read from the
tracker with `selftracked show '#195' --json` at drafting time):

> Owner ruling 2026-08-30 (option A): extend the md-table reader's
> hidden-construct refusal to HTML comments only — a known section heading
> or a pipe row inside an HTML comment block (from a line opening `<!--`
> up to the line closing `-->`, CommonMark's HTML block rule) is refused
> `{"code":"format"}`, exit 1, naming the construct, the 1-based line and
> the bounded line, exactly as the fenced/indented code-block refusal does
> (amendment `a-corpus-is-data-not-documentation`). Reproduced live at
> triage: a comment-wrapped `## tasks` corpus imports at exit 0 today.
> HTML blocks such as `<details>` and YAML front matter are NOT in scope
> (no reproduction, more parser surface); they stay named as residue.
> Travels the amendment flow (same section 6.2 paragraph, pre-pass grows
> from 2 to 3 constructs). Option B (all three constructs) and option C
> (WONT-DO, migration-guide warning) rejected.

Every line citation in this document is a **drafting-time** one, true
against commit `6f476ef`, every cited file read while the working tree
still matched it — except the four headline `docs/v0-spec.md` anchors
above (the `import` row, §10's clause, the revision line and the history
tail), which were **re-derived against the working tree on 2026-08-30**
after a sibling landed and moved them; the drafting numbers they replace
were `:2198`, `:3159-3164`, revision 3.116 and `:1155`. This proposal was
drafted alongside siblings in the same
pile, some of which modify `docs/v0-spec.md`,
`docs/v0-test-design.md` and `docs/v0-entity-state-reference.md`, so every
citation is **re-derived at application time** and the landed locations
belong in the application addendum. Nothing outside this proposal's own
directory was written by the drafting that produced it.

## Why

### The reader is told three ways that a line is not a record, and answers two

The md-table reader does not read markdown; it reads lines, and it strips
leading whitespace before deciding what each one is — `mdHeading` is
`strings.CutPrefix(strings.TrimSpace(line), "## ")`
(`internal/verb/import_mdtable.go:235-238`) and `mdPipeRow` is
`strings.HasPrefix(strings.TrimSpace(line), "|")` (`:240-242`). The
amendment `a-corpus-is-data-not-documentation` closed that gap for the two
constructs a renderer shows as **code**: the pre-pass `refuseHiddenRecords`
tracks an open fence and a four-space-or-tab indent and refuses a known
heading or a pipe row found inside either (`:142-167`).

An HTML comment is the third way a markdown author says "this is not
content", and it is the strongest of the three: a renderer prints a fenced
block, prints an indented block, and prints **nothing at all** for a
comment. The reader has no concept of it. Measured 2026-08-30 against a
binary built from this working tree, on throwaway trackers created in the
system temporary directory (no command touched this repository's own
`.selftracked/`):

    <!--
    ## tasks
    | title | status |
    | --- | --- |
    | an illustrative task | OPEN |
    -->

imports at **exit 0** with `{"tasks":1}`, and `list` then prints
`#1 an illustrative task [OPEN]`. The author wrote a block whose entire
point is that it is invisible, and the tracker took it as a backlog item.

### The unwithdrawable case reproduces through the comment door

The code-block amendment's ground was not the wrong task count; it was the
worklog, where the schema itself forbids withdrawal
(`internal/schema/ddl.sql:233,235` — `RAISE(ABORT,'worklog is
append-only')` on UPDATE and on DELETE) and the `worklog` verb offers only
`add`. That exact shape reproduces through the comment, measured on a
throwaway tracker:

    ## epics
    | slug | goal |
    | --- | --- |
    | demo | a goal |

    ## worklog
    | epic | story | state | note |
    | --- | --- | --- | --- |
    | demo | S1 | IN-PROGRESS | started |

    How a DONE episode is written:

    <!--
    | demo | S1 | DONE | finished |
    -->

`imported 0 path(s), 1 epic(s), 1 story(ies), 0 task(s), 2 worklog
row(s)`, **exit 0**, and `epic show demo` then prints
`"stories":["S1 [DONE] S1"]` over a two-row ledger whose second row is the
illustration. §6.2's materialization rule read the commented-out example
as the story's **last** episode and settled the status on it. No verb can
take the row back. This is not an analogy to the code-block defect: it is
the same defect, with a different four characters opening the block.

### The class was measured in 2026-08-13 and filed, not overlooked

`a-corpus-is-data-not-documentation`'s own "What this change does NOT do"
section measured this shape at drafting time and named the record it filed
for it —
`openspec/changes/a-corpus-is-data-not-documentation/proposal.md:397-414`,
whose evidence anchor at `:532-536` records "an **HTML comment** — `list`
prints `#1 commented task [OPEN]`". So the gap has a documented
provenance: it was excluded by scope, not missed by the sweep, and this
amendment is the decision that exclusion deferred. The two-year-old
measurement and this session's are the same measurement, taken twice.

### Why the comment alone, and not the whole residue class

The ruling takes the one construct with a live reproduction and leaves
`<details>` and other CommonMark HTML block types 1 and 6, and YAML front
matter, as named residue. The comment differs from its residue siblings in
the way that decides the cost: its start and end conditions are two string
tests (`<!--` at the line's start, `-->` anywhere in a line), which is the
entire rule — CommonMark's HTML block type 2 needs no tag vocabulary, no
nesting, no attribute parsing and no closing-tag matching. Types 1 and 6
need a tag list, and front matter needs a rule about `---` that the fence
recognizer would collide with. Taking the comment costs one predicate and
one boolean; taking the class costs a parser. The refusing direction is
also the safe one, for the reason the original ruling settled: an
over-detecting refuser produces a message the author reads, while an
under-detecting skipper drops a lawful row silently.

## What changes

### The pre-pass grows a third state

`refuseHiddenRecords` (`internal/verb/import_mdtable.go:142-167`) walks the
document once, carrying **one** open construct at a time. Today that is a
fence (a `byte` and a run length) plus a per-line indent test. It gains a
third state, an open HTML comment, and the three states are mutually
exclusive by construction: a state can only open from the arm that runs
when no state is open.

**Start condition.** A line opens a comment when its first non-space
characters are `<!--` **and** it is not already an indented line — that is
CommonMark's HTML block type 2 start condition, whose indentation
allowance is the same one the fence recognizer already applies
(`fenceMarker` rejects an indented line at `:209-211`). Zero to three
spaces open the comment; four or more is the **indented code block's** own
door, which already refuses the same records — measured, a corpus whose
`<!--` and `## tasks` are both indented four spaces refuses today at
`section heading "## tasks" at line 4 is inside an indented code block`.
The predicate mirrors `fenceMarker`'s spelling:

    // opensComment reports CommonMark's HTML block type 2 start: `<!--`
    // as the line's first non-space characters, below four spaces of
    // indentation — deeper is the indented block's door, which refuses
    // the same records under its own name.
    func opensComment(line string) bool {
        return !indentedLine(line) &&
            strings.HasPrefix(strings.TrimLeft(line, " "), commentOpen)
    }

**End condition.** The block ends at the first line that **contains**
`-->`, that line **included** — a substring test over the whole line, not
an anchored one, and applied to the opening line as well, which is
CommonMark's own literal rule and makes a one-line `<!-- note -->` a
one-line block. An unterminated comment runs to the **end of the file**,
exactly as an unclosed fence does (the pinned behaviour at
`internal/verb/import_codeblocks_test.go:109-112`).

**Line endings decide nothing.** A line here is whatever
`strings.SplitSeq(doc, "\n")` yields
(`internal/verb/import_mdtable.go:145`), so a CRLF corpus hands both
predicates a line with a trailing `\r` on it — and neither predicate can
see it: the opener is a `strings.HasPrefix` against the line's leading
spaces trimmed off its **front**, and the close is a `strings.Contains`
of `-->` anywhere in the line, so a closer written `-->\r` still
contains it. Downstream is the same story, the two recognizers and the
echo all going through `strings.TrimSpace`, which counts `\r` as space
(`:236`, `:241`, `:188`). A CRLF corpus therefore refuses exactly where
its LF twin refuses and imports exactly where its LF twin imports; both
halves are pinned rather than argued (obligations 1 and 3, row 11).
Derived from the predicates at drafting, **not measured** — the applier
records the CRLF pair with the rest of the red/green proof.

**Which lines are checked.** Every line from the opener through the closer
**inclusive** passes through the existing oracle `refuseHidden`
(`internal/verb/import_mdtable.go:175-191`) with the new construct value.
Two consequences follow and both are deliberate:

- A closing line that is itself a pipe row — `| a task | OPEN | -->` — **is
  refused**, because it is inside the block it closes. Measured against the
  specified machine: `pipe row "| a task | OPEN | -->" at line 3 is inside
  an HTML comment`.
- The **opening** line can never match either recognizer, and this is a
  property of the recognizers rather than a special case in the pre-pass:
  `mdHeading` needs the trimmed line to begin with `## ` and `mdPipeRow`
  needs it to begin with `|`, while an opener begins with `<!--`. So
  `<!-- ## tasks -->` is not a hidden record by the reader's own heading
  grammar, and it keeps the behaviour it has today. See "Consequences
  accepted".

**Precedence.** The contract the code already states — "whichever
construct opened first owns the lines until its own close condition"
(`internal/verb/import_mdtable.go:138-141`) — extends to three states
verbatim, with nothing new decided:

- A `<!--` inside an **open fence** or inside an **indented block** is
  inert: it is fence content or indented content, and it opens nothing.
- A fence marker or an indented line inside an **open comment** is inert:
  it is comment text, and the refusal names the comment.

Both directions are pinned by tests, for the reason the original amendment
gave: a state that exits early puts an illustration back in front of the
recognizers, silent and green, and a state that sticks open refuses a
lawful corpus for a construct that had already closed.

**The shape of the code, and why it is not the current shape plus one
case.** The obvious edit — a fourth `case` in the existing `switch`,
written as the comment's two halves with the close computed in its own
`if` — measures a cyclomatic complexity of **14** against `cyclop`'s
default ceiling of **10**, which this project does not raise
(`.golangci.yml` disables `cyclop` for `_test.go` files only, `:57-64`);
the function measures **9** today, so there is one point of headroom and
the arm needs five. Folding the two halves into a single `case` does not
rescue it either: that variant measures **12**, still two over the
ceiling. The precedent already met this gate once — `closesFence` was
extracted because `cyclop` forced it
(`openspec/changes/a-corpus-is-data-not-documentation/proposal.md:666-669`).
Proposed: lift the per-line dispatch into a small named state, which
measures **7** for the method, **3** for the rewritten walk and **2** for
the new predicate. Both halves are printed below, so each of those
numbers is a number about a shape on this page rather than about a shape
the reader has to imagine:

    // hiddenScan carries the pre-pass's ONE open construct across lines.
    // The three states do not overlap: a state opens only from the fall-
    // through below, which runs when none is open.
    type hiddenScan struct {
        fence    byte
        fenceLen int
        comment  bool
    }

    func (s *hiddenScan) read(line string, num int) error {
        switch {
        case s.fenceLen > 0:
            if closesFence(line, s.fence, s.fenceLen) {
                s.fenceLen = 0
                return nil
            }
            return refuseHidden(line, num, fencedBlock)
        case s.comment || opensComment(line):
            s.comment = !strings.Contains(line, commentClose)
            return refuseHidden(line, num, commentBlock)
        case indentedLine(line):
            return refuseHidden(line, num, indentedBlock)
        }
        if char, run, _, ok := fenceMarker(line); ok {
            s.fence, s.fenceLen = char, run
        }
        return nil
    }

The walk keeps its name, its signature, its doc comment's home and its
one call site in `parseMdTable` (`internal/verb/import_mdtable.go:71-73`),
and loses everything the state now carries — the two loose variables and
the whole `switch`:

    func refuseHiddenRecords(doc string) error {
        var s hiddenScan
        var num int
        for line := range strings.SplitSeq(doc, "\n") {
            num++
            if err := s.read(line, num); err != nil {
                return err
            }
        }
        return nil
    }

The `strings.SplitSeq(doc, "\n")` is the one at
`internal/verb/import_mdtable.go:145` today, unchanged: the line sequence
the pre-pass reads is the same sequence, and the numbering it feeds
`refuseHidden` is the same 1-based count.

The two comment halves share one arm because `opensComment` carries its
own indent guard: an open comment owns an indented line (the arm runs
before the indent test), while a four-space `<!--` opens nothing
(`opensComment` is false, so the indent arm takes it). The close is
computed before the refusal is returned, which changes no outcome — the
refusal ends the scan either way — and keeps the arm to two statements.

New constants and the new construct value:

    commentOpen  = "<!--"
    commentClose = "-->"

    commentBlock = codeBlock{"an HTML comment", "a commented-out example"}

Both fields carry their article, the refusal being a sentence — the rule
`fencedBlock` and `indentedBlock` were built under
(`internal/verb/import_mdtable.go:31-38`).

**Doc comments and failure text that state a count or a construct set and
must be re-stated.** Six sites, each read at the line cited and each
given its replacement wording here, so the applier types no wording of
its own. Current text first, new text second; the new text uses no
backticks, matching the house form of the comments it replaces.

1. `internal/verb/import_mdtable.go:26` — the constants' doc comment,
   which the two new constants join. Current:

       // minFenceRun is CommonMark's shortest code fence, and indentLead its
       // indented-code-block trigger — the two constructs the pre-pass tracks.

   New:

       // minFenceRun is CommonMark's shortest code fence, indentLead its
       // indented-code-block trigger, and commentOpen/commentClose the two
       // markers of an HTML comment — the three constructs the pre-pass
       // tracks.

2. `internal/verb/import_mdtable.go:31` — the type's doc comment.
   Current:

       // codeBlock names one of the two constructs a corpus can hide a record in.
       // Both fields carry their article, the refusal being a sentence.

   New, written for the recommended rename (choice 4 below); if that
   choice is declined, the same two sentences with `codeBlock` as the
   subject:

       // hiddenConstruct names one of the three constructs a corpus can hide a
       // record in: a fenced code block, an indented one, or an HTML comment.
       // Both fields carry their article, the refusal being a sentence.

3. `internal/verb/import_mdtable.go:138` — the precedence sentence in
   `refuseHiddenRecords`'s doc comment. Current:

       // The two states do not overlap — whichever construct opened first owns the
       // lines until its own close condition. A state that exited early would put an
       // illustration back in front of the recognizers, silent and green, which is
       // this defect re-created inside its own repair.

   New — the count changes and the enforcement now has a named home, so
   the sentence points at it rather than restating it:

       // The three states do not overlap — whichever construct opened first owns
       // the lines until its own close condition, which is the rule hiddenScan
       // carries. A state that exited early would put an illustration back in
       // front of the recognizers, silent and green, which is this defect
       // re-created inside its own repair.

4. `internal/verb/import_mdtable.go:169-170` — `refuseHidden`'s opening
   sentence, whose "inside a code block" is now the narrower of the two
   things it is asked about. Current:

       // refuseHidden asks the two recognizers whether one line inside a code block
       // would be read as a record. The heading arm is scoped to a KNOWN heading: a

   New ("the two recognizers" is unchanged and correct — `mdHeading` and
   `mdPipeRow` are still two):

       // refuseHidden asks the two recognizers whether one line inside a hidden
       // construct — a code block, or an HTML comment — would be read as a
       // record. The heading arm is scoped to a KNOWN heading: a

5. `internal/verb/import_codeblocks_test.go:49` — the shared oracle's
   failure text, which names the construct set for a reader looking at a
   failing run. Current:

       t.Fatal("a record hidden in a code block must be refused")

   New:

       t.Fatal("a record hidden in a code block or an HTML comment must be refused")

6. `internal/verb/import_codeblocks_test.go:65-67` —
   `TestImportRefusesHiddenRecords`'s doc comment, whose "four shapes"
   "plus the two" is a count of subtests that this amendment's obligation
   1 adds to. Current:

       // TestImportRefusesHiddenRecords walks the four shapes the ruling names, plus
       // the two the state machine's own termination behaviour turns on, at the unit
       // level where the message shape is the assertion.

   New — the count is dropped rather than corrected, because a count of
   subtests in a table-driven test goes stale on the next amendment the
   way this one just did:

       // TestImportRefusesHiddenRecords walks the hostile shapes the rulings name,
       // plus the ones the state machine's own termination behaviour turns on, at
       // the unit level where the message shape is the assertion. The comment
       // shapes arrived with the amendment an-html-comment-is-data-to-the-reader;
       // the fenced and indented ones with a-corpus-is-data-not-documentation.

### §6.2 — the `import` cell gains one clause

The clause lands in the **same paragraph** — the cell is one paragraph —
immediately after the code-block clause it extends, which is the last
clause of the cell (`docs/v0-spec.md:2214`, re-derived 2026-08-30).
Proposed wording:

> **An HTML comment is data to this reader too** (amendment
> `an-html-comment-is-data-to-the-reader`). A known section heading or a
> pipe row that occurs inside an **HTML comment** — from a line whose
> first non-space characters are `<!--` at fewer than four spaces of
> indentation, through the first line that **contains** `-->`, that
> closing line included, which is CommonMark's own HTML-block rule for
> comments, and to the end of the file where no line closes it — is
> refused exactly as a record inside a code block is: `{"code":"format"}`,
> exit 1, the message naming the construct it was found in, whether it was
> a heading or a row, the **1-based line number** and the offending line
> **bounded** (§11.1, §6.1). **No new refusal token**: `format` already
> names a corpus the reader cannot take as data, and a corpus author
> matching on `code` learns nothing from a fourth token routing to the
> same repair — delete the record, or move the illustration to a document
> that is not the corpus. The three constructs do not overlap: **whichever
> opened first owns the lines until its own close condition**, so a
> comment marker inside an open fence or an indented block is inert, and a
> fence marker or an indented line inside an open comment is comment text.
> A comment that opens and closes on **one line** is that one line's
> block, and a heading or a row written on it is not hidden by it: the
> reader's heading grammar requires the line to begin with `## ` and its
> row grammar a leading `|`, so `<!-- ## tasks -->` is read as neither and
> keeps the refusal it already meets.

The clause is **appended** rather than spliced into the ratified
code-block sentence. Every normative clause in this cell names the
amendment that introduced it, and the code-block clause's own enumeration
is quoted by the entity reference and by the migration guide; appending
keeps that sentence readable as what its ruling decided, and the ruling's
"same section 6.2 paragraph" is satisfied either way. The splice is named
as an unpinned choice below.

### §10 — the obligation clause names the third construct

§10's importer-obligations bullet is where an adopter meets the importer's
contract. Here the edit **is** a splice, the clause being a single
construct list rather than a rule with its own reasoning. Current text
(`docs/v0-spec.md:3175-3180`, re-derived 2026-08-30):

> **An md-table corpus that carries a section heading or a pipe row inside
> a fenced or an indented code block is refused whole**, before any row is
> written, the refusal naming the construct and the line (amendment
> `a-corpus-is-data-not-documentation`) — an importer that read an
> illustration as a record would write rows the author never authorized,
> and in the worklog those rows cannot be withdrawn by any verb.

Proposed:

> **An md-table corpus that carries a section heading or a pipe row inside
> a fenced or an indented code block, or inside an HTML comment, is
> refused whole**, before any row is written, the refusal naming the
> construct and the line (amendments `a-corpus-is-data-not-documentation`
> and `an-html-comment-is-data-to-the-reader`) — an importer that read an
> illustration as a record would write rows the author never authorized,
> and in the worklog those rows cannot be withdrawn by any verb.

The sentence that follows it in §10 — "That is again this amendment's own
new rule and not an application of the clauses above it" — belongs to the
code-block rule and **stays as it is**. This amendment states no new rule
in §10: it widens the construct set of a rule that is already there, which
is why it needs no "own new rule" paragraph of its own.

### `docs/v0-entity-state-reference.md` §10.1 — the existing row is edited

§10.1 (`:4031`) carries one row per reader-level refusal, and the
code-block refusal already has one (`:4046`, titled "A record hidden in a
code block — the reader's third reader-level refusal"). This is the same
refusal: same door, same token, same exit, same message shape, same
placement inside the reader. So the row is **edited**, not joined by a
fourth:

- The title becomes "A record hidden in a code block **or an HTML
  comment** — the reader's third reader-level refusal". The ordinal is
  unchanged, because the count of reader-level refusals is unchanged.
- The construct set inside the cell gains ", or inside an **HTML comment**
  (`<!--` as the line's first non-space characters below four spaces of
  indentation, through the first line containing `-->`, that line
  included, and to the end of the file where none does)".
- Two sentences join the cell: the precedence rule in both directions, and
  the one-line comment residue (`<!-- ## tasks -->` keeps the
  unknown-corpus refusal it already meets, the reader's heading grammar
  never matching a line that begins with `<!--`).
- The provenance cell gains the second amendment and its landed revision.

No other row moves, no card, no invariant, no `SS-n`/`T-n` id. The
document's revision narration takes a paragraph in the same shape as the
code-block precedent's (`docs/v0-entity-state-reference.md:256-264`),
stating that one row is edited and none added. Revision 40 → the next free
number at application time.

### `docs/migration-guide.md` §4.1 — the enumeration gains the comment

Checked rather than assumed: §4.1 **does** enumerate the hidden
constructs for the corpus author, at `docs/migration-guide.md:166-172` —
"The reader reads **every line of the file**, so a section heading or a
table row inside a fenced code block (three or more backticks or tildes)
or an indented one (four spaces or a tab) is refused too, naming the
construct and the line". The comment joins that enumeration, and one
clause is added to the repair sentence beside the list-continuation
repair, because commenting a section out is the specific mistake a
migrating author is most likely to make on purpose:

> ... or an indented one (four spaces or a tab), **or inside an HTML
> comment** (from `<!--` to `-->`), is refused too, naming the construct
> and the line: keep worked examples of the format in a separate document,
> not in the corpus. The same rule catches a table indented as a list
> continuation — dedent it — and a section commented out with `<!--`:
> delete it or move it out of the corpus, because commenting a section out
> does not hide it from this reader.

The guide gains nothing else and loses nothing: it holds no HTML comment
anywhere (measured — the whole tracked tree holds three, none of them in
`docs/`).

### `docs/v0-test-design.md` — new `TC-IMP` rows

Eleven rows, `contract` class, at the ids free at application time
(`TC-IMP-102` onward at drafting, the family's maximum being `TC-IMP-101`
at `docs/v0-test-design.md:3873` — **re-derived at application time**,
because sibling amendments in this pile add `TC-IMP` rows too and the ids
belong to landing order, not to drafting order). Target cell: `this
reference §10.1 / A record hidden in a code block or an HTML comment` —
the same target string the twelve code-block rows carry (`:3844-3855`),
widened with the row it names. Provenance: `spec:§6.2, §10 (rev N), #195`,
with the landed revision.

The rows are **`contract`, not `regression`**: §13 fixes the `regression`
class to the audit tasks, one row per task, and those ids drive
`test/expected-fail.txt`'s inversion logic, so a row for a defect fixed in
the same landing must not enter it — the code-block precedent's own ruling
(`openspec/changes/a-corpus-is-data-not-documentation/proposal.md:629-633`).
§13's counts (**1788 cases**, `TC-IMP` **101**, at drafting) are recomputed
by `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
and never by hand.

| Row | What it pins |
|---|---|
| 1 | the ruling's own shape: prose plus a `<!--` block holding `## tasks` and a data row → exit 1, `{"code":"format"}`, the message naming **an HTML comment**, a **section heading**, the 1-based line and the bounded heading; **no task inserted**, asserted on the serialized store. Red today: `{"tasks":1}`, exit 0 |
| 2 | a commented illustration beside a lawful section → exit 1, the message naming a **pipe row** and its line; **neither** row inserted, the lawful one included. Red today: `{"tasks":2}`, exit 0 |
| 3 | the unterminated comment: `<!--` that never closes, a lawful heading and table after it → refused, everything after the opener being inside the block. The state machine's termination is pinned rather than discovered, as the unclosed fence's row already is |
| 4 | the closing line is **inside** the block: a comment whose `-->` line is itself a pipe row → refused, naming that line and its number. A close tested before the line was checked would import it |
| 5 | the indentation boundary, both sides: a `<!--` at **three** spaces opens the comment and the refusal names it; a `<!--` at **four** spaces opens nothing and the refusal names the **indented code block** — CommonMark's own threshold, and the reason the comment adds no new door at four spaces |
| 6 | precedence, comment against fence, in three shapes: a `<!--` inside an open fence is inert and the refusal names a **fenced code block**; a fence marker inside an open comment is inert and the refusal names **an HTML comment**; and the green half — a fence that holds a `<!--` and then **closes** leaves no comment open, so the lawful section after it imports. The third is where a wrong precedence turns a lawful corpus into a refusal rather than one refusal into another |
| 7 | precedence, comment against indent, both ways: a `<!--` inside an indented block is inert and the refusal names an **indented code block**; a four-space line inside an open comment is comment text and the refusal names **an HTML comment** |
| 8 | the over-detection regression: a closed one-line comment before a lawful section, a multi-line comment carrying no record, a `-->` in prose with no comment open, a `-->` inside a lawful table cell, and a **`<!--` inside** a lawful table cell (`\| a <!-- b \| OPEN \|`) → all import. The rule is about a line's position in a block, never about a string appearing in it; the opener in particular must be the line's **first non-space bytes**, so a marker that arrives mid-cell opens nothing |
| 9 | the unwithdrawable case: a `## worklog` section with a genuine `IN-PROGRESS` episode for `S1` and a commented `DONE` illustration → exit 1, and the assertions the exit code cannot make — **no worklog row** and **no story `S1`**. Measured today at `2 worklog row(s)`, exit 0, `S1 [DONE]` |
| 10 | the JSON reader is untouched: a JSON corpus whose string value contains `<!--` and `-->` imports green, the value surviving verbatim — the rule sits inside the md-table reader, an HTML comment being a construct the JSON reader has no concept of |
| 11 | line endings decide nothing, both ways: the row-1 corpus written with **CRLF** endings refuses with the same message and the same line number as its LF twin, and a lawful CRLF corpus imports green. Lines come from a `\n` split, so every line carries a trailing `\r` that the opener's prefix test and the closer's substring test cannot see and the recognizers' `TrimSpace` erases — a rule stated once here rather than re-derived by whoever next meets a Windows-authored corpus |

## Test obligations

All tests live in `internal/verb/import_codeblocks_test.go`, extending the
functions already there; every hostile corpus is a Go string literal, so
no tracked file in this repository holds a shape the reader must refuse,
and **no txtar is added** (the precedent's convention,
`.../a-corpus-is-data-not-documentation/proposal.md:690-695`). Each
refusal assertion goes through the file's existing oracle
`requireHiddenRecordRefusal` (`:45-63`), which already checks the
`*cli.CodedError`, the exit class and the `format` token, so the new
subtests assert only the message's substance.

The corpora and expectations below were measured against a prototype of
the state machine specified above, and their today-behaviour against a
binary built from the working tree; both transcripts are in the evidence
anchor.

1. **`TestImportRefusesHiddenRecords` gains six subtests** (rows 1-5
   and 11):
   - `"a commented heading"` — the ruling's shape →
     `section heading "## tasks" at line 4 is inside an HTML comment` and
     `so a commented-out example imports as data`.
   - `"a commented row inside a real section"` — a lawful `## tasks` table
     followed by a commented illustration row →
     `pipe row "| an example row | OPEN |" at line 7 is inside an HTML comment`.
   - `"an unclosed comment"` — `Prose.` / `<!--` / `never closed` / blank /
     `## tasks` and a table →
     `section heading "## tasks" at line 6 is inside an HTML comment`.
   - `"the closing line is itself a pipe row"` — `<!--` / prose /
     `| a task | OPEN | -->` / blank / a lawful `## tasks` table →
     `pipe row "| a task | OPEN | -->" at line 3 is inside an HTML comment`.
   - `"a three-space-indented comment opener"` →
     `section heading "## tasks" at line 4 is inside an HTML comment`; its
     four-space twin belongs to the precedence test below and names the
     indented block.
   - `"a CRLF comment-wrapped heading"` (row 11) — the first subtest's
     corpus with `\r\n` endings →
     `section heading "## tasks" at line 4 is inside an HTML comment`, the
     same message and the same line number. Kept as **its own subtest**
     rather than folded into the unterminated or the wrapped case,
     because what it pins is not a comment shape at all: it is that the
     line ending is invisible to every predicate in the walk, and folding
     it into a case that also varies the comment shape would leave a
     failure ambiguous between the two.
2. **`TestHiddenRecordPrecedenceRunsBothWays` gains four subtests**
   (rows 5-7), which is where the three-state contract is pinned:
   - `"a comment marker inside a fenced block"` — an open fence holding
     `<!--` and then `## tasks` →
     `section heading "## tasks" at line 3 is inside a fenced code block`.
     A comment state that opened here would name the comment instead.
   - `"a fence marker inside a comment"` — `<!--` then a fence line then
     `## tasks` →
     `section heading "## tasks" at line 3 is inside an HTML comment`.
     **Red today on the message**, which names a fenced code block.
   - `"an indented line inside a comment"` — `<!--` then a four-space
     `## tasks` →
     `section heading "## tasks" at line 2 is inside an HTML comment`.
     **Red today on the message**, which names an indented code block.
   - `"a comment opener inside an indented block"` — a four-space `<!--`
     then a four-space `## tasks` →
     `section heading "## tasks" at line 4 is inside an indented code block`.
     Green today with the same message; it is the pin that keeps the new
     start condition from stealing the indented block's door.
3. **`TestLawfulCorporaStillImport` gains seven subtests** (rows 8, 6
   and 11), each asserting a green parse with exactly one task:
   - `"a closed one-line comment before the section"` — `<!-- a note -->`
     then a lawful table.
   - `"a comment carrying no record at all"` — a multi-line closed comment
     of prose, then a lawful table.
   - `"an arrow in prose"` — `A note about --> arrows.` before the table:
     a close marker with nothing open closes nothing.
   - `"an arrow inside a lawful cell"` — `| a --> b | OPEN |` in a real
     table.
   - `"an opener inside a lawful cell"` — `| a <!-- b | OPEN |` in a real
     table, whose title cell is then `a <!-- b`. The mirror of the
     subtest above, and the one that pins the **start** condition's
     anchoring: `opensComment` tests the line's first non-space bytes, so
     a marker arriving mid-cell opens nothing and the row imports. An
     unanchored `strings.Contains` would refuse this corpus, which is the
     over-detection shape a substring test invites.
   - `"a comment marker inside a fence that closes"` (row 6's green
     half) — a fence holding `<!--`, closed, then a lawful table: the
     fence owned the marker, so no comment is open after the fence
     closes. This is the green half of obligation 2's first pairing, and
     the one shape where a wrong precedence turns a lawful corpus into a
     refusal rather than one refusal into another.
   - `"a lawful CRLF corpus"` (row 11) — `lawfulCorpus` with every `\n`
     replaced by `\r\n`: the green half of row 11, and the pin that keeps
     the new arm from making the walk line-ending sensitive, since a
     corpus a Windows editor wrote must still be a corpus.
4. **`TestImportRefusesHiddenRecordsWholeBatch` gains two subtests**
   (rows 2 and 9 at the verb level), each run against a real instance
   with the serialized pair compared byte for byte through
   `requireUnchanged`:
   - `"a commented worklog row"` — the unwithdrawable case, plus the
     explicit reads the precedent's shape 3 makes: no `'S1'` and no
     `INSERT INTO worklog` in the post-refusal dump.
   - `"a commented row beside a lawful one"` — the batch refused whole,
     the lawful row included.
5. **`TestJSONReaderIgnoresCodeBlocks` gains one leg** (row 10): the
   corpus's string value carries `<!--` and `-->` alongside the backticks
   it already carries, and the assertion is that the value reaches the
   parsed corpus verbatim.
6. **No new bound test.** The comment arm calls the same `refuseHidden`,
   which calls the same `bounded`; `TestHiddenRecordRefusalIsBounded`
   (`:165-173`) already pins the 40-rune clip against an independent
   oracle for that one call site. A comment-flavoured copy would assert
   the same line of code twice. Named here so its absence reads as a
   decision.

**Red proof.** Obligations 1 and 4 are red today by measurement, not by
construction: the corpora import at exit 0 with the rows landed — with
**one exception**, obligation 1's CRLF subtest, whose colour is derived
from the predicates rather than measured at drafting ("Line endings
decide nothing" above), and which the applier measures with the rest.
Obligation 2's two comment-owns pairings are red on the message; its two
fence/indent-owns pairings are green today and are regression pins.
Obligation 3 is green today and after — it is the over-detection guard —
except its CRLF leg, which carries the same derived-not-measured caveat.
The applier records the before/after transcript for at least the two
shapes the ruling names (the heading and the worklog row).

## What this change does NOT do

Stated because each was reached during the measurement and is excluded by
the ruling's own scoping, not overlooked.

- **It does not make the md-table reader an HTML parser.** CommonMark's
  HTML block **types 1 and 6** — `<details>`, `<div>`,
  `<script type="text/plain">` — stay green and stay residue, as does
  **YAML front matter**, the `---`-delimited block at a file's head that
  is delimited by neither a fence run nor four spaces. All three were
  measured green by the code-block amendment
  (`.../a-corpus-is-data-not-documentation/proposal.md:397-414`, evidence
  at `:532-536`) and the ruling excludes them by name: no reproduction was
  filed for them in this round, and each needs parser surface this one
  does not (a tag vocabulary, or a `---` rule that would collide with the
  fence recognizer). They keep their standing as named residue rather than
  becoming a new tracker record, unless the owner rules otherwise.
- **It does not name the construct for a one-line
  `<!-- ## tasks -->`.** That line is refused today — measured,
  `{"code":"format"}` at exit 1 with the corpus-level "no md-table section
  was recognized" message — because neither recognizer matches a line
  beginning with `<!--`. It stays refused, with that same message, and the
  change is not in scope: the reader's heading grammar, not the pre-pass,
  is what declines to read it, and widening the grammar is a different
  amendment about a different function.
- **It does not touch the fenced or the indented arm.** Their start
  conditions, close rules, message text and precedence are unchanged; the
  two constructs' names and articles are unchanged; `closesFence` and
  `fenceMarker` are called, not edited.
- **It does not touch `bounded` or `refuse`.** No new bound, no new tier
  in §11.1, no new code token, no new exit class.
- **It does not touch the JSON reader, `parseCorpus`'s reader selection,
  or the two checks above it.** The corpus file's UTF-8 byte check, the
  size bound and the empty-corpus refusal keep their placement and their
  reasons.
- **It adds no txtar fixture and no tracked corpus.** Every hostile
  document is a Go string literal, so this repository never holds a file
  its own importer must refuse.
- **It changes no schema, no schema version, no §8.5 rule, and migrates no
  dump.** A corpus is not a dump.
- **It is not retroactive.** A tracker that already imported a commented
  illustration keeps the row — and in the worklog cannot do otherwise.
  This closes the door; it does not rewrite what came through it.
- **It adds no escape hatch.** No flag, no per-corpus opt-out. A corpus
  that needs an example of the format keeps it in another file, and the
  refusal message says so.

## Consequences accepted

- **Commenting a section out stops being a way to disable it.** Measured
  today: a corpus whose first block is a commented-out table, followed by
  a lawful `## tasks` section, imports at `{"tasks":1}`, exit 0 — the
  comment is invisible to the reader and the lawful section lands. After
  this change the same corpus **refuses**, naming the commented pipe row
  and its line. This is the comment's version of the four-space
  list-continuation cost the code-block ruling accepted, and it is the
  most likely lawful shape to be hit, because "comment it out" is the
  ordinary way an author parks part of a document. The cost is accepted
  because the repair is visible and one edit long — the refusal names the
  construct and the line, and the author deletes the block or moves it out
  of the corpus — while the alternative is the failure mode this rule
  exists to close, in which the tracker silently disagrees with the file.
  The migration guide states it for the author who will meet it.
- **An accidental `<!--` at a prose line's start swallows the rest of the
  file.** The opener needs no closer to take effect and an unterminated
  comment runs to EOF, so a stray marker — a half-typed comment, a
  paste that lost its `-->`, a line of prose that happens to begin with
  it — makes every heading and every row after it a hidden record, and
  the corpus refuses on the **first** of them rather than on the marker.
  The blast radius is the whole remainder of the document, and the
  refusal names a line the author did not think was the problem. This is
  accepted on the same ground the ruling settled the direction on: the
  denial is the safe side. The failing corpus is refused loudly with a
  1-based line number and the bounded offending line in hand, and the
  marker is on an earlier line of the same file; the alternative — an
  opener that needs a closer before it counts — silently re-admits every
  commented illustration the rule exists to catch. Obligation 1's
  unterminated-comment subtest (row 3) is exactly this shape, pinned as
  behaviour rather than left to be discovered.
- **Two shapes that refuse today will refuse under a different construct
  name.** Measured: a fence opened inside a comment refuses today as
  `inside a fenced code block` and will refuse as `inside an HTML
  comment`; a four-space line inside a comment refuses today as `inside an
  indented code block` and will refuse as `inside an HTML comment`. Same
  code, same exit, same line number — only the named construct changes,
  and it changes to the one the author must actually go and find, since
  the outer comment is what a renderer hides.
- **`<!-- ## tasks -->` on one line keeps a message that does not name the
  comment.** The reader's own heading grammar declines the line, so the
  generic no-section `format` refusal answers it (measured, exit 1). It
  refuses either way; the message sends the author to a heading vocabulary
  rather than to the comment. Recorded as the ruling's residue rather than
  repaired here, for the same reason the code-block amendment recorded the
  mis-cased fenced heading as residue: the message belongs to a different
  function's stated home.
- **One more branch in a hot path, and one more state to reason about.**
  The pre-pass is still a single linear walk over bytes already in memory
  (`readCorpus` reads the whole corpus before any reader sees it) and adds
  no allocation and no second pass; what it adds is the third state a
  future reader must hold, which is why the precedence rule is stated in
  the spec, in the doc comment and in four tests rather than left to be
  inferred.
- **A refusal now fires on more documents nobody meant as a corpus.**
  Feeding a document full of HTML comments to `import --format md-table`
  may now name a commented pipe row where it named something else. Both
  refuse; the second says something truer about the file.
- **Publication: nothing new is exposed.** The message quotes the corpus
  line the author wrote, bounded at the door's existing 40-rune clip; no
  path, environment value or machine identity reaches it that did not
  already.

## Choices this ruling does not pin

The owner's ruling settles the construct, the token, the message shape and
the §6.2 home. Everything below was decided by the drafting orchestrator
rather than by the owner, and **every item is reversible by the owner**;
each carries this proposal's recommendation, so the applier does not read
a drafting decision as a ruled one.

1. **Appended clause versus splice in §6.2.** Recommended: **append** a
   clause naming this amendment, immediately after the code-block clause
   in the same cell. The cell's convention is one amendment-named clause
   per rule, the code-block sentence's enumeration is quoted verbatim by
   two other documents, and the ruling's "same section 6.2 paragraph" is
   met either way. The alternative is splicing "or inside an HTML comment"
   into the existing enumeration, which is shorter but leaves the clause's
   own reasoning ("a code block is data to this reader") narrower than the
   rule it now states.
2. **§10.1 row edited versus a fourth row added.** Recommended: **edit**
   the existing row. It is the same door, token, exit, class and
   placement, and the reference's own narration convention for the
   code-block landing says "One row is added; no existing row moves"
   precisely because that one *was* a new refusal. A fourth row would
   claim a fourth reader-level refusal where there are three. The
   alternative is a new row, at the cost of splitting one refusal's
   description across two.
3. **The construct's name and the example noun.** Recommended:
   `codeBlock{"an HTML comment", "a commented-out example"}`, giving
   `... is inside an HTML comment; md-table reads every line of the
   corpus, so a commented-out example imports as data`. The alternatives
   are "an HTML comment block" (more precise, less like what an author
   calls it) and "a commented example" (shorter, but reads as a comment
   *about* an example).
4. **The type's name.** `codeBlock` will hold a value that is not a code
   block. Recommended: **rename the type to `hiddenConstruct`** — five
   references, all in `internal/verb/import_mdtable.go` (`:31`, `:33`,
   `:36`, `:37`, `:175`), none in any test, no behaviour change, done
   through the language server's rename rather than a text replace-all.
   The conservative alternative is to keep the name and widen its doc
   comment, which is behaviour-identical and touches three fewer lines.
5. **The dispatch's shape.** Recommended: the `hiddenScan` method above,
   measured at `cyclop` 7 for the method and 3 for the walk, against 14
   for the current shape plus a fourth case and a ceiling of 10.
   Any other decomposition that clears the gate and keeps the
   first-opened-owns rule is equally admissible; what is **not** a choice
   is inlining it and raising the ceiling.
6. **Whether the closing line's inclusive check gets its own row.**
   Recommended: **yes** (obligation 1's fourth subtest). It is the one
   place where a plausible implementation — closing the state before
   checking the line — silently imports a record, and it is invisible in
   every other corpus.
7. **Whether `TestHiddenRecordRefusalIsBounded` gains a comment leg.**
   Recommended: **no**; the bound is one call site shared by all three
   constructs and is already pinned there.
8. **Whether the migration guide's repair sentence names the
   commented-out section.** Recommended: **yes**, one clause. §4.1 is the
   only place an adopter meets this reader's refusals, and the
   commented-out section is the lawful shape this change breaks.

## Evidence anchor

Every command below was run **2026-08-30** against commit `6f476ef`, with
`go version go1.26.6 darwin/arm64` (matching the toolchain `Makefile:9`
pins). The binary under test was built with `go build` from this working
tree into a scratch directory outside the repository; every tracker
instance used was a throwaway `git init` plus `selftracked init` under the
system temporary directory, created and removed by the same session. **No
`selftracked` write verb ran against this repository's `.selftracked/`; no
`sqlite3` ran at all**; the only verb run against this repository was the
read verb `selftracked show '#195' --json`. The tracked dump's identity at
drafting: `git hash-object .selftracked/dump.sql` →
`8564c1114213`. `git status --porcelain` was clean of any change made by
this drafting, whose only write is this file.

**Behaviour today, measured on throwaway trackers**
(`import --file F --format md-table --legacy --json`, then `list --json`):

| Corpus | Today |
|---|---|
| a `<!--` block holding `## tasks` and a row | `{"tasks":1}`, exit 0; `list` prints `#1 an illustrative task [OPEN]` |
| a lawful `## tasks` table plus a commented illustration row | `{"tasks":2}`, exit 0; both rows land |
| an epic, a genuine `IN-PROGRESS` worklog row for `S1`, and a commented `DONE` row | `{"epics":1,"stories":1,"worklog":2}`, exit 0; `epic show demo` prints `"stories":["S1 [DONE] S1"]` |
| `<!--` that never closes, then a lawful `## tasks` table | `{"tasks":1}`, exit 0 |
| a comment whose `-->` line is itself a pipe row, then a lawful table | `{"tasks":1}`, exit 0 |
| a commented-out table, then a lawful `## tasks` table | `{"tasks":1}`, exit 0 |
| a `<!--` block at **three** spaces of indentation | `{"tasks":1}`, exit 0 |
| a `<!--` block at **four** spaces of indentation | exit 1, `section heading "## tasks" at line 4 is inside an indented code block` |
| `<!--` then a fence then `## tasks` | exit 1, `... at line 3 is inside a fenced code block` |
| `<!--` then a four-space `## tasks` | exit 1, `... at line 2 is inside an indented code block` |
| a fence holding `<!--`, closed, then a lawful table | `{"tasks":1}`, exit 0 |
| a fence holding `<!--` and then `## tasks`, unclosed | exit 1, `... at line 3 is inside a fenced code block` |
| `<!-- ## tasks -->` on one line, then a table | exit 1, `no md-table section was recognized, so no row was imported; md-table reads the lowercase headings ...` |
| `<!-- a note -->`, then a lawful table | `{"tasks":1}`, exit 0 |
| a `-->` in prose, and a `-->` inside a lawful table cell | `{"tasks":1}`, exit 0 each |

**Behaviour under the specified state machine**, measured by running a
prototype of `refuseHiddenRecords` / `hiddenScan.read` / `opensComment`
(the code printed above, with `refuseHidden`, `closesFence`,
`fenceMarker`, `indentedLine`, `mdHeading`, `mdPipeRow`, `bounded` and the
known-heading set copied verbatim from `internal/verb/import_mdtable.go`)
over the same corpora, in a scratch module outside this repository:

    a comment-wrapped heading    -> section heading "## tasks" at line 4 is inside an HTML comment
    an unterminated comment      -> section heading "## tasks" at line 6 is inside an HTML comment
    a same-line comment          -> no refusal (the reader proceeds to its own refusal)
    a closer that is a pipe row  -> pipe row "| a task | OPEN | -->" at line 3 is inside an HTML comment
    a four-space comment opener  -> section heading "## tasks" at line 4 is inside an indented code block
    a three-space comment opener -> section heading "## tasks" at line 4 is inside an HTML comment
    a comment marker in a fence  -> no refusal (the fence closed, the section after it is lawful)
    a fence inside a comment     -> section heading "## tasks" at line 3 is inside an HTML comment
    an indent inside a comment   -> section heading "## tasks" at line 2 is inside an HTML comment
    a comment inside an indent   -> section heading "## tasks" at line 4 is inside an indented code block
    a row-only comment block     -> pipe row "| title | status |" at line 2 is inside an HTML comment
    a commented row after a real section -> pipe row "| an example row | OPEN |" at line 7 is inside an HTML comment
    a comment marker in an open fence   -> section heading "## tasks" at line 3 is inside a fenced code block
    a closed one-line comment    -> no refusal
    a comment carrying no record -> no refusal
    a `-->` in prose             -> no refusal
    a `-->` inside a lawful cell -> no refusal

Every message above is the existing template with the new construct value
substituted; the full sentence for the comment reads `section heading "##
tasks" at line 4 is inside an HTML comment; md-table reads every line of
the corpus, so a commented-out example imports as data`.

**Complexity, measured with the project's own linter** (`golangci-lint`
from the repository's tool directive, run with `cyclop` alone and
`max-complexity: 1` so every function reports its number; the project's
own `.golangci.yml` sets no `cyclop` settings, so the ceiling is the
default 10 and `_test.go` files are exempt, `.golangci.yml:57-64`):

- `refuseHiddenRecords` today: **9** (`internal/verb/import_mdtable.go:142`).
- the same function with a fourth `case` for the comment, written as the
  comment's two halves with the close computed in its own `if`: **14** —
  over the ceiling.
- the same function with the two halves folded into **one** `case` (the
  arm the proposed method uses): **12** — still over the ceiling, which
  is why the split is the shape and not a tidier arm.
- the proposed split: `hiddenScan.read` **7**, `refuseHiddenRecords`
  **3**, `opensComment` **2**.

All five numbers were **re-measured 2026-08-30** against the pre-pass as
it stands in the working tree, in a throwaway module under the session's
scratch directory holding the five functions verbatim (the four helpers
`refuseHidden`, `closesFence`, `fenceMarker`, `indentedLine` and the two
recognizers copied unchanged, `refuse` and `bounded` stubbed — neither
carries a branch that reaches these counts), linted with a
`golangci-lint` binary built from this repository's own tool directive
(`github.com/golangci/golangci-lint/v2/cmd/golangci-lint`, `go.mod:8`)
under `cyclop` alone at `max-complexity: 1`. No command ran against this
repository's `.selftracked/` and nothing outside the scratch directory
was written.

**Sweep of the tracked tree.** `git ls-files` → **515** tracked files at
drafting. `git grep -l -F '<!--'` → **3** files, none of them a corpus or
a fixture: `.selftracked/dump.sql` (2 hits, both inside #195's own stored
title and note, which quote `<!--` as prose), `STATE.md` (1 hit, the same
note rendered into the events tail), and
`openspec/changes/a-corpus-is-data-not-documentation/proposal.md` (1 hit,
the residue paragraph that filed #195). **Zero** hits under `internal/`,
`test/` and `docs/` (`git grep -c -F '<!--' -- internal test docs` returns
nothing). The tracked testdata carries **39** `import --file` invocations
across **16** archives, and none of those archives contains the string at
all. **No tracked fixture, corpus, template or document changes behaviour
under this rule**, so every test shape needs a new run-time corpus rather
than an adapted fixture — the same finding the code-block sweep reported
for fences.

**Anchors opened this pass**, each read at the line cited **at drafting**
(the four `docs/v0-spec.md` entries marked → were re-derived on
2026-08-30 and the body of this proposal carries the later numbers;
this list records what was read, not where it now sits):
`docs/v0-spec.md:13` (revision 3.116 → 3.117), `:447` (the code-block
changelog entry's shape), `:1155` (`(rev 3.116) → this revision.` →
`:1171`, `(rev 3.117) → this revision.`), `:2198` (§6.2's
`import` row and its code-block clause → `:2214`), `:3159-3164` (§10's
clause → `:3175-3180`);
`docs/v0-test-design.md:3` (Revision 64), `:3844-3855`
(`TC-IMP-72`-`TC-IMP-83`), `:3873` (`TC-IMP-101`), `:4155-4157` (§13's
recount rule and its `1788 cases`), `:4172` (`TC-IMP | 101`);
`docs/v0-entity-state-reference.md:3` (Revision 40), `:256-264` (the
code-block landing's revision narration), `:4031` (§10.1's heading),
`:4046` (the row this change edits); `docs/migration-guide.md:141` (§4.1),
`:166-172` (the refusal enumeration);
`internal/verb/import_mdtable.go:25-38`, `:66-93`, `:124-167`, `:169-191`,
`:193-242`; `internal/verb/import_codeblocks_test.go` (whole file);
`internal/verb/tasks.go:117-119` (`refuse`), `:1410` (`editPrefix = 40`),
`:1426-1432` (`bounded`); `.golangci.yml:1-78`;
`openspec/changes/a-corpus-is-data-not-documentation/proposal.md` (whole
file), `openspec/changes/blank-text-names-its-invisible-set/proposal.md`
and `openspec/changes/import-opens-the-corpus-before-it-reads-it/proposal.md`
(for the current house form).

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0.
2. `go test ./internal/verb/ -run HiddenRecord` and
   `-run Import` — exit 0, covering the extended functions (the binding
   run is 3; this one is for the applier's own loop).
3. `go test ./internal/verb/` — exit 0.
4. The **red proof**, recorded as a transcript rather than asserted: the
   two shapes the ruling names — the comment-wrapped `## tasks` corpus and
   the commented worklog row — run against the pre-amendment binary
   (exit 0, rows landed, `S1 [DONE]`) and against the applying commit
   (exit 1, `{"code":"format"}`, the derived pair unchanged). A door test
   that was never green against the defect proves nothing.
5. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed §13 counts quoted (also run by `make gates`;
   named separately because those counts are the rider's evidence).
6. `make lint` — exit 0, run **in the checkout** (a lint run over a copy
   outside the checkout reports findings the gate does not), which is what
   settles whether the chosen dispatch shape clears `cyclop`.
7. `make gates` — exit 0.
8. `git diff --check` — exit 0 for whitespace.

Tracker evidence a fresh-context reviewer will look for: task **#195**
moved to its terminal status with a `note` naming this amendment and the
applying commit; a worklog row whose `gate` field carries the exit-0
results of 1, 3, 5, 6 and 7 and whose `review` field records the
fresh-context re-run; the spec's revision line (`docs/v0-spec.md:13`)
reading one revision higher than the number it landed on, with the
matching history entry; `docs/v0-entity-state-reference.md:3` and
`docs/v0-test-design.md:3` each one revision higher; and the residue
unchanged — CommonMark HTML block types 1 and 6 and YAML front matter
still green, still named, and still no tracker record of their own unless
the owner rules otherwise.

## Application addendum (2026-08-30)

Proposal commit `75e67b1`; applying commit `df2a119` — 6 files, 325
insertions, 55 deletions (`git show --stat df2a119`): `docs/migration-guide.md`,
`docs/v0-entity-state-reference.md`, `docs/v0-spec.md`,
`docs/v0-test-design.md`, `internal/verb/import_codeblocks_test.go`,
`internal/verb/import_mdtable.go`. Bookkeeping `cb49c52` (#195 DONE).

**Landed shape.** Spec revision 3.118 → **3.119** (`docs/v0-spec.md:13`
status line; history entry `:1196`). Test-design revision 66 → **67**
(`docs/v0-test-design.md:3`). Entity-reference revision 41 → **42**
(`docs/v0-entity-state-reference.md:3`). Ids: the proposal's tentative
`TC-IMP-102`-`112` held (`grep -n "^| TC-IMP-10[2-9]\|^| TC-IMP-11[0-2]"
docs/v0-test-design.md` → 11 rows, `:3962-3972`), no sibling having taken
them first. §6.2's clause lands appended at the import cell's end
(`docs/v0-spec.md:2266`); §10's mirror clause at `:3227-3233`; the
entity-reference's edited §10.1 row at `docs/v0-entity-state-reference.md:4107`,
its revision narration at `:730-746`; the migration-guide's enumeration
clause at `docs/migration-guide.md:166-172`. §13's counts, recomputed
this session (`python3 scripts/check-test-design.py --manifest
test/expected-fail.txt` against the landed design): "OK: 1807 cases, 28
prefixes", `TC-IMP: 112`, by class `char=176, contract=1583,
regression=48`, exit 0. Cyclop, as measured at application under a
cyclop-only config: `hiddenScan.read` **7**, `refuseHiddenRecords` **3**,
`opensComment` **2**.

**Two disclosed deviations of letter.** (1) Obligation 3's "an opener
inside a lawful cell" subtest (`internal/verb/import_codeblocks_test.go:298-299`)
runs through the family's shared `map[string]string` table and asserts a
green parse and a count of one task, but does not additionally assert the
task's title cell text (`a <!-- b`) — the arrow-marker mirror subtest
just above it stops at the same count. (2) Of the doc comments the
proposal re-stated verbatim, only `opensComment`'s
(`internal/verb/import_mdtable.go:252-255`) uses backticks, quoting
`<!--` as the proposal's own code does; the rest name the construct in
prose, with no backticked token.

**Verifier's nine PASS results at application:** `go build ./...`; `go
test ./internal/verb/ -run HiddenRecord` and `-run Import`; `go test
./internal/verb/`; the live throwaway transcript — a comment-wrapped
`## tasks` corpus refuses `{"code":"format"}` exit 1, "section heading
'## tasks' at line 4 is inside an HTML comment", and a closed one-line
`<!-- a note -->` before a lawful section imports exit 0 with one task;
`check-test-design.py --manifest test/expected-fail.txt`; `make lint`;
`make gates` — all exit 0.

**Re-run at addendum time**, against the applying commit in isolation (a
`git archive` extraction of df2a119, removed after use — the working tree
then carried the next wave's uncommitted changes, left untouched): `go
build ./...` exit 0; `go
test ./internal/verb/ -run 'HiddenRecord|Import' -v` — every subtest
PASS, comment shapes included; `go test ./internal/verb/` — ok; the live
transcript reproduced verbatim on a freshly built binary (hostile exit 1
naming the comment at line 4; lawful exit 0, one task); the same
1807-case `check-test-design.py` OK, exit 0; `go tool golangci-lint run
./internal/verb/...` — 0 issues.

**Evidence anchor.** Dump sha12 at this reading `6c1fa52b63a3`
(`git hash-object .selftracked/dump.sql | cut -c1-12`); date `2026-08-30`
(`date +%F`).
