# Change: the stored timestamp form is judged in every column that holds it

Target: two places in `docs/v0-spec.md`.

- **§7, the R17 rule row** (`docs/v0-spec.md:2150`), whose date-shape
  clause today judges `epics.created_at` alone. It gains the four
  remaining columns that hold the same form — `tasks.created_at`,
  `tasks.updated_at`, `worklog.date` and `events.at` — as subjects of the
  **same** predicate, and the row's residue clause, which after the #210
  amendment names those four as uncovered, is deleted: no ungated date
  column is left outside R17's date-shape check.
- **§6.2, the `show` verb's row** (`docs/v0-spec.md:1962`), whose
  `created_at` paragraph ends "`tasks.created_at` has no rule reading
  it". That clause is a reason given for a **read-surface** decision and
  its substance survives — R10 still anchors on `epics.created_at` alone
  — but taken literally it becomes false the moment R17 judges the
  column's form, and an authoritative spec that contradicts itself is not
  an option. It gains a precision edit naming what stays true: no rule
  reads its *value*.

There is **no §10 change**. §10 states the importer's obligations — the
shapes its doors accept and the refusals they raise — and this amendment
adds no refusal, removes none, and changes no token. Its one importer
edit is internal to the git leg (see "What changes" §2): a year bound
that **disqualifies** that leg exactly as an unparseable author date
already disqualifies it today, leaving the episode to fall back to the
explicit date or the import moment. No corpus door widens or narrows,
so §10 has nothing to say that it does not already say. That is the
difference between this half and the #210 amendment
(`close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store`),
whose half needed a door refusal before its predicate could describe the
truth.

Revision bump: **revision next** — the next free number at application
time (**3.108** is current at drafting, `docs/v0-spec.md:13`). Several
amendments are in flight concurrently, so the applier assigns the number
and writes the matching history entry; "revision next" is used
throughout this document rather than a guessed number.

Code and files at application time:

- `internal/rules/r17.go` — four `textCol` entries in `textScans`, today
  bare, gain the **existing** `canonTimeDefect` as their `ident` and the
  `quote` bound its sibling column already carries:
  `{name: "created_at"}` (`internal/rules/r17.go:86`) and
  `{name: "updated_at"}` (`:87`) in the `tasks` scan (`:80-88`);
  `{name: "date"}` (`:108`) in the `worklog` scan (`:105-114`); and
  `{name: "at"}` (`:134`) in the `events` scan (`:133-135`). Each becomes
  `{name: …, quote: textrules.SlugMax, ident: canonTimeDefect}`, the
  spelling `epics.created_at` already carries at `:75`.
- **No new function, no new constant, no new string.**
  `canonTimeDefect` (`internal/rules/r17.go:281-287`) and
  `r17CanonTime` (`:271`) are reused verbatim; `R17` (`:156-166`), `run`
  (`:171-201`) and `judge` (`:205-243`) need no change — `judge` calls
  `c.ident` only where it is non-nil (`:233-235`).
- `internal/verb/import_dates.go` — one bound, in `normalizeGit`
  (`internal/verb/import_dates.go:281-288`): after the parse and before
  the format, the same `0000..9999` UTC-year check the #210 amendment
  puts in `normalizeExplicit`, returning `normalizeGit`'s **existing**
  error class (no `refuse`, no code — the doc comment at `:268-280`
  states why that error carries none). No new refusal, no new token, no
  call-site change: `authorDate` (`:221-233`) already turns a
  `normalizeGit` error into `ok=false`, so the git leg simply does not
  resolve and `pickDate` (`:503-511`) falls through to the explicit date
  or `im.moment`.
- `internal/verify/r17_test.go` — the R17 fixtures, which gain one test
  per column crafted the way `TestR17DateShapePartitionAndRange`
  (`internal/verify/r17_test.go:326-358`) crafts the epic one, plus the
  seed rows those fixtures need (see test obligation 6:
  `r17Seed` (`:31-37`) carries **no** `tasks`, `worklog` or `events`
  row today).
- `internal/verb/normalize_git_test.go` and `internal/verb/import_test.go`
  — the two legs of the year bound (test obligations 9 and 10).

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** In particular **no DDL `CHECK` is added** to
any of the four columns (`internal/schema/ddl.sql:79`,
`created_at TEXT NOT NULL, updated_at TEXT NOT NULL`; `:132`,
`date TEXT NOT NULL`; `:200`, `at TEXT NOT NULL, …` — all bare, no CHECK
and no DEFAULT): the DDL block is compiled in and matched byte for byte
by the loader, so a new CHECK is a schema version change under §8.6 and
not a §7 amendment. **No new verb, no new flag, no change to any verb's
arity, no `--json` document changes. No new refusal class, and the only
importer change is the git leg's year bound described above.** **No rule
moves partition and no rule's severity
changes**: R17 is red today and red after, in full `verify` **and** in
`--fast`, and **not** in `DBOnly`.

Status: **drafted** · task **#209** — "R17 shape-checks only
epics.created_at: tasks.created_at, tasks.updated_at, worklog.date and
events.at carry no date-shape ident (all canonical today: 207/207/90/890)"
(`selftracked show '#209' --json` at drafting, `"status":"OPEN"`) ·
review tier **FULL** (`docs/v0-execution-plan.md:304-306`, D-EP7 —
"Mandatory for … anything touching the spec") · owner-directed
2026-08-29 · **not yet applied**; the application addendum at the end is
reserved and is filled at landing.

**There is no owner ruling to quote.** #209's `note` is the generic
triage boilerplate — "Triaged on creation: owner directed the research
2026-08-29 and asked for the backlog entry; route decided by the
research." — verbatim from the `--json` read above, and it carries no
#209-specific prose beyond the title. What this proposal executes is the
ground the task was filed on, which is on record in a tracked file: the
"Forks for the owner" section of the landed amendment
`epics-created-at-is-bounded-and-shaped`
(`openspec/changes/epics-created-at-is-bounded-and-shaped/proposal.md:716-775`),
which set the narrow branch aside with the words "#203 names one column;
the other five deserve their own amendment with `close_sweep`'s two
forms settled first", and that landing's own residue note (`:938-943`).
`close_sweep`'s two forms are settled by the #210 amendment; this is the
other five minus that one.

The task title's counts — 207/207/90/890 — were accurate at their own
point in time and are **superseded by growth, not corrected**: the live
figures are 213/213/90/912, still 0 non-canonical (Evidence anchor item
3).

Every line citation in this document is a **drafting-time** one, true
against commit `f1e386e`, the working tree clean but for the #210
amendment's own uncommitted directory; the landing will move some of
them, and the landed locations belong in the application addendum at the
end.

## Why

### Four columns hold one form, and nothing checks that they do

R17's date-shape clause exists because `epics.created_at` became
load-bearing and no rule judged its form. The clause landed on that one
column. The four columns beside it hold the **same** form, written by
the **same** function, and carry no `ident` at all:

