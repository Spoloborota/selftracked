# Change: the hook copies are gated

Target: `docs/v0-spec.md` §16, the gate battery. Its **installed-copy drift
step** (`docs/v0-spec.md:3759-3786`) has its pair list amended from three
rows to five — the sentence enumerating the guarded files literally at
`:3766-3771` — and the battery gains **one new entry**, a spec-fence step
that compares the body of §9's verbatim generated `pre-commit` block
(`docs/v0-spec.md:3038-3065`: the lead-in at `:3038`, the opening fence at
`:3040`, the body at `:3041-3064`, the closing fence at `:3065`) with
`internal/scaffold/templates/hooks/pre-commit`. Revision bump: **the next
free number at application time** (the status line currently reads revision
3.117, `docs/v0-spec.md:13`; the history's last line reads
"(rev 3.117) → this revision." at `docs/v0-spec.md:1171`).

Code and files at application time:

- `scripts/check-installed-copies.sh` (232 lines at drafting) — **two data
  rows** added to the pair table at `:33-35`. No code path changes: the
  table is data by the step's own stated property, the `not_compared()`
  arithmetic derives its unguarded count from `table_rows` (`:89`, `:97-98`),
  and the fixture builds its scratch tree from `--list` (`:61-64`).
- `scripts/check-hook-fence.sh` — **new**, the spec-fence gate, modelled on
  `scripts/check-installed-copies.sh` for its data table, its `ROOT`
  argument, its `--list` mode and its not-compared note, and on
  `scripts/check-doc-links.sh` (67 lines) for its refuse-rather-than-skip
  posture.
- `scripts/check-hook-fence-fixture.sh` — **new**, the red fixture, modelled
  on `scripts/check-installed-copies-fixture.sh` (163 lines): a scratch tree
  under `mktemp -d`, built from the gate's own `--list`, the real gate
  pointed at it through `ROOT`, no tracked file read, written or diffed.
- `Makefile` — a new `check-hook-fence` target in the fixture-then-check
  shape `check-copies` (`Makefile:121-124`) and `check-doc-links`
  (`:130-133`) already have, added to the `gates` prerequisite list
  (`Makefile:160`) after `check-copies`.
- `scripts/check-installed-copies-fixture.sh` — **untouched**. Stated as an
  obligation rather than an assumption: the fixture reads the gate's
  `--list` at `:51` and runs every red case per row (`:94-158`), so the two
  new rows are covered with zero fixture code, and the applier proves it by
  showing the fixture's summary line report five rows.

Riders at application time:

- `docs/v0-test-design.md` (**revision next**; revision 64 at drafting,
  `docs/v0-test-design.md:3`) — six rows added, four rewritten, and §13's
  counts recomputed by `python3 scripts/check-test-design.py --manifest
  test/expected-fail.txt`, **never by hand**.
- `docs/v0-entity-state-reference.md` (**revision next**; revision 40 at
  drafting, `docs/v0-entity-state-reference.md:3`) — the reference **does**
  change, contrary to the expectation this drafting started from, and the
  evidence is in "What changes", item 6: seven places in it state that the
  drift step's pair list names *exactly three* installed copies — the five
  the phrase grep finds (`:3777`, `:3789`, `:3797`, `:3995`, `:4186`) plus
  `:3742-3744` and `:3792` — and one of them says in as many words that the
  generated hook pair is *not* one of them.

**No schema change, no schema-version bump, no dump migrates, no edit to
`internal/schema/ddl.sql`.** No new verb, no new flag, no change to any
verb's arity, no new refusal token, no `--json` document change. **No
`verify` rule moves partition and no rule's predicate, message or severity
changes.** `internal/`, `cmd/` and `test/` are untouched — every file this
amendment edits is a build file, a script or a document. **The hook's own
bytes do not change**, `writeHooks` (`internal/scaffold/scaffold.go:148-167`)
does not change, and R11 (`docs/v0-spec.md:2367`) does not change.
`.github/workflows/ci.yml` is untouched: its gates job runs `make gates`, so
a new prerequisite reaches CI by being a prerequisite — the
`ci-runs-the-gate-not-a-copy-of-it` property working as designed.

Status: **proposed** · task **#199** ("the installed pre-commit hook and
section 9's verbatim block are guarded by no drift gate", `OPEN` at
drafting) · owner-ruled 2026-08-30, the ruling quoted verbatim in the
evidence anchor: "build the gate … route: fix flow if no spec sentence
changes, else amendment — the context gatherer decides" · the route is the
**amendment** flow, for the three reasons in "Why" · review tier FULL (plan
§5, D-EP7 — mandatory for anything touching the spec) · **forks for the
owner: none.** Two drafting decisions the owner may wish to reverse are
disclosed under "Choices this ruling does not pin" rather than raised as
forks: the `post-commit` pair row, and the test-design family the new rows
join. **Not yet applied**; the application addendum at the end is reserved
and is filled at landing.

Every line citation in this document is a **drafting-time** one, measured
against commit `82df090` with no tracked file modified (`git status
--porcelain` reports only untracked proposal directories, this one among
them, and no tracked path at all). The
landing will move some of them, and the landed locations belong in the
application addendum.

## Why

### Four copies of one script are held equal by session discipline alone

The generated `pre-commit` exists four times in this repository, and every
copy carries the same bytes today (all measured this drafting; commands and
exit codes in the evidence anchor):

1. `internal/scaffold/templates/hooks/pre-commit` — the source template, 24
   lines, the file `init` reads.
2. `internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit` — the
   golden.
3. `.selftracked/hooks/pre-commit` — this repository's installed copy, which
   is **tracked** (`git ls-files .selftracked/hooks/` lists both hooks) and
   is the file git actually runs here: `git config core.hooksPath` reads
   `.selftracked/hooks`, and `.git/hooks/pre-commit` does not exist.
4. §9's verbatim block, `docs/v0-spec.md:3041-3064`.

Exactly **one** of the six pairs among those four is gated:
`TestInitGolden` (`internal/scaffold/scaffold_test.go:29`) holds the golden
equal to the template. Nothing holds the installed copy to the template, and
nothing holds the specification's block to either. The `#185` landing
(`the-hook-refuses-to-overwrite-a-pulled-dump`) edited all four **by hand in
one pass** and recorded them "measured byte-identical to the template at
drafting" — a measurement, taken once, by the session that made the edit.
The next such edit that misses one copy produces a specification that
describes a hook the tool does not install, or an installed hook the tool's
own template does not match; neither is visible until a user's commit
behaves unlike the document that specifies it.

The task's ruling states the motivation in the same terms and calls it
serious: after `#185` and `#181` the shell hook carries its own paraphrase
of both divergence recoveries, sharing nothing with `internal/verb/pipeline.go`'s
constants (`divergenceSelectingTest` at `:328-339`, `divergenceRecoveries`
at `:341-349`) or with §9, "so four copies are held byte-identical by
session discipline alone and a drift would surface only at a user's commit."
`#181`'s own closing note deferred the shell side here in as many words:
"The shell pre-commit hook keeps its own paraphrase — gating that copy is
#199's."

### This cannot land on the fix flow: §16 says three, literally

The repository's non-negotiable is that a deviation from `docs/v0-spec.md`
travels the amendment flow before the deviating code merges. Three
independent facts put this change on that flow rather than the fix flow that
`#50` and `#181` took:

1. **§16's own sentence enumerates the guarded files.** `docs/v0-spec.md:3766-3769`
   reads "The **pair list is data**, enumerated in the step itself —
   `PROMPT.md`, `.claude/skills/selftracked/SKILL.md` and
   `.claude/rules/selftracked.md` against their
   `internal/scaffold/templates/` counterparts". A fourth and fifth row make
   that sentence false as written. The same bullet's closing policy — "A
   later decision to guard a further pair adds a row, not a code path"
   (`:3775-3776`) — is what makes this a **one-sentence** amendment rather
   than a redesign, but it does not make the enumeration self-updating.
