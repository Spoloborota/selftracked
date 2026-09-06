# Install gate and SessionStart hook delivery: options (#232, #233)

Date: 2026-09-03 (`date -u` → `Thu Sep  3 10:45:39 UTC 2026`). Repository HEAD
at writing: `c042a40392c404d00a3dd7dcb786c0c2f525dc88`. Tasks **#232, #233**;
both homed to story `pilot-rework/S5`, "Install gate and SessionStart hook
semantics (#232, #233)" (`.selftracked/dump.sql:667`). Every `file:line`
citation and command output below was produced by a `grep -n`, `sed -n` or
`Read` run in this session. This session ran read-only: no `git` mutation, no
`sqlite3` against `.selftracked/db.sqlite`, no file written other than this
one.

## 1. #232 — `verify` exit 0 cannot serve as an install gate

### 1.1 What is observed

Task #232's create event (`.selftracked/dump.sql:1848`, seq 1005,
2026-08-31): "`verify` is insensitive to install completeness — install-class
rules are all advisory"; "`verify` exited 0 before hook activation and before
the SessionStart member was chained (R10/R11 are advisories), so `verify exit
0` cannot serve as an install gate even though rehearsal evidence used it as
one."

The guide's own documented sequence reproduces exactly this state, not just
the private rehearsal the note cites. §6, "Rehearse against a disposable
clone" (`docs/migration-guide.md:262`): `selftracked verify` is "the round's
gate: 0 violations" — run before any hook exists. §7, "The live install"
(`docs/migration-guide.md:300-311`): `init`, `import --legacy`, `verify` run
first; only *after* that block does the guide say "Then chain the hooks per
the printed recipe … and confirm your own gate still passes end to end." So
the guide's own procedure calls `verify` and expects 0 violations at a point
where neither the git hooks nor the SessionStart member exist yet — the task
note's premise is the documented happy path, not an edge case.

### 1.2 R10, R11 and any other install-class rule: exact checks and why advisory

