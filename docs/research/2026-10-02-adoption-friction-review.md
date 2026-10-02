# Adoption friction review: defects of the user-scope class across the adopter journey

Date (UTC): 2026-10-02. Status: independent read-only review by a fresh-context researcher, on the owner's
question of 2026-10-02 (by meaning): which other defects of the same kind as the user-scope plugin install
already sit in how selftracked expects to be installed, adopted and used daily. "The same kind" is read as: a
choice that is cheap for the author's own single-writer repository but reaches beyond its intended scope in an
adopter's repository, team or machine. The plugin lifecycle mechanics are not repeated here; "inventory item
N" refers to `docs/research/2026-10-02-plugin-lifecycle-pitfalls.md`, and its verdicts are in
`docs/research/2026-10-02-plugin-pitfalls-adjudicated-a.md` and `-b.md`. The rulings of 2026-10-02
(project-only enablement, the wide exact-pin gate, no `bin/`, one version, triage as fix/accept/verify) are
taken as given. Git counts are as of commit `9a588c1`; tracker counts as of dump `80f763391ff9`.

**Answer.** Five risks are of the user-scope class: (1) the tracker is single-writer by design, but its
committed files collide on every pair of concurrent writes, so any team that uses branches and pull requests
gets a conflict on every pair of PRs that touch the tracker. (2) A `git pull` or `git checkout` that brings a
different dump blocks every later commit, including commits of unrelated code, until someone makes a manual
choice that loses data if made the wrong way. (3) The binary is installed once per machine but migrates the
schema of every tracked repository it touches, at the first session start. That change is committed, so one
person's upgrade forces the whole team to upgrade. (4) The working contract governs all the work an agent does
in a tracked repository, not only tracker work: it tells the agent to stop for the owner, to make bookkeeping
commits and to research forks. That is the author's own process, shipped to every adopter. (5) The pre-commit
hook adds the tracker files to every commit, so tracker churn shows up in code reviews and in history. Its
long lines are hard to review.

## Findings

