# Go testing today: libraries, patterns, and what applies here

Revision 1, 2026-07-26.

Status: research input for epic `stabilization`, phase 0 (story S1). It
grounds the tooling and pattern choices for the refactoring & testing
specification (phase 4) and the test implementation that follows. Nothing
here is ratified design; recommendations are proposals the spec adopts or
argues with explicitly.

Method: one research subagent ran a pre-scoped web survey (seven fixed
questions, ~30-call timebox, read-only). Versions and dates were resolved
against live primary sources — GitHub releases via `gh api`, the Go module
proxy, and go.dev release notes — not from training data. The coordinating
agent synthesized this document from that report. Claims marked
*(inference)* are the agent's structural reasoning from project facts, not
fetched statements; everything else traces to the source list.

Project facts this research was framed against: `go 1.25.0` module,
`go1.26.5` toolchain, `modernc.org/sqlite` (pure Go, embedded),
testscript-based CLI tests, testify present only as an indirect
dependency, golangci-lint v2 with `testifylint`, `paralleltest`,
`tparallel`, `thelper` among the enabled linters, and a status-transition
matrix enforced by SQL triggers inside the schema.

---

## 1 testify

- Latest release **v1.11.1 (2025-08-27)** — a patch reverting a v1.11.0
  mock-matching regression. v1.11.0 (2025-08-24) brought `assert.IsNotType`,
  `NotElementsMatch`, in-order mock-call verification, and made
  `Eventually`/`EventuallyWithT`/`Never` check the condition before the
  first tick. No release since — the library is in low-activity
  maintenance mode.
