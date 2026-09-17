# #342 — where does S8's hook opt-in switch live?

Dated 2026-09-17. Read-only research; no tracker write verbs, no `sqlite3`, no
repository edits. Repository read at the `main` HEAD current when this
research ran (`f51ca69`).

## 0. The question

Story S8 ships two Claude Code hooks — a PreToolUse rewrite that injects a
hidden correlation flag into a simple `strk` call, and a PermissionRequest
observer that counts rewritten calls reaching a prompt or a deny. Both must
default OFF. Owner ruling **#339** approved "a per-machine opt-in"
(`strk show 339`). The approved mechanism design
(`docs/research/2026-09-17-s8-injection-mechanism.md:226-238`, `:261-303`) is
a gitignored marker file inside `.selftracked/journal/`, modelled on the
existing `telemetry off` switch — which is per-repository, not per-machine. An
earlier review flags the
mismatch and recommends plugin `userConfig` instead, but that mechanism
cannot exist before the plugin ships, and S8 is scheduled before the plugin
epic (`strk epic show plugin-implementation`; `strk epic show telemetry`
priority note). Task **#342** asks where the switch should actually live.

## 1. Facts

### 1.1 What the tracker already has

- `internal/telemetry/switches.go:30-45` (`Disabled()`): three OR'd checks,
  in report order — `os.Getenv(envDoNotTrack)`, `os.Getenv(envNoJournal)`,
  then `markerPresent()` (an `os.Stat` on a file). All three are read with no
  repository-external I/O beyond the process's own working tree; the two env
  checks are pure `os.Getenv`.
- `markerPath()` (`switches.go:47-51`) resolves inside `Dir()` =
  `.selftracked/journal/` (`internal/telemetry/storage.go:107`), itself
  resolved "against the process's working directory" (`docs/v0-spec.md`, the
  `.selftracked/` resolution passage) — i.e. inside the repository checkout,
  per clone.
- `docs/v0-spec.md:2822` ("Off switches"): `DO_NOT_TRACK` (any non-empty
  value), `STRK_NO_JOURNAL`, and `telemetry off`. This is the only switch
  precedent the spec documents, and two of its three members are plain
  process environment variables with no file I/O and no repository
  dependency at all.
- `docs/v0-spec.md:2964` (`config` verb): a **tracked**, per-repository,
  schema-versioned, closed vocabulary — every value lands in `dump.sql` and
  is shared with every clone. Explicitly unsuitable for an opt-in switch
  (an earlier review reached the same conclusion).
- No file outside a repository checkout is read or written by `strk` today.
  The only `HOME`-adjacent reference in the tree is a negative test fixture,
  `internal/cli/testdata/identity-leak.txtar:4` (`env HOME=/tmp/sentinel-home-xyzzy`),
  which exists to prove the binary does **not** leak a home-directory path —
  i.e. reading/writing outside the repo is not just absent, it is a tested
  invariant in the opposite direction.
- `internal/telemetry/detect.go:42-49`'s closed allowlist governs which env
  **values get journaled**, not which env vars may be read for control flow.
  `DO_NOT_TRACK`/`STRK_NO_JOURNAL` are read by `Disabled()` without being
  members of that allowlist, because their *presence*, not their value, is
  consulted. A new control-only env var needs no allowlist change.

### 1.2 The already-ratified S8 mechanism design

`docs/research/2026-09-17-s8-injection-mechanism.md` §5 item 4 (lines
226-238) and §6 (261-303): the opt-in is "a state the hook subverb reads: per
-machine and gitignored, like the persisted `telemetry off`" — i.e. a second
marker beside the existing one, inside `.selftracked/journal/`. `telemetry
status` gains `correlation: on|off` plus a permission-request counter, both
sourced from "a small per-machine file beside the journal" (`:301-303`). This
is per-repository-per-machine by construction, which is the mismatch #342
exists to resolve.

### 1.3 What Claude Code documents (fetched 2026-09-17)

- **No per-hook disable.** `/hooks`, "Disabling Hooks": "There is no way to
  disable an individual hook while keeping it in the configuration." Only
  `disableAllHooks` (all hooks, all sources) or `claude plugin disable`
  (whole plugin) exist as native levers.
- **`if:` conditions filter *when* an already-firing hook runs** by
  permission-rule syntax against the tool call, not by an arbitrary boolean —
  confirmed already in the injection-mechanism doc and re-confirmed by an
  earlier review; cannot express "is this feature on".
