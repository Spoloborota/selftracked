# Verifier review outcome: the plugin fixture runs its cases in parallel (#498)

Date: 2026-10-10. Object: `scripts/check-plugin-fixture.sh`. This is option
A of `docs/research/2026-10-10-make-gates-speedup-options.md`.

- Each planted case gets its own scratch tree.
- The planted runs go in parallel, `CHECK_PLUGIN_FIXTURE_JOBS` at a time
  (default 8).
- Every case is asserted after all have run, in planting order, by the
  same two tests as before: it must be red, and it must name the expected
  message.
- Identity still runs first, in the foreground, and must be green.

No check is dropped, and no spec amendment is needed: section 16 asks for
red fixtures, not for serial ones. One independent verifier (ws-verifier,
sonnet) reviewed the change in place of the round, under the owner's
standing word for autonomous runs.

## Option B not taken

Option B, `make -j` over the gate's targets, was not taken. With A in
place its measured gain is 20-60 s. GNU Make 3.81 cannot buffer the
output of concurrent targets, and the extra load raises the risk to the
plugin gate's wall-clock bounds (`scripts/check-plugin.sh:446`, `:614`).

## Verdict: ACCEPTABLE (0 BLOCKER, 0 MAJOR, 2 MINOR)

Equivalence was checked:
- the `expect_red` call lines are identical at HEAD and in the working
  tree: 31 cases, each with one `fresh`;
- a copy run under `dash` printed 31 red lines and exited 0.

The background subshell writes its exit status in an `if`, so a failing
run cannot escape `set -e` unasserted.

- V-1: a case whose run died before writing its status was reported as
  "got green". Fixed: it is now reported as "did not finish".
- V-2: a foreground pre-check that exits 1 can leave up to seven
  background runs orphaned while the trap removes their trees. Accepted:
  the exit stays fatal and the status is preserved; only stray noise can
  follow.

## Measurements

- Fixture: 365 s serial, 98.6 s parallel (`time sh
  scripts/check-plugin-fixture.sh`), with 31 red lines in both.
- Mutations, both exiting 1:
  - one case's needle replaced by text the gate never prints names that
    case;
  - one plant removed gives "expected RED ... got green".
- `make gates` through the guard script took 6 min 19 s, against 10 min
  31 s for the baseline measured by the research.

Not checked: low-core CI runners at eight jobs.