```go
{table: "tasks", keys: []string{"id"}, label: "task #%s", cols: []textCol{
	…
	{name: "created_at"},
	{name: "updated_at"},
}},
```

(`internal/rules/r17.go:80-88`, the two bare entries at `:86` and `:87`;
`worklog.date` is the bare `{name: "date"}` at `:108`, `events.at` the
bare `{name: "at"}` at `:134`). A bare column gets R17's two
unconditional checks and nothing else — UTF-8 validity and the control
set (`internal/rules/r17.go:218-232`) — and the third check runs only
where `ident` is set (`:233-239`). So a crafted dump or raw SQL can seat
four letters in any of them and both `verify` partitions stay green,
exactly as they did for `epics.created_at` before
`epics-created-at-is-bounded-and-shaped` landed.

### Every writer of the four emits the canonical form — measured, not assumed, with one bound added

This is the finding that makes this amendment four bindings rather than
a door fix plus a predicate. Each column's every write path was walked
at drafting; one of them, `worklog.date`'s git leg, needs a single
in-place bound and gets it here rather than being left as a live writer
that can violate the shape this amendment judges:

- **`tasks.created_at` / `tasks.updated_at`.** The creation INSERT binds
  one stamp to both columns —
  `INSERT INTO tasks (title, status, status_note, epic, created_at, updated_at)`
  at `internal/verb/tasks.go:211-213`, whose `stamp := now()` is computed
  at `:202` — and every subsequent write is an
  `UPDATE … updated_at = ?` bound to `now()`
  (`internal/verb/tasks.go:1009`, `:1280`, `:1340`, `:1377`, `:1778`).
  `now()` is one function, `internal/verb/pipeline.go:72-74`:
  `time.Now().UTC().Format("2006-01-02T15:04:05Z")`. The **import**
  path binds `t.date` to both columns
  (`internal/verb/import_insert.go:886-888`), and `t.date` comes from
  `resolveTasks` (`internal/verb/import_dates.go:535-563`): either
  `normalizeMaybe(r.Date)` → `normalizeExplicit`
  (`internal/verb/import_dates.go:579-584`, `:293-301`), which **always**
  reformats its input to `canonTime` (`:26`, the identical layout
  string), or `im.moment`, itself `now()`
  (`internal/verb/import.go:251`, `im := &importer{moment: now(), …}`).
  There is **no raw-pass-through branch** — unlike `close_sweep`'s,
  which is the whole subject of the #210 amendment.
