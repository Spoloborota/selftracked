# Change: the evidence sink normalizes what it captures

Target: `docs/v0-spec.md` §8.1, the **write-time text rules** class paragraph
(`docs/v0-spec.md:2062-2070` at drafting), which gains **one** sentence
naming `epic_criteria.evidence` as a value **normalized at its sink**
rather than refused at a door; and §6.2's `criteria` row
(`docs/v0-spec.md:1814`), whose `check` clause gains one clause saying what
the recorded evidence is guaranteed to hold. Revision bump: **the next free
number at application time** — the applier assigns it and does not trust
this paragraph's arithmetic (3.101 is current at drafting,
`docs/v0-spec.md:13`). History entry.

Code and files at application time:

- `internal/textrules/textrules.go` — a new exported normalizer beside the
  two predicates the package already owns (`ControlRune` at `:91`,
  `InvalidUTF8String` at `:120`), which it **reuses** rather than re-listing.
- `internal/verb/criteria.go` — `firstLine` (`:63-74`) keeps splitting the
  raw captured output on the first `\n` as it does today, and
  `executeCriterion` (`:49-61`) normalizes the **selected line** before it
  becomes `detail`; `firstLine`'s no-newline fallback loses its raw byte
  clip (`s[:clip]`, `:70-71`) in favour of `textrules.Clip`.
- `internal/verb/close_conditions.go` — `runOne` (`:217-237`) calls
  `validateText` on the assembled evidence **after** normalizing and before
  the `UPDATE` at `:226-228`.
- `internal/verb/criteria_test.go` (234 lines at drafting),
  `internal/verb/close_conditions_test.go` (172 lines) and
  `internal/textrules/textrules_test.go` (233 lines) — the new cases.
- `docs/v0-test-design.md` (rev 46 at drafting, `docs/v0-test-design.md:3`)
  — four contract rows and one regression row. §13's counts are recomputed
  by `scripts/check-test-design.py`, **never by hand**
  (`docs/v0-test-design.md:3670-3673`).
- `docs/v0-entity-state-reference.md` (rev 27 at drafting, `:3`) — the
  E-CRIT attribute listing (`:1268`) gains one clause.

Status: **proposed** · task **#193** ("`criteria check` stores subprocess
output in `epic_criteria.evidence` past every text gate"), filed
2026-08-13 (worklog event 815) and re-triaged 2026-08-29 (event 854) as a
confirmed defect · this is the record the landed amendment
`invalid-utf8-is-refused-at-every-text-door` named when it deferred the
choice — "That door needs its own tracker record and its own decision —
sanitize, escape, or refuse"
(`openspec/changes/invalid-utf8-is-refused-at-every-text-door/proposal.md:376-390`)
· review tier FULL (plan §5, D-EP7 — mandatory for anything touching the
spec) · **not yet applied**; the application addendum at the end is
reserved and is filled at landing.

The ruling this proposal drafts: **sanitize, not refuse.**
`epic_criteria.evidence` on this path is not a caller's argument — it is
the first line of a subprocess's own output, captured by `criteria check`.
A refusal would turn a stray byte printed by a criterion's command into a
failed check that blocks `epic close`, with no door at which the operator
could fix the text. So the sink normalizes: every byte sequence and every
rune the **write-time gate's own predicates** reject is replaced by
`U+FFFD`, the result is clipped rune-safe, and the write path then asserts
the gate over the assembled value.

Every line citation in this document is a **drafting-time** one, measured
against commit `5860bd9`. The working tree at drafting carries another
agent's in-progress amendment (`internal/verb/dict.go` and
`internal/verb/dict_token_test.go` modified, two untracked
`openspec/changes/` directories belonging to other waves), so every
citation into `docs/v0-spec.md`, `docs/v0-test-design.md` and
`docs/v0-entity-state-reference.md` was taken from `git show HEAD:<path>`,
never from the working copy. The landing will move some of them, and the
landed locations belong in the application addendum.

## Why

### A verb writes a value R17 says no verb can write

Measured at drafting on a throwaway tracker under `$TMPDIR` (the full
transcript is in "Evidence anchor"): a criterion whose command is
`printf 'ok\001\n'; exit 1` is added through `criteria add` — which gates
its text — and `criteria check` then stores a raw `0x01` byte in
`epic_criteria.evidence`. `verify` on that tracker reports:

    FAIL R17: epic "probe" criterion 1: evidence holds a control character
    (0x01) at rune 34; no verb wrote this value — it arrived through `load`
    or raw SQL; repair it at the source: re-write it through its owning
    verb where one exists, else repair the corpus and re-import, or repair
    the dump and `load --force`

Every clause of that finding is false. A verb wrote it. It did not arrive
through `load` or raw SQL. And the repair it names — "re-write it through
its owning verb" — is the very verb that produced it. R17's own subject
sentence is "**No verb can produce a finding here**"
(`docs/v0-spec.md:1992`), and `epic_criteria.evidence` is one of the three
columns it scans (`internal/rules/r17.go:77-78`). The defect is therefore
not merely a stored control byte: it is a rule whose stated ground is
falsified by a door in the same binary.

### The dump stops decoding, and R17 reports the encoding instead

The same throwaway, with `printf 'bad\377\n'; exit 1`: the tracked
`dump.sql` **fails to decode as UTF-8 at byte 19413**, and R17 reports
`evidence is not valid UTF-8 (first invalid byte at offset 36)` with the
same false provenance clause. §8.1's `UTF-8` is a claim about the dump
**file** — "the serializer copies column bytes, it does not transcode
them" (`docs/v0-spec.md:2072-2075`) — so this path breaks the artifact the
whole §8 contract is about.

### The byte clip manufactures the defect out of clean input

`firstLine`'s no-newline fallback cuts at a raw byte index
(`internal/verb/criteria.go:70-71`, `if len(s) > clip { return s[:clip] }`,
`clip = 120`). Measured on a third throwaway: a criterion whose command
prints `a` followed by **61** `U+00E9` runes and no newline — perfectly
valid UTF-8, not one control byte — is cut at byte 120, which lands
**inside** the 61st rune. The stored evidence ends in half a codepoint, the
dump fails to decode at byte 19617, and R17 goes red again. This is task
**#107**'s cut-mid-rune class at the one clip site in the codebase that
does not go through `textrules.Clip`, and it is reachable from input no
gate would ever have refused.

