# Change: a flag that was given carries text — the seven descriptive doors, and the two places a blank value already showed

Target: `docs/v0-spec.md` §6.2, whose signature-conventions preamble
(`docs/v0-spec.md:1429-1470`) gains one clause: an **optional** free-text
flag that is **given** carries text, and a given-but-blank value is a
`usage` refusal at exit 1. §6.1's flag-presence bullet
(`docs/v0-spec.md:1353-1359`) already fixes what "given" means — "an
optional string flag counts as **given** only when its value is
non-empty" — and this clause is the second half it never stated: what a
door does with a value that is present, non-empty by `len()`, and empty
in meaning. Revision bump: the next free number at application time (3.89
is current at drafting, `docs/v0-spec.md:13`; W11 and W12 also touch the
spec in this conveyor, so the applier assigns the number rather than this
document).

Code and files at application time, **in this order** — the two mechanical
fixes first, then the seven flag doors, then the corpus door the ruling
sends with them, because each mechanical fix stands on its own and is
verifiable before the class predicate exists. Everything below is one Go
package, `verb`, so the predicate is shared without a new export.

- `internal/verb/relations.go` — **mechanical fix 1**, the dangling
  separator: `relAddTx`'s render branch (`internal/verb/relations.go:123`,
  `if note != ""`) becomes trimmed, so a whitespace-only note no longer
  produces the event detail `add relates #2: ` with nothing after the
  separator.
- `internal/verb/tasks.go` — **mechanical fix 2**, the IN-REVIEW-exit gap:
  `setStatus` (`internal/verb/tasks.go:834`) gains a screen immediately
  **after** its `requireClosingNote` call (`:852`), so a non-closing
  transition — the IN-REVIEW exit to OPEN / NEEDS-TRIAGE / DUPLICATE
  included — refuses a given-but-blank `--note` in the verb rather than
  storing it. `requireClosingNote` (`:892-901`) is untouched and keeps
  running first, so a DONE/WONT-DO close with a blank `--note` keeps the
  `constraint` class `TC-REG-30` already asserts.
- `internal/verb/pipeline.go` — the class predicate: a new
  `refuseBlankGiven(door, flagName, s string) error` beside
  `refuseBlankOverwrite` (`internal/verb/pipeline.go:444-452`), testing
  `s != "" && blankText(s)` — the same "given" test §6.1 fixes, over the
  same `blankText` (`:436`) every other door already uses. It is a third
  member of a family that already has two, not a new mechanism.
- `internal/verb/tasks.go` — door 1, `create --note`: the screen joins
  `createTarget`'s existing loop and `--title` check
  (`internal/verb/tasks.go:255-262`).
- `internal/verb/worklog.go` — doors 2, 3 and 4, `worklog add
  --note`/`--gate`/`--review`: the screen joins `validateWorklogText`
  (`internal/verb/worklog.go:114-129`), called at `:49`.
- `internal/verb/stories.go` — door 5, `story done --review`: the screen
  joins `storyDoneVerb`'s existing `blankText` line
  (`internal/verb/stories.go:396`), which today covers `--commits` and
  `--gate` and not `--review`.
- `internal/verb/dict.go` — door 6, `paths set --note`: the screen joins
  `pathsSet`'s `validateText` call (`internal/verb/dict.go:238`).
- `internal/verb/relations.go` — door 7, `rel add --note`: the screen
  joins `relAdd`'s `validateText` call (`internal/verb/relations.go:94`),
  in the verb body before the transaction, where every other pre-write
  refusal on this verb sits.
- `internal/verb/import_insert.go` — the corpus-side analogue the ruling
  names: `validateCriterionText`'s bare `cr.text() != ""`
  (`internal/verb/import_insert.go:97-110`) becomes trimmed, so a
  whitespace-only criterion text is refused with the corpus locator this
  door already composes — `epics[] row N (epic "SLUG") criteria[] row M`
  — and the file's existing two-spelling message.
- `test/surface/surface_test.go` — the `TC-REG-30` table
  (`TestWhitespaceOnlyFreeTextFlagsRefused`, `test/surface/surface_test.go:290`)
  gains the eight new refusal cases and their two negative controls; its
  stated bound (`:284-289`) is extended, not replaced.

Riders at application time: `docs/v0-test-design.md` (rev 33 at drafting,
`docs/v0-test-design.md:3`) — `TC-REG-30` (`:3362`) names the doors it
covers **exhaustively** and that list excludes `worklog add`, `paths set`
and `rel add`, so the exclusion is not a comment to update but a sentence
that becomes false; and `docs/v0-entity-state-reference.md` (rev 20 at
drafting, `:3`) — E-TASK invariant (c) (`:1671-1675`) records the trigger's
non-emptiness gap as an *honest gap*, and after this change that gap is
closed on the verb path and open only off it, which is a different
sentence. §13's counts in the test-design are recomputed by
`scripts/check-test-design.py`, **never by hand**.

**No schema change, no schema-version bump, no dump migrates, and
`internal/schema/ddl.sql` is NOT edited** — see "Forks raised and resolved"
below, which is where the trigger's own `TRIM` gap goes. No new verb, no
new flag, no change to any verb's arity, no `--json` **success** document
changes, and no `verify` rule moves partition or changes its predicate,
message or severity. No Makefile target changes its signature.

Status: **proposed** · owner ruling on task **#172** ("Optional free-text
flags with no emptiness check at all store whitespace-only values", raised
2026-08-11), adjudicated 2026-08-13 and recorded verbatim in the task's
`status_note` at that date · re-triaged 2026-08-29, verdict "ruling alpha
holds, unsuperseded" · review tier FULL (plan §5, D-EP7 — mandatory for
anything touching the spec) · **not yet applied**; the application
addendum at the end is reserved and is filled at landing.

The ruling, quoted as the ground of everything below (#172, 2026-08-13,
read from `git show 6ca34eb:.selftracked/dump.sql` line 540 — the live
`status_note` has since been overwritten by the 2026-08-29 triage note,
and the `edit` event that replaced it clips both operands at 40 runes per
§5.9, so the commit is the only full copy):

> "Adjudicated 2026-08-13, split: (1) mechanical half, no fork — blankText
> at set-status --note for non-closing transitions (three spaces currently
> satisfy the IN-REVIEW-exit trigger's owner-verdict contract, measured:
> the trigger tests bare emptiness) and the rel add dangling-separator
> render fix; (2) owner ruling: option alpha for the remaining seven
> descriptive doors (create/worklog gate,review,note/story done
> --review/paths set --note/rel add --note) — refuse whitespace-only with
> blankText, the shape the repo chose twice, via a small amendment since
> the refusals are unstated in the 6.2 rows; import_insert.go:99's
> bare-emptiness analogue rides the same change with its own
> corpus-locating message."

Every clause of that ruling is carried, `import_insert.go`'s corpus-side
analogue included. An earlier draft of this document scoped the corpus
half out; the ruling says it "rides the same change", the ruling outranks
a drafting brief, and it is item 9 of "What changes" below. Its
resolution is recorded under "Choices this ruling does not pin" (7).