Both are in `advisoryRules` (`internal/verify/verify.go:35`):
`map[string]bool{"R10": true, "R11": true, "R13": true, "R15": true, "R16":
true}` — advisory findings never affect `verify`'s exit code
(`docs/v0-spec.md:2711-2717`: "`--quiet` suppresses the report while advisory
findings never affect the exit code").

- **R10** (`docs/v0-spec.md:2758`; code `internal/rules/rules.go` predicate,
  driver `internal/verify/rules_fs.go:476`, `func r10`): two triggers on an
  ACTIVE epic — (a) no story in a non-terminal status ("no home, no window"),
  (b) idle: no READY/IN-PROGRESS story and no non-correction worklog append
  in `idle_days`, anchored on `epics.created_at`. **Both triggers are about
  epic workability and staleness. Neither reads anything about git hooks,
  `.claude/settings.json`, or the SessionStart member.** Confirmed by command:
  `grep -rn "SessionStart\|settings.json" internal/verify/ internal/rules/`
  returns zero matches anywhere in the rule engine. R10 is advisory because a
  homeless/idle epic is a workflow signal the owner should see, never a
  correctness defect a commit should be blocked on (`docs/v0-spec.md:2758`
  states this as the rule's own design, not as an install concern). **The
  task note's parenthetical "(R10/R11 are advisories)" mis-cites R10 as an
  install-class rule; it is not one.**
- **R11** (`docs/v0-spec.md:2759`; code `internal/verify/r11.go:67`, `func
  r11`, `const ruleR11 = "R11"` at `:19`): checks, **for each of pre-commit
  and post-commit only**, whether the effective git hook location
  (`core.hooksPath` or `.git/hooks`) is or chains `.selftracked/hooks`, with
  an executable-bit requirement on both the location and any chaining
  wrapper (best-effort textual detection of the chain reference outside
  comments). **R11 checks git-hook chaining exclusively — its spec row never
  mentions `.claude/settings.json` or SessionStart at all**, confirmed by
  reading the full row. R11 is advisory by design because its detection is
  explicitly a heuristic and not a sound check: `docs/v0-spec.md:2797-2798`
  states "R11 is advisory and 'best-effort textual detection' is its honest
  ceiling" — a quoted string inside a live shell line before the real
  reference can defeat the matcher, so a hard failure on this signal would
  risk false-positive blocks on a correctly-chained hook.
- **No other rule is install-class.** The only two occurrences of
  "SessionStart" or "settings.json" anywhere under `internal/verify/` or
  `internal/rules/` are zero (command above) — **no verify rule of any kind
  checks whether the SessionStart member exists or is chained into
  `.claude/settings.json`.** This is the real gap #232 is naming: it is not
  that an existing check is merely advisory, it is that the SessionStart
  half of "hook activation" has no check at all, existing or advisory.

**ADRs**: `ls docs/decisions/` lists exactly two — `0001-hostile-clone-
filesystem-containment-is-out-of-scope.md` (scopes out defending the
filesystem layout against a hostile clone; unrelated) and
`0002-the-governance-apparatus-is-the-method-not-the-product.md` (states that
`init`/scaffold ship the agent contract and tracker only, not this
repository's own amendment/critic process; unrelated to install-completeness
checking). **Neither ADR addresses verify, hooks, prime, or an install gate.**

### 1.3 The verb catalog: is there room for an install-check, and does adding one need an amendment

The spec states the closed-verb-set design decision twice: `docs/v0-spec.md:
1556-1557` ("Agents must not write SQL. Agents hallucinate schema details;
they get a **closed verb set** with `--json` everywhere") and
`docs/v0-spec.md:1722-1725` (D11, decided: "**No CLI framework**: stdlib
`flag` + a hand-rolled verb registry. With a **closed ~24-verb set**,
JSON-only errors, and the strict 0/1/2 exit contract … any framework costs
more"). The verb catalog's own `verify` row (`docs/v0-spec.md:2587`) is
`` `verify [--quiet] [--fast]` `` — exactly two flags exist today; there is no
`--install`. Command confirms no such surface exists yet:
`grep -rn "\-\-check\|doctor\|--install" internal/verb/ internal/cli/
docs/v0-spec.md` (excluding "checked"/"checking") returns nothing. Across the
spec's own amendment-closing sentences, "no new verb, no new flag" recurs
dozens of times as the thing an amendment states it did **not** need to do —
the inverse holds structurally: a change that *does* add a verb or a flag is
change big enough to need the same amendment travel a schema or rule-set
change gets. This is also this repository's non-negotiable #1
(`.claude/CLAUDE.md`): "Any implementation decision that deviates from
`docs/v0-spec.md` is written as a change proposal under
`openspec/changes/<name>/`". **A `verify --install` flag, an `init --check`
flag, or a new `doctor` verb are all spec deviations from the closed catalog
and each requires an amendment before landing** — none is a free code change.

### 1.4 What the guide and the fidelity DoD use as the install gate today

§6/§7 use exactly `selftracked verify` with 0 violations, run *before* hook
chaining (§1.1 above) — there is no separate check step for hook activation
at all; §7's only instruction after chaining is "confirm your own gate still
passes end to end," which re-runs the *host's* pre-commit gate, not a
selftracked check.

The already-applied amendment `import-fidelity-is-audited-not-assumed`
(task #236, applied 2026-09-02, `docs/migration-guide.md:408-425` §9
"Definition of Done for an import round") does **not** already cover this
gap — read in full, its entire subject is **content fidelity** (a
fresh-actor sampled prose-vs-row audit of imported data), enforced by one
runnable criterion that checks only that an audit document's path exists
(`docs/migration-guide.md:418-421`: "that is a command, and it checks
**existence only**"). It says nothing about hooks, SessionStart, or install
completeness anywhere in its text. So option (D) as literally posed — "does
the fidelity DoD already require something stronger" — is **no**; a guide-only
fix for #232 would need a *new*, separate clause and a *new* runnable
criterion, not an extension of an existing one.

### 1.5 Options

**(A) `verify --install` mode: install-class advisories become violations,
exit 1, opt-in flag.** New flag on the closed-catalog `verify` verb (amendment
required, §1.3). Because no existing rule checks SessionStart chaining at
all (§1.2), this mode cannot be built by promotion alone — it needs new check
logic (parse `.claude/settings.json`, confirm a `SessionStart` member exists
and its command matches or plausibly wraps the template) *in addition to*
promoting R11's existing git-hook-chaining check for this mode only.
*Consequence:* default `verify` (no flag) is unchanged and stays green on a
freshly-`init`ed, not-yet-chained clone — compatible with the guide's current
§6/§7 sequence as written. The install-completeness question is answered only
when someone remembers to pass `--install`, which is the same discipline
problem in a new shape.

**(B) Promote R11 (and, if in scope, R10) to always-red violations.** R10
must **not** be folded in — §1.2 shows it is not an install-class rule at
all, and promoting it would fail full `verify` on any workable-but-idle
active epic, a large and unrelated blast radius. Promoting R11 alone still
does not close the SessionStart gap (R11 never checked it — §1.2), so B on
its own only half-solves #232, and it directly breaks the guide's documented
§6/§7 sequence, which calls `verify` and expects 0 violations before hooks
are chained (§1.1) — landing B without also rewriting that sequence would
make the guide's own happy path fail its own stated gate. It also promotes a
rule whose spec text calls its detection "best-effort" with a documented
false-negative gap (`docs/v0-spec.md:2794-2798`) to a hard failure, risking
false-positive blocks on a correctly-chained hook the matcher cannot see.

**(C) `init --check` subcommand (or flag).** Functionally close to (A) — same
new-verb/new-flag amendment cost (§1.3), same need for new SessionStart-check
logic since no existing rule covers it. No functional reason found to prefer
this entry point over `verify --install` other than naming/discoverability
("check after init" reads more naturally at the point in §7 the guide already
calls it) — a genuine, low-stakes naming choice, not a forced one.

**(D) Keep advisory; strengthen the guide's DoD instead.** Confirmed not
already covered by the applied fidelity DoD (§1.4). The cheapest option: add
a new guide clause plus a new runnable criterion on the adoption epic (the
same shape §9 already uses for content fidelity), naming the concrete
install-completeness evidence the owner wants captured (e.g., a checklist
line confirming both git-hook chaining and the SessionStart member, verified
by hand or by a small script the guide ships as a snippet rather than a new
verb). No code change, no amendment beyond the guide text itself, but it
provides no automatic enforcement beyond existence-of-the-checklist-document,
exactly as thin as §9's own existence-only gate already is.

### 1.6 Test-design next ids

`grep -n "TC-VER\|TC-INIT" docs/v0-test-design.md` returns nothing — those
prefixes are not used. The prefixes covering this area are `TC-INST` (last
`TC-INST-33`, `docs/v0-test-design.md:2981`) for tracker-resolution behavior
and `TC-HOOKS` (last `TC-HOOKS-57`, `docs/v0-test-design.md:3342`, count 57 at
`:4520`) for hook-chaining/gate behavior including R11's variant table
(`TC-HOOKS-51..55`, `docs/v0-test-design.md:3337-3341`) and `TC-SCAF` (last
`TC-SCAF-52`, `docs/v0-test-design.md:3422`, count 52 at `:4521`) for
`init`/scaffold behavior. A new install-check surface's cases would extend
whichever prefix owns the verb it lands on: `TC-HOOKS-58…` if it is a
`verify` mode (R11's own family), `TC-SCAF-53…` if it is an `init` flag.

### 1.7 Verdict

**FORK SURVIVES.** The owner must choose between: (A/C) a new opt-in
stricter check — new verb/flag, amendment-gated, leaves default `verify`
silent-by-default on an unchained clone exactly as today, but requires
writing net-new SessionStart-check logic since nothing checks that today; (B)
promoting R11 alone to a permanent violation — cheapest in rule-count but
breaks the guide's own documented §6/§7 sequence (verify called before
chaining) and hardens a rule whose spec text names its own false-negative
gap; or (D) a guide-only DoD clause with a new runnable criterion — no code,
but only as enforceable as its existence-only gate, mirroring §9's own
acknowledged limit. R10 is not in scope for any option — it is not an
install-class rule, and the task note's grouping of it with R11 is not
supported by the spec or the code.

## 2. #233 — SessionStart hook masking and headless prime delivery

### 2.1 The decisive observation (feasibility doc §5, quoted in full)

`docs/research/2026-09-01-plugin-distribution-feasibility.md:139-188`,
"Experiment 02 — why the SessionStart hook did not deliver `prime`". Three
runs (plugin hook via `--plugin-dir`/`-p --output-format json`; a control:
the same command as a project hook in `.claude/settings.json`, no plugin;
plugin hook via `--print --output-format stream-json --verbose`) each
measured **F** (hook fired), **P** (prime produced valid JSON on stdout,
marker present), **D** (the marker reached the model's context). All three:
`fired`, `produced`, **`not delivered`**. `--debug-file` gave the identical
cause in the plugin run and the control:

> `[DEBUG] Hook JSON output had unrecognized keys (ignored): instance,
> epics_active, epics_paused, epics_backlog, ready, triage, in_review, stale,
> sprint_goals, notices, totals, dump_divergence, dump_requires_newer_binary.`

The doc's own diagnosis (`:162-169`): "Claude Code parses a hook's stdout: if
it is valid JSON it is read as the hook-output protocol
(`hookSpecificOutput.additionalContext` and its siblings) and unknown keys are
dropped; for SessionStart 'Claude Code adds stdout it treats as plain text to
Claude's context' (hooks-guide). `prime --json` emits a flat JSON object with
none of those keys, so the hook 'succeeds' and delivers nothing." The control
run (R2) is what makes this **not a plugin problem**: it ran the identical
`sh -c 'selftracked prime --json …'` command the scaffolded
`.claude/settings.json` ships, with no plugin involved, and lost delivery the
same way.

### 2.2 The scaffolded hook: every branch and its exit code

Template (`internal/scaffold/templates/claude_settings.json:12`, one line):

```
sh -c 'selftracked prime --json 2>/dev/null || { selftracked load >/dev/null 2>&1 && selftracked prime --json; } || echo "{\"error\":\"selftracked state unavailable\",\"hint\":\"run selftracked load (if load refuses a newer dump, upgrade selftracked); see .selftracked/dump.sql\"}"'
```

This is `A || { B && C } || D` where `D` is a literal `echo` that succeeds
unless `echo` itself fails. Tracing the three branches the spec names
(`docs/v0-spec.md:3702-3722`, §11.1):

1. **Healthy** (`A` = `prime --json` succeeds): short-circuits, exit = A's
   exit = 0.
2. **Fresh clone / missing DB** (`A` fails, `B` = `load` then `C` = `prime
   --json` both succeed): group exit = C's exit = 0.
3. **Irreconcilable** (`A` fails, `B` or `C` fails): falls to `D`, the literal
   `echo`, which exits 0.

**Every branch exits 0** — this is stated as an explicit test comment, not
inferred: `internal/cli/testdata/sessionstart.txtar:1-3`: "S8c SessionStart:
the §11.1 hook's three branches … Each branch emits exactly one JSON object
and **the hook always exits 0**." The test's own three branches (Branch 1
healthy, Branch 1b divergent-but-readable, Branch 2 missing-DB, Branch 3
irreconcilable, `:5-33`) confirm this by construction — none uses
`expectexit` to assert non-zero anywhere in the file.

**What the spec requires the hook to do:** `docs/v0-spec.md:3702-3722` (§11.1)
gives the exact JSON command above verbatim and states "Three branches, all
**emitting exactly one JSON object**" — the spec's normative text is JSON
output in every branch, which is exactly the shape §2.1 shows Claude Code
drops. The spec does not separately state required exit codes for the hook
(§11.1 is entirely about the JSON payload's field contract); `prime`'s own
cell (`docs/v0-spec.md:2588`) is a one-line pointer back to §11.1. **The spec
itself currently mandates the broken shape** — any fix to the hook's stdout
format is therefore a spec deviation needing an amendment (non-negotiable #1),
not a code-only change.

### 2.3 Which stdout shape reaches the context — repo evidence, and what remains owed

**The negative half is experimentally confirmed by this repo**: JSON with
`prime --json`'s field names, in headless (`claude -p`) mode, across three
independently-instrumented run configurations, is parsed as the hook-output
protocol and its unrecognized keys are silently dropped (§2.1). This is a
first-hand experiment (MARKER-7731 objective check), not a documentation
claim.

**The positive half is not yet experimentally confirmed by this repo.**
Every run in Experiment 02 tested a **JSON**-emitting hook; none tested a
plain-text-emitting hook against the same F/P/D marker methodology. The claim
that plain stdout is added to context — quoted in §2.1 as "Claude Code adds
stdout it treats as plain text to Claude's context" — is attributed to
`hooks-guide`, i.e. Claude Code's own documentation, cited secondhand inside
this repo's research doc; it is not this repository's own experimental
result. The `{"hookSpecificOutput": {...}}` wrapper shape named as the other
candidate fix (`:183-185`) is likewise untested by any experiment in this
repo — no run tried it. **Interactive-mode delivery, in either shape, has
zero runs in this repo**: all three Experiment 02 runs used `-p`
(non-interactive); the task's own note in the tracker states plainly
"Interactive-mode delivery not observed" (`.selftracked/dump.sql:607`).

So story S5's DoD clause — "headless-vs-interactive prime delivery semantics
are established by experiment before any hook change" — is **partially**
met: the headless-JSON-fails half is proven; the headless-plain-text-works
half rests on vendor documentation, not this repo's own experiment; the
entire interactive half is unrun. **The experiment is still owed** for the
positive/interactive cases. Design, one paragraph: reuse Experiment 02's own
F/P/D marker methodology (a unique token seeded as an epic goal, since task
titles never appear in `prime --json` by design) against two new hook
variants — (i) a plain-text-emitting hook (`selftracked prime` human output,
no `--json`) and (ii) a `{"hookSpecificOutput":{"hookEventName":
"SessionStart","additionalContext":"<prime --json output>"}}`-wrapped hook —
each run twice: once headless (`claude -p --output-format json`, ask whether
the context contains the marker) and once interactively (start a session,
issue the same yes/no question as the first turn, read the transcript for
the marker rather than trusting the model's self-report, matching Q1's
original methodology note in §5's own preamble that a self-report alone was
insufficient). Four runs total (2 shapes × 2 modes), each recording F/P/D
exactly as Experiment 02 did; `--debug-file`/`--debug hooks` captured in both
modes so a shape that silently fails shows the same class of diagnostic
Experiment 02 relied on.

### 2.4 Options

**(A) Hook emits plain text instead of `--json`.** Scaffold template
(`internal/scaffold/templates/claude_settings.json:12`) changes to call
`selftracked prime` (human output) in place of `prime --json`, with the same
`A || { B && C } || D` fallback shape reusing the human-readable digest
instead of a JSON error object. Spec touch: §11.1's exact command block
(`docs/v0-spec.md:3705-3706`) and its "emitting exactly one JSON object"
framing (`:3709`) both change — the stable `--json` contract described at
length afterward (`:3724-3778`) would need to be re-scoped as "what `prime
--json` returns when invoked directly," decoupled from what the *hook*
emits, since the hook would no longer carry that payload verbatim. `prime`'s
own cell is unaffected (it still supports `--json`; only the hook's own
invocation changes). Exit codes: the human-output command's own three
branches would need the same masking question asked again for the new
command shape — not free to assume `echo`'s always-0 pattern still fits once
the payload is prose rather than a literal JSON string.

**(B) Hook wraps `prime --json` into `hookSpecificOutput.additionalContext`.**
Keeps `prime --json`'s stable, machine-parseable payload as the underlying
call and adds a `jq`-or-shell wrapper producing
`{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":
"<prime's JSON, stringified>"}}`. Spec touch: §11.1's command block changes to
the wrapped shape; the field contract at `:3724-3778` stays intact (`prime
--json`'s own output is unchanged, just re-nested), which is a smaller
normative diff than (A). New complexity: the wrapping shell needs a way to
embed the inner JSON as a *string value* (escaping) without a JSON tool
guaranteed present in every adopter's environment — the current hook already
avoids depending on `jq`; introducing that dependency (or hand-rolled
escaping) is a new consideration this option must resolve. Untested in this
repo (§2.3) — the DoD's experiment clause bears directly on this option.

**(C) Hook writes prime output to a file and emits a one-line pointer.**
Neither the plain-text-delivery nor the wrapper-delivery question needs
answering first, since a short pointer sentence is unambiguously "stdout
Claude Code treats as plain text" territory by construction (a one-line
sentence, not attempted JSON) — this is the one candidate whose delivery
shape is not in doubt even before the owed experiment runs, though it still
should be run through the same F/P/D check for certainty. Spec touch:
§11.1's command changes to write the payload to (e.g.)
`.selftracked/prime.json` or similar and print a short human sentence naming
that path; the "stable contract" text at `:3724-3778` would then describe
the *file's* content rather than the hook's stdout, and a new file under
`.selftracked/` needs the same gitignore/layout treatment §9's tree diagram
gives every other local file. Adds one more moving part (a file the agent
must know to read) versus (A)/(B) putting everything in the one channel a
session already reads by default.

**Exit-code behavior across all three:** the failure branch (today's static
`error` JSON / its plain-text or file-pointer equivalent) is a candidate for
a non-zero exit under any of the three, since that branch signals a genuine
problem an operator should notice — but **whether Claude Code blocks or
otherwise treats a session differently on a non-zero SessionStart exit is
unknown**: no experiment or documentation citation for this exists anywhere
in this repo (checked: the plugin-distribution feasibility doc's full §3
documentation-quote block has no exit-code discussion; no other research doc
addresses it). This is a second, separate small unknown from the stdout-shape
question and would need its own brief experiment (a hook that always exits 1
in `-p` and in an interactive session, checked for whether the turn/session
is blocked, retried, or unaffected) before the masking fix legislates new
exit codes for the error branch.

### 2.5 Interaction with plugin-distribution

`docs/research/2026-09-02-plugin-install-design-draft.md:29-38` ("SessionStart
hook (plain text, fixes the #233 shape problem)") designs the plugin's own
hook as **plain text**, citing "E02 proved JSON is swallowed," and states
plainly "Text output, never JSON." So **yes, in intent a single shape fix
serves both**: the plugin draft has already converged on option (A)'s shape
independently, meaning whichever fix #233 lands (if it is A) needs no
separate plugin-side design — the plugin's own hook is drafted to the same
shape already. Two caveats found reading the draft's actual script
(`:31-36`): first, it is DRAFT input to an un-ratified story (S2, not yet
ratified per the doc's own header, `:2`), so nothing there is committed
design; second, the draft's shell line — `selftracked prime 2>/dev/null ||
selftracked load >/dev/null 2>&1 && selftracked prime` — is written without
the scaffold template's explicit `{ }` grouping, so its actual short-circuit
behavior differs: `&&`/`||` are left-associative at equal precedence in POSIX
shell, so this parses as `(A || B) && C`, and when `A` (the first `prime`)
succeeds, `(A || B)` is true and the trailing `&& C` still runs a **second**
`prime` invocation on every healthy startup — a bug in the draft, not a
finding about #233's own root cause, but worth the owner's eye before this
shape is adopted verbatim as the plugin's fix.

### 2.6 Verdict

**FORK DISSOLVED for the stdout-shape diagnosis**: the JSON-drop root cause is
settled by repo evidence (§2.1) and is not itself in question — every option
(A/B/C) exists only to pick the *replacement* shape, not to re-litigate
whether the current shape is broken. **FORK SURVIVES for which replacement
shape and what the exit-code contract becomes**: the owner must choose among
(A) plain text — smallest runtime dependency, largest spec-contract
re-scoping, independently already the plugin design's own choice; (B) the
`hookSpecificOutput` wrapper — smallest spec-contract change, adds a
JSON-embedding dependency the current hook avoids, and is the least-tested of
the three; (C) file-plus-pointer — least delivery risk (a short plain
sentence), but adds a new tracked/gitignored artifact and an indirection the
agent must know to follow. The story's own DoD gate ("headless-vs-interactive
prime delivery semantics established by experiment before any hook change")
is **not yet fully satisfied**: the headless-JSON-fails half is proven by
this repo's Experiment 02; the plain-text-succeeds half and the entire
interactive-mode half rest on vendor documentation or are simply unrun (§2.3)
— the experiment in §2.3's design paragraph is owed before any of A/B/C
lands, per the story's own stated precondition.

## 3. Summary table

| # | What is checked/broken today | Advisory or enforced | Recommended framing | Owner decision needed |
|---|---|---|---|---|
| 232 | R10 (unrelated to install), R11 (git-hook chaining only, advisory, heuristic); no rule checks SessionStart chaining at all | Both R10/R11 advisory by design; SessionStart gap has no rule, advisory or not | A new opt-in check (verb flag) rather than promoting R11, since R11 alone can't close the SessionStart gap and R10 shouldn't be touched | Opt-in stricter mode (A/C) vs. promoting R11 and rewriting the guide's §6/§7 sequence (B) vs. guide-only DoD clause (D) |
| 233 | Scaffolded hook's `A \|\| {B && C} \|\| D` shape exits 0 in every branch (test-confirmed); `prime --json`'s flat object is parsed as hook-output protocol and dropped (experiment-confirmed, headless only) | N/A (hook has no exit-code contract today) | Run the owed plain-text/wrapper × headless/interactive experiment before committing to a shape; the plugin design has already converged on plain text (A) independently | Which replacement shape (A/B/C) and what the failure branch's exit code should be, pending the exit-code-blocking unknown |

## Verification commands

```
git rev-parse HEAD
date -u
grep -n "R10\|R11" internal/rules/rules.go internal/verify/rules_fs.go docs/v0-spec.md
sed -n '2758,2759p' docs/v0-spec.md
sed -n '2790,2798p' docs/v0-spec.md
grep -n "^func r10" internal/verify/rules_fs.go
grep -n "^const ruleR11\|^func r11" internal/verify/r11.go
sed -n '30,40p' internal/verify/verify.go
grep -rn "SessionStart\|settings.json" internal/verify/ internal/rules/
ls docs/decisions/
sed -n '1549,1557p' docs/v0-spec.md
sed -n '1707,1725p' docs/v0-spec.md
grep -n "^| \`verify\` |" docs/v0-spec.md
grep -rn "\-\-check\|doctor\|--install" internal/verb/ internal/cli/ docs/v0-spec.md
sed -n '250,311p' docs/migration-guide.md
sed -n '408,425p' docs/migration-guide.md
grep -n "TC-VER\|TC-INIT" docs/v0-test-design.md
grep -n "TC-INST-33\|TC-HOOKS-5[0-7]\|TC-SCAF-5[0-2]" docs/v0-test-design.md
sed -n '4520,4522p' docs/v0-test-design.md
sed -n '139,188p' docs/research/2026-09-01-plugin-distribution-feasibility.md
sed -n '1,20p' internal/scaffold/templates/claude_settings.json
sed -n '1,35p' internal/cli/testdata/sessionstart.txtar
sed -n '3702,3722p' docs/v0-spec.md
sed -n '1,45p' docs/research/2026-09-02-plugin-install-design-draft.md
./bin/selftracked log 232
./bin/selftracked log 233
```
