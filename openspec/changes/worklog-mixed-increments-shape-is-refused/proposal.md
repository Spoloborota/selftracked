# Change: a worklog row that mixes increments with its own cells is refused

Target: `docs/v0-spec.md` §10.1's importer-obligations bullet — the split sentence at
`docs/v0-spec.md:3369-3371` — and §6.2's `import` catalog cell (the single long table
row at `docs/v0-spec.md:2433`). Revision bump: **revision next** at application time
(revision 3.125 is current in the working tree at drafting, `docs/v0-spec.md:13`; the
history's closing line is "(rev 3.125) → this revision." at `docs/v0-spec.md:1370`) —
stated as "next" because two sibling S2 amendments land in the same batch. Riders:
`docs/v0-test-design.md` (`TC-IMP-118`; revision 72 at drafting,
`docs/v0-test-design.md:3`) and the code — `internal/verb/import_dates.go` with its
tests. No schema change, no new refusal token, no new flag.

## Why

Task **#240**'s create event, in the tracked trail at `.selftracked/dump.sql:1846`,
states the finding from the 2026-08-31 import-verification round:

> Importer: a worklog row bundling increments[] silently discards its own top-level
> commits/gate; note: Latent defect, import-verification 2026-08-31 (code read:
> internal/verb/import_dates.go:405-424, as reported). Not triggered by the rehearsed
> corpus (zero increment rows); silent data loss for any corpus that mixes the two
> shapes. Refuse the mixed shape or merge the cells — decide and specify.

**The code path is exactly as reported.** `splitIncrements`
(`internal/verb/import_dates.go:405-424`, re-opened in this session) copies `r.Commits`
and `r.Gate` into the episode **only** inside the `if len(r.Increments) == 0` branch
(`:410-412`); when the row carries increments it builds one episode per increment from
`inc.Commits`/`inc.Gate` (`:414-423`) and never reads the row's own cells again. There
is no third reader and no warning: the options research reproduced the shape live — a
row carrying `commits` and `gate` **and** one increment imports at exit 0 with the
top-level `gate` stored nowhere (research §2).

**The spec is silent on the combination.** §10.1's whole normative sentence on the shape
is "ledger rows that bundle several increments are split" (`docs/v0-spec.md:3369-3371`)
— increments are split; nothing says what a row that carries increments *and* its own
cells means. §6.2's `import` cell specifies commit-cell handling, date sourcing and the
`legacy:` conversion per cell (`docs/v0-spec.md:2433`) and says nothing about two commit
sources on one row. Any decision here — refuse, merge, or warn-and-drop — is new
normative text, which is what makes this an amendment rather than a bug fix.

**The existing suite never exercises it.** `TC-IMP-31` (`docs/v0-test-design.md:4011`)
is the only design row on this shape ("one ledger row bundling three increments → import
→ three worklog rows"), and its fixture sets no top-level `commits`/`gate` (research
§2).

## What changes

1. **The mixed shape is refused, before anything is split.** In `resolveWorklog`
   (`internal/verb/import_dates.go:384-399`), each corpus worklog row is checked
   **before** `splitIncrements` runs (`:388`): a row with `len(r.Increments) > 0` and a
   non-empty top-level `commits` or `gate` is refused, exit 1, the whole import aborted
   before any write — which is the contract that function's own doc comment already
   states for its fatal errors (`internal/verb/import_dates.go:381-383`). The check sits
   where the data is consumed, next to the code that would otherwise drop the cells.
2. **The token is `usage`, not `format` — and the choice is argued, not assumed.**
   Within this door the two tokens divide cleanly along the reader/verb boundary.
   `format` is the **readers'** token: every one of its uses is a corpus the reader
   cannot take as data — the md-table reader's ten refusals
   (`internal/verb/import_mdtable.go`) and the parse layer's seven
   (`internal/verb/import.go`), including the UTF-8, code-block and HTML-comment clauses
   the spec justifies with "`format` already names a corpus the reader cannot take as
   data" (`docs/v0-spec.md:2433`). `usage` is the token this door already uses for a
   **decoded row whose fields combine unlawfully**: a criteria row carrying both
   spellings of one field with different values
   (`internal/verb/import_insert.go:105-108`), a task that is a `future_increment` but
   names no epic (`:159`), a commits cell matching none of the three declared forms
   (`internal/verb/import_dates.go:150-151`, the shape-grammar gate the spec states at
   `docs/v0-spec.md:1931-1935`), and the identifier and bound refusals
   (`internal/verb/import_insert.go:257`, `:285`). A mixed worklog row decodes
   perfectly; it is a field-combination mistake found after decoding, which is the class
   `usage` names here three times over. **No new token either way** (research §4).
3. **The message names both offending fields and locates the row.** It carries the epic,
   the story, the row's **1-based position in the corpus's worklog section** —
   `resolveWorklog` already walks those rows in corpus order
   (`internal/verb/import_dates.go:387`), so the index is the loop's own — and both
   field names actually present, so an author who set only `gate` is not sent looking
   for a `commits` cell. Every corpus-supplied value in it is bounded (`bounded`,
   `internal/verb/tasks.go:1426`), the convention this door applies to every token it
   echoes. Exit 1, like every importer refusal (`refuse`,
   `internal/verb/tasks.go:117-119`; `refusal = 1`, `internal/verb/pipeline.go:36`).
4. **In practice this is a JSON-corpus rule, and the spec says so.** The md-table reader
   cannot express an increment at all: `Increments` is a JSON-tagged field on the
   worklog row (`internal/verb/import.go:171`) and no md-table code path sets it — the
   only readers of the field are the JSON struct, the insert's increment walk
   (`internal/verb/import_insert.go:365`) and `splitIncrements` (grep over
   `internal/verb/*.go`, this session). The guide states the same limit twice — "The
   md-table format cannot express a bundled increment; split such rows per increment, or
   author in JSON" (`docs/migration-guide.md:90-91`, restated at `:188-189`), and the
   md-table worklog column list has no increments column
   (`docs/migration-guide.md:173`). The rule is therefore stated at the **verb**, where
   both readers' rows arrive, and is simply unreachable from md-table — which is why
   md-table needs no clause and gets none.

## What does not change

- **The split itself.** A row with increments and no top-level cells splits exactly as
  it does today, one episode per increment, the parent's state/story/review/date
  inherited (`internal/verb/import_dates.go:405-423`), and `TC-IMP-31`'s fixture stays
  green.
- **A row with no increments.** It keeps its own `commits`/`gate`
  (`internal/verb/import_dates.go:410-412`) — the branch this amendment does not touch.
- **Date resolution, ordering and seq assignment.** The refusal happens before
  `resolveEpisode` (`internal/verb/import_dates.go:391`), so no dating rule, no
  git-first priority and no seq ordering changes.
- **No schema change, no schema-version bump, no new verb, no new flag, no new refusal
  token, no exit-code change, no `verify` rule.**
- **No existing test is broken** — no fixture in the suite combines the two shapes
  (research §2, re-derived from `internal/verb/import_test.go:355-356`, the increments
  fixture, which sets no top-level cells).
- **Option B (merge) is not adopted**, and the reason is stated so it is not
  re-proposed: merging needs an ordering decision — does the top-level cell become the
  first episode or the last — which changes `seq` order and, through the git-first
  dating, the resolved dates of neighbouring increments. Nothing in the spec or the code
  answers that question, so merging would have the tool guess at the author's meaning.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §10.1 — the split sentence

`docs/v0-spec.md:3369-3372`. Before:

> - **Importer obligations** (enforced by the schema, so stated plainly):
>   worklog rows append in ascending per-epic order; ledger rows that bundle
>   several increments are split; a story row is materialized for every S-id
>   the worklog references (`V-` rows are exempt by definition) **in the

After:

> - **Importer obligations** (enforced by the schema, so stated plainly):
>   worklog rows append in ascending per-epic order; ledger rows that bundle
>   several increments are split, and **a row that carries increments and its
>   own top-level `commits` or `gate` is refused** rather than split (amendment
>   `worklog-mixed-increments-shape-is-refused`, §6.2) — the splitter reads a
>   bundling row's cells from its increments alone, so the row's own cells were
>   silently dropped, and which of the two an author meant is not the
>   importer's to guess; a story row is materialized for every S-id
>   the worklog references (`V-` rows are exempt by definition) **in the

### 2. `docs/v0-spec.md` §6.2 — the `import` cell

Appended at the end of the cell (`docs/v0-spec.md:2433`). Before, the cell's closing
sentence:

> A comment that opens and closes on **one line** is that one line's block, and a heading or a row written on it is not hidden by it: the reader's heading grammar requires the line to begin with `## ` and its row grammar a leading `\|`, so `<!-- ## tasks -->` is read as neither and keeps the refusal it already meets. |

After (the same sentence, then the new clause, the cell's closing `|` moving to the
end):

> A comment that opens and closes on **one line** is that one line's block, and a heading or a row written on it is not hidden by it: the reader's heading grammar requires the line to begin with `## ` and its row grammar a leading `\|`, so `<!-- ## tasks -->` is read as neither and keeps the refusal it already meets. **A worklog row may carry increments or its own commit cells, never both** (amendment `worklog-mixed-increments-shape-is-refused`): a row with a non-empty `increments[]` **and** a non-empty top-level `commits` or `gate` is refused — a `usage` refusal at exit 1, the whole import aborted before any row is written — the message naming the epic, the story, the row's **1-based position in the corpus's worklog section** and **both** offending field names, every corpus-supplied value **bounded** (§11.1). The refusal precedes the split, which is the point: the splitter builds one episode per increment from that increment's own cells, so a bundling row's top-level cells reached no episode and no column, and the loss was invisible to `verify` afterwards — nothing downstream can report a value no column holds. Refusal rather than a merge is deliberate: merging would have to place the top-level cell first or last among the increments, and that choice moves `seq` order and, through git-first dating, the resolved dates of its neighbours — a question the corpus author can answer and the importer cannot. **No new refusal token**: the row decodes correctly and the mistake is a field combination, which is what `usage` already names at this door for a criterion carrying one field under two names, for a `future_increment` naming no epic, and for a commits cell matching none of the three forms; `format` stays the readers' token for a corpus that cannot be read as data. The rule sits at the **verb** and not in a reader because it is a property of a decoded row; the md-table reader cannot express an increment at all, so the shape is reachable only from a JSON corpus. |

### 3. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: "revision 3.125" → the next revision. The history's closing line
"(rev 3.125) → this revision." (`docs/v0-spec.md:1370`) becomes, in the established
shape (`<prev>` being the revision this one follows):

> (rev \<prev\>) → a worklog row that mixes increments with its own cells is refused:
> the importer splits a bundling row into one episode per increment and reads each
> episode's commits and gate from that increment alone, so a row that carried
> `increments[]` **and** its own top-level `commits` or `gate` had those cells read by
> nothing — not merged, not warned about, not stored — and the loss was invisible
> afterwards, because nothing downstream can report a value no column holds. §10.1's
> whole normative sentence on the shape said only that bundling rows "are split", and
> §6.2 specified every commit cell's handling without ever addressing two commit sources
> on one row; the spec was silent, so the door guessed. It now **refuses**: the check
> runs in the resolver before the split, aborting the whole import before any row is
> written, and the message names the epic, the story, the row's 1-based position in the
> corpus's worklog section and **both** offending field names, every corpus-supplied
> value bounded. Refusal rather than a merge is the decision and not an omission: a
> merge must place the top-level cell first or last among the increments, and that
> choice moves `seq` order and, through git-first dating, the resolved dates of its
> neighbours — a question the corpus author can answer and the importer cannot. **No new
> refusal token**: the row decodes correctly and the mistake is a field combination,
> which is what `usage` already names at this door for a criterion carrying one field
> under two names, for a `future_increment` naming no epic and for a commits cell
> matching none of the three declared forms, while
> `format` stays the readers' token for a corpus that cannot be read as data. The
> rule sits at the verb rather than in a reader because it is a property of a decoded
> row — and the md-table reader cannot express an increment at all, so the shape is
> reachable only from a JSON corpus. A row with no increments keeps its own cells, a row
> with increments and nothing else splits exactly as before, and no date rule, ordering
> rule or seq assignment changes. No schema change, no new verb, no new flag, no
> exit-code change, no `verify` rule (`worklog-mixed-increments-shape-is-refused`, §6.2,
> §10.1; task **#240**, from the 2026-08-31 import-verification round)
> (rev \<next\>) → this revision.

## Riders — checked rather than assumed

- **`docs/v0-test-design.md`** (revision 72 at drafting, `docs/v0-test-design.md:3`; the
  family's highest id is `TC-IMP-115` at `docs/v0-test-design.md:4095`). One row in the
  `TC-IMP` table, under a new behavior heading `A worklog row that mixes increments with
  its own cells`:

> | TC-IMP-118 | this reference §10.1 / A worklog row that mixes increments with its own cells | contract | cli | JSON corpus whose worklog row carries one `increments[]` entry **and** a top-level `commits` and `gate` → `import` → `{"code":"usage"}`, exit 1, no row written, the message naming the epic, the story, the row's 1-based position and **both** field names; the same corpus with the top-level cells removed imports green with one worklog row per increment | spec:§6.2, §10.1; #240 |

  Header revision 72 → next with the landing date; §13's counts are recomputed
  by `scripts/check-test-design.py`, never by hand.
- **`docs/v0-entity-state-reference.md`: no change** — checked rather than assumed: the
  refusal writes nothing, and no entity moves between states.
- **`docs/migration-guide.md`: no change** — checked rather than assumed. The guide
  already tells an md-table author to split bundled increments per row or author in JSON
  (`docs/migration-guide.md:90-91`, `:188-189`), and it nowhere describes or recommends
  the mixed shape this refuses.
- **`scripts/check-doc-links.sh`** runs at landing; these deltas add no relative links.

## Evidence

The design is the one adopted in
`docs/research/2026-09-02-importer-defect-batch-options.md`:

- **§2** — the code path re-derived, the live reproduction (exit 0, one row, the
  top-level `gate` stored nowhere) and the observation that no `warnf` sits anywhere
  near the split.
- **§2.1** — the spec's silence on the combination, in both §10.1 and §6.2, and
  `TC-IMP-31`'s fixture.
- **§2.2 A** — the adopted option, including its stated downside (a corpus that carries
  both today gets a hard failure rather than a silent drop).
- **§2.2 B, C** — the two rejections: the merge and its unanswerable ordering question,
  and the precedence-plus-warning that leaves the data loss standing behind a line of
  stderr.
- **§4** — the refusal-token vocabulary this proposal chooses `usage` from, and the
  exit-1 convention every importer refusal follows.

## Status

Status: **drafted 2026-09-02; design ruled by the owner 2026-09-02 (option A of the
options research); accepted 2026-09-02; applied 2026-09-02 — spec revision 3.127,
test-design revision 74, applied in the commit that cites #240; its hash is recorded
here by the bookkeeping commit that follows it** · task **#240** ("Importer: a
worklog row bundling increments[] silently discards its own top-level commits/gate"),
homed to epic `pilot-rework` (story S2) · review tier **FULL** (plan §5, D-EP7)

The owner's ruling of 2026-09-02, recorded here in English by meaning: **option A is
adopted — refuse the mixed shape**. Option B (merge the top-level cell in as an implicit
extra increment) was declined because it requires an ordering decision nothing in the
spec or the code answers, and option C (keep today's precedence and warn) was declined
because the data loss survives it. Where a corpus is ambiguous, the owner chose
refusal-and-ask-the-author over the tool guessing.

## Drafter's notes

1. **The token differs from the one the drafting brief suggested, deliberately.** The
   brief proposed reusing `format`; the door's own usage argues for `usage`, and §"What
   changes" item 2 sets out the three precedents. Both are existing tokens, so nothing
   about "no new token" is at stake — but a corpus author matching on `code` should read
   `format` as "the reader could not read this file" and `usage` as "the row was read,
   and its fields contradict each other". This is the owner's to overturn in one word if
   the reading is unwanted; the code and the test row then change together.
2. **Landing order.** These three S2 amendments land in sequence; the applier assigns
   3.126 / 3.127 / 3.128 in landing order and the matching test-design revisions and
   `TC-IMP` ids contiguously from the then-current highest (`TC-IMP-115` at drafting).
   The §6.2 delta above is an **append** to the `import` cell, so if a sibling lands
   first the anchor is that sibling's final sentence, not the one quoted here.

## Application addendum (2026-09-02)

Applied 2026-09-02 — 4 files edited and 1 added: `docs/v0-spec.md`,
`docs/v0-test-design.md`, `internal/verb/import_dates.go`, this proposal, plus
the new `internal/verb/import_mixed_shape_test.go`. The citations below are the
**landed** ones, re-derived from the edited files after the edits.

1. **Re-anchoring: two of the three Before blocks moved, one materially.** The
   sibling `import-tasks-refuse-a-repeat-corpus` (#239) landed first and took
   revision 3.126, so this amendment took **3.127**, not the 3.126 the drafted
   "next" left open, and its history entry follows rev 3.126 rather than
   rev 3.125. The **§6.2 delta's anchor changed**, exactly as the drafter's
   landing-order note anticipated: the `import` cell's final sentence at
   landing was #239's "There is **no override flag**: a corpus that should land
   is a different corpus…", not the drafted one-line-HTML-comment sentence, so
   the new clause was appended after **that** sentence. The §10.1 Before block
   still matched verbatim — #239's two new clauses landed further down the same
   bullet (`docs/v0-spec.md:3437-3446` at its landing) and did not touch the
   split sentence — and it was re-derived against the current file before the
   edit. Line numbers moved throughout; the drafted ones are stale by
   construction and are superseded by the list below. One rider's text also
   changed at landing: the drafted `TC-IMP-118` row carried a green half ("the
   same corpus with the top-level cells removed imports green…"); the landed
   row cites `TC-IMP-31` for that half instead of restating it, matching the
   test choice item 7 records — the drafted wording is superseded, not
   silently dropped.
2. **Spec: revision 3.127.** `docs/v0-spec.md:13` reads "DRAFT, revision 3.127
   — for owner review."; the history entry opens at `:1403`
   (`(rev 3.126) → a worklog row that mixes increments with its own cells is…`)
   and the history's closing line `(rev 3.127) → this revision.` is at `:1433`.
   §10.1's new clause runs `:3434-3439`, inside the importer-obligations bullet
   whose first line is `:3432`, between "are split" and "a story row is
   materialized". The §6.2 `import` cell is the single table line at `:2496`,
   its new clause appended at the end after #239's. `docs/v0-entity-state-reference.md`
   and `docs/migration-guide.md` were re-checked and need none, for the reasons
   the Riders section states: the refusal writes nothing and moves no entity,
   and the guide already tells an md-table author to split bundled increments
   or author in JSON.
3. **Test-design: revision 74.** `docs/v0-test-design.md:3` reads "Revision 74,
   2026-09-02."; the revision-74 paragraph opens at `:1230`; row `TC-IMP-118`
   landed at `:4142`, in the position revision 73 reserved for it — between
   `TC-IMP-117` (`:4141`) and `TC-IMP-120` (`:4143`). `TC-IMP-119` stays
   reserved for the remaining sibling. §13's figures, recomputed by
   `scripts/check-test-design.py` and never by hand, read **1830 cases** /
   `contract` 1604 at `:4429-4430` and `TC-IMP | 119` at `:4444`.
4. **Code.** The guard is the first statement of `resolveWorklog`'s row loop
   (`internal/verb/import_dates.go:388`, the loop now indexed): the refusal is
   at `:393`, ahead of the `splitIncrements` call it protects, and the
   function's doc comment names the mixed shape among its fatal errors. The
   predicate is the new helper `mixedWorklogCells` (`:421`), extracted rather
   than inlined so `resolveWorklog` gains one branch and not four — `make lint`
   stayed at 0 issues. It returns only the cells actually present, so the
   message names `commits`, `gate`, or `commits and gate`. Every
   corpus-supplied value in the message rides `bounded` (§11.1's argv tier);
   the row's 1-based position is the loop index, not corpus-supplied, and is
   printed whole. `internal/schema/ddl.sql` was **not touched** and
   `splitIncrements` is unchanged.
5. **One shape decided at application, inside the accepted design.** The
   JSON-only reachability is stated **in a code comment** on
   `mixedWorklogCells` rather than left implicit: the surrounding file's style
   is to say why a door sits where it does (`checkCommitsShape`'s comment is
   the local precedent), and the fact is what justifies the rule living at the
   verb instead of in a reader.
6. **Tests.** New file `internal/verb/import_mixed_shape_test.go`:
   `TestImportRefusesIncrementsWithTopLevelCommits` (`:84`) and
   `TestImportRefusesIncrementsWithTopLevelGate` (`:91`), both TC-IMP-118, over
   the shared fixture builder `mixedCorpus` (`:26`) and the shared assertion
   `assertMixedShapeRefused` (`:44`). The offending row is the corpus's
   **second** worklog row, so `worklog row 2` is asserted against a locator
   that cannot be reached by accident; the assertions cover the `usage` code,
   exit 1 (`refusal`), the epic, the story, the locator, the field named — and
   the field **not** named, the `gate`-only leg requiring that `commits` is
   absent from the message. The three assertions the exit code cannot make are
   the zero counts of `worklog`, `tasks` and `epics` after the refused batch:
   the whole corpus, not merely its worklog, reached no column.
   **Both legs were measured red against the un-guarded resolver**: with the
   condition disabled they fail with "want the `usage` refusal, got &lt;nil&gt;"
   — exit 0, which is the silent-drop shape itself and not a different failure.
7. **The green control is cited, not duplicated.**
   `TestImportStructuralAndLegacy` (`internal/verb/import_test.go:332`) already
   imports a worklog row bundling two increments with no top-level cells, and
   `assertStructural` pins INV-444's two split rows; it passed unchanged. No
   existing test was edited, and the full suite passed both before and after.

**Gates at landing.** `go build ./...` exit 0; `go vet ./...` exit 0;
`go test ./...` exit 0; `gofmt -l internal/` exit 0 (no file listed);
`make lint` exit 0 (0 issues); `make gates` exit 0 — which includes
`scripts/check-test-design.py` (1830 cases) and `scripts/check-doc-links.sh`;
`bash scripts/check-doc-links.sh` exit 0 ("all relative links resolve");
`./bin/selftracked verify` exit 0, reporting `verify full: 0 violation(s),
19 advisory`.

**Verification.** A FULL-tier critic round is owed at landing per plan §5 /
D-EP7; the evidence belongs on the tracker's story S2 of epic `pilot-rework`.
