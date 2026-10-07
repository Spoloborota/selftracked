# Change: execution paths disclosed, correlation members on demand

Target: `docs/v0-spec.md` at revision 3.183 — §14's hook bullets, §11.4's
carrier sentence and recipe sentence, §9 stage 7's member list, §1's
history (five edits). Revision bump: **the next free revision** at
application. Size class **full** (the recipe string, README and skill
text). Task **#420**, epic `plugin-implementation`, story S4.

## Rationale

Five code-execution paths were disclosed nowhere together
(`docs/research/2026-10-02-adoption-friction-group-d-trust-exit-security.md`,
finding 11): the README had the word "trust" zero times while a reviewer
scanning for committed `.claude/settings.json` hooks found three members
and a `core.hooksPath` into tracked scripts, and hooks in a settings file
run with no dialog in a `-p` or SDK session or when only a parent folder
is trusted (that document's "Claude Code's trust model"). The owner ruled
options A then B on 2026-10-03 (`docs/research/2026-10-03-plugin-epic-plan.md`,
"The owner ruled on 2026-10-03"). Option A — the "What runs on your
machine" sections — landed in both READMEs with the S3 cutover; §14 still
names only the git hooks and the criteria, not the committed Claude Code
hooks or the plugin's members. Option B — committed correlation hooks
inert by default, offered only when correlation is turned on, never
scaffolded — is half true since amendment `init-narrows-to-the-instance`
retired the settings template: no stage writes a correlation member, the
plugin carries both members inert, but nothing says so and nothing offers
them to the plugin-free route (§9 stage 7's list has no such item; the
recipe `telemetry correlation on` prints,
`internal/verb/telemetry.go` `correlationRecipe`, does not name them).
This amendment states option B: the recipe prints the members, and stage
7 offers them only on that condition. §14's criteria half of the ruled
bullet landed with #421 (its approval bullet); the README rows take that
approval step, written after the sections were, and the trust condition
#420's title asks for — when each hook runs without a dialog.

## Inline delta

### Edit 1 — §14, the hooks that run on a machine

Before:

```
- Repo-tracked hooks execute on the committer's machine once activated —
  informed per-machine step (§9).
```

After:

```
- Repo-tracked hooks execute on the committer's machine once activated —
  informed per-machine step (§9).
- Hooks in a committed `.claude/settings.json` — the plugin-free
  SessionStart member (§9 stage 7), and §11.4's correlation members where
  a repository committed them — run as the user, in no sandbox, and with
  no trust dialog in a `-p` or SDK session or when only a parent folder is
  trusted
  (`docs/research/2026-10-02-adoption-friction-group-d-trust-exit-security.md`,
  finding 11); whoever commits to the repository changes them. The
  plugin's members (§11) run once the repository enabled the plugin and
  change with the plugin's release. No stage writes a correlation member
  unasked (§11.4). Both READMEs list every path under "What runs on your machine"
  (amendment `execution-paths-disclosed-and-correlation-members-on-demand`,
  task **#420**).
```

### Edit 2 — §11.4, who carries the members

Before:

```
scaffold's settings template retired (amendment
`init-narrows-to-the-instance`). Both are inert until **the switch** is on:
```

After:

```
scaffold's settings template retired (amendment
`init-narrows-to-the-instance`); the recipe `telemetry correlation on`
prints carries both members as quoted. **No adoption stage writes a
correlation member unasked** (amendment
`execution-paths-disclosed-and-correlation-members-on-demand`, task
**#420**): the plugin's PermissionRequest member and its dispatcher's
handler stay inert until the switch is on, and §9 stage 7 offers the two
quoted members only to a repository that does not enable the plugin at
project scope (no `enabledPlugins` entry for it, whether stage 1 or the
team-enable fragment wrote it) and has turned correlation on — a repository with the plugin would otherwise run two
copies, which count twice — so a committed hook that rewrites the agent's
command exists only where correlation was chosen. Both are inert until **the switch** is on:
```

### Edit 3 — §11.4, the recipe

Before:

```
one installed copy; the two switch sources, the trust caveat, and that
the variable is turned off only where it was set.
```

After:

```
one installed copy; the two switch sources, the trust caveat, that
the variable is turned off only where it was set, and — for a repository
without the plugin, which carries no correlation member until it commits
them — the two members quoted at the head of this section, verbatim.
```

### Edit 4 — §9, stage 7's members

Before:

```
   once they trust the folder; and the legacy SessionStart member stage 2
   found, offered for removal. A cloud session loads no plugin: a repository
```

After:

```
   once they trust the folder; the legacy SessionStart member stage 2
   found, offered for removal; and §11.4's two correlation members, as the
   recipe `telemetry correlation on` prints them, offered only to a
   repository that does not enable the plugin at project scope (no
   `enabledPlugins` entry for it, from stage 1 or the team-enable fragment)
   and has turned correlation on — never
   written unasked (task **#420**). A cloud session loads no plugin: a repository
```

### Edit 5 — §1, revision history

Before:

```
(rev 3.183) → this revision.
```

After:

```
(rev 3.183) → execution paths disclosed and correlation members on demand:
§14 names the committed Claude Code hooks and the plugin's members, the
recipe prints the correlation members, stage 7 offers them only to a
plugin-free repository with correlation on
(`execution-paths-disclosed-and-correlation-members-on-demand`, §9, §11.4,
§14; epic `plugin-implementation`, story S4, task **#420**)
(rev the next free revision) → this revision.
```

## Code and plugin text that land with the text

- `internal/verb/telemetry.go`: `correlationRecipe` ends with the two
  members as §11.4 quotes them; a test pins that the printed members parse
  as the §11.4 object with both event keys and that the PermissionRequest
  command equals the one `plugin/hooks/hooks.json` carries.
- `README.md` and `plugin/README.md`, "What runs on your machine": the
  SessionStart and correlation rows say when the member runs without a
  trust dialog (a `-p` or SDK session; a parent folder already trusted),
  the correlation row says that stage 7 offers the members only to a
  repository that does not enable the plugin at project scope and has
  correlation on; the git-hooks row names the chaining alternative option
  A asks for; the runnable-criteria rows add the per-machine approval
  (§6.2, `criteria approve`).
- `plugin/skills/init-tracker/SKILL.md`, stage 7: item 6, the conditional
  offer, diff first, never written unasked.

## Status

Accepted on the ruling below; applied 2026-10-05 as revision 3.184 by the
commit that carries this proposal, text and code in one commit. Size class
**full**. Tier **FULL** (hook members, `.claude/critic-lenses.md` §0),
held as round #461 (round held:
docs/research/2026-10-07-461-critic-round-outcome.md). Text verified
independently (pass 1
FAIL, three major and three minor findings fixed; pass 2 PASS on the text,
one vet defect in the code fixed); the applied text and code were
re-derived by an independent verifier before the commit (outcome in the
applying commit's message).

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 11's options A then B
accepted as recommended — the disclosure section before the plugin is
offered, the committed correlation hooks inert by default and offered
only at the adoption stage when correlation is turned on, never
scaffolded. Beyond the ruling, this text decides: the members the stage
offers are the ones the recipe prints, so the spec, the recipe and the
stage name one text; the plugin's own members stay, inert, since the
plugin is the carrier the ruling's "with the cutover" names.