2. **A landed amendment already declined this exact move and said why.**
   `the-gate-names-its-partition` states in its own "What this change does
   NOT do": "**It does not add the hook pair to the installed-copy drift
   table.** Obligation 4 states the exposure; closing it is a change to
   §16's guarded pair list, which the ruling did not authorize and which
   would need its own red fixture."
   (`openspec/changes/the-gate-names-its-partition/proposal.md:360-363`).
   Closing something a landed amendment deferred *because it needed
   authorization* is not a fix.
3. **The fence gate is a comparison class §16 does not describe at all.**
   Every other member of the battery has its own bullet from its own named
   amendment — the installed-copy step (`:3759-3786`), the tracked-tracker
   `verify` step (`:3767-3788`), the gate-target entry (`:3789-3817`), the
   doc-links step (`:3818-3845`), the design-counts step (`:3846-3890`).
   Comparing a **fence body inside a prose document** with a file is a class
   none of them covers, and it needs the one thing no existing text supplies:
   a stated extraction rule. Without it, "byte-identical" is undefined — §9's
   copy carries a lead-in line and a ```` ```sh ```` wrapper the template does
   not — and an implementation left to invent the rule would be inventing
   spec policy in a shell script.

### Why byte-identical after a stated extraction, and not a normalized compare

The installed-copy step's property (1) says the comparison is byte-for-byte
because "the failure class is a template edit that did not propagate, and
any tolerance is a hole shaped like the next incident"
(`docs/v0-spec.md:3764-3766`). A normalized comparison — trimmed trailing
whitespace, folded indentation, a tolerated missing final newline — would
buy a simpler script by reintroducing exactly that hole into the one copy a
human is most likely to reformat, since §9's copy lives inside a prose
document that gets reflowed. The extraction is therefore specified in the
spec text itself and the comparison past it takes no liberties: the same
`cmp` the installed-copy step uses, against the same template.

The rule was **prototyped read-only against the checkout during drafting**
and every branch of it behaves as specified today; the transcript and the
exit codes are in the evidence anchor.

## What changes

### 1. `scripts/check-installed-copies.sh` — two data rows

The pair table at `:33-35` becomes five rows:

    pairs='PROMPT.md internal/scaffold/templates/PROMPT.md
    .claude/skills/selftracked/SKILL.md internal/scaffold/templates/claude_skill.md
    .claude/rules/selftracked.md internal/scaffold/templates/claude_rule.md
    .selftracked/hooks/pre-commit internal/scaffold/templates/hooks/pre-commit
    .selftracked/hooks/post-commit internal/scaffold/templates/hooks/post-commit'

Nothing else in the script changes. Three properties of the existing script
make that true, each verified rather than assumed:

- **The `..`-component guard and the malformed-row guard** (`:42-59`,
  `:164-171`) accept both rows: two whitespace-separated fields, no `..`
  component, no space in either path.
- **`not_compared()` stays true by construction.** `installs_from_templates`
  is hard-coded 13 (`:89`) — 11 `staticFiles` entries plus 2 `hookFiles`
  entries in `internal/scaffold/scaffold.go`, counted there this drafting —
  and the unguarded figure is `13 - table_rows` (`:98`), so the printed note
  moves from 10 to **8** with no edit. The comment at `:83-88` says exactly
  this ("the guarded count beside it is derived from the table above, so
  adding a guarded pair stays a row and does not falsify this note").
- **The installed side is the tracked `.selftracked/hooks/` file**, not
  `.git/hooks/`. Measured: `git config core.hooksPath` is `.selftracked/hooks`,
  `git ls-files .selftracked/hooks/` lists both hooks, and
  `.git/hooks/pre-commit` does not exist. The task's own parenthetical
  hedged this ("or its tracked source, whichever the script's existing pairs
  use"), and the existing pairs all name tracked working-tree paths.

The script's header comment (`:1-27`) gains **one line**, placed with
the existing `.claude/settings.json` note's neighbours in mind, pointing at
the recovery-direction fact rather than restating it:

    # init rewrites .selftracked/hooks/ unconditionally — spec §9 (and §16's fence-gate bullet)

### 2. `scripts/check-hook-fence.sh` (new) — the spec-fence gate

**Header comment.** Names §16 and this amendment, states the extraction
rule in full, states the byte-for-byte comparison past it and why no
tolerance is taken, states its usage and exit codes, and carries the same
one-line pointer as item 1 —
`# init rewrites .selftracked/hooks/ unconditionally — spec §9 (and §16's
fence-gate bullet)` — the F4 half that puts the fact beside the gate in the
script as well as in the spec.

**The guarded fences, as data.** One row today, in the shape that makes a
second fence a row rather than a code path:

    fences='docs/v0-spec.md|Generated `pre-commit`:|internal/scaffold/templates/hooks/pre-commit'

Fields are separated by `|`, not whitespace, because a lead-in marker
carries spaces and backticks while no path in this repository and no lead-in
of this shape carries a pipe. The table is validated **before anything reads
it, `--list` included** — exactly three non-empty fields, no `..` component
in either path — and a bad row refuses the whole run, mirroring
`check-installed-copies.sh:37-59`. `--list` prints the table one row per
line and exits 0, so the fixture builds from the same data.

**The `ROOT` argument.** Identical contract to the copies gate
(`check-installed-copies.sh:66-81`): `check-hook-fence.sh [ROOT]`, `ROOT`
defaulting to `.`, an argument passed as the empty string refused as a
different mistake from an absent one, a `ROOT` that is not a directory
refused.

**The extraction rule, normatively.** Per row, in this order:

1. The marker must occur in the document **exactly once**, matched as a
   whole line (`grep -cxF`). Zero and more-than-one are two distinct named
   failures.
2. The **first non-blank line after the marker** must open a fenced block —
   a line beginning with three backticks. A non-blank, non-fence line there
   is a failure, not a search that continues: the block is identified by
   adjacency to its lead-in, and a gate that scanned forward for the next
   fence anywhere would silently compare a different block after a reword.
3. The **body** is every line strictly between that opening fence and the
   first following line that is a closing fence alone (three backticks,
   trailing whitespace tolerated on that delimiter line only). Reaching
   end-of-file first is a failure.
4. The body so extracted — each line verbatim, each terminated by one
   newline — is compared with `cmp` against the template, with **no**
   normalization.

A carriage return is content, not whitespace: a CRLF line in either file is
a byte the comparison sees, and the gate goes red.

**Why two passes and a pipe, and no temporary file.** The structural check
(steps 2 and 3) runs as its own pass whose exit status is read directly; the
extraction then runs again and is piped into `cmp -s - "$root/$template"`.
Two passes rather than one because a producer's exit status is lost on the
left of a pipe, and a pipe rather than a variable because `$(...)` strips
trailing newlines — precisely the byte a no-tolerance comparison must not
lose. The consequence is worth stating in the header: **this gate creates no
file at all**, which is stronger than the copies gate's "touches no tracked
file".

**Messages and exit codes.** The verdict is binary — **exit 0** when every
guarded fence is byte-identical to its template, **exit 1** on any red,
refusals included — because a failure class belongs in a message a reader
can act on, not in a code table a caller must learn, and a later failure
class then needs no new code. The red messages, each naming its own class:

    check-hook-fence: the fence table names a document that is not there: <spec>
    check-hook-fence: the fence table names a template that is not there: <template>
    check-hook-fence: the lead-in marker is not in <spec>: <marker>
    check-hook-fence: the lead-in marker appears <n> times in <spec>, expected exactly once: <marker>
    check-hook-fence: the lead-in marker in <spec> is not followed by a fenced block
    check-hook-fence: the fenced block after the lead-in marker in <spec> is never closed
    check-hook-fence: DRIFT the fence body in <spec> differs from <template>

The DRIFT message carries the same reconcile guidance the copies gate
carries (`check-installed-copies.sh:208-213`) with the direction the hook
case adds — read the difference first, then reconcile deliberately; either
side can be the right one, which is why nothing here copies anything for
you; and an installed hook is repaired by re-running `init`, the
specification's block and the template never are.

The green line, and the empty-table guard that keeps a gate which compared
nothing from reporting success (the copies gate's own `:218-224`):

    check-hook-fence: <n> guarded fences identical to their templates
    check-hook-fence: the fence table is empty — nothing was compared

**The not-compared note**, printed on every run, green or red, for the
reason the copies gate names `.claude/settings.json` (`:104-106`):

    check-hook-fence: NOT compared — section 9's `post-commit`. The
      specification describes that hook in narrative prose and quotes no
      verbatim block, so there is no fence to extract and nothing here to
      compare. Its installed copy is guarded by the installed-copy step's
      pair table and its golden by TestInitGolden; only its specification
      copy is unguarded, because it does not exist. Green here means the
      fences above match, not that every generated hook is quoted in full.

### 3. `scripts/check-hook-fence-fixture.sh` (new) — the red fixture

Modelled on `scripts/check-installed-copies-fixture.sh`: `set -eu` (`:22`),
`work="$(mktemp -d)"` with `trap 'rm -rf "$work"' EXIT INT TERM` (`:35-36`),
a `run_gate` that closes stdin (`:47-49`), and a `fail` helper that names
the failing assertion and exits 1 (`:30-33`). The scratch tree is built from
the gate's own `--list`, so a second fence row needs no change here. **No
tracked file is read, written or diffed** — the scratch document is
synthesized, not copied from `docs/v0-spec.md`, which keeps the fixture
independent of the spec's future rewording and keeps the identity assertion
a statement about the gate rather than about the document.

Per row of `--list`, the scratch tree gets a template of a few lines and a
document whose text is prose, a blank line, the row's marker, a blank line,
an opening ```` ```sh ```` fence, the template's bytes, a closing fence, and
more prose after it — including a second, unrelated fenced block, so the
"next closing fence" rule is exercised against a document that has more than
one fence.

