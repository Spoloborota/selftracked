# CLI conventions by public precedent: task #256 forks H-D1 and H-D2

Generated 2026-09-06. Extends `docs/research/2026-09-03-cli-conventions-audit.md`
(this repository's own `--help` audit) and
`docs/research/2026-09-03-agent-facing-help-design.md` §5 and "Decisions for
the owner" D1/D2, which already proposed answers; this document checks those
proposals against outside evidence rather than repeating the internal audit.

Two questions, both from task #256:

- **H-D2** — does a bare invocation of a verb-dispatch binary (no verb, no
  flags) print help and exit 0, or refuse with a usage error at a non-zero
  exit?
- **H-D1** — does a refusal's JSON error object carry a bounded `hint` key
  alongside `code` and `message`?

## 1. Bare invocation

### 1.1 What was actually measured

Commands below were run read-only (`<cmd> </dev/null`, harmless, no state
change) on this machine for every tool installed; the rest are cited to
documentation or issue-tracker discussion. "Prints" records where the help/
usage text landed; "exit" is the process exit code.

| Tool | Prints on bare invocation | Where | Exit | Source |
|---|---|---|---|---|
| git | full command list + pointers to `git help` | stdout | **1** | measured this session: `git </dev/null` → 2290 bytes stdout, 0 bytes stderr, `rc=1` |
| npm | usage + command list | stdout | **1** | measured this session: `npm </dev/null` → 1255 bytes stdout, 0 bytes stderr, `rc=1` |
| go | full subcommand list + "Use go help \<topic\>" | stderr | **2** | measured this session: `go </dev/null` → 0 bytes stdout, 1869 bytes stderr, `rc=2` |
| ripgrep (rg) | short usage line ("requires at least one pattern") | stderr | **2** | measured this session: `rg </dev/null` → 62 bytes stderr, `rc=2` — NB: `rg`'s bare positional is a search pattern, not a verb; different shape, kept for completeness only |
| brew | usage/example block | stderr | **1** | measured this session: `brew </dev/null` → 468 bytes stderr, `rc=1` |
| uv | short usage + "the following required arguments were not provided" | stderr | **2** | measured this session: `uv </dev/null` → 3050 bytes stderr, `rc=2` (uv is a clap/Rust CLI; clap's default when a subcommand is required and absent is a usage error, exit 2) |
| aws | usage + "the following arguments are required: command" | stderr | **2** | AWS CLI return-codes doc: "2 – The command entered on the command line failed to be parsed, which can be caused by missing required subcommands" (`docs.aws.amazon.com/cli/latest/topic/return-codes.html`) |
| az | usage + "the following arguments are required: _subcommand" | stderr | **2** | Azure CLI issue #21352 ("az bicep" with no subcommand fails with the same argparse-required-subparsers error) and #23430; Azure CLI's subcommand dispatch is Python `argparse` with required subparsers, argparse's own documented default exit code for a parse error is 2 |
| gh | full command reference | stdout | **0** | measured this session: `gh </dev/null` → 2716 bytes stdout, 0 bytes stderr, `rc=0` |
| docker | full command reference | **stderr** | **0** | measured this session: `docker </dev/null` → 0 bytes stdout, 4770 bytes stderr, `rc=0` — help text on stderr but exit 0 |
| kubectl | full command reference | stdout | **0** | measured this session: `kubectl </dev/null` → 3273 bytes stdout, 0 bytes stderr, `rc=0` |
| gcloud | group/command index | stdout | **0** | Google Cloud SDK docs, `command-conventions` topic: "Group commands are executable, but only for displaying help" and gcloud's own exit-code convention: "Exit status 0 indicates success. Any other exit status indicates an error." (`cloud.google.com/sdk/gcloud/reference/topic/command-conventions`) — an argument-less group invocation is documented as the *success* path, not an error |
| cargo | subcommand list ("USAGE: cargo [SUBCOMMAND]") | stdout (documented) | **not verified** | not installed on this machine; GitHub issues (`rust-lang/cargo` #10195, #2825) describe the printed content but none states the exit code — excluded from the tally below rather than guessed |
| terraform | "Main commands" index | stdout (documented) | **not verified** | not installed; community threads describe the printed content, none states the bare-invocation exit code with a citable source — excluded |
| pip | usage line | documented, unspecified stream | **not documented** | `pip.pypa.io/en/stable/cli/pip/` does not document behavior or exit code for a bare invocation; pip's own maintainers flag exit codes generally as undocumented (`pypa/pip#10683`) — excluded |
| poetry | help for the `list` command (Cleo's default-command mechanism) | documented | **0 (inferred)** | `python-poetry/cleo` issue #249 and poetry's own CLI docs: "simply call `poetry` to see the complete list of commands" — this is Cleo's `list` command running as the configured default, not an error path, so it is architecturally a success case; no independent exit-code citation found, kept as an example of the "friendly framework" pattern but not counted numerically |
| fd | lists files under cwd (no help, no error) | stdout | **0** | `sharkdp/fd` README: "If fd is used without any arguments, it recursively displays all files and directories in the current working directory" — different shape entirely: fd's bare positional is an optional search pattern with an implicit catch-all default, not a verb; not comparable to a verb-dispatch refusal and excluded from the tally |
| jq | reads stdin, produces nothing on empty input, no error | none | **0** | measured this session: `jq-1.8.2 </dev/null` → 0 bytes out, `rc=0`. jq is a stream filter (implicit `.` filter over stdin), not a verb-dispatch CLI; on an interactive terminal, bare `jq` blocks waiting for stdin rather than printing help — excluded from the tally, kept to show the family boundary |
| sqlite3 | opens an interactive REPL | n/a | n/a | not run (this repository's own project rule forbids invoking `sqlite3`, and the harness's own permission layer independently declined the command); sqlite3's documented behavior is well known to be "opens a REPL," the same shape as `deno` below |
| deno | opens an interactive REPL | n/a | n/a | measured this session: `deno` with no args starts the REPL (confirmed by observed banner text); this is exactly clig.dev's own named exception for programs that are "interactive by default" |

### 1.2 Tally (verb-dispatch tools only, exit code directly evidenced)

- **Refuses, non-zero exit:** git (1), npm (1), go (2), brew (1), uv (2), aws (2), az (2) — **7**
- **Treats bare invocation as help, exit 0:** gh (0), docker (0), kubectl (0), gcloud (0) — **4**
- **Excluded** (not a verb-dispatch shape, or exit code not independently citable): rg, cargo, terraform, pip, poetry, fd, jq, sqlite3, deno — 9

This is **not** a near-universal convention in either direction. It splits
7-to-4 toward refusing, among the tools where the exit code could actually be
pinned to a citation. The internal design document's claim that "git, npm,
cargo, go all print help on bare invocation" **conflates two independent
axes**: what gets printed and what the exit code is. On the printed-content
axis it is correct — every verb-dispatch tool measured here prints a full
help/command listing on bare invocation, including git and go, which still
exit non-zero. Nobody dumps a bare unhelpful error. But "prints help" and
"exits 0" are not the same claim, and the tools this repository would most
want to resemble by lineage (a Go binary with a git-style verb set, closer to
`go`/`git` than to a Kubernetes-style resource-group CLI) sit on the
**refuse** side: `go` itself, the language selftracked is written in, exits 2
on bare invocation while printing its full topic list to stderr.

The pattern that best explains the split is **library/framework lineage, not
recency or friendliness**: the four exit-0 tools (gh, docker, kubectl) are
all built on Cobra, whose documented default behavior when a command has
subcommands but no `Run` function of its own is to print usage and return a
nil error — i.e., exit 0 is that library's default, inherited by every Cobra
app unless overridden. `gcloud`'s own docs independently describe the same
default for "group" commands. The exit-2 cluster (uv, aws, az) is explained
the same way: uv is a clap/Rust CLI, and clap's documented default for a
command marked `subcommand_required` is a parse-error exit (2); aws and az
are both Python `argparse` with required subparsers, and argparse's
documented default for a missing required subparser is also a parse error
(2). git (1) and npm (1) predate both frameworks and hand-roll their own
dispatch. selftracked's dispatcher is hand-rolled Go using the standard
`flag` package (per the audit doc's citation of `internal/cli/dispatch.go`),
which is exactly `go`'s own family (custom dispatch, no framework default to
inherit) — the one member of this survey that is selftracked's closest
architectural relative, and it refuses.

### 1.3 Normative guidelines

- **clig.dev** (`clig.dev`, fetched this session): "When `myapp` or `myapp
  subcommand` requires arguments to function, and is run with no arguments,
  display concise help text." This settles the **content** question — help,
  not silence, not a bare stack trace — but the same document's separate exit-
  code section only states the general rule ("Return zero exit code on
  success, non-zero on failure") and **does not** say which side of that line
  a no-required-arguments invocation falls on. clig.dev is silent on exactly
  the sub-question this fork is about.
- **POSIX/GNU**: no POSIX utility convention specifies behavior for a command
  invoked with zero arguments when arguments are otherwise required; the GNU
  Coding Standards fix `--help`/`--version` as mandatory options (both exit 0
  by GNU's own convention) but say nothing about the no-argument case
  distinct from `--help` itself. The convention that is actually normative
  and unanimous across every tool surveyed, including selftracked today, is
  narrower than the fork's framing: `--help`/`-h` always exits 0. Bare
  invocation is a different code path that different tools route to a
  different outcome.

### 1.4 Verdict — H-D2 does not dissolve

The evidence does not give a "clear majority plus a normative source on one
side, and no accepted ADR or ruling of this repository against it" (the
inventory document's own dissolution bar). It gives a real split (7 vs. 4 on
directly-evidenced tools) explained by framework lineage rather than
recency, no normative guideline that reaches the exit-code question, and
selftracked's own closest relative in this survey (`go`, hand-rolled
dispatch, no framework) sitting on the refuse side. **This fork survives and
should go to the owner as a genuine choice, not a ratification.**

**Options, with what is actually at stake:**

- **(a) Bare invocation prints help, exits 0** (the design document's current
  recommendation). Consequence: a caller (human or agent) that runs the
  binary with a typo'd or missing verb, or an agent that probes the binary's
  existence with no arguments as a liveness check, gets a success exit
  regardless of intent. Matches the CLIs that most resemble a resource
  browser (gh, docker, kubectl, gcloud) — tools where "browse what's here" is
  a legitimate zero-argument use case.
- **(b) Bare invocation refuses, exits non-zero, printing the same help
  content on stdout** (matches git/go's actual behavior: full help text, but
  a scriptable non-zero signal). Consequence: an agent's own retry/backoff
  logic, or a shell script chaining `selftracked && next-step`, can rely on
  the exit code to detect "nothing happened here" the same way it already
  relies on `usage` at exit 2 for every other malformed invocation this
  project's own §6.1 defines. This is the more consistent reading of
  selftracked's own existing rule that `usage` at exit 2 covers "arity […] a
  malformed invocation the dispatcher refuses" (`docs/v0-spec.md:2444-2449`)
  — an invocation with the required verb positional entirely absent is an
  arity failure by that rule's own wording, and today's binary already
  implements it that way (audit doc: `dispatch.go:250-252`, "a verb is
  required", exit 2).

**Recommendation: (b), refuse at exit 2, keep printing the full help text.**
Not because precedent forces it — it does not — but because it is the option
consistent with a rule §6.1 already states for every other missing-required-
token case, and because selftracked is an agent-facing CLI whose own
CLAUDE.md and worklog conventions lean on exit codes as the mechanical
"did this succeed" signal throughout (`git diff`/`git status --porcelain`
checks, `criteria check`'s own exit-1-on-failure contract). Changing only the
bare-invocation case to exit 0 would make it the single verb-shaped gap in an
otherwise exit-code-driven contract, for a benefit (matching gh/docker/
kubectl) that requires adopting those tools' framework default rather than
following a chosen design.

## 2. The `hint` field in machine-readable errors

### 2.1 Survey

| Source | Field name | Shape | Bounded? | Stable/documented? | Citation |
|---|---|---|---|---|---|
| GitHub REST API | `documentation_url` | URL string | Yes, in practice (always a URL) | Yes — documented convention: "most errors will also include a documentation_url field pointing to some content that might help you resolve the error" | `docs.github.com/en/rest/using-the-rest-api/troubleshooting-the-rest-api` |
| Stripe API | `doc_url` | URL string | Yes (URL) | Yes — documented: "its doc_url attribute contains a link to that error code's entry in the error codes table" | `docs.stripe.com/api/errors` |
| RFC 9457 (Problem Details) | none of the five core members (`type`,`title`,`status`,`detail`,`instance`) is a hint/suggestion field | — | — | The spec explicitly allows arbitrary **extension members** beyond the five, but does not name or standardize a `hint`/`suggestion` member | `datatracker.ietf.org/doc/html/rfc9457` |
| JSON:API errors object | members are `id`,`links`,`status`,`code`,`title`,`detail`,`source`,`meta` — `links.about` is the closest analog (a URL), `meta` is a free-form dumping ground | `links.about`: URL; `meta`: arbitrary | `links.about` yes (URL); `meta` no | `links.about` is documented; nothing named `hint` exists | jsonapi.org error objects spec (cross-checked against RFC 9457 comparison pieces surfaced this session) |
| MCP (JSON-RPC 2.0 base) | optional `data` member on the error object | arbitrary type, no defined schema | No | The **existence** of the slot is spec-stable; its **content** is explicitly implementation-defined ("additional information of any type") | MCP specification, "basic" page (`modelcontextprotocol.io/specification/draft/basic`) |
| Docker Engine API | `message` only (some responses nest `errorDetail: {code, message}`) | plain string | n/a | Yes, but no hint/suggestion field at all | moby/moby issue #45543 (`{"message":"invalid JSON: ..."}`) and Docker API error-shape discussion this session |
| AWS CLI / AWS service errors | service errors carry `Code`/`Message` (sometimes `Type`); no hint field. Client-side parse failures print plain-text troubleshooting prose, not JSON | n/a | n/a | `Code`/`Message` stable; no hint | `docs.aws.amazon.com/cli/latest/userguide/cli-chap-troubleshooting.html` |
| `gh api` / GitHub CLI | surfaces the raw GitHub API error JSON verbatim (`message` + `documentation_url`); `gh` itself appends plain-text suggestions ("Run gh <command> --help") to **stderr prose**, not a JSON field | prose suffix, unbounded | No | Prose convention, not a schema | observed `gh` help/error text this session; GitHub REST docs above |
| Go tooling (`go build`/`go vet`) | plain-text errors sometimes end "Run 'go help <topic>' for more information" (seen verbatim this session in `go`'s own bare-invocation output) | prose suffix | No | Not JSON at all — Go's own CLI has no `--json` error contract | measured this session, `go </dev/null` |

### 2.2 Pattern across the survey

No source surveyed carries a field with the name `hint` or a bounded,
runnable-command-shaped suggestion string. The two ecosystems with the
closest analog (GitHub, Stripe) standardized on a **stable URL to
documentation**, not a dynamic, per-error suggested next command — a URL is
static per error *code*, cheap to keep stable and testable, whereas a
suggested command like `strk help <verb>` is dynamic per *invocation* and
requires the kind of registry-walk test the design document's own TC-HELP-11
proposes. The pattern that does exist everywhere else a next-step is
communicated (`gh`'s stderr suffix, `go`'s stderr suffix, git's own bare
output ending in "See 'git help \<command\>'") is **prose appended to the
human-readable message**, not a separate machine field — precisely because
none of those callers expect a program to parse the suggestion; the suggestion
is for the human or agent reading the text, and the existing `message` key
already carries that.

### 2.3 Agent-specific evidence

- **Anthropic tool-use docs** (`platform.claude.com/docs/en/agents-and-tools/
  tool-use/implement-tool-use`, cross-checked via `anthropics/skills` this
  session): the guidance is to "send a clear and informative error message
  back to Claude within the content of the `tool_result` block" and set
  `is_error: true`; there is no structured sub-field named `hint` or
  `suggestion` in the tool-result contract — the entire error is one
  human/agent-readable text blob, and Anthropic's own advice is "don't just
  return a generic 'Failed'", i.e. put the specificity **in the message**,
  not in a second field.
- **OpenAI function-calling guidance**: the documented contract is a single
  `content` string returned as the tool/function role message; no schema for
  a hint or suggestion sub-field was found in the current guidance surveyed
  this session.
- **MCP specification**: as above, the only extensibility point is the
  generic, schema-less `data` member on the JSON-RPC error object — MCP
  neither recommends nor names a `hint` convention; servers that want to
  suggest a next call put it in `data` however they choose, or in `message`
  text.

No agent-tooling source measured or documented a **normative** stance that a
bounded, separate `hint` key improves agent behavior over folding the same
information into `message`. The closest thing to supporting evidence is
negative: none of the three (Anthropic, OpenAI, MCP) forbid it or discourage
it either — the silence is total, not opposed.

### 2.4 Verdict — H-D1 does not dissolve by counting, but the evidence narrows it

By raw count, zero of the eight surveyed error shapes carry a field named
`hint` in the form the design document proposes (bounded ≤120 bytes, always a
runnable command or bare filename). The two closest analogs (GitHub's
`documentation_url`, Stripe's `doc_url`) both chose a **stable URL**, which is
a materially different design: a URL is timeless per error code and requires
no per-call registry-consistency test, where a `strk …` command hint requires
exactly the TC-HELP-11 test the design document already proposes to keep it
honest. This is not a case with a majority precedent to follow at all —
it is a case where **no other surveyed ecosystem attempted the specific
design being proposed**, which is a different, weaker kind of "no evidence
against it" than the inventory's dissolution bar assumes. There is nothing
here that contradicts an accepted ADR or prior ruling of this repository
either, so the fork is not resolved by that route.

**Options:**

- **(a) Add the bounded `hint` key** (design doc §5.2, ≤120 bytes, one
  `strk …` command or bare filename, `omitempty`). Precedent-neutral: no
  surveyed ecosystem does exactly this, none forbids it. The stated
  rationale (an agent's most common failure is a malformed invocation, and
  today's `message` tells it the 28 verbs but not what to type) is a genuine,
  agent-specific ergonomics argument this survey does not contradict — but it
  is also not one any outside source measures or confirms.
- **(b) Fold the same information into `message` as trailing prose**,
  matching git/go/gh's own convention (`message` ends "…; try 'strk help'")
  and requiring no shape change to `--json`'s error contract at all. This is
  the option every other surveyed CLI actually uses today, including the
  Cobra/argparse/clap family selftracked's own bare-invocation survey (§1)
  just measured.
- **(c) Add a stable URL-shaped field** (e.g. pointing at a `docs/v0-spec.md`
  section or `PROMPT.md`) rather than a dynamic command, matching GitHub/
  Stripe's actual precedent most closely. Weak fit for a local, non-networked
  CLI whose "documentation" is a file in the repo the agent already has open,
  so a URL/path-shaped field would either be a repo-relative path (a filename,
  already covered by design §5.2's "or a bare in-repo filename" clause) or
  dead weight.

**Recommendation stands at (a), yes — but on narrower grounds than "grounded
in the audit, needs only a ratifying citation" (the inventory document's
framing).** The correct framing is: this is a genuinely novel field with no
outside precedent either way, justified by an agent-specific argument
(command discoverability beats prose-parsing) that this survey can report but
not verify, bounded tightly enough (120 bytes, closed shape: command or
filename, `omitempty`) that it cannot regress into the free-text hint problem
RFC 9457's `meta`/MCP's `data` fields represent, and additive to every
current consumer. The owner's ratification of D1 should say **why** (agent
ergonomics, not "precedent"), because precedent does not carry this one.

## 3. Summary for the owner

| Fork | Dissolved? | Evidence | Recommendation |
|---|---|---|---|
| H-D2 (bare invocation: help+0 vs refuse+non-zero) | **No** — real 7-vs-4 split among tools with a citable exit code, explained by framework lineage; no normative source settles the exit-code half of the question; selftracked's own closest relative (`go`, hand-rolled dispatch) refuses | §1 | **(b) refuse, exit 2, still print full help text** — consistent with §6.1's own existing arity/usage rule and with `go`'s precedent, not gh/docker/kubectl's Cobra-default precedent |
| H-D1 (bounded `hint` key) | **No** — no surveyed error shape does exactly this; the two closest analogs chose a stable URL instead; no agent-tooling source is normative either way | §2 | **(a) yes**, on agent-ergonomics grounds stated explicitly as such, not as a ratification of precedent |

## Sources

- https://clig.dev/
- https://docs.aws.amazon.com/cli/latest/topic/return-codes.html
- https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-troubleshooting.html
- https://github.com/Azure/azure-cli/issues/21352
- https://github.com/Azure/azure-cli/issues/23430
- https://cloud.google.com/sdk/gcloud/reference/topic/command-conventions
- https://github.com/rust-lang/cargo/issues/10195
- https://github.com/rust-lang/cargo/issues/2825
- https://pip.pypa.io/en/stable/cli/pip/
- https://github.com/pypa/pip/issues/10683
- https://github.com/python-poetry/cleo/issues/249
- https://python-poetry.org/docs/cli/
- https://github.com/sharkdp/fd/blob/master/README.md
- https://docs.github.com/en/rest/using-the-rest-api/troubleshooting-the-rest-api
- https://docs.stripe.com/api/errors
- https://datatracker.ietf.org/doc/html/rfc9457
- https://modelcontextprotocol.io/specification/draft/basic
- https://github.com/moby/moby/issues/45543
- https://platform.claude.com/docs/en/agents-and-tools/tool-use/implement-tool-use
- https://github.com/anthropics/skills/blob/main/skills/claude-api/shared/tool-use-concepts.md
- https://developers.openai.com/api/docs/guides/function-calling
