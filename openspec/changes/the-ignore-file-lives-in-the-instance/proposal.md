# Change: the ignore file lives in the instance

Target: `docs/v0-spec.md` §9 (the layout diagram, the staging paragraph,
the journal paragraph, the `init` paragraph), §7 (R18's row) and the
revision history. Applying it changes what `init` writes, where the state
renderer stages and which file R18 reads (see **Code obligations**).

Line numbers cited from `docs/v0-spec.md` are those of revision 3.163.

## Rationale

`init` merges nine root-anchored lines into the repository-root
`.gitignore` (`internal/scaffold/scaffold.go@3d9513a^:403`), a file that belongs to
the adopter. Every path those lines hide sits under `.selftracked/`
except one: the state renderer's staging file, created beside `STATE.md`
(`internal/derived/derived.go@3d9513a^:261`). The accepted plugin decision narrows
`init` to its own namespace, and its staged adoption says the root ignore
section "is proposed as a diff and applied on confirmation"; the later
install-partition amendment admits `adopt.gitignore = declined`, an
outcome no run can produce while `init` merges unconditionally. A
declined merge would leave the database, the identity salt and the
journal open to a blanket `git add`.

Fork F5 of `docs/research/2026-09-28-s3-application-plan.md` put three
options to the owner, who ruled option B (see **Ratification**): the
ignore file moves into the instance and the staging file follows it, so
`init` writes nothing in the root except `STATE.md` and the safety lines
stop being a choice. The four points the ruling did not spell out — what
an existing tracker does, written whole or merged, the key's vocabulary,
the staging home — each have one option left standing:
`docs/research/2026-10-02-ignore-file-in-the-instance-options.md`.

## Inline delta

Every `Before` block is one hit in `docs/v0-spec.md`.

### Edit 1 — `docs/v0-spec.md:3937-3938` — §9's layout diagram

Before:

```
│   ├── journal/        # gitignored — invocation journal (§6.1; daily JSONL, gzipped when closed)
│   └── hooks/          # tracked — generated git hooks
```

After:

```
│   ├── journal/        # gitignored — invocation journal (§6.1; daily JSONL, gzipped when closed)
│   ├── .gitignore      # tracked — the instance's ignore file: every "gitignored" row above
│   └── hooks/          # tracked — generated git hooks
```

### Edit 2 — `docs/v0-spec.md:3944-3951` — §9's staging paragraph

Before:

```
Four atomic-rename producers additionally write **staging files** beside
their targets, named here so the ignore set can be audited against them
(amendment `staging-files-are-gitignored`, closing SS-43):
`.selftracked/db.sqlite.load-*` (`load`/migration rebuild),
`.selftracked/dump.sql.tmp-*` (the dump serializer),
`STATE.md.tmp-*` at the repository root (the state renderer), and
`.selftracked/instance.salt.tmp-*` (the salt producer — a call site the
prose had not counted). The generated `.gitignore` is **required to cover
```

After:

```
Four atomic-rename producers additionally write **staging files**, named
here so the ignore set can be audited against them
(amendment `staging-files-are-gitignored`, closing SS-43):
`.selftracked/db.sqlite.load-*` (`load`/migration rebuild),
`.selftracked/dump.sql.tmp-*` (the dump serializer),
`.selftracked/STATE.md.tmp-*` (the state renderer), and
`.selftracked/instance.salt.tmp-*` (the salt producer — a call site the
prose had not counted). Three sit beside their targets. The state
renderer's sits **inside the instance** and is renamed to `STATE.md` at
the repository root — one filesystem, the instance being a directory of
the checkout, so the rename stays atomic — so that nothing the tool must
hide lies outside `.selftracked/` (amendment
`the-ignore-file-lives-in-the-instance`; a rename that fails is the state
stage's ordinary write error and leaves the previous `STATE.md` in place).

**The ignore file is the instance's own**: `.selftracked/.gitignore`,
tracked, written whole by every `init` that proceeds, as the hooks are,
and merged into nothing. Its patterns are anchored to the instance
directory (`/db.sqlite*`, `/journal/`). The repository-root `.gitignore`
is the adopter's file: `init` neither reads nor writes it, so the safety
lines are not something an adopter is asked about or can decline by
omission. The instance's ignore file is **required to cover
```

### Edit 3 — `docs/v0-spec.md:3963-3974` — §9's journal paragraph

Before:

```
The **journal directory is covered by one anchored directory pattern**,
`/.selftracked/journal/`, carried by the generated `.gitignore` for the
reason the staging patterns are listed one by one: a coverage that holds
by prefix accident is one a later rename silently drops. It covers the
daily files, their gzipped predecessors, the claim, lock and temporary
files a close leaves behind, the prune stamp and any analysis database
placed there. **The repair route for an existing
tracker is stated rather than discovered**: the merge appends only
absent lines and the hooks are rewritten unconditionally on any `init`
that proceeds, so a repository initialised before this amendment gains
both by running `init --force` — until it does, its journal shows as
untracked work. This repository is the first affected.
```

After:

```
The **journal directory is covered by one anchored directory pattern**,
`/journal/` in the instance's ignore file, for the
reason the staging patterns are listed one by one: a coverage that holds
by prefix accident is one a later rename silently drops. It covers the
daily files, their gzipped predecessors, the claim, lock and temporary
files a close leaves behind, the prune stamp and any analysis database
placed there. **The repair route for an existing
tracker is stated rather than discovered**: the ignore file and the hooks
are written unconditionally on any `init` that proceeds, so a repository
initialised before the ignore file moved into the instance gains it by
running `init --force`. Until it does, a recorded `adopt.gitignore =
merged` is red under R18 (§7) and a crash orphan of the state renderer
would show as untracked work; nothing else is exposed, because the lines
an earlier `init` merged into the root `.gitignore` still match every
other name. Those root lines are redundant after the repair and harmless;
removing them is the adopter's edit. This repository is the first
affected.
```

### Edit 4 — `docs/v0-spec.md:3987-3988` — §9's `init` paragraph

Before:

```
the implementation plan), `.claude/` files (§11), hooks, and `.gitignore`
entries, and seeds the `meta` system rows (`schema_version`,
```

After:

```
the implementation plan), `.claude/` files (§11), hooks, and the instance's
ignore file (`.selftracked/.gitignore`), and seeds the `meta` system rows (`schema_version`,
```

### Edit 5 — `docs/v0-spec.md:3384` — §7, R18's row

Before:

```
`adopt.gitignore = merged` ⇒ the tracked `.gitignore` carries the template's anchored entries;
```

After:

```
`adopt.gitignore = merged` ⇒ the instance's ignore file, `.selftracked/.gitignore`, carries every entry of the template (amendment `the-ignore-file-lives-in-the-instance`: the repository-root `.gitignore` is not read, and a tracker initialised before that amendment is red here until `init --force` writes the file);
```

The key's vocabulary, `merged` · `declined`, is unchanged: a stored value
changes only with a schema version, and R18 keeps a predicate for
`merged` alone. `declined` is retained on purpose though no run of the
tool produces it: it stays the one honest record for an adopter who
deleted the instance's ignore file, and dropping it waits for a schema
version.

### Edit 6 — `docs/v0-spec.md:13` and the revision history

The applier takes the **next free** revision number and writes it in the
status line and in place of "next free" below.

Before (unique in the file):

```
→ this revision.
```

After:

```
→ the ignore file lives in the instance: `init` writes
`.selftracked/.gitignore` whole and no longer touches the repository-root
`.gitignore`, the state renderer stages inside the instance, R18 reads
the instance's file, and an existing tracker's repair route is
`init --force`
(`the-ignore-file-lives-in-the-instance`, §7 R18, §9; epic
`plugin-implementation`)
(rev: next free) → this revision.
```

### Code obligations

Named, not written.

- `internal/scaffold` — the ignore template carries instance-anchored
  patterns, the state staging name among them; `init` writes
  `.selftracked/.gitignore` whole on every run that proceeds and stops
  reading or writing the root `.gitignore`; the golden tree and the tests
  follow.
- `internal/derived` — the state renderer creates its staging file in the
  instance directory and renames it to `STATE.md`.
- `internal/verify` — R18's `adopt.gitignore` predicate reads
  `.selftracked/.gitignore`; its finding names `init --force`.
- `internal/cli/testdata/init.txtar` and the test-design rows that state
  the root-file behaviour (`docs/v0-test-design.md`, the staging and
  install rows) follow in the same commit.
- `README.md` and `docs/migration-guide.md` — the passages that show the
  root lines.
- This repository takes the stated repair route in the commit that lands
  the code; the block of nine lines in its root `.gitignore`, with the
  comment that says it is kept in step with the template, is removed
  there.
- The entity-state reference restates §9's ignore facts; it follows in
  its own pass, tracked as a task of story S3.
- Edits 2, 3 and 4 of `the-tracker-arrives-as-a-plugin` are unapplied and
  quote §9 as it stood; #381 rebases their Before blocks on this text.

## Status

Accepted; applied (spec 3.164). Drafted 2026-10-02; size class **full** — the change alters a rule's
predicate and its applying work touches code, which `openspec/README.md`
rules out of the light class (under the 16,384-byte cap). Review tier per
`.claude/critic-lenses.md` §0: MEDIUM, round replaced by the sweep of rule
(a); class = normative contract text. The code is FULL class and rides
the implementation round of story S3 (#386) — round held: `docs/research/2026-10-03-386-critic-round-outcome.md`.

## Ratification

The owner's ruling of 2026-09-28 on task #380, recorded in English by
meaning: option B — the ignore file moves into the instance: `init`
writes `.selftracked/.gitignore` and the `STATE.md` staging file is
created inside `.selftracked/`, so the root carries no selftracked ignore
line; it travels as an amendment before the spec application of Edits 3
and 4. The ruling called the amendment light; the size rules class it
full, and nothing else of the ruling is changed. The four points the
ruling left open were worked out against code and the specification, and
none survived as a question
(`docs/research/2026-10-02-ignore-file-in-the-instance-options.md`). An
independent verifier returned ACCEPTABLE on the drafted text, and the
applied text is the After blocks byte for byte.