- **`worklog.date`.** The live write is
  `INSERT INTO worklog (epic, seq, story, date, …)` at
  `internal/verb/worklog.go:72-75`, binding `now()`. The **import** path
  binds `ep.date` (`internal/verb/import_insert.go:975-978`), resolved
  by `resolveEpisode` (`internal/verb/import_dates.go:382-429`) through
  `im.pickDate(gitDate, explicit)` (`:503-511`): the git leg is
  `normalizeGit`'s output (`:281-288`, the same `canonTime` reformat),
  the explicit leg is `normalizeMaybe`'s (`:402`), and the fallback is
  `im.moment`. The explicit leg and the fallback are canonical by
  construction; **the git leg is not, and this amendment bounds it.**
  `normalizeGit` parses RFC3339 and re-renders `t.UTC()`, and the UTC
  conversion can carry the year outside the four digits §5's stored form
  can express — `9999-12-31T23:00:00-05:00` renders as
  `10000-01-01T04:00:00Z` — because Go's year verb is not fixed-width
  outside `0000..9999` (the #210 amendment measured both ends on a
  throwaway Go run,
  `openspec/changes/close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store/proposal.md:283-301`).
  `authorDate` (`internal/verb/import_dates.go:221-233`) feeds
  `git show -s --format=%aI` on a cited commit straight into
  `normalizeGit`, and `pickDate` prefers the git leg whenever it
  resolves, so a crafted `GIT_AUTHOR_DATE` on a cited commit can seat a
  non-canonical `worklog.date` through a plain `import` — no crafted
  dump and no raw SQL. R17 would catch it, which is the rule's contract
  working; but a column this amendment shapes should not have a live
  writer that can violate the shape, so the bound is added here ("What
  changes" §2). It is not a refusal: the leg is disqualified exactly as
  an unparseable author date disqualifies it today, and the episode
  falls back to the explicit date or `im.moment`.
- **`events.at`.** There is a single chokepoint and it takes no
  caller-supplied date at all: `mutateInTx`
  (`internal/verb/pipeline.go:234-257`) computes `stamp := now()` once
  per transaction (`:244`) and binds it to every row of
  `INSERT INTO events (at, entity, event, detail)` (`:247-248`). Every
  mutating verb, `import` included, returns `[]Event` values that carry
  no date field. **No corpus-supplied path to `events.at` exists.** The
  column is additionally append-only by trigger
  (`internal/schema/ddl.sql:241-244`, `events_no_update` /
  `events_no_delete`), so a written value is permanent — which is a
  reason to judge it, not a reason to skip it.

The consequence is stated plainly because it is what sizes this
amendment: **there is no corpus door to fix.** Every writer of the four
columns is canonical — the one exception being the git leg's year, which
this amendment bounds in place without touching a door or a refusal —
the ident describes the truth on day one, and R17's own
sentence — "**No verb can produce a finding here**"
(`docs/v0-spec.md:2150`) — stays true for all four the moment the
bindings land.

### The rule already scans these columns; only the verdict is missing

`R17` walks `textScans` whole (`internal/rules/r17.go:156-166`), `run`
selects every listed column (`:171-201`), and `judge` renders an `ident`
finding through the shape every other clause uses
(`internal/rules/r17.go:236-239`):

```go
if defect, bad := c.ident(v); bad {
	out = append(out, Violation{Rule: ruleR17, Message: fmt.Sprintf(
		"%s: %s %q %s; %s",
		where, c.name, textrules.Quote(v, c.quote), defect, r17Repair)})
}
```

`where` is the scan's own label rendered over its key columns
(`internal/rules/r17.go:210`), so the column and its row are named
by the table's existing entries and nothing new has to say them:
`task #%s` keyed on `id` (`internal/rules/r17.go:80`),
`worklog %q/%s` keyed on `epic` and `seq` (`:105`), and
`events seq %s` keyed on `seq` (`:133`). `canonTimeDefect`'s message —
`"is not §5's stored timestamp form \`" + r17CanonTime + "\`"`
(`internal/rules/r17.go:284`) — is reused **verbatim**: it names the
form, `judge` names the column, and `r17Repair`
(`internal/rules/r17.go:18-20`) carries the repair clause. Nothing about
the finding's text needs authoring.

### The placement is inherited, not chosen

R17 is called **once, whole**, and unconditionally.
`internal/verify/verify.go:135-142` reads, in `stage1`:

```go
// R17 takes R4's placement exactly (§7): red, in both partitions, and
// deliberately outside DBOnly — it fetches by SQL but judges in Go, and
// §8.5's door stays bounded to grammar and execution posture.
r17, err := rules.R17(ctx, db)
```

with no `fast` guard anywhere on that call, and `rules.DBOnly`
(`internal/rules/rules.go:29-41`) runs `r6, r7, r8, r9, r12` only — R17
is not among them. Severity is keyed by **rule name**, not by column or
`ident`: `advisoryRules`
(`internal/verify/verify.go:35`) is
`map[string]bool{"R10": true, "R11": true, "R13": true, "R15": true, "R16": true}`.
So the four new bindings inherit `epics.created_at`'s placement exactly
— **red, in both partitions, outside `DBOnly`** — and there is no seam
at which a per-column severity or a full-only carve-out could be
expressed. Either would be a **new mechanism** in the verifier, and this
amendment adds none.

### The form is not a matter of opinion, and this tracker already holds it

Measured on this repository's own tracked dump, read as text — never
`sqlite3` on the database — as of dump `7c65424ccf79`
(`git hash-object .selftracked/dump.sql`), classifying every value
against `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`:

| Column | rows | canonical | day-only | any other shape |
|---|---|---|---|---|
| `tasks.created_at` | 213 | 213 | 0 | 0 |
| `tasks.updated_at` | 213 | 213 | 0 | 0 |
| `worklog.date` | 90 | 90 | 0 | 0 |
| `events.at` | 912 | 912 | 0 | 0 |

The detection half therefore costs this tracker nothing, and
`TestR17GreenOnThisRepositorysOwnDump`
(`internal/verify/r17_test.go:421`) stays green on landing.

## What changes

### 1. The rule — four bindings, no new code

`internal/rules/r17.go`'s `textScans` gains four `ident` bindings and
four `quote` bounds, each entry taking the exact spelling the sibling
column at `:75` already carries:

```go
{name: "created_at", quote: textrules.SlugMax, ident: canonTimeDefect},  // tasks, :86
{name: "updated_at", quote: textrules.SlugMax, ident: canonTimeDefect},  // tasks, :87
{name: "date",       quote: textrules.SlugMax, ident: canonTimeDefect},  // worklog, :108
{name: "at",         quote: textrules.SlugMax, ident: canonTimeDefect},  // events, :134
```

`canonTimeDefect` is unchanged, `r17CanonTime` is unchanged, and no
fifth spelling of the layout string is introduced — the constant's own
comment (`internal/rules/r17.go:267-270`) exists to prevent exactly
that. The findings render as, respectively:

```
task #42: created_at "2026-08-29" is not §5's stored timestamp form `2006-01-02T15:04:05Z`; no verb wrote this value — it arrived through `load` or raw SQL; repair it at the source: …
worklog "zz-epic"/3: date "zzzz" is not §5's stored timestamp form `2006-01-02T15:04:05Z`; …
events seq 17: at "2026-08-29T09:33:42.5Z" is not §5's stored timestamp form `2006-01-02T15:04:05Z`; …
```

— R17's existing shape, the value clipped at the identifier bound
(`textrules.SlugMax = 64`, `internal/textrules/textrules.go:31`) and the
repair clause carried, like every other `ident` finding of the rule.

### 2. The importer — one year bound on the git leg, no new refusal

`normalizeGit` (`internal/verb/import_dates.go:281-288`) gains, between
its parse and its format, the `0000..9999` UTC-year check the #210
amendment introduces in `normalizeExplicit` (that amendment's "What
changes" §1, second bullet,
`openspec/changes/close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store/proposal.md:283-301`,
which also carries the measured examples: `9999-12-31T23:00:00-05:00` →
year 10000, `0000-01-01T00:30:00+01:00` → year -1). Out of range,
`normalizeGit` returns its **existing** error — the plain
`fmt.Errorf("unparseable git author date %q", bounded(s))` at `:285`,
whose doc comment (`:268-280`) deliberately keeps it free of a §6.1 code
because no caller surfaces it.

What that does at the call sites is nothing new. `authorDate` (`:221-233`)
already maps any `normalizeGit` error to `ok=false`, and `firstCommitDate`
(`:241-267`) already skips such a line; `resolveEpisode` (`:382-429`)
then reaches `pickDate` (`:503-511`) with an empty git date and takes the
explicit one, or `im.moment`. So a `GIT_AUTHOR_DATE` outside the
four-digit year range **disqualifies the git leg** exactly as a garbled
author date disqualifies it today — it is not refused, the import does
not fail, and no exit code, token or message class is added.

The check is the same predicate #210 puts in `normalizeExplicit`, so it
is written once and shared. Which of the two amendments factors it into a
helper depends on landing order — see "Choices this ruling does not pin"
item 7.

### 3. §7 — R17's date-shape clause covers all five timestamp columns, and the residue clause goes

This amendment lands **after** the #210 amendment
(`close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store`),
which edits the same sentence. Today (`docs/v0-spec.md:2150`) the clause
ends:

> The other five ungated date columns — `epics.close_sweep`,
> `tasks.created_at`, `tasks.updated_at`, `worklog.date` and `events.at`
> — are deliberately **not** covered: `close_sweep` is written day-only
> by `epic close` and therefore holds a different canonical form, so one
> shared predicate is not available and the family needs its own
> amendment.

The #210 amendment proposes to replace that with, verbatim from its own
"What changes" §4 — read in the sibling **as it stands now**, that
proposal having been rewritten since this one was drafted
(`openspec/changes/close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store/proposal.md:425-428`):

> The other four ungated date columns — `tasks.created_at`,
> `tasks.updated_at`, `worklog.date` and `events.at` — are still not
> covered; they hold the timestamp form and are a separate amendment's
> subject.

**This amendment is that subject**, so the sentence is a residue clause
and is deleted rather than narrowed again. Two edits, both inside R17's
row:

**(a)** The date-shape clause's subject line, today
"— **and `epics.created_at` is in the one stored timestamp form**
(amendment `epics-created-at-is-bounded-and-shaped`)", widens to name
every column that holds the form:

> — **and `epics.created_at`, `tasks.created_at`, `tasks.updated_at`,
> `worklog.date` and `events.at` are in the one stored timestamp form**
> (amendments `epics-created-at-is-bounded-and-shaped` and
> `the-timestamp-form-is-judged-in-every-column-that-holds-it`): the
> form `now()` writes and the importer normalises to, …

The rest of the clause — the parse-and-reformat justification, the
enumerated rejected shapes, the shape-not-range sentence and the
placement sentence — is **unchanged in wording**, now read over five
columns instead of one. Its one column-specific sentence, "The column is
checked because R10's trigger (b) now anchors on it", stays as the
reason `epics.created_at` was the **first** column checked and gains one
clause naming the reason the other four are checked now: they hold the
same form from the same writer, and a value no verb could have written
is R17's subject wherever it is stored.

**(b)** The residue sentence quoted above is replaced by a closing
statement that the family is complete:

> **Every ungated date column is now covered**: the five above by this
> timestamp predicate, and `epics.close_sweep` by the day-only one
> (amendment
> `close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store`).
> No date column in the schema is left outside R17's date-shape check,
> and the two forms stay two forms on purpose — a timestamp for the five,
> a calendar day for the sweep — because unifying them is a schema
> change, not a rule change.

The #210 amendment has already been rewritten once since this document
was drafted — the citation above was re-derived against its current text
— and may be edited again before it lands. So the contingency stands and
is the governing instruction: the applier of this one re-reads the
**landed** sentence and deletes **whatever residue clause names these
four columns**, rather than pattern-matching the quoted text or trusting
the line range. The post-condition is what governs: after this amendment
no sentence in §7 says any date column is uncovered.

### 4. §6.2 — the `show` row's `created_at` clause names what stays true

`docs/v0-spec.md:1962` — the `show` verb's row — ends its `created_at`
paragraph:

> An **epic** reference also prints `created_at`, in text and `--json`,
> in the form and for the reason §6.2's `epic` row states (amendment
> `the-idle-anchor-has-a-reader`). A **task** reference does not: R10
> anchors on `epics.created_at` alone, and `tasks.created_at` has no rule
> reading it.