- **testify v2 will never ship in `stretchr/testify`**: the maintainer
  said so explicitly (discussion #1560), inviting forks instead. The de
  facto v2 is **`go-openapi/testify/v2`** — genuinely shipping (v2.6.0,
  2026-06-25, monthly cadence), generics-based, ~90% API-compatible.
  Its homepage still calls itself exploratory; the release history says
  otherwise — trust the releases.
- **The `suite` package does not support `t.Parallel()`** (issue #934) —
  a hard limitation that collides with this repository's `paralleltest`/
  `tparallel` linters.
- `require.*` stops the test (`t.FailNow`), `assert.*` records and
  continues. testifylint's `require-error` rule exists because an
  `assert`-ed error that the test body then dereferences cascades into a
  confusing secondary failure. Other testifylint rules worth knowing
  before writing a single test: `error-is-as` (use `ErrorIs`/`ErrorAs`
  wrappers, not stdlib `errors.Is` in assertions), `expected-actual`
  (argument order drives the failure message), `float-compare`
  (`InDelta`/`InEpsilon`, never `Equal`), `go-require` (`require` from a
  non-test goroutine calls `runtime.Goexit` and can hang the test).
- `EventuallyWithT` polls with a `*CollectT` allowing sub-assertions
  inside the loop; `JSONEq`/`YAMLEq` compare post-unmarshal.

## 2 mockery and the mock/fake/real question

- **mockery v3 is the active line: v3.7.2 released 2026-07-23** — three
  days before this survey. v2 is feature-frozen, maintained until
  2029-12-31. v3 is configured solely via `.mockery.yml` packages mode;
  the expecter (`.EXPECT()`) API is always generated; mocks land adjacent
  to the interface by default; `matryer/moq`-style mocks were absorbed as
  a native template (moq itself remains alive — v0.7.1, 2026-03-20 — as
  a lightweight alternative). `uber-go/mock` is the maintained gomock
  (v0.6.0, 2025-08-18); the original `golang/mock` is dead.
- **The load-bearing finding** *(inference, from project facts)*: the
  status-transition matrix lives in SQL triggers, and **a mocked storage
  interface cannot execute a trigger** — a mock only verifies the caller
  passed the right arguments, which is a strictly weaker claim than "the
  schema accepted/refused the transition". `modernc.org/sqlite` is
  in-process and pure Go: a real `:memory:` or temp-file database costs
  sub-milliseconds per test, so the usual performance argument for
  mocking storage does not exist here. Community framing agrees: mocks
  are for collaborators you do not own or that are slow/nondeterministic
  (clock, network, filesystem); your own schema is exactly what tests
  should exercise for real.

## 3 Table-driven tests

- The canonical pattern (Go wiki): a case slice/map iterated with
  `t.Run(name, ...)` per case, giving isolated failures and `-run`
  filtering.
- **The classic loop-variable capture bug is dead on this toolchain**:
  since Go 1.22 loop variables are per-iteration. `paralleltest`/
  `tparallel` still earn their keep for a different, live problem —
  missing or inconsistent `t.Parallel()` placement across a table's
  subtests.
- Tables help when cases share one setup/assert shape and differ only in
  data — adding a case is a one-line diff. They hurt when cases need
  materially different setup (the "hook field" that becomes a
  mini-interpreter), when the assertion hides in a helper far from the
  table (mitigate: `t.Helper()`, enforced here by `thelper`), or when one
  case actually tests several behaviors — then separate named test
  functions fail more legibly. Map-keyed cases self-name their subtests
  but lose iteration order; slice cases keep order and need a `name`
  field.

## 4 testscript and CLI coverage

- testscript runs each txtar script as an isolated subtest in its own
  temp dir; `Params.Setup` controls the environment; `Params.Cmds` adds
  domain-specific commands — the hook for assertions the stock command
  set lacks. `UpdateScripts` regenerates golden output in place (never in
  CI).
- **Binary coverage is a solved problem since Go 1.20** (official
  build-cover guide): build the CLI with `go build -cover`, set
  `GOCOVERDIR` for every run, and **testscript propagates `GOCOVERDIR`
  into the subprocesses it execs** — so CLI runs driven by scripts count
  toward coverage with no custom plumbing. Merge unit and binary runs
  with `go tool covdata merge`, report with `covdata percent`/`textfmt`.
- Two sharp edges, both from the official guide: an unset `GOCOVERDIR`
  drops coverage silently (a warning, no error), and coverage flushes
  only on normal exit — runs that panic or die by signal lose their
  contribution, which matters for a suite that deliberately drives error
  paths.

## 5 Property-based / model-based testing

- **`pgregory.net/rapid` v1.3.0 (2026-03-30, via the module proxy)** is
  the live choice: stdlib-only, documented stateful/state-machine mode
  (`T.Repeat`, `StateMachineActions`), automatic shrinking of failing
  action sequences to a minimal reproducer, persisted failure replay, and
  `rapid.MakeFuzz` to reuse any property as a native fuzz target. The
  stateful mode is shaped exactly like the plan's "random verb sequences
  checked against integrity invariants". No verified public case study of
  a CLI storage layer tested this way was found in the timebox — the fit
  assessment is structural *(inference)*, not a found precedent.
- `testing/quick` is deprecated by accepted proposal (golang/go#70304);
  gopter has had no tagged release since 2020 despite sporadic commits.
  Neither is a candidate.

## 6 testcontainers-go: not applicable

Actively developed (v0.43.0, 2026-06-19), and its entire purpose is
container-based *external* dependencies (Postgres, Kafka, Redis) for
integration tests. This project's database is in-process, embedded,
pure-Go SQLite: no external service, no process boundary, nothing to
containerize. Adopting it would add a Docker daemon requirement and
container latency to a suite that otherwise runs dependency-free with
sub-millisecond DB setup. Not a close call; revisit only if a real
external service ever enters the dependency graph.

## 7 Recent Go testing changes available on this toolchain

The toolchain is go1.26.5, so everything through Go 1.26 applies:

- **Go 1.24**: `testing.B.Loop` (replaces the `b.N` idiom; setup runs
  once); `T.Chdir` (auto-restored working directory); `T.Context`
  (canceled after the test, before cleanups); **`os.Root`** — a
  directory-scoped fs handle that cannot escape its root even via
  symlinks, directly relevant to the planned fs seam; `testing/synctest`
  (experimental) for virtual-clock concurrency tests; `go.mod` `tool`
  directives (already used by this repository).
- **Go 1.25**: `testing/synctest` GA; `T.Attr` structured test
  attributes; `T.Output` writer into the test log; `AllocsPerRun` now
  panics under parallel tests; new `waitgroup`/`hostport` vet analyzers.
- **Go 1.26**: `T.ArtifactDir` for persisted test artifacts (with
  `-artifacts`); `B.Loop` no longer blocks inlining; `testing/cryptotest`
  (not relevant here).

---

## Recommendations

Proposals for the phase-4 specification; each names its tradeoff.

1. **Real SQLite (`:memory:`/temp file), never a mock, for anything
   touching trigger-enforced transitions.** The matrix lives in the
   schema; only the schema can refuse. Tradeoff: marginally slower than
   a mock — and the test actually tests the thing.
2. **Mocks only at genuinely external or nondeterministic seams** the
   refactor introduces — clock, fs (where sandboxing matters), any future
   network — not at storage CRUD/transition paths. Tradeoff: some
   deliberate duplication between thin unit tests and real-DB
   integration tests of the same path.
3. **Adopt mockery v3 directly** (no v2 to migrate from). Tradeoff: the
   `.mockery.yml` packages-mode config is a small up-front investment.
4. **Stay on `stretchr/testify`, promoted to a direct dependency;
   do not adopt the `go-openapi/testify/v2` fork now.** The tooling
   already in this repository (testifylint, mockery templates) targets
   stretchr. Tradeoff: forgoes typed generic assertions; switching later
   is its own proposal if a concrete pain point appears.
5. **No `suite` package where `t.Parallel()` should run** — its lack of
   parallel support collides with the lint gate. Plain functions +
   tables + `t.Run` instead. Tradeoff: a little more setup boilerplate.
6. **`pgregory.net/rapid` for the verb-sequence property tests**; not
   gopter (stale), not `testing/quick` (deprecated). Tradeoff: modeling
   the verb set as actions with pre/postconditions is real design work —
   unavoidable under any library, and the phase-1/phase-3 documents are
   precisely that model.
7. **No testcontainers-go.** Tradeoff: none identified.
8. **Wire `GOCOVERDIR` through testscript CLI runs and merge with unit
   coverage via `go tool covdata`** for one honest number. Tradeoff: a
   second, `-cover` build of the CLI in CI, and accepting that
   deliberately-crashing runs lose their coverage contribution.
9. **Keep `paralleltest`/`tparallel` enabled, understanding what they now
   guard**: `t.Parallel()` placement, not the extinct pre-1.22
   loop-capture bug. Tradeoff: none — a keep-as-is note.

## Sources

All accessed 2026-07-26. Primary unless noted.

1. https://github.com/stretchr/testify/releases — release list (queried live via `gh api`).
2. https://github.com/stretchr/testify/releases/tags/v1.11.1 · …/v1.11.0 — release bodies.
3. https://github.com/stretchr/testify/discussions/1560 — maintainer statement: no in-repo v2.
4. https://go-openapi.github.io/testify/ — fork homepage (self-description stale vs its releases).
5. https://github.com/go-openapi/testify — fork releases via API: v2.0.1–v2.6.0 (2026-06-25).
6. https://pkg.go.dev/github.com/stretchr/testify/suite — suite docs; no-parallel caveat (issue #934).
7. https://github.com/Antonboom/testifylint — checkers list.
8. https://github.com/vektra/mockery/releases — mockery releases (v3.7.2, 2026-07-23; via `gh api`).
9. https://vektra.github.io/mockery/v3.0/v3/ — official v2→v3 migration guide; v2 EOL 2029-12-31.
10. https://vektra.github.io/mockery/v3.3/ — v3 docs: packages config, expecter, templates.
11. https://topofmind.dev/blog/2025/04/08/announcing-mockery-v3/ — blog-tier: v3 announcement, moq absorption.
12. https://github.com/matryer/moq — not archived; v0.7.1 (2026-03-20) via `gh api`.
13. https://github.com/uber-go/mock — maintained gomock fork; v0.6.0 (2025-08-18) via `gh api`.
14. https://github.com/leanovate/gopter — last tag v0.2.8 (2020); sporadic commits; via `gh api`.
15. https://proxy.golang.org/pgregory.net/rapid/@latest — authoritative: rapid v1.3.0 (2026-03-30).
16. https://github.com/flyingmutant/rapid — stateful testing API, shrinking, fuzz integration.
17. https://github.com/golang/go/issues/70304 — accepted deprecation of `testing/quick` (via search).
18. https://go.dev/doc/go1.24 · https://go.dev/doc/go1.25 · https://go.dev/doc/go1.26 — official release notes.
19. https://go.dev/doc/build-cover — official integration-coverage guide: `-cover` builds, `GOCOVERDIR`, `covdata`.
20. https://pkg.go.dev/github.com/rogpeppe/go-internal/testscript — testscript docs: `Cmds`, `Setup`, `UpdateScripts`.
21. https://github.com/testcontainers/testcontainers-go — repo description and releases (v0.43.0) via `gh api`.
22. https://github.com/kunwardeep/paralleltest — linter alive: v1.0.15 (2025-10-14) via `gh api`.
23. https://go.dev/wiki/TableDrivenTests — canonical table-test pattern (via search summary).
24. https://posener.github.io/go-table-driven-tests-parallel/ — blog-tier: pre-1.22 parallel pitfall (via search summary).
