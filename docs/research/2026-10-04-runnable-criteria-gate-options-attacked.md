# Task #421: the runnable-criteria gate options, attacked

Date (UTC): 2026-10-04. An adversarial re-derivation of
`docs/research/2026-10-04-runnable-criteria-provenance-gate-options.md` ("the first document") for
task #421 (story S4 of `plugin-implementation`). Code facts as of HEAD 620a423; tracker figures as
of dump 74159acf2d98. Reproductions ran in a throwaway tracker under `$TMPDIR/421-probe` with the
`strk` on PATH and git 2.54. Nothing is decided here.

## 1. Facts re-derived

| # | Claim of the first document | Verdict | Evidence |
|---|---|---|---|
| 1 | Both doors share `runCriteria`; `sh -c` from the repository root, inherited env, five-minute timeout | true | `internal/verb/close_conditions.go:44,141`, `internal/verb/criteria.go:42,50-54,513`. No `cmd.Dir` is set; the cwd is the root only because every verb refuses to run anywhere else (probe: `criteria check` from `sub/` exits 1 "no .selftracked/db.sqlite here; a tracker exists at .."). |
| 2 | The stated threat model; section 14 states only the hooks half | true | `internal/verb/criteria.go:44-49`; criteria row, `docs/v0-spec.md:3254` (last sentence); `docs/v0-spec.md:5570-5571`. |
| 3 | The equation holds only where hooks are activated; on other clones a criterion runs "with no per-machine step at all" | true, understated | Activation is local config (`docs/v0-spec.md:1522-1523`). Even `load` needs no act on a fresh clone: the plugin's SessionStart runs `strk load` when `prime` fails (`plugin/scripts/session-start.sh:129-133`), and so does the plugin-free fragment hook (`plugin/skills/init-tracker/settings-fragment.json:38`). Also: `adopt.hooks_mode` is a per-repository dump row (`.selftracked/dump.sql`, `INSERT INTO meta ... 'adopt.hooks_mode'`), so `none` is a team-wide declaration, not a per-clone one. |
| 4 | Provenance is unreadable: no column; `load` restores `events` | true, citation stale | `internal/schema/ddl.sql:64-73`. The cited `internal/load/steps_v2.go:44` is the v2 migration step; the current (v3) door reads `events` through `internal/load/parse.go:58`, written by `internal/dump/serialize.go:99`. |
| 5 | A config row cannot be the switch | true | `strk config ls` prints `adopt.*` from the loaded database; the rows are in the dump. |
| 6 | Untracked instance files have a precedent | true, incomplete | `/instance.salt*` is `.selftracked/.gitignore:9`, `/journal/` is `:16`. Missed: that ignore file is itself **tracked** (`git ls-files .selftracked` lists it), and an ignore line never stops a hostile author from committing the file (`git add -f`; gitignore applies only to untracked files, https://git-scm.com/docs/gitignore). See section 2, B. |
| 7 | The agent reaches both doors; the allow fragment approves `epic close` only, so it runs dump text with no dialog | true interactively, incomplete | `plugin/skills/selftracked/references/PROMPT.md:283`; `settings-fragment.json:29`. Missed: the adoption skill already tells the adopter that this entry executes dump text (`plugin/skills/init-tracker/SKILL.md:379-383`); and under `-p` the answer depends on which file holds the entry (section 5). |
| 8 | R11 computes per-machine liveness via `effectiveHooksDir` | true, incomplete | `internal/verify/r11.go:179`. Missed: it derives the default location from `--git-dir` (`r11.go:183-187`), which is wrong in a linked worktree (reproduced, section 4); and two other textual predicates exist with a different test (`session-start.sh:106`, `settings-fragment.json:38`: `git rev-parse --git-path hooks`, pre-commit only, accepts the `: strk-gate` marker). |
| - | Option C's refusal offers "attesting the criterion through `criteria met` after running the command by hand" | **false** | `criteria met` refuses every runnable criterion (`internal/verb/criteria.go:430-431`). Probe: `criteria met demo 1 --evidence ...` exits 1, code `runnable`, "`criteria check` is its only judge". |
| - | Table: under B a hostile branch can run "nothing until approved here" | overstated | An approved text such as `$ go test ./...` or `$ make test` runs whatever the branch's tests and Makefile now say; a gate on criterion text never covers the code the text invokes. |

## 2. Attacks per option

What every option must face. (a) The covert-channel point, which the first document does not name: a
criterion lives in `.selftracked/dump.sql`, a generated file (1.76 MB here) that changes in every
commit (finding 5, `docs/research/2026-10-02-adoption-friction-review.md:88`), so a planted `INSERT`
is far less visible in review than the same command in a Makefile or a hook script. The real
marginal risk is that, not "a new execution surface". (b) Agent clones already run tracked text:
hooks in a committed `.claude/settings.json` run after folder trust, and under `-p` with no trust at
all ("Used", https://code.claude.com/docs/en/permissions, "What runs before you trust a folder").
(c) Spec clauses every gate touches: the criteria row's threat-model sentence
(`docs/v0-spec.md:3254`), close condition (3) (`docs/v0-spec.md:3307-3309`), section 14
(`:5570-5571`). ADR 0001 lists the criteria threat model among its premises
(`docs/decisions/0001-hostile-clone-filesystem-containment-is-out-of-scope.md:21`). A gate narrows
that premise. It does not reverse the ADR's decision (filesystem containment), and the ADR's own
carve-out language, "verbs an operator runs *without* electing to execute repository state" (`:41`),
fits a gate. So the amendment should cite the ADR. It does not have to supersede it. No accepted ADR
forbids any option.

**A - no gate, the sentence.** Defeat: none needed; a hostile dump change runs on the next `epic
close` anywhere, including through the allow-listed door. Breaks nothing. On refusal: nothing
changes. Clauses: section 14 only. Its honest strength: for the agent population the clone already
executes repository text (point b), and an agent working the loop runs the repo's tests routinely.
Its honest weakness is point (a): nothing closes the low-visibility channel, and a `hooks_mode =
none` team gets no protection. Survives as the baseline. Every other option still needs its
sentence.

**B - per-machine approval record.** Defeats found:
1. *Committed approval file.* The first document puts the record "next to the journal", inside
   `.selftracked/`. A hostile commit can commit that file, holding its own digests (and drop its
   ignore line, since `.selftracked/.gitignore` is tracked). A fresh clone then checks out a
   pre-approved payload. Fix: keep the record in the git directory (`git rev-parse
   --git-common-dir`), which no checkout writes to, and which the worktrees of one clone share.
2. *Bulk approval.* `criteria check --approve SLUG` approves the whole current set. The fresh clone
   is exactly where hostile text arrives, so the bulk habit approves it. Fix: one approval per
   criterion, with the exact text (or its digest, printed beside the text) in argv, so that the
   permission dialog a human sees in manual mode shows the payload.
3. *Agent self-approval.* The approve verb is a Bash call. Keep it off the allow fragment: then
   manual mode prompts, auto mode puts the text in front of the classifier, and bypass mode defeats
   every option alike.

Residual even when fixed: approved texts still run hostile code they invoke (section 1). On an
activated clone a hostile hook edit runs at the next commit anyway, but that edit sits in a reviewed
script, so B still forces the payload out of the dump. Breaks: on a CI clone and in headless `-p`,
nothing is approved, so the run refuses until the CI script approves explicitly. That makes the CI
config the trust point, which is acceptable, but it needs a documented recipe. In a worktree it
shares the record if that record lives in the common dir. The #226 rehearsal (the first tagged
release's adoption rehearsal) builds criteria locally, and `add` auto-approves them. A teammate
approves each runnable text once. Runnable criteria are rare here (1 of 44 criteria, as of dump
74159acf2d98), so the friction is small. On refusal the agent sees exit 1 naming the approve
command; under the contract it should stop and ask (finding 4's open question about how far the
contract binds the agent applies). Clauses: the criteria row (new subverb, refusal), condition (3),
section 14, section 9's instance/layout text (or a git-dir file, which is new ground), help,
goldens, repair matrix. Medium cost.

**C - execute only where the R11 predicate holds.**
- What a hostile branch can do: it cannot flip the predicate on a clean, unactivated clone, because
  local config and `.git/hooks` are untracked. Where `core.hooksPath` points into a tracked
  directory, the branch controls the predicate, but that machine already runs tracked hooks.
- What C protects: on every activated clone (this repository is `hooks_mode = chained`) nothing
  changes, and the covert channel stays open. The SessionStart warning pushes every fresh clone to
  activate (`session-start.sh:107`), so for the typical adopter C protects only the window between
  clone and activation, plus `hooks_mode = none` teams.
- What C breaks:
  - A `hooks_mode = none` team can never close an epic with a runnable criterion. The only exits are
    to activate the hooks it chose not to run, or to `criteria edit` the criterion into prose and
    attest it, which launders a machine check into an owner's word. The spec's own adoption guide
    puts a runnable criterion on the adoption epic (`docs/v0-spec.md:1360-1362`, `:4705-4708`), so
    such a team cannot close adoption.
  - A linked worktree refuses when activation is chained (section 4).
  - Teams on lefthook or the pre-commit framework refuse: their hook file is a generated runner that
    does not contain the path R11 matches (`r11.go:107-108`).
  - CI clones refuse unless the job activates hooks.
- On refusal: the text the first document proposes names an alternative that does not exist (section
  1).
- Clauses: the criteria row, condition (3), section 14, R11's purpose ("advisory... best-effort",
  `docs/v0-spec.md:3469`).
- Verdict: dominated by G (section 3).

**D - a flag on every run.** Defeat: the agent learns the flag. The contract would carry it. Speed
bump, no gate. Defeated, as the first document already says.

## 3. Options the first document missed

- **E - an allow record keyed by the dump's digest** (direnv-style per file,
  https://direnv.net/man/direnv.1.html "direnv allow"). Every commit changes the dump, so every pull
  re-asks, and users rubber-stamp. Dominated by B, which re-asks only when a runnable text changes.
- **F - execute only in the trusted hook context** (`STRK_CALLER=hook`). That variable is an
  environment value anyone sets. Close runs as a verb, not inside a commit, and moving condition (3)
  into the pre-commit breaks the one-transaction close (section 6.4). Defeated.
- **Committed allowlist signed against `instance.salt`.** The salt is per machine
  (`.selftracked/.gitignore:9`), so teammates cannot verify each other's entries. A committed list
  is the attacker's to edit. Defeated. Variant: execute only texts introduced by commits signed with
  an allowed key (`gpg.ssh.allowedSignersFile`). That is real provenance, but it costs git history
  walking per criterion and a team key policy. Dominated by B on cost; worth naming only if the
  owner wants team-level provenance.
- **Vocabulary restriction** (`go test`, `make`, `test -f`). It moves the payload into reviewed
  code, like B, but approved verbs still run hostile code. It is shaped by pilots, against the
  standing "most general contract" principle (`.claude/CLAUDE.md`, "Decision forks"), and must at
  least admit the guide's `test -f` criterion. Dominated by B.
- **Detection only.** A warning when a pull changed a runnable text, in the spirit of section 1.1
  (`docs/v0-spec.md:2034-2036`). Detection after execution is too late for a command, and the agent
  does not stop on a warning. Dominated.
- **G = C or B.** Execute when the hook predicate holds **or** the text is approved, with the record
  in the git common dir. It never refuses where C runs, gives `hooks_mode = none` teams, worktrees
  and hook-manager teams an exit, and keeps today's zero friction on activated clones. It leaves the
  covert channel open on activated clones, as C does. Strictly dominates C.
- **A now, B later.** Ship A's sentence before publication and track B. It is valid only if the
  owner rules that "decide the gate before publication" (`strk show '#421'`, note) can be answered
  "no gate yet".

## 4. The R11 predicate as a gate

R11 is "advisory... best-effort textual detection" with false silence as its stated fail-open
direction (`docs/v0-spec.md:3469`; `r11.go:145-152`). A gate inverts the cost of its errors.

- **False negatives** (legitimate runs refused):
  - *Linked worktree, chained activation.* Reproduced: `.git/hooks/` chained, `git worktree add
    ../wt`. In `wt`, `strk verify` printed `warn R11: pre-commit hook is missing from the effective
    hook location …/.git/worktrees/wt/hooks`, while a commit in `wt` ran the chained hook ("strk:
    staged refreshed dump.sql + STATE.md"). Cause: `gitDirOf` plus `/hooks` (`r11.go:183-187`)
    instead of `git rev-parse --git-path hooks`, which the SessionStart predicate already uses.
  - *Hook managers.* lefthook or the pre-commit framework invoke the counterpart from a config file,
    not from the hook script, and R11 reads only the script (inferred from `r11.go:107-108`; not
    reproduced).
  - *Only pre-commit chained.* R11 requires post-commit too (`r11.go:16`).
  - *Missing git.* There R11 returns an environment error (`r11.go:228-233`).
- **False positives** (runs where no tracked text runs):
  - An executable untracked hook that merely mentions `.selftracked/hooks/pre-commit` outside a
    comment, for example in an `echo` (`r11.go:153-164`). Rare and hand-made.
  - A `#` inside a string before the reference (INV-309, `r11.go:150-152`) goes the other way, a
    false negative.
- **Forgeability:** the predicate cannot be set by a branch on a clone that points hooks at
  untracked locations (section 2, C). That is its one strength as a gate.

Verdict: usable only after the worktree fix and with an exit for the false negatives, which is what
G's approval half provides. As C's sole test it refuses common legitimate setups.

## 5. The allow-list question

- **Interactive session, folder trusted:** yes. A Bash rule "matches the command text Claude writes"
  and "isn't a security boundary around the program" (https://code.claude.com/docs/en/permissions).
  `strk epic close demo` matches `Bash(strk epic close*)`, and the criterion runs as strk's child
  with no dialog. Auto mode's classifier sees the same command string, not the criterion (inferred,
  not verified). Sandboxing, when enabled, "applies only to Bash... commands and their child
  processes" (same page), so a sandbox would contain the criterion. That is a mitigation, not a
  gate.
- **`claude -p`:** it depends on the file. Project `permissions.allow` in a tracked
  `.claude/settings.json` is "Not used" in `-p` (same page, trust table). There `epic close` needs
  approval, and a `-p` call that needs approval is denied (reproduced by group C, run 3,
  `docs/research/2026-10-03-adoption-friction-group-c-contract-and-permissions.md:119`). The
  fragment's default home is `settings.local.json` (`docs/v0-spec.md:4343`; `SKILL.md:376`). That
  file is untracked, and its rules apply once git has run, which `-p` "counts as accepted" (same
  page, "When your local settings file needs trust"). So with the default placement, `-p` runs
  dump-borne criteria with no dialog.
- **Bigger door in `-p`:** hooks in tracked settings files are "Used" in `-p` with the folder never
  trusted, so a hostile edit to the committed SessionStart hook outruns any criterion there.

## 6. Ranking and recommendation

1. **B, hardened.** Record in the git common dir; one approval per criterion with the text in argv;
   `add`/`edit` auto-approve; approve verb kept off the allow fragment; A's sentence restated
   honestly. It is the only option that closes the covert dump channel on every clone. Cost medium;
   friction once per new runnable text per machine, rare here.
2. **G (C or B).** If the owner wants to keep "criteria = hooks" as the model and fill only the
   unactivated gap. It needs the R11 worktree fix first. It strictly dominates C.
3. **A.** Survives as the no-gate choice; disclosure rides #420 (the README "What runs on your
   machine" section) either way.
- C: dominated by G. D, E, F, the vocabulary, the signed lists and detection only: defeated or
  dominated (sections 2-3).

Recommendation: B hardened. G is the fallback if the owner prefers zero friction on activated
clones. The two facts the owner most needs to weigh: (1) under C, a `hooks_mode = none` team cannot
close the adoption epic the guide prescribes, because `criteria met` refuses runnable criteria; (2)
the risk a gate removes is mainly a low-visibility channel. A gated text still runs whatever code it
calls, so no option protects against a hostile branch on a machine that runs its tests.

## 7. Not checked

- No live Claude Code session: the allow and `-p` behaviour is taken from the docs and from group
  C's runs. Whether a changed tracked allow list re-prompts an already-trusted folder, whether the
  Bash tool has a TTY (relevant to a TTY check on approval; precedent
  `internal/telemetry/detect.go:82-87`), and what the auto classifier sees were not verified.
- lefthook and pre-commit framework false negatives are inferred, not reproduced. Windows, bare
  repositories and CI images were not exercised.
- No option was prototyped; costs are estimates. Whether `epic close` with runnable criteria is
  common in agent sessions (journal) was not read.
- The direnv and mise trust models were read from their docs only (mise: path-keyed by default,
  content-bound in paranoid mode, https://mise.jdx.dev/cli/trust.html). direnv's man page states
  only a file-based allow record, not whether an edit revokes it.
