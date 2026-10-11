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

## Decision forks

The research-first rule is the owner's user-level CLAUDE.md ("Open questions
and decision forks"). For the session's scope below, this section overrides
two of the owner's user-level rules: that a surviving trade-off goes to the
owner, and that an "acceptable" call is the owner's ("Skeptical mode"), for
an accept-and-document or WONT-DO verdict on a fork of the session's scope.
A red result is still never called acceptable.

**The owner's scope.** The owner rules on:
- what the product is for, whom it serves and what it promises them;
- a new general principle of the product or of the working process, or a
  change to one; enforcing a principle already ruled is the session's;
- a step that is costly to reverse: a new schema version or data
  migration, a published format, dropping a shipped verb, flag, exit code
  or `--json` field or changing what it means or does, the distribution
  channel;
- privacy, security and publication;
- a fork that turns on what only the owner knows: their plans, other
  projects, users, money or time;
- removing or weakening the scope, acceptance criteria or gating
  thresholds of any stage, and any change to those of a stage the session
  itself is implementing (non-negotiable 4);
- a change to a rule the owner ruled on (one whose text, ratification or
  tracker note quotes an owner's ruling), when no owner's ruling chose the
  option.
An item of this list stays the owner's inside an owner-ruled step unless
that ruling settled it. When it is unclear which side a fork falls on, it
is the owner's. The session never rules on where this line lies: the two
lists change only by the owner's word.

**The session's scope** is every other fork and blocker, in autonomous runs
as in conversation: how an owner-ruled step is carried out, adding a code,
flag, field or message that leaves every shipped behaviour as it was, file
layout, tooling, tests and bookkeeping, and the accept-and-document or
WONT-DO verdict on a fork of its own scope. It does not put these to the
owner. A blocker ruling ends in one of three ways: its cause is fixed (as
an item of its own when the blocked item did not create it, the blocked
item's hunks saved outside the tree meanwhile); the item is parked with
the fact that would unblock it named as its trigger; or, when the cause is
of the owner's scope, a question to the owner. A blocker that comes back
after its cause was fixed parks the item. No ruling turns a red gate or a
NOT ACCEPTABLE verdict green or stands in for a verdict a verifier did not
give, and the autonomous-run skill's "Never" list stands.

**How the session rules.** Every ruling is a tracker note "Ruled by the
session on the owner's delegation (<date>): …", never under the owner's
`PO:` prefix. It says why the fork is of the session's scope, what was
chosen, the evidence and how to revert it. A fork that is forced (by code,
an accepted ADR or an earlier ruling) or obvious (the best option on all
of: closer to the goal, fewer future owner decisions, cheaper, easier to
revert) is recorded with the fact that forces it or the comparison. Any
other fork is ruled in four steps:
1. Research: one fresh researcher per question, briefed with the question
   and the options and never the session's preferred answer. It works the
   question out against code, data, history, earlier rulings and the
   model's priors, and tests each option where it can — a scratch tracker,
   a binary built outside `bin/`, a copy of the repository, all under
   `"${TMPDIR%/}/<name>"`; an option it cannot test says why. A claim an
   experiment can settle is settled by one, and before it runs the
   researcher writes down which result would refute the option. "Is the
   risk real, how often, how bad" comes before "how to fix"; a verdict
   that leaves a problem as it is (accept and document, WONT-DO) names the
   check that could have shown the problem matters, and that check's
   result.
2. Attack: a second fresh agent, given the question, the options and the
   evidence document's commands and results, judges whether each
   experiment can actually decide its claim, looks for a better option,
   and names what the research left unchecked. It reports what it ran
   itself; a verdict with nothing run is a re-read and does not count as
   the attack.
3. Re-derive: the main loop re-runs the decisive evidence itself — the
   reproduction, the count or the diff — and never accepts an agent's word
   that a command ran or passed. A conclusion it cannot re-derive is not
   ruled on and goes back to research once; if it is still undecided, the
   fork is parked with the evidence that would decide it named as its
   trigger, and the work that does not depend on it goes on.
4. Verify: before the commit, an independent verifier — a fresh agent,
   not the attacker — given the notes and the evidence but not the
   session's reasoning, checks every ruling note of the item, forced and
   obvious ones included, and the side of the line each names. A claim
   that outruns the evidence is corrected. A ruling that a later fact
   contradicts is reopened, not defended.
The owner learns of these rulings from the next report, one plain line
each, never as questions.

**What reaches the owner** arrives researched, one question at a time, in
plain words, without task numbers, hashes or option letters: what it is
about, what is at stake, the options with their consequences, and the
recommendation with its reason.

The options research is a dated document under `docs/research/`, each claim
cited `file:line`. Two standing principles are already given: prefer the
most general contract over one shaped by a single pilot, and facing an
ambiguous corpus, refuse and ask the author rather than guess. In batched
mode (the owner's choice per epic) the forks of the owner's scope are put
to the owner in one sitting, still one after another, and an amendment
counts as accepted when an independent verifier returns ACCEPTABLE and the
text follows the ruled option.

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
