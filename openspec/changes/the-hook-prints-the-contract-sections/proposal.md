# Change: the session-start hook prints the working contract's verb catalog and status vocabulary

Target: a new read-only verb `contract` in `internal/scaffold`, the
SessionStart command string held equal in three copies by §16's
settings-fence step (`docs/v0-spec.md:4769-4812`) — `docs/v0-spec.md`
§11.1's fenced block, `internal/scaffold/templates/claude_settings.json`
and `internal/scaffold/testdata/golden/.claude/settings.json` — plus
§6.2's verb catalog, the generated `PROMPT.md` and rule templates and
their goldens, and `internal/scaffold/content_test.go`.
Status: see the **Status** section below.

## Rationale

The working contract does not reach the agent. Of seven measured sessions
none read `PROMPT.md` in full, and seven syntax errors were cleanly
attributable to text the contract carries
(`docs/research/2026-09-05-working-contract-delivery.md`, §"Delivery
table", §"Cost of non-delivery"). The two sections that document those
seven — `## Verbs` and `## Status vocabulary`,
`internal/scaffold/templates/PROMPT.md:194-276`, 4,620 bytes measured —
are the delivery the owner ruled for (evidence §"Ranking" item 2,
§"The fork that survives").

**Mechanism.** Of the three candidates only one survives. A flag on
`prime` is excluded by the ruling and by the pattern the research names
(evidence §"Ranking" item 4: printing a static section from the priming
verb "breaks an established project pattern for no offsetting benefit
found in this data"); `prime`'s output and JSON contract
(`docs/v0-spec.md:4082-4160`) are untouched here. A `sed` over the
installed `PROMPT.md` is excluded by the design constraint: under the
plugin design that file leaves the adopter repository — the same reason
rev 3.131 declined a contract paragraph and chose hook printing instead
("it must be re-read to work, and under the plugin design that file
leaves the adopter repository", `docs/v0-spec.md:1545-1546`) — and a
hand-edited or deleted `PROMPT.md` would silently change what the hook
delivers. What remains is a **new read-only verb reading the embedded
template**: `internal/scaffold/scaffold.go:26-27` already embeds
`templates` into the binary and `init` renders `PROMPT.md` from it, so
the text has one source that survives the plugin move and needs no file
in the adopter repository.

Nothing forbids it. §6.2's catalog is a table of the verbs the binary
registers, kept honest in the other direction by
`cmd/selftracked/catalog_doc_test.go:22-60` (every registered verb must
appear in the generated `PROMPT.md`), so a new verb extends both; §17's
deferral list (`docs/v0-spec.md:4843-4879`) names nothing here. §16's
settings-fence step is what makes the hook edit a three-copy edit.

**Cost**, from the evidence document only: about 1,200 tokens per hook
firing (4,620 bytes / 4), at ≈6.9 firings per session observed
(`docs/research/2026-09-05-working-contract-delivery.md`, §"Delivery
table" row 2 and note 118). No read gate is added.

## Inline delta

### Edit 1 — the new verb (behavioural spec; the applier writes the file)

New file `internal/scaffold/contract.go`, package `scaffold`, exporting
`ContractVerb() cli.Verb` — the package that owns the embedded templates
is the only one that can read them without a new dependency edge, and it
already exports `Verb()` for `init` (registered in the base catalog at
`cmd/selftracked/catalog_doc_test.go:28`, which mirrors `run()`).

1. **Name and signature.** `contract [--section LIST] [--json]`, arity 0.
   `--section` takes a comma-separated list drawn from the closed
   vocabulary `verbs`, `statuses`; the default (flag absent or empty) is
   both, in that order. A token outside the vocabulary is a verb-body
   refusal at exit 1, code `usage`, naming the vocabulary
   (`docs/v0-spec.md:2454-2459`, amendment
   `a-closed-vocabulary-value-is-a-verb-refusal`).
2. **Source.** The **embedded** `templates/PROMPT.md` — never a file in
   the working tree, never `PROMPT.md` as installed. The verb opens no
   database, resolves no repository root, and writes nothing.
3. **Section boundaries, stated as the rule.** A section is the line
   `## Verbs` (resp. `## Status vocabulary`) through the last line before
   the next line beginning `## `, or end of file; the heading line is
   included, trailing blank lines are trimmed. Nothing else identifies a
   section: no line numbers, no offsets. A renamed or deleted heading
   therefore fails the test named in Edit 6, not the hook.
4. **Output.** Plain text on stdout: one lead-in line
   `selftracked: working contract (canonical text, from the binary)`,
   a blank line, then the selected sections separated by one blank line.
   The first character of the stream is `s`, never `{` — the property
   §11.1 fixes for every SessionStart branch
   (`docs/v0-spec.md:4011-4020`), pinned by Edit 6. Under `--json`, one
   document `{"sections":[{"name":"verbs","text":"…"}]}` and nothing
   beside it, per §6.1's success shape (`docs/v0-spec.md:2422-2437`).
5. **Exit codes and buffering.** Exit 0 whenever the requested sections
   resolve; the template is embedded at build time, so an unreadable
   source is unreachable and an unresolvable heading is a build defect,
   surfaced as a non-zero exit with nothing on stdout. Output is
   **buffered and written only once every requested section has
   resolved**, so a failure prints nothing at all — the property the hook
   line in Edit 3 depends on.
6. **Read-only.** `contract` joins `list`, `show`, `log`, `prime`,
   `ready`, `stale`, `verify`, `rel tree`, `rel cycles`, `epic list`,
   `epic show`, `paths ls`, `config ls` as a verb that writes neither a
   tracker row nor a tracked file (Edits 4 and 5).

### Edit 2 — spec §6.2, a catalog row

`docs/v0-spec.md:2724`, the `prime` row; the new row goes immediately
after it.

Before:

```
| `prime` | `prime` | §11.1 contract. |
```

After:

```
| `prime` | `prime` | §11.1 contract. |
| `contract` | `contract [--section verbs,statuses]` | Prints named sections of the **embedded** working-contract template (`internal/scaffold/templates/PROMPT.md`), never the adopter's installed `PROMPT.md`, which under the plugin design leaves the repository (amendment `the-hook-prints-the-contract-sections`; task **#279**). A section is its `## ` heading through the line before the next `## `; `--section` takes a closed vocabulary (`verbs`, `statuses`, default both) and a token outside it is a `usage` refusal at exit 1 (§6.1). Read-only in the strongest sense — no database is opened, no file is read from the working tree — and its stdout never begins `{`, the §11.1 property that makes the SessionStart hook deliver. |
```

### Edit 3 — the SessionStart command, in its three copies

The command string is **one string held equal in three places** by §16's
settings-fence step (`docs/v0-spec.md:4769-4812`), verified identical at
the time of writing: `docs/v0-spec.md`'s §11.1 fenced block (line 3981),
`internal/scaffold/templates/claude_settings.json:13` and
`internal/scaffold/testdata/golden/.claude/settings.json:13`. The edit is
the same in all three, at the string's tail; the guard clause and the
whole `prime` fallback chain ahead of it are kept byte for byte.

Before (tail of the command string, all three copies):

```
see .selftracked/dump.sql\"'
```

After (tail of the command string, all three copies):

```
see .selftracked/dump.sql\"; selftracked contract 2>/dev/null || true'
```

The three properties this shape carries: the call is **appended after**
the existing chain, so the state digest stays the first thing the session
reads and the chain is untouched; its stderr is discarded and its stdout
is empty on failure (Edit 1 item 5), so **a failure prints nothing**; and
`|| true` keeps the `sh -c` exit status at the 0 the chain already always
produced — a nonzero SessionStart exit discards the whole stdout
(`docs/v0-spec.md:4046-4049`), which is exactly what must not happen.

**Not regenerated by this proposal:** this repository's own installed
`.claude/settings.json`. §16's settings-fence step states it is the copy
the step does not compare (`docs/v0-spec.md:4798-4801`), and its drift is
already tracked as **#230**. The applier updates it as a **follow-up
step** after the delta lands, and does not attempt to solve #230 here.

### Edit 4 — `internal/scaffold/templates/claude_rule.md`, the read-only list

`internal/scaffold/templates/claude_rule.md:14-17`.

Before:

```
  rewrites the tracked `STATE.md`. The verbs that write neither a tracker
  row nor a tracked file are `list`, `show`, `log`, `prime`, `ready`,
  `stale`, `verify`, `rel tree`, `rel cycles`, `epic list`, `epic show`,
  `paths ls` and `config ls` — a read-only mandate means those.
```

After:

```
  rewrites the tracked `STATE.md`. The verbs that write neither a tracker
  row nor a tracked file are `list`, `show`, `log`, `prime`, `contract`,
  `ready`, `stale`, `verify`, `rel tree`, `rel cycles`, `epic list`,
  `epic show`, `paths ls` and `config ls` — a read-only mandate means
  those.
```

### Edit 5 — `.claude/rules/selftracked.md`, the installed copy

`.claude/rules/selftracked.md:14-17` carries the same four lines
verbatim and is guarded against the template by
`scripts/check-installed-copies.sh`. Apply the identical replacement of
Edit 4 to this file, so the pair stays byte-equal.

### Edit 6 — `internal/scaffold/templates/PROMPT.md`, the verb catalog line

`internal/scaffold/templates/PROMPT.md:250-255`, the "Maintenance &
state" bullet. Required, not optional:
`cmd/selftracked/catalog_doc_test.go:22-60` fails when a registered verb
is absent from the generated catalog. The line is inside the `## Verbs`
section this change prints, so the delivered text names the verb that
delivers it.

Before:

```
- **Maintenance & state:** `prime` (the session-start read) ·
  `verify [--fast] [--quiet]` · `log <ref> [--limit N]` ·
  `stale [--since REF]` · `dump [--stdout]` · `load [--force]` · `state` ·
  `gate skip-mark` · `import --file F [--format md-table|json] [--legacy]`
  · `init`.
```

After:

```
- **Maintenance & state:** `prime` (the session-start read) ·
  `contract [--section verbs,statuses]` (prints these contract sections
  from the binary's own copy — what the SessionStart hook delivers) ·
  `verify [--fast] [--quiet]` · `log <ref> [--limit N]` ·
  `stale [--since REF]` · `dump [--stdout]` · `load [--force]` · `state` ·
  `gate skip-mark` · `import --file F [--format md-table|json] [--legacy]`
  · `init`.
```

### Edit 7 — `internal/scaffold/content_test.go`, the assertion rows

Added to the `cases` table of `TestGeneratedContentAssertions`
(`internal/scaffold/content_test.go:126-131` declares it), keyed by task
`#279`, and to the settings block at
`internal/scaffold/content_test.go:598-623`. Lines are tab-indented.

Rows added to `cases`, after the rule rows:

```
		{"#279", "PROMPT.md", "the contract verb is in the catalog", "`contract [--section verbs,statuses]`"},
		{"#279", ".claude/rules/selftracked.md", "contract is read-only", "`prime`, `contract`, `ready`"},
```

Assertions added to the settings block, after the `prime --json` check at
`internal/scaffold/content_test.go:619-623`:

```
	// The hook delivers the two contract sections (amendment
	// `the-hook-prints-the-contract-sections`, task #279). Pinned here, in
	// the package that owns the template: the call is appended after the
	// chain, its failure is silent, and `|| true` keeps the exit status 0 —
	// a nonzero SessionStart exit discards the whole stdout (§11.1).
	if !strings.Contains(settings, "selftracked contract 2>/dev/null || true") {
		t.Error(".claude/settings.json SessionStart must append `selftracked contract` after the prime chain")
	}
```

New test in the package that owns the verb, `internal/scaffold`
(new file `contract_test.go`, or appended to an existing test file) —
this is the test the section rule of Edit 1 item 3 breaks against:

- row 1: pins that `contract` with no flag prints both headings,
  `## Verbs` and `## Status vocabulary`, each with its body — so a
  renamed or deleted heading in the template fails here, not silently in
  the hook.
- row 2: pins that the first byte of the output is not `{` (§11.1).
- row 3: pins that `--section verbs` prints `## Verbs` and does **not**
  print `## Status vocabulary`, and the reverse for `--section statuses`.
- row 4: pins that a section body stops at the next `## ` — the output
  does not contain `## When a verb refuses because the epic is closed`,
  the heading that follows `## Status vocabulary` in the template.
- row 5: pins that an unknown `--section` token exits 1 with nothing on
  stdout, naming the vocabulary.

### Edit 8 — the goldens

Three generated files change and are regenerated, never hand-edited, by
`go test ./internal/scaffold -run TestInitGolden -update-golden`
(`internal/scaffold/scaffold_test.go:31-33`):
`internal/scaffold/testdata/golden/.claude/settings.json` (Edit 3),
`internal/scaffold/testdata/golden/.claude/rules/selftracked.md`
(Edit 4), and `internal/scaffold/testdata/golden/PROMPT.md` (Edit 6).
The settings golden is also one of the three copies §16's settings-fence
step compares, so its regeneration is what keeps `make gates` green, not
merely `TestInitGolden`.

### Edit 9 — the revision history

`docs/v0-spec.md:13` and `docs/v0-spec.md:1640-1641`.

Before (line 13):

```
Status: **DRAFT, revision 3.134 — for owner review.**
```

After (line 13):

```
Status: **DRAFT, revision 3.135 — for owner review.**
```

Before (the running paragraph's tail):

```
(`the-fence-covers-the-sessionstart-command`, §16; task **#262**, epic
`pilot-rework`) (rev 3.134) → this revision.
```

After:

```
(`the-fence-covers-the-sessionstart-command`, §16; task **#262**, epic
`pilot-rework`) (rev 3.134) → the session-start hook prints the working
contract's verb catalog and status vocabulary: measured over seven
sessions the contract was never read in full, and seven syntax errors
were attributable to the two sections that document the verb signatures
and the statuses. The hook gains a fourth, appended call to a new
read-only verb `contract`, which prints those sections from the
**embedded** template — the one source that survives the plugin move,
since the installed `PROMPT.md` leaves the adopter repository, the same
reason rev 3.131 declined a contract paragraph. A section is its `## `
heading through the line before the next `## `, so a renamed heading
fails a test rather than silently shortening the delivery. `prime` is
untouched — no flag, no field, no change to its JSON contract — as are
the guard clause, the fallback chain and the hook's exit status; the
call is appended, prints nothing on failure and ends `|| true`, since a
nonzero SessionStart exit discards the whole stdout. No read gate. Cost:
about 1,200 tokens per firing, at ≈6.9 firings per session observed
(`the-hook-prints-the-contract-sections`, §6.2, §11.1; task **#279**,
epic `process-review` story S7) (rev 3.135) → this revision.
```

### Gates to re-run after applying every edit

`go test ./internal/scaffold/... -run TestInitGolden -update-golden`,
then `go test ./...` in full (specifically
`TestGeneratedContentAssertions` and
`TestGeneratedPromptListsEveryVerb`), then `make check-copies` (Edits 4
and 5 as a pair) and `make gates` (the settings-fence step over the three
copies of Edit 3).

## Status

Accepted; not applied. Size class: full. Review tier under
`.claude/critic-lenses.md` §0: FULL (code, scaffold templates and tests).
Round: not yet held — waits for the next critic-ledger plugin release
(#277); the round's dated outcome document under `docs/research/` to be
recorded here.

## Ratification

Owner ruling, 2026-09-05, recorded by meaning: the session-start hook
delivers two sections of the working contract — the verb catalog and the
status vocabulary — into the agent's context on every firing; `prime`'s
output and JSON contract stay unchanged; there is no read gate. Design
constraint given with the ruling: the printed text has one source that
survives the plugin move, so it comes from the binary's embedded
template and never from a `sed` over the installed `PROMPT.md`. Tracker:
tasks #278 (the ruling) and #279 (this amendment), story
`epic:process-review/S7` as the origin.
