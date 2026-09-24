# #309 size-gate: the three scope-note cases

as of dump: `HEAD` `5266090` (`git rev-parse HEAD`). All corpus measurements
in this revision are read with `git show HEAD:<path>` rather than the
working tree: this session's own fixer is applying a ratified amendment
concurrently (`docs/v0-spec.md`, `openspec/changes/the-journal-record-
names-its-shape/proposal.md` and `openspec/changes/the-tracker-arrives-as-
a-plugin/proposal.md` carry uncommitted edits at the time of this revision)
and `HEAD` is the stable base. Under that base,
`the-journal-record-names-its-shape` is still **not applied** — it is
mid-application in the working tree but not yet committed.

## Question

Task #309 (epic `process-review`, story S9) builds one `make` gate with two
halves: a citation half (every `path:line` in tracked prose and Go `//`
comments resolves at HEAD) and a size half (every `openspec/changes/<name>/
proposal.md` is within its size-class ceiling). The 2026-09-17 scope note on
`#309` says the size half cannot be built until three cases are decided:

1. Pre-cap proposals (added before the size cap entered
   `openspec/README.md` on 2026-09-06) are far above the ceiling — exempt by
   date or by allowlist?
2. Applied proposals corrected in place by a later critic round can
   legitimately end above the cap after application.
3. `openspec/README.md` currently describes the size check as a one-time
   step "before the applying commit," not a standing gate; a standing gate
   needs either that wording amended or its scope limited to unapplied
   proposals.

This document works the three cases against the corpus, git history and
prior rulings, and reports a verdict — DISSOLVED or SURVIVES — for each.

## Measurements

### Size-class ceilings

`openspec/README.md:9-26` (added by commit `e31c71b` "Instruction surface:
the proposal size classes move to openspec/README.md…", 2026-09-06
20:14:32 UTC, itself the applying commit of
`openspec/changes/a-proposal-declares-its-size-class/proposal.md`):

- light — at most 4096 bytes
- full — at most 16384 bytes
- checked by `wc -c openspec/changes/<name>/proposal.md`, "before the
  applying commit"

The originating proposal (`openspec/changes/a-proposal-declares-its-size-
class/proposal.md:41-42`) states explicitly: "the class checked
mechanically rather than self-declared" — but the fix-batch commit that
worded the byte values into `openspec/README.md` (`ecaef71`, message body)
says in its own words: "Nothing mechanically enforces the ceiling yet -
that half is carried to the owner." So the README's "checked by a command"
sentence has, from the moment it was written, described a manual per-
proposal step, never a standing gate; #309 is that carried-over half.

### Corpus counts

172 `proposal.md` files under `openspec/changes/*/`, measured per file for
size, git first-add date, and Status-section text.

Split by the 2026-09-06 cap date (`git log --diff-filter=A --date=short`,
first-add date of each `proposal.md`):

| | count |
|---|---|
| pre-cap (first added before 2026-09-06) | 148 |
| post-cap (first added on/after 2026-09-06) | 24 |

Over the 16384-byte full ceiling (`os.path.getsize`, current HEAD content):

| | over 16384 |
|---|---|
| pre-cap | 57 |
| post-cap | 2 |

The 2 post-cap over-ceiling files are exactly the two the scope note names:
`the-binary-keeps-a-journal-of-every-invocation` (16402 B) and
`the-pre-write-divergence-check-reads-from-one-instant` (16469 B) — 18 and
85 bytes over, not "far above." The 57 pre-cap over-ceiling files range up
to 102285 bytes (`verify-gains-an-install-partition-and-the-schema-moves-
to-2`), i.e. genuinely "far above" — a different scale of overage from the
two post-cap cases.

### Status-section presence and phrasing — corrected

**Correction to this document's first revision:** the first pass tested
Status text only for the exact two-word substring `"not applied"`, which
misses `"not yet applied"` (a distinct string — `"not applied"` is not a
substring of it) and every other unapplied phrasing below. Two further
defects compounded it: (a) an inline bold `Status: **…**` paragraph with no
`## Status` heading was invisible to the heading-only scan, and (b) several
proposals' top-of-file `Status:` line is stale — written at drafting time
and never updated after the proposal was actually applied, so the true
signal lives in a later `## Application addendum` section, not the top
line. This section replaces the original tally with a corrected,
hierarchical read.