### Refusing is the wrong shape here, and the sibling amendment said so first

`runOne` is the **only** write into a TEXT column in `internal/verb` with
no `validateText` anywhere on its path; the neighbouring evidence door,
`criteriaMet`, calls it (`internal/verb/criteria.go:372`), and
`criterionText` calls it for the criterion's own text (`:189`). Wiring the
same call in would be the uniform fix — and it is the wrong one. A
criterion's command is the thing under test; its **output** is a report
about the run. A `\r` from a progress bar, an ANSI colour code from a test
runner, a stray byte from a compiler's diagnostic — each would turn a
criterion's verdict into a refusal about the criterion's *printout*, and
because close condition (3) re-executes criteria at close time
(`docs/v0-spec.md:1814`), that refusal would block `epic close` with no
door at which the operator could edit the offending text: `criteria edit`
rewrites the **criterion**, and resets `evidence` to empty rather than
writing it. The landed sibling reached this conclusion before the record
existed to carry it — "a subprocess's output is not a caller's argument, so
refusing it would fail a criterion for what its command printed"
(`openspec/changes/invalid-utf8-is-refused-at-every-text-door/proposal.md:376-390`).

## What changes

### 1. `docs/v0-spec.md` §8.1 — one sentence in the write-time text rules paragraph

The class paragraph today reads, in part (`docs/v0-spec.md:2062-2070`):

> These **write-time text rules** — this control-character gate, **the
> UTF-8 validity refusal**, and §4's identifier grammar and bounds —
> constrain what a **verb** may write, and nothing more. §8.5's loader
> validates statement shape and literal token form, not value domains, so a
> dump can seat text no verb would have accepted; §7's **R17** is this
> class's detection half.

It gains one sentence, for the applier to land as the amendment's normative
text:

> One value in the schema reaches a write door as **machine output rather
> than as a caller's argument**, and it is **normalized at its sink**
> instead of refused at a door (amendment
> `the-evidence-sink-normalizes-what-it-captures`):
> `epic_criteria.evidence` as `criteria check` records it, whose content is
> the first line of a criterion's own subprocess output. Before it is
> stored, every byte sequence and every rune **this class's own predicates**
> reject — and those two alone: **invalid UTF-8, and a C0 control character
> or DEL** — is replaced by `U+FFFD`, the value is clipped on a rune
> boundary, and the class's gate is then asserted over the result, so the
> stored value satisfies the same rule every refused door enforces and
> **R17 stays true of it**: no finding it could raise is one a verb
> produced. The guarantee reaches no further than that set: bidi and format
> runes pass through unmodified, exactly as they do at every write door,
> and how a stored value carrying one is *rendered* is a read-surface
> question this amendment does not answer. Normalization is the exception this
> sentence names and not a general licence — every other write door refuses,
> because a caller can be told to retype a value and a subprocess cannot.

The pass-through clause is deliberate and not an omission: a bidi override
or a format rune in a captured line is stored as the command printed it,
and what a read surface does with it is the subject of the two open
rendering tasks — **#183** ("A mixed title carrying a bidi override renders
raw in list/show/STATE.md while messages escape it") and **#198**
("`show`'s text mode renders stored prose raw: control bytes reach the
terminal unescaped"). Neither is decided here.

Note the target: the brief that commissioned this proposal names "§4's
write-time text rules paragraph". Measured at drafting, §4 spans
`docs/v0-spec.md:1061-1096` and carries only the **identifier** half of the
class — grammar and bounds (`:1087-1096`) — which `evidence` does not have,
being prose and not an identifier; the paragraph that states the class as a
class is §8.1's, at `:2062-2070`. The sentence lands there. The
discrepancy is recorded rather than silently resolved.

### 2. `docs/v0-spec.md` §6.2 — one clause on the `criteria` row

The `criteria` row's `check` clause today says `check` "records pass/fail +
timestamp as evidence" (`docs/v0-spec.md:1814`). It gains, immediately
after that phrase:

> — and what it records is **normalized, never refused**: the captured
> output is not a caller's argument, so an invalid byte sequence or a
> control character in it becomes `U+FFFD` and the line is clipped on a
> rune boundary (§8.1), leaving the criterion's own verdict, exit code and
> `met` flip untouched. A criterion never fails for what its command
> printed.

### 3. `internal/textrules` — the normalizer, built from the predicates already there

The package owns both halves of the write-time gate already —
`ControlRune` (`internal/textrules/textrules.go:91`, whose set is
`r < 0x20 || r == 0x7f`, measured, with **no** exemption for TAB or LF) and
`InvalidUTF8String` (`:120`). The normalizer is defined **in terms of
them**, never by re-listing a set, so a widening of the gate cannot leave
the sink behind. Proposed shape — the applier owns the final name and
comment prose, but the property that the replaced set is *the predicates'
set and not a copy of it* is the amendment's normative content and is not
to be paraphrased into a literal rune list:

    // Normalize replaces every byte sequence and every rune the write-time
    // text gate rejects with U+FFFD, so a value captured from a machine can
    // be stored under the same rule a value typed by an operator is
    // refused under. The rejected set is not listed here: it is whatever
    // InvalidUTF8String and ControlRune reject, which is what makes a
    // future widening of the gate reach this sink too.
    func Normalize(s string) string

Two properties it must have, and the tests that pin them: it is the
**identity** on any value the gate already accepts (nothing is rewritten
that did not have to be), and `ControlRune(Normalize(s))` and
`InvalidUTF8String(Normalize(s))` both report "not found" for **every**
input, including one that is nothing but invalid bytes.

### 4. `internal/verb/criteria.go` — split raw, then normalize and clip the line

The order is normative: **`firstLine` splits the raw output, the selected
line is normalized, and the normalized line is clipped rune-safe.**
`firstLine` (`:63-74`) keeps scanning `string(out)` — the raw
`CombinedOutput()` bytes — for the first `\n` exactly as it does today.
Normalizing first would destroy that split: `ControlRune`'s set is
`r < 0x20 || r == 0x7f` with **no** exemption, so `\n` (`0x0a`) is itself a
rejected rune and every line break in the capture would become `U+FFFD`,
leaving `firstLine` nothing to cut on and the fallback returning a clip of
the whole output. Splitting the raw bytes first is safe because `0x0a` is
never a UTF-8 continuation byte, so an invalid sequence cannot hide a line
break from the scan.

`executeCriterion` (`:49-61`) therefore applies the normalizer to the line
`firstLine` returned, before it becomes part of `detail`:

    // was: detail += ": " + firstLine(string(out)) + " (" + err.Error() + ")"
    line := firstLine(string(out))                       // raw split, unchanged
    line = textrules.Clip(textrules.Normalize(line), 120)
    detail += ": " + line + " (" + err.Error() + ")"

The applier owns the placement — normalizing and clipping inside
`firstLine`, after its split, is equivalent and satisfies the same normative
content. `firstLine`'s newline branch is rune-safe as it stands (Go's
`range` over a string yields byte indices that land on rune boundaries even
over invalid UTF-8); its no-newline fallback becomes
`textrules.Clip(s, clip)` (`internal/textrules/textrules.go:136-141`),
which slices `[]rune` and appends `ClipMark` (`…`, `:47`).