Every line citation in this document is a **drafting-time** one, true
against commit `dcf5957`, and every repro below was run against a binary
built from that commit into a throwaway instance. The landing will move
some of these citations, and the landed locations belong in the
application addendum at the end.

## Why

### The door-by-door emptiness rule has a whole half that was never written down

Task #163 (commit `d52edbe`) introduced `blankText`
(`internal/verb/pipeline.go:436`) and carried it to every free-text flag
door **that already tested emptiness by a bare `== ""`**. That was a
mechanically defined class — a sweep over an existing spelling — and its
boundary was the sweep's, not the contract's. The doors that tested
emptiness **not at all** were outside it by construction, and #172 is the
list of what fell out.

The predicate's own doc comment states the class it belongs to
(`internal/verb/pipeline.go:422-435`): "It is the ONE predicate every
free-text flag door tests for emptiness, so the class cannot drift back
into per-door spellings." Seven doors do not test for emptiness at all,
so the sentence is true of the doors that call it and false of the class
it names.

The spec says nothing either way. A grep of `docs/v0-spec.md` for
`carrying text`, `carries no text`, `free-text flag`, `nothing but
whitespace` and `whitespace-only` returns **one** hit — `docs/v0-spec.md:1490`,
the `config` row, which is the *exception*: a whitespace-only
`production_globs` is a sanctioned opt-out. The rule the exception is an
exception to is written in no section. The nearest thing is §6.1's
flag-presence bullet (`docs/v0-spec.md:1353-1359`), which fixes what
"given" means and stops there.

### Every symptom the ruling names still reproduces, byte for byte

Measured 2026-08-29 against a binary built from `dcf5957`, in a throwaway
git repository under `$TMPDIR` (full transcript in "Evidence anchor"):

- `create --title "t one" --note "   "` → exit **0**; `show '#1' --json`
  returns `"note":"   "`.
- `set-status '#1' IN-REVIEW --note "under review"` then `set-status '#1'
  OPEN --note "   "` → exit **0**, `#1 IN-REVIEW -> OPEN`, and `show`
  returns `"note":"   "`. The IN-REVIEW exit is the one transition the
  schema was given a tooth for, and three spaces walk past it.
- `rel add '#1' relates '#2' --note "   "` → exit **0**, and the events
  trail carries `rel add relates #2:    ` — a separator introducing
  nothing.
- `story done demo S1 --commits "legacy: none" --gate "go test ./..."
  --review "   "` → exit **0**.
- `worklog add demo --story S1 --state DONE --corrects 2 --note "  "
  --gate "  " --review "   "` → exit **0**, and `show epic:demo/S1
  --json` returns the appended episode carrying `"note":"  "`.
- `paths set code src --note "  "` → exit **0**, row written with the
  blank note.

### The IN-REVIEW exit is the case where a blank value is a false record

The other six doors store a value nobody reads as a promise. This one is
different, and the difference is written in three places:

- `internal/schema/ddl.sql:272-284` — the trigger `tasks_inreview_exit_note`
  exists because "Leaving IN-REVIEW consumes an owner verdict; the
  ratification note must be present (§6.2 set-status)". Its WHEN clause is
  `NEW.status_note = ''` (`:283`) — bare equality. Its own comment calls
  itself a "Schema tooth for non-emptiness only".
- `docs/v0-entity-state-reference.md:1671-1675` — invariant (c) records
  the same thing as an *honest gap*: "the trigger checks non-emptiness
  only, so a raw UPDATE leaving a stale prior verdict passes".
- `docs/v0-entity-state-reference.md:1725-1732` — §5.5.1's preamble says
  the enforcing layer is "the **trigger** … not a verb precheck", and
  §5's enforcement map "list[s] no verb-side layer for it".

The gap was scoped to a *raw UPDATE*. What the repro shows is that the
verb path has it too: three spaces through `set-status` satisfy a contract
that says an owner verdict was recorded. That is not a stale verdict, it
is no verdict wearing the shape of one, written by the sanctioned door.

### The worklog is append-only, so a blank cell there is permanent

`worklog add` writes three of the seven doors, and §5.7's worklog admits
no delete and no update by any verb. A whitespace-only `--gate` on a
correction row is a cell that renders empty, is stored non-empty, and
cannot be withdrawn — the same argument the repository has already used
twice at this door: `worklog-commits-shape-is-gated` gates `--commits`
because "a mistyped cell that reaches the append-only worklog cannot be
taken back by any verb" (`internal/verb/stories.go:404-408`), and
`reimport-into-a-carrying-epic-refuses` closes the import door for the
same reason (`docs/v0-spec.md:1492`). A door already twice closed on
irreversibility grounds is not one to leave open on a third.

### The rel-add render is the one symptom a reader can see

`relAddTx` composes its event detail (`internal/verb/relations.go:122-125`)
and appends `": " + note` under a bare `if note != ""`. With a
whitespace-only note the reader gets `add relates #2: ` — a colon
promising a reason, followed by invisible bytes. This is a **render**
defect, not a gate defect, and it is worth its own line because it is
fixed independently of the gate: after both land the branch is
unreachable through the verb, but the render fix is the one that makes
the trail honest even before the gate exists.

## What changes

### 1. `internal/verb/relations.go` — mechanical fix 1, the render

`relAddTx`'s detail branch (`internal/verb/relations.go:123`) becomes
trimmed:

```go
	detail := "add " + typ + " " + ref.TaskRef(to)
	if !blankText(note) {
		detail += ": " + note
	}
```

with a comment stating why this render trims where `createDetail`'s
deliberately does not. `createDetail` (`internal/verb/tasks.go:240-250`)
keeps a bare `== ""` under an explicit #163 comment: "this branch
RENDERS, it does not gate … Trimming here would put the stored column and
the events detail on two different readings of the same value." That
reasoning holds only while the column can hold a blank. Here the gate in
§7 below removes that possibility, so after both land the two readings
cannot diverge; and in the ordering this document fixes — this fix first —
the divergence it creates for one step is strictly better than a
separator introducing nothing.

### 2. `internal/verb/tasks.go` — mechanical fix 2, the IN-REVIEW exit

`setStatus` (`internal/verb/tasks.go:834`) gains one call immediately
after the existing `requireClosingNote` call at `:852`:

```go
	if err := requireClosingNote(id, target, note); err != nil {
		return nil, err
	}
	if err := refuseBlankGiven("set-status", flagNoteArg, note); err != nil {
		return nil, err
	}
```

