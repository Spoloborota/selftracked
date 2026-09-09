# Change: `edit` gains `--append-note`, and `--note` says it replaces

## Rationale

Task **#272** was filed after an operator ran `edit --note` expecting an
append and lost two notes' prior text. Triage
(`docs/research/2026-09-06-defect-triage-batch.md:408-490`, §8) closed the
defect question: the silent replace is the design — `status_note` is a
single overwritten column and the trail is where a superseded note survives
(`docs/v0-spec.md:2321-2324`) — and left the product question open. The fork
research `docs/research/2026-09-06-edit-note-replace-or-append.md` measured
it and the owner ruled option (b).

Three findings carry this change:

1. **Both usages are real.** Of 150 comparable note overwrites in this
   project's own history (dump `0294ab13ec82`), **79 look append-like and 71
   replace-like** (`…-edit-note-replace-or-append.md:43-47`). Neither
   "replacement is rare" (which would let a help-text fix suffice) nor
   "replacement never happens" (which would force pure append) holds, so the
   fork does not dissolve to either extreme.
2. **No surveyed tool warns-then-overwrites.** `gh issue edit --body`,
   `git notes add`/`append` and `taskwarrior modify`/`annotate` all take one
   of two shapes: a hard guard with a force override, or two doors — one
   replaces, one appends (`…-edit-note-replace-or-append.md:51-54`). A bare
   warning is a fourth shape nobody ships; it still loses the text by
   default.
3. **This codebase has no append flag to copy, and needs no schema move.**
   `worklog` is append-only by *table* design, not by a flag
   (`…-edit-note-replace-or-append.md:38-40`). `--append-note` is sugar over
   the existing write path: it reads the stored value, concatenates, and
   performs the same `editSet`/`editTask` UPDATE — no new column, no schema
   version, no change to §5.9's `detail` contract
   (`…-edit-note-replace-or-append.md:66`).

**The separator is forced, not chosen.** The research recommended mirroring
`git notes append`'s blank-line convention; that convention cannot be
carried here. A newline is a C0 control character and every text door
refuses one — `internal/verb/pipeline.go:568-580`, message "contains a
control character (0x%02x); dump rows are one line each", §8.1's ratified
set. So the separator is the single inline token **` --- `**, which is also
the spelling the hand-rolled appends in this tracker already use. The flag
inserts **no date**: the moment is already in `updated_at` and in the `edit`
event's `at`, and the dated prefix operators write inside notes
(`RESEARCH 2026-09-06 (…)`, 37 occurrences in the dump) stays the author's
to type.

**What this change does not do.** It does not touch `--note`'s semantics,
the 40-rune event bound (`internal/verb/tasks.go`, `const editPrefix = 40`, a *log* bound, not a
column bound), the `--json` document, `set-status --note`'s blanking path,
or the story/epic branches' own fields.

## Inline delta

### 1. `docs/v0-spec.md` §6.2 — the `edit` row (`:2727`)

Signature cell, before:

```
`edit <ref> [--title] [--goal] [--note] [--dod] [--consumes] [--produces] [--epic SLUG\|--detach]`
```

after:

```
`edit <ref> [--title] [--goal] [--note] [--append-note] [--dod] [--consumes] [--produces] [--epic SLUG\|--detach]`
```

Notes cell — APPEND, after the sentence ending "…applied its own flags and
dropped the rest without a word.":

