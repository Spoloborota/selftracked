# Change: the specification points to the hooks it used to copy

Size class: full.

## Rationale

The specification copied two pieces of code verbatim: §9 the whole
generated `pre-commit` (the template `init` installs), and §11.1 and §11.5
the two hook members of the plugin's `plugin/hooks/hooks.json`. Two §16
gate steps, the spec-fence step and the settings-fence step, held each copy
equal to its file, with four scripts of their own (two gates, two red
fixtures).

Every change of those files was therefore made twice. Over the 90 days
before 2026-12-05, 16 commits changed the `pre-commit` template or
`hooks.json`, and all 16 also changed `docs/v0-spec.md` (`git log
--since=90.days.ago` per file, then `git show --name-only`; the count does
not separate a quoted-block edit from a revision-history line in the same
commit, so it is an upper bound). The research behind this change is
`docs/research/2026-12-05-development-flow-excess.md`, candidate P6.

The specification now describes what the hook does and names the file; the
file is the text. The two steps and their scripts go.

§5's SQL stays quoted, with its schema-fence step: `internal/schema/ddl.sql`
is frozen per schema version, so its comments cannot take §5's
per-amendment reasons, and §5's comments are the data model's description.
Over the same 90 days it cost one double edit.

## Inline delta

The text removed by Edits 1, 3, 4 and 6 is the text at commit `25c7105`.
It is not repeated here because it would exceed this class's 16 KB.

### Edit 1 — §9, the generated `pre-commit`

Before: the line "Generated `pre-commit`:", the blank line after it, and
the fenced `sh` block that follows it, ending at the block's closing fence.

After:

```
The generated `pre-commit` is the file `init` installs,
`internal/scaffold/templates/hooks/pre-commit`; this section states what it
does and does not copy it. In order: it exits 0 with a notice when `strk`
is not on `PATH`; on `STRK_SKIP=1` it records a skip marker (`gate
skip-mark`) and exits 0; it runs `verify --fast --quiet` and refuses the
commit on a red result, on a schema newer or older than the binary (naming
the upgrade or `migrate`) and on a run that did not complete; it runs
`prime --json`, refuses the commit when that run does not complete and,
on a dump divergence, refuses it and names the recovery (`load --force`
when the database holds nothing unsynced, otherwise the choice between
`load --force` and `dump`); it runs `dump` and
`state` and stages the dump and the `STATE.md` path `state` printed,
aborting the commit if any of these fails; and, when `HEAD` exists, it runs
`stale --since HEAD` without failing the commit. The refusal texts are the
file's.
```

### Edit 2 — §11, the plugin's parts

Before:

```
call and the script it runs. §16's settings-fence step compares the
plugin's PreToolUse member — the dispatcher — with §11.5.
```

After:

```
call and the script it runs.
```

### Edit 3 — §11.1, the SessionStart command

Before: the fenced `sh` block directly under the heading `### 11.1
SessionStart hook + \`prime\` contract`, one line long.

After:

```
The plugin's `plugin/hooks/hooks.json` registers the hook as a
`SessionStart` command that runs `scripts/session-start.sh` under
`/bin/sh`.
```

### Edit 4 — §11.5, the version gate's member

Before: the fenced `json` block directly under the heading `### 11.5
Version gate`, one line long.

After:

```
The plugin's `plugin/hooks/hooks.json` registers the gate as a
`PreToolUse` member matching `Bash`, with a 5-second timeout, whose
command runs `scripts/pre-tool-use.sh` under `/bin/sh`.
```

### Edit 5 — §16, the binary-name step

Before:

```
  and `strk gate` runs only inside the hooks the hook-fence step holds
  verbatim; an old-name
```

After:

```
  and `strk gate` runs only inside the generated hooks; an old-name
```

### Edit 6 — §16, two steps removed

Before: the list items beginning "- **Spec-fence step** (amendment
`the-hook-copies-are-gated`):" and "- **Settings-fence step** (amendment
`the-fence-covers-the-sessionstart-command`;", up to the item beginning
"- **Schema-fence step**".

After: nothing; the schema-fence step follows the step before them.

### Edit 7 — §1, revision history

Before:

```
(rev 3.224) → this revision.
```

After:

```
(rev 3.224) → the specification points to the hooks it used to copy:
§9 describes the generated `pre-commit` and names its file, §11.1 and
§11.5 name the plugin's `hooks.json` members, and §16's spec-fence and
settings-fence steps are removed
(`the-spec-points-to-the-hooks-it-copied`, §9, §11, §11.1, §11.5, §16;
task **#527**)
(rev 3.225) → this revision.
```

The Status line moves from revision 3.224 to 3.225.

### Edit 8 — the files

- `Makefile`: the `check-hook-fence` and `check-settings-fence` targets
  and their place in `gates` are removed.
- `scripts/check-hook-fence.sh`, `scripts/check-hook-fence-fixture.sh`,
  `scripts/check-settings-fence.py`, `scripts/check-settings-fence-fixture.sh`
  are deleted.
- `docs/v0-entity-state-reference.md`, revision 65: §9 loses the two
  steps' rows; E-HOOKS invariant (f) counts three copies of the generated
  `pre-commit` instead of four.
- `docs/v0-test-design.md`, revision 126: the seven rows of the two steps,
  `TC-OBS-149` to `TC-OBS-151` and `TC-OBS-160` to `TC-OBS-163`, are
  deleted; §13 falls from 1969 to 1962 cases.

## Status

Accepted on the owner's word of 2026-12-05 (Ratification); applied
2026-12-05, task **#527**. Review: it changes the meaning of the
specification, so by the owner's threshold of 2026-12-05 recorded on #523
one independent verifier read it before the applying commit: ACCEPTABLE,
four minor findings. Two were fixed (the `prime` refusal named in Edit 1;
Edit 5's line reflowed), one is accepted (the Before of a removed block
is given by its boundaries at `25c7105`, for the size class), and one is
the session's ruling below, reported to the owner. `make gates` exit 0.

## Ratification

- 2026-12-05, PO, by meaning, recorded on #525: of the flow research's
  candidates, only the specification's verbatim copies of code go. The
  specification points to the files instead of quoting them, and the gates
  that keep the copies equal are removed with their fixtures. Everything
  else written for unproven risks stays as it is.
- Ruled by the session within that word: §5's SQL stays quoted. Removing
  it would mean editing `internal/schema/ddl.sql`, which is a schema
  version change and the owner's decision, and it cost one double edit in
  90 days.