That swap changes two things about the fallback, and both are deliberate:
the bound's **unit** moves from 120 bytes to 120 runes, and a clipped value
now carries a visible `…` where it previously ended mid-word with no mark.
Both bring this site into line with every other clip in the codebase —
`Clip` is what `internal/state`, `internal/verb/prime.go`,
`internal/verb/tasks.go` and `internal/verb/terminal_epic.go` use — and the
marker is what makes a truncated line readable as truncated. Recorded in
"Consequences accepted" and, as the alternative of a 120-**byte** rune-safe
cut with no marker, in "Choices this ruling does not pin".

### 5. `internal/verb/close_conditions.go` — the gate is asserted, not skipped

`runOne` (`:217-237`) assembles `evidence` from `detail` plus the verdict
and the timestamp (`:219`) and writes it at `:226-228`. Between the two it
gains a `validateText("evidence", evidence)` call. By construction that
call cannot fire: `detail` is either the criterion's own text (which
`criteria add`/`criteria edit` already gated) or the normalized first line, and
the verdict and timestamp are literals. **That is the point.** The call
exists so that a future widening of the write-time rule which the
normalizer does not mirror becomes a **failing test** rather than a stored
violation and an R17 finding on a live tracker. Its production behaviour on
that unreachable path is an error return, not a silent store — a loud
failure being strictly better than the defect this amendment closes.

### 6. The revision-history entry

The spec's history gains an entry in the established form: what was wrong
(a verb writing the value R17 says no verb writes, and a byte clip
manufacturing invalid UTF-8 out of valid input), what the landing does
(normalize at the sink, clip on a rune boundary, assert the gate after),
and what it explicitly does not widen — the normalization exception is
named for one column and is not a general licence, and no other door stops
refusing. It names task **#193**.

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts are recomputed by
`scripts/check-test-design.py`, **never by hand**.

1. **A unit table over the normalizer**, in
   `internal/textrules/textrules_test.go` (233 lines at drafting), with
   every value built from an **escaped literal, never pasted** — the
   convention `internal/verb/utf8_doors_test.go` states because no tracked
   file in this repository holds the bytes these tests are about. Minimum
   cases: each of `0x00`, `0x01`, `0x09`, `0x0d`, `0x1f`, `0x7f` alone and
   embedded; a lone `0xff` and a truncated multi-byte sequence; a lawfully
   encoded `U+FFFD` in the input, which must survive unchanged and must not
   be mistaken for an invalid sequence (the distinction
   `InvalidUTF8String` draws at `:120-131` by decoded width); plain ASCII,
   a CJK ideograph and an emoji, all identity; and the round-trip property
   — for every case, `ControlRune` and `InvalidUTF8String` both report "not
   found" over the normalizer's output.
2. **A door test at `criteria check`**, in
   `internal/verb/criteria_test.go` or
   `internal/verb/close_conditions_test.go` (placement is unpinned choice
   3): a criterion whose command prints a control byte and exits non-zero
   → `criteria check` exits **1** (unchanged), the criterion stays unmet
   (unchanged), and the stored `evidence` holds **exactly one** `U+FFFD`,
   where the byte was — the command's trailing `\n` is consumed by
   `firstLine`'s split and never reaches the normalizer. The assertion that
   matters beyond the content: `verify` on the
   resulting tracker reports **no R17 finding**, and `dump.sql` decodes as
   UTF-8.
3. **The clip case**: a criterion whose command prints, with no newline, a
   value whose multi-byte rune straddles the fallback's boundary — the
   measured shape is `a` followed by 61 `U+00E9` runes, which today cuts
   inside the 61st — → the stored evidence ends on a **rune boundary**,
   carries `ClipMark`, and the dump decodes. This is `TC-REG-13`'s sibling
   at the one clip site that was not covered.
4. **The regression half**: a criterion whose command prints plain ASCII
   and exits non-zero stores evidence **byte-identical** to what it stores
   today. This row is what keeps the normalizer from being a rewrite of
   every evidence line, and it is what `TC-CRIT-27`, `TC-CRIT-29`,
   `TC-CRIT-37` and `TC-CRIT-38` (`docs/v0-test-design.md:1085,1087,1095,1096`)
   already assert in the pass/fail-plus-timestamp shape — none of them
   changes.
5. **The `validateText` assertion of item 5 above** is a test, not only a
   call: the test asserts that for each of the cases in obligations 2–4 the
   assembled evidence passes `validateText`, so a future rule drift is red
   here first.
