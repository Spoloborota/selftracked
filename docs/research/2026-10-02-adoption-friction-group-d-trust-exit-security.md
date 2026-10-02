# Adoption friction, group D: trust, exit, privacy and security disclosure

Date (UTC): 2026-10-02 (experiments 23:46-23:52Z). Read-only research on task #411, group D: findings 10,
11, 12 and 13b of `docs/research/2026-10-02-adoption-friction-review.md`. Writes were made only in scratch
repositories under `$TMPDIR`, with this repository's `strk` (`0.0.0-dev`). The plugin proposal is cited at
commit `ea293ce`. Every finding is presumed serious; a downgrade needs evidence, and none was found.

**Answer.** All four findings reproduce, and all four are worse than the review stated. (10) Tracker text is
not only permanent in history: `edit` does not remove it from the current dump either, because the
`create` event stores the whole note unclipped, and the README's uninstall recipe omits `STATE.md`, so a
repository that follows it literally still carries the text at `HEAD`; a teammate's clone keeps
`core.hooksPath`, which re-arms the hooks and refuses commits on any older checkout. (11) There are five
execution paths, not three: the tracked git hooks, the committed SessionStart hook, two committed
PreToolUse/PermissionRequest hooks that rewrite the agent's command, the runnable criteria that `sh -c`
text carried by the dump, and (planned) the plugin's hooks, shim and marketplace fragment. The README says
nothing about trust. (12) The journal records note and title values verbatim and unclipped (a 600-character
note was kept whole), keeps them 180 days, is on by default, and is named in neither the README nor the
scaffolded contract. (13b) `STATE.md` cannot be relocated at all today: no dictionary row exists, the name
is a constant in four Go files and in the hook, and the proposal's "stays dictionary-resolved" is untrue.

## Finding 10 - exit is a manual, incomplete recipe and tracker text cannot be withdrawn

**Verdict:** confirmed with correction (worse). **Severity: high** (raised from medium): a secret pasted
into a note can be withdrawn by no verb, survives the documented uninstall at `HEAD`, and needs a history
rewrite on every clone; a compliance reviewer reading `PROMPT.md:438-447` stops there.

