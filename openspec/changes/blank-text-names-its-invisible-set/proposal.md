# Change: blank text names its invisible set

Target: `docs/v0-spec.md` §6.1, the CLI conventions, which gains **one**
normative bullet beside the `Flag presence` bullet it already carries
(`docs/v0-spec.md:1353-1359`): a sentence defining what "carrying text"
means at a free-text flag door, with the invisible rune set enumerated by
class and by code point. Revision bump: the next free number at
application time (3.89 is current at drafting, `docs/v0-spec.md:13`; the
history's last entry begins "(rev 3.88) → CI runs the gate, not a copy of
it" at `:559`). W11, W12 and W13 also touch the spec in this conveyor —
the applier assigns the number it actually lands on, and does not trust
this paragraph's arithmetic.

Code and files at application time:

- `internal/verb/pipeline.go` — a new predicate `invisibleRune(r rune) bool`
  beside `blankText`, and `blankText` (`internal/verb/pipeline.go:436`)
  becomes "TrimSpace, then every remaining rune is invisible" instead of
  `strings.TrimSpace(s) == ""`. The file already imports `strings`
  (`:19`); it gains `unicode`.
- `internal/verb/pipeline_test.go` — the table test for `invisibleRune`
  and `blankText` (67 lines at drafting, one test function,
  `TestWritePipelineOrder` at `:21`).
- `internal/verb/utf8_doors_test.go` — the door test: `create --title`
  refuses a ZWSP-only value and accepts ZWSP beside a visible rune (257
  lines at drafting; placement is unpinned choice 3).
- `docs/v0-test-design.md` (rev 33 at drafting, `docs/v0-test-design.md:3`)
  — a regression row beside `TC-REG-30` (`:3362`) and a contract row
  beside `TC-CRIT-75` (`:987`). §13's counts are recomputed by
  `scripts/check-test-design.py`, **never by hand**
  (`docs/v0-test-design.md:3453-3458`).

**`validateText` (`internal/verb/pipeline.go:463`) is not touched.** The
ruling puts the new rule in `blankText` and keeps it out of the
spec-frozen §8.1 write-time gate, whose set is C0 plus DEL by ratified
decision (amendment `the-control-character-gate-names-its-set`,
`docs/v0-spec.md:1704` and R17 at `:1664`). **No `verify` rule changes** —
R17 gains no clause, its predicate, message, severity and partition are
untouched, and no tracker goes red on its first `verify` after this ships.
**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity, no `--json` document changes, and **no refusal message
changes** — see "What changes" item 2.

`docs/v0-entity-state-reference.md` (rev 20 at drafting, `:3`) does **not**
ride: it nowhere defines "blank" or names `blankText`. Checked at drafting
— `grep -n "whitespace\|carries no text\|blankText"` over that file returns
one hit, `:2221`, which is the `config set production_globs` whitespace
opt-out, a positional operand this predicate deliberately never reaches.

Status: **proposed** · owner ruling on task **#173** ("Decide whether
invisible non-space characters count as no text at the flag doors"),
option **(b)**, given 2026-08-13 and reaffirmed by the triage pass of
2026-08-29, whose `status_note` reads "Triage 2026-08-29: ruling b holds;
blankText is still TrimSpace-only (pipeline.go); U+200B-only title
accepted. Conveyor wave W14." · review tier FULL (plan §5, D-EP7 —
mandatory for anything touching the spec) · **not yet applied**; the
application addendum at the end is reserved and is filled at landing.

The ruling, as the ground of everything below: a value carries no text if,
after `TrimSpace`, every remaining rune is in an explicitly **enumerated**
invisible set — Cf format characters including ZWSP, the bidi marks and
the BOM; C1 controls; variation selectors; Hangul fillers; blank braille.
The rule belongs in `blankText`, never in the spec-frozen `validateText`
gate, where C0 plus DEL stays ratified as deliberate. It fires only when
**every** remaining rune is invisible, so an emoji ZWJ sequence and a ZWNJ
inside a real word stay untouched.

Every line citation in this document is a **drafting-time** one, true
against commit `dcf5957`, whose tracked tree is clean (`git status
--porcelain` lists only untracked `openspec/changes/` directories belonging
to other, concurrent waves of this conveyor). The landing will move some of
them, and the landed locations belong in the application addendum.

## Why

### A title that is a zero-width space is stored, and no surface can find it

Measured at drafting on a throwaway tracker under `$TMPDIR` (the full
transcript is in "Evidence anchor"): seven values that render as nothing —
ZWSP U+200B, Hangul filler U+3164, variation selector-16 U+FE0F, blank
braille U+2800, the C1 control U+0080, soft hyphen U+00AD and the
supplementary variation selector U+E0100 — each passed `create --title` at
**exit 0** and became a task. `list` then printed eight rows of which
seven carry a title the operator cannot see, read aloud, retype, or grep
for. The row records nothing and looks recorded — which is, word for word,
the defect `blankText` was written to close.

The predicate's own comment says so (`internal/verb/pipeline.go:426-430`):
"A value of nothing but spaces is non-empty by `len()` and empty in
meaning: it satisfies every non-empty CHECK the schema declares, and the
row it writes records nothing while looking recorded." Every clause of
that sentence is true of a ZWSP-only title. The predicate simply does not
reach it, because `strings.TrimSpace` trims the Unicode `White_Space`
property and a zero-width space is not white space by that property —
`unicode.IsSpace(U+200B)` is `false`, measured at drafting.

