# Change: close_sweep is canonicalized at the import door and shaped in the store

Target: two places in `docs/v0-spec.md`.

- **§7, the R17 rule row** (`docs/v0-spec.md:2150`), whose date-shape
  clause today covers `epics.created_at` alone and names
  `epics.close_sweep` among the "other five ungated date columns …
  deliberately **not** covered". `close_sweep` leaves that list and gains
  its own **day-only** predicate; the sentence is rewritten to name the
  remaining **four** columns.
- **§10, the "Importer obligations" bullet** (`docs/v0-spec.md:2857`),
  which today says nothing at all about the shape a corpus `close_sweep`
  may carry (`grep -n "close_sweep" docs/v0-spec.md` returns `:788`,
  `:794`, `:799`, `:1333`, `:1335`, `:1657`, `:1658`, `:1660`, `:2035`,
  `:2150`, `:2928` and `:2932` — the amendment history, the DDL, the
  trigger, the close transaction, R17's row and the derived-anchor prose;
  **not one of them states a format rule for the corpus field**). It
  gains one sentence stating the field's accepted shapes, what is stored,
  and what is refused.

Revision bump: the next free number at application time (**3.108** is
current at drafting, `docs/v0-spec.md:13`). Several amendments are in
flight concurrently, so the applier assigns the number and writes the
matching history entry — "revision next" throughout this document.

Code and files at application time:

- `internal/verb/import_insert.go` — `insertEpics`
  (`:463-497`), whose INSERT at `:487-490` writes `e.CloseSweep`, the
  **raw corpus field**, unnormalized and unchecked. It gains the single
  parse site: the corpus value is resolved once at the top of the loop
  body, before `epicCreatedAt` is called, and the INSERT binds the
  canonicalized day-only form instead of the raw field.
- `internal/verb/import_insert.go` — `epicCreatedAt` (`:526-547`), which
  reaches `sweepAnchor` only on its second branch: with an explicit
  corpus `created_at` it returns `normalizeExplicit`'s result at `:536`
  and `sweepAnchor` (`:539`) is never called. It takes the resolved
  anchor candidate from `insertEpics` and passes it down; its
  explicit-`created_at` branch is otherwise unchanged.
- `internal/verb/import_insert.go` — `sweepAnchor` (`:556-574`), today
  the only place a corpus `close_sweep` is parsed at all, and whose
  result is discarded rather than stored. It **stops parsing**: it
  receives the already-resolved candidate and only chooses between it
  and the worklog `earliest`. Its `//nolint:nilerr` swallow branch
  (`:561-566`) is retired, unreachable once the resolver refuses first.
- `internal/verb/import_dates.go` — `normalizeExplicit` (`:293-301`),
  the corpus explicit-date helper the resolver calls. It gains one
  guard: a parse whose UTC year falls outside `0000..9999` is refused
  under the token it already carries (`date`, `:300`). `normalizeGit`
  (`:281-288`) and `checkBounds` (`:517-530`) are untouched.
- `internal/rules/r17.go` — the `epics` scan's `close_sweep` column
  (`internal/rules/r17.go:74`), today a bare `{name: "close_sweep"}`,
  gains a `quote` bound and an `ident`; the predicate is written beside
  `canonTimeDefect` (`internal/rules/r17.go:281-287`) in the same
  `func(string) (string, bool)` shape.
- `internal/verb/import_test.go` — the corpus-shape fixtures, and the
  bounded-message table whose `close_sweep` row sits at
  `internal/verb/import_test.go:1892-1899`.
- `internal/verify/r17_test.go` — the R17 date-shape fixtures
  (`TestR17DateShapePartitionAndRange` `:326`,
  `TestR17GreenOnLawfulContent` `:376`,
  `TestR17GreenOnThisRepositorysOwnDump` `:421`).
- `test/e2e/testdata/TC-REG-43-import-pre-checks-name-the-row-the-check-spoke-for.txtar:152`
  — one fixture value, `"close_sweep": "swept"`, which this amendment
  turns from an accepted value into a refusal.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** In particular **no DDL `CHECK` is added to
`epics.close_sweep`** (`internal/schema/ddl.sql:46,48`, today
`close_sweep TEXT NOT NULL DEFAULT ''` plus the cross-field
`CHECK ((close_sweep <> '') = (status = 'CLOSED'))`): the DDL block is
compiled in and matched byte for byte by the loader, so a new CHECK is a
schema version change under §8.6 and not a §7 amendment. **No new verb,
no new flag, no change to any verb's arity, no `--json` document
changes. No new refusal token** — the importer refuses with the existing
`date` code (`internal/verb/import_dates.go:300`). **No rule moves
partition and no rule's severity changes**: R17 is red today and red
after, in full `verify` and in `--fast`, and **not** in `DBOnly`.

