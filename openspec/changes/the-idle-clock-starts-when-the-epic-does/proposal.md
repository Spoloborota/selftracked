# Change: the idle clock starts when the epic does

Target: `docs/v0-spec.md` §7, the **R10** rule row
(`docs/v0-spec.md:1658`), whose trigger **(b)** gains one sentence naming
the clock's anchor. Revision bump: the next free number at application
time (3.89 is current at drafting, `docs/v0-spec.md:13`; the history's
last entry reads "(rev 3.89) → this revision." at `docs/v0-spec.md:575`).

Code and files at application time:

- `internal/verify/rules_fs.go` — the trigger-(b) query in
  `r10IdleEpics` (`internal/verify/rules_fs.go:365-390`). One expression
  changes: the comparison value at `:371-372`, today
  `COALESCE((SELECT MAX(w.date) …), '')`, becomes the **later of** that
  append and the epic's own `created_at`.
- `internal/verify/rules_fs.go` — the rule's doc comment, whose (b)
  bullet at `:310-314` currently states the empty-string fallback as the
  design ("An epic with no such append at all counts as idle (COALESCE
  to the empty string, which sorts before any timestamp)"). That
  sentence becomes false the moment the query changes and is rewritten
  with it.
- `internal/verify/verify_test.go` — one new fixture beside the existing
  R10 tests (`TestR10IdleEpic` `:741`, `TestR10Messages` `:760`,
  `TestR10CorrectionDoesNotResetClock` `:862`): a just-created,
  never-worked ACTIVE epic, inside the window, on which trigger (b) must
  be silent.

Riders at application time: `docs/v0-test-design.md` (rev 33 at drafting,
`docs/v0-test-design.md:3`) gains one case row for that fixture — the
next free `TC-EPIC` id, **169** at drafting (the highest in the document
is `TC-EPIC-168`, `docs/v0-test-design.md:864`) — placed in the R10 run
that already holds `TC-EPIC-149`…`TC-EPIC-157`
(`docs/v0-test-design.md:846-854`). §13's count table
(`docs/v0-test-design.md:3463`, today `| TC-EPIC | 168 | TC-SALT | 19 |`)
is recomputed by `scripts/check-test-design.py`, **never by hand**.
`docs/v0-entity-state-reference.md` (rev 20 at drafting, `:3`) gains the
same sentence in its R10 **(b)** bullet (`:1092-1107`), which today
describes the window and its `idle_days` input but names no anchor at
all — the reference is the spec-derived oracle, so a spec sentence about
what (b) measures from that is absent there is drift by construction.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`** — `epics.created_at` already exists, `NOT
NULL`, declared at `internal/schema/ddl.sql:47`. No new verb, no new
flag, no change to any verb's arity, no `--json` document changes. **No
rule moves partition** (R10 stays in the fast set, `docs/v0-spec.md:1606`
and `:1613`), **no rule's severity changes** (R10 stays advisory), and
R10's two message strings are untouched
(`internal/verify/rules_fs.go:417` and `:421`).

Status: **accepted** · owner ruling on task **#69** ("R10's idle clock
reads a never-worked epic as infinitely idle"), adjudicated 2026-08-13 ·
review tier FULL (plan §5, D-EP7 — mandatory for anything touching the
spec) · **not yet applied**; the application addendum at the end is
reserved and is filled at landing. #69 is parked at drafting; the unpark
is the applier's write, not this proposal's.

The ruling, quoted as the ground of everything below:

> Adjudicated 2026-08-13: the anchor is forced - epics.created_at (the
> activation-event alternative is measurably immaterial on the only
> existing corpus, more complex, and incomplete for imported/bootstrap
> epics with no activation event). The shipped behaviour contradicts the
> r10 amendment's own horizon sentence and asserts an elapsed duration
> that has not elapsed, printing at the commit boundary at first-epic
> setup. Next action: one small section-7 amendment (trigger b runs from
> the later of the last non-correction append and created_at, framed as
> repair of the horizon sentence) + the one-line COALESCE change +
> comment fix + one fresh-epic fixture. Fixtures verified non-reversing
> (all seed old created_at).

Every line citation in this document is a **drafting-time** one, true
against commit `5b0fc87`; the landing will move some of them, and the
landed locations belong in the application addendum at the end.

## Why

### The rule asserts an elapsed duration that has not elapsed

R10 trigger (b) compares one value against a cutoff `idle_days` in the
past. That value is built at `internal/verify/rules_fs.go:371-372`:

```sql
AND COALESCE((SELECT MAX(w.date) FROM worklog w
              WHERE w.epic = e.slug AND w.corrects IS NULL), '') < ?
