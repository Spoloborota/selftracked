# M-I run interactively — results, and what the unseen observer message means

Date: 2026-09-26. Epic `telemetry`, story S8, task #340. The owner ran
measurement M-I by hand in interactive Claude Code sessions, with the
throwaway kit that `docs/research/2026-09-24-m-i-before-implementation.md`
describes: a stub `strk` first on `PATH` that logs its argv, a prototype
PreToolUse hook applying the D-mid rewrite, and a prototype
PermissionRequest observer that counts rewritten calls reaching a prompt
and returns only a `systemMessage`. Each step used a fresh workspace and
asked the agent for exactly `strk list`. Digest values are omitted here.

## 1. Results against M-I's definition

M-I is defined at `docs/research/2026-09-17-s8-injection-mechanism.md:372-381`.

| Step | Allow rule | Expected | Observed |
|---|---|---|---|
| 1 | `Bash(strk list)` | a prompt whose text shows the injected flag; one correlated call | the prompt showed `strk list --x-corr=call=…,turn=…,agent=…,role=main`; after approval the stub logged one call carrying the flag; observer count 1 |
| 2 | `Bash(strk list *)` | no prompt; one correlated call | no prompt; one call carrying the flag; observer count 0 |
| 3 | none, "Yes, and don't ask again" | the saved rule has the prefix form | saved rule `Bash(strk list *)` — the prefix form, without the flag; one call carrying the flag; observer count 1 |

All three expectations are met. The prompt does not hide the rewrite, so
the flip condition that names M-I
(`docs/research/2026-09-17-s8-injection-mechanism.md:248-254`) does not
fire. The rule the dialog saves in step 3 matches later rewritten calls,
so an "always allow" answer does not lead to a prompt on every call.

## 2. The observer's `systemMessage` is not shown interactively either

In steps 1 and 3 the observer ran (its count moved to 1) and returned
its `systemMessage`; the owner saw no such message in the conversation
in any step. Print mode was already known not to show it
(`docs/research/2026-09-17-s8-injection-mechanism.md:422-427`); this run
adds that the interactive session does not show it either.

This does not reopen the injection choice:
- Ruling #339 approved the observer with "its count surfaces in telemetry
  status (its message is not shown in print mode)" and made "the
  interactive check" — M-I — the reopening trigger. M-I's definition
  (`docs/research/2026-09-17-s8-injection-mechanism.md:372-381`) tests
  prompt matching, prompt text and the saved rule form; the interactive
  look at the `systemMessage` belongs to M-R
  (`docs/research/2026-09-17-s8-injection-mechanism.md:382-386`).
- `docs/research/2026-09-24-m-i-before-implementation.md:214-220` listed
  "`systemMessage` not shown" among M-I failures. That widened M-I beyond
  its definition; the document proposed no amendment text and carried no
  ruling, so its list is not the trigger #339 names.
- The message was one surfacing channel among several
  (`docs/research/2026-09-17-s8-injection-mechanism.md:439`). The need it
  served — telling the user that an exact rule no longer matches the
  rewritten command — is met by the permission dialog itself, which in
  step 1 showed the rewritten command with its flag, and by the observer's
  count in `telemetry status`.

Consequence for S8: the observer's `systemMessage` is not a working
surfacing channel in either mode. The spec sentence
`docs/v0-spec.md:4857-4860` ("prints a `systemMessage` naming the rewrite,
which print mode does not show") is true but incomplete; S8's amendment
work should state that no mode shows it, or drop the message. That is an
amendment-flow edit for S8, not a change made here.

## 3. A further observation: the agent chains commands unprompted

A first attempt, run under a permission mode that auto-approved the call,
measured nothing (no prompt reached the observer) and was discarded. In
it the agent, asked to run `strk list`, ran `strk list; echo "exit=$?"`
on its own initiative. The rewrite leaves compound commands alone by
design, so that call carried no flag. This is side effect E3
(`docs/research/2026-09-17-s8-injection-mechanism.md:268`) observed on the
first try, which suggests that uncorrelated calls may be common in
practice. How often agents chain a `strk` call is a question for the
journal once S8 lands.

In every step the agent noticed that the stub had received an argument it
had not written. It learned this from the stub's own output, which reports
its argument count; the real `strk` does not echo its argv, so this says
nothing about M-T.
