# Change: the fence and the disclosures drop the correlation members

Target: `docs/v0-spec.md` at revision 3.191 — §9 stage 7's offer, §14's
committed-hooks and journal bullets, §16's version-gate fixture and
settings-fence step, §17's deferral, the revision history. Revision
bump: **the next free revision** at application. Size class **full**.
Pack of three, this one last, after `the-correlation-hook-retires` and
`the-journal-record-drops-the-hook-keys`, whose Rationale, code
obligations and ruling it shares. Task **#481**, epic `telemetry`,
story S10.

## Rationale

With §11.4's members gone (`the-correlation-hook-retires`), stage 7 has
nothing to offer, §14 has no correlation member to disclose and no
`--x-corr` value to bound, §16's fence has no PermissionRequest member
to compare and no unshipped PreToolUse member to exclude, and §17's
`userConfig` source has no switch to feed. Evidence and ruling:
`docs/research/2026-10-08-377-correlation-hook-fate.md`, sections 1-5.

## Inline delta

### Edit 1 — §9 stage 7, the correlation members' offer

Before:

```
   once they trust the folder; the legacy SessionStart member stage 2
   found, offered for removal; and §11.4's two correlation members, as the
   recipe `telemetry correlation on` prints them, offered only to a
   repository that does not enable the plugin at project scope (no
   `enabledPlugins` entry for it, from stage 1 or the team-enable fragment)
   and has turned correlation on — never
   written unasked (task **#420**). A cloud session loads no plugin: a repository
```

After:

```
   once they trust the folder; and the legacy SessionStart member stage 2
   found, offered for removal. A cloud session loads no plugin: a repository
```

### Edit 2 — §14, the committed hooks

Before:

```
- Hooks in a committed `.claude/settings.json` — the plugin-free
  SessionStart member (§9 stage 7), and §11.4's correlation members where
  a repository committed them — run as the user, in no sandbox, and with
```

After:

```
- Hooks in a committed `.claude/settings.json` — the plugin-free
  SessionStart member (§9 stage 7) — run as the user, in no sandbox, and with
```

### Edit 3 — §14, no stage writes a correlation member

Before:

```
  change with the plugin's release. No stage writes a correlation member
  unasked (§11.4). Both READMEs list every path under "What runs on your machine"
```

After:

```
  change with the plugin's release. Both READMEs list every path under "What runs on your machine"
```

### Edit 4 — §14, the journal's bounded values

Before:

```
  typed, redacted only at export (§17), except `--x-corr` and
  `TRACEPARENT`, which §6.1 records only as `corr`'s bounded values — so
  the bullet above stays true of them. It is the owner's to read, to delete (`telemetry clear`) and to
```

After:

```
  typed, redacted only at export (§17), except `TRACEPARENT`, which §6.1
  records only as `corr`'s bounded values — so
  the bullet above stays true of it. It is the owner's to read, to delete (`telemetry clear`) and to
```

### Edit 5 — §16, the version gate's green fixture

Before:

```
  pinned version both exit 0 and the dispatcher passes a `strk` call to
  §11.4's handler; with an unstamped build both exit 0 and the session
```

After:

```
  pinned version both exit 0 and the dispatcher lets a `strk` call
  through; with an unstamped build both exit 0 and the session
```

### Edit 6 — §16, the settings fence's rows

Before:

```
  task **#262**): `make gates` fails when the `SessionStart` command §11.1
  quotes differs from the command the plugin's `plugin/hooks/hooks.json`
  carries; when the `PreToolUse` dispatcher member §11.5 quotes (located by
  the §11.5 heading under the same rule) differs from the one that file
  carries; or when the `PermissionRequest` member §11.4 quotes (located by
  the §11.4 heading under the same rule) differs from the one that file
  carries — the plugin's `PreToolUse` member is §11.5's dispatcher and is
  held to §11.5 instead, and §11.4's `PreToolUse` member is carried
  verbatim by no shipped file since the scaffold's settings template
  retired (amendments `the-tracker-arrives-as-a-plugin`,
  `the-plugin-pins-the-binary-it-was-released-with` and
  `init-narrows-to-the-instance`: the plugin's copies are the ones an
  adopter runs, and they are the only copies). Three rows, two files each:
```

