# Critic round #461: evidence for the restoring corrections

**Question.** The closing critic round of story S4 (round **#461**, epic
`plugin-implementation`) found five places where an applied text of
`docs/v0-spec.md` says something a ratified proposal or a recorded rule
already decides otherwise. Two correction proposals carry them:
`round-461-hook-texts` (item 1) and `round-461-state-and-record-texts`
(items 2-5). This document holds the reproductions and the quoted
sentences those proposals cite, so the proposals cite evidence rather
than restate it.

**Anchor.** Spec and code citations are at commit `0c3831f` (spec
revision 3.187). Items 1-3 were reproduced on 2026-10-06 against a
scratch copy of the tree at `5d5af4f` with a binary built from it; the
cited lines are unchanged between the two commits. The reproductions run
in throw-away repositories under a scratch directory, never in this
repository.

## Item 1: the pre-commit's forward-only branch names a dump for a database refusal

`internal/scaffold/templates/hooks/pre-commit:17` (quoted in §9 at
`docs/v0-spec.md:4574`) prints, when `strk verify` refuses with
`needs-newer-binary`: "the tracked dump was written by a newer strk than
this one (the line above names it)". The code that refusal comes from
uses one code for two states: `internal/migrate/gate.go:39-40`,
"codeNeedsNewer marks both forward-only refusals (§8.6): a tracked dump,
or a database, from a schema version this binary predates."

Reproduction: a stub `strk` whose `verify` writes the database-ahead
refusal to stderr and exits 2, and the template hook run in an empty
repository.

```sh
d="$SCRATCH/c3"; mkdir -p "$d/bin" "$d/repo"
printf '%s\n' '#!/bin/sh' 'case "$1" in verify) echo '"'"'{"error":{"code":"needs-newer-binary","message":"the database is schema v9 but this binary compiles v3 — upgrade strk (§8.6 forward-only)"}}'"'"' >&2; exit 2;; *) exit 0;; esac' > "$d/bin/strk"; chmod +x "$d/bin/strk"
cd "$d/repo" && git init -q .
PATH="$d/bin:/usr/bin:/bin" /bin/sh "$TREE/internal/scaffold/templates/hooks/pre-commit"; echo "rc=$?"
```

Output:

```
{"error":{"code":"needs-newer-binary","message":"the database is schema v9 but this binary compiles v3 — upgrade strk (§8.6 forward-only)"}}
strk: the tracked dump was written by a newer strk than this one (the line above names it) — upgrade strk, then commit; STRK_SKIP=1 commits without the gate, and this strk cannot record the skip
rc=1
```

The line above names a database and no release; the hook's line claims
a dump. The ratified text behind the branch is
`openspec/changes/schema-migration-is-honest-and-self-describing/proposal.md`:
its Ratification (`:278-281`) accepts "honest messages and a release in
the header", and its Rationale (`:22-24`) names this hook's earlier
message for the same refusal as one that misdescribed it.

## Item 2: `uninstall` passes a persisting migration mark that §8.6 says stops every verb but two

`docs/v0-spec.md:4048-4050` (§8.6): "A persisting mark (a crash between
commit and rename, or a swap in flight) makes every verb **but `load`
and `telemetry`** refuse exit 2". The later amendment
`exit-has-a-verb-and-the-trail-keeps-a-prefix` rules, in the same
section (`docs/v0-spec.md:3989-3990`, its proposal at `:126-127`):
"`uninstall`'s gate runs neither comparison … it opens no database". The
mark is read by the `user_version` comparison that gate skips.

Reproduction (needs the `sqlite3` CLI; the negative `user_version` is
the mark §8.6 describes at `:4044`):

```sh
git init -q . && strk init >/dev/null 2>&1; echo "init rc=$?"
sqlite3 .selftracked/db.sqlite 'PRAGMA user_version=-3;'
strk uninstall --dry-run; echo "uninstall rc=$?"
strk list; echo "list rc=$?"
```

Output:

```
init rc=0
core.hooksPath: unset — nothing to do
present here: .selftracked/, .selftracked/STATE.md
still yours: remove the tracked files and commit; where the plugin is enabled, claude plugin uninstall selftracked@selftracked --scope project; the dump's history stays in git
uninstall rc=0
{"error":{"code":"migration-interrupted","message":"a schema migration here was interrupted or is completing in another process — re-run; if this persists, strk load --force rebuilds from the tracked dump"}}
list rc=2
```

## Item 3: `uninstall` lists a hand-written root `STATE.md` as the tracker's

`docs/v0-spec.md:3321` (§6.2, the `uninstall` row) lists as present
"`STATE.md` at the root or in the instance", and the JSON form's
`present` list carries `STATE.md` and `.selftracked/STATE.md` with no
condition. The amendment `the-state-file-records-its-own-location`
(applied at `babe934`) rules in its stage-5 text
(`openspec/changes/the-state-file-records-its-own-location/proposal.md:110-111`):
"A root `STATE.md` without the marker is the adopter's own file, read
and written by nothing."

Reproduction:

```sh
git init -q . && strk init >/dev/null 2>&1
printf '# my own file\n' > STATE.md
strk uninstall --dry-run --json
```

Output:

```
{"action":"uninstall","dry_run":true,"hooks_path":"","unset":false,"present":[".selftracked/","STATE.md",".selftracked/STATE.md"]}
```

The root file carries no generated marker and is listed beside the
instance's.

## Item 4: §11.5 denies the correlation members §9 stage 7 offers

`docs/v0-spec.md:5605-5607` (§11.5): "The plugin-free settings file (§9
stage 7) carries one member, its SessionStart hook: no correlation
member and no gate."

`docs/v0-spec.md:4462-4467` (§9 stage 7), applied later by
`execution-paths-disclosed-and-correlation-members-on-demand` (its
Edit 4, `openspec/changes/execution-paths-disclosed-and-correlation-members-on-demand/proposal.md:110`
and `:122-127`): "§11.4's two correlation members, as the recipe
`telemetry correlation on` prints them, offered only to a repository
that does not enable the plugin at project scope … and has turned
correlation on". In such a repository the plugin-free settings file is
where those members are committed, so the §11.5 sentence is false there.

## Item 5: §11.2 has no sentence for the rule line's root clause

`plugin/hooks/rule.txt:5`, the bookkeeping line, ends "(`STATE.md` at
the root instead where the layout stage put it)", added by
`the-state-file-records-its-own-location` (its proposal at `:182-184`:
"the rule's bookkeeping line and the contract's two bookkeeping commands
name `.selftracked/STATE.md` with the root as the layout alternative").

`docs/v0-spec.md:5367-5368` (§11.2) says only "whose command the text
gives with the dump and `STATE.md` staged by path", and
`internal/scaffold/rule_section_test.go:91` holds the line to those two
phrases alone. §11.2 itself (`docs/v0-spec.md:5375-5378`): "A clause
with no sentence here … is not the tool's to ship (ADR 0002)." The
clause was ratified; the sentence that should carry it was not written.
