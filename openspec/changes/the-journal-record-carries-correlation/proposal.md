# Change: the journal record carries correlation

Target: `docs/v0-spec.md` §6.1 (the journal bullet, the help surface),
§6.2 (the `telemetry` row), §9 ("Running the tool"), a new §11.4, §14,
§16's settings-fence step, §17, the revision history; the unapplied
Edit 7 of `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md`.
Story S8, epic `telemetry`; tasks #339, #342. Applied after
`the-journal-record-names-its-shape`, whose After texts are this
proposal's Before texts where both edit one passage; line numbers
are of revision 3.146.

## Rationale

A journal row cannot say which agent or turn ran it: the tool
environment carries only the parent session id
(`docs/research/2026-09-17-hook-corpus-evidence.md:111-130`, C-1, C-2).
The options are worked in `docs/research/2026-09-17-s8-correlation-options.md`
(below "options"); the owner's ruling of #339 adopts
`docs/research/2026-09-17-s8-injection-mechanism.md` ("injection") and
`docs/research/2026-09-17-s8-agent-role-form.md` ("role").

1. **Mechanism (#339).** A PreToolUse hook inserts one hidden flag after
   the positionals of a simple `strk` call, with no permission decision
   (injection `:208-225`, `:239-242`). The decision-less
   `hookSpecificOutput.updatedInput` is measured, not documented (options
   `:90-152`, injection `:406-428`). Wildcard allow rules keep matching;
   exact ones stop (injection `:264-273`), hence opt-in. The dispatcher
   changes are FORCED (options `:238-250`), and so is a hook that never
   exits 2 (options `:287-300`).
2. **Ids and record (main loop).** Call, turn and agent ids travel as
   `digest12` (`internal/telemetry/detect.go:118-125`) in one
   `key=value` flag (options `:403-404`), whose ids the binary accepts
   only as 12 lowercase hex (injection `:208-213`); they land in one
   group, absent when nothing was injected (options `:396-470`), within
   shape 2
   (`openspec/changes/the-journal-record-names-its-shape/proposal.md:19-27`).
3. **Role (#339).** Built-in role words from a closed list, any other
   role as a class plus a digest, no §14 exception (role `:140-160`,
   `:229-260`).
4. **Switch (#342).** The gitignored marker plus one per-machine
   variable, either turning the feature on, one switch for both hooks,
   no per-repository override; plugin `userConfig` deferred
   (`docs/research/2026-09-17-s8-opt-in-switch-home.md:185-218`,
   `:235-264`).
5. **Delivery.** Both copies carry the hooks, inert until the switch is
   on, because a shipped hook cannot be conditional otherwise (injection
   `:226-238`) and one model then serves both routes (options `:65-72`).
   The effects list (injection `:276-287`) moves from `init`'s printout
   to `telemetry correlation on`: at install the hooks do nothing, so the
   list matters when the switch is turned on. The shipped command
   swallows every exit, so a `strk` older than the hooks does not block
   calls. The two PROMPT sentences go to the working-loop skill under
   the plugin (injection `:305-313`).
6. **Gate.** The interactive measurement M-I (injection `:366-405`, task
   #340) is run before implementation; a failure reopens #339.

## Inline delta

Where an After below is part of a §6.2 table cell, it is one line.

### Edit 1 — §6.1, the journal bullet

Before (`docs/v0-spec.md:2770-2771`):

```
- **Every invocation is journalled** (amendment
  `the-binary-keeps-a-journal-of-every-invocation`). The binary writes
```

After:

```
- **Every invocation is journalled** (amendment
  `the-binary-keeps-a-journal-of-every-invocation`), except
  `telemetry hook`'s own (§11.4), which would double every correlated
  call. The binary writes
```

Before (Edit 1 After of `the-journal-record-names-its-shape`):

```
  carries seven groups, nested two levels except the `flags` map inside `cmd`,
```

After: the same line with `eight groups`.

Before (the same text):

```
  source), `caller` (hook · claude · tty · other), `cmd` (verb, subverb,
```

After:

```
  source), `caller` (hook · claude · tty · other), `corr` (present only
  when a valid `--x-corr` (§11.4) was given, each key absent when not
  given: `call`, `turn` and `agent`, `digest12` of the harness's
  tool-use, prompt and agent ids, `agent` absent in the main loop;
  `role`, one of `Explore` · `Plan` · `general-purpose` · `claude` ·
  `statusline-setup` · `claude-code-guide` · `plugin` (a value holding
  `:`) · `custom` · `invalid` (outside §11.4's charset or cap); and
  `role_key`, `digest12` of the raw role, for `plugin` and `custom`
  only — advisory fields, a caller being able to type the flag),
  `cmd` (verb, subverb,
```

### Edit 2 — §6.1, the help surface (`docs/v0-spec.md:2576`)

Before:

```
  declares with its description (`--json` included), at least one
```

After:

```
  declares with its description (`--json` included) except §11.4's
  hidden `--x-corr`, at least one
```

### Edit 3 — §6.2, the `telemetry` row (`docs/v0-spec.md:2970`)

Before (signature cell): `` `tail [--since REF] [--verb V] [--limit N]` | ``
After: `` `tail [--since REF] [--verb V] [--limit N]` · `correlation on\|off` · `hook` | ``

Before (notes cell):

```
past which each record is dropped; under an off switch
```

After:

```
past which each record is dropped, and §11.4's correlation — `on (env)`, `on (marker)` or `off`, an environment source being seen only by the process it was set for — whether today's file holds a `corr` group, the share of today's `caller=claude` records without one, and the count of permission requests met by rewritten calls, with the remedy beside a non-zero count; under an off switch
```

Before: `` `path` prints the journal directory; ``
After: `` `correlation on`/`off` create or remove §11.4's marker, never the variable, `on` printing §11.4's recipe; `hook` is §11.4's handler, never typed; `path` prints the journal directory; ``

Before: `` `on`, `off` and `clear` write per-machine gitignored state only. ``
After: `` `on`, `off`, `correlation`, `hook` and `clear` write per-machine gitignored state only. ``

### Edit 4 — §9, "Running the tool"

Before (Edit 4 After of `the-journal-record-names-its-shape`, its tail):

```
  journal records that traffic as `hook` and not as the agent's.
```

After:

```
  journal records that traffic as `hook` and not as the agent's. It
  tells the agent never to type `--x-corr`, and to report, not retry,
  a refused call whose text shows §11.4's rewrite.
```

### Edit 5 — a new §11.4 (`docs/v0-spec.md:4675-4677`)

Before:

```
out-of-scope work; never answer PO questions.

---
```

After (the new text, followed by one blank line, between the blank line
and the `---`):

````
### 11.4 Correlation hooks

```json
{"hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "if": "Bash(strk *)", "timeout": 5, "command": "sh -c 'o=$(strk telemetry hook 2>/dev/null) && printf %s \"$o\"; exit 0'"}]}],
  "PermissionRequest": [{"matcher": "Bash", "hooks": [{"type": "command", "if": "Bash(strk *)", "timeout": 5, "command": "sh -c 'o=$(strk telemetry hook 2>/dev/null) && printf %s \"$o\"; exit 0'"}]}]}}
```

**Two hooks tie a journal record to its agent and turn** (amendment
`the-journal-record-carries-correlation`; story S8). The settings
template and the plugin carry both, inert until **the switch** is on:
`STRK_CORRELATION=1` (exactly `1`; any other value is off) in the
environment Claude Code gives its hooks
(per machine — a shell profile or the `env` key of the user's settings;
a shared project file's `env` applies once the folder is trusted, so a
trusted repository can turn it on), or `telemetry correlation on`'s
marker in `.selftracked/journal/` (per repository; `correlation off`
removes only the marker; `telemetry clear` keeps it, as it keeps
`off`'s). Any §6.1 off switch silences both. The
command exits 0 whatever `strk` does, so a binary without the subverb
blocks nothing.

**On PreToolUse**, `telemetry hook` rewrites a simple `strk` command —
no separator, pipeline, substitution or redirection — to carry
`--x-corr=call=…,turn=…,agent=…,role=…,role_key=…` right after its
positionals, removing any caller-typed `--x-corr` first, and prints only
`hookSpecificOutput` with `hookEventName` and an `updatedInput` that is
the received `tool_input` with only `command` replaced, never a
`permissionDecision`. It rewrites only when `strk` on its `PATH` is the
binary running it, and leaves alone what it cannot resolve: an unknown
verb, a help token, too few positionals. Each raw harness value is
checked before digesting: ASCII letters, digits, `_`, `-` and `:`, at
most 128 bytes; an id failing the check drops its key, a role failing it
is `invalid`; when no key survives, it prints nothing. Ids are digested, so no raw harness id reaches the
command. On any
fault it prints nothing. Two installed copies compute the same rewrite.
**On PermissionRequest** it decides nothing: it counts a request whose
command carries the flag, in a file in `.selftracked/journal/` that
`telemetry clear` deletes (two installed copies count twice), and prints a `systemMessage` naming the rewrite,
which print mode does not show.

The dispatcher accepts `--x-corr` on every sub and keeps it off help
pages, `cmd.flags` and `cmd.argv` (before the clip). Its value is
comma-separated `key=value` pairs, each of `call`, `turn`, `agent`,
`role`, `role_key` at most once, `role` a §6.1 word, `role_key` only
beside `role=plugin` or `role=custom`, and every other value exactly 12
lowercase hex characters; anything else is a `usage` refusal.

**`telemetry correlation on` prints the recipe**: an exact allow rule
(`Bash(strk list)`) stops matching a rewritten call and prompts, or
refuses in print mode, while `Bash(strk *)` and `Bash(strk <verb> *)`
keep matching; the hook's and the shell's `strk` must be one build, else
the flag is refused; compound commands stay uncorrelated; deny and ask
rules see the rewritten text, which shows in prompts and denials; keep
one installed copy; the two switch sources, the trust caveat, and that
the variable is turned off only where it was set.
````

### Edit 6 — §14, the journal bullet (`docs/v0-spec.md:4799`)

Before:

```
  typed, redacted only at export (§17) — so the bullet above stays true of
```

After:

```
  typed, redacted only at export (§17), except `--x-corr`, which §6.1
  records only as `corr`'s bounded values — so the bullet above stays true of
```

### Edit 7 — §16, the settings-fence step

Before (`docs/v0-spec.md:5067-5068`):

```
  task **#262**): `make gates` fails when the `SessionStart` command §11.1
  quotes differs from the one
```

After:

```
  task **#262**): `make gates` fails when the `SessionStart` command §11.1
  quotes, or the `PreToolUse` or `PermissionRequest` member §11.4 quotes
  (located by the §11.4 heading under the same rule), differs from the member
```

Before (`:5084-5085`):

```
  thing the three copies genuinely share is the decoded `hooks.SessionStart`
  member. That member, and not the whole `hooks` object, is what is
```

After:

```
  thing the three copies genuinely share is the decoded members §11.1 and
  §11.4 quote. Those members, and not the whole `hooks` object, are what is
```

Before (`:5086`):

```
  compared: §11.1 documents the SessionStart member alone, and a template
```

After:

```
  compared: §11.1 documents the SessionStart member alone and §11.4 its
  two members, and a template
```

Before (`:5094`):

```
  valid JSON, the member absent from any copy, and an absent file are each a
```

After:

```
  valid JSON, a quoted member absent from any copy, and an absent file are each a
```

Before (`:5101`):

```
  the document, a one-byte divergence in the **golden**, an absent marker, a
```

After:

```
  the document, a one-byte divergence in the **golden**, a one-byte
  divergence in a §11.4 member, an absent marker, a
```

### Edit 8 — §17 (`docs/v0-spec.md:5187`)

Before:

```
violated here.
```

After:

```
violated here. Deferred by `the-journal-record-carries-correlation`
(§11.4): a plugin `userConfig` source for the correlation switch, until
the plugin ships, and a record of a call refused before it ran, until
`PermissionDenied` is observed.
```

### Edit 9 — the plugin proposal's Edit 7 (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:341`, `:345`)

Before: `> is the `plugin/` directory. The plugin carries four things and no fifth: the`
After: the same line with `five things and no sixth`.

Before:

```
> finding neither, prints the install instruction and exits 0.
```

After:

```
> finding neither, prints the install instruction and exits 0; and §11.4's
> **correlation hooks**, inert until their switch is on. The plugin README
> states §11.4's recipe, the working-loop skill carries §9's two
> `--x-corr` sentences, and once the plugin's hooks file carries §11.4's
> members, §16's settings-fence step compares that copy too.
```

Its Status tail, Before (as `the-journal-record-names-its-shape` leaves
it):

```
by `the-journal-record-names-its-shape` (#338) on D under this
ratification.
```

After (D2 being the date of application):

```
by `the-journal-record-names-its-shape` (#338) on D under this
ratification. Edit 7 corrected by `the-journal-record-carries-correlation`
on D2 under this ratification.
```

### Edit 10 — the revision history (`docs/v0-spec.md:13`, `:1763`)

Line 13 becomes the next free revision. Before (the tail
`the-journal-record-names-its-shape` leaves, M its revision):

```
`telemetry`) (rev M) → this revision.
```

After (N being the next free revision):

```
`telemetry`) (rev M) → the journal record carries correlation: two
opt-in hooks insert a hidden `--x-corr` flag, and §6.1 records its call,
turn and agent digests and a closed-vocabulary role as `corr` within
shape 2; `telemetry` gains `correlation on|off` and `hook`
(`the-journal-record-carries-correlation`, §6.1, §6.2, §9, §11.4, §14,
§16, §17; story S8, epic `telemetry`) (rev N) → this revision.
```

## Status

Accepted; applied — see the applying commit. Size class: full. Review tier under
`.claude/critic-lenses.md` §0: FULL — the change reaches hooks, the
dispatcher and scaffold templates; the combined FULL round of #337's
step 7 was held: `docs/research/2026-09-27-352-critic-round-outcome.md`.
Implementation waits for M-I (#340) recorded under
`docs/research/`. Applying it also touches
`internal/scaffold/templates/claude_settings.json` and its golden,
`internal/scaffold/templates/PROMPT.md` and its golden, this
repository's `PROMPT.md` and `.claude/settings.json`,
`scripts/check-settings-fence.py` and its fixture, `internal/cli`
(the flag), `internal/verb` (the `correlation` and `hook` subverbs,
`status`), `internal/telemetry` (the group, the switch, the counter,
which `DataFiles` lists so that `clear` deletes it) and their tests (options `:519-559`).

## Ratification

2026-09-24 — the owner ratified this proposal as drafted.

Rulings already given, recorded by meaning: 2026-09-17 — S7 and S8 are
worked as one batch, one shape version, both amendments applied before
the implementation commit (#337). 2026-09-17 — argument injection with
digests, stale-flag removal, the same-binary check, a per-machine opt-in
and a counting PermissionRequest observer; the role as built-in words or
a class plus a digest; the recipe carries the workspace-trust caveat; M-I
is run by hand first (#339).