Status: **drafted** · task **#210** — "epics.close_sweep is day-only from
epic close, but import stores a corpus close_sweep raw and unnormalized —
no R17 ident fits until import canonicalizes it" (`selftracked show
'#210' --json` at drafting, `"status":"OPEN"`) · review tier **FULL**
(D-EP7 — anything touching the spec) · owner-directed 2026-08-29 · **not
yet applied**; the application addendum at the end is reserved and is
filled at landing.

**There is no owner ruling to quote.** #210's `note` is the generic
triage boilerplate — "Triaged on creation: owner directed the research
2026-08-29 and asked for the backlog entry; route decided by the
research." — and carries no #210-specific prose beyond the title. What
this proposal executes is the ground the task was filed on, which is on
record in a tracked file: the "Forks for the owner" section of the landed
amendment `epics-created-at-is-bounded-and-shaped`
(`openspec/changes/epics-created-at-is-bounded-and-shaped/proposal.md:716-775`),
which measured `close_sweep` as the one column of the six holding a
**different** canonical form and recommended "a separate task for the
family", and that landing's own residue note (`:938-943`).

Every line citation in this document is a **drafting-time** one, true
against commit `f1e386e`, the working tree clean but for this proposal's
own directory; the landing will move some of them, and the landed
locations belong in the application addendum at the end.

## Why

### Two writers, two shapes, and only one of them is a shape at all

`epic close` writes `close_sweep` day-only. The verb formats the day and
writes it in the close transaction
(`internal/verb/epics.go:481`, `:483`):

```go
today := time.Now().UTC().Format("2006-01-02")
...
`UPDATE epics SET status = 'CLOSED', close_sweep = ? WHERE slug = ?`,
```

`import` writes whatever the corpus said. `insertEpics`'s INSERT
(`internal/verb/import_insert.go:487-490`) binds the raw field:

```go
if _, err := tx.ExecContext(ctx,
    `INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
    e.Slug, e.Goal, status, e.StatusNote, e.CloseSweep, created); err != nil {
```

`e.CloseSweep` reaches the column untouched. The only gate it passes is
the blanket text screen every column gets
(`internal/verb/import_insert.go:346`, `validateAll("epic", e.Slug,
e.Goal, e.Status, e.StatusNote, e.CloseSweep)`) — UTF-8 validity and the
control set, not a date parse.

The column **is** parsed elsewhere, and the parsed value is thrown away.
`sweepAnchor` (`internal/verb/import_insert.go:556-574`) exists only to
decide the derived `created_at`:

```go
func (im *importer) sweepAnchor(e epicRow, anchor, where string) (string, error) {
	if e.Status != epicClosed || e.CloseSweep == "" {
		return anchor, nil
	}
	sweep, parseErr := normalizeExplicit(e.CloseSweep)
	if parseErr != nil {
		//nolint:nilerr // swallowing it is the PRE-EXISTING behaviour this
		// amendment deliberately leaves alone: an unparseable close_sweep
		// disqualifies the candidate, it does not refuse the import.
		return anchor, nil
	}
	if err := im.checkBounds(srcExplicit, sweep, where+" close_sweep"); err != nil {
		return "", err
	}
	if anchor == "" || sweep < anchor {
		return sweep, nil
	}
	return anchor, nil
}
```

`sweep` is normalized and bounded — and then used only as an anchor
candidate. It is never assigned back to the row's own column. So the one
value the importer took the trouble to canonicalize is the one it does
not store, and the value it stores is the one it never looked at.

**And that parse is not even always reached.** `epicCreatedAt`
(`internal/verb/import_insert.go:526-547`) calls `sweepAnchor` only on
its second branch: when the corpus supplied an explicit `created_at`, it
returns `normalizeExplicit`'s result at `:536` and `:539`'s
`sweepAnchor` call never runs. A corpus row carrying **both**
`created_at` and `close_sweep` on a CLOSED epic — two independent JSON
fields, and nothing in `insertEpics` or the preflight screen forbids the
combination — therefore reaches the INSERT with `close_sweep` never
parsed at all, not even as a discarded candidate. That is why §1 puts
the resolver in `insertEpics` rather than in `sweepAnchor`: a resolver
hanging off the anchor branch would leave exactly this row unchecked.

### The evidence that the door is open is in the shipping test suite

This does not need a crafted repro. `test/e2e/testdata/TC-REG-43-import-pre-checks-name-the-row-the-check-spoke-for.txtar:152`
carries, inside its `good.json` positive control:

```
    {"slug": "e-closed", "goal": "g", "status": "CLOSED", "status_note": "n",
     "close_sweep": "swept"},
```

and line `:81` of the same fixture asserts
`expectexit 0 selftracked import --file good.json --format json --legacy`.
The literal word `swept` — not a date, not a shape, not anything a verb
could write — imports at exit 0 and is stored verbatim today, asserted
green by the repository's own e2e suite.

### An R17 ident on day one would therefore be wrong on day one

R17's subject is stated in its own row (`docs/v0-spec.md:2150`): "**No
verb can produce a finding here** — that is the rule's subject … the
state arrived through `load` or through raw SQL." A day-only `ident`
registered on `close_sweep` while `import` still writes the corpus string
raw would red values a verb *did* write, through a door the project ships
and tests. That is not a coverage gap being closed; it is the rule's own
sentence being made false. The writer fix is not a nicety before the
ident — it is the precondition that makes the ident describe the truth.
Landing the ident without it is the day-one contradiction; landing the
writer fix without the ident leaves the crafted-dump route
(`load` or raw SQL, which never meet the importer) exactly as open as
`epics-created-at-is-bounded-and-shaped` left it
(`openspec/changes/epics-created-at-is-bounded-and-shaped/proposal.md:759-768`).
Hence one amendment with both halves.

### The form is not a matter of opinion, and this tracker already holds it

Measured on this repository's own tracked dump, read as text — never
`sqlite3` on the database — as of dump `7c65424ccf79`
(`git hash-object .selftracked/dump.sql`): **6 `epics` rows, 6 of 6
`close_sweep` values day-only**, and none in any other shape:

| slug | close_sweep |
|---|---|
| tracking-integrity | `2026-07-26` |
| hardening | `2026-08-11` |
| pilot-adaptation | `2026-07-25` |
| stabilization | `2026-08-10` |
| adoption-contract | `2026-07-26` |
| v0-bootstrap | `2026-07-24` |

The detection half therefore costs this tracker nothing, and
`TestR17GreenOnThisRepositorysOwnDump`
(`internal/verify/r17_test.go:421`, which reads `.selftracked/dump.sql`,
builds it elsewhere and asserts R17 has nothing to say) stays green on
landing.

The empty case needs no special pleading either: the DDL's cross-field
CHECK (`internal/schema/ddl.sql:48`) is

```sql
CHECK ((close_sweep <> '') = (status = 'CLOSED')),
```

so an empty `close_sweep` is not a lax value the predicate tolerates —
it is the value the schema **requires** on every non-CLOSED epic. The
exemption is structural, and it is quoted here rather than asserted so
that nobody later reads it as a hole.

## What changes

### 1. The import door — one parse, a canonical store, a refusal for the rest

`insertEpics` (`internal/verb/import_insert.go:463-497`) stops binding
`e.CloseSweep` and binds a **canonicalized** value instead. The parse
happens **once**, in a resolver called **at the top of `insertEpics`'s
loop body**, before `epicCreatedAt` — not in `sweepAnchor`, which is
reachable only when the corpus supplied no explicit `created_at`
(`:536`) and would therefore leave a both-fields row unparsed. The
resolver takes the corpus `close_sweep` and returns **two forms of one
parsed instant**: the day-only string the column stores, and the
timestamp-form anchor candidate `epicCreatedAt`/`sweepAnchor` already
use. `insertEpics` binds the day in its INSERT (`:487-490`) and hands
the candidate down through `epicCreatedAt` (`:526-547`) to
`sweepAnchor` (`:556-574`). Drafted in prose, not Go, because the exact
signature is an application-time call:

- **Empty stays empty.** A non-CLOSED epic's `close_sweep` is `""` by the
  DDL CHECK; the resolver returns early on it exactly as `:557` does
  today, and the INSERT binds `""`. With no candidate, `sweepAnchor`
  keeps returning the worklog `earliest` unchanged.
- **Parseable is reformatted to the UTC day.** The corpus value goes
  through `normalizeExplicit`
  (`internal/verb/import_dates.go:293-301`), which accepts the two shapes
  it accepts today — a plain `YYYY-MM-DD`, or a full RFC3339 stamp — and
  yields the canonical timestamp form
  (`canonTime = "2006-01-02T15:04:05Z"`, `internal/verb/import_dates.go:26`).
  That timestamp is then **bounded unchanged** by
  `im.checkBounds(srcExplicit, sweep, where+" close_sweep")`
  (`internal/verb/import_dates.go:517-530`, untouched), and the
  **stored** column is the same instant formatted against the day
  layout, `t.UTC().Format(dateOnly)` (`dateOnly = "2006-01-02"`,
  `internal/verb/import_dates.go:27`) — a self-describing format of the
  parsed instant, **not** a fixed `[:dayLen]` slice of the timestamp
  string. So `"2026-01-05T10:20:30Z"` is stored as `2026-01-05`, and
  `"2026-01-05"` is stored back as `2026-01-05`, verbatim in effect.
  Both forms come from one `t`, so the day and the anchor cannot
  disagree.
- **A year outside `0000..9999` is refused, in `normalizeExplicit`
  itself.** After the parse and before the format, `normalizeExplicit`
  refuses when `t.UTC().Year()` falls outside `0000..9999` — the range
  §5's stored four-digit-year form can express — with the **existing**
  `date` token and a message naming that four-digit bound. The guard
  sits in the shared helper, so it covers **both** consumers, the
  `close_sweep` this amendment adds and the `created_at`
  `epics-created-at-is-bounded-and-shaped` already routes through it.
  It is needed because Go's year formatting is not fixed-width outside
  that range and a UTC conversion can cross the boundary:
  `9999-12-31T23:00:00-05:00` parses as RFC3339 and converts to
  `10000-01-01T04:00:00Z` (year 10000), `0000-01-01T00:30:00+01:00` to
  `-0001-12-31T23:30:00Z` (year -1). Both are values no verb can write
  and neither is caught downstream — `checkBounds`'s future clause is a
  lexical string compare, and `'1' < '2'` and `'-' < '2'` both read as
  "not future". **`checkBounds` is not changed and does not need to
  be**: with the guard, every year it can ever see is exactly four
  digits wide, which is the precondition its lexical compare was
  written under.
- **Unparseable is refused.** `normalizeExplicit`'s error is no longer
  swallowed. It refuses with the token it already carries — `date`,
  `internal/verb/import_dates.go:300`, `refuse("date", "unparseable date
  %q (want YYYY-MM-DD)", bounded(s))` — re-raised in the importer's own
  row-locating shape, `epics[] row N (epic "SLUG") close_sweep`, the
  locator `insertEpics` builds at `:479` and `epicCreatedAt` rebuilds at
  `:527` (`fmt.Sprintf("epics[] row %d (epic %q)", i+1,
  bounded(e.Slug))`). **No new refusal token**, and the same locator
  shape `epics-created-at-is-bounded-and-shaped` gave `created_at`.
- **The refusal does not depend on `created_at` being absent.** Because
  the resolver runs unconditionally in `insertEpics`, a row carrying
  **both** an explicit `created_at` and a `close_sweep` is canonicalized
  and refused on exactly the same terms as a row carrying `close_sweep`
  alone. That row is the one the drafted `sweepAnchor`-resolver shape
  would have missed; two of the test obligations below pin it.

**Bounding on the timestamp and storing the day is deliberate, not an
accident of ordering.** `checkBounds`
(`internal/verb/import_dates.go:517-530`) compares its argument against
`im.moment` and `im.sourceFirst`, both canonical timestamps, and slices
`date[:dayLen]` for its message. Feeding it the day-only string would
work for the future clause by prefix comparison but would make a
same-day `sourceFirst` compare *less* — `"2026-08-29" <
"2026-08-29T00:00:00Z"` — and emit a spurious INV-549 report line.
Bounding the timestamp keeps `checkBounds` byte-for-byte as it is, and
keeps `TC-IMP-89`'s refusal wording (`docs/v0-test-design.md:3599`,
asserted at `internal/verb/import_test.go:1218` as `epics[] row 1 (epic
"swept-epic") close_sweep dates 2999-01-01`) unchanged.

