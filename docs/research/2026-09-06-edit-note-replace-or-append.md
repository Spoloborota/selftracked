# Fork research: task #272 — `edit --note` silent replace

Date: 2026-09-06. As of dump `0294ab13ec82`. No tracker write verb was run; no state in the repository changed.

## The question, in one sentence

When `edit --note` replaces a task's `status_note`, should the CLI print a warning before overwriting, add a separate append-mode flag, or stay silent and only fix the help text to say "replaces"?

## History

- Filed as task #272 after an operator lost two notes' prior content by running `edit --note` with new text, expecting (or hoping for) an append.
- Triage pass (`docs/research/2026-09-06-defect-triage-batch.md:408-490`, §8) confirmed the current behavior is **spec-sanctioned, not a defect**: `docs/v0-spec.md:2288-2294` (§5.9) states plainly that `status_note` is a single overwritten column and "the trail is where a superseded note survives"; `docs/v0-spec.md:2711` states `edit`'s contract is "old→new logged," uniformly across all six `edit` fields. The 40-rune bound (`internal/verb/tasks.go:1409`, `editPrefix`) is applied identically to every field, not specially unsafe for notes.
- The triage explicitly separated the closed defect question (none — behavior matches spec) from the still-open product/UX question (warn vs. append vs. help-text-only), and left it for a fork.
- The question as recorded on #272 (`selftracked show '#272'`) marked #272 "partly dissolvable": a codebase precedent check on other `edit`-shaped verbs, plus a frequency measurement, would narrow but likely not fully resolve it — otherwise "a UX-preference value call."

## Links

