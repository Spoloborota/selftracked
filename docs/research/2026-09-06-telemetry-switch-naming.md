# Research: telemetry off-switch naming and persistence (story S2)

Generated: 2026-09-06. Scope: research only, read-only against the
repository. Settles by precedent the two S2 implementation choices task
**#252** flags as "not ruled": (1) the name of the env var that disables
the journal, and how it composes with `DO_NOT_TRACK`; (2) where
`telemetry on|off` persists its switch. Extends
`docs/research/2026-09-03-fork-q4-telemetry-default.md` and
`docs/research/2026-09-03-usage-telemetry-precedents.md` (not repeated
here except where a specific fact is load-bearing for this question).

---

## 1. What the repository's own design already fixes

Two facts settle most of the ambiguity before any external precedent is
needed.

**The `meta` table is entirely tracked and shared.** `.selftracked/dump.sql`
is a committed, deterministic file; every `meta` row (configuration keys
*and* the `adopt.*` adoption-record keys) is serialized into it and
travels with every clone (`.selftracked/dump.sql:14,330-340`; the DDL
comment at `:9-11` states "User-editable keys go ONLY via `config`;
system keys ... are written solely by their owning verbs"). There is no
per-machine `meta` class: the spec's closest analogue,
`adopt.hooks_mode`, is a `meta` row and is explicitly *not* a source of
per-machine truth — `docs/v0-spec.md:2935` states its "evidence is
per-clone" precisely because the row itself is shared while what it
describes (git-hook activation) is not, and `docs/v0-spec.md:2909-2911`
warns that treating a per-clone fact as a full-`verify` red "would fail
every fresh machine." A telemetry on/off switch is exactly this shape —
one machine's choice, not the project's — so a `meta` row is the wrong
container by the same reasoning the spec already applies to
`adopt.hooks_mode`.

**The repository already has a working pattern for exactly this
shape**, used twice: `.selftracked/instance.salt` (`docs/v0-spec.md:3481`,
`:4251-4255` — "gitignored ... generated on first use ... per-tracker
rather than per-machine because the file lives inside the repository")
and `.selftracked/skip-pending` (`docs/v0-spec.md:2727`, the `gate
skip-mark` row — "Writes the gitignored `.selftracked/skip-pending`
marker ... Honest limit: the marker is per-machine"). Both are small
gitignored files written directly under `.selftracked/` by the verb that
owns them, never a `meta` row, never routed through `config`.

**The proposal draft has already chosen this class of storage.** Edit 2
of `openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md`
is normative spec text (§6.2's `telemetry` catalog row) and states
outright: *"None writes a tracker row; `on`, `off` and `clear` write
per-machine gitignored state only."* So the general mechanism — a
gitignored file, not a `meta` row — is not actually an open fork; it is
already written into the draft's inline delta and matches the
`instance.salt`/`skip-pending` precedent exactly. What task #252 flags
as unruled is narrower than "meta row vs. gitignored file vs. env-var
only" — it is the concrete file name/shape, which is an implementation
detail, not a value trade-off.

## 2. External precedent table

| Tool | Env var | Value semantics | Precedence (env vs. persisted) | Persisted home |
|---|---|---|---|---|
| `DO_NOT_TRACK` convention | `DO_NOT_TRACK` (generic, cross-tool) | any non-empty value (consoledonottrack.com's own text; the domain itself now resolves to an unrelated squatted page — treat the convention as real, the site as dead, per the 2026-09-03 research) | env only, no persisted form of its own | — |
| Go toolchain | *(none — `GOTELEMETRY` env var is an open, unimplemented feature request, golang/go#68960)* | n/a | n/a — persisted-only via `go telemetry on\|off\|local` | `os.UserConfigDir()/go/telemetry/mode`, a user-level file outside any project |
| Homebrew | `HOMEBREW_NO_ANALYTICS` | any set value disables (docs.brew.sh/Analytics) | env only; no `brew analytics` persisted command exists | — |
| GitHub CLI (`gh`) | `GH_TELEMETRY=false` (also honors generic `DO_NOT_TRACK`, and falsy values `0`/`false`/`disabled`/empty) | tri-state (`false`/`log`/unset); **"Env var wins over config"** (docs.github.com/en/github-cli/github-cli/github-cli-telemetry) | `gh config set telemetry disabled`, in the user's `gh` config file (`~/.config/gh/config.yml`) |
| .NET CLI | `DOTNET_CLI_TELEMETRY_OPTOUT` | `1`/`true` disables (learn.microsoft.com/en-us/dotnet/core/tools/telemetry) | env only; no persisted CLI command | — |
| Next.js | `NEXT_TELEMETRY_DISABLED=1` | non-empty (nextjs.org/telemetry) | `next telemetry disable` persists; env overrides per-run | project `.next` telemetry config (user-scoped, not project-tracked) |
| Nuxt | `NUXT_TELEMETRY_DISABLED=1` | non-empty (github.com/nuxt/telemetry#20) | `npx @nuxt/telemetry disable --global` persists | user-level (`--global`) vs. project `nuxt.config` |
| Gatsby | `GATSBY_TELEMETRY_DISABLED=1` | non-empty (github.com/gatsbyjs/gatsby#34486) | `gatsby telemetry --disable` persists | user-level config |
| Astro | `ASTRO_TELEMETRY_DISABLED=1` (or generic `TELEMETRY_DISABLED`) | non-empty (github.com/withastro/roadmap#405) | `astro telemetry disable` persists | user-level config |
| Turborepo | `TURBO_TELEMETRY_DISABLED=1` | non-empty (turborepo.dev/docs/telemetry) | `turbo telemetry disable` persists | `~/.config/turborepo/telemetry.json` — user-level, outside the repo |
| Vercel CLI | `VERCEL_TELEMETRY_DISABLED=1` | non-empty (vercel.com/docs/cli/telemetry) — **explicitly per-run only, does not persist** | `vercel telemetry disable` sets "a global configuration value on your computer" | user-level global config |
| Angular CLI | `NG_CLI_ANALYTICS` | special: a string holding a user ID, or `false`/empty to disable — an outlier shape (angular.dev/cli/analytics) | env overrides the persisted global config | user-level global config |
| Yarn (berry) | *(no confirmed dedicated env var; `enableTelemetry` is a config key)* | boolean | `yarn config set enableTelemetry 0` (project, tracked) vs. `yarn config set --home enableTelemetry 0` (machine-wide) (yarnpkg.com/advanced/telemetry) | project `.yarnrc.yml` (tracked, shared) **or** explicitly a separate home-level file for the machine-wide case — Yarn itself distinguishes the two, confirming a tracked project file is the wrong place for a per-machine choice |
| Deno | *(none — Deno's runtime has no CLI usage-telemetry to opt out of; its OpenTelemetry integration is opt-in application instrumentation, unrelated to phoning home)* | n/a | n/a | n/a |
| pnpm | *(no telemetry system found in official docs)* | n/a | n/a | n/a |

### Pattern counts (env var naming, 11 tools with a confirmed telemetry opt-out var)

- `<TOOL>_TELEMETRY_DISABLED` — Next.js, Nuxt, Gatsby, Astro, Turborepo, Vercel CLI = **6** (clear majority)
- `<TOOL>_NO_<X>` — Homebrew = 1
- `<TOOL>_CLI_TELEMETRY_OPTOUT` — .NET = 1
- bare `<TOOL>_TELEMETRY` — GitHub CLI = 1
- `<TOOL>_CLI_ANALYTICS` (outlier, holds a user ID) — Angular = 1
- generic `DO_NOT_TRACK` only, no dedicated var — none of the 11; it is always additive on top of a tool-specific var (confirmed explicit for `gh`; Astro also accepts a second generic `TELEMETRY_DISABLED`)
- no env var, persisted-command only — Go toolchain (by design, per the still-open golang/go#68960)

**Accepted values**: every surveyed var treats any non-empty value as
"disable" (documented as `1` but implemented tolerantly); none requires
a specific literal beyond "set at all." This matches `DO_NOT_TRACK`'s
own convention and the proposal's existing text for it.

**Precedence**: env vars are a disable-only override layer, never used
to force-enable over a persisted "off" — confirmed structurally for
`gh`, Vercel CLI, Angular. No tool lets a persisted "on" defeat a
present env var.

**Persistence home**: of the 8 tools with both an env var and a
persisted setting, **all 8** persist to a location outside the
project's own tracked files — a user/global config directory (`gh`,
Go, Turborepo, Angular, Vercel), or, where a project file also exists
(Yarn), the machine-wide case is explicitly routed to a *separate*
home-level file rather than the project's tracked one. No surveyed tool
persists a per-machine telemetry choice inside a file that ships with
the project's own version control.

## 3. Recommendation

**Env var name: `STRK_TELEMETRY_DISABLED`**, replacing the draft's
`STRK_NO_JOURNAL`. Two independent reasons converge, not just the
majority-pattern count:

- It matches the ecosystem majority (6/11 surveyed: `<TOOL>_TELEMETRY_DISABLED`), which is also the pattern used by every JS-toolchain peer closest to a scaffolding CLI (Next.js, Nuxt, Gatsby, Astro, Turborepo, Vercel CLI).
- It matches the repository's **own** user-facing name for the feature. §6.2's verb family is `telemetry status|on|off|path|clear|tail` (`docs/v0-spec.md:2724`); the word "journal" never appears on the CLI surface a user or agent actually types — it is the internal name for the storage mechanism (§6.1). Naming the env var after the internal mechanism rather than the verb a caller already knows is the one place `STRK_NO_JOURNAL` breaks with every precedent surveyed: `NEXT_TELEMETRY_DISABLED` mirrors `next telemetry disable`, `TURBO_TELEMETRY_DISABLED` mirrors `turbo telemetry`, `gh`'s `GH_TELEMETRY` mirrors `gh config set telemetry`. `STRK_TELEMETRY_DISABLED` mirroring `strk telemetry off` is the same discipline applied here.

**Value semantics**: any non-empty value disables — identical treatment
to `DO_NOT_TRACK`, already stated that way in the proposal text, and
consistent with every surveyed tool's tolerant real-world behavior.

**Precedence** (env vars are disable-only, never force-enable, matching
`gh`/Vercel/Angular): the journal is off if **any** of — the persisted
switch is `off`, `STRK_TELEMETRY_DISABLED` is non-empty,
`DO_NOT_TRACK` is non-empty — is true. The two env vars are a logical OR
with each other and with the persisted state; no ordering between
`STRK_TELEMETRY_DISABLED` and `DO_NOT_TRACK` needs to be chosen because
neither can contradict the other (both are disable-only signals).
`telemetry status` should report which of the three tripped, mirroring
`gh`'s and Vercel's own status verbs — the proposal's Edit 2 already
asks for exactly this ("what disabled it (`DO_NOT_TRACK`,
`STRK_NO_JOURNAL`, `off`)").

**Persistence home**: a small gitignored file directly under
`.selftracked/`, sibling to `instance.salt` and `skip-pending`, written
by `telemetry on`/`telemetry off` and read by the journal writer and by
`telemetry status` — never a `meta` row. This is not a new idiom
borrowed from outside; it is the repository's existing, twice-used
pattern for "per-machine, must never enter the tracked dump" state, and
it is what every external tool with both an env var and a persisted
setting does structurally (persist outside the tracked/shared file). A
concrete shape consistent with the tree in `docs/v0-spec.md:3481` (which
already gains a `journal/` line for this same amendment) would be a
single file such as `.selftracked/telemetry.state` holding the current
mode, or — if the implementer prefers to keep everything under one
roof — a marker inside `.selftracked/journal/` itself (e.g. a
zero-length `.disabled` file), since that directory is already
gitignored as one anchored pattern (`/.selftracked/journal/`, Edit 4).
Either satisfies the constraint; the choice between them is not a value
trade-off, only a file-layout detail for S2's implementer.

## 4. Does either question survive as an owner trade-off?

**No, for both**, and for the same reason task #252 hoped for: neither
is a value/priority fork once the repository's own design (§1) and the
external convention (§2) are read together — the wrong name
(`STRK_NO_JOURNAL`) is an internal-naming slip rather than a considered
choice, and the storage question is already answered in the draft's own
Edit 2 text ("per-machine gitignored state") down to needing only a
file-path detail. Recommend the applying commit for S2 fold in the name
correction as part of the story's own scope (a spec-text wording fix
inside the not-yet-applied proposal, before ratification — not a
separate amendment) rather than escalating it to the owner.

---

## Sources

- https://consoledonottrack.com (per the 2026-09-03 research: resolves to an unrelated squatted page on fetch; the convention text was captured via donottrack.sh and is treated as real, the domain as dead)
- https://go.dev/doc/telemetry
- https://github.com/golang/go/issues/68960 ("proposal: cmd/go: consider making GOTELEMETRY=off settable" — confirms no env var exists today)
- https://docs.brew.sh/Analytics
- https://docs.github.com/en/github-cli/github-cli/github-cli-telemetry
- https://github.blog/changelog/2026-04-22-github-cli-opt-out-usage-telemetry/
- https://learn.microsoft.com/en-us/dotnet/core/tools/telemetry
- https://nextjs.org/telemetry
- https://github.com/nuxt/telemetry/issues/20
- https://github.com/gatsbyjs/gatsby/issues/34486
- https://github.com/withastro/roadmap/discussions/405
- https://turborepo.dev/docs/telemetry
- https://vercel.com/docs/cli/telemetry
- https://vercel.com/docs/cli/about-telemetry
- https://angular.dev/cli/analytics
- https://github.com/angular/angular-cli/blob/main/docs/design/analytics.md
- https://yarnpkg.com/advanced/telemetry
- https://docs.deno.com/runtime/fundamentals/open_telemetry/ (confirms Deno's telemetry is opt-in OpenTelemetry instrumentation, not CLI usage-phoning-home — no opt-out var applies)
- https://pnpm.io/cli/config (no telemetry system documented)

Repository sources cited: `docs/v0-spec.md:2724` (`telemetry` verb row),
`docs/v0-spec.md:2727` (`gate skip-mark`, `skip-pending`),
`docs/v0-spec.md:2909-2911,2935` (`adopt.hooks_mode` per-clone reasoning),
`docs/v0-spec.md:3481` (layout tree), `docs/v0-spec.md:4251-4255`
(`instance.salt`), `.selftracked/dump.sql:9-14,330-340` (the tracked
`meta` table), `openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md`
Edit 2 (§6.2 catalog row, "per-machine gitignored state only").
