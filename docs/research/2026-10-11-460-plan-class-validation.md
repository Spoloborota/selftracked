# #460 validation: should the tracker have a `plan` document class?

Dated 2026-10-11. Validates option B of
`docs/research/2026-10-10-460-artifact-classes-for-agentic-development.md`
(opt-in `plan` class, no schema change). Repository facts are cited
`path:line` or by command; the binary built from the working tree at HEAD
564dcb9 was used in scratch git repositories under `${TMPDIR}/q3/` (never the
live tracker).

## 1 Answer

- Mechanically, option B works with no code change: a `plan` class
  registered by `strk paths set plan <root>` is accepted by `link`, `show`,
  `epic show`, `verify` (R2, R3), `stale`, `paths move --with-files` and
  `link archive` (section 2).
- The need is thin. Six plan-like documents exist among 267 tracked files in
  `docs/research` (about 2 percent); three of the six are not linked to
  anything, and the three that are linked are grounding on their epic, one of
  them also evidence on a task (section 3). The real recurring problem is not misfiling but supersession:
  three successive plans each override parts of the previous, in prose
  only. A class does not address that.
- Discoverability is the weak point: nothing a fresh agent reads mentions
  document classes except the verb list (section 4). An opt-in class is
  invisible unless the contract or the root's README names it.
- None of Spec Kit, OpenSpec, Kiro, BMAD, Agent OS has an artifact called
  "plan" that is order of work across stories, except Agent OS's
  `roadmap.md` (project level). "Plan" in the others means technical design
  or a per-ticket working file (section 5).
- Recommendation: option C+ (do nothing structural now; one README line that
  says plans are filed under `research` and how to link them), keep B as a
  ready, zero-cost fallback. Section 7.

## 2 Experiment

Setup: `strk init` in a fresh git repo; seeded classes were adr, report,
research, run, workdir (no plan). Commands and observed results:

| step | command | result |
|---|---|---|
| register | `strk paths set plan docs/plans` (dir absent) | accepted; stderr warning `plan root "docs/plans" does not exist (R2 reports it until it does)` |
| list | `strk paths ls` | `plan -> docs/plans` listed beside the seeded classes |
| link, epic | `strk link epic:demo plan:2026-10-11-order.md --role home` | `linked ... (home)` |
| link, story | `strk link epic:demo/S1 plan:... --role grounding`, `epic:demo/S2 ... --role output` | both accepted (a story ref must be `S1`, not `1`; `epic:demo/1` is refused with "story id must be S<number>") |
| link, task | `strk link 1 plan:... --role grounding` | accepted |
| show | `strk show plan:2026-10-11-order.md` | `linked: #1:grounding epic:demo:home epic:demo/S1:grounding epic:demo/S2:output` |
| epic show | `strk epic show demo` | prints the three artifact lines, each under its story or the epic, with the role; the plan is not distinguished from any other artifact |
| verify | `strk verify` | `0 violation(s), 2 advisory` (only the R11 hook warnings of a scratch repo) |
| stale | edit the plan file, `strk stale` | prints `docs/plans/2026-10-11-order.md` (task #1 linked to it is OPEN) |
| move | `strk paths move plan docs/roadmaps --with-files` | `plan: docs/plans -> docs/roadmaps`; git saw a rename; links resolved unchanged; `verify` 0 violations |
| missing file | delete the plan file, `strk verify` | 1 violation (R3, non-archived artifact of a non-ephemeral class must resolve) |
| archive | `strk link archive plan:p.md` | refused `live-home` while it is an epic's home; with `--force` accepted; `epic show` then prints `(grounding, archived)` and `(home, archived)` |
| unknown class | `strk link epic:demo foo:x.md --role evidence` | `no registered root for class "foo" ...; run strk paths set` (does not list the classes that do exist) |

Awkward points observed (not code defects, design friction):

1. Role choice is convention: three roles fit (`home`, `grounding`,
   `output`) and the tracker cannot say which is right; `epic show` prints
   one plan under three headings when it is both home and grounding.
2. An empty class root is not tracked by git. After the last file was
   `git rm`-ed the directory vanished and `verify` raised
   `FAIL R2: path root "docs/plans" (plan) does not exist`. A registered
   opt-in class therefore needs a tracked README in its root, as
   `docs/research/README.md` does. A fresh clone of a repo whose plan root
   held only untracked files would fail R2 the same way.
3. `paths set` only warns when the root is missing; the failure arrives later
   at verify.
4. The earlier document's open question, whether any verb renames a single
   artifact (`docs/research/2026-10-10-460-artifact-classes-for-agentic-development.md:264-265`),
   is answered for whole roots only: `paths move --with-files` works; there
   is no per-file rename in the verb list (`strk --help`). Moving this
   repository's six plans out of `research` would need unlink-and-link per
   file or leaving old links in place.
5. A mistake of mine in the scratch repo (checking out the dump) produced a
   `diverged` refusal; unrelated to the class, noted only because it
   explains one aborted run.

## 3 Real need in this repository

Plan-like documents in `docs/research` (titles read from the files):

| file | what it is | linked in tracker |
|---|---|---|
| `2026-07-18-spec-to-execution-planning.md` | web research on handing a spec to agents; its header says it "does not itself constitute that plan" (`:5-7`) | not found by `strk show` |
| `2026-09-08-critic-round-plan.md` | plan | `#277:grounding` |
| `2026-09-28-s3-application-plan.md` | plan, S3 | `#380:evidence`, `epic:plugin-implementation:grounding` |
| `2026-09-28-s3-plan-outside-risks.md` | validation of risks named after the plan; research, not a plan | not found |
| `2026-10-03-plugin-epic-plan.md` | "order of work", supersedes the order section of the S3 plan (`:7-9`) | `epic:plugin-implementation:grounding` |
| `2026-10-04-plugin-epic-plan-after-the-s4-split.md` | "order of work", supersedes steps 4 and 5 of the 10-03 plan (`:6-9`) | `epic:plugin-implementation:grounding` |

So four true plans (not six: two of the six listed by the earlier document are
research about planning).

What went wrong in practice: an agent opening epic `plugin-implementation`
(`strk epic show plugin-implementation`) sees three plan documents, all
`grounding`, with no machine-readable order or "current" marker; the
current order is the 10-04 plan overlaid on 10-03 overlaid on 09-28, found
only by reading each document's first lines. A `plan` class would put them
in one folder but leave exactly this unchanged; supersession would still
need the task `supersedes` relation (tasks only) or prose. The 2026-10-03
plan itself says the order lives in the tracker, "this document does not
restate [the records]" (`:5-8`), consistent with the earlier research that
the plan is narrative over data the tracker holds (`:154-159`).

Verdict: tidiness, not a prevented failure. No evidence in these files of an
agent missing a plan because it sat under `research`; all linked plans were
reachable through `epic show`. I did not read session transcripts, so
"never missed" is not established.

## 4 Discoverability

- `strk prime` output (run in this repo) names epics and next stories; it
  does not mention path classes. The same in the scratch tracker.
- The agent contract `plugin/skills/selftracked/references/PROMPT.md:321`
  lists `paths ls` / `paths set` as verbs; `:440` tells the agent to write
  durable prose "under the class roots the path dictionary names, `strk
  paths ls`". So an agent would find `plan` only if it runs `paths ls`
  and the class exists. No text says which kinds of document belong to which
  class, and `link` lists roles but not classes (`strk help link` output
  above).
- Therefore an opt-in `plan` class is found in two ways only: the agent runs
  `paths ls` unprompted, or the root's README / project instructions say so.
  Seeding it at `init` would put it in `paths ls`, which is the one surface
  every contract already tells agents to read. That is the only real
  advantage of option A over B, and it is an argument about discoverability,
  not about need.
- An agent asked to "write the plan" and finding no `plan` class would, per
  the unknown-class error above, either `paths set` its own (which the
  contract permits at `PROMPT.md:321`) or file under research; both end
  well-formed, since R2/R3 are class-generic.

## 5 What the methodologies keep (official sources)

| method | what the official source says | order-of-work "plan"? |
|---|---|---|
| Spec Kit | `plan-template.md`: sections Summary, Technical Context, Constitution Check, Project Structure, Complexity Tracking; the plan "is filled in by" the plan command and does not create `tasks.md`; `spec-driven.md` layout: `specs/003-chat-system/{spec.md, plan.md, research.md, data-model.md, contracts/, quickstart.md, tasks.md}`, plan = "A detailed implementation plan with technology choices and rationale" | No: plan is technical design; order is `tasks.md` |
| OpenSpec | change = `proposal.md`, delta `specs/`, `design.md`, `tasks.md`; docs state "Detailed execution plans (those belong in `design.md` or `tasks.md`)"; completed changes in `changes/archive/` | No plan artifact at all |
| Kiro | a spec is `requirements.md`, `design.md`, `tasks.md`; tasks.md "provides a detailed implementation plan"; no separate plan file | Order lives in tasks.md |
| BMAD (current docs) | `tickets.toml` per initiative/epic listing stories "in build order"; per-story `story-<slug>-plan.md` with acceptance criteria and build status; change proposals `change-<slug>.md` | A per-ticket working plan, not a cross-story order document; order is in `tickets.toml` (data) |
| Agent OS | `/plan-product` writes `agent-os/product/{mission.md, roadmap.md, tech-stack.md}`; roadmap = "Phased development plan with prioritized features", used by `/shape-spec` to sequence | Yes, closest: project-level `roadmap.md` |
| OpenAI ExecPlan | `PLANS.md` pointed to from `AGENTS.md`; living document with Progress, Decision Log, Plan of Work, Concrete Steps; "an arbitrary term, Codex has not been trained on it" | Per-task living plan |

URLs: https://raw.githubusercontent.com/github/spec-kit/main/templates/plan-template.md ;
https://raw.githubusercontent.com/github/spec-kit/main/spec-driven.md ;
https://raw.githubusercontent.com/Fission-AI/OpenSpec/main/docs/concepts.md ;
https://kiro.dev/docs/specs/ ;
https://docs.bmad-method.org/plan/break-work-into-stories-and-track-it/ ;
https://buildermethods.com/agent-os/product-planning ;
https://developers.openai.com/cookbook/articles/codex_exec_plans .
The Spec Kit README and BMAD front page did not name file paths (fetch result
said so), so those two rest on the template and sub-pages above.

Reading: the word "plan" is overloaded. In the two methods with the strongest
claim on the word (Spec Kit, ExecPlan) it means a design or a per-task
procedure. The order-of-work meaning is carried by `roadmap` (Agent OS) or by
data (`tasks.md`, `tickets.toml`). The earlier document's claim that `plan`
"has the strongest prior" (`...-agentic-development.md:231-232`) holds for
the word, but the prior points toward a design document, the opposite of this
repository's use. That is a naming risk for option B: an agent that finds a
`plan` class may file technical designs there.

## 6 Options re-weighed

| option | cost | what it buys | verdict |
|---|---|---|---|
| A seed `plan` at init | amendment, spec/init/tests/docs (earlier doc `:168-179`); no class delete (`docs/v0-spec.md:3498`) | discoverability through `paths ls` | rejected: freezes a contested name into every adopter |
| B opt-in `plan`, `paths set` | one dictionary row, a README, six relinks here | folder separation of four plans | works (section 2) but buys tidiness only; needs a tracked README to avoid R2 on empty root |
| C nothing, one README line | one line in `docs/research/README.md` | none structural | cheapest, fully reversible |
| D link role `plan` | schema bump, three CHECKs | verify rule / `epic show` could surface plans | not justified: no rule asked for it |
| F (new) a "current" marker, not a class | a `supersedes`-style pointer or a status line at the top of each plan; for epics, linking only the current plan | addresses the observed problem (three layered plans) | worth a separate look; outside #460's scope; the existing `supersedes` relation is task-to-task only (`strk rel add` help; not re-read here) |
| G name it `roadmap` rather than `plan` | same as B | matches Agent OS, avoids Spec Kit's design meaning | only if B is chosen |

## 7 Recommendation and why

1. Do not seed (A) and do not add a role (D): no evidence of need beyond one
   repository, and the repository's own standing principle prefers the most
   general contract over one shaped by a single user (CLAUDE.md, "Decision
   forks").
2. Choose C now: add to `docs/research/README.md` a sentence that order-of-work
   documents are filed there, linked to the epic as `grounding`, and that the
   newest one names what it supersedes in its first lines (the 10-03 and
   10-04 plans already do this). Cost: one line; undoes itself.
3. Keep B as the fallback if plans start to crowd research or an adopter
   asks: it has been shown to need no code, but if used, name the class
   `roadmap` or `plan` with a README that says "order of work, not design",
   and ship a tracked README in the root (section 2, point 2).
4. The observed real problem (layered, un-ranked plans) belongs to a
   separate question (F), not to the class.

## 8 Not checked

- Session transcripts: whether any past agent failed to find a plan; only
  tracker links and file headers were read.
- Whether `openspec/README.md` treats an opt-in class list as normative
  (still open from the earlier document, `:259-260`).
- `rel add` / `supersedes` semantics for artifacts: not re-read; the
  statement that it is task-to-task rests on the earlier research and the
  verb list.
- Agent OS's `roadmap.md` is from the product-planning page; v3 layout
  differences were not confirmed (the concepts page described only
  standards).
- Spec Kit README and BMAD docs front page named no file paths, so layout
  claims for those two rest on sub-pages.