- `docs/v0-spec.md:2288-2294` (§5.9, the `--note` design note establishing single-overwritten-column-plus-logged-trail as *general* policy, not `edit`-specific)
- `docs/v0-spec.md:2711` (`edit`'s row: "Corrections/re-homing; old→new logged")
- `internal/verb/tasks.go:1795-1798` (`editSet` — the plain `status_note = ?` UPDATE with no append path)
- `internal/verb/tasks.go:1736-1757` (`validateEdit` — the only existing guard is `refuseBlankOverwrite`, i.e. refuse only a *blank* new note; no guard on replacing non-empty with different non-empty)
- `internal/verb/tasks.go:1447-1474` (`editVerb`/`editFields` — flag set and help text, the "documentation-only" fix locus for any option)
- `internal/verb/tasks.go:1409-1434` (`editPrefix`/`bounded` — the 40-rune truncation applied uniformly to every edit field's logged old/new pair)
- `.selftracked/dump.sql:219-232` (events table `detail` contract comment — the load-bearing text: events carry *pointers*, not archives; "the full OLD value [lives] in the prior committed dump"; explicit stated limitation: "a value overwritten twice within one session never reaches a commit and survives only as its bounded prefix")
- `docs/research/2026-09-06-defect-triage-batch.md:408-490` (§8, the triage that closed the defect question and framed the fork)
- The question as recorded on #272 (`selftracked show '#272'`)

## What's at stake

- **Audit-trail size/shape.** The events table is schema-bounded per-field (40 runes) *by design*, specifically to keep `edit` — "ungated, unbounded prose" — from pouring essay-sized text into an append-only table forever (`.selftracked/dump.sql:224-226`). Any option that tries to preserve full note history *in events* (e.g., stop bounding notes, or log the full old value) cuts against that stated design rationale and would need its own justification.
- **Spec text.** A warning is additive CLI behavor the spec doesn't currently forbid or specify (`docs/v0-spec.md` says nothing about stderr chatter on `edit`) — the triage assessed it as documentation-only/code-only, no spec delta beyond the help-text wording fix everyone agrees on regardless of outcome. An `--append-note` flag needs a new spec clause at `docs/v0-spec.md:2711`'s row and a decision on whether appended text still respects the 40-rune event bound and whether `status_note` stays a "single overwritten column" or becomes accumulating text — i.e., it revisits the §5.9 design principle itself, not just CLI ergonomics.
- **Real cost already paid.** The operator's own report: two notes actually lost with no full-text recovery path short of digging `dump.sql`'s git history (recoverable only because dump.sql is git-tracked; the events trail's 40-rune bound is not enough by itself, and the stated per-session-double-overwrite gap means even the committed-dump fallback isn't airtight for rapid successive edits within one session).

## Measured evidence

**Codebase precedent (other `edit`-shaped verbs).** No append-vs-replace precedent to generalize from inside this codebase in the form the inventory hoped for:
- `status_note` on `tasks`/`stories` (`internal/schema/ddl.sql:51,80`): single overwritten column, `edit --note` replaces — same pattern task #272 complains about.
- `worklog` (`internal/verb/worklog.go:40`, `appendWorklog`): genuinely append-only — a brand-new row per call, DB-trigger-enforced (`.selftracked/dump.sql:2314,2324-2326`, `worklog_no_update`/`worklog_no_delete` triggers raise `ABORT`). This is architecturally a different mechanism (a ledger table), not a flag choice on one column — it does not transfer directly to `status_note` without a schema change.
- No existing `--append-*` flag anywhere in `internal/verb/*.go` (checked; only Go slice `append()` calls and the internal `appendWorklog` helper name). There is no established flag-naming precedent to reuse or reject.
- Net: the codebase's own architecture already embodies *both* patterns (bounded-overwrite-with-trail-pointer for current-state columns; true append-only ledger for history) — but as two different *table designs*, not as sibling flags on the same field. This narrows, but does not force, the choice: it shows precedent exists in this codebase for "give history its own append-only store" as a general pattern, which argues weakly for a schema-level answer over a CLI-flag-only one if the owner wants full-fidelity history — but that is a larger change than any of the three named options.

**In-repository frequency (this project's own tracker history).**
- 285 `edit` events total in `.selftracked/dump.sql`; 159 of them touch `--note` (comparable old→new pairs).
- Of the 159 comparable note-edit events: 9 had an empty old value (first note ever written — not a replace-vs-append case), leaving 150 comparable overwrites.
- Heuristic count (comparing the bounded 40-rune old/new prefixes; a same-prefix match — one truncated text is a leading substring of the other — is read as "the operator manually retyped/copied the old note as the start of the new one," the described append workaround; a differing prefix is read as a genuine unrelated replacement): **79 append-like (same-prefix) vs. 71 replace-like (different-prefix)** out of 150. (Recomputed at publication, 2026-09-06, against dump `0294ab13ec82`; every other count in this document that repeats this measurement has been updated to match.)
- Caveat on this count: it is a 40-rune-prefix heuristic on the historical trail, not a parse of literal CLI invocations (session transcripts were also spot-checked via `grep` for `edit ... --note` commands; the same pattern of manually-reconstructed longer note text was visible in sampled commands, e.g. a `git`-scale note being retyped in full before appending one new sentence, but a clean single-command count across ~13 transcript files, several 8–44 MB, was not fully enumerable in this pass — the dump-based heuristic above is the quantitative anchor).
- Reading: the manual-append workaround is **common but not universal** in this project's own history — roughly a slight majority of note-edits look like manual-append, a substantial minority look like intentional wholesale replacement (e.g. correcting a wrong or stale note with unrelated new text, task #10/#18/#40/#39-style corrections). This is exactly the mixed signal that keeps the fork from being forced by frequency alone: neither "replacement is rare" (which would let help text alone suffice) nor "replacement never happens" (which would force pure append) holds.

## Precedent: comparable CLIs

- **`gh issue edit --body`** replaces the issue body outright (no append mode on that verb); **`gh issue comment`** is a *separate* verb that adds a new, independent comment — history is preserved by using a different object (a comment thread), not by the edit verb growing an append flag.
- **`git notes add`**: by default *refuses* (aborts) if a note already exists unless `-f` (force) is passed, or opens an editor pre-loaded with the existing note in interactive mode; **`git notes append`** is a distinct subcommand that always appends (with a blank-line separator), creating a note if none exists.
- **Taskwarrior**: `task modify` replaces the description/attributes directly; `task annotate` is a distinct command that adds a timestamped annotation without touching the description — unlimited annotations accumulate.
- Pattern across all three: **no tool warns-then-overwrites on the same verb.** The universal shape is either (a) a hard refusal/guard on overwrite unless forced (`git notes add -f`), or (b) two distinct verbs — one that replaces, one that appends as a new, separate, growing record. None of the three precedents match "print a stderr warning and proceed anyway" as their solution to this exact problem.

## Does the fork dissolve?

**Partly**, consistent with the inventory's own assessment, and the codebase-precedent and frequency checks together narrow it further than "no data" but do not force a single winner:

- The precedent survey weakens option (a) specifically: no comparable tool solves this by warning-then-overwriting on one verb. The two established shapes are "hard guard, force to override" (git notes) or "two verbs, one replaces, one appends" (git notes add/append; gh issue edit/comment; taskwarrior modify/annotate). A plain warning is a real fourth shape but it is not what any surveyed precedent actually does — it is weaker than a guard (still loses data by default on a `y`/enter) and doesn't solve the underlying loss the way a genuine append path does.
- The frequency measurement (roughly 53% append-like / 47% replace-like historical usage, both real) rules out the two extremes: it is not "replacement is rare" (which would let help-text-only suffice) and not "replacement never happens" (which would force pure append and make replace dead code). Both usage patterns are real and roughly balanced in this project's own history.
- The codebase's own architecture (bounded-overwrite-column-plus-trail-pointer for `status_note`, vs. a true append-only ledger for `worklog`) shows the project already treats "current state" and "history" as different table shapes elsewhere — which is a mild architectural argument *for* giving notes an actual append affordance rather than only warning about a column that is explicitly designed to be overwritten-with-trail-pointer.

## Recommendation

**Add `--append-note`** (option b), sized as a **full proposal** per the triage's own classification (`docs/research/2026-09-06-defect-triage-batch.md:472-478`): it is new grammar on `docs/v0-spec.md:2711`'s `edit` row, it must decide whether the appended text still respects the 40-rune event-log bound (recommend: yes, unchanged — the bound is a *log* bound, not a *column* bound, so appending is unaffected as long as the stored `status_note` value itself is allowed to grow), and it should state explicitly that `status_note` remains "one column, replaceable in full via `--note`" while `--append-note` is sugar that reads the current value, concatenates (with a separator, mirroring `git notes append`'s blank-line convention), and performs the exact same `editSet`/`editTask` write path — no schema change, no new column, no change to the events `detail` contract.

Regardless of this choice, the help-text fix (`internal/verb/tasks.go:1447-1452`, say "replaces" explicitly) should land either way, as the triage already noted — it is the one piece not in dispute.

Why this over the alternatives, given the evidence: the precedent survey shows no real tool solves this class of problem with a bare warning (weak, still overwrite-by-default, not what git/gh/taskwarrior do); the frequency count shows manual-append is genuinely common practice here already (roughly half of all note edits), meaning `--append-note` would mostly formalize a workaround operators are already hand-rolling (and getting wrong often enough to lose two notes) rather than invent new behavior; and it preserves the other, roughly-equally-common use case (deliberate wholesale replacement) untouched via plain `--note`. This is the two-verb-shape precedent (append vs. replace as siblings), the one pattern all three surveyed tools converge on, applied here as two flags on one verb rather than two verbs, which fits this project's existing single-`edit`-verb-many-fields shape (`docs/v0-spec.md:2711`) better than adding a wholly new verb would.

## Dissolution/status summary

**Dissolved: partly.**
**Recommended option: (b), `--append-note` flag — full proposal.**
**Two decisive counts:** 79 append-like vs. 71 replace-like note-edits (of 150 comparable, non-first-note overwrites), recomputed at publication against dump `0294ab13ec82`, in this project's own tracker history — both patterns real and roughly balanced, which is what keeps this from collapsing to "help text suffices" (would need replace-is-rare) or "pure append forced" (would need replace-never-happens).
