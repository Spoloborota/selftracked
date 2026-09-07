# Leak gate rework: outcome of task #274's remaining packages

Date: 2026-09-07. Filed on task **#274** ("Leak gate rework: move the local
pre-commit leak scan into the chained git hook … and adopt the publication-
gate discipline"), story **process-review S6** ("Leak gate rework (#274):
chained pre-commit placement, class-based redacted denylist, fail-closed on
missing tools"), covering the three packages the 2026-09-07 assessment left
after the chained-hook placement landed on 2026-09-06, plus task #300 point
2 (the commit-msg hook still strips a session link once the commit guard is
demoted).

Counts and hashes below are as of dump `167271933b18` (`git log -1
--format=%H -- .selftracked/dump.sql`, equal to HEAD at drafting). Method:
read-only — `selftracked show`/`epic show` (read verbs only), reading the
local hook scripts and their local test files under the gitignored hooks
directory (never quoting denylist content), and running the local test
suite once to observe its result. No `sqlite3`, no hand-edit of the dump or
`STATE.md`, no write verb.

## 1. Scope

Task #274's 2026-09-07 assessment (recorded in the task note) found no
owner fork survives on the remaining section-6 packages, because every
touched file is machine-local and gitignored — no `openspec` proposal
applies. Three packages carried forward from the design:

- (a) a class-based denylist with redacted output, replacing the earlier
  flat pattern list;
- (b) explicit fail-closed reporting when `gitleaks` is not on `PATH`,
  rather than silently skipping that check;
- (c) demotion of the PreToolUse commit guard from a blocking check to an
  advisory one for its leak-scan-driven exits.

Task #300 point 2 rides along: once the commit guard is advisory, does the
no-session-link rule still hold at the commit boundary? The commit-msg
hook is the second layer, and its behavior on the non-bypass path is what
#300 asked to be proven.

## 2. Decisions

Taken by the implementer this session; none reopened a fork, per §1:

- **Redaction is global**, applied to every denylist class alike: a hit
  line prints as `path:lineno: [redacted <class>]`; a line that cannot be
  rendered safely (encoding failure, control characters) is suppressed as
  `[unredactable hit line suppressed]` and still counts toward the class's
  hit total.
- **The optional differential HEAD-comparison rule is not implemented** —
  it was marked optional in the design and stays out of scope here.
- **The commit guard is demoted, not removed.** Its two leak-scan-driven
  exit paths become advisory: they still run and print, but exit 0 with an
  `ADVISORY:` prefix instead of blocking. The bypass-plus-trailer refusal
  stays blocking, because `--no-verify` also skips the commit-msg hook, so
  that case is where the PreToolUse guard is the only remaining check.
- **A per-class status summary line ends every scan run**:
  `leak-scan: <class> ran clean | N hit(s) | n/a (<reason>)`. A missing
  `gitleaks` binary reports `n/a (gitleaks not on PATH)` for that class
  alone and never blocks the run on its own — it is reported, not
  swallowed.
- **The PreToolUse wiring is unchanged** — only the exit behavior of its
  leak-scan-driven checks changed, not whether it is invoked.
- **Denylist file format**: `# class: <name>` header lines each opening a
  group of one extended regular expression per line; a class literally
  named `case-sensitive` compiles case-sensitively, every other class
  case-insensitively. Structural errors — an unreadable file, a pattern
  with no preceding header, an empty class, or a pattern that fails to
  compile — block the run and name the failing class by ordinal position
  only, never by name or content, so a structural defect can never itself
  leak the denylist.
- An environment override of the denylist location exists for tests
  only; the existing explicit bypass is unchanged.

## 3. Tests and results

A new unittest module sits beside the existing commit-guard test, under
the same gitignored local test directory. It builds a throwaway git
repository under a temporary directory per case, with a synthetic fixture
denylist (never the repository's own). Fourteen cases cover the design's
section-6 steps:

- **Ordering** — a synthetic hit appended into a staged file by a fake
  generated pre-commit hook (standing in for the real tracker hook) is
  still caught by the scan that runs after it; this is the evidence for
  epic `process-review` criterion 3.
- **A word-boundary false positive** does not fire.
- **Fail-closed behavior**: a missing denylist refuses unless the explicit
  bypass is set; a header with zero patterns refuses, naming the failing
  class only as `class #N`; no `gitleaks` on `PATH` reports `n/a` for that
  class and does not refuse on its own.
- **Redaction**: neither the matched term nor the original line text
  appears anywhere in the scan's output.
- **The commit guard's advisory and blocking paths**, matching §2's
  decision.
- **The commit-msg hook check for #300 point 2**: a commit made without
  `--no-verify` has both an agent-session trailer line and a line carrying
  a session link stripped from its message — the proof task #300 point 2
  asked for (the test assembles those strings at run time, so neither
  appears literally in any tracked or local file).

Result on 2026-09-07: `Ran 14 tests … OK`. The sibling commit-guard test
module, unchanged by this work, still passes: `Ran 33 tests … OK`.
`gitleaks` was absent from `PATH` during the run, so the
fail-closed `n/a` path was exercised as the live case, not a simulation.

## 4. What reaches the repository

Nothing but this document. Every file this session changed — the leak
scan and commit guard scripts, their local test modules, the denylist
file — lives under the gitignored hooks directory or is itself a local
git hook, never a tracked path. `.claude/settings.json` was not touched.

## 5. Residue

- Installing `gitleaks` is the owner's choice; until then, the relevant
  class reports `n/a` on every run rather than silently passing or
  blocking.
- The differential HEAD-comparison rule remains optional and unimplemented
  (§2).
- The design document these packages were drawn from is itself a local
  file and is not republished; this document is the sanitised record of
  its outcome, per the epic's evidence convention.
