# Change: a corpus is data, not documentation

Target: `docs/v0-spec.md` §6.2 (the `import` row — one clause on the
md-table reader) and §10 (the importer-obligations bullet, the same rule
as an obligation); `docs/v0-entity-state-reference.md` §10.1 rides along
(its refusals table is the mirror of §6.2's and already carries a row per
reader-level refusal); `docs/migration-guide.md` §4.1, which enumerates
the md-table reader's refusals for the adopter who authors one; new rows
in `docs/v0-test-design.md`. `internal/verb/import_mdtable.go` — a
code-block pre-pass ahead of `splitSections`. New red fixtures. **No
schema change, no schema-version bump, no change to §8.5, and no change
to the JSON reader.** Revision bump: the next free number at application
time (3.82 is current at drafting, `docs/v0-spec.md:447`).

Status: **accepted** · owner ruling **user-signed 2026-08-13**, recorded
verbatim in task #85's `status_note` (severity corrected in the same
ruling: **not** the bounded-wrong-message class it was filed as) · raised
2026-07-26 by task #85, unhomed · review tier FULL (plan §5, D-EP7) ·
**applied rev 3.83 spec-side** (§§6.2, 10) on 2026-08-13, with
`docs/v0-entity-state-reference.md` rev 14, `docs/migration-guide.md` §4.1
and `docs/v0-test-design.md` rev 27 riding along; **code applied
2026-08-13** — the pre-pass ahead of `splitSections`, with the two
recognizers named rather than inlined and the twelve test shapes below.

## Why

The md-table reader does not read markdown. It reads **lines**, and it
strips leading whitespace before deciding what each one is:
`splitSections` recognizes a section by
`strings.CutPrefix(strings.TrimSpace(line), "## ")`
(`internal/verb/import_mdtable.go:119`) and `parseTable` recognizes a data
row by `strings.HasPrefix(strings.TrimSpace(line), "|")` (`:136`).
Neither function has any concept of a fence, an indented block, or any
other construct that tells a human reader "this is an illustration, not a
record". Nothing between `os.ReadFile` (`internal/verb/import.go:204`) and
`parseMdTable` (`internal/verb/import_mdtable.go:52`) supplies one.

