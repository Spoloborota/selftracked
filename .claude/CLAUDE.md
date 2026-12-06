# Working in this repository

selftracked is a local-first tracker for small AI-agent crews: a SQLite
database, a Go CLI (`strk`) with a fixed verb set, and a deterministic SQL
dump tracked in git. The project tracks itself in `.selftracked/`; the
session-start hook prints its state, and the working loop is the skill
`/selftracked:selftracked`.

## Where things are

- `docs/v0-spec.md` — the specification, the single authoritative
  description of v0. It is large and has no table of
  contents: `grep -n '^## ' docs/v0-spec.md` lists its sections; read the
  ones your change touches.
- `docs/decisions/` — accepted ADRs, including the ones that say a thing is
  deliberately not done. A finding that contradicts one is a proposal to
  supersede it, not a fix.
- `docs/research/` — dated evidence; the spec's decisions cite it.
- `strk paths ls` — where a new file goes. Anything private goes under
  `work/local/` (gitignored).

## Non-negotiables

1. **The spec is authoritative.** A deviation from it is a change proposal
   under `openspec/changes/<name>/`, written before the deviating code
   lands — never a code comment, a task note or a silent choice; an
   approval given in conversation is not an amendment. The format
   and the size class are in `openspec/README.md`, read when a proposal
   is drafted. A wording-only edit of the spec — one that alters no
   rule, threshold or criterion — needs no proposal: its commit message
   says what changed, and the revision history gets a line.
2. **Added scope is accounted for:** it gets a tracker record, and scope
   the spec did not ask for also gets an amendment.
3. **Done means a command exited 0** and the tracker carries the command
   and its result (worklog `gate`, criteria `evidence`). An agent's
   assertion is not evidence.
4. **The implementing agent never edits its own stage's scope or
   definition of done.** Those changes travel the amendment flow.
5. **Critic rounds run on the owner's word,** over the changes accumulated
   since the last one, through the installed `critic-ledger` plugin; the
   lenses this repository adds are in `.claude/critic-lenses.md`. A review
   reports and does not fix. A privacy or security finding is dismissed
   only by the owner.
6. **Commit freely, without asking; never push.** Publishing is the
   owner's act alone.

## Avoid over-engineering: a change answers a proven problem

Work the owner requested gets the smallest solution that meets the
request. Work nobody requested — a fix, a guard, an option, a rule; a task
a session filed itself is no request — starts only when all three hold,
checked in this order:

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
The rule excuses no red gate, no unmet criterion and no defect in the
change being delivered. A finding of a critic, a verifier or a researcher
passes the three steps before it is fixed. A proven problem that is left
is recorded in the tracker with the fact that would reopen it.

## Decision forks

What is the owner's to decide is in their user-level instructions; everything
else the session decides and reports in one line. This repository adds to
the owner's side:

- a new schema version; removing a shipped verb, flag, exit code or
  `--json` field, or changing what it means. Adding one that leaves every
  shipped behaviour as it was is yours.
- The owner's decision is recorded as a tracker note `PO: …` before work
  on it starts.

Principles the owner already ruled:

- prefer the most general contract over one shaped by a single pilot;
- facing an ambiguous corpus, refuse and ask the author rather than guess;
- a guard is a mechanical restriction — a hook that refuses, a gate, a
  build dependency — never a sentence an agent is expected to obey; name
  the gap it cannot reach; a risk accepted instead of fixed is written
  into the documentation an adopter reads;
- the tracker has no adversary: where a hardening against a hostile local
  process costs function, recommend removing it or not adding it (refusals
  that cost nothing stay); the call is the owner's;
- a design fork about verbs, relations, statuses or output is weighed
  against how GitHub Issues, Jira and Linear do it;
- before a command, flag or stored value is added or renamed, measure with
  the scenario harness (`test/prior/`) what models try to type for it.

## Talking to the owner

The owner reads the chat and does not run commands to look things up: a
tracker record, document or rule named to them comes with a plain sentence
on what it is and why it matters here.

## Conventions

- Everything committed — documentation, code, comments, commit messages,
  quoted decisions — is in English. An owner's ruling given in another
  language is recorded in English by meaning, never pasted verbatim.
- Tracked text never describes what is kept local or what was removed for
  privacy: an ignore-file comment names only the class of the ignored
  path, and a commit or document that removes something does not say what
  it removed. A commit message may carry a harness's attribution lines.
- Tracker verbs run before the commit they belong to, so the pre-commit
  hook folds the refreshed dump into it; a bookkeeping-only commit is for
  what remains at session end.
- Experiments run on a scratch tracker, a binary built outside `bin/` or a
  copy of the repository, under `"${TMPDIR%/}/<name>"`.
- A commit that changes no Go, test, script, hook or `Makefile` file and
  nothing under `plugin/` is proven by `make check-prose`; code and a
  story close are proven by the full `make gates`.
- `make build`, `make test` and `make gates` rebuild the repository's own
  `strk` binary, which hooks call when it is on `PATH`. While a
  schema-version bump is uncommitted, validate it with plain `go build`
  and `go test` only, make no tracker writes, copy the tracker's database
  aside before the migrating call, and let the live tracker migrate once,
  inside the bump's own commit.