**The derived `created_at` anchor keeps its timestamp form.**
`epicCreatedAt` (`internal/verb/import_insert.go:526-547`) compares the
`close_sweep` candidate against worklog dates and `im.moment`, all in
`canonTime` form, and returns one of them as the stored `created_at`.
The anchor stays `normalizeExplicit`'s result — the UTC **midnight
timestamp** of the day — which is exactly what it is today, so
`TC-EPIC-175` (`docs/v0-test-design.md:1176`, whose e2e fixture
`test/e2e/testdata/TC-EPIC-175-an-imported-epic-shows-its-derived-created-at.txtar:31`
greps for `'2024-03-05T00:00:00Z'`) and `TC-IMP-88`..`90`
(`docs/v0-test-design.md:3598-3600`) are semantically unmoved. What
changes is the **column**, not the anchor.

### 2. `sweepAnchor` stops parsing, and its swallow branch is retired

`sweepAnchor` (`internal/verb/import_insert.go:556-574`) keeps its job —
choosing between the `close_sweep` candidate and the worklog `earliest`
(`:570-573`) — and loses the parse. Its `normalizeExplicit` call
(`:560`) and its `checkBounds` call (`:567`) both move up into
`insertEpics`'s resolver, which has already parsed, bounded and
canonicalized the value by the time `epicCreatedAt` (`:526-547`) is
called; `sweepAnchor` receives the candidate ready-made. This is what
makes the door total: the parse no longer hangs off a branch
(`epicCreatedAt:539`) that an explicit corpus `created_at` skips.

The `//nolint:nilerr` branch at `internal/verb/import_insert.go:561-566`
goes with it, and would be unreachable in any case: the resolver refuses
an unparseable `close_sweep` before any anchor is derived, so no caller
can reach the choice with a value that failed to parse and expect to
continue. It is removed rather than left as dead code with a comment
that no longer describes reality. Its comment calls the swallow "the PRE-EXISTING behaviour this
amendment deliberately leaves alone", and the amendment it names is
`epics-created-at-is-bounded-and-shaped`, whose application addendum
records the same choice
(`openspec/changes/epics-created-at-is-bounded-and-shaped/proposal.md:932-936`).
**This amendment is where that behaviour changes**, and says so rather
than letting a stale comment assert a policy the code no longer has.

### 3. §10 — the importer's obligations state the field's shape

§10's "Importer obligations" bullet (`docs/v0-spec.md:2857`) enumerates
what the importer must do; it says nothing today about `close_sweep`'s
corpus format. One sentence joins it:

> **A corpus `close_sweep` is canonicalized to the day the verb writes**
> (amendment `close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store`):
> the field accepts the two shapes every explicit corpus date accepts — a
> plain `YYYY-MM-DD`, or a full RFC3339 stamp — and the importer stores
> the **UTC day** of the parsed instant in `epic close`'s own day-only
> form, so `2026-01-05T10:20:30Z` is stored as `2026-01-05`. A value that
> parses as neither — or whose UTC year falls outside the four-digit
> range `0000..9999` the stored forms can express — is **refused**
> `{"code":"date"}`, exit 1, the refusal
> locating the corpus row as `epics[] row N (epic "SLUG") close_sweep` —
> no new refusal class, and the same range bound as before applies to the
> parsed value before it is stored or anchored on. The year bound is the
> shared explicit-date helper's, so an explicit corpus `created_at` is
> held to it too. The derived
> `created_at` still anchors on the **timestamp** form of that day, being
> a value in `created_at`'s own canonical shape. The shape is fixed at
> the door and not in a `verify` rule because a value the importer wrote
> is a value a verb wrote, and §7's R17 has the other half: it judges the
> stored column's form, never the corpus's.

### 4. §7 — R17's date-shape clause gains `close_sweep`, and loses it from the exclusion list

R17's row (`docs/v0-spec.md:2150`) today ends its date-shape clause with:

> The other five ungated date columns — `epics.close_sweep`,
> `tasks.created_at`, `tasks.updated_at`, `worklog.date` and `events.at`
> — are deliberately **not** covered: `close_sweep` is written day-only
> by `epic close` and therefore holds a different canonical form, so one
> shared predicate is not available and the family needs its own
> amendment.

That sentence is rewritten. `close_sweep` gets its own clause, in the
same enumeration and the same voice as the `created_at` clause beside it:

> — **and `epics.close_sweep` is in the one stored day form, or empty**
> (amendment `close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store`):
> the form `epic close` writes and the importer now canonicalizes to,
> `2006-01-02` — a calendar day in UTC, no time part at all. The
> judgement is the same **parse and reformat** the timestamp clause uses,
> against that layout instead. An **empty** value is exempt and the
> exemption is the schema's, not a tolerance: §5.3's cross-field
> `CHECK ((close_sweep <> '') = (status = 'CLOSED'))` makes the column
> empty on every non-CLOSED epic, so an unconditional check would red
> every BACKLOG epic in existence. A non-empty value in any other form —
> a full timestamp, a day carrying a zone, a word — is **red**, the
> finding naming the column in R17's existing message shape. **R17's
> placement is unchanged** by this clause: still red, still in full
> `verify` and in `--fast`, still **not** in `DBOnly`.

and the exclusion sentence becomes the remaining **four**:

> The other four ungated date columns — `tasks.created_at`,
> `tasks.updated_at`, `worklog.date` and `events.at` — are still not
> covered; they hold the timestamp form and are a separate amendment's
> subject.

### 5. The rule — one `ident` on one column

`internal/rules/r17.go:74` becomes
`{name: "close_sweep", quote: textrules.SlugMax, ident: dayOnlyDefect}`,
matching the `created_at` binding directly beside it
(`internal/rules/r17.go:75`, today
`{name: "created_at", quote: textrules.SlugMax, ident: canonTimeDefect}`).
The predicate is written beside `canonTimeDefect`
(`internal/rules/r17.go:281-287`), in `canonTimeDefect`'s voice and in
the same `func(string) (string, bool)` shape, and in prose it is:

- an **empty** string is no defect, returning early — the DDL CHECK
  quoted above is the reason, and the comment says so;
- otherwise `time.Parse` against the day layout `"2006-01-02"` **and** a
  `Format` back against the same layout, whose result must reproduce the
  input byte for byte;
- the message names the form the way `canonTimeDefect`'s does — its own
  is `"is not §5's stored timestamp form \`" + r17CanonTime + "\`"`
  (`internal/rules/r17.go:284`) — with the day-only layout named instead
  of the timestamp one.

The round trip, not `time.Parse` alone, for the same reason
`canonTimeDefect`'s own comment gives
(`internal/rules/r17.go:273-280`): the parse tolerates forms the layout
does not carry, and the reformat is what rejects a value no verb writes.
The layout string is spelled once as a package constant in
`internal/rules`, beside `r17CanonTime`
(`internal/rules/r17.go:271`), whose comment already names the
"fourth independent spelling" it exists to prevent; the day layout
already exists in `internal/verb` twice, as `dateOnly`
(`internal/verb/import_dates.go:27`) and inline in `epic close`
(`internal/verb/epics.go:481`).

The finding renders through `judge`'s existing `ident` branch, quoting
the value at `textrules.SlugMax` (`internal/textrules/textrules.go:31`,
`SlugMax = 64`) and carrying R17's repair clause, like every other
`ident` finding of the rule. **`quote` is set and not left at zero** for
the reason R17's row states in its own last clause: the clip is what
stops a finding from reproducing the flood it detects.

### 6. The revision-history entry

One entry in the spec's history, in the form the entries above it carry,
stating: `epics.close_sweep` had two writers with two shapes —
`epic close` writing the day, `import` writing the corpus string raw and
unread — so no R17 predicate could describe the column without redding
values the importer legitimately wrote. The import door now canonicalizes
a parseable corpus value to the UTC day and refuses an unparseable one
`date` — the shared explicit-date helper also refusing, under the same
code and for both of its consumers, a value whose UTC year leaves the
four-digit range the stored forms can express — and R17 judges the
column against that one day form, empty
exempted by the schema's own cross-field CHECK. No rule moves partition,
no severity changes, no new refusal class, no schema change, no new verb,
no new flag, no `--json` document changes.

## Test obligations

Row ids below are named by family and by "next free"; the applier
re-derives the numbers at application time and §13's totals are
recomputed by `python3 scripts/check-test-design.py --manifest
test/expected-fail.txt`, **never by hand**
(today `docs/v0-test-design.md:3880` reads **1750 cases**, `:3894`
`TC-OBS | 133`, `:3895` `TC-IMP | 90`).

1. **The store, accepted leg** — a `TC-OBS` row in §8.3's R17 run
   (`docs/v0-test-design.md:3340`), mirroring `TC-OBS-129`
   (`:3391`) in structure and inverting its verdict: a crafted dump
   seating a **day-only** `epics.close_sweep`, loaded into a scratch
   tracker through §8.5's own door, is R17-**green** — the shape
   `TC-OBS-129`'s fifth leg rejects for `created_at` is the shape this
   column requires.
2. **The store, red legs** — the same row family, four legs, each
   R17-**red** naming the column, quoting the value at the identifier
   bound and carrying the repair clause: the **timestamp form**
   (`2026-01-05T00:00:00Z` — the value the pre-amendment importer would
   happily have written), a **day with a zone**
   (`2026-01-05+02:00`), **non-date text** (`swept`), and an
   **impossible day** (`2026-02-30`). The timestamp leg is the one that
   discriminates the implementation: it is the exact shape a shared
   predicate with `created_at` would have accepted.
3. **The store, exemption leg** — an empty `close_sweep` on a non-CLOSED
   epic is **green**, asserted directly rather than inferred from the DDL
   CHECK. A predicate that redded it would red every BACKLOG epic in
   existence, and the check that it does not is the one the DDL cannot
   make on the rule's behalf.
4. **The store, partition leg** — a `TC-OBS` row mirroring `TC-OBS-130`
   (`docs/v0-test-design.md:3392`): the malformed-`close_sweep` fixture
   is red under full `verify` **and** under `--fast`, while
   `rules.DBOnly` returns no R17 finding, so a crafted dump still `load`s
   at exit 0 and the next `verify` is what reports it.
5. **The door, reformat leg** — a `TC-IMP` row in §9.1's import family
   (`docs/v0-test-design.md:3492`): a corpus whose CLOSED epic carries
   `"close_sweep": "2026-01-05T10:20:30Z"` imports at exit 0 and stores
   `2026-01-05`, the evidence read from the dump (or `epic show`), not
   inferred. Red against the pre-amendment importer by construction — it
   stores the RFC3339 string verbatim today.
6. **The door, verbatim leg** — the same family: a corpus carrying
   `"close_sweep": "2026-01-05"` stores `2026-01-05` unchanged. A
   canonicalizer tested only on the values it rewrites is
   indistinguishable from one that rewrites everything.
7. **The door, refusal leg** — the same family: a corpus carrying
   `"close_sweep": "swept"` is refused `{"code":"date"}`, exit 1, the
   message naming `epics[] row N`, the bounded slug and **`close_sweep`**
   — the field, not `created_at`, because the value the operator must fix
   is the one the corpus supplied. Asserted on the message, not only on
   the code, the way the bounded-message table already asserts its
   `close_sweep` locator (`internal/verb/import_test.go:1892-1899`).
   Green against the pre-amendment importer by construction — that is
   what `TC-REG-43` asserts today.