6. **The red proof.** The applier runs the new tests against the
   **pre-amendment** code and records the failures rather than asserting
   they would fail. The precedent for demanding this empirically is
   `openspec/changes/rc-triage-verify-did-not-complete/proposal.md:51`,
   whose applied note records an assertion that "would have been green
   against the old script — vacuous". Here the discrimination is not in
   doubt — the "Evidence anchor" transcripts show the raw byte, the
   undecodable dump and the R17 finding today — but the *tests* must be
   shown to see it.
7. **Rows.** Four contract rows and one regression row, numbered after the
   highest existing ids — measured at drafting, `TC-CRIT-84`
   (`docs/v0-test-design.md:1162`) and `TC-REG-36` are the last of each, so
   the next free are `TC-CRIT-85` and `TC-REG-37`:
   - `TC-CRIT-85` — `printf 'ok\x01\n'` on a failing criterion → the stored
     evidence's captured line is `ok` plus **one** `U+FFFD` (the trailing
     `\n` was consumed by the split, not normalized); verdict, exit code and
     `met` unchanged, `verify` green.
   - `TC-CRIT-86` — `printf 'bad\xff\n'` → the captured line is `bad` plus
     **one** `U+FFFD`, same verdict and exit code, and `dump.sql` decodes.
   - `TC-CRIT-87` — the straddling-rune clip → rune-safe cut with
     `ClipMark`.
   - `TC-CRIT-88` — a `U+200B` in the output is stored **verbatim**, not
     replaced: the normalizer's set is the write-time gate's set, and
     §6.1's invisible set is a **flag-door** rule that gate has never
     carried (`docs/v0-spec.md:1657-1658`, amendment
     `blank-text-names-its-invisible-set`). The row pins the deliberate
     non-widening so a later reader does not take the omission for an
     oversight — see "Forks for the owner", fork 2.
   - `TC-REG-37` — plain ASCII output stored byte-identically.

   Exact ids and placement are unpinned choice 4; the applier re-derives
   both from the live document, other waves being in flight, and re-runs
   `scripts/check-test-design.py`.
8. **`docs/v0-entity-state-reference.md`** — the E-CRIT attribute listing
   (`:1268`, "`evidence`, with CHECK `met = 0 OR evidence <> ''`") gains one
   clause: that on the `criteria check` path the stored value is the
   normalized capture of the criterion's output, and on the `criteria met`
   path it is operator text that passed the write-time gate at the door —
   one column, two provenances, one guarantee. A "**Revision N** applies …"
   paragraph is required, and the number is the applier's.

## What this change does NOT do

- **It does not refuse anything, anywhere.** No door gains a refusal, no
  verb gains a non-zero exit it did not have, and `criteria check`'s exit
  code stays a function of the criteria's own commands. Because nothing
  refuses, the question of a new `§6.1` refusal token **dissolves**: none is
  minted, and the two tokens `validateText` already returns
  (`invalid-utf8`, `control-chars` — `internal/verb/pipeline.go:558-575`)
  are reached only on the unreachable assertion path of item 5.
- **It does not generalize the identifier-versus-prose distinction.** The
  §8.1 sentence names one column and the reason it is that column —
  machine output at a sink with no correction door. It does **not** open the
  distinction that task **#208**'s proposal opened, and no other prose
  column becomes normalized-rather-than-refused by this amendment.
- **It does not widen the normalized set to §6.1's invisible runes.** The
  brief that commissioned this proposal describes `validateText` as
  rejecting "the enumerated invisible set of W14"; measured at drafting,
  it does not — `validateText` (`internal/verb/pipeline.go:557-577`) calls
  `InvalidUTF8String` and `ControlRune` and nothing else, and
  `blank-text-names-its-invisible-set` states in as many words that the
  invisible set is a flag-door rule and that §8.1's gate "stays exactly
  that" (`docs/v0-spec.md:1657-1658`). Since the ruling's own instruction is
  to **reuse the same predicate and not re-list a set**, the invisible set
  is out by construction. It is raised as fork 2 rather than decided here.
- **It does not repair a stored value.** Measured at drafting on this
  repository's own tracker: `epic_criteria` holds **29** rows, **0** of
  which fail to decode as UTF-8 and **0** of which carry a C0 or DEL byte.
  The defect is latent here, not manifested, so nothing migrates and no
  `load --force` is needed. A tracker elsewhere that already carries such a
  value stays R17-red until it is repaired by the means R17 already names —
  this change stops the source, it does not rewrite history.
- **It does not touch `criteria edit` or `criteria add`.** Their text rules
  are unchanged, they keep refusing, and `edit`'s reset of `evidence` to
  empty is untouched.
- **It does not touch `import`.** A corpus's criteria rows are inserted
  under the doors they already have (`internal/verb/import_insert.go`) and
  no normalization is added there — a corpus is a file an operator can fix,
  which is exactly the property `evidence` lacks.
- **It does not change R17.** No clause, no predicate, no message, no
  severity, no partition. The rule keeps its set, keeps its "no verb wrote
  this value" sentence — and this amendment is what makes that sentence
  **true** of `epic_criteria.evidence`, which `internal/rules/r17.go:77-78`
  scans, rather than merely asserted.
- **It does not change `met`, the verdict, the exit code, the events row,
  or any `--json` document.** No schema change, no schema-version bump, no
  dump migration, no new verb, no new flag.

## Consequences accepted

- **A stored evidence line can now differ from what the command printed.**
  A control byte becomes `U+FFFD` and the operator reading `criteria show`
  sees a replacement character where their tool emitted a colour code. This
  is the trade the ruling makes: an unreadable byte in a report is better
  than a criterion that fails for its printout, and `U+FFFD` at least says
  *something was here*. The command's own output is unchanged on the
  terminal — only what is **stored** is normalized.
- **The guarantee is scoped to invalid UTF-8 and C0/DEL, and to nothing
  else.** Bidi and format runes — `U+202E` and its neighbours — pass
  through the sink unmodified, exactly as they pass through every other
  write door, because the sink mirrors the write-time gate's set and that
  set has never carried them. A criterion's command can therefore store a
  line that renders misleadingly on a read surface; that is a rendering
  defect, and it is the subject of tasks **#183** ("A mixed title carrying
  a bidi override renders raw in list/show/STATE.md while messages escape
  it") and **#198** ("`show`'s text mode renders stored prose raw: control
  bytes reach the terminal unescaped"), not of this amendment. Widening the
  sink past the gate is the drift item 5's assertion exists to prevent.
