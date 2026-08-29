# Change: the link door refuses the glyphs the projection escapes

Target: `docs/v0-spec.md` §4's identifier-bound paragraph — the sentence
beginning "**Every identifier is bounded.**" (`docs/v0-spec.md:1082-1085`) —
and, in the same landing, one cross-reference into §11.1's Markdown-escape
paragraph (`docs/v0-spec.md:2885-2899`) and one clause on §6.2's `link` row
(`docs/v0-spec.md:1812`). §4 today bounds an artifact `class`, `scope` and
relpath by **rune count only** and states no character constraint on any of
the three; this amendment adds one, and exactly one: the two glyphs §11.1
escapes — `<` and `&` — are refused at the artifact door. Revision bump:
**the next free number at application time** — 3.101 is current at drafting
(`docs/v0-spec.md:13`, "Status: **DRAFT, revision 3.101 — for owner
review.**") and the history's closing line reads "(rev 3.101) → this
revision." (`:815`), but a sibling amendment drafted in the same batch may
land first, so the applier assigns the number rather than trusting 3.102.

This is the **door half** of the pair whose **sink half** landed as
`the-projection-escapes-the-reference-it-prints` (task #201, applying commit
`eaa47ff`). That amendment's own "What this change does NOT do" states the
split verbatim
(`openspec/changes/the-projection-escapes-the-reference-it-prints/proposal.md:449-458`):

> **It does not shape-check anything at any write door.** `artifactRef`
> (`internal/verb/artifacts.go:119-131`) and `artifactBounds` (`:137-155`)
> are untouched: `link epic:x 'research:<b>evil.md' --role home` still
> succeeds.

Code and files at application time:

- `internal/verb/artifacts.go` — **one** site: a new helper
  `refuseArtifactGlyphs(r ref.Ref) error`, placed beside `artifactBounds`
  (`internal/verb/artifacts.go:137-153`) and called from `linkArtifact`
  immediately after `artifactRef` (`:160`). It walks the same three fields
  in the same order — `{class, scope, relpath}` — and refuses with the same
  `"usage"` code, the same `bounded()` echo and the same `%q` field naming
  as the sibling's out-of-bounds refusal (`:147-150`). **No new refusal
  token and no new door**: the refusal sits on the door that *creates* an
  artifact row. It is deliberately **not** in `artifactBounds`, which is
  reached from `artifactRef` (`:127`) and therefore from `unlinkArtifact`
  (`:460-471`) and `archiveArtifact` (`:511-538`) as well — a refusal there
  would run before those verbs resolve the row (`lookupArtifactID` at
  `:471` and `:538`) and would make a row that already carries a glyph
  permanently unremovable and unarchivable.
- `internal/verb/artifacts_test.go` — new site tests. The file asserts no
  `<`/`&` refusal today (`grep -c '<b>\|&amp' internal/verb/artifacts_test.go`
  → **0**).
- `internal/ref/` — **unchanged**. `ref.Parse` splits on `:` and `@` and
  imposes no character class; a grammar there would be new code in a package
  that has none, and it would also bind `paths`, which this amendment does
  not scope over (Fork 1).
- `internal/verb/pipeline.go` — **unchanged**. `validateText`
  (`internal/verb/pipeline.go:557`) is the UTF-8/control gate `artifactRef`
  runs first, over the **whole token**; a per-field refusal that names which
  field carries the glyph cannot live there.
- `internal/state/`, `internal/textrules/`, `internal/rules/` —
  **unchanged**. The sink is already correct.

Riders at application time: `docs/v0-test-design.md` (rev **46** at
drafting, `docs/v0-test-design.md:3`) — one new `TC-ART` row plus the
revision paragraph the document's own convention requires (rev 46's is at
`docs/v0-test-design.md:612`); §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.
`docs/v0-entity-state-reference.md` (rev **27** at drafting, `:3`) — one
clause on E-ART's "Attributes & constraints" item
(`docs/v0-entity-state-reference.md:2079-2083`), plus the "**Revision N**
applies …" paragraph its own convention requires (rev 27's is at `:437`).

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity, no `--json` document changes, **no new refusal token**, and
**no `verify` rule moves partition and no rule's predicate, message or
severity changes** — in particular R17 gains no `ident:` for
`events.entity`, which is a deliberate choice argued under "Choices this
ruling does not pin".

Status: **drafted, not ratified** · task **#208**, status OPEN at drafting,
title verbatim from `selftracked show '#208' --json`: "link accepts a
tag-shaped artifact relpath: no door refuses `<` or `&`, only the STATE.md
sink (#201) escapes them"; its note reads "Triaged on creation: owner
directed the research 2026-08-29 and asked for the backlog entry; route
decided by the research (option i)." — the owner directed the **research**,
not this amendment's content · review tier FULL (plan §5, D-EP7 — mandatory
for anything touching the spec) and the change adds a **refusal**, which is
irreversible for the user it refuses, so the owner ratifies before it lands
· **not yet applied**; the application addendum at the end is reserved and
is filled at landing.

Every line citation in this document is a **drafting-time** one, measured
2026-08-29 and re-derived at commit `03afd4e` after the tree moved mid-pass
(see the evidence anchor); the landing will move some of them, and the
landed locations belong in the application addendum.

## Why

### The two halves of one defect, and only one of them landed

