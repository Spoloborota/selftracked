# Change: help is a page, and a refusal points at it

## Rationale

Story S2 of epic `plugin-implementation`, task #256, with #286, #323 and
#325 homed beside it (owner triage 2026-09-15). The design with proposed
texts is `docs/research/2026-09-03-agent-facing-help-design.md`; its
findings are `docs/research/2026-09-03-cli-conventions-audit.md` (F1-F9);
the two forks are `docs/research/2026-09-06-cli-conventions-for-256.md`.

- **The help surface is names only.** The root page is two lines
  (`internal/cli/dispatch.go:433-435`), a sub's page is its signature
  (`:443-445`), `help` is an unknown verb (`:363-366`, `:128`), and nothing
  answers `--version`. In the first journal analysis 6 of 9 unknown-verb
  refusals were attempts to reach help or version information
  (`docs/research/2026-09-14-journal-first-analysis.md:186-189`).
- **Read and write are invisible** (audit F9), though two verbs read like
  readers and are not (design `:114-117`).
- **A refusal names what failed, never what to type.** The error object is
  two fields (`internal/cli/cli.go:209-230`). Fork H-D1 adds a bounded
  `hint`; fork H-D2 keeps a bare `strk` a refusal at exit 2 that still
  prints the help (research `:127-141`), matching today's exit
  (`internal/cli/dispatch.go:356-358`) and §6.1's `usage` class
  (`docs/v0-spec.md:2574-2577`).
- **#323** — the reference door's teaching suffix fires for slug-shaped
  tokens only (`internal/ref/ref.go:110-115`), and all three invalid
  references measured were story-shaped (analysis `:200-201`). The suffix
  wording is code; the spec obligation is the `strk help refs` hint below.
- **#325** — `show` takes one reference, and neither its usage
  (`internal/verb/tasks.go:307`) nor the contract (`PROMPT.md:217`) says so.
  The signature column stays `show <ref>`; the contract line is Edit 4, the
  usage string and page are code.
- **#286** — `worklog add 1` reads `1` as a slug and the refusal
  (`internal/verb/worklog.go:47`) does not say so. Message wording, no spec
  obligation: code only.

Where the one-line summaries live: in the registry, not a new §6.2 column
(design `:779-787`). §6.1 already declines per-verb copies in the spec,
"a second copy of them going stale on its own" (`docs/v0-spec.md:2562-2565`);
the obligation is structural, as `--json`'s is. `help` and `version` are
recognised only in the verb slot (and `help` in the subverb slot), so the
design's positional-collision argument (`:523-530`) is not needed: `help`
is a lawful kebab slug.

A two-level verb given no subverb prints its subverb index and refuses at
exit 2, the rule H-D2 set for a bare `strk`: one rule for every missing
required word, the most general contract rather than a second, narrower
one. Version is asked for by `--version` and the bare word `version`. The
journal analysis measured unknown-verb refusals aimed at help or version
information, two carrying a `--help` or `--version` flag token
(`docs/research/2026-09-14-journal-first-analysis.md:187-189`); the bare
word `version` comes from the conventions audit
(`docs/research/2026-09-03-cli-conventions-audit.md:19`, `:77-81`); `-V`
has neither a measured nor an audited use and is not added.

