<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Findings: a `verify` install partition for #232 (input, not a decision)

Date: 2026-09-03T10:28:18Z (UTC). Read-only research; no tracker writes.
Input to epic pilot-rework's task for #232 — presents options, does not
choose one.

## 1. Today's install-class checks

`internal/verify/verify.go:5-6` states the split explicitly: rules are
**red** (R1-R9, R12, R17 — a violation fails the run) or **advisory**
(R10, R11, R13, R15, R16 — reported, exit unaffected), and the advisory
set is coded as `advisoryRules` at `internal/verify/verify.go:35`
(`map[string]bool{"R10": true, "R11": true, "R13": true, "R15": true,
"R16": true}`).

Filesystem/git-bound rules (skipped by `--fast`, per
`docs/v0-spec.md:2699-2702` and `internal/verify/verify.go:5-7`): **R2, R3,
R5, R11, R13** (R1 also skipped, for a different reason — serialization
cost, not FS/git). Of these, only **R11** and **R13** are advisory; **R2,
R3, R5 are red/violation rules**, just not run in `--fast`.

| Rule | Spec text (line) | Impl | Advisory/Red | Fast? |
|---|---|---|---|---|
| R2 | path-dictionary root must exist, resolved against repo root (`docs/v0-spec.md:57`) | `internal/verify/rules_fs.go:171` (`func r2`) | Red | No |
| R3 | every non-archived artifact of a non-ephemeral class resolves (`docs/v0-spec.md:58`) | `internal/verify/rules_fs.go:218` (`func r3`) | Red | No |
| R5 | non-`legacy:` commits resolve **and** are reachable from a ref/HEAD (`docs/v0-spec.md:60`) | `internal/verify/rules_fs.go:288` (`func r5`) | Red | No |
| R11 | per-machine gate-inactive warning: effective hook location is `.selftracked/hooks` or chains to it, both hooks, executable-bit checked (`docs/v0-spec.md:66`) | `internal/verify/r11.go:67` (`func r11`) | Advisory | No |
| R13 | OPEN tasks with no live `home` link (`docs/v0-spec.md:68`) | `internal/verify/rules_fs.go:579` (`func r13`) | Advisory | No |

`verify`'s only install-adjacent rule today is **R11** — hook activation —
and it is advisory only. No rule today reads `.claude/settings.json`,
`.gitignore`, the binary channel, or any of the plugin-era adopt.* choices;
`internal/scaffold/scaffold.go` (the writer) has no `verify`-side reader
counterpart for most of what it writes.

Output for the three scenarios (derived from the code, not run against
constructed fixtures — **UNVERIFIED against a live fresh-clone/no-hooks
repro**, since the task authorization did not extend to constructing
throwaway repos):
- **Fresh clone, no DB**: `verify` (`internal/verify/verify.go:59`, `Run`)
  opens the tracker; a missing DB is `load`/`init` territory, not
  `verify`'s subject — an install-class *rule* does not fire, this is an
  operational precondition failure instead.
- **DB present, hooks unactivated**: R11 fires — advisory line naming the
  unchained hook(s); exit stays 0 if nothing else is red.
- **Settings hook missing**: no rule reads `.claude/settings.json` at all
  today — silent, not even advisory.

Actual current output in THIS repo (`bin/selftracked verify`, full mode,
exit 0):
```
warn R13: OPEN task #15 has no home link
warn R13: OPEN task #61 has no home link
...
verify full: 0 violation(s), 17 advisory
```
(17 advisory lines, all R13 in this run — R11 did not fire, meaning hooks
are active in this checkout; ran `bin/selftracked verify` directly.)

## 2. Plugin-era install elements — what a rule could check, and how deterministic

