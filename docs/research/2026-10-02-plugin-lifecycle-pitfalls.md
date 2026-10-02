# Working through a marketplace plugin: the pitfalls inventory

Date (UTC): 2026-10-02. Epic `plugin-implementation`, story S3. Status:
inventory written by a fresh-context researcher from the Claude Code
documentation, the accepted plugin proposal and the specification, on the
owner's request of 2026-10-02 (what else, beyond the binary-version case,
goes wrong once the plugin is installed from a marketplace and updated).
Tags: [K] known and researched separately, [H] handled by the accepted
design or the harness, [P] partly handled, [N] needs an edit. The main
session re-checked the five costliest items' documentation claims
(auto-update is off by default for a third-party marketplace; a running
session keeps the loaded version; a `github` marketplace source clones the
repository at its default branch and `sparsePaths` narrows it; a plugin
with a top-level `bin/` is not installed by claude.ai or Cowork). Which
items become tasks, clauses or live verifications is recorded in the
tracker.

---

Answer: 35 pitfalls found (1 known and excluded); 3 are fully handled by the accepted design or the harness, 7 partly handled, 24 need an edit.

Tags: [K] known, excluded. [H] handled (cited). [P] partly handled. [N] not handled. Format per item: scenario / evidence / hurt / handled? / edit.
Docs base: https://code.claude.com/docs/en/plugins/{loading,install,host-marketplace,marketplace-reference,manifest-reference,create-marketplace}, /docs/en/hooks, /docs/en/settings (docs.claude.com 301-redirects there). Proposal = openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md.

