# Change: runnable criteria run only when approved here

Target: `docs/v0-spec.md` at revision 3.180 — §6.2's `criteria` row, §6.4's
close condition (3), §5.4's DDL comment, §9's layout note and stage 7, §14,
§1's history (nine edits).
Revision bump: **the next free revision** at application. Size class **full**
(a new subverb, refusals, code, tests). Task **#421**, epic
`plugin-implementation`, story S4.

## Rationale

A `$ ` criterion is run through `sh -c` by `criteria check` and `epic
close` (`internal/verb/criteria.go:50-54`,
`internal/verb/close_conditions.go:44`); its text travels in the committed
dump, so a hostile commit plants a command that runs on every clone's next
close (reproduced:
`docs/research/2026-10-02-adoption-friction-group-d-trust-exit-security.md`,
finding 11, path 4). §6.2's threat model, quoted as a premise by ADR 0001
(`docs/decisions/0001-hostile-clone-filesystem-containment-is-out-of-scope.md:21-24`;
the decision stands on the build and hook surfaces, the ADR unedited),
equates criteria with the tracked hooks — but hook activation is a
per-machine step (§9) and criteria had none, and a generated dump changing
in every commit hides a planted line better than a Makefile does
(`docs/research/2026-10-04-runnable-criteria-gate-options-attacked.md`,
sections 1, 6). The options are worked out in
`docs/research/2026-10-04-runnable-criteria-provenance-gate-options.md`
and the attacking document.

## Inline delta

### Edit 1 — §6.2, the `criteria` row's signature

A fragment of one table line; no trailing newline.

Before:

```
`criteria check SLUG` · `criteria edit SLUG SEQ --text\|--criterion T` | **One field, one name**
```

After:

```
`criteria check SLUG` · `criteria edit SLUG SEQ --text\|--criterion T` · `criteria approve SLUG SEQ --text\|--criterion T` | **One field, one name**
```

### Edit 2 — §6.2, the `criteria` row's threat model

Before:

```
There is still **no delete**: the row is permanent, only its text is not. Threat model: runnable criteria are shell commands from repo state — executing them is the same trust decision as running the repo's build/tests or its tracked hooks; a hostile branch already owns those surfaces, so criteria add no new one (§14). |
```

After:

```
There is still **no delete**: the row is permanent, only its text is not. **A runnable criterion runs on a machine only after that machine approved its exact text** (amendment `runnable-criteria-run-only-when-approved-here`). The replaced model equated criteria with the tracked hooks, whose activation is a per-machine step (§9) that criteria lacked; a generated dump hides a planted line better than a hook edit does. The **approval record** is the file `selftracked/approved-criteria` under the repository's git common directory (`git rev-parse --git-common-dir`, run from the repository root): one line per approval, the lowercase hex SHA-256 of the criterion's text bytes; append-only; created on first open; never tracked, never in the dump, shared by the worktrees of one clone and absent from every other clone. **Keyed by text**: one approval covers the same text wherever it stands; an edited text asks again. `criteria add` and `criteria edit` **approve the runnable text they store**: when, and only when, that text is runnable they **open the record for append before their transaction** (creating directory and file) and write its one line after the row has committed; a non-runnable text never touches the record. The record is a regular file in a `selftracked/` directory, opened with `O_NOFOLLOW`, modes narrowed to 0600 and 0700 on every open where the filesystem can; an append is one line with `O_APPEND`, whole on a local filesystem and not guaranteed so on a network one (a residual). **`criteria approve SLUG SEQ --text\|--criterion T`** approves one stored criterion, and only when T **byte-equals** the stored text (so a permission dialog shows the human the command) refusing `mismatch` (exit 1) otherwise, `not-runnable` (exit 1, a new token, the converse of `met`'s `runnable`) for a text that does not start with `$ `, and `usage` (exit 1, as `add` does) for the shape that names no command — the bare prefix, or the prefix followed by whitespace only — whose door is `criteria edit`; T passes §8.1's text door like every other text flag, so a stored text holding a C0 byte, DEL or an invalid UTF-8 byte (seated by `load`, `import` or raw SQL, never by a text door) **cannot be approved and `criteria edit` is its door**; a repeat succeeds idempotently (a repair verb an agent re-runs); it works on a terminal epic (machine state, not a tracker write), writes no row and no event, and takes `add`'s two text-flag spellings. Success: `criterion N approved` or `criterion N already approved`; `--json`: `{"epic": SLUG, "seq": N, "action": "approve", "already": bool}`. **Before executing anything, `criteria check` collects the epic's runnable criteria whose digest the record lacks**, and if there is one it refuses `unapproved` (exit 1, a new token), **running none — the approved ones included — and recording nothing**; the refusal lists the unapproved `SEQ`s and names the door once (no verb of this amendment echoes a stored criterion text: `mismatch` and close's line name the `SEQ` too): `criteria approve SLUG SEQ --text T`, T being the text as `epic show` prints it; a text that the escape leaves as stored is approved by copying it (trailing whitespace included, which the print does not show); a text it alters (one holding a member of the rendered-invisible set), like the shape that names no command, is `criteria edit`'s to repair. In `epic close` the same set is condition (3)'s first clause: an unapproved criterion is **one line of the `blocked` list** (§6.4) beside the other blockers, no runnable criterion is executed, and the non-runnable `met=1` half of the condition is still checked so the list stays complete. A criterion `import` seats or `load` restores is unapproved everywhere until approved there; a CI clone approves in its own reviewed script. **One contract for a record that cannot be used.** Git absent or not executable is §6.1's external-tool failure, exit **2**, in every verb alike; git that ran and refused (not a repository) is `git` (exit 1) carrying git's diagnostic, as in `stale` — a tracker outside git runs no runnable criterion, and `criteria edit` to a non-runnable text, which touches no record, is its door; a link, a FIFO or anything not a regular file at the record or its directory, or a record that cannot be opened as the verb needs it (read for `check` and close, read and append for `approve`, append for `add`/`edit`) is `record` (exit 1, a new token) naming the cause. Each failure is met before any write: `check`, `approve`, `add` and `edit` refuse; `epic close` meets a git failure exactly as they do, before its list is built, and lists a `record` cause as one blocker line so §6.4's list stays complete. The one step after a commit, `add`/`edit`'s line written to the already open record, fails only to stderr at exit 0, the row left unapproved for `approve` to repair; `approve`'s own write failing is `record`. A record or directory not yet present reads as the empty set. `check` and close consult the record only when the epic holds a runnable criterion. A runnable text §8.1's door refuses, or the shape that names no command, on a terminal epic — where `edit` refuses too (above) — leaves `check` refused for good, which records nothing a terminal epic would have kept. `approve` is never on the §9 allow list. Residuals, stated: an approved text runs whatever its command resolves to in the checkout (the gate is on the dump as a channel, not on the code); `GIT_DIR`/`GIT_COMMON_DIR` in the environment, an archive that ships a `.git` directory, or a hand that appends to the plain-text record through the shell relocate or pre-fill it — surfaces whose owner already runs code on the machine; a format or bidi rune passes §8.1 and may reorder what a dialog displays (§11.1); a permission mode that shows no dialog, a dialog that cuts a long T, or a "don't ask again" allow rule for `approve` (the adoption skill tells the adopter not to) shows nobody the whole text; T is typed single-quoted, a double-quoted copy expanding before `strk` compares it; no verb revokes an approval, only a hand edit of the record; (§14). |
```