The final clause is a reason given for a **read-surface** decision and
its substance survives this amendment: R10 still anchors on
`epics.created_at` alone, and nothing here gives `tasks.created_at` a
reader in the sense that paragraph means — a rule that consumes the
value's meaning. Taken literally, though, it is false the moment R17
judges the column's form, and a spec that has to be read charitably to
stay true is the drift this project's conventions exist to prevent. The
clause is therefore made precise in the same landing:

> … A **task** reference does not: R10 anchors on `epics.created_at`
> alone, and no rule **reads its value** — after amendment
> `the-timestamp-form-is-judged-in-every-column-that-holds-it`, §7's R17
> judges the column's *form*, which is a check on what a verb could have
> written and not a reader of the date.

One clause, in a row this landing is already editing the document for. It
touches no decision, no rule and no behaviour; it exists so that no
sentence in the spec is left saying a column has no rule reading it in
the same revision whose §7 gives it one.

### 5. The revision-history entry

One entry in the spec's history, in the form the entries above it carry
(the `epics-created-at-is-bounded-and-shaped` entry begins at
`docs/v0-spec.md:784`), stating: R17's date-shape clause landed on
`epics.created_at` alone because `close_sweep` held a different form and
the family needed its own settlement; with the sweep settled, the four
columns that hold the **same** form — `tasks.created_at`,
`tasks.updated_at`, `worklog.date` and `events.at` — bind the **same**
predicate, `canonTimeDefect`, with no new function and no new constant,
every writer of all four already emitting the canonical form save
`worklog.date`'s git leg, whose UTC year is bounded to `0000..9999` in
`normalizeGit` so that an out-of-range author date disqualifies the leg
the way an unparseable one already does; and §6.2's `show` row is made
precise, `tasks.created_at` having no rule that reads its **value**.
R17's placement is unchanged; no rule moves partition, no severity
changes, no new refusal class, no schema change, no new verb, no new
flag, no `--json` document changes.

## Test obligations

Row ids below are named by family and by "next free"; the applier
re-derives the numbers at application time and §13's totals are
recomputed by `python3 scripts/check-test-design.py --manifest
test/expected-fail.txt`, **never by hand** (today
`docs/v0-test-design.md:3880` reads **1750 cases**, `:3894`
`TC-OBS | 133`, `:3895` `TC-IMP | 90`).

1. **One `TC-OBS` row per column family, mirroring `TC-OBS-129`**
   (`docs/v0-test-design.md:3391`) in structure — the malformed legs. One
   row for `tasks` covering **both** its columns, one for `worklog.date`,
   one for `events.at`: a crafted dump seating a non-canonical value,
   loaded into a scratch tracker through §8.5's own door, in the legs
   `TC-OBS-129` already enumerates — a value in no timestamp form at all,
   a **fractional second**, a numeric **offset**, a **lowercase**
   spelling, and a **day-only** value → each R17-**red** naming the
   column, quoting the value at the identifier bound and carrying the
   repair clause. The fractional-second leg is the one that discriminates
   the implementation, for the reason `canonTimeDefect`'s own comment
   gives (`internal/rules/r17.go:273-280`).
2. **The placement and subject legs, mirroring `TC-OBS-130`**
   (`docs/v0-test-design.md:3392`), asserted **per column** and not
   inferred from the epic column's row: each malformed fixture is red
   under full `verify` **and** under `--fast`, while `rules.DBOnly`
   returns no R17 finding — so a crafted dump still `load`s at exit 0 and
   the next `verify` is what reports it; and a correctly shaped
   **far-future** stamp in each column stays **green** in both
   partitions, R17 judging the writer's grammar and never the clock.
   Per-column and not once for the set: a binding omitted from one of the
   four scans is exactly the defect a single shared assertion cannot see.
3. **A Go test per column mirroring `TestR17DateShapePartitionAndRange`**
   (`internal/verify/r17_test.go:326-358`), which is the only way R17's
   own state is reachable: `craft(t, old, replacement)`
   (`internal/verify/r17_test.go:65-87`) seeds a lawful tracker,
   serializes it, replaces one literal in the dump **text** and loads the
   result back through `load.Parse`/`load.Build` (`:43-60`), failing
   loudly if the anchor literal is absent. The assertions are the
   existing ones: the loop over `fast ∈ {false, true}` asserting a red
   finding that names the column and carries "stored timestamp form", the
   `rules.DBOnly` silence check, and the second fixture whose
   correctly-shaped far-future stamp must produce no finding in either
   Red or Advisory.
4. **The fixtures must not be able to pass vacuously.** `craft` fails the
   test when its anchor literal is not in the serialized dump, so each
   new fixture's anchor must be a value unique to the column under test —
   not a stamp that also appears in another column's row, which would
   make `strings.ReplaceAll` seat the defect in several places and the
   per-column assertion meaningless.
5. **Each new fixture is red against the pre-amendment tree.** Run
   without the four bindings, every malformed leg must produce **no** R17
   finding — that is the defect, and a fixture that is red before and
   after proves nothing about the change.
6. **The seed rows the fixtures need do not exist yet, and adding them is
   part of the work.** `r17Seed` (`internal/verify/r17_test.go:31-37`)
   seeds `path_dictionary`, `epics`, `stories` and `artifacts` and
   **no** `tasks`, `worklog` or `events` row. Whether the new rows join
   `r17Seed` or are seeded per test is an unpinned choice, but whichever
   it is, the seeded rows must be **lawful in every other rule's eyes**
   so R17 is the only rule with anything to say: a `worklog` row's
   `story` must be a real story of its epic (R4) and its `seq`
   contiguous; an `events` row's `entity` must resolve (R8); and if the
   rows join `r17Seed`, `TestR17GreenOnLawfulContent`
   (`internal/verify/r17_test.go:376-389`) must stay green with them in
   place, which is itself the assertion that the seeds are canonical.