Order is load-bearing and is stated in a comment: `requireClosingNote`
runs **first**, so a DONE/WONT-DO close carrying `--note "   "` keeps its
`constraint` class and its existing message — the class `TC-REG-30`
asserts today (`docs/v0-test-design.md:3362`, "at `set-status --note` the
`constraint` class its own gate composes") and `test/surface/surface_test.go:357-361`
tests. Every other target — the IN-REVIEW exits to OPEN, NEEDS-TRIAGE and
DUPLICATE, and the self-edges — reaches the new screen and takes `usage`.

`requireClosingNote` itself (`internal/verb/tasks.go:892-901`) is not
touched.

### 3. `internal/verb/pipeline.go` — the class predicate

A new function beside `refuseBlankOverwrite`
(`internal/verb/pipeline.go:444-452`):

```go
// refuseBlankGiven screens an OPTIONAL free-text flag that was GIVEN and
// carries no text. Given is §6.1's test — a non-empty value — so an
// OMITTED flag (the empty-string sentinel) passes untouched and the
// door's own optionality is unchanged; what is refused is the value that
// is non-empty by len() and empty in meaning, which satisfies every
// non-empty CHECK the schema declares and records nothing while looking
// recorded.
//
// It is the third member of a family, not a new mechanism:
// blankText is the predicate, refuseBlankOverwrite is the destructive
// case (edit, where blank would erase a recorded value), and this is the
// descriptive case (create/worklog add/story done/paths set/rel add/
// set-status, where blank writes a record nobody can read).
func refuseBlankGiven(door, flagName, s string) error {
	if s != "" && blankText(s) {
		return refuse("usage", "%s %s was given but carries no text; omit the flag instead",
			door, flagName)
	}

	return nil
}
```

The message shape is **identical at all eight call sites** — `<door>
<flag> was given but carries no text; omit the flag instead` — and is
deliberately *not* #163's `<door> requires <flag> carrying text`: these
flags are not required, and a refusal telling a caller that an optional
flag is required is a wrong sentence in the caller's terms. The house
envelope is unchanged: `{"error":{"code":"usage","message":…}}`, exit 1, a
verb-body refusal (§6.1).

### 4. `internal/verb/tasks.go` — door 1, `create --note`

In `createTarget` (`internal/verb/tasks.go:255-262`), after the existing
`validateText` loop and beside the `--title` check:

```go
	if blankText(title) {
		return "", refuse("usage", "create requires --title carrying text")
	}
	if err := refuseBlankGiven("create", flagNoteArg, note); err != nil {
		return "", err
	}
```

`--title` keeps its own message: it is **required**, so "requires --title
carrying text" is the true sentence there and stays.

### 5. `internal/verb/worklog.go` — doors 2, 3, 4

`validateWorklogText` (`internal/verb/worklog.go:114-129`) today loops
seven fields through `validateText` alone. It gains a second, shorter loop
over exactly the three descriptive flags:

```go
	for _, f := range [][2]string{
		{"--gate", gate}, {"--review", review}, {flagNoteArg, note},
	} {
		if err := refuseBlankGiven("worklog add", f[0], f[1]); err != nil {
			return err
		}
	}
```

`SLUG`, `--story` and `--state` are **not** in it: `worklogAdd`'s own
comment (`internal/verb/worklog.go:41-45`) states why — those carry closed
domains, a whitespace-only value fails its own domain, "and the refusal
that names the domain is more use than one that names the blank". Nor is
`--commits`: `checkCommitsShape` already refuses `--commits "   "` with
`usage` at exit 1 (measured — see "Evidence anchor"), and an empty
`--commits` stays admissible by design (`internal/verb/worklog.go:52-55`).

### 6. `internal/verb/stories.go` — door 5, `story done --review`

`storyDoneVerb`'s existing screen (`internal/verb/stories.go:396`) covers
`--commits` and `--gate` and not `--review`. One call is added after it:

```go
	if blankText(commits) || blankText(gate) {
		return refuse("usage", "story done requires --commits and --gate carrying text")
	}
	if err := refuseBlankGiven("story done", "--review", review); err != nil {
		return err
	}
```

The two-flag `requires` message is untouched — `--commits` and `--gate`
are required by §6.2's `story` row, `--review` is not, and the two
sentences say two different true things.

### 7. `internal/verb/dict.go` — door 6, `paths set --note`

In `pathsSet` (`internal/verb/dict.go:229-238`), after the existing
`validateText("--note", note)`:

```go
	if err := refuseBlankGiven("paths set", flagNoteArg, note); err != nil {
		return err
	}
```

This door has a second reason of its own. §6.2's `paths` row makes `set`
the upsert: it "rewrites `ephemeral` and `note` from the flags **as
given**, so an omitted flag clears the value the row held"
(`docs/v0-spec.md:1489`). Clearing therefore already has a route — omit
the flag — which is exactly what the refusal's second clause names, and
a blank `--note` is the one spelling that neither sets nor clears.

### 8. `internal/verb/relations.go` — door 7, `rel add --note`

In `relAdd` (`internal/verb/relations.go:81-110`), after the existing
`validateText("--note", note)` at `:94` and before the `Write` call:

```go
	if err := refuseBlankGiven("rel add", flagNoteArg, note); err != nil {
		return err
	}
```

The screen sits in the verb body, not in `relAddTx`, so it refuses before
the transaction opens — the placement §6.1's write-verb order implies and
this verb's other pre-write checks already keep.

### 9. `internal/verb/import_insert.go` — the corpus-side analogue

The ruling names this door and it rides here. `validateCriterionText`
(`internal/verb/import_insert.go:97-110`) tests
`if cr.text() != "" { continue }` — bare, no trim — so a corpus criterion
whose text is nothing but spaces is inserted. Measured 2026-08-29 (full
transcript in "Evidence anchor"): a one-epic JSON corpus carrying
`"criteria":[{"text":"   "}]` imports at exit **0** and `epic show`
renders `criteria: 1 [open]` followed by the three stored spaces, while
the same corpus with `"text":""` is refused today.

The predicate widens and the message does not:

```go
	for ei, e := range c.Epics {
		for i, cr := range e.Criteria {
			if !blankText(cr.text()) {
				continue
			}
			return refuse("usage",
				"epics[] row %d (epic %q) criteria[] row %d carries no criterion text; "+
					"supply %q, or %q, the corpus's historical spelling",
				ei+1, bounded(e.Slug), i+1, criterionName, criterionAlias)
		}
	}
```

The existing sentence is already the true one for the new shape — the row
*carries no criterion text* whether the key is absent, `null`, empty or
whitespace — and it already ends in the file's two-spelling style,
naming `text` and `criterion` with the corpus-supplied slug **bounded**.
So the corpus locator (`epics[] row N (epic %q) criteria[] row M`) is
kept verbatim: it is what the ruling asked for and it is what the door
already composes. The function's doc comment
(`internal/verb/import_insert.go:84-96`) enumerates the shapes it refuses
— "neither key, either key present as `null`, or a key present and
empty" — and gains the fifth, *a key present and whitespace-only*, in the
same list.

This is the only place `blankText` is called outside a flag door, and the
call is deliberate rather than a widening of the predicate's stated class.
`blankText`'s own comment (`internal/verb/pipeline.go:431-435`) bounds it
to the FLAG doors *against positional operands* — specifically against
`config set`'s sanctioned opt-out — not against the corpus. That comment
is extended to say so, so the next reader does not read this call as the
drift it warns about. The reason the corpus door answers for the same
field is already spec text: §10's vocabulary rule
(`docs/v0-spec.md:2332-2340`) — "a field the importer accepts carries
**the same name as the flag that writes it** … and both surfaces'
refusals name both".

It matters here for the same reason it matters at `criteria add`: a
criterion with no text still counts toward `epic close`'s condition (3),
still shows as `[open]` on `epic show` and in `prime`'s
`criteria_unmet` count, and — not being `$ `-prefixed — is attestable by
`criteria met`, so an epic can close on an acceptance criterion that
says nothing. `criteria add` has refused exactly that since #163; the
import door is the way in that did not.

### 10. `docs/v0-spec.md` §6.2 — the clause

§6.2's signature-conventions preamble ends
(`docs/v0-spec.md:1457-1470`) with the `epic:`-strip rules, whose last
sentences read today:

> A value that becomes **empty by stripping** — the bare token `epic:` —
> is refused `usage` and is never read as §6.1's absent-flag sentinel,
> which remains the value that was empty before the strip. […] The story
> verbs keep the split pair either way: `epic:SLUG/SID` is not admitted
> as a single positional.

A new paragraph is appended after it:

> **A flag that was given carries text** (amendment
> `a-given-flag-carries-text`). §6.1 fixes what *given* means — an
> optional string flag counts as given only when its value is non-empty —
> and this is what a door does with a value that is given and carries
> nothing but whitespace: it is a `usage` refusal at exit 1, writing
> nothing, at **every** free-text flag door in the catalog above. An
> **omitted** flag is unaffected and stays optional; the refusal is for
> present-and-blank alone, and its message says so rather than calling an
> optional flag required. The doors this closes, unstated until now, are
> `create --note`, `worklog add --note`/`--gate`/`--review`, `story done
> --review`, `paths set --note`, `rel add --note`, and `set-status
> --note` on a **non-closing** transition — the IN-REVIEW exit included,
> where a whitespace-only note otherwise satisfies the owner-verdict
> contract §5's enforcement map assigns to the trigger
> `tasks_inreview_exit_note`, whose WHEN clause tests bare emptiness. On
> a DONE/WONT-DO close the existing `constraint` refusal stands first and
> is unchanged. The **`import` corpus answers for the same field**: a
> `criteria[]` row whose criterion text is whitespace-only is the same
> `usage` refusal at exit 1 as one that carries no text at all, located
> in the corpus (`epics[] row N … criteria[] row M`) and naming both
> accepted spellings — §10's rule that "a field the importer accepts
> carries the same name as the flag that writes it … and both surfaces'
> refusals name both" is a rule about the field, so the two doors do not
> hold it to two different emptiness tests. The **bound is §6.2's `config` row and stands**: an empty
> or whitespace-only `production_globs` is a positional VALUE and a
> sanctioned opt-out, not a flag door, and this clause is never carried
> there — the boundary `blankText`'s own definition already draws
> (`internal/verb/pipeline.go`).

**§10 needs no edit, checked.** Its import bullets were read at drafting:
the vocabulary rule (`docs/v0-spec.md:2332-2340`) fixes a field's *name*
across both surfaces and says their refusals name both spellings; it
states nothing about a value's emptiness, and neither does any other §10
bullet — `grep -n "carries no criterion text\|criteria\[\]" docs/v0-spec.md`
returns no hit anywhere in the file, so the corpus door's existing
refusal is unstated in the spec today and the sentence above is its first
statement. Putting it in §6.2 rather than §10 follows the section's own
practice: §6.2's `criteria` row already carries corpus-side rules — "the
corpus's unknown-field refusal", and what "obliges the two decoded fields
to distinguish absent from present-and-empty" (`docs/v0-spec.md:1486`).

The clause is written once, in the preamble, and **not** copied into the
seven affected rows: it is a rule over the catalog's flags, the preamble
is where §6.2's cross-row conventions already live (the arity rule, the
sibling-positional rule, the `epic:` strip), and seven copies of one
sentence is seven places for it to drift — which is the defect
`the-gate-names-its-partition` closed for hook messages one wave ago.