### Edit 3 — §6.4, close condition (3)

Before:

```
V-rows requiring a CLOSED epic. (3) `criteria check`
passes for every runnable criterion and every non-runnable criterion is
`met=1`; (4) no task in OPEN / IN-REVIEW / NEEDS-TRIAGE is homed to the epic;
```

After:

```
V-rows requiring a CLOSED epic. (3) every runnable criterion is approved on
this machine (§6.2; each unapproved one, or a `record` cause, is a line
of the blocker list, no runnable criterion is then executed, and
the attestation half below is still checked), `criteria check`
passes for every runnable criterion and every non-runnable criterion is
`met=1`; (4) no task in OPEN / IN-REVIEW / NEEDS-TRIAGE is homed to the epic;
```

### Edit 4 — §9, after the layout tree

Before:

```
`PROMPT.md` is no longer a repository file (amendment
`the-tracker-arrives-as-a-plugin`). The agent contract ships inside the plugin
```

After:

```
The per-machine approval record `selftracked/approved-criteria` (§6.2)
lives in the git common directory, outside this tree, in no checkout and
no clone.

`PROMPT.md` is no longer a repository file (amendment
`the-tracker-arrives-as-a-plugin`). The agent contract ships inside the plugin
```

### Edit 5 — §9 stage 7, the allow list

Before:

```
   verbs and the working loop's write subverbs — `load`, `init --force` and
   the recovery verbs keep prompting — written to `settings.local.json` by
```

After:

```
   verbs and the working loop's write subverbs — `load`, `init --force`,
   `criteria approve` (the text it approves must be seen in the dialog,
   §6.2) and the recovery verbs keep prompting; the `epic close` entry is
   presented with the sentence that close runs the approved runnable
   criteria — written to `settings.local.json` by
```

### Edit 6 — §14

Before:

```
- Repo-tracked hooks execute on the committer's machine once activated —
  informed per-machine step (§9).
- `load` treats all dump content as untrusted (§8.5).
```

After:

```
- Repo-tracked hooks execute on the committer's machine once activated —
  informed per-machine step (§9).
- Runnable criteria (`$ …`, carried by the dump) execute on `criteria
  check` and `epic close` only after this machine approved their exact
  text (§6.2, `criteria approve`); the approval record lives in the git
  common directory, outside every checkout and every clone. An approved
  command still runs the repository's code as checked out.
- `load` treats all dump content as untrusted (§8.5).
```

### Edit 7 — §1, revision history

Before:

```
(rev 3.180) → this revision.
```

After:

