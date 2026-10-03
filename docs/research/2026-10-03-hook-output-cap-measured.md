# The harness cap on a SessionStart hook's output: measured

**Question.** Section 11.1's session script replaces the state by a
pointer when its output would be capped. The cap was known only from the
harness's reference (10,000 characters, then a file path and a preview of
the first 2,000); `docs/research/2026-10-03-three-risks-after-round-386-validated.md`,
Risk 3, records that it was never observed. Where exactly is the
boundary, and what does a session receive past it?

**Answer.** With `claude` 2.1.288 a SessionStart hook's standard output of
10,000 characters reaches the session whole. At 10,001 the session
receives a notice instead: "Output too large", the path of a file the
harness saved the full output to, and a preview of the first 2 KB; the
tail of the output is not in the session's context.

## Method

A throwaway git repository outside this one carried a
`.claude/settings.json` with one `SessionStart` command hook. The hook
printed a head marker, a run of the letter `x` and a tail marker, N
characters in all, ASCII only, with no trailing newline. For each N,
`claude -p` was started in that directory with a prompt asking whether
the head marker and the tail marker were present in the hook text and
whether any truncation notice was; the session's debug log was searched
for the line the harness writes when it saves an output to a file
("Persisted tool result").

## Results

| N (characters) | Head marker | Tail marker | Saved to a file |
|---|---|---|---|
| 9,990 | present | present | no |
| 10,000 | present | present | no |
| 10,001 | present | absent | yes |
| 10,010 | present | absent | yes |

At 10,010 the session quoted the notice: "Output too large (9.8KB). Full
output saved to: <path> Preview (first 2KB)".

## Limits

- One harness version, headless (`-p`) sessions only; an interactive
  session was not run.
- The hook was a settings-file member; a plugin's hook was not run. An
  earlier experiment on harness 2.1.252 saw the two sources treated
  identically on this channel
  (`docs/research/2026-09-01-plugin-distribution-feasibility.md` §5); that
  was not re-checked here.
- The output was ASCII, so the run does not tell whether the harness
  counts characters or bytes; and it ended without a newline, so it does
  not tell whether a final newline counts. A script that counts bytes,
  newlines included, is at or above either reading.
- The presence of the markers is the session's own report, one run per N;
  the saved-to-file column is read from the debug log.