Out of scope and unchanged: the `--reason`/`--resolution` → `--why`
unification (its own story); the dissolved forks in #256's note — `link
archive|unarchive` gets three printed synopses on its page, no structural
change, and `--note` stays distinct from `--why`; journalling a verb-level
`--help` as help (#322).

## Inline delta

### Edit 1 — §3.2 (c), what help prints

Before (`docs/v0-spec.md:1986-1988`):

> `-h`/`--help` (`flag.ErrHelp`) is NOT a JSON error: the dispatcher detects
> `errors.Is(err, flag.ErrHelp)` and prints the verb's usage line to stdout
> itself, exit 0

After:

> `-h`/`--help` (`flag.ErrHelp`) is NOT a JSON error: the dispatcher detects
> `errors.Is(err, flag.ErrHelp)` and prints the sub's help page (§6.1, the
> help surface) to stdout itself, exit 0

### Edit 2 — §6.1, the error shape gains `hint`

Before (`docs/v0-spec.md:2549`):

> - `--json` on every verb; errors as `{"error":{"code","message"}}`. **What

After:

> - `--json` on every verb; errors as `{"error":{"code","message","hint"}}`,
>   `hint` omitted when empty. **A hint is bounded** (amendment
>   `help-is-a-page-and-a-refusal-points-at-it`, owner ruling H-D1): at most
>   120 bytes, and either one runnable `strk` command or one
>   repository-relative filename — never narration, an absolute path, or a
>   caller-typed token that resolved to no registered name; a hint that
>   cannot meet the bound is omitted. Every dispatcher `usage` refusal
>   carries one — `strk help` for an absent or unknown verb, `strk help
>   <verb>` for an absent or unknown subverb, `strk help <verb> [<sub>]` for
>   arity, leftover tokens, a dash-leading positional or a flag parse error,
>   `strk help <verb> [<sub>]` also for a named per-flag spelling guard —
>   and a malformed reference at a reference door
>   (§6.2) carries `strk help refs`; any other refusal may. **What

### Edit 3 — §6.1, a new bullet after the binary bullet (after `:2548`)

Before: no such bullet.

After:

> - **The help surface** (amendment
>   `help-is-a-page-and-a-refusal-points-at-it`). `strk --help`, `strk -h`
>   and `strk help` print the **root page** to stdout, exit 0,
>   byte-identical. A **bare `strk`** prints the same bytes to stdout and is
>   a `usage` refusal at exit 2 carrying the hint `strk help` (owner ruling
>   H-D2). The root page lists every registered (verb, subverb) exactly
>   once, one line each, grouped by purpose, with its one-line summary and a
>   **write marker**, and ends with the help, glossary and version lines and
>   the exit-code key. **A sub writes** when its body can change a tracker
>   row or a tracked file (`.selftracked/dump.sql`, `STATE.md`); the §8.6
>   gate's writes and `prime`'s gitignored salt do not count, and `criteria
>   check` and `state` are marked and named on the page as the two that
>   read like readers. `strk help <verb> [<sub>]` and `strk <verb> [<sub>]
>   --help` print that sub's **page**, byte-identical: summary, write
>   marker, the §6.2 signature, each positional, every flag its FlagSet
>   declares with its description (`--json` included), at least one
>   example, and the exit-code key; a form dispatched on a keyword positional
>   prints one synopsis per form. `strk help <verb>` and `strk <verb>
>   --help` on a two-level verb print its subverb index. A two-level verb
>   given no subverb prints that index to stdout and is a `usage` refusal
>   at exit 2. `strk help refs` prints the **glossary**, which defines
>   every placeholder any registered signature uses. A page, an index and
>   the glossary print to stdout at exit 0, and a help token is served
>   before §3.2 (a)'s arity count. `strk --version` and
>   `strk version` print `strk <version>` to stdout, exit 0, or with
>   `--json` the one document `{"name","version"}`. `help` and `version`
>   are dispatcher tokens, not verbs: they are outside §1's closed set,
>   recognised only in the verb slot (`help` also in the subverb slot, as
>   `--help`), never as a positional, and registering a verb or subverb of
>   either name, or a verb named `refs`, is refused at startup; `strk help`
>   given a name that is neither `refs` nor registered is a `usage` refusal
>   at exit 2. **Every sub declares its summary, group, write marker,
>   positional glosses and at least one example at registration**, which
>   refuses a sub lacking one — structural, as `--json` is. **Help output
>   is deterministic**: no ANSI sequence, no read of terminal width or of
>   the environment, LF line ends, wrapping fixed in the text. The per-sub
>   texts live in the registry and are not copied here; a registry-walking
>   test holds the page to the FlagSet and the glossary to the signatures.

### Edit 4 — the contract's verb section

In `internal/scaffold/templates/PROMPT.md:196-197` and `:217`, and so in
the generated `PROMPT.md` and `internal/scaffold/testdata/golden/PROMPT.md`
(wherever that text lives when this is applied):

Before:

> Every verb accepts `--json` for machine-readable output; `--help` prints
> its signature.

After:

> Every verb accepts `--json` for machine-readable output. `strk help`
> lists the verbs with a marker on each one that writes; `strk help <verb>
> [<sub>]` (or `--help`) prints its page — signature, flags, examples —
> and `strk help refs` the argument glossary. A refusal's `hint`, when
> present, is the command to run next.

Before:

>   - `ready [--epic SLUG]` · `show <ref>` ·

After:

>   - `ready [--epic SLUG]` · `show <ref>` (exactly one reference) ·

### Edit 5 — the revision history

Before (`docs/v0-spec.md:1752`):

> S6, epic `telemetry`) (rev 3.144) → this revision.

After:

> S6, epic `telemetry`) (rev 3.144) → help is a page and a refusal points at
> it: `help`, `version` and `--version` become dispatcher tokens, the root
> page lists every sub with a summary and a write marker, each sub prints a
> page with
> flags and examples, `strk help refs` is the glossary, a bare `strk`
> prints the root page and refuses at exit 2, and the error object gains a
> bounded `hint` (`help-is-a-page-and-a-refusal-points-at-it`, §3.2, §6.1;
> story S2, epic `plugin-implementation`) (rev the next free revision) →
> this revision.

The Status line (`docs/v0-spec.md:13`) takes the same number.

### Code, no spec text

- `internal/cli/cli.go`: `Sub` gains the declared help fields and
  registration checks them; `jsonError` and `CodedError` gain `Hint`;
  `Usage()` fills the dispatcher hints.
- `internal/cli/help.go` (new): root page, sub page, subverb index,
  glossary. `internal/cli/dispatch.go`: the `help`, `version` and bare
  branches, the reserved-name check (`internal/version/version.go:9`
  already prints `strk <version>` and is unchanged).
- `internal/verb/*.go`: summaries, groups, markers, glosses and examples
  for every sub; terse flag descriptions (`internal/verb/worklog.go:29-31`)
  rewritten. `internal/ref/ref.go:110-115`: the suffix fires for
  story-shaped tokens too (#323). `internal/verb/worklog.go:47`: the
  refusal names the slug it read (#286). `internal/verb/tasks.go:307`:
  `show` says one reference (#325). `internal/cli/testdata/json-shape.txtar:1`:
  the comment and an exact-shape assertion include the optional `hint`.
- The journal's record shape does not change. `--version` and `version`,
  today unknown verbs recorded as `<unknown>` with argv
  (`internal/cli/dispatch.go:363-366`, `internal/telemetry/record.go:32-44`),
  move to the help sentinel `<help>` — a code-level consequence; how the
  journal marks help calls is story S7's #322, out of scope here.
- `docs/v0-test-design.md`: TC-DISP-17 (`:3661`) gains the optional `hint`
  in the refusal shape; TC-DISP-18/19 (`:3662-3663`) and TC-DISP-27
  (`:3688`) name the page instead of the usage line; TC-DISP-20 (`:3664`)
  becomes a contract row — `-h` with too few positionals prints the page,
  exit 0; a
  TC-HELP family pins byte identity, the registry walks, the hint bound and
  determinism (design `:821-834`), adopted with four departures:
  - TC-HELP-01: a bare `strk` exits 2 (H-D2), not 0, and writes the
    `usage` error object with hint `strk help` to stderr; its stdout bytes
    are unchanged.
  - TC-HELP-09: no `-V`.
  - TC-HELP-11, restated in full: every dispatcher `usage` refusal carries
    a hint; the hint is at most 120 bytes, one `strk` command or one
    repository-relative filename, and echoes no token that resolved to no
    registered name (Edit 2).
  - TC-HELP-12: the summary is compared with the registry, not a §6.2
    `Summary` cell.
- `docs/v0-entity-state-reference.md:1078`, `:1102` and `:4127-4129`: the error
  shape gains the optional `hint`; the help carve-out follows §6.1's help
  surface (the sub's page, not a usage line).
- `README.md:91`: "`strk <verb> --help` prints its signature" → prints its
  page, matching Edit 4.

### Gates to re-run after applying

- `go test ./internal/scaffold/... -run TestInitGolden -update-golden`, then
  `go test ./...` and `make lint`, all exit 0.
- `wc -c` of this file at or below 16384.

## Status

Accepted 2026-09-15; applied 2026-09-15 as spec revision 3.146, with
test design revision 91 and entity-state reference revision 47; size
class **full** (the applying commit touches code and tests,
`openspec/README.md`). Review tier per
`.claude/critic-lenses.md` §0: **FULL** (code follows); round held over
the applying commit: `docs/research/2026-09-15-s2-help-critic-round-outcome.md`.

## Ratification

Owner ruling 2026-09-06, recorded by meaning in
`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:587-603`:
H-D1 — the error JSON gains a bounded `hint` field, at most 120 bytes,
omitted when empty, on agent-ergonomics grounds; H-D2 — a bare `strk`
refuses at exit 2 while printing the full help text. Edit 2's hint and
Edit 3's bare-invocation sentence encode those rulings. The rest of the
delta was accepted on 2026-09-15 by an independent verifier returning
ACCEPTABLE on its third pass (batched mode, `.claude/CLAUDE.md` "Decision
forks"), after two passes whose findings were folded in; the three design
choices the rulings leave open (summaries in the registry, a two-level verb
without a subverb, the version tokens) take the options the rationale
argues.