```

When the epic has **no** non-correction worklog append at all, the
subquery is `NULL` and the fallback is the empty string, which sorts
before every timestamp. The predicate is then true unconditionally — not
"true because the epic has been quiet for `idle_days`", but true because
the comparison can have no other outcome. An epic that has existed for
seconds is reported with the same words as one abandoned for a year.

Reproduced at drafting on a throwaway tracker (`mktemp -d`, `git init`,
removed after the run), with the repository's own built binary:

```
$ selftracked epic create e1 --goal "repro epic"
epic:e1 [BACKLOG]
$ selftracked epic activate e1
epic:e1 -> ACTIVE
$ selftracked verify --fast
warn R10: epic e1 has no story that can receive work; new work has no home; and it is idle (no append in 14 days)
verify --fast: 0 violation(s), 1 advisory
```

The homeless half of that line is correct — the epic genuinely has no
story, and that is trigger (a) doing its job. The clause "and it is idle
(no append in 14 days)" is the false one: fourteen days had not passed.

### It contradicts the sentence the rule was last amended to keep

Amendment `r10-sees-the-window-it-was-meant-to-watch` added trigger (a)
and, in doing so, wrote down what (b) is for
(`openspec/changes/r10-sees-the-window-it-was-meant-to-watch/proposal.md:54-55`):

> Both are excluded; the idle clause keeps watching them on its 14-day
> horizon exactly as today.

A horizon is a distance from a starting point. The shipped query has no
starting point for an epic with no appends, so it has no horizon — it
has a verdict. This amendment is the repair of that sentence, not a new
policy: it supplies the starting point the horizon was always described
as having.

### It fires where the project's own materials say a clean tracker is quiet

`init` + `epic create` + `epic activate` is the first-hour sequence the
generated contract walks a new agent through, and R10 is in the **fast**
partition (`docs/v0-spec.md:1606`, `:1613`), so the false line prints at
the commit boundary — the first `verify --fast` a freshly initialized
tracker runs. The first thing the tool says about a correctly set-up
epic is a statement about it that is not true. An advisory that is
wrong at the moment of first use is an advisory an operator learns to
scroll past.

### `created_at` is defined for every epic, on every route

The anchor the ruling forces is available unconditionally.
`epics.created_at` is `TEXT NOT NULL` (`internal/schema/ddl.sql:47`), so
no epic row can exist without one, and both write routes populate it:

- `epic create` writes the clock — `INSERT INTO epics (slug, goal,
  created_at) VALUES (?, ?, ?)` with `now()`
  (`internal/verb/epics.go:121`; `now()` is
  `internal/verb/pipeline.go:72`).
- `import` **derives** it deterministically, at
  `internal/verb/import_insert.go:473-497` (`epicCreatedAt`, inserted at
  `:449`): an explicit corpus `created_at` wins; else the earliest
  available anchor — the min of the epic's earliest imported worklog
  date and, for a CLOSED epic, its `close_sweep`; else, for an epic with
  neither, the import moment.

That last route is exactly the case the ruling names as fatal to the
activation-event alternative: an imported or bootstrap epic has no
activation event to read, but it always has a `created_at`. And in the
derived branch, `created_at` is by construction **no later than** the
epic's earliest imported worklog date, so the new comparison value for
any imported epic that carries a ledger is the same last-append date it
is today.

## What changes

### 1. §7 — R10's trigger (b) names its anchor

R10's row (`docs/v0-spec.md:1658`) states (b) today as:

> **(b) Idle**: no READY/IN-PROGRESS story and no **non-correction**
> worklog append in `idle_days` → idle report (correction rows are
> excluded so an unrelated historical correction cannot reset the idle
> clock of a genuinely neglected epic — §5.7).

One sentence joins it, immediately after the correction parenthetical and
before "One epic yields one line …":

> **The clock is anchored, not open-ended** (amendment
> `the-idle-clock-starts-when-the-epic-does`): (b) measures from the
> **later of** the last non-correction append and the epic's
> `created_at`, so an epic with no such append is idle only once
> `idle_days` have passed **since it was created** — never from second
> zero. The anchor is `epics.created_at` because it is the one date every
> epic has on every route: `epic create` writes it, and `import` derives
> it deterministically for corpora that carry no activation event at all,
> which is why an activation-event anchor was rejected. Without the
> anchor the rule states an elapsed duration that has not elapsed, and
> contradicts its own horizon: a horizon is a distance from a starting
> point, and an unanchored comparison has none.

### 2. The query — the comparison value becomes "the later of"

`internal/verify/rules_fs.go:371-372`, today:

```sql
AND COALESCE((SELECT MAX(w.date) FROM worklog w
              WHERE w.epic = e.slug AND w.corrects IS NULL), '') < ?
