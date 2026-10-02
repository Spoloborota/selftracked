# Change: `merged` means the instance's ignore file is in place

Target: `docs/v0-spec.md` §6.2 (the `adopt.*` vocabularies in the `config`
row) and the revision history. Wording only: no value, rule or threshold
changes.

## Rationale

Since amendment `the-ignore-file-lives-in-the-instance` (spec 3.164)
`init` writes `.selftracked/.gitignore` and merges nothing into the root
`.gitignore`, while `adopt.gitignore` keeps `merged` · `declined`. The
name `merged` now records a file being in place, and `declined` is a
value no run produces; the risk validation
(`docs/research/2026-10-02-ignore-file-in-the-instance-options.md` §3 and
the owner's ruling below) keeps both values until value vocabularies are
versioned. Until then §6.2 says what the two values mean, so a reader does
not infer a merge the tool no longer performs.

## Inline delta

The `Before` block is one hit in `docs/v0-spec.md` (`grep -F -c`).

### Edit 1 — `docs/v0-spec.md:3174` — §6.2, the `adopt.*` vocabularies

Before:

```
`adopt.gitignore` ∈ {`merged`, `declined`}, `adopt.instruction_host`
```

After:

```
`adopt.gitignore` ∈ {`merged`, `declined`} (`merged`: the instance's ignore file `.selftracked/.gitignore` is in place, the evidence R18 reads — the name predates amendment `the-ignore-file-lives-in-the-instance`, when `init` merged its lines into the root `.gitignore`; `declined`: the adopter removed that file and recorded it — amendment `merged-means-the-instance-file`), `adopt.instruction_host`
```

### Edit 2 — `docs/v0-spec.md:13` and the revision history

The applier takes the **next free** revision number and writes it in the
status line and in place of "next free" below.

Before (unique in the file):

```
→ this revision.
```

After:

```
→ `merged` means the instance file: §6.2 says what the two
`adopt.gitignore` values record now that `init` writes
`.selftracked/.gitignore` and merges nothing
(`merged-means-the-instance-file`, §6.2; epic `plugin-implementation`)
(rev: next free) → this revision.
```

## Status

Accepted; applied (spec 3.165). Drafted 2026-10-02; size class **light** (wording that alters no rule,
threshold or criterion; under the 4,096-byte cap). Review tier per
`.claude/critic-lenses.md` §0: LIGHT, no round, class = wording
clarification.

## Ratification

The owner's word of 2026-10-02, recorded in English by meaning: for the
drifted vocabulary, a light amendment now and a task under story S4 of
epic `schema-review` for the rename at the next schema version (filed as
#405). An independent verifier returned ACCEPTABLE on the drafted text; the
applied text is the After blocks byte for byte.
