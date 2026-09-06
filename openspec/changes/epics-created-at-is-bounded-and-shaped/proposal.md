# Change: an epic's created_at is bounded at the door and shaped in the store

Target: two places in `docs/v0-spec.md`.

- **§7, the R17 rule row** (`docs/v0-spec.md:1908`), whose identifier
  clause gains a **date-shape** clause for `epics.created_at`: the column
  is judged against the one form `now()` writes, and a value not in that
  form is an R17 red naming the column.
- **§10, the "Importer obligations" bullet** (`docs/v0-spec.md:2597`),
  which gains one sentence stating that an **explicit** corpus
  `created_at` on an epic is bounded exactly as an explicit worklog or
  task date is.

Revision bump: the next free number at application time (3.97 is current
at drafting, `docs/v0-spec.md:13`; the history's last entry reads
"(rev 3.97) → this revision." at `docs/v0-spec.md:731`). Several
amendments are in flight concurrently, so the applier assigns the number
and writes the matching history entry.

Code and files at application time:

- `internal/verb/import_insert.go` — `epicCreatedAt`'s **explicit**
  branch (`internal/verb/import_insert.go:487-493`). Today it returns
  `normalizeExplicit`'s result verbatim; it gains an
  `im.checkBounds(srcExplicit, norm, label)` call on that result, the
  same call worklog dates get at `internal/verb/import_dates.go:425` and
  task dates at `:557`. The **derived** branch (`:494-503`) is **also**
  touched: its `close_sweep`-derived candidate
  (`internal/verb/import_insert.go:495-499`) runs
  `normalizeExplicit(e.CloseSweep)` with no bound today (Finding A-1),
  so it gains the same `im.checkBounds(srcExplicit, sweep, label)` call,
  with a label locating the epic and naming `close_sweep`
  (`epics[] row N (epic "SLUG") close_sweep`), before the candidate can
  win as anchor. The earliest-worklog candidate needs no new call — it
  is already bounded at `internal/verb/import_dates.go:425` before it
  reaches `epicCreatedAt`.
- `internal/verb/import_insert.go` — `insertEpics`
  (`internal/verb/import_insert.go:434-435`), whose loop is
  `for _, e := range epics` and therefore has no row index to name. It
  becomes `for i, e := range epics` and passes the position through, so
  the refusal can locate the row in the importer's existing shape
  (`epics[] row %d`, the form already used at
  `internal/verb/import_insert.go:110` and `:167`).
- `internal/rules/r17.go` — the `epics` scan's `created_at` column
  (`internal/rules/r17.go:74`), today a bare `{name: "created_at"}`,
  gains an `ident` function; the function itself is written beside
  `slugDefect`, `storyIDDefect` and `bound`
  (`internal/rules/r17.go:246-276`), in the same
  `func(string) (string, bool)` shape those three carry.
- `internal/verb/import_test.go` — the future-date refusal fixtures
  (`TestImportFutureDateRefused` `:1173`, and the bounded-message table
  whose worklog and task rows sit at `:1764-1789`) gain the epic case,
  red before and green after.
- `internal/verify/r17_test.go` — the R17 fixtures
  (`TestR17RedOnePerClause` `:115`, `TestR17GreenOnLawfulContent` `:307`,
  `TestR17GreenOnThisRepositorysOwnDump` `:326`) gain the date-shape
  clause's red fixture, built the only way R17's own state is reachable:
  a crafted dump loaded into a scratch tracker, then verified.

**The R17 tests do not live in `internal/rules`.** Measured at drafting:
`internal/rules/` holds `epics.go`, `r17.go`, `rules.go`, `stories.go`
and `stories_test.go` only — its single test file is `stories_test.go`,
and every `func Test…R17…` in the repository is in
`internal/verify/r17_test.go` (`:115`, `:199`, `:228`, `:268`, `:295`,
`:307`, `:326`). So the verification list below runs
`./internal/verify/` as well as `./internal/verb/` and
`./internal/rules/`; a run of the first two alone would exercise neither
half of this change's detection side.

Riders at application time: `docs/v0-test-design.md` (rev 41 at drafting,
`docs/v0-test-design.md:3`) gains case rows — the import bound in §9.1's
`TC-IMP` family (`docs/v0-test-design.md:3220`), the R17 clause in §8.3's
`TC-OBS` family (`:3075`), beside the R17 rows already at `:3114-3125`.
§13's counts (`docs/v0-test-design.md:3606-3607`, today
`| TC-META | 55 | TC-OBS | 126 |` and `| TC-EVENT | 49 | TC-IMP | 87 |`)
are recomputed by `scripts/check-test-design.py`, **never by hand**.
`docs/v0-entity-state-reference.md` (rev 25 at drafting, `:3`) gains the
bound in two rows it already owns: the `E-EPIC` attributes clause
(`docs/v0-entity-state-reference.md:915`), which lists `created_at` among
the epic's columns and states the two cross-field CHECKs but says nothing
about the column's form or range; and the import row "Two date bounds,
neither computing a date — **and both scoped to what the importer could
not derive**" (`:3642`), which today scopes the pair to "the **explicit
date field** and the import-time fallback" — after this amendment that
scope covers one more explicit field and the row is drift by construction
if it is not said.