1. **A single-writer design whose files conflict on every pair of concurrent writes.** Risk: no team that uses
   branches can adopt it. Any two branches that both write the tracker conflict, even when they touch
   different tasks. Evidence: line 1 of the dump carries the counts and a hash of the body (`-- selftracked
   dump schema_version=3 tasks=410 artifacts=92 body_sha256=…`, `.selftracked/dump.sql:1`), so two writes
   always change the same line. `STATE.md:22` "## Recent activity" holds timestamped lines that change on
   every write. Task ids are sequential, so two branches mint the same `#N`. There is no merge driver
   "deliberately" (`docs/v0-spec.md:3693`). The README states the thesis ("sequence tracker writes: one
   branch, one agent, one session at a time", `README.md:109`), but only in a Quick start subsection, after
   the install commands. Web: "Tracked generated files carry fields that change on every regeneration … so any
   two concurrent PRs conflict on the same line" (tons-of-skills issue #1570). Bites: two people, or two
   agents on two branches, or one person with two feature branches. Severity: **high**: it decides whether a
   team can adopt at all, and the README sentence that says so comes after the user has already installed the
   tool. Fix direction: make "one writer at a time" the first statement of who the tool is for. Separately,
   decide whether the header hash and the activity list need to live in tracked text (a regenerate-on-merge
   driver is the usual cure the web sources converge on).

2. **A pull or checkout blocks every commit until a manual choice that can lose data.** Risk: in daily use,
   the gate stops unrelated code commits after an ordinary git operation. Evidence: the pre-commit hook
   refuses when `prime` reports divergence, "this hook chose neither recovery and the choice is yours"
   (`.selftracked/hooks/pre-commit:18-19`). The spec names the trigger, "a `git pull`, a checkout"
   (`docs/v0-spec.md:3613`), and the stakes: "Taking the wrong branch is total loss in exactly one direction"
   (`:3631`). There is no `post-merge` or `post-checkout` hook (only `pre-commit` and `post-commit` are
   tracked under `.selftracked/hooks/`), and no tracker record mentions either. Bites: every teammate after
   pulling another person's tracker writes, and a solo user switching between two branches with different
   dumps. Severity: **high**: the user meets a destructive-choice refusal as a routine step, which is the kind
   of thing that makes people bypass the hooks. Fix direction: when the database holds nothing unsynced (the
   sidecar equals the dump of the commit the user left), `load` is provably safe and could run from a
   post-merge or post-checkout hook. Keep the refusal for the case where both sides hold unique work.

3. **A per-machine binary silently migrates every repository it touches, and the team must follow.** Risk: one
   person's upgrade blocks the rest of the team. Evidence: "the first post-upgrade `prime` (SessionStart)
   migrates" (`docs/v0-spec.md:3847-3848`); the migration re-serializes the tracked dump and is "Automatic, no
   user-facing `migrate` command" (`:3874`). An older binary then meets "a hard exit-2 refusal"
   (`docs/v0-spec.md:3900`). Exit 2 in the pre-commit is reported as "verify did not complete … not bypassable
   as RED" (`.selftracked/hooks/pre-commit:14-15`), so a teammate on the older binary cannot commit until they
   upgrade. Web: the same defect class is a long-running Terraform complaint, "Terraform Plan/Apply should not
   upgrade the terraform state snapshot" (hashicorp/terraform #24271). Bites: anyone who works in several
   tracked repositories, or in a team whose members upgrade at different times. Severity: **high**: a read at
   session start reaches into a shared, committed format without consent, and this is exactly the user-scope
   class. Extends inventory item 8 (rollback): that item covers one machine, this one covers many machines.
   Fix direction: a schema bump in a tracked repository should be an explicit act (a refusal that names the
   command, or a per-repository consent recorded in `config`), not a side effect of `prime`.

4. **The working contract takes over the agent's whole session in a tracked repository.** Risk: adopters find
   that their agent stops, asks and makes commits on work that has nothing to do with the tracker. Evidence:
   new work that advances an active epic "stops for the owner"
   (`internal/scaffold/templates/claude_skill.md:30`), because "Opening one is a **scope change**"
   (`PROMPT.md:147`). Work matching nothing "is said out loud before the first write and the choice put to the
   owner" (`PROMPT.md:153-155`). The skill itself admits this is "how most work arrives"
   (`claude_skill.md:27`). The template rule carries the author's own method, "goes through an options
   research first" (`internal/scaffold/templates/claude_rule.md:18-23`), and requires a commit at the end of
   every session (`claude_rule.md:24`). The contract is 3,713 words, the verb surface is about 50 subverbs
   (`strk help`), and the rule plus state is printed into every session. Web: generated context files "reduced
   task success rates by about 3% on average. They also increased inference costs by over 20%" (Upsun, citing
   arXiv 2601.20404). Separately, Claude Code may "stop and wait for user input" after a hook refusal
   (anthropics/claude-code #24327). Bites: interactive, ad-hoc use, which is most use. Severity: **high**: the
   tracker's process covers more than the tracker's scope, which is the same reach-beyond-scope as the
   user-scope hook. Fix direction: separate the tracker's invariants (verbs only, no raw SQL) from the
   author's governance (owner stops, options research, per-session commits). Ship the second part as an opt-in
   profile chosen at adoption stage 5.

5. **Every commit carries tracker churn, and the churn is hard to review.** Risk: PR diffs and history fill
   with tracker noise, which is the complaint that drove beads users away. Evidence: the hook runs `git add
   .selftracked/dump.sql STATE.md` on every commit (`.selftracked/hooks/pre-commit:23`), including partial
   commits. Here, 574 of 967 commits touch the dump, and 297 (31%) touch nothing else (see Measurements). Dump
   rows are single lines of up to 15,587 characters (the median task row is 858), so a one-note edit shows as
   one 1,844-character line replaced by a 2,424-character one (commit `3d87f31`). That undercuts the README's
   "one deterministic file a human can read in a pull request" (`README.md:33`). The adopter also inherits the
   job "run `git repack` periodically" (`PROMPT.md:434`). Web: "my PR diff was polluted with
   .beads/issues.jsonl changes. Every issue create or close touched the JSONL file" (tiby.fr); "Pre-commit
   runs `bd sync --flush-only` on every commit" (random.qmx.me). Bites: any repository with code review.
   Severity: **medium**: it is annoying and erodes the reason for the git-native review surface, but it does
   not block. Fix direction: a review-friendly projection (one field per line, or a `git diff` textconv), and
   a stated policy for keeping tracker-only commits off feature branches.

6. **Squash merges leave cited commits unreachable, so the full `verify` stays red.** Risk: GitHub's common
   merge mode turns the worklog's evidence red, and the worklog cannot be edited. Evidence: R5 requires every
   cited sha to be "reachable from at least one ref or from `HEAD`", and "Reflog-only survival does not count"
   (`docs/v0-spec.md:3383`). `story done --commits` is written on the branch before merge
   (`claude_skill.md:44-47`); the worklog is append-only and is repaired only by a `--corrects` row
   (`claude_skill.md:48-49`). The project avoids the problem only because it published "WITHOUT squash (owner
   decision)" (task #5 note). Web: "a citation written during branch work pins a sha that will not exist on
   `main`" (GenvidTechnologies plugin issue #403). Bites: squash-merge or rebase-merge repositories, after the
   branch is deleted, in CI and in fresh clones. Severity: **medium**: CI turns permanently red, and the only
   repair is many correction rows. Fix direction: document the merge-mode constraint at adoption, or accept a
   citation that is reachable via the PR's merge commit or the `refs/pull/*` refs.

