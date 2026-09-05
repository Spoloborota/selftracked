# Options research: single-writer/no-merge-driver disclosure (#224) and an uninstall/rollback procedure (#225)

2026-09-05. Origin: `docs/research/2026-08-30-v0-state-and-direction.md:163-166,213,215`.
Scope: two OPEN tasks needing an options decision before either is worked.

## Part 1 — #224: state the single-writer model and no-merge-driver limit before install

### 1. What is guaranteed today

**Locking.** Every connection carries `busy_timeout(5000)`
(`internal/schema/schema.go:56-59`); a write connection also takes
`locking_mode(EXCLUSIVE)` + `synchronous(FULL)` (`internal/schema/schema.go:68-69`),
held from first write to close (`internal/schema/schema.go:103`; enforcement-map
row `docs/v0-spec.md:2411`: "Single writer | EXCLUSIVE locking (first write →
connection close) | any process"). A concurrent reader can get `SQLITE_BUSY`
for a write verb's duration; both retry within `busy_timeout`, and a final
BUSY exits 2 as `{"error":{"code":"busy"}}` (`docs/v0-spec.md:1775-1783`,
mapped at `internal/cli/exitmap.go:25,42-43`). This is a **same-machine**
guarantee only — it says nothing about two machines each holding their own
`db.sqlite` and syncing through git, the case this task is about.

**The pre-write divergence check.** `divergenceCore`
(`internal/verb/pipeline.go:384-429`) runs before the write pipeline's own
transaction: it reads the tracked dump and the sidecar hash with plain
`os.ReadFile` (`internal/verb/pipeline.go:385-386`, untransacted, matching
task #217's description) and, on a hash mismatch, opens the live DB
**read-only** (`schema.OpenRead`, `internal/verb/pipeline.go:420`) to
recompute the dump in memory and classify the mismatch. It detects that this
machine's tracker has drifted from the tracked file; it cannot detect or
prevent a **second machine** writing concurrently — that is git's job, one
`git pull`/`merge` later.

**What the spec says.** Axiom 3: "Single writer at a time; git is the only
sync channel. A violated axiom surfaces loudly (§8.4) — never as a silent
merge." (`docs/v0-spec.md:1676-1677`). Non-goals: "multi-writer merge
(never, by thesis)" (`docs/v0-spec.md:1717`). `PROMPT.md:157-166` (§8.4
"Sync") states the same thing operationally: exclude the per-machine files
from any file-sync service, and "True two-writer accidents surface as
textual conflicts in `dump.sql` or duplicate-key `load` failures — loud by
construction, never a silent automatic merge (no merge driver ships)."
`PROMPT.md:123-126` names the "both sides hold unique work" case explicitly
and tells the reader to stop and reconcile manually.

**Conclusion:** the spec already treats this as **decided**, not open — the
single-writer axiom and "no merge driver, ever" are ratified thesis
statements, not implementation gaps. What is missing is not a mechanism but
a **read site**: none of this reaches an adopter before `init`. `README.md`
(grepped for `single`, `writer`, `merge`, `concurren`) has zero hits;
`internal/scaffold/verb.go:51-53`'s `init` output and
`internal/scaffold/activate.go:53-56,64-79`'s `takeoverAdvice`/`chainingRecipe`
cover only git-hook takeover vs. chaining, never sync. The limit is stated
exactly once, in `PROMPT.md`, generated **into** the adopting repo and read
only after `init` has already run.

### 2. Merge-lab reproduction

Reproduced on a throwaway clone of this repository in the private working
folder (`git clone`, not shown at an absolute path here). Two branches
(`branch-a`, `branch-b`) forked from the same commit; each ran
`create --title "merge-lab task <A|B>"` and committed the refreshed
`.selftracked/dump.sql` + `STATE.md`. Both writes landed on the same
next-free id because both databases were built from the same tracked dump —
this is the "two agents on two branches" scenario, not a hypothetical.

