# The `run` class

Per-run output: logs, generated artifacts, transcripts from a single
execution. Ephemeral by design.

- **Class:** `run` (default scope), **ephemeral** — `verify` does not require
  these to resolve; its root is the one `strk paths ls` prints
  (`.selftracked/work/runs` as seeded, `work/runs` when mapped into the
  repository).
- **Cleanup:** manual until `gc` ships (see the `workdir` class README).

Link with `strk link <id|epic:SLUG> run:<relpath> --role run`.