7. **On release day, the wide exact-pin gate stops all agent work in every tracked repository.** (A
   consequence of ruling 2, not a reopening of it.) Risk: a plugin update that arrives before the binary
   refuses every Bash call, including `npm test` and `git status`. Evidence: the adjudication tells adopters
   to enable auto-update (`2026-10-02-plugin-pitfalls-adjudicated-a.md`, item 2) and to follow `stable`, which
   is fast-forwarded at release (`-b.md`, "Install line and tag scheme"). Ruling 2 refuses all Bash except the
   repair commands while the gate is red. Web: after an exit-2 block, Claude "goes idle, requiring the user to
   manually type 'continue'" (anthropics/claude-code #24327). Bites: every adopter with auto-update on, from
   their first session after each release until they run `go install`; and a teammate who was never told about
   the binary. Severity: **medium**: it is recoverable with one command, but the blast radius is all Bash in
   all tracked repositories, and the agent may stall. Fix direction: the README and the refusal state it ahead
   of time; the SessionStart line names the repair before the first Bash call; releases say "update the binary
   first".

8. **The raw-SQL deny rule blocks the adopter's own SQLite work.** Risk: a rule meant for the tracker's
   database applies to every database in the repository. Evidence: `"Bash(sqlite3:*)"`
   (`internal/scaffold/templates/claude_settings.json:4`) denies every `sqlite3` command. Adoption stage 6
   keeps it as "the `permissions.deny` entry for raw SQL access"
   (`openspec/changes/the-tracker-arrives-as-a-plugin/proposal.md:283`). Bites: any adopter whose product uses
   SQLite, which is common. Severity: **medium**: the agent loses a tool it needs, and the reason is far from
   obvious. This is the user-scope class in miniature. Fix direction: scope the deny rule to `.selftracked/`
   paths, or make it an opt-in at stage 6 with this caveat stated.

