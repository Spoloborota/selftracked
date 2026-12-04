# Working in this repository

selftracked is a local-first self-tracking system for small AI-agent crews:
a SQLite database plus a Go CLI with a fixed verb set, a deterministic SQL
dump tracked in git, and a path dictionary. The project is self-hosted:
`.selftracked/` tracks it, and `strk prime` (or `.selftracked/STATE.md`) says how
far it has got. Revision numbers are deliberately absent from this file:
each document states its own.

## Read these before doing anything

| Artifact | What it is |
|---|---|
| `docs/v0-spec.md` | The specification: the single authoritative description of v0. |
| `strk prime` / `.selftracked/STATE.md` + the agent contract | The living project state and the working contract — read first in every session, update the tracker last. The contract is the plugin's `plugin/skills/selftracked/references/PROMPT.md`, loaded by `/selftracked:selftracked`. |
| `docs/research/` | The evidence base. Every design decision in the spec cites a document here. |
| `docs/decisions/` | Accepted ADRs, including the ones that say a thing is deliberately *not* done. A finding that contradicts one is a proposal to supersede it — the amendment flow, not the fix flow. |

## Non-negotiables

1. **The spec is authoritative.** A deviation from `docs/v0-spec.md` is
   written as a change proposal under `openspec/changes/<name>/` and
   reviewed before the deviating code merges — never as a code comment, a
   task note or a silent choice. An approval given in conversation is not
   an amendment: the proposal exists first, the code lands after. One
   change is one directory holding exactly one `proposal.md` with four
   parts: **rationale** (why, with evidence cited to file and line),
   **inline delta** (the exact before/after text of every edit, in the
   proposal itself, no parallel tree), **status** (accepted / applied, and
   the review tier), **ratification** (the ruling, quoted and dated: the
   owner's, or for a deviation of the session's scope the session's
   delegated ruling with its evidence — "Decision forks").
   No `tasks.md`, no `design.md`; tracking lives in `.selftracked/`, never
   in the change directory. A proposal declares its size class before the
   edit and names it in the applying commit's title; the two classes and
   their caps are in `openspec/README.md`, read when a proposal is
   drafted, before its review round opens and before it is applied.
   Evidence lives under `docs/research/` and is cited, never restated.
2. **Every obligation is accounted for.** Added scope needs a tracker record
   (story, task or criteria row) and, if the spec did not ask for it, an
   amendment whose applier re-walks the affected obligations.
3. **Done means a command exited 0**, with the evidence in the tracker
   (worklog `gate`/`review`, criteria `evidence`) and re-run by a
   fresh-context reviewer. An agent's assertion is not evidence.
4. **The implementing agent never edits its own stage's scope or definition
   of done.** Those changes travel the amendment flow.
5. **Reviews report, they do not fix.** Read-only, evidence-cited, no
   proposals; privacy and security findings, and spec deviations of the
   owner's scope ("Decision forks"), are ratified by the owner. The
   installed `critic-ledger` plugin is the only critic procedure
   here (the owner's user-level CLAUDE.md names what it leaves to the
   owner). Which round a change gets follows the riskiest object class it
   touches, and the lenses this repository adds to every round are in
   `.claude/critic-lenses.md` (§0 tiers, §1–2 lenses; ADR 0003).
6. **Commit freely, never push.** Publishing is the owner's act alone: never
   run `git push`, never suggest a workflow whose next step is one.

## Avoid over-engineering: a change answers a proven problem

The first question about any solution is whether it is over-engineered.
Work the owner requested is not re-argued, but it gets the smallest
solution that meets the request. Work the owner did not request (a fix, a
guard, an option, a rule; a task a session filed itself is no request
until the owner orders it) starts only when all three hold, checked in
this order:

1. **It happens.** It occurred, or a command reproduces it from a state
   that ordinary use reaches. "Could happen" and a reading of the code are
   leads to check, not problems.
2. **It matters here.** Name who meets it among the users the project has
   or will have at its first release, how often, and the worst outcome:
   lost for good, recoverable from git or disk, or an inconvenience.
3. **Fixing it beats leaving it.** Compare leaving it, removing the
   function that causes it, and the smallest fix. A fix costs everything
   kept afterwards: code, tests, spec sentences, messages, new states. On
   a tie it is left.