| Element | On-disk/git evidence | Determinism |
|---|---|---|
| Binary channel + version | No filesystem trace of *how* `strk`/`selftracked` was installed exists independent of a recorded choice; `exec.LookPath` inside the running binary is tautological (the binary that runs `verify` is by definition present and on some PATH at invocation time). What's checkable: the **recorded** channel (`adopt.binary_channel` in `meta`) against the running binary's own reported version (`internal/version`) — a mismatch (recorded channel says pinned vX.Y.Z, running binary reports vX.Y.W) is deterministic; whether the *channel itself* is still true (still on PATH via that exact channel) is not verifiable post hoc without re-running the installer's own detection. |
| `.selftracked/` completeness | `db.sqlite`, `dump.sql`, `hooks/pre-commit`, `hooks/post-commit` (`internal/scaffold/scaffold.go:153-154` for the hook file table) all have fixed, known relative paths — file-existence checks are fully deterministic. A future journal dir would be the same shape. |
| `core.hooksPath` == `.selftracked/hooks`, or chaining | Exactly R11's existing predicate (`internal/verify/r11.go:67`, `effectiveHooksDir` at `:179`) — already deterministic and already best-effort textual detection for the chaining case (`docs/v0-spec.md:66`, "best-effort textual detection"). Husky/lefthook/pre-commit config file presence (`.husky/`, `lefthook.yml`, `.pre-commit-config.yaml`) is a simple stat; chaining *content* inside them is a string search — same best-effort class as R11's existing wrapper detection. |
| `.gitignore` section present | `internal/scaffold/scaffold.go:379-386` (`mergeGitignore`) writes a known block from `templates/gitignore`; checking for that block's marker lines in the tracked `.gitignore` is a deterministic string-containment test. |
| `permissions.deny` contains `Bash(sqlite3:*)` in `.claude/settings.json` | JSON parse + array-membership check — deterministic, same shape as `settingsRecipe()`'s own detect-and-advise logic (`internal/scaffold/scaffold.go:341-378`), which already knows how to parse this file's `hooks` member; extending to `permissions.deny` is the same pattern. |
| Instruction host present per recorded choice | Given `adopt.instruction_host` names which host was chosen (root `CLAUDE.md`, `AGENTS.md`, `.claude/rules/…`), checking that file for a known marker line is deterministic **once the choice is recorded** — with no recorded choice there is nothing to check against (ambiguous: four+ possible hosts, no default). |
| Recorded choices present in meta at all | A `SELECT key FROM meta WHERE key LIKE 'adopt.%'` — deterministic; absence just means "adoption stages never ran (or ran pre-#232)", not itself a fault. |
| Old-scaffold residue (pre-plugin `PROMPT.md`/`AGENTS.md`/`.claude/rules/selftracked.md`/`.claude/skills/selftracked`) | File-existence checks against the pre-plugin scaffold's known path list (`internal/scaffold/scaffold.go:69-79`'s `staticFiles` table names the exact pre-plugin targets) — deterministic detection of a cutover-incomplete repo, but "residue" vs. "intentionally kept" is a judgment call the rule cannot make alone. |

## 3. Options for the partition's semantics

