# Change: the SessionStart hook warns when the git gate is not active

Target: `docs/v0-spec.md` §11.1's verbatim hook block (`:3704-3707`) and the
three-branch paragraph under it (`:3709-3722`), §9's hook-activation passage
(`:3385-3414`), the status line (`:13`, currently revision **3.130**) and the
revision history's closing line (`:1522`). Revision bump: **3.131** — the
number is re-derived at application, since another proposal may land first.
Riders: `internal/scaffold/templates/claude_settings.json:13` and its golden
`internal/scaffold/testdata/golden/.claude/settings.json:13` (the same string,
twice), `internal/cli/testdata/sessionstart.txtar`,
`internal/scaffold/content_test.go`, `docs/v0-test-design.md` (revision 77 at
drafting, `:3`, → **78**; six new `TC-SCAF` rows, the highest id at drafting
being `TC-SCAF-52` at `:3422`), and `docs/migration-guide.md` §1 (`:16-26`).
**No schema change, no new verb, no new flag, no new refusal token, no
exit-code change, and no change to `prime`'s JSON contract.**

## Why

Task **#231** ("core.hooksPath activation is machine-local and documented in
no committed file", `selftracked show 231`, run this session) names a
gap the research re-derived in full
(`docs/research/2026-09-03-install-recipe-and-activation-options.md` §2.1–§2.2):

- `hookActivation` (`internal/scaffold/activate.go:25-39`) prints the
  activation advice — `takeoverAdvice()` (`:60-64`,
  `git config core.hooksPath .selftracked/hooks`) or `chainingRecipe()`
  (`:78-89`) — **exactly once, at the `init` run**, and writes it into no
  file. The activation itself is local git config, never committed.
- The tracked hook *scripts* travel with every clone, but nothing committed
  tells the next machine to activate them. `grep -n -i hook` over the
  templates the scaffold installs shows why: the generated `PROMPT.md`
  mentions hooks only for POSIX portability and for pre-commit staging
  (`internal/scaffold/templates/PROMPT.md:14,16,62,64` — checked this session
  against `PROMPT.md` itself, whose only hook lines are those four), and
  `AGENTS.md` mentions them not at all.
- **R11 is the only later check**, and it runs only when someone runs
  `verify` — advisory, never setting the exit code
  (`internal/verify/r11.go:30-42`). `--fast`, the partition the pre-commit
  hook itself runs, deliberately **skips R11**
  (`internal/verify/verify_test.go:959-971`), so the gate that would report
  the inactive gate is the gate that is not running.

So a fresh clone of an already-adopted repository is silent about a
pre-commit gate that does not exist on that machine: nothing refreshes or
stages `dump.sql` and `STATE.md`, and the first signal is whatever damage the
missing gate lets through.

**The owner ruled 2026-09-03** (recorded here in English by meaning; the
story's own DoD carries it — `selftracked show epic:pilot-rework/S4`,
run this session): **option B** — the SessionStart hook itself warns every
session when the repository's git hooks are not active, the warning printed
on **stdout** with the hook exiting **0**. Options A and C (a paragraph in
the generated `PROMPT.md`, or a new committed note) are declined: both put
the reminder in a document that must be re-read to work, and under the
plugin design `PROMPT.md` leaves the adopter repository altogether
(`docs/research/2026-09-03-install-recipe-and-activation-options.md` §2.3–§2.5
states the A-vs-B trade; §2.4 additionally establishes that the plugin's own
adoption flow activates hooks once at first adoption and leaves the identical
fresh-clone gap, so the reminder is needed under either distribution).

**The stdout-and-exit-0 shape is mandatory, not stylistic.** The
2026-09-03 delivery experiment
(`docs/research/2026-09-03-sessionstart-exit-code-and-headless-delivery.md`,
`claude` 2.1.259) measured it in both modes: §4's headless table shows
plain-text stdout with exit 0 delivered (H1) while exit 1 and exit 2 deliver
**nothing** (H3, H4) and stderr-only delivers nothing (H5); §5.1's
owner-run interactive table matches on every row and adds that a nonzero exit
surfaces a TUI error line quoting **stderr only**. §6 item 7 states the
consequence the design must obey: "whatever the SessionStart hook wants the
model to see … must be written to stdout with exit 0."

## What changes