### 11. The revision-history entry

One entry at the spec's revision history, at the next free number the
applier assigns, naming: the §6.2 clause, the amendment name, task #172,
and the two mechanical fixes that ride it. It states explicitly that no
schema version moves and no dump migrates, because a reader who sees
`tasks_inreview_exit_note` named in the entry will ask.

### 12. `docs/v0-test-design.md` — the rider

Two edits, revision "next" (rev 33 at drafting, `docs/v0-test-design.md:3`):

- **`TC-REG-30` (`:3362`) is rewritten, not appended to.** Its cell
  enumerates the doors #163 closed and its exclusions are load-bearing —
  it says "every free-text flag whose door tested its value by a bare
  emptiness test" and lists them, a list that names `set-status --note` on
  a DONE/WONT-DO close **only** and does not name `worklog add`, `paths
  set` or `rel add` at all. After this change that sentence describes a
  strictly smaller set than the code enforces. The rewrite keeps #163's
  list as the *first* class (bare-emptiness doors) and adds the second
  (never-tested doors) with its own message shape, its own `usage` class,
  and the same BOUND assertion — `config set production_globs '   '`
  still succeeds.
- **A new `TC-REG-33` row** for #172, carrying the cases §"Test
  obligations" below fixes: the eight refusals, the two negative controls
  (omitted flag accepted; real text accepted), the ordering assertion at
  `set-status` (DONE/WONT-DO keeps `constraint`; IN-REVIEW exit takes
  `usage`), the `rel add` render assertion (no dangling `": "` in the
  events detail), and the residue assertion — the DDL trigger is
  unchanged and its `TRIM` gap is asserted **as still open** off the verb
  path, so the residue this document accepts is a tested fact and not a
  prose claim; and the **corpus door's** case, which the test-design does
  not cover at all today — `grep -n "carries no criterion text\|criteria\[\]
  row"` over `docs/v0-test-design.md` returns no hit, and the four
  criteria-bearing import rows (`TC-IMP-43`, `-49`, `-50`, `-51`,
  `docs/v0-test-design.md:3165-3173`) assert counts, section membership
  and the JSON-only rule, never the text's emptiness. Provenance column:
  `#172`, `spec:§6.2`, `spec:§6.1`, `spec:§10`.

Row placement, id and the §13 count are the applier's; the counts are
recomputed by `scripts/check-test-design.py`, never by hand.

### 13. `docs/v0-entity-state-reference.md` — the rider

Checked, and yes, it documents the per-door acceptance — in exactly one
place that this change falsifies. E-TASK invariant (c)
(`docs/v0-entity-state-reference.md:1671-1675`) reads today:

> (c) leaving IN-REVIEW requires a non-empty verdict note, trigger-backed
> (`tasks_inreview_exit_note`, message `leaving IN-REVIEW requires the
> owner verdict in --note`) — an honest gap is recorded with it: the
> trigger checks non-emptiness only, so a raw UPDATE leaving a stale
> prior verdict passes `spec:§5`

The gap sentence stays, and gains its second half: the trigger still
tests bare emptiness, so the whitespace-only verdict remains reachable
**off** the verb path, while the verb path now refuses it `usage` before
the transaction opens. §5.5.1's preamble (`:1725-1732`), which says the
enforcing layer is "the **trigger** … not a verb precheck" and that §5's
enforcement map "list[s] no verb-side layer for it", gains the same
correction: as of this amendment there IS a verb-side layer, it is
narrower than the trigger (it screens a given-but-blank `--note`; the
trigger screens an absent one), and the two compose rather than replace.

