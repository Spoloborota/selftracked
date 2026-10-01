# Change: the working contract says when a link is made

Target: `PROMPT.md` with its scaffold source
`internal/scaffold/templates/PROMPT.md` and its scaffold golden
`internal/scaffold/testdata/golden/PROMPT.md`; the skill
`.claude/skills/selftracked/SKILL.md` with the same two mirrors
(`internal/scaffold/templates/claude_skill.md` and the golden under
`internal/scaffold/testdata/golden/`); and the `rel`/`set-status` verb help
strings (see **Code obligations**). No spec revision (§6.2's `rel` and
`set-status` rows, `docs/v0-spec.md:2953,2957`, state mechanics only and no
when-rule that this text contradicts).

## Rationale

Owner ruling on task **#292**, 2026-09-07, recorded by meaning: the
`task_links` vocabulary stays as specified and the DUPLICATE door stays
as designed (option A of
`docs/research/2026-09-07-duplicate-mechanism-options.md:246-267`); the
zero use of `depends`/`supersedes` and of `DUPLICATE` is an instruction
defect, not a dead capability, so the bump carries a contract change
instead of a schema change — the contract states when each link type is
used. Items 5 and 6 land together as one amendment, sized light by the
ruling and redeclared **full** here for the reason **Status** gives; task
**#299**
(epic `prior-alignment`) measures its effect.

Evidence: `docs/research/2026-09-05-schema-column-usage.md:189-190,204-206`
and `docs/research/2026-09-07-duplicate-mechanism-options.md:117-129`. As of dump
`5b0689593e7a`: 302 tasks, 0 DUPLICATE, 0 `dup_of`; 27 `task_links` rows,
all `relates`, 0 `depends`/`supersedes`/`duplicates` — counted over
`.selftracked/dump.sql` with `grep -c "^INSERT INTO tasks "`,
`grep -c "^INSERT INTO task_links "` and the same greps narrowed by the
status and link-type literals.

## Inline delta

### Edit 1 — `PROMPT.md:223-224` — the `rel` line

Before:

> ```
>   - `rel add <id> <depends|relates|supersedes> <id> [--note N]` ·
>     `rel rm <id> <type> <id>` · `rel tree <id>` · `rel cycles`
> ```

After:

> ```
>   - `rel add <id> <depends|relates|supersedes> <id> [--note N]` ·
>     `rel rm <id> <type> <id>` · `rel tree <id>` · `rel cycles` — the
>     type says which fact is recorded. `depends` is ORDERING: the first
>     id cannot start until the second closes, and `v_ready` honours it,
>     so ordering between tasks is this edge and never `after #NNN` prose
>     in a note. `relates` is context with no ordering. `supersedes`
>     means the newer task replaces the older one's intent; the older is
>     then closed `WONT-DO` or `DONE` in the same pass.
> ```

### Edit 2 — `PROMPT.md:217-218` — the `set-status` line

Before:

> ```
>     note, so pass `--note` (superseded notes survive in the events
>     trail).
> ```

After:

> ```
>     note, so pass `--note` (superseded notes survive in the events
>     trail). When a task turns out to restate an OLDER open task, say so
>     at the moment of discovery — `set-status <newer> DUPLICATE --dup-of
>     <older>`, never a note reading `same as #N`. The canonical is
>     always the older task; `reopen` clears the status and the link.
> ```

### Edit 3 — `PROMPT.md:274-275` — the `DUPLICATE` entry

The two lines are continuation lines of the `**Tasks:**` bullet and carry a
**two-space indent**, which the Before reproduces exactly.

Before:

> ```
>   canonical, which must be an OLDER task — a duplicate never points
>   forward)
> ```

After:

> ```
>   canonical, which must be an OLDER task — a duplicate never points
>   forward; when to reach for it is on the `set-status` line above)
> ```

### Edit 4 — the other two copies of `PROMPT.md` — the same three spans

The scaffold source `internal/scaffold/templates/PROMPT.md` is
byte-identical to `PROMPT.md` at HEAD (`scripts/check-installed-copies.sh`
pairs them) and takes Edits 1-3 verbatim; the scaffold golden
`internal/scaffold/testdata/golden/PROMPT.md` is **regenerated**, not
hand-edited — `go test ./internal/scaffold -update-golden`
(`internal/scaffold/scaffold_test.go:22`).

### Edit 5 — `.claude/skills/selftracked/SKILL.md:39-41` and its two copies — the skill points at the when-rule

The skill carries the working loop and no verb catalog, and its posture is
to point at the contract rather than restate it (amendment
`the-skill-points-at-the-contract-for-divergence`); one sentence keeps that
posture and sends the reader to the lines Edits 1-2 write. It is added at
the end of step 3, after the paragraph that already sends the reader to
`PROMPT.md` — the skill has no sentence sending the reader there *for
verbs*, so this is the nearest same-purpose anchor.

The installed copy and the scaffold source
`internal/scaffold/templates/claude_skill.md` are byte-identical and paired
by `scripts/check-installed-copies.sh:36`; both take the edit, and the
scaffold golden `internal/scaffold/testdata/golden/.claude/skills/selftracked/SKILL.md`
is regenerated with the same `-update-golden` run.

Before:

> ```
>    until you have read PROMPT.md's "When a verb refuses because the epic
>    is closed": it holds the closed list of what stays open after a close,
>    and that list has one home.
> ```

After:

> ```
>    until you have read PROMPT.md's "When a verb refuses because the epic
>    is closed": it holds the closed list of what stays open after a close,
>    and that list has one home. The contract's `rel` and `set-status`
>    lines say WHEN a link or a DUPLICATE is recorded; read them before
>    writing "after #NNN" or "same as #N" into a note.
> ```

### Code obligations

Named, not written; no Go is written in this proposal.

- `internal/verb/relations.go:37` — `rel add`'s `Usage` string keeps its
  signature and gains one clause naming the when-rule: `depends` is
  ordering (`v_ready` honours it), never `after #NNN` prose in a note.
