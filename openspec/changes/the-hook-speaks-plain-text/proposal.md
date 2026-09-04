# Change: the SessionStart hook speaks plain text

**This amendment applies AFTER `verify-gains-an-install-partition-and-the-schema-moves-to-2`
lands.** It is therefore spec **3.132 → 3.133** and test-design **79 → 80**,
and every Before block below is **re-derived from the file at application**.
The blocks are quoted here from `git show HEAD:<path>` at
`4755887` (spec revision **3.131** at `:13`, test-design **78** at `:3`), and
the §11.1 text this amendment edits is **not touched by the schema-v2
sibling**: `grep -n '11\.1'` over
`openspec/changes/verify-gains-an-install-partition-and-the-schema-moves-to-2/proposal.md`
returns **nothing** (run this session), and that proposal states the
non-interference itself — "The SessionStart hook script is not touched. Task
**#233**'s rewrite … is **a separate amendment**, to be drafted after
`the-hook-warns-when-it-is-not-active` lands" (`:334-339`), repeated in its own
revision-history text ("the SessionStart hook script, whose rewrite (task #233)
travels its own amendment", `:1010`) and in its drafter's notes (`:1544-1547`).
It also adds **no `TC-SCAF` id** (`grep -n 'TC-SCAF'` over it returns nothing),
so `TC-SCAF-58` (`docs/v0-test-design.md:3428` at HEAD) remains the highest and
this amendment continues at **`TC-SCAF-59`**.

Target: `docs/v0-spec.md` §11.1's verbatim hook block (`:3740-3743`), the
branch paragraph under it (`:3766-3782`), the `prime` JSON contract's opening
(`:3784`) and the human-digest sentence (`:3831-3832`); the status line (`:13`)
and the revision history's closing line (`:1550`). Riders:
`internal/scaffold/templates/claude_settings.json:13` and its golden
`internal/scaffold/testdata/golden/.claude/settings.json:13`,
`internal/cli/testdata/sessionstart.txtar`,
`internal/cli/testdata/sessionstart-guard.txtar`,
`internal/cli/testdata/sessionstart-nogit.txtar`,
`docs/v0-test-design.md`, `docs/v0-entity-state-reference.md:4194`, and this
repository's own `.claude/settings.json:15` plus `.claude/README.md:8-13`.
**No schema change, no new verb, no new flag, no new refusal token, no
exit-code change, no change to `prime --json`'s payload, and no change to the
S4 guard clause — which is kept byte for byte.**

## Why

Task **#233** ("SessionStart hook exits 0 in every branch and headless prime
delivery is unproven", `.selftracked/dump.sql:611`-class row read at HEAD)
names a defect that is now measured from both ends.

**The current shape delivers nothing.** Claude Code chooses between hook JSON
and plain text by the stream's first and last characters: stdout that starts
with `{` and ends with `}` is parsed as JSON, anything else is plain text
(`docs/research/2026-09-03-sessionstart-exit-code-and-headless-delivery.md:51-56`,
quoting the harness rule). On the JSON path a flat object's keys are dropped as
unrecognized — `[DEBUG] Hook JSON output had unrecognized keys (ignored):
instance, epics_active, …`
(`docs/research/2026-09-03-experiment-02-hook-delivery-results.md:117`, recorded
at `docs/research/2026-09-03-install-gate-and-hook-delivery-options.md:219-221`).
`prime --json` emits exactly such a flat object, so the hook "succeeds" and the
model sees nothing. The control run makes this **not** a plugin problem: it ran
the identical `sh -c 'selftracked prime --json …'` string the scaffold ships,
with no plugin involved, and lost delivery the same way (`:229-232`).

**The replacement shape is now measured, not documented.** The 2026-09-03
delivery experiment (`claude` 2.1.259) closed both open halves. §4's headless
table: plain-text stdout at exit 0 is **delivered** (H1, `:136`), while exit 2
(H3, `:138`), exit 1 (H4, `:139`) and stderr-only (H5, `:140`) each deliver
**nothing** and the session still completes normally. §5.1's owner-run
interactive table matches on every row (I1 delivered, I2 delivered, I3 not —
`:210-212`) and adds that a nonzero exit surfaces a TUI line
`SessionStart:startup hook error […]: No stderr output` quoting **stderr only**
(`:212, :216-218`). §6 conclusion 7 states the rule the design must obey:
"whatever the SessionStart hook wants the model to see — including a warning
that the install is incomplete — must be written to stdout with exit 0"
(`:256-260`).

**The fork the options research left standing has been answered by the owner.**
`docs/research/2026-09-03-install-gate-and-hook-delivery-options.md` §2.6
(`:400-419`) recorded: "**FORK DISSOLVED for the stdout-shape diagnosis** … the
JSON-drop root cause is settled by repo evidence (§2.1) and is not itself in
question", and "**FORK SURVIVES for which replacement shape and what the
exit-code contract becomes**" — (A) plain text, (B) a
`hookSpecificOutput.additionalContext` wrapper, (C) a file plus a pointer —
with the story's DoD gate ("headless-vs-interactive prime delivery semantics
established by experiment before any hook change") "**not yet fully
satisfied**". Both conditions are now met. The experiment ran and is written up
(§4, §5.1 above), and story `pilot-rework` S5's owner-accepted DoD picks the
shape in its own words (`.selftracked/dump.sql:693`, read at HEAD): "**#233's
hook-shape fix (plain text; the failure branch prints on stdout and exits 0) is
applied to the current scaffold template**, with the interactive delivery
experiment tracked under #257." That is option **(A)**, and it is the shape the
plugin design converged on independently ("Text output, never JSON",
`:380-383`), so one fix serves both distributions.

**This amendment is the follow-up the S4 amendment named.**
`openspec/changes/the-hook-warns-when-it-is-not-active/proposal.md` item 5
(`:151-168`) states the parse-mode consequence it deliberately left open: "when
the guard is silent, stdout still begins `{` and the payload is JSON-parsed
and — as today — dropped; when the guard prints its warning, stdout begins
`selftracked: WARNING`, the whole stdout is read as plain text … This is a
**delivery-mode** consequence only: the amendment changes no byte of the
payload, and the delivery mode of the success branch is task **#233**'s
subject, a follow-up amendment." After this amendment the delivery mode no
longer depends on whether the guard fired.

## What changes

1. **The success branch and its `load` retry call `selftracked prime`, not
   `selftracked prime --json`.** Two substitutions in one string. The human
   digest is what the session receives.
2. **The failure branch prints one plain-text line on stdout and still exits
   0.** Today's third branch is the only static JSON object in the command
   (there is exactly one — the other `echo` in the string is the S4 guard's
   warning; verified by reading the whole value at
   `internal/scaffold/templates/claude_settings.json:13`). It becomes:

   > `selftracked: state unavailable — run selftracked load (if load refuses a
   > newer dump, upgrade selftracked); see .selftracked/dump.sql`

   The line **starts with `selftracked:`**, matching the S4 guard's
   `selftracked: WARNING …` prefix, so no branch can ever put a `{` first. The
   hint half is the current error object's `hint` field **verbatim**, so no
   repair advice is reworded by a shape change. It says `state unavailable`
   rather than `selftracked state unavailable` because the prefix already
   carries the tool name and the doubled token reads as a stutter. It
   deliberately does **not** use the token `WARNING`: `sessionstart-guard.txtar`
   asserts `! stdout 'selftracked: WARNING'` on a leg where the failure branch
   fires with the gate active (`:63`), and reusing the token would make that
   negative unsatisfiable.
3. **The S4 guard is kept byte for byte** — its predicate, its warning text,
   its position ahead of the chain and its silence condition are untouched.
   This amendment edits only the text after `fi; `.
4. **The whole command stays one `sh -c '…'` string, valid JSON, with exactly
   two apostrophes.** Verified this session by rebuilding the template from
   HEAD with the substitution applied and parsing it: `json.load` succeeded and
   the extracted `command` value contains exactly **2** apostrophes — the
   `sh -c '` opener and its closer. The new failure line carries no apostrophe.
   It is also **simpler** than what it replaces: the old error object needed
   `\\\"` sequences (JSON `\\` → a literal backslash, then `\"` → a literal
   quote, so the shell saw `\"` inside a double-quoted string); the plain line
   needs only the ordinary `\"` pair, so the string loses every double-escape.
   That SessionStart is a single command hook is INV-454, asserted at
   `internal/cli/script_test.go:149-150`; nothing about how the harness invokes
   the command changes.
5. **`prime`'s plain output can never be read as JSON, and this is now a
   contracted property rather than an accident.** The digest's first write is
   `fmt.Fprintf(e.Stdout, "%sactive epics: %d\n", prefix, …)`
   (`internal/verb/prime.go:681`), where `prefix` is `""` or `out.Instance + " "`
   (`:677-680`) and `Instance` is `hex.EncodeToString(sum[:])[:12]`
   (`internal/instance/instance.go:78`) — twelve characters from `[0-9a-f]`. So
   the first byte is a lowercase hex digit, or `a` of `active` when the field is
   omitted; **never `{`**. Since the harness classifies on the first character
   ("Starts with anything else: Claude Code treats it as plain text"), that
   single fact settles delivery. The other end agrees anyway: the counter line
   at `:705-706` prints unconditionally after every epic line and every notice,
   so an epic `goal` ending in `}` cannot be last, and the only lines that can
   follow it are the divergence pair (`:707-711`, ending "…the choice stops
   there") and `dump_requires_newer_binary: upgrade selftracked` (`:713-714`).
   **A refusal cannot leak a brace either**: every coded error is written to
   `e.Stderr` (`internal/cli/dispatch.go:47, :53`), and the hook's
   `prime 2>/dev/null` discards it — confirmed by running `selftracked prime`
   with no tracker present, which printed `{"error":…}` and exited 1 with
   **empty stdout**.

   Measured end to end this session, running the exact new command through
   `/bin/sh` in scratch repositories outside this repository, with a binary
   built from HEAD into a `mktemp` directory. Six states, **every one exiting
   0**, first byte and last non-whitespace byte recorded for each: gate
   inactive + healthy `prime` → `s` … `0`; gate active + healthy `prime` →
   `c` … `0`; gate active + missing DB (`load` then `prime`) → `c` … `0`; gate
   active + irreconcilable → `s` … `l`; gate inactive + irreconcilable →
   `s` … `l`; and a divergent-but-readable DB whose ACTIVE epic's `goal` ends
   in a literal `}` → `3` … `e`, the digest rendering the divergence sentence,
   the recoveries and the selecting test. No state produced a leading `{`.
6. **What the session receives changes in kind, and the spec says so.** The
   digest is terser than the payload: `epics_paused[]`, `epics_backlog[]` and
   the per-epic story tallies do not render at all, and `ready[]`, `triage[]`,
   `in_review[]`, `stale[]` and `sprint_goals[]` render as **counts** on the
   one summary line rather than as lists (`internal/verb/prime.go:681-706`).
   `instance`, the active epics with goal, `criteria_unmet` and `next`, every
   notice sentence, `dump_divergence` and `dump_requires_newer_binary` all
   survive. The trade is not close: the richer payload was **delivered to
   nothing**, and a session that reads counts it actually received is strictly
   ahead of one that receives no payload at all. The agent reaches the lists
   with `prime --json`, `ready` and `list` — the surfaces the generated
   `PROMPT.md` and skill already send it to. Whether the digest should grow any
   of those lists is a separate question, filed rather than answered here
   (drafter's note 3).

## What does not change

- **`prime` itself.** No flag, no field, no code path, no renderer edit. The
  hook stops passing `--json`; nothing about either arm's implementation moves.
  `prime --json`'s payload stays byte-identical for every other caller, so no
  `TC-OBS` row and no field-order pin moves.
- **The S4 guard clause**, verbatim: predicate, warning text, position and the
  `TC-SCAF-53`–`-57` behaviour it owns. Its eight-state matrix is unaffected
  because this amendment edits nothing the guard reads or writes.
- **The hook's exit status, in every branch.** Still the fallback chain's, and
  still 0 in all three — re-measured across the six states in item 5. `echo`
  remains the last command of the failure branch, and both other branches end
  in a `prime` that succeeded.
- **The three branches, their order, and the `||`/`{ }` grouping.** The
  precedence defect #233's own note flags in the plugin draft — `A || B && C`,
  which parses as `(A || B) && C` and runs a second `prime` on every healthy
  start (`docs/research/2026-09-03-install-gate-and-hook-delivery-options.md:387-398`)
  — is **not** inherited here: the scaffold's explicit `{ … ; }` grouping is
  kept exactly as it is.
- **`docs/migration-guide.md`.** Its §1 paragraph describes the hook's
  *activation warning*, not its output format (`:28-37`, read at HEAD), so no
  sentence there goes false. **Existing adopters keep the old JSON command**:
  `init` never overwrites a file that already exists, so an already-scaffolded
  `.claude/settings.json` is never rewritten. The repair route is the one the
  S4 amendment relied on and this one does not duplicate — a proceeding `init`
  prints the SessionStart **member rendered from the embedded template**
  (`internal/scaffold/scaffold.go:361-375`, asserted at
  `internal/scaffold/scaffold_test.go:504-538`), so the printed recipe picks up
  the new command with no edit and an adopter pastes it over the old one. §9
  already states that consequence for the preserved case (`docs/v0-spec.md:3462`).
- **The `prime --json` field contract itself** (`docs/v0-spec.md:3784-3854`).
  Delta 4 re-scopes what it is a contract *of* — the verb invoked directly,
  rather than the bytes the hook emits — and changes not one field.
- **`prime --json` everywhere else it is named.** The generated `AGENTS.md`
  (`:6`) and skill (`claude_skill.md:8`) tell the *agent* to run it; the
  generated `pre-commit` runs it as the §8.4 divergence check
  (`internal/scaffold/templates/hooks/pre-commit:15`). All three are other
  callers of an unchanged verb (see "Riders" for the full grep).
- **The plugin proposal supersedes the scaffold this patches, on
  ratification.** `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md`
  delta 8 ("§11.1 — the hook emits text, not JSON") replaces this block outright
  and ships the hook from the plugin's own `hooks.json`; that proposal is
  `draft — not accepted`. This amendment patches the **current, pre-plugin**
  scaffold, exactly as S5's DoD scopes it. If the plugin proposal is ratified
  first, these spec deltas are re-derived against its replacement text.
- **No new INV id is minted** (bootstrap inventory retired at S10).

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §11.1 — the hook block

Before (`docs/v0-spec.md:3740-3743` at HEAD, the fenced block whole; the
`"command"` value shown here is the S4 text this amendment diffs against, and
is **re-derived from the file** at application):

> ````
> ```json
> {"hooks": {"SessionStart": [{"hooks": [{"type": "command",
>   "command": "sh -c 'h=$(git rev-parse --git-path hooks 2>/dev/null); if [ -z \"$h\" ] || [ ! -x \"$h/pre-commit\" ] || ! sed \"s/#.*//\" \"$h/pre-commit\" 2>/dev/null | grep -q selftracked; then echo \"selftracked: WARNING git hooks are NOT active in this clone — the pre-commit gate will not run, and the tracked dump and STATE.md will not be refreshed or staged. If this repository runs no git hooks of its own, activate with: git config core.hooksPath .selftracked/hooks — if it does run its own, chain .selftracked/hooks/pre-commit from them instead, because repointing core.hooksPath would disable them; selftracked init prints both recipes. (repo-tracked hooks execute on your machine — enable only on repos you trust.)\"; fi; selftracked prime --json 2>/dev/null || { selftracked load >/dev/null 2>&1 && selftracked prime --json; } || echo \"{\\\"error\\\":\\\"selftracked state unavailable\\\",\\\"hint\\\":\\\"run selftracked load (if load refuses a newer dump, upgrade selftracked); see .selftracked/dump.sql\\\"}\"'"}]}]}}
> ```
> ````

After:

> ````
> ```json
> {"hooks": {"SessionStart": [{"hooks": [{"type": "command",
>   "command": "sh -c 'h=$(git rev-parse --git-path hooks 2>/dev/null); if [ -z \"$h\" ] || [ ! -x \"$h/pre-commit\" ] || ! sed \"s/#.*//\" \"$h/pre-commit\" 2>/dev/null | grep -q selftracked; then echo \"selftracked: WARNING git hooks are NOT active in this clone — the pre-commit gate will not run, and the tracked dump and STATE.md will not be refreshed or staged. If this repository runs no git hooks of its own, activate with: git config core.hooksPath .selftracked/hooks — if it does run its own, chain .selftracked/hooks/pre-commit from them instead, because repointing core.hooksPath would disable them; selftracked init prints both recipes. (repo-tracked hooks execute on your machine — enable only on repos you trust.)\"; fi; selftracked prime 2>/dev/null || { selftracked load >/dev/null 2>&1 && selftracked prime; } || echo \"selftracked: state unavailable — run selftracked load (if load refuses a newer dump, upgrade selftracked); see .selftracked/dump.sql\"'"}]}]}}
> ```
> ````

The change is confined to the text after `fi; `: `--json` dropped twice, and the
error object replaced by one plain line. Neither the guard nor the failure line
carries an apostrophe.

### 2. `docs/v0-spec.md` §11.1 — the branch paragraph

Before (`docs/v0-spec.md:3766-3782`):

> rule. Three branches, each emitting exactly one JSON object — a warning
> line, when one is printed, precedes it, and its presence makes the harness
> read the whole stdout as plain text rather than as hook JSON: healthy
> `prime` —
> which itself reports `"dump_divergence": true` when the tracked dump moved
> under a readable DB (the common post-pull case: surfaced by the *flag*, not
> the error branch); `load` then `prime` (fresh clone / missing DB); the
> explicit error object (unreadable or truly irreconcilable state). `load` here
> is the no-`--force` form: it builds the DB when none exists and refuses any
> existing one — a present-but-behind DB is `prime`'s case (the
> `dump_divergence` flag), never `load`'s — so a refusal in the fallback chain
> lands in the error branch by design. Stated limitation:
> on a fresh clone whose pulled dump needs a newer binary, `load` refuses
> inside the fallback chain and the static error JSON (whose hint names the
> upgrade path) is all the session sees — the typed
> `dump_requires_newer_binary` field exists only when a readable DB lets
> `prime` run.

After:

> rule. **Every branch writes plain text, and that is what makes the hook
> deliver** (amendment `the-hook-speaks-plain-text`; task **#233**). The
> harness classifies a hook's stdout by how it starts: a stream beginning `{`
> and ending `}` is parsed as the hook-output protocol and its unrecognized
> keys are dropped, anything else is added to the session as context. A flat
> `prime --json` object is exactly the first case, so the hook this section
> shipped through revision 3.132 fired, produced a valid payload, and delivered
> **nothing** — measured headless in a plugin run and in a plain
> `.claude/settings.json` control alike. So the success branch and its `load`
> retry call `selftracked prime`, whose human digest never begins `{` — its
> first line opens with the twelve-hex `instance` token, or with `active
> epics:` when that field is omitted — and the failure branch prints one line
> beginning `selftracked:` instead of a JSON object. Three branches, each
> writing plain text on **stdout** and each exiting **0**; a warning line, when
> the guard prints one, precedes them: healthy `prime` —
> which itself reports the divergence in the digest's own words when the
> tracked dump moved under a readable DB (the common post-pull case: surfaced
> by the *digest line*, not the failure branch); `load` then `prime` (fresh
> clone / missing DB); the explicit failure line (unreadable or truly
> irreconcilable state), which names the same repair the error object it
> replaced named. `load` here
> is the no-`--force` form: it builds the DB when none exists and refuses any
> existing one — a present-but-behind DB is `prime`'s case (the
> divergence report), never `load`'s — so a refusal in the fallback chain
> lands in the failure branch by design. Stated limitation:
> on a fresh clone whose pulled dump needs a newer binary, `load` refuses
> inside the fallback chain and the static failure line (whose hint names the
> upgrade path) is all the session sees — the typed
> `dump_requires_newer_binary` field, and the digest line rendering it, exist
> only when a readable DB lets `prime` run. **The exit code is not a channel**:
> a nonzero SessionStart exit discards stdout entirely and surfaces a TUI error
> line quoting stderr only, measured in both modes at `claude` 2.1.259, so no
> branch may signal by failing.

### 3. `docs/v0-spec.md` §11.1 — the digest's one contracted property

Before (`docs/v0-spec.md:3831-3832`):

> choice to the owner is deliberately v0.1. The human digest (explicitly
> outside this stable contract) renders each notice as a sentence before its

After:

> choice to the owner is deliberately v0.1. The human digest (explicitly
> outside this stable contract **for its fields**, but carrying one contracted
> property since revision 3.133: its first character is never `{`, because that
> is what makes the SessionStart hook's stdout classify as plain text and
> therefore deliver — the first line opens with the twelve-hex `instance` token
> or, when that field is omitted, with `active epics:`) renders each notice as
> a sentence before its

### 4. `docs/v0-spec.md` §11.1 — what the JSON contract is a contract of

Before (`docs/v0-spec.md:3784`, the paragraph's opening words):

> `prime` JSON (stable contract): `instance` (the tracker identity —

After:

> `prime --json` is the contract of the **verb invoked directly**, not of what
> the SessionStart hook emits: since revision 3.133 the hook carries the human
> digest, and the enumeration below describes what a caller passing `--json`
> receives. Every field is unchanged by that separation.
>
> `prime` JSON (stable contract): `instance` (the tracker identity —

### 5. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: revision **3.132** → **3.133**. **The number is
re-derived at application** against `:13` as it then stands. The history's
closing line becomes:

> (rev 3.132) → the SessionStart hook speaks plain text: the generated hook
> asked `selftracked prime --json`, and Claude Code parses a hook stdout that
> starts with `{` and ends with `}` as the hook-output protocol, dropping every
> key it does not recognize — so the hook fired, produced a valid payload and
> delivered **nothing** into the session, measured in a plugin run and in a
> plain `.claude/settings.json` control alike. The 2026-09-03 delivery
> experiment settled the replacement in both modes at `claude` 2.1.259:
> plain-text stdout at exit 0 is delivered headless and interactively, while
> exit 1, exit 2 and stderr-only each deliver nothing and a nonzero exit shows
> a TUI error line quoting stderr only. So all three branches now write plain
> text on stdout and exit 0 — the success branch and its `load` retry call
> `selftracked prime`, whose digest can never begin `{` (its first line opens
> with the twelve-hex `instance` token, or `active epics:` when that field is
> omitted), and the failure branch prints one line opening `selftracked:` that
> carries the replaced error object's repair hint verbatim. The digest is
> terser than the payload — the backlog lists render as counts — and that trade
> is not close, the payload having been delivered to nothing. `prime` itself is
> untouched: no flag, no field, no code path, and `prime --json`'s contract
> stands as the contract of the verb invoked directly. The guard clause added
> at rev 3.131 is kept byte for byte, and with it the hook's exit status,
> R11 and the schema
> (`the-hook-speaks-plain-text`, §11.1; task **#233**, epic `pilot-rework`
> story S5) (rev 3.133) → this revision.

### 6. The generated settings template and its golden

`internal/scaffold/templates/claude_settings.json:13` and
`internal/scaffold/testdata/golden/.claude/settings.json:13` are
**byte-identical at HEAD** (both read this session) and both become delta 1's
command string, at the same 12-space indentation, as the single `"command":`
value. `TestInitGolden` (`internal/scaffold/scaffold_test.go:34`) compares the
generated tree byte for byte, so editing one without the other goes red;
`-update-golden` (`:22`) regenerates it, and the applier runs it rather than
hand-editing the golden.

**Stated gap, carried forward from the S4 amendment rather than rediscovered:**
nothing gates §11.1's copy of this string against the template. The spec-fence
gate covers exactly one pair — §9's "Generated `pre-commit`:" block against
`internal/scaffold/templates/hooks/pre-commit` (`scripts/check-hook-fence.sh:72`)
— and the installed-copy gate names `.claude/settings.json` as the pair it must
**not** compare (`scripts/check-installed-copies.sh:101-115`). Delta 1 and delta
6 are held together by nothing but this proposal; the applier edits spec,
template and golden in one pass and diffs the three against each other before
running the gates.

### 7. The three `sessionstart` fixtures

Every assertion pinning a JSON key or the old error phrase, with its
replacement. The `sessionstart` builtin extracts the command from the generated
`.claude/settings.json` rather than transcribing it and already fails the script
on a nonzero exit (`internal/cli/script_test.go:135-158`), so no fixture needs a
new exit assertion.

**`internal/cli/testdata/sessionstart.txtar`**

| At HEAD | Becomes |
|---|---|
| `:2-4` header, "Each branch emits exactly one JSON object; the guard clause that runs ahead of the three may print one warning line before it, and the hook always exits 0." | "Each branch writes plain text on stdout; the guard clause that runs ahead of the three may print one warning line before it, and the hook always exits 0. No branch may start the stream with `{`, which is what makes it deliver." |
| `:14` `stdout '(?s)selftracked: WARNING git hooks are NOT active in this clone.*"epics_active"'` | `stdout '(?s)selftracked: WARNING git hooks are NOT active in this clone.*active epics:'` |
| `:24` `stdout '"epics_active"'` | `stdout 'active epics:'` |
| `:33` `stdout '"epics_active"'` | `stdout 'active epics:'` |
| `:34` `stdout '"dump_divergence":false'` | `! stdout 'dump_divergence'` — the digest prints the divergence lines only when the flag is true (`internal/verb/prime.go:707-712`), so the healthy branch's assertion inverts rather than translating |
| `:40` `stdout '"epics_active"'` | `stdout 'active epics:'` |
| `:49` `stdout '"dump_divergence":true'` | `stdout 'dump_divergence: stop and reconcile before working'` |
| `:50` `! stdout 'selftracked state unavailable'` | `! stdout 'state unavailable'` — kept as a negative on the branch-1b leg, widened so it still bites the renamed line |
| `:57` `stdout 'selftracked state unavailable'` | `stdout 'selftracked: state unavailable'` |
| `:58` `stdout 'see .selftracked/dump.sql'` | **unchanged** — the hint half is verbatim |
| `:28` comment "…prints the warning line ahead of its JSON object." | "…ahead of its digest." |
| `:31` comment "Branch 1 — healthy: prime succeeds, one JSON object with the contract." | "Branch 1 — healthy: prime succeeds, the digest alone." |
| `:45-46` comment "reports dump_divergence via the FLAG … never falls to load or the error branch" | "reports dump_divergence in the digest's own words and succeeds … never falls to load or the failure branch (INV-455)" |
| `:53` comment "the static error JSON is all the session sees (INV-457)." | "the plain-text failure line is all the session sees (INV-457)." |

**`internal/cli/testdata/sessionstart-guard.txtar`**

| At HEAD | Becomes |
|---|---|
| `:18` `stdout '"epics_active"'` | `stdout 'active epics:'` |
| `:28` `stdout '"epics_active"'` | `stdout 'active epics:'` |
| `:50-51` comment "the warning line comes FIRST and the static error JSON after it" | "…and the plain-text failure line after it" |
| `:56` `stdout '(?s)selftracked: WARNING …*selftracked state unavailable'` | `stdout '(?s)selftracked: WARNING git hooks are NOT active in this clone.*selftracked: state unavailable'` |
| `:58` comment "prints the error JSON alone" | "prints the failure line alone" |
| `:62` `stdout 'selftracked state unavailable'` | `stdout 'selftracked: state unavailable'` |
| `:63` `! stdout 'selftracked: WARNING'` | **unchanged** — and it is why the failure line must not reuse the `WARNING` token (What changes, item 2) |

**`internal/cli/testdata/sessionstart-nogit.txtar`** — `:12` and `:19`, both
`stdout '(?s)selftracked: WARNING …*"epics_active"'`, become
`…*active epics:`. Nothing else in the file mentions a payload shape.

**New fixture legs** for `TC-SCAF-59`–`TC-SCAF-63` (delta 8) are added to
`sessionstart.txtar`, which already owns the branch corpus.

### 8. `docs/v0-test-design.md`

Revision **79** at application (`:3`) → **80** with the landing date. §13's
stated figures — the total, the class counts, and the `TC-SCAF` row of the
per-prefix table (`58` at HEAD, `:4527`) → **63** — are edited **by hand** and
then **compared** by `scripts/check-test-design.py`, which recomputes but never
writes (`:23-25`); the applier re-derives every figure from the script's output
rather than from the numbers quoted here, since the sibling amendment lands
first and moves the total.

Two existing rows are corrected in place, both because they cite a shape this
amendment removes:

- **`TC-SCAF-54`** (`:3424`) — the parenthetical "(the case asserts bytes only;
  the resulting harness delivery mode is task `#233`'s subject)" becomes "(the
  case asserts bytes only; the delivery mode the whole stdout then takes is
  `TC-SCAF-61`'s subject)".
- **`TC-SCAF-58`** (`:3428`) — "the warning line **first** and the static error
  JSON after it; the same corpus with the gate active prints the error JSON
  alone" becomes "the warning line **first** and the plain-text failure line
  after it; the same corpus with the gate active prints the failure line
  alone".

Five rows appended to the `TC-SCAF` table after `TC-SCAF-58` (`:3428`):

> | TC-SCAF-59 | `E-SCAFFOLD / .claude/settings.json × SessionStart — the success branch writes plain text` | contract | cli | gate active, healthy tracker → the shipped SessionStart command → exit 0 and the digest: an `active epics:` line and the `sprint goals: … · parked: …` counter line, **no** `"epics_active"` and the stream does not start with `{`. The row is the delivery property, not a rendering preference: a stream starting `{` is parsed as the hook-output protocol and its keys dropped | spec:§11.1, `#233` |
> | TC-SCAF-60 | `E-SCAFFOLD / .claude/settings.json × SessionStart — the failure branch prints and exits 0` | contract | cli | gate active, database removed and the tracked dump made unloadable so both `prime` and `load` fail → exit 0 and exactly one line on stdout, opening `selftracked: state unavailable` and carrying the repair hint `run selftracked load (if load refuses a newer dump, upgrade selftracked); see .selftracked/dump.sql`. Exit 0 is the assertion, not an incidental: a nonzero SessionStart exit discards stdout and the session sees nothing | spec:§11.1, `#233` |
> | TC-SCAF-61 | `E-SCAFFOLD / .claude/settings.json × SessionStart — no state starts the stream with a brace` | contract | cli | the first byte of stdout across six states — gate active and gate inactive × healthy `prime`, missing DB, and irreconcilable — is never `{`. The one row that pins the delivery contract itself rather than a branch's wording, and the one that goes red if a future branch reintroduces a JSON object | spec:§11.1, `#233` |
> | TC-SCAF-62 | `E-SCAFFOLD / .claude/settings.json × SessionStart — a refusal never reaches stdout` | contract | cli | the tracker's database and dump both removed so `prime` refuses with its coded error object → that object appears on **stderr** and stdout carries no `{`; the hook's `2>/dev/null` is what keeps it there. Without this row the brace-free guarantee holds only for the digest and not for the refusal path that shares the same branch; driven by a direct `selftracked prime` in the fixture, not by `sessionstart`, whose `2>/dev/null` is the very redirection under test | spec:§6.1, spec:§11.1, `#233` |
> | TC-SCAF-63 | `E-SCAFFOLD / .claude/settings.json × SessionStart — divergence survives the channel change` | contract | cli | a present database whose tracked dump has moved under it → exit 0, the digest's `dump_divergence: stop and reconcile before working` line **and** its `recoveries:` and `selecting test:` lines, and no fall through to `load` or the failure branch (INV-455). The JSON flag was one boolean; the row exists because the digest states it in prose and a channel change must not lose §8.4's two-direction recipe | spec:§8.4, spec:§11.1, `#233` |

## Riders — checked rather than assumed

- **Every `prime --json` occurrence at HEAD**, from `git grep -n -- 'prime
  --json' HEAD` run this session, each covered or excluded with a reason.
  **Covered (edited by this amendment):**
  `internal/scaffold/templates/claude_settings.json:13`;
  `internal/scaffold/testdata/golden/.claude/settings.json:13`;
  `docs/v0-spec.md:3742` (the §11.1 block); `.claude/settings.json:15` and
  `.claude/README.md:9` (this repository's own copies — see below).
  **Excluded, with the reason:**
  `AGENTS.md:6`, `internal/scaffold/templates/AGENTS.md:6`,
  `internal/scaffold/testdata/golden/AGENTS.md:6`,
  `.claude/skills/selftracked/SKILL.md:8`,
  `internal/scaffold/templates/claude_skill.md:8`,
  `internal/scaffold/testdata/golden/.claude/skills/selftracked/SKILL.md:8` —
  each instructs the *agent* to run the verb, not the hook, and the verb is
  unchanged (`internal/scaffold/content_test.go:182` pins the AGENTS.md string
  as INV-415 and stays green).
  `.selftracked/hooks/pre-commit:15`,
  `internal/scaffold/templates/hooks/pre-commit:15`,
  `internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit:15`,
  `docs/v0-spec.md:3491` and `:1099` — the **pre-commit** divergence check
  (amendment `the-hook-refuses-to-overwrite-a-pulled-dump`), a different hook
  whose consumer is a shell script that parses the JSON; changing it would
  break §8.4's refusal.
  `docs/v0-test-design.md` (`:276, :919, :1707, :2041-2049, :3343, :3850-3866,
  :3976, :4377`) and the `prime.txtar`/`epic.txtar`/`version-gate.txtar`/
  `test/e2e/testdata` rows — assertions about the verb's payload, unchanged.
  `docs/v0-spec.md:3954, :3958` — the text-rules prose about the verb's own
  payload, unchanged.
  `internal/verb/read_instant_test.go:269, :449`,
  `internal/verb/render_escape_test.go:329` — verb-level tests, unchanged.
  `docs/stage-openings/s8c.md:40` and
  `docs/v0-entity-state-reference.md:651, :3958, :4348` — the plan freezes at
  S10 close as the bootstrap's historical record and a stage opening is a dated
  record of what that stage was told; the reference rows describe the
  **pre-commit** divergence check. Every `openspec/changes/**` hit is a landed
  or draft proposal's own text, never edited retroactively.
  `docs/research/**` hits are dated evidence documents, never edited.
  `.selftracked/dump.sql` hits are tracker prose, changed only through verbs.
- **This repository's own `.claude/settings.json:15` — updated by hand, and
  the recommendation is yes.** It is the one generated file the drift gate names
  as legitimately unguarded and deliberately divergent
  (`scripts/check-installed-copies.sh:101-115`), so `init` and the golden do not
  reach it and no gate compares it; its command already differs from the
  template's in the `hint` (`install selftracked (go install ./cmd/selftracked)
  and run selftracked load; see .selftracked/dump.sql`) and it does **not**
  carry the S4 guard, which the S4 amendment deliberately left off because this
  repository's `core.hooksPath` is set. Leaving it alone would mean this
  self-hosted repository's own sessions keep receiving nothing at session start,
  which is the exact defect #233 names. The edit is one line: `prime --json` →
  `prime` twice, and the error object → `echo "selftracked: state unavailable —
  install selftracked (go install ./cmd/selftracked) and run selftracked load;
  see .selftracked/dump.sql"`, **keeping this file's own hint** so the
  divergence stays what it already is and no guard is added. `.claude/README.md:8-13`
  describes that hook as emitting "`selftracked prime --json`, falling back to
  `load` + retry on a fresh clone and to a static error JSON when the binary is
  absent" and is corrected in the same pass to name the digest and the
  plain-text failure line.
- **`docs/v0-entity-state-reference.md:4194`** — the §11-deferrals row, which
  the S4 amendment already extended ("…and, from rev 3.131, the pre-branch guard
  that reports whether the git gate is live on this machine"). The cell's
  enumeration becomes **incomplete rather than false**, since the branches still
  report what they reported; the applier appends "…and, from rev 3.133, the
  plain-text channel every branch writes on, which is what makes any of it reach
  the session" to that cell, rev-anchored and with no document-revision bump —
  the precedent `corpus-tasks-carry-links-and-artifacts` set for this file and
  the S4 amendment followed.
- **`internal/scaffold/content_test.go`** — its two SessionStart pins
  (`:590-597`) are the guard's two repair phrases, `git config core.hooksPath
  .selftracked/hooks` and `.selftracked/hooks/pre-commit`. Both survive
  untouched, because the guard is kept byte for byte. One assertion is **added**
  beside them, in the package that owns the template: the settings file must
  contain `selftracked prime 2>/dev/null` and must **not** contain
  `prime --json`, so a reintroduced `--json` is caught where the template lives
  rather than only in the fixture. No new INV id.
- **`internal/scaffold/scaffold.go:342-375`** — the preserve-path notice renders
  the SessionStart **member** from the template itself (`:365-375`, asserted at
  `internal/scaffold/scaffold_test.go:504-538`), so the printed recipe picks the
  new command up with no edit. `TC-SCAF-50` (`docs/v0-test-design.md:3420`)
  needs no change: its subject is that the printed object is derived from the
  template, not what the command says. §9's preserve-consequence sentence
  (`docs/v0-spec.md:3462`, "the SessionStart hook was NOT installed, so `prime`
  will not reach the agent's context at session start") stays true and becomes
  more nearly the whole truth.
- **`internal/scaffold/templates/PROMPT.md` and `AGENTS.md`** — checked, **no
  change**. Neither describes the SessionStart hook's output; `PROMPT.md`'s only
  hook lines are the POSIX-portability note and the pre-commit staging note, and
  `AGENTS.md` names `prime --json` as the agent's own first command.
- **`scripts/check-hook-fence.sh`** — unaffected: its one row is §9's
  "Generated \`pre-commit\`:" block against
  `internal/scaffold/templates/hooks/pre-commit` (`:72`), and this amendment
  edits neither.
- **`scripts/check-installed-copies.sh`** — `.claude/settings.json` is the pair
  it explicitly does not compare (`:101-115`), so the hand edit above is outside
  its scope and the gate stays green either way. That is also why the hand edit
  needs stating here: nothing would have caught its omission.
- **`scripts/check-doc-links.sh`** runs at landing; these deltas add no relative
  links.
- **POSIX portability** — the command loses a construct and gains none: the
  `\\\"`-escaped JSON literal is replaced by a plain double-quoted string. No
  new utility is invoked. §9's stated Windows limitation is unchanged.
- **Task #257 is not closed by this amendment.** Its title lists the plugin-side
  live verifications, the first two of which this amendment's evidence bears on
  directly — "the plain-text SessionStart hook delivers prime into the context
  (repeat experiment 02 with a marker)" and "**prime text output never starts
  with a brace**" (`.selftracked/dump.sql`, task 257's title read at HEAD). The
  second is now established against the current binary (What changes, item 5,
  and `TC-SCAF-61`/`-62`); the first is established for a plain-text hook in
  general (§4/§5.1 of the delivery research) but not for this exact command
  under a plugin, which is #257's own scope. The applier records the overlap on
  #257 rather than closing it.

## Evidence

- Story `pilot-rework` S5's owner-accepted DoD, quoted verbatim above from
  `.selftracked/dump.sql:693` at HEAD, and task **#233**'s row (`OPEN`, epic
  `pilot-rework`, related to #254 and #257).
- `docs/research/2026-09-03-sessionstart-exit-code-and-headless-delivery.md`:
  `:51-56` (the harness's parse rule), `:136-140` (§4's headless H1/H3/H4/H5),
  `:210-218` (§5.1's owner-run interactive I1–I3 and the stderr-only TUI error
  line), `:256-260` (§6 conclusion 7). Both tables are `claude` 2.1.259.
- `docs/research/2026-09-03-install-gate-and-hook-delivery-options.md`:
  `:219-232` (the unrecognized-keys debug line and the no-plugin control),
  `:318-332` (option A), `:364-376` (the exit-code unknown, since closed),
  `:380-398` (the plugin draft's independent convergence on plain text, and its
  `&&`/`||` precedence defect this amendment does not inherit), `:400-419`
  (§2.6's verdict: dissolved for the diagnosis, surviving for the shape).
- `docs/research/2026-09-03-experiment-02-hook-delivery-results.md:117` (the
  dropped-keys line itself).
- `openspec/changes/the-hook-warns-when-it-is-not-active/proposal.md:151-168`
  (the parse-mode consequence this amendment closes) and `:202-213` (the stated
  coupling with #233 and #254).
- Re-derived in this session, from commands run here: the digest's first write
  and its unconditional counter line (`internal/verb/prime.go:672-716`); the
  instance token's 12-hex alphabet (`internal/instance/instance.go:78`); coded
  refusals going to stderr (`internal/cli/dispatch.go:47, :53`); the
  `sessionstart` driver and its exit-0 assertion
  (`internal/cli/script_test.go:135-158`); template and golden being
  byte-identical; the three fixtures' every JSON-shaped assertion; the
  schema-v2 sibling's non-interference (`grep -n '11\.1'` and `grep -n
  'TC-SCAF'` both empty); and the six-state behavioural matrix plus the JSON
  validity and apostrophe count of the new command string, run against
  `/bin/sh` and a HEAD-built binary in scratch repositories outside this
  repository.

## Status

Status: **accepted — 2026-09-03** (batched mode: owner-accepted S5 DoD of 2026-09-03 — plain text, failure branch on stdout, exit 0; the options research's surviving fork closed by that DoD plus the run experiment; independent verifier round 1 ACCEPTABLE WITH EDITS, seven applied and read back). Applies after the schema-v2 landing. · applied 2026-09-04 (spec 3.133, test-design 80)

## Drafter's notes

1. **The surviving fork is answered by the ruling, not by this drafter.** The
   options research left "which replacement shape and what the exit-code
   contract becomes" open among (A), (B) and (C). S5's DoD names plain text and
   exit 0 for the failure branch, which is (A) with the exit-code half settled;
   the experiment the same DoD required as a precondition has since run in both
   modes. (B) would have kept the field contract intact at the cost of embedding
   JSON inside JSON without a tool guaranteed present in an adopter's
   environment — the dependency the current hook deliberately avoids — and (C)
   would have added a new file under `.selftracked/` and an indirection the
   agent must know to follow. Neither is re-argued here.
2. **The failure line's wording is a mechanism choice inside the ruled
   contract.** The DoD says "the failure branch prints on stdout and exits 0"
   and does not dictate the text. The two properties that are load-bearing —
   a first character that is not `{`, and the replaced object's repair hint
   carried verbatim — are pinned by `TC-SCAF-60` and `TC-SCAF-61`. The
   `selftracked:` prefix and the choice not to reuse `WARNING` are the
   drafter's, both for stated reasons, and either can be reworded in one edit
   without touching the contract.
3. **The digest's terseness is a consequence, not a defect, and it is filed
   rather than fixed.** Moving the hook onto the digest means the session
   receives counts where the payload carried lists. Growing the digest is a
   change to a surface the spec calls "explicitly outside this stable contract"
   and would want its own justification, its own bound argument (§11.1's render
   bound and the uncapped `epics_active[]`) and its own rows. A tracker line is
   the right home for it; this amendment states the trade and stops.
4. **Three copies of one string, gated by nothing.** Delta 1 (§11.1) and delta 6
   (template and golden) must be edited together and no script checks that they
   were — the fence gate covers §9's `pre-commit` only. This is the same
   pre-existing gap the S4 amendment recorded, unchanged by this one; the fourth
   copy, this repository's own `.claude/settings.json`, is deliberately outside
   `check-installed-copies.sh` and is therefore edited by hand under the rider
   above rather than by any gate.
5. **Nothing here may be reused as a Before block by #254.** Task **#254**
   (`SELFTRACKED_CALLER=hook`, epic `telemetry`) edits the same generated string.
   Whichever of the two lands second re-derives its Before from the file as it
   then stands, never from a sibling proposal's text — the rule the S4
   amendment set and this one follows.
6. **Confidentiality.** This proposal describes selftracked's own scaffold and
   the harness's documented and measured behaviour only. It names no consumer
   of the tracker and describes no repository other than this one.