The E-TASK creation entry (`:1704-1711`) and the §5.5.1 transition table
(`:1740-1747`) are checked and need **no** change: neither states what a
blank `--note` does, and `SS-52` — "where `--note`'s text lands" — is
untouched by this change. Revision "next" (rev 20 at drafting, `:3`).

## Test obligations

One case per door, plus the two mechanical fixes, plus the bounds. All of
them extend `TestWhitespaceOnlyFreeTextFlagsRefused`
(`test/surface/surface_test.go:290`), which is already the `TC-REG-30`
harness and already carries the negative-control discipline this needs
(`:284-289`, `:433`).

**Refusals — eight rows, each `usage`, exit 1, nothing written:**

| door | invocation | message |
|---|---|---|
| `create --note` | `create --title t --note "   "` | `create --note was given but carries no text; omit the flag instead` |
| `set-status --note` (IN-REVIEW exit) | `set-status #N OPEN --note "   "` from IN-REVIEW | `set-status --note was given but carries no text; omit the flag instead` |
| `worklog add --note` | correction row, `--note "  "` | `worklog add --note was given but carries no text; omit the flag instead` |
| `worklog add --gate` | correction row, `--gate "  "` | `worklog add --gate was given but carries no text; omit the flag instead` |
| `worklog add --review` | correction row, `--review "   "` | `worklog add --review was given but carries no text; omit the flag instead` |
| `story done --review` | `story done … --commits R --gate G --review "  "` | `story done --review was given but carries no text; omit the flag instead` |
| `paths set --note` | `paths set code src --note "  "` | `paths set --note was given but carries no text; omit the flag instead` |
| `rel add --note` | `rel add #1 relates #2 --note "   "` | `rel add --note was given but carries no text; omit the flag instead` |

Each asserts the exit code, the JSON `code` token, the message, **and**
that the tracked dump is byte-unchanged across the refusal — the
assertion that catches a screen placed after the write rather than before
it.

**Negative controls — the flag stays optional:**

- Each of the eight doors with the flag **omitted** → exit 0, the write
  happens. This is the assertion that keeps the change from turning seven
  optional flags into required ones.
- Each of the eight doors with the flag carrying **real text** → exit 0,
  the value stored verbatim, untrimmed. `blankText` decides admission; it
  never edits.
- `--note ""` (the explicit empty string) behaves exactly as omission
  does — §6.1's absent-flag sentinel, unchanged by this amendment.

**Ordering, at `set-status`:**

- `set-status #N DONE --note "   "` → `constraint`, exit 1, the existing
  closing-note message. This is the regression that would fire if the new
  screen were placed before `requireClosingNote`, and `TC-REG-30` already
  asserts the class.
- `set-status #N WONT-DO --note "   "` → the same.
- `set-status #N OPEN` (no `--note`) from IN-REVIEW → the trigger's
  `constraint` refusal, unchanged: the absent-flag case is still the
  trigger's, and the new screen never sees it.

**The render, at `rel add`:**

- `rel add #1 relates #2 --note "a reason"` → the events detail is `add
  relates #2: a reason`.
- `rel add #1 relates #2` (no note) → the detail is `add relates #2`,
  with **no** trailing `": "`. Asserted on the detail string, not on the
  exit code — the defect this fix closes is a render, and only the string
  shows it.

**The corpus door (item 9):**

- A JSON corpus of one `epics[]` row carrying
  `"criteria":[{"text":"   "}]` → `usage`, exit 1, **nothing inserted**
  (the whole batch is rejected before any row is written, as this door's
  siblings are), and the message locates the row: `epics[] row 1 (epic
  "SLUG") criteria[] row 1 carries no criterion text; supply "text", or
  "criterion", the corpus's historical spelling`. Today this corpus
  imports at exit 0 — measured, see "Evidence anchor".
- The same corpus under the alias spelling, `"criterion":"   "` → the
  identical refusal. The two spellings are one field, so they cannot take
  two emptiness tests.
- Negative controls: `"text":"a real criterion"` imports at exit 0, and
  `"text":""` keeps the refusal it already has, unchanged in class,
  message and locator — the assertion that this change widened a
  predicate and did not rewrite a door.
