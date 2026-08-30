# Change: the dictionary door refuses the glyphs the projection escapes

Target: `docs/v0-spec.md` §4's identifier-bound paragraph — the glyph
sentence, at `docs/v0-spec.md:1447-1453` when this drafting pass first
measured it and re-derived to `:1463-1469` after a concurrent amendment's
history entry shifted the tree by sixteen lines (re-derive again at
application time: another sibling may move it further) — which today names
**`link` alone** as the door that refuses `<` and `&` — plus one clause on
§6.2's `paths` row (`docs/v0-spec.md:2195`, now `:2211`) and one extension of
§11.1's cross-reference (`docs/v0-spec.md:3359-3364`, now `:3375-3380`). The
code site is `classScope`
(`internal/verb/dict.go:80-114`), the one shape test both writing doors of the
path dictionary share: `pathsSet` (`internal/verb/dict.go:270-271`) and
`pathsMove` (`:464-465`) each read their `CLASS[@SCOPE]` positional through it.
§4 states the glyph refusal for the artifact door and says nothing about
`path_dictionary`; this amendment states it for the two dictionary doors and
implements it there, on **both halves** of the token, for exactly the same two
glyphs and no others.

Revision bumps: **the next free number at application time** in each of the
three documents; the applier assigns them, never this draft. **N** names the
spec's next free number specifically, used below in "What changes" §4 and §9:
**3.118** if nothing else in this batch lands first — the spec already
stands at **3.117** this session, one bump ahead of the **3.116** this
proposal was drafted against, task #191 having landed first and shifted the
tree; re-derive N at application time rather than trusting either number. At
drafting the spec is **3.116** (`docs/v0-spec.md:13`, "Status: **DRAFT,
revision 3.116 — for owner review.**", the history's closing line "(rev
3.116) → this revision." at `:1155`), the test-case design is **64**
(`docs/v0-test-design.md:3`, "Revision 64, 2026-08-30.") and the entity &
state reference is **40** (`docs/v0-entity-state-reference.md:3`, "Revision
40, 2026-08-30.").

This is the **dictionary half** of the door pair whose **artifact half**
landed as `the-link-door-refuses-the-glyphs-the-projection-escapes` (task
#208, proposal commit `7e4f818`, applying commit `6905f75`) and whose **sink**
landed before that as `the-projection-escapes-the-reference-it-prints` (task
#201). #208's own "Fork 1" is this task, filed rather than folded
(`openspec/changes/the-link-door-refuses-the-glyphs-the-projection-escapes/proposal.md:619-653`):

> **The gap.** `paths set` and `paths move` write `path_dictionary.class`
> and `.scope`, the same two columns this amendment refuses glyphs in at the
> artifact door, and they refuse neither glyph.

#36 (`the-dictionary-refuses-a-class-no-reference-can-address`, proposal
`a4a0428`, applied `f102dc4`) has since landed on the same function for a
different defect class, so the sequencing #212's note states — "lands after
#36" — is satisfied, and the folding option #208 floated is moot.

Code at application time: **no new refusal token and no new door.** The
refusal is a `refuse("usage", …)`, the code every other branch of
`classScope` already carries (`internal/verb/dict.go:86`, `:94`, `:98`,
`:106`, `:110`) and the code #208 used at the artifact door
(`internal/verb/artifacts.go:190`). Files touched: `internal/verb/dict.go`,
`internal/verb/artifacts.go` (one constant renamed, see "What changes" §5),
`internal/verb/dict_token_test.go`, and the three documents.

Status: **drafted, not ratified** · task **#212**, status OPEN at drafting,
title verbatim from `selftracked show '#212' --json`: "paths set and paths
move accept `<` and `&` in a class or scope token, so the glyphs the
projection escapes still enter events.entity through the dictionary door"; its
note reads "Triaged on creation: sibling of #208 on the dictionary door; lands
after #36." — a triage filing, so **no part of this proposal's content is an
owner ruling** · review tier FULL (plan §5, D-EP7 — mandatory for anything
touching the spec), and the change adds a **refusal**, which is irreversible
for the user it refuses, so the owner ratifies before it lands · **not yet
applied**; the application addendum at the end is reserved and is filled at
landing.

Every line citation in this document is a **drafting-time** one, measured
2026-08-30 against the working tree described in the evidence anchor. The
landing will move some of them, and the landed locations belong in the
application addendum.

## Why

### One §4 sentence, two doors, and only one of them enforces it

§11.1 escapes `<` and `&` on their way into `STATE.md` (the sink, #201). §4
refuses them at the door that creates an artifact row (the artifact door,
#208). The **dictionary** door writes the same two identifier columns and
refuses neither. §4's sentence says so in as many words
(`docs/v0-spec.md:1463-1469`, verbatim):

> An artifact `class`, `scope` or relpath containing `<` or `&` is
> **refused** at the door that creates an artifact row (`link`); the doors
> that remove or archive one keep resolving it — the two glyphs §11.1 escapes
> on their way into `STATE.md`, and no others: the three fields otherwise
> carry no grammar, because a relpath is a filesystem path and an
> allowed-character set tight enough to exclude markup would refuse lawful
> filenames.

`link` is the only door named. §11.1's cross-reference repeats the same
narrowing — "The artifact door refuses what this sink escapes"
(`docs/v0-spec.md:3375`) — and §6.2's `paths` row enumerates what `set` and
`move` refuse in a `CLASS[@SCOPE]` token (`docs/v0-spec.md:2211`: "an empty
class, a `:` in either half, an empty-but-present scope, either half past its
§4 rune bound, and the two **reserved class spellings**") without mentioning
either glyph.

The code matches the spec exactly. `classScope`
(`internal/verb/dict.go:80-114`) runs `validateText` (`:81`), cuts on `@`
(`:84`), refuses an empty or colon-bearing class (`:85-87`), calls
`reservedClass` (`:90-92`, #36's helper), refuses an empty-but-present scope
(`:93-96`) and a `:` in the scope (`:97-101`), then applies §4's rune bounds
to each half (`:105-112`). **There is no `<`/`&` predicate anywhere in the
function**, and `validateText` is not one either: it gates UTF-8 validity and
C0 control runes, not glyphs.

### Reproduced live, this session, on a throwaway tracker

A fresh tracker created under `$TMPDIR` — `git init` plus `selftracked init`,
asserted before any write, deleted afterwards, never this repository's own
`.selftracked/`, never `sqlite3` — driven by a binary built from the working
tree described in the evidence anchor. Roots elided; each `set` also emitted
the ordinary R2 "root does not exist" warning:

    $ selftracked paths set 'a<b' ROOT --json
    {"action":"set","root":"…","token":"a<b"}             # exit 0
    $ selftracked paths set 'a&b' ROOT --json
    {"action":"set","root":"…","token":"a&b"}             # exit 0
    $ selftracked paths set 'x@s<c' ROOT --json
    {"action":"set","root":"…","token":"x@s<c"}           # exit 0
    $ selftracked paths set 'y@s&c' ROOT --json
    {"action":"set","root":"…","token":"y@s&c"}           # exit 0
    $ selftracked paths move 'a<b' moved/dir --json
    {"action":"move","from":"…","to":"moved/dir","token":"a<b","with_files":false}   # exit 0

Both glyphs, both halves, **both doors**. The rows are stored raw — `paths ls
--json` returns `"class":"a<b"`, `"class":"a&b"`,
`"scope":"s<c"`, `"scope":"s&c"` — and so are the events, whose
`entity` is the token verbatim (`dictToken`, `internal/verb/dict.go:143-148`,
no escaping at write time). From the throwaway's own dump:

    INSERT INTO events (seq, at, entity, event, detail) VALUES (1, …, 'a<b', 'paths', 'set a<b -> …');
    INSERT INTO events (seq, at, entity, event, detail) VALUES (2, …, 'a&b', 'paths', 'set a&b -> …');
    INSERT INTO events (seq, at, entity, event, detail) VALUES (3, …, 'x@s<c', 'paths', 'set x@s<c -> …');
    INSERT INTO events (seq, at, entity, event, detail) VALUES (4, …, 'y@s&c', 'paths', 'set y@s&c -> …');
    INSERT INTO events (seq, at, entity, event, detail) VALUES (5, …, 'a<b', 'paths', 'move … -> moved/dir');

And the sink does its job over exactly those rows — `selftracked state` on the
throwaway, then `grep -n paths STATE.md`:

    17: `…` a\<b paths: move … -> moved/dir
    18: `…` y@s\&c paths: set y@s\&c -> …
    19: `…` x@s\<c paths: set x@s\<c -> …
    20: `…` a\&b paths: set a\&b -> …
    21: `…` a\<b paths: set a\<b -> …

So this is the same defect #208 closed, on the same columns, through the other
door, with the same escape already covering it — and it is not theoretical.

### Why the sink alone is not the whole answer, restated for this door

The argument is #208's and it transfers without weakening. An escape is a
property of **one file's rendering**, restated at every new sink; a door
refusal is a property of the **stored value**, stated once. It transfers with
one clause added: at this door the value is *more* permanent than at the
artifact door. `path_dictionary` carries a no-delete trigger, **no verb
rewrites a class or a scope** (`paths set`'s upsert re-roots the row it
matches on `(class, scope)`; `paths move` rewrites `root`), and `events` is
append-only. `classScope`'s own doc comment already argues exactly this for
its sibling refusals (`internal/verb/dict.go:68-71`): a token whose row cannot
be named afterwards is unaddressable "permanently, the table carrying a
no-delete trigger and no verb offering a delete".

### Nothing on this tracker is refused by the rule

Measured this session against the working-tree dump, anchor `git hash-object
.selftracked/dump.sql` → **`8564c1114213`**:

| Measurement | Value |
|---|---|
| `INSERT INTO path_dictionary` rows | **5** |
| …of those carrying `<` or `&` | **0** |
| `INSERT INTO events` rows | **941** |
| …of those whose `event` is `'paths'` | **0** |

All five dictionary rows are the `init` seed — `adr`, `report`, `research`,
`run`, `workdir`, every one at the default scope. **Zero `paths` events exist
at all**: `paths set` and `paths move` have never run against this
repository's own tracker. The rule would refuse **0 of 5** rows and **0 of 0**
historical `paths` events. As with #208, that is one project's conventions and
not a survey — the generalisation it supports is the narrow one: adding the
rule breaks nothing here today.

### The set is exactly two glyphs, and that ceiling is the spec's own

The refused set is `<` and `&`, and deliberately nothing else. Two landed
sentences bind it: §4's "the two glyphs §11.1 escapes on their way into
`STATE.md`, and no others" (`docs/v0-spec.md:1450-1451`) and §11.1's "Exactly
those two glyphs and exactly those three spans are in scope for **this**
escape" (`docs/v0-spec.md:3351-3352`). The sink's implementation agrees
exactly — `EscapeMarkdown` (`internal/textrules/textrules.go:275-288`)
backslash-escapes `<` and `&` and nothing else, `>` explicitly included in
nothing. A door that refused a wider set would refuse values the sink already
renders safely, an asymmetry no landed amendment in this family has; a door
that refused a narrower one would not close the defect. A fuller
`CLASS[@SCOPE]` character grammar — an allow-list in the mould of the kebab
slug grammar (`docs/v0-spec.md:1444-1445`) — is a different product question
nobody has asked, and it is named as a non-goal below rather than left as an
open edge.

## What changes

### 1. §4 — the glyph sentence names both doors

The sentence at `docs/v0-spec.md:1463-1469` keeps every word it has about the
artifact door. Its door clause is extended and one sentence is appended.

**Before** (verbatim, `:1463-1469`):

> An artifact `class`, `scope` or relpath containing `<` or `&` is
> **refused** at the door that creates an artifact row (`link`); the doors
> that remove or archive one keep resolving it — the two glyphs §11.1 escapes
> on their way into `STATE.md`, and no others: the three fields otherwise
> carry no grammar, because a relpath is a filesystem path and an
> allowed-character set tight enough to exclude markup would refuse lawful
> filenames.

**After** (proposed):

> An artifact `class`, `scope` or relpath containing `<` or `&` is
> **refused** at the door that creates an artifact row (`link`) and at the
> two dictionary doors (`paths set`, `paths move`), which write the same two
> identifier columns into `path_dictionary`; the doors that remove or archive
> an artifact keep resolving it — the two glyphs §11.1 escapes on their way
> into `STATE.md`, and no others: the three fields otherwise carry no
> grammar, because a relpath is a filesystem path and an allowed-character
> set tight enough to exclude markup would refuse lawful filenames. The
> dictionary doors take no relpath, so their refusal is on the two halves of
> the `CLASS[@SCOPE]` token alone, and it is permanent in the way the
> reserved class spellings are: `path_dictionary` carries a no-delete trigger
> and no verb rewrites a class or a scope (amendment
> `the-dictionary-door-refuses-the-glyphs-the-projection-escapes`).

The "and no others" clause and the relpath reasoning are untouched: they are
what keeps the ceiling where it is, and this amendment is defined as adopting
that ceiling rather than reopening it.

### 2. §6.2's `paths` row — one sentence, placed before the `import` sentence

The `paths` row (`docs/v0-spec.md:2211`) already enumerates what `set` and
`move` refuse in the token, closing with "and the two **reserved class
spellings**: `epic`, … and any class beginning with `#`, … (amendment
`the-dictionary-refuses-a-class-no-reference-can-address`)". One sentence is
added immediately after that parenthetical:

> Either half of the token containing `<` or `&` is refused at the same two
> doors, with the same code — §11.1's escaped set exactly, the same two
> glyphs §4 refuses at the `link` door, and no wider a set (amendment
> `the-dictionary-door-refuses-the-glyphs-the-projection-escapes`).

**The placement is load-bearing and is not a style choice.** The row's next
two sentences are the permanence argument ("The dictionary has no delete and
no verb rewrites a class or a scope, so a row written under an unnameable
token would be permanent…") and the residue statement ("Unlike the ROOT
bound, this gate is **the two verbs' alone** — `import` seats its path rows
without it, the legacy-corpus compatibility edge accepted on 2026-08-13").
Inserting the new sentence **before** them puts the glyph refusal inside the
reach of both, so the `import` residue is stated for this refusal by the
sentence already there and no second `import` clause is written. A sentence
appended after them would silently leave the new gate's `import` asymmetry
unstated. The applier verifies the order after editing.

### 3. §11.1 — the cross-reference names both doors

The escape paragraph's contract is **not** rewritten and its scope sentence —
"Exactly those two glyphs and exactly those three spans are in scope for
**this** escape" (`docs/v0-spec.md:3351-3352`) — stands word for word. The
cross-reference sentences at the end of the paragraph (`:3375-3380`) are
extended.

**Before** (verbatim, `:3375-3380`):

> The artifact door refuses what this sink escapes: §4 refuses `<` and `&` in
> an artifact `class`, `scope` and relpath, so a reference written after that
> rule landed carries neither glyph. The escape is not thereby redundant —
> `goal` and `events.detail` are prose with no such refusal, and a row stored
> before the rule keeps the glyph it was written with.

**After** (proposed):

> The doors that write these values refuse what this sink escapes: §4 refuses
> `<` and `&` in an artifact `class`, `scope` and relpath at `link`, and in
> either half of the `CLASS[@SCOPE]` token at `paths set` and `paths move`,
> so a reference or a dictionary token written after those rules landed
> carries neither glyph. The escape is not thereby redundant — `goal` and
> `events.detail` are prose with no such refusal, `import` seats a path row
> without the dictionary gate, and a row stored before the rule keeps the
> glyph it was written with.

The second sentence is the one that must not be dropped, and it gains a third
member for the same reason it already carries two: an `import`-seated path row
is a live route the door refusal does not reach, so a reader who takes the
doors as making the sink unnecessary would reopen #201 against it.

### 4. The revision-history entry

`docs/v0-spec.md:1171` ends the history today with "(rev 3.117) → this
revision." (re-derive with `grep -n '→ this revision\.$' docs/v0-spec.md`
rather than trusting `:1171`, since a sibling amendment may land first); the
new entry is inserted in that place and the closing line moves to **N**. The
entry it follows is now #191's, not the one this proposal was drafted
against. Proposed shape, matching the entry above it (`:1155-1171` today):

> (rev N−1) → the dictionary door refuses the glyphs the projection
> escapes: rev 3.104 landed §4's glyph refusal at the door that creates an
> artifact row and named `link` alone, filing the dictionary door as task
> #212; §6.2's `paths` row enumerated what `set` and `move` refuse in a
> `CLASS[@SCOPE]` token without either glyph, and `classScope` — the one
> shape test both writing doors share — carried no glyph predicate at all, so
> `paths set 'a<b' ROOT`, `paths set 'y@s&c' ROOT` and `paths move 'a<b'
> NEWROOT` all exited 0 and wrote a tag-shaped token into `path_dictionary`
> and into an append-only trail no verb can rewrite. §4 now refuses `<` and
> `&` at the two dictionary doors as well, in **either half** of the token —
> §11.1's escaped set exactly, and deliberately no wider — and §6.2's `paths`
> row carries the refusal beside the reserved class spellings. The refusal
> reuses the **existing** `usage` code, as every other branch of the same
> function does. **The escape is unchanged and stays necessary**: it covers
> the two prose spans no door reaches, every row stored before this rule, and
> the path rows `import` still seats ungated — the legacy-corpus edge the
> owner accepted on 2026-08-13, restated rather than revisited. No new
> `verify` rule and no migration: this instance's dictionary carries five
> rows and no glyph, and no `paths` event exists on it at all. No rule moves
> partition, no severity changes, no schema change, no schema-version bump,
> no new verb, no new flag, no new refusal token, no `--json` document
> changes
> (`the-dictionary-door-refuses-the-glyphs-the-projection-escapes`, §4, §6.2,
> §11.1; task **#212**, the dictionary half of
> `the-link-door-refuses-the-glyphs-the-projection-escapes` and #208's own
> Fork 1)
> (rev N) → this revision.

The applier substitutes **N−1** (the revision this entry follows) and **N**
(the one it becomes) for the numbers actually free at landing.

### 5. `internal/verb/artifacts.go` — the constant is renamed, not copied

`artifactRefusedGlyphs = "<&"` (`internal/verb/artifacts.go:165`) is the set,
and it is reused rather than duplicated. Both files are in package `verb`, so
the reuse is a package-level constant and needs no new file, no new package
and no export.

**It is renamed to `refusedGlyphs`.** The judgement the ruling asked for, made
explicitly: once `dict.go` reads it, `artifact` in the name describes one of
the two doors that apply it and mis-describes the set itself, which is
§11.1's escaped set and a property of the sink, not of artifacts. Three lines
carry the name and no more — the doc comment (`:160-164`), the declaration
(`:165`) and its single use (`:189`) — measured with `grep -rn
"artifactRefusedGlyphs" internal/ cmd/ test/`, which returns exactly those
three hits and none in any `_test.go`, so the rename cannot break a test by
name. The doc comment moves with it and is generalised: the set is §11.1's
escaped set exactly, and the relpath-specific half of the reasoning ("an
allowed-character set tight enough to exclude markup would refuse lawful
filenames") stays where it belongs, in `refuseArtifactGlyphs`'s own comment
(`:167-179`). Nothing else in `artifacts.go` changes: `refuseArtifactGlyphs`
keeps its fields, its order, its message and its single call site in
`linkArtifact` (`:206-208`).

The alternative — leaving the name and citing it from `dict.go` — is a real
option and costs one confusing identifier; it is unpinned choice 1.

### 6. `internal/verb/dict.go` — one guard, at the existing call site

**The measured constraint that shapes this, stated before the code.**
`classScope` sits at cyclomatic complexity **10**, which is `cyclop`'s default
ceiling, and this repository runs every linter on production code
(`.golangci.yml:6-7`, `default: all`, the test-only exclusion at `:57-64`
naming `cyclop` at `:61` and reaching `_test.go` alone, never `dict.go`).
Measured this session, read-only against the checkout,
with a scratch config enabling `cyclop` alone at `max-complexity: 5`:

    internal/verb/dict.go:80:1: calculated cyclomatic complexity for function
    classScope is 10, max is 5 (cyclop)

So **a second `if err := …; err != nil` inside `classScope` takes it to 11 and
fails the lint gate.** This is the same wall #36 hit from the other side: its
application addendum records that inlining `reservedClass`'s two branches back
into `classScope` raised the score to 11
(`openspec/changes/the-dictionary-refuses-a-class-no-reference-can-address/proposal.md:600-621`),
which is consistent with 10 today and is why `reservedClass` is a function at
all.

The design therefore adds **no new branch to `classScope`**. Its existing
`reservedClass` call (`internal/verb/dict.go:90-92`) becomes a call to one
guard that runs both refusals in order:

```go
// Runs before the scope branches, so `epic@back` is refused as the
// reserved class rather than as a scope defect.
if err := refusedClassScope(class, scope, tok); err != nil {
    return "", "", err
}
```

and the new guard, placed beside `reservedClass`:

```go
// refusedClassScope applies the two shape gates this door owes a token whose
// halves it is about to store permanently: the class spellings §4's
// reference grammar reserves (task #36) and the two glyphs §11.1 escapes on
// their way into STATE.md (task #212). It is one function and not two calls
// in classScope deliberately — classScope stands at cyclop's ceiling of 10,
// and production code here carries every linter.
func refusedClassScope(class, scope, tok string) error {
    if err := reservedClass(class, tok); err != nil {
        return err
    }
    for _, f := range []struct {
        what  string
        value string
    }{
        {fieldClass, class},
        {fieldScope, scope},
    } {
        if i := strings.IndexAny(f.value, refusedGlyphs); i >= 0 {
            return refuse("usage",
                "%q has a %s containing %q; §4 refuses < and & in a dictionary class and scope, "+
                    "the two glyphs §11.1 escapes on their way into STATE.md",
                bounded(tok), f.what, string(f.value[i]))
        }
    }

    return nil
}
```

`reservedClass` (`internal/verb/dict.go:120-135`) is **untouched** — its name,
its two branches and both of #36's landed message strings stay byte-identical,
which is what keeps `TestBothPathsDoorsRefuseTheReservedClasses` and
`TC-PATH-56`–`TC-PATH-58` green without an edit.

**The exact refusal message**, rendered for the reproduction's first token:

    "a<b" has a class containing "<"; §4 refuses < and & in a dictionary class and scope, the two glyphs §11.1 escapes on their way into STATE.md

Its three obligations, each drawn from a landed sibling: it **echoes the
token** through `bounded(tok)`, which the shape table
`TestClassScopeRefusesTheShapesAReferenceRefuses` asserts for every refusing case
(`internal/verb/dict_token_test.go:72-74`, "the refusal must echo the token it
read"); it **names the half** — `class` or `scope`, through the existing
package constants `fieldClass`/`fieldScope` (`internal/verb/artifacts.go:32-33`,
already shared into `import_insert.go:253-254`) — which is #208's
field-naming contract; and it **names the glyph**, as #208's message does
(`internal/verb/artifacts.go:190-191`: "the %s %q contains %q; §4 refuses < and
& in an artifact class, scope and relpath"). §6.3 governs the wording; the
topic is what is pinned here.

**Both verbs inherit it through the one parse.** `pathsSet`
(`internal/verb/dict.go:270-271`) and `pathsMove` (`:464-465`) each call
`classScope(pos[0])` as their first statement and nowhere else, so the gate
closes two doors from one call site — the property
`TestBothPathsDoorsRefuseTheReservedClasses`
(`internal/verb/dict_token_test.go:87-115`) exists to keep true, and the
property the new door test below re-asserts for the glyphs.

**Where it does not go.** Not in `validateText`
(`internal/verb/pipeline.go`), the UTF-8/control gate that runs first over the
whole token and could not name which half carries the glyph. Not in
`dictToken` (`internal/verb/dict.go:143-148`), which renders a token for an
event and is reached after the write decision. Not in `internal/ref/`, which
has no character grammar and is shared with doors this amendment does not
scope over. Not in `import`'s `validatePathIdentifiers`
(`internal/verb/import_insert.go:245-263`) — see "What this change does NOT
do".

**The ordering consequence, stated because it differs from the artifact
door.** The guard runs at `reservedClass`'s position, which is **before** §4's
rune bounds (`internal/verb/dict.go:105-112`). So at this door a 65-rune class
carrying `<` refuses as the glyph, while at the artifact door
`refuseArtifactGlyphs` runs after `artifactRef` and therefore after the bound,
and an over-long relpath carrying `<` reports its length. The asymmetry is
deliberate and is #36's unpinned choice 2 applied again: at this door the more
specific fact is named first. It breaks no test — the bound oracle's filler is
`strings.Repeat("q", limit+1)` (`internal/verb/text_bounds_test.go:34`),
carrying no glyph, so its `paths set` cases (`:84-90`) keep meeting the bound
refusal.

### 7. `internal/verb/dict_token_test.go` — the table and one new door test

**a. `TestClassScopeRefusesTheShapesAReferenceRefuses`
(`internal/verb/dict_token_test.go:35-77`)** is the artifact that states this
function's whole contract, and it is where the shape cases belong. Five rows
join its literal (`:42-56`):

```go
{"a '<' in the class", "a<b", true},
{"an '&' in the class", "a&b", true},
{"a '<' in the scope", "x@s<c", true},
{"an '&' in the scope", "y@s&c", true},
{"a '>', which the sink does not escape", "a>b", false},
```

The last is the **ceiling control** and is the row that makes the set a pair
rather than a suspicion of punctuation: §11.1 escapes `<` and `&` and
explicitly not `>`, so a `>` in a class stays lawful. Its four accepting
neighbours already present (`"12"`, `"cls"`, `"cls@sc"`, `"cls x"`) stay.
`TestClassScopeRefusesTheShapesAReferenceRefuses`'s function doc comment
(`internal/verb/dict_token_test.go:16-34`) gains a paragraph naming this
amendment and #212, placed immediately after #36's paragraph (`:28-34`), in
its voice; the file-level doc comment (`:11-14`) is untouched.

**b. `TestBothPathsDoorsRefuseTheEscapedGlyphs`** — a new function modelled
line for line on `TestBothPathsDoorsRefuseTheReservedClasses` (`:87-115`),
which is the template the ruling names. It seeds an instance
(`seedInstance`), then drives the **four tokens × two doors** matrix through
`pathsSet` and `pathsMove` directly, asserting for each: a `*cli.CodedError`
whose `Code` is `usage`, and a message containing the token. Then two control
legs: `pathsSet` accepts `a>b` and an ordinary kebab class at exit 0, rows
written. Then the door assertion: for each refused token, `eventDetails(t,
token, evPaths)` (`:213-236`) is empty and no `path_dictionary` row carries
it — the refusal ran **at the door**, ahead of the write.

The "no row, no event" half is the load-bearing one, and it is #208's
`TC-ART-49` obligation transplanted: a check that landed below the door would
pass every message assertion and still write.

### 8. `docs/v0-test-design.md` — one row added

The highest `TC-PATH` id at drafting is **`TC-PATH-60`**
(`docs/v0-test-design.md:2430`), and §13's `TC-PATH` prefix row reads **60**
(`:4170`), so the next free id is **`TC-PATH-61`**. **The applier re-derives
it at landing rather than trusting this number** — a sibling amendment in the
same batch may consume ids; the wave in flight beside this one
(`the-payload-grows-with-the-active-epics-by-design`) lands `TC-PAIR` rows
only, which moves §13's total but not this prefix. The re-derivation command
is in "Verification".

The new row is **its own row**, in `TC-ART-49`'s matrix shape
(`docs/v0-test-design.md:2280`) and in the `contract`/`unit` vehicle
`TC-PATH-56`–`TC-PATH-59` use (`:2426-2429`), since every probe is a unit-layer
call on `pathsSet`/`pathsMove`/`classScope`. Proposed assertion:

- `TC-PATH-61` — E-PATH / Creation and `paths move`, the two glyphs §11.1
  escapes — `paths set` and `paths move` over the full **2 × 2 × 2 matrix**:
  each of `<` and `&`, in each of the token's two halves (`a<b`, `a&b`,
  `x@s<c`, `y@s&c`), at each of the two writing doors → all eight exit 1 with
  a `usage` refusal echoing the token and naming **which half** carries the
  glyph, and each leaves the door's own trail empty — no `path_dictionary` row
  and **no `events` row**, the check running ahead of the write; plus two
  controls in the same row — `a>b`, the glyph the sink does not escape, and an
  ordinary kebab class, both accepted at exit 0 with their rows written, which
  is what keeps the refusal from becoming a grammar — cites `spec:§4`,
  `spec:§6.2`, `spec:§11.1`, `#212`.

**The revision paragraph is required.** Every landing records one; revision
64's is at `docs/v0-test-design.md:1001` ("Revision 64 records the amendment
`the-loop-picks-the-story-prime-names`"). The new one names this amendment,
the spec revision it applies, task #212, and states that **one row is ADDED
and none is edited, deleted or reclassified** — in particular that
`TC-PATH-56`–`TC-PATH-59`, #36's reserved-class rows the new one sits beside,
are untouched, the reservation and the glyph refusal being two different
questions about the same token. It closes with the document's standing
sentence that §13's counts are recomputed by the script.

§13's counts are recomputed by `scripts/check-test-design.py`, **never by
hand**. At drafting §13 reads "As of revision 64: **1788 cases** across 28
section prefixes — `contract` 1564, `char` 176, `regression` 48, and no
`pending` row left" (`docs/v0-test-design.md:4157-4158`), with `TC-PATH` at
**60** (`:4170`). The applier quotes the script's recomputed output, never
these numbers.

### 9. `docs/v0-entity-state-reference.md` — one clause, placed before the `import` sentence

E-PATH's item 3, "Attributes & constraints"
(`docs/v0-entity-state-reference.md:2589-2622`), already carries #36's
class/scope clause, ending "and the reserved class spellings `epic` (scoped or
not) and any class beginning with `#` `spec:§4`, `spec:§6.2` (rev 3.102,
amendment `the-dictionary-refuses-a-class-no-reference-can-address`; the
earlier shapes landed with task **#118**)" (`:2611-2618`). One sentence is
inserted immediately after that clause and before the `import` sentence that
follows it, in #208's E-ART shape (`:2393-2409`, "Beyond §4's rune bounds the
three identifier columns carry one character constraint: …").

**Before** (verbatim, `docs/v0-entity-state-reference.md:2611-2618`):

> `paths set` and `paths move` refuse (exit 1, `usage`) a CLASS[@SCOPE]
> token §4's reference grammar could not name afterwards — an empty
> class, a `:` in either half, an empty-but-present scope, either half
> past its §4 bound, and the reserved class spellings `epic` (scoped or
> not) and any class beginning with `#` `spec:§4`, `spec:§6.2` (rev
> 3.102, amendment
> `the-dictionary-refuses-a-class-no-reference-can-address`; the earlier
> shapes landed with task **#118**). `import`, the third door, applies…

**After** (proposed):

> `paths set` and `paths move` refuse (exit 1, `usage`) a CLASS[@SCOPE]
> token §4's reference grammar could not name afterwards — an empty
> class, a `:` in either half, an empty-but-present scope, either half
> past its §4 bound, and the reserved class spellings `epic` (scoped or
> not) and any class beginning with `#` `spec:§4`, `spec:§6.2` (rev
> 3.102, amendment
> `the-dictionary-refuses-a-class-no-reference-can-address`; the earlier
> shapes landed with task **#118**). Beyond the reserved spellings,
> `class` and `scope` carry one character constraint at the two verb
> doors: either half containing `<` or `&` — §11.1's escaped set exactly
> — is refused (`usage`), and the sink already escapes both (rev N,
> amendment `the-dictionary-door-refuses-the-glyphs-the-projection-escapes`,
> task **#212**). `import`, the third door, applies **none** of this
> gate — the legacy-corpus edge accepted on 2026-08-13 — so a corpus can
> still seat a row the verbs would refuse, and the no-delete trigger
> makes it permanent.

The new sentence goes on **Attributes & constraints** and **not** on
Invariants (`:2623-2632`), following #208's placement rule and its landed
precedent (`docs/v0-entity-state-reference.md:2393-2409`, E-ART's clause,
whose own text states the reason): an invariant in this document is a
property `verify` re-checks on stored rows, and this amendment adds **no
detection rule**, so stating it as an invariant would promise a check that
does not exist.

**The `import` residue needs no second clause, and the answer is a placement
requirement.** The sentence that immediately follows the class/scope clause —
"`import`, the third door, applies **none** of this gate — the legacy-corpus
edge accepted on 2026-08-13 — so a corpus can still seat a row the verbs would
refuse, and the no-delete trigger makes it permanent" (`:2618-2622`) — reaches
the new sentence as long as it lands **inside** the class/scope enumeration
and **before** that sentence, exactly as shown in the After quote above.
Checked against the live text this session: "none of this gate" is scoped to
the enumeration it follows, so the existing sentence covers the glyph
refusal verbatim and a second `import` clause would be a duplicate. If the
applier finds themselves writing one, the new sentence has been placed after
the `import` sentence and the placement above was not followed.

The "**Revision N** applies …" paragraph the document's convention requires is
added; revision 40's is at `docs/v0-entity-state-reference.md:686`. It states:
one amendment applied, to **one** row this document already owns — E-PATH's
item 3, which gains the glyph half of its class/scope constraint; **no
`SS-n`/`T-n` id is added, removed, withdrawn or renumbered**, no §12 entry
opens or closes, no card, state or invariant moves, no state machine changes;
and the specification this document is read against is now the new revision.

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.

1. **The refusal is asserted per half, not per token.** Four separate cases —
   each of `<` and `&` in each of `class` and `scope` — each asserting the
   message names *that* half. A single token carrying the glyph in both halves
   passes against an implementation that checks only one; a half matrix passes
   against one that checks only one glyph per half.
2. **Both doors are asserted, not inferred.** The matrix runs through
   `pathsSet` **and** `pathsMove`. One `classScope` call closes two doors
   today, and this is the assertion that keeps that true if either caller is
   ever rewritten to parse its own positional — the same reason
   `TestBothPathsDoorsRefuseTheReservedClasses` exists for #36.
3. **The ceiling control is in the same test.** `a>b` is accepted at exit 0.
   §11.1 escapes `<` and `&` and explicitly not `>`, so a predicate that
   refuses "markup-ish punctuation" is a wider door than the spec states and
   obligations 1 and 2 would not catch it.
4. **The plain control is in the same test.** An ordinary kebab class still
   registers at exit 0 with its row written. Without it a predicate that
   refuses everything passes obligations 1–3.
5. **No row and no event on refusal.** For each refused case assert no
   `path_dictionary` row was written **and** that no `events` row was — the
   guard runs inside `classScope`, ahead of both verbs' write, and this is the
   one implementation mistake the row exists to catch.
6. **#36's tests stay green and are not rewritten.**
   `TestBothPathsDoorsRefuseTheReservedClasses`
   (`internal/verb/dict_token_test.go:87-115`) and the five reserved-class rows
   in the shape table must pass **untouched**. If the applier finds themselves
   editing either, `reservedClass` has been rewritten rather than wrapped and
   "What changes" §6 was not followed. Note the interaction that must stay as
   it is: `#a<b` refuses as the reserved `#` prefix, not as the glyph, because
   `reservedClass` runs first inside the new guard.
7. **The bound tests stay green and are not rewritten.**
   `internal/verb/text_bounds_test.go`'s `paths set` cases (`:84-90`) assert
   the rune-bound refusal's exact message; their filler carries no glyph
   (`:34`), so they must pass untouched. An edit there means the guard was
   placed after the bounds, against "What changes" §6.
8. **The artifact door's tests are untouched and must stay green.**
   `internal/verb/artifacts_glyph_test.go` and
   `internal/verb/artifacts_legacy_glyph_test.go` are #208's, and this
   amendment changes only the name of the constant they exercise indirectly;
   `go test ./internal/verb/` passing with no edit to either file is the
   assertion that the rename was mechanical.
9. **The sink's tests are untouched and must stay green.**
   `internal/state/` and `internal/textrules/` are not modified; `go test
   ./internal/state/ ./internal/textrules/` passing unchanged is the assertion
   that the door change did not reach the renderer.
10. **No `TC-REG` row is added.** The new `TC-PATH` row asserts the contract
    directly at both doors and the trace runs through its `cites` cell, which
    is how #36 and #208 both handled the identical question. If the applier
    reads §10 as demanding one, that is unpinned choice 4.
11. **The suite is red before the guard lands.** Add the table cases and the
    door test **first** and run `go test ./internal/verb/` — the four shape
    rows and the eight matrix legs must fail. A suite green before the fix is
    a suite not testing it.

## What this change does NOT do

- **It does not gate `import`, and that is a ruling already taken, not a gap
  this proposal decides.** `validatePathIdentifiers`
  (`internal/verb/import_insert.go:245-263`, read in full this session) walks
  `{fieldClass, p.Class, textrules.ClassMax}` and `{fieldScope, p.Scope,
  textrules.ScopeMax}` and applies `textrules.InBounds` and nothing else — no
  `reservedClass`, and after this amendment still no glyph predicate. That is
  the owner's ruling of **2026-08-13**, recorded in #36's closing note
  (`selftracked show '#36' --json`, verbatim: "Accepted, not done: import
  stays ungated for path rows (owner ruling 2026-08-13)") and restated in the
  spec at §6.2's `paths` row (`docs/v0-spec.md:2211`: "this gate is **the two
  verbs' alone** — `import` seats its path rows without it, the legacy-corpus
  compatibility edge accepted on 2026-08-13"). **Named as residue, plainly:**
  after this amendment a corpus can still seat a `path_dictionary` row whose
  class or scope carries `<` or `&`, permanently — the table's no-delete
  trigger makes it so — and `verify` stays green on it. Unlike #208's
  `import` finding, which was that no route existed at all, this route **does
  exist and stays open by ruling**. The owner may reopen it; this amendment
  does not, and files nothing, the decision having been taken once already.
- **It does not state a grammar for a class or a scope.** The refusal is a
  forbidden **pair**, not an allowed set. `>` stays lawful, a space stays
  lawful (`internal/verb/dict_token_test.go:55`, "a space, which §8.1
  admits"), a `#` away from the first rune stays lawful (`:110`, `"a#b"`), a
  numeric class stays lawful. A `ClassShape` in the mould of `SlugShape` is a
  different product question, unasked, and a refusal is irreversible for the
  user it refuses. Unpinned choice 2.
- **It does not widen or narrow the glyph set.** Exactly `<` and `&`, because
  §4 says "and no others" (`docs/v0-spec.md:1450-1451`), §11.1 says "Exactly
  those two glyphs" (`:3351-3352`), and `EscapeMarkdown`
  (`internal/textrules/textrules.go:275-288`) escapes exactly those two.
- **It adds no `verify` rule and proposes no migration**, on #208's stated
  reasoning (its "Choices this ruling does not pin", choice 2) and this
  instance's measurement: **0 of 5** `path_dictionary` rows carry a glyph and
  **0** `paths` events exist at all (dump anchor `8564c1114213`). No R-rule
  gains an `ident:`, no rule moves partition, no predicate, message or
  severity changes. R17's repair convention is "re-write the value through its
  owning verb", and **no verb rewrites a class or a scope** — so a detection
  rule here would make `verify` permanently red on an adopter's legacy row
  with no repair path, which is strictly worse than the safe render it would
  be reporting.
- **It does not change the sink.** `internal/state/state.go`,
  `internal/textrules/textrules.go` and the escape's tests are untouched, and
  §11.1's scope sentence is not reopened.
- **It does not change the artifact door.** `refuseArtifactGlyphs`, its
  message, its field order and its single call site in `linkArtifact` are
  untouched; only the name of the shared constant moves ("What changes" §5).
- **It does not touch `reservedClass` or #36's messages.** The helper is
  wrapped, not rewritten.
- **It does not repair a stored row.** `path_dictionary` has a no-delete
  trigger, no verb rewrites a class or a scope, and `events` is append-only. A
  tracker that already holds a glyph-bearing token keeps it, and keeps
  rendering it escaped.
- **It does not gate `paths ls`.** `paths ls` (`internal/verb/dict.go:153-183`,
  which registers `ls` alongside `set` and `move`; no remove or archive verb
  exists for `path_dictionary`) is the dictionary's only reader, and it keeps
  resolving an existing glyph-bearing row exactly as §4 already says the
  artifact readers do.
- **It does not change any bound.** `ClassMax` and `ScopeMax` stay 64/64.
- **No schema change, no schema-version bump, no dump migrates, no new verb,
  no new flag, no change to any verb's arity or usage string, no new refusal
  token, no `--json` document changes.**

## Consequences accepted

- **A refusal is irreversible for the user it refuses.** This is the real
  cost, and it is why the set is two glyphs rather than a grammar. An adopter
  who wants a class literally spelled `R&D` can no longer register it, and the
  workaround is to spell it otherwise. Measured mitigation: on this
  repository's tracker the rule refuses **0** of **5** dictionary rows and
  **0** of **0** `paths` events. Unmeasured residue: that is one project's
  conventions, not a survey — and unlike a filename, a class spelling is
  chosen at registration, so the workaround costs less here than it does at
  the artifact door.
- **The three doors stay asymmetric, now visibly on one more axis.** `import`
  will seat a glyph-bearing class that `paths set` refuses, exactly as it
  already seats a reserved one. Stating the asymmetry is strictly better than
  the silence it replaces and strictly worse than closing it; closing it is
  the owner's, and was answered on 2026-08-13.
- **At this door the glyph is named before the bound; at the artifact door it
  is not.** A 65-rune class carrying `<` refuses here as the glyph and there
  as the length. That follows from the placement the guard needs — before the
  scope branches, so a reserved or glyph-bearing class is named as itself —
  and it is accepted rather than repaired, because moving either door's order
  would move a landed message and its tests.
- **Two error paths now exist for one bad token.** A caller fixing a length
  error may then meet a glyph error, or the reverse at the other door. Two
  refusals in sequence is worse UX than one composite message, and it is
  accepted in exchange for not moving a landed message.
- **`classScope` is left at the linter's ceiling.** The guard keeps the score
  at 10, not below it: the next refusal this door acquires meets the same wall
  and must again fold into an existing call site rather than add one. That is
  a known, measured constraint rather than a surprise, and it is recorded here
  so the next drafter does not rediscover it as a failing gate.
- **`verify` stays green on a tracker that already holds the glyph.** This
  amendment closes the **route**, not the **history**. A tracker accumulated
  before the rule reports nothing, and the only reason that is tolerable is
  that the sink renders it safely — which is why no half of this family is
  sufficient alone.
- **The escape stays and now looks redundant on new dictionary tokens.** For
  every `paths` event written after this lands, `EscapeMarkdown` over
  `events.entity` is a no-op. It must not be deleted on that basis: it covers
  `goal` and `events.detail`, every row written before the rule, and every
  path row `import` seats ungated. "What changes" §3 puts that third member
  into the spec so the argument survives the next reader.
- **Nothing in the tracked `STATE.md` moves.** The rule refuses nothing on
  this repository's data, so the applying commit shows no diff there. That is
  not evidence the change does nothing — the site tests are.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ratified one.
Each carries this proposal's recommendation.

1. **Whether the shared constant is renamed or left as
   `artifactRefusedGlyphs`.** Recommended: **rename to `refusedGlyphs`**, for
   the reason in "What changes" §5 — once two doors read it, `artifact` names
   one of them and mis-describes the set. The alternative costs one confusing
   identifier and zero risk; the rename costs three lines
   (`internal/verb/artifacts.go:160`, `:165`, `:189`, measured — no `_test.go`
   references the name) and is reversible. If the applier prefers the smaller
   diff, keeping the old name is acceptable and changes nothing else in this
   proposal.
2. **Whether §4 eventually states a full `CLASS[@SCOPE]` grammar.**
   Recommended: **not now**, and not as part of this change. The two-glyph
   refusal does not foreclose it — a later grammar is a widening of the same
   clause in the same place — and taking it now would put an irreversible
   refusal in front of class spellings nobody has surveyed.
3. **The refusal's code token.** Recommended: **`usage`**, as every other
   branch of `classScope` carries (`internal/verb/dict.go:86`, `:94`, `:98`,
   `:106`, `:110`) and as #208 used at the artifact door. §6.1 pins the
   exit-**code class** — "a verb-body refusal exits **1** whatever JSON `code`
   token it carries" (`docs/v0-spec.md:1967`) — and states no closed token
   vocabulary, so reusing `usage` needs no vocabulary amendment and inventing
   a token would buy a distinction nothing in the spec promises.
4. **Whether a `TC-REG` row is added for #212.** Recommended: **no**, per test
   obligation 10.
5. **Whether the eight matrix legs and the two controls share one `TC-PATH`
   row or become two.** Recommended: **one row**, all ten legs in its
   assertion cell — `TC-ART-49` (`docs/v0-test-design.md:2280`) holds eight
   legs in one cell for the sibling amendment, and ten ids for one predicate
   at one call site inflates §13's counts without adding a contract. If the
   applier judges the `TC-PATH` family's row width against it, splitting into
   a refusal row and a control row is acceptable; the count then rises by two
   and the revision paragraph says so.
6. **Whether the new door test lives in `dict_token_test.go` or its own
   file.** Recommended: **`dict_token_test.go`**, beside
   `TestBothPathsDoorsRefuseTheReservedClasses`, whose helpers
   (`seedInstance`, `eventDetails`) it reuses. #208 chose separate files
   because its legacy leg needed package `verb_test` to import
   `internal/load`; this amendment has no such leg and no cycle to avoid.
7. **Whether the refusal message echoes the whole token or just the
   offending field's value.** Recommended: **the whole token**, via
   `bounded(tok)` — the shape `TestClassScopeRefusesTheShapesAReferenceRefuses`
   already asserts (`internal/verb/dict_token_test.go:72-74`, "the refusal
   must echo the token it read"), not #208's shape, which echoes only the
   offending field's own value (`internal/verb/artifacts.go:189-192`:
   `f.what`, `bounded(f.value)`, the glyph). The alternative costs matching
   #208 exactly at the cost of the token-echo convention this door's own
   tests already pin, and is reversible.

## Forks for the owner

**None.** Every branch this drafting pass opened was closed by evidence rather
than left as a question, and each is recorded above where it was answered:

- The `import` route is **not** a fork. It is the owner's ruling of
  2026-08-13, recorded in #36's closing note and in §6.2's landed text, and it
  is restated as residue under "What this change does NOT do" rather than
  re-put to the owner.
- The glyph **set** is not a fork. §4's "and no others"
  (`docs/v0-spec.md:1450-1451`), §11.1's "Exactly those two glyphs"
  (`:3351-3352`) and `EscapeMarkdown`'s implementation
  (`internal/textrules/textrules.go:275-288`) agree, and a wider door would
  refuse values the sink already renders safely.
- The **flow** is not a fork. §4 as landed names `link` alone, so no spec rule
  exists for this door to contradict; making the dictionary doors refuse is
  therefore the amendment flow under non-negotiable 1, as #36 and #208 both
  were.

What remains for the owner is the ratification of this amendment itself: it
adds a refusal, which is irreversible for the user it refuses.

## Evidence anchor

Measured **2026-08-30** (`date -u` → `2026-08-30T03:44:32Z`) at commit
**`82df090`** with a working tree carrying two bookkeeping-only tracker
modifications (`git status --porcelain` → ` M .selftracked/dump.sql`, ` M
STATE.md`) and one untracked sibling proposal directory
(`the-payload-grows-with-the-active-epics-by-design`). **The repository moved
under this drafting pass and every citation was re-checked, not carried
forward**: at `2026-08-30T03:54:31Z` a concurrent bookkeeping commit
(`6f476ef`, "pile 8 opened") took HEAD past `82df090` and committed exactly
those two tracker files, and two further sibling proposal directories appeared
untracked (`an-html-comment-is-data-to-the-reader`,
`the-hook-copies-are-gated`). Re-derived at `6f476ef`: the dump is
**byte-identical** (`git hash-object .selftracked/dump.sql` → the same
`8564c1114213`), all four tracker counts below are unchanged, and the three
documents' revision lines and every line anchor cited in this proposal still
read what they read at `82df090`. Every command below is
read-only against this repository. **No `selftracked` write verb was run
against this repository's tracker; no `sqlite3` was run against its database;
no `git` mutation was made; nothing outside this proposal's own directory was
created or edited.** The live reproduction ran on a throwaway tracker created
under a non-empty `$TMPDIR`, the target path asserted non-empty and equal to
`$PWD` **before** any write, and removed afterwards by `rm -rf` of that one
directory and nothing else; the binary it drove was built into a scratch
directory outside this repository.

Revisions at drafting: `docs/v0-spec.md:13` "Status: **DRAFT, revision 3.116 —
for owner review.**"; `docs/v0-test-design.md:3` "Revision 64, 2026-08-30.";
`docs/v0-entity-state-reference.md:3` "Revision 40, 2026-08-30.". The spec
history's closing line is `docs/v0-spec.md:1155` ("(rev 3.116) → this
revision."), the entry above it at `:1148-1155`.

Spec anchors: §4 opens at `docs/v0-spec.md:1423` ("## 4. Identifiers and
reference grammar"); its identifier-bound paragraph begins at `:1444`
("**Every identifier is bounded.**") and the glyph sentence spans
`:1447-1453`. §6.2's `link` row is `:2190` and its `paths` row is `:2195`
(both single-cell table rows). §11 opens at `:3228`, §11.1 at `:3230`; the
escape's scope sentence is at `:3351-3352` and the cross-reference to be
extended at `:3359-3364`. §6.1's exit-code-class sentence is `:1967` ("a
verb-body refusal exits **1** whatever JSON `code` token it carries").

The door, verbatim (`internal/verb/dict.go:80-114`) — `classScope`, with no
glyph predicate anywhere in it:

    func classScope(tok string) (string, string, error) {
        if err := validateText(classScopeArg, tok); err != nil {
            return "", "", err
        }
        class, scope, scoped := strings.Cut(tok, "@")
        if class == "" || strings.Contains(class, ":") {
            return "", "", refuse("usage", "%q is not %s", bounded(tok), classScopeArg)
        }
        // Runs before the scope branches, so `epic@back` is refused as the
        // reserved class rather than as a scope defect.
        if err := reservedClass(class, tok); err != nil {
            return "", "", err
        }
        if scoped && scope == "" { … }
        if strings.Contains(scope, ":") { … }
        if !textrules.InBounds(class, textrules.ClassMax) { … }
        if !textrules.InBounds(scope, textrules.ScopeMax) { … }
        return class, scope, nil
    }

Its two callers, each parsing the positional through it and nowhere else
(`grep -n "classScope(pos\[0\])" internal/verb/dict.go`):

    internal/verb/dict.go:271:  class, scope, err := classScope(pos[0])   # in pathsSet, :270
    internal/verb/dict.go:465:  class, scope, err := classScope(pos[0])   # in pathsMove, :464

`reservedClass` is `internal/verb/dict.go:120-135`; `dictToken`, the exact
string written to `events.entity`, is `:143-148`.

The artifact door's constant and helper, the reuse source
(`internal/verb/artifacts.go:160-195`): `const artifactRefusedGlyphs = "<&"`
at `:165`, and the per-field loop refusing with
`refuse("usage", "the %s %q contains %q; §4 refuses < and & in an artifact
class, scope and relpath", f.what, bounded(f.value), string(f.value[i]))` at
`:189-192`. `fieldClass`/`fieldScope` are package constants at `:32-33`,
already reused cross-file at `internal/verb/import_insert.go:253-254`. The
constant's name has exactly three occurrences in the tree — `grep -rn
"artifactRefusedGlyphs" internal/ cmd/ test/` returns
`internal/verb/artifacts.go:160`, `:165` and `:189`, none in a `_test.go`.

The sink, verbatim (`internal/textrules/textrules.go:275-288`): `if
!strings.ContainsAny(s, "<&") { return s }`, then a rune walk writing `\\`
before `<` and `&` and nothing else.

`import`'s path-row door, verbatim (`internal/verb/import_insert.go:245-263`):
`validatePathIdentifiers` walks `{fieldClass, p.Class, textrules.ClassMax}`
and `{fieldScope, p.Scope, textrules.ScopeMax}` and refuses only on
`!textrules.InBounds(f.value, f.max)` — the bound and nothing else.

Existing tests, read at drafting:
`TestClassScopeRefusesTheShapesAReferenceRefuses`
(`internal/verb/dict_token_test.go:35-77`, its literal at `:42-56`, the
token-echo assertion at `:72-74`);
`TestBothPathsDoorsRefuseTheReservedClasses` (`:87-115`, its control at
`:109-114`); `eventDetails` (`:213-236`). `internal/verb/text_bounds_test.go`'s
`paths set` bound cases at `:84-90` with the filler `over(limit) =
strings.Repeat("q", limit+1)` at `:34` — no glyph, so those cases are
order-independent of this change.

The lint constraint, measured read-only against the checkout with a scratch
config enabling `cyclop` alone at `max-complexity: 5`:

    internal/verb/dict.go:80:1: calculated cyclomatic complexity for function
    classScope is 10, max is 5 (cyclop)

`cyclop`'s effective ceiling here is its default 10 and production code carries
every linter (`.golangci.yml:6-7`, `default: all`; the `_test.go` exclusion
list at `:57-64` names `cyclop` at `:61` but reaches `_test.go` files alone).

Test-design anchors: `TC-PATH-56`–`TC-PATH-59` at
`docs/v0-test-design.md:2426-2429` (#36's rows), `TC-PATH-60` at `:2430`
(unrelated, #198), which is the highest `TC-PATH` id — `grep -o
"TC-PATH-[0-9]*" docs/v0-test-design.md | sort -t- -k3 -n | tail -1` →
`TC-PATH-60`. `TC-ART-49`, the sibling shape, is at `:2280`. §13's totals are
at `:4157-4158` ("**1788 cases** across 28 section prefixes — `contract` 1564,
`char` 176, `regression` 48") and the `TC-PATH` prefix row reads **60** at
`:4170`. Revision 64's paragraph is at `:1001`.

Entity-reference anchors: E-PATH is §6.3, its item 3 "Attributes &
constraints" at `docs/v0-entity-state-reference.md:2589-2622`, #36's
class/scope clause at `:2611-2618`, the `import` sentence at `:2618-2622`, the
Invariants item at `:2623-2632`. E-ART's glyph clause — #208's placement
precedent, whose own text states the Attributes-not-Invariants reason — is at
`:2393-2409`, and revision 30's paragraph recording that placement at
`:483-493`. Revision 40's paragraph is at `:686`.

Tracker measurements, anchor `git hash-object .selftracked/dump.sql` →
**`8564c1114213`** — the working-tree dump at `82df090`, and, byte-identical,
the tracked dump at `6f476ef` once the bookkeeping commit landed it:

    $ grep -c '^INSERT INTO path_dictionary' .selftracked/dump.sql
    5
    $ grep '^INSERT INTO path_dictionary' .selftracked/dump.sql | grep -c '[<&]'
    0
    $ grep -c '^INSERT INTO events' .selftracked/dump.sql
    941
    $ grep '^INSERT INTO events' .selftracked/dump.sql | grep -c "'paths'"
    0

The five classes are `adr`, `report`, `research`, `run`, `workdir`, every one
at the default scope and every one an `init` seed row.

Tracker records, read through read verbs only: `selftracked show '#212'
--json` → status OPEN, note "Triaged on creation: sibling of #208 on the
dictionary door; lands after #36."; `selftracked show '#36' --json` → status
DONE, note carrying "classScope refuses class epic and any #-prefixed class
with usage at both paths set and paths move (reservedClass helper);
TC-PATH-56..59; E-PATH item 3 clause." and "Accepted, not done: import stays
ungated for path rows (owner ruling 2026-08-13); no verify rule for a
pre-existing unnameable row (none exists on this instance)."

The live reproduction, on the throwaway tracker only: `paths set 'a<b'`,
`paths set 'a&b'`, `paths set 'x@s<c'`, `paths set 'y@s&c'` and `paths move
'a<b' moved/dir` each exit **0**; `paths ls --json` returns all four rows with
the glyphs stored raw; the throwaway's own dump carries five `paths` events
whose `entity` is the token verbatim; `selftracked state` then renders every
one escaped (`a\<b`, `a\&b`, `x@s\<c`, `y@s\&c`). `selftracked verify` on that
throwaway reported four R2 violations — the four roots did not exist on disk,
which is R2 doing its job about the ROOT and says nothing about the glyphs —
plus the two R11 hook advisories a scratch clone always carries. The directory
was then removed.

No amendment for this exists yet. `ls openspec/changes | wc -l` reported
**127** directories before this drafting pass wrote anything and **130** at
the end of it — the count is rising under a live batch and the difference is
this proposal's own directory plus concurrent siblings, not anything on this
subject; `ls openspec/changes | grep -i 'glyph\|dictionary'` returns exactly
three names, this one and the two landed precedents. The only other name
matching `glyph|dictionary-door` is
`the-link-door-refuses-the-glyphs-the-projection-escapes` — the artifact half,
not this one. The sibling on the same function is
`the-dictionary-refuses-a-class-no-reference-can-address`.

Files read in full or in part at drafting:
`openspec/changes/the-link-door-refuses-the-glyphs-the-projection-escapes/proposal.md`
(whole file — the format template, the Fork-1 source and the placement
precedents);
`openspec/changes/the-dictionary-refuses-a-class-no-reference-can-address/proposal.md`
(whole file — the same door, the closer code template, and the `cyclop`
datum in its addendum); `internal/verb/dict.go` (`:1-160`);
`internal/verb/artifacts.go` (`:140-215`, plus `:29-33` for the field
constants); `internal/verb/import_insert.go` (`:243-266`);
`internal/verb/dict_token_test.go` (whole file);
`internal/verb/text_bounds_test.go` (`:34`, `:78-110`);
`internal/textrules/textrules.go` (`:275-289`); `docs/v0-spec.md` (`:13`,
`:1148-1156`, `:1423`, `:1444-1454`, `:1967`, `:2190`, `:2195`,
`:3346-3372`); `docs/v0-test-design.md` (`:3`, `:1001-1015`, `:2280`,
`:2426-2430`, `:4155-4175`); `docs/v0-entity-state-reference.md` (`:3`,
`:482-493`, `:686-702`, `:2393-2412`, `:2585-2632`); `.golangci.yml` (`:1-20`,
`:55-70`).

## Verification

The commands whose exit 0 closes the story, in order:

1. `go test ./internal/verb/` — exit 0. The four new shape rows, the ceiling
   control `a>b`, the eight-leg two-door matrix with its no-row/no-event
   assertions, and — **unchanged and unedited** — #36's reserved-class table
   rows and door test, the bound oracle's `paths set` cases, and #208's two
   artifact glyph test files. Run it once with the tests added and the guard
   **not** yet landed: the new cases must fail (test obligation 11).
2. `go tool golangci-lint run ./internal/verb/...` — exit 0, **0 issues**.
   This is the leg that proves the placement: `classScope` must still measure
   10, not 11. A `cyclop` finding on `classScope` means a second `if` was
   added there and "What changes" §6 was not followed.
3. `go test ./internal/state/ ./internal/textrules/` — exit 0. Neither package
   changed; this is the assertion that neither did.
4. `go test ./internal/ref/` — exit 0, unchanged, for the same reason.
5. The live repro from "Why", re-run on a **throwaway** tracker under a
   non-empty `$TMPDIR` and never on this repository's: `paths set 'a<b' ROOT`,
   `paths set 'a&b' ROOT`, `paths set 'x@s<c' ROOT`, `paths set 'y@s&c' ROOT`
   and `paths move 'a<b' NEWROOT` now each **refuse**, exit 1, code `usage`,
   the message echoing the token and naming `class` or `scope`; `paths set
   'a>b' ROOT` still exits 0, and so does an ordinary kebab class. The applier
   records the messages verbatim in the addendum and deletes the throwaway.
6. `selftracked verify` — exit 0 on this repository's tracker, unchanged (the
   rule refuses none of its five rows); `make gates` does not run it.
7. `make gates` — exit 0. The gate of record, not run at drafting, this
   proposal being read-only outside its own directory. If a leg is red for a
   reason unrelated to this diff, the applier records the exact leg and its
   cause rather than reporting a green run.
8. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt` —
   exit 0, its recomputed §13 counts quoted and compared with the pre-edit
   ones: `TC-PATH` rises by exactly the number of rows added (one, on the
   recommended branch of unpinned choice 5) and no other prefix moves for this
   amendment's reason.
9. `./scripts/check-doc-links.sh` — exit 0. Three tracked documents change and
   the new text cites sections and an amendment slug.
10. `grep -o "TC-PATH-[0-9]*" docs/v0-test-design.md | sort -t- -k3 -n | tail
    -1` **before** writing the row — this is the id re-derivation, and its
    output, not `TC-PATH-61`, is what the applier uses.
11. `grep -n "refuses < and & in a dictionary class and scope"
    internal/verb/dict.go` and `grep -c "TC-PATH-61" docs/v0-test-design.md`
    (with the re-derived id) — the guard's message and the row are present,
    exactly once each.
12. `git diff --stat` at application time names exactly six paths —
    `internal/verb/dict.go`, `internal/verb/artifacts.go`,
    `internal/verb/dict_token_test.go`, `docs/v0-spec.md`,
    `docs/v0-test-design.md`, `docs/v0-entity-state-reference.md` — and the
    `artifacts.go` hunk touches only the constant's name and doc comment. A
    hunk anywhere else in `artifacts.go` is a reason to stop.
13. `git diff --check` — exit 0 for whitespace.

Tracker evidence a fresh-context reviewer will look for: task **#212** moved
to its terminal status with a `status_note` naming this amendment and the
applying commit, and recording that the `import` half stays ungated by the
owner's 2026-08-13 ruling rather than by omission; a worklog row whose `gate`
field carries the exit-0 results of 1, 2, 3, 4, 6, 7, 8 and 9 above and whose
`review` field records the fresh-context re-run of 5; and the three documents'
revision lines (`docs/v0-spec.md:13`, `docs/v0-test-design.md:3`,
`docs/v0-entity-state-reference.md:3`) each reading one revision higher than
the number that stood when the applier began, with the matching revision
entries present.

## Application addendum (2026-08-30)

Proposal commit `4837d34`; applying commit `7293a7d` — 6 files, 222
insertions, 26 deletions (`git show --stat 7293a7d`): `docs/v0-spec.md`,
`docs/v0-test-design.md`, `docs/v0-entity-state-reference.md`,
`internal/verb/dict.go`, `internal/verb/artifacts.go`,
`internal/verb/dict_token_test.go`. Bookkeeping `64affde` (#212 DONE).

**Landed shape.** Spec revision 3.119 → **3.120** (`docs/v0-spec.md:13`,
history entry at `:1223`). Test-design revision 67 → **68**
(`docs/v0-test-design.md:3`, `TC-PATH-61`). Entity-reference revision 42 →
**43** (`docs/v0-entity-state-reference.md:3`). §4's door clause lands at
`docs/v0-spec.md:1543`; §6.2's `paths` row clause inside the single-cell row
at `:2296`; §11.1's cross-reference at `:3461`; E-PATH's sentence at
`docs/v0-entity-state-reference.md:2679`. `refusedClassScope` lands at
`internal/verb/dict.go:123`; the shared `refusedGlyphs` constant at
`internal/verb/artifacts.go:165`, read from `dict.go:134` and
`artifacts.go:192`. `reservedClass` is byte-identical: `git show 7293a7d --
internal/verb/dict.go | grep -c reservedClass` → 3 (one removed call site,
one identical call site now inside `refusedClassScope`, one unchanged
doc-comment context line) — the function's own body carries no diff hunk.

**Three disclosed deviations of letter.** (1) §13's count cells
(`docs/v0-test-design.md:4275` and the `TC-PATH` row) were edited by hand to
the values the checker prints — the script verifies, it does not write. (2)
The five new rows in `TestClassScopeRefusesTheShapesAReferenceRefuses`'s
literal (`internal/verb/dict_token_test.go:47-53`) keep the table's
refused-then-accepted grouping rather than landing as one undifferentiated
block: the four `true` glyph rows join the end of the existing `true`
cluster, and the `a>b` control opens the existing `false` cluster, matching
the convention the pre-existing rows already use. (3) `TC-PATH-61` appears
twice in the test-design document — once as its own row (`:2525`) and once
named in revision 68's paragraph (`:1106`) — as revision 67's paragraph does
for its own rows.

**Verifier's results (nine criteria, all PASS).** `go test ./internal/verb/`;
`golangci-lint` 0 issues (`classScope` still measures at cyclop's ceiling,
no new branch); `go test ./internal/state/ ./internal/textrules/`; `go test
./internal/ref/`; the live throwaway transcript, re-run this session on a
fresh `mktemp` instance — all four glyph tokens and the `move` refuse at exit
1 naming the half and echoing the token, `a>b` accepted at exit 0 and
rendered unescaped in `STATE.md` ("a>b", no backslash); `selftracked verify`
unchanged; `make gates` exit 0 (re-run this session); `check-test-design.py`;
`check-doc-links.sh`.

**Re-run this session.** `python3 scripts/check-test-design.py --manifest
test/expected-fail.txt` → "OK: 1808 cases, 28 prefixes", `TC-PATH: 61`, "by
class: char=176, contract=1584, regression=48", manifest OK. `make gates` →
exit 0, including `go test ./test/e2e` green.

**Evidence anchor.** Dump sha12 at bookkeeping `0b7c1b512d32` (`git
hash-object .selftracked/dump.sql | cut -c1-12`); date `2026-08-30` (`date
+%F`).
