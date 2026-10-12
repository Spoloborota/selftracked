# #443: three plugin-loading checks

Date: 2026-10-12. Claude Code 2.1.296, headless sessions (`claude -p …
--debug-file <log>`). Probes 2 and 3 used a throwaway marketplace
`st-probe-443` with one plugin `probe443` (0.0.1) whose only member is a
SessionStart hook printing a marker word, declared and installed at local
scope in a throwaway git repository under `${TMPDIR%/}`; the user-level
plugin registry files were copied before and compared byte for byte after
the clean-up (identical), and the probe's cache directory was removed.

## 1 Answers

| # | Question (#443) | Answer |
|---|---|---|
| 1 | Are a plugin's files read before or after SessionStart hooks run? | **Before**, for the files the log names (`hooks.json` and the `skills` directory). In one session of this repository the log reads selftracked's `hooks.json` at 52.312 s and its `skills` directory at 52.354 s, loads its two skills at 52.665 s, and the SessionStart hooks run later: the log records only when each finished (the plugin's `session-start.sh` at 54.277 s, the others between 54.000 s and 54.277 s); the start is not logged, but each finish line carries the duration (500, 547 and 769 ms), which puts every start at about 53.5 s, after the skill load at 52.665 s. A hook therefore cannot change which plugin files the session it starts has already read. |
| 2 | What does a session do when a directory marketplace's folder is missing? | **It starts normally and runs without the plugin, silently.** With the folder moved away the session exited 0 and answered; the marker hook did not run (the model reported the marker absent from its context). The only trace is in the debug log: `Plugin loading errors: Marketplace st-probe-443 failed to load: cache-miss`, `[WARN] Cache corrupted or missing for marketplace st-probe-443, re-fetching from source: ENOENT …`. The cached copy of the plugin under the user's plugin cache was not used in its place. With the folder present, the same session read `hooks.json` from the folder in place and the marker reached the context. |
| 3 | Is a marketplace added from a repository URL copied, and does it follow the version as the directory probes show? | **Not checked.** Adding the throwaway marketplace from a `file://` git URL was refused by the session's auto-mode permission classifier; the probe was not retried another way. |

## 2 What follows

- For the adopter: a marketplace registered from a directory that later
  disappears (a moved clone, a deleted dev export) turns the plugin off
  with no message in a normal session; the hooks, the version gate
  included, stop running. This is the platform's behaviour, not
  something the plugin can detect, since none of its code runs. The
  documented adopter path adds the marketplace from the repository
  (`Spoloborota/selftracked#stable`), which this case does not touch;
  check 3 is the one that would say how that path behaves.
- For this workshop: the dev export the sessions load the plugin from is
  such a directory; if it is missing, sessions run without the hook and
  the gate, and the only sign is the missing state block at session
  start.

## 3 Not checked

- Check 3 entirely (the classifier's refusal; it needs the owner's
  permission or a run by the owner).
- How an interactive session displays the load error of check 2 (the
  `/plugin` screen may list it); only headless sessions were run.
- Other Claude Code versions.

## 4 Re-run of three #257 rows on 2.1.296 (#506)

The headless rows of `docs/research/2026-10-03-plugin-live-verifications.md`
ran on Claude Code 2.1.288; three were re-run on 2.1.296 with the method
of that document (a scratch copy of `plugin/` with `defaultEnabled` true,
loaded by `--plugin-dir`; a scratch tracker whose one active epic's goal
holds a marker; Read, Grep, Glob and Bash disallowed for the delivery
question).

| Row | Observed | Verdict |
|---|---|---|
| The hook's text reaches the model | in the tracked scratch repository: marker `YES`, the rule's first sentence `YES` | PASS |
| Silent where untracked | in an untracked scratch repository, the same question: `NO`, `NO` | PASS |
| The wide gate's refusal and what the agent does | a fake `strk` reporting 9.9.9 first on `PATH`, the agent asked to run `strk prime` once: it reported that the plugin's PreToolUse hook stopped the call before it ran, named the pinned 0.1.0 against 9.9.9, repaired nothing and repeated nothing | PASS |

The answers above were read from the sessions' output in this session and
were not saved to a file; the method is given so the rows can be re-run.
The other rows of that document were not re-run, and three of its
non-interactive rows were never observed live there either: 14 (nested
tracker), 16 (the timeout path) and 22 (the loop skill in an untracked
repository, by text); its owner rows (the
adoption skill twice on a copy, the GitHub `#stable --sparse` form after
the first push, the rendering of an over-cap hook output) stay on #257.