9. **No allow rule for `strk`, so permission prompts pile up.** Risk: in default permission mode, every
   tracker write prompts the user, and the contract asks for many writes per task. Evidence: neither
   `claude_settings.json` nor adoption stage 6 (`proposal.md:283-286`) offers a `Bash(strk *)` allow rule.
   This repository's `.claude/settings.local.json` holds none either. Bites: interactive sessions outside auto
   or bypass mode. Severity: **medium**: approval fatigue is a common reason people drop a tool. Not measured.
   Fix direction: offer an allow rule for the read verbs (and optionally the write verbs) at stage 6.

10. **Exit and privacy: tracker text is permanent, and the promise of easy removal is overstated.** Risk:
    trust erodes when "abandoning is deleting it" (`README.md:58-59`) turns out to be a seven-step manual
    procedure (`README.md:167-225`), and anything written into a note stays forever. Evidence: the dump
    publishes notes, `events.detail` and "`edit` old/new-value prefixes that accumulate append-only";
    "redaction tooling is deferred" (`PROMPT.md:438-447`). Removing the tool leaves every dump blob in
    history. Bites: a repository that later goes public, or a team with compliance review. Severity:
    **medium**: it is a reason a team says no at review time. Extends inventory items 25-26. Fix direction:
    make the README claim match the recipe, and state up front, before adoption, that tracker text is
    published permanently.

11. **The tool carries code-execution paths that security reviewers now look for.** Risk: security review
    rejects the adoption. Evidence: activation points `core.hooksPath` at tracked scripts
    (`.selftracked/hooks/pre-commit` is tracked), so a change merged into them runs on every clone that pulls
    it. The plugin-free route commits a SessionStart hook (`proposal.md:283-286`), and the team-enable
    fragment commits a third-party marketplace (`-b.md` item 9). Web: "Claude Code's project-level
    configuration files can act as an execution layer" (securityaffairs); a SessionStart hook in
    `.claude/settings.json` was used to harvest credentials (adversa.ai). Severity: **medium**: each path is
    disclosed somewhere, but nowhere together in one place. Extends inventory items 32-33. Fix direction: one
    "What runs on your machine" section that lists all three, with the chaining alternative for teams that
    forbid tracked hooks.

12. **The invocation journal is on by default and is not disclosed in the README.** Risk: an adopter finds a
    silent per-command log in their repository directory. Evidence: "Every invocation is journalled",
    including "flag names **with their values**" (`docs/v0-spec.md:2938`, `:2967`), so note and title text is
    written to `.selftracked/journal/`. There is an opt-out (`:3034`), but `README.md` never mentions the
    journal. The file-sync exclusion advice names only `db.sqlite*` and the sidecar (`PROMPT.md:171-173`).
    Severity: **low**: the journal is local and gitignored, but discovering it costs trust. Fix direction: one
    README sentence and the journal added to the file-sync exclusion line.

13. **Smaller items that reach beyond scope.** (a) The post-commit hook warns about every production commit
    whose message has no `#NN`, which imposes a commit-message convention on the whole team. Its default globs
    are Go-shaped and silent elsewhere (`README.md:116-121`). **Low.** (b) `STATE.md` defaults to the
    repository root (`proposal.md:196`), although the same proposal promises "Nothing lands in the adopter's
    root uninvited" (`:225`). **Low.** (c) The hook payload is 97% epic goal text: 3,220 of 3,333 bytes for 4
    active epics, about 805 bytes each. With a rule of about 1.8 KB, the 10,000-character cap is reached at
    about 10 active epics. **Low.** This extends inventory item 17, which is already a VERIFY row.

## Measurements