- **The clip's unit and shape change.** 120 bytes with no marker becomes
  120 runes with `…`. A long ASCII line therefore stores the same length as
  before, and a long multi-byte line stores up to three times as many bytes
  as it used to. `evidence` is unbounded in the schema and the dump is one
  line per row, so the cost is the dump's size and nothing else; the gain is
  one clip helper across the codebase instead of two rules.
- **Normalization is a new pattern in this codebase.** Every one of the
  other `validateText` call sites refuses; none sanitizes-then-stores, and
  `textrules.Escape` is used only by R17's finding renderer
  (`internal/rules/r17.go`). This amendment introduces the second shape
  deliberately, and the §8.1 sentence is worded to bound it to the one
  column so the pattern does not spread by imitation.
- **The assertion in `runOne` is dead code today.** It can only fire if a
  future rule widens the gate without widening the normalizer — which is
  precisely the drift it exists to catch. A reviewer who finds it
  unreachable has found the intended state, not a defect.
- **`U+FFFD` in the input is indistinguishable from `U+FFFD` the
  normalizer wrote.** A command that legitimately prints a replacement
  character stores one that reads as a repaired byte. Accepted: the
  alternative is a marker vocabulary in a report column, which is a larger
  change than the defect warrants.
- **`epic_criteria`'s `CHECK (met = 0 OR evidence <> '')` remains the only
  schema-level guard on the column** (`docs/v0-entity-state-reference.md:1268`).
  A raw `INSERT` still seats anything, and R17 still reports it — that
  division of labour is unchanged.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one.
Each carries this proposal's recommendation.

1. **Where the normalizer lives.** Recommended: `internal/textrules`,
   beside the two predicates it is defined in terms of, exported. The
   alternative — an unexported helper in `internal/verb` — would put the
   normalizer in a different package from its own definition and would be
   unavailable to any future sink. `internal/verb/criteria.go` does not
   import `textrules` today (its imports are at `:3-15`, measured) and
   gains the import; `internal/verb/close_conditions.go` (`:3-7`) does not
   need it.
2. **Whether the clip stays at 120 and in which unit.** Recommended:
   `textrules.Clip(s, 120)` — 120 **runes** plus `ClipMark`, as item 4 has
   it, because it is the one clip helper the rest of the codebase uses. The
   conservative alternative preserves today's 120-**byte** budget by
   cutting back to the preceding rune boundary with no marker; it keeps the
   dump's byte cost identical and is the narrower fix, at the price of a
   second clip rule in the codebase. Either satisfies the amendment's
   normative content, which is only that the cut is rune-safe.
3. **Which test file the door tests land in.** Recommended:
   `internal/verb/criteria_test.go`, which already holds the criteria
   verbs' unit cases; `internal/verb/close_conditions_test.go` is the
   alternative and is where `runOne`'s caller is exercised. Neither file
   currently touches `runOne`, `executeCriterion` or `firstLine` (measured
   at drafting: no test in `internal/verb` names any of the three), so the
   fixtures are new either way.
4. **The rows' ids and placement**, per obligation 7.
5. **Whether the §6.2 clause names `U+FFFD` by code point or says
   "replacement character".** Recommended: name the code point, as item 2
   does — §6.2's rows name concrete tokens elsewhere and a reader checking a
   stored line against the spec needs the exact rune.

## Forks for the owner

Neither is settled by the ruling as recorded, and this proposal drafts the
conservative branch of each so the amendment is applicable as written if
the owner does not want to decide.

1. **Refuse instead of normalize.** Drafted conservatively as
   **normalize**, per the ruling. The measured consequence of the
   alternative, so the choice is made on facts: `runOne` is reached from
   two callers (`internal/verb/close_conditions.go:161`, inside
   `runCriteria`), which serve `criteria check`
   (`internal/verb/criteria.go:447`) **and** `epic close`'s condition (3)
   (`closeBlockers`, `internal/verb/close_conditions.go:14`). A refusal
   there would therefore fail `criteria check` and **block `epic close`**
   whenever any criterion's command printed a stray byte on its first
   line — a `\r` from a progress bar, an ANSI colour code, a compiler
   diagnostic. The operator's remedies would be: change the criterion's
   command to filter its own output; or `criteria edit` the criterion,
   which rewrites the command text and resets `met` and `evidence`, losing
   the acceptance record; and on a **terminal** epic neither is available
   at all, since §6.4 refuses `criteria add`, `met` and `edit` there. There
   is no door that edits `evidence` directly. Against that, refusing is
   uniform with the other 20 `validateText` call sites and adds no new
   pattern to the codebase. Deciding this does not block application of the
   normalizing branch; reversing it later is a change to one function and
   its rows.
2. **Whether §6.1's invisible set joins the normalized set.** Drafted
   conservatively as **no** — the normalizer's set is the write-time gate's
   set by construction, and `blank-text-names-its-invisible-set` ruled the
   invisible set a flag-door rule that §8.1's gate does not carry
   (`docs/v0-spec.md:1657-1658`). The live alternative: a criterion whose
   command prints a zero-width space stores a line that renders shorter
   than it is, which is the same "records nothing and looks recorded"
   complaint that ruling was written about — so folding it in is arguable,
   not absurd. It is not drafted because doing it would mean the sink
   enforces a **stricter** rule than the gate it is supposed to mirror,
   which is exactly the drift item 5's assertion exists to prevent, and
   because R17 would not detect the residue either way. `TC-CRIT-88` pins
   the conservative branch so the choice is visible in the suite.

## Evidence anchor

Measured 2026-08-29 against commit `5860bd9`. The working tree carries
another agent's in-progress amendment, so the three normative documents
were read through `git show HEAD:<path>` and never from the working copy;
the code citations are from the working tree, whose only modified files are
`internal/verb/dict.go` and `internal/verb/dict_token_test.go` — neither
touched by this proposal. Every command below is read-only against this
repository; **no command wrote to this repository's `.selftracked/`**, no
`sqlite3` was run against its database, and the reproductions ran on
throwaway trackers created with `mktemp -d` under a non-empty `$TMPDIR`,
each with its own `git init`, using a binary built from this commit into a
temporary directory.