```

becomes:

```sql
AND MAX(COALESCE((SELECT MAX(w.date) FROM worklog w
                  WHERE w.epic = e.slug AND w.corrects IS NULL), ''), e.created_at) < ?
```

The outer `MAX(x, y)` is SQLite's **scalar** max (two arguments), not the
aggregate — the aggregate form takes one. This is the form the ruling's
words select, and the reason to prefer it over the cheaper
`COALESCE(…, e.created_at)` is that the two are not the same function:
the `COALESCE` swap reads "use `created_at` **when there is no append**",
while the ruling says "the **later of** the last non-correction append
and `created_at`". They agree on every row the normal write path can
produce and differ only where an append predates `created_at` — a state
`import`'s explicit-`created_at` branch can produce (`epicCreatedAt`
takes an explicit corpus value verbatim after normalization, with no
ordering check against the worklog it also inserts,
`internal/verb/import_insert.go:481-486`). Writing the expression the way
the ruling words it means the code and the spec sentence say the same
thing, and the divergent corner is stated below rather than left to be
discovered.

Task #69's note itself admits two readings: "trigger b runs from the
later of the last non-correction append and created_at" against "the
one-line COALESCE change." The adjudicated reading is that "one-line
COALESCE change" names the *line* the edit lands on — the one that
already holds a `COALESCE` — not the *function* the line must keep
using; "later of" is the instruction for what that line computes. Read
this way the two clauses agree, and `MAX` is what "later of" names.

The inner `COALESCE(…, '')` **stays**. It is no longer the thing that
decides the verdict, but it is what keeps the scalar `MAX` from seeing a
`NULL`: SQLite's scalar `MAX` returns `NULL` if any argument is `NULL`,
and a `NULL` comparison value would make the predicate neither true nor
false — the epic would silently drop out of the report. With the
`COALESCE` in place the empty string is inert, because `created_at` is
`NOT NULL` and every canonical timestamp sorts after `''`.

Verified at drafting against the driver this project actually uses
(`modernc.org/sqlite v1.54.0`, `go.mod`), on a scratch module outside the
repository:

```
no-append   : 2026-08-01T00:00:00Z    -- MAX(COALESCE(NULL,''), created_at)
later-append: 2026-08-20T00:00:00Z    -- append after created_at wins
older-append: 2026-08-01T00:00:00Z    -- created_at wins when it is later
typeof      : text
```

### 3. The doc comment — the (b) bullet stops asserting the old design

`internal/verify/rules_fs.go:310-314` reads today:

> (b) Idle: no READY/IN-PROGRESS story and no non-correction worklog
> append in idle_days. **An epic with no such append at all counts as
> idle (COALESCE to the empty string, which sorts before any
> timestamp.)** Correction rows are excluded so an unrelated historical
> correction cannot reset a neglected epic's clock (§5.7, INV-117).

The bolded sentence is replaced by one stating the anchor and why the
inner `COALESCE` survives — the comment's job here is to stop a future
reader from "simplifying" the expression back into the defect. The
paragraph at `:325-329` about the lexical comparison being sound because
every verb writes one canonical date form is **unchanged and now covers
one more column**: `created_at` is written by `now()` on the verb route
and normalized on the import route, so it is in the same canonical form
the comparison already assumes.

### 4. The test — one fresh-epic fixture

A new test beside the R10 run in `internal/verify/verify_test.go`: an
ACTIVE epic whose `created_at` is **now**, with no worklog row at all and
one non-terminal story (so trigger (a) is silent and the assertion
isolates (b)), asserting R10 says nothing. Its inverse is already
covered — every existing R10 fixture seeds an old `created_at`
(`verify_test.go:744-745`, `:762`, `:842`, `:865-867`, `:939`,
`:1394-1400` all use a 60-day-old stamp or `2000-01-01`/`2020-01-01`), so
the new case is the only one that discriminates the fix from the defect.

### 5. The revision-history entry

One entry in the spec's history, in the form the last two carry
(`docs/v0-spec.md:559-575`), stating: R10's idle clock had no starting
point, so an ACTIVE epic with no non-correction append was reported idle
from the second it was activated — at the commit boundary, on a freshly
initialized tracker, contradicting the rule's own horizon sentence. (b)
now measures from the later of the last non-correction append and
`epics.created_at`, the one date every epic has on every route. No rule
moves partition, no severity changes, no message changes, no schema
change, no new verb, no new flag, no `--json` document changes.

## Test obligations

1. **The new fixture is red before and green after.** The fixture of §4
   run against the **pre-amendment** query must fail — otherwise it
   passes vacuously and proves nothing. Evidence at drafting: the same
   condition, run through the CLI on a throwaway tracker, produced the
   idle clause before the change and did not after (Evidence anchor
   below).
2. **Non-reversal of every existing R10 assertion.** All four R10 tests
   and the coverage-matrix R10 seed must pass **unchanged** — no fixture
   may be re-dated to keep it green, because re-dating a fixture to suit
   a change is how a regression is laundered into a pass. Measured at
   drafting: the whole `internal/verify` suite passes against a patched
   copy with no test edits (Evidence anchor).
3. **The window boundary still discriminates.** `TC-EPIC-152`
   (`docs/v0-test-design.md:849`) and `TC-META-22`/`TC-META-23`
   (`:1856-1857`) exercise (b)'s edge with `idle_days = 1` and `= 3`
   against epics that **do** have appends; they must be unaffected,
   which is the direct check that the anchor did not become a second
   suppressor on epics with a ledger.
4. **The correction exclusion is untouched.**
   `TestR10CorrectionDoesNotResetClock` (`verify_test.go:862`) must pass
   unchanged: the anchor changes what happens when there is **no**
   non-correction append, and must not give a correction row a way back
   into the clock.
5. **The new test-design row and the recomputed counts.**
   `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   exit 0 with `TC-EPIC` one higher than 168.
