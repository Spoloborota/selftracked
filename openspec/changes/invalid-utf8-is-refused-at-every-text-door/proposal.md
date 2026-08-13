# Change: invalid UTF-8 is refused at every text door

Target: `docs/v0-spec.md` §8.1 (one new refusal paragraph after §8.1's
single body paragraph, and a re-wording of the C0+DEL framing clause
inside it), §6.2 (the `import` row — one clause on the corpus file) and
§10 (the importer-obligations bullet, the same clause as an obligation);
`docs/v0-test-design.md` — **TC-DISP-43 is rewritten** (it currently
blesses storing the invalid byte) and `docs/v0-entity-state-reference.md`
§2.2 invariant 2 rides along, since it quotes §8.1's framing clause
verbatim and carries its heading. `internal/verb/pipeline.go` —
`validateText` gains the validity predicate; `internal/verb/import.go` —
a raw-bytes check between `os.ReadFile` and `parseCorpus`. New red
fixtures. **No schema change, no schema-version bump, no change to
§8.5.** Revision bump: the next free number at application time (3.80 is
current at drafting, and the sibling proposal named under "Ordering"
below is also pending and unapplied, so whichever lands first takes the
next number).

Status: **accepted** · owner ruling **user-signed 2026-08-13**, recorded
verbatim in task #83's `status_note` · raised 2026-07-26 by task #83
under epic `hardening`, re-scoped by the same ruling from "import
silently replaces invalid UTF-8" to the whole door class · review tier
FULL (plan §5, D-EP7) · **applied rev 3.82 spec-side** (§§6.2, 7, 8.1,
10) on 2026-08-13, with `docs/v0-entity-state-reference.md` rev 13 and
`docs/v0-test-design.md` rev 26 riding along; **code applied
2026-08-13** — both mechanisms, the `epic dissolve --why` door (task
#194) and R17's validity clause, the second-lander interaction items of
the Ordering section landing with them.

## Why

§8.1's first claim about the dump file is `UTF-8, LF, trailing newline`
(`docs/v0-spec.md:1475`). It is a claim about the **file**, and the file
is one of the two artifacts this repository tracks in git. Measured
2026-08-13 against a binary built from this working tree, in throwaway
trackers in a scratch directory outside this repository, that claim is
false at three doors and no rule anywhere reports it:

1. **The verb doors store the raw bytes.** `create --title` carrying a
   lone `0xff` exits **0** (`{"ref":"#1"}`), and after the write **both**
   tracked artifacts fail to decode: `.selftracked/dump.sql` at byte
   19218 and `STATE.md` at byte 346. `edit <id> --title` behaves the
   same. The gate they pass through is `validateText`
   (`internal/verb/pipeline.go:451-464`), and it passes them by
   construction: `for _, r := range s` over an invalid byte yields
   `utf8.RuneError` (U+FFFD), which is neither `< 0x20` nor `0x7f`, so
   the loop's predicate can never see the invalid byte it was handed.

2. **The md-table corpus stores the raw bytes.** A `## tasks` cell
   carrying `0xff` imports at exit 0 —
   `imported 0 path(s), 0 epic(s), 0 story(ies), 1 task(s), 0 worklog
   row(s)` — and `dump.sql` fails to decode at byte 19222. The corpus
   **is** routed through the same gate
   (`internal/verb/import_insert.go:259-319` → `validateText`), which is
   why a C0 byte in the same cell refuses correctly
   (`{"code":"control-chars","message":"task contains a control
   character (0x1f); dump rows are one line each"}`, exit 1). The gate is
   reached; its predicate is the hole.

3. **The JSON corpus substitutes U+FFFD, silently.** The same byte in a
   JSON `title` imports at exit 0 with **no warning**, and what lands is
   `EF BF BD` — `encoding/json` replaced it while decoding
   (`internal/verb/import.go:382-423`). The dump stays valid UTF-8 and
   the operator's data is silently changed. This is the one door that
   **cannot** be closed at the write-time gate: by the time the value
   reaches `validateText` it is already valid UTF-8, and the original
   bytes are gone.

And nothing downstream reports any of it. On the tracker of measurement
1, `verify` full exits **0** — `verify full: 0 violation(s), 2
advisory`, both advisories about hooks. `load` round-trips the damage:
the invalid dump loads at exit 0 (`--force` in an initialized instance;
plain `load` in a fresh clone with no `db.sqlite`, which is the shape an
adopter meets), and the regenerated `dump.sql` is **byte-equal** to the
invalid one it was loaded from. So the invalid bytes survive every
mechanism this specification has for noticing that something is wrong.

The damage class is not new here. `#107` fixed it once, at a different
site: an `edit`'s 40-byte prefix cut mid-rune and put an invalid sequence
into both tracked artifacts (`TC-REG-13`,
`internal/verb/rune_boundary_test.go`). That fix guarantees the tool
never *creates* an invalid sequence by cutting. It says nothing about a
caller *supplying* one, which is every door above.

**The ruling is option A: refuse.** Not repair, not warn. A store that
admits an invalid byte publishes a tracked file whose stated encoding is
false, and every consumer that decodes it — git's own diff rendering, the
loader on another machine, the agent reading `STATE.md` at session start
— is entitled to the claim §8.1 makes.

## What changes

### §8.1 — the UTF-8 claim gains its write-time guarantee

A new paragraph after §8.1's single body paragraph. §8.1 has **no
internal paragraph breaks** — `docs/v0-spec.md:1474-1498` is one
continuous paragraph, the next blank line is `:1499` — so the line
anchor, not a paragraph boundary, pins the insertion point, and the
paragraph the new one follows is the same paragraph that makes the
`UTF-8` claim being defended. Proposed wording:

> **Every stored text value is valid UTF-8, and that is a write-time
> refusal.** This section's `UTF-8` is a claim about the dump **file**,
> and it holds only if no column holds a byte sequence that is not valid
> UTF-8 — the serializer copies column bytes, it does not transcode them.
> So every write door refuses a value that is not valid UTF-8, at the
> same boundary the control-character gate sits on and for a **different**
> reason: that gate protects the one-line-per-row grammar, this one
> protects the file's stated encoding, and a value can break either
> without breaking the other. The refusal names the field and the byte
> offset of the first invalid sequence and quotes **no fragment** of the
> value; a refusal in this class that does quote one renders it with
> **escaped** bytes (`\xff`), never raw, because the message itself rides
> a JSON `error.message` and a refusal that emitted the invalid bytes
> would be the defect's second copy. The rule sits at the write door
> rather than at the serializer because a serializer that met such a
> value could only fail late, on an artifact the operator already
> believes was written.

The escaping clause is a rule for any future refusal in this class, not
a description of what the two mechanisms below do: both ship messages
that quote nothing of the value, naming only the field or file and an
offset. It is stated anyway because the class is what the spec governs,
and the convention it points at is already the codebase's — `%q`, which
renders an invalid byte as the literal `\xff` rather than passing it
through (precedent: the `containment` refusal quoting an operator-supplied
path, `internal/verb/artifacts.go:352`).

### §8.1 — the C0+DEL framing clause is re-worded

The parenthetical at `docs/v0-spec.md:1489-1495` currently reads that
"**the gate's one job** is that data can never break the one-line-per-row
dump grammar". With the paragraph above in place that sentence is false
by one word: it is no longer the only write-time rule on text bytes.
Proposed re-wording of the clause, everything else in the parenthetical
unchanged:

> … — **deliberately C0 plus DEL**, `r < 0x20 || r == 0x7f`, and not the
> whole Unicode Cc category: **this gate's** job is that data can never
> break the one-line-per-row dump grammar, every codepoint that could is
> in C0, and the C1 range and U+2028/U+2029 pass through as the ordinary
> text they are to this serializer — amendment
> `the-control-character-gate-names-its-set`. It is **one of two**
> write-time rules on text bytes, not the only one; the UTF-8 validity
> refusal below is the other, and the two stay separate because they
> protect two different claims — the line grammar and the file's stated
> encoding.

`docs/v0-entity-state-reference.md:575-594` quotes that clause verbatim
under the heading "**C0 and DEL never enter the store**" and inherits its
reading. It rides this amendment the way it rode
`the-control-character-gate-names-its-set` (which it cites at `:585`):
the quoted clause is refreshed and the invariant's text records that C0+
DEL is now one of two write-time text-byte rules. The heading itself
stays accurate and is not rewritten — the invariant it names is still
true.

### §6.2 — `import` validates the corpus file as bytes, before parsing

One clause on the `import` row. Proposed wording:

> **The corpus file is validated as bytes before either reader runs**: a
> file that is not valid UTF-8 is refused — `{"code":"format"}`, exit 1 —
> naming the byte offset of the first invalid sequence and nothing of its
> content. The check sits above the reader selection and not inside a
> reader, for the same reason the empty-corpus refusal does: the two
> readers fail **differently** — md-table carries the raw bytes through
> to the write-time gate, while the JSON reader has already replaced them
> with U+FFFD by the time it returns — so a check inside either one would
> leave the other's failure standing, and the JSON half is not catchable
> downstream at all, its evidence having been consumed by the decoder.

### §10 — the same clause as an importer obligation

§10's importer-obligations bullets are where an adopter meets the
importer's contract. One sentence joins them: a corpus file that is not
valid UTF-8 is refused whole, before any row is read, and the refusal
names the byte offset so the author can find it in an editor — an
importer that silently rewrote the operator's bytes would be changing
data without being asked.

Two §10 clauses, opened and read this pass, put repair on the **author's**
side of that door rather than the importer's: source inconsistencies
"are resolved *before* import — the close gates here are stricter than
hand-kept files, and that strictness is the point"
(`docs/v0-spec.md:2128-2130`), and "**an import that inserted nothing is
a refusal, not a green exit**" (`:2130-2131`), whose reason — "a batch
verb's exit 0 is a claim that the batch landed" (`:2132-2133`) — is the
same reason a corpus of undecodable bytes must not import at all.
Neither clause says anything about **bytes**, so this obligation is
stated as **this amendment's own new rule**, not as an application of an
existing one; the two are named because they establish §10's
disposition, not because they already cover the case.

## The two mechanisms

**Mechanism 1 — `utf8.ValidString` in `validateText`
(`internal/verb/pipeline.go:451`).** One predicate at the gate that
almost every user-supplied string already passes through: 22 call sites
across `internal/verb` plus the corpus's own walk
(`internal/verb/import_insert.go:259-319`), so it closes the verb doors
that reach the gate, and the md-table corpus, in one place.

**One verb door does not reach it, and closing it is part of this
mechanism.** `epic dissolve --why` calls `validateText` nowhere:
`epicDissolve` (`internal/verb/epics.go:194`) writes `why` raw into
`epics.status_note` (`:210`), into the epic event's detail (`:214`,
`"dissolve: " + why`), and — through `dissolveStories` (`:248`) — into
every auto-dissolved story's worklog note (`:265`). Measured in this
proposal's critic round on 2026-08-13, in a throwaway tracker outside
this repository: `epic dissolve <slug> --why` carrying a lone `0xff`
exits **0** and `dump.sql` then fails to decode at byte 19235; the same
flag carrying `0x1f` lands the control byte raw in the dump. So the door
bypasses the **existing** control-character gate too, which makes it a
live defect against §8.1 as it reads today, independent of this
amendment; it is recorded as such in **tracker task #194**. The
implementation obligation this amendment therefore carries:
`validateText` is wired over `--why` in `epicDissolve`, covering all
three write sites named above, so that "every verb door" is a property
mechanism 1 holds rather than one it asserts. Proposed refusal:

- `code`: **`invalid-utf8`**, a new token. Exit **1** (a verb-body
  refusal, §6.1).
- `message`: `%s is not valid UTF-8 (first invalid byte at offset %d)`,
  with the flag or field name the existing gate already carries as `%s`
  — mirroring `control-chars`'s shape (`"%s contains a control character
  (0x%02x); dump rows are one line each"`) so the two rules read as
  siblings.
- Order: the validity check runs **first**, before the codepoint loop.
  A value that is not valid UTF-8 has no codepoints to report, and the
  existing loop would name a `0xfffd` the input never contained.

**Mechanism 2 — raw-bytes validation of the corpus file, between
`os.ReadFile` (`internal/verb/import.go:205`) and `parseCorpus`
(`:209`).** `utf8.Valid(data)` on the bytes as read. Proposed refusal:
`{"code":"format"}`, exit 1 — joining the reader-level `format` refusals
rather than inventing a token for a file-level fault — with the message
naming the file and the byte offset of the first invalid sequence and
quoting **nothing** of the file's content. Placement is normative: above
`parseCorpus`, so it covers both readers and precedes the empty-corpus
refusal, which answers a different question. The two are near neighbours
but not adjacent lines: `parseCorpus` is called at
`internal/verb/import.go:209` and the empty-corpus check (`c.rows() ==
0`) at `:217`, with the comment block that explains that refusal's own
placement (`:210-216`) between them.