**Unapplied phrasings found in the corpus** (`grep -rniE` over all 172
files at `HEAD`):

- `"not applied"` (e.g. `the-hook-prints-the-contract-sections/
  proposal.md:330`, `the-journal-record-carries-correlation/
  proposal.md:393` — both at `HEAD`)
- `"not yet applied"` — two distinct forms: `"**ACCEPTED 2026-09-08; not
  yet applied**"` (the eight schema-pack proposals of task #309's own
  corpus, e.g. `tasks-carry-their-story/proposal.md:396`,
  `criteria-carry-their-commits/proposal.md:324-325`,
  `link-and-show-take-a-story-reference`, `r13-watches-the-standalone-
  task`, `link-carries-a-note`, `show-prints-the-gate-and-the-block`,
  `the-contract-says-when-a-link-is-made`, `stories-link-their-artifacts`)
  and `"· **not yet applied**; the application addendum at the end is
  reserved and is filled at landing"` (a ~20-file boilerplate used by an
  earlier proposal generation, e.g. `a-given-flag-carries-text/
  proposal.md:91`) — **the second form is, in every instance checked,
  stale**: the file's own `## Application addendum` section is filled with
  a real applying commit, meaning the proposal *is* applied and the top
  line was simply never revisited (see "hierarchical read" below).
- `"drafted, not ratified"` (`the-projection-escapes-the-reference-it-
  prints/proposal.md:69`, `the-dictionary-door-refuses-the-glyphs-the-
  projection-escapes/proposal.md:58`, `the-link-door-refuses-the-glyphs-
  the-projection-escapes/proposal.md:76`) — same staleness: all three have
  a filled Application addendum.
- `"unratified"` / `"unapplied"` as free-standing adjectives, in two of the
  132 originally-uncategorized files, but in both cases describing
  something *other* than the proposal's own status (an unrelated draft
  design choice, an unrelated env-var), not a self-declaration — a
  reminder that whole-file keyword matching is unsafe regardless of the
  phrase list's completeness.
- `"Pending owner review"` (`s0-minimal-package/proposal.md:48`) — also not
  a self-declaration of "unapplied": the same sentence continues "The
  change is applied because leaving the tree in the reviewed state
  would…" — pending *ratification*, already applied to the tree.

**Hierarchical read used to re-derive ground truth**, in priority order:
(1) a filled `## Application addendum` section (present in 51/172 files;
checked all 51 — none is still a "reserved" placeholder, all cite a real
applying commit) outranks any top-of-file Status text; (2) failing that, a
backtick-quoted mention of the proposal's own name in `docs/v0-spec.md`'s
revision-history chain at `HEAD` (adjacent to a `(rev N.N)` marker or
preceded by "amendment") — 90/172 files; (3) failing that, the nearest
`## Status` heading or inline bold `Status:` paragraph, keyword-matched
for the phrasings above — 31/172 files (20 applied, 11 not).

**Corrected totals**, 172 proposals at `HEAD`:

| verdict | count | source split |
|---|---|---|
| APPLIED | 161 | 51 addendum-filled, 90 spec-revision-history, 20 status-text |
| NOT-APPLIED | 11 | all 11 via status-text (no addendum, no spec mention) |

The 11 not-applied: the eight `"ACCEPTED 2026-09-08; not yet applied"`
schema-pack proposals (`criteria-carry-their-commits`, `link-and-show-
take-a-story-reference`, `link-carries-a-note`, `r13-watches-the-
standalone-task`, `show-prints-the-gate-and-the-block`, `stories-link-
their-artifacts`, `tasks-carry-their-story`, `the-contract-says-when-a-
link-is-made` — all added 2026-09-07), plus `the-hook-prints-the-contract-
sections` (2026-09-05), `the-journal-record-carries-correlation` and
`the-journal-record-names-its-shape` (both 2026-09-17). **Every one of the
11 is post-cap by date** (the-hook-prints-the-contract-sections at
2026-09-05 predates the cap commit by one day but is grouped with the
post-cap cohort below because it is unapplied, not because of its date —
see the corrected Case 1 verdict).