Six assertions, in order:

1. **Identity exits 0**, and the green line naming the row count is matched
   as a whole line.
2. **The not-compared note is printed** and names `post-commit` — the
   assertion that pins the step's own stated ceiling, mirroring the copies
   fixture's `.claude/settings.json` assertion (`:86-91`).
3. **A one-character difference in the body is red**, and the `DRIFT` line
   for that row is matched **as a whole line** — an exit code alone does not
   prove the gate found this defect, the lesson
   `scripts/check-installed-copies-fixture.sh:103-113` records for its own
   gate. Restored, and re-asserted green.
4. **An absent marker is red**, naming the marker; and **a doubled marker is
   red**, naming the count. Two plants, because a gate that counted
   occurrences only at extraction time would pass the second by matching the
   first occurrence and going green.
5. **An unclosed fence is red** — the closing fence deleted from the scratch
   document — naming the document.
6. **An absent template is red**, and **an absent document is red**; the two
   missing-side cases the copies fixture proves for its own rows (`:116-120`),
   kept here so the same failure direction is proven for this gate too.

After each plant the scratch document is rewritten from its unmodified
generator rather than patched back, and the final assertion re-runs the gate
green. Each plant is produced by rewriting the scratch file whole or by a
stream edit into a **new** file — never `sed -i`, whose in-place flag
differs between BSD and GNU `sed`.

The summary line, on success, names what was proven and over how many rows,
in the shape `check-installed-copies-fixture.sh:163` uses.

### 4. `Makefile`

A new target, in the fixture-then-check shape and with the comment that
shape carries (`Makefile:117-120`, `:126-129`):

    # The fixture runs first, in the same step, for the reason above: it proves
    # the comparison can fail before the comparison reports that it did not.
    # The fixture synthesizes its own scratch document and template under a
    # temporary directory — no tracked file is read, written or diffed, and the
    # gate itself writes no file at all.
    .PHONY: check-hook-fence
    check-hook-fence: ## Fail when section 9's verbatim pre-commit block differs from the template it quotes
    	./scripts/check-hook-fence-fixture.sh
    	./scripts/check-hook-fence.sh

and the `gates` prerequisite list (`Makefile:160`) gains `check-hook-fence`
immediately after `check-copies`, the two file-drift gates sitting together:

    gates: build vet test lint fix-check vuln check-pins check-copies check-hook-fence check-doc-links check-test-design test-e2e binaries ## Everything a stage close needs

`.github/workflows/ci.yml` is **not** edited: its gates job runs `make
gates`.

### 5. `docs/v0-spec.md` — two edits in §16, plus the history entry

**5a. The installed-copy bullet's enumeration** (`:3766-3771`; the clause
begins mid-line at `:3766`, after "shaped like the next incident."). The
text from "(2) The **pair list is data**," through "`.claude/settings.json`
by name:" is replaced; everything before and after it in that bullet, the
closing policy sentence at `:3775-3776` included, is untouched. Proposed
wording:

> (2) The **pair list is data**, enumerated in the step itself —
> `PROMPT.md`, `.claude/skills/selftracked/SKILL.md`,
> `.claude/rules/selftracked.md` and the generated hook pair
> `.selftracked/hooks/pre-commit` and `.selftracked/hooks/post-commit`,
> against their `internal/scaffold/templates/` counterparts: **five pairs**,
> the two hook rows added by the amendment `the-hook-copies-are-gated` on
> this bullet's own policy below. The hooks' installed side is the
> **tracked** `.selftracked/hooks/` pair — the location `core.hooksPath`
> activates, and the surface a clone inherits — never `.git/hooks/`, which
> this repository does not populate; and the comparison is over **content**,
> the executable bit being R11's business (§7) rather than this step's. The
> step **names what it does not compare and why**, `.claude/settings.json`
> by name:

**5b. A new bullet**, placed after the design-counts step (which ends
"mutilated document in the work tree." at `:3910`) and before the
implementation-phase re-verification bullet (`:3911`), in the battery's
house shape. Proposed wording:

> - **Spec-fence step** (amendment `the-hook-copies-are-gated`):
>   `make gates` fails when the body of §9's verbatim generated `pre-commit`
>   block differs from `internal/scaffold/templates/hooks/pre-commit`, the
>   file `init` installs. It runs inside `gates`, not as a separate ritual —
>   this section's standing rule that a check nobody is obliged to run is not
>   a gate. Three properties are normative. (1) The **extraction rule is
>   stated here, and the comparison past it is byte-for-byte**. The block is
>   located by its lead-in line, "Generated `pre-commit`:", which must occur
>   in the specification **exactly once**; the first non-blank line after it
>   must open a fenced block; the body is every line strictly between that
>   opening fence and the next closing fence; and that body is compared with
>   `cmp` against the template with **no** normalization — no trimmed
>   trailing whitespace, no folded indentation, no tolerated missing final
>   newline. A carriage return is content, not whitespace: a CRLF line in
>   either file is a byte the comparison sees, and the gate goes red. The
>   extraction is the only liberty this step takes with the
>   document's bytes and it is stated in this section rather than left to the
>   script, because a tolerance invented in an implementation is the hole the
>   installed-copy step's property (1) already names, and §9's copy is the
>   one that lives inside reflowable prose. (2) The step **fails closed on
>   every way the extraction can fail, and names what it does not compare**.
>   A marker that is absent, a marker that occurs more than once, a marker
>   not followed by a fence, and a fence never closed are each a **separate
>   named failure** — never a skip, and never a silent match on the first
>   occurrence, since a check that switches itself off when the surrounding
>   prose is reworded restores the drift at the moment the reword makes it
>   likely. What it does not compare is **`post-commit`**: §9 describes that
>   hook in narrative prose and quotes no verbatim block, so there is nothing
>   to extract, and the step says so on every run for the reason the
>   installed-copy step names `.claude/settings.json`. (3) A **red fixture
>   proves it fails**: on a scratch tree it synthesizes under its own
>   temporary directory, an identical fence exits 0 while a one-character
>   difference in the body, an absent marker, a doubled marker, an unclosed
>   fence and a missing side each exit non-zero **naming the failure** — six
>   plants rather than one, because a step that only diffed the body would
>   pass the other five. The fixture reads no tracked file and the step
>   itself writes none. Two facts stand beside this step. The four copies of
>   the generated `pre-commit` — template, golden, this repository's
>   installed hook and §9's block — are from this amendment held equal by
>   machines rather than by a session's attention: the golden by the scaffold
>   suite's golden test, the installed copy by the installed-copy step above,
>   and §9's block here. And the recovery direction differs by copy, because
>   `init` rewrites `.selftracked/hooks/` **unconditionally** on any run that
>   proceeds (§9, the stated exception to never-overwrite): a drifted
>   installed hook is repaired by re-running `init`, while the specification's
>   block and the template are reconciled deliberately, either side being
>   able to be the right one. Like the installed-copy and doc-links steps
>   this judges *this repository's* discipline rather than the tool's
>   behaviour, and it ships no sync command.

