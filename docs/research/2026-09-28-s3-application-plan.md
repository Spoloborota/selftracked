# Story S3 (plugin-implementation): application plan and forks

Date (UTC): 2026-09-28. Story: epic `plugin-implementation`, S3 ("the
plugin arrives"). Status: plan written at the story's start, before any
edit; the owner's rulings on the surviving fork are recorded in the
tracker, not here.

**Question.** The accepted proposal
`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md` was written
against spec revision 3.128; its Edits 1 and 6 landed with S1, Edits 2-5
and 7-11 did not. The spec is now at 3.158. What does applying the rest
take today, which later amendments does the application have to
reconcile, in what order does the work go, and which choices are left
open by the ratified text?

## 1. Where each unapplied edit lands at 3.158

| Edit | Target now | Later amendments the application must carry |
|---|---|---|
| 2 layout diagram | `docs/v0-spec.md:3882-3895` | The diagram gained `instance.salt` and `journal/` rows; they stay (all under `.selftracked/`). |
| 3 what `init` creates | `docs/v0-spec.md:3936` (paragraph), `:3974` (`--force`), `:4122` (preserved names) | `init-seeds-the-configuration-defaults` and the six `adopt.*` seeds (same paragraph); the journal directory's repair route, "running `init --force`" (`:3916`), which relies on `init` merging `.gitignore`. |
| 4 staged adoption | inserted after the `init` paragraphs | The stages now have a record to write: the six `adopt.*` keys and their closed vocabularies (`internal/configdomain/configdomain.go:102`) and `verify --install` with R18/R19 (`docs/v0-spec.md:3337-3338`). Stage 8's "closed key set is the implementing story's to fix" is already fixed by that amendment. |
| 5 operating sections re-homed | `docs/v0-spec.md:3994` | The "Running the tool" bullet now also carries the `STRK_CALLER=hook` instruction and the two `--x-corr` sentences; they move with it. |
| 7 plugin preamble | before `docs/v0-spec.md:4426` | Already corrected in the proposal for §11.4's correlation hooks (`proposal.md:352`). |
| 8 hook emits text | `docs/v0-spec.md:4426-4431` | The block now carries the caller marker and the hooks-active guard of `the-hook-warns-when-it-is-not-active` (rev 3.130, #231). Edit 8's command was corrected for the marker only (`proposal.md:383`, #338's text half); it has no guard, and it replaces only "the JSON block and the three-branch paragraph", so the guard paragraph stands and the plugin's command must carry the guard too: 3.130 is ratified later and supersedes nothing of it. The guard paragraph's closing sentences about `init --force` and a preserved `.claude/settings.json` lose their subject. |
| 9 rule and skill | §11.2, §11.3 | none |
| 10 T0 | `docs/v0-spec.md:4927` | none |
| 11 drift gate | `docs/v0-spec.md:5099` | The **settings-fence step** (`docs/v0-spec.md:5311`, amendment `the-fence-covers-the-sessionstart-command`) compares §11.1's quoted command against the settings template; with the template retired its second side becomes the plugin's copy, and §11.4 says "The settings template and the plugin carry both" (`docs/v0-spec.md:4871-4872`). |

## 2. Forks and how each was resolved

**F1 — where the plugin lives.** Edit 7 makes this repository a
single-plugin marketplace whose plugin is the `plugin/` directory
(`proposal.md:342`); the ratification adds that the plugin is shaped like
the one already published through the owner's marketplace
(`proposal.md:147`). That plugin keeps its manifest at the root of its own
repository and is listed by a separate marketplace repository. The two
rulings answer different questions: Edit 7 says where the plugin sits;
the shape ruling governs its internal layout and manifest fields. Listing
the plugin in the owner's marketplace is a publication act, the owner's
alone, outside S3. **Dissolved.**

**F2 — the default class roots.** Narrowed `init` writes nothing outside
`.selftracked/` except `STATE.md` and the `.gitignore` lines
(`proposal.md:217`), and stage 4 says "the default is everything under
`.selftracked/`" (`proposal.md:278`). R2 requires every root in the
dictionary to exist (`docs/v0-spec.md:3322`), and "fresh `init` ⇒
`verify` green" is an invariant (`docs/v0-spec.md:3937`,
`internal/scaffold/scaffold.go:58`). So `init` keeps seeding the five
classes, with their roots moved under `.selftracked/`, and creates those
directories: it's `init`'s own namespace. The class READMEs and the ADR
template are not written; the layout stage offers them. **Dissolved**
(the only reading under which a fresh `verify` stays green).

**F3 — where the settings merge source lives.** The riders keep the
`permissions` member of `claude_settings.json` as "the stage-6 merge
source" (`proposal.md:479-480`). But the tool gains no adoption verb and
`init` writes nothing under `.claude/`, so no verb could render it. The
adoption skill conducts stage 6 with the harness's own editing tools, so
the merge source is a file in the plugin next to the adoption skill. The
settings-fence step moves to compare §11.1's quoted command, the plugin's
`hooks.json` and that fragment. The binary-side template is retired.
**Dissolved** by the no-adoption-verb ruling.

**F4 — skill names.** The 2026-09-03 texts draft named the skills `strk`
and `adopt`. The shape ruling follows the published plugin, whose skill
directory carries the plugin's name. The working-loop skill keeps the
name `selftracked`, which this repository's installed skill already
carries; the adoption skill is `adopt`. **Dissolved; reversible.**
*Superseded 2026-09-30* by the owner's ruling on #388: the adoption skill
is `init-tracker`, and the working-loop skill keeps `selftracked`
(`docs/research/2026-09-30-three-owner-questions-verified.md`).

**F5 — who writes the root `.gitignore` lines.** This one survives.
Edit 3 keeps `init` writing "the `.gitignore` entries the staging
patterns above require" (`proposal.md:217-221`). Stage 3 says the
section "is proposed as a diff and applied on confirmation, that file
being the adopter's" (`proposal.md:274`). The later install-partition
amendment gave `adopt.gitignore` the vocabulary `merged` · `declined`
(`internal/configdomain/configdomain.go:104`). `init` today merges
unconditionally (`internal/scaffold/scaffold.go:124`), so declining is
not an outcome any run can produce. What the lines protect: the
database, the divergence sidecar, the salt, the journal and the staging
files. All of them sit under `.selftracked/` except one, the
`STATE.md.tmp-*` staging file, which the derived writer creates beside
`STATE.md` (`internal/derived/derived.go:261`). Options:

- **A — as ratified.** `init` keeps merging the root `.gitignore`; the
  skill shows the lines before running `init`; `declined` can only
  record an adopter who removed them afterwards. No code change. The
  "nothing uninvited in the root" promise keeps a stated exception, and
  one vocabulary value describes an outcome the tool itself never
  produces.
- **B — the ignore file moves into the instance.** `init` writes
  `.selftracked/.gitignore` (own namespace, no question asked); the
  `STATE.md` staging file is created inside `.selftracked/` and renamed
  into place. Rename is atomic on one filesystem, which a repository
  checkout is. `init` then writes nothing in the root except `STATE.md`.
  The safety lines cannot be declined, because nothing about them is the
  adopter's. Cost: a light amendment (§9's ignore paragraphs, R18's
  `adopt.gitignore` predicate re-pointed at the instance file, the journal
  paragraph's repair route), a derived-writer change and its tests.
  Existing adopters keep root lines that become redundant and harmless.
- **C — the skill writes the root lines.** `init` stops touching
  `.gitignore`; the skill merges on confirmation. A declined merge leaves
  the database, the salt and the journal open to `git add -A`: the salt
  is what keeps §11.1's identity from being a preimage oracle, and the
  journal is usage data. Rejected on privacy grounds; listed for
  completeness.

**Recommendation: B.** It makes Edit 3's headline true without an
exception and turns a privacy property from an adopter's choice into
something no one can decline. It needs only a light amendment.

## 3. Order of work

1. **The F5 ruling**, then (for B) its light amendment, verified and
   accepted before any code.
2. **Spec application**: Edits 2-5 and 7-11 as one commit with a
   revision bump, re-worded against 3.158 per section 1, with an
   independent verifier over the applied text against the proposal.
3. **Plugin directory** `plugin/`: the manifests (shaped per F1), the
   fail-open shim, `hooks.json` carrying Edit 8's command (#338) and
   §11.4's members, the rule text, the working-loop skill with the
   contract as its reference document, the adoption skill with its
   stage-6 fragment (F3), the plugin README, and §16's plugin gates
   (manifests parse, shim fail-open, version bumped with the binary).
4. **`init` narrowed**: `.selftracked/` only, roots per F2, the
   `staticFiles` table retired, the preserved-names contract re-homed to
   the skill, the drift step at two pairs, the settings-fence step
   re-pointed (F3). #319 largely dissolves with the scaffold copies; its
   remaining pair (`internal/verify/install.go:206` and the plugin's rule
   file name) is checked then. #320's gate lands here.
5. **Riders**: `docs/v0-test-design.md` (TC-SCAF, TC-HOOKS, TC-INST),
   `docs/migration-guide.md`, `README.md`.
6. **The live verifications (#257)**: most run headless against a
   scratch repository with the plugin loaded from `plugin/`. The
   interactive-delivery check and a real marketplace install need the
   owner's session.
7. **This repository's cutover** to its own plugin: its installed rule,
   skill and root `PROMPT.md` go, `.claude/CLAUDE.md`'s reading list is
   re-pointed. Only after step 6.
8. **The FULL critic round** over steps 2-5 in a fresh session, then
   `story done`.

## 4. Not checked in this pass

- Whether the marketplace `source` forms available today let the owner's
  marketplace list a plugin that sits in a subdirectory of another
  repository (relevant only if the owner later publishes there; F1).
- The draft texts of 2026-09-03
  (`docs/research/2026-09-03-plugin-texts-draft.md`) against the spec at
  3.158, line by line. They are re-read at step 3, where they are
  lifted.
- Whether the harness behaviours the 2026-09-01 feasibility research
  measured on 2.1.252 still hold. #257 re-measures them.
