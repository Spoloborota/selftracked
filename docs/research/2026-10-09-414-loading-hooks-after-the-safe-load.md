# #414: the loading hooks after the safe load

Date: 2026-10-09. Task #414, epic `plugin-implementation`, story S5.
Question: once a divergence names the safe load (option B, spec revision
3.202), is option A — scaffolded `post-merge` and `post-checkout` hooks
that run `load --force` themselves when it is safe — still worth
building?

## 1. Answer

Recommended: defer A until the journal shows it is needed. B already
turns the common case (a pull or a branch switch whose database is all
in a commit) into a refusal that names one command and says it loses
nothing; A would save typing that command, in clones that activated the
hooks, at the cost of two more generated hooks across every surface that
names the hook set. The journal records each `diverged` refusal (§6.1),
so how often the command is typed can be counted before A is built.

## 2. Options

| Option | What changes | Cost | What remains |
|---|---|---|---|
| A as ruled | `post-merge` and `post-checkout` load when the database is in the previous `HEAD`'s commit and, for a true merge, the local side wrote nothing since the fork (finding 2's exact condition) | 1.5-2.5 days by the finding's estimate; the hook set is named in R11 (`internal/verify/r11.go`, `hookNames`), init's activation and chaining recipe (`internal/scaffold/activate.go`, `scaffold.go`), the adoption skill (`plugin/skills/init-tracker/SKILL.md`, five mentions of `post-commit`), the README and 13 spec lines; two more scripts run on every merge and checkout | Nothing runs for `reset`, `stash` or a conflicted merge (B covers those), nor in clones without activated hooks |
| Drop A | Nothing | None | The operator types `strk load --force` when a refusal names it |
| Defer A on evidence | A task records the trigger: build A when the journal shows `diverged` refusals that name the safe load recurring | A count over the journal | As "drop A" until the trigger fires |

## 3. Why deferral and not dropping

The ruling of 2026-10-03 accepted A, and dropping it would reverse an
owner decision on a session's judgement. The owner's rule of 2026-10-07
(a fix proves its risk is real and matters first) is what the deferral
applies: the friction A removes is now one named, safe command, and its
frequency is measurable from the journal this project already keeps.

## 4. Not checked

How often a divergence arises in practice: this repository works on one
branch, so its own journal cannot answer it; a team adopter's would.