7. **Green stays green on this repository's own dump.**
   `TestR17GreenOnThisRepositorysOwnDump`
   (`internal/verify/r17_test.go:421`) and
   `TestR17GreenOnLawfulContent` (`:376`) must pass, and the measured
   prediction is that they do: 0 non-canonical of 213/213/90/912
   (Evidence anchor item 3).
8. **Fixtures elsewhere are not measured here, and the applier owns
   them.** The live dump is measured; the fixtures under `internal/` and
   `test/` are **not** — this is a read-only drafting task and no test
   run was made. Four new `ident`s can turn a currently-green fixture red
   the way the `epics-created-at-is-bounded-and-shaped` landing did (its
   addendum records five seeds re-dated from `'d'` to a canonical stamp,
   `openspec/changes/epics-created-at-is-bounded-and-shaped/proposal.md:911-917`).
   The applier runs the suite, enumerates every fixture that turns red,
   and swaps the value for a canonical stamp where the fixture's own
   subject is some other rule — recording the list in the application
   addendum. A fixture whose **subject** changes is not a swap and is
   escalated, not edited.
9. **A unit test on `normalizeGit`'s year bound**, in
   `internal/verb/normalize_git_test.go` beside
   `TestNormalizeGitErrorCarriesNoRefusalClass` (`:19-29`) and asserting
   the same two things that test asserts: both
   `9999-12-31T23:00:00-05:00` (UTC year 10000) and
   `0000-01-01T00:30:00+01:00` (UTC year -1) return an **error**, and
   that error is **not** a `*cli.CodedError` — the bound must not
   smuggle in a §6.1 classification the callers cannot surface. The
   in-range neighbours must still succeed, so the bound is not a
   silent widening: an ordinary offset date still normalises to its
   canonical UTC stamp.
10. **A `resolveEpisode` leg where the git leg is disqualified and the
    explicit date wins.** In `internal/verb/import_test.go`, mirroring
    the date-priority matrix: `commitAt` (`:55`) already writes a commit
    with a chosen author date, and `TestImportCalendarDayDisagreement`
    (`:192`) is the existing shape for "git leg and explicit date
    disagree, git wins". The new leg gives the commit an author date
    whose UTC year leaves `0000..9999`, supplies an explicit `date`, and
    asserts the resolved episode takes the **explicit** one with
    `source == srcExplicit` — the same fallback
    `TestImportPlaceholderFallthrough` (`:228`) already demonstrates for
    a git leg that resolves nothing.
    The import must not fail: this is a disqualification, not a refusal.
    This leg carries a `TC-IMP` row of its own — the family the intro's
    `TC-IMP | 90` count belongs to — assigned from the next free number
    like the `TC-OBS` ones.
11. **The rider documents.** `docs/v0-test-design.md` (rev **53** at
    drafting, `:3`) gains the rows above and a "Revision N records …"
    paragraph in the shape of the one at `:754`; §13's counts recomputed
    by the script. `docs/v0-entity-state-reference.md` (rev **34** at
    drafting, `:3`) gains the clause described in obligation 12 below,
    plus a "**Revision N** applies …" paragraph in the shape of the one
    at `:437`.
12. **The entity reference's three attribute rows.** The clause to mirror
    is E-EPIC's, added by the `epics-created-at-is-bounded-and-shaped`
    landing (`docs/v0-entity-state-reference.md:440-441`): "form and range
    guards: `created_at` holds §5's one stored timestamp form,
    `2006-01-02T15:04:05Z`, judged by §7's R17 at both partitions". Its
    **form** half — and only that half, there being no range guard here —
    joins three rows this document already owns:
    **E-TASK's** attributes, where `created_at`; `updated_at` are listed
    bare (`docs/v0-entity-state-reference.md:1919`);
    **E-WORKLOG's**, where `date` is listed bare (`:1757`); and
    **E-EVENT's**, whose `at` sentence already states the global
    invariant — "it is ISO-8601 UTC generated by Go, no verb accepts a
    caller-supplied value" (`:2701-2703`) — and gains the sentence saying
    §7's R17 now **re-checks** that at both partitions, which is the
    detection half the invariant never had.
13. **`make gates` exit 0** (`Makefile:160`).

## What this change does NOT do

- **It changes no importer refusal, and adds no §10 sentence.** The only
  importer edit is the git leg's year bound ("What changes" §2), which
  **disqualifies** that leg the way an unparseable author date already
  does — the episode falls back to the explicit date or `im.moment`, the
  import still succeeds, and no code, token or message class is added or
  removed. Every other writer of the four columns already emits the
  canonical form ("Why" §2, walked path by path), so there is no corpus
  door to bound. The
  range bounds `checkBounds` applies to worklog and task dates
  (`internal/verb/import_dates.go:425`, `:557`) are unchanged and are
  orthogonal to this amendment: R17 judges **shape**, the door judges
  **range**, the division
  `epics-created-at-is-bounded-and-shaped` drew and this amendment keeps.
- **It does not add a range check to R17.** A correctly shaped far-future
  `tasks.created_at` stays green in `verify`. R17 asks whether a verb
  could have written the value, never whether the value is plausible —
  and `now()` will write a 2099 stamp in 2099.
- **It does not close the load-time hole.** R17 is not in `DBOnly`
  (`internal/rules/rules.go:29-41`) and `load` runs `DBOnly` alone
  (§8.5), so a crafted dump seating a malformed value in any of the four
  columns still **loads at exit 0** after this amendment; what changes is
  that the next `verify` — full or `--fast` — is red instead of green.
  §8.5's door is bounded to grammar and execution posture by ratified
  decision and this amendment does not re-open it.
- **It does not give any of the four columns a per-column severity or a
  full-only partition.** There is no seam for either: R17 is called whole
  and unconditionally at `internal/verify/verify.go:138`, and
  `advisoryRules` (`:35`) is keyed by rule name. An INFO-for-this-column
  variant would be a new mechanism in the verifier, and building one is
  not this amendment's subject.
- **It does not add a DDL `CHECK`** to any of the four columns
  (`internal/schema/ddl.sql:79`, `:132`, `:200`). A CHECK is a schema
  version change under §8.6.
- **It does not touch `epics.close_sweep`.** That column's predicate,
  writer and spec clause are the #210 amendment's subject entirely; this
  one adds no day-only predicate and reads none.
- **It does not change `canonTimeDefect`, `r17CanonTime`, `judge`, `run`
  or `R17`.** The predicate and the message are reused byte for byte;
  only the `textScans` table changes.
- **It does not add any of the four columns to a read verb's output.**
  `show`, `list`, `log` and `epic show` print what they print today.
- **It does not change this repository's own `verify` output.** Measured
  prediction, from the dump read: 0 non-canonical of 213/213/90/912, so
  the new bindings fire on nothing.

## Consequences accepted