**(alpha) All install checks advisory forever (status quo shape, extended).**
R11's text stands unchanged; new checks join the advisory set the same
way. Pre-commit hook (`internal/scaffold/templates/hooks/pre-commit:9`,
`selftracked verify --fast --quiet; rc=$?`, exit-1 only on `rc=1` i.e. a
**red** finding) never sees these — advisories never enter `--fast`'s exit
path regardless, so this option changes nothing about the hook's risk
profile. CI: unaffected unless CI is later taught to fail on advisories
separately (no such proposal found in `openspec/changes/` — grep for
`ci-runs-the-gate-not-a-copy-of-it` returned exactly one match,
`openspec/changes/ci-runs-the-gate-not-a-copy-of-it/proposal.md`, whose own
text states explicitly (lines ~40-43): **"No `verify` rule moves partition
and no rule's predicate, message or severity changes"** — that amendment
is scoped to CI invoking `make gates` instead of re-typing steps, and
explicitly disclaims touching `verify`'s rule set). Deterministic-dump: no
new meta writes required by this option, so no dump impact.

**(beta) Violations only when a recorded choice contradicts disk; advisory
when no choice is recorded.** E.g. `adopt.hooks_mode=hooksPath` recorded
but `core.hooksPath` unset/wrong -> red; no `adopt.hooks_mode` at all ->
advisory (today's R11 behavior, unchanged). This needs `adopt.*` meta rows
to exist as the contradiction's other operand — meaning **recording a
choice changes what `verify` can say**, and because meta rows are in the
dump (`internal/dump/serialize.go:44`, `meta` dumped ordered by key, all
keys except `active_verb` excluded per `internal/dump/serialize.go:34`),
recording `adopt.binary_channel` etc. changes `dump.sql` — a deliberate,
visible, committed fact about how this repo chose to adopt, not a
side-effect. Whether that's acceptable is exactly the determinism question
in §4 below: per-repository choices (settings, gitignore, instruction
host) are fine to dump; per-clone facts (hooksPath) are not equally so if
recorded as if they were repo-wide. Pre-commit hook: a promoted
contradiction is a **red** finding, which under `--fast --quiet`'s current
wiring (`docs/v0-spec.md:2699-2704`, amendment `r10-sees-the-window-it-
was-meant-to-watch` describing `--quiet`'s advisory-suppression behavior)
would need these promoted checks to run inside `--fast` to matter at the
commit boundary — today's fast set is pure-SQL only (R4, R6-R10, R12, R15,
R17); R11-shaped checks are filesystem/git-bound and explicitly excluded
from `--fast` for cost/environment reasons (`docs/v0-spec.md:2699-2702`).
So (beta) either leaves the promoted violation OUT of `--fast` (never blocks
a commit, only full `verify`) or requires moving FS/git work into the fast
path — a bigger change than #232 as scoped.

**(gamma) A dedicated `verify --install` partition** printing a
present/missing/unknown checklist, always exit 0 for detection; full
`verify` turns contradictions into violations. This is architecturally the
cleanest fit to the existing `Run(ctx, dir, fast bool)` shape
(`internal/verify/verify.go:59`) — a third boolean/mode joins `fast`,
producing a `Report` with a new field. It keeps R11's *existing* text and
behavior completely untouched (R11 stays advisory in ordinary `verify`);
the new partition is additive, not a reclassification. It naturally
satisfies 2026-09-03-plugin-install-stages-and-rulings.md's stage 7 ("`strk verify` with
install-class rules promoted from advisory to reported (#232)" —
`docs/research/2026-09-03-plugin-install-stages-and-rulings.md`, Stage 7
section), and matches its stated split: "as detection ('what is present /
missing') and as the closing gate." Pre-commit hook: unaffected (it never
calls `--install`). CI: could add a `verify --install` step later without
touching the existing `make gates` invocation the `ci-runs-the-gate-not-a-
copy-of-it` amendment established. Deterministic-dump: no forced meta
writes — detection reads disk/git directly for the elements that don't
need a recorded choice, and reads `adopt.*` meta only where one exists.

## 4. Machine-locality

Per-clone (cannot be a dump-recorded fact — true only on the machine
`verify` runs on): `core.hooksPath` / hook-manager chaining (R11's
existing subject), the binary's presence/version on this machine's PATH.
Per-repository (same on every clone, safe to record in meta/dump):
`.claude/settings.json` contents, `.gitignore` section, instruction-host
file contents, `adopt.*` recorded choices themselves (what was decided,
not what is true on this machine right now).

`docs/v0-spec.md` contains **no occurrence of "machine-local"** (grepped
`machine-local\|machine local` — zero hits) — the spec has no named
category for this distinction today; R11's own prose calls it a
"per-machine gate inactive warning" (`docs/v0-spec.md:66`) without
generalizing the concept. Task #231 (`bin/selftracked show 231`) is the
existing tracker record of exactly this gap: "core.hooksPath activation is
machine-local and documented in no committed file... nothing committed by
the scaffold tells the next machine to re-activate (verify's R11 advisory
fires only when someone runs verify)." #231 and #232 both point at the
same underlying absence: the spec has never named "per-clone / machine-
local" as a category distinct from "per-repository," so a new install
partition either introduces that vocabulary formally (amendment-worthy) or
keeps re-deriving it ad hoc per rule the way R11 already does.

## 5. Note for #232 (generic, <=10 lines)

- Today's only install-class rule (hook activation) is advisory and
  filesystem/git-bound, outside `--fast`; nothing else in `verify` reads
  install state at all.
- A new install partition can be additive (a `verify --install` detection
  mode) rather than reclassifying existing advisories — keeps the
  pre-commit hook and CI gate untouched.
- Promoting any install check to a commit-blocking violation requires
  either accepting it only in full `verify` (never `--fast`) or extending
  the fast partition's FS/git-access boundary, which is a bigger change.
- Recording adoption choices in `meta` puts them in the tracked dump by
  existing mechanism — fine for per-repository choices, not sound for
  per-clone facts (hook activation, binary presence), which the spec has
  no named category for yet (see #231).
- Distinguish "present/missing/unknown" (detection) from "contradicts a
  recorded choice" (violation) — only the second is safe to ever fail a
  gate on.
