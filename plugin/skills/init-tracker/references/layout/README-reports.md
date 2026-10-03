# The `report` class

Reports meant to be read: analyses, reviews, summaries produced during the
work and kept as a durable output.

- **Class:** `report` (default scope), non-ephemeral — a linked report must
  resolve on disk (`verify` R3); its root is the one `strk paths ls` prints
  (`.selftracked/work/reports` as seeded, `work/reports` when mapped into the
  repository).
- **Distinct from:** `run` (raw per-run output) — a report is a curated
  artifact.

Link with `strk link <id|epic:SLUG> report:<relpath> --role report`
(or `output`).
