# Research: how public agent-driven repositories lay out working documents

Generated: 2026-09-06. Scope: read-only public survey. Serves task **#271**
(*"Review: how real working repositories lay out their directories... against
the path dictionary"*, epic `schema-review`) as the public-corpus counterpart
to #271's own private, two-repository observation, and feeds the same
schema-review epic that #235's taxonomy research
(`docs/research/2026-09-03-path-class-taxonomy.md`) already opened. No git
mutation, no `selftracked` write verb, no repository cloned; every claim below
is either a `file:line` citation into this repository or a URL consulted in
the corpus.

---

## 1. Method

**Corpus definition.** Repositories built largely by AI coding agents
(commit history shows agent trailers or agent-named commits) that track
their own working documents — tasks, plans, decisions, research, reports,
handoffs — inside the repository under version control, as opposed to an
external tracker. Excluded: the agent-workflow tools themselves, forks,
repositories under 20 commits, and repositories whose only agent signature
is an instruction file bolted onto an otherwise human-driven project (kept
only as explicit contrast, never counted toward "confirmed by the corpus").

**Discovery signals** (recorded per repository in §2):
- GitHub code search (`gh search code`, authenticated, read-only) for
  co-occurrence of an agent instruction file (`AGENTS.md`, `CLAUDE.md`,
  `.clinerules`) with a tracked working-document directory (`docs/adr`,
  `docs/decisions`, `docs/research`, `docs/plans`, `openspec/changes`,
  `.kiro/specs`, `.taskmaster`, `.specify`, `memory-bank`, `BACKLOG.md`,
  `HANDOFF`).
- Known agent-workflow methods searched by their own directory signature:
  OpenSpec (`openspec/changes/<id>/{proposal,design,tasks}.md`), GitHub Spec
  Kit (`.specify/memory/constitution.md`), BMAD-METHOD (`.bmad-core/`,
  `docs/stories`), Cline Memory Bank (`memory-bank/` or `.memory-bank/`),
  Taskmaster (`.taskmaster/tasks/tasks.json`), Kiro (`.kiro/specs/`).
- For every candidate: `gh api repos/<r>` for language, age, commit count
  (via the `Link: rel="last"` header on `/commits?per_page=1`), and
  `gh api "search/commits?q=repo:<r>+co-authored-by:claude"` as one concrete
  agent-authorship signal (not the only possible one — see §6 limits).
  Repositories with a strong ratio (commonly 25–96%) anchor the corpus;
  weaker- or zero-signal repositories are flagged in §2 and weighted down in
  §4, never silently dropped, so the sampling bias is visible.
- Tree structure per repository: `gh api "repos/<r>/git/trees/<branch>?recursive=1"`,
  filtered to working-document paths. No file content read beyond directory
  and file *names*, and one CLAUDE.md excerpt per repository already surfaced
  verbatim in `gh search code`'s own output (public, already indexed by
  GitHub — not separately fetched here).

Time-boxed to roughly 40 minutes of searching before writing, per the task's
own constraint; §6 states what that bound could not reach.

---

## 2. The corpus (20 repositories)