### The gap is exactly one property wide, and the doors already say the right thing

Sixteen call sites stand on `blankText` (`grep -rn "blankText(" internal/`
at drafting → 16 hits across `internal/verb/epics.go`, `tasks.go`,
`criteria.go`, `stories.go` and `pipeline.go`), and their refusals are
already worded for this rule rather than for whitespace:

    create requires --title carrying text                 (tasks.go:262)
    reopen requires --why carrying text                   (tasks.go:1020)
    park requires --why carrying text                     (tasks.go:1102)
    epic pause requires --why carrying text               (epics.go:49)
    epic dissolve requires --why carrying text            (epics.go:59)
    epic create requires --goal carrying text             (epics.go:114)
    story add requires --title carrying text              (stories.go:142)
    story dissolve requires --why carrying text           (stories.go:441)
    story unblock requires --resolution carrying text     (stories.go:369)

Not one of them says "whitespace". They say **carrying text**, which is
the claim the predicate currently fails to make good on. Widening the
predicate makes the messages true; it does not require rewriting one of
them.

### The three doors that are not a plain refusal move in the right direction too

- `refuseBlankOverwrite` (`internal/verb/pipeline.go:444-452`) screens
  `edit`'s value flags with `s != "" && blankText(s)`. Today an
  `edit <ref> --title <ZWSP>` overwrites a recorded title with nothing.
  After this change it refuses, with the message it already has: "a field
  is left unchanged by omitting its flag, not by blanking it".
- `requireClosingNote` (`internal/verb/tasks.go:892-901`) reads the
  predicate inverted — `if !blankText(note) { return nil }` — so a
  DONE/WONT-DO close whose `--note` is invisible-only currently satisfies
  the closing-note constraint while recording nothing. After this change
  it takes the `constraint` refusal the door composes for a missing note.
- `criterionText` (`internal/verb/criteria.go:179-186`) guards both
  `criteria add` and `criteria edit`. An invisible-only criterion is a row
  `epic_criteria`'s `CHECK (criterion <> '')` accepts
  (`docs/v0-spec.md:953`) and no owner can attest honestly.

All three are the same defect at a different door, and all three are
closed by the one predicate the ruling names. That is the reason the rule
is a predicate change and not sixteen door changes.

### Why the set is enumerated and not a category shortcut

The ruling says "explicitly ENUMERATED", and the Go category tables are
the wrong shape in both directions. Measured at drafting on this repo's
toolchain (`go version` → `go1.26.6 darwin/arm64`; `go.mod:3` declares
`go 1.25.0`):

| candidate | `unicode.Cf` | `Cc` | `Mn` | `IsSpace` |
|---|---|---|---|---|
| ZWSP U+200B, ZWNJ U+200C, ZWJ U+200D | true | false | false | false |
| bidi marks U+200E/U+200F/U+202A/U+202C | true | false | false | false |
| word joiner U+2060, BOM U+FEFF, soft hyphen U+00AD | true | false | false | false |
| C1 U+0080, U+009F | false | **true** | false | false |
| variation selectors U+FE00, U+FE0F, U+E0100, U+E01EF | false | false | **true** | false |
| Hangul fillers U+115F, U+1160, U+3164, U+FFA0 | false | false | false | false |
| blank braille U+2800 | false | false | false | false |
| space U+0020, tab U+0009, NBSP U+00A0, U+2028 | false | false | false | **true** |

Read off that table:

- **`unicode.Cf` is the right tool for exactly one of the ruling's five
  clauses** — the format-character class — and covers ZWSP, ZWNJ, ZWJ, the
  word joiner, the BOM, the soft hyphen and every bidi control for free.
  The ruling names Cf as a *class*, so every Cf rune is in, including the
  ones no clause names individually.
- **`unicode.Cc` is not usable for the C1 clause.** It is C0 ∪ C1, and C0
  is `validateText`'s ratified set, whose refusal (`control-chars`, exit 1)
  must keep firing first and by its own name. An explicit `0x80..0x9F`
  range keeps the two gates disjoint.
- **`unicode.Mn` is not usable for the variation selectors.** Mn is every
  nonspacing mark, which includes the combining accents that make ordinary
  words in a dozen scripts. A title spelling an accented letter in
  decomposed form — `e` followed by `U+0301` — must
  stay text, and it does: the base letter is visible, so the value is
  mixed and accepted — but a predicate built on Mn would also swallow
  a legitimately mark-only value in a script this project has not thought
  about. Explicit ranges, `FE00..FE0F` and `E0100..E01EF`.
- **`unicode.IsSpace` covers none of them**, which is the whole defect.

So: one category test, four explicit membership tests, one-to-one with the
spec sentence. The Cf class is 170 runes in 21 ranges on this toolchain,
and the whole enumerated set is **463** runes (both counted at drafting —
see "Evidence anchor").

## What changes

### 1. `docs/v0-spec.md` §6.1 — a new bullet defining "carrying text"

Placed immediately after the `Flag presence` bullet
(`docs/v0-spec.md:1353-1359`), which is the bullet it qualifies: that one
says when a flag counts as **given**, this one says when a given flag's
value counts as **text**. Proposed wording, for the applier to land as the
amendment's normative sentence:

> - **Text at a flag door** (amendment `blank-text-names-its-invisible-set`):
>   a free-text flag whose door requires a value "carrying text" refuses a
>   value that carries none, as a `usage` refusal at exit 1 writing
>   nothing — and a value carries no text when, after leading and trailing
>   **white space** is trimmed, every remaining rune is **invisible**. The
>   invisible set is enumerated, not inferred from a Unicode category
>   shortcut: general category **Cf** (format), taken as a whole class, so
>   the zero-width space, the zero-width non-joiner and joiner, the word
>   joiner, the byte-order mark, the soft hyphen, the Mongolian vowel
>   separator and every bidi control are members; the **C1 controls**
>   `U+0080`–`U+009F`; the **variation selectors** `U+FE00`–`U+FE0F` and
>   `U+E0100`–`U+E01EF`; the **Hangul fillers** `U+115F`, `U+1160`,
>   `U+3164` and `U+FFA0`; and the **blank braille pattern** `U+2800`.
>   Nothing else — a rune outside that list is text, whatever it renders
>   as. The rule fires only when **every** remaining rune is invisible, so
>   one visible rune makes the whole value text: an emoji built from a ZWJ
>   sequence, a word carrying an internal ZWNJ, and a letter carrying a
>   combining mark all pass. It is a **flag-door** rule and stands nowhere
>   else: `config set production_globs`' whitespace opt-out is a positional
>   operand (§6.2) and is untouched, `import`'s corpus does not pass
>   through it (§10), and it is **not** §8.1's write-time gate — that gate's
>   set is C0 plus DEL and stays exactly that (R17), because the two
>   protect different claims: §8.1 protects the dump's one-line-per-row
>   grammar, this rule protects the claim that a stored value records
>   something.

Two things that sentence deliberately does **not** say, and the reason:

- It does not say the refusal names the offending rune. See item 2.
- It does not say what happens to a value already stored. See "What this
  change does NOT do".

### 2. The refusal messages are unchanged, deliberately

Every door already refuses with "… requires --X carrying text" (nine
verbatim examples quoted above). The messages stay byte-identical, and the
refusal does **not** name the rune it found. Two reasons, both stated so
the applier does not read the omission as an oversight:

- **The message would have to echo an invisible byte or a code point that
  is not the whole story.** §8.1's control-character refusal renders its
  rune as `0x%02x` precisely so a control byte never reaches the
  operator's terminal raw (R17: "a report that reproduced the flood it
  detects … would be the defect's second copy"). A refusal here would face
  the same choice with no gain: the operator's mistake is not *which*
  invisible rune they pasted, it is that they pasted one.
- **A stable message is a testable message.** Sixteen doors share one
  predicate and one wording; naming the rune would make sixteen messages
  vary by input, and `TC-REG-30`'s registry-driven sweep asserts on those
  messages.

The trade is recorded in "Consequences accepted": an operator who pastes
an invisible-only value gets a true message that does not tell them *why*
their apparently-non-empty value carries no text.

### 3. `internal/verb/pipeline.go` — the predicate

`blankText` (`:436`) is today one line:

    func blankText(s string) bool { return strings.TrimSpace(s) == "" }

It becomes the trim plus a rune walk, and a new `invisibleRune` sits
beside it carrying the spec's list one-to-one. Proposed shape — the
applier owns the final comment prose, but the **membership tests are the
spec sentence and are not to be paraphrased**:

    // invisibleRune reports whether r is in §6.1's enumerated invisible
    // set. The set is written out rather than inferred from a category:
    // `Cc` would swallow C0, which is §8.1's ratified set and refuses
    // under its own name; `Mn` would swallow the combining marks that
    // make ordinary words. `Cf` is used as a class because §6.1 names it
    // as one.
    func invisibleRune(r rune) bool {
    	switch {
    	case unicode.Is(unicode.Cf, r):
    		return true // format characters: ZWSP/ZWNJ/ZWJ, WJ, BOM,
    		// soft hyphen, U+180E, every bidi control
    	case r >= 0x0080 && r <= 0x009F:
    		return true // C1 controls
    	case r >= 0xFE00 && r <= 0xFE0F, r >= 0xE0100 && r <= 0xE01EF:
    		return true // variation selectors, both blocks
    	case r == 0x115F, r == 0x1160, r == 0x3164, r == 0xFFA0:
    		return true // Hangul fillers
    	case r == 0x2800:
    		return true // blank braille pattern
    	}
    	return false
    }

    func blankText(s string) bool {
    	for _, r := range strings.TrimSpace(s) {
    		if !invisibleRune(r) {
    			return false
    		}
    	}
    	return true
    }

Three properties of that shape, each measured at drafting rather than
asserted:

1. **It is a strict widening.** The empty string still returns `true` (the
   range loop runs zero times), and a whitespace-only string still returns
   `true` (TrimSpace empties it). No value that was accepted for being
   non-blank under a *visible* rune changes verdict: the enumerated set
   contains **no ASCII rune at all** (counted at drafting: 0 of 463) and
   no rune that `unicode.IsPrint` calls printable except the four Hangul
   fillers and the blank braille pattern, all five of which render as
   nothing by construction.