8. **The door, both-fields legs** — the same family, two rows, the pair
   that pins **where** the resolver lives: a corpus whose CLOSED epic
   carries **both** an explicit `created_at` **and** a `close_sweep`.
   With a garbage `close_sweep` (`swept`) the import is **refused**
   `{"code":"date"}`, exit 1, the message naming `close_sweep` and not
   `created_at`. With an RFC3339 `close_sweep`
   (`2026-01-05T10:20:30Z`) the import exits 0, stores `2026-01-05` in
   the column **and** keeps the corpus's explicit `created_at` as the
   epic's `created_at`, unchanged. Against a resolver placed in
   `sweepAnchor` both legs fail — that branch never runs for such a row
   (`internal/verb/import_insert.go:536` returns first) — so the garbage
   value would import at exit 0 and the RFC3339 value would be stored
   raw. No fixture in the suite exercises this combination today.
9. **The door, year-boundary legs** — the same family, three rows for
   the guard §1 adds to `normalizeExplicit`, one per consumer plus the
   low end. A corpus `close_sweep` of `9999-12-31T23:00:00-05:00` —
   RFC3339-valid, UTC year **10000** — is **refused** `{"code":"date"}`,
   exit 1, the message naming `epics[] row N`, the bounded slug and
   `close_sweep`. A corpus `created_at` of the same value is refused the
   same way, naming `created_at`: the leg that records the guard's
   second consumer. A corpus `close_sweep` of
   `0000-01-01T00:30:00+01:00` — UTC year **-1** — is refused naming
   `close_sweep`. Red against the pre-amendment tree by construction:
   today the first parses, converts to `10000-01-01T04:00:00Z`, and
   passes `checkBounds`'s future clause on a lexical compare. These are
   **door** legs; the R17 store legs in obligations 1-4 stay as drafted.
10. **The derived anchor is unmoved** — the existing `TC-IMP-88`..`90`
    rows (`docs/v0-test-design.md:3598-3600`) and their fixtures must pass
    **unchanged and with no fixture re-dated**, in particular
    `TC-IMP-89`'s future-`close_sweep` refusal (`:3599`) with its wording
    intact, and `TC-IMP-90`'s CLOSED-epic-with-a-past-`close_sweep`
    derivation leg. `TC-EPIC-175` (`:1176`) and its e2e fixture
    (`test/e2e/testdata/TC-EPIC-175-an-imported-epic-shows-its-derived-created-at.txtar:31`,
    which greps for `'2024-03-05T00:00:00Z'`) likewise.
11. **Green stays green on this repository's own dump.**
    `TestR17GreenOnThisRepositorysOwnDump`
    (`internal/verify/r17_test.go:421`) and
    `TestR17GreenOnLawfulContent` (`:376`) pass unchanged. Measured
    prediction: they do — 6 of 6 live `close_sweep` values are day-only
    (Evidence anchor item 3).
