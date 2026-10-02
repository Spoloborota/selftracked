# The ignore file moves into the instance: the choices the ruling left open

Date (UTC): 2026-10-02. Task #387 (epic `plugin-implementation`, story
S3). Status: options research written before the amendment
`the-ignore-file-lives-in-the-instance` was drafted. Spec line numbers
are those of revision 3.163 and each is given with the phrase it holds.

**Question.** The owner ruled option B of fork F5 on 2026-09-28: the
ignore file moves into the instance, `init` writes
`.selftracked/.gitignore`, and the `STATE.md` staging file is created
inside `.selftracked/`
(`docs/research/2026-09-28-s3-application-plan.md:94-103`). The ruling
names the cost as "§9's ignore paragraphs, R18's `adopt.gitignore`
predicate re-pointed at the instance file, the journal paragraph's repair
route", a derived-writer change and its tests. Four choices are not
spelled out by it. Does any of them survive as a question for the owner?

**Answer.** None survives. Each has one option left standing.

## 1. What a tracker initialised before the change does

Today `init` merges nine root-anchored lines into the repository-root
`.gitignore` (`internal/scaffold/scaffold.go:403`, `mergeGitignore`;
template `internal/scaffold/templates/gitignore`), and R18 reads that
root file (`internal/verify/install.go:177`, `gitignoreMerged`). After the
change an existing tracker has the root lines and no instance file.

- **(a) R18 reads the instance file only; the repair is `init --force`.**
  The tracker is red in full `verify` under R18 until `init --force`
  writes the file.
- **(b) R18 accepts either file.** Contradicted by the specification: the
  ignore file is "**required to cover every staging pattern**"
  (`docs/v0-spec.md:3951-3952`), and the root lines of an existing tracker
  carry `/STATE.md.tmp-*` anchored to the root
  (`internal/scaffold/templates/gitignore:25`), which does not match a
  staging file created inside `.selftracked/`. A tracker (b) calls green
  would break the requirement R18 stands for.
- **(c) Any write verb creates the file when it is absent.** Contradicted
  by the stated precedent: "**The repair route for an existing tracker is
  stated rather than discovered**" and it is `init --force`
  (`docs/v0-spec.md:3969-3973`); and R18's own finding "names its repair
  in the §7 convention: re-run the stage" (`docs/v0-spec.md:3384`). A verb
  that silently writes a tracked file outside its stated writes is also
  what the contract's write table exists to exclude.

**(a) stands.** Its cost is bounded by R18's own placement: "Red in full
`verify` and in `--install`; not in `--fast`", "so no commit can newly
fail on it" (`docs/v0-spec.md:3384`). Until the repair runs, the one
uncovered name is a crash orphan of the state renderer. The root lines an
earlier `init` merged stay where they are: that file is the adopter's,
and the lines are redundant and harmless.

## 2. Written whole, or merged

The merge exists because the root file is the adopter's ("that file being
the adopter's", quoted at
`docs/research/2026-09-28-s3-application-plan.md:77-78`).
`.selftracked/` is the tool's own namespace
(`docs/research/2026-09-28-s3-application-plan.md:50-51`), and the
neighbouring precedent is the hooks, "rewritten unconditionally on any
`init` that proceeds" (`docs/v0-spec.md:3971-3972`). A merge into a file
no adopter is invited to edit keeps code and a test for a case that has
no author. **Written whole stands.** R18 keeps judging by containment
(every template entry present), so a line an adopter did add turns
nothing red; it is lost at the next `init --force`, as an edit to a
generated hook is.

## 3. The vocabulary of `adopt.gitignore`

The key's closed vocabulary is `merged` · `declined`
(`internal/configdomain/configdomain.go:104`). The ruling's cost list
re-points the predicate and changes no value. Renaming `merged` would
rewrite stored rows — this repository's tracker holds the value — and a
stored value changes only with a schema version (the key set is "closed
list **per schema version**", `docs/v0-spec.md:3167`). **The vocabulary
is unchanged**: `merged` records that the instance's ignore file is in
place, `declined` stays admissible for an adopter who removed it and says
so, and R18 has a predicate for `merged` only, as before.

## 4. Where the state renderer stages

The renderer creates its temporary file in the target's directory
(`internal/derived/derived.go:261`). Moved into `.selftracked/`, the
rename to `STATE.md` crosses a directory boundary but not a filesystem:
the instance directory is a directory of the checkout. A rename is atomic
within one filesystem. A tracker whose `.selftracked` is a link to
another filesystem would see the rename fail; nothing in the tool
supports that layout today (the instance path is resolved as a bare
relative path, `docs/v0-spec.md:3978-3979`), and the failure surfaces as
the state stage's ordinary write error, not as a half-written `STATE.md`.
**One staging home stands**: `.selftracked/STATE.md.tmp-*`.

A nested ignore file anchors its patterns to its own directory. Checked
on a scratch repository: with `/db.sqlite*`, `/journal/` and
`/STATE.md.tmp-*` in `.selftracked/.gitignore`, `git check-ignore`
matches `.selftracked/db.sqlite`, `.selftracked/journal/x.jsonl` and
`.selftracked/STATE.md.tmp-abc`, and does not match a same-named file at
the root, a nested copy under another directory, or
`.selftracked/dump.sql`.

## Not checked

- Git hosting or tooling that reads only the root ignore file; `git`
  itself reads nested files, and no other consumer is in the contract.
- The entity-state reference, the test design, the migration guide and
  the README restate the root-file facts; they follow as riders and were
  not read line by line here.