The two overlap deliberately on the md-table path — mechanism 2 refuses
that file, and mechanism 1 would have refused its values — and that
overlap is not redundancy to be optimized away: mechanism 2 gives the
author a byte offset in the file they wrote, while mechanism 1 is what
holds if a future reader is added, or if a value reaches the write path
by another route.

## TC-DISP-43 — rewrite direction

`docs/v0-test-design.md:2445` today seeds the write-gate fuzz family at
"`\x00`, `\x1f`, `\x20`, `\x7e`, `\x7f`, U+0080, U+2028, U+2029 and an
invalid UTF-8 byte", with the property "a value is refused **exactly
when** it holds a codepoint below `\x20` or equal to `\x7f`, and every
stored value survives a dump/load round trip". Read against the seeds,
that property puts the invalid byte on the **stored** side and then
asserts it round-trips — which is exactly what was measured, so the row
does not merely fail to catch the defect, it certifies it.

Direction of the rewrite, the row's id and seed list otherwise unchanged:

- The property becomes **two disjuncts**: a value is refused exactly when
  it holds a codepoint below `\x20`, or equal to `\x7f`, **or is not
  valid UTF-8**.
- The invalid-UTF-8 seed moves to the **refused** side, and the row says
  so explicitly rather than leaving it to the reader to derive from the
  predicate — that derivation is what produced the current text.
