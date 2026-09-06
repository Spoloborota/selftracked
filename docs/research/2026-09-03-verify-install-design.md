# `verify --install`: the concrete design (#232)

Date: 2026-09-03 (`date -u` → `Thu Sep  3 13:05:33 UTC 2026`). Repository HEAD
at writing: `14f2a60ad9a84e6a29719ef455dc89ba6a98f820`. Task **#232**, epic
`pilot-rework`. Every `file:line` citation below was produced by a `grep -n`,
`sed -n` or `cat -n` run in the session that wrote this document. The session
ran read-only: no `git` mutation, no `sqlite3` against `.selftracked/db.sqlite`,
no tracker write, and no file written other than this one.

This document is **not** an amendment. It fixes the design an amendment for
#232 would state, so that the proposal can be written against a settled
shape rather than re-deciding it.

## 1. Origin

`selftracked show 232` reports the task as `NEEDS-TRIAGE`, homed to epic
`pilot-rework`, titled "`verify` is insensitive to install completeness —
install-class rules are all advisory", with the note recording that the
options fork was **DISSOLVED** to shape **gamma/A**: an additive
`verify --install` detection mode in which install-class checks are
violations (exit 1), plain `verify` otherwise unchanged **except** that a
recorded `adopt.*` choice contradicted on disk becomes a violation. The note
names what is still owed — "rule ids, `adopt.*` key names, report format" —
and that the change travels the amendment flow because the verb flag set is
closed.

Three findings from the two researches that produced the dissolution are
load-bearing here and are not re-argued:

- The advisory/red split is coded, not inferred:
  `internal/verify/verify.go:35` holds
  `advisoryRules = map[string]bool{"R10": true, "R11": true, "R13": true,
  "R15": true, "R16": true}`, and `Report.route`
  (`internal/verify/verify.go:45`) files every finding by that map.
- **R10 is not an install-class rule** — its two triggers are epic
  workability and idleness (`docs/v0-spec.md:2758`); the task note's
  original grouping of R10 with R11 is unsupported
  (`docs/research/2026-09-03-install-gate-and-hook-delivery-options.md:37-49`).
- **Nothing checks the session-start delivery at all.** R11's row
  (`docs/v0-spec.md:2759`) is about `core.hooksPath` and the two git hooks
  and never mentions `.claude/settings.json`; the code confirms it
  (`internal/verify/r11.go:67`, `hookFinding` at `:93`, `effectiveHooksDir`
  at `:179`). So the gap is not only "an existing check is advisory" but
  "one half of hook activation has no check of any severity".

Neither accepted ADR touches `verify`, hooks, or install completeness:
`ls docs/decisions/` returns
`0001-hostile-clone-filesystem-containment-is-out-of-scope.md`,
`0002-the-governance-apparatus-is-the-method-not-the-product.md`, a README
and a template. **This design contradicts no accepted ADR.**

## 2. Existing conventions the design must fit

| Convention | Where it is stated | What it forces here |
|---|---|---|
| Rule ids are `R<n>`, one namespace, §7's Stage-1 table | `docs/v0-spec.md:2747-2764`; highest id in use is **R17** (`docs/v0-spec.md:2764`), and `grep -c 'R18' docs/v0-spec.md` returns **0** | New rules take **R18** and **R19**; no second id namespace |
| Severity is declared in one literal and cross-checked | `internal/verify/verify.go:35`; `TestRuleFixtureCoverage` (`internal/verify/verify_test.go:1348`) and `TestDeclaredAdvisoryParserSeesTheLiteral` (`internal/verify/declared_rules_test.go:216`) | A partition-dependent severity must be expressed in that literal's shape, not hand-written per call site |
| Exit codes: `0` success · `1` refusal · `2` environment | `docs/v0-spec.md:2316-2318` | Install violations exit **1**, through the existing `CodedError{Code:"verify", Status:1}` (`internal/verify/verb.go:64-69`) |
| A verb-body refusal exits 1 whatever `code` token it carries; only dispatcher-owned argv guards exit 2 | `docs/v0-spec.md:2320-2331`, `:2354-2356` | `--fast --install` together is a **verb-body** refusal: exit **1**, code `usage` |
| The verb catalog fixes each verb's flags; `verify` is `verify [--quiet] [--fast]` | `docs/v0-spec.md:2587`; the closed-set decision at `docs/v0-spec.md:1556-1557` and D11 at `:1722-1725` | Adding `--install` **is** the spec deviation; it is why an amendment is required, and §6.2's row at `:2587` is the line it edits |
| `--json` is honoured on success and mirrors the text output | `docs/v0-spec.md:2292-2306` | The JSON document gains the same fields the text report gains, empty collections as `[]` |
| Meta keys are flat `snake_case`; the settable list is closed | `docs/v0-spec.md:1863-1877`, `:2583`; `configKeys` at `internal/verb/dict.go:649-656`; `configLS`'s three-key `SELECT` at `internal/verb/dict.go:684-686` | Key segments stay `snake_case`; a new settable key extends both the map and that `SELECT` |
| **New `meta` keys arrive only with a schema version** | `docs/v0-spec.md:3935-3936`; `load` refuses any key outside the closed schema-v1 set, `docs/v0-spec.md:3061-3066` | The `adopt.*` set makes this **schema v2** — see §9 |
| `config set` cannot create a row (blind `UPDATE`, rows-affected guard) | `internal/verb/dict.go:735-741` | `init` must **seed** every `adopt.*` key, exactly as it seeds the three configuration defaults (`docs/v0-spec.md:3257-3262`; `seedRows` at `internal/schema/schema.go:162-168`, `const Version = 1` at `:28`) |
| The spec has no name for per-clone vs per-repository facts | `grep -c 'machine-local\|machine local' docs/v0-spec.md` → **0** | This design introduces the distinction explicitly and states it once |

