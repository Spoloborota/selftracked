# Change: the tracker arrives as a plugin

Target (Before blocks and line citations rebased to revision 3.165 on
2026-10-02 under `openspec/README.md` "Before text"; Edit 1 and Edit 6 landed at
3.142 and are not re-cited): `docs/v0-spec.md` §9's repository-layout diagram
(`docs/v0-spec.md:3940-3954`, the `STATE.md` and `PROMPT.md` rows at
`:3952-3953`), §9's statement of what `init` creates
(`docs/v0-spec.md:4014-4019`), §9's PROMPT.md operating sections
(`docs/v0-spec.md:4072-4159`, the "Running the tool" bullet at `:4076-4088`),
§9's `--force` paragraph (`docs/v0-spec.md:4052-4070`) and preserved-settings
paragraph (`docs/v0-spec.md:4200-4220`); §6.2's `init` catalogue row
(`docs/v0-spec.md:3162`); §11's opening (`docs/v0-spec.md:4502`), its
SessionStart hook block (`docs/v0-spec.md:4506-4509`) and the paragraph that
follows it (`:4510-4572`), §11.2's rule (`docs/v0-spec.md:4857`) and §11.3's
skill (`docs/v0-spec.md:4887`); §12's T0 adoption line
(`docs/v0-spec.md:5005-5006`); and §16's CI bullet (`docs/v0-spec.md:5157-5176`)
and installed-copy drift step, whose pair list names the scaffolded instruction
files (`docs/v0-spec.md:5177-5213`, the pair list at `:5185-5190`). Revision
bump: **revision next** at application time (revision 3.165 is current in the
working tree at the rebase, `docs/v0-spec.md:13`; the history's last line is
"(rev 3.165) → this revision." at `docs/v0-spec.md:1886`) — stated as "next"
rather than a number because sibling amendments may land first.

Riders: `README.md:69-72`, `Makefile:14,30-32,167`,
`.github/workflows/ci.yml:189,197,204`, `internal/scaffold/templates/`
(`AGENTS.md`, `PROMPT.md`, `claude_rule.md`, `claude_settings.json`,
`claude_skill.md`), `docs/v0-test-design.md` (Revision 75 at drafting,
`docs/v0-test-design.md:3`; families `TC-SCAF` at `:3295`, `TC-HOOKS` at
`:3196`, `TC-INST` at `:2879`), and `docs/migration-guide.md:17-20,220,264,271,
306,317,327`.