1. **A tracker whose four columns are not canonical goes red on its first
   `verify` after this ships.** That is R17's stated contract for every
   clause it has (`docs/v0-spec.md:2150`: "A tracker that already carries
   such a value therefore goes **red on its first `verify` after this
   rule ships**"), and the population is trackers that took a crafted
   dump or raw SQL — **plus one reachable through a verb**: a tracker
   that ran `import` over a corpus citing a commit whose
   `GIT_AUTHOR_DATE` puts its UTC year outside `0000..9999` holds a
   non-canonical `worklog.date` written by the git leg ("Why" §2). That
   route is closed going forward by "What changes" §2's bound, but a
   value already stored is a stored value, and R17 reds it on the first
   `verify` like any other. This repository is not in either population
   (0 of 213/213/90/912, measured).
2. **`events.at` is the largest scan in the schema, and it now parses.**
   R17 gains one `time.Parse` and one `Format` on a 20-byte string per
   `events` row — 912 rows here — plus one per `tasks` row for each of
   two columns and one per `worklog` row. R17 runs in `--fast`, the
   commit-boundary partition, so the cost lands on every commit. It is
   accepted because the scan already **reads** every one of those values
   (`internal/rules/r17.go:171-201`) and the added work is arithmetic on
   a string already in memory; if it ever measures, the fix is a
   partition question and not a predicate question, and that is a
   different amendment.
3. **A red `events.at` names a row nothing can rewrite.** The append-only
   triggers (`internal/schema/ddl.sql:241-244`) refuse UPDATE and DELETE,
   so `r17Repair`'s first branch — "re-write it through its owning verb"
   — does not exist for this column, and only its second reaches: repair
   the dump and `load --force`. The message already states both branches
   and states why (`internal/rules/r17.go:14-20`, the comment naming the
   permanent-identifier case), so no new wording is needed; the
   consequence is that an operator's only route is the dump.
4. **Four more places can turn a shipped fixture red.** Named as a
   consequence rather than discovered at landing: the
   `epics-created-at-is-bounded-and-shaped` landing needed five seeds
   re-dated for one column, and this amendment binds four. Test
   obligation 8 is where that is handled, and the applier's list belongs
   in the addendum.
5. **The two epic date forms stay two forms.** After this amendment and
   the #210 one, R17 carries a timestamp predicate over five columns and
   a day-only predicate over one. That asymmetry is the schema's, not the
   rule's, and unifying it is a schema change.
6. **A stamp that is shaped but absurd — `0000-01-01T00:00:00Z` — stays
   green** in all four columns, as it does in `epics.created_at` today.
   R17 judges the writer's grammar, not the clock.

## Choices this ruling does not pin

1. **The `quote` bound on the four columns.** Drafted as
   `textrules.SlugMax`, the value the sibling `epics.created_at` carries
   (`internal/rules/r17.go:75`). Any §11.1-sanctioned bound is fine; a
   bound of zero is not, because the clip is what stops a finding from
   reproducing the flood it detects.
2. **Whether the new seed rows join `r17Seed` or are seeded per test**
   (test obligation 6). Drafted as an application-time call. Joining
   `r17Seed` is the smaller diff and makes
   `TestR17GreenOnLawfulContent` assert the seeds' canonicity for free;
   seeding per test keeps the shared fixture untouched. Either is fine
   provided the seeded rows leave every rule but R17 silent.
3. **How the new Go tests are split** — one test per column, one table
   test over the four, or one added case inside
   `TestR17DateShapePartitionAndRange`. Drafted as per-column tests for
   the reason test obligation 2 gives; an applier may use a table so long
   as a missing binding on any single column fails the run.
4. **Row ids and placement in the test design.** `TC-OBS` above 133 in
   §8.3's R17 run (`docs/v0-test-design.md:3340`) — the applier assigns
   the numbers from the next free ones, and §13's counts are recomputed
   by the script. Whether the two `tasks` columns share one row or take
   two is likewise the applier's; one row per column family is the
   drafted shape.
5. **The spec revision number and the exact position of the widened
   subject line inside R17's row.** Drafted as a widening in place, with
   the residue sentence replaced by the completeness statement; an
   applier who finds the row reads better with the clause elsewhere may
   move it, provided it stays inside R17's row and no sentence in §7 is
   left saying a date column is uncovered.
6. **The wording of the entity-reference clause in each of the three
   rows** (test obligation 12). Drafted as the **form** half of E-EPIC's
   existing sentence, adapted per column; an applier may compress the
   three into one cross-referenced sentence provided each row states the
   guard rather than pointing at another card for it.
7. **Who factors the shared year predicate, and where it lives.** The
   `0000..9999` UTC-year check is the same in `normalizeExplicit` (the
   #210 amendment's, "What changes" §1) and in `normalizeGit` (this
   one's, "What changes" §2), and this amendment applies **after** #210.
   If #210's applier has already factored the check into a shared helper
   in `internal/verb/import_dates.go`, this amendment's applier calls it;
   if #210 landed the check inline in `normalizeExplicit`, this
   amendment's applier factors it and re-points both call sites. What is
   **not** unpinned: the predicate is written once. Two copies of a
   four-digit-year bound in one file is the defect this item exists to
   forbid, whichever amendment ends up owning the helper. The two error
   paths stay distinct — `normalizeExplicit` refuses under its existing
   `date` token, `normalizeGit` returns its class-free error — so the
   shared part is the boolean, not the failure.

## Evidence anchor

All measured at drafting against commit `f1e386e`, the repository's tree
unmodified but for the #210 amendment's own uncommitted directory (`git
status --porcelain` at drafting: one `??` line, that directory). The
tracker's database was never queried with `sqlite3`; the dump was read as
text.

1. **The four columns carry no `ident` today.**
   `internal/rules/r17.go:86` and `:87` are the bare
   `{name: "created_at"}` and `{name: "updated_at"}` in the `tasks` scan;
   `:108` is the bare `{name: "date"}` in `worklog`'s; `:134` is the bare
   `{name: "at"}` in `events`'. Directly above them, `:75` is
   `{name: "created_at", quote: textrules.SlugMax, ident: canonTimeDefect}`.
2. **The predicate exists and is reusable unchanged.**
   `r17CanonTime = "2006-01-02T15:04:05Z"` (`internal/rules/r17.go:271`)
   and `canonTimeDefect` (`:281-287`), whose signature
   `func(string) (string, bool)` is exactly `textCol.ident`'s
   (`internal/rules/r17.go:36-40`). `judge` calls it only where non-nil
   (`:233-235`) and renders through `"%s: %s %q %s; %s"` (`:236-239`).
3. **This repository's own dump**, as of dump `7c65424ccf79`
   (`git hash-object .selftracked/dump.sql`), every
   `INSERT INTO {tasks,worklog,events}` statement parsed and each target
   value classified: `tasks.created_at` **213 rows, 213 canonical**;
   `tasks.updated_at` **213 / 213**; `worklog.date` **90 / 90**;
   `events.at` **912 / 912** — **0 day-only and 0 in any other shape**
   across all four.
4. **Every writer emits the canonical form.** `now()`
   (`internal/verb/pipeline.go:72-74`); tasks' creation INSERT
   (`internal/verb/tasks.go:211-213`) with `stamp := now()` at `:202` and
   the five `updated_at` updates (`:1009`, `:1280`, `:1340`, `:1377`,
   `:1778`); tasks' import INSERT binding `t.date` twice
   (`internal/verb/import_insert.go:886-888`) resolved by `resolveTasks`
   (`internal/verb/import_dates.go:535-563`) from `normalizeMaybe`
   (`:579-584`) → `normalizeExplicit` (`:293-301`, which always reformats
   to `canonTime`, `:26`) or `im.moment` (`internal/verb/import.go:251`);
   worklog's live INSERT (`internal/verb/worklog.go:72-75`) and its
   import INSERT (`internal/verb/import_insert.go:975-978`) from
   `resolveEpisode` (`internal/verb/import_dates.go:382-429`) through
   `pickDate` (`:503-511`) over `normalizeGit` (`:281-288`),
   `normalizeExplicit` and `im.moment`; and `events.at`'s single
   chokepoint `mutateInTx` (`internal/verb/pipeline.go:234-257`), `stamp
   := now()` at `:244` bound at `:247-248`, reached by every mutating
   verb including `import` through `[]Event` values that carry no date.
   The **one** exception, and the reason "What changes" §2 exists:
   `normalizeGit` (`internal/verb/import_dates.go:281-288`) formats
   `t.UTC()` with no year bound, so an author date read by `authorDate`
   (`:221-233`) from `git show -s --format=%aI` can render a year outside
   `0000..9999` and reach `worklog.date` through `pickDate`'s git-first
   priority. Go's year verb is not fixed-width there; the #210 amendment
   measured both ends,
   `openspec/changes/close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store/proposal.md:283-301`,
   and states at `:672-677` that it leaves `normalizeGit` alone.
5. **The placement is unconditional.**
   `internal/verify/verify.go:138` calls `rules.R17(ctx, db)` inside
   `stage1` with no `fast` guard, under the comment at `:135-137`;
   `rules.DBOnly` (`internal/rules/rules.go:29-41`) runs `r6, r7, r8, r9,
   r12` only; `advisoryRules` (`internal/verify/verify.go:35`) lists
   `R10`, `R11`, `R13`, `R15`, `R16` and is keyed by rule name.
6. **The DDL gives the four columns nothing.**
   `internal/schema/ddl.sql:79` (`created_at TEXT NOT NULL, updated_at
   TEXT NOT NULL`), `:132` (`date TEXT NOT NULL`), `:200` (`at TEXT NOT
   NULL, entity TEXT NOT NULL`) — no CHECK, no DEFAULT. `events` is
   additionally append-only by trigger, `:241-244`.
7. **The test fixtures have no rows in these tables.** `r17Seed`
   (`internal/verify/r17_test.go:31-37`) seeds `path_dictionary`,
   `epics`, `stories` and `artifacts` — and no `tasks`, `worklog` or
   `events` row; `craft` (`:65-87`) is a literal replacement in the
   serialized dump text, so it works for any column whose value appears
   there.
8. **Current revisions.** Spec `DRAFT, revision 3.108`
   (`docs/v0-spec.md:13`); test design `Revision 53`
   (`docs/v0-test-design.md:3`), §13 totals **1750 cases** (`:3880`),
   `TC-OBS | 133` (`:3894`), `TC-IMP | 90` (`:3895`); entity reference
   `Revision 34` (`docs/v0-entity-state-reference.md:3`).
9. **The residue sentence and its two versions.** Today's is inside
   `docs/v0-spec.md:2150`; the #210 amendment's proposed replacement is
   at
   `openspec/changes/close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store/proposal.md:425-428`
   — re-derived against that proposal's **current** text, which was
   rewritten after this document was drafted; the quoted wording is
   unchanged, its line range is not, which is why "What changes" §3
   instructs the applier to read the landed sentence rather than the
   quotation.
10. **The §6.2 clause edited by "What changes" §4** is inside
    `docs/v0-spec.md:1962`, whose `created_at` paragraph ends "A **task**
    reference does not: R10 anchors on `epics.created_at` alone, and
    `tasks.created_at` has no rule reading it."

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0.
2. `go test ./internal/... ./test/...` — exit 0, with the four new R17
   fixtures and the two `normalizeGit` year-bound tests (obligations 9
   and 10) present, and every fixture value change enumerated under test
   obligation 8 rather than made silently.
3. The new fixtures run against the **pre-amendment** tree — each
   malformed leg produces **no** R17 finding there, proving the fixtures
   discriminate the change from the defect.
4. A crafted dump seating a **day-only** `tasks.created_at`
   (`2026-01-05`), `load`ed into a scratch tracker under `$TMPDIR`:
   `load` still exit 0, and the following `verify` **red** naming R17 and
   the `created_at` column of the `tasks` row, under full `verify` **and**
   under `--fast`, with `rules.DBOnly` silent. The same repro repeated
   once per remaining column — `tasks.updated_at`, `worklog.date`,
   `events.at` — each red in both partitions and silent in `DBOnly`.
5. `python3 scripts/check-test-design.py --manifest
   test/expected-fail.txt` — exit 0, with `TC-OBS` above 133 and
   `TC-IMP` above 90.
6. `selftracked verify` on this repository's own tracker — exit 0, output
   unchanged in substance. Evidence anchor item 3 is the prediction (0
   non-canonical of 213/213/90/912); the applier records the observed
   pair, before and after.
7. `make gates` — exit 0 (`Makefile:160`).

**Ordering against #210.** This amendment applies **after** the #210
amendment
(`close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store`), by
the owner's order — and the order matters for one mechanical reason
beyond preference: **both edit the same §7 sentence**
(`docs/v0-spec.md:2150`), both edit the same region of `textScans`
(`internal/rules/r17.go:69-135` spans every entry either amendment
touches), and both put the same `0000..9999` year check into
`internal/verb/import_dates.go` — #210 in `normalizeExplicit`, this one
in `normalizeGit` ("Choices this ruling does not pin" item 7 governs
which applier factors the shared predicate). The applier of this one
therefore re-derives every `internal/rules/r17.go`,
`internal/verb/import_dates.go` and `docs/v0-spec.md` line number cited
above against the post-#210 tree before touching anything, and deletes
the residue clause as it actually landed rather than as quoted here
("What changes" §3). In **substance** the two remain independent: this
amendment touches neither `close_sweep`'s writers nor its predicate, and
the #210 amendment touches none of these four columns and no git leg.

Tracker evidence a fresh-context reviewer will look for: task **#209**
moved to its terminal status with a `status_note` naming this amendment
and the applying commit; a worklog row whose `gate` field carries the
exit-0 results of 1, 2, 5 and 7 above and whose `review` field records
the fresh-context re-run; and the spec's revision line
(`docs/v0-spec.md:13`) reading one revision higher than whatever the
#210 landing left, with the matching history entry,
`docs/v0-test-design.md`'s header one revision higher than the same
landing's with its "Revision N records …" paragraph, and
`docs/v0-entity-state-reference.md`'s header one revision higher with
its "**Revision N** applies …" paragraph.

## Application addendum (2026-08-29)

Proposal `20aa306`; applying commit `1f5d54c` — ten files, 415 insertions,
42 deletions (`git show --stat 1f5d54c`). Bookkeeping `feccdcb` (#209 DONE).
Citations below are the **landed** ones, re-derived from the committed files
at that commit.

1. **`internal/rules/r17.go`, four bindings on `textScans`.** `tasks`'
   `created_at`/`updated_at` (`:86-87`), `worklog`'s `date` (`:108`) and
   `events`' `at` (`:134`) each gain `quote: textrules.SlugMax, ident:
   canonTimeDefect` — the same predicate `epics.created_at` already
   carries, no new function. The doc comment on `ruleR17` (`:27-28`) no
   longer says "three clauses"; it now reads "every clause section 7
   lists, one spelling" — the count itself would have gone stale at the
   next amendment, so the amendment retired it rather than incrementing
   it.
2. **`internal/verb/import_dates.go`, the git leg's year bound.**
   `normalizeGit` (`:294-300`) adds `|| !yearInStoredForm(t)` to its
   existing parse-error branch — the same `unparseable git author date`
   error, the same `bounded()` clip, no new error shape. The doc comment
   above it (`:281-291`) states the disqualification explicitly: `ok=false`
   from `authorDate`, the sha appended to `unresolved`
   (`internal/verb/import_dates.go:175`) exactly as an unparseable date
   already is, feeding the pre-existing R5 warning path — this amendment
   does not touch that path and asserts nothing new about it.
3. **New/renamed tests, landed as drafted.** `TestR17TimestampFormInEveryStampColumn`
   and `TestR17StampColumnsPartitionAndRange` (`internal/verify/r17_test.go:565`,
   `:598`) drive `TC-OBS-136`–`TC-OBS-139` over a new fixture,
   `r17StampSeed` (`:82-135`) — one lawful row per newly-bound column, each
   on its own distinct anchor so a shared literal cannot mask a missing
   binding; `TestR17GreenOnTheStampSeed` (`:647`) asserts the seed's own
   rows leave R17, R4, R8 and R12 all silent. `TestNormalizeGitYearBound`
   (`internal/verb/normalize_git_test.go:44`) carries both the
   high/low-boundary refusal legs and the in-range neighbours, and
   `TestImportGitDateOutsideTheStoredYearRange`
   (`internal/verb/import_test.go:242`) is the call-site leg, asserting
   the explicit date wins with `source == srcExplicit`; all three live
   under `TC-IMP-99` (`docs/v0-test-design.md:3665`), which names both the
   unit legs and the call-site leg in one row rather than splitting them.
4. **`internal/cli/script_test.go` and `internal/verify/verify_test.go`,
   fixtures re-dated to the stored form.** `seeddb`'s scripted scenario
   (`internal/cli/script_test.go:203-204`) moves `tasks.created_at`,
   `tasks.updated_at` and `events.at` off the `'d'` placeholder onto
   `2999-01-01T00:00:00Z`, three values. `TestR12MatchingEventGreen`
   (`internal/verify/verify_test.go:576-644`) re-dates fifteen `'d'`
   literals across its seven cases' `events.at`, `tasks.created_at`/
   `updated_at` and `worklog.date` columns to the same
   `2999-01-01T00:00:00Z`; `TestPopulatedTrackerNoRed` (`:1196-1201`)
   re-dates five — two tasks' `created_at`/`updated_at` pairs and one
   `events.at` — to `2020-01-03T00:00:00Z`. Neither test's own subject
   (R12's matching-event logic; the populated-tracker no-red baseline)
   changed; each fixture merely stopped tripping the widened R17.
5. **Spec 3.110** (`docs/v0-spec.md:13`, history entry `:997-1024`). §7's
   R17 row (`docs/v0-spec.md:2212`) gains the four columns inline and
   replaces the residue clause with a completeness statement — "Every
   ungated date column is now covered … No date column in the schema is
   left outside R17's date-shape check" — and states why
   `epics.created_at` was checked first: "`epics.created_at` was checked
   first because R10's trigger (b) now anchors on it", plus a half-sentence
   on `events.at`'s permanence, "a permanence argument for `events.at` in
   particular, whose append-only triggers make a stored value final."
6. **Entity-ref rev 36** (`docs/v0-entity-state-reference.md:3`).
   Revision-36 paragraph at `:607-619`: E-TASK's field 3 gains the form
   guard on `created_at`/`updated_at`, E-WORKLOG's on `date` with a note
   on the git-leg bound, and E-EVENT's `at` sentence gains its detection
   half — the three riders each landed inline at the field, per-entity, not
   gathered as a single new paragraph.
7. **Test-design rev 55** (`docs/v0-test-design.md:3`, "As of revision 55"
   line `:3945`). **1765 cases** across **28 section prefixes**, matching
   `check-test-design`'s own count.

**Choices, disclosed, beyond the proposal's letter:**
- §7's reason clause for checking `epics.created_at` first is rephrased
  rather than left as the proposal drafted it — "`epics.created_at` was
  checked first because …" plus the `events.at` permanence half-sentence,
  both confirmed in the landed row above.
- The `normalizeGit` unit legs (high/low boundary, in-range neighbours) sit
  inside `TC-IMP-99` alongside the call-site leg rather than as a separate
  test-design row.
- The four-column fixture seeds in a new `r17StampSeed`
  (`internal/verify/r17_test.go:82-97`), distinct from `r17Seed` and
  `r17SweepSeed`; canonicity of that seed is asserted by
  `TestR17GreenOnTheStampSeed`, a row with no test-design id of its own —
  it backs `TC-OBS-136`–`139`'s shared premise rather than standing as an
  obligation.
- A disqualified git leg's sha lands in the pre-existing `unresolved` slice
  (`internal/verb/import_dates.go:175`), which feeds the pre-existing R5
  warning path; this amendment does not assert anything about that path
  and does not change it.
- `TestImportGitDateOutsideTheStoredYearRange` forges the year-9999 commit
  through git's raw `@253402315200 -0500` author-date form
  (`internal/verb/import_test.go:244-246`) because `git commit` refuses the
  ISO spelling of a year that large outright.

**Verification status.** Independently verified: `make gates` exit 0,
`check-test-design` reports `OK: 1765 cases, 28 prefixes`. The verifier's
one finding — the stale `ruleR17` doc comment counting clauses ("One rule,
three clauses, one spelling") — was reworded before the commit to name no
count at all ("every clause section 7 lists, one spelling"), matching the
landed comment (`internal/rules/r17.go:27-28`). The verifier confirmed
obligation 5's pre-amendment-red claim by reading the test rather than by
an independent revert-and-rerun: the implementer reported 28 failures with
the bindings reverted, and that count is the implementer's own report, not
a re-derived one.