The door, unchanged since before this conveyor's window:

    internal/verb/close_conditions.go:217-237   runOne — no validateText
    internal/verb/close_conditions.go:226-228   the UPDATE
    internal/verb/criteria.go:49-61             executeCriterion — CombinedOutput()
    internal/verb/criteria.go:63-74             firstLine
    internal/verb/criteria.go:70-71             `if len(s) > clip { return s[:clip] }`
    internal/verb/pipeline.go:557-577           validateText — the gate it skips
    internal/verb/criteria.go:189,372           the two sibling calls that DO gate
    internal/textrules/textrules.go:91,120      ControlRune, InvalidUTF8String
    internal/textrules/textrules.go:136-141     Clip
    internal/rules/r17.go:77-78                 epic_criteria: epic, criterion, EVIDENCE

`ControlRune`'s set, read at `:91-97`, is `r < 0x20 || r == 0x7f` — the
whole of C0 with **no** exemption, DEL included.

Reproduction 1 — a control byte, on a throwaway tracker:

    $ selftracked criteria add probe --text '$ printf '\''ok\001\n'\''; exit 1'
    $ selftracked criteria check probe
      criterion 1: FAIL printf 'ok\001\n'; exit 1: ok<0x01> (exit status 1) @ …
      {"error":{"code":"criteria","message":"a runnable criterion failed"}}   exit=1
    $ od -c .selftracked/dump.sql | grep epic_criteria …
      …  '   F   A   I   L    …    :       o   k 001       (   e   x   i   t …
    $ selftracked verify
      FAIL R17: epic "probe" criterion 1: evidence holds a control character
      (0x01) at rune 34; no verb wrote this value — it arrived through `load`
      or raw SQL; …                                     verify full: 1 violation

The `001` in the `od -c` output is the raw byte, stored. The dump still
decodes here (a C0 byte is valid UTF-8); the finding is the
control-character half.

Reproduction 2 — invalid UTF-8, on a second throwaway:

    $ criterion:  $ printf 'bad\377\n'; exit 1
    $ python3 — dump.sql decodes as UTF-8?  → NO, fails at byte 19413
    $ selftracked verify
      FAIL R17: epic "probe" criterion 1: evidence is not valid UTF-8 (first
      invalid byte at offset 36); no verb wrote this value — …

Reproduction 3 — the byte clip manufacturing invalid UTF-8 from valid
input, on a third and fourth throwaway. Sixty `U+00E9` runes and no
newline is 120 bytes, which the fallback does not cut (`len(s) > clip` is
false) and which stores intact and decodes. Sixty-one of them behind one
ASCII `a` is 123 bytes, the cut falls at byte 120 **inside** a rune, and:

    $ criterion:  $ python3 -c "…chr(97)+chr(0x00e9)*61"; exit 1
    $ stored evidence ends: …ééé<half rune>  (exit status 1) @ …
    $ python3 — dump.sql decodes as UTF-8?  → NO, fails at byte 19617
    $ selftracked verify
      FAIL R17: epic "probe" criterion 1: evidence is not valid UTF-8 (first
      invalid byte at offset 198); no verb wrote this value — …

The subprocess printed nothing invalid. The clip made it invalid. That is
the `#107` class, and it is why obligation 3 exists.

This repository's own tracker, as of dump `0c8204370234`: `epic_criteria`
holds **29** rows, **0** failing to decode as UTF-8 and **0** carrying a
C0 or DEL byte — the defect is latent here, which is why nothing migrates.

The documents' revisions at drafting, read through `git show HEAD:`:

    docs/v0-spec.md:13                    Status: **DRAFT, revision 3.101 — for owner review.**
    docs/v0-test-design.md:3              Revision 46, 2026-08-29.
    docs/v0-entity-state-reference.md:3   Revision 27, 2026-08-29.

Test-design anchors: §13's counted totals are **1721 cases** across 28
section prefixes, `TC-CRIT` **84** (`docs/v0-test-design.md:3675-3681`);
the highest existing ids are `TC-CRIT-84` (`:1162`) and `TC-REG-36`. The
neighbouring rows this change must leave green: `TC-CRIT-27` (`:1085`),
`TC-CRIT-29` (`:1087`), `TC-CRIT-37`/`TC-CRIT-38` (`:1095-1096`), the
terminal-epic pair `TC-CRIT-46`/`TC-CRIT-47` (`:1104-1105`, the
`persist=false` branch this change never reaches), and `TC-REG-13`
(`:3558`), the `#107` rune-boundary precedent obligation 3 extends.

No test in `internal/verb` exercises `runOne`, `executeCriterion` or
`firstLine` at drafting — the fixtures are new. File sizes at drafting:
`internal/verb/criteria_test.go` 234 lines,
`internal/verb/close_conditions_test.go` 172,
`internal/verb/utf8_doors_test.go` 303,
`internal/textrules/textrules_test.go` 233.

The directory name was free before this directory was created:

    $ ls openspec/changes/ | grep -c 'sink\|normaliz'   → 0 at drafting
    $ ls openspec/changes/ | wc -l                      → 113 at drafting

Files read this pass, in full or at the cited ranges:
`internal/verb/close_conditions.go:1-20,138-175,217-237`,
`internal/verb/criteria.go:1-25,49-74,189,372,447`,
`internal/verb/pipeline.go:454-500,557-577`,
`internal/textrules/textrules.go:44-47,82-141`,
`internal/rules/r17.go:22-112`,
`docs/v0-spec.md:13,1061-1096,1814,1992,2050-2090` (via `git show HEAD:`),
`docs/v0-test-design.md:3,1085-1096,1162,3558,3668-3690` (via `git show HEAD:`),
`docs/v0-entity-state-reference.md:3,1262-1276,1330,1357-1362` (via `git show HEAD:`),
`openspec/changes/invalid-utf8-is-refused-at-every-text-door/proposal.md:376-390`,
`openspec/changes/blank-text-names-its-invisible-set/proposal.md` (788 lines,
as the structural template), `Makefile:160`.