```
(rev 3.180) → runnable criteria run only when approved here: a per-machine
approval record in the git common directory, `criteria approve SLUG SEQ
--text T`, `add`/`edit` approving what they store, `check` and close
stopping on the unapproved before any command runs
(`runnable-criteria-run-only-when-approved-here`, §5.4, §6.2, §6.4, §9,
§14; epic `plugin-implementation`, story S4, task **#421**)
(rev the next free revision) → this revision.
```

### Edit 8 — §6.2, the `criteria` row's `check` sentence

Same line as Edits 1-2, disjoint; no trailing newline.

Before:

```
`check` EXECUTES every `$ `-prefixed criterion (cwd = repo root
```

After:

```
`check`, once every `$ `-prefixed criterion is approved on this machine (below), EXECUTES every one (cwd = repo root
```

### Edit 9 — §5.4, the DDL comment on the bare `$ ` shape (two blocks)

Before:

```
-- `criteria edit` (amendment `a-criterion-can-be-corrected`). The two write
-- doors are the only places it is refusable, and a stored one is not
```

After:

```
-- `criteria edit` (amendment `a-criterion-can-be-corrected`), and so does
-- `criteria approve`. Those three doors are the only places it is refusable
-- in its own name, and a stored one is not
```

Before:

```
-- the one criterion no surface settles honestly —
-- `criteria met` refuses it as runnable while `criteria check` and §6.4's
-- close condition (3) execute an empty command that trivially succeeds. Rows
-- reaching the table by another door (`import`, §8.5 `load`, raw SQL) are
-- classified, not attested: they execute, and the evidence recorded says so.
```

After:

```
-- a criterion no surface settles honestly (a loaded runnable text §8.1's
-- door refuses is another, §6.2) —
-- `criteria met` refuses it as runnable, `criteria approve` refuses it as
-- `add` does, and `criteria check` and §6.4's close condition (3) refuse or
-- block on it as unapproved (§6.2). Rows reaching the table by another door
-- (`import`, §8.5 `load`, raw SQL) are classified, not attested: they execute
-- once this machine approved their text, and the evidence recorded says so.
```

Spec-only (absent from `internal/schema/ddl.sql`); §16 untouched.

## Code, plugin text and tests that land with the text

- A package resolving the record through `git rev-parse --git-common-dir`
  from the repository root, reading it as a digest set and appending one
  line; `add`/`edit` open it before their transaction; `criteria approve`
  is a new door in `internal/verb/criteria.go`; `runCriteria`
  (`internal/verb/close_conditions.go`) collects the unapproved set before
  its first `sh -c`; the comment at `internal/verb/criteria.go:44-49` is
  rewritten to the new model; help page and goldens follow.
- Tests: `add`/`edit` approve; `check` refuses and close blocks on an
  unapproved loaded criterion, running and recording nothing; `approve`
  mismatch, not-runnable, bare prefix, idempotent repeat; the refusal
  prints no stored text; a loaded C0 text is approvable by no argv; a
  linked worktree shares the record; the record is untracked and never in
  the dump; the no-git exit 2 and the `record` refusals.
- `plugin/skills/init-tracker/SKILL.md` stage 7: `approve` off the fragment
  (`settings-fragment.json` unchanged); the `epic close` disclosure gains
  "approved"; the adopter is told not to persist an allow rule for `approve`.
- #420's "What runs on your machine" section states the approval step.
- The journal records `--text` as typed (§6.1; #422).
- The new tokens `not-runnable`, `unapproved` and `record` enter `help
  criteria`.

## Status

Accepted on the ruling below; applied 2026-10-04 as revision 3.181 by the
commit that carries this proposal, text and code in one commit. Size class
**full**. Tier **FULL** (code and the security boundary,
`.claude/critic-lenses.md` §0), held with story S4's closing round. Verifier
passes 1-9 (2026-10-04) failed; pass 10 passed the text, its minor notes on
#421; the applied text and code are re-derived by an independent verifier
before the commit.

## Ratification

Owner ruling, 2026-10-04, by meaning: option B hardened is accepted —
the record in the git common directory, one approval at a time with the
exact text in the command line, `add`/`edit` approving what this machine
types, the approving verb never on the allow fragment, §14 stating it.
Recorded on task #421; the ranking taken is section 6 of the attacking
document above. Owner points raised by verification, beyond the ruling:
keyed by the text's digest, not the row; the `epic close` disclosure
enters §9 stage 7; no runnable criterion runs outside git; `approve` on a
terminal epic, idempotent on repeat, `usage` on the bare shape; `check`
all-or-nothing; a loaded C0/DEL/invalid-UTF-8 text is editable, never
approvable, and on a terminal epic leaves `check` refused for good;
`add`/`edit` exit 0 when only the post-commit write fails; the record's
modes; tokens `unapproved`, `not-runnable`, `record`; git absent is exit
2; approvals write no event; `import` leaves its criteria unapproved on
its own machine; the skill warns against persisting an allow rule for
`approve`; the `record` refusal class against ADR 0001's consequences, and
that ADR's context quoting the withdrawn model while its decision stands.
