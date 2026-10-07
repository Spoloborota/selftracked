# Change: round 461 state and record texts

Target: `docs/v0-spec.md` at revision 3.188 — §6.2's `uninstall` row,
§8.6's persisting-mark sentence, §11.2, §11.5 and §1's history (five
edits). Revision bump: **3.189**. Size class **full** (`uninstall`'s
present list and its test, a rule-section test pair). Critic round
**#461** (the closing round of story S4, epic `plugin-implementation`).

## Rationale

Four restoring corrections, each of which the ratified proposal behind
the applied text already decides (evidence:
`docs/research/2026-10-07-461-restoring-corrections-evidence.md`, items
2–5):

1. §11.5 says the plugin-free settings file carries "no correlation
   member", while §9 stage 7 and §11.4, applied later by
   `execution-paths-disclosed-and-correlation-members-on-demand`, commit
   §11.4's two members into exactly that file once correlation is on and
   no project-scope plugin is enabled (that proposal's Edit 4: "§11.4's two
   correlation members … offered only to a repository that does not enable
   the plugin at project scope … and has turned correlation on"). The
   earlier sentence contradicts the later ruling.
2. §8.6's persisting-mark sentence exempts `load` and `telemetry`, while
   `exit-has-a-verb-and-the-trail-keeps-a-prefix` (the same section)
   rules that `uninstall`'s gate "runs neither comparison … it opens no
   database"; the mark is read by the comparison it skips (evidence item
   2: on one tracker `uninstall --dry-run` exits 0 while `list` exits 2
   `migration-interrupted`).
3. §6.2's `uninstall` row lists "`STATE.md` at the root or in the
   instance" as present, and the binary stats both paths, while
   `the-state-file-records-its-own-location` rules a root `STATE.md`
   without the generated marker "the adopter's own file, read and written
   by nothing" (evidence item 3: a hand-written root
   `STATE.md` listed under `present`).
4. §11.2 says the bookkeeping command stages "the dump and `STATE.md`
   staged by path", and the rule text the test holds to that section
   gained, with the same amendment ("the rule's bookkeeping line … name
   `.selftracked/STATE.md` with the root as the layout alternative"),
   "`STATE.md` at the root instead where the layout stage put it"; §11.2
   names the clause the rule line carries (ADR 0002: a clause with no
   sentence there is not the tool's to ship).

## Inline delta

### Edit 1 — §11.5, the plugin-free settings file

Before:

```
it prints nothing and exits 0, as §11.4 requires. The plugin-free settings
file (§9 stage 7) carries one member, its SessionStart hook: no
correlation member and no gate.
```

After:

```
it prints nothing and exits 0, as §11.4 requires. The plugin-free settings
file (§9 stage 7) carries its SessionStart hook and no gate, and §11.4's
two correlation members only where stage 7 offered them (correlation on,
no project-scope plugin).
```

### Edit 2 — §8.6, the persisting mark

Before:

```
  between commit and rename, or a swap in flight) makes every verb **but
  `load` and `telemetry`** refuse exit 2 with a retryable message naming
```

After:

```
  between commit and rename, or a swap in flight) makes every verb **but
  `load`, `telemetry` and `uninstall`** refuse exit 2 with a retryable message naming
```

### Edit 3 — §6.2, the `uninstall` row (a phrase of one table line)

Before:

```
`.selftracked/`, `STATE.md` at the root or in the instance, a `.claude/settings.json`
```

After:

```
`.selftracked/`, `STATE.md` in the instance or, carrying the generated marker (§9 stage 5), at the root, a `.claude/settings.json`
```

### Edit 4 — §11.2, the bookkeeping command

Before:

```
file. Every session ends with a bookkeeping commit (§8.3, §11.3), whose
command the text gives with the dump and `STATE.md` staged by path. The
```

After:

```
file. Every session ends with a bookkeeping commit (§8.3, §11.3), whose
command the text gives with the dump and `STATE.md` staged by path,
`STATE.md` at the root instead where the layout stage put it (§9 stage 5). The
```

### Edit 5 — §1, revision history

Before:

```
(rev 3.188) → this revision.
```

After:

```
(rev 3.188) → round 461 state and record texts: the plugin-free settings
file's members, `uninstall` beside `load` and `telemetry`, a root
`STATE.md` present only with the marker, §11.2's root clause
(`round-461-state-and-record-texts`, §6.2, §8.6, §11.2, §11.5; epic
`plugin-implementation`, story S4, critic round **#461**)
(rev 3.189) → this revision.
```

## Code that lands with the text

- `internal/verb/uninstall.go` `presentHere`: the root `STATE.md` is
  listed only when `statepath.Generated` says so; `uninstall_test.go`
  drives a hand-written root file (absent from the list) and a generated
  one (present).
- `internal/scaffold/rule_section_test.go`: the "bookkeeping commit"
  pair's spec phrases gain the root clause of Edit 4.

## Status

Accepted under the pre-signature below; applied as revision 3.189
by the commit that carries this proposal, text and code in one commit,
after an independent verifier returned ACCEPTABLE on the correction's
restoring character (two passes: the first on an eight-edit draft returned
these edits acceptable and three others not, which left the round for the
owner; the second on this text). Size class **full**. Tier: the closing
round of story S4 (round **#461**), whose outcome document records the
verification.

## Ratification

The owner's pre-signature of 2026-10-06 on the contract of critic round
#461, recorded by meaning: a correction that restores what a ratified
proposal or a recorded ruling already says is applied by the round once
an independent verifier returns ACCEPTABLE, and is listed to the owner at
closure.