**Plain merge — textual conflict, as promised.** `git merge` between the two
branches produced conflicts in both tracked files:

```
Auto-merging .selftracked/dump.sql
CONFLICT (content): Merge conflict in .selftracked/dump.sql
Auto-merging STATE.md
CONFLICT (content): Merge conflict in STATE.md
Automatic merge failed; fix conflicts and then commit the result.
```

Three conflicting hunks in `dump.sql`: the header line (`tasks=278
body_sha256=…` — the two branches computed different hashes over the same
task count), the new `INSERT INTO tasks (... 278 ...)` row (title `A` vs.
title `B`), and the new `INSERT INTO events` row for the create. `STATE.md`
conflicted on its one new "Recent activity" line. This matches
`PROMPT.md:164-166`'s claim.

**Naive "keep both" resolution — loud failure, exactly as documented.**
Resolving by keeping both `INSERT` lines (simulating a resolver who thinks
both tasks are real and wants neither dropped) and recomputing the header's
`body_sha256` to pass the dump's own integrity gate, `selftracked load
--force` refused:

```
{"error":{"code":"refused","message":"dump refused: tasks row: constraint
failed: UNIQUE constraint failed: tasks.id (1555)"}}
```

Exit 2 — loud, matching "duplicate-key `load` failures"
(`PROMPT.md:165`).

**Naive "pick one side" resolution — NOT loud. Silent, undetected data
loss.** Re-running the merge with `git merge -X ours` (a resolver who
tells git to prefer one side wholesale rather than editing by hand)
produced:

```
Auto-merging .selftracked/dump.sql
Auto-merging STATE.md
Merge made by the 'ort' strategy.
```

Exit 0, **no conflict at all** — git resolved the overlapping hunk in favor
of `ours` and dropped branch B's `INSERT` (task and event) entirely, with a
self-consistent header hash (only `ours`'s content remains, so the hash
recomputed over it matches). `selftracked load --force` then loaded cleanly
and `selftracked verify` reported **`verify full: 0 violation(s), 28
advisory`** — fully green. Branch B's task is gone from the tracker with no
error, no warning, no advisory line naming it. This directly contradicts the
"never a silent automatic merge" framing in `PROMPT.md:166`: git's own
`-X ours`/`-X theirs` strategies (and a human who resolves a conflict by
deleting one side's block rather than keeping both) produce a merge git
calls clean, that `verify` cannot distinguish from a merge with no accident
at all, because `verify` only checks the dump's internal consistency
(byte-agreement, FK integrity, audit-trail completeness) — it never had
branch B's row to compare against.

The clone was created under, and removed from, the private working folder;
nothing outside it was touched.

### 3. Options

| Option | What it prevents | What it costs | Spec impact | Excluded already? |
|---|---|---|---|---|
| **(a) Document only** — one paragraph, read *before* `init`, stating: one writer at a time, no merge driver, sequence branches (rebase/serialize, never merge two tracker-touching branches independently) | The adopter finds out at merge time instead of at decision time; does not change any runtime behavior | Near zero — a few lines. Natural site: `README.md:51-54`'s existing "Colocation posture" bullet already promises "abandoning is deleting it" without ever stating the writer limit that makes concurrent branches dangerous in the first place; a sibling bullet or an addition to the `> **No compatibility promises yet.**` block (`README.md:21-25`) before `## Quick start` (`README.md:59`) is the pre-install read site the origin research asked for | None — restates axiom 3 and the non-goal, doesn't change them | N/A (this is the option the spec already implies is due) |
| **(b) A git merge driver for `dump.sql`** (`.gitattributes` `merge=` + a driver binary that loads both sides and re-dumps) | Would turn a two-writer accident into an automatic (if lossy or ambiguous) merge | Substantial: needs an id-reallocation policy for colliding AUTOINCREMENT ids (which side keeps 278, which gets renumbered — and every FK/event reference to the renumbered id must follow), a rule for interleaving the append-only `events` table by `seq` (a strictly ordered column with no natural cross-branch order), and reconciling two `STATE.md` projections. Feasibility is doubtful given the deterministic-dump and append-only-events design (`docs/v0-spec.md` schema notes) — a `load` would need semantics for exactly what `PROMPT.md:165` calls the loud case, i.e. it would have to *decide* something the tool currently treats as data loss to prevent silently, or the driver just becomes automation for the current stop-and-choose recipe | Large — this is the multi-writer merge the non-goals list rules out by name | **Yes.** `docs/v0-spec.md:1717` states "multi-writer merge (never, by thesis)" as a v0 non-goal, and axiom 3 (`docs/v0-spec.md:1676-1681`) frames single-writer as a deliberate, evidence-backed architectural choice (citing what multi-writer cost the niche's most popular tool), not a stopgap. Building (b) would be a direct reversal of a ratified thesis point, not a routine amendment |
| **(c) Refuse when the dump is not ancestor-consistent** | N/A — already exists | N/A | None | **Already implemented.** `load`/`verify`'s divergence machinery (§8.4, `internal/verb/pipeline.go:384-429`, PROMPT.md's four-branch recipe at `PROMPT.md:66-129`) already refuses on a hash mismatch between the tracked dump and its sidecar, and `load` already refuses on a duplicate id (reproduced above). What it does **not** and structurally **cannot** detect is the "silent pick-one-side" case above, because by the time `load` sees the merged file, the losing branch's data has already been deleted by git's own merge machinery, with nothing left in the file to compare against |

### What is settled / what survives for the owner

**Settled by this research:** option (b) is excluded by an already-ratified
spec thesis (`docs/v0-spec.md:1717`, axiom 3) — pursuing it needs a spec
amendment reversing a decided, evidence-cited principle, not extending one.
Option (c) is already built; its only gap (the git-level silent-loss case)
is not fixable by tightening `load`/`verify`, because the data is gone
before either verb runs. That leaves option (a) as the only actionable
item, sharpened by the merge-lab evidence beyond the origin research's
one-liner: not just "one writer at a time" but that **git's own conflict
resolution can silently discard a branch's tracker writes with no error
from selftracked at any stage** — "sequence branches" is a hazard-avoidance
instruction, not a style preference. **No fork survives for the owner**:
the recommended text (a doc-only addition to `README.md:51-54`/`:21-25`,
citing the merge-lab finding) is the only option the evidence leaves
standing.

---

## Part 2 — #225: uninstall / rollback procedure

### 1. Inventory of what `init` writes or modifies

| Path | Created / modified | How to tell it is ours | Safe to delete / must be restored |
|---|---|---|---|
| `.selftracked/` (db.sqlite, dump.sql, hooks/, sidecar files) | Created | Whole directory is selftracked's own namespace | Delete the directory outright |
| `.selftracked/hooks/pre-commit`, `post-commit` | Created, always rewritten on `--force` (never preserved) | Tracked, `.selftracked`-namespaced (`internal/scaffold/scaffold.go:149-151`); no adopter file ever lives here | Delete with `.selftracked/` |
| `.gitignore` | Created if absent; **merged** (lines appended) if present, under a `# selftracked` header comment (`internal/scaffold/scaffold.go:397-406`) — the template itself also opens with a `# selftracked` comment (`internal/scaffold/templates/gitignore:1`) | The `# selftracked` comment block is the marker | Delete the marked block; leave the rest of the file. `GitignoreEntries()` (`internal/scaffold/scaffold.go:418-429`) is the authoritative line list if a script needs it, rather than re-deriving it |
| `PROMPT.md`, `AGENTS.md`, `.claude/rules/selftracked.md`, `.claude/skills/selftracked/SKILL.md`, `docs/decisions/_template.md`, `docs/research/README.md`, `docs/decisions/README.md`, `work/README.md`, `work/runs/README.md`, `work/reports/README.md` | Created **only if absent** (`writeStatic`, `internal/scaffold/scaffold.go:296-311`); never touched again, even on `--force` | **No marker.** None of these templates carries a "generated by selftracked" header — checked `internal/scaffold/templates/PROMPT.md:1-5`, `AGENTS.md:1-5`, `claude_rule.md:1-5`, `readme_research.md:1-5`; only `STATE.md` self-identifies ("Generated by `selftracked state`; do not hand-edit") | **Not mechanically distinguishable** from a same-named file the adopter wrote independently or hand-edited after `init`. A rollback script cannot tell "ours, untouched" from "ours, since edited" from "coincidentally same path, adopter's own content" |
| `docs/research/`, `docs/decisions/`, `work/`, `work/runs/`, `work/reports/` (directories) | Created (`makeDirs`, `internal/scaffold/scaffold.go:190-203`), seeded into the path dictionary (`seedPathDictionary`, `:275-289`) | Directory existence only; also seeded as `path_dictionary` rows inside `.selftracked/db.sqlite` (gone once that's deleted) | Safe to remove **only if empty** — anything an adopter subsequently put under `docs/research/` etc. is real project content, not selftracked's |
| `.claude/settings.json` | Written **only if absent** (`writeStatic`); if it already existed, it is preserved untouched and `preservedNotice`/`settingsRecipe` (`internal/scaffold/scaffold.go:324-368`) print what the adopter must hand-merge instead | If `init` wrote it, its content is exactly `internal/scaffold/templates/claude_settings.json` (a `permissions.deny` block plus one `SessionStart` hook) — diffable against the template, no in-file marker | If it matches the template byte-for-byte, delete it; if the adopter had a pre-existing file, `init` never touched it (no restore needed — nothing was overwritten) |
| `core.hooksPath` git config **or** two guarded lines in the adopter's own hook scripts | Config value set (`git config core.hooksPath .selftracked/hooks`) on a clean repo (`takeoverAdvice`, `internal/scaffold/activate.go:53-57`); OR, on a repo with existing hooks, the owner is told to hand-add `[ ! -x .selftracked/hooks/<name> ] || .selftracked/hooks/<name> [\|\| exit $?]` lines to their own `pre-commit`/`post-commit` (`chainingRecipe`, `internal/scaffold/activate.go:64-79`) — **`init` never edits the adopter's hook file itself**, it only prints the recipe | `git config --get core.hooksPath` for the takeover case; the guarded existence-check line, verbatim, for the chaining case | Takeover: `git config --unset core.hooksPath` restores git's default `.git/hooks` lookup — nothing to restore since no pre-existing hook could have been present in that branch (`hookActivation`'s guard, `internal/scaffold/activate.go:16-34`, only offers takeover when the incumbent location was empty). Chaining: the owner deletes the one line by hand from their own file — it was never selftracked's to restore |

### 2. Is rollback possible today without hand work

**No backup mechanism exists.** Grepped `.bak`, `preserve`, `backup` across
`internal/scaffold`: the only hits are the `preserved`/`preservedNotice`
machinery (`internal/scaffold/scaffold.go:296-311,324-368`), which is a
**skip-list**, not a backup — it names files `init` left alone, it does not
snapshot anything `init` overwrote (init never overwrites an existing
generated doc or an existing `.claude/settings.json`; the only files it
does overwrite on `--force` are its own — dump, STATE.md, the hooks under
`.selftracked/hooks/`, none of which pre-existed by definition of that
directory being selftracked's own namespace).

**No marker header exists** on the generated docs (established above), so a
script cannot tell "selftracked wrote this, pristine" from "selftracked
wrote this, since edited" from "the adopter's own file, `init` left it
alone." The only reliable signal is a diff against the embedded template
bytes (`content_test.go` pins them for CI), and that only says "matches /
doesn't," not "was this ever touched by init."

**The spec is silent.** Grepped `uninstall|rollback|remove|teardown` across
`docs/v0-spec.md`, `docs/decisions/*.md`, `README.md`: zero hits for any of
those words in this context (the only "remove/rollback" hits are unrelated —
SQLite's rollback-journal mode, task-graph edge removal, epic-close
transaction rollback). The closest thing to a stated procedure is
`README.md:51-54`'s "Colocation posture" bullet: "Adopting is a directory;
abandoning is deleting it (plus dropping the one chained line from your
hook)." This is accurate only for the **chaining** branch and only for
`.selftracked/`; it says nothing about the takeover branch's
`core.hooksPath` config, `.gitignore`'s merged block, or any of the ten
generated docs.

### 3. Options

| Option | Effort | Spec impact | Risks | Data settles it how |
|---|---|---|---|---|
| **(a) Documented manual procedure** (a README/PROMPT.md section: ordered steps — `git config --unset core.hooksPath` **or** remove the guarded line from the adopter's own hook; remove the `# selftracked` block from `.gitignore`; `rm -rf .selftracked/`; leave `PROMPT.md`/`AGENTS.md`/`.claude/rules|skills/selftracked/`/the READMEs in place unless the adopter wants them gone, since there is no way to prove they're untouched; remove the seeded directories only if empty) | Small — a documentation change, no code | None — pure prose, no verb behavior changes | The only risk is documentation drift if a future `init` starts writing a new file this list doesn't name — mitigated by testing the doc's file list against `staticFiles`/`hookFiles`/`defaultRoots` (this table already is that cross-check) | Directly buildable today from the inventory above; nothing blocks it |
| **(b) A `selftracked uninstall` verb** (spec §6 amendment: remove `.selftracked/`, unset `core.hooksPath` if it points there, print (never auto-edit) the chaining-line and settings.json removal reminders since those live in files selftracked doesn't own, `--dry-run` to preview) | Medium — new verb, tests, golden fixtures, and a design decision on the un-markable generated docs (leave them, always; or add a delete flag the owner must pass explicitly, since there's no way to tell if they were hand-edited) | Real — a new verb needs a spec section, review, and a decision on the marker gap this research surfaces (adding a generation marker retroactively is itself a spec/format change to every template) | The dangerous case is exactly the takeover branch touching the adopter's own hook file or `.claude/settings.json` if it ever mis-detects "ours" — a false positive there deletes the adopter's own gate or settings. The chaining case is the sharper risk: nothing in `init`'s output today marks *which* line in the adopter's hook is selftracked's beyond the guarded-existence-check text itself, so an uninstall verb touching that file at all would need to grep for that exact string, tolerate hand-formatting drift, and still never touch anything else in the file | Not settled by this research alone — it is a real value trade-off (ship a verb vs. accept manual steps) that depends on how often abandonment actually happens, which this repository has no data on yet (zero recorded abandonments) |
| **(c) Both, doc first** | Same as (a) now, (b) later if warranted | (a) alone now; (b) deferred | None beyond (a)'s | This is the low-regret ordering regardless of the (b) decision: the doc is needed either way (an uninstall verb's own spec section would restate it), and it costs nothing to write now |

### What is settled / what survives for the owner

**Settled by this research:** the manual procedure is fully specifiable
today from the inventory table above — every path `init` touches is
enumerated with an exact test for "is this ours" and an exact rollback
action, so option (a) needs no further research and could be written
directly into `README.md` or a new section of `PROMPT.md`'s generated
template. **A genuine fork survives for the owner**: whether to also build
option (b) now, defer it, or decide it is not worth building at all,
because that is a value judgement (effort of a new verb + the unresolved
marker-gap design question, against zero observed abandonments so far) that
this research cannot dissolve with evidence — it depends on how much weight
the owner puts on "someone abandons a repo and gets it wrong by hand"
versus the cost of building and maintaining a verb whose riskiest failure
mode is deleting a repo's own pre-existing gate.