- **Plugin `userConfig`** (`/plugins-reference`, "User configuration"):
  boolean/string/number/directory/file fields declared in `plugin.json`.
  - Storage: "Non-sensitive values are stored under the `pluginConfigs` key
    in your user `settings.json` as `pluginConfigs[<plugin-id>].options`."
    Genuinely per-machine, per-user.
  - Project-scope exclusion, quoted verbatim: "Entries in a project's
    `.claude/settings.json` or `.claude/settings.local.json` are ignored.
    Both files live in the workspace, so a cloned repository could supply
    values there, and those values would flow into plugin hook commands...
    Before v2.1.207, these entries were read. The restriction is specific to
    `pluginConfigs`."
  - Exposure: "All values are exported to hook processes as
    `CLAUDE_PLUGIN_OPTION_<KEY>` environment variables"; shell-form hook
    commands "reject `${user_config.*}`" and must read the env var instead.
  - `/config` panel editing: "The rows require Claude Code v2.1.269 or
    later."
  - **Not verified as verbatim-page text**: a paraphrase surfaced in one
    fetch claiming userConfig "require[s] the plugin to be installed... They
    do not work when manually added to a scaffolded or hand-edited
    settings.json." A second, targeted fetch of the same page found **no
    such sentence verbatim** — this is a reasonable inference from the
    mechanism (a `pluginConfigs[<plugin-id>]` key needs a `<plugin-id>`,
    which only exists once a plugin is registered), not a quoted fact. Flag
    it as inferred, not documented, when citing it in an amendment.
- **`env` settings key** (`/settings-reference`, "Memory and context"
  section per the fetch, cross-linked from `/env-vars#in-settings-files`):
  "Set environment variables for every session and its subprocesses." This
  is the general mechanism `DO_NOT_TRACK`/`STRK_NO_JOURNAL` already rely on
  when a user chooses to export them via Claude Code's own settings file
  instead of a shell profile — it is not plugin-specific and carries no
  version floor of its own.