- The locator's row numbers are asserted on a corpus whose **second**
  epic's **second** criterion is the blank one, so `epics[] row 2 …
  criteria[] row 2` proves the indices are the corpus's 1-based ones and
  not the loop's.

**The residue, asserted as open:**

- The DDL trigger's `TRIM` gap: a whitespace-only `status_note` written
  through a path that is not the verb (the load door's own fixtures, or a
  direct `UPDATE` in a test harness) still passes
  `tasks_inreview_exit_note`. Asserted so that the accepted residue is a
  measured fact this suite would notice being silently closed or widened.

**The bounds, unchanged and re-asserted:**

- `config set production_globs '   '` → exit 0. Already at
  `test/surface/surface_test.go:433`; kept, and the surrounding comment
  (`:284-289`) is extended to name the new class so a later sweep cannot
  carry the predicate there either.
- `worklog add --commits "   "` → `usage`, exit 1, with
  `checkCommitsShape`'s **own** message naming the three forms — not the
  new one. Measured today (see "Evidence anchor"); asserted so the two
  gates cannot be collapsed by a later tidy-up.
- `worklog add --story "  "` / `--state "  "` → their own domain
  refusals, unchanged.

**e2e:** the suite (`test/e2e/e2e_test.go`) is checked for these verbs at
application time; if it walks `create --note`, `rel add --note` or
`set-status`, its transcripts are updated for the new refusal only where
they exercise a blank value. No e2e transcript should change otherwise —
if one does, the change reached a path this document did not intend.

## What this change does NOT do

1. **It does not touch `internal/schema/ddl.sql`, and the trigger's
   `TRIM` edit is parked against the first schema-version bump.** The trigger
   `tasks_inreview_exit_note` keeps `NEW.status_note = ''`
   (`internal/schema/ddl.sql:283`). Changing it to
   `TRIM(NEW.status_note) = ''` is a schema-text change, and §8.5's first
   load rule (`docs/v0-spec.md:1907-1909`) is that "The DDL block must
   **byte-equal the compiled-in canonical DDL** for the dump's schema
   version — not 'look valid', byte-equal." The trigger's text is in the
   tracked dump (`.selftracked/dump.sql:281`), under
   `schema_version=1` (`.selftracked/dump.sql:1`), so the edit makes every
   existing dump unloadable at version 1 and requires a bump. §8.6
   (`docs/v0-spec.md:2069-2070`) puts the first transform at version 2,
   which no part of #172 needs. **Adjudicated: the Go-side screen lands
   here and the trigger's `TRIM` edit is parked against the first §8.6
   schema-version bump**, beside the dump-header row-count/checksum
   already parked there (`docs/v0-spec.md:1959-1973`) — recorded under
   "Residue" below, with the full analysis in "Forks raised and
   resolved".
2. **It does not change `set-status`'s closing transitions.** DONE and
   WONT-DO already refuse a blank `--note` through `requireClosingNote`
   (`internal/verb/tasks.go:892-901`), which screens with `blankText` and
   composes a `constraint` refusal. That path is untouched, its class is
   untouched, its message is untouched, and the new screen runs after it
   precisely so it stays that way.
3. **It does not give `import_insert.go` a new message, a new refusal
   class or a new locator.** The corpus door rides this change (item 9),
   but only its predicate moves: `cr.text() != ""` becomes
   `!blankText(cr.text())`. The refusal stays `usage` at exit 1, the
   locator stays `epics[] row N (epic %q) criteria[] row M`, the
   two-spelling tail stays verbatim, and the slug stays `bounded`. It
   does **not** carry `refuseBlankGiven` — that helper's message speaks
   of a flag being given and omitted, and the corpus has neither.
4. **It does not trim, normalise or otherwise edit any stored value.**
   `blankText` decides admission. A value that carries text is stored
   exactly as given, leading and trailing whitespace included — the same
   contract every other `blankText` door keeps.
5. **It does not make any optional flag required.** Omission is unchanged
   at all eight doors, and the negative controls above are what hold that.
6. **It does not touch `config set`, any positional operand, or `edit`.**
   `edit`'s doors are `refuseBlankOverwrite`'s (a different message, for a
   different reason: there, blank *destroys*). `config set
   production_globs` stays the sanctioned opt-out.
7. **It changes no `--json` success document, no verb arity, no exit-code
   class** beyond adding one more `usage` refusal at exit 1 to doors that
   already have `usage` refusals.

## Consequences accepted

- **An agent that habitually passes `--note "$SOMETHING"` where
  `$SOMETHING` is empty-after-expansion now gets exit 1 where it used to
  get exit 0.** That is the point, and it is a loud failure rather than a
  silent record of nothing. The refusal names the repair in the same
  sentence — omit the flag.
- **The trigger's `TRIM` gap survives**, closed on the verb path and open
  off it. §1.1 already states the honest strength of a schema tooth
  ("it stops mistakes, not a deliberate raw-SQL writer"), and R12 plus the
  dump review surface are the controls that see the writer this one does
  not. The test suite asserts the gap as open, so it is a stated residue
  and not an unnoticed one.
- **Eight call sites of one helper, rather than one central choke point.**
  There is no single place every free-text flag passes through — the doors
  differ in where they validate and what they validate against — so the
  class is held by one predicate called eight times, which is the shape
  #163 already chose for `blankText` (sixteen call sites today) and which
  the predicate's own comment defends.
- **`TC-REG-30` is rewritten rather than extended.** Its current text
  states an exhaustive list; a list that is wrong is worse than a list
  that is longer.

## Choices this ruling does not pin

1. **Whether the eight messages name the door.** This document says
   `create --note was given but carries no text`; the alternative is a
   bare `--note was given but carries no text`, which is what `edit`'s
   `refuseBlankOverwrite` emits (`internal/verb/pipeline.go:446-448`).
   Named-door is drafted because seven of the eight doors take a flag
   called `--note` and a bare message cannot tell a caller which one
   refused; the applier may drop the door prefix if the review prefers the
   `edit` precedent's shape, provided all eight stay identical.
2. **The `refuseBlankGiven` name.** `refuseBlankFlag`,
   `refuseBlankDescriptive` and `requireTextIfGiven` are equally correct.
   The chosen name pairs with `refuseBlankOverwrite` and is not otherwise
   defended.
3. **Whether `validateWorklogText` grows a second loop or the three flags
   are screened in `worklogAdd` directly.** Drafted as a second loop
   inside the existing function, where the reader already looks for this
   verb's text rules; the applier may inline it.
4. **`TC-REG-33`'s id and row placement** in `docs/v0-test-design.md`, and
   whether the rewritten `TC-REG-30` keeps its own id or the new class is
   split into two rows.
5. **Whether the residue assertion** (the trigger's `TRIM` gap, asserted
   as open) lives in the surface suite or in a schema-level test beside
   the DDL golden.
6. **The revision number** of the spec entry and of the two riders —
   assigned at application time, since W11 and W12 also move them.
7. **The corpus door's message, now that it rides (item 9) — resolved
   during drafting, recorded here.** An earlier draft scoped
   `import_insert.go` out; that was wrong, because the ruling says the
   analogue "rides the same change with its own corpus-locating message"
   and a ruling outranks a drafting brief. It rides. What stays genuinely
   unpinned is whether the widened predicate keeps **one** message for all
   five shapes — absent key, `null`, empty, whitespace-only, and both keys
   absent — as drafted, or gains a **second** for present-but-blank
   (something like "carries only whitespace"). One message is drafted
   because the existing sentence, *carries no criterion text*, is already
   true of the new shape and because the door's value is in the locator,
   not in distinguishing which flavour of nothing arrived; the applier may
   split it if the review prefers the sharper diagnosis, provided the
   locator and the two-spelling tail are identical in both.
8. **Whether the corpus case is asserted in the surface suite beside the
   flag doors or in `internal/verb/import_test.go`**, where the corpus
   door's other refusals live.

## Forks raised and resolved

This drafting raised two forks; both were adjudicated before the proposal
was finished. Fork A is kept below because its analysis is the
justification for what the change does and does not touch; Fork B (the
corpus door's inclusion) was resolved by the ruling's own words and its
text folded into item 9, so no separate entry remains.

### Fork A — the DDL trigger's `TRIM` gap needs a schema-version bump — **resolved: (α), accepted as drafted**

**The question.** The trigger `tasks_inreview_exit_note` tests
`NEW.status_note = ''` (`internal/schema/ddl.sql:283`), so a
whitespace-only owner verdict passes the schema tooth. Changing it to
`TRIM(NEW.status_note) = ''` is a two-character-class edit. Should it be
made?

**Why it arose.** The orchestrator's brief for this wave asked whether a
trigger-text change counts as a schema change under §8.5/§8.6, and to
draft the trigger edit **only** if no version bump is required.

**The finding — a bump IS required, and it is not small.** §8.5's first
load rule (`docs/v0-spec.md:1907-1909`): "The DDL block must **byte-equal
the compiled-in canonical DDL** for the dump's schema version — not 'look
valid', byte-equal. A tampered trigger or CHECK body is thereby
unloadable." The trigger's text is serialized into the dump verbatim
(`.selftracked/dump.sql:281`, under the header
`-- selftracked dump schema_version=1 …` at `:1`). So editing it makes
**every dump written before the edit** unloadable by the new binary at
version 1. The spec states the converse case explicitly for a change that
did *not* need a bump (`docs/v0-spec.md:1486`, the `criteria` row): "the
dump's DDL is byte-equal before and after (§8.5), so no dump migrates and
no schema version moves." Here it is not byte-equal, so both move.

**What a bump costs.** §8.6 (`docs/v0-spec.md:1975-2070`) is the policy,
and `docs/v0-spec.md:2069-2070` says "v0 ships schema version 1; the
machinery above is the *policy* — the first transform is written when
version 2 exists." Going to version 2 means: compiling in DDL(1) **and**
DDL(2), a loader whitelist(2), the first row transform `T_1`, the
migration gate's forward path exercised for the first time, and §8.6's CI
obligation — "a golden corpus with one dump per historical schema version
— load → migrate → full verify → byte-determinism; a commutativity check
… ; a refusal fixture for version N+1." That is a subsystem's first
activation, bought for a trigger predicate whose verb-side hole this
amendment closes anyway.

**What is at stake.** Left as is: the whitespace-only verdict stays
reachable by a writer that is not the verb — a raw `UPDATE`, a crafted
dump loaded through `load`, or the §8.6 migration rebuild. The
entity-reference already records exactly this shape as an honest gap
(`docs/v0-entity-state-reference.md:1671-1675`), and §1.1 already states
that a schema tooth stops mistakes and not a deliberate raw-SQL writer.
Spent now: the version-2 machinery lands ahead of any other reason to
land it, and §8.5's own parked piggyback — the dump-header row-count /
checksum, "parked as a piggyback on the first future §8.6 schema-version
bump" (`docs/v0-spec.md:1959-1973`) — would want to ride the same bump,
which makes this a much larger change than #172.

**Options.**

- **(α) Draft the Go-side screen only; trigger unchanged; gap documented
  and asserted-as-open.** No bump, no migration, no dump churn. The verb
  path is closed. The gap survives exactly for the writers §1.1 already
  says the schema cannot stop. **This is what this document drafts** —
  the brief's conservative branch.
- **(β) Bump to schema version 2 now** and fix the trigger with the
  §8.5 piggyback riding along. Correct in principle; it turns a
  one-wave amendment into the project's first migration, and nothing in
  #172 needs it.
- **(γ) File the trigger edit as a task parked against the first future
  bump**, beside the row-count/checksum already parked there. Costs
  nothing now and makes the residue a scheduled item rather than a
  permanent one.

**Resolution: (α) as drafted, plus (γ) as bookkeeping.** The verb-side
screen closes the reachable half; the residue is the half §1.1 already
disclaims; and parking the trigger edit against the bump that is already
carrying one parked piggyback means the schema half lands when it is
nearly free instead of costing a subsystem's activation on its own. (γ)
is a tracker task, not part of this amendment. Recorded in "What this
change does NOT do" (1) and under "Residue" below.

## Residue

- **`internal/schema/ddl.sql:283`** — `tasks_inreview_exit_note`'s
  non-`TRIM` predicate (Fork A). Candidate task: park against the first
  §8.6 schema-version bump, beside the dump-header row-count/checksum
  already parked there (`docs/v0-spec.md:1959-1973`).
- **`internal/verb/tasks.go:240-250`** — `createDetail`'s deliberate bare
  `== ""`. Not a defect and not changed: it is a render, its comment says
  so, and once door 1 lands no blank note can reach it. Recorded here so
  a later sweep for `== ""` does not read it as a miss.

## Evidence anchor

Measured 2026-08-29 (`date -u` → `2026-08-29T06:59:56Z`) against a binary
built from commit `dcf5957` (`git rev-parse --short=12 HEAD` →
`dcf5957a69c1`; `git status --porcelain` showed only untracked sibling
`openspec/changes/` directories from concurrent drafting). The instance
was a throwaway `git init` tree outside the repository; the repository's
own tracker was read with `show` and `log` only and was not written.

Repros, all at exit 0 today:

```
$ create --title "t one" --note "   "
#1
$ show '#1' --json
{"artifacts":[],"epic":"","note":"   ","parked":"","ref":"#1",
 "status":"NEEDS-TRIAGE","title":"t one"}

