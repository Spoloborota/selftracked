# Change: the adoption stages are nine

Target: Edit 4 of the accepted proposal
`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md` — its stage
list (`:285-312` at commit `a459a79`, 2026-10-03) — corrected in place
under the 2026-09-06 ratification and the owner's rulings of 2026-10-02
and 2026-10-03, before story S3 applies the proposal (task **#408**;
`docs/research/2026-10-02-three-plugin-risks-validated.md:76`). Second
of three parts; the first, `the-adoption-begins-by-enabling-the-plugin`,
carries the rationale for the install scope and renumbers every stage
the proposal cites; the third corrects §11's text.

## Rationale

- **Enable is the first stage.** The owner ruled on 2026-10-02 that the
  plugin is enabled per project only (task **#408**'s note): stage 1
  becomes the project-scope install, the manifest sets `defaultEnabled`
  to false, a collaborator installs once. The list opened with Detect
  (`proposal.md:285`; `docs/research/2026-10-02-three-plugin-risks-validated.md:28-30`).
- **The binary stage admits "a compatible `strk`"** (`proposal.md:291`),
  which the exact pin of task **#406** contradicts
  (`docs/research/2026-10-02-three-plugin-risks-validated.md:46`).
- **Stage 3 diffs the adopter's `.gitignore`** (`:292-294`); since
  revision 3.164 the ignore file is the instance's own (amendment
  `the-ignore-file-lives-in-the-instance`).
- **Stages 4 and 6 gain three choices** (task **#424**, ruled
  2026-10-03): `production_globs` asked with a language-shaped suggestion
  and the empty opt-out
  (`docs/research/2026-10-03-adoption-friction-group-c-contract-and-permissions.md:152-178`,
  finding 13a, option A); the SQL deny path-scoped to the instance with
  the honest declining sentence (`:71-111`, finding 8, A with C's
  wording); an explicit allow list, with the sentence for those who
  decline (`:114-149`, finding 9, A plus D). `STATE.md`'s root placement
  joins the layout stage (task **#423**;
  `docs/research/2026-10-02-adoption-friction-group-d-trust-exit-security.md:172-202`).
- **Lifecycle clauses the list lacked**
  (`docs/research/2026-10-02-plugin-pitfalls-adjudicated-b.md`): legacy
  scaffold copies detected by path and offered for removal (`:33`, item
  20); the team-enable fragment and the cloud-session limit (`:30`, item
  9); a re-run writes nothing (`:36`, item 23).
- **Stage 8's "closed key set is the implementing story's to fix"**
  (`proposal.md:309-310`) is already fixed by the six `adopt.*` keys of
  §6.2 (`docs/v0-spec.md:3178`;
  `docs/research/2026-09-28-s3-application-plan.md`, section 1, Edit 4).

## Inline delta

### Edit 1 — the stage list (`proposal.md:285-312`)

Before:

```
> 1. **Detect** — `strk verify`'s install partition (task **#232**) plus the
>    skill's own read-only probes over the target: the binary and the channels
>    available to obtain it, the instruction hosts present, the Claude Code
>    settings file and its `hooks`/`permissions` members, the git-hook manager
>    in place if any, and the collisions an adoption would cause.
> 2. **Binary** — obtain `strk` when it is absent, from one of the channels
>    §16 names; skipped when a compatible `strk` is already on `PATH`.
> 3. **Repository state** — `strk init` (above). The `.gitignore` section is
>    proposed as a diff and applied on confirmation, that file being the
>    adopter's.
> 4. **Layout** — the path dictionary decides which class roots exist and where
>    (`paths set`); the default is everything under `.selftracked/`.
> 5. **Instructions** — where the working instructions live: an appended section
>    in the repository's own `CLAUDE.md`, an `AGENTS.md` for harnesses that read
>    one, a `.claude/rules/` entry, or nothing at all — relying on the plugin's
>    skill and session hook. Each option shows its exact text before writing.
> 6. **Settings** — the `permissions.deny` entry for raw SQL access, which a
>    plugin cannot ship and which therefore stays per-repository, merged into
>    `.claude/settings.json` (created when absent, never clobbered when present);
>    and, for a plugin-free installation only, the SessionStart hook.
> 7. **Git hooks** — `core.hooksPath` activation where no incumbent manager
>    exists, a chaining recipe where one does (the recipes below are unchanged),
>    with the incumbent detected rather than assumed.
> 8. **Verify and record** — every choice made at stages 2–7 is recorded as a
>    `meta` row through `config` (the closed key set is the implementing story's
>    to fix; the choices are the instruction host, the hook activation mode, the
>    binary channel), `strk verify` reports the install partition green, the
>    summary is printed, and the bookkeeping commit is offered.
```

After:

```
> 1. **Enable** — the adopter enables the plugin in this repository and
>    nowhere else: `claude plugin install selftracked@selftracked --scope
>    project` (or the `/plugin` menu), the marketplace having been added at
>    its `stable` ref (§11). The manifest sets `defaultEnabled` to false, so
>    a user-scope install activates nothing; a collaborator runs the same
>    install once in their clone. This is the one stage the adoption skill
>    does not conduct, because the skill arrives with it; every later stage
>    presupposes it.
> 2. **Detect** — `strk verify`'s install partition (task **#232**) plus the
>    skill's own read-only probes over the target: the binary and the channels
>    available to obtain it, the instruction hosts present, the Claude Code
>    settings file and its `hooks`/`permissions` members, the git-hook manager
>    in place if any, the collisions an adoption would cause, and the copies
>    an earlier scaffold left — `.claude/skills/selftracked/`,
>    `.claude/rules/selftracked.md`, a root `PROMPT.md` or `AGENTS.md`, and a
>    `strk` SessionStart member of `.claude/settings.json` that no recorded
>    `adopt.session_delivery = settings_hook` accounts for — detected by
>    path, never by content.
> 3. **Binary** — obtain `strk` when it is absent, from one of the channels
>    §16 names, at the exact version the plugin pins; skipped when the `strk`
>    on `PATH` already reports that version (§11's version gate refuses any
>    other release-shaped version; an unstamped build passes with a notice).
> 4. **Repository state** — `strk init` (above). Nothing of the adopter's is
>    touched: the ignore file is the instance's own.
> 5. **Layout** — the path dictionary decides which class roots exist and where
>    (`paths set`); the default is everything under `.selftracked/`. The same
>    stage asks whether `STATE.md` stays in the instance or goes to the
>    repository root, and which paths count as production for the post-commit
>    untraced-commit warning (`production_globs`): the default is shown with a
>    suggestion shaped by the repository's language, and the empty value is
>    the opt-out.
> 6. **Instructions** — where the working instructions live: an appended section
>    in the repository's own `CLAUDE.md`, an `AGENTS.md` for harnesses that read
>    one, a `.claude/rules/` entry, or nothing at all — relying on the plugin's
>    skill and session hook. Each option shows its exact text before writing,
>    and each legacy copy stage 2 found is offered for removal, diff first.
> 7. **Settings** — merged into `.claude/settings.json` (created when absent,
>    never clobbered when present): the `permissions.deny` entry for raw SQL
>    access, which a plugin cannot ship, path-scoped to the instance
>    (`Bash(sqlite3 *.selftracked/*)`; it misses a call made after
>    `cd .selftracked`, and the text says that declining is right if your
>    product uses SQLite); an explicit `permissions.allow` list of the read
>    verbs and the working loop's write subverbs — `load`, `init --force` and
>    the recovery verbs keep prompting — written to `settings.local.json` by
>    default or to `settings.json` by team choice, declining meaning one
>    approval per subverb in manual mode; the team-enable fragment that
>    completes stage 1 for teammates (`extraKnownMarketplaces` naming the
>    marketplace at the same ref and sparse paths as the install line, beside
>    the `enabledPlugins` entry stage 1 wrote), effective for each teammate
>    once they trust the folder; and the legacy SessionStart member stage 2
>    found, offered for removal. A cloud session loads no plugin: a repository
>    that wants the rule and the state there commits the plugin-free
>    SessionStart hook at this stage and installs `strk` in the cloud
>    environment's setup script.
> 8. **Git hooks** — `core.hooksPath` activation where no incumbent manager
>    exists, a chaining recipe where one does (the recipes below are unchanged),
>    with the incumbent detected rather than assumed.
> 9. **Verify and record** — every choice made at stages 3–8 is recorded
>    through `config` under the `adopt.*` keys §6.2 fixes, for the choices
>    they name, `strk verify`
>    reports the install partition green, the summary is printed, and the
>    bookkeeping commit is offered. On a repository whose stages are all
>    recorded, a re-run is detect then verify and writes nothing.
```

### Edit 2 — the proposal's Status (`:47`, after part one's clause)

Before (the paragraph's tail as part one leaves it):

```
under this ratification and the owner's rulings of 2026-10-02 and
2026-10-03.
```

After:

```
under this ratification and the owner's rulings of 2026-10-02 and
2026-10-03; Edit 4's stage list by `the-adoption-stages-are-nine`, the
same day and task.
```

## Status

Accepted — the rulings it encodes precede the draft; applied (spec 3.166).
Size class: full. Review tier under
`.claude/critic-lenses.md` §0: FULL, held with story S3's round (task
**#386**) as the plugin proposal's own status provides for each part as
it lands; an independent verifier re-derived the Before block and every
clause against the rulings before the commit. Round held:
`docs/research/2026-10-03-386-critic-round-outcome.md`.

## Ratification

Owner rulings, recorded in English by meaning, each given before this
draft and already carried by the tracker (tasks #408, #423, #424):

- 2026-10-02 — the plugin is enabled per project, never for the user;
  stage 1 is the project-scope install; the binary version is pinned
  exactly in both directions.
- 2026-10-03 — every adoption-friction fix and fork is taken as the group
  A–D documents recommend: stage 4 asks for `production_globs`; the SQL
  deny is path-scoped to the instance with the honest declining sentence
  and an explicit allow list is offered; `STATE.md` defaults under
  `.selftracked/` with the root as an adoption choice.
