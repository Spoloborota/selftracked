# Change: the journal record moves to shape five

Target: `docs/v0-spec.md` at revision 3.194 — §6.1, the journal bullet's
record description; the revision history. Revision bump: **the next free
revision** at application. Size class **full**. Pack of two, this one
first; `telemetry-status-counts-dropped-records` follows. Task **#483**
(closes **#360**), epic `telemetry`, story S11.

## Rationale

The S11 audit (`docs/research/2026-10-08-482-telemetry-data-quality-audit.md`,
sections 2 to 4) found five gaps that distort every analysis of the
journal:

- a help page's topic is not recorded: every `strk help TOPIC` is a bare
  `<help>` (section 2, finding 1; `internal/cli/dispatch.go:168-171`);
- `start` has one-second resolution, so most of an agent's calls share a
  second with another and cannot be ordered (section 4);
- `build` is `0.0.0-dev` on every development binary, so a record cannot
  be tied to the code that wrote it (section 4;
  `internal/version/version.go:6`);
- positionals and flag values are unbounded, against "every field is
  bounded by the schema" (section 3: 511 values over 200 runes, the
  longest 15,056), and so is `result.message` (one of 200,038 characters,
  `docs/research/2026-10-09-482-audit-follow-up-checks.md` section 6);
- `criterion` and `link` are in the `touched` set though no verb produces
  them (#360: 0 of 465 typed pairs).

The follow-up checks add one divergence between text and code: §6.1 says
`prime` alone records the divergence check, yet `prime` records only
`stale` (`internal/telemetry/record.go` at dc8946d, lines 81-85, against
the comment at 74-76 that repeats the rule), so signature S-05 cannot
be computed (#483's note).

The bounds come from the design study
(`docs/research/2026-09-03-journal-schema-and-loader.md:232-234` and
`:258`): 200 runes for a flag value (120 for a positional, which the
ruling raised to 200 so one bound covers both), 300 for a message; a
help topic is a
caller's token on a path that runs nothing, so it takes the 40 runes
`argv` already takes. Records already written keep their shape; the
analysis reads `record_shape`.

Code obligations: `RecordShape` 5; `inv.start` formatted to the
millisecond; `inv.rev` from the build's version-control settings; the
dispatcher records the tokens after a help or version token as the
`<help>` record's positionals; the record clips values and the message
and sets `cmd.clipped`; `TouchCriterion` and `TouchLink` leave the
vocabulary; `prime` publishes `divergence` beside `stale`. Tests for
each.

## Inline delta

### Edit 1 — §6.1, the journal record

Before:

```
  inside a verb. The record carries one top-level integer,
  `record_shape`, naming the shape it follows — **4** for the shape
  stated here, **3** for it with `corr` also open to `call`, `turn`,
  `agent`, `role` and `role_key` from the retired `--x-corr`, **2** for shape 3 without
  `corr`'s `trace` and `span` and
  `env`'s `TRACEPARENT`, a record without the field being shape 1 — and then
  carries eight groups, nested two levels except the `flags` map inside `cmd`,
  one level deeper, forced by "flag names with their values" below:
  `inv` (id,
  start, duration, pid/ppid, instance digest, repository basename,
  build, os/arch — never an absolute path), `sess` (session key and its
  source), `caller` (hook · claude · tty · other), `corr` (present when
  a valid trace context was inherited: `trace` and `span`, `digest12` of
  its trace id and span id — advisory fields, a caller being able to set
  the variable),
  `cmd` (verb, subverb,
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
  presence, never a value; a variable set to the empty string reads as
  absent). Every field is bounded by the schema, never
  by the data: the journal records the *shape* of an output — a count, a
  set of ids, a boolean — never the output, and never the instance salt.
```

After:

```
  inside a verb. The record carries one top-level integer,
  `record_shape`, naming the shape it follows — **5** for the shape
  stated here, **4** for it with `start` in whole seconds, no `rev`,
  `clipped` or `divergence`, a help topic unrecorded, positionals, flag
  values and `message` unbounded and `touched` open to `criterion` and
  `link`, **3** for shape 4 with `corr` also open to `call`, `turn`,
  `agent`, `role` and `role_key` from the retired `--x-corr`, **2** for shape 3 without
  `corr`'s `trace` and `span` and
  `env`'s `TRACEPARENT`, a record without the field being shape 1 — and then
  carries eight groups, nested two levels except the `flags` map inside `cmd`,
  one level deeper, forced by "flag names with their values" below:
  `inv` (id,
  start in UTC to the millisecond, duration, pid/ppid, instance digest,
  repository basename, build, `rev` — the first 12 hex digits of the
  version-control revision the binary was built from, `+dirty` appended
  when its tree was modified, absent when the build records none —
  os/arch — never an absolute path), `sess` (session key and its
  source), `caller` (hook · claude · tty · other), `corr` (present when
  a valid trace context was inherited: `trace` and `span`, `digest12` of
  its trace id and span id — advisory fields, a caller being able to set
  the variable),
  `cmd` (verb, subverb,
  positionals, flag names **with their values** (each positional and
  flag value clipped to 200 runes with §5.9's `…` marker, and `clipped`
  true when one was, absent otherwise; a clipped help topic or message
  is told by its marker alone), a `help` boolean, true
  only when the invocation was answered with a help page — a help or
  version token in the verb slot is recorded as the verb `<help>`, the
  tokens after it as its positionals, each clipped to 40 runes with the
  marker, so `strk help create` records the topic `create`, and
  `version` is no help page, so it leaves `help` false; a help
  token after a verb or subverb keeps that verb and subverb in the
  record; a bare `strk` or a two-level verb given no subverb prints its
  page and is a `usage` refusal at exit 2, `help` false —
  and `argv` **only** when the code is `usage` or the verb is unknown,
  each token clipped to 40 runes with §5.9's `…` marker), `result`
  (exit, code, message clipped to 300 runes with the marker, row count, `wrote_row` — the invocation
  committed a tracker row — and `wrote_file` — it replaced the database
  file or regenerated the tracked dump or `STATE.md` — so `load` sets
  `wrote_file` on every rebuild and `wrote_row` only when it converts a
  pending skip marker, and the touched entities as `{t, id}` pairs, `t`
  from the closed set `task` · `story` · `epic` · `path` · `artifact` ·
  `config`; the pending skip marker is a file flag,
  not an entity, and is never listed), `state` (frontier counts,
  active epic slugs, schema version, database size — from a connection
  the verb already holds, **absent** otherwise, and never the divergence
  check or the git-shelling staleness scan, which `prime` alone records,
  as the boolean `divergence` and the count `stale`, both absent from
  every other verb's record),
  and `env` (a closed allowlist of variable **names** with a boolean
  presence, never a value; a variable set to the empty string reads as
  absent). Every field is bounded by the schema, never
  by the data: the journal records the *shape* of an output — a count, a
  set of ids, a boolean — never the output, and never the instance salt.
```

### Edit 2 — §1, revision history

Before:

```
(rev 3.194) → this revision.
```

After:

```
(rev 3.194) → the journal
record moves to shape five: a help page's topic, `start` to the
millisecond, the build's revision as `rev`, positionals and flag values
clipped at 200 runes with `clipped`, `message` at 300, `criterion` and
`link` out of `touched`, `prime`'s `divergence`
(`the-journal-record-moves-to-shape-five`, §6.1; epic `telemetry`,
story S11, tasks **#483** and **#360**)
(rev the next free revision) → this revision.
```

## Status

Drafted 2026-10-09; size class **full**; review tier **FULL** by
`.claude/critic-lenses.md` section 0 (code), replaced on the owner's
word of 2026-10-09 by two independent verifiers under the main loop's
adjudication; outcome in
`docs/research/2026-10-09-483-verifier-review-outcome.md` (both
ACCEPTABLE, nine minor findings, eight applied, one answered).
Pack order: 1 of 2. Accepted 2026-10-09 on the ratification below;
applied as revision 3.195 by the commit that carries the pack and its
code.

## Ratification

Owner ruling, 2026-10-08, by meaning: question 1 of
`docs/research/2026-10-08-482-telemetry-data-quality-audit.md` section 7
accepted as recommended — one §6.1 amendment, record shape 5, carrying
the help topic, a millisecond start, a development build's revision,
values clipped at 200 runes with a clipped marker, and `criterion` and
`link` dropped from `touched`. Owner's word, 2026-10-09, by meaning:
work the telemetry epic autonomously, resolving forks by research
without waiting, and replace full critic rounds with a couple of
independent verifiers. Beyond the ruling, this text decides: the message
bound of 300 runes (#483's note, from the design study); the help
topic's 40-rune bound, which does not set `clipped`; `rev` for every
build that records a revision, not only development ones, as its first
12 hex digits with `+dirty` for a modified tree and absent when the build
records none; `prime`'s `divergence`, which brings the
record to what §6.1 already says.