$ set-status '#1' IN-REVIEW --note "under review"
$ set-status '#1' OPEN --note "   "
#1 IN-REVIEW -> OPEN
$ show '#1' --json
{... "note":"   ", ... "status":"OPEN" ...}

$ rel add '#1' relates '#2' --note "   "
#1 relates #2
$ log '#1'
5 2026-08-29T06:57:55Z rel add relates #2:

$ paths set code src --note "  "
warning: code root "src" does not exist (R2 reports it until it does)
code -> src

$ story done demo S1 --commits "legacy: none" --gate "go test ./..." --review "   "
epic:demo/S1 -> DONE

$ worklog add demo --story S1 --state DONE --corrects 2 --note "  " --gate "  " --review "   "
worklog row appended to demo
$ show epic:demo/S1 --json
{... {"seq":3, ... "state":"DONE","note":"  "}] ...}
```

The corpus door, measured in a second throwaway instance:

```
$ cat corpus.json
{"epics":[{"slug":"imp-demo","goal":"a goal","criteria":[{"text":"   "}]}]}
$ import --file corpus.json --format json
imported 0 path(s), 1 epic(s), 0 story(ies), 0 task(s), 0 worklog row(s)
exit=0
$ epic show imp-demo
epic:imp-demo [BACKLOG] a goal
  criteria: 1 [open]

$ cat corpus2.json
{"epics":[{"slug":"imp-two","goal":"a goal","criteria":[{"text":""}]}]}
$ import --file corpus2.json --format json
{"error":{"code":"usage","message":"epics[] row 1 (epic \"imp-two\")
 criteria[] row 1 carries no criterion text; supply \"text\", or
 \"criterion\", the corpus's historical spelling"}}