**Reproduction.** `git init`, `strk init`, `git config core.hooksPath .selftracked/hooks`, then
`strk create --title "secret title" --note "secret note: customer ACME-4471 password hunter2"`, commit, then
`strk edit 1 --note "redacted"`, commit. The dump at the "redact" commit still holds:
`INSERT INTO events (...) VALUES (1, ..., '#1', 'create', 'secret title; note: secret note: customer
ACME-4471 password hunter2');` and the edit event keeps a 40-rune prefix (`'note: secret note: customer
ACME-4471 password…→redacted'`). `STATE.md` renders both lines. A 3,000-character note produced a
3,116-character `create` line in the dump (the 1024-rune bound, `docs/v0-spec.md:4659-4661`, governs `STATE.md` only).
Then the README's "## Uninstall" (`README.md:167`), steps 1-6, literally: `git config --unset
core.hooksPath`, `rm -rf .selftracked/`, the eight named documents, the three `.claude/` pieces, one commit
staging exactly the listed files. Result: `git ls-files` = `STATE.md`, `app.txt`; `git grep -c hunter2
<removal commit>` = `STATE.md:1`. Step 3 (`README.md:196-198`) and step 6 never name `STATE.md`, although
`README.md:170` singles it out. Empty directories (`.claude/rules`, `work/runs`, ...) stay on disk.
Wrong order (directory removed, `core.hooksPath` left set): git commits silently with no hooks, but after
`git switch -c old HEAD~2` the tracked hooks reappear and the next commit is refused: `strk: verify RED in
the --fast partition ...` (no database) - the failure beads reports for its own manual uninstall
(gastownhall/beads #4440). Every teammate who activated hooks holds that per-clone setting, which no
committed removal reaches. `git log -S hunter2 -- .selftracked/dump.sql STATE.md` lists three commits.

**What decides it today.** `README.md:58-59` ("abandoning is deleting it"); the events trail is
append-only by trigger (`docs/v0-spec.md:2608-2610`) and principle ("History is moved, never deleted",
`:1935`); "`redact` tooling is deferred" (`docs/v0-spec.md:5104`; `PROMPT.md:447`; the deferred-verb list,
`docs/v0-spec.md:3189`). The plugin-era README rewrite is adjudicated (items 25-26,
`docs/research/2026-10-02-plugin-pitfalls-adjudicated-b.md:38-39`) but covers neither `STATE.md`, other
clones' `core.hooksPath`, nor the events trail. Beads ships `bd admin reset` with a preview.

**Options.**
- A. Docs only: README states before Quick start that every title, note and event is published into git
  history and the current dump, no verb withdraws it, and removal needs a history rewrite; the uninstall
  recipe adds `STATE.md`, "every clone runs step 1" and the stale-`core.hooksPath` symptom; lines 58-59
  are reworded. Effort: ~25 README lines. Residual: behaviour unchanged. Accept with a documented sentence.
- B. A `strk uninstall` verb with a dry-run preview that unsets `core.hooksPath` only when it points at
  `.selftracked/hooks`. Effort: one verb, tests, an amendment (§6.2 table). Residual: each clone must run
  it. Fix.
- C. A redaction door: `strk redact <ref>` rewriting stored text and event details to a tombstone, with
  an event recording the act (not its content). Effort: large - it breaks the append-only triggers
  and principle 6, a full amendment superseding a core thesis. Residual: history still needs
  `git filter-repo`. Fix, for the current dump only.
- D. Stop the duplication: `create`'s event detail keeps the same 40-rune prefix `edit` keeps, so an
  edited note leaves at most a prefix in `HEAD`. Effort: small code change plus a spec amendment of §5.9.
  Residual: the prefix and git history remain. Fix (partial).

**Recommendation.** A now (it gates the plugin's offer), D as a cheap amendment, B before the first
tagged release; C stays deferred but the deferral becomes an explicit, owner-ratified accept sentence.

## Finding 11 - five code-execution paths, disclosed nowhere together

**Verdict:** confirmed with correction (five paths, not three). **Severity: high** (raised from medium):
a reviewer scanning for committed `.claude/settings.json` hooks - the exact vector of the two cited
reports - finds three hook entries and a `core.hooksPath` pointing at tracked scripts, while the README
contains the word "trust" zero times (`grep -n -i trust README.md`: no output).

**The paths.**
1. Tracked git hooks: `.selftracked/hooks/pre-commit` and `post-commit`, activated per clone by `git
   config core.hooksPath .selftracked/hooks` (or a chained line), executed by git on every commit; anyone
   whose change merges edits them, and every activated clone runs the new text on its next commit. They
   call `strk` from `PATH` (`docs/v0-spec.md:4246-4247`).
2. Committed SessionStart hook: `internal/scaffold/templates/claude_settings.json:13`, a `sh -c` that runs
   `strk prime`, falling back to `strk load` on the committed dump. In the plugin era it remains for a
   plugin-free installation (proposal `@ea293ce:286`).
3. Committed PreToolUse and PermissionRequest hooks (`claude_settings.json:18-39`, spec §11.4,
   `docs/v0-spec.md:4941`): they run `strk telemetry hook` on every `strk` Bash call and, when the switch
   is on, return an `updatedInput` that rewrites the agent's command. A reviewer will read a hook that
   edits tool input as a hijack primitive, inert or not.
4. Runnable criteria: a criterion starting `$ ` is run by `sh -c` (`internal/verb/criteria.go:50-54`,
   `docs/v0-spec.md:2320`) on `criteria check` and `epic close`. The text travels in the dump: in scratch,
   `strk criteria add demo --criterion '$ echo ran-from-dump > pwned.txt'`, database deleted, `strk
   load`, `strk criteria check demo` -> `pwned.txt` contains `ran-from-dump`. So a merged dump change runs
   on the next close. The threat model is stated only in a code comment (`criteria.go:44-49`).
5. Plugin (planned): the SessionStart hook, the fail-open shim and the correlation hooks (proposal Edit 7,
   `@ea293ce:335-373`; Edit 8, `:375-419`), plus the optional team-enable fragment committing
   `extraKnownMarketplaces` and `enabledPlugins` (`adjudicated-b.md:30`, item 9).

**Disclosure today.** Only path 1, as `init`'s one-line note "(repo-tracked hooks execute on your machine
— enable only on repos you trust.)" (`docs/v0-spec.md:4163`; reprinted in the hook's warning) and spec
§14 (`:5111-5112`). Paths 2-4 are described as features, never as execution surfaces. Item 33's planned
plugin README "What runs" section covers path 5 only (`adjudicated-a.md:49`); item 32, prompt injection
through dump text the hook renders, awaits the owner (`adjudicated-a.md:48`).

**Claude Code's trust model.** "In an interactive session, Claude Code shows the workspace trust dialog
when you start it in a folder you haven't trusted"; "A `-p` session shows neither prompt" (security
docs). Hooks in settings files are "Used" when only a parent folder is trusted and under `claude -p` or
the SDK ("What runs before you trust a folder"); repository `extraKnownMarketplaces` entries are "Not
used" until the folder itself is trusted. "A Claude Code plugin you install can execute arbitrary code on
your machine with your user privileges"; reviewers are told to read `hooks/hooks.json`, `.mcp.json` and
`bin/`. A reviewer therefore expects one list of every hook, its command and what it reaches.

**The cited articles.** Both describe CVE-2025-59536 and CVE-2026-21852: Claude Code read
`.claude/settings.json` (hooks, MCP servers, `ANTHROPIC_BASE_URL`) before the trust dialog resolved, so
opening a clone ran commands or leaked the API key; adversa.ai adds a worm whose Claude Code trigger was
"a `.claude/settings.json` SessionStart hook". Those are pre-trust bugs Anthropic fixed; selftracked does
not depend on them. But path 2 has the payload's shape: a hostile change needs only to edit an expected
hook line, harder to spot than a new one, and under `-p`/SDK sessions it runs with no dialog by design.

**Options.**
- A. One "What runs on your machine" section in the README (and the plugin README), listing all five
  paths, who can change each, when each runs without a trust dialog, and the chaining alternative for
  teams that forbid tracked hooks; a spec §14 bullet for paths 3-4. Effort: ~30 README lines + one spec
  amendment bullet. Residual: behaviour unchanged. Accept with a documented sentence.
- B. Make the committed hooks inert by default: §11.4's hooks offered only at the adoption stage when
  correlation is turned on, not scaffolded. Effort: scaffold + spec amendment of §11.4. Residual: paths
  1, 2, 4 remain. Fix (partial).
- C. Gate runnable criteria on provenance: `criteria check` refuses (or asks via a flag) to run a
  criterion whose text arrived through `load` rather than this machine's `criteria add/edit`. Effort:
  medium; spec amendment. Residual: a local author can still be tricked by an agent. Fix.

**Recommendation.** A before the plugin is offered (it is the cheapest and closes the review blocker);
B with the plugin cutover; C as an owner fork, since it touches a ratified threat model.

## Finding 12 - the journal records what was typed, verbatim, by default

**Verdict:** confirmed with correction (worse). **Severity: medium** (raised from low): the values are
not clipped (the review left this open), retention is 180 days, the off switches exist, and the README
and the scaffolded `PROMPT.md` never mention the journal; it rests on a ratified amendment
(`openspec/changes/the-binary-keeps-a-journal-of-every-invocation/proposal.md:265`, ratified `:391`).

**Reproduction.** After `strk init` the journal already exists (`.selftracked/journal/2026-10-02.jsonl`,
mode 0600, plus `.pruned`); `strk telemetry status` prints `enabled: true`. The record of the secret
create, trimmed: `{"msg":"invocation","record_shape":3,"inv":{...,"repo":"t1",...},"caller":{"kind":
"claude"},"cmd":{"verb":"create","flags":{"note":"secret note: customer ACME-4471 password hunter2",
"title":"secret title"}},...}`. A 600-character `--note` was recorded at 600 characters. The `edit` that
"redacted" the note leaves the original in the journal. No absolute path appeared in any record.
Retention: `retentionDays = 180` (`internal/telemetry/storage.go:107-109`); cap 8 MiB per file (`:97`).
The directory is ignored by `.selftracked/.gitignore` (`/journal/`), so git never sees it; a file-sync
service sees it, because the exclusion advice names only `.selftracked/db.sqlite*` and
`.selftracked/dump.hash` (`PROMPT.md:171-173`; same text in the scaffolded template).

**What decides it today.** "Every invocation is journalled" (`docs/v0-spec.md:2938`), "flag names **with
their values**" (`:2967`), clipping to 40 runes applies only to `argv` on usage errors (`:2975`); off
switches `DO_NOT_TRACK`, `STRK_NO_JOURNAL`, `telemetry off` (`:3034-3036`); spec §14: "a value the caller
typed ... is recorded as typed, redacted only at export (§17)" (`:5114-5125`). Disclosure: README 0
mentions; `docs/migration-guide.md:47` mentions it in passing.

**Options.**
- A. Disclose: one README paragraph (what is recorded, where, 180 days, the three off switches,
  `telemetry clear`), the journal added to the file-sync exclusion line, and one line in `init`'s output.
  Effort: ~10 lines (README, template, `init`). Residual: data still recorded. Accept with a sentence.
- B. Record free-text flag values (`--note`, `--title`, `--goal`, `--reason`, `--evidence`, ...) as
  length plus digest, keep enumerated flags verbatim. Effort: writer change + spec amendment of §6.1 and
  §14; loses the "values typed, refused invocations' included" debugging use (§6.2 `telemetry tail`).
  Residual: small. Fix.
- C. Off by default, `telemetry on` at adoption. Effort: one default + amendment; loses the epic's data. Fix.

**Recommendation.** A now; B as the amendment that makes the default defensible (it keeps the shape
signal the epic needs); C only if the owner rules the journal is the author's tool, not the product's.

## Finding 13b - `STATE.md` in the root, and it cannot be moved

**Verdict:** confirmed with correction (worse). **Severity: medium** (raised from low): an accepted
proposal promises a property the code cannot deliver, and the promised escape hatch does not exist.

**Reproduction.** `strk paths ls` in a fresh tracker lists `adr`, `report`, `research`, `run`, `workdir`
- no row for `STATE.md`; `strk config ls` has no such key. `strk paths set state .selftracked` -> `state ->
.selftracked`, then `strk state` -> `wrote STATE.md` at the root, nothing under `.selftracked/`. `git mv
STATE.md .selftracked/STATE.md` and commit: the pre-commit hook re-renders and stages the root file, so
the commit adds `.selftracked/STATE.md` and both paths are tracked. The name is a constant in
`internal/verb/state_verb.go:17`, `internal/scaffold/scaffold.go:35`, `internal/derived/derived.go:37`,
`internal/verify/verify.go:37`, and the hook stages it literally (`docs/v0-spec.md:4247`).

**What decides it today.** Spec: the layout diagram puts it at the root (`docs/v0-spec.md:3952`) and the
renderer renames it "to `STATE.md` at the repository root" (`:3964`); the spec has no "adoption choice"
note (`grep 'STATE.md.*adoption choice' docs/v0-spec.md`: no output). Proposal `@ea293ce`: the diagram
keeps `STATE.md` at the root (`:196`), "`STATE.md`'s location is itself an adoption choice recorded in
the path dictionary" (`:202-203`), `init` writes it "at its dictionary-resolved location" (`:220`), yet
"**Nothing lands in the adopter's root uninvited.**" (`:225`), and #234's constraint "stays
dictionary-resolved" (`:560`) - it never was.

**Options.**
- A. Default under `.selftracked/STATE.md`; root placement an adoption-stage choice. Effort: the four
  constants become one resolver, the hook's `git add` reads it, R14, §9 diagram, the staging ignore line,
  a one-time move for existing trackers; a full amendment (#408's correction pass is the vehicle).
  Residual: none for new adopters. Fix.
- B. Keep the root default and correct the proposal: ":225" gains "except `STATE.md`", ":202/:560" drop
  "dictionary-resolved". Effort: proposal text only. Residual: one generated root file per adopter.
  Accept with a documented sentence.

**Recommendation.** A, folded into #408's correction of the proposal before #381 applies it; B is the
fallback if the owner rules the root file is the product's visible face.

## Not checked

- No live Claude Code session (settings hooks under `-p` are from the docs) and no file-sync service
  (the journal being synced is inferred from the exclusion advice). Path 5 is read from the proposal.
- Windows, a chained activation's uninstall and `git filter-repo` were not exercised. WebFetch output
  is model-summarised; CVE descriptions are its verbatim quotations.

## Web sources

- https://code.claude.com/docs/en/security - "Trust verification"; `-p` shows no prompt (finding 11).
- https://code.claude.com/docs/en/permissions - "What runs before you trust a folder" table (finding 11).
- https://code.claude.com/docs/en/plugins/security - plugins run "with your user privileges"; what to read (11).
- https://securityaffairs.com/188508/security/untrusted-repositories-turn-claude-code-into-an-attack-vector.html - CVE-2025-59536, CVE-2026-21852, pre-trust execution (11).
- https://adversa.ai/blog/claude-code-vulnerabilities/ - the same CVEs; a worm triggered by a settings SessionStart hook (11).
- https://github.com/gastownhall/beads/issues/4440 - stale `core.hooksPath` after a manual uninstall re-arms hooks on checkout (10).
- https://beads.gascity.com/recovery/uninstalling - `bd admin reset` previews; `core.hooksPath` checked before unsetting (10).
