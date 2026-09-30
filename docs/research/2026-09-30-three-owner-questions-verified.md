# Three owner questions: recommendations checked before the ruling

**Question.** Three tasks waited in IN-REVIEW for the owner: #388 (the
plugin skills' command names), #353 (whether `ready` lists tasks of a
non-ACTIVE epic) and #354 (whether anything checks that an accepted,
unapplied proposal's Before text still exists). On 2026-09-30 the owner
asked for each to be decided by the main session's recommendation, after
separate agents had checked that recommendation and looked for a better
option. Each question went to one fresh-context researcher with the
recommendation stated as the hypothesis to attack; every finding below was
re-checked in the main session against the cited source. Counts are as of
dump `d22635c527ab`, before this ruling filed #389.

## #388 — the plugin skills' command names

**Recommendation under test:** the adoption skill `init-tracker`, the
working-loop skill `work`.

- **What decides the command.** Claude Code's skills reference
  (<https://code.claude.com/docs/en/skills>, read by the researcher and
  again by the main session on 2026-09-30): "In a plugin
  skill, the frontmatter `name` replaces the directory name in the last
  segment of the command, so `my-plugin/skills/review/SKILL.md` with
  `name: fancy` becomes `/my-plugin:fancy`. The bare `/fancy` also invokes
  the skill unless another command already uses that name." The directory
  name is therefore not load-bearing, and every skill name also claims a
  bare, un-namespaced command.
- **Fork F4 over-read the shape ruling.** F4 kept the working-loop skill
  named like the plugin because the owner's published plugin names its
  skill that way (`docs/research/2026-09-28-s3-application-plan.md:65-69`).
  That plugin has one skill; among the multi-skill plugins of the official
  marketplace, skills carry verb or role names. The ratified text names
  neither skill: it speaks of "the plugin's working-loop skill" and "a
  second, separate skill" for the adoption stages
  (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:428-431`).
- **Adoption skill.** `init` is the worst option: the bare `/init` belongs
  to Claude Code's built-in command, and `strk init` is stage 3 of the
  eight. `adopt` is project jargon. `init-tracker` says what the skill does,
  collides with nothing, and is the owner's own wording. **The
  recommendation survives.**
- **Working-loop skill.** `work` would claim the bare `/work`, a generic
  name another plugin or a user skill can already hold, in which case the
  short form silently goes to the other command. `loop` is taken by a
  bundled skill. Auto-loading reads the description, not the name. Keeping
  `selftracked` costs nothing and gives the bare `/selftracked` as a short
  form. The installed copy's frontmatter says `name: selftracked-loop`
  (`.claude/skills/selftracked/SKILL.md:2`), so the plugin's copy must set
  `name: selftracked` explicitly. **The recommendation does not survive;
  `selftracked` is kept.**

**Decided:** adoption skill `init-tracker` (`/selftracked:init-tracker`),
working-loop skill `selftracked` (`/selftracked:selftracked`, bare
`/selftracked`). Whether the harness shows both as documented is checked
live by #257.

## #353 — `ready` and the epic's status

**Recommendation under test (B):** `v_ready` excludes the OPEN tasks of a
BACKLOG or PAUSED epic, as a spec amendment riding the next schema version.

- **The premise is partly wrong.** The working loop picks from each active
  epic's next story, and takes a task from `ready[]` only when no epic is
  active or every active epic reports no workable story
  (`docs/v0-spec.md:4818-4822`). The inflated list does not misdirect a
  pick; it overstates the `ready` count that `prime` prints.
- **The size of the effect.** 31 tasks are ready; 5 of them (#294-#298)
  belong to the BACKLOG epic `prior-alignment`, and no epic is PAUSED.
- **B's costs.** `v_ready` (`internal/schema/ddl.sql:319-325`) has three
  readers: the `ready` verb, `prime`'s queue
  (`internal/verb/prime.go:419`) and the telemetry snapshot's ready count
  (`internal/verb/telemetry.go:418`), whose meaning would change inside an
  existing journal. The view text is copied into the spec, the golden dumps
  and the migration corpus, and the change needs a schema step. B would also
  hide work silently: `epic create` defaults to BACKLOG
  (`internal/schema/ddl.sql:49`), so a new epic's tasks would vanish from
  `ready` until the epic is activated, and `ready --epic` on a BACKLOG epic
  would return an empty list that reads as "no tasks".
- **A better option (D).** Leave the definition alone and make the status
  visible: a `ready` row whose epic is not ACTIVE names the epic's status,
  and `prime` says how many of its ready tasks sit in non-ACTIVE epics. It
  is a render change: no migration, no change to the telemetry snapshot,
  no hidden work.

**Decided:** option D. The recommendation B does not survive.

## #354 — Before text of accepted, unapplied proposals

**Recommendation under test (C):** a warn-only step in the citation and
size gate of #309 that re-matches each accepted, unapplied proposal's
Before blocks at HEAD.

- **The gate does not exist yet.** Its proposal
  (`openspec/changes/citations-and-proposal-sizes-are-gated/proposal.md`)
  is ratified and not applied, and `make gates` has no such step
  (`Makefile:181`). A re-match step means rewriting that proposal's step
  text before it is applied, or a second amendment after it.
- **A warn-only step is not a gate here.** The Makefile's own comments say
  that a check nobody is obliged to run "is not a gate" (`Makefile:148`).
  A failing step (D) would turn `make gates` red today for #279, whose
  proposal waits for its round.
- **Frequency.** Over the proposals under `openspec/changes/`, one real
  content drift is known, #279's Edit 6
  (`docs/research/2026-09-27-three-architectural-risks.md:53-86`). An
  exact-match edit already fails loudly at apply time. Before blocks have
  no single delimiter (plain fences, quoted fences, quoted prose), so a
  parser is larger than the step looks. A neighbouring check, whether an
  applying commit matches its ratified delta, was accepted as residual risk
  by the owner on 2026-09-09 (#311).
- **A better option (B).** One rule in `openspec/README.md`: before a
  proposal's review round opens and again before its applying commit, the
  applier re-finds every Before block at HEAD, and a block that no longer
  matches is rebased in the proposal first.

**Decided:** option B, applied in `openspec/README.md` section "Before
text". The recommendation C does not survive.

## Not verified

- The live menu and the bare-name behaviour of plugin skills (docs only;
  #257 runs the live check).
- How often an external adopter reads `ready` rather than `prime`; no data
  exists yet.
- The naming habit of the official marketplace's multi-skill plugins was
  surveyed by the researcher on one machine's installed copy; no count of
  it is kept here.
- The researcher's Before-block parser for #354 was approximate; its
  per-proposal figure for #279 matches the 2026-09-27 measurement.
