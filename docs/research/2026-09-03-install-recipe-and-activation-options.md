# Install recipe and activation options (#230, #231) — options and decision

Date: 2026-09-03 (`date -u`). Repository HEAD at writing: `c042a40392c4`.
Tasks **#230, #231**; target story `pilot-rework` S4. Every `file:line`
citation below was produced by a `grep -n`/`Read` run in this session; every
number comes from a command run in this session. This session ran read-only:
no `git` mutation, no `sqlite3` against `.selftracked/db.sqlite`, no file
written other than this one.

## 1. #230 — the printed settings recipe covers only `SessionStart`, never `permissions.deny`

### 1.1 What is observed

The embedded template `internal/scaffold/templates/claude_settings.json:1-16`
carries two top-level members:

```json
{
  "permissions": { "deny": ["Bash(sqlite3:*)"] },
  "hooks": { "SessionStart": [ ... ] }
}
```

`writeStatic` (`internal/scaffold/scaffold.go:301-318`) installs this file
verbatim on a fresh `init` (target `.claude/settings.json`, constant
`settingsTarget` at `:43`) and, when the target already exists, skips it and
records it in `preserved` (`:305-307`) — it never merges.
`preservedNotice` (`:325-331`) then appends `settingsRecipe()` when
`.claude/settings.json` is among the preserved paths. `settingsRecipe`
(`:341-376`) reads the **same embedded template**, decodes it into
`struct{ Hooks map[string]json.RawMessage }` (`:355-357`, no `Permissions`
field at all), extracts only `doc.Hooks["SessionStart"]` (`:365-368`), and
prints that one member, with an explicit comment (`:361-364`) that a literal
top-level `"hooks"` paste would be resolved by "most JSON tooling in favour
of the last occurrence, silently discarding the hooks the adopter already
had" — the reasoning that motivated printing the member, not the object. No
code path anywhere in `settingsRecipe` reads `doc.Permissions` or prints
anything about `deny`.

### 1.2 The two sentences that assert the deny entry unconditionally

Both are unconditional, and both predate this gap:

- Scaffold source, `internal/scaffold/templates/PROMPT.md:174-176` (installed
  verbatim as the adopter's own `PROMPT.md` on a fresh run, §9): "The
  generated `.claude/settings.json` carries a deny-list entry for `sqlite3`
  — a convention backstop, not a hard boundary…"
- **The spec itself, not only the guide-generated copy** —
  `docs/v0-spec.md:3987-3990` (§11.2 "Rule"): "…the rule plus a deny-list
  entry are convention, and the real mitigation is that every read verb is
  cheaper than the SQL it replaces." No conditional clause anywhere in §11.2
  scopes this to the fresh-install case.

So this is not a documentation-only slip in the generated copy: the
*normative* spec text makes the identical unconditional claim the generated
PROMPT.md merely repeats. A preserve-path `init` (existing
`.claude/settings.json`) makes both sentences false for that instance.

### 1.3 What the spec says a preserve-path install must leave behind

`docs/v0-spec.md:3416-3434` (the `init-names-what-it-preserved` amendment,
task #222) is explicit and narrow: the warning line, when the preserved set
includes `.claude/settings.json`, "additionally states the consequence — the
SessionStart hook was NOT installed, so `prime` will not reach the agent's
context at session start (§11.1) — **and prints the object to merge into the
incumbent file's `hooks` section**" (`:3425-3429`) — `hooks` only, by name.
The closing sentence of that same passage is a standing design posture, not
incidental: "`init` still writes into no adopter-owned file" (`:3432`). The
init catalog cell (`docs/v0-spec.md:2567`) just points at §9 for the full
contract; there is no separate cell-level statement to reconcile.

One nuance worth recording against that "no adopter-owned file" sentence:
`mergeGitignore` (`internal/scaffold/scaffold.go:378-410`) *does* write into
an adopter's own `.gitignore` when one exists, appending non-duplicate lines
under a `# selftracked` marker (`:401-409`). So "init writes into no
adopter-owned file" is not a code-wide invariant — it is the deliberate
posture chosen specifically for `.claude/settings.json`, stated as such at
the point in the spec where that surface is discussed, and the gitignore
merge is not cited anywhere as a counter-example or a precedent to extend.

### 1.4 Options

**A — the recipe prints the deny entry too, and both unconditional sentences
become conditional/accurate.** Extend `settingsRecipe` to also decode and
print `doc.Permissions` alongside `doc.Hooks["SessionStart"]` (same
render-from-template mechanism, so the printed recipe still cannot drift
from what a clean install would write); rewrite `docs/v0-spec.md:3425-3429`
to say the printed object also carries the `permissions.deny` entry to merge
in, and correct `docs/v0-spec.md:3987-3990` (§11.2) and
`internal/scaffold/templates/PROMPT.md:174-176` to state the entry is
present on a fresh install and printed as a recipe on a preserved one — not
asserted as always-installed. *Consequences:* closes the gap for the
*deny* entry the way #222 already closed it for `SessionStart`; same
mechanism, so no new drift-prevention story is needed. *Spec touch:* an
amendment to the §9 passage at `docs/v0-spec.md:3416-3434` (extend the
printed-object clause) plus a wording fix to §11.2 — normative text changes,
travels the amendment flow. *Test design:* new `TC-SCAF-53`+ (next free id
after `TC-SCAF-52`, `docs/v0-test-design.md:3422`) alongside the existing
`TC-SCAF-50`/`51` (`:3420-3421`) for: preserved settings.json → the printed
recipe carries both the `SessionStart` member and the `permissions.deny`
entry; `--json` carries the same fact (an obvious place to add a
`permissions`-shaped field next to `hooks`, mirroring `run()` at
`internal/scaffold/verb.go:53-56` — new scope, not free). *Refusal/exit:*
unchanged — still the warn contract, exit 0 (`internal/scaffold/verb.go:58-61`).

**B — `init` merges the deny entry into the preserved `settings.json` (JSON
merge).** *Precedent:* the only editing-an-existing-adopter-file precedent
in the codebase is `mergeGitignore` (§1.3), a flat-text append under a
namespaced marker — no JSON-structural merge exists anywhere in
`internal/scaffold/`. *Foreclosed by the spec's own stated posture:*
`docs/v0-spec.md:3432` states plainly, for this exact surface, that "`init`
still writes into no adopter-owned file" — a design choice recorded in the
same passage that already ships the alternative (print, don't write) B would
replace. Adopting B does not extend an existing pattern; it reverses a
posture the spec states in the same breath as the mechanism B would bypass.
*No ADR forbids it by name* (`docs/decisions/0001…md`,
`docs/decisions/0002…md` — neither touches settings.json merge semantics
directly; ADR 0002 addresses what `init` scaffolds, not how it treats a
preserved file), but the spec text itself is normative here and is the
closer authority for this specific surface.

**C — PROMPT.md stops asserting it; the guide documents the manual step.**
*Consequences:* guide-only, but leaves the *spec's own* §11.2 sentence
(§1.2) still wrong — C as posed in the task's framing only touches
PROMPT.md, so it does not close the whole gap the research in §1.2 actually
found. A full version of C would additionally amend §11.2, at which point it
converges with A's spec-touch minus the recipe-printing code change — a
strictly weaker fix that documents the operator's manual-merge burden
instead of removing it via the ~zero-risk template-render mechanism §222
already built.

### 1.5 Verdict

**FORK NARROWED, not fully dissolved: A is forced over B; A vs. (full) C is
the owner's call.** B is foreclosed — it contradicts `docs/v0-spec.md:3432`'s
explicit "writes into no adopter-owned file" posture for this exact surface,
and no code precedent for a JSON-structural merge exists to offset that (the
one file-editing precedent, `mergeGitignore`, is a different mechanism for a
different file type). Between A and a full C: A reuses the render-from-
template mechanism #222 already proved safe (zero drift risk, one new
decode field) and actually closes the gap instead of documenting an
operator's manual step; a full C is strictly weaker for the same amendment
cost. The owner's decision is narrow: whether to spend the small `TC-SCAF`
addition and spec-wording pass now (A) or accept the guide/spec text
describing the manual merge as a known limitation instead (full C) — not
whether to merge into the user's file (B, ruled out).

## 2. #231 — `core.hooksPath` activation is local-config-only; nothing committed re-prompts a fresh clone

### 2.1 Where `init` prints/checks the activation step

`hookActivation` (`internal/scaffold/activate.go:25-39`), called from
`internal/scaffold/verb.go:44`, decides between `takeoverAdvice()`
(`activate.go:60-64`, prints `git config core.hooksPath .selftracked/hooks`)
and `chainingRecipe()` (`:78-89`) based on the **current** git config and
incumbent hook state at the moment `init` runs. This text is printed to
stdout (or the `hooks` field under `--json`, `internal/scaffold/verb.go:
53-59`) exactly once, at that run, and is never written to any file `init`
creates or touches — confirmed by reading the full body of `writeScaffold`
(`internal/scaffold/scaffold.go:101-123`) and `run` (`verb.go:30-64`): the
only writers there are `writeStatic`, `writeHooks`, `mergeGitignore`, and
the derived-file writer, none of which persist `hookActivation`'s output.

`internal/verify/r11.go:30-53` (R11) is the only thing that later checks the
effective hook location, and only when `verify` runs (advisory, never sets
the exit code, `:35-36`). Nothing invokes R11 or any hooksPath check from
`selftracked prime` — confirmed by `grep -n "hooksPath\|hook" internal/verb/
prime.go` returning no match at all: `prime` (SessionStart's own verb, the
first thing an agent reads in a fresh clone per `.claude/settings.json`'s
`SessionStart` member) is silent on this entirely.

### 2.2 What the committed scaffold outputs say about hooks

`grep -n -i hook` over every template `init` writes finds:

- `internal/scaffold/templates/PROMPT.md:14,16,62,64` — POSIX-portability and
  the pre-commit-stages-content notes; **no activation instruction, no
  mention of `core.hooksPath` at all.**
- `internal/scaffold/templates/AGENTS.md` — zero hook mentions (`grep`
  returned nothing).
- `internal/scaffold/templates/claude_rule.md:24` and
  `internal/scaffold/templates/claude_skill.md:76` — both reference the
  pre-commit hook's staging behavior in passing, not activation.

So of the documents a fresh clone's agent actually reads first — PROMPT.md
via the SessionStart-delivered `prime` (§11.1), or the committed
`.claude/rules/selftracked.md` / `.claude/skills/selftracked/SKILL.md` — none
states the `git config core.hooksPath .selftracked/hooks` step. The tracked
hook *scripts* themselves travel with the clone
(`internal/scaffold/scaffold.go:149-155`, `hookFiles`, INV-401: "TRACKED …
the tracked surface a clone inherits so `core.hooksPath .selftracked/hooks`
activates the same gate everywhere") — but the activation *command* is
per-machine local git config (`git config` with no `--global`, so it lives
in `.git/config`, never committed), and nothing committed tells the next
machine to run it. This matches the task note precisely.

### 2.3 Options

**A — PROMPT.md gains a "fresh clone: activate the gate" paragraph.**
*Consequences:* a one-time reader (agent or human) following PROMPT.md on a
fresh clone would see the step and could run it themselves, or ask the
owner to. Cheap, no code change, but relies on someone actually reading that
paragraph on every fresh clone — no enforcement, no detection of the
un-activated state. *Spec touch:* §9's PROMPT.md content is generated
verbatim from the template (`docs/v0-spec.md`'s §9 narrative around
`:3385-3414` already documents the *initial* activation printout; a new
paragraph in the generated document is new normative content the spec
should describe), so this is an amendment, not a code-only change.

**B — `prime` warns when `core.hooksPath` is unset.** *Consequences:* this
is the one option that actually reaches an agent on every session
(SessionStart → `prime`, confirmed live path: `.claude/settings.json`'s
`SessionStart` command in `internal/scaffold/templates/claude_settings.json:
6-13` runs `selftracked prime --json` on every session start) rather than
relying on someone reading a paragraph once. It requires `prime` to run a
`git config --get core.hooksPath` check (the same call R11 already makes,
`internal/verify/r11.go:203`, reusable) and add a field/line when unset.
*Spec touch:* new normative behavior for `prime` (spec §prime and §9), so an
amendment; new test-design cases for `prime` under each hooksPath state,
mirroring the existing `TC-HOOKS-*` R11 matrix
(`docs/v0-test-design.md:3288-3335`) but for `prime` instead of `verify`.
*Interaction:* directly duplicates part of what R11 already checks under
`verify` — the task note names this itself ("overlaps #232 and R11") but
frames it as reaching the agent sooner (every session vs. only when someone
runs `verify`), which is the actual gap R11 cannot close by itself.

**C — a committed `.selftracked/README` or hook-activation note.**
*Consequences:* cheapest to add, but weakest reach — it is a file nobody is
routed to read (no SessionStart hook, no PROMPT.md pointer to it in the
current templates), so it does not close the "nothing committed tells the
next machine" gap any more effectively than A; it is arguably a subset of A
(the paragraph could just as well live in PROMPT.md, which is already read
every session, rather than in a new file nothing points at).

**D — `verify` R11 promoted from advisory.** The task's own note says to
stop here and say so: this overlaps #232 (verify-as-install-success-signal)
directly and is out of this research's scope; the interaction is that D
would still only fire when someone runs `verify`, which is a strictly
narrower reach than B's every-session `prime` check — D does not by itself
close the "fresh clone with nobody running verify" case B closes.

### 2.4 Interaction with epic plugin-distribution

`docs/research/2026-09-02-plugin-install-design-draft.md:49` places
hooksPath activation inside **stage 3** of the plugin's `/selftracked:init`
adoption flow ("activate git hooks: `git config core.hooksPath
.selftracked/hooks` (per clone, #231)") — run once, at first adoption of a
repository, not on every subsequent clone. The same document's comparison
table states this explicitly for the steady state: `docs/research/
2026-09-02-plugin-install-design-draft.md:62` — "`.selftracked/hooks/*` +
`core.hooksPath` | unchanged: repo-tracked scripts, **per-clone
activation**." The plugin's own SessionStart hook
(`docs/research/2026-09-02-plugin-install-design-draft.md:32-38`) checks
only `[ -d .selftracked ]` to decide "tracked" vs. "run `/selftracked:init`"
— it does not check `core.hooksPath` at all, so a *fresh clone of an
already-adopted* repository (`.selftracked/` present via the clone, git
config absent on the new machine) reads as "tracked" and never re-triggers
stage 3. **The plugin-based install does not change who activates the
hook on a fresh clone — it automates the same manual step at first adoption
only, and leaves the exact fresh-clone gap #231 describes**, confirmed by
`2026-09-02-plugin-install-design-draft.md:62`'s own "unchanged" line. A
`prime`-side check (option B) would fire under the plugin design too, since
the plugin's SessionStart hook also calls `selftracked prime`
(`2026-09-02-plugin-install-design-draft.md:34`) — so B's benefit is not
made obsolete by the plugin epic; if anything it is the one option in this
list that composes cleanly with the plugin's own steady-state hook.

### 2.5 Verdict

**FORK SURVIVES: the owner must choose between A/C (cheap, one-time,
unenforced) and B (reaches every session via `prime`, duplicates part of
R11's check, more amendment/test surface).** Research narrows but does not
force it: D is ruled out of scope here by the task's own instruction
(overlaps #232) and by §2.3's finding that it reaches strictly fewer
sessions than B; A and C collapse to the same idea with C weaker (a file
nothing points to vs. a paragraph in the document already read every
session, so C is dominated by A and can be dropped). The live trade-off is
A vs. B: A costs a documentation amendment and reaches an agent only if it
re-reads PROMPT.md's activation paragraph on that particular fresh clone; B
costs a `prime` code change plus a new `TC-*` matrix and reaches an agent on
every single session, unconditionally, at the cost of duplicating a check
R11 already makes under a different verb. The plugin-distribution epic does
not resolve this either way (§2.4) — it inherits the identical fresh-clone
gap and would benefit from whichever answer lands here.

## 3. Summary table

| # | Gap | Forced/ruled-out option | Owner decision needed |
|---|---|---|---|
| 230 | Recipe prints only `SessionStart`; PROMPT.md **and spec §11.2 itself** assert the deny entry unconditionally | B (JSON-merge into the adopter's file) is foreclosed by `docs/v0-spec.md:3432`'s own stated posture and lacks a JSON-merge precedent in the code | A (extend the recipe + fix both sentences) vs. a full C (document the manual step in both PROMPT.md and §11.2, fix nothing in code) — A is strictly stronger for a comparable spec-touch cost |
| 231 | `core.hooksPath` is local-only; nothing committed re-prompts a fresh clone; plugin-distribution's stage-3 activation runs once at adoption and leaves the same gap on later clones (confirmed via its own "per-clone activation … unchanged" line) | D (promote R11) ruled out of this research's scope per the task note (overlaps #232) and reaches fewer sessions than B by construction | A/C (one-time PROMPT.md paragraph, cheap, unenforced) vs. B (`prime` warns every session, reuses R11's `core.hooksPath` check, more test surface) |

## Verification commands

```
git rev-parse HEAD
date -u
ls docs/decisions/
cat internal/scaffold/templates/claude_settings.json
sed -n '1,50p' internal/scaffold/scaffold.go
sed -n '290,377p' internal/scaffold/scaffold.go
grep -n "sqlite3\|deny" internal/scaffold/templates/PROMPT.md
grep -n "sqlite3\|deny-list\|deny list\|permissions.deny" docs/v0-spec.md
sed -n '3985,3992p' docs/v0-spec.md
grep -n "^| \`init\`" docs/v0-spec.md
sed -n '3380,3436p' docs/v0-spec.md
grep -n "settings.json\|SessionStart\|deny" docs/v0-spec.md
grep -n "settings.json\|init\|scaffold\|hook" docs/decisions/0002-the-governance-apparatus-is-the-method-not-the-product.md
grep -n "TC-INIT\|TC-SCAF" docs/v0-test-design.md | tail -5
grep -c "TC-INIT" docs/v0-test-design.md
sed -n '1,185p' internal/scaffold/activate.go
grep -rn "hookActivation" internal/scaffold/*.go
sed -n '1,65p' internal/scaffold/verb.go
grep -n "hooksPath\|core\.hooks\|R11\|hook" internal/verb/prime.go
grep -n -i "hook" internal/scaffold/templates/PROMPT.md internal/scaffold/templates/AGENTS.md
sed -n '1,60p' internal/verify/r11.go
grep -n "core.hooksPath\|hooksPath" -r . --include="*.go" --include="*.md" | grep -v _test.go
sed -n '1,75p' docs/research/2026-09-02-plugin-install-design-draft.md
```
