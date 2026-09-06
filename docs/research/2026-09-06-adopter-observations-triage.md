# Triage of the 13 adopter-experience observations (task #264)

Date: 2026-09-06. HEAD (this repo, at drafting): `32c968ba91ab`. Task: #264.
Numbers quoted from the tracker are `as of dump 217132b94dc7`.

## 0. Source and method

Task #264 collects "what surprised or seemed inconvenient" from a real,
scratch-repository, end-to-end walkthrough of `init` through a closing
bookkeeping commit, run on 2026-09-03. The walkthrough's own numbered list
runs 1–14 (two of the fourteen are explicitly "pleasant surprise" entries,
not complaints); #264's note folds two of those fourteen into one bullet
("refusals print JSON … and expose the SQLite extended code"), which is why
the task title reads 13 while the source list reads 14. This document keeps
that 13-item grouping and cites the walkthrough's own numbering (`W#`) beside
each.

Method per item: read the cited code path, read the matching spec clause
(`docs/v0-spec.md`, and the compiled-in DDL it quotes verbatim), search the
tracker (`selftracked list --json`, `selftracked show`) and `openspec/changes/`
for prior work, then classify. No task was created; no code was changed.

## 1. Triage table

| # | W# | One-line observation | Classification | Disposition |
|---|----|----|----|----|
| 1 | 1 | Tasks have no `IN-PROGRESS` status; `set-status 1 IN-PROGRESS` is refused | sanctioned by spec | reject — cite spec |
| 2 | 2+3 | Refusals print JSON even without `--json`, and a raw SQLite extended code (e.g. `(1811)`) leaks in an unscreened `set-status` transition | split: sanctioned (JSON-always) / **defect** (code leak) | file a new task for the leak half |
| 3 | 4 | `file not found: docs/research/…does-not-exist.…` truncates the path | sanctioned by spec | reject — cite spec + test |
| 4 | 5 | Sharp contrast in refusal message quality between `worklog add` and `set-status` | reject (style observation, no defect) | reject — no task |
| 5 | 6 | `worklog add 1` silently reads `1` as an epic slug; the refusal never says so | proposal (message-clarity, not spec-mandated) | file a new task, low priority |
| 6 | 7 | Empty index + hook staging the dump/STATE still refuses the `git commit` | already fixed (#19, DONE) | reject — cite #19 |
| 7 | 8 | Hook with no `selftracked` on `PATH` silently skips the gate, exit 0 | sanctioned by spec | reject — cite spec §9 |
| 8 | 9 | `post-commit`'s untracked-production-commit warning never fires (glob pathname-expansion bug) | already filed (#263, NEEDS-TRIAGE) | fold — no new task |
| 9 | 10 | `STATE.md` renders `go build … \&\& go test …` (backslash-escaped `&&`) | sanctioned by spec | reject — cite spec |
| 10 | 11 | `log <id>` shows non-contiguous numbers (`1, 2, 3, 4, 11, 14`) | sanctioned by design (global journal) | reject — cite schema |
| 11 | 12 | `events` rows for `set-status` store the note, never the `OLD -> NEW` transition | sanctioned by spec (stated residue) | reject — cite spec |
| 12 | 13 | Pleasant surprise: `verify` tracks disk state (R10/R11/R13), not only the DB | sanctioned by spec, positive | no action |
| 13 | 14 | Pleasant surprise: `artifacts.relpath` is class-root-relative, so `paths move` needs no link rewrite | sanctioned by spec, positive | no action |

## 2. Per-item detail

### 1 (W1) — No `IN-PROGRESS` status for a standalone task

The task status vocabulary is `OPEN, IN-REVIEW, NEEDS-TRIAGE, DONE, WONT-DO,
DUPLICATE, LABEL` — a compile-time `CHECK` (`internal/schema/ddl.sql:98`,
quoted verbatim at `docs/v0-spec.md:2098`). There is no `IN-PROGRESS` value
for a task; "in work" is a property of a **story inside an epic**
(`stories.status` includes `IN-PROGRESS`, gated to one per epic by
`wip_one_per_epic`, `docs/v0-spec.md:1734, 2165`). This is a deliberate
architectural choice (WIP=1 is per-epic, not per-task) and is exactly what
the walkthrough itself concludes. **Classification: sanctioned by spec.**
The walkthrough's actual ask — that `PROMPT.md`/the CLI usage explain the
*absence* rather than merely enumerate the vocabulary — is a documentation
polish, not a defect; no task is warranted on its own.

### 2 (W2+W3) — JSON-always refusals, and a raw SQLite extended code leak

**Sub-finding A (JSON on every refusal, even without `--json`) is
sanctioned by spec**: `docs/v0-spec.md:2422` — "`--json` on every verb;
errors as `{"error":{"code","message"}}`" — and the dispatcher's own comment
states the reason: "Dispatcher errors are always the JSON object: the
callers that must parse a refusal are agents" (`internal/cli/cli.go:192-193`).
Reject.

**Sub-finding B (the raw extended code, `(1811)`) is a live defect,
narrower than it first looks.** Task **#28** ("Refusal surface is split
between domain messages and raw SQLite text", DONE) and its proposal
`openspec/changes/three-doors-compose-the-refusal-the-driver-used-to-print/proposal.md`
already closed three specific doors: `park`'s status pre-check, `set-status`'s
LABEL-edge screen (`screenLabelEdge`, `internal/verb/tasks.go:1082`), and
`import`'s five vocabulary pre-checks. Its own §4 ("What still returns the
driver's text, and why it must", line 324) names exactly one accepted
residual case — the `stories.blocked` CHECK reached through the `load` door
(pinned by `TC-STORY-25`/`TC-DIM-10`) — and states nothing else is expected
to reach the driver.

But `set-status <id> <STATUS>` takes `target := pos[len(pos)-1]`
(`internal/verb/tasks.go:943`) with **no check that `target` is even a
member of the task status vocabulary** before the write. `setStatus`
(`internal/verb/tasks.go:984-999`) runs only `screenReopenEdge` and
`screenLabelEdge` — both narrow, edge-specific screens — then goes straight
to the `UPDATE`, which the `tasks_transition` trigger evaluates against an
explicit OLD→NEW allow-list (`internal/schema/ddl.sql:270-276`); the trigger
fires for **any** pair not on that list, including a `NEW.status` that is
not a task status at all (`IN-PROGRESS`, or any typo). When it fires, the
dispatcher's fallback path for an unclassified error
(`internal/cli/dispatch.go:40-49`) calls `classify(err)` for the exit/code
and then `emitError(e.Stderr, errCode, err.Error())` — using the driver's
own `Error()` string verbatim. `modernc.org/sqlite`'s `Error.Error()`
formats as `"%s: %s (%v)%s"`, embedding the numeric extended result code
(`/…/modernc.org/sqlite@v1.54.0/conn.go:875`) — which is exactly the
`(1811)` the walkthrough saw.

This is not the `stories.blocked`/`load`-door residue #28 named and
accepted; it is a second, unnamed residual: **any `set-status` target
outside the vocabulary (not just LABEL edges) still leaks the driver's raw
text and numeric code.** **Classification: defect**, distinct from and not
covered by #28. **Disposition: file a new task** — proposed title
`set-status leaks a raw SQLite extended code for a target status outside
the task vocabulary (residue beyond #28)` — scoped to adding one vocabulary
pre-check ahead of `screenReopenEdge`/`screenLabelEdge` in
`internal/verb/tasks.go:984`, on the pattern `park`'s pre-check and
`import`'s five vocabulary pre-checks already established.

### 3 (W4) — File-not-found message truncates the path

`internal/verb/artifacts.go:461`: `refuse("not-found", "file not found: %s",
bounded(full))`, where `bounded` clips at 40 runes
(`internal/verb/tasks.go:1410,1426-1432`, `editPrefix = 40`) — the same
§11.1 render bound the spec states for every argv-echoing refusal
(`docs/v0-spec.md:2422-2423`, "bounded by §11.1's render bound"). This exact
truncation is asserted by test: `internal/verb/artifacts_test.go:103`,
`want: "file not found: " + cut(long+"/absent.md")`. **Classification:
sanctioned by spec, and tested.** Reject. (The walkthrough's underlying
point — that this project's own dated-filename convention,
`docs/research/YYYY-MM-DD-slug.md`, routinely exceeds 40 runes and so is
truncated in exactly the message where the tail matters most — is a fair
observation about the bound's *value*, not about a bug in its
*enforcement*; changing the bound is a spec amendment with cross-cutting
consequences across every other message §11.1 governs, out of this triage's
scope.)

### 4 (W5) — Contrast in refusal message quality

The walkthrough contrasts `worklog add`'s refusal (names the story's state,
explains the model, prints a ready-to-run command) with `set-status`'s
(names nothing beyond the missing flags). Both are genuine, both are
correctly worded for what they check, and the asymmetry reflects how much
context each verb's screen was given, not a specification violation.
**Classification: reject** — a style observation with no single concrete
fix; the closest concrete instance of it (item 2's leak) is already broken
out as its own defect above. No task.

### 5 (W6) — `worklog add 1` silently reads `1` as an epic slug

`worklog add`'s `Sub` is declared `Arity: 1, EpicSlug: true`
(`internal/verb/worklog.go:23`), and `EpicSlug` only strips a leading
`epic:` prefix if present (`internal/cli/dispatch.go:119-133`) — it does
**no** slug-syntax or slug-existence check. `worklogAdd`
(`internal/verb/worklog.go:40-46`) checks `--story`/`--state` presence
*before* anything resolves the slug, so `worklog add 1 --state IN-PROGRESS`
(missing `--story`) refuses with `"worklog add requires --story and
--state"` — a correct message that never mentions that `1` was taken as an
epic slug at all. The CLI grammar (`worklog add SLUG --story SID|V-N --state
ST …`) is exactly what §6.2 specifies; the friction is that the *first*
refusal an adopter meets, when the flags are also missing, gives no signal
about the positional's role. No existing task covers this exact case (#101,
#116, #154, #158 all touch other `worklog add` refusals). **Classification:
proposal** — a legitimate, small message-clarity gap, not a spec deviation.
**Disposition: file a new task**, low priority — proposed title
`worklog add's missing-flags refusal gives no signal that its positional
was read as an epic slug`.

### 6 (W7) — Empty index + hook staging still refuses the commit

Exactly this scenario is already closed: task **#19** ("Bookkeeping commit
with an empty index refuses despite the hook staging dump/STATE", DONE,
epic `pilot-adaptation`) fixed it by making the generated guidance
(`claude_rule.md`/`claude_skill.md` templates and this repo's own instances)
spell the explicit `git add` step with the reason — git's index-must-be-
nonempty-before-the-hook-runs behavior is inherent to git, not fixable by
the hook, and is exactly what this repository's own
`.claude/rules/selftracked.md` states today ("End every session with a
bookkeeping commit … the pre-commit hook stages the refreshed pair"). The
walkthrough reproduced the same git behavior in an adopter repo that had
not yet received the corrected guidance. **Classification: already
fixed.** Reject — cite #19; no new task.

### 7 (W8) — Hook with no binary on `PATH` silently skips the gate

The generated `pre-commit`'s first line is `command -v selftracked
>/dev/null 2>&1 || { echo "selftracked: binary not installed — gate skipped
(install to enable)" >&2; exit 0; }` — quoted **verbatim** in the spec
(`docs/v0-spec.md:3717-3719`) as the intended behavior: a clone without the
tool installed must not be blocked from committing. The walkthrough itself
notes this is correct for that case and only flags the residual risk (a
misconfigured `PATH` silently disables the gate with one easy-to-miss
stderr line). **Classification: sanctioned by spec.** Reject — cite §9;
this is the documented trade-off (fail-open on a missing binary, not
fail-closed), not an oversight.

### 8 (W9) — `post-commit`'s untracked-production-commit warning never fires

This is **already filed**, from the same 2026-09-03 walkthrough, as task
**#263** ("post-commit hook: unquoted `$globs` loop pathname-expands
production_globs, so the untracked-production-commit warning never fires
when the glob's directory exists", NEEDS-TRIAGE). #263's note independently
reproduces the identical root cause the walkthrough describes (word-splitting
plus pathname expansion turning `internal/**` into `internal/<existing
dir>`), names the same fix candidate (`set -f` around the loop), and the
same constraint (the spec quotes the script verbatim, §9 — an amendment,
not a silent code fix). **Classification: already filed.** **Disposition:
fold — do not open a second task**; #264's triage should simply point at
#263 for this item.

### 9 (W10) — `STATE.md` renders `&&` as `\&\&`

`textrules.EscapeMarkdown` (`internal/textrules/textrules.go:275-287`)
backslash-escapes `<` and `&` independently wherever a stored value is
embedded in Markdown prose, called from the `STATE.md` renderer at
`internal/state/state.go:93,159,165`. Two adjacent `&` characters each get
their own backslash, which is exactly `\&\&` for a stored `&&` — the
intended, documented behavior of the escape (comment: "It runs on STORED
values on their way to a Markdown sink … a stored `\<` renders `\\<`"). The
underlying stored value (in the dump / `events.detail`) is untouched; this
is purely the Markdown-safety projection §11.1 requires. **Classification:
sanctioned by spec.** Reject — cite `internal/textrules/textrules.go:275`
and §11.1's escape rule; the walkthrough's own conclusion ("an artifact of
the markdown-render projection") is correct.

### 10 (W11) — `log <id>` shows non-contiguous numbers

`events.seq` is a single, global `INTEGER PRIMARY KEY AUTOINCREMENT`
(`internal/schema/ddl.sql:205`) — one append-only journal shared by every
entity in the tracker, not a per-entity counter. `log`
(`internal/verb/relations.go:381-433`) reads and prints that same global
`seq` filtered by `entity` (`SELECT seq, at, event, detail FROM events
WHERE entity = ? ORDER BY seq`, `internal/verb/relations.go:402`,
printed at `:434-436`); it is not scoped anywhere else in the system as a
stable identifier a caller cites (the one comparable field, `worklog.seq`,
is a **separate**, explicitly per-epic-contiguous counter enforced by its
own trigger, `worklog_seq_contiguous`, `internal/schema/ddl.sql:264-266`,
and is what `--corrects N` addresses — a different column entirely). Gaps
in a per-entity `log` view are the direct, correct consequence of showing
one shared journal's true primary key rather than inventing a synthetic
per-view index. **Classification: sanctioned by design** (the schema is
the spec's own compiled-in DDL). Reject — no task; the walkthrough's
alternative ("a separate 'order within entity' column, or a footnote")
is a fair documentation suggestion but changes no observable behavior and
is out of this triage's scope to file on its own.

### 11 (W12) — `events` rows for `set-status` never store the target status

This is explicitly, doubly stated as deliberate: §5.9 fixes a `set-status`
row's detail as the `--note` text verbatim (`docs/v0-spec.md:2708`,
"the column holds the latest note; superseded verdicts survive verbatim in
the events trail (§5.9)"), and R12's own text names the resulting residue
outright — "no task events row carries the status the task moved into, and
no rewrite can retrofit an append-only history … The residue is accepted
and stated" (`docs/v0-spec.md:2930`). The walkthrough's own guess ("a
deliberate spec decision — the journal records verdicts, not states") is
exactly right. **Classification: sanctioned by spec (stated residue).**
Reject — cite §5.9 and R12; no task.

### 12 (W13) — Pleasant surprise: `verify` tracks disk state

R10 (an active epic with no story able to receive work), R11 (hooks
generated but not activated at the effective hook location), and R13 (an
`OPEN` task with no home link) are all advisory rules that read filesystem
and git-configuration state, not only the database
(`docs/v0-spec.md` §7, `internal/verify/r11.go`,
`internal/verify/verify.go`). This is confirmed, intended behavior — the
walkthrough is simply noting it as a positive. **Classification: sanctioned
by spec, positive finding.** No action.

### 13 (W14) — Pleasant surprise: `artifacts.relpath` is class-root-relative

`artifacts.relpath` stores a path relative to its class's root
(`path_dictionary`), not repo-relative — exactly the design `paths move`
depends on to relocate a whole class without touching any link row. This
is the documented §5.8/§6.2 design, and again the walkthrough is noting it
as a positive. **Classification: sanctioned by spec, positive finding.**
No action.

## 3. Summary

| Classification | Count |
|---|---|
| Defect (new task) | 1 |
| Proposal (new task, low priority) | 1 |
| Already fixed | 1 |
| Already filed (fold into existing task) | 1 |
| Sanctioned by spec / by design (reject) | 8 |
| Reject (style observation, no task) | 1 |
| **Total** | **13** |

**Proposed new tasks (2), titles ready to paste into `selftracked create`:**

1. `set-status leaks a raw SQLite extended code for a target status outside the task vocabulary (residue beyond #28)`
2. `worklog add's missing-flags refusal gives no signal that its positional was read as an epic slug`

**Fold, no new task:** item 8 (W9) → already tracked as **#263**.

**No action beyond this document:** items 1, 3, 6, 7, 9, 10, 11, 12, 13 — nine
of the thirteen either cite an existing spec clause/test, cite an already-
`DONE` task, or are positive findings.
