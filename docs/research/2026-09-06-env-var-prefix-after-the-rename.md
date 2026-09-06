# Fork #259 — `SELFTRACKED_*` env var names vs. `STRK_*`, alongside the binary rename

Date: 2026-09-06. Read-only research; no repository file touched, no
`selftracked` write verb run.

## The question, in one sentence

Now that the binary itself was renamed from `selftracked` to `strk`
(owner ruling, Q2, 2026-09-03), should the three environment variables the
CLI already reads or is about to read — `SELFTRACKED_SKIP`,
`SELFTRACKED_CALLER`, `SELFTRACKED_WRITE_ROOTS` — follow the binary's new
short name (`STRK_SKIP`, `STRK_CALLER`, `STRK_WRITE_ROOTS`) or keep the
project's full name?

## History

- 2026-09-03, Q2 (binary rename) ruling
  (`docs/research/2026-09-03-plugin-install-stages-and-rulings.md:91`):
  the owner picked option A — rename `cmd/selftracked` → `cmd/strk`
  outright, explicitly **without** a backward-compatible alias ("we don't
  need backward compatibility, we need a short-form binary name"). The
  same ruling sentence sorts what stays branded `selftracked` (module
  path, `.selftracked/` state directory, plugin name) from what became
  `strk` (the binary), and files the three env vars under "stays" — but
  appends "(open: rename env to `STRK_*`?)" to that exact clause. The
  ruling did not close this; it flagged it.
- 2026-09-03, task #259 filed from that open clause verbatim (task note,
  `.selftracked/dump.sql:655`).
- 2026-09-03/06, task #252 (telemetry journal design) names a fourth,
  not-yet-shipped variable `STRK_NO_JOURNAL` and states in its own open
  list: "the `STRK_NO_JOURNAL` name... [is a] S2 implementation choice,
  not ruled" — and the inventory row for #252 notes its naming "can follow
  the already-ruled `STRK_*`-vs-`SELFTRACKED_*` convention once #259
  resolves." **#259 is upstream of at least one other open naming
  choice.**
- The question as recorded on #259 (`selftracked show '#259'`) had already
  found the one open evidentiary gap: "whether any existing convention in this
  codebase or a public precedent ties env-var prefixes to the binary name
  rather than the project name... mixed precedent" — and named the
  research that would settle it: a 5–10 CLI precedent survey. This
  document is that survey, plus a scope check the inventory row did not
  run.

## What each variable actually is today (the scope check)

The task's title treats all three names as one bundle. They are not
equivalent in cost, shipped state, or scope:

| Variable | Where it lives | Shipped? | Cost to rename now |
|---|---|---|---|
| `SELFTRACKED_SKIP` | `internal/verb/gate.go:18,128,130`; **quoted verbatim in the spec's generated `pre-commit` script**, `docs/v0-spec.md:3720,3727` (also referenced in prose at `:1108`, `:3678`); two hook templates (`internal/scaffold/templates/hooks/pre-commit`) and their golden fixtures (`internal/scaffold/testdata/golden/.selftracked/hooks/pre-commit`); `internal/scaffold/hookscript_test.go:157-453` | Yes, live, in the field (this repo's own installed hook uses it) | A full-size spec amendment (§9's verbatim block plus §7/§8.4 cross-references), two templates, two goldens, one test file — bounded and entirely within this one repo, but not free |
| `SELFTRACKED_CALLER` | Named only in an **unratified DRAFT** proposal (`openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md:196,218,343`) and task #252/#254, both **OPEN**, not applied | No | Zero — renaming a word in an unratified draft costs nothing |
| `SELFTRACKED_WRITE_ROOTS` | Task #177's status note only (`.selftracked/dump.sql:573`): "Harness guard landed 2026-08-29 as **local, unpublished tooling** (gitignored, by the same convention as the existing commit guard)... No Go, no spec, no published surface." | Not part of the shipped product at all | Zero to the public product either way — it is this one repo's own private tooling, renamable independently, through no amendment, whenever its owner likes |

This means the real, in-scope decision is **only about `SELFTRACKED_SKIP`**
(shipped, costs something to move) and, trivially, `SELFTRACKED_CALLER`
(not shipped, costs nothing, so it should simply match whatever `SKIP`
resolves to). `SELFTRACKED_WRITE_ROOTS` is not a public-CLI naming
question at all — it never reaches an adopter — and should not be decided
by the same amendment; it can be renamed (or not) unilaterally in this
repo's local tooling.

## Precedent survey (5 real CLIs where the project name and the shipped
binary name differ, checked live 2026-09-06)

| Project | Binary | Env var(s) | Follows |
|---|---|---|---|
| ripgrep | `rg` | `RIPGREP_CONFIG_PATH` (config-file location) | **Project name** |
| Homebrew | `brew` | `HOMEBREW_PREFIX`, `HOMEBREW_CELLAR`, `HOMEBREW_REPOSITORY`, `HOMEBREW_CACHE`, etc. — the whole family is documented under one `HOMEBREW_*` prefix that Homebrew explicitly passes through to build processes | **Project name** |
| Jujutsu | `jj` | `JJ_CONFIG` (config-file override for this run) | **Binary name** |
| GitHub CLI | `gh` | `GH_TOKEN`, `GH_HOST`, `GH_REPO`, `GH_ENTERPRISE_TOKEN`, `GH_EDITOR` — `gh`'s own convention; `GITHUB_TOKEN`/`GITHUB_ENTERPRISE_TOKEN` are accepted only as a **fallback**, borrowed from the GitHub Actions ecosystem, not `gh`'s own naming choice | **Binary name** (primary); full name only as an ecosystem-compat fallback |
| Beads (`bd`) — the owner's own named precedent for this exact "short binary, long project name" shape (cited in the user's global CLAUDE.md) | `bd` | **Split by kind**: `BEADS_DIR`, `BEADS_ACTOR`, `BEADS_FSCK_TIMEOUT`, `BEADS_DOLT_*` — persistent, identity/config-location variables — use the **full project name**; `BD_DEBUG`, `BD_DEBUG_RPC`, `BD_DEBUG_SYNC`, `BD_DEBUG_ROUTING` — ephemeral, per-run debug toggles — use the **short binary name** | **Both, split by variable kind** |