- The round-trip clause is **scoped to values that are stored**, since a
  refused value has nothing to round-trip.
- One clause is added to the property, because it is the damage the rule
  exists to prevent and no other row asserts it: after any refusal in
  this family, `dump.sql` and `STATE.md` **decode as UTF-8**.

Its neighbours are untouched and are named so the applier does not widen
the edit: TC-DISP-34/35 (U+0080 and U+2028 **stored**) and TC-DISP-40
(the grammar-preservation round trip) are about valid UTF-8 throughout
and stay exactly as they are.

## Test obligations

Each is written against a door the ruling measured, and each asserts on
**bytes**, never on a rendered string — a terminal and a JSON encoder
both substitute U+FFFD on the way out, which is how this class stayed
invisible.

1. **Verb argv, refused**: `create --title` and `edit <id> --title`
   carrying a lone `0xff` → exit 1, `code` as fixed above, **no row
   inserted**. A column sample mirroring TC-DISP-37's shape — `epic
   create --goal`, `park --why`, `criteria add --text`, `story block
   --reason` and **`epic dissolve --why`** — refuses on each. The last is
   the door that reaches no gate today (mechanism 1, tracker task #194),
   and it is the red case: a sample built from the doors that already
   call `validateText` passes green over the one door that does not,
   which is how this hole survived. Its assertion covers all three of
   that verb's write sites — the epic's `status_note`, the epic event's
   detail, and the auto-dissolved stories' worklog notes — since a check
   on the first alone would leave the cascade writing raw bytes.
2. **The artifacts stay valid**: after each refusal in (1), `dump.sql`
   and `STATE.md` decode as UTF-8, asserted on the file bytes. This is
   the assertion that would have failed before the change; a test that
   only checks the exit code passes today against the broken binary for
   the argv doors it does not cover.
3. **md-table corpus, refused**: a `## tasks` cell carrying `0xff` →
   exit 1, no row inserted, both artifacts unchanged and valid.