1. **The generated SessionStart command gains a guard clause ahead of the
   existing fallback chain.** The whole command stays a single `sh -c '…'`
   string; that SessionStart is a single command hook is INV-454, asserted at
   `internal/cli/script_test.go:149-150`, while the `sh -c` wrapper itself is
   asserted nowhere. Nothing about how the harness invokes the command
   changes. The guard, written out:

   ```sh
   h=$(git rev-parse --git-path hooks 2>/dev/null)
   if [ -z "$h" ] || [ ! -x "$h/pre-commit" ] || ! sed "s/#.*//" "$h/pre-commit" 2>/dev/null | grep -q selftracked
   then echo "selftracked: WARNING …"
   fi
   ```

   `git rev-parse --git-path hooks` is **one** git call and returns the
   location git will actually dispatch from — it honours `core.hooksPath`,
   verified empirically this session on git 2.54.0: unset → `.git/hooks`,
   `core.hooksPath .selftracked/hooks` → `.selftracked/hooks`, an absolute
   value → that value verbatim. It replaces the two calls R11 needs
   (`git config --get core.hooksPath` plus `git rev-parse --git-dir`,
   `internal/verify/r11.go:203, 229`) with one.
2. **The predicate covers both of R11's clauses, with one grep.** R11's first
   clause is "the location IS `.selftracked/hooks` and holds the generated
   hooks as executable files" (`internal/verify/r11.go:93-105`); its second is
   "the file at the effective location references
   `.selftracked/hooks/<name>` outside a comment **and** is itself
   executable" (`:106-120`, `hookReferences` at `:153-164`). A single search
   for the token `selftracked` in the comment-stripped effective `pre-commit`
   satisfies both: the generated script names the binary on live lines
   (`internal/scaffold/templates/hooks/pre-commit:2,5,9,15,19,20,24`), and a
   chained wrapper names `.selftracked/hooks/pre-commit` — the exact line
   `chainingRecipe` prints (`internal/scaffold/activate.go:85`). The
   comment strip is `sed "s/#.*//"`, R11's own rule (`r11.go:145-152`:
   everything from the first `#` is dropped, because "false silence is this
   rule's fail-open direction"), so a commented-out chain does not read as a
   live one in either place. The `[ ! -x … ]` test is the executable-bit
   condition both R11 clauses share since rev 3.69
   (`internal/verify/r11.go:55-66`).

   Verified this session against eight states, each run through `/bin/sh`,
   every one exiting **0**: `core.hooksPath` at a populated
   `.selftracked/hooks` → **silent**; unset with an empty `.git/hooks` →
   **warns**; unset with an executable incumbent `pre-commit` carrying the
   printed chaining line → **silent**; an incumbent naming the counterpart
   only inside a `#` comment → **warns**; a dangling `core.hooksPath` →
   **warns**; a chaining wrapper at mode 0644 → **warns**; a directory in no
   git repository → **warns**; `git` absent from `PATH` → **warns**. The six
   states R11 also judges agree with R11's verdict on all six.
3. **The warning goes BEFORE `prime`'s output, and the reason is the exit
   status.** The command's exit status is its last command's. Appending the
   guard after the chain would make an `echo` the last command and so make
   *this amendment* the thing that guarantees exit 0, masking any future
   branch that started exiting nonzero; prepending leaves the exit status
   exactly the chain's own, unchanged by this amendment — which matters
   because the hook's exit-0 property is task **#233**'s subject, not this
   one's. Two further reasons point the same way: the guard then needs **one**
   insertion point rather than one per branch, and it cannot perturb the
   `||` chain's branch selection at all; and `epics_active[]` and
   `sprint_goals[]` are **never capped** (§11.1), so the payload can be long
   and a warning appended after it can sit arbitrarily far from the top of
   the delivered text.
4. **The warning names both repairs, never one.** It carries the takeover
   command `takeoverAdvice` prints verbatim
   (`internal/scaffold/activate.go:62`) **and** the chaining alternative,
   because §9 states that "blindly repointing hooksPath would silently
   disable the host project's existing gates — a real hazard, observed in a
   pilot rehearsal" (`docs/v0-spec.md:3411-3414`): a warning naming only the
   takeover would hand every chained adopter the advice §9 exists to
   prevent. It closes with `trustNote` verbatim
   (`internal/scaffold/activate.go:15`), the one-line disclosure §9 attaches
   to both activation forms.
5. **§11.1's "exactly one JSON object" sentence narrows to the payload.**
   The success and fallback branches still emit exactly one JSON object each;
   what the hook writes to stdout may now be that object preceded by one
   warning line. The narrowing is stated in the spec rather than left for a
   reader to infer.

   **A printed warning also flips how the harness reads that stdout, and this
   proposal states it rather than leaving it to be discovered.** Claude Code
   chooses between hook JSON and plain text by the stream's first and last
   characters: stdout that starts with `{` and ends with `}` is parsed as
   JSON, stdout starting with anything else is taken as plain text
   (`docs/research/2026-09-03-sessionstart-exit-code-and-headless-delivery.md:51-56`,
   quoting the harness rule). Under the JSON path `prime --json`'s flat keys
   are dropped as unrecognized (`:29-32` of the same document, recording
   `docs/research/2026-09-03-experiment-02-hook-delivery-results.md:117`'s
   "Hook JSON output had unrecognized keys (ignored)"). So when the guard is
   silent, stdout still begins `{` and the payload is JSON-parsed and — as
   today — dropped; when the guard prints its warning, stdout begins
   `selftracked: WARNING`, the whole stdout is read as plain text, and the
   `prime` payload that follows it reaches the model as context. This is a
   **delivery-mode** consequence only: the amendment changes no byte of the
   payload, and the delivery mode of the success branch is task **#233**'s
   subject, a follow-up amendment. The flip is derived from the documented
   harness rule above, not measured against a live `claude`.

