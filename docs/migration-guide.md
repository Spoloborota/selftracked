# Migrating an existing project into selftracked

This is the generic guide for adopting selftracked on a repository that
already tracks its work in prose — backlog tables, epic files, campaign
documents. It is written against the `import` verb as shipped in v0 and
was walked against the importer's own fixture corpus; the field names and
behaviors below are the ones the code accepts, not an aspiration.

The one-line summary: **derive a corpus from your prose, rehearse the
import against a disposable clone until `verify` is green, then install
and import for real.** Migration is partial by design; the boundary is
stated below so nothing is lost by surprise.

## 1. The adoption posture

selftracked colocates: it never replaces your project's existing gates or
layout. Adoption is **staged** (spec §9): the Claude Code plugin's
`/selftracked:init-tracker` skill conducts nine stages — enable, detect,
binary, `strk init`, layout, instructions, settings, git hooks, verify and
record — and every write to a file you own is a question, then a diff, then
a write. `strk init` itself writes inside `.selftracked/` and nothing else
(`STATE.md` included; the layout stage can move it to the repository root):
the database, the tracked dump, the generated git hooks, the instance's own
ignore file (your root `.gitignore` is not touched) and the seeded class
roots, all under the instance; the layout stage maps a root into the
repository only when you say so. If your repository already runs git hooks
— a set `core.hooksPath` or a live pre/post-commit — the detect stage sees
that and the git-hook stage offers a chaining line instead of the takeover
command: your gates stay authoritative, selftracked's hook runs as a
subprocess call added to yours. Without the plugin the same stages are
yours to walk by hand, and `strk verify --install` says which choices are
still unrecorded.

**Activation is per machine, and every clone needs it again.** The hook
scripts are tracked and travel with the clone; the `core.hooksPath` setting
that makes git run them is local configuration and does not. So the plugin's
SessionStart hook (or the plugin-free one the settings stage can commit)
checks the effective hook location at every session start and, when the
gate is not live there, prints one warning line naming both repairs — the
takeover command if your repository runs no hooks of its own, the chaining
line if it does. It only warns: the hook always exits 0 and never blocks a
session.

selftracked v0 targets POSIX environments: its hooks are POSIX `sh` and
its gate suite is exercised by CI on Linux and macOS, while on Windows
the hooks run under Git-for-Windows' `sh` and CI covers only the dump's
byte-determinism there — a stated limitation (spec §9).

## 2. What migrates, and what does not

**Migrates** (through `import`):

- Epics: slug, goal, status (including terminal states), status note,
  close sweep, acceptance criteria with met/evidence.
- Stories per epic: id (`S1`, `S2`, …), title, status, DoD.
- Tasks: title, status (including `DONE`, `WONT-DO`, `DUPLICATE` with
  its canonical, `IN-REVIEW`, `NEEDS-TRIAGE`), a free-text note, an
  optional owning epic, an optional explicit date. A task slated as a
  future increment sets `future_increment: true` and MUST name its
  epic — the importer maps "planned for later inside this epic" to epic
  homing, never to `park`.
- Worklog episodes: per-epic rows with state, cited commits, gate and
  review evidence, notes.
- Path-dictionary rows (class/scope/root).

**Does not migrate** — this belongs to the prose layer and stays there:

- Prose registries and narrative planning documents themselves. The
  corpus is *derived from* them; the documents remain the historical
  record in your repository.
- Per-file status headers and their index-sync gates.
- Pointers to non-file targets — they degrade to free-text notes on
  import, never to typed references.
- Owner steers recorded only in campaign prose, where the unblocked work
  was never modeled as a blocked story: they import as notes; no unblock
  event is synthesized, because there is no block row to resolve.

## 3. Reconcile before you import

The tracker's close gates are stricter than hand-kept files, by design.
Source inconsistencies must be resolved in the corpus **before** import,
not imported as-is: a closed epic whose cards were never flipped, a
duplicate pointing at a task that is itself a duplicate, a story status
your prose contradicts. The importer refuses what it can detect (dup
chains, unknown statuses, out-of-bounds dates, malformed identifiers);
what it cannot detect becomes tracker state you will be correcting
through verbs later — reconciling first is cheaper.

Identifiers are the class worth renaming ahead of time. Every epic slug
must be kebab-case and every story id `S<number>` (`V-<number>` for a
post-close worklog row) — on the identifiers your corpus declares and on
the ones it only references from a story, a task or a worklog row. A
legacy tool's `Auth_2024` is refused by name and left alone: import
never rewrites an identifier for you, because a silently kebab-cased
slug is your data changed without your say. This is not one of the three
relaxations in section 5, and `--legacy` does not admit it.

