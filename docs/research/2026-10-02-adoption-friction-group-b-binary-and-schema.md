# Adoption friction, group B: the binary and schema lifecycle

Date (UTC): 2026-10-02, experiments run 23:46-23:55Z. Status: read-only research on task #411's group B
(findings 3 and 7 of `docs/research/2026-10-02-adoption-friction-review.md`). Every write was made in scratch
repositories under `$TMPDIR` with two binaries: `strk-new`, a copy of this repository's `bin/strk` (schema 3),
and `strk-old`, built with `go build ./cmd/strk` from `git archive eb04e9a^` (schema 2; `eb04e9a` is the
commit that moved the tracker to v3). Both print `strk 0.0.0-dev`. Code citations are as of commit `16ba68e`.

**Answer.** Both findings are real, and neither is downgraded. Finding 3 is confirmed and is worse than
reported. The session-start migration is invisible: the generated SessionStart command discards its
notice. The migrated dump rides the upgrader's next commit, even a commit of unrelated code. A teammate on
the older binary then gets four misleading messages, including one that says the pre-commit refusal is
"not bypassable" when `STRK_SKIP=1` does bypass it. Severity stays **high**. Finding 7 is confirmed with
corrections. Its cited idle-agent issue was closed as not reproducible. Auto-update is off by default. A red
gate starts at the next launch, not in the middle of a session. Its severity rises from medium to **high**,
because the repair (installing the new binary) is what triggers finding 3 on every release that bumps the
schema. Recommended: two message and header fixes that must ship in the first release (#226), because only
binaries already in the field can print them; an amendment that makes a schema bump an explicit act;
and five text and design changes to #406/#409 that stay inside the exact-pin ruling.

## Finding 3: a per-machine binary migrates every repository's schema

**Verdict:** confirmed with correction (aggravated). **Severity:** high, not downgraded.

**Reproduction.** Scratch repository `alice`: `strk-old init`, the fixture `test/migration/testdata/v2/old.sql`
copied in as `.selftracked/dump.sql`, `strk-old load --force`, `core.hooksPath` activated, committed. `carol`
and `bob` are clones, each loaded with `strk-old`. The SessionStart command was taken verbatim from the
generated `.claude/settings.json`.
- Upgrader, existing database (`carol`, `strk-new` on PATH, unmodified hook, stdout and stderr captured):
  the hook prints only the normal three-line digest, `rc=0`. Afterwards `git status --porcelain` shows
  ` M .selftracked/dump.sql`, and its header is `schema_version=3`. With `2>/dev/null` removed, the same run
  prints `strk: schema migrated v2→v3`. A read verb did it, and the hook threw the only notice away.
- Upgrader, fresh clone (`dave`, no database): the hook's fallback runs `strk load` and then `strk prime`.
  It prints `strk: schema v3 re-dump completed (migration-crash residue healed)`, and the dump becomes v3.
  No crash happened, so this notice is mislabelled.
- The upgrader's next commit adds `main.go`, and the pre-commit stages the migrated dump with it:
  `.selftracked/dump.sql | 51 +++…--- main.go | 1 +`. The commit message mentions no schema change.
- Teammate on the old binary (`bob`, after `git pull`): `verify --fast`, `show 1`, `load` and `dump` all exit
  2 with `{"error":{"code":"needs-newer-binary","message":"the tracked dump is schema_version=3 but this
  binary compiles v2 — upgrade strk (§8.6 forward-only)"}}`. `prime` and the SessionStart hook exit 0, but
  they first print a `dump_divergence: stop and reconcile…` block. That block's two recoveries (`strk load
  --force`, `strk dump`) are both refused by this binary. Only after it comes `dump_requires_newer_binary:
  upgrade strk`, with no version named.
- Teammate commits unrelated code: `strk: verify did not complete (rc=2 — interrupted or environment failure)
  — re-run; not bypassable as RED`, exit 1, commit refused. The upgrade hint appears only inside the JSON line
  above it. `STRK_SKIP=1 git commit` then succeeds (`WARNING could not record skip marker`), and the
  post-commit wrongly blames "a bypassed pre-commit (git commit -n)".

**What decides it today.**
- Every verb runs the gate, read verbs included: `docs/v0-spec.md:3827`. A read verb escalates and migrates,
  "so the first post-upgrade `prime` (SessionStart) migrates": `:3845-3848`. "Automatic, no user-facing
  `migrate` command": `:3874-3875`. Forward-only "hard exit-2 refusal": `:3899-3902`. `prime` reports the
  newer dump non-fatally: `:3906-3911`. Decision row D12: `:5142`.
- Rationale: `docs/research/2026-07-18-db-migrations.md:422-427` rejects a separate end-user `migrate` command
  ("beads demonstrates…"; "jj sets the UX precedent (automatic, with a printed notice)").
- The read-verb re-dump (branch-5 heal) is "an owner-ratified deviation":
  `openspec/changes/migration-gate-edge-cases-are-stated/proposal.md:3,10` (ratified 2026-08-09, task #100).
- Code: migrate arm `internal/migrate/gate.go:140-141`; re-dump `:221-228`; heal `:131-138`; notice text
  `internal/migrate/cligate.go:41-46`. The text `prime` never prints the `migrated` field
  (`internal/verb/prime.go:61`; the text renderer at `:715-725` has no such line). Divergence is printed
  before the upgrade line: `prime.go:717-725`.
- The notice is hidden: `strk prime 2>/dev/null` in `internal/scaffold/templates/claude_settings.json:13`,
  and the same in the plugin's planned hook, `openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:408`.
- The misleading teammate text and the bypass order: `internal/scaffold/templates/hooks/pre-commit:6,15`.

The precedent does not transfer. jj upgrades a store that is local to the clone; here the migrated artifact is
the committed, shared dump. Terraform draws exactly this line: a plan (a read) that updated state "would be a
surprise to me and I'd consider it a bug", while apply (a write) may (hashicorp/terraform#24271). Shared
version requirements are declared in committed configuration (`required_version`: "Use Terraform version
constraints in a collaborative environment to ensure that everyone is using a specific Terraform version").
Prisma: "migrations arrive through your repository, already reviewed and merged".

**Options.**
- **3A, accept with a documented sentence.** README: "Upgrading strk migrates the tracker of every repository
  you open, at its next session start. The change lands in your next commit, and from then on every teammate
  needs the same strk to commit. Upgrade as a team, and commit the migrated dump on its own." Effort: text.
  Residual: everything above. Verdict: accept. This is too weak on its own.
- **3B, honest messages plus a version in the header (fix, must land before #226).** (i) The SessionStart
  text `prime` prints a `migrated vK→vN` line when the JSON field is set (spec §11.1 text). (ii) The fresh-clone
  heal says "migrated", not "crash residue", when no crash marker exists. (iii) When
  `dump_requires_newer_binary` is set, `prime` prints the upgrade line first and suppresses the divergence
  recoveries. (iv) The pre-commit branches on `needs-newer-binary` and names the upgrade instead of
  "interrupted… not bypassable". (v) The dump header carries a per-schema constant, the first release that
  compiles the schema (it changes only with the schema, so it adds no churn), and the refusal names that
  release. Effort: about 60-100 lines of Go and sh, goldens, and a small §8.6/§11.1 amendment. Residual: the
  team coupling stays, now explained. Timing: (iii)-(v) help only binaries that already contain them, so
  they must be in v0.1.0.
- **3C, a schema bump is an explicit act (fix, amendment superseding D12's "automatic" clause and the
  ratified read-verb heal).** When the database or dump is older than the binary, every verb (and `load`'s
  rebuild arm) refuses with exit 2. The refusal names one command, for example `strk schema upgrade`, and its
  team consequence. That command migrates, re-dumps and prints "commit this alone; teammates need strk ≥ X".
  Variant 3C': consent is a committed `config` row naming the schema the repository allows (Terraform's
  model), so the upgrade is a reviewable commit. This answers the research's beads objection on its own terms:
  fossil's manual rebuild "works only because forgetting it fails loudly and loses nothing durable"
  (db-migrations.md:423-425), and 3C fails loudly. A "held" mode that keeps reading the old schema is not
  offered, because the binary carries no old serializer (spec `:3870-3872`). Effort: medium. A full-tier
  amendment, about 150-250 lines, new corpus cases and SessionStart fallback changes. Residual: forward-only
  coupling remains, but it is consented, separate and visible. Under the exact pin (finding 7) the upgrader
  must still run the command before using strk at all, so it is a deliberate speed bump, not an opt-out.

**Recommendation.** 3B now, as a release blocker for #226. 3C (or 3C') as an amendment for the owner,
because it supersedes D12 and a ratified clause. The 3A sentence in the README whichever is chosen. Not
recommended: deferring the re-dump to write verbs. The pre-commit runs `strk dump` on every commit, so the
migrated dump would still ride the next commit.

## Finding 7: on release day the wide exact-pin gate stops all agent work

**Verdict:** confirmed with corrections. **Severity:** high, raised from medium (see the coupling below).

**Documented harness behaviour** (raw markdown of https://code.claude.com/docs/en/hooks):
- "Exit 2 means a blocking error. On events that can block, exit 2 blocks whether or not you print JSON"
  (hooks.md:798). "The blocking message is the reason from your JSON's blocking decision when it makes one,
  and your stderr text otherwise. … `PreToolUse` blocks the tool call" (:800, table :854). For the JSON deny,
  `permissionDecisionReason` is "For `"deny"`, shown to Claude" (:1798). The page does not say in so many
  words that the model continues its turn after a block.
- "All matching hooks run in parallel" (:412). For SessionStart, exit-2 stderr is a transcript notice and
  "Claude doesn't see it" (:888). The design's "print on stdout, exit 0" is therefore required.
- Issue anthropics/claude-code#24327, "PreToolUse hook exit code 2 causes Claude to stop…". Reported as
  **intermittent**. It was **closed 2026-02-22 by its reporter**, who "could **not** reproduce" the stop in
  controlled runs. The cause was put down to session-budget timing, and finally to "a race condition that
  happens sometimes when PARALLEL hooks fire". The workaround was one dispatcher per matcher.
- Update mechanics (https://code.claude.com/docs/en/plugins/loading, /plugins/install,
  /plugins/host-marketplace): auto-update is "Off by default" for third-party marketplaces. When it is on, it
  runs after "a random delay of up to ten minutes". "The running session keeps the versions it loaded", and
  "the new versions load on your next launch". "One marketplace serves one version of each plugin at a time",
  and `known_marketplaces.json` is "one … per user".

**Blast radius under the ruling.** #406 ruling (1): "the PreToolUse hook refuses every Bash call except the
repair allowlist (go install at the pinned tag, the archive steps, strk --version, claude plugin update);
reads and edits keep working; the gate clears at the next call". The plugin version is one per user and the
binary one per machine, so at the next launch after an update **every tracked repository on the machine** with
the plugin enabled goes red at once (untracked ones stay silent, by design). In this repository's own 55
main Claude Code sessions with any Bash call, the median session made 111 Bash calls, and a median 14%
of them named `strk`. 11 of the 55 never called `strk`. The wide gate stops all of those sessions too; a
narrow one would not have touched them. The repair (`go install …@vX`) installs a binary that, on a release
that bumps the schema, silently migrates each repository at its next `strk` call (finding 3). The commit then
gates every teammate. That coupling is why the severity is raised.

**What decides it today.** The design is not built yet. Gate design: `docs/research/2026-10-02-plugin-pitfalls-adjudicated-a.md:53-63`
(Q-A1), items 1-3 at `:32-34`, and item 2's refusal says "or enable auto-update" (`:33`). The channel is
`stable`, fast-forwarded at release: `-b.md:68-76`. The ruled README update order is "claude plugin update
selftracked@selftracked, then /reload-plugins, then the binary of the new version" (`strk show 409`). The gate
is inert until #226 stamps versions (`strk show 406`, last sentence). No `self-update` appears anywhere
under `docs/` or `openspec/` (grep, zero hits). Edit 7 requires "a channel with its own provenance"
(`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:376-378`).

**Options** (inside ruling 2 unless stated).
- **7A, the SessionStart refusal leads with the repair** (already Q-A1 step 6). It adds the exact one-line
  install for the pinned version and "your next Bash call works once this is done". Effort: inside #406.
  Residual: the user must still act. Verdict: fix.
- **7B, a refusal written for the agent.** The stderr text states that this is an automated version gate and
  not a user denial, gives the allowlisted command verbatim, and says to retry the blocked command after it.
  The agent can then repair the gate in its own session; the permission prompt is the user's consent to the
  install. Effort: text. Residual: Go or the archive steps, and the network, are needed. Verdict: fix.
- **7C, one PreToolUse dispatcher.** Run the gate and the §11.4 correlation members as one hook command per
  Bash matcher, not as parallel members. This removes the race #24327 ended on. Effort: small, in #406/#408.
  Verdict: fix.
- **7D, no auto-update, and a one-line terminal update.** Under one version per release (ruling 3),
  auto-update delivers only releases, and each one turns red until the binary follows. Drop "or enable
  auto-update" from item 2's text. The README update becomes one terminal line, `go install …@vX.Y.Z &&
  claude plugin update selftracked@selftracked`, then a new session, so no in-session red window opens. The
  release runbook fast-forwards `stable` only after the release archives are published. Effort: text in #409
  and #226. **It changes the ruled README order**, so it goes to the owner. Verdict: fix.
- **7E, a grace list for `git` or read-only commands.** It contradicts "refuses every Bash call except the
  repair allowlist". Rejected under the ruling.
- **7F, a `strk self-update` verb.** It is not ruled out anywhere, but it adds a network and code-execution
  path (the finding 11 class), and it would have to re-implement checksum and attestation checks to meet
  Edit 7. Effort: large. Not for v0.1.0.
- **Accept sentence** (README "Updating"): "A new release blocks every Bash command in every tracked
  repository on this machine until strk is updated to the same version; update both in one step from your
  terminal, then start a new session."

**Recommendation.** 7A, 7B and 7C inside #406. 7D to the owner as a change to #409's ruled order. The accept
sentence in either case. 3B and 3C close the chain into finding 3.

## Not checked

- No live `claude` session: whether the model continues after the gate's exit 2, whether it runs an
  allowlisted install on its own, and the in-session red window. All are inferred from the docs and the issue.
- Whether a newer binary regenerates the tracked `.selftracked/hooks/pre-commit`, so that 3B(iv) would reach
  teammates through the upgrader's commit. Whether the old binary's header parser tolerates an extra field
  (it would refuse on `schema_version` first in any case).
- Bash counts come from this repository's main-session transcripts only: subagents are excluded, and the
  repository is tracker-heavy. An adopter's share of `strk` calls is likely lower.
- Go module proxy lag after a tag push; Windows; a team whose plugin is enabled by managed settings.
- WebFetch summaries were used for the Terraform, Prisma and Rails pages. The quotes above are the
  summariser's verbatim ones. The hooks and plugin docs were read as raw markdown.

## Web sources

- https://code.claude.com/docs/en/hooks — exit 2, parallel hooks, the SessionStart notice, the deny reason.
- https://code.claude.com/docs/en/plugins/loading, https://code.claude.com/docs/en/plugins/install,
  https://code.claude.com/docs/en/plugins/host-marketplace — auto-update defaults and timing, one version per marketplace.
- https://github.com/anthropics/claude-code/issues/24327 — the reporter's closure: not reproducible; parallel-hook race.
- https://github.com/hashicorp/terraform/issues/24271 — "plan alone updated state … I'd consider it a bug".
- https://developer.hashicorp.com/terraform/language/terraform#terraform-required_version and
  https://developer.hashicorp.com/terraform/language/v1-compatibility-promises — committed version constraints; downgrade not guaranteed.
- https://www.prisma.io/docs/orm/prisma-migrate/workflows/development-and-production — migrations arrive reviewed and are applied explicitly.