## 1. Update and version skew
1. [K] Plugin updated, binary old. Listed only; covered by the separate binary-coupling research.
2. [N] Binary updated, plugin old; adopters sit on the first plugin forever. Doc (loading): auto-update is "off for every other marketplace"; a third-party marketplace gets nothing until the user toggles it or runs `claude plugin update`. Hurts adopter (rule.txt/skill/hook text describe an older verb set). Proposal:456-457 gates only the publisher side ("version bumped whenever the binary's is"). Edit: plugin README + adoption skill final summary say "enable auto-update under /plugin Marketplaces, or run `claude plugin update selftracked@selftracked`" (task under #382).
3. [H] Plugin updated while a session runs. Doc (loading): "The running session keeps the versions it loaded ... hook commands ... keep using the previous version's path"; old dir removed 14 days later (.orphaned_at). Hooks snapshotted at startup (hooks doc). Edit: none.
4. [N] Stale catalog / wrong update command. Doc (install): `claude plugin marketplace update` with no name "leaves your installed plugins at their current versions"; `claude plugin install name` (no @) "reads the cached catalogs without refreshing". Hurts adopter. Edit: README gives the one exact command (`claude plugin update selftracked@selftracked`); text only.
5. [N] Version rule covers binary changes only; two places for `version`. Doc (host-marketplace): pinned `version` + new commits "users don't receive them"; manifest `version` beats the entry's silently. A fix to rule.txt or a skill that does not touch the binary never ships unless someone bumps. Hurts adopter and publisher. Proposal:456-457 names only the binary trigger. Edit (spec clause, section 16 plugin-gates bullet): any diff under `plugin/` requires a bumped `plugin.json` version, and `version` appears only in plugin.json (marketplace entry carries none); `claude plugin validate --strict` in the gate.
6. [N] Adopters track the default branch, not a release. Doc (install): `owner/repo` tracks the default branch; `#<ref>` pins a tag/branch; the relative-path plugin resolves inside that same clone. Repo has no tag until #226 (strk show 226); `main` will carry unreleased plugin text the moment the owner pushes. Hurts adopter. Edit (task in #226/#382): decide the channel before the first push: README tells adopters `marketplace add Spoloborota/selftracked#<tag>` or a `stable` branch moved only at release; record in the release runbook.
7. [P] Three numbers: plugin version (plugin.json), binary version (debug.ReadBuildInfo, #226), schema_version (spec 8.6). Binary<->schema enforced in code (spec:3895-3906 refusal; `dump_requires_newer_binary`). Plugin<->binary only by the CI gate (proposal:456); plugin<->schema none, indirect. Edit: coupling study to state the map; nothing here.
8. [P] Rollback. Plugin: only by re-adding marketplace at an older `#tag`/sha (host-marketplace "Hold users on one version"); there is no version picker. Binary: spec:3895-3900 makes a downgrade after a schema bump a hard refusal, "permanently". Hurts adopter. Edit: README "Rollback" paragraph saying the binary cannot go back across a schema bump (text).

## 2. Installation scope
9. [N] Project-scope enablement is unspecified. Doc (loading): project `enabledPlugins` does not install on a teammate's machine; a relative-path plugin loads from the marketplace if registered, which needs `extraKnownMarketplaces` plus the folder-trust dialog; cloud sessions never load it ("A cloud session doesn't add the marketplaces..."). Stage 6 (proposal:283-286) mentions only `permissions.deny` and the plugin-free hook. Hurts adopter's team. Edit (spec clause, stage 6 + stage 5 text): optional team-enable fragment (`extraKnownMarketplaces`+`enabledPlugins`), and say stage 5 "nothing" leaves cloud sessions with no rule at all.
10. [N] Teammate without the plugin opens a tracked repo. They get `.selftracked/` and the git hooks (fail-open when strk is absent, proposal:326-328) but never the "hooks NOT active" warning (it lives in the plugin's hook, spec:4504) nor the rule. Dump drift then surfaces only in CI. Hurts adopter. Edit (task): plugin README/adoption summary offers a CI line (`strk verify` after `strk load`).
11. [N] Two SessionStart hooks for the same job. Doc (hooks): "a plugin's or skill's copy of the same handler stays separate" (no dedup). This repo's `.claude/settings.json` has the SessionStart strk member today; an adopter on the plugin-free branch (stage 6) who later installs the plugin gets rule+state twice. Hurts this repo (#385), adopters. Edit (task #385 + adoption stage 1 detect): remove/offer removal of an existing strk SessionStart member when the plugin is enabled; live verification: observe duplicate output.

## 3. Hook behaviour
12. [N] Session started in a subdirectory of a tracked repo. Hook is `[ -d .selftracked ]`, relative to cwd (draft 2026-09-03-plugin-texts-draft.md:1105); spec 6.1 (docs/v0-spec.md:3036-3082) resolves only the cwd and walks up only to improve a refusal. Hooks "run in the current directory" (hooks doc). A monorepo user launching in `src/` gets silence: no rule, no state, no warning. Hurts adopter. Edit (spec clause 11.1 + live verification): hook finds the root (git toplevel) or prints the root-naming line of 6.1; extend #257 item 7 to subdirectory.
13. [P] Worktree. Doc (hooks): after entering a worktree `${CLAUDE_PROJECT_DIR}` "stays put" at the session root while hook `cwd` follows; a fresh worktree has the tracked dump but no database (db is git-ignored), which the `prime || load && prime` branch covers (proposal:385). Not shown: two worktrees = two databases. #257 item 7 (draft:1100-1105) covers cwd only. Edit: live verification, plus a hook rule never to locate the tracker via CLAUDE_PROJECT_DIR.
14. [H] Nested tracker. Spec 6.1 (:3036-3082): operate on the cwd tracker or none. Edit: none.
15. [N] Hook calls bare `strk`, not the shim, and a missing binary can exit non-zero. Proposal Edit 8 (proposal:381-387) and the live hook (spec:4504) use bare `strk`; the shim is promised "PATH first, then data directory" (proposal:346-349) but the hook does not go through it, and hook PATH is not documented to include plugin `bin/` (docs: "on the Bash tool's PATH"). #257 note: a non-zero exit drops all stdout. With strk absent the tail prints "run strk load", which is wrong advice. Hurts adopter. Edit (spec clause 11.1 text + #382 hooks.json): hook invokes `"${CLAUDE_PLUGIN_ROOT}/<shim>"`, fixed branch for "binary absent", always exit 0; gate: hook exits 0 with no strk.
16. [P] Timeout. Default is 600 s (hooks doc); "Claude's first response still waits for the hooks"; draft sets 20 s (draft:229-234, verification 6 at :1100). A timeout that kills `load` mid-write on a large tracker is unexamined. Edit: #257 item 6 also records what the model sees on timeout and that `load` is atomic.
17. [N] Output cap. Doc (hooks): strings capped at 10,000 characters; over the cap output goes to a file and the model gets the path plus "a preview of up to the first 2,000 characters". Doc names additionalContext/systemMessage; plain stdout not stated. rule.txt prints first, so the state would be what is cut. Edit (live verification + gate): measure rule.txt + largest prime digest against 10,000; a test asserting the bound.
18. [H] Dump newer than binary. Spec 8.6 (:3902-3906) and the hook's fallback line (:4504 "if load refuses a newer dump, upgrade strk"). Edit: none.
19. [P] Hooks-active guard: false positive for chained setups (draft:1106-1109 "known limitation"), and it exists only inside the plugin hook (see 10). Edit: decide before first adoption (already in draft).

## 4. Skills and names
20. [N] Pre-plugin adopters keep scaffolded `.claude/skills/selftracked/` and `.claude/rules/selftracked.md`. Doc (loading, Name conflicts; #257 note): bare name resolves only when nothing else holds it. Proposal:169-173 says earlier builds "re-install rather than upgrade" but no stage removes the old copies. Hurts adopters of earlier builds, this repo (#385). Edit (adoption skill stage 1 detect + offer): detect legacy copies; live verification already in #257 for this repo.
21. [N] Descriptions cost tokens in every repo. Doc (plugins): skill "name and description are in Claude's context on every turn", user scope = every project, tracked or not. Two skills ship. Edit (gate/task): keep descriptions short; record `claude plugin details selftracked` Always-on figure in #257.
22. [N] Working-loop skill run in an untracked repo: first `strk prime` refuses not-found. Edit (skill text): first line "if no .selftracked here, hand over to /selftracked:init-tracker".
23. [P] Adoption skill twice. Preserve contract is retained (proposal:239-243) and `verify` is the closing gate, but no stated property that a re-run is detect -> verify with no writes. Edit (spec clause, 9 staged-adoption paragraph): one sentence; live verification: run twice on a copy.
24. [P] Reference stale vs binary. `cmd/strk/catalog_doc_test.go:17-30` compares the generated PROMPT.md to the registry; after the move it must compare `plugin/` text (same repo, so fine at build time), but an installed older plugin vs a newer binary has no runtime check. Edit: retarget test in #382/#383; runtime side belongs to coupling study.

## 5. Uninstall and removal
25. [N] README removal recipe is the pre-plugin one (README.md:167-225: steps 3-4 delete PROMPT.md, rule, skill). Missing: `/plugin uninstall`, `marketplace remove`. Doc (plugins-reference): `${CLAUDE_PLUGIN_DATA}` "deleted when you uninstall the plugin from the last place it's installed"; the draft claims "strk keeps running from wherever it was installed" (draft:987-995), false if the binary sits in the data dir (item 35). `marketplace remove` uninstalls its plugins. Edit (rider, README + migration guide): rewrite.
26. [N] Residue the plugin cannot remove: `permissions.deny` entries, a plugin-free SessionStart hook, project `enabledPlugins`/`extraKnownMarketplaces` (teammates then see "enabled in project settings but isn't installed", loading doc). Doc (install): uninstalling a project-enabled plugin asks disable-for-me vs uninstall-for-everyone. Edit: recipe step per leftover; adoption skill records in `config` which of them it wrote so removal can name them.

## 6. Publication
27. [N] Marketplace add clones the whole repository: 824 tracked files, `.git` 25 MB, docs/openspec/internal included, full history. Doc (marketplace-reference): `github` marketplace source supports `sparsePaths`; `marketplace add --sparse`. Hurts publisher (everything pushed is shipped to every adopter's `~/.claude/plugins/marketplaces/`), adopter (size). Edit (task, release runbook + README): recommend `--sparse .claude-plugin plugin`; the pre-publication audit (#226) covers history exposure, not this path.
28. [N] A top-level `plugin/bin/` is rejected by claude.ai and Cowork and by org-sync (plugins-reference "claude.ai and Cowork don't install a plugin that has this directory"; host-marketplace). Draft puts the shim at `plugin/bin/strk` (draft:1090-1095). Trade-off: bin/ is what puts a bare `strk` on the Bash PATH. Edit (decision to owner, spec clause 11 preamble): state that claude.ai/org-sync adopters are unsupported, or keep the shim in `scripts/`.
29. [N] Manifest traps. Entry name must equal manifest name (create-marketplace); unknown manifest keys are silently stripped; a later rename needs a `renames` map (host-marketplace). Edit (gate): section 16 gate runs `claude plugin validate --strict` on the marketplace and plugin (same edit as 5); names fixed by #388 before first release.
30. [N] Two tag namespaces. #226's release workflow triggers on `v*` (strk show 226); the Claude Code tooling and dependency docs use `<plugin>--v<version>` tags. Not verified what `claude plugin tag` does. Edit: runbook picks one scheme before the rc rehearsal.
31. [N] Windows. #226 builds darwin/linux only; hooks are POSIX `sh`; doc: Windows hooks run Git Bash "when available, or PowerShell". Edit: plugin README states unsupported; or a `shell` field decision.

## 7. Security
32. [N] A hostile repo with a `.selftracked/` directory. User-scope plugin hook fires in any cwd and renders tracker text into the model context; `load` of the dump is safe by design (whitelist parser, docs/v0-spec.md:2150, :3465 hostile author) but the render bound limits length, not content: prompt injection through task titles. Whether user-scope plugin hooks wait for folder trust is not documented here. Edit (spec clause 11.1 + README disclosure; owner decision on mitigation).
33. [P] Disclosure. Plugin hook runs shell as the user ("what the plugin runs, it runs as you", plugins overview); the guard text already carries a trust note (spec:4504). Edit: plugin README "what runs" section listing hook, shim, correlation hooks (inert until switch).
34. [P] `permissions.deny` stays per repository (proposal:373, 283-286) so a teammate without the plugin still has it once committed; interaction with `disableBypassPermissionsMode` and deny-merge across scopes not verified (settings doc fetched but not read to that point). Edit: live verification that deny holds in bypass mode.
35. [N] Shim executes whatever sits in the data dir; no checksum at run time; deleted on uninstall (item 25). Edit (spec clause 11 preamble): shim runs only a binary the binary stage placed, and the uninstall text says so.

## Top five by cost of being wrong
1. Item 15: the hook is the only delivery path (#233); a bare `strk` or a non-zero exit silently drops everything on every machine without the binary on the hook PATH.
2. Item 5/2: a version rule that fires only on binary changes plus auto-update off by default means rule/skill fixes never reach adopters.
3. Item 27/6: `marketplace add` ships the whole repository and history from the default branch, irreversible once pushed.
4. Item 12: silent in any subdirectory launch, the common monorepo case, with no warning.
5. Item 32: untrusted tracker text enters context automatically; an owner decision, not a mechanical edit.

## Edits needed
Spec clause: 5 (section 16 plugin gates: bump on any `plugin/` change, single version, validate --strict), 9 (stage 6 team-enable; stage 5 cloud note), 12 (section 11.1 root finding), 15 (section 11.1 hook via shim, exit 0), 23 (staged-adoption re-run property), 28, 32, 35 (section 11 preamble), 20 (stage 1 detects legacy copies).
Task (tracker records not yet filed, owner's word needed): 2, 4, 6, 8, 10, 21, 22, 24, 25, 26, 27, 30, 31, 33; items 25/26 ride the README and migration-guide rider.
Live verification (add to #257): 11 duplicate output; 12 and 13 subdirectory and worktree; 16 timeout behaviour and atomic load; 17 size cap on plain stdout; 21 Always-on tokens; 23 adoption twice; 34 deny under bypass mode; 15 hook PATH contains plugin bin/ or not.

## Not checked
Plugin security page (/docs/en/plugins/security), `claude plugin tag` behaviour, dependencies page, org/managed settings, disableBypassPermissionsMode text, whether 10,000-char cap applies to plain stdout, whether user-scope plugin hooks run before folder trust, prime's actual maximum size, two-worktree database behaviour, Windows behaviour. No `plugin/` or `.claude-plugin/` directory exists yet, so every statement about the plugin is about the design text.
