<!-- Filed 2026-09-03 from the plugin-distribution epic's local research folder; content dated as in its header. -->
# Epic brief (draft, to be created in the tracker when write mode returns): usage journal and telemetry

Owner priority 2026-09-03: this epic precedes the plugin-distribution implementation.

Goal (draft wording): the binary keeps a full structured journal of what it did and in which state, so the owner can see from real use whether the tracker is used as designed; later, an anonymised aggregate layer lets external adopters share usage without sharing their data.

Stories (draft):
- S1 Design record (openspec proposal): journal record shape (slog vs zap; JSON lines), what is logged per verb (arguments incl. values, refusal/usage errors with messages, timing, caller class, session key from CLAUDE_CODE_SESSION_ID → CLAUDE_PID → time gap, instance digest — needs the read-only digest variant, spec §11.1 salt exception), storage (XDG state dir vs `.selftracked/journal/` untracked — the full journal contains project data, so per-repo untracked placement may fit better than a cross-project XDG file; decide), rotation, fail-open guarantee, DO_NOT_TRACK / `strk telemetry off`, hooks self-marking SELFTRACKED_CALLER=hook. Spec sections §6.1, §6.2, §9, §11.1, §14, §17.
- S2 Implementation: internal/telemetry (writer, session key, rotation), dispatcher hook at internal/cli/dispatch.go:63, panic-recovery frame in cmd main, `strk telemetry status|on|off|path|clear`, tests incl. fail-open on read-only FS; gitignore for the untracked dir if in-repo.
- S3 Owner's first analysis loop: a documented way to read the journal (jq recipes or `strk telemetry show --since`), and one review session on a real project producing the first findings doc; feeds prompt/skill/help fixes.
- S4 (deferred, PLANNED) Anonymised layer: closed-vocabulary export + signature report per 2026-09-03-intended-use-signatures.md; opt-in when external users exist.

Criteria (draft): (1) every verb invocation on a real project produces a journal record without any verb failing when the journal cannot be written; (2) the design proposal is ratified and applied with the spec revision bump; (3) a dated docs/research document records the first analysis over ≥1 week of real use.

Related: #232 (verify install partition), #233 (hook shape), the plugin-distribution epic (S2 proposal names telemetry as out of scope), deferred tracker write #6 in the epic's local ledger (untracked).
