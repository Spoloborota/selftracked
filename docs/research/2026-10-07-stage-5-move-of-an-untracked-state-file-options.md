# Stage 5's move sentence and an untracked state file — options

Date: 2026-10-07. Facts checked at commit `5d5af4f` (the tree the closing
round of story S4 read). A fork raised by that round and frozen to the
tracker: the sentence is one no ratified text decides, so the round wrote
nothing and this document works the options out for the amendment that
answers the task.

## The fact

- `docs/v0-spec.md:4432` (§9 stage 5): "The move is `git mv` in either
  direction, this stage's act on the adopter's answer".
- `plugin/skills/init-tracker/SKILL.md:264`: `On "root", run git mv
  .selftracked/STATE.md STATE.md (command shown first) and nothing else`.
- Stage 4 is `strk init`, which stages nothing (`internal/scaffold/scaffold.go`
  runs no git command: `grep -n 'exec.Command\|git add' internal/scaffold/scaffold.go`
  prints nothing), and stage 9 is the first commit (`docs/v0-spec.md`,
  stage 9: "the bookkeeping commit is offered").
- On a staged adoption the file stage 4 just wrote is therefore untracked at
  stage 5, and git refuses: in a scratch repository
  `git mv .selftracked/STATE.md STATE.md` printed
  `fatal: not under version control, source=.selftracked/STATE.md,
  destination=STATE.md` and exited 128 (the round's executor, lenses T and K).
- The specification already records the constraint elsewhere,
  `docs/v0-spec.md:676` (history, rev 3.94): "`git mv` needs a tracked
  file".
- The same sentence is silent on a root `STATE.md` that is the adopter's
  own (marker-less) file standing where the move would land; the stage-4
  stop the skill carried for that case was retired by amendment
  `the-state-file-records-its-own-location` (its Rationale: "which retires
  the stage-4 stop the skill carried for it").

## Options

(a) The sentence names both commands: `git mv` for a tracked file, a plain
    `mv` for one not yet tracked (a fresh adoption), with the moved file
    staged by stage 9's commit as every other file the stages wrote. The
    skill's stage 5 runs the same test (`git ls-files --error-unmatch
    .selftracked/STATE.md`) and shows the command it will run. Cost: two
    sentences (spec, skill); no code.
(b) Stage 5 moves nothing on a fresh adoption: the adopter's root answer is
    recorded and the move happens as part of stage 9's commit (`git mv`
    after `git add`). Cost: a stage-9 branch in the skill; the resolver
    (`internal/statepath/statepath.go`) reads the instance's file until the
    commit, so between stages 5 and 9 the root answer is not yet "recorded
    by the file's own location" — against the ruling behind 3.187 (the
    location is the record).
(c) `strk init` takes the root answer (`init --state-root`) and writes the
    file at the root from the start. Cost: a verb flag, a scaffold branch,
    the golden tree; stage 5 then moves only a tracker that predates the
    default — a full amendment of §9 stage 4 and 5 and the adoption skill.

An occupied destination (a marker-less root `STATE.md`): under any option
the stage refuses to overwrite the adopter's own file and asks (the retired
stop, restated in stage 5 itself), since `git mv` and `mv` both overwrite
with no question (`mv` does; `git mv` refuses only without `-f`).

## Recommendation

(a), plus the restated stop for an occupied destination: it keeps the
ruling of 3.187 whole (the location is the record from stage 5 on), costs
no code, and names the one command the adopter runs in each state. (b)
delays the record; (c) is a design the owner did not rule and widens
`init`'s surface, which `init-narrows-to-the-instance` deliberately closed.
