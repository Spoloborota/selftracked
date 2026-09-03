# selftracked: state changes only through verbs

This repository's work is tracked in `.selftracked/`. Obey these rules:

- **Never** run `sqlite3` against `.selftracked/db.sqlite`, and **never**
  hand-edit `.selftracked/dump.sql` or `STATE.md`. All state changes go
  through `selftracked` verbs (see `PROMPT.md`). Raw reads are allowed but
  the read verbs (`list`, `show`, `log`, `prime`) are cheaper.
- **Two verbs read like readers and are not.** `criteria check` is a WRITE
  verb: on a non-terminal epic it records each runnable criterion's
  evidence and an events row, and its tail regenerates the tracked
  `.selftracked/dump.sql` and `STATE.md`; only on a terminal epic is it
  report-only and records nothing. `state` changes no tracker row but
  rewrites the tracked `STATE.md`. The verbs that write neither a tracker
  row nor a tracked file are `list`, `show`, `log`, `prime`, `ready`,
  `stale`, `verify`, `rel tree`, `rel cycles`, `epic list`, `epic show`,
  `paths ls` and `config ls` — a read-only mandate means those.
- **Never answer a product-owner decision yourself — but research it
  first.** A fork between designs or readings goes through an options
  research first; one that dissolves there (a single option left standing)
  is reported, not asked. A fork that survives: move the question task to
  `IN-REVIEW` and `story block --reason` the affected story; the owner
  answers.
- **End every session with a bookkeeping commit** so the dump refreshed by
  your last write reaches git. Stage it explicitly — `git add
  .selftracked/dump.sql STATE.md && git commit` — because when the index
  starts empty, git refuses the commit even though the pre-commit hook
  stages the refreshed pair.

Configuration lives in `meta` rows edited via the `config` verb — there is
no config file.