6. **`make gates` exit 0** on the applying tree.

## What this change does NOT do

- **It does not touch trigger (a).** The homeless trigger is
  window-independent by design and stays so; in the repro above its half
  of the line is correct and remains after the fix.
- **It does not silence any epic that has a ledger.** For every epic
  with at least one non-correction append at or after its `created_at` —
  which is every epic the verb route can produce, and every imported
  epic whose `created_at` was derived rather than supplied — the
  comparison value is the same last-append date it is today.
- **It does not move R10 between partitions.** The rule was moved into
  the fast set by `r10-sees-the-window-it-was-meant-to-watch` and stays
  there; the added term is one more column of the same table already in
  the `FROM` clause, no join and no new table.
- **It does not change either R10 message string.** The idle line still
  reads "epic X is idle (no active story, no append in N days)"
  (`internal/verify/rules_fs.go:421`) and the merged line still reads as
  at `:417`. Only the set of epics it is said about changes.
- **It does not change the repository's own `verify` output.** All six
  epics in this tracker are CLOSED, and R10's query is scoped to
  `e.status = 'ACTIVE'` (`internal/verify/rules_fs.go:369`), so no epic
  here is evaluated by R10 at all. Measured, before and after: identical
  output, 33 advisories, all R13 (Evidence anchor).