- **Workspace trust and `env`** (`/settings`, "A committed key doesn't reach
  teammates"), quoted verbatim: "**The key waits for trust.**
  `permissions.allow` rules, `permissions.additionalDirectories`,
  `extraKnownMarketplaces`, and most `env` values apply only after each
  teammate trusts the folder... Until then they still see prompts and don't
  get plugins from a marketplace the file declares." This is scoped to a
  **shared project file** (`.claude/settings.json`, committed, part of every
  clone). A **user-level** `~/.claude/settings.json` `env` entry is not a
  project file and is not gated by any per-repository trust decision — it
  is already in effect for every repository the user opens, trusted or not.
  A `.claude/settings.local.json` entry (personal, gitignored, not part of
  a clone) is a separate case the settings page treats as exempt from the
  trust wait for allow rules specifically (`/settings`, "Its allow rules
  don't wait for trust while the file stays untracked" — stated for allow
  rules; not re-verified for `env` specifically, so not relied on here).
- **Precedent for "the binary reads state outside the repo it runs in":**
  none, other than the existing env-var off-switches themselves (§1.1). No
  spec passage or code path reads a file under `$HOME` or an XDG config
  directory; §14's leak test actively guards against ever doing so for a
  *path value*. Reading `os.Getenv` carries no such risk since no path is
  read or recorded.

## 2. Options, worked out

| # | Option | Per-machine? | Works pre-plugin? | `strk telemetry status` reads it authoritatively? | Cloned repo can flip it unasked? | New surface | Version floor |
|---|---|---|---|---|---|---|---|
| A | Gitignored marker in `.selftracked/journal/`, `strk telemetry correlation on/off` verb (ratified #339 design) | **No** — per repository checkout | Yes | Yes — `os.Stat`, existing pattern | No (gitignored; each clone starts off) | None — reuses `switches.go`'s exact shape | None |
| B | Plugin `userConfig` only, `CLAUDE_PLUGIN_OPTION_<KEY>` | Yes | **No** — `pluginConfigs` keys only exist once the plugin is installed (inferred, §1.3) | No — would need to read `~/.claude/settings.json`'s `pluginConfigs` directly (new, fragile, never done) or infer from "hook seen" (approximate) | No — project scope for `pluginConfigs` is explicitly ignored (quoted, §1.3) | A whole plugin manifest + enable-time prompt + `/config` UI dependency | Claude Code ≥ 2.1.269 for `/config` editing; plugin mechanism itself |
| C | Hybrid: read `CLAUDE_PLUGIN_OPTION_<KEY>` when present, else the marker | Yes once the plugin exists, no before | Yes (falls back to A pre-plugin) | Yes pre-plugin (marker); approximate post-plugin unless it also falls back to A's marker as ground truth | No | Two switch mechanisms to keep in sync, one hook subverb branching on which fired | Inherits B's floor for the plugin half |
| D | Plain per-machine env var (e.g. `STRK_CORRELATION`), read by `os.Getenv`, set via shell profile or the `env` key of `~/.claude/settings.json` | **Yes**, literally — user-scope, not tied to any repository or clone | **Yes** — no dependency on plugins, hooks.json, or any Claude-Code-specific config surface; works identically on the scaffolded route and the plugin route | **Yes**, trivially — `os.Getenv`, the exact existing `Disabled()` shape | No — a shared/committed project `env` entry is trust-gated (quoted, §1.3); a user-level entry isn't part of any clone at all | **None** — reuses the exact env-var off-switch pattern already shipped (`DO_NOT_TRACK`, `STRK_NO_JOURNAL`) | None |
| E | A user-level file outside any repo (e.g. `~/.config/strk/`) | Yes | Yes | Yes, but needs new path-resolution code | No | New: XDG/platform dir handling, new file format, new "where state lives" doc surface, first-ever precedent for the binary touching a path outside the working tree | None, but new code entirely |

### D's one real cost versus A

D cannot be turned on by a `strk telemetry correlation on` verb the way A's
marker can — `strk` has no sanctioned way to write into Claude Code's own
`~/.claude/settings.json`, and inventing one would be new, fragile,
concurrent-write-prone surface writing into a file the binary does not own.
D is therefore **recipe-only** (documented, hand-set), where A is
**verb-toggleable**. This is not a difference research resolves: it is a
genuine, small UX/consistency cost of D against the existing `telemetry
on/off` verb pattern.

That cost disappears if D is added **alongside** A rather than instead of
it: extend the same `Disabled()`-shaped function with one more OR'd check —
`os.Getenv("STRK_CORRELATION")` (or a name in that family) before the
marker check. This:
- keeps `strk telemetry correlation on/off` exactly as already designed and
  ratified, for the common per-repository case;
- adds a literally per-machine escape hatch for a user who wants one setting
  to cover every repository, satisfying #339's wording without contradicting
  it;
- needs no plugin, no version floor, no new file I/O, and no reopening of
  the injection mechanism itself (§2 of the injection doc, the (D)
  argument-injection choice, is untouched — this is only about the switch
  that gates it).

## 3. What's factually forced out

- **B (plugin `userConfig` alone) is forced out.** It cannot gate the hook
  before the plugin exists, and S8 is scheduled before the plugin epic
  (`strk epic show plugin-implementation`: ordered after `telemetry`). An
  earlier review reached the same finding, and it stands.
- **E is dominated by D.** Both are genuinely per-machine, but E requires
  inventing a new file location, a new format, and a new class of
  "state outside the repo" the binary has never had — while D reuses a
  mechanism (env-var switches) already shipped, tested and documented in
  this exact codebase, with zero new I/O.
- **C, as originally framed (plugin userConfig with a marker fallback), is
  dominated by "A + D" (§2's hybrid).** Both give a working answer before
  and after the plugin ships. C's post-plugin half still needs a version
  floor (2.1.269 for `/config` editing) and cannot be read back
  authoritatively by `strk telemetry status` without new out-of-repo file
  reading; the hybrid needs neither.

## 4. Recommendation

**Extend the ratified #339/S8 design (A) with one additional OR'd check: a
plain per-machine environment variable, read exactly like `DO_NOT_TRACK` and
`STRK_NO_JOURNAL` are read today.** Concretely, the same `Disabled()`-style
function the correlation subverb already needs gains a third check ahead of
the marker: an env var (name TBD in the amendment, in the `STRK_` family)
that a user may set via a shell profile or the `env` key of their own
`~/.claude/settings.json` — never the project's shared or local settings
file, so nothing about it depends on workspace trust.

This is not a rewrite of #339's approved mechanism — it is a superset: every
existing part of the ratified design (the marker file, the
`strk telemetry correlation on/off` verbs, `telemetry status` reporting)
stays exactly as designed. The only addition is one more `os.Getenv` check,
which:
- satisfies "per-machine" the way the owner's own wording states it, closing
  the gap the earlier review raised;
- works identically before and after the plugin ships, so it does not wait
  on epic `plugin-implementation` / story S3 (#257) the way `userConfig`
  does;
- adds no new file I/O, no new directory, no version floor, and no new
  precedent — env-var switches are already this codebase's one documented
  switch mechanism (`docs/v0-spec.md:2822`);
- is read authoritatively by `strk telemetry status` with the same call
  shape `Disabled()` already uses.

Plugin `userConfig` remains worth adding **later, additively**, once story S3
lands the plugin — at that point the hook subverb can also honor
`CLAUDE_PLUGIN_OPTION_CORRELATION` for users who install via the plugin and
prefer its enable-time prompt and `/config` UI. Nothing in the hybrid above
forecloses that; it would be a fourth OR'd check added when the plugin
exists, not a redesign.

## 5. Does a genuine trade-off reach the owner?

**No — it dissolves.** The only place research found a real, unresolved cost
was D-alone (env var) versus A-alone (marker): D is genuinely per-machine but
recipe-only (no `on`/`off` verb can set it, since `strk` cannot sanely write
into Claude Code's own settings file); A is verb-toggleable but only
per-repository. Combining them (§4) removes that trade-off entirely rather
than forcing a choice: the verb-toggleable per-repository marker keeps
working exactly as ratified, and the env var is purely additive for the
literally-per-machine case. Nothing about the injection mechanism itself
(§2 of the injection-mechanism doc, already OPEN→ruled by #339) is reopened.
The one thing that should still go to the owner is not a value trade-off but
a plain amendment-drafting notice: the S8 amendment now names two switch
sources (marker + env var) instead of one, which is normal spec work, not a
decision fork.

## 6. Adjudication

The recommendation (§4) is taken: the marker plus one per-machine
environment variable, OR'd, gating both S8 hooks (the correlation rewrite
and the PermissionRequest observer) through one switch. The fork of task
#342 dissolves; #339's "per-machine opt-in" is met by the variable, and
the ratified marker stays. Three consequences the S8 amendment states:

1. **The variable is visible only where it was set.** A value set through
   the `env` key of the user's Claude Code settings reaches the session and
   its subprocesses (§1.3), so hooks and a `strk` run from the Bash tool
   see it, while `strk telemetry status` typed in a terminal outside Claude
   Code does not. `status` therefore names the source it found
   (`correlation: on (env)` or `on (marker)`) and states that an
   environment source is read from its own process only.
2. **A project settings file can also set it, after workspace trust.**
   The settings page gates "most `env` values" of a shared project file on
   the trust dialog (§1.3); once trusted, a cloned repository's file can
   turn correlation on. Turning it on records only digests locally and can
   cost a prompt on an exact allow rule (injection mechanism §6, E1), so
   this is a stated caveat in the opt-in recipe (the workspace-trust
   caveat of #339), not a refusal.
3. **Off wins, per repository, only through the existing switches.** With
   the variable on, a repository is silenced by `telemetry off` or
   `STRK_NO_JOURNAL`, which already silence the hook subverb (options §2a).
   No per-repository "correlation off" override is added in v0.

Plugin `userConfig` is left as a later, additive source once the plugin
exists; the S8 amendment names it as deferred, not as a rider.

## Architectural risks noticed outside this scope

- `docs/v0-spec.md:2964`'s `config` verb documentation is one very long
  single line mixing plain config keys and `adopt.*` keys with no visual
  separation in the source text — cosmetic, low cost.
- The S8 research corpus (`docs/research/2026-09-17-s8-*.md`, three
  documents) and this task's own approved design cite the Claude Code hooks
  and permissions pages repeatedly but never the plain `env` settings key or
  its trust-gating rule, despite that rule directly bearing on whether a
  cloned repository can silently flip a hook switch — worth a standing
  habit of checking `/settings` and `/settings-reference`, not just
  `/hooks` and `/permissions`, whenever a future hook-switch question comes
  up (the same gap once hid `userConfig`).
- `internal/telemetry/switches.go`'s `Disabled()` will grow a third,
  feature-specific reason (`correlation off`) alongside the two
  journal-wide reasons (`DO_NOT_TRACK`, `STRK_NO_JOURNAL`); if a fourth
  switchable hook feature arrives later (S8's own observer half already
  shares this one), the function needs a per-feature parameter rather than
  hard-coded checks, or it grows one bespoke branch per feature by hand —
  worth naming in the S8 amendment itself, not a separate task; cost is one
  function-signature decision, not a redesign.