**5c. The revision-history entry.** `docs/v0-spec.md:1171` currently ends
the history with "(rev N−1) → this revision."; the new entry is inserted
in that place and the closing line moves to N. N is the next free revision
at application time — 3.118 if nothing lands first. Proposed text, matching
the entry above it (`:1155-1171`):

> (rev N−1) → the hook copies are gated: the generated `pre-commit` exists
> four times — the template, its golden, this repository's installed hook and
> §9's verbatim block — and exactly one of those pairs was held equal by
> anything, the scaffold suite's golden test; the other copies were kept
> byte-identical by the attention of whichever session last edited all four
> at once, and a miss would have surfaced first at a user's commit, as a
> specification describing a hook the tool does not install. §16's
> installed-copy step now guards **five** pairs instead of three, the two new
> rows being the tracked `.selftracked/hooks/` pre-commit and post-commit
> against their templates — a row, not a code path, exactly as that step's
> own policy sentence provides — and the battery gains a **spec-fence step**
> that extracts §9's block by a stated rule (the lead-in "Generated
> `pre-commit`:" exactly once, the first non-blank line after it opening a
> fence, the body strictly between that fence and the next closing one) and
> compares it with the template byte-for-byte, taking no normalization past
> the extraction. Both steps fail closed and name what they do not compare:
> `.claude/settings.json` for the first, §9's narrative-only `post-commit`
> for the second, whose installed and golden copies are guarded while its
> specification copy does not exist. The hook's bytes, `init`'s unconditional
> rewrite of `.selftracked/hooks/`, R11 and the fast partition are all
> unchanged; what changes is that three of the four copies are now held equal
> by a gate. No schema change, no schema-version bump, no new verb, no new
> flag, no new refusal token, no `--json` document change, and CI is untouched
> — the gates job already invokes the target
> (`the-hook-copies-are-gated`, §16; task **#199**)
> (rev N) → this revision.

**§9 itself is not edited.** The fence body does not change, and the
unconditional-overwrite sentence at `:2896-2900` is **cross-cited** by the
new §16 bullet rather than duplicated — a second copy of that sentence is
the very failure class this amendment exists to reduce.

### 6. `docs/v0-entity-state-reference.md` — the rider this drafting did not
expect

The context this drafting started from expected no reference change, on the
ground that §7.8 tracks the derived pair's *freshness* rather than
drift-from-template. That is true of §7.8 and irrelevant: the drift step is
modelled in **§7.7 (E-SCAFFOLD)**, and seven places there and in §9 state
the pair list's size or membership — the five the phrase grep finds
(`:3777`, `:3789`, `:3797`, `:3995`, `:4186`) plus `:3742-3744` and
`:3792`. Each was opened at the cited line this
drafting:

- `:3742-3744` — field 4(c): "over a pair list that is **data**
  (`PROMPT.md`, the skill file and the rule file against their template
  counterparts)". Gains the hook pair, with the note that those two are
  **E-HOOKS's file set** (this reference §7.6) reached by the step, not
  members of this card.
- `:3775-3778` — the §7.7.1 scoping paragraph: "the **pair list**, which is
  data and names exactly three installed copies — `PROMPT.md`, the skill
  file and the rule file". "Exactly three" becomes five, with the same
  cross-card note; the paragraph's next sentence ("Every other member of
  this card … has **no drift detector at all**") stays true and is not
  edited.
- `:3789` — the §7.7.1 transition table's column header, "`make gates` — its
  **installed-copy drift step** (this repository, pair-list documents
  only)". The parenthetical is reworded: the list is no longer documents
  only.
- `:3792` — the `present, identical × init --force` cell, which today reads
  "the one member of this card the flag does rewrite unconditionally is none
  of the pair-list documents but the **generated hook pair**, which is
  E-HOOKS's file set (this reference §7.6)". After this amendment the hook
  pair **is** on the pair list, so the clause is rewritten to say what stays
  true: the hook pair is still not a member of this card, and it is still
  the one thing `init --force` rewrites — but it is now on the drift step's
  list, which is why the two facts have to be read together.
- `:3797` — §7.7.2: "`make gates` for this repository, over the three-pair
  list". Five.
- `:3995` — §9's observation table, the installed-copy row: "over a
  **three-pair** data list". Five, and the row's text gains the hook pair
  and the content-not-mode scope.
- **A new §9 observation row** for the spec-fence step, placed beside the
  installed-copy row (`:3995`) and the doc-links row (`:3996`), in their
  shape: what it observes, and how it can fail.
- `:4186` — `SS-44`'s text names "the three-pair list" while recording a
  silence about a missing side. The figure is corrected; the silence itself
  is untouched, and the code's recorded answer already covers a missing
  installed copy for any row.
- **§7.6 (E-HOOKS)** gains one invariant, `(f)`: for this repository only,
  the tracked pair is on the installed-copy step's list and §9's verbatim
  `pre-commit` block is compared with the same template by the spec-fence
  step, so three of that script's four copies are machine-held; the recovery
  for a drifted installed hook is re-running `init`, which rewrites the
  directory unconditionally (`spec:§9`, `spec:§16`).

The reference's revision paragraph follows its own convention — a
"**Revision N** applies one amendment (`name`, spec rev X, task **#N**) …"
block, the last of which is `:686-703` for revision 40 — and states which
cells moved, that no `SS-n`/`T-n` id is added, removed, withdrawn or
renumbered, and the specification revision the document is now read against.

### 7. `docs/v0-test-design.md` — six rows added, four rewritten

Ids below are **tentative and re-derived at application time**: this
repository allocates case ids by **landing order**, and the maxima measured
this drafting (`TC-OBS` 145, `TC-SCAF` 46, `TC-HOOKS` 57) move with any
landing that precedes this one. The applier re-runs the same greps, takes
the next free ids in each family, and records the ids it actually used in
the application addendum. §13's counts are recomputed by `python3
scripts/check-test-design.py --manifest test/expected-fail.txt`, **never by
hand**, and the design gate now compares them, so the order of operations is:
add and rewrite the rows, run the script, write its figures into §13 and the
revision line, re-run — the last run's exit 0 being the evidence.

**Added — four `TC-OBS` rows** in §8.3, "the checking surfaces", the family
every §16 battery entry uses (`TC-OBS-54`–`TC-OBS-57` for the installed-copy
step at `:3621-3624`, `TC-OBS-120`–`TC-OBS-122` for the doc-links step at
`:3625-3627`, `TC-OBS-127` for the design-counts step at `:3628`), one row
per normative property:

    | TC-OBS-146 | this reference §9 / `make gates` — the installed-copy drift step | contract | cli | the pair list carries **five** rows, the tracked `.selftracked/hooks/pre-commit` and `.selftracked/hooks/post-commit` among them, each byte-for-byte against its `internal/scaffold/templates/hooks/` counterpart with no tolerance; the installed side is the location `core.hooksPath` activates and not `.git/hooks/`, and the comparison is over content, the executable bit being R11's | spec:§16, `#199` |
    | TC-OBS-147 | this reference §9 / `make gates` — the spec-fence step | contract | cli | §9's verbatim `pre-commit` block is extracted by the stated rule — the lead-in "Generated `pre-commit`:" occurring exactly once, the first non-blank line after it opening a fence, the body strictly between that fence and the next closing one — and `cmp`ed against the template with no normalization; identity exits 0 and a one-character difference in the body is red naming the document | spec:§16, `#199` |
    | TC-OBS-148 | this reference §9 / `make gates` — the spec-fence step | contract | cli | the step **fails closed**: an absent marker, a marker occurring more than once, a marker not followed by a fence, a fence never closed, an absent template and an absent document are each a separate named failure at exit 1 — never a skip and never a silent match on the first occurrence | spec:§16, `#199` |
    | TC-OBS-149 | this reference §9 / `make gates` — the spec-fence step | contract | cli | the step **names what it does not compare**: §9's `post-commit` is narrative prose with no verbatim block, so it has no specification copy to guard, and the note says so on every run; the step is **one step inside** `make gates`, so the target's exit code is not a fence verdict | spec:§16, `#199` |

**Added — two `TC-SCAF` rows** in §5.7, in the "(hook rider)" shape
`TC-SCAF-17` (`:3079`) already established there for a hook fact inside the
E-SCAFFOLD card:

    | TC-SCAF-47 | `E-SCAFFOLD / present, identical to its template × make gates — its installed-copy drift step` (hook rider) | contract | cli | all five pair-list members byte-identical to their templates, the tracked hook pair included → the drift step → exits 0, its summary naming five guarded pairs and its not-compared note naming eight | spec:§16, `#199` |
    | TC-SCAF-48 | `E-SCAFFOLD / present, drifted from its template × make gates — its installed-copy drift step` (hook rider) | contract | cli | a one-byte divergence planted in either tracked hook → the drift step → **fails**, naming that pair; proven by the existing fixture's per-row red cases with no fixture code added, the fixture reading the table through `--list` | spec:§16, `#199` |

**Rewritten — four rows and one paragraph** whose text states the figure
three:

- `TC-SCAF-10` (`:3072`) — "all three pair-list documents byte-identical" →
  five pair-list members.
- `TC-SCAF-46` (`:3108`) — "all three pair-list documents identical" → the
  same correction; the row's own assertion (the target's exit code is not a
  drift verdict) is unchanged and becomes more true, not less.