## What does not change

- **`prime` itself.** No flag, no field, no code path. The research's option
  B was originally framed as a `prime`-side check
  (`docs/research/2026-09-03-install-recipe-and-activation-options.md`
  §2.3); the owner's ruling puts it in the hook, so `prime --json` stays
  byte-identical for every other caller and no `TC-OBS`/`prime` row moves.
- **R11.** Its rule, message, exit contribution and placement are untouched.
  R11 stays the authoritative check; the hook's guard is a **coarser**
  session-start reminder, and this proposal states the two ways it is
  coarser rather than implying equivalence: it inspects **`pre-commit` only**
  (a post-commit-only gap is R11's to report — post-commit is warn-only,
  while pre-commit is the gate that refreshes and stages the pair); and its
  single token would accept an unrelated incumbent hook that happens to run
  some other `selftracked`-named command on a live line. It is **not** coarser
  about resolving a relative `core.hooksPath`: `git rev-parse --git-path
  hooks` honours the setting, resolves a relative value against the repository
  root and re-expresses the answer relative to the current directory — the
  rule `hooksResolutionRoot` implements (`internal/verify/r11.go:171-178, :211-222`),
  measured this session on git 2.54.0, where `core.hooksPath sub/hooks`
  returns `sub/hooks` from the repository root and `hooks` from `sub/`, the
  same directory named twice. The guard therefore agrees with R11's resolution
  from any working directory, not only the project root SessionStart runs
  from.
- **The hook's exit status, in every branch.** It stays the fallback chain's,
  which is 0 in all three branches today; the guard sits ahead of the chain
  and contributes nothing to it. Confirmed end to end this session: warning +
  payload → rc 0; warning + static error JSON → rc 0; silent + payload → rc
  0; no git repository → rc 0; `git` absent from `PATH` → rc 0.
- **The three branches themselves**, their order, their JSON, and the error
  object's hint text. This amendment inserts a clause; it rewrites nothing in
  the chain.
- **Task #233's plain-text rewrite of the success branch (`pilot-rework` S5)
  and task #254's `SELFTRACKED_CALLER=hook` self-marking (epic `telemetry`)
  both edit this same generated string, and this amendment is the base they
  diff against.** `selftracked show 233` (run this session) records the
  coupling in its own note — "#254 (telemetry, SELFTRACKED_CALLER=hook) edits
  the same generated script — whichever lands second diffs against the
  first's applied text" — and `show 254` records that "the spec quotes the
  hook script verbatim in section 9 so this is an amendment". Whichever of
  the three lands next re-derives its Before block from the file, never from
  a sibling proposal's text. #233's own note additionally flags an `&&`/`||`
  precedence defect in the plugin draft's hook script; this amendment's guard
  is written as `if … then … fi`, which has no precedence to get wrong.
- **The plugin proposal supersedes the scaffold this patches, on
  ratification.** `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md`
  delta 8 (`:336-365`, "§11.1 — the hook emits text, not JSON") replaces this
  JSON block and the three-branch paragraph outright, and ships the hook from
  the plugin's `hooks.json` instead of the adopter's `.claude/settings.json`.
  That proposal is **`draft — not accepted`** (`:29`). This amendment is
  therefore a patch to the **current, pre-plugin** scaffold, exactly as story
  S4's DoD scopes it; if the plugin proposal is ratified first, the guard
  clause travels into its replacement text and this proposal's spec deltas
  are re-derived against that text rather than applied as written.
- **`.claude/settings.json` in this repository.** It is the one generated
  file the drift gate names as legitimately unguarded and deliberately
  divergent (`scripts/check-installed-copies.sh:101-115`), and its own hook
  string already differs from the template's (`.claude/settings.json:15`, a
  different `hint`). This amendment does not require editing it, and its
  `core.hooksPath` is set, so the warning would not fire here.
- **No new INV id is minted.** The bootstrap inventory retired at S10
  (`.claude/CLAUDE.md`, "Non-negotiables" item 2); the new content assertion
  rides beside INV-472 in `internal/scaffold/content_test.go:580-584` without
  an id of its own.

## Delta at application (exact text)

### 1. `docs/v0-spec.md` §11.1 — the hook block

