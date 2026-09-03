<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# CLI conventions audit — selftracked help surface for an agent caller

Generated: 2026-09-03T07:56:59Z (`date -u`)
Binary: built from working tree, git HEAD `d06ae65`; `internal/version.Version` = `"0.0.0-dev"` (`internal/version/version.go:6`), and `version.String()` is **never called anywhere outside its own test** (`grep -rn 'version.String' --include='*.go' .` → only `internal/version/version_test.go`) — no `--version`/`version` surface exists to print it.
Dispatcher citation: `cmd/selftracked/main.go:20` (`os.Exit(run())`, the repo's one `os.Exit` call — confirmed by `grep -rn 'os.Exit(' --include='*.go' .`) → `internal/cli/dispatch.go:64` `dispatch()` is the verb switch (`resolveVerb` at `internal/cli/dispatch.go:249`, `resolveSub` at `internal/cli/dispatch.go:266`); usage strings live as a `Usage` field per `cli.Sub` (`internal/cli/cli.go:41`) and are printed by `printTopUsage`/`printVerbUsage`/`printSubUsage` (`internal/cli/dispatch.go:327-339`). `-h`/`--help` are recognized only as the literal tokens `-h` and `--help` (`isHelpToken`, `internal/cli/dispatch.go:58-62`); the word `help` is **not** special-cased anywhere and is treated as an ordinary (unknown) verb token.

All probes below were run read-only: no verb that writes was invoked without `--help`/`-h`/`help <verb>`, and `criteria check` was never run. Commands, exit codes and stdout/stderr routing are quoted verbatim from the shell.

## 1. Root and cross-cutting checks

| Check | Result | Evidence |
|---|---|---|
| `--help` lists every verb | Yes, names only, no one-line descriptions | `usage: selftracked <verb> [args]` / `verbs: config create criteria dump edit epic gate import init link list load log park paths prime ready rel reopen set-status show stale state story unlink unpark verify worklog` |
| Usage synopsis at root | Only `<verb> [args]` — no per-verb signature | same line |
| `-h` synonym for `--help` | Yes, identical output, exit 0, stdout | `./bin/selftracked -h` → same as `--help`, `rc=0` |
| `help` (bare word) synonym | **No** — treated as unknown verb | `./bin/selftracked help` → `{"error":{"code":"usage","message":"unknown verb \"help\"; …"}}`, `rc=2`, on **stderr** |
| No args | Usage refusal, not top-level help | `./bin/selftracked` → same "a verb is required" JSON error, `rc=2`, stderr |
| `--version` / `version` | **Absent** — both read as unknown verbs | `rc=2` each, JSON error, stderr |
| Unknown verb → stderr, non-zero, suggests `--help` | Partially: JSON to stderr, exit 2, but message does **not** mention `--help` | `{"error":{"code":"usage","message":"unknown verb \"nonsense\"; one of: <28 names>"}}` on stderr, `rc=2` |
| Colour/ANSI noise | None observed | no escape sequences in any captured output |
| `--json` universal | Yes, structurally guaranteed | registry adds it to every `Sub` (`internal/cli/cli.go:76-98`, `flagSet` at `:169-182`) |
| Error shape universal | Yes, `{"error":{"code","message"}}` on every refusal | `internal/cli/cli.go:184-205`; confirmed identical shape across all unknown-verb/help-mistype probes above |
| Exit-code contract | `0` success · `1` refusal (`exitRefusal`) · `2` infra/usage (`exitInfra`) — the **only** three codes in the binary | `internal/cli/exitmap.go:17-19`; single `os.Exit` call confirms nothing bypasses this mapper |

## 2. Per-verb / per-subverb help table

`help exists` = some `--help`/`-h` form prints a usage line (all do). `synopsis` = one-line signature shown. `flags described` = per-flag meaning/type/default shown (beyond the bare `[--flag X]` synopsis token). `example` = a worked example is printed anywhere in help. `exit`/`stream` = observed for the `--help` invocation itself.

| Verb (subs) | help | synopsis | flags described | example | exit | stream |
|---|---|---|---|---|---|---|
| `config` (ls, set) | yes | yes (2 lines, one per sub) | no | no | 0 | stdout |
| `create` | yes | yes, incl. enum + default inline | no | no | 0 | stdout |
| `criteria` (add, met, check, edit) | yes | yes (4 lines) | no | no | 0 | stdout |
| `dump` | yes | yes | no | no | 0 | stdout |
| `edit` | yes | yes | no | no | 0 | stdout |
| `epic` (create, activate, pause, dissolve, show, list, close) | yes | yes (7 lines) | no | no | 0 | stdout |
| `gate` (skip-mark) | yes | yes | no | no | 0 | stdout |
| `import` | yes | yes | no | no | 0 | stdout |
| `init` | yes | yes | no | no | 0 | stdout |
| `link` (+ `archive`/`unarchive` pseudo-subs) | yes, but **`link archive --help` returns the whole dual-grammar line, not an archive-specific one** | yes (combined) | no | no | 0 | stdout |
| `list` | yes | yes | no | no | 0 | stdout |
| `load` | yes | yes | no | no | 0 | stdout |
| `log` | yes | yes | no | no | 0 | stdout |
| `park` | yes | yes | no | no | 0 | stdout |
| `paths` (ls, set, move) | yes | yes (3 lines) | no | no | 0 | stdout |
| `prime` | yes | yes | no | no | 0 | stdout |
| `ready` | yes | yes | no | no | 0 | stdout |
| `rel` (add, rm, tree, cycles) | yes | yes (4 lines) | no | no | 0 | stdout |
| `reopen` | yes | yes | no | no | 0 | stdout |
| `set-status` | yes | yes | no | no | 0 | stdout |
| `show` | yes | yes | no | no | 0 | stdout |
| `stale` | yes | yes | no | no | 0 | stdout |
| `state` | yes | yes | no | no | 0 | stdout |
| `story` (add, ready, start, block, unblock, done, dissolve) | yes | yes (7 lines) | no | no | 0 | stdout |
| `unlink` | yes | yes | no | no | 0 | stdout |
| `unpark` | yes | yes | no | no | 0 | stdout |
| `verify` | yes | yes | no | no | 0 | stdout |
| `worklog` (add) | yes | yes | no | no | 0 | stdout |

Every row: `flags described` = no and `example` = no, without exception — confirmed by reading every `--help` capture; the printer (`printSubUsage`/`printVerbUsage`, `internal/cli/dispatch.go:331-339`) only ever formats `Sub.Usage`, a single hand-written string field, and there is no second field or template step anywhere in the package for per-flag help or examples.

## 3. Findings, ordered by impact on an agent

### F1 — No per-verb one-line descriptions on root `--help`, only names
An agent that has never seen this CLI gets 28 bare tokens and must run `--help` again per verb to learn what each does — no batching, no scent.
- Quoted output: `usage: selftracked <verb> [args]` / `verbs: config create criteria …` (2 lines total).
- Convention missed: cobra's default root template prints `Available Commands:` with a one-line description column (this is what `git help`, `kubectl --help`, and every cobra-based CLI an agent has likely trained on does); clig.dev "Help" §: "when I type just the command name… I should be shown the most important things"; GNU coding standards §4.8 (`--help` should describe the program briefly).
- What a fix would touch: `printTopUsage`, `internal/cli/dispatch.go:327-329`, and the `Verb`/`Registry` types (`internal/cli/cli.go:33-70`) would need a description field to print from — none exists today.

### F2 — `help` (the bare word) is not a synonym for `--help`/`-h`
`./bin/selftracked help` and `./bin/selftracked epic help` both refuse as an unknown verb/subverb rather than showing usage.
- Quoted output: `{"error":{"code":"usage","message":"unknown verb \"help\"; one of: …"}}`, `rc=2`, stderr. And `./bin/selftracked epic help` → `{"error":{"code":"usage","message":"unknown epic subverb \"help\"; one of: create activate pause dissolve show list close"}}`, `rc=2`.
- Convention missed: `help <command>` is the cobra/urfave/clap convention alongside `-h`/`--help` (cobra auto-generates a `help` command; `git help <cmd>` is the canonical example); an agent trained on that convention will try `help` before `--help` and get a refusal shaped exactly like every other mistake, indistinguishable from a real error.
- What a fix would touch: `resolveVerb`, `internal/cli/dispatch.go:249-262`, and `resolveSub`, `internal/cli/dispatch.go:266-286` — `isHelpToken` (`internal/cli/dispatch.go:62`) would need a third case, or a dedicated `help` verb registered in the catalog.

### F3 — No `--version`/`version` at all; `internal/version` is dead code
Neither form exists; both are unknown-verb refusals identical in shape to any other typo.
- Quoted output: `./bin/selftracked --version` → `{"error":{"code":"usage","message":"unknown verb \"--version\"; …"}}`, `rc=2`. `internal/version/version.go:6` defines `version.String()`; `grep -rn 'version.String' --include='*.go' .` returns only the package's own test.
- Convention missed: clig.dev "Output" §: "provide a `--version` flag"; every cobra/urfave scaffold wires this by default; an agent cannot programmatically confirm which binary/version it is talking to (relevant here since the repo's own version-gate flow, `cli.VersionGate`, `cmd/selftracked/main.go:26`, references a versioning concept an agent has no CLI-visible way to query).
- What a fix would touch: `cmd/selftracked/main.go:33-38` (the catalog build) to register a `version` verb, or a dispatcher-level flag check next to `isHelpToken` at `internal/cli/dispatch.go:58-62`.

### F4 — No flag ever gets a described type/default/example beyond the bare synopsis token
Every one of the 28 verbs' `--help` output is exactly the `Sub.Usage` string (`internal/cli/cli.go:41`) — a single line like `usage: worklog add SLUG --story SID|V-N --state ST [--corrects N] [--commits] [--gate] [--review] [--note] [--json]` — with no expansion of what `SID|V-N`, `ST`, or the enum of valid `--state` values are, and no runnable example anywhere in the binary's own output.
- Quoted output: `usage: worklog add SLUG --story SID|V-N --state ST [--corrects N] [--commits] [--gate] [--review] [--note] [--json]` (one line, no elaboration).
- Convention missed: clig.dev "Help": "Show full help when `-h`/`--help` is passed… include examples"; GNU standards §4.7 ("--help should print a message… briefer than the man page, but incorporating all the options"); cobra's default long/short description split and `Example:` field.
- What a fix would touch: `cli.Sub` (`internal/cli/cli.go:35-58`) has no field for a long description or example; `printSubUsage`/`printVerbUsage` (`internal/cli/dispatch.go:331-339`) would need one to print.

### F5 — Placeholder vocabulary (`SLUG`, `SID`, `<id|epic:SLUG>`, `<ref>`) is never explained in help output
Every usage line uses bare placeholders (`SLUG`, `SID`, `<id>`, `<ref>`, `class[@scope]:relpath`) with no glossary reachable from `--help` at any level; the only place the `epic:` marker convention is documented is a Go doc-comment (`internal/cli/dispatch.go:106-108`, `:171-196`) and `docs/v0-spec.md`, neither visible to a caller of the binary.
- Quoted output: `usage: link <id|epic:SLUG> <class[@scope]:relpath> --role R | link archive|unarchive <artifact-ref> [--force] [--json]` — four distinct placeholder shapes in one line, none defined.
- Convention missed: POSIX Utility Syntax Guidelines (metavariable names should be self-evident or defined near their use); clig.dev "Arguments and flags": ambiguous or overloaded argument grammars should be spelled out.
- What a fix would touch: same as F4 — no field exists to carry it; would likely also want a `selftracked help <concepts>`-style page, which does not exist as a verb.

### F6 — Free-text "reason" flag is named differently per verb with no stated rule
Four different flag names carry the same semantic role (a required free-text justification): `--why` (`epic pause`, `epic dissolve`, `story dissolve`, `park`, `reopen` — `internal/verb/epics.go:57,67`, `internal/verb/stories.go:90`, `internal/verb/tasks.go:1226,1308`), `--reason` (`story block` — `internal/verb/stories.go:62`), `--resolution` (`story unblock` — `internal/verb/stories.go:70`), and `--note` (`create`, `edit`, `rel add`, `paths set`, `set-status` — `internal/verb/tasks.go:931`, `internal/verb/dict.go:194`, `internal/verb/relations.go:38`). One pair, `criteria add`, deliberately aliases two flag names for one field (`--text`/`--criterion`, `internal/verb/criteria.go:98-100`, the second flag's help text says "the same flag as --text, under the corpus's historical spelling") but nothing states that principle for the four reason-shaped flags above, so an agent must memorize per-verb which of `--why`/`--reason`/`--resolution`/`--note` applies rather than pattern-matching.
- Quoted output: `usage: story block SLUG SID --reason TEXT` vs `usage: story unblock SLUG SID --resolution TEXT` vs `usage: story dissolve SLUG SID --why TEXT` — three flag names for the same shape of value across three sibling `story` subverbs.
- Convention missed: clig.dev "Consistency" ("use the same flag names for the same purpose across all your commands"); this may be intentional (block-reason vs unblock-resolution vs dissolve-why are arguably distinct concepts), but nothing in the help surface says so, so from the outside it reads as inconsistency rather than design.
- What a fix would touch: no single file — the flag names are set per verb file (`internal/verb/stories.go`, `epics.go`, `tasks.go`, `relations.go`, `dict.go`); a fix is either a naming pass or a documented rationale reachable from help (see F1/F4).

### F7 — `link archive`/`link unarchive` are keyword-dispatched positionals, not real subverbs, so they get no dedicated help
`link` is registered as a single unnamed `Sub` with `Arity: 2`; the first positional is switched on inside `Run` (`internal/verb/artifacts.go:59-76`) rather than being a `cli.Sub` the dispatcher knows about. `link archive --help` therefore parses `archive` as an ordinary positional and `--help` as the flag, landing on the combined two-forms-in-one-line usage rather than an archive-specific synopsis (which would, e.g., let it drop the irrelevant `--role`).
- Quoted output: `./bin/selftracked link archive --help` → `usage: link <id|epic:SLUG> <class[@scope]:relpath> --role R | link archive|unarchive <artifact-ref> [--force] [--json]` (same as plain `link --help`).
- Convention missed: cobra/clig.dev treat a verb's grammatically distinct forms as distinct subcommands with distinct help, not one combined synopsis with a `|`-alternation an agent has to parse itself.
- What a fix would touch: `linkVerb()`, `internal/verb/artifacts.go:48-78` — would need to become two or three `cli.Sub` entries instead of one, which is a larger structural change than the other findings (also touches the registry's named/unnamed consistency check, `internal/cli/cli.go:102-118`).

### F8 — Help output never points to PROMPT.md or docs/v0-spec.md for fuller detail
`grep -rn 'PROMPT.md\|v0-spec' internal/cli internal/verb internal/dump internal/load internal/verify internal/scaffold` (excluding tests) returns only `internal/scaffold/scaffold.go` (which *writes* PROMPT.md into a scaffolded repo) — no verb's help text references either document.
- Quoted output: n/a (absence) — every `--help` capture above is the full output; none contains "PROMPT" or "spec".
- Convention missed: clig.dev "Help": "point people to more information" (docs, man pages, a website); this repo's own root PROMPT.md is elsewhere described as "the working contract" an agent should read — but the binary itself never says so.
- What a fix would touch: same field gap as F1/F4; likely a one-line addition to `printTopUsage`, `internal/cli/dispatch.go:327-329`.

### F9 — Read/write distinction is not discoverable from help text
Nothing in any `--help` output marks a verb as mutating vs read-only; that distinction is documented only in `.claude/rules/selftracked.md` (project convention, not shipped in the binary) and inferable, at best, indirectly from the presence of required flags like `--why`/`--reason`. `criteria check`, in particular, is a write verb on a non-terminal epic and read-only on a terminal one (per this repo's own rule file) with nothing in `criteria check --help`'s one line (`usage: criteria check SLUG [--json]`) hinting at that.
- Quoted output: `usage: criteria check SLUG [--json]` — identical shape to every read verb's usage line.
- Convention missed: clig.dev doesn't mandate this specifically, but agent-facing tracker conventions and general safety practice (e.g. `git`'s `--dry-run` culture) favor surfacing mutation risk in help, especially for a CLI whose primary documented audience is autonomous agents.
- What a fix would touch: would need a new field on `cli.Sub`/`cli.Verb` (a `Mutates bool` or similar) and a print site in `printTopUsage`/`printVerbUsage`.

## 4. Comparison with two agent-facing trackers

Beads (`github.com/steveyegge/beads`) and Backlog.md (`github.com/MrLesk/Backlog.md`) were checked via their public docs (their actual `--help` output was not capturable from the README alone in either case — both defer to external docs: Beads to `https://beads.gascity.com/`, Backlog.md to `CLI-INSTRUCTIONS.md`). What their **documentation** does that selftracked's **binary help** does not:

- Both ship a command-reference table pairing every command with a one-line description and a ready-to-run example in the same row (Beads: `bd ready` — "List tasks with no open blockers."; Backlog.md: `backlog task create "Feature" -d "Add authentication system"` alongside "Create with description"). selftracked's own `--help` has no description column and no examples anywhere (F1, F4).
- Both are structured around task-shaped verbs with obvious mnemonic names (`ready`, `claim`, `draft create`/`draft promote`) that read as sentences; selftracked's verbs are comparably clear (`ready`, `stale`, `park`/`unpark`) but its flag-naming is less consistent across siblings (F6).
- Neither README's public excerpt demonstrates a documented flag-type/default table or a `--version`/exit-code contract either — so selftracked's F3 gap (no `--version`) and F4 gap (no per-flag docs) are not unique failures relative to these two peers as far as their READMEs show; this could not be fully verified without their actual `--help` output, which was not reachable via the fetched pages.

This comparison is necessarily partial: both peer projects' true `--help` behavior lives in external doc sites/CLI-INSTRUCTIONS.md that were not exhaustively fetched, so the comparison is against their *documented* command style, not a verified transcript of their own `--help`.

## Summary of what was NOT run

Per the mandate, no verb was invoked in a form that would execute a write: every write-shaped verb (`create`, `edit`, `set-status`, `park`, `unpark`, `link`, `unlink`, `story *`, `worklog *`, `criteria *` other than viewing usage, `gate *`, `config set`, `paths set`/`move`, `reopen`, `rel add`/`rm`, `init`, `load`, `dump` without `--stdout` note, `import`) was only ever probed with `--help`/`-h`. `criteria check` was never run in any form, per the explicit prohibition.