| Quantity | Value | Command |
|---|---|---|
| SessionStart hook payload (current settings hook, hooks active) | 3,333 bytes, 6 lines | the SessionStart `command` from `.claude/settings.json`, run in the root, piped to `wc -c -l` |
| `strk prime` / `prime --json` | 3,333 / 4,527 bytes | `strk prime \| wc -c`; `strk prime --json \| wc -c` |
| Share of the payload taken by epic goal lines | 3,220 bytes over 4 epics | `strk prime \| awk 'NR>1 && /^  [a-z]/{s+=length($0)+1} END{print s}'` |
| Dump size | 1,561,764 bytes, 3,524 lines, 2,113 events rows | `wc -c -l .selftracked/dump.sql`; `grep -c '^INSERT INTO events'` |
| Longest / median task row | 15,587 / 858 characters | `awk '{print length}'` over the dump and its `INSERT INTO tasks` lines |
| Commits touching the dump | 574 of 967 | `git log --format=%h -- .selftracked/dump.sql \| wc -l` |
| Commits touching only dump and `STATE.md` | 297 of 967 (31%); "tracker:"-titled: 41 | `git diff-tree --name-only -r` per commit; `git log --oneline \| grep -c '^[0-9a-f]* tracker:'` |
| Last 100 commits carrying the dump | 73 | `git show --stat` loop over `git log -n 100` |
| `.git` size | pack 8.4 MiB, loose 19.0 MiB | `git count-objects -vH` |
| Pre-commit read steps | `verify --fast` 0.03 s; `prime --json` 0.02 s; full `verify` 0.94 s | `time` on each |
| Working contract | 3,713 words; skill 709 words; rule 1,814 bytes | `wc -w PROMPT.md …`; `wc -c` |

## Not checked

- No live Claude Code session was run: prompt counts per session (item 9), whether the agent stalls on the
  wide gate (item 7), and how the payload renders were all inferred from documents and issues.
- How GitHub renders a 15,000-character changed line in a PR diff was not observed.
- Whether a post-merge `load` is safe in every case (item 2): the condition "sidecar equals the dump of the
  left commit" was reasoned from §8.4, not tested.
- Whether journal flag values are clipped, like `argv` tokens (40 runes), was not determined. Spec §9 and
  §16 were read only around the cited lines.
- Windows, forks of a tracked public repository, and monorepos with several trackers were not examined
  beyond inventory items 12 and 31.
- WebFetch output is model-summarised. Quotes were taken from the summariser's verbatim quotation where it
  gave one; the Terraform item is quoted by its title only.

## Web sources

- https://github.com/jeremylongshore/tons-of-skills-marketplace/issues/1570 — generated fields force conflicts between unrelated PRs (finding 1).
- https://tiby.fr/articles/i-built-a-distributed-issue-tracker-i-didnt-need — beads PR-diff pollution and the sync-branch workaround (findings 1, 5).
- https://random.qmx.me/posts/2026/01/04/on-beads-bloat-and-breaking-points/ — beads: hooks on every commit, invasiveness (finding 5).
- https://ianbull.com/posts/beads/ — "Merge conflicts happen … requires AI in order to work around all its edge cases" (finding 1).
- https://github.com/hashicorp/terraform/issues/24271 — a read operation upgrading shared state forces teammates to upgrade (finding 3).
- https://developer.upsun.com/posts/ai/agents-md-less-is-more and https://arxiv.org/abs/2601.20404 — long context files lower success and raise cost (finding 4).
- https://github.com/anthropics/claude-code/issues/24327 — the agent idles after a PreToolUse exit 2 (findings 4, 7).
- https://github.com/GenvidTechnologies/claude-code-plugin-gvt-dev/issues/403 — squash merge orphans branch-sha citations (finding 6).
- https://github.com/renovatebot/renovate/issues/20246 — pre-commit friction "can stop people from becoming regular contributors" (findings 2, 5).
- https://securityaffairs.com/188508/security/untrusted-repositories-turn-claude-code-into-an-attack-vector.html and https://adversa.ai/blog/claude-code-vulnerabilities/ — repository-carried hooks as an attack vector (finding 11).
- https://github.com/anthropics/claude-code/issues/70460 — SessionStart output over 10,000 characters is cut to a 2 KB preview (finding 13c).