Before (`docs/v0-spec.md:3704-3707`, the fenced block whole):

> ````
> ```json
> {"hooks": {"SessionStart": [{"hooks": [{"type": "command",
>   "command": "sh -c 'selftracked prime --json 2>/dev/null || { selftracked load >/dev/null 2>&1 && selftracked prime --json; } || echo \"{\\\"error\\\":\\\"selftracked state unavailable\\\",\\\"hint\\\":\\\"run selftracked load (if load refuses a newer dump, upgrade selftracked); see .selftracked/dump.sql\\\"}\"'"}]}]}}
> ```
> ````

After:

> ````
> ```json
> {"hooks": {"SessionStart": [{"hooks": [{"type": "command",
>   "command": "sh -c 'h=$(git rev-parse --git-path hooks 2>/dev/null); if [ -z \"$h\" ] || [ ! -x \"$h/pre-commit\" ] || ! sed \"s/#.*//\" \"$h/pre-commit\" 2>/dev/null | grep -q selftracked; then echo \"selftracked: WARNING git hooks are NOT active in this clone — the pre-commit gate will not run, and the tracked dump and STATE.md will not be refreshed or staged. If this repository runs no git hooks of its own, activate with: git config core.hooksPath .selftracked/hooks — if it does run its own, chain .selftracked/hooks/pre-commit from them instead, because repointing core.hooksPath would disable them; selftracked init prints both recipes. (repo-tracked hooks execute on your machine — enable only on repos you trust.)\"; fi; selftracked prime --json 2>/dev/null || { selftracked load >/dev/null 2>&1 && selftracked prime --json; } || echo \"{\\\"error\\\":\\\"selftracked state unavailable\\\",\\\"hint\\\":\\\"run selftracked load (if load refuses a newer dump, upgrade selftracked); see .selftracked/dump.sql\\\"}\"'"}]}]}}
> ```
> ````

The warning text carries **no apostrophe and no single quote** — the whole
command is wrapped in `sh -c '…'`, and one would terminate it.

### 2. `docs/v0-spec.md` §11.1 — the branch paragraph

