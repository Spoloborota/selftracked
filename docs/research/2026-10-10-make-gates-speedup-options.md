# Making `make gates` faster without weakening it — options (2026-10-10)

Research document, dated 2026-10-10. Measured on a 10-core arm64 Mac
(`sysctl -n hw.ncpu` = 10), Go 1.27.2, GNU Make 3.81, in a scratch
`git worktree` of commit 1c119a5 (the main working tree was not used).
Every number below is one or two runs on a desktop machine with other
load possible; read differences under about 10% as noise.

## Answer

A full `make gates` took **631 s** wall-clock. Two items account for
**93%** of it: the plugin gate's red fixture (**365 s**, 58%) and the
race-enabled test run (**207 s**, 33%). Everything else together is
about 60 s.

The recommended change, which keeps every check that runs today:

1. **Run the plugin fixture's planted cases concurrently** (a change to
   `scripts/check-plugin-fixture.sh` only). On its own: 365 s → **93-96 s**
   for the fixture, so `make gates` falls to about 360 s (estimate:
   631 − 365 + 95).
2. **Run the gate's targets concurrently with `make -j`**, so the
   scripts overlap the race test. Combined with (1): **296 s, 304 s and
   345 s** in three runs with every Go test forced uncached
   (`GOFLAGS=-count=1`), against 631 s serial — roughly half. With a warm
   test cache it was **156 s**.

Neither change needs a spec amendment as far as section 16 reads (it
names what the gate contains, not the order or the recipe); both are
Makefile/script edits and so FULL review tier
(`.claude/critic-lenses.md:19`). The remaining critical path after both
is the race test itself, dominated by two packages (`internal/verb`,
`test/prop`); shortening that further means changing tests or what is
run, which is where the trade-offs start.

## Baseline timings

Command: `/usr/bin/time -p make gates` with each output line
timestamped (perl `Time::HiRes`), run in the scratch worktree.
Total: `real 631.44 user 875.31 sys 396.17`.

| Step (Makefile target) | Wall s | Share |
|---|---:|---:|
| `binaries` + `build` | 1.4 | 0% |
| `vet` | 3.2 | 1% |
| `test` (race, `./...`, 32 packages run, none cached) | 207.1 | 33% |
| `lint` + `fix-check` | 4.7 | 1% |
| `vuln` | 3.5 | 1% |
| `check-pins`, `check-copies`, `check-hook-fence` | 2.3 | 0% |
| `check-settings-fence` (fixture 7.8) | 7.9 | 1% |
| `check-schema-fence` | 1.6 | 0% |
| **`check-plugin` fixture** | **365.4** | **58%** |
| `check-plugin` itself (incl. `claude plugin validate --strict` ×2) | 12.8 | 2% |
| `check-binary-name` | 2.0 | 0% |
| `check-cross-build` | 1.5 | 0% |
| `check-doc-links` | 4.6 | 1% |
| `check-citations` | 2.1 | 0% |
| `check-test-design` | 1.5 | 0% |
| `test-e2e` (`-count=1`) | 9.8 | 2% |

The race test, measured alone (`CGO_ENABLED=1 go test -race -count=1
-timeout=20m -json ./...`): **177 s** wall, 597 s user — about 3.4 of 10
cores busy on average. The same run without `-race`: **67 s**.

Slowest packages under `-race` (package elapsed, from the `-json`
stream): `internal/verb` 171.7 s, `test/prop` 119.1 s, `internal/verify`
93.9 s, `internal/cli` 92.4 s, `test/surface` 73.4 s. Slowest single
tests: `TestStateMachineTCSW20` (test/prop) 117.6 s,
`TestEveryDamagedStateNamesARepairThatEndsGreen` (test/surface) 62.2 s,
`TestR17GreenOnThisRepositorysOwnDump` (internal/verify) 34.3 s. Without
`-race` the same three take 28.3 s, 23.3 s and 17.2 s.

Where the fixture's time goes: each of its 32 runs (identity plus 31
planted defects) runs the whole of `scripts/check-plugin.sh` on a fresh
copy (`scripts/check-plugin-fixture.sh:14`), about 11 s each. One traced
run (`sh -x`, timestamped) took 11.8 s with `user 3.65 sys 3.73` — no
single hot command; the cost is thousands of short `sh`/`awk`/`python3`
processes, plus a one-second poll on the shim self-entry watchdog
(`scripts/check-plugin.sh:446`) and about 1.5 s for the 600 KB settings
scan. The fixture's runs do not reach `claude plugin validate`: its
`PATH` is python3's directory plus `/usr/bin:/bin`
(`scripts/check-plugin-fixture.sh:14`), and the CLI is not there on this
machine.

## The dependency graph in brief