exit=1
```

The blank criterion lands as an open acceptance criterion whose text
renders as three spaces after `[open]`, and the empty-string control
shows the message this change reuses unchanged.

The two bounds, measured in the same instance:

```
$ worklog add demo --story S1 --state DONE --corrects 2 --commits "   "
{"error":{"code":"usage","message":"--commits \"   \" matches none of the
 three forms: a sha of 7-40 hex digits, <sha>..<sha>, or 'legacy: <why>'"}}
exit=1

$ config set production_globs "   "
production_globs =
exit=0
```

Static facts, each from a command run at drafting:

- `grep -rn "blankText(" internal/` → 16 call sites:
  `epics.go:48,58,113`; `criteria.go:180,369`;
  `pipeline.go:436,445`; `tasks.go:261,896,1019,1101`;
  `stories.go:141,336,368,396,440`. **None** on the seven doors.
- `grep -rn "refuseBlankOverwrite(" internal/` → `pipeline.go:444`,
  `tasks.go:1299`, `tasks.go:1516` — `edit`'s doors only.
- `grep -n "carrying text\|carries no text\|free-text flag\|nothing but
  whitespace\|whitespace-only" docs/v0-spec.md` → **one** hit, `:1490`
  (the `config` opt-out).
- `grep -n "tasks_inreview_exit_note" .selftracked/dump.sql` → `:281`;
  the dump header at `:1` reads `schema_version=1`.
- `ls openspec/changes/ | wc -l` → 99 directories at drafting;
  `grep -n "#172\b"` over their `proposal.md` files finds no amendment
  already covering this scope.
- The ruling's full text was recovered from
  `git show 6ca34eb:.selftracked/dump.sql` line 540.
- `grep -n "carries no criterion text\|criteria\[\] row"` over
  `docs/v0-spec.md` and `docs/v0-test-design.md` → **no hit in either**:
  the corpus door's existing refusal is stated in neither the spec nor
  the test design, which is why item 10's clause is its first statement
  and `TC-REG-33` its first case.
- §10's vocabulary bullet, quoted in item 9, is at
  `docs/v0-spec.md:2332-2340`; the criteria-bearing import test rows are
  `docs/v0-test-design.md:3165-3173`.

## Verification

At application time, in this order:

1. **The two mechanical fixes alone** — apply items 1 and 2, run `make
   test`. `rel add` without a note emits a detail with no trailing `": "`;
   `set-status` out of IN-REVIEW with `--note "   "` exits 1. Each is a
   standalone red-to-green step, which is why the ordering is fixed.
2. `make gates` exits **0** with the whole change applied.
3. `go test ./test/surface/...` green, with
   `TestWhitespaceOnlyFreeTextFlagsRefused` carrying the eight new
   refusals, their negative controls and the two bounds.
4. A transcript on a **throwaway** tracker under `$TMPDIR` repeating each
   repro from "Evidence anchor" and showing exit **1** with the door's
   message for each of the eight; and exit **0** for each with the flag
   omitted, and with real text.
5. The same transcript imports the two corpora from "Evidence anchor":
   `"text":"   "` now refuses `usage` at exit 1 naming `epics[] row 1 …
   criteria[] row 1`, `"text":""` refuses unchanged, and a corpus with a
   real criterion still imports at exit 0 with the criteria row written.
6. `selftracked verify` on the repository's own tracker reports **0
   violations** — the change writes no tracker row, so the only way this
   moves is if a screen was placed after a write.
7. `scripts/check-test-design.py` recomputes §13's counts; the
   test-design's own gate (`make check-test-design`) is green.

## Application addendum (2026-08-29)

Proposal commit `b4974be`; applying commit `dd4b832` — 14 files, 592
insertions, 24 deletions (`git show --stat dd4b832`). Citations below are
the **landed** ones, re-derived from the committed files.

1. **The predicate landed as drafted**: `refuseBlankGiven(door, flagName,
   s string) error` (`internal/verb/pipeline.go:480-485`), testing
   `s != "" && blankText(s)`, identical message at all eight sites.
2. **Both mechanical fixes landed first, as ordered.** `relAddTx`'s
   detail branch (`internal/verb/relations.go:132-138`) guards on
   `!blankText(note)`. `setStatus`'s two `--note` screens were extracted
   into `screenTransitionNote` (`internal/verb/tasks.go:924-929`) —
   `requireClosingNote` first, `refuseBlankGiven` second; the extraction
   itself is a lint-driven refactor, not drafted (judgement call below),
   behaviour unchanged.
3. **The eight call sites landed at the drafted doors, all in `verb`**:
   `create --note` (`tasks.go:272`); `set-status --note`, non-closing
   (`tasks.go:885`, via `screenTransitionNote`); `worklog add
   --note`/`--gate`/`--review` (`worklog.go:130-138`, a second loop in
   `validateWorklogText`, using new `flagGateArg`/`flagReviewArg`
   constants — judgement call below); `story done --review`
   (`stories.go:407`); `paths set --note` (`dict.go:246`); `rel add
   --note` (`relations.go:99`, before `Write`). `import_insert.go:106`'s
   `validateCriterionText` widened to `!blankText(cr.text())`, message
   and locator unchanged, per choice 7 — no `refuseBlankGiven` call.
4. **All eight cited tests landed by name**: surface suite's
   `TestGivenFlagCarriesText` (TC-REG-34, `test/surface/surface_test.go:629`)
   beside `TestWhitespaceOnlyFreeTextFlagsRefused` (`:403`, TC-REG-30);
   `TestSetStatusScreensBlankGivenNote` (`tasks_test.go:531`);
   `TestInReviewExitTriggerStillAdmitsWhitespace` (`:585-608`, the
   residue test — the trigger still admits whitespace off the verb path
   and still refuses empty, measured not claimed);
   `TestRelAddDetailTrimsABlankNote` (`relations_test.go:76`);
   `TestImportCriterionWhitespaceOnlyRefused` (`import_test.go:947`).
5. **`docs/v0-spec.md` 3.92 → 3.93**, status line (`:13`) and history
   entry (`:624-651`). §6.2's new paragraph landed at `:1550-1567` as
   drafted, one drop: the `(internal/verb/pipeline.go)` source-path
   citation at its close was omitted (judgement call below).
6. **`docs/v0-test-design.md` rev 36 → 37.** `TC-REG-30` (`:3367`)
   rewritten in place into the two named classes; a new `TC-REG-34`
   (`:3371`; `-31`–`-33` were already taken by sibling conveyor waves)
   carries the negative controls, ordering, render, corpus door and
   residue in one row's prose. §13 recomputed (`:3465-3466`): **1695
   cases** — `contract` 1483, `char` 178, `regression` 34, no `pending`.
7. **`docs/v0-entity-state-reference.md` rev 22 → 23.** Invariant (c)
   (`:1670-1690`) gained "the gap is now half-closed" as drafted; §5.5.1's
   preamble (`:1743-1763`) gained the matching "there IS a verb-side
   layer" correction, narrower than and composing with the trigger.
8. **Unpinned choices, resolved at landing:** (1) messages name the door;
   (2) `refuseBlankGiven` stands; (3) `validateWorklogText` grew a second
   loop, not inlined; (4) the new row is `TC-REG-34` (numbering shifted
   by the conveyor), `TC-REG-30` kept its id; (6) revisions landed 3.93 /
   37 / 23; (7) one message serves all five corpus shapes.
9. **Judgement calls, not drafted.** `screenTransitionNote`'s extraction
   is a `gocyclo`-driven refactor, behaviour identical. `flagGateArg`/
   `flagReviewArg` (`tasks.go:83-84`, beside `flagNoteArg` at `:67`) were
   added to satisfy `goconst` over the repeated `"--gate"`/`"--review"`
   literals; the proposal's own snippets used bare literals. The §6.2
   paragraph dropped its source-path citation, spec prose citing no
   internal file path elsewhere in §6.2. The test-design's own revision
   log was not extended for rev 37, per precedent since rev 34.
10. **Residue.** The DDL trigger's `TRIM` edit stays parked against the
    first §8.6 schema-version bump (Fork A, α+γ) — no fresh task filed,
    the proposal's own "Residue" already names it. Kept visible by
    `TestInReviewExitTriggerStillAdmitsWhitespace` (item 4).
11. **One doc-comment quote pair was reworded after the verifier's
    pass.** A quoted empty-string pair in the residue test's leading comment
    (`tasks_test.go`) came out as curly quotes under `gofmt`'s reflow — flagged NOT
    VERIFIED, reworded to avoid the pair, `gofmt -l` re-run clean,
    `make gates` re-run to exit 0. The committed text carries no such
    pair.

**Verification status.** All "Verification" commands re-run at
application time: the two mechanical fixes green alone before the
predicate existed; `make gates` exit 0 with the full change; `go test
./test/surface/...` green; the eight-door and two-corpus transcript
matching "Evidence anchor"; `selftracked verify` 0 violations;
`scripts/check-test-design.py` recomputing §13 to item 6's figures.
Independently verified — NOT VERIFIED once on the curly-quote comment
(item 11), fixed and re-verified, `gofmt` clean, `make gates` exit 0.
Task **#172** moved to DONE via bookkeeping commit `fe59338` ("#172 DONE
— a-given-flag-carries-text landed end to end (dd4b832, independently
verified)").