```
 **`--note` replaces; `--append-note` appends** (amendment `edit-gains-append-note`, task #272): `--note` overwrites `status_note` in full — §5.9's single-overwritten-column design, unchanged — and the flag's own help text says the word *replaces*, which it did not. `--append-note N` is its sibling on the **task** branch: it reads the stored note and writes `old` + ` --- ` + `N`, or `N` alone when the column is empty (the create-if-absent shape `git notes append` has). The separator is that one inline token and no other, because §8.1 refuses every C0 control character at every text door — "dump rows are one line each" — so a blank-line separator is unrepresentable in this column; and the flag inserts **no date**, the moment being already in `updated_at` and in the `edit` event's `at`, and a dated prefix inside the note being the author's to write. The two flags are **mutually exclusive**: supplying both is a verb-body `usage` refusal at exit 1, `--note and --append-note are mutually exclusive`, beside `--epic`/`--detach`'s. `--append-note` is a value flag under §6.1 — given only when non-empty, and screened for invalid UTF-8, control characters and given-but-blank text exactly as `--note` is — and it can never reach the `no-change` refusal, since appending non-empty text to any stored value yields a different value. It belongs to the **task** flag domain: a story or epic reference refuses it in the same whole-foreign-set message the other flags take. Nothing else moves: no schema change, no new column, no schema version, the `edit` events row keeps its `note: old→new` detail with **both operands bounded** (§5.9's 40-rune bound is a *log* bound, not a column bound, so a growing column is unaffected), and the `--json` document stays `{"ref": "#NN", "action": "edit"}`.
```

Status line and revision history take **the next free revision at
application**, with the one-line entry naming this amendment and task #272.

### 2. `PROMPT.md` (`:208-209`) and `internal/scaffold/templates/PROMPT.md` (`:208-209`)

The two files are byte-identical and guarded as a pair by
`scripts/check-installed-copies.sh:35`, so this edit is applied **twice,
identically**. Before:

```
  - `edit <ref> [--title T] [--note N] [--goal G] [--dod D] [--consumes C]
    [--produces P] [--epic SLUG|--detach]`
```

after:

```
  - `edit <ref> [--title T] [--note N] [--append-note N] [--goal G]
    [--dod D] [--consumes C] [--produces P] [--epic SLUG|--detach]` —
    `--note` REPLACES the stored note; `--append-note` appends to it after
    a ` --- ` separator. The two are mutually exclusive.
```

### 3. `docs/v0-entity-state-reference.md` — two riders

(a) `:1679-1680`, the generic `edit` verb's flag set. Before:

```
   verb is still not that door — its flag set is `--title`, `--goal`,
   `--note`, `--dod`, `--consumes`, `--produces`, `--epic|--detach`
```

after:

```
   verb is still not that door — its flag set is `--title`, `--goal`,
   `--note`, `--append-note`, `--dod`, `--consumes`, `--produces`,
   `--epic|--detach`
```

(b) `:1928-1930`, the story table's closing note. Before:

```
`spec:§6.2`. `--goal` and `--note` name no `stories` column either
`spec:§5.7`.
```

after:

```
`spec:§6.2`. `--goal`, `--note` and `--append-note` name no `stories`
column either `spec:§5.7`.
```

The document's revision line and its "Revision N applies…" paragraph take
the next free revision at application, naming this amendment and the spec
revision it is read against.

### 4. `internal/verb/tasks.go` — the code

Summarised by locus; the load-bearing snippets are exact. Code loci are
named by symbol; the applier locates them by grep, never by line.

- **the `flagAppendNote`/`flagAppendNoteArg` constants block** — add
  `flagAppendNote = "append-note"` and `flagAppendNoteArg = "--append-note"`.
- **`type editFields struct`** — add `appendNote string`.
- **`func editVerb`** — usage string gains `[--append-note N]`
  after `[--note N]`; the flag registrations become:

  ```go
  fs.StringVar(&f.note, flagNote, "", "new status note — REPLACES the stored note (tasks)")
  fs.StringVar(&f.appendNote, flagAppendNote, "",
      "append to the status note after a ` --- ` separator (tasks)")
  ```

- **`func validateEdit`** — takes `appendNote` too; it joins the
  `validateText` loop and the `refuseBlankOverwrite` screen `--note` takes,
  and gains, beside the `--epic`/`--detach` clause:

  ```go
  if note != "" && appendNote != "" {
      return refuse("usage", "%s and %s are mutually exclusive", flagNoteArg, flagAppendNoteArg)
  }
  ```

  The "at least one field flag" test gains `&& appendNote == ""`.
