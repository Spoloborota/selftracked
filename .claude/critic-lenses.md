# Standing critic lenses — this repository

Critic rounds in this repository run only through the installed
`critic-ledger` plugin (skill `critic-ledger:critic-ledger`); the plugin owns
the procedure, and the owner's user-level CLAUDE.md names what the plugin
leaves to the owner. This file holds the one thing the plugin cannot know:
the lenses this repository adds to every round's lens list, read out to the
owner before any critic is spawned. Earlier in-house schemes (the rule file
`.claude/rules/critic-protocol.md`, retired 2026-08-13, and the hand-rolled
two-critic "conveyor" of 2026-08) are retired; do not reproduce them.

## 1. security-and-leak (every round)

Rides every round, plan and implementation alike — as a dedicated critic
when the round fans out, by the orchestrator on a small change — and is
mandatory whenever the work touches code that runs a subprocess, parses or
loads untrusted input, reads or writes the filesystem, handles paths or
symlinks, or alters the published surface. Two facets, both in scope:

- (a) code vulnerabilities — injection (SQL, argument, command), path
  traversal and symlink escape (CWE-59), unsafe writes, unbounded reads,
  missing input validation;
- (b) publication leaks — secrets and credentials, personal or
  machine-identifying data, author de-anonymisation signals, the identity of
  any private project this tool is adapted to, references to gitignored
  paths from tracked files, and non-English text in a tracked file.

Why standing: this repository is public and largely agent-authored, and these
are the classes a first-pass author most reliably misses. A refutation of a finding under
this lens is re-verified by an actor other than the one who refuted it before
it reaches the owner (the owner's user-level rule).

## 2. pilot-confidentiality (when a pilot adaptation is in scope)

Applies to any round whose object touches a pilot adaptation: nothing that
could identify or describe the pilot project may reach a tracked file, a
commit message or the tracker. The lens text and the identifying vocabulary
are kept outside the tracked tree; the orchestrator hands that text to the plugin's critic as the lens brief. Outside
a round the same agent may be used as a pre-check on a single text; a
pre-check is not a review round and records nothing.