- **It does not add `created_at` to any read verb's output.** `epic show
  --json` still does not print the field; whether it should is a separate
  question, filed as a fork below rather than smuggled in here.
- **It does not touch `stale`.** `stale` is file-staleness
  (`docs/v0-spec.md:1491`), a different mechanism from epic idleness, and
  the two are not to be conflated.

## Consequences accepted

1. **A corpus that supplies an explicit `created_at` in the future
   anchors R10(b) that far ahead — unbounded, not self-clearing.**
   `epicCreatedAt` takes an explicit corpus `created_at` verbatim after
   `normalizeExplicit` (`internal/verb/import_insert.go:481-486`,
   `internal/verb/import_dates.go:290-298`), which checks only that the
   value parses, not that it is bounded. The importer's `checkBounds`
   (`internal/verb/import_dates.go:514-529`, "a future date fails the
   import") is applied to worklog dates (`:425`) and task dates (`:557`)
   but never to `epicCreatedAt`'s result. So a corpus `created_at` set
   arbitrarily far in the future silences trigger (b) for that epic
   indefinitely, not merely for one `idle_days` window. Closing this —
   range-checking `created_at` at import — is outside this ruling's
   scope and is filed as a task at application.
2. **One more column is read per epic row.** `created_at` is already in
   the scanned `epics` row; no join, no index, no measurable cost, and
   R10 remains a pure-SQL rule fit for the commit boundary.
3. **The rule now depends on a date the operator cannot see through a
   read verb.** If R10(b) is silent when an operator expects it, the
   reason may be a `created_at` that no `list`, `show` or `epic show`
   prints. Accepted for this amendment; named as a fork below.
4. **The advisory count on a fresh tracker drops by nothing visible.**
   The first-epic line does not disappear — it loses its false clause and
   keeps its true one. An operator who had learned to read that line as
   "two problems" now reads one.
5. **A crafted dump can plant a `created_at` that silences R10(b)
   permanently.** `epics.created_at` carries no CHECK constraint
   (`internal/schema/ddl.sql:47`), §8.5's load validation checks the DDL,
   the statement grammar and `meta` only (`docs/v0-spec.md:1903-1955`),
   and R17 scans `created_at` for UTF-8/control characters
   (`internal/rules/r17.go:74,85`) without a date-shape check. A future
   or lexically-late malformed value therefore loads clean. This gap
   pre-exists this change but this change makes it load-bearing for
   R10(b); closing it is out of scope and is filed as a task at
   application.

## Choices this ruling does not pin

1. **Where the new sentence sits inside R10's row.** Drafted immediately
   after the correction parenthetical and before "One epic yields one
   line", because that is where (b)'s own definition ends; an applier who
   finds the row reads better with it at the end may move it, provided it
   stays inside the (b) clause.
2. **Whether the new case is its own `TC-EPIC` row or an extension of
   `TC-EPIC-151`.** Drafted as its own row: `TC-EPIC-151` asserts the
   idle **report**, and a silence case folded into it would leave the
   document with one row asserting two opposite outcomes. The applier
   assigns the id from the next free number at application time.
3. **The new test's name.** Drafted as a sibling of the existing R10 run;
   whether it is a standalone `func` or a case in `TestR10Messages`'s
   table is the applier's call — the table already carries silence cases
   (`want: ""`, `verify_test.go:814`, `:822`, `:836`), so folding it in
   is legitimate as long as the fixture's `created_at` is **recent**,
   which the table's shared seed at `:842` is not.
4. **The exact comment wording** at `internal/verify/rules_fs.go:310-314`.
5. **The spec revision number.** Several waves touch the spec
   concurrently; the applier assigns the next free number and writes the
   matching history entry.

## Evidence anchor

All measured at drafting against commit `5b0fc87`, with the amendment
applied to a **copy** of `internal/` and `cmd/` outside the repository
(the repository's own tree was not modified):

1. **Before, on a throwaway tracker** — `epic create` + `epic activate`,
   then `verify --fast`:

   ```
   warn R10: epic e1 has no story that can receive work; new work has no home; and it is idle (no append in 14 days)
   verify --fast: 0 violation(s), 1 advisory
   ```

2. **After, same sequence, patched binary**:

   ```
   warn R10: epic e1 has no story that can receive work; new work has no home
   verify --fast: 0 violation(s), 1 advisory
   ```

   The idle clause is gone; trigger (a) still speaks, correctly.

3. **Non-reversal**: `go test ./internal/verify/` against the patched
   copy, with **no test file edited** — `ok
   github.com/Spoloborota/selftracked/internal/verify`. The whole R10
   run, the coverage matrix and the partition test pass as written.

4. **This repository's own tracker is unaffected**: `verify` run with the
   shipped binary and with the patched one, in this repository, produced
   byte-identical output — `verify full: 0 violation(s), 33 advisory`,
   every advisory an R13 line, no R10 line in either. All six epics are
   CLOSED (`epic list`), and R10's `WHERE` clause is `e.status =
   'ACTIVE'`.

5. **Scalar-`MAX` semantics** on `modernc.org/sqlite v1.54.0`, the
   driver in `go.mod`: quoted in §2 above — no append → `created_at`;
   later append → the append; earlier append → `created_at`; result type
   `text`.

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0.
2. `go test ./internal/verify/` — exit 0, with the new fixture present
   and **no existing R10 fixture re-dated**.
3. The new fixture run against the **pre-amendment** query — exit
   **non-zero** (test obligation 1), proving it discriminates.
4. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, `TC-EPIC` count one higher than 168.
5. `make gates` — exit 0.
6. A throwaway-tracker transcript under `$TMPDIR`, removed after the run:
   `init` → `epic create` → `epic activate` → `verify --fast`, whose
   output must carry the homeless clause and **not** the idle clause, and
   exit 0. The "before" this replaces is quoted in the Evidence anchor.
7. `selftracked verify` on this repository's own tracker — exit 0, output
   unchanged from before the amendment (Evidence anchor item 4 is the
   prediction; the applier records the observed pair).

Tracker evidence a fresh-context reviewer will look for: task **#69**
unparked and moved to its terminal status with a `status_note` naming
this amendment and the applying commit; a worklog row whose `gate` field
carries the exit-0 results of 1, 2, 4 and 5 above and whose `review`
field records the fresh-context re-run; and the spec's revision line
(`docs/v0-spec.md:13`) reading one revision higher than 3.89 with the
matching history entry.

## Application addendum (2026-08-29)

Recorded at application time, when the proposal's wording met the live
documents. Proposal commit `4682cb9`; applying commit `505d73a`, whose file
list is `docs/v0-entity-state-reference.md`, `docs/v0-spec.md`,
`docs/v0-test-design.md`, `internal/verify/rules_fs.go` and
`internal/verify/verify_test.go` — five files, 74 insertions, 15 deletions
(`git show --stat 505d73a`). The line citations below are the **landed**
ones, re-derived from the committed files rather than trusted from drafting.

1. **The query landed as the scalar `MAX` over the retained `COALESCE`**
   (`internal/verify/rules_fs.go:381-382`):

   ```sql
   AND MAX(COALESCE((SELECT MAX(w.date) FROM worklog w
                     WHERE w.epic = e.slug AND w.corrects IS NULL), ''), e.created_at) < ?
   ```

   — the reading this proposal adjudicated in "What changes" §2: task #69's
   own note carried two clauses ("the later of the last non-correction
   append and created_at" against "the one-line COALESCE change"), and the
   ruled reading treats "one-line COALESCE change" as naming the *line* the
   edit lands on, not the *function* it must keep using. The landed code and
   the landed spec sentence (point 4 below) say the same thing.
2. **The doc-comment bullet stopped asserting the old design.** The (b)
   bullet at `internal/verify/rules_fs.go:310-324` (drafted as `:310-314`;
   the landed rewrite runs longer) replaces the "COALESCE to the empty
   string" sentence with the anchor, states why the inner `COALESCE`
   survives — so the scalar `MAX` never sees a `NULL` — and warns against
   "simplifying" the expression back to the defect, exactly as drafted in
   "What changes" §3.
3. **The fixture landed as a standalone func, per unpinned choice 3**:
   `TestR10FreshEpicIsNotIdle` (`internal/verify/verify_test.go:750-767`),
   seeded as drafted — an ACTIVE epic with a fresh `created_at`, one PLANNED
   story, no worklog row — and asserting R10 stays silent. This is
   `TC-EPIC-169` (point 6 below).
4. **`docs/v0-spec.md` revision 3.91 → 3.92**, the status line
   (`docs/v0-spec.md:13`) and the history entry (`:606-624`) both, and the
   R10 row's anchor sentence landed inside §7 as adjudicated (unpinned
   choice 1: after the correction parenthetical, before "One epic yields
   one line") — `docs/v0-spec.md:1707`, one paragraph, the sentence
   beginning "**The clock is anchored, not open-ended**" through "…an
   unanchored comparison has none." No rule moved partition, no severity
   changed, neither message string (`:417`, `:421`) changed, matching "What
   this change does NOT do".
5. **`docs/v0-entity-state-reference.md` revision 21 → 22**, one inline
   sentence in the R10 **(b)** bullet (`docs/v0-entity-state-reference.md
   :1107-1109`, ending "(rev 3.92, amendment
   `the-idle-clock-starts-when-the-epic-does`)"), matching the rider drafted
   in the target line. **This is an inline marker, not a dedicated
   revision-history paragraph** — the document carries no changelog section
   of its own, and no such paragraph was drafted or landed; the revision
   number in the header (`:3`) is the only other place rev 22 appears. The
   document's separate "read against revision" sentence
   (`docs/v0-entity-state-reference.md:361`, "The specification this
   document is read against is now **revision 3.89**.") was **not** touched
   by this landing and is now stale against spec 3.92 — this proposal never
   scoped that sentence, and its staleness is filed as residue (point 8,
   task #205).
6. **`docs/v0-test-design.md` revision 35 → 36.** One row landed at
   `docs/v0-test-design.md:849`, `TC-EPIC-169`, in the R10 run beside
   `TC-EPIC-151` and before `TC-EPIC-152` exactly as drafted, assigned per
   unpinned choice 2 as its own row rather than folded into `TC-EPIC-151`.
   §13's counts, recomputed by `scripts/check-test-design.py`
   (`docs/v0-test-design.md:3464`): **1694 cases** — `contract` 1483,
   `char` 178, `regression` 33, no `pending` row left; the `TC-EPIC` prefix
   row in the totals table reads **169** (up from 168).
7. **This repository's own tracker is unaffected, and the drafting-time
   prediction of 33 advisories drifted to 32 by application time** —
   independently re-measured, not assumed. `git show --stat 505d73a`
   confirms all six epics were already `CLOSED` at landing (`epic list`,
   above), so R10's `WHERE e.status = 'ACTIVE'` clause selects no row here,
   matching "What this change does NOT do". Re-derivation: a scratch clone
   of this repository checked out at `505d73a`, with `core.hooksPath` set
   to `.selftracked/hooks` (matching this repository's own config) and its
   dump loaded via `selftracked init && selftracked load --force`, gives
   `selftracked verify` → **0 violation(s), 32 advisory**, every advisory
   an `R13` line (`OPEN task #… has no home link`), no `R10` line — the
   scratch clone's tasks table at that commit runs through `#202`. (An
   earlier pass of the same reproduction without `core.hooksPath` set
   showed 34 advisories — the two extra were spurious `R11` "hook missing"
   lines from the fresh clone's unconfigured `.git/hooks`, an artifact of
   the scratch environment, not of the tracker; setting `core.hooksPath` to
   match this repository's actual configuration removed them and yielded
   32. The same reproduction re-run at the drafting commit `5b0fc87`
   (Evidence anchor item 4's basis) gives **1 violation(s), 33 advisory**,
   its highest-numbered `R13` task `#198` — the 1 violation is an artifact
   of the scratch clone's `R5` commit-hash resolution against a shallow
   checkout, not a defect in the drafting-time tracker. Four tasks (`#199`
   through `#202`) were created between the drafting and application
   measurements, yet the advisory count fell by one rather than rising by
   four; this landing does not diagnose which of those four intervening
   writes closed or homed an `R13`-triggering task, that being outside its
   scope.)
