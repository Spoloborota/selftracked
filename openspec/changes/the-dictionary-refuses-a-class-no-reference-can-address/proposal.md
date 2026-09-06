# Change: the dictionary refuses a class no reference can address

Target: `classScope` (`internal/verb/dict.go:66-95`), the one shape test
both writing doors of the path dictionary share — `pathsSet`
(`internal/verb/dict.go:230-234`) and `pathsMove`
(`internal/verb/dict.go:424-428`) each call it on their CLASS[@SCOPE]
positional — which gains **two refusal branches** for the two class
spellings §4's reference grammar reserves; its pinning table
(`internal/verb/dict_token_test.go:27-64`) gains the matching cases; one
sentence of §6.2's `paths` cell (`docs/v0-spec.md:1817`) states the
reservation; four rows join the E-PATH block of
`docs/v0-test-design.md` (after `TC-PATH-55`, `:1991`); and §6.3's E-PATH
card (`docs/v0-entity-state-reference.md:2268-2285`) records the class
constraint it does not yet carry.

Revision bumps: the next free number at application time in each of the
three documents; the applier assigns them. At drafting the spec is
**3.101** (`docs/v0-spec.md:13`, "Status: **DRAFT, revision 3.101 — for
owner review.**"; the history's last entry ends "(rev 3.101) → this
revision." at `:815`), the test-case design is **45** as committed at
`HEAD` (`git show HEAD:docs/v0-test-design.md`, line 3) and **46** in the
working tree, an uncommitted `#197` rendering fix being in flight (see
"Choices this ruling does not pin", 4), and the entity & state reference
is **27** (`docs/v0-entity-state-reference.md:3`).

Code at application time: **two new `refuse("usage", …)` branches and no
new refusal token.** Every existing branch of the same function already
carries `usage` — the empty-or-colon class (`dict.go:71-73`), the
empty-but-present scope (`:74-77`), the colon in the scope (`:78-82`) and
the two §4 bounds (`:86-89`, `:90-93`) — and the two new branches are
more of the same class of refusal, at the same door, with the same code.

This is a behaviour change at a write door, so it travels the amendment
flow rather than a hardening commit: non-negotiable 1 requires the
proposal before the deviating code, and the informal landing of task
**#118** — the direct ancestor, which extended this same function inside
batch commit `06ebeca` with no proposal — is history rather than the
norm. Every comparable amendment since (`paths-set-does-not-create-the-root`,
`a-closed-vocabulary-value-is-a-verb-refusal`,
`the-projection-escapes-the-reference-it-prints`) went through
`openspec/changes/`, and so does this one.

## Why

### The door states the invariant it does not meet

`classScope`'s own doc comment says what the function is for
(`internal/verb/dict.go:52-54`):

> The shape test refuses exactly what the §4 artifact parser refuses of
> the same token (internal/ref's `parseArtifact`), and for the same
> reason: this door WRITES the rows that parser must later address (task
> #118).

The function does not do that. Read now at `internal/verb/dict.go:66-95`,
it refuses an empty class, a `:` in the class, an empty-but-present
scope, a `:` in the scope, and an over-length class or scope — and
nothing else. Two spellings the §4 grammar reserves reach the table
unopposed.

### What `internal/ref` reserves, read from the parser

- **`epic`.** `Parse` (`internal/ref/ref.go:81-96`) cuts the token at the
  first `:` and diverts `head == "epic"` to `parseEpicOrStory`
  (`:92-94`) **before** `parseArtifact` is ever called, so no
  `epic:RELPATH` can name an artifact. The scoped spelling is refused one
  level down, in terms: `parseArtifact` returns `"%q — epic takes no
  scope"` for `class == "epic"` (`:144-146`). Both halves of the class are
  taken by the epic reference.
- **A leading `#`.** `parseTask` runs first (`:85-87`) and claims **every**
  token beginning with `#`: a `#`-prefixed token that is not `#<digits>`
  is refused there as `"%q is not #NN"` with `matched = true`
  (`:122-134`), so it never reaches the colon grammar at all. A row whose
  class starts with `#` therefore has no reference form of any kind.

### Both doors accept both spellings today, and the rows are permanent

Measured on a throwaway tracker built from `HEAD` (`d39f4a7`), initialised
under a scratch directory and removed afterwards — never against this
repository's own `.selftracked/`:

```
$ selftracked paths set epic somewhere/x --json
warning: epic root "somewhere/x" does not exist (R2 reports it until it does)
{"action":"set","root":"somewhere/x","token":"epic"}
exit=0
$ selftracked paths set '#foo' somewhere/y --json
{"action":"set","root":"somewhere/y","token":"#foo"}
exit=0
$ selftracked paths set 'epic@back' somewhere/q --json
{"action":"set","root":"somewhere/q","token":"epic@back"}
exit=0
$ selftracked paths set '#12' somewhere/r --json
{"action":"set","root":"somewhere/r","token":"#12"}
exit=0
$ selftracked paths move epic other/z --json
note: files stayed at somewhere/x; re-run with --with-files or move them yourself
{"action":"move","from":"somewhere/x","to":"other/z","token":"epic","with_files":false}
exit=0
```

`paths move` is the second door and takes the same token through the same
call, so the gap is not `paths set`'s alone. None of the four rows can be
named afterwards:

```
$ selftracked show 'epic:somewhere/x' --json
{"error":{"code":"usage","message":"invalid reference: \"epic:somewhere/x\" — story id must be S<number>"}}
$ selftracked show 'epic@back:somewhere/q' --json
{"error":{"code":"usage","message":"invalid reference: \"epic@back:somewhere/q\" — epic takes no scope"}}
$ selftracked show '#foo:somewhere/y' --json
{"error":{"code":"usage","message":"invalid reference: \"#foo:somewhere/y\" is not #NN"}}
$ selftracked show '#12:somewhere/r' --json
{"error":{"code":"usage","message":"invalid reference: \"#12:somewhere/r\" is not #NN"}}
```

Each refusal is the **grammar** speaking, not the store: the reference is
invalid, so no lookup is even attempted. The contrast that proves the
reservation is about these two spellings and not about unusual class names
in general is a numerically-spelled class, which parses fine and fails only
on the store:

```
$ selftracked paths set 12 num/root --json
{"action":"set","root":"num/root","token":"12"}
$ selftracked show '12:f.md' --json
{"error":{"code":"not-found","message":"no artifact 12:f.md"}}
```

`not-found`, not `invalid reference` — class `12` is addressable and stays
lawful.

The rows are then permanent and green. `path_dictionary` carries a
no-delete trigger and no verb rewrites a class or a scope (`paths set`'s
upsert re-roots the row it matches on `(class, scope)`; §5.2,
`docs/v0-spec.md:1131-1139`), and once the roots exist `verify` is clean:

```
$ mkdir -p somewhere/y somewhere/q somewhere/r other/z && selftracked verify --json
{"fast":false,"red":[],"advisory":[ … R11 hook advisories only … ]}
exit=0
```

Four unaddressable rows, zero red. Nothing downstream ever reports them,
because no rule asks the question — which is why the gate has to be the
door.

### This instance has no such row, so nothing has to be migrated

As of dump `58e155445752` (`git hash-object .selftracked/dump.sql`), the
tracked dump carries **five** `path_dictionary` rows —
`adr`, `report`, `research`, `run`, `workdir`
(`.selftracked/dump.sql:329-333`) — and **none** is `epic` or
`#`-prefixed. The defect is a live enforcement gap on this instance and a
data problem only on an adopter's, so this amendment closes the door and
proposes **no migration and no new `verify` rule**.

## What changes

### 1. `classScope` gains two branches

Inserted immediately after the existing empty-or-colon class branch
(`internal/verb/dict.go:71-73`) and **before** the scope branches, so the
class's own reservation is named ahead of any complaint about the scope —
which is what makes `epic@back` refuse as the reserved class rather than
as a scope problem:

```go
if class == "epic" {
	return "", "", refuse("usage",
		"%q names the reserved class \"epic\"; §4 reads epic:SLUG as the epic "+
			"reference, so no epic[@scope]:relpath would name the row", bounded(tok))
}
if strings.HasPrefix(class, "#") {
	return "", "", refuse("usage",
		"%q has a class starting with '#'; §4 reads a leading '#' as a task id, "+
			"so no #class:relpath would name the row", bounded(tok))
}
```

Both follow the shape of the sibling branch immediately below them — the
colon-in-scope refusal at `:78-82`, whose message likewise ends "so no
`class@scope:relpath` would name the row" — and both echo the token
through `bounded(tok)`, which the pinning test asserts
(`internal/verb/dict_token_test.go:59-61`: "the refusal must echo the
token it read"). **No new refusal token**: `usage`, as every other branch
of this function already carries.

The doc comment's bullet list (`internal/verb/dict.go:56-65`), which
enumerates the shapes the function came to refuse and why, gains the two
new bullets in the same voice.

### 2. The pinning table gains the cases

`TestClassScopeRefusesTheShapesAReferenceRefuses`
(`internal/verb/dict_token_test.go:27-64`) is the table this belongs in —
it exists to assert exactly the property this amendment restores. Four
refusing cases and one accepting case are added to its literal:

```go
{"the reserved class epic", "epic", true},
{"the reserved class epic, scoped", "epic@back", true},
{"a class starting with #", "#foo", true},
{"a #-prefixed class that is task-shaped", "#12", true},
{"a numeric class, which the grammar admits", "12", false},
```

The last is the negative control: without it a branch written as "refuse
anything that looks odd" would pass, and class `12` is measured
addressable above.

### 3. §6.2's `paths` cell states the reservation

`docs/v0-spec.md:1817` is the `paths` row of the verb catalog. Its
existing ROOT sentence — "`set` and `move` (and `import`, the third door)
refuse a ROOT that is absolute, `..`-escaping, `.`, or contains a
backslash" — is the sentence the new one sits beside, because it is the
same shape of statement about the other column:

> The CLASS token is bounded the same way, at the same two verb doors:
> `set` and `move` refuse (exit 1, `usage`) a CLASS[@SCOPE] token §4's
> reference grammar could never name — an empty class, a `:` in either
> half, an empty-but-present scope, either half past its §4 rune bound,
> and the two **reserved class spellings**: `epic`, which §4 reads as the
> epic reference in both its scoped and unscoped forms, and any class
> beginning with `#`, which §4 reads as a task id (amendment
> `the-dictionary-refuses-a-class-no-reference-can-address`). The
> dictionary has no delete and no verb rewrites a class or a scope, so a
> row written under an unnameable token would be permanent and would
> never be reported: the door is the only place the check can sit. Unlike
> the ROOT bound, this gate is **the two verbs' alone** — `import` seats
> its path rows without it, the legacy-corpus compatibility edge accepted
> on 2026-08-13.

### 4. The spec revision-history entry

`docs/v0-spec.md:815` currently ends the history with "(rev 3.101) → this
revision."; the new entry is inserted in that place and the closing line
moves to the next free number. Proposed shape, matching the entry above it
(`:805-815`):

> (rev 3.101) → the dictionary refuses a class no reference can address:
> §6.2's `paths` cell stated the ROOT bound at every door and said nothing
> about the CLASS token, while `classScope` — the shape test `paths set`
> and `paths move` share — refused only the empty, colon-bearing and
> over-long spellings. Two spellings §4 reserves reached the table
> unopposed: `epic`, which the reference grammar reads as the epic
> reference before any artifact form is tried, and any class beginning
> with `#`, which it reads as a task id; a row written under either is
> permanent (no delete, no rewrite of a class or a scope) and green (no
> `verify` rule asks). Both are now refused at both verb doors, exit 1,
> code `usage` — **no new refusal token**, the sibling branches of the
> same function all carrying it — and the reservation is stated where the
> ROOT bound is stated. `import` is deliberately **not** routed through
> the gate, the legacy-corpus edge the owner accepted on 2026-08-13, and
> the cell says so. No migration and no new `verify` rule: this
> instance's dictionary carries no such row (five rows, as of dump
> `58e155445752`), and a corpus that has one keeps it. No rule moves
> partition, no severity changes, no schema change, no new verb, no new
> flag, no `--json` document changes
> (`the-dictionary-refuses-a-class-no-reference-can-address`, §4, §6.2;
> task **#36**, residue of the 2026-08-13 re-scope; the direct ancestor
> is task #118's dictionary-token batch, `06ebeca`)
> (rev 3.102) → this revision.

### 5. `docs/v0-test-design.md` — four E-PATH rows and the revision note

Added after `TC-PATH-55` (`:1991`), the highest existing id in the
document at both `HEAD` and in the working tree
(`grep -o "TC-PATH-[0-9]*" | sort -n | tail -1` → `TC-PATH-55`):

> | TC-PATH-56 | E-PATH / Creation, the reserved class `epic` | contract | unit | `paths set epic ROOT`, and again as `paths set epic@SCOPE ROOT` → exit 1 on each, JSON code `usage`, the message echoing the token and naming §4's epic reference as what claims the spelling — the scoped form refusing as the reserved CLASS and not as a scope defect, the class branch running before the scope branches | spec:§4, spec:§6.2, #36 |
> | TC-PATH-57 | E-PATH / Creation, a `#`-prefixed class | contract | unit | `paths set '#foo' ROOT`, and again with the task-shaped `'#12'` → exit 1 on each, code `usage`, the message echoing the token and naming §4's task id as what claims a leading `#`; the task-shaped spelling is refused for the same reason as the word-shaped one, `#NN` being no more nameable as a class than `#foo` | spec:§4, spec:§6.2, #36 |
> | TC-PATH-58 | `E-PATH / paths move CLASS[@SCOPE] NEWROOT`, the CLASS token | contract | unit | `paths move epic NEWROOT` and `paths move '#foo' NEWROOT` → refused identically to `paths set`: both writing verbs read the positional through the one `classScope` call, so the reservation sits at every write door and not only at the first one a reader thinks of — the shape `TC-PATH-42` asserts for the ROOT bound | spec:§4, spec:§6.2, #36 |
> | TC-PATH-59 | E-PATH / Creation, the classes the grammar admits | contract | unit | the negative control: `paths set 12 ROOT` (a numerically-spelled class, which `internal/ref` parses as an artifact class — `12:f.md` fails at the store with `not-found`, never at the grammar), a class merely containing a `#` away from the first rune, and an ordinary kebab class → accepted, exit 0, rows written; a reservation that refused these would be a shape rule the grammar does not have | spec:§4, spec:§6.2, #36 |

A "Revision N records …" paragraph is inserted where the last revision
paragraph ends and before "## 1. How to read this document", in the shape
its neighbours carry. It states: one amendment applied
(`the-dictionary-refuses-a-class-no-reference-can-address`, spec rev
3.102, task **#36**); **four rows are ADDED and none is rewritten or
reclassified** — `TC-PATH-56`–`TC-PATH-59` in §9's E-PATH block, three
refusal rows and one negative control; that `TC-PATH-40`–`TC-PATH-42`, the
§4-bound rows the new ones sit beside, are **not** touched, the bound and
the reservation being two different questions about the same token; and
that §13's counts are recomputed by the script, which also checks them.
At drafting §13 reads "**1721 cases** across 28 section prefixes"
with `TC-PATH` at **55** (`docs/v0-test-design.md:3669`, `:3682`, cited
at `HEAD` = `d39f4a7`, this file being under concurrent edit — see
"Choices this ruling does not pin", 4); after four added rows the
script's numbers are what stands, not this sentence.

### 6. `docs/v0-entity-state-reference.md` — the E-PATH card and the revision note

§6.3's item 3, "Attributes & constraints"
(`docs/v0-entity-state-reference.md:2268-2285`), documents the `root`
bound in full and states **no** constraint on `class` or `scope` beyond
the §4 rune bounds the spec carries — the card enumerates no accepted
class shapes today, so this is an addition, not a correction. One clause
is appended, in the voice of the `root` clause beside it:

> `class` and `scope`, **shaped at the two verb doors**: `paths set` and
> `paths move` refuse (exit 1, `usage`) a CLASS[@SCOPE] token §4's
> reference grammar could not name afterwards — an empty class, a `:` in
> either half, an empty-but-present scope, either half past its §4 bound,
> and the reserved class spellings `epic` (scoped or not) and any class
> beginning with `#` `spec:§4`, `spec:§6.2` (rev 3.102, amendment
> `the-dictionary-refuses-a-class-no-reference-can-address`; the earlier
> shapes landed with task **#118**). `import`, the third door, applies
> **none** of this gate — the legacy-corpus edge accepted on 2026-08-13 —
> so a corpus can still seat a row the verbs would refuse, and the
> no-delete trigger makes it permanent.

A "**Revision N** applies …" paragraph is inserted where revision 27's
paragraph ends (`:452`, "read against is now **revision 3.101**.") and
before "## Provenance grammar, section references, and contents"
(`:454`), in the shape revision 27's carries. It states: one amendment
applied (`the-dictionary-refuses-a-class-no-reference-can-address`, spec
rev 3.102, task #36) to **one** row this document already owns —
**E-PATH's item 3**, which gains the class/scope shape clause the card
never carried, including the stated `import` asymmetry; **no `SS-n`/`T-n`
id is added, removed or renumbered**, no §12 entry opens or closes, no
card, state or invariant moves, no state machine changes; and the
specification this document is read against is now **revision 3.102**.

## Test obligations

1. **The two branches land with their table cases, never before them.**
   `TestClassScopeRefusesTheShapesAReferenceRefuses` is the artifact that
   states this function's whole contract; a branch added without a case is
   a refusal nothing pins, and this is the exact table task #118 left
   behind for the purpose.
2. **The negative control is added in the same edit as the refusals.**
   `{"a numeric class, which the grammar admits", "12", false}` is what
   distinguishes the reservation from a general suspicion of odd class
   names; without it a stricter-than-specified branch passes the suite.
3. **`paths move` is asserted, not inferred.** Both verbs sharing one call
   (`dict.go:231`, `:425`) is why one fix closes two doors, and
   `TC-PATH-58` is the row that keeps that true if either caller is ever
   rewritten to parse its own positional.
4. **No row is rewritten.** `TC-PATH-40`–`TC-PATH-42` assert §4's rune
   bounds at these same doors and stay exactly as they are; a rewrite
   there would mean this amendment had changed a bound, which it does not.
5. **`python3 scripts/check-test-design.py --manifest
   test/expected-fail.txt` exits 0** after the test-design edit, with
   §13's recomputed counts quoted and compared with the pre-edit ones:
   the total and the `TC-PATH` prefix must each rise by exactly **four**,
   and no other prefix may move.
6. **The `#197` fix in flight is not carried along.** That change touches
   the same two files (`internal/verb/dict.go:381-388` and its comment at
   `:407-418`; `docs/v0-test-design.md`'s `TC-PATH-48` row) and is a
   separate landing; this amendment's diff must not contain it.

## What this change does NOT do

- **It does not gate `import`.** `insertPaths`
  (`internal/verb/import_insert.go`) seats `class` and `scope` with no
  shape test, and it keeps doing so: the owner accepted that on
  2026-08-13 as a legacy-corpus compatibility edge, and item (2) of task
  #36's own note records it as settled rather than open. What changes is
  only that the asymmetry is now **stated** — in §6.2's cell and in the
  E-PATH card — instead of being an unremarked difference between three
  doors.
- **It adds no `verify` rule.** No R-rule is proposed for existing rows
  whose class is reserved, and no rule moves partition or severity. A row
  that predates this amendment stays green, exactly as it is today.
- **It proposes no migration.** This instance has no such row (five rows,
  dump `58e155445752`, `.selftracked/dump.sql:329-333`), and the table
  has no delete: a corpus that already carries one keeps it, and the
  amendment neither removes it nor makes it red.
- **It does not touch the overlap warning.** `dict.go:381-388` and task
  **#197** are a separate change already in flight; this proposal reads
  that region only to confirm it does not collide with `classScope`
  (`:66-95`) and changes nothing in it.
- **It does not re-derive the full set of class spellings `internal/ref`
  cannot resolve.** Scope is exactly the two live gaps. See "Consequences
  accepted", 3.
- **It does not change `internal/ref`.** `Parse` (`ref.go:81-96`),
  `parseTask` (`:122-134`) and `parseArtifact` (`:136-148`) are the
  authority this door is being made to mirror; a change on that side
  would be a change to the reference grammar itself.
- **No schema change, no new verb, no new flag, no new refusal token, no
  `--json` document changes.** The two refusals carry `usage` and the
  existing `{"error":{"code":…,"message":…}}` envelope.

## Consequences accepted

1. **Two class spellings become permanently unwritable through the
   verbs.** After this lands, no caller can register a class named `epic`
   or one beginning with `#`, in any scope, with no escape hatch. That is
   the point — neither could ever be named again — but it is a real
   narrowing of the dictionary's key space, and a project that wanted a
   literal `epic` class must pick another word.
2. **The three doors stay asymmetric, now visibly.** `import` will seat
   what `paths set` refuses. Stating the asymmetry is strictly better than
   the silence it replaces, and strictly worse than closing it; closing it
   is the owner's call (fork 1), not this amendment's.
3. **The reservation is the two named spellings, not a derived
   intersection.** `internal/ref` also refuses tokens for reasons that
   never bear on a class: a token with no `:` at all is refused at
   `ref.go:89-91` (with the teaching suffix `prefixedForms` adds,
   `:110-116`) — but every artifact reference carries a `:`, so a bare
   class token is never the thing being parsed, which is why a
   numerically-spelled class parses fine and is measured lawful above. If
   the grammar later grows a form that claims another class spelling, this
   door will lag it again by exactly the width of that change. The
   mitigation is the doc comment's stated invariant and the pinning
   table's name, not a mechanism.
4. **A pre-existing row keeps its permanence.** On a corpus that already
   carries one, this amendment changes nothing at all: the row is still
   unaddressable, still undeletable, still green. The door closes for the
   future only.
5. **The message text hard-codes §4's reading.** Both new refusals explain
   *why* by quoting the grammar's behaviour ("§4 reads `epic:SLUG` as the
   epic reference"); if §4's dispatch order ever changes, the messages go
   stale in the same edit that would change the branches, which is the
   coupling the sibling colon-in-scope message already accepts.

## Choices this ruling does not pin

1. **Whether the `epic` refusal names a suggested alternative.** The
   proposed message says what claims the spelling, not what to use
   instead. Recommendation: no suggestion — the door cannot know what the
   caller meant, and `paths set` has no synonym to offer.
2. **Whether the branches sit before or after the §4 rune bounds.** As
   proposed they run early, immediately after the class-shape branch, so
   a 65-rune class beginning with `#` is refused as reserved rather than
   as over-long. Recommendation: keep it — the reserved spelling is the
   more specific fact, and no existing test pins the order of the two.
3. **Whether `dict_root_test.go:117`'s use of `classScope` needs a case.**
   That call exercises root validation and passes lawful tokens;
   recommendation: leave it, the token table being the one place the
   shape contract is stated.
4. **The order in which this and the `#197` fix land.** They touch the
   same two files without overlapping regions
   (`classScope`, `dict.go:66-95`, and the E-PATH rows after
   `TC-PATH-55`, versus `overlapWarning`, `:381-388`, and `TC-PATH-48`).
   Recommendation: land `#197` first, since it is already in the working
   tree and holds the test-design's revision number; whichever lands
   second re-reads the revision line rather than assuming it.
5. **Whether §4 itself gains the reservation instead of, or as well as,
   §6.2.** §4 (`docs/v0-spec.md:1061-1094`) states the grammar and the
   bounds and says nothing about reserved class spellings; the fact is
   derivable from its own table (`epic:SLUG` and `#NN` are listed forms).
   Recommendation: §6.2 alone, as this brief directs — the sentence is
   about what a **door refuses**, and §4 describes what a reference
   **means**; a second copy in §4 is a second place for it to go stale.

## Forks for the owner

1. **Does `import` get routed through the same gate, later?** Today it
   does not (`internal/verb/import_insert.go`'s `insertPaths` writes
   `class` and `scope` with no shape test), by the owner's own acceptance
   of 2026-08-13, and this amendment keeps that and states it. The
   consequence is concrete: after this lands, a corpus can still seat a
   row that the verbs refuse, permanently and green — the exact defect
   this amendment closes at the other two doors, reachable through the
   third. **Conservative branch, drafted here:** leave `import` ungated,
   state the asymmetry in §6.2 and in the E-PATH card, and file nothing.
   The alternative is a follow-up task to gate `import` too, which would
   break compatibility with existing legacy corpora that carry such a row
   — which is why it was accepted in the first place.
2. **Does an adopter's pre-existing unnameable row ever become
   visible?** No `verify` rule reports one, and this amendment proposes
   none (the brief directs against it, and the measured state of this
   instance — five rows, none reserved, dump `58e155445752` — means
   nothing here would change). But on an adopter's instance such a row is
   silent forever: undeletable, unaddressable, unreported. **Conservative
   branch, drafted here:** no new rule; the door closes for the future and
   the past stays as it is. The alternative is an advisory-severity
   integrity finding, which is a new rule in §7 and a separate amendment.
3. **Does task #36 close on this amendment, or stay open on its import
   half?** #36's note lists three residue items: (1) the two class
   spellings, closed here; (2) the `import` shape gate, recorded in the
   note itself as owner-accepted and not open work; (3) one §6.2 sentence
   stating the CLASS token gate's reach, written here — including the
   sentence that `import` is outside it, which is the honest form of (3)
   given (2). **Conservative branch, drafted here:** #36 closes on this
   landing, its closing note recording that the import half was accepted
   on 2026-08-13 rather than done. The alternative is to leave #36 open as
   the carrier of fork 1, which keeps an OPEN task whose only remaining
   content is a decision already taken.

## Evidence anchor

Every probe below was run on **2026-08-29** against a **throwaway
tracker** — `selftracked init` in a scratch directory outside this
repository, driven by a binary built from `HEAD` (`d39f4a7`), removed
afterwards. It was never run against this repository's own
`.selftracked/`.

| # | Command | `code` | Exit | What it proves |
|---|---|---|---|---|
| 1 | `paths set epic somewhere/x --json` | — | 0 | the door accepts the reserved class |
| 2 | `paths set 'epic@back' somewhere/q --json` | — | 0 | and its scoped spelling |
| 3 | `paths set '#foo' somewhere/y --json` | — | 0 | and a `#`-prefixed class |
| 4 | `paths set '#12' somewhere/r --json` | — | 0 | and a task-shaped one |
| 5 | `paths move epic other/z --json` | — | 0 | the **second** door accepts it too — one `classScope` call, two verbs |
| 6 | `show 'epic:somewhere/x' --json` | `usage` | 1 | the row cannot be named: `Parse` diverts `epic` to the epic/story grammar |
| 7 | `show 'epic@back:somewhere/q' --json` | `usage` | 1 | "epic takes no scope" — `parseArtifact`'s explicit reservation |
| 8 | `show '#foo:somewhere/y' --json` | `usage` | 1 | "is not #NN" — `parseTask` claims every `#` token |
| 9 | `show '#12:somewhere/r' --json` | `usage` | 1 | task-shaped is no better: the whole token must be `#<digits>` |
| 10 | `paths set 12 num/root --json`, then `show '12:f.md' --json` | `not-found` | 0 / 1 | the **control**: a numeric class parses as an artifact class and fails only at the store, so the reservation is these two spellings and not odd class names in general |
| 11 | `mkdir -p <the four roots> && verify --json` | — | 0 | `"red":[]` with four unaddressable rows registered: nothing downstream reports them |

Transcripts of 1–5, 6–9 and 10 are quoted inline in **Why**; 11's payload
carries only R11 hook advisories, the throwaway repository having no
installed hooks.

Code, read at drafting rather than cited from a report:
`internal/verb/dict.go:30` (`classScopeArg`), `:38-65` (the doc comment,
whose invariant sentence is `:52-54`), `:66-95` (`classScope`),
`:230-234` (`pathsSet`), `:424-428` (`pathsMove`);
`internal/verb/dict_token_test.go:27-64`;
`internal/ref/ref.go:81-96`, `:110-116`, `:122-134`, `:136-148`.

Documents, read at drafting: `docs/v0-spec.md:13`, `:805-815`,
`:1061-1094`, `:1131-1170`, `:1817`;
`docs/v0-test-design.md:3`, `:1976-1991`, `:3662-3684` — **every
`docs/v0-test-design.md` line number in this proposal is cited at
`HEAD` (`d39f4a7`)**, that file being edited concurrently by the `#197`
change, which shifts its later lines by six;
`docs/v0-entity-state-reference.md:3`, `:437-452`, `:2261-2300`.

Repository state: `HEAD` = `d39f4a7`; dump `58e155445752`
(`git hash-object .selftracked/dump.sql`); `path_dictionary` rows
`.selftracked/dump.sql:329-333`; task **#36** OPEN
(`selftracked show '#36' --json`). The working tree at drafting carries
the uncommitted `#197` change in `internal/verb/dict.go`,
`docs/v0-test-design.md` and one e2e fixture (`git status --porcelain`);
all citations above to those two files are to the region this amendment
touches, which that change does not.

## Verification

The commands whose exit 0 closes the story, in order:

1. `go test ./internal/verb/` — exit 0, with
   `TestClassScopeRefusesTheShapesAReferenceRefuses` running its five new
   cases. Run it once **before** the branches land with the cases already
   added: four must fail. A suite that is green before the fix is a suite
   that is not testing it.
2. The two live repros, re-run against the applying binary on a throwaway
   tracker, now **refused**: `paths set epic ROOT` and `paths set '#foo'
   ROOT` each exit **1** with JSON code `usage` and a message echoing the
   token; `paths move` to either token likewise; and `paths set 12 ROOT`
   still exits **0**, the control.
3. `python3 scripts/check-test-design.py --manifest
   test/expected-fail.txt` — exit 0, its recomputed §13 counts quoted and
   compared with the pre-edit ones: total and `TC-PATH` each **+4**, every
   other prefix unmoved.
4. `./scripts/check-doc-links.sh` — exit 0. Three tracked documents
   change and the new text cites sections and an amendment slug.
5. `make gates` — exit 0. This is the gate of record and is **not** run at
   drafting, this proposal being read-only outside its own directory. If a
   leg is red for a reason unrelated to this diff, the applier records the
   exact leg and its cause rather than reporting a green run.
6. `git diff --stat` at application time names exactly five paths —
   `internal/verb/dict.go`, `internal/verb/dict_token_test.go`,
   `docs/v0-spec.md`, `docs/v0-test-design.md`,
   `docs/v0-entity-state-reference.md` — and the `dict.go` hunk touches
   only `classScope` and its doc comment. A hunk in `overlapWarning` means
   the `#197` change has been carried along and is a reason to stop.
7. `grep -n "reserved class" docs/v0-spec.md` and
   `grep -c "TC-PATH-5[6-9]" docs/v0-test-design.md` — the §6.2 sentence
   is present and the four rows are there, exactly once each.

Tracker evidence a fresh-context reviewer will look for: task **#36**
moved to its terminal status with a `status_note` naming this amendment
and the applying commit, and recording that the `import` half was
owner-accepted on 2026-08-13 rather than implemented (or the fork-3
alternative, if the owner rules otherwise); a worklog row whose `gate`
field carries the exit-0 results of 1–5 above and whose `review` field
records the fresh-context re-run of 2; and the three documents' revision
lines (`docs/v0-spec.md:13`,
`docs/v0-test-design.md:3`, `docs/v0-entity-state-reference.md:3`) each
reading one revision higher than the number that stood when the applier
began, with the matching history entries.

## Application addendum (2026-08-29)

Recorded at application time, when the proposal's wording met the live
documents. Proposal commit `995a1d5`; applying commit `35cd35b`, whose
file list is `docs/v0-entity-state-reference.md`, `docs/v0-spec.md`,
`docs/v0-test-design.md`, `internal/verb/dict.go` and
`internal/verb/dict_token_test.go` — five files, 169 insertions, 10
deletions (`git show --stat 35cd35b`). The line citations below are the
**landed** ones, re-derived from the committed files rather than trusted
from drafting.

1. **The guard landed as drafted, `reservedClass`**
   (`internal/verb/dict.go:120-135`), called from `classScope`
   (`:90-92`) between the empty/colon shape test (`:85-87`) and the
   scope-emptiness test (`:93-96`) — the doc comment's own ordering
   sentence (`internal/verb/dict.go:88-89`) states why: `epic@back` must
   refuse as the reserved class and not as a scope defect. `classScope`
   is the one call both `paths set` and `paths move` route their
   positional through, so the reservation sits at both writing doors from
   a single call site, as the proposal's Evidence anchor row 5 required.
2. **Two lint-driven deviations from a literal reading of the draft,
   both reproduced against a throwaway copy of the landed tree for this
   addendum.** First, `reservedClass` had to stay its own function rather
   than fold into `classScope`: inlining its two branches back into
   `classScope` raises that function's `cyclop` score to 11 against the
   linter's default ceiling of 10 (`internal/verb/dict.go:80:1:
   calculated cyclomatic complexity for function classScope is 11, max is
   10 (cyclop)`), and production code carries every linter at
   `.golangci.yml:7-8`, `:57-63`'s test-only exclusion not reaching
   `dict.go`. Second, the two reserved spellings landed as named
   constants — `epicRefHead = jsonEpicKey` and `taskIDPrefix = "#"`
   (`internal/verb/dict.go:35-36`), with the doc comment explaining the
   alias (`:31-34`) — because writing the bare literal `"epic"` at its
   `reservedClass` call site is goconst's fifth occurrence of that string
   in the package and the linter names the fix by pointing at the
   existing constant it already has (`internal/verb/dict.go:116:14:
   string \`epic\` has 5 occurrences, but such constant \`evEpic\`
   already exists (goconst)`); the landed code reuses `jsonEpicKey`
   rather than `evEpic`, both already equal to `"epic"`, since the
   refusal message is closer in kind to the JSON-facing token the former
   names. `go tool golangci-lint run ./internal/verb/...` against the
   actually-landed tree: **0 issues**.
3. **The refusal messages landed byte-identical to the drafted text**,
   each echoing the offending token and naming the grammar rule that
   claims the spelling: `"%q names the reserved class %q; §4 reads
   epic:SLUG as the epic reference, so no epic[@scope]:relpath would name
   the row"` (`internal/verb/dict.go:122-125`) and `"%q has a class
   starting with %q; §4 reads a leading %q as a task id, so no
   #class:relpath would name the row"` (`:128-131`).
4. **The regression tests landed as two new functions in
   `dict_token_test.go`**, beside the existing token-shape suite rather
   than inside it: five new table rows in
   `TestClassScopeRefusesTheShapesAReferenceRefuses`
   (`internal/verb/dict_token_test.go:48-51`) — the `epic` class scoped
   and unscoped, a `#`-prefixed class word-shaped and task-shaped, and
   the numeric-class negative control — and a standalone
   `TestBothPathsDoorsRefuseTheReservedClasses`
   (`:87-115`) that drives both `pathsSet` and `pathsMove` directly, per
   Evidence anchor row 5's point that one `classScope` call closes two
   doors and nothing shorter would catch a future caller that parsed its
   own positional. No e2e `txtar` fixture was added: the proposal's own
   Evidence anchor ran every probe as a unit-layer call
   (`pathsSet`/`pathsMove`/`classScope`), the sibling rows this change
   sits beside in `dict_token_test.go` are unit tests, and `paths` carries
   no `internal/cli/testdata/*.txtar` script for any of its other shape
   refusals to extend.
5. **`docs/v0-spec.md` revision 3.101 → 3.102**, the status line
   (`docs/v0-spec.md:13`) and the history entry (`:815-837`) both. The
   entry states the premise — §6.2's `paths` cell stated the ROOT bound
   at every door and said nothing about the CLASS token, while
   `classScope` refused only the empty, colon-bearing and over-long
   spellings — and what the landing does: two class spellings §4 already
   reserves, `epic` and any class beginning with `#`, now refuse at both
   writing doors, `usage` at exit 1, naming task #36.
6. **The `paths` row's CLASS-token sentence gains the reservation
   clause**, appended in the middle of the existing paragraph exactly as
   drafted (`docs/v0-spec.md:1839`): the sentence enumerating what
   `classScope` refuses now closes with "and the two **reserved class
   spellings**: `epic` … and any class beginning with `#`", naming the
   amendment and stating that the gate is the two verbs' alone — `import`
   seats path rows without it, the 2026-08-13 acceptance named again
   rather than silently repeated.
7. **`docs/v0-test-design.md` revision 46 → 47.** `TC-PATH-56`–`TC-PATH-59`
   (`docs/v0-test-design.md:2015-2018`) land under §9's E-PATH block —
   three refusal rows (the `epic` class scoped and unscoped, a
   `#`-prefixed class word-shaped and task-shaped, and the same two
   tokens at the second door) and one negative control, per the
   revision-history entry's own accounting (`:618-631`). `TC-PATH-40`–
   `TC-PATH-42`, the §4-bound rows the new ones sit beside, are
   confirmed unrewritten by the diff. §13's counts, recomputed by
   `scripts/check-test-design.py`: **1725 cases** — `contract` 1511,
   `char` 178, `regression` 36, no `pending` row left
   (`docs/v0-test-design.md:3696-3697`); `TC-PATH`'s row total moves from
   55 to 59 in the per-prefix table.
8. **`docs/v0-entity-state-reference.md` revision 27 → 28.** E-PATH's
   item 3 (`docs/v0-entity-state-reference.md:2277`) gains the class/scope
   shape clause the card never carried: the reserved-spellings sentence
   (`:2298-2310`) states that `paths set` and `paths move` refuse `epic`
   (scoped or not) and any class beginning with `#` at exit 1 with
   `usage`, and that `import`, the third door, applies **none** of this
   gate — the asymmetry the card previously left unstated. The
   revision-history entry (`:454-466`) records this as an
   addition, not a correction: no `SS-n`/`T-n` id added, removed or
   renumbered, no §12 entry opens or closes, no card, state or invariant
   moves.
9. **The three owner forks resolved on the conservative branch, as
   drafted, with no dissent recorded.** Fork 1: `import` stays ungated
   for path rows — `insertPaths` writes `class` and `scope` with no shape
   test, per the owner's 2026-08-13 acceptance, restated rather than
   revisited; §6.2 and E-PATH both now state the asymmetry instead of
   leaving it implicit. Fork 2: no new `verify` rule for a pre-existing
   unnameable row — none exists on this instance (five path-dictionary
   rows, none reserved), and the amendment closes the door for the future
   without reaching into the past. Fork 3: task **#36** closes on this
   landing; its closing note records the `import` half as accepted on
   2026-08-13 rather than left open, matching the conservative branch of
   fork 3 exactly.
10. **No schema change, no schema-version bump, no dump migrates, no new
    verb, no new flag, no change to any verb's arity or usage string.**
    The diff touches no file under `internal/schema/`, no `ddl.sql`, and
    `internal/verb/dict.go`'s only changes are the two constants and the
    new `reservedClass` function plus its one call site — the `paths set`
    and `paths move` usage strings are unchanged.

**Verification status.** Every post-condition in "Verification" above was
re-run at application time and passed, per task #36's closing note: `go
test ./internal/verb/ ./internal/cli/... ./test/surface/...`; `python3
scripts/check-test-design.py --manifest test/expected-fail.txt`, exit 0,
the recomputed §13 counts above; `scripts/check-doc-links.sh`, exit 0;
`make gates`, exit 0; and the throwaway-tracker repros, re-confirmed by a
fresh build for this addendum: `paths set epic somewhere/x --json` and
`paths move epic other/z --json` each exit 1 with the reserved-class
message quoted in point 3 above, `paths set '#foo' somewhere/y --json`
exits 1 with the `#`-prefix message, and the negative control `paths set
12 num/root --json` exits 0 and writes the row. `go tool golangci-lint
run ./internal/verb/...` reports **0 issues** against the landed tree.
Independently verified. Task **#36** moved to DONE via the bookkeeping
commit `eb6c223` ("#36 DONE — the dictionary refuses a class no reference
can address (35cd35b, independently verified)").
