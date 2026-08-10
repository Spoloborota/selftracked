# Change: the worklog commits three-form domain is gated at write time

Status: **accepted** · raised 2026-08-10 by task #138 (register candidates
from the phase-3 design; evidence in
docs/research/2026-08-10-138-register-candidates.md, item 6) · files the
silence as SS-65 · review tier FULL (plan §5) · accepted by delegated ruling under the PO #139 autonomous regime 2026-08-10, overridable until push · applied to the spec the same day

## Proposal

Target: docs/v0-spec.md §5.7 (the `commits` column, whose three-form
domain today lives in a schema comment only) and §6.2's `story` and
`worklog` rows. Delta: state that every door writing a `commits` cell —
`story done --commits` and `worklog add --commits` — refuses a value
matching none of the three forms (`<sha>` with 7–40 hex digits,
`<sha>..<sha>`, `legacy: <why>`) as a verb-body `usage` refusal at exit
1, shape-checked by grammar only: **no resolution against the repository
at write time**, so write verbs gain no git dependency and R5 keeps the
resolution obligation post-hoc. Why a gate is worth a sentence: today no
layer checks shape (the only screens are non-emptiness and the §8.1
control-character gate), so one mistyped `--commits "fix the tests"`
exits 0 and permanently reddens the instance — worklog is append-only,
R5 reads every non-`legacy:` row with no notion of supersession
(internal/verify/rules_fs.go:214-240), splits the prose cell on
whitespace into one violation per word, and the stated repair path is an
owner-authorised dump edit with `load --force`, exactly the §8.5 door
the security posture wants rare. A shape gate converts a permanent
integrity red into an immediate, correctable refusal. The alternative —
ratifying today's post-hoc-only enforcement — preserves a class of
unrecoverable operator error for no stated benefit; the grammar check
costs no dependency the verbs do not already have.

## Evidence anchor

internal/schema/ddl.sql:134 (the domain as a comment; the table's sole
CHECK is on `state`, :131); internal/verb/worklog.go:79-94
(`validateWorklogText` — C0/DEL screen only);
internal/verb/stories.go:318-332 (`storyDoneVerb` — non-emptiness only).
Sandboxed probes 2026-08-10: `story done demo S1 --commits "not a sha at
all, prose" --gate "make gates"` → exit 0; `worklog add … --commits
banana` / `--commits "a..b..c..d"` → exit 0; `verify` → R5 ×9, one
violation per whitespace-separated word, exit 1.