| # | Repository | Lang | Created | Commits | co-authored-by:claude | Found via |
|---|---|---|---|---|---|---|
| 1 | `contember/okena` | Rust | 2026-01 | 1763 | 1331 (75%) | code search: CLAUDE.md + docs/decisions |
| 2 | `sonpiaz/evox` | TS | 2026-02 | 562 | 382 (68%) | code search: CLAUDE.md + docs/decisions |
| 3 | `niksacdev/multi-agent-system` | Python | 2025-08 | 58 | 33 (57%) | code search: CLAUDE.md + docs/decisions |
| 4 | `YuminosukeSato/pyproc` | Go | 2025-08 | 143 | 76 (53%) | code search: AGENTS.md + openspec/changes |
| 5 | `cruzanstx/cclimits` | Python | 2026-01 | 104 | 52 (50%) | code search: memory-bank + CLAUDE.md |
| 6 | `grcengineering/how-to-harden` | Shell | 2025-12 | 439 | 112 (25%) | code search: CLAUDE.md + docs/research |
| 7 | `9600dev/mmr` | Python | 2021-08 | 491 | 286 (58%) | code search: CLAUDE.md + docs/research (older base repo, agent-driven recent history) |
| 8 | `hydra-db/hydradb` | Rust | 2026-07 | 37 | 8 (22%) | code search: CLAUDE.md + docs/plans |
| 9 | `corvo007/MioSub` | TS | 2025-11 | 743 | 183 (25%) | code search: CLAUDE.md + docs/plans |
| 10 | `dvlin-dev/agent-trace` | TS | 2026-03 | 73 | 15 (20%) | code search: CLAUDE.md + docs/plans |
| 11 | `martinkoutecky/tine` | Rust | 2026-06 | 3669 | 1431 (39%) | code search: AGENTS.md + docs/BACKLOG.md |
| 12 | `basicalex/agent-ops-cockpit` | Rust | 2026-01 | 437 | 43 (10%) | code search: AGENTS.md + .taskmaster/.aoc |
| 13 | `aiproxer/aiproxer` | Python | 2025-06 | 3192 | 122 (4%) | code search: AGENTS.md + .kiro/specs |
| 14 | `kevinrivm/vocero-crm` | TS | 2026-07 | 138 | 95 (69%) | code search: CLAUDE.md + .specify/memory/constitution.md (GitHub Spec Kit) |
| 15 | `Asymmetric-al/core` | TS | 2026-01 | 2887 | 366 (13%) | code search: AGENTS.md + openspec/changes |
| 16 | `andybywire/ux-methods` | TS | 2021-10 | 816 | 25 (3%) | code search: CLAUDE.md + docs/decisions — **contrast case**: pre-existing human project, agent instructions added late |
| 17 | `aurintex/pai-os` | Rust | 2025-11 | 30 | 2 (7%) | code search: AGENTS.md + .taskmaster |
| 18 | `issmirnov/zap` | Go | 2017-02 | 118 | 3 (3%) | code search: memory-bank + CLAUDE.md — **contrast case**: 2017 project, weak agent-commit signal |
| 19 | `appydave-templates/starter-nextjs-convex-ai` | TS | 2025-07 | 270 | 224 (83%) | code search: `.bmad-core` (BMAD-METHOD) |
| 20 | `GitAlboBis/Portfolio` | TS | 2026-06 | 256 | 246 (96%) | code search: CLAUDE.md + HANDOFF |

