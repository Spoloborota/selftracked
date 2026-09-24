# Change: the journal record names its shape

Target: `docs/v0-spec.md` §6.1 (the journal bullet), §9 (the quoted
`pre-commit`, the hook-marker paragraph, the contract's "Running the
tool" section), §11.1 (the SessionStart command and its guard clause),
the revision history; the unapplied Edit 8 of
`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md`. Story S7
("Journal record shape v2"), epic `telemetry`; tasks #321, #322, #328,
#318, #338.

## Rationale

Option B of `docs/research/2026-09-14-journal-logging-problems.md` §5
(its table, "B. Record shape v2") batches six record-shape changes so the
shape moves once; the options for each are worked in
`docs/research/2026-09-15-s7-record-shape-options.md`, whose rulings this
proposal adopts item by item.

1. **Shape version.** No record carries one
   (`internal/telemetry/record.go:82`), while the `state` group already
   carries `schema_version`, the database's
   (`internal/telemetry/record.go:76`, `:276`). Ruled: a top-level scalar
   whose name cannot be read as that field (options doc, lines 81-94).
   The name is `record_shape`; its value is 2, the as-built shape being 1.
   The S8 amendment, applied before the same implementation commit
   (owner ruling in #337), **extends shape 2 rather than raising it
   again**, so one implementation commit moves the shape once.
2. **Caller marker (#321).** The scaffolded SessionStart command exports
   no marker (`internal/scaffold/templates/claude_settings.json:13`), so
   `callerKind` records its `prime` as `claude`
   (`internal/telemetry/detect.go:76-89`). The direction is not a
   trade-off (options doc, lines 173-180); the export syntax is ruled
   here as the git hooks' own form, one exported assignment at the head
   of the command (`docs/v0-spec.md:3982`), because the command runs up
   to three `strk` calls and an inline prefix would have to be repeated
   on each; with the export at its head, the hook's `prime` and its
   `load` fallback are journalled as `hook` (Edit 5). The contract line for other automations is the second half
   (`docs/research/2026-09-14-journal-first-analysis.md` §4, finding 1).
3. **Help marker (#322).** Three early returns serve a help page after a
   verb resolved and leave the record looking like a bare success
   (`internal/cli/dispatch.go:505-526`, `:532-550`, `:352-376`). FORCED:
   the verb name is kept (`internal/cli/dispatch.go:144-148`; options
   doc, lines 261-265).
4. **Write markers.** `load` always replaces the database
   (`internal/load/verb.go:111-115`) and records a row only when it
   converts a skip marker (`internal/verb/gate.go:104-141`). Ruled: one
   field per axis, not one boolean (options doc, lines 365-376), the two
   axes of `.claude/rules/selftracked.md:14-15`. The file axis also
   counts the database file, because `load`'s rebuild is otherwise
   invisible — the option the ruling names as "a rebuilt-`db.sqlite`
   flag".
5. **Typed touched ids.** `Touched` is a bare string list
   (`internal/telemetry/record.go:100`). Ruled: the design study's
   vocabulary
   (`docs/research/2026-09-03-journal-schema-and-loader.md:260`) plus a
   `config` type; the skip marker
   (`internal/skipmarker/skipmarker.go:27`) is not an entity (options
   doc, lines 458-467).
6. **Argv bound (#328).** `rec.Argv` is stored unclipped
   (`internal/cli/dispatch.go:68`) though the 40-rune clip exists
   (`internal/cli/dispatch.go:26-36`). FORCED: completes ruling J-2
   (`docs/research/2026-09-03-journal-schema-and-loader.md:844-854`,
   ratified at
   `openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md:26-29`).
7. **Hooks-active detector (#318).** The guard greps the `pre-commit`
   for the word `selftracked` (`docs/v0-spec.md:4258`, `:4267`), which
   the generated hook carries only on its staging line
   (`internal/scaffold/templates/hooks/pre-commit:22`). The spec quotes
   both the detector and the hook, so both are edited: the hook declares
   a live no-op line, and the detector matches it or a chaining
   wrapper's `.selftracked/hooks/` reference — the second pattern keeps
   R11's second clause, which the word match covered incidentally.
   `init --force` rewrites the hooks but not a preserved settings file, which
   keeps the old command until the adopter merges the object `init`
   prints (`docs/v0-spec.md:3818-3825`, `:3965-3968`); Edit 6 states it.
8. **The plugin's copy (#338).** Edit 8 of
   `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:374-379`
   carries the same `prime` chain without the marker, and its Status
   (`:36`) lists Edit 8 as unapplied. Edit 7 below corrects that text so
   story S3 applies it with the marker. The plugin command has no
   hooks-active guard, so item 7 does not reach it.

## Inline delta

### Edit 1 — §6.1, the journal bullet (`docs/v0-spec.md:2774-2787`)

Before:

```
  inside a verb. Seven groups, nested two levels except the `flags` map inside `cmd`,
  one level deeper, forced by "flag names with their values" below:
  `inv` (id,
  start, duration, pid/ppid, instance digest, repository basename,
  build, os/arch — never an absolute path), `sess` (session key and its
  source), `caller` (hook · claude · tty · other), `cmd` (verb, subverb,
  positionals, flag names **with their values**, and `argv` **only** when
  the code is `usage` or the verb is unknown), `result` (exit, code,
  message, row count, touched entity ids), `state` (frontier counts,
  active epic slugs, schema version, database size — from a connection
  the verb already holds, **absent** otherwise, and never the divergence
  check or the git-shelling staleness scan, which `prime` alone records),
  and `env` (a closed allowlist of variable **names** with a boolean
  presence, never a value). Every field is bounded by the schema, never
```

After:

```
  inside a verb. The record carries one top-level integer,
  `record_shape`, naming the shape it follows — **2** for the shape
  stated here, a record without the field being shape 1 — and then
  carries seven groups, nested two levels except the `flags` map inside `cmd`,
  one level deeper, forced by "flag names with their values" below:
  `inv` (id,
  start, duration, pid/ppid, instance digest, repository basename,
  build, os/arch — never an absolute path), `sess` (session key and its
  source), `caller` (hook · claude · tty · other), `cmd` (verb, subverb,
  positionals, flag names **with their values**, a `help` boolean, true
  only when the invocation was answered with a help page — a help or
  version token in the verb slot is recorded as the verb `<help>`, and
  `version` is no help page, so it leaves `help` false; a help
  token after a verb or subverb keeps that verb and subverb in the
  record; a bare `strk` or a two-level verb given no subverb prints its
  page and is a `usage` refusal at exit 2, `help` false —
  and `argv` **only** when the code is `usage` or the verb is unknown,
  each token clipped to 40 runes with §5.9's `…` marker), `result`
  (exit, code, message, row count, `wrote_row` — the invocation
  committed a tracker row — and `wrote_file` — it replaced the database
  file or regenerated the tracked dump or `STATE.md` — so `load` sets
  `wrote_file` on every rebuild and `wrote_row` only when it converts a
  pending skip marker, and the touched entities as `{t, id}` pairs, `t`
  from the closed set `task` · `story` · `epic` · `criterion` · `path` ·
  `link` · `artifact` · `config`; the pending skip marker is a file flag,
  not an entity, and is never listed), `state` (frontier counts,
  active epic slugs, schema version, database size — from a connection
  the verb already holds, **absent** otherwise, and never the divergence
  check or the git-shelling staleness scan, which `prime` alone records),
  and `env` (a closed allowlist of variable **names** with a boolean
  presence, never a value). Every field is bounded by the schema, never
```

### Edit 2 — §9, the quoted `pre-commit` (`docs/v0-spec.md:3981-3983`)

Before:

```
#!/bin/sh
STRK_CALLER=hook; export STRK_CALLER
command -v strk >/dev/null 2>&1 || {
```

After:

```
#!/bin/sh
STRK_CALLER=hook; export STRK_CALLER
: strk-gate pre-commit
command -v strk >/dev/null 2>&1 || {
```

### Edit 3 — §9, the hook marker (`docs/v0-spec.md:4022-4027`)

Before:

```
Both generated hooks export `STRK_CALLER=hook` before their first
call, so §6.1's journal can tell the gate's own invocations from a
session's (amendment `the-binary-keeps-a-journal-of-every-invocation`,
task **#254**): the pre-commit alone runs five verbs per commit,
including a `prime`, and without the marker every measurement of how a
session begins is wrong by that traffic.
```

After:

```
Both generated hooks export `STRK_CALLER=hook` before their first
call, and so does §11.1's generated SessionStart hook, so §6.1's
journal can tell automation's invocations from a
session's (amendments `the-binary-keeps-a-journal-of-every-invocation`,
task **#254**, and `the-journal-record-names-its-shape`, task **#321**):
the pre-commit alone runs five verbs per commit,
including a `prime`, the SessionStart hook a `prime` per session, and
without the marker every measurement of how a
session begins is wrong by that traffic. The generated `pre-commit`
also declares the live no-op line `: strk-gate pre-commit`, which
§11.1's hooks-active check matches (task **#318**).
```

### Edit 4 — §9, "Running the tool" (`docs/v0-spec.md:3843-3844`)

Before:

```
  replaces probing the environment: `strk prime` either answers
  or names its refusal.
```

After:

```
  replaces probing the environment: `strk prime` either answers
  or names its refusal. It also tells any script or hook that runs
  `strk` on an agent's behalf to set `STRK_CALLER=hook`, so §6.1's
  journal records that traffic as `hook` and not as the agent's.
```

### Edit 5 — §11.1, the SessionStart command (`docs/v0-spec.md:4258`)

Before:

```
  "command": "sh -c 'h=$(git rev-parse --git-path hooks 2>/dev/null); if [ -z \"$h\" ] || [ ! -x \"$h/pre-commit\" ] || ! sed \"s/#.*//\" \"$h/pre-commit\" 2>/dev/null | grep -q selftracked; then echo \"strk: WARNING git hooks are NOT active in this clone \u2014 the pre-commit gate will not run, and the tracked dump and STATE.md will not be refreshed or staged. If this repository runs no git hooks of its own, activate with: git config core.hooksPath .selftracked/hooks \u2014 if it does run its own, chain .selftracked/hooks/pre-commit from them instead, because repointing core.hooksPath would disable them; strk init prints both recipes. (repo-tracked hooks execute on your machine \u2014 enable only on repos you trust.)\"; fi; strk prime 2>/dev/null || { strk load >/dev/null 2>&1 && strk prime; } || echo \"strk: state unavailable \u2014 run strk load (if load refuses a newer dump, upgrade strk); see .selftracked/dump.sql\"'"}]}]}}
```

After:

```
  "command": "sh -c 'STRK_CALLER=hook; export STRK_CALLER; h=$(git rev-parse --git-path hooks 2>/dev/null); if [ -z \"$h\" ] || [ ! -x \"$h/pre-commit\" ] || ! sed \"s/#.*//\" \"$h/pre-commit\" 2>/dev/null | grep -Fq -e \": strk-gate\" -e .selftracked/hooks/; then echo \"strk: WARNING git hooks are NOT active in this clone \u2014 the pre-commit gate will not run, and the tracked dump and STATE.md will not be refreshed or staged. If this repository runs no git hooks of its own, activate with: git config core.hooksPath .selftracked/hooks \u2014 if it does run its own, chain .selftracked/hooks/pre-commit from them instead, because repointing core.hooksPath would disable them; strk init prints both recipes. (repo-tracked hooks execute on your machine \u2014 enable only on repos you trust.)\"; fi; strk prime 2>/dev/null || { strk load >/dev/null 2>&1 && strk prime; } || echo \"strk: state unavailable \u2014 run strk load (if load refuses a newer dump, upgrade strk); see .selftracked/dump.sql\"'"}]}]}}
```

### Edit 6 — §11.1, the guard clause (`docs/v0-spec.md:4266-4268`)

Before:

```
when that location's `pre-commit` exists, carries an executable bit, and
names `selftracked` on a line outside a `#` comment, which is §7's R11
first clause (the location IS the generated directory) and second clause (a
```

After:

```
when that location's `pre-commit` exists, carries an executable bit, and
carries, on a line outside a `#` comment, either the `: strk-gate`
marker the generated `pre-commit` declares (§9) or the
`.selftracked/hooks/` reference a chaining wrapper makes — never merely
the word `selftracked` (task **#318**) — which is §7's R11
first clause (the location IS the generated directory) and second clause (a
```

Before (`docs/v0-spec.md:4282`):

```
rule. **Every branch writes plain text, and that is what makes the hook
```

After:

```
rule. A `pre-commit` generated before the `: strk-gate` marker makes this
guard warn until `init --force` rewrites `.selftracked/hooks/`; that run
preserves an existing `.claude/settings.json` (§9), whose older command —
no `STRK_CALLER` export, the older check — stays until the adopter
merges the object `init` prints, so an existing adopter gains both only
through that merge. **Every branch writes plain text, and that is what makes the hook
```

### Edit 7 — the plugin proposal's Edit 8 (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:374-377`)

Before:

```
> ```sh
> if [ -d .selftracked ]; then
>   cat "${CLAUDE_PLUGIN_ROOT}/hooks/rule.txt"
>   strk prime 2>/dev/null || { strk load >/dev/null 2>&1 && strk prime; }
```

After:

```
> ```sh
> if [ -d .selftracked ]; then
>   STRK_CALLER=hook; export STRK_CALLER
>   cat "${CLAUDE_PLUGIN_ROOT}/hooks/rule.txt"
>   strk prime 2>/dev/null || { strk load >/dev/null 2>&1 && strk prime; }
```

The same proposal's Status (`:36`) records the correction. Before (its
tail):

```
Edits 2-5 and 7-11 get their own round when they land.
```

After (D being the date of application):

```
Edits 2-5 and 7-11 get their own round when they land. Edit 8 corrected
by `the-journal-record-names-its-shape` (#338) on D under this
ratification.
```

### Edit 8 — the revision history (`docs/v0-spec.md:13`, `:1763`)

Line 13: `revision 3.146` becomes the next free revision.

Before (the running paragraph's tail):

```
`plugin-implementation`) (rev 3.146) → this revision.
```

After (N being the next free revision):

```
`plugin-implementation`) (rev 3.146) → the journal record names its
shape: every record carries `record_shape`, 2 for the shape §6.1 now
states; `cmd` gains a `help` marker and a 40-rune clip on `argv`;
`result` gains `wrote_row` and `wrote_file` and types its touched ids;
the SessionStart hook exports `STRK_CALLER=hook` and detects live git
hooks by a marker the generated `pre-commit` declares
(`the-journal-record-names-its-shape`, §6.1, §9, §11.1; story S7, epic
`telemetry`) (rev N) → this revision.
```

## Status

Accepted; applied — see the applying commit. Size class: full. Review tier under
`.claude/critic-lenses.md` §0: FULL — the change reaches a hook and
scaffold templates ("code, scripts, hooks"); the round is the combined
FULL round of #337's step 7. Applying it also touches
`internal/scaffold/templates/claude_settings.json`,
`internal/scaffold/templates/hooks/pre-commit`, their goldens (by
`-update-golden`), `internal/scaffold/content_test.go`,
`internal/scaffold/templates/PROMPT.md` and its golden
`internal/scaffold/testdata/golden/PROMPT.md` (Edit 4), this
repository's installed copies including `PROMPT.md`, this repository's
`.claude/settings.json` (the export only: its command has no guard), a test that runs the detector against
generated `pre-commit` hooks (with the marker: silent; one generated
before it: warns; a chaining wrapper: silent; #318's ruling), and `internal/telemetry`, `internal/cli`
and `internal/verb` for the record fields.

## Ratification

2026-09-17 — the owner ratified this proposal as drafted.

Rulings already given, recorded by meaning: 2026-09-15 — option B of the
journal problems study is taken up as story S7 (#326). 2026-09-17 — S7
and S8 are worked as one batch with one record shape version, both
amendments applied before the implementation commit (#337); #318 joins
the batch and rides #321's edit of the SessionStart command (#337, #318).