Before (`docs/v0-spec.md:3709-3713`, the paragraph's opening sentences):

> Three branches, all emitting exactly one JSON object: healthy `prime` —
> which itself reports `"dump_divergence": true` when the tracked dump moved
> under a readable DB (the common post-pull case: surfaced by the *flag*, not
> the error branch); `load` then `prime` (fresh clone / missing DB); the
> explicit error object (unreadable or truly irreconcilable state). `load` here

After:

> **A guard clause runs ahead of the three branches and warns when the git
> gate is not live on this machine** (amendment
> `the-hook-warns-when-it-is-not-active`; task **#231**): one
> `git rev-parse --git-path hooks` gives the location git would dispatch
> from — the call honours `core.hooksPath` — and the gate counts as live only
> when that location's `pre-commit` exists, carries an executable bit, and
> names `selftracked` on a line outside a `#` comment, which is §7's R11
> first clause (the location IS the generated directory) and second clause (a
> wrapper chaining it) collapsed into one test with R11's own
> comment-stripping rule. In every other state — unset and unchained, a
> dangling `core.hooksPath`, a wrapper git would not run, a directory in no
> repository, no `git` on `PATH` — one warning line is printed on **stdout**,
> naming the takeover command and the chaining alternative and never one
> without the other, since repointing over an incumbent gate is the hazard §9
> states. The shape is not stylistic: a SessionStart hook's stdout reaches the
> session only when the hook exits 0, a nonzero exit discards it and delivers
> nothing (measured headless and interactively, `claude` 2.1.259), so the
> guard **prints and never refuses**, and it sits ahead of the chain so the
> command's exit status stays the chain's own. The check is advisory in
> exactly R11's sense and deliberately coarser than R11: it reads
> `pre-commit` only, and R11 under a full `verify` remains the authoritative
> rule. Three branches, each emitting exactly one JSON object — a warning
> line, when one is printed, precedes it, and its presence makes the harness
> read the whole stdout as plain text rather than as hook JSON: healthy
> `prime` —
> which itself reports `"dump_divergence": true` when the tracked dump moved
> under a readable DB (the common post-pull case: surfaced by the *flag*, not
> the error branch); `load` then `prime` (fresh clone / missing DB); the
> explicit error object (unreadable or truly irreconcilable state). `load` here

### 3. `docs/v0-spec.md` §9 — the activation passage

Appended after the chaining paragraph's closing sentence. Before
(`docs/v0-spec.md:3410-3414`):

> `SELFTRACKED_SKIP=1` bypasses only selftracked's own gate (and still writes
> the R15 marker); the incumbent's own skip conventions are untouched. Blindly
> repointing hooksPath would silently disable the host project's existing
> gates — a real hazard, observed in a pilot rehearsal against a host repo
> whose incumbent pre-commit was load-bearing.

After:

> `SELFTRACKED_SKIP=1` bypasses only selftracked's own gate (and still writes
> the R15 marker); the incumbent's own skip conventions are untouched. Blindly
> repointing hooksPath would silently disable the host project's existing
> gates — a real hazard, observed in a pilot rehearsal against a host repo
> whose incumbent pre-commit was load-bearing. **This printout is the only
> place `init` states the activation, and it is printed once, on one machine**
> — the activation is local git config and travels with no clone, while the
> hook scripts themselves do. So the generated SessionStart hook restates it
> every session the gate is not live (amendment
> `the-hook-warns-when-it-is-not-active`, §11.1; task **#231**): a warning
> line on stdout naming both this takeover command and the chaining
> alternative above, printed by the hook and never by a `verify` rule, so a
> fresh clone is told before its first commit rather than after.

### 4. `docs/v0-spec.md` — status line and revision history

`docs/v0-spec.md:13`: "revision 3.130" → "revision 3.131". **The number is
re-derived at application** against `:13` as it then stands, since a sibling
proposal may land first. The history's closing line (`:1522`):

> (rev 3.130) → this revision.

becomes:

> (rev 3.130) → the SessionStart hook warns when the git gate is not active:
> `core.hooksPath` activation is per-machine local git config, `init` prints
> it once at the run that scaffolds the repository, and no committed file
> restates it — so a fresh clone of an already-adopted repository ran with no
> pre-commit gate, nothing refreshing or staging `dump.sql` and `STATE.md`,
> and R11, the one rule that reports the state, is skipped by the `--fast`
> partition the hook itself runs. The owner ruled that the reminder belongs in
> the surface every session already reads: the generated SessionStart hook
> gains a guard clause ahead of its three branches that resolves the effective
> hook location with one `git rev-parse --git-path hooks` and judges the gate
> live only when that location's `pre-commit` exists, is executable, and names
> `selftracked` outside a comment — R11's two clauses and its own
> comment-stripping rule collapsed into one test. Otherwise one warning line
> is printed on **stdout**, naming the takeover command and the chaining
> alternative together, since repointing over an incumbent gate is the hazard
> §9 already states, and closing with the same trust note both activation
> forms carry. **Stdout with exit 0 is the only shape that delivers**: a
> nonzero SessionStart exit discards the hook's stdout entirely and reaches
> the session with nothing, measured in both headless and interactive modes,
> so the guard prints and never refuses, and it sits **ahead** of the chain so
> the command's exit status stays the chain's own rather than the warning's.
> The check is deliberately coarser than R11 — `pre-commit` only, one token —
> and R11 under a full `verify` stays the authoritative rule. A paragraph in the
> generated `PROMPT.md` was declined: it must be re-read to work, and under
> the plugin design that file leaves the adopter repository. `prime` is
> untouched — no flag, no field, no change to its JSON contract — and so are
> the three branches, the hook's exit status, R11 and the schema
> (`the-hook-warns-when-it-is-not-active`, §9, §11.1; task **#231**, from the
> first adoption round) (rev 3.131) → this revision.

### 5. The generated settings template and its golden

`internal/scaffold/templates/claude_settings.json:13` and
`internal/scaffold/testdata/golden/.claude/settings.json:13` are **byte-identical
today** (both verified this session) and both become the delta-1 command
string, at the same 12-space indentation, as the single `"command":` value.
`TestInitGolden` (`internal/scaffold/scaffold_test.go:34`) compares the
generated tree against the golden byte for byte, so editing one without the
other goes red; `-update-golden` (`:22`) regenerates it.

**Stated gap, not a rider to be discovered at application:** nothing gates
§11.1's copy of this string against the template. The spec-fence gate covers
exactly one pair — §9's "Generated `pre-commit`:" block against
`internal/scaffold/templates/hooks/pre-commit`
(`scripts/check-hook-fence.sh:72`) — and the installed-copy gate names
`.claude/settings.json` as the pair it must **not** compare
(`scripts/check-installed-copies.sh:101-115`). Delta 1 and delta 5 are
therefore held together by nothing but this proposal; the applier edits all
three (spec, template, golden) in one pass and diffs them against each other
before running the gates.

### 6. `docs/migration-guide.md` §1

Appended to the adoption-posture paragraph. Before
(`docs/migration-guide.md:23-26`):

> subprocess call added to yours. Abandonment is deleting the
> `.selftracked/` directory — plus, if you chained, removing the one line
> you added to your own hook (a call to a deleted script would otherwise
> fail your hook loudly).

After:

> subprocess call added to yours. Abandonment is deleting the
> `.selftracked/` directory — plus, if you chained, removing the one line
> you added to your own hook (a call to a deleted script would otherwise
> fail your hook loudly).
>
> **Activation is per machine, and every clone needs it again.** The hook
> scripts are tracked and travel with the clone; the `core.hooksPath` setting
> that makes git run them is local configuration and does not. So the
> generated SessionStart hook checks the effective hook location at every
> session start and, when the gate is not live there, prints one warning line
> naming both repairs — the takeover command if your repository runs no hooks
> of its own, the chaining line if it does. It only warns: the hook always
> exits 0 and never blocks a session, and a repository whose
> `.claude/settings.json` already existed when `init` ran received no
> SessionStart hook at all and so gets no warning either.

### 7. `docs/v0-test-design.md`

Revision 77 at drafting (`:3`) → **78** with the landing date; §13's stated
figures (the total, the prefix count, the class counts, and the `TC-SCAF` row
of the per-prefix table) are edited **by hand** and then **compared** by
`scripts/check-test-design.py`, which recomputes but never writes
(`scripts/check-test-design.py:23-25`, "recomputed and COMPARED … the
comparison runs on every invocation, flag or no flag"; the script has no write
path — `grep -nE "open\(.*['\"]w|\.write\(|writelines"` over it returns
nothing, run this session). Six rows
appended to the `TC-SCAF` table after `TC-SCAF-52` (`:3422`), continuing the
family that already owns `.claude/settings.json` (`TC-SCAF-50`, `:3420`).
Every row is driven through the `sessionstart` builtin
(`internal/cli/script_test.go:135-158`), which extracts the command from the
generated `.claude/settings.json` rather than transcribing it, and which
already fails the script if the hook exits nonzero (`:156-157`):

> | TC-SCAF-53 | `E-SCAFFOLD / .claude/settings.json × SessionStart — the gate is live` | contract | cli | `core.hooksPath` at a `.selftracked/hooks` holding both generated hooks executable → the shipped SessionStart command → exit 0, the `prime` payload alone, **no warning line**: the first R11 clause satisfied is silence | spec:§9, spec:§11.1, `#231` |
> | TC-SCAF-54 | `E-SCAFFOLD / .claude/settings.json × SessionStart — unset and unchained` | contract | cli | `core.hooksPath` unset and the incumbent hook location holding no `pre-commit` → exit 0, one warning line **before** the payload, naming `git config core.hooksPath .selftracked/hooks` **and** the chaining alternative **and** the trust note; the payload bytes that follow it are unchanged (the case asserts bytes only; the resulting harness delivery mode is task `#233`'s subject) | spec:§9, spec:§11.1, `#231` |
> | TC-SCAF-55 | `E-SCAFFOLD / .claude/settings.json × SessionStart — a chained incumbent` | contract | cli | `core.hooksPath` unset and an executable incumbent `pre-commit` carrying the line `init` prints (`[ ! -x .selftracked/hooks/pre-commit ] || .selftracked/hooks/pre-commit || exit $?`) → exit 0, **no warning line**. The row exists for the false positive: a predicate reading `core.hooksPath` alone would warn every session at an adopter who chained exactly as §9 told them to | spec:§9, spec:§11.1, `#231` |
> | TC-SCAF-56 | `E-SCAFFOLD / .claude/settings.json × SessionStart — the must-warn incumbents` | contract | cli | three legs, each → exit 0 with the warning line: an incumbent `pre-commit` naming the counterpart only after a `#` (R11's own must-not-match case, `TC-HOOKS-53`/`-54`), a chaining wrapper at mode 0644 (R11's mode condition, `TC-HOOKS-49`), and a `core.hooksPath` naming a location that holds no `pre-commit` at all — an absent directory and an empty one, which R11 reports identically (`internal/verify/r11.go:96-99`; R11's existence condition, `TC-HOOKS-46`). The hook's verdict matches R11's on every leg | spec:§7 R11, spec:§11.1, `#231` |
> | TC-SCAF-57 | `E-SCAFFOLD / .claude/settings.json × SessionStart — no git to ask` | contract | cli | two legs → exit 0 in each: the tracker in a directory that is in no git repository, and the same tracker with no `git` on `PATH`. Each prints the warning and then runs the chain normally. R11 treats an undeterminable location as §6.1's environment class and aborts the run (`internal/verify/r11.go:37-42`); the hook may not, a SessionStart hook that fails delivers nothing | spec:§11.1, `#231` |
> | TC-SCAF-58 | `E-SCAFFOLD / .claude/settings.json × SessionStart — the warning rides every branch` | contract | cli | gate inactive, database removed and the tracked dump made unloadable so both `prime` and `load` fail → exit 0, the warning line **first** and the static error JSON after it; the same corpus with the gate active prints the error JSON alone. The guard is ahead of the chain, so no branch can lose it and none can change the exit status | spec:§11.1, `#231` |

## Riders — checked rather than assumed

- **`internal/cli/testdata/sessionstart.txtar`** — its header states "Each
  branch emits exactly one JSON object and the hook always exits 0" (`:3`),
  which delta 2 narrows. Its four `sessionstart` calls all run in a repository
  where `core.hooksPath` is never set (`:5-6`), so **every one of them will
  print the warning** once this lands. Its existing assertions are substring
  matches (`stdout '"epics_active"'`, `:10`) and survive; the header sentence
  is corrected in place and the file gains the `TC-SCAF-53`/`-54` pair as a
  silent leg after `git config core.hooksPath .selftracked/hooks` and a
  warning leg before it. The `! stdout 'selftracked state unavailable'`
  negative at `:27` is unaffected — the warning does not carry that phrase.
- **`internal/scaffold/content_test.go`** — the settings file is already read
  and asserted there (`:125`, `:580-584`, INV-472's deny-list check). The
  warning's two load-bearing phrases (`git config core.hooksPath
  .selftracked/hooks` and `.selftracked/hooks/pre-commit`) get one assertion
  each in that same table, so a reworded warning that dropped a repair is
  caught in the package that owns the template. No new INV id (see "What does
  not change").
- **`internal/scaffold/scaffold.go:342-375`** — the preserve-path notice
  prints the SessionStart **member** rendered from the template itself
  (`:365-375`, asserted at `internal/scaffold/scaffold_test.go:504-538`), so
  the printed recipe picks the new command up with no edit. `TC-SCAF-50`
  (`docs/v0-test-design.md:3420`) needs no change: its subject is that the
  printed object is derived from the template, not what the command says.
- **`internal/scaffold/templates/PROMPT.md`** — checked, **no change**. Its
  only hook lines are the POSIX-portability note (`:14,16`) and the
  pre-commit-staging note (`:62,64`); it describes no SessionStart hook and
  no activation step, so there is nothing here to keep in sync. (Confirmed
  against the generated `PROMPT.md` in this repository, whose `grep -n -i
  hook` returns exactly those four lines.) The same holds for
  `internal/scaffold/templates/AGENTS.md`, which mentions no hook at all.
- **`docs/v0-entity-state-reference.md:4194`** — the §11-deferrals row
  ("The harness integration's own configuration (the SessionStart hook JSON)
  | Modeled only where it touches entity state: the three-branch fallback and
  what each branch can and cannot report | spec:§11.1"). The guard clause is
  a fourth thing the hook does and it reports on E-HOOKS state, so the cell's
  enumeration becomes **incomplete rather than false**. The applier appends
  "…and, from rev 3.131, the pre-branch guard that reports whether the git
  gate is live on this machine" to that cell, rev-anchored and with no
  document-revision bump — the precedent
  `corpus-tasks-carry-links-and-artifacts` set for this file. No other
  entry in that document describes the hook's branches: `grep -n '§11.1'`
  over it returns `:488`, `:574`, `:753` (the escaped-set clauses), `:1164`,
  `:1165`, `:1205`, `:1504`, `:1553`, `:1718`, `:1927` (E-INSTANCE, E-SALT,
  dump and `prime`-payload citations) and `:3340`/`:3364` (the fresh-clone
  upgrade row), none of which states what the hook prints.
- **`docs/v0-execution-plan.md:233` and `docs/stage-openings/s8c.md:132`,
  `:226`** — both name the "three-branch SessionStart fixture" as the S8c
  verification. Neither is edited: the plan freezes at S10 close as the
  bootstrap's historical record (`.claude/CLAUDE.md`), and a stage opening is
  a dated record of what that stage was told.
- **`scripts/check-hook-fence.sh`** — runs at landing and is **unaffected**:
  its one row is `docs/v0-spec.md` / "Generated \`pre-commit\`:" /
  `internal/scaffold/templates/hooks/pre-commit` (`:72`), and this amendment
  edits neither the generated hooks nor §9's fenced block. Its not-compared
  note (`:169-178`) already states which copies it does not guard.
- **`scripts/check-doc-links.sh`** runs at landing; this delta adds no
  relative links.
- **`scripts/check-installed-copies.sh`** — `.claude/settings.json` is the
  pair it explicitly does not compare (`:101-115`), so this repository's own
  copy stays diverged and the gate stays green either way.
- **POSIX portability** — the guard uses `git`, `sed`, `grep` and `test`,
  all POSIX and all already assumed by the generated hooks
  (`internal/scaffold/templates/hooks/pre-commit:16` runs `grep -q`,
  `:9-15` run `test`). §9's stated Windows limitation (Git-for-Windows' `sh`,
  `PROMPT.md:14-16`) is unchanged and no wider.

## Evidence

- Task **#231**'s record and story `pilot-rework` S4's DoD, both read this
  session (`selftracked show 231`,
  `selftracked show epic:pilot-rework/S4`): the DoD names option B,
  the hook as the carrier, and "the warning printed on stdout with exit 0,
  the only shape the 2026-09-03 exit-code experiment showed is delivered".
- `docs/research/2026-09-03-install-recipe-and-activation-options.md` §2.1
  (where `init` prints the activation and that it persists nowhere), §2.2
  (what the committed scaffold outputs say about hooks — nothing), §2.3
  (options A–D with their consequences), §2.4 (the plugin flow activates
  once at adoption and leaves the same gap), §2.5 (the surviving fork).
- `docs/research/2026-09-03-sessionstart-exit-code-and-headless-delivery.md`
  §4 (H1–H5, headless), §5.1 (I1–I3, owner-run interactive), §6 item 7 (the
  settled consequence for the failure branch). Both tables are `claude`
  2.1.259.
- Re-derived in this session, from commands run here: R11's predicate in full
  (`internal/verify/r11.go:67-164`, both clauses, the comment strip and the
  executable-bit condition); `--fast` skipping R11
  (`internal/verify/verify_test.go:959-971`); the activation printer
  (`internal/scaffold/activate.go:25-89`); the template and golden being
  byte-identical (`internal/scaffold/templates/claude_settings.json:13`,
  `internal/scaffold/testdata/golden/.claude/settings.json:13`); the
  `sessionstart` driver and its exit-0 assertion
  (`internal/cli/script_test.go:135-158`); the generated `pre-commit`'s own
  live `selftracked` lines
  (`internal/scaffold/templates/hooks/pre-commit:2-24`); and the eight-state
  behavioural matrix plus the five end-to-end command runs described in
  "What changes" items 2 and 3, executed against `/bin/sh` and git 2.54.0 in
  a scratch directory outside this repository.

## Status

Status: **accepted — 2026-09-03** (batched mode: owner ruling of 2026-09-03 for #231 option B; independent verifier round 1 ACCEPTABLE WITH EDITS, all seven applied; round 2 ACCEPTABLE with one minor edit, applied) · **applied 2026-09-03** (spec 3.131, test-design 78; fresh-context verifier PASS WITH NOTES, make gates exit 0).

## Drafter's notes

1. **The predicate is broader than the brief's literal wording, and
   deliberately.** The task note and the story DoD spell the condition
   "`core.hooksPath` unset or not pointing at the tracker's hooks dir". Taken
   literally that is R11's **first** clause alone, and it would warn every
   single session at an adopter who chained selftracked into an incumbent
   hook — the configuration §9's chaining recipe exists to produce, and the
   one a host repository with load-bearing gates is *told* to use
   (`docs/v0-spec.md:3388-3399`). Permanent, unfixable noise at exactly the
   adopter class the spec protects is worse than the silence the amendment is
   closing, so the guard also accepts a chaining wrapper, which costs one
   `sed`-and-`grep` over one small file. This is a mechanism choice inside the
   ruled contract (option B, the hook warns every session, stdout, exit 0),
   not a re-opening of the ruling; the owner can narrow it in one word, in
   which case `TC-SCAF-55` inverts and the guard loses its last clause.
2. **`git rev-parse --git-path hooks` was verified, not assumed.** The brief
   offered it or `git config --get core.hooksPath` as alternatives. It honours
   `core.hooksPath` — verified on git 2.54.0 across unset, relative and
   absolute values — which is what lets one call replace R11's two. A
   **relative** value is resolved against the repository root and the answer
   re-expressed relative to the current directory, which is R11's own rule
   (`internal/verify/r11.go:171-178, :211-222`): measured on git 2.54.0, with
   `core.hooksPath sub/hooks` the call returns `sub/hooks` from the repository
   root and `hooks` from `sub/` — the same directory named twice. The guard
   therefore agrees with `hooksResolutionRoot` from any working directory, not
   only the project root SessionStart runs from, so there is no divergence to
   state.
3. **Three copies of one string, gated by nothing.** Delta 1 (§11.1), delta 5
   (template and golden) must be edited together and no script checks that
   they were — the fence gate covers §9's `pre-commit` only. This is a
   pre-existing gap, surfaced here because this amendment is the first to
   edit that string since it landed. Whether §11.1's block should join the
   fence table is a §16 question this proposal does not open; a tracker line
   is the right home for it, filed rather than fixed here.
4. **Nothing about this amendment's text may be reused as a Before block by
   #233 or #254.** All three edit the same generated string, and the two
   later ones re-derive their Before from the file as it then stands. The
   deltas above are written against the file as of this drafting session, at
   spec revision 3.130 and test-design revision 77.