**Measured cost of the original bug, so the correction is falsifiable:** a
naive scan of the *whole file* (not just the Status section) for any of
the unapplied phrasings above, applied to the 161 files this corrected
read calls APPLIED, misflags 25 of them (15.5%) as unapplied — every one
of those 25 has a filled Application addendum that the naive scan doesn't
consult. Scoping the naive scan to the `## Status`/inline-`Status:` block
only (the original document's actual method) still produces the specific
false read the coordinator flagged: `criteria-carry-their-commits` and its
seven schema-pack siblings were read as "applied" because the two-word
substring `"not applied"` does not match inside `"not yet applied"`, even
though the correct Status-block text is present and unambiguous once
matched with the right phrase list.

Task `#341` independently found (2026-09-17, `strk show '#341'`): "about
170 proposals, no machine-readable applied marker" — confirming there is
no existing structured field to key off; the hierarchical read above is a
research-time reconstruction, not a claim that such a field already
exists. See "machine-readable applied marker" below for what #309 would
need to encode this mechanically and whether that needs its own
amendment.

### The three named proposals, individually

| proposal | added (UTC) | size | Status text | relative to cap commit (`e31c71b`, 2026-09-06 20:14:32) |
|---|---|---|---|---|
| `the-binary-keeps-a-journal-of-every-invocation` | 2026-09-06 03:21:27 (drafted); ratified 2026-09-06 20:35:05 | 16402 B | applied | drafted **before** the cap text existed; ratified 21 min **after** |
| `the-pre-write-divergence-check-reads-from-one-instant` | 2026-09-06 19:40:24 (drafted); applied 2026-09-06 20:33:57 | 16469 B | applied | drafted 34 min **before** the cap commit; applied 20 min **after** |
| `the-hook-prints-the-contract-sections` | 2026-09-05 22:06:54 | 16415 B | **not applied** | drafted the day before the cap; `#279`'s note (2026-09-17) says it "must be trimmed under 16384 before the applying commit" and names #309 as "the general gate that would catch this, not yet built" |

`git merge-base --is-ancestor` confirms the cap commit is not an ancestor
of either journal-proposal's first-add commit: both were drafted against a
tree that had no numeric ceiling, then ratified/applied within roughly an
hour of the ceiling landing.

### Existing gates (for placement)

`Makefile:` `gates` target chains `build vet test lint fix-check vuln
check-pins check-copies check-hook-fence check-settings-fence
check-doc-links check-test-design test-e2e binaries`. `check-doc-links`
(`scripts/check-doc-links.sh`) is the closest existing gate in shape: it
walks `git ls-files '*.md'`, checks every inline relative Markdown link
resolves, and refuses (exit 1, no false green) when it cannot even
determine the tracked set. It does **not** touch `path:line` citations
(only `](...)` link syntax) or byte-size ceilings, and its scope is
Markdown only, not Go comments. No existing gate checks proposal size or
`path:line` citation resolution — #309's home is a new script
(`scripts/check-<name>.sh` or `.py`, by the existing naming convention)
plus a new `.PHONY` target folded into `gates`, following the two-step
"fixture, then check" pattern every other gate in the Makefile uses.

### Citation half (quick measurement, not the size question)

Definition of "resolves" used here: the literal string preceding `:<N>` is
taken as a path relative to the repository root; it resolves if that exact
path is a file at `HEAD` **and** `N` is at most that file's line count
(checked directly against the working tree, which at the three files
concurrently being modified — see the top of this document — was
confirmed to carry the same citation count as `HEAD`: 2, 29 and 54
respectively; no other tracked file differs from `HEAD`). Regex: a token
matching
`[A-Za-z0-9_][A-Za-z0-9_./-]*\.(go|md|sql|py|sh|json|txt|yml|yaml):\d+(-\d+)?`,
scanned over every tracked `*.md` file (full line) and every tracked `*.go`
file (`//`-comment portion of the line only), via a `grep -noE` pass per
file class followed by the resolution check above.

| | count |
|---|---|
| total `path:line`-shaped citations found | 6022 |
| resolve under the strict definition above | 5267 |
| do not resolve under the strict definition | 755 |

Of the 755 non-resolving citations, a looser fallback (unique-basename
match anywhere in the tracked tree, e.g. a prose mention of `dispatch.go:328`
that means `internal/cli/dispatch.go:328`) accounts for 316 — informal
short-name mentions, not literal repo-relative citations. The remaining
439 do not resolve even loosely: 232 have a basename match but the cited
line exceeds that file's current length (mostly dated research documents
citing `internal/verb/tasks.go` at line numbers in the 900–1500 range
against a file that is 196 lines today — the file was split into
`tasks_edit.go`/`tasks_show.go`/`tasks_list.go`/`tasks_status.go` etc. since
those documents were written, exactly the citation-drift class `#309`'s
scope note already names from the R2 critic round), 168 have 2+ tracked
files sharing that basename (ambiguous, e.g. multiple `README.md`), and 29
name a file that does not exist anywhere in the tree by that basename.