4. **JSON corpus, refused before decoding**: the same byte in a JSON
   string → exit 1, and — the assertion that matters — **no `EF BF BD`
   anywhere in the store**, checked on the dump bytes. A test asserting
   only the exit code cannot tell this door from a decoder that
   substituted and then refused for another reason.
5. **The refusal messages are safe**: every message from (1), (3) and (4)
   is itself valid UTF-8 and contains no raw invalid byte, asserted on
   bytes (precedent for the shape: `internal/load/meta_test.go:192-195`).
6. **Lawful content is unaffected**: a corpus and a verb call carrying
   multi-byte UTF-8 — including U+0080 and U+2028, which the
   control-character gate deliberately stores — still import and still
   store. The regression this guards is a validity check written as an
   ASCII check.
7. **TC-DISP-43's fuzz family** re-seeded per the rewrite above, with the
   invalid-byte seed on the refused side.

## Ordering and compatibility with the pending sibling proposal

`openspec/changes/text-rules-gain-a-bound-and-a-detection-half/` is
accepted, user-signed the same day, and also unapplied. The two touch
**neighbouring sentences inside §8.1's single body paragraph**
(`docs/v0-spec.md:1474-1498`, no internal breaks — so "neighbouring" is a
claim about line distance, not about a paragraph boundary that does not
exist), so the interaction is stated here rather than discovered by the
second applier.