Permanent loss or silent corruption of data, a security hole and a privacy
leak are not dismissed for being rare: any state the program or outside
input can produce counts for step 1, and the fix is the smallest one.
Dismissing a security or privacy finding stays the owner's.

The rule excuses no red gate, no unmet criterion, and no defect or missing
test in the change being delivered. Every other finding of a critic, a
verifier or a researcher passes the three steps before it is fixed; a
critic round's contract lists a situation as ordinary use only with the
fact behind it.

The owner gets a proposal or a question only with the result of this check
in it. The check comes before "Decision forks" and replaces neither it nor
the non-negotiables. A proven problem that is left is recorded as a
ruling, with the fact that would reopen it.

## Decision forks

Who rules on a fork and how the session rules on its own is the owner's
user-level rule ("Decision forks" in the user-level CLAUDE.md and the rule
document it points to). This repository adds:

- **Concrete cases of the owner's scope here:** a new schema version, and
  a shipped verb, flag, exit code or `--json` field (the rule's published
  interface).
- **The record** of a session's ruling is a tracker note "Ruled by the
  session on the owner's delegation (<date>): …", never under the owner's
  `PO:` prefix.
- **Experiments** run on a scratch tracker, a binary built outside `bin/`
  or a copy of the repository, all under `"${TMPDIR%/}/<name>"`.
- **The options research** is a dated document under `docs/research/`,
  each claim cited `file:line`.
- **Standing principles** the owner already ruled:
  - prefer the most general contract over one shaped by a single pilot;
  - facing an ambiguous corpus, refuse and ask the author rather than
    guess;
  - a guard is a mechanical restriction — a hook that refuses, a gate, a
    build dependency — never a sentence an agent is expected to obey; name
    the gap it cannot reach; a risk accepted instead of fixed is written
    into the documentation an adopter reads;
  - the tracker has no adversary: where a hardening against a hostile
    local process costs function, the recommendation is to remove it or
    not add it (refusals that cost nothing stay), and the call is the
    owner's;
  - a design fork about verbs, relations, statuses or output is weighed
    against how GitHub Issues, Jira and Linear do it, beside the
    mechanical test; naming waits for the prior-alignment epic's audit.
- **Batched mode** (the owner's choice per epic): the forks of the owner's
  scope are put to the owner in one sitting, still one after another, and
  an amendment counts as accepted when an independent verifier returns
  ACCEPTABLE and the text follows the ruled option.

## Talking to the owner

The owner reads the chat and does not run commands to look things up. A
tracker record named in a chat message — a task `#NN`, a story, an epic —
never appears as a bare identifier: each mention carries, in the same
message, one or two plain sentences on what the record is about and why it
matters here. The same holds for a document, a rule id or a finding id
named to the owner.

## Conventions

- Everything committed — documentation, code, comments, commit messages,
  quoted decisions — is in English. An owner's ruling given in another
  language is recorded in English by meaning, never pasted verbatim.
- A file goes where the path dictionary says (`strk paths ls`);
  anything private goes under `work/local/` (gitignored). Results of
  research, review and analysis are dated documents under `docs/research/`,
  not conversation.
- Tracked text never describes what is kept local or what was removed for
  privacy: an ignore-file comment names only the class of the ignored path,
  and a commit message or document that removes something does not say
  what it removed. A commit message may carry a harness's attribution
  lines (a co-author trailer, a session link); they transfer no
  responsibility for the work.
- Tracker verbs run before the substantive commit they belong to, so the
  pre-commit hook folds the refreshed dump into that commit; a
  bookkeeping-only commit is for what remains at session end.
- A worklog `gate` or `review` entry cites the file that holds the
  evidence (a dated document under `docs/research/`, or a round's dated
  outcome document under the same directory) rather than restating it.
- Durable documents never duplicate state a verb or `STATE.md` can print;
  numbers quoted from the database carry an `as of dump <sha12>` anchor;
  dates come from the clock or git, never from a session's narrative. The
  full authoring rules are in the agent contract (spec §9).
- `make build`, `make test` and `make gates` rebuild the repository's own
  `strk` binary, which hooks call when it is on `PATH`. While a
  schema-version bump is uncommitted, validate it with plain `go build`
  and `go test` only, make no tracker writes, copy the tracker's database
  aside before the migrating call, and let the live tracker migrate once,
  inside the bump's own commit.
