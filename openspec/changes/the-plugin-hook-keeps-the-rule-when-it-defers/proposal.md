# Change: the plugin hook keeps the rule when it defers

Target: `docs/v0-spec.md` at revision 3.173 — §9 stage 7, §11.1 and §1's history. Revision
bump: **the next free revision** at application. Size class **full** (the
session script's behaviour changes). Tasks **#433** and **#440**, epic
`plugin-implementation`, story S3.

## Rationale

Critic round #386 froze fork 5
(`docs/research/2026-10-03-386-critic-round-outcome.md`, "The forks frozen
to the tracker"): a repository that commits the plugin-free SessionStart
member gets the state from it and the rule from nowhere.

- The member prints the hooks-active guard and the state and no rule
  (`plugin/skills/init-tracker/settings-fragment.json`, the one
  `hooks.SessionStart` command).
- The plugin's script, finding such a member, stops before its own guard,
  rule and state (`plugin/scripts/session-start.sh`, step 3), and §11.1
  says it does so that "no session hears the rule twice" — a rule the
  member never printed.
- §9 stage 7, the adoption skill and the plugin README promise "the rule
  and the state" from the member.
- The owner's ruling P-D2 (§11.1: the hook prints the rule text and the
  state, every session) is therefore not met in a repository that has both
  the plugin and the member.

The three-risk validation after the round
(`docs/research/2026-10-03-three-risks-after-round-386-validated.md`,
Risk 2) adds that no test feeds the fragment's real command to the script,
and that the recognition is a substring test whose ceiling no text states.

## Inline delta

### Edit 1 — §11.1, what is deferred, and the recognition's ceiling

Before:

```
prints the one notice line and goes on; it defers
to the repository's own hook — when `.claude/settings.json` carries a `strk`
SessionStart member (an earlier adoption's, or the plugin-free hook a
repository commits for cloud sessions, §9 stage 7) it prints nothing more,
so no session hears the rule twice; it carries the hooks-active guard above;
it exports `STRK_CALLER=hook`, prints the rule text and calls `strk`
through the shim by full path — `prime`, or `load` then `prime` on a fresh
clone — with a binary-absent branch that prints the install instruction
```

After:

```
prints the one notice line and goes on; it defers the guard and the state
to the repository's own hook — when `.claude/settings.json` carries a `strk`
SessionStart member (an earlier adoption's, or the plugin-free hook a
repository commits for cloud sessions, §9 stage 7), that member prints the
guard's warning and the state, and of the three this script prints the rule
text alone, which the member does not carry, so no session hears the state
twice. The
member is recognised by a `command` string under `SessionStart` that
contains the words `strk prime`, and by nothing finer: a member that
reaches `strk prime` through a script of its own is not recognised, and the
warning and the state then print twice; a member that carries the words and prints no
state, or one whose `matcher` runs it for some session sources only, is
deferred to all the same. Where it does not defer, the script carries the
hooks-active guard above; in both cases it exports `STRK_CALLER=hook` and
prints the rule text; and where it does not defer it calls `strk`
through the shim by full path — `prime`, or `load` then `prime` on a fresh
clone — with a binary-absent branch that prints the install instruction
```

### Edit 2 — §9 stage 7, what the plugin-free hook delivers

Before:

```
   found, offered for removal. A cloud session loads no plugin: a repository
   that wants the rule and the state there commits the plugin-free
   SessionStart hook at this stage and installs `strk` in the cloud
   environment's setup script.
```

After:

```
   found, offered for removal. A cloud session loads no plugin: a repository
   that wants the state there commits the plugin-free SessionStart hook at
   this stage, which prints the guard's warning and the state and never the
   rule, and installs `strk` in the cloud environment's setup script; the
   rule reaches such a session through the instructions stage 6 wrote into
   the repository, and through nothing where stage 6 wrote none.
```

### Edit 3 — §1, revision history

Before:

```
(rev 3.173) → this revision.
```

After:

```
(rev 3.173) → the plugin hook keeps the rule when it defers:
§11.1's script defers only the guard and the state to a repository's own
SessionStart member and states how the member is recognised; §9 stage 7
promises the state, not the rule, from the plugin-free hook
(`the-plugin-hook-keeps-the-rule-when-it-defers`, §9, §11.1; epic
`plugin-implementation`, story S3, tasks **#433**, **#440**)
(rev the next free revision) → this revision.
```

## Code, plugin texts and tests that land with the text

- `plugin/scripts/session-start.sh`: on finding the member the script no
  longer exits; it skips the guard, the binary-absent line and the state,
  and prints the rule text. The recognition itself does not change.
- `scripts/check-plugin.sh`: the deferral case expects the rule text alone;
  a new case writes the adoption fragment's own `hooks.SessionStart`
  member into a scratch settings file and expects the same (task #440).
  `scripts/check-plugin-fixture.sh`: a session script that no longer
  recognises the member is named red.
- `plugin/skills/init-tracker/SKILL.md` (stage 6 option D, stage 7 item 4)
  and `plugin/README.md` (the cloud-sessions limit, the plugin-free route):
  "the rule and the state" becomes the state, and "nothing prints twice"
  becomes: the plugin's hook leaves the guard and the state to the member
  and still prints the rule.

## Status

Accepted on the ruling below; applied 2026-10-03 as revision 3.174 by the
commit that carries this proposal; an independent verifier re-derived the
text and the code the same day. Size class: full. The text
and the code land in one commit. Review tier under
`.claude/critic-lenses.md` §0: FULL (a hook script changes), held with
story S3's closing round (task **#445**).
Round held:
`docs/research/2026-10-04-445-critic-round-outcome.md`.

## Ratification

Owner rulings of 2026-10-03, recorded in English by meaning. On task
**#428**: the nine forks of round #386 are accepted as recommended — fork
5, option B: the plugin's hook keeps printing the rule and defers only the
guard and the state, and the member's promise is corrected to the state.
On the three risks validated after the round: "file them" — Risk 2's
option (A), a test with the fragment's own command, and the sentence
stating the recognition's ceiling, which rides this proposal.
