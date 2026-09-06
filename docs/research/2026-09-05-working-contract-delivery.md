# Research: does the working contract (PROMPT.md) reach the agent, and what delivery mechanism would help?

Date: 2026-09-05. Part of epic `process-review`, story S7. Read-only
research: no database mutation, no hand-edited tracked files, no tracker
write verb was run to produce this document.

## Question

`PROMPT.md` is the generated working contract every agent session is
supposed to read before using the tracker's write verbs. Does it actually
reach the agent in real sessions, in time to matter, and if not, what
delivery mechanism would make its rules effective?

## Data set

The session-transcript store nominally holds 13 session records for this
project. **6 of the 13 are not analyzable** — they are short pointer
records with no message or tool-call history (each read in full and
confirmed empty of content, not skipped on assumption). The usable data
set is **7 real sessions**, spanning 27 days (2026-08-09 to 2026-09-05,
timestamps from the transcripts) — roughly **1.8 sessions/week**. Session
identifiers below are anonymized (S1-S7); none is quoted in full anywhere
in this document.

## Method

For each session: the first point a tool call genuinely touched
PROMPT.md's text (a full-file read, or a `grep`/`sed`/`head`-style partial
excerpt — a bare filename mention inside a written document does not
count), the first tracker write-verb invocation, whether a full read ever
happened, and whether the tracker's companion Skill was invoked. Separately,
every tracker command whose result carried the harness's own error flag was
classified as a syntax guess the contract documents, a legal-state error
(a transition or precondition refused by the tool), or other/ambiguous;
false positives caused by unrelated shell-quoting artifacts inside chained
commands were identified and excluded (3 of 14 flagged cases — see
Limitations).

Numbers from the tracker database are anchored `as of dump 7d352f916623`.

## Delivery table

| Session | First genuine contract touch | Full read ever? | First write verb | Write verbs before touch | Companion-skill invoked? |
|---|---|---|---|---:|---|
| S1 | before first write | never | yes | 0 of 23 | no |
| S2 | **after** first write (≈89% into the session) | never | yes | **17 of 17** | yes |
| S3 | before first write | never | yes | 0 of 6 | yes |
| S4 | before (no write verbs ran) | never | — | 0 of 0 | no |
| S5 | never touched | never | — | 0 of 0 | no |
| S6 | never touched | never | — | 0 of 0 | no |
| S7 | before first write | never | yes | 0 of 9 | no |

**Headline**: the contract was **never read in full, by any method, in any
of the 7 sessions** — every genuine touch was a partial excerpt. One
session (S2) ran its entire write-verb sequence (17 commands) before ever
touching the contract, at roughly the 89% mark of that session. The
companion skill, whose own description says to invoke it at the start of
any work session, was invoked in only 2 of 7 sessions.

## Cost of non-delivery

Excluding 3 confirmed false positives (a shell-quoting artifact from an
unquoted separator inside a chained command, which fails the whole chain
independent of whether the tracker command in it succeeded), 11 tracker
commands returned an error in this data set: **7 classified as a guessed
syntax the contract documents**, **2 as a legal-state error** (a
transition the tool refused), **2 as ambiguous** (the failure may be in a
downstream step of a chained command, not the tracker command itself).

Representative, cleanly attributable cases, each with the exact contract
line that documents the correct form:
- A multi-argument `show` call, where the contract's verb catalog
  documents a single-reference signature only.
- A `story start` call using a single combined reference where the
  contract's catalog documents two separate positional arguments.
- Two `list --status` calls using invented status names, where the
  contract's status-vocabulary section names the exact allowed set.
- A `story start` on a story that had not yet been readied, where the
  contract's story-state diagram names the required order but does not
  spell out the per-verb precondition explicitly.

Two further cases are **genuine documentation gaps**, not agent error: one
verb's flag list does not state that certain flags apply only to one
reference type, and a path-construction rule for one linking verb is
under-specified relative to what a class-scoped path actually resolves
against. No delivery mechanism fixes a documentation gap — only a content
change does, and that is out of this story's scope.

**8 of the 9 clean/borderline errors happened after some partial touch
in the same session** that simply didn't happen to cover the relevant
line — six different sections of the contract are implicated across the
observed errors, not one section the agent kept missing.

## What the project has already settled

- The session-start hook that primes the agent's context prints only
  backlog/epic counts — it names none of the write-verb rules (confirmed
  by both a live run and the specification's own description of the three
  branches it can take).
- A companion rule file loads mechanically every session and carries a
  handful of the same rules (the raw-SQL ban, an owner-decision escalation
  rule, a bookkeeping-commit reminder) — but it is deliberately short and
  does not carry the verb catalog or status vocabulary.
- The companion skill file points at named sections of the contract by
  name; it does not embed their text.
