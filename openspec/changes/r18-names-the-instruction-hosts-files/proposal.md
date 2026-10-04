# Change: R18 names the instruction host's files

Target: `docs/v0-spec.md` at revision 3.178 — §7's R18 row, §6.2's
`config` row and §1's history. Revision bump: **the next free revision**
at application. Size class **full** (the text widens what a rule accepts
to a second home). Task **#430**, epic `plugin-implementation`, story S3.

## Rationale

Critic round #386's fork 2
(`docs/research/2026-10-03-386-critic-round-outcome.md`, "The forks frozen
to the tracker"): R18's row says that `adopt.instruction_host` is
contradicted unless "the file its value names exists and carries the
selftracked section", and names neither the files nor the section. The
code reads `CLAUDE.md` or `.claude/CLAUDE.md` for `claude_md`, `AGENTS.md`
for `agents_md` and `.claude/rules/selftracked.md` for `claude_rule`, and
takes as the section a Markdown heading that begins with the word
(`internal/verify/install.go`, `instructionHost` and `carriesSection`);
the adoption skill offers both `CLAUDE.md` homes and writes exactly such
headings (`plugin/skills/init-tracker/SKILL.md`, stage 6). Without a
sentence the code's reading has no text to be checked against. The
recogniser's corners are stated as a best-effort ceiling, as R11's row
states its own; the code does not change.

## Inline delta

### Edit 1 — §7, R18's instruction-host predicate

Before:

```
`adopt.instruction_host` ⇒ the file its value names exists and carries the selftracked section;
```

After:

```
`adopt.instruction_host` ⇒ a file its value names exists, is a regular file or a symbolic link to one, and carries the selftracked section — `claude_md` names the repository-root `CLAUDE.md` or `.claude/CLAUDE.md` (the first of the two that carries the section satisfies the record), `agents_md` names `AGENTS.md`, `claude_rule` names `.claude/rules/selftracked.md`, and `plugin_only` names no file and has no predicate; the section is a Markdown ATX heading (`#` to `######`) whose text begins with the whole word `selftracked`, in any letter case, outside a fenced code block — the forms the adoption skill's instructions stage writes are `## selftracked`, `# selftracked` and `# selftracked: state changes only through verbs` — and a red finding names every home it looked at. The recognition is best-effort textual detection, as R11's is: setext headings are not read, a fence is tracked by its line prefix alone, with no memory of the marker that opened it, so mixed, nested or unclosed fence markers can hide a real heading or show one that sits inside a block, and an indented code block is not told from prose, so a heading inside one reads as the section — the fail-open corner, accepted because R18 judges only claims the repository itself made;
```

### Edit 2 — §6.2, the `config` row's pointer

Before:

```
`adopt.instruction_host` ∈ {`claude_md`, `agents_md`, `claude_rule`, `plugin_only`},
```

After:

```
`adopt.instruction_host` ∈ {`claude_md`, `agents_md`, `claude_rule`, `plugin_only`} (the file each of the first three names, and what counts as the section, are R18's, §7),
```

### Edit 3 — §1, revision history

Before:

```
(rev 3.178) → this revision.
```

After:

```
(rev 3.178) → R18 names the instruction host's files: the homes each
`adopt.instruction_host` value names, the heading that is the selftracked
section, and the recogniser's best-effort ceiling
(`r18-names-the-instruction-hosts-files`, §6.2, §7; epic
`plugin-implementation`, story S3, task **#430**)
(rev the next free revision) → this revision.
```

## Code and tests

None change: the text states what `internal/verify/install.go` does. Two
readings the round's fixers made where the specification was silent are
settled by Edit 1 as the code has them: the heading match is
case-insensitive (the round's row I-5), and the instruction file may be
reached through a symbolic link (part of row S-13).

## Status

Accepted on the ruling below; applied 2026-10-03 as revision 3.179 by the
commit that carries this proposal; an independent verifier re-derived it
the same day. Size class: full. Review
tier under `.claude/critic-lenses.md` §0: MEDIUM (a rule's predicate
text), held with story S3's closing round (task **#445**), whose panel
carries both MEDIUM lenses.
Round held:
`docs/research/2026-10-04-445-critic-round-outcome.md`.

## Ratification

Owner ruling of 2026-10-03 on task **#428**, recorded in English by
meaning: the nine forks of round #386 are accepted as recommended — fork
2, option B: the row names the files and the heading form and states the
remaining corners as a best-effort ceiling, as R11's row does; the code is
unchanged. The two readings named under "Code and tests" are not part of
that ruling: the session wrote them down as the code has them and lists
them for the owner's confirmation.