This is a rough pass (a real gate needs to decide whether dated research
documents are exempt as historical snapshots, whether short-name mentions
count as citations at all, and how to break basename ties) — reported here
only to size the citation half's cost, per the task's ask; it is not part
of the size-class verdicts below.

## Per-case options and verdict

### Case 1 — pre-cap proposals far above the ceiling

**Verdict: DISSOLVED**, once the gate's scope is "check only proposals that
are not yet applied" (the scope this case's own options both converge on;
see the combined recommendation below). **147 of the 148 pre-cap proposals
are applied** under the corrected read above; the one pre-cap exception,
`the-hook-prints-the-contract-sections` (added 2026-09-05, one day before
the cap), is itself unapplied and over the ceiling — it is not a
counter-example to this case, it *is* case 3's own motivating example
(`#279`'s note), and an unapplied-only gate correctly flags it rather than
exempting it. So the operative claim is not "zero pre-cap proposals are
unapplied" but "the only pre-cap proposal that is unapplied is precisely
the one the gate is supposed to catch." An "unapplied-only" gate scope
therefore never *exempts* an over-ceiling pre-cap proposal it shouldn't
also be checking — no separate date cutoff or allowlist is needed; the
applied/unapplied distinction subsumes the date question entirely, and
does so more precisely than a date cutoff would (a date cutoff would have
had to special-case this one file anyway to keep catching it, since it
falls on the "exempt" side of any 2026-09-06 boundary). A standalone
date-based exemption would be redundant machinery duplicating what the
applied check already grants for the other 147, and an allowlist would
need hand-maintenance for 57 files with no mechanism to keep it from
silently going stale as new pre-cap-era proposals are (hypothetically)
discovered. Neither survives contact with "scope to unapplied" as the
design already forced by case 3.

### Case 2 — applied proposals corrected in place, legitimately over cap

**Verdict: DISSOLVED**, by the same "unapplied-only" scope. Both named
examples (`the-binary-keeps-a-journal-of-every-invocation`,
`the-pre-write-divergence-check-reads-from-one-instant`) are applied; an
unapplied-only gate does not check them, regardless of by how much they
exceed the ceiling or why. This is not a coincidence specific to these two
— it is the general shape of the problem: the ceiling's own origin
(`openspec/changes/a-proposal-declares-its-size-class/proposal.md`) states
the check exists to keep a proposal's *drafting* lean, not to bound what a
proposal permanently looks like after later critic-round fix batches amend
it in place (a fix batch is not itself required to stay under 16384 bytes
— nothing in `openspec/README.md` or `.claude/CLAUDE.md` says so). Once
size is a drafting-time gate rather than a standing property of the
directory, "grew after application" stops being an exception to carve out
and becomes simply out of scope.

Note the two examples are additionally marginal (18 and 85 bytes over,
against a scope note that used "far above" language belonging to case 1) —
this on its own would have argued for a narrower fix (e.g., a rounding
allowance), but it is moot under the unapplied-only scope: no allowance is
needed because neither is checked at all.

### Case 3 — the README's "before the applying commit" wording vs. a standing gate

**Verdict: SURVIVES as the scope decision that resolves cases 1 and 2**,
then DISSOLVES to one of its own two options once made.

The two options the scope note poses:

**(a) Amend `openspec/README.md`'s wording** to describe a standing gate
that runs at every HEAD, dropping "before the applying commit." Consequence:
the gate must then check every proposal.md unconditionally, which reopens
cases 1 and 2 — 57 pre-cap files (up to 102 KB) and the 2 applied post-cap
files would need a *separate*, additional exemption mechanism (date cutoff
or allowlist) layered on top, exactly the machinery case 1 asks whether to
build. This path re-introduces the two already-dissolved cases as real
problems and costs an `openspec/README.md` amendment (a proposal under
`openspec/changes/`, per `.claude/CLAUDE.md` non-negotiable 1 — README
amendments already happen this way: `a-proposal-declares-its-size-class`
is itself the precedent for an openspec proposal editing a meta-instruction
file).

**(b) Limit the gate's scope to unapplied proposals.** Consequence: no
README wording changes — "checked … before the applying commit" already
described exactly this (a proposal is only subject to the ceiling while it
is still being drafted/reviewed, i.e., not yet applied); the gate becomes
the mechanical enforcement of that existing sentence, which commit
`ecaef71`'s own message explicitly deferred to the owner ("nothing
mechanically enforces the ceiling yet"). Cases 1 and 2 both dissolve for
free (above). The cost moves entirely to the detection mechanism: #309
must define what "applied" means machine-readably — and `#341`
(2026-09-17) already states this doesn't exist yet ("no machine-readable
applied marker") and is explicitly waiting on #309 to create it. So option
(b) is not free; it requires #309 to also decide and encode an applied/
unapplied test (candidate: a normalized Status-line convention, e.g. an
explicit `Applied: yes|no` field, since free-text substring matching on
"applied" has a demonstrated, *measured* false-positive/false-negative
shape — 25/161 applied proposals misread as unapplied by a naive
whole-file scan, and the specific miss the coordinator flagged,
`criteria-carry-their-commits` and seven siblings read as applied when
they are not, under a Status-block-only scan with an incomplete phrase
list; see "Status-section presence and phrasing — corrected" above) — but
that cost is inside #309's own build, not a second amendment cycle against
README wording, and not a hand-maintained exemption list. See "Machine-
readable applied marker" below for whether encoding it needs its own
proposal.

**Recommendation: option (b).** It requires no amendment to
`openspec/README.md` (the wording already says what (b) implements), and it
collapses all three scope-note cases into a single mechanism: a proposal is
checked against its size-class ceiling exactly while it is not yet applied,
which is also precisely when the ceiling was ever meant to bind (per the
rule's own rationale document, `docs/research/2026-09-05-proposal-size-and-
light-form.md`, cited from the originating proposal: growth during
*drafting*, not after ratification). The one piece of new work #309 owns
beyond the citation half is defining a mechanical "applied" test — that
belongs to #309's build, and its output (a real applied/unapplied signal)
is exactly what `#341` is blocked on, so building it here also closes
`#341`'s prerequisite rather than adding new parked debt.

## Machine-readable applied marker — does it need its own amendment?

Option (b) above needs #309 to encode an applied/unapplied test. Two
questions: does encoding it change `openspec/README.md` or the four-part
proposal format `.claude/CLAUDE.md` non-negotiable 1 states, and if so
does that need its own openspec proposal.

**What the contract already requires.** `.claude/CLAUDE.md:26-30`: "One
change is one directory holding exactly one `proposal.md` with four
parts: **rationale** …, **inline delta** …, **status** (accepted /
applied, and the review tier), **ratification** …" — the Status part is
already required to name applied-state; the corpus's inconsistency is
non-compliance with an existing rule (never a uniform vocabulary), not a
gap the rule leaves open. `openspec/README.md` says nothing about Status
content at all — it holds only the size-class and revision-number rules
(`openspec/README.md:9-33`, quoted under "Size-class ceilings" above).

**Three marker options, cheapest first:**

**(1) Gate-side inference only — no proposal-format change.** #309's
check script implements the hierarchical read this document reconstructed
by hand (Application-addendum-filled → spec-revision-history mention →
Status-text keyword match, with a *complete* phrase list — `"applied"`,
`"not applied"`, `"not yet applied"`, `"not ratified"`, `"drafted, not
ratified"`, `"unratified"`, scoped to the Status section/inline `Status:`
paragraph only, never the whole file). Cost: zero backfill of the 172
existing files (nothing about them changes); zero amendment (nothing
about what a proposal must say changes — CLAUDE.md:29 already asks for
this, the gate is just now reading it correctly). Risk: measured on
today's corpus, this three-tier hierarchy reproduces the 161/11 split
this document derived with 0 residual misclassifications found after
manual spot-checking of every addendum-filled and spec-mentioned file —
but it is still free-text pattern matching over prose with "no fixed
template" (illustrated by at least four distinct unapplied phrasings and
counting), so a future proposal author coining a fifth phrasing the gate
doesn't recognize produces a silent false "applied" (the dangerous
direction: the ceiling goes unchecked, not a spurious failure).