Verdict on precedent alone: **genuinely mixed**, exactly as the inventory
row anticipated — 2 real projects follow the project name, 2 follow the
binary name, and the one case (Beads) that most closely matches this
project's own shape (a deliberately short binary alongside a longer
project name, the owner's own chosen analogy) does not pick one side at
all — it **splits by what kind of variable it is**.

## The Beads split, applied to selftracked's actual variables

Beads' own line: persistent, identity/config-location variables (where do
your files live, who is the acting user) get the long name; ephemeral,
per-invocation operational flags (turn on this debug trace for this one
run) get the short name.

Classify the two in-scope selftracked variables against that line:
- `SELFTRACKED_SKIP` — a per-commit, per-invocation operational flag
  ("bypass the gate for this one commit"). Same kind as Beads' `BD_DEBUG*`
  family, not its `BEADS_DIR`/`BEADS_ACTOR` family.
- `SELFTRACKED_CALLER` — a per-invocation marker set by a generated script
  around a single call ("this specific process was invoked by a hook").
  Same kind again: ephemeral, per-run, operational.

Neither is a config-file-location or identity variable (selftracked has
no such env var today). By the one precedent that already matches this
project's exact "short binary / long project name" shape, both land on
the **short-name side of the split**.

## What's at stake

- Blocks #252's `STRK_NO_JOURNAL` naming choice directly (its own note
  says so).
- `SELFTRACKED_SKIP` is quoted verbatim in the spec (§9) and baked into
  two golden fixtures and this repository's own installed hook; every day
  it ships unrenamed is a day closer to an external adopter's clone
  carrying it, at which point the project's own Q2 ruling ("we don't need
  backward compatibility... now, while it's cheap") stops applying — the
  epic's own R-D2 fork already establishes there are **zero external
  adopters today** (the question as recorded on #259, `selftracked show
  '#259'`), so this is the cheapest point in the project's life to rename it and
  the cost only rises from here.

## Does it dissolve?

**Partly.** It does not dissolve to a single forced answer — no code, ADR,
or prior ruling *contradicts* keeping `SELFTRACKED_*`, so this stays a
naming-taste call for the owner, per the dissolution criteria. But the
research removes most of the surface:

1. **Scope was wrong.** Only `SELFTRACKED_SKIP` (and by extension the
   unshipped `SELFTRACKED_CALLER`) is actually a public-convention
   question; `SELFTRACKED_WRITE_ROOTS` is local, unpublished tooling and
   should be dropped from this decision entirely — it can be renamed unilaterally,
   with no amendment, independent of whatever #259 rules.
2. Public precedent alone is genuinely mixed (2-and-2), confirming the
   inventory's prediction — it does not pick a side.
3. The one precedent that matches this project's own chosen shape (Beads)
   resolves the mix by **variable kind**, not by picking "always short" or
   "always long" — and selftracked's two remaining variables are both the
   kind Beads names short.
4. The project's own already-ratified Q2 policy for this same rename
   ("no backward compatibility, do it now while it's cheap") plus the
   epic's own finding of zero external adopters today means the
   cost argument for keeping `SELFTRACKED_SKIP` is at its weakest point
   ever, and will only get more expensive later.

## Recommendation

Rename `SELFTRACKED_SKIP` → `STRK_SKIP` and (once/if #254 lands)
`SELFTRACKED_CALLER` → `STRK_CALLER`, as a single amendment alongside the
already-open telemetry work — matching the Beads-shaped precedent (short
name for ephemeral per-invocation flags) and the project's own
no-backward-compatibility policy for this exact class of rename, at the
lowest-cost moment (zero adopters) it will ever have. Leave
`SELFTRACKED_WRITE_ROOTS` out of this amendment's scope; it is local,
unpublished harness tooling, not part of the public CLI surface this fork
is actually about.

## Citations

- `.selftracked/dump.sql:655` (#259 task row), `:573` (#177, WRITE_ROOTS
  scope), `:648` (#252, STRK_NO_JOURNAL blocked-by note)
- `docs/research/2026-09-03-plugin-install-stages-and-rulings.md:91`
  (Q2 ruling, the open clause)
- `docs/v0-spec.md:3720,3727` (verbatim `SELFTRACKED_SKIP` in the
  generated hook), `:1108,3678` (prose cross-references)
- `internal/verb/gate.go:18,128,130`
- `internal/scaffold/hookscript_test.go:157-453`
- `openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md:196,218,343`
  (draft-only `SELFTRACKED_CALLER`)
- The question as recorded on #259 (`selftracked show '#259'`)
- Live web sources, fetched 2026-09-06: ripgrep `GUIDE.md`
  (`RIPGREP_CONFIG_PATH`); Jujutsu docs (`JJ_CONFIG`); GitHub CLI manual
  (`GH_TOKEN`/`GH_HOST`/`GH_REPO` vs. fallback `GITHUB_TOKEN`); Homebrew
  docs (`HOMEBREW_*` family); Beads documentation and DeepWiki pages
  (`BEADS_DIR`/`BEADS_ACTOR`/`BEADS_FSCK_TIMEOUT` vs.
  `BD_DEBUG`/`BD_DEBUG_RPC`/`BD_DEBUG_SYNC`/`BD_DEBUG_ROUTING`).
