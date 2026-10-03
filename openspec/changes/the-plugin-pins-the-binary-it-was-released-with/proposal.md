# Change: the plugin pins the binary it was released with

Target: `docs/v0-spec.md` at revision 3.167 — §11's preamble (the member
list and the one-version paragraph), §11.1's script order, §11.4's first
paragraph, a new §11.5 before §12, and §16's plugin gates. Revision bump:
**the next free revision** at application. Size class **full**. Task
**#406**, epic `plugin-implementation`, story S3.

## Rationale

- The owner ruled on 2026-10-02 (recorded on task #406 by meaning): the
  check is a hard mechanical restriction, never an instruction an agent may
  ignore; the plugin pins the EXACT binary version it was built for and a
  mismatch in either direction refuses, naming the version to install; the
  gate is WIDE — while the versions differ in a repository where the plugin
  is enabled, every Bash call is refused except the repair allowlist, reads
  and edits keep working, and the gate clears at the next call; an unstamped
  build passes with one notice line and no setting; the `bin/` wrapper is
  dropped; the terminal and git-hook gap is accepted and written down.
- The design is `docs/research/2026-10-02-plugin-pitfalls-adjudicated-a.md`
  Q-A1 (`:53-63`): string equality, no semver arithmetic; the classes
  absent / release-shaped / unstamped; exit 2 before permission rules are
  evaluated; the refusal covering both directions; SessionStart running the
  gate first; the gap sentence (`:62`, step 9); the unstamped rule (`:63`,
  step 10). Item 3 (`:34`) names `/reload-plugins` in the refusal; item 7
  (`:38`) asks for one coupling sentence and item 5 (`:36`) for the CI rule
  §16 already carries; 7A–7C of
  `docs/research/2026-10-02-adoption-friction-group-b-binary-and-schema.md:146-156`
  put the repair first, address the refusal to the agent, and run the gate
  and §11.4's PreToolUse handler as one dispatcher.
- One number, not two: the owner's ruling of one version for the plugin and
  the binary (`docs/v0-spec.md:4655`) makes the plugin manifest's `version`
  the pin itself, so Q-A1's separate pin file would keep one fact in two
  places and is not created.
- Hard dependency, stated: until #226 stamps a release-shaped version into
  `go install` and archive builds (`internal/version/version.go:6` defaults to
  `0.0.0-dev`), every adopter's binary is unstamped and the gate is inert
  for them; the red path is exercised by §16's fixtures.

## Inline delta

### Edit 1 — §11's member list (`docs/v0-spec.md:4650`)

Before:

```
and §11.4's **correlation hooks**, inert until their switch is on. The
```

After:

```
§11.4's **correlation hooks**, inert until their switch is on; and the
**version gate** (§11.5): a PreToolUse dispatcher on every Bash call and
the script it runs, which also runs §11.4's PreToolUse handler. The
```

### Edit 2 — §11's one-version paragraph (`docs/v0-spec.md:4661-4662`)

Before:

```
pins the exact binary version it was released with; the gate that enforces
the pin, in both directions, is stated by its own amendment; its refusal
```

After:

```
pins the exact binary version it was released with — the pin IS the
manifest's `version`, read from the plugin directory, so one number couples
the plugin and the binary and §8.6's comparison couples the binary and the
schema, nothing else coupling anything; the gate that enforces the pin, in
both directions, is §11.5; its refusal
```

### Edit 3 — §11.1's script order (`docs/v0-spec.md:4734`)

Before:

```
tracked root and that `strk` runs only from there, and no state; it defers
```

After:

```
tracked root and that `strk` runs only from there, and no state; it runs
§11.5's version gate — on a red gate it prints the refusal on stdout and
exits 0, the rule text and the state skipped, and for an unstamped build it
prints the one notice line and goes on; it defers
```

### Edit 4 — §11.4's first paragraph (`docs/v0-spec.md:5172-5173`)

Before:

```
`the-journal-record-carries-correlation`; story S8). The settings
template and the plugin carry both, inert until **the switch** is on:
```

After:

```
`the-journal-record-carries-correlation`; story S8). The settings
template carries both as quoted; the plugin carries the PermissionRequest
member as quoted and runs the PreToolUse handler from §11.5's dispatcher,
after the gate, with the same input, the same output and the same exit 0
on any fault. Both are inert until **the switch** is on:
```

### Edit 5 — a new §11.5 before §12

Inserted before the `---` that precedes "## 12. End-to-end trace"
(`docs/v0-spec.md:5221`); the block is fenced with four backticks because
it carries a fence of its own:

````
### 11.5 Version gate

```json
{"hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "timeout": 5, "command": "sh \"${CLAUDE_PLUGIN_ROOT}/scripts/pre-tool-use.sh\""}]}]}}
```

**The plugin refuses to work with a binary that is not the one it was
released with** (amendment `the-plugin-pins-the-binary-it-was-released-with`;
owner rulings 2026-10-02, task **#406**; evidence
`docs/research/2026-10-02-plugin-pitfalls-adjudicated-a.md` Q-A1). The
check is mechanical — a hook, never an instruction — and it is **exact in
both directions**: the pin is the plugin manifest's `version`, the binary's
is `strk --version` with its `strk ` prefix and any leading `v` stripped,
and the two are compared as strings; no ordering and no semver arithmetic
exist in the gate. Three classes: **no `strk` resolves** — no refusal, the
shim's install line applies; **release-shaped** (`X.Y.Z` or `X.Y.Z-rc.N`) —
equal passes, unequal is **red**; **unstamped** (`0.0.0-dev`, a pseudo-version,
`+dirty`, anything else) — passes, and the SessionStart hook prints one
notice line, `strk <v> is a development build; the plugin's version pin
(<P>) is not enforced`, configured nowhere: a source build matches no
release, so pinning it means nothing, and the notice keeps the bypass
visible.

**Red means exit 2 on every Bash call** in a repository that enabled the
plugin and carries `.selftracked/`, except the **repair allowlist**:
`strk --version`, `strk version`, `command -v strk`, `go install
github.com/Spoloborota/selftracked/cmd/strk@v<P>`, the release-archive
steps (`curl`, `shasum`/`sha256sum`, `gh attestation verify`, `tar`,
`install`), and `claude plugin update selftracked@selftracked`. The
allowlist is anchored on the whole command: a command passes only when
every segment it chains with `;`, `&&`, `||`, `|`, `&` or a newline is
itself a repair step — a variable assignment, or `mkdir -p`, `cd`, `curl`,
`shasum`, `sha256sum`, `tar`, `install`, `gh attestation verify` or
`command -v` opening the segment, none of them carrying a variable
expansion, a substitution, a backtick, a pipe or a redirection, or one of
the exact commands above — so `curl …; git status`, `curl … | sh` and a
substituted argument are refused, and the archive recipe passes only with
its placeholders substituted by hand. Exit 2
stops the call before permission rules are evaluated and shows stderr to
the agent, which is where the refusal goes; reads and edits are not Bash
and keep working; the gate is re-evaluated on every call, so it clears at
the first call after the repair. An internal fault of the gate, an untracked repository and a plugin
that is not enabled here exit 0 and refuse nothing.

**The refusal is written for the agent and leads with the repair**, both
directions in one message: `strk: this plugin needs strk exactly <P>; the
strk on PATH is <B> (<path>). This is the plugin's version gate, not a user
denial: strk and every other Bash call are blocked until the two match.
Install <P>: go install github.com/Spoloborota/selftracked/cmd/strk@v<P>,
or the release archive for <P> checked against its checksums, then retry.
If <B> is the newer one, update the plugin instead: claude plugin update
selftracked@selftracked, then /reload-plugins or a new session. Do not
install an older strk over a tracker the newer one has already migrated
(§8.6).` Giving both remedies is what spares the gate a version comparison
and steers the newer-binary case away from §8.6's forward-only wall.

**The dispatcher is one hook command** (option 7C): the plugin's PreToolUse
member runs `scripts/pre-tool-use.sh`, which evaluates the gate and then,
when the command matches `Bash(strk *)` and the gate is not red, runs `strk
telemetry hook` on the same input and prints its output unchanged — one
member per Bash matcher, so the two never race; on any fault of the handler
it prints nothing and exits 0, as §11.4 requires. The plugin-free settings
file keeps §11.4's direct member; it has no gate.

**Accepted gap, stated here and in the plugin README**: the version gate
binds only the agent's Bash calls inside a Claude Code session with this
plugin enabled. The user's own terminal, the repository's git hooks, and
scripts or Makefiles that call `strk` run whatever `strk` is first on
`PATH`, unchecked. The tracker's data stays protected by the dump's schema
check (§8.6), so a skewed binary there costs verb-set drift, never
corruption; keep that `strk` at the version the plugin names. A plugin's
`bin/` comes after the user's own `PATH` entries and cannot shadow an
installed binary, which is why no wrapper is shipped.
````

### Edit 6a — §11's preamble, the fence sentence (`docs/v0-spec.md:4652-4653`)

Before:

```
two `--x-corr` sentences, and once the plugin's hooks file carries §11.4's
members, §16's settings-fence step compares that copy too.
```

After:

```
two `--x-corr` sentences, and §16's settings-fence step compares the
plugin's PermissionRequest copy with §11.4 and its PreToolUse member — the
dispatcher — with §11.5.
```

### Edit 6b — §16's settings-fence step (`docs/v0-spec.md:5627-5635`)

Before:

```
  quotes differs from the command the plugin's `plugin/hooks/hooks.json`
  carries, or when the `PreToolUse` or `PermissionRequest` member §11.4
  quotes (located by the §11.4 heading under the same rule) differs from the
  member `plugin/hooks/hooks.json`, the adoption skill's settings fragment or
  `internal/scaffold/templates/claude_settings.json` carries, or from the
  one its golden `internal/scaffold/testdata/golden/.claude/settings.json`
  carries (amendment `the-tracker-arrives-as-a-plugin`: the plugin's copies are
  the ones an adopter runs; the template's survive until the scaffold
  retires them). It runs inside `gates`, this section's standing rule applying
```

After:

```
  quotes differs from the command the plugin's `plugin/hooks/hooks.json`
  carries; when the `PreToolUse` dispatcher member §11.5 quotes (located by
  the §11.5 heading under the same rule) differs from the one that file
  carries; or when the `PreToolUse` or `PermissionRequest` member §11.4
  quotes (located by the §11.4 heading under the same rule) differs from the
  member `internal/scaffold/templates/claude_settings.json` carries or from
  the one its golden `internal/scaffold/testdata/golden/.claude/settings.json`
  carries — the `PermissionRequest` member also from the plugin's copy,
  while the plugin's `PreToolUse` member is §11.5's dispatcher and is held
  to §11.5 instead (amendments `the-tracker-arrives-as-a-plugin` and
  `the-plugin-pins-the-binary-it-was-released-with`: the plugin's copies are
  the ones an adopter runs; the template's survive until the scaffold
  retires them). It runs inside `gates`, this section's standing rule applying
```

### Edit 6 — §16's plugin gates (`docs/v0-spec.md:5410-5411`, the sentence's tail)

Before:

```
  previous tag came with a bumped version — a cached install is never
  refreshed otherwise.
```

After:

```
  previous tag came with a bumped version — a cached install is never
  refreshed otherwise. The version gate has its own red and green fixtures
  (§11.5): with a fake `strk` reporting another release-shaped version the
  dispatcher exits 2 naming both versions and the repair, and the session
  script prints the refusal and exits 0 with no rule and no state; with the
  pinned version both exit 0 and the dispatcher passes a `strk` call to
  §11.4's handler; with an unstamped build both exit 0 and the session
  script prints the one notice line; under a red gate each allowlisted
  command exits 0 and a `git status` exits 2.
```

### Edit 7 — the revision history (`docs/v0-spec.md:13`, the Status line; `:1900`, the history's last line)

Line 13's revision becomes the next free revision; the history's last line
gains, before "→ this revision.", the entry below, "(rev N)" standing for
that same next free revision, assigned by the applying commit:

```
→ the plugin pins the binary it was released with: §11.5's version gate,
exact in both directions, wide, with the unstamped rule, the agent-facing
refusal, the one-command dispatcher and the accepted terminal and git-hook
gap (`the-plugin-pins-the-binary-it-was-released-with`, §11, §11.1, §11.4,
§11.5, §16; epic `plugin-implementation`, story S3) (rev N)
```

## Riders

- `plugin/hooks/hooks.json`: the PreToolUse member becomes the dispatcher;
  `plugin/scripts/pre-tool-use.sh` and `plugin/scripts/version-gate.sh`
  are new; `plugin/scripts/session-start.sh` runs the gate first;
  `scripts/check-settings-fence.py`'s table gains the §11.5 row and drops
  the plugin↔template PreToolUse row; `scripts/check-plugin.sh` gains the
  gate fixtures; `plugin/README.md` carries the refusal, the allowlist and
  the gap under "Limitations".

## Status

Accepted — the rulings it encodes precede the draft (task #406, 2026-10-02);
applied 2026-10-03 as revision 3.168 — see the applying commit. Size class: full. Review tier under
`.claude/critic-lenses.md` §0: FULL (a hook on every Bash call is on the
security boundary), held with story S3's round (task **#386**) — round held: `docs/research/2026-10-03-386-critic-round-outcome.md`. An
independent verifier re-derived this text against the rulings and Q-A1 on
2026-10-03 (FAIL on a first pass, then PASS after its findings were fixed).

## Ratification

Owner rulings of 2026-10-02, recorded in English by meaning on task #406:
a hard mechanical check; the exact pin in both directions; the wide gate
with a repair allowlist, reads and edits unaffected, cleared at the next
call; an unstamped build passes with one notice and no setting; one version
for plugin and binary; no `bin/` wrapper; the terminal and git-hook gap
accepted and written down in §11 and the plugin README.
