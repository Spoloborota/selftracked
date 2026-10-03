# Change: the old binary name is gated

Target: `docs/v0-spec.md` at revision 3.169 — §16's gate list, one new
bullet before the tracked-tracker `verify` step. Revision bump: **the next
free revision** at application. Size class **full** (the applying commit
carries the gate script, its fixture and the Makefile row). Task **#320**,
epic `plugin-implementation`, story S3 (the S3 application plan's step 4,
`docs/research/2026-09-28-s3-application-plan.md`).

## Rationale

- The rename to `strk` is ratified in §6.1 (`docs/v0-spec.md:1724-1733`):
  `strk` is the only name an invocation, usage string, version string, hook,
  generated document or example uses, and `selftracked` keeps every
  non-invocation use. Nothing mechanical holds that sentence: it was
  guarded only by a sweep typed into critic round R4's contract, and the
  `gates` target runs no check that the old name reappears as an invoked
  command (task #320, named as an architectural risk at R4's closure,
  `docs/research/2026-09-14-r4-critic-round-outcome.md`; the owner's word of
  2026-09-14 was to register it, the plan of 2026-09-28 lands it with the
  scaffold narrowing).
- A sweep of the tracked tree on 2026-10-03 found old-name invocations
  only in files that quote the past on purpose (dated evidence, proposals,
  the accepted decision records, the frozen execution plan, the bootstrap
  corpus, the tracker's data) and in two revision entries of the spec
  itself, which the allow file lists verbatim; the gate lands green and
  refuses only a regression.

## Inline delta

### Edit 1 — §16, a new gate bullet

Before:

```
- **Tracked-tracker `verify` step** (amendment
  `the-gate-names-its-partition`): CI runs full `strk verify`
```

After:

```
- **Binary-name step** (amendment `the-old-binary-name-is-gated`; task
  **#320**): `make gates` fails when a tracked file carries the old binary
  name in an invocation shape — the old name, whitespace, optional
  `--flag` words and a verb of §6.2 (or `--version` or `--json` alone),
  in prose, in a code span or on a command line alike; an `exec` of the
  old name; or the old name under `bin/` or `cmd/` — the mechanical form
  of §6.1's rename sentence, whose allowlist is that sentence itself:
  `selftracked` keeps the project's name, the module path, the
  `.selftracked/` directory, the `SELFTRACKED_*` variables and the
  plugin's name, and none of those matches the shape. Four properties are
  normative. (1) **Two verbs are left off the list and said so**: `dump`,
  because `-- selftracked dump …` is §8.5's header and "a selftracked
  dump" is prose, and `gate`, because "the selftracked gate" is §9's prose
  and `strk gate` runs only inside the hooks the hook-fence step holds
  verbatim; an old-name `dump` invocation is the one shape the step
  knowingly lets through, and a prose phrase that happens to pair the name
  with a verb is reworded, the step being the stricter side. (2)
  **Tracked files that quote the past on purpose are left out by name**:
  dated evidence under `docs/research/` and `docs/stage-openings/`,
  proposals under `openspec/changes/`, the accepted decision records under
  `docs/decisions/`, the frozen execution plan, the bootstrap corpus and
  the tracker's own data (`.selftracked/dump.sql`, `STATE.md`); the step's
  own script, fixture and allow file carry the pattern and are left out
  too. (3) **A living document's own history is allowed line by line**:
  a short allow file of verbatim lines, each with its path (this
  document's revision entries that quote the pre-rename hook), is matched
  whole and per file, so a moved line stays allowed and the same text in
  another file, or a new invocation, is never covered by accident. (4) A **red
  fixture proves it fails**: on a scratch tree the permitted uses and an
  allowed line exit 0 while each refused shape — before a verb, in a code
  span, with a flag, with more spaces, after `exec`, under `bin/` and
  `cmd/` — exits non-zero naming the file and line. It runs inside
  `gates` and reports the number of files swept, so an emptied file list
  cannot pass as green.
- **Tracked-tracker `verify` step** (amendment
  `the-gate-names-its-partition`): CI runs full `strk verify`
```

### Edit 2 — §1, revision history

Before:

```
(rev 3.169) → this revision.
```

After:

```
(rev 3.169) → the old binary name is gated: §16 gains the binary-name
step, the mechanical form of §6.1's rename sentence
(`the-old-binary-name-is-gated`, §16; epic `plugin-implementation`, story
S3, task **#320**)
(rev the next free revision) → this revision.
```

## Status

Accepted — it mechanises a sentence the owner ratified (§6.1, the rename
of 2026-09-03 and `the-env-vars-follow-the-binary-rename`) on the plan the
owner accepted (step 4 of the S3 application plan); applied 2026-10-03 as
revision 3.170 by the commit that carries this proposal. Size class: full.
Review tier under `.claude/critic-lenses.md` §0: LIGHT (a repository gate
over text; no hook, no verb), held with story S3's round (task **#386**) — round held: `docs/research/2026-10-03-386-critic-round-outcome.md`.
An independent verifier re-derived the gate and this text on 2026-10-03:
FAIL on the first pass (a code-span and flag-prefix hole), PASS on the
widened pattern.

## Ratification

Owner rulings, recorded in English by meaning: the binary is `strk` and
`selftracked` keeps only its non-invocation uses (2026-09-03, §6.1); task
#320 registered at R4's closure (2026-09-14) and scheduled by the S3
application plan's step 4 ("#320's gate lands here"), which the owner
accepted on 2026-09-28.