- **`func (f editFields) crossDomainForStory` / `func (f editFields)
  crossDomainForEpic`** — both `flags` slices gain `flagAppendNoteArg`
  immediately after `flagNoteArg`, and both `given` disjunctions gain
  `|| f.appendNote != ""`. The task branch's own set is unchanged: the
  flag is a task flag.
- **`func editSet`** — takes `appendNote` and, when it is non-empty,
  computes the new value before the existing note branch runs:

  ```go
  if appendNote != "" {
      note = appendNote
      if cur.Note != "" {
          note = cur.Note + noteSeparator + appendNote // noteSeparator = " --- "
      }
  }
  ```

  The existing `if note != "" && note != cur.Note` branch then writes
  `status_note` and records `note: old→new` with both operands `bounded` —
  unchanged, so the events row's shape and its 40-rune bound are untouched.
- **`func editTaskBranch` / `func editTask`** — thread the new
  field through; the JSON and text success lines are unchanged.

### 5. Tests

Ids reserved here: **`TC-TASK-204`** and **`TC-TASK-205`**. `TC-TASK-203`
is the highest in `docs/v0-test-design.md` today; `TC-REG-53`, `TC-OBS-164`
and `TC-IMP-132` are reserved by three other pending proposals and are not
taken.

- **`internal/verb/tasks_test.go`** — `TC-TASK-204`: appending to a
  non-empty note yields `old --- new`; appending to an empty note yields the
  text alone with no leading separator; the stored value grows while the
  `edit` event's detail stays `note: <40-rune prefix>…→<40-rune prefix>…`;
  a second append chains a second separator; `--append-note` on a task whose
  note already ends with the same text still writes (no `no-change`).
- **`internal/verb/tasks_test.go`** — `TC-TASK-205`: `--note` with
  `--append-note` → `usage`, exit 1, message
  `--note and --append-note are mutually exclusive`, no write; a
  given-but-blank `--append-note` takes `refuseBlankOverwrite`'s message; a
  control character and an invalid UTF-8 byte take their own codes; a
  **story** and an **epic** reference carrying `--append-note` refuse
  `usage` with the widened whole-foreign-set message.
- **`test/e2e/testdata/TC-TASK-204-edit-append-note.txtar`** — the append
  chain and the separator, end to end, asserted against `show --json`.
- **`test/e2e/testdata/TC-TASK-205-edit-append-note-refusals.txtar`** — the
  mutual-exclusion and cross-domain refusals at exit 1.

### 6. `docs/v0-test-design.md`

Two new six-cell rows in the `TC-TASK` section, `contract` provenance,
targets `unit` and `cli`, citing `#272`, `spec:§6.2`, `spec:§8.1`. §13's
counts: `TC-TASK` 203 → 205; the case total and the `contract` count each
rise by two from whatever the document states at application (1884 cases as
of the current text); `scripts/check-test-design.py` recomputes them, never
by hand, and the revision line takes the next free revision at application.

## Status

**ACCEPTED 2026-09-06; applied — see the applying commit.**

Size class: **full** (at most 16 KB) — it is new grammar on §6.2's `edit`
row and it touches code and tests, which a light proposal may not.

Review tier: **FULL** per `.claude/critic-lenses.md` §0 — the change touches
code, and the tier follows the riskiest object class. The FULL round was
held on 2026-09-09 as critic round R2 (task **#304**, run
2026-09-09-120806-r2-small-fix-batch); its outcome is recorded in
`docs/research/2026-09-09-r2-critic-round-outcome.md`.

Applying commit title names the size class and this amendment
(`edit-gains-append-note`). Gates: `make gates`, which includes
`check-copies` (the `PROMPT.md` pair above) and `check-test-design`.

## Ratification

Owner ruling, 2026-09-06, recorded by meaning: "Add `--append-note` as a
sibling flag; `--note` keeps replacing and the help says so."

Tracker: task **#272**.
