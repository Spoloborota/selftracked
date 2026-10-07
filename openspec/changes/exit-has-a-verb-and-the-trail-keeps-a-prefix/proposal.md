# Change: exit has a verb and the trail keeps a prefix

Target: `docs/v0-spec.md` at revision 3.185 — §5.9's `detail` contract (the
DDL comment), §6.2's `create` row and verb table, §8.6's gate-mode
sentence, §14's redaction sentence, §1's history (six edits). Revision
bump: **the next free revision** at application. Size class **full** (a new
verb, Go, tests, the agent contract, both READMEs). Task **#419**, epic
`plugin-implementation`, story S4.

## Rationale

Finding 10 of the adoption-friction review
(`docs/research/2026-10-02-adoption-friction-group-d-trust-exit-security.md`,
"Finding 10"): a secret pasted into a note is withdrawn by no verb and
survives in the `create` event's detail verbatim — a 3,000-character note
produced a 3,116-character `create` line — while the uninstall recipe was
manual and incomplete, and every clone that activated the hooks holds a
`core.hooksPath` that no committed removal reaches: a stale value makes
every later commit fail with a missing hook. The owner ruled options A, D
and B as recommended on 2026-10-03, and C — a redaction door — deferred as
an explicit accept (`docs/research/2026-10-03-plugin-epic-plan.md`, "The
owner ruled on 2026-10-03"; #419's note). Option A, the README's
permanence section and the recipe, landed with the S3 cutover
(`README.md`, "Permanence, before you start" and "Uninstall"). This
amendment lands D and B and states the accept of C: `create`'s detail keeps
the same 40-rune prefix `edit` keeps on both operands, the title and the
note (`internal/verb/tasks_edit.go`, `editPrefix`), so an edited note
leaves at most a prefix at `HEAD`. This **supersedes** one sentence of
amendment `create-notes-reach-the-trail` ("The note rides unbounded …
bounding it would also defeat the purpose: a truncated note is not a
surviving note"): the purpose that amendment served — a `set-status`
without `--note` must not erase a create-time note from every surface —
is kept by the prefix, which still marks that a note existed and what it
began with, and the trade it accepts is the one `edit` already carries:
a note overwritten before any commit survives only as its prefix (state
trails git by one commit, §8.3). A
`strk uninstall` verb performs the one per-clone step a committed removal
cannot — unsetting `core.hooksPath` only when it points at
`.selftracked/hooks` — previews everything under `--dry-run`, and lists
what remains the human's; and §14 states that v0 has no redaction door by
the owner's accepted position.

## Inline delta

### Edit 1 — §5.9, the `detail` contract

Before:

```
-- status transitions the `--note` text, for `story` events the block reason
-- / unblock resolution, and for `create` the title PLUS the `--note` text
-- verbatim when one was given (amendment `create-notes-reach-the-trail`).
```

After:

```
-- status transitions the `--note` text, for `story` events the block reason
-- / unblock resolution, and for `create` the title PLUS the `--note` text
-- when one was given (amendment `create-notes-reach-the-trail`), title and
-- note EACH bounded to the same 40-rune prefix `edit` keeps (amendment
-- `exit-has-a-verb-and-the-trail-keeps-a-prefix`, task #419, superseding
-- that amendment's "the note rides unbounded"): the prefix still shows
-- that a note existed and how it began, the full text lives in the row
-- and in every dump committed while the row held it, and an edited note
-- leaves at most a prefix at HEAD rather than its whole text — the same
-- stated limitation `edit` carries, a value overwritten before any commit
-- surviving only as its prefix (§8.3).
```

### Edit 2 — §6.2, the `create` row (a fragment of the row's one line, applied inline)

Before:

```
The `create` events row's detail carries the title **and, when `--note` is given, that note verbatim** (amendment `create-notes-reach-the-trail`; the detail contract is §5.9's):
```

After:

```
The `create` events row's detail carries the title **and, when `--note` is given, that note, each bounded to §5.9's 40-rune prefix as `edit`'s operands are** (amendments `create-notes-reach-the-trail` and `exit-has-a-verb-and-the-trail-keeps-a-prefix`, task **#419**, the second superseding the first's "the note rides unbounded"; the detail contract is §5.9's):
```

### Edit 3 — §6.2, the verb table and the deferred list

Before:

```
| `gate` | `gate skip-mark` | Writes the gitignored `.selftracked/skip-pending` marker (called by the pre-commit skip path; no DB write mid-commit). The next write verb — or `load`, which is what runs after a divergence — converts the marker into a `gate-skip` events row; `verify` (incl. `--fast`, R15) reports a pending marker meanwhile. Honest limit: the marker is per-machine; a skip followed by *nothing* is visible only on the machine that skipped. |

Deferred verbs (§17): `search` (FTS5), `stats`, `events archive`, `redact`,
`story move/split`, priority/rank ordering, MCP server.
```

After:

```
| `gate` | `gate skip-mark` | Writes the gitignored `.selftracked/skip-pending` marker (called by the pre-commit skip path; no DB write mid-commit). The next write verb — or `load`, which is what runs after a divergence — converts the marker into a `gate-skip` events row; `verify` (incl. `--fast`, R15) reports a pending marker meanwhile. Honest limit: the marker is per-machine; a skip followed by *nothing* is visible only on the machine that skipped. |
| `uninstall` | `uninstall [--dry-run]` | The per-clone exit step (amendment `exit-has-a-verb-and-the-trail-keeps-a-prefix`, task **#419**). It first asks git for the work tree's top level (`git rev-parse --show-toplevel`): a directory in no repository, inside `.git` or in a bare repository is git's own refusal, exit 1; git absent → exit 2 (§6.1). It then reads the repository's own `core.hooksPath` (`git config --local --get`) and unsets it (`--local --unset`) when, and only when, the value names `.selftracked/hooks` in any spelling that cleans to it; a value naming anything else is left as it is and reported, with the chained-line instruction, and an unset value is reported as nothing to do. It then lists what is present in this clone — resolved against that top level, so the verb answers the same from any directory of the repository — of what a committed removal and the adopter's own files still hold: `.selftracked/`, `STATE.md` at the root or in the instance, a `.claude/settings.json` that names `strk` or `selftracked`; and it prints the remaining steps: the commit, the plugin's uninstall command, and that the dump's history stays in git. `--dry-run` prints the same report and changes nothing. No database is opened and no event is written; its version gate runs **neither** comparison (§8.6): it opens no database, and a tracked dump newer than this binary must not stop a clone from leaving. `--json`: `{"action":"uninstall","dry_run":B,"hooks_path":"V","unset":B,"present":[P…]}`, `V` the value read or `""` when unset, each `P` one of the strings `.selftracked/`, `STATE.md`, `.selftracked/STATE.md`, `.claude/settings.json (names strk or selftracked)`, in that order. |

Deferred verbs (§17): `search` (FTS5), `stats`, `events archive`, `redact`
(the owner's accepted position, 2026-10-03: v0 has no redaction door, and
text written into the tracker is withdrawn only by a history rewrite —
§14), `story move/split`, priority/rank ordering, MCP server.
```

### Edit 4 — §8.6, the gate's modes

Before:

```
  `telemetry` verb's gate, every sub included, is (i) alone, as `load`'s
  is: none of its subs opens the database, so (ii) has no subject, and a
  migration run inside §11.4's hook would go unannounced and could be cut
  by its timeout (amendment `the-telemetry-verb-never-migrates`). The
```

After:

```
  `telemetry` verb's gate, every sub included, is (i) alone, as `load`'s
  is: none of its subs opens the database, so (ii) has no subject, and a
  migration run inside §11.4's hook would go unannounced and could be cut
  by its timeout (amendment `the-telemetry-verb-never-migrates`).
  `uninstall`'s gate runs neither comparison (amendment
  `exit-has-a-verb-and-the-trail-keeps-a-prefix`): it opens no database,
  and a tracked dump newer than this binary — the state an older binary
  meets after a teammate's upgrade — must not stop a clone from leaving;
  it is the one verb besides `prime`'s non-fatal report that passes a
  newer dump, and it reads nothing of it. The
```

### Edit 5 — §14, the redaction sentence

Before:

```
  `init` and the plugin's contract carry this warning; `redact` tooling is deferred
  (§17). The pre-commit hook *visibly* stages the refreshed dump (echoed
```

After:

```
  `init` and the plugin's contract carry this warning; `redact` tooling is deferred
  (§17) by the owner's accepted position of 2026-10-03: v0 has no
  redaction door, text written into the tracker is withdrawn only by a
  history rewrite on every clone, the README says so before its quick
  start, and `create`'s event detail keeps a bounded prefix of the title
  and the note so an edit leaves less behind (§5.9; amendment
  `exit-has-a-verb-and-the-trail-keeps-a-prefix`, task **#419**). The
  pre-commit hook *visibly* stages the refreshed dump (echoed
```

### Edit 6 — §1, revision history

Before:

```
(rev 3.185) → this revision.
```

After:

```
(rev 3.185) → exit has a verb and the trail keeps a prefix: `uninstall`
unsets a `core.hooksPath` that names `.selftracked/hooks` and previews the
rest, `create`'s detail bounds title and note to `edit`'s prefix, the
redaction deferral is the owner's accepted position
(`exit-has-a-verb-and-the-trail-keeps-a-prefix`, §5.9, §6.2, §8.6, §14;
epic `plugin-implementation`, story S4, task **#419**)
(rev the next free revision) → this revision.
```

## Code, tests and plugin text that land with the text

- `internal/verb/uninstall.go` (new): the verb, its help page (the git
  configuration write named in its notes), the git
  calls — the probe `rev-parse --show-toplevel` (it fails inside `.git`
  and in a bare repository, where there is no work tree), then
  `config --local --get` and `config --local --unset` — with §6.1's
  failure classes, the present list resolved against that top level; `internal/migrate/cligate.go`: `uninstall` skips both
  comparisons; `internal/verb/tasks.go`: registered;
  `internal/verb/tasks_create.go`: `createDetail` bounds title and note.
  Tests: the verb's branches in a scratch git repository (unset, elsewhere,
  absent, dry run, from a subdirectory, no git repository, inside `.git`,
  no git on `PATH`, a newer tracked dump), the create detail's prefix on both
  operands; the JSON sweep takes the new door; fixtures that spelled a long
  create note follow.
- `plugin/skills/selftracked/references/PROMPT.md`: the catalog gains
  `uninstall [--dry-run]`. `README.md` "Uninstall" step 2 and
  `plugin/README.md` "Uninstall" name the verb as the per-clone step.

## Status

Accepted on the ruling below; applied 2026-10-05 as revision 3.186 by the
commit that carries this proposal, text and code in one commit. Size class
**full**. Tier **FULL** (a new verb that writes git configuration,
`.claude/critic-lenses.md` §0), held as round #461 (round held:
docs/research/2026-10-07-461-critic-round-outcome.md). Text
verified independently (pass 1 FAIL, three major and four minor findings
fixed; pass 2 FAIL, one major; pass 3 PASS); the applied text and code were
re-derived by an independent verifier before the commit (outcome in the
applying commit's message).

## Ratification

Owner ruling, 2026-10-03, by meaning: finding 10's options A, D and B
accepted as recommended, C deferred as an explicit, owner-ratified accept
sentence. Option D's "the same 40-rune prefix `edit` keeps" is read as
`edit` applies it — to every operand, title and note alike. Beyond the
ruling, this text decides: `uninstall` acts on `core.hooksPath` alone and
only lists the rest, because every other step of leaving is a commit or an
edit of the adopter's own files, which no verb makes for them; the gate
runs neither comparison, so a dump newer than the binary does not stop a
clone from leaving (comparison (i) alone would refuse it, as it does for
`load` and `telemetry`); and the superseded sentence of
`create-notes-reach-the-trail` is named, not silently overwritten.
