# Change: init narrows to the instance

Target: `docs/v0-spec.md` at revision 3.168 — §7's R18 row, §11.4's second
paragraph, §16's installed-copy drift step and settings-fence step.
Revision bump: **the next free revision** at application. Size class
**full** (the applying commit carries the code). Task **#383**, epic
`plugin-implementation`, story S3.

## Rationale

Line citations below are anchored at revision 3.168 (`git show
HEAD:docs/v0-spec.md` of the applying commit's parent).

- `the-tracker-arrives-as-a-plugin` (ratified 2026-09-06, corrected under
  #408) made `init` write inside `.selftracked/` and nothing else
  (`docs/v0-spec.md:4044-4051`) and retired the scaffold's generated
  documents (`docs/v0-spec.md:4085-4093`). The code lands with #383, and
  three sentences the spec still carries were written for the time before
  the scaffold retired its templates: §11.4 says "the settings template
  carries both as quoted" (`docs/v0-spec.md:5186-5187`); §16's
  settings-fence step compares the §11.4 members against
  `internal/scaffold/templates/claude_settings.json` and its golden, and
  says the template's copies "survive until the scaffold retires them"
  (`docs/v0-spec.md:5723-5737`, `5772-5779`); §16's drift step names
  `.claude/settings.json` as the pair it does not compare because it
  differs from its template (`docs/v0-spec.md:5530-5536`). With the
  template gone each is false: no shipped file carries the §11.4
  `PreToolUse` member verbatim (the plugin runs that handler from §11.5's
  dispatcher), the `PermissionRequest` member's only copies are §11.4 and
  the plugin's `hooks.json`, and the one installed file the drift step
  leaves unguarded is the instance's ignore file, whose content R18 judges.
- R18's predicate for `adopt.sql_denial = settings` demands the literal
  `Bash(sqlite3:*)` (`docs/v0-spec.md:3414`, `internal/verify/install.go`),
  while the adoption skill's settings stage writes the path-scoped
  `Bash(sqlite3 *.selftracked/*)` — finding 13 of
  `docs/research/2026-10-02-adoption-friction-group-d-trust-exit-security.md`,
  accepted by the owner on 2026-10-03 (task #424) — so a fresh adoption
  went red on R18 the moment it recorded the choice it made (#382's
  verifier, V-2, recorded on #383). Either spelling satisfies the record;
  the path-scoped one is preferred, and a settings file the pre-plugin
  scaffold wrote keeps satisfying it.

## Inline delta

### Edit 1 — §7, R18's `adopt.sql_denial` predicate

Before:

```
`adopt.sql_denial = settings` ⇒ `.claude/settings.json` parses and its `permissions.deny` array holds `Bash(sqlite3:*)`;
```

After:

```
`adopt.sql_denial = settings` ⇒ `.claude/settings.json` parses and its `permissions.deny` array holds the raw-SQL deny entry in either spelling — `Bash(sqlite3 *.selftracked/*)`, the path-scoped form the settings stage writes (§9 stage 7) and the preferred one, or `Bash(sqlite3:*)`, which a settings file the pre-plugin scaffold wrote still carries (amendment `init-narrows-to-the-instance`: either satisfies the record, and the finding names the preferred form);
```

### Edit 2 — §11.4, who carries the two members

Before:

```
`the-journal-record-carries-correlation`; story S8). The settings
template carries both as quoted; the plugin carries the PermissionRequest
member as quoted and runs the PreToolUse handler from §11.5's dispatcher,
after the gate, with the same input, the same output and the same exit 0
on any fault. Both are inert until **the switch** is on:
```

After:

```
`the-journal-record-carries-correlation`; story S8). The plugin carries the
PermissionRequest member as quoted and runs the PreToolUse handler from
§11.5's dispatcher, after the gate, with the same input, the same output
and the same exit 0 on any fault; the PreToolUse member quoted above is
that handler's shape, carried verbatim by no shipped file since the
scaffold's settings template retired (amendment
`init-narrows-to-the-instance`). Both are inert until **the switch** is on:
```

### Edit 3 — §16, the installed-copy drift step names the ignore file

Before:

```
  The step **names what it does not compare and why**,
  `.claude/settings.json` by name: it legitimately differs from its
  template because this
  repository's settings carry local configuration an adopter's scaffold
  has no business receiving, and without that sentence "the drift gate
  is green" would read as "every generated file matches", which is
  false. A later decision to guard a further pair adds a row, not a code
```

After:

```
  The step **names what it does not compare and why**,
  `.selftracked/.gitignore` by name (amendment
  `init-narrows-to-the-instance`): the one installed file left unguarded
  is the instance's ignore file, written whole from its template, whose
  content §7's R18 judges on every full `verify` and on this battery's
  tracked-tracker step, so a byte guard here would be a second gate over
  one fact; without that sentence "the drift gate is green" would read as
  "every generated file matches", which is
  false. A later decision to guard a further pair adds a row, not a code
```

### Edit 4a — §16, the settings-fence step's rule

Before:

```
  carries; or when the `PreToolUse` or `PermissionRequest` member §11.4
  quotes (located by the §11.4 heading under the same rule) differs from the
  member `internal/scaffold/templates/claude_settings.json` carries or from
  the one its golden `internal/scaffold/testdata/golden/.claude/settings.json`
  carries — the `PermissionRequest` member also from the plugin's copy,
  while the plugin's `PreToolUse` member is §11.5's dispatcher and is held
  to §11.5 instead (amendments `the-tracker-arrives-as-a-plugin` and
  `the-plugin-pins-the-binary-it-was-released-with`: the plugin's copies are
  the ones an adopter runs; the template's survive until the scaffold
  retires them). It runs inside `gates`, this section's standing rule applying
```

After:

```
  carries; or when the `PermissionRequest` member §11.4 quotes (located by
  the §11.4 heading under the same rule) differs from the one that file
  carries — the plugin's `PreToolUse` member is §11.5's dispatcher and is
  held to §11.5 instead, and §11.4's `PreToolUse` member is carried
  verbatim by no shipped file since the scaffold's settings template
  retired (amendments `the-tracker-arrives-as-a-plugin`,
  `the-plugin-pins-the-binary-it-was-released-with` and
  `init-narrows-to-the-instance`: the plugin's copies are the ones an
  adopter runs, and they are the only copies). Three rows, two files each:
  the document and the plugin's `hooks.json`. It runs inside `gates`, this section's standing rule applying
```

### Edit 4b — §16, the settings-fence step's property (1)

Before:

```
  §11.1 quotes a **fragment** — its only top-level member is `hooks`, while
  the template carries `permissions` beside it — at its own indentation, so
  there is no byte comparison between them that could exist, and the one
  thing the three copies genuinely share is the decoded members §11.1 and
  §11.4 quote. Those members, and not the whole `hooks` object, are what is
  compared: §11.1 documents the SessionStart member alone and §11.4 its
  two members, and a template
  that later carried a second hook event must not redden a block that never
  claimed to quote it. A disagreement names **all three paths** and the
```

After:

```
  §11.1 quotes a **fragment** — the SessionStart member's command alone,
  while `hooks.json` carries three hook events beside it — at its own
  indentation, so there is no byte comparison between them that could
  exist, and the one thing the copies genuinely share is the decoded
  members §11.1, §11.4 and §11.5 quote. Those members, and not the whole
  `hooks` object, are what is compared: §11.1 documents the SessionStart
  command alone, §11.4 the PermissionRequest member and §11.5 the
  dispatcher, and a `hooks.json`
  that later carried a further hook event must not redden a block that never
  claimed to quote it. A disagreement names **every path compared** and the
```

### Edit 4c — §16, the settings-fence step's property (2)

Before:

```
  **separate named failure** — never a skip. What it does not compare is
  **this repository's own `.claude/settings.json`**, which the installed-copy
  step names as the pair that must stay unguarded, and the **`permissions`**
  object, whose contract is §7's R18; the step says so on every run. (3) A
```

After:

```
  **separate named failure** — never a skip. What it does not compare is
  **this repository's own `.claude/settings.json`**, which carries local
  configuration the plugin's copies have no business receiving, the
  **§11.4 `PreToolUse` member**, which no shipped file carries verbatim,
  and the settings fragment's **`permissions`** object, whose contract is
  §7's R18; the step says so on every run. (3) A
```

### Edit 4d — §16, the settings-fence step's property (3)

Before:

```
  the document, a one-byte divergence in the **golden**, a one-byte
  divergence in a §11.4 member, an absent marker, a
  doubled marker, a fence never closed, an undecodable body, an absent member
  and a missing side each exit non-zero **naming the failure**. The golden
  leg is not decoration: `init` writes the settings file from the embedded
  template verbatim (`staticFiles`), so `TestInitGolden` holds golden and
  template equal **today** — and would go on passing if that write ever grew
  a substitution, the golden being regenerated from the generator rather than
  from the template. Three copies compared here is what survives that change.
  The recovery direction differs by copy: a drifted golden is regenerated
  with `go test ./internal/scaffold -update-golden`, while the specification's
  block and the template are reconciled deliberately, any of the three being
  able to be the right one. Like the steps above it this judges *this
```

After:

```
  the document, a one-byte divergence in the plugin's copy, a one-byte
  divergence in a §11.4 member, an absent marker, a
  doubled marker, a fence never closed, an undecodable body, an absent member
  and a missing side each exit non-zero **naming the failure**. The
  recovery is deliberate on either side: the specification's block changes
  only by amendment, and the plugin's copy is what an adopter runs, so
  either can be the right one. Like the steps above it this judges *this
```

### Edit 5 — §1, revision history

Before:

```
(rev 3.168) → this revision.
```

After:

```
(rev 3.168) → `init` narrows to the instance: R18 takes the raw-SQL deny
entry in either spelling, the path-scoped one preferred; §11.4 and §16's
settings-fence step name the plugin's `hooks.json` as the only copy of the
quoted members, the scaffold's settings template and golden having
retired; §16's drift step names the instance's ignore file as the one
installed file it leaves unguarded (`init-narrows-to-the-instance`, §7,
§11.4, §16; epic `plugin-implementation`, story S3, task **#383**)
(rev the next free revision) → this revision.
```

## Status

Accepted — it applies rulings already ratified (the plugin amendment's
narrowed `init`, 2026-09-06; finding 13's path-scoped deny, 2026-10-03,
task #424); applied 2026-10-03 as revision 3.169 — see the applying
commit. Size class: full. Review tier under `.claude/critic-lenses.md` §0:
MEDIUM (a verify rule's predicate and two gate contracts; no hook text),
held with story S3's round (task **#386**) — round held: `docs/research/2026-10-03-386-critic-round-outcome.md`. An independent verifier
re-derived this text and the code against the rulings on 2026-10-03 (PASS;
five minor findings on stale prose fixed before the applying commit).

## Ratification

Owner rulings, recorded in English by meaning: `the-tracker-arrives-as-a-
plugin` (2026-09-06, corrected under #408 on 2026-10-03) — `init` writes
inside `.selftracked/` and nothing else, the generated documents retire,
the settings-fence step compares the plugin's copies; the thirteen
adoption-friction findings accepted on 2026-10-03, finding 13 among them —
the raw-SQL deny entry is path-scoped to the instance; the S3 application
plan's F2 and F3 (`docs/research/2026-09-28-s3-application-plan.md`),
dissolved by research: the seeded roots move under `.selftracked/`, and the
settings merge source is the plugin's fragment.
