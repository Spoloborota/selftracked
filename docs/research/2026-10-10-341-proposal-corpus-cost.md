# #341: what the proposal corpus costs its bulk readers

Date: 2026-10-10. Task #341, epic `process-review`. Measured at HEAD
e7bfa61 on a loaded machine (load average 11.7 to 15.9), so the timings
are upper bounds; the counts do not depend on load.

## 1. Answer

The corpus costs about 1% of a `make gates` run, so the archive move
#341 holds in reserve is not justified. The precondition the task waited
for exists: #309's gate decides from each proposal's text and the
spec's revision history whether it is applied
(`scripts/check-citations.py:128-138`). Revisit when the
corpus-attributable time passes 5% of a gates run (about 25 s today),
or when a bulk reader starts reading proposal bytes rather than paths.

## 2. Evidence

1. Size: `openspec/changes/` holds 240 proposals, 3,761,240 bytes,
   which is 24% of the 15,675,343 tracked bytes (`git ls-files -z |
   xargs -0 cat | wc -c`). `docs/research/` is 3,504,806 bytes.
2. Growth: proposal files added per month, from `git log
   --diff-filter=A --name-only`: 2026-07 64, 2026-08 68, 2026-09 48,
   2026-10 (ten days) 60. The 240 arrived in the 84 days since
   2026-07-18, about 85 a month.
3. `scripts/check-citations.py` reads all 240 to apply the applied
   predicate and checks the one that is not applied
   (`the-hook-prints-the-contract-sections`). It runs in 0.55 s over
   three runs.
4. `scripts/check-doc-links.sh` runs in 11.0 s over three runs, against
   about 1.4 s recorded in #341's note on 2026-09-17. Its cost follows
   the number of tracked markdown files, not their bytes: it starts four
   processes per file (`scripts/check-doc-links.sh:38-48`). There are 550
   such files, 240 of them proposals. The same loop restricted to
   `openspec/changes/*.md` took 5.1 s and 4.1 s.
5. A repository-wide `git grep` takes 0.04-0.06 s with or without the
   pathspec `:!openspec/changes`.
6. `scripts/check-binary-name.sh` excludes `openspec/changes/` by path
   (`scripts/check-binary-name.sh:65`); the other fence scripts cite
   proposals only in their header comments.
7. The last `make gates` run took 510 s (gates record of
   2026-10-10, 21:44:43 to 21:53:13 UTC). The corpus-attributable part
   is about 4.5 s of `check-doc-links` plus under 0.6 s of
   `check-citations`, about 1%.

## 3. What would cross the threshold

At the current growth (about 85 proposals a month, at about 19 ms each
in the doc-links loop), the doc-links share grows by about 1.6 s a
month. The 5% line, about 20 s above today's share, is about a year
away.
The faster-growing cost is the doc-links check's process count per file,
which grows with every tracked markdown file, research included. That
is a property of the script and not of the corpus.

## 4. Not checked

- Timings on an idle machine.
- Critic-round and leak-scan reading cost. The pre-commit leak scan
  reads staged files only, and the denylist sweep runs only when the
  denylist changes.
- The token cost of an agent's repository-wide reads, which depends on
  how the agent filters paths.