## Verification

The commands whose exit 0 closes the story, in order:

1. The new tests run against the **pre-amendment** code — exit **non-zero**,
   proving they discriminate (obligation 6). Recorded as a transcript in
   the application addendum.
2. `go test ./internal/verb/ ./internal/textrules/` — exit 0.
3. `go test ./...` — exit 0, catching any package that asserted on the old
   evidence shape.
4. A throwaway-tracker repro **after** the change, in the form the
   "Evidence anchor" uses for the before: a criterion whose command is
   `printf 'ok\x01\n'; exit 1` stores evidence whose captured line is `ok`
   followed by a **single** `U+FFFD` — the trailing `\n` is consumed by
   `firstLine`'s split before the normalizer runs, so it does not become a
   second one; `criteria check` still exits 1; `dump.sql` decodes as UTF-8;
   and `selftracked verify` on that throwaway reports **no R17 finding**.
   Built from escaped literals, on a fresh `mktemp -d` under a non-empty
   `$TMPDIR`, never against this repository's tracker.
5. The clip repro after the change: `a` plus 61 `U+00E9` runes with no
   newline → stored evidence ends on a rune boundary carrying `ClipMark`,
   the dump decodes, `verify` green.
6. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, its recomputed counts quoted (run by `make gates` as well;
   named separately because §13's counts are the rider's evidence).
7. `make gates` — exit 0 (`Makefile:160`), which carries `build`, `vet`,
   `test`, `lint`, `fix-check`, `vuln`, `check-pins`, `check-copies`,
   `check-doc-links`, `check-test-design`, `test-e2e` and `binaries`.
8. `selftracked verify` on this repository's own tracker — exit 0,
   confirming that nothing about the 29 existing `epic_criteria` rows
   changes.

Tracker evidence a fresh-context reviewer will look for: task **#193**
moved to its terminal status with a `status_note` naming this amendment and
the applying commit; a worklog row whose `gate` field carries the exit-0
results of 2, 6 and 7 above and whose `review` field records the
fresh-context re-run; and the spec's revision line (`docs/v0-spec.md:13`)
reading one revision higher than whatever it holds at application time,
with the matching history entry.

## Application addendum (2026-08-29)

Recorded at application time, when the proposal's wording met the live
documents. Proposal commit `80b0778`; applying commit `3b1eb7b`, whose file
list is `docs/v0-entity-state-reference.md`, `docs/v0-spec.md`,
`docs/v0-test-design.md`, `internal/textrules/textrules.go`,
`internal/textrules/textrules_test.go`, `internal/verb/close_conditions.go`,
`internal/verb/criteria.go` and `internal/verb/criteria_test.go` — eight
files, 415 insertions, 17 deletions (`git show --stat 3b1eb7b`). The line
citations below are the **landed** ones, re-derived from the committed
files rather than trusted from drafting.

1. **The order landed as drafted, in `internal/verb/criteria.go`**: `const
   evidenceClip = 120` (`:70`) and `firstLine` (`:84-92`) still split the
   raw `CombinedOutput()` bytes on the first `\n` first — the doc comment
   states why (`:73-83`): `ControlRune` rejects `0x0a` with no exemption, so
   normalizing before the split would turn every line break into `U+FFFD`
   and leave nothing to cut on. The applier took the placement the proposal
   left open (item 4): `Normalize` then `Clip` run **inside** `firstLine`,
   after its own split, on the return line
   (`return textrules.Clip(textrules.Normalize(line), evidenceClip)`,
   `:92`) — equivalent to the drafted `executeCriterion`-level composition
   and permitted by the same item.
2. **`textrules.Normalize` landed as drafted**
   (`internal/textrules/textrules.go:161-184`): identity on any value
   `InvalidUTF8String` and `ControlRune` both accept, otherwise a byte-wise
   scan that writes `utf8.RuneError` for a rejected unit and the decoded
   rune otherwise — a lawfully-encoded `U+FFFD` in the input survives
   unchanged because the predicate, not the rune value, decides.
3. **The gate is asserted, not skipped, in `runOne`**
   (`internal/verb/close_conditions.go:217-248`): a `validateText("evidence",
   evidence)` call (`:234-236`) sits between assembling `evidence` and the
   `UPDATE` (`:237-239`), exactly the placement item 5 drafted. By
   construction it cannot fire today — `detail` is either the criterion's
   own gated text or the normalized, clipped line, and the verdict and
   timestamp are literals — so its only live effect is that a future
   widening of §8.1's gate the sink does not mirror becomes a failing test
   rather than a stored violation.
4. **One deviation the implementer recorded**: obligation 3's measured
   shape — `a` followed by 61 `U+00E9` runes, 123 bytes, no newline — is 62
   runes, inside the new 120-**rune** bound, so it is stored **whole and
   carries no `ClipMark`** rather than the marked-clip shape a reader might
   expect from "the clip case" heading; `TC-CRIT-87` asserts both halves —
   the straddling shape stored whole, and a separate 130-rune input clipped
   and marked past the bound — so the non-obvious case is pinned rather
   than left implicit.
5. **`docs/v0-test-design.md` revision 50 → 51.** Four contract rows land
   under §7's `E-CRIT` family and one regression row under §10, numbered
   after the highest ids **at landing time** rather than at drafting: the
   proposal's own obligation 7 anticipated `TC-CRIT-85` and `TC-REG-37` as
   next-free, but the sibling amendment
   `a-parked-filter-names-only-the-statuses-that-can-be-parked` claimed
   `TC-REG-37` first (`docs/v0-test-design.md:3623`), so the ids re-derive
   to `TC-CRIT-85`…`TC-CRIT-88` (`docs/v0-test-design.md:1258-1261`) and
   `TC-REG-40` (`docs/v0-test-design.md:3693`) — `TC-CRIT-85`..`87` for the
   control-byte, invalid-sequence and clip cases, `TC-CRIT-88` for the
   deliberate non-widening (a zero-width space stored verbatim, `spec:§6.1`
   cited and not folded into the normalized set, per Fork 2 below), and
   `TC-REG-40` for the plain-ASCII byte-identity case. §13's counts,
   recomputed by `scripts/check-test-design.py`: **1734 cases** — `contract`
   1516, `char` 178, `regression` 40 — `TC-CRIT` 88 total, `TC-REG` 40
   total.