**The reference carries no R17 row to amend.** Measured:
`grep -c 'R17' docs/v0-entity-state-reference.md` → **0**. The rule is
described in the spec and exercised in the test design; the reference
names it nowhere, so no R17 column list there needs the new column, and
none is invented here.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** In particular **no DDL `CHECK` is added to
`epics.created_at`** (`internal/schema/ddl.sql:47`, today
`created_at TEXT NOT NULL` with the table's only two CHECKs governing
`close_sweep`/`status_note`): the DDL block is compiled in and the loader
refuses a dump whose DDL does not match it byte for byte
(`internal/schema/ddl.sql:3-8`), so a new CHECK is a schema version
change under §8.6 (`docs/v0-spec.md:2219`, "Schema evolution — versioned
rebuild"), which is a versioned rebuild of every tracker in existence and
not a §7 amendment. **No new verb, no new flag, no change to any verb's
arity, no `--json` document changes.** **No rule moves partition** — R17
stays out of `DBOnly` (`internal/rules/rules.go`, quoted below) — and
**no rule's severity changes**: R17 is red today and red after.

Status: **drafted** · task **#203** — "epics.created_at has no shape or
range guard at load or import, and R10(b) now anchors on it: a crafted
dump or an explicit future corpus created_at silences the idle clock"
(`selftracked show '#203' --json`, run at drafting; `"status":"OPEN"`) ·
review tier **FULL** (`docs/v0-execution-plan.md:304-306`, D-EP7 —
"Mandatory for … anything touching the spec") · owner-directed
2026-08-29 (residue batch, task #203's triage route) · **not yet
applied**; the application addendum at the end is reserved and is filled
at landing.

**There is no owner ruling to quote.** #203's `note` is the generic triage
boilerplate — "Triaged on creation: residue named by an adjudicated
critic finding or an applier observation; route decided." — verbatim from
the `--json` read above, and it carries no #203-specific prose beyond the
title. What this proposal executes is the **ground the task was filed
on**, which is on record in a tracked file: "Consequences accepted" items
1 and 5 of the landed amendment
`the-idle-clock-starts-when-the-epic-does`
(`openspec/changes/the-idle-clock-starts-when-the-epic-does/proposal.md:353-365`
and `:377-386`), each ending "…is outside this ruling's scope and is
filed as a task at application", and that landing's residue-filing point
8 (`:573-590`), which names #203 as those two items. Item 1 is the import
half of this amendment, item 5 the detection half.

Every line citation in this document is a **drafting-time** one, true
against commit `1a73c41`, working tree clean but for other drafters'
concurrent directories under `openspec/changes/`; the landing will move
some of them, and the landed locations belong in the application addendum
at the end.

## Why

### The import door bounds every date it does not derive — except this one

§6.2 states what the importer does with dates it cannot get from git
(`docs/v0-spec.md:1736`): "What the importer does instead is bound what
it cannot derive: **a date later than the import moment is refused** (a
future date is provably not an event date …)". The code says the same
thing, at `internal/verb/import_dates.go:514-529`:

```go
// checkBounds applies the two honest bounds to a date the engine did NOT
// derive from git (INV-548/549): a future date fails the import; a date
// before the source file's first commit is reported and the import proceeds.
func (im *importer) checkBounds(source, date, label string) error {
	if source == srcGit {
		return nil
	}
	if date > im.moment {
		return refuse("future-date", "%s dates %s, later than the import moment %s — a future date is not an event date",
			label, date[:dayLen], im.moment[:dayLen])
	}
	...
```

`grep -n 'checkBounds(' internal/verb/import_dates.go` finds the
definition and exactly **two** call sites — `:425` for worklog dates and
`:557` for task dates. `epicCreatedAt`'s result reaches neither. Its
explicit branch is (`internal/verb/import_insert.go:487-493`):

```go
func (im *importer) epicCreatedAt(e epicRow, earliest map[string]string) (string, error) {
	if e.CreatedAt != "" {
		norm, err := normalizeExplicit(e.CreatedAt)
		if err != nil {
			return "", err
		}
		return norm, nil
	}
```

`normalizeExplicit` (`internal/verb/import_dates.go:290-301`) parses and
canonicalises; it does not bound. So an epic's `created_at` is the one
explicit, non-derived date in the corpus that the importer accepts
without asking whether it is an event date at all.

Reproduced at drafting on a throwaway tracker under `$TMPDIR`
(`mktemp -d`, `git init`, `selftracked init`, removed after the run):

```
$ selftracked import --file corpus.json --format json --legacy
imported 0 path(s), 1 epic(s), 0 story(ies), 0 task(s), 0 worklog row(s) from corpus.json
exit=0
$ grep future-epic .selftracked/dump.sql
INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES ('future-epic', 'an epic with a future created_at', 'BACKLOG', '', '', '2099-01-01T00:00:00Z');
$ selftracked verify --fast
verify --fast: 0 violation(s), 0 advisory
exit=0
```

The corpus was
`{"epics":[{"slug":"future-epic","goal":"…","created_at":"2099-01-01"}]}`.
The date is seventy-three years ahead of the import moment; the importer
took it, canonicalised it and stored it, and `verify` has nothing to say.

### The value is now load-bearing, and R17's silence is what makes it permanent

Until `the-idle-clock-starts-when-the-epic-does` landed,
`epics.created_at` was a stored fact nothing read. It is now the anchor of
R10 trigger (b): the spec's R10 row states that (b) "measures from the
**later of** the last non-correction append and the epic's `created_at`"
(`docs/v0-spec.md:1902`, the sentence beginning "The clock is anchored,
not open-ended"). A `created_at` in the year 2099 therefore makes
`MAX(last_append, created_at) < cutoff` false forever: not one silenced
window, but the trigger switched off for that epic for the life of the
tracker.

The second route to the same value needs no importer at all. R17 reads
`epics.created_at` — it is in the scan (`internal/rules/r17.go:74`) — but
as a **bare** column:

```go
{table: "epics", keys: []string{"slug"}, label: "epic %q", cols: []textCol{
	{name: "slug", quote: textrules.SlugMax, ident: slugDefect},
	{name: "goal"},
	{name: "status"},
	{name: "status_note"},
	{name: "close_sweep"},
	{name: "created_at"},
}},
```

A bare column gets R17's two unconditional checks and nothing else: UTF-8
validity and the control set (`internal/rules/r17.go:217-231`). The third
check runs only where `ident` is set (`:232-239`). No `ident` function in
the file parses a date — `slugDefect` (`:246-254`) is §4's kebab grammar
and bound, `storyIDDefect` (`:259-264`) is the `S<decimal>` ceiling, and
`bound` (`:268-276`) is a rune count.

Reproduced at drafting, same throwaway tracker, the dump hand-edited to
seat `'zzzz'` in that column:

```
$ grep future-epic .selftracked/dump.sql
INSERT INTO epics (…, created_at) VALUES ('future-epic', …, 'zzzz');
$ selftracked load --force
discarding local database: 0 task(s), 1 epic(s), 0 event(s)
loaded .selftracked/db.sqlite from .selftracked/dump.sql
exit=0
$ selftracked verify
warn R11: pre-commit hook is missing from the effective hook location .git/hooks (gate inactive on this machine)
warn R11: post-commit hook is missing from the effective hook location .git/hooks (gate inactive on this machine)
verify full: 0 violation(s), 2 advisory
exit=0
$ selftracked verify --fast
verify --fast: 0 violation(s), 0 advisory
exit=0
```

`'zzzz'` is valid UTF-8 carrying no control character, so both of R17's
unconditional checks pass it, and no `ident` looks at the column. A
**full** `verify` — the partition that runs every rule — is green on a
tracker whose anchor date is four letters. (The two R11 advisories are
the scratch tracker's unconfigured hooks, not a finding about the
column.)

That is the exact shape R17 exists for. The spec states its subject in
its own row (`docs/v0-spec.md:1908`): "**No verb can produce a finding
here** — that is the rule's subject … the state arrived through `load` or
through raw SQL." A value no verb could have written, arriving through
the one door that bypasses write time, and surviving the rule built to
catch precisely that, is a gap in R17's coverage and not a new policy.

### The form is not a matter of opinion — one function writes it

Every date any verb writes comes from one place
(`internal/verb/pipeline.go:71-75`):

```go
// now returns the one timestamp format any verb ever writes: ISO-8601
// UTC, generated by Go — no verb accepts a caller-supplied date (§5).
func now() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05Z")
}
```

and the importer normalises to the same layout — `canonTime` at
`internal/verb/import_dates.go:26` is the identical string
`"2006-01-02T15:04:05Z"`, with the comment "canonTime is the one stored
timestamp shape (matches now())". §5 states it too
(`docs/v0-spec.md:1021`): "Dates are ISO-8601 UTC generated by Go only".
So the shape check has an oracle that already exists in two copies and is
not a judgement call: RFC3339, UTC, literal `Z`, seconds precision, no
fractional part.

Measured on this repository's own tracked dump, read as text (as of dump
`34b915f4bcbd`): **6 epic rows, 0** whose `created_at` is not in that
form. The detection half costs this tracker nothing.

## What changes

### 1. The import door — the explicit branch is bounded

`epicCreatedAt`'s explicit branch (`internal/verb/import_insert.go:487-493`)
runs `checkBounds` on `normalizeExplicit`'s result before returning it,
with a label locating the epic in the importer's existing shape:

```go
if e.CreatedAt != "" {
	norm, err := normalizeExplicit(e.CreatedAt)
	if err != nil {
		return "", err
	}
	if err := im.checkBounds(srcExplicit, norm, label); err != nil {
		return "", err
	}
	return norm, nil
}
```

where `label` is `fmt.Sprintf("epics[] row %d (epic %q) created_at", i+1,
bounded(e.Slug))` — `epics[] row N` is the importer's own locator
(`internal/verb/import_insert.go:110`, `:167`), the `(epic %q)`
parenthetical is the shape `:110` already uses, and `bounded`
(`internal/verb/tasks.go:1247`) is the clip every corpus-supplied token
in a refusal goes through. The row index reaches `epicCreatedAt` because
`insertEpics`'s loop (`internal/verb/import_insert.go:435`) becomes
`for i, e := range epics`.

**No new refusal class.** The message is `checkBounds`'s own, rendered
for this label as:

```
epics[] row 1 (epic "future-epic") created_at dates 2099-01-01, later than the import moment 2026-08-29 — a future date is not an event date
```

with `{"code":"future-date"}` and exit 1 — the code worklog and task
dates already refuse under (`internal/verb/import_dates.go:522`). An
operator who has met this refusal on a worklog row meets the same words
here.

**`checkBounds` is reused whole, both clauses.** It is called with
`srcExplicit` (`internal/verb/import_dates.go:16`), so the `srcGit`
exemption at `:518` does not apply and both bounds run: the future date
refuses, and a date before the source file's first commit is **reported,
not refused** (`:526-528`, the INV-549 warning). Writing a future-only
variant was considered and rejected: it would make the epic the one
explicit corpus date whose lower bound is silent, and the lower bound
here is a `warnf`, not a refusal, so reusing it costs an operator a
report line and never a failed import. The alternative is named as an
unpinned choice below rather than settled by silence.

**The derived branch is also bounded — on its `close_sweep` candidate**
(`internal/verb/import_insert.go:494-503`). Its anchor is the minimum of
the epic's earliest imported worklog date and, for a CLOSED epic, its
`close_sweep`; failing both, `im.moment`. Two of the three inputs are
already safe: the worklog dates it minimises over are each bounded at
`internal/verb/import_dates.go:425` before they reach it, and `im.moment`
is the import moment itself. The third is not: `close_sweep` reaches the
branch through a bare `normalizeExplicit(e.CloseSweep)`
(`internal/verb/import_insert.go:495-499`) with no `checkBounds` call, so
a CLOSED epic with no worklog rows and a corpus `close_sweep` later than
the import moment stores that future date as `created_at` — the same
defect this amendment closes for the explicit field, reached through the
one candidate this draft had called already-bounded. The branch gains
`im.checkBounds(srcExplicit, sweep, label)` on the normalised
`close_sweep` value before it can win as anchor, with a label locating
the epic and naming the field (`epics[] row N (epic "SLUG")
close_sweep`), mirroring §1's own explicit-branch call. Bounding the
worklog-derived candidate again would add a second check on a value
already checked; bounding the `close_sweep`-derived candidate is not
that — it is the first check that value has ever had.

### 2. §10 — the importer's obligations state the bound

§10's "Importer obligations" bullet (`docs/v0-spec.md:2597`) enumerates
what the importer must do. One sentence joins it:

> **An explicit `created_at` on an epic is bounded like every other date
> the importer did not derive** (amendment
> `epics-created-at-is-bounded-and-shaped`): a value later than the
> import moment is refused `future-date` — the §6.2 bound, applied to the
> one explicit corpus date that had escaped it — and a value earlier than
> the source file's first commit is reported and the import proceeds, the
> same two-clause treatment a worklog or task date gets. The derived
> `created_at` is not re-checked: it is the minimum over dates already
> bounded, or the import moment itself. The bound is at the door and not
> in a `verify` rule because a date the importer wrote is a date a verb
> wrote, and R17's subject is values no verb could have written.

### 3. §7 — R17's row gains the date-shape clause

R17's row (`docs/v0-spec.md:1908`) today states its identifier clause as
"…and every identifier matches §4's grammar **and** its bound: the epic
slug's kebab shape and 64-rune bound, the story id's `S<decimal>` inside
the int64 ceiling, the artifact class/scope/relpath and the
path-dictionary root inside theirs." One clause joins it, in the same
enumeration:

> — **and `epics.created_at` is in the one stored timestamp form**
> (amendment `epics-created-at-is-bounded-and-shaped`): the form `now()`
> writes and the importer normalises to, `2006-01-02T15:04:05Z` — RFC3339
> in UTC, a literal `Z`, seconds precision, no fractional part
> (`internal/verb/pipeline.go`'s `now`, §5). A value not in that form is
> **red**, the finding naming the column in R17's existing message shape.
> The column is checked because R10's trigger (b) now anchors on it
> (amendment `the-idle-clock-starts-when-the-epic-does`): a value no verb
> could have written silences that trigger for the epic's whole life, and
> the check is a **shape** check and not a range check — R17 asks whether
> a verb could have written the value, not whether the value is
> plausible. **R17's placement is unchanged**: still red, still in full
> `verify` and in `--fast`, still **not** in `DBOnly`, so `load` accepts
> such a dump and the next `verify` — either partition — is what reports
> it. §8.5's door stays bounded to grammar and execution posture by
> ratified decision; a clause that entered `DBOnly` to catch this would
> re-open that decision, and a load-time rejection is not what this
> amendment asks for.

The `DBOnly` boundary that clause restates is the code's own
(`internal/rules/rules.go:24-28`, the `DBOnly` doc comment: "DBOnly runs the
pure-SQL Stage-1 subset `load` depends on: R6, R7, R8, R9, R12 … R4 is
deliberately NOT here"), and R17's own doc comment states the
consequence (`internal/rules/r17.go:152-154`): "Its placement is R4's
exactly: red, in full `verify` and in `--fast`, and NOT in DBOnly —
`load` runs DBOnly alone (§8.5), whose door is bounded to grammar and
execution posture by ratified decision." **This amendment does not touch
that.** What it changes is what R17 sees, not where R17 runs.

### 4. The rule — one `ident` on one column

`internal/rules/r17.go:74` becomes
`{name: "created_at", quote: <the column's quote bound>, ident: canonTimeDefect}`,
and the checker is written beside the other three
(`internal/rules/r17.go:246-276`):

```go
// canonTimeDefect is §5's stored timestamp form — the one shape now()
// writes and the importer normalises to. Parse-and-reformat, not a
// regexp: the round trip is what rejects a value time.Parse tolerates
// but no verb writes.
func canonTimeDefect(s string) (string, bool) {
	t, err := time.Parse(r17CanonTime, s)
	if err != nil || t.Format(r17CanonTime) != s {
		return "is not §5's stored timestamp form `" + r17CanonTime + "`", true
	}
	return "", false
}
```

The finding then renders through `judge`'s existing `ident` branch
(`internal/rules/r17.go:235-239`, `"%s: %s %q %s; %s"`) as:

```
epic "future-epic": created_at "zzzz" is not §5's stored timestamp form `2006-01-02T15:04:05Z`; no verb wrote this value — it arrived through `load` or raw SQL; repair it at the source: …
```

— R17's existing shape, carrying `r17Repair` (`internal/rules/r17.go:17-19`)
like every other finding of the rule, and quoting the value through
`textrules.Quote` at the column's bound like every other `ident` finding.

**Why the round trip and not `time.Parse` alone.** Measured at drafting
on a scratch module outside the repository (`go1.26.4`), against the
layout `"2006-01-02T15:04:05Z"`:

```
"2026-08-29T09:33:42Z"          parses=true
"zzzz"                          parses=false
"2026-08-29"                    parses=false
"2026-08-29T09:33:42+02:00"     parses=false
"2026-08-29T09:33:42.5Z"        parses=true      <-- the leak
"2026-13-01T00:00:00Z"          parses=false
"2026-08-29t09:33:42z"          parses=false
```

Go's seconds element accepts a fractional part the layout does not
contain, so `time.Parse` alone admits `…42.5Z` — a form `now()` never
writes and `canonTime` never produces. With the reformat comparison the
same corpus reads:

```
"2026-08-29T09:33:42Z"          canonical=true
"2099-01-01T00:00:00Z"          canonical=true
"1970-01-01T00:00:00Z"          canonical=true
"0000-01-01T00:00:00Z"          canonical=true
"zzzz" "" "2026-08-29"          canonical=false
"2026-08-29T09:33:42+02:00"     canonical=false
"2026-08-29T09:33:42.5Z"        canonical=false
"2026-13-01T00:00:00Z"          canonical=false
"2026-02-30T00:00:00Z"          canonical=false
"2026-08-29t09:33:42z"          canonical=false
" 2026-08-29T09:33:42Z"         canonical=false
"12026-08-29T09:33:42Z"         canonical=false
"2026-08-29T24:00:00Z"          canonical=false
```

The predicate is exactly "a string `now()` could have produced": the
calendar and clock ranges come from `time.Parse`, the byte-level form
from the reformat. `2099-01-01T00:00:00Z` is `canonical=true` — that is
the import door's business, not R17's, and §5's two halves are named
separately for that reason.

`r17CanonTime` is a package constant in `internal/rules`, spelled once,
with a comment naming `internal/verb/pipeline.go`'s `now` as the writer
it mirrors. It is a third copy of a string that already exists twice
(`internal/verb/pipeline.go:74` and `internal/verb/import_dates.go:26`),
which is a real cost and is named as an unpinned choice below rather than
hidden: hoisting the layout into a package both `verb` and `rules`
already import would remove it.

### 4a. The `quote` bound on the column

`textCol.quote` is "how far a finding about this column may quote it"
(`internal/rules/r17.go:30-35`), and `textrules.Quote(v, 0)` is what a
bare column gets today. The column takes an explicit bound so a forged
`created_at` of four thousand runes is clipped in the finding the way a
forged slug is — `textrules.SlugMax` is the identifier bound §11.1 names
and is the value the neighbouring identifier columns use. Which constant
is used is an unpinned choice; that the column carries **some** bound is
not, because the clip is what stops a finding from reproducing the flood
it detects (`docs/v0-spec.md:1908`, the row's own last clause).

### 5. The revision-history entry

One entry in the spec's history, in the form the last entries carry
(`docs/v0-spec.md:731` is the closing line of the current one), stating:
`epics.created_at` became R10(b)'s anchor and had no guard at either
door — the importer took an explicit corpus value verbatim after
normalisation, and R17 read the column without judging its form, so a
future corpus date or a forged dump silenced the trigger for the epic's
life. The explicit branch is now bounded at import like every other
non-derived date, and R17 judges the column against the one stored
timestamp form. No rule moves partition, no severity changes, no new
refusal class, no schema change, no new verb, no new flag, no `--json`
document changes.

## Test obligations

1. **The import fixture is red before and green after.** A corpus whose
   epic carries `created_at` one second after the import moment must be
   refused `future-date`, and the same fixture run against the
   **pre-amendment** importer must pass the import — otherwise the row
   proves nothing. The drafting-time evidence that it passes today is the
   repro in "Why" (Evidence anchor item 1).
2. **The accepting half is asserted too.** A corpus whose epic carries
   `created_at` **equal to** the import moment must import at exit 0 —
   the boundary `TC-IMP-17` already asserts for the explicit date field
   (`docs/v0-test-design.md:3255`, "explicit date field exactly equal to
   the import moment → import → accepted, exit 0"). A bound tested only
   on its refusing side is indistinguishable from a bound that refuses
   everything.
3. **The refusal message locates the epic.** Asserted on the message, not
   only on the code: it must carry `epics[] row 1` and the bounded slug,
   the way the worklog and task rows of the bounded-message table already
   assert their locators (`internal/verb/import_test.go:1764-1789`, e.g.
   `want: []string{"worklog " + cut(slug) + "/" + cut(storyID) + " dates
   " + futureDay}`).
4. **The derived branch's worklog-anchored path is unmoved.** An import
   that supplies no explicit `created_at` and whose epic has an earliest
   worklog date must produce that same value before and after; an import
   whose epic has neither worklog nor `close_sweep` must still get
   `im.moment`. This is the direct check that the new call did not become
   a second bound on values already bounded.
5. **The `close_sweep`-derived path is refused when `close_sweep` is a
   future date.** A corpus with a CLOSED epic, no worklog rows, and a
   `close_sweep` later than the import moment must be refused
   `future-date`, the message locating the epic and naming
   `close_sweep` — and the same fixture run against the
   **pre-amendment** importer must pass the import (Finding A-1). The
   control: the same corpus with `close_sweep` in the past must import
   at exit 0 and produce that `close_sweep` value as `created_at`, as
   before.
6. **The R17 fixture is red, in both partitions.** A crafted dump seating
   a non-canonical `created_at`, loaded into a scratch tracker and then
   verified, must be R17-red under full `verify` **and** under `--fast`,
   the assertion `TestR17PartitionMembership`
   (`internal/verify/r17_test.go:268`) already makes for the other
   clauses. The finding must name the column and carry the repair clause.
7. **`rules.DBOnly` still returns no R17 finding.** Asserted directly,
   not inferred — the assertion `TC-OBS-103` already states
   (`docs/v0-test-design.md:3123`) and `TestR17PartitionMembership`
   already runs. The new clause must not change it: `load` accepting the
   crafted dump is the behaviour, not a defect.
8. **Green stays green on lawful content and on this repository's own
   dump.** `TestR17GreenOnLawfulContent`
   (`internal/verify/r17_test.go:307`) and
   `TestR17GreenOnThisRepositorysOwnDump` (`:326`, which reads
   `.selftracked/dump.sql`, builds it elsewhere and asserts R17 has
   nothing to say) must pass **unchanged, with no fixture re-dated**.
   Measured prediction: they do — 0 of the 6 epic rows in the tracked
   dump carry a non-canonical `created_at` (Evidence anchor item 4).
9. **The new test-design rows and the recomputed counts.**
   `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   exit 0, with `TC-IMP` above 87 and `TC-OBS` above 126
   (`docs/v0-test-design.md:3606-3607`).
10. **`make gates` exit 0** on the applying tree (`Makefile:155`).

## What this change does NOT do

- **It does not add a range check to R17.** A `created_at` in 2099 that
  is correctly *shaped* stays green in `verify`; only the import door
  refuses it. R17's subject is stated in its own row — a value no verb
  could have written — and `now()` will write a 2099 stamp in 2099. A
  verify-time future bound is a different rule with a different subject
  (a clock, not a grammar), and inventing it inside R17 would make the
  rule's own sentence false.
- **It does not close the load-time hole, and says so plainly.** R17 is
  **not** in `DBOnly` (`internal/rules/rules.go:24-28`;
  `internal/rules/r17.go:152-154`), and `load` runs `DBOnly` alone
  (§8.5). A crafted dump with a forged `created_at` therefore still
  **loads at exit 0** after this amendment, exactly as the repro above
  shows it does today; what changes is that the next `verify` — full or
  `--fast` — is red instead of green. That is the ratified architecture
  (§8.5's door is bounded to grammar and execution posture) and this
  amendment does not re-open it. Consequences accepted item 5 of
  `the-idle-clock-starts-when-the-epic-does` asked for a *detection*
  gap to be closed; this closes it at the place the project's own
  decisions put detection.
- **It does not add a DDL `CHECK`.** `internal/schema/ddl.sql` is
  compiled in and matched byte for byte by the loader
  (`internal/schema/ddl.sql:3-8`); a CHECK is a schema version change and
  travels §8.6's versioned rebuild (`docs/v0-spec.md:2219`), not a §7
  amendment.
- **It does not touch the other five ungated date columns.**
  `epics.close_sweep`, `tasks.created_at`, `tasks.updated_at`,
  `worklog.date` and `events.at` are bare `textCol` entries today
  (`internal/rules/r17.go:73`, `:85`, `:86`, `:107` and `:133`)
  and stay bare. The measured reason is in "Forks for the owner" below,
  and it is not a matter of taste: `epics.close_sweep` does not hold this
  form at all.
- **It does not change R10.** Neither trigger, neither message, neither
  partition. R10 reads `created_at`; this amendment changes what can get
  into `created_at` and what `verify` says about what is in it.
- **It does not add `created_at` to any read verb's output.** `epic show`
  still prints slug, status and goal — confirmed at drafting on the
  throwaway tracker, `epic:future-epic [BACKLOG] an epic with a future
  created_at`, whose stored `created_at` was `'zzzz'` at the time. That
  is task **#204**'s subject and travels its own amendment; folding it in
  here would put a read-surface change inside a rules-and-door change.
- **It does not change this repository's own `verify` output.** Measured
  prediction, from the dump read: no epic row here carries a
  non-canonical `created_at`, so the new clause fires on nothing.
- **It does not touch `normalizeExplicit`.** The parse-or-refuse
  behaviour at `internal/verb/import_dates.go:290-301` is unchanged; the
  bound is applied to its result, which is the shape worklog and task
  dates already use.

## Consequences accepted

1. **A tracker whose `epics.created_at` is not canonical goes red on its
   first `verify` after this ships.** That is R17's stated contract for
   every clause it has (`docs/v0-spec.md:1908`: "A tracker that already
   carries such a value therefore goes **red on its first `verify` after
   this rule ships**"), and the value is unreachable through any verb, so
   the population is trackers that took a crafted dump or raw SQL. This
   repository is not in it (0 of 6, measured).
2. **The layout string exists in a third copy.**
   `internal/verb/pipeline.go:74`, `internal/verb/import_dates.go:26`,
   and now `internal/rules`. Three copies of a format that can silently
   diverge is a real cost; it is accepted for this amendment because
   hoisting it is a refactor across three packages and is named as an
   unpinned choice, not smuggled in.
3. **A corpus that legitimately records an epic older than the source
   file gets a report line it did not get before.** `checkBounds`'s lower
   clause is a `warnf` (`internal/verb/import_dates.go:526-528`), so the
   import proceeds; the operator sees one more INV-549 line per such
   epic. The alternative — a future-only variant — is stated as an
   unpinned choice.
4. **The importer's refusal is now reachable before any worklog row is
   read.** `insertEpics` runs over the epics section, so a corpus whose
   epic carries a future `created_at` is refused with nothing written —
   the whole batch rejected, which is the importer's existing posture for
   a date-bound refusal and not a new one.
5. **R17 gains one `time.Parse` per epic row.** The scan already reads
   the column (`internal/rules/r17.go:74`); the added work is one parse
   and one format on a 20-byte string per epic. R17 is in `--fast`, the
   commit-boundary partition, and epics are the smallest table in the
   schema — 6 rows in this tracker.
6. **A `created_at` that is shaped but absurd — `0000-01-01T00:00:00Z` —
   stays green.** Measured `canonical=true` above. It is a value `now()`
   could not plausibly have produced but *could* have written, and R17
   judges the writer's grammar, not the clock. An epic anchored there is
   idle by R10(b) immediately, which is the safe direction: it speaks
   rather than falls silent.

## Choices this ruling does not pin

1. **Whether `checkBounds` is reused whole or a future-only variant is
   written.** Drafted as reuse, both clauses, for the reason in "What
   changes" §1: the lower clause reports and never refuses, and a
   future-only variant would make an epic's explicit date the one the
   INV-549 report is silent about. An applier who finds the report noisy
   on real corpora may split it, provided the future half is unchanged
   and the split is stated where §10 states the bound.
2. **The exact label string.** Drafted as
   `epics[] row N (epic "SLUG") created_at`, assembled from the
   importer's own two locators (`internal/verb/import_insert.go:110`,
   `:167`). An applier may drop the trailing `created_at` if the message
   reads better without it — but not the row number, which is what makes
   a multi-epic corpus's refusal actionable.
3. **The checker's name and where the layout constant lives.** Drafted as
   `canonTimeDefect` plus a package constant in `internal/rules`, mirroring
   `slugDefect`/`storyIDDefect`. Hoisting the layout into a shared package
   both `internal/verb` and `internal/rules` import — removing consequence
   2 — is a legitimate application-time call; a **fourth** independent
   spelling of the string is not.
4. **The `quote` bound on the column** (§4a). Drafted as the identifier
   bound the neighbouring columns use; any §11.1-sanctioned bound is
   fine, a bound of zero is not.
5. **Row ids and placement in the test design.** `TC-IMP` above 87 in
   §9.1's reader family, `TC-OBS` above 126 in §8.3's R17 run — the
   applier assigns the numbers from the next free ones at application
   time, and §13's counts are recomputed by the script, never by hand.
6. **The spec revision number and the position of the new §7 clause
   inside R17's row.** Drafted at the end of the identifier enumeration,
   before the "The rule **fetches raw values in SQL and judges them in
   Go**" sentence; an applier who finds the row reads better with it
   elsewhere may move it, provided it stays inside R17's row.

## Forks for the owner

**Extend the same shape check to all six ungated date columns, or to
`epics.created_at` alone?** This draft takes the second — the task's
literal scope (`#203`'s title names `epics.created_at`). The first was
measured before being set aside, and the measurement decides it:

- The six columns without any date-shape check today, from reading
  `internal/rules/r17.go`'s `textScans`: `epics.created_at` (`:74`),
  `epics.close_sweep` (`:73`), `tasks.created_at` (`:85`),
  `tasks.updated_at` (`:86`), `worklog.date` (`:107`) and `events.at`
  (`:133`). Mechanically the wide branch is small: one
  function, six bindings.
- **It cannot be one function.** Measured on this repository's own
  tracked dump (as of dump `34b915f4bcbd`), against the canonical form
  `2006-01-02T15:04:05Z`: `epics.created_at` 0 non-canonical of 6 rows;
  `tasks.created_at` 0 of 207; `tasks.updated_at` 0 of 207;
  `worklog.date` 0 of 90; `events.at` 0 of 886; and **`epics.close_sweep`
  6 non-canonical of 6** — every one a **day-only** value
  (`2026-07-26`, `2026-08-11`, `2026-07-25`, `2026-08-10`, …). That is
  not corruption: `epic close` writes it that way, at
  `internal/verb/epics.go:466-469` — `today := time.Now().UTC().Format("2006-01-02")`
  then `UPDATE epics SET status = 'CLOSED', close_sweep = ?`. So
  `close_sweep`'s canonical form is a **different** form, and one shared
  `ident` across the six would go red on every CLOSED epic in this
  repository on the first `verify` after landing — and would break
  `TestR17GreenOnThisRepositorysOwnDump`
  (`internal/verify/r17_test.go:326`) in the same run.
- The wide branch is therefore two predicates, not one: a timestamp form
  for five columns and a day-only form for `close_sweep`, plus the
  question of whether an empty `close_sweep` is exempt (the DDL's CHECK
  makes it empty for every non-CLOSED epic,
  `internal/schema/ddl.sql:48`, so an unconditional check would red
  every BACKLOG epic in existence). That is a bigger amendment with its
  own measurement and its own fixtures, not a rider on this one.
- The narrow branch leaves the other five ungated at the R17 detection
  door — `close_sweep` still carries no `ident` and no date-shape check
  in `verify` after this amendment. Two routes to a poisoned derived
  `created_at` through `close_sweep` were considered, and they are not
  the same route. The **plain-import** route — a well-formed but future
  `close_sweep` in an ordinary corpus, no crafted dump required — is
  **closed by this amendment**: "What changes" §1 now runs
  `checkBounds` on the `close_sweep`-derived candidate before it can win
  as anchor (Finding A-1). The **crafted-dump** route stays open as
  residue: a *malformed* `close_sweep` seated by a crafted dump or raw
  SQL (not import) bypasses `checkBounds` entirely — it never goes
  through the importer — and R17 does not judge `close_sweep`'s shape,
  so such a value loads and verifies clean; only a subsequent re-import
  would re-derive `created_at` from it, at which point the import-time
  bound now catches the result but the `close_sweep` column itself is
  still unwatched by `verify`. That residue route is the same
  R17-coverage gap the wide-branch discussion above declines to close
  here.

**Recommendation: the narrow branch, and a separate task for the family.**
The wide branch is not "one function, six bindings" — the measurement
above says it is two predicates, an exemption rule, and a landing that
turns this repository's own tracker red. #203 names one column; the other
five deserve their own amendment with `close_sweep`'s two forms settled
first.

## Evidence anchor

All measured at drafting against commit `1a73c41`, the repository's tree
unmodified (this proposal's own directory is the only thing it adds).

1. **The import door takes a future explicit `created_at`** — throwaway
   tracker under `$TMPDIR` (`mktemp -d`, `git init`, `selftracked init`,
   removed after the run), corpus
   `{"epics":[{"slug":"future-epic","goal":"…","created_at":"2099-01-01"}]}`:

   ```
   $ selftracked import --file corpus.json --format json --legacy
   imported 0 path(s), 1 epic(s), 0 story(ies), 0 task(s), 0 worklog row(s) from corpus.json
   exit=0
   $ grep future-epic .selftracked/dump.sql
   INSERT INTO epics (…) VALUES ('future-epic', …, '2099-01-01T00:00:00Z');
   $ selftracked verify --fast
   verify --fast: 0 violation(s), 0 advisory
   exit=0
   ```

2. **A forged `created_at` loads clean and full `verify` is green** —
   same tracker, the dump's `created_at` hand-edited to `'zzzz'`:

   ```
   $ selftracked load --force
   discarding local database: 0 task(s), 1 epic(s), 0 event(s)
   loaded .selftracked/db.sqlite from .selftracked/dump.sql
   exit=0
   $ selftracked verify
   warn R11: pre-commit hook is missing from the effective hook location .git/hooks (gate inactive on this machine)
   warn R11: post-commit hook is missing from the effective hook location .git/hooks (gate inactive on this machine)
   verify full: 0 violation(s), 2 advisory
   exit=0
   $ selftracked epic show future-epic
   epic:future-epic [BACKLOG] an epic with a future created_at
   ```

   A plain `load` into the same tracker refuses `exists` (the local
   database is present) — the `--force` above is what seats the forged
   value; R17's own fixtures reach the state by a plain `load` into a
   scratch instance (`internal/verify/r17_test.go:295`), which is the
   shape the new fixture follows.

3. **The predicate's behaviour**, on a scratch Go module outside the
   repository (`go1.26.4`), quoted in "What changes" §4: `time.Parse`
   alone admits `2026-08-29T09:33:42.5Z`; parse-plus-reformat admits
   exactly the forms `now()` can produce, and rejects the day-only,
   offset, lowercase, leading-space, out-of-range-month, impossible-day,
   five-digit-year and hour-24 forms.

4. **This repository's own dump**, read as text (never `sqlite3` on the
   database), as of dump `34b915f4bcbd`: 6 `epics` rows, 207 `tasks`, 90
   `worklog`, 886 `events`; **0** non-canonical values in
   `epics.created_at`, `tasks.created_at`, `tasks.updated_at`,
   `worklog.date` and `events.at`; **6** in `epics.close_sweep`, each a
   day-only stamp written by `epic close`
   (`internal/verb/epics.go:466-469`).

5. **`internal/rules` holds no R17 test.** Its files are `epics.go`,
   `r17.go`, `rules.go`, `stories.go`, `stories_test.go`; every
   `func Test…R17…` in the repository is in `internal/verify/r17_test.go`.

6. **The reference names R17 nowhere.**
   `grep -c 'R17' docs/v0-entity-state-reference.md` → 0.

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0.
2. `go test ./internal/verb/ ./internal/rules/ ./internal/verify/` —
   exit 0, with the new import fixtures and the new R17 fixture present
   and **no existing fixture re-dated or re-shaped**. `./internal/verify/`
   is in the list for the reason measured above: the R17 tests live
   there, and a run without it exercises none of the detection half.
3. The two new fixtures run against the **pre-amendment** tree — exit
   **non-zero** each (test obligations 1 and 5), proving they
   discriminate the change from the defect.
4. The two repros of the Evidence anchor, re-run on a throwaway tracker
   under `$TMPDIR` against the applied tree:
   - the future-`created_at` corpus → `import` refused,
     `{"code":"future-date"}`, exit 1, the message naming
     `epics[] row 1` and the epic;
   - the forged-dump tracker → `load --force` still exit 0, and the
     following `verify` **red** naming R17 and the `created_at` column,
     under full `verify` **and** under `--fast`.
5. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, `TC-IMP` above 87 and `TC-OBS` above 126.
6. `selftracked verify` on this repository's own tracker — exit 0, output
   unchanged in substance from before the amendment. Evidence anchor item
   4 is the prediction (no non-canonical `created_at` in the live dump);
   the applier records the observed pair, before and after.
7. `make gates` — exit 0.

Tracker evidence a fresh-context reviewer will look for: task **#203**
moved to its terminal status with a `status_note` naming this amendment
and the applying commit; a worklog row whose `gate` field carries the
exit-0 results of 1, 2, 5 and 7 above and whose `review` field records
the fresh-context re-run; and the spec's revision line
(`docs/v0-spec.md:13`) reading one revision higher than 3.97 with the
matching history entry, `docs/v0-test-design.md`'s header one revision
higher than 41 with its "Revision N records …" paragraph, and
`docs/v0-entity-state-reference.md`'s header one revision higher than 25
with its "**Revision N** applies …" paragraph.

## Application addendum (2026-08-29)

Proposal `0f0bd35`; applying commit `3d2c7a9` — nine files, 382 insertions,
40 deletions (`git show --stat 3d2c7a9`). Citations below are the **landed**
ones, re-derived from the committed files at that commit.

1. **`internal/verb/import_insert.go`, both branches bounded.**
   `epicCreatedAt`'s explicit branch (`:493-502`) runs `checkBounds` on
   `normalizeExplicit`'s result before returning it. The derived branch's
   `close_sweep` candidate is now resolved through a new helper,
   `sweepAnchor` (`:516-542`), which bounds the parseable candidate with
   `checkBounds` (`:534`) before it can win as anchor; an unparseable
   `close_sweep` still silently disqualifies the candidate, unchanged —
   `//nolint:nilerr` marks it deliberate (`:531-533`). `where` is built once,
   `fmt.Sprintf("epics[] row %d (epic %q)", i+1, bounded(e.Slug))` (`:494`).
2. **`internal/rules/r17.go`, the date-shape check.** `:75` is now
   `{name: "created_at", quote: textrules.SlugMax, ident: canonTimeDefect}`.
   `r17CanonTime = "2006-01-02T15:04:05Z"` (`:271`) and `canonTimeDefect`
   (`:281-287`) do the parse-and-reformat round trip, beside the existing
   `ident` functions.
3. **New tests, landed as drafted.** `TestImportFutureEpicCreatedAtRefused`
   (`internal/verb/import_test.go:1190`), `TestImportFutureEpicCloseSweepRefused`
   (`:1210`), `TestEpicCreatedAtDerivation` (`:1226`);
   `TestR17DateShapePartitionAndRange`
   (`internal/verify/r17_test.go:326`), exercising the R17 table cases (five
   legs: no-form, fractional-second, offset, lowercase, day-only) and the
   partition/range assertions (full and `--fast` red, `DBOnly` silent, a
   far-future correctly-shaped stamp green).
4. **Two fixture repairs, both the `'d'` → canonical-stamp substitution
   forced by the new clause, behaviour-preserving.**
   `internal/verify/verify_test.go` — four `epics.created_at` seeds in
   `TestDBRulesRoutedToRed` (`:500`, `:509`, `:518`, `:527`) changed from
   `'d'` to `'2999-01-01T00:00:00Z'`; `internal/cli/script_test.go` — one
   seed (`:194`) changed the same way, with a new comment explaining why the
   placeholder would have made every scenario R17-red under the new clause.
5. **Spec 3.101** (`docs/v0-spec.md:13`, history entry `:815`). §7 R17's row
   (`:1992`) carries the date-shape clause inline; §10's importer-obligations
   bullet gains the bounded-`created_at`/`close_sweep` sentence (`:2745-2746`).
6. **Entity-ref rev 27** (`docs/v0-entity-state-reference.md:3`). Revision-27
   paragraph at `:438-452`: E-EPIC's field 3 gains the column's form and
   range guards; the import row "Two date bounds…" (`:3692`) widens its
   scope in place to cover the epic's explicit `created_at` and the
   `close_sweep` the derived branch may anchor on, each refusal locating the
   corpus row.
7. **Test-design rev 45** (`docs/v0-test-design.md:3`). Five rows added, none
   rewritten: `TC-IMP-88`..`90` (`:3400-3402`, door), `TC-OBS-129`..`130`
   (`:3196-3197`, store). §13: **1721 cases** (`:3669`), `TC-IMP` row **90**
   and `TC-OBS` row **130** (`:3683-3684`).

**Choices, disclosed:** `checkBounds` reused whole, both clauses, not a
future-only variant — the unparseable-`close_sweep` swallow is pre-existing
behaviour and stays, marked `//nolint:nilerr`; `quote: textrules.SlugMax` on
the column (choice 4 of the drafted list); the history-entry label follows
the convention of the entries above and beside it.

**Residue → owner fork, open:** the other five ungated date columns
(`epics.close_sweep`, `tasks.created_at`, `tasks.updated_at`, `worklog.date`,
`events.at`) are untouched — `close_sweep` is day-only on every CLOSED epic
in this tracker, so a shared `ident` would go red on landing; no range check
was added to R17 — import bounds the range, R17 the shape, unchanged from
the draft's own division.

**Verification status.** Independently verified, including a fractional-second
round-trip case (`…42.5Z` rejected by the reformat, admitted by `time.Parse`
alone). This repository's own six live `epics.created_at` values are
canonical (0 non-canonical of 6). `make gates` exit 0.