## 3. Install-class checks

Two new rules, plus one partition-dependent severity on R11. The set is kept
this small deliberately: **the vocabulary of what a complete install is lives
in the `adopt.*` key set, not in one rule per install element**, so a later
adoption stage adds a key and a predicate and no new rule id.

| Id | What it checks | Evidence read | Severity |
|---|---|---|---|
| **R18** | A recorded **per-repository** `adopt.*` choice is contradicted by the working tree | the `meta` row, plus the one file the value names (§4's table) | **Red** in full `verify` and in `--install`; not in `--fast` (filesystem-bound, `docs/v0-spec.md:2704-2706`) |
| **R19** | The adoption record is **incomplete**: a key of the closed `adopt.*` set holds the empty seed value | the `meta` rows alone | Red **in `--install` only**; not run in full `verify`, not in `--fast` |
| **R11** | unchanged predicate (`docs/v0-spec.md:2759`) | unchanged | Advisory in full `verify` (unchanged); **red in `--install`**; silent in either partition when `adopt.hooks_mode = none` |

Violation texts, in the existing message shape (a sentence naming the state
and its repair, per R16's convention at `docs/v0-spec.md:2763`):

- R18 — `adopt.instruction_host records "claude_md" but CLAUDE.md carries no
  selftracked section; re-run the instructions stage or record the host you
  actually use (config set adopt.instruction_host …)`
- R18 — `adopt.sql_denial records "settings" but .claude/settings.json has no
  "Bash(sqlite3:*)" entry under permissions.deny`
- R19 — `adopt.hooks_mode carries no recorded choice; the git-hooks stage
  never ran or its choice was never recorded`
- R11 under `--install` — the existing per-hook wording is reused verbatim
  (`internal/verify/r11.go:97`, `:109`, `:129`), so the two
  partitions cannot drift into two descriptions of one condition.

**Why R11's severity is partition-dependent and no other rule's is.** R11's
detection is documented as best-effort with a stated false-negative gap
(`docs/v0-spec.md:2794-2798`), which is exactly why it must not fail an
ordinary run — but `--install` is the partition whose entire question R11
answers, and it is asked deliberately, by a caller who wants the verdict. The
same reasoning does not extend to any other advisory: R10, R13, R15 and R16
are about tracker content, not about the installation.

**Why R18 does not break the guide's documented sequence.** The guide runs
`selftracked verify` and expects 0 violations *before* the hooks are chained
(`docs/migration-guide.md:262`, §7 at `:298-311`). R18 fires only when a row
records a choice that disk contradicts; a repository that never ran the
adoption stages carries the empty seed in every key, so R18 is silent by
construction. It is also silent on every tracker in existence today, the keys
not existing yet.

## 4. The `adopt.*` keys

Key spelling: `adopt.<segment>`, the segment in the existing flat
`snake_case` (`docs/v0-spec.md:1866-1869`). The dot is a **namespace
separator introduced by this design**, and it is introduced rather than
avoided because the adoption record is a second closed set with a different
writer and a different reader: without the prefix, `config ls`'s output
(`internal/verb/dict.go:684-686`) would present adoption facts and tuning
knobs as one undifferentiated list.

One key per stage product that leaves **no other record**. Stage 4 (layout)
takes no key: the path dictionary is its own record and R2 already checks it
(`docs/v0-spec.md:2750`).

| Key | Closed value vocabulary | Written by | Read by |
|---|---|---|---|
| `adopt.binary_channel` | `go_install` · `release_download` · `plugin_carried` · `path_incumbent` | stage 2 (proposal `:238-239`) | R19 only — **no disk predicate**, see below |
| `adopt.gitignore` | `merged` · `declined` | stage 3 (proposal `:240-242`) | R18 (`merged` ⇒ the tracked `.gitignore` must contain the template's anchored entries, `internal/scaffold/templates/gitignore:4-7,15-18`), R19 |
| `adopt.instruction_host` | `claude_md` · `agents_md` · `claude_rule` · `plugin_only` | stage 5 (proposal `:245-248`) | R18 (each of the first three names one file that must exist and carry the section), R19 |
| `adopt.sql_denial` | `settings` · `declined` | stage 6 (proposal `:249-251`) | R18 (`settings` ⇒ `.claude/settings.json` parses and its `permissions.deny` array holds `Bash(sqlite3:*)`, `internal/scaffold/templates/claude_settings.json:2-6`), R19 |
| `adopt.session_delivery` | `plugin` · `settings_hook` · `none` | stage 6 (proposal `:252`) | R18 (`settings_hook` ⇒ that file's `hooks.SessionStart` member exists, `internal/scaffold/templates/claude_settings.json:7-17`), R19 |
| `adopt.hooks_mode` | `hooks_path` · `chained` · `none` | stage 7 (proposal `:253-255`) | **R11** (the value selects which of R11's two clauses is the expected one; `none` silences it), R19 |

The empty string `""` is the **seed** value written by `init` and means "no
choice recorded"; it is R19's whole subject. It is not settable through
`config set` — the domain of each key excludes it — which mirrors
`epics.close_sweep`'s empty exemption (`docs/v0-spec.md:2764`): a value the
machinery writes and no verb can.

Two honest limits, stated rather than papered over:

- **`adopt.binary_channel` has no disk predicate.** How a binary was
  obtained leaves no trace independent of the record; `exec.LookPath` from
  inside the running binary is tautological. The key exists so the record is
  complete and the report can print it, and R18 never fires on it.
- **`adopt.hooks_mode` is per-clone.** Its evidence is `core.hooksPath` and
  the files at the effective hook location — true on one machine, false on
  the next clone of the same repository. Making it R18's subject would put a
  **machine-dependent red into full `verify`** and into every colleague's
  fresh checkout. It is therefore excluded from R18 by construction: R18's
  scope is per-repository evidence only, and the per-clone half is R11's,
  advisory in full `verify` and red only in `--install`. This is the
  distinction the spec has never named (§2's last row); the amendment names
  it once, in §7, and both rules cite it.

## 5. `verify --install`: report format and exit codes

`--install` is a **partition selector**, exactly as `--fast` is: it selects a
rule subset, it is not "the full run plus extras". It runs Stage 0 with
`quick_check` (a corrupt container makes every `meta` read untrustworthy, and
the cheap pragma is the one `--fast` already uses,
`internal/verify/verify.go:93-99`) and, of Stage 1, **only** R11, R18 and
R19. It runs no data rule, so `verify --install` green is never a claim about
tracker integrity, and the summary line says which partition ran.

`--fast --install` together is refused: exit **1**, code `usage`, message
naming the two partitions (`docs/v0-spec.md:2354-2356`). `--quiet` composes
with `--install` unchanged — stdout stays byte-empty and the exit code is the
whole answer (`internal/verify/verb.go:74-81`).

One run serves both uses the plugin proposal names for it — "the same read
serves as the detection before the stages and as the gate after them"
(`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:225-228`) —
which is why this partition prints a line for what it **found**, not only for
what failed. **Exactly one line per `adopt.*` key**, in the §4 table's order,
carrying the strongest verdict that applies — `FAIL R19` when the key is
unrecorded, else `FAIL R18` when disk contradicts it, else `skip` when the
recorded value has no disk predicate (a declared absence, or a per-clone
claim this partition cannot see), else `ok` — followed by R11's own per-hook
lines, R11 being per-hook rather than per-key.

Worked example — a repository whose instructions stage was run and later
undone, whose hooks were never chained, and which declined the ignore merge:

```
skip R18 adopt.binary_channel: recorded "go_install"; no on-disk evidence exists for this choice
skip R18 adopt.gitignore: recorded "declined"
FAIL R18: adopt.instruction_host records "claude_md" but CLAUDE.md carries no selftracked section; re-run the instructions stage or record the host you actually use (config set adopt.instruction_host ...)
ok   R18 adopt.sql_denial: "Bash(sqlite3:*)" present under permissions.deny in .claude/settings.json
skip R18 adopt.session_delivery: recorded "plugin"; delivery is per-machine, no repository evidence
FAIL R19: adopt.hooks_mode carries no recorded choice; the git-hooks stage never ran or its choice was never recorded
FAIL R11: pre-commit hook does not chain .selftracked/hooks/pre-commit (gate inactive on this machine)
FAIL R11: post-commit hook does not chain .selftracked/hooks/post-commit (gate inactive on this machine)
verify --install: 4 violation(s), 1 ok, 3 skipped
```

Exit code `1` here, through the existing refusal path
(`internal/verify/verb.go:64-69`). A run with no `FAIL` line exits `0`; an
undeterminable environment — `base` in no git repository, which R11 already
raises as an error rather than a finding (`internal/verify/r11.go:227`
comment) — exits `2`, unchanged.

The `--json` document gains `"install": bool` beside the existing `"fast"`
(`internal/verify/verb.go:168-176`) and an `"ok"` array of
`{rule, element, detail}` objects alongside `red` and `advisory`, empty as
`[]` per `docs/v0-spec.md:2305-2306`. `mode()`
(`internal/verify/verb.go:142-147`) becomes three-valued: `full`, `--fast`,
`--install`.

## 6. Plain `verify`: contradiction promotion

Plain `verify` gains exactly one thing — **R18, red**. Its findings appear in
the existing `FAIL R18: …` shape and count into the existing summary line
(`internal/verify/verb.go:149-157`). Nothing else about plain `verify`
changes: R11 stays advisory, no advisory is promoted, no rule leaves or joins
`--fast`, and the `--fast --quiet` pre-commit path is untouched (R18 is
filesystem-bound and stays out of the fast partition, so no commit can newly
fail).

Worked example — an adopter whose settings file was replaced during an
unrelated refactor:

```
FAIL R18: adopt.sql_denial records "settings" but .claude/settings.json has no "Bash(sqlite3:*)" entry under permissions.deny
warn R13: OPEN task #15 has no home link
verify full: 1 violation(s), 1 advisory
```

Exit 1. The promotion is safe as a red precisely because its premise is a
row the repository itself wrote: `verify` is not asserting that an
installation *should* exist, only that a recorded claim is false. A tracker
with no recorded choice makes no claim and stays green.

## 7. Interaction with the plugin proposal's stage 8, and with today's scaffold

Stage 8 of the plugin proposal
(`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:256-260`)
requires that every choice from stages 2–7 be recorded "as a `meta` row
through `config`" and that "`strk verify` reports the install partition
green". §4's six keys are that closed key set — which the proposal
explicitly leaves to the implementing story (`:264-266`: "The install rules
of `verify` and the `meta` keys are the implementing story's to fix") — and
§5's partition is that green. Stage 1 ("Detect", `:233-237`) is the same
command run before the stages, which is what the `ok`/`skip` lines are for.
The proposal's own statement that #232 is "depended upon, not decided"
(`:486-493`) is honoured: nothing here changes the proposal, and the
proposal fixes nothing this design must work around.

Against **today's** pre-plugin scaffold, the outcome is stated and accepted:
`init` writes `PROMPT.md`, `AGENTS.md`, the `.claude/` rule and skill and
`.claude/settings.json` (`internal/scaffold/scaffold.go:68-80`) and prints
either the `core.hooksPath` takeover or the chaining recipe
(`docs/v0-spec.md:3385-3399`), but it cannot know whether the operator
followed the recipe. So `init` seeds all six keys **empty**, and
`verify --install` on a repository installed the old way reports six
unrecorded choices and exits 1. That is true, not a false alarm: no staged
adoption ran there. It costs nothing, because `--install` is opt-in and no
gate calls it — the pre-commit hook runs `verify --fast --quiet`
(`docs/v0-spec.md:2711-2713`; the script itself at `:3449`) and §16's CI step
is `init && verify` (`docs/v0-spec.md:4207`), plain. This repository's
`make gates` is likewise unaffected.

## 8. Discarded alternatives

| Discarded | Why |
|---|---|
| A second id namespace (`I1…I5`) for install checks | §7's Stage-1 table is the single rule list; `TestRuleFixtureCoverage` (`internal/verify/verify_test.go:1348`) and the advisory-literal walker (`internal/verify/declared_rules_test.go:216`) both key on it, and `advisoryRuleNames` already documents that a non-`R<n>` name sorts by a defined-but-worse rule (`internal/verify/verb.go:98-100`). One namespace is the more general contract |
| One rule id per install element (R18…R23) | It hard-codes today's element list into §7, so every future adoption stage costs a rule id and a fixture. Keying the checks off the closed `adopt.*` set puts the element list in one table a stage extends |
| `--install` as a superset of full `verify` | Green becomes ambiguous — integrity or installation? — and it breaks the symmetry with `--fast`, the only partition precedent the spec has |
| Promoting R11 unconditionally to red (the epic research's option B) | It fails full `verify` on every fresh clone before activation, breaking the guide's own §6/§7 sequence (`docs/migration-guide.md:262`, `:298-311`), and it hardens a rule whose own spec text names its false-negative ceiling (`docs/v0-spec.md:2794-2798`) |
| `init --check`, or a new `doctor` verb (option C) | The check belongs to the verb that already owns "what is true about this repository"; a second entry point would make `verify` green and `doctor` red two answers to one question |
| Guide-only DoD clause (option D) | Its enforcement ceiling is a document's existence, as §9 of the guide already concedes (`docs/migration-guide.md:419-421`). Kept as a compatible **addition** (§9), not as a substitute |
| Flat keys (`adopt_binary_channel`) | Indistinguishable from a configuration knob in `config ls` output, though the two sets have different writers, readers and value domains |
| Making `adopt.hooks_mode` an R18 subject | §4's per-clone argument: it would put a machine-dependent red into full `verify` and into every colleague's fresh checkout |
| Widening schema v1's closed `meta` key set instead of bumping to v2 | An older binary meeting a v1-header dump carrying `adopt.*` keys hard-refuses with an unknown-key message (`docs/v0-spec.md:3061-3066`), whereas a v2 header produces the forward-only "upgrade selftracked" refusal (`docs/v0-spec.md:3126-3131`) — the version number exists to make exactly that difference |

**No fork is left open.** Every choice above is settled by an existing
convention, an existing rule's own text, or the standing
prefer-the-general-contract principle; none is a value or priority
trade-off for the owner.

## 9. What the amendment must touch

**Spec** (`docs/v0-spec.md`, revision 3.130 at `:13`):

- `:2587` — the `verify` catalog row becomes
  `verify [--quiet] [--fast] [--install]`.
- `:2316-2331`, `:2354-2356` — a sentence placing the `--fast --install`
  combination refusal in the verb-body class (exit 1, code `usage`).
- `:2694-2744` — §7's partition prose gains the `--install` partition
  alongside `--fast`, naming its rule subset (Stage 0 `quick_check`; R11,
  R18, R19) and stating that a green `--install` is not an integrity claim.
- `:2747-2764` — the Stage-1 table gains **R18** and **R19** rows; **R11's
  row** gains its partition-dependent severity and the
  `adopt.hooks_mode = none` silence; the per-repository / per-clone
  distinction is defined once here and cited by both.
- `:2766-2800` — the red-fixture obligation extends to R18 and R19 ("every
  rule ships with a red fixture").
- `:1863-1877` and `:2583` — the `meta` comment and the `config` catalog row
  gain the six `adopt.*` keys, their closed value vocabularies, and the
  empty-seed exemption.
- `:3061-3066` and `:3935-3936` — the closed schema-set list and the
  "new keys only with a schema version" sentence: **the amendment is a
  schema-version change to v2**, with §8.6's transform chain
  (`:3115-3160`) adding the six rows.
- `:3257-3262` — `init`'s seeding sentence gains the `adopt.*` keys at their
  empty seed.
- `:4216` — §16's "from schema version 2 on, the golden old-dump migration
  corpus" obligation **activates** with this amendment; it is the largest
  single cost the design carries.

**Test design** (`docs/v0-test-design.md`, revision 77 at `:3`): new rows
under `TC-HOOKS` (last id `TC-HOOKS-57` at `:3343`, count 57 at `:4520`) for
R11's partition-dependent severity and the `hooks_mode = none` silence; under
`TC-META` (last id `TC-META-55` at `:2814`, count 55 at `:4525`) for the six
keys, their domains and the empty seed; and a red fixture per new rule, one
row per `adopt.*` predicate. §13's counts are recomputed by
`scripts/check-test-design.py`, never by hand.

**Guide** (`docs/migration-guide.md`): §7's install block (`:298-311`) gains
`selftracked verify --install` **after** the chaining step, and §9's DoD
(`:408-425`, whose one executable clause is the existence check at
`:419-421`) gains it as a runnable criterion — the one thing option D was
right about, kept as an addition rather than a substitute.

**Code**: `internal/verify/verb.go` (flag, mode, emitters, JSON document),
`internal/verify/verify.go` (`Run`'s signature, the severity literal at `:35`
and `route` at `:45`, `stage1`'s partition at `:135`), a new
`internal/verify/r18.go`/`r19.go`, `internal/verify/r11.go` (severity comes
from the caller; predicate untouched), `internal/verb/dict.go` (`configKeys`
at `:649`, `configLS`'s `SELECT` at `:684-686`),
`internal/configdomain/configdomain.go` (one closed-vocabulary predicate per
key), `internal/schema/schema.go` (`Version` at `:28`, `seedRows` at
`:162-168`), `internal/migrate` (the v1→v2 transform), and
`internal/load/meta.go:22-37,54` (the closed key set and per-key domain the
load door validates against).

## Verification commands

```sh
selftracked show 232 ; selftracked config ls ; ls docs/decisions/
date -u ; git rev-parse HEAD
grep -c 'R18' docs/v0-spec.md                             # → 0
grep -c 'machine-local\|machine local' docs/v0-spec.md    # → 0
grep -n '^| `verify`' docs/v0-spec.md                     # → 2587
grep -n '^- Exit codes' docs/v0-spec.md                   # → 2316
grep -n 'empty collections as empty arrays' docs/v0-spec.md   # → 2305
grep -n 'Every rule ships with a red fixture' docs/v0-spec.md # → 2766
grep -n 'usage-names-a-code-not-an-exit-class' docs/v0-spec.md
sed -n '2289,2500p;2694,2802p' docs/v0-spec.md            # §6.1 and §7 in full
sed -n '1860,1885p;3050,3070p;3115,3160p;3925,3945p' docs/v0-spec.md
sed -n '3250,3270p;3378,3410p' docs/v0-spec.md
grep -n 'advisoryRules = map\|func (r \*Report) route\|func Run(ctx\|func stage0\|func stage1' internal/verify/verify.go
grep -n 'Usage: "verify\|fs.BoolVar\|Status:  1\|func mode\|func emitText\|func emitJSON\|func emitQuietAdvisory' internal/verify/verb.go
grep -n 'ruleR11 =\|func r11\|func hookFinding\|func effectiveHooksDir' internal/verify/r11.go
grep -n 'hook is missing from the effective\|does not chain .selftracked/hooks\|is not executable, so git will not run it' internal/verify/r11.go
grep -n 'func r2\|func r3\|func r5\|func r13' internal/verify/rules_fs.go
grep -n 'configKeys = map\|func configLS\|SELECT key, value FROM meta\|func configSet\|the instance carries no %s row' internal/verb/dict.go
grep -n 'Version =\|var seedRows' internal/schema/schema.go
grep -rn 'production_globs' internal/load/meta.go
cat -n internal/scaffold/templates/claude_settings.json internal/scaffold/templates/gitignore
sed -n '60,100p;330,400p' internal/scaffold/scaffold.go
sed -n '200,280p;420,500p' openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md
grep -n '^> [1-8]\. \*\*\|Determinism is asked of the\|The install rules of\|depended upon, not decided' openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md
sed -n '258,270p;298,315p;408,425p' docs/migration-guide.md
grep -n 'TC-HOOKS-5[0-9]\|TC-SCAF-5[0-9]\|TC-META-5[0-9]' docs/v0-test-design.md
sed -n '4515,4526p' docs/v0-test-design.md
grep -n 'func Test' internal/verify/declared_rules_test.go
grep -rn 'func TestRuleFixtureCoverage' internal/
```