12. **Fixture values, enumerated.** `grep -rn "close_sweep" test/
    internal/cli/testdata internal/verb/*_test.go internal/verify/*_test.go`
    at drafting finds every carrier. Exactly **one** needs its value
    changed:
    - `test/e2e/testdata/TC-REG-43-import-pre-checks-name-the-row-the-check-spoke-for.txtar:152`
      — `"close_sweep": "swept"` inside `good.json`, a positive control
      asserted `expectexit 0` at `:81`. It becomes a day-only date so the
      row still exits 0; the fixture is a pre-check test for *other*
      doors and its subject is untouched. The `TC-REG-43` row's own text
      in the test design notes the value change.

    Everything else is already lawful and is **not** touched:
    `internal/cli/testdata/import.txtar:43`,
    `internal/cli/testdata/terminal-epic-criteria-check.txtar:125`,
    `internal/cli/testdata/import-identifiers.txtar:121`,
    `internal/cli/testdata/terminal-epic.txtar:176` and
    `internal/verb/import_test.go:300` all carry `2026-01-05`;
    `internal/verb/import_test.go:1136` carries `2026-01-09`;
    `internal/verb/import_test.go:1213` carries `2999-01-01`, a future
    day already refused and still refused;
    `test/determinism/testdata/corpus.sql:50` seats `2026-01-05` through
    `load`, day-only, needing none.

    Two raw-SQL seeds carry `'swept'` and are examined and **left**:
    `internal/verb/text_bounds_test.go:353-354` never runs `verify` (it
    calls `closedEpicRouteClause` directly), and
    `internal/verify/verify_test.go:499-500` sits in
    `TestDBRulesRoutedToRed`, whose loop asserts through `mustRed`
    (`internal/verify/verify_test.go:160-165`, "asserts the target is
    among the red set"), which tolerates the extra R17 finding. Changing
    it to a day-only date anyway — so the fixture's red set stays the
    rule under test — is an application-time call and is named as an
    unpinned choice, not a requirement. The zero-red assertions in the
    same file (`TestGreenTrackerNoRed` `:176-180`,
    `TestR12MatchingEventGreen` `:655`,
    `TestPopulatedTrackerNoRed` `:1203`) seat either no `close_sweep` at
    all or the already-day-only `2026-01-02`
    (`internal/verify/verify_test.go:576`) and are unaffected.
13. **The rider documents.** `docs/v0-test-design.md` (rev **53** at
    drafting, `:3`) gains the rows above and a "Revision N records …"
    paragraph, in the shape of the one at `:754`; §13's counts recomputed
    by the script. `docs/v0-entity-state-reference.md` (rev **34** at
    drafting, `:3`) gains the canonicalization rider in the two rows it
    already owns — the revision-27 paragraph's import scoping at `:442-448`
    and the "Two date bounds…" row at `:3871`, both of which today say the
    bounds cover "the `close_sweep` the derived branch may anchor on"
    and after this amendment must also say the column itself is
    canonicalized and shaped — plus a "**Revision N** applies …"
    paragraph in the shape of the one at `:437`.
14. **`make gates` exit 0** (`Makefile:160`).

## What this change does NOT do

- **It does not add the timestamp-form ident to the other four columns.**
  `tasks.created_at` (`internal/rules/r17.go:86`), `tasks.updated_at`,
  `worklog.date` and `events.at` stay bare. That is task **#209**'s
  subject — "R17 shape-checks only epics.created_at: tasks.created_at,
  tasks.updated_at, worklog.date and events.at carry no date-shape ident"
  — and it is a sibling, not a prerequisite in either direction: its four
  columns share `canonTimeDefect` verbatim and depend on neither
  `close_sweep`'s writers nor its predicate. Folding the two would put
  two predicates and a writer fix inside one amendment for no shared
  measurement.
- **It does not add a range check to R17.** A correctly shaped
  `close_sweep` far in the future stays green in `verify`; only the
  import door refuses it, through `checkBounds` exactly as today. R17
  asks whether a verb could have written the value, never whether the
  value is plausible — the division
  `epics-created-at-is-bounded-and-shaped` drew and this amendment keeps.
- **It does not close the load-time hole.** R17 is not in `DBOnly` and
  `load` runs `DBOnly` alone (§8.5), so a crafted dump seating a
  malformed `close_sweep` still **loads at exit 0** after this amendment;
  what changes is that the next `verify` — full or `--fast` — is red
  instead of green. §8.5's door is bounded to grammar and execution
  posture by ratified decision and this amendment does not re-open it.
- **It does not add a DDL `CHECK`** to `close_sweep`'s shape. The
  cross-field CHECK at `internal/schema/ddl.sql:48` is unchanged and no
  new one joins it; a CHECK is a schema version change under §8.6.
- **It does not touch `epic close`.** `internal/verb/epics.go:459-483`
  is unchanged: it already writes the form this amendment makes
  canonical. The trigger `epics_close_gate`
  (`internal/schema/ddl.sql:308-311`) is unchanged too, so a CLOSED
  epic's `close_sweep` stays permanent once written, by any route.
- **It does not widen `normalizeExplicit`'s accepted shapes or add a
  refusal class.** The helper
  (`internal/verb/import_dates.go:293-301`) still accepts exactly a
  plain `YYYY-MM-DD` and a full RFC3339 stamp, and still refuses under
  the existing `date` token (`:300`). What it gains is §1's year guard —
  a refusal, under that same token, for a parse whose UTC year falls
  outside `0000..9999`; what changes at the call site is that the
  importer stops discarding the result for this column and stops
  swallowing the error.
- **It does not touch `normalizeGit`.**
  `internal/verb/import_dates.go:281-288` keeps its own parse and its
  own error, guard and all. A git author date outside `0000..9999` is
  not an input the corpus supplies as text — it comes from the commit
  graph the importer reads — so the guard is placed on the corpus door
  the amendment is about, not on that one.
- **It does not change `checkBounds`.**
  `internal/verb/import_dates.go:517-530` is untouched and is still
  called on the timestamp form, which is why `TC-IMP-89`'s message needs
  no re-pinning. Its future clause is a lexical string compare, and with
  §1's year guard in front of it every year it can ever see is exactly
  four digits wide — the width its compare was written under — so the
  compare is sound as it stands and is left alone rather than rewritten.
- **It does not change the derived `created_at`'s stored form.** The
  anchor remains the UTC-midnight timestamp of the `close_sweep` day —
  the same value `normalizeExplicit(dayOnly)` yields today.
- **It does not add `close_sweep` to any read verb's output.** `epic
  show`'s fields are unchanged.
- **It does not change this repository's own `verify` output.** Measured
  prediction, from the dump read: 6 of 6 live values are day-only, so the
  new clause fires on nothing.

## Consequences accepted

1. **A corpus that carried a non-date `close_sweep` now fails to
   import.** That is a real behaviour change at a shipped door, and the
   repository's own e2e suite asserts the old behaviour today
   (`test/e2e/testdata/TC-REG-43-…txtar:152`, `:81`). It is accepted
   because the alternative — silently dropping or storing the value — is
   what put an unwritable value in a column R10's anchor derivation reads
   from, and because the refusal names the row and the field, which is
   the importer's own posture for every other unparseable date.
2. **A tracker whose `epics.close_sweep` is not day-only goes red on its
   first `verify` after this ships.** That is R17's stated contract for
   every clause it has. The population is trackers that took a crafted
   dump or raw SQL, or that imported through the pre-amendment door —
   and it is bounded that way **because of §1's year guard**, not by the
   canonicalization alone: a non-day-only value becomes unreachable
   through any verb only once the guard is in place. Without it, a
   corpus value whose UTC year rolls outside `0000..9999` would still
   reach the column through `import` at exit 0 in a form no verb can
   write, and `epics_close_gate` (`internal/schema/ddl.sql:308-311`)
   would make it permanent. With the guard, §1's door emits day-only or
   nothing. This repository is not in the population (0 of 6, measured).
3. **A day layout string exists in a third place.**
   `internal/verb/import_dates.go:27` (`dateOnly`),
   `internal/verb/epics.go:481` (inline in `epic close`), and now
   `internal/rules`. `r17CanonTime`'s own comment
   (`internal/rules/r17.go:267-271`) names this cost for the timestamp
   layout and accepts it for the same reason: `internal/rules` must not
   import `internal/verb`. Hoisting both layouts into a package both
   already import is named as an unpinned choice.
4. **The `//nolint:nilerr` swallow is gone, and with it a documented
   tolerance.** An unparseable `close_sweep` used to disqualify the
   anchor candidate and let the import proceed; it now refuses the batch.
   The pre-existing behaviour that
   `epics-created-at-is-bounded-and-shaped` deliberately preserved is
   superseded here, deliberately and in writing, rather than left as a
   comment asserting a policy the code no longer has.
5. **The guard reaches `created_at` too, and closes a latent gap #203
   left open.** §1 puts the year check inside `normalizeExplicit`
   (`internal/verb/import_dates.go:293-301`), the helper both corpus
   date doors already share, so a corpus `created_at` whose UTC year
   rolls outside `0000..9999` is now refused `date` alongside a
   `close_sweep` that does. That is a second behaviour change at the
   same door, and it is taken deliberately rather than scoped away:
   today `9999-12-31T23:00:00-05:00` in a corpus `created_at` is stored
   as `10000-01-01T04:00:00Z` and `0000-01-01T00:30:00+01:00` as
   `-0001-12-31T23:30:00Z`, values `canonTimeDefect` reds on the next
   `verify` — the gap the amendment
   `epics-created-at-is-bounded-and-shaped` (#203) left latent when it
   bounded the range but not the year's width. Splitting the guard so
   that one consumer is protected and the other is not would mean two
   spellings of the same check in one helper, which is the cost the
   division was meant to avoid.
6. **The importer's refusal is reachable before any worklog row is
   read.** `insertEpics` runs over the epics section, so the whole batch
   is rejected with nothing written — the importer's existing posture for
   a date refusal, not a new one.
7. **R17 gains one `time.Parse` per CLOSED epic row.** The scan already
   reads the column (`internal/rules/r17.go:74`); the added work is one
   parse and one format on a 10-byte string, skipped entirely on the
   empty values every non-CLOSED epic carries. Epics are the smallest
   table in the schema — 6 rows here.
8. **A day-only value that is shaped but absurd — `0001-01-01` — stays
   green.** R17 judges the writer's grammar, not the clock, and the
   import door owns the range. An epic anchored absurdly early is idle by
   R10(b) immediately, which is the direction that speaks rather than
   falls silent.
9. **The two forms of an epic's dates stay different on purpose.**
   `created_at` is a timestamp, `close_sweep` is a day, and after this
   amendment R17 says so in two clauses rather than one. The temptation
   to unify them is a schema change, not a rule change.

## Choices this ruling does not pin

1. **The predicate's name and where the day layout constant lives.**
   Drafted as a bespoke day-only parse-and-reformat beside
   `canonTimeDefect`, with a package constant in `internal/rules`
   mirroring `r17CanonTime`. Any name in the file's `…Defect` convention
   is fine; a **fourth** independent spelling of the layout is not, and
   reusing `normalizeExplicit` is not — it yields the timestamp form, not
   the day.
2. **The resolver's signature, name, and how the candidate is threaded
   down.** Its **placement is pinned**: the resolver runs at the top of
   `insertEpics`'s loop body, unconditionally, because `sweepAnchor` and
   the branch reaching it (`internal/verb/import_insert.go:536`) are
   skipped whenever the corpus supplied an explicit `created_at` — a
   resolver there would leave that row unparsed, which is the defect
   this shape exists to avoid. What is **not** pinned is whether it
   returns a pair, a small struct or two values; whether it is a method
   on `importer` or a function taking `im.moment`; and whether the
   candidate reaches `sweepAnchor` as a new parameter of `epicCreatedAt`
   or through a field. Any of those is fine, provided the corpus value
   is parsed **exactly once**, the day and the anchor come from the same
   parsed instant, and the anchor keeps its timestamp form.
3. **The exact refusal message's assembly.** Drafted as the importer's
   `epics[] row N (epic "SLUG") close_sweep` locator prefixed to
   `normalizeExplicit`'s own words, under the existing `date` code. An
   applier may reword the joining prose; the code, the locator and the
   field name in it are not optional.
4. **The `quote` bound on the column.** Drafted as `textrules.SlugMax`,
   the value the neighbouring `created_at` column uses
   (`internal/rules/r17.go:75`). Any §11.1-sanctioned bound is fine; a
   bound of zero is not.
5. **Whether `internal/verify/verify_test.go:500`'s `'swept'` seed is
   re-dated.** Drafted as left alone, with the reasoning measured in test
   obligation 12 (`mustRed` tolerates the extra finding). Re-dating it to
   a day-only value so the fixture's red set stays the rule under test is
   a legitimate application-time call.
6. **Row ids and placement in the test design.** `TC-OBS` above 133 in
   §8.3's R17 run (`docs/v0-test-design.md:3340`), `TC-IMP` above 90 in
   §9.1's import family (`:3492`) — the applier assigns the numbers from
   the next free ones, and §13's counts are recomputed by the script.
7. **The spec revision number and the position of the new §7 clause
   inside R17's row.** Drafted directly after the `created_at`
   date-shape clause, with the exclusion sentence rewritten in place; an
   applier who finds the row reads better with it elsewhere may move it,
   provided it stays inside R17's row.

## Evidence anchor

All measured at drafting against commit `f1e386e`, the repository's tree
unmodified (this proposal's own directory is the only thing it adds).
The tracker's database was never queried with `sqlite3`; the dump was
read as text.

1. **The importer writes the corpus value raw.**
   `internal/verb/import_insert.go:487-490` binds `e.CloseSweep`
   directly in the epics INSERT; the only screen it passes is
   `validateAll(…, e.CloseSweep)` at `:346`, the UTF-8-and-control-set
   gate every text column gets. The one place the value is parsed —
   `sweepAnchor`, `:556-574` — assigns the parsed result to an anchor
   candidate and never back to the column.
   **And that parse is conditional**: `epicCreatedAt` (`:526-547`)
   returns `normalizeExplicit`'s result at `:536` whenever the corpus
   supplied an explicit `created_at`, so the `sweepAnchor` call at
   `:539` never runs for such a row — a CLOSED epic carrying both fields
   reaches the INSERT with `close_sweep` unparsed even as a discarded
   candidate. `epicRow` (`internal/verb/import.go:121-129`) carries
   `created_at` and `close_sweep` as two independent JSON fields, and
   neither `insertEpics` nor `screenImportStatus` forbids the pair. That
   is why §1's resolver sits in `insertEpics` and not in `sweepAnchor`.
2. **The shipping suite asserts a non-date value imports green.**
   `test/e2e/testdata/TC-REG-43-import-pre-checks-name-the-row-the-check-spoke-for.txtar:152`
   carries `"close_sweep": "swept"` inside `good.json`; `:81` of the same
   file is `expectexit 0 selftracked import --file good.json --format
   json --legacy`.
3. **This repository's own dump**, as of dump `7c65424ccf79`
   (`git hash-object .selftracked/dump.sql`): **6** `epics` rows;
   `close_sweep` values `2026-07-26`, `2026-08-11`, `2026-07-25`,
   `2026-08-10`, `2026-07-26`, `2026-07-24` — **6 of 6 day-only, 0 in any
   other shape**.
4. **`close_sweep` carries no `ident` today.**
   `internal/rules/r17.go:74` is the bare `{name: "close_sweep"}`,
   directly above `:75`'s
   `{name: "created_at", quote: textrules.SlugMax, ident: canonTimeDefect}`.
5. **The spec states no corpus format for the field.**
   `grep -n "close_sweep" docs/v0-spec.md` returns twelve lines —
   `:788`, `:794`, `:799` (the `epics-created-at-is-bounded-and-shaped`
   history entry), `:1333`, `:1335` (DDL), `:1657`, `:1658`, `:1660`
   (trigger), `:2035` (the close transaction), `:2150` (R17's row),
   `:2928`, `:2932` (§10's derived-anchor sentence) — and not one is a
   format rule for the corpus field.
6. **The empty exemption is the schema's.**
   `internal/schema/ddl.sql:48`:
   `CHECK ((close_sweep <> '') = (status = 'CLOSED')),`.
7. **`checkBounds` compares against timestamps and slices ten bytes.**
   `internal/verb/import_dates.go:517-530`, with
   `dayLen = 10` at `:19-21` — the reason §1 bounds the timestamp form
   rather than bounding the day directly. Its future clause is a plain
   string `>` against `im.moment` (`:521`), a lexical compare.
8. **A UTC conversion can carry an RFC3339 corpus value out of the
   four-digit year range, and nothing downstream catches it.** Measured
   on a throwaway Go run: `9999-12-31T23:00:00-05:00` parses and
   converts to `10000-01-01T04:00:00Z` (year 10000, not re-parseable
   against `canonTime`), and `0000-01-01T00:30:00+01:00` to
   `-0001-12-31T23:30:00Z` (year -1). Item 7's lexical compare reads
   both as "not future" — `'1' < '2'` and `'-' < '2'` — so the import
   proceeds. This is the reason §1 puts a year guard inside
   `normalizeExplicit` (`:293-301`) and the reason §1 stores
   `t.UTC().Format(dateOnly)` rather than a `[:dayLen]` slice.
9. **Current revisions.** Spec `DRAFT, revision 3.108`
   (`docs/v0-spec.md:13`); test design `Revision 53`
   (`docs/v0-test-design.md:3`), §13 totals **1750 cases** (`:3880`),
   `TC-OBS | 133` (`:3894`), `TC-IMP | 90` (`:3895`); entity reference
   `Revision 34` (`docs/v0-entity-state-reference.md:3`).

## Verification

The commands whose exit 0 closes the story, in order:

1. `go build ./...` — exit 0.
2. `go test ./internal/... ./test/...` — exit 0, with the new import
   fixtures and the new R17 fixtures present, and no existing fixture
   re-dated or re-shaped except the one `TC-REG-43` value named in test
   obligation 12.
3. The new door and store fixtures run against the **pre-amendment**
   tree — the refusal and reformat legs exit **non-zero** there, and the
   `TC-REG-43` fixture's old `"swept"` value passes there, proving the
   fixtures discriminate the change from the defect.
4. The research's live repro, re-run on a throwaway tracker under
   `$TMPDIR` against the applied tree: a corpus whose CLOSED epic carries
   `"close_sweep": "2026-01-05T10:20:30Z"` — which imports today and is
   stored verbatim with `verify --fast` green — now imports at exit 0 and
   stores `2026-01-05`, read from the dump; and the same corpus with
   `"close_sweep": "swept"` is refused `{"code":"date"}`, exit 1, the
   message naming `epics[] row N`, the epic and `close_sweep`.
5. A crafted dump seating a **timestamp-form** `close_sweep`
   (`2026-01-05T00:00:00Z`), `load`ed into a scratch tracker: `load`
   still exit 0, and the following `verify` **red** naming R17 and the
   `close_sweep` column, under full `verify` **and** under `--fast`,
   with `rules.DBOnly` silent.
6. `python3 scripts/check-test-design.py --manifest
   test/expected-fail.txt` — exit 0, with `TC-OBS` above 133 and `TC-IMP`
   above 90.
7. `selftracked verify` on this repository's own tracker — exit 0, output
   unchanged in substance. Evidence anchor item 3 is the prediction (6 of
   6 live values day-only); the applier records the observed pair, before
   and after.
8. `make gates` — exit 0 (`Makefile:160`).

**Ordering against #209.** This amendment lands **before** #209 by the
owner's order. #209 adds the timestamp-form ident to `tasks.created_at`,
`tasks.updated_at`, `worklog.date` and `events.at`; it touches neither
`close_sweep`'s writers nor its predicate, so the two are independent in
substance and the order is a sequencing choice, not a dependency. The
applier of whichever lands second re-derives the `internal/rules/r17.go`
line numbers, both amendments editing the same `textScans` block.

Tracker evidence a fresh-context reviewer will look for: task **#210**
moved to its terminal status with a `status_note` naming this amendment
and the applying commit; a worklog row whose `gate` field carries the
exit-0 results of 1, 2, 6 and 8 above and whose `review` field records
the fresh-context re-run; and the spec's revision line
(`docs/v0-spec.md:13`) reading one revision higher than 3.108 with the
matching history entry, `docs/v0-test-design.md`'s header one revision
higher than 53 with its "Revision N records …" paragraph, and
`docs/v0-entity-state-reference.md`'s header one revision higher than 34
with its "**Revision N** applies …" paragraph.

## Application addendum (2026-08-29)

Proposal `070a3f9`; applying commit `fc5a265` — nine files, 616 insertions,
56 deletions (`git show --stat fc5a265`). Bookkeeping `2c3eb24` (#210 DONE).
Citations below are the **landed** ones, re-derived from the committed files
at that commit.

1. **`internal/verb/import_dates.go`, a new shared parse.** `parseExplicit`
   (`:314-332`) is the single parse behind every corpus explicit date; it
   returns the instant, not a formatted string, so `normalizeExplicit`
   (`:333-`) delegates to it and reformats. The year guard is a named
   predicate, `yearInStoredForm` (`:303-306`), shared by both `close_sweep`
   and `created_at` rather than inlined — ready for #209's `normalizeGit` to
   reuse.
2. **`internal/verb/import_insert.go`, the door resolves once per epic
   row.** `insertEpics` calls the new `resolveCloseSweep` (`:600-`) at the
   top of the loop (`:498`) through `epicLocator` (`:469`); the two §5 forms
   a consumer needs come back as `closeSweepForms` (`:570-579`) — `day` for
   the column, the parsed instant for the anchor, so the two forms cannot
   disagree. An unparseable value is refused through `locateDate` (`:620-`),
   naming the row and `close_sweep`, and an explicit `created_at` no longer
   bypasses the resolver. `sweepAnchor` (`:637-`) is now a pure
   package-level chooser, `sweepAnchor(sweep, earliest string) string`; the
   old `//nolint:nilerr` swallow branch is gone because nothing unparseable
   can reach it.
3. **New/renamed tests, landed as drafted.** `TC-OBS-134`/`TC-OBS-135`
   (`internal/verify/r17_test.go`) exercise R17's new `close_sweep` clause,
   its six legs and its partition placement; `TC-IMP-91`..`TC-IMP-98`
   (`internal/verb/import_test.go`) cover the reformat, verbatim, both-field
   placement, refusal and year-boundary legs — `TC-IMP-98` is the year
   guard's second consumer, an epic's explicit `created_at`, beyond the
   proposal's letter (the shared helper's own reach, once `parseExplicit`
   existed).
4. **`internal/rules/r17.go`, `dayOnlyDefect` on `epics.close_sweep`.** Empty
   is exempt by the §5.3 cross-field CHECK; red in full `verify` and in
   `--fast`, silent in `DBOnly`, matching R17's existing partition.
5. **`TC-REG-43`'s CLOSED positive-control fixture** — `internal/verify/verify_test.go`,
   its `close_sweep` seed changed from the literal `"swept"` to the day-only
   `"2026-01-05"`, left as drafted; that row's own subject (the five
   pre-check locators) is untouched.
6. **Spec 3.109** (`docs/v0-spec.md:13`, history entry `:997`). §7's R17 row
   (`:2184`) gains the `close_sweep` day-shape clause inline, naming the
   four still-ungated columns (`tasks.created_at`, `tasks.updated_at`,
   `worklog.date`, `events.at`) rather than five, since `close_sweep` is now
   covered.
7. **Entity-ref rev 35** (`docs/v0-entity-state-reference.md:3`).
   Revision-35 paragraph at `:589-`: E-EPIC's field 3 gains the column's own
   form and range guards, and §10's "Two date bounds…" row gains the same
   sentence in place — the proposal's draft had targeted the revision-27
   history paragraph; the landed riders sit where the prior amendment's own
   riders sit instead.
8. **Test-design rev 54** (`docs/v0-test-design.md:3`, "As of revision 54"
   line `:3916`). **1760 cases** across **28 section prefixes**, matching
   `check-test-design`'s own count.

**Choices, disclosed, beyond the proposal's letter:**
- The year guard lives in a new `parseExplicit` that `normalizeExplicit`
  delegates to, behind a shared predicate `yearInStoredForm`, not inlined at
  each call site — set up for #209's `normalizeGit` to share the same bound.
- `sweepAnchor` is a pure package-level chooser
  (`sweepAnchor(sweep, earliest string) string`) rather than a method; its
  parse-and-swallow branch retires entirely rather than staying dead code.
- Two new symbols beyond the proposal's naming, `epicLocator` and
  `locateDate`; an epic's explicit `created_at` parse refusal is now located
  through the same helper, covered by `TC-IMP-98`.
- The anchor for an RFC3339 `close_sweep` is the **exact instant**, not UTC
  midnight — unchanged behaviour; the proposal's midnight wording holds only
  for a day-only corpus value, where the two already coincide.
- Obligations 1–3 of the proposal's list bundle into `TC-OBS-134`;
  obligation 4 is `TC-OBS-135`; obligations 5–9 spread across
  `TC-IMP-91`..`TC-IMP-98`.
- The R17 `close_sweep` fixture seeds an epic close events row, because R12
  sits in `rules.DBOnly` and a CLOSED epic with no trail would make the
  loading door refuse the dump before R17 ever saw it.
- `verify_test.go`'s `'swept'` seed is left exactly as drafted.
- Two comments were reworded to avoid a literal `''` — a `gofmt` curly-quote
  trap, not a substantive change.

**Verification status.** Independently verified: `make gates` exit 0,
`check-test-design` reports `OK: 1760 cases, 28 prefixes`. The verifier's one
finding — a duplicated "R17's placement is unchanged" sentence in §7's R17
row — was removed before the commit; the landed row (`docs/v0-spec.md:2184`)
carries the sentence once.