- `internal/verb/tasks_status.go:23` — `set-status`'s `Usage` string gains the
  matching clause: a task restating an OLDER open task is `DUPLICATE
  --dup-of <older>`, never a note reading `same as #N`.
- `internal/scaffold/content_test.go:176-181` — the `SKILL.md` block of
  `TestGeneratedContentAssertions`'s inventory gains one row asserting the
  new sentence's load-bearing fragment (the whitespace-normalised
  `` `rel` and `set-status` lines say WHEN ``), so a paraphrase cannot ride
  a regenerated golden.
- Gates to re-run: `make build`, `make vet`, `make test`, `make lint`,
  `make check-copies`; `make gates` is the superset.

## Status

Drafted 2026-09-07; size class **full** (under the 16,384-byte cap).

**The class is redeclared here.** The owner labelled items 5+6 *light* on
2026-09-07; `openspec/README.md`'s misclass rule applies over that sizing,
because the applying commit touches the scaffold template
`internal/scaffold/templates/claude_skill.md` (`go:embed` content compiled
into the binary), the golden fixtures regenerated beside it, and the `rel`
and `set-status` verb help strings — code and tests, which the README calls
a misclass for a light proposal. Drafted at the class that rule gives; **the
owner is asked to confirm the class at ratification**, the sizing being the
one part of the ruling this proposal does not follow.

Review tier: FULL, the tier the class carries; round held:
`docs/research/2026-09-16-r5-critic-round-outcome.md`. Task **#299** (epic
`prior-alignment`) measures the rule's effect.

Pack order: 8 of 8, applied after `r13-watches-the-standalone-task`. No
earlier pack member edits `PROMPT.md:217-218`, `:223-224` or `:274-275`, or
the skill, so every Before is the text those files carry today. This
proposal rides **no** schema version: the pack's bump to 3 carries no edit
from it.

**ACCEPTED 2026-09-08; applied** (the code in batch B6 of task #344,
2026-10-01; the when-rule clauses sit in the two help pages' notes, the
usage string being the §6.2 signature since spec 3.146). Corrected by R5
on 2026-09-16 under that ratification.

## Ratification

Owner ruling 2026-09-08, by meaning: ratified as drafted, in pack order. Class confirmed full: the code obligations touch two usage strings and a scaffold test, so light is excluded by the misclass rule.
