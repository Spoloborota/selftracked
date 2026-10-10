# #460: artifact classes for agentic development — options

Dated 2026-10-10. Question: which durable artifact kinds do the common agentic
methodologies keep, which of them does the path dictionary lack, and how should
a "plan" class bound to stories (first candidate) and a "specification" class
(second) enter selftracked. Repository evidence is cited `file:line` against
`docs/v0-spec.md` (working tree at HEAD e7bfa61); web evidence by URL.

## 1 Answer

- The dictionary seeds five classes; only `research` and `adr` are durable,
  dated or numbered, and citable from a worklog gate entry. A plan, an order of
  work, a spec or a story file has no class of its own, so plans sit in
  `docs/research/` (six plan documents there today).
- Every methodology surveyed keeps the same four durable kinds: a
  project-wide principles/product document, a per-feature or per-change
  spec, a plan/design, and a task list; decisions are kept by only some
  (BMAD architecture, OpenSpec design, selftracked's `adr`). Of the task
  lists and stories, selftracked already stores them as database rows
  (tasks, stories with `dod`), so a file kind for them would duplicate state.
- The gap that is real is exactly one: a durable, non-research home for
  order-of-work and per-epic plan documents. A spec class is a weaker case:
  selftracked's own spec lives in `docs/` and is not a per-feature artifact.
- Nothing needs a new link role: a plan linked to a story fits `grounding`
  (input) or `output`, or `home`. A new role is only warranted if a verify
  rule must tell plans from other artifacts, and none does today.
- Recommended: option B below (register `plan` as a documented opt-in class
  and use this repository as its first adopter), no schema change; revisit a
  seeded class only if adopters ask for it.

## 2 The repository today

Seeded classes (`strk paths ls` on this repository, which has re-rooted the
seed from `.selftracked/...` to repository paths):

| class | root here | ephemeral |
|---|---|---|
| research | docs/research | no |
| adr | docs/decisions | no |
| workdir | work | yes |
| run | work/runs | yes |
| report | work/reports | no |

- Dictionary table: `docs/v0-spec.md:2548-2554` (`ephemeral INTEGER ... CHECK
  (ephemeral IN (0,1))`, `PRIMARY KEY (class, scope)`). The seed comment is at
  `docs/v0-spec.md:2568-2572` (research, adr, workdir ephemeral, run
  ephemeral, report); it says additional classes "are added by the adopter via
  `paths set`" (`:2572-2574`). A class has exactly two properties: a root and
  `ephemeral`; there is no per-class rule, naming, or role binding.
- Closed role vocabulary, a CHECK constraint on three tables, same ten values:
  `home, origin-research, evidence, grounding, decision-package, adr,
  workdir, output, report, run` — `task_artifacts` `docs/v0-spec.md:2795-2802`,
  `epic_artifacts` `:2803-2811`, `story_artifacts` `:2813-2822`. Adding a value
  rewrites three CHECKs, so it is a schema version bump (the schema is at
  version 4 per spec 3.219, commit 7093c96; whether a later bump is already
  planned was not checked).
- Roles are not bound to classes: any role may link any class. The
  link-role/class pairing is convention only (`docs/research/README.md`
  suggests `origin-research|evidence|grounding` for research; the adr README
  `adr` role for adrs).
- Story bindings: `story_artifacts` keyed `(epic, story, artifact)`
  (`docs/v0-spec.md:2813-2822`); the comment after the tables says inputs are
  `grounding/origin-research/evidence`, outputs `output/report/adr`
  (`:2830-2831`). Reachable by `link epic:SLUG/SID <ref> --role R`
  (`docs/v0-spec.md:3493`) and printed by `epic show`. `stories` carries
  `status`, `dod`, `blocked` only (`:2708-2718`): no plan or spec column.
- What the rules check (`docs/v0-spec.md:3711-3722`): R2 every dictionary root
  exists; R3 every non-archived artifact of a non-ephemeral class resolves on
  disk; R13 (advisory) standalone OPEN tasks with no live `home`. All are
  class-generic: no rule reads a class name, so a registered `plan` class
  gets R2 and R3 for free and nothing more.
- `link` refuses a path outside the class root and, for non-ephemeral classes,
  a missing file (`docs/v0-spec.md:3493`).
- `work/README.md`: scratch, "nothing here is a durable record"; the opt-in
  list it names is `runbook`, `guide`, `rfc`, `src`, `external` ("not
  pre-registered"). `plan` and `spec` are not on it. Git tracks only README
  files under `work/`; real contents are in gitignored `work/local/` (from the
  task note of #460, not re-verified here).
- Where plans live: `ls docs/research | grep -i -E 'plan|order'` returns 8
  names; six are plans (2026-07-18-spec-to-execution-planning,
  2026-09-08-critic-round-plan, 2026-09-28-s3-application-plan,
  2026-09-28-s3-plan-outside-risks, 2026-10-03-plugin-epic-plan,
  2026-10-04-plugin-epic-plan-after-the-s4-split); the other two
  (2026-10-01-dump-rebuild-fk-order, 2026-10-07-approval-record-open-order-options)
  match on "order" for other reasons. The directory holds 259 entries in
  total, so plans are about 2 percent of it. `docs/research/README.md` calls
  the class "the evidence base".
- Decisions: `adr` class, numbered, immutable (`docs/decisions/README.md`);
  change proposals sit under `openspec/changes/` (CLAUDE.md non-negotiable 1),
  which is not a dictionary class at all.

## 3 What the methodologies keep

Sources are third-party summaries unless stated; official repositories were
not read directly (see section 7).

| Method | Artifact kind | File / dir convention | Lifecycle |
|---|---|---|---|
| GitHub Spec Kit | principles | `.specify/memory/constitution.md` | durable, project-wide |
| | feature spec | `specs/<NNN-feature>/spec.md` (some setups `.specify/specs/`) | per-feature, durable |
| | plan | `specs/<feature>/plan.md` (+ `research.md`, `data-model.md`, `contracts/`, `quickstart.md`) | per-feature |
| | task list | `specs/<feature>/tasks.md`, checkboxes | per-feature, working |
| Kiro | spec | `.kiro/specs/<feature>/requirements.md` (user stories, EARS) | per-feature |
| | design | `.kiro/specs/<feature>/design.md` | per-feature |
| | tasks | `.kiro/specs/<feature>/tasks.md` | per-feature, working |
| | steering | `.kiro/steering/*.md` | durable, project-wide context |
| OpenSpec | current specs | `openspec/specs/<capability>/spec.md` | durable, living |
| | change | `openspec/changes/<id>/{proposal.md,design.md,tasks.md,specs/}` | per-change, then archived |
| | archive | `openspec/changes/archive/YYYY-MM-DD-<name>/` | durable history |
| BMAD-METHOD | PRD, architecture | `docs/prd.md`, `docs/architecture.md`; older layout shards to `docs/prd/`, `docs/architecture/` | durable |
| | epics and stories | epic files, one file per story; sprint state in `sprint-status.yaml` (newer layout) | per-epic / per-story |
| | per-epic tech context | generated just in time per epic | ephemeral-ish |
| Agent OS | product | `agent-os/product/{mission,roadmap,tech-stack}.md` | durable |
| | standards | `agent-os/standards/` (+ `index.yml`) | durable |
| | spec | `agent-os/specs/<dated-feature>/` | per-feature |
| OpenAI Codex ExecPlan | plan | `PLANS.md` template, plan files per task, pointed at from `AGENTS.md` | per-task, "living document" |
| Conventional | decisions | ADRs, `docs/adr/NNNN-*.md` | durable, immutable |

URLs: Spec Kit https://docs.plannotator.ai/frameworks/github-spec-kit.md and
https://www.mintlify.com/github/spec-kit/advanced/templates · Kiro
https://docs.plannotator.ai/frameworks/kiro-specs.md and
https://horadecodar.com.br/kiro-spec-driven-development/ · OpenSpec
https://openspec.dev/docs/glossary and https://openspec.dev/docs/getting-started
· BMAD https://docs.bmad-method.org/cs/plan/break-work-into-stories-and-track-it/
and https://tessl.io/registry/tessl/npm-bmad-method/files/docs/guides/planning-phase.md
· Agent OS https://buildermethods.com/agent-os/concepts and
https://github.com/buildermethods/agent-os/discussions/310 · ExecPlan
https://developers.openai.com/cookbook/articles/codex_exec_plans .

Observed patterns: (1) the unit is per-feature or per-change, a folder, not a
single global file; (2) "plan" in Spec Kit means technical design for a
feature (`plan.md`), while in Agent OS and BMAD the order-of-work kind is
`roadmap.md` / sprint status, and in ExecPlan it is a per-task living plan:
the word is overloaded; (3) the tasks and stories kinds are checklists or
files in every method, whereas selftracked keeps them as rows; (4) only
OpenSpec has an explicit archive step, matching selftracked's `archived`
artifact flag.

## 4 Mapping and gaps

| Methodology kind | selftracked today | Verdict |
|---|---|---|
| project principles / constitution / steering | CLAUDE.md, the spec, ADRs | covered outside the dictionary (instruction files); no class |
| PRD / mission / product | spec, README | not tracked-artifact material for a tool whose subject is the tracker itself; an adopter can use `rfc`/`guide` |
| feature spec / requirements | `docs/v0-spec.md`; change proposals in `openspec/changes/` | gap only for adopters with per-feature specs; opt-in `spec` |
| design / architecture / ADR | `adr` (decisions), `research` (analysis) | covered |
| plan, roadmap, order of work | `research` (misfiled), `workdir` (ephemeral) | the real gap |
| tasks / task list | tasks, stories, `rel` edges, `dod` | covered by rows |
| stories | `stories` rows + `story_artifacts` | covered by rows; a story file would duplicate `dod` |
| sprint / status | `strk prime`, `STATE.md` | covered by verbs |
| reports, run output | `report`, `run` | covered |
| archive of finished changes | `archived` flag, `link archive` | covered |

The only kind that needs a durable, non-ephemeral, non-research home and has
no existing row-based equivalent is the plan. Plans are prose that explain
order, rationale and exit criteria across several stories; the tracker holds
the order itself in `rel` edges and story status, so a plan document is
narrative over data the tracker already has (the research rule "durable
documents never duplicate state a verb can print", CLAUDE.md Conventions).

Story binding for a plan needs no new mechanism: `link epic:SLUG/SID
plan:<relpath> --role grounding` for a plan a story reads, `--role output`
for one it produces, `--role home` for the plan that narrates it. For the
epic level, `epic_artifacts` with `home`.

## 5 Options

**A. Seed `plan` (and maybe `spec`) as classes in `init`.**
- Schema change: no (a dictionary row is data); but the seed is normative text
  (`docs/v0-spec.md:2568-2574`, §9 init, the contract `PROMPT.md`, init tests,
  every doc stating "five classes", `work/README.md`: "The seed is deliberately
  minimal (five classes)").
- Files touched: spec §5.2/§9, init code and seed test, plugin init skill,
  READMEs, this repository's dictionary and its `docs/` layout.
- Migration: existing trackers do not gain the row; they must `paths set`.
  Inconsistent seeds across adopters.
- Reversibility: poor; a seeded class in many adopted repositories cannot be
  removed (the dictionary has no delete, `docs/v0-spec.md:3498`).
- Size class: a full amendment with review round (CLAUDE.md non-negotiable 1).

**B. Opt-in documented classes (`plan`, later `spec`), registered by the
adopter with `paths set`; this repository registers `plan` first.**
- Schema change: no.
- Files touched: `work/README.md` opt-in list (add `plan`, `spec`) or better a
  short section in the agent contract `PROMPT.md`; this repository's
  dictionary row (`strk paths set plan docs/plans`) and one new README under
  the root; moving the six plan documents with `git mv` plus relinking
  (artifact rows have no relpath rewrite verb except `paths move` of a whole
  root, so a per-file move means unlink and link, or leaving history in
  place). Spec text only if the amendment flow treats the opt-in list as
  normative; it lives in `work/README.md`, which is not the spec.
- Migration: none for adopters; here, six links.
- Reversibility: high; `paths set` can re-root; a class cannot be deleted but
  an unused row is harmless.

**C. Nothing: keep plans as `research`, tighten the research README to say
plans are included, and rely on link roles.**
- Schema: no. Files: one README line. Reversibility: total.
- Cost: the dilution named in #460 stays; the research class stays the
  only citable durable class, so every new kind lands there.

**D. B plus a new link role `plan` (and possibly `spec`) in the closed
vocabulary.**
- Schema change: yes. Three CHECK lists change (`docs/v0-spec.md:2795-2822`),
  a schema version bump with migration and dump-format handling, importer and
  loader validation, tests, `link` usage text, spec §5.8 and §6.
- Benefit: a verify rule could require "a story that is READY has a `plan`
  link", or `epic show` could print the plan first. No such rule is asked for.
- Reversibility: poor; vocabulary values cannot be removed from existing dumps
  without a migration.

**E. B plus a story-file class (BMAD-style one file per story).**
- Duplicates `stories.dod` and worklog (state in two places); not
  recommended.

## 6 Recommendation and why

Option B now; keep D in reserve.

- The evidence of a gap is one kind (plan), six documents, in one repository
  (as of HEAD e7bfa61). The most general contract (CLAUDE.md "decision
  forks": prefer the most general contract over one shaped by a single pilot)
  is the generic dictionary mechanism that already exists; seeding (A) shapes
  the contract to this repository's habit.
- B costs no schema version and no migration, is reversible, and tests the
  naming on real use before it is frozen into the seed. The class properties
  available (root, ephemeral) are exactly what a plan needs: durable, so
  R3 requires it to resolve.
- Role: use `grounding` (read by a story) and `home` (narrates it). Add a role
  only when a verify rule needs to tell plans apart; nobody has asked.
- Naming: `plan` has the strongest prior (Spec Kit `plan.md`, ExecPlan
  `PLANS.md`, Agent OS `roadmap.md`); `spec` is likewise
  universal (Spec Kit `spec.md`, OpenSpec `specs/`). A model asked to "write
  the plan" will already look for `plan`. Caveat: Spec Kit's `plan.md` is a
  technical design, so the class note must say "order of work and rationale
  across stories, not a design"; designs stay `adr`/`research`. The
  ExecPlan cookbook itself says the term is arbitrary and not trained on, so
  the prior is for the word, not a file format.
- `spec` only when an adopter has per-feature specs; this repository's own
  spec and `openspec/changes/` are handled by their own flow.
- Whether the owner wants the amendment path for B: the opt-in list is in
  `work/README.md`, not the spec, so B may need no amendment; the owner should
  rule on whether a documented opt-in list counts as normative.

Cost of the plan-class candidate in detail (class + role + verify rule):
class = one `paths set plan <root>` row (non-ephemeral) plus a README; role =
none new (`grounding`/`home`/`output`); verify rule = none new, R2/R3 apply
automatically. A rule "READY story has a plan link" would be new, advisory,
and would be a spec amendment and, if tied to a role, a schema bump; it is
not recommended before the class has been used.

## 7 Not checked

- Official repositories and docs of Spec Kit, Kiro, BMAD, OpenSpec, Agent OS
  were not read; the table rests on search summaries and third-party pages,
  which disagree in places (Spec Kit `specs/` vs `.specify/specs/`, OpenSpec
  `design.md` location, BMAD layout by version).
- Whether schema version 5 is already planned (for a free-riding role change).
- Whether the seed and the opt-in list are normative for the amendment flow
  (`openspec/README.md` not read).
- The tracked-versus-gitignored state of `work/` is quoted from the #460
  task note, not re-run; no link or artifact counts were read from the
  database.
- Whether `paths move` or any verb can rename a single artifact's relpath
  (assumed not; not tested).