`gates` (`Makefile:219`) lists 18 prerequisites. The only real
ordering edges are `build: binaries` (`Makefile:31`) and
`test: binaries` (`Makefile:39`). The trailing `binaries` in the
`gates` list runs nothing extra in one `make` invocation (a target runs
once per invocation; the baseline log shows one `go build -o` line).
Nothing else consumes another target's output:

- the script gates and fixtures build their own scratch trees
  (`mktemp`) and use fake `strk` executables, never the working binary
  (only `scripts/check-plugin.sh` mentions a `strk`, and every one is
  planted under its scratch directory);
- `test-e2e` builds its own binary inside `TestMain`
  (`test/e2e/e2e_test.go:112`);
- concurrent `go` commands share the build cache safely.

So the serial order is accidental except for the two edges above, and
within each target the "fixture first, then the check" order
(`Makefile:121-124`) is kept by the recipe itself, which `-j` does not
reorder.

## Options

### A. Parallel planted cases in the plugin fixture — recommended

What changes: `fresh` gives each case its own scratch directory, and
`expect_red` starts the run in the background and records its exit
status; a final loop waits and asserts, per case, red **and** the named
message — exactly the two assertions made today. Identity still runs
first and must be green before any plant runs. Prototyped in the scratch
worktree (about 25 changed lines).

Measured: serial 365 s; prototype **96 s** at 8 concurrent cases,
**93 s** at 16 (`/usr/bin/time -p ./scripts/check-plugin-fixture.sh`).
The same 31 `red` lines were printed as in the serial baseline. A
negative check — one case's expected message replaced by text the gate
never prints — made the prototype exit 1 naming that case. A cruder
bound, 33 identity runs through `xargs -P`: 80 s at 8, 75 s at 16; the
floor is process-spawn cost (`sys` ≈ 200 s), not cores.

Risk: (1) `scripts/check-plugin.sh:614` asserts the settings scan takes
at most 3 s, and the watchdog at `:446` allows 10 s; both are wall-clock
bounds that load could break. In five loaded runs (two with all ten
make jobs and 8-16 concurrent cases) neither tripped; that is evidence,
not a guarantee. The quadratic-scan plant needs the bound **crossed**,
which load only helps. (2) Output order changes: cases are reported
after all finish rather than as they run.

Spec amendment: none found — section 16 asks that the plugin gate have
red fixtures, not that they run one at a time. Review tier: FULL
(script).

### B. `make -j` over the gate's targets — recommended with A

What changes: the targets run concurrently. To keep `make gates` the one
command (spec section 16, property (1), `docs/v0-spec.md:6101`), the
`gates` recipe would invoke `$(MAKE) -j<N>` over the same list, or the
Makefile sets the job count itself, so CI and agents still type
`make gates`.

Measured (`/usr/bin/time -p make -j10 gates`):

| Variant | Wall s |
|---|---:|
| serial, original fixture (baseline) | 631 |
| `-j10`, original fixture, tests mostly uncached (24 of 33 ran) | 475 |
| `-j10`, parallel fixture (8), tests forced uncached, run 1 | 296 |
| `-j10`, parallel fixture (8), tests forced uncached, run 2 | 345 |
| `-j10`, parallel fixture (4), tests forced uncached | 304 |
| `-j10`, parallel fixture (8), every test cached | 156 |

Without A, `-j` saves only about 155 s, because the serial fixture
(365 s) becomes the critical path. With A, the race test is the critical
path, and it slows under the load around it: `internal/verb` 268-294 s
and `test/prop` 222-288 s under `-j`, against 172 s and 119 s alone.
Limiting the fixture to 4 concurrent cases did not remove that.

Risk: (1) GNU Make 3.81 (macOS's, and the macOS CI runner's) has no
`--output-sync`, so the logs of concurrent targets interleave; a failing
target's message can sit among other output. The exit status is still
non-zero on any failure (make stops starting jobs and waits). A recipe
that writes to a per-target log and prints it on failure would restore
readable output; GNU Make 4's `--output-sync=target` would too, but
adds a toolchain dependency. (2) The wall-clock bounds of option A,
risk (1). (3) Every check still runs; nothing is dropped.

Spec amendment: none — the spec names the target's contents and that CI
invokes it, not its order. Review tier: FULL (`Makefile`).

### C. Let the Go test cache work — no change needed; one finding

`make test` has no `-count=1` (`Makefile:40`); its cache is already on.
`-count=1` exists only on the e2e run (`Makefile:44`), added with the
suite in e51c1b4 with no stated reason. It is load-bearing: the e2e
test binary links six of the repository's packages
(`go list -test -deps ./test/e2e`), while the binary it builds and runs
links 23 (`go list -deps ./cmd/strk`). The test cache keys on the test
binary and the files the test process itself opens, so a change in,
say, `internal/verb` would replay a stale e2e pass. Dropping it is not
safe. (The copy of the e2e package inside `make test`'s `./...` can
therefore be a stale cache hit; the `-count=1` run is the real one.)