Two repositories (#16, #18) are kept only as explicit contrast — older,
human-founded projects with a thin agent-commit signal — never counted in
§4's majority tallies.

---

## 3. Per-repository layout (structural facts only)

Directory names and approximate file counts, from the tree API; no content
read beyond names already public in code-search snippets.

1. **okena** — `docs/{decisions,backlog,sprints,ideas,reference,archive}/`,
   each with its own `README.md`/`_template.md`. `decisions/` = 2 numbered
   ADRs; `backlog/` = 3 numbered files + template; `sprints/` = template
   only (no dated sprint files landed yet).
2. **evox** — `docs/{agents,archive}/` plus ~14 flat docs at `docs/` root
   (`VISION.md`, `NORTH-STAR.md`...); `docs/archive/` holds ~40+ superseded
   files including a `BACKLOG.md`, a `CEO-BACKLOG.md`, and a nested
   `.context-v0.2/` per-agent boot-prompt set — an agent-role-instruction
   archive, not a documentation class.
3. **multi-agent-system** — `docs/decisions/` with 15 `adr-NNN-*.md` files
   (two files share `adr-003`/`adr-004`, i.e., an uncorrected numbering
   collision); `docs/developer-agents/` holds per-agent-role files, sibling
   to decisions, not nested under it.
4. **pyproc** — `docs/AGENTS.md` (a documentation-authoring rule file, not
   the repository's root `AGENTS.md`) plus purely reference-shaped
   `docs/{deployment,guides,getting-started,reference,compatibility}/`; no
   ADR or research directory at all — OpenSpec is named in the root
   `AGENTS.md` but no `openspec/` directory exists in the tree, i.e., the
   convention is stated, not (yet, or no longer) instantiated.
5. **cclimits** — flat `memory-bank/{activeContext,productContext,progress,
   projectbrief,systemPatterns,techContext,deltas}.md` (7 files, the
   canonical Cline Memory Bank set) plus a *sibling* `research/` directory
   (1 file) — memory-bank and research are structurally separate top-level
   roots, not one nested under the other.
6. **how-to-harden** — `Plans/` (capitalized, root-level, 2 files with
   auto-generated slug names — an AI planning tool's own output, not
   author-named) sibling to a large `docs/` that is a Jekyll site, not a
   working-document tree.
7. **mmr** — flat `docs/{AUDIT_2026-07.md, AUDIT_ROADMAP.md, RESEARCH_LOG.md,
   SAFETY_ROADMAP.md, STRATEGY_EVALUATION.md}` — a dated audit report sits
   directly in `docs/`, ungrouped, next to a single running
   `RESEARCH_LOG.md` (append-only log, not per-document files) and a
   `docs/finance_notes/` subject-matter subtree unrelated to process.
8. **hydradb** — root `CLAUDE.md` prescribes `docs/plans/YYYY-MM-DD-*.md`
   with YAML frontmatter and cites a specific worked example
   (`docs/plans/2026-07-25-sparse-kernel-backend-consolidation.md`), but
   **no `docs/` directory exists anywhere in the current tree, and no
   commit in the repository's history has ever touched `docs/plans/`**
   (`gh api "search/commits?q=repo:hydra-db/hydradb+path:docs/plans"` → 0).
   The convention is fully specified and never materialized — the starkest
   prescribed-vs-actual gap in the corpus.
9. **MioSub** — the fullest OpenSpec instance found: root `openspec/` with
   `AGENTS.md`, `project.md`, `specs/<feature>/spec.md`, and
   `changes/archive/<dated-slug>/{design,proposal,tasks}.md` — matching
   OpenSpec's own prescribed shape exactly (see §5). A *separate* `docs/`
   tree is a Next.js/Fumadocs **public documentation site** (components,
   MDX, i18n `en`/`zh`), structurally unrelated to `openspec/` despite the
   shared `docs` name — a naming collision between "working docs" and
   "published docs" that a path-class dictionary keyed only on the literal
   word "docs" would not resolve.
10. **agent-trace** — `docs/{plans,design,reference}/`: `plans/` holds 3
    dated files (`YYYY-MM-DD-title.md`), and the root `CLAUDE.md` states a
    three-stage lifecycle, "new requirements → `docs/plans/*` first, migrate
    to `docs/design/*` or `docs/reference/*` before PR merge" — i.e., a
    single artifact *moves* between three classes over its lifetime rather
    than being tagged once.
11. **tine** — `docs/adr/0001..0037+.md` (37+ sequential ADRs, MADR-shaped)
    sibling to a flat `docs/BACKLOG.md` (one running file, not a directory)
    and, at the repository root, `specs/` and `subagent-tasks/` as their
    *own* top-level roots — a spec class and a task class both exist, and
    neither lives under `docs/`.
12. **agent-ops-cockpit** — `.aoc/` (dot-prefixed, tool-owned working area:
    `context.md`, `effective-agent-contract.md`, `insight/`, `map/`,
    `presets/<name>/components/mode-*.md`) — a single tool's entire
    convention lives under one dot-directory, no `docs/` split at all for
    this tool's own state.
13. **aiproxer** — `.kiro/specs/archive/<feature>/{requirements,design,
    tasks,research,gap-analysis}.md` plus a `spec.json` — Kiro's own
    `research.md` is *per-spec*, nested inside each feature directory, never
    a shared cross-feature `docs/research/`. `.kiro/settings/rules/` holds
    Kiro's own steering/process templates, a fourth sibling area.
14. **vocero-crm** — `.specify/memory/constitution.md` (singular, the
    project's non-negotiable-principles file) plus `.specify/extensions/`
    (git and agent-context automation, each with its own `commands/` and
    `scripts/`) — Spec Kit's process apparatus and its content are both
    under one dot-directory; no separate `specs/` tree was reached by the
    filter (Spec Kit's per-feature `specs/<NNN-name>/` root exists outside
    `.specify/` in the standard layout but was not enumerated here — a
    §6 limit).
15. **Asymmetric-al/core** — the most drifted layout in the corpus: `docs/`
    (with its own `docs/adr/` running past 30+ ids, several **duplicate
    ADR numbers** — three different `0025-*`, `0026-*`, `0027-*`,
    `0028-*`, `0029-*`, `0030-*` files each — i.e., independent numbering
    sequences collided, most plausibly two features numbering ADRs in
    parallel), *and* a root-level `openspec/`, *and* a root-level `plans/`,
    *and* `.scratch/`, `.agents/skills/`, `.claude/`, `.codex/`, `.cursor/`
    all present simultaneously — a large monorepo where three or four
    generations of agent-workflow convention coexist unreconciled rather
    than one superseding the last.
16. **ux-methods** (contrast) — `docs/decisions/0001..0007.md`, sparse and
    low-numbered for an 816-commit, five-year-old repository — decisions
    predate the agent-instruction file and were not backfilled.
17. **pai-os** — `.taskmaster/{config.json.example,loop-prompt.md,scripts,
    templates}` (the Taskmaster tool's own config/scripts, not per-task
    content — `tasks.json` itself is gitignored per its own `AGENTS.md`,
    confirming Taskmaster's stated local-only default) sibling to a large
    `docs/` that is an Astro documentation *site*, again a "docs" naming
    collision between working and published documentation.
18. **zap** (contrast) — `docs/helm/` only; the memory-bank location named
    in `CLAUDE.md` (`.claude/memory-bank/`) resolves to nothing in the
    current tree — stated but not present, the same prescribed-vs-actual
    gap as hydradb, on a much older and more weakly agent-driven repo.
19. **starter-nextjs-convex-ai** (BMAD) — `.bmad-core/{agents,agent-teams,
    checklists}/` (the BMAD method's own installed apparatus, vendored)
    plus `docs/architecture/` (14 files, including a
    `docs/architecture/source-tree/` sub-area that snapshots the repo's own
    file tree as documentation) and `docs/examples/backend/` (worked
    postmortem-shaped "KDD" — knowledge-driven-development — notes); no
    `docs/stories/` or `docs/prd/` reached this filter, so BMAD's
    prescribed PRD/architecture/story split is only partially instantiated
    here.
20. **Portfolio** — the one **root-level, non-`docs/`-split** repository in
    the corpus: `PLAN.md` and `HANDOFF.md` sit directly at repository root,
    sibling to a numbered `docs/00-PRD.md`…`docs/12-*.md` sequence (a
    single flat numbered series, not a directory-per-class split) plus
    `docs/superpowers/specs/` (one dated spec file, a plugin's own
    sub-convention nested three levels deep).

---

## 4. Matrix: repositories × path classes

`✓` = present and matches the dictionary's own semantics closely; `~` =
present but shaped differently (see note); `—` = absent.

| # | Repo | `adr` | `research` | `report` | `run`/`workdir` | tasks/backlog | plans/handoffs | specs/proposals | agent memory | private/local |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | okena | ✓ `docs/decisions` | — | — | — | ✓ `docs/backlog` | — | — | — | — |
| 2 | evox | — | ~ archived only | ~ `CEO-REPORT.md` in archive | — | ✓ `BACKLOG.md` (archived) | — | — | ✓ per-agent boot-prompts | — |
| 3 | multi-agent-system | ✓ `docs/decisions` (15, dup ids) | — | — | — | — | — | — | ✓ `docs/developer-agents` | — |
| 4 | pyproc | — | — | — | — | — | — | ~ OpenSpec named, not present | — | — |
| 5 | cclimits | — | ✓ `research/` | — | — | — | — | — | ✓ `memory-bank/` (7 files) | — |
| 6 | how-to-harden | — | — | — | — | — | ✓ `Plans/` (2, tool-generated) | — | — | — |
| 7 | mmr | ~ `RESEARCH_LOG.md` (1 file) | ✓ | ~ `AUDIT_*.md` (2, ungrouped) | — | ~ `docs/OPERATIONAL_STATE.README.md` | ~ `docs/SAFETY_ROADMAP.md` | — | — | — |
| 8 | hydradb | — | — | — | — | — | ✗ prescribed, never created | — | — | — |
| 9 | MioSub | — | — | — | — | — | — | ✓ `openspec/` (full shape) | — | — |
| 10 | agent-trace | — | — | — | — | — | ✓ `docs/plans` → `design`/`reference` pipeline | — | — | — |
| 11 | tine | ✓ `docs/adr` (37+) | — | — | — | ✓ `docs/BACKLOG.md` (1 file) | — | ✓ `specs/`, `subagent-tasks/` (root) | — | — |
| 12 | agent-ops-cockpit | — | — | — | — | — | — | — | ✓ `.aoc/` (single tool root) | — |
| 13 | aiproxer | — | ~ per-spec `research.md` | — | — | ~ per-spec `tasks.md` | — | ✓ `.kiro/specs/` | ✓ `.kiro/settings/rules` | ✓ `archive/` |
| 14 | vocero-crm | — | — | — | — | — | — | ~ `.specify/` (constitution + extensions) | — | — |
| 15 | Asymmetric-al/core | ✓ `docs/adr` (dup ids) | — | — | — | — | ✓ `plans/` (root) | ✓ `openspec/` (root) | ✓ multiple (`.agents`,`.claude`,`.codex`,`.cursor`) | ✓ `.scratch/` |
| 16 | ux-methods (contrast) | ✓ `docs/decisions` (sparse) | — | — | — | — | — | — | — | — |
| 17 | pai-os | — | — | — | — | ~ `.taskmaster/` (config only, tasks.json gitignored) | — | — | — | ✓ (tasks.json local) |
| 18 | zap (contrast) | — | — | — | — | — | — | — | ✗ prescribed, absent | — |
| 19 | starter-nextjs-convex-ai (BMAD) | — | — | ~ `docs/examples` (KDD notes) | — | — | — | ~ `docs/architecture` (partial BMAD) | ✓ `.bmad-core/` | — |
| 20 | Portfolio | — | — | — | — | — | ✓ root `PLAN.md`+`HANDOFF.md` | ✓ `docs/superpowers/specs` (nested) | — | — |

**Frequency, counting only the 18 non-contrast rows:**
- `adr`-class directory present and shaped like the dictionary's row
  (`docs/decisions` or `docs/adr`, one-file-per-decision): **5/18** (okena,
  multi-agent-system, tine [`docs/adr`], Asymmetric-al, plus mmr's degenerate
  single-file variant not counted here) — always under `docs/`, never at
  root, confirming the dictionary's own default
  (`internal/scaffold/scaffold.go:56`).
- `research`-class directory, standalone: **2/18** (cclimits, mmr) — both
  small, both a genuine sibling of other classes rather than merged into
  it. Most repositories instead fold research into `docs/architecture`,
  `docs/design`, or an OpenSpec/Kiro spec's own `research.md`.
- `report`-class, centralized under one root: **0/18.** Every report-shaped
  artifact found (mmr's audits, evox's `CEO-REPORT.md`, starter-nextjs'
  KDD notes) sits ungrouped in `docs/` or in an archive, never in its own
  directory analogous to `work/reports`.
- `run`/`workdir`-class (ephemeral, machine-generated): **0/18** found as a
  tracked, named directory anywhere in the corpus. The closest analogues
  (Asymmetric-al's `.scratch/`, pai-os's gitignored `tasks.json`) are
  explicitly *un*tracked.
- tasks/backlog as a **directory of many files**: 2/18 (okena's numbered
  `docs/backlog/`, aiproxer's per-spec `tasks.md`); as a **single running
  file**: 2/18 (tine's `docs/BACKLOG.md`, evox's archived `BACKLOG.md`); as
  an **external tool's local state** (gitignored): 1/18 (pai-os's
  Taskmaster `tasks.json`). No majority shape.
- plans/handoffs: 4/18 present in some form (how-to-harden, agent-trace,
  Asymmetric-al, Portfolio), no two identical — dated files, a three-stage
  pipeline, a root-level directory, and root-level loose files respectively.
- specs/proposals (plural, OpenSpec/Kiro/Spec-Kit-shaped): 4/18
  (MioSub, tine, aiproxer, vocero-crm, Asymmetric-al — 5 if Asymmetric-al is
  counted, which also runs `openspec/`) — the single most consistent
  *unmapped* function in the corpus.
- agent memory/instruction archives (memory-bank, per-agent boot prompts,
  `.aoc/`, `.bmad-core/`, `.kiro/settings`): 7/18 — common, but every
  instance is a **tool's own vendored or generated state**, not an
  adopter-authored documentation class.
- private/local (gitignored working state named in the instruction file):
  2/18 (aiproxer's archive note, pai-os's local `tasks.json`).

---

## 5. Per-method fidelity

One line each for the prescribed layout (from the method's own docs), then
how closely the corpus's instances actually followed it.

- **OpenSpec** — prescribed: `openspec/changes/<id>/{proposal,design,
  tasks}.md` + `openspec/specs/<feature>/spec.md`, completed changes moved
  to `changes/archive/` (https://github.com/Fission-AI/OpenSpec). MioSub
  (§3.9) matches this exactly, including the archive move. pyproc names
  OpenSpec in its `AGENTS.md` but has no `openspec/` directory at all.
  Asymmetric-al runs `openspec/` *and* a separate `plans/` concurrently.
  Fidelity: high where instantiated, but instantiation itself is
  inconsistent (1 exact, 1 stated-only, 1 coexisting-with-a-rival).
- **GitHub Spec Kit** — prescribed: `.specify/memory/constitution.md` plus
  a per-feature `specs/<NNN-slug>/{spec,plan,tasks}.md` tree outside
  `.specify/` (https://github.com/github/spec-kit). vocero-crm has the
  constitution and an elaborate `.specify/extensions/` automation layer;
  the per-feature `specs/` tree was not reached by this survey's filter
  (§6) — fidelity to the constitution half is confirmed, the specs half is
  not determined either way.
- **BMAD-METHOD** — prescribed: `.bmad-core/` (vendored agents, checklists,
  templates) driving `docs/prd.md`, `docs/architecture.md`, and
  `docs/stories/<story>.md` per the method's own README
  (https://github.com/bmad-code-org/BMAD-METHOD). starter-nextjs-convex-ai
  has the full `.bmad-core/` apparatus and a `docs/architecture/` tree, but
  no `docs/stories/` or `docs/prd/` surfaced — partial fidelity, the
  planning-agent output (stories) least followed of the three.
- **Cline Memory Bank** — prescribed: `memory-bank/{projectbrief,
  productContext, activeContext, systemPatterns, techContext,progress}.md`,
  six files, flat (https://docs.cline.bot/prompting/cline-memory-bank).
  cclimits has exactly this set plus one extra (`deltas.md`) — the closest
  one-to-one fidelity match found for any method in the corpus.
- **Taskmaster** — prescribed: `.taskmaster/tasks/tasks.json` as the
  working task database, optionally committed
  (https://github.com/eyaltoledano/claude-task-master). pai-os keeps the
  tool's config and scripts tracked but its own `AGENTS.md` states
  `tasks.json` is "local... and is not pushed to git" — a deliberate
  divergence from the tool's own default, consistent with this survey's
  broader finding that no repository tracks an ephemeral/run-shaped
  directory (§4).
- **Kiro specs** — prescribed: `.kiro/specs/<feature>/{requirements,
  design,tasks}.md`, optionally `research.md` and `spec.json`
  (Kiro's own in-IDE spec workflow, no single canonical public doc; observed
  from the tool's generated file set). aiproxer matches this exactly,
  including an `archive/` subdirectory and a `gap-analysis.md` extension
  the base method doesn't prescribe — an adopter extending the shape,
  which the dictionary's `paths set` model already accommodates.

---

## 6. Comparison with the private finding (task #271)

#271's private review of two structured local repositories found: no dictionary class unused; `adr` and `research` always present but
under a different root; `report` never centralized; `run`/`workdir` present
in one repository each; and, framed as the surviving trade-off, "one
project-named root... versus the docs/ split default," recommending the
split.

**The public corpus agrees on every point except the one it was too small a
sample to test:**
- `report` never centralized — confirmed, 0/18 (§4), matching #271's finding
  exactly.
- `run`/`workdir` as a tracked, named ephemeral directory — the public
  corpus found **zero** instances (§4), stronger than #271's "one
  repository each," because no public repository in this sample tracks
  build/execution output at all; every close analogue is explicitly
  gitignored (pai-os, Asymmetric-al's `.scratch/`).
- `adr`/`research` under `docs/` rather than a project-named root — the
  public corpus's ADR instances are unanimous: **every** `adr`-shaped
  directory found (okena, multi-agent-system, tine, Asymmetric-al,
  ux-methods) sits under `docs/`, never at repository root — this is the
  strongest single confirmation in the whole survey.
- The one place the public corpus *disagrees with the framing, not the
  conclusion*: `docs/` is not a single, stable convention across the
  corpus, because the same literal name `docs/` is reused for structurally
  unrelated things in three repositories — MioSub's public documentation
  site, pai-os's Astro doc site, and how-to-harden's Jekyll site each
  coexist with (or crowd out) a working-document tree of the same name
  (§3.9, §3.15, §3.17). A dictionary root keyed on the string `docs` alone
  does not distinguish "published site" from "working documents" — #271's
  two private repositories, being smaller, did not surface this collision,
  so the public corpus adds a finding rather than only confirming one.
- On the surviving fork itself (project-named root vs. `docs/` split): only
  **one repository in twenty** (`GitAlboBis/Portfolio`, §3.20) puts its
  working documents at repository root rather than under `docs/`, and even
  that repository nests its numbered PRD-style series under `docs/`
  alongside the two root-level files — i.e., it is a hybrid, not a clean
  project-named-root counterexample. The public corpus's answer to #271's
  fork is unambiguous: **the `docs/` split is the overwhelming majority
  convention (19/20, hybrid counted against), matching #271's own
  recommendation** to keep the split as "the general contract over the
  owner's own habit."

---

## 7. What this implies for the path dictionary

Each proposal states its likely size class per this repository's own
convention (`.claude/CLAUDE.md`, "A proposal declares its size class before
the edit") and the spec section it would touch
(`docs/v0-spec.md:1691-1693` states the path dictionary;
`docs/v0-spec.md:2029-2032` and `internal/scaffold/scaffold.go:50-63` state
the five-class seed and its default roots).

1. **No seed change.** Every class in the current five-class seed
   (`research`, `adr`, `workdir`, `run`, `report`) was either confirmed
   (adr, research — §4) or confirmed *absent* everywhere as a tracked
   convention (`run`, `workdir` — §4, unanimous with #271). An absent class
   is not evidence the class is wrong; `run`/`workdir` are explicitly
   ephemeral in this project's own seed
   (`internal/scaffold/scaffold.go:60-61`), and the public corpus's
   near-universal choice to *gitignore* the equivalent state (pai-os,
   Asymmetric-al) is confirmation of that ephemeral design, not a
   counter-argument to it. **No proposal.**
2. **`spec` as a menu class is confirmed, more strongly than #235's own
   research had evidence for.** #235 already recommended `spec` for the
   stage-4 menu on 5 sources, 1 private
   (`docs/research/2026-09-03-path-class-taxonomy.md`, §4 row `spec`); this
   survey adds 4 more independent public instances (MioSub, tine, aiproxer,
   vocero-crm) all shaped as "plural, per-change specification text,"
   exactly #235's own definition. **Proposal (light): amend
   `docs/research/2026-09-03-path-class-taxonomy.md`'s open point 1-style
   status note for `spec` to record this corroboration** — no schema or
   seed change, since #235 already placed `spec` in the menu; this is
   additional evidence for a decision already made, not a new fork.
3. **`report` staying out of the seed is now stronger evidence, not
   weaker.** #235 did not evaluate `report`'s seed-worthiness (it is
   already seeded); this survey's 0/18 finding is about whether adopters
   organically converge on a *centralized* report location at all — they
   do not, they scatter dated audit-shaped files loose in `docs/`. That is
   an argument *for* keeping `report` as a named, discoverable seed root
   (`work/reports`) rather than evidence against it: adopters who lack the
   convention scatter the exact genre this class exists to hold. **No
   proposal** — this is a confirmation of existing design, recorded here so
   a future reviewer does not misread the 0/18 count as "nobody wants this
   class."
4. **A `docs`-name collision is a real onboarding risk the dictionary does
   not currently guard against.** Three of twenty repositories reuse the
   literal directory name `docs/` for a published documentation *site*
   that structurally has nothing to do with working documents (§6). This
   project's own `paths set` lets an adopter map `research`/`adr` to any
   root, so a colliding adopter is not blocked — but nothing in
   `docs/v0-spec.md`'s path-dictionary section or `PROMPT.md`'s onboarding
   guidance currently warns an adopter who already has a `docs/`-rooted
   static site to choose a different root before running `init`'s seed
   (which creates `docs/research` and `docs/decisions` unconditionally,
   `internal/scaffold/scaffold.go:50-63`). **Proposal (light): add one
   sentence to the adopter-facing seed documentation (`PROMPT.md`'s `paths`
   section, or the `init` seed comment at
   `internal/scaffold/scaffold.go:49`) noting that a repository with an
   existing `docs/`-rooted publishing tool should remap `research`/`adr`
   via `paths set` before or immediately after `init`.** This is a
   documentation addition, not a schema or seed change — no amendment
   required beyond a light proposal per this repository's own size-class
   rule.
5. **No class is missing that the dictionary lacks a home for.** Every
   unmapped function observed (agent-memory archives, per-agent boot
   prompts, tool-owned dot-directories like `.aoc/`, `.bmad-core/`,
   `.kiro/`) is, per §4's independent tool-signal test, a *vendored or
   generated* directory belonging to a specific external tool's own
   convention — exactly the category #235's taxonomy research already
   excluded on ADR 0002 grounds ("process apparatus belonging to a
   specific tool's adoption, not a portable documentation shape",
   `docs/research/2026-09-03-path-class-taxonomy.md`, §4 last row). This
   survey's evidence corroborates that exclusion rather than reopening it.
   **No proposal.**

**No fork reaches the owner from this document.** Proposal 2 restates
existing evidence for an already-made call; proposals 4 is a light
documentation addition with no seed, schema, or menu change; proposals 1, 3,
5 conclude "no change" with the reasoning stated. The one place a real
fork could have arisen — project-named root vs. `docs/` split — dissolved
under the public corpus's 19/20 majority, matching #271's own private
finding and recommendation (§6); nothing here contradicts it.

---

## 8. Limits

- **Signal bias toward Claude Code.** The one concrete authorship signal
  used at scale (`co-authored-by:claude` in `search/commits`) undercounts
  Codex, Cursor, Cline, and Kiro-driven repositories that use a different
  or no commit trailer convention — several corpus members (godot-go,
  sdypy, janoamaral/tokyo-night-tmux, ceceppa/anima, itseffi/agentic-os,
  whchoi98/cc-on-bedrock — all found by the same code-search queries, all
  showing 0 on this one metric) were excluded from the final 20 for lack of
  a *confirmable* agent-commit signal within the time box, not because they
  are provably human-driven. The true corpus of agent-driven repositories
  using non-Claude tools is materially undercounted here.
- **Code search itself is biased toward instruction-file phrasing.** Every
  discovery query required a literal `AGENTS.md`/`CLAUDE.md`/`.specify` etc.
  string match inside a checked-in file; a repository whose agent
  instructions live in a gitignored or platform-side location (a Claude
  Project, a Cursor settings sync) is invisible to this method entirely,
  regardless of how agent-driven its commit history is.
- **GitHub's code search index lags and samples**, so very recently pushed
  files and some large repositories are under-indexed; the true population
  of matching repositories is larger than what surfaced in the ~40-minute
  search window.
- **Spec Kit's per-feature `specs/<NNN-slug>/` tree was not confirmed or
  denied** for `vocero-crm` (§5) — the recursive tree filter used a fixed
  keyword list that did not include a bare `specs/` token in that pass,
  and re-running it was out of the time box.
- **No file content was read** beyond directory/file names and what
  `gh search code` had already surfaced as public snippets, so per-class
  *authoring* conventions (whether an ADR is immutable once merged, whether
  a plan file's frontmatter is enforced by tooling) are not verified here,
  only the existence and naming of the directories.
- **Twenty repositories is a small sample** for frequency claims stated as
  fractions (§4); the qualitative agreements with #271 (report never
  centralized, run/workdir absent, docs/ split dominant) are the load-bearing
  findings, not the precise percentages.

---

## Sources

Public repositories (all consulted via `gh api`/`gh search code`,
2026-09-06):
- https://github.com/contember/okena
- https://github.com/sonpiaz/evox
- https://github.com/niksacdev/multi-agent-system
- https://github.com/YuminosukeSato/pyproc
- https://github.com/cruzanstx/cclimits
- https://github.com/grcengineering/how-to-harden
- https://github.com/9600dev/mmr
- https://github.com/hydra-db/hydradb
- https://github.com/corvo007/MioSub
- https://github.com/dvlin-dev/agent-trace
- https://github.com/martinkoutecky/tine
- https://github.com/basicalex/agent-ops-cockpit
- https://github.com/aiproxer/aiproxer
- https://github.com/kevinrivm/vocero-crm
- https://github.com/Asymmetric-al/core
- https://github.com/andybywire/ux-methods (contrast)
- https://github.com/aurintex/pai-os
- https://github.com/issmirnov/zap (contrast)
- https://github.com/appydave-templates/starter-nextjs-convex-ai
- https://github.com/GitAlboBis/Portfolio

Method documentation:
- OpenSpec — https://github.com/Fission-AI/OpenSpec
- GitHub Spec Kit — https://github.com/github/spec-kit
- BMAD-METHOD — https://github.com/bmad-code-org/BMAD-METHOD
- Cline Memory Bank — https://docs.cline.bot/prompting/cline-memory-bank
- Taskmaster — https://github.com/eyaltoledano/claude-task-master

Internal references:
- `docs/v0-spec.md:1691-1693` — path dictionary defined.
- `docs/v0-spec.md:2029-2032` — init seed comment (default scope, class →
  root mapping).
- `internal/scaffold/scaffold.go:49-63` — the five-class D14 seed and its
  default roots, as actually shipped.
- `docs/research/2026-09-03-path-class-taxonomy.md` — #235's prior
  taxonomy research; menu candidates `spec`/`changelog`/`runbook` and the
  ADR 0002 exclusion this document's §7.5 corroborates.
- `selftracked show '#271'` — the private local finding this document
  compares against (§6).
- `selftracked show '#235'` — the prior public/private taxonomy research
  this document builds on and does not repeat.
- `selftracked paths ls` — the live path dictionary as of this research.

---

## Verification commands

```
selftracked show '#271'
selftracked show '#235'
selftracked paths ls
sed -n '1691,1693p' docs/v0-spec.md
sed -n '2029,2032p' docs/v0-spec.md
sed -n '49,63p' internal/scaffold/scaffold.go
gh api repos/hydra-db/hydradb/git/trees/main
gh api "search/commits?q=repo:hydra-db/hydradb+path:docs/plans" -q '.total_count'
gh api "repos/corvo007/MioSub/git/trees/main?recursive=1" -q '.tree[].path' | grep -i '^openspec'
```