- **No sentence is edited by both.** The sibling *appends* a class
  sentence ("These **write-time text rules** — this control-character
  gate and §4's identifier grammar and bounds — constrain what a **verb**
  may write…"). This amendment re-words a clause *inside* the existing
  parenthetical and appends a *different* paragraph. Either order applies
  cleanly as text.
- **Whichever lands second owns two one-clause updates**, named here so
  they are not inferred:
  1. The sibling's class enumeration must list this rule as a member —
     "this control-character gate, **the UTF-8 validity refusal**, and
     §4's identifier grammar and bounds". If the sibling lands first, the
     applier of this amendment adds that member; if this one lands first,
     the sibling is authored already carrying it.
  2. The sibling's **R17** row ("no text column holds a C0 control
     character or DEL — … — and every identifier matches §4's grammar
     **and** its bound") gains one clause: **and every text column holds
     valid UTF-8**, with a red fixture built the way R17's fixture
     obligation requires — a crafted dump `load`ed into a scratch
     tracker, which after this amendment is the *only* remaining way to
     reach the state, since no door will produce it.
- **The mechanisms do not collide.** The sibling changes render clips,
  argv echo sites and §4 bounds; it does not touch `validateText`'s
  predicate and does not touch either import reader. This amendment
  touches exactly those two places and no render site.
- **Neither blocks the other.** Both are stated as independent, and the
  only shared risk is a wholesale rewrite of the §8.1 paragraph by
  either applier — which the amendment flow forbids for exactly this
  reason.

## What this change does NOT do

Stated because each was reached during the measurement and excluded by
the ruling's own scoping, not overlooked.

- **It adds no detection half.** An instance that already stores an
  invalid byte stays green: measured, `verify` full exits 0 on such a
  tracker. This amendment closes the doors; the stored-value check is
  R17's clause under the sibling proposal above, and if that proposal
  does not land, this residue is open and this sentence is where it is
  recorded.
- **It does not close `criteria check`'s evidence door** — measured, and
  the ruling's two mechanisms do not reach it. `runOne`
  (`internal/verb/close_conditions.go:217-237`) writes a failing
  criterion's evidence from the subprocess's own output
  (`executeCriterion`, `internal/verb/criteria.go:30-42`) straight into
  `epic_criteria.evidence` with **no** `validateText` call anywhere on
  the path. Measured on a throwaway tracker: a criterion whose command
  emits `0xff` and a TAB and exits non-zero stores both bytes, and
  `dump.sql` fails to decode at byte 19420 — so this door bypasses the
  *control-character* gate as well, which makes it a defect against
  §8.1's existing rule and not only against the one proposed here. Its
  `firstLine` helper additionally clips at a **byte** index
  (`criteria.go:50-52`, `s[:clip]`), which is `#107`'s cut-mid-rune class
  at an unfixed site. It is excluded here because the fix is not the
  ruling's: a subprocess's output is not a caller's argument, so refusing
  it would fail a criterion for what its command printed. That door needs
  its own tracker record and its own decision — sanitize, escape, or
  refuse — and it is named here so the exclusion is deliberate.
- **It does not change §8.5.** A dump carrying invalid bytes still loads:
  measured at exit 0, plain `load` in a fresh clone and `load --force` in
  an initialized one, the regenerated dump byte-equal to the source.
  That is §8.5's ratified scope — statement shape and literal token form,
  not value domains — and narrowing it here would be a different
  amendment.
- **It does not widen the control-character gate.** C0+DEL stays settled
  (`the-control-character-gate-names-its-set`); this rule is a second,
  separate predicate over the same values, and the re-worded framing
  clause says so.
- **It does not rewrite or repair existing rows.** A tracker already
  carrying an invalid byte keeps it; the write pipeline heals, `verify`
  observes, and neither is retroactive.
- **It does not touch the schema.** No CHECK, no DDL change, no
  §8.6 version bump — the dump's DDL block is byte-equal before and
  after, so no dump migrates.

## Consequences accepted

An adopter's corpus that today imports "successfully" through the JSON
reader will start refusing. That is the point: those imports were
changing the operator's bytes without saying so, and the refusal names
the offset where the file needs fixing. The md-table and verb doors lose
nothing an operator meant to write — an invalid byte sequence is not a
character anyone typed on purpose.

Two refusal tokens now exist for what a reader may think of as one rule
(`control-chars` and `invalid-utf8`). Accepted deliberately: §6.1's
tokens name the caller's mistake, the two mistakes are different, and
`control-chars` is already pinned to the control-character gate by a
char-level test row (TC-DISP-41).

## Choices this ruling does not pin

Named rather than silently decided, so the critic round can see them as
choices:

1. **The `code` token for mechanism 1.** Proposed `invalid-utf8`; the
   alternative is reusing `control-chars`, whose in-code comment already
   frames it as "every §8.1 text-hygiene refusal"
   (`internal/verb/pipeline.go:42-43`). Reuse costs a misnamed token and
   collides with TC-DISP-41's pin; a new token costs one more entry in
   the vocabulary a caller matches on.
2. **The `code` token for mechanism 2.** Proposed `format`, matching the
   reader-level refusals it stands beside; `invalid-utf8` there too would
   read as one rule at two doors.
3. **Whether the refusal message names a byte offset at all.** Proposed
   yes for both mechanisms (an author needs to find it); the alternative
   is naming only the field, which leaks strictly less about the input.
4. **Whether the validity check precedes or follows the codepoint loop**
   inside `validateText`. Proposed precedes, for the reason given above.

## Evidence anchor

Every command below was run 2026-08-13 against a binary built from this
working tree, in throwaway trackers created for the purpose in a scratch
directory outside this repository; no command touched this repository's
own `.selftracked/`.

- Verb door: `create --title` with a lone `0xff` → `{"ref":"#1"}`, exit
  0; `.selftracked/dump.sql` fails UTF-8 decoding at byte 19218 and
  `STATE.md` at byte 346. `edit <id> --title` with `0xfe` → exit 0.
- Detection: `verify` on that tracker → `verify full: 0 violation(s), 2
  advisory` (both R11 hook advisories), exit 0.
- md-table door: a `## tasks` cell with `0xff` → `imported 0 path(s), 0
  epic(s), 0 story(ies), 1 task(s), 0 worklog row(s)`, exit 0; dump fails
  decoding at byte 19222. The same cell with `0x1f` →
  `{"code":"control-chars","message":"task contains a control character
  (0x1f); dump rows are one line each"}`, exit 1 — the gate is reached.
- JSON door: the same byte in a JSON `title` → exit 0, no warning; the
  dump decodes cleanly and the stored bytes are
  `json bad \xef\xbf\xbd byte`.
- Round trip: the invalid dump `load --force`s at exit 0 into a fresh
  instance and the regenerated dump is **byte-equal** to it; with
  `db.sqlite` absent, plain `load` accepts it at exit 0.
- `criteria check` door: a runnable criterion emitting `0xff` and a TAB
  and exiting non-zero stores both in `epic_criteria.evidence`; the dump
  fails decoding at byte 19420.
- Code, read this pass: `internal/verb/pipeline.go:451-464`
  (`validateText`, `for _, r := range s`, `r < 0x20 || r == 0x7f`),
  `:42-43` (`codeControlChars = "control-chars"`);
  `internal/verb/import.go:205` (`os.ReadFile`), `:209` (`parseCorpus`),
  `:382-423` (`parseJSON`, `encoding/json` decode);
  `internal/verb/import_insert.go:259-319` (the corpus's walk into
  `validateText`); `internal/verb/close_conditions.go:217-237`
  (`runOne`), `internal/verb/criteria.go:30-55` (`executeCriterion`,
  `firstLine`).
- Spec and design anchors, opened this pass: `docs/v0-spec.md:1475`
  (`UTF-8, LF, trailing newline`), `:1489-1495` (the escape contract and
  the C0+DEL parenthetical); `docs/v0-test-design.md:2445` (TC-DISP-43),
  `:3026` (TC-REG-13, `#107`'s regression);
  `docs/v0-entity-state-reference.md:575-594` (§2.2 invariant 2).
- The ruling, verbatim in the tracker: `tasks.status_note` for #83 in the
  tracked dump.
## Application addendum (2026-08-13, spec-side application)

Recorded at application time, when the proposal's wording met the live
documents. The sibling `text-rules-gain-a-bound-and-a-detection-half` had
already landed (spec rev 3.81, code `72de5af`), so this is the **second**
lander and owes the interaction items of the Ordering section.

1. **The §8.1 paragraph's anchor moved with the sibling.** The proposal
   pins the insertion point by line (`docs/v0-spec.md:1474-1498`, one
   paragraph, no internal breaks). The sibling appended its class
   sentence to that same paragraph, so the new paragraph landed after the
   paragraph **as the sibling left it** — still §8.1's single body
   paragraph, still the first blank line after it. The applied paragraph
   ends with the amendment slug in parentheses, this document's habit for
   a normative paragraph a proposal introduced.
2. **The C0+DEL re-wording landed inside the parenthetical.** The
   proposal's replacement clause ends with a full sentence, so the
   parenthetical now closes after "the file's stated encoding)" and the
   serializer's semicolon chain resumes at "; NULL emitted only for …"
   unchanged.
3. **Interaction item 1** (the sibling's class enumeration) landed as
   "this control-character gate, **the UTF-8 validity refusal**, and §4's
   identifier grammar and bounds".
4. **Interaction item 2 needed a second clause in the same R17 row.**
   The one clause the Ordering section names — "and every text column
   holds valid UTF-8" — landed after the control-character clause, with
   the amendment slug. The row also **enumerates the predicate family**
   the rule computes ("control-set membership, §4's grammar regexp,
   rune-count bounds"), and a row that names three predicates while the
   rule runs four is false about itself, so the enumeration gained UTF-8
   validity and the note that this one is judged over **bytes** while the
   other three stay rune-wise. That edit is part of this amendment's
   application, not a separate change (precedent: the sibling's own
   addendum item 1).
5. **§6.2's clause landed at the END of the `import` cell**, after the
   empty-corpus material, because the clause's own reasoning points at it
   ("for the same reason the empty-corpus refusal does") and a mid-cell
   insertion would have split that reference from its referent.
6. **§10's obligation landed as the closing sentences of the
   importer-obligations bullet**, with the proposal's framing — this is
   the amendment's own new rule, and the two existing clauses are named
   because they establish §10's disposition, not because they covered the
   case — landed as normative text rather than as a note.
7. **`docs/v0-entity-state-reference.md` rev 12 → 13.** Invariant 2's
   verbatim quote is refreshed to the landed possessive ("this gate's
   job"), the rider naming the second rule sits after the
   "grammar-preservation gate" sentence so that sentence's "So …" still
   follows the quote it draws on, and the heading is deliberately not
   rewritten. The item was re-wrapped to a uniform fill: the edits left
   ragged lines in a document that wraps evenly.
8. **`docs/v0-test-design.md` rev 25 → 26**, nine rows added
   (`TC-DISP-48`–`TC-DISP-52`, `TC-IMP-69`–`TC-IMP-71`, `TC-OBS-111`) and
   `TC-DISP-43` rewritten per the direction above; `TC-DISP-34`/`35`/`40`
   untouched; §13's counts recomputed by `scripts/check-test-design.py`.
9. **The `epic dissolve --why` row is `contract`, not `regression`.**
   §13 fixes the `regression` class to the audit tasks (#93–#98,
   #101–#123, plus #163), one row per task, and those ids drive
   `test/expected-fail.txt`'s inversion logic — a row for a defect fixed
   in the same landing must not enter it. The row cites #194 in its
   `cites` cell instead.
10. **The §8.1 paragraph says the refusal "names the field"**, which is
    true of mechanism 1; mechanism 2 names the **file**, and §6.2/§10
    state that half. The paragraph landed verbatim rather than
    generalized, the two rules having two homes.
11. **The residue "What this change does NOT do" records is CLOSED.**
    That section leaves the detection half open conditionally — "if that
    proposal does not land, this residue is open". The sibling landed
    (rev 3.81), and this application added its R17 clause in both the row
    and the code, so a tracker already seating an invalid byte now goes
    red on its next `verify` instead of staying green.

## Application addendum, code side (2026-08-13)

Each item is an implementation judgment the proposal did not pin.

1. **The predicate lives in `internal/textrules`**, beside the control-set
   one, as `InvalidUTF8` (bytes) and `InvalidUTF8String` — the pair mirrors
   the standard library's `utf8.Valid`/`ValidString` so the corpus's bytes
   need no copy into a string to be asked. Three layers call the one
   implementation: the write doors, the corpus file check and R17, which is
   the package's stated reason for existing.
2. **The four choices the proposal left open landed as proposed**: the
   `invalid-utf8` token at the verb doors, `format` at the corpus file, a
   byte offset in both messages, and the validity check ahead of the
   codepoint loop.
3. **Mechanism 2 landed in a `readCorpus` helper** holding `os.ReadFile`
   and the validity check, called from `runImport` immediately above
   `parseCorpus`. The normative placement is preserved exactly — above the
   reader selection, above the empty-corpus refusal — and the extraction
   was forced by the `cyclop` gate, which `runImport` sat one branch below.
4. **The corpus refusal echoes the operator-supplied path unbounded**,
   matching the `not-found` refusal at the same door two lines above it;
   §11.1's render bound governs stored values and argv tokens quoted back,
   not the file argument this door already echoes.
5. **R17 gained the validity clause in code, not only in the row.** It is
   checked FIRST per column, for `validateText`'s reason: the control-set
   loop reads an invalid byte as U+FFFD, a byte it was handed but cannot
   see. The finding quotes nothing and reports a byte offset. Its red
   fixture is one more row of the existing crafted-dump table.
6. **Two fuzz targets asserted closed refusal-code sets this rule
   widens**, and both were widened with the reason stated in place:
   `FuzzConfigSetIntegerDomain` gains `invalid-utf8` (the gate stands ahead
   of the domain validator), and `FuzzPathRootDoors` gains `invalid-utf8`
   at the two argv doors and `format` at `import`, whose corpus file is
   judged before a root reaches any gate. Both were re-run generatively
   after the edit.
7. **Three test-file verb-name constants and one rule-name constant** were
   added (`verbStory`, `verbCriteria`, `subDissolve` in the package's
   existing "spelled once" block; `ruleR17` in `internal/rules/r17.go`):
   `goconst` counts the third occurrence of a literal, and the new tests
   supplied it.
8. **No e2e txtar case was added.** Every obligation here is an assertion
   on the bytes of a value, a message or a tracked file, which the Go tests
   state directly.
9. **No schema, loader or §8.5 change**, as the proposal excludes: the
   changed files are the two write doors, the shared predicate, R17, their
   tests and the documents.