6. **`docs/v0-spec.md` revision 3.105 → 3.106**, the status line
   (`docs/v0-spec.md:13`) and the history entry
   (`docs/v0-spec.md:899-916`) both. The entry states the premise — a
   verb wrote into `epic_criteria.evidence` the value §7's R17 says no verb
   can write, and a raw-byte clip could cut inside a multi-byte rune — and
   the ruling: sanitize at the sink, not refuse, because a subprocess's
   output is not a caller's argument.
7. **§8.1 gains the one sentence drafted**
   (`docs/v0-spec.md:2178-2196`, inside "### 8.1 Serializer contract",
   `:2142`): the value normalized at its sink instead of refused at a door
   is named — `epic_criteria.evidence` as `criteria check` records it —
   the replaced set stated as exactly the class's own two predicates
   (invalid UTF-8, C0 plus DEL), and the pass-through of bidi and format
   runes stated as deliberate and not general licence.
8. **§6.2's `criteria` row gains the clause drafted**
   (`docs/v0-spec.md:1924`, one row): "what it records is **normalized,
   never refused**: the captured output is not a caller's argument, so an
   invalid byte sequence or a control character in it becomes `U+FFFD` and
   the line is clipped on a rune boundary (§8.1), leaving the criterion's
   own verdict, exit code and `met` flip untouched."
9. **`docs/v0-entity-state-reference.md` revision 31 → 32.** The **E-CRIT**
   card's attribute listing gains the clause drafted
   (`docs/v0-entity-state-reference.md:515-534`): `evidence` now states its
   two provenances — operator text on the `criteria met` path, the
   normalized subprocess capture on the `criteria check` path — and the one
   guarantee both satisfy. The clause lands on Attributes & constraints and
   not on Invariants, since R17 re-checks nothing new; no `SS-n`/`T-n` id
   moves, no card, state or invariant changes.
10. **The red-before proof landed, and re-runs the same today.** Rebuilding
    the new `criteria_test.go` subtests against the pre-amendment production
    code (commit `1896501`, `firstLine`'s old raw byte cut, `runOne` with no
    `validateText` call) fails **4 of the 6** new subtests: the two
    `TestCriteriaCheckNormalizesTheCapturedLine` cases that carry a control
    byte or an invalid sequence, and both
    `TestCriteriaCheckClipsTheCapturedLineOnARuneBoundary` cases (the
    straddling shape and the past-bound clip); the plain-ASCII regression
    case and the invisible-rune non-widening case pass unmodified either
    way, exactly as obligation 6 predicted before the code existed to prove
    it.
11. **No schema change, no schema-version bump, no dump migrates, no new
    verb, no new flag.** The diff touches no file under `internal/schema/`;
    `internal/verb/criteria.go`'s and `internal/verb/close_conditions.go`'s
    only behavioural changes are the ones items 1 and 3 name.

**Test helpers.** `criteriaEvidence` (`internal/verb/criteria_test.go:243-265`)
seeds one runnable criterion on the close-conditions fixture epic and runs
condition (3)'s engine with `persist=true`, returning the stored
`epic_criteria.evidence`; `capturedLine`
(`internal/verb/criteria_test.go:273-289`) asserts the stored value passes
`validateText` and still opens on the `FAIL <command>:` verdict, then
extracts the captured line the case compares against.

**Verification status.** Re-run at application time against the committed
tree (`3b1eb7b`), separately from the working copy, since this repository
carried an unrelated uncommitted change at verification time that this
change does not touch: `go build ./...` and `go vet ./...`, clean; `go test
./...`, all packages `ok`; `python3 scripts/check-test-design.py --manifest
test/expected-fail.txt`, exit 0, the recomputed §13 counts above (1734
cases, `TC-CRIT` 88, `TC-REG` 40); `scripts/check-doc-links.sh`, exit 0; and
a throwaway `selftracked init` tracker (`mktemp -d`) with one runnable
criterion whose command is `printf "ok\001\n"; exit 1` — `criteria check`
stored evidence containing **exactly one** `U+FFFD` where the control byte
was, and the tracked `dump.sql` decoded as UTF-8 end to end. `make gates`
exits 0 in the repository checkout, its `lint` step included — the
Makefile exports `CGO_ENABLED=0` and `go tool golangci-lint run ./...`
reports 0 issues under it (re-run by the orchestrator after the landing).
A lint run on a `git archive` extraction of the same commit outside the
checkout reported findings in files this change does not touch; the
checkout run is the gate, and it is green. Independently verified. Task **#193** moved to
DONE via the bookkeeping commit `2a0a543` ("Bookkeeping: #193 DONE — the
evidence sink normalizes what it captures (independently verified)"); its
note names the same anchors (proposal `80b0778`, spec 3.106, test-design rev
51, entity-ref rev 32) and records the fresh-context re-run of `go test`,
`check-test-design.py`, `check-doc-links.sh`, `make gates` and `verify`, all
exit 0, plus the throwaway repro. The two owner forks are left as drafted,
unratified: **refuse instead of normalize** (drafted conservatively as
normalize — a refusal at `runOne` would fail `criteria check` and block
`epic close` on a stray byte from a criterion's own output, with no repair
door on a terminal epic) and **whether §6.1's invisible set joins the
normalized set** (drafted conservatively as no — folding it in would make
the sink enforce a stricter rule than the gate it mirrors, which is the
drift the amendment's own consequences section rules out; `TC-CRIT-88` pins
the conservative branch). Bidi and format runes stay pass-through by the
same ruling and are the committed, not-yet-applied proposal
`text-mode-shows-the-rune-instead-of-obeying-it` (commit `7e4b387`, tasks
#183 and #198) — the rendering half of the pass-through this amendment
declares but does not itself close.