§11.1 escapes `<` and `&` on their way into `STATE.md`
(`docs/v0-spec.md:2885-2894`, landed by #201). That is the **sink**. The
**door** that lets those glyphs into the column in the first place applies
rune bounds and nothing else. §4 states the asymmetry plainly
(`docs/v0-spec.md:1082-1085`, verbatim):

> **Every identifier is bounded.** An epic slug is 1–64 runes of the kebab
> grammar above; an artifact `class` is 1–64 runes and its `scope` 0–64 (the
> empty default scope included); an artifact relpath and a `path_dictionary`
> root are 1–512 runes.

The slug in the same sentence gets "1–64 runes **of the kebab grammar
above**". The three artifact identifiers get a number and no grammar. §6.2's
`link` row (`docs/v0-spec.md:1812`) states role vocabulary, file existence,
containment and the symlink asymmetry — and no character restriction on any
of the three fields either.

### Reproduced live, this session, on a throwaway tracker

A fresh tracker under `$TMPDIR` (initialised, epic created, files placed,
deleted afterwards — never this repository's tracker, never `sqlite3`):

    $ selftracked link epic:x 'research:<b>evil.md' --role home
    linked epic:x research:<b>evil.md (home)          # exit 0
    $ selftracked link archive 'research:<b>evil.md' --force
    archived research:<b>evil.md                       # exit 0

Both doors accept. All three fields are reachable, not just the relpath:

    $ selftracked paths set 'a&b' 'evil&dir'
    a&b -> evil&dir                                    # exit 0
    $ selftracked link epic:x 'a&b:f.md' --role home
    linked epic:x a&b:f.md (home)                      # exit 0
    $ selftracked paths set 'a&b@c&d' 'evil&dir/s'
    a&b@c&d -> evil&dir/s                              # exit 0
    $ selftracked link epic:x 'a&b@c&d:g.md' --role evidence
    linked epic:x a&b@c&d:g.md (evidence)              # exit 0

And `verify` is green throughout on that tracker: `verify full: 0
violation(s), 2 advisory` — the two advisories being R11's
hook-not-installed warnings in a scratch clone, unrelated to the glyphs.

So the defect is not theoretical and is not confined to one field. What
`selftracked state` then renders is the sink doing its job
(`grep -n 'evil' STATE.md` on that throwaway):

    - `2026-08-29T15:40:25Z` research:\<b>evil.md archive
    - `2026-08-29T15:40:25Z` epic:x link: home research:\<b>evil.md

The escape works. The **column still holds the raw glyph**, forever: the
`artifacts` table carries a no-delete trigger, no verb rewrites a relpath
(`internal/verb/artifacts.go:133-136`, the `artifactBounds` doc comment),
and `events` rows are append-only. Every future prose sink that is added
without remembering §11.1 reopens the same finding against the same stored
bytes.

### Why the sink alone is not the whole answer

#201's escape is correct and this amendment does not touch it. But an escape
is a property of **one file's rendering**, restated at every new sink; a
door refusal is a property of the **stored value**, stated once. The
repository has already made exactly this call once, on the neighbouring
column: `path-roots-refuse-backslash` refused a single character at every
door writing `path_dictionary.root` rather than documenting the platform
quirk, and its own reasoning was that "a documented quirk is not
enforceable"
(`openspec/changes/path-roots-refuse-backslash/proposal.md:31-34`). The same
argument applies here with the sink already built: a stored `<` is a hazard
the renderer must keep remembering, and the door is where it stops being
one.

### Nothing on this tracker is refused by the rule

Measured this session against the tracked dump, anchor
`git hash-object .selftracked/dump.sql` → **`0c820437`**:

| Measurement | Value |
|---|---|
| `INSERT INTO artifacts` rows | **4** |
| …of those carrying `<` or `&` | **0** |
| `INSERT INTO events` rows | **897** |
| distinct `events.entity` values (column-aware parse, not a blind grep) | **253** |
| …of those carrying `<` or `&` | **0** |
| …of those outside `[A-Za-z0-9._/#:@-]` | **0** |

A `<`/`&` refusal at the `link` door **would refuse nothing
on this tracker's own history.** That is a four-row artifact sample and it
does not generalise to an adopter — it says this project's conventions are
narrow, not that anyone else's are. The generalisation the sample *does*
support is narrower and sufficient: adding the rule breaks nothing here
today.

### The set is exactly two glyphs, and that is a deliberate ceiling

The research #208's note names recommended refusing **exactly** `<` and `&`
in class, scope and relpath, mirroring §11.1's escaped set exactly — and
rejected a full relpath grammar because a relpath is a filesystem path that
legitimately carries dots, spaces, parentheses and non-ASCII letters, so a
grammar tight enough to exclude markup would refuse filenames this
repository's own adopters may already have on disk. That reasoning is
carried forward here as scope, not merely quoted: see "What this change does
NOT do".

## What changes

### 1. §4 — the identifier-bound sentence gains a glyph refusal

The paragraph at `docs/v0-spec.md:1082-1085` keeps every bound it states.
One sentence is appended after "…are 1–512 runes.". Proposed text:

> An artifact `class`, `scope` or relpath containing `<` or `&` is
> **refused** at the door that creates an artifact row (`link`); the doors
> that remove or archive one keep resolving it — the two
> glyphs §11.1 escapes on their way into `STATE.md`, and no others: the
> three fields otherwise carry no grammar, because a relpath is a filesystem
> path and an allowed-character set tight enough to exclude markup would
> refuse lawful filenames.

The clause naming the reason is load-bearing. Without it a later reader sees
a forbidden pair with no principle and either widens it ad hoc or deletes it
as arbitrary; the principle is "this set is §11.1's set", and it is what
keeps the ceiling where it is.

### 2. §11.1 — one cross-reference, no change of contract

§11.1's escape paragraph (`docs/v0-spec.md:2885-2899`) is **not** rewritten
and its scope sentence — "Exactly those two glyphs and exactly those three
spans are in scope" (`:2893-2894`) — stands word for word. One sentence is
added at the end of the paragraph. Proposed text:

> The artifact door refuses what this sink escapes: §4 refuses `<` and `&`
> in an artifact `class`, `scope` and relpath, so a reference written after
> that rule landed carries neither glyph. The escape is not thereby
> redundant — `goal` and `events.detail` are prose with no such refusal, and
> a row stored before the rule keeps the glyph it was written with.

The second sentence is the one that must not be dropped. A reader who takes
the door as making the sink unnecessary would delete the escape and reopen
#201 against every legacy row and against both prose spans, which no door
refusal reaches.

### 3. §6.2's `link` row — one clause

The `link` row (`docs/v0-spec.md:1812`) enumerates the door's refusals.
One clause joins the enumeration, after the containment sentence: `link`
refuses a `class`, `scope` or relpath containing `<` or `&` (§4), with the
message naming which of the three carries it. §6.2 is a table of one-cell
rows and the clause is stated in the row's existing prose style, not as a
new row. The clause sits on `link` **alone**: `unlink` and `link
archive|unarchive` resolve a row that already exists, and are deliberately
left without the refusal so a row stored before the rule stays removable and
archivable by its own token.

### 4. The revision-history entry

`docs/v0-spec.md:815` currently ends the history with "(rev 3.101) → this
revision."; the new entry is inserted in that place and the closing line
moves to the next free number. Proposed shape, matching the entry above it
(`docs/v0-spec.md:808-815`):

> (rev 3.101) → the link door refuses the glyphs the projection escapes:
> rev 3.100 landed §11.1's escape over `events.entity` and stated in the
> same breath that no write door shape-checks the value, filing the door
> question as task #208. §4 bounded an artifact `class`, `scope` and relpath
> by rune count and gave them no grammar, so `link epic:x
> 'research:<b>evil.md' --role home` and `link archive … --force` both
> exited 0 and wrote a tag-shaped token into an append-only trail no verb
> can rewrite. §4 now refuses `<` and `&` in all three fields — §11.1's
> escaped set exactly, and deliberately no wider, a relpath being a
> filesystem path whose lawful characters a grammar cannot enumerate — and
> §6.2's `link` row carries the refusal with the other door conditions. The
> refusal lands on `link`'s own path under the **existing** `usage` code and
> deliberately not in the shared parse, so `unlink`, `link archive` and
> `link unarchive` still resolve a glyph-bearing row — which is how a legacy
> one is removed. **The escape is unchanged and stays
> necessary**: it covers the two prose spans the door does not reach and
> every row stored before this rule. R17 gains no `ident:` for
> `events.entity`, no rule moves partition, no schema change, no
> schema-version bump, no new verb, no new flag, no new refusal token, no
> `--json` document changes
> (`the-link-door-refuses-the-glyphs-the-projection-escapes`, §4, §6.2,
> §11.1; task **#208**, door half of
> `the-projection-escapes-the-reference-it-prints`)
> (rev 3.102) → this revision.

The applier substitutes the two revision numbers for the ones actually free
at landing.

### 5. `internal/verb/artifacts.go` — one site, on the creating door

`artifactBounds` (`internal/verb/artifacts.go:137-153`) walks a three-element
slice of `{what, value, max}` and refuses with, verbatim (`:147-150`):

    if !textrules.InBounds(f.value, f.max) {
        return refuse("usage", "the %s %q is %d runes; §4 bounds it to %d",
            f.what, bounded(f.value), textrules.RuneLen(f.value), f.max)
    }

The glyph refusal is a **new helper beside it** — `refuseArtifactGlyphs(r
ref.Ref) error` — walking the same three fields in the same order (class,
then scope, then relpath), with the same `"usage"` code and the same
`bounded()` echo. Proposed message shape (topic, not wording — §6.3 governs
the wording):

    return refuse("usage", "the %s %q contains %q; §4 refuses < and & in an artifact class, scope and relpath",
        f.what, bounded(f.value), string(g))

**Where it is called, and why not in `artifactBounds`.** `artifactBounds` is
reached only from `artifactRef` (`:127`), and `artifactRef` is called by
`linkArtifact` (`:160`), `unlinkArtifact` (`:465`) and `archiveArtifact`
(`:512`) — in each case **before** the row is looked up (`lookupArtifactID`
at `:471` and `:538`). A refusal in that shared parse would therefore refuse
the token that names an already-stored glyph-bearing row before the lookup
runs, and no numeric-id alternative exists for the artifact argument: the
row would be permanently unremovable and unarchivable. So the helper is
called from `linkArtifact` **alone**, immediately after `artifactRef`
(`:160`) and before its `Write` (`:173`) — the door that *creates* the row.
`unlink`, `link archive` and `link unarchive` keep parsing and resolving a
glyph-bearing token, and that is the repair path for a legacy row.

**Why `"usage"` and not a new token.** `artifacts.go` carries four refusal
codes (`grep -on 'refuse("[a-z-]*"' internal/verb/artifacts.go`): `usage`
(`:58`), `not-found` (`:337`), `containment` (`:378`), `live-home` (`:605`).
The new refusal's siblings in the *same function* are `usage`, and §6.1
states an exit-**code class** rule, not a closed vocabulary of JSON `code`
tokens — its sentence reads that a verb-body refusal exits 1 "whatever JSON
`code` token it carries". Reusing `usage` therefore needs no vocabulary
amendment, and inventing a token would need a justification the sources do
not supply. `containment` (`:378`) is the nearest sibling in *kind* — a
shape refusal on the same `ref.Ref` value — and it is a precedent for a
distinct token, which is why the choice is disclosed rather than assumed:
see "Choices this ruling does not pin".

**Which bound runs first.** The helper runs **after** `artifactRef` has
returned, hence after `InBounds`, so an over-long value still reports its
length rather than its first glyph — the existing message and its tests do
not move. Field order inside the helper mirrors the loop's: class, then
scope, then relpath.

**Where it does not go.** Not in `artifactBounds` (above); not in
`validateText` (`internal/verb/pipeline.go:557`), which sees the whole token
and could not name the field; not in `internal/ref/`, which has no grammar
at all and is shared with doors this amendment does not scope over.

### 6. `docs/v0-test-design.md` — one row added

The highest `TC-ART` id at drafting is **`TC-ART-48`**
(`docs/v0-test-design.md:1852`), and §13's `TC-ART` prefix row reads **48**
(`:3686`); the next free id is **`TC-ART-49`**, which the applier re-derives
at landing since a sibling amendment in the same batch may consume it.
The new row is **its own row**, not a fold into `TC-ART-33`'s containment
fuzz seed family: `<` and `&` are not containment-relevant, and widening
that row's stated domain would make a path-shape row assert a charset
contract. Proposed assertion, `contract`/`cli`, six cells in the family's
existing style (`docs/v0-test-design.md:1832-1838`):

- `TC-ART-49` — E-ART / Creation — `link` against a registered class with
  the file present, the full **2 × 3 matrix** in one row — `<` and `&` in a
  relpath, in a `class` and in a `scope`, six refusing cases — plus a plain
  dotted relpath as the regression control → the six exit 1 with a refusal
  naming **which field** carries the glyph, the control still exits 0 and
  inserts its row. The refusal is the **door's**: assert no `artifacts` row
  and **no `events` row** is written for the six refused cases. A final leg
  in the same cell asserts the refusal is not at the parser: a glyph-bearing
  `artifacts` row planted through a crafted-dump `load` is still
  `unlink`-able at exit 0.

The "no `events` row" half is the load-bearing one. The helper runs before
the write transaction (`internal/verb/artifacts.go:160` precedes `Write` at
`:173`), so a refusal that nonetheless left an events row would mean the
check landed below the door — which is the one implementation mistake this
row exists to catch.

**The revision paragraph is required.** Every landing records one; rev 46's
is at `docs/v0-test-design.md:612` ("Revision 46 records the fix for task
**#197**"). The new one names this
amendment, the spec revision it applies, and the one-row-added shape,
closing with the document's standing sentence that §13's counts are
recomputed by the script.

§13's counts are recomputed by `scripts/check-test-design.py`. At drafting
§13 reads "As of revision 46: **1721 cases** across 28 section prefixes —
`contract` 1507, `char` 178, `regression` 36, and no `pending` row left"
(`docs/v0-test-design.md:3675-3676`), with `TC-ART` at 48 (`:3686`). One
added row moves both. **The applier quotes the script's recomputed output,
never these numbers.**

### 7. `docs/v0-entity-state-reference.md` — one clause

E-ART's "Attributes & constraints" item
(`docs/v0-entity-state-reference.md:2079-2083`) lists the fields and the
composite FK and states no charset constraint. One clause joins it: `class`,
`scope` and `relpath` refuse `<` and `&` at every artifact door, citing
`spec:§4` and this amendment, in the same citation style the neighbouring
invariant uses for `path-roots-are-bounded-to-the-repository` (`:2092`).

The clause goes on **Attributes & constraints**, not on **Invariants**
(`:2084-2092`), deliberately: an invariant in this document is a property
`verify` can re-check on stored rows, and this amendment adds **no detection
rule**, so stating it as an invariant would promise a check that does not
exist. The reasoning is argued under "Choices this ruling does not pin".

The "**Revision N** applies …" paragraph the document's convention requires
is added; rev 27's is at `docs/v0-entity-state-reference.md:437`.

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.

1. **The refusal is asserted per field, not per token.** Six separate cases
   — each of `<` and `&` in each of relpath, class and scope — each
   asserting the message names *that* field. A single test on a token
   carrying the glyph everywhere passes against an implementation that
   checks only one field, and a half matrix passes against one that checks
   only one glyph per field.
2. **The regression control is in the same test.** A plain relpath
   (`research:notes.md` shape, dotted, no glyph) still links at exit 0. This
   is the assertion that the refusal did not become a grammar; without it a
   predicate that refuses everything passes obligations 1 and 3.
3. **No row and no event on refusal.** For each refused case assert the
   `artifacts` table is unchanged **and** that no `events` row was written.
   The door runs before the write transaction and the test pins that.
4. **The existing bound tests stay green and are not rewritten.**
   `internal/verb/artifacts_test.go`'s bounded-echo oracle
   (`assertBoundedEcho`, `internal/verb/artifacts_test.go:127-131`) asserts
   the *rune-bound* refusal's shape. Its seeds are filler runs, which carry
   no `<` or `&`, so it must pass untouched. If the applier finds themselves
   editing it, the glyph check has been placed inside `artifactBounds` or
   ahead of `artifactRef`, and the placement ruling in "What changes" §5 was
   not followed.
5. **`link` refuses; the other three artifact verbs still parse and
   resolve.** A table test over `unlink`, `link archive` and `link
   unarchive` with a `<`-carrying token asserts each of them gets **past**
   the parse — the refusal it meets, if any, is the row-resolution one
   (`not-found`), never the glyph refusal, and never a `usage` code. This is
   the test that pins the single call site: an implementation that put the
   check back into `artifactBounds` fails it.
6. **The sink's tests are untouched and must stay green.**
   `internal/state/` and `internal/textrules/` are not modified by this
   amendment; `go test ./internal/state/ ./internal/textrules/` passing
   unchanged is the assertion that the door change did not reach the
   renderer.
7. **No `TC-REG` row is added.** The new `TC-ART` row asserts the contract
   directly at the door and the trace runs through its `cites` cell, which
   is how the sibling amendment handled the identical question. If the
   applier reads §10 as demanding a `TC-REG` row for #208, that is unpinned
   choice 4.
8. **A legacy glyph-bearing row is still removable.** The fixture plants an
   `artifacts` row whose relpath carries `<` by **crafting the dump text and
   loading it through §8.5's own door** — the precedent is R17's, which
   builds every fixture that way because raw SQL would test a state the rule
   says arrives otherwise: `craft` and `loadCrafted`
   (`internal/verify/r17_test.go:39-87`, whose seed already inserts an
   `artifacts` row at `:36`), the convention the #203 rows `TC-OBS-129` and
   `TC-OBS-130` (`docs/v0-test-design.md:3223-3224`) state as a contract.
   The assertion: `unlink` of that row exits **0** and deletes the link.
   Without this case the design ruling in "What changes" §5 is unpinned —
   an implementation that refuses at `artifactRef` passes every other
   obligation here and silently locks the row in place.

## What this change does NOT do

- **It does not state a grammar for a relpath.** The refusal is a forbidden
  **pair**, not an allowed set. A relpath is a filesystem path: it lawfully
  carries dots, hyphens, underscores, slashes, spaces, parentheses and
  non-ASCII letters, and this repository's own four artifact relpaths are
  long dotted filenames
  (`0001-hostile-clone-filesystem-containment-is-out-of-scope.md` and three
  `2026-07-26-*.md` research files, `grep '^INSERT INTO artifacts'
  .selftracked/dump.sql`). A `RelpathShape` in the mould of `SlugShape`
  would refuse a spaced or Unicode filename an adopter already has on disk,
  and a refusal is irreversible for the user it refuses. Deliberately out of
  scope; unpinned choice 1.
- **It does not touch `internal/verb/dict.go`'s `classScope`, and it does
  not close task #36.** #36 ("Path dictionary: a mistyped class is permanent
  and unvalidated", OPEN at drafting) targets the **`paths set` / `paths
  move`** door and a different defect class — classes that are structurally
  unaddressable (`epic`, `#`-prefixed) — and is being drafted separately in
  the same batch, as
  `openspec/changes/the-dictionary-refuses-a-class-no-reference-can-address/`
  (present as an untracked directory at `03afd4e`; its content was not read
  by this pass and nothing here depends on it). The two overlap on the
  class/scope columns and on nothing
  else; neither is a subset of the other. **Measured consequence, stated
  plainly: after this amendment a `&`-bearing class still enters the tracker
  through `paths set`** — the live repro above registered `a&b` at exit 0
  and its `events.entity` row reads ``a\&b paths: set a\&b -> evil\&dir`` in
  the rendered `STATE.md`. This amendment refuses that class at the
  *artifact* door only. Fork 1.
- **It does not escape or refuse `>`.** §11.1's escaped set is exactly `<`
  and `&` (`docs/v0-spec.md:2888`, `:2893`), and this amendment's set is
  defined as being that set. A `>` in a relpath stays lawful.
- **It does not add a detection rule.** `internal/rules/r17.go:133-135`
  keeps `entity` with no `ident:` — verbatim:

      {table: "events", keys: []string{colSeq}, label: "events seq %s", cols: []textCol{
          {name: "at"}, {name: "entity"}, {name: "event"}, {name: "detail"},
      }},

  so a legacy row carrying `<` or `&` leaves `verify` green. Argued under
  "Choices this ruling does not pin", not left implicit.
- **It does not change the sink.** `internal/state/state.go`,
  `internal/textrules/textrules.go` and the escape's tests are untouched.
  §11.1's scope sentence is not reopened.
- **It does not repair a stored row.** The `artifacts` table has a no-delete
  trigger, no verb rewrites a relpath, and `events` is append-only. A
  tracker that already holds a tag-shaped token keeps it, and keeps
  rendering it escaped.
- **It does not touch `import`, and does not need to.** Measured, not
  assumed: `grep -rn "INSERT INTO artifacts" internal/` has exactly one
  production site, `internal/verb/artifacts.go:358` in `ensureArtifact`,
  reached only through `insertLink` (`:202`) and so only from
  `linkArtifact` (`:174`); every other hit is a test. `import` writes **no
  artifact rows** — `internal/verb/import_insert.go` inserts into
  `path_dictionary`, `epics`, `epic_criteria`, `stories`, `tasks`,
  `task_links` and `worklog` and into no other table. So `import` is not a
  second route into the columns this amendment refuses glyphs in. The
  evidence is quoted under "Evidence anchor".
- **It does not change any bound.** `ClassMax`, `ScopeMax` and `RelpathMax`
  stay 64/64/512.
- **No schema change, no schema-version bump, no dump migrates, no new verb,
  no new flag, no new refusal token, no `--json` document changes, no
  `verify` rule change.**

## Consequences accepted

- **A refusal is irreversible for the user it refuses.** This is the real
  cost, and it is why the set is two glyphs rather than a grammar. An
  adopter with a file literally named `a&b.md` under a registered class can
  no longer link it, and the workaround is to rename the file. Measured
  mitigation: on this repository's tracker the rule refuses **0** of **4**
  artifact rows and **0** of **253** distinct `events.entity` values.
  Unmeasured residue: that is one project's conventions, not a survey.
- **A legacy glyph-bearing row stays addressable — that is why the check is
  not at the parser.** `artifactRef` is the shared parse of `link`,
  `unlink`, `link archive` and `link unarchive`, and in the latter three it
  runs *before* the row is resolved (`internal/verb/artifacts.go:465` and
  `:512`, ahead of `lookupArtifactID` at `:471` and `:538`), with no
  numeric-id alternative for the artifact argument. A refusal there would
  have made every row that already carries a glyph — written before the
  rule, arriving through a loaded dump, or created by the `paths`-door route
  Fork 1 names — permanently unremovable and unarchivable. The refusal is
  therefore on `link` alone. The accepted cost is the asymmetry itself: the
  three resolving verbs will parse a token §4 calls refused, and their
  messages say nothing about the glyph.
- **The rule is asymmetric across doors until #36 lands.** `paths set`
  accepts a `&` class today (measured above), so the class glyph enters
  `events.entity` through a door this amendment does not touch. Anyone
  reading §4's new sentence as "no stored class can carry `&`" is reading it
  too strongly; §4 states the refusal at the artifact door and §6.2 states
  it on `link`. Fork 1 is where the asymmetry closes.
- **The escape stays, and now looks redundant on new rows.** For every
  artifact reference written after this lands, `EscapeMarkdown` over
  `events.entity` is a no-op. It must not be deleted on that basis: it
  covers `goal` and `events.detail`, which have no door refusal at all, and
  every row written before the rule. "What changes" §2 puts that sentence in
  the spec so the argument survives the next reader.
- **Two error paths now exist for one bad token.** An over-long value with a
  `<` in it reports its length, not its glyph. That is the deliberate order
  ("What changes" §5) and it keeps the existing bound tests green; it also
  means a user fixing a length error may then meet a glyph error. Two
  refusals in sequence is worse UX than one composite message, and it is
  accepted in exchange for not moving a landed message.
- **`verify` stays green on a tracker that already holds the glyph.** This
  amendment closes the **route**, not the **history**. A tracker
  accumulated before the rule reports nothing, and the only reason that is
  tolerable is that the sink renders it safely — which is precisely why
  neither half of this pair is sufficient alone.
- **Nothing in the tracked `STATE.md` moves.** The rule refuses nothing on
  this repository's data, so the applying commit shows no diff there. That
  is not evidence the change does nothing — the site tests are.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ratified one.
Each carries this proposal's recommendation.

1. **Whether §4 eventually states a full relpath grammar.** Recommended:
   **not now**, and not as part of this change. The two-glyph refusal does
   not foreclose it — a later grammar is a widening of the same clause in
   the same place. Taking it now would mean enumerating the lawful
   characters of a filesystem path, which the research explicitly declined,
   and would put an irreversible refusal in front of filenames nobody has
   surveyed.
2. **Whether R17 gains a detection half for legacy rows.** Recommended:
   **no.** The precedent that *did* add one —
   `path-roots-are-bounded-to-the-repository`, whose landing added both the
   root bound and R2's re-check
   (`docs/v0-entity-state-reference.md:2092-2098`) — is the honest
   alternative, and it is declined here for a measured reason: the sink is
   already correct as of #201, so a legacy row is **rendered safely** rather
   than silently mis-rendered, and on this tracker there are **0** such rows
   out of **253** distinct entities and **0** out of **4** artifact rows
   (dump anchor `0c820437`). Against that, R17's own repair convention
   is "re-write the value through its owning verb", and **no verb rewrites a
   relpath** — so a detection rule on a tracker that holds one legacy row
   makes `verify` permanently red with no repair path, which is strictly
   worse than the safe render it would be reporting. If the owner takes it
   anyway, the natural shape is an `ident:` on `events.entity` plus a stated
   repair path, and it is a separate amendment touching §7.
3. **The refusal's code token.** Recommended: **`usage`**, reusing
   `artifactBounds`'s own siblings (`internal/verb/artifacts.go:147`). The
   alternative is a distinct token in the manner of `containment` (`:378`),
   which would let a caller distinguish a shape refusal from an arity one.
   Declined because §6.1 pins the exit-code class and not the token
   vocabulary, so a new token buys a distinction nothing in the spec
   promises, at the cost of a vocabulary the spec does not enumerate.
4. **Whether a `TC-REG` row is added for #208.** Recommended: **no**, per
   test obligation 7.
5. **Whether the six matrix cases, the control and the legacy-row leg share
   one `TC-ART` row or become several.** Recommended: **one row**, all eight
   legs in its assertion cell — the family's existing rows state multi-case
   assertions in one cell (`docs/v0-test-design.md:1826-1832`), and eight
   ids for one predicate at one site inflates §13's counts without adding a
   contract.

## Forks for the owner

These are outside this amendment's scope and are not drafted. Each carries a
measurement; the first is filed as a task rather than left as a question.

### Fork 1 — the `paths` doors accept the same two glyphs (filed as #212)

**The gap.** `paths set` and `paths move` write `path_dictionary.class`
and `.scope`, the same two columns this amendment refuses glyphs in at the
artifact door, and they refuse neither glyph.

**Why it arose.** Measured live this session: `selftracked paths set 'a&b'
'evil&dir'` exits 0, and its own `events.entity` row renders as ``a\&b
paths: set a\&b -> evil\&dir``. So after this amendment lands, a `&` class
still enters the tracker — just not through `link`. The two doors disagree
about the same column, which is the shape §4 is supposed to prevent.

**What is at stake.** Consistency of one §4 sentence across the doors that
write the columns it bounds; against that, a second irreversible refusal on
a door with its own adopter data, and an overlap with task **#36**, which
already targets `classScope` in `internal/verb/dict.go` for a *different*
defect class (structurally unaddressable classes) and carries its own
re-scoping history.

**Not a question for the owner here: it is filed.** The gap is task
**#212**, OPEN, title verbatim from `selftracked show '#212'`: "paths set
and paths move accept `<` and `&` in a class or scope token, so the glyphs
the projection escapes still enter events.entity through the dictionary
door"; its note reads "Triaged on creation: sibling of #208 on the
dictionary door; lands after #36." So the asymmetry is recorded work, not an
undecided branch, and it lands as its own amendment on the `paths` doors
after #36 — deliberately **not** folded into #36's own draft
(`openspec/changes/the-dictionary-refuses-a-class-no-reference-can-address/`,
present at `03afd4e`), which was written without this glyph in scope and
whose research never weighed the refusal. What remains genuinely the
owner's is only the sequencing: folding the two refusals into one landing is
cheaper if #36's draft is not yet ratified, since both land in the same
function and one landing is one review. Leaving the asymmetry undocumented
and unfiled was never an option — an asymmetry the spec cannot explain is
the defect this pair exists to close.

### Fork 3 — is the door/sink split the general answer for free-text columns?

**The question.** Two OPEN tasks name the same pattern on other columns:
**#183** (a bidi-override in a task `title` renders raw while messages escape
it) and **#198** (`show`'s text mode leaks raw control bytes). Should each be
solved the way this pair was — escape at the sink, refuse at the door — or
does prose deserve a different rule from identifiers?

**Why it arose.** This amendment's own argument distinguishes identifiers
(refusable, because their lawful shape is narrow) from prose (`goal`,
`events.detail` — not refusable, because a `<` in a note is legitimate
text). That distinction is stated here for the first time and it decides
both open tasks, but it has not been ratified as a policy.

**What is at stake.** Whether the next reviewer re-argues the same
identifier-versus-prose question from scratch on every column, and whether a
future amendment refuses a glyph in a **prose** column, which would be a
real regression for a user writing an ordinary note.

**Options.** (i) Record the distinction as a one-paragraph policy in §11.1
or §4 — identifiers may be refused, prose is escaped and never refused.
(ii) Decide each column on its own evidence as it comes up.

**Recommendation.** **(ii) for now, (i) once a third case lands.** Two
columns is not yet a pattern worth freezing into the spec, and a policy
paragraph written from two examples tends to over-reach. But the argument
should be **cited** from #183's and #198's eventual proposals rather than
re-derived, and this proposal's "Consequences accepted" is where it is
stated.

## Evidence anchor

Measured 2026-08-29 at commit **`03afd4e`**, with `git status --porcelain`
reporting only two untracked `openspec/changes/` directories (this
proposal's and the #36 sibling's). **The repository moved under this
drafting pass and every affected citation was re-derived, not carried
forward.** Measurement began at commit `8036a1d`
(`date` → `Sat Aug 29 15:39:22 UTC 2026`); a concurrent landing then took
HEAD to `03afd4e`, bumping `docs/v0-test-design.md` from revision 45 to
**46** and shifting its line numbers by six, and adding one `events` row to
the tracked dump (896 → **897**, anchor `58e1554` → **`0c820437`**). Every
`docs/v0-test-design.md` citation and every tracker number in this document
is the **post-move** one, re-run at `03afd4e` (`date` →
`2026-08-29T15:46:13Z`); `docs/v0-spec.md` and
`docs/v0-entity-state-reference.md` were re-read at `03afd4e` and their
revisions and line numbers are unchanged. Every command below is read-only
against this repository. **No `selftracked`
write verb was run against this repository's tracker; no `sqlite3` was run
against its database; nothing outside this proposal's own directory was
created or edited.** The live reproduction ran on a throwaway tracker
created under a non-empty `$TMPDIR` (asserted before any write) and deleted
afterwards.

Revisions at drafting: `docs/v0-spec.md:13` "Status: **DRAFT, revision
3.101 — for owner review.**"; `docs/v0-test-design.md:3` "Revision 46,
2026-08-29."; `docs/v0-entity-state-reference.md:3` "Revision 27,
2026-08-29.". The spec history's closing line is `docs/v0-spec.md:815`
("(rev 3.101) → this revision."), the entry above it at `:808-815`.

§4's identifier-bound paragraph is `docs/v0-spec.md:1082-1085`; §6.2's
`link` row is `:1812`; §11.1's escape paragraph is `:2885-2899`, its scope
sentence at `:2893-2894`.

The door, verbatim (`internal/verb/artifacts.go:137-153`):

    func artifactBounds(r ref.Ref) error {
        for _, f := range []struct {
            what  string
            value string
            max   int
        }{
            {"class", r.Class, textrules.ClassMax},
            {"scope", r.Scope, textrules.ScopeMax},
            {"relpath", r.Rel, textrules.RelpathMax},
        } {
            if !textrules.InBounds(f.value, f.max) {
                return refuse("usage", "the %s %q is %d runes; §4 bounds it to %d",
                    f.what, bounded(f.value), textrules.RuneLen(f.value), f.max)
            }
        }
        return nil
    }

reached only from `artifactRef` (`:119-131`, the call at `:127`), which
itself runs `validateText` first (`:120`) and `ref.Parse` second (`:123`).
`linkArtifact` calls `artifactRef` at `:160`, before its `Write` at `:173`.

The refusal codes already in the file
(`grep -on 'refuse("[a-z-]*"' internal/verb/artifacts.go`): `usage` at
`:58`, `not-found` at `:337`, `containment` at `:378`, `live-home` at
`:605`.

The gate `validateText` lives at `internal/verb/pipeline.go:557`.

`link` is the only production writer of an `artifacts` row, measured:

    $ grep -rn "INSERT INTO artifacts" internal/
    …
    internal/verb/artifacts.go:358: `INSERT INTO artifacts (class, scope, relpath) VALUES (?, ?, ?) RETURNING id`,

is the single non-test hit; the other eighteen are all in `_test.go` files
(`internal/dump/serialize_test.go`, `internal/verify/verify_test.go`,
`internal/verify/r17_test.go`, `internal/schema/gates_test.go`,
`internal/verb/prime_test.go`). `:358` is inside `ensureArtifact` (`:327`),
called only from `insertLink` (`:202`), called only from `linkArtifact`
(`:174`) — `grep -rn "ensureArtifact" internal/` and `grep -rn "insertLink("
internal/` each show one production call site. And `import` writes no
artifact rows at all:

    $ grep -n "INSERT INTO" internal/verb/import_insert.go
    412: `INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES (?, ?, ?, ?, ?)`,
    455: `INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
    562: `INSERT INTO epic_criteria (epic, seq, criterion, met, evidence) VALUES (?, ?, ?, ?, ?)`,
    640: `INSERT INTO stories (epic, id, title, status, dod, consumes, produces) VALUES (?, ?, ?, ?, ?, ?, ?)`,
    687: `INSERT INTO stories (epic, id, title, status) VALUES (?, ?, ?, ?)`,
    813: `INSERT INTO tasks (title, status, status_note, epic, dup_of, created_at, updated_at)
    820: `INSERT INTO task_links (from_task, to_task, type) VALUES (?, ?, 'duplicates')`,
    902: INSERT INTO worklog (epic, seq, story, date, state, commits, gate, review, note)

— seven tables, none of them `artifacts`. So there is no import route into
the three columns this amendment refuses glyphs in.

R17's `events` scan, verbatim (`internal/rules/r17.go:133-135`):

    {table: "events", keys: []string{colSeq}, label: "events seq %s", cols: []textCol{
        {name: "at"}, {name: "entity"}, {name: "event"}, {name: "detail"},
    }},

No existing test asserts this refusal:
`grep -c '<b>\|&amp' internal/verb/artifacts_test.go` → **0**.

Test-design anchors: highest `TC-ART` row is `TC-ART-48`
(`docs/v0-test-design.md:1852`); the family's assertion style at
`:1832-1838`; §13's totals at `:3675-3676` ("**1721 cases** across 28
section prefixes — `contract` 1507, `char` 178, `regression` 36"); the
`TC-ART` prefix row reads 48 at `:3686`; rev 46's revision paragraph at
`:612`. Entity-ref anchors: E-ART at `docs/v0-entity-state-reference.md:2070`,
its Attributes item at `:2079-2083`, its Invariants item at `:2084-2092`
(the `path-roots-are-bounded-to-the-repository` citation at `:2092`), rev
27's revision paragraph at `:437`.

Tracker measurements, anchor `git hash-object .selftracked/dump.sql` →
`0c820437`:

    $ grep -c '^INSERT INTO artifacts' .selftracked/dump.sql
    4
    $ grep '^INSERT INTO artifacts' .selftracked/dump.sql | grep -c '[<&]'
    0
    $ grep -c '^INSERT INTO events' .selftracked/dump.sql
    897

and a column-aware parse of the `events` rows (the named-column
`INSERT INTO events (seq, at, entity, event, detail) VALUES (…)` form, every
one of the 897 rows parsed, none unparsed) yields **253** distinct `entity`
values, **0** containing `<` or `&`, and **0** containing a character
outside `[A-Za-z0-9._/#:@-]`. A blind grep over whole INSERT lines is not
used and would over-count: its hits land in the free-text `detail` column,
not in `entity`.

The four artifact relpaths on this tracker are
`0001-hostile-clone-filesystem-containment-is-out-of-scope.md` under class
`adr` and three `2026-07-26-*.md` files under class `research`, all default
scope.

The live reproduction, on the throwaway tracker only, exit codes as shown in
"Why": `link epic:x 'research:<b>evil.md' --role home` → 0; `link archive
… --force` → 0; `paths set 'a&b' 'evil&dir'` → 0; `link epic:x 'a&b:f.md'
--role home` → 0; `paths set 'a&b@c&d' 'evil&dir/s'` → 0 (with an ownership
overlap warning); `link epic:x 'a&b@c&d:g.md' --role evidence` → 0;
`selftracked verify` → `verify full: 0 violation(s), 2 advisory`. After
`selftracked state`, `grep -n 'evil' STATE.md` on that throwaway returned
the two escaped lines quoted in "Why". The directory was removed with `rm
-rf` of the `mktemp -d` path this session created, and of nothing else.

`make gates` is `build vet test lint fix-check vuln check-pins check-copies
check-doc-links check-test-design test-e2e binaries` (`Makefile:160`) — it
does **not** run `selftracked verify`, which is why the verification list
below names that command separately. `scripts/check-test-design.py` exists
(`ls scripts/check-test-design.py`).

No amendment for this exists yet: `ls openspec/changes | wc -l` reported
**110** directories before this drafting pass wrote anything, and **113**
at the end of it — the count is rising under a live batch, this proposal's
own directory and two concurrent siblings
(`the-dictionary-refuses-a-class-no-reference-can-address`, task #36, and
`a-parked-filter-names-only-the-statuses-that-can-be-parked`) accounting
for the three. No name matches this one. The names
matching `door|glyph|refus|relpath|link` are
`a-closed-vocabulary-value-is-a-verb-refusal`,
`an-import-that-inserted-nothing-refuses`,
`constraint-refusals-compose-their-messages`,
`divergence-refusals-state-both-directions`,
`every-door-takes-the-form-the-tool-prints`,
`import-prose-matches-the-landed-door`,
`invalid-utf8-is-refused-at-every-text-door`,
`link-tables-are-relations-not-history`, `path-roots-refuse-backslash`,
`reimport-into-a-carrying-epic-refuses`, `show-verbs-print-linked-artifacts`,
`terminal-epics-refuse-reopening-writes`,
`unknown-section-refusals-name-the-vocabulary` and
`worklog-refusals-name-the-routes` — none of them this one; the sink half is
`the-projection-escapes-the-reference-it-prints`.

Files read in full or in part at drafting:
`openspec/changes/the-projection-escapes-the-reference-it-prints/proposal.md`
(whole file, as the format template and the residue's source);
`openspec/changes/path-roots-refuse-backslash/proposal.md` (`:1-40`);
`internal/verb/artifacts.go` (`:100-180`); `internal/verb/pipeline.go`
(`:557-561`); `internal/rules/r17.go` (`:133-136`);
`internal/verb/artifacts_test.go` (`:125-131`, grep sweeps);
`internal/verb/tasks.go` (`:1269-1273`, the `bounded` echo helper);
`docs/v0-spec.md` (`:13`, `:808-816`, `:1078-1090`, `:1812`, `:2885-2900`);
`docs/v0-test-design.md` (`:3`, `:591`, `:612`, `:1801-1806`, `:1832-1852`,
`:3671-3696`); `docs/v0-entity-state-reference.md` (`:3`, `:437`,
`:2068-2100`); `Makefile` (`:160`). Read at the critic round's adjudication:
`internal/verb/artifacts.go` (`:455-545`, the `unlink`/`archive` call sites);
`internal/verb/import_insert.go` (grep sweeps for `INSERT INTO` and
`artifact`); `internal/verify/r17_test.go` (`:14-113`, the crafted-dump
fixture convention).

## Verification

The commands whose exit 0 closes the story, in order:

1. `go test ./internal/verb/` — exit 0. The six per-field refusal cases, the
   test that `unlink`, `link archive` and `link unarchive` still parse and
   resolve a glyph-bearing token, the crafted-dump legacy-row `unlink` case,
   the regression control, and the existing bounded-echo tests
   **unchanged** all included.
2. `go test ./internal/state/ ./internal/textrules/` — exit 0. Nothing in
   either package changed; this is the assertion that nothing did.
3. `go test ./internal/ref/` — exit 0, unchanged, for the same reason.
4. The live repro from "Why", re-run on a **throwaway** tracker under a
   non-empty `$TMPDIR` and never on this repository's:
   `link epic:x 'research:<b>evil.md' --role home` now **refuses**, exit 1,
   with a message naming `relpath`; `paths set 'a&b' …` then
   `link epic:x 'a&b:f.md' --role home` refuses naming `class`; the
   `@c&d` scope case refuses naming `scope`; and a plain
   `research:notes.md` link still exits 0. The applier records the four
   messages verbatim in the addendum and deletes the throwaway tracker.
5. `selftracked verify` — exit 0 on this repository's tracker, unchanged
   (the rule refuses none of its rows); `make gates` does not run it
   (`Makefile:160`).
6. `make gates` — exit 0.
7. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed §13 counts quoted (run by `make gates` too;
   named separately because §13's counts are the rider's evidence).
8. `git diff --check` — exit 0 for whitespace.

Tracker evidence a fresh-context reviewer will look for: task **#208** moved
to its terminal status with a `status_note` naming this amendment and the
applying commit; a worklog row whose `gate` field carries the exit-0 results
of 1, 2, 3, 5, 6 and 7 above and whose `review` field records the
fresh-context re-run; the spec's revision line (`docs/v0-spec.md:13`) one
revision higher with the matching history entry; `docs/v0-test-design.md`
and `docs/v0-entity-state-reference.md` each one revision higher with their
revision paragraphs present.

## Application addendum (2026-08-29)

Recorded at application time, when the proposal's wording met the live
documents. Proposal commit `7e4f818`; applying commit `6905f75`, whose file
list is `docs/v0-entity-state-reference.md`, `docs/v0-spec.md`,
`docs/v0-test-design.md`, `internal/verb/artifacts.go`,
`internal/verb/artifacts_glyph_test.go`,
`internal/verb/artifacts_legacy_glyph_test.go` and
`internal/verb/import_insert.go` — seven files, 493 insertions, 15
deletions (`git show --stat 6905f75`). The line citations below are the
**landed** ones, re-derived from the committed files rather than trusted
from drafting.

1. **§4's identifier-bound sentence landed as drafted**, appended after
   "…are 1–512 runes." (`docs/v0-spec.md:1153`): "…is **refused** at the
   door that creates an artifact row" — the two glyphs and the rune-vs-
   grammar reasoning verbatim to the draft.
2. **§6.2's `link` row gained the clause in-line**, not as a new row
   (`docs/v0-spec.md:1885`): "`link` also refuses a `class`, `scope` or
   relpath containing `<` or `&` (§4), the message naming which of the
   three carries the glyph. That clause sits on `link` alone: `unlink` and
   `link archive`/`unarchive` resolve a row that already exists, and are
   deliberately left without the refusal so a row stored before the rule
   stays removable and archivable by its own token (amendment
   `the-link-door-refuses-the-glyphs-the-projection-escapes`)."
3. **§11.1's cross-reference landed as its own two sentences** at the end
   of the escape paragraph (`docs/v0-spec.md:2972-2977`): "The artifact
   door refuses what this sink escapes: §4 refuses `<` and `&` in an
   artifact `class`, `scope` and relpath, so a reference written after
   that rule landed carries neither glyph. The escape is not thereby
   redundant — `goal` and `events.detail` are prose with no such refusal,
   and a row stored before the rule keeps the glyph it was written with."
   §11.1's own scope sentence is untouched, as scoped.
4. **The revision-history entry landed at `docs/v0-spec.md:860-880`**,
   closing "(rev 3.104) → this revision." (`:13` status line reads
   "revision 3.104"); the numbers the applier assigned were **3.103 →
   3.104** — the sibling amendment `a-parked-filter-names-only-the-
   statuses-that-can-be-parked` landed first in the same batch and took
   3.103, confirming the draft's own warning that 3.102 could not be
   trusted.
5. **`internal/verb/artifacts.go` gained the helper beside `artifactBounds`,
   called once from `linkArtifact`, as drafted.** `refuseArtifactGlyphs(r
   ref.Ref) error` (`internal/verb/artifacts.go:180-196`) walks
   `{fieldClass, fieldScope, "relpath"}` in that order against the package
   constant `artifactRefusedGlyphs = "<&"` (`:165`), refusing with the same
   `"usage"` code, the same `bounded()` echo and a field-naming message
   (`:190-191`): `"the %s %q contains %q; §4 refuses < and & in an artifact
   class, scope and relpath"`. It is called from `linkArtifact`
   (`:206-208`), immediately after `artifactRef` and before the role check
   and `Write` — the single call site the proposal pinned. `artifactBounds`
   (`:143-159`) is untouched in shape and still reached from `unlinkArtifact`
   and `archiveArtifact` through `artifactRef` alone.
6. **One deviation from the draft's own field-naming text: `fieldClass` and
   `fieldScope` are package constants, not inline string literals**, and
   they are reused in `internal/verb/import_insert.go:223-224`, verbatim
   `{fieldClass, p.Class, textrules.ClassMax}` and `{fieldScope, p.Scope,
   textrules.ScopeMax}`, replacing that file's own `"class"`/`"scope"`
   literals. The `golangci-lint` `goconst` linter (this repo runs
   `default: all`) forced the extraction once a third and fourth literal
   occurrence of `"class"`/`"scope"` existed across the package;
   `artifactBounds`'s own two literals were renamed to the same constants
   in the same pass (`internal/verb/artifacts.go:148-149`) —
   behaviour-identical, confirmed by `artifactBounds`'s existing tests
   passing unchanged. The proposal did not anticipate the linter forcing a
   cross-file constant; the deviation is mechanical, not a scope change,
   and is disclosed here because it touches a file ("What this change does
   NOT do" named `import_insert.go` as untouched by *route* — that claim
   still holds: no `INSERT INTO artifacts` statement was added there, only
   two string literals became named constants).
7. **The two new test files landed as their own files, not folds into
   `artifacts_test.go`.** `internal/verb/artifacts_glyph_test.go` (182
   lines) carries `TestLinkRefusesTheGlyphsTheProjectionEscapes` (`:71`,
   the six-cell matrix plus the plain-relpath control, each case asserting
   the door's own `artifacts`/`events` row counts via `glyphRowCounts`)
   and `TestTheResolvingArtifactVerbsStillParseAGlyphBearingToken` (`:153`,
   test obligation 5 — `unlink`, `link archive` and `link unarchive`
   getting past the parse on a `<`-carrying token, meeting `not-found`
   rather than the glyph refusal). `internal/verb/artifacts_legacy_glyph_test.go`
   (172 lines) carries `TestUnlinkStillRemovesAGlyphBearingLegacyRow`
   (`:56`, test obligation 8 — a crafted-dump `load` plants an `artifacts`
   row whose relpath is `<b>zz-legacy.md`, and `unlink` of it exits 0).
   **One deviation from an unstated assumption, not from the text: the
   legacy test lives in package `verb_test`** (external), not `verb`
   (`internal/verb/artifacts_legacy_glyph_test.go:1`, `package verb_test`),
   because `internal/load` — the crafted-dump loader §8.5's door requires
   — imports `internal/verb`, and an in-package test cannot import its own
   package's importer without a cycle; the sibling matrix test stays in
   package `verb` (`internal/verb/artifacts_glyph_test.go:1`).
8. **`docs/v0-test-design.md` revision 48 → 49.** `TC-ART-49`
   (`docs/v0-test-design.md:1903`) lands as the drafted single row, all
   eight legs (six matrix cells, the control, the legacy leg) in one
   assertion cell, citing `spec:§4, spec:§6.2, spec:§11.1, #208`. §13's
   counts, recomputed by `scripts/check-test-design.py`:
   **1727 cases** across 28 section prefixes
   (`docs/v0-test-design.md:3735`), one `TC-ART` row added over drafting's
   48.
9. **`docs/v0-entity-state-reference.md` revision 29 → 30.** E-ART's
   Attributes & constraints item gains the clause at
   `docs/v0-entity-state-reference.md:2129-2136`, sited there and not among
   the Invariants, exactly as scoped: "Beyond §4's rune bounds the three
   identifier columns carry one character constraint: `class`, `scope` and
   `relpath` refuse `<` and `&` — the two glyphs the `STATE.md` sink
   escapes, and no wider a set … at `link`, the door that creates the row
   … The clause sits here and **not** among the invariants below
   deliberately: an invariant in this document is a property `verify`
   re-checks on stored rows, and that amendment adds no detection rule, so
   `unlink`, `link archive` and `link unarchive` keep resolving a row that
   already carries a glyph and `verify` stays green on one."
10. **Choices this ruling did not pin resolved on their recommended
    branches**, per the applier's own reading: no relpath grammar (choice
    1), no R17 detection half for legacy rows (choice 2), the `usage` code
    token reused rather than a new `containment`-style one (choice 3, the
    landed message at `internal/verb/artifacts.go:190-191` carries no new
    token), no `TC-REG` row for #208 (choice 4), and the eight legs held in
    one `TC-ART` row rather than split (choice 5, confirmed at
    `docs/v0-test-design.md:1903`).
11. **No schema change, no schema-version bump, no dump migrates, no new
    verb, no new flag, no change to any verb's arity, no `--json` document
    changes, no new refusal token, no `verify` rule change.** The diff
    touches no file under `internal/schema/`; R17's `events` scan
    (`internal/rules/r17.go:133-135`) is unchanged, `entity` still carries
    no `ident:`.

**Verification status.** Every post-condition in "Verification" above was
re-run at application time and passed: `go test ./internal/verb/`
(including both new files and the unchanged bounded-echo oracle in
`artifacts_test.go`); `go test ./internal/state/ ./internal/textrules/`
and `go test ./internal/ref/`, both unchanged and green; the live repro on
a throwaway `$TMPDIR` tracker — `link epic:x 'research:<b>evil.md' --role
home` now refuses naming `relpath`, `paths set 'a&b' 'evil&dir'` then
`link epic:x 'a&b:f.md' --role home` refuses naming `class`, the
`@c&d`-scope case refuses naming `scope`, and a plain `research:notes.md`
link still exits 0; `selftracked verify` exit 0 on this repository's own
tracker (`make gates` does not run it, `Makefile:160`); `make gates` exit
0; `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
exit 0 with the recomputed §13 counts quoted above; `scripts/check-doc-
links.sh` exit 0; `git diff --check` exit 0. All re-run by a fresh-context
reviewer, not carried forward from drafting.

The tracked dump anchors at `6d529f87b4eec410ce89da2aeeaabd2181811c22`
(`git show 6905f75:.selftracked/dump.sql | git hash-object --stdin`): **4**
`INSERT INTO artifacts` rows, **0** carrying `<` or `&`; **903**
`INSERT INTO events` rows, parsed with a SQL-string-aware splitter
(respecting `''`-doubled quoting, since `detail` is free prose that can
itself contain the glyphs) into **255** distinct `entity` values, **0**
carrying `<` or `&` and **0** outside `[A-Za-z0-9._/#:@-]` — a blind grep
over whole `INSERT` lines is not used and over-counts: it hits **28** lines
whose free-text `detail` column carries `<` or `&`, none of them in
`entity`. Independently verified.

Task **#208** moved to DONE via the bookkeeping commit `6384f00`; its note
(`selftracked show '#208' --json`) reads: "Landed via
the-link-door-refuses-the-glyphs-the-projection-escapes (proposal 7e4f818,
applied; spec 3.104, test-design rev 49, entity-ref rev 30). link refuses
`<` and `&` in an artifact class, scope or relpath with usage at the
creating door only; unlink, link archive and link unarchive keep resolving
a glyph-bearing legacy row (crafted-dump load test), so a stored row is
never locked out. TC-ART-49 covers the 2x3 matrix, the control and the
legacy leg. Fresh reviewer re-ran go test, check-test-design.py,
check-doc-links.sh, make gates — all exit 0 — and the throwaway repros.
Residue: the dictionary door (#212) still accepts the two glyphs; import
writes no artifact rows (measured), so it is not a second door."

**Fork 1** — the `paths` doors accepting the same two glyphs — landed as
task **#212**, its title verbatim: "paths set and paths move accept `<`
and `&` in a class or scope token, so the glyphs the projection escapes
still enter events.entity through the dictionary door". It is filed, not
drafted here, and sequenced after #36 as the proposal states.

**Fork 3** — whether the door/sink split is the general answer for prose
columns — was answered by the committed proposal
`text-mode-shows-the-rune-instead-of-obeying-it` (`7e4b387`), which took
option (ii): each column decided on its own evidence, #183 and #198
resolved directly by an escape at the sink (17 text-mode render sites)
rather than a door refusal, without freezing a policy paragraph into the
spec — matching this proposal's own recommendation not to generalise from
two examples.