8. **Residue filed at application**, per "Consequences accepted" items 1
   and 5 and the operator-visibility gap named in item 3, plus one
   documentary gap this landing itself left behind — three tasks, current
   titles (`selftracked show <id>`):
   - **#203** — "epics.created_at has no shape or range guard at load or
     import, and R10(b) now anchors on it: a crafted dump or an explicit
     future corpus created_at silences the idle clock" (Consequences
     accepted items 1 and 5).
   - **#204** — "epic show prints no created_at, so R10(b)'s new anchor is
     invisible to the reader" (Consequences accepted item 3).
   - **#205** — "entity-ref's revision note still says 'read against
     revision 3.89' while the header is at rev 22 / spec 3.92" — the stale
     sentence named in point 5 above, found during application rather than
     drafted for.
   All three are `OPEN` at this writing and are counted among the 32
   advisories above once created — `#203` and `#204` (created before this
   commit's `verify` run) already are; `#205`, filed after, is not yet
   reflected in that count.

**Verification status.** The new fixture was confirmed red before and
green after the query change, by the independent verifier, in a scratch
copy — not this repository's own tree — matching test obligation 1. All of
"Verification"'s post-conditions were re-run at application time and
passed: `go build ./...`; `go test ./internal/verify/`, the new fixture
included and no existing R10 fixture re-dated (test obligation 2);
`python3 scripts/check-test-design.py --manifest test/expected-fail.txt`,
exit 0, `TC-EPIC` one higher than 168 (point 6 above); `make gates`, exit
0; the throwaway-tracker transcript (`init` → `epic create` → `epic
activate` → `verify --fast`) carrying the homeless clause and not the idle
clause; and `selftracked verify` on this repository's own tracker, exit 0,
output unchanged in substance from before the amendment (point 7 above,
re-measured rather than merely predicted). Independently verified. Task
**#69** — parked at drafting — was unparked and moved to DONE via the
bookkeeping commit `60ae905` ("Bookkeeping: #69 DONE —
the-idle-clock-starts-when-the-epic-does landed end to end (505d73a,
independently verified); residue tasks filed").
