# Critic round #445: the owner's rulings

**Question.** Critic round #445 (outcome:
`docs/research/2026-10-04-445-critic-round-outcome.md`) left to the owner
five security-class rows with a non-fix ruling, the fork of task #456
with its reversal candidate, sixteen candidates for which no task
existed, and two architectural risks named at the end of the session.
Task #438 was reported as waiting as well.

**How the answer was reached.** On the owner's instruction each open
question went to a separate researcher who worked the options out,
attacked the standing recommendation and returned a decision; the two
risks went to a researcher each. The session re-checked the facts the
decisions rest on where a command could (what the remote holds, the
carriage-return clone, git's reading of a trailing tab). On 2026-10-04
the owner accepted every decision in one answer (recorded by meaning: all
of it as recommended), and then signed each of the five security rows on
its own question. Nothing is implemented by this document; what each
ruling owes is named beside it.

## The five security rows

Each was signed alone, after a blind re-check and an attack on the
recommendation.

1. **§11.4's residue sentence names the opening `sh` and not the tools
   the scripts call by bare name. Signed: out of scope, waits for task
   #446.** Everything the row claims is inside what option (B) of #446
   cures. A wording fix now would be new normative text, rewritten again
   by that amendment. Owed, on #446's note: the amendment rewrites the
   residue sentence, the sentence "needs no such guard" and the README row
   that mirrors them.
2. **§11.4 says the dispatcher needs no such guard. Signed: out of
   scope, the same reach.** Owed, on #446's note: a planted `grep`
   reaching the version gate's library is a gate case.
3. **A tracked research document describes the reach before the cure
   lands. Signed: refuted, with an order.** The recommendation to hold
   publication until the cure fell under attack. By the researcher's
   reading, what the document adds to §11.4, the README and the scripts
   themselves is the two harness measurements and a two-sentence statement
   of what an attack needs, and nothing of the plugin is published yet, so
   the code and its description appear together either way. Ruled: publication does
   not wait for #446; the cure of #446 lands before the first plugin tag
   or marketplace announcement.
4. **The session script reads the whole settings file into one string.
   Signed: out of scope, older than the round's object, with a fix.** The
   scan is quadratic on this machine's awk: a settings file of about
   0.6 MB crosses the hook's 20-second timeout, where a real one is a few
   kilobytes. A linear form of the same scan was written and compared on
   five inputs by the researcher. Owed, on #446's note: the linear scan
   and a gate case join that amendment's rewrite of the script. A fixed
   size cap was rejected: it adds a limit §11.1 does not state.
5. **The deferral matches the words `strk prime` in any `SessionStart`
   command. Signed: refuted, no change.** §11.1 states the textual match
   and its ceiling, ratified on 2026-10-03; a stricter match would miss
   the adoption fragment's own member, whose command carries the words
   inside a longer string.

## Task #456 — two sentences of the R18 row

**Ruled: as recommended — one light amendment in story S4, carried by
task #455.** The options are in
`docs/research/2026-10-04-r18-row-two-sentences-fork.md`; two researchers
confirmed them and made them exact.

- The row says which spellings of an ignore entry git still honours —
  trailing spaces, a carriage return before the line feed, a byte-order
  mark at the file's start — and which it does not — a leading space or
  tab, a trailing tab, an escaped trailing space (git 2.54.0, measured).
  R18 reports an entry in any of these spellings as missing, except the
  byte-order mark: the template's first line is a comment, so a mark
  before it touches no entry and R18 stays green. `init --force` rewrites
  the file.
- **The raw-line comparison stays** (the reversal candidate). Trimming
  as far as a trailing tab would turn a spelling git does not honour
  green; mirroring git exactly reverses the ruling of 2026-10-03, whose
  own research had the over-report in view.
- The row names the four characters that continue the word
  `selftracked` in a heading: a letter, a digit, an underscore, a hyphen.
  The recogniser's word boundary does not change (task #458 below changes
  another thing in it).

Task #456 is closed with this ruling and story S3 is unblocked.

## The sixteen candidates

**Ruled: two new tasks, six riders, five dropped** (a third new task, #459, comes from the risks below).

- New, task **#457** (S4, a light amendment): §11.2's "every session"
  without §11.1's qualification; §9's stages 2 and 6 on the legacy copies
  and on the rule file's name; the closing line of the rule text as the
  adoption skill's option C copies it into an instruction file.
- New, task **#458** (S4, code): a byte-order mark before the heading
  hides the section from R18's recogniser (reproduced); the same task
  makes the finding name an accepted heading form.
- Riders on #455: the R18 row's lead-in before a clause naming two homes;
  the ignore-file clause's silence on a symbolic link.
- Riders on #446: the sentence of §11.5 that still names §11.4's direct
  member; the session script's silent exit on a fault of the gate library
  (reproduced) as a stated outcome; a gate case for the "reports no
  version" notice.
- Rider on #454: the divergence recipe offers `load --force` whether or
  not the dump loads (reproduced).
- Dropped: what a deferred state past the output limit does (the limit's
  sentence answers it); the word "tracked" in the interrupted-migration
  message, in two comments and in the skill's stage 4 row (no state in
  which it misleads); the root named under a bare instance directory (a
  contrived state, and the verb's message corrects it).

## The two risks

- **Test-design targets that name what the reference's card lacks.**
  Real and wider than named: 33 of the 65 rows of the section (16 a field
  of the pre-plugin card, 11 the plugin-free SessionStart hook, 6 an
  adoption stage or `init`'s output). No gate reads a target, so nothing
  breaks; the document's own definition of a target is not met for them.
  Ruled: task #401 widens to cover them — they are re-pointed to
  specification coordinates.
- **The keeper paths of the adoption skill's bookkeeping commit are
  written out and derived from nothing.** Reproduced: with one path
  omitted the clone is red on R2 and the original repository green; a
  path that does not exist fails the command at once. Ruled: one test in
  the scaffold package, task **#459** (S4); no specification change.

## Found on the way

A clone made with `core.autocrlf=true` checks `dump.sql` out with CRLF
line endings and `strk load` refuses it ("DDL block does not byte-equal
the canonical DDL"); `init` writes no attributes and the specification
does not speak of it. Reproduced by the researcher and again by the
session. Ruled: a rider on task #417, whose stage already offers a
`.gitattributes` entry — it offers an end-of-line pin as well.

## Task #438

Nothing in it waits for a decision: the lockfile was ruled on 2026-10-03
and the work is not done. What only the owner can do is observe the CI
run, after publication. One fact corrects what the session had told the
owner: `story done` reads the story's status and not its tasks, so #438
never blocked S3; #456 did.

## Not verified

- The timings of the settings-file scan and the linear form's
  equivalence were measured by the researcher and not re-run.
- The sixteen candidates were examined by their researcher, who
  reproduced four of them; the session re-ran none.
- The linear scan splits a line into characters with an empty separator,
  which POSIX leaves undefined: only this machine's awk was tried.
- What the harness does with a session hook that passes its timeout.
- Whether the R18 amendment, with two sentences and two riders, stays
  within the light class's size cap.
- Whether a test pins the text of R18's finding, which task #458 changes.
- Published disclosure norms; whether the harness's vendor has been told
  of the two harness measurements.
- Git for Windows itself, another git version, a real editor's
  byte-order mark.