**(2) A fixed first Status line, enforced only going forward.** New
proposals' Status section (or inline `Status:` paragraph) must open with
a closed-vocabulary token, e.g. `Applied: yes` / `Applied: no` — mirroring
a pattern this corpus already uses elsewhere for closed-vocabulary fields
(`a-closed-vocabulary-value-is-a-verb-refusal`, `a-status-filter-reaches-
the-rows-it-names`). The gate reads this token when present and falls
back to option (1)'s hierarchy when absent (every file drafted before the
rule). Cost: **zero backfill** — none of the 172 existing files needs
editing, because the fallback already classifies all of them correctly;
only future proposals carry the new token. This *is* a rule change (every
future proposal author gains an obligation not stated today) and by
`.claude/CLAUDE.md` non-negotiable 1's own light/full test ("light … for
a wording change that alters no rule" vs. "full … otherwise") a rule
addition is full-class — needs its own openspec proposal amending
`openspec/README.md` (precedent: `a-proposal-declares-its-size-class`
amended `.claude/CLAUDE.md` non-negotiable 1 itself the same way, for the
same kind of change — a new mechanical obligation on every future
proposal). Low implementation cost, one amendment, no corpus rewrite.

**(3) Backfill a canonical field into all 172 files.** Same token as (2)
but retrofitted onto every existing proposal, so the gate never needs a
fallback path. Cost: 172 file edits (161 of them purely cosmetic, since
they are already correctly read by option (1)'s hierarchy) for a
correctness gain of zero over (2) on today's corpus — this is the
"allowlist"-shaped mistake case 1 already rejected, applied to a
different field: hand-maintained retrofitted state that buys nothing the
cheaper option doesn't already buy, and goes stale the moment a 173rd
proposal is drafted without the same discipline.

**Recommendation: (2), gated on whether #309's own effort budget covers a
second small amendment.** If not, (1) alone is sufficient to ship #309's
size half today — it is what this document's corrected classification
already validated end to end — and (2) can follow later as a hardening
pass once (1) has run for a while and any new unrecognized phrasing has
surfaced. Either way, **(3) is not recommended**: it is pure backfill cost
with no measured benefit over (2).

## Citation half: scope options and verdict

The owner's rulings already fix the shape of this half: 2026-09-09, build
both halves as one `make` gate; 2026-09-13, the gate also checks
`path:line` citations inside `//` comments of `*.go` files. Neither ruling
says whether every tracked document is checked at equal strictness. This
section works that scope question against the measured corpus.

**Prior art searched:** `docs/decisions/*.md` (four ADRs, none mentions
citation checking or `path:line` gates), `.claude/CLAUDE.md` (the `as of
dump <sha12>` convention, `.claude/CLAUDE.md:90`, anchors *numbers quoted
from the database*, not code citations — a different obligation),
`PROMPT.md` (no mention), `docs/research/README.md` (the `research` class
contract: "durable, tracked, non-ephemeral — `verify` (R3) expects every
linked research artifact to resolve **on disk**" — i.e. the research
*file itself* must exist, not that every `path:line` citation *inside* it
must still point at current code), and every `docs/research/*.md` hit for
"citation drift" / "path:line" (all eight hits are critic-round-outcome
documents citing *other* findings, not a ruling on gate scope). The
closest thing to a ruling is `docs/research/2026-09-09-r2-critic-round-
outcome.md:150-153`, which floated — as an unacted backlog item, not a
decision — banning `path:line` citations from Go comments outright ("a
check that no comment in this codebase's Go source cites a `path:line`
location at all"). The owner's later, dated ruling recorded in `#309`'s
own scope note (2026-09-13) supersedes that idea by choosing the opposite
design — validate Go-comment citations, don't ban them — so this specific
fork is already DISSOLVED; the broader "which documents get checked"
question is not.

**Measured counts by document class** (`historical:applied-proposal` = the 161 proposals this document's
corrected read calls applied; `living:unapplied-proposal` = the 11 that
are not):

| class | total citations | resolve exactly | basename-only | broken |
|---|---:|---:|---:|---:|
| historical: applied proposals | 3901 | 3494 | 132 | 275 |
| historical: `docs/research/*.md` | 1782 | 1455 | 177 | 150 |
| living: ADRs (`docs/decisions/*.md`) | 8 | 6 | 2 | 0 |
| living: spec family (`docs/v0-*.md`) | 60 | 47 | 2 | 11 |
| living: unapplied proposals | 262 | 256 | 3 | 3 |
| Go `//` comments | 9 | 9 | 0 | 0 |
| **total** | **6022** | **5267** | **316** | **439** |

`README.md`, `PROMPT.md`, `STATE.md`, `AGENTS.md`, `CONTRIBUTING.md`,
`openspec/README.md`, `docs/migration-guide.md`, `.claude/**` and
`docs/stage-openings/*.md` carry **zero** `path:line`-shaped citations
under this regex — they exist as classes but contribute no rows either
way. `internal/scaffold/**` (templates and golden fixtures shipped to
adopter repos) likewise contributes none.

96.8% of the 439 broken citations (425 of 439) live in the two historical
classes (applied proposals, dated research documents); only 14 live in
the two "current authority" classes that matter most (11 in the spec
family, 3 in still-open proposals) — and those 14 are all worth fixing
regardless of gate scope, since they sit in documents actively read as
ground truth today.

**Options:**

**(i) Exempt historical documents as point-in-time snapshots; check only
living prose.** Living set: `docs/v0-*.md`, `docs/decisions/*.md`,
`README.md`/`PROMPT.md`/`STATE.md`/`AGENTS.md`/`CONTRIBUTING.md`,
`.claude/**`, `openspec/README.md`, `docs/migration-guide.md`, and any
*unapplied* `openspec/changes/*/proposal.md` (the same applied/unapplied
signal case 3 already needs) — plus, unconditionally, every `*.go` file
(the owner's 2026-09-13 ruling doesn't distinguish applied from unapplied
code). Failures remaining under this scope: 14 (11 spec-family + 3
unapplied-proposal), all genuinely worth repairing. Maintenance cost:
directory/class membership, no hand-maintained list — a new file under
`docs/research/` or a newly-applied proposal is automatically exempt the
moment it moves class, with no gate edit required. Needs no amendment to
touch `openspec/README.md`'s or `.claude/CLAUDE.md`'s existing text
(neither currently promises dated documents stay citation-accurate
forever); arguably *reinforces* the standing `as of dump` convention
(`.claude/CLAUDE.md:88-91`) that this project already treats dated
documents as frozen snapshots, not living prose.

**(ii) Check everything; repair all 439 (and consider the 316
basename-only citations non-compliant too, since they don't cite a real
repo-relative path).** Cost: a one-time sweep across 122 research
documents and up to 161 applied proposals (which the amendment flow's own
non-negotiable 1 treats as closed records — "no parallel tree," inline
delta preserved verbatim — editing them to fix a citation is itself a
change to a closed artifact, arguably its own small amendment per
proposal touched, or at minimum a bookkeeping precedent nothing in the
corpus currently sets). Ongoing cost is worse: every future refactor that
moves or splits a `.go` file (as already happened to
`internal/verb/tasks.go`, the actual cause of 232 of the 439 breaks)
permanently breaks every historical citation to file:line info by @sha,
old documents cite. Contradicts "prefer the most general contract" — it
generalizes from the two named over-ceiling proposals in the scope note
to a rule that fights the corpus's own existing dated-snapshot
convention, not from a stronger general principle.

**(iii) A pinned citation form (`path@sha:line`) with a migration.**
Requires rewriting the citation *syntax* project-wide — a convention
change touching every one of the 6022 citations found (not just the 439
broken ones), a genuine `openspec/README.md`/`CLAUDE.md` amendment (a new
authoring rule for all future prose), plus a resolver rewrite (`git show
<sha>:<path>` instead of a worktree `stat`). Highest cost of the five
options by a wide margin, for a benefit (citations that resolve at any
historical commit, not just `HEAD`) `#309`'s stated scope doesn't ask for
("every path:line citation … resolves **at HEAD**" — task text).

**(iv) A baseline allowlist frozen at a commit.** Same rejection as case
1's allowlist option: hand-maintained, needs upkeep, and option (i)
achieves the identical practical effect (the 425 historical breaks stop
failing the gate) with zero maintenance, since class membership is
structural (a directory, an applied/unapplied flag) rather than a
per-citation list. Only relevant if a living document turns out to
legitimately need an old, unrepairable citation — not observed in this
corpus (the 14 living-class breaks are all real drift worth fixing, not
legitimate historical references).

**(v) Check only citations added in the diff against a base.** Contradicts
the literal scope #309 states ("every path:line citation … resolves");
requires the gate to be diff-aware (a base ref, not just the worktree),
complicating `make gates`' single-worktree contract that every other gate
in this Makefile follows; and it never repairs the 439 already-broken
citations — it freezes today's drift permanently rather than bounding it.
Weaker than (i) on every axis: (i) also achieves "don't re-break what's
already frozen" for historical documents, while additionally catching
100% of drift in living documents, present or future, not just the diff's
own lines.

**Verdict: SURVIVES.** No prior ruling forces a scope (the closest, the R2
backlog note, was about banning Go-comment citations outright and was
superseded by the owner's 2026-09-13 ruling to validate them instead — a
different question). This is a genuine trade-off between completeness and
the corpus's own dated-snapshot convention. **Recommendation: option
(i)** — exempt `docs/research/*.md` and applied proposals as historical
snapshots (consistent with `.claude/CLAUDE.md:88-91`'s existing "as of
dump" convention treating dated/closed documents as point-in-time, not
living), check the spec family, ADRs, the core instruction/contract
documents, unapplied proposals and all Go comments unconditionally. This
leaves 14 measured failures to fix before the gate can go green (11 in
`docs/v0-*.md`, 3 in still-open proposals — all genuine drift, not
scope artifacts), versus 439 under option (ii) with no natural stopping
point as the codebase keeps refactoring. The living/historical boundary
this option needs (which directories, and the applied/unapplied proposal
split) is the same boundary option (b) of case 3 already requires #309 to
build — one classification mechanism serves both halves of the gate.

## Summary table

| case | verdict | resolution |
|---|---|---|
| 1. pre-cap far-above-ceiling proposals | DISSOLVED | unapplied-only scope exempts 147/148; the 1 exception is case 3's own example, correctly caught not exempted — no date cutoff or allowlist needed |
| 2. applied proposals legitimately over cap | DISSOLVED | unapplied-only scope never checks an applied proposal, by construction |
| 3. README "before the applying commit" vs. standing gate | SURVIVES → recommend (b) limit gate to unapplied proposals, no README amendment | forces the shared applied/unapplied mechanism that dissolves cases 1 and 2 |
| marker: does a machine-readable applied signal need its own amendment | recommend gate-side inference now (no amendment); a fixed `Applied: yes\|no` line later needs one full-class proposal amending `openspec/README.md` if adopted | zero-backfill either way; backfilling all 172 files is not recommended |
| citation half: which documents the gate checks | SURVIVES → recommend (i) exempt historical (`docs/research/*.md`, applied proposals), check living prose + all Go comments | 14 failures remain to fix under (i) vs. 439 under "check everything" |

Citation half: 6022 `path:line`-shaped citations found across tracked
`*.md` prose and `*.go` `//` comments; 5267 resolve exactly; 755 do not
under the strict repo-relative-path definition, of which 316 are informal
basename-only shorthand (resolve loosely) and 439 do not resolve even
loosely (232 stale line numbers against refactored files, 168 ambiguous
basenames, 29 no matching file by any name). Under the recommended
citation-half scope (option (i) above), the number the gate must
currently make pass is **14**, not 439.