After:

```
  task **#262**): `make gates` fails when the `SessionStart` command §11.1
  quotes differs from the command the plugin's `plugin/hooks/hooks.json`
  carries, or when the `PreToolUse` dispatcher member §11.5 quotes (located
  by the §11.5 heading under the same rule) differs from the one that file
  carries (amendments `the-tracker-arrives-as-a-plugin`,
  `the-plugin-pins-the-binary-it-was-released-with` and
  `init-narrows-to-the-instance`: the plugin's copies are the ones an
  adopter runs, and they are the only copies). Two rows, two files each:
```

### Edit 6b — §16, the plugin's hook events

Before:

```
  §11.1 quotes a **fragment** — the SessionStart member's command alone,
  while `hooks.json` carries three hook events beside it — at its own
```

After:

```
  §11.1 quotes a **fragment** — the SessionStart member's command alone,
  while `hooks.json` carries two hook events — at its own
```

### Edit 7 — §16, the members compared

Before:

```
  members §11.1, §11.4 and §11.5 quote. Those members, and not the whole
  `hooks` object, are what is compared: §11.1 documents the SessionStart
  command alone, §11.4 the PermissionRequest member and §11.5 the
  dispatcher, and a `hooks.json`
```

After:

```
  members §11.1 and §11.5 quote. Those members, and not the whole
  `hooks` object, are what is compared: §11.1 documents the SessionStart
  command alone and §11.5 the dispatcher, and a `hooks.json`
```

### Edit 8 — §16, what the fence does not compare

Before:

```
  configuration the plugin's copies have no business receiving, the
  **§11.4 `PreToolUse` member**, which no shipped file carries verbatim,
  and the settings fragment's **`permissions`** object, whose contract is
```

After:

```
  configuration the plugin's copies have no business receiving, and the
  settings fragment's **`permissions`** object, whose contract is
```

### Edit 9 — §16, the red fixture

Before:

```
  the document, a one-byte divergence in the plugin's copy, a one-byte
  divergence in a §11.4 member, an absent marker, a
```

After:

```
  the document, a one-byte divergence in the plugin's copy, an absent
  marker, a
```

### Edit 10 — §17, the correlation switch's deferral

Before:

```
violated here. Deferred by `the-journal-record-carries-correlation`
(§11.4): a plugin `userConfig` source for the correlation switch, until
the plugin ships, and a record of a call refused before it ran, until
`PermissionDenied` is observed.
```

After:

```
violated here. Deferred by `the-journal-record-carries-correlation`:
a record of a call refused before it ran, until `PermissionDenied` is
observed.
```

### Edit 11 — §1, revision history

Before:

```
(rev the revision `the-journal-record-drops-the-hook-keys` assigns) → this revision.
```

After:

```
(rev the revision `the-journal-record-drops-the-hook-keys` assigns) → the
fence and the disclosures drop the correlation members: stage 7 offers
none, §14 discloses none, §16's settings fence compares two rows, §17's
`userConfig` deferral removed
(`the-fence-and-the-disclosures-drop-the-correlation-members`, §9, §14,
§16, §17; epic `telemetry`, story S10, task **#481**)
(rev the next free revision) → this revision.
```

## Status

Drafted 2026-10-08; size class **full**; review tier **FULL**, the
pack's one round. Pack order: 3 of 3; Edit 11's Before is the history
line pack member 2 leaves. Accepted 2026-10-08 on the
ratification below; applied as revision 3.194 by the commit that carries
the pack and its code. The owner replaced the FULL round with
independent verifiers under the main loop's adjudication (2026-10-08):
`docs/research/2026-10-08-481-verifier-review-outcome.md`.

## Ratification

Owner ruling, 2026-10-08, by meaning: option R1 of
`docs/research/2026-10-08-377-correlation-hook-fate.md` — retire the
hook. Beyond the ruling, this text decides: §17 keeps the deferral of a
record of a refused call, which does not depend on the hook.

The owner ratified the pack's text and the decisions beyond the
ruling stated above as drafted, 2026-10-08, by meaning.