- The specification records a directly relevant precedent: a paragraph
  proposed for addition to the generated contract, warning about an
  unrelated misconfiguration, was **declined** with the stated reason that
  static prose in a file "must be re-read to work," and that under one
  distribution design being evaluated for this project the file "leaves
  the adopter repository" entirely. The chosen alternative in that case
  was to print the warning directly from the session-start hook, ahead of
  the routine priming call, rather than adding it to the contract text.
  The specification also documents, as a measured fact about the current
  harness, that plain text printed by a session-start hook (not shaped
  like the hook's structured JSON protocol) is added to the session's
  context on a successful exit, and that this delivery is unconditional
  and repeats on every hook firing (start, resume, and after each context
  compaction) — a fact this research treats as already established, not
  re-derived.
- The generated contract file's exact wording is pinned, phrase by phrase,
  by an automated test tied to specific past decisions. Any option that
  changes what the file *contains* is a content change requiring the
  project's full review process, independent of which delivery mechanism
  is chosen.
- The project's practice, twice observed, has been to keep the routine
  priming verb's own output unchanged and instead add delivery-relevant
  text in the hook script that calls it — never inside the verb.

**What this settles**: doing nothing has a measured, non-zero cost, and
relying on the contract's prose alone to reach the agent reliably is
something this project has already ruled against once, in a structurally
identical situation. It does **not** settle which specific mechanism
should replace the status quo.

## Options, measured

| Option | What it delivers | Cost per session (approx., bytes/4) | Needs the full review process? | Errors it would have prevented |
|---|---|---:|---|---|
| Leave as is | nothing extra | 0 | no | 0 |
| Session-start hook prints one contract section | that section's text, on every hook firing (≈6.9 firings/session observed) | ≈2,400–7,200 tokens, depending on section chosen | only if adopted for every future repository via the install step; a one-off local change is smaller | 0 (small section) to most of the 7 clean syntax errors (larger section) |
| The priming verb itself prints a digest | similar text, similar cost | similar to above | very likely yes — breaks the project's established "priming verb stays unchanged" pattern | same as above |
| A memory-file import of the whole contract | the entire file, once per session start | ≈5,200 tokens every session | no change to the generated file's content, but a real ongoing cost | most of the 9 clean/borderline errors (documentation gaps excepted) |
| A pre-command gate on tracker write commands | a refusal (with an explanatory message) the first time a write is attempted without having read the contract | near zero until the first write attempt, then just the message text | only if adopted for every future repository; a one-off local addition is smaller | the write-before-read pattern specifically (would have caught the 17-command run) |

The pre-command gate's *refusal* capability is independently confirmed:
this exact repository already runs a working example of the same
mechanism (blocking specific tracker commands before they execute, for an
unrelated safety reason). Its more ambitious form — silently injecting the
relevant contract text rather than refusing — is not confirmed possible
for this hook type by the current tooling's own documentation.

## Ranking

1. **A pre-command gate that refuses the first tracker write of a session
   until the contract has been read** — cheapest, independently confirmed
   as mechanically possible, fires exactly once per session at the moment
   it matters, and does not touch the generated files' content. It would
   not have prevented the errors that happened *after* a partial read
   that simply missed the relevant line.
2. **A session-start hook printing the verb catalog and status
   vocabulary together** — confirmed viable, moderate recurring cost,
   would have prevented most of the cleanly-attributable syntax errors.
3. **A full-file import into memory** — confirmed viable, prevents the
   most, at the highest recurring cost, and that cost is paid even in
   short sessions that never write anything.
4. **The priming verb printing its own digest** — mechanically similar to
   option 2 but breaks an established project pattern for no offsetting
   benefit found in this data; not recommended over option 2.

## The fork that survives

The data does not pick a single winner among the gate, the hook-printed
section, and the full import — that is a genuine cost-versus-coverage
trade-off (cheap-and-narrow versus expensive-and-complete) that belongs to
the owner, possibly as a combination (a refusal gate plus a small
always-on section) rather than a single choice. Everything else this
story asked — whether the contract currently reaches the agent, what
already governs its delivery, and what a delivery change would cost and
prevent — is settled by the measurements above.

## Limitations

- Token costs are a byte-count approximation, not a real tokenizer count;
  no pricing information was available to convert this into a currency
  estimate.
- Two of the eleven flagged tracker-command errors remain genuinely
  ambiguous: the failure may be in a downstream step chained after the
  tracker command, not the tracker command itself.
- Naive error-flag counting over multi-command shell invocations
  overcounts unless checked individually, as done here; three cases were
  confirmed to be shell-quoting artifacts unrelated to the tracker and
  excluded.
- Whether a companion skill's description text can force its automatic
  invocation (versus merely advertising it) was not checked against the
  current tooling's own documentation on skill triggering.
- A drift was incidentally observed between a generated settings template
  and the copy installed here (a warning clause and two permission entries
  differ); not chased further, may already be known and tracked.