So a document that *documents* the corpus format imports as a corpus.
Measured 2026-08-13 against a binary built from this working tree, in
throwaway trackers created in a scratch directory outside this repository
(no command touched this repository's own `.selftracked/`), all four
shapes the ruling names reproduce:

1. **A fenced-only document imports green.** A file of prose whose single
   ```` ```markdown ```` block holds `## tasks` and one data row:
   `imported 0 path(s), 0 epic(s), 0 story(ies), 1 task(s), 0 worklog
   row(s)`, **exit 0**, and `list` then prints the illustration as a real
   backlog item. The fence characters are not even seen — they are lines
   that begin with neither `## ` nor `|`, so they fall into the section
   block and are discarded by `parseTable`'s pipe filter.

2. **A fenced row inside a real section joins that section's table.** A
   corpus with one genuine `## tasks` row, followed by prose saying "the
   row below is only an example of the shape, it is not part of the
   backlog", followed by that row in a fence: `2 task(s)`, exit 0. Both
   rows landed. `parseTable` collects **every** pipe line in the block
   between one `## ` heading and the next, and the fence is not a
   boundary to it.

3. **A fenced worklog row flips a materialized story's status — the
   unwithdrawable case.** A corpus whose `## worklog` section carries one
   genuine `IN-PROGRESS` episode for `S1`, then, in a fence, an
   illustration of "how a DONE episode is written": `1 story(ies), 2
   worklog row(s)`, exit 0, and `epic show demo` prints
   `stories: S1 [DONE]` over a two-row ledger. §6.2's materialization
   rule read the illustration as the story's **last** episode and settled
   the status on it. The damage does not stop at a wrong status: the
   worklog is append-only in the schema itself —
   `internal/schema/ddl.sql:233,235` are
   `RAISE(ABORT,'worklog is append-only')` on UPDATE and DELETE — and the
   `worklog` verb offers exactly one subverb, `add`
   (`worklog needs a subverb; one of: add`). **No verb can withdraw the
   row.** The operator's repair is a correction row appended beside it, or
   a rebuild of the tracker.

4. **A four-space-indented block imports the same way.** `## tasks` and
   its table indented four spaces: `1 task(s)`, exit 0. `TrimSpace` runs
   before both recognizers, so indentation is invisible to the reader in
   exactly the place CommonMark makes it decisive.

The corpus is authored by an operator or an agent migrating a prose
backlog (§10), which is precisely the population that writes documents
holding both records and examples of records. The failure is silent in
the direction that matters: it produces **more** rows than the author
meant, with a green exit and a counts line that agrees with itself, so
nothing downstream can report it. `verify` cannot: an illustration
imported as a row is a well-formed row.

**This is the A9 contract's mirror case.** A9 is the S9 critic finding
that made every md-table malformation loud
(`docs/research/2026-07-21-s9-import-critic-round.md:93-100`): the
separator row was discarded unchecked, duplicate headers overwrote, a
short data row was truncated, an unknown section was ignored — "Fix: make
every one of these a loud `refuse`, never a silent drop." Its repair
shipped and is quoted in the code as the reader's standing contract
(`internal/verb/import_mdtable.go:46-47`: "Every malformed structure is a
loud refuse, never a silent drop (A9)"). Four of A9's five clauses are
about the reader reading **less** than the file says — the dropped
separator row, the overwriting duplicate header, the truncated short row,
the ignored unknown section; the fifth, a malformed `dup_of` cell that
swallows its parse error, is the same silence in error form, data the
author wrote that never reaches the tracker. This defect is the reader
reading **more**, and A9's text has no clause covering surplus, which is
why the surplus half survived the round that closed the deficit half. The
principle underneath is one principle: the operator's file and the
reader's model of it must not diverge without a refusal.

**Why refusal and not skipping** — the ruling's option gamma, and its
stated ground. Both repairs need the same detector, so the choice is only
about what a detector **bug** costs. A reader that skips code blocks and
gets the boundary wrong drops a lawful row silently: A9's original defect,
re-created, in the one form nothing downstream can see. A reader that
refuses and gets the boundary wrong refuses a lawful corpus loudly, and
the author sees the refusal, reads the named construct and the quoted
line, and dedents. The failure mode of an under-detecting skipper is
invisible; the failure mode of an over-detecting refuser is a message.
That asymmetry decides it.

## What changes

### §6.2 — the md-table reader refuses a heading or a row inside a code block

One clause on the `import` row, joining the reader-level refusals already
stated there. Proposed wording:

> **A code block is data to this reader, so a corpus may not hide records
> in one.** A known section heading or a pipe row that occurs inside a
> **fenced** code block (a line of three or more backticks or tildes, up
> to its close — CommonMark's rule, a run of the same character at least
> as long as the opening one) or inside an **indented** code block (a line
> beginning with four spaces or a tab) is refused —
> `{"code":"format"}`, exit 1 — the message naming the construct it was
> found in, whether it was a heading or a row, the **1-based line number**
> in the corpus file, and the offending line **bounded** the way every
> corpus-supplied token this door quotes is bounded (§11.1, §6.1). The
> rule sits **inside the md-table reader** and not above the reader
> selection, which is the opposite of the empty-corpus and UTF-8 file
> checks: those two sit above because **both** readers reach the failure,
> while a code block is a markdown construct the JSON reader has no
> concept of, so a check above the selection would be a rule about a
> format only one reader parses. It is the loud-refusal contract's mirror
> case: that contract makes the reader refuse rather than read **less**
> than the file says, and this clause makes it refuse rather than read
> **more**. Refusal rather than silent skipping is the deliberate choice
> — both need the same detector, and a detector bug then refuses a lawful
> corpus loudly instead of dropping a lawful row silently, which is the
> failure this reader already ruled out once.

### §10 — the same rule as an importer obligation

§10's importer-obligations bullet is where an adopter meets the
importer's contract, and it is the section the migration guide is written
against. One sentence joins it: an md-table corpus that carries a section
heading or a pipe row inside a fenced or indented code block is refused
whole, before any row is written, and the refusal names the construct and
the line — an importer that read an illustration as a record would write
rows the author never authorized, and in the worklog those rows cannot be
withdrawn by any verb.

Stated as **this amendment's own new rule** rather than as an application
of an existing §10 clause. The two neighbouring clauses opened this pass
establish §10's disposition but do not cover the case: source
inconsistencies "are resolved *before* import — the close gates here are
stricter than hand-kept files, and that strictness is the point"
(`docs/v0-spec.md:2208-2211`), and "**an import that inserted nothing is a
refusal, not a green exit**" (`:2211-2213`). Both are about rows the
author meant; neither is about rows the author did not.

### `docs/v0-entity-state-reference.md` §10.1 — one row rides

§10.1 (`:3388`) is the mirror table of `import`'s obligations and
refusals, and it already carries one row per reader-level refusal — the
empty-corpus refusal, and "The refusal message distinguishes two causes —
**and a third case never reaches it**" (`:3402`), which is where the
unknown-section refusal is recorded. A new row records this one in the
same shape: the construct set, the refusal code and exit, what the
message names, the placement inside the reader, and the provenance
citation. Revision 13 → 14.

### `docs/migration-guide.md` §4.1 — one sentence for the corpus author

§4.1 (`:136-165`) is the only place an adopter is told what the md-table
reader refuses: "The headings are **lower-case and exact** … A heading may
appear at most once … A column outside its section's list is refused, as
is a data row whose cell count does not match its header." The new
refusal belongs in that enumeration, worded for an author rather than an
implementer: the reader reads every line of the file, so a section heading
or a table row inside a fenced or indented code block is refused — keep
worked examples of the format in a separate document, not in the corpus.

The guide needs no other change. Measured in the sweep below, it carries
**no fenced md-table example at all**: §4.1 documents the format in prose
plus a heading/column table whose cells hold `` `## paths` `` as inline
code (`:153-159`), which the reader does not recognize as a heading and
which is not inside any block. So the guide gains a sentence and loses
nothing.

## The mechanism

A **pre-pass** over the document, run inside `parseMdTable`
(`internal/verb/import_mdtable.go:52`) after its `looksJSON` guard and
before `splitSections` (`:58`). It walks the lines once, tracking two
states — open fence (closed only by CommonMark's own close rule: the same
character as the opening run **and** a run at least as long, so a `~~~`
block is not closed by a ```` ``` ```` and a four-backtick block is not
closed by a three-backtick line) and four-space-or-tab indentation — and,
for each line inside either, asks the reader's **own two recognizers**
whether that line would be read as a known section heading or as a pipe
row. The first line that would be refuses.

**The two states do not overlap; whichever construct opened first owns the
lines until its own close condition.** While a fence is open, an indented
line is fence content and changes no indent state. Inside an open indented
block, a fence-looking line is literal content and opens nothing — the
indent state governs. This is CommonMark's own reading, and stating it
here is what keeps the two failure directions off the table: a state that
exits early would put a line a renderer still shows as an illustration
back in front of the recognizers, silent and green, and a state that
sticks open would refuse a lawful corpus for a construct that had already
closed.

**Cost.** One more linear pass over bytes already in memory —
`readCorpus` (`internal/verb/import.go:203-205`) reads the corpus with
`os.ReadFile` and the whole document is resident before any reader sees
it, so the pre-pass adds a constant factor and no new class of exposure.
It does **not** add a size ceiling, and none exists to lean on: that
`os.ReadFile` is unbounded at every layer, and the project's one 64 MiB
constant is `load`'s per-value bound (`internal/load/build.go:77`), not
`import`'s. The missing ceiling is a defect with its own record —
**task #187** — and its own fix; this amendment neither closes it nor
depends on it.

A pre-pass rather than a check woven into `splitSections` and
`parseTable`, for two reasons. The refusal becomes **deterministic in
document order** — the first offending construct in the file is the one
named, regardless of which section it falls in or whether a lawful
section precedes it — where a check inside the walkers would report
whichever malformation the section loop reached first. And the two
recognizers stay single-sourced: the pre-pass asks the same predicates the
walkers use, so a heading spelling the pre-pass admits and the walker
reads is not a shape the two can disagree about.

**Proposed refusal**, matching the shape of the reader's existing `format`
refusals (`section %q has a header row but no separator row`;
`unknown section %q; md-table reads the lowercase headings …`):

- `code`: **`format`**, exit **1**. No new token. The mistake is one of
  corpus shape, which is what `format` names at this door for every other
  reader-level refusal; a corpus author matching on `code` learns nothing
  from a fifth token that routes to the same repair.
- `message`, heading form: `section heading "## %s" at line %d is inside
  a fenced code block; md-table reads every line of the corpus, so a
  fenced example imports as data` — with the kind `bounded`.
- `message`, row form: `pipe row %q at line %d is inside a fenced code
  block; md-table reads every line of the corpus, so a fenced example
  imports as data` — with the trimmed line `bounded`.
- `indented code block` substitutes for `fenced code block` in the
  indented form, so the message names the construct the author must find.
- The bound is `bounded` (`internal/verb/tasks.go:1088-1094`, the landed
  40-rune `editPrefix` at `:1072`) — the project's one truncation, whose
  own comment (`:1074-1082`) states that it bounds "the values `import`'s
  identifier refusals quote back" because the sink is "a message an agent
  reads rather than a row it stores". A corpus line is that sink exactly.
  It cuts by **rune**, so a multi-byte cell cannot be halved into an
  invalid sequence — the guarantee
  `invalid-utf8-is-refused-at-every-text-door` made load-bearing.
- The **line number** is new to this door and is the reason the pre-pass
  carries indices at all. Precedent: the corpus file's UTF-8 refusal
  reports a byte offset for the same purpose — an author has to find the
  place in an editor, and a 40-rune clip of a pipe row often ends inside
  the second cell.

## Sweep of tracked fixtures and corpora

Run this pass, as the ruling requires before the rule is proposed. Method:
`git ls-files` (448 tracked files) → for `.txtar` archives, split on the
txtar `-- name --` separators and scan each member; for `.md`/`.txt`
files (174), scan the file. The scanner is the proposed detector — fence
state closed on the same character at a run at least as long as the
opening one, plus four-space/tab indentation — asking
the reader's two recognizers on every line inside a block.

- **50 tracked txtar members are passed to `import --file`** across
  `internal/cli/testdata/` and `test/e2e/testdata/`. Counted this way:
  every tracked `.txtar` is split on the txtar member separator — a line
  of the exact shape `-- name --` — into its testscript and its named
  members; every `import --file` target in the testscript is resolved
  against that archive's member names; a member counts once however many
  invocations name it. That yields 54 `import --file` invocations over 23
  archives, naming 53 distinct targets, of which 50 are tracked members
  and 3 are generated at run time (next bullet). **Zero hits.** None of
  the 50 contains a backtick or tilde fence at all, and none has an
  indented heading or pipe row.
- **Three `--file` targets are generated at run time** from `corpus.tmpl`
  members (`internal/cli/testdata/import.txtar:40`,
  `import-materialized-story.txtar:51`,
  `import-range-endpoints.txtar:51`). Two of the three `sed` their
  template into a `corpus.json` — `import.txtar` and
  `import-range-endpoints.txtar`, both JSON, read by the JSON reader and
  so outside this amendment's scope entirely; only
  `import-materialized-story.txtar` produces a `corpus.md` that reaches
  the md-table reader. All three templates were opened and scanned
  regardless: no fence, no indented construct.
- **Four tracked files hold a line-start known md-table heading**:
  `internal/cli/testdata/import-empty.txtar`,
  `internal/cli/testdata/import-identifiers.txtar`,
  `internal/cli/testdata/import-materialized-story.txtar`,
  `test/e2e/testdata/TC-REG-20-close-conditions-state-their-qualifiers.txtar`.
  **Zero hits** in all four.
- **Across every tracked `.md` and `.txt` file: zero fenced or indented
  known section headings anywhere in the repository.** Three fenced
  **pipe rows** exist — two in `docs/v0-spec.md`, one in
  `docs/research/2026-07-18-go-stack.md` — in documents no test or script
  feeds to `import`.
- `docs/migration-guide.md`: no fenced md-table example (see §4.1 above).
- `docs/v0-bootstrap-corpus.json` is JSON and is out of the md-table
  reader's reach entirely.

**How each hit is affected: none is.** No tracked fixture, corpus,
template or document changes behaviour under the proposed rule — the
change is purely additive against the current fixture population, and
every test shape below therefore needs a **new** fixture rather than an
adapted one. The one visible difference outside the fixtures is on
documents nobody imports: feeding `docs/v0-spec.md` to
`import --format md-table` today refuses at exit 1 with
`unknown section "Revision history"` (measured); after the change it may
instead name a fenced pipe row. Both refuse; the second says something
truer about the file.

## Test obligations

The four shapes are the ruling's own, named in it. Each asserts the exit
code, the `code`, the message's named construct **and** that **no row of
any kind was written** — a refusal that fires after a partial insert
would leave exactly the unwithdrawable worklog rows this rule exists to
prevent.

1. **Fenced-only document.** Prose plus one ```` ```markdown ```` block
   holding `## tasks` and one data row → exit 1, `{"code":"format"}`, the
   message naming a **fenced code block**, a **section heading**, the line
   number and the bounded heading; no task inserted. Measured to import at
   exit 0 with `1 task(s)` today, so this is the red case for shape 1.
2. **Fenced row inside a real section.** A lawful `## tasks` section whose
   block also contains a fenced pipe row → exit 1, the message naming a
   **pipe row** and its line number; **neither** row inserted, the lawful
   one included, since the batch is rejected whole. Measured at `2
   task(s)`, exit 0 today.
3. **Fenced worklog row flipping a materialized story's status.** A
   `## worklog` section carrying a genuine `IN-PROGRESS` episode for `S1`
   and a fenced `DONE` illustration for the same story → exit 1, and the
   assertions that matter beyond the exit code: **no worklog row exists**
   and **no story `S1` exists**. Measured today at exit 0 with
   `2 worklog row(s)` and `S1 [DONE]`; an assertion on the exit code alone
   would not distinguish this from a refusal that fired after the append.
4. **Indented block.** `## tasks` and its table indented four spaces →
   exit 1, the message naming an **indented code block**. A tab-indented
   variant asserts the same, since the reader's `TrimSpace` treats the two
   alike.
5. **Lawful corpora are unaffected** — the regression that guards
   over-detection. Every existing md-table fixture still imports green
   (the sweep says all of them are in this class), and a corpus whose
   cells *contain* backticks or the word `code` inside a lawful,
   unindented table still imports: the rule is about a line's position in
   a block, never about its content.
6. **The unclosed fence.** A corpus whose fence opens and never closes, a
   lawful heading and table following it → refused, because everything
   after an unclosed opening fence is inside the block. Asserted so the
   fence-state machine's termination behaviour is pinned rather than
   discovered. A second corpus asserts the close **length** rule from the
   same machine: a four-backtick fence holding a three-backtick line
   followed by `## tasks` and a row → refused, since the shorter run is
   content and the outer block never closed.
7. **A fence inside an indented block.** A corpus whose four-space-indented
   region contains a fence line and then `## tasks` and a row → exit 1,
   the message naming an **indented code block** — the indent opened
   first and owns the lines, and the fence line inside it opened nothing.
8. **An indent inside a fenced block.** A corpus whose open fence contains
   four-space-indented lines and then `## tasks` and a row → exit 1, the
   message naming a **fenced code block**, not an indented one, and the
   refusal still firing at the fence's close rule rather than at a
   dedent. The two shapes together pin the precedence in both directions,
   so neither an early state exit nor a stuck-open state is discovered
   after the fact.
9. **The refusal is bounded and safe.** An offending line of 500 runes is
   quoted clipped at the 40-rune bound with the `…` marker, asserted
   against an independent oracle rather than by calling the function under
   test (precedent:
   `internal/verb/artifacts_test.go:122-132`'s `boundedCut`).
10. **The JSON reader is untouched.** A JSON corpus whose string value
    contains ```` ``` ```` or a four-space-indented line imports green.

## What this change does NOT do

Stated because each was reached during the measurement and is excluded by
the ruling's own scoping, not overlooked.

- **It does not make the md-table reader a markdown parser.** The rule
  covers exactly the two constructs the ruling names. Other constructs a
  human reads as "not data" stay as they are, and a whole **class** of
  them is **measured green and is a genuine residue**: the constructs a
  renderer treats as non-markdown content. Measured, each at exit 0 with
  `1 task(s)` — a `## tasks` section and table wrapped in an **HTML
  comment** (`<!-- … -->`); the same wrapped in a generic **HTML block**
  per CommonMark's types 1 and 6 (`<div>…</div>` and
  `<script type="text/plain">…</script>` both measured); and the same
  placed inside **YAML front matter**, the `---`-delimited block at the
  head of a file, which is delimited by neither a 3+ fence run nor four
  spaces and so lies categorically outside the two states this pre-pass
  tracks. Naming only the comment would say a one-construct problem where
  the measurement found a class. The whole class is the same defect as
  this one and is not covered by this ruling; it carries its own tracker
  record — **task #195**, whose note records the widened class — and needs
  its own decision. It is named here so the exclusion is deliberate rather
  than an oversight of the sweep.
- **Two adjacent constructs are already inert, measured, and need
  nothing.** A block-quoted corpus (`> ## tasks`, `> | … |`) is not
  recognized at all — `TrimSpace` leaves the `>` in place, so neither
  recognizer matches — and refuses today with the empty-corpus message. A
  `### tasks` heading is likewise unrecognized: the reader knows `## `
  only. Both are recorded so a later reader does not re-derive them as
  gaps.
- **It does not touch the JSON reader, `parseCorpus`'s selection, or the
  two checks above it.** The corpus file's UTF-8 byte check and the
  empty-corpus refusal keep their placement and their reasons; this rule
  is stated as the deliberate exception to that placement, with its
  ground given in the §6.2 clause.
- **It does not change §8.5, the schema, or the schema version.** No DDL
  change, no CHECK, no §8.6 bump; a corpus is not a dump and no dump
  migrates.
- **It does not narrow the reader's whitespace leniency below four
  spaces.** One to three spaces of indentation before a heading or a pipe
  row stays admitted, which is CommonMark's own ATX allowance and is what
  every existing fixture relies on.
- **It adds no escape hatch.** No `--allow-code-blocks` flag, no
  per-corpus opt-out. A corpus that needs an example of the format keeps
  it in another file; the refusal message says so.
- **It does not rewrite or repair existing rows.** A tracker that already
  imported an illustration keeps it — and in the worklog cannot do
  otherwise. This change closes the door; it is not retroactive.

## Consequences accepted

**A lawful four-space-indented table starts refusing.** Measured today: a
corpus whose `## tasks` section is followed by a list item introducing a
continuation table indented four spaces imports green at `2 task(s)`.
After this change it refuses. The cost is accepted because the ruling
names four-space indentation explicitly, because no block-level markdown
parser can distinguish list continuation from an indented code block
without becoming one, and because the repair is a single dedent that the
refusal's line number points straight at. The sweep found no fixture and
no tracked document in this shape.

**A refusal now fires on documents nobody meant as a corpus.** Feeding
this repository's own specification to the md-table reader will name a
fenced pipe row rather than an unknown section. That is a more accurate
message about a mistake that was already being refused.

## Choices this ruling does not pin

Named rather than silently decided, so the critic round can see them as
choices.

1. **Whether the message carries a line number.** The ruling says
   "bounded offending line", which reads either as the line's *text* or as
   its *position*. Proposed **both** — the precedent is the corpus file's
   UTF-8 byte offset, and a 40-rune clip of a pipe row frequently ends
   mid-cell. Cost: the pre-pass must carry indices, and no other md-table
   refusal reports a position today.
2. **The bound on the quoted line.** Proposed `bounded`'s landed 40
   (`internal/verb/tasks.go:1072`), matching every sibling refusal at this
   door. §11.1 assigns 40 to argv tokens, §4's bounds to stored
   identifiers and 1024 to prose; a corpus line is none of the three, so
   this reuses the nearest tier rather than opening a fourth. The
   alternative is a wider corpus-line tier stated in §11.1.
3. **Pre-pass versus a check inside `splitSections`/`parseTable`.**
   Proposed pre-pass, for determinism and single-sourced recognizers. The
   alternative is one fewer walk of the document.
4. **Which refusal wins for an unknown heading inside a fence.** The
   ruling scopes the new rule to a **known** heading, so as written a
   fenced `## Tasks` keeps today's message — measured:
   `unknown section "Tasks"; md-table reads the lowercase headings …`,
   exit 1. It refuses either way, but that message sends the author to
   fix the casing of a line that should not be read at all. Widening the
   rule to any `## `-shaped line inside a block is the alternative.
5. **Fence-close strictness — pinned here rather than left to the
   implementer**, because the loose reading fails silently. CommonMark's
   close rule has two dimensions and this change takes **both**: a closing
   fence uses the **same character** as the opening run **and** is **at
   least as long** as it. So a ```` ``` ```` inside a `~~~` block does not
   terminate it, and a three-backtick line inside a four-backtick block is
   **content, not a close**. The naive reading — any run of three or more
   toggles the state — pins only the character and lets an inner shorter
   run close the outer block: every heading and pipe row after it is still
   inside the fence to any renderer, but reaches the pre-pass un-fenced,
   is recognized, and imports green. That is this defect re-created inside
   its own repair, in the one direction nothing downstream can see, which
   is why the count rule is stated in the mechanism and not discovered in
   review.
6. **Whether a tab counts alongside four spaces.** Proposed yes; the
   ruling says "4-space-indented", and the reader's `TrimSpace` erases
   both identically, so excluding tabs would leave a hole shaped exactly
   like the one being closed.
7. **First offender versus enumeration.** Proposed: refuse on the first
   offending construct in document order, matching every other refusal at
   this door. Enumerating all of them would serve an author with many, at
   the cost of a message shape no sibling refusal uses.

## Evidence anchor

Every command was run 2026-08-13 against a binary built from this working
tree, in throwaway trackers created for the purpose in a scratch directory
outside this repository; no command touched this repository's own
`.selftracked/`, and no `selftracked` verb was run against it.

- **Shape 1**, fenced-only document: `imported 0 path(s), 0 epic(s), 0
  story(ies), 1 task(s), 0 worklog row(s) from fenced-only.md`, exit 0;
  `list` prints `#1 an illustrative task [OPEN]`.
- **Shape 2**, fenced row inside a real section:
  `imported … 2 task(s) …`, exit 0; `list` prints both `#1 a real task`
  and `#2 an example row`.
- **Shape 3**, fenced worklog row: `imported 0 path(s), 1 epic(s), 1
  story(ies), 0 task(s), 2 worklog row(s)`, exit 0; `epic show demo`
  prints `stories: S1 [DONE]` over `worklog: 1 S1 IN-PROGRESS` and
  `worklog: 2 S1 DONE`. Unwithdrawability:
  `internal/schema/ddl.sql:233,235` (`RAISE(ABORT,'worklog is
  append-only')` on UPDATE and on DELETE) and
  `worklog needs a subverb; one of: add`.
- **Shape 4**, four-space-indented block: `imported … 1 task(s) …`,
  exit 0; `list` prints `#1 an indented example [OPEN]`.
- **Tilde fence**, the same shape with `~~~`: `imported … 1 task(s) …`,
  exit 0.
- **The hidden-construct residue** (task #195), each `imported … 1 task(s)
  …`, exit 0: an **HTML comment** — `list` prints
  `#1 commented task [OPEN]`; a **`<div>` block** — `#1 a div-wrapped task
  [OPEN]`; a **`<script type="text/plain">` block**; and **YAML front
  matter** — `#1 a front-matter task [OPEN]`.
- **Four-space list continuation** (the accepted false positive):
  `imported … 2 task(s) …`, exit 0.
- **Block quote**: `{"code":"format","message":"blockquote.md: no md-table
  section was recognized, so no row was imported; …"}`, exit 1 — already
  inert.
- **`### tasks`**: the same empty-corpus refusal, exit 1 — already inert.
- **Fenced mis-cased heading**: `{"code":"format","message":"unknown
  section \"Tasks\"; md-table reads the lowercase headings …"}`, exit 1.
- **This repository's spec as a corpus**:
  `unknown section "Revision history"; …`, exit 1.
- Reader code, read this pass: `internal/verb/import_mdtable.go:52`
  (`parseMdTable`), `:44-51` (the A9 contract comment), `:108-128`
  (`splitSections`, the `TrimSpace`+`CutPrefix "## "` recognizer at
  `:119`), `:133-161` (`parseTable`, the `TrimSpace`+`HasPrefix "|"`
  filter at `:136`), `:89-91` (`refuseUnknownSection`);
  `internal/verb/import.go:203-213` (`readCorpus`, whose comment at
  `:194-202` states the above-the-selection placement this clause is the
  exception to), `:227` and `:231` (`readCorpus` then `parseCorpus`),
  `:239` (the empty-corpus test).
- The bound: `internal/verb/tasks.go:1072` (`const editPrefix = 40`),
  `:1074-1082` (its comment on the sink), `:1088-1094` (`bounded`, cutting
  by rune). The sibling proposals cite this constant at `:1071` and
  `bounded` at `:1087-1092`; the file has shifted one line since, and the
  numbers above are the ones read this pass.
- Spec and reference anchors, opened this pass: `docs/v0-spec.md:1328`
  (§6.2's `import` row), `:2208-2213` (§10's two neighbouring clauses),
  `:1149` (§6.1's render-bound pointer), `:2332` (§11.1's render bound),
  `:447` (rev 3.82 as current);
  `docs/v0-entity-state-reference.md:3388` (§10.1's heading), `:3402`
  (the unknown-section row), `:3` (Revision 13);
  `docs/migration-guide.md:136-165` (§4.1), `:153-159` (the heading table);
  `docs/v0-test-design.md:3` (Revision 26), `:2970-2974` (the TC-IMP-45–49
  block this change's rows join).
- A9: `docs/research/2026-07-21-s9-import-critic-round.md:93-100`.
- The sweep: `git ls-files` → 448 tracked files, 174 `.md`/`.txt`, 107
  `.txtar`; 54 `import --file` invocations over 23 archives naming 53
  distinct targets — 50 tracked txtar members plus 3 generated at run time
  from `corpus.tmpl` members; zero hits in all 53, and zero fenced or
  indented known section headings anywhere in the tracked tree.
- The ruling, verbatim in the tracker: `tasks.status_note` for #85 in the
  tracked dump.

## Application addendum (2026-08-13, spec-side application)

Recorded at application time, when the proposal's wording met the live
documents. Every judgment call the proposal did not pin is declared here.

1. **The §6.2 clause landed VERBATIM, at the END of the `import` cell**,
   after the UTF-8 material. No collision: the clause's own reasoning
   points at the two checks that sit above the reader selection ("the
   opposite of the empty-corpus and UTF-8 file checks"), and those are the
   two clauses the cell closes on, so a mid-cell insertion would have split
   the reference from its referent.
2. **One editorial addition to the verbatim wording: the amendment slug.**
   The proposal's blockquote carries none; every normative clause this cell
   holds names the amendment that introduced it, so an `(amendment …)`
   parenthetical naming this slug landed after the opening bold sentence,
   that sentence's period moving out of the bold span and to the end of the
   parenthetical — the one and only character-level departure from the
   blockquote, machine-diffed against it at application time. Nothing else
   in the clause was re-worded, re-ordered or dropped.
3. **§10's obligation landed as the closing sentences of the
   importer-obligations bullet**, after the UTF-8 obligation and in the
   same framing that obligation established one revision earlier — the
   amendment's own new rule, with the two neighbouring clauses named
   because they establish §10's disposition and not because they covered
   the case. The distinguishing sentence is this amendment's own: the two
   clauses are about rows the author **meant**, and neither says anything
   about rows the author did not.
4. **Revision 3.82 → 3.83**, the status line and the history entry both.
   The entry states the defect, the two sections, the message's three
   named parts, and the mirror-case reading, and it names the worklog as
   where the cost is unrecoverable.
5. **`docs/v0-entity-state-reference.md` rev 13 → 14, one row added to
   §10.1** and no other change: no existing row moves, no card, no
   invariant, no `SS-n`/`T-n` id. The row carries the construct set, the
   code and exit, what the message names, the placement inside the reader,
   the known-heading scope, and the accepted false positive — the same
   shape as the two reader-level refusal rows beside it.
6. **`docs/migration-guide.md` §4.1 gains two sentences, not one.** The
   proposal specifies one, worded for an author; the second names the list
   continuation and its repair, because §4.1 is the only place an adopter
   meets this reader's refusals and the accepted false positive is the one
   a lawful author is most likely to hit. The guide loses nothing — it
   carries no fenced md-table example, as the sweep measured.
7. **`docs/v0-test-design.md` rev 26 → 27, twelve rows added
   (`TC-IMP-72`–`TC-IMP-83`) and none edited.** Twelve rather than ten:
   obligation 6 is two red cases (the unclosed fence, the close-length
   rule) and the accepted false positive is pinned as its own row beside
   the over-detection regression, its assertion being a refusal rather
   than a green exit. §13's counts were recomputed by
   `scripts/check-test-design.py`, never by hand.
8. **The rows are `contract`, not `regression`.** §13 fixes the
   `regression` class to the audit tasks (#93–#98, #101–#123, plus #163),
   one row per task, and those ids drive `test/expected-fail.txt`'s
   inversion logic — a row for a defect fixed in the same landing must not
   enter it. The four ruling shapes cite #85 in their `cites` cell instead.
9. **§10's applied sentence departs from the proposed wording in two
   places** (declared post-application, caught by the verification pass):
   "a fenced or indented" gained an article ("or an indented"), and "and
   the refusal names the construct and the line" became ", the refusal
   naming the construct and the line" — a conjunction dropped for the
   participial form, to read as one clause inside the bullet it joins.
   The refusal's substance (construct + line, refused whole, before any
   row) is unchanged; the amendment-slug parenthetical rides as in §6.2.

## Application addendum, code side (2026-08-13)

Each item is an implementation judgment the proposal did not pin.

1. **The two recognizers were extracted and named** — `mdHeading` and
   `mdPipeRow` — and `splitSections` and `parseTable` now call them instead
   of spelling their predicates inline. That is what makes "the pre-pass
   asks the reader's own two recognizers" a mechanical guarantee rather
   than a duplicated spelling; both walkers are byte-equivalent to what
   they did before.
2. **The pre-pass is `refuseHiddenRecords`**, called from `parseMdTable`
   after the `looksJSON` guard and before `splitSections`, exactly where
   the mechanism section places it. `parseMdTable` now converts the corpus
   bytes to a string once and passes that string to both.
3. **Both construct names carry their article**, as a two-field
   `codeBlock` value (`a fenced code block` / `an indented code block`,
   `a fenced example` / `an indented example`). The proposal's template
   reads "is inside a %s" and says `indented code block` substitutes for
   `fenced code block`; substituting the noun phrase alone would have
   produced "a indented code block" and left the trailing clause saying
   "a fenced example" about an indented one. The article and the adjective
   travel together so the refusal reads as a sentence in both forms and
   says something true in both.
4. **The fence close is a helper, `closesFence`**, applying CommonMark on
   both dimensions plus the info-string rule: a closing fence carries
   nothing but whitespace after its run. The extraction was forced by the
   `cyclop` gate, which the inlined form sat two branches above.
5. **A fence line is recognized only below four spaces of indentation.**
   CommonMark's own rule, and it is the strict direction: a deeper line is
   indented-code content, so a four-space-indented run of backticks inside
   an open fence does not close it. The loose reading would end the state
   early and put a line a renderer still shows as an illustration back in
   front of the recognizers, silent and green.
6. **Indentation is judged per line, not carried as a state.** CommonMark
   ends an indented code block at the first non-blank line indented below
   four spaces, which is exactly what the per-line test computes; and while
   a fence is open the indent test is never reached, so the
   first-opened-owns-the-lines rule holds without a second state variable.
7. **The heading arm is scoped to a KNOWN heading**, per the proposal's
   choice 4: a fenced `## Tasks` still meets `refuseUnknownSection`, its
   stated home. The pipe-row arm has no such scope — every pipe row inside
   a block refuses, the separator row included, though in a fenced table
   the heading is the first offender in document order.
8. **The info string of an OPENING backtick fence is not validated.**
   CommonMark forbids a backtick in it; admitting one opens a fence where
   CommonMark opens none, which over-detects and therefore refuses loudly
   rather than dropping silently — the asymmetry the ruling decided on.
9. **The tests live in `internal/verb/import_codeblocks_test.go`**, the
   per-amendment file convention the UTF-8 sibling established. Every
   hostile corpus is built at run time from Go string literals, so no
   tracked file in this repository holds a shape the reader must refuse,
   and no txtar fixture was added: every obligation is an assertion on a
   message or on the serialized store, which the Go tests state directly.
10. **"No row was written" is asserted as a byte-identical derived pair**
    (`requireUnchanged`, the UTF-8 sibling's helper), which covers every
    column the verb would have touched without naming them one by one;
    shape 3 adds an explicit read of the post-refusal dump for `S1` and for
    any `worklog` insert, since those are the rows the rule exists for.
11. **No schema, loader, §8.5 or JSON-reader change**, as the proposal
    excludes: the changed code is `internal/verb/import_mdtable.go` and its
    new test file.