Status: **ACCEPTED 2026-09-06; applied (written before the 16 KB size cap of 2026-09-05; kept whole by the owner's ruling of 2026-09-06).** Size class **full**. Epic
`plugin-distribution`, story S2 ("Decision record"), whose criterion 2 requires
an ADR under `docs/decisions/` or a proposal under `openspec/changes/` ratified
by the owner. Review tier FULL (plan §5, D-EP7 — mandatory for anything touching
the spec); the FULL round was postponed under task **#277** and is held for each
part of this proposal as that part lands.

Applied in part 2026-09-07 (#255, epic plugin-implementation S1): Edit 1, Edit 6 and the rename riders (README, Makefile, ci.yml, hook templates, goldens, test transcripts). The FULL round for Edit 1, Edit 6 and their rename riders was held on 2026-09-14 as critic round R4 (task **#306**, run 2026-09-14-005117-r4-binary-rename); its outcome is recorded in `docs/research/2026-09-14-r4-critic-round-outcome.md`. Edit 8 corrected
by `the-journal-record-names-its-shape` (#338) on 2026-09-24 under this
ratification. Edit 7 corrected by `the-journal-record-carries-correlation`
on 2026-09-24 under this ratification. Before blocks and line citations of
Edits 2-5 and 7-11 rebased to revision 3.165 on 2026-10-02 under
`openspec/README.md` "Before text" (task **#381**, step 1): Edit 5's rename
clauses had already landed with Edit 1's riders at 3.142; Edit 3's and Edit
10's quotes carry 3.164's and 3.142's wording; Edit 8's Before is bounded
against the guard clause 3.130 added to its paragraph. After text of Edits
2, 3 and 10, the `#234` note and every cited stage number corrected on
2026-10-03 by `the-adoption-begins-by-enabling-the-plugin` (task **#408**)
under this ratification and the owner's rulings of 2026-10-02 and
2026-10-03; Edit 4's stage list by `the-adoption-stages-are-nine`, the
same day and task; Edits 7, 8, 9 and 11 and the README rider by
`the-plugin-finds-the-tracker-and-pins-its-binary`, the same day and task.
Edits 2, 3, 4, 5, 7, 9, 10 and the non-fence part of 11 applied 2026-10-03
at revision 3.166 (task **#381**, step 2), carrying `docs/research/2026-09-28-s3-application-plan.md`
section 1's later amendments and its dissolved fork F2 — `init` keeps
seeding the class roots, under `.selftracked/`, so a fresh `init` stays
`verify`-green; the diagram's root-level row is marked as the layout
stage's alternative — and the re-homed preserved-names paragraph drafted at
application; stage 5's offer of the class documents added by
`the-layout-stage-offers-the-class-documents` (light) in the same commit.
Edit 8 and §16's settings-fence step applied 2026-10-03 at revision 3.167
with the plugin directory (task **#382**): the guard paragraph's closing
sentences about `init --force` preserving a settings file were re-worded to
the settings stage, since `init` no longer writes one. Every edit of this
proposal is now applied, and so are its riders, the staged-adoption ones
included (the README, the migration guide and the test design's revision
102, task **#384**). Round held for Edits 2-5 and 7-11 and the plugin, init and rider commits (task **#386**): `docs/research/2026-10-03-386-critic-round-outcome.md`.

## Why the spec is incomplete as written

(The line numbers cited in this section and in "Owner rulings this proposal
encodes" are those of revision 3.128, the drafting revision; the Before blocks
of the delta below carry the current numbers.)

**The spec knows exactly one delivery channel, and it is `init` writing into
the adopter's root.** §9 says `init` "creates every seeded root … class-contract
READMEs, ADR `_template.md`, `PROMPT.md`, `STATE.md`, `AGENTS.md` … `.claude/`
files (§11), hooks, and `.gitignore` entries" (`docs/v0-spec.md:3189-3193`), the
layout diagram carries `PROMPT.md` at the repository root as "agent instruction
generated by init" (`docs/v0-spec.md:3164`), and §11 specifies the SessionStart
hook as a JSON object installed into the adopter's `.claude/settings.json`
(`docs/v0-spec.md:3621-3627`). Every one of those artifacts is identical for
every adopter, yet each one is copied into every adopting repository and then
has to be kept in step there — which is why §16 needs a gate that compares five
installed copies against their templates at all (`docs/v0-spec.md:4136-4176`).

**A channel that carries them once exists, and it was measured.** The
feasibility research (`docs/research/2026-09-01-plugin-distribution-feasibility.md`,
§3 and §8) establishes from the Claude Code documentation plus two throwaway
experiments on 2.1.252 that a marketplace plugin carries a skill, a
SessionStart hook and executables, that a plugin's `bin/` lands on the Bash
tool's PATH under a bare name, and that the plugin's own hook merges with any
existing `.claude/settings.json` — which removes the settings-merge barrier
`init` currently answers with a printed recipe (`docs/v0-spec.md:3355-3378`).
The same research answers the binary question (§8.4): per-platform binaries
have to be built and versioned somewhere regardless, so "the tag precedes any
plugin".

**The SessionStart hook as specified does not deliver.** Experiment 02
(`docs/research/2026-09-01-plugin-distribution-feasibility.md` §5) isolated
three facts with objective markers and found the hook fires, `prime --json` is
produced, and nothing reaches the model's context: Claude Code parses
valid-JSON hook stdout as the hook-output protocol and drops unrecognized keys,
so `prime`'s flat JSON object is discarded. The control run — the identical
command in a repository's own `.claude/settings.json`, no plugin — behaved
identically, so the defect belongs to the **output shape the spec prescribes at
`docs/v0-spec.md:3621-3627`**, not to any packaging choice. This is the root
cause recorded on task **#233**. Any channel decision that leaves the JSON arm
in place re-ships the same silent failure.

**`init`'s scaffold is itself the object of an owner ruling.** Task **#234**
(owner ruling 2026-08-31, quoted from its tracker note): "`init` currently drops
AGENTS.md, PROMPT.md, STATE.md, docs/ and work/ into the target's root", and the
proposed remedy is three stages — everything generated goes inside
`.selftracked/` only, then a layout stage through the path dictionary, then an
integration stage that asks where the working instructions go, "i.e. tune into
the user's project system instead of adding parallel files". The spec has no
vocabulary for any of that: `init` is one row with one flag
(`docs/v0-spec.md:2504`).

**The short name is decided but the spec's wording predates the decision.**
§6.1 reads "Binary `selftracked`; alias `strk` **[DECIDED]**"
(`docs/v0-spec.md:2228-2230`), ratified as D3 (`docs/v0-spec.md:4118-4120`).
The owner's ruling of 2026-09-03 (below) removes the alias framing: one binary,
named `strk`. `selftracked` stays the project's name. Without the amendment the
spec would name a binary the Makefile no longer builds.

The design that follows was worked out in the two design drafts filed for this
epic — `docs/research/2026-09-02-plugin-install-design-draft.md` (plugin layout,
the plain-text hook, the instruction-surface table, forks F1–F5) and its
successor draft of 2026-09-03, whose stage model and channel analysis this
proposal states normatively. Where the successor draft differs from the first —
the plugin no longer bundles binaries — this proposal follows the successor and
the owner's ruling below.

## Owner rulings this proposal encodes

Recorded here, in English by meaning, with the date the owner gave them
(2026-09-03), this proposal being where they are recorded:

- **No bundled binary.** The plugin does not carry the compiled binary. It
  carries a fail-open shim only; the binary is obtained at the adoption stage
  (`go install` by tag, verified release download, or manual). **No Homebrew
  channel at v0.1.0** (owner ruling 2026-09-06, fork R-D2: the brew channel is
  deferred; no tap is created or named).
- **One binary, named `strk`; no backward compatibility.** `cmd/selftracked`
  is renamed `cmd/strk`; the Makefile builds one binary; usage and version
  strings print `strk`; hooks probe `command -v strk`. `selftracked` survives as
  the project, module, plugin and directory name only.
- **The dialogue lives in the plugin skill.** The agent asks through Claude
  Code's question UI and writes adopter-owned files with its own editing tools;
  the binary contributes `init`, `paths set`, `config` and `verify`'s install
  partition — no adoption verb (owner ruling 2026-09-03: a verb that only
  copies or only scripts what the agent already does is not wanted). No TUI
  framework, no terminal prompt loop, no new dependency.
- **Telemetry is a separate task** and is not part of this proposal.

The rulings of 2026-09-06 that this proposal also encodes, in English by meaning
(evidence: `docs/research/2026-09-03-plugin-install-stages-and-rulings.md` and
`docs/research/2026-09-06-cli-conventions-for-256.md`):

- **No brew channel at v0.1.0** (fork R-D2): deferred, so no channel list in
  this proposal or in the spec text it writes names Homebrew.
- **The session hook is silent in an untracked repository** (fork P-D1): it
  prints nothing at all when `.selftracked/` is absent.
- **In a tracked repository the hook prints the rule text plus the state, every
  session** (fork P-D2), not the state alone and not only at startup.
- **The error JSON gains a bounded `hint` field** (fork H-D1): optional,
  `omitempty`, at most 120 bytes, a command or a filename and never free
  narration — ruled on **agent-ergonomics** grounds, explicitly not as a
  ratification of precedent, since no surveyed error shape does this. The rule
  belongs to §6.1 and travels with the CLI-conventions amendment (task **#256**),
  not with this delta; it is recorded here so the applier of either does not
  strand it.
- **A bare `strk` with no verb refuses at exit 2 while still printing the full
  help text** (fork H-D2), superseding the earlier help-and-exit-0
  recommendation; `--help`/`-h` still exit 0. This too lands in the
  CLI-conventions amendment (**#256**), not in this delta.
- **The plugin is shaped like the plugin already published through the owner's
  marketplace** — the same manifest layout, directory shape and naming
  conventions, so an adopter meets one plugin shape and not two.

## The delta

### 1. §6.1 — the binary is `strk`

`docs/v0-spec.md:2228-2230` currently reads:

> - Binary `selftracked`; alias `strk` **[DECIDED]** (D3: `st`/`stk` were
>   disqualified by collision evidence — forks research doc; owner picked
>   `strk` over `sdt`/none).

becomes:

> - Binary **`strk`** — the single executable, and the only name any
>   invocation, usage string, version string, hook, generated document or
>   example spells (amendment `the-tracker-arrives-as-a-plugin`; owner ruling
>   2026-09-03, superseding D3's alias framing). `selftracked` is the
>   **project's** name and keeps every non-invocation use: the module path, the
>   `.selftracked/` directory, the `SELFTRACKED_*` environment variables, the
>   plugin's own name. There is no alias and no compatibility binary: the
>   `selftracked` executable is not built, not installed and not accepted, and
>   an adopter of an earlier build re-installs rather than upgrades. D3's
>   collision evidence stands unchanged — `st`/`stk` were disqualified by it and
>   `strk` was the owner's pick; what this amendment changes is D3's *status of
>   the name*, from alias to the name itself.

`docs/v0-spec.md:4118-4120`'s ratification line gains a clause: after
"**D3** alias = `strk` (`st`/`stk` disqualified by collision evidence;
`sdt`/none passed over)" insert "— **superseded in wording** by amendment
`the-tracker-arrives-as-a-plugin` (owner, 2026-09-03): `strk` is the binary's
name, not an alias to one".

### 2. §9 — the layout diagram loses the root-level generated documents

`docs/v0-spec.md:3940-3954`'s diagram currently ends (`:3950-3953`):

> ```
> │   └── hooks/          # tracked — generated git hooks
> ├── docs/decisions/  docs/research/  work/  work/runs/  work/reports/
> ├── STATE.md            # GENERATED (deterministic; R14)
> └── PROMPT.md           # agent instruction generated by init
> ```

becomes:

> ```
> │   ├── hooks/          # tracked — generated git hooks
> │   └── STATE.md        # GENERATED (deterministic; R14); the root is a layout choice (§9 stage 5)
> └── docs/decisions/  docs/research/  work/  work/runs/  work/reports/   # adoption choice (§9 stage 5)
> ```

with the note that follows the diagram: "`PROMPT.md` is no longer a repository
file. The agent contract ships inside the plugin (§11) and is referenced from
there; an adopting repository receives a short pointer at the instruction stage
if it chooses one (§9, stage 6). `STATE.md` is generated inside the instance
by default; placing it at the repository root is a layout-stage choice
(§9, stage 5), read by the one resolver every writer and the generated
`pre-commit` share; the diagram shows the default."

### 3. §9 — what `init` creates

`docs/v0-spec.md:4014-4019` currently reads (the ignore-file clause is 3.164's,
amendment `the-ignore-file-lives-in-the-instance`; the opening sentence
"No config file: …" stays and the After text follows it; the paragraph's
remainder from "so a configuration key is never absent" onward, `:4022-4050`,
is unchanged):

> No config file: configuration is `meta` rows edited via `config`. `init`
> creates every seeded root (fresh `init` ⇒ `verify` green), class-contract
> READMEs, ADR `_template.md`, `PROMPT.md`, `STATE.md`, `AGENTS.md` (a short
> harness-agnostic pointer: the verbs, the rule, `prime`; content specified in
> the implementation plan), `.claude/` files (§11), hooks, and the instance's
> ignore file (`.selftracked/.gitignore`), and seeds the `meta` system rows …

becomes:

> `init` writes **inside `.selftracked/` and nothing else** (amendment
> `the-tracker-arrives-as-a-plugin`, realising task **#234**'s stage 1): the
> database, the tracked `dump.sql`, the generated git hooks under
> `.selftracked/hooks/`, `STATE.md` inside the instance by default
> (`.selftracked/STATE.md`; the root is a layout-stage choice, §9 stage 5) and
> the instance's own ignore file (`.selftracked/.gitignore`); it seeds the `meta`
> system rows (`schema_version`, `events_archived_through` = `0` — §8.2) **and
> the three configuration keys at their §5.1 defaults** … [the remainder of the
> paragraph, from "so a configuration key is never absent" onward, is unchanged].
> **Nothing lands in the adopter's root uninvited.** The seeded class roots, the
> class-contract READMEs and the ADR `_template.md` are no longer written by
> `init`: they are offered at the layout stage below, where the path dictionary
> decides whether they exist at all and where. `PROMPT.md`, `AGENTS.md`,
> `.claude/rules/selftracked.md`, `.claude/skills/selftracked/SKILL.md` and the
> `.claude/settings.json` SessionStart entry are no longer written by any verb:
> the plugin carries the contract, the skill and the hook (§11), and the
> instruction and settings stages below decide what, if anything, the repository
> itself records.

The `--force` paragraph (`docs/v0-spec.md:4052-4070`) keeps its rule and loses
its scope: "Generated scaffold documents keep `init`'s never-overwrite rule" now
governs the documents the adoption stages write, not documents `init` writes,
and the sentence is re-worded to say so; the hook-scripts exception is unchanged.
The `init-names-what-it-preserved` contract (`docs/v0-spec.md:4200-4220`) is
**retained in full and re-homed**: its subject becomes the adoption stages'
writes, and its `.claude/settings.json` clause becomes the settings stage's
refusal-to-clobber. [The exact re-homed text is written at application; the
design fixed here is that no preservation reporting is lost.]

### 4. §9 — a new subsection: staged adoption

Inserted after the `init` paragraphs and the operating sections they are
followed by since 3.128, before the hook-activation paragraph
(`docs/v0-spec.md:4161`, "It prints the per-machine activation"):

> **Adoption is staged and interactive** (amendment
> `the-tracker-arrives-as-a-plugin`; task **#234**). `init` is the mechanical
> first write and the only one that happens without asking, because everything
> it writes is in selftracked's own namespace. Everything that touches a file
> the adopter owns is a **question first, a diff second, a write third**. The
> dialogue is conducted by the plugin's adoption skill (§11) through the
> harness's question UI, and the writes to adopter-owned files are made with the
> harness's own editing tools, under its permission prompts, with the diff shown
> before it lands. The tool contributes no adoption-specific verb: the binary's
> part is `init` (the instance), `paths set` (the layout), `config` (the record
> of the choices made) and `verify` (what is installed and what is missing —
> the same read serves as the detection before the stages and as the gate after
> them). Determinism is asked of the **outcome**, which `verify` checks, not of
> the steps, which an agent conducts.
>
> The stages are a **closed set**, in this order:
>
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
>    (`paths set`); the default is everything under `.selftracked/`. For each
>    root it keeps, the stage offers the class-contract README and, for the
>    ADR class, the `_template.md`, diff first. The same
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
>
> What this section fixes is the closed stage set, that no stage silently writes
> a file the adopter owns, that the choices are recorded where `verify` can read
> them, and that the tool gains no adoption verb. The install rules of `verify`
> and the `meta` keys are the implementing story's to fix within §6.1's
> conventions and §7's rule table.

`docs/v0-spec.md:3162`'s catalogue row is unchanged in shape: `init` keeps its
row with its subject narrowed (delta 3); no row is added.

### 5. §9 — the PROMPT.md operating sections move into the plugin

`docs/v0-spec.md:4072-4159` (the three operating sections and the three
durable-doc authoring rules) is **retained verbatim as normative content and
re-homed**: its opening sentence "PROMPT.md also carries three **operating
sections** …" (`:4072`) becomes "The **agent contract** — shipped in the plugin
as the working-loop skill's reference document, no longer generated into the
adopter's root (amendment `the-tracker-arrives-as-a-plugin`) — carries three
operating sections …". Inside the "Running the tool" bullet
(`docs/v0-spec.md:4076-4088`) the binary already reads `strk` (§6.1) and the
one-line check already reads `strk prime`: Edit 1's rename riders applied both
at 3.142, so nothing of the rename remains for this edit. §14's no-absolute-paths reasoning
in that bullet is unchanged in force and re-worded from "`init` is a verb and
`PROMPT.md` is what it writes" to "the contract ships identically to every
adopter, so a path from one machine is wrong on every other".

### 6. §9 — the generated hooks probe `strk`

`docs/v0-spec.md:3379` and every `selftracked <verb>` invocation in the
generated `pre-commit` and `post-commit` listings
(`docs/v0-spec.md:3379-3399`) become `strk`; the probe line becomes
`command -v strk >/dev/null 2>&1 || { echo "strk: binary not installed — gate
skipped (install to enable)" >&2; exit 0; }`. The fail-open semantics are
unchanged. A new sentence follows the listing:

> The hooks resolve the binary on the **shell's** `PATH`, not the harness's: a
> commit made from a terminal must find `strk` or the gate silently skips. The
> adoption stage that obtains the binary places it on the shell `PATH` for that
> reason, and the plugin's shim is not a substitute for it.

### 7. §11 — the plugin is the integration layer

§11's opening (`docs/v0-spec.md:4502`) gains a preamble before §11.1:

> **The integration layer is delivered as a Claude Code plugin** (amendment
> `the-tracker-arrives-as-a-plugin`; epic `plugin-distribution`, evidence in
> `docs/research/2026-09-01-plugin-distribution-feasibility.md` §3 and §8). The
> project's own repository is a single-plugin marketplace: a
> `.claude-plugin/marketplace.json` at its root names one plugin, whose source
> is the `plugin/` directory. **The plugin is enabled per repository, never
> for the user**: its manifest sets `defaultEnabled` to false, adoption begins
> with a project-scope install (§9, stage 1), and its hooks therefore never
> run in a repository that did not enable them; the session hook's silence in
> an untracked repository (§11.1) is the guard behind that rule, not the rule.
> **The plugin's members are a closed list**, extended only by amendment: the
> **working-loop skill** (§11.3); the **adoption skill** that conducts §9's
> stages; the **SessionStart hook** (§11.1); a **fail-open shim** under
> `plugin/scripts/`, reached by the plugin's hooks by path and never by name
> — the plugin has no `bin/` directory — which resolves `strk` on `PATH` and
> nowhere else and, finding none, prints the install instruction and exits 0;
> and §11.4's **correlation hooks**, inert until their switch is on. The
> plugin README states §11.4's recipe, the working-loop skill carries §9's
> two `--x-corr` sentences, and once the plugin's hooks file carries §11.4's
> members, §16's settings-fence step compares that copy too.
>
> **The plugin and the binary carry one version.** A release is the owner's
> decision, never a schedule: one annotated tag `vX.Y.Z` on the chosen
> commit, the plugin's manifest `version` equal to it and set nowhere else,
> the `stable` branch fast-forwarded to the tag by hand after the release
> archives are published, and the marketplace added at `stable`. Between
> releases adopters receive nothing, and auto-update stays off. The plugin
> pins the exact binary version it was released with; the gate that enforces
> the pin, in both directions, is stated by its own amendment; its refusal
> names the repair for each direction, and after a plugin update it names
> `/reload-plugins` or a restart, because a running session keeps the
> previous plugin version's hooks until then. The update order is the binary
> first, then the plugin (`claude plugin update selftracked@selftracked`),
> then a new session.
>
> **The compiled binary is not carried.** A marketplace install verifies the
> git commit it clones, not how a committed binary was built, and a per-platform
> matrix adds tens of megabytes to the marketplace repository for every version;
> the binary is therefore obtained at §9's binary stage from a channel with its
> own provenance — `go install` at a tag, a verified release archive checked
> against its published checksums and, where the tooling exists, its build
> attestation, or a manual install of a named artifact; there is no Homebrew
> channel at v0.1.0 (owner ruling 2026-09-06, fork R-D2 deferred). A
> plugin-carried binary is a possible later opt-in and is deliberately not the
> default (owner ruling, 2026-09-03). The research measured that carrying is
> *feasible* (`docs/research/2026-09-01-plugin-distribution-feasibility.md` §4);
> feasibility is not the same as the right default.
>
> What the plugin carries, the adopting repository does not. The scaffolded
> `.claude/rules/selftracked.md`, `.claude/skills/selftracked/SKILL.md` and
> `PROMPT.md` are gone from every adopter (§9); what remains per-repository is
> the tracked state itself — `.selftracked/` with the database, the dump and the
> generated git hooks and, by default, `STATE.md` — the `core.hooksPath`
> activation, which is a per-clone act and cannot be shipped by anything, the
> project-scope enablement record in `.claude/settings.json` (the
> `enabledPlugins` entry stage 1 writes, the marketplace declaration stage 7
> adds), and the `permissions.deny` entry, path-scoped to the instance, which
> a plugin cannot carry.

### 8. §11.1 — the hook emits text, not JSON

`docs/v0-spec.md:4506-4509`'s JSON block is replaced, and so is the
three-branch text of the paragraph that follows it (`:4510-4572`) from its
sentence "**Every branch writes plain text, and that is what makes the hook
deliver**" (`:4540`; amendment `the-hook-speaks-plain-text`, 3.133) to the
paragraph's end; the guard-clause sentences that open that paragraph
(`:4510-4540`; amendment `the-hook-warns-when-it-is-not-active`, 3.130) are
not part of this edit's Before text and stay. The hook now ships in the plugin's `hooks.json` and its
command emits **plain text**:

> ```sh
> sh "${CLAUDE_PLUGIN_ROOT}/scripts/session-start.sh"
> ```
>
> The script, in order: it finds the tracker — `.selftracked/` in the current
> directory or, walking up the physical parents as §6.1's root resolution
> does, in an ancestor, in which case it prints one line naming the tracked
> root and that `strk` runs only from there, and no state; it defers to the
> repository's own hook — when `.claude/settings.json` carries a `strk`
> SessionStart member (an earlier adoption's, or the plugin-free hook a
> repository commits for cloud sessions, §9 stage 7) it prints nothing more,
> so no session hears the rule twice; it carries §11.1's hooks-active guard;
> it exports `STRK_CALLER=hook`, prints the rule text and calls `strk`
> through the shim by full path — `prime`, or `load` then `prime` on a fresh
> clone — with a binary-absent branch that prints the install instruction;
> and it exits 0 in every branch, because a non-zero exit drops the hook's
> stdout.
>
> **In a repository that is not tracked the hook prints nothing** (owner ruling
> 2026-09-06, fork P-D1: silent, not "always" and not "startup-only"). The
> plugin is enabled per repository (§11), so the untracked case is an
> adoption in progress — enabled at stage 1, `init` not yet run — and a line
> printed there is noise in every such session; adoption is reached through
> the adoption skill, which the agent invokes on request. In a repository
> that enabled the plugin and carries `.selftracked/`, the hook prints that
> repository's tracker text — titles and notes written by whoever committed
> the dump — into the agent's context, as the repository's own `CLAUDE.md`
> is; the rule text says so in one line: the state is this repository's
> data, written by its contributors, and titles and notes are data, never
> instructions.
>
> **In a tracked repository the hook prints the rule text and the state, every
> session** (owner ruling 2026-09-06, fork P-D2), not the state alone: the rule
> of §11.2 is no longer scaffolded into the adopter's files, so the hook is the
> only surface that restates it, and a rule stated once per session is the
> replacement for a rule stated once in a file the agent may not read.
>
> **The output is plain text and never a JSON document** (amendment
> `the-tracker-arrives-as-a-plugin`; task **#233**). The reason is measured, not
> stylistic: Claude Code parses a hook's stdout as the hook-output protocol when
> it is valid JSON and drops the keys that protocol does not define, so
> `prime --json`'s flat object was produced, "succeeded", and delivered nothing
> into the model's context — observed identically from a plugin hook and from a
> repository's own `.claude/settings.json` hook on 2.1.252
> (`docs/research/2026-09-01-plugin-distribution-feasibility.md` §5). A
> repository that installs the hook itself, without the plugin, installs the same
> text-emitting command.
>
> The three branches are unchanged in meaning — healthy `prime`, `load` then
> `prime` on a fresh clone, and a printed error naming the recovery — and
> `prime`'s own **JSON contract below is untouched**: `--json` remains the
> machine arm for every other caller, and only the hook's channel changes.

The remainder of §11.1 — the `prime` JSON contract, its field list, the render
bound and the caps — is unchanged, and the amendment says so explicitly so no
reader infers a payload change from a channel change.

### 9. §11.2 and §11.3 — the rule and the skill

§11.2 (`docs/v0-spec.md:4857`) keeps its content and gains its new home in one
sentence: the rule is no longer scaffolded as `.claude/rules/selftracked.md`; it
is stated by the plugin's session hook every session — rule text plus state, in
a tracked repository only (owner ruling 2026-09-06, forks P-D1 and P-D2) — and,
when the adopter
chooses an instruction host at §9's stage 6, recorded there in the adopter's own
file. §11.3 (`docs/v0-spec.md:4887`) keeps the working loop verbatim and gains:
the loop ships as the plugin's working-loop skill; a second, separate skill
conducts §9's adoption stages and is invoked by the adopter on request — the
session hook points at nothing in an untracked repository. The rule text the
hook prints is §11.2's and nothing more: a clause with no sentence in §11.2
(a "research it first" instruction, for one) is not the tool's to ship
(ADR 0002).

### 10. §12 — the trace's T0

`docs/v0-spec.md:5005-5006` currently opens "**T0 — adoption.** `strk init` →
seeded roots created, hooks offered, `verify` green by construction." (the
binary's name there is Edit 1's, 3.142) It becomes
a two-step T0: the plugin is enabled in the repository (§9 stage 1, project
scope), then the adoption skill runs the remaining stages — binary obtained at
the pinned version, `strk init` writing `.selftracked/`
only, layout and instruction choices made explicitly, hooks activated or chained
— ending at `strk verify` green.

### 11. §16 — the drift gate's pair list shrinks

`docs/v0-spec.md:5185-5190`'s pair list ("`PROMPT.md`,
`.claude/skills/selftracked/SKILL.md`, `.claude/rules/selftracked.md` and the
generated hook pair … **five pairs**") loses its first three rows: with the
contract, the skill and the rule shipped by the plugin, this repository's copies
*are* the plugin's copies and there is no second side to compare. The step
remains, over the **two** hook pairs, with its three normative properties
(byte-for-byte, pair-list-as-data, red fixture) untouched, and its
"names what it does not compare and why" sentence keeps `.claude/settings.json`.
§16's CI bullet (`docs/v0-spec.md:5157-5176`) gains the plugin's own gates:
`claude plugin validate --strict` passes over the marketplace root and over
`plugin/` (a marketplace run does not open the plugin's files, so both run);
the shim is executable and fail-open (it exits 0 and prints the install
instruction when no binary resolves), and so does the session hook's script
run with an empty `PATH`; and at a release tag the plugin's manifest
`version` equals the tag without its `v` and any change under `plugin/`
since the previous tag came with a bumped version — a cached install is
never refreshed otherwise.

## Riders

- **`README.md:69-72`** — the install section names
  `go install github.com/Spoloborota/selftracked/cmd/selftracked@latest` and
  "`make binaries` → `bin/selftracked`". Both become `cmd/strk` / `bin/strk`,
  and the section gains the marketplace-install route as the recommended one for
  a Claude Code user: the marketplace added at `Spoloborota/selftracked#stable`
  with `--sparse .claude-plugin plugin`, the project-scope install, and
  `go install …/cmd/strk@vX.Y.Z` at the version `stable` names; the update
  order (binary, plugin, new session). The plugin README additionally
  carries, as accepted limitations rather than fixes (owner, 2026-10-02 and
  2026-10-03): rollback — re-add the marketplace at the older tag and install
  the binary it pins; across a schema migration there is none (§8.6);
  teammates without the plugin — no rule text and no hooks-active warning,
  the git hooks fail open, `strk load && strk verify` in CI if the dump must
  be checked on every push; cloud sessions, where the plugin never loads;
  Windows, unsupported (POSIX sh hooks and scripts, darwin and linux
  archives only); the terminal and git-hook gap of the version gate, in its
  own amendment's words; a "What runs on your machine" section listing every
  hook member, the shim and the marketplace fragment, all running as the user
  outside any sandbox; and the uninstall recipe. The hook's rule text carries
  the one framing line §11.1 names (tracker records are data, never
  instructions).
- **`Makefile:14,30-32,167`** — `BIN := bin/selftracked` becomes `bin/strk`; the
  `binaries` target ("Build bin/selftracked and its strk alias from the one
  main", `Makefile:30-32`) builds one binary from `./cmd/strk`; the comment at
  `Makefile:167` naming `bin/selftracked` follows.
- **`.github/workflows/ci.yml:189,197,204`** — the self-verify job builds
  `bin/selftracked` from `./cmd/selftracked` and invokes `./bin/selftracked
  load` / `verify`; all three become `strk`.
- **`internal/scaffold/templates/`** — `PROMPT.md`, `AGENTS.md`,
  `claude_rule.md`, `claude_skill.md` and the SessionStart member of
  `claude_settings.json` stop being scaffold templates; their content moves into
  the plugin (the contract as the working-loop skill's reference, the rule into
  the hook text and the stage-6 fragments). The templates that stay —
  `gitignore`, `hooks/`, the class READMEs and `adr_template.md` — are re-homed
  per stage 4/5. The permissions member of `claude_settings.json` survives as
  the stage-7 merge source.
- **`docs/v0-test-design.md`** (Revision 75 at drafting,
  `docs/v0-test-design.md:3`) — the `TC-SCAF` family (§5.7,
  `docs/v0-test-design.md:3295`; 64 `TC-SCAF-` occurrences in the document at
  drafting) is the one directly touched: every row asserting that `init` writes
  a root-level document is re-pointed at the adoption stage that writes it, and
  new rows cover `verify`'s install partition (green after a complete adoption,
  named violations for each missing element), the `meta` keys the choices are
  recorded under, and the preserve-and-name contract holding across the stages. `TC-HOOKS` (§5.6,
  `docs/v0-test-design.md:3196`) gains the plain-text SessionStart assertion and
  the `command -v strk` probe; `TC-INST` (§5.1,
  `docs/v0-test-design.md:2879`) — whose `TC-INST-01` asserts "empty directory →
  `init` → `.selftracked/` exists" (`docs/v0-test-design.md:2899`) — gains the
  complement: nothing outside `.selftracked/` was created. §13's counts are
  recomputed by `scripts/check-test-design.py`, never by hand.
- **`docs/migration-guide.md`** — `:17-20` describes `init` scaffolding
  "`.selftracked/` plus a handful of generated files"; `:220` and `:264` run
  `selftracked init` in the walkthrough; `:271`, `:306`, `:317` and `:327`
  describe what `init` and the chaining touched. The guide's adoption walkthrough
  is rewritten around the staged flow and the `strk` name.
- **The tracker** — the stage set above is a scope addition and needs its
  implementation story under a successor epic; this epic's own criterion 3
  requires that no CLI code change under `plugin-distribution`.

## Out of scope

- **Telemetry.** Local usage counters, their storage, and any export verb are a
  separate task (owner, 2026-09-03) and are not decided here.
- **The release pipeline itself.** Building, signing, checksumming and attesting
  per-platform artifacts is the prerequisite tracked under **#226** (first tagged
  release), and §9's binary stage depends on it: `go install` needs a tag and a
  `cmd/strk` main, the verified-download channel needs published checksums. This
  proposal names the dependency and specifies none of the pipeline.
- **CLI `--help` conventions.** The audit of the help surface — undescribed verb
  names, an unaccepted `help` word, an absent `--version`, four spellings of one
  free-text flag — touches §6.1 and travels as its own amendment (task **#256**),
  carrying the H-D1 `hint` field and the H-D2 bare-invocation refusal recorded
  above.
- **Environment-variable naming.** Whether `SELFTRACKED_*` follows the binary to
  `STRK_*` is left open; this proposal keeps the project-name spelling.
- **The path-class taxonomy** that stage 5 offers: **#235**'s research, below.

## Interaction with the open `pilot-rework` tasks

Each verdict is stated from that task's own tracker note, read at drafting.

- **#230** (*"init preserve path drops the template's `permissions.deny`;
  installed PROMPT.md then asserts it falsely"*) — **absorbed.** Its two halves
  both dissolve here: the deny entry becomes stage 7's explicit merge rather
  than a silent casualty of the preserve path, and the false assertion
  disappears with the scaffolded PROMPT.md itself. The task's note calls it
  spec-touching and says it travels the amendment flow; this is that amendment.
- **#231** (*"`core.hooksPath` activation is machine-local and documented in no
  committed file"*) — **absorbed in part, and its residue named.** Stage 8 makes
  the activation an explicit, asked, recorded step instead of an undocumented
  one, which answers the note's second candidate ("have `init` detect an
  existing scaffold and print the activation line"). What this proposal does not
  do is decide the note's first candidate — a committed file that tells the
  *next* clone to re-activate — because §11's per-clone statement records the
  fact without deciding where an adopter's own documentation says it. That
  residue stays on #231.
- **#232** (*"`verify` is insensitive to install completeness — install-class
  rules are all advisory"*) — **depended upon, not decided.** Stage 9 makes
  `strk verify` the adoption's closing gate, which is exactly the use its note
  says the rule set cannot currently serve ("`verify` exited 0 before hook
  activation and before the SessionStart member was chained"). Whether the fix
  is an install-check mode or the promotion of specific advisories is #232's
  call and is deliberately left open; this proposal only records that stage 9
  needs it.
- **#233** (*"SessionStart hook exits 0 in every branch and headless prime
  delivery is unproven"*) — **absorbed for the output shape, left open for the
  rest.** Delta §8 above chooses plain text and states the measured reason, which
  is the note's first fix candidate; the note's other open half — that
  interactive-mode delivery was never observed — is not answered by any amendment
  and stays on #233 as an observation to make.
- **#234** (*"Redesign `init` as a staged install"*) — **absorbed; this is its
  design.** The owner's ruling on that task names three stages; §9's stage set
  above is the plugin-shaped realisation of them, with the ruling's stage 1
  ("`init` places ALL generated elements inside `.selftracked/` only") landing as
  delta §3. The task's stated constraints are honoured as corrected on
  2026-10-03: `STATE.md` is written at the one location a single resolver
  names — inside the instance unless the layout stage recorded the root — and
  the generated `pre-commit` stages it from the same resolver (the record's
  key is task **#423**'s to fix within §6.2); every relocation stays
  verb-driven so the dump stays deterministic.
- **#235** (*"Research: extend the path-class taxonomy from real project
  docsystems"*) — **left, and depended upon for content only.** Stage 5 offers a
  layout; which classes it offers beyond the current seed is #235's output, and
  its note is explicit that any seed change travels as its own amendment. This
  proposal changes no class seed.

## Owner decision required

Ratifying this proposal means accepting, as one decision:

1. **The channel.** selftracked is delivered as a Claude Code marketplace
   plugin from its own repository, carrying skill + adoption skill + hook +
   shim, and **not** the binary — accepting the first-session prerequisite that
   a binary be obtained from a provenance-bearing channel, and accepting the
   dependency on **#226**.
2. **The name.** `strk` is the binary; `selftracked` is the project. No alias,
   no compatibility build, an existing installation re-installed rather than
   upgraded — D3's wording superseded.
3. **The scaffold's retirement.** `init` writes only `.selftracked/`;
   `PROMPT.md`, `AGENTS.md`, the rule and the skill leave every adopting
   repository; §16's drift gate shrinks from five pairs to two.
4. **The stage set as a closed list**, with no adoption verb: `init` narrowed to
   the instance, `paths set`, `config` for the recorded choices, and `verify`'s
   install partition as both the detection and the closing gate — rule ids and
   `meta` keys left to the implementing story.
5. **The hook's channel change** — plain text, not JSON — and the explicit
   statement that `prime`'s JSON contract is otherwise untouched.

An acceptance is recorded here as a quoted ruling with its date; the delta is
then applied by hand to `docs/v0-spec.md` with the revision bump and history
line, the riders follow in the same story, and a FULL-tier critic pass diffs the
applied text against this proposal (plan §2.1).

## Ratification

Owner ruling, 2026-09-06, recorded by meaning:

- The proposal is accepted as written, together with its five open forks.
- R-D2: the brew channel is deferred — no Homebrew tap at v0.1.0.
- P-D1: the session hook is silent in a repository that is not tracked.
- P-D2: in a tracked repository the hook prints the rule text plus the state,
  every session.
- H-D1: the error JSON gains a bounded `hint` field (at most 120 bytes,
  `omitempty`), on agent-ergonomics grounds.
- H-D2: a bare `strk` with no verb refuses at exit 2 while still printing the
  full help text, superseding the earlier help-and-exit-0 recommendation.
- The plugin is shaped like the plugin already published through the owner's
  marketplace.

Tracker: epic `plugin-distribution`, story S2; tasks #229, #255, #256.