- `TC-OBS-54` (`:3621`) — "over the three-pair data list" → five-pair.
- §5.7's P3 partition paragraph (`:3051-3059`), class (i) "**pair-list
  templated** — `PROMPT.md`, the skill file, the rule file: the only three
  the drift step compares" → the list gains the tracked hook pair, with the
  note that those two belong to E-HOOKS's file set and are on the step's
  list without being members of this card.

`TC-SCAF-15` (`:3077`) and `TC-SCAF-16` (`:3078`) are **not** rewritten:
both are worded over "one pair-list document", which stays true.

**The revision paragraph** the document's convention requires (the last is
"Revision 64 records the amendment …" at `:1001`) records the amendment, the
spec revision, the six added rows, the four rewritten ones, and that no row
is reclassified.

## Test obligations

Rows land in `docs/v0-test-design.md`; §13's counts are recomputed by the
script and never by hand.

1. **The two new pair rows are proven red by the existing fixture, with zero
   fixture code changed.** `./scripts/check-installed-copies-fixture.sh`
   exits 0 and its summary line reports **five** guarded rows; the applier
   further shows that the per-row red loop ran for the hook rows — a
   one-character divergence, a missing installed copy, a symlink standing in
   for the copy and a symlinked parent directory each red — rather than
   inferring it from the row count. The claim "the fixture covers new rows
   from `--list` with zero code change" is the one this amendment leans on
   hardest, and it is proven, not asserted. Confirmed by reading:
   `scripts/check-installed-copies-fixture.sh:51` reads `--list`, `:68-77`
   builds the tree from it, `:94-158` runs the red cases per row.
2. **The fixture is red against the pre-amendment gate.** Each of the
   spec-fence fixture's plants is run against a `check-hook-fence.sh` in
   which the comparison is stubbed to always succeed, and every plant must
   pass there — proving the assertions discriminate rather than passing
   vacuously. The precedent for demanding this empirically is
   `openspec/changes/the-design-gate-reads-its-own-summary/proposal.md:474-482`.
3. **Identity is green and the extraction is exercised against a
   multi-fence document.** The scratch document carries a second, unrelated
   fenced block after the guarded one, so a rule that scanned for "the next
   fence anywhere" rather than the fence adjacent to its lead-in would be
   caught.
4. **The real comparison is green at the applying commit**:
   `./scripts/check-hook-fence.sh` exits 0 against `docs/v0-spec.md` and the
   template, with its green line and its not-compared note quoted.
5. **Nothing the copies gate checked before stops being checked.** The
   applier enumerates the existing behaviours — the `..` guard, the
   malformed-row refusal, the two irregular-path refusals, the missing-side
   refusals, the empty-table guard, the not-compared note — and states that
   each still runs. Adding rows to a table should change nothing else, and
   saying so after the edit is what makes that a fact.
6. **The not-compared arithmetic is correct after the edit**: the gate's
   note reports **8** unguarded pairs (13 installs from templates minus 5
   guarded), and `installs_from_templates` is unchanged at 13.
7. **`make check-copies`, `make check-hook-fence` and `make gates` each exit
   0** at the applying commit.
8. **Existing rows that must stay green and are NOT rewritten:**
   `TC-SCAF-17` (`docs/v0-test-design.md:3079`), which pins `init`'s
   unconditional hook rewrite — this amendment states that fact beside the
   gate and does not change it; `TC-HOOKS-57` (`:3039`), which pins the
   divergence refusal's wording topic-wise and is untouched by a gate over
   file copies; `TC-PAIR-30` (`:3164`), which owns the hook's exit and
   non-overwrite contract; and `TC-SCAF-15`/`TC-SCAF-16` (`:3077-3078`).
9. **The golden pair is unaffected.** `go test ./internal/scaffold` stays
   green, `TestInitGolden` (`internal/scaffold/scaffold_test.go:29`)
   included; this amendment adds no Go file and edits none.

### The family these rows join, and the brief that named another

