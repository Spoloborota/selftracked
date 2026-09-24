# Which tracked prose the #309 citation gate checks (task #343)

## Question

`docs/research/2026-09-24-309-size-gate-cases.md:437-599` ("Citation half:
scope options and verdict") already measured the corpus and recommended
option (i) — exempt historical documents (`docs/research/*.md`, applied
proposals) as point-in-time snapshots, check living prose (spec family,
ADRs, core instruction files, unapplied proposals) and every Go `//`
comment unconditionally. The owner asked (task #343,
`.selftracked/dump.sql` — task title quoted in `strk show 343`) for the
option that makes the work better, more efficient and higher quality
without over-engineering, and for how each option affects future work.
This document does not redo the 309 document's counts (as instructed); it
adds: who actually follows a citation and whether a stale one there is
harmful, a churn estimate from git history, two cheap hybrids (vi, vii)
the 309 document named but did not measure, and an implementation-size
read.

## What citations are for

A `path:line` citation in this corpus does one of two jobs: it lets an
agent jump straight to the code or prose that backs a claim (the working
habit `.claude/CLAUDE.md`'s "Naming files to me" rule also imposes on
chat), or it anchors a design rationale to the exact lines that justified
it at the time the rationale was written. The second job is inherently
a snapshot — `.claude/CLAUDE.md:88-91` already treats *numbers quoted from
the database* the same way (`as of dump <sha12>`), and this repository's
own amendment-flow non-negotiable treats an applied proposal as a closed
record: "no parallel tree" (`.claude/CLAUDE.md:29`, `openspec/README.md`'s
inline-delta rule). A citation inside a closed record is therefore
evidence of what was true *then*, not a promise that it stays true at
every future `HEAD`.

## Who follows citations, and where (works out #343 item 1)

**Cross-reference count.** 70 of 172 proposals under `openspec/changes/`
cite `docs/research/*.md` at all; only 25 of those 172 cite a research
document with a specific `:line` (`grep -c` over `openspec/changes/*/
proposal.md`). All four ADRs under `docs/decisions/` that cite research
documents (`docs/decisions/0002-the-governance-apparatus-is-the-method-
not-the-product.md:65-66`, `docs/decisions/0003-the-review-tier-follows-
the-riskiest-object.md:16,64`, `docs/decisions/0004-the-tier-rule-is-
executable-from-tracked-files.md:11,84,86-87`) cite the **whole document**,
never a line inside it. The spec family's 15 `docs/research/` mentions in
`docs/v0-spec.md` are the same shape. So the read path that matters most —
a living document or a proposal citing a research document as evidence —
almost never depends on a line number inside that research document; it
depends on the document existing and being dated, which
`docs/research/README.md`'s `research` class contract already guarantees
("durable, tracked, non-ephemeral" — cited in
`docs/research/2026-09-24-309-size-gate-cases.md:451-453`) and which the
size-gate document's `verify` (R3) reading already checks ("every linked
research artifact resolve **on disk**" — same lines). A stale `path:line`
*inside* a research document is therefore low-harm by construction: no
measured caller dereferences it at that precision, and every caller that
does read the document reads it as a dated snapshot, consistent with
`.claude/CLAUDE.md:88-91`.

**Evidence for the opposite risk (a genuinely open document with a stale
pointer).** Spot-checking the ten proposals whose `Status:` line reads as
unapplied ("proposed", "drafted, not accepted", "drafted, not ratified",
"drafted") but that also carry large stale citations into the pre-split
`internal/verb/tasks.go` (see churn section) found that **all ten** in
fact carry a filled `## Application addendum` (e.g.
`openspec/changes/a-given-flag-carries-text/proposal.md:1034`, dated
2026-08-29, against a `Status:` line at
`openspec/changes/a-given-flag-carries-text/proposal.md:86` that was never
updated after landing). This reproduces, on fresh material, exactly the
false-positive trap `docs/research/2026-09-24-309-size-gate-cases.md:167-
174` already named (naive `Status:`-only matching misreads ~15% of applied
proposals as unapplied) and confirms empirically that the addendum-first,
three-tier read the 309 document specifies for the size half
(`docs/research/2026-09-24-309-size-gate-cases.md:382-402`) is not
optional for the citation half either: it is the same classifier, reused,
and it is what correctly keeps these ten out of the citation gate's living
scope.

## Churn cost per option (item 2)

**Baseline.** 638 commits landed in the last 60 days (`git log --since="60
days ago" --oneline`), of which 134 touch at least one `*.go` file. Of
those 134, 107 also touch a living document (`docs/v0-*`, `.claude/**`,
`docs/decisions/*.md`, or the repo-root contract files) in the *same*
commit — this project's working habit already keeps code and living-prose
edits together roughly 80% of the time. Only 27/134 (≈20%, ≈2.5/week)
touch Go code with no living-doc edit alongside.

**Files living prose actually cites, and their churn.** Living documents
plus Go `//` comments cite exactly 21 distinct `.go` files today (`docs/
v0-*.md`, `docs/decisions/*.md`, Go comments; counted directly, regex from
`docs/research/2026-09-24-309-size-gate-cases.md:222-225`). Several of
those files are high-churn: `internal/verb/dict.go` (20 commits/60d),
`internal/verify/verify_test.go` and `internal/verb/pipeline.go` (17
each), `internal/verb/criteria.go` (12), `internal/load/verb.go` (11).
Despite that churn, **every exact-repo-relative citation from a living
document or a Go comment into these 21 files resolves today** — checked
directly against each file's current line count. The 15 living-class
citations that fail a strict repo-relative resolve are not line drift at
all: every one is a missing path component (a basename with no
directory, e.g. `epics.go:447-452` meaning
`internal/verb/epics.go:447-452`; or a leading dot stripped by the regex's
`[A-Za-z0-9_]` first-character class, e.g. `claude/CLAUDE.md:52-53`
meaning `.claude/CLAUDE.md:52-53`, `docs/decisions/0004-the-tier-rule-is-
executable-from-tracked-files.md:51`). Verified against the real files:
`internal/verb/epics.go` is 529 lines (cite 447-452 fits),
`internal/verb/tasks_status.go` is 547 lines (cite 403 fits),
`.claude/CLAUDE.md` is 92 lines (cite 52-53 fits), `.selftracked/dump.sql`
is 3037 lines (every cited line in `docs/v0-residue-spec.md` fits). Zero
of the 15 are stale content; all 15 are a citation-form nit.

**The one large break event.** `internal/verb/tasks.go` shrank from a
pre-split monolith to 196 lines around 2026-09-15 (`git log --format="%ad
%H" -- internal/verb/tasks.go` shows the split commits that date; the file
was split into `tasks_create.go`, `tasks_edit.go`, `tasks_list.go`,
`tasks_show.go`, `tasks_status.go`). This single refactor produced the
232-citation break the 309 document attributes to it
(`docs/research/2026-09-24-309-size-gate-cases.md:518-519`), and it lives
entirely in historical documents — the ten "unapplied-looking" proposals
that cite the old `tasks.go` at three- and four-digit line numbers are, as
shown above, all applied/closed records once the addendum is checked.

**Expected weekly forced-fix count:**
- **(i) living + all Go comments:** ~0/week from genuine line drift (none
  observed despite months of heavy churn in the 21 cited files); an
  occasional (sub-weekly, ≈0.35/week at the observed 3 Go renames/60d)
  forced fix only if a rename or split happens to hit one of the ~21
  files a living document cites — an event, not a steady tax, and exactly
  the case where forcing a same-commit citation update is the right
  behaviour (the author is already touching that file).
- **(ii) everything:** unbounded and bursty, not a steady weekly rate —
  one refactor (the `tasks.go` split) broke 232 citations in a single
  commit, all inside closed proposal records that non-negotiable 1 treats
  as "no parallel tree." Fixing them is itself a bookkeeping precedent
  this corpus has never set, and the next equivalent refactor repeats it.
- **(v) diff-only:** ~0/week by construction (only newly added citations
  are ever checked), but for the wrong reason — it freezes today's 439
  breaks permanently rather than bounding the check to a stable class, and
  needs the gate to become base-ref-aware, which no other `make gates`
  gate is (`Makefile:180`; `scripts/check-doc-links.sh:1-9` runs against
  the working tree only, the pattern every other gate in this list
  follows).

Net: (i) forces the right behaviour (fix a citation in the same commit
that moved the code, because the churn and the citation surface overlap
80% of the time already) at close to zero ongoing cost; (ii) forces noise
at unpredictable, large-batch cost; (v) forces nothing, ever, for the
existing corpus.

## Cheap hybrids (item 3)

**(vi) Living checked for path+line; historical checked for path-existence
only.** This is exactly what option (i) already does for the historical
side (nothing) with one addition: fail a historical citation whose *path*
doesn't exist by any name. Measured: 30 historical citations
(17 in `docs/research/*.md`, 13 in proposals) name no matching file by any
basename anywhere in the tracked tree — close to the 309 document's "29
no matching file" figure (a same-day, same-direction recount). Sampling
these 30 shows they are overwhelmingly **not** repo drift: they cite
documents that were never part of this tracked repository at all
(cited from `docs/research/2026-09-03-pilot-rework-scope-after-plugin-and-
telemetry.md:26-328`) or an upstream dependency's source
(`v1.54.0/conn.go:875`, from `docs/research/2026-09-06-adopter-
observations-triage.md:92`) or, like the living-scope nits above, a
leading-dot strip (`golangci.yml:57-64` meaning `.golangci.yml:57-64`, in
`openspec/changes/an-html-comment-is-data-to-the-reader/proposal.md:983`).
None of the sampled 30 is a case where a reader today would be misled
about this repository's own code. Turning this on would immediately fail
30 closed records for a benefit that spot-checking shows is mostly noise,
and — same objection as option (ii), just at 1/15th the size — repairing
it touches closed proposals `.claude/CLAUDE.md:29` treats as closed. **Not
recommended**: it buys almost nothing (vi's "worst breakage" catch mostly
surfaces citations to material outside this repo's tracked set) at the
same structural cost (ii) was rejected for.

**(vii) (i) plus a self-dating convention for new research documents (cite
`path:line` "as of `<sha>`" once at the top).** No machine enforcement
follows from this (the gate would still need the `path@sha:line` rewrite
of option (iii), rejected in the 309 document as the highest-cost option
for a benefit `#309`'s stated HEAD-only scope doesn't ask for) — it is a
documentation habit, not a gate-scope decision. It also duplicates ground
`.claude/CLAUDE.md:88-91`'s "as of dump `<sha12>`" convention and this
repository's dated-filename convention already cover: every research
document's own filename carries a date, and `git log --follow` on it
gives the exact commit if anyone needs the precise state a citation inside
it assumed. Adding a second, citation-scoped dating convention on top is
marginal process weight for a problem the measurement above (item 1) shows
is not actually occurring — no caller was found dereferencing a research
document's internal `path:line` at fine grain. **Not recommended as part
of #309's scope decision**: it is a separate, optional authoring habit the
owner can adopt independently of how the gate is scoped, and adopting it
now would be over-engineering against a risk this document did not find
evidence for.

## Implementation size of the recommended option (item 4)

The closest existing gate, `scripts/check-doc-links.sh`, is a direct
precedent for shape: `git ls-files` determines the tracked set (never a
directory walk, so a new file under an exempt-by-class directory needs no
gate edit — `scripts/check-doc-links.sh:34-38`), it refuses rather than
false-greens when it cannot determine that set
(`scripts/check-doc-links.sh:22-30`), and it plugs into
`Makefile:180`'s `gates` target as one more `.PHONY` step. #309's citation
half needs the same shape plus one classifier: for each tracked `*.md`
file under `openspec/changes/*/proposal.md`, apply the addendum-first
three-tier read case 3's own marker section already specifies
(`docs/research/2026-09-24-309-size-gate-cases.md:382-402`) — an
`## Application addendum` header followed by non-"reserved" content marks
applied (skip); its absence or "reserved" content falls through to the
Status-text keyword list, scoped to the `Status:` line only. Every other
class is a static path-prefix rule (`docs/research/` and applied-proposal
paths skipped; `docs/v0-*.md`, `docs/decisions/*.md`, the repo-root
contract files, `.claude/**`, `openspec/README.md`,
`docs/migration-guide.md`, unapplied `openspec/changes/*/proposal.md`, and
every `*.go` file's `//` comments checked). This is the same
classification mechanism case 3 already requires #309 to build for the
size half — one script, one classifier, both halves, as the 309 document's
summary table already notes (`docs/research/2026-09-24-309-size-gate-
cases.md:606`).

**One-time repair needed to go green under (i):** 15 living-class
citations (all format nits — a missing directory prefix or a stripped
leading dot; see churn section for the full accounting: `docs/v0-
entity-state-reference.md:1435,4307,4318`, `docs/v0-residue-spec.md:345,
537,571,606,644,670,672,674,676`, `docs/v0-spec.md:1167`,
`docs/decisions/0004-the-tier-rule-is-executable-from-tracked-files.md:15,
51`). None require re-deriving a line number from scratch; every fix is
adding the missing prefix the file already sits at. This is lower than
the 309 document's own "14" estimate because that count used a stricter
definition scoped to `.go`-only targets in `living:spec`; the 15 here
covers every extension including the two ADR citations, over the same
living scope.

**Amendment needed: no.** Option (i) touches no rule `openspec/README.md`
or `.claude/CLAUDE.md` currently states — neither document promises a
dated document's citations stay accurate forever, and (i) is, if
anything, a mechanical enforcement of the "as of dump" snapshot idea
already written at `.claude/CLAUDE.md:88-91`. This matches the 309
document's own conclusion for the citation half
(`docs/research/2026-09-24-309-size-gate-cases.md:508-509`); nothing found
in this document's fresh measurement changes that.

## Verdict

**Recommended: option (i)** — exempt `docs/research/*.md` and applied
proposals (via the addendum-first classifier shared with #309's size
half); check the spec family, ADRs, the core contract files, `.claude/**`,
unapplied proposals, and every `*.go` `//` comment, all for exact
repo-relative `path:line` resolution. One-time repair: **15 citations**,
all cosmetic (missing directory prefix or stripped leading dot), zero
genuine line drift found anywhere in the living scope despite months of
heavy churn in the files it cites. Expected weekly churn: **effectively
0 forced fixes**, with an occasional (sub-weekly) fix only when a rename
or split hits one of the ~21 `.go` files living prose currently cites —
and that fix is the correct, same-commit behaviour, not noise. No
`openspec/README.md` or `.claude/CLAUDE.md` amendment is needed.

The two hybrids (vi) and (vii) both lose on the owner's stated
criterion — better, more efficient, without over-engineering: (vi)
reintroduces (ii)'s "edit a closed record" cost at smaller (30-citation)
but still real scale, for a catch that sampling shows is mostly citations
to material outside this repository rather than genuine drift; (vii) adds
a second dating convention that duplicates one this repository already
has (`.claude/CLAUDE.md:88-91`) and answers a caller pattern (line-precise
reads of a historical document) this document's item-1 measurement did
not find evidence for. Neither is a close enough call to bring to the
owner as a trade-off; both dissolve under this measurement the same way
cases 1 and 2 of the 309 document dissolved.