Two authoring constraints found in real rehearsals:

- A `DUPLICATE` task's canonical must precede it in the corpus: `dup_of`
  is the canonical's assigned integer id, and on a fresh instance ids are
  assigned in corpus order (the canonical's 1-based position). It is
  resolved against already-inserted tasks, so a forward reference
  refuses.
- The md-table format cannot express a bundled increment; split such
  rows per increment, or author in JSON.

## 4. The corpus

`import --file corpus.json --format json [--legacy]`. There are two
readers and they do not carry the same corpus — **md-table has no
`criteria` section, so epic acceptance criteria are JSON-only** and an
adopter who authors in md-table loses them by choosing the format.
Section 4.1 states the md-table shape in full; the JSON shape, exactly
as the fixture corpus exercises it, is:

```json
{
  "paths": [{"class": "src", "scope": "web", "root": "web/src"}],
  "epics": [{
    "slug": "demo", "goal": "demonstrate the backfill",
    "status": "CLOSED", "close_sweep": "2026-01-05",
    "criteria": [{"text": "owner attests the migration",
                  "met": true, "evidence": "owner noted"}]
  }],
  "stories": [
    {"epic": "demo", "id": "S1", "title": "first story", "status": "DONE"}
  ],
  "tasks": [
    {"title": "a backfilled task", "status": "DONE",
     "note": "closed: shipped in the backfill", "epic": "demo"}
  ],
  "worklog": [
    {"epic": "demo", "story": "S1", "state": "DONE",
     "commits": "<sha>", "gate": "go test ./..."}
  ]
}
```

**A corpus that inserts nothing at all is refused** — in either format,
because the check sits above both readers rather than inside one. The
refusal distinguishes its two reasons, since they call for different
actions: nothing was recognized in the file (an md-table whose headings
are mis-cased or absent, an empty JSON object), or every recognized
section was found and empty. The first is a syntax problem to hunt for;
the second is not.

Dates are **git-first**: a worklog row citing real commits gets its date
from git (author date of the newest cited commit), out-voting any
narrative date — a calendar-day disagreement is warned about and the
warning is corpus-audit material. An explicit `date` field is an
ordinary source for any import. Cite only strings that actually resolve
as commits in the repository: a sha-shaped string that does not resolve
imports silently and fails later at `verify` (R5). Resolving is the
floor, not the bar — R5 asks whether a sha exists, never whether it is
*this* story's work, so cite the commits that actually closed the
increment and use a `legacy: <why>` cell where they are not recoverable.
The same holds for a DONE story's **`dod`**: fill it from what the
source says closed the story. Where the source says nothing, leave the
field empty and let the count carry it — nothing in the importer or in
`verify` reads `dod`, so section 9 has you report the number of DONE
stories whose `dod` is empty rather than write a placeholder into every
one of them. Section 9 is where both are audited.

A JSON task row may also carry `links` and `artifacts`, each an array:

```json
{"title": "Wire the export path", "epic": "demo",
 "links": [{"type": "depends", "target": "#3"}],
 "artifacts": [{"path": "research@backend:2026-05-01-export.md", "role": "home"}]}
```

`links[].type` is `depends`, `relates` or `supersedes` — never
`duplicates`, which the task's own `dup_of` field owns exclusively.
`links[].target` is either an **absolute, already-present** task that
existed **before this batch** (`"#3"`, resolved the way `dup_of` resolves
its own target — a corpus author cannot know a batch AUTOINCREMENT id) or
a **same-batch position** (`"tasks[2]"`, a 0-based index into this same
corpus's `tasks[]` array, resolved once the whole batch has assigned
ids). The two spellings are disjoint id spaces: an absolute `#id` that
resolves to a task this same batch inserted is refused `usage`, naming
the position to use instead — e.g. `links[].target #7 names task 3 of
this batch; spell it tasks[2]` — since a corpus author cannot know a
batch's assigned id in advance, so an absolute id landing inside the
batch is an accident, never an intention. `artifacts[].role` is one
of the closed vocabulary `home`, `origin-research`, `evidence`,
`grounding`, `decision-package`, `adr`, `workdir`, `output`, `report`,
`run`; `artifacts[].path` is a class[@scope]:relpath reference — the same
spelling `link`'s own second argument takes — and the file it names must
already exist on disk under the registered root at import time unless the
class is `ephemeral`, exactly as a live `link` call requires. A task whose
corpus row names a `role: "home"` artifact clears an R13 advisory on
import; a task with neither field is unaffected. **md-table cannot express
either field** — a task authored in md-table cannot carry a link or an
artifact, the way an epic authored in md-table cannot carry `criteria`;
author the task in JSON if it needs one.

### 4.1 The md-table corpus

`import --file corpus.md --format md-table [--legacy]`. Decide this
first: **md-table carries no `criteria` section.** Epic acceptance
criteria cannot be expressed in it at all, and nothing warns you — the
import simply lands an epic with no criteria rows. If your epics carry
criteria, author in JSON.

What md-table does carry is five sections, one markdown table each,
each introduced by a `## ` heading. The headings are **lower-case and
exact**: `## Tasks` is not a spelling variant, it is refused with
`unknown section "Tasks"`. A heading may appear at most once — a
repeated section is refused as a duplicate — and a known section that is
blank or omitted is fine **as long as another one carries rows**, under
section 4's empty-corpus refusal. The column names are the JSON field
names:

| Section heading | Columns |
|---|---|
| `## paths` | class, scope, root, ephemeral, note |
| `## epics` | slug, goal, status, status_note, close_sweep, created_at |
| `## stories` | epic, id, title, status, dod |
| `## tasks` | title, status, note, epic, date, dup_of, future_increment, pointer_note, owner_steer |
| `## worklog` | epic, story, state, commits, gate, review, date, note, legacy_reason |

A column outside its section's list is refused, as is a data row whose
cell count does not match its header. The reader reads **every line of
the file**, so a section heading or a table row inside a fenced code
block (three or more backticks or tildes) or an indented one (four spaces
or a tab), **or inside an HTML comment** (from `<!--` to `-->`), is
refused too, naming the construct and the line: keep worked examples of
the format in a separate document, not in the corpus. The same rule
catches a table indented as a list continuation — dedent it — and a
section commented out with `<!--`: delete it or move it out of the
corpus, because commenting a section out does not hide it from this
reader.
Section 3's two authoring
constraints apply here rather than being restated — the md-table-specific
one of the pair is that a bundled increment cannot be expressed, so such
rows are split per increment or authored in JSON.

## 5. `--legacy` — the three relaxations

Historical records cannot satisfy everything the schema demands of new
ones. `--legacy` relaxes exactly three things, nothing else:

1. Timestamps for entities with no git anchor are synthesized (and
   marked in the events trail).
2. Done work without a recoverable commit range is recorded as
   `commits="legacy: <why>"` — visible and accepted rather than blocking
   closure forever. A worklog row's `legacy_reason` field supplies the
   why; without it the row records "imported without commit range".
3. Terminal states (epics: `CLOSED`, `DISSOLVED`; tasks: `DONE`,
   `WONT-DO`, `DUPLICATE`) may be inserted directly; the transition
   matrices gate only the UPDATE path.

Every imported task gets its own events row, unconditionally, and so does
every declared or materialized story and every imported path-dictionary row
(amendment `import-events-cover-stories-and-paths`). Each epic that is
terminal, received worklog rows, or received a terminal story gets one
further, aggregate row carrying the per-worklog-row provenance. A worklog
row has no events identity of its own — no reference grammar exists for
one — and live `worklog add` folds it into its epic or story's row the same
way import does; this is a structural property of the reference grammar,
not a gap in the audit trail. Synthesized timestamps carry the import's wall clock:
re-importing from scratch produces equal state but not byte-identical
dumps — only git-anchored rows are stable across rounds.

## 6. Rehearse against a disposable clone

Never rehearse against the live repository. Keep a disposable local
clone outside the repository, refresh it by pull, and import from
scratch each round:

```sh
git clone --no-local /path/to/project ../pilot-client
cd ../pilot-client
strk init
strk import --file ../corpus.json --format json --legacy
strk verify        # the round's gate: 0 violations
```

A local `git clone` sets the new repository's `origin` to the **source
path** — the directory you cloned from, not whatever remote that
directory pushes to. So a stray push out of a rehearsal clone lands in a
local repository and publishes nothing; the exposure it does have is
that the clone holds a full copy of your project's history, which is why
it is kept outside the repository and is deleted when the rehearsal ends.
A copy made any other way does not have this property — see section 8.

`--no-local` is doing real work here, and it is not the flag this recipe used
to carry. Cloning a local path — with or without `--no-hardlinks`, which only
declines to hardlink — copies the **whole object store**, including commits
reachable from no ref, so a citation that only a stale local object supports
would resolve in the rehearsal clone and pass `verify` there while failing on
CI's full-history checkout and in every real fetch. `--no-local` forces the
pack negotiation a genuine remote performs, so those objects do not ride
along and R5's reachability clause is exercised the way CI will exercise it.
`git clone file:///path/to/project` is the equivalent form and forces the
same transport.

If that clone itself fails — `remote: fatal: bad object …` or
`git upload-pack: aborting due to possible repository corruption` — the
finding is about the **source repository**, not about the rehearsal: the
negotiated transport is asking for objects the source's store does not have.
Diagnose it with `git fsck` in the source, repair it there, and clone again.
A local copy would have hidden the problem, and a `git push` of the affected
branch would have hit the same wall later.

Repeat — delete `.selftracked/`, re-init, re-import — until `verify` is
green and the advisories are ones you have read and accepted. Importer
refusals during rehearsal are findings: file them, fix the corpus (or
the importer), re-run. Real git objects in the clone make the git-first
date engine behave exactly as it will on the live install.

## 7. The live install

Only after the importer round-trips the full corpus with `verify` green.
Adopt first, import second: run the staged adoption on the live repository
— in a Claude Code session, `/selftracked:init-tracker` after the plugin is
enabled there (the README's Quick start has the three install lines) —
through stage 4, `strk init`; then import before the layout, instruction,
settings and git-hook stages, so the rows land on a tracker whose only
writes so far are its own:

```sh
cd /path/to/project
strk import --file corpus.json --format json --legacy
strk verify
```

Then let the remaining stages run: the git-hook stage chains the hooks per
the recipe it prints (subprocess calls added to your existing hooks — never
`source`), and you confirm your own gate still passes end to end. Stage 9
records every choice the stages made (`adopt.hooks_mode`,
`adopt.instruction_host`, `adopt.binary_channel`, `adopt.gitignore`,
`adopt.sql_denial`, `adopt.session_delivery`) and runs the check; without
the plugin, record them yourself:

```sh
strk config set adopt.hooks_mode chained     # or hooks_path, or none
strk config set adopt.instruction_host claude_md
strk config set adopt.binary_channel go_install
strk config set adopt.gitignore merged
strk config set adopt.sql_denial settings
strk config set adopt.session_delivery plugin   # or settings_hook, or none
strk verify --install    # the install partition: 0 violations
```

`verify --install` is a **separate partition**, not part of the `verify` you
ran above: it checks the installation and no tracker data, so a green
`--install` says nothing about your rows and a green `verify` says nothing
about your install. Run it **after** chaining, never before — the six
`adopt.*` keys start empty on a fresh `init`, and an empty key means "no
choice recorded", which the partition reports as a violation until you record
one. Each key takes one value from a closed list the refusal prints; there is
no free-text answer, and no way to write the empty value back. If a later
refactor removes something you recorded — the settings file replaced, the
instruction section deleted — plain `verify` goes red on it, because a
recorded claim that disk contradicts is a defect and not a warning.
Everything the stages touched is left for your review as ordinary
working-tree changes; commit them when satisfied. From here on, state
changes go through verbs only — `prime` is the session-start read, and the
agent contract the plugin carries (`/selftracked:selftracked` and its
reference) is the working contract.

### 7.1 Importing again, into a tracker that already has closed epics

A repeat import — a delta round, a second pass after the corpus moved —
can insert rows under an epic a verb has already closed. The importer
accepts it **by design**: it inserts rows and evaluates no close
condition, so a corpus that omits an epic from its `epics` list and
merely references the slug from a story, a task or a worklog row lands
those children under the closed epic and exits 0. (A corpus that
re-declares the epic is refused `epic-exists`; the seam is exactly the
children-only shape.) The repeat this section sanctions is a **delta**
round, and it is the corpus that differs: re-running an **unmodified**
corpus file is refused `corpus-already-imported`, the whole batch
rejected before any row is written, because the importer fingerprints
the corpus bytes and a task row has no natural key to collide on.

The result is an **R16 advisory** — a CLOSED epic no longer satisfying
the conditions it was closed on. Two consequences worth stating
plainly:

- An advisory does not stop a commit and does not fail `verify`'s exit
  code. The person who must notice is whoever runs `verify` after the
  import, which is where the section 8 advisory census belongs.
- Every R16 finding names its own repair: a homed task in
  OPEN/IN-REVIEW/NEEDS-TRIAGE clears with `edit <id> --detach` or by
  going terminal, and a non-terminal story clears with
  `story dissolve <slug> <sid> --why …`.

## 8. The adaptation handoff — agent-executed onboarding

`init` is deliberately mechanical and the adoption skill conducts the
stages around it; what neither does — deriving the corpus, deciding what
the dictionary should describe, which hooks to chain where — is judgment
work. On an agent-driven project the natural executor is the project's own
agent, and the deliverable that makes the migration repeatable is not a
script but a **handoff instruction** the agent executes. Rehearsed handoffs
share a shape:

- **One fresh copy per attempt.** Each rehearsal starts from a pristine
  copy of the host (a copy-on-write clone takes the whole tree, uncommitted
  prose included, at near-zero cost where the filesystem supports it) and is thrown away, never repaired.
- **Severing the copy's inherited remote is the first act on it** —
  before `init`, before the corpus. A `cp`-class copy duplicates `.git`
  wholesale, so unlike the section 6 clone it inherits the *source's*
  configured remote verbatim; on a machine with cached git credentials
  that is one stray push away from publishing rehearsal state to a live
  remote. The step and its expectation, in the same form as every other
  step here: `git -C <copy> remote remove origin` exits 0, and
  `git -C <copy> remote -v` then prints nothing.
- **Exact chaining lines with their positions and the why.** The host's
  own gates keep running first in pre-commit (they own the repo);
  selftracked's post-commit line goes at the top because a host
  post-commit may exit early. Quote the guarded lines the git-hook stage
  (or `init`'s activation advice) printed.
- **An expectation at every step**: exit codes, the `imported N path(s),
  N epic(s), …` counts line, and the advisory census `verify` should print — class
  and count ("N × R13 and nothing else"). A silent-on-success host gate is
  stated as such, or the executing agent will report its silence as a
  deviation. Any output outside the stated expectation is a finding, not
  something to recover from.
- **A fidelity table**: expected per-status task counts and per-table row
  counts derived from the source prose by independent counting, plus the
  exact commands to reproduce them against the imported dump.
- **The bookkeeping-commit command with explicit staging** (`git add
  .selftracked/dump.sql .selftracked/STATE.md && git commit …`): git refuses a commit
  whose only content was staged by the pre-commit hook when the index
  started empty.
- **A corpus-freshness rule.** A corpus is a derivative of a snapshot;
  when the live prose has moved since, re-derive or delta-check before
  the live install.
- **A deferred-to-owner list**, so the agent does not improvise
  decisions: dictionary scoping, artifact-link sweeps, and the live
  install itself stay with the owner.

**Sufficiency criterion:** a fresh-context agent given ONLY the handoff
reaches `verify` green with the fidelity table matching **and the section 9
fidelity audit passed**, no improvised recovery and no questions asked. The
added clause is not a formality: the table and `verify` are both shape checks,
so a handoff that satisfies them alone has been shown to produce the right
*number* of rows and nothing about what they say. The handoff therefore also
carries section 9's close criterion — `criteria add <slug> --text '$ test -f
<audit document path>'` on the adoption epic — so a fresh agent following it
cannot close the epic on shape alone. Validate by actually running one —
twice, on two fresh copies — before calling the handoff done.

**Multi-subproject hosts.** One repository still means one tracker; the
partition lives in the data: scoped dictionary rows (`paths set
class@scope root`) describe each subproject's real doc roots, epics carry
a subproject prefix in their slugs, and a subproject that is no longer
active imports as terminal records (`park --why` for what remains). Imported
backlog rows reference their prose homes as text, which `verify` surfaces
as R13 advisories for the imported rows that carry **no** epic — a row
homed to a subproject epic is not flagged, its narrative living in that
epic's trail; `link <id> class@scope:relpath --role home` retires the
flagged ones row by row. Both are safely deferred until after the import lands.

## 9. Definition of Done for an import round

Everything above this section checks **shape**. `import` refuses a corpus it
cannot read; `verify` checks that rows resolve, correspond and count. No rule
reads what a row *says*: a corpus whose statuses, DoDs, commit ranges and
dates contradict the prose they came from imports green, verifies green and
matches a count-level fidelity table. A round is done when the shape checks
pass **and** the content has been audited by someone other than the person who
derived it.

**What enforces what, plainly.** Two things here are executable and the rest
is not. Part 5 has you add a runnable criterion naming the audit document's
path to the adoption epic, so `epic close` refuses while that document is
missing — that is a command, and it checks **existence only**. The second is
`strk verify --install`, added as a runnable criterion on the same
epic: it exits 0 only when every `adopt.*` choice is recorded and none is
contradicted on disk, so an adoption that stopped halfway cannot close its
own epic. It checks the **install**, not the import: it reads no tracker row,
and a green `--install` beside a green `verify` are two independent
statements. Whether the audit was
honestly conducted, and whether its verdict was right, is a reviewer's
judgement reading the document and the import story's `gate`/`review` fields.
Nothing lints this guide, so the rest of this section is discipline you keep,
not a gate you pass.

**1. Actor.** The audit is run by an auditor who did not author the corpus and
who is **given** the source prose and the imported corpus (or the dump) and
**nothing from the derivation** — no derivation notes, no mapping table, no
session transcript, no walkthrough from the deriver. Stating it as an input
set is what makes it checkable: the audit record can name what was handed
over, where "has a fresh mind" names nothing. The deriver re-reading their own
work re-runs the judgement that produced it.

**2. Sample.** At least **20 rows, or 10 % of the corpus, whichever is
larger**, drawn by a **stated rule**: `shasum -a 256` the corpus file, take
its leading hex digits mod k as the offset, and take every k-th row in table
order from there. Record the hash and the offset — the reviewer recomputes
them, which is what stops a sample from being chosen after its answers are
known. **Stratify** so every table with rows contributes at least one, and so
that **every DONE story is in the sample when there are 20 or fewer of them**.
Write the sample list down **before** checking starts.

Twenty is a floor with a known reach: it catches a defect present in 10 % of
rows about **88 %** of the time, and a clean twenty bounds the real defect
rate near **15 %**, not at zero (29 rows would bound it at 10 %, 59 at 5 %).
Raise it if you want a tighter bound. The systematic defects this section
exists for — a derivation script that dropped a field, a prose convention read
the wrong way — show up at the first row that has them, which is why the
stratification and the per-field completeness below matter more than the
number.

**3. Check.** For each sampled row, find the source prose it came from and
compare every field that carries meaning — title, status, `dod`, `commits`,
dates, note — recording **match**, **mismatch** or **unverifiable** per field.
Keep "unverifiable" as a real verdict: it is what "the source never said" looks
like, and folding it into "match" is how a silent drop becomes a green audit.

**4. Verdict.** Any mismatch in **status, `dod`, `commits` or a date** fails
the round: re-derive, re-import on a fresh copy, re-audit with a **fresh
sample**. Mismatches confined to wording pass, with the list recorded. A
reworded note is a transcription artefact; a wrong status or commit range is a
false record of what happened.

**5. Record, and make its absence fail a command.** Save the sample, its
derivation (the corpus hash and the resulting offset), the per-row results and
the verdict as a dated document alongside the corpus's derivation notes, and
cite it from the import story's `gate`/`review` fields. An audit whose result
lives only in a session is not evidence.

Then make that document a close condition. On the adoption epic, **before the
import story closes**:

```sh
strk criteria add <slug> --text '$ test -f docs/research/<date>-import-fidelity-audit.md'
```

`criteria check` executes every criterion whose text starts with `$ ` once
this machine approved its exact text (`strk criteria approve`; a criterion
added here is approved as it is stored, one that arrived through `import` or
`load` is not), and `epic close` refuses unless every runnable criterion is
approved here and passes — so the epic cannot be closed while the audit
document is absent. Two limits, so you do not over-read it: it proves the
file **exists** and nothing about what is in it, and it only binds an epic
*this* tracker closes — an epic that arrived already CLOSED through `import`
never went through that gate. Your adoption epic is created live, so it does.

**6. DONE stories carry their evidence, and the residue is counted.** An
imported DONE story carries a `dod` whenever the source states or implies what
closed it. Where the source says nothing, leaving `dod` empty is fine; you may
instead write `legacy: not recorded in the source`, but it is **not
required** — `show` prints any non-empty `dod` as a Definition of Done, and
the string lands permanently in a published dump, so a corpus with fifty such
stories would carry fifty identical sentences that read like DoDs and are not.
The counts below record the same fact without that cost. Its DONE worklog row
cites the commits that did the work where they are recoverable and a `legacy:`
cell with its reason otherwise. Add two counts to the fidelity table — **DONE
stories whose `dod` is empty** and **DONE stories on `legacy:` commits** — so
the unverifiable residue is a number a reviewer reads rather than something
they find by accident.