2. **It composes correctly with `TrimSpace`, with one overlap.** Exactly
   one member of the enumerated set is also `White_Space` — `U+0085` NEL,
   a C1 control — so `TrimSpace` strips it before the walk ever sees it,
   and the walk would call it invisible anyway. The verdict is the same on
   either path; the overlap is stated so a reader does not take it for a
   contradiction.
3. **Four members are `unicode.IsLetter`** — the Hangul fillers U+115F,
   U+1160, U+3164 and U+FFA0 (measured). They are letters by category and
   invisible by rendering, and the ruling names them; this is the reason
   the set could never have been "everything that is not a letter or a
   digit".

Order at the doors is unchanged: `validateText` still runs before or after
`blankText` exactly as each door has it today (`create` validates first,
`internal/verb/tasks.go:256-262`; `epic create` refuses blank first,
`internal/verb/epics.go:113-118`). This amendment reorders nothing —
see "Choices this ruling does not pin", item 1.

### 4. The revision-history entry

The spec's history gains an entry in the established form: what was wrong,
what the landing does, what it explicitly does not widen. It names task
**#173** and states that §8.1's gate and R17 are untouched, since the most
likely misreading of this amendment a year from now is that the invisible
set joined the write-time text rule.

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.

1. **A unit table over `invisibleRune` and `blankText`**, in
   `internal/verb/pipeline_test.go`, with **one rune per class and per
   named singleton** and every value built from an escaped literal, never
   pasted — the convention `internal/verb/utf8_doors_test.go:22-26` states
   for exactly this reason ("no tracked file in this repository holds the
   bytes these tests are about"). Minimum cases:
   - invisible, refused: `U+200B`, `U+200C`, `U+200D`, `U+2060`, `U+FEFF`,
     `U+00AD`, `U+200E`, `U+202A` (the Cf class); `U+0080`, `U+009F` (C1);
     `U+FE00`, `U+FE0F`, `U+E0100`, `U+E01EF` (variation selectors);
     `U+115F`, `U+1160`, `U+3164`, `U+FFA0` (Hangul fillers); `U+2800`
     (blank braille); and the same runes in combination.
   - blank as before: `""`, `"   "`, `"\t\n"`, `U+00A0`, `U+2028`.
   - **text, and this half is the one that matters**: `"a"`, `"a" + U+200B`,
     `U+200B + "a"`, `"e" + U+0301` (a combining mark on a visible base),
     an emoji ZWJ sequence, a CJK ideograph (`U+65E5`), and a value mixing
     a Hangul filler with a real Hangul syllable (`U+AC00`). Spelled as
     code points, never pasted, on this file's own convention.
2. **A door test proving the refusal is a refusal**, in
   `internal/verb/utf8_doors_test.go` (placement is unpinned choice 3), on
   the pattern `TestEpicDissolveValidatesWhyAtTheDoor`
   (`internal/verb/utf8_doors_test.go:160-186`) already establishes:
   `create --title <ZWSP>` → exit 1, `{"code":"usage"}`, and the derived
   pair **byte-identical after** via that file's `requireUnchanged` helper
   (defined at `:62`, called there at `:185`) — a refusal that wrote a row
   is not a refusal. The positive
   control in the same test: `create --title "a" + U+200B` → exit 0, a task
   created.
3. **The red proof is that the test fails against the pre-amendment
   predicate.** The applier runs the new unit table and the new door test
   against `blankText` as it stands today and records the failure, rather
   than asserting it would fail. The precedent for demanding this
   empirically is
   `openspec/changes/rc-triage-verify-did-not-complete/proposal.md:51`,
   whose applied note records an assertion that "would have been green
   against the old script — vacuous". Here the discrimination is not in
   doubt — the "Evidence anchor" transcript shows all seven values at
   exit 0 today — but the *test* must be shown to see it.
4. **`go test ./internal/verb/` exits 0**, and **`make gates` exits 0**
   (`Makefile:155`), the latter being what carries the whole suite, the
   e2e leg and `check-test-design`.
5. **A throwaway-tracker transcript** of the ZWSP-only `create --title`
   refusal after the change, recorded in the application addendum in the
   form the "Evidence anchor" below uses for the pre-change behaviour, so
   the before and after can be read side by side.
6. **Rows.** One regression row beside `TC-REG-30` (`:3362`, the `#163`
   row this one continues) — next free id is `TC-REG-33`, `TC-REG-32`
   being the last at `:3364` — asserting the class across the flag doors;
   and one contract row beside `TC-CRIT-75` (`:987`, "correction: blank
   text") — next free id is `TC-CRIT-84`, `TC-CRIT-83` being the last at
   `:995` — for `criteria edit`'s door, since that door's blank case
   already has its own row and would otherwise state a narrower rule than
   the predicate behind it. Exact ids and placement are unpinned choice 4.
7. **Existing rows that must stay green and are NOT rewritten:**
   `TC-REG-30` itself — every assertion in it is about whitespace-only
   values and stays true, and its `config set production_globs '   '`
   bound assertion is strengthened rather than touched, the opt-out being
   a positional. `TC-CRIT-76` and `TC-CRIT-77` (`:988-989`), the
   invalid-UTF-8 and control-character rows, are untouched: those refusals
   fire from `validateText`, which this amendment does not edit.

## What this change does NOT do

- **It does not touch `validateText`, §8.1, or R17.** The write-time text
  gate's set is C0 plus DEL and stays exactly that
  (`docs/v0-spec.md:1704`, R17 at `:1664`), the ruling says so, and C1
  controls therefore remain **storable** through `import`, `load` and raw
  SQL while being refused at a flag door. That asymmetry is deliberate and
  is the ruling's, not this proposal's.
- **It does not make any existing stored value a violation.** No `verify`
  rule gains a clause, so a tracker already holding an invisible-only
  title stays green and no one is forced to repair it. The repair path is
  the ordinary one: `edit <ref> --title <text>`, which after this change
  refuses the invisible replacement too.
- **It does not reach `import`.** `internal/verb/import.go` does not call
  `blankText` (the 16 call sites at drafting are in `epics.go`,
  `tasks.go`, `criteria.go`, `stories.go` and `pipeline.go` only), so a
  corpus can still seat an invisible-only title. Widening the corpus doors
  is a separate change with its own compatibility question about corpora
  already written, and no ruling asks for it here.
- **It does not reach positional operands.** `config set
  production_globs` with a whitespace-only value is §6.2's sanctioned
  opt-out and is a positional; `blankText`'s own comment
  (`internal/verb/pipeline.go:431-435`) already states the bound, and this
  amendment does not move it. An invisible-only `production_globs` value
  is **not** the opt-out and is not made one — it is simply not this
  predicate's business.
- **It does not change any refusal message, code or exit status.** Every
  affected door keeps its `usage` code and exit 1, and
  `requireClosingNote` keeps its `constraint` class.
- **It does not add a normalization step.** Nothing is stripped,
  NFC-folded or rewritten; a mixed value is stored exactly as typed,
  invisible runes included.
- **It does not define "invisible" for any surface other than this
  predicate.** `list`'s rendering, `STATE.md`'s projection and the
  `--json` documents are untouched, and none of them gains an
  invisible-rune escape.
- **No schema change, no schema-version bump, no dump migrates, no new
  verb, no new flag, no `--json` document changes.**

## Consequences accepted

- **A refusal an operator may not be able to explain.** The message says
  the value carries no text and their terminal shows a value that looks
  non-empty — the cursor moved when they typed it. Accepted for the two
  reasons in "What changes" item 2, and the mitigating fact is that the
  message names the flag, so the retype is obvious even when the cause is
  not.
- **The set is pinned to a Unicode version through `unicode.Cf`.** A Go
  toolchain upgrade that adds a format character silently widens the set —
  today's Cf is 170 runes in 21 ranges on `go1.26.6`. This is accepted
  deliberately and is the *reason* Cf is named as a class in the spec
  sentence rather than expanded into a code-point list: a class that grows
  with Unicode is the behaviour wanted, and a frozen expansion would go
  stale without anything noticing. The four singleton clauses are frozen
  by contrast, and that asymmetry is the ruling's shape.
- **`U+180E`, the Mongolian vowel separator, is in the set without being
  named by the ruling.** It is Cf on this toolchain (measured), and the
  ruling names Cf as a class, so it is in by the class and not by a
  drafting decision. The spec sentence names it explicitly so the
  membership is visible rather than emergent. If the owner wants it out,
  that is a carve-out from a named class and needs its own ruling — see
  "Forks for the owner".
- **`blankText` stops being O(1) on a trimmed empty string only.** It now
  walks the trimmed value once. Not every call site's value is bounded:
  `internal/verb/tasks.go`'s comment above `createDetail` (~:236-238) names
  the create note as riding UNBOUNDED, the same way `set-status` and
  `epic pause` notes do — §5.9 bounds only `edit`'s operands. Every call
  site is still a single argv value, so the true bound is the OS argument
  limit rather than any predicate. The predicate itself is one linear rune
  walk after `TrimSpace` with no allocation, so its cost is negligible at
  any lawful size regardless of which doors bound their values and which
  do not.
- **Three doors change behaviour in ways no test currently covers.**
  `refuseBlankOverwrite`, `requireClosingNote` and `criterionText` are
  each a widening of an existing refusal, and each is enumerated above so
  the applier does not discover one from a failing test.
- **`epic_criteria`'s `CHECK (criterion <> '')` remains the weaker
  guard.** The schema still accepts an invisible-only criterion from any
  door that is not this predicate's; only the verb doors tighten.
- **Residue outside the enumerated set.** A combining mark used alone —
  for example U+034F COMBINING GRAPHEME JOINER, category Mn — still
  counts as text, and renders as nothing the same way ZWSP did; private-use
  code points (Co) and unassigned code points (Cn) also still count as
  text, and render font-dependently rather than as nothing. All three sit
  outside the ruling's enumerated set for the same reason the whole Mn
  category was excluded from the variation-selector clause (see the
  `unicode.Mn` bullet above, ~:170-177): a class-wide predicate there would
  swallow legitimate mark-only or private/unassigned text this project has
  not thought about. They are not folded in here.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation.

1. **Whether the doors that refuse blank *before* validating text should
   be reordered.** `epic create` refuses blank first
   (`internal/verb/epics.go:113-118`); `create` validates first
   (`internal/verb/tasks.go:256-262`). With the widened predicate the
   difference is visible: an invisible-only value that is *also* invalid
   UTF-8 refuses `invalid-utf8` at one door and `usage` at the other.
   Recommended: **leave both as they are.** The divergence predates this
   amendment, no ruling touches it, and a reorder would change refusal
   codes at doors this change otherwise leaves alone. If it is to be
   fixed, it is its own amendment with its own rows.
2. **Whether `invisibleRune` moves to `internal/textrules`.** That package
   already owns `ControlRune` and `InvalidUTF8String`, the two predicates
   `validateText` calls, so it is the natural home for a third — and R17
   reuses the write-door predicates by importing them, which is the
   pattern a future rule would want. Recommended: **keep it in
   `internal/verb/pipeline.go` beside `blankText`, as the brief's shape
   has it.** Nothing outside `internal/verb` needs it today, and putting
   it in `textrules` beside the two predicates R17 *does* reuse would
   invite exactly the misreading this amendment works to prevent — that
   the invisible set joined the write-time gate. The move is cheap later
   if a second consumer appears.
3. **Which test file the door test lands in.** Recommended:
   `internal/verb/utf8_doors_test.go`, whose header already frames the
   file as being about text-domain doors and whose `runVerbRefused`,
   `requireUnchanged` and `derivedPair` helpers are exactly what the case
   needs (`:45`, `:62`, `:167-185`). The alternative — a new
   `internal/verb/invisible_doors_test.go` — buys a cleaner name and
   duplicates the seeding boilerplate.
4. **The rows' ids and placement.** Recommended: `TC-REG-33` immediately
   after `TC-REG-32` (`docs/v0-test-design.md:3364`) and `TC-CRIT-84`
   after `TC-CRIT-83` (`:995`), appending rather than inserting, so no
   existing id shifts. The applier re-derives both from the live document
   — other waves of this conveyor are adding rows concurrently — and
   re-runs `scripts/check-test-design.py`.
5. **Whether the spec bullet enumerates the Cf class's members by name.**
   Recommended: **name the seven the ruling names, plus U+180E, and say
   "every format character"** — the wording above does this. Expanding all
   170 into the spec would be a table that goes stale on the next
   toolchain bump; naming none would leave the reader unable to check the
   rule against a value in front of them.
6. **Whether the amendment adds a `list`/`show` render marker for a
   stored invisible-only value.** Recommended: **no.** The seven rows the
   evidence transcript produced are already stored on real trackers
   nowhere but a throwaway, this change stops the source, and a render
   change is a separate surface with its own §11.1 bound question.

## Evidence anchor

Measured 2026-08-29 against commit `dcf5957`; the tracked tree is clean
and `git status --porcelain` lists only untracked `openspec/changes/`
directories belonging to other, concurrent waves. Every command below is
read-only against this repository; **no command wrote to this
repository's `.selftracked/`**, no `sqlite3` was run against its database,
and the tracker reproduction ran on a throwaway tracker in a fresh
`mktemp -d` under `$TMPDIR` with its own `git init`, using a binary built
from this commit into a temporary directory.

The predicate as it stands, and its neighbours:

    $ grep -n "func blankText\|func refuseBlankOverwrite\|func validateText" \
        internal/verb/pipeline.go
    436:func blankText(s string) bool { return strings.TrimSpace(s) == "" }
    444:func refuseBlankOverwrite(flagName, s string) error {
    463:func validateText(flagName, s string) error {

    $ grep -rn "blankText(" internal/ | wc -l           → 16
    $ grep -rln "blankText(" internal/
      internal/verb/epics.go  internal/verb/tasks.go  internal/verb/criteria.go
      internal/verb/stories.go  internal/verb/pipeline.go
      (internal/verb/import.go is NOT among them)

The behaviour today, on a throwaway tracker. Each value was built from an
octal escape in a script file, never pasted as a literal, so no file in
this repository holds the bytes:

    $ selftracked create --title <value> --note "probe"
      ZWSP U+200B              exit=0  → #1
      HANGUL FILLER U+3164     exit=0  → #2
      VS16 U+FE0F              exit=0  → #3
      BRAILLE BLANK U+2800     exit=0  → #4
      C1 U+0080                exit=0  → #5
      SOFT HYPHEN U+00AD       exit=0  → #6
      VS17 U+E0100             exit=0  → #7
      "a" + ZWSP               exit=0  → #8
      three spaces             exit=1  {"error":{"code":"usage",
                                        "message":"create requires --title carrying text"}}
      U+2028 alone             exit=1  (same refusal)
      NBSP U+00A0 alone        exit=1  (same refusal)

    $ selftracked list        → eight rows; seven of them (#1–#7) print a
                                title that is invisible in a terminal

Seven of the eight accepted values are the amendment's subject; the
eighth, `"a" + ZWSP`, is the positive control that must **stay** accepted.
The three refusals are the negative control: the predicate as it stands
already catches white space, including `U+2028` and NBSP, which
`strings.TrimSpace` trims by the `White_Space` property.

Category membership, measured with `unicode.Is`/`unicode.IsSpace` in a
throwaway module under `$TMPDIR` on `go1.26.6 darwin/arm64`:

    U+00AD U+0600 U+061C U+070F U+180E U+200B U+200C U+200D U+200E U+200F
    U+202A U+202C U+2060 U+2064 U+FEFF U+FFF9 U+110BD U+E0001 U+E0020
        → Cf=true   Cc=false  Mn=false  IsSpace=false
    U+0080 U+009F
        → Cf=false  Cc=TRUE   Mn=false  IsSpace=false
    U+FE00 U+FE0F U+E0100 U+E01EF
        → Cf=false  Cc=false  Mn=TRUE   IsSpace=false
    U+115F U+1160 U+3164 U+FFA0 U+2800
        → Cf=false  Cc=false  Mn=false  IsSpace=false
    U+0020 U+2028 U+00A0
        → IsSpace=TRUE      U+0041 → all four false

The Cf class on this toolchain, counted and enumerated as ranges:

    total Cf runes: 170, in 21 ranges —
    U+00AD, U+0600..0605, U+061C, U+06DD, U+070F, U+0890..0891, U+08E2,
    U+180E, U+200B..200F, U+202A..202E, U+2060..2064, U+2066..206F,
    U+FEFF, U+FFF9..FFFB, U+110BD, U+110CD, U+13430..1343F,
    U+1BCA0..1BCA3, U+1D173..1D17A, U+E0001, U+E0020..E007F

The proposed predicate, run over the whole code space:

    enumerated set size: 463
      members that are also unicode.IsSpace: 1   → U+0085 (NEL, a C1 control)
      members that are also unicode.IsLetter: 4  → U+115F U+1160 U+3164 U+FFA0
      ASCII members: 0
    spot checks: U+0041 false · U+0020 false · U+0009 false · U+00A0 false
                 U+2028 false · U+0301 false · U+1F600 false · U+200D true
                 U+0000 false · U+007F false

`U+0000` and `U+007F` reading `false` is the disjointness that matters:
those are `validateText`'s set, they refuse under `control-chars` before
this predicate is consulted, and no rune is judged by both gates.

The documents' revisions at drafting:

    $ sed -n '13p' docs/v0-spec.md
      Status: **DRAFT, revision 3.89 — for owner review.**
    $ sed -n '3p' docs/v0-test-design.md                → Revision 33, 2026-08-29.
    $ sed -n '3p' docs/v0-entity-state-reference.md     → Revision 20, 2026-08-29.

The entity reference does not define "blank":

    $ grep -n "whitespace\|carries no text\|blankText" \
        docs/v0-entity-state-reference.md
    2221:   whitespace-only value disables the post-commit untraced-commit

The spec has no sentence to amend, which is why item 1 adds one rather
than editing one:

    $ grep -n "carries no text\|blank" docs/v0-spec.md
      → four hits, none a text-domain rule: :1358 (`--edit` blanking a note),
        :1482 (§6.2 edit row), :1486 (§6.2 criteria row), :1490 (config)
    $ grep -n "whitespace" docs/v0-spec.md
      → :448, :939 (the runnable-prefix shape), :1486, :1490 — none defining
        what a free-text flag value must carry

The directory name was free before this directory was created:

    $ ls openspec/changes/ | grep -c 'blank\|invisible'   → 0 at drafting,
      1 after this proposal's own directory, which is 1 of the 103 the
      directory now holds — no sibling matches either word

Files read this pass, in full or at the cited ranges:
`internal/verb/pipeline.go:1,425-483`, `internal/verb/tasks.go:256-268,892-901`,
`internal/verb/epics.go:44-62,110-118`, `internal/verb/criteria.go:176-186`,
`internal/verb/stories.go:364-372,436-444`,
`internal/verb/utf8_doors_test.go:1-40,160-200` (257 lines),
`internal/verb/pipeline_test.go` (67 lines),
`docs/v0-spec.md:13,548-566,925-960,1285-1300,1350-1365,1660-1670,1700-1730`,
`docs/v0-test-design.md:3,982-995,3356-3372,3451-3462`,
`docs/v0-entity-state-reference.md:3`,
`openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md` (870 lines,
as the structural template), `Makefile:155`, `go.mod:1-10`.

## Verification

The commands whose exit 0 closes the story, in order:

1. The new unit table and door test run against the **pre-amendment**
   `blankText` — exit **non-zero**, proving they discriminate (obligation
   3). Recorded as a transcript in the application addendum.
2. `go test ./internal/verb/` — exit 0.
3. `go test ./...` — exit 0, catching any door in another package that
   asserted on the old predicate's width.
4. `make gates` — exit 0 (`Makefile:155`), which carries `build`, `vet`,
   `test`, `lint`, `fix-check`, `vuln`, `check-pins`, `check-copies`,
   `check-doc-links`, `check-test-design`, `test-e2e` and `binaries`.
5. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed counts quoted (run by `make gates` as well;
   named separately because §13's counts are the rider's evidence).
6. A throwaway-tracker transcript **after** the change: `create --title
   <ZWSP>` → exit 1, `{"code":"usage"}`, `create requires --title carrying
   text`, and `list` printing nothing; `create --title "a"+<ZWSP>` → exit
   0 (obligation 5). Built from escaped literals, on a fresh `mktemp -d`,
   never against this repository's tracker.
7. `selftracked verify` on this repository's own tracker — exit 0, 0
   violations, confirming that the widened predicate makes no existing
   stored value a finding.

Tracker evidence a fresh-context reviewer will look for: task **#173**
moved to its terminal status with a `status_note` naming this amendment
and the applying commit; a worklog row whose `gate` field carries the
exit-0 results of 2, 4 and 5 above and whose `review` field records the
fresh-context re-run; and the spec's revision line (`docs/v0-spec.md:13`)
reading one revision higher than whatever it holds at application time,
with the matching history entry.

## Forks for the owner

Neither is settled by the ruling as recorded, and this proposal drafts the
conservative branch of each so the amendment is applicable as written if
the owner does not want to decide.

1. **`U+180E`, the Mongolian vowel separator.** The ruling's list does not
   name it; the ruling's *class*, Cf, contains it on this toolchain
   (measured). Drafted conservatively as **in**, by the class, and named
   in the spec sentence so the membership is explicit rather than
   emergent. The alternative — a carve-out excluding it — would be the
   only exception inside a named class, would need its own line in the
   spec and its own test row, and would make the rule "Cf except one",
   which is harder to state than it is to justify. Deciding this does not
   block application; a later ruling either way is a one-line change to
   the predicate and the sentence.
2. **Whether an invisible-only value that is *already stored* should
   become a `verify` finding.** The ruling speaks only about the doors.
   Drafted conservatively as **no rule change** — R17 is untouched, no
   tracker goes red, and the repair is voluntary through `edit`. The
   alternative, an R17 clause, would turn every tracker holding such a
   value red on its first `verify` after the change, which is the
   behaviour R17's own text describes for its existing clauses and which
   the owner has accepted before — so it is a live option, not an absurd
   one. It is not drafted here because a rule that fires on data no verb
   can any longer produce, on a set no `import` door refuses, would be red
   with no bounded repair path for a corpus-seated value.

## Application addendum (2026-08-29)

Proposal commit `4fb9ee3`; applying commit `bef7657` — five files, 272
insertions, 10 deletions (`git show --stat bef7657`). Citations below are
the **landed** ones, re-derived from the committed files.

1. **`blankText` and `invisibleRune` landed as one pair**
   (`internal/verb/pipeline.go:454-500`): `blankText` walks
   `strings.TrimSpace(s)` and refuses only when every remaining rune fails
   `invisibleRune`; `invisibleRune` tests the `Cf` class, the C1 range
   `U+0080`-`U+009F`, the variation-selector blocks, and five named
   singletons declared as `rune` consts — `hangulChoseongFiller`,
   `hangulJungseongFiller`, `hangulFiller`, `halfwidthHangulFiller`,
   `brailleBlankPattern` (`pipeline.go:477-483`). The five named consts are
   a disclosed deviation from the proposal's literal `switch` shape,
   added to satisfy the `mnd` linter over the bare magic-number code
   points the draft used.
2. **Two tests landed by name.** `TestInvisibleRuneEnumeratesTheSpecSet`
   (`internal/verb/pipeline_test.go:53-101`) walks the enumerated set one
   member at a time, unpadded and whitespace-padded, plus the full mixture
   and the pre-amendment blank cases unchanged. `TestCreateRefusesAnInvisibleOnlyTitle`
   (`internal/verb/utf8_doors_test.go:200-230`) is the door test: a
   ZWSP-only `--title` refuses `usage` at exit 1 with the door's existing,
   unchanged message, naming no rune and echoing none; the positive
   control mixes the same rune with a visible one and asserts it reaches
   the dump verbatim.
3. **`docs/v0-spec.md` 3.93 → 3.94**, status line (`:13`) and history
   entry (`:653-676`). §6.1's new "Text at a flag door" bullet landed at
   `:1461-1487`. Its first sentence: "a free-text flag whose door requires
   a value \"carrying text\" refuses a value that carries none, as a
   `usage` refusal at exit 1 writing nothing — and a value carries no text
   when, after leading and trailing **white space** is trimmed, every
   remaining rune is **invisible**." One clause was reworded from the
   proposal's draft at landing: where the draft said `import`'s corpus
   "does not pass through it (§10)", the landed text says the corpus
   "reaches it at the one place rev 3.93 already joined to the flag
   doors — the `criteria[]` text — and nowhere else" — verified true
   against `internal/verb/import_insert.go:103-116`, whose
   `validateCriterionText` calls `blankText(cr.text())` at `:106`.
4. **`docs/v0-test-design.md` rev 37 → 38.** New rows `TC-CRIT-84`
   (`:997`) and `TC-REG-35` (`:3373`). §13 recomputed: **1697 cases** —
   `contract` 1484, `char` 178, `regression` 35, no `pending` row.
5. **`docs/v0-entity-state-reference.md` untouched** — no diff against
   the state it landed at under `a-given-flag-carries-text` (`dd4b832`).
6. **Measurements re-derived from the committed body** (go1.26.6, per
   `go.mod`'s toolchain directive): the enumerated set has **463**
   members, **0** in ASCII, **1** overlapping `unicode.IsSpace` (U+0085
   NEL), **4** satisfying `unicode.IsLetter` (the four Hangul fillers) —
   all matching the proposal's and the commit message's figures.

**Residue**, already carried in "Consequences accepted": CGJ (U+034F),
private-use code points and unassigned code points still count as text;
a stored invisible-only value is not flagged by `verify`; `import`'s
`epics[].title`/other non-criterion text paths do not call `blankText`.

**Verification status.** Red before / green after re-run in a scratch
copy (`TestInvisibleRuneEnumeratesTheSpecSet`,
`TestCreateRefusesAnInvisibleOnlyTitle`); independently verified;
`make gates` exit 0. Task **#173** moved to DONE via bookkeeping commit
`f615b8a` ("#173 DONE — blank-text-names-its-invisible-set landed end to
end (bef7657, independently verified)").
