# Architectural risks named after round #375: validation

**Question.** The closure of round #375
(`docs/research/2026-09-28-375-critic-round-outcome.md`) named three
architectural risks outside the round's scope. Is each real, how serious
is it, and does it need an edit? Each risk was researched by a separate
read-only researcher; every finding below was re-checked in the main
session against the cited file, and the edits were made there.

## Risk 1 — the status reader decodes only a sliver of the record

**Claim.** `dayRecord` reads `corr` as a struct and ignores
`record_shape`, so any future non-string field in `corr` would silently
drop whole lines from the `telemetry status` counters.

**Verdict: real, narrower than claimed.** `dayRecord` holds six
string-typed `corr` keys (`internal/telemetry/observer.go:90`), and a line
that fails `json.Unmarshal` is skipped (`internal/telemetry/observer.go:145`),
the posture the function's comment states (`internal/telemetry/observer.go:131`)
and the round accepted (outcome document, Q3). An added key of any type is
ignored by the decoder and the line is still counted; a line is dropped
only when `corr` is not an object or one of the six named keys changes
type, and a renamed key does not drop the line but counts it as lacking
that key. The writer emits string values only
(`internal/telemetry/record.go:293`, `internal/telemetry/record.go:308`),
so the binary cannot write such a line today.

The real gap is the boundary itself: every test of the reader planted
hand-written lines, and none fed it what the writer writes. A writer change
that renamed or retyped a `corr` key, with its own writer tests updated,
would have passed every test while `status` miscounted or dropped the
record.

**Severity:** low (display counters and the warning line of today's file
only; the journal is fail-open). **Disposition:** fixed with a test and no
behaviour change. `TestTheSummaryReadsTheRecordTheWriterWrites`
(`internal/telemetry/telemetry_test.go:1520`) writes one record through
the real writer and one line carrying added keys of other types, and
asserts the summary counts both. Five mutants were run in a scratch copy
and each made the test fail: the reader's `span` and `kind` tags renamed,
its `call` field retyped, and the writer's `call` and `span` keys renamed.
Lenient key-wise decoding was not adopted, since it would reverse the
round's Q3 reading.

## Risk 2 — the warning condition is written by hand in three places

**Claim.** The spec (`docs/v0-spec.md:3121`), the predicate
(`internal/verb/telemetry.go:181`) and the help Notes
(`internal/verb/help_session.go:53`) each restate the condition; T-2 was
this drift. A test that the help names every condition would fix it.

**Verdict: real, low; the proposed test would not catch the mechanism.**
The three copies agree at HEAD, each with four conjuncts. The drift class
has one recorded instance (T-2), and it was caught by review. A test
pinning help phrases would be a fourth hand-written list: it catches a
deleted phrase, not a conjunct added to the code and the spec but not to
the help. No test in the repository pins help prose. A shared constant
feeding both the predicate and the help would be a real mechanism, but
it would cost more than one recorded drift justifies.

**Disposition:** a pointer at the place a change starts. The predicate's
comment now says the help Notes restate its four conjuncts
(`internal/verb/telemetry.go:179`). No test was added.

## Risk 3 — test W3C identifiers are duplicated across packages

**Claim.** `internal/verb/telemetry_test.go:1145` and
`internal/telemetry/telemetry_test.go:583` hold the same ids; a shared
test helper would fix it.

**Verdict: not a risk.** These are the only copies. They are the W3C
Trace Context specification's own example identifiers, fixed values
rather than local choices. No test depends on the two packages agreeing:
the verb test needs any valid value, and the telemetry test asserts the
digests of its own constants. A `_test.go` file cannot be imported across
packages, and the repository has no shared test package, so sharing would
need either an exported production symbol or a new package.

**Disposition:** no edit.