Finding: the cache does not hold steady. With no file changed, repeated
`CGO_ENABLED=1 go test -race -timeout=20m ./...` runs in the worktree
re-ran 11 packages — including all five slowest — on alternate
invocations (`GODEBUG=gocachetest=1` reports "test output not found" for
the replayed input list). The tests open many relative paths under
directories they `chdir` into (`.selftracked/journal/<today>.jsonl`,
`.selftracked/db.sqlite`; `-test.testlogfile` of `cmd/strk` and
`test/mutation`) and read `CLAUDECODE`, `CLAUDE_CODE_SESSION_ID`,
`TRACEPARENT`. Why the input list alternates was **not** established.
Consequence: on an unchanged tree `make gates` still pays roughly the
full test time about every second run, so "warm cache" numbers (156 s)
are not the typical case. Fixing it would mean understanding and
changing what the tests record; possible saving up to ~200 s on reruns,
unverified.

### D. A fast local tier beside the full gate — possible, owner's call

The spec defines no local tiers for the gate; its standing rule is that
"a check nobody is obliged to run is not a gate" (`docs/v0-spec.md:6006`),
and `CONTRIBUTING.md:34` makes `make gates` green the floor. An extra
target (say: build, vet, lint, the non-race test run, the cheap script
gates, without the plugin fixture) would cost about 67 s + ~40 s
(measured parts) and could serve the inner loop, while `make gates`
stays required before a task is done. It drops nothing from `gates`, so
no amendment is needed for the target itself; making it the bar for
anything would be an amendment. Risk: a habit of trusting the fast tier
— the reason the spec's rule exists.

### E. Deduplicate repeated builds and runs — little to gain

`binaries` already runs once per invocation; `build` and
`check-cross-build` cost 0.7 s and 1.5 s. The e2e package runs twice
(inside `./...` and in `test-e2e`), a cost section 16 names and accepts
(`docs/v0-spec.md:6122-6126`); removing it saves at most ~10 s serial,
nothing under `-j`, and needs an amendment. Not worth it.

### F. Per-test hot spots — real, but each fix changes a test

The race test after A+B sets the floor. Its biggest items are one test
(`TestStateMachineTCSW20`, 118 s under race, budget set by
`test/prop/counts_default_test.go` as the comment at
`test/prop/prop_test.go:66` describes) and one package (`internal/verb`,
172 s, already using `t.Parallel()` in 100 places). Lowering the
property test's budget or dropping `-race` for some packages
(non-race whole run: 67 s vs 177 s) would cut the floor, but both reduce
what is checked: the property-check count is part of the TC-SW-20
design row's evidence, and `-race` is what `make test` and
`CONTRIBUTING.md:46-47` promise. Each is an owner decision; not
recommended here.

### G. A deeper fixture rewrite — not prototyped

Each plant runs all of `check-plugin.sh` though one section names it.
Running only that section would cut the fixture further (not measured),
but rewrites an 826-line script pair and narrows the claim from "the
gate goes red" to "its section goes red". A gets most of the gain.

### H. Run only what a change touches — not acceptable as the gate

Here "done" is a command that exited 0 on the whole gate
(`.claude/CLAUDE.md`, non-negotiable 3). Go's test cache already gives
the safe form of this for unit packages (subject to finding C). Skipping
script gates by a content hash of their inputs (e.g. the plugin
fixture when `plugin/`, `.claude-plugin/` and its two scripts are
unchanged) would save up to the fixture's whole cost, but the inputs
include tool versions (`sh`, `awk`, `python3`, the Claude CLI) that a
hash of tracked files does not see, and it makes the gate's verdict
depend on a cache. It would change what section 16 means by "runs inside
`gates`" and therefore needs an amendment. Not recommended.

## Recommendation

Do **A, then B**, as one FULL-tier change: the parallel plugin fixture
(the large, low-risk win: −270 s) and `make -j` inside the `gates`
recipe (a further ~60-110 s with uncached tests, more when tests cache).
Expected result: about **300-345 s** with every test running, about
**156 s** when tests are cached — against 631 s now. Nothing is dropped.
Pair B with per-target output buffering so a failure stays readable on
Make 3.81, and watch the two wall-clock bounds in `check-plugin.sh` for
flakes during the first weeks. Investigate finding C separately; D is
an owner decision if the inner loop is still too slow afterwards.

## What was not checked

- Runs in the main working tree, or on a Linux CI runner; the Ubuntu
  runner has GNU Make 4 and different process-spawn cost.
- The CI cost of B on 2-4 core runners (less headroom for `-j`).
- More than five loaded runs of the fixture's 3-second and 10-second
  bounds — flakiness is bounded by those runs only.
- The root cause of the alternating test-cache misses (finding C).
- Option G's runtime, and the coverage target, `fuzz` and `probe-gofix`
  (not part of `gates`).
- The scratch prototype was discarded with the worktree; no tracked file
  was changed.