This drafting was directed to put the new rows in the **`TC-PAIR`** family.
It does not, and the reason is measured rather than argued.
`docs/v0-test-design.md:3110` opens that family as "### 5.8 TC-PAIR — the
derived pair (the reference §7.8)", and §7.8's derived pair is
`.selftracked/dump.sql` plus `STATE.md` — a freshness state machine, not a
copy-drift comparison. The two senses of "pair" collide by name only. The
families every §16 battery entry has actually used are `TC-OBS` in §8.3 (the
installed-copy step's `TC-OBS-54`–`TC-OBS-57`, the doc-links step's
`TC-OBS-120`–`TC-OBS-122`, the design-counts step's `TC-OBS-127`) and
`TC-SCAF` in §5.7 for the E-SCAFFOLD card's own drift-step column, which is
where this proposal puts them. The direction is disclosed here rather than
silently followed or silently dropped; reversing it is one of the choices
listed below.

## What this change does NOT do

- **It does not pair the shell hook's divergence prose with
  `internal/verb/pipeline.go`'s constants.** The hook's refusal message is a
  hand paraphrase of `divergenceSelectingTest` (`:328-339`) and
  `divergenceRecoveries` (`:341-349`) because a POSIX shell script has no
  import mechanism — a fact `#185` recorded and `#181` restated when it
  deferred "gating that copy" here. What this amendment closes is the
  **file-copy** class: it holds the four copies of the script identical to
  one another. It does **not** make prose equal to a Go constant, and no
  reader should expect a constants-versus-prose gate from it. That
  paraphrase stays pinned topic-wise by `TC-HOOKS-57` and by
  `internal/scaffold/hookscript_test.go`, and a constants-versus-prose gate,
  if it is ever wanted, is a different change with a different failure model.
- **It does not touch the golden pair's gate.** Template versus golden stays
  `TestInitGolden` (`internal/scaffold/scaffold_test.go:29`); nothing here
  duplicates it into a shell gate.
- **It does not change the hook's content, `writeHooks`, or R11.**
  `internal/scaffold/scaffold.go:148-167` writes and chmods both hooks
  unconditionally exactly as it does today; `docs/v0-spec.md:2367` is
  untouched; the hook scripts' bytes are untouched.
- **It does not compare modes.** The installed hooks are executable and
  their templates are not, which `cmp` neither sees nor cares about. The
  executable bit is R11's business under §7, and folding a mode check into a
  copy-drift gate would put one rule's subject inside another's gate.
- **It does not reach `.claude/hooks/`.** Those are Claude Code's harness
  hooks, a different hook system from git's, and task **#215** owns them; the
  name collision is the whole of the relationship.
- **It does not edit §9.** The fence body is unchanged and the
  unconditional-overwrite sentence (`:2896-2900`) is cross-cited, not
  duplicated.
- **It does not ship a sync command.** Neither step copies anything for the
  operator, for the reason the installed-copy step already states: either
  side can be the right one, and a sync command invites running it without
  reading the diff.
- **It does not change `.github/workflows/ci.yml`**, `verify`, any rule's
  partition, the dump, the schema, or any `--json` document.

## Consequences accepted

- **A hand edit to §9's fenced block becomes gate-relevant.** Reflowing that
  block, or reformatting the surrounding prose in a way that moves or
  duplicates the lead-in line, fails `make gates` until the template is
  reconciled with it. That is the intent, and it is a real cost: §9's block
  is prose-adjacent text that a documentation pass would otherwise treat as
  free to reformat. The step's stated extraction rule is what makes the
  failure legible when it happens.
- **The lead-in line "Generated `pre-commit`:" becomes load-bearing text.**
  Rewording it fails the gate until the table's marker is updated with it.
  Accepted deliberately: fail-closed on a marker that cannot be found is the
  property being bought, and the alternative — scanning for the next fence
  anywhere in the document — silently compares whichever block happens to
  come next.
- **`make gates` grows one more step.** Both new comparisons are file reads
  over a 3971-line document and a 24-line template, plus the fixture's own
  scratch tree; no build, no network, no database. The host dependencies are
  unchanged: `make`, `sh`, `git`, `awk`, `grep`, `cmp`, all already required
  by the existing gates.
- **The unguarded count in the copies gate's note drops from 10 to 8**, and
  the two files that leave that count are the two most consequential ones on
  it — the scripts git executes on every commit.
- **One copy of `post-commit` stays unguarded, and is named.** Its
  specification description is narrative prose, so there is no fourth copy
  of it to hold equal; its installed and golden copies are both gated after
  this change. The asymmetry between the two hooks is stated in the spec
  bullet and printed by the gate rather than left for a reader to discover.
- **Publication: nothing new is exposed.** Both gates print repository-relative
  paths and figures already published in tracked files; the fixture prints
  paths under its own temporary directory. No machine identity, no
  environment value and no gitignored content reaches a CI log.

## Choices this ruling does not pin

Listed so the applier does not read a drafting decision as a ruled one. Each
carries this proposal's recommendation.

1. **The `post-commit` pair row.** The task's ruling names only the
   `pre-commit` hook; the second row is this drafting's addition and the
   owner may strike it. **Recommended: keep it.** It is one data row, it
   changes no code and no fixture, `writeHooks` writes both hooks by the
   same unconditional mechanism, and leaving `post-commit` out would leave
   the identical exposure open for the identical reason — a task filed again
   the next day. Striking it means: one pair row instead of two, four
   guarded pairs instead of five, the not-compared count 9 instead of 8, and
   `TC-SCAF-47`/`TC-SCAF-48` worded over one hook. Nothing in the fence half
   changes either way — §9 quotes no `post-commit` block, so that asymmetry
   stands under both branches.
2. **The test-design family.** As set out under "Test obligations", these
   rows join `TC-OBS` and `TC-SCAF` rather than `TC-PAIR`, on the measured
   ground that `TC-PAIR` is §5.8's derived pair. **Recommended: as drafted.**
   The reverse — `TC-PAIR` rows for a hook-template comparison — would put a
   file-drift assertion inside the family that models `dump.sql` and
   `STATE.md` freshness.
3. **A separate script versus a second table kind inside
   `check-installed-copies.sh`.** **Recommended: separate**, as drafted. The
   copies gate's own property (2) says its pair list is data and its rows are
   two paths; a fence row is three fields with a different delimiter, a
   different failure vocabulary and a different extraction step, and folding
   it in would make "the pair list is data" describe two grammars in one
   file. The alternative buys one fewer script and one fewer Makefile target
   at the price of a gate whose `--list` output has two shapes — which the
   existing fixture reads.
4. **How many `TC-OBS` rows the fence step gets.** **Recommended: four**, as
   drafted — one per normative property plus the not-compared assertion,
   following the doc-links step's precedent of a row per property. The
   design-counts step's single row is the alternative reading, and under it
   the fence step is one row and §13's totals move by three instead of six.
5. **Whether the fixture synthesizes its scratch document or copies
   `docs/v0-spec.md`.** **Recommended: synthesize**, as drafted — the gate's
   own run against the real document, seconds later in the same target, is
   what couples to the tracked file, and a fixture that also copied it would
   go red on a real drift with a message about an identity assertion instead
   of about the drift. The alternative (copy, as
   `check-test-design-fixture.sh` does) exercises the document's exact shape,
   which matters more for a parser of prose figures than for a fence.
6. **The `|` field delimiter.** **Recommended: as drafted.** A marker
   carries spaces and backticks, so whitespace splitting is unavailable;
   a tab is invisible in a here-document and survives editing badly. The
   table validation refuses a row whose field count is not three, so a
   marker that ever did contain a pipe fails loudly rather than silently
   comparing the wrong block.
7. **Where `check-hook-fence` sits in the `gates` prerequisite list.**
   **Recommended: immediately after `check-copies`**, the two file-drift
   gates together. The order has no semantics — `make` runs the list — and
   any position is correct.
8. **The unconditional-overwrite fact is stated once, not paraphrased per
   script.** §16's installed-copy bullet states `init`'s unconditional
   rewrite of `.selftracked/hooks/` and cross-cites §9; both scripts' header
   comments carry a one-line pointer to that sentence instead of their own
   prose paraphrase of it — the fact is stated once, in §16, and the scripts
   point rather than restate. **Recommended: as drafted.**

## Evidence anchor

Measured 2026-08-30 (`date +%F`), against commit `82df090` (`git log -1`)
with a clean working tree (`git status --porcelain`, empty). Dump anchor:
`git hash-object .selftracked/dump.sql` → `a8ab270d20a6`. Every command
below is read-only; none wrote to this repository's `.selftracked/`, none
invoked a `selftracked` write verb, none invoked `sqlite3`, and the fence
prototype below wrote no file.

The task, verbatim:

    $ selftracked show '#199' --json
    {"artifacts":[],"epic":"","note":"Owner ruling 2026-08-30: build the
    gate. The installed pre-commit hook joins
    scripts/check-installed-copies.sh's pair table (template
    internal/scaffold/templates/hooks/pre-commit vs the installed
    .git/hooks/pre-commit or its tracked source, whichever the script's
    existing pairs use) and section 9's verbatim hook block gains a fence
    gate against the same template, with a fixture so the gate is proven to
    go red; init's unconditional overwrite of the hook is stated beside it.
    Motivation restated by the owner as serious: after #185 and #181 the
    shell hook carries its own paraphrase of both divergence recoveries,
    sharing nothing with pipeline.go's constants or section 9, so four
    copies are held byte-identical by session discipline alone and a drift
    would surface only at a user's commit. Option 'state the exclusion
    formally' rejected. Adjacent to W9 (#79 #81); route: fix flow if no spec
    sentence changes, else amendment — the context gatherer
    decides.","parked":"","ref":"#199","status":"OPEN","title":"the
    installed pre-commit hook and section 9's verbatim block are guarded by
    no drift gate"}

The installed side, resolved by measurement rather than by the ruling's
hedge:

    $ git config core.hooksPath                     → .selftracked/hooks
    $ git ls-files .selftracked/hooks/
      .selftracked/hooks/post-commit
      .selftracked/hooks/pre-commit
    $ ls .git/hooks/pre-commit
      ls: .git/hooks/pre-commit: No such file or directory

All four copies of the generated `pre-commit`, and both copies of
`post-commit`, byte-identical today:

    $ cmp .selftracked/hooks/pre-commit \
        internal/scaffold/templates/hooks/pre-commit              [exit 0]
    $ cmp .selftracked/hooks/post-commit \
        internal/scaffold/templates/hooks/post-commit             [exit 0]
    $ cmp internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit \
        internal/scaffold/templates/hooks/pre-commit              [exit 0]
    $ cmp internal/scaffold/testdata/golden/.selftracked/hooks/post-commit \
        internal/scaffold/templates/hooks/post-commit             [exit 0]

The fence extraction, prototyped read-only against the checkout — the
structural pass and the comparison pass, exactly as item 2 specifies them,
with `extract` the awk program that skips blank lines after the marker,
requires a fence next, prints the body, and exits 4 when no fence opened and
5 when none closed:

    $ extract docs/v0-spec.md >/dev/null                          [exit 0]
    $ extract docs/v0-spec.md | cmp -s - \
        internal/scaffold/templates/hooks/pre-commit              [exit 0]
    $ grep -cxF 'Generated `pre-commit`:' docs/v0-spec.md         → 1

and every red branch, each planted on a stream and never on a file:

    $ head -3064 docs/v0-spec.md | extract /dev/stdin >/dev/null  [exit 5]
      (the closing fence removed: the block is never closed)
    $ sed '3040d' docs/v0-spec.md | extract /dev/stdin >/dev/null [exit 4]
      (the opening fence removed: the marker is not followed by a fence)
    $ sed '3038d' docs/v0-spec.md \
        | grep -cxF 'Generated `pre-commit`:'                     → 0
    $ sed '3038a\Generated `pre-commit`:' docs/v0-spec.md \
        | grep -cxF 'Generated `pre-commit`:'                     → 2
    $ sed '3049s/$/ /' docs/v0-spec.md | extract /dev/stdin \
        | cmp -s - internal/scaffold/templates/hooks/pre-commit   [exit 1]
      (one trailing space added to one body line)

The fence's anchors in the document, and the template's size:

    $ grep -n 'Generated `pre-commit`:' docs/v0-spec.md
      3038:Generated `pre-commit`:
    $ sed -n '3040p;3065p' docs/v0-spec.md
      ```sh
      ```
    $ wc -l internal/scaffold/templates/hooks/pre-commit          → 24
      (the body runs :3041-3064, 24 lines)
    $ wc -l internal/scaffold/templates/hooks/post-commit         → 61

§9 quotes no `post-commit` block — the asymmetry the fence half rests on:

    $ grep -n 'Generated `post-commit`' docs/v0-spec.md
      (no output, exit 1)
    $ sed -n '3051,3052p' docs/v0-spec.md
      `post-commit` (warn-only): commit touches `meta.production_globs` paths with
      neither `#NN` nor an epic slug in the message → yellow untraced-commit

The pair table and the arithmetic around it:

    $ sed -n '33,35p' scripts/check-installed-copies.sh
      pairs='PROMPT.md internal/scaffold/templates/PROMPT.md
      .claude/skills/selftracked/SKILL.md internal/scaffold/templates/claude_skill.md
      .claude/rules/selftracked.md internal/scaffold/templates/claude_rule.md'
    $ sed -n '89p' scripts/check-installed-copies.sh
      installs_from_templates=13
    $ awk '/var staticFiles/,/^}/' internal/scaffold/scaffold.go | grep -c '{"templates/'
      → 11
    $ sed -n '138,141p' internal/scaffold/scaffold.go
      var hookFiles = []struct{ tmpl, name string }{
      	{"templates/hooks/pre-commit", "pre-commit"},
      	{"templates/hooks/post-commit", "post-commit"},
      }
      (11 + 2 = 13; unguarded goes 13-3=10 → 13-5=8)

The fixture reads the table rather than restating it:

    $ sed -n '51p' scripts/check-installed-copies-fixture.sh
      rows=$(sh "$gate" --list)
    $ sed -n '68,74p;94,99p' scripts/check-installed-copies-fixture.sh
      (the scratch tree is built per row from those rows; the red loop is
       per row: a one-character divergence, a missing copy, a symlink for
       the copy, a symlinked parent)

The unconditional rewrite, in the code and in the spec:

    $ sed -n '143,148p' internal/scaffold/scaffold.go
      // writeHooks writes the pre-commit and post-commit scripts executable,
      // under the selftracked-owned .selftracked/hooks/. Unlike the generated
      // docs (writeStatic), these are always rewritten: they live in
      // selftracked's own namespace, never an adopter's, so a refresh keeps them
      // current rather than preserving a stale copy.
      func writeHooks(root string) error {
    $ sed -n '2896,2900p' docs/v0-spec.md
      exception** (second-pass addendum): `.selftracked/hooks/` is rewritten
      unconditionally on any `init` run that proceeds — ...

The one gated pair among the four copies:

    $ sed -n '29p' internal/scaffold/scaffold_test.go
      func TestInitGolden(t *testing.T) {

§16's own enumeration, and the landed amendment that declined this move:

    $ sed -n '3766,3771p' docs/v0-spec.md
        shaped like the next incident. (2) The **pair list is data**,
        enumerated in the step itself — `PROMPT.md`,
        `.claude/skills/selftracked/SKILL.md` and `.claude/rules/selftracked.md`
        against their `internal/scaffold/templates/` counterparts — and the
        step **names what it does not compare and why**, `.claude/settings.json`
        by name: it legitimately differs from its template because this
    $ sed -n '3775,3776p' docs/v0-spec.md
        false. A later decision to guard a further pair adds a row, not a code
        path. (3) A **red fixture proves it fails**: a planted one-character
    $ sed -n '360,363p' openspec/changes/the-gate-names-its-partition/proposal.md
      - **It does not add the hook pair to the installed-copy drift table.**
        Obligation 4 states the exposure; closing it is a change to §16's
        guarded pair list, which the ruling did not authorize and which
        would need its own red fixture.

The battery's bullet boundaries, for the new bullet's placement:

    $ sed -n '3910,3911p' docs/v0-spec.md
        mutilated document in the work tree.
      - Implementation-phase re-verification of research-pass findings before

The reference's "three-pair" claims — the rider this drafting did not expect:

    $ grep -n 'three-pair\|pair-list documents only\|names exactly three' \
        docs/v0-entity-state-reference.md
      3777 / 3789 / 3797 / 3995 / 4186
    $ sed -n '3792p' docs/v0-entity-state-reference.md
      ... the one member of this card the flag does rewrite unconditionally
      is none of the pair-list documents but the **generated hook pair**,
      which is E-HOOKS's file set (this reference §7.6) ...
    $ grep -n 'three-pair\|the only three' docs/v0-test-design.md
      3052 / 3072 / 3108 / 3621

The next free case ids in each family, at drafting:

    $ for p in OBS SCAF HOOKS PAIR; do grep -o "^| TC-$p-[0-9]*" \
        docs/v0-test-design.md | grep -o '[0-9]*$' | sort -n | tail -1; done
      145 / 46 / 57 / 56
    $ sed -n '3110p' docs/v0-test-design.md
      ### 5.8 TC-PAIR — the derived pair (the reference §7.8)

The wiring, and the revision lines:

    $ sed -n '121,124p;160p' Makefile
      .PHONY: check-copies
      check-copies: ## Fail when an installed generated document drifts from its template
      	./scripts/check-installed-copies-fixture.sh
      	./scripts/check-installed-copies.sh
      gates: build vet test lint fix-check vuln check-pins check-copies check-doc-links check-test-design test-e2e binaries ## Everything a stage close needs
    $ sed -n '13p;1171p' docs/v0-spec.md
      Status: **DRAFT, revision 3.117 — for owner review.**
      (rev 3.117) → this revision.
    $ sed -n '3p' docs/v0-test-design.md
      Revision 64, 2026-08-30.
    $ sed -n '3p' docs/v0-entity-state-reference.md
      Revision 40, 2026-08-30.

Files read this pass, in full or at the cited ranges:
`scripts/check-installed-copies.sh` (whole file, 232 lines);
`scripts/check-installed-copies-fixture.sh` (whole file, 163 lines);
`scripts/check-doc-links.sh` (whole file, 67 lines);
`scripts/check-doc-links-fixture.sh` (whole file, 108 lines);
`Makefile` (whole file, 164 lines);
`docs/v0-spec.md` (`:1`-`:20`, `:880-925`, `:1094-1171`, `:2880-2910`,
`:3015-3060`, §16 `:3727-3930`);
`docs/v0-test-design.md` (`:1-6`, `:440-455`, `:3041-3110`, `:3110-3190`,
`:3589-3632`, `:4152-4176`);
`docs/v0-entity-state-reference.md` (`:1-40`, `:686-706`, `:3498-3600`,
`:3656-3800`, `:3995-3996`, `:4186`);
`internal/scaffold/scaffold.go` (`:57-72`, `:130-170`);
`openspec/changes/the-hook-refuses-to-overwrite-a-pulled-dump/proposal.md`
(`:1-56`, `:701-740`, the format template);
`openspec/changes/the-design-gate-reads-its-own-summary/proposal.md`
(`:1-70`, `:239-470`, `:468-700`, `:684-923`, the closest structural
precedent — a new script, a new fixture, a Makefile target, a §16 bullet, a
revision entry and test-design rows);
`openspec/changes/the-gate-names-its-partition/proposal.md` (`:352-372`);
`openspec/changes/gates-catch-installed-copy-drift/proposal.md` (headings).

## Verification

The commands whose exit 0 closes the story, in order:

1. `./scripts/check-hook-fence-fixture.sh` — exit 0, its summary line naming
   the six assertions it made.
2. Each of the fixture's plants run against a comparison-stubbed
   `check-hook-fence.sh` (test obligation 2) — exit **0** for each, proving
   the assertions discriminate rather than passing vacuously. Recorded as a
   transcript in the application addendum.
3. `./scripts/check-hook-fence.sh` — exit 0 on the real document, its green
   line and its not-compared note quoted.
4. `./scripts/check-installed-copies-fixture.sh` — exit 0, its summary line
   reporting **five** guarded rows, with the per-row red output for the two
   hook rows shown (test obligation 1).
5. `./scripts/check-installed-copies.sh` — exit 0, "5 guarded pairs
   identical to their templates", and the not-compared note reporting **8**.
6. `make check-copies` and `make check-hook-fence` — exit 0 each, fixture
   then check.
7. `python3 scripts/check-test-design.py --manifest test/expected-fail.txt`
   — exit 0, §13's counts recomputed by it and never by hand.
8. `go test ./internal/scaffold` — green, `TestInitGolden` included.
9. `make gates` — exit 0.
10. `git diff --check` — exit 0 for whitespace.

The one negative control worth running by hand before signing, since it is
the whole point of the change: a one-character edit planted in
`.selftracked/hooks/pre-commit`, and separately in §9's fence body, each
turning `make gates` red with the naming message, then reverted — proven on
a throwaway copy of the checkout, never on the working tree, for the reason
both fixtures state.

Tracker evidence a fresh-context reviewer will look for: task **#199** moved
to its terminal status with a `status_note` naming this amendment and the
applying commit; a worklog row whose `gate` field carries the exit-0 results
of 1, 3, 4, 5, 7 and 9 above and whose `review` field records the
fresh-context re-run; the spec's revision line (`docs/v0-spec.md:13`)
reading N, the next free revision, with the matching history entry; and
`docs/v0-test-design.md:3` and `docs/v0-entity-state-reference.md:3` each
reading one revision higher, with §13's figures agreeing with the script's
own output.

## Application addendum (2026-08-30)

Proposal commit `610224f`; applying commit `6de03ef` — 7 files, 754
insertions, 29 deletions (`git show --stat 6de03ef`): `Makefile`,
`docs/v0-entity-state-reference.md`, `docs/v0-spec.md`,
`docs/v0-test-design.md`, the two new `scripts/check-hook-fence.sh` and
`scripts/check-hook-fence-fixture.sh`, and `scripts/check-installed-copies.sh`.
Bookkeeping `4787cdb` (#199 DONE).

**Landed shape.** Spec revision 3.117 → **3.118** (`docs/v0-spec.md:13`,
history entry `:1171`). Test-design revision 65 → **66**
(`docs/v0-test-design.md:3`). Entity-reference revision 40 → **41**
(`docs/v0-entity-state-reference.md:3`). Ids actually used — the drafting's
tentative `TC-OBS-146`–`149` moved: `#216` landed first and took `146`/`147`,
so the applier's re-run gave `TC-OBS-148`–`TC-OBS-151`
(`docs/v0-test-design.md:3680-3683`); `TC-SCAF-47`/`TC-SCAF-48` landed as
drafted (`:3158-3159`) — confirmed this session by `grep -n
"TC-OBS-14[5-9]\|TC-OBS-15[0-1]\|TC-SCAF-4[5-8]" docs/v0-test-design.md`.
The rewritten rows landed at `TC-SCAF-10` (`:3121`), `TC-SCAF-46` (`:3157`),
`TC-OBS-54` (`:3672`) and the P3 partition paragraph (`:3097`), each reading
five pairs, not three. §16's pair-list bullet lands at `docs/v0-spec.md:3791`
(drafted at `:3766`); the new fence-gate bullet at `:3945`; §9's lead-in
marker at `:3063` (drafted at `:3038`). `Makefile`: the `check-hook-fence`
target at `:131-133` and the `gates` prerequisite line at `:170`.

**Two disclosed deviations of letter.** (1) The fixture's `unclosed` plant
(`scripts/check-hook-fence-fixture.sh:97-99,113-133`) drops every later fence
delimiter, not only the guarded block's own closing fence: had the trailing
unrelated fenced block stayed in place, its closing fence would satisfy the
"next closing fence" rule and the document would degrade from
"never closed" to a body mismatch, i.e. a `DRIFT`, not the distinct
never-closed failure the assertion means to prove. (2) The copies-gate
header (`scripts/check-installed-copies.sh:13`) gained exactly the one
prescribed pointer line — `# init rewrites .selftracked/hooks/
unconditionally — spec §9 (and §16's fence-gate bullet)` — placed after the
never-overwrite paragraph (`:4-10`) and before the byte-for-byte paragraph,
and the identical line was carried into `scripts/check-hook-fence.sh:45`.

**Verifier's results (nine criteria, all PASS).** Four red plants on
`mktemp` copies (one-byte divergence, absent/doubled marker, unclosed
fence); the fixture's own summary line naming the plants proven; 5 guarded
pairs (`./scripts/check-installed-copies.sh` → "5 guarded pairs identical
to their templates", not-compared note reporting 8); `make gates` exit 0;
`check-doc-links` exit 0; the fence body `cmp`-identical to the template.

**Re-run this session.** `bash scripts/check-hook-fence.sh; echo $?` →
"check-hook-fence: 1 guarded fences identical to their templates" plus the
`post-commit` not-compared note, exit `0`. `bash
scripts/check-installed-copies.sh --list | wc -l` → `5`.

**Evidence anchor.** Dump sha12 at application `0016e9dabc82`
(`git hash-object .selftracked/dump.sql | cut -c1-12`); date `2026-08-30`
(`date +%F`).
