# Change: free-text flags are journalled as length and digest

Target: `docs/v0-spec.md` at revision 3.197 — §6.1 (`record_shape`, a
flag's value), §6.2's `telemetry` row (`tail`), §8.4 (file-sync
services), §9 (what `init` prints), §14 (the journal bullet) and the
revision history. Revision bump: **3.198**. Size class **full**. Task
**#422**, epic `plugin-implementation`, story S5.

## Rationale

`docs/research/2026-10-02-adoption-friction-group-d-trust-exit-security.md`,
finding 12: the journal kept every flag value as typed — a `--note`
holding a password was recorded whole, an `edit` that removed it from the
tracker left it in the journal, for 180 days; the contract's file-sync
line did not name the journal, and `init` said nothing about it. The
owner accepted options A then B (2026-10-03). Record shape 5 (revision
3.195) bounded each value at 200 runes but still records the text.

A free-text flag's text is not what the telemetry epic analyses: its
signatures read which flags were set, their shape and their repeats
(`docs/research/2026-10-09-490-signature-catalogue-at-shape-five.md`),
and a length and a digest keep all three. The rule is stated as an
allowlist of structured kinds rather than a list of free-text flags, so a
flag added later is digested until someone decides otherwise. The digest
is salted with the instance salt (§11.1), which the record never carries,
so a short secret cannot be found by hashing guesses; without a salt the
length alone is kept. The README already discloses the journal, its
retention and its switches; its wording follows the new rule.

Code obligations: `RecordShape` 6; the dispatcher marks each set flag as
structured or free text, a boolean flag being structured; the record
writes a free-text value as `len:N d:<12 hex>` (or `len:N`), a `legacy:`
reason as `legacy: ` and that form, and the same rule for a flag's value
inside `argv`; a test pins every registered flag's class; the instance
package gains a read-without-create value digest; `init` prints the
journal line; the agent contract's file-sync line and the README name the
journal and the new rule. Tests for each.

## Inline delta

Every Before block is one hit in `docs/v0-spec.md` (Edit 3 inside the
`telemetry` row).

### Edit 1 — §6.1, `record_shape`

Before:

```
  `record_shape`, naming the shape it follows — **5** for the shape
  stated here, **4** for it with `start` in whole seconds,
```

After:

```
  `record_shape`, naming the shape it follows — **6** for the shape
  stated here, **5** for it with every flag value recorded as typed and
  clipped, **4** for shape 5 with `start` in whole seconds,
```

### Edit 2 — §6.1, a flag's value

Before:

```
  positionals, flag names **with their values** (each positional and
  flag value clipped to 200 runes with §5.9's `…` marker, and `clipped`
  true when one was, absent otherwise; a clipped help topic or message
  is told by its marker alone), a `help` boolean, true
```

After:

```
  positionals, flag names **with their values** — a value as typed only
  for a boolean flag and for a flag that takes a number, a reference, a
  path, a commit citation or a member of a closed set, a commit
  citation's `legacy:` reason excepted; every other flag's value, free
  text such as `--note`, `--title`, `--goal`, `--why`, `--evidence`,
  `--gate` or `--dod`, recorded as `len:N`, N its rune count, followed by
  ` d:` and the first 12 hex digits of SHA-256 over the instance salt's
  bytes followed by the value's UTF-8 bytes when the salt exists (§11.1),
  so a repeat is visible and the text is not; a `legacy:` reason is
  recorded as `legacy: ` and that form (each positional and each value
  recorded as typed clipped to 200 runes with §5.9's `…` marker, and `clipped` true when one was,
  absent otherwise; a clipped help topic or message is told by its
  marker alone), a `help` boolean, true
```

### Edit 3 — §6.1, `argv`

Before:

```
  and `argv` **only** when the code is `usage` or the verb is unknown,
  each token clipped to 40 runes with §5.9's `…` marker), `result`
```

After:

```
  and `argv` **only** when the code is `usage` or the verb is unknown,
  each token clipped to 40 runes with §5.9's `…` marker, the token after
  a flag that takes a value, or the value after its `=`, recorded as that
  flag's value is above), `result`
```

### Edit 4 — §6.2, the `telemetry` row: `tail`

Before:

```
as recorded: the values other invocations typed, refused invocations' included, which exist nowhere else.
```

After:

```
as recorded: the positionals and structured flag values other invocations typed, refused invocations' included, which exist nowhere else, and a free-text flag's length and digest, never its text.
```

### Edit 5 — §8.4, file-sync services

Before:

```
- Repos synced by file-sync services: the generated docs instruct that git
  is the only sync medium and that `.selftracked/db.sqlite*` and the sidecar
  must be **excluded from the file-sync tool** — they are per-machine.
```

After:

```
- Repos synced by file-sync services: the generated docs instruct that git
  is the only sync medium and that `.selftracked/db.sqlite*`, the sidecar
  and the journal directory `.selftracked/journal/` must be **excluded
  from the file-sync tool** — they are per-machine.
```

### Edit 6 — §9, what `init` prints

Before:

```
`init` prints the per-machine activation
(`git config core.hooksPath .selftracked/hooks`) with the trust note:
repo-tracked hooks execute on your machine — enable only on repos you trust.
```

After:

```
`init` prints the per-machine activation
(`git config core.hooksPath .selftracked/hooks`) with the trust note:
repo-tracked hooks execute on your machine — enable only on repos you trust.
It also prints one line naming the journal (§6.1): where it lives, that a
free-text flag is kept as its length and digest, and `strk telemetry off`.
```

### Edit 7 — §14, the journal bullet

Before:

```
  records flag values, positionals, refusal messages and the repository
  directory's basename, so it holds whatever was typed.
```

After:

```
  records positionals, structured flag values, refusal messages and the
  repository directory's basename, so it holds much of what was typed,
  and of a free-text flag its length and a salted digest only.
```

### Edit 8 — §14, recorded as typed

Before:

```
  environment variable's value, the instance salt or a verb's output; a
  value the caller typed into a flag or a positional is recorded as
  typed, redacted only at export (§17), except `TRACEPARENT`, which §6.1
```

After:

```
  environment variable's value, the instance salt or a verb's output; a
  positional and a structured flag value the caller typed are recorded as
  typed, clipped (§6.1), and redacted only at export (§17). A free-text
  flag's text is never recorded, and neither is `TRACEPARENT`, which §6.1
```

### Edit 9 — §1, revision history

Before:

```
(rev 3.197) → this revision.
```

After:

```
(rev 3.197) → free-text
flags are journalled as length and digest: `record_shape` 6; a value as
typed only for a boolean, a number, a reference, a path, a commit
citation or a closed-set member, in `argv` too; `init` names the
journal; the file-sync exclusion names it
(`free-text-flags-are-journalled-as-length-and-digest`, §6.1, §6.2,
§8.4, §9, §14; epic `plugin-implementation`, story S5, task **#422**)
(rev 3.198) → this revision.
```

## Status

Drafted 2026-10-09; size class **full**; review tier **FULL** by
`.claude/critic-lenses.md` section 0 (code), replaced on the owner's word
of 2026-10-09 by two independent verifiers under the main loop's
adjudication; outcome in the dated document the applying commit names.

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 12 accepted as recommended
— disclose the journal (README, the file-sync exclusion, one line from
`init`), then record free-text flag values as length plus digest and keep
enumerated flags verbatim, by an amendment of §6.1 and §14 (#422).
Owner's word, 2026-10-09, by meaning: work autonomously and replace full
critic rounds with a couple of independent verifiers. Beyond the ruling,
this text decides: the allowlist of structured kinds instead of a list of
free-text flags, `--gate` and `--dod` being free text since their values
are often prose; `argv`'s flag values following the same rule, since a
refused call would otherwise keep what an accepted one drops; a
`legacy:` reason digested; the salted digest and the length-only fallback; the
`len:N d:<hex>` spelling; `record_shape` 6.
